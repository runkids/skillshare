import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, expect, it, vi } from 'vitest';
import { api, ApiError } from '../../api/client';
import type { FileBackupVersions, FileCleanup } from '../../api/client';
import { ToastProvider } from '../Toast';
import { I18nProvider } from '../../i18n';
import FileBackups from './FileBackups';

const app = vi.hoisted(() => ({ isProjectMode: false }));
vi.mock('../../context/AppContext', () => ({ useAppContext: () => app }));

const NOTE = '/home/me/memory/build.md';
const OTHER = '/home/me/.claude/CLAUDE.md';
const NEWEST = '1790000000000000000.edit';
const version = (id: string, kind: 'history' | 'origin' = 'history') => ({
  id,
  kind,
  reason: '',
  time: '2026-12-01T10:00:00Z',
  size: 2048,
  preview: '# Build',
});
const plan = (token: string, ...ids: string[]): FileCleanup => ({
  items: ids.map((id) => ({ path: NOTE, id, size: 2048, time: '2026-12-01T10:00:00Z' })),
  bytes: ids.length * 2048,
  token,
});
let versions: FileBackupVersions;

beforeEach(() => {
  vi.restoreAllMocks();
  app.isProjectMode = false;
  versions = {
    path: NOTE,
    current: { exists: true },
    versions: [version(NEWEST), version('1780000000000000000'), version('origin', 'origin')],
  };
  vi.spyOn(api, 'listFileBackups').mockResolvedValue({
    files: [NOTE, OTHER].map((path) => ({ path, versions: 3, latest: '2026-12-01T10:00:00Z' })),
  });
  vi.spyOn(api, 'getFileBackupRetention').mockResolvedValue({ keep: 10, days: 0, max_mb: 0 });
  vi.spyOn(api, 'getFileBackupVersions').mockImplementation(async (path) => ({
    ...versions,
    path,
  }));
});

function open(url = '/') {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <I18nProvider>
        <ToastProvider>
          <MemoryRouter initialEntries={[url]}>
            <FileBackups />
          </MemoryRouter>
        </ToastProvider>
      </I18nProvider>
    </QueryClientProvider>,
  );
  return userEvent.setup();
}

const confirm = () => screen.findByRole('button', { name: 'Delete for good' });

it.each([
  ['Clean up old backups', { action: 'prune' }],
  ['Remove leftovers', { action: 'missing' }],
  ['Delete all', { action: 'purge', path: NOTE }],
  [/^Delete the backup from/, { action: 'delete', path: NOTE, id: NEWEST }],
])('%s shows what would go before it deletes exactly that', async (name, request) => {
  const cleanup = vi.spyOn(api, 'cleanupFileBackups').mockResolvedValue(plan('one', NEWEST));
  const user = open();
  await screen.findByRole('button', { name: 'Delete all' });
  await user.click(screen.getAllByRole('button', { name })[0]);

  expect(await screen.findByText(/Deletes 1 backup and frees 2 KB/)).toBeInTheDocument();
  // Only what reads can be stopped: a deletion under way must not be.
  expect(cleanup.mock.calls).toEqual([[request, expect.any(AbortSignal)]]);
  expect(api.getFileBackupRetention).toHaveBeenCalledWith(expect.any(AbortSignal));

  await user.click(await confirm());
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  expect(cleanup.mock.calls.slice(1)).toEqual([[{ ...request, token: 'one' }]]);
});

it('shows the new list and waits for another answer when the backups changed', async () => {
  let answer: (plan: FileCleanup) => void = () => {};
  const cleanup = vi
    .spyOn(api, 'cleanupFileBackups')
    .mockResolvedValueOnce(plan('old', NEWEST))
    .mockRejectedValueOnce(new ApiError(409, 'changed', { code: 'file_backup_changed' }))
    .mockReturnValueOnce(new Promise((resolve) => (answer = resolve)))
    .mockResolvedValueOnce(plan('new', NEWEST, '1780000000000000000'));
  const user = open();
  await user.click(await screen.findByRole('button', { name: 'Clean up old backups' }));
  await user.click(await confirm());

  expect(await screen.findByText(/The backups changed in the meantime/)).toBeInTheDocument();
  expect(await confirm()).toBeDisabled();
  answer(plan('new', NEWEST, '1780000000000000000'));
  expect(await screen.findByText(/Deletes 2 backups/)).toBeInTheDocument();
  expect(cleanup).toHaveBeenCalledTimes(3);

  await user.click(await confirm());
  await waitFor(() => expect(cleanup).toHaveBeenLastCalledWith({ action: 'prune', token: 'new' }));
});

