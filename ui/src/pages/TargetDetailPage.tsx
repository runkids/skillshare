import { targetDisplay } from '../lib/targetDisplay';
import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowDownToLine,
  Bot,
  CirclePause,
  Gauge,
  Info,
  Plus,
  Puzzle,
  Target as TargetIcon,
  Trash2,
  TriangleAlert,
} from 'lucide-react';
import { api, type Target } from '../api/client';
import Tooltip from '../components/Tooltip';
import { SwitchMark } from '../components/Switch';
import Button from '../components/Button';
import CollectDialog from '../components/CollectDialog';
import EmptyState from '../components/EmptyState';
import { Select } from '../components/Input';
import PageHeader from '../components/PageHeader';
import SegmentedControl from '../components/SegmentedControl';
import { PageSkeleton } from '../components/Skeleton';
import { useToast } from '../components/Toast';
import FilterCard from '../components/targets/FilterCard';
import ModeField from '../components/targets/ModeField';
import { NAMES, TargetRow } from '../components/targets/FilterSection';
import PreviewList from '../components/targets/PreviewList';
import { joinList, targetWarning, targetSkipHints } from '../components/targets/targetView';
import { useFilterFeedback } from '../components/targets/useFilterFeedback';
import ProjectSectionHead from '../components/mcp/ProjectSectionHead';
import { RailLayout } from '../components/StatusRail';
import RunCommandButton from '../components/targets/RunCommandButton';
import RemoveTargetDialog from '../components/targets/RemoveTargetDialog';
import SkillsOffDialog from '../components/targets/SkillsOffDialog';
import SkillListingLimit from '../components/targets/SkillListingLimit';
import TargetMCP from '../components/targets/TargetMCP';
import TargetHooks from '../components/targets/TargetHooks';
import TargetOmpExtensions from '../components/targets/TargetOmpExtensions';
import TargetPiExtensions from '../components/targets/TargetPiExtensions';
import { isOmpTarget, ompExtensionsApi } from '../api/ompExtensions';
import { isPiTarget, piExtensionsApi } from '../api/piExtensions';
import { hookAgentOf, hookCount, scopePaths } from '../components/hooks/hooksView';
import UnsavedChangesGuard from '../components/UnsavedChangesGuard';
import TargetInstructions from '../components/instructions/TargetInstructions';
import AddFileDialog from '../components/targetFiles/AddFileDialog';
import FileTabMenu from '../components/targetFiles/FileTabMenu';
import TargetFileTab from '../components/targetFiles/TargetFileTab';
import { mcpClient, serverCount } from '../components/mcp/mcpView';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { fileName, shortenHome } from '../lib/paths';
import { useI18n, useT, plural } from '../i18n';
import { useAvailableTargetsQuery, useHooksQuery, useMcpQuery } from '../hooks/useSharedQueries';
import { invalidate } from '../lib/queryEvents';
import Tabs, { TabLink } from '../components/Tabs';

type Kind = 'skill' | 'agent';
// File tabs (the instruction file first) past this many go into a menu.
const MAX_FILE_TABS = 3;
const draftOf = (target: Target) => ({
  include: target.include ?? [],
  exclude: target.exclude ?? [],
  mode: target.mode || 'merge',
  naming: target.targetNaming || 'flat',
  agentInclude: target.agentInclude ?? [],
  agentExclude: target.agentExclude ?? [],
  agentMode: target.agentMode || 'merge',
  agentExtension: target.agentExtension ?? '',
});
type Draft = ReturnType<typeof draftOf>;
const same = (a: string[], b: string[]) => a.length === b.length && a.every((x, i) => x === b[i]);

export default function TargetDetailPage() {
  const { name = '' } = useParams();
  const t = useT();
  const { data, isPending, error } = useQuery({
    queryKey: queryKeys.targets.all,
    queryFn: () => api.listTargets(),
    staleTime: staleTimes.targets,
  });
  const target = data?.targets.find((x) => x.name === name);

  if (isPending) return <PageSkeleton />;
  if (error)
    return (
      <div className="ss-note bad">
        <span className="flex-1">{error.message}</span>
      </div>
    );
  if (!target) {
    return (
      <EmptyState
        icon={TargetIcon}
        title={t('targetDetail.notFound', { name })}
        action={
          <Link to="/targets">
            <Button variant="secondary">{t('targetDetail.backToTargets')}</Button>
          </Link>
        }
      />
    );
  }
  return <TargetEditor key={name} target={target} targets={data.targets} />;
}

