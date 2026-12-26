import { useRef } from 'react';

// As long as a slow double click takes.
const DOUBLE_CLICK_MS = 500;

/** Tells the second half of a double click from a press on what a button does now. Call `moved` when
 *  the button changes what it acts on; right after that, `confirm` runs nothing. */
export function useSecondPress() {
  const movedAt = useRef(-Infinity);
  return {
    moved: () => {
      movedAt.current = performance.now();
    },
    confirm: (action: () => void) => {
      if (performance.now() - movedAt.current >= DOUBLE_CLICK_MS) action();
    },
  };
}
