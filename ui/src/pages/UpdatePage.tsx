import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { CSSProperties, ReactNode } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Bot,
  Check,
  CircleAlert,
  CircleArrowUp,
  CircleCheck,
  Download,
  Ellipsis,
  ExternalLink,
  Folders,
  GitBranch,
  Link,
  Loader2,
  Puzzle,
  RefreshCw,
  Search,
  SearchX,
  ShieldAlert,
  Trash2,
  X,
} from 'lucide-react';
import type { MouseEvent as ReactMouseEvent } from 'react';
import { formatVersion } from '../lib/format';
import { api } from '../api/client';
import type {
  CheckResult,
  CLISkill,
  LinkedRepo,
  NewUpstreamSkill,
  Skill,
  UpdateResultItem,
} from '../api/client';
import { queryKeys } from '../lib/queryKeys';
import { clearAuditCache } from '../lib/auditCache';
import { isAuditBlock, parseFindings, thresholdOf, type Finding } from '../lib/auditMessage';
import { stoppedItemMessage } from '../lib/batchStop';
import { itemsNamed } from '../lib/itemsNamed';
import { describeOffBranch, offBranch } from '../lib/offBranch';
import { keptFolderReason } from '../lib/keptFolder';
import { parseRemoteURL } from '../lib/parseRemoteURL';
import { folderOf, formatTrackedRepoName } from '../lib/resourceNames';
import { countLabel, foldersAsItems, repoOf, SOURCE_LABEL } from '../lib/resourceGrouping';
import {
  failedRowShows,
  foldsAway,
  hasUpstreamPreview,
  matchesFilters,
  NO_FILTERS,
  recordDefaultBranches,
  repeatedLabels,
  sourcePage,
  unitFolder,
  unitSource,
  statusGroup,
  UPDATE_SOURCES,
  UPDATE_STATUSES,
  type DefaultBranches,
  type UpdateFilters,
  type UpdateStatus,
} from '../lib/updateFilters';
import { formatNumber, formatRelativeTime, plural, useI18n, useT } from '../i18n';
import Button from '../components/Button';
import CLIIcon from '../components/CLIIcon';
import CLIUpdateDialog from '../components/CLIUpdateDialog';
import DrawnCheck from '../components/DrawnCheck';
import BusyStatus from '../components/BusyStatus';
import ProgressBar from '../components/ProgressBar';
import Reveal from '../components/Reveal';
import { Checkbox } from '../components/Checkbox';
import EmptyState from '../components/EmptyState';
import InstallAuditDialog from '../components/InstallAuditDialog';
import { useInstallAuditViews, type BlockedInstall } from '../components/useInstallAuditViews';
import { Select } from '../components/Select';
import SyncPreviewModal from '../components/SyncPreviewModal';
import { SkillContextMenu, type ContextMenuItem } from '../components/TargetMenu';
import UpdatePreviewDialog from '../components/UpdatePreviewDialog';
import { useToast } from '../components/Toast';
import { commandFailure, joinNames, sourceCommand, type CLIFailure } from '../lib/cliCommand';
import { useDiffQuery, useSkillsQuery } from '../hooks/useSharedQueries';
import { countChanges, resourceGroups } from '../components/sync/syncView';
import { invalidate } from '../lib/queryEvents';
import { updateCheckTitle } from '../lib/updateCheckSummary';
import { groupBySharedFetch, sharedFetchKey, sharesOneFetch } from '../lib/sharedFetch';
import { MissingEntries } from '../components/ConfigInstallPanel';
import { useInstallFromConfig } from '../hooks/useInstallFromConfig';
import { useStuck } from '../hooks/useStuck';

/* -- Types ---------------------------------------- */

type Kind = Skill['kind'];

type CheckStatus =
  | 'unchecked'
  | 'checking'
  | 'behind'
  | 'dirty'
  | 'up-to-date'
  | 'update-available'
  | 'stale'
  // A tracked repo checked out off its recorded branch: update skips it (#1172).
  | 'off-branch'
  | 'error';

interface CheckItemStatus {
  status: CheckStatus;
  message?: string;
  behind?: number;
  checkedAt?: string;
}

type CheckStatuses = Map<string, CheckItemStatus>;

const CHECK_STATUS_VALUES: CheckStatus[] = [
  'unchecked',
  'checking',
  'behind',
  'dirty',
  'up-to-date',
  'update-available',
  'stale',
  'off-branch',
  'error',
];
const UPDATE_CHECK_CACHE_KEY = 'skillshare.updateCheckCache.global';
// 2: statuses keyed by relative path; names collide across folders.
const UPDATE_CHECK_CACHE_VERSION = 2;

interface StoredCheckCache {
  version: number;
  items: Record<string, CheckItemStatus>;
}

/** One thing the update API can act on: a whole tracked repo, or a single installed item. */
export interface UpdateUnit {
  /** Name sent to the update API: the repo directory, or the item's relative path. */
  name: string;
  label: string;
  isRepo: boolean;
  items: Skill[];
  source?: string;
}

type RunStatus =
  | 'pending'
  | 'in-progress'
  | 'success'
  | 'up-to-date'
  | 'error'
  | 'blocked'
  | 'skipped';

interface RunState {
  status: RunStatus;
  message?: string;
  auditRiskLabel?: string;
  /** Set when the command of the CLI that provides the skill did not run or failed. */
  code?: string;
  /** What a CLI's command printed. */
  output?: string;
}

/** How a streamed result shows on its row. */
const runState = (item: UpdateResultItem, t: ReturnType<typeof useT>): RunState => ({
  status: actionToStatus(item.action),
  message: item.code ? item.message : stoppedItemMessage(item.message, t),
  output: item.output,
  auditRiskLabel: item.auditRiskLabel,
  code: item.code,
});

const commandFailed = (code?: string) =>
  !!code?.startsWith('command.') && code !== 'command.not_approved';

/** A skill its CLI's command updates; only an update runs the command, so a check cannot compare it. */
const fromCommand = (item?: Skill) => sourceCommand(item?.source) !== null;

/* -- Shared check state --------------------------- */

const NO_STATUSES: CheckStatuses = new Map();

/** Check results survive navigation (query cache) and reloads (localStorage). */
export function useCheckStatuses() {
  const queryClient = useQueryClient();
  const { data } = useQuery({
    queryKey: queryKeys.updateCheck,
    queryFn: readStoredCheckStatuses,
    initialData: readStoredCheckStatuses,
    staleTime: Infinity,
  });
  const setStatuses = useCallback(
    (fn: (prev: CheckStatuses) => CheckStatuses) => {
      const next = fn(queryClient.getQueryData<CheckStatuses>(queryKeys.updateCheck) ?? new Map());
      queryClient.setQueryData(queryKeys.updateCheck, next);
      if (![...next.values()].some((s) => s.status === 'checking')) writeStoredCheckStatuses(next);
    },
    [queryClient],
  );
  return [data ?? NO_STATUSES, setStatuses] as const;
}

const NO_NEW_SKILLS: NewUpstreamSkill[] = [];

/** Skills the last full check found added upstream; they survive navigation but not a reload. */
function useNewSkills() {
  const queryClient = useQueryClient();
  const { data } = useQuery({
    queryKey: queryKeys.updateNewSkills,
    queryFn: () => NO_NEW_SKILLS,
    initialData: NO_NEW_SKILLS,
    staleTime: Infinity,
  });
  const set = useCallback(
    (skills: NewUpstreamSkill[]) => queryClient.setQueryData(queryKeys.updateNewSkills, skills),
    [queryClient],
  );
  return [data ?? NO_NEW_SKILLS, set] as const;
}

/** One new skill's identity: its source, branch and folder. */
const newKey = (s: NewUpstreamSkill) => `${s.source}\0${s.branch ?? ''}\0${s.path}`;

type NewState = { status: 'installing' | 'installed' | 'blocked' | 'failed'; message?: string };

/** New skills of one source, branch and folder: one batch install. */
type NewGroup = Pick<NewUpstreamSkill, 'source' | 'branch' | 'into'> & {
  skills: NewUpstreamSkill[];
};

/** The audit step a New upstream install opened: what it blocked, and the warnings of what it installed. */
type NewAudit = { warnings: string[]; blocked?: BlockedInstall & { retry: NewGroup[] } };

const DEFAULT_BRANCHES_KEY = 'skillshare.defaultBranches';
const NO_BRANCHES: DefaultBranches = {};

/** The default branches checks found, kept like check results: query cache and localStorage. */
function useDefaultBranches() {
  const queryClient = useQueryClient();
  const { data } = useQuery({
    queryKey: queryKeys.defaultBranches,
    queryFn: readDefaultBranches,
    initialData: readDefaultBranches,
    staleTime: Infinity,
  });
  const record = useCallback(
    (reports: Parameters<typeof recordDefaultBranches>[1]) => {
      const prev = queryClient.getQueryData<DefaultBranches>(queryKeys.defaultBranches) ?? {};
      const next = recordDefaultBranches(prev, reports);
      queryClient.setQueryData(queryKeys.defaultBranches, next);
      try {
        window.localStorage.setItem(DEFAULT_BRANCHES_KEY, JSON.stringify(next));
      } catch {
        // Best-effort UI cache only.
      }
    },
    [queryClient],
  );
  return [data ?? NO_BRANCHES, record] as const;
}

function readDefaultBranches(): DefaultBranches {
  if (typeof window === 'undefined') return {};
  try {
    const parsed: unknown = JSON.parse(window.localStorage.getItem(DEFAULT_BRANCHES_KEY) ?? '{}');
    if (!parsed || typeof parsed !== 'object') return {};
    return Object.fromEntries(
      Object.entries(parsed).filter(([, branch]) => typeof branch === 'string'),
    );
  } catch {
    return {};
  }
}

