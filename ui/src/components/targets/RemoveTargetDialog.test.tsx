import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError } from '../../api/client';
import type { Target } from '../../api/client';
import { I18nProvider } from '../../i18n';
import RemoveTargetDialog from './RemoveTargetDialog';

vi.mock('../../api/client', async (load) => ({
  ...(await load<typeof import('../../api/client')>()),
  api: { removeTarget: vi.fn() },
}));

const claude = { name: 'claude', path: '/home/me/.claude/skills', mode: 'merge' } as Target;
const view = (target: Target) => {
  const onRemoved = vi.fn();
  render(
    <I18nProvider>
      <RemoveTargetDialog target={target} onClose={vi.fn()} onRemoved={onRemoved} />
    </I18nProvider>,
  );
  return onRemoved;
};

describe('RemoveTargetDialog', () => {
  beforeEach(() => {
    vi.mocked(api.removeTarget).mockReset();
  });

  it('forces a removal only after saying the source is not available', async () => {
    vi.mocked(api.removeTarget)
      .mockRejectedValueOnce(
        new ApiError(409, 'no source', {
          code: 'source_unavailable',
          params: { path: '/mnt/skills' },
        }),
      )
      .mockResolvedValueOnce({ success: true });
    const onRemoved = view(claude);

    await userEvent.click(screen.getByRole('button', { name: 'Remove target' }));
    expect(api.removeTarget).toHaveBeenLastCalledWith('claude', false);
    expect(onRemoved).not.toHaveBeenCalled();

    expect(await screen.findByText('/mnt/skills')).toBeTruthy();
    await userEvent.click(await screen.findByRole('button', { name: 'Remove anyway' }));
    expect(api.removeTarget).toHaveBeenLastCalledWith('claude', true);
    await waitFor(() => expect(onRemoved).toHaveBeenCalled());
  });

  it('does not take a double click as the answer to the question it brings up', async () => {
    vi.mocked(api.removeTarget).mockRejectedValue(
      new ApiError(409, 'no source', {
        code: 'source_unavailable',
        params: { path: '/mnt/skills' },
      }),
    );
    view(claude);
    const user = userEvent.setup({ delay: 20 });
    await user.dblClick(screen.getByRole('button', { name: 'Remove target' }));
    await screen.findByRole('button', { name: 'Remove anyway' });
    expect(api.removeTarget).toHaveBeenCalledTimes(1);
  });

  it('asks first when the folder link is already known to be broken', async () => {
    vi.mocked(api.removeTarget).mockResolvedValue({ success: true });
    view({ ...claude, mode: 'symlink', status: 'broken' });
    expect(screen.queryByRole('button', { name: 'Remove target' })).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Remove anyway' }));
    expect(api.removeTarget).toHaveBeenCalledWith('claude', true);
  });
});
