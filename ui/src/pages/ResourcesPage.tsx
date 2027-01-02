import { targetDisplay } from '../lib/targetDisplay';
import { useResourceToggle } from '../hooks/useResourceToggle';
import {
  useEffect,
  useMemo,
  useState,
  type MouseEvent as ReactMouseEvent,
  type ReactNode,
} from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  ChevronDown,
  ChevronRight,
  ChevronsDownUp,
  ChevronsUpDown,
  CircleCheck,
  Download,
  Ellipsis,
  ExternalLink,
  Folder,
  FolderTree,
  GitBranch,
  Github,
  Globe,
  Info,
  FolderInput,
  LayoutGrid,
  List,
  Link2,
  Loader2,
  Package,
  Plus,
  Power,
  RefreshCw,
  Search,
  Target,
  Trash2,
  TriangleAlert,
  Unlink2,
  X,
} from 'lucide-react';
import { api } from '../api/client';
import type { Skill, SourceLink } from '../api/client';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { globToRegex } from '../lib/glob';
import { formatVersion } from '../lib/format';
import { parseRemoteURL } from '../lib/parseRemoteURL';
import { folderOf, formatTrackedRepoName, resourceHref, resourceId } from '../lib/resourceNames';
import {
  byTargetOrProject,
  countLabel,
  foldersAsItems,
  groupByFolder,
  groupBySource,
  descendantCount,
  limitGroups,
  nestSkills,
  parentPath,
  projectOf,
  repoOf,
  sortSkills,
  sourceLinkOf,
  sourceName,
  splitTargets,
  syncedByTarget,
  targetReach,
  withAncestors,
  SOURCE_LABEL,
  SOURCE_ORDER,
  canUninstall,
  type FolderGroup,
  type Group,
  type Nest,
  type SortType,
  type SourceFilter,
} from '../lib/resourceGrouping';
import { useSyncMatrix } from '../hooks/useSyncMatrix';
import { useRepoUpdate } from '../hooks/useRepoUpdate';
import { useT, plural } from '../i18n';
import Reveal from '../components/Reveal';
import AgentStack from '../components/AgentStack';
import GroupTargets, { TargetPanel, type PanelAnchor } from '../components/resources/GroupTargets';
import Button from '../components/Button';
import { Checkbox } from '../components/Checkbox';
import ConfirmDialog from '../components/ConfirmDialog';
import EmptyState from '../components/EmptyState';
import InstallDialog from '../components/InstallDialog';
import CLIIcon from '../components/CLIIcon';
import InstallPicture from '../components/InstallPicture';
import SyncPreviewModal from '../components/SyncPreviewModal';
import { countChanges, resourceGroups } from '../components/sync/syncView';
import PageHeader from '../components/PageHeader';
import { resolveSource } from '../components/SourceBadge';
import SegmentedControl from '../components/SegmentedControl';
import { Select } from '../components/Select';
import { PageSkeleton } from '../components/Skeleton';
import { SkillContextMenu } from '../components/TargetMenu';
import Tooltip from '../components/Tooltip';
import SkillTree from '../components/resources/SkillTree';
import type { SelectMode } from '../components/resources/SkillTree';
import TreeDetailPane from '../components/resources/TreeDetailPane';
import type { PaneSubject } from '../components/resources/TreeDetailPane';
import { UninstallDialog } from '../components/resources/UninstallDialog';
import { MoveDialog } from '../components/resources/MoveDialog';
import DuplicatesDialog from '../components/resources/DuplicatesDialog';
import { duplicateNames, repoLabel } from '../lib/duplicates';
import { canMove, canMoveFolder } from '../lib/moveFolders';
import LinkFolderDialog from '../components/resources/LinkFolderDialog';
import UnlinkFolderDialog from '../components/resources/UnlinkFolderDialog';
import TreeSplit from '../components/resources/TreeSplit';
import ArrangeMenu from '../components/resources/ArrangeMenu';
import {
  buildTree,
  findFolder,
  flattenTree,
  folderPaths,
  isRepoRoot,
  rangeIds,
  selectedSkills,
} from '../components/resources/tree';
import type { TreeRow } from '../components/resources/tree';
import { useToast } from '../components/Toast';
import { editedSkills } from '../components/bundles/bundleView';
import { useBundles } from '../components/bundles/useBundles';
import TrashPage from './TrashPage';
import UpdatePage, { countUpdates, updateUnits, useCheckStatuses } from './UpdatePage';
import { useDiffQuery, useSkillsQuery, useSyncedTargetsQuery } from '../hooks/useSharedQueries';
import { bulkGhost } from '../lib/exitGhost';
import { useHeldWhileClosing } from '../hooks/usePresence';
import { useStuck } from '../hooks/useStuck';
import { splitStack } from '../lib/splitStack';
import { useMeasure } from '../hooks/useMeasure';
import { listColumns } from '../lib/listColumns';
import Tabs, { TabLink } from '../components/Tabs';

type Kind = Skill['kind'];
type StatusFilter = 'all' | 'enabled' | 'disabled';
type ViewType = 'list' | 'cards' | 'tree';
type GroupBy = 'source' | 'folder' | 'none';
type Tone = 'ok' | 'off';
type Point = { x: number; y: number };
type MenuState =
  | { mode: 'item'; skill: Skill; point: Point }
  | { mode: 'repo'; repo: string; point: Point }
  | { mode: 'moveFolder'; path: string; point: Point }
  | { mode: 'add'; point: Point };

const EMPTY: Skill[] = [];
// ponytail: "Show more" paging instead of virtualization; add a virtual list if 1000+ rows get slow.
const STEP = 100;
const SOURCE_ICON = { tracked: GitBranch, github: Github, remote: Globe, local: Folder };
const VIEW_KEY = 'skillshare:skills-view';
const COLLAPSED_KEY = 'skillshare:folder-collapsed';
const DESC_KEY = 'skillshare:list-descriptions';
/** List-view group keys share the collapsed set with tree folder paths, apart by prefix. */
const groupKey = (key: string) => `group:${key}`;
/** A folder group's key, kept apart from source groups of the same name. */
const folderKey = (key: string) => `f:${key}`;
/** Packages start collapsed, so the collapsed set records the ones opened instead. */
const openKey = (flatName: string) => `open:${flatName}`;
/** Enable/disable toasts replace each other, so quick on/off clicks never leave an outdated one on screen. */
const TOGGLE_TOAST = 'resource-toggle';

function loadView(): ViewType {
  try {
    const v = localStorage.getItem(VIEW_KEY);
    // 'grid' and 'grouped' are the names the previous dashboard stored.
    if (v === 'cards' || v === 'grid') return 'cards';
    if (v === 'tree' || v === 'grouped') return 'tree';
  } catch {
    /* storage unavailable */
  }
  return 'list';
}

function loadShowDesc(): boolean {
  try {
    return localStorage.getItem(DESC_KEY) !== 'off';
  } catch {
    return true;
  }
}

function loadCollapsed(): Set<string> {
  try {
    const raw = localStorage.getItem(COLLAPSED_KEY);
    if (raw) return new Set(JSON.parse(raw));
  } catch {
    /* corrupt or unavailable */
  }
  return new Set();
}

interface Filters {
  source: SourceFilter;
  status: StatusFilter;
  target: string;
  folder: string | null;
  /** Unset until chosen: Skills group by source and Agents not at all. */
  group?: GroupBy;
}
const FILTER_DEFAULTS: Filters = { source: 'all', status: 'all', target: 'all', folder: null };
/** One JSON entry holds every page's filters: { skill: Filters, agent: Filters }. */
const FILTERS_KEY = 'skillshare:resource-filters';

function readFilters(): Partial<Record<Kind, Filters>> {
  try {
    return JSON.parse(localStorage.getItem(FILTERS_KEY) ?? '{}') ?? {};
  } catch {
    /* corrupt or unavailable */
  }
  return {};
}

function loadFilters(kind: Kind): Filters {
  return { ...FILTER_DEFAULTS, ...readFilters()[kind] };
}

function saveFilters(kind: Kind, filters: Filters) {
  try {
    localStorage.setItem(FILTERS_KEY, JSON.stringify({ ...readFilters(), [kind]: filters }));
  } catch {
    /* storage unavailable */
  }
}

function saveCollapsed(collapsed: Set<string>) {
  try {
    localStorage.setItem(COLLAPSED_KEY, JSON.stringify([...collapsed]));
  } catch {
    /* storage unavailable */
  }
}

/**
 * Global tools as icons, then how many projects the item reaches. A project's tools share icons
 * with the global ones, so drawing them too repeats the same icon once per project.
 * `reachable` lists the projects the item could sync to; without any, this renders as before projects existed.
 */
function TargetStack({
  names,
  reachable = [],
  max = 4,
}: {
  names: string[];
  reachable?: string[];
  max?: number;
}) {
  const t = useT();
  if (names.length === 0) return <span className="text-ink-3">—</span>;
  const { global, projects } = splitTargets(names);
  const { shown, rest } = splitStack(global, max, true);
  const icons = global.length > 0 && (
    <>
      <AgentStack targets={shown} iconSize={14} />
      {rest > 0 && <span className="ml-1.5 text-xs text-ink-3">+{rest}</span>}
    </>
  );
  if (reachable.length === 0)
    return (
      <span className="inline-flex items-center" title={names.map(targetDisplay).join(', ')}>
        {icons}
      </span>
    );
  const synced = new Map(projects);
  return (
    <Tooltip
      content={
        <span className="flex min-w-[180px] flex-col gap-1">
          {global.length > 0 && (
            <>
              <span className="font-semibold">{t('resources.targets.global')}</span>
              <span className="opacity-70">{global.map(targetDisplay).join(', ')}</span>
            </>
          )}
          <span className={`font-semibold ${global.length > 0 ? 'mt-1.5' : ''}`}>
            {t('resources.targets.projects')}
          </span>
          {reachable.map((p) => (
            <span key={p} className="flex justify-between gap-4">
              <span>{p}</span>
              <span className="opacity-70">
                {synced.get(p)?.map(targetDisplay).join(', ') ?? t('resources.targets.notIncluded')}
              </span>
            </span>
          ))}
        </span>
      }
    >
      <span className="inline-flex items-center">
        {icons}
        {projects.length > 0 && (
          <span
            className={`ss-pj ${global.length > 0 ? 'ml-1.5' : ''}`}
            aria-label={t('resources.targets.projectCount', { count: projects.length })}
          >
            <Folder size={12} aria-hidden="true" />
            {projects.length}
          </span>
        )}
      </span>
    </Tooltip>
  );
}

