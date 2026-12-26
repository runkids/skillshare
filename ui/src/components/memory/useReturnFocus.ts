import { useEffect, useEffectEvent, useState } from 'react';
import { topDialog } from '../../lib/topDialog';

/** Gives the focus back to what opened a dialog once it closes, so a dialog over another one leaves
 *  the keyboard where it was. `next` is where to go when what opened it went with what it did, like
 *  the row of something deleted. */
export function useReturnFocus(open: boolean, next?: () => HTMLElement | null) {
  // Read while rendering: by the time effects run, the dialog already has the focus.
  const [was, setWas] = useState(false);
  const [opener, setOpener] = useState<Element | null>(null);
  if (open !== was) {
    setWas(open);
    if (open) setOpener(document.activeElement);
  }
  const goNext = useEffectEvent(() => next?.()?.focus());
  useEffect(() => {
    if (!open) return;
    return () => {
      // The focus falls to <body> with the dialog, unless something else has taken it.
      if (document.activeElement !== document.body) return;
      if (opener instanceof HTMLElement) opener.focus({ preventScroll: true });
      if (document.activeElement === document.body) goNext();
      // What opened it may be gone, like the row of a finding just fixed: stay in the dialog below.
      if (document.activeElement === document.body)
        topDialog()?.querySelector<HTMLElement>('button')?.focus();
    };
  }, [open, opener]);
}
