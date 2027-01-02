import { useEffect, useState, type ReactNode } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowRightLeft,
  CircleArrowUp,
  ChevronRight,
  Download,
  FolderOpen,
  HardDrive,
  Package,
  PanelRight,
  Pause,
  Play,
  Plus,
  RefreshCw,
  Share2,
  Trash2,
  TriangleAlert,
  X,
} from 'lucide-react';
import {
  byPlugin,
  manageableTargets,
  nativeShareTarget,
  piShareCommand,
  shareAgent,
  pluginShareCommand,
  pluginsApi,
  targetMap,
  type PluginTarget,
  type PluginInventory,
  type PluginPlan,
} from '../api/plugins';
import AgentIcon from '../components/AgentIcon';
import AgentTile from '../components/AgentTile';
import { useAppContext } from '../context/AppContext';
import Button from '../components/Button';
import PluginPicture from '../components/plugins/PluginPicture';
import { Checkbox } from '../components/Checkbox';
import DialogHeader from '../components/DialogHeader';
import DialogShell from '../components/DialogShell';
import EmptyState from '../components/EmptyState';
import IconButton from '../components/IconButton';
import PageHeader from '../components/PageHeader';
import { PageSkeleton } from '../components/Skeleton';
import SourcePathButton from '../components/SourcePathButton';
import { SkillContextMenu, type ContextMenuItem } from '../components/TargetMenu';
import { Select } from '../components/Select';
import Spinner from '../components/Spinner';
import { RailLayout, SyncBox } from '../components/StatusRail';
import { useBundles } from '../components/bundles/useBundles';
import { updateAvailable as bundleUpdateAvailable } from '../components/bundles/bundleView';
import BundleAddDialog from '../components/plugins/BundleAddDialog';
import PluginAddDialog from '../components/plugins/PluginAddDialog';
import PluginFilesDialog from '../components/plugins/PluginFilesDialog';
import PluginLocalDialog from '../components/plugins/PluginLocalDialog';
import PluginShareDialog from '../components/plugins/PluginShareDialog';
import PluginUpdateDialog from '../components/plugins/PluginUpdateDialog';
import UnpackedPluginRow from '../components/plugins/UnpackedPluginRow';
import { useAvailableTargetsQuery, useSyncedTargetsQuery } from '../hooks/useSharedQueries';
import { roamSourceText } from '../components/plugins/roamCommand';
import PluginAgents from '../components/plugins/PluginAgents';
import CheckProgress from '../components/plugins/CheckProgress';
import DrawnCheck from '../components/DrawnCheck';
import { keyedMessage, keyedText, outcomeStatus } from '../components/plugins/outcomeText';
import {
  bulkActions,
  groupKey,
  herdrPackageTest,
  importPackageNames,
  importRequest,
  installedVersion,
  packageRecipe,
  usePluginsFlow,
} from '../components/plugins/pluginsFlow';
import PluginList, { AddedComponents, VersionChange } from '../components/plugins/PluginList';
import { PluginRunLine, UnchangedRuns } from '../components/plugins/PluginRuns';
import { useT, plural } from '../i18n';
import { useSlow } from '../hooks/useSlow';
import { roamKey, useRoamChecks } from '../components/plugins/useRoamChecks';
import { queryKeys } from '../lib/queryKeys';
import { invalidate } from '../lib/queryEvents';
import { bulkGhost } from '../lib/exitGhost';
import ConfirmDialog from '../components/ConfirmDialog';

/** The selection bar's `working` key: a package name has no `:`, so no row's key matches it. */
const BULK = ':bulk';

/** Preview notes for a Herdr placement: a mod's dock or the Skillshare panel goes into the
 * layout in use, a new clone of one of Herdr's own layouts, or the clone made earlier. */
const HERDR_PREVIEW = {
  dock: {
    edit: 'plugins.herdrDockPreview',
    clone: 'plugins.herdrDockClonePreview',
    switch: 'plugins.herdrDockReusePreview',
  },
  panel: {
    edit: 'plugins.herdrPanelPreview',
    clone: 'plugins.herdrPanelClonePreview',
    switch: 'plugins.herdrPanelReusePreview',
  },
} as const;

function herdrPreviewKey(plan: NonNullable<PluginPlan['herdrPanel']>) {
  const keys = HERDR_PREVIEW[plan.mod ? 'dock' : 'panel'];
  if (plan.clone) return keys.clone;
  return plan.switch ? keys.switch : keys.edit;
}

