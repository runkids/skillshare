import { fireEvent, render } from '@testing-library/react';
import { expect, it, vi } from 'vitest';
import DialogShell from './DialogShell';

it('closes only the dialog opened last on Escape', () => {
  const outer = vi.fn();
  const inner = vi.fn();
  const shells = (open: boolean) => (
    <DialogShell open onClose={outer}>
      <DialogShell open={open} onClose={inner}>
        inner
      </DialogShell>
    </DialogShell>
  );
  // As in the app, the dialog on top opens after the one below it.
  const { rerender } = render(shells(false));
  rerender(shells(true));
  fireEvent.keyDown(document, { key: 'Escape' });
  expect([outer.mock.calls.length, inner.mock.calls.length]).toEqual([0, 1]);
});
