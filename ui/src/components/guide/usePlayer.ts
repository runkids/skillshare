import { useCallback, useEffect, useRef, useState } from 'react';

/** Plays a clip once. `cues[i]` is when step i + 1 begins, in ms, and the last cue is the end. */
export function usePlayer(cues: readonly number[]) {
  const end = cues[cues.length - 1];
  const bar = useRef<HTMLInputElement>(null);
  const time = useRef(0);
  const [step, setStep] = useState(0);
  const [playing, setPlaying] = useState(true);

  const show = useCallback(
    (now: number) => {
      time.current = Math.min(end, Math.max(0, now));
      // Written past React: this runs on every frame, the steps only a dozen times.
      if (bar.current) {
        bar.current.value = String(time.current);
        bar.current.style.setProperty('--p', `${(time.current / end) * 100}%`);
      }
      setStep(cues.filter((cue) => cue <= time.current).length);
    },
    [cues, end],
  );

  useEffect(() => {
    if (!playing) return;
    let last = performance.now();
    let frame = requestAnimationFrame(function tick(now) {
      // A tab in the background gets no frames; the clip goes on from where it was.
      show(time.current + Math.min(100, Math.max(0, now - last)));
      last = now;
      if (time.current >= end) setPlaying(false);
      else frame = requestAnimationFrame(tick);
    });
    return () => cancelAnimationFrame(frame);
  }, [playing, show, end]);

  const toggle = useCallback(() => {
    if (time.current >= end) show(0);
    setPlaying((on) => !on);
  }, [show, end]);
  const over = step >= cues.length;
  return { step, playing, over, bar, end, seek: show, toggle };
}
