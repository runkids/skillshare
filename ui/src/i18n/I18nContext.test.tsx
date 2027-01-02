import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, expect, it } from 'vitest';
import { I18nProvider, useI18n } from './I18nContext';
import { isolatedPath } from './locales';

function Folder() {
  const { setLocale } = useI18n();
  return <button onClick={() => setLocale('fa')}>{isolatedPath('~/notes')}</button>;
}

afterEach(() => {
  localStorage.clear();
  document.documentElement.dir = '';
});

it('keeps a path in one piece from the render that turns the page right-to-left', async () => {
  render(
    <I18nProvider>
      <Folder />
    </I18nProvider>,
  );
  const folder = screen.getByRole('button');
  expect(folder.textContent).toBe('~/notes');
  await userEvent.click(folder);
  expect(folder.textContent).toBe('\u2066~/notes\u2069');
});
