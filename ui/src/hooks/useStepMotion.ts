import { useState } from 'react';
import type { AnimationEvent } from 'react';

/** The slide-in of a dialog's content as it moves between steps. */
export function useStepMotion() {
  // Which way the content just moved, until its slide-in has played.
  const [dir, setDir] = useState<'fwd' | 'back' | null>(null);
  return {
    slide: setDir,
    /** For each part keyed by its step: the class, and the handler that clears it so a later change does not slide too. */
    motion: {
      className: dir === 'fwd' ? 'animate-step-fwd' : dir === 'back' ? 'animate-step-back' : '',
      // A child's own animation (a dropdown, a spinner) bubbles up here; only the slide-in counts.
      onAnimationEnd: (e: AnimationEvent<HTMLElement>) => {
        if (e.target === e.currentTarget) setDir(null);
      },
    },
  };
}
