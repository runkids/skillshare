import { useEffect, useEffectEvent } from 'react';
import type { RefObject } from 'react';

/**
 * While `open`, calls `close` on a mousedown outside `ref` or on Escape. `ref` has to contain the
 * trigger too, or a click on it would close and reopen; a trigger outside it, such as a button for
 * a panel portaled to the body, goes in `trigger`. `close` gets the event, so a caller can treat
 * Escape differently.
 */
export function useDismiss(
  ref: RefObject<HTMLElement | null>,
  open: boolean,
  close: (e: MouseEvent | KeyboardEvent) => void,
  trigger?: RefObject<HTMLElement | null>,
) {
  const dismiss = useEffectEvent(close);
  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      const n = e.target as Node;
      if (!ref.current?.contains(n) && !trigger?.current?.contains(n)) dismiss(e);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') dismiss(e);
    };
    // The press that opened it can still be on its way to the document, as when a menu item opens
    // it on mousedown: listen from the next task on, so that press does not count as outside.
    const wait = setTimeout(() => {
      document.addEventListener('mousedown', onDown);
      document.addEventListener('keydown', onKey);
    });
    return () => {
      clearTimeout(wait);
      document.removeEventListener('mousedown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [ref, trigger, open]);
}
