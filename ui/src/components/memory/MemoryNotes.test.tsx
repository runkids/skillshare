import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { RouterProvider, createMemoryRouter } from 'react-router-dom';
import { beforeEach, expect, it, vi } from 'vitest';
import { ApiError, api } from '../../api/client';
import type { Overview } from '../../api/types/resources';
import { AppProvider } from '../../context/AppContext';
import { I18nProvider } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import { ToastProvider } from '../Toast';
import { useState } from 'react';
import MemoryNotes from './MemoryNotes';
import type { MemoryDialog } from './memoryDialog';

function Notes() {
  const [dialog, setDialog] = useState<MemoryDialog | null>(null);
  return (
    <>
      <button type="button" onClick={() => setDialog({ kind: 'create' })}>
        New note
      </button>
      <button type="button" onClick={() => setDialog({ kind: 'checks' })}>
        Checks
      </button>
      <MemoryNotes dialog={dialog} setDialog={setDialog} />
    </>
  );
}

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      listMemoryNotes: vi.fn(),
      initMemory: vi.fn(),
      readMemoryNote: vi.fn(),
      writeMemoryNote: vi.fn(),
      deleteMemoryNote: vi.fn(),
      archiveMemoryNote: vi.fn(),
      restoreMemoryNote: vi.fn(),
      moveMemoryNote: vi.fn(),
      getMemoryGuidance: vi.fn(),
      planMemoryGuidance: vi.fn(),
      linkMemoryIndex: vi.fn(),
      previewMemoryIndexLink: vi.fn(),
      checkMemory: vi.fn(),
      getOverview: vi.fn(),
      listMemoryHandoffs: vi.fn(),
      recallMemory: vi.fn(),
      planMemoryReview: vi.fn(),
      planMemoryProperties: vi.fn(),
    },
  };
});
vi.mock('../CodeEditor', () => ({
  default: ({
    value,
    onChange,
    ariaLabel,
  }: {
    value: string;
    onChange: (value: string) => void;
    ariaLabel: string;
  }) => (
    <textarea aria-label={ariaLabel} value={value} onChange={(e) => onChange(e.target.value)} />
  ),
}));

const noGuidance = { passive: '', active: '' };

const renderNotes = () => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const view = render(
    <QueryClientProvider client={client}>
      <AppProvider>
        <I18nProvider>
          <ToastProvider>
            <RouterProvider router={createMemoryRouter([{ path: '*', element: <Notes /> }])} />
          </ToastProvider>
        </I18nProvider>
      </AppProvider>
    </QueryClientProvider>,
  );
  return { ...view, client };
};

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(api.getMemoryGuidance).mockResolvedValue({
    scope: 'global',
    instructions: noGuidance,
    targets: [],
  });
  vi.mocked(api.checkMemory).mockResolvedValue({ findings: [] });
  vi.mocked(api.getOverview).mockResolvedValue({ isProjectMode: false } as Overview);
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized: true,
    notes: [{ path: 'build.md', title: 'Build notes', version: 'old' }],
    instructions: { passive: 'Read the shared notes.', active: 'Save lasting facts.' },
  });
  vi.mocked(api.readMemoryNote).mockImplementation(async (path) => ({
    path,
    title: 'Build notes',
    content: '# Build',
    version: 'old',
  }));
  vi.mocked(api.writeMemoryNote).mockImplementation(async (path, content) => ({
    path,
    title: 'Build notes',
    content,
    version: 'new',
  }));
});

it('keeps a newly created note when updating its index conflicts', async () => {
  vi.mocked(api.listMemoryNotes).mockImplementation(async () => ({
    root: '/shared/extras/memory',
    initialized: true,
    notes: vi.mocked(api.writeMemoryNote).mock.calls.map(([path]) => ({
      path,
      title: 'decisions',
      version: 'new',
    })),
    instructions: noGuidance,
    index: { path: 'INDEX.md', version: 'index-v1', unindexed: [], broken_links: [] },
  }));
  vi.mocked(api.linkMemoryIndex).mockRejectedValue(new Error('Index changed'));
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'New note' }));
  await user.type(screen.getByLabelText('File name'), 'decisions.md');
  await user.click(screen.getByRole('button', { name: 'Create' }));
  expect(api.linkMemoryIndex).toHaveBeenCalledWith('decisions.md', 'index-v1');
  expect(await screen.findByText(/Note created.*INDEX.md/)).toBeInTheDocument();
  expect(await screen.findByRole('textbox', { name: 'Build notes' })).toBeInTheDocument();
});

