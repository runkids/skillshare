import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError, api } from '../../api/client';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import ConnectDialog from './ConnectDialog';

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      getMemoryGuidance: vi.fn(),
      planMemoryGuidance: vi.fn(),
      applyMemoryGuidance: vi.fn(),
      initMemory: vi.fn(),
    },
  };
});
const instructions = { passive: 'Read the notes', active: 'Save lasting facts' };
const onClose = vi.fn();
const renderDialog = (props: Partial<Parameters<typeof ConnectDialog>[0]> = {}) =>
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <I18nProvider>
        <ToastProvider>
          <MemoryRouter>
            <ConnectDialog onClose={onClose} {...props} />
          </MemoryRouter>
        </ToastProvider>
      </I18nProvider>
    </QueryClientProvider>,
  );

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(api.getMemoryGuidance).mockResolvedValue({
    scope: 'global',
    instructions,
    targets: [
      { name: 'claude', state: 'outdated', mode: 'active', file: '/c/CLAUDE.md' },
      { name: 'codex', state: 'outdated', mode: 'passive', file: '/x/AGENTS.md' },
      { name: 'gemini', state: 'unconfigured', file: '/g/GEMINI.md' },
    ],
  });
  let token = 0;
  vi.mocked(api.planMemoryGuidance).mockImplementation(async ({ targets }) => ({
    token: `plan-${++token}`,
    changes: [
      {
        path: '/g/GEMINI.md',
        before: '# Existing rules',
        after: '# Existing rules\nMemory block',
        targets,
        created: false,
      },
    ],
    skipped: [],
    warnings: [],
  }));
  vi.mocked(api.applyMemoryGuidance).mockResolvedValue({
    success: true,
    applied: ['/g/GEMINI.md'],
    errors: [],
    targets: [],
  });
});

it('shows what a file becomes, and writes that very plan only after the button', async () => {
  const user = userEvent.setup();
  renderDialog();
  await user.click(await screen.findByRole('checkbox', { name: 'gemini' }));
  expect(await screen.findByText(/Memory block/)).toBeInTheDocument();
  expect(api.applyMemoryGuidance).not.toHaveBeenCalled();
  await user.click(screen.getByRole('button', { name: 'Change 1 file' }));
  expect(api.applyMemoryGuidance).toHaveBeenCalledWith(
    { targets: ['gemini'], modes: { gemini: 'active' }, remove: [] },
    'plan-1',
  );
  await waitFor(() => expect(onClose).toHaveBeenCalled());
});

it('stays open with a new preview when the files changed, instead of writing again', async () => {
  vi.mocked(api.applyMemoryGuidance).mockRejectedValue(
    new ApiError(409, 'stale', { code: 'memory_guidance_stale' }),
  );
  const user = userEvent.setup();
  renderDialog({ preselect: ['gemini'] });
  const apply = await screen.findByRole('button', { name: 'Change 1 file' });
  await waitFor(() => expect(apply).toBeEnabled());
  await user.click(apply);
  expect(await screen.findByRole('alert')).toHaveTextContent('changed since the preview');
  await waitFor(() => expect(api.planMemoryGuidance).toHaveBeenCalledTimes(2));
  expect(api.applyMemoryGuidance).toHaveBeenCalledTimes(1);
  expect(onClose).not.toHaveBeenCalled();
});

it('updates every outdated file and keeps how each one saves notes', async () => {
  renderDialog({ preselect: ['claude', 'codex'] });
  await waitFor(() => expect(api.planMemoryGuidance).toHaveBeenCalled());
  expect(vi.mocked(api.planMemoryGuidance).mock.calls[0][0]).toEqual({
    targets: ['claude', 'codex'],
    modes: { claude: 'active', codex: 'passive' },
    remove: [],
  });
});

// Making the folder changes the config, so the plan on screen is refused from then on.
it('makes the folder first, then writes what the preview showed under a new token', async () => {
  const user = userEvent.setup();
  renderDialog({ fresh: true });
  const create = await screen.findByRole('button', { name: /^Create and/ });
  await waitFor(() => expect(create).toBeEnabled());
  await user.click(create);
  await waitFor(() => expect(onClose).toHaveBeenCalled());
  expect(api.initMemory).toHaveBeenCalledTimes(1);
  expect(vi.mocked(api.applyMemoryGuidance).mock.lastCall?.[1]).toBe('plan-2');
});

it('picks the targets for a new folder, but not a tool that is none', async () => {
  vi.mocked(api.getMemoryGuidance).mockResolvedValue({
    scope: 'global',
    instructions,
    targets: [
      { name: 'gemini', state: 'unconfigured', file: '/g/GEMINI.md' },
      { name: 'zed', rider_path: '~/.agents/skills', state: 'unconfigured', file: '/z/AGENTS.md' },
    ],
  });
  renderDialog({ fresh: true });
  expect(await screen.findByRole('checkbox', { name: 'zed' })).not.toBeChecked();
  expect(screen.getByRole('checkbox', { name: 'gemini' })).toBeChecked();
});

