import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState } from 'react';
import { act, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, expect, it, vi } from 'vitest';
import { ApiError, api } from '../../api/client';
import type { MemoryHandoff } from '../../api/memory';
import type { Overview } from '../../api/types/resources';
import { AppProvider } from '../../context/AppContext';
import { I18nProvider } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import { ToastProvider } from '../Toast';
import MemoryHandoffs from './MemoryHandoffs';
import type { HandoffDraft } from './NewHandoffDialog';

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      getOverview: vi.fn(),
      listMemoryHandoffs: vi.fn(),
      previewMemoryHandoff: vi.fn(),
      createMemoryHandoff: vi.fn(),
      completeMemoryHandoff: vi.fn(),
      deleteMemoryHandoff: vi.fn(),
      getMemoryGuidance: vi.fn(),
    },
  };
});

const handoff = (more: Partial<MemoryHandoff> = {}): MemoryHandoff => ({
  id: 'search',
  content: '## Goal\n\nSearch by section\n',
  status: 'pending',
  version: 'v1',
  path: '/state/search.md',
  updated_at: '2026-12-01T00:00:00Z',
  warnings: [],
  ...more,
});
const list = (...handoffs: MemoryHandoff[]) =>
  vi.mocked(api.listMemoryHandoffs).mockResolvedValue({
    handoffs: handoffs.filter(({ status }) => status !== 'completed'),
    completed: handoffs.filter(({ status }) => status === 'completed'),
    invalid: [],
    root: '/state',
    template: '## Goal\n',
  });

function Page() {
  const [draft, setDraft] = useState<HandoffDraft | null>(null);
  return <MemoryHandoffs id="handoffs" draft={draft} setDraft={setDraft} />;
}

const renderHandoffs = (projectRoot: string | undefined = '/project') => {
  vi.mocked(api.getOverview).mockResolvedValue({
    isProjectMode: !!projectRoot,
    projectRoot,
  } as Overview);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <AppProvider>
        <I18nProvider>
          <ToastProvider>
            <MemoryRouter>
              <Page />
            </MemoryRouter>
          </ToastProvider>
        </I18nProvider>
      </AppProvider>
    </QueryClientProvider>,
  );
  return client;
};
/** Presses a confirming button once a double click can no longer be what presses it. */
const confirm = async (user: ReturnType<typeof userEvent.setup>, name: string) => {
  await new Promise((resolve) => setTimeout(resolve, 510));
  await user.click(await button(name));
};
const button = (name: string | RegExp) => screen.findByRole('button', { name });

beforeEach(() => {
  vi.clearAllMocks();
  list(handoff());
  vi.mocked(api.getMemoryGuidance).mockResolvedValue({
    scope: 'project',
    instructions: { passive: '', active: '' },
    targets: [{ name: 'codex', state: 'configured' }],
  });
});

const open = async (user: ReturnType<typeof userEvent.setup>) =>
  user.click(await button(/^Search by section/));

it('copies for any agent how to read, take over and close a handoff, from the row', async () => {
  const user = userEvent.setup();
  renderHandoffs();
  await user.click(await button('Copy for an agent: search'));
  const copied = await navigator.clipboard.readText();
  expect(copied).toContain('the project in <project>');
  expect(copied).toContain('skillshare extras memory resume search -p --json');
  expect(copied).toContain('--claim');
  expect(copied).toContain('--complete');
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
});

it('does not tell the next agent to take over what is taken already', async () => {
  list(handoff({ status: 'claimed', owner: 'codex' }));
  const user = userEvent.setup();
  renderHandoffs();
  await open(user);
  await user.click(await button('Copy for an agent: search'));
  const copied = await navigator.clipboard.readText();
  expect(copied).toContain('codex already took over');
  expect(copied).not.toContain('--claim');
});