it('leaves an index that seems to hold a credential alone when creating a note', async () => {
  vi.mocked(api.listMemoryNotes).mockImplementation(async () => ({
    root: '/shared/extras/memory',
    initialized: true,
    notes: [
      { path: 'index.md', title: 'index.md', version: 'index-v1', sensitive: true },
      ...vi.mocked(api.writeMemoryNote).mock.calls.map(([path]) => ({
        path,
        title: 'decisions',
        version: 'new',
      })),
    ],
    instructions: noGuidance,
    index: { path: 'index.md', version: 'index-v1', unindexed: [], broken_links: [] },
  }));
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'New note' }));
  await user.type(screen.getByLabelText('File name'), 'decisions.md');
  await user.click(screen.getByRole('button', { name: 'Create' }));
  await waitFor(() => expect(api.writeMemoryNote).toHaveBeenCalled());
  expect(await screen.findByRole('textbox', { name: 'Build notes' })).toBeInTheDocument();
  expect(api.linkMemoryIndex).not.toHaveBeenCalled();
});

const edit = async (user: ReturnType<typeof userEvent.setup>, text: string) => {
  await waitFor(() => expect(screen.getByRole('button', { name: 'Edit' })).toBeEnabled());
  await user.click(screen.getByRole('button', { name: 'Edit' }));
  const box = await screen.findByRole('textbox', { name: 'Build notes' });
  if (text) await user.type(box, text);
};

it('saves against the version read from disk', async () => {
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, '!');
  await user.click(screen.getByRole('button', { name: 'Save' }));
  expect(api.writeMemoryNote).toHaveBeenCalledWith('build.md', '# Build!', 'old');
  expect(await screen.findByRole('button', { name: 'Edit' })).toBeInTheDocument();
});

it('keeps a draft through a conflict and asks before it replaces the newer note', async () => {
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, '!');
  vi.mocked(api.writeMemoryNote).mockRejectedValueOnce(
    new ApiError(409, 'changed', { code: 'memory_conflict' }),
  );
  vi.mocked(api.readMemoryNote).mockResolvedValue({
    path: 'build.md',
    title: 'Build notes',
    content: '# Theirs',
    version: 'theirs',
  });
  await user.click(screen.getByRole('button', { name: 'Save' }));
  await user.click(await screen.findByRole('button', { name: 'Save my draft' }));
  expect(api.writeMemoryNote).toHaveBeenCalledTimes(1);
  await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Save' }));
  expect(api.writeMemoryNote).toHaveBeenLastCalledWith('build.md', '# Build!', 'theirs');
});

it('keeps a draft that was refused because it holds a password', async () => {
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, '!');
  vi.mocked(api.writeMemoryNote).mockRejectedValueOnce(
    new ApiError(400, 'raw server text', { code: 'memory_secret' }),
  );
  await user.click(screen.getByRole('button', { name: 'Save' }));
  await screen.findByText(/Take the value out and try again/);
  await user.click(screen.getByRole('button', { name: 'Save' }));
  expect(api.writeMemoryNote).toHaveBeenLastCalledWith('build.md', '# Build!', 'old');
});

it('keeps a draft whose note was deleted elsewhere, and saving puts the note back', async () => {
  const user = userEvent.setup();
  const { client } = renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, '!');
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized: true,
    notes: [{ path: 'INDEX.md', title: 'Index', version: 'v' }],
    instructions: noGuidance,
  });
  const missing = new ApiError(404, 'no such file', { code: 'memory_not_found' });
  vi.mocked(api.readMemoryNote).mockRejectedValue(missing);
  vi.mocked(api.writeMemoryNote).mockRejectedValueOnce(
    new ApiError(409, 'changed', { code: 'memory_conflict' }),
  );
  await act(() => client.invalidateQueries({ queryKey: queryKeys.memory.all }));
  expect(screen.getByRole('textbox', { name: 'Build notes' })).toHaveValue('# Build!');
  await user.click(screen.getByRole('button', { name: 'Save' }));
  await screen.findByText(/moved or deleted/);
  await user.click(screen.getByRole('button', { name: 'Save' }));
  expect(api.writeMemoryNote).toHaveBeenLastCalledWith('build.md', '# Build!', '');
});

it.each([
  ['the only note', true],
  ['the whole folder', false],
])('keeps a draft when %s was deleted elsewhere', async (_, initialized) => {
  const user = userEvent.setup();
  const { client } = renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, '!');
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized,
    notes: [],
    instructions: noGuidance,
  });
  vi.mocked(api.readMemoryNote).mockRejectedValue(
    new ApiError(404, 'no such file', { code: 'memory_not_found' }),
  );
  await act(() => client.invalidateQueries({ queryKey: queryKeys.memory.all }));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: /^Build notes/ })).not.toBeInTheDocument(),
  );
  expect(screen.getByRole('textbox', { name: 'Build notes' })).toHaveValue('# Build!');
});

