/**
 * The items a logo stack draws, and how many fell past `max`. No `max` draws them all. With
 * `showRest`, one item past `max` is drawn instead of a "+1", which takes about its room.
 */
export function splitStack<T>(items: readonly T[], max = items.length, showRest = false) {
  const n = showRest && items.length === max + 1 ? items.length : max;
  return { shown: items.slice(0, n), rest: Math.max(0, items.length - n) };
}
