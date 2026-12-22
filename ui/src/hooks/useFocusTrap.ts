import { useEffect, useInsertionEffect, useRef } from 'react';

const SELECTOR = 'button, [href], input, select, textarea, [tabindex]';

/** What Tab stops at inside el: not a disabled button, a hidden field or a tabindex of -1. */
function tabStops(el: HTMLElement) {
  return [...el.querySelectorAll<HTMLElement>(SELECTOR)].filter(
    (e) =>
      e.tabIndex >= 0 &&
      !e.matches(':disabled, input[type="hidden"]') &&
      // Missing in jsdom, which has no layout.
      (e.checkVisibility?.({ visibilityProperty: true }) ?? true),
  );
}

/**
 * Keeps Tab inside the returned element while active, and gives the focus back
 * to where it was once that ends.
 */
export function useFocusTrap(active: boolean) {
  const ref = useRef<HTMLDivElement>(null);
  const opener = useRef<Element | null>(null);

  // An insertion effect runs before autoFocus moves the focus into the new element.
  useInsertionEffect(() => {
    if (active) opener.current = document.activeElement;
  }, [active]);

  useEffect(() => {
    if (!active || !ref.current) return;

    const el = ref.current;

    const handler = (e: KeyboardEvent) => {
      if (e.key !== 'Tab') return;
      const stops = tabStops(el);
      if (stops.length === 0) {
        e.preventDefault();
        return;
      }
      const [from, to] = e.shiftKey ? [stops[0], stops.at(-1)] : [stops.at(-1), stops[0]];
      if (document.activeElement === from) {
        e.preventDefault();
        to?.focus();
      }
    };

    el.addEventListener('keydown', handler);
    // A field inside that took focus itself (autoFocus) keeps it.
    if (!el.contains(document.activeElement)) tabStops(el)[0]?.focus();
    return () => {
      el.removeEventListener('keydown', handler);
      // Only a focus that went away with the element: one moved elsewhere stays there.
      const now = document.activeElement;
      if (now && now !== document.body && !el.contains(now)) return;
      if (opener.current instanceof HTMLElement && opener.current.isConnected)
        opener.current.focus({ preventScroll: true });
    };
  }, [active]);

  return ref;
}
