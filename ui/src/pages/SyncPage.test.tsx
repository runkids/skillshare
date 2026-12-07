import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError, type ListingChange, type SyncResponse } from '../api/client';
import type { Target } from '../api/client';
import { mcpApi } from '../api/mcp';
import { ToastProvider } from '../components/Toast';
import { I18nProvider } from '../i18n';
import SyncPage from './SyncPage';

vi.mock('../api/client', async (load) => ({
  ...(await load<typeof import('../api/client')>()),
  api: {
    listTargets: vi.fn(),
    listSkills: vi.fn(() => Promise.resolve({ resources: [] })),
    getSyncMatrix: vi.fn(() => Promise.resolve({ entries: [] })),
    diff: vi.fn(),
    diffExtras: vi.fn(),
    listLog: vi.fn(),
    skillsOffPreview: vi.fn(),
    updateTarget: vi.fn(),
    sync: vi.fn(),
    syncExtras: vi.fn(),
  },
}));
vi.mock('../api/mcp', async (load) => ({
  ...(await load<typeof import('../api/mcp')>()),
  mcpApi: { list: vi.fn() },
}));
vi.mock('../api/mcpCheck', () => ({
  mcpCheckApi: { costs: vi.fn(() => Promise.resolve({ budget: 0, groups: [] })) },
}));
vi.mock('../api/hooks', async (load) => ({
  ...(await load<typeof import('../api/hooks')>()),
  hooksApi: { list: vi.fn(() => Promise.reject(new Error('offline'))) },
}));

const target = (name: string, over: Partial<Target> = {}) =>
  ({
    name,
    path: '/home/me/.agents/skills',
    mode: 'merge',
    targetNaming: 'flat',
    status: 'merged',
    linkedCount: 3,
    localCount: 0,
    include: [],
    exclude: [],
    expectedSkillCount: 3,
    skillsEnabled: true,
    ...over,
  }) as Target;

describe('Sync page folder conflicts', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [target('codex'), target('universal')],
      sourceSkillCount: 3,
    });
    vi.mocked(api.diff).mockResolvedValue({
      diffs: [],
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
      folder_conflicts: [
        {
          path: '/home/me/.agents/skills',
          targets: ['codex', 'universal'],
          keep: 'universal',
          stop: ['codex'],
        },
      ],
    });
    vi.mocked(api.diffExtras).mockResolvedValue({ extras: [] });
    vi.mocked(api.listLog).mockResolvedValue({ entries: [] } as never);
    vi.mocked(mcpApi.list).mockResolvedValue({
      paths: {},
      source: { targets: [], servers: {} },
    } as never);
    vi.mocked(api.skillsOffPreview).mockResolvedValue({
      remove: [],
      keep: [],
      sharedWith: 'universal',
    });
    vi.mocked(api.updateTarget).mockResolvedValue({ success: true });
  });

  it('shows a pending source migration even without MCP file changes', async () => {
    vi.mocked(mcpApi.list).mockResolvedValue({
      ...(await mcpApi.list()),
      plan: {
        changes: [],
        blocked: false,
        migrates: true,
        revision: 'r',
        sourcePath: 'config.yaml',
      },
    });
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <SyncPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    expect(await screen.findByRole('button', { name: 'Sync 1 change' })).toBeEnabled();
    expect(screen.getByText('Migrate MCP source settings')).toBeInTheDocument();
    expect(screen.queryByText(/No targets yet|Nothing to sync/)).not.toBeInTheDocument();
  });

  it('names the targets that undo each other and stops skills for the one to drop', async () => {
    const user = userEvent.setup();
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <SyncPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    expect(
      await screen.findByText(
        /codex and universal sync skills to the same folder .*\.agents\/skills with different settings, so each sync undoes the other\./,
      ),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Stop syncing skills for codex' }));
    await user.click(await screen.findByRole('button', { name: 'Stop syncing' }));
    await waitFor(() =>
      expect(api.updateTarget).toHaveBeenCalledWith('codex', { skills_enabled: false }),
    );
  });

  it('lists only the settings that differ, keep target first, and links the one to change', async () => {
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [
        target('codex', { mode: 'copy', exclude: ['feature-radar*'] }),
        target('universal'),
      ],
      sourceSkillCount: 3,
    });
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <SyncPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    const columns = await screen.findAllByRole('columnheader');
    expect(columns.map((c) => c.textContent)).toEqual(['universal · keeps writing', 'codex']);
    expect(screen.getAllByRole('rowheader').map((r) => r.textContent)).toEqual([
      'Sync mode',
      'Filters',
    ]);
    const cells = screen.getAllByRole('cell').map((c) => c.textContent);
    expect(cells).toEqual(['merge', 'copy', 'all skills', 'excludes feature-radar*']);
    expect(screen.getByRole('link', { name: 'codex' })).toHaveAttribute('href', '/targets/codex');
  });
});

