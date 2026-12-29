import { fireEvent, render } from '@testing-library/react';
import { useEffect, useState } from 'react';
import { flushSync } from 'react-dom';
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

// The page holding the dialog below re-renders while the one on top is open (a refetch) and gives it
// a new onClose, so its listener now runs after the top one's, once the top dialog is gone.
it('keeps the dialog below open when its listener runs after the one on top closed', () => {
  const outer = vi.fn();
  function Stack({ onOuter }: { onOuter: () => void }) {
    const [open, setOpen] = useState(false);
    useEffect(() => setOpen(true), []);
    return (
      <DialogShell open onClose={onOuter}>
        <DialogShell open={open} onClose={() => flushSync(() => setOpen(false))}>
          inner
        </DialogShell>
      </DialogShell>
    );
  }
  const { rerender } = render(<Stack onOuter={() => outer()} />);
  rerender(<Stack onOuter={() => outer()} />);
  // Dispatched outside act, as a key press is, so the dialog on top unmounts before the next listener.
  document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', cancelable: true }));
  expect(outer).not.toHaveBeenCalled();
});

it('restores scrolling when discard closes a form and its confirmation together', () => {
  const previous = document.body.style.overflow;
  document.body.style.overflow = 'auto';
  const dialogs = (confirm: boolean) => (
    <>
      <DialogShell open onClose={vi.fn()}>
        form
      </DialogShell>
      {confirm && (
        <DialogShell open onClose={vi.fn()}>
          discard
        </DialogShell>
      )}
    </>
  );
  const { rerender, unmount } = render(dialogs(false));
  rerender(dialogs(true));
  rerender(dialogs(false));
  expect(document.body.style.overflow).toBe('hidden');
  rerender(dialogs(true));
  unmount();
  const restored = document.body.style.overflow;
  document.body.style.overflow = previous;
  expect(restored).toBe('auto');
});
