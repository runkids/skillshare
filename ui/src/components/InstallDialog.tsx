import { useEffect, useId, useMemo, useState, type ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowLeft,
  Check,
  CircleX,
  Download,
  ExternalLink,
  GitBranch,
  Github,
  Info,
  KeyRound,
  Library,
  Link as LinkIcon,
  Puzzle,
  Search,
  Settings2,
  ShieldCheck,
  Star,
  X,
} from 'lucide-react';
import {
  api,
  ApiError,
  isConnectionLost,
  type BatchInstallResult,
  type DiscoverResult,
  type DiscoveredSkill,
  type HubSavedEntry,
  type SearchResult,
} from '../api/client';
import { clearAuditCache } from '../lib/auditCache';
import { explainInstallStop, joinItemErrors } from '../lib/batchStop';
import { isAuditBlock, parseFindings, thresholdOf, type Finding } from '../lib/auditMessage';
import { parseSkillMarkdown } from '../lib/frontmatter';
import { commandCLI, requestFailure } from '../lib/cliCommand';
import { hubEntryRequest, parseSkillsAddCommand, requestedSkills } from '../lib/skillsAddCommand';
import Switch from './Switch';
import TrackScene from './TrackScene';
import CodeView from './CodeView';
import MarkdownView, { ViewToggle } from './MarkdownView';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { existingFolders, linkPrefix, skillNameFromSource } from '../lib/moveFolders';
import { formatSkillDisplayName } from '../lib/resourceNames';
import { useI18n, useT } from '../i18n';
import Button from './Button';
import CLIPicture from './CLIPicture';
import CLIIcon from './CLIIcon';
import ConfigInstallPanel from './ConfigInstallPanel';
import { Checkbox } from './Checkbox';
import { useDraftClose } from '../hooks/useDraftClose';
import DialogShell from './DialogShell';
import EmptyState from './EmptyState';
import { useInstallAuditViews, type BlockedInstall } from './useInstallAuditViews';
import FolderPicker from './FolderPicker';
import SourceSuggestInput from './SourceSuggestInput';
import { sourceRepo } from '../lib/sourceRepo';
import { sourceKey, sourceSuggestions } from '../lib/sourceSuggestions';
import { useNewFolderStep } from './useNewFolderStep';
import { Select } from './Select';
import Reveal from './Reveal';
import Spinner from './Spinner';
import { useToast } from './Toast';
import { useSkillsQuery } from '../hooks/useSharedQueries';
import { useSlow } from '../hooks/useSlow';
import { invalidate } from '../lib/queryEvents';
import Tabs, { TabButton } from './Tabs';

type Kind = 'skill' | 'agent';
type Tab = 'search' | 'url';
type View = 'preview' | 'kind' | 'blocked' | 'warnings' | 'folder';
type InstallOpts = Parameters<typeof api.install>[0];
type BatchOpts = Parameters<typeof api.installBatch>[0];
type Blocked = BlockedInstall & { retry: InstallOpts | BatchOpts };
type KindChoice = {
  source: string;
  skills: number;
  agents: number;
  onContinue: (kind: Kind) => void;
};

const GITHUB = 'github';
const COMMUNITY_HUB: HubSavedEntry = {
  label: 'Skillshare Hub',
  url: 'https://raw.githubusercontent.com/runkids/skillshare-hub/main/skillshare-hub.json',
  builtIn: true,
};
const STEP = 10;
/** Past this many found items, a filter box shows. */
const FOUND_PREVIEW = 5;
/** How long a download runs before the dialog says that it may take a while. */
const SLOW_AFTER = 4000;
/** Backend error code for a mixed-track-repo ambiguity (see internal/server/handler_install.go). */
const TRACK_KIND_AMBIGUOUS = 'install.track_kind_ambiguous';
/** Backend error code for tracking a part of a repo its sparse tracked checkout lacks (#1262). */
const TRACKED_PART_MISSING = 'install.tracked_part_missing';
const WIDTH: Record<Tab | View, string> = {
  search: '!max-w-[700px]',
  url: '!max-w-[700px]',
  preview: '!max-w-[640px]',
  blocked: '!max-w-[860px]',
  warnings: '!max-w-[860px]',
  kind: '!max-w-[460px]',
  folder: '!max-w-[560px]',
};