describe('Sync page last sync', () => {
  const renderPage = () =>
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <SyncPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [target('codex')],
      sourceSkillCount: 3,
    });
    vi.mocked(api.diff).mockResolvedValue({
      diffs: [],
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
    });
    vi.mocked(api.diffExtras).mockResolvedValue({ extras: [] });
    vi.mocked(mcpApi.list).mockResolvedValue({
      paths: {},
      source: { targets: [], servers: {} },
    } as never);
  });

  it('shows targets with the same changes once and offers to discard only skills never synced anywhere', async () => {
    const user = userEvent.setup();
    const skill = (flatName: string) => ({
      name: flatName,
      kind: 'skill',
      flatName,
      relPath: flatName,
      sourcePath: '',
      isInRepo: true,
    });
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [target('codex'), target('cursor')],
      sourceSkillCount: 2,
    });
    vi.mocked(api.diff).mockResolvedValue({
      diffs: ['codex', 'cursor'].map((name) => ({
        target: name,
        items: [
          { skill: 'fresh', action: 'link', reason: 'new' },
          { skill: 'old', action: 'link', reason: 'new' },
        ],
      })),
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
    } as never);
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [skill('fresh'), skill('old')],
    } as never);
    // old is already in claude, so only fresh has never been synced.
    const entry = (s: string, target: string) => ({
      skill: s,
      target,
      status: 'synced',
      reason: '',
    });
    vi.mocked(api.getSyncMatrix).mockResolvedValue({
      entries: [
        entry('fresh', 'codex'),
        entry('fresh', 'cursor'),
        entry('old', 'codex'),
        entry('old', 'cursor'),
        entry('old', 'claude'),
      ],
    } as never);
    renderPage();

    await user.click(await screen.findByRole('button', { name: 'Discard all' }));
    const dialog = await screen.findByRole('dialog');
    expect(dialog).toHaveTextContent('fresh');
    expect(dialog).not.toHaveTextContent('old');
  });

  it('does not offer Discard all for a skill a symlink-mode target already exposes', async () => {
    const skill = (flatName: string) => ({
      name: flatName,
      kind: 'skill',
      flatName,
      relPath: flatName,
      sourcePath: '',
      isInRepo: true,
    });
    const warning = `Target 'codex': skipped broken because SKILL.md name "different" does not match directory name "broken"`;
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [target('codex', { targetNaming: 'standard' })],
      sourceSkillCount: 2,
    });
    vi.mocked(api.diff).mockResolvedValue({
      diffs: [
        {
          target: 'codex',
          skippedCount: 1,
          namingSkippedCount: 1,
          warnings: [warning],
          items: [
            { skill: 'fresh', action: 'link', reason: 'new' },
            { skill: '(skill selection)', action: 'skip', reason: warning },
          ],
        },
      ],
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
    } as never);
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [skill('fresh'), skill('broken')],
    } as never);
    // claude links the whole source folder, so fresh is already live there.
    vi.mocked(api.getSyncMatrix).mockResolvedValue({
      entries: [
        { skill: 'fresh', target: 'codex', status: 'synced', reason: '' },
        {
          skill: 'fresh',
          target: 'claude',
          status: 'na',
          reason: 'symlink mode — filters not applicable',
          reasonCode: 'sync_matrix.symlink_filters_not_applicable',
        },
        { skill: 'broken', target: 'codex', status: 'synced', reason: '' },
      ],
    } as never);
    renderPage();

    expect(await screen.findByText(/Sync 1 change/)).toBeInTheDocument();
    await waitFor(() => expect(api.getSyncMatrix).toHaveBeenCalled());
    await new Promise((r) => setTimeout(r, 50));
    expect(screen.queryByRole('button', { name: 'Discard all' })).toBeNull();
  });
});