it('keeps a draft when the list cannot be read again', async () => {
  const user = userEvent.setup();
  const { client } = renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, '!');
  vi.mocked(api.listMemoryNotes).mockRejectedValue(new Error('Server is restarting'));
  await act(() => client.invalidateQueries({ queryKey: queryKeys.memory.list }));
  expect(await screen.findByText('Server is restarting')).toBeInTheDocument();
  expect(screen.getByRole('textbox', { name: 'Build notes' })).toHaveValue('# Build!');
});

it('asks before another note takes the place of a draft, and keeps it when told to', async () => {
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized: true,
    notes: [
      { path: 'build.md', title: 'Build notes', version: 'old' },
      { path: 'deploy.md', title: 'Deploy notes', version: 'old' },
    ],
    instructions: noGuidance,
  });
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, '!');
  await user.click(screen.getByRole('button', { name: /Deploy notes/ }));
  await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cancel' }));
  expect(screen.getByRole('textbox', { name: 'Build notes' })).toHaveValue('# Build!');
});

it('asks before Escape drops a draft, keeps it when told to, and leaves a clean editor at once', async () => {
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, '!');
  // Wherever the focus is: here it has left the editor.
  act(() => screen.getByRole('textbox', { name: 'Build notes' }).blur());
  await user.keyboard('{Escape}');
  expect(within(screen.getByRole('dialog')).getByText('Unsaved Changes')).toBeInTheDocument();
  // The same key answers the question with "keep editing", and does not ask again by itself.
  await user.keyboard('{Escape}');
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  expect(screen.getByRole('textbox', { name: 'Build notes' })).toHaveValue('# Build!');
  await user.keyboard('{Escape}');
  await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Discard' }));
  expect(await screen.findByRole('button', { name: 'Edit' })).toBeInTheDocument();
  expect(api.writeMemoryNote).not.toHaveBeenCalled();
  // Nothing typed, nothing to ask.
  await edit(user, '');
  await user.keyboard('{Escape}');
  expect(await screen.findByRole('button', { name: 'Edit' })).toBeInTheDocument();
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
});

it('moves a note with its read version and selects the new path', async () => {
  vi.mocked(api.moveMemoryNote).mockImplementation(async () => {
    vi.mocked(api.listMemoryNotes).mockResolvedValue({
      root: '/shared/extras/memory',
      initialized: true,
      instructions: noGuidance,
      notes: [{ path: 'wiki/build.md', title: 'Moved build', version: 'v2' }],
    });
    vi.mocked(api.readMemoryNote).mockResolvedValue({
      path: 'wiki/build.md',
      title: 'Moved build',
      content: '# Moved build',
      version: 'v2',
    });
    return { path: 'wiki/build.md', title: 'Moved build', version: 'v2' };
  });
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  await user.click(await screen.findByRole('menuitem', { name: 'Move or rename' }));
  const field = within(screen.getByRole('dialog')).getByLabelText('New path');
  await user.clear(field);
  await user.type(field, 'wiki/build.md');
  await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Move' }));
  expect(api.moveMemoryNote).toHaveBeenCalledWith('build.md', 'wiki/build.md', 'old');
  expect(await screen.findByRole('heading', { name: 'Moved build' })).toBeInTheDocument();
  expect(screen.getByRole('link', { name: 'Restore in Backup Files' })).toHaveAttribute(
    'href',
    '/backup?tab=files&path=%2Fshared%2Fextras%2Fmemory%2Fbuild.md',
  );
});

it('creates a Markdown note without overwriting an existing version', async () => {
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'New note' }));
  const dialog = screen.getByRole('dialog');
  await user.type(within(dialog).getByLabelText('File name'), 'decisions.md');
  await user.click(within(dialog).getByRole('button', { name: 'Create' }));
  expect(api.writeMemoryNote).toHaveBeenCalledWith('decisions.md', '# decisions\n', '');
});

it('requires confirmation and deletes the version shown in the preview', async () => {
  vi.mocked(api.deleteMemoryNote).mockResolvedValue({ success: true, path: 'build.md' });
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  await user.click(await screen.findByRole('menuitem', { name: 'Delete note' }));
  expect(api.deleteMemoryNote).not.toHaveBeenCalled();
  await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cancel' }));
  expect(api.deleteMemoryNote).not.toHaveBeenCalled();
  await user.click(screen.getByRole('button', { name: 'More actions' }));
  await user.click(await screen.findByRole('menuitem', { name: 'Delete note' }));
  await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete note' }));
  expect(api.deleteMemoryNote).toHaveBeenCalledWith('build.md', 'old');
});