/** Where a menu opens: at the pointer for a right-click, else under the button; `end` lines up its right edges. */
function menuPoint(e: ReactMouseEvent, align: 'start' | 'end' = 'start'): Point {
  if (e.type === 'contextmenu') return { x: e.clientX, y: e.clientY };
  const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
  return { x: align === 'end' ? r.right : r.left, y: r.bottom + 4 };
}

function GitHubOwnerIcon({ owner, fallback }: { owner: string; fallback: ReactNode }) {
  const [status, setStatus] = useState<'loading' | 'loaded' | 'failed'>('loading');
  const loaded = status === 'loaded';
  const fade =
    'motion-safe:transition-opacity motion-safe:duration-150 motion-safe:ease-[cubic-bezier(0.23,1,0.32,1)]';
  return (
    <>
      <span className={`${fade} ${loaded ? 'opacity-0' : 'opacity-100'}`}>{fallback}</span>
      {status !== 'failed' && (
        <img
          src={`https://avatars.githubusercontent.com/${encodeURIComponent(owner)}?s=40`}
          alt=""
          width={20}
          height={20}
          loading="lazy"
          decoding="async"
          referrerPolicy="no-referrer"
          className={`absolute inset-0 rounded-full object-cover ${fade} ${loaded ? 'opacity-100' : 'opacity-0'}`}
          onLoad={() => setStatus('loaded')}
          onError={() => setStatus('failed')}
        />
      )}
    </>
  );
}

/* -- Page ----------------------------------------- */

