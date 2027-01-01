/** The keys to draw: those there now, and after its old neighbour each one that has just gone. */
export function keepOrder(before: readonly string[], now: readonly string[]): string[] {
  const order = [...now];
  before.forEach((key, i) => {
    if (order.includes(key)) return;
    order.splice(i === 0 ? 0 : order.indexOf(before[i - 1]) + 1, 0, key);
  });
  return order;
}