it('archives only with a reason, sending the version that was read, and keeps the reason when refused', async () => {
  vi.mocked(api.archiveMemoryNote).mockRejectedValue(
    new ApiError(409, 'changed', { code: 'memory_conflict' }),
  );
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  await user.click(await screen.findByRole('menuitem', { name: 'Archive note' }));
  const dialog = screen.getByRole('dialog');
  const confirm = within(dialog).getByRole('button', { name: 'Archive' });
  expect(confirm).toBeDisabled();
  const field = within(dialog).getByLabelText('Why it no longer applies');
  await user.type(field, '  Fixed upstream ');
  await user.click(confirm);
  expect(api.archiveMemoryNote).toHaveBeenCalledWith('build.md', 'Fixed upstream', 'old');
  expect(await screen.findByText(/This note changed elsewhere/)).toBeInTheDocument();
  expect(field).toHaveValue('  Fixed upstream ');
  expect(api.deleteMemoryNote).not.toHaveBeenCalled();
});

it('keeps the destination draft open when the source version is stale', async () => {
  vi.mocked(api.moveMemoryNote).mockRejectedValue(
    new ApiError(409, 'changed', { code: 'memory_conflict' }),
  );
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  await user.click(await screen.findByRole('menuitem', { name: 'Move or rename' }));
  const field = within(screen.getByRole('dialog')).getByLabelText('New path');
  await user.clear(field);
  await user.type(field, 'wiki/renamed.md');
  await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Move' }));
  expect(await screen.findByText(/This note changed elsewhere/)).toBeInTheDocument();
  expect(field).toHaveValue('wiki/renamed.md');
  expect(screen.getByRole('dialog')).toBeInTheDocument();
});

it('initializes missing starters before creating and linking the first note', async () => {
  const empty = {
    root: '/shared/extras/memory',
    initialized: false,
    notes: [],
    instructions: noGuidance,
  };
  vi.mocked(api.listMemoryNotes)
    .mockResolvedValueOnce(empty)
    .mockResolvedValue({
      ...empty,
      initialized: true,
      notes: [{ path: 'decision.md', title: 'decision', version: 'new' }],
      index: { path: 'index.md', version: 'starter-index', unindexed: [], broken_links: [] },
    });
  vi.mocked(api.initMemory).mockResolvedValue({ success: true, root: empty.root });
  vi.mocked(api.linkMemoryIndex).mockResolvedValue({
    path: 'INDEX.md',
    title: 'Shared memory',
    version: 'linked-index',
  });
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('button', { name: 'Create memory' });
  await user.click(screen.getByRole('button', { name: 'New note' }));
  await user.type(screen.getByLabelText('File name'), 'decision.md');
  await user.click(screen.getByRole('button', { name: 'Create' }));
  await screen.findByRole('textbox', { name: 'Build notes' });
  expect(api.initMemory).toHaveBeenCalledOnce();
  expect(vi.mocked(api.initMemory).mock.invocationCallOrder[0]).toBeLessThan(
    vi.mocked(api.writeMemoryNote).mock.invocationCallOrder[0],
  );
  expect(api.linkMemoryIndex).toHaveBeenCalledWith('decision.md', 'starter-index');
});

it('keeps a handoff being written while a search takes its section away', async () => {
  vi.mocked(api.getOverview).mockResolvedValue({ isProjectMode: true } as Overview);
  vi.mocked(api.recallMemory).mockResolvedValue({ hits: [] });
  vi.mocked(api.listMemoryHandoffs).mockResolvedValue({
    handoffs: [],
    completed: [],
    invalid: [],
    root: '/state',
    template: '## Goal\n',
  });
  const user = userEvent.setup();
  const view = renderNotes();
  await user.click(await screen.findByRole('button', { name: 'New handoff' }));
  await user.click(await screen.findByRole('button', { name: 'Write it myself' }));
  await user.type(screen.getByLabelText('Name'), 'tests');
  await user.keyboard('{Escape}');
  await user.type(screen.getByRole('searchbox'), 'docker');
  expect(screen.queryByRole('button', { name: 'New handoff' })).not.toBeInTheDocument();
  await user.clear(screen.getByRole('searchbox'));
  await user.click(await screen.findByRole('button', { name: 'New handoff' }));
  expect(screen.getByLabelText('Name')).toHaveValue('tests');
  // Another tab or page takes the whole section away.
  view.unmount();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'New handoff' }));
  expect(screen.getByLabelText('Name')).toHaveValue('tests');
});

