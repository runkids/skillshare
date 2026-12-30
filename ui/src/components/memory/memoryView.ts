import { ApiError } from '../../api/client';
import type { MemoryBrief, MemoryFinding, MemoryNote } from '../../api/memory';
import type { useT } from '../../i18n';
import { instructionsErrorMessage } from '../instructions/instructionsView';

// Letter by letter, as Go does it. A whole word at once gives other text for "İ" and a final "Σ".
const lower = (text: string) =>
  Array.from(text, (letter) => String.fromCodePoint(letter.toLowerCase().codePointAt(0)!)).join('');

/** A search box's text as the server splits it: lower case, each word once. */
export const searchTerms = (query: string) =>
  Array.from(new Set(lower(query).split(/\s+/).filter(Boolean)));

/** Text cut into runs, the ones that match a term marked. Joined, they give the text back. */
export function markTerms(text: string, terms: string[]): { text: string; hit: boolean }[] {
  if (terms.length === 0) return [{ text, hit: false }];
  // Longest first, so "pnpm" wins over "npm" where both start.
  const pattern = [...terms]
    .sort((a, b) => b.length - a.length)
    .map((term) => term.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
    .join('|');
  // The capture group keeps the matches: they are the odd pieces.
  return text
    .split(new RegExp(`(${pattern})`, 'giu'))
    .map((piece, i) => ({ text: piece, hit: i % 2 === 1 }))
    .filter((run) => run.text);
}

const FINDING_GROUPS: { code: MemoryFinding['code']; tone: 'warn' | 'off' }[] = [
  { code: 'index_error', tone: 'warn' },
  { code: 'unreadable', tone: 'warn' },
  { code: 'broken_link', tone: 'warn' },
  { code: 'archived_link', tone: 'warn' },
  { code: 'replacement', tone: 'warn' },
  { code: 'unindexed', tone: 'off' },
  { code: 'duplicate', tone: 'off' },
  { code: 'large_index', tone: 'off' },
  { code: 'review_due', tone: 'off' },
];

/** Findings by kind, what breaks reading first. A kind this version does not know goes last. */
export function groupFindings(findings: MemoryFinding[]) {
  const known = new Set<string>(FINDING_GROUPS.map((group) => group.code));
  const others = Array.from(new Set(findings.map((f) => f.code))).filter((c) => !known.has(c));
  return [...FINDING_GROUPS, ...others.map((code) => ({ code, tone: 'off' as const }))]
    .map((group) => ({ ...group, findings: findings.filter((f) => f.code === group.code) }))
    .filter((group) => group.findings.length > 0);
}

/** Every unlisted note as one finding: they are all mended by the same edit of INDEX.md. */
export function bundleUnlisted(findings: MemoryFinding[]): MemoryFinding[] {
  const unlisted = findings.filter((f) => f.code === 'unindexed');
  if (unlisted.length < 2) return findings;
  const all = { ...unlisted[0], path: 'INDEX.md', paths: unlisted.map((f) => f.path) };
  return findings.flatMap((f) => (f === unlisted[0] ? [all] : f.code === 'unindexed' ? [] : [f]));
}

export const findingKey = (f: MemoryFinding) =>
  [f.code, f.path, f.target ?? '', f.start ?? ''].join('\0');

/** The findings on screen plus the new ones: a fixed one stays, for its row to close. */
export function mergeFindings(shown: MemoryFinding[], current: MemoryFinding[]) {
  const live = new Map(current.map((f) => [findingKey(f), f]));
  const kept = shown.map((f) => live.get(findingKey(f)) ?? f);
  const seen = new Set(shown.map(findingKey));
  return [...kept, ...current.filter((f) => !seen.has(findingKey(f)))];
}

/** Same rule as the server's. */
export const validHandoffId = (id: string) => /^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$/.test(id);

/** The branch and short commit of a checkout, as far as it has them. */
export const checkoutLabel = (branch = '', commit = '') =>
  [branch, commit.slice(0, 7)].filter(Boolean).join(' @ ');

/** A folder of notes, or a note, in the list. `count` is every note inside a folder. */
export type NoteRow =
  | { folder: string; label: string; depth: number; count: number }
  | { note: MemoryNote; depth: number };

/** Up to this many notes, every folder starts open. */
export const FEW_NOTES = 25;

/** The list of notes: folders first by name, then notes with the latest change on top, because an
 *  agent writes them and what it wrote last is what gets looked for. The index is always first and
 *  replaced and archived notes are kept apart. */
export function noteList(notes: MemoryNote[]) {
  const byName = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' });
  const latest = [...notes].sort(
    (a, b) =>
      (b.modified_at ?? '').localeCompare(a.modified_at ?? '') || byName.compare(a.path, b.path),
  );
  const past = latest.filter((note) => note.path !== 'INDEX.md');
  const live = past.filter((note) => !note.superseded_by && !note.archived);
  const rows = (prefix: string, depth: number): NoteRow[] => {
    const inside = live.filter((note) => note.path.startsWith(prefix));
    const names = inside.map((note) => note.path.slice(prefix.length).split('/'));
    const folders = [...new Set(names.filter((parts) => parts.length > 1).map(([name]) => name))];
    return [
      ...folders.sort(byName.compare).flatMap((label) => {
        const folder = `${prefix}${label}`;
        const count = inside.filter((note) => note.path.startsWith(`${folder}/`)).length;
        return [{ folder, label, depth, count }, ...rows(`${folder}/`, depth + 1)];
      }),
      ...inside.filter((_, i) => names[i].length === 1).map((note) => ({ note, depth })),
    ];
  };
  return {
    index: notes.find((note) => note.path === 'INDEX.md'),
    rows: rows('', 0),
    old: past.filter((note) => note.superseded_by && !note.archived),
    archived: past.filter((note) => note.archived),
  };
}

/** A note's text without the two lines that archive it, as the server cuts them. */
export const withoutArchiveMark = (content: string) =>
  content.replace(
    /^> Archived: \d{4}-\d{2}-\d{2}\r?\n> Reason: [^\r\n]+(?:\r?\n\r?\n|\r?\n?$)/,
    '',
  );

/** Notes that cannot be archived, as the server refuses them. */
export const archiveKept = (path: string) => /^(?:index|learned)\.md$/i.test(path);

/**
 * The notes in a brief without the list of other files it ends with: a tool that needs the
 * notes pasted cannot open them.
 */
export function briefNotes({ text, sections, truncated }: MemoryBrief): string {
  const lines = (truncated ? text.replace(/\n?…$/, '') : text).split('\n');
  for (const section of sections.filter((s) => s.kind === 'index' && s.included).reverse())
    if (lines.at(-1)?.startsWith(`- ${section.path}`)) lines.pop();
  return lines.join('\n');
}

/**
 * The same notes, one part per section, so a view can keep the parts that did not change. If the parts
 * would not add up to `briefNotes`, there is one part with all of it.
 */
export function briefParts(brief: MemoryBrief, notes: string): { key: string; text: string }[] {
  // The server counts characters, and an emoji is one of those but two units of a JavaScript string.
  const chars = Array.from(notes);
  let at = 0;
  const parts = brief.sections
    .filter((s) => s.included && s.kind !== 'index')
    .map((s) => {
      const text = chars.slice(at, at + s.chars).join('');
      at += s.chars + 1;
      return { key: s.key, text };
    });
  return parts.map((p) => p.text).join('\n') === notes ? parts : [{ key: 'all', text: notes }];
}

/** What a refused change to a handoff says: someone else changed it, or it is gone. */
export function handoffErrorMessage(error: unknown, t: ReturnType<typeof useT>): string {
  const code = error instanceof ApiError ? error.code : undefined;
  if (code === 'memory_conflict') return t('memory.handoff.changed');
  if (code === 'memory_not_found') return t('memory.handoff.gone');
  return instructionsErrorMessage(error, t);
}

const RECAP_KINDS = [
  'added',
  'edited',
  'superseded',
  'archived',
  'restored',
  'removed',
  'uncommitted',
  'modified',
];

/** A recap's counts in a fixed order, a kind this version does not know last. */
export const recapKinds = (counts: Record<string, number>) =>
  Object.entries(counts).sort(
    ([a], [b]) =>
      (RECAP_KINDS.indexOf(a) + 1 || RECAP_KINDS.length + 1) -
        (RECAP_KINDS.indexOf(b) + 1 || RECAP_KINDS.length + 1) || a.localeCompare(b),
  );

export function recapGroups(findings: MemoryFinding[]) {
  const groups = groupFindings(bundleUnlisted(findings));
  const hidden = groups.slice(3).reduce((sum, group) => sum + group.findings.length, 0);
  return { groups: groups.slice(0, 3), hidden };
}

// Keep the matching line in view even when a long index excerpt starts
// with unrelated links. A result is already a button, so links stay text.
export function recallExcerpt(text: string, terms: string[]) {
  const lines = text.trim().split(/\r?\n/);
  const match = lines.findIndex((line) => {
    const lower = line.toLowerCase();
    return terms.some((term) => lower.includes(term));
  });
  const start = Math.max(0, Math.min(match - 1, lines.length - 3));
  const visible = lines.slice(start, start + 3).join('\n');
  return (
    visible.replace(/^[-*+] \[([^\]\n]+)\]\(([^)\n]+\.md)\)/gm, '• $1 · $2') +
    (start + 3 < lines.length ? ' …' : '')
  );
}
