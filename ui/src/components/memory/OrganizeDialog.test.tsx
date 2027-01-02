import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, it, vi } from 'vitest';
import { I18nProvider } from '../../i18n';
import { api } from '../../api/client';
import type { MemoryIndex } from '../../api/memory';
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
const renderDialog = (index?: Partial<MemoryIndex>, rootLabel = '.skillshare/extras/memory') => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <AppProvider>
        <I18nProvider>
          <ToastProvider>
            <OrganizeDialog
              rootLabel={rootLabel}
              index={{ path: 'INDEX.md', version: 'v', unindexed: [], broken_links: [], ...index }}
              onClose={() => {}}
            />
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
      projectRoot: '/home/me/web',
      projectLabel: '~/web',
    });
    const user = userEvent.setup();
    const write = vi.spyOn(navigator.clipboard, 'writeText');
    renderDialog();
    await waitFor(() => expect(copyButton()).toBeEnabled());
    await user.click(screen.getByRole('radio', { name: new RegExp(`^${mode}`) }));
    await user.click(copyButton());
    const prompt = write.mock.calls[0][0];
    expect(prompt).toContain('Memory source: .skillshare/extras/memory\n');
    expect(prompt).toContain('Scope: Project');
    expect(prompt).toContain('Project directory: ~/web\n');
    expect(prompt).not.toContain('/home/me');
    expect(prompt).toContain('version-checked Skillshare CLI');
    expect(prompt).toContain('unavailable CLI or a conflict');
    expect(prompt).toContain('partial failures');
    expect(prompt).toContain('approval');
    expect(prompt).not.toMatch(/\{\w+\}/);
    expect(prompt).toContain('start with INDEX.md');
    expect(prompt).toContain('superseded_by: ./new.md');
    // Old marks and credentials are found by the check, and the value is never repeated.
    expect(prompt).toContain('legacy_replacement marks');
    expect(prompt).toContain('Never repeat the value or quote its line');
    expect(prompt).toContain('suspicious_note marks');
    // Without the flag, a check reads whichever memory the current folder leads to.
    expect(prompt).toContain('extras memory doctor --json -p');
    expect(prompt).toContain('extras memory doctor --suggest --json -p');
    expect(prompt).toContain('--version <hash> -p');
    expect(prompt).not.toMatch(/> (?:Archived|Superseded|Verified|Watch)/);
    expect(screen.getByRole('region').textContent).toBe(prompt);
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

it.each([
  [{ path: '' }, 'this folder has no index'],
  [{ path: 'INDEX.md', conflict: ['INDEX.md', 'index.md'] }, 'two indexes, INDEX.md + index.md'],
])('tells the agent how to read a folder with %o', async (index, told) => {
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  renderDialog(index);
  await waitFor(() => expect(copyButton()).toBeEnabled());
  await user.click(copyButton());
  expect(write.mock.calls[0][0]).toContain(told);
  expect(write.mock.calls[0][0]).not.toContain('start with');
  expect(write.mock.calls[0][0]).toContain('extras memory doctor --json -g');
  expect(write.mock.calls[0][0]).toContain('extras memory doctor --suggest --json -g');
  expect(write.mock.calls[0][0]).toContain('--version <hash> -g');
});

it('copies no folder name that the server holds back, and says how to tell the project', async () => {
  vi.mocked(api.getOverview).mockResolvedValue({
    ...overview,
    isProjectMode: true,
    projectRoot: '/work/held-back',
    projectLabel: '',
  });
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  renderDialog({}, '');
  await waitFor(() => expect(copyButton()).toBeEnabled());
  await user.click(copyButton());
  const prompt = write.mock.calls[0][0];
  expect(prompt).not.toContain('held-back');
  expect(prompt).toContain('extras memory list --json -p');
  expect(prompt).toContain('Memory source: <root>\n');
  expect(prompt).toMatch(/Project directory: not given.*Ask me/);
});
