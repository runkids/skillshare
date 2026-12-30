import { useEffect, useRef, useState, type RefObject } from 'react';
import type { Anchor } from './mapLayout';

/**
 * The one menu a map has open. Pressing what opened it again closes it, and `opener` is where the
 * keyboard goes back to when it closes.
 */
export function useMapMenu<M extends { at: Anchor }>() {
  const [menu, setMenu] = useState<M | null>(null);
  const opener = useRef<HTMLElement | null>(null);
  const openMenu = (next: M) => {
    opener.current = document.activeElement as HTMLElement | null;
    setMenu((was) =>
      was && JSON.stringify({ ...was, at: 0 }) === JSON.stringify({ ...next, at: 0 }) ? null : next,
    );
  };
  return { menu, setMenu, openMenu, opener };
}

/** A press outside the map closes its menu; one inside is handled where it lands. */
export function usePressOutside(
  box: RefObject<HTMLElement | null>,
  open: boolean,
  close: () => void,
) {
  const closeRef = useRef(close);
  useEffect(() => {
    closeRef.current = close;
  });
  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      if (!box.current?.contains(e.target as Node)) closeRef.current();
    };
    document.addEventListener('mousedown', onDown);
    return () => document.removeEventListener('mousedown', onDown);
  }, [open, box]);
}
