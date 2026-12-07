import { Fragment, useState, type ReactNode } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Clock, Lock } from 'lucide-react';
import { api, type Target, type TargetSkillListing } from '../../api/client';
import { formatNumber, useI18n, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import AgentTile from '../AgentTile';
import Button from '../Button';
import Card from '../Card';
import { kTokens, listingAmount } from '../context/contextCost';
import { useToast } from '../Toast';
import { NAMES } from './FilterSection';
import { budgetHint, cardUsage, meterWidths } from './listingCard';
import { checkBudget } from './listingBudget';

const Dot = ({ className = '' }: { className?: string }) => (
  <span aria-hidden="true" className={`size-[7px] shrink-0 rounded-full bg-current ${className}`} />
);

/** A sentence with its NAMES placeholder replaced by each target's tile and bold name. */
function TargetNames({ sentence, names }: { sentence: string; names: string[] }) {
  const t = useT();
  const [before, after = ''] = sentence.split(NAMES);
  return (
    <>
      {before}
      {names.map((n, i) => (
        <Fragment key={n}>
          {i > 0 && t('instructions.shared.listSep')}
          <span className="inline-flex items-center gap-1 align-middle">
            <AgentTile target={n} size="sm" />
            <b className="font-semibold text-ink">{n}</b>
          </span>
        </Fragment>
      ))}
      {after}
    </>
  );
}

/** The skill listing limit the Agent applies to this target, how full its listing is, and the listing_budget that sets it. */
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
  const usage = cardUsage(analyze.data?.targets, target.name, l);

  const amount = (n: number, unit: string) =>
    t(
      unit === 'chars' ? 'targetDetail.listing.amount.chars' : 'targetDetail.listing.amount.tokens',
      { count: listingAmount(n, unit, locale) },
    );
  const budgetText = (n: number) => (l.unit === 'fraction' ? String(n) : formatNumber(n, locale));
  const settingLine = l.setting && (
    <span className="break-all font-mono text-xs leading-normal text-ink-3">
      {l.setting}
      {l.settingFile && ` · ${shortenHome(l.settingFile)}`}
    </span>
  );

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

  const hint = budgetHint(l, text);
  const hintText = t(
    hint.key,
    hint.key === 'targetDetail.listing.hint.wholeOnly'
      ? {}
      : {
          max: l.unit === 'fraction' ? (l.max ?? 1) : formatNumber(l.max ?? 0, locale),
          ...('percent' in hint && {
            percent: formatNumber(hint.percent, locale),
            window: kTokens(l.window ?? 0),
          }),
        },
  );
  const sharedNames = l.sharedWith ?? [];

  // The footer: what the Agent reads, or why the budget is not applied.
  const agentValue = l.agentValue === undefined ? '' : budgetText(l.agentValue);
  const budgetValue = l.budget === undefined ? '' : budgetText(l.budget);
  const notApplied =
    l.budgetState === 'conflict' || l.budgetState === 'disagree' || l.budgetState === 'invalid';
  let state: ReactNode;
  let why: ReactNode = null;
  if (l.budgetState === 'applied') {
    state = (
      <span className="flex items-center gap-1.5 font-medium text-ok">
        <Dot />
        {t('targetDetail.listing.foot.applied', {
          agent: l.agent,
          value: agentValue || budgetValue,
        })}
      </span>
    );
  } else if (l.budgetState === 'pending') {
    state = (
      <span className="flex items-center gap-1.5 font-medium text-link">
        <Clock size={14} className="shrink-0" aria-hidden="true" />
        {t(
          l.agentValue === undefined
            ? 'targetDetail.listing.foot.pending'
            : 'targetDetail.listing.foot.pendingNow',
          { budget: budgetValue, value: agentValue },
        )}
      </span>
    );
  } else if (l.budgetState === 'conflict') {
    state = (
      <span className="font-medium text-warn">
        {t('targetDetail.listing.foot.conflict', {
          file: (l.settingFile ?? '').split(/[\\/]/).pop() ?? '',
          value: agentValue,
        })}
      </span>
    );
    why = t('targetDetail.listing.foot.conflictWhy');
  } else if (l.budgetState === 'disagree') {
    state = (
      <span className="font-medium text-warn">
        <TargetNames
          sentence={t('targetDetail.listing.foot.disagree', { names: NAMES })}
          names={sharedNames}
        />
      </span>
    );
    why = t('targetDetail.listing.foot.disagreeWhy');
  } else if (l.budgetState === 'invalid') {
    state = <span className="font-medium text-warn">{t('targetDetail.listing.foot.invalid')}</span>;
    why = l.budgetError ?? '';
  } else if (l.budgetState === 'compare') {
    state = <span className="text-ink-2">{t('targetDetail.listing.foot.compare')}</span>;
  } else if (l.agentValue !== undefined) {
    state = (
      <span className="flex items-center gap-1.5 font-medium text-ink-3">
        <Dot />
        <span className="text-ink-2">
          {t('targetDetail.listing.foot.applied', { agent: l.agent, value: agentValue })}
        </span>
      </span>
    );
  } else {
    state = <span className="text-ink-2">{t('targetDetail.listing.foot.default')}</span>;
  }

  const meter = usage && meterWidths(usage.listing, usage.limit);
  const over = !!usage && usage.listing > usage.limit;
  const pill = readOnly
    ? { tone: 'bg-sunken text-ink-2', label: t('targetDetail.listing.status.readOnly') }
    : usage && {
        tone: over ? 'bg-warn-bg text-warn' : 'bg-ok-bg text-ok',
        label: t(over ? 'targetDetail.listing.status.over' : 'targetDetail.listing.status.within'),
      };

  return (
    <Card padding="none" className="w-full">
      <section aria-labelledby="listing-card-title">
        <div className="flex flex-col gap-2.5 px-4 pb-3.5 pt-4">
          <div className="flex items-center gap-2">
            <h3 id="listing-card-title" className="flex-1 text-[15px] font-semibold">
              {t('targetDetail.listing.title')}
            </h3>
            {pill && (
              <span
                className={`inline-flex items-center gap-1.5 rounded-[var(--r-tag)] px-2 py-[3px] text-xs font-medium ${pill.tone}`}
              >
                {readOnly ? <Lock size={12} aria-hidden="true" /> : <Dot />}
                {pill.label}
              </span>
            )}
          </div>
          {usage && meter ? (
            <>
              <div className="flex items-baseline gap-1.5">
                <span className="text-[22px] font-bold tabular-nums">
                  {listingAmount(usage.listing, usage.unit, locale)}
                </span>
                <span className="text-sm text-ink-2">
                  {t('targetDetail.listing.of', { limit: amount(usage.limit, usage.unit) })}
                </span>
              </div>
              <div
                aria-hidden="true"
                className="flex h-1.5 overflow-hidden rounded-[3px] bg-sunken"
              >
                <span className="bg-ink" style={{ width: `${meter.fits}%` }} />
                {meter.dropped > 0 && (
                  <span className="bg-warn" style={{ width: `${meter.dropped}%` }} />
                )}
              </div>
              {over && (
                <p className="text-[13px] leading-snug text-ink-2">
                  {t('targetDetail.listing.drops', {
                    agent: usage.agent,
                    limit: amount(usage.limit, usage.unit),
                  })}
                </p>
              )}
            </>
          ) : (
            <div className="flex items-baseline gap-1.5">
              <span className="text-[22px] font-bold tabular-nums">
                {listingAmount(l.limit, l.limitUnit, locale)}
              </span>
              <span className="text-sm text-ink-2">
                {t(`targetDetail.listing.unit.${l.limitUnit}`)}{' '}
                {t('targetDetail.listing.limitCaption')}
              </span>
            </div>
          )}
        </div>

        {!readOnly && (
          <div className="flex flex-col gap-2 px-4 py-3.5 [border-top:var(--sep)]">
            <label htmlFor="listing-budget" className="text-[13px] font-semibold">
              {t('targetDetail.listing.field')}
            </label>
            <div className="flex items-center gap-2">
              <div className={`ss-inp min-w-0 flex-1 !h-9 ${error ? 'err' : ''}`}>
                <input
                  id="listing-budget"
                  type="number"
                  inputMode="decimal"
                  min={0}
                  max={l.max}
                  step={l.unit === 'fraction' ? 0.001 : 1}
                  value={text}
                  aria-invalid={!!error}
                  aria-describedby="listing-budget-hint"
                  disabled={saving}
                  className="min-w-0 flex-1 bg-transparent tabular-nums outline-none disabled:opacity-50"
                  onChange={(e) => {
                    setText(e.target.value);
                    setError('');
                  }}
                  onKeyDown={(e) => e.key === 'Enter' && save()}
                />
                <span className="shrink-0 text-[13px] text-ink-3">
                  {t(`targetDetail.listing.unit.${l.unit}`)}
                </span>
              </div>
              <Button variant="primary" onClick={save} loading={saving}>
                {t('common.save')}
              </Button>
            </div>
            <div className="flex items-start gap-2 text-xs leading-normal">
              {error ? (
                <span id="listing-budget-hint" role="alert" className="flex-1 text-bad">
                  {error}
                </span>
              ) : (
                <span id="listing-budget-hint" className="flex-1 text-ink-3">
                  {hintText}
                </span>
              )}
              {l.budget !== undefined && (
                <button
                  type="button"
                  className="shrink-0 cursor-pointer text-link hover:underline disabled:opacity-50"
                  disabled={saving}
                  onClick={() => void send(0)}
                >
                  {t('targetDetail.listing.clear')}
                </button>
              )}
            </div>
          </div>
        )}

        <div
          className={`flex flex-col gap-1.5 px-4 pb-3.5 pt-3 text-[13px] [border-top:var(--sep)] ${notApplied ? 'bg-warn-bg' : 'bg-sunken'}`}
        >
          {state}
          {why && <span className="text-xs leading-normal text-ink-2">{why}</span>}
          {settingLine}
          {sharedNames.length > 0 && l.budgetState !== 'disagree' && (
            <span className="text-xs leading-normal text-ink-2">
              <TargetNames
                sentence={t('targetDetail.listing.foot.sharedWith', { names: NAMES })}
                names={sharedNames}
              />
            </span>
          )}
          {readOnly && (
            <span className="font-mono text-xs leading-normal text-ink-3">
              {t('targetDetail.listing.readOnly')}
            </span>
          )}
        </div>
      </section>
    </Card>
  );
}