export default function ResourcesPage({ kind }: { kind: Kind }) {
  const t = useT();
  const navigate = useNavigate();
  const { toast } = useToast();
  const isAgent = kind === 'agent';

  const { data, isPending, error } = useSkillsQuery();
  // Which plugin skills the user edited: the update check knows, and it runs only for skills.
  // Plugins checks the plugins; this only reads what that check found.
  const { checks: bundleChecks } = useBundles({ check: false });
  const edited = useMemo(
    () => new Set([...bundleChecks.values()].flatMap((c) => [...editedSkills(c)])),
    [bundleChecks],
  );
  const { data: trashData } = useQuery({
    queryKey: queryKeys.trash,
    queryFn: () => api.listTrash(),
    staleTime: staleTimes.trash,
  });
  // Same queries as the sidebar Sync badge, so the dot costs no extra requests.
  const { data: diffData } = useDiffQuery();
  const { data: targetsData } = useSyncedTargetsQuery();
  const syncPending = diffData
    ? countChanges(
        resourceGroups(diffData.diffs, targetsData?.targets ?? [], new Set([kind]), false).groups,
      ) > 0
    : false;
  const [syncOpen, setSyncOpen] = useState(false);
  const [linkOpen, setLinkOpen] = useState(false);
  const [unlinking, setUnlinking] = useState<SourceLink | null>(null);
  const { matrix, getSkillTargets } = useSyncMatrix();
  const hasProjects = matrix.some((e) => projectOf(e.target));
  // The list's width sizes the targets column and whether the source column fits. listColumns
  // counts on the 150px source, 120px status and 30px actions cells the rows below draw.
  const [listRef, listWidth] = useMeasure<HTMLDivElement>('clientWidth', 16);
  const cols = listColumns(listWidth, hasProjects);
  const targetsCol = { width: cols.targets };
  const { updating, update } = useRepoUpdate();
  const [checks] = useCheckStatuses();
  const [params, setParams] = useSearchParams();
  const requestedTab = params.get('tab');
  const tab =
    requestedTab === 'updates' ? 'updates' : requestedTab === 'trash' ? 'trash' : 'installed';
  // The dialog lives in the URL so the old /install and /search routes can open it.
  const installTab = params.get('install');
  const setInstall = (value: string | null) =>
    setParams(
      (p) => {
        if (value) p.set('install', value);
        else {
          p.delete('install');
          p.delete('source');
        }
        return p;
      },
      { replace: true },
    );

  const [search, setSearch] = useState('');
  const [saved] = useState(() => loadFilters(kind));
  const [source, setSource] = useState<SourceFilter>(saved.source);
  const [status, setStatus] = useState<StatusFilter>(saved.status);
  const [target, setTarget] = useState(saved.target);
  // null = all folders; '' is the source root.
  const [folder, setFolder] = useState<string | null>(saved.folder);
  const [sort, setSort] = useState<SortType>('name-asc');
  const [group, setGroup] = useState<GroupBy>(saved.group ?? (isAgent ? 'none' : 'source'));
  useEffect(
    () => saveFilters(kind, { source, status, target, folder, group }),
    [kind, source, status, target, folder, group],
  );
  const [view, setView] = useState<ViewType>(loadView);
  const showSource = group !== 'source' && view === 'list' && cols.source;
  const [limit, setLimit] = useState(STEP);
  const [collapsed, setCollapsed] = useState<Set<string>>(loadCollapsed);
  const [showDesc, setShowDesc] = useState(loadShowDesc);
  // Packages closed while filtering; a new filter starts with every package open again.
  const [shut, setShut] = useState<{ filter: string; names: Set<string> }>({
    filter: '',
    names: new Set(),
  });
  // The toolbar sticks to the top; its height places the list header and group heads under it.
  const [sentinel, stuck] = useStuck();
  const [bar, barHeight] = useMeasure<HTMLDivElement>('offsetHeight');
  const [selected, setSelected] = useState<Set<string>>(new Set());
  // The tree view selects folders and skills by row id, apart from the list's checkboxes.
  const [treeSel, setTreeSel] = useState<Set<string>>(new Set());
  const [anchor, setAnchor] = useState<string | null>(null);
  const [menu, setMenu] = useState<MenuState | null>(null);
  // The last opened menu, still rendered while it fades out after menu goes back to null.
  const shownMenu = useHeldWhileClosing(menu, menu !== null);
  // The target switches for one skill, a selection or a tree folder; apart from menu, as the
  // context menu that opens it closes as it does.
  const [targets, setTargets] = useState<{ pool: Skill[]; name: string; at: PanelAnchor } | null>(
    null,
  );
  const shownTargets = useHeldWhileClosing(targets, targets !== null);
  const openTargets = (pool: Skill[], name: string, point: Point) =>
    setTargets({
      pool,
      name,
      at: { left: point.x, right: point.x, top: point.y, bottom: point.y },
    });
  const [uninstalling, setUninstalling] = useState<Skill[] | null>(null);
  // Skills picked for the move dialog (with how many selected ones cannot move), or a whole folder.
  const [moving, setMoving] = useState<{
    skills?: Skill[];
    folder?: string;
    skipped?: number;
  } | null>(null);
  const [confirmDisable, setConfirmDisable] = useState<string[] | null>(null);

  const all = data?.resources ?? EMPTY;
  const items = useMemo(() => all.filter((s) => s.kind === kind), [all, kind]);
  // Skills installed more than once from one repo path (#1201); agents have none.
  const duplicates = useMemo(
    () => (isAgent ? [] : (data?.duplicates ?? [])),
    [isAgent, data?.duplicates],
  );
  const dupNames = useMemo(() => duplicateNames(duplicates), [duplicates]);
  // The dialog lives in the URL so the dashboard and Doctor can open it.
  const dedupeOpen = !isAgent && params.has('dedupe') && duplicates.length > 0;
  const setDedupe = (open: boolean) =>
    setParams(
      (p) => {
        if (open) p.set('dedupe', '1');
        else p.delete('dedupe');
        return p;
      },
      { replace: true },
    );
  const sourceLinks = useMemo(
    () => (isAgent ? [] : (data?.sourceLinks ?? [])),
    [isAgent, data?.sourceLinks],
  );
  const protectedRoots = useMemo(() => {
    const roots = new Set(sourceLinks.map((l) => l.name));
    for (const skill of all) {
      const repo = repoOf(skill);
      if (repo) roots.add(repo);
    }
    return [...roots];
  }, [all, sourceLinks]);

  const targetIndex = useMemo(
    () => byTargetOrProject(syncedByTarget(items, matrix)),
    [items, matrix],
  );
  // A target that stopped appearing (kind switch, uninstall) would filter everything out.
  const activeTarget = targetIndex.has(target) ? target : 'all';
  // Global tools, then projects. Headings appear only once there are projects to tell apart.
  const targetOptions = useMemo(() => {
    const entries = [...targetIndex].sort(
      ([a], [b]) => Number(a.endsWith('@')) - Number(b.endsWith('@')) || a.localeCompare(b),
    );
    const grouped = entries.some(([name]) => name.endsWith('@'));
    return entries.map(([name, set]) =>
      name.endsWith('@')
        ? {
            value: name,
            label: `${name.slice(0, -1)} (${set.size})`,
            icon: <Folder size={13} />,
            group: t('resources.targets.projects'),
          }
        : {
            value: name,
            label: `${targetDisplay(name)} (${set.size})`,
            group: grouped ? t('resources.targets.global') : undefined,
          },
    );
  }, [targetIndex, t]);
  const folderIndex = useMemo(() => {
    const counts = new Map<string, number>();
    for (const s of items) counts.set(folderOf(s), (counts.get(folderOf(s)) ?? 0) + 1);
    return counts;
  }, [items]);
  const activeFolder = folder !== null && folderIndex.has(folder) ? folder : null;
  const updateCount = useMemo(
    () => countUpdates(checks, updateUnits(foldersAsItems(all), kind, data?.linked_repos)),
    [checks, all, kind, data?.linked_repos],
  );
  const query = search.trim();
  const isGlob = /[*?]/.test(query);
  const filtering =
    query !== '' ||
    source !== 'all' ||
    status !== 'all' ||
    activeTarget !== 'all' ||
    activeFolder !== null;
  // Standalone links have no skills to match a filter, so they only show unfiltered.
  const shownLinks = useMemo(() => (filtering ? [] : sourceLinks), [filtering, sourceLinks]);

  const filtered = useMemo(() => {
    const re = query ? globToRegex(query) : null;
    const glob = /[*?]/.test(query);
    return sortSkills(
      items.filter(
        (s) =>
          (!re ||
            re.test(s.name) ||
            re.test(s.relPath) ||
            re.test(s.flatName) ||
            (!glob && re.test(s.source ?? ''))) &&
          (source === 'all' || resolveSource(s.type, s.isInRepo) === source) &&
          (status === 'all' || (status === 'disabled') === !!s.disabled) &&
          (activeTarget === 'all' || (targetIndex.get(activeTarget)?.has(s.flatName) ?? false)) &&
          (activeFolder === null || folderOf(s) === activeFolder),
      ),
      sort,
    );
  }, [items, query, source, status, sort, activeTarget, targetIndex, activeFolder]);

  const groups = useMemo(() => groupBySource(filtered, shownLinks), [filtered, shownLinks]);
  const folderGroups = useMemo(() => groupByFolder(filtered, shownLinks), [filtered, shownLinks]);
  // Each folder group's skills before filtering, keyed the way groupByFolder keys them (linked folders by link name).
  const folderPools = useMemo(
    () => new Map(groupByFolder(items, []).map((g) => [g.key, g.items])),
    [items],
  );
  // Each source group's skills before filtering: its target switch covers all of them.
  const sourcePools = useMemo(
    () => new Map(groupBySource(items, []).map((g) => [g.key, g.items])),
    [items],
  );
  // Group sizes before filtering, so a filtered header reads "1 / 9 skills".
  const groupTotals = useMemo(
    () =>
      new Map<string, number>([
        ...[...sourcePools].map(([key, list]) => [`g:${key}`, list.length] as const),
        ...[...folderPools].map(([key, list]) => [`f:${key}`, list.length] as const),
      ]),
    [sourcePools, folderPools],
  );
  const tree = useMemo(() => buildTree(filtered, shownLinks), [filtered, shownLinks]);
  const treeRows = useMemo(
    () => flattenTree(tree, collapsed, filtering),
    [tree, collapsed, filtering],
  );
  const shownTreeRows = useMemo(() => {
    let left = limit;
    const rows: TreeRow[] = [];
    for (const r of treeRows) {
      if (r.type === 'item' && left-- <= 0) break;
      rows.push(r);
    }
    return rows;
  }, [treeRows, limit]);
  // List view nests a skill under the nearest skill whose folder holds it, within the skill's group.
  // Filtering keeps the packages that hold a match, shown as context around it; a folder group takes them only from its own folder.
  const nests = useMemo(
    () =>
      new Map<string, Nest>(
        view !== 'list'
          ? []
          : (group === 'source'
              ? groups
              : group === 'folder'
                ? folderGroups
                : [{ key: '', items: filtered }]
            ).map((g) => [
              g.key,
              nestSkills(
                filtering
                  ? sortSkills(
                      withAncestors(
                        g.items,
                        group === 'folder' ? (folderPools.get(g.key) ?? g.items) : items,
                      ),
                      sort,
                    )
                  : g.items,
              ),
            ]),
      ),
    [view, group, groups, folderGroups, filtered, filtering, items, folderPools, sort],
  );
  const packageNames = useMemo(
    () => [...nests.values()].flatMap((n) => [...n.children.keys()]),
    [nests],
  );
  const listPackages = useMemo(() => packageNames.map(openKey), [packageNames]);
  const matched = useMemo(() => new Set(filtered.map((s) => s.flatName)), [filtered]);
  const filterKey = JSON.stringify([query, source, status, activeTarget, activeFolder]);
  const shutNames = shut.filter === filterKey ? shut.names : new Set<string>();
  const isOpen = (s: Skill) =>
    filtering ? !shutNames.has(s.flatName) : collapsed.has(openKey(s.flatName));
  const byId = useMemo(() => new Map(items.map((s) => [resourceId(s), s])), [items]);
  const treeSkills = useMemo(() => selectedSkills(tree, treeSel, byId), [tree, treeSel, byId]);
  const paneSubject = useMemo((): PaneSubject => {
    const [only] = treeSel.size === 1 ? treeSel : [];
    const node = only?.startsWith('f:') ? findFolder(tree, only.slice(2)) : undefined;
    if (node) return { type: 'folder', node, skills: treeSkills };
    if (treeSkills.length === 0) return { type: 'none' };
    if (only) return { type: 'skill', skill: treeSkills[0] };
    return { type: 'multi', skills: treeSkills };
  }, [tree, treeSel, treeSkills]);

  const selectedItems = useMemo(
    () => items.filter((s) => selected.has(resourceId(s))),
    [items, selected],
  );
  const allSelected = filtered.length > 0 && filtered.every((s) => selected.has(resourceId(s)));
  const someSelected = !allSelected && filtered.some((s) => selected.has(resourceId(s)));
  const trashCount = (trashData?.items ?? []).filter((i) => (i.kind ?? 'skill') === kind).length;

  // Which targets can receive agents at all: the matrix has agent entries only for those.
  const agentSupport = useMemo(() => {
    if (!isAgent) return null;
    const names = new Set(items.map((s) => s.flatName));
    const targets = new Set<string>();
    const supported = new Set<string>();
    for (const e of matrix) {
      targets.add(e.target);
      if (names.has(e.skill)) supported.add(e.target);
    }
    return { supported: [...supported].sort(), total: targets.size };
  }, [isAgent, items, matrix]);

  const rowInfo = (
    s: Skill,
  ): { synced: string[]; reachable: string[]; tone: Tone; label: string } => {
    const entries = getSkillTargets(s.flatName);
    // `reachable`: projects this item could sync to, whether or not it does. The tooltip names the ones it misses.
    const { synced, reachable, none } = targetReach(entries);
    if (s.disabled)
      return { synced, reachable, tone: 'off', label: t('resources.status.disabled') };
    if (none === 'off') return { synced, reachable, tone: 'off', label: t('targets.skillsOff') };
    if (none === 'filtered')
      return { synced, reachable, tone: 'off', label: t('resources.tree.filteredOut.label') };
    return { synced, reachable, tone: 'ok', label: t('resources.status.enabled') };
  };
  const syncedCell = (s: Skill) => {
    const { synced, reachable } = rowInfo(s);
    return <TargetStack names={synced} reachable={reachable} max={8} />;
  };

  /* -- Mutations -- */

  const { toggleOne, toggleMany } = useResourceToggle({
    onOne: ({ s, disable }) => {
      const kindLabel = isAgent ? 'Agent' : 'Skill';
      toast(
        t(disable ? 'resources.toast.disabled' : 'resources.toast.enabled', {
          kind: kindLabel,
          name: s.name,
        }),
        'success',
        { key: TOGGLE_TOAST },
      );
    },
    onMany: (res, { enable }) => {
      const { updated, unchanged, failed } = res.summary;
      // Name the first failure: the count alone hides why an item stayed as it was.
      const firstError = res.results.find((r) => r.error);
      const reason = firstError ? ` — ${firstError.name}: ${firstError.error}` : '';
      if (failed > 0 && updated > 0)
        toast(t('resources.batchToggle.toast.partial', { updated, failed }) + reason, 'warning');
      else if (failed > 0)
        toast(
          t(plural('resources.batchToggle.toast.failed', failed), { count: failed }) + reason,
          'error',
        );
      else if (updated === 0 && unchanged > 0)
        toast(t('resources.batchToggle.toast.noChange'), 'info', { key: TOGGLE_TOAST });
      else
        toast(
          t(plural(`resources.batchToggle.toast.${enable ? 'enabled' : 'disabled'}`, updated), {
            count: updated,
          }),
          'success',
          { key: TOGGLE_TOAST },
        );
      setSelected(new Set());
    },
    onError: (err) => toast(err.message, 'error'),
  });

  /* -- Selection & filters -- */

  const toggle = (name: string) =>
    setSelected((prev) => {
      const next = new Set(prev);
      if (!next.delete(name)) next.add(name);
      return next;
    });
  const selectAll = (on: boolean) =>
    setSelected(on ? new Set(filtered.map(resourceId)) : new Set());
  /** Ticks or unticks one group's skills and keeps the rest of the selection. */
  const selectGroup = (list: Skill[], on: boolean) =>
    setSelected((prev) => {
      const next = new Set(prev);
      for (const s of list) {
        if (on) next.add(resourceId(s));
        else next.delete(resourceId(s));
      }
      return next;
    });
  const selectNode = (id: string, mode: SelectMode) => {
    if (mode === 'range') {
      setTreeSel(new Set(rangeIds(shownTreeRows, anchor, id)));
      if (!anchor) setAnchor(id);
      return;
    }
    setAnchor(id);
    setTreeSel((prev) => {
      if (mode === 'only') return new Set([id]);
      const next = new Set(prev);
      if (!next.delete(id)) next.add(id);
      return next;
    });
  };
  const resetting =
    <T,>(set: (v: T) => void) =>
    (v: T) => {
      set(v);
      setLimit(STEP);
    };
  /** Toolbar filters are chips: 'all' is unset, and the chip's clear button goes back to it. */
  const chipOf = (key: string) => ({
    clearValue: 'all',
    clearLabel: t('resources.toolbar.clearFilter', { name: t(key) }),
  });
  const clearFilters = () => {
    setSearch('');
    setSource('all');
    setStatus('all');
    setFolder(null);
    setLimit(STEP);
  };

  const changeView = (v: ViewType) => {
    setView(v);
    setLimit(STEP);
    try {
      localStorage.setItem(VIEW_KEY, v);
    } catch {
      /* storage unavailable */
    }
  };
  const updateCollapsed = (next: Set<string>) => {
    setCollapsed(next);
    saveCollapsed(next);
  };
  /** Collapses or opens a tree folder path or a list group key. */
  const toggleCollapsed = (key: string) => {
    const next = new Set(collapsed);
    if (!next.delete(key)) next.add(key);
    updateCollapsed(next);
  };

  const openItemMenu = (e: ReactMouseEvent, skill: Skill) => {
    e.preventDefault();
    e.stopPropagation();
    setMenu({ mode: 'item', skill, point: menuPoint(e) });
  };
  const openGroupMenu = (e: ReactMouseEvent, repo?: string) => {
    if (isAgent || !repo) return;
    e.preventDefault();
    e.stopPropagation();
    setMenu({ mode: 'repo', repo, point: menuPoint(e) });
  };
  const openFolderMenu = (e: ReactMouseEvent, path: string) => {
    if (isAgent) return;
    e.preventDefault();
    e.stopPropagation();
    setMenu({ mode: 'moveFolder', path, point: menuPoint(e) });
  };
  const moveSkills = (list: Skill[]) => {
    const skills = list.filter(canMove);
    return skills.length > 0 ? { skills, skipped: list.length - skills.length } : null;
  };
  const toggleOpen = (s: Skill) => {
    if (!filtering) return toggleCollapsed(openKey(s.flatName));
    const names = new Set(shutNames);
    if (!names.delete(s.flatName)) names.add(s.flatName);
    setShut({ filter: filterKey, names });
  };
  const toggleDesc = () => {
    setShowDesc(!showDesc);
    try {
      localStorage.setItem(DESC_KEY, showDesc ? 'off' : 'on');
    } catch {
      /* storage unavailable */
    }
  };

  const openRow = (e: ReactMouseEvent, s: Skill) => {
    if ((e.target as HTMLElement).closest('a,button,label,input')) return;
    void navigate(resourceHref(s));
  };

  if (isPending) return <PageSkeleton />;
  if (error) {
    return (
      <EmptyState
        tone="bad"
        icon={TriangleAlert}
        title={t('resources.error.failedToLoad')}
        description={error.message}
      />
    );
  }

  /* -- Rendering helpers -- */

  const status$ = (tone: Tone, label: string) => <span className={`ss-st ${tone}`}>{label}</span>;
  const actionsButton = (s: Skill) => (
    <button
      type="button"
      className="ss-ib"
      aria-label={t('resources.table.actions')}
      onClick={(e) => openItemMenu(e, s)}
    >
      <Ellipsis size={16} />
    </button>
  );
  const selectBox = (s: Skill) => (
    <Checkbox
      hideLabel
      label={s.name}
      checked={selected.has(resourceId(s))}
      onChange={() => toggle(resourceId(s))}
    />
  );
  // A group head's box selects the skills the group shows; a linked folder with none has no box.
  const groupBox = (list: Skill[], name: string) => {
    if (list.length === 0) return null;
    const n = list.filter((s) => selected.has(resourceId(s))).length;
    return (
      <Checkbox
        hideLabel
        label={t('resources.select.group', { name })}
        checked={n === list.length}
        indeterminate={n > 0 && n < list.length}
        onChange={(on) => selectGroup(list, on)}
      />
    );
  };

  const repoActions = (repo: string) => (
    <button
      type="button"
      className="ss-ib"
      aria-label={t('resources.repo.actions')}
      onClick={(e) => openGroupMenu(e, repo)}
    >
      {updating === repo ? <Loader2 size={16} className="animate-spin" /> : <Ellipsis size={16} />}
    </button>
  );

  const unlinkButton = (link: SourceLink) => (
    <Tooltip content={t('sourceLinks.unlink')}>
      {/* Reads as the link it is; only hover or focus turns it into the unlink action. */}
      <button
        type="button"
        className="ss-ib group hover:!text-bad focus-visible:!text-bad"
        aria-label={t('sourceLinks.unlink')}
        onClick={(e) => {
          e.stopPropagation();
          setUnlinking(link);
        }}
        onKeyDown={(e) => e.stopPropagation()}
      >
        <Link2 size={16} className="group-hover:hidden group-focus-visible:hidden" />
        <Unlink2 size={16} className="hidden group-hover:block group-focus-visible:block" />
      </button>
    </Tooltip>
  );

  // Many repos share a basename such as "skills"; the owner/repo tells them apart.
  const repoOrigin = (repo: string, origin?: string) =>
    origin && origin !== formatTrackedRepoName(repo) ? (
      <span dir="ltr" className="min-w-0 truncate font-mono text-xs text-ink-3">
        {origin}
      </span>
    ) : null;

  /**
   * A group head's origin or link target and its counts. It takes only the room the name leaves:
   * the origin gives way first, then the counts truncate.
   */
  const headDetail = (origin: ReactNode, target: string | undefined, counts: ReactNode) => (
    <span className="flex min-w-0 flex-1 items-center gap-2.5 overflow-hidden">
      {origin}
      {target && (
        <span
          dir="ltr"
          className="min-w-0 truncate font-mono text-xs text-ink-3 rtl:text-right"
          title={target}
        >
          {target}
        </span>
      )}
      <span className="max-w-full shrink-0 truncate text-ink-3">{counts}</span>
    </span>
  );

  const groupToggle = (key: string, label: string, list: Skill[]) => {
    // A group with nothing to show, such as an unfollowed link, has nothing to open; the slot
    // stays so its icon lines up with the others.
    if (list.length === 0) return <span className="w-6 h-6 -ml-1 shrink-0" aria-hidden />;
    const open = !collapsed.has(groupKey(key));
    return (
      <button
        type="button"
        className="ss-ib !w-6 !h-6 -ml-1 shrink-0"
        aria-expanded={open}
        aria-label={label}
        onClick={() => toggleCollapsed(groupKey(key))}
      >
        <ChevronRight
          size={15}
          className={`transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${open ? 'rotate-90' : ''}`}
        />
      </button>
    );
  };

  const groupHead = (g: Group, asLabel: boolean) => {
    const Icon = g.bundle ? Package : g.link ? Link2 : SOURCE_ICON[g.source];
    const remote =
      g.upstream || g.repo ? parseRemoteURL(g.items[0]?.repoUrl ?? g.items[0]?.source) : null;
    const owner = remote?.platform === 'github' ? remote.owner.toLowerCase() : null;
    const icon = g.cli ? (
      <CLIIcon id={g.cli.id} size={18} />
    ) : (
      <Icon size={15} className="shrink-0 text-ink-2" />
    );
    const name =
      g.bundle ??
      g.link?.name ??
      g.cli?.label ??
      (g.upstream
        ? repoLabel(g.upstream)
        : formatTrackedRepoName(g.repo ?? SOURCE_LABEL[g.source]));
    const pool = sourcePools.get(g.key) ?? [];
    const disabled = pool.filter((s) => s.disabled).length;
    const meta = [
      g.link?.warning ?? groupCount(`g:${g.key}`, g.items.length),
      g.repo && !g.link ? g.items[0].branch : '',
      !isAgent && !g.link && pool.length > 0
        ? disabled === 0
          ? t('resources.group.allEnabled')
          : t(plural('resources.group.disabled', disabled), { count: disabled })
        : '',
    ];
    return (
      <div
        key={`g:${g.key}`}
        className={asLabel ? 'ss-gl' : 'ss-gh'}
        onContextMenu={g.link ? undefined : (e) => openGroupMenu(e, g.repo)}
      >
        {groupBox(g.items, name)}
        {!asLabel && groupToggle(g.key, name, g.items)}
        <span aria-hidden className="relative grid size-5 shrink-0 place-items-center">
          {owner ? <GitHubOwnerIcon key={owner} owner={owner} fallback={icon} /> : icon}
        </span>
        {g.bundle ? (
          <b className="min-w-0 truncate">{g.bundle}</b>
        ) : g.link ? (
          <b className="min-w-0 truncate font-mono">{g.link.name}</b>
        ) : g.repo ? (
          <b className="min-w-0 truncate font-mono">{formatTrackedRepoName(g.repo)}</b>
        ) : g.upstream ? (
          <b className="min-w-0 truncate font-mono" title={g.upstream}>
            {name}
          </b>
        ) : (
          <b className="min-w-0 truncate">{g.cli?.label ?? SOURCE_LABEL[g.source]}</b>
        )}
        {g.bundle && <span className="ss-tag">plugin</span>}
        {g.repo && !g.link && <span className="ss-tag">tracked</span>}
        {dupSets(g.items)}
        {headDetail(
          g.repo && !g.link ? repoOrigin(g.repo, remote?.ownerRepo) : null,
          g.link?.target,
          meta.filter(Boolean).join(' · '),
        )}
        {!isAgent && asLabel && pool.length > 0 && (
          <GroupTargets name={name} pool={pool} align="end" />
        )}
        {!isAgent && asLabel && (g.link ? unlinkButton(g.link) : g.repo && repoActions(g.repo))}
        {!isAgent && !asLabel && (
          // Lined up with the rows' columns: the switch sits over the targets they list.
          <span className="flex shrink-0 items-center gap-3">
            <span className="flex shrink-0" style={targetsCol}>
              {pool.length > 0 && <GroupTargets name={name} pool={pool} />}
            </span>
            <span className="hidden w-[120px] @md:block" />
            {g.link ? (
              unlinkButton(g.link)
            ) : g.repo ? (
              repoActions(g.repo)
            ) : (
              <span className="w-[30px]" />
            )}
          </span>
        )}
      </div>
    );
  };

  // `_` and `__` spell a repository name only in a repository; a plain folder keeps its own.
  const repoFolders = new Set(items.map(repoOf));
  const folderSpelling = (key: string) => (repoFolders.has(key) ? formatTrackedRepoName(key) : key);
  const folderName = (key: string) =>
    key === '' ? t('resources.folder.root') : folderSpelling(key);

  const folderLabel = (g: FolderGroup) => (g.link ? g.link.name : folderName(g.key));

  // A plain folder: not the source root, a tracked repo or a followed link.
  const movable = (g: FolderGroup) => !isAgent && canMoveFolder(g.key, g, protectedRoots);

  const folderHead = (g: FolderGroup, asLabel: boolean) => (
    <div
      key={`f:${g.key}`}
      className={asLabel ? 'ss-gl' : 'ss-gh'}
      onContextMenu={movable(g) ? (e) => openFolderMenu(e, g.key) : undefined}
    >
      {groupBox(g.items, folderLabel(g))}
      {!asLabel && groupToggle(folderKey(g.key), folderLabel(g), g.items)}
      {g.link ? (
        <Link2 size={15} className="shrink-0 text-ink-2" />
      ) : (
        <Folder size={15} className="shrink-0 text-ink-2" />
      )}
      <b className={`min-w-0 truncate ${g.key ? 'font-mono' : ''}`}>{folderLabel(g)}</b>
      {g.repo && !g.link && <span className="ss-tag">tracked</span>}
      {dupSets(g.items)}
      {headDetail(
        g.repo && !g.link
          ? repoOrigin(g.key, parseRemoteURL(g.items[0]?.repoUrl ?? g.items[0]?.source)?.ownerRepo)
          : null,
        g.link?.target,
        g.link?.warning ?? groupCount(`f:${g.key}`, g.items.length),
      )}
      {g.link && !isAgent && unlinkButton(g.link)}
      {movable(g) && (
        <button
          type="button"
          className="ss-ib"
          aria-label={t('resources.table.actions')}
          onClick={(e) => openFolderMenu(e, g.key)}
        >
          <Ellipsis size={16} />
        </button>
      )}
    </div>
  );

  type Pkg = { count: number; matches: number; open: boolean };
  // Rows drawn this render; the bulk bar counts selected skills that are not among them.
  const drawn = new Set<string>();
  const context = (s: Skill) => filtering && !matched.has(s.flatName);
  const groupCount = (id: string, n: number) => {
    const total = filtering ? groupTotals.get(id) : undefined;
    return total !== undefined && total !== n
      ? `${n} / ${countLabel(t, kind, total)}`
      : countLabel(t, kind, n);
  };
  /** The branch a skill was installed from; a tracked repo's header already names its branch. */
  const branchTag = (s: Skill) =>
    s.branch && !s.isInRepo ? (
      <span className="ss-tag max-w-[40%]" title={s.branch}>
        <GitBranch size={11} className="shrink-0" />
        <span className="truncate">{s.branch}</span>
      </span>
    ) : null;
  /** The skill's own `metadata.version`, when its frontmatter has one. */
  const dupTag = (s: Skill) =>
    dupNames.has(s.flatName) ? (
      <span className="ss-tag warn shrink-0" title={t('duplicates.tagHint')}>
        {t('duplicates.tag')}
      </span>
    ) : null;
  /** How many duplicated skills have a copy among items. */
  const dupSets = (items: Skill[]) => {
    if (!duplicates.length) return null;
    const names = new Set(items.map((s) => s.flatName));
    const n = duplicates.filter((d) => d.copies.some((c) => names.has(c.flatName))).length;
    return n > 0 ? (
      <span className="ss-tag warn shrink-0">
        {t(plural('duplicates.groupTag', n), { count: n })}
      </span>
    ) : null;
  };
  /** A plugin skill the user changed: the next update of its plugin skips it. */
  const editedTag = (s: Skill) =>
    s.bundle && edited.has(s.relPath) ? (
      <span className="ss-tag warn shrink-0" title={t('bundle.manage.editedHint')}>
        {t('bundle.manage.edited')}
      </span>
    ) : null;
  const versionTag = (s: Skill) =>
    s.metadataVersion ? (
      <span className="ss-tag shrink-0 max-w-[10rem] font-mono" title={s.metadataVersion}>
        <span className="truncate">{formatVersion(s.metadataVersion)}</span>
      </span>
    ) : null;
  /** Marks the typed text inside a name; glob patterns match whole names, so they mark nothing. */
  const hit = (name: string) => {
    const i = query && !isGlob ? name.toLowerCase().indexOf(query.toLowerCase()) : -1;
    return i < 0 ? (
      name
    ) : (
      <>
        {name.slice(0, i)}
        <mark className="ss-hit">{name.slice(i, i + query.length)}</mark>
        {name.slice(i + query.length)}
      </>
    );
  };

  const pill = (s: Skill, pkg: Pkg) => {
    const text =
      filtering && pkg.matches < pkg.count
        ? t('resources.nestedMatch', { shown: pkg.matches, count: pkg.count })
        : t(plural('resources.nested', pkg.count), { count: pkg.count });
    return (
      <button
        type="button"
        className="ss-pill"
        aria-expanded={pkg.open}
        aria-controls={pkg.open ? `nest-${s.flatName}` : undefined}
        aria-label={`${t(pkg.open ? 'resources.folder.collapse' : 'resources.folder.expand', { name: s.relPath })}, ${text}`}
        onClick={() => toggleOpen(s)}
      >
        {text}
        <ChevronDown
          size={13}
          className={`transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${pkg.open ? 'rotate-180' : ''}`}
        />
      </button>
    );
  };

  const pkgOf = (s: Skill, kids: Skill[] | undefined): Pkg | undefined =>
    kids && {
      count: descendantCount(s, items),
      matches: descendantCount(s, filtered),
      open: isOpen(s),
    };

  /** What a row's second line holds. */
  const secondLine = (s: Skill) => ({
    // Grouped by folder, the header already names the parent path.
    sub:
      group === 'folder' && !s.linkName
        ? ''
        : parentPath(s, group === 'source' || group === 'folder'),
    desc: showDesc ? s.description : '',
  });

  const itemRow = (s: Skill, pkg?: Pkg) => {
    const { synced, reachable, tone, label } = rowInfo(s);
    const { sub, desc } = secondLine(s);
    drawn.add(resourceId(s));
    return (
      <div
        key={resourceId(s)}
        className={`ss-r flex-wrap gap-y-1 @md:flex-nowrap ${selected.has(resourceId(s)) ? 'sel' : ''}`}
        onContextMenu={(e) => openItemMenu(e, s)}
      >
        <span className="ss-first">
          {selectBox(s)}
          <span className="flex flex-col min-w-0 flex-1 gap-px">
            <span className="flex min-w-0 items-center gap-2">
              <Link
                to={resourceHref(s)}
                className={`nm m truncate hover:underline ${s.disabled || context(s) ? 'text-ink-3' : ''}`}
              >
                {hit(s.name)}
              </Link>
              {s.manualOnly && (
                <span
                  className="ss-tag shrink-0"
                  title={t('frontmatterEditor.field.disableModelInvocation.hint')}
                >
                  manual only
                </span>
              )}
              {dupTag(s)}
              {editedTag(s)}
              {versionTag(s)}
              {branchTag(s)}
              {pkg && pill(s, pkg)}
            </span>
            {(sub || desc) && (
              <span className="flex min-w-0 items-baseline gap-2 text-xs text-ink-3">
                {sub && (
                  <span dir="auto" className="font-mono shrink-0 max-w-[50%] truncate">
                    {sub}
                  </span>
                )}
                {desc && (
                  <span
                    className={`ss-desc min-w-0 ${context(s) ? '' : 'text-ink-2'}`}
                    title={desc}
                  >
                    {desc}
                  </span>
                )}
              </span>
            )}
          </span>
        </span>
        {showSource && (
          <span
            dir="auto"
            className="w-[150px] font-mono text-xs text-ink-3 truncate rtl:text-right"
          >
            {sourceName(s)}
          </span>
        )}
        {/* Narrow: a second line under the name. */}
        <span className="order-last flex w-full items-center gap-3 pl-7 @md:contents">
          <span className="shrink-0" style={targetsCol}>
            <TargetStack names={synced} reachable={reachable} max={cols.icons} />
          </span>
          <span className="w-[120px]">{status$(tone, label)}</span>
        </span>
        {actionsButton(s)}
      </div>
    );
  };

  /** A skill inside a package: no target or status columns, only a tag when it is not plainly on. */
  const nestedRow = (s: Skill, depth: number, pkg?: Pkg) => {
    const { tone, label } = rowInfo(s);
    const desc = showDesc ? s.description : '';
    drawn.add(resourceId(s));
    return (
      <div
        key={resourceId(s)}
        className={`ss-nr ${selected.has(resourceId(s)) ? 'sel' : ''}`}
        onContextMenu={(e) => openItemMenu(e, s)}
      >
        {depth > 0 && (
          <span aria-hidden className="shrink-0 -mr-2.5" style={{ width: depth * 24 }} />
        )}
        {selectBox(s)}
        <Link
          to={resourceHref(s)}
          className={`nm m shrink-0 hover:underline ${s.disabled || context(s) ? 'text-ink-3' : ''}`}
        >
          {hit(s.name)}
        </Link>
        {s.manualOnly && (
          <span
            className="ss-tag shrink-0"
            title={t('frontmatterEditor.field.disableModelInvocation.hint')}
          >
            manual only
          </span>
        )}
        {dupTag(s)}
        {editedTag(s)}
        {versionTag(s)}
        {branchTag(s)}
        {pkg && pill(s, pkg)}
        {tone !== 'ok' && <span className="ss-tag shrink-0">{label}</span>}
        {desc && (
          <span
            className={`ss-desc min-w-0 text-xs ${context(s) ? 'text-ink-3' : 'text-ink-2'}`}
            title={desc}
          >
            {desc}
          </span>
        )}
        <span className="flex-1" />
        {actionsButton(s)}
      </div>
    );
  };

  /** The skills under a package, one level deeper each time a nested package is open. */
  const nestedRows = (list: Skill[], nest: Nest, depth: number): React.ReactNode[] =>
    list.map((s) => {
      const kids = nest.children.get(s.flatName);
      const pkg = pkgOf(s, kids);
      // A row and its open package share one item, so the parent's spine runs past the package to the next row.
      return (
        <div key={s.flatName} className="ss-pi">
          {nestedRow(s, depth, pkg)}
          {pkg && (
            <Reveal open={pkg.open}>
              {pkg.open ? (
                <div
                  id={`nest-${s.flatName}`}
                  role="group"
                  aria-label={s.name}
                  className="ss-pk"
                  style={
                    {
                      '--guide': `${20 + depth * 24}px`,
                      '--elbow': `${30 + depth * 24}px`,
                    } as React.CSSProperties
                  }
                >
                  {nestedRows(kids!, nest, depth + 1)}
                </div>
              ) : null}
            </Reveal>
          )}
        </div>
      );
    });

  /** A top-level row, then its package's skills while it is open. */
  const nestRows = (list: Skill[], nest: Nest | undefined): React.ReactNode[] =>
    list.flatMap((s) => {
      const kids = nest?.children.get(s.flatName);
      const pkg = pkgOf(s, kids);
      const { sub, desc } = secondLine(s);
      return [
        itemRow(s, pkg),
        ...(pkg
          ? [
              <Reveal
                key={`nest-${s.flatName}`}
                open={pkg.open}
                className={`ss-pk-top ${sub || desc ? 'two' : ''}`}
              >
                {pkg.open ? (
                  <div id={`nest-${s.flatName}`} role="group" aria-label={s.name} className="ss-pk">
                    {nestedRows(kids!, nest!, 0)}
                  </div>
                ) : null}
              </Reveal>,
            ]
          : []),
      ];
    });

  const card = (s: Skill) => {
    const { synced, reachable, tone, label } = rowInfo(s);
    drawn.add(resourceId(s));
    return (
      <div
        key={resourceId(s)}
        className={`ss-tile cursor-pointer ${selected.has(resourceId(s)) ? 'sel' : ''}`}
        onClick={(e) => openRow(e, s)}
        onContextMenu={(e) => openItemMenu(e, s)}
      >
        <div className="hd flex items-center gap-2.5">
          <span className="ss-first !gap-2.5">
            {selectBox(s)}
            <Link
              to={resourceHref(s)}
              className={`nm flex-1 min-w-0 break-words hover:underline ${s.disabled ? 'text-ink-3' : ''}`}
            >
              {s.name}
            </Link>
          </span>
          {actionsButton(s)}
        </div>
        <span dir="auto" className="ds text-[13px] text-ink-2 rtl:text-right">
          {group === 'source'
            ? parentPath(s, true)
            : group === 'folder'
              ? sourceName(s)
              : parentPath(s) || sourceName(s)}
        </span>
        <div className="ft">
          <span className="flex items-center gap-2">
            <TargetStack names={synced} reachable={reachable} max={3} />
            {s.manualOnly && (
              <span
                className="ss-tag shrink-0"
                title={t('frontmatterEditor.field.disableModelInvocation.hint')}
              >
                manual only
              </span>
            )}
            {dupTag(s)}
            {editedTag(s)}
            {versionTag(s)}
            {branchTag(s)}
          </span>
          {status$(tone, label)}
        </div>
      </div>
    );
  };

  /* -- Content -- */

  const treeItemTotal = treeRows.filter((r) => r.type === 'item').length;
  // List view pages top-level rows; a collapsed group's rows neither page nor count as shown.
  const listGroups =
    view !== 'list' ? [] : group === 'source' ? groups : group === 'folder' ? folderGroups : [];
  const groupHidden = (g: { key: string }) =>
    collapsed.has(groupKey(group === 'folder' ? folderKey(g.key) : g.key));
  const roots = (key: string) => nests.get(key)?.roots ?? [];
  const total =
    view === 'tree'
      ? treeItemTotal
      : view !== 'list'
        ? filtered.length
        : group === 'none'
          ? roots('').length
          : listGroups.filter((g) => !groupHidden(g)).reduce((n, g) => n + roots(g.key).length, 0);
  const shown = Math.min(limit, total);
  let content: React.ReactNode;

  if (filtered.length === 0 && shownLinks.length === 0) {
    content =
      items.length === 0 ? (
        <EmptyState
          picture={<InstallPicture kind={isAgent ? 'agents' : 'skills'} />}
          title={t(isAgent ? 'resources.agents.empty.title' : 'resources.skills.empty.title')}
          pictureText={t(
            isAgent ? 'resources.agents.empty.description' : 'resources.skills.empty.description',
          )}
          action={
            <Button variant="primary" onClick={() => setInstall('url')}>
              <Download size={15} />
              {t('resources.install')}
            </Button>
          }
        />
      ) : (
        <EmptyState
          icon={Search}
          title={t('resources.noMatches.title')}
          description={t('resources.noMatches.description')}
          action={
            <Button variant="secondary" size="sm" onClick={clearFilters}>
              {t('resources.clearFilters')}
            </Button>
          }
        />
      );
  } else if (view === 'cards') {
    // Pages the tiles; each head still selects and counts its whole group, as in the list.
    const tiles = <G extends { key: string; items: Skill[] }>(
      list: G[],
      head: (g: G) => React.ReactNode,
    ) => {
      const byKey = new Map(list.map((g) => [g.key, g]));
      return (
        <div className="flex flex-col gap-6">
          {limitGroups(list, limit).map((p) => (
            <div key={p.key}>
              {head(byKey.get(p.key)!)}
              <div className="ss-tiles mt-3">{p.items.map(card)}</div>
            </div>
          ))}
        </div>
      );
    };
    content =
      group === 'source' ? (
        tiles(groups, (g) => groupHead(g, true))
      ) : group === 'folder' ? (
        tiles(folderGroups, (g) => folderHead(g, true))
      ) : (
        <>
          {groups.filter((g) => g.link && g.items.length === 0).map((g) => groupHead(g, true))}
          <div className="ss-tiles">{filtered.slice(0, limit).map(card)}</div>
        </>
      );
  } else if (view === 'tree') {
    const subject = paneSubject;
    // What the tree pane's Move button does for the selection; none when it cannot move.
    const picked = moveSkills(
      subject.type === 'skill' ? [subject.skill] : subject.type === 'multi' ? subject.skills : [],
    );
    const paneMove = isAgent
      ? undefined
      : subject.type === 'folder'
        ? canMoveFolder(subject.node.path, subject.node, protectedRoots)
          ? { label: t('move.menu.folder'), run: () => setMoving({ folder: subject.node.path }) }
          : undefined
        : picked
          ? { label: t('move.menu.skill'), run: () => setMoving(picked) }
          : undefined;
    const link = subject.type === 'folder' && !isAgent ? subject.node.link : undefined;
    const repoRoot =
      subject.type === 'folder' && !isAgent && !link && isRepoRoot(subject.node)
        ? subject.node.path
        : null;
    content = (
      <TreeSplit
        tree={
          <SkillTree
            rows={shownTreeRows}
            selected={treeSel}
            kind={kind}
            label={t(isAgent ? 'layout.nav.agents' : 'layout.nav.skills')}
            onSelect={selectNode}
            onToggleFolder={toggleCollapsed}
            onOpen={(s) => navigate(resourceHref(s))}
            renderUnlink={unlinkButton}
            onContextMenu={
              isAgent
                ? undefined
                : (e, row) => {
                    if (row.type === 'item') openItemMenu(e, row.skill);
                    else if (row.repo && !row.node.link) openGroupMenu(e, row.node.path);
                    else if (canMoveFolder(row.node.path, row.node, protectedRoots))
                      openFolderMenu(e, row.node.path);
                  }
            }
          />
        }
        pane={
          <TreeDetailPane
            kind={kind}
            subject={subject}
            busy={toggleMany.isPending || toggleOne.isPending}
            onToggleAll={(list, enable) =>
              toggleMany.mutate({ kind, names: list.map(resourceId), enable })
            }
            onToggleOne={(s) => toggleOne.mutate({ s, disable: !s.disabled })}
            onUninstall={() => setUninstalling(treeSkills.filter(canUninstall))}
            move={paneMove}
            syncedTo={subject.type === 'skill' && syncedCell(subject.skill)}
            repoActions={
              (repoRoot || link) && (
                <>
                  {repoRoot && (
                    <Button
                      variant="secondary"
                      size="sm"
                      loading={updating === repoRoot}
                      disabled={updating !== null}
                      onClick={() => update(repoRoot)}
                    >
                      <RefreshCw size={14} />
                      {t('resources.repo.update')}
                    </Button>
                  )}
                  {link ? (
                    <Button variant="secondary" size="sm" onClick={() => setUnlinking(link)}>
                      <Unlink2 size={14} />
                      {t('sourceLinks.unlink')}
                    </Button>
                  ) : (
                    <Button
                      variant="secondary"
                      size="sm"
                      onClick={() => setUninstalling(items.filter((s) => repoOf(s) === repoRoot))}
                    >
                      <Trash2 size={14} />
                      {t('resources.contextMenu.uninstallRepo')}
                    </Button>
                  )}
                </>
              )
            }
          />
        }
      />
    );
  } else {
    const header = (
      <div className="ss-lh">
        <Checkbox
          hideLabel
          label={t('resources.select.selectAll')}
          checked={allSelected}
          indeterminate={someSelected}
          onChange={selectAll}
        />
        {isGlob ? (
          <span className="flex-1 flex items-center gap-3 text-[13px] text-ink-2 normal-case tracking-normal">
            <span>
              {t('resources.glob.match', { count: filtered.length, total: items.length })}{' '}
              <span className="font-mono">{query}</span>
            </span>
            <button
              type="button"
              className="font-semibold text-ink hover:underline cursor-pointer"
              onClick={() => selectAll(true)}
            >
              {t('resources.glob.selectAll', { count: filtered.length })}
            </button>
          </span>
        ) : (
          <span className="flex-1">{t('resources.col.name')}</span>
        )}
        {showSource && <span className="w-[150px]">{t('resources.col.source')}</span>}
        <span className="hidden shrink-0 @md:block" style={targetsCol}>
          {t('resources.col.targets')}
        </span>
        <span className="hidden w-[120px] @md:block">{t('resources.col.status')}</span>
        <span className="hidden w-[30px] @md:block" />
      </div>
    );
    let body: React.ReactNode;
    // Pages each group's top-level rows; the head still counts every skill in the group.
    const paged = <G extends { key: string; items: Skill[] }>(
      list: G[],
      head: (g: G) => React.ReactNode,
    ) => {
      const byKey = new Map(list.map((g) => [g.key, g]));
      return limitGroups(
        list.map((g) => ({ ...g, items: roots(g.key) })),
        limit,
        groupHidden,
      ).map((p) => [
        head(byKey.get(p.key)!),
        <Reveal key={`rows:${p.key}`} open={!groupHidden(p)} className="ss-rv">
          {groupHidden(p) ? null : nestRows(p.items, nests.get(p.key))}
        </Reveal>,
      ]);
    };
    if (group === 'source') {
      body = paged(groups, (g) => groupHead(g, false));
    } else if (group === 'folder') {
      body = paged(folderGroups, (g) => folderHead(g, false));
    } else {
      body = (
        <>
          {groups.filter((g) => g.link && g.items.length === 0).map((g) => groupHead(g, false))}
          {nestRows(roots('').slice(0, limit), nests.get(''))}
        </>
      );
    }
    content = (
      <div ref={listRef} className="ss-list stick @container">
        {header}
        {body}
      </div>
    );
  }

  // The tree view acts on its own selection through the detail pane, not the bulk toolbar.
  const count = view === 'tree' ? 0 : selectedItems.length;
  const hiddenCount = selectedItems.filter((s) => !drawn.has(resourceId(s))).length;

  return (
    <div className={`ss-wrap animate-page-in ${tab === 'installed' && count > 0 ? 'pb-16' : ''}`}>
      <PageHeader
        className="!mb-0"
        title={t(isAgent ? 'layout.nav.agents' : 'layout.nav.skills')}
        subtitle={
          isAgent
            ? t('resources.agents.subtitle')
            : t('resources.skills.subtitle', { count: items.length })
        }
        actions={
          tab === 'installed' && (
            <>
              <Button variant="secondary" onClick={() => setSyncOpen(true)}>
                <RefreshCw size={15} />
                {t(`syncPreview.title.${kind}`)}
                {syncPending && (
                  <span
                    className="size-1.5 rounded-full bg-warn"
                    role="img"
                    aria-label={t('plugins.pending')}
                  />
                )}
              </Button>
              {!isAgent && (
                <Link to="/hubs" className="ss-btn">
                  {t('hubs.title')}
                </Link>
              )}
              <span className="ss-btnpair">
                <Button variant="primary" onClick={() => setInstall('url')}>
                  <Download size={15} />
                  {t('resources.install')}
                </Button>
                {!isAgent && (
                  <Button
                    variant="primary"
                    aria-label={t('resources.moreWays')}
                    aria-haspopup="menu"
                    onClick={(e) => setMenu({ mode: 'add', point: menuPoint(e, 'end') })}
                  >
                    <ChevronDown size={15} />
                  </Button>
                )}
              </span>
            </>
          )
        }
      />

      <Tabs
        className="overflow-x-auto overflow-y-hidden"
        aria-label={t(isAgent ? 'layout.nav.agents' : 'layout.nav.skills')}
      >
        {(
          [
            ['installed', '', t('resources.tab.installed'), items.length],
            ['updates', '?tab=updates', t('resources.tab.updates'), updateCount],
            ['trash', '?tab=trash', t('trash.title'), trashCount],
          ] as const
        ).map(([key, query, label, n]) => (
          <TabLink
            key={key}
            to={`${isAgent ? '/agents' : '/skills'}${query}`}
            on={tab === key}
            count={key === 'installed' || n > 0 ? n : undefined}
          >
            {label}
          </TabLink>
        ))}
      </Tabs>

      {tab === 'installed' ? (
        <>
          {agentSupport &&
            items.length > 0 &&
            agentSupport.supported.length > 0 &&
            agentSupport.supported.length < agentSupport.total && (
              <div className="ss-note inf">
                <Info size={16} />
                <div className="flex-1">
                  <b>
                    {t(plural('resources.agents.supportTitle', agentSupport.supported.length), {
                      count: agentSupport.supported.length,
                      total: agentSupport.total,
                    })}
                  </b>{' '}
                  {agentSupport.supported.join(', ')}. {t('resources.agents.supportRest')}
                </div>
              </div>
            )}

          {duplicates.length > 0 && (
            <section className="ss-list">
              <div className="ss-r !min-h-0 bg-warn-bg text-[13px]">
                <TriangleAlert size={16} className="shrink-0 text-warn" />
                <span className="flex-1 break-words">
                  {t(plural('duplicates.notice', duplicates.length), {
                    count: duplicates.length,
                  })}
                </span>
                <Button variant="secondary" size="sm" onClick={() => setDedupe(true)}>
                  {t('duplicates.choose')}
                </Button>
              </div>
            </section>
          )}

          {/* Pulled up so the controls sit 16px under the tabs; the marker stays one flex gap above the bar, as before. */}
          <div ref={sentinel} aria-hidden className="-mt-[52px] h-0" />
          {/* Every control sizes to its label: fixed widths truncated the longer values
              ("xcode-claude", "Disabled") and pushed the row past the container. */}
          <div ref={bar} className={`ss-stickbar ${stuck ? 'stuck' : ''}`}>
            <div className="flex flex-wrap items-center gap-2">
              {stuck && (
                <b className="shrink-0 mr-2 text-[15px] animate-fade-in">
                  {t(isAgent ? 'layout.nav.agents' : 'layout.nav.skills')}{' '}
                  <span className="text-[12px] font-medium text-ink-3">{items.length}</span>
                </b>
              )}
              <label className="ss-inp w-[200px] shrink-0">
                <Search size={15} className="shrink-0 text-ink-3" />
                <input
                  type="text"
                  value={search}
                  onChange={(e) => {
                    setSearch(e.target.value);
                    setLimit(STEP);
                  }}
                  placeholder={t(isAgent ? 'resources.search.agents' : 'resources.search.skills')}
                  aria-label={t(isAgent ? 'resources.search.agents' : 'resources.search.skills')}
                />
                {search ? (
                  <button
                    type="button"
                    className="ss-ib !w-6 !h-6 -mr-1.5 shrink-0"
                    aria-label={t('resources.search.clear')}
                    onClick={(e) => {
                      setSearch('');
                      setLimit(STEP);
                      e.currentTarget.closest('label')?.querySelector('input')?.focus();
                    }}
                  >
                    <X size={14} />
                  </button>
                ) : (
                  <span className="k">/</span>
                )}
              </label>
              {query && (
                <span className="shrink-0 text-[13px] text-ink-3">
                  {filtered.length} / {countLabel(t, kind, items.length)}
                </span>
              )}
              <Select
                className="shrink-0 ml-2"
                prefix={t('resources.toolbar.source')}
                chip={chipOf('resources.toolbar.source')}
                value={source}
                onChange={(v) => resetting(setSource)(v as SourceFilter)}
                options={(['all', ...SOURCE_ORDER] as SourceFilter[]).map((v) => ({
                  value: v,
                  label: SOURCE_LABEL[v],
                }))}
              />
              <Select
                className="shrink-0"
                prefix={t('resources.toolbar.status')}
                chip={chipOf('resources.toolbar.status')}
                value={status}
                onChange={(v) => resetting(setStatus)(v as StatusFilter)}
                options={(['all', 'enabled', 'disabled'] as StatusFilter[]).map((v) => ({
                  value: v,
                  label: t(`resources.status.${v}`),
                }))}
              />
              {targetIndex.size > 1 && (
                <Select
                  className="shrink-0"
                  prefix={t('resources.toolbar.target')}
                  chip={chipOf('resources.toolbar.target')}
                  value={activeTarget}
                  onChange={resetting(setTarget)}
                  options={[{ value: 'all', label: 'All' }, ...targetOptions]}
                />
              )}
              {folderIndex.size > 1 && (
                <Select
                  className="shrink-0"
                  prefix={t('resources.toolbar.folder')}
                  chip={chipOf('resources.toolbar.folder')}
                  // Folder values carry a '/' prefix: '' (the root) and a folder named "all" stay distinct from All.
                  value={activeFolder === null ? 'all' : `/${activeFolder}`}
                  onChange={(v) => resetting(setFolder)(v === 'all' ? null : v.slice(1))}
                  options={[
                    { value: 'all', label: 'All' },
                    ...[...folderIndex]
                      .sort((a, b) => folderSpelling(a[0]).localeCompare(folderSpelling(b[0])))
                      .map(([key, n]) => ({
                        value: `/${key}`,
                        label: `${folderName(key)} (${n})`,
                      })),
                  ]}
                />
              )}
              <span className="flex-1" />
              {((view === 'tree' && tree.children.size > 0) ||
                (view === 'list' && (group !== 'none' || listPackages.length > 0))) &&
                (() => {
                  // One button: collapses everything once all is open, otherwise opens everything.
                  const listKeys =
                    group === 'source'
                      ? groups.map((g) => groupKey(g.key))
                      : group === 'folder'
                        ? folderGroups.map((g) => groupKey(folderKey(g.key)))
                        : [];
                  const paths = view === 'tree' ? folderPaths(tree) : listKeys;
                  // Packages record open keys, the opposite of groups and folders; while filtering they open on their own.
                  const packagesOpen = packageNames.every((n) =>
                    filtering ? !shutNames.has(n) : collapsed.has(openKey(n)),
                  );
                  const allOpen = !paths.some((p) => collapsed.has(p)) && packagesOpen;
                  const label = t(
                    allOpen ? 'resources.folder.collapseAll' : 'resources.folder.expandAll',
                  );
                  return (
                    <button
                      type="button"
                      className="ss-ib !w-[34px] !h-[34px] shrink-0"
                      title={label}
                      aria-label={label}
                      // The set also holds the other view's keys; leave those as they are.
                      onClick={() => {
                        const packages = filtering ? [] : listPackages;
                        const rest = [...collapsed].filter(
                          (k) => !paths.includes(k) && !packages.includes(k),
                        );
                        updateCollapsed(new Set([...rest, ...(allOpen ? paths : packages)]));
                        if (filtering)
                          setShut({
                            filter: filterKey,
                            names: new Set(allOpen ? packageNames : []),
                          });
                      }}
                    >
                      {allOpen ? <ChevronsDownUp size={16} /> : <ChevronsUpDown size={16} />}
                    </button>
                  );
                })()}
              <ArrangeMenu
                group={
                  view === 'tree'
                    ? undefined
                    : {
                        label: t('resources.toolbar.group'),
                        value: group,
                        onChange: (v) => setGroup(v as GroupBy),
                        options: [
                          { value: 'source', label: t('resources.group.source') },
                          { value: 'folder', label: t('resources.group.folder') },
                          { value: 'none', label: t('resources.group.none') },
                        ],
                      }
                }
                sort={{
                  label: t('resources.toolbar.sort'),
                  value: sort,
                  onChange: (v) => setSort(v as SortType),
                  options: [
                    { value: 'name-asc', label: t('resources.sort.nameAsc') },
                    { value: 'name-desc', label: t('resources.sort.nameDesc') },
                    { value: 'newest', label: t('resources.sort.newestFirst') },
                    { value: 'oldest', label: t('resources.sort.oldestFirst') },
                  ],
                }}
                display={
                  view !== 'list'
                    ? undefined
                    : {
                        label: t('resources.display'),
                        options: [
                          {
                            label: t('resources.display.descriptions'),
                            checked: showDesc,
                            onChange: toggleDesc,
                          },
                        ],
                      }
                }
              />
              <SegmentedControl
                className="ic !flex-nowrap shrink-0"
                value={view}
                onChange={changeView}
                options={[
                  { value: 'list', label: <List size={15} />, title: t('resources.view.list') },
                  {
                    value: 'cards',
                    label: <LayoutGrid size={15} />,
                    title: t('resources.view.cards'),
                  },
                  {
                    value: 'tree',
                    label: <FolderTree size={15} />,
                    title: t('resources.view.tree'),
                  },
                ]}
              />
              {stuck && (
                <Button
                  variant="primary"
                  size="sm"
                  className="animate-fade-in"
                  onClick={() => setInstall('url')}
                >
                  <Download size={14} />
                  {t('resources.install')}
                </Button>
              )}
            </div>
          </div>

          <div className="-mt-6" style={{ '--stick': `${barHeight}px` } as React.CSSProperties}>
            {content}
            {total > 0 && (
              <div className="flex items-center justify-between mt-3">
                <span className="text-[13px] text-ink-3">
                  {t('resources.shown', { shown, total })}
                </span>
                {shown < total && (
                  <Button variant="ghost" size="sm" onClick={() => setLimit((l) => l + STEP)}>
                    {t('resources.showMore')}
                  </Button>
                )}
              </div>
            )}
          </div>

          {count > 0 && (
            <div
              ref={bulkGhost}
              className="ss-bulk"
              role="toolbar"
              aria-label={t('resources.select.count', { count })}
            >
              <b>{t('resources.select.count', { count })}</b>
              {hiddenCount > 0 && (
                <span className="text-ink-3">
                  {t('resources.select.hidden', { count: hiddenCount })}
                </span>
              )}
              <span className="dv" />
              <Button
                variant="secondary"
                size="sm"
                disabled={toggleMany.isPending}
                onClick={() =>
                  toggleMany.mutate({
                    kind,
                    names: selectedItems.map(resourceId),
                    enable: true,
                  })
                }
              >
                <CircleCheck size={15} />
                {t('resources.batchToggle.enable')}
              </Button>
              <Button
                variant="secondary"
                size="sm"
                disabled={toggleMany.isPending}
                onClick={() => setConfirmDisable(selectedItems.map(resourceId))}
              >
                <Power size={15} />
                {t('resources.batchToggle.disable')}
              </Button>
              {!isAgent && (
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={(e) => {
                    const r = e.currentTarget.getBoundingClientRect();
                    setTargets({
                      pool: selectedItems,
                      name: countLabel(t, kind, selectedItems.length),
                      at: { left: r.left, right: r.right, top: r.top, bottom: r.bottom },
                    });
                  }}
                >
                  <Target size={15} />
                  {t('resources.setTargets')}
                </Button>
              )}
              {!isAgent && (
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={!selectedItems.some(canMove)}
                  onClick={() => setMoving(moveSkills(selectedItems))}
                >
                  <FolderInput size={15} />
                  {t('move.menu.skill')}
                </Button>
              )}
              <Button
                variant="secondary"
                size="sm"
                disabled={!selectedItems.some(canUninstall)}
                onClick={() => setUninstalling(selectedItems.filter(canUninstall))}
              >
                <Trash2 size={15} />
                {t('resources.contextMenu.uninstall')}
              </Button>
              <span className="dv" />
              <button
                type="button"
                className="ss-ib"
                aria-label={t('resources.select.clear')}
                onClick={() => setSelected(new Set())}
              >
                <X size={16} />
              </button>
            </div>
          )}

          {shownMenu?.mode === 'item' && (
            <SkillContextMenu
              open={menu?.mode === 'item'}
              anchorPoint={shownMenu.point}
              onClose={() => setMenu(null)}
              items={[
                ...(!isAgent
                  ? [
                      {
                        key: 'targets',
                        label: t('resources.setTargets'),
                        icon: <Target size={14} />,
                        onSelect: () =>
                          openTargets([shownMenu.skill], shownMenu.skill.name, shownMenu.point),
                      },
                    ]
                  : []),
                {
                  key: 'detail',
                  label: t('resources.contextMenu.viewDetail'),
                  icon: <ExternalLink size={14} />,
                  onSelect: () => navigate(resourceHref(shownMenu.skill)),
                },
                {
                  key: 'toggle',
                  label: t(
                    shownMenu.skill.disabled
                      ? 'resources.contextMenu.enable'
                      : 'resources.contextMenu.disable',
                  ),
                  icon: shownMenu.skill.disabled ? <CircleCheck size={14} /> : <Power size={14} />,
                  onSelect: () =>
                    toggleOne.mutate({ s: shownMenu.skill, disable: !shownMenu.skill.disabled }),
                },
                ...(!isAgent && canMove(shownMenu.skill)
                  ? [
                      {
                        key: 'move',
                        label: t('move.menu.skill'),
                        icon: <FolderInput size={14} />,
                        onSelect: () => setMoving({ skills: [shownMenu.skill] }),
                      },
                    ]
                  : []),
                ...(canUninstall(shownMenu.skill)
                  ? [
                      {
                        key: 'uninstall',
                        label: t(
                          shownMenu.skill.isInRepo && !sourceLinkOf(shownMenu.skill)
                            ? 'resources.contextMenu.uninstallRepo'
                            : 'resources.contextMenu.uninstall',
                        ),
                        icon: <Trash2 size={14} />,
                        danger: true,
                        onSelect: () => setUninstalling([shownMenu.skill]),
                      },
                    ]
                  : []),
              ]}
            />
          )}
          {shownTargets && (
            <TargetPanel
              open={targets !== null}
              onClose={() => setTargets(null)}
              anchor={shownTargets.at}
              name={shownTargets.name}
              pool={shownTargets.pool}
            />
          )}
          {shownMenu?.mode === 'add' && (
            <SkillContextMenu
              open={menu?.mode === 'add'}
              anchorPoint={shownMenu.point}
              align="end"
              onClose={() => setMenu(null)}
              items={[
                {
                  key: 'install',
                  label: t('resources.add.install'),
                  description: t('resources.add.installHint'),
                  icon: <Download size={14} />,
                  onSelect: () => setInstall('url'),
                },
                {
                  key: 'new',
                  label: t('resources.newSkill'),
                  description: t('resources.add.newHint'),
                  icon: <Plus size={14} />,
                  onSelect: () => navigate('/skills/new'),
                },
                {
                  key: 'link',
                  label: t('sourceLinks.title'),
                  description: t('resources.add.linkHint'),
                  icon: <Link2 size={14} />,
                  onSelect: () => setLinkOpen(true),
                },
              ]}
            />
          )}

          {shownMenu?.mode === 'moveFolder' && (
            <SkillContextMenu
              open={menu?.mode === 'moveFolder'}
              anchorPoint={shownMenu.point}
              onClose={() => setMenu(null)}
              items={[
                {
                  key: 'move-folder',
                  label: t('move.menu.folder'),
                  icon: <FolderInput size={14} />,
                  onSelect: () => setMoving({ folder: shownMenu.path }),
                },
              ]}
            />
          )}
          {shownMenu?.mode === 'repo' && (
            <SkillContextMenu
              open={menu?.mode === 'repo'}
              anchorPoint={shownMenu.point}
              onClose={() => setMenu(null)}
              items={[
                {
                  key: 'update-repo',
                  label: t('resources.repo.update'),
                  icon: <RefreshCw size={14} />,
                  onSelect: () => {
                    if (updating === null) void update(shownMenu.repo);
                  },
                },
                {
                  key: 'uninstall-repo',
                  label: t('resources.contextMenu.uninstallRepo'),
                  icon: <Trash2 size={14} />,
                  danger: true,
                  onSelect: () =>
                    setUninstalling(items.filter((s) => repoOf(s) === shownMenu.repo)),
                },
              ]}
            />
          )}

          {dedupeOpen && (
            <DuplicatesDialog
              sets={duplicates}
              busy={toggleMany.isPending}
              onDisable={(names) =>
                toggleMany.mutate(
                  { kind, names, enable: false },
                  // A partial failure keeps the picks open for another try.
                  { onSuccess: (res) => res.summary.failed === 0 && setDedupe(false) },
                )
              }
              onClose={() => setDedupe(false)}
            />
          )}

          <ConfirmDialog
            open={!!confirmDisable}
            title={t(plural('resources.batchToggle.confirmTitle', confirmDisable?.length), {
              count: confirmDisable?.length ?? 0,
            })}
            confirmText={t('resources.batchToggle.confirmButton', {
              count: confirmDisable?.length ?? 0,
            })}
            variant="danger"
            loading={toggleMany.isPending}
            onConfirm={() => {
              if (confirmDisable) toggleMany.mutate({ kind, names: confirmDisable, enable: false });
              setConfirmDisable(null);
            }}
            onCancel={() => setConfirmDisable(null)}
            message={t('resources.batchToggle.confirmMessage')}
          />

          {moving && (
            <MoveDialog
              skills={moving.skills}
              folder={moving.folder}
              skipped={moving.skipped}
              all={items}
              onMoved={() => {
                setSelected(new Set());
                setTreeSel(new Set());
              }}
              onClose={() => setMoving(null)}
            />
          )}
          {uninstalling && (
            <UninstallDialog
              kind={kind}
              selection={uninstalling}
              all={items}
              onClose={(removed) => {
                if (removed) {
                  setSelected(new Set());
                  setTreeSel(new Set());
                }
                setUninstalling(null);
              }}
            />
          )}
        </>
      ) : tab === 'updates' ? (
        <UpdatePage kind={kind} />
      ) : (
        <TrashPage kind={kind} />
      )}
      <SyncPreviewModal open={syncOpen} onClose={() => setSyncOpen(false)} kind={kind} />
      {installTab && (
        <InstallDialog
          kind={kind}
          initialTab={installTab === 'url' ? 'url' : 'search'}
          initialSource={params.get('source') ?? undefined}
          onClose={() => setInstall(null)}
        />
      )}
      {!isAgent && linkOpen && <LinkFolderDialog onClose={() => setLinkOpen(false)} />}
      {!isAgent && unlinking && (
        <UnlinkFolderDialog
          link={unlinking}
          skills={items.filter((s) => s.linkName === unlinking.name)}
          onClose={() => setUnlinking(null)}
        />
      )}
    </div>
  );
}
