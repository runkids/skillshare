import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type KeyboardEvent as ReactKeyboardEvent,
} from 'react';

/** 9500 → 0:10 */
export const clock = (ms: number) => `0:${String(Math.round(ms / 1000)).padStart(2, '0')}`;

/** How far an arrow key goes, in ms */
const JUMP = 1000;

/** Plays a clip once. `cues[i]` is when step i + 1 begins, in ms, and the last cue is the end. */
export function usePlayer(cues: readonly number[]) {
  const end = cues[cues.length - 1];
  const bar = useRef<HTMLInputElement>(null);
  const time = useRef(0);
  const [step, setStep] = useState(0);
  const [playing, setPlaying] = useState(true);
  const [held, setHeld] = useState(false);

  const show = useCallback(
    (now: number) => {
      time.current = Math.min(end, Math.max(0, now));
      // Written past React: this runs on every frame, the steps only a dozen times.
      if (bar.current) {
        bar.current.value = String(time.current);
        bar.current.style.setProperty('--p', `${(time.current / end) * 100}%`);
        bar.current.setAttribute('aria-valuetext', `${clock(time.current)} / ${clock(end)}`);
      }
      setStep(cues.filter((cue) => cue <= time.current).length);
    },
    [cues, end],
  );

  useEffect(() => {
    if (!playing || held) return;
    let last = performance.now();
    let frame = requestAnimationFrame(function tick(now) {
      // A tab in the background gets no frames; the clip goes on from where it was.
      show(time.current + Math.min(100, Math.max(0, now - last)));
      last = now;
      if (time.current >= end) setPlaying(false);
      else frame = requestAnimationFrame(tick);
    });
    return () => cancelAnimationFrame(frame);
  }, [playing, held, show, end]);

  const toggle = useCallback(() => {
    if (time.current >= end) show(0);
    setPlaying((on) => !on);
  }, [show, end]);
  // The clip waits while the bar is held, or it would run away from under the pointer.
  useEffect(() => {
    if (!held) return;
    const release = () => setHeld(false);
    const events = ['pointerup', 'pointercancel', 'blur'];
    events.forEach((name) => window.addEventListener(name, release));
    return () => events.forEach((name) => window.removeEventListener(name, release));
  }, [held]);
  const onKeyDown = (e: ReactKeyboardEvent<HTMLInputElement>) => {
    const ahead = e.currentTarget.matches(':dir(rtl)') ? 'ArrowLeft' : 'ArrowRight';
    const back = ahead === 'ArrowLeft' ? 'ArrowRight' : 'ArrowLeft';
    const way = [ahead, 'ArrowUp'].includes(e.key)
      ? 1
      : [back, 'ArrowDown'].includes(e.key)
        ? -1
        : 0;
    if (!way) return;
    e.preventDefault();
    show(time.current + way * JUMP);
  };
  const over = step >= cues.length;
  return {
    step,
    playing,
    over,
    end,
    toggle,
    /** For the bar, a range input */
    bar: {
      ref: bar,
      onPointerDown: () => setHeld(true),
      onKeyDown,
      onInput: (e: { currentTarget: HTMLInputElement }) => show(Number(e.currentTarget.value)),
    },
  };
}
