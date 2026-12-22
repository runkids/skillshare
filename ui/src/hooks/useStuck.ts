import { useCallback, useState } from 'react';

/**
 * Whether a zero-height marker has scrolled above the viewport, for a toolbar that pins once the
 * content above it leaves view. Attach the returned ref to the marker. A callback ref, so a marker
 * that mounts late (after data loads, or on another tab) is observed too.
 */
export function useStuck() {
  const [stuck, setStuck] = useState(false);
  const ref = useCallback((el: HTMLElement | null) => {
    if (!el || typeof IntersectionObserver === 'undefined') return;
    // Out of view below the fold is not stuck: only a marker above the top counts.
    const io = new IntersectionObserver(([e]) =>
      setStuck(!e.isIntersecting && e.boundingClientRect.top < 0),
    );
    io.observe(el);
    return () => io.disconnect();
  }, []);
  return [ref, stuck] as const;
}
