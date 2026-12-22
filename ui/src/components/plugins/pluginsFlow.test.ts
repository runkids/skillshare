import { createElement, type ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { pluginsApi } from '../../api/plugins';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import { ApiError } from '../../api/client';
import type {
  PluginCheckEvent,
  PluginInventory,
  PluginPlan,
  PluginUpdateEvent,
} from '../../api/plugins';
import {
  changedRuns,
  failureText,
  bulkActions,
  groupBySource,
  importPackageNames,
  importRequest,
  piPackageTest,
  herdrPackageTest,
  reviewChanges,
  syncTodo,
  updatesFound,
  checkedPlan,
  updatedTargets,
  updatesLeft,
  updatesPending,
  usePluginsFlow,
  versionMoves,
} from './pluginsFlow';

vi.mock('../../api/plugins', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../../api/plugins')>()),
  pluginsApi: {
    preview: vi.fn(),
    check: vi.fn(),
    apply: vi.fn(),
    update: vi.fn(),
    stopUpdate: vi.fn(),
  },
}));

const t = (key: string) => key;
const plan = (
  revision: string,
  ...changes: Partial<PluginPlan['changes'][number]>[]
): PluginPlan => ({
  revision,
  blocked: false,
  changes: changes.map((c) => ({
    name: 'demo',
    target: 'codex',
    id: 'demo@market',
    action: 'selection',
    ...c,
  })),
});
const ok = { result: { results: [] }, failure: '' };
/** The server's check stream: each plugin's answer, in the order given. */
const checks = (...events: PluginCheckEvent[]) =>
  vi.mocked(pluginsApi.check).mockImplementationOnce(async (on) => {
    events.forEach(on);
  });
/** The server's stream for a batch: each plugin starts, then ends with the given result. */
const streams = (...ends: Omit<Extract<PluginUpdateEvent, { event: 'result' }>, 'event'>[]) =>
  vi.mocked(pluginsApi.update).mockImplementation(async (_items, on) => {
    for (const end of ends) {
      on({ event: 'start', name: end.name });
      on({ event: 'result', ...end });
    }
    on({ event: 'done', failure: '' });
  });

function queryWrapper(client = new QueryClient()) {
  return ({ children }: { children: ReactNode }) =>
    createElement(QueryClientProvider, { client }, children);
}

function flow(inventory?: PluginInventory) {
  const refresh = vi.fn();
  const onPreviewed = vi.fn();
  const hook = renderHook(() => usePluginsFlow({ t, inventory, refresh, onPreviewed }), {
    wrapper: queryWrapper(),
  });
  return { hook, refresh, onPreviewed, now: () => hook.result.current };
}

