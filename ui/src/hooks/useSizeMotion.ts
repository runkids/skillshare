import { useLayoutEffect, useRef } from 'react';

/**
 * Moves a box to its new width or height when `content` changes, instead of jumping there. What is
 * inside is clipped on the way, never stretched. Nothing is measured until the ref is on an element.
 */
export function useSizeMotion<T extends HTMLElement>(
  dimension: 'width' | 'height',
  content: unknown,
  duration: number,
) {
  const box = useRef<T>(null);
  const last = useRef<{ el: T; size: number } | null>(null);
  const running = useRef<Animation | null>(null);
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    const size = () => (dimension === 'width' ? el.offsetWidth : el.offsetHeight);
    // Cut short, it goes on from where it is.
    const from = running.current?.playState === 'running' ? size() : last.current?.size;
    running.current?.cancel();
    const to = size();
    const same = last.current?.el === el;
    last.current = { el, size: to };
    if (!same || from === undefined || from === to || typeof el.animate !== 'function') return;
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return;
    running.current = el.animate(
      { [dimension]: [`${from}px`, `${to}px`], overflow: ['hidden', 'hidden'] },
      // The curve of a Reveal growing open.
      { duration, easing: 'cubic-bezier(0.3, 0.7, 0.3, 1)' },
    );
  }, [dimension, content, duration]);
  return box;
}