it('lists every note the index leaves out in one write, against the file that was shown', async () => {
  let listed = false;
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized: true,
    notes: ['a.md', 'b.md'].map((path) => ({ path, title: path, version: 'v' })),
    instructions: noGuidance,
  });
  vi.mocked(api.checkMemory).mockImplementation(async () => ({
    findings: listed
      ? []
      : ['a.md', 'b.md'].map((path) => ({
          code: 'unindexed',
          path,
          paths: [path],
          target: 'INDEX.md',
          detail: '',
        })),
  }));
  vi.mocked(api.readMemoryNote).mockImplementation(async (path) => ({
    path,
    title: path,
    content: '# Notes\n',
    version: 'index-1',
  }));
  vi.mocked(api.writeMemoryNote).mockImplementation(async (path) => {
    listed = true;
    return { path, title: 'Index', version: 'index-2' };
  });
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'a.md' });
  await user.click(screen.getByRole('button', { name: 'Checks' }));
  const dialog = within(await screen.findByRole('dialog'));
  await waitFor(() => expect(dialog.getByRole('button', { name: 'Fix this' })).toBeEnabled());
  await user.click(dialog.getByRole('button', { name: 'Fix this' }));
  await dialog.findByText('All done');
  expect(vi.mocked(api.writeMemoryNote).mock.calls).toEqual([
    ['INDEX.md', '# Notes\n\n- [a.md](<a.md>)\n- [b.md](<b.md>)\n', 'index-1', true],
  ]);
});

it('fixes two links in a row, each against the file the last fix wrote', async () => {
  let content = '- [One](one.md)\n- [Two](two.md)\n';
  const version = () => `index-${content.length}`;
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized: true,
    notes: [
      { path: 'INDEX.md', title: 'Index', version: 'v' },
      // A close name must not cause the repair to link to archived advice.
      { path: 'one-old.md', title: 'Old one', version: 'v', archived: '2026-12-01' },
    ],
    instructions: noGuidance,
    index: { path: 'INDEX.md', version: 'v', unindexed: [], broken_links: [] },
  });
  vi.mocked(api.checkMemory).mockImplementation(async () => ({
    findings: ['one.md', 'two.md']
      .filter((target) => content.includes(target))
      .map((target) => ({
        code: 'broken_link',
        path: 'INDEX.md',
        paths: ['INDEX.md'],
        target,
        detail: '',
      })),
  }));
  vi.mocked(api.readMemoryNote).mockImplementation(async (path) => ({
    path,
    title: path,
    content,
    version: version(),
  }));
  vi.mocked(api.writeMemoryNote).mockImplementation(async (path, after) => {
    content = after;
    return { path, title: 'Index', version: version() };
  });
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'INDEX.md' });
  await user.click(screen.getByRole('button', { name: 'Checks' }));
  const dialog = within(await screen.findByRole('dialog'));
  await waitFor(() => expect(dialog.getByRole('button', { name: 'Fix this' })).toBeEnabled());
  await user.click(dialog.getByRole('button', { name: 'Fix this' }));
  await dialog.findByText('1 item left');
  await waitFor(() => expect(dialog.getByRole('button', { name: 'Fix this' })).toBeEnabled());
  // The second half of a double click lands on the next one, which nobody has read.
  await user.click(dialog.getByRole('button', { name: 'Fix this' }));
  expect(api.writeMemoryNote).toHaveBeenCalledTimes(1);
  await new Promise((resolve) => setTimeout(resolve, 510));
  await user.click(dialog.getByRole('button', { name: 'Fix this' }));
  await dialog.findByText('All done');
  expect(vi.mocked(api.writeMemoryNote).mock.calls).toEqual([
    ['INDEX.md', '- [Two](two.md)\n', 'index-32', true],
    ['INDEX.md', '', 'index-16', true],
  ]);
});

it('does not cut a passage when the note that keeps it changed meanwhile', async () => {
  const passage = `The same long passage ${'about builds '.repeat(8)}`;
  let kept = 'v1';
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized: true,
    notes: ['a.md', 'b.md'].map((path) => ({ path, title: path, version: 'v1' })),
    instructions: noGuidance,
  });
  vi.mocked(api.checkMemory).mockResolvedValue({
    findings: [
      {
        code: 'duplicate',
        path: 'a.md',
        paths: ['a.md', 'b.md'],
        detail: '',
        locations: [
          { path: 'a.md', start: 3, end: 3 },
          { path: 'b.md', start: 3, end: 3 },
        ],
      },
    ],
  });
  vi.mocked(api.readMemoryNote).mockImplementation(async (path) => ({
    path,
    title: path,
    content: `# ${path}\n\n${passage}\n`,
    version: path === 'a.md' ? kept : 'v1',
  }));
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'Sort it out' }));
  const dialog = within(await screen.findByRole('dialog'));
  await waitFor(() => expect(dialog.getByRole('button', { name: 'Keep one copy' })).toBeEnabled());
  expect(dialog.getByRole('radio', { name: /Keep the one in “a.md”/ })).toBeChecked();
  kept = 'v2';
  await user.click(dialog.getByRole('button', { name: 'Keep one copy' }));
  expect(await screen.findByText(/changed elsewhere and was read again/)).toBeInTheDocument();
  expect(api.writeMemoryNote).not.toHaveBeenCalled();
});

