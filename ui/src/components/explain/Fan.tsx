import type { CSSProperties, ReactNode } from 'react';
import { Bit } from './Explain';

const after = (on: boolean, s: number) => ({ '--d': `${on ? s : 0}s` }) as CSSProperties;

/** Lines from what is written once to the places it goes, in the 170px height of the tools. */
export function Wires({
  on,
  width,
  runs,
}: {
  on: boolean;
  width: number;
  /** Where each starts and ends, and how many seconds it waits */
  runs: { from: number; to: number; delay: number }[];
}) {
  return (
    <svg className="ss-ex-wires" width={width} viewBox={`0 0 ${width} 170`}>
      {runs.map(({ from, to, delay }) => (
        <path
          key={`${from}-${to}`}
          className={on ? 'on' : ''}
          d={`M0 ${from} C ${width * 0.58} ${from}, ${width * 0.42} ${to}, ${width} ${to}`}
          pathLength={1}
          style={after(on, delay)}
        />
      ))}
    </svg>
  );
}

/** A tool or a project, and what is written into it when the line gets there. */
export function PlaceCard({
  on,
  icon,
  name,
  file,
  before,
  wrote,
  sign = '+',
}: {
  on: boolean;
  icon: ReactNode;
  name: string;
  file?: string;
  /** What it says until then */
  before?: string;
  /** Each with the seconds its line waits */
  wrote: { text: string; delay: number }[];
  /** A plus for what is written there, a check for what is read */
  sign?: '+' | '✓';
}) {
  return (
    <div className="relative">
      <Bit on={on} from="small" delay={wrote[0].delay + 0.52} className="end start" />
      <div className="ss-ex-card file">
        {icon}
        <span className="flex min-w-0 flex-1 flex-col text-[12px]">
          <span className="flex items-center justify-between gap-2">
            <span className="text-[13px] font-semibold text-ink">{name}</span>
            {file && <span className="truncate font-mono text-ink-3">{file}</span>}
          </span>
          <span className="ss-ex-stack">
            {before && (
              <span
                className={`ss-ex-swap-out text-ink-3 ${on ? 'gone' : ''}`}
                style={after(on, wrote[0].delay + 0.5)}
              >
                {before}
              </span>
            )}
            <span className="flex min-w-0 gap-2.5">
              {wrote.map(({ text, delay }) => (
                <Bit key={text} on={on} delay={delay + 0.6} className="min-w-0">
                  <span className="block truncate font-mono font-medium text-ok">
                    {sign} {text}
                  </span>
                </Bit>
              ))}
            </span>
          </span>
        </span>
      </div>
    </div>
  );
}
