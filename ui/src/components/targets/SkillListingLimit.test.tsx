import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api, type AnalyzeTarget, type Target, type TargetSkillListing } from '../../api/client';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import SkillListingLimit from './SkillListingLimit';

vi.mock('../../api/client', async (load) => ({
  ...(await load<typeof import('../../api/client')>()),
  api: { analyze: vi.fn(), updateTarget: vi.fn() },
}));

const listing = (over: Partial<TargetSkillListing> = {}): TargetSkillListing => ({
  agent: 'codex',
  unit: 'tokens',
  max: 10000,
  limit: 3000,
  limitUnit: 'tokens',
  limitSource: 'default',
  setting: 'skills.max_context_tokens',
  settingFile: '/home/me/.codex/config.toml',
  ...over,
});

const analysis = (name: string, used: number, limit = 3000) => ({
  targets: [
    {
      name,
      listing_usage: [{ target: name, agent: 'codex', unit: 'tokens', listing: used, limit }],
    } as AnalyzeTarget,
  ],
});

function renderCard(l: TargetSkillListing, target: Partial<Target> = {}) {
  render(
    <MemoryRouter>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>
          <ToastProvider>
            <SkillListingLimit target={{ name: 'codex', ...target } as Target} listing={l} />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
}

describe('SkillListingLimit', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.analyze).mockResolvedValue({ targets: [] });
  });

  it('says the limit applies after the next sync while a budget is pending', async () => {
    vi.mocked(api.analyze).mockResolvedValue(analysis('codex', 2000, 4000));
    renderCard(listing({ budget: 4000, budgetState: 'pending', agentValue: 3000 }));
    expect(await screen.findByText('/ 4.0k tokens after the next sync')).toBeInTheDocument();
  });

  it('warns and says what the Agent drops when the listing is over the limit', async () => {
    vi.mocked(api.analyze).mockResolvedValue(analysis('codex', 4000));
    renderCard(listing());
    expect(await screen.findByText('Over limit')).toBeInTheDocument();
    expect(screen.getByText('codex drops the descriptions past 3.0k tokens.')).toBeInTheDocument();
  });

  it('explains a setting that was set outside skillshare', () => {
    renderCard(listing({ budget: 5000, budgetState: 'conflict', agentValue: 2000 }));
    expect(screen.getByText(/Not applied: config.toml already holds 2,000/)).toBeInTheDocument();
  });

  it('names the other target when shared targets disagree', () => {
    renderCard(listing({ budgetState: 'disagree', sharedWith: ['universal'] }));
    expect(screen.getByText('universal')).toBeInTheDocument();
    expect(screen.getByText(/set a different limit/)).toBeInTheDocument();
  });

  it('lists the targets that write the same setting with the same limit', () => {
    renderCard(listing({ budgetState: 'applied', budget: 3000, sharedWith: ['universal'] }));
    expect(screen.getByText('universal')).toBeInTheDocument();
    expect(screen.getByText(/with the same limit/)).toBeInTheDocument();
  });

  it('shows a project target read-only', () => {
    renderCard(listing(), { project: '/work/app' });
    expect(screen.getByText('Read-only', { selector: '.ss-tag' })).toBeInTheDocument();
    expect(screen.queryByLabelText('Limit')).toBeNull();
  });

  it('shows an error as a value is typed and keeps Save off', async () => {
    const user = userEvent.setup();
    renderCard(listing());
    await user.type(screen.getByLabelText('Limit'), '20000');
    expect(screen.getByRole('alert')).toHaveTextContent('Highest 10,000.');
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
  });

  it('counts the folder the Agent reads when skills are off', async () => {
    vi.mocked(api.analyze).mockResolvedValue(analysis('universal', 2000));
    renderCard(listing(), { skillsEnabled: false, skillsReadFrom: ['universal'] });
    expect(
      await screen.findByText('Counts the skills codex reads from universal.'),
    ).toBeInTheDocument();
  });

  it('offers no Limit field for an Agent whose setting sync does not write', () => {
    renderCard(listing({ agent: 'copilot', setting: undefined, settingFile: undefined }));
    expect(screen.queryByLabelText('Limit')).not.toBeInTheDocument();
    expect(
      screen.getByText('Set by copilot. skillshare writes no Agent setting for it here.'),
    ).toBeInTheDocument();
  });

  it('offers no Limit field in project mode, where sync writes no Agent setting', () => {
    renderCard(
      listing({ agent: 'claude', setting: 'skillListingBudgetFraction', settingFile: undefined }),
    );
    expect(screen.queryByLabelText('Limit')).not.toBeInTheDocument();
  });

  it('still clears a budget set for an Agent whose setting sync does not write', async () => {
    const user = userEvent.setup();
    vi.mocked(api.updateTarget).mockResolvedValue({} as never);
    renderCard(
      listing({ setting: undefined, settingFile: undefined, budget: 5000, budgetState: 'compare' }),
    );
    await user.click(screen.getByRole('button', { name: "Use the Agent's default" }));
    expect(api.updateTarget).toHaveBeenCalledWith('codex', { listing_budget: 0 });
  });
});
