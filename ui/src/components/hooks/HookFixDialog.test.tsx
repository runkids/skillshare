import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { I18nProvider } from '../../i18n';
import { hooksApi } from '../../api/hooks';
import { ToastProvider } from '../Toast';
import HookFixDialog from './HookFixDialog';

vi.mock('../../api/hooks', async (load) => ({
  ...(await load<typeof import('../../api/hooks')>()),
  hooksApi: { save: vi.fn() },
}));

const wrap = (ui: React.ReactNode) =>
  render(
    <MemoryRouter>
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <ToastProvider>{ui}</ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );

const entry = {
  bindings: {
    antigravity: { events: { SessionStart: [{ hooks: [{ command: 'echo memory' }] }] } },
  },
};
const problem = {
  name: 'shared-memory',
  message: 'hook shared-memory: antigravity: event SessionStart takes handlers directly',
  fix: { binding: 'antigravity', events: { SessionStart: [{ command: 'echo memory' }] } },
};

describe('HookFixDialog', () => {
  it('saves the fixed hook only after the user confirms', async () => {
    vi.mocked(hooksApi.save).mockResolvedValue({ applied: [], backupIds: [] });
    const onFixed = vi.fn();
    wrap(
      <HookFixDialog
        name="shared-memory"
        problem={problem}
        entry={entry}
        accounts={{}}
        onClose={() => {}}
        onFixed={onFixed}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Apply fix' }));
    expect(hooksApi.save).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole('button', { name: 'Apply fix' }));
    await waitFor(() => expect(onFixed).toHaveBeenCalled());
    expect(hooksApi.save).toHaveBeenCalledWith({
      name: 'shared-memory',
      entry: {
        bindings: { antigravity: { events: { SessionStart: [{ command: 'echo memory' }] } } },
      },
    });
  });
});
