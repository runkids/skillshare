import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, it, vi } from 'vitest';
import { ApiError, api } from '../../api/client';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import BrokenGuidanceDialog from './BrokenGuidanceDialog';

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return {
    ...actual,
    api: { ...actual.api, planMemoryGuidance: vi.fn(), applyMemoryGuidance: vi.fn() },
  };
});
const onClose = vi.fn();
const renderDialog = (detail: string) =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <I18nProvider>
        <ToastProvider>
          <BrokenGuidanceDialog
            file={{
              key: 'k',
              file: '/c/CLAUDE.md',
              targets: ['claude', 'work'],
              state: 'broken',
              detail,
              blocks: [],
            }}
            onClose={onClose}
          />
        </ToastProvider>
      </I18nProvider>
    </QueryClientProvider>,
  );
const reset = { targets: [], modes: {}, remove: [], reset: ['claude', 'work'] };
const button = () => screen.getByRole('button', { name: 'Use the standard text' });

beforeEach(() => {
  vi.clearAllMocks();
  let token = 0;
  vi.mocked(api.planMemoryGuidance).mockImplementation(async () => ({
    token: `plan-${++token}`,
    changes: [
      {
        path: '/c/CLAUDE.md',
        before: 'my own wording',
        after: 'standard wording',
        targets: reset.reset,
        created: false,
      },
    ],
    skipped: [],
    warnings: [],
  }));
  vi.mocked(api.applyMemoryGuidance).mockResolvedValue({
    success: true,
    applied: ['/c/CLAUDE.md'],
    errors: [],
    targets: [],
  });
});

it('shows the edit that gets lost, and replaces it only after the button', async () => {
  renderDialog('modified');
  expect(await screen.findByText('my own wording')).toBeInTheDocument();
  expect(api.applyMemoryGuidance).not.toHaveBeenCalled();

  await userEvent.click(button());
  await waitFor(() => expect(onClose).toHaveBeenCalled());
  expect(api.applyMemoryGuidance).toHaveBeenCalledExactlyOnceWith(reset, 'plan-1');
});

it('previews again when the file changed after the preview', async () => {
  vi.mocked(api.applyMemoryGuidance).mockRejectedValueOnce(
    new ApiError(409, 'stale', { code: 'memory_guidance_stale' }),
  );
  renderDialog('modified');
  await screen.findByText('my own wording');
  await userEvent.click(button());

  expect(await screen.findByRole('alert')).toHaveTextContent('changed since the preview');
  expect(onClose).not.toHaveBeenCalled();
  await waitFor(() => expect(button()).toBeEnabled());
  await userEvent.click(button());
  await waitFor(() => expect(api.applyMemoryGuidance).toHaveBeenLastCalledWith(reset, 'plan-2'));
});

it('offers no replacement for a file it cannot read the guidance in', () => {
  renderDialog('malformed');
  expect(screen.queryByRole('button', { name: 'Use the standard text' })).toBeNull();
  expect(api.planMemoryGuidance).not.toHaveBeenCalled();
});
