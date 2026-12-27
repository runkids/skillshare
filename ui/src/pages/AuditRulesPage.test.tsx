import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, expect, it, vi } from 'vitest';
import { api, type BuiltinRulesState, type CompiledRulesResponse } from '../api/client';
import { ToastProvider } from '../components/Toast';
import { I18nProvider } from '../i18n';
import AuditRulesPage from './AuditRulesPage';

vi.mock('../hooks/useSharedQueries', async (original) => ({
  ...(await original<typeof import('../hooks/useSharedQueries')>()),
  useOverviewQuery: () => ({ data: {} }),
}));

afterEach(() => vi.restoreAllMocks());

function renderPage(builtin: BuiltinRulesState) {
  const response: CompiledRulesResponse = {
    rules: [
      {
        id: 'prompt-injection-0',
        severity: 'CRITICAL',
        pattern: 'prompt-injection',
        message: 'Prompt injection',
        regex: 'ignore',
        confidence: 0.95,
        confidenceOverridden: false,
        enabled: builtin.enabled,
        builtinOff: !builtin.enabled,
        source: 'builtin',
      },
    ],
    patterns: [],
    profile: 'default',
    builtin,
  };
  vi.spyOn(api, 'getCompiledRules').mockResolvedValue(response);
  const set = vi
    .spyOn(api, 'setBuiltinRules')
    .mockImplementation(async (enabled) => ({ success: true, builtin: { ...builtin, enabled } }));
  render(
    <MemoryRouter>
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <ToastProvider>
            <AuditRulesPage />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  return set;
}

it('turns built-in rules off only after the warning is confirmed', async () => {
  const user = userEvent.setup();
  const set = renderPage({ enabled: true, source: 'default', count: 182 });

  await user.click(await screen.findByRole('switch', { name: 'Built-in rules' }));
  expect(await screen.findByText(/All 182 rules that ship with skillshare/)).toBeTruthy();
  await user.click(screen.getByRole('button', { name: 'Cancel' }));
  expect(set).not.toHaveBeenCalled();

  await user.click(screen.getByRole('switch', { name: 'Built-in rules' }));
  await user.click(await screen.findByRole('button', { name: 'Turn Off' }));
  expect(set).toHaveBeenCalledWith(false);
});

it('keeps saved overrides safe from the group buttons while built-in rules are off', async () => {
  const user = userEvent.setup();
  renderPage({ enabled: false, source: 'global', count: 182 });

  await user.click(await screen.findByRole('button', { name: /prompt.injection/i }));
  expect(
    await screen.findByRole<HTMLButtonElement>('button', { name: 'Enable All' }),
  ).toHaveProperty('disabled', true);
  expect(screen.getByRole('button', { name: 'Disable All' })).toHaveProperty('disabled', true);
});

it('turns built-in rules back on without asking', async () => {
  const user = userEvent.setup();
  const set = renderPage({ enabled: false, source: 'global', count: 182 });

  await user.click(await screen.findByRole('switch', { name: 'Built-in rules' }));
  expect(set).toHaveBeenCalledWith(true);
  expect(screen.queryByRole('button', { name: 'Turn Off' })).toBeNull();
});