it('completes only after a confirmation', async () => {
  list(handoff({ status: 'claimed', owner: 'codex' }));
  vi.mocked(api.completeMemoryHandoff).mockResolvedValue(handoff({ status: 'completed' }));
  const user = userEvent.setup();
  renderHandoffs();
  await open(user);
  await user.click(await button('Close handoff'));
  await user.click(await button('Back'));
  await user.click(await button('Close handoff'));
  expect(api.completeMemoryHandoff).not.toHaveBeenCalled();
  await confirm(user, 'Close handoff');
  expect(api.completeMemoryHandoff).toHaveBeenCalledWith('search', 'v1', undefined);
});

it('sends the version that was read before completing, not one that arrived meanwhile', async () => {
  vi.mocked(api.completeMemoryHandoff).mockRejectedValue(
    new ApiError(409, 'changed', { code: 'memory_conflict' }),
  );
  const user = userEvent.setup();
  const client = renderHandoffs();
  await open(user);
  await user.click(await button('Close handoff'));
  list(handoff({ status: 'claimed', owner: 'claude', version: 'v2' }));
  await client.refetchQueries();
  await screen.findByText('claude is on it', { selector: '.ss-list *' });
  await confirm(user, 'Close handoff');
  expect(api.completeMemoryHandoff).toHaveBeenCalledWith('search', 'v1', undefined);
});

it('closes the handoff picked in the global dashboard, not one of the same name elsewhere', async () => {
  list(
    handoff({ content: '## Goal\n\nTidy skills\n' }),
    handoff({ project: '/work/web', content: '## Goal\n\nFix the web\n' }),
    handoff({ project: '/old/web', content: '## Goal\n\nFix the old web\n' }),
  );
  vi.mocked(api.completeMemoryHandoff).mockResolvedValue(handoff({ status: 'completed' }));
  const user = userEvent.setup();
  renderHandoffs('');
  await user.click(await button(/^Fix the web/));
  await user.click(await button('Close handoff'));
  await confirm(user, 'Close handoff');
  expect(api.completeMemoryHandoff).toHaveBeenCalledWith('search', 'v1', '/work/web');
});

const closed = (more: Partial<MemoryHandoff> = {}) => handoff({ status: 'completed', ...more });

it('does not show another handoff in place of the one that was open and went away', async () => {
  const user = userEvent.setup();
  const client = renderHandoffs();
  const read = () => act(() => client.invalidateQueries({ queryKey: queryKeys.memory.handoffs }));
  await open(user);
  await screen.findByRole('dialog');
  list();
  await read();
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  list(handoff({ version: 'v9', content: '## Goal\n\nAnother task\n' }));
  await read();
  await button(/^Another task/);
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
});

it('deletes a closed handoff only after a confirmation, and says where to get it back', async () => {
  list(
    closed({ project: '/work/web', path: '/state/web/search.md' }),
    closed({ content: '## Goal\n\nTidy skills\n' }),
  );
  vi.mocked(api.deleteMemoryHandoff).mockResolvedValue({ id: 'search', path: '' });
  const user = userEvent.setup();
  renderHandoffs('');
  await user.click(await button(/^Closed/));
  await open(user);
  await user.click(await button('Delete handoff'));
  await user.click(await button('Back'));
  await user.click(await button('Delete handoff'));
  expect(api.deleteMemoryHandoff).not.toHaveBeenCalled();
  await confirm(user, 'Delete handoff');
  expect(api.deleteMemoryHandoff).toHaveBeenCalledExactlyOnceWith('search', 'v1', '/work/web');
  expect(await screen.findByRole('link', { name: /Restore/ })).toHaveAttribute(
    'href',
    `/backup?tab=files&path=${encodeURIComponent('/state/web/search.md')}`,
  );
});

it('does not offer to delete a handoff that is still open', async () => {
  const user = userEvent.setup();
  renderHandoffs();
  await open(user);
  await button('Close handoff');
  expect(screen.queryByRole('button', { name: 'Delete handoff' })).not.toBeInTheDocument();
});

