import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { hooksApi, type HookInventory, type HookPreview } from '../../api/hooks';
import { ApiError } from '../../api/http';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import HooksBlockDialog from './HooksBlockDialog';
import HooksDropDialog from './HooksDropDialog';
import HooksScope from './HooksScope';
import type { ModelHook } from './hooksModel';

vi.mock('../../api/hooks', async (load) => ({
  ...(await load<typeof import('../../api/hooks')>()),
  hooksApi: {
    catalog: vi.fn(),
    native: vi.fn(),
    runs: vi.fn(),
    previewRestore: vi.fn(),
    restore: vi.fn(),
    preview: vi.fn(),
    configure: vi.fn(),
    previewDrop: vi.fn(),
    applyDrop: vi.fn(),
  },
}));

const wrap = (node: ReactNode) =>
  render(
    <MemoryRouter>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>
          <ToastProvider>{node}</ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );

const hook = (id: string, path: string) =>
  ({ id, path, key: 'claude', agent: 'claude' }) as ModelHook;
const preview = (blocked: boolean) =>
  ({ revision: 'rev-1', blocked, changes: [], files: [] }) as unknown as HookPreview;

beforeEach(() => vi.resetAllMocks());

describe('removing another program’s hooks', () => {
  it('drops only the ticked files’ hooks, with the previewed revision, after the confirmation', async () => {
    const user = userEvent.setup();
    vi.mocked(hooksApi.previewDrop).mockImplementation(
      async (ids) => ({ ...preview(false), revision: `rev-${ids.join()}` }) as never,
    );
    vi.mocked(hooksApi.applyDrop).mockResolvedValue({ applied: ['/a'], backupIds: ['b'] });
    wrap(
      <HooksDropDialog
        title="Remove"
        hooks={[hook('one', '/a'), hook('two', '/b')]}
        accounts={{}}
        onClose={vi.fn()}
        onRemoved={vi.fn()}
      />,
    );
    await user.click(screen.getAllByRole('checkbox')[1]);
    const confirm = await screen.findByRole('button', { name: 'Remove 1 hook' });
    await waitFor(() => expect(confirm).toBeEnabled());
    expect(hooksApi.applyDrop).not.toHaveBeenCalled();
    await user.click(confirm);
    expect(hooksApi.applyDrop).toHaveBeenCalledWith(['one'], 'rev-one');
  });

  it('previews again when the files changed, and reports nothing as removed', async () => {
    const user = userEvent.setup();
    const onRemoved = vi.fn();
    vi.mocked(hooksApi.previewDrop).mockResolvedValue(preview(false) as never);
    vi.mocked(hooksApi.applyDrop).mockRejectedValue(new ApiError(409, 'stale'));
    wrap(
      <HooksDropDialog
        title="Remove"
        hooks={[hook('one', '/a')]}
        accounts={{}}
        onClose={vi.fn()}
        onRemoved={onRemoved}
      />,
    );
    const confirm = await screen.findByRole('button', { name: 'Remove 1 hook' });
    await waitFor(() => expect(confirm).toBeEnabled());
    await user.click(confirm);
    await waitFor(() => expect(hooksApi.previewDrop).toHaveBeenCalledTimes(2));
    expect(screen.getByRole('alert')).toHaveTextContent('The files changed');
    expect(onRemoved).not.toHaveBeenCalled();
  });
});

describe('a removal that stopped part way', () => {
  it('leads to the backups of what was written instead of asking again', async () => {
    const user = userEvent.setup();
    const onRemoved = vi.fn();
    vi.mocked(hooksApi.previewDrop).mockResolvedValue(preview(false) as never);
    vi.mocked(hooksApi.applyDrop).mockRejectedValue(
      new ApiError(409, 'second file failed', {
        data: { result: { applied: ['/a'], backupIds: ['b'] } },
      }),
    );
    wrap(
      <HooksDropDialog
        title="Remove"
        hooks={[hook('one', '/a'), hook('two', '/b')]}
        accounts={{}}
        onClose={vi.fn()}
        onRemoved={onRemoved}
      />,
    );
    const confirm = await screen.findByRole('button', { name: 'Remove 2 hooks' });
    await waitFor(() => expect(confirm).toBeEnabled());
    await user.click(confirm);
    await waitFor(() => expect(onRemoved).toHaveBeenCalledWith(2, true, ['b']));
    expect(hooksApi.previewDrop).toHaveBeenCalledTimes(1);
  });
});

