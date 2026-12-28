import type { MemoryGuidanceTarget, MemoryUpdateMode } from '../api/memory';

export type PathTone = 'ok' | 'warn' | 'none';

/** One tool's instruction file and the shared files it reads. */
export interface PathSource {
  target: string;
  file: string;
  /** The shared files it reads, by key, and how. */
  reads: { hub: string; how: string; stale: boolean }[];
}

/** A shared file, or the project's AGENTS.md. */
export interface PathHub {
  key: string;
  name: string;
  path: string;
}

export interface PathRow {
  key: string;
  targets: string[];
  /** One target's file. Empty for a row of several. */
  file: string;
  y: number;
}

export interface PathLine {
  key: string;
  d: string;
  tone: PathTone;
  /** What the line says: a mode (`joined` for a row of several), a way of saving, a stale copy,
   *  guidance that needs a look, or none at all. Left out when the line beside it says it for both. */
  label?: { how: string } | { way: MemoryUpdateMode } | 'joined' | 'stale' | 'broken' | 'none';
  /** Where the label sits: percent across, pixels down. */
  x: number;
  y: number;
}

export interface PathPicture {
  height: number;
  rows: PathRow[];
  hubs: (PathHub & { y: number })[];
  lines: PathLine[];
  grouped: boolean;
}

// Past this many targets the ones on the same path share a row.
const MAX_ROWS = 6;
const ROW = { height: 44, step: 54 };
const GROUP = { height: 52, step: 62 };
const HUB_STEP = 72;
const HUB_HEIGHT = 58;
// From the middle of a shared file to a line that passes it: half its box, half a label and a gap.
const CLEAR = 49;
// How far off a row's middle its two lines start when it has one to the shared file and one past it.
const PORT = 9;
const NOTES_HEIGHT = 72;

const round = (n: number) => Math.round(n * 10) / 10;
const mean = (list: number[]) => list.reduce((a, b) => a + b, 0) / list.length;

