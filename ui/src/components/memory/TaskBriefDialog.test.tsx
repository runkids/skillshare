import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, it, vi } from 'vitest';
import { api } from '../../api/client';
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

const brief = (query: string, exclude: string[] = []): MemoryBrief => ({
  text: `brief for "${query}" without "${exclude.join()}"`,
  truncated: false,
  omitted: 0,
  sections: [
    {
      key: 'match:a.md:8',
      kind: 'match',
      path: 'a.md',
      start: 8,
      end: 10,
      heading: 'Paging',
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
