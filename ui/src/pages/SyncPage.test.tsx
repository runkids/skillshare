import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError } from '../api/client';
import type { Target } from '../api/client';
import { mcpApi } from '../api/mcp';
import { ToastProvider } from '../components/Toast';
import { I18nProvider } from '../i18n';
import SyncPage from './SyncPage';

vi.mock('../api/client', async (load) => ({
  ...(await load<typeof import('../api/client')>()),
  api: {
    listTargets: vi.fn(),
    listProjects: vi.fn(() => Promise.resolve({ projects: [] })),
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
    missingSkillCount: 0,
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

  it('says a kept project target that declares no skills only prunes', async () => {
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [target('app@claude', { exclude: ['*'], project: '/home/me/app' }), target('mine')],
      sourceSkillCount: 3,
    });
    vi.mocked(api.diff).mockResolvedValue({
      ...(await api.diff()),
      folder_conflicts: [
        {
          path: '/home/me/app/.claude/skills',
          targets: ['app@claude', 'mine'],
          keep: 'app@claude',
          stop: ['mine'],
          keep_writes_no_skills: true,
        },
      ],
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
    expect(
      await screen.findByText(
        /app@claude syncs no skills to .*app\/\.claude\/skills, so each sync prunes what mine links there\./,
      ),
    ).toBeInTheDocument();
    const columns = await screen.findAllByRole('columnheader');
    expect(columns[0]).toHaveTextContent('app@claude · syncs no skills, prunes');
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

  it('narrows the list to one project or to the global targets', async () => {
    const user = userEvent.setup();
    // jsdom has no scrollIntoView, which the dropdown calls on its focused option.
    HTMLElement.prototype.scrollIntoView = vi.fn();
    const changes = { claude: 'everywhere', 'web@claude': 'web-only', 'api@claude': 'api-only' };
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: Object.keys(changes).map((name) => target(name)),
      sourceSkillCount: 3,
    });
    vi.mocked(api.diff).mockResolvedValue({
      diffs: Object.entries(changes).map(([name, skill]) => ({
        target: name,
        items: [{ skill, action: 'link', reason: 'new' }],
      })),
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
    } as never);
    renderPage();

    const [filter] = await screen.findAllByRole('combobox');
    await user.click(filter);
    await user.click(screen.getByRole('option', { name: /^web/ }));
    expect(screen.getByText('web-only')).toBeInTheDocument();
    expect(screen.queryByText('api-only')).not.toBeInTheDocument();
    expect(screen.queryByText('everywhere')).not.toBeInTheDocument();

    await user.click(filter);
    await user.click(screen.getByRole('option', { name: /^Global/ }));
    expect(screen.getByText('everywhere')).toBeInTheDocument();
    expect(screen.queryByText('web-only')).not.toBeInTheDocument();
  });

  it("keeps a project's MCP changes under that project, even one with no skills, not under Global", async () => {
    const user = userEvent.setup();
    HTMLElement.prototype.scrollIntoView = vi.fn();
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [target('claude'), target('web@claude')],
      sourceSkillCount: 1,
    });
    vi.mocked(api.diff).mockResolvedValue({
      diffs: ['claude', 'web@claude'].map((name) => ({
        target: name,
        items: [{ skill: `${name}-skill`, action: 'link', reason: 'new' }],
      })),
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
    } as never);
    vi.mocked(api.listProjects).mockResolvedValue({
      projects: [{ root: '~/code/site', path: '/home/me/code/site', name: 'web' }],
    } as never);
    const change = (name: string, path: string, root?: string) => ({
      target: 'claude',
      path,
      name,
      root,
      action: 'add',
    });
    vi.mocked(mcpApi.list).mockResolvedValue({
      paths: {},
      source: { targets: [], servers: {} },
      plan: {
        changes: [
          change('global-server', '/home/me/.claude.json'),
          change('site-server', '/home/me/code/site/.mcp.json', '~/code/site'),
          // A folder added for MCP alone: no skills project, so no target names it.
          change('blog-server', '/home/me/code/blog/.mcp.json', '~/code/blog'),
          // Another folder named web: its own scope, not the web project's.
          change('other-web-server', '/home/me/other/web/.mcp.json', '~/other/web'),
        ],
        blocked: false,
        revision: 'r',
        sourcePath: 'config.yaml',
      },
    } as never);
    renderPage();

    const [filter] = await screen.findAllByRole('combobox');
    await user.click(filter);
    await user.click(screen.getByRole('option', { name: /^web/ }));
    expect(await screen.findByText('site-server')).toBeInTheDocument();
    expect(screen.queryByText('global-server')).not.toBeInTheDocument();
    expect(screen.queryByText('other-web-server')).not.toBeInTheDocument();

    await user.click(filter);
    await user.click(screen.getByRole('option', { name: /^other\/web/ }));
    expect(screen.getByText('other-web-server')).toBeInTheDocument();
    expect(screen.queryByText('site-server')).not.toBeInTheDocument();

    await user.click(filter);
    await user.click(screen.getByRole('option', { name: /^Global/ }));
    expect(screen.getByText('global-server')).toBeInTheDocument();
    expect(screen.queryByText('site-server')).not.toBeInTheDocument();
    expect(screen.queryByText('blog-server')).not.toBeInTheDocument();

    await user.click(filter);
    await user.click(screen.getByRole('option', { name: /^blog/ }));
    expect(screen.getByText('blog-server')).toBeInTheDocument();
    expect(screen.queryByText('site-server')).not.toBeInTheDocument();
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

  it('drops the skills checkbox once only the budget warning is left', async () => {
    vi.mocked(api.sync).mockImplementation(async () => {
      vi.mocked(api.diff).mockResolvedValue({
        diffs: [{ target: 'codex', items: [] }],
        ignored_count: 0,
        ignored_skills: [],
        ignore_root: '',
        ignore_repos: [],
      } as never);
      return {
        results: [{ target: 'codex', status: 'merged' }],
        context_cost: {
          groups: [],
          warnings: [
            { type: 'on_demand', target: 'codex', actual: 2000, budget: 1000, top_offenders: [] },
          ],
        },
      } as never;
    });
    await run();
    expect(await screen.findByText(/2\.0K \/ 1\.0K tokens/)).toBeInTheDocument();
    expect(screen.queryByRole('checkbox', { name: 'Skills' })).not.toBeInTheDocument();
  });
});

describe('Sync page items a sync leaves alone', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [target('claude')],
      sourceSkillCount: 3,
    });
    vi.mocked(api.diffExtras).mockResolvedValue({ extras: [] });
    vi.mocked(api.listLog).mockResolvedValue({ entries: [] } as never);
    vi.mocked(mcpApi.list).mockResolvedValue({
      paths: {},
      source: { targets: [], servers: {} },
    } as never);
  });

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

  it('names an agent that exists only in a target and offers to collect it', async () => {
    vi.mocked(api.diff).mockResolvedValue({
      diffs: [
        {
          target: 'claude',
          items: [{ skill: 'helper.md', action: 'local', kind: 'agent', reason: 'local only' }],
        },
      ],
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
    } as never);
    renderPage();
    expect(await screen.findByText("1 agent in claude isn't in your source")).toBeInTheDocument();
    expect(screen.getByText('helper')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Collect into source' })).toBeInTheDocument();
  });

  it('lists a new skill in a plain _ folder apart from its namesake', async () => {
    const paths = ['_drafts/a', 'drafts/a', '_team/a'];
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: paths.map((relPath) => ({
        kind: 'skill',
        flatName: relPath.replace('/', '__'),
        relPath,
        isInRepo: relPath === '_team/a',
      })),
    } as never);
    vi.mocked(api.diff).mockResolvedValue({
      diffs: [
        {
          target: 'claude',
          items: paths.map((p) => ({ skill: p.replace('/', '__'), action: 'link', reason: 'new' })),
        },
      ],
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
    } as never);
    renderPage();
    for (const name of ['_drafts/a', 'drafts/a', 'team/a'])
      expect(await screen.findByText(name)).toBeInTheDocument();
  });

  it('counts ignored skills by their file and links to its rules', async () => {
    vi.mocked(api.diff).mockResolvedValue({
      diffs: [],
      ignored_count: 2,
      ignored_skills: ['pack/skills/a', 'pack/skills/b'],
      ignore_root: '',
      ignore_repos: [],
    });
    renderPage();
    expect(await screen.findByText('2 skills skipped by your .skillignore')).toBeInTheDocument();
    expect(screen.getByText('All from pack; no target gets them.')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'See rules' })).toHaveAttribute(
      'href',
      '/config?tab=skillignore',
    );
  });
});
