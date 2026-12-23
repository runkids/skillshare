import { fireEvent, render, screen } from '@testing-library/react';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { useFocusTrap } from './useFocusTrap';

function Dialog({ onClose }: { onClose: () => void }) {
  const ref = useFocusTrap(true);
  return (
    <div ref={ref} role="dialog">
      <input aria-label="Name" autoFocus />
      <button onClick={onClose}>Cancel</button>
      <button disabled>Save</button>
    </div>
  );
}

function Page() {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button onClick={() => setOpen(true)}>Add</button>
      {open && <Dialog onClose={() => setOpen(false)} />}
    </>
  );
}

function openDialog() {
  render(<Page />);
  const opener = screen.getByRole('button', { name: 'Add' });
  opener.focus();
  fireEvent.click(opener);
  return {
    opener,
    name: screen.getByRole('textbox', { name: 'Name' }),
    cancel: screen.getByRole('button', { name: 'Cancel' }),
  };
}

describe('useFocusTrap', () => {
  it('wraps at the last button Tab can reach when the main one is disabled', () => {
    const { name, cancel } = openDialog();

    cancel.focus();
    fireEvent.keyDown(cancel, { key: 'Tab' });
    expect(name).toHaveFocus();

    fireEvent.keyDown(name, { key: 'Tab', shiftKey: true });
    expect(cancel).toHaveFocus();
  });

  it('gives the focus back to the button that opened the dialog', () => {
    const { opener, name, cancel } = openDialog();
    expect(name).toHaveFocus();

    fireEvent.click(cancel);

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(opener).toHaveFocus();
  });
});
