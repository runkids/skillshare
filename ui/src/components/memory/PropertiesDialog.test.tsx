import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, it, vi } from 'vitest';
import { ApiError, api } from '../../api/client';
import type { MemoryNote, MemoryPropertyState } from '../../api/memory';
import { I18nProvider } from '../../i18n';
import PropertiesDialog from './PropertiesDialog';

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return { ...actual, api: { ...actual.api, planMemoryProperties: vi.fn() } };
});
const plan = vi.mocked(api.planMemoryProperties);
const note = { path: 'a.md', title: 'A', version: 'v1' } as MemoryNote;
const newer = { path: 'new.md', title: 'New', version: 'v1' } as MemoryNote;

const open = (state: MemoryPropertyState, onApply = vi.fn()) => {
  plan.mockImplementation((_path, _content, edits) =>
    Promise.resolve({ content: Object.keys(edits).length ? 'planned' : 'text', ...state }),
  );
  const onClose = vi.fn();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <I18nProvider>
        <PropertiesDialog
          note={note}
          content="text"
          notes={[note, newer]}
          onApply={onApply}
          onClose={onClose}
        />
      </I18nProvider>
    </QueryClientProvider>,
  );
  return { onApply, onClose };
};
const lastEdits = () => plan.mock.lastCall?.[2];

beforeEach(() => {
  plan.mockReset();
  HTMLElement.prototype.scrollIntoView = vi.fn();
});

it('saves another field of a note whose review date has passed, and leaves the date alone', async () => {
  const { onApply } = open({ metadata: { stale_after: '2020-01-31', review_days: 30 } });
  await userEvent.type(await screen.findByLabelText('Tags'), 'ci{Enter}');
  await userEvent.click(screen.getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(onApply).toHaveBeenCalledWith('planned'));
  expect(lastEdits()).toEqual({ tags: ['ci'] });
});

it('takes a review date after today only, and sends the day that was picked', async () => {
  vi.useFakeTimers({ now: new Date(2026, 5, 15, 12), toFake: ['Date'] });
  const { onApply } = open({ metadata: { stale_after: '2026-06-20' } });
  await userEvent.click(await screen.findByRole('button', { name: /Next review/ }));
  expect(screen.getByRole('button', { name: /June 15, 2026/ })).toBeDisabled();
  expect(screen.getByRole('button', { name: 'Previous month' })).toHaveAttribute('aria-disabled');
  await userEvent.click(screen.getByRole('button', { name: /June 16, 2026/ }));
  await userEvent.click(screen.getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(onApply).toHaveBeenCalledWith('planned'));
  expect(lastEdits()).toEqual({ stale_after: '2026-06-16' });
  vi.useRealTimers();
});

it('keeps the status picked while taking a replacement out', async () => {
  const { onApply } = open({ metadata: { status: 'deprecated' }, superseded_by: 'new.md' });
  await userEvent.click(await screen.findByRole('combobox', { name: /Replaced by/ }));
  await userEvent.click(screen.getByRole('option', { name: /Nothing/ }));
  await userEvent.click(screen.getByRole('combobox', { name: /Status/ }));
  await userEvent.click(screen.getByRole('option', { name: /draft/i }));
  await userEvent.click(screen.getByRole('button', { name: 'Save' }));
  await waitFor(() => expect(onApply).toHaveBeenCalled());
  expect(lastEdits()).toEqual({ superseded_by: '', status: 'draft' });
});

it('stops when the note changed elsewhere, and keeps what was typed', async () => {
  const { onClose } = open(
    {},
    vi.fn().mockRejectedValue(new ApiError(409, 'changed', { code: 'memory_conflict' })),
  );
  await userEvent.type(await screen.findByLabelText('Type'), 'guide');
  await userEvent.click(screen.getByRole('button', { name: 'Save' }));
  await screen.findByRole('alert');
  expect(screen.getByLabelText('Type')).toHaveValue('guide');
  expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
  expect(onClose).not.toHaveBeenCalled();
});
