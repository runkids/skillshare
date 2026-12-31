import type { MemoryIndex, MemoryNote } from '../../../api/memory';
import { titleOf } from '../memoryView';
import { ORBIT_NOTES, placeInOrbits } from './orbits';

/** Over this many notes, the dots shrink and only folders and busy notes are named. */
const MANY_NOTES = 400;
/** The largest folders get a colour of their own. More hues than these cannot be told apart. */
export const FOLDER_COLOURS = ['--c-skill', '--c-mcp', '--c-hooks', '--c-plugin', '--c-extra'];
export const COLOURS = FOLDER_COLOURS.length;
/** Up to this many notes stand evenly round the middle of their folder; more fill a disc. */
const RING = 16;
/** Turns from one dot to the next so that a disc fills evenly. */
const GOLDEN = Math.PI * (3 - Math.sqrt(5));

export interface GraphNode {
  at: number;
  path: string;
  title: string;
  /** The folder the note is in, empty at the root. */
  folder: string;
  /** Where that folder is in the list of them, or -1. */
  group: number;
  note: MemoryNote;
  /** Replaced, archived or unreadable: shown faded, and nobody needs to find it. */
  past: boolean;
  /** Nothing leads here from the index, so it stands outside all folders. */
  lost: boolean;
  /** Its review date has passed. */
  due: boolean;
  out: number[];
  in: number[];
  /** Steps from the index, or -1 when no link leads here. */
  depth: number;
  /** The note the index leads here through first. */
  via: number;
  /** One of the notes round the middle of a disc. */
  leaf: boolean;
  /** The dot's radius. */
  r: number;
  /** Where the note rests. */
  x: number;
  y: number;
}

export interface GraphEdge {
  from: number;
  to: number;
  /** From a note to the one that replaced it. */
  old: boolean;
}

export interface NoteGraph {
  nodes: GraphNode[];
  edges: GraphEdge[];
  /** The index in the middle, or -1 when there is none to start from. */
  root: number;
  /** Folders in the order they are listed; the first ones have a colour each. */
  folders: { name: string; count: number }[];
  many: boolean;
  /** The most steps any note is from the index. */
  far: number;
  /** How many notes the index leads to, itself included. */
  found: number;
  /** The rings a few notes stand on. */
  orbits: { rx: number; ry: number }[];
}

const byName = new Intl.Collator(undefined, { numeric: true });
const folderOf = (path: string) => path.slice(0, Math.max(0, path.lastIndexOf('/')));
const isLog = (path: string, index?: MemoryIndex) =>
  /^log\.md$/i.test(path)
    ? !!(index?.log || index?.declared)
    : !!index?.declared && /\/log\.md$/i.test(path);

/** The notes that are drawn. The links of a note that seems to hold a credential are not read. */
export const mapNotes = (notes: MemoryNote[]) => notes.filter((note) => !note.sensitive);

