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
   *  guidance that needs a look, or none at all. */
  label: { how: string } | { way: MemoryUpdateMode } | 'joined' | 'stale' | 'broken' | 'none';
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

const round = (n: number) => Math.round(n * 10) / 10;
const mean = (list: number[]) => list.reduce((a, b) => a + b, 0) / list.length;

/** Which target reads which file, and how it gets to the notes, as a picture 100 units wide. */
export function readingPath(
  sources: PathSource[],
  hubs: PathHub[],
  guidance: MemoryGuidanceTarget[],
): PathPicture {
  const used = hubs.filter((hub) => sources.some((s) => s.reads.some((r) => r.hub === hub.key)));
  const rank = (source: PathSource) => {
    const at = used.findIndex((hub) => hub.key === source.reads[0]?.hub);
    return at < 0 ? used.length : at;
  };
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
  for (const source of [...sources].sort((a, b) => rank(a) - rank(b))) {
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
  const total = Math.max(rows.length * step - (step - height), used.length * HUB_STEP, 78);
  const top = (total - (rows.length * step - (step - height))) / 2;
  const rowY = (i: number) => round(top + i * step + height / 2);
  const middle = round(total / 2);
  // Each shared file sits beside its readers, kept clear of the one above.
  const hubY: Record<string, number> = {};
  used.forEach((hub, i) => {
    const readers = rows.flatMap((row, at) =>
      row.sources[0].reads.some((read) => read.hub === hub.key) ? [rowY(at)] : [],
    );
    const above = i > 0 ? hubY[used[i - 1].key] + HUB_STEP : HUB_STEP / 2;
    const last = total - (used.length - 1 - i) * HUB_STEP - HUB_STEP / 2;
    hubY[hub.key] = round(
      used.length === 1 ? mean(readers) : Math.min(last, Math.max(above, mean(readers))),
    );
  });

  const edge = grouped ? 26 : 24;
  const hubEdge = grouped ? 42 : 40;
  const lines: PathLine[] = [];
  rows.forEach((row, i) => {
    const [source] = row.sources;
    const y = rowY(i);
    const target = source.target;
    for (const read of source.reads) {
      const to = hubY[read.hub];
      if (to === undefined) continue;
      const hows = new Set(row.sources.map((s) => s.reads.find((r) => r.hub === read.hub)?.how));
      lines.push({
        key: `${target}\0${read.hub}`,
        d: `M${edge} ${y} C${edge + 8} ${y} ${edge + 8} ${to} ${hubEdge} ${to}`,
        tone: read.stale ? 'warn' : 'ok',
        label: read.stale ? 'stale' : hows.size === 1 ? { how: read.how } : 'joined',
        x: (edge + hubEdge) / 2,
        y: round((y + to) / 2),
      });
    }
    const way = own(source);
    if (source.reads.length > 0 && !way) return;
    const end = round(middle + (used.length > 0 ? 20 : 0));
    lines.push({
      key: target,
      d: `M${edge} ${y} C52 ${y} 62 ${y} 78 ${end}`,
      tone: toneOf(way),
      label: way ?? 'none',
      x: 55,
      y: round((y * 7 + end) / 8),
    });
  });
  const direct = rows.some((row) => row.sources[0].reads.length === 0);
  for (const hub of used) {
    const said = told(hub.path);
    const y = hubY[hub.key];
    const end = round(middle - (direct ? 12 : 0));
    lines.push({
      key: hub.key,
      d: `M62 ${y} C70 ${y} 70 ${end} 78 ${end}`,
      tone: toneOf(said),
      label: said ?? 'none',
      x: 70,
      y: round((y + end) / 2),
    });
  }
  return {
    height: total,
    rows: rows.map((row, i) => ({
      key: row.key,
      targets: row.sources.map((s) => s.target),
      file: row.sources.length === 1 ? row.sources[0].file : '',
      y: rowY(i),
    })),
    hubs: used.map((hub) => ({ ...hub, y: hubY[hub.key] })),
    lines,
    grouped,
  };
}