describe('blocking a program', () => {
  const rule = { command: '/x.sh' };
  const open = () =>
    wrap(<HooksBlockDialog name="x" rules={[rule]} onClose={vi.fn()} onBlocked={vi.fn()} />);

  it('writes only after the confirmation, with the previewed revision', async () => {
    const user = userEvent.setup();
    vi.mocked(hooksApi.preview).mockResolvedValue(preview(false) as never);
    vi.mocked(hooksApi.configure).mockResolvedValue({ applied: [], backupIds: [] });
    open();
    const confirm = await screen.findByRole('button', { name: 'Block' });
    await waitFor(() => expect(confirm).toBeEnabled());
    expect(hooksApi.configure).not.toHaveBeenCalled();
    await user.click(confirm);
    expect(hooksApi.configure).toHaveBeenCalledWith({ block: [rule] }, 'rev-1', true);
  });

  it('saves the rule without a sync while the plan is blocked', async () => {
    const user = userEvent.setup();
    vi.mocked(hooksApi.preview).mockResolvedValue(preview(true) as never);
    vi.mocked(hooksApi.configure).mockResolvedValue({ applied: [], backupIds: [] });
    open();
    await user.click(await screen.findByRole('button', { name: 'Save the rule only' }));
    expect(hooksApi.configure).toHaveBeenCalledWith({ block: [rule] }, 'rev-1', false);
  });
});

describe('undoing a removal from several files', () => {
  it('keeps asking until every file is back', async () => {
    const user = userEvent.setup();
    const paths = ['/a.json', '/b.json'];
    vi.mocked(hooksApi.catalog).mockResolvedValue({});
    vi.mocked(hooksApi.runs).mockResolvedValue({ dates: [], hooks: {}, groups: {} });
    vi.mocked(hooksApi.native).mockResolvedValue({
      recorded: true,
      modified: {},
      hooks: paths.map((path, i) => ({
        id: path,
        path,
        target: ['claude', 'codex'][i],
        event: 'Stop',
        commands: ['tool-hook stop'],
        program: 'tool-hook',
        rule: { command: 'tool-hook *' },
        group: 'program::tool-hook',
        removable: true,
      })),
    });
    vi.mocked(hooksApi.previewDrop).mockResolvedValue(preview(false) as never);
    vi.mocked(hooksApi.applyDrop).mockResolvedValue({ applied: paths, backupIds: ['b1', 'b2'] });
    vi.mocked(hooksApi.previewRestore).mockResolvedValue(preview(false) as never);
    vi.mocked(hooksApi.restore).mockResolvedValue({ applied: [], backupIds: [] } as never);
    const data = {
      source: { path: '/s.yaml', configPath: '/s.yaml', entries: {} },
      targets: [],
      paths: {},
      plan: { revision: 'r', fingerprint: 'f', sourcePath: '', blocked: false, changes: [] },
      previewError: '',
      backups: paths.map((path, i) => ({
        id: `b${i + 1}`,
        path,
        target: 'claude',
        time: '2026-12-31T00:00:00Z',
      })),
      unmanaged: [],
    } as unknown as HookInventory;
    wrap(<HooksScope data={data} />);
    await user.click((await screen.findAllByRole('button', { name: /^tool-hook/ }))[0]);
    await user.click((await screen.findAllByRole('button', { name: /^Remove/ })).at(-1)!);
    const confirm = await screen.findByRole('button', { name: 'Remove 2 hooks' });
    await waitFor(() => expect(confirm).toBeEnabled());
    await user.click(confirm);
    await user.click(await screen.findByRole('button', { name: 'Undo' }));
    for (const left of [2, 1]) {
      await waitFor(() => expect(screen.getAllByRole('radio')).toHaveLength(left));
      const restore = screen.getByRole('button', { name: 'Restore this file' });
      await waitFor(() => expect(restore).toBeEnabled());
      await user.click(restore);
    }
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(vi.mocked(hooksApi.restore).mock.calls.map(([id]) => id)).toEqual(['b1', 'b2']);
  });
});
