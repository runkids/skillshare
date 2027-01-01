import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { I18nProvider } from '../i18n';
import { ToastProvider } from '../components/Toast';
import UpdatePage, { countUpdates, isForceRetryable, isMergeable, updateUnits } from './UpdatePage';
import { api } from '../api/client';
import type { UpdateResultItem } from '../api/client';
import { queryKeys } from '../lib/queryKeys';

vi.mock('../api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      listSkills: vi.fn(),
      checkStream: vi.fn(),
      updateAllStream: vi.fn(),
      missingConfigEntries: vi.fn(),
      installFromConfig: vi.fn(),
      batchUninstall: vi.fn(),
      installBatch: vi.fn(),
      sync: vi.fn().mockResolvedValue({ results: [] }),
      diff: vi.fn(),
      listTargets: vi.fn(),
      getLocalChanges: vi.fn(),
    },
  };
});

function renderUpdatePage(
  kind: 'skill' | 'agent' = 'skill',
  queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  }),
) {
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter>
        <I18nProvider>
          <ToastProvider>
            <UpdatePage kind={kind} />
          </ToastProvider>
        </I18nProvider>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

async function findRow(name: string) {
  const row = (await screen.findByText(name, { selector: '.nm' })).closest('.ss-r');
  expect(row).not.toBeNull();
  return within(row as HTMLElement);
}

function cacheStatus(name: string, status: string) {
  localStorage.setItem(
    'skillshare.updateCheckCache.global',
    JSON.stringify({
      version: 2,
      items: { [name]: { status, checkedAt: new Date(Date.now() - 60_000).toISOString() } },
    }),
  );
}

const noResults = {
  results: [],
  summary: { updated: 0, upToDate: 0, blocked: 0, errors: 0, skipped: 0 },
};
const emptyDiff = {
  diffs: [],
  ignored_count: 0,
  ignored_skills: [],
  ignore_root: '',
  ignore_repos: [],
};

describe('UpdatePage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    vi.mocked(api.missingConfigEntries).mockResolvedValue({ entries: [], file: '.metadata.json' });
    vi.mocked(api.diff).mockResolvedValue(emptyDiff);
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [
        {
          name: 'claude',
          path: '/targets/claude',
          mode: 'merge',
          targetNaming: 'flat',
          status: 'merged',
          linkedCount: 1,
          localCount: 0,
          include: [],
          exclude: [],
          expectedSkillCount: 1,
          missingSkillCount: 0,
          skillsEnabled: true,
        },
      ],
      sourceSkillCount: 1,
    });
  });

  const nestedSkill = {
    name: 'agent-browser',
    kind: 'skill' as const,
    flatName: 'tools__agent-browser',
    relPath: 'tools/agent-browser',
    sourcePath: '/skills/tools/agent-browser',
    isInRepo: false,
    source: 'https://github.com/vercel-labs/agent-browser/skills/agent-browser',
    type: 'github-subdir',
  };

  it('sends relative paths when updating nested GitHub-installed skills', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [nestedSkill],
    });
    vi.mocked(api.updateAllStream).mockImplementation((_onStart, _onResult, onDone) => {
      queueMicrotask(() => onDone(noResults));
      return { close: vi.fn() } as unknown as EventSource;
    });

    const user = userEvent.setup();
    renderUpdatePage();

    await user.click(await screen.findByRole('checkbox', { name: 'agent-browser' }));
    await user.click(screen.getByRole('button', { name: /update 1 selected/i }));

    expect(api.updateAllStream).toHaveBeenCalledWith(
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
      expect.any(Function),
      { names: ['tools/agent-browser'], kind: 'skill', force: false, all: true },
    );
  });

  it('updates a tracked repo once for all of its skills', async () => {
    const inRepo = (name: string) => ({
      ...nestedSkill,
      name,
      flatName: `_team__${name}`,
      relPath: `_team/${name}`,
      isInRepo: true,
      source: 'https://github.com/example/team',
    });
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [inRepo('lint'), inRepo('review')] });
    vi.mocked(api.updateAllStream).mockImplementation((_onStart, _onResult, onDone) => {
      queueMicrotask(() => onDone(noResults));
      return { close: vi.fn() } as unknown as EventSource;
    });

    const user = userEvent.setup();
    renderUpdatePage();

    await user.click(await screen.findByRole('button', { name: /update all/i }));

    expect(vi.mocked(api.updateAllStream).mock.calls[0][4]).toEqual({
      names: ['_team'],
      kind: 'skill',
      force: false,
      all: true,
    });
  });

  it('leaves skills found up to date or deleted upstream out of Update all', async () => {
    const current = {
      ...nestedSkill,
      name: 'review',
      flatName: 'tools__review',
      relPath: 'tools/review',
      sourcePath: '/skills/tools/review',
      source: 'https://github.com/example/review',
    };
    const gone = {
      ...current,
      name: 'gone',
      flatName: 'tools__gone',
      relPath: 'tools/gone',
      sourcePath: '/skills/tools/gone',
    };
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill, current, gone] });
    // A check reports each status; a cached stale status is not trusted, so this one is live.
    const reported = (name: string, status: string) => ({
      name,
      source: current.source,
      version: '1',
      status,
    });
    vi.mocked(api.checkStream).mockImplementation((_a, _b, _c, onDone) => {
      queueMicrotask(() =>
        onDone({
          tracked_repos: [],
          skills: [
            reported('tools/agent-browser', 'update_available'),
            reported('tools/review', 'up_to_date'),
            reported('tools/gone', 'stale'),
          ],
        }),
      );
      return { close: vi.fn() } as unknown as EventSource;
    });
    vi.mocked(api.updateAllStream).mockImplementation((_onStart, _onResult, onDone) => {
      queueMicrotask(() => onDone(noResults));
      return { close: vi.fn() } as unknown as EventSource;
    });

    const user = userEvent.setup();
    renderUpdatePage();
    await user.click(await screen.findByRole('button', { name: /check for updates/i }));
    await findRow('gone');
    await user.click(await screen.findByRole('button', { name: /update all/i }));

    expect(vi.mocked(api.updateAllStream).mock.calls[0][4]).toEqual({
      names: ['tools/agent-browser'],
      kind: 'skill',
      force: false,
      all: true,
    });
  });

  it('keeps a plain _ folder apart from its namesake in the folder filter', async () => {
    const installed = (relPath: string, isInRepo = false) => ({
      ...nestedSkill,
      name: relPath.split('/').pop()!,
      flatName: relPath.replace(/\//g, '__'),
      relPath,
      isInRepo,
    });
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [installed('_drafts/a'), installed('drafts/b'), installed('_team/c', true)],
    });
    // jsdom has no scrollIntoView, which the dropdown calls on its focused option.
    HTMLElement.prototype.scrollIntoView = vi.fn();
    const user = userEvent.setup();
    renderUpdatePage();

    await user.click(await screen.findByText('Folder', { selector: '[role=combobox] span' }));

    // _team is the tracked repo, so its folder reads as the repo name.
    expect(screen.getAllByRole('option').map((o) => o.textContent)).toEqual([
      'All3',
      '_drafts1',
      'drafts1',
      'team1',
    ]);
  });

  it('marks Update all as such, so a folder of skills is not replaced unasked', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: ['alpha', 'beta'].map((name) => ({
        ...nestedSkill,
        name,
        flatName: `pack__${name}`,
        relPath: `pack/${name}`,
        source: undefined,
        folderInstall: { path: 'pack', source: 'github.com/o/r/pack' },
      })),
    });
    vi.mocked(api.updateAllStream).mockImplementation((_onStart, onResult, onDone) => {
      onResult({
        name: 'pack',
        action: 'skipped',
        message: 'its source no longer has pack/alpha',
        isRepo: false,
      });
      onDone(noResults);
      return { close: vi.fn() } as unknown as EventSource;
    });

    const user = userEvent.setup();
    renderUpdatePage();
    const row = await findRow('pack');
    await user.click(screen.getByRole('button', { name: /^update all$/i }));
    await user.click(row.getByRole('button', { name: /more|actions/i }));
    await user.click(await screen.findByRole('menuitem', { name: /^update$/i }));

    const sent = vi.mocked(api.updateAllStream).mock.calls.map((call) => call[4]);
    expect(sent).toEqual([
      { names: ['pack'], kind: 'skill', force: false, all: true },
      { names: ['pack'], kind: 'skill', force: false },
    ]);
  });

  it('updates an agent repo as an agent, by its folder', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [
        {
          ...nestedSkill,
          kind: 'agent',
          name: 'helper',
          flatName: 'team___team__helper',
          relPath: 'team/_team/helper.md',
          isInRepo: true,
          repoPath: 'team/_team',
        },
      ],
    });
    vi.mocked(api.updateAllStream).mockImplementation((_onStart, _onResult, onDone) => {
      queueMicrotask(() => onDone(noResults));
      return { close: vi.fn() } as unknown as EventSource;
    });

    const user = userEvent.setup();
    renderUpdatePage('agent');

    await user.click(await screen.findByRole('button', { name: /update all/i }));

    expect(vi.mocked(api.updateAllStream).mock.calls[0][4]).toEqual({
      names: ['team/_team'],
      kind: 'agent',
      force: false,
      all: true,
    });
  });

  const nestedAgent = {
    ...nestedSkill,
    kind: 'agent' as const,
    name: 'code-helper',
    flatName: 'sub__helper.md',
    relPath: 'sub/helper.md',
    sourcePath: '/agents/sub/helper.md',
  };
  const streamResult = (result: UpdateResultItem) => {
    vi.mocked(api.updateAllStream).mockImplementation((_onStart, onResult, onDone) => {
      queueMicrotask(() => {
        onResult(result);
        onDone({ results: [result], summary: noResults.summary });
      });
      return { close: vi.fn() } as unknown as EventSource;
    });
  };

  it('marks a nested agent up to date after it updates', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedAgent] });
    cacheStatus('sub/helper.md', 'update-available');
    streamResult({ name: 'sub/helper', kind: 'agent', action: 'updated', isRepo: false });

    const user = userEvent.setup();
    renderUpdatePage('agent');
    await user.click(await screen.findByRole('button', { name: /update all/i }));

    await waitFor(() =>
      expect(localStorage.getItem('skillshare.updateCheckCache.global')).toContain(
        '"sub/helper.md":{"status":"up-to-date"',
      ),
    );
  });

  it('counts a skill that needed no change as up to date', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
    streamResult({ name: nestedSkill.relPath, action: 'up-to-date', isRepo: false });

    const user = userEvent.setup();
    renderUpdatePage('skill');
    await user.click(await screen.findByRole('button', { name: /update all/i }));

    expect(await screen.findByText(/1 up to date/)).toBeInTheDocument();
  });

  it('retries a skill skipped for local edits with merge, not force', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
    streamResult({
      name: nestedSkill.relPath,
      action: 'skipped',
      message: 'has local changes since install (try force update)',
      isRepo: false,
    });

    const user = userEvent.setup();
    renderUpdatePage('skill');
    await user.click(await screen.findByRole('button', { name: /update all/i }));
    await user.click(await screen.findByRole('button', { name: 'Merge' }));

    expect(vi.mocked(api.updateAllStream).mock.calls[1][4]).toEqual({
      names: ['tools/agent-browser'],
      kind: 'skill',
      merge: true,
      all: true,
    });
  });

  it('keeps a merged skill marked as modified', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
    cacheStatus('tools/agent-browser', 'dirty');
    streamResult({
      name: nestedSkill.relPath,
      action: 'skipped',
      message: 'has local changes since install (try force update)',
      isRepo: false,
    });

    const user = userEvent.setup();
    renderUpdatePage('skill');
    await user.click(await screen.findByRole('button', { name: /update all/i }));
    const merge = await screen.findByRole('button', { name: 'Merge' });
    streamResult({
      name: nestedSkill.relPath,
      action: 'updated',
      message: 'merged local changes',
      isRepo: false,
    });
    await user.click(merge);

    await waitFor(() =>
      expect(screen.queryByRole('button', { name: 'Merge' })).not.toBeInTheDocument(),
    );
    expect(localStorage.getItem('skillshare.updateCheckCache.global')).not.toContain(
      '"tools/agent-browser":{"status":"up-to-date"',
    );
  });

  it('does not offer Merge for edits to a local-path skill', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [{ ...nestedSkill, type: 'local-subdir', source: '/pack/agent-browser' }],
    });
    vi.mocked(api.getLocalChanges).mockResolvedValue({ files: [] });
    cacheStatus('tools/agent-browser', 'dirty');

    const user = userEvent.setup();
    renderUpdatePage('skill');
    await user.click(await screen.findByRole('button', { name: 'View changes' }));
    const dialog = within(await screen.findByRole('dialog'));
    expect(dialog.queryByRole('button', { name: 'Merge' })).not.toBeInTheDocument();
    expect(api.updateAllStream).not.toHaveBeenCalled();
    streamResult({ name: nestedSkill.relPath, action: 'updated', isRepo: false });
    await user.click(dialog.getByRole('button', { name: 'Force overwrite local edits' }));
    expect(vi.mocked(api.updateAllStream).mock.calls[0][4]).toEqual({
      names: [nestedSkill.relPath],
      kind: 'skill',
      force: true,
    });
  });

  it('merges from View changes without marking the skill up to date', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
    vi.mocked(api.getLocalChanges).mockResolvedValue({ files: [] });
    cacheStatus('tools/agent-browser', 'dirty');
    streamResult({
      name: nestedSkill.relPath,
      action: 'updated',
      message: 'merged local changes',
      isRepo: false,
    });

    const user = userEvent.setup();
    renderUpdatePage('skill');
    await user.click(await screen.findByRole('button', { name: 'View changes' }));
    await user.click(
      within(await screen.findByRole('dialog')).getByRole('button', { name: 'Merge' }),
    );

    await screen.findByText(/1 updated/);
    expect(localStorage.getItem('skillshare.updateCheckCache.global')).not.toContain(
      '"tools/agent-browser":{"status":"up-to-date"',
    );
  });

  it('purges an agent deleted upstream as an agent', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedAgent] });
    vi.mocked(api.batchUninstall).mockResolvedValue({ results: [] } as never);
    streamResult({
      name: 'sub/helper',
      kind: 'agent',
      action: 'error',
      message: 'agent path "helper.md" not found in repository',
      isRepo: false,
    });

    const user = userEvent.setup();
    renderUpdatePage('agent');
    await user.click(await screen.findByRole('button', { name: /update all/i }));
    await user.click(await (await findRow('code-helper')).findByRole('button', { name: 'Prune' }));

    await waitFor(() =>
      expect(api.batchUninstall).toHaveBeenCalledWith({
        names: ['sub/helper.md'],
        kind: 'agent',
        force: true,
      }),
    );
  });

  it.each(['skill', 'agent'] as const)(
    'does not offer a %s sync write when the fresh diff only changes the other kind',
    async (kind) => {
      vi.mocked(api.listSkills).mockResolvedValue({ resources: [{ ...nestedSkill, kind }] });
      const result = { name: nestedSkill.relPath, action: 'updated' as const, isRepo: false };
      vi.mocked(api.updateAllStream).mockImplementation((_onStart, onResult, onDone) => {
        queueMicrotask(() => {
          onResult(result);
          onDone({ results: [result], summary: { ...noResults.summary, updated: 1 } });
        });
        return { close: vi.fn() } as unknown as EventSource;
      });
      const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
      queryClient.setQueryData(queryKeys.diff(), {
        ...emptyDiff,
        diffs: [
          {
            target: 'claude',
            items: [{ skill: 'old', kind, action: 'link', reason: 'source only' }],
          },
        ],
      });
      vi.mocked(api.diff).mockResolvedValue({
        ...emptyDiff,
        diffs: [
          {
            target: 'claude',
            items: [
              {
                skill: 'other',
                kind: kind === 'skill' ? 'agent' : 'skill',
                action: 'link',
                reason: 'source only',
              },
            ],
          },
        ],
      });

      const user = userEvent.setup();
      renderUpdatePage(kind, queryClient);
      await user.click(await screen.findByRole('button', { name: /update all/i }));

      await waitFor(() => expect(api.diff).toHaveBeenCalled());
      await screen.findByText('Everything is up to date. No sync needed.');
      expect(screen.queryByRole('button', { name: 'Sync Now' })).not.toBeInTheDocument();
      expect(api.sync).not.toHaveBeenCalled();
    },
  );

  it('previews pending changes before writing only the updated kind', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
    vi.mocked(api.diff).mockResolvedValue({
      ...emptyDiff,
      diffs: [
        {
          target: 'claude',
          items: [
            { skill: 'tools__agent-browser', kind: 'skill', action: 'link', reason: 'source only' },
          ],
        },
      ],
    });
    const result = { name: nestedSkill.relPath, action: 'updated' as const, isRepo: false };
    vi.mocked(api.updateAllStream).mockImplementation((_onStart, onResult, onDone) => {
      queueMicrotask(() => {
        onResult(result);
        onDone({ results: [result], summary: { ...noResults.summary, updated: 1 } });
      });
      return { close: vi.fn() } as unknown as EventSource;
    });

    const user = userEvent.setup();
    renderUpdatePage();
    await user.click(await screen.findByRole('button', { name: /update all/i }));
    await user.click(await screen.findByRole('button', { name: 'Sync Now' }));
    const dialog = await screen.findByRole('dialog', { name: 'Sync skills' });
    expect(api.sync).not.toHaveBeenCalled();
    vi.mocked(api.diff).mockResolvedValue(emptyDiff);
    await user.click(await within(dialog).findByRole('button', { name: 'Sync Now' }));
    await waitFor(() => expect(api.sync).toHaveBeenCalledWith({ dryRun: false, kind: 'skill' }));
    await user.click(await within(dialog).findByRole('button', { name: 'Close' }));
    await waitFor(() =>
      expect(screen.queryByRole('button', { name: 'Sync Now' })).not.toBeInTheDocument(),
    );
  });

  it('installs entries missing on disk from config (issue #212)', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
    vi.mocked(api.missingConfigEntries).mockResolvedValue({
      entries: [
        {
          kind: 'skill',
          name: '_team-skills',
          source: 'https://github.com/example/team-skills',
          tracked: true,
          branch: 'main',
        },
      ],
      file: '.metadata.json',
    });
    vi.mocked(api.installFromConfig).mockResolvedValue({
      installed: 1,
      installedRepos: 1,
      installedRepoSkills: 3,
      skipped: 0,
      moved: 0,
      warnings: null,
      failed: [],
      failures: [],
    });

    const user = userEvent.setup();
    renderUpdatePage();

    expect(await screen.findByText('_team-skills')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /install missing/i }));

    expect(await screen.findByText(/^Installed 1 tracked repo/)).toBeInTheDocument();
    expect(screen.getByText(/run sync to link them/i)).toBeInTheDocument();
  });

  it('shows the command of a missing skill and runs it only once agreed', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [] });
    vi.mocked(api.missingConfigEntries).mockResolvedValue({
      entries: [
        {
          kind: 'skill',
          name: 'use-yaak',
          source: 'command:yaak agent install#skill=use-yaak',
          tracked: false,
          command: 'yaak agent install',
        },
      ],
      file: '.skillshare/config.yaml',
    });
    vi.mocked(api.installFromConfig).mockClear();
    vi.mocked(api.installFromConfig).mockResolvedValue({
      installed: 1,
      installedRepos: 0,
      installedRepoSkills: 0,
      skipped: 0,
      moved: 0,
      warnings: null,
      failed: [],
      failures: [],
    });
    const user = userEvent.setup();
    renderUpdatePage();

    await user.click(await screen.findByRole('button', { name: /install missing/i }));
    const dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText('yaak agent install')).toBeInTheDocument();
    expect(api.installFromConfig).not.toHaveBeenCalled();
    await user.click(within(dialog).getByRole('button', { name: 'Agree and install' }));
    expect(api.installFromConfig).toHaveBeenCalledWith('skill', ['yaak agent install']);
  });

  it('can install the other missing skills without running the command', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [] });
    vi.mocked(api.missingConfigEntries).mockResolvedValue({
      entries: [
        {
          kind: 'skill',
          name: 'use-yaak',
          source: 'command:yaak agent install#skill=use-yaak',
          tracked: false,
          command: 'yaak agent install',
        },
        { kind: 'skill', name: 'pdf', source: 'anthropics/skills/skills/pdf', tracked: false },
      ],
      file: '.metadata.json',
    });
    vi.mocked(api.installFromConfig).mockClear();
    vi.mocked(api.installFromConfig).mockResolvedValue({
      installed: 1,
      installedRepos: 0,
      installedRepoSkills: 0,
      skipped: 0,
      moved: 0,
      warnings: null,
      failed: ['use-yaak'],
      failures: [
        { name: 'use-yaak', error: 'not approved on this machine', code: 'command.not_approved' },
      ],
    });
    const user = userEvent.setup();
    renderUpdatePage();

    await user.click(await screen.findByRole('button', { name: /install missing/i }));
    await user.click(await screen.findByRole('button', { name: 'Cancel' }));
    expect(api.installFromConfig).not.toHaveBeenCalled();
    await user.click(screen.getByRole('button', { name: /install missing/i }));
    await user.click(await screen.findByRole('button', { name: 'Install the others only' }));
    expect(api.installFromConfig).toHaveBeenCalledWith('skill');
    expect(await screen.findByText('Installed 1 skill, 1 skipped')).toBeInTheDocument();
    // What was left out can still be installed.
    expect(screen.getByRole('button', { name: /install missing/i })).toBeInTheDocument();
  });

  it('distinguishes Git recovery from installing a missing checkout', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [] });
    vi.mocked(api.missingConfigEntries).mockResolvedValue({
      entries: [
        {
          kind: 'skill',
          name: '_team',
          source: 'github.com/org/team',
          tracked: true,
          missingGit: true,
        },
      ],
      file: '.metadata.json',
    });
    vi.mocked(api.installFromConfig).mockResolvedValue({
      installed: 1,
      installedRepos: 1,
      restoredRepos: 1,
      installedRepoSkills: 3,
      skipped: 0,
      moved: 0,
      warnings: null,
      failed: [],
      failures: [],
    });
    const user = userEvent.setup();
    renderUpdatePage();
    expect(await screen.findByText('Missing .git')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Restore Git data' }));
    expect(await screen.findByText(/Restored Git data for 1 tracked repo/)).toBeInTheDocument();
    expect(screen.queryByText('Missing .git')).not.toBeInTheDocument();
  });

  it('explains project changes and keeps restored repos out of the retry', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [] });
    vi.mocked(api.missingConfigEntries).mockResolvedValue({
      entries: [
        {
          kind: 'skill',
          name: '_team',
          source: 'github.com/org/team',
          tracked: true,
          missingGit: true,
        },
        { kind: 'skill', name: 'notes', source: 'github.com/org/notes', tracked: false },
      ],
      file: '.skillshare/config.yaml',
    });
    vi.mocked(api.installFromConfig)
      .mockResolvedValueOnce({
        installed: 1,
        installedRepos: 1,
        restoredRepos: 1,
        installedRepoSkills: 3,
        skipped: 0,
        moved: 0,
        warnings: null,
        failed: ['notes'],
        failures: [{ name: 'notes', error: 'unavailable' }],
      })
      .mockReturnValueOnce(new Promise(() => {}));
    const user = userEvent.setup();
    renderUpdatePage();
    expect(await screen.findByText(/also applies project moves/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Install and restore' }));
    expect(await screen.findByText('Restored Git data for 1 tracked repo, 1 failed')).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Retry' }));
    expect(screen.queryByText('Missing .git')).not.toBeInTheDocument();
  });

  // Each page shows and installs its own kind only (#1743).
  it('installs only the missing agents on the Agents page', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [] });
    vi.mocked(api.missingConfigEntries).mockResolvedValue({
      entries: [
        { kind: 'skill', name: 'pdf', source: 'https://github.com/example/pdf', tracked: false },
        { kind: 'agent', name: '_org', source: 'https://github.com/example/org', tracked: true },
        { kind: 'agent', name: 'tutor', source: 'https://github.com/example/a', tracked: false },
      ],
      file: '.metadata.json',
    });
    vi.mocked(api.installFromConfig).mockResolvedValue({
      installed: 2,
      installedRepos: 1,
      installedRepoSkills: 3,
      skipped: 0,
      moved: 0,
      warnings: null,
      failed: [],
      failures: [],
    });

    const user = userEvent.setup();
    renderUpdatePage('agent');

    expect(await screen.findByText('Not installed: 1 tracked repo, 1 agent')).toBeInTheDocument();
    expect(screen.queryByText('pdf')).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /install missing/i }));

    expect(api.installFromConfig).toHaveBeenCalledWith('agent');
    expect(await screen.findByText('Installed 1 tracked repo (3 agents), 1 agent')).toBeVisible();
  });

  // An entry whose folder exists is not listed as missing, so the result names it (#1586).
  it('says why a config entry was not installed', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
    vi.mocked(api.missingConfigEntries)
      .mockResolvedValueOnce({
        entries: [
          {
            kind: 'skill',
            name: 'extra',
            source: 'https://github.com/example/extra',
            tracked: false,
          },
        ],
        file: '.skillshare/config.yaml',
      })
      .mockResolvedValue({ entries: [], file: '.skillshare/config.yaml' });
    vi.mocked(api.installFromConfig).mockResolvedValue({
      installed: 1,
      installedRepos: 0,
      installedRepoSkills: 0,
      skipped: 0,
      moved: 0,
      warnings: null,
      failed: ['notes'],
      failures: [{ name: 'notes', error: 'no install record for this folder' }],
    });

    const user = userEvent.setup();
    renderUpdatePage();
    await user.click(await screen.findByRole('button', { name: /install missing/i }));

    expect(await screen.findByText('notes: no install record for this folder')).toBeInTheDocument();

    // Nothing is missing any more, but a retry still reports its result.
    await waitFor(() => expect(api.missingConfigEntries).toHaveBeenCalledTimes(2));
    await user.click(screen.getByRole('button', { name: /retry/i }));
    await waitFor(() => expect(api.installFromConfig).toHaveBeenCalledTimes(2));
    expect(await screen.findByText('notes: no install record for this folder')).toBeInTheDocument();

    vi.mocked(api.installFromConfig).mockRejectedValueOnce(new Error('server failed'));
    await user.click(screen.getByRole('button', { name: /retry/i }));
    expect(await screen.findByText('server failed')).toBeInTheDocument();
  });

  it('keeps the reason of a failed check on each row', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
    vi.mocked(api.checkStream).mockImplementation((_a, _b, _c, _onDone, onError) => {
      queueMicrotask(() => onError(new Error('invalid skills.lock.json')));
      return { close: vi.fn() } as unknown as EventSource;
    });

    const user = userEvent.setup();
    renderUpdatePage();
    await user.click(await screen.findByRole('button', { name: /check for updates/i }));

    const row = await findRow('agent-browser');
    expect(await row.findByText('invalid skills.lock.json')).toBeInTheDocument();
  });

  it('does not call an agent of unknown version up to date', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedAgent] });
    vi.mocked(api.checkStream).mockImplementation((_a, _b, _c, onDone) => {
      queueMicrotask(() =>
        onDone({
          tracked_repos: [],
          skills: [],
          agents: [
            {
              name: 'sub/helper',
              source: nestedAgent.source,
              version: '',
              status: 'local',
              message: 'installed version unknown',
            },
          ],
        }),
      );
      return { close: vi.fn() } as unknown as EventSource;
    });

    const user = userEvent.setup();
    renderUpdatePage('agent');
    await user.click(await screen.findByRole('button', { name: /check for updates/i }));

    const row = await findRow('code-helper');
    expect(await row.findByTitle('installed version unknown')).toHaveTextContent('Not checked');
  });

  it('lists skills deleted upstream and prunes them', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
    vi.mocked(api.batchUninstall).mockResolvedValue({ results: [] } as never);
    vi.mocked(api.checkStream).mockImplementation((_a, _b, _c, onDone) => {
      queueMicrotask(() =>
        onDone({
          tracked_repos: [],
          skills: [
            {
              name: 'tools/agent-browser',
              source: nestedSkill.source,
              version: '1',
              status: 'stale',
            },
          ],
        }),
      );
      return { close: vi.fn() } as unknown as EventSource;
    });

    const user = userEvent.setup();
    renderUpdatePage();
    await user.click(await screen.findByRole('button', { name: /check for updates/i }));
    const row = await findRow('agent-browser');
    await user.click(await row.findByRole('button', { name: 'Prune' }));

    await waitFor(() =>
      expect(api.batchUninstall).toHaveBeenCalledWith({
        names: ['tools/agent-browser'],
        force: true,
      }),
    );
  });

  describe('skills added upstream', () => {
    const fresh = {
      name: 'fresh',
      source: 'https://github.com/acme/tools.git',
      path: 'skills/fresh',
      into: 'tools',
    };

    async function checkWith(newSkills: (typeof fresh)[]) {
      vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
      vi.mocked(api.checkStream).mockImplementation((_a, _b, _c, onDone) => {
        queueMicrotask(() => onDone({ tracked_repos: [], skills: [], new_skills: newSkills }));
        return { close: vi.fn() } as unknown as EventSource;
      });
      const user = userEvent.setup();
      renderUpdatePage();
      await user.click(await screen.findByRole('button', { name: /check for updates/i }));
      return user;
    }

    it('installs one from its row into the folder its siblings share', async () => {
      vi.mocked(api.installBatch).mockResolvedValue({
        results: [{ name: 'fresh', action: 'installed' }],
        summary: '1 installed',
        notes: ['commit .skillshare/skills/fresh'],
      });
      const user = await checkWith([fresh]);

      expect(await screen.findByRole('heading', { name: 'New upstream · 1' })).toBeInTheDocument();
      const row = await findRow('fresh');
      await user.click(row.getByRole('button', { name: 'Install' }));

      // The install goes through the batch install: the audit runs there.
      await waitFor(() =>
        expect(api.installBatch).toHaveBeenCalledWith({
          source: fresh.source,
          branch: undefined,
          into: 'tools',
          skills: [{ name: 'fresh', path: 'skills/fresh' }],
        }),
      );
      expect(await row.findByText('Installed')).toBeInTheDocument();
      expect(screen.getByText('commit .skillshare/skills/fresh')).toBeInTheDocument();
    });

    it('installs every listed skill of one source in a single request', async () => {
      vi.mocked(api.installBatch).mockResolvedValue({ results: [], summary: '' });
      const user = await checkWith([fresh, { ...fresh, name: 'other', path: 'skills/other' }]);

      await user.click(await screen.findByRole('button', { name: 'Install all' }));

      await waitFor(() => expect(api.installBatch).toHaveBeenCalledTimes(1));
      expect(vi.mocked(api.installBatch).mock.calls[0][0].skills).toEqual([
        { name: 'fresh', path: 'skills/fresh' },
        { name: 'other', path: 'skills/other' },
      ]);
    });

    it('marks each of two same-named skills by its own result', async () => {
      // The batch install answers in request order, and both skills are named foo.
      vi.mocked(api.installBatch).mockResolvedValue({
        results: [
          { name: 'foo', action: 'installed' },
          { name: 'foo', error: 'name already in use' },
        ],
        summary: '',
      });
      const user = await checkWith([
        { ...fresh, name: 'foo', path: 'tools/foo' },
        { ...fresh, name: 'foo', path: 'other/foo' },
      ]);

      await user.click(await screen.findByRole('button', { name: 'Install all' }));

      const rowOf = (path: string) =>
        within(screen.getByText(new RegExp(`· ${path}$`)).closest('.ss-r') as HTMLElement);
      expect(await rowOf('tools/foo').findByText('Installed')).toBeInTheDocument();
      expect(await rowOf('other/foo').findByText('name already in use')).toBeInTheDocument();
      expect(rowOf('other/foo').queryByText('Installed')).not.toBeInTheDocument();
    });

    const blockedResult = {
      name: 'fresh',
      error: 'security audit failed — findings at/above HIGH detected:\nHIGH: curl pipe to shell',
    };

    it('force installs only the skill the audit blocked', async () => {
      vi.mocked(api.installBatch)
        .mockResolvedValueOnce({
          results: [blockedResult, { name: 'other', action: 'installed' }],
          summary: '',
        })
        .mockResolvedValueOnce({ results: [{ name: 'fresh', action: 'installed' }], summary: '' });
      const user = await checkWith([fresh, { ...fresh, name: 'other', path: 'skills/other' }]);

      await user.click(await screen.findByRole('button', { name: 'Install all' }));
      const dialog = await screen.findByRole('dialog');
      await user.click(within(dialog).getByRole('button', { name: 'Force install' }));

      await waitFor(() => expect(api.installBatch).toHaveBeenCalledTimes(2));
      expect(vi.mocked(api.installBatch).mock.calls[1][0]).toEqual({
        source: fresh.source,
        branch: undefined,
        into: 'tools',
        skills: [{ name: 'fresh', path: 'skills/fresh' }],
        force: true,
      });
    });

    it('installs nothing more when the block is cancelled', async () => {
      vi.mocked(api.installBatch).mockResolvedValue({ results: [blockedResult], summary: '' });
      const user = await checkWith([fresh]);

      await user.click((await findRow('fresh')).getByRole('button', { name: 'Install' }));
      const dialog = await screen.findByRole('dialog');
      await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

      await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
      expect(api.installBatch).toHaveBeenCalledTimes(1);
    });
  });

  it('does not offer prune from a stale status saved by an earlier session', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [nestedSkill] });
    cacheStatus('tools/agent-browser', 'stale');
    renderUpdatePage();

    await findRow('agent-browser');
    expect(screen.queryByRole('button', { name: /^Prune/ })).not.toBeInTheDocument();
  });

  it('prunes only the skill deleted upstream when another folder has one of the same name', async () => {
    const foo = (dir: string) => ({
      ...nestedSkill,
      name: 'foo',
      flatName: `${dir}__foo`,
      relPath: `${dir}/foo`,
      sourcePath: `/skills/${dir}/foo`,
      source: `https://github.com/o/r/${dir}/foo`,
    });
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [foo('a'), foo('b')] });
    vi.mocked(api.batchUninstall).mockResolvedValue({ results: [] } as never);
    vi.mocked(api.checkStream).mockImplementation((_a, _b, _c, onDone) => {
      queueMicrotask(() =>
        onDone({
          tracked_repos: [],
          skills: [
            {
              name: 'a/foo',
              source: 'https://github.com/o/r/a/foo',
              version: '1',
              status: 'up_to_date',
            },
            {
              name: 'b/foo',
              source: 'https://github.com/o/r/b/foo',
              version: '1',
              status: 'stale',
            },
          ],
        }),
      );
      return { close: vi.fn() } as unknown as EventSource;
    });

    const user = userEvent.setup();
    renderUpdatePage();
    await user.click(await screen.findByRole('button', { name: /check for updates/i }));
    await user.click(await screen.findByRole('button', { name: 'Prune all' }));

    await waitFor(() =>
      expect(api.batchUninstall).toHaveBeenCalledWith({ names: ['b/foo'], force: true }),
    );
  });
});

