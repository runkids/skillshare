import { ApiError } from '../../api/client';
import type {
  MemoryBrief,
  MemoryFinding,
  MemoryIndex,
  MemoryNote,
  MemoryRecap,
} from '../../api/memory';
import { isolatedPath, withoutIsolates, type useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import { isCurrent } from './noteProperties';

/** Whether notes can be added to the index: there is one, and it needs no other repair first. */
export const takesLinks = (index: MemoryIndex | undefined, notes: MemoryNote[]) =>
  !!index?.version &&
  !index.conflict &&
  !notes.some((note) => note.sensitive && note.path === index.path);

const total = (counts: Record<string, number>) =>
  Object.values(counts).reduce((sum, count) => sum + count, 0);

/** The notes a search passes over: those that seem to hold a credential, which no switch adds, and the rest. */
export function skippedNotes({ sensitive = 0, ...others }: Record<string, number> = {}) {
  return { sensitive, inactive: total(others) };
}

/** How many notes hold every word and are left out, by the switch that adds them. */
export function leftOut(counts: Record<string, number> = {}) {
  const { archived = 0, superseded = 0, sensitive: _, ...others } = counts;
  const inactive = total(others);
  return { archived, superseded, inactive, all: archived + superseded + inactive };
}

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

/** What the server calls a note whose path seems to hold a credential. It cannot be opened from here. */
export const HIDDEN_PATH = '[hidden]';

const FINDING_GROUPS: { code: MemoryFinding['code']; tone: 'warn' | 'off' }[] = [
  { code: 'sensitive_note', tone: 'warn' },
  { code: 'suspicious_note', tone: 'warn' },
  { code: 'index_conflict', tone: 'warn' },
  { code: 'index_error', tone: 'warn' },
  { code: 'unreadable', tone: 'warn' },
  { code: 'broken_link', tone: 'warn' },
  { code: 'source_missing', tone: 'warn' },
  { code: 'archived_link', tone: 'warn' },
  { code: 'replacement', tone: 'warn' },
  { code: 'legacy_replacement', tone: 'warn' },
  { code: 'metadata', tone: 'warn' },
  { code: 'unindexed', tone: 'off' },
  { code: 'duplicate', tone: 'off' },
  { code: 'large_index', tone: 'off' },
  { code: 'source_changed', tone: 'off' },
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

/** Every unlisted note as one finding: they are all mended by the same edit of the index. Notes
 *  whose names are kept back cannot be told apart, so they are one too. */
export function bundleUnlisted(all: MemoryFinding[]): MemoryFinding[] {
  const nameless = all.find((f) => f.path === HIDDEN_PATH);
  const findings = all.filter((f) => f.path !== HIDDEN_PATH || f === nameless);
  const unlisted = findings.filter((f) => f.code === 'unindexed');
  if (unlisted.length < 2) return findings;
  const bundle = {
    ...unlisted[0],
    path: unlisted[0].target ?? '',
    paths: unlisted.map((f) => f.path),
  };
  return findings.flatMap((f) =>
    f === unlisted[0] ? [bundle] : f.code === 'unindexed' ? [] : [f],
  );
}

export const findingKey = (f: MemoryFinding) =>
  [f.code, f.path, f.target ?? '', f.start ?? ''].join('\0');

/** A finding about a project file the note names. Nothing fixes it but the reader. */
export const isSourceFinding = (f: MemoryFinding) =>
  f.code === 'source_changed' || f.code === 'source_missing';

/** The line of a note that names the source of such a finding, if it is still where it was found. */
export function watchLine(content: string, f: MemoryFinding) {
  const line = f.start ? content.split('\n')[f.start - 1] : undefined;
  // The value of the key, or one item under it, quotes and blanks around it aside. A line that now
  // names another file, or a heading of the same one, is another source.
  const named = line
    ?.match(/^(?:x-skillshare-watch:|\s*-)\s+(.*?)\s*$/)?.[1]
    .replace(/^(["'])(.*)\1$/, '$2');
  return named && named === f.target ? f.start : undefined;
}

/** What an edit is opened for: a finding, and the change a fix would make if there is one. */
export interface EditReason {
  finding?: MemoryFinding;
  change?: { path: string; before: string; after: string };
}

/**
 * The line, counted from 1, where an edit of `path` should start, given the note as it reads now.
 * Only a line known to be in this note as it is: the first one a fix would change, the one that
 * names a watched source, or an old replacement mark. A suspicious line is the exception: its text
 * is never sent, so the line it was found at has to do. Anything else has no line.
 */
export function editLine(content: string, path: string, { finding, change }: EditReason) {
  if (change?.path === path) {
    if (change.before !== content || change.before === change.after) return undefined;
    const before = change.before.split('\n');
    const after = change.after.split('\n');
    const first = before.findIndex((line, i) => line !== after[i]);
    // Lines only added at the end start after the last one there is.
    return first < 0 ? before.length : first + 1;
  }
  if (finding?.path !== path) return undefined;
  if (finding.code === 'legacy_replacement') {
    const line = finding.start ? content.split('\n')[finding.start - 1] : undefined;
    return line && /^\s*>\s*superseded by\b/i.test(line) ? finding.start : undefined;
  }
  if (finding.code === 'suspicious_note')
    return finding.start && content.split('\n')[finding.start - 1] ? finding.start : undefined;
  return isSourceFinding(finding) ? watchLine(content, finding) : undefined;
}

/** The findings on screen plus the new ones: a fixed one stays, for its row to close. One about an
 *  index goes once that folder has two: it is no longer checked, not fixed. */
export function mergeFindings(shown: MemoryFinding[], current: MemoryFinding[]) {
  const live = new Map(current.map((f) => [findingKey(f), f]));
  const twice = new Set(current.flatMap((f) => (f.code === 'index_conflict' ? f.paths : [])));
  const kept = shown
    .map((f) => live.get(findingKey(f)) ?? f)
    .filter(
      (f) => live.has(findingKey(f)) || ![...f.paths, f.target ?? ''].some((at) => twice.has(at)),
    );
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
  | { note: MemoryNote; depth: number; index?: boolean };

/** Up to this many notes, every folder starts open. */
export const FEW_NOTES = 25;

/** The list of notes: folders first by name, then notes with the latest change on top, because an
 *  agent writes them and what it wrote last is what gets looked for. The index at `indexPath` is always
 *  first, one of `folders` leads its own folder, and replaced and archived notes are kept apart. */
export function noteList(notes: MemoryNote[], indexPath = '', folders: string[] = []) {
  const indexes = new Set(folders);
  const byName = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' });
  const latest = [...notes].sort(
    (a, b) =>
      (b.modified_at ?? '').localeCompare(a.modified_at ?? '') || byName.compare(a.path, b.path),
  );
  const past = latest.filter((note) => note.path !== indexPath);
  const live = past.filter((note) => !note.superseded_by && !note.archived);
  const rows = (prefix: string, depth: number): NoteRow[] => {
    const inside = live.filter((note) => note.path.startsWith(prefix));
    const names = inside.map((note) => note.path.slice(prefix.length).split('/'));
    const subs = [...new Set(names.filter((parts) => parts.length > 1).map(([name]) => name))];
    const here = inside.filter((_, i) => names[i].length === 1);
    return [
      ...here
        .filter((note) => indexes.has(note.path))
        .map((note) => ({ note, depth, index: true })),
      ...subs.sort(byName.compare).flatMap((label) => {
        const folder = `${prefix}${label}`;
        const count = inside.filter((note) => note.path.startsWith(`${folder}/`)).length;
        return [{ folder, label, depth, count }, ...rows(`${folder}/`, depth + 1)];
      }),
      ...here.filter((note) => !indexes.has(note.path)).map((note) => ({ note, depth })),
    ];
  };
  return {
    index: notes.find((note) => note.path === indexPath),
    rows: rows('', 0),
    old: past.filter((note) => note.superseded_by && !note.archived),
    archived: past.filter((note) => note.archived),
  };
}

/** An index goes by its file name, in both spellings: two in one folder have to be told apart. */
export const titleOf = (note: MemoryNote) =>
  /^index\.md$/i.test(note.path) ? note.path : note.title || note.path;

/** The page already shows the title, so the note's own first heading is not drawn again. */
export function withoutTitle(content: string, title: string) {
  // The frontmatter above it is shown as a table.
  const head = /^\uFEFF?---\r?\n(?:[^\n]*\n)*?---\r?\n\s*/.exec(content)?.[0] ?? '';
  const [first, ...rest] = content.slice(head.length).split('\n');
  return /^#\s/.test(first) && first.replace(/^#\s+/, '').trim() === title.trim()
    ? head + rest.join('\n')
    : content;
}

/**
 * The note the reading check may leave its test line in: the index, or else an ordinary note that
 * targets still read. None is offered in two spellings of an index, which Skillshare never has
 * changed, nor in a file that is not there.
 */
export function trialFile(index: MemoryIndex | undefined, notes: MemoryNote[]) {
  const own = !index?.conflict && notes.find(({ path }) => path === index?.path);
  return own && !own.invalid ? own.path : notes.find(isCurrent(index))?.path;
}

/** What turning on the change log writes: the files it makes, and the index that gets the key. */
export function logFiles(index: MemoryIndex | undefined, notes: MemoryNote[]) {
  const missing = (name: string) => !notes.some(({ path }) => path.toLowerCase() === name);
  return {
    index: index?.path || 'index.md',
    creates: ['index.md', 'learned.md'].filter(
      (name) => missing(name) && !(name === 'index.md' && index?.path),
    ),
  };
}

/** What to call a status that is not a current one. A value of the user's own is shown as written. */
export const statusText = (status: string, t: ReturnType<typeof useT>) =>
  status === 'draft' || status === 'deprecated' ? t(`memory.status.${status}`) : status;

/**
 * The notes in a brief without the list of other files it ends with: a tool that needs the
 * notes pasted cannot open them.
 */
export function briefNotes({ text, sections, truncated }: MemoryBrief): string {
  // The server ends a cut text with "…" only where there is room for it. A text exactly as long as
  // its entries has none, even when a note itself ends in one.
  const held = sections.filter((s) => s.included);
  const packed = held.reduce((sum, s) => sum + s.chars, 0) + Math.max(0, held.length - 1);
  const marked = truncated && charCount(text) !== packed;
  const lines = (marked ? text.replace(/\n?…$/, '') : text).split('\n');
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

/** The sizes a brief can be asked for, in characters. The first is the CLI's own; the last is the
 *  most the server takes. */
export const BRIEF_BUDGETS = [2000, 6000, 20000] as const;

/** Characters as the server counts them: an emoji is one. */
export const charCount = (text: string) => Array.from(text).length;

/** Why a match is not in the text: unchecked by hand, or no room left in the size asked for. */
export const briefOmission = (section: { included: boolean; excluded: boolean }) =>
  section.excluded ? 'unchecked' : section.included ? undefined : 'noRoom';

/** What a topic says beyond the heading already on screen: the folder and the headings above. */
export function topicAbove(topic = '', heading = '') {
  if (topic === heading) return '';
  return heading && topic.endsWith(` / ${heading}`) ? topic.slice(0, -heading.length - 3) : topic;
}

/** Every text offered for pasting into an agent starts with what must never be written down. A
 *  folder the server gives no label for stands as <root> or <project>, explained here. This one
 *  is for the screen: its paths still carry the marks `t()` puts around them. */
export const shownPrompt = (text: string, t: ReturnType<typeof useT>, inProject = false) =>
  [
    t('memory.privacyRule'),
    text.includes('<root>') && t('memory.promptRoot', { scope: inProject ? '-p' : '-g' }),
    text.includes('<project>') && t('memory.promptProject'),
    text,
  ]
    .filter(Boolean)
    .join('\n\n');

/** `shownPrompt` as it is copied, without those marks. */
export const agentPrompt = (...args: Parameters<typeof shownPrompt>) =>
  withoutIsolates(shownPrompt(...args));

const ERRORS: Record<string, string> = {
  memory_conflict: 'memory.conflict',
  memory_destination_exists: 'memory.destinationExists',
  memory_archive_state: 'memory.archive.state',
  memory_archive_kept: 'memory.archive.kept',
  memory_frontmatter: 'memory.error.frontmatter',
  memory_index_conflict: 'memory.error.indexConflict',
  memory_review_later: 'memory.error.reviewLater',
  memory_retired: 'memory.error.retired',
  memory_replacement: 'memory.error.replacement',
  memory_no_properties: 'memory.error.noProperties',
  memory_secret: 'memory.error.secret',
  memory_secret_project: 'memory.error.secretProject',
  memory_guidance_modes: 'memory.error.guidanceModes',
};

/** What a refused change to a note says. */
export function memoryErrorMessage(error: unknown, t: ReturnType<typeof useT>): string {
  const key = error instanceof ApiError && error.code ? ERRORS[error.code] : undefined;
  // The reasons a change log cannot be kept are the ones a saved note can meet too.
  const log = error instanceof ApiError && /^memory_log_(.+)$/.exec(error.code ?? '')?.[1];
  if (log) return t('memory.log.refused', { reason: t(`memory.log.failed.${log}`) });
  return key ? t(key) : instructionsErrorMessage(error, t);
}

/** What a refused change of the reading guidance says. */
export const guidanceErrorMessage = (error: unknown, t: ReturnType<typeof useT>) =>
  error instanceof ApiError && error.code === 'memory_guidance_stale'
    ? t('memory.guidanceStale')
    : memoryErrorMessage(error, t);

/** The files a change of the reading guidance could not write, one per line. */
export const guidanceFailures = (
  errors: { path: string; error: string; code?: string }[],
  t: ReturnType<typeof useT>,
) =>
  errors
    .map(
      ({ path, error, code }) =>
        `${isolatedPath(shortenHome(path))}: ${code === 'memory_guidance_stale' ? t('memory.guidanceStale') : error}`,
    )
    .join('\n');

/** What a refused search or brief says. What was typed is not repeated. */
export const searchErrorMessage = (error: unknown, t: ReturnType<typeof useT>) =>
  error instanceof ApiError && error.code === 'memory_secret'
    ? t('memory.error.secretSearch')
    : memoryErrorMessage(error, t);

/** What a refused change to a handoff says: someone else changed it, or it is gone. */
export function handoffErrorMessage(error: unknown, t: ReturnType<typeof useT>): string {
  const code = error instanceof ApiError ? error.code : undefined;
  if (code === 'memory_conflict') return t('memory.handoff.changed');
  if (code === 'memory_not_found') return t('memory.handoff.gone');
  if (code?.startsWith('memory_secret')) return memoryErrorMessage(error, t);
  return instructionsErrorMessage(error, t);
}

const RECAP_KINDS = [
  'added',
  'edited',
  'superseded',
  'archived',
  'restored',
  'moved',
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

/** What a recap could not see, as far as it changes how the list reads. That there is no Git history
 *  or no entry yet is ordinary: how the list was made already says so. A note the check lists as
 *  unreadable is not named twice. */
export function recapLimits({ mode, limitations, suggestions }: MemoryRecap) {
  const reported = new Set(
    suggestions.filter(({ code }) => code === 'unreadable').map(({ path }) => path),
  );
  return limitations.filter(
    ({ code, paths = [] }) =>
      ![mode as string, 'no_git', 'untracked_root', 'log_empty'].includes(code) &&
      !(code === 'unreadable' && paths.every((path) => reported.has(path))),
  );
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
