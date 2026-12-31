import { COLOURS, FOLDER_COLOURS } from './noteGraph';
import type { GraphEdge, GraphNode, NoteGraph } from './noteGraph';

/** A note as it is drawn now, on its way to where it rests. */
export interface Dot {
  n: GraphNode;
  x: number;
  y: number;
  vx: number;
  vy: number;
  /** On the screen. */
  sx: number;
  sy: number;
  /** How far it has come out of the index, 0 to 1. */
  out: number;
  /** How clearly it shows, and its name. */
  alpha: number;
  name: number;
  /** Under the pointer or picked. */
  hot: number;
  /** Shown as one nothing leads to. */
  missed: number;
  /** What the search asks for. */
  hit: boolean;
  /** The name stands over the dot. */
  above?: boolean;
  width: number;
}

export interface Colours {
  ink: string;
  soft: string;
  stage: string;
  surface: string;
  warn: string;
  accent: string;
  wire: string;
  other: string;
  folders: string[];
  font: string;
}

/** An edge, and when it was first drawn. */
export type Line = GraphEdge & { born: number };

/** What one picture is drawn from. */
export interface Frame {
  g: CanvasRenderingContext2D;
  graph: NoteGraph;
  dots: Dot[];
  colours: Colours;
  w: number;
  h: number;
  /** The zoom, and how large a dot is at it. */
  k: number;
  size: number;
  now: number;
  /** The note under the pointer or picked, and the picked one; -1 for none. */
  at: number;
  picked: number;
  /** That note and the ones it is linked with. */
  lit: Set<number> | null;
  searching: boolean;
  /** How many steps the walk has gone, or -1 without one. */
  walk: number;
  /** The folders shown alone. */
  folders: string[];
  /** The links may have changed since, so no note is drawn as lost. */
  stale: boolean;
  /** From the notes to the screen. */
  place: (p: { x: number; y: number }) => number[];
  /** A value on its way to another one. Asks for a next picture until it is there. */
  toward: (from: number, to: number, ms: number) => number;
}

/** Colours as the browser works them out, so that any theme's value can be drawn. */
export function readColours(parent: HTMLElement): Colours {
  const probe = document.createElement('span');
  probe.className = 'ss-graph-ink';
  parent.append(probe);
  const style = getComputedStyle(probe);
  const of = (value: string) => {
    probe.style.color = value;
    return style.color;
  };
  const colours = {
    ink: of('var(--ink)'),
    soft: of('var(--ink-2)'),
    stage: of('var(--stage)'),
    surface: of('var(--surface)'),
    warn: of('var(--warn)'),
    accent: of('var(--accent)'),
    wire: of('var(--wire)'),
    other: of('var(--other)'),
    folders: FOLDER_COLOURS.map((name) => of(`var(${name})`)),
    font: style.fontFamily,
  };
  probe.remove();
  return colours;
}

/** The rings a few notes stand on, `open` of the way out. */
export function drawRings(frame: Frame, open: number) {
  const { g, graph, colours, k, lit, searching, folders, place } = frame;
  const [cx, cy] = place({ x: 0, y: 0 });
  g.strokeStyle = colours.wire;
  g.lineWidth = 1;
  g.globalAlpha =
    Math.max(0, Math.min(1, open)) * (lit || searching || folders.some(Boolean) ? 0.22 : 0.45);
  for (const { rx, ry } of graph.orbits) {
    g.beginPath();
    g.ellipse(cx, cy, Math.max(0, rx * k * open), Math.max(0, ry * k * open), 0, 0, 2 * Math.PI);
    g.stroke();
  }
}

