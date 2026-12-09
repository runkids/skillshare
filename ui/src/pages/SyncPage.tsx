import { Fragment, useState } from 'react';
import { Link } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  AlertCircle,
  ArrowDownToLine,
  Bot,
  ChevronDown,
  ChevronRight,
  CircleCheck,
  EyeOff,
  Folder,
  Gauge,
  Globe,
  Import,
  Minus,
  Plus,
  Puzzle,
  RefreshCw,
  Square,
  SquareCheck,
  TriangleAlert,
  Undo2,
} from 'lucide-react';
import { api, formatTokenK, type SyncResponse } from '../api/client';
import AgentIcon from '../components/AgentIcon';
import AgentStack from '../components/AgentStack';
import Button from '../components/Button';
import CollectDialog from '../components/CollectDialog';
import SyncChangesDialog, { type SyncChangesTarget } from '../components/sync/SyncChangesDialog';
import { Checkbox } from '../components/Input';
import PageHeader from '../components/PageHeader';
import Reveal from '../components/Reveal';
import { Select } from '../components/Select';
import { SkillContextMenu } from '../components/TargetMenu';
import { useHeldWhileClosing } from '../hooks/usePresence';
import { useStuck } from '../hooks/useStuck';
import Spinner from '../components/Spinner';
import Tooltip from '../components/Tooltip';
import { useToast } from '../components/Toast';
import { hookMessage, rootName } from '../components/hooks/hooksView';
import MCPNotices from '../components/mcp/MCPNotices';
import MCPBudgetWarnings from '../components/context/MCPBudgetWarnings';
import { describeMessage, mcpClient } from '../components/mcp/mcpView';
import {
  countEdited,
  discardable,
  receivesSkill,
  tally,
  extraGroups,
  groupByFolder,
  groupInSync,
  HOOKS_CHANGED,
  reviewSyncConfig,
  MCP_CHANGED,
  otherWarnings,
  resourceGroups,
  runSync,
  skippedHintKeys,
  shortSkillName,
  syncItems,
  type ChangeRow,
  type Part,
  type RowIcon,
  type SyncFailure,
  type SyncItem,
} from '../components/sync/syncView';
import FolderConflictNotice from '../components/sync/FolderConflictNotice';
import SyncResult from '../components/sync/SyncResult';
import ListingSettingsNotice from '../components/sync/ListingSettingsNotice';
import SharedNameNotices from '../components/sync/SharedNameNotices';
import UnmatchedNotices from '../components/sync/UnmatchedNotices';
import SyncError from '../components/sync/SyncError';
import SkillsOffDialog from '../components/targets/SkillsOffDialog';
import { UninstallDialog } from '../components/resources/UninstallDialog';
import { joinList } from '../components/targets/targetView';
import { formatDateTime, formatRelativeTime, useI18n, useT, plural } from '../i18n';
import { keptLines } from '../lib/extrasSyncToast';
import { shortenHome } from '../lib/paths';
import { formatAgentDisplayName, formatTrackedRepoName } from '../lib/resourceNames';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import {
  useDiffQuery,
  useExtrasDiffQuery,
  useHooksQuery,
  useMcpOverBudget,
  useMcpQuery,
  useSkillsQuery,
  useSyncedTargetsQuery,
} from '../hooks/useSharedQueries';
import { invalidate } from '../lib/queryEvents';
import { useSyncMatrix } from '../hooks/useSyncMatrix';

/** A row's status mark; kept and conflicting rows leave the target's copy alone. */
const GLYPH: Record<RowIcon, typeof Plus> = {
  add: Plus,
  adopt: Import,
  update: RefreshCw,
  remove: Minus,
  kept: Minus,
  conflict: TriangleAlert,
};
const glyph = (icon: RowIcon) => {
  const Icon = GLYPH[icon];
  return (
    <span className={`ss-glyph ${icon}`}>
      <Icon size={icon === 'update' || icon === 'conflict' ? 12 : 13} strokeWidth={2.25} />
    </span>
  );
};
const TONE: Partial<Record<RowIcon, string>> = {
  add: 'text-ok',
  update: 'text-link',
  remove: 'text-bad',
  kept: 'text-ink-3',
};
const PART_LABEL: Record<Part, string> = {
  skill: 'Skills',
  agent: 'Agents',
  extra: 'Extras',
  mcp: 'MCP',
  hooks: 'Hooks',
};
const PARTS = Object.keys(PART_LABEL) as Part[];
const ALL_PARTS = new Set(PARTS);
/** A section shows this many entries before a Show more row; a folder with more starts closed. */
const OPEN_ROWS = 8;
/** Reasons the status mark already says; a row shows only the ones that add something. */
const IMPLIED = new Set([
  'sync.row.newLink',
  'sync.row.newCopy',
  'sync.row.updateLink',
  'sync.row.updateCopy',
  'sync.row.prune',
  'sync.row.extraCreate',
  'sync.row.extraUpdate',
  'sync.row.mcp.add',
  'sync.row.mcp.update',
  'sync.row.mcp.remove',
  'sync.row.hooks.add',
  'sync.row.hooks.update',
  'sync.row.hooks.remove',
]);
/** "2 new · 3 updated": the marks of a set of rows, each in its mark's color. */
function Tally({ marks }: { marks: Partial<Record<RowIcon, number>> }) {
  const t = useT();
  return (['add', 'update', 'remove', 'kept'] as const)
    .filter((icon) => marks[icon])
    .map((icon, n) => (
      <Fragment key={icon}>
        {n > 0 && <span className="text-ink-3"> · </span>}
        <span className={TONE[icon]}>{t(`sync.sum.${icon}`, { count: marks[icon]! })}</span>
      </Fragment>
    ));
}

