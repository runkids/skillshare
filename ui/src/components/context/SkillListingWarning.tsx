import { AlertTriangle } from 'lucide-react';
import type { AnalyzeSkillListing } from '../../api/client';
import { formatNumber, useI18n, useT } from '../../i18n';
import { kTokens } from './contextCost';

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
        {warning.setting
          ? t('context.listing.raise', {
              target: warning.budget_target ?? warning.agent,
              setting: warning.setting,
            })
          : t('context.listing.shorten')}
      </span>
    </div>
  );
}