it('takes back the first cut of a duplicate when the next note refuses its own', async () => {
  const passage = `The same long passage ${'about builds '.repeat(8)}`;
  const text = (path: string) => `# ${path}\n\n${passage}\n`;
  const paths = ['a.md', 'b.md', 'c.md'];
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized: true,
    notes: paths.map((path) => ({ path, title: path, version: 'v1' })),
    instructions: noGuidance,
  });
  vi.mocked(api.checkMemory).mockResolvedValue({
    findings: [
      {
        code: 'duplicate',
        path: 'a.md',
        paths,
        detail: '',
        locations: paths.map((path) => ({ path, start: 3, end: 3 })),
      },
    ],
  });
  vi.mocked(api.readMemoryNote).mockImplementation(async (path) => ({
    path,
    title: path,
    content: text(path),
    version: 'v1',
  }));
  vi.mocked(api.writeMemoryNote).mockImplementation(async (path) => {
    if (path === 'c.md') throw new ApiError(409, 'changed', { code: 'memory_conflict' });
    return { path, title: path, version: 'v2' };
  });
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'Sort it out' }));
  const dialog = within(await screen.findByRole('dialog'));
  await waitFor(() => expect(dialog.getByRole('button', { name: 'Keep one copy' })).toBeEnabled());
  await user.click(dialog.getByRole('button', { name: 'Keep one copy' }));
  expect(await screen.findByText(/changed elsewhere and was read again/)).toBeInTheDocument();
  expect(api.writeMemoryNote).toHaveBeenLastCalledWith('b.md', text('b.md'), 'v2');
});

it('puts the properties the server worked out into the draft, and saves nothing', async () => {
  vi.mocked(api.planMemoryProperties).mockResolvedValue({ content: 'planned' });
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, '!');
  await user.click(screen.getByRole('button', { name: 'Properties' }));
  await user.type(await screen.findByLabelText('Type'), 'guide');
  await user.click(screen.getByRole('button', { name: 'Put in the draft' }));
  expect(api.planMemoryProperties).toHaveBeenLastCalledWith('build.md', '# Build!', {
    type: 'guide',
  });
  await waitFor(() =>
    expect(screen.getByRole('textbox', { name: 'Build notes' })).toHaveValue('planned'),
  );
  expect(api.writeMemoryNote).not.toHaveBeenCalled();
});

it('saves properties over the version they were worked out from', async () => {
  vi.mocked(api.planMemoryProperties).mockResolvedValue({ content: 'planned' });
  vi.mocked(api.writeMemoryNote).mockRejectedValue(
    new ApiError(409, 'changed', { code: 'memory_conflict' }),
  );
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  await user.click(await screen.findByRole('menuitem', { name: 'Properties' }));
  await user.type(await screen.findByLabelText('Type'), 'guide');
  await user.click(screen.getByRole('button', { name: 'Save' }));
  expect(await screen.findByText(/changed elsewhere, so nothing was saved/)).toBeInTheDocument();
  expect(api.writeMemoryNote).toHaveBeenCalledWith('build.md', 'planned', 'old');
});

const reviewDue = (days?: number) => {
  vi.mocked(api.readMemoryNote).mockResolvedValue({
    path: 'build.md',
    title: 'Build notes',
    version: 'old',
    content: '# Build',
  });
  vi.mocked(api.planMemoryReview).mockImplementation(async (content, plan) => ({
    content: `${JSON.stringify(plan)}\n${content}`,
  }));
  vi.mocked(api.checkMemory).mockResolvedValue({
    findings: [
      {
        code: 'review_due',
        path: 'build.md',
        paths: ['build.md'],
        detail: '',
        start: 3,
        review: { due: '2024-01-31', days, version: 'old' },
      },
    ],
  });
};

it('moves a due review on by the interval of the note', async () => {
  reviewDue(30);
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await user.click(screen.getByRole('button', { name: 'Checks' }));
  const dialog = within(await screen.findByRole('dialog'));
  await waitFor(() => expect(dialog.getByRole('button', { name: 'Still valid' })).toBeEnabled());
  await user.click(dialog.getByRole('button', { name: 'Still valid' }));
  expect(api.writeMemoryNote).toHaveBeenCalledWith(
    'build.md',
    '{"confirm":true}\n# Build',
    'old',
    true,
  );
});

it('asks for the next review date when the note has no interval', async () => {
  reviewDue();
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await user.click(screen.getByRole('button', { name: 'Checks' }));
  const dialog = within(await screen.findByRole('dialog'));
  const choice = await dialog.findByRole('radio', { name: /In 90 days/ });
  expect(dialog.getByText(/Choose the next review date/)).toBeInTheDocument();
  expect(dialog.queryByRole('button', { name: 'Still valid' })).toBeNull();
  expect(dialog.getByRole('button', { name: 'Archive' })).toBeEnabled();
  await user.click(choice);
  await user.click(dialog.getByRole('button', { name: 'Still valid' }));
  const day = new Date();
  day.setDate(day.getDate() + 90);
  expect(api.writeMemoryNote).toHaveBeenCalledWith(
    'build.md',
    `{"until":"${day.toLocaleDateString('sv-SE')}"}\n# Build`,
    'old',
    true,
  );
});

