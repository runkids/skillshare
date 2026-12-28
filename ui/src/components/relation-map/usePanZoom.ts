import {
  useCallback,
  useEffect,
  useEffectEvent,
  useLayoutEffect,
  useRef,
  type FocusEvent,
  type PointerEvent,
} from 'react';
import { MAP, type Focus } from './mapLayout';

const MIN = 0.4;
const MAX = 2.5;
const clamp = (k: number, max = MAX) => Math.max(MIN, Math.min(max, k));
/** Room the buttons and the bar take at the bottom. */
const FOOT = 60;
/** How fast a wheel zoom catches up with its notches, in ms: about two thirds of the way each. */
const EASE = 70;
/** How much a pinch zooms, and the most one event may add: a trackpad sends many, some of them large. */
const PINCH = 0.012;
const PINCH_MAX = 60;
/** Room kept around a card and what reaches it. */
const PAD = 24;

/** A whole notch of a wheel is at least this many pixels; one event of a pinch is far less. */
const NOTCH = 50;

/**
 * Whether a wheel event comes from a mouse wheel, which turns in whole notches. A trackpad scrolls in
 * small steps and reports exactly three times its pixels. Its pinch arrives with Ctrl set and a
 * notch's `wheelDeltaY` whatever the fingers did, so there the pixels decide.
 */
export function isNotched(
  e: { deltaMode: number; deltaX: number; deltaY: number; ctrlKey: boolean; wheelDeltaY?: number },
  dpr = globalThis.devicePixelRatio ?? 1,
) {
  // In lines: a wheel, unless it only goes sideways.
  if (e.deltaMode === 1) return e.deltaY !== 0;
  const { wheelDeltaY = 0 } = e;
  if (e.deltaX || !wheelDeltaY || wheelDeltaY % 120 !== 0 || wheelDeltaY === -3 * e.deltaY)
    return false;
  // A wheel's pixels are its notches over the screen's scale; a pinch's have nothing to do with them.
  const scaled = Math.abs(wheelDeltaY / e.deltaY + 1.2 * dpr) < 0.01;
  return !e.ctrlKey || scaled || Math.abs(e.deltaY) >= NOTCH;
}

/** Safari reports a trackpad pinch with its own event. */
type GestureEvent = MouseEvent & { scale: number };

/**
 * Moves the map. The position goes straight to the layer's transform, so panning and zooming never
 * render the page. `onMove` runs before the map moves, to close what is anchored to it; `onLift`
 * says where the library belongs in the view it goes to. A `focus` is brought into view at a size
 * that can be read.
 */