function isGitSource(s: string) {
  const v = s.trim();
  if (/^https?:\/\/[^#?]+\.(?:zip|tar|tar\.gz|tgz)(?:[?#]|$)/i.test(v)) return false;
  if (!v || /^[/~.]/.test(v) || /^[a-zA-Z]:\\/.test(v)) return false;
  return v.includes('/') || v.startsWith('git@') || v.includes('://');
}

const sameURL = (a: string, b: string) =>
  a.trim().replace(/\/+$/, '') === b.trim().replace(/\/+$/, '');

// The sources a skill found in `source` may be recorded under: the server joins
// with "/", "//" (SSH, file://) or ".git/" (GitLab, Bitbucket), and joined
// every non-SSH source with "/" before #859.
function discoveredSources(source: string, path: string): string[] {
  if (/^https:\/\/[^#?]+\.(?:zip|tar|tar\.gz|tgz)(?:[?#]|$)/i.test(source)) {
    const [base, fragment = ''] = source.split('#');
    const selected = new URLSearchParams(fragment).get('skill');
    const member =
      path === '.'
        ? selected || '.'
        : [selected === '.' ? '' : selected, path].filter(Boolean).join('/');
    // Match Go's url.QueryEscape, including punctuation encodeURIComponent keeps.
    const selector =
      member &&
      encodeURIComponent(member)
        .replace(/[!'()*]/g, (ch) => `%${ch.charCodeAt(0).toString(16).toUpperCase()}`)
        .replace(/%20/g, '+');
    return [selector ? `${base}#skill=${selector}` : base];
  }
  if (path === '.') return [source];
  const repo = source.trim().replace(/\/+$/, '');
  return [`${repo}/${path}`, `${repo}//${path}`, `${repo}.git/${path}`];
}

function mergeHubs(hubs: HubSavedEntry[]): HubSavedEntry[] {
  return [
    COMMUNITY_HUB,
    ...hubs
      .filter((h) => !sameURL(h.url, COMMUNITY_HUB.url))
      .map((h) => ({ label: h.label, url: h.url })),
  ];
}

function readCount(params: Record<string, unknown> | undefined, key: string): number {
  const raw = params?.[key];
  const n = typeof raw === 'number' ? raw : typeof raw === 'string' ? parseInt(raw, 10) : 0;
  return Number.isFinite(n) && n > 0 ? n : 0;
}

export default function InstallDialog({
  kind,
  initialTab,
  initialSource,
  initialSkill,
  onClose,
}: {
  kind: Kind;
  initialTab: Tab;
  initialSource?: string;
  /** The one skill of `initialSource` a hub entry stands for. */
  initialSkill?: string;
  onClose: () => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const isAgent = kind === 'agent';
  const ids = useId();
  // Search finds SKILL.md files only, so the agents page installs from a URL.
  const [tab, setTab] = useState<Tab>(isAgent ? 'url' : initialTab);
  const [view, setView] = useState<View | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  const [query, setQuery] = useState('');
  const [pickedIn, setPickedIn] = useState<string | null>(null);
  const [results, setResults] = useState<SearchResult[] | null>(null);
  const [searchError, setSearchError] = useState<string | null>(null);
  const [tag, setTag] = useState<string | null>(null);
  const [shown, setShown] = useState(STEP);
  // The end of the shown results; scrolling it into view shows the next batch.
  const [moreMark, setMoreMark] = useState<HTMLDivElement | null>(null);
  const [previewing, setPreviewing] = useState<SearchResult | null>(null);
  const [rawPreview, setRawPreview] = useState(false);

  useEffect(() => {
    if (!moreMark || typeof IntersectionObserver === 'undefined') return;
    // A new observer reports at once, so a batch that still leaves the mark in view adds another.
    const io = new IntersectionObserver(([e]) => e.isIntersecting && setShown((n) => n + STEP), {
      root: moreMark.parentElement,
      rootMargin: '0px 0px 200px 0px',
    });
    io.observe(moreMark);
    return () => io.disconnect();
  }, [moreMark, shown]);

  const [source, setSource] = useState(initialSource ?? '');
  const [track, setTrack] = useState(false);
  const [into, setInto] = useState('');
  const [branch, setBranch] = useState('');
  const [name, setName] = useState('');
  const [force, setForce] = useState(false);
  const [skipAudit, setSkipAudit] = useState(false);
  const [found, setFound] = useState<{ source: string; items: DiscoveredSkill[] } | null>(null);
  // The source whose discovery came back empty; the notice stays until the source changes.
  const [nothing, setNothing] = useState<string | null>(null);
  // Skills named by a hub entry or a pasted `npx skills add --skill`; discovery of that source
  // preselects only these.
  const [wanted, setWanted] = useState(hubEntryRequest(initialSource ?? '', initialSkill));
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [filter, setFilter] = useState('');
  // The source picked from the installed list, and how many items use it; the hint shows until the source changes.
  const [filledFrom, setFilledFrom] = useState<{ source: string; count: number } | null>(null);

  const [kindChoice, setKindChoice] = useState<KindChoice | null>(null);
  const [kindPick, setKindPick] = useState<Kind>(kind);
  const [blocked, setBlocked] = useState<Blocked | null>(null);
  const [warnings, setWarnings] = useState<Finding[]>([]);

  const { data: skillsData } = useSkillsQuery();
  // `useSkillsQuery` returns skills and agents together; agents install under their own source.
  const ofKind = useMemo(
    () => (skillsData?.resources ?? []).filter((r) => r.kind === kind),
    [skillsData, kind],
  );
  const folders = useMemo(() => existingFolders(ofKind), [ofKind]);
  const usedSources = useMemo(() => sourceSuggestions(ofKind), [ofKind]);
  const installedKeys = useMemo(
    () =>
      new Set(
        (skillsData?.resources ?? [])
          .filter((r) => r.source)
          .map((r) => `${r.kind}:${sourceKey(r.source!)}`),
      ),
    [skillsData],
  );
  const isInstalled = (k: Kind, source: string) => installedKeys.has(`${k}:${sourceKey(source)}`);
  const isDiscoveredInstalled = (from: string, item: DiscoveredSkill) =>
    discoveredSources(from, item.path).some((s) => isInstalled(item.kind ?? 'skill', s));
  const isInstalledResult = (result: SearchResult) => {
    if (!result.skill) return isInstalled(kind, result.source);
    const byPath = discoveredSources(result.source, result.skill);
    if (byPath.some((s) => isInstalled(kind, s))) return true;
    const source = sourceKey(result.source);
    // "/" also covers the "//" join; see discoveredSources.
    return (skillsData?.resources ?? []).some(
      (item) =>
        item.kind === kind &&
        item.name === result.skill &&
        item.source &&
        (sourceKey(item.source) === source ||
          ['/', '.git/'].some((join) => sourceKey(item.source!).startsWith(source + join))),
    );
  };

  const { data: cliSkills } = useQuery({
    queryKey: queryKeys.cliSkills,
    queryFn: () => api.listCliSkills(),
    enabled: !isAgent,
  });
  const [commandError, setCommandError] = useState('');

  const { data: hubConfig } = useQuery({
    queryKey: queryKeys.hubConfig,
    queryFn: () => api.getHubConfig(),
    enabled: !isAgent,
  });
  const hubs = useMemo(() => mergeHubs(hubConfig?.hubs ?? []), [hubConfig]);
  const defaultIn =
    hubs.find(
      (h) => hubConfig?.default && h.label.toLowerCase() === hubConfig.default.toLowerCase(),
    )?.url ?? GITHUB;
  const searchIn =
    pickedIn && (pickedIn === GITHUB || hubs.some((h) => h.url === pickedIn))
      ? pickedIn
      : defaultIn;
  const hubName = hubs.find((h) => h.url === searchIn)?.label;

  const {
    data: preview,
    error: previewError,
    isFetching: previewLoading,
    refetch: refetchPreview,
  } = useQuery({
    queryKey: queryKeys.preview(previewing?.source ?? ''),
    queryFn: () => api.preview(previewing!.source),
    enabled: previewing !== null,
    retry: false,
    staleTime: staleTimes.config,
  });

  // These keys are not named `.one`/`.other`, so `plural` does not fit them.
  const countLabel = (k: Kind, n: number) =>
    t(`resources.count.${k}${n === 1 ? '' : 's'}`, { count: n });
  const auditViews = useInstallAuditViews();
  const compact = new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 });
  const locked = busy !== null && busy !== 'search';
  const src = source.trim();
  // Install commands provide skills only.
  const cli = isAgent ? null : commandCLI(src, cliSkills?.providers ?? []);
  const commandAllowed =
    !!cliSkills && (cliSkills.canEnterCommand || src === cli?.provider?.command);
  const picked = found?.items.filter((i) => selected.has(i.path)) ?? [];
  // For the folder caption and the new-folder step's link names; null when the source does not say.
  // --name renames the one skill that is installed, so it wins; several picks name no single skill.
  const skillName =
    name.trim() ||
    (found ? (picked.length === 1 ? picked[0].name : null) : skillNameFromSource(src));
  const newFolder = useNewFolderStep({
    kind,
    folders,
    rootCount: ofKind.length,
    skill: skillName,
    onUse: (path) => {
      setInto(path);
      setView(null);
    },
    onBack: () => setView(null),
  });
  const { requestClose, confirmation } = useDraftClose(onClose, {
    folderName: view === 'folder' ? newFolder.name : '',
    query,
    source,
    track,
    into,
    branch,
    name,
    force,
    skipAudit,
    selected: [...selected],
    filter,
  });
  const folderExit = useDraftClose(newFolder.back, { name: newFolder.name });
  const canTrack = !cli && (!src || isGitSource(src));
  // A first word with no slash yet may still become a repo, so the choice does not blink while typing.
  const showTrack = canTrack || (!cli && /^[^\s/\\~.][^\s/\\]*$/.test(src));
  const tracking = track && canTrack;
  const downloading = busy === 'primary' && canTrack;
  const slow = useSlow(downloading, SLOW_AFTER);

  const withBusy = async (key: string, fn: () => Promise<void>) => {
    setBusy(key);
    try {
      await fn();
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setBusy(null);
    }
  };

  const refresh = () => {
    clearAuditCache(queryClient);
    void invalidate(queryClient, 'skillsChanged');
  };

  // The server keeps installing after a dropped connection, so show what it installed.
  const installLost = (e: unknown) => {
    if (!isConnectionLost(e)) return false;
    refresh();
    toast(t('common.connectionLost'), 'error');
    return true;
  };

  const finish = (warningLines: string[]) => {
    refresh();
    const list = parseFindings(
      warningLines.flatMap((w) => w.split('\n')),
      true,
    );
    if (list.length > 0) {
      setWarnings(list);
      setView('warnings');
    } else if (tab === 'url') {
      onClose();
    } else {
      setView(null);
    }
  };

  const askKind = (choice: KindChoice) => {
    setKindChoice(choice);
    setKindPick(kind);
    setView('kind');
  };

  const runSingle = async (opts: InstallOpts) => {
    try {
      const res = await api.install(opts);
      toast(
        t('install.toast.installed', { label: res.skillName ?? res.repoName ?? opts.source }),
        'success',
      );
      for (const note of res.notes ?? []) toast(note, 'warning');
      finish(res.warnings ?? []);
    } catch (e) {
      if (installLost(e)) return;
      if (e instanceof ApiError && e.code === TRACK_KIND_AMBIGUOUS) {
        askKind({
          source: opts.source,
          skills: readCount(e.params, 'skills'),
          agents: readCount(e.params, 'agents'),
          onContinue: (k) => void withBusy('primary', () => runSingle({ ...opts, kind: k })),
        });
        return;
      }
      if (e instanceof ApiError && e.code === TRACKED_PART_MISSING) {
        // The server's message names CLI flags; say it with this dialog's switches.
        const p = (e.params ?? {}) as Record<string, string | undefined>;
        const vars = {
          repo: p.repo,
          held: p.held,
          want: p.want || t('install.trackedPart.wholeRepo'),
          dropped: p.dropped,
          track: t('install.url.track'),
          force: t('install.url.force'),
        };
        toast(
          t(p.dropped ? 'install.trackedPart.missingDrops' : 'install.trackedPart.missing', vars),
          'error',
        );
        return;
      }
      const msg = (e as Error).message;
      if (!isAuditBlock(msg)) throw e;
      setBlocked({
        source: opts.source,
        names: [opts.name || opts.source.replace(/\/+$/, '').split('/').pop() || opts.source],
        threshold: thresholdOf(msg),
        findings: parseFindings(msg.split('\n'), false),
        retry: opts,
      });
      setView('blocked');
    }
  };

  const runBatch = async (opts: BatchOpts) => {
    let res: BatchInstallResult;
    try {
      res = await api.installBatch(opts);
    } catch (e) {
      if (installLost(e)) return;
      throw e;
    }
    const blockedItems: DiscoveredSkill[] = [];
    const findings: Finding[] = [];
    const errors: { name: string; error: string }[] = [];
    const existing: string[] = [];
    const warningLines: string[] = [];
    let threshold = '';
    let ok = 0;
    for (const [i, item] of res.results.entries()) {
      if (item.error && isAuditBlock(item.error)) {
        threshold = threshold || thresholdOf(item.error);
        findings.push(
          ...parseFindings(item.error.split('\n'), false).map((f) => ({ ...f, name: item.name })),
        );
        const skill = opts.skills[i]; // one result per skill, in order; names can repeat
        if (skill) blockedItems.push(skill);
      } else if (item.action === 'skipped' || item.error?.startsWith('already exists')) {
        // Kept as installed. The server's hint is a CLI command; the dialog's own Force overwrite option does the same
        existing.push(formatSkillDisplayName(item.name));
      } else if (item.error) {
        errors.push({ name: formatSkillDisplayName(item.name), error: item.error });
      } else {
        ok++;
      }
      for (const w of item.warnings ?? []) warningLines.push(`${item.name}: ${w}`);
    }
    if (existing.length > 0)
      toast(
        t('install.toast.exists', { count: existing.length, names: existing.join(', ') }),
        'warning',
      );
    const stop = explainInstallStop(errors, t);
    if (stop.others.length > 0)
      toast(
        t('common.nFailed', {
          count: stop.others.length,
          details: joinItemErrors(stop.others),
        }),
        'error',
      );
    if (stop.message)
      toast(stop.message, 'error', {
        title: t('install.stop.title', { done: ok, total: res.results.length }),
      });
    else if (ok > 0)
      toast(res.summary, blockedItems.length > 0 || errors.length > 0 ? 'warning' : 'success');
    for (const note of res.notes ?? []) toast(note, 'warning');
    if (blockedItems.length > 0) {
      if (ok > 0) refresh();
      setBlocked({
        source: opts.source,
        names: blockedItems.map((s) => s.name),
        threshold,
        findings,
        retry: { ...opts, skills: blockedItems },
      });
      setView('blocked');
    } else if (ok > 0) {
      finish(warningLines);
    }
  };

  const forceInstall = (b: Blocked) =>
    withBusy('force', () =>
      'skills' in b.retry
        ? runBatch({ ...b.retry, force: true })
        : runSingle({ ...b.retry, force: true }),
    );

  const toastWarnings = (d: DiscoverResult) => {
    for (const w of d.warnings ?? []) toast(w, 'warning');
  };

  const applyDiscovery = (from: string, d: DiscoverResult, named = wanted) => {
    toastWarnings(d);
    const skills = d.skills.map((s) => ({ ...s, kind: 'skill' as const }));
    const agents = (d.agents ?? []).map((a) => ({
      name: a.name,
      path: a.path,
      kind: 'agent' as const,
    }));
    const show = (items: DiscoveredSkill[]) => {
      setSource(from);
      setFound({ source: from, items });
      const preselected =
        requestedSkills(named, from, items)?.picked ??
        items.filter((i) => !isDiscoveredInstalled(from, i));
      setSelected(new Set(preselected.map((i) => i.path)));
      setFilter('');
      setTab('url');
      setView(null);
    };
    if (skills.length > 0 && agents.length > 0) {
      askKind({
        source: from,
        skills: skills.length,
        agents: agents.length,
        onContinue: (k) => show(k === 'agent' ? agents : skills),
      });
    } else if (skills.length + agents.length > 0) {
      show(skills.length > 0 ? skills : agents);
    } else {
      // Installing anyway would copy the whole source in as one skill without a SKILL.md.
      setSource(from);
      setFound(null);
      setNothing(from);
      setTab('url');
      setView(null);
    }
  };

  const formOpts = () => ({
    name: name.trim() || undefined,
    into: into || undefined,
    branch: (canTrack && branch.trim()) || undefined,
    force,
    skipAudit,
  });

  // The command shown in the field is the one that runs; pressing the button is the approval.
  const runCommand = () =>
    withBusy('primary', async () => {
      setCommandError('');
      try {
        const { results, notes } = await api.installFromCommand(src, into || undefined, force);
        const failed = results.filter((r) => r.action !== 'installed');
        const installed = results.filter((r) => r.action === 'installed').map((r) => r.name);
        if (installed.length > 0) {
          toast(t('install.toast.installed', { label: installed.join(', ') }), 'success');
          for (const note of notes ?? []) toast(note, 'warning');
          refresh();
        }
        if (failed.length > 0)
          setCommandError(failed.map((r) => `${r.name}: ${r.message ?? ''}`).join('\n'));
        else onClose();
      } catch (e) {
        if (installLost(e)) return;
        setCommandError(requestFailure(e, cli?.label ?? '', t).message);
      }
    });

  const primary = () => {
    if (!src || locked) return;
    if (cli) {
      if (commandAllowed) void runCommand();
      return;
    }
    const opts = formOpts();
    if (tracking) {
      void withBusy('primary', () => runSingle({ source: src, track: true, ...opts }));
    } else if (found) {
      const items = found.items.filter((i) => selected.has(i.path));
      if (items.length === 0) return;
      void withBusy('primary', () =>
        runBatch({
          source: found.source,
          skills: items,
          ...opts,
          name: items.length === 1 ? opts.name : undefined,
          kind: items[0].kind === 'agent' ? 'agent' : undefined,
        }),
      );
    } else {
      void withBusy('primary', async () =>
        applyDiscovery(src, await api.discover(src, opts.branch)),
      );
    }
  };

  const installResult = (r: SearchResult) =>
    withBusy(`row:${r.source}`, async () => {
      const d = await api.discover(r.source);
      const named = hubEntryRequest(r.source, r.skill);
      const only = d.skills.length === 1 && !d.agents?.length ? d.skills : [];
      const skills = requestedSkills(named, r.source.trim(), d.skills)?.picked ?? only;
      if (skills.length > 0) {
        toastWarnings(d);
        await runBatch({ source: r.source, skills });
      } else {
        setTrack(false);
        setWanted(named);
        applyDiscovery(r.source.trim(), d, named);
      }
    });

  const search = (q: string, where = searchIn) =>
    withBusy('search', async () => {
      setSearchError(null);
      setTag(null);
      setShown(STEP);
      try {
        const res = where === GITHUB ? await api.search(q) : await api.searchHub(q, where);
        setResults(res.results);
      } catch (e) {
        setResults(null);
        setSearchError((e as Error).message);
      }
    });

  const saveHubs = async (list: HubSavedEntry[], defaultLabel: string) => {
    const next = {
      hubs: list.filter((h) => !h.builtIn).map(({ label, url }) => ({ label, url })),
      default: defaultLabel,
    };
    await api.putHubConfig(next);
    queryClient.setQueryData(queryKeys.hubConfig, next);
  };
  const defaultLabelFor = (list: HubSavedEntry[], url: string) => {
    const hub = list.find((h) => h.url === url);
    return hub && !hub.builtIn ? hub.label : '';
  };

  const pickIn = (where: string) => {
    setPickedIn(where);
    setResults(null);
    setSearchError(null);
    setTag(null);
    // The pick still works for this session when saving the default fails.
    saveHubs(hubs, defaultLabelFor(hubs, where)).catch(() => undefined);
  };

  const tabs = !isAgent && (
    <Tabs role="tablist">
      {(['url', 'search'] as const).map((k) => (
        <TabButton key={k} on={tab === k} onClick={() => setTab(k)}>
          {t(k === 'search' ? 'install.tab.search' : 'install.tab.url')}
        </TabButton>
      ))}
    </Tabs>
  );

  let title = t(isAgent ? 'install.title.agents' : 'install.title.skills');
  let sub: ReactNode = null;
  let onBack: (() => void) | undefined;
  let body: ReactNode;
  let foot: ReactNode;

  if (view === 'preview' && previewing) {
    const p = previewing;
    const md = preview?.content ? parseSkillMarkdown(preview.content).body.trim() : '';
    const tags = preview?.tags?.length ? preview.tags : p.tags;
    const stars = preview?.stars || p.stars;
    const failed = previewError !== null && !p.description;
    title = t('install.preview.title');
    sub = t(md || previewLoading ? 'install.preview.subtitle' : 'install.preview.subtitleShort');
    body = (
      <>
        <div className="flex items-center gap-3.5">
          <span className="ss-cat skill">
            <Puzzle size={17} />
          </span>
          <div className="flex min-w-0 flex-1 flex-col gap-0.5">
            <span className="flex items-center gap-2.5">
              <span className="truncate font-mono text-[15px] font-semibold">
                {preview?.name || p.name}
              </span>
              {stars > 0 && (
                <span className="flex items-center gap-1 text-xs text-ink-3">
                  <Star size={13} />
                  {compact.format(stars)}
                </span>
              )}
            </span>
            <span className="flex min-w-0 items-center gap-1.5 text-[13px] text-ink-2">
              {searchIn === GITHUB ? (
                <Github size={13} className="shrink-0" />
              ) : (
                <Library size={13} className="shrink-0" />
              )}
              <span dir="ltr" className="truncate font-mono">
                {searchIn !== GITHUB && hubName ? `${hubName} · ${p.source}` : p.source}
              </span>
              {searchIn === GITHUB && p.owner && p.repo && (
                <a
                  href={`https://github.com/${p.owner}/${p.repo}`}
                  target="_blank"
                  rel="noreferrer"
                  className="shrink-0 text-ink-3"
                  aria-label={`${p.owner}/${p.repo}`}
                >
                  <ExternalLink size={12} />
                </a>
              )}
            </span>
          </div>
          {md && <ViewToggle raw={rawPreview} onChange={setRawPreview} />}
        </div>
        {previewLoading ? (
          <div className="ss-box !shadow-none flex justify-center py-10">
            <Spinner />
          </div>
        ) : md ? (
          rawPreview ? (
            <CodeView content={preview?.content ?? ''} lang="md" className="max-h-[300px]" />
          ) : (
            <div className="ss-box !shadow-none max-h-[300px] overflow-y-auto">
              <MarkdownView>{md}</MarkdownView>
            </div>
          )
        ) : (
          <div className={`ss-note ${failed ? 'bad' : 'inf'}`}>
            {failed ? <CircleX size={16} /> : <Info size={16} />}
            <div className="flex-1">
              {failed ? previewError.message : t('install.preview.fallback')}
            </div>
            {previewError && (
              <Button variant="secondary" size="sm" onClick={() => refetchPreview()}>
                {t('install.preview.retry')}
              </Button>
            )}
          </div>
        )}
        <dl className="ss-kv">
          {!md && p.description && (
            <>
              <dt>{t('install.preview.description')}</dt>
              <dd>{p.description}</dd>
            </>
          )}
          {preview?.license && (
            <>
              <dt>{t('install.preview.license')}</dt>
              <dd>{preview.license}</dd>
            </>
          )}
          {tags && tags.length > 0 && (
            <>
              <dt>{t('install.preview.tags')}</dt>
              <dd className="flex flex-wrap gap-1">
                {tags.map((x) => (
                  <span key={x} className="ss-tag">
                    {x}
                  </span>
                ))}
              </dd>
            </>
          )}
          <dt>{t('install.preview.audit')}</dt>
          <dd className="font-normal text-ink-2">{t('install.preview.auditHint')}</dd>
        </dl>
      </>
    );
    foot = (
      <>
        <Button variant="ghost" onClick={() => setView(null)} disabled={locked}>
          {t('install.preview.back')}
        </Button>
        <span className="flex-1" />
        {isInstalledResult(p) ? (
          <span className="ss-st ok text-ok">Installed</span>
        ) : (
          <Button
            variant="primary"
            loading={busy === `row:${p.source}`}
            disabled={locked || previewLoading || failed}
            onClick={() => installResult(p)}
          >
            {busy !== `row:${p.source}` && <Download size={15} />}
            {t('install.row.install')}
          </Button>
        )}
      </>
    );
  } else if (view === 'kind' && kindChoice) {
    title = t('install.kind.title');
    sub = t('install.kind.message', { source: kindChoice.source });
    body = (
      <>
        <div role="radiogroup" aria-label={title} className="flex flex-col gap-2">
          {(['skill', 'agent'] as const).map((k) => (
            <button
              key={k}
              type="button"
              role="radio"
              aria-checked={kindPick === k}
              className={`ss-pick text-left ${kindPick === k ? 'on' : ''}`}
              onClick={() => setKindPick(k)}
            >
              <span className={`ss-chk rad ${kindPick === k ? 'on' : ''}`} />
              <span className="flex flex-1 flex-col gap-0.5">
                <span className="font-semibold">
                  {t(k === 'agent' ? 'install.kind.agents' : 'install.kind.skills')}
                </span>
                <span className="text-[13px] text-ink-2">
                  {countLabel(k, k === 'agent' ? kindChoice.agents : kindChoice.skills)}
                </span>
              </span>
            </button>
          ))}
        </div>
        <p className="text-[13px] text-ink-2">{t('install.kind.hint')}</p>
      </>
    );
    foot = (
      <>
        <Button variant="ghost" onClick={() => setView(null)} disabled={locked}>
          {t('common.cancel')}
        </Button>
        <Button
          variant="primary"
          loading={busy === 'primary'}
          onClick={() => kindChoice.onContinue(kindPick)}
        >
          {t('install.kind.continue')}
        </Button>
      </>
    );
  } else if (view === 'blocked' && blocked) {
    ({ title, sub, body, foot } = auditViews.blocked(blocked, {
      forcing: busy === 'force',
      locked,
      onForce: () => void forceInstall(blocked),
      onCancel: () => setView(null),
    }));
  } else if (view === 'folder') {
    ({ title, sub, body, foot } = newFolder);
    onBack = folderExit.requestClose;
  } else if (view === 'warnings') {
    ({ title, body, foot } = auditViews.warnings(warnings, () =>
      tab === 'url' ? onClose() : setView(null),
    ));
  } else if (tab === 'search') {
    const visible = tag ? (results ?? []).filter((r) => r.tags?.includes(tag)) : (results ?? []);
    const hasTags = visible.some((r) => (r.tags?.length ?? 0) > 0);
    let content: ReactNode;
    if (searchError) {
      content = searchError.includes('requires authentication') ? (
        <div className="ss-note inf">
          <KeyRound size={16} />
          <div className="flex-1">{t('install.search.tokenNeeded')}</div>
        </div>
      ) : (
        <div className="ss-note bad">
          <CircleX size={16} />
          <div className="flex-1">
            {searchIn !== GITHUB && (
              <b>{t('install.search.hubFailed', { hub: hubName ?? searchIn })} </b>
            )}
            {searchError}
          </div>
        </div>
      );
    } else if (results === null) {
      content = (
        <EmptyState
          icon={Search}
          title={t('install.search.startTitle')}
          description={t(
            searchIn === GITHUB ? 'install.search.startGithub' : 'install.search.startHub',
          )}
          action={
            searchIn === GITHUB ? (
              <>
                <Button variant="secondary" disabled={busy !== null} onClick={() => search('')}>
                  {t('install.search.browsePopular')}
                </Button>
                <Button
                  variant="ghost"
                  disabled={busy !== null}
                  onClick={() => {
                    pickIn(COMMUNITY_HUB.url);
                    void search('', COMMUNITY_HUB.url);
                  }}
                >
                  {t('install.search.browseAll')}
                </Button>
              </>
            ) : (
              <Button variant="secondary" disabled={busy !== null} onClick={() => search('')}>
                {t('install.search.browseAll')}
              </Button>
            )
          }
        />
      );
    } else if (visible.length === 0) {
      content = (
        <EmptyState
          icon={Search}
          title={t('install.search.noResults')}
          description={t(
            searchIn === GITHUB ? 'install.search.noResultsGithub' : 'install.search.noResultsHub',
          )}
        />
      );
    } else {
      content = (
        <>
          {/* The inner div scrolls so the list's rounded frame clips the scrollbar */}
          <div className="ss-list !shadow-none !shrink min-h-0 flex flex-col">
            <div className="min-h-0 overflow-y-auto">
              {visible.slice(0, shown).map((r) => (
                <div key={`${r.source}#${r.skill ?? r.name}`} className="ss-r">
                  <span className="ss-cat sm skill">
                    <Puzzle size={14} />
                  </span>
                  <button
                    type="button"
                    className="flex min-w-0 flex-1 flex-col gap-px text-left"
                    onClick={() => {
                      setPreviewing(r);
                      setView('preview');
                    }}
                  >
                    <span className="flex min-w-0 items-baseline gap-2">
                      <span className="nm m truncate">{r.name}</span>
                      {r.owner && r.repo && (
                        <span className="truncate font-mono text-xs text-ink-3">
                          {r.owner}/{r.repo}
                        </span>
                      )}
                    </span>
                    {r.description && (
                      <span className="truncate text-[13px] text-ink-2">{r.description}</span>
                    )}
                  </button>
                  {r.tags && r.tags.length > 0 && (
                    <span className="flex shrink-0 gap-1">
                      {r.tags.slice(0, 2).map((x) => (
                        <button
                          key={x}
                          type="button"
                          className={`ss-tag ${tag === x ? 'inf' : ''}`}
                          aria-pressed={tag === x}
                          onClick={() => {
                            setTag(tag === x ? null : x);
                            setShown(STEP);
                          }}
                        >
                          {x}
                        </button>
                      ))}
                    </span>
                  )}
                  {r.stars > 0 && (
                    <span className="flex w-14 shrink-0 items-center gap-1 text-xs text-ink-3">
                      <Star size={13} />
                      {compact.format(r.stars)}
                    </span>
                  )}
                  <span className="flex w-[76px] shrink-0 justify-end">
                    {isInstalledResult(r) ? (
                      <span className="ss-st ok text-ok">Installed</span>
                    ) : (
                      <Button
                        variant="secondary"
                        size="sm"
                        loading={busy === `row:${r.source}`}
                        disabled={locked}
                        onClick={() => installResult(r)}
                      >
                        {t('install.row.install')}
                      </Button>
                    )}
                  </span>
                </div>
              ))}
              {shown < visible.length && <div ref={setMoreMark} aria-hidden className="h-px" />}
            </div>
          </div>
          <div className="flex items-center justify-between gap-3">
            <span className="flex items-center gap-1 text-[13px] text-ink-3">
              {t('install.search.range', {
                from: 1,
                to: Math.min(shown, visible.length),
                total: visible.length,
              })}
              {tag ? (
                <button
                  type="button"
                  className="ss-tag inf"
                  aria-label={t('install.search.clearTag')}
                  onClick={() => setTag(null)}
                >
                  {tag}
                  <X size={11} />
                </button>
              ) : (
                hasTags && <span>· {t('install.search.tagHint')}</span>
              )}
            </span>
          </div>
        </>
      );
    }
    body = (
      <>
        <ConfigInstallPanel kind={kind} />
        {tabs}
        <div className="flex items-center gap-2">
          <label className="ss-inp flex-1">
            <Search size={15} className="shrink-0 text-ink-3" />
            <input
              autoFocus
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && busy === null && search(query)}
              placeholder={t('install.search.placeholder')}
              aria-label={t('install.search.placeholder')}
            />
            {busy === 'search' && <Spinner size="sm" />}
          </label>
          <Select
            className="w-[190px] shrink-0"
            prefix={t('install.search.in')}
            value={searchIn}
            onChange={pickIn}
            options={[
              { value: GITHUB, label: 'GitHub' },
              ...hubs.map((h) => ({ value: h.url, label: h.label })),
            ]}
          />
          <Link
            to="/hubs"
            className="ss-ib"
            title={t('install.search.manageHubs')}
            aria-label={t('install.search.manageHubs')}
            onClick={onClose}
          >
            <Settings2 size={16} />
          </Link>
        </div>
        {content}
      </>
    );
    foot = (
      <>
        <span className="flex flex-1 items-center gap-2 text-[13px] text-ink-2">
          <ShieldCheck size={15} className="shrink-0" />
          {t('install.audited')}
        </span>
        <Button variant="primary" onClick={onClose} disabled={locked}>
          {t('install.done')}
        </Button>
      </>
    );
  } else {
    const agents = found?.items[0]?.kind === 'agent';
    const f = filter.trim().toLowerCase();
    const filtered = (found?.items ?? []).filter(
      (i) => !f || i.name.toLowerCase().includes(f) || i.description?.toLowerCase().includes(f),
    );
    // Skills in different folders can share a name; their paths tell them apart.
    const seen = new Set<string>();
    const sharedNames = new Set<string>();
    for (const i of found?.items ?? []) {
      const n = i.name.toLowerCase();
      (seen.has(n) ? sharedNames : seen).add(n);
    }
    const sharesName = (i: DiscoveredSkill) => sharedNames.has(i.name.toLowerCase());
    const asked = found && !agents ? requestedSkills(wanted, found.source, found.items) : null;
    const allSelected = found !== null && selected.size === found.items.length;
    const toggle = (path: string) => {
      const next = new Set(selected);
      if (next.has(path)) next.delete(path);
      else next.add(path);
      setSelected(next);
    };
    const count = selected.size;
    const primaryLabel = cli
      ? t('cliSkills.install.run')
      : tracking
        ? t('install.url.installRepo')
        : found
          ? t('install.url.install', { items: countLabel(agents ? 'agent' : 'skill', count) })
          : t(isAgent ? 'install.url.findAgents' : 'install.url.findSkills');
    body = (
      <>
        <ConfigInstallPanel kind={kind} />
        {tabs}
        <div className="ss-fld">
          <label htmlFor={`${ids}src`}>
            {t(isAgent ? 'install.url.sourceLabel' : 'cliSkills.install.source')}
          </label>
          <span className="ss-inp">
            {cli ? (
              <CLIIcon id={cli.provider?.id} size={18} />
            ) : (
              <LinkIcon size={15} className="shrink-0 text-ink-3" />
            )}
            <SourceSuggestInput
              id={`${ids}src`}
              className={cli ? 'font-mono text-[13px]' : undefined}
              autoFocus
              value={source}
              suggestions={usedSources}
              countLabel={(n) => countLabel(kind, n)}
              onChange={(value) => {
                const command = parseSkillsAddCommand(value);
                setSource(command?.source ?? value);
                setWanted(command);
                setFound(null);
                setCommandError('');
              }}
              onPick={(row) => {
                setSource(row.value);
                setBranch(row.branch);
                setWanted(null);
                setFound(null);
                setNothing(null);
                setFilledFrom({ source: row.value, count: row.count });
              }}
              onEnter={() => {
                if (!found) primary();
              }}
              placeholder="owner/repo"
            />
          </span>
          {!cli && (
            <span className="hp">
              {filledFrom?.source === source
                ? t('install.url.filledIn', { items: countLabel(kind, filledFrom.count) })
                : t('install.url.sourceHint')}
            </span>
          )}
        </div>

        {cli && (
          <>
            <CLIPicture
              id={cli.provider?.id}
              label={cli.label}
              skills={cli.provider?.command === src ? cli.provider.skills : []}
            />
            <p className="m-0 text-[13.5px] text-ink-2">
              {t(commandAllowed ? 'cliSkills.install.body' : 'cliSkills.thisComputer', {
                cli: cli.label,
              })}
            </p>
            <Reveal open={commandError !== ''}>
              <pre className="m-0 max-h-[200px] overflow-auto rounded-[var(--r-ctl)] bg-bad-bg px-3 py-2.5 font-mono text-[13px] whitespace-pre-wrap text-bad [overflow-wrap:anywhere]">
                {commandError}
              </pre>
            </Reveal>
          </>
        )}

        {nothing === src && !found && !tracking && (
          <div className="ss-note inf">
            <Info size={16} />
            <div className="flex-1">{t('install.url.nothingFound', { source: src })}</div>
          </div>
        )}

        {/* The dialog's gap below is inside, so nothing jumps once the closed list is gone. */}
        <Reveal open={found !== null && !tracking} className="-mx-1 -mt-1 -mb-3">
          {found && (
            <div className="px-1 pt-1 pb-3">
              <div className="mb-2 flex items-center justify-between gap-3">
                <span className="flex items-center gap-3">
                  <span className="text-[13px] font-semibold">
                    {t('install.url.found', {
                      items: countLabel(agents ? 'agent' : 'skill', found.items.length),
                    })}
                  </span>
                  <button
                    type="button"
                    className="ss-more"
                    onClick={() =>
                      setSelected(allSelected ? new Set() : new Set(found.items.map((i) => i.path)))
                    }
                  >
                    {t(allSelected ? 'install.url.deselectAll' : 'install.url.selectAll')}
                  </button>
                </span>
                <span className="flex items-center gap-3">
                  <span className="text-[13px] text-ink-2">
                    {t('install.url.selected', { count })}
                  </span>
                  {found.items.length > FOUND_PREVIEW && (
                    <label className="ss-inp !h-[30px] w-[180px]">
                      <Search size={14} className="shrink-0 text-ink-3" />
                      <input
                        value={filter}
                        onChange={(e) => setFilter(e.target.value)}
                        placeholder={t(
                          agents ? 'install.url.filterAgents' : 'install.url.filterSkills',
                        )}
                        aria-label={t(
                          agents ? 'install.url.filterAgents' : 'install.url.filterSkills',
                        )}
                      />
                    </label>
                  )}
                </span>
              </div>
              {agents !== isAgent && (
                <div className="ss-note inf mb-2.5">
                  <Info size={16} />
                  <div className="flex-1">
                    {t(agents ? 'install.url.onlyAgents' : 'install.url.onlySkills')}
                  </div>
                </div>
              )}
              {asked && asked.shared.length > 0 && (
                <div className="ss-note inf mb-2.5">
                  <Info size={16} />
                  <div className="flex-1">
                    {t('install.url.sharedName', { names: asked.shared.join(', ') })}
                  </div>
                </div>
              )}
              {asked && asked.missing.length > 0 && (
                <div className="ss-note inf mb-2.5">
                  <Info size={16} />
                  <div className="flex-1">
                    {t('install.url.notInSource', { names: asked.missing.join(', ') })}
                  </div>
                </div>
              )}
              {/* Rows scroll inside the list frame, so the dialog keeps its height */}
              <div className="ss-list !shadow-none flex flex-col">
                <div className="max-h-[264px] overflow-y-auto">
                  {filtered.map((item) => (
                    <div
                      key={item.path}
                      className={`ss-r !min-h-11 cursor-pointer ${selected.has(item.path) ? 'sel' : ''}`}
                      onClick={(e) => {
                        if (!(e.target as HTMLElement).closest('label')) toggle(item.path);
                      }}
                    >
                      <Checkbox
                        label={sharesName(item) ? `${item.name} (${item.path})` : item.name}
                        hideLabel
                        checked={selected.has(item.path)}
                        onChange={() => toggle(item.path)}
                      />
                      <span className="nm m w-[170px] shrink-0 truncate">{item.name}</span>
                      <span className="flex min-w-0 flex-1 flex-col text-[13px] text-ink-2">
                        {sharesName(item) && (
                          <span
                            dir="ltr"
                            className="font-mono [overflow-wrap:anywhere] rtl:text-right"
                          >
                            {item.path}
                          </span>
                        )}
                        <span className="truncate">{item.description}</span>
                      </span>
                      {isDiscoveredInstalled(found.source, item) && (
                        <span className="ss-st ok shrink-0 text-ok">Installed</span>
                      )}
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}
        </Reveal>

        {showTrack && (
          <div className="flex flex-col gap-3">
            <div className="flex items-start gap-3.5">
              <Switch
                checked={track}
                aria-labelledby={`${ids}track`}
                className="mt-0.5"
                onChange={setTrack}
              />
              <div className="flex flex-1 flex-col gap-0.5">
                <span id={`${ids}track`} className="font-semibold">
                  {t('install.url.track')}
                </span>
                <span className="text-[13px] text-ink-2">{t('install.url.trackHint')}</span>
              </div>
            </div>
            <TrackScene
              track={track}
              agents={found ? agents : isAgent}
              repo={sourceRepo(src)}
              found={found?.items ?? (nothing === src ? [] : null)}
              picked={picked}
              finding={busy === 'primary' && !found && !tracking}
              into={into}
              name={name.trim()}
            />
          </div>
        )}

        <div className="flex flex-col gap-3.5">
          <FolderPicker
            label={t('install.url.into')}
            kind={kind}
            value={into}
            onChange={setInto}
            folders={folders}
            rootCount={ofKind.length}
            onNewFolder={(parent) => {
              newFolder.start(parent);
              setView('folder');
            }}
            caption={tracking ? undefined : <InstallsTo folder={into} skill={skillName} />}
            hint="--into"
          />
          <div className={`grid grid-cols-2 gap-3.5 ${cli ? 'hidden' : ''}`}>
            {canTrack && (
              <Field
                label={t('install.url.branch')}
                hint="--branch"
                icon={<GitBranch size={15} className="shrink-0 text-ink-3" />}
              >
                <input
                  value={branch}
                  onChange={(e) => {
                    setBranch(e.target.value);
                    setFound(null);
                    setNothing(null);
                  }}
                  placeholder="main"
                />
              </Field>
            )}
            <Field
              label={t('install.url.name')}
              hint={`--name · ${t('install.url.nameHint')}`}
              disabled={tracking || (found !== null && count !== 1)}
            >
              <input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder={t('install.url.namePlaceholder')}
                disabled={tracking || (found !== null && count !== 1)}
              />
            </Field>
          </div>
          <Option
            label={t('install.url.force')}
            hint={t('install.url.forceHint')}
            checked={force}
            onChange={setForce}
          />
          {!cli && (
            <Option
              label={t('install.url.skipAudit')}
              hint={t('install.url.skipAuditHint')}
              checked={skipAudit}
              onChange={setSkipAudit}
            />
          )}
        </div>
      </>
    );
    foot = (
      <>
        <span role="status" className="flex-1 text-[13px] text-ink-2">
          {slow && t('install.url.slow')}
        </span>
        <Button variant="ghost" onClick={requestClose} disabled={locked}>
          {t('common.cancel')}
        </Button>
        <Button
          variant="primary"
          loading={busy === 'primary'}
          disabled={
            !src || locked || (cli ? !commandAllowed : found !== null && !tracking && count === 0)
          }
          onClick={primary}
        >
          {busy !== 'primary' &&
            (cli ? (
              <Check size={15} />
            ) : found || tracking ? (
              <Download size={15} />
            ) : (
              <Search size={15} />
            ))}
          {primaryLabel}
        </Button>
      </>
    );
  }

  // Only the new-folder step slides; the dialog's other views swap as they did.
  const step = view === 'folder' ? 'folder' : 'main';
  const stepMotion = newFolder.motion;
  // Warnings are shown only after installation succeeded.
  const close = view === 'warnings' ? onClose : requestClose;
  return (
    <DialogShell
      open
      onClose={onBack ?? close}
      padding="none"
      preventClose={locked}
      ariaLabel={title}
      className={WIDTH[view ?? tab]}
    >
      <div
        key={`dh-${step}`}
        className={`dh ${stepMotion.className}`}
        onAnimationEnd={stepMotion.onAnimationEnd}
      >
        {onBack && (
          <button
            type="button"
            className="ss-ib"
            aria-label={t('folderPicker.backAria')}
            onClick={onBack}
          >
            <ArrowLeft size={18} />
          </button>
        )}
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <h2 className="ss-h2">{title}</h2>
          {sub && <p className="text-[13px] text-ink-2">{sub}</p>}
        </div>
        <button
          type="button"
          className="ss-ib"
          aria-label={t('common.close')}
          onClick={close}
          disabled={locked}
        >
          <X size={18} />
        </button>
      </div>
      <div
        key={`db-${step}`}
        className={`db min-h-0 flex-1 overflow-y-auto ${stepMotion.className}`}
        onAnimationEnd={stepMotion.onAnimationEnd}
      >
        {body}
      </div>
      <div
        key={`df-${step}`}
        className={`df ${stepMotion.className}`}
        onAnimationEnd={stepMotion.onAnimationEnd}
      >
        {foot}
      </div>
      {folderExit.confirmation}
      {confirmation}
    </DialogShell>
  );
}

/** "Installs to <folder/skill>, linked as <flat name>", with the two names in monospace. */
function InstallsTo({ folder, skill }: { folder: string; skill: string | null }) {
  const t = useT();
  const name = skill ?? '<skill>';
  // t() fills the sentence; the markers let the two names be set apart without splitting translations.
  const parts = t('folderPicker.caption', { path: '\u241Fp', link: '\u241Fl' }).split(
    /(\u241F[pl])/,
  );
  return (
    <>
      {parts.map((part, i) =>
        part === '\u241Fp' ? (
          <code dir="ltr" key={i} className="font-mono">
            {folder ? `${folder}/${name}` : name}
          </code>
        ) : part === '\u241Fl' ? (
          <code dir="ltr" key={i} className="font-mono">
            {linkPrefix(folder)}
            {name}
          </code>
        ) : (
          part
        ),
      )}
    </>
  );
}

function Field({
  label,
  hint,
  icon,
  disabled,
  children,
}: {
  label: string;
  hint: string;
  icon?: ReactNode;
  disabled?: boolean;
  children: ReactNode;
}) {
  return (
    <label className={`ss-fld min-w-0 ${disabled ? 'opacity-50' : ''}`}>
      <span className="text-[13px] font-semibold">{label}</span>
      <span className="ss-inp">
        {icon}
        {children}
      </span>
      <span className="hp font-mono">{hint}</span>
    </label>
  );
}

function Option({
  label,
  hint,
  checked,
  onChange,
}: {
  label: string;
  hint: string;
  checked: boolean;
  onChange: (v: boolean) => void;
}) {
  return (
    <span className="flex items-center gap-2">
      <Checkbox
        label={label}
        size="sm"
        className="font-semibold"
        checked={checked}
        onChange={onChange}
      />
      <span className="text-[13px] text-ink-2">{hint}</span>
    </span>
  );
}
