import type { ReactNode } from 'react';
import AgentTile from '../AgentTile';
import { Line, Thing, type Spot } from './Stage';

/** A tool, the file it reads, and what is written into that. */
export function ToolFile({
  at,
  on,
  target,
  name,
  file,
  code,
  wrote,
}: {
  at: Spot;
  on: boolean;
  target: string;
  name: string;
  file: string;
  /** What is written is code, not words */
  code?: boolean;
  wrote: { text: string; on: boolean; delay?: number }[];
}) {
  return (
    <Thing at={at} on={on} className="ss-file">
      <div>
        <AgentTile target={target} />
        <b>{name}</b>
        <code>{file}</code>
      </div>
      {wrote.map((line) => (
        <span
          key={line.text}
          className={`ss-wrote ${code ? 'code' : ''} ${line.on ? 'on' : ''}`}
          style={{ transitionDelay: `${line.on ? (line.delay ?? 0) : 0}s` }}
        >
          + {line.text}
        </span>
      ))}
    </Thing>
  );
}

export function Lines({ paths, on }: { paths: string[]; on: boolean }) {
  return paths.map((d, i) => <Line key={d} d={d} on={on} delay={[0.3, 0.15, 0.4][i]} />);
}

/** A conversation with a tool. */
export function Talk({
  at,
  on,
  target,
  name,
  day,
  children,
}: {
  at: Spot;
  on: boolean;
  target: string;
  name: string;
  day: string;
  children: ReactNode;
}) {
  return (
    <Thing at={at} on={on} className="ss-talk">
      <div>
        <AgentTile target={target} />
        <b>{name}</b>
        <small>{day}</small>
      </div>
      {children}
    </Thing>
  );
}