/** The links, and how far a walk has come along them. Returns whether a new one is still growing. */
export function drawLines(frame: Frame, lines: Line[]) {
  const { g, graph, dots, colours, now, at, lit, walk, folders } = frame;
  const { many } = graph;
  let busy = false;
  for (const e of lines) {
    const a = dots[e.from];
    const b = dots[e.to];
    const out = Math.min(a.out, b.out);
    if (out < 0.02) continue;
    const grown = Math.min(1, (now - e.born) / 420);
    if (grown < 1) busy = true;
    const line = (part: number) => {
      g.beginPath();
      g.moveTo(a.sx, a.sy);
      g.lineTo(a.sx + (b.sx - a.sx) * part, a.sy + (b.sy - a.sy) * part);
      g.stroke();
    };
    const mine = e.from === at || e.to === at;
    const crowded = mine && lit!.size > 30;
    g.globalAlpha =
      Math.min(a.alpha, b.alpha) *
      out *
      (crowded ? 0.42 : many && !mine ? (b.n.leaf ? 0.6 : 0.8) : 0.9);
    g.strokeStyle = mine ? colours.soft : colours.wire;
    g.lineWidth = mine ? (crowded ? 0.8 : 1.6) : many ? 0.7 : 1.1;
    g.setLineDash(e.old ? [3, 5] : []);
    line(1 - Math.pow(1 - grown, 3));
    g.setLineDash([]);
    // A shared line is walked from the end that is nearer to the index.
    const [from, to] = b.n.via === e.from ? [a, b] : a.n.via === e.to ? [b, a] : [];
    if (walk < 0 || !from || !to || walk <= from.n.depth) continue;
    const p = Math.min(1, walk - from.n.depth);
    const part = p < 0.5 ? 4 * p * p * p : 1 - Math.pow(-2 * p + 2, 3) / 2;
    g.globalAlpha =
      (many ? 0.55 : 1) * (lit || folders.some(Boolean) ? Math.min(a.alpha, b.alpha) : 1);
    g.strokeStyle = colours.accent;
    g.lineWidth = many ? 1 : 2;
    g.beginPath();
    g.moveTo(from.sx, from.sy);
    g.lineTo(from.sx + (to.sx - from.sx) * part, from.sy + (to.sy - from.sy) * part);
    g.stroke();
  }
  return busy;
}

export function drawDots(frame: Frame) {
  const { g, graph, dots, colours, w, h, k, picked, size, folders, stale } = frame;
  const { many, root } = graph;
  const colourOf = ({ folder, group }: GraphNode) => {
    if (group < 0) return colours.ink;
    if (group < COLOURS) return colours.folders[group];
    return folders.includes(folder) ? colours.ink : colours.other;
  };
  const circle = (x: number, y: number, r: number) => {
    g.beginPath();
    g.arc(x, y, r, 0, 2 * Math.PI);
  };
  const seen = (d: Dot, by: number) => d.sx > -by && d.sy > -by && d.sx < w + by && d.sy < h + by;
  for (const d of dots) {
    if (!seen(d, 30)) continue;
    const { n, sx, sy, alpha } = d;
    const r = (4.5 + (n.r * size - 4.5) * d.out) * (1 + 0.32 * d.hot);
    const colour = colourOf(n);
    const halo = Math.max(d.hot, n.at === picked ? 1 : 0);
    g.fillStyle = colour;
    if (halo > 0.02) {
      g.globalAlpha = alpha * 0.16 * halo;
      circle(sx, sy, r + 7);
      g.fill();
    }
    g.globalAlpha = alpha;
    circle(sx, sy, r);
    if (n.lost && !stale) {
      g.fillStyle = colours.surface;
      g.fill();
      g.strokeStyle = d.missed > 0.5 ? colours.warn : colour;
      g.lineWidth = many ? 1.1 : 1.7;
      g.setLineDash(many ? [] : [3, 2.6]);
      g.stroke();
      g.setLineDash([]);
      if (d.missed > 0.02 && d.missed < 0.98) {
        g.globalAlpha = (1 - d.missed) * 0.7;
        circle(sx, sy, r + d.missed * 14);
        g.stroke();
      }
    } else if (n.past) {
      g.fillStyle = colours.surface;
      g.fill();
      g.globalAlpha = alpha * 0.55;
      g.fillStyle = colour;
      g.fill();
    } else {
      g.fill();
      if (n.at === root) {
        g.strokeStyle = colours.surface;
        g.lineWidth = 2;
        circle(sx, sy, Math.max(1, r - 3.5));
        g.stroke();
      }
    }
    if (n.due && (!many || k > 1)) {
      g.globalAlpha = alpha * d.out;
      for (const [ring, fill] of [
        [3.6, colours.surface],
        [2.5, colours.warn],
      ] as const) {
        circle(sx + r * 0.75, sy - r * 0.75, ring);
        g.fillStyle = fill;
        g.fill();
      }
    }
  }
}
