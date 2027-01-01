import type { GraphEdge, GraphNode, NoteGraph } from './noteGraph';

/** Up to this many notes go round the index in rings. More of them stand in discs, one for each folder. */
export const ORBIT_NOTES = 24;

/** The note in the middle and the rings round it: the further from the index, the further out. */
function ringsOf({ nodes, root, far }: NoteGraph) {
  // Without an index, the note that is linked with most is in the middle, if any is.
  const links = (n: GraphNode) => n.in.length + n.out.length;
  const busiest = nodes.reduce((a, b) => (links(b) > links(a) ? b : a));
  const middle = root >= 0 ? root : links(busiest) > 1 || nodes.length === 1 ? busiest.at : -1;
  const level = nodes.map((n) => (n.at === middle ? 0 : n.depth >= 0 ? Math.max(1, n.depth) : -1));
  const outer = middle < 0 ? 1 : Math.max(1, far) + 1;
  // A note that was replaced stands beside the one that replaced it.
  let ring = nodes.filter((n) => level[n.at] >= 0).map((n) => n.at);
  while (ring.length) {
    const next: number[] = [];
    for (const i of ring)
      for (const j of [...nodes[i].in, ...nodes[i].out]) {
        if (level[j] >= 0 || nodes[j].lost) continue;
        level[j] = root >= 0 ? Math.min(outer, level[i] + 1) : level[i] + 1;
        next.push(j);
      }
    ring = next;
  }
  const steps: GraphNode[][] = [];
  nodes.forEach((n, i) => {
    if (n.at !== middle) (steps[level[i] < 0 ? outer : level[i]] ??= []).push(n);
  });
  // One or two notes on a ring of their own leave the picture empty and to one side.
  const rings: GraphNode[][] = [];
  for (const step of steps.filter(Boolean)) {
    const last = rings.at(-1);
    if (last && last.length < 3) last.push(...step);
    else rings.push(step);
  }
  if (rings.length > 1 && rings.at(-1)!.length < 3) rings.at(-2)!.push(...rings.pop()!);
  return { center: nodes[middle], rings };
}

type Point = Pick<GraphNode, 'x' | 'y'>;
const side = (a: Point, b: Point, c: Point) =>
  (b.x - a.x) * (c.y - a.y) - (b.y - a.y) * (c.x - a.x);
const cross = (a: Point, b: Point, c: Point, d: Point) =>
  side(a, b, c) * side(a, b, d) < 0 && side(c, d, a) * side(c, d, b) < 0;

/** How far a point is from the line between two others. */
function fromLine(p: Point, a: Point, b: Point) {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const part = ((p.x - a.x) * dx + (p.y - a.y) * dy) / (dx * dx + dy * dy || 1);
  const at = Math.max(0, Math.min(1, part));
  return Math.hypot(p.x - a.x - at * dx, p.y - a.y - at * dy);
}

/** How hard the picture is to read: lines that cross or run through a dot, long lines, folders apart. */
function clutter(nodes: GraphNode[], edges: GraphEdge[], rings: GraphNode[][]) {
  let sum = 0;
  edges.forEach((e, i) => {
    const a = nodes[e.from];
    const b = nodes[e.to];
    sum += Math.hypot(a.x - b.x, a.y - b.y);
    for (let j = i + 1; j < edges.length; j++)
      if (cross(a, b, nodes[edges[j].from], nodes[edges[j].to])) sum += 400;
    for (const n of nodes) if (n !== a && n !== b && fromLine(n, a, b) < 26) sum += 600;
  });
  for (const ring of rings)
    ring.forEach((n, i) => {
      if (n.folder !== ring[(i + 1) % ring.length].folder) sum += 60;
    });
  return sum;
}

/**
 * Places a few notes evenly in rings round the index, in the order that reads best. Returns the rings,
 * which are drawn too: they hold a picture together that has few lines.
 */
export function placeInOrbits(graph: NoteGraph, tall: boolean) {
  const { nodes, edges } = graph;
  const { center, rings } = ringsOf(graph);
  if (center) Object.assign(center, { x: 0, y: 0 });
  const [wide, high] = tall ? [1, 1.8] : [1.5, 1];
  // The only ring can be wider, and without a middle it can be narrower.
  let radius = rings.length === 1 && center ? 28 : 0;
  const orbits = rings.map((ring) => {
    radius = Math.max(radius + (rings.length > 3 ? 84 : 112), (ring.length * 82) / (2 * Math.PI));
    return { rx: radius * wide, ry: radius * high };
  });
  // Each ring is the same on the left and on the right: with a note at the top, or a gap there.
  const turns = rings.map(() => 0);
  const put = (r: number) =>
    rings[r].forEach((n, i) => {
      const count = rings[r].length;
      const turn = -Math.PI / 2 + ((i + turns[r] / 2) / count) * 2 * Math.PI;
      // One alone is beside the middle, where a window has the most room.
      n.x = Math.cos(count === 1 && !tall ? 0 : turn) * orbits[r].rx;
      n.y = Math.sin(count === 1 && !tall ? 0 : turn) * orbits[r].ry;
    });
  rings.forEach((ring, r) => {
    ring.sort((a, b) => a.group - b.group || a.at - b.at);
    turns[r] = ring.length % 2 ? 0 : 1;
    put(r);
  });

  // Any change that makes it easier to read is kept, until none does. The notes are few.
  let best = clutter(nodes, edges, rings);
  const better = (r: number, change: () => void, back: () => void) => {
    change();
    put(r);
    const now = clutter(nodes, edges, rings);
    if (now < best - 0.01) {
      best = now;
      return true;
    }
    back();
    put(r);
    return false;
  };
  for (let round = 0, moved = true; moved && round < 12; round++) {
    moved = false;
    rings.forEach((ring, r) => {
      const flip = () => void (turns[r] = 1 - turns[r]);
      if (better(r, flip, flip)) moved = true;
      for (let k = 1; k < ring.length; k++) {
        const on = () => ring.push(...ring.splice(0, k));
        const off = () => ring.push(...ring.splice(0, ring.length - k));
        if (better(r, on, off)) moved = true;
      }
      for (let i = 0; i < ring.length; i++)
        for (let j = i + 1; j < ring.length; j++) {
          const swap = () => void ([ring[i], ring[j]] = [ring[j], ring[i]]);
          if (better(r, swap, swap)) moved = true;
        }
    });
  }
  return orbits;
}
