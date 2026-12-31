import type { Dot, Frame } from './drawGraph';

type Box = [number, number, number, number];

/**
 * Names, the first in `order` first, and none on top of a dot or another name.
 * `rest` is where a note stands for this. Returns whether a name still has to change sides.
 */
export function drawNames(frame: Frame, order: Dot[], rest: (d: Dot) => number[]) {
  const { g, graph, dots, colours, w, h, k, at, lit, searching, size, toward } = frame;
  const { many, root } = graph;
  const shown = many ? [] : dots.filter((d) => d.out > 0.9);
  const spots = shown.map((d) => [d, ...rest(d)] as [Dot, number, number]);
  // Kept by the rows of the screen they are in: a name is compared only with those beside it.
  const taken = new Map<number, Box[]>();
  const rows = (b: Box) => [Math.floor(b[1] / 24), Math.floor(b[3] / 24)];
  const clear = (b: Box) =>
    !rows(b).some((row) =>
      taken.get(row)?.some((o) => b[0] < o[2] && b[2] > o[0] && b[1] < o[3] && b[3] > o[1]),
    );
  const take = (b: Box) => {
    for (const row of rows(b)) {
      const list = taken.get(row);
      if (list) list.push(b);
      else taken.set(row, [b]);
    }
  };
  let busy = false;
  g.textAlign = 'center';
  g.textBaseline = 'top';
  g.lineJoin = 'round';
  for (const d of order) {
    const { n } = d;
    const r = n.r * size;
    const strong = n.at === root || n.at === at;
    // The canvas has one font for all names, so it is set only when it changes.
    const font = `${strong ? 600 : 500} 12px ${colours.font}`;
    const must = lit
      ? lit.has(n.at) && (lit.size < 30 || !n.leaf || n.at === at)
      : searching && d.hit;
    const wanted =
      must ||
      (d.alpha > 0.6 &&
        (!many ||
          ((!n.leaf || k > 2.1) &&
            (n.in.length + n.out.length > 2 || k > 0.92) &&
            !(n.lost && k < 1.6))));
    const visible = d.out > 0.9 && d.sx > -60 && d.sx < w + 60 && d.sy > -30 && d.sy < h + 30;
    let to = 0;
    if (wanted && visible) {
      if (!d.width) {
        g.font = font;
        d.width = g.measureText(n.title).width;
      }
      const [x, y] = rest(d);
      const box = (above: boolean): Box => [
        x - d.width / 2 - 3,
        above ? y - r - 20 : y + r + 3,
        x + d.width / 2 + 3,
        above ? y - r - 3 : y + r + 20,
      ];
      const empty = (b: Box) =>
        !spots.some(
          ([o, sx, sy]) =>
            o !== d && sx > b[0] - 3 && sx < b[2] + 3 && sy > b[1] - 3 && sy < b[3] + 3,
        );
      const under = box(false);
      const over = box(true);
      const free = (b: Box) => clear(b) && empty(b);
      // On a ring the name is on the outside, where no lines run to the middle.
      const outside = graph.orbits.length > 0 && d.n.y < -1;
      const above = outside ? free(over) || !free(under) : !free(under) && free(over);
      const b = above ? over : under;
      if (n.at === at || (clear(b) && (must || above || empty(b)))) {
        take(b);
        // It changes sides only while it is out of sight.
        if (d.name < 0.1 || d.above === undefined) d.above = above;
        to = d.above === above ? 1 : 0;
        if (!to) busy = true;
      }
    }
    d.name = toward(d.name, to, 70);
    if (d.name < 0.03) continue;
    g.font = font;
    g.globalAlpha = d.name * Math.max(d.alpha, must ? 1 : 0);
    g.strokeStyle = colours.stage;
    g.lineWidth = 4;
    const y = d.above ? d.sy - r - 18 : d.sy + r + 5;
    g.strokeText(n.title, d.sx, y);
    g.fillStyle = strong ? colours.ink : colours.soft;
    g.fillText(n.title, d.sx, y);
  }
  return busy;
}