export default function PluginsPage() {
  const { isProjectMode } = useAppContext();
  const synced = useSyncedTargetsQuery().data?.targets ?? [];
  const available = useAvailableTargetsQuery({ enabled: !isProjectMode });
  const showRoam =
    !isProjectMode &&
    (synced.some((x) => x.name === 'pi-roam') ||
      !!available.data?.targets.some((x) => x.name === 'pi-roam' && (x.detected || x.installed)));

  const t = useT();
  const cache = useQueryClient();
  const roam = useRoamChecks(showRoam);
  const [roamSource, setRoamSource] = useState('');
  const [roamOpen, setRoamOpen] = useState(false);
  // Config answers at once; asking every Agent's CLI takes seconds. The plugin list is drawn
  // from the quick answer until full inventory supplies verified packages and Agents.
  const quick = useQuery({
    queryKey: queryKeys.pluginPackages,
    queryFn: () => pluginsApi.list(false),
  });
  // The Agents panel shows each Agent as it answers; the rest of the page waits for all of them.
  const [answered, setAnswered] = useState<Record<string, PluginInventory['hosts'][number]>>({});
  const full = useQuery({
    queryKey: queryKeys.plugins,
    queryFn: ({ signal }) => {
      setAnswered({});
      return pluginsApi.hosts((h) => setAnswered((prev) => ({ ...prev, [h.target]: h })), signal);
    },
  });
  // Unpacked plugins list with the native ones; their update check runs with the page.
  const { bundles, checks: bundleChecks, recheck: recheckBundles } = useBundles();
  const hostsReady = !!full.data;
  const hostsSlow = useSlow(!hostsReady, 10000);
  const base = full.data ?? quick.data;
  const data = base && { ...base, hosts: full.data?.hosts ?? [] };
  const error = quick.error ?? full.error;
  const [adding, setAdding] = useState<{
    source?: string;
    name?: string;
    targets?: PluginTarget[];
    bound?: PluginInventory['packages'][string]['bindings'];
    recorded?: ReturnType<typeof packageRecipe>;
  } | null>(null);
  // A target page links here with ?add=<target> to add a plugin for that target.
  const [params, setParams] = useSearchParams();
  useEffect(() => {
    const target = params.get('add');
    if (target === null) return;
    setAdding({ targets: target ? [target] : [] });
    setParams({}, { replace: true });
  }, [params, setParams]);
  // Another page links here with ?bundle=<name> to change the skills and MCP servers an unpacked plugin added.
  const editBundle = params.get('bundle');
  const [importing, setImporting] = useState(false);
  const [importNames, setImportNames] = useState<Record<string, string>>({});
  // Record each Claude or Codex import's native ID in shared config, so other machines install it natively.
  const [shareNative, setShareNative] = useState(false);
  // Rows ticked for one batch import, as `${target}:${id}`.
  const [picked, setPicked] = useState<Set<string>>(new Set());
  // The Agent the import dialog lists, picked on its left.
  const [importAt, setImportAt] = useState('');
  const [sharing, setSharing] = useState<string[] | null>(null);
  const [localFor, setLocalFor] = useState<string | null>(null);
  const [browsing, setBrowsing] = useState<{ name: string; source?: string } | null>(null);
  const [menu, setMenu] = useState<{ x: number; y: number; items: ContextMenuItem[] } | null>(null);
  // Packages ticked for the selection bar, across every section.
  const [selected, setSelected] = useState<Set<string>>(() => new Set());
  // Removing several packages asks first; the review that follows shows what each Agent loses.
  const [confirmRemove, setConfirmRemove] = useState<{ names: string[]; key: string } | null>(null);
  const select = (names: string[], on: boolean) =>
    setSelected((prev) => {
      const next = new Set(prev);
      names.forEach((name) => (on ? next.add(name) : next.delete(name)));
      return next;
    });
  const refresh = () => void invalidate(cache, 'pluginsChanged');
  const {
    busy: changing,
    working,
    failure,
    review,
    updates,
    outcomes,
    checked,
    checking,
    checkProgress,
    checkFailures,
    batch,
    pendingUpdates,
    preview,
    begin,
    apply,
    selectTarget,
    selectMany,
    selectLocal,
    check,
    updateMany,
    importMany,
    stopBatch,
    closeBatch,
    closeReview,
    clearResult,
    todo,
    active,
    idle,
    changed,
    isPi,
  } = usePluginsFlow({
    t,
    inventory: data,
    refresh,
    onPreviewed: () => {
      setAdding(null);
      setImporting(false);
    },
  });
  const busy = changing || roam.busy;
  const [updating, setUpdating] = useState(false);
  // A check the user started that found nothing to update or look at says so on its button for a
  // moment; anything else opens the update dialog. A later check or update found takes the button back.
  const [allCurrent, setAllCurrent] = useState(false);
  // The last check left imports unchecked, which their own Agents check.
  const [importsLeft, setImportsLeft] = useState(false);
  useEffect(() => {
    if (!allCurrent) return;
    const id = setTimeout(() => setAllCurrent(false), 2500);
    return () => clearTimeout(id);
  }, [allCurrent]);
  // A change with no Agent is to Skillshare itself: the plugin was only added to it, or removed from it.
  const agentLabel = (target: string) =>
    pluginTargets[target]?.label ?? (target || t('plugins.skillshareOnly'));
  if (!data && !error) return <PageSkeleton />;
  const actionText = (action: string) =>
    t(
      (
        {
          noop: 'plugins.noChanges',
          skip: 'plugins.outcome.skipped',
          install: 'resources.install',
          import: 'plugins.import',
          update: 'plugins.update',
          remove: 'plugins.remove',
          uninstall: 'plugins.remove',
          forget: 'plugins.remove',
          selection: 'common.save',
          record: 'plugins.record',
          blocked: 'plugins.blocked',
        } as Record<string, string>
      )[action] ?? 'plugins.pending',
    );
  const pluginTargets = targetMap(data?.targetDefinitions);
  const packages = Object.entries(data?.packages ?? {});
  // A plugin with no Agent yet has only what was recorded when it was added.
  // Plugins first: a machine without Pi stops the pasted list at the first Pi package, with every plugin already added.
  const shareable = packages
    .map(([name, pack]) => {
      const bound = Object.values(pack.bindings);
      const command = pluginShareCommand(name, packageRecipe(pack));
      if (command) return { name, pi: false, command, quiet: `${command} --no-tui` };
      // Pi's own source for the package: recorded as the source when Skillshare added it, as the binding's id when it was imported.
      const npm =
        [pack.source, ...bound.flatMap((b) => [b?.source, b?.id])].find((s) =>
          s?.startsWith('npm:'),
        ) ?? '';
      // A package only Oh My Pi has is shared to Oh My Pi; Pi installs any other.
      const target = shareAgent(data?.targetDefinitions, Object.keys(pack.bindings));
      return {
        name,
        pi: true,
        command: piShareCommand(name, npm, true),
        quiet: `${piShareCommand(name, npm, false, target)} --no-tui`,
      };
    })
    .filter((p) => p.command)
    .sort((a, b) => Number(a.pi) - Number(b.pi));
  const pending = todo.length;
  const updatable = pendingUpdates.length + roam.updates.length;
  // "All current" counts the unpacked plugins too, whose check runs beside the native one.
  const showCurrent =
    allCurrent &&
    !roam.failed &&
    updatable === 0 &&
    !bundles.some((b) => bundleUpdateAvailable(bundleChecks.get(b.bundle.name)));
  const actionTone = (action: string) =>
    action === 'blocked' ? 'bad' : action === 'noop' ? '' : action === 'skip' ? 'warn' : 'inf';
  // Not every Agent can be updated from here, and a deselected one has nothing installed; the preview names the ones that are.
  const updatableTargets = (name: string) => {
    const bindings = data?.packages[name]?.bindings ?? {};
    return Object.keys(bindings).filter(
      (key) => bindings[key]?.sync !== false && pluginTargets[key]?.operations.includes('update'),
    );
  };
  const openMenu = (e: React.MouseEvent<HTMLButtonElement>, name: string) => {
    const r = e.currentTarget.getBoundingClientRect();
    const bindings = data?.packages[name]?.bindings ?? {};
    const source = Object.values(bindings).find((b) => b?.source)?.source;
    const updatable = updatableTargets(name);
    const manageable = data ? manageableTargets(data, name) : [];
    const herdr = bindings['herdr-app'];
    setMenu({
      x: r.left,
      y: r.bottom + 4,
      items: [
        {
          key: 'sync',
          label: t('plugins.syncOne'),
          icon: <RefreshCw size={14} />,
          onSelect: () => begin({ action: 'sync', name }, name),
        },
        ...(updatable.length > 0
          ? [
              {
                key: 'update',
                label: t('plugins.updateLatest'),
                icon: <CircleArrowUp size={14} />,
                onSelect: () => begin({ action: 'update', name, targets: updatable }, name),
              },
            ]
          : []),
        ...(manageable.length > 0
          ? [
              {
                key: 'manage',
                label: t('plugins.manage'),
                description: manageable.map(agentLabel).join(', '),
                icon: <ArrowRightLeft size={14} />,
                onSelect: () => begin({ action: 'manage', name, targets: manageable }, name),
              },
            ]
          : []),
        // Adding the mod again from where it came from keeps its files and adds only the panel.
        ...(herdr?.herdrPanelMissing
          ? [
              {
                key: 'herdr-panel',
                label: t('plugins.showHerdrPanel'),
                icon: <PanelRight size={14} />,
                onSelect: () =>
                  begin(
                    {
                      action: 'add',
                      name,
                      source: herdr.source,
                      sourceRef: herdr.sourceRef,
                      plugin: herdr.plugin,
                      targets: ['herdr-app'],
                      herdrAuto: true,
                    },
                    name,
                  ),
              },
            ]
          : []),
        // Only a plugin added from a source has a local copy to read; an imported one lives in its Agent.
        ...(source
          ? [
              {
                key: 'files',
                label: t('plugins.viewFiles'),
                icon: <FolderOpen size={14} />,
                onSelect: () => setBrowsing({ name, source }),
              },
            ]
          : []),
        ...(shareable.some((p) => p.name === name)
          ? [
              {
                key: 'share',
                label: t('plugins.share'),
                icon: <Share2 size={14} />,
                onSelect: () => setSharing([name]),
              },
            ]
          : []),
        // A package with no Agent yet has no selection to set.
        ...(Object.keys(bindings).length > 0
          ? [
              {
                key: 'local',
                label: t('plugins.local.menu'),
                icon: <HardDrive size={14} />,
                onSelect: () => setLocalFor(name),
              },
            ]
          : []),
        {
          key: 'remove',
          label: t('plugins.remove'),
          icon: <Trash2 size={14} />,
          danger: true,
          onSelect: () => begin({ action: 'remove', name }, name),
        },
      ],
    });
  };
  /** The packages one source added, at once: each action is one request for all of them. */
  const openGroupMenu = (e: React.MouseEvent<HTMLButtonElement>, members: string[]) => {
    const r = e.currentTarget.getBoundingClientRect();
    const key = groupKey(members);
    if (!data) return;
    const { off, on, removable, picks } = bulkActions(data, members, pendingUpdates);
    setMenu({
      x: r.left,
      y: r.bottom + 4,
      items: [
        ...(picks.length > 0
          ? [
              {
                key: 'update',
                label: t('plugins.groupUpdate'),
                icon: <CircleArrowUp size={14} />,
                // The batch shows its progress and failures in the update dialog.
                onSelect: () => {
                  setUpdating(true);
                  void updateMany(picks);
                },
              },
            ]
          : []),
        ...(off.length > 0
          ? [
              {
                key: 'enable',
                label: t('plugins.groupEnable'),
                icon: <Play size={14} />,
                onSelect: () => void selectMany(off, true, key),
              },
            ]
          : []),
        ...(on.length > 0
          ? [
              {
                key: 'disable',
                label: t('plugins.groupDisable'),
                icon: <Pause size={14} />,
                onSelect: () => void selectMany(on, false, key),
              },
            ]
          : []),
        ...(removable.length > 0
          ? [
              {
                key: 'remove',
                label: t('plugins.groupRemove'),
                icon: <Trash2 size={14} />,
                danger: true,
                onSelect: () => setConfirmRemove({ names: removable, key }),
              },
            ]
          : []),
      ],
    });
  };
  const names = Object.keys(data?.packages ?? {});
  const piPackages = names.filter(isPi);
  const isHerdr = herdrPackageTest(data);
  const herdrPackages = names.filter(isHerdr);
  const plugins = names.filter((name) => !isPi(name) && !isHerdr(name));
  // A removed package leaves the selection with its row, so one added again later comes back unticked.
  const ticked = names.filter((name) => selected.has(name));
  if (data && ticked.length < selected.size) setSelected(new Set(ticked));
  const bulk = data && bulkActions(data, ticked, pendingUpdates);
  // A section's "select all" shows while some of it is not ticked.
  const selectAll = (shown: string[], name: string) =>
    shown.some((n) => !selected.has(n)) && (
      <button type="button" className="more" onClick={() => select(shown, true)}>
        {t('resources.select.group', { name })}
      </button>
    );
  const list = (shown: string[], kind?: 'pi' | 'herdr', after?: ReactNode) =>
    data && (
      <PluginList
        inventory={data}
        names={shown}
        kind={kind}
        updates={updates}
        checkFailures={checkFailures}
        busy={busy}
        working={working}
        onToggle={(name, target, on) => void selectTarget(name, target, on)}
        onMenu={openMenu}
        onGroupMenu={openGroupMenu}
        ticked={selected}
        onTick={select}
        onAdd={begin}
        onBlocked={(name, source) =>
          setAdding({
            name,
            source,
            bound: data.packages[name]?.bindings,
            recorded: packageRecipe(data.packages[name]),
          })
        }
      >
        {after}
      </PluginList>
    );
  const importHosts = (data?.hosts ?? []).map((h) => {
    const locked = !pluginTargets[h.target]?.operations.includes('import');
    // What Skillshare installed or already imported into this Agent has nothing left to import.
    const managed = new Set(
      Object.values(data?.packages ?? {}).map((p) => p.bindings[h.target]?.id),
    );
    const importable = h.installed.filter((i) => !managed.has(i.id));
    // A filtered install keeps native fields the user should see in its own review, so it is imported one at a time.
    const pickable = locked
      ? []
      : importable.filter((i) => !i.filtered).map((i) => `${h.target}:${i.id}`);
    return {
      h,
      locked,
      importable,
      pickable,
      ticked: pickable.filter((k) => picked.has(k)).length,
    };
  });
  // Until one is picked, the dialog opens on the first Agent with something to import.
  const importShown =
    importHosts.find(({ h }) => h.target === importAt) ??
    importHosts.find(({ importable }) => importable.length > 0) ??
    importHosts[0];
  const importFor = (target: string, id: string) =>
    importRequest(
      target,
      id,
      importNames[`${target}:${id}`],
      shareNative && nativeShareTarget(data?.targetDefinitions, target),
    );
  // A tick on a row that stopped being pickable since (a refetch filtered it) is not sent.
  const pickedRequests = importHosts.flatMap(({ h, importable, pickable }) =>
    importable
      .filter((i) => picked.has(`${h.target}:${i.id}`) && pickable.includes(`${h.target}:${i.id}`))
      .map((i) => importFor(h.target, i.id)),
  );
  const togglePicks = (keys: string[], on: boolean) =>
    setPicked((prev) => {
      const next = new Set(prev);
      for (const k of keys) {
        if (on) next.add(k);
        else next.delete(k);
      }
      return next;
    });
  const addActions = (
    <>
      <Button
        variant="secondary"
        disabled={busy}
        onClick={() => {
          setImportAt('');
          setImporting(true);
        }}
      >
        <Download size={15} />
        {t('plugins.import')}
      </Button>
      <Button disabled={busy} onClick={() => setAdding({})}>
        <Plus size={15} />
        {t('plugins.add')}
      </Button>
    </>
  );

  // State, not inventory: what Sync would do, then which Agents can take part.
  const rail = data && (
    <>
      {(packages.length > 0 || outcomes.length > 0) && (
        // What config recorded as pending is known at once; the rest, and "synced", only after the Agents answered.
        <SyncBox
          tone={pending > 0 ? 'warn' : hostsReady ? 'ok' : 'busy'}
          state={
            pending > 0
              ? t(plural('plugins.pendingCount', pending), { count: pending })
              : t(hostsReady ? 'targets.state.synced' : 'plugins.checking')
          }
        >
          {pending > 0 && (
            <>
              <div className="flex flex-col gap-1">
                {byPlugin(todo, (x) => x.word).map((x) => (
                  <PluginRunLine
                    key={`${x.name}:${x.word}`}
                    name={x.name}
                    targets={x.targets}
                    label={agentLabel}
                    right={<span className="ss-tag inf">{x.word}</span>}
                  />
                ))}
              </div>
              <Button
                className="w-full justify-center"
                disabled={busy}
                onClick={() => begin({ action: 'sync' }, 'sync')}
              >
                {/* The spinner takes the icon's place, so the label does not shift while the preview loads. */}
                {working === 'sync' ? (
                  <span className="grid size-[15px] place-items-center" aria-hidden="true">
                    <span className="spin animate-spin" />
                  </span>
                ) : (
                  <RefreshCw size={15} />
                )}
                {t('plugins.sync')}
              </Button>
              <p className="text-xs leading-normal text-ink-2">{t('plugins.syncHint')}</p>
            </>
          )}
          {/* Outcomes of the action just run, not plugin state, so they live with Sync instead of reading as more inventory. */}
          {outcomes.length > 0 && (
            <div aria-live="polite" className="flex flex-col gap-1.5">
              <div className="flex items-center text-xs font-semibold text-ink-3">
                {t('plugins.lastRun')}
                <IconButton
                  className="ml-auto"
                  size="sm"
                  icon={<X size={14} />}
                  label={t('common.close')}
                  onClick={clearResult}
                />
              </div>
              {changed.map((r) => (
                <PluginRunLine
                  key={`${r.name}:${r.status}:${r.note}`}
                  name={r.name}
                  targets={r.targets}
                  label={agentLabel}
                  note={r.note}
                  className={r.status === 'failed' ? 'rounded-lg bg-bad-bg px-3 py-2' : ''}
                  right={
                    <span
                      className={`ss-st ${r.status === 'failed' ? 'bad' : r.status === 'skipped' ? 'warn' : ''}`}
                    >
                      {outcomeStatus(t, r.status)}
                    </span>
                  }
                />
              ))}
              <UnchangedRuns
                runs={outcomes.filter((r) => r.status === 'unchanged' && !r.guidance)}
                isPi={isPi}
              />
            </div>
          )}
          {pending === 0 && (
            <>
              {outcomes.length === 0 && (
                <p className="text-[13px] leading-normal text-ink-2">
                  {t('plugins.selectionHelp')}
                </p>
              )}
              <button
                type="button"
                className="ss-more flex items-center gap-1.5 self-start disabled:opacity-50"
                disabled={busy}
                onClick={() => begin({ action: 'sync' }, 'sync')}
              >
                {working === 'sync' && <Spinner size="sm" />}
                {t('plugins.syncAgain')}
              </button>
            </>
          )}
        </SyncBox>
      )}
      <PluginAgents
        roamDialog={{
          open: roamOpen,
          source: roamSource,
          setOpen: (open) => {
            setRoamOpen(open);
            if (!open) setRoamSource('');
          },
          failed: roam.failed,
        }}
        showRoam={showRoam}
        inventory={data}
        answered={answered}
        ready={hostsReady}
        refreshing={full.isFetching}
        disabled={busy}
        onRefresh={() => void invalidate(cache, 'pluginAgentsRefreshed')}
      />
    </>
  );

  return (
    <div className="ss-wrap animate-page-in">
      <PageHeader
        title={t('plugins.title')}
        subtitle={t('plugins.subtitle')}
        actions={
          <>
            {!checking && base?.configPath && (
              <SourcePathButton
                path={base.configPath}
                configPath={base.configPath}
                section="plugins"
              />
            )}
            {!checking && shareable.length > 0 && (
              <Button
                variant="ghost"
                disabled={busy}
                onClick={() => setSharing(shareable.map((p) => p.name))}
              >
                <Share2 size={15} />
                {t('plugins.share')}
              </Button>
            )}
            {(packages.length > 0 || bundles.length > 0 || roam.count > 0) &&
              (checking || roam.checking ? (
                <CheckProgress
                  progress={
                    roam.count
                      ? {
                          done: checkProgress.done + (roam.checking ? 0 : roam.count),
                          total: checkProgress.total + roam.count,
                          agents: { ...checkProgress.agents, 'pi-roam': !roam.checking },
                        }
                      : checkProgress
                  }
                  label={(target) => (target === 'pi-roam' ? 'Pi Roam' : agentLabel(target))}
                />
              ) : (
                <Button
                  variant="ghost"
                  disabled={busy}
                  title={
                    showCurrent
                      ? importsLeft
                        ? t('plugins.note.nativeCheck')
                        : t('plugins.updateDialog.justChecked')
                      : undefined
                  }
                  onClick={() => {
                    setAllCurrent(false);

                    void recheckBundles();
                    if (updatable > 0) setUpdating(true);
                    else
                      void Promise.all([
                        check(),
                        roam.count || roam.failed ? roam.recheck() : undefined,
                      ]).then(([found, roamFound]) => {
                        if (found === 'review' || roamFound) return setUpdating(true);
                        setImportsLeft(found === 'imported');
                        setAllCurrent(found === 'current' || found === 'imported');
                      });
                  }}
                >
                  {showCurrent ? (
                    <>
                      <span className="inline-flex text-ok">
                        <DrawnCheck size={15} />
                      </span>
                      {importsLeft ? t('plugins.importsUnchecked') : t('plugins.allCurrent')}
                    </>
                  ) : (
                    <>
                      {updatable > 0 ? <CircleArrowUp size={15} /> : <RefreshCw size={15} />}
                      {updatable > 0
                        ? t(plural('plugins.updateCount', updatable), { count: updatable })
                        : t('plugins.check')}
                    </>
                  )}
                </Button>
              ))}
            {addActions}
          </>
        }
      />

      {(failure || error) && (
        <div role="alert" className="ss-note bad">
          <span className="flex-1">{failure || (error as Error).message}</span>
        </div>
      )}
      {roam.failure && (
        <div role="alert" className="ss-note bad">
          <AgentTile target="pi-roam" size="md" role="img" aria-label="Pi Roam" />
          <span className="flex-1 leading-6">{roam.failure}</span>
        </div>
      )}

      {data && (
        <RailLayout rail={rail}>
          {/* Room below the last row for the selection bar, which floats over the page's foot. */}
          <div className={`flex flex-col gap-7 ${ticked.length > 0 ? 'pb-12' : ''}`}>
            {((packages.length === 0 && !roam.sources.length) ||
              plugins.length > 0 ||
              bundles.length > 0) && (
              <section aria-labelledby="plugins-managed-title" className="flex flex-col">
                <div className="ss-sec">
                  <h2 id="plugins-managed-title">{t('plugins.managedTitle')}</h2>
                  <span className="ss-cnt">{plugins.length + bundles.length}</span>
                  {plugins.length > 0 && selectAll(plugins, t('plugins.managedTitle'))}
                </div>
                {packages.length === 0 && bundles.length === 0 ? (
                  <EmptyState
                    picture={<PluginPicture />}
                    title={t('plugins.empty')}
                    pictureText={t('plugins.emptyHelp')}
                    action={addActions}
                  />
                ) : (
                  // One card: the native rows, then one row per unpacked plugin.
                  list(
                    plugins,
                    undefined,
                    bundles.length > 0 && (
                      <div className={plugins.length > 0 ? '[border-top:var(--sep)]' : ''}>
                        {bundles.map((item) => (
                          <UnpackedPluginRow key={item.bundle.name} item={item} />
                        ))}
                      </div>
                    ),
                  )
                )}
              </section>
            )}
            {herdrPackages.length > 0 && (
              <section aria-labelledby="plugins-herdr-title" className="flex flex-col">
                <div className="ss-sec">
                  <h2 id="plugins-herdr-title">{t('plugins.herdrTitle')}</h2>
                  <span className="ss-cnt">{herdrPackages.length}</span>
                  {selectAll(herdrPackages, t('plugins.herdrTitle'))}
                </div>
                {list(herdrPackages, 'herdr')}
              </section>
            )}
            {piPackages.length > 0 && (
              <section aria-labelledby="plugins-pi-title" className="flex flex-col">
                <div className="ss-sec">
                  <h2 id="plugins-pi-title">{t('plugins.piTitle')}</h2>
                  <span className="ss-cnt">{piPackages.length}</span>
                  {selectAll(piPackages, t('plugins.piTitle'))}
                </div>
                {list(piPackages, 'pi')}
              </section>
            )}
            {roam.sources.length > 0 && (
              <section aria-labelledby="plugins-roam-title" className="flex flex-col">
                <div className="ss-sec">
                  <h2 id="plugins-roam-title">Pi Roam</h2>
                  <span className="ss-cnt">
                    {roam.sources.reduce((sum, s) => sum + s.plugins.length, 0)}
                  </span>
                  <button type="button" className="more" onClick={() => setRoamOpen(true)}>
                    {t('targetDetail.piExtensions.details.show')}
                  </button>
                </div>
                <div className="ss-list">
                  {roam.sources.map((s) => (
                    <button
                      key={s.source}
                      type="button"
                      className="ss-r w-full text-left hover:bg-sunken"
                      onClick={() => {
                        setRoamSource(s.source);
                        setRoamOpen(true);
                      }}
                    >
                      <AgentTile target="pi-roam" />
                      <span className="flex min-w-0 flex-1 flex-col">
                        <span className="nm m truncate" title={s.source}>
                          {roamSourceText(s).title}
                        </span>
                        <span dir="auto" className="truncate text-xs text-ink-3 rtl:text-right">
                          {roamSourceText(s).detail}
                        </span>
                      </span>
                      {!roam.notRunning && s.update?.result.kind === 'available' && (
                        <span className="text-xs text-ink-2">
                          {t('resourceDetail.actions.update')}
                        </span>
                      )}
                      <span className="ss-cnt">{s.plugins.length}</span>
                      <ChevronRight size={15} className="text-ink-3" />
                    </button>
                  ))}
                </div>
              </section>
            )}
          </div>
        </RailLayout>
      )}

      {confirmRemove && (
        <ConfirmDialog
          open
          variant="danger"
          title={t(plural('plugins.bulkRemoveTitle', confirmRemove.names.length), {
            count: confirmRemove.names.length,
          })}
          message={
            <div className="flex flex-col gap-3">
              <p>{t('plugins.bulkRemoveBody')}</p>
              <ul className="flex flex-col gap-1 font-mono text-[13px] text-ink">
                {confirmRemove.names.map((name) => (
                  <li key={name}>{name}</li>
                ))}
              </ul>
            </div>
          }
          confirmText={t('plugins.remove')}
          onCancel={() => setConfirmRemove(null)}
          onConfirm={() => {
            const { names: picked, key } = confirmRemove;
            setConfirmRemove(null);
            begin(
              picked.length === 1
                ? { action: 'remove', name: picked[0] }
                : { action: 'remove', names: picked },
              key,
            );
          }}
        />
      )}

      {/* Each action sends one request for every ticked package it applies to, as a group's menu does. */}
      {bulk && ticked.length > 0 && (
        <div
          ref={bulkGhost}
          className="ss-bulk"
          role="toolbar"
          aria-label={t('resources.select.count', { count: ticked.length })}
        >
          <b>{t('resources.select.count', { count: ticked.length })}</b>
          {working === BULK && <Spinner size="sm" />}
          <span className="dv" />
          <Button
            variant="secondary"
            size="sm"
            disabled={busy || bulk.off.length === 0}
            // A failure keeps the selection, so the same packages can be tried again.
            onClick={() =>
              void selectMany(bulk.off, true, BULK).then((ok) => ok && setSelected(new Set()))
            }
          >
            <Play size={15} />
            {t('plugins.bulkEnable')}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            disabled={busy || bulk.on.length === 0}
            // A failure keeps the selection, so the same packages can be tried again.
            onClick={() =>
              void selectMany(bulk.on, false, BULK).then((ok) => ok && setSelected(new Set()))
            }
          >
            <Pause size={15} />
            {t('plugins.bulkDisable')}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            disabled={busy || bulk.picks.length === 0}
            onClick={() => {
              setUpdating(true);
              void updateMany(bulk.picks);
              setSelected(new Set());
            }}
          >
            <CircleArrowUp size={15} />
            {t('plugins.updateLatest')}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            disabled={busy || bulk.removable.length === 0}
            onClick={() => setConfirmRemove({ names: bulk.removable, key: BULK })}
          >
            <Trash2 size={15} />
            {t('plugins.remove')}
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

      {sharing && (
        <PluginShareDialog plugins={shareable} initial={sharing} onClose={() => setSharing(null)} />
      )}
      {localFor && data?.packages[localFor] && (
        <PluginLocalDialog
          inventory={data}
          name={localFor}
          busy={busy}
          failure={failure}
          onSave={(picks) => selectLocal(localFor, picks)}
          onClose={() => setLocalFor(null)}
        />
      )}
      {browsing && (
        <PluginFilesDialog
          name={browsing.name}
          source={browsing.source}
          onClose={() => setBrowsing(null)}
        />
      )}
      {data && (
        <PluginUpdateDialog
          open={updating}
          plan={checked}
          pending={pendingUpdates}
          inventory={data}
          batch={batch || roam.batch ? [...(batch ?? []), ...(roam.batch ?? [])] : null}
          busy={busy}
          isPi={isPi}
          roam={roam}
          onUpdate={(picks, sources) => {
            const plugins = picks.length > 0 ? updateMany(picks) : undefined;
            if (sources.length > 0) void roam.update(sources, plugins);
          }}
          onRoamManage={(source) => {
            setUpdating(false);
            setRoamSource(source);
            setRoamOpen(true);
          }}
          onManage={(name, target) => {
            setUpdating(false);
            closeBatch();
            begin({ action: 'manage', name, targets: [target] }, name);
          }}
          onStop={() => {
            roam.stop();
            if (changing) stopBatch();
          }}
          onClose={() => {
            setUpdating(false);
            closeBatch();
            roam.closeBatch();
          }}
        />
      )}
      {adding && (
        <PluginAddDialog
          onRoamSettled={() => {
            void cache.invalidateQueries({ queryKey: roamKey });
          }}
          showRoam={showRoam}
          initialName={adding.name}
          initialSource={adding.source}
          initialTargets={adding.targets}
          definitions={data?.targetDefinitions}
          bound={adding.bound}
          recorded={adding.recorded}
          packages={data?.packages}
          onClose={() => setAdding(null)}
          onPreview={preview}
        />
      )}

      {editBundle && (
        <BundleAddDialog
          edit={editBundle}
          packages={data?.packages}
          definitions={data?.targetDefinitions}
          onClose={() =>
            setParams(
              (old) => {
                const next = new URLSearchParams(old);
                next.delete('bundle');
                return next;
              },
              { replace: true },
            )
          }
        />
      )}

      <DialogShell
        open={importing}
        onClose={() => setImporting(false)}
        preventClose={busy}
        ariaLabel={t('plugins.import')}
        padding="none"
        className="!max-w-[1120px] !bg-bg"
      >
        <DialogHeader
          title={t('plugins.import')}
          subtitle={t('plugins.importHelp')}
          onClose={() => setImporting(false)}
          closeDisabled={busy}
        />
        <div className="flex h-[620px] max-h-[calc(100vh-240px)] min-h-0 gap-5 px-[22px] pt-[18px]">
          <nav
            aria-label={t('plugins.hostsTitle')}
            className="flex w-[188px] shrink-0 flex-col gap-px overflow-y-auto"
          >
            <span className="px-2.5 pb-2 pt-0.5 text-xs font-medium text-ink-3">
              {t('plugins.hostsTitle')}
            </span>
            {importHosts.map(({ h, importable, pickable, ticked }) => {
              const on = h.target === importShown?.h.target;
              // An Agent whose CLI could not be read says so here too, not only once it is opened.
              // A CLI that is not installed, or an Agent Skillshare cannot manage yet
              // (`plugins.problem.<agent>`), is not a failure: its reason shows only on the right.
              const failed =
                h.installed.length === 0 &&
                h.errorKey !== 'plugins.error.cliMissing' &&
                !h.errorKey?.startsWith('plugins.problem.')
                  ? keyedText(t, h.errorKey, h.error, h.errorArgs)
                  : '';
              return (
                <button
                  key={h.target}
                  type="button"
                  className={`ss-nv shrink-0 text-left transition-colors duration-150 ${on ? 'on' : ''}`}
                  aria-current={on || undefined}
                  onClick={() => setImportAt(h.target)}
                >
                  <AgentIcon target={h.target} size={16} />
                  <span className="min-w-0 flex-1 truncate">
                    {pluginTargets[h.target]?.label ?? h.target}
                  </span>
                  {failed && (
                    <TriangleAlert size={13} className="shrink-0 text-bad" aria-label={failed} />
                  )}
                  <span className="shrink-0 font-mono text-xs text-ink-3">
                    {pickable.length > 0 ? `${ticked} / ${pickable.length}` : importable.length}
                  </span>
                </button>
              );
            })}
          </nav>
          <section
            aria-label={
              importShown
                ? (pluginTargets[importShown.h.target]?.label ?? importShown.h.target)
                : t('plugins.hostsTitle')
            }
            className="ss-list flex min-w-0 flex-1 flex-col"
          >
            {!hostsReady && (
              <div className="ss-r gap-2 text-[13px] text-ink-2">
                <Spinner size="sm" />
                {t('plugins.hostsAsking')}
              </div>
            )}
            {!hostsReady && hostsSlow && (
              <div className="ss-r !min-h-0 text-xs text-ink-3">{t('plugins.hostsSlow')}</div>
            )}
            {importHosts
              .filter((x) => x === importShown)
              .map(({ h, locked, importable, pickable, ticked }) => {
                const all = pickable.length > 0 && pickable.every((k) => picked.has(k));
                return (
                  <div key={h.target} className="flex min-h-0 flex-1 flex-col">
                    <div className="flex h-[50px] shrink-0 items-center gap-3 px-4 [border-bottom:var(--sep)]">
                      {pickable.length > 0 && (
                        <Checkbox
                          label={pluginTargets[h.target]?.label ?? h.target}
                          hideLabel
                          checked={all}
                          indeterminate={!all && pickable.some((k) => picked.has(k))}
                          disabled={busy}
                          onChange={(on) => togglePicks(pickable, on)}
                        />
                      )}
                      <span className="min-w-0 flex-1 truncate font-semibold">
                        {pluginTargets[h.target]?.label ?? h.target}
                      </span>
                      {pickable.length > 0 && (
                        <span className="shrink-0 text-xs text-ink-2">
                          {t('hooks.importPickedOf', {
                            picked: String(ticked),
                            total: String(pickable.length),
                          })}
                        </span>
                      )}
                    </div>
                    <div className="min-h-0 flex-1 overflow-y-auto">
                      {h.installed.length === 0 && (
                        <div className="ss-r !min-h-11">
                          <span className="text-[13px] text-ink-3">
                            {keyedText(t, h.errorKey, h.error, h.errorArgs) || t('plugins.absent')}
                          </span>
                        </div>
                      )}
                      {h.installed.length > 0 && importable.length === 0 && (
                        <div className="ss-r !min-h-11">
                          <span className="text-[13px] text-ink-3">{t('plugins.allManaged')}</span>
                        </div>
                      )}
                      {importable.map((i) => (
                        <div key={i.id} className="ss-r !min-h-11">
                          {pickable.length > 0 && (
                            <Checkbox
                              label={`${i.id} (${pluginTargets[h.target]?.label ?? h.target})`}
                              hideLabel
                              checked={picked.has(`${h.target}:${i.id}`)}
                              disabled={busy || !pickable.includes(`${h.target}:${i.id}`)}
                              onChange={(on) => togglePicks([`${h.target}:${i.id}`], on)}
                            />
                          )}
                          <span
                            className="min-w-0 flex-1 truncate font-mono text-[13px] font-semibold"
                            title={i.id}
                          >
                            {i.id}
                          </span>
                          {i.enabledKnown !== false && !i.enabled && (
                            <span className="ss-tag">{t('plugins.nativeDisabled')}</span>
                          )}
                          <span className="font-mono text-xs text-ink-3">{i.version}</span>
                          {importPackageNames(data, h.target).length > 0 && (
                            <Select
                              ariaLabel={t('resources.col.name')}
                              size="sm"
                              disabled={busy}
                              value={
                                importRequest(h.target, i.id, importNames[`${h.target}:${i.id}`])
                                  .name ?? ''
                              }
                              options={[
                                { value: '', label: i.id },
                                ...importPackageNames(data, h.target).map((name) => ({
                                  value: name,
                                  label: name,
                                })),
                              ]}
                              onChange={(name) =>
                                setImportNames((old) => ({ ...old, [`${h.target}:${i.id}`]: name }))
                              }
                            />
                          )}
                          <Button
                            size="sm"
                            variant="secondary"
                            loading={working === `${h.target}:${i.id}`}
                            disabled={busy || (i.filtered && !i.importable) || locked}
                            onClick={() => begin(importFor(h.target, i.id), `${h.target}:${i.id}`)}
                          >
                            {t('plugins.importOne')}
                          </Button>
                        </div>
                      ))}
                    </div>
                  </div>
                );
              })}
          </section>
        </div>
        <div className="df !border-t-0 !bg-transparent">
          {/* The page's alert sits behind this dialog. */}
          {failure && (
            <span role="alert" className="mr-auto min-w-0 text-[13px] text-bad">
              {failure}
            </span>
          )}
          {importHosts.some(({ h }) => nativeShareTarget(data?.targetDefinitions, h.target)) && (
            <span className={failure ? undefined : 'mr-auto'}>
              <Checkbox
                label={t('plugins.shareNative')}
                checked={shareNative}
                disabled={busy}
                onChange={setShareNative}
              />
            </span>
          )}
          <Button variant="ghost" disabled={busy} onClick={() => setImporting(false)}>
            {t('common.close')}
          </Button>
          <Button
            loading={working === 'import'}
            disabled={busy || pickedRequests.length === 0}
            onClick={() => void importMany(pickedRequests)}
          >
            {t('plugins.importSelected', { count: pickedRequests.length })}
          </Button>
        </div>
      </DialogShell>

      <DialogShell
        open={!!review}
        onClose={closeReview}
        preventClose={busy}
        ariaLabel={t('plugins.preview')}
        maxWidth="2xl"
        padding="none"
      >
        <DialogHeader
          title={t('plugins.preview')}
          subtitle={t('plugins.previewHelp')}
          onClose={closeReview}
          closeDisabled={busy}
        />
        <div className="db overflow-y-auto">
          {review?.plan.changes.length === 0 ? (
            <p className="text-[13px] text-ink-2">{t('plugins.noChanges')}</p>
          ) : (
            <>
              {active.length > 0 && (
                <div className="ss-list">
                  {active.map((c) => (
                    <div key={`${c.name}:${c.target}`} className="ss-r">
                      <AgentTile
                        target={c.target}
                        fallback={
                          c.logo ? (
                            <img
                              src={c.logo}
                              alt=""
                              className="size-full rounded-[inherit] object-cover"
                            />
                          ) : (
                            <Package size={15} />
                          )
                        }
                      />
                      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                        <span className="flex items-center gap-2">
                          <span className="font-mono font-semibold">{c.name}</span>
                          <span className="text-[13px] text-ink-2">{agentLabel(c.target)}</span>
                          <VersionChange
                            from={installedVersion(data, c.name, c.target)}
                            to={c.action.startsWith('update') ? c.binding?.version : undefined}
                            fromCommit={data?.packages[c.name]?.bindings[c.target]?.commit}
                            toCommit={c.action.startsWith('update') ? c.binding?.commit : undefined}
                          />
                        </span>
                        {!!c.preservedKeys?.length && (
                          <span className="text-xs text-ink-3">
                            <span>{t('plugins.preservedKeys')}</span> {c.preservedKeys.join(' · ')}
                          </span>
                        )}
                        {c.action === 'record' ? (
                          <span className="text-xs text-ink-3">{t('plugins.recordHelp')}</span>
                        ) : (
                          (c.message || c.components?.length) && (
                            <span className="text-xs text-ink-3">
                              {c.message ? keyedMessage(t, c) : c.components!.join(' · ')}
                            </span>
                          )
                        )}
                        <AddedComponents names={c.addedComponents ?? []} />
                      </span>
                      <span className={`ss-tag ${c.failed ? 'bad' : actionTone(c.action)}`}>
                        {c.failed ? t('plugins.outcome.failed') : actionText(c.action)}
                      </span>
                    </div>
                  ))}
                </div>
              )}
              {review?.request.action === 'manage' && (
                <p className="text-[13px] text-ink-2">
                  {t('plugins.manageNote', {
                    agents: (review.request.targets ?? []).map(agentLabel).join(', '),
                  })}
                </p>
              )}
              {review?.plan.herdrPanel ? (
                <p className="ss-note info">
                  {t(herdrPreviewKey(review.plan.herdrPanel), review.plan.herdrPanel)}
                </p>
              ) : review?.plan.herdrNote ? (
                <p className="ss-note warn">
                  {keyedText(
                    t,
                    review.plan.herdrNoteKey,
                    review.plan.herdrNote,
                    review.plan.herdrNoteArgs,
                  )}
                </p>
              ) : (
                active.some(
                  (c) =>
                    c.target === 'herdr-app' && (c.action === 'install' || c.action === 'update'),
                ) && <p className="text-xs text-ink-3">{t('plugins.herdrPreviewHelp')}</p>
              )}
              {active.some(
                (c) =>
                  c.target !== 'herdr-app' && (c.action === 'install' || c.action === 'update'),
              ) && <p className="text-xs text-ink-3">{t('plugins.nativeHelp')}</p>}
              <UnchangedRuns runs={idle} isPi={isPi} versions />
            </>
          )}
        </div>
        <div className="df">
          <Button variant="ghost" disabled={busy} onClick={closeReview}>
            {t('common.cancel')}
          </Button>
          <Button
            loading={busy}
            disabled={review?.plan.blocked || !review?.plan.changes.length}
            onClick={() => void apply()}
          >
            {t('plugins.apply')}
          </Button>
        </div>
      </DialogShell>

      <SkillContextMenu
        open={!!menu}
        anchorPoint={menu ?? undefined}
        items={menu?.items ?? []}
        onClose={() => setMenu(null)}
      />
    </div>
  );
}
