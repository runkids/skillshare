import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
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
    skillsEnabled: true,
    ...over,
  }) as Target;

function renderPage(codex: Partial<Target>, universal: Partial<Target> = {}) {
  vi.mocked(api.listTargets).mockResolvedValue({
    targets: [
      target('codex', { skillsSharedWith: ['universal'], ...codex }),
      target('universal', { skillsSharedWith: ['codex'], ...universal }),
    ],
    sourceSkillCount: 3,
  });
  render(
    <MemoryRouter initialEntries={['/targets/codex']}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>
          <ToastProvider>
            <Routes>
              <Route path="/targets/:name" element={<TargetDetailPage />} />
            </Routes>
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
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

const needsCopy = 'prefixed needs copy mode, because it rewrites the name inside each copy.';

describe('Target page naming', () => {
  beforeEach(() => vi.clearAllMocks());

  // Both targets share the folder with the same settings, so no shared-folder warning interferes.
  const renderAlone = (mode: string, targetNaming: string) =>
    renderPage({ mode, targetNaming }, { mode, targetNaming });

  it('keeps prefixed visible but disabled outside copy mode, and says why', async () => {
    renderAlone('merge', 'flat');

    const prefixed = await screen.findByRole('button', { name: 'prefixed' });
    expect(prefixed).toBeDisabled();
    expect(prefixed).toHaveAttribute('title', 'Needs copy mode');
    expect(screen.getByText(needsCopy)).toBeInTheDocument();
  });

  it('enables prefixed in copy mode and marks the unsaved naming as pending', async () => {
    const user = userEvent.setup();
    renderAlone('copy', 'flat');

    const prefixed = await screen.findByRole('button', { name: 'prefixed' });
    expect(prefixed).toBeEnabled();
    expect(screen.queryByText(needsCopy)).not.toBeInTheDocument();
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
  const block = async () =>
    within(await screen.findByRole('region', { name: 'Skill listing limit' }));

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
    await user.type(limit.getByLabelText('listing_budget'), '3000');
    await user.click(limit.getByRole('button', { name: 'Save' }));
    expect(api.updateTarget).toHaveBeenCalledWith('codex', { listing_budget: 3000 });
  });

  it('clears the budget by sending 0', async () => {
    const user = userEvent.setup();
    renderPage({ skillListing: listing({ budget: 3000, budgetState: 'applied' }) });
    await user.click((await block()).getByRole('button', { name: 'Clear' }));
    expect(api.updateTarget).toHaveBeenCalledWith('codex', { listing_budget: 0 });
  });

  it.each([
    ['0', listing(), 'Enter a number greater than 0.'],
    ['1.5', listing(), 'Enter a whole number.'],
    ['20000', listing(), 'The highest value is 10,000.'],
    ['2', listing({ unit: 'fraction', max: 1 }), 'The highest value is 1.'],
  ])('sends nothing for %s', async (typed, skillListing, message) => {
    const user = userEvent.setup();
    renderPage({ skillListing });
    const limit = await block();
    await user.type(limit.getByLabelText('listing_budget'), typed);
    await user.click(limit.getByRole('button', { name: 'Save' }));
    expect(limit.getByRole('alert')).toHaveTextContent(message);
    expect(api.updateTarget).not.toHaveBeenCalled();
  });

  it('shows the server reason when the save is refused', async () => {
    const user = userEvent.setup();
    vi.mocked(api.updateTarget).mockRejectedValue(new Error('listing_budget 5 is not supported'));
    renderPage({ skillListing: listing() });
    const limit = await block();
    await user.type(limit.getByLabelText('listing_budget'), '5');
    await user.click(limit.getByRole('button', { name: 'Save' }));
    expect(await limit.findByRole('alert')).toHaveTextContent('listing_budget 5 is not supported');
  });

  it('says a pending budget is written by the next sync', async () => {
    renderPage({ skillListing: listing({ budget: 3000, budgetState: 'pending' }) });
    expect(
      await screen.findByText(/The next sync writes 3,000 to skills\.max_context_tokens/),
    ).toBeInTheDocument();
  });

  it('says a conflicting setting is left alone, with the value it holds', async () => {
    renderPage({
      skillListing: listing({ budget: 3000, budgetState: 'conflict', agentValue: 5000 }),
    });
    expect(await screen.findByText(/holds 5,000, set outside skillshare/)).toBeInTheDocument();
  });

  it('shows a managed project target read-only', async () => {
    renderPage({ project: '/work/app', skillListing: listing() });
    const limit = await block();
    expect(limit.queryByLabelText('listing_budget')).toBeNull();
    expect(limit.queryByRole('button', { name: 'Save' })).toBeNull();
  });
});
