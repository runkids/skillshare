import {
  KINDS,
  SOURCES,
  feedsOf,
  fits,
  type Group,
  type Kind,
  type RelationMap,
  type Source,
} from './mapModel';

/** The map in its own pixels; zooming scales the whole of it. */
export const MAP = {
  w: 1200,
  top: 36,
  source: { x: 0, w: 172, h: 52, gap: 14 },
  /** `low` and `near` are the height of a kind with nothing in it, and the gap after it. */
  kind: { x: 252, w: 236, h: 56, gap: 35, low: 36, near: 16 },
  dest: { x: 936, w: 264 },
} as const;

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
  /** Places for its count at rest, the first choice first. */
  spots: [number, number][];
}

export interface MapLayout {
  /** Of the map at rest. A library moved beside a card may reach below it. */
  h: number;
  cardH: number;
  /** A kind with nothing in it takes a short row. */
  kindH: Record<Kind, number>;
  /** How far down the sources and the library have moved. */
  lift: number;
  kindY: Record<Kind, number>;
  /** The sources that bring something, and the kinds each brings. */
  sources: Source[];
  feeds: Record<Source, Kind[]>;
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
    spots: [0.73, 0.82, 0.64, 0.9, 0.55].map(at),
  };
}

/**
 * An arrow from one card to another in the same column, beside their outer edge. They all run along
 * one upright, so many of them read as one line with branches.
 */
export function besideCards(from: number, to: number, cardH: number) {
  const x = MAP.dest.x + MAP.dest.w;
  const [y0, y1] = [from + cardH / 2, to + cardH / 2];
  const [up, r] = [x + 20, 8];
  const turn = y1 > y0 ? r : -r;
  // The tip stays clear of a card's shadow.
  const tip = x + 5;
  return (
    `M ${x} ${y0} H ${up - r} Q ${up} ${y0} ${up} ${y0 + turn} V ${y1 - turn} ` +
    `Q ${up} ${y1} ${up - r} ${y1} H ${tip} M ${tip + 5} ${y1 - 4} L ${tip} ${y1} L ${tip + 5} ${y1 + 4}`
  );
}

/** The middle of a card's edge, shifted so lines at one card stay 8px apart, or as far as they fit. */
const port = (i: number, count: number, y: number, h: number) =>
  y + h / 2 + (i - (count - 1) / 2) * Math.min(8, (h - 16) / Math.max(1, count - 1));

export function mapLayout(map: RelationMap, groups: Group[], shared: boolean, lift = 0): MapLayout {
  const { top, source, kind, dest } = MAP;
  const empty = (k: Kind) => map.items[k].length === 0;
  const kindH = Object.fromEntries(KINDS.map((k) => [k, empty(k) ? kind.low : kind.h])) as Record<
    Kind,
    number
  >;
  const kindY = {} as Record<Kind, number>;
  let next = top + lift;
  for (const k of KINDS) {
    kindY[k] = next;
    next += kindH[k] + (empty(k) ? kind.near : kind.gap);
  }
  const last = KINDS[KINDS.length - 1];
  const least = kindY[last] - lift + kindH[last] + 4;
  const cardH = 58;
  const count = groups.length;
  const step =
    count > 1
      ? Math.max(cardH + 8, Math.min(shared ? 70 : 86, (least - top - 4 - cardH) / (count - 1)))
      : 0;
  const tall = (count - 1) * step + cardH;
  const first = Math.max(top, Math.round(top + (least - top - 4 - tall) / 2));
  const destY = new Map(groups.map((g, i) => [g.id, Math.round(first + i * step)]));
  const feeds = feedsOf(map);
  const sources = SOURCES.filter((s) => feeds[s].length > 0);
  // Each stands beside the kinds it brings, and below the one before it.
  const sourceY = {} as Record<Source, number>;
  let free = -Infinity;
  for (const s of sources) {
    const fed = feeds[s];
    const end = fed[fed.length - 1];
    const beside = (kindY[fed[0]] + kindY[end] + kindH[end]) / 2 - source.h / 2;
    sourceY[s] = Math.round(Math.max(beside, free));
    free = sourceY[s] + source.h + source.gap;
  }

  const edges: Edge[] = [];
  for (const s of sources)
    feeds[s].forEach((k, i) => {
      const y0 = port(i, feeds[s].length, sourceY[s], source.h);
      const into = sources.filter((other) => feeds[other].includes(k));
      edges.push({
        id: `s:${s}>k:${k}`,
        from: `s:${s}`,
        to: `k:${k}`,
        kind: k,
        out: false,
        ...curve(
          source.x + source.w,
          y0,
          kind.x,
          port(into.indexOf(s), into.length, kindY[k], kindH[k]),
          38,
        ),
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
          port(i, outs.length, kindY[k], kindH[k]),
          dest.x,
          port(ins.indexOf(k), ins.length, destY.get(g.id)!, cardH),
          170,
        ),
      });
    });
  }
  return {
    h: Math.max(least, first + tall + 4),
    cardH,
    kindH,
    lift,
    kindY,
    sources,
    feeds,
    sourceY,
    destY,
    edges,
  };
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
    return [from, from + layout.kindH[k]];
  });
  const library = ends(rows);
  const lift = Math.max(0, Math.round(middle - (library.top + library.bottom) / 2));
  const sources = layout.sources.filter((s) => layout.feeds[s].some((k) => kinds.includes(k)));
  const moved = [
    ...rows,
    ...sources.map((s): [number, number] => {
      const from = layout.sourceY[s] - layout.lift;
      return [from, from + MAP.source.h];
    }),
  ].map(([from, to]): [number, number] => [from + lift, to + lift]);
  return { id, lift, ...ends([card, ...moved]), middle };
}

/** Where each line's count goes: moved along the line when it would cover one already placed. */
export function chipSpots(edges: Edge[], w = 36, h = 22): Map<string, [number, number]> {
  const placed: [number, number][] = [];
  const clear = ([x, y]: [number, number]) =>
    !placed.some(([px, py]) => Math.abs(px - x) < w && Math.abs(py - y) < h);
  return new Map(
    edges.map((edge) => {
      const spot = edge.spots.find(clear) ?? edge.spots[0];
      placed.push(spot);
      return [edge.id, spot];
    }),
  );
}

/** Where a menu opens in the map's box: below its card or label, or above it in the lower half. */
export interface Anchor {
  x: number;
  top?: number;
  bottom?: number;
  room: number;
}

/** Room a menu needs below what opened it before it opens above it instead. */
const MENU_ROOM = 340;

/** Where a menu of `width` opens for something that spans `y0` to `y1` at `x` on the map. */
export function anchorIn(
  toBox: (x: number, y: number) => { x: number; y: number; w: number; h: number },
  x: number,
  y0: number,
  y1: number,
  width: number,
): Anchor {
  const below = toBox(x, y1);
  const above = toBox(x, y0);
  const half = width / 2 + 12;
  const at = Math.max(half, Math.min(below.w - half, below.x));
  const room = below.h - Math.max(0, below.y) - 20;
  return room >= MENU_ROOM || room >= above.y
    ? { x: at, top: Math.max(8, below.y + 8), room: Math.max(160, room) }
    : { x: at, bottom: Math.max(8, below.h - above.y + 8), room: Math.max(160, above.y - 20) };
}
