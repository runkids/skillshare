import { fromMarkdown } from 'mdast-util-from-markdown';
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
  /** The next review this would set, as YYYY-MM-DD. */
  date?: string;
  changes: NoteChange[];
  /** The note a pointer leads to, as it was read: it must still hold the passage. */
  keeps?: { path: string; version: string };
  /** The server's token, when it worked out the change. */
  token?: string;
}

type ReadNote = Pick<MemoryNote, 'path' | 'version' | 'content'>;

/** Where a link in the note `from` leads, as the server resolves it: a leading slash is the folder.
 *  Empty when it leads to a website or another program, whose address can hold the path of a note. */
export function linkPath(destination: string, from = ''): string {
  const bare = destination.replace(/^<|>$/g, '').split(/[?#]/)[0];
  if (/^\/\/(?!\/)/.test(bare)) return '';
  let path: string;
  try {
    path = decodeURIComponent(bare);
  } catch {
    return '';
  }
  // A colon stands after a scheme, and no note has either of these in its path.
  if (/[:\\]/.test(path)) return '';
  const parts = path.startsWith('/') ? [] : from.split('/').slice(0, -1);
  for (const part of path.split('/')) {
    if (part === '..' && parts.length > 0 && parts.at(-1) !== '..') parts.pop();
    else if (part && part !== '.') parts.push(part);
  }
  return parts.join('/');
}

type Markdown =
  | ReturnType<typeof fromMarkdown>
  | ReturnType<typeof fromMarkdown>['children'][number];

/** Every link of a text and where it stands, as a Markdown reader sees it: none in code, a comment or
 *  a picture. */
function linksIn(content: string, from: string) {
  // The frontmatter is no Markdown; blank lines in its place keep every offset. The mark a file can
  // start with would count as an indent, so the text starts after it.
  const bom = content.startsWith('\uFEFF') ? 1 : 0;
  const text = content
    .slice(bom)
    .replace(/^---\r?\n(?:[^\n]*\n)*?---\r?\n/, (head) => head.replace(/[^\r\n]/g, ' '));
  type Placed = { position?: { start: { offset?: number }; end: { offset?: number } } };
  const start = (node: Placed) => bom + node.position!.start.offset!;
  const end = (node: Placed) => bom + node.position!.end.offset!;
  // Taking a line out would take the picture in the link with it.
  const pictured = (node: Markdown): boolean =>
    node.type === 'image' ||
    node.type === 'imageReference' ||
    ('children' in node && node.children.some(pictured));
  const found: {
    to: string;
    /** Whether it starts with a slash, so it may mean the disk. */
    rooted: boolean;
    title?: string | null;
    start: number;
    end: number;
    label: string;
    item?: [number, number];
  }[] = [];
  const visit = (node: Markdown, parents: Markdown[]) => {
    if (node.type === 'link') {
      const inner = node.children;
      const [paragraph, item] = parents;
      // A list item that is nothing but the link and its words.
      const alone =
        item?.type === 'listItem' &&
        item.children.length === 1 &&
        'children' in paragraph &&
        paragraph.children.length === 1 &&
        !pictured(node);
      found.push({
        to: linkPath(node.url, from),
        rooted: node.url.startsWith('/'),
        title: node.title,
        start: start(node),
        end: end(node),
        label: inner.length > 0 ? content.slice(start(inner[0]), end(inner.at(-1)!)) : '',
        item: alone ? [start(item), end(item)] : undefined,
      });
    } else if ('children' in node) {
      for (const child of node.children) visit(child, [node, ...parents]);
    }
  };
  visit(fromMarkdown(text), []);
  return found;
}

/** For each line, whether it stands in a fenced code block, where a heading is only an example. */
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

/** Notes a broken link may be pointed at: an archived one no longer applies, and the change log is
 *  no note. The server keeps only the log it writes itself, so a log.md of the user's own stays. */
export const linkTargets = (notes: Pick<MemoryNote, 'path' | 'archived' | 'kept'>[]): string[] =>
  notes
    .filter((note) => !note.archived && !(note.kept && /^log\.md$/i.test(note.path)))
    .map((note) => note.path);

/** Ways to mend a link in an index: lead it to the one of `paths` it most likely meant, or take it
 *  out and keep the text beside it. None when the link is not written on the page as a plain one, so
 *  only its author can tell. */
export function brokenLinkFixes(index: ReadNote, missing: string, paths: string[]): NoteFix[] {
  return linkFixes(index, (link) => link.to === missing && !link.rooted, missing, paths);
}

/** Takes out the links to a note that is there but retired, so they are not led to another one. */
export function archivedLinkFixes(index: ReadNote, archived: string): NoteFix[] {
  return linkFixes(index, (link) => link.to === archived, archived, []);
}

type Link = ReturnType<typeof linksIn>[number];

function linkFixes(
  index: ReadNote,
  matches: (link: Link) => boolean,
  missing: string,
  paths: string[],
): NoteFix[] {
  const before = index.content ?? '';
  const links = linksIn(before, index.path);
  const broken = links.filter(matches);
  if (broken.length === 0) return [];
  /** The index with each of these links written anew. */
  const change = (write: (link: Link) => [start: number, end: number, text: string]) => {
    let after = before;
    for (const link of [...broken].reverse()) {
      const [start, end, text] = write(link);
      after = after.slice(0, start) + text + after.slice(end);
    }
    return [{ path: index.path, before, after, version: index.version }];
  };
  const drop: NoteFix = {
    id: 'drop',
    changes: change(({ start, end, label, item }) => {
      // The mark a file can start with is no part of its first line.
      const line =
        item && Math.max(before.lastIndexOf('\n', item[0] - 1) + 1, before.search(/[^\uFEFF]/));
      if (!item || before.slice(line, item[0]).trim()) return [start, end, label];
      // Only a list item that is nothing but the link goes as a line.
      const next = before.indexOf('\n', item[1]);
      return [line!, next < 0 ? before.length : next + 1, ''];
    }),
  };
  const fixes: NoteFix[] = [];
  const linked = new Set(links.map((link) => link.to));
  // A note the index already lists is not what this link lost.
  const near = nearestNote(
    missing,
    paths.filter((path) => path !== index.path && !linked.has(path)),
  );
  if (near) {
    // Links are written from the folder the index is in.
    const folder = index.path.split('/').slice(0, -1).join('/');
    const inside = !folder || near.startsWith(`${folder}/`);
    const to = inside ? near.slice(folder ? folder.length + 1 : 0) : near;
    const up = inside ? '' : '../'.repeat(folder.split('/').length);
    const dest = `<${up}${to.split('/').map(encodeURIComponent).join('/')}>`;
    fixes.push({
      id: 'relink',
      path: near,
      changes: change(({ start, end, label, title }) => [
        start,
        end,
        `[${label}](${dest}${title ? ` "${title.replace(/["\\]/g, '\\$&')}"` : ''})`,
      ]),
    });
  }
  return [...fixes, drop];
}

/** Adds every note the index leaves out, as the server adds one: a list item after the last line. */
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
