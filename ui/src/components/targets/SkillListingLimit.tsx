import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api, type Target, type TargetSkillListing } from '../../api/client';
import { formatNumber, useI18n, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import SkillListingWarning from '../context/SkillListingWarning';
import { kTokens, listingAmount } from '../context/contextCost';
import { Input } from '../Input';
import { useToast } from '../Toast';
import { TargetRow, NAMES } from './FilterSection';
import { checkBudget } from './listingBudget';

/** The skill listing limit the Agent applies to this target, and the listing_budget that sets it. */
export default function SkillListingLimit({
  target,
  listing: l,
}: {
  target: Target;
  listing: TargetSkillListing;
}) {
  const t = useT();
  const { locale } = useI18n();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const [text, setText] = useState(l.budget === undefined ? '' : String(l.budget));
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);
  // A managed project's target is edited in its project, not here.
  const readOnly = !!target.project;
  const analyze = useQuery({
    queryKey: queryKeys.analyze,
    queryFn: () => api.analyze(),
    staleTime: staleTimes.analyze,
  });
  const overflow = analyze.data?.targets.find((x) => x.name === target.name)?.skill_listing ?? [];

  const amount = (n: number, unit: string) =>
    t(
      unit === 'chars' ? 'targetDetail.listing.amount.chars' : 'targetDetail.listing.amount.tokens',
      {
        count: listingAmount(n, unit, locale),
      },
    );
  const budgetText = (n: number) => (l.unit === 'fraction' ? String(n) : formatNumber(n, locale));
  const limit =
    l.fraction && l.window
      ? t('targetDetail.listing.amount.fraction', {
          percent: formatNumber(+(l.fraction * 100).toFixed(2), locale),
          window: kTokens(l.window),
          tokens: listingAmount(l.limit, 'tokens', locale),
        })
      : amount(l.limit, l.limitUnit);
  const setting = l.setting && (
    <span className="font-mono text-[12.5px]">
      {l.setting}
      {l.settingFile && ` · ${shortenHome(l.settingFile)}`}
    </span>
  );
  const file = l.settingFile ? shortenHome(l.settingFile) : '';

  const send = async (budget: number) => {
    setSaving(true);
    try {
      await api.updateTarget(target.name, { listing_budget: budget });
      void invalidate(queryClient, 'listingBudgetChanged');
      if (budget === 0) setText('');
      toast(
        t(budget === 0 ? 'targetDetail.listing.cleared' : 'targetDetail.listing.saved', {
          name: target.name,
        }),
        'success',
      );
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setSaving(false);
    }
  };
  const save = () => {
    const check = checkBudget(text, l);
    if ('error' in check) {
      setError(
        t(check.error, { max: check.max === undefined ? '' : formatNumber(check.max, locale) }),
      );
      return;
    }
    setError('');
    void send(check.value);
  };

  const hint =
    l.unit === 'fraction'
      ? t('targetDetail.listing.hint.fraction', { max: l.max ?? 1 })
      : t(`targetDetail.listing.hint.${l.unit}`) +
        (l.max
          ? ` ${t('targetDetail.listing.hint.max', { max: formatNumber(l.max, locale) })}`
          : '');

  return (
    <section className="flex flex-col gap-2.5" aria-label={t('targetDetail.listing.title')}>
      <h3 className="text-[15px] font-semibold">{t('targetDetail.listing.title')}</h3>
      {overflow.map((w) => (
        <SkillListingWarning key={w.target} warning={w} />
      ))}
      <p className="text-xs leading-normal text-ink-2">
        {t(
          l.budgetState === 'pending'
            ? 'targetDetail.listing.inUsePending'
            : 'targetDetail.listing.inUse',
          {
            limit,
            source: t(
              l.limitSource === 'listing_budget'
                ? 'targetDetail.listing.source.budget'
                : l.limitSource === 'agent setting'
                  ? 'targetDetail.listing.source.setting'
                  : 'targetDetail.listing.source.default',
            ),
          },
        )}
      </p>
      {setting && (
        <p className="flex flex-col gap-0.5 text-xs leading-normal text-ink-2">
          <span>{t('targetDetail.listing.setting')}</span>
          {setting}
        </p>
      )}
      {l.budget !== undefined && l.budgetState && l.budgetState !== 'disagree' && (
        <div
          className={`ss-note ${l.budgetState === 'conflict' || l.budgetState === 'invalid' ? 'warn' : 'inf'}`}
        >
          <span className="min-w-0 flex-1 text-[13px]">
            {l.budgetState === 'invalid'
              ? t('targetDetail.listing.state.invalid', { error: l.budgetError ?? '' })
              : t(`targetDetail.listing.state.${l.budgetState}`, {
                  budget: budgetText(l.budget),
                  setting: l.setting ?? '',
                  file,
                  value: l.agentValue === undefined ? '' : budgetText(l.agentValue),
                })}
          </span>
        </div>
      )}
      {(l.sharedWith?.length ?? 0) > 0 && (
        <TargetRow
          warn={l.budgetState === 'disagree'}
          sentence={t(
            l.budgetState === 'disagree'
              ? 'targetDetail.listing.disagree'
              : 'targetDetail.listing.sharedWith',
            { names: NAMES },
          )}
          names={l.sharedWith ?? []}
        />
      )}
      {readOnly ? (
        <p className="text-xs leading-normal text-ink-3">{t('targetDetail.listing.readOnly')}</p>
      ) : (
        <>
          <Input
            label={<span className="font-mono">listing_budget</span>}
            type="number"
            inputMode="decimal"
            min={0}
            max={l.max}
            step={l.unit === 'fraction' ? 0.001 : 1}
            value={text}
            className={error ? 'err' : ''}
            aria-invalid={!!error}
            aria-describedby="listing-budget-hint"
            disabled={saving}
            onChange={(e) => {
              setText(e.target.value);
              setError('');
            }}
            onKeyDown={(e) => e.key === 'Enter' && save()}
          />
          {error ? (
            <span role="alert" className="text-xs leading-normal text-bad">
              {error}
            </span>
          ) : (
            <span id="listing-budget-hint" className="text-xs leading-normal text-ink-3">
              {hint}
            </span>
          )}
          <div className="flex gap-2">
            <Button variant="secondary" size="sm" onClick={save} loading={saving}>
              {t('common.save')}
            </Button>
            {l.budget !== undefined && (
              <Button variant="ghost" size="sm" onClick={() => void send(0)} disabled={saving}>
                {t('targetDetail.listing.clear')}
              </Button>
            )}
          </div>
        </>
      )}
    </section>
  );
}
