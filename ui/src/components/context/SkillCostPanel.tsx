import { useId, useState } from 'react';
import { createPortal } from 'react-dom';
import { Link, useSearchParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { AlertCircle, AlertTriangle, Puzzle, Search, X } from 'lucide-react';
import { api } from '../../api/client';
import type { AnalyzeSkill, AnalyzeTarget, AnalyzeTargetUsage } from '../../api/client';
import AgentIcon from '../AgentIcon';
import { targetLabel } from '../mcp/mcpView';
import AgentTile from '../AgentTile';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import DialogShell from '../DialogShell';
import EmptyState from '../EmptyState';
import ContextPicture from './ContextPicture';
import { Select } from '../Select';
import Spinner from '../Spinner';
import { formatRelativeTime, plural, useI18n, useT } from '../../i18n';
import { formatSkillDisplayName } from '../../lib/resourceNames';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import { segSlide } from '../../lib/segSlide';
import CostSortHeader from './CostSortHeader';
import SkillListingWarning from './SkillListingWarning';
import {
  kTokens,
  nextCostSort,
  shownAnalysis,
  sortSkillCosts,
  type SkillCostSort,
} from './contextCost';

const STEP = 100;
type Filter = 'all' | 'issues' | 'unused';
const MANAGED_ONLY_KEY = 'skillshare:analyze-managed-only';
/** "description-length" reads as "description length" — the full sentence waits in the dialog. */
const ruleLabel = (rule: string) => rule.replace(/-/g, ' ');
/** The server labels claude.ai skills; any other local skill's path is wherever the tool put it, so show just its folder. */
const skillLabel = (s: AnalyzeSkill) =>
  s.display_name ?? (s.local ? s.path.split('/').pop() || s.path : formatSkillDisplayName(s.name));
/** Project targets are named `project@tool`; own targets have no `@`. */
const projectOf = (name: string) =>
  name.includes('@') ? name.slice(0, name.lastIndexOf('@')) : '';
/** Exact name first. A project link may name a tool that shares its folder with another, so any target of that project will do. */
function pickTarget(targets: AnalyzeTarget[], want: string) {
  const project = projectOf(want);
  return (
    targets.find((x) => x.name === want) ??
    (project ? targets.find((x) => projectOf(x.name) === project) : undefined) ??
    targets[0]
  );
}

/** Context cost of the skills a target loads: descriptions always, bodies on demand. The target picker goes in the page's `actions` slot. */
export default function SkillCostPanel({ actions }: { actions: HTMLElement | null }) {
  const t = useT();
  const full = useQuery({
    queryKey: queryKeys.analyze,
    queryFn: () => api.analyze(),
    staleTime: staleTimes.analyze,
  });
  const quick = useQuery({
    queryKey: queryKeys.analyzeCachedUsage,
    queryFn: () => api.analyze({ cachedUsage: true }),
    staleTime: staleTimes.analyze,
    enabled: full.isFetching,
  });
  const data = shownAnalysis(full, quick);
  const error = full.error;

  // The target lives in the URL so target and project pages can deep-link here.
  const [params, setParams] = useSearchParams();
  const target = params.get('target') ?? '';
  const setTarget = (v: string) =>
    setParams(
      (p) => {
        p.set('target', v);
        return p;
      },
      { replace: true },
    );
  const [search, setSearch] = useState('');
  const [chosenFilter, setChosenFilter] = useState<Filter>('all');
  const [managedOnly, setManagedOnly] = useState(() => {
    try {
      return localStorage.getItem(MANAGED_ONLY_KEY) === '1';
    } catch {
      return false;
    }
  });
  const [limit, setLimit] = useState(STEP);
  const [opened, setOpened] = useState<AnalyzeSkill | null>(null);
  const captionId = useId();
  const [chosenSort, setChosenSort] = useState<SkillCostSort>({
    column: 'onDemand',
    direction: 'descending',
  });

  const errorNote = error && (
    <div className="ss-note bad">
      <AlertCircle size={16} />
      <span className="flex-1 break-words">{(error as Error).message}</span>
    </div>
  );
  if (!data)
    return (
      errorNote || (
        <div className="ss-note inf !items-center">
          <Spinner size="sm" />
          {t('analyze.loading')}
        </div>
      )
    );

  const targets = data.targets;
  if (targets.length === 0)
    return (
      errorNote || (
        <EmptyState
          picture={<ContextPicture kind="skills" />}
          title={t('analyze.empty.title')}
          pictureText={t('analyze.intro')}
          action={
            <Link to="/targets" className="ss-btn">
              {t('targets.title')}
            </Link>
          }
        />
      )
    );

  const current = pickTarget(targets, target);
  // Own targets first, project targets (`project@tool`) after, each keeping the API's heaviest-first order.
  const options = [...targets]
    .sort((a, b) => Number(Boolean(projectOf(a.name))) - Number(Boolean(projectOf(b.name))))
    .map((x) => ({ value: x.name, label: x.name, icon: <AgentIcon target={x.name} size={15} /> }));
  // Looked up again, so an open dialog follows the counts when they arrive. A local skill
  // may share its name with one from the source.
  const detail =
    opened &&
    (current.skills.find((s) => s.name === opened.name && s.local === opened.local) ?? opened);
  const hasLocal = current.skills.some((s) => s.local);
  const skills = current.skills.filter((s) => !(managedOnly && s.local));
  // Summed here rather than read from the API totals so they follow the managed-only switch.
  const alwaysLoaded = skills.reduce((n, s) => n + s.description_tokens, 0);
  const onDemand = skills.reduce((n, s) => n + s.body_tokens, 0);
  const toggleManagedOnly = (on: boolean) => {
    setManagedOnly(on);
    setLimit(STEP);
    try {
      localStorage.setItem(MANAGED_ONLY_KEY, on ? '1' : '0');
    } catch {
      /* storage unavailable */
    }
  };
  const issueCount = skills.filter((s) => s.lint_issues?.length).length;
  // Without usage data nothing can be called unused, so the column, stat and filter stay hidden.
  const usage = current.usage;
  const unused = usage ? skills.filter((s) => s.usage?.count === 0) : [];
  const unusedTokens = unused.reduce((n, s) => n + s.description_tokens, 0);
  // A filter chosen on one target may not exist on the next.
  const filter =
    (chosenFilter === 'issues' && issueCount === 0) ||
    (chosenFilter === 'unused' && unused.length === 0)
      ? 'all'
      : chosenFilter;
  const setFilter = (f: Filter) => {
    setChosenFilter(f);
    setLimit(STEP);
  };
  const sort: SkillCostSort =
    !usage && chosenSort.column === 'usage'
      ? { column: 'onDemand', direction: 'descending' }
      : chosenSort;
  const sortBy = (column: SkillCostSort['column']) => {
    setChosenSort(nextCostSort(sort, column, 'descending'));
    setLimit(STEP);
  };
  const heaviest = skills.reduce((max, s) => Math.max(max, s.body_tokens), 0);
  const term = search.trim().toLowerCase();
  const filtered = skills.filter(
    (s) =>
      (filter !== 'issues' || s.lint_issues?.length) &&
      (filter !== 'unused' || s.usage?.count === 0) &&
      (!term || skillLabel(s).toLowerCase().includes(term)),
  );

  return (
    <div className="flex flex-col gap-5">
      {actions &&
        createPortal(
          <Select
            value={current.name}
            onChange={(v) => {
              setTarget(v);
              setLimit(STEP);
            }}
            prefix={t('analyze.target')}
            className="w-[260px] shrink-0"
            options={options}
          />,
          actions,
        )}

      {errorNote}
      {current.skill_listing?.map((w) => (
        <SkillListingWarning key={w.target} warning={w} />
      ))}

      <div className={`ss-counts ${usage ? '!grid-cols-4' : '!grid-cols-3'}`}>
        <div>
          <span className="flex flex-col gap-[3px]">
            <b>{kTokens(alwaysLoaded)}</b>
            <span className="text-[13px] text-ink-2">{t('analyze.stat.alwaysLoaded')}</span>
          </span>
        </div>
        <div>
          <span className="flex flex-col gap-[3px]">
            <b>{kTokens(onDemand)}</b>
            <span className="text-[13px] text-ink-2">{t('analyze.stat.onDemand')}</span>
          </span>
        </div>
        <button
          type="button"
          aria-pressed={filter === 'issues'}
          disabled={issueCount === 0}
          onClick={() => setFilter(filter === 'issues' ? 'all' : 'issues')}
        >
          <span className="flex flex-col items-start gap-[3px]">
            <b
              className={
                issueCount === 0 ? 'text-ink-3' : filter === 'issues' ? 'text-accent' : 'text-warn'
              }
            >
              {issueCount}
            </b>
            <span className="text-[13px] text-ink-2">{t('analyze.stat.issues')}</span>
          </span>
        </button>
        {usage && (
          <button
            type="button"
            aria-pressed={filter === 'unused'}
            disabled={unused.length === 0}
            onClick={() => setFilter(filter === 'unused' ? 'all' : 'unused')}
          >
            <span className="flex flex-col items-start gap-[3px]">
              <b className={filter === 'unused' ? 'text-accent' : undefined}>
                {unused.length}{' '}
                <span className="text-[13px] font-normal text-ink-3">/ {skills.length}</span>
              </b>
              <span className="text-[13px] text-ink-2">
                {t('analyze.stat.unused', { days: usage.days, tokens: kTokens(unusedTokens) })}
              </span>
            </span>
          </button>
        )}
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <label className="ss-inp w-[220px] shrink-0">
          <Search size={15} className="text-ink-3" />
          <input
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setLimit(STEP);
            }}
            placeholder={t('analyze.search')}
            aria-label={t('analyze.search')}
          />
        </label>
        <div ref={segSlide} className="ss-seg" role="tablist">
          <button
            type="button"
            role="tab"
            aria-selected={filter === 'all'}
            className={filter === 'all' ? 'on' : ''}
            onClick={() => setFilter('all')}
          >
            {t('analyze.filter.all')}
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={filter === 'issues'}
            className={filter === 'issues' ? 'on' : ''}
            disabled={issueCount === 0}
            onClick={() => setFilter('issues')}
          >
            {t('analyze.filter.issues')}
            {issueCount > 0 && <span className="ss-cnt">{issueCount}</span>}
          </button>
          {usage && (
            <button
              type="button"
              role="tab"
              aria-selected={filter === 'unused'}
              className={filter === 'unused' ? 'on' : ''}
              disabled={unused.length === 0}
              onClick={() => setFilter('unused')}
            >
              {t('analyze.filter.unused')}
              {unused.length > 0 && <span className="ss-cnt">{unused.length}</span>}
            </button>
          )}
        </div>
        {hasLocal && (
          <Checkbox
            size="sm"
            className="ml-2"
            label={t('analyze.filter.managedOnly')}
            checked={managedOnly}
            onChange={toggleManagedOnly}
          />
        )}
        {full.isFetching && (
          <span role="status" className="ms-auto flex items-center gap-2 text-[13px] text-ink-3">
            <Spinner size="sm" />
            {t('analyze.countingUse')}
          </span>
        )}
      </div>

      {current.skills.length === 0 ? (
        <EmptyState
          picture={<ContextPicture kind="skills" />}
          title={t('resources.skills.empty.title')}
          pictureText={t('analyze.intro')}
        />
      ) : filtered.length === 0 ? (
        <EmptyState
          icon={Search}
          title={t('analyze.noMatch.title')}
          description={t('analyze.noMatch.description')}
        />
      ) : (
        <div className="ss-list @container">
          <div
            className="overflow-x-auto focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-link"
            role="region"
            aria-labelledby={captionId}
            tabIndex={0}
          >
            <table
              className={`ss-cost-table ${usage ? '!min-w-[550px] @2xl:!min-w-[660px]' : '!min-w-[440px] @2xl:!min-w-[540px]'}`}
            >
              <caption id={captionId} className="sr-only">
                {t('context.tab.skills')}
              </caption>
              <thead>
                <tr className="ss-lh !table-row">
                  <th scope="col">
                    <span>{t('analyze.col.skill')}</span>
                  </th>
                  {usage && (
                    <CostSortHeader
                      label={t('analyze.col.used', { days: usage.days })}
                      direction={sort.column === 'usage' ? sort.direction : undefined}
                      className="w-[110px] @2xl:w-[122px]"
                      onSort={() => sortBy('usage')}
                    />
                  )}
                  <th scope="col" className="w-[100px] @2xl:w-[122px]">
                    {t('analyze.col.alwaysLoaded')}
                  </th>
                  <CostSortHeader
                    label={t('analyze.col.onDemand')}
                    direction={sort.column === 'onDemand' ? sort.direction : undefined}
                    className="w-[164px] @2xl:w-[252px]"
                    onSort={() => sortBy('onDemand')}
                  />
                </tr>
              </thead>
              <tbody>
                {sortSkillCosts(filtered, sort)
                  .slice(0, limit)
                  .map((s) => (
                    <tr
                      key={`${s.local ? 'local' : 'source'}:${s.name}`}
                      className="ss-r link !table-row"
                      onClick={() => setOpened(s)}
                    >
                      <th scope="row">
                        <button
                          type="button"
                          className="ss-cost-detail flex w-full items-center gap-3 overflow-hidden text-start"
                        >
                          <span className="ss-cat sm skill" aria-hidden="true">
                            <Puzzle size={14} />
                          </span>
                          <span className="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1">
                            <span
                              className="nm m min-w-0 truncate"
                              title={s.local ? s.path : undefined}
                            >
                              {skillLabel(s)}
                            </span>
                            {s.lint_issues?.length ? (
                              <span
                                className="ss-tag warn max-w-full"
                                title={s.lint_issues.map((i) => i.message).join(' · ')}
                              >
                                <span className="truncate leading-[17px]">
                                  {ruleLabel(s.lint_issues[0].rule)}
                                </span>
                              </span>
                            ) : null}
                            {s.local && (
                              <span className="ss-tag shrink-0">{t('analyze.tag.local')}</span>
                            )}
                            {s.disabled && (
                              <span className="ss-tag warn shrink-0">
                                {t('analyze.tag.disabled')}
                              </span>
                            )}
                          </span>
                        </button>
                      </th>
                      {usage && (
                        <td className="text-[13px]">
                          {s.usage?.count ? (
                            <span className="font-semibold">
                              {t(plural('analyze.used.count', s.usage.count), {
                                count: s.usage.count,
                              })}
                            </span>
                          ) : (
                            <span className="text-ink-3">
                              {s.usage ? t('analyze.used.none') : ''}
                            </span>
                          )}
                        </td>
                      )}
                      <td className="font-mono text-[13px]">
                        {s.description_tokens.toLocaleString()}
                      </td>
                      <td>
                        <span className="flex items-center gap-2.5">
                          <span className="ss-prog flex-1" aria-hidden="true">
                            <i
                              style={{
                                width: `${heaviest ? (s.body_tokens / heaviest) * 100 : 0}%`,
                              }}
                            />
                          </span>
                          <span className="w-[38px] text-right font-mono text-[13px]">
                            {kTokens(s.body_tokens)}
                          </span>
                        </span>
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>
          {filtered.length > limit && (
            <div className="ss-r justify-center [border-top:var(--sep)]">
              <Button variant="ghost" size="sm" onClick={() => setLimit((l) => l + STEP)}>
                {t('resources.showMore')}
              </Button>
            </div>
          )}
        </div>
      )}

      <p className="text-[13px] leading-relaxed text-ink-3">
        {t('analyze.footnote')}
        {usage && (
          <>
            <br />
            {usage.from?.length ? (
              <UsageFrom target={current.name} days={usage.days} agents={usage.from} />
            ) : (
              t('analyze.footnoteUsage', { days: usage.days })
            )}
            {usage.shared?.length ? (
              <>
                <br />
                {t('analyze.footnoteUsageShared', { targets: usage.shared.join(', ') })}
              </>
            ) : null}
          </>
        )}
      </p>

      {detail && <SkillDialog skill={detail} usage={usage} onClose={() => setOpened(null)} />}
    </div>
  );
}

/** Which agents' logs counted a target that keeps none, drawn as their logos; the locale decides where they go. */
function UsageFrom({ target, days, agents }: { target: string; days: number; agents: string[] }) {
  const [before, after] = useT()('analyze.footnoteUsageFrom', { target, days }).split('{agents}');
  return (
    <>
      {before}
      <span className="inline-flex gap-1 align-[-3px]">
        {agents.map((agent) => (
          <span key={agent} role="img" aria-label={targetLabel(agent)} title={targetLabel(agent)}>
            <AgentIcon target={agent} size={15} />
          </span>
        ))}
      </span>
      {after}
    </>
  );
}

function SkillDialog({
  skill,
  usage,
  onClose,
}: {
  skill: AnalyzeSkill;
  /** The target's usage summary; absent when the tool has no usage data. */
  usage?: AnalyzeTargetUsage;
  onClose: () => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const used = usage ? skill.usage : undefined;
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      ariaLabel={skill.name}
      className="!max-w-[560px]"
    >
      <div className="dh">
        <div className="flex flex-col gap-1">
          <h2 className="ss-h2 font-mono">{skillLabel(skill)}</h2>
          {skill.local && (
            <p dir="ltr" className="font-mono text-[12.5px] text-ink-3 break-all rtl:text-right">
              {skill.path}
            </p>
          )}
          <p className="text-[13px] text-ink-2">{t('analyze.detail.subtitle')}</p>
        </div>
        <button type="button" className="ss-ib" aria-label={t('common.close')} onClick={onClose}>
          <X size={16} />
        </button>
      </div>
      <div className="db">
        <dl className="ss-kv !grid-cols-[150px_minmax(0,1fr)]">
          <dt>{t('analyze.col.alwaysLoaded')}</dt>
          <dd>
            <span className="font-mono font-semibold">
              {skill.description_tokens.toLocaleString()}
            </span>{' '}
            {t('analyze.detail.alwaysLoadedDesc')}
          </dd>
          <dt>{t('analyze.col.onDemand')}</dt>
          <dd>
            <span className="font-mono font-semibold">{kTokens(skill.body_tokens)}</span>{' '}
            {t('analyze.detail.onDemandDesc')}
          </dd>
          {usage && used && (
            <>
              <dt>{t('analyze.col.used', { days: usage.days })}</dt>
              {used.count === 0 ? (
                <dd className="text-ink-2">{t('analyze.used.none')}</dd>
              ) : (
                <dd className="flex flex-col gap-[3px]">
                  <span>
                    <span className="font-semibold">
                      {t(plural('analyze.used.count', used.count), { count: used.count })}
                    </span>
                    {used.last_used &&
                      ` · ${t('analyze.detail.lastUsed', { when: formatRelativeTime(used.last_used, locale) })}`}
                  </span>
                  {usage.who && (
                    <span className="text-[13px] text-ink-2">
                      {t('analyze.detail.usedBy', {
                        agent: used.by_agent ?? 0,
                        user: used.by_user ?? 0,
                        name: skill.name,
                      })}
                    </span>
                  )}
                </dd>
              )}
            </>
          )}
          {skill.targets?.length ? (
            <>
              <dt>{t('analyze.detail.restrictedTo')}</dt>
              <dd className="flex flex-wrap items-center gap-1.5">
                {skill.targets.map((name) => (
                  <AgentTile key={name} target={name} iconSize={15} />
                ))}
                <span className="text-[13px] text-ink-2">{skill.targets.join(', ')}</span>
              </dd>
            </>
          ) : null}
        </dl>

        {usage && used?.count === 0 && !skill.local && (
          <div className="ss-note">
            <span className="flex-1">
              {t('analyze.detail.unusedNote', {
                tokens: skill.description_tokens.toLocaleString(),
                days: usage.days,
              })}
            </span>
          </div>
        )}
        {skill.local && (
          <div className="ss-note inf">
            <span className="flex-1">{t('analyze.detail.local')}</span>
          </div>
        )}
        {skill.disabled && (
          <div className="ss-note warn">
            <AlertTriangle size={16} />
            <span className="flex-1">{t('analyze.detail.disabled')}</span>
          </div>
        )}

        {skill.description && (
          <div className="ss-fld">
            <label>{t('analyze.detail.descriptionPreview')}</label>
            <div className="ss-box max-h-[120px] overflow-y-auto !px-3.5 !py-3 !shadow-none text-[13px] leading-relaxed">
              {skill.description}
            </div>
          </div>
        )}

        {skill.lint_issues?.length ? (
          <div className="ss-fld">
            <label>{t('analyze.detail.qualityIssues')}</label>
            {skill.lint_issues.map((issue) => (
              <div
                key={issue.rule}
                className={`ss-note ${issue.severity === 'error' ? 'bad' : 'warn'}`}
              >
                <AlertTriangle size={16} />
                <span className="flex-1">{issue.message}</span>
              </div>
            ))}
          </div>
        ) : null}

        <p className="text-[12.5px] text-ink-3">
          {t('analyze.detail.note')}
          {usage && ` ${t('analyze.detail.usageNote')}`}
        </p>
      </div>
      <div className="df">
        <span className="flex-1" />
        <Button variant="ghost" onClick={onClose}>
          {t('common.close')}
        </Button>
        {!skill.local && (
          <Link to={`/skills/${encodeURIComponent(skill.name)}`} className="ss-btn pri">
            {t('analyze.detail.viewSkill')}
          </Link>
        )}
      </div>
    </DialogShell>
  );
}