describe('Sync page skill listing settings', () => {
  const sync = { ...({} as SyncResponse), results: [], ignored_count: 0, ignored_skills: [] };
  const change = (over: Partial<ListingChange>): ListingChange => ({
    targets: ['codex'],
    file: '/home/me/.codex/config.toml',
    key: 'skills.max_context_tokens',
    action: 'add',
    value: '3000',
    ...over,
  });

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [target('codex')],
      sourceSkillCount: 3,
    });
    vi.mocked(api.diff).mockResolvedValue({
      diffs: [{ target: 'codex', items: [{ skill: 'fresh', action: 'link', reason: 'new' }] }],
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
    } as never);
    vi.mocked(api.diffExtras).mockResolvedValue({ extras: [] });
    vi.mocked(api.listLog).mockResolvedValue({ entries: [] } as never);
    vi.mocked(mcpApi.list).mockResolvedValue({
      paths: {},
      source: { targets: [], servers: {} },
    } as never);
  });

  const run = async () => {
    const user = userEvent.setup();
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <SyncPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click(await screen.findByRole('button', { name: 'Sync 1 change' }));
  };

  it('lists the keys a sync wrote and hides the ones already in place', async () => {
    vi.mocked(api.sync).mockResolvedValue({
      ...sync,
      listing_settings: {
        applied: true,
        changes: [
          change({}),
          change({
            targets: ['claude'],
            file: '/home/me/.claude/settings.json',
            key: 'skillListingBudgetFraction',
            action: 'unchanged',
            value: '0.005',
            current: '0.005',
          }),
        ],
      },
    });
    await run();
    expect(await screen.findByText(/skills\.max_context_tokens/)).toBeInTheDocument();
    expect(screen.queryByText(/skillListingBudgetFraction/)).toBeNull();
  });

  it('shows the sync result and the failure when a listing key could not be written', async () => {
    const reason = 'skill listing limit: /home/me/.codex/config.toml must be a regular file';
    vi.mocked(api.sync).mockRejectedValue(
      new ApiError(500, reason, {
        code: 'internal',
        data: {
          error: reason,
          listing_error: reason,
          results: [{ target: 'codex', status: 'merged' }],
          warnings: ['other target warning'],
        },
      }),
    );
    await run();
    // The toast says it too, so the notice is the one that carries the reason.
    expect((await screen.findAllByText('Skill listing limit not written')).length).toBeGreaterThan(
      0,
    );
    expect(screen.getByText('other target warning')).toBeInTheDocument();
    // The failure shows once: as the notice, not again as a failed run.
    expect(screen.getAllByText(reason)).toHaveLength(1);
  });

  it('keeps showing any other failed sync as a failed run', async () => {
    vi.mocked(api.sync).mockRejectedValue(new ApiError(500, 'disk full', { code: 'internal' }));
    await run();
    expect(await screen.findByText('disk full')).toBeInTheDocument();
    expect(screen.queryByText('Skill listing limit not written')).toBeNull();
  });
});
