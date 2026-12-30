import { useLayoutEffect, useRef, useState, type CSSProperties, type ReactNode } from 'react';
import { MousePointer2 } from 'lucide-react';

/** A place in the world, from its middle. */
export type Spot = readonly [x: number, y: number];
export interface Shot {
  at: Spot;
  zoom: number;
  /** Degrees the world leans back, for shots that take in all of it */
  lean?: number;
}

const WIDE = { w: 1120, h: 600 };
const TALL = { w: 420, h: 640 };

/** The screen a clip plays on: a world bigger than the screen, and a camera that moves over it. */
export function Stage({ children }: { children: (tall: boolean) => ReactNode }) {
  const box = useRef<HTMLDivElement>(null);
  const [size, setSize] = useState({ tall: false, fit: 0 });
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    const measure = () => {
      const { clientWidth: w, clientHeight: h } = el;
      const tall = w < h;
      const frame = tall ? TALL : WIDE;
      setSize({ tall, fit: Math.min(w / frame.w, h / frame.h) });
    };
    measure();
    const seen = new ResizeObserver(measure);
    seen.observe(el);
    return () => seen.disconnect();
  }, []);
  return (
    <div ref={box} className="ss-film-stage" dir="ltr" aria-hidden="true">
      <div className="ss-film-stage-fit" style={{ transform: `scale(${size.fit})` }}>
        {children(size.tall)}
      </div>
    </div>
  );
}

export function World({ shot, children }: { shot: Shot; children: ReactNode }) {
  const [x, y] = shot.at;
  return (
    <div
      className="ss-world"
      style={{
        transform: `scale(${shot.zoom}) rotateX(${shot.lean ?? 0}deg) translate(${-x}px, ${-y}px)`,
      }}
    >
      {children}
    </div>
  );
}

/** Stands at a spot; comes in when `on`, and leaves when it no longer is. */
export function Thing({
  at,
  on = true,
  className = '',
  style,
  children,
}: {
  at: Spot;
  on?: boolean;
  className?: string;
  style?: CSSProperties;
  children: ReactNode;
}) {
  return (
    <div className="ss-spot" style={{ transform: `translate(${at[0]}px, ${at[1]}px)` }}>
      <div className={`ss-thing ${on ? 'on' : ''} ${className}`} style={style}>
        {children}
      </div>
    </div>
  );
}

/** The pointer; it presses when `down`. */
export function Hand({ at, on, down }: { at: Spot; on: boolean; down: boolean }) {
  return (
    <div className="ss-spot ss-hand" style={{ transform: `translate(${at[0]}px, ${at[1]}px)` }}>
      <MousePointer2 size={30} className={`${on ? 'on' : ''} ${down ? 'down' : ''}`} />
    </div>
  );
}

/** A line that draws itself; it stays, like the link it stands for. */
export function Line({
  d,
  on,
  delay = 0,
  dash,
}: {
  d: string;
  on: boolean;
  delay?: number;
  /** Fetched again each time, so not a link */
  dash?: boolean;
}) {
  return (
    <svg className={`ss-line ${dash ? 'dash' : ''}`} width="1" height="1">
      <path
        d={d}
        pathLength={dash ? undefined : 1}
        className={on ? 'on' : ''}
        style={{ transitionDelay: on ? `${delay}s` : '0s' }}
      />
    </svg>
  );
}

/** A folder with depth: a back, whatever is inside, and a front that tips open. */
export function BigFolder({ open, name }: { open: boolean; name: string }) {
  return (
    <div className={`ss-bigfolder ${open ? 'open' : ''}`}>
      <span className="back" />
      <span className="paper" />
      <span className="front">
        <b>{name}</b>
      </span>
    </div>
  );
}

/** Something small that flies along a path once, and is gone where it lands. */
export function Flyer({
  path,
  go,
  delay = 0,
  children,
}: {
  path: string;
  go: boolean;
  delay?: number;
  children: ReactNode;
}) {
  return (
    <span
      className={`ss-flyer ${go ? 'go' : ''}`}
      style={{ offsetPath: `path('${path}')`, '--d': `${delay}s` } as CSSProperties}
    >
      {children}
    </span>
  );
}
