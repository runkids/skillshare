import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import FormatCodeButton from './FormatCodeButton';

let finish: (code: string) => void;
vi.mock('../../lib/formatCode', () => ({
  formatCode: () => new Promise<string>((done) => (finish = done)),
  errorLine: () => undefined,
}));

afterEach(cleanup);

const show = (value: string, onChange: (code: string) => void) => (
  <I18nProvider>
    <ToastProvider>
      <FormatCodeButton value={value} onChange={onChange} />
    </ToastProvider>
  </I18nProvider>
);

describe('FormatCodeButton', () => {
  it('keeps what was typed while it was working', async () => {
    const change = vi.fn();
    const { rerender } = render(show('a', change));
    fireEvent.click(screen.getByRole('button'));
    rerender(show('typed since', change));
    finish('a;');
    await new Promise((r) => setTimeout(r));
    expect(change).not.toHaveBeenCalled();
  });

  it('changes nothing after its editor was closed', async () => {
    const change = vi.fn();
    const { unmount } = render(show('a', change));
    fireEvent.click(screen.getByRole('button'));
    unmount();
    finish('a;');
    await new Promise((r) => setTimeout(r));
    expect(change).not.toHaveBeenCalled();
  });
});