/** Which target reads which file, and how it gets to the notes, as a picture 100 units wide. */
export function readingPath(
  sources: PathSource[],
  hubs: PathHub[],
  guidance: MemoryGuidanceTarget[],
): PathPicture {
  const used = hubs.filter((hub) => sources.some((s) => s.reads.some((r) => r.hub === hub.key)));
  // Where the shared files a target reads are in the column, first to last.
  const order = (source: PathSource) =>
    source.reads
      .map((read) => used.findIndex((hub) => hub.key === read.hub))
      .filter((at) => at >= 0)
      .sort((a, b) => a - b);
  const rank = (source: PathSource) => order(source)[0] ?? used.length;
  // A target that reads a later file too comes after the ones that read only this file, nearer to both.
  const last = (source: PathSource) => order(source).at(-1) ?? used.length;
  // What the guidance in a file says, if it has any. A stale copy is told on the line to its source.
  const says = (g?: MemoryGuidanceTarget): { way: MemoryUpdateMode } | 'broken' | undefined => {
    if (!g || g.state === 'unconfigured' || g.detail === 'not_synced') return undefined;
    return g.state === 'broken' ? 'broken' : g.mode && { way: g.mode };
  };
  const told = (path: string) =>
    guidance
      .filter((g) => g.file === path)
      .map(says)
      .find(Boolean);
  const toneOf = (said: ReturnType<typeof says>): PathTone =>
    said === 'broken' ? 'warn' : said ? 'ok' : 'none';
  const own = (source: PathSource) => {
    const g = guidance.find((item) => item.name === source.target);
    const viaHub = used.some((hub) => hub.path === g?.file);
    return viaHub ? undefined : says(g);
  };
  const grouped = sources.length > MAX_ROWS;
  const rows: { key: string; sources: PathSource[] }[] = [];
  for (const source of [...sources].sort((a, b) => rank(a) - rank(b) || last(a) - last(b))) {
    const stale = source.reads.some((read) => read.stale);
    const key = grouped
      ? [
          ...source.reads.map((read) => read.hub),
          stale ? 'stale' : '',
          JSON.stringify(own(source)),
        ].join('\0')
      : source.target;
    const row = rows.find((item) => item.key === key);
    if (row) row.sources.push(source);
    else rows.push({ key, sources: [source] });
  }
  const { height, step } = grouped ? GROUP : ROW;
  // A line to the notes runs level past the shared files, so each row and file is placed clear of the
  // ones above it. A row with both lines goes over or under its shared file.
  const placed: { row: (typeof rows)[number]; y: number; pass?: number }[] = [];
  const hubY: Record<string, number> = {};
  let lastHub = -Infinity;
  let lastPass = -Infinity;
  const place = (row: (typeof rows)[number], port?: number) => {
    const next = placed.length > 0 ? placed[placed.length - 1].y + step : height / 2;
    const y = port === undefined ? next : Math.max(next, lastHub + CLEAR - port);
    if (port !== undefined) lastPass = y + port;
    placed.push({ row, y, pass: port === undefined ? undefined : y + port });
  };
  used.forEach((hub, i) => {
    const mine = rows.filter((row) => rank(row.sources[0]) === i);
    const both = mine.filter((row) => own(row.sources[0]));
    // One that reads a later file too goes under, between the two.
    const only = both.filter((row) => last(row.sources[0]) === i).length;
    const over = both.slice(0, Math.min(only, Math.ceil(both.length / 2)));
    for (const row of over) place(row, -PORT);
    for (const row of mine) if (!both.includes(row)) place(row);
    const readers = placed.filter(
      ({ row, pass }) =>
        pass === undefined && row.sources[0].reads.some((read) => read.hub === hub.key),
    );
    const y = readers.length > 0 ? mean(readers.map((reader) => reader.y)) : 0;
    lastHub = Math.max(y, lastPass + CLEAR, lastHub + HUB_STEP);
    hubY[hub.key] = round(lastHub);
    for (const row of both.slice(over.length)) place(row, PORT);
  });
  for (const row of rows) if (row.sources[0].reads.length === 0) place(row, 0);
  // A shared file is taller than a row, so level with the first row it starts above it.
  const top = Math.min(0, ...used.slice(0, 1).map((hub) => hubY[hub.key] - HUB_HEIGHT / 2));
  const bottom = Math.max(placed[placed.length - 1].y + height / 2, lastHub + HUB_HEIGHT / 2);
  const total = round(Math.max(bottom - top, NOTES_HEIGHT + 6));
  // Less than the notes' own box is tall: level with its middle.
  const down = (total - bottom - top) / 2;
  for (const item of placed) {
    item.y += down;
    if (item.pass !== undefined) item.pass += down;
  }
  for (const hub of used) hubY[hub.key] = round(hubY[hub.key] + down);
  const middle = round(total / 2);

  const edge = grouped ? 26 : 24;
  const hubEdge = grouped ? 42 : 40;
  // Lines that part on the way have no room for a label each. They run level under one label, then part.
  const fork = sources.some((source) => order(source).length > 1);
  const lines: PathLine[] = [];
  // The lines enter the notes in the order they come, so they do not cross on the way.
  const arriving = [...placed.flatMap(({ pass }) => pass ?? []), ...Object.values(hubY)].sort(
    (a, b) => a - b,
  );
  const gap = Math.min(16, (NOTES_HEIGHT - 28) / Math.max(1, arriving.length - 1));
  const enter = (y: number) =>
    round(middle + (arriving.indexOf(y) - (arriving.length - 1) / 2) * gap);
  for (const { row, y, pass } of placed) {
    const [source] = row.sources;
    const target = source.target;
    const from = round(pass === undefined ? y : 2 * y - pass);
    const reads = source.reads.filter((read) => hubY[read.hub] !== undefined);
    const hows = new Set(row.sources.flatMap((s) => s.reads.map((read) => read.how)));
    const label = reads.some((read) => read.stale)
      ? 'stale'
      : hows.size === 1
        ? { how: reads[0]?.how }
        : 'joined';
    reads.forEach((read, i) => {
      const to = hubY[read.hub];
      const bend = edge + (fork ? 12.5 : 11);
      lines.push({
        key: `${target}\0${read.hub}`,
        d: `M${edge} ${from} ${fork ? `H${edge + 9} ` : ''}C${bend} ${from} ${bend} ${to} ${hubEdge} ${to}`,
        tone: read.stale ? 'warn' : 'ok',
        label: i === 0 ? label : undefined,
        // On the curve while it is still near its own row, before the lines run together.
        x: edge + 6.1,
        y: fork ? from : round(from + (to - from) * 0.134),
      });
    });
    if (pass === undefined) continue;
    const way = own(source);
    const end = enter(pass);
    lines.push({
      key: target,
      d: `M${edge} ${pass} H62 C74 ${pass} 74 ${end} 78 ${end}`,
      tone: toneOf(way),
      label: way ?? 'none',
      x: (hubEdge + 62) / 2,
      y: pass,
    });
  }
  for (const hub of used) {
    const said = told(hub.path);
    const y = hubY[hub.key];
    const end = enter(y);
    lines.push({
      key: hub.key,
      d: `M62 ${y} C74 ${y} 74 ${end} 78 ${end}`,
      tone: toneOf(said),
      label: said ?? 'none',
      // Still near the height of its file there, so two long labels stay apart.
      x: 70,
      y: round(y + (end - y) * 0.216),
    });
  }
  return {
    height: total,
    rows: placed.map(({ row, y }) => ({
      key: row.key,
      targets: row.sources.map((s) => s.target),
      file: row.sources.length === 1 ? row.sources[0].file : '',
      y: round(y),
    })),
    hubs: used.map((hub) => ({ ...hub, y: hubY[hub.key] })),
    lines,
    grouped,
  };
}
