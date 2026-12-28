import { KINDS, fits, type Group, type Kind, type RelationMap } from './mapModel';

/** The map in its own pixels; zooming scales the whole of it. */
export const MAP = {
  w: 1200,
  top: 36,
  source: { x: 0, w: 172, h: 46 },
  kind: { x: 252, w: 236, h: 56, step: 91 },
  dest: { x: 936, w: 264 },
} as const;

export const SOURCES = ['skills', 'agents', 'extras', 'config'] as const;
export type Source = (typeof SOURCES)[number];
export const FEEDS: Record<Source, Kind[]> = {
  skills: ['skill'],
  agents: ['agent'],
  extras: ['extra'],
  config: ['mcp', 'hooks', 'plugin'],
};

export interface Edge {
  id: string;
  /** `s:` a source, `k:` a kind, `d:` a card on the right. */
  from: string;
  to: string;
  kind: Kind;
  /** Between the library and the destinations. */
  out: boolean;
  d: string;
  /** Where its label sits: near the library, or near the destination. */
  near: [number, number];
  far: [number, number];
}

export interface MapLayout {
  /** Of the map at rest. A library moved beside a card may reach below it. */
  h: number;
  cardH: number;
  /** How far down the sources and the library have moved. */
  lift: number;
  kindY: Record<Kind, number>;
  sourceY: Record<Source, number>;
  /** By the id of the group on the card. */
  destY: Map<string, number>;
  edges: Edge[];
}

function curve(x0: number, y0: number, x1: number, y1: number, bend: number) {
  const at = (s: number): [number, number] => {
    const m = 1 - s;
    return [
      Math.round(
        m ** 3 * x0 + 3 * m * m * s * (x0 + bend) + 3 * m * s * s * (x1 - bend) + s ** 3 * x1,
      ),
      Math.round(m ** 3 * y0 + 3 * m * m * s * y0 + 3 * m * s * s * y1 + s ** 3 * y1),
    ];
  };
  return {
    d: `M ${x0} ${y0} C ${x0 + bend} ${y0} ${x1 - bend} ${y1} ${x1} ${y1}`,
    near: at(0.27),
    far: at(0.73),
  };
}

/** The middle of a card's edge, shifted so lines at one card stay 8px apart, or as far as they fit. */
const port = (i: number, count: number, y: number, h: number) =>
  y + h / 2 + (i - (count - 1) / 2) * Math.min(8, (h - 16) / Math.max(1, count - 1));

export function mapLayout(map: RelationMap, groups: Group[], shared: boolean, lift = 0): MapLayout {
  const { top, source, kind, dest } = MAP;
  const kindY = Object.fromEntries(KINDS.map((k, i) => [k, top + lift + i * kind.step])) as Record<
    Kind,
    number
  >;
  const least = top + (KINDS.length - 1) * kind.step + kind.h + 4;
  const cardH = shared ? 60 : 66;
  const count = groups.length;
  const step =
    count > 1
      ? Math.max(cardH + 8, Math.min(shared ? 76 : 98, (least - top - 4 - cardH) / (count - 1)))
      : 0;
  const tall = (count - 1) * step + cardH;
  const first = Math.max(top, Math.round(top + (least - top - 4 - tall) / 2));
  const destY = new Map(groups.map((g, i) => [g.id, Math.round(first + i * step)]));
  const sourceY = Object.fromEntries(
    SOURCES.map((s) => {
      const ys = FEEDS[s].map((k) => kindY[k]);
      return [s, (ys[0] + ys[ys.length - 1] + kind.h) / 2 - source.h / 2];
    }),
  ) as Record<Source, number>;

  const edges: Edge[] = [];
  for (const s of SOURCES)
    FEEDS[s].forEach((k, i) => {
      const y0 = port(i, FEEDS[s].length, sourceY[s], source.h);
      edges.push({
        id: `s:${s}>k:${k}`,
        from: `s:${s}`,
        to: `k:${k}`,
        kind: k,
        out: false,
        ...curve(source.x + source.w, y0, kind.x, kindY[k] + kind.h / 2, 38),
      });
    });
  const meets = (k: Kind, g: Group) => g.dests.some((d) => fits(map, k, d));
  for (const k of KINDS) {
    const outs = groups.filter((g) => meets(k, g));
    outs.forEach((g, i) => {
      const ins = KINDS.filter((other) => meets(other, g));
      edges.push({
        id: `k:${k}>d:${g.id}`,
        from: `k:${k}`,
        to: `d:${g.id}`,
        kind: k,
        out: true,
        ...curve(
          kind.x + kind.w,
          port(i, outs.length, kindY[k], kind.h),
          dest.x,
          port(ins.indexOf(k), ins.length, destY.get(g.id)!, cardH),
          170,
        ),
      });
    });
  }
  return { h: Math.max(least, first + tall + 4), cardH, lift, kindY, sourceY, destY, edges };
}

/** One card and what reaches it, brought together so both can be read at once. */
export interface Focus {
  id: string;
  lift: number;
  /** The rows to show, and the middle of the card. */
  top: number;
  bottom: number;
  middle: number;
}

/** Puts the kinds that reach a card beside it. They only ever move down: above the map is nothing. */
export function besideCard(layout: MapLayout, id: string, kinds: Kind[]): Focus | null {
  const y = layout.destY.get(id);
  if (y === undefined) return null;
  const middle = y + layout.cardH / 2;
  const ends = (rows: [number, number][]) => ({
    top: Math.min(...rows.map(([from]) => from)),
    bottom: Math.max(...rows.map(([, to]) => to)),
  });
  const card: [number, number] = [y, y + layout.cardH];
  if (kinds.length === 0) return { id, lift: 0, ...ends([card]), middle };
  const rows = kinds.map((k): [number, number] => {
    const from = layout.kindY[k] - layout.lift;
    return [from, from + MAP.kind.h];
  });
  const library = ends(rows);
  const lift = Math.max(0, Math.round(middle - (library.top + library.bottom) / 2));
  const sources = SOURCES.filter((s) => FEEDS[s].some((k) => kinds.includes(k)));
  const moved = [
    ...rows,
    ...sources.map((s): [number, number] => {
      const from = layout.sourceY[s] - layout.lift;
      return [from, from + MAP.source.h];
    }),
  ].map(([from, to]): [number, number] => [from + lift, to + lift]);
  return { id, lift, ...ends([card, ...moved]), middle };
}