/** What links to what, how far each note is from the index, and what stands in the middle of each folder. */
export function buildGraph(
  notes: MemoryNote[],
  index: MemoryIndex | undefined,
  links: Record<string, string[]>,
  { due, retired }: { due?: ReadonlySet<string>; retired?: readonly string[] } = {},
): NoteGraph {
  const gone = new Set(retired);
  const nodes = mapNotes(notes).map((note, at): GraphNode => ({
    at,
    path: note.path,
    title: titleOf(note),
    folder: folderOf(note.path),
    group: -1,
    note,
    past: !!note.invalid || gone.has(note.path),
    lost: false,
    due: !!due?.has(note.path),
    out: [],
    in: [],
    depth: -1,
    via: -1,
    leaf: false,
    r: 0,
    x: 0,
    y: 0,
  }));
  const at = new Map(nodes.map((n) => [n.path, n.at]));
  const middle = at.get(index?.path ?? '') ?? -1;
  // What an unreadable index leads to is not known, nor one that seems to hold a credential.
  const root = nodes[middle]?.note.invalid ? -1 : middle;

  const edges: GraphEdge[] = [];
  const seen = new Set<string>();
  const connect = (from: number, path: string | undefined, old: boolean) => {
    const to = at.get(path ?? '');
    if (to === undefined || to === from || seen.has(`${from}>${to}`)) return;
    seen.add(`${from}>${to}`);
    nodes[from].out.push(to);
    nodes[to].in.push(from);
    // Two notes that link to each other share a line.
    if (!seen.has(`${to}>${from}`)) edges.push({ from, to, old });
  };
  for (const n of nodes) {
    connect(n.at, n.note.superseded_by, true);
    for (const path of links[n.path] ?? []) connect(n.at, path, n.past);
  }

  // Both spellings of an index are read first.
  const starts = [...(index?.conflict ?? []), index?.path ?? ''].flatMap((p) => at.get(p) ?? []);
  let ring = [...new Set(starts)];
  for (const i of ring) nodes[i].depth = 0;
  let far = 0;
  for (let depth = 1; ring.length; depth++) {
    const next: number[] = [];
    for (const i of ring)
      for (const j of nodes[i].out) {
        // An agent skips an old note, even a linked one, and reads the one that replaced it.
        const { past, note } = nodes[i];
        if (past && depth > 1 && nodes[j].path !== note.superseded_by) continue;
        if (nodes[j].depth >= 0) continue;
        nodes[j].depth = depth;
        nodes[j].via = i;
        next.push(j);
      }
    if (next.length) far = depth;
    ring = next;
  }
  // Replaced and archived notes and the change log do not have to be found, so they do not count.
  // Of two indexes in one folder, one goes once they are merged.
  const indexes = new Map<string, number>();
  for (const { path, folder } of nodes)
    if (/(^|\/)index\.md$/i.test(path)) indexes.set(folder, (indexes.get(folder) ?? 0) + 1);
  const twice = (n: GraphNode) => /\/index\.md$/i.test(n.path) && indexes.get(n.folder)! > 1;
  const counts = nodes.filter((n) => !n.past && !isLog(n.path, index) && !twice(n));
  const found = counts.filter((n) => n.depth >= 0).length;
  if (root >= 0) for (const n of counts) n.lost = n.depth < 0;

  const size = new Map<string, number>();
  for (const n of nodes) if (n.folder) size.set(n.folder, (size.get(n.folder) ?? 0) + 1);
  const folders = [...size]
    .map(([name, count]) => ({ name, count }))
    .sort((a, b) =>
      // The largest ones have a colour. Few folders all have one, and stay in the order of the list.
      size.size > COLOURS && b.count !== a.count
        ? b.count - a.count
        : byName.compare(a.name, b.name),
    );
  const rank = new Map(folders.map((f, i) => [f.name, i]));
  for (const n of nodes) n.group = rank.get(n.folder) ?? -1;

  const many = nodes.length > MANY_NOTES;
  const graph: NoteGraph = { nodes, edges, root, folders, many, far, found, orbits: [] };
  for (const { round } of discs(graph)) for (const n of round) n.leaf = true;
  for (const n of nodes) {
    const busy = n.in.length + n.out.length;
    n.r =
      n.at === root
        ? 14
        : !many
          ? 5 + Math.min(8, Math.sqrt(busy) * 2)
          : n.leaf || n.lost
            ? 2.6
            : busy > 12
              ? 8
              : 5;
  }
  return graph;
}

/** The notes that stand together: one in the middle, when there is one, and the others round it. */
interface Disc {
  middle?: GraphNode;
  round: GraphNode[];
  /** Stays in the centre of the picture. */
  central: boolean;
}

/** One disc for each folder. A lost note is in none. */
function discs({ nodes, root, folders }: Pick<NoteGraph, 'nodes' | 'root' | 'folders'>): Disc[] {
  const inside = new Map<string, GraphNode[]>();
  for (const n of nodes) {
    if (n.lost || n.at === root) continue;
    const list = inside.get(n.folder);
    if (list) list.push(n);
    else inside.set(n.folder, [n]);
  }
  // Its own index leads a folder; without one, what the main index names first and most is linked with.
  const own = (n: GraphNode) => +/(^|\/)index\.md$/i.test(n.path);
  const steps = (n: GraphNode) => (n.depth < 0 ? nodes.length : n.depth);
  const lead = (a: GraphNode, b: GraphNode) =>
    own(b) - own(a) ||
    +a.past - +b.past ||
    steps(a) - steps(b) ||
    b.in.length + b.out.length - a.in.length - a.out.length;
  // Notes outside folders stand on their own while they are few, then in one disc in the centre.
  const loose = (inside.get('') ?? []).sort(lead);
  const few = loose.length <= RING / 2;
  const found: Disc[] = [];
  if (root >= 0 || !few)
    found.push({ middle: nodes[root], round: few ? [] : loose, central: true });
  if (few) for (const middle of loose) found.push({ middle, round: [], central: false });
  for (const { name } of folders) {
    const [middle, ...round] = (inside.get(name) ?? []).sort(lead);
    if (middle) found.push({ middle, round, central: false });
  }
  return found;
}