// The page's actions beside Save, as tall as it is.
const ACTION_ICON = 'ss-ib !h-[34px] !w-[34px] text-ink-2';

function TargetEditor({ target, targets }: { target: Target; targets: Target[] }) {
  const { t, locale } = useI18n();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const [params] = useSearchParams();
  const mcp = useMcpQuery();
  const hooks = useHooksQuery();
  // Hooks are managed per Agent; a project target reads its project's hooks, never the global ones.
  const hookAgent = hookAgentOf(target.name, target.agent);
  const hooksPath = hookAgent && hooks.data && scopePaths(hooks.data, target.project)[hookAgent];
  // Only an Agent that has an MCP file in this scope (global, or the -p project) gets the tab.
  const client = mcpClient(target.name);
  const mcpPath = mcp.data?.paths[client];
  // Until the list arrives, loading or failing, the tab stays so it can say which.
  const filePath = params.get('tab') === 'file' ? (params.get('path') ?? '') : '';
  const pi = isPiTarget(target);
  const omp = isOmpTarget(target);
  // Pi and Oh My Pi both switch their extensions here.
  const hasExtensions = pi || omp;
  const tab: Kind | 'mcp' | 'hooks' | 'extensions' | 'instructions' | 'file' = filePath
    ? 'file'
    : params.get('tab') === 'instructions'
      ? 'instructions'
      : hasExtensions && params.get('tab') === 'extensions'
        ? 'extensions'
        : target.agentPath && params.get('tab') === 'agents'
          ? 'agent'
          : params.get('tab') === 'mcp' && (mcpPath || !mcp.data)
            ? 'mcp'
            : params.get('tab') === 'hooks' && hookAgent && (hooksPath || !hooks.data)
              ? 'hooks'
              : 'skill';
  const kind: Kind = tab === 'agent' ? 'agent' : 'skill';
  const tabs = (['skill', 'agent', 'mcp', 'hooks', 'extensions', 'instructions'] as const).filter(
    (k) =>
      k === 'skill' ||
      k === 'instructions' ||
      (k === 'extensions'
        ? hasExtensions
        : k === 'agent'
          ? target.agentPath
          : k === 'hooks'
            ? hookAgent && (hooksPath || tab === 'hooks')
            : mcpPath || tab === 'mcp'),
  );
  const instructions = useQuery({
    queryKey: queryKeys.instructions.target(target.name),
    queryFn: () => api.getTargetInstructions(target.name),
  });
  const files = useQuery({
    queryKey: queryKeys.targetFiles.list(target.name),
    queryFn: () => api.listTargetFiles(target.name),
  });
  // Asks Pi for its version, so it runs only once the tab is opened; the count stays after that.
  const piExtensions = useQuery({
    queryKey: queryKeys.piExtensions(target.name),
    queryFn: () => piExtensionsApi.get(target.name),
    enabled: pi && tab === 'extensions',
  });
  const ompExtensions = useQuery({
    queryKey: queryKeys.ompExtensions(target.name),
    queryFn: () => ompExtensionsApi.get(target.name),
    enabled: omp && tab === 'extensions',
  });
  const syncTab = tab === 'skill' || tab === 'agent';
  const saved = draftOf(target);
  const [draft, setDraft] = useState<Draft>(saved);
  const [saving, setSaving] = useState(false);
  const removed = useRef(false);
  const [removing, setRemoving] = useState(false);
  const [collecting, setCollecting] = useState(false);
  const [stoppingSkills, setStoppingSkills] = useState(false);
  const [resuming, setResuming] = useState(false);
  const [addingFile, setAddingFile] = useState(false);
  const skillsOn = target.skillsEnabled !== false;
  const available = useAvailableTargetsQuery({ enabled: tab === 'skill' });
  const readsFrom = target.skillsReadFrom ?? [];
  const readFromName = readsFrom[0];
  const readFrom = targets.find((x) => x.name === readFromName);
  // Everyone else reading this folder, so turning it off shows who loses the skills with it.
  const readerEntries =
    available.data?.targets.filter(
      (a) => a.name !== target.name && a.readsFrom?.includes(target.name),
    ) ?? [];
  const readerOff = (name: string) => targets.find((x) => x.name === name)?.skillsEnabled === false;
  const readers = {
    off: readerEntries.filter((a) => a.installed && readerOff(a.name)).map((a) => a.name),
    local: readerEntries.filter((a) => !a.installed && a.detected).map((a) => a.name),
    on: readerEntries.filter((a) => a.installed && !readerOff(a.name)).map((a) => a.name),
  };
  const { data: extData } = useQuery({
    queryKey: queryKeys.extrasExtensions,
    queryFn: () => api.listExtraExtensions(),
    staleTime: staleTimes.extras,
    enabled: syncTab,
  });
  const extensions = extData?.extensions ?? [];

  // Preview the draft filters once typing settles.
  const [filters, setFilters] = useState(draft);
  useEffect(() => {
    const id = setTimeout(() => setFilters(draft), 400);
    return () => clearTimeout(id);
  }, [draft]);
  const preview = useQuery({
    queryKey: queryKeys.syncMatrixPreview(
      target.name,
      filters.include,
      filters.exclude,
      filters.agentInclude,
      filters.agentExclude,
    ),
    queryFn: () =>
      api.previewSyncMatrix(
        target.name,
        filters.include,
        filters.exclude,
        filters.agentInclude,
        filters.agentExclude,
      ),
    placeholderData: keepPreviousData,
  });
  const entriesOf = (k: Kind) =>
    (preview.data?.entries ?? []).filter(
      (e) => (e.kind === 'agent') === (k === 'agent') && e.status !== 'na',
    );
  const entries = entriesOf(kind);
  const synced = entries.filter((e) => e.status === 'synced').length;
  // Each kind ties its own rules to its own rows. The key names the filters the shown rows were computed
  // for; a placeholder is the last ones' rows.
  const loaded = preview.data && !preview.isPlaceholderData;
  const skillFeedback = useFilterFeedback(
    entriesOf('skill'),
    loaded ? JSON.stringify([filters.include, filters.exclude]) : null,
  );
  const agentFeedback = useFilterFeedback(
    entriesOf('agent'),
    loaded ? JSON.stringify([filters.agentInclude, filters.agentExclude]) : null,
  );
  const feedback = kind === 'agent' ? agentFeedback : skillFeedback;

  const payload: Parameters<typeof api.updateTarget>[1] = {
    ...(!same(draft.include, saved.include) && { include: draft.include }),
    ...(!same(draft.exclude, saved.exclude) && { exclude: draft.exclude }),
    ...(draft.mode !== saved.mode && { mode: draft.mode }),
    ...(draft.naming !== saved.naming && { target_naming: draft.naming }),
    ...(!same(draft.agentInclude, saved.agentInclude) && { agent_include: draft.agentInclude }),
    ...(!same(draft.agentExclude, saved.agentExclude) && { agent_exclude: draft.agentExclude }),
    ...(draft.agentMode !== saved.agentMode && { agent_mode: draft.agentMode }),
    ...(draft.agentExtension !== saved.agentExtension && { agent_extension: draft.agentExtension }),
  };
  const dirty = Object.keys(payload).length > 0;
  const save = async () => {
    setSaving(true);
    try {
      await api.updateTarget(target.name, payload);
      // The refreshed target is the baseline for the unsaved settings guard.
      await invalidate(queryClient, 'targetsChanged');
      toast(t('targetDetail.saved', { name: targetDisplay(target.name) }), 'success');
    } catch (err) {
      toast((err as Error).message, 'error');
    } finally {
      setSaving(false);
    }
  };

  const agent = kind === 'agent';
  const include = agent ? draft.agentInclude : draft.include;
  const exclude = agent ? draft.agentExclude : draft.exclude;
  const mode = agent ? draft.agentMode : draft.mode;
  const setFiltersFor = (next: { include: string[]; exclude: string[] }) =>
    setDraft(
      agent
        ? { ...draft, agentInclude: next.include, agentExclude: next.exclude }
        : { ...draft, ...next },
    );
  const local = agent ? (target.agentLocalCount ?? 0) : target.localCount;
  // prefixed rewrites name: inside each copy, so it cannot outlive copy mode.
  const prefixedOff = draft.mode !== 'copy';
  const setSkillsMode = (m: string) => {
    let naming = draft.naming;
    if (m !== 'copy' && naming === 'prefixed')
      naming = saved.naming === 'prefixed' ? 'flat' : saved.naming;
    setDraft({ ...draft, mode: m, naming });
  };
  // What each naming does shows while it is hovered; prefixed says why it is off instead.
  const namingOptions = [
    { value: 'flat', label: 'flat', tip: t('targetDetail.namingFlat') },
    { value: 'standard', label: 'standard', tip: t('targetDetail.namingStandard') },
    {
      value: 'prefixed',
      label: 'prefixed',
      disabled: prefixedOff,
      tip: t(prefixedOff ? 'targetDetail.prefixedNeedsCopy' : 'targetDetail.namingPrefixed'),
    },
  ];
  // Another target writing this folder with other settings than the draft: each sync would undo the other's.
  const sharing = (target.skillsSharedWith ?? [])
    .map((n) => targets.find((x) => x.name === n))
    .filter((x): x is Target => !!x);
  const modeClash = agent ? undefined : sharing.find((o) => o.mode !== draft.mode);
  // Symlink links the whole folder, so naming only matters once the modes agree on something else.
  const namingClash = modeClash ? undefined : sharing.find((o) => o.targetNaming !== draft.naming);
  const sameList = (a: string[], b: string[]) =>
    a.length === b.length && [...a].sort().join('\n') === [...b].sort().join('\n');
  const filtersClash =
    modeClash || draft.mode === 'symlink'
      ? undefined
      : sharing.find(
          (o) => !sameList(o.include, draft.include) || !sameList(o.exclude, draft.exclude),
        );
  const sharedNote = (o: Target, field: 'mode' | 'naming') => {
    const theirs = field === 'mode' ? o.mode : o.targetNaming;
    return (
      <div className="ss-note warn">
        <TriangleAlert size={16} />
        <div className="flex min-w-0 flex-col gap-2">
          <span>
            {t(`targetDetail.shared.${field}`, {
              other: o.name,
              path: shortenHome(target.path),
              theirs,
              mine: draft[field],
            })}
          </span>
          <Button
            variant="secondary"
            size="sm"
            className="self-start"
            onClick={() =>
              field === 'mode' ? setSkillsMode(theirs) : setDraft({ ...draft, naming: theirs })
            }
            disabled={saving}
          >
            {t('targetDetail.shared.use', { value: theirs, other: o.name })}
          </Button>
        </div>
      </div>
    );
  };

  const tabCount = (k: (typeof tabs)[number]) =>
    k === 'skill' && !skillsOn
      ? null
      : (k === 'mcp'
          ? mcp.data && serverCount(mcp.data, client)
          : k === 'hooks'
            ? hooks.data && hookAgent && hookCount(hooks.data, hookAgent, target.project)
            : k === 'instructions'
              ? instructions.data?.read_order.filter((e) => e.read).length
              : k === 'extensions'
                ? omp
                  ? ompExtensions.data?.rows.length
                  : piExtensions.data &&
                    [...piExtensions.data.packages, ...piExtensions.data.folders].reduce(
                      (n, p) => n + p.rows.length,
                      0,
                    )
                : entriesOf(k).length) || null;
  // Name the tab after the file this target actually reads (CLAUDE.md, GEMINI.md, …).
  const instructionsTab =
    instructions.data?.supported && instructions.data.path
      ? fileName(instructions.data.path)
      : 'AGENTS.md';
  const tabLabel = (k: (typeof tabs)[number]) =>
    k === 'agent'
      ? 'Agents'
      : k === 'mcp'
        ? 'MCP'
        : k === 'hooks'
          ? 'Hooks'
          : k === 'extensions'
            ? 'Extensions'
            : k === 'instructions'
              ? instructionsTab
              : 'Skills';
  const tabLink = (k: (typeof tabs)[number]) =>
    k === 'agent'
      ? '?tab=agents'
      : k === 'mcp'
        ? '?tab=mcp'
        : k === 'hooks'
          ? '?tab=hooks'
          : k === 'extensions'
            ? '?tab=extensions'
            : k === 'instructions'
              ? '?tab=instructions'
              : '?';
  // The instruction file and the other files the tool reads; the open one always shows, taking the last slot if it has to.
  const fileTabs = [
    ...(tabs.includes('instructions')
      ? [{ id: 'instructions', label: instructionsTab, to: tabLink('instructions') }]
      : []),
    ...(files.data?.files ?? []).map((f) => ({
      id: `file:${f.path}`,
      label: f.path,
      to: `?tab=file&path=${encodeURIComponent(f.path)}`,
    })),
  ];
  const activeFile = fileTabs.find((f) => f.id === (tab === 'file' ? `file:${filePath}` : tab));
  let shownFiles = fileTabs.slice(0, MAX_FILE_TABS);
  if (activeFile && !shownFiles.includes(activeFile))
    shownFiles = [...shownFiles.slice(0, -1), activeFile];
  const hiddenFiles = fileTabs.filter((f) => !shownFiles.includes(f));
  const openFile = files.data?.files.find((f) => f.path === filePath);
  const resume = async () => {
    setResuming(true);
    try {
      await api.updateTarget(target.name, { skills_enabled: true });
      void invalidate(queryClient, 'targetsChanged');
      toast(t('targetDetail.skillsOff.resumed', { name: targetDisplay(target.name) }), 'success');
    } catch (err) {
      toast((err as Error).message, 'error');
    } finally {
      setResuming(false);
    }
  };
  const subtitle =
    tab === 'file'
      ? (openFile?.abs ?? '')
      : tab === 'mcp'
        ? (mcpPath ?? '')
        : tab === 'hooks'
          ? hooksPath || ''
          : tab === 'instructions'
            ? instructions.data?.supported
              ? (instructions.data.path ?? '')
              : ''
            : agent
              ? (target.agentPath ?? '')
              : target.path;
  return (
    <div className="animate-page-in">
      <PageHeader
        crumbs={[
          { label: t('targets.title'), to: '/targets' },
          { label: targetDisplay(target.name) },
        ]}
        title={targetDisplay(target.name)}
        subtitle={
          (subtitle || target.cli || target.dataDir) && (
            <span className="flex flex-wrap items-center gap-x-2">
              {subtitle && (
                <bdi dir="ltr" className="font-mono">
                  {shortenHome(subtitle)}
                </bdi>
              )}
              {subtitle && target.cli && <span aria-hidden>·</span>}
              {target.cli && (
                <span>
                  {t('targets.add.accountCli')}{' '}
                  <bdi dir="ltr" className="font-mono">
                    {shortenHome(target.cli)}
                  </bdi>
                </span>
              )}
              {(subtitle || target.cli) && target.dataDir && <span aria-hidden>·</span>}
              {target.dataDir && (
                <span>
                  {t('targets.add.accountDataDir')}{' '}
                  <bdi dir="ltr" className="font-mono">
                    {shortenHome(target.dataDir)}
                  </bdi>
                </span>
              )}
            </span>
          )
        }
        actions={
          <>
            <span className="flex items-center gap-0.5">
              {target.runCommand && (
                <RunCommandButton command={target.runCommand} className={ACTION_ICON} />
              )}
              {tab === 'skill' && (
                <Tooltip content={`${t('analyze.open')}\n${t('targetDetail.analyzeTip')}`}>
                  <Link
                    to={`/context?target=${encodeURIComponent(target.name)}`}
                    className={ACTION_ICON}
                    aria-label={t('analyze.open')}
                  >
                    <Gauge size={16} />
                  </Link>
                </Tooltip>
              )}
              <Tooltip content={`${t('targetDetail.remove')}\n${t('targets.remove.subtitle')}`}>
                <button
                  type="button"
                  className={`${ACTION_ICON} hover:!bg-bad-bg hover:!text-bad`}
                  aria-label={t('targetDetail.remove')}
                  onClick={() => setRemoving(true)}
                >
                  <Trash2 size={16} />
                </button>
              </Tooltip>
            </span>
            {/* A switch on the MCP tab saves as it flips; the instructions tab saves its own file. */}
            {syncTab && (skillsOn || agent) && (
              <Button variant="primary" onClick={save} loading={saving} disabled={!dirty}>
                {t('common.save')}
              </Button>
            )}
          </>
        }
      />

      {target.warnings?.map((warning) => {
        const diagnostic = targetWarning(warning);
        return (
          <div key={warning} className="ss-note warn mb-3" role="status">
            <span>
              {diagnostic ? (
                <>
                  <bdi dir="ltr" className="font-mono">
                    {diagnostic.path}
                  </bdi>
                  : {t(diagnostic.key, { name: targetDisplay(target.name) })}
                </>
              ) : (
                warning
              )}
            </span>
          </div>
        );
      })}
      {/* A Muse account gets plugins only with a data_dir; after creation only the config file can add one. */}
      {target.agent === 'muse' && !target.dataDir && (
        <div className="ss-note mb-3 items-center" role="status">
          <Info size={16} className="shrink-0 text-ink-3" />
          <span className="flex min-w-0 flex-1 flex-col gap-1">
            <span>{t('targetDetail.museNoDataDir')}</span>
            <span className="text-ink-2">
              {t('targetDetail.museNoDataDirFix')}{' '}
              <code className="break-all font-mono text-[12px] text-ink">
                data_dir: ~/.local/share/{target.name}/muse
              </code>
            </span>
          </span>
          <Link to="/config?section=targets" className="ss-btn sm shrink-0">
            {t('targetDetail.museNoDataDirOpen')}
          </Link>
        </div>
      )}

      {tabs.length > 1 && (
        <Tabs className="mb-7" aria-label={t('targetDetail.tabs')}>
          {tabs
            .filter((k) => k !== 'instructions')
            .map((k) => (
              <TabLink
                key={k}
                to={tabLink(k)}
                replace
                on={tab === k}
                count={tabCount(k) ?? undefined}
              >
                {tabLabel(k)}
              </TabLink>
            ))}
          {shownFiles.map((f) => (
            <TabLink
              key={f.id}
              to={f.to}
              replace
              on={f === activeFile}
              title={f.label}
              count={f.id === 'instructions' ? (tabCount('instructions') ?? undefined) : undefined}
            >
              <span className="max-w-[180px] truncate">{f.label}</span>
            </TabLink>
          ))}
          {hiddenFiles.length > 0 && <FileTabMenu files={hiddenFiles} />}
          {files.data?.root && (
            <span>
              <button
                type="button"
                className="grid h-6 w-6 place-items-center rounded-full border border-dashed border-line-2 text-ink-3 hover:border-ink hover:text-ink"
                aria-label={t('targetFiles.add')}
                title={t('targetFiles.add')}
                onClick={() => setAddingFile(true)}
              >
                <Plus size={14} />
              </button>
            </span>
          )}
        </Tabs>
      )}

      {tab === 'file' ? (
        <TargetFileTab
          key={filePath}
          target={target.name}
          path={filePath}
          project={files.data?.project ?? false}
        />
      ) : tab === 'instructions' ? (
        <TargetInstructions name={target.name} />
      ) : tab === 'mcp' ? (
        mcp.data ? (
          <TargetMCP name={client} data={mcp.data} />
        ) : mcp.error ? (
          <div className="ss-note bad">
            <span className="flex-1">{mcp.error.message}</span>
          </div>
        ) : (
          <PageSkeleton />
        )
      ) : tab === 'extensions' ? (
        omp ? (
          <TargetOmpExtensions name={target.name} />
        ) : (
          <TargetPiExtensions name={target.name} />
        )
      ) : tab === 'hooks' && hookAgent ? (
        hooks.data ? (
          <TargetHooks agent={hookAgent} data={hooks.data} project={target.project} />
        ) : hooks.error ? (
          <div className="ss-note bad">
            <span className="flex-1 whitespace-pre-wrap">{hooks.error.message}</span>
          </div>
        ) : (
          <PageSkeleton />
        )
      ) : !agent && !skillsOn ? (
        <RailLayout
          rail={
            // Sync still writes the budget for a target whose skills are off, so it stays reachable here.
            target.skillListing && (
              <SkillListingLimit target={target} listing={target.skillListing} />
            )
          }
        >
          <EmptyState
            className="!py-16 [&>p]:max-w-md"
            icon={CirclePause}
            title={t('targetDetail.skillsOff.title', { name: targetDisplay(target.name) })}
            description={
              <>
                {t('targetDetail.skillsOff.noWrites', { path: shortenHome(target.path) })}
                <br />
                {readFrom
                  ? t(plural('targetDetail.skillsOff.readsFrom', readFrom.linkedCount), {
                      name: targetDisplay(target.name),
                      from: readFrom.name,
                      path: shortenHome(readFrom.path),
                      count: readFrom.linkedCount,
                    })
                  : t('targetDetail.skillsOff.generic')}
              </>
            }
            action={
              <Button variant="secondary" onClick={resume} loading={resuming}>
                {t('targetDetail.skillsOff.resume')}
              </Button>
            }
          />
        </RailLayout>
      ) : (
        <RailLayout
          rail={
            <>
              <FilterCard
                key={kind}
                kind={kind}
                include={include}
                exclude={exclude}
                onChange={setFiltersFor}
                entries={preview.data ? entries : undefined}
                error={preview.error}
                symlink={mode === 'symlink'}
                disabled={saving}
                feedback={feedback}
                note={
                  !agent &&
                  (target.skillsAlsoReadBy?.length ?? 0) > 0 && (
                    <p className="text-xs leading-normal text-ink-2">
                      {t('targetDetail.alsoReadBy.filterHint', {
                        names: joinList(target.skillsAlsoReadBy ?? [], locale),
                      })}
                    </p>
                  )
                }
              />
              {!agent && filtersClash && (
                <div className="ss-note warn">
                  <TriangleAlert size={16} />
                  <div className="flex min-w-0 flex-col gap-2">
                    <span>
                      {t('targetDetail.shared.filters', {
                        other: filtersClash.name,
                        path: shortenHome(target.path),
                      })}
                    </span>
                    <Button
                      variant="secondary"
                      size="sm"
                      className="self-start"
                      onClick={() =>
                        setDraft({
                          ...draft,
                          include: filtersClash.include,
                          exclude: filtersClash.exclude,
                        })
                      }
                      disabled={saving}
                    >
                      {t('targetDetail.shared.useFilters', { other: filtersClash.name })}
                    </Button>
                  </div>
                </div>
              )}
              {/* Mode and naming (or an Agent's extension and mode) share one card, ruled between, so
                  the rail reads as cards from top to bottom. */}
              <div className="ss-box flex flex-col !p-0 [&>*+*]:[border-top:var(--sep)]">
                {agent && (
                  <div className="flex flex-col gap-2.5 px-5 py-4">
                    <h3 className="text-[15px] font-semibold">{t('extras.modal.colExtension')}</h3>
                    <Select
                      value={draft.agentExtension}
                      // An extension converts each agent, so it always writes copies
                      onChange={(v) =>
                        setDraft({
                          ...draft,
                          agentExtension: v,
                          ...(v ? { agentMode: 'copy' } : {}),
                        })
                      }
                      options={[
                        { value: '', label: t('extras.noExtension') },
                        ...[
                          ...new Set([
                            ...extensions,
                            ...(draft.agentExtension ? [draft.agentExtension] : []),
                          ]),
                        ].map((e) => ({ value: e, label: e })),
                      ]}
                      disabled={saving || (extensions.length === 0 && !draft.agentExtension)}
                    />
                    <span className="text-[12.5px] text-ink-3">
                      {t('extras.hint.extension')}{' '}
                      {extensions.length === 0 && (
                        <Link
                          to="/config?tab=extensions"
                          className="font-semibold text-ink-2 hover:text-ink"
                        >
                          {t('extras.installExtensionHint')}
                        </Link>
                      )}
                    </span>
                  </div>
                )}
                <div className="px-5 py-4">
                  <ModeField
                    kind={kind}
                    mode={mode}
                    onChange={(m) =>
                      agent ? setDraft({ ...draft, agentMode: m }) : setSkillsMode(m)
                    }
                    disabled={saving || (agent && draft.agentExtension !== '')}
                  >
                    {modeClash && sharedNote(modeClash, 'mode')}
                  </ModeField>
                </div>

                {!agent && draft.mode !== 'symlink' && (
                  <div className="flex flex-col gap-2.5 px-5 py-4">
                    <h3 className="flex items-center gap-2 text-[15px] font-semibold">
                      {t('targetDetail.naming')}
                      {draft.naming !== saved.naming && (
                        <span className="ss-tag inf">{t('targetDetail.pending')}</span>
                      )}
                    </h3>
                    <SegmentedControl
                      value={draft.naming}
                      onChange={(naming) => setDraft({ ...draft, naming })}
                      options={namingOptions}
                      className="self-start"
                    />
                    {namingClash && sharedNote(namingClash, 'naming')}
                    {targetSkipHints(target).length > 0 && (
                      <span className="text-[13px] text-warn">
                        {t(plural('sync.skipped', target.skippedSkillCount ?? 0), {
                          count: target.skippedSkillCount ?? 0,
                          name: targetDisplay(target.name),
                        })}{' '}
                        {targetSkipHints(target)
                          .map((key) => t(key, { name: targetDisplay(target.name) }))
                          .join(' ')}
                      </span>
                    )}
                  </div>
                )}
              </div>

              {!agent && target.skillListing && (
                <SkillListingLimit target={target} listing={target.skillListing} />
              )}

              {local > 0 && !(agent && target.agentExtension) && (
                <div className="ss-box flex flex-col gap-3">
                  <span className="flex items-center gap-2 font-semibold">
                    <ArrowDownToLine size={16} />
                    {t('targetDetail.collect')}
                  </span>
                  <p className="text-[13px] text-ink-2">
                    {t(plural(`targetDetail.collectHint.${agent ? 'agents' : 'skills'}`, local), {
                      count: local,
                    })}
                  </p>
                  <Button variant="secondary" onClick={() => setCollecting(true)}>
                    {t(plural(`collectDialog.run.${kind}`, local), { count: local })}
                  </Button>
                </div>
              )}
            </>
          }
        >
          <section className="flex flex-col gap-3">
            <ProjectSectionHead
              icon={agent ? <Bot size={16} /> : <Puzzle size={16} />}
              title={t(`targetDetail.syncTo.${agent ? 'agents' : 'skills'}`, {
                name: targetDisplay(target.name),
              })}
              count={preview.data ? `${synced} / ${entries.length}` : undefined}
              hint={t(`targetDetail.syncHint.${agent ? 'agents' : 'skills'}`, {
                name: targetDisplay(target.name),
              })}
            >
              {!agent && (
                // Turning skills off asks first: it says who else loses them.
                <button
                  type="button"
                  role="switch"
                  aria-checked
                  aria-label={t('targetDetail.syncTo.skills', { name: targetDisplay(target.name) })}
                  className="grid h-7 shrink-0 place-items-center disabled:opacity-50"
                  disabled={saving}
                  onClick={() => setStoppingSkills(true)}
                >
                  <SwitchMark checked />
                </button>
              )}
            </ProjectSectionHead>
            {!agent && (target.skillsAlsoReadBy?.length ?? 0) > 0 && (
              <TargetRow
                sentence={t('targetDetail.alsoReadBy.sentence', { names: NAMES })}
                names={target.skillsAlsoReadBy ?? []}
              />
            )}
            {!agent && readsFrom.length > 0 && (
              <TargetRow
                sentence={t('targetDetail.readsFrom.sentence', { names: NAMES })}
                names={readsFrom}
              />
            )}
            {mode === 'symlink' ? (
              <div className="ss-note inf">
                <span className="flex-1">{t('targetDetail.symlinkNoFilters')}</span>
              </div>
            ) : (
              <PreviewList
                key={kind}
                kind={kind}
                entries={entries}
                include={include}
                exclude={exclude}
                onChange={setFiltersFor}
                loading={preview.isPending}
                error={preview.error}
                disabled={saving}
                feedback={feedback}
              />
            )}
          </section>
        </RailLayout>
      )}

      {/* Settings survive ordinary tab switches. File editors need their own router blocker. */}
      {dirty && tab !== 'instructions' && tab !== 'file' && (
        <UnsavedChangesGuard
          shouldBlock={({ currentLocation, nextLocation }) => {
            if (removed.current) return false;
            const nextTab = new URLSearchParams(nextLocation.search).get('tab');
            return (
              currentLocation.pathname !== nextLocation.pathname ||
              nextTab === 'instructions' ||
              nextTab === 'file'
            );
          }}
          onDiscard={() => setDraft(saved)}
        />
      )}
      {removing && (
        <RemoveTargetDialog
          target={target}
          onClose={() => setRemoving(false)}
          onRemoved={(warnings) => {
            removed.current = true;
            void invalidate(queryClient, 'targetsChanged');
            toast(t('targets.targetRemoved', { name: targetDisplay(target.name) }), 'success');
            warnings.forEach((warning) => toast(warning, 'warning'));
            void navigate('/targets');
          }}
        />
      )}
      {stoppingSkills && (
        <SkillsOffDialog
          target={target}
          readFrom={readFrom}
          readers={readers}
          managed={tabs.filter((k) => k !== 'skill').map(tabLabel)}
          onClose={() => setStoppingSkills(false)}
          onStopped={(removed) => {
            setStoppingSkills(false);
            void invalidate(queryClient, 'targetsChanged');
            toast(
              t(plural('targetDetail.skillsOff.stopped', removed), {
                name: targetDisplay(target.name),
                count: removed,
              }),
              'success',
            );
          }}
        />
      )}
      {addingFile && files.data?.root && (
        <AddFileDialog
          target={target.name}
          root={files.data.root}
          onClose={() => setAddingFile(false)}
          onAdded={(path) => {
            setAddingFile(false);
            void navigate(`?tab=file&path=${encodeURIComponent(path)}`, { replace: true });
          }}
        />
      )}
      {collecting && (
        <CollectDialog target={target.name} kind={kind} onClose={() => setCollecting(false)} />
      )}
    </div>
  );
}
