import { useEffect, useRef, useState } from 'react';
import { useStepMotion } from '../../hooks/useStepMotion';

// As long as a slow double click takes.
const DOUBLE_CLICK_MS = 500;

/** The step a dialog shows, and the way its content slides in after a change. */
export function useDialogStep<T extends string>(first: T) {
  const [step, setStep] = useState(first);
  const { slide, motion } = useStepMotion();
  const body = useRef<HTMLDivElement>(null);
  const movedAt = useRef(-Infinity);
  // The button that changed the step goes with it: keep the focus inside the dialog.
  useEffect(() => {
    if (document.activeElement === document.body) body.current?.focus();
  }, [step]);
  return {
    step,
    go: (next: T, way: 'fwd' | 'back') => {
      movedAt.current = performance.now();
      setStep(next);
      slide(way);
    },
    /** Runs what a step confirms, unless the press is the second half of a double click that opened
     *  the step: the confirming button sits where the last one was, and nobody has read it yet. */
    confirm: (action: () => void) => {
      if (performance.now() - movedAt.current >= DOUBLE_CLICK_MS) action();
    },
    /** For the element that holds the step's content. */
    body: {
      key: step,
      props: {
        ref: body,
        tabIndex: -1,
        className: `flex flex-col gap-4 outline-none ${motion.className}`,
        onAnimationEnd: motion.onAnimationEnd,
      },
    },
  };
}
