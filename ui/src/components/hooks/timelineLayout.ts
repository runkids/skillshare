import { MOMENTS, cellHooks, type Timeline } from './hookTimeline';

/** Where things stand on the drawing, in its own pixels. */
export const G = {
  cardW: 200,
  cardH: 52,
  x0: 268,
  /** From one moment to the next: wider than a card, so the arrow between two has room. */
  step: 140,
  cellW: 122,
  momentY: 96,
  momentH: 36,
  laneTop: 172,
  lane: 90,
  pill: 26,
  row: 48,
  /** How high each loop's arc rises above the moments. */
  lift: { turn: 86, tool: 40 },
} as const;
/**
 * How far the bar reaches above the buttons' own strip while a walk plays, on screen: it grows from
 * between the two groups of buttons or, where they leave it no room, from above them.
 */
const BAR_REACH = { beside: 96, above: 146 } as const;
/** What fitting the view keeps clear of the drawing (usePanZoom.ts): at the sides, and above and below. */
const FIT = { sides: 64, ends: 104, least: 0.4, most: 1.3 } as const;

/**
 * The least height of the box for a bare drawing `h` tall: at the smallest view the whole of it then
 * stands clear of the bar. A shorter window scrolls the page instead of hiding rows under the bar.
 */
export const leastHeight = (h: number) => Math.ceil(h * FIT.least) + BAR_REACH.above + FIT.ends;

/**
 * The room to leave under the last row, in the drawing's pixels, so that the bar covers none of it
 * once the view is fitted to a box of `w` by `h`. The fit shrinks the drawing, room included, so the
 * room is what the bar's reach comes to at that scale.
 */
export function barRoom(
  box: { w: number; h: number },
  drawing: { w: number; h: number },
  beside: boolean,
) {
  const reach = beside ? BAR_REACH.beside : BAR_REACH.above;
  const byWidth = (reach * drawing.w) / Math.max(1, box.w - FIT.sides);
  // Fitted by height, the room is part of what is fitted: room = reach / ((h - ends) / (drawing + room)).
  const left = box.h - FIT.ends - reach;
  const byHeight = left > 0 ? (reach * drawing.h) / left : Infinity;
  // The view shrinks no further than `least`: past that the drawing is panned, and more room is no use.
  return Math.ceil(Math.min(reach / FIT.least, Math.max(reach / FIT.most, byWidth, byHeight)));
}
export const colX = (c: number) => G.x0 + c * G.step;

/** Rows from top to bottom: a lane per target as tall as its fullest point, then what is off the line. */
export function layoutOf(timeline: Timeline, room: number) {
  const hasOther = timeline.lanes.some((l) => l.other.length > 0);
  const cols = MOMENTS.length + (hasOther ? 1 : 0);
  let y: number = G.laneTop;
  const lanes = timeline.lanes.map((lane) => {
    const most = Math.max(
      1,
      cellHooks(lane.other).length,
      ...lane.cells.map((c) => (c ? cellHooks(c).length : 0)),
    );
    const top = y;
    y += Math.max(G.lane, 64 + most * G.pill);
    return { lane, y: top };
  });
  const guides = y - 10;
  const off = timeline.off.map((lane) => {
    const top = y;
    y += G.row;
    return { lane, y: top };
  });
  const unused = timeline.unused.length > 0 ? y : null;
  if (unused !== null) y += G.row;
  return { cols, hasOther, lanes, guides, off, unused, w: colX(cols - 1) + 96, h: y + 8 + room };
}
