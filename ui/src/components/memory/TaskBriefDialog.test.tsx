import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, it, vi } from 'vitest';
import { ApiError, api } from '../../api/client';
import type { MemoryBrief } from '../../api/memory';
import type { Overview } from '../../api/types/resources';
import { AppProvider } from '../../context/AppContext';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import TaskBriefDialog from './TaskBriefDialog';

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return { ...actual, api: { ...actual.api, getOverview: vi.fn(), briefMemory: vi.fn() } };
});

const brief = (query: string, exclude: string[] = [], budget = 2000): MemoryBrief => ({
  text: `brief for "${query}" without "${exclude.join()}"`,
  truncated: false,
  omitted: 0,
  budget,
  used: 0,
  archived: 0,
  superseded: 0,
  sections: [
    {
      key: 'match:a.md:8',
      kind: 'match',
      path: 'a.md',
      start: 8,
      end: 10,
      heading: 'Paging',
      topic: 'ops / Deploy / Paging',
      matched: ['release'],
      chars: 76,
      included: !exclude.includes('match:a.md:8'),
      excluded: exclude.includes('match:a.md:8'),
    },
  ],
});

const renderBrief = () => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <AppProvider>
        <I18nProvider>
          <ToastProvider>
            <TaskBriefDialog onClose={() => {}} />
          </ToastProvider>
        </I18nProvider>
      </AppProvider>
    </QueryClientProvider>,
  );
};

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(api.getOverview).mockResolvedValue({ isProjectMode: false } as Overview);
  vi.mocked(api.briefMemory).mockImplementation(async (query, _budget, _handoffs, exclude) =>
    brief(query, exclude),
  );
});

const copyButton = () => screen.getByRole('button', { name: 'Copy for a new conversation' });

const task = () => screen.getByLabelText('What you are doing next');

it('copies a brief only once it answers the task typed', async () => {
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  renderBrief();
  expect(screen.queryByRole('button', { name: 'Copy for a new conversation' })).toBeNull();
  await user.type(task(), 'release');
  await waitFor(() => expect(copyButton()).toBeEnabled());
  await user.type(task(), ' notes');
  expect(copyButton()).toBeDisabled();
  await waitFor(() => expect(copyButton()).toBeEnabled());
  await user.click(copyButton());
  expect(write.mock.lastCall?.[0]).toMatch(
    /^What I am doing next: release notes\n[\s\S]*\nbrief for "release notes" without ""$/,
  );
});

it('cannot copy the old text after a note is unchecked, and keeps the note to check again', async () => {
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  renderBrief();
  await user.type(task(), 'release');
  await waitFor(() => expect(copyButton()).toBeEnabled());
  let answer: (() => void) | undefined;
  vi.mocked(api.briefMemory).mockImplementation(
    (query, _budget, _handoffs, exclude) =>
      new Promise((resolve) => {
        answer = () => resolve(brief(query, exclude));
      }),
  );
  await user.click(screen.getByRole('checkbox', { name: /Paging/ }));
  expect(copyButton()).toBeDisabled();
  expect(vi.mocked(api.briefMemory).mock.lastCall?.[3]).toEqual(['match:a.md:8']);
  answer?.();
  await waitFor(() => expect(copyButton()).toBeEnabled());
  await user.click(copyButton());
  expect(write.mock.lastCall?.[0]).toContain('brief for "release" without "match:a.md:8"');
  expect(screen.getByRole('checkbox', { name: /Paging/ })).not.toBeChecked();
});

it('asks again for another size, and cannot copy the smaller text meanwhile', async () => {
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  renderBrief();
  await user.type(task(), 'release');
  await waitFor(() => expect(copyButton()).toBeEnabled());
  expect(vi.mocked(api.briefMemory).mock.lastCall?.[1]).toBe(2000);
  let answer: (() => void) | undefined;
  vi.mocked(api.briefMemory).mockImplementation(
    (query, budget) =>
      new Promise((resolve) => {
        answer = () => resolve({ ...brief(query, [], budget), text: `brief of ${budget}` });
      }),
  );
  await user.click(screen.getByRole('button', { name: '6,000' }));
  expect(copyButton()).toBeDisabled();
  await user.click(copyButton());
  expect(write).not.toHaveBeenCalled();
  answer?.();
  await waitFor(() => expect(copyButton()).toBeEnabled());
  await user.click(copyButton());
  expect(write.mock.lastCall?.[0]).toMatch(/\nbrief of 6000$/);
});

it('takes a task of several lines whole, and copies it as it was typed', async () => {
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  renderBrief();
  await user.type(task(), 'check the search{Enter}then the download links');
  await user.click(task());
  await user.paste('\nand the changelog');
  expect(task()).toHaveValue('check the search\nthen the download links\nand the changelog');
  await waitFor(() => expect(copyButton()).toBeEnabled());
  expect(vi.mocked(api.briefMemory).mock.lastCall?.[0]).toBe(
    'check the search\nthen the download links\nand the changelog',
  );
  await user.click(copyButton());
  expect(write.mock.lastCall?.[0]).toMatch(
    /^What I am doing next: check the search\nthen the download links\nand the changelog\n/,
  );
});

it('searches nothing for blanks alone, and copies a pasted task with its indentation', async () => {
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  renderBrief();
  await user.type(task(), '  {Enter}');
  await new Promise((resolve) => setTimeout(resolve, 600));
  expect(api.briefMemory).not.toHaveBeenCalled();
  expect(screen.queryByRole('button', { name: 'Copy for a new conversation' })).toBeNull();
  await user.clear(task());
  await user.click(task());
  await user.paste('    - check the search\n    - then the links');
  await waitFor(() => expect(copyButton()).toBeEnabled());
  expect(vi.mocked(api.briefMemory).mock.lastCall?.[0]).toBe(
    '- check the search\n    - then the links',
  );
  await user.click(copyButton());
  expect(write.mock.lastCall?.[0]).toMatch(
    /^What I am doing next:     - check the search\n    - then the links\n\nBelow/,
  );
});

it('drops the text it had once a credential is typed into the task', async () => {
  const user = userEvent.setup();
  renderBrief();
  await user.type(task(), 'release');
  await waitFor(() => expect(copyButton()).toBeEnabled());
  vi.mocked(api.briefMemory).mockRejectedValue(
    new ApiError(400, 'server text', { code: 'memory_secret' }),
  );
  await user.type(task(), ' more');
  expect(copyButton()).toBeDisabled();
  await screen.findByText(/^This text looks like it holds a password/);
  expect(screen.queryByText(/brief for/)).toBeNull();
  expect(screen.queryByText('server text')).toBeNull();
  const copy = screen.queryByRole('button', { name: 'Copy for a new conversation' });
  if (copy) expect(copy).toBeDisabled();
});

it('says in the open that a note with a credential is left out', async () => {
  const user = userEvent.setup();
  vi.mocked(api.briefMemory).mockImplementation(async (query) => ({
    ...brief(query),
    skipped: { sensitive: 1 },
  }));
  renderBrief();
  await user.type(task(), 'release');
  expect(await screen.findByText(/^1 note looks like it holds a credential/)).toBeVisible();
});
