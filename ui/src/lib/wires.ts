/** The lines of the relation pictures: how they bend, and where the light on them starts. */

export const LIGHT_CYCLE = 240;

const round = (n: number) => Math.round(n * 10) / 10;

/** Level at both ends with one bend between. With `flat`, it runs level that far before it bends.
 *  Always the same commands, so a line can move with its boxes through a CSS transition of `d`. */
export function wire(x0: number, y0: number, x1: number, y1: number, flat = x0): string {
  const mid = round((flat + x1) / 2);
  return `M${round(x0)} ${round(y0)}H${round(flat)}C${mid} ${round(y0)} ${mid} ${round(y1)} ${round(x1)} ${round(y1)}`;
}

/** A spot on a line that bends right away, `t` of the way along its curve. */
export function wirePoint(x0: number, y0: number, x1: number, y1: number, t: number) {
  const u = 1 - t;
  const start = u ** 3 + 3 * u * u * t;
  const middle = 3 * u * t * ((x0 + x1) / 2);
  return { x: u ** 3 * x0 + middle + t ** 3 * x1, y: start * y0 + (1 - start) * y1 };
}

/** The length of a line made by `wire`. */
export function wireLength(d: string): number {
  const [x0, y0, flat, cx, , , y1, x1] = (d.match(/-?[\d.]+/g) ?? []).map(Number);
  let length = flat - x0;
  let [px, py] = [flat, y0];
  for (let i = 1; i <= 16; i++) {
    const t = i / 16;
    const u = 1 - t;
    const x = u ** 3 * flat + 3 * u * t * cx + t ** 3 * x1;
    const y = (u ** 3 + 3 * u * u * t) * y0 + (3 * u * t * t + t ** 3) * y1;
    length += Math.hypot(x - px, y - py);
    [px, py] = [x, y];
  }
  return length;
}

/**
 * How far into the cycle the light on line `i` of `n` starts. Lines that share an end are spread over
 * the whole cycle, measured from that end: in step, their lights would draw an arrowhead there.
 * `length` is the line's own when the shared end is its last one, 0 when it is its first.
 */
export function lightLag(i: number, n: number, length: number): number {
  const turn = i % 2 ? Math.ceil(n / 2) + (i >> 1) : i / 2;
  const at = (turn * LIGHT_CYCLE) / n - length;
  return round(((at % LIGHT_CYCLE) + LIGHT_CYCLE) % LIGHT_CYCLE);
}

/** A light lag for each line, by which end it shares with others. */
export function lightLags(lines: { from: string; to: string; d: string }[]): number[] {
  return lines.map((line) => {
    const ends = lines.filter((other) => other.to === line.to);
    const same = ends.length > 1 ? ends : lines.filter((other) => other.from === line.from);
    return lightLag(same.indexOf(line), same.length, ends.length > 1 ? wireLength(line.d) : 0);
  });
}
