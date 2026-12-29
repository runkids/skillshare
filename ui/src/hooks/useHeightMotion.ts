import { useLayoutEffect, useRef } from 'react';

/**
 * Moves a box to its new height when `content` changes, instead of jumping there.
 * Reveal does it for a block that comes or goes; this is for one that stays.
 */
export function useHeightMotion<T extends HTMLElement>(content: unknown) {
  const box = useRef<T>(null);
  const last = useRef<{ el: T; height: number } | null>(null);
  const running = useRef<Animation | null>(null);
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    // Cut short, it goes on from where it is.
    const from = running.current?.playState === 'running' ? el.offsetHeight : last.current?.height;
    running.current?.cancel();
    const to = el.offsetHeight;
    const same = last.current?.el === el;
    last.current = { el, height: to };
    if (!same || from === undefined || from === to || typeof el.animate !== 'function') return;
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return;
    running.current = el.animate(
      { height: [`${from}px`, `${to}px`], overflow: ['hidden', 'hidden'] },
      // The curve and length of a Reveal growing open.
      { duration: 250, easing: 'cubic-bezier(0.3, 0.7, 0.3, 1)' },
    );
  }, [content]);
  return box;
}
