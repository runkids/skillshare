import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from 'react';

const first = () => 0;
const CALM = '(prefers-reduced-motion: reduce)';
const isCalm = () => window.matchMedia?.(CALM).matches ?? false;
const watchCalm = (changed: () => void) => {
  const media = window.matchMedia?.(CALM);
  media?.addEventListener?.('change', changed);
  return () => media?.removeEventListener?.('change', changed);
};
/** Half of a picture, or this much of one that a short window can never show half of */
const ENOUGH = 120;
const LOOKS = Array.from({ length: 11 }, (_, i) => i / 20);

/**
 * Plays a picture once, step by step, and rests on the last step. It starts when the picture comes
 * into view, and again when `scene` changes or on `replay`. With reduced motion it only rests.
 *
 * `waits[i]` is how long step i + 1 lasts, in ms; keep the array itself the same between renders.
 * With `still` it does not play on its own at first, for a picture on a page people come back to.
 * `from` names the step a changed scene starts again from, given the scene before it and the new one.
 */
export function useSteps(
  waits: readonly number[],
  scene = '',
  from: (before: string, now: string) => number = first,
  still = false,
) {
  const box = useRef<HTMLDivElement>(null);
  const calm = useSyncExternalStore(watchCalm, isCalm);
  const [seen, setSeen] = useState(() => typeof IntersectionObserver !== 'function');
  const [play, setPlay] = useState({ scene, run: 0, start: 0, step: still ? waits.length : 0 });
  if (play.scene !== scene) {
    const start = from(play.scene, scene);
    setPlay({ scene, run: play.run + 1, start, step: start });
  }

  useEffect(() => {
    if (seen || !box.current) return;
    const watch = new IntersectionObserver(
      (entries) =>
        entries.some((e) => e.intersectionRatio >= 0.5 || e.intersectionRect.height >= ENOUGH) &&
        setSeen(true),
      { threshold: LOOKS },
    );
    watch.observe(box.current);
    return () => watch.disconnect();
  }, [seen]);

  useEffect(() => {
    if (calm || !seen || (still && play.run === 0)) return;
    let at = play.run === 0 ? 350 : 260;
    const timers = waits.slice(play.start).map((wait, i) => {
      const timer = setTimeout(() => setPlay((now) => ({ ...now, step: play.start + i + 1 })), at);
      at += wait;
      return timer;
    });
    return () => timers.forEach(clearTimeout);
  }, [waits, play.run, play.start, seen, calm, still]);

  const replay = useCallback(() => {
    // Asked for, so it plays even in a window too short to show enough of it.
    setSeen(true);
    setPlay((now) => ({ ...now, run: now.run + 1, start: 0, step: 0 }));
  }, []);
  return { box, step: calm ? waits.length : play.step, replay };
}
