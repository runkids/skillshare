// Sizes from .ss-ask in styles/progress.css and AgentTile's `sm` frame.
const TILE = 20;
const GAP = 6;
const OVERLAP = 6;

/**
 * How far each Agent tile of a running check moves, in px toward the text after the row, so the
 * Agents still being asked stay apart and those that answered gather into one stack by the text,
 * each in its own order. Every tile keeps its place in the layout and only slides there.
 */
export function stackShifts(answered: boolean[]): number[] {
  const order = [...answered.keys()].sort((a, b) => Number(answered[a]) - Number(answered[b]));
  const shifts = answered.map(() => 0);
  let end = answered.length * (TILE + GAP) - GAP;
  order.reverse().forEach((i, k) => {
    const next = order[k - 1];
    if (next !== undefined) end -= answered[i] && answered[next] ? TILE - OVERLAP : TILE + GAP;
    else end -= TILE;
    shifts[i] = end - i * (TILE + GAP);
  });
  return shifts;
}