describe('plugins flow', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(pluginsApi.preview).mockResolvedValue(plan('reviewed'));
    vi.mocked(pluginsApi.apply).mockResolvedValue(ok);
  });

  it('writes nothing on preview, and applies the reviewed request with the revision the preview returned', async () => {
    const { now, refresh, onPreviewed } = flow();
    await act(() => now().preview({ action: 'sync' }, 'sync'));
    expect(now().review?.plan.revision).toBe('reviewed');
    expect(onPreviewed).toHaveBeenCalledTimes(1);
    expect(pluginsApi.apply).not.toHaveBeenCalled();
    expect(refresh).not.toHaveBeenCalled();

    await act(() => now().apply());
    // The review is the approval a native install needs.
    expect(pluginsApi.apply).toHaveBeenCalledWith(
      { action: 'sync', acceptNative: true },
      'reviewed',
    );
    expect(now().review).toBeNull();
    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it('does not apply without a review', async () => {
    const { now } = flow();
    await act(() => now().apply());
    expect(pluginsApi.apply).not.toHaveBeenCalled();
  });

  it('names the control that started a preview while it runs, and is idle after', async () => {
    let finish!: (p: PluginPlan) => void;
    vi.mocked(pluginsApi.preview).mockReturnValue(
      new Promise((resolve) => {
        finish = resolve;
      }),
    );
    const { now } = flow();
    act(() => now().begin({ action: 'check' }, 'check'));
    expect([now().busy, now().working]).toEqual([true, 'check']);
    await act(async () => finish(plan('r')));
    expect([now().busy, now().working]).toEqual([false, '']);
  });

  it('keeps a failed preview as the failure, opens no review and rethrows for the dialog that asked', async () => {
    vi.mocked(pluginsApi.preview).mockRejectedValue(new Error('source not found'));
    const { now, onPreviewed } = flow();
    await act(async () => {
      await expect(now().preview({ action: 'add' })).rejects.toThrow('source not found');
    });
    expect(now().failure).toBe('source not found');
    expect(now().review).toBeNull();
    expect(onPreviewed).not.toHaveBeenCalled();
    expect(now().busy).toBe(false);
  });

  it('localizes a keyed import preview failure without accepting the import', async () => {
    const error = new ApiError(400, 'Native plugin does not match the declaration recipe', {
      code: 'plugins.error.importRecipeMismatch',
    });
    vi.mocked(pluginsApi.preview).mockRejectedValueOnce(error);
    const { now } = flow();
    await act(async () => {
      await expect(
        now().preview({ action: 'import', from: 'pi', plugin: 'npm:wrong' }),
      ).rejects.toBe(error);
    });
    expect(now().failure).toBe('plugins.error.importRecipeMismatch');
    expect(now().review).toBeNull();
    expect(pluginsApi.apply).not.toHaveBeenCalled();
  });

  it('localizes a batch import preview failure and still applies the next reviewed import', async () => {
    vi.mocked(pluginsApi.preview).mockRejectedValueOnce(
      new ApiError(400, 'Remote recipe has no plugin identity', {
        code: 'plugins.error.importRecipeIdentityRequired',
      }),
    );
    const { now } = flow();
    await act(() =>
      now().importMany([
        { action: 'import', from: 'pi', plugin: 'npm:unknown' },
        { action: 'import', from: 'pi', plugin: 'npm:known' },
      ]),
    );
    expect(now().failure).toBe('npm:unknown: plugins.error.importRecipeIdentityRequired');
    expect(pluginsApi.apply).toHaveBeenCalledExactlyOnceWith(
      { action: 'import', from: 'pi', plugin: 'npm:known' },
      'reviewed',
    );
  });

  it('keeps the review open and refreshes when apply is refused', async () => {
    vi.mocked(pluginsApi.apply).mockRejectedValue(new Error('preview is stale'));
    const { now, refresh } = flow();
    await act(() => now().preview({ action: 'sync' }));
    await act(() => now().apply());
    expect(now().failure).toBe('preview is stale');
    expect(now().review).not.toBeNull();
    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it('shows the outcomes of an apply and its failure, and clears both with the next preview', async () => {
    vi.mocked(pluginsApi.apply).mockResolvedValue({
      result: {
        results: [
          {
            name: 'demo',
            target: 'codex',
            status: 'failed',
            message: 'Native authentication required',
          },
        ],
      },
      failure: 'One target failed',
    });
    const { now } = flow();
    await act(() => now().preview({ action: 'sync' }));
    await act(() => now().apply());
    expect(now().failure).toBe('Native authentication required');
    expect(now().outcomes).toHaveLength(1);
    await act(() => now().preview({ action: 'sync' }));
    expect([now().failure, now().outcomes]).toEqual(['', []]);
  });

  it('remembers what a check found, opens no review, and takes an Agent off once its batch update is applied', async () => {
    const observed = {
      id: '/owned/driver',
      source: 'https://fixture.invalid/driver.git',
      sourceRef: 'main',
      plugin: 'driver',
      entry: 'entry.js',
      version: '1.1.0',
      commit: 'abc',
      digest: 'reviewed-digest',
    };
    const found = { name: 'driver', target: 'pi', binding: observed };
    checks({ name: 'driver', plan: plan('r', { ...found, action: 'update-available' }) });
    streams({
      name: 'driver',
      plan: plan('r2', { ...found, action: 'update' }),
      result: { results: [{ name: 'driver', target: 'pi', status: 'installed' }] },
      failure: '',
      stale: false,
    });
    const { now, onPreviewed } = flow();
    await act(() => now().check());
    await waitFor(() => expect(now().updates).toEqual({ driver: { pi: observed } }));
    expect(now().review).toBeNull();
    expect(onPreviewed).not.toHaveBeenCalled();
    await act(() => now().updateMany([{ name: 'driver', targets: ['pi'] }]));
    expect(vi.mocked(pluginsApi.update).mock.calls[0][0]).toEqual([
      { name: 'driver', targets: ['pi'], seen: { pi: observed } },
    ]);
    expect(now().updates).toEqual({ driver: {} });
    expect(now().batch).toEqual([
      {
        name: 'driver',
        targets: ['pi'],
        status: 'done',
        versions: {
          moves: [
            { target: 'pi', from: undefined, to: '1.1.0', fromCommit: undefined, toCommit: 'abc' },
          ],
          shared: true,
        },
      },
    ]);
  });

  it('lists what is still to update only where the Agent can be updated from here, and drops an Agent an update took off', () => {
    const inventory = {
      packages: {
        tail: { bindings: { pi: { id: 'npm:tail' }, omp: { id: 'tail' } } },
        guard: { bindings: { omp: { id: 'guard' } } },
        driver: { bindings: {} },
      },
      hosts: [],
      targetDefinitions: [
        { target: 'pi', label: 'Pi', project: false, operations: ['check', 'update'] },
        { target: 'omp', label: 'OMP', project: false, operations: ['check'] },
      ],
    };
    const updates = {
      tail: { pi: { version: '2.1.0' }, omp: { version: '2.1.0' } },
      guard: { omp: { version: '1.0.0' } },
      driver: {},
    };
    expect(updatesPending(updates, inventory)).toEqual([{ name: 'tail', targets: ['pi'] }]);
  });

  it('puts a retried plugin back to waiting where it is, and keeps going after a plugin fails in a batch', async () => {
    const u = plan('u', { action: 'update' });
    streams(
      {
        name: 'demo',
        plan: u,
        result: {
          results: [{ name: 'demo', target: 'codex', status: 'failed', message: 'timeout' }],
        },
        failure: 'demo: timeout',
        stale: false,
      },
      { name: 'other', plan: u, ...ok, stale: false },
    );
    const { now, refresh } = flow();
    await act(() =>
      now().updateMany([
        { name: 'demo', targets: ['codex'] },
        { name: 'other', targets: ['codex'] },
      ]),
    );
    expect(now().batch).toEqual([
      { name: 'demo', targets: ['codex'], status: 'failed', note: 'timeout', failed: ['codex'] },
      { name: 'other', targets: ['codex'], status: 'done', note: undefined },
    ]);
    expect(refresh).toHaveBeenCalledTimes(1);
    streams({ name: 'demo', plan: u, ...ok, stale: false });
    await act(() => now().updateMany([{ name: 'demo', targets: ['codex'] }]));
    expect(now().batch).toEqual([
      { name: 'demo', targets: ['codex'], status: 'done', note: undefined, failed: undefined },
      { name: 'other', targets: ['codex'], status: 'done', note: undefined },
    ]);
  });

  it('keeps Codex hook guidance beside another target failure', async () => {
    const u = plan('u', { action: 'update' });
    streams({
      name: 'demo',
      plan: u,
      result: {
        results: [
          {
            name: 'demo',
            target: 'codex',
            status: 'installed',
            guidance: true,
            messageKey: 'plugins.outcome.codexHookReview',
          },
          { name: 'demo', target: 'claude', status: 'failed', message: 'timeout' },
        ],
      },
      failure: 'demo: timeout',
      stale: false,
    });
    const { now } = flow();
    await act(() => now().updateMany([{ name: 'demo', targets: ['codex', 'claude'] }]));
    expect(now().batch?.[0]).toMatchObject({
      status: 'failed',
      note: 'timeout plugins.outcome.codexHookReview',
      failed: ['claude'],
    });
  });

  it('keeps Codex hook guidance beside another target skip', async () => {
    const u = plan('u', { action: 'update' });
    streams({
      name: 'demo',
      plan: u,
      result: {
        results: [
          {
            name: 'demo',
            target: 'codex',
            status: 'installed',
            guidance: true,
            messageKey: 'plugins.outcome.codexHookReview',
          },
          { name: 'demo', target: 'claude', status: 'skipped', message: 'marketplace gone' },
        ],
      },
      failure: '',
      stale: false,
    });
    const { now } = flow();
    await act(() => now().updateMany([{ name: 'demo', targets: ['codex', 'claude'] }]));
    expect(now().batch?.[0]).toMatchObject({
      status: 'skipped',
      note: 'marketplace gone plugins.outcome.codexHookReview',
      failed: ['claude'],
    });
  });

  it('counts the Agents that updated in a plugin where another was skipped', () => {
    expect(
      updatedTargets({
        name: 'tail',
        targets: ['pi', 'codex'],
        status: 'skipped',
        failed: ['codex'],
      }),
    ).toEqual(['pi']);
  });

  it('shares one version move only when every Agent makes the same one', () => {
    const inventory = {
      targetDefinitions: [],
      hosts: [],
      packages: {
        tail: {
          bindings: {
            pi: { id: 'a', version: '1.0.0' },
            codex: { id: 'b', version: '1.0.0' },
            claude: { id: 'c', version: '0.9.0' },
          },
        },
      },
    };
    expect(
      versionMoves(inventory, 'tail', [
        { target: 'pi', version: '1.1.0' },
        { target: 'codex', version: '1.1.0' },
      ]).shared,
    ).toBe(true);
    expect(
      versionMoves(inventory, 'tail', [
        { target: 'pi', version: '1.1.0' },
        { target: 'claude', version: '1.1.0' },
      ]).moves.map((m) => m.from),
    ).toEqual(['1.0.0', '0.9.0']);
    expect(
      versionMoves(inventory, 'tail', [
        { target: 'pi', version: '1.1.0' },
        { target: 'claude', version: '1.1.0' },
      ]).shared,
    ).toBe(false);
  });

  it('marks each plugin as the check answers for it, and says why one could not be checked', async () => {
    const found = { name: 'driver', target: 'pi', binding: { id: 'npm:driver', version: '1.1.0' } };
    checks(
      { name: 'driver', plan: plan('a', { ...found, action: 'update-available' }) },
      { name: 'tail', plan: null, error: 'git timed out', error_code: 'plugins.error.timeout' },
      {
        name: 'guard',
        plan: {
          ...plan('b', {
            name: 'guard',
            action: 'blocked',
            messageKey: 'plugins.note.accountChanged',
          }),
          blocked: true,
        },
      },
    );
    const inventory = {
      hosts: [],
      targetDefinitions: [],
      packages: { driver: { bindings: {} }, tail: { bindings: {} }, guard: { bindings: {} } },
    };
    const { result } = renderHook(
      () => usePluginsFlow({ t, inventory, refresh: vi.fn(), onPreviewed: vi.fn() }),
      { wrapper: queryWrapper() },
    );
    await waitFor(() =>
      expect(result.current.updates).toEqual({
        driver: { pi: { version: '1.1.0', id: 'npm:driver' } },
      }),
    );
    expect(result.current.checkFailures).toEqual({
      tail: 'plugins.error.timeout',
      guard: 'plugins.note.accountChanged',
    });
    expect(result.current.checkProgress).toEqual({ done: 3, total: 3, agents: {} });
  });

  it('shows which Agents a running check is still asking', async () => {
    vi.mocked(pluginsApi.check).mockImplementationOnce(
      (_on, _signal, agent) =>
        new Promise(() => {
          agent?.({ target: 'pi', done: false });
          agent?.({ target: 'claude', done: false });
          agent?.({ target: 'claude', done: true });
        }),
    );
    const inventory = { hosts: [], targetDefinitions: [], packages: { tail: { bindings: {} } } };
    const { result } = renderHook(
      () => usePluginsFlow({ t, inventory, refresh: vi.fn(), onPreviewed: vi.fn() }),
      { wrapper: queryWrapper() },
    );
    await waitFor(() =>
      expect(result.current.checkProgress.agents).toEqual({ pi: false, claude: true }),
    );
    expect(result.current.checking).toBe(true);
  });

  const inventory = { packages: { demo: { bindings: {} } }, hosts: [], targetDefinitions: [] };
  const mountChecks = (client: QueryClient) =>
    renderHook(
      () =>
        usePluginsFlow({
          t,
          inventory,
          refresh: vi.fn(),
          onPreviewed: vi.fn(),
        }),
      { wrapper: queryWrapper(client) },
    );
  const available = {
    name: 'demo',
    plan: plan('old', { action: 'update-available', binding: { id: 'demo', version: '2' } }),
  };

  // A tick after unmount lets a short cache lifetime drop the check before the next visit.
  const leave = async (view: { unmount: () => void }) => {
    view.unmount();
    await act(() => new Promise((resolve) => setTimeout(resolve)));
  };

  it('reuses a completed check for a day, past the default cache lifetime', async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    try {
      const client = new QueryClient({ defaultOptions: { queries: { staleTime: 0, gcTime: 0 } } });
      checks(available);
      const first = mountChecks(client);
      await waitFor(() => expect(first.result.current.updates.demo.codex.version).toBe('2'));
      await leave(first);
      vi.setSystemTime(Date.now() + 23 * 60 * 60 * 1000);
      const revisit = mountChecks(client);
      expect(revisit.result.current.updates.demo.codex.version).toBe('2');
      expect(pluginsApi.check).toHaveBeenCalledTimes(1);
      await leave(revisit);
      vi.setSystemTime(Date.now() + 2 * 60 * 60 * 1000);
      vi.mocked(pluginsApi.check).mockImplementationOnce(() => new Promise(() => {}));
      const nextDay = mountChecks(client);
      expect(pluginsApi.check).toHaveBeenCalledTimes(2);
      expect(nextDay.result.current.updates.demo.codex.version).toBe('2');
    } finally {
      vi.useRealTimers();
    }
  });

  it.each([
    ['an error', { name: 'demo', plan: null, error: 'offline' }],
    [
      'an Agent that timed out',
      {
        name: 'demo',
        plan: {
          ...plan('old', { action: 'blocked', messageKey: 'plugins.error.timeout' }),
          blocked: true,
        },
      },
    ],
    [
      'an Agent it could not read',
      { name: 'demo', plan: plan('old', { action: 'skip', failed: true }) },
    ],
  ])('keeps a check with %s only as long as other data', async (_, answer) => {
    vi.useFakeTimers({ toFake: ['Date'] });
    try {
      const client = new QueryClient({ defaultOptions: { queries: { staleTime: 60_000 } } });
      checks(answer);
      const first = mountChecks(client);
      await waitFor(() => expect(first.result.current.checking).toBe(false));
      await leave(first);
      const soon = mountChecks(client);
      expect(pluginsApi.check).toHaveBeenCalledTimes(1);
      await leave(soon);
      vi.setSystemTime(Date.now() + 2 * 60_000);
      checks(available);
      mountChecks(client);
      await waitFor(() => expect(pluginsApi.check).toHaveBeenCalledTimes(2));
    } finally {
      vi.useRealTimers();
    }
  });

  it('replaces a cold check invalidated before its first answer', async () => {
    let oldAnswer!: (e: PluginCheckEvent) => void;
    vi.mocked(pluginsApi.check).mockImplementationOnce(
      (on, signal) =>
        new Promise<void>((_, reject) => {
          oldAnswer = on;
          signal!.addEventListener('abort', () => reject(signal!.reason));
        }),
    );
    checks(available);
    const client = new QueryClient();
    const current = mountChecks(client);
    await act(() => invalidate(client, 'pluginsChanged'));
    act(() => oldAnswer({ name: 'demo', plan: null }));
    await waitFor(() => expect(current.result.current.updates.demo.codex.version).toBe('2'));
    expect(pluginsApi.check).toHaveBeenCalledTimes(2);
  });

  it('keeps what the last check found for plugins a broken-off check never answered for', async () => {
    const found = (name: string) => ({
      name,
      target: 'pi',
      action: 'update-available',
      binding: { id: `npm:${name}`, version: '2.0.0' },
    });
    checks(
      { name: 'driver', plan: plan('a', found('driver')) },
      { name: 'tail', plan: plan('b', found('tail')) },
    );
    vi.mocked(pluginsApi.check).mockImplementationOnce(async (on) => {
      on({ name: 'driver', plan: plan('c', { name: 'driver', action: 'noop' }) });
      throw new Error('stream closed');
    });
    const { now } = flow();
    await act(() => now().check());
    await act(() => now().check());
    await waitFor(() => expect(Object.keys(now().updates)).toEqual(['tail']));
  });

  it('keeps an update the last check found on an Agent this check could not reach', async () => {
    const found = (target: string) => ({
      name: 'driver',
      target,
      action: 'update-available',
      binding: { id: 'driver@m', version: '2.0.0' },
    });
    checks(
      { name: 'driver', plan: plan('a', found('claude'), found('claude-work')) },
      { name: 'tail', plan: plan('b', { ...found('pi'), name: 'tail' }) },
    );
    checks(
      {
        name: 'driver',
        plan: {
          ...plan(
            'c',
            { name: 'driver', target: 'claude', action: 'noop' },
            {
              name: 'driver',
              target: 'claude-work',
              action: 'blocked',
              messageKey: 'plugins.error.timeout',
            },
          ),
          blocked: true,
        },
      },
      { name: 'tail', plan: null, error: 'pi timed out', error_code: 'plugins.error.timeout' },
    );
    const { now } = flow();
    await act(() => now().check());
    await act(() => now().check());
    await waitFor(() =>
      expect(now().updates).toEqual({
        driver: { 'claude-work': expect.anything() },
        tail: { pi: expect.anything() },
      }),
    );
  });

  const offered = (p: PluginPlan | null) =>
    (p?.changes ?? [])
      .filter((c) => c.action === 'update-available')
      .map((c) => `${c.name}:${c.target}`);

  it('offers in the update dialog an update a broken-off check found', async () => {
    vi.mocked(pluginsApi.check).mockImplementationOnce(async (on) => {
      on({
        name: 'driver',
        plan: plan('a', {
          name: 'driver',
          target: 'claude',
          action: 'update-available',
          binding: { id: 'driver@m', version: '2.0.0' },
        }),
      });
      throw new Error('stream closed');
    });
    const { now } = flow();
    await act(() => now().check());
    await waitFor(() => expect(offered(now().checked)).toEqual(['driver:claude']));
  });

  it('offers in the update dialog an update kept for an Agent the check could not reach', async () => {
    const found = (target: string) => ({
      name: 'driver',
      target,
      action: 'update-available',
      binding: { id: 'driver@m', version: '2.0.0' },
    });
    checks({ name: 'driver', plan: plan('a', found('claude'), found('claude-work')) });
    checks({
      name: 'driver',
      plan: {
        ...plan(
          'b',
          { name: 'driver', target: 'claude', action: 'noop' },
          {
            name: 'driver',
            target: 'claude-work',
            action: 'blocked',
            messageKey: 'plugins.error.timeout',
          },
        ),
        blocked: true,
      },
    });
    const { now } = flow();
    await act(() => now().check());
    await act(() => now().check());
    await waitFor(() => expect(offered(now().checked)).toEqual(['driver:claude-work']));
  });

  it('tells what a check came back with, so a check the user asked for can show its result', async () => {
    const { now } = flow();
    await act(async () => expect(await now().check()).toBe('current'));
    vi.mocked(pluginsApi.check).mockRejectedValueOnce(new Error('offline'));
    await act(async () => expect(await now().check()).toBe('failed'));
  });

  it.each<[string, PluginCheckEvent, string]>([
    [
      'a failed release lookup',
      { name: 'demo', plan: plan('a', { action: 'skip', failed: true, message: 'lookup failed' }) },
      'review',
    ],
    ['nothing to look at', { name: 'demo', plan: plan('a', { action: 'noop' }) }, 'current'],
    [
      'an install to finish in the Agent',
      {
        name: 'demo',
        plan: plan('a', { action: 'native-check', messageKey: 'plugins.note.installRequired' }),
      },
      'review',
    ],
    [
      'only imports, which their Agent checks',
      {
        name: 'demo',
        plan: plan('a', { action: 'native-check', messageKey: 'plugins.note.nativeCheck' }),
      },
      'imported',
    ],
    [
      'steps to take in the Agent',
      { name: 'demo', plan: plan('a', { action: 'noop', guidance: true }) },
      'review',
    ],
    ['a blocked Agent', { name: 'demo', plan: plan('a', { action: 'blocked' }) }, 'review'],
    ['a plugin it could not check', { name: 'demo', plan: null, error: 'offline' }, 'review'],
  ])(
    'tells a check that found %s whether there is anything to look at',
    async (_, answer, found) => {
      checks(answer);
      const { now } = flow();
      await act(async () => expect(await now().check()).toBe(found));
    },
  );

  it('reports a failed release check without offering stale data or losing healthy updates', async () => {
    const available = { action: 'update-available', binding: { id: 'demo', version: '2' } };
    checks({ name: 'demo', plan: plan('a', available) });
    checks({
      name: 'demo',
      plan: plan(
        'b',
        { action: 'skip', failed: true, message: 'lookup failed' },
        { ...available, target: 'claude' },
      ),
    });
    const { now } = flow();
    await act(() => now().check());
    await act(() => now().check());
    await waitFor(() => expect(now().checkFailures.demo).toBe('lookup failed'));
    expect(now().checked?.blocked).toBe(true);
    expect(offered(now().checked)).toEqual(['demo:claude']);
  });

  it('opens the dialog for an import Skillshare could install from its source', async () => {
    checks({
      name: 'demo',
      plan: plan('a', { action: 'native-check', messageKey: 'plugins.note.nativeCheck' }),
    });
    const { now } = flow({
      hosts: [],
      packages: {
        demo: {
          source: 'https://github.com/acme/demo',
          bindings: { codex: { id: 'demo@market', imported: true } },
        },
      },
    });
    await act(async () => expect(await now().check()).toBe('review'));
  });

  it('drops a pending update for an Agent unticked since the check', () => {
    const inventory = {
      hosts: [],
      targetDefinitions: [
        { target: 'pi', label: 'Pi', project: false, operations: ['update'] },
        { target: 'codex', label: 'Codex', project: false, operations: ['update'] },
      ],
      packages: {
        tail: { bindings: { pi: { id: 'npm:tail' }, codex: { id: 'tail@m', sync: false } } },
      },
    };
    expect(
      updatesPending({ tail: { pi: { version: '2' }, codex: { version: '2' } } }, inventory),
    ).toEqual([{ name: 'tail', targets: ['pi'] }]);
  });

  it('drops a pending update whose plugin or Agent binding is gone', () => {
    const inventory = {
      packages: { kept: { bindings: { pi: { id: 'npm:kept' } } } },
      hosts: [],
      targetDefinitions: [
        { target: 'pi', label: 'Pi', project: false, operations: ['update'] },
        { target: 'codex', label: 'Codex', project: false, operations: ['update'] },
      ],
    };
    const updates = {
      kept: { pi: { version: '2' }, codex: { version: '2' } },
      removed: { pi: { version: '2' } },
    };
    expect(updatesPending(updates, inventory)).toEqual([{ name: 'kept', targets: ['pi'] }]);
  });

  it('keeps a plugin whose update came back skipped on the list, as not updated', async () => {
    const found = { name: 'driver', target: 'pi', binding: { id: 'npm:driver', version: '1.1.0' } };
    checks({ name: 'driver', plan: plan('r', { ...found, action: 'update-available' }) });
    streams({
      name: 'driver',
      plan: plan('u', { ...found, action: 'update' }),
      result: {
        results: [{ name: 'driver', target: 'pi', status: 'skipped', message: 'marketplace gone' }],
      },
      failure: '',
      stale: false,
    });
    const { now } = flow();
    await act(() => now().check());
    await act(() => now().updateMany([{ name: 'driver', targets: ['pi'] }]));
    expect(now().updates.driver.pi).toBeDefined();
    expect(now().batch?.[0]).toMatchObject({ status: 'skipped', note: 'marketplace gone' });
  });

  it('leaves no note when skipped Agents carry no message', async () => {
    streams({
      name: 'driver',
      plan: plan('u', { name: 'driver', target: 'pi', action: 'update' }),
      result: {
        results: [
          { name: 'driver', target: 'pi', status: 'skipped' },
          { name: 'driver', target: 'codex', status: 'skipped' },
        ],
      },
      failure: '',
      stale: false,
    });
    const { now } = flow();
    await act(() => now().updateMany([{ name: 'driver', targets: ['pi', 'codex'] }]));
    expect(now().batch?.[0].note).toBeUndefined();
  });

  it('falls back to the blocked label when blocked Agents carry no message', async () => {
    const blocked = {
      ...plan(
        'u',
        { name: 'driver', target: 'pi', action: 'blocked' },
        { name: 'driver', target: 'codex', action: 'blocked' },
      ),
      blocked: true,
    };
    streams({ name: 'driver', plan: blocked, result: { results: [] }, failure: '', stale: false });
    const { now } = flow();
    await act(() => now().updateMany([{ name: 'driver', targets: ['pi', 'codex'] }]));
    expect(now().batch?.[0].note).toBe('plugins.blocked');
  });

  it('keeps retained-import guidance in the completed batch', async () => {
    const note = {
      name: 'demo',
      target: 'codex',
      guidance: true,
      messageKey: 'plugins.note.importRecipeChanged',
    };
    streams({
      name: 'demo',
      plan: plan('u', { ...note, action: 'noop' }),
      result: { results: [{ ...note, status: 'unchanged' }] },
      failure: '',
      stale: false,
    });
    const { now } = flow();
    await act(() => now().updateMany([{ name: 'demo', targets: ['codex'] }]));
    expect(now().batch?.[0]).toMatchObject({
      status: 'done',
      note: 'plugins.note.importRecipeChanged',
    });
  });

  it('drops a plugin whose source moved since the check and checks again, showing why that check failed', async () => {
    checks({
      name: 'driver',
      plan: plan('r', {
        name: 'driver',
        target: 'pi',
        action: 'update-available',
        binding: { id: 'npm:driver', version: '1.1.0' },
      }),
    });
    vi.mocked(pluginsApi.check).mockRejectedValueOnce(new Error('offline'));
    streams({
      name: 'driver',
      plan: plan('u'),
      result: null,
      failure: 'source changed since the check; check again',
      stale: true,
    });
    const { now } = flow();
    await act(() => now().check());
    await act(() => now().updateMany([{ name: 'driver', targets: ['pi'] }]));
    expect(now().batch?.[0]).toMatchObject({ status: 'skipped', stale: true });
    expect([now().updates.driver, now().failure]).toEqual([undefined, 'offline']);
  });

  it('fails a plugin a broken stream never finished, with why and its Agents to retry', async () => {
    vi.mocked(pluginsApi.update).mockImplementation(async (_items, on) => {
      on({ event: 'start', name: 'demo' });
      throw new Error('stream closed');
    });
    const { now } = flow();
    await act(() =>
      now().updateMany([
        { name: 'demo', targets: ['codex'] },
        { name: 'other', targets: ['codex'] },
      ]),
    );
    expect(now().batch?.map(({ status, note, failed }) => ({ status, note, failed }))).toEqual([
      { status: 'failed', note: 'stream closed', failed: ['codex'] },
      { status: 'failed', note: 'stream closed', failed: ['codex'] },
    ]);
  });

  it('skips a plugin a stopped batch never started', async () => {
    streams({ name: 'demo', plan: plan('u', { action: 'update' }), ...ok, stale: false });
    const { now } = flow();
    await act(() =>
      now().updateMany([
        { name: 'demo', targets: ['codex'] },
        { name: 'other', targets: ['codex'] },
      ]),
    );
    expect(now().batch?.map((i) => i.status)).toEqual(['done', 'skipped']);
  });

  it('keeps the failed Agents when a retry of them fails again, so the next retry still sends only those', async () => {
    const u = plan('u', { action: 'update' }, { action: 'update', target: 'pi' });
    const codexFails = {
      result: {
        results: [{ name: 'demo', target: 'codex', status: 'failed', message: 'timeout' }],
      },
      failure: 'demo: timeout',
    };
    streams({
      name: 'demo',
      plan: u,
      result: {
        results: [
          ...codexFails.result.results,
          { name: 'demo', target: 'pi', status: 'installed' },
        ],
      },
      failure: 'demo: timeout',
      stale: false,
    });
    const { now } = flow();
    await act(() => now().updateMany([{ name: 'demo', targets: ['codex', 'pi'] }]));
    streams({ name: 'demo', plan: u, ...codexFails, stale: false });
    await act(() => now().updateMany([{ name: 'demo', targets: ['codex'] }]));
    expect(now().batch?.[0]).toMatchObject({
      status: 'failed',
      targets: ['codex', 'pi'],
      failed: ['codex'],
    });
  });

  it('names the Agents that failed when the others updated, so a retry sends only those', async () => {
    streams({
      name: 'demo',
      plan: plan('u', { action: 'update' }, { action: 'update', target: 'pi' }),
      result: {
        results: [
          { name: 'demo', target: 'codex', status: 'failed', message: 'timeout' },
          { name: 'demo', target: 'pi', status: 'installed' },
        ],
      },
      failure: 'demo: timeout',
      stale: false,
    });
    const { now } = flow();
    await act(() => now().updateMany([{ name: 'demo', targets: ['codex', 'pi'] }]));
    expect(now().batch?.[0]).toMatchObject({ status: 'failed', failed: ['codex'] });
  });

  it("previews and applies a tick in one step, with that preview's revision and no review", async () => {
    const { now } = flow();
    await act(() => now().selectTarget('demo', 'codex', false));
    expect(pluginsApi.preview).toHaveBeenCalledWith({
      action: 'disable',
      name: 'demo',
      targets: ['codex'],
    });
    expect(pluginsApi.apply).toHaveBeenCalledWith(
      { action: 'disable', name: 'demo', targets: ['codex'] },
      'reviewed',
    );
    expect(now().review).toBeNull();
    await act(() => now().selectTarget('demo', 'codex', true));
    expect(pluginsApi.preview).toHaveBeenLastCalledWith({
      action: 'enable',
      name: 'demo',
      targets: ['codex'],
    });
  });

  it('leaves the update check alone after a tick', async () => {
    const client = new QueryClient();
    client.setQueryData(queryKeys.pluginCheck, { updates: {}, answers: {}, done: 0 });
    // The page's refresh, which reruns the check.
    const refresh = () => void invalidate(client, 'pluginsChanged');
    const hook = renderHook(() => usePluginsFlow({ t, refresh, onPreviewed: vi.fn() }), {
      wrapper: queryWrapper(client),
    });
    await act(() => hook.result.current.selectTarget('demo', 'codex', false));
    expect(client.getQueryState(queryKeys.pluginCheck)?.isInvalidated).toBe(false);
  });

  it('shows a tick at once, before the inventory is fetched again', async () => {
    const client = new QueryClient();
    client.setQueryData(queryKeys.plugins, {
      targetDefinitions: [],
      packages: { demo: { bindings: { codex: { id: 'demo' } } } },
      hosts: [],
    });
    const hook = renderHook(() => usePluginsFlow({ t, refresh: vi.fn(), onPreviewed: vi.fn() }), {
      wrapper: queryWrapper(client),
    });
    vi.mocked(pluginsApi.preview).mockResolvedValue(plan('r', { action: 'selection' }));
    await act(() => hook.result.current.selectTarget('demo', 'codex', false));
    expect(
      client.getQueryData<PluginInventory>(queryKeys.plugins)?.packages.demo?.bindings.codex?.sync,
    ).toBe(false);
  });

  it('leaves a switch the preview skipped as it was, as the server does', async () => {
    const client = new QueryClient();
    client.setQueryData(queryKeys.plugins, {
      targetDefinitions: [],
      packages: { demo: { bindings: { 'herdr-app': { id: 'demo' } } } },
      hosts: [],
    });
    const hook = renderHook(() => usePluginsFlow({ t, refresh: vi.fn(), onPreviewed: vi.fn() }), {
      wrapper: queryWrapper(client),
    });
    // Herdr app's home is absent: the server saves nothing for it.
    vi.mocked(pluginsApi.preview).mockResolvedValue(
      plan('r', { target: 'herdr-app', action: 'skip' }),
    );
    await act(() => hook.result.current.selectTarget('demo', 'herdr-app', false));
    expect(
      client.getQueryData<PluginInventory>(queryKeys.plugins)?.packages.demo?.bindings['herdr-app']
        ?.sync,
    ).toBeUndefined();
  });

  it('turns a group off in one request and shows every package off at once', async () => {
    const client = new QueryClient();
    client.setQueryData(queryKeys.plugins, {
      targetDefinitions: [],
      packages: {
        a: { bindings: { 'herdr-app': { id: 'a' } } },
        b: { bindings: { 'herdr-app': { id: 'b' } } },
        c: { bindings: { 'herdr-app': { id: 'c' } } },
      },
      hosts: [],
    });
    const hook = renderHook(() => usePluginsFlow({ t, refresh: vi.fn(), onPreviewed: vi.fn() }), {
      wrapper: queryWrapper(client),
    });
    vi.mocked(pluginsApi.preview).mockResolvedValue(
      plan(
        'r',
        { name: 'a', target: 'herdr-app', action: 'selection' },
        { name: 'b', target: 'herdr-app', action: 'selection' },
      ),
    );
    await act(() => hook.result.current.selectMany(['a', 'b'], false, 'group:a'));
    expect(pluginsApi.apply).toHaveBeenCalledWith(
      { action: 'disable', names: ['a', 'b'] },
      expect.anything(),
    );
    const packages = client.getQueryData<PluginInventory>(queryKeys.plugins)?.packages;
    expect(['a', 'b', 'c'].map((name) => packages?.[name]?.bindings['herdr-app']?.sync)).toEqual([
      false,
      false,
      undefined,
    ]);
  });

  it('saves this machine only: one enable and one disable request, with only the changed targets', async () => {
    const { now } = flow();
    await act(() =>
      now().selectLocal('demo', [
        { target: 'codex', selected: false },
        { target: 'claude', selected: true },
        { target: 'pi', selected: false },
      ]),
    );
    expect(vi.mocked(pluginsApi.apply).mock.calls.map(([request]) => request)).toEqual([
      { action: 'enable', name: 'demo', targets: ['claude'], machineLocal: true },
      { action: 'disable', name: 'demo', targets: ['codex', 'pi'], machineLocal: true },
    ]);
  });

  it("takes this machine's state from the plan, so a plain tick drops the tag at once", async () => {
    const client = new QueryClient();
    client.setQueryData(queryKeys.plugins, {
      targetDefinitions: [],
      packages: {
        demo: {
          bindings: { codex: { id: 'demo', sync: false, machineLocal: true, sharedSync: true } },
        },
      },
      hosts: [],
    });
    const hook = renderHook(() => usePluginsFlow({ t, refresh: vi.fn(), onPreviewed: vi.fn() }), {
      wrapper: queryWrapper(client),
    });
    vi.mocked(pluginsApi.preview).mockResolvedValue(
      plan('r', { binding: { id: 'demo', sync: true } }),
    );
    await act(() => hook.result.current.selectTarget('demo', 'codex', true));
    expect(
      client.getQueryData<PluginInventory>(queryKeys.plugins)?.packages.demo?.bindings.codex,
    ).toMatchObject({ sync: true, machineLocal: undefined, sharedSync: undefined });
  });

  it('does not apply a tick whose preview failed', async () => {
    vi.mocked(pluginsApi.preview).mockRejectedValue(new Error('blocked'));
    const { now, refresh } = flow();
    await act(() => now().selectTarget('demo', 'codex', true));
    expect(pluginsApi.apply).not.toHaveBeenCalled();
    expect(now().failure).toBe('blocked');
    expect(refresh).not.toHaveBeenCalled();
  });
});

describe('plugins flow rules', () => {
  it('acts on several packages only where each can take the action', () => {
    const inventory: PluginInventory = {
      targetDefinitions: [],
      packages: {
        on: { bindings: { codex: { id: 'on' } } },
        off: { bindings: { codex: { id: 'off', sync: false } } },
        cleaning: { bindings: { codex: { id: 'cleaning', sync: false, cleanup: true } } },
        moved: { bindings: { codex: { id: 'moved', contextChanged: true } } },
      },
      hosts: [],
    };
    const pending = [
      { name: 'on', targets: ['codex'] },
      { name: 'elsewhere', targets: ['codex'] },
    ];
    expect(bulkActions(inventory, ['on', 'off', 'cleaning', 'moved'], pending)).toEqual({
      off: ['off'],
      on: ['on'],
      removable: ['on', 'off', 'cleaning'],
      picks: [{ name: 'on', targets: ['codex'] }],
    });
  });

  it('groups the packages one source added, and leaves one alone in its source as it is', () => {
    const repo = 'https://github.com/owner/pixel/tree/main';
    const from = (source?: string, sourceRef?: string) => ({
      bindings: { 'herdr-app': { id: 'x', source, sourceRef } },
    });
    const inventory: PluginInventory = {
      targetDefinitions: [],
      packages: {
        'company-a': from(repo),
        solo: from('https://github.com/owner/solo'),
        'company-b': from(repo),
        pinned: from(repo, 'v1'),
        local: { bindings: { 'herdr-app': { id: 'local' } } },
      },
      hosts: [],
    };
    expect(groupBySource(inventory, ['company-a', 'solo', 'company-b', 'pinned', 'local'])).toEqual(
      [['company-a', 'company-b'], ['solo'], ['pinned'], ['local']],
    );
  });

  const keyed = {
    status: 'failed',
    message: 'claude command failed',
    messageKey: 'plugins.error.commandFailed',
  };

  it('translates a keyed failure once, however many targets share it', () => {
    expect(
      failureText(t, {
        result: {
          results: [
            { name: 'a', target: 'claude', ...keyed },
            { name: 'b', target: 'claude', ...keyed },
          ],
        },
        failure: 'claude command failed\nclaude command failed',
      }),
    ).toBe('plugins.error.commandFailed');
  });
  it('keeps every distinct failure, keyed or not', () => {
    expect(
      failureText(t, {
        result: {
          results: [
            { name: 'a', target: 'claude', ...keyed },
            {
              name: 'b',
              target: 'codex',
              status: 'failed',
              message: 'Native authentication required',
            },
          ],
        },
        failure: 'joined',
      }),
    ).toBe('plugins.error.commandFailed Native authentication required');
  });
  it("shows the server's failure as sent when no outcome failed, and none when it reports none", () => {
    expect(failureText(t, { result: null, failure: 'preview is stale' })).toBe('preview is stale');
    expect(
      failureText(t, {
        result: { results: [{ name: 'a', target: 'claude', ...keyed }] },
        failure: '',
      }),
    ).toBe('');
  });

  it('retains the checked release identity for batch verification after a partial check', () => {
    const binding = {
      id: 'demo',
      track: 'release' as const,
      tagPrefix: '',
      releaseTag: '1.2.3',
      commit: 'sha',
    };
    const updates = updatesFound(plan('r', { action: 'update-available', binding }));
    expect(updates.demo.codex).toMatchObject(binding);
    expect(checkedPlan({}, updates)?.changes[0].binding).toMatchObject(binding);
  });
  it("finds an update without a new version as version ''", () => {
    expect(
      updatesFound(plan('r', { action: 'update-available' }, { name: 'other', action: 'noop' })),
    ).toEqual({ demo: { codex: { version: '', commit: undefined } } });
  });

  const pending = { demo: { codex: { version: '1.1.0' }, claude: { version: '1.1.0' } } };
  const updating = plan('r', { action: 'update' }, { target: 'claude', action: 'update' });
  it('takes off an Agent whose final operation succeeded and keeps failed or unfinished updates', () => {
    for (const action of ['noop', 'update', 'install']) {
      const status = action === 'noop' ? 'unchanged' : 'installed';
      const reviewed = plan('r', { action }, { target: 'claude', action: 'update' });
      const response = {
        result: {
          results: [
            { name: 'demo', target: 'codex', status },
            { name: 'demo', target: 'claude', status: 'failed' },
          ],
        },
        failure: 'native failure',
      };
      expect(updatesLeft(pending, reviewed, response)).toEqual({
        demo: { claude: { version: '1.1.0' } },
      });
    }
    const replacing = plan('r', { action: 'remove' }, { action: 'install' });
    for (const tail of ['failed', 'not run', 'installed']) {
      const results = [{ name: 'demo', target: 'codex', status: 'removed' }];
      if (tail !== 'not run') results.push({ name: 'demo', target: 'codex', status: tail });
      const expected = tail === 'installed' ? { demo: { claude: { version: '1.1.0' } } } : pending;
      expect
        .soft(
          updatesLeft(pending, replacing, {
            result: { results },
            failure: tail === 'installed' ? '' : 'native failure',
          }),
          tail,
        )
        .toEqual(expected);
    }
  });
  it('takes off a Herdr mod updated while its panel could not be added', () => {
    const note = 'Herdr is not open on this computer, so the panel was not added.';
    const added = { ...plan('r', { target: 'herdr-app', action: 'update' }), herdrNote: note };
    expect(
      updatesLeft({ demo: { 'herdr-app': { version: '1.1.0' } } }, added, {
        result: {
          results: [
            { name: 'demo', target: 'herdr-app', status: 'installed' },
            { name: 'demo', target: 'herdr-app', status: 'skipped', message: note },
          ],
        },
        failure: '',
      }),
    ).toEqual({ demo: {} });
  });
  it('keeps an Agent whose update was skipped', () => {
    expect(
      updatesLeft(pending, updating, {
        result: { results: [{ name: 'demo', target: 'codex', status: 'skipped' }] },
        failure: '',
      }),
    ).toEqual(pending);
  });
  it('keeps every Agent when the apply stopped before any ran', () => {
    expect(updatesLeft(pending, updating, { result: null, failure: 'preview is stale' })).toEqual(
      pending,
    );
  });

  const inventory: PluginInventory = {
    targetDefinitions: [
      { target: 'omo', label: 'omo', project: false, operations: ['add', 'sync'], npm: true },
      { target: 'codex', label: 'Codex', project: false, operations: ['add', 'sync'] },
    ],
    packages: {
      demo: { bindings: { codex: { id: 'demo@market', sync: false } } },
      driver: { bindings: { omo: { id: 'npm:@scope/driver' } } },
      // Skillshare installs this one from its source, even though only a Pi target has it.
      powers: {
        source: 'owner/powers',
        bindings: { omo: { id: 'local:/state/powers/content', source: 'owner/powers' } },
      },
      unbound: { bindings: {} },
    },
    hosts: [
      {
        target: 'codex',
        version: '0.154',
        status: 'ready',
        installed: [{ id: 'demo@market', version: '2.0.0', enabled: true }],
      },
    ],
  };

  it('lists what Sync would do when a tick differs from what the Agent has', () => {
    expect(syncTodo(inventory)).toEqual([{ name: 'demo', target: 'codex', word: 'uninstall' }]);
    expect(syncTodo(undefined)).toEqual([]);
  });
  it('calls a package Pi installs itself, bound only to Pi targets, a Pi package', () => {
    expect(
      ['demo', 'driver', 'powers', 'unbound', 'gone'].filter(piPackageTest(inventory)),
    ).toEqual(['driver']);
  });
  it('counts an npm: package an Oh My Pi account installs as a Pi package', () => {
    const accounts: PluginInventory = {
      packages: {
        tool: {
          source: 'npm:tool',
          bindings: {
            pi: { id: 'npm:tool' },
            'omp-work': { id: 'tool@skillshare-1', source: 'npm:tool' },
          },
        },
      },
      hosts: [],
      targetDefinitions: [
        { target: 'pi', label: 'Pi', project: true, operations: [], npm: true },
        {
          target: 'omp-work',
          label: 'omp-work',
          project: false,
          operations: [],
          npm: true,
          agent: 'omp',
        },
      ],
    };
    expect(['tool'].filter(piPackageTest(accounts))).toEqual(['tool']);
  });
  it('calls a package bound only to the Herdr app a Herdr package', () => {
    const herdr: PluginInventory = {
      packages: {
        lantern: { bindings: { 'herdr-app': { id: 'lantern' } } },
        mixed: { bindings: { 'herdr-app': { id: 'mixed' }, codex: { id: 'mixed@m' } } },
        unbound: { bindings: {} },
      },
      hosts: [],
    };
    expect(['lantern', 'mixed', 'unbound', 'gone'].filter(herdrPackageTest(herdr))).toEqual([
      'lantern',
    ]);
  });
  it('folds an import away with the version its Agent reports, not the one recorded at import', () => {
    const imported: PluginInventory = {
      packages: {
        demo: { bindings: { codex: { id: 'demo@market', imported: true, version: '0.3.0' } } },
      },
      hosts: [
        {
          target: 'codex',
          version: '1',
          status: 'ready',
          installed: [{ id: 'demo@market', version: '0.4.1', enabled: true }],
        },
      ],
    };
    const { idle } = reviewChanges(
      plan('r', {
        action: 'noop',
        binding: { id: 'demo@market', imported: true, version: '0.3.0' },
      }),
      imported,
    );
    expect(idle).toEqual([{ name: 'demo', target: 'codex', version: '0.4.1' }]);
  });
  it('splits a preview into what it changes and what it leaves alone, with the version each has', () => {
    const { active, idle } = reviewChanges(
      plan(
        'r',
        { action: 'update' },
        { action: 'noop' },
        {
          name: 'driver',
          target: 'omo',
          action: 'noop',
          binding: { id: 'npm:@scope/driver', version: '3.0.0' },
        },
      ),
      inventory,
    );
    expect(active.map((c) => c.action)).toEqual(['update']);
    expect(idle).toEqual([
      { name: 'demo', target: 'codex', version: '2.0.0' },
      { name: 'driver', target: 'omo', version: '3.0.0' },
    ]);
  });
  it('puts failed outcomes first, joins Agents that ended the same way and drops the unchanged', () => {
    const runs = changedRuns(t, [
      { name: 'kept', target: 'claude', status: 'unchanged' },
      { name: 'demo', target: 'claude', status: 'installed' },
      { name: 'demo', target: 'codex', status: 'installed' },
      { name: 'bad', target: 'codex', status: 'failed', message: 'Native authentication required' },
    ]);
    expect(runs.map((r) => [r.name, r.status, r.targets, r.note])).toEqual([
      ['bad', 'failed', ['codex'], 'Native authentication required'],
      ['demo', 'installed', ['claude', 'codex'], ''],
    ]);
  });
});

it('keeps the chosen declaration name in single and batch import requests', () => {
  const inventory: PluginInventory = {
    hosts: [],
    packages: {
      bar: { bindings: { pi: { id: '', imported: true } } },
      other: { bindings: { pi: { id: '', imported: true } } },
      managed: { bindings: { pi: { id: 'npm:managed' } } },
    },
  };
  expect(importPackageNames(inventory, 'pi')).toEqual(['bar', 'other']);
  expect(importRequest('pi', 'npm:foo', 'bar')).toEqual({
    action: 'import',
    from: 'pi',
    plugin: 'npm:foo',
    name: 'bar',
  });
  expect(importRequest('pi', 'npm:new', '')).toEqual({
    action: 'import',
    from: 'pi',
    plugin: 'npm:new',
  });
  expect(importPackageNames(inventory, 'claude')).toEqual([]);
});

it('asks to share the native ID only when the import is shared', () => {
  expect(importRequest('claude', 'a@m', '', true)).toEqual({
    action: 'import',
    from: 'claude',
    plugin: 'a@m',
    share: true,
  });
  expect(importRequest('claude', 'a@m', '', false)).not.toHaveProperty('share');
});

it('leaves the declaration name unset unless explicitly selected', () => {
  expect(importRequest('claude', 'a@m')).toEqual({
    action: 'import',
    from: 'claude',
    plugin: 'a@m',
  });
  expect(importRequest('claude', 'b@m')).toEqual({
    action: 'import',
    from: 'claude',
    plugin: 'b@m',
  });
});

it('keeps unchanged recipe guidance visible in preview and completed outcomes', () => {
  const note = {
    name: 'demo',
    target: 'codex',
    guidance: true,
    message: 'Shared recipe moved; plugin unimport then sync.',
    messageKey: 'plugins.note.importRecipeChanged',
  };
  const preview = reviewChanges(plan('r', { ...note, action: 'noop' }));
  expect(preview.active).toHaveLength(1);
  expect(preview.idle).toHaveLength(0);
  expect(changedRuns(t, [{ ...note, status: 'unchanged' }])).toMatchObject([
    { name: 'demo', status: 'unchanged', note: 'plugins.note.importRecipeChanged' },
  ]);
});

it.each([undefined, false])(
  'folds an incidental noop message away without guidance: %s',
  (guidance) => {
    const note = {
      name: 'demo',
      target: 'omp',
      guidance,
      message: 'Removes this scope registration.',
    };
    const preview = reviewChanges(plan('r', { ...note, action: 'noop' }));
    expect(preview.active).toEqual([]);
    expect(preview.idle).toEqual([{ name: 'demo', target: 'omp' }]);
    expect(changedRuns(t, [{ ...note, status: 'unchanged' }])).toEqual([]);
  },
);
