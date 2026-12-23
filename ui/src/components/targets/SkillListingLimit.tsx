import { useState, type ReactNode } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Clock, FileCog, Lock } from 'lucide-react';
import { api, type Target, type TargetSkillListing } from '../../api/client';
import { formatNumber, useI18n, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import AgentTile from '../AgentTile';
import Badge from '../Badge';
import Button from '../Button';
import Card from '../Card';
import IconButton from '../IconButton';
import { InfoTip } from '../mcp/ProjectSectionHead';
import Tooltip from '../Tooltip';
import { listingAmount } from '../context/contextCost';
import { useToast } from '../Toast';
import { NAMES, TargetLinks } from './FilterSection';
import { budgetHint, cardUsage, meterWidths, windowSize, type BudgetHint } from './listingCard';
import { checkBudget } from './listingBudget';

/** A target's tile and bold name, in place of its link in a sentence. */
const targetName = (n: string) => (
  <span className="inline-flex items-center gap-1 align-middle">
    <AgentTile target={n} size="sm" />
    <b className="font-semibold text-ink">{n}</b>
  </span>
);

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
  // Why the last save was refused; a typed value that cannot be saved is reported as it is typed.
  const [saveError, setSaveError] = useState('');
  const [saving, setSaving] = useState(false);
  // A managed project's target is edited in its project, not here.
  const readOnly = !!target.project;
  // Only an Agent whose setting a sync writes (Claude Code, Codex) takes a limit from here.
  const editable = !readOnly && !!l.settingFile;
  const analyze = useQuery({
    queryKey: queryKeys.analyzeCachedUsage,
    queryFn: () => api.analyze({ cachedUsage: true }),
    staleTime: staleTimes.analyze,
  });
  const usage = cardUsage(analyze.data?.targets, target.name, l, target.skillsReadFrom);

  const amount = (n: number, unit: string) =>
    t(
      unit === 'chars' ? 'targetDetail.listing.amount.chars' : 'targetDetail.listing.amount.tokens',
      { count: listingAmount(n, unit, locale) },
    );
  const budgetText = (n: number) => (l.unit === 'fraction' ? String(n) : formatNumber(n, locale));
  // Which Agent setting and file the limit lives in, behind an icon: a raw setting name and a long
  // path are detail, not something to read on every visit.
  const settingName = l.setting && [
    l.setting,
    ...(l.settingFile ? [shortenHome(l.settingFile)] : []),
  ];
  const settingTip = settingName && (
    <Tooltip side="top" content={<span className="font-mono">{settingName.join('\n')}</span>}>
      <IconButton
        icon={<FileCog size={14} />}
        label={settingName.join(' · ')}
        title={undefined}
        className="-my-1 !h-7 !w-7 shrink-0 text-ink-3"
      />
    </Tooltip>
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
      setSaveError((err as Error).message);
    } finally {
      setSaving(false);
    }
  };
  const check = checkBudget(text, l);
  const typedError =
    text.trim() !== '' && 'error' in check
      ? t(check.error, { max: check.max === undefined ? '' : formatNumber(check.max, locale) })
      : '';
  const error = typedError || saveError;
  const save = () => {
    if (!('value' in check)) return;
    setSaveError('');
    void send(check.value);
  };

  const hintText = (hint: BudgetHint) =>
    t(
      hint.key,
      hint.key === 'targetDetail.listing.hint.wholeOnly'
        ? {}
        : {
            max: l.unit === 'fraction' ? (l.max ?? 1) : formatNumber(l.max ?? 0, locale),
            ...('percent' in hint && {
              percent: formatNumber(hint.percent, locale),
              window: windowSize(l.window ?? 0),
            }),
          },
    );
  // The unit's rule sits behind an info icon; what a typed share comes to shows under the field.
  const rule = hintText(budgetHint(l, ''));
  const typed = budgetHint(l, text);
  const share = typed.key === 'targetDetail.listing.hint.fractionOf' ? hintText(typed) : '';
  const sharedNames = l.sharedWith ?? [];
  const clearButton = l.budget !== undefined && (
    <Button
      variant="link"
      size="sm"
      className="min-h-6 shrink-0 !text-xs"
      disabled={saving}
      onClick={() => void send(0)}
    >
      {t('targetDetail.listing.clear')}
    </Button>
  );

  // The footer: what the Agent reads, or why the budget is not applied.
  const agentValue = l.agentValue === undefined ? '' : budgetText(l.agentValue);
  const budgetValue = l.budget === undefined ? '' : budgetText(l.budget);
  const notApplied =
    l.budgetState === 'conflict' || l.budgetState === 'disagree' || l.budgetState === 'invalid';
  let state: ReactNode;
  let why: ReactNode = null;
  if (l.budgetState === 'applied') {
    state = (
      <span className="ss-st ok">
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
      <span className="ss-st warn wrap">
        {t('targetDetail.listing.foot.conflict', {
          file: (l.settingFile ?? '').split(/[\\/]/).pop() ?? '',
          value: agentValue,
        })}
      </span>
    );
    why = t('targetDetail.listing.foot.conflictWhy');
  } else if (l.budgetState === 'disagree') {
    state = (
      <div className="ss-st warn wrap">
        <TargetLinks
          sentence={t('targetDetail.listing.foot.disagree', { names: NAMES })}
          names={sharedNames}
          renderName={targetName}
        />
      </div>
    );
    why = t('targetDetail.listing.foot.disagreeWhy');
  } else if (l.budgetState === 'invalid') {
    state = <span className="ss-st warn wrap">{t('targetDetail.listing.foot.invalid')}</span>;
    why = l.budgetError ?? '';
  } else if (l.budgetState === 'compare') {
    state = <span className="text-ink-2">{t('targetDetail.listing.foot.compare')}</span>;
  } else if (!readOnly && !editable) {
    // An Agent with a setting lands here only in project mode, whose sync writes none.
    state = (
      <span className="text-ink-2">
        {l.setting
          ? t('targetDetail.listing.foot.project')
          : t('targetDetail.listing.foot.fixed', { agent: l.agent })}
      </span>
    );
  } else if (l.agentValue !== undefined) {
    state = (
      <span className="ss-st off">
        {t('targetDetail.listing.foot.applied', { agent: l.agent, value: agentValue })}
      </span>
    );
  } else {
    state = <span className="text-ink-2">{t('targetDetail.listing.foot.default')}</span>;
  }

  const meter = usage && meterWidths(usage.listing, usage.limit);
  const over = !!usage && usage.listing > usage.limit;
  return (
    <Card padding="none" className="w-full">
      <section aria-labelledby="listing-card-title">
        <div className="flex flex-col gap-2.5 px-4 pb-3.5 pt-4">
          <div className="flex items-center gap-2">
            <h3 id="listing-card-title" className="flex-1 text-[15px] font-semibold">
              {t('targetDetail.listing.title')}
            </h3>
            {readOnly ? (
              <Badge>
                <Lock size={12} aria-hidden="true" />
                {t('targetDetail.listing.status.readOnly')}
              </Badge>
            ) : (
              usage && (
                <Badge variant={over ? 'warning' : 'success'} dot>
                  {t(
                    over
                      ? 'targetDetail.listing.status.over'
                      : 'targetDetail.listing.status.within',
                  )}
                </Badge>
              )
            )}
          </div>
          {usage && meter ? (
            <>
              <div className="flex items-baseline gap-1.5">
                <span className="text-[22px] font-bold tabular-nums">
                  {listingAmount(usage.listing, usage.unit, locale)}
                </span>
                <span className="text-sm text-ink-2">
                  {t(
                    l.budgetState === 'pending'
                      ? 'targetDetail.listing.ofAfterSync'
                      : 'targetDetail.listing.of',
                    { limit: amount(usage.limit, usage.unit) },
                  )}
                </span>
              </div>
              <div className="ss-prog" aria-hidden="true">
                <i style={{ width: `${meter.fits}%` }} />
                {meter.dropped > 0 && <i className="warn" style={{ width: `${meter.dropped}%` }} />}
              </div>
              {usage.from && (
                <p className="text-[13px] leading-snug text-ink-2">
                  {t('targetDetail.listing.countsFrom', { agent: usage.agent, name: usage.from })}
                </p>
              )}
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

        {!readOnly && !editable && l.budget !== undefined && (
          <div className="flex items-center gap-2 px-4 py-3 text-xs [border-top:var(--sep)]">
            <span className="flex-1 font-mono text-ink-2">listing_budget: {budgetValue}</span>
            {clearButton}
          </div>
        )}

        {editable && (
          <div className="flex flex-col gap-2 px-4 py-3.5 [border-top:var(--sep)]">
            <div className="flex items-center gap-1">
              <label htmlFor="listing-budget" className="text-[13px] font-semibold">
                {t('targetDetail.listing.field')}
              </label>
              <InfoTip hint={rule} />
            </div>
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
                  // The rule sits behind the info icon on screen; a screen reader still hears it here.
                  aria-describedby={`listing-budget-rule${error || share ? ' listing-budget-hint' : ''}`}
                  disabled={saving}
                  className="min-w-0 flex-1 bg-transparent tabular-nums outline-none disabled:opacity-50"
                  onChange={(e) => {
                    setText(e.target.value);
                    setSaveError('');
                  }}
                  onKeyDown={(e) => e.key === 'Enter' && save()}
                />
                <span className="shrink-0 text-[13px] text-ink-3">
                  {t(`targetDetail.listing.unit.${l.unit}`)}
                </span>
                <span id="listing-budget-rule" hidden>
                  {rule}
                </span>
              </div>
              <Button
                variant="primary"
                onClick={save}
                loading={saving}
                disabled={!('value' in check)}
              >
                {t('common.save')}
              </Button>
            </div>
            {(error || share || clearButton) && (
              <div className="flex items-start gap-2 text-xs leading-normal">
                {error ? (
                  <span id="listing-budget-hint" role="alert" className="flex-1 text-bad">
                    {error}
                  </span>
                ) : (
                  <span id="listing-budget-hint" className="flex-1 text-ink-3">
                    {share}
                  </span>
                )}
                {clearButton}
              </div>
            )}
          </div>
        )}

        <div
          className={`flex flex-col gap-1.5 px-4 pb-3.5 pt-3 text-[13px] [border-top:var(--sep)] ${notApplied ? 'bg-warn-bg' : 'bg-sunken'}`}
        >
          <div className="flex items-start gap-2">
            <div className="min-w-0 flex-1">{state}</div>
            {settingTip}
          </div>
          {why && <span className="text-xs leading-normal text-ink-2">{why}</span>}
          {sharedNames.length > 0 && l.budgetState !== 'disagree' && (
            <div className="text-xs leading-normal text-ink-2">
              <TargetLinks
                sentence={t('targetDetail.listing.foot.sharedWith', { names: NAMES })}
                names={sharedNames}
                renderName={targetName}
              />
            </div>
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
