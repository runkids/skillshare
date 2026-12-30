import { describe, expect, it } from 'vitest';
import { joinBatchErrors } from './batchErrors';

describe('joinBatchErrors', () => {
  it('says a shared reason once and shortens a long list of names', () => {
    const left = Array.from({ length: 7 }, (_, i) => ({ name: `s${i}`, error: 'not attempted' }));
    expect(joinBatchErrors([{ name: 'a', error: 'no space' }, ...left])).toBe(
      'a: no space; s0, s1, s2, s3, s4 +2: not attempted',
    );
  });
});
