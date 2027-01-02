import { Fragment, useEffect, useId, useState } from 'react';
import { ApiError } from '../../api/client';
import {
  ompTarget,
  pluginsApi,
  targetMap,
  type PluginBinding,
  type PluginCandidate,
  type PluginDiscovery,
  type PluginPackage,
  type PluginRequest,
  type PluginTarget,
  type PluginTargetDefinition,
  npmDefaultName,
} from '../../api/plugins';
import {
  AlertCircle,
  Check,
  ChevronRight,
  Info,
  Package,
  Search,
  TriangleAlert,
} from 'lucide-react';
import { RoamDisclosure } from './RoamPlugins';
import CopyButton from '../CopyButton';
import { quoteArg, roamAddSource } from './roamCommand';
import type { RoamReview } from '../../api/plugins';
import AgentIcon from '../AgentIcon';
import AgentStack from '../AgentStack';
import { agentReasons } from './agentReasons';
import { keyedText } from './outcomeText';
import SourceHint from './SourceHint';
import { pluginErrorMessage } from './pluginError';
import PluginDocsLink from './PluginDocsLink';
import Button from '../Button';
import BundleAddDialog from './BundleAddDialog';
import SegmentedControl from '../SegmentedControl';
import DialogHeader from '../DialogHeader';
import { useDraftClose } from '../../hooks/useDraftClose';
import DialogShell from '../DialogShell';
import Reveal from '../Reveal';
import Spinner from '../Spinner';
import { Checkbox, Input } from '../Input';
import { useT, plural } from '../../i18n';
import { useAppContext } from '../../context/AppContext';
import { shortenPath } from '../../lib/paths';

interface Props {
  showRoam?: boolean;
  onRoamSettled?: () => void;
  onClose: () => void;
  onPreview: (r: PluginRequest) => Promise<void>;
  initialSource?: string;
  initialName?: string;
  /** Targets ticked when they can take the plugin, such as the target page this was opened from. */
  initialTargets?: PluginTarget[];
  /** The page's Agents, for an npm: source, which has no discovery to list them. */
  definitions?: PluginTargetDefinition[];
  /** What the plugin is bound to already. With it the dialog adds Agents to that plugin: the source is known, so it opens on discovery's answer. */
  bound?: Partial<Record<PluginTarget, PluginBinding>>;
  /** The recipe selected alongside initialSource when extending a plugin. */
  recorded?: Pick<PluginPackage, 'sourceRef' | 'entry' | 'plugin'>;
  /** The page's packages, for the note that a plugin is also installed as one. */
  packages?: Record<string, PluginPackage>;
}