it('writes nothing when a file changed while the folder was made', async () => {
  vi.mocked(api.initMemory).mockImplementation(async () => {
    vi.mocked(api.planMemoryGuidance).mockResolvedValue({
      token: 'later',
      changes: [
        {
          path: '/g/GEMINI.md',
          before: 'x',
          after: 'x\nblock',
          targets: ['gemini'],
          created: false,
        },
      ],
      skipped: [],
      warnings: [],
    });
    return {} as Awaited<ReturnType<typeof api.initMemory>>;
  });
  const user = userEvent.setup();
  renderDialog({ fresh: true });
  const create = await screen.findByRole('button', { name: /^Create and/ });
  await waitFor(() => expect(create).toBeEnabled());
  await user.click(create);
  expect(await screen.findByRole('alert')).toHaveTextContent('changed since the preview');
  expect(api.applyMemoryGuidance).not.toHaveBeenCalled();
  // Pressing again writes the new version, so it has to be on screen by then.
  expect(await screen.findByText('block')).toBeInTheDocument();
});

describe('a target that is told two things', () => {
  const file = (path: string, targets: string[]) => ({
    path,
    before: 'Ask first',
    after: 'Save lasting facts',
    targets,
    created: false,
  });
  const blocks = (own: 'passive' | 'active') => [
    { file: '/x/AGENTS.md', mode: own },
    { file: '/s/AGENTS.md', mode: 'active' as const },
  ];
  const team = ['amp', 'gemini'].map((name) => ({
    name,
    state: 'configured' as const,
    mode: 'active' as const,
    file: '/s/AGENTS.md',
  }));
  const plan = (...changes: ReturnType<typeof file>[]) =>
    vi
      .mocked(api.planMemoryGuidance)
      .mockResolvedValue({ token: 'plan', changes, skipped: [], warnings: [] });

  it('is set right here, and goes by what the others are told', async () => {
    vi.mocked(api.getMemoryGuidance).mockResolvedValue({
      scope: 'global',
      instructions,
      targets: [
        ...team,
        {
          name: 'codex',
          state: 'broken',
          detail: 'mixed_modes',
          file: '/x/AGENTS.md',
          blocks: blocks('passive'),
        },
      ],
    });
    plan(file('/x/AGENTS.md', ['codex']));
    renderDialog({ preselect: ['codex'] });
    expect(
      await screen.findByText('All the guidance it reads becomes “Save automatically”'),
    ).toBeInTheDocument();
    const apply = screen.getByRole('button', { name: 'Change 1 file' });
    await waitFor(() => expect(apply).toBeEnabled());
    await userEvent.click(apply);
    expect(api.applyMemoryGuidance).toHaveBeenCalledWith(
      { targets: ['codex'], modes: { codex: 'active' }, remove: [] },
      'plan',
    );
  });

  it('asks for one way in a file that is updated at the same time', async () => {
    const old = (name: string) => ({
      name,
      state: 'outdated' as const,
      mode: 'active' as const,
      file: '/s/AGENTS.md',
    });
    vi.mocked(api.getMemoryGuidance).mockResolvedValue({
      scope: 'global',
      instructions,
      targets: [
        old('amp'),
        // Most of what codex is told comes from a file that says to ask first.
        ...['zed', 'pi'].map((name) => ({
          name,
          state: 'configured' as const,
          mode: 'passive' as const,
          file: '/x/AGENTS.md',
        })),
        {
          name: 'codex',
          state: 'broken',
          detail: 'mixed_modes',
          file: '/x/AGENTS.md',
          blocks: blocks('passive'),
        },
      ],
    });
    plan(file('/s/AGENTS.md', ['amp', 'codex']));
    renderDialog({ preselect: ['codex', 'amp'] });
    await waitFor(() =>
      expect(api.planMemoryGuidance).toHaveBeenLastCalledWith(
        {
          targets: ['codex', 'amp'],
          modes: { codex: 'passive', amp: 'passive' },
          remove: [],
        },
        expect.anything(),
      ),
    );
  });

  it('is kept from it: a file that follows a change says so, though nobody picked it', async () => {
    vi.mocked(api.getMemoryGuidance).mockResolvedValue({
      scope: 'global',
      instructions,
      targets: [
        ...team,
        {
          name: 'codex',
          state: 'configured',
          mode: 'active',
          file: '/x/AGENTS.md',
          blocks: blocks('active'),
        },
      ],
    });
    plan(file('/x/AGENTS.md', ['codex']), file('/s/AGENTS.md', ['amp', 'gemini']));
    renderDialog({ preselect: ['amp'] });
    await userEvent.click(await screen.findByRole('radio', { name: /^Ask before saving/ }));
    expect(await screen.findAllByText('Changes to “Ask before saving”')).toHaveLength(2);
    expect(screen.getByRole('button', { name: 'Change 2 files' })).toBeInTheDocument();
    const codex = screen.getByRole('checkbox', { name: 'codex' });
    expect(codex).toBeChecked();
    expect(codex).toBeDisabled();
  });

  it('says what becomes of a mixed file that follows, and lets it be viewed', async () => {
    vi.mocked(api.getMemoryGuidance).mockResolvedValue({
      scope: 'global',
      instructions,
      targets: [
        ...team,
        {
          name: 'codex',
          state: 'broken',
          detail: 'mixed_modes',
          file: '/x/AGENTS.md',
          blocks: [...blocks('active'), { file: '/y/AGENTS.md', mode: 'passive' as const }],
        },
      ],
    });
    plan(file('/x/AGENTS.md', ['codex']), file('/s/AGENTS.md', ['amp', 'gemini']));
    renderDialog({ preselect: ['amp'] });
    await userEvent.click(await screen.findByRole('radio', { name: /^Ask before saving/ }));
    expect(await screen.findAllByText('Changes to “Ask before saving”')).toHaveLength(2);
    expect(screen.getByRole('button', { name: "Show codex's file" })).not.toHaveClass('invisible');
  });
});
