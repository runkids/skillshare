import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError, type GitStatus } from '../api/client';
import { ToastProvider } from '../components/Toast';
import { I18nProvider } from '../i18n';
import GitSyncPage from './GitSyncPage';

vi.mock('../context/AppContext', () => ({ useAppContext: () => ({ isProjectMode: false }) }));
vi.mock('../api/client', async (load) => {
  const actual = await load<typeof import('../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      gitStatus: vi.fn(),
      gitBranches: vi.fn(),
      gitDiscard: vi.fn(),
      gitCommit: vi.fn(),
      pull: vi.fn(),
      push: vi.fn(),
    },
  };
});

const status: GitStatus = {
  gitInstalled: true,
  isRepo: true,
  hasRemote: false,
  branch: 'main',
  isDirty: true,
  files: [' M .metadata.json', '?? new-skill/'],
  sourceDir: '/source',
  scope: 'skills',
  scopeMismatch: false,
  headHash: 'abc123',
  ahead: 0,
  behind: 0,
  nestedRepos: [],
  configTracked: false,
};

function mount() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <MemoryRouter>
      <QueryClientProvider client={client}>
        <I18nProvider>
          <ToastProvider>
            <GitSyncPage />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  return client;
}

beforeEach(() => {
  vi.clearAllMocks();
  localStorage.setItem('skillshare:locale', 'en');
  vi.mocked(api.gitStatus).mockResolvedValue(status);
  vi.mocked(api.gitBranches).mockResolvedValue({
    current: 'main',
    local: ['main'],
    remote: [],
    isDirty: true,
    dirtyFiles: status.files,
  });
  vi.mocked(api.gitDiscard).mockResolvedValue({ success: true, message: 'changes discarded' });
  vi.mocked(api.gitCommit).mockResolvedValue({ success: true, message: 'committed' });
  vi.mocked(api.pull).mockResolvedValue({
    success: true,
    upToDate: false,
    commits: [],
    stats: { filesChanged: 1, insertions: 1, deletions: 0 },
    syncResults: [],
  });
});