describe('update failure message helpers', () => {
  const auditBlocked =
    'security audit failed — findings at/above CRITICAL detected:\n' +
    '  CRITICAL: Prompt injection attempt detected (SKILL.md:28)\n\n' +
    'Use --force to override or --skip-audit to bypass scanning: blocked by security audit';

  it('excludes followed checkouts from the update badge while keeping managed repos', () => {
    const resources = ['_dev', '_managed'].map((repo) => ({
      name: repo,
      kind: 'skill' as const,
      flatName: `${repo}__child`,
      relPath: `${repo}/child`,
      sourcePath: '',
      isInRepo: true,
    }));
    const units = updateUnits(resources, 'skill', [{ name: '_dev', target: '/code/dev' }]);
    expect(units.map((unit) => unit.name)).toEqual(['_managed']);
    expect(
      countUpdates(
        new Map(resources.map((item) => [item.relPath, { status: 'behind' as const }])),
        units,
      ),
    ).toBe(1);
  });

  it('offers force retry for failures force can actually resolve', () => {
    expect(isForceRetryable(auditBlocked)).toBe(true);
    expect(isForceRetryable('non-fast-forward pull rejected (try force update)')).toBe(true);
    expect(isForceRetryable('has local changes since install (try force update)')).toBe(true);
  });

  it('hides force retry where retrying with force fails identically', () => {
    expect(
      isForceRetryable('failed to remove existing skill: unlinkat /x/trash.md: permission denied'),
    ).toBe(false);
    // scan failures stay fail-closed, so force cannot get past them
    expect(
      isForceRetryable(
        'post-update audit failed: scanner crashed — rolled back (use --skip-audit to bypass): blocked by security audit',
      ),
    ).toBe(false);
    expect(isForceRetryable(undefined)).toBe(false);
  });

  it('offers merge only for the skip caused by local changes', () => {
    expect(isMergeable('has local changes since install (try force update)')).toBe(true);
    expect(isMergeable(auditBlocked)).toBe(false);
    expect(
      isMergeable('conflicting changes in SKILL.md; kept the local version (try force update)'),
    ).toBe(false);
  });
});
