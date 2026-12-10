import { useCallback, useState } from 'react';

/**
 * A callback ref and one size of the element it is attached to, kept current as the element
 * resizes or remounts. `step` rounds the size down so a window drag re-renders once per step.
 * 0 until measured, and where ResizeObserver is missing (jsdom).
 */
export function useMeasure<T extends HTMLElement>(side: 'clientWidth' | 'offsetHeight', step = 1) {
  const [size, setSize] = useState(0);
  const ref = useCallback(
    (el: T | null) => {
      if (!el || typeof ResizeObserver === 'undefined') return;
      const ro = new ResizeObserver(() => setSize(Math.floor(el[side] / step) * step));
      ro.observe(el);
      return () => ro.disconnect();
    },
    [side, step],
  );
  return [ref, size] as const;
}
