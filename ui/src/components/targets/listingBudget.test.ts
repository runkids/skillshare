import { describe, expect, it } from 'vitest';
import { checkBudget } from './listingBudget';

const positive = { error: 'targetDetail.listing.error.positive' };
const whole = { error: 'targetDetail.listing.error.whole' };

describe('checkBudget', () => {
  it.each([
    ['0', positive],
    ['-5', positive],
    ['', positive],
    ['  ', positive],
    ['abc', positive],
    ['1.5', whole],
    ['1e30', whole],
  ])('refuses %j in tokens', (text, expected) => {
    expect(checkBudget(text, { unit: 'tokens', max: 10000 })).toEqual(expected);
  });

  it('refuses a value over the highest the Agent takes, and says the highest', () => {
    expect(checkBudget('20000', { unit: 'tokens', max: 10000 })).toEqual({
      error: 'targetDetail.listing.error.max',
      max: 10000,
    });
  });

  it('refuses a fraction above its highest', () => {
    expect(checkBudget('2', { unit: 'fraction', max: 1 })).toEqual({
      error: 'targetDetail.listing.error.max',
      max: 1,
    });
  });

  it('takes a whole number of characters with no upper bound', () => {
    expect(checkBudget('1500000', { unit: 'chars', max: undefined })).toEqual({ value: 1500000 });
    expect(checkBudget('1.5', { unit: 'chars', max: undefined })).toEqual(whole);
  });

  it.each([
    ['3000', 'tokens', 3000],
    ['10000', 'tokens', 10000],
    [' 42 ', 'chars', 42],
    ['0.005', 'fraction', 0.005],
    ['1', 'fraction', 1],
  ] as const)('takes %j in %s as %d', (text, unit, value) => {
    expect(checkBudget(text, { unit, max: unit === 'fraction' ? 1 : 10000 })).toEqual({ value });
  });
});