// What pi.dev offers to copy, `pi install npm:<package>` or the page's own address, is an npm source.
function npmFromPi(value: string) {
  const command = value.match(/^\s*pi\s+install\s+(npm:\S+)\s*$/);
  const page = value.match(
    /^\s*https?:\/\/(?:www\.)?pi\.dev\/packages\/((?:@[^/\s?#]+\/)?[^/\s?#]+)/,
  );
  if (command) return command[1];
  if (!page) return value;
  try {
    return `npm:${decodeURIComponent(page[1])}`;
  } catch {
    return value;
  }
}

function isHerdrOnly(candidate: PluginCandidate | undefined) {
  return candidate?.targets.length === 1 && candidate.targets[0] === 'herdr-app';
}

function ClaudeFolder({ candidate }: { candidate: PluginCandidate }) {
  const folder = candidate.targetInfo?.claude?.gitSubdir;
  return folder ? (
    <span dir="ltr" className="break-all font-mono text-xs text-ink-2 rtl:text-right">
      {folder.repo} · {folder.path} · {folder.ref || 'HEAD'}
    </span>
  ) : null;
}

// The tag beside a plugin's name: what kind of Herdr package it is, or its version.
function candidateTag(candidate: PluginCandidate) {
  if (isHerdrOnly(candidate))
    return candidate.targetInfo?.['herdr-app']?.entry ? 'launcher' : 'mod';
  return (
    candidate.version ||
    Object.values(candidate.targetInfo ?? {}).find((info) => info?.version)?.version
  );
}

export default function PluginAddDialog({
  showRoam = false,
  onRoamSettled,
  onClose,
  onPreview,
  initialSource = '',
  initialName = '',
  initialTargets = [],
  definitions = [],
  bound,
  recorded,
  packages,
}: Props) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const extending = !!bound && !!initialSource;
  const [sourceRef, setSourceRef] = useState(recorded?.sourceRef ?? '');
  const [entry, setEntry] = useState(recorded?.entry ?? '');
  // Its own field, apart from the OpenCode entry asked later: a path here is what makes this a launcher.
  const [launcherEntry, setLauncherEntry] = useState('');
  const [attachPanel, setAttachPanel] = useState(true);
  const [entryOpen, setEntryOpen] = useState(false);
  // Extending opens from the row's "not supported" link, so the reasons start in view.
  const [blockedOpen, setBlockedOpen] = useState(extending);
  const [source, setSource] = useState(initialSource);
  const [discovery, setDiscovery] = useState<PluginDiscovery | null>(null);
  const [name, setName] = useState('');
  const [selectedMods, setSelectedMods] = useState(() => new Set<string>());
  const [packageName, setPackageName] = useState(initialName);
  const [targets, setTargets] = useState<PluginTarget[]>([]);
  const [busy, setBusy] = useState(extending);
  const [error, setError] = useState('');
  // The other way to add a plugin's source: its skills and MCP servers as ordinary ones.
  const [bundleMode, setBundleMode] = useState(false);
  const id = useId();
  const sourceHelpId = `${id}-source-help`;
  const launcherHelpId = `${id}-launcher-help`;
  const chooseId = `${id}-choose`;
  const [npmRoam, setNpmRoam] = useState(false);
  const [fallback, setFallback] = useState('');
  const [roamSelected, setRoamSelected] = useState<string[]>([]);
  const [roamPreview, setRoamPreview] = useState<RoamReview | null>(null);
  const roamPlugins = roamPreview?.preview.plugins ?? [];
  const allRoam = roamPlugins.length === roamSelected.length;
  const roamNames = new Set(roamPlugins.map((p) => p.name));
  const selectedNames = new Set(roamSelected);
  const missing = (dep: { name: string; state: string }) =>
    roamNames.has(dep.name) ? !selectedNames.has(dep.name) : dep.state !== 'on';
  const unmet = roamPlugins.some((p) => selectedNames.has(p.name) && p.requires.some(missing));
  const detectRoam = showRoam && !isProjectMode && !extending && !initialTargets.length;
  const showLauncher = !isProjectMode && !source.trim().startsWith('npm:');
  const launcherMode = showLauncher && !!launcherEntry.trim();
  // An npm: source is downloaded when it is added, by Pi itself or by Skillshare for Oh My Pi:
  // there is nothing to discover first.
  const [npmSource, setNpmSource] = useState('');
  const cancelRoam = () => {
    if (roamPreview) void pluginsApi.roamConfirm('cancel', roamPreview.previewID).catch(() => {});
  };
  const { requestClose, confirmation } = useDraftClose(
    () => {
      cancelRoam();
      onClose();
    },
    {
      source,
      sourceRef,
      entry,
      launcherEntry,
      packageName,
      bundleMode,
      selectedMods: [...selectedMods],
      attachPanel,
      targets: extending && !discovery ? initialTargets : targets,
      name: extending && !discovery ? (recorded?.plugin ?? '') : name,
    },
  );
  const npmTargets = definitions.filter(
    (d) => d.npm && d.operations.includes('add') && (!isProjectMode || d.project),
  );
  // Each note follows the Agents ticked: Pi runs install scripts, Oh My Pi does not.
  const npmPi = targets.some((target) => !ompTarget(definitions, target));
  const npmOmp = targets.some((target) => ompTarget(definitions, target));
  const pluginTargets = targetMap(discovery?.targetDefinitions);
  const selected = discovery?.candidates.find((c) => c.name === name);
  const herdrOnly = isHerdrOnly(selected);
  const canBatchMods =
    !isProjectMode &&
    !extending &&
    !launcherMode &&
    !!discovery &&
    discovery.candidates.length > 1 &&
    discovery.candidates.every((c) => isHerdrOnly(c) && !c.targetInfo?.['herdr-app']?.entry);
  const availableMods = canBatchMods ? discovery.candidates.filter((c) => !c.problem) : [];
  const chosenMods = availableMods.filter((c) => selectedMods.has(c.name));
  const allModsSelected = chosenMods.length === availableMods.length;
  const reasons = agentReasons(selected, pluginTargets, isProjectMode, t).filter(
    ({ target }) => !herdrOnly || target === 'herdr-app',
  );
  const defaultTargets = (candidate: PluginCandidate | undefined): PluginTarget[] =>
    !isProjectMode && !extending && !initialTargets.length && isHerdrOnly(candidate)
      ? ['herdr-app']
      : initialTargets;
  const usable = reasons.filter((r) => !r.reason);
  const blocked = reasons.filter((r) => r.reason);
  const addable = usable.filter((u) => !bound?.[u.target]).map((u) => u.target);
  const allAdded = addable.every((target) => targets.includes(target));
  const toggle = (target: PluginTarget) =>
    setTargets((old) =>
      old.includes(target) ? old.filter((x) => x !== target) : [...old, target],
    );
  // A preselected target the chosen plugin can't use stays out of the request.
  const chosen = npmSource
    ? targets
    : targets.filter((target) => usable.some((u) => u.target === target));
  const placementCandidate = canBatchMods
    ? chosenMods.length === 1
      ? chosenMods[0]
      : undefined
    : selected;
  const canAttachPanel =
    !extending &&
    (canBatchMods || (chosen.length === 1 && chosen[0] === 'herdr-app')) &&
    !!(placementCandidate?.herdrPanel || placementCandidate?.targetInfo?.['herdr-app']?.herdrDock);
  const reviewRoam = async (value: string) => {
    const ref = roamAddSource(value);
    if (!ref) {
      setError(t('plugins.roamInvalid'));
      return;
    }
    setBusy(true);
    setError('');
    try {
      setFallback('');
      const review = await pluginsApi.roamPreview(ref);
      setRoamSelected([]);
      setRoamPreview(review);
    } catch (e) {
      if (e instanceof ApiError && e.status === 501)
        setFallback(`skillshare plugin add ${quoteArg(ref)} --target pi-roam -g`);
      setError(pluginErrorMessage(e, t));
    } finally {
      setBusy(false);
    }
  };
  const submitSource = () => {
    setFallback('');
    const value = source.trim();
    const native =
      detectRoam &&
      !launcherMode &&
      !sourceRef.trim() &&
      value.match(/^pi-roam\s+plugin\s+install\s+(.+)$/);
    if (native) {
      void reviewRoam(native[1]);
      return;
    }
    if (!value.startsWith('npm:')) {
      void discover();
      return;
    }
    setNpmSource(value);
    setError('');
    setTargets(initialTargets.filter((target) => npmTargets.some((d) => d.target === target)));
  };
  // `keep` is the second look at the same source, after an OpenCode entry was given: the choice made so far stays.
  const discover = async (keep = false) => {
    setBusy(true);
    setError('');
    try {
      const ref = sourceRef.trim() || undefined;
      const explicitEntry =
        (launcherMode ? launcherEntry : keep || extending ? entry : '').trim() || undefined;
      const d =
        detectRoam && !explicitEntry && !keep
          ? await pluginsApi.discover(source.trim(), ref, undefined, undefined, true)
          : await pluginsApi.discover(source.trim(), ref, explicitEntry);
      if (detectRoam && d.roamSource && !d.candidates.some((c) => !c.problem && c.targets.length)) {
        await reviewRoam(d.roamSource);
        return;
      }
      if (launcherMode && !d.candidates.some((c) => c.targetInfo?.['herdr-app']?.entry)) {
        setError(t('plugins.error.herdrLauncherEntry'));
        return;
      }
      setDiscovery(d);
      const plugin = recorded?.plugin;
      // A blocked row cannot be chosen, so it is never chosen for the user either.
      const open = d.candidates.filter((c) => !c.problem);
      if (!keep) {
        setSelectedMods(new Set());
        setAttachPanel(true);
        const candidate =
          open.find((c) => c.name === plugin) ?? (open.length === 1 ? open[0] : undefined);
        setName(candidate?.name ?? '');
        setTargets(defaultTargets(candidate));
      }
    } catch (e) {
      setError(
        launcherMode && e instanceof ApiError && e.code === 'plugins.error.noPluginSource'
          ? t('plugins.error.herdrLauncherEntry')
          : pluginErrorMessage(e, t),
      );
    } finally {
      setBusy(false);
    }
  };
  // Asking for a click on a source that is already filled in would be a step with nothing to decide.
  useEffect(() => {
    if (extending) void discover();
  }, []); // eslint-disable-line react-hooks/exhaustive-deps
  const preview = async () => {
    setBusy(true);
    setError('');
    try {
      if (npmSource)
        await onPreview({
          action: 'add',
          source: npmSource,
          name: packageName.trim() || undefined,
          targets: chosen,
        });
      else if (canBatchMods)
        await onPreview({
          action: 'add',
          source: discovery.source,
          sourceRef: discovery.sourceRef || undefined,
          ...(canAttachPanel && attachPanel && placementCandidate
            ? { plugin: placementCandidate.name, herdrAuto: true }
            : { plugins: chosenMods.map((mod) => mod.name) }),
          targets: ['herdr-app'],
        });
      else
        await onPreview({
          action: 'add',
          source: discovery!.source,
          sourceRef: discovery!.sourceRef || undefined,
          entry: (launcherMode ? launcherEntry : entry).trim() || undefined,
          herdrAuto: (canAttachPanel && attachPanel) || undefined,
          plugin: name,
          name: packageName.trim() || undefined,
          targets: chosen,
        });
    } catch (e) {
      setError(pluginErrorMessage(e, t));
    } finally {
      setBusy(false);
    }
  };
  const installRoam = async () => {
    if (!roamPreview || busy || !roamSelected.length || unmet) return;
    setBusy(true);
    setError('');
    try {
      await pluginsApi.roamConfirm('install', roamPreview.previewID, roamSelected);
      onClose();
    } catch (e) {
      setRoamPreview(null);
      setError(pluginErrorMessage(e, t));
    } finally {
      onRoamSettled?.();
      setBusy(false);
    }
  };
  const reset = () => {
    cancelRoam();
    setRoamPreview(null);
    if (roamPreview && (discovery || npmSource)) return;
    setNpmRoam(false);
    setDiscovery(null);
    setNpmSource('');
    setError('');
    setEntry('');
    setEntryOpen(false);
    setBlockedOpen(false);
    setBundleMode(false);
  };
  if (bundleMode && discovery)
    return (
      <>
        <BundleAddDialog
          source={source.trim()}
          sourceRef={sourceRef.trim()}
          plugin={name}
          packages={packages}
          definitions={definitions}
          onPlugin={() => setBundleMode(false)}
          onBack={reset}
          onClose={requestClose}
          onApplied={onClose}
        />
        {confirmation}
      </>
    );
  // Only a source Skillshare can read as an Agent Plugin offers the second way.
  const canBundle =
    !!discovery &&
    !extending &&
    !canBatchMods &&
    !herdrOnly &&
    !launcherMode &&
    (!selected?.targetInfo?.claude?.gitSubdir || selected.targets.includes('codex'));
  return (
    <DialogShell
      open
      onClose={requestClose}
      preventClose={busy}
      ariaLabel={t(extending ? 'plugins.addAgents' : 'plugins.add')}
      maxWidth="2xl"
      padding="none"
    >
      <DialogHeader
        title={t(extending ? 'plugins.addAgents' : 'plugins.add')}
        subtitle={
          roamPreview
            ? t('plugins.roamAddHelp')
            : npmSource ||
              (discovery ? (
                <>
                  <bdi dir="ltr">{shortenPath(discovery.source)}</bdi>
                  {discovery.commit && ` · ${discovery.commit.slice(0, 7)}`}
                </>
              ) : extending && busy ? (
                initialName
              ) : (
                t('plugins.sourceHelp')
              ))
        }
        subtitleProps={
          !roamPreview && (npmSource || discovery)
            ? {
                className: 'truncate font-mono text-xs text-ink-3',
                title: npmSource || discovery?.source,
              }
            : { id: sourceHelpId }
        }
        onClose={requestClose}
        closeDisabled={busy}
      />
      {canBundle && !roamPreview && (
        <div className="shrink-0 border-b border-line px-[22px] pt-1 pb-3.5">
          <SegmentedControl<'plugin' | 'bundle'>
            value="plugin"
            onChange={(value) => value === 'bundle' && setBundleMode(true)}
            options={[
              { value: 'plugin', label: t('bundle.add.tabPlugin') },
              { value: 'bundle', label: t('bundle.add.tabBundle'), disabled: busy },
            ]}
          />
        </div>
      )}
      <div className={`db overflow-y-auto ${discovery || npmSource ? 'gap-[22px]' : 'gap-3.5'}`}>
        {roamPreview ? (
          <section className="space-y-3">
            <div className="flex items-center gap-2 text-sm">
              <AgentIcon target="pi-roam" size={20} />
              <strong>Pi Roam</strong>
              <span className="text-ink-2">default · v{roamPreview.version}</span>
              <span className="ml-auto text-[13px] text-ink-2">
                {t('plugins.title')}{' '}
                <strong className="text-ink">{roamPreview.preview.plugins.length}</strong>
              </span>
            </div>
            <div className="break-all text-[13px] text-ink-2">
              {[
                roamPreview.preview.source,
                roamPreview.preview.artifact.version ??
                  roamPreview.preview.artifact.commit?.slice(0, 7),
              ]
                .filter(Boolean)
                .join(' · ')}
            </div>
            {roamPreview.preview.warnings.map((warning, i) => (
              <p key={i} role="alert" className="text-sm text-danger">
                {warning}
              </p>
            ))}
            <div className="flex items-center gap-2">
              <strong className="text-[13px]">{t('plugins.roamChoose')}</strong>
              <span aria-live="polite" className="text-xs text-ink-3">
                {t('plugins.updateDialog.selected', {
                  count: roamSelected.length,
                  total: roamPlugins.length,
                })}
              </span>
              <button
                type="button"
                className="ss-more ml-auto"
                disabled={busy}
                onClick={() => setRoamSelected(allRoam ? [] : roamPlugins.map((p) => p.name))}
              >
                {t(allRoam ? 'resources.select.clear' : 'resources.select.selectAll')}
              </button>
            </div>
            {unmet && (
              <p role="alert" className="text-xs text-danger">
                {t('plugins.roamRequires')}
              </p>
            )}
            <ul className="ss-list !shadow-none">
              {roamPlugins.map((p) => (
                <li
                  key={p.name}
                  className={`ss-choice text-[13px] leading-5 [overflow-wrap:anywhere] ${roamSelected.includes(p.name) ? 'on' : ''}`}
                >
                  <Checkbox
                    hideLabel
                    label={p.name}
                    checked={roamSelected.includes(p.name)}
                    disabled={busy}
                    onChange={(on) =>
                      setRoamSelected((prev) =>
                        on ? [...prev, p.name] : prev.filter((name) => name !== p.name),
                      )
                    }
                  />
                  <RoamDisclosure
                    className="min-w-0 flex-1"
                    buttonClass="min-h-5"
                    defaultOpen={
                      roamPreview.preview.plugins.length === 1 ||
                      p.requires.some((dep) => dep.state !== 'on')
                    }
                    summary={
                      <>
                        <span className="flex min-w-0 flex-1 flex-wrap items-baseline gap-x-2">
                          <strong>{p.title || p.name}</strong>
                          {p.title && p.title !== p.name && (
                            <span className="font-mono text-xs text-ink-3">{p.name}</span>
                          )}
                        </span>
                        <span className="text-xs text-ink-2">{p.version}</span>
                      </>
                    }
                  >
                    <div className="space-y-1 pt-1 pl-[22px] text-ink-2">
                      {p.description && <p>{p.description}</p>}
                      {p.requires.length > 0 && (
                        <div className="flex flex-wrap gap-1.5">
                          {p.requires.map((dep) => (
                            <span
                              key={dep.name}
                              className={
                                missing(dep) ? 'text-xs text-danger' : 'text-xs text-ink-3'
                              }
                            >
                              {dep.name}
                              {missing(dep) && !roamNames.has(dep.name) && ' (' + dep.state + ')'}
                            </span>
                          ))}
                        </div>
                      )}
                    </div>
                  </RoamDisclosure>
                </li>
              ))}
            </ul>
          </section>
        ) : !discovery && extending && busy ? (
          <div className="flex flex-col gap-1.5">
            <p className="flex items-center gap-2 text-[13px] text-ink-2">
              <Spinner size="sm" />
              {t('plugins.discovering')}
            </p>
            <SourceHint active />
          </div>
        ) : npmSource ? (
          <>
            {npmPi && (
              <div role="note" className="ss-note warn">
                <TriangleAlert size={16} aria-hidden="true" />
                <span className="flex-1">{t('plugins.npmNotice')}</span>
              </div>
            )}
            {npmOmp && (
              <div role="note" className="ss-note">
                <Info size={16} aria-hidden="true" />
                <span className="flex-1">{t('plugins.npmOmpNotice')}</span>
              </div>
            )}
            {!npmRoam && (
              <Input
                label={t('resources.col.name')}
                value={packageName}
                placeholder={npmDefaultName(npmSource)}
                disabled={busy}
                onChange={(e) => setPackageName(e.target.value)}
              />
            )}
            <div className="flex flex-col gap-2">
              <span className="text-[13px] font-semibold">{t('plugins.targets')}</span>
              {!detectRoam && npmTargets.length === 0 ? (
                <p className="text-[13px] text-ink-3">{t('plugins.npmNoTargets')}</p>
              ) : (
                <div className="ss-checks">
                  {detectRoam && (
                    <button
                      type="button"
                      role="checkbox"
                      aria-checked={npmRoam}
                      disabled={busy}
                      onClick={() => {
                        setNpmRoam(!npmRoam);
                        setTargets([]);
                        setError('');
                      }}
                    >
                      <span className={`ss-chk ${npmRoam ? 'on' : ''}`}>
                        {npmRoam && <Check size={11} strokeWidth={3.5} />}
                      </span>
                      <AgentIcon target="pi-roam" size={18} />
                      <span className="nm">Pi Roam</span>
                    </button>
                  )}
                  {npmTargets.map((definition) => {
                    const on = targets.includes(definition.target);
                    return (
                      <button
                        key={definition.target}
                        type="button"
                        role="checkbox"
                        aria-checked={on}
                        aria-label={definition.label}
                        disabled={busy}
                        onClick={() => {
                          setNpmRoam(false);
                          setError('');
                          toggle(definition.target);
                        }}
                      >
                        <span className={`ss-chk ${on ? 'on' : ''}`}>
                          {on && <Check size={11} strokeWidth={3.5} />}
                        </span>
                        <AgentIcon target={definition.target} size={18} />
                        <span className="nm">{definition.label}</span>
                      </button>
                    );
                  })}
                </div>
              )}
            </div>
          </>
        ) : !discovery ? (
          <form
            id="plugin-source"
            className="flex flex-col gap-3.5"
            onSubmit={(e) => {
              e.preventDefault();
              if (source.trim()) submitSource();
            }}
          >
            <Input
              label={t('plugins.source')}
              dir="ltr"
              placeholder="owner/repo"
              className={`font-mono ${error ? '!border-bad' : ''}`}
              aria-invalid={error ? true : undefined}
              value={source}
              disabled={busy}
              autoFocus
              spellCheck={false}
              aria-describedby={sourceHelpId}
              onChange={(e) => {
                setSource(npmFromPi(e.target.value));
                setError('');
              }}
            />
            {/* Both optional, so they sit side by side under the source instead of behind a toggle. */}
            <div className="grid grid-cols-2 items-start gap-3">
              <Input
                label={
                  <span className="flex items-center gap-1.5 text-xs text-ink-2">
                    {t('plugins.sourceRef')}
                    <span className="font-normal text-ink-3">{t('plugins.optional')}</span>
                  </span>
                }
                placeholder="main"
                size="sm"
                className="font-mono"
                value={sourceRef}
                disabled={busy}
                spellCheck={false}
                onChange={(e) => {
                  setSourceRef(e.target.value);
                  setError('');
                }}
              />
              {showLauncher && (
                <div className="flex flex-col gap-1.5">
                  <Input
                    label={
                      <span className="flex items-center gap-1.5 text-xs text-ink-2">
                        <AgentIcon target="herdr-app" size={14} />
                        {t('plugins.launcherEntry')}
                        <span className="font-normal text-ink-3">{t('plugins.optional')}</span>
                      </span>
                    }
                    placeholder="bin/lantern-app"
                    size="sm"
                    className="font-mono"
                    value={launcherEntry}
                    disabled={busy}
                    spellCheck={false}
                    aria-describedby={launcherHelpId}
                    onChange={(e) => {
                      setLauncherEntry(e.target.value);
                      setError('');
                    }}
                  />
                  <p id={launcherHelpId} className="text-xs text-ink-3">
                    {t('plugins.launcherHelp')}
                  </p>
                </div>
              )}
            </div>
            {(busy || error) && <SourceHint active={busy} />}
          </form>
        ) : (
          <>
            {detectRoam && discovery.roamSource && (
              <div className="flex flex-wrap items-center gap-2">
                <AgentIcon target="pi-roam" size={18} />
                <strong>Pi Roam</strong>
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={busy}
                  onClick={() => void reviewRoam(discovery.roamSource!)}
                >
                  {t('plugins.preview')}
                </Button>
              </div>
            )}
            {discovery.warnings?.map((warning) => (
              <div key={warning} role="note" className="ss-note warn">
                <TriangleAlert size={16} aria-hidden="true" />
                <span className="flex-1">{warning}</span>
              </div>
            ))}
            {canBatchMods ? (
              <div className="flex flex-col gap-2" role="group" aria-labelledby={chooseId}>
                <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
                  <span id={chooseId} className="text-[13px] font-semibold">
                    {t('plugins.herdrChooseMods')}
                  </span>
                  <span className="text-xs text-ink-3" aria-live="polite">
                    {t('resources.select.count', { count: chosenMods.length })}
                  </span>
                  <button
                    type="button"
                    className="ss-more ml-auto"
                    disabled={busy || !availableMods.length}
                    onClick={() =>
                      setSelectedMods(
                        new Set(allModsSelected ? [] : availableMods.map((c) => c.name)),
                      )
                    }
                  >
                    {t(allModsSelected ? 'resources.select.clear' : 'resources.select.selectAll')}
                  </button>
                </div>
                <p className="text-xs text-ink-3">{t('plugins.herdrBatchHelp')}</p>
                <div className="ss-list !shadow-none">
                  {discovery.candidates.map((c) => {
                    const on = selectedMods.has(c.name);
                    const info = c.problem
                      ? keyedText(t, c.problemKey, c.problem, c.problemArgs)
                      : c.description;
                    return (
                      <div
                        key={c.name}
                        className={`ss-choice relative flex-col !gap-0 !p-0 ${on ? 'on' : ''}`}
                      >
                        <Checkbox
                          className="w-full py-3 pl-3.5 pr-8 font-mono font-semibold"
                          size="sm"
                          label={c.name}
                          checked={on}
                          disabled={busy || !!c.problem}
                          onChange={(checked) =>
                            setSelectedMods((old) => {
                              const next = new Set(old);
                              if (checked) next.add(c.name);
                              else next.delete(c.name);
                              return next;
                            })
                          }
                        />
                        <span
                          className="pointer-events-none absolute right-3 top-3 text-ink-3"
                          aria-hidden="true"
                        >
                          <AgentIcon target="herdr-app" size={17} />
                        </span>
                        {info && (
                          <p
                            className={`pb-2 pl-9 text-xs ${c.problem ? 'text-bad' : 'text-ink-2'}`}
                          >
                            {info}
                          </p>
                        )}
                      </div>
                    );
                  })}
                </div>
              </div>
            ) : discovery.candidates.length === 1 || (extending && selected) ? (
              (() => {
                const c = selected ?? discovery.candidates[0];
                const tag = candidateTag(c);
                const text = keyedText(t, c.problemKey, c.problem, c.problemArgs) || c.description;
                return (
                  <div
                    className={`flex gap-3 rounded-lg bg-sunken px-4 ${extending || !text ? 'items-center py-3' : 'items-start py-3.5'}`}
                  >
                    {isHerdrOnly(c) ? (
                      <span className="ss-cat size-8 rounded-lg bg-surface">
                        <AgentIcon target="herdr-app" size={18} />
                      </span>
                    ) : (
                      <span className="ss-cat plugin size-8 rounded-lg">
                        <Package size={16} />
                      </span>
                    )}
                    <span className="flex min-w-0 flex-1 flex-col gap-1">
                      <span className="flex items-center gap-2">
                        <span className="font-mono text-[13px] font-semibold tracking-[-0.015em]">
                          {c.name}
                        </span>
                        {tag && <span className="ss-tag bg-surface">{tag}</span>}
                      </span>
                      <ClaudeFolder candidate={c} />
                      {!extending && text && (
                        <span
                          className={`text-[13px] leading-normal ${c.problem ? 'text-bad' : 'text-ink-2'}`}
                        >
                          {text}
                        </span>
                      )}
                    </span>
                  </div>
                );
              })()
            ) : (
              <div className="flex flex-col gap-2" role="radiogroup" aria-labelledby={chooseId}>
                <span id={chooseId} className="text-[13px] font-semibold">
                  {t('plugins.choose')}
                </span>
                <div className="ss-list !shadow-none">
                  {discovery.candidates.map((c) => {
                    const on = name === c.name;
                    const tag = candidateTag(c);
                    const text =
                      keyedText(t, c.problemKey, c.problem, c.problemArgs) || c.description;
                    return (
                      <button
                        key={c.name}
                        type="button"
                        role="radio"
                        aria-checked={on}
                        disabled={busy || !!c.problem}
                        className={`ss-choice ${on ? 'on' : ''}`}
                        onClick={() => {
                          if (on) return;
                          setName(c.name);
                          setTargets(defaultTargets(c));
                        }}
                      >
                        <span className={`ss-chk rad ${on ? 'on' : ''}`} />
                        <span className="flex min-w-0 flex-1 flex-col gap-[3px]">
                          <span className="flex items-center gap-2">
                            <span className="font-mono text-[13px] font-semibold tracking-[-0.015em]">
                              {c.name}
                            </span>
                            {tag && <span className="ss-tag">{tag}</span>}
                          </span>
                          <ClaudeFolder candidate={c} />
                          {text && (
                            <span
                              className={`text-[13px] leading-[1.45] ${c.problem ? 'text-bad' : 'text-ink-2'}`}
                            >
                              {text}
                            </span>
                          )}
                        </span>
                        {c.targets.length > 0 && (
                          <AgentStack
                            targets={c.targets}
                            tileClassName="!size-[22px]"
                            className="shrink-0 pt-px"
                            aria-hidden="true"
                          />
                        )}
                      </button>
                    );
                  })}
                </div>
              </div>
            )}
            {!canBatchMods && selected && !extending && (
              <Input
                label={t('resources.col.name')}
                value={packageName}
                placeholder={selected.name}
                disabled={busy}
                onChange={(e) => setPackageName(e.target.value)}
              />
            )}
            {canAttachPanel && (
              <div className="flex flex-col gap-1.5">
                <Checkbox
                  label={t(
                    placementCandidate?.herdrPanel
                      ? 'plugins.herdrPanelAttach'
                      : 'plugins.herdrDockAttach',
                  )}
                  checked={attachPanel}
                  disabled={busy}
                  onChange={(checked) => {
                    setAttachPanel(checked);
                    setError('');
                  }}
                />
                <p className="text-xs text-ink-3">
                  {t(
                    placementCandidate?.herdrPanel
                      ? 'plugins.herdrPanelAttachHelp'
                      : 'plugins.herdrDockAttachHelp',
                  )}
                </p>
              </div>
            )}
            {!canBatchMods && selected && !selected.problem && (
              <div className="flex flex-col gap-2">
                <div className="flex items-baseline gap-2">
                  <span className="text-[13px] font-semibold">{t('plugins.targets')}</span>
                  {!herdrOnly && (
                    <span className="text-xs text-ink-3">
                      {extending && usable.length > addable.length
                        ? t(plural('plugins.targetsExtend', addable.length), {
                            bound: usable.length - addable.length,
                            count: addable.length,
                          })
                        : t(plural('plugins.targetsUsable', reasons.length), {
                            count: usable.length,
                            total: reasons.length,
                          })}
                    </span>
                  )}
                  {!extending && !herdrOnly && addable.length > 1 && (
                    <button
                      type="button"
                      className="ss-more ml-auto"
                      disabled={busy}
                      onClick={() =>
                        setTargets((old) =>
                          allAdded
                            ? old.filter((x) => !addable.includes(x))
                            : [...old, ...addable.filter((x) => !old.includes(x))],
                        )
                      }
                    >
                      {t(allAdded ? 'resources.select.clear' : 'resources.select.selectAll')}
                    </button>
                  )}
                </div>
                {usable.length > 0 && (
                  <div className="ss-checks">
                    {usable.map(({ target, definition }) => {
                      // Already bound: shown ticked so the whole picture is here, locked because unticking belongs to the list.
                      const has = !!bound?.[target];
                      const on = has || targets.includes(target);
                      return (
                        <button
                          key={target}
                          type="button"
                          role="checkbox"
                          aria-checked={on}
                          aria-label={definition.label}
                          disabled={busy || has}
                          onClick={() => toggle(target)}
                        >
                          <span className={`ss-chk ${on ? 'on' : ''} ${has ? 'has' : ''}`}>
                            {on && <Check size={11} strokeWidth={3.5} />}
                          </span>
                          <AgentIcon target={target} size={18} />
                          <span className={`nm ${has ? 'text-ink-3' : ''}`}>
                            {definition.label}
                          </span>
                          <span className="pt">
                            {has
                              ? t('plugins.targetBound')
                              : selected.targetInfo?.[target]?.components.join(' · ')}
                          </span>
                        </button>
                      );
                    })}
                  </div>
                )}
                {herdrOnly && (
                  <p className="text-xs leading-normal text-ink-3">
                    {t('plugins.herdrPreviewHelp')}
                  </p>
                )}
                {/* With nothing to tick the reasons are the whole answer, so they show at once; otherwise they wait behind a count. */}
                {blocked.length > 0 && usable.length > 0 && (
                  <button
                    type="button"
                    aria-expanded={blockedOpen}
                    className="flex min-h-9 items-center gap-2 self-start px-1 text-ink-2"
                    onClick={() => setBlockedOpen(!blockedOpen)}
                  >
                    <ChevronRight
                      size={15}
                      className={`transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${blockedOpen ? 'rotate-90' : ''}`}
                    />
                    <span className="text-[13px] font-semibold">{t('plugins.targetsBlocked')}</span>
                    <span className="rounded-full bg-sunken px-[7px] py-0.5 text-[11px] font-medium">
                      {blocked.length}
                    </span>
                    {!blockedOpen && (
                      <span className="ml-1 flex gap-1 opacity-55" aria-hidden="true">
                        {blocked.map(({ target }) => (
                          <AgentIcon key={target} target={target} size={15} />
                        ))}
                      </span>
                    )}
                  </button>
                )}
                <Reveal
                  open={blocked.length > 0 && (usable.length === 0 || blockedOpen)}
                  still
                  className="-mt-2"
                >
                  <div className="ss-list mt-2 !shadow-none">
                    {blocked.map(({ target, definition, reason }) => (
                      <Fragment key={target}>
                        <div className="ss-r !min-h-0 !items-start !gap-2.5 !py-2.5 !pl-4 !pr-3">
                          <span className="mt-px opacity-55">
                            <AgentIcon target={target} size={16} />
                          </span>
                          <span className="w-36 shrink-0 text-[13px] text-ink-2">
                            {definition.label}
                          </span>
                          <span className="min-w-0 flex-1 text-xs leading-normal text-ink-3">
                            {reason}
                          </span>
                          {target === 'opencode' && (
                            <button
                              type="button"
                              className="ss-more shrink-0 !text-xs"
                              aria-expanded={entryOpen}
                              onClick={() => setEntryOpen(!entryOpen)}
                            >
                              {t('plugins.entrySet')}
                            </button>
                          )}
                          <PluginDocsLink target={target} label={definition.label} iconOnly />
                        </div>
                        {/* Only OpenCode needs an entry, and only when it could not work one out, so it is asked here and not of every source. */}
                        <Reveal open={target === 'opencode' && entryOpen} still className="ss-rv">
                          <form
                            className="ss-r fold !min-h-0 flex-col !items-stretch gap-1.5 !py-3 !pl-[42px] !pr-4"
                            onSubmit={(e) => {
                              e.preventDefault();
                              void discover(true);
                            }}
                          >
                            <div className="flex items-end gap-2">
                              <div className="min-w-0 flex-1">
                                <Input
                                  label={t('plugins.entry')}
                                  placeholder="dist/index.js"
                                  className="font-mono"
                                  value={entry}
                                  disabled={busy}
                                  autoFocus
                                  spellCheck={false}
                                  onChange={(e) => setEntry(e.target.value)}
                                />
                              </div>
                              <Button type="submit" variant="secondary" loading={busy}>
                                {t('plugins.rediscover')}
                              </Button>
                            </div>
                            <p className="text-xs leading-normal text-ink-3">
                              {t('plugins.entryHelp')}
                            </p>
                          </form>
                        </Reveal>
                      </Fragment>
                    ))}
                  </div>
                </Reveal>
              </div>
            )}
          </>
        )}
        {error && fallback && (
          <div className="flex gap-2 rounded-[var(--r-ctl)] bg-sunken p-3">
            <code className="min-w-0 flex-1 break-all text-xs">{fallback}</code>
            <CopyButton title={t('common.copy')} value={fallback} size={15} />
          </div>
        )}
        {error && (
          <div role="alert" className="ss-note bad">
            <AlertCircle size={16} aria-hidden="true" />
            <span className="flex-1">{error}</span>
          </div>
        )}
      </div>
      <div className="df !bg-transparent">
        {(discovery || npmSource || roamPreview) && !extending && (
          <Button variant="ghost" className="mr-auto" disabled={busy} onClick={reset}>
            {t('common.back')}
          </Button>
        )}
        {/* Beside the button it explains, and only while it applies: nothing ticked adds the plugin without installing it. */}
        {!roamPreview &&
          !canBatchMods &&
          selected &&
          !selected.problem &&
          !extending &&
          !chosen.length && (
            <span className="text-xs text-ink-3">{t('plugins.targetsOptional')}</span>
          )}
        {roamPreview ? (
          <Button
            disabled={busy || !roamSelected.length || unmet}
            onClick={() => void installRoam()}
          >
            {busy && <Spinner size="sm" />}
            {t('plugins.roamInstallManage')}
          </Button>
        ) : (
          <>
            <Button variant="ghost" disabled={busy} onClick={requestClose}>
              {t('common.cancel')}
            </Button>
            {npmSource ? (
              <Button
                loading={busy}
                disabled={!npmRoam && !chosen.length}
                onClick={() => void (npmRoam ? reviewRoam(npmSource) : preview())}
              >
                {t('plugins.preview')}
              </Button>
            ) : discovery ? (
              <Button
                loading={busy}
                disabled={
                  canBatchMods
                    ? !chosenMods.length
                    : !selected || !!selected.problem || (extending && !chosen.length)
                }
                onClick={() => void preview()}
              >
                {t('plugins.preview')}
              </Button>
            ) : (
              <Button type="submit" form="plugin-source" loading={busy} disabled={!source.trim()}>
                <Search size={15} />
                {t(source.trim().startsWith('npm:') ? 'plugins.npmContinue' : 'plugins.discover')}
              </Button>
            )}
          </>
        )}
      </div>
      {confirmation}
    </DialogShell>
  );
}
