import { AlertTriangle } from 'lucide-react';
import type { AnalyzeSkillListing } from '../../api/client';
import { formatNumber, useI18n, useT } from '../../i18n';
import { kTokens } from './contextCost';

/** What to change to clear the warning: the global target that sets the limit, or a project's own budget. */
function nextStep(warning: AnalyzeSkillListing, t: ReturnType<typeof useT>): string {
  if (warning.budget_target) {
    return t('context.listing.raise', { target: warning.budget_target, setting: warning.setting });
  }
  if (warning.setting && warning.limit_source === 'listing_budget') {
    return t('context.listing.project', { target: warning.target });
  }
  return t('context.listing.shorten');
}

/** The target's skill listing is over its Agent's own limit, so the Agent hides some descriptions. */
export default function SkillListingWarning({ warning }: { warning: AnalyzeSkillListing }) {
  const t = useT();
  const { locale } = useI18n();
  const chars = warning.unit === 'chars';
  const amount = (n: number) => (chars ? formatNumber(n, locale) : kTokens(n));
  return (
    <div className="ss-note warn">
      <AlertTriangle size={16} />
      <span className="flex-1">
        <b>{t('context.listing.over')}</b>{' '}
        {t(chars ? 'context.listing.chars' : 'context.listing.tokens', {
          actual: amount(warning.listing),
          limit: amount(warning.limit),
          target: warning.target,
        })}{' '}
        {nextStep(warning, t)}
      </span>
    </div>
  );
}