it('deletes every closed handoff that was listed, and says which part failed', async () => {
  list(handoff({ id: 'open' }), closed({ id: 'a' }), closed({ id: 'b' }), closed({ id: 'c' }));
  vi.mocked(api.deleteMemoryHandoff).mockImplementation((id) =>
    id === 'a'
      ? Promise.reject(new ApiError(409, 'changed', { code: 'memory_conflict' }))
      : Promise.resolve({ id, path: '' }),
  );
  const user = userEvent.setup();
  renderHandoffs();
  await user.click(await button(/^Closed/));
  await user.click(await button('Delete all'));
  expect(api.deleteMemoryHandoff).not.toHaveBeenCalled();
  await user.click(await button('Delete 3'));
  await screen.findByText(/1 handoff was not deleted/);
  expect(
    vi
      .mocked(api.deleteMemoryHandoff)
      .mock.calls.map(([id]) => id)
      .sort(),
  ).toEqual(['a', 'b', 'c']);
});

it('sends an agent to the folder of a project, and to the global ones for the rest', async () => {
  list(
    handoff({ id: 'tidy' }),
    handoff({ project: '/home/me/web', project_label: '~/web' }),
    handoff({ id: 'far', project: '/work/web' }),
  );
  const user = userEvent.setup();
  renderHandoffs('');
  await user.click(await button('Copy for an agent: tidy'));
  expect(await navigator.clipboard.readText()).toContain('resume tidy -g --json');
  await user.click(await button('Copy for an agent: search'));
  const copied = await navigator.clipboard.readText();
  expect(copied).toContain('the project in ~/web');
  expect(copied).toContain('resume search -p --json');
  // A folder without a label is one the agent finds itself.
  await user.click(await button('Copy for an agent: far'));
  const far = await navigator.clipboard.readText();
  expect(far).toContain('handoff -g --json');
  expect(far).not.toContain('/work/web');
});

const fillNew = async (user: ReturnType<typeof userEvent.setup>) => {
  const add = await button('New handoff');
  await waitFor(() => expect(add).toBeEnabled());
  await user.click(add);
  await user.click(await button('Write it myself'));
  await user.type(screen.getByLabelText('Name'), 'tests');
  await user.type(screen.getByLabelText('What to finish'), 'Search');
  await user.type(screen.getByLabelText('What to do next'), 'Add tests');
};
const written = '## Goal\n\nSearch\n\n## Next step\n\nAdd tests\n';

it('saves a new handoff only from its preview, with the content shown there', async () => {
  // The server's answer, not the form, is what gets saved.
  const saved = handoff({ id: 'tests', content: `${written}\nas previewed` });
  vi.mocked(api.previewMemoryHandoff).mockResolvedValue(saved);
  vi.mocked(api.createMemoryHandoff).mockResolvedValue(saved);
  const user = userEvent.setup();
  renderHandoffs();
  await fillNew(user);
  await user.click(await button('Preview'));
  await screen.findByText('Check that the content has no passwords or tokens');
  expect(api.previewMemoryHandoff).toHaveBeenCalledWith('tests', written);
  expect(api.createMemoryHandoff).not.toHaveBeenCalled();
  await confirm(user, 'Save handoff');
  expect(api.createMemoryHandoff).toHaveBeenCalledWith('tests', saved.content);
});

it('does not save on a double click on Preview', async () => {
  vi.mocked(api.previewMemoryHandoff).mockResolvedValue(handoff({ id: 'tests' }));
  const user = userEvent.setup();
  renderHandoffs();
  await fillNew(user);
  await user.dblClick(await button('Preview'));
  await user.click(await button('Save handoff'));
  expect(api.createMemoryHandoff).not.toHaveBeenCalled();
});

it('keeps the draft when the name is taken and when the dialog is closed', async () => {
  vi.mocked(api.previewMemoryHandoff).mockRejectedValue(
    new ApiError(409, 'exists', { code: 'memory_destination_exists' }),
  );
  const user = userEvent.setup();
  renderHandoffs();
  await fillNew(user);
  await user.click(await button('Preview'));
  expect(await screen.findByRole('alert')).toHaveTextContent('This name is already used');
  await user.click(await button('Close'));
  await user.click(await button('New handoff'));
  expect(screen.getByLabelText('Name')).toHaveValue('tests');
  expect(screen.getByLabelText('What to finish')).toHaveValue('Search');
  expect(screen.getByLabelText('What to do next')).toHaveValue('Add tests');
});