it('tells two versions of one day apart, and draws a long list in parts', async () => {
  const ids = Array.from({ length: 60 }, (_, i) => `${1798000000000000000n - BigInt(i)}.edit`);
  vi.spyOn(api, 'cleanupFileBackups').mockResolvedValue(plan('many', ...ids));
  const user = open();
  await user.click(await screen.findByRole('button', { name: 'Clean up old backups' }));
  const row = await screen.findByRole('button', { name: /build\.md.*60 backups/ });
  expect(screen.queryByText(ids[0])).not.toBeInTheDocument();
  expect(screen.getByText(/frees 120 KB \(122,880 B\)/)).toBeInTheDocument();

  row.focus();
  await user.keyboard('{Enter}');
  expect(row).toHaveAttribute('aria-expanded', 'true');
  expect(screen.getByText(ids[0])).toBeInTheDocument();
  expect(screen.getByText(ids[1])).toBeInTheDocument();
  expect(screen.getAllByText('2,048 B')).toHaveLength(50);
  expect(screen.queryByText(ids[59])).not.toBeInTheDocument();
  await user.click(screen.getByRole('button', { name: 'Show more' }));
  expect(screen.getByText(ids[59])).toBeInTheDocument();
  expect(screen.getByText(ids[59]).closest('ul')).toHaveFocus();
  // What goes is said in full, drawn or not.
  expect(screen.getByText(/Deletes 60 backups/)).toBeInTheDocument();
});

it('keeps the focus in the list when its last files are drawn', async () => {
  const items = Array.from({ length: 60 }, (_, i) => ({
    ...plan('', NEWEST).items[0],
    path: `/${i}`,
  }));
  vi.spyOn(api, 'cleanupFileBackups').mockResolvedValue({ items, bytes: 1, token: 'files' });
  const user = open();
  await user.click(await screen.findByRole('button', { name: 'Remove leftovers' }));
  await user.click(await screen.findByRole('button', { name: 'Show more' }));
  expect(screen.getByText('/59')).toBeInTheDocument();
  expect(screen.getByRole('list', { name: 'Backups to delete' })).toHaveFocus();
});

it('keeps saying how far a failed deletion came, above what is left', async () => {
  const detail = 'removed 1 of 2 versions: permission denied';
  const cleanup = vi
    .spyOn(api, 'cleanupFileBackups')
    .mockResolvedValueOnce(plan('old', NEWEST, '1780000000000000000'))
    .mockRejectedValueOnce(
      new ApiError(500, detail, { code: 'file_backup_failed', params: { detail } }),
    )
    .mockResolvedValue(plan('left', NEWEST));
  const user = open();
  await user.click(await screen.findByRole('button', { name: 'Clean up old backups' }));
  await user.click(await confirm());

  expect(await screen.findByText(/Deletes 1 backup and/)).toBeInTheDocument();
  expect(screen.getByRole('alert')).toHaveTextContent(detail);
  expect(screen.queryByText(/nothing was deleted/)).not.toBeInTheDocument();
  expect(cleanup).toHaveBeenCalledTimes(3);

  await user.click(await confirm());
  await waitFor(() => expect(cleanup).toHaveBeenLastCalledWith({ action: 'prune', token: 'left' }));
});

it('deletes nothing when there is nothing to delete or the list did not load', async () => {
  const cleanup = vi.spyOn(api, 'cleanupFileBackups').mockResolvedValueOnce(plan('none'));
  const user = open();
  await user.click(await screen.findByRole('button', { name: 'Clean up old backups' }));
  expect(await screen.findByText('Nothing to remove.')).toBeInTheDocument();
  expect(screen.queryByRole('button', { name: 'Delete for good' })).not.toBeInTheDocument();
  await user.keyboard('{Escape}');

  cleanup.mockRejectedValueOnce(new Error('offline'));
  await user.click(screen.getByRole('button', { name: 'Remove leftovers' }));
  expect(await screen.findByText('offline')).toBeInTheDocument();
  expect(await confirm()).toBeDisabled();
});

it('says when the text of a file that is gone cannot be brought back after this', async () => {
  vi.spyOn(api, 'cleanupFileBackups').mockResolvedValue(plan('one', NEWEST));
  versions = { ...versions, current: { exists: false }, versions: versions.versions.slice(0, 2) };
  const user = open();
  await user.click((await screen.findAllByRole('button', { name: /^Delete the backup/ }))[0]);
  expect(await screen.findByText(/Deletes 1 backup/)).toBeInTheDocument();
  expect(screen.queryByText(/This file no longer exists/)).not.toBeInTheDocument();
  await user.keyboard('{Escape}');

  await user.click(screen.getByRole('button', { name: 'Delete all' }));
  expect(await screen.findByText(/This file no longer exists/)).toBeInTheDocument();
  expect(screen.queryByText(/stays/)).not.toBeInTheDocument();
});

