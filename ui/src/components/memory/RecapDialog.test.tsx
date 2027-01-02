import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, it, vi } from 'vitest';
import { api } from '../../api/client';
import type { MemoryRecap } from '../../api/memory';
import { I18nProvider } from '../../i18n';
import RecapDialog from './RecapDialog';

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return { ...actual, api: { ...actual.api, recapMemory: vi.fn() } };
});

it('keeps the list while another period is on its way', async () => {
  vi.mocked(api.recapMemory).mockImplementation((days) =>
    days === 7
      ? Promise.resolve({
          mode: 'file_times',
          counts: { modified: 1 },
          changes: [{ path: 'build.md', kind: 'modified' }],
          suggestions: [],
          limitations: [],
        } as unknown as MemoryRecap)
      : new Promise(() => {}),
  );
  render(
    <QueryClientProvider client={new QueryClient()}>
      <I18nProvider>
        <RecapDialog notes={[]} onOpen={vi.fn()} onChecks={vi.fn()} onClose={vi.fn()} />
      </I18nProvider>
    </QueryClientProvider>,
  );
  expect(await screen.findByText('build.md')).toBeInTheDocument();
  await userEvent.click(screen.getByRole('button', { name: '30 days' }));
  expect(api.recapMemory).toHaveBeenCalledWith(30, expect.anything());
  expect(screen.getByText('build.md')).toBeInTheDocument();
});