/** A target in an expanded list: its logo and name. */
function TargetChip({ target, label }: { target: string; label: string }) {
  return (
    <span className="inline-flex h-7 items-center gap-[7px] rounded-[var(--r-ctl)] border border-line bg-surface pl-[5px] pr-2.5 text-[13px]">
      <span className="inline-flex size-5 items-center justify-center rounded-[5px] bg-sunken">
        <AgentIcon target={target} size={14} />
      </span>
      {label}
    </span>
  );
}

/** A labelled row of an expanded list: the label on the left, its items on the right. */
function ScopeRow({
  label,
  sub,
  icon,
  children,
}: {
  label: string;
  sub?: string;
  icon?: React.ReactNode;
  children: React.ReactNode;
}) {
  return (
    <div className="grid grid-cols-[96px_minmax(0,1fr)] items-start gap-3">
      <div className={`flex flex-col gap-0.5 ${sub ? 'pt-[3px]' : ''}`}>
        <span
          className={`flex items-center gap-1.5 text-[12px] font-semibold text-ink-3 ${sub ? '' : 'h-7'}`}
        >
          {icon}
          {label}
        </span>
        {sub && <span className="font-mono text-[11.5px] text-ink-3">{sub}</span>}
      </div>
      {children}
    </div>
  );
}

