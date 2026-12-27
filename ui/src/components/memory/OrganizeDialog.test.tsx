import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, it, vi } from 'vitest';
import { I18nProvider } from '../../i18n';
import { api } from '../../api/client';
import type { Overview } from '../../api/types/resources';
import { AppProvider } from '../../context/AppContext';
import { queryKeys } from '../../lib/queryKeys';
import { ToastProvider } from '../Toast';
import OrganizeDialog from './OrganizeDialog';

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return { ...actual, api: { ...actual.api, getOverview: vi.fn() } };
});
const overview: Overview = {
  source: '/skills',
  skillCount: 0,
  variantCount: 0,
  agentCount: 0,
  topLevelCount: 0,
  targetCount: 0,
  mode: 'merge',
  version: 'dev',
  trackedRepos: [],
  isProjectMode: false,
  configDir: '/config',
};
const renderDialog = () => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <AppProvider>
        <I18nProvider>
          <ToastProvider>
            <OrganizeDialog root="/notes" onClose={() => {}} />
          </ToastProvider>
        </I18nProvider>
      </AppProvider>
    </QueryClientProvider>,
  );
  return client;
};

const copyButton = () => screen.getByRole('button', { name: 'Copy for agent' });

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(api.getOverview).mockReset().mockResolvedValue(overview);
});

it.each(['Review this session', 'Dream'])(
  'copies the full %s prompt with project scope and protected writes',
  async (mode) => {
    vi.mocked(api.getOverview).mockResolvedValue({
      ...overview,
      isProjectMode: true,
      projectRoot: '/project',
    });
    const user = userEvent.setup();
    const write = vi.spyOn(navigator.clipboard, 'writeText');
    renderDialog();
    await waitFor(() => expect(copyButton()).toBeEnabled());
    await user.click(screen.getByRole('radio', { name: new RegExp(`^${mode}`) }));
    await user.click(copyButton());
    const prompt = write.mock.calls[0][0];
    expect(prompt).toContain('/notes');
    expect(prompt).toContain('Scope: Project');
    expect(prompt).toContain('/project');
    expect(prompt).toContain('version-checked Skillshare CLI');
    expect(prompt).toContain('unavailable CLI or a conflict');
    expect(prompt).toContain('partial failures');
    expect(prompt).toContain('approval');
    expect(prompt).not.toContain('{root}');
    expect(screen.getByRole('button', { name: 'View full prompt' })).toHaveAttribute(
      'aria-expanded',
      'false',
    );
  },
);

it('keeps copying unavailable until the scope loads and then uses the confirmed project scope', async () => {
  let resolveOverview: ((value: Overview) => void) | undefined;
  vi.mocked(api.getOverview).mockReturnValue(
    new Promise((resolve) => {
      resolveOverview = resolve;
    }),
  );
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  renderDialog();
  expect(copyButton()).toBeDisabled();
  resolveOverview?.({ ...overview, isProjectMode: true, projectRoot: '/project' });
  await waitFor(() => expect(copyButton()).toBeEnabled());
  await user.click(copyButton());
  expect(write.mock.calls[0][0]).toContain('Scope: Project');
  expect(write.mock.calls[0][0]).not.toContain('Scope: Global');
});

it.each(['failed overview', 'missing project root'])(
  'does not copy a guessed scope with %s',
  async (state) => {
    if (state === 'failed overview')
      vi.mocked(api.getOverview).mockRejectedValue(new Error('Overview failed'));
    else vi.mocked(api.getOverview).mockResolvedValue({ ...overview, isProjectMode: true });
    const user = userEvent.setup();
    const write = vi.spyOn(navigator.clipboard, 'writeText');
    const client = renderDialog();
    await waitFor(() => expect(client.getQueryState(queryKeys.overview)?.fetchStatus).toBe('idle'));
    expect(copyButton()).toBeDisabled();
    await user.click(copyButton());
    expect(write).not.toHaveBeenCalled();
  },
);
