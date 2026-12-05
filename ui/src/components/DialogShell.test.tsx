import { fireEvent, render } from '@testing-library/react';
import { expect, it, vi } from 'vitest';
import DialogShell from './DialogShell';

// Escape in a dialog opened over another must not close the one below, and lose what the user
// chose or typed there.
it('keeps the dialog below open when Escape closes the one on top', () => {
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
