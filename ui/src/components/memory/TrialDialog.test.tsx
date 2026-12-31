import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, it, vi } from 'vitest';
import { api } from '../../api/client';
import type { Overview } from '../../api/types/resources';
import { AppProvider } from '../../context/AppContext';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import TrialDialog from './TrialDialog';

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return { ...actual, api: { ...actual.api, getOverview: vi.fn() } };
});

beforeEach(() => {
  sessionStorage.clear();
  vi.mocked(api.getOverview).mockResolvedValue({
    isProjectMode: false,
    version: '1.0.0',
  } as Overview);
});

/** Past the pause in which a second press of a double click is ignored. */
const next = async (user: ReturnType<typeof userEvent.setup>, name: string) => {
  await new Promise((resolve) => setTimeout(resolve, 510));
  await user.click(screen.getByRole('button', { name }));
};

it('does not disclose the trial value in the fresh-session read prompt', async () => {
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  render(
    <QueryClientProvider client={new QueryClient()}>
      <AppProvider>
        <I18nProvider>
          <ToastProvider>
            <TrialDialog
              root="/home/me/notes"
              rootLabel="~/notes"
              file="INDEX.md"
              conflict={false}
              connected={['claude']}
              hasStale={false}
              onConnect={() => {}}
              onClose={() => {}}
            />
          </ToastProvider>
        </I18nProvider>
      </AppProvider>
    </QueryClientProvider>,
  );
  const copy = () => user.click(screen.getByRole('button', { name: 'Copy' }));
  await waitFor(() => expect(screen.getByRole('button', { name: 'Copy' })).toBeEnabled());
  await copy();
  await next(user, 'Pasted, next');
  const shown = screen.getByRole('region').textContent;
  await copy();
  await next(user, 'Same, it can read them');
  await copy();
  const [save, read, cleanup] = write.mock.calls.map(([prompt]) => prompt);
  const marker = save.match(/ss-\d+-\d+/)?.[0];
  expect(marker).toBeDefined();
  expect(cleanup).toContain(marker);
  expect(read).not.toContain(marker);
  expect(shown).not.toContain(marker);
  expect(read).toContain('~/notes');
  expect(read).toContain('INDEX.md');
  expect(save).toContain('~/notes/INDEX.md');
  expect(cleanup).toContain('~/notes/INDEX.md');
  expect([save, read, cleanup].join()).not.toMatch(/\/home\/me|full (?:file )?path/);
});
