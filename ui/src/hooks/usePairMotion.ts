import { useCallback, useLayoutEffect, useRef } from 'react';

/**
 * Glides the two sides of a SplitDialog to their new height after a render, instead of jumping there.
 * Growing, they are laid out at their final height and uncovered, so a list never looks short of room
 * on the way.
 */
export function usePairMotion() {
  const box = useRef<HTMLDivElement>(null);
  /** The height it rests at, or is on its way to. */
  const rest = useRef<number | null>(null);
  const running = useRef<{ move: Animation; from: number } | null>(null);

  const settle = useCallback(function settle(from: number | null) {
    const el = box.current;
    if (!el) return;
    const was = running.current;
    const played = was?.move.currentTime ?? null;
    running.current = null;
    was?.move.cancel();
    const to = el.offsetHeight;
    // A render that leaves the goal as it was does not slow the move down.
    const same = was !== null && to === rest.current;
    rest.current = to;
    const start = same ? was.from : from;
    if (start === null || start === to || typeof el.animate !== 'function') return;
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return;
    const rows = getComputedStyle(el).gridTemplateRows;
    const move = el.animate(
      {
        height: [`${start}px`, `${to}px`],
        overflow: ['hidden', 'hidden'],
        ...(to > start && { gridTemplateRows: [rows, rows] }),
      },
      // The curve and length of a Reveal growing open.
      { duration: 250, easing: 'cubic-bezier(0.3, 0.7, 0.3, 1)' },
    );
    if (same) move.currentTime = played;
    // What is inside may have changed size on the way: go on to where it ended.
    move.onfinish = () => {
      if (running.current?.move !== move) return;
      running.current = null;
      settle(to);
    };
    running.current = { move, from: start };
  }, []);

  // Any render can change the height: a tick, a preview that arrives, an error.
  useLayoutEffect(() =>
    settle(running.current ? (box.current?.offsetHeight ?? null) : rest.current),
  );

  // A resized window or a fold inside changes the height by itself. That is where the next move starts.
  useLayoutEffect(() => {
    const el = box.current;
    if (!el || typeof ResizeObserver === 'undefined') return;
    const seen = new ResizeObserver(() => {
      if (!running.current) rest.current = el.offsetHeight;
    });
    seen.observe(el);
    return () => seen.disconnect();
  }, []);

  return box;
}
