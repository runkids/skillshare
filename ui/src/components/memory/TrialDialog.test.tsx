import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, it, vi } from 'vitest';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import TrialDialog from './TrialDialog';

beforeEach(() => sessionStorage.clear());

/** Past the pause in which a second press of a double click is ignored. */
const next = async (user: ReturnType<typeof userEvent.setup>, name: string) => {
  await new Promise((resolve) => setTimeout(resolve, 510));
  await user.click(screen.getByRole('button', { name }));
};

it('does not disclose the trial value in the fresh-session read prompt', async () => {
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  render(
    <I18nProvider>
      <ToastProvider>
        <TrialDialog
          root="/notes"
          connected={['claude']}
          hasStale={false}
          onConnect={() => {}}
          onClose={() => {}}
        />
      </ToastProvider>
    </I18nProvider>,
  );
  const copy = () => user.click(screen.getByRole('button', { name: 'Copy' }));
  await copy();
  await next(user, 'Pasted, next');
  const shown = screen.getByTestId('trial-prompt').textContent;
  await copy();
  await next(user, 'Same, it can read them');
  await copy();
  const [save, read, cleanup] = write.mock.calls.map(([prompt]) => prompt);
  const marker = save.match(/ss-\d+-\d+/)?.[0];
  expect(marker).toBeDefined();
  expect(cleanup).toContain(marker);
  expect(read).not.toContain(marker);
  expect(shown).not.toContain(marker);
  expect(read).toContain('/notes');
});