/** A guess at half the width of a name. The canvas measures it later, but the layout comes first. */
function halfName(title: string) {
  let width = 20;
  for (const c of title) width += c > '\u2e7f' ? 6 : 3.4;
  return width;
}

interface Circle {
  x: number;
  y: number;
  radius: number;
  central: boolean;
}

/**
 * Moves circles until none covers another. They are swept from left to right, so each one is compared
 * only with those it can reach: a thousand folders take milliseconds, not seconds.
 */
function pushApart(all: Circle[]) {
  const sorted = [...all];
  // What a round costs grows with n × √n. Few circles get all the rounds they need to come close; many
  // start out close, so they are drawn in a little and the rest of the rounds make room.
  const rounds = Math.round(
    Math.max(60, Math.min(700, 1e7 / (all.length * Math.sqrt(all.length)))),
  );
  const drawn = all.length > 150 ? 16 : rounds * 0.6;
  for (let k = 0; k < rounds; k++) {
    // Drawn together first, then only pushed apart, so that no two end on top of each other.
    if (k < drawn)
      for (const c of all) {
        c.x *= 0.985;
        c.y *= 0.985;
      }
    sorted.sort((a, b) => a.x - a.radius - (b.x - b.radius));
    let most = 0;
    for (let i = 0; i < sorted.length; i++) {
      const a = sorted[i];
      for (let j = i + 1; j < sorted.length; j++) {
        const b = sorted[j];
        const reach = a.radius + b.radius;
        if (b.x - b.radius >= a.x + a.radius) break;
        const dy = b.y - a.y || 0.1;
        if (dy >= reach || -dy >= reach) continue;
        const dx = b.x - a.x || 0.1;
        const apart = Math.sqrt(dx * dx + dy * dy);
        const over = reach - apart;
        if (over <= 0) continue;
        most = Math.max(most, over);
        const push = (over / apart) * 0.5;
        // The middle one stays where it is, and the other one makes all the room.
        const [pa, pb] = a.central ? [0, 2] : b.central ? [2, 0] : [1, 1];
        a.x -= dx * push * pa;
        a.y -= dy * push * pa;
        b.x += dx * push * pb;
        b.y += dy * push * pb;
      }
    }
    if (k >= drawn && most < 0.5) return;
  }
}

/**
 * Gives every note its place. A few go round the index in rings; more get one disc for each folder, packed round the index, and what the index does
 * not lead to on a ring outside them all.
 */