export function updateUnits(
  resources: Skill[],
  kind: Kind,
  linkedRepos: LinkedRepo[] = [],
): UpdateUnit[] {
  const repos = new Map<string, UpdateUnit>();
  const units: UpdateUnit[] = [];
  for (const s of resources) {
    if (s.kind !== kind || !(s.isInRepo || s.source)) continue;
    if (
      kind === 'skill' &&
      linkedRepos.some((repo) => s.relPath === repo.name || s.relPath.startsWith(`${repo.name}/`))
    )
      continue;
    if (!s.isInRepo) {
      units.push({ name: s.relPath, label: s.name, isRepo: false, items: [s], source: s.source });
      continue;
    }
    const dir = folderOf(s);
    let unit = repos.get(dir);
    if (!unit) {
      unit = {
        name: dir,
        label: formatTrackedRepoName(dir),
        isRepo: true,
        items: [],
        source: s.repoUrl ?? s.source,
      };
      repos.set(dir, unit);
      units.push(unit);
    }
    unit.items.push(s);
  }
  return units.sort((a, b) => a.label.localeCompare(b.label));
}

/** A folder of skills installed as one. It has no Prune: uninstall knows its skills, not the folder. */
const isFolderUnit = (unit: UpdateUnit) => !!unit.items[0]?.folderInstall;

/** Repo status is copied to every item in the repo, so the first item speaks for the unit. */
/** A skill's key in the check statuses: its relative path, since names repeat across folders. */
export const checkKey = (item: Pick<Skill, 'relPath'>) => item.relPath;

function unitCheck(statuses: CheckStatuses, unit: UpdateUnit): CheckItemStatus {
  return statuses.get(checkKey(unit.items[0])) ?? { status: 'unchecked' };
}

export function hasUpdate(status: CheckItemStatus) {
  return status.status === 'behind' || status.status === 'update-available';
}

export function countUpdates(statuses: CheckStatuses, units: UpdateUnit[]) {
  return units.filter((u) => hasUpdate(unitCheck(statuses, u))).length;
}

/* -- Tab ------------------------------------------ */

