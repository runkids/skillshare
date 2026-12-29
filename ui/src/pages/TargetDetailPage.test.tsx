import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api, type Target, type TargetSkillListing } from '../api/client';
import { ToastProvider } from '../components/Toast';
import { I18nProvider } from '../i18n';
import TargetDetailPage from './TargetDetailPage';

const offline = vi.hoisted(() => () => Promise.reject(new Error('offline')));
vi.mock('../api/client', async (load) => ({
  ...(await load<typeof import('../api/client')>()),
  api: {
    listTargets: vi.fn(),
    previewSyncMatrix: vi.fn(() => Promise.resolve({ entries: [] })),
    availableTargets: vi.fn(offline),
    getTargetInstructions: vi.fn(offline),
    listTargetFiles: vi.fn(offline),
    listExtraExtensions: vi.fn(offline),
    updateTarget: vi.fn(),
    analyze: vi.fn(() => Promise.resolve({ targets: [] })),
  },
}));
vi.mock('../api/mcp', async (load) => ({
  ...(await load<typeof import('../api/mcp')>()),
  mcpApi: { list: vi.fn(offline) },
}));
vi.mock('../api/hooks', async (load) => ({
  ...(await load<typeof import('../api/hooks')>()),
  hooksApi: { list: vi.fn(offline) },
}));

const target = (name: string, over: Partial<Target> = {}) =>
  ({
    name,
    path: '/home/me/.agents/skills',
    mode: 'merge',
    targetNaming: 'flat',
    status: 'merged',
    linkedCount: 3,
    localCount: 0,
    include: [],
    exclude: [],
    expectedSkillCount: 3,
    missingSkillCount: 0,
    skillsEnabled: true,
    ...over,
  }) as Target;

function renderPage(codex: Partial<Target>, universal: Partial<Target> = {}, search = '') {
  vi.mocked(api.listTargets).mockResolvedValue({
    targets: [
      target('codex', { skillsSharedWith: ['universal'], ...codex }),
      target('universal', { skillsSharedWith: ['codex'], ...universal }),
    ],
    sourceSkillCount: 3,
  });
  const router = createMemoryRouter(
    [
      {
        path: '/targets/:name',
        element: (
          <QueryClientProvider
            client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
          >
            <I18nProvider>
              <ToastProvider>
                <TargetDetailPage />
              </ToastProvider>
            </I18nProvider>
          </QueryClientProvider>
        ),
      },
      { path: '/sync', element: <div>Sync page</div> },
    ],
    { initialEntries: ['/sync', `/targets/codex${search}`] },
  );
  render(<RouterProvider router={router} />);
  return router;
}