export function placeNotes(graph: NoteGraph, tall: boolean) {
  const { nodes, folders, many } = graph;
  graph.orbits = nodes.length && nodes.length <= ORBIT_NOTES ? placeInOrbits(graph, tall) : [];
  if (graph.orbits.length || nodes.length === 1) return;
  const all = discs(graph).map(({ middle, round, central }) => {
    const dense = round.length > RING || (many && round.length > 0);
    const gap = many ? 9.4 : round.length > 60 ? 18 : 26;
    // Wide enough for the name in the middle.
    const inner = !dense
      ? Math.max(54, round.length * 9, halfName(middle?.title ?? ''))
      : !middle
        ? 0
        : many
          ? central
            ? 24
            : 13
          : 34;
    const alone = many ? (central ? 46 : 24) : central ? 52 : 40;
    const radius = !round.length
      ? alone
      : dense
        ? inner + gap * Math.sqrt(round.length) + (many ? 21 : 30)
        : inner + 36;
    return { middle, round, dense, gap, inner, radius, central, x: 0, y: 0 };
  });

  // Where each one starts: few folders evenly round the index, many of them like the seeds of a
  // sunflower, the largest first and each with room for its own size.
  let lone = 0;
  let room = 0;
  for (const c of all) {
    if (c.central) {
      room += c.radius ** 2;
      continue;
    }
    const i = c.middle?.group ?? -1;
    const [turn, away] =
      i < 0
        ? [0.65 + lone++ * GOLDEN, 43 + lone * 6]
        : folders.length > COLOURS
          ? [i * GOLDEN, 1.5 * Math.sqrt(room + c.radius ** 2)]
          : [(i / COLOURS) * 2 * Math.PI - Math.PI / 2, many ? 400 : 190];
    if (i >= 0) room += c.radius ** 2;
    c.x = Math.cos(turn) * away;
    c.y = Math.sin(turn) * away;
  }
  pushApart(all);
  for (const { middle, round, dense, gap, inner, x, y } of all) {
    if (middle) Object.assign(middle, { x, y });
    const start = Math.atan2(y, x) + Math.PI / round.length;
    round.forEach((n, j) => {
      const away = dense ? inner + gap * Math.sqrt(j + (middle ? 1 : 0.5)) : inner;
      const turn = dense ? j * GOLDEN : start + (j / round.length) * 2 * Math.PI;
      n.x = x + Math.cos(turn) * away;
      n.y = y + Math.sin(turn) * away;
    });
  }

  // The ring stands round the middle of the discs, which is not always the index.
  let [x0, x1, y0, y1] = all.length ? [Infinity, -Infinity, Infinity, -Infinity] : [0, 0, 0, 0];
  for (const { x, y, radius } of all) {
    x0 = Math.min(x0, x - radius);
    x1 = Math.max(x1, x + radius);
    y0 = Math.min(y0, y - radius);
    y1 = Math.max(y1, y + radius);
  }
  const mx = (x0 + x1) / 2;
  const my = (y0 + y1) / 2;
  let edge = 0;
  for (const { x, y, radius } of all) edge = Math.max(edge, Math.hypot(x - mx, y - my) + radius);
  const lost = nodes.filter((n) => n.lost);
  // As many rings as it takes for the dots to keep apart. Too many for that fill a wide band evenly.
  const rings = Math.max(
    many ? 5 : 1,
    Math.ceil((lost.length * (many ? 9 : 34)) / (2 * Math.PI * Math.max(edge, 1))),
  );
  lost.forEach((n, i) => {
    const turn = i * GOLDEN - 0.9;
    const near = edge + (many ? 26 : 14);
    const away =
      rings > 5
        ? Math.sqrt(near ** 2 + i * (many ? 9.4 : 26) ** 2)
        : near + (i % rings) * (many ? 13 : 30);
    n.x = mx + Math.cos(turn) * away;
    n.y = my + Math.sin(turn) * away;
  });
  // A small library fills the shape of the window; a big one keeps its round discs.
  if (many) return;
  for (const n of nodes) {
    if (tall) n.y *= 1.5;
    else n.x *= 1.3;
  }
}

/** How many notes the index leads to, and the ones it does not. */
export function reach({ nodes, found }: NoteGraph) {
  return { found, lost: nodes.filter((n) => n.lost) };
}

/** The folders that fit in one row, given how wide each is and how much room there is, and always the
 *  chosen one. The rest are in a menu whose button needs `more`. */
export function foldersThatFit(
  names: string[],
  width: (name: string) => number,
  room: number,
  more: number,
  chosen = '',
) {
  if (names.length <= COLOURS && names.reduce((sum, name) => sum + width(name), 0) <= room)
    return names;
  const shown: string[] = [];
  let used = more;
  for (const name of names.slice(0, COLOURS)) {
    if (used + width(name) > room) break;
    shown.push(name);
    used += width(name);
  }
  if (chosen && names.includes(chosen) && !shown.includes(chosen)) {
    while (shown.length && used + width(chosen) > room) used -= width(shown.pop()!);
    shown.push(chosen);
  }
  return shown;
}

/** The note an arrow key leads to: a linked one in that direction, or else the nearest there. */
export function noteToward(graph: NoteGraph, from: GraphNode, dx: number, dy: number) {
  const best = (list: GraphNode[]) => {
    let found: GraphNode | undefined;
    let least = Infinity;
    for (const n of list) {
      const x = n.x - from.x;
      const y = n.y - from.y;
      const away = Math.hypot(x, y);
      const along = (x * dx + y * dy) / (away || 1);
      if (along > 0.5 && away / along < least) {
        least = away / along;
        found = n;
      }
    }
    return found;
  };
  return best([...from.out, ...from.in].map((i) => graph.nodes[i])) ?? best(graph.nodes);
}

/** The colour of a folder's dots in a list, as the picture draws them. */
export function folderColour(
  { folders }: Pick<NoteGraph, 'folders'>,
  folder: string,
  chosen = false,
) {
  // Only the first ones have a colour, and a list can hold thousands of notes.
  const rank = folders.slice(0, COLOURS).findIndex((f) => f.name === folder);
  if (rank >= 0) return `var(${FOLDER_COLOURS[rank]})`;
  return !folder || chosen ? 'var(--ink)' : 'var(--other)';
}
