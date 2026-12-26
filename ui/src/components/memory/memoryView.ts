import type { MemoryFinding, MemoryNote } from '../../api/memory';

export function updatedNotes(notes: MemoryNote[]) {
  return notes
    .filter((note) => !note.invalid && !note.starter)
    .sort(
      (a, b) =>
        (Date.parse(b.modified_at ?? '') || 0) - (Date.parse(a.modified_at ?? '') || 0) ||
        a.path.localeCompare(b.path),
    );
}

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
  { code: 'replacement', tone: 'warn' },
  { code: 'unindexed', tone: 'off' },
  { code: 'duplicate', tone: 'off' },
  { code: 'large_index', tone: 'off' },
];

/** Findings by kind, what breaks reading first. A kind this version does not know goes last. */
export function groupFindings(findings: MemoryFinding[]) {
  const known = new Set<string>(FINDING_GROUPS.map((group) => group.code));
  const others = Array.from(new Set(findings.map((f) => f.code))).filter((c) => !known.has(c));
  return [...FINDING_GROUPS, ...others.map((code) => ({ code, tone: 'off' as const }))]
    .map((group) => ({ ...group, findings: findings.filter((f) => f.code === group.code) }))
    .filter((group) => group.findings.length > 0);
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

/** One line on what a handoff is about: the first under its Goal heading, else its first text. */
export function handoffGoal(content: string): string {
  const lines = content.split(/\r?\n/).map((line) => line.trim());
  const goal = lines.findIndex((line) => /^#{1,6}\s+goal\s*#*$/i.test(line));
  const text = (from: number) => {
    for (const line of lines.slice(from)) {
      if (from > 0 && line.startsWith('#')) return '';
      if (line && !line.startsWith('#')) return line.replace(/^(?:[-*+]|\d+\.)\s+/, '');
    }
    return '';
  };
  return (goal >= 0 && text(goal + 1)) || text(0);
}

/** Same rule as the server's. */
export const validHandoffId = (id: string) => /^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$/.test(id);

const MAX_OWNER_BYTES = 128;
export const ownerTooLong = (owner: string) =>
  new TextEncoder().encode(owner.trim()).length > MAX_OWNER_BYTES;

/** What the server counts a brief in: code points, so an emoji is one. */
export const charCount = (text: string) => Array.from(text).length;

/** A character limit the server takes, or null. */
export function parseBudget(text: string): number | null {
  const n = /^\d+$/.test(text.trim()) ? Number(text) : 0;
  return n >= 1 && n <= 20000 ? n : null;
}

/** The branch and short commit of a checkout, as far as it has them. */
export const checkoutLabel = (branch = '', commit = '') =>
  [branch, commit.slice(0, 7)].filter(Boolean).join(' @ ');