it.each(['Delete all', /^Delete the backup/])(
  '%s warns even when other versions were there: they can be gone by now',
  async (name) => {
    vi.spyOn(api, 'cleanupFileBackups').mockResolvedValue(plan('one', NEWEST));
    const user = open();
    await user.click((await screen.findAllByRole('button', { name }))[0]);
    expect(
      await screen.findByText('This may delete the last version you can restore.'),
    ).toBeInTheDocument();
  },
);

it('says what a file keeps when all its versions go', async () => {
  vi.spyOn(api, 'cleanupFileBackups').mockResolvedValue(plan('one', NEWEST));
  const user = open();
  await user.click(await screen.findByRole('button', { name: 'Delete all' }));
  expect(await screen.findByText('The file itself stays as it is.')).toBeInTheDocument();
  expect(screen.getByText(/a copy marked “Before attaching”/)).toBeInTheDocument();
});

it('keeps the state from before attaching out of what can be deleted', async () => {
  versions = { ...versions, versions: versions.versions.slice(2) };
  open();
  expect(await screen.findByText('Before attaching')).toBeInTheDocument();
  expect(screen.queryByRole('button', { name: /^Delete/ })).not.toBeInTheDocument();
});

it('saves every limit, with the ones that were not touched as they were', async () => {
  vi.mocked(api.getFileBackupRetention).mockResolvedValue({ keep: 7, days: 0, max_mb: 250 });
  const save = vi
    .spyOn(api, 'saveFileBackupRetention')
    .mockResolvedValue({ keep: 7, days: 90, max_mb: 250 });
  const user = open();
  await user.click(
    await screen.findByRole('button', { name: 'Kept: 7 per file · 250 MiB in total' }),
  );
  const panel = within(screen.getByRole('dialog', { name: 'Kept automatically' }));
  await user.click(
    within(panel.getByRole('radiogroup', { name: 'Days kept' })).getByRole('radio', { name: '90' }),
  );
  await user.click(panel.getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(save).toHaveBeenCalledWith({ keep: 7, days: 90, max_mb: 250 }));
});

it('shows the next file, with the focus on it, once a file has no backups left', async () => {
  vi.spyOn(api, 'cleanupFileBackups').mockResolvedValue(plan('one', NEWEST));
  // A link from the note opened the page at it.
  const user = open(`/?path=${encodeURIComponent(NOTE)}`);
  await user.click(await screen.findByRole('button', { name: 'Delete all' }));
  const go = await confirm();
  vi.mocked(api.listFileBackups).mockResolvedValue({
    files: [{ path: OTHER, versions: 3, latest: '2026-12-01T10:00:00Z' }],
  });
  await user.click(go);
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  const next = screen.getByRole('listitem', { current: true });
  expect(next).toHaveTextContent('CLAUDE.md');
  expect(next).toHaveFocus();
});

it.each([
  ['here', 'Remove leftovers'],
  ['elsewhere', null],
])('shows the next file when the one a link asked for is removed %s', async (_, button) => {
  vi.spyOn(api, 'cleanupFileBackups').mockResolvedValue(plan('one', NEWEST));
  const user = open(`/?path=${encodeURIComponent(NOTE)}`);
  await screen.findByRole('button', { name: 'Delete all' });
  vi.mocked(api.listFileBackups).mockResolvedValue({
    files: [{ path: OTHER, versions: 3, latest: '2026-12-01T10:00:00Z' }],
  });
  if (button) {
    await user.click(screen.getByRole('button', { name: button }));
    await user.click(await confirm());
  } else {
    // Coming back to the tab reads the list again.
    window.dispatchEvent(new Event('visibilitychange'));
  }
  await waitFor(() =>
    expect(screen.getByRole('listitem', { current: true })).toHaveTextContent('CLAUDE.md'),
  );
});

it('does not show another file for a link to one without backups', async () => {
  open('/?path=/home/me/none.md');
  expect(await screen.findByText('No file backups yet')).toBeInTheDocument();
});

it('says in a project too that the two kinds count separately', async () => {
  app.isProjectMode = true;
  open();
  expect(await screen.findByText(/“Before a write” and “Overwritten edits”/)).toBeInTheDocument();
  expect(screen.queryByRole('button', { name: /^Kept:/ })).not.toBeInTheDocument();
});

it('keeps the open file open when a cleanup changes the order of the files', async () => {
  vi.spyOn(api, 'cleanupFileBackups').mockResolvedValue(plan('one', NEWEST));
  const user = open();
  await user.click(await screen.findByRole('button', { name: 'Clean up old backups' }));
  const go = await confirm();
  const { files } = await api.listFileBackups();
  vi.mocked(api.listFileBackups).mockResolvedValue({ files: [...files].reverse() });
  await user.click(go);
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  expect(screen.getAllByRole('listitem')[0]).toHaveTextContent('CLAUDE.md');
  expect(screen.getByRole('listitem', { current: true })).toHaveTextContent('build.md');
});
