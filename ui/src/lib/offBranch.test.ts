import { describe, expect, it } from 'vitest';
import { offBranch } from './offBranch';

describe('offBranch', () => {
  it('reads both branches from the dashboard update reason', () => {
    expect(offBranch('checked out feature/x, tracking main; switch back to update it')).toEqual({
      branch: 'feature/x',
      tracked: 'main',
    });
  });

  it('reads a detached HEAD without a checked-out branch', () => {
    expect(offBranch('detached HEAD, tracking dev')).toEqual({ branch: undefined, tracked: 'dev' });
  });

  it('leaves other messages alone', () => {
    expect(offBranch('has uncommitted changes (use force to discard)')).toBeUndefined();
  });
});