it('shows the note beside a reminder about a project file, and reads or writes nothing else', async () => {
  const content =
    '---\ntype: note\nx-skillshare-watch: docs/ci.md\n---\n# Build\n\nUse the new runner.\n';
  vi.mocked(api.readMemoryNote).mockResolvedValue({
    path: 'build.md',
    title: 'Build notes',
    version: 'old',
    content,
  });
  vi.mocked(api.checkMemory).mockResolvedValue({
    findings: [
      {
        code: 'source_changed',
        path: 'build.md',
        paths: ['build.md'],
        detail: '',
        start: 3,
        target: 'docs/ci.md',
      },
    ],
  });
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await user.click(screen.getByRole('button', { name: 'Checks' }));
  const dialog = within(await screen.findByRole('dialog'));
  const line = await dialog.findByText('x-skillshare-watch: docs/ci.md');
  expect(line.parentElement).toHaveAttribute('data-mark');
  expect(dialog.getByText('Use the new runner.')).toBeInTheDocument();
  expect(dialog.getByText('As it is now')).toBeInTheDocument();
  expect(dialog.queryByRole('button', { name: 'Fix this' })).toBeNull();
  expect(vi.mocked(api.readMemoryNote).mock.calls.every(([path]) => path === 'build.md')).toBe(
    true,
  );
  expect(api.writeMemoryNote).not.toHaveBeenCalled();
});

it.each([
  ['the rendered note', false],
  ['its source', true],
])(
  'previews a draft opened from %s without saving it, and keeps it for the editor',
  async (_, source) => {
    const user = userEvent.setup();
    renderNotes();
    await screen.findByRole('heading', { name: 'Build notes' });
    const more = async (name: string) => {
      await user.click(screen.getByRole('button', { name: 'More actions' }));
      await user.click(await screen.findByRole('menuitem', { name }));
    };
    if (source) await more('View source');
    await edit(user, '!');
    await more('View preview');
    expect(await screen.findByRole('heading', { name: 'Build!' })).toBeInTheDocument();
    expect(api.writeMemoryNote).not.toHaveBeenCalled();
    await user.click(screen.getByRole('button', { name: 'Cancel' }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cancel' }));
    await more('View source');
    expect(screen.queryByRole('heading', { name: 'Build!' })).toBeNull();
    expect(screen.getByRole('textbox', { name: 'Build notes' })).toHaveValue('# Build!');
    await user.click(screen.getByRole('button', { name: 'Save' }));
    expect(api.writeMemoryNote).toHaveBeenCalledWith('build.md', '# Build!', 'old');
    // Reading goes on the way it was before the edit.
    await screen.findByRole('button', { name: 'Edit' });
    await user.click(screen.getByRole('button', { name: 'More actions' }));
    expect(
      await screen.findByRole('menuitem', { name: source ? 'View preview' : 'View source' }),
    ).toBeInTheDocument();
  },
);

it('opens a new note in its editor, not in the preview the last draft was left in', async () => {
  vi.mocked(api.listMemoryNotes).mockImplementation(async () => ({
    root: '/shared/extras/memory',
    initialized: true,
    notes: [
      { path: 'build.md', title: 'Build notes', version: 'old' },
      ...vi.mocked(api.writeMemoryNote).mock.calls.map(([path]) => ({
        path,
        title: 'decisions',
        version: 'new',
      })),
    ],
    instructions: noGuidance,
  }));
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, '');
  await user.click(screen.getByRole('button', { name: 'More actions' }));
  await user.click(await screen.findByRole('menuitem', { name: 'View preview' }));
  await user.click(screen.getByRole('button', { name: 'New note' }));
  await user.type(screen.getByLabelText('File name'), 'decisions.md');
  await user.click(screen.getByRole('button', { name: 'Create' }));
  await screen.findByRole('heading', { name: 'decisions' });
  await user.click(screen.getByRole('button', { name: 'More actions' }));
  expect(await screen.findByRole('menuitem', { name: 'View preview' })).toBeInTheDocument();
});

it('keeps a draft, and writes nothing, when a finding opens the editor of the note being previewed', async () => {
  const content =
    '---\ntype: note\nx-skillshare-watch: docs/ci.md\n---\n# Build\n\nUse the new runner.\n';
  vi.mocked(api.readMemoryNote).mockResolvedValue({
    path: 'build.md',
    title: 'Build notes',
    version: 'old',
    content,
  });
  vi.mocked(api.checkMemory).mockResolvedValue({
    findings: [
      {
        code: 'source_changed',
        path: 'build.md',
        paths: ['build.md'],
        detail: '',
        start: 3,
        target: 'docs/ci.md',
      },
    ],
  });
  const user = userEvent.setup();
  renderNotes();
  await screen.findByRole('heading', { name: 'Build notes' });
  await edit(user, 'mine');
  await user.click(screen.getByRole('button', { name: 'More actions' }));
  await user.click(await screen.findByRole('menuitem', { name: 'View preview' }));
  await user.click(screen.getByRole('button', { name: 'Checks' }));
  const dialog = within(await screen.findByRole('dialog'));
  await waitFor(() => expect(dialog.getByRole('button', { name: 'Edit note' })).toBeEnabled());
  await user.click(dialog.getByRole('button', { name: 'Edit note' }));
  expect(await screen.findByRole('textbox', { name: 'Build notes' })).toHaveValue(`${content}mine`);
  expect(api.writeMemoryNote).not.toHaveBeenCalled();
});

it('edits neither index for a new note when a folder has two', async () => {
  const user = userEvent.setup();
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized: true,
    notes: [
      { path: 'INDEX.md', title: 'Mine', version: 'a' },
      { path: 'index.md', title: 'Also mine', version: 'b' },
    ],
    instructions: noGuidance,
    index: {
      path: 'INDEX.md',
      version: 'a',
      unindexed: [],
      broken_links: [],
      conflict: ['INDEX.md', 'index.md'],
    },
  });
  renderNotes();
  await user.click(await screen.findByRole('button', { name: /New note/ }));
  const dialog = within(screen.getByRole('dialog'));
  await user.type(dialog.getByLabelText('File name'), 'decisions.md');
  await user.click(dialog.getByRole('button', { name: 'Create' }));
  await waitFor(() =>
    expect(api.writeMemoryNote).toHaveBeenCalledWith('decisions.md', '# decisions\n', ''),
  );
  expect(api.linkMemoryIndex).not.toHaveBeenCalled();
});

