import { useEffect, useEffectEvent, useState, type RefObject } from 'react';
import { topDialog } from '../lib/topDialog';

const dialogOf = (el: Element | null | undefined) => el?.closest('[role="dialog"]');

/** What had the focus when each dialog opened: the way back from a dialog that replaced another. */
const openers = new WeakMap<Element, Element>();

/** A button that lost the focus because it was disabled while it works. The focus may go back to it
 *  later on, but only while the person waits: pressing it again far down the page would surprise. */
let dropped: Element | null = null;
const forget = () => (dropped = null);
document.addEventListener('focusout', (e) => {
  const el = e.target as Element;
  dropped = el.matches(':disabled') ? el : null;
});
for (const type of ['focusin', 'pointerdown', 'keydown', 'wheel'])
  document.addEventListener(type, forget, { capture: true, passive: true });

const lost = () => document.activeElement === document.body;

function focusOnceEnabled(el: HTMLElement) {
  dropped = el;
  const watch = new MutationObserver(() => {
    if (el.matches(':disabled')) return;
    watch.disconnect();
    if (dropped === el) el.focus({ preventScroll: true });
  });
  watch.observe(el, { attributeFilter: ['disabled'] });
}

/** Gives the focus back to what opened a dialog once it closes, so the keyboard goes on from there
 *  and not from the top of the page. `next` is where to go when what opened it went with what it
 *  did, like the row of something deleted. */
export function useReturnFocus(
  open: boolean,
  inside: RefObject<HTMLElement | null>,
  next?: () => HTMLElement | null,
) {
  // Read while rendering: by the time effects run, the dialog already has the focus.
  const [was, setWas] = useState(false);
  const [opener, setOpener] = useState<Element | null>(null);
  if (open !== was) {
    setWas(open);
    if (open) setOpener(lost() ? dropped : document.activeElement);
  }
  const goNext = useEffectEvent(() => next?.()?.focus());
  useEffect(() => {
    if (!open) return;
    const dialog = dialogOf(inside.current);
    if (dialog && opener) openers.set(dialog, opener);
    return () => {
      // The focus falls to <body> with the dialog, unless something else has taken it.
      let back: Element | null | undefined = opener;
      while (lost() && back) {
        if (back instanceof HTMLElement) back.focus({ preventScroll: true });
        // Gone with the dialog it was in: go on to what opened that one. A dialog still open keeps it.
        const from = dialogOf(back);
        back = from && !from.isConnected ? openers.get(from) : null;
      }
      if (lost()) goNext();
      // What opened it may be gone, like the row of a finding just fixed: stay in the dialog below.
      if (lost()) topDialog()?.querySelector<HTMLElement>('button')?.focus();
      // Disabled while what the dialog confirmed runs, or loads the next dialog.
      if (lost() && opener instanceof HTMLElement && opener.matches(':disabled'))
        focusOnceEnabled(opener);
    };
  }, [open, opener, inside]);
}
