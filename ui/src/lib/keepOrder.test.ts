import { describe, expect, it } from 'vitest';
import { keepOrder } from './keepOrder';

describe('keepOrder', () => {
  it('leaves a key that went where it was', () => {
    expect(keepOrder(['a', 'b', 'c'], ['a', 'c'])).toEqual(['a', 'b', 'c']);
  });

  it('keeps several that went together in their order', () => {
    expect(keepOrder(['a', 'b', 'c'], ['c'])).toEqual(['a', 'b', 'c']);
  });

  it('takes the new order for the keys that are there', () => {
    expect(keepOrder(['a', 'b'], ['c', 'b', 'a'])).toEqual(['c', 'b', 'a']);
  });
});
