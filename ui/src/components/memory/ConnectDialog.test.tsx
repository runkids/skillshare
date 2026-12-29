import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, expect, it, vi } from 'vitest';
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