export default function UpdatePage({ kind }: { kind: Kind }) {
  const t = useT();
  const { locale } = useI18n();
  const queryClient = useQueryClient();
  const { toast } = useToast();

  const { data: skillsData } = useSkillsQuery();
  // Entries recorded in config but missing on disk (issue #212)
  const missing = useInstallFromConfig(kind);
  const showMissing = missing.entries.length > 0;

  // A bundle's skills update with their bundle, from its own menu; skill check skips them.
  const resources = useMemo(
    () => foldersAsItems((skillsData?.resources ?? []).filter((s) => !s.bundle)),
    [skillsData],
  );
  // A full check covers both kinds, so results are applied to every updatable item.
  const updatable = useMemo(() => resources.filter((s) => s.isInRepo || s.source), [resources]);
  const linkedRepos = useMemo(
    () => (kind === 'skill' ? (skillsData?.linked_repos ?? []) : []),
    [skillsData, kind],
  );
  const { data: cliSkills } = useQuery({
    queryKey: queryKeys.cliSkills,
    queryFn: () => api.listCliSkills(),
    enabled: kind === 'skill',
  });
  // Skills their CLI could keep up to date, waiting for a source or for this computer's approval.
  const notSetUp = useMemo(
    () => [
      ...(cliSkills?.setup ?? []),
      ...(cliSkills?.recorded ?? []).filter((skill) => !skill.approved),
    ],
    [cliSkills],
  );
  const [cliDialog, setCliDialog] = useState<{ skill: CLISkill; failure?: CLIFailure } | null>(
    null,
  );
  const units = useMemo(() => {
    const waiting = new Set(notSetUp.map((skill) => skill.path));
    return updateUnits(resources, kind, linkedRepos).filter((u) => !waiting.has(u.name));
  }, [resources, kind, linkedRepos, notSetUp]);
  const fetchKeys = useMemo(() => new Map(units.map((u) => [u.name, sharedFetchKey(u)])), [units]);

  const [statuses, setStatuses] = useCheckStatuses();
  const [branches, recordBranches] = useDefaultBranches();
  const [newSkills, setNewSkills] = useNewSkills();
  const [newRun, setNewRun] = useState<Map<string, NewState>>(new Map());
  const [newAudit, setNewAudit] = useState<NewAudit | null>(null);
  const [forcingNew, setForcingNew] = useState(false);
  const auditViews = useInstallAuditViews();
  // Not installing, installed or blocked yet: what Install all would send.
  const pendingNew = newSkills.filter((s) => {
    const st = newRun.get(newKey(s))?.status;
    return !st || st === 'failed';
  });
  const [checking, setChecking] = useState(false);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [force, setForce] = useState(false);
  const [run, setRun] = useState<Map<string, RunState>>(new Map());
  const [running, setRunning] = useState(false);
  const [finished, setFinished] = useState(false);
  const [pruning, setPruning] = useState<Map<string, 'working' | 'out'>>(new Map());
  const [pruned, setPruned] = useState(0);
  const [syncOpen, setSyncOpen] = useState(false);
  const [retried, setRetried] = useState<Set<string>>(new Set());
  const [openDetails, setOpenDetails] = useState<Set<string>>(new Set());
  const [filters, setFilters] = useState<UpdateFilters>(NO_FILTERS);
  const [showCurrent, setShowCurrent] = useState(false);
  const [menu, setMenu] = useState<{ unit: UpdateUnit; point: { x: number; y: number } } | null>(
    null,
  );
  const [preview, setPreview] = useState<{
    unit: UpdateUnit;
    mode: 'upstream' | 'local';
  } | null>(null);
  const esRef = useRef<EventSource | null>(null);
  // The toolbar is marked stuck once it pins to the top. A callback ref, because the list (and the
  // sentinel above it) mounts only after the resources load.
  const [sentinel, stuck] = useStuck();

  useEffect(() => () => esRef.current?.close(), []);

  const lastChecked = useMemo(() => {
    const times = units
      .map((u) => unitCheck(statuses, u).checkedAt)
      .filter((v): v is string => !!v);
    return times.length ? times.reduce((a, b) => (a > b ? a : b)) : undefined;
  }, [units, statuses]);

  /* -- Check -- */

  const applyCheckResult = useCallback(
    (result: CheckResult, full: boolean) => {
      // A check of some units says nothing of the other sources.
      if (full) {
        setNewSkills(result.new_skills ?? []);
        setNewRun(new Map());
      }
      queryClient.setQueryData<Awaited<ReturnType<typeof api.listSkills>>>(
        queryKeys.skills.all,
        (prev) =>
          prev ? { ...prev, linked_repos: result.linked_repos ?? prev.linked_repos } : prev,
      );
      // Filled while matching results to items below; setStatuses runs its update right away.
      const reports: Parameters<typeof recordDefaultBranches>[1] = [];
      setStatuses((prev) => {
        const next = new Map(prev);
        const pending = new Set(updatable.map(checkKey));
        const checkedAt = new Date().toISOString();
        for (const item of updatable) {
          if (
            item.kind === 'skill' &&
            result.linked_repos?.some(
              (repo) => item.relPath === repo.name || item.relPath.startsWith(`${repo.name}/`),
            )
          ) {
            next.delete(checkKey(item));
            pending.delete(checkKey(item));
          }
        }

        // The backend returns one entry per skills repo directory (e.g. `_awesome-claude-agents`);
        // copy it to every skill in that repo. An agents repo of the same name is a separate
        // checkout, reported under `agents`.
        for (const repo of result.tracked_repos) {
          const repoStatus: CheckItemStatus =
            repo.status === 'behind'
              ? { status: 'behind', message: repo.message, behind: repo.behind, checkedAt }
              : repo.status === 'dirty'
                ? { status: 'dirty', message: repo.message, checkedAt }
                : repo.status === 'error'
                  ? {
                      status: offBranch(repo.message) ? 'off-branch' : 'error',
                      message: repo.message,
                      checkedAt,
                    }
                  : { status: 'up-to-date', message: repo.message, checkedAt };
          for (const item of updatable) {
            if (item.kind !== 'skill' || repoOf(item) !== repo.name) continue;
            next.set(checkKey(item), repoStatus);
            pending.delete(checkKey(item));
          }
        }

        const skills = updatable.filter((i) => i.kind === 'skill' && !i.isInRepo);
        for (const skill of result.skills) {
          const item = itemsNamed(skills, skill.name)[0];
          if (!item) continue;
          reports.push({ repoUrl: item.repoUrl, defaultBranch: skill.default_branch });
          next.set(checkKey(item), {
            status:
              skill.status === 'update_available'
                ? 'update-available'
                : skill.status === 'stale'
                  ? 'stale'
                  : skill.status === 'modified'
                    ? 'dirty'
                    : skill.status === 'error'
                      ? 'error'
                      : fromCommand(item)
                        ? 'unchecked'
                        : 'up-to-date',
            // The modified reason is English API copy; the translated label says it.
            message: skill.status === 'modified' ? undefined : skill.message,
            checkedAt,
          });
          pending.delete(checkKey(item));
        }

        for (const agent of result.agents ?? []) {
          const item = updatable.find((i) => agentKey(i) === agent.name);
          if (!item) continue;
          reports.push({ repoUrl: item.repoUrl, defaultBranch: agent.default_branch });
          const edited = agent.status === 'drifted' || agent.status === 'dirty';
          next.set(checkKey(item), {
            status:
              agent.status === 'update_available'
                ? 'update-available'
                : edited
                  ? 'dirty'
                  : agent.status === 'error'
                    ? offBranch(agent.message)
                      ? 'off-branch'
                      : 'error'
                    : agent.status === 'local' && agent.message
                      ? 'unchecked' // no recorded version to compare
                      : 'up-to-date',
            // As for a modified skill, the translated label says it.
            message: edited ? undefined : agent.message,
            checkedAt,
          });
          pending.delete(checkKey(item));
        }

        for (const name of pending) {
          if (next.get(name)?.status === 'checking') next.set(name, { status: 'error', checkedAt });
        }
        return next;
      });
      recordBranches(reports);
    },
    [updatable, setStatuses, recordBranches, queryClient, setNewSkills],
  );

  // Checks the given units, leaving every other result as it is; all of them when omitted.
  const runCheck = useCallback(
    (only?: UpdateUnit[]) => {
      const items = only ? only.flatMap((u) => u.items) : updatable;
      esRef.current?.close();
      setChecking(true);
      setPruned(0);
      setRun(new Map());
      setFinished(false);
      setStatuses((prev) => {
        const next = new Map(prev);
        for (const item of items) next.set(checkKey(item), { status: 'checking' });
        return next;
      });
      esRef.current = api.checkStream(
        () => {},
        () => {},
        () => {},
        (result) => {
          applyCheckResult(result, !only);
          setChecking(false);
        },
        (err) => {
          toast(err.message, 'error');
          setStatuses((prev) => {
            const next = new Map(prev);
            const checkedAt = new Date().toISOString();
            for (const item of items)
              next.set(checkKey(item), { status: 'error', message: err.message, checkedAt });
            return next;
          });
          setChecking(false);
        },
        only?.map((u) => u.name),
      );
    },
    [updatable, applyCheckResult, setStatuses, toast],
  );

  /* -- Update -- */

  const invalidateSkillData = useCallback(() => {
    clearAuditCache(queryClient);
    void invalidate(queryClient, 'skillsChanged');
  }, [queryClient]);

  const applyUpdateResults = useCallback(
    (results: UpdateResultItem[]) => {
      if (results.length === 0) return;
      setStatuses((prev) => {
        const next = new Map(prev);
        const status: CheckItemStatus = {
          status: 'up-to-date',
          checkedAt: new Date().toISOString(),
        };
        for (const result of results) {
          if (!isSuccessfulUpdateAction(result.action)) continue;
          const items = updatable.filter((i) => i.kind === (result.kind ?? 'skill'));
          const own = items.filter((i) => !i.isInRepo);
          const hits = result.isRepo
            ? items.filter((i) => repoOf(i) === result.name)
            : [...itemsNamed(own, result.name), ...own.filter((i) => agentKey(i) === result.name)];
          for (const item of hits) next.set(checkKey(item), { ...status, message: result.message });
        }
        return next;
      });
    },
    [updatable, setStatuses],
  );

  const patchRun = useCallback((name: string, patch: RunState) => {
    setRun((prev) => new Map(prev).set(name, patch));
  }, []);

  const openCliFailure = useCallback(
    ({
      name,
      code,
      output,
      message,
    }: Pick<UpdateResultItem, 'name' | 'code' | 'output' | 'message'>) => {
      const skill = cliSkills?.recorded.find((s) => s.path === name);
      const failure = skill && commandFailure({ code, output, message }, skill.label, t);
      if (failure) setCliDialog({ skill, failure });
    },
    [cliSkills, t],
  );
  const cliDone = (skill: CLISkill) => {
    setCliDialog(null);
    // The row says so, rather than folding away with what a check found current.
    setRun((prev) => new Map(prev).set(skill.path, { status: 'success' }));
    toast(t('cliSkills.done', { name: skill.path.split('/').pop()!, cli: skill.label }), 'success');
    invalidateSkillData();
  };

  const bulkRun = useRef(false); // whether the last run updated everything
  const startUpdate = useCallback(
    (
      requested: string[],
      forceUpdate: boolean,
      { merge = false, bulk = false }: { merge?: boolean; bulk?: boolean } = {},
    ) => {
      if (requested.length === 0) return;
      // Skills sharing a download finish together, so they are sent side by side and shown under way
      // together; results still arrive one per name, in the order sent.
      const runs = groupBySharedFetch(requested, (name) => fetchKeys.get(name));
      const names = runs.flat();
      const runFrom = new Map(runs.map((r) => [r[0], r]));
      // Only the first name of a run starts it; the others are already under way by then.
      const begin = (index: number) => {
        for (const name of runFrom.get(names[index]) ?? [])
          patchRun(name, { status: 'in-progress' });
      };
      esRef.current?.close();
      bulkRun.current = bulk;
      setRun(new Map(names.map((n) => [n, { status: 'pending' }])));
      setRetried(new Set());
      setOpenDetails(new Set());
      setRunning(true);
      setFinished(false);

      let index = 0;
      esRef.current = api.updateAllStream(
        () => begin(0),
        (item) => {
          const name = names[index++];
          if (name) patchRun(name, runState(item, t));
          if (names[index]) begin(index);
        },
        (data) => {
          // A merged item still differs from its install, so its check result stands.
          if (!merge) applyUpdateResults(data.results);
          invalidateSkillData();
          setSelected(new Set());
          setRunning(false);
          setFinished(true);
          if (data.results.length === 1) openCliFailure(data.results[0]);
        },
        (err) => {
          toast(err.message, 'error');
          setRun(
            (prev) =>
              new Map(
                [...prev].map(([n, s]) => [
                  n,
                  s.status === 'pending' || s.status === 'in-progress'
                    ? { status: 'error', message: err.message }
                    : s,
                ]),
              ),
          );
          setRunning(false);
          setFinished(true);
        },
        {
          names,
          kind,
          ...(merge ? { merge } : { force: forceUpdate }),
          ...(bulk && { all: true }),
        },
      );
    },
    [kind, fetchKeys, patchRun, applyUpdateResults, invalidateSkillData, toast, openCliFailure],
  );

  // Force overwrites local edits; merge keeps them and applies the upstream changes.
  const retryUpdate = useCallback(
    (name: string, mode: 'force' | 'merge') => {
      setRetried((prev) => new Set(prev).add(name));
      patchRun(name, { status: 'in-progress' });
      esRef.current = api.updateAllStream(
        () => {},
        (item) => patchRun(name, runState(item, t)),
        (data) => {
          // A merged item still differs from its install, so its check result stands.
          if (mode === 'force') applyUpdateResults(data.results);
          invalidateSkillData();
        },
        (err) => patchRun(name, { status: 'error', message: err.message }),
        // After an update of everything, a folder that would lose a skill still says so first.
        { names: [name], kind, [mode]: true, ...(bulkRun.current && { all: true }) },
      );
    },
    [kind, patchRun, applyUpdateResults, invalidateSkillData],
  );

  const purge = useCallback(
    async (name: string) => {
      setRetried((prev) => new Set(prev).add(name));
      patchRun(name, { status: 'in-progress', message: t('update.updating.purging') });
      try {
        await api.batchUninstall({ names: [name], kind, force: true });
        patchRun(name, { status: 'skipped', message: t('update.updating.purged') });
        invalidateSkillData();
      } catch (err) {
        patchRun(name, { status: 'error', message: (err as Error).message });
      }
    },
    [kind, patchRun, invalidateSkillData, t],
  );

  // A finished install-missing banner collapses on its own unless something failed.
  useEffect(() => {
    if (missing.phase !== 'done' || missing.failed.size) return;
    const id = setTimeout(missing.dismiss, 3000);
    return () => clearTimeout(id);
  }, [missing.phase, missing.failed.size, missing.dismiss]);

  /* -- Install (added upstream) -- */

  // Like `update --discover`: each source's new skills install in one request, through the same audit as install.
  // What the audit blocked or let through opens the install dialog's own steps.
  const installNewGroups = useCallback(
    async (groups: NewGroup[], force: boolean, carried: string[]) => {
      const patch = (skills: NewUpstreamSkill[], state: NewState) =>
        setNewRun((prev) => {
          const next = new Map(prev);
          for (const s of skills) next.set(newKey(s), state);
          return next;
        });
      for (const g of groups) patch(g.skills, { status: 'installing' });
      const held: NewGroup[] = [];
      const findings: Finding[] = [];
      const warnings = [...carried];
      let threshold = '';
      for (const g of groups) {
        try {
          const res = await api.installBatch({
            source: g.source,
            branch: g.branch,
            into: g.into,
            skills: g.skills.map((s) => ({ name: s.name, path: s.path })),
            ...(force && { force: true }),
          });
          const blocked: NewUpstreamSkill[] = [];
          for (const note of res.notes ?? []) toast(note, 'warning');
          // The batch install answers in request order; names can repeat across folders.
          for (const [i, s] of g.skills.entries()) {
            const item = res.results[i];
            if (item?.error && isAuditBlock(item.error)) {
              blocked.push(s);
              threshold = threshold || thresholdOf(item.error);
              findings.push(
                ...parseFindings(item.error.split('\n'), false).map((f) => ({
                  ...f,
                  name: s.name,
                })),
              );
              patch([s], { status: 'blocked', message: item.error });
            } else if (!item || item.error) {
              patch([s], {
                status: 'failed',
                message: stoppedItemMessage(item?.error, t),
              });
            } else {
              patch([s], { status: 'installed' });
            }
            for (const w of item?.warnings ?? []) warnings.push(`${s.name}: ${w}`);
          }
          if (blocked.length > 0) held.push({ ...g, skills: blocked });
        } catch (err) {
          patch(g.skills, { status: 'failed', message: (err as Error).message });
        }
      }
      invalidateSkillData();
      if (held.length > 0) {
        const blocked: BlockedInstall = {
          source: [...new Set(held.map((g) => sourceLabel(g.source)))].join(', '),
          names: held.flatMap((g) => g.skills.map((s) => s.name)),
          threshold,
          findings,
        };
        setNewAudit({ blocked: { ...blocked, retry: held }, warnings });
      } else if (warnings.length > 0) {
        setNewAudit({ warnings });
      } else {
        setNewAudit(null);
      }
    },
    [invalidateSkillData, toast],
  );

  const installNew = (list: NewUpstreamSkill[]) => {
    const bySource = new Map<string, NewGroup>();
    for (const s of list) {
      const key = `${s.source}\0${s.branch ?? ''}\0${s.into ?? ''}`;
      const g = bySource.get(key);
      if (g) g.skills.push(s);
      else bySource.set(key, { source: s.source, branch: s.branch, into: s.into, skills: [s] });
    }
    return installNewGroups([...bySource.values()], false, []);
  };

  const forceNew = async (audit: NewAudit) => {
    if (!audit.blocked) return;
    setForcingNew(true);
    try {
      await installNewGroups(audit.blocked.retry, true, audit.warnings);
    } finally {
      setForcingNew(false);
    }
  };

  // Cancelling a block still shows what the audit let through.
  const cancelNew = (audit: NewAudit) =>
    setNewAudit(audit.blocked && audit.warnings.length > 0 ? { warnings: audit.warnings } : null);

  /* -- Prune (deleted upstream) -- */

  const setPrune = useCallback(
    (name: string, state?: 'working' | 'out') =>
      setPruning((prev) => {
        const next = new Map(prev);
        if (state) next.set(name, state);
        else next.delete(name);
        return next;
      }),
    [],
  );

  // Like `update --prune`: the skills go to trash in one request. Rows slide out, then their gap closes.
  const prune = useCallback(
    async (list: UpdateUnit[]) => {
      for (const u of list) setPrune(u.name, 'working');
      let gone = list;
      try {
        const { results } = await api.batchUninstall({
          names: list.map((u) => u.name),
          force: true,
        });
        const failed = results.filter((r) => !r.success);
        if (failed.length) toast(failed[0].error ?? failed[0].name, 'error');
        gone = list.filter((u) => !failed.some((r) => r.name === u.name));
        for (const u of list) if (!gone.includes(u)) setPrune(u.name);
      } catch (err) {
        for (const u of list) setPrune(u.name);
        toast((err as Error).message, 'error');
        return;
      }
      for (const u of gone) setPrune(u.name, 'out');
      // ponytail: matches the .ss-collapse.out transition in styles/progress.css (each row 60ms after the
      // last, gap closing from 180ms over 300ms); change both together.
      setTimeout(
        () => {
          setStatuses((prev) => {
            const next = new Map(prev);
            for (const item of gone.flatMap((u) => u.items)) next.delete(checkKey(item));
            return next;
          });
          for (const u of gone) setPrune(u.name);
          setPruned((n) => n + gone.length);
          void invalidate(queryClient, 'skillsUninstalled');
        },
        180 + 60 * (gone.length - 1) + 300,
      );
    },
    [setPrune, setStatuses, toast, queryClient],
  );

  /* -- Render -- */

  const busy = running || checking;
  const toggle = (name: string) =>
    setSelected((prev) => {
      const next = new Set(prev);
      if (!next.delete(name)) next.add(name);
      return next;
    });

  const tally = { success: 0, 'up-to-date': 0, skipped: 0, blocked: 0, error: 0 } as Record<
    RunStatus,
    number
  >;
  for (const s of run.values()) tally[s.status] = (tally[s.status] ?? 0) + 1;
  const tallyText = [
    tally.success && t('update.summary.updated', { count: tally.success }),
    tally['up-to-date'] && t('update.summary.upToDate', { count: tally['up-to-date'] }),
    tally.skipped && t('update.summary.skipped', { count: tally.skipped }),
    tally.blocked && t('update.summary.blocked', { count: tally.blocked }),
    tally.error && t('update.summary.failed', { count: tally.error }),
  ]
    .filter(Boolean)
    .join(' · ');

  // Once a run ends, failures leave the list for their own section so their messages have room;
  // one retried from there stays put to show how the retry went.
  const showDone = finished && !running && run.size > 0;
  const checkSync = showDone && tally.success > 0;
  // Always recheck after an update; the cached preview may describe the previous source.
  const diff = useDiffQuery({ enabled: checkSync, staleTime: 0 });
  const syncChecking = checkSync && (diff.isPending || diff.isFetching);
  const syncFirst =
    checkSync &&
    diff.isSuccess &&
    !diff.isFetching &&
    countChanges(resourceGroups(diff.data.diffs, [], new Set([kind]), false).groups) > 0;
  // Why the last update left a folder of skills as it is. Local changes have their own buttons.
  const keptReason = (unit: UpdateUnit) => {
    const r = run.get(unit.name);
    if (r?.status !== 'skipped' || !r.message || !unit.items[0].folderInstall) return undefined;
    return isForceRetryable(r.message) ? undefined : keptFolderReason(r.message, t);
  };

  // A folder kept by a retry goes back to the list, where its reason and its menu are.
  const isTrouble = (u: UpdateUnit) => {
    const s = run.get(u.name)?.status;
    return s === 'blocked' || s === 'error' || (retried.has(u.name) && !keptReason(u));
  };
  const failedUnits = showDone ? units.filter(isTrouble) : [];
  const staleUnits = units.filter(
    (u) =>
      unitCheck(statuses, u).status === 'stale' && !isFolderUnit(u) && !failedUnits.includes(u),
  );
  const listUnits = units.filter((u) => !failedUnits.includes(u) && !staleUnits.includes(u));

  // Search and filters narrow the failed rows and the main list; the stale section reports every
  // unit, since Prune all acts on all of them.
  const statusOf = (u: UpdateUnit) => unitCheck(statuses, u).status;
  // Update all skips what the last check found current or deleted upstream (Prune handles those);
  // unchecked, failed and locally edited units still go.
  const needsUpdate = units.filter((u) => statusOf(u) !== 'up-to-date' && statusOf(u) !== 'stale');
  const query = filters.query.trim();
  const filtering =
    query !== '' || filters.source !== 'all' || filters.status !== 'all' || filters.folder !== null;
  const matched = listUnits.filter((u) => matchesFilters(u, filters, statusOf(u)));
  const failedShown = failedUnits.filter((u) =>
    failedRowShows(u, filters, statusOf(u), retried.has(u.name)),
  );
  const filterable = [...failedUnits, ...listUnits];
  const shownCount = matched.length + failedShown.length;
  const foldable = matched
    .filter((u) => foldsAway(filters, statusOf(u), run.has(u.name)))
    .map((u) => u.name);
  const folded = new Set(showCurrent ? [] : foldable);
  const visible = matched.filter((u) => !folded.has(u.name));
  const repeated = repeatedLabels(units);
  // Selection acts on rows in view: a selected row hidden by a filter is left out.
  const shown = visible.filter((u) => selected.has(u.name));
  const allSelected = visible.length > 0 && shown.length === visible.length;
  const setFilter = (patch: Partial<UpdateFilters>) =>
    setFilters((prev) => ({ ...prev, ...patch }));

  const chipCounts = (skip: 'source' | 'status' | 'folder') =>
    filterable.filter((u) => matchesFilters(u, filters, statusOf(u), skip));
  const chipOf = (key: string) => ({
    clearValue: 'all',
    clearLabel: t('resources.toolbar.clearFilter', { name: t(key) }),
  });
  const countOption = (value: string, label: string, count: number, current: string) => ({
    value,
    label,
    trailing: String(count),
    disabled: count === 0 && value !== current && value !== 'all',
  });
  const folders = new Map<string, number>();
  for (const u of filterable) folders.set(unitFolder(u), (folders.get(unitFolder(u)) ?? 0) + 1);
  const repoFolders = new Set(filterable.filter((u) => u.isRepo).map((u) => u.name));
  const folderSpelling = (key: string) => (repoFolders.has(key) ? formatTrackedRepoName(key) : key);
  const statusLabel: Record<UpdateStatus, string> = {
    updates: t('update.check.updateAvailable'),
    modified: t('update.check.dirty'),
    failed: t('update.check.error'),
    current: t('update.check.upToDate'),
  };

  const runDone = [...run.values()].filter(
    (s) => s.status !== 'pending' && s.status !== 'in-progress',
  ).length;
  // The rows under way: one, or every skill of a download they share.
  const underWay = running ? units.filter((u) => run.get(u.name)?.status === 'in-progress') : [];
  const current = underWay[0];
  const shared = sharesOneFetch(underWay.map((u) => fetchKeys.get(u.name)));
  const available = countUpdates(statuses, units);

  // A tracked repo off its recorded branch is skipped, not failed: say so, with both branches on hover.
  const offBranchStatus = (message?: string) => {
    const reason = offBranchReason(message, t);
    return reason ? (
      <span className="ss-st warn" title={reason}>
        {t('update.check.offBranch')}
      </span>
    ) : undefined;
  };

  const checkCell = (unit: UpdateUnit) => {
    const c = unitCheck(statuses, unit);
    switch (c.status) {
      case 'checking':
        return (
          <span className="inline-flex items-center gap-1.5 text-[13px] font-medium text-ink-3">
            <Loader2 size={13} className="animate-spin" />
            {t('update.check.checking')}
          </span>
        );
      case 'behind':
        return (
          <span className="ss-st warn">
            {c.behind
              ? t(plural('update.check.behind', c.behind), {
                  count: formatNumber(c.behind, locale),
                })
              : t('update.check.behindFallback')}
          </span>
        );
      case 'update-available':
        return <span className="ss-st warn">{t('update.check.updateAvailable')}</span>;
      case 'stale':
        return <span className="ss-st warn">{t('update.check.stale')}</span>;
      case 'dirty':
        return (
          <span className="ss-st warn" title={c.message}>
            {t('update.check.dirty')}
          </span>
        );
      case 'up-to-date':
        return <span className="ss-st ok">{t('update.check.upToDate')}</span>;
      case 'off-branch':
        return offBranchStatus(c.message);
      case 'error':
        return (
          <span className="ss-st bad" title={c.message}>
            {t('update.check.error')}
          </span>
        );
      default:
        return (
          <span className="ss-st off" title={fromCommand(unit.items[0]) ? undefined : c.message}>
            {t(fromCommand(unit.items[0]) ? 'cliSkills.checkedOnUpdate' : 'update.check.unchecked')}
          </span>
        );
    }
  };

  // A row shows one status: how its update went once it has been run, otherwise what the check found.
  const statusCell = (unit: UpdateUnit) => {
    const r = run.get(unit.name);
    if (!r) return checkCell(unit);
    switch (r.status) {
      case 'pending':
        return <span className="ss-st wait">{t('update.status.pending')}</span>;
      case 'in-progress':
        return <BusyStatus>{r.message ?? t('update.status.updating')}</BusyStatus>;
      case 'success':
        return (
          <span className="inline-flex items-center gap-1.5 text-[13px] font-semibold text-ok">
            <Check size={15} strokeWidth={2.6} className="ss-pop" />
            {t('update.status.updated')}
          </span>
        );
      case 'up-to-date':
        return <span className="ss-st ok">{t('update.check.upToDate')}</span>;
      case 'skipped':
        // A skill skipped for its local changes can be overwritten from its row.
        if (isForceRetryable(r.message)) {
          return (
            <span className="inline-flex flex-wrap justify-end gap-2">
              {isMergeable(r.message) && (
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => retryUpdate(unit.name, 'merge')}
                >
                  {t('update.updating.merge')}
                </Button>
              )}
              <Button variant="secondary" size="sm" onClick={() => retryUpdate(unit.name, 'force')}>
                {t('update.updating.forceRetry')}
              </Button>
            </span>
          );
        }
        return (
          offBranchStatus(r.message) ?? (
            <span className="ss-st off">{t('update.status.skipped')}</span>
          )
        );
      case 'blocked':
        return (
          <span className="inline-flex items-center gap-1.5 text-[13px] font-semibold text-bad">
            <X size={15} strokeWidth={2.6} className="ss-pop" />
            {t('update.status.blocked')}
          </span>
        );
      case 'error':
        return (
          <span className="inline-flex items-center gap-1.5 text-[13px] font-semibold text-bad">
            <X size={15} strokeWidth={2.6} className="ss-pop" />
            {t('update.status.failed')}
          </span>
        );
    }
  };

  const riskTag = (unit: UpdateUnit) => {
    const label = run.get(unit.name)?.auditRiskLabel;
    if (!label || label === 'clean') return null;
    return (
      <span className={`ss-tag ${label === 'critical' || label === 'high' ? 'bad' : ''}`}>
        {label}
      </span>
    );
  };

  const unitIcon = (unit: UpdateUnit) =>
    unit.isRepo ? (
      <span className="w-[26px] grid place-items-center text-ink-2">
        <GitBranch size={15} />
      </span>
    ) : unit.items[0]?.cli ? (
      <span className="w-[26px] grid place-items-center">
        <CLIIcon id={unit.items[0].cli.id} />
      </span>
    ) : (
      <span className={`ss-cat sm ${kind}`}>
        {kind === 'agent' ? (
          <Bot size={14} />
        ) : isFolderUnit(unit) ? (
          <Folders size={14} />
        ) : (
          <Puzzle size={14} />
        )}
      </span>
    );

  const unitName = (unit: UpdateUnit) => (
    <span className="flex flex-wrap md:flex-nowrap items-baseline gap-x-3 gap-y-1 min-w-0 flex-1">
      <span
        className="nm m truncate max-w-full md:shrink-0 md:max-w-[60%]"
        title={unit.isRepo ? unit.label : unit.name}
      >
        {/* Names repeated across folders read the same, so those rows lead with their folder. */}
        {!unit.isRepo && repeated.has(unit.label) && unitFolder(unit) !== '' && (
          <span className="font-normal text-ink-3">{unitFolder(unit)}/</span>
        )}
        {unit.label}
      </span>
      {unit.isRepo && <span className="ss-tag self-center">tracked</span>}
      {!unit.isRepo && unit.items[0]?.metadataVersion && (
        <span
          className="ss-tag self-center max-w-[30%] font-mono"
          title={unit.items[0].metadataVersion}
        >
          <span className="truncate">{formatVersion(unit.items[0].metadataVersion)}</span>
        </span>
      )}
      {unit.items[0]?.branch && (
        <span className="ss-tag self-center max-w-[40%]" title={unit.items[0].branch}>
          <GitBranch size={11} className="shrink-0" />
          <span className="truncate">{unit.items[0].branch}</span>
        </span>
      )}
      {unit.items[0]?.cli ? (
        <span
          className="basis-full md:basis-auto text-[13px] text-ink-3 truncate"
          title={sourceCommand(unit.source) ?? unit.source}
        >
          {t('cliSkills.from', { cli: unit.items[0].cli.label })}
        </span>
      ) : (
        <span
          dir="ltr"
          className="basis-full md:basis-auto font-mono text-xs text-ink-3 truncate rtl:text-right"
        >
          {sourceLabel(unit.source)}
        </span>
      )}
    </span>
  );

  // A failed check says why under the name, where it can be read without hovering.
  const listName = (unit: UpdateUnit) => {
    const c = unitCheck(statuses, unit);
    const kept = keptReason(unit);
    if (kept) {
      return (
        <span className="flex flex-col min-w-0 flex-1 gap-0.5">
          {unitName(unit)}
          <span className="text-[12.5px] text-warn">{kept}</span>
        </span>
      );
    }
    const offReason = c.status === 'off-branch' ? offBranchReason(c.message, t) : undefined;
    if (offReason && !run.has(unit.name)) {
      return (
        <span className="flex flex-col min-w-0 flex-1 gap-0.5">
          {unitName(unit)}
          <span className="text-[12.5px] text-warn truncate" title={offReason}>
            {offReason}
          </span>
        </span>
      );
    }
    if (c.status !== 'error' || !c.message || run.has(unit.name)) return unitName(unit);
    return (
      <span className="flex flex-col min-w-0 flex-1 gap-0.5">
        {unitName(unit)}
        <span className="text-[12.5px] text-bad truncate" title={c.message}>
          {failureSummary(c.message)}
        </span>
      </span>
    );
  };

  const openMenu = (e: ReactMouseEvent, unit: UpdateUnit) => {
    const r = e.currentTarget.getBoundingClientRect();
    setMenu({ unit, point: { x: r.right, y: r.bottom + 4 } });
  };
  // Which row actions apply. A check limited by names leaves agents out, so only skills can be
  // checked one by one.
  const rowActions = (unit: UpdateUnit) => {
    const c = unitCheck(statuses, unit).status;
    return {
      check: kind === 'skill' && !busy,
      update:
        !busy &&
        c !== 'checking' &&
        (!!keptReason(unit) || (!run.has(unit.name) && c !== 'up-to-date')),
      page: sourcePage(unit, 'tree', branches),
    };
  };
  const menuItems = (unit: UpdateUnit): ContextMenuItem[] => {
    const { check, update, page } = rowActions(unit);
    return [
      ...(check
        ? [
            {
              key: 'check',
              label: t('update.tab.checkNow'),
              icon: <RefreshCw size={14} />,
              onSelect: () => runCheck([unit]),
            },
          ]
        : []),
      ...(update
        ? [
            {
              key: 'update',
              label: t('update.row.update'),
              icon: <CircleArrowUp size={14} />,
              onSelect: () => startUpdate([unit.name], force),
            },
          ]
        : []),
      ...(page
        ? [
            {
              key: 'source',
              label: t('update.row.openOn', { host: page.host }),
              icon: <ExternalLink size={14} />,
              onSelect: () => window.open(page.url, '_blank', 'noopener,noreferrer'),
            },
          ]
        : []),
    ];
  };

  const canForceRetry = (unit: UpdateUnit) => {
    const r = run.get(unit.name);
    return r?.status === 'blocked' || (r?.status === 'error' && isForceRetryable(r.message));
  };
  const canPurge = (unit: UpdateUnit) => {
    const r = run.get(unit.name);
    return !isFolderUnit(unit) && r?.status === 'error' && isStaleError(r.message);
  };

  // The failed section explains only the buttons its rows show.
  const failedNotes = [
    failedShown.some(canForceRetry) && t('update.failed.forceRetryNote'),
    failedShown.some(canPurge) && t('update.failed.pruneNote'),
  ].filter(Boolean);

  const failureActions = (unit: UpdateUnit) => {
    const r = run.get(unit.name);
    if (commandFailed(r?.code)) {
      return (
        <Button
          variant="secondary"
          size="sm"
          onClick={() => openCliFailure({ ...r!, name: unit.name })}
        >
          {t('update.failed.showDetails')}
        </Button>
      );
    }
    if (canForceRetry(unit)) {
      return (
        <Button variant="secondary" size="sm" onClick={() => retryUpdate(unit.name, 'force')}>
          {t('update.updating.forceRetry')}
        </Button>
      );
    }
    if (canPurge(unit)) {
      return (
        <Button variant="secondary" size="sm" onClick={() => purge(unit.name)}>
          <Trash2 size={14} />
          {t('update.updating.purge')}
        </Button>
      );
    }
    return statusCell(unit);
  };

  let hero: { icon: ReactNode; tone: string; title: ReactNode; sub: ReactNode };
  if (checking) {
    hero = {
      icon: <CircleArrowUp size={20} />,
      tone: '',
      title: t('update.tab.checking'),
      sub: t('update.tab.audited'),
    };
  } else if (running) {
    const note = [
      shared &&
        t(plural('update.hero.sharedFetch', underWay.length), {
          count: formatNumber(underWay.length, locale),
        }),
      !tallyText && t('update.tab.audited'),
    ]
      .filter(Boolean)
      .join(' ');
    const sub = [
      t('update.hero.done', {
        done: formatNumber(runDone, locale),
        total: formatNumber(run.size, locale),
      }),
      tallyText,
      note,
    ]
      .filter(Boolean)
      .join(' · ');
    hero = {
      icon: <CircleArrowUp size={20} />,
      tone: '',
      title: (
        <>
          {t('update.hero.updating')}
          {current && (
            <span className="ml-3 font-mono text-[14px] font-medium text-ink-2">
              {shared ? sourceLabel(current.items[0]?.repoUrl) : current.label}
            </span>
          )}
        </>
      ),
      sub,
    };
  } else if (showDone) {
    const troubled = tally.blocked + tally.error > 0;
    hero = {
      icon: troubled ? <CircleAlert size={20} /> : <DrawnCheck />,
      tone: troubled ? 'warn' : 'ok',
      title: (
        <>
          {t('update.done.subtitle')} {tallyText}
        </>
      ),
      sub:
        !checkSync || diff.isError
          ? t('update.tab.audited')
          : syncChecking
            ? t('sync.checking')
            : syncFirst
              ? t('update.done.syncHint')
              : troubled
                ? t('update.done.failedHint')
                : t('syncPreview.allUpToDate'),
    };
  } else {
    const summary = lastChecked
      ? t('update.check.checkedAt', { time: formatRelativeTime(lastChecked, locale) })
      : '';
    // An off-branch repo counts as failed, as in the CLI, so the hero never says all is current.
    const failedChecks = units.filter((u) =>
      ['error', 'off-branch'].includes(unitCheck(statuses, u).status),
    ).length;
    // Failures headline only when nothing can be updated; otherwise the updates lead.
    const failedLead = failedChecks > 0 && available === 0;
    const title = updateCheckTitle(failedChecks > 0, !!lastChecked, available);
    const uncovered = notSetUp.length > 0 || units.some((u) => statusOf(u) === 'unchecked');
    hero = {
      icon: failedLead ? <CircleAlert size={20} /> : <CircleArrowUp size={20} />,
      tone: failedLead ? 'warn' : '',
      // Skills the last check did not cover must not count as current.
      title:
        title === 'update.hero.allCurrent' && uncovered
          ? t('cliSkills.noNew')
          : t(title, { count: available }),
      sub: (
        <>
          {failedChecks > 0 && !failedLead && (
            <>
              <button
                type="button"
                className="inline-flex min-h-6 items-center font-medium text-bad hover:underline"
                onClick={() => setFilters({ ...NO_FILTERS, status: 'failed' })}
              >
                {t(plural('update.hero.failedChecks', failedChecks), {
                  count: formatNumber(failedChecks, locale),
                })}
              </button>
              {' · '}
            </>
          )}
          {kind === 'skill' && newSkills.length > 0 && (
            <>
              {t(plural('update.hero.newUpstream', newSkills.length), {
                count: formatNumber(newSkills.length, locale),
              })}
              {' · '}
            </>
          )}
          {`${summary} ${t('update.tab.audited')}`.trim()}
        </>
      ),
    };
  }

  return (
    <>
      {units.length > 0 && (
        <section className="ss-box flex flex-col gap-4 -mt-2" aria-live="polite">
          <div className="flex flex-wrap items-center gap-4">
            <span className={`ss-update-icon ${hero.tone}`}>{hero.icon}</span>
            <div className="flex flex-col gap-0.5 min-w-0 sm:min-w-[240px] flex-1 break-words">
              <div
                key={String(running) + String(checking) + String(showDone)}
                className="text-[16px] font-semibold animate-fade-in"
              >
                {hero.title}
              </div>
              <div className="text-[13px] text-ink-2">{hero.sub}</div>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <Checkbox
                size="sm"
                className="mr-2 text-[13px]"
                label={t('update.tab.force')}
                checked={force}
                onChange={setForce}
                disabled={busy}
              />
              <Button
                variant="secondary"
                loading={checking}
                disabled={running}
                onClick={() => runCheck()}
              >
                <RefreshCw size={15} />
                {t(lastChecked ? 'update.tab.checkAgain' : 'update.tab.checkNow')}
              </Button>
              {/* A check limited by names leaves agents out, so only skills can be checked by selection. */}
              {kind === 'skill' && shown.length > 0 && (
                <Button variant="secondary" disabled={busy} onClick={() => runCheck(shown)}>
                  {t('update.header.checkSelected', { count: shown.length })}
                </Button>
              )}
              {shown.length > 0 && (
                <Button
                  variant="secondary"
                  disabled={busy}
                  onClick={() =>
                    startUpdate(
                      shown.map((u) => u.name),
                      force,
                      { bulk: true },
                    )
                  }
                >
                  {t('update.header.updateSelected', { count: shown.length })}
                </Button>
              )}
              {syncFirst ? (
                <Button variant="primary" onClick={() => setSyncOpen(true)}>
                  <RefreshCw size={15} />
                  {t('syncPreview.syncNowButton')}
                </Button>
              ) : (
                <Button
                  variant="primary"
                  disabled={busy || syncChecking || needsUpdate.length === 0}
                  onClick={() =>
                    startUpdate(
                      needsUpdate.map((u) => u.name),
                      force,
                      { bulk: true },
                    )
                  }
                >
                  <CircleArrowUp size={15} />
                  {t('update.tab.updateAll')}
                </Button>
              )}
            </div>
          </div>
          {checkSync && diff.isError && (
            <div className="ss-note bad">
              <CircleAlert size={16} />
              <span className="flex-1">{diff.error.message}</span>
              <Button variant="secondary" size="sm" onClick={() => void diff.refetch()}>
                {t('syncPreview.retryButton')}
              </Button>
            </div>
          )}
          <ProgressBar
            active={busy}
            value={checking ? undefined : runDone}
            max={run.size}
            working={Math.max(underWay.length, 1)}
            label={checking ? t('update.tab.checking') : t('update.status.updating')}
            className="[--bar-gap:16px]"
          />
        </section>
      )}

      <MissingEntries kind={kind} state={missing} />

      {notSetUp.length > 0 && (
        <section className="flex flex-col gap-2" aria-labelledby="update-cli-title">
          <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <h2 id="update-cli-title" className="m-0 text-[14px] font-semibold">
              {t('cliSkills.section.title', { count: notSetUp.length })}
            </h2>
            <span className="text-[13px] text-ink-2">
              {t('cliSkills.section.note', {
                names: joinNames(
                  notSetUp.map((s) => s.label),
                  locale,
                ),
              })}
            </span>
          </div>
          <div className="ss-list">
            {notSetUp.map((skill) => (
              <div key={skill.path} className="ss-r flex-wrap md:flex-nowrap">
                <span className="w-[26px] grid place-items-center">
                  <CLIIcon id={skill.provider} />
                </span>
                <span className="flex min-w-0 flex-1 items-baseline gap-3">
                  <span className="nm m truncate" title={skill.path}>
                    {skill.path.split('/').pop()}
                  </span>
                  <span className="shrink-0 text-[13px] text-ink-3">
                    {t('cliSkills.comesWith', { cli: skill.label })}
                  </span>
                </span>
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={busy}
                  onClick={() => setCliDialog({ skill })}
                >
                  {t('cliSkills.setUp')}
                </Button>
              </div>
            ))}
          </div>
        </section>
      )}

      {(staleUnits.length > 0 || pruned > 0) && (
        <div className={`ss-collapse ${staleUnits.length === 0 ? 'shut' : ''}`}>
          <section className="flex flex-col gap-2" aria-labelledby="update-stale-title">
            <div className="flex items-center gap-3">
              <h2
                id="update-stale-title"
                className="m-0 flex-1 text-[13px] font-semibold text-warn"
              >
                {t('update.stale.title', {
                  count: staleUnits.filter((u) => pruning.get(u.name) !== 'out').length,
                })}
              </h2>
              <Button
                variant="secondary"
                size="sm"
                disabled={busy || pruning.size > 0}
                onClick={() => void prune(staleUnits)}
              >
                <Trash2 size={14} />
                {t('update.stale.pruneAll')}
              </Button>
            </div>
            <div className="ss-list">
              {staleUnits.map((unit) => {
                const p = pruning.get(unit.name);
                const order = staleUnits.filter((u) => pruning.get(u.name) === 'out').indexOf(unit);
                return (
                  // Rows of one Prune all leave one after another.
                  <div
                    key={unit.name}
                    className={`ss-collapse ${p === 'out' ? 'out' : ''}`}
                    style={
                      p === 'out' ? ({ '--d': `${order * 60}ms` } as CSSProperties) : undefined
                    }
                  >
                    <div className={`ss-r flex-wrap md:flex-nowrap ${p ? 'updating' : ''}`}>
                      {unitIcon(unit)}
                      {unitName(unit)}
                      <div className="w-full flex flex-wrap items-center gap-2 pl-[38px] md:contents">
                        {p ? (
                          <BusyStatus>{t('update.updating.purging')}</BusyStatus>
                        ) : (
                          <>
                            <span className="ss-st warn">{t('update.check.stale')}</span>
                            <Button
                              variant="secondary"
                              size="sm"
                              disabled={busy}
                              onClick={() => void prune([unit])}
                            >
                              {t('update.updating.purge')}
                            </Button>
                          </>
                        )}
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
            <p className="m-0 text-[13px] text-ink-3">{t('update.stale.note')}</p>
          </section>
        </div>
      )}
      {kind === 'skill' && newSkills.length > 0 && (
        <section className="flex flex-col gap-2" aria-labelledby="update-new-title">
          <div className="flex items-center gap-3">
            <h2 id="update-new-title" className="m-0 flex-1 text-[13px] font-semibold text-link">
              {t('update.newUpstream.title', { count: newSkills.length })}
            </h2>
            <Button
              variant="secondary"
              size="sm"
              disabled={busy || pendingNew.length === 0}
              onClick={() => void installNew(pendingNew)}
            >
              <Download size={14} />
              {t('update.newUpstream.installAll')}
            </Button>
          </div>
          <div className="ss-list">
            {newSkills.map((skill) => {
              const state = newRun.get(newKey(skill));
              const message = state?.message
                ? failureSummary(stripCliHint(state.message) ?? '')
                : '';
              return (
                <div key={newKey(skill)} className="ss-r flex-wrap md:flex-nowrap">
                  <span className="ss-cat sm skill">
                    <Puzzle size={14} />
                  </span>
                  <span className="flex flex-col min-w-0 flex-1 gap-0.5">
                    <span className="flex flex-wrap md:flex-nowrap items-baseline gap-x-3 gap-y-1 min-w-0">
                      <span
                        className="nm m truncate max-w-full md:shrink-0 md:max-w-[60%]"
                        title={skill.path}
                      >
                        {skill.name}
                      </span>
                      <span
                        dir="ltr"
                        className="basis-full md:basis-auto font-mono text-xs text-ink-3 truncate rtl:text-right"
                      >
                        {sourceLabel(skill.source)} · {skill.path}
                      </span>
                    </span>
                    {(state?.status === 'blocked' || state?.status === 'failed') && message && (
                      <span className="text-[13px] text-bad truncate" title={state.message}>
                        {message}
                      </span>
                    )}
                  </span>
                  <div className="w-full flex flex-wrap items-center gap-2 pl-[38px] md:contents">
                    <span className="flex flex-wrap items-center justify-end gap-2 md:min-w-[96px]">
                      {state?.status === 'installing' ? (
                        <BusyStatus>{t('update.newUpstream.installing')}</BusyStatus>
                      ) : state?.status === 'installed' ? (
                        <span className="inline-flex items-center gap-1.5 text-[13px] font-semibold text-ok">
                          <Check size={15} strokeWidth={2.6} className="ss-pop" />
                          {t('update.newUpstream.installed')}
                        </span>
                      ) : (
                        <Button
                          variant="secondary"
                          size="sm"
                          disabled={busy}
                          onClick={() => void installNew([skill])}
                        >
                          {t(
                            // A blocked skill asks again, with Force install.
                            state?.status === 'failed' || state?.status === 'blocked'
                              ? 'install.preview.retry'
                              : 'update.newUpstream.install',
                          )}
                        </Button>
                      )}
                    </span>
                  </div>
                </div>
              );
            })}
          </div>
          <p className="m-0 text-[13px] text-ink-3">{t('update.newUpstream.note')}</p>
        </section>
      )}
      {newAudit && (
        <InstallAuditDialog
          locked={forcingNew}
          onClose={() => cancelNew(newAudit)}
          view={
            newAudit.blocked
              ? auditViews.blocked(newAudit.blocked, {
                  forcing: forcingNew,
                  locked: forcingNew,
                  onForce: () => void forceNew(newAudit),
                  onCancel: () => cancelNew(newAudit),
                })
              : auditViews.warnings(
                  parseFindings(
                    newAudit.warnings.flatMap((w) => w.split('\n')),
                    true,
                  ),
                  () => setNewAudit(null),
                )
          }
        />
      )}
      {pruned > 0 && staleUnits.length === 0 && (
        <p className="m-0 -mt-3 flex items-center gap-2 text-[13px] text-ink-2 animate-fade-in">
          <Check size={15} strokeWidth={2.6} className="ss-pop text-ok" />
          {t(plural('update.stale.pruned', pruned), { count: pruned })}
        </p>
      )}

      {linkedRepos.length > 0 && (
        <div className="ss-list">
          {linkedRepos.map((repo) => (
            <div key={repo.name} className="ss-r text-ink-3">
              <span className="w-[26px] grid place-items-center">
                <Link size={15} />
              </span>
              <div className="flex flex-col min-w-0 gap-1">
                <span className="nm m">{repo.name}</span>
                <span dir="ltr" className="font-mono text-xs break-all rtl:text-right">
                  {repo.target}
                </span>
                <span className="text-[13px]">{t('update.linkedRepos.note')}</span>
              </div>
            </div>
          ))}
        </div>
      )}

      {units.length === 0
        ? !showMissing &&
          linkedRepos.length === 0 &&
          notSetUp.length === 0 && (
            <EmptyState
              icon={CircleCheck}
              title={t(kind === 'agent' ? 'update.empty.agentsTitle' : 'update.empty.title')}
              description={t(
                kind === 'agent' ? 'update.empty.agentsDescription' : 'update.empty.description',
              )}
            />
          )
        : filterable.length > 0 && (
            <div className="flex flex-col gap-3">
              <div ref={sentinel} className="-mb-[13px] h-px" />
              <div
                className={`ss-stickbar flex flex-wrap items-center gap-2 ${stuck ? 'stuck' : ''}`}
              >
                <label className="ss-inp w-[200px] shrink-0">
                  <Search size={15} className="shrink-0 text-ink-3" />
                  <input
                    type="text"
                    value={filters.query}
                    onChange={(e) => setFilter({ query: e.target.value })}
                    placeholder={t(
                      kind === 'agent' ? 'resources.search.agents' : 'resources.search.skills',
                    )}
                    aria-label={t(
                      kind === 'agent' ? 'resources.search.agents' : 'resources.search.skills',
                    )}
                  />
                  {filters.query ? (
                    <button
                      type="button"
                      className="ss-ib !w-6 !h-6 -mr-1.5 shrink-0"
                      aria-label={t('resources.search.clear')}
                      onClick={(e) => {
                        setFilter({ query: '' });
                        e.currentTarget.closest('label')?.querySelector('input')?.focus();
                      }}
                    >
                      <X size={14} />
                    </button>
                  ) : (
                    <span className="k">/</span>
                  )}
                </label>
                {filtering && (
                  <span className="shrink-0 text-[13px] text-ink-3">
                    {shownCount} / {countLabel(t, kind, filterable.length)}
                  </span>
                )}
                <Select
                  className="shrink-0 ml-2"
                  prefix={t('resources.toolbar.source')}
                  chip={chipOf('resources.toolbar.source')}
                  value={filters.source}
                  onChange={(v) => setFilter({ source: v as UpdateFilters['source'] })}
                  options={(() => {
                    const base = chipCounts('source');
                    return (['all', ...UPDATE_SOURCES] as const).map((v) =>
                      countOption(
                        v,
                        SOURCE_LABEL[v],
                        v === 'all' ? base.length : base.filter((u) => unitSource(u) === v).length,
                        filters.source,
                      ),
                    );
                  })()}
                />
                <Select
                  className="shrink-0"
                  prefix={t('resources.toolbar.status')}
                  chip={chipOf('resources.toolbar.status')}
                  value={filters.status}
                  onChange={(v) => setFilter({ status: v as UpdateFilters['status'] })}
                  options={(() => {
                    const base = chipCounts('status');
                    return [
                      countOption('all', t('resources.status.all'), base.length, filters.status),
                      ...UPDATE_STATUSES.map((v) =>
                        countOption(
                          v,
                          statusLabel[v],
                          base.filter((u) => statusGroup(statusOf(u)) === v).length,
                          filters.status,
                        ),
                      ),
                    ];
                  })()}
                />
                {folders.size > 1 && (
                  <Select
                    className="shrink-0"
                    prefix={t('resources.toolbar.folder')}
                    chip={chipOf('resources.toolbar.folder')}
                    // Folder values carry a '/' prefix: '' (the root) and a folder named "all" stay distinct from All.
                    value={filters.folder === null ? 'all' : `/${filters.folder}`}
                    onChange={(v) => setFilter({ folder: v === 'all' ? null : v.slice(1) })}
                    options={(() => {
                      const base = chipCounts('folder');
                      const current = filters.folder === null ? 'all' : `/${filters.folder}`;
                      return [
                        countOption('all', t('resources.status.all'), base.length, current),
                        ...[...folders.keys()]
                          .sort((a, b) => folderSpelling(a).localeCompare(folderSpelling(b)))
                          .map((key) =>
                            countOption(
                              `/${key}`,
                              key === '' ? t('resources.folder.root') : folderSpelling(key),
                              base.filter((u) => unitFolder(u) === key).length,
                              current,
                            ),
                          ),
                      ];
                    })()}
                  />
                )}
              </div>
              {failedShown.length > 0 && (
                <section
                  className="flex flex-col gap-2 mb-3 animate-fade-in"
                  aria-labelledby="update-failed-title"
                >
                  <h2 id="update-failed-title" className="m-0 text-[13px] font-semibold text-bad">
                    {t('update.failed.title', { count: failedShown.length })}
                  </h2>
                  <div className="ss-list">
                    {failedShown.map((unit) => {
                      const r = run.get(unit.name);
                      const message = stripCliHint(r?.message);
                      const open = openDetails.has(unit.name);
                      const trouble = r?.status === 'blocked' || r?.status === 'error';
                      return (
                        <div key={unit.name} className="ss-r flex-col !items-stretch gap-2 py-3">
                          <div className="flex flex-wrap md:flex-nowrap items-center gap-3">
                            {r?.status === 'blocked' ? (
                              <span className="w-[26px] grid place-items-center text-bad">
                                <ShieldAlert size={16} />
                              </span>
                            ) : (
                              unitIcon(unit)
                            )}
                            <span className="flex flex-col min-w-0 flex-1 gap-0.5">
                              {unitName(unit)}
                              {trouble && message && (
                                <span className="text-[13px] text-bad truncate">
                                  {failureSummary(message)}
                                </span>
                              )}
                            </span>
                            <div className="w-full flex flex-wrap items-center gap-2 pl-[38px] md:contents">
                              {riskTag(unit)}
                              {trouble && message && !commandFailed(r?.code) && (
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  aria-expanded={open}
                                  onClick={() =>
                                    setOpenDetails((prev) => {
                                      const next = new Set(prev);
                                      if (!next.delete(unit.name)) next.add(unit.name);
                                      return next;
                                    })
                                  }
                                >
                                  {t(
                                    open
                                      ? 'update.failed.hideDetails'
                                      : 'update.failed.showDetails',
                                  )}
                                </Button>
                              )}
                              <span className="flex flex-wrap items-center justify-end gap-2 md:min-w-[96px]">
                                {trouble ? failureActions(unit) : statusCell(unit)}
                              </span>
                            </div>
                          </div>
                          <Reveal open={Boolean(trouble && open && message)} className="-mt-2">
                            <pre className="m-0 ml-[38px] mt-2 p-3 rounded-lg bg-sunken font-mono text-xs leading-relaxed text-ink-2 whitespace-pre-wrap break-words">
                              {message}
                            </pre>
                          </Reveal>
                        </div>
                      );
                    })}
                  </div>
                  {failedNotes.length > 0 && (
                    <div className="flex flex-col gap-0.5 text-[13px] text-ink-3">
                      {failedNotes.map((note) => (
                        <p key={String(note)} className="m-0">
                          {note}
                        </p>
                      ))}
                    </div>
                  )}
                </section>
              )}
              {failedShown.length < failedUnits.length && (
                <p className="m-0 flex flex-wrap items-center gap-2 text-[13px] text-bad">
                  {t(plural('update.failed.hidden', failedUnits.length - failedShown.length), {
                    count: failedUnits.length - failedShown.length,
                  })}
                  <Button variant="ghost" size="sm" onClick={() => setFilters(NO_FILTERS)}>
                    {t('resources.clearFilters')}
                  </Button>
                </p>
              )}
              {shownCount === 0 && (
                <EmptyState
                  icon={SearchX}
                  title={t('resources.noMatches.title')}
                  description={t('resources.noMatches.description')}
                  action={
                    <Button variant="secondary" size="sm" onClick={() => setFilters(NO_FILTERS)}>
                      {t('resources.clearFilters')}
                    </Button>
                  }
                />
              )}
              {matched.length > 0 && (
                <div className="ss-list">
                  {visible.length > 0 && (
                    <div className="ss-lh">
                      <Checkbox
                        hideLabel
                        label={t('resources.select.selectAll')}
                        checked={allSelected}
                        indeterminate={shown.length > 0 && !allSelected}
                        disabled={busy}
                        onChange={() =>
                          setSelected((prev) => {
                            const next = new Set(prev);
                            for (const u of visible) {
                              if (allSelected) next.delete(u.name);
                              else next.add(u.name);
                            }
                            return next;
                          })
                        }
                      />
                      <span className="w-[26px]" />
                      <span className="flex-1">{t('resources.col.name')}</span>
                    </div>
                  )}
                  {visible.map((unit) => {
                    const r = run.get(unit.name);
                    const c = unitCheck(statuses, unit).status;
                    const hasPreview =
                      !r &&
                      kind === 'skill' &&
                      hasUpstreamPreview(unit) &&
                      hasUpdate(unitCheck(statuses, unit));
                    const hasChanges = !r && kind === 'skill' && !unit.isRepo && c === 'dirty';
                    const rowState =
                      r?.status === 'in-progress'
                        ? 'updating'
                        : r?.status === 'pending' || (running && !r)
                          ? 'dim'
                          : r?.status === 'success'
                            ? 'flash'
                            : '';
                    return (
                      <div
                        key={unit.name}
                        className={`ss-r flex-wrap md:flex-nowrap ${selected.has(unit.name) ? 'sel' : ''} ${rowState}`}
                      >
                        <span className="ss-first">
                          <span className="ss-lead">
                            <Checkbox
                              hideLabel
                              label={unit.label}
                              checked={selected.has(unit.name)}
                              disabled={busy}
                              onChange={() => toggle(unit.name)}
                            />
                            {unitIcon(unit)}
                          </span>
                          {listName(unit)}
                        </span>
                        <div className="w-full flex flex-wrap items-center gap-2 pl-[66px] md:contents">
                          {riskTag(unit)}
                          {hasPreview && (
                            <Button
                              variant="secondary"
                              size="sm"
                              disabled={busy}
                              onClick={() => setPreview({ unit, mode: 'upstream' })}
                            >
                              {t('update.row.preview')}
                            </Button>
                          )}
                          {hasChanges && (
                            <Button
                              variant="secondary"
                              size="sm"
                              disabled={busy}
                              onClick={() => setPreview({ unit, mode: 'local' })}
                            >
                              {t('update.check.viewChanges')}
                            </Button>
                          )}
                          {/* With nothing to offer (an agent mid-run, say) the button would open nothing. */}
                          {Object.values(rowActions(unit)).some(Boolean) ? (
                            <button
                              type="button"
                              className="ss-ib shrink-0"
                              aria-label={t('update.row.more', { name: unit.label })}
                              aria-haspopup="menu"
                              onClick={(e) => openMenu(e, unit)}
                            >
                              <Ellipsis size={16} />
                            </button>
                          ) : (
                            <span className="ss-ib invisible shrink-0" aria-hidden="true" />
                          )}
                          {/* Keyed by status, so a result that arrives fades in instead of swapping in place. */}
                          <span
                            key={`${run.get(unit.name)?.status ?? ''}:${statusOf(unit)}`}
                            className="animate-fade-in max-w-full md:max-w-none md:min-w-[140px] md:shrink-0 flex justify-end ml-auto md:ml-0"
                          >
                            {statusCell(unit)}
                          </span>
                        </div>
                      </div>
                    );
                  })}
                  {foldable.length > 0 ? (
                    <button
                      type="button"
                      className="ss-r w-full !min-h-[44px] justify-center text-[13px] font-medium text-ink-2 hover:text-ink"
                      aria-expanded={showCurrent}
                      onClick={() => setShowCurrent((v) => !v)}
                    >
                      {showCurrent
                        ? t('update.list.hideCurrent')
                        : t(plural('update.list.showCurrent', foldable.length), {
                            count: formatNumber(foldable.length, locale),
                          })}
                    </button>
                  ) : null}
                </div>
              )}
            </div>
          )}
      <SkillContextMenu
        open={!!menu}
        anchorPoint={menu?.point}
        align="end"
        items={menu ? menuItems(menu.unit) : []}
        onClose={() => setMenu(null)}
      />
      <UpdatePreviewDialog
        unit={preview?.unit ?? null}
        branches={branches}
        mode={preview?.mode ?? 'upstream'}
        onClose={() => setPreview(null)}
        onUpdate={({ force: forced, merge }) => {
          const unit = preview!.unit;
          setPreview(null);
          startUpdate([unit.name], forced ?? force, { merge });
        }}
      />
      {cliDialog && (
        <CLIUpdateDialog
          skill={cliDialog.skill}
          failure={cliDialog.failure}
          canEnterCommand={cliSkills?.canEnterCommand ?? false}
          onClose={() => setCliDialog(null)}
          onDone={() => cliDone(cliDialog.skill)}
        />
      )}
      <SyncPreviewModal open={syncOpen} onClose={() => setSyncOpen(false)} kind={kind} />
    </>
  );
}

/* -- Helpers -------------------------------------- */

function sourceLabel(source?: string): string {
  if (!source) return '';
  return parseRemoteURL(source)?.ownerRepo ?? source;
}

function readStoredCheckStatuses(): CheckStatuses {
  if (typeof window === 'undefined') return new Map();
  try {
    const raw = window.localStorage.getItem(UPDATE_CHECK_CACHE_KEY);
    if (!raw) return new Map();
    const parsed = JSON.parse(raw) as Partial<StoredCheckCache>;
    if (parsed.version !== UPDATE_CHECK_CACHE_VERSION || !parsed.items) return new Map();
    return new Map(
      Object.entries(parsed.items).filter(([, status]) => isStoredCheckStatus(status)),
    );
  } catch {
    return new Map();
  }
}

function writeStoredCheckStatuses(statuses: CheckStatuses) {
  if (typeof window === 'undefined') return;
  const items: Record<string, CheckItemStatus> = {};
  for (const [name, status] of statuses) {
    if (status.status === 'checking' || status.status === 'unchecked') continue;
    items[name] = status;
  }
  try {
    if (Object.keys(items).length === 0) {
      window.localStorage.removeItem(UPDATE_CHECK_CACHE_KEY);
      return;
    }
    window.localStorage.setItem(
      UPDATE_CHECK_CACHE_KEY,
      JSON.stringify({ version: UPDATE_CHECK_CACHE_VERSION, items }),
    );
  } catch {
    // Best-effort UI cache only.
  }
}

function isStoredCheckStatus(value: unknown): value is CheckItemStatus {
  if (!value || typeof value !== 'object') return false;
  const status = (value as Partial<CheckItemStatus>).status;
  return (
    typeof status === 'string' &&
    CHECK_STATUS_VALUES.includes(status as CheckStatus) &&
    status !== 'checking' &&
    status !== 'unchecked' &&
    // Prune acts on stale, so it must come from a check this session, not an older or other project's cache.
    status !== 'stale'
  );
}

function isStaleError(message?: string): boolean {
  if (!message) return false;
  return (
    message.includes('does not exist in repository') || message.includes('not found in repository')
  );
}

// Why update and check skip a tracked repo off its recorded branch, in the dashboard's language.
export function offBranchReason(message: string | undefined, t: ReturnType<typeof useT>) {
  const off = offBranch(message);
  return off && describeOffBranch(off, t);
}

// Force Retry only helps for failures force actually changes: an audit block,
// a pull the backend rejected but would retry with --force, or a skill skipped
// for its local changes. Everything else
// (permission denied, missing metadata, scan failures that stay fail-closed)
// would just fail identically, so no button is offered.
export function isForceRetryable(message?: string): boolean {
  if (!message) return false;
  if (message.includes('post-update audit failed')) return false;
  return message.includes('blocked by security audit') || message.includes('(try force update)');
}

// Merge is offered only for the local-changes skip. A merge that conflicted or an
// audit block ends in a different message, where merging again would not help.
export function isMergeable(message?: string): boolean {
  return !!message?.includes('has local changes since install');
}

// Backend errors carry CLI-only hints that are meaningless in the web UI, where
// the Force Retry button plays that role.
export function stripCliHint(message?: string): string | undefined {
  return message
    ?.replace(/\n*Use --force to override or --skip-audit to bypass scanning: /, '\n\n')
    .replace(/\n*Use --skip-audit to bypass: /, '\n\n')
    .replace(/ \(use --skip-audit to bypass\)/, '')
    .replace(/ \(try force update\)/, '');
}

// The first finding (or first line) stands in for the whole message; the rest opens on demand.
function failureSummary(message: string): string {
  const lines = message
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean);
  return lines.find((l) => /^(CRITICAL|HIGH|MEDIUM|LOW|INFO):/.test(l)) ?? lines[0] ?? '';
}

/** An agent's update result names it by its path without `.md`. */
function agentKey(item: Skill): string | undefined {
  return item.kind === 'agent' ? item.relPath.replace(/\.md$/, '') : undefined;
}

function isSuccessfulUpdateAction(action: string): boolean {
  return action === 'updated' || action === 'up-to-date';
}

function actionToStatus(action: string): RunStatus {
  switch (action) {
    case 'updated':
      return 'success';
    case 'error':
      return 'error';
    case 'blocked':
      return 'blocked';
    case 'up-to-date':
      return 'up-to-date';
    case 'skipped':
      return 'skipped';
    default:
      return 'success';
  }
}