it('works out no review date from a note that changed since the check', async () => {
  reviewDue(30);
  vi.mocked(api.readMemoryNote).mockResolvedValue({
    path: 'build.md',
    title: 'Build notes',
    content: '# Newer',
    version: 'new',
  });
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'Checks' }));
  const dialog = within(await screen.findByRole('dialog'));
  expect(await dialog.findByText(/changed/i)).toBeInTheDocument();
  expect(api.planMemoryReview).not.toHaveBeenCalled();
});

it('ignores a note that arrives after the user went on to another one or another search', async () => {
  const hit = (path: string) => ({
    path,
    heading: `Part of ${path}`,
    start: 1,
    end: 1,
    version: 'old',
    excerpt: 'text',
    matched: ['docker'],
    partial: false,
  });
  vi.mocked(api.recallMemory).mockResolvedValue({ hits: [hit('build.md'), hit('deploy.md')] });
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    initialized: true,
    root: '/notes',
    notes: ['build.md', 'deploy.md'].map((path) => ({ path, title: path, version: 'old' })),
  } as Awaited<ReturnType<typeof api.listMemoryNotes>>);
  const waiting: Record<string, (() => void)[]> = { 'build.md': [], 'deploy.md': [] };
  HTMLElement.prototype.scrollIntoView = vi.fn();
  const answer = (path: string) => act(async () => waiting[path].splice(0).forEach((go) => go()));
  const user = userEvent.setup();
  renderNotes();
  const box = await screen.findByRole('searchbox');
  await screen.findByRole('heading', { name: 'build.md' });
  vi.mocked(api.readMemoryNote).mockImplementation(
    (path) =>
      new Promise((resolve) => {
        waiting[path].push(() => resolve({ path, title: path, version: 'old', content: '# x' }));
      }),
  );
  await user.type(box, 'docker');
  await user.click(await screen.findByRole('button', { name: /Part of build\.md/ }));
  await user.click(screen.getByRole('button', { name: /Part of deploy\.md/ }));
  await answer('deploy.md');
  expect(await screen.findByRole('heading', { name: 'deploy.md' })).toBeInTheDocument();
  await answer('build.md');
  expect(screen.getByRole('heading', { name: 'deploy.md' })).toBeInTheDocument();
  expect(screen.queryByRole('heading', { name: 'build.md' })).not.toBeInTheDocument();
  // Typing on while a note loads keeps the search.
  await user.type(box, 'docker');
  await user.click(await screen.findByRole('button', { name: /Part of build\.md/ }));
  await user.type(box, 'x');
  await answer('build.md');
  expect(box).toHaveValue('dockerx');
});
