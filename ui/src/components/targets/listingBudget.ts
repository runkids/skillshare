import type { TargetSkillListing } from '../../api/client';

export type BudgetCheck = { value: number } | { error: string; max?: number };

/** What a typed listing_budget means in the Agent's unit, or the i18n key saying why it cannot be sent. */
export function checkBudget(
  text: string,
  { unit, max }: Pick<TargetSkillListing, 'unit' | 'max'>,
): BudgetCheck {
  const value = text.trim() === '' ? NaN : Number(text);
  if (!Number.isFinite(value) || value <= 0)
    return { error: 'targetDetail.listing.error.positive' };
  if (unit !== 'fraction' && !Number.isSafeInteger(value))
    return { error: 'targetDetail.listing.error.whole' };
  if (max !== undefined && value > max) return { error: 'targetDetail.listing.error.max', max };
  return { value };
}
