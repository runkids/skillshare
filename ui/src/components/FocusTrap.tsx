import { useEffect, type ReactNode, type RefObject } from 'react';

const STOPS =
  ':is(button, [href], input, select, textarea, summary, [tabindex], [contenteditable="true"]):not([tabindex="-1"])';

/** Focuses the first or last thing inside that takes it: a disabled or hidden one does not. */
function focusEdge(inside: HTMLElement | null, edge: 'first' | 'last') {
  const stops = [...(inside?.querySelectorAll<HTMLElement>(STOPS) ?? [])];
  if (edge === 'last') stops.reverse();
  stops.some((el) => {
    el.focus();
    return document.activeElement === el;
  });
}

interface Props {
  /** What the focus stays in, rendered by the children */
  inside: RefObject<HTMLElement | null>;
  children: ReactNode;
}

/** Moves the focus into a dialog when it opens and keeps Tab going round there. The browser walks the
 *  dialog itself, from wherever the focus is or was lost, and a guard on each side sends it on to the
 *  other end. Goes around the backdrop, so a press there counts as inside too. */
export default function FocusTrap({ inside, children }: Props) {
  useEffect(() => {
    // A field inside that took focus itself (autoFocus) keeps it.
    if (!inside.current?.contains(document.activeElement)) focusEdge(inside.current, 'first');
  }, [inside]);

  const guard = (edge: 'first' | 'last') => (
    <div
      tabIndex={0}
      aria-hidden="true"
      className="fixed size-0 outline-none"
      onFocus={() => focusEdge(inside.current, edge)}
      onKeyDown={(e) => {
        // The guard keeps the focus while everything inside is disabled.
        if (e.key !== 'Tab') return;
        e.preventDefault();
        focusEdge(inside.current, e.shiftKey ? 'last' : 'first');
      }}
    />
  );
  return (
    <>
      {guard('last')}
      {children}
      {guard('first')}
    </>
  );
}
