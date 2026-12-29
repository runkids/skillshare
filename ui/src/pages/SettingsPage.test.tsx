import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, expect, it, vi } from 'vitest';
import { api } from '../api/client';
import { ToastProvider } from '../components/Toast';
import { I18nProvider } from '../i18n';
import { queryKeys } from '../lib/queryKeys';
import SettingsPage from './SettingsPage';

vi.mock('../context/AppContext', () => ({
  useAppContext: () => ({ isProjectMode: false, projectRoot: '' }),
}));
vi.mock('../hooks/useSharedQueries', async (original) => ({
  ...(await original<typeof import('../hooks/useSharedQueries')>()),
  useOverviewQuery: () => ({ data: {} }),
}));
vi.mock('../hooks/useUpdatePolicy', () => ({ useUpdatePolicy: () => ({ data: undefined }) }));

afterEach(() => vi.restoreAllMocks());

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  vi.spyOn(api, 'getConfig').mockResolvedValue({ config: {}, raw: '', revision: '' });
  vi.spyOn(api, 'getVersionCheck').mockReturnValue(new Promise(() => {}));
  vi.spyOn(api, 'getCompiledRules').mockResolvedValue({
    rules: [],
    patterns: [],
    profile: 'default',
    threshold: 'CRITICAL',
    builtin: { enabled: true, source: 'default', count: 182 },
  });
  render(
    <MemoryRouter>
      <QueryClientProvider client={client}>
        <I18nProvider>
          <ToastProvider>
            <SettingsPage />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  return client;
}

const name = 'Built-in audit rules';

it('takes the switch away when the rules file can no longer be read', async () => {
  const client = renderPage();
  await screen.findByRole('switch', { name });

  // The cache still holds the last state, which may not be the saved one any more.
  vi.mocked(api.getCompiledRules).mockRejectedValue(new Error('audit-rules.yaml: bad indent'));
  await client.refetchQueries({ queryKey: queryKeys.audit.compiled });
  await waitFor(() => expect(screen.queryByRole('switch', { name })).toBeNull());
});
