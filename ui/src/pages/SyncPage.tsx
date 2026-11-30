import { Fragment, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  AlertCircle,
  ArrowDownToLine,
  Bot,
  ChevronRight,
  CircleCheck,
  CircleMinus,
  EyeOff,
  FileDiff,
  Folder,
  FolderPlus,
  Gauge,
  Globe,
  Import,
  Minus,
  Plug,
  Plus,
  Puzzle,
  RefreshCw,
  TriangleAlert,
  Webhook,
} from 'lucide-react';
import { api, formatTokenK, type SyncResponse } from '../api/client';
import AgentIcon from '../components/AgentIcon';
import AgentStack from '../components/AgentStack';
import AgentTile from '../components/AgentTile';
import Button from '../components/Button';
import CollectDialog from '../components/CollectDialog';
import SyncChangesDialog, { type SyncChangesTarget } from '../components/sync/SyncChangesDialog';
import { Checkbox } from '../components/Input';
import PageHeader from '../components/PageHeader';
import Reveal from '../components/Reveal';
import Spinner from '../components/Spinner';
import Tooltip from '../components/Tooltip';
import { useToast } from '../components/Toast';
import { hookLabel, hookMessage, rootName } from '../components/hooks/hooksView';
import MCPNotices from '../components/mcp/MCPNotices';
import MCPBudgetWarnings from '../components/context/MCPBudgetWarnings';
import { describeMessage, mcpClient, targetLabel } from '../components/mcp/mcpView';
import {
  changeSets,
  countChanges,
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
  type ChangeGroup,
  type Part,
  type RowIcon,
  type SyncFailure,
} from '../components/sync/syncView';
import FolderConflictNotice from '../components/sync/FolderConflictNotice';
import SyncResult from '../components/sync/SyncResult';
import SharedNameNotices from '../components/sync/SharedNameNotices';
import UnmatchedNotices from '../components/sync/UnmatchedNotices';
import SyncError from '../components/sync/SyncError';
import SkillsOffDialog from '../components/targets/SkillsOffDialog';
import SegmentedControl from '../components/SegmentedControl';
import { UninstallDialog } from '../components/resources/UninstallDialog';
import { joinList } from '../components/targets/targetView';
import { formatDateTime, formatRelativeTime, useI18n, useT, plural } from '../i18n';
import { shortenHome } from '../lib/paths';
import { formatAgentDisplayName, formatTrackedRepoName } from '../lib/resourceNames';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import {
  useDiffQuery,
  useHooksQuery,
  useMcpQuery,
  useSkillsQuery,
  useSyncedTargetsQuery,
} from '../hooks/useSharedQueries';
import { invalidate } from '../lib/queryEvents';
import { useSyncMatrix } from '../hooks/useSyncMatrix';
import Switch from '../components/Switch';

