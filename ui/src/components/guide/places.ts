import type { Shot, Spot } from './Stage';

/** The last shot whose step has come. */
export const shotAt = (step: number, shots: [from: number, shot: Shot][]) =>
  shots.filter(([from]) => step >= from).at(-1)![1];

/** Where three tools stand by a source at 0,0: beside it, or on a phone below it. */
export function fan(tall: boolean, top = 100) {
  const tools: Spot[] = tall
    ? [
        [24, 220],
        [24, 340],
        [24, 460],
      ]
    : [
        [600, -150],
        [600, 0],
        [600, 150],
      ];
  const lines = tools.map(([x, y]) =>
    tall
      ? `M-162 ${top}V${y - 18}Q-162 ${y} -148 ${y}H${x - 170}`
      : `M171 0C295 0 300 ${y} ${x - 172} ${y}`,
  );
  return { tools, lines };
}