describe('updates from another computer', () => {
  const conflicts = {
    localHash: 'local-head',
    remoteHash: 'remote-head',
    files: [
      {
        path: 'shared.md',
        local: { deleted: false, noPreview: false, content: 'my edits' },
        remote: { deleted: false, noPreview: false, content: 'other computer edits' },
      },
      {
        path: 'removed.md',
        local: { deleted: true, noPreview: false, content: '' },
        remote: { deleted: false, noPreview: true, content: '' },
      },
    ],
  };

  it('compares conflicts and requires a choice for every file before applying', async () => {
    vi.mocked(api.gitStatus).mockResolvedValue({
      ...status,
      hasRemote: true,
      isDirty: false,
      files: [],
      ahead: 1,
      behind: 1,
    });
    vi.mocked(api.pull).mockRejectedValueOnce(
      new ApiError(409, 'conflict', { code: 'pull_conflict', params: conflicts }),
    );
    mount();
    fireEvent.click(await screen.findByRole('button', { name: 'Pull and merge' }));
    const dialog = await screen.findByRole('dialog', { name: 'Resolve pull conflicts' });
    expect(within(dialog).getByText('my edits')).toBeTruthy();
    expect(within(dialog).getByText('other computer edits')).toBeTruthy();
    expect(within(dialog).getByText('Deleted in this version')).toBeTruthy();
    const apply = within(dialog).getByRole('button', { name: 'Apply choices and pull' });
    expect((apply as HTMLButtonElement).disabled).toBe(true);
    fireEvent.click(
      within(dialog).getByRole('button', { name: 'Keep local version of shared.md' }),
    );
    expect((apply as HTMLButtonElement).disabled).toBe(true);
    fireEvent.click(
      within(dialog).getByRole('button', { name: 'Keep remote version of removed.md' }),
    );
    expect(api.pull).toHaveBeenCalledTimes(1);
    fireEvent.click(apply);
    await waitFor(() =>
      expect(api.pull).toHaveBeenCalledWith({
        resolution: {
          localHash: 'local-head',
          remoteHash: 'remote-head',
          choices: { 'shared.md': 'local', 'removed.md': 'remote' },
        },
        dryRun: false,
      }),
    );
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(api.push).not.toHaveBeenCalled();
  });

  it('can cancel conflict review and reopen it without changing files', async () => {
    vi.mocked(api.gitStatus).mockResolvedValue({
      ...status,
      hasRemote: true,
      isDirty: false,
      files: [],
      ahead: 1,
      behind: 1,
    });
    vi.mocked(api.pull).mockRejectedValueOnce(
      new ApiError(409, 'conflict', { code: 'pull_conflict', params: conflicts }),
    );
    mount();
    fireEvent.click(await screen.findByRole('button', { name: 'Pull and merge' }));
    const dialog = await screen.findByRole('dialog', { name: 'Resolve pull conflicts' });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(api.pull).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('button', { name: 'Force pull…' })).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Review conflicts' }));
    expect(screen.getByRole('dialog', { name: 'Resolve pull conflicts' })).toBeTruthy();
    expect(api.pull).toHaveBeenCalledTimes(1);
  });

  it('commits local changes before pulling when the remote has updates', async () => {
    vi.mocked(api.gitStatus).mockResolvedValue({ ...status, hasRemote: true, behind: 1 });
    mount();
    fireEvent.click(await screen.findByRole('button', { name: 'Commit and pull' }));
    await waitFor(() => expect(api.pull).toHaveBeenCalledWith({ force: false, dryRun: false }));
    expect(api.gitCommit).toHaveBeenCalledWith({ message: undefined, dryRun: false });
    expect(vi.mocked(api.gitCommit).mock.invocationCallOrder[0]).toBeLessThan(
      vi.mocked(api.pull).mock.invocationCallOrder[0],
    );
    expect(api.push).not.toHaveBeenCalled();
  });

  it('syncs both ways: commits, pulls, then pushes', async () => {
    vi.mocked(api.gitStatus).mockResolvedValue({ ...status, hasRemote: true });
    vi.mocked(api.push).mockResolvedValue({ success: true, message: 'pushed successfully' });
    mount();
    fireEvent.click(await screen.findByRole('button', { name: 'Sync both ways' }));
    fireEvent.click(
      within(await screen.findByRole('dialog', { name: 'Sync both ways?' })).getByRole('button', {
        name: 'Sync both ways',
      }),
    );
    await waitFor(() => expect(api.push).toHaveBeenCalledWith({}));
    expect(api.pull).toHaveBeenCalledWith({ force: false, dryRun: false, alwaysSync: true });
    const order = [api.gitCommit, api.pull, api.push].map(
      (fn) => vi.mocked(fn).mock.invocationCallOrder[0],
    );
    expect(order).toEqual([...order].sort((a, b) => a - b));
  });

  it('stops before pushing when syncing both ways hits a conflict', async () => {
    vi.mocked(api.gitStatus).mockResolvedValue({
      ...status,
      hasRemote: true,
      isDirty: false,
      files: [],
    });
    vi.mocked(api.pull).mockRejectedValueOnce(
      new ApiError(409, 'conflict', { code: 'pull_conflict', params: conflicts }),
    );
    mount();
    fireEvent.click(await screen.findByRole('button', { name: 'Sync both ways' }));
    fireEvent.click(
      within(await screen.findByRole('dialog', { name: 'Sync both ways?' })).getByRole('button', {
        name: 'Sync both ways',
      }),
    );
    expect(await screen.findByRole('dialog', { name: 'Resolve pull conflicts' })).toBeTruthy();
    expect(api.gitCommit).not.toHaveBeenCalled();
    expect(api.push).not.toHaveBeenCalled();
  });

  it('asks before syncing both ways, explaining each step, and does nothing when cancelled', async () => {
    vi.mocked(api.gitStatus).mockResolvedValue({
      ...status,
      hasRemote: true,
      remoteURL: 'git@github.com:me/skills.git',
      behind: 3,
    });
    mount();
    fireEvent.click(await screen.findByRole('button', { name: 'Sync both ways' }));
    const dialog = await screen.findByRole('dialog', { name: 'Sync both ways?' });
    for (const step of [
      'Commit 2 changed files',
      'Pull and merge 3 remote commits',
      'Sync targets for the skills scope',
      'Push the merged result to me/skills',
    ]) {
      expect(within(dialog).getByText(step)).toBeTruthy();
    }
    expect(within(dialog).getByText(/nothing is pushed/)).toBeTruthy();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    for (const fn of [api.gitCommit, api.pull, api.push]) expect(fn).not.toHaveBeenCalled();
  });

  it('previews syncing both ways with a dry-run pull and changes nothing', async () => {
    vi.mocked(api.gitStatus).mockResolvedValue({ ...status, hasRemote: true });
    vi.mocked(api.pull).mockResolvedValueOnce({
      success: true,
      dryRun: true,
      message: 'dry run: would commit local changes, pull and merge, sync targets, then push',
      wouldInstall: ['_legacy-notes', '_team-skills'],
      upToDate: false,
      commits: [],
      stats: { filesChanged: 0, insertions: 0, deletions: 0 },
      syncResults: [],
    });
    mount();
    fireEvent.click(await screen.findByRole('switch', { name: 'Dry run' }));
    fireEvent.click(screen.getByRole('button', { name: 'Sync both ways' }));
    expect(
      await screen.findByText(
        'Would commit local changes, pull and merge remote changes, sync targets, then push. Would install 2 missing records: _legacy-notes, _team-skills. Records the pull brings in are not listed until it runs.',
      ),
    ).toBeTruthy();
    expect(api.pull).toHaveBeenCalledWith({ force: false, dryRun: true, alwaysSync: true });
    for (const fn of [api.gitCommit, api.push]) expect(fn).not.toHaveBeenCalled();
  });

  it('does not pull if the local commit fails or is only a preview', async () => {
    vi.mocked(api.gitStatus).mockResolvedValue({ ...status, hasRemote: true, behind: 1 });
    vi.mocked(api.gitCommit).mockRejectedValueOnce(new Error('commit failed'));
    mount();
    const button = await screen.findByRole('button', { name: 'Commit and pull' });
    fireEvent.click(button);
    expect(await screen.findByText('commit failed')).toBeTruthy();
    expect(api.pull).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole('switch', { name: 'Dry run' }));
    fireEvent.click(button);
    await waitFor(() =>
      expect(api.gitCommit).toHaveBeenCalledWith({ message: undefined, dryRun: true }),
    );
    expect(api.pull).not.toHaveBeenCalled();
  });
});

