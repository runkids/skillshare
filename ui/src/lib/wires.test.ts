import { expect, it } from 'vitest';
import { LIGHT_CYCLE, lightLags, wire, wireLength } from './wires';

it('measures a level line and a bent one', () => {
  expect(wireLength(wire(10, 50, 110, 50))).toBeCloseTo(100);
  expect(wireLength(wire(0, 0, 100, 100, 20))).toBeGreaterThan(Math.hypot(80, 100) + 20);
});

it('keeps the lights apart at the end that several lines share', () => {
  const lines = [0, 60, 130, 200].map((y) => ({
    from: `t${y}`,
    to: 'hub',
    d: wire(0, y, 160, 90, 84),
  }));
  const arriving = lightLags(lines)
    .map((lag, i) => (lag + wireLength(lines[i].d)) % LIGHT_CYCLE)
    .sort((a, b) => a - b);
  const gaps = arriving.map((at, i) => (arriving[i + 1] ?? arriving[0] + LIGHT_CYCLE) - at);
  for (const gap of gaps) expect(gap).toBeCloseTo(LIGHT_CYCLE / 4, 0);
});