export function usePanZoom({
  h,
  w: wide = MAP.w,
  least = MIN,
  focus,
  onMove,
  onLift,
}: {
  h: number;
  /** The width of what is drawn; the relation map's own when left out. */
  w?: number;
  /** How small fitting may make it, when that is smaller than a hand may zoom. */
  least?: number;
  focus: Focus | null;
  onMove: () => void;
  onLift: (lift: number) => void;
}) {
  const box = useRef<HTMLElement>(null);
  const world = useRef<HTMLDivElement>(null);
  const percent = useRef<HTMLSpanElement>(null);
  /** What is on screen, and where a zoom is taking it. */
  const view = useRef({ x: 0, y: 0, k: 1 });
  const goal = useRef({ x: 0, y: 0, k: 1 });
  const frame = useRef(0);
  const rest = useRef(0);
  const height = useRef(h);
  const width = useRef(wide);
  /** The whole map is in view and nobody has moved it since. */
  const whole = useRef(true);
  /** The card the view was last brought to. */
  const near = useRef<string | null>(null);
  /** The library stands beside a card instead of at the top. */
  const lifted = useRef(false);
  const size = useRef('');
  /** When a wheel or pinch last moved the map. */
  const wheeled = useRef(0);
  /** Where the map was on screen before the box changed size on purpose. */
  const before = useRef<DOMRect | null>(null);
  const drag = useRef<{ px: number; py: number; x: number; y: number; moved: boolean } | null>(
    null,
  );

  const draw = useCallback((glide: boolean) => {
    const el = world.current;
    if (!el) return;
    const { x, y, k } = view.current;
    el.classList.toggle('glide', glide);
    el.style.willChange = 'transform';
    el.style.transform = `translate(${x}px, ${y}px) scale(${k})`;
    if (percent.current) percent.current.textContent = `${Math.round(k * 100)}%`;
    // Drop the layer once the map rests, so text is drawn sharp at the new size.
    clearTimeout(rest.current);
    rest.current = window.setTimeout(() => {
      el.style.willChange = 'auto';
    }, 300);
  }, []);
  /** Draws once per frame, however many events land in it, until the view reaches its goal. */
  const later = useCallback(() => {
    if (frame.current) return;
    let last = 0;
    const step = (now: number) => {
      const from = view.current;
      const to = goal.current;
      const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
      const part = still ? 1 : 1 - Math.exp(-(last ? now - last : 16) / EASE);
      last = now;
      const near =
        Math.abs(to.k / from.k - 1) < 0.001 && Math.hypot(to.x - from.x, to.y - from.y) < 0.3;
      // One share for all three keeps the point under the pointer where it is.
      view.current = near
        ? to
        : {
            x: from.x + (to.x - from.x) * part,
            y: from.y + (to.y - from.y) * part,
            k: from.k + (to.k - from.k) * part,
          };
      draw(false);
      frame.current = view.current === to ? 0 : requestAnimationFrame(step);
    };
    frame.current = requestAnimationFrame(step);
  }, [draw]);
  /** Goes there at once, or with a glide. */
  const go = useCallback(
    (to: typeof view.current, glide: boolean) => {
      cancelAnimationFrame(frame.current);
      frame.current = 0;
      view.current = goal.current = to;
      draw(glide);
    },
    [draw],
  );

  /** Starts from where the map was on screen, when the box changed size on purpose. */
  const carry = useCallback(
    (el: HTMLElement) => {
      if (!before.current) return false;
      const now = el.getBoundingClientRect();
      const { x, y, k } = view.current;
      view.current = {
        k,
        x: x + before.current.left - now.left,
        y: y + before.current.top - now.top,
      };
      before.current = null;
      draw(false);
      el.getBoundingClientRect();
      return true;
    },
    [draw],
  );
  const fit = useCallback(
    (glide: boolean) => {
      const el = box.current;
      if (!el?.clientWidth) return;
      const { clientWidth: w, clientHeight: tall } = el;
      const k = Math.max(
        least,
        Math.min(1.3, (w - 64) / width.current, (tall - FOOT - 44) / height.current),
      );
      const carried = carry(el);
      whole.current = true;
      go(
        {
          k,
          x: Math.round((w - width.current * k) / 2),
          y: Math.round(Math.max(16, (tall - FOOT - height.current * k) / 2)),
        },
        glide || carried,
      );
    },
    [carry, go, least],
  );
  /** Brings a card and what reaches it into view, large enough to read and small enough to see whole. */
  const bring = useCallback(
    ({ top, bottom, middle }: Focus, resized: boolean) => {
      const el = box.current;
      if (!el?.clientWidth) return;
      const { clientWidth: w, clientHeight: tall } = el;
      const foot = tall - FOOT - PAD;
      const most = clamp(Math.min((w - 2 * PAD) / width.current, (foot - PAD) / (bottom - top)));
      const read = Math.min(most, 1);
      const carried = carry(el);
      const was = resized ? view.current : goal.current;
      const k = resized ? read : Math.min(most, Math.max(was.k, read));
      // The card stays under the pointer, as far as the rest then fits.
      const right = MAP.dest.x + MAP.dest.w;
      const x = was.x + right * (was.k - k);
      const y = was.y + middle * (was.k - k);
      whole.current = false;
      go(
        {
          k,
          x: Math.round(Math.min(w - PAD - right * k, Math.max(PAD, x))),
          y: Math.round(Math.min(foot - bottom * k, Math.max(PAD - top * k, y))),
        },
        !resized || carried,
      );
    },
    [carry, go],
  );
  /** The box changed size, or the map did, or another card was picked. */
  const settle = useEffectEvent((resized: boolean) => {
    const el = box.current;
    const grown = height.current !== h || width.current !== wide;
    height.current = h;
    width.current = wide;
    // Hidden behind the other tab: look again when it shows.
    if (!el?.clientWidth) {
      if (grown) size.current = '';
      return;
    }
    // The first size is still on its way.
    if (!size.current) return;
    const another = focus && near.current !== focus.id;
    near.current = focus?.id ?? null;
    // Once all of the map was asked for, it stays that way until another card is picked.
    if (focus && (another || !whole.current)) {
      onLift(focus.lift);
      lifted.current = focus.lift > 0;
      bring(focus, resized);
    } else if (resized || (grown && (whole.current || lifted.current))) {
      onLift(0);
      lifted.current = false;
      fit(!resized);
    }
  });
  const focused = focus?.id;
  // Before the paint, so the library and the view set off together.
  useLayoutEffect(() => settle(false), [focused, h, wide]);

  /**
   * Zooms by `f` and keeps the point under (cx, cy) where it is; the middle when none is given. A
   * pinch is `direct`: the map stays under the fingers instead of catching up with them.
   */
  const zoom = useCallback(
    (f: number, at?: [number, number], direct = false) => {
      const el = box.current;
      if (!el) return;
      const [cx, cy] = at ?? [el.clientWidth / 2, el.clientHeight / 2];
      const { x, y, k: was } = goal.current;
      // A view fitted below the smallest a hand may zoom to stays as small until it is zoomed in.
      const k = Math.max(Math.min(MIN, was), Math.min(MAX, was * f));
      whole.current = false;
      const to = { k, x: cx - ((cx - x) * k) / was, y: cy - ((cy - y) * k) / was };
      if (!at) return go(to, true);
      goal.current = to;
      if (direct) view.current = to;
      later();
    },
    [go, later],
  );

  const moving = useEffectEvent(onMove);
  useEffect(() => {
    const el = box.current;
    if (!el) return;
    const spot = (e: MouseEvent): [number, number] => {
      const r = el.getBoundingClientRect();
      return [e.clientX - r.left, e.clientY - r.top];
    };
    let last = 0;
    let notched = false;
    let pinch = 1;
    const onWheel = (e: WheelEvent & { wheelDeltaY?: number }) => {
      if ((e.target as Element).closest('[data-still]')) return;
      e.preventDefault();
      // Decide once per gesture.
      if (e.timeStamp - last > 200) notched = isNotched(e);
      last = e.timeStamp;
      wheeled.current = performance.now();
      moving();
      if (e.ctrlKey || e.metaKey || notched) {
        const pinched = Math.max(-PINCH_MAX, Math.min(PINCH_MAX, e.deltaY));
        zoom(
          notched ? (e.deltaY > 0 ? 1 / 1.12 : 1.12) : Math.exp(-pinched * PINCH),
          spot(e),
          !notched,
        );
        return;
      }
      whole.current = false;
      // Panning follows the fingers as they go; the system already adds its own momentum.
      for (const at of [view, goal])
        at.current = { ...at.current, x: at.current.x - e.deltaX, y: at.current.y - e.deltaY };
      later();
    };
    const onPinchStart = (e: Event) => {
      e.preventDefault();
      pinch = 1;
    };
    const onPinch = (e: Event) => {
      const { scale } = e as GestureEvent;
      e.preventDefault();
      wheeled.current = performance.now();
      moving();
      zoom(scale / pinch, spot(e as GestureEvent), true);
      pinch = scale;
    };
    el.addEventListener('wheel', onWheel, { passive: false });
    el.addEventListener('gesturestart', onPinchStart, { passive: false });
    el.addEventListener('gesturechange', onPinch, { passive: false });
    const watch = new ResizeObserver(() => {
      // Hidden behind the other tab: keep the view for when it shows again.
      if (!el.clientWidth) return;
      const now = `${el.clientWidth}x${el.clientHeight}`;
      if (now === size.current) return;
      size.current = now;
      moving();
      settle(true);
    });
    watch.observe(el);
    return () => {
      el.removeEventListener('wheel', onWheel);
      el.removeEventListener('gesturestart', onPinchStart);
      el.removeEventListener('gesturechange', onPinch);
      watch.disconnect();
      cancelAnimationFrame(frame.current);
      frame.current = 0;
      clearTimeout(rest.current);
    };
  }, [later, zoom]);

  /** Moves the map as far as it takes to show a card the keyboard went to. */
  const reveal = (e: FocusEvent<HTMLElement>) => {
    const el = box.current;
    const map = world.current;
    if (!el || !map?.contains(e.target) || !e.target.matches(':focus-visible')) return;
    // Where the card ends up: the map may still be gliding to the card before this one.
    const r = e.target.getBoundingClientRect();
    const m = map.getBoundingClientRect();
    const { x, y, k } = view.current;
    const drawn = m.width / map.offsetWidth || k;
    const left = x + ((r.left - m.left) / drawn) * k;
    const top = y + ((r.top - m.top) / drawn) * k;
    const right = left + (r.width / drawn) * k;
    const bottom = top + (r.height / drawn) * k;
    const dx = Math.max(0, PAD - left) + Math.min(0, el.clientWidth - PAD - right);
    const dy = Math.max(0, PAD - top) + Math.min(0, el.clientHeight - FOOT - PAD - bottom);
    if (!dx && !dy) return;
    onMove();
    whole.current = false;
    go({ k, x: x + dx, y: y + dy }, true);
  };

  const onPointerDown = (e: PointerEvent<HTMLElement>) => {
    if (e.button || (e.target as Element).closest('button, a, [data-still]')) return;
    // A zoom still under way stops where it is.
    goal.current = view.current;
    drag.current = {
      px: e.clientX,
      py: e.clientY,
      x: view.current.x,
      y: view.current.y,
      moved: false,
    };
    e.currentTarget.setPointerCapture(e.pointerId);
    e.currentTarget.classList.add('dragging');
    onMove();
  };
  const onPointerMove = (e: PointerEvent<HTMLElement>) => {
    const from = drag.current;
    if (!from) return;
    const dx = e.clientX - from.px;
    const dy = e.clientY - from.py;
    if (Math.abs(dx) + Math.abs(dy) > 4) from.moved = true;
    if (!from.moved) return;
    whole.current = false;
    view.current = goal.current = { ...view.current, x: from.x + dx, y: from.y + dy };
    later();
  };
  /** Ends a drag; true when the pointer only pressed the empty map. */
  const endDrag = (e: PointerEvent<HTMLElement>) => {
    const from = drag.current;
    drag.current = null;
    e.currentTarget.classList.remove('dragging');
    return !!from && !from.moved;
  };

  return {
    /** False while a wheel or pinch moves the map: the cards then pass under a pointer that stays put. */
    still: () => performance.now() - wheeled.current > 250,
    box,
    world,
    percent,
    onPointerDown,
    onPointerMove,
    endDrag,
    reveal,
    fit: () => {
      onLift(0);
      lifted.current = false;
      fit(true);
    },
    zoomIn: () => zoom(1.2),
    zoomOut: () => zoom(1 / 1.2),
    /** Call before the box changes size on purpose, so the map glides from where it was. */
    hold: () => {
      before.current = box.current?.getBoundingClientRect() ?? null;
    },
    /** A point of the map, in the box's own pixels. */
    toBox: (x: number, y: number) => ({
      x: view.current.x + x * view.current.k,
      y: view.current.y + y * view.current.k,
      w: box.current?.clientWidth ?? 0,
      h: box.current?.clientHeight ?? 0,
    }),
  };
}
