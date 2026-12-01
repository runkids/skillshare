import { describe, expect, it } from 'vitest';
import { stackShifts } from './checkStack';

describe('stackShifts', () => {
  it('leaves every Agent in place while all are still being asked', () => {
    expect(stackShifts([false, false, false])).toEqual([0, 0, 0]);
  });

  it('stacks every Agent against the text once all have answered', () => {
    expect(stackShifts([true, true, true, true])).toEqual([36, 24, 12, 0]);
  });

  it('moves an Agent that answered past the ones still asked, to the stack by the text', () => {
    expect(stackShifts([false, true, false, false])).toEqual([0, 52, -26, -26]);
  });
});