const ROW_ICON: Record<RowIcon, [typeof Plus, string]> = {
  add: [Plus, 'text-ok'],
  adopt: [Import, 'text-info'],
  update: [RefreshCw, 'text-info'],
  remove: [Minus, 'text-bad'],
  kept: [CircleMinus, 'text-ink-3'],
  conflict: [TriangleAlert, 'text-warn'],
};
/** A row's icon; `small` for names in a grid. Plus and minus draw thinner, so they go a size up. */
function rowIcon(icon: RowIcon, small = false) {
  const [Icon, tone] = ROW_ICON[icon];
  return (
    <Icon
      size={(icon === 'add' || icon === 'remove' ? 16 : 15) - (small ? 3 : 0)}
      className={`shrink-0 ${tone}`}
    />
  );
}
const PART_ICON: Record<Part, React.ReactNode> = {
  skill: <Puzzle size={14} />,
  agent: <Bot size={14} />,
  extra: <FolderPlus size={14} />,
  mcp: <Plug size={14} />,
  hooks: <Webhook size={14} />,
};
const PART_LABEL: Record<Part, string> = {
  skill: 'Skills',
  agent: 'Agents',
  extra: 'Extras',
  mcp: 'MCP',
  hooks: 'Hooks',
};
const PARTS = Object.keys(PART_LABEL) as Part[];
/** A target with more rows than this starts collapsed. */
const OPEN_ROWS = 8;
const SET_LABEL = [
  ['add', 'sync.set.add'],
  ['update', 'sync.set.update'],
  ['remove', 'sync.set.remove'],
  ['kept', 'sync.set.kept'],
] as const;
const GROUP_BODY =
  'flex flex-col gap-4 pb-[18px] pl-[52px] pr-[18px] pt-3.5 [border-top:var(--sep)]';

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
  const extras = useQuery({
    queryKey: queryKeys.extrasDiff(),
    queryFn: () => api.diffExtras(),
    staleTime: staleTimes.extras,
  });
  const mcp = useMcpQuery({ staleTime: staleTimes.extras });
  const hooks = useHooksQuery({ staleTime: staleTimes.extras });
  const log = useQuery({
    queryKey: queryKeys.log('ops', 20, { cmd: 'sync' }),
    queryFn: () => api.listLog('ops', 20, { cmd: 'sync' }),
    staleTime: staleTimes.log,
  });

  const [off, setOff] = useState<Set<Part>>(new Set());
  const [force, setForce] = useState(false);
  // The bar draws its bottom line once the line above it scrolls away.
  const [stuck, setStuck] = useState(false);
  const sentinel = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = sentinel.current;
    if (!el || typeof IntersectionObserver === 'undefined') return;
    const io = new IntersectionObserver(([e]) => setStuck(!e.isIntersecting));
    io.observe(el);
    return () => io.disconnect();
  }, []);
  const [open, setOpen] = useState<Set<string>>(new Set());
  const [collecting, setCollecting] = useState(false);
  const [running, setRunning] = useState(false);
  const [runError, setRunError] = useState('');
  const [outcome, setOutcome] = useState<SyncResponse | null>(null);
  const [failures, setFailures] = useState<SyncFailure[]>([]);
  const [stopping, setStopping] = useState('');
  const [view, setView] = useState<'change' | 'target'>('change');
  // Explicit open/closed per group; unset follows each group's default.
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});
  const [viewing, setViewing] = useState<SyncChangesTarget | null>(null);
  const [discarding, setDiscarding] = useState(false);

  const plan = mcp.data?.plan;
  const hooksPlan = hooks.data?.plan;
  const parts = new Set(PARTS.filter((p) => !off.has(p)));
  const diffs = diff.data?.diffs ?? [];
  const resources = resourceGroups(diffs, targets.data?.targets ?? [], parts, force, {
    skill: diff.data?.ignored_skills,
    agent: diff.data?.agent_ignored_skills,
  });
  const config = reviewSyncConfig(
    parts.has('mcp') ? plan : null,
    parts.has('hooks') ? hooksPlan : null,
  );
  const resourceRows = [
    ...resources.groups,
    ...(parts.has('extra') ? extraGroups(extras.data?.extras ?? [], force) : []),
  ];
  const groups = [...resourceRows, ...config.mcpRows, ...config.hookRows];
  const count = countChanges(resourceRows) + config.count;
  const previewEmpty = groups.length === 0 && !config.migrationOnly;
  const edited = countEdited(groups);
  const total = tally(groups.flatMap((g) => g.rows).filter((r) => r.counts));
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
  const skillIgnored = parts.has('skill') ? (diff.data?.ignored_skills ?? []) : [];
  const agentIgnored = parts.has('agent') ? (diff.data?.agent_ignored_skills ?? []) : [];
  const ignored = [...skillIgnored, ...agentIgnored];
  const inSync = groupInSync(resources.inSync);
  const skipped = parts.has('skill') ? diffs.filter((d) => (d.skippedCount ?? 0) > 0) : [];
  const last = log.data?.entries.find((e) => !e.args?.dry_run);
  const targetList = targets.data?.targets ?? [];
  const conflicts = diff.data?.folder_conflicts ?? [];
  const unavailableLinks = diff.data?.unavailable_source_links ?? [];
  const stopTarget = targetList.find((x) => x.name === stopping);
  const stopConflict = conflicts.find((c) => c.stop.includes(stopping));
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
  const display = (r: ChangeGroup['rows'][number]) =>
    r.part === 'skill'
      ? formatTrackedRepoName(relPaths.get(r.name) ?? r.name.replace(/__/g, '/'))
      : r.name;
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
    setOutcome(null);
    setFailures([]);
    try {
      const { resources: result, failures: failed } = await runSync({
        resources:
          parts.has('skill') && parts.has('agent')
            ? 'both'
            : parts.has('skill')
              ? 'skill'
              : parts.has('agent')
                ? 'agent'
                : null,
        extras: parts.has('extra') && !!extras.data?.extras.length,
        ...config.run,
        force,
      });
      setOutcome(result ?? null);
      setFailures(failed);
      if (failed.length > 0)
        toast(t(plural('sync.toast.failed', failed.length), { count: failed.length }), 'warning');
      else toast(t('sync.toast.done'), 'success');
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

  const chevron = (open: boolean, size = 15) => (
    <ChevronRight
      size={size}
      className={`shrink-0 text-ink-3 transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${open ? 'rotate-90' : ''}`}
    />
  );

  /** A group head's content; targets wrap it in a button that collapses them. */
  const groupHead = (g: ChangeGroup) => {
    const n = countChanges([g]);
    return (
      <>
        {g.part === 'extra' ? (
          <span className="ss-cat sm extra">{PART_ICON.extra}</span>
        ) : (
          <AgentTile target={g.name} />
        )}
        <span className="font-semibold">
          {g.part === 'mcp' ? targetLabel(g.name) : g.part === 'hooks' ? hookLabel(g.name) : g.name}
        </span>
        <span className="ss-tag">
          {g.part === 'mcp' ? 'MCP' : g.part === 'hooks' ? 'Hooks' : g.mode}
        </span>
        {g.path && (
          <span className="min-w-0 truncate font-mono text-[12px] text-ink-3" title={g.path}>
            {shortenHome(g.path)}
          </span>
        )}
        {g.part === 'target' && failedTargets.has(g.name) && (
          <span className="ss-tag bad shrink-0">{t('sync.result.lastFailed')}</span>
        )}
        {g.project && (
          <span className="ss-tag shrink-0" title={g.project}>
            {g.part === 'hooks'
              ? rootName(g.project)
              : t('sync.mcp.offList', { project: shortenHome(g.project) })}
          </span>
        )}
        <span className="flex-1" />
        {g.diffs && g.path && (
          <Button
            variant="ghost"
            size="sm"
            className="shrink-0"
            onClick={() =>
              setViewing({
                kind: g.part === 'mcp' ? 'mcp' : 'hooks',
                name: '',
                project: g.part === 'mcp' ? g.project : undefined,
                title: shortenHome(g.path!),
                targets: [g.path!],
              })
            }
          >
            <FileDiff size={14} />
            {t('sync.copyChanges.view')}
          </Button>
        )}
        {n > 0 && (
          <span className="shrink-0 text-[12px] text-ink-2">
            {t(plural('sync.changes', n), { count: n })}
          </span>
        )}
      </>
    );
  };

  /** A name that opens what sync would change in its copies. */
  const diffButton = (name: string, full: string, open: SyncChangesTarget) => (
    <button
      type="button"
      className="-mx-1.5 -my-[3px] flex min-w-0 cursor-pointer items-center gap-1.5 rounded-[var(--r-sm)] px-1.5 py-[3px] text-ink hover:bg-sel"
      title={t('sync.copyChanges.open', { name: full })}
      onClick={() => setViewing(open)}
    >
      <span className="truncate">{name}</span>
      <FileDiff size={13} className="shrink-0 text-ink-3" />
    </button>
  );

  const changeRows = (g: ChangeGroup) =>
    g.rows.map((r) => (
      <div key={r.key} className="ss-r !min-h-[46px]">
        {rowIcon(r.icon)}
        <span className={`ss-cat sm ${r.part}`}>{PART_ICON[r.part]}</span>
        <span
          className="flex w-[220px] shrink-0 font-mono text-[13px] font-semibold"
          title={r.diff ? undefined : r.name}
        >
          {r.diff && g.part === 'extra' && g.path ? (
            diffButton(r.name, r.name, {
              kind: 'extra',
              name: g.name,
              file: r.diff,
              title: `${g.name}/${r.name}`,
              targets: [g.path],
            })
          ) : (
            <span className="truncate">{r.name}</span>
          )}
        </span>
        {r.part === 'hooks' && r.detail ? (
          // A hooks reason is worded for this UI and can be long: hover shows all of it.
          <span className="min-w-0 flex-1">
            <Tooltip block content={hookMessage(t, r.detail)}>
              <span
                className={`block truncate text-[13px] ${r.icon === 'conflict' ? 'text-warn' : 'text-ink-2'}`}
              >
                {r.text ? t(r.text) : hookMessage(t, r.detail)}
              </span>
            </Tooltip>
          </span>
        ) : (
          <span
            className={`min-w-0 flex-1 truncate text-[13px] ${r.icon === 'conflict' ? 'text-warn' : 'text-ink-2'}`}
            title={r.detail}
          >
            {r.text ? t(r.text) : r.part === 'mcp' ? describeMessage(t, r.detail) : r.detail}
          </span>
        )}
      </div>
    ));

  /** Skill and agent changes as names by folder, three to a line: hundreds of rows stay readable. */
  const itemGrid = (rows: ChangeGroup['rows'], targets: string[], icons = true, from = '') => {
    // A skill and an agent can share a display path, so a path holds a list.
    const byPath = new Map<string, ChangeGroup['rows']>();
    for (const r of rows) byPath.set(display(r), [...(byPath.get(display(r)) ?? []), r]);
    return groupByFolder([...byPath.keys()]).map(({ folder, items }) => {
      // The head already names the shared root, so a folder drops it.
      const label = (
        from && folder.startsWith(`${from}/`) && folder !== `${from}/`
          ? folder.slice(from.length + 1)
          : folder
      ).replace(/\/$/, '');
      const entries = items.flatMap((name) => byPath.get(folder + name)!.map((r) => ({ name, r })));
      return (
        <div key={folder} className="flex flex-col gap-1.5">
          {folder && (
            <div className="flex items-center gap-[7px] text-[12px] font-semibold text-ink-3">
              <Folder size={14} className="shrink-0" />
              <span className="font-mono">{label}</span> · {entries.length}
            </div>
          )}
          <div
            className={`flex flex-wrap gap-x-3.5 gap-y-1.5 font-mono text-[12.5px] ${folder ? 'pl-[21px]' : ''}`}
          >
            {entries.map(({ name, r }) => {
              const why = r.text ? t(r.text) : r.detail;
              return (
                <span
                  key={r.key}
                  className="flex min-w-0 max-w-full items-center gap-1.5"
                  title={why ? `${folder + name} · ${why}` : folder + name}
                >
                  {icons && rowIcon(r.icon, true)}
                  {r.diff ? (
                    diffButton(name, folder + name, {
                      kind: r.part === 'agent' ? 'agent' : 'skill',
                      name: r.diff,
                      title: r.name,
                      targets,
                    })
                  ) : (
                    <span className="truncate">{name}</span>
                  )}
                </span>
              );
            })}
          </div>
        </div>
      );
    });
  };

  const setCard = (set: ReturnType<typeof changeSets>[number], index: number) => {
    const n = countChanges(set.targets);
    const open = isOpen(set.key, index === 0);
    const parts = new Set(set.rows.map((r) => r.part));
    const counts = tally(set.rows);
    const shown = SET_LABEL.filter(([icon]) => counts[icon]);
    const noun = (count: number) =>
      (parts.size === 1 ? [...parts][0] : 'item') + (count === 1 ? '' : 's');
    // Where the changes come from, when they share one: the tracked repo or folder.
    const paths = set.rows.map(display);
    const roots = new Set(paths.map((p) => p.split('/')[0]));
    const from = paths.length === 1 ? paths[0] : roots.size === 1 ? [...roots][0] : '';
    return (
      <Fragment key={set.key}>
        <button
          type="button"
          className="ss-gh w-full cursor-pointer text-left"
          aria-expanded={open}
          onClick={() => flip(set.key, index === 0)}
        >
          {chevron(open)}
          {shown[0] && rowIcon(shown[0][0], true)}
          <span className="flex min-w-0 flex-1 flex-col gap-0.5">
            <span className="truncate font-semibold">
              {shown
                .map(([icon, key]) => t(key, { count: counts[icon]!, noun: noun(counts[icon]!) }))
                .join(' · ')}
            </span>
            {from && <span className="truncate font-mono text-[12px] text-ink-3">{from}</span>}
          </span>
          {set.targets.some((g) => failedTargets.has(g.name)) && (
            <span className="ss-tag bad shrink-0">{t('sync.result.lastFailed')}</span>
          )}
          <AgentStack targets={set.targets.map((g) => g.name)} max={5} iconSize={15} />
          <span className="shrink-0 text-[12px] text-ink-2">
            {t(plural('sync.set.targets', set.targets.length), { count: set.targets.length })}
          </span>
          <span className="w-[84px] shrink-0 text-right text-[12px] text-ink-2">
            {n > 0 && t(plural('sync.changes', n), { count: n })}
          </span>
        </button>
        <Reveal open={open}>
          {open ? (
            <div className={GROUP_BODY}>
              <div className="flex flex-col gap-2">
                <span className="text-[12px] font-semibold text-ink-3">
                  {t('sync.set.targetList', { count: set.targets.length })}
                </span>
                <div className="flex flex-wrap gap-2">
                  {set.targets.map((g) => (
                    <TargetChip key={g.name} target={g.name} label={g.name} />
                  ))}
                </div>
              </div>
              {itemGrid(
                set.rows,
                set.targets.map((g) => g.name),
                shown.length > 1,
                paths.length > 1 ? from : '',
              )}
            </div>
          ) : null}
        </Reveal>
      </Fragment>
    );
  };

  return (
    <div className="animate-page-in">
      <div className="grid grid-cols-[minmax(0,1fr)_280px] items-start gap-8">
        <div className="flex min-w-0 flex-col gap-4">
          <PageHeader className="!mb-0" title={t('sync.title')} subtitle={t('sync.subtitle')} />
          {/* Roomy padding for when it sticks; the negative margin keeps the gaps tight before that. */}
          <div ref={sentinel} className="-mb-[17px] h-px" />
          <div className={`ss-stickbar !py-4 -my-[14px] ${stuck ? 'stuck' : ''}`}>
            <div className="flex flex-wrap items-center gap-[18px]">
              <span className="text-[13px] text-ink-3">{t('sync.include')}</span>
              {PARTS.map((p) => (
                <Checkbox
                  key={p}
                  size="sm"
                  label={PART_LABEL[p]}
                  checked={parts.has(p)}
                  disabled={running}
                  onChange={() => setOff((s) => toggle(s, p) as Set<Part>)}
                />
              ))}
              <span className="flex items-center gap-2" title={t('sync.forceHint')}>
                <Switch
                  checked={force}
                  aria-labelledby="sync-force"
                  aria-describedby="sync-force-hint"
                  disabled={running}
                  onChange={setForce}
                />
                <span id="sync-force" className="text-[13px] font-semibold">
                  Force
                </span>
                <span id="sync-force-hint" className="sr-only">
                  {t('sync.forceHint')}
                </span>
              </span>
            </div>
          </div>
          {edited > 0 && (
            <div className={`ss-note ${force ? 'warn' : 'inf'}`}>
              {force ? <TriangleAlert size={16} /> : <CircleMinus size={16} />}
              <span className="flex-1">
                {t(plural(`sync.edited.${force ? 'replace' : 'kept'}`, edited), { count: edited })}
              </span>
            </div>
          )}

          {runError && (
            <div className="ss-note bad">
              <AlertCircle size={16} />
              <SyncError key={runError} error={runError} />
            </div>
          )}
          {config.mcpBlocked && (
            <div className="ss-note warn !items-center">
              <TriangleAlert size={16} />
              <span className="flex-1">{t('sync.mcpBlocked')}</span>
              <Link to="/mcp" className="ss-btn sm">
                {t('sync.openMcp')}
              </Link>
            </div>
          )}
          {config.hooksBlocked && (
            <div className="ss-note warn !items-center">
              <TriangleAlert size={16} />
              <span className="flex-1">{t('sync.hooksBlocked')}</span>
              <Link to="/hooks" className="ss-btn sm">
                {t('sync.openHooks')}
              </Link>
            </div>
          )}
          {parts.has('mcp') && <MCPNotices notices={plan?.notices} />}
          {parts.has('hooks') && hooks.data?.previewError && (
            <div className="ss-note bad">
              <AlertCircle size={16} />
              <SyncError error={hooks.data.previewError} />
              {Boolean(hooks.data.source.problems?.length) && (
                <Link to="/hooks" className="ss-btn sm shrink-0">
                  {t('sync.openHooks')}
                </Link>
              )}
            </div>
          )}
          {parts.has('mcp') && mcp.data?.previewError && (
            <div className="ss-note bad">
              <AlertCircle size={16} />
              <SyncError error={mcp.data.previewError} />
            </div>
          )}
          <SyncResult
            failures={failures}
            warnings={otherWarnings(outcome)}
            synced={syncedTargets}
            force={force}
            onForce={() => setForce(true)}
          />
          <UnmatchedNotices items={outcome?.unmatched} />
          <SharedNameNotices items={outcome?.shared_names} />
          {!!outcome?.path_overlap && (
            <div className="ss-note warn !items-center">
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
          )}
          {unavailableLinks.map((name) => (
            <div key={name} className="ss-note warn">
              <TriangleAlert size={16} />
              <span>{t('sync.sourceLinkUnavailable', { name })}</span>
            </div>
          ))}
          {conflicts.map((c) => (
            <FolderConflictNotice
              key={c.path}
              conflict={c}
              targets={targetList}
              onStop={setStopping}
            />
          ))}

          {!loading && !diff.error && !previewEmpty && (
            <div className="flex items-center gap-3">
              <h2 className="ss-h2">{t(plural('sync.pending', count), { count })}</h2>
              <span className="flex-1 text-[12px] text-ink-2">
                {(['add', 'update', 'remove'] as const)
                  .filter((icon) => total[icon])
                  .map((icon, i) => (
                    <Fragment key={icon}>
                      {i > 0 && ' · '}
                      <span className={ROW_ICON[icon][1]}>
                        {t(`sync.sum.${icon}`, { count: total[icon]! })}
                      </span>
                    </Fragment>
                  ))}
              </span>
              <SegmentedControl
                value={view}
                onChange={setView}
                options={[
                  { value: 'change', label: t('sync.view.change') },
                  { value: 'target', label: t('sync.view.target') },
                ]}
              />
            </div>
          )}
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
            ) : diffs.length === 0 && previewEmpty ? (
              <div className="ss-r text-[13px] text-ink-2">
                <span className="flex-1">{t('sync.noTargets')}</span>
                <Link to="/targets" className="ss-btn sm">
                  {t('sync.addTarget')}
                </Link>
              </div>
            ) : (
              <>
                {config.migrationOnly && (
                  <div className="ss-r text-[13px]">{t('sync.migrateMcpSource')}</div>
                )}
                {previewEmpty && (
                  <div className="ss-r text-[13px]">
                    <CircleCheck size={16} className="text-ok" />
                    {t('sync.nothing')}
                  </div>
                )}
                {view === 'change' && changeSets(resources.groups).map((set, i) => setCard(set, i))}
                {(view === 'change' ? groups.filter((g) => g.part !== 'target') : groups).map(
                  (g) => {
                    if (g.part !== 'target')
                      return (
                        <Fragment key={g.key}>
                          <div className="ss-gh">{groupHead(g)}</div>
                          {changeRows(g)}
                        </Fragment>
                      );
                    const open = isOpen(g.key, g.rows.length <= OPEN_ROWS);
                    return (
                      <Fragment key={g.key}>
                        <button
                          type="button"
                          className="ss-gh w-full cursor-pointer text-left"
                          aria-expanded={open}
                          onClick={() => flip(g.key, g.rows.length <= OPEN_ROWS)}
                        >
                          {chevron(open)}
                          {groupHead(g)}
                        </button>
                        <Reveal open={open}>
                          {open ? (
                            <div className={GROUP_BODY}>{itemGrid(g.rows, [g.name])}</div>
                          ) : null}
                        </Reveal>
                      </Fragment>
                    );
                  },
                )}
                {resources.inSync.length > 0 && (
                  <button
                    type="button"
                    className="ss-gh w-full text-left"
                    aria-expanded={open.has('inSync')}
                    onClick={() => setOpen((s) => toggle(s, 'inSync'))}
                  >
                    {!open.has('inSync') && (
                      <AgentStack
                        targets={resources.inSync}
                        max={4}
                        iconSize={14}
                        className="ml-1.5"
                      />
                    )}
                    <span className="font-semibold">
                      {t(plural('sync.inSync', resources.inSync.length), {
                        count: resources.inSync.length,
                      })}
                    </span>
                    <span className="flex-1" />
                    {chevron(open.has('inSync'))}
                  </button>
                )}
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

          {outcome?.context_cost?.warnings?.map((w) => (
            <div key={`${w.type}/${w.target}`} className="ss-note warn !items-center">
              <Gauge size={16} />
              <span className="flex-1">
                <b>
                  {t(w.type === 'always_loaded' ? 'sync.budget.always' : 'sync.budget.onDemand')}
                </b>{' '}
                {t('sync.budget.detail', {
                  actual: formatTokenK(w.actual),
                  budget: formatTokenK(w.budget),
                  target: w.target,
                })}{' '}
                {w.top_offenders.length > 0 &&
                  t('sync.budget.biggest', {
                    names: w.top_offenders
                      .slice(0, 3)
                      .map((o) => `${o.name} ${formatTokenK(o.tokens)}`)
                      .join(', '),
                  })}
                {w.unused &&
                  ` ${t(plural('sync.budget.unused', w.unused.unused_skills), {
                    count: w.unused.unused_skills,
                    days: w.unused.days,
                    tokens: formatTokenK(w.unused.unused_tokens),
                  })}`}
              </span>
              <Link to="/context" className="ss-btn sm">
                {t('sync.budget.analyze')}
              </Link>
            </div>
          ))}

          {outcome && <MCPBudgetWarnings />}

          {!loading && (ignored.length > 0 || skipped.length > 0 || local.length > 0) && (
            <div className="ss-list">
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
                        </b>
                        {!open.has('ignored') && (
                          <>
                            {' '}
                            <span className="text-ink-2">{t('sync.ignored.by')}</span>
                          </>
                        )}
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
                                {groupByFolder(names).map(({ folder, items }) => (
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
                                      {items.map((name) => (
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
                        <span className="text-ink-2">{t('sync.local.hint')}</span>
                      </span>
                    </button>
                    <button
                      type="button"
                      className="shrink-0 font-semibold"
                      onClick={() => setCollecting(true)}
                    >
                      {t('sync.local.collect')}
                    </button>
                  </div>
                  <Reveal open={open.has('local')}>
                    {open.has('local') ? (
                      <div className="flex flex-col gap-3.5 px-[18px] pb-[18px] pt-3.5 [border-top:var(--sep)]">
                        {localByTarget.map(({ target, items }) => (
                          <div key={target} className="flex flex-col gap-2">
                            <div className="flex items-center gap-2">
                              <TargetChip target={target} label={target} />
                              <span className="text-[12px] text-ink-3">{items.length}</span>
                            </div>
                            <div className="grid grid-cols-2 gap-x-6 gap-y-1.5 pl-[5px] font-mono text-[12.5px]">
                              {items.map((i) => {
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
            </div>
          )}
        </div>

        {/* Sync sits on the card so it stays in reach while the changes scroll. */}
        {/* Stuck at -21px so the buttons (centered 47px down) line up with the stuck bar's row (26px). */}
        <aside className="sticky top-[-21px] flex flex-col gap-3">
          {/* Sized so the card's top lines up with the Include row's, with the buttons resting just above it. */}
          <div className="flex h-[64px] items-end justify-end gap-2" data-tour="sync-actions">
            {toDiscard.length > 0 && (
              <Button variant="secondary" disabled={running} onClick={() => setDiscarding(true)}>
                {t('sync.discard')}
              </Button>
            )}
            <Button
              variant="primary"
              onClick={sync}
              loading={running}
              disabled={loading || parts.size === 0}
            >
              {!running && <RefreshCw size={16} />}
              {count > 0 ? t(plural('sync.run', count), { count }) : t('sync.run.none')}
            </Button>
          </div>
          <div className="ss-box flex flex-col gap-3.5">
            <div className="flex items-center justify-between">
              <h3 className="text-[15px] font-semibold">{t('sync.last.title')}</h3>
              {last && (
                <span
                  className={`ss-st ${last.status === 'ok' ? 'ok' : last.status === 'partial' ? 'warn' : 'bad'}`}
                >
                  {last.status === 'ok' ? 'OK' : last.status}
                </span>
              )}
            </div>
            <p className="text-[12px] text-ink-3">{t('sync.last.scope')}</p>
            {last ? (
              <dl className="ss-kv !grid-cols-[80px_minmax(0,1fr)]">
                <dt>{t('sync.last.when')}</dt>
                <dd title={formatDateTime(last.ts, locale)}>
                  {formatRelativeTime(last.ts, locale)}
                </dd>
                {typeof last.args?.targets_total === 'number' && (
                  <>
                    <dt>{t('sync.last.targets')}</dt>
                    <dd>{last.args.targets_total}</dd>
                  </>
                )}
                {last.args?.targets_failed > 0 && (
                  <>
                    <dt>{t('sync.last.failed')}</dt>
                    {/* Entries written before failed_targets existed only have the count. */}
                    <dd className="break-words text-bad">
                      {Array.isArray(last.args?.failed_targets) &&
                      last.args.failed_targets.length > 0
                        ? joinList(last.args.failed_targets, locale)
                        : last.args?.targets_failed}
                    </dd>
                  </>
                )}
                {typeof last.ms === 'number' && (
                  <>
                    <dt>{t('sync.last.took')}</dt>
                    <dd className="font-mono">{(last.ms / 1000).toFixed(1)} s</dd>
                  </>
                )}
                {last.msg && (
                  <>
                    <dt>{t('sync.last.error')}</dt>
                    <dd className="min-w-0 text-bad">
                      <SyncError error={last.msg} />
                    </dd>
                  </>
                )}
              </dl>
            ) : (
              <p className="text-[13px] text-ink-2">{t('sync.last.never')}</p>
            )}
            <Link to="/log" className="ss-btn sm">
              {t('sync.last.openLog')}
            </Link>
          </div>
          <p className="mt-3.5 px-1 text-[13px] leading-relaxed text-ink-3">
            {t('sync.backupNote')}{' '}
            <Link to="/backup" className="font-semibold">
              {t('sync.backupLink')}
            </Link>
          </p>
        </aside>
      </div>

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