export default function SyncPage() {
  const t = useT();
  const { locale } = useI18n();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const targets = useSyncedTargetsQuery();
  const diff = useDiffQuery();
  const extras = useExtrasDiffQuery();
  const mcp = useMcpQuery({ staleTime: staleTimes.extras });
  const hooks = useHooksQuery({ staleTime: staleTimes.extras });
  const log = useQuery({
    queryKey: queryKeys.log('ops', 20, { cmd: 'sync' }),
    queryFn: () => api.listLog('ops', 20, { cmd: 'sync' }),
    staleTime: staleTimes.log,
  });

  const [off, setOff] = useState<Set<Part>>(new Set());
  const [force, setForce] = useState(false);
  const [syncMenu, setSyncMenu] = useState<{ x: number; y: number } | null>(null);
  const shownSyncMenu = useHeldWhileClosing(syncMenu, syncMenu !== null);
  // The pinned bar shows once the marker under the header scrolls above the viewport.
  const [sentinel, stuck] = useStuck();
  const [open, setOpen] = useState<Set<string>>(new Set());
  const [collecting, setCollecting] = useState(false);
  const [running, setRunning] = useState(false);
  const [runError, setRunError] = useState('');
  // A skill listing key sync could not write; the rest of the sync ran.
  const [listingError, setListingError] = useState('');
  const [outcome, setOutcome] = useState<SyncResponse | null>(null);
  const [failures, setFailures] = useState<SyncFailure[]>([]);
  // Edited content the extras sync kept while detaching a shared extra that no longer applies.
  const [kept, setKept] = useState<string[]>([]);
  // Items the last run wrote, for the summary that replaces the list once it empties.
  const [written, setWritten] = useState(0);
  const [stopping, setStopping] = useState('');
  const [filter, setFilter] = useState('');
  // Explicit open/closed per folder; unset follows each folder's default.
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});
  const [viewing, setViewing] = useState<SyncChangesTarget | null>(null);
  const [discarding, setDiscarding] = useState(false);

  const plan = mcp.data?.plan;
  const hooksPlan = hooks.data?.plan;
  const parts = new Set(PARTS.filter((p) => !off.has(p)));
  const diffs = diff.data?.diffs ?? [];
  const targetList = targets.data?.targets ?? [];
  const ignoredNames = {
    skill: diff.data?.ignored_skills,
    agent: diff.data?.agent_ignored_skills,
  };
  // What a sync with the chosen parts writes; the count, the run and Discard all follow it.
  const resources = resourceGroups(diffs, targetList, parts, force, ignoredNames);
  const config = reviewSyncConfig(
    parts.has('mcp') ? plan : null,
    parts.has('hooks') ? hooksPlan : null,
  );
  const extraRows = extraGroups(extras.data?.extras ?? [], force);
  // Every part's changes, so a part left out still shows how many it would make.
  const shown = syncItems(resourceGroups(diffs, targetList, ALL_PARTS, force, ignoredNames).groups);
  const allConfig = reviewSyncConfig(plan, hooksPlan);
  const items: Record<Part, SyncItem[]> = {
    skill: shown.filter((i) => i.row.part === 'skill'),
    agent: shown.filter((i) => i.row.part === 'agent'),
    extra: syncItems(extraRows),
    mcp: syncItems(allConfig.mcpRows),
    hooks: syncItems(allConfig.hookRows),
  };
  const writing = [
    ...resources.groups,
    ...(parts.has('extra') ? extraRows : []),
    ...config.mcpRows,
    ...config.hookRows,
  ];
  const planned = syncItems([...resources.groups, ...(parts.has('extra') ? extraRows : [])]);
  const count = planned.filter((i) => i.row.counts).length + config.count;
  const previewEmpty = writing.length === 0 && !config.migrationOnly;
  const edited = countEdited(writing);
  // Kept rows are listed too, so the tally names them although they are not counted.
  const total = tally([
    ...planned.map((i) => i.row),
    ...config.mcpRows.flatMap((g) => g.rows),
    ...config.hookRows.flatMap((g) => g.rows),
  ]);
  const loading = diff.isPending || targets.isPending;

  const localByTarget = diffs
    .map((d) => ({
      target: d.target,
      items: (d.items ?? []).filter(
        (i) => i.action === 'local' && parts.has(i.kind === 'agent' ? 'agent' : 'skill'),
      ),
    }))
    .filter((d) => d.items.length > 0);
  const local = localByTarget.flatMap((d) => d.items);
  const collectable = local.filter((i) => !i.foreign).length;
  const skillIgnored = parts.has('skill') ? (diff.data?.ignored_skills ?? []) : [];
  const agentIgnored = parts.has('agent') ? (diff.data?.agent_ignored_skills ?? []) : [];
  const ignored = [...skillIgnored, ...agentIgnored];
  const inSync = groupInSync(resources.inSync);
  const skipped = parts.has('skill') ? diffs.filter((d) => (d.skippedCount ?? 0) > 0) : [];
  const last = log.data?.entries.find((e) => !e.args?.dry_run);
  const conflicts = diff.data?.folder_conflicts ?? [];
  const unavailableLinks = diff.data?.unavailable_source_links ?? [];
  const stopTarget = targetList.find((x) => x.name === stopping);
  const stopConflict = conflicts.find((c) => c.stop.includes(stopping));
  const mcpOver = useMcpOverBudget(!!outcome);
  // Skill names and Discard all need the skills list and matrix only while skills are being added.
  const addsSkills =
    !running &&
    !outcome &&
    resources.groups.some((g) => g.rows.some((r) => r.part === 'skill' && r.icon === 'add'));
  const skills = useSkillsQuery({ enabled: addsSkills });
  const matrix = useSyncMatrix(addsSkills);
  const skillList = skills.data?.resources ?? [];
  const toDiscard =
    !addsSkills || !matrix.matrix.length
      ? []
      : discardable(resources.groups, skillList, (name) =>
          matrix
            .getSkillTargets(name)
            .filter(receivesSkill)
            .map((e) => e.target),
        );
  // Show a skill by its source path; flattened target names (_repo__skills__x) are hard to read.
  const relPaths = new Map(skillList.map((s) => [s.flatName, s.relPath]));
  const display = (r: ChangeRow) =>
    r.part === 'skill'
      ? formatTrackedRepoName(relPaths.get(r.name) ?? r.name.replace(/__/g, '/'))
      : r.name;
  // A filter narrows what is listed; Sync still writes every target.
  const filterNames = [...new Set(PARTS.flatMap((p) => items[p].flatMap((i) => i.targets)))]
    .filter((name) => targetList.some((x) => x.name === name))
    .sort();
  // A target that no longer has changes (after a sync) drops out of the filter.
  const only = filterNames.includes(filter) ? filter : '';
  const visible = (i: SyncItem) =>
    !only ||
    (i.group.part !== 'extra' &&
      (i.targets.includes(only) ||
        (i.group.part === 'mcp' && i.targets.includes(mcpClient(only)))));
  const isOpen = (key: string, byDefault: boolean) => expanded[key] ?? byDefault;
  const flip = (key: string, byDefault: boolean) =>
    setExpanded((e) => ({ ...e, [key]: !(e[key] ?? byDefault) }));

  const toggle = (set: Set<string>, key: string) => {
    const next = new Set(set);
    if (next.has(key)) next.delete(key);
    else next.add(key);
    return next;
  };

  const sync = async () => {
    setRunning(true);
    setRunError('');
    setListingError('');
    setOutcome(null);
    setFailures([]);
    setKept([]);
    setWritten(0);
    try {
      const {
        resources: result,
        failures: failed,
        kept: keptPaths,
        listingError: listingFailed = '',
      } = await runSync({
        resources:
          parts.has('skill') && parts.has('agent')
            ? 'both'
            : parts.has('skill')
              ? 'skill'
              : parts.has('agent')
                ? 'agent'
                : null,
        extras: parts.has('extra'),
        ...config.run,
        force,
      });
      setOutcome(result ?? null);
      setFailures(failed);
      setKept(keptPaths);
      setListingError(listingFailed);
      if (failed.length > 0)
        toast(t(plural('sync.toast.failed', failed.length), { count: failed.length }), 'warning');
      else if (listingFailed) toast(t('sync.listing.failed'), 'warning');
      else {
        setWritten(count);
        toast(t('sync.toast.done'), 'success');
      }
    } catch (err) {
      const message = (err as Error).message;
      setRunError(
        message === MCP_CHANGED
          ? t('sync.mcpChanged')
          : message === HOOKS_CHANGED
            ? t('sync.hooksChanged')
            : message,
      );
    } finally {
      setRunning(false);
      void invalidate(queryClient, 'syncRan');
    }
  };

  const failedTargets = new Set(failures.filter((f) => f.part !== 'extra').map((f) => f.target));
  const syncedTargets = new Set(
    (outcome?.results ?? []).map((r) => r.target).filter((name) => !failedTargets.has(name)),
  ).size;
  // Force shows where it matters: an edited copy, or a failure it would fix.
  const showForce = edited > 0 || force || failures.some((f) => f.conflict);
  const lastFailed = !outcome && !!last && last.status !== 'ok';
  const lastFailedNames: string[] = Array.isArray(last?.args?.failed_targets)
    ? last.args.failed_targets
    : [];

  const chevron = (isOpenNow: boolean, size = 15) => (
    <ChevronRight
      size={size}
      className={`shrink-0 text-ink-3 transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${isOpenNow ? 'rotate-90' : ''}`}
    />
  );

  /** The changes a row opens: a copy's files against the source, or the entries in an Agent file. */
  const changesFor = (i: SyncItem): SyncChangesTarget | null => {
    const { row: r, group: g } = i;
    if (g.part === 'target')
      return r.diff
        ? {
            kind: r.part === 'agent' ? 'agent' : 'skill',
            name: r.diff,
            title: r.name,
            targets: i.targets,
          }
        : null;
    if (g.part === 'extra')
      return r.diff && g.path
        ? {
            kind: 'extra',
            name: g.name,
            file: r.diff,
            title: `${g.name}/${r.name}`,
            targets: [g.path],
          }
        : null;
    return g.diffs && g.path
      ? {
          kind: g.part,
          name: '',
          project: g.part === 'mcp' ? g.project : undefined,
          title: shortenHome(g.path),
          targets: [g.path],
        }
      : null;
  };

  /** Why a row changes, when its status mark does not already say it. */
  const reason = (r: ChangeRow) => {
    if (r.text && !IMPLIED.has(r.text)) return t(r.text);
    if (!r.detail) return '';
    if (r.part === 'mcp') return describeMessage(t, r.detail);
    if (r.part === 'hooks') return hookMessage(t, r.detail);
    return r.detail;
  };

  const itemRow = (i: SyncItem, name: string, nested = false) => {
    const { row: r, group: g } = i;
    const changes = changesFor(i);
    const why = reason(r);
    const tone = r.icon === 'conflict' || (r.edited && force) ? 'text-warn' : 'text-ink-2';
    const body = (
      <>
        {glyph(r.icon)}
        <span className="flex min-w-0 max-w-[55%] shrink-0 font-mono font-semibold">
          {g.part === 'extra' && r.name !== g.name && (
            <span className="shrink-0 whitespace-pre font-normal text-ink-3">{`${g.name} / `}</span>
          )}
          <span className="truncate">{name}</span>
        </span>
        <span className="min-w-0 flex-1">
          {why &&
            (r.part === 'hooks' && r.detail ? (
              // A hooks reason is worded for this UI and can be long: hover shows all of it.
              <Tooltip block content={hookMessage(t, r.detail)}>
                <span className={`block truncate ${tone}`}>{why}</span>
              </Tooltip>
            ) : (
              <span className={`block truncate ${tone}`} title={r.detail ?? why}>
                {why}
              </span>
            ))}
        </span>
        {g.part === 'target' && i.targets.some((n) => failedTargets.has(n)) && (
          <span className="ss-tag bad shrink-0">{t('sync.result.lastFailed')}</span>
        )}
        {g.project && (
          <span className="ss-tag shrink-0" title={g.project}>
            {g.part === 'hooks'
              ? rootName(g.project)
              : t('sync.mcp.offList', { project: shortenHome(g.project) })}
          </span>
        )}
        {g.part !== 'target' && g.path && (
          <span
            className="min-w-0 max-w-[30%] truncate font-mono text-[12px] text-ink-3"
            title={g.path}
          >
            {shortenHome(g.path)}
          </span>
        )}
        {g.part !== 'extra' && (
          <AgentStack targets={i.targets} max={5} showRest iconSize={14} className="shrink-0" />
        )}
        <span className="flex w-4 shrink-0 justify-center text-ink-3">
          {changes && <ChevronRight size={16} />}
        </span>
      </>
    );
    const cls = `ss-r ss-srow ${changes ? 'link' : ''} ${nested ? '!pl-[52px]' : ''}`;
    return changes ? (
      <button
        key={i.key}
        type="button"
        className={cls}
        title={t('sync.copyChanges.open', { name: changes.title })}
        onClick={() => setViewing(changes)}
      >
        {body}
      </button>
    ) : (
      <div key={i.key} className={cls}>
        {body}
      </div>
    );
  };

  /** A section's rows: skills and agents by folder, so a tracked repo's hundred skills fold into one row. */
  const sectionRows = (p: Part, list: SyncItem[]) => {
    type Entry = { key: string; node: () => React.ReactNode };
    const entries: Entry[] = [];
    if (p === 'skill' || p === 'agent') {
      const byPath = new Map<string, SyncItem[]>();
      for (const i of list) {
        const path = display(i.row);
        const same = byPath.get(path);
        if (same) same.push(i);
        else byPath.set(path, [i]);
      }
      const many = list.length > OPEN_ROWS;
      for (const { folder, items: names } of groupByFolder([...byPath.keys()])) {
        const inFolder = names.flatMap((n) => byPath.get(folder + n)!.map((i) => ({ n, i })));
        if (!folder || inFolder.length === 1) {
          for (const { n, i } of inFolder)
            entries.push({ key: i.key, node: () => itemRow(i, folder ? folder + n : n) });
          continue;
        }
        const key = `folder:${p}:${folder}`;
        const isOpenNow = isOpen(key, !many);
        entries.push({
          key,
          node: () => (
            <Fragment key={key}>
              <button
                type="button"
                className="ss-r ss-srow link"
                aria-expanded={isOpenNow}
                onClick={() => flip(key, !many)}
              >
                {chevron(isOpenNow)}
                <Folder size={15} className="shrink-0 text-ink-3" />
                <span className="truncate font-mono font-semibold">{folder}</span>
                <span className="flex-1 truncate text-ink-2">
                  <Tally marks={tally(inFolder.map(({ i }) => i.row))} />
                </span>
                <AgentStack
                  targets={[...new Set(inFolder.flatMap(({ i }) => i.targets))]}
                  max={5}
                  showRest
                  iconSize={14}
                  className="shrink-0"
                />
                <span className="w-4 shrink-0" />
              </button>
              <Reveal open={isOpenNow}>
                {isOpenNow ? <div>{inFolder.map(({ n, i }) => itemRow(i, n, true))}</div> : null}
              </Reveal>
            </Fragment>
          ),
        });
      }
    } else {
      for (const i of list) entries.push({ key: i.key, node: () => itemRow(i, i.row.name) });
    }
    const moreKey = `more:${p}`;
    if (entries.length <= OPEN_ROWS + 1 || open.has(moreKey)) return entries.map((e) => e.node());
    const rest = entries.length - OPEN_ROWS;
    return [
      ...entries.slice(0, OPEN_ROWS).map((e) => e.node()),
      <button
        key={moreKey}
        type="button"
        className="ss-r ss-srow link !min-h-11 !pl-[50px] font-semibold text-ink-2"
        onClick={() => setOpen((s) => toggle(s, moreKey))}
      >
        {t(plural('sync.more', rest), { count: rest })}
      </button>,
    ];
  };

  /** Notices about one part, shown on its card above the rows. */
  const notices: Record<Part, React.ReactNode[]> = {
    skill: [
      ...conflicts.map((c) => (
        <FolderConflictNotice
          key={`conflict:${c.path}`}
          conflict={c}
          targets={targetList}
          onStop={setStopping}
        />
      )),
      ...unavailableLinks.map((name) => (
        <div key={`link:${name}`} className="ss-note warn">
          <TriangleAlert size={16} />
          <span>{t('sync.sourceLinkUnavailable', { name })}</span>
        </div>
      )),
      ...(outcome?.context_cost?.warnings ?? []).map((w) => (
        <div key={`budget:${w.type}/${w.target}`} className="ss-note warn !items-center">
          <Gauge size={16} className="!mt-0 self-start" />
          <span className="flex min-w-0 flex-1 flex-col gap-1.5">
            <span>
              <b>{t(w.type === 'always_loaded' ? 'sync.budget.always' : 'sync.budget.onDemand')}</b>{' '}
              <span className="text-ink-2">
                {t('sync.budget.detail', {
                  actual: formatTokenK(w.actual),
                  budget: formatTokenK(w.budget),
                  target: w.target,
                })}
                {w.unused &&
                  ` ${t(plural('sync.budget.unused', w.unused.unused_skills), {
                    count: w.unused.unused_skills,
                    days: w.unused.days,
                    tokens: formatTokenK(w.unused.unused_tokens),
                  })}`}
              </span>
            </span>
            {w.top_offenders.length > 0 && (
              <span className="flex flex-wrap items-center gap-1.5">
                <span className="text-ink-3">{t('sync.budget.largest')}</span>
                {w.top_offenders.slice(0, 3).map((o) => (
                  <span key={o.name} className="ss-tag max-w-full gap-1.5 font-mono" title={o.name}>
                    <span className="truncate">{shortSkillName(o.name)}</span>
                    <span className="text-ink-3">{formatTokenK(o.tokens)}</span>
                  </span>
                ))}
              </span>
            )}
          </span>
          <Link to="/context" className="ss-btn sm shrink-0">
            {t('sync.budget.analyze')}
          </Link>
        </div>
      )),
      outcome?.unmatched?.length ? (
        <UnmatchedNotices key="unmatched" items={outcome.unmatched} />
      ) : null,
      outcome?.shared_names?.length ? (
        <SharedNameNotices key="shared" items={outcome.shared_names} />
      ) : null,
      outcome?.path_overlap ? (
        <div key="overlap" className="ss-note warn !items-center">
          <TriangleAlert size={16} />
          <span className="flex-1">
            {t(plural('sync.pathOverlap', outcome.path_overlap), {
              count: outcome.path_overlap,
            })}
          </span>
          <Link to="/doctor" className="ss-btn sm">
            {t('sync.openDoctor')}
          </Link>
        </div>
      ) : null,
    ].filter(Boolean),
    agent: [],
    extra: [],
    mcp: [
      plan?.notices?.length ? <MCPNotices key="notices" notices={plan.notices} /> : null,
      mcp.data?.previewError ? (
        <div key="error" className="ss-note bad">
          <AlertCircle size={16} />
          <SyncError error={mcp.data.previewError} />
        </div>
      ) : null,
      allConfig.migrationOnly ? (
        <div key="migrate" className="ss-note">
          <RefreshCw size={16} />
          <span>{t('sync.migrateMcpSource')}</span>
        </div>
      ) : null,
      outcome && mcpOver.over.length > 0 ? <MCPBudgetWarnings key="budget" {...mcpOver} /> : null,
    ].filter(Boolean),
    hooks: [
      hooks.data?.previewError ? (
        <div key="error" className="ss-note bad">
          <AlertCircle size={16} />
          <SyncError error={hooks.data.previewError} />
          {Boolean(hooks.data.source.problems?.length) && (
            <Link to="/hooks" className="ss-btn sm shrink-0">
              {t('sync.openHooks')}
            </Link>
          )}
        </div>
      ) : null,
    ].filter(Boolean),
  };

  const blocked: Partial<Record<Part, [string, string, string]>> = {
    ...(allConfig.mcpBlocked && { mcp: ['sync.mcpBlocked', '/mcp', 'sync.openMcp'] }),
    ...(allConfig.hooksBlocked && { hooks: ['sync.hooksBlocked', '/hooks', 'sync.openHooks'] }),
  };

  const section = (p: Part) => {
    const list = items[p].filter(visible);
    const notes = notices[p];
    const on = parts.has(p);
    if (!list.length && !notes.length) return null;
    const n = list.filter((i) => i.row.counts).length;
    return (
      <section key={p} className="flex flex-col gap-2.5">
        <div className="flex min-h-7 flex-wrap items-center gap-x-2.5 gap-y-1">
          <Checkbox
            size="sm"
            label={PART_LABEL[p]}
            className="text-[15px] font-semibold"
            checked={on}
            disabled={running}
            onChange={() => setOff((s) => toggle(s, p) as Set<Part>)}
          />
          {n > 0 && (
            <span className="text-[13px] text-ink-3">
              {t(plural('sync.changes', n), { count: n })}
            </span>
          )}
          {!on && <span className="text-[13px] text-ink-3">· {t('sync.section.off')}</span>}
          {blocked[p] && (
            <>
              <span className="flex items-center gap-1.5 text-[13px] text-warn">
                <TriangleAlert size={14} className="shrink-0" />
                {t(blocked[p]![0])}
              </span>
              <Link to={blocked[p]![1]} className="text-[13px] font-semibold">
                {t(blocked[p]![2])}
              </Link>
            </>
          )}
        </div>
        <Reveal open={on || notes.length > 0}>
          {on || notes.length > 0 ? (
            <div className="ss-list ss-srows">
              {notes.length > 0 && <div className="ss-quiet">{notes}</div>}
              {on && sectionRows(p, list)}
            </div>
          ) : null}
        </Reveal>
      </section>
    );
  };

  const rendered = PARTS.map((p) => [p, section(p)] as const);
  const sections = rendered.flatMap(([, node]) => (node ? [node] : []));
  const quiet = rendered.flatMap(([p, node]) => (parts.has(p) && !node ? [PART_LABEL[p]] : []));
  // Changes in a part left out of the run mean the targets do not match the source yet.
  const leftOut = PARTS.some((p) => !parts.has(p) && items[p].some((i) => i.row.counts));
  // A kept copy stays listed after a sync, so done means nothing left to write.
  const done =
    written > 0 && !running && failures.length === 0 && !loading && count === 0 && !leftOut;

  // The status line and the pinned bar show the same count; the header and the bar the same actions.
  // The tour points at the header's.
  const tallyLine = !loading && Object.values(total).some(Boolean) && (
    <span className="text-[13px]">
      <Tally marks={total} />
    </span>
  );
  const filterSelect = filterNames.length > 1 && (
    <Select
      // Beside the pill buttons, the field takes their corners and padding, whatever the theme sets.
      className="min-w-36 [&_.ss-inp]:rounded-btn [&_.ss-inp]:px-3.5"
      prefix={t('sync.filter.label')}
      value={only}
      onChange={setFilter}
      options={[
        { value: '', label: t('sync.filter.all') },
        ...filterNames.map((name) => ({
          value: name,
          label: name,
          icon: <AgentIcon target={name} size={14} />,
        })),
      ]}
    />
  );
  const syncActions = (tour: boolean) => (
    <div
      className="flex flex-wrap items-center justify-end gap-2 sm:flex-nowrap"
      data-tour={tour ? 'sync-actions' : undefined}
    >
      {toDiscard.length > 0 && (
        <Button variant="ghost" disabled={running} onClick={() => setDiscarding(true)}>
          <Undo2 size={16} />
          {t('sync.discard')}
        </Button>
      )}
      {filterSelect}
      <span className="ss-btnpair">
        <Button
          variant="primary"
          onClick={sync}
          loading={running}
          disabled={loading || parts.size === 0}
        >
          {!running && <RefreshCw size={16} />}
          {count > 0 ? t(plural('sync.run', count), { count }) : t('sync.run.none')}
        </Button>
        {showForce && (
          <Button
            variant="primary"
            aria-label={
              force ? `${t('sync.moreOptions')}, ${t('sync.forceOn')}` : t('sync.moreOptions')
            }
            aria-haspopup="menu"
            aria-expanded={syncMenu !== null}
            disabled={running}
            onClick={(e) => {
              const r = e.currentTarget.getBoundingClientRect();
              setSyncMenu({ x: r.right, y: r.bottom + 4 });
            }}
          >
            <ChevronDown size={15} />
            {force && <span className="size-1.5 rounded-full bg-warn" aria-hidden="true" />}
          </Button>
        )}
      </span>
    </div>
  );

  return (
    <div className="animate-page-in flex flex-col gap-5">
      <PageHeader
        className="!mb-0"
        title={t('sync.title')}
        actionsOnTitleRow
        actionsAlign="end"
        narrowTitle
        actions={syncActions(true)}
        subtitle={
          <span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-[13px] text-ink-3">
            {tallyLine && (
              <>
                {tallyLine}
                <span aria-hidden="true">·</span>
              </>
            )}
            {last ? (
              <span
                className="inline-flex items-center gap-1.5"
                title={formatDateTime(last.ts, locale)}
              >
                <span
                  className={`size-[7px] rounded-full ${last.status === 'ok' ? 'bg-ok' : 'bg-bad'}`}
                  aria-hidden="true"
                />
                {last.status === 'ok' && <span className="sr-only">{t('sync.last.ok')}:</span>}
                {t('sync.last.line', { when: formatRelativeTime(last.ts, locale) })}
                {last.status !== 'ok' && <span className="text-bad">{t('sync.last.failed')}</span>}
              </span>
            ) : (
              <span>{t('sync.last.never')}</span>
            )}
            <span aria-hidden="true">·</span>
            <Link to="/log" className="font-semibold">
              {t('sync.logLink')}
            </Link>
            <span aria-hidden="true">·</span>
            <Link to="/backup" className="font-semibold">
              {t('sync.backupLink')}
            </Link>
          </span>
        }
      />

      {/* The actions sit in the header; once it scrolls away, a bar pinned to the top repeats them.
          The bar mounts already stuck, so it never takes room in the page. The marker and the bar's
          zero-height holder each take back their gap in the page column. */}
      <div ref={sentinel} aria-hidden className="-mt-5 h-0" />
      <div className="sticky top-0 z-20 -mt-5 h-0">
        {stuck && (
          <div className="ss-stickbar stuck animate-fade-in">
            <div className="flex min-h-9 flex-wrap items-center gap-x-3.5 gap-y-2">
              <span className="ss-h2">{t('sync.title')}</span>
              {tallyLine}
              <span className="flex-1" />
              {syncActions(false)}
            </div>
          </div>
        )}
      </div>

      {shownSyncMenu && (
        <SkillContextMenu
          // The chevron leaves once nothing needs Force, and its menu goes with it.
          open={syncMenu !== null && showForce}
          anchorPoint={shownSyncMenu}
          align="end"
          onClose={() => setSyncMenu(null)}
          items={[
            {
              key: 'force',
              label: 'Force',
              description: t('sync.forceHint'),
              checked: force,
              icon: force ? <SquareCheck size={14} /> : <Square size={14} />,
              onSelect: () => setForce(!force),
            },
          ]}
        />
      )}

      {lastFailed && (last.msg || lastFailedNames.length > 0) && (
        <div className="ss-list">
          <div className="ss-r !min-h-0 py-3 text-[13px]">
            <TriangleAlert size={16} className="shrink-0 self-start text-bad" />
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <b>
                {lastFailedNames.length > 0
                  ? t('sync.last.failedFor', { targets: joinList(lastFailedNames, locale) })
                  : t('sync.last.failedAll')}
              </b>
              {last.msg && <SyncError error={last.msg} />}
            </span>
            <Link to="/log" className="ss-btn sm shrink-0">
              {t('sync.last.openLog')}
            </Link>
          </div>
        </div>
      )}
      {runError && (
        <div className="ss-list">
          <div className="ss-r !min-h-0 py-3 text-[13px]">
            <AlertCircle size={16} className="shrink-0 self-start text-bad" />
            <SyncError key={runError} error={runError} />
          </div>
        </div>
      )}
      {/* contents: an empty result takes no gap in the page column. */}
      <div className="ss-calm contents">
        <SyncResult
          failures={failures}
          warnings={[...otherWarnings(outcome), ...keptLines(kept, t)]}
          synced={syncedTargets}
          force={force}
          onForce={() => setForce(true)}
        />
        <ListingSettingsNotice settings={outcome?.listing_settings} error={listingError} />
      </div>

      {(loading || diff.error || done || (previewEmpty && !leftOut)) && (
        <div className="ss-list">
          {loading ? (
            <div className="ss-r gap-2 text-[13px] text-ink-2">
              <Spinner size="sm" />
              {t('sync.checking')}
            </div>
          ) : diff.error ? (
            <div className="ss-r text-[13px] text-bad">
              <AlertCircle size={16} />
              <SyncError error={diff.error.message} />
            </div>
          ) : diffs.length === 0 && previewEmpty && !done ? (
            <div className="ss-r text-[13px] text-ink-2">
              <span className="flex-1">{t('sync.noTargets')}</span>
              <Link to="/targets" className="ss-btn sm">
                {t('sync.addTarget')}
              </Link>
            </div>
          ) : done ? (
            <div className="ss-r animate-page-in !min-h-[72px] gap-3.5">
              <span className="ss-glyph add !size-8">
                <CircleCheck size={17} />
              </span>
              <span className="flex flex-col gap-0.5">
                <b className="text-[15px]">{t(plural('sync.done', written), { count: written })}</b>
                <span className="text-[13px] text-ink-2">{t('sync.done.sub')}</span>
              </span>
            </div>
          ) : (
            <div className="ss-r text-[13px]">
              <CircleCheck size={16} className="text-ok" />
              {t('sync.nothing')}
            </div>
          )}
        </div>
      )}

      {!loading && !diff.error && sections}
      {!loading && !diff.error && sections.length > 0 && quiet.length > 0 && !only && (
        <p className="-mt-1 text-[13px] text-ink-3">
          {t('sync.quiet', { parts: joinList(quiet, locale) })}
        </p>
      )}

      {!loading &&
        (ignored.length > 0 ||
          skipped.length > 0 ||
          local.length > 0 ||
          resources.inSync.length > 0) && (
          <section className="flex flex-col gap-2.5">
            <h2 className="ss-h2">{t('sync.others')}</h2>
            <div className="ss-list">
              {skipped.map((d) => (
                <div key={d.target} className="ss-r !min-h-11 text-[13px]">
                  <TriangleAlert size={15} className="ml-6 shrink-0 text-warn" />
                  <span className="min-w-0 flex-1">
                    <b>
                      {t(plural('sync.skipped', d.skippedCount ?? 0), {
                        count: d.skippedCount ?? 0,
                        name: d.target,
                      })}
                    </b>{' '}
                    <span className="text-ink-2">
                      {skippedHintKeys(d)
                        .map((key) => t(key, { name: d.target }))
                        .join(' ')}
                    </span>
                  </span>
                  <Link
                    to={`/targets/${encodeURIComponent(d.target)}`}
                    className="shrink-0 font-semibold"
                  >
                    {t('sync.skipped.open')}
                  </Link>
                </div>
              ))}
              {local.length > 0 && (
                <>
                  <div className="ss-r !min-h-11 text-[13px]">
                    <button
                      type="button"
                      className="flex min-w-0 flex-1 items-center gap-2.5 text-left"
                      aria-expanded={open.has('local')}
                      onClick={() => setOpen((s) => toggle(s, 'local'))}
                    >
                      {chevron(open.has('local'), 14)}
                      <ArrowDownToLine size={15} className="shrink-0 text-ink-3" />
                      <span>
                        <b>{t(plural('sync.local', local.length), { count: local.length })}</b>{' '}
                        <span className="text-ink-2">
                          {t(collectable > 0 ? 'sync.local.hint' : 'sync.local.hintForeign')}
                        </span>
                      </span>
                    </button>
                    {collectable > 0 && (
                      <button
                        type="button"
                        className="shrink-0 font-semibold"
                        onClick={() => setCollecting(true)}
                      >
                        {t('sync.local.collect')}
                      </button>
                    )}
                  </div>
                  <Reveal open={open.has('local')}>
                    {open.has('local') ? (
                      <div className="flex flex-col gap-3.5 px-[18px] pb-[18px] pt-3.5 [border-top:var(--sep)]">
                        {localByTarget.map(({ target, items: entries }) => (
                          <div key={target} className="flex flex-col gap-2">
                            <div className="flex items-center gap-2">
                              <TargetChip target={target} label={target} />
                              <span className="text-[12px] text-ink-3">{entries.length}</span>
                            </div>
                            <div className="grid grid-cols-2 gap-x-6 gap-y-1.5 pl-[5px] font-mono text-[12.5px]">
                              {entries.map((i) => {
                                const name =
                                  i.kind === 'agent' ? formatAgentDisplayName(i.skill) : i.skill;
                                return (
                                  <span
                                    key={`${i.kind}:${i.skill}`}
                                    className="flex min-w-0 items-center gap-1.5"
                                    title={name}
                                  >
                                    {i.kind === 'agent' ? (
                                      <Bot size={13} className="shrink-0 text-ink-3" />
                                    ) : (
                                      <Puzzle size={13} className="shrink-0 text-ink-3" />
                                    )}
                                    <span className="truncate">{name}</span>
                                    {i.foreign && (
                                      <span
                                        className="ss-tag shrink-0 font-sans"
                                        title={t('sync.local.foreignTip')}
                                      >
                                        {t('sync.local.foreign')}
                                      </span>
                                    )}
                                  </span>
                                );
                              })}
                            </div>
                          </div>
                        ))}
                      </div>
                    ) : null}
                  </Reveal>
                </>
              )}
              {ignored.length > 0 && (
                <>
                  <div className="ss-r !min-h-11 text-[13px]">
                    <button
                      type="button"
                      className="flex min-w-0 flex-1 items-center gap-2.5 text-left"
                      aria-expanded={open.has('ignored')}
                      onClick={() => setOpen((s) => toggle(s, 'ignored'))}
                    >
                      {chevron(open.has('ignored'), 14)}
                      <EyeOff size={15} className="shrink-0 text-ink-3" />
                      <span>
                        <b>
                          {t(plural('sync.ignored', ignored.length), { count: ignored.length })}
                        </b>{' '}
                        <span className="text-ink-2">{t('sync.ignored.by')}</span>
                      </span>
                    </button>
                    <Link to="/config" className="shrink-0 font-semibold">
                      {t('sync.ignored.edit')}
                    </Link>
                  </div>
                  <Reveal open={open.has('ignored')}>
                    {open.has('ignored') ? (
                      <div className="flex flex-col gap-3.5 px-[18px] pb-[18px] pt-3.5 [border-top:var(--sep)]">
                        {(
                          [
                            ['Skills', '.skillignore', skillIgnored],
                            ['Agents', '.agentignore', agentIgnored],
                          ] as const
                        )
                          .filter(([, , names]) => names.length > 0)
                          .map(([label, file, names]) => (
                            <ScopeRow key={file} label={`${label} · ${names.length}`} sub={file}>
                              <div className="flex flex-col gap-2">
                                {groupByFolder(names).map(({ folder, items: names2 }) => (
                                  <div key={folder} className="flex flex-col gap-1.5">
                                    {folder && (
                                      <div className="flex items-center gap-[7px] font-mono text-[12.5px] text-ink-2">
                                        <Folder size={14} className="shrink-0 text-ink-3" />
                                        {folder}
                                      </div>
                                    )}
                                    <div
                                      className={`grid grid-cols-2 gap-x-6 gap-y-1.5 font-mono text-[12.5px] ${folder ? 'pl-[21px]' : ''}`}
                                    >
                                      {names2.map((name) => (
                                        <span key={name} className="truncate" title={folder + name}>
                                          {name}
                                        </span>
                                      ))}
                                    </div>
                                  </div>
                                ))}
                              </div>
                            </ScopeRow>
                          ))}
                      </div>
                    ) : null}
                  </Reveal>
                </>
              )}
              {resources.inSync.length > 0 && (
                <>
                  <button
                    type="button"
                    className="ss-r !min-h-11 w-full gap-2.5 text-left text-[13px]"
                    aria-expanded={open.has('inSync')}
                    onClick={() => setOpen((s) => toggle(s, 'inSync'))}
                  >
                    {chevron(open.has('inSync'), 14)}
                    <CircleCheck size={15} className="shrink-0 text-ok" />
                    <b>
                      {t(plural('sync.inSync', resources.inSync.length), {
                        count: resources.inSync.length,
                      })}
                    </b>
                    <span className="flex-1" />
                    {!open.has('inSync') && (
                      <AgentStack targets={resources.inSync} max={6} showRest iconSize={14} />
                    )}
                  </button>
                  <Reveal open={open.has('inSync')}>
                    <div className="flex flex-col px-[18px] pb-[18px] pt-4 [border-top:var(--sep)] [&>*+*]:mt-3.5 [&>*+*]:pt-3.5 [&>*+*]:[border-top:var(--sep)]">
                      {inSync.global.length > 0 && (
                        <ScopeRow
                          icon={<Globe size={13} />}
                          label={`${t('resources.targets.global')} · ${inSync.global.length}`}
                        >
                          <div className="flex flex-wrap gap-2">
                            {inSync.global.map((name) => (
                              <TargetChip key={name} target={name} label={name} />
                            ))}
                          </div>
                        </ScopeRow>
                      )}
                      {inSync.projects.length > 0 && (
                        <ScopeRow
                          icon={<Folder size={13} />}
                          label={`${t('resources.targets.projects')} · ${resources.inSync.length - inSync.global.length}`}
                        >
                          <div className="flex flex-col gap-2">
                            {inSync.projects.map(({ project, tools }) => (
                              <div
                                key={project}
                                className="grid grid-cols-[120px_minmax(0,1fr)] items-center gap-2.5"
                              >
                                <span
                                  className="truncate font-mono text-[12.5px] text-ink-2"
                                  title={project}
                                >
                                  {project}
                                </span>
                                <div className="flex flex-wrap gap-2">
                                  {tools.map((tool) => (
                                    <TargetChip
                                      key={tool}
                                      target={`${project}@${tool}`}
                                      label={tool}
                                    />
                                  ))}
                                </div>
                              </div>
                            ))}
                          </div>
                        </ScopeRow>
                      )}
                    </div>
                  </Reveal>
                </>
              )}
            </div>
          </section>
        )}

      {collecting && <CollectDialog onClose={() => setCollecting(false)} />}
      <SyncChangesDialog open={viewing} onClose={() => setViewing(null)} />
      {discarding && (
        <UninstallDialog
          kind="skill"
          selection={toDiscard}
          all={skillList}
          onClose={() => setDiscarding(false)}
        />
      )}
      {stopTarget && (
        <SkillsOffDialog
          target={stopTarget}
          readFrom={targetList.find((x) => x.name === stopConflict?.keep)}
          managed={[
            ...(stopTarget.agentPath ? ['Agents'] : []),
            ...(mcp.data?.paths[mcpClient(stopTarget.name)] ? ['MCP'] : []),
          ]}
          onClose={() => setStopping('')}
          onStopped={(removed) => {
            setStopping('');
            void invalidate(queryClient, 'targetsChanged');
            toast(
              t(plural('targetDetail.skillsOff.stopped', removed), {
                name: stopTarget.name,
                count: removed,
              }),
              'success',
            );
          }}
        />
      )}
    </div>
  );
}