describe('discard changes', () => {
  it('requires confirmation, supports cancel, and refreshes after discarding', async () => {
    const client = mount();
    fireEvent.click(await screen.findByRole('button', { name: 'Discard changes' }));
    const dialog = screen.getByRole('dialog', { name: 'Discard all changes?' });
    expect(within(dialog).getByText(/untracked files and folders will be deleted/)).toBeTruthy();
    expect(api.gitDiscard).not.toHaveBeenCalled();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(api.gitDiscard).not.toHaveBeenCalled();

    const invalidate = vi.spyOn(client, 'invalidateQueries');
    vi.mocked(api.gitDiscard).mockImplementation(async () => {
      vi.mocked(api.gitStatus).mockResolvedValue({ ...status, isDirty: false, files: [] });
      return { success: true, message: 'changes discarded' };
    });
    fireEvent.click(screen.getByRole('button', { name: 'Discard changes' }));
    fireEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Discard changes' }),
    );
    await waitFor(() => expect(api.gitDiscard).toHaveBeenCalledWith({ dryRun: false }));
    expect(await screen.findByText('Changes discarded')).toBeTruthy();
    await waitFor(() =>
      expect(screen.queryByRole('button', { name: 'Discard changes' })).toBeNull(),
    );
    expect(invalidate).toHaveBeenCalledWith({});
  });

  it('shows failure and leaves the changes available to retry', async () => {
    vi.mocked(api.gitDiscard).mockRejectedValue(new Error('permission denied'));
    mount();
    fireEvent.click(await screen.findByRole('button', { name: 'Discard changes' }));
    fireEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Discard changes' }),
    );
    expect(await screen.findByText('permission denied')).toBeTruthy();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(
      (screen.getByRole('button', { name: 'Discard changes' }) as HTMLButtonElement).disabled,
    ).toBe(false);
  });
});

describe('pull restores recorded skills', () => {
  const restored = (restore: {
    installed: string[];
    failed: { name: string; error: string }[];
  }) => {
    vi.mocked(api.gitStatus).mockResolvedValue({
      ...status,
      hasRemote: true,
      isDirty: false,
      files: [],
    });
    vi.mocked(api.pull).mockResolvedValueOnce({
      success: true,
      upToDate: true,
      commits: [],
      syncResults: [],
      stats: { filesChanged: 0, insertions: 0, deletions: 0 },
      restore,
    });
    mount();
  };

  it('shows installed names and failures when already up to date', async () => {
    restored({ installed: ['team'], failed: [{ name: 'broken', error: 'unreachable' }] });
    fireEvent.click(await screen.findByRole('button', { name: 'Pull' }));
    expect(await screen.findByText(/Installed 1 skill from records/)).toBeTruthy();
    expect(screen.getByText('team')).toBeTruthy();
    expect(screen.getByText(/1 record could not be installed/)).toBeTruthy();
    expect(screen.getByText(/unreachable/)).toBeTruthy();
    expect(screen.queryByText('Already up to date')).toBeNull();
  });

  it('keeps the line break in a multi-line install error and warning', async () => {
    const error = 'could not download file:///x\n       git said: Could not read';
    vi.mocked(api.pull).mockResolvedValueOnce({
      success: true,
      upToDate: true,
      commits: [],
      syncResults: [],
      stats: { filesChanged: 0, insertions: 0, deletions: 0 },
      warnings: ['installing recorded skills failed: ' + error],
      restore: { installed: [], failed: [{ name: 'broken', error }] },
    });
    vi.mocked(api.gitStatus).mockResolvedValue({
      ...status,
      hasRemote: true,
      isDirty: false,
      files: [],
    });
    mount();
    fireEvent.click(await screen.findByRole('button', { name: 'Pull' }));
    const lines = await screen.findAllByText(/git said: Could not read/);
    expect(lines).toHaveLength(2);
    for (const line of lines) expect(line.className).toContain('whitespace-pre-line');
  });

  it('shows only the warning, not the success toast, when syncing both ways fails a restore', async () => {
    restored({ installed: [], failed: [{ name: 'broken', error: 'unreachable' }] });
    vi.mocked(api.push).mockResolvedValue({ success: true, message: 'pushed successfully' });
    fireEvent.click(await screen.findByRole('button', { name: 'Sync both ways' }));
    fireEvent.click(
      within(await screen.findByRole('dialog', { name: 'Sync both ways?' })).getByRole('button', {
        name: 'Sync both ways',
      }),
    );
    await waitFor(() => expect(api.push).toHaveBeenCalledWith({}));
    expect(await screen.findByText(/1 record could not be installed/)).toBeTruthy();
    expect(screen.queryByText('Synced with the remote')).toBeNull();
  });
});
