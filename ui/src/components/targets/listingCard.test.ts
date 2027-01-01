import { describe, expect, it } from 'vitest';
import type { AnalyzeSkillListing, AnalyzeTarget } from '../../api/client';
import { budgetHint, cardUsage, meterWidths, windowSize } from './listingCard';

const usage = (agent: string, limit: number) =>
  ({ target: 'codex', agent, unit: 'tokens', listing: 3100, limit }) as AnalyzeSkillListing;
const analyzed = (name: string, ...listing_usage: AnalyzeSkillListing[]) =>
  ({ name, listing_usage }) as AnalyzeTarget;
const codex = {
  agent: 'codex',
  limit: 3000,
  limitUnit: 'tokens' as const,
};

const on = { name: 'codex', skillsEnabled: true };
const reading = { name: 'codex', skillsReadFrom: ['universal'] };

describe('cardUsage', () => {
  it("takes the target's own listing for its Agent", () => {
    const got = cardUsage([analyzed('codex', usage('pi', 1000), usage('codex', 4000))], on, codex);
    expect(got?.limit).toBe(4000);
  });

  it('counts the folder the Agent reads when skills are off', () => {
    const got = cardUsage(
      [analyzed('universal', usage('codex', 4000))],
      { ...reading, skillsEnabled: false },
      codex,
    );
    expect(got).toMatchObject({ listing: 3100, limit: 3000, from: 'universal' });
  });

  it('leaves that folder out when skills are on and none reach the target', () => {
    expect(
      cardUsage(
        [analyzed('universal', usage('codex', 4000))],
        { ...reading, skillsEnabled: true },
        codex,
      ),
    ).toBeUndefined();
  });

  it('ignores a target it does not read from', () => {
    expect(
      cardUsage(
        [analyzed('universal', usage('codex', 4000))],
        { ...on, skillsEnabled: false },
        codex,
      ),
    ).toBeUndefined();
  });

  it('is undefined when nothing analyzed reads for the Agent', () => {
    expect(cardUsage([analyzed('cursor')], on, codex)).toBeUndefined();
  });
});

describe('meterWidths', () => {
  it('fills the bar by the share used while within the limit', () => {
    expect(meterWidths(1600, 2000)).toEqual({ fits: 80, dropped: 0 });
  });

  it('splits at the limit once over it', () => {
    const w = meterWidths(4000, 2000);
    expect(w.fits).toBe(50);
    expect(w.dropped).toBe(50);
  });
});

describe('budgetHint', () => {
  const fraction = { unit: 'fraction', max: 1, window: 1000000 } as const;

  it('turns a typed share into a percent of the window', () => {
    expect(budgetHint(fraction, '0.01')).toEqual({
      key: 'targetDetail.listing.hint.fractionOf',
      percent: 1,
    });
  });

  it('explains the share when nothing usable is typed', () => {
    expect(budgetHint(fraction, '')).toEqual({ key: 'targetDetail.listing.hint.fraction' });
    expect(budgetHint({ unit: 'fraction', max: 1 }, '0.01')).toEqual({
      key: 'targetDetail.listing.hint.fraction',
    });
  });

  it('asks for a whole number, naming the highest only when there is one', () => {
    expect(budgetHint({ unit: 'tokens', max: 10000 }, '')).toEqual({
      key: 'targetDetail.listing.hint.whole',
    });
    expect(budgetHint({ unit: 'chars' }, '')).toEqual({
      key: 'targetDetail.listing.hint.wholeOnly',
    });
  });
});

describe('windowSize', () => {
  it.each([
    [200000, '200K'],
    [1000000, '1M'],
  ])('prints %i tokens as %s', (tokens, text) => {
    expect(windowSize(tokens)).toBe(text);
  });
});
