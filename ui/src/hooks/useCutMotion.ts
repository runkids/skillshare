import { useLayoutEffect, useRef } from 'react';

/**
 * Grows and shrinks a box between a `max-height` cut and its full height. Reveal does it from nothing.
 * Call `mark` just before `open` flips; a change without it lands at once.
 */
export function useCutMotion(open: boolean) {
  const box = useRef<HTMLDivElement>(null);
  const start = useRef<{ height: number; top: number } | null>(null);
  const running = useRef<Animation | null>(null);
  const mark = () => {
    const el = box.current;
    if (!el) return;
    const { top, height } = el.getBoundingClientRect();
    start.current = { height, top };
    // The full box does not scroll, so growing starts from its first line.
    el.scrollTop = 0;
  };
  useLayoutEffect(() => {
    const el = box.current;
    const was = start.current;
    start.current = null;
    if (!el || !was || typeof el.animate !== 'function') return;
    running.current?.cancel();
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return;
    // Shutting, the cut is read from the style: laying the short box out first would move the page's scroll.
    const to = open ? el.offsetHeight : parseFloat(getComputedStyle(el).maxHeight);
    // Only the part on screen moves. Over a long file's whole height it would pass in a frame or two.
    const [low, high] = open ? [was.height, to] : [to, was.height];
    // The full box may bring back a scroll position the short page had lost, so growing asks where it is now.
    const top = open ? el.getBoundingClientRect().top : was.top;
    const seen = Math.max(low, Math.min(high, window.innerHeight - top));
    const [from, end] = open ? [low, seen] : [seen, low];
    if (!(Math.abs(from - end) >= 1)) return;
    running.current = el.animate(
      { maxHeight: [`${from}px`, `${end}px`], overflow: ['hidden', 'hidden'] },
      // The curve and length of a Reveal growing open.
      { duration: 250, easing: 'cubic-bezier(0.3, 0.7, 0.3, 1)' },
    );
  }, [open]);
  return { box, mark };
}
