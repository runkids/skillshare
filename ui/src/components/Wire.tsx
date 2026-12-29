import { useId } from 'react';
import type { CSSProperties } from 'react';

interface Props {
  d: string;
  x0: number;
  x1: number;
  /** Of the picture, whose edges the line is uncovered from. */
  width: number;
  tone: 'ok' | 'warn' | 'none';
  /** The end it is drawn from. */
  start?: 'left' | 'right';
  /** Seconds before it is drawn. */
  at?: number;
  className?: string;
  /** Less than 1 while an end of it scrolls out of sight. */
  opacity?: number;
  /** Runs a light along it: `on` for as long as it is shown, `twice` to rest after that. */
  light?: 'on' | 'twice';
  lightAt?: number;
  /** How far into its cycle the light starts, from `lightLags`. */
  lag?: number;
  onLightEnd?: () => void;
}

/** One line of a relation picture, in its pixels, with the light that shows which way it goes. */
export default function Wire({
  d,
  x0,
  x1,
  width,
  tone,
  start = 'left',
  at = 0,
  className = '',
  opacity,
  light,
  lightAt = 0,
  lag = 0,
  onLightEnd,
}: Props) {
  // useId holds colons, which url(#…) would not match.
  const id = `wire-${useId().replace(/:/g, '')}`;
  const lit = /\blit\b/.test(className);
  // The style too, so a line follows its boxes: only the CSS property can have a transition.
  const path = { d, style: { d: `path("${d}")` } as CSSProperties };
  const vars: Record<string, string> = {
    '--at': `${at}s`,
    '--light-at': `${lightAt}s`,
    '--lag': `${lag}px`,
    [start === 'left' ? '--hide-r' : '--hide-l']: `${start === 'left' ? width - x0 : x1}px`,
  };
  return (
    <svg
      aria-hidden="true"
      className={`ss-wire ${tone} ${className}`}
      style={{ ...vars, opacity } as CSSProperties}
    >
      {tone === 'ok' && !lit && (
        <defs>
          <linearGradient id={id} gradientUnits="userSpaceOnUse" x1={x0} y1="0" x2={x1} y2="0">
            <stop offset="0" style={{ stopColor: 'var(--wire)' }} />
            <stop offset="1" style={{ stopColor: 'var(--wire-end)' }} />
          </linearGradient>
        </defs>
      )}
      <path {...path} stroke={tone === 'ok' && !lit ? `url(#${id})` : undefined} />
      {light && tone === 'ok' && (
        <g
          className={`ss-light ${light === 'twice' ? 'twice' : ''}`}
          onAnimationEnd={(e) => e.target === e.currentTarget && onLightEnd?.()}
        >
          <path {...path} />
          <path {...path} />
          <path {...path} />
        </g>
      )}
    </svg>
  );
}
