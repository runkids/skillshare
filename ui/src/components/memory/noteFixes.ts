import type { MemoryFinding, MemoryNote } from '../../api/memory';

/** A note as it was read, and as a fix leaves it. The version keeps it from replacing newer text. */
export interface NoteChange {
  path: string;
  before: string;
  after: string;
  version: string;
}

/** One way to deal with a finding. */
export interface NoteFix {
  id: string;
  /** What `id` stands for: the note a link should open, or the one that keeps the passage. */
  path?: string;
  changes: NoteChange[];
  /** The note a pointer leads to, as it was read: it must still hold the passage. */
  keeps?: { path: string; version: string };
  /** The server's token, when it worked out the change. */
  token?: string;
}

type ReadNote = Pick<MemoryNote, 'path' | 'version' | 'content'>;

const LINK = /\[((?:\\.|[^\]\\])*)\]\((<[^<>\n]*>|[^()\s]+)((?:\s+(?:"[^"\n]*"|'[^'\n]*'))?)\)/g;

/** Where a link in INDEX.md leads, as the server resolves it. */
export function linkPath(destination: string): string {
  const bare = destination.replace(/^<|>$/g, '').split(/[?#]/)[0];
  let path: string;
  try {
    path = decodeURIComponent(bare);
  } catch {
    return '';
  }
  const parts: string[] = [];
  for (const part of path.split('/')) {
    if (part === '..' && parts.length > 0) parts.pop();
    else if (part && part !== '.') parts.push(part);
  }
  return parts.join('/');
}

/** For each line, whether it stands in a fenced code block, where a link is only an example. */
function fenced(lines: string[]): boolean[] {
  let fence = '';
  return lines.map((line) => {
    const mark = line.match(/^ {0,3}(`{3,}|~{3,})/)?.[1] ?? '';
    if (!fence) {
      fence = mark;
      return !!mark;
    }
    if (mark[0] === fence[0] && mark.length >= fence.length) fence = '';
    return true;
  });
}

const words = (path: string) =>
  path
    .toLowerCase()
    .replace(/\.md$/, '')
    .split(/[^\p{L}\p{N}]+/u)
    .filter(Boolean);

/** The note whose name shares the most words with a missing one, if any does. */
export function nearestNote(missing: string, paths: string[]): string | undefined {
  const wanted = words(missing);
  const score = (path: string) => {
    const have = words(path);
    const same = wanted.filter((word) => have.includes(word)).length;
    return same / Math.max(wanted.length, have.length, 1);
  };
  return paths
    .map((path) => ({ path, score: score(path) }))
    .filter((note) => note.score > 0)
    .sort((a, b) => b.score - a.score || a.path.localeCompare(b.path))[0]?.path;
}

export function hasReviewSchedule(draft: string) {
  if (!draft.includes('> Verified:') && !draft.includes('> Review after:')) return false;
  const lines = draft.split('\n');
  const inFence = fenced(lines);
  return lines.some((line, i) => !inFence[i] && /^> (?:Verified|Review after):/.test(line));
}

/** Ways to mend a link in INDEX.md: lead it to the note it most likely meant, or drop its line.
 *  None when the link is not written on the page as a plain one, so only its author can tell. */
export function brokenLinkFixes(
  index: ReadNote,
  missing: string,
  paths: string[],
  kind: 'broken' | 'archived' = 'broken',
): NoteFix[] {
  const before = index.content ?? '';
  const lines = before.split('\n');
  const inFence = fenced(lines);
  const links = (line: string) => Array.from(line.matchAll(LINK));
  const broken = (link: RegExpMatchArray) => linkPath(link[2]) === missing;
  const at = lines.flatMap((line, i) => (!inFence[i] && links(line).some(broken) ? [i] : []));
  if (at.length === 0) return [];
  const change = (after: string): NoteChange[] => [
    { path: index.path, before, after, version: index.version },
  ];
  // Retiring a note does not retire independent advice beside its link.
  if (kind === 'archived') {
    const remove = new Set(at);
    const after = lines
      .flatMap((line, i) => {
        if (!remove.has(i)) return [line];
        const item = line.replace(/^\s*(?:[-*+]|\d+[.)])\s+/, '');
        if (item !== line && item.trim() === links(line)[0][0]) return [];
        return [
          line.replace(LINK, (whole, label: string, to: string) =>
            linkPath(to) === missing ? label : whole,
          ),
        ];
      })
      .join('\n');
    return [{ id: 'drop', changes: change(after) }];
  }
  const fixes: NoteFix[] = [];
  const linked = new Set(
    lines.flatMap((line, i) => (inFence[i] ? [] : links(line).map((link) => linkPath(link[2])))),
  );
  // A note the index already lists is not what this link lost.
  const near = nearestNote(
    missing,
    paths.filter((path) => path !== index.path && !linked.has(path)),
  );
  if (near) {
    const dest = `<${near.split('/').map(encodeURIComponent).join('/')}>`;
    fixes.push({
      id: 'relink',
      path: near,
      changes: change(
        lines
          .map((line, i) =>
            at.includes(i)
              ? line.replace(LINK, (whole, text: string, to: string, title: string) =>
                  linkPath(to) === missing ? `[${text}](${dest}${title})` : whole,
                )
              : line,
          )
          .join('\n'),
      ),
    });
  }
  // Only a list item with this one link goes as a line. Anything else holds more than the link.
  if (at.every((i) => /^\s*(?:[-*+]|\d+[.)])\s/.test(lines[i]) && links(lines[i]).length === 1))
    fixes.push({ id: 'drop', changes: change(lines.filter((_, i) => !at.includes(i)).join('\n')) });
  return fixes;
}

/** Adds every note INDEX.md leaves out, as the server adds one: a list item after the last line. */
export function listAllFix(
  index: ReadNote,
  notes: Pick<MemoryNote, 'path' | 'title'>[],
): NoteFix[] {
  const before = index.content ?? '';
  if (notes.length === 0) return [];
  const items = notes.map(({ path, title }) => {
    const name = title.replace(/[\\[\]]/g, '\\$&').replace(/[\r\n]/g, ' ');
    return `- [${name}](<${path.split('/').map(encodeURIComponent).join('/')}>)\n`;
  });
  const after = `${before}${before.endsWith('\n') ? '' : '\n'}\n${items.join('')}`;
  return [{ id: 'index', changes: [{ path: index.path, before, after, version: index.version }] }];
}

const plain = (text: string) => text.split(/\s+/).filter(Boolean).join(' ');

/** The heading a line stands under. */
function headingAbove(lines: string[], line: number): string {
  const inFence = fenced(lines);
  for (let i = line - 1; i >= 0; i--) {
    const heading = !inFence[i] && lines[i].match(/^ {0,3}#{1,6}\s+(.+?)\s*#*\s*$/);
    if (heading) return heading[1];
  }
  return '';
}

/** Ways to keep one copy of a passage: in each note that has it, with the others pointing there.
 *  None when a copy has changed since the check, so nothing but a true repeat is ever taken out. */
export function duplicateFixes(finding: MemoryFinding, notes: ReadNote[]): NoteFix[] {
  const places = finding.locations ?? [];
  const lines = new Map(notes.map((note) => [note.path, (note.content ?? '').split('\n')]));
  const text = ({ path, start, end }: (typeof places)[number]) =>
    (lines.get(path) ?? []).slice(start - 1, end).join('\n');
  const first = places[0] && plain(text(places[0]));
  if (!first || places.length < 2 || places.some((place) => plain(text(place)) !== first))
    return [];
  const paths = Array.from(new Set(places.map((place) => place.path)));
  return paths.map((path) => {
    const kept = places.find((place) => place.path === path)!;
    const heading = headingAbove(lines.get(path)!, kept.start - 1);
    const pointer = heading ? `See "${heading}" in ${path}.` : `See ${path}.`;
    const changes = notes.flatMap((note) => {
      const after = [...lines.get(note.path)!];
      const cuts = places
        .filter((place) => place.path === note.path && place !== kept)
        .sort((a, b) => b.start - a.start);
      if (cuts.length === 0) return [];
      cuts.forEach(({ start, end }, i) => {
        // The note that keeps it needs no pointer to itself, and another needs one only once.
        const point = note.path !== path && i === cuts.length - 1;
        after.splice(start - 1, end - start + 1, ...(point ? [pointer] : []));
        // A passage that goes takes one of the blank lines around it.
        if (!point && after[start - 1] === '' && (start === 1 || after[start - 2] === ''))
          after.splice(start - 1, 1);
      });
      return [
        {
          path: note.path,
          before: note.content ?? '',
          after: after.join('\n'),
          version: note.version,
        },
      ];
    });
    const { version } = notes.find((note) => note.path === path)!;
    return { id: path, path, changes, keeps: { path, version } };
  });
}
