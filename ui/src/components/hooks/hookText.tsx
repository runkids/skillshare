/** Words and pictures the composer's form and preview share. */
import { Fragment, type ReactNode } from 'react';
import { FilePen, FileText, SquareTerminal } from 'lucide-react';
import { TOOLS } from './hookMoments';
import type { Tool } from './hookMoments';
import { COL_MOMENT, COLS } from './hookMoments';
import type { Col } from './hookMoments';
import { momentKey } from './hookTimeline';
import { badMatcher } from './hookDraft';
import type { Draft } from './hookDraft';

type T = (key: string, params?: Record<string, string | number>) => string;

export const TOOL_ICON = { read: FileText, edit: FilePen, run: SquareTerminal };

/** A whole translated sentence with elements set into its `{placeholders}`. */
export const rich = (text: string, parts: Record<string, ReactNode>) =>
  text.split(/(\{\w+\})/).map((piece, i) => {
    const key = piece.slice(1, -1);
    return (
      <Fragment key={i}>{piece.startsWith('{') && key in parts ? parts[key] : piece}</Fragment>
    );
  });

export const momentName = (t: T, slot: string) =>
  (COLS as readonly string[]).includes(slot)
    ? t(momentKey(COL_MOMENT[slot as Col]))
    : t(`hooks.compose.git.${slot}`);

/** When a picked moment happens, as part of the sentence about the hook. */
export const phrase = (t: T, slot: string, d: Pick<Draft, 'tools' | 'raw'>) => {
  if (slot !== 'pre' && slot !== 'post') return t(`hooks.compose.phrase.${slot}`);
  // A pattern still being typed may not be one yet.
  if (d.raw) return t(`hooks.compose.phrase.${slot}`, { what: badMatcher(d.raw) ? '…' : d.raw });
  if (d.tools.length === TOOLS.length) return t(`hooks.compose.phrase.${slot}Any`);
  const what = d.tools.map((tool: Tool) => t(`hooks.compose.what.${tool}`));
  return t(`hooks.compose.phrase.${slot}`, { what: what.join(t('hooks.compose.or')) });
};

/** The command as people read it: its first line, without the part that hides its output. */
export const brief = (command: string) =>
  command
    .trim()
    .split('\n')[0]
    .replace(/\s*>\s*\/dev\/null$/, '');
