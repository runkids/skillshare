import { describe, expect, it } from 'vitest';
import type { HookPill, Timeline, TimelineLane } from './hookTimeline';
import { G, barRoom, colX, layoutOf, leastHeight } from './timelineLayout';

const pill = (name: string): HookPill => ({ name, off: false, broken: false, only: '', runs: [] });
const lane = (key: string, here: string[], other: string[] = []): TimelineLane => ({
  key,
  agent: key,
  hooks: [...here, ...other],
  cells: [[{ name: 'Start', description: '', pills: here.map(pill) }], null],
  other: other.length ? [{ name: 'Odd', description: '', pills: other.map(pill) }] : [],
  rest: [],
  timeoutUnit: 'seconds',
});
const timeline = (over: Partial<Timeline>): Timeline => ({
  lanes: [],
  off: [],
  unused: [],
  ...over,
});

describe('layoutOf', () => {
  it('makes a lane as tall as its fullest point and starts the next one under it', () => {
    const { lanes } = layoutOf(timeline({ lanes: [lane('a', ['1', '2', '3']), lane('b', [])] }), 0);
    expect(lanes.map((l) => l.y)).toEqual([G.laneTop, G.laneTop + 64 + 3 * G.pill]);
  });

  it('adds a column only when a hook sits on an event that is none of the moments', () => {
    const plain = layoutOf(timeline({ lanes: [lane('a', ['1'])] }), 0);
    const more = layoutOf(timeline({ lanes: [lane('a', ['1'], ['2'])] }), 0);
    expect([plain.hasOther, more.hasOther]).toEqual([false, true]);
    expect(more.w - plain.w).toBe(colX(1) - colX(0));
    expect(more.h).toBe(plain.h);
  });

  it('puts what is off the line under the lanes, then the targets with no hook, then room for the bar', () => {
    const off = { key: 'omp', agent: 'omp', kind: 'code' as const, hooks: [] };
    const {
      off: rows,
      unused,
      guides,
      h,
    } = layoutOf(timeline({ lanes: [lane('a', ['1'])], off: [off], unused: ['x'] }), 100);
    const end = G.laneTop + G.lane;
    expect([guides, rows[0].y, unused, h]).toEqual([
      end - 10,
      end,
      end + G.row,
      end + 2 * G.row + 108,
    ]);
  });
});

describe('barRoom', () => {
  // What the view's fit does with a drawing (usePanZoom.ts).
  const scale = (box: { w: number; h: number }, w: number, h: number) =>
    Math.min((box.w - 64) / w, (box.h - 104) / h, 1.3);

  it.each([
    ['fitted by height', { w: 1200, h: 620 }, { w: 1100, h: 700 }, true, 96],
    ['fitted by width', { w: 900, h: 900 }, { w: 1300, h: 500 }, false, 146],
    ['shown larger than drawn', { w: 2400, h: 1400 }, { w: 1100, h: 500 }, true, 96],
  ])('keeps the bar off the drawing when it is %s', (_, box, drawing, beside, reach) => {
    const room = barRoom(box, drawing, beside);
    const k = scale(box, drawing.w, drawing.h + room);
    expect(room * k).toBeGreaterThanOrEqual(reach - 1);
    expect(room * k).toBeLessThan(reach + 12);
  });

  it('clears the bar at the smallest view in a box of the least height', () => {
    const drawing = { w: 1300, h: 900 };
    const box = { w: 700, h: leastHeight(drawing.h) };
    const room = barRoom(box, drawing, false);
    const k = Math.max(0.4, scale(box, drawing.w, drawing.h + room));
    expect((drawing.h + room) * k).toBeLessThanOrEqual(box.h - 104 + 1);
    expect(room * k).toBeGreaterThanOrEqual(146 - 1);
  });

  it('asks for no more than the smallest view can use in a box too short for the bar', () => {
    expect(barRoom({ w: 900, h: 150 }, { w: 1100, h: 500 }, false)).toBe(365);
  });
});