describe('Target page shared skills folder', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.previewSyncMatrix).mockResolvedValue({ entries: [] });
  });

  it("warns under the mode picker and sets the draft to the other target's mode", async () => {
    const user = userEvent.setup();
    renderPage({ mode: 'copy' });
    expect(
      await screen.findByText(
        /universal also syncs skills to .*\.agents\/skills, with merge\. With copy, each sync would undo the other\./,
      ),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Use merge like universal' }));
    expect(screen.queryByText(/each sync would undo the other/)).toBeNull();
  });

  it('warns under the naming control, and only once the modes agree', async () => {
    const user = userEvent.setup();
    renderPage({ targetNaming: 'standard' });
    expect(
      await screen.findByText(
        /universal also syncs skills to .*\.agents\/skills, with flat naming\. With standard, each sync would undo the other\./,
      ),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Use flat like universal' }));
    expect(screen.queryByText(/each sync would undo the other/)).toBeNull();
  });

  it("warns under the filters when only they differ, and copies the other target's filters", async () => {
    const user = userEvent.setup();
    renderPage({ exclude: ['feature-radar*'] });
    expect(
      await screen.findByText(
        /universal also syncs skills to .*\.agents\/skills, with different filters\. Each sync would add back or remove what the other filters out\./,
      ),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Use the same filters as universal' }));
    expect(screen.queryByText(/with different filters/)).toBeNull();
  });

  it('stays quiet when both resolve to symlink, whatever the naming', async () => {
    renderPage({ mode: 'symlink', targetNaming: 'standard' }, { mode: 'symlink' });
    await screen.findByText('Sync mode');
    expect(screen.queryByText(/each sync would undo the other/)).toBeNull();
  });
});

describe('Target page naming', () => {
  beforeEach(() => vi.clearAllMocks());

  // Both targets share the folder with the same settings, so no shared-folder warning interferes.
  const renderAlone = (mode: string, targetNaming: string) =>
    renderPage({ mode, targetNaming }, { mode, targetNaming });

  it('asks before leaving a target with unsaved settings', async () => {
    const user = userEvent.setup();
    const router = renderAlone('copy', 'flat');
    await user.click(await screen.findByRole('button', { name: 'prefixed' }));
    await act(async () => {
      await router.navigate('/sync');
    });
    await user.click(await screen.findByRole('button', { name: 'Discard' }));
    expect(await screen.findByText('Sync page')).toBeVisible();
  });

  it('leaves without prompting once the saved target has refreshed', async () => {
    const user = userEvent.setup();
    const router = renderAlone('copy', 'flat');
    await user.click(await screen.findByRole('button', { name: 'prefixed' }));
    vi.mocked(api.updateTarget).mockResolvedValue({ success: true });
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [target('codex', { mode: 'copy', targetNaming: 'prefixed' })],
      sourceSkillCount: 3,
    });
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await screen.findByText('Saved codex.');
    await act(async () => {
      await router.navigate('/sync');
    });
    expect(await screen.findByText('Sync page')).toBeVisible();
  });

  it('keeps prefixed out of reach outside copy mode', async () => {
    const user = userEvent.setup();
    renderAlone('merge', 'flat');

    const prefixed = await screen.findByRole('button', { name: 'prefixed' });
    expect(prefixed).toHaveAttribute('aria-disabled', 'true');
    await user.click(prefixed);
    expect(prefixed).toHaveAttribute('aria-pressed', 'false');
  });

  it('enables prefixed in copy mode and marks the unsaved naming as pending', async () => {
    const user = userEvent.setup();
    renderAlone('copy', 'flat');

    const prefixed = await screen.findByRole('button', { name: 'prefixed' });
    expect(prefixed).toBeEnabled();
    expect(screen.queryByText('pending')).not.toBeInTheDocument();

    await user.click(prefixed);
    expect(prefixed).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByText('pending')).toBeInTheDocument();
  });

  it('puts the saved naming back when leaving copy mode with prefixed drafted', async () => {
    const user = userEvent.setup();
    renderAlone('copy', 'standard');

    await user.click(await screen.findByRole('button', { name: 'prefixed' }));
    await user.click(screen.getByRole('button', { name: 'merge' }));

    expect(screen.getByRole('button', { name: 'standard' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    expect(screen.queryByText('pending')).not.toBeInTheDocument();
  });

  it('falls back to flat when leaving copy mode with prefixed already saved', async () => {
    const user = userEvent.setup();
    renderAlone('copy', 'prefixed');

    await user.click(await screen.findByRole('button', { name: 'merge' }));

    expect(screen.getByRole('button', { name: 'flat' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByText('pending')).toBeInTheDocument();
  });

  it("drops prefixed when taking the other target's mode from the shared-folder warning", async () => {
    const user = userEvent.setup();
    renderPage({ mode: 'copy', targetNaming: 'prefixed' });

    await user.click(await screen.findByRole('button', { name: 'Use merge like universal' }));

    expect(screen.getByRole('button', { name: 'flat' })).toHaveAttribute('aria-pressed', 'true');
  });
});

describe('Target page skill listing limit', () => {
  const listing = (over: Partial<TargetSkillListing> = {}): TargetSkillListing => ({
    agent: 'codex',
    unit: 'tokens',
    max: 10000,
    limit: 8000,
    limitUnit: 'tokens',
    limitSource: 'default',
    setting: 'skills.max_context_tokens',
    settingFile: '/home/me/.codex/config.toml',
    ...over,
  });
  const block = async () => within(await screen.findByRole('region', { name: 'Skill listing' }));

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.previewSyncMatrix).mockResolvedValue({ entries: [] });
    vi.mocked(api.analyze).mockResolvedValue({ targets: [] });
    vi.mocked(api.updateTarget).mockResolvedValue({ success: true });
  });

  it('saves the typed budget in the Agent unit', async () => {
    const user = userEvent.setup();
    renderPage({ skillListing: listing() });
    const limit = await block();
    await user.type(limit.getByLabelText('Limit'), '3000');
    await user.click(limit.getByRole('button', { name: 'Save' }));
    expect(api.updateTarget).toHaveBeenCalledWith('codex', { listing_budget: 3000 });
  });

  it('clears the budget by sending 0', async () => {
    const user = userEvent.setup();
    renderPage({ skillListing: listing({ budget: 3000, budgetState: 'applied' }) });
    await user.click((await block()).getByRole('button', { name: "Use the Agent's default" }));
    expect(api.updateTarget).toHaveBeenCalledWith('codex', { listing_budget: 0 });
  });

  it('sends nothing for a value the Agent refuses', async () => {
    const user = userEvent.setup();
    renderPage({ skillListing: listing() });
    const limit = await block();
    await user.type(limit.getByLabelText('Limit'), '1.5');
    await user.click(limit.getByRole('button', { name: 'Save' }));
    expect(limit.getByRole('alert')).toBeInTheDocument();
    expect(api.updateTarget).not.toHaveBeenCalled();
  });

  it('shows the server reason when the save is refused', async () => {
    const user = userEvent.setup();
    vi.mocked(api.updateTarget).mockRejectedValue(new Error('listing_budget 5 is not supported'));
    renderPage({ skillListing: listing() });
    const limit = await block();
    await user.type(limit.getByLabelText('Limit'), '5');
    await user.click(limit.getByRole('button', { name: 'Save' }));
    expect(await limit.findByRole('alert')).toHaveTextContent('listing_budget 5 is not supported');
  });

  it('shows a managed project target read-only', async () => {
    renderPage({ project: '/work/app', skillListing: listing() });
    const limit = await block();
    expect(limit.queryByLabelText('Limit')).toBeNull();
    expect(limit.queryByRole('button', { name: 'Save' })).toBeNull();
  });
});

describe('Target page agent collect', () => {
  beforeEach(() => vi.clearAllMocks());

  it('offers no Collect for local agents of a target with an agents extension', async () => {
    renderPage(
      { agentPath: '/home/me/.codex/agents', agentExtension: 'same', agentLocalCount: 1 },
      {},
      '?tab=agents',
    );
    await screen.findByText('Sync mode');
    expect(screen.queryByText(/agent exists only in this target/)).toBeNull();
  });
});
