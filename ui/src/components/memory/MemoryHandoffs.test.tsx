import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState } from 'react';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, it, vi } from 'vitest';
import { ApiError, api } from '../../api/client';
import type { MemoryHandoff } from '../../api/memory';
import type { Overview } from '../../api/types/resources';
import { AppProvider } from '../../context/AppContext';
import { I18nProvider } from '../../i18n';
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
      claimMemoryHandoff: vi.fn(),
      completeMemoryHandoff: vi.fn(),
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
    handoffs,
    invalid: [],
    root: '/state',
    template: '## Goal\n',
  });

function Page() {
  const [draft, setDraft] = useState<HandoffDraft | null>(null);
  return <MemoryHandoffs id="handoffs" draft={draft} setDraft={setDraft} />;
}

const renderHandoffs = () => {
  vi.mocked(api.getOverview).mockResolvedValue({
    isProjectMode: true,
    projectRoot: '/project',
  } as Overview);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <AppProvider>
        <I18nProvider>
          <ToastProvider>
            <Page />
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
});

it('claims the version shown, only after a name is given and confirmed', async () => {
  vi.mocked(api.claimMemoryHandoff).mockResolvedValue(handoff());
  const user = userEvent.setup();
  renderHandoffs();
  await user.click(await button(/search/));
  await user.click(await button('Claim'));
  expect(api.claimMemoryHandoff).not.toHaveBeenCalled();
  expect(await button('Confirm claim')).toBeDisabled();
  await user.type(screen.getByLabelText('Claimed by'), ' codex ');
  await confirm(user, 'Confirm claim');
  expect(api.claimMemoryHandoff).toHaveBeenCalledWith('search', 'v1', 'codex');
});

it('shows who took a handoff when another agent claimed it first', async () => {
  vi.mocked(api.claimMemoryHandoff).mockImplementation(async () => {
    list(handoff({ status: 'claimed', owner: 'claude', version: 'v2' }));
    throw new ApiError(409, 'changed', { code: 'memory_conflict' });
  });
  const user = userEvent.setup();
  renderHandoffs();
  await user.click(await button(/search/));
  await user.click(await button('Claim'));
  await user.type(screen.getByLabelText('Claimed by'), 'codex');
  await confirm(user, 'Confirm claim');
  const dialog = screen.getByRole('dialog');
  expect(await within(dialog).findByText(/claude/)).toBeInTheDocument();
  expect(within(dialog).queryByRole('button', { name: 'Claim' })).not.toBeInTheDocument();
});

it('completes only after a confirmation', async () => {
  vi.mocked(api.completeMemoryHandoff).mockResolvedValue(handoff({ status: 'completed' }));
  const user = userEvent.setup();
  renderHandoffs();
  await user.click(await button(/search/));
  await user.click(await button('Mark complete'));
  await user.click(await button('Back'));
  await user.click(await button('Mark complete'));
  expect(api.completeMemoryHandoff).not.toHaveBeenCalled();
  await confirm(user, 'Confirm complete');
  expect(api.completeMemoryHandoff).toHaveBeenCalledWith('search', 'v1');
});

it.each([
  ['Mark complete', 'Confirm complete', api.completeMemoryHandoff, []],
  ['Claim', 'Confirm claim', api.claimMemoryHandoff, ['codex']],
])(
  'sends the version that was read before %s, not one that arrived meanwhile',
  async (ask, answer, write, rest) => {
    vi.mocked<(...args: string[]) => Promise<MemoryHandoff>>(write).mockRejectedValue(
      new ApiError(409, 'changed', { code: 'memory_conflict' }),
    );
    const user = userEvent.setup();
    const client = renderHandoffs();
    await user.click(await button(/search/));
    await user.click(await button(ask));
    if (rest.length) await user.type(screen.getByLabelText('Claimed by'), 'codex');
    list(handoff({ status: 'claimed', owner: 'claude', version: 'v2' }));
    await client.refetchQueries();
    await screen.findByText(/claimed · claude/, { selector: '.ss-list *' });
    await confirm(user, answer);
    expect(write).toHaveBeenCalledWith('search', 'v1', ...rest);
  },
);

const fillNew = async (user: ReturnType<typeof userEvent.setup>) => {
  const add = await button('New handoff');
  await waitFor(() => expect(add).toBeEnabled());
  await user.click(add);
  await user.type(screen.getByLabelText('Name'), 'tests');
  await user.type(screen.getByLabelText('Content'), 'Add tests');
};

it('saves a new handoff only from its preview, with the content shown there', async () => {
  const saved = handoff({ id: 'tests', content: '## Goal\nAdd tests' });
  vi.mocked(api.previewMemoryHandoff).mockResolvedValue(saved);
  vi.mocked(api.createMemoryHandoff).mockResolvedValue(saved);
  const user = userEvent.setup();
  renderHandoffs();
  await fillNew(user);
  await user.click(await button('Preview'));
  await screen.findByText('Check that the content has no passwords or tokens');
  expect(api.previewMemoryHandoff).toHaveBeenCalledWith('tests', '## Goal\nAdd tests');
  expect(api.createMemoryHandoff).not.toHaveBeenCalled();
  await confirm(user, 'Save handoff');
  expect(api.createMemoryHandoff).toHaveBeenCalledWith('tests', '## Goal\nAdd tests');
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
  await user.click(await button('Cancel'));
  await user.click(await button('New handoff'));
  expect(screen.getByLabelText('Name')).toHaveValue('tests');
  expect(screen.getByLabelText('Content')).toHaveValue('## Goal\nAdd tests');
});
