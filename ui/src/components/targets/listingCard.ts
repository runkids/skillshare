import type { AnalyzeSkillListing, AnalyzeTarget, TargetSkillListing } from '../../api/client';

/**
 * The listing this target's Agent reads, against the card's limit. A target with skills off has no
 * analysis of its own, but its Agent still reads the folder of a target sharing its setting, such as
 * codex reading universal's: that listing counts, against this target's own limit, and `from` names
 * that target.
 */
export function cardUsage(
  targets: AnalyzeTarget[] | undefined,
  name: string,
  l: Pick<TargetSkillListing, 'agent' | 'limit' | 'limitUnit' | 'sharedWith'>,
): (AnalyzeSkillListing & { from?: string }) | undefined {
  const own = targets?.find((x) => x.name === name);
  const source = own ?? targets?.find((x) => l.sharedWith?.includes(x.name));
  const usage = source?.listing_usage?.find((u) => u.agent === l.agent && u.unit === l.limitUnit);
  if (!usage || own) return usage;
  return { ...usage, limit: l.limit, from: source?.name };
}

/** Meter segments as percentages of the bar: what fits, then what the Agent drops. */
export function meterWidths(listing: number, limit: number) {
  if (listing <= 0 || limit <= 0) return { fits: 0, dropped: 0 };
  if (listing <= limit) return { fits: (listing / limit) * 100, dropped: 0 };
  const fits = (limit / listing) * 100;
  return { fits, dropped: 100 - fits };
}

export type BudgetHint =
  | { key: 'targetDetail.listing.hint.fractionOf'; percent: number }
  | { key: 'targetDetail.listing.hint.fraction' | 'targetDetail.listing.hint.whole' }
  | { key: 'targetDetail.listing.hint.wholeOnly' };

/** Which hint sits under the limit field: the typed share as a percent when it can be worked out, else the unit's rule. */
export function budgetHint(
  { unit, max, window }: Pick<TargetSkillListing, 'unit' | 'max' | 'window'>,
  text: string,
): BudgetHint {
  if (unit !== 'fraction')
    return max
      ? { key: 'targetDetail.listing.hint.whole' }
      : { key: 'targetDetail.listing.hint.wholeOnly' };
  const value = text.trim() === '' ? NaN : Number(text);
  if (window && Number.isFinite(value) && value > 0)
    return { key: 'targetDetail.listing.hint.fractionOf', percent: +(value * 100).toFixed(2) };
  return { key: 'targetDetail.listing.hint.fraction' };
}
