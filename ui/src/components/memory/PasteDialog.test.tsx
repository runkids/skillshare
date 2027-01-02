import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, it, vi } from 'vitest';
import { I18nProvider, translate } from '../../i18n';
import { ToastProvider } from '../Toast';
import { PasteText } from './PasteDialog';

it('copies a right-to-left prompt without the marks around its paths', async () => {
  const user = userEvent.setup();
  const write = vi.spyOn(navigator.clipboard, 'writeText');
  const params = { root: '~/notes', file: 'a.md', marker: 'x' };
  render(
    <I18nProvider>
      <ToastProvider>
        <PasteText
          title="Prompt"
          copyLabel="Copy"
          value={translate('fa', 'memory.trial.save.prompt', params)}
        />
      </ToastProvider>
    </I18nProvider>,
  );
  await user.click(screen.getByRole('button', { name: 'Copy' }));
  expect(write).toHaveBeenCalledWith(screen.getByRole('region').textContent);
  expect(write.mock.calls[0][0]).not.toMatch(/[\u2066\u2069]/);
});
