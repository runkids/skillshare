import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, expect, it, vi } from 'vitest';
import { ApiError, api } from '../../api/client';
import type { Overview } from '../../api/types/resources';
import { AppProvider } from '../../context/AppContext';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import { useState } from 'react';
import MemoryNotes from './MemoryNotes';

function Notes() {
  const [creating, setCreating] = useState(false);
  return (
    <>
      <button type="button" onClick={() => setCreating(true)}>
        New note
      </button>
      <MemoryNotes creating={creating} setCreating={setCreating} />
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
      moveMemoryNote: vi.fn(),
      getMemoryGuidance: vi.fn(),
      planMemoryGuidance: vi.fn(),
      linkMemoryIndex: vi.fn(),
      checkMemory: vi.fn(),
      getOverview: vi.fn(),
      listMemoryHandoffs: vi.fn(),
      recallMemory: vi.fn(),
    },
  };
});
vi.mock('../instructions/InstructionsEditorDialog', () => ({
  default: ({ content, onSave }: { content: string; onSave: (value: string) => Promise<void> }) => (
    <button onClick={() => void onSave(content + '\nupdated')}>Save note</button>
  ),
}));

const noGuidance = { passive: '', active: '' };

const renderNotes = () =>
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <AppProvider>
        <I18nProvider>
          <ToastProvider>
            <MemoryRouter>
              <Notes />
            </MemoryRouter>
          </ToastProvider>
        </I18nProvider>
      </AppProvider>
    </QueryClientProvider>,
  );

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
  vi.mocked(api.readMemoryNote).mockResolvedValue({
    path: 'build.md',
    title: 'Build notes',
    content: '# Build',
    version: 'old',
  });
  vi.mocked(api.writeMemoryNote).mockResolvedValue({
    path: 'build.md',
    title: 'Build notes',
    content: '# Build\nupdated',
    version: 'new',
  });
});

it('keeps a newly created note when updating its index conflicts', async () => {
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized: true,
    notes: [],
    instructions: noGuidance,
    index: { version: 'index-v1', unindexed: [], broken_links: [] },
  });
  vi.mocked(api.linkMemoryIndex).mockRejectedValue(new Error('Index changed'));
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'New note' }));
  await user.type(screen.getByLabelText('File name'), 'decisions.md');
  await user.click(screen.getByRole('button', { name: 'Create' }));
  expect(api.linkMemoryIndex).toHaveBeenCalledWith('decisions.md', 'index-v1');
  expect(await screen.findByText(/Note created.*INDEX.md/)).toBeInTheDocument();
  expect(screen.getByRole('button', { name: 'Save note' })).toBeInTheDocument();
});

it('saves against the version read from disk and offers an instruction entry point', async () => {
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: /Build notes/ }));
  await user.click(await screen.findByRole('button', { name: 'Edit' }));
  await user.click(await screen.findByRole('button', { name: 'Save note' }));
  expect(api.writeMemoryNote).toHaveBeenCalledWith('build.md', '# Build\nupdated', 'old');
  expect(screen.getByRole('link', { name: 'Open AGENTS.md' })).toHaveAttribute(
    'href',
    '/?tab=instructions',
  );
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
      index: { version: 'starter-index', unindexed: [], broken_links: [] },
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
  await screen.findByRole('button', { name: 'Save note' });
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
    invalid: [],
    root: '/state',
    template: '## Goal\n',
  });
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: 'New handoff' }));
  await user.type(screen.getByLabelText('Name'), 'tests');
  await user.keyboard('{Escape}');
  await user.type(screen.getByRole('searchbox'), 'docker');
  expect(screen.queryByRole('button', { name: 'New handoff' })).not.toBeInTheDocument();
  await user.clear(screen.getByRole('searchbox'));
  await user.click(await screen.findByRole('button', { name: 'New handoff' }));
  expect(screen.getByLabelText('Name')).toHaveValue('tests');
});

it('links two notes in a row, each against the INDEX.md the last link wrote', async () => {
  let version = 1;
  const linked: string[] = [];
  const unlisted = () => ['a.md', 'b.md'].filter((path) => !linked.includes(path));
  vi.mocked(api.listMemoryNotes).mockImplementation(async () => ({
    root: '/shared/extras/memory',
    initialized: true,
    notes: ['a.md', 'b.md'].map((path) => ({ path, title: path, version: 'v' })),
    instructions: noGuidance,
    index: { version: `index-${version}`, unindexed: unlisted(), broken_links: [] },
  }));
  vi.mocked(api.checkMemory).mockImplementation(async () => ({
    findings: unlisted().map((path) => ({ code: 'unindexed', path, paths: [path], detail: '' })),
  }));
  vi.mocked(api.linkMemoryIndex).mockImplementation(async (path) => {
    linked.push(path);
    version++;
    return { path: 'INDEX.md', title: 'Index', version: `index-${version}` };
  });
  const user = userEvent.setup();
  renderNotes();
  await user.click(await screen.findByRole('button', { name: '2 items to check' }));
  await user.click(screen.getByRole('button', { name: 'Add to INDEX: a.md' }));
  const second = screen.getByRole('button', { name: 'Add to INDEX: b.md' });
  await waitFor(() => expect(second).toBeEnabled());
  await user.click(second);
  expect(await screen.findByText('Nothing needs attention')).toBeInTheDocument();
  expect(vi.mocked(api.linkMemoryIndex).mock.calls).toEqual([
    ['a.md', 'index-1'],
    ['b.md', 'index-2'],
  ]);
});

it('opens a recall hit added outside the dashboard after the tree loaded', async () => {
  const user = userEvent.setup();
  renderNotes();
  const search = await screen.findByRole('searchbox');
  const note = { path: 'external.md', title: 'External', version: 'new' };
  vi.mocked(api.listMemoryNotes).mockResolvedValue({
    root: '/shared/extras/memory',
    initialized: true,
    notes: [{ path: 'build.md', title: 'Build notes', version: 'old' }, note],
    instructions: noGuidance,
  });
  vi.mocked(api.recallMemory).mockResolvedValue({
    hits: [
      {
        path: note.path,
        heading: 'External',
        start: 1,
        end: 2,
        excerpt: 'Docker',
        matched: ['docker'],
        partial: false,
      },
    ],
  });
  vi.mocked(api.readMemoryNote).mockResolvedValue({ ...note, content: 'New Docker notes' });
  await user.type(search, 'docker');
  await user.click(await screen.findByRole('button', { name: /external\.md/i }));
  await waitFor(() => expect(api.readMemoryNote).toHaveBeenCalledWith(note.path));
});
