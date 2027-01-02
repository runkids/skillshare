import { useState, useEffect, useMemo, useRef } from 'react';
import { useSearchParams } from 'react-router-dom';
import {
  Save,
  FileCode,
  Info,
  RefreshCw,
  FileCog,
  FolderOpen,
  Eye,
  Download,
  WandSparkles,
  Maximize2,
  Minimize2,
} from 'lucide-react';
import { useT } from '../i18n';
import CodeMirror from '@uiw/react-codemirror';
import { yaml } from '@codemirror/lang-yaml';
import { EditorView, keymap } from '@codemirror/view';
import { linter, lintGutter } from '@codemirror/lint';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import type { ExtensionInfo } from '../api/client';
import type { ValidationError } from '../hooks/useYamlValidation';
import { useYamlValidation } from '../hooks/useYamlValidation';
import { useLineDiff, computeSimpleChangeCount } from '../hooks/useLineDiff';
import { useCursorField } from '../hooks/useCursorField';
import { useEditableFile } from '../hooks/useEditableFile';
import Button from '../components/Button';
import PageHeader from '../components/PageHeader';
import ScopeSubtitle from '../components/ScopeSubtitle';
import { PageSkeleton } from '../components/Skeleton';
import { useToast } from '../components/Toast';
import AssistantPanel from '../components/config/AssistantPanel';
import UnsavedChangesGuard from '../components/UnsavedChangesGuard';
import ConfirmDialog from '../components/ConfirmDialog';
import FilesDialog from '../components/FilesDialog';
import DialogHeader from '../components/DialogHeader';
import DialogShell from '../components/DialogShell';
import { api, ApiError, isConnectionLost } from '../api/client';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { useAppContext } from '../context/AppContext';
import { handTheme } from '../lib/codemirror-theme';
import SyncPreviewModal from '../components/SyncPreviewModal';
import { SettingsTabs } from './SettingsPage';
import { formatYaml } from '../lib/formatYaml';
import { yamlKeyOffset } from '../lib/yamlSection';
import { shortenHome } from '../lib/paths';
import { useOverviewQuery } from '../hooks/useSharedQueries';
import { invalidate } from '../lib/queryEvents';
import EmptyState from '../components/EmptyState';

type ConfigTab = 'config' | 'skillignore' | 'agentignore' | 'extensions';
type EditableTab = Exclude<ConfigTab, 'extensions'>;

const FILES: { value: ConfigTab; label: string }[] = [
  { value: 'config', label: 'config.yaml' },
  { value: 'skillignore', label: '.skillignore' },
  { value: 'agentignore', label: '.agentignore' },
];

export default function ConfigPage() {
  const t = useT();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const { isProjectMode } = useAppContext();
  const [searchParams] = useSearchParams();
  // Deep link: /config?tab=extensions opens the Extensions tab directly, so
  // the Extras page can guide users here to install one.
  const [tab, setTab] = useState<ConfigTab>(() => {
    const requested = searchParams.get('tab');
    return requested === 'extensions' || requested === 'skillignore' || requested === 'agentignore'
      ? requested
      : 'config';
  });
  const overview = useOverviewQuery();
  const configDir = overview.data?.configDir;
  // Expanded editing: the same editor and panel, in a near-fullscreen dialog
  const [expanded, setExpanded] = useState(false);
  const urlTab = searchParams.get('tab');
  useEffect(() => {
    setTab(
      urlTab === 'extensions' || urlTab === 'skillignore' || urlTab === 'agentignore'
        ? urlTab
        : 'config',
    );
    // The expanded editor belongs to one file tab, so a tab arriving from the URL,
    // such as the browser's back button, closes it rather than retitling it.
    setExpanded(false);
  }, [urlTab]);
  const [showSyncBanner, setShowSyncBanner] = useState(false);
  const [showSyncPreview, setShowSyncPreview] = useState(false);
  const editorRef = useRef<EditorView | null>(null);
  const [showDiscardDialog, setShowDiscardDialog] = useState(false);
  const [pendingTab, setPendingTab] = useState<ConfigTab | null>(null);
  const [showRevertDialog, setShowRevertDialog] = useState(false);
  const [changedFile, setChangedFile] = useState<EditableTab | null>(null);
  // Runs one write. False means the file changed since it was loaded: nothing was written.
  const unlessChanged = async <T,>(file: EditableTab, write: Promise<T>): Promise<T | false> => {
    try {
      return await write;
    } catch (e) {
      if (!(e instanceof ApiError && e.code === 'config_changed')) throw e;
      setChangedFile(file);
      return false;
    }
  };
  // After a save or a Reload. Wait for the file's own re-read: it puts the text in the editor
  // together with the revision the next save must send.
  const reread = (file: EditableTab) => {
    void invalidate(queryClient, `${file}Saved`);
    return queryClient.refetchQueries(
      { queryKey: queryKeys[file], exact: true },
      { cancelRefetch: false },
    );
  };

  // --- config.yaml state ---
  const {
    data: configData,
    isPending: configPending,
    isFetching: configFetching,
    error: configError,
  } = useQuery({
    queryKey: queryKeys.config,
    queryFn: () => api.getConfig(),
    staleTime: staleTimes.config,
  });
  const configFile = useEditableFile(configData, {
    skipEmpty: true,
    save: async (value, base) => {
      const formatted = formatYaml(value, { organizeConfig: true });
      const res = await unlessChanged('config', api.putConfig(formatted, base?.revision));
      if (!res) return false;
      // The re-read brings the same data when the formatted text equals the loaded one, which
      // leaves the editor alone, so show what was written here.
      configFile.saved(formatted);
      if (res.warnings?.length) {
        toast(
          t('config.toast.savedWithWarnings', { warnings: res.warnings.join('; ') }),
          'warning',
        );
      } else {
        toast(t('config.toast.savedSuccess'), 'success');
      }
      setShowSyncBanner(true);
      await reread('config');
    },
  });
  const raw = configFile.value;

  // Deep link: /config?section=hooks opens config.yaml with the cursor on that top-level key, once its
  // text is in the editor. An absent key leaves the editor at the top.
  const section = searchParams.get('section');
  const jumped = useRef('');
  useEffect(() => {
    const view = editorRef.current;
    if (
      tab !== 'config' ||
      !section ||
      !view ||
      view.state.doc.length === 0 ||
      jumped.current === section
    )
      return;
    jumped.current = section;
    const at = yamlKeyOffset(view.state.doc.toString(), section);
    if (at !== undefined)
      view.dispatch({
        selection: { anchor: at },
        effects: EditorView.scrollIntoView(at, { y: 'start', yMargin: 24 }),
      });
    view.focus();
  }, [tab, section, raw]);

  const handleConfigChange = (value: string) => {
    if (configFile.change(value)) setShowSyncBanner(false);
  };

  // Run the same normalizer save applies, but leave the result in the editor so
  // the user sees it before committing.
  const handleBeautify = () => {
    try {
      const formatted = formatYaml(raw, { expandNested: true, organizeConfig: true });
      if (formatted === raw) {
        toast(t('config.beautify.noChange'), 'info');
        return;
      }
      handleConfigChange(formatted);
      toast(t('config.beautify.done'), 'success');
    } catch (e: unknown) {
      // The parser appends a multi-line caret excerpt; the side panel already
      // lists every error in full, so the toast keeps just the headline.
      toast(t('config.beautify.invalid', { error: (e as Error).message.split('\n')[0] }), 'error');
    }
  };

  // Assistant panel hooks
  const { errors: yamlErrors } = useYamlValidation(raw);
  const { fieldPath, cursorLine, extension: cursorExtension } = useCursorField();
  const { diff, changeCount } = useLineDiff(configFile.original, raw, true);

  // Linter reads errors from ref to stay stable
  const errorsRef = useRef<ValidationError[]>([]);
  errorsRef.current = yamlErrors;

  const linterExtension = useMemo(
    () =>
      linter(
        (view) => {
          return errorsRef.current.map((err) => {
            const lineObj = view.state.doc.line(Math.min(err.line, view.state.doc.lines));
            return {
              from: lineObj.from,
              to: lineObj.to,
              severity: err.severity === 'error' ? ('error' as const) : ('warning' as const),
              message: err.message,
            };
          });
        },
        { delay: 350 },
      ),
    [],
  );

  // Save handler reads from ref — updated per tab so Cmd+S works in both editors
  const saveRef = useRef<() => void>(() => {});

  const saveKeymap = useMemo(
    () =>
      keymap.of([
        {
          key: 'Mod-s',
          run: () => {
            saveRef.current();
            return true;
          },
        },
      ]),
    [],
  );

  const yamlExtensions = useMemo(
    () => [
      yaml(),
      EditorView.lineWrapping,
      ...handTheme,
      lintGutter(),
      linterExtension,
      cursorExtension,
      saveKeymap,
    ],
    [linterExtension, cursorExtension, saveKeymap],
  );

  // --- .skillignore state ---
  const {
    data: ignoreData,
    isPending: ignorePending,
    isFetching: ignoreFetching,
    error: ignoreError,
  } = useQuery({
    queryKey: queryKeys.skillignore,
    queryFn: () => api.getSkillignore(),
    staleTime: staleTimes.skillignore,
    enabled: tab === 'skillignore',
  });
  const ignoreFile = useEditableFile(ignoreData, {
    save: async (value, base) => {
      if (!(await unlessChanged('skillignore', api.putSkillignore(value, base?.revision))))
        return false;
      toast(t('config.skillignore.savedSuccess'), 'success');
      await reread('skillignore');
    },
  });

  const ignoreExtensions = useMemo(
    () => [EditorView.lineWrapping, ...handTheme, saveKeymap],
    [saveKeymap],
  );

  const ignoreChangeCount = useMemo(
    () => computeSimpleChangeCount(ignoreData?.raw ?? '', ignoreFile.value),
    [ignoreFile.value, ignoreData],
  );

  const handleIgnoreChange = (value: string) => {
    if (ignoreFile.change(value)) setShowSyncBanner(false);
  };

  // --- .agentignore state ---
  const {
    data: agentIgnoreData,
    isPending: agentIgnorePending,
    isFetching: agentIgnoreFetching,
    error: agentIgnoreError,
  } = useQuery({
    queryKey: queryKeys.agentignore,
    queryFn: () => api.getAgentignore(),
    staleTime: staleTimes.agentignore,
    enabled: tab === 'agentignore',
  });
  const agentIgnoreFile = useEditableFile(agentIgnoreData, {
    save: async (value, base) => {
      if (!(await unlessChanged('agentignore', api.putAgentignore(value, base?.revision))))
        return false;
      toast(t('config.agentignore.savedSuccess'), 'success');
      await reread('agentignore');
    },
  });

  const agentIgnoreChangeCount = useMemo(
    () => computeSimpleChangeCount(agentIgnoreData?.raw ?? '', agentIgnoreFile.value),
    [agentIgnoreFile.value, agentIgnoreData],
  );

  const handleAgentIgnoreChange = (value: string) => {
    if (agentIgnoreFile.change(value)) setShowSyncBanner(false);
  };

  // --- active tab dirty/saving state ---
  const fileOf = (file: ConfigTab) =>
    file === 'config'
      ? configFile
      : file === 'skillignore'
        ? ignoreFile
        : file === 'agentignore'
          ? agentIgnoreFile
          : null;
  const activeFile = fileOf(tab);
  const activeDirty = activeFile?.dirty ?? false;
  const activeSaving = activeFile?.saving ?? false;
  const handleSave = activeFile?.save ?? (() => {});
  saveRef.current = handleSave;
  const activeChangeCount =
    tab === 'config'
      ? changeCount
      : tab === 'skillignore'
        ? ignoreChangeCount
        : agentIgnoreChangeCount;
  // Drops the edits only once the file was read, so a failed Reload loses nothing.
  const reloadChanged = async () => {
    if (!changedFile) return;
    await reread(changedFile);
    if (queryClient.getQueryState(queryKeys[changedFile])?.status === 'success')
      fileOf(changedFile)?.reset();
    setChangedFile(null);
  };
  const dirtyOf = (file: ConfigTab) => fileOf(file)?.dirty ?? false;

  // What the editor edits, and the line under it that says what the side panel is for.
  const ignoreHint = (data?: { exists: boolean }, fileName?: string, itemLabel?: string) =>
    data && !data.exists
      ? t('config.ignore.createHint', { fileName, itemLabel })
      : t('config.panel.ignoreHint');
  const editor =
    tab === 'skillignore'
      ? {
          value: ignoreFile.value,
          onChange: handleIgnoreChange,
          extensions: ignoreExtensions,
          hint: ignoreHint(ignoreData, '.skillignore', 'skill'),
        }
      : tab === 'agentignore'
        ? {
            value: agentIgnoreFile.value,
            onChange: handleAgentIgnoreChange,
            extensions: ignoreExtensions,
            hint: ignoreHint(agentIgnoreData, '.agentignore', 'agent'),
          }
        : {
            value: raw,
            onChange: handleConfigChange,
            extensions: yamlExtensions,
            hint: t('config.saveShortcutHint'),
          };

  // --- dirty state guard for tab switch ---
  const handleTabChange = (newTab: ConfigTab) => {
    if (activeDirty) {
      setPendingTab(newTab);
      setShowDiscardDialog(true);
    } else {
      setTab(newTab);
    }
  };

  const handleDiscard = () => {
    if (pendingTab) {
      if (tab === 'config') configFile.reset();
      else if (tab === 'skillignore') ignoreFile.reset();
      else agentIgnoreFile.reset();
      setTab(pendingTab);
    }
    setShowDiscardDialog(false);
    setPendingTab(null);
  };

  const handleRevert = () => {
    activeFile?.reset();
    setShowRevertDialog(false);
  };

  // --- loading / error for active tab ---
  const isPending =
    tab === 'config'
      ? configPending
      : tab === 'skillignore'
        ? ignorePending
        : tab === 'agentignore'
          ? agentIgnorePending
          : false;
  const error =
    tab === 'config'
      ? configError
      : tab === 'skillignore'
        ? ignoreError
        : tab === 'agentignore'
          ? agentIgnoreError
          : null;

  if (isPending) return <PageSkeleton />;
  if (error) {
    return (
      <div className="ss-note bad">
        <span className="flex-1">
          {t('config.errorLoading', {
            file:
              tab === 'config' ? 'config' : tab === 'skillignore' ? '.skillignore' : '.agentignore',
          })}{' '}
          {error.message}
        </span>
      </div>
    );
  }

  // The .local file is not editable here, but its rules can override this one.
  const localIgnore =
    tab === 'skillignore'
      ? ignoreData?.local
      : tab === 'agentignore'
        ? agentIgnoreData?.local
        : undefined;

  // Rendered inline or inside the expanded dialog, never both: CodeMirror owns editorRef.
  const editorBlock = (
    <div className="flex min-w-0 flex-col gap-3">
      {localIgnore && (
        <div className="ss-note warn">
          <Info size={16} className="mt-0.5 shrink-0" />
          <div className="flex min-w-0 flex-1 flex-col gap-1.5">
            <span>{t('config.ignore.localNote', { path: shortenHome(localIgnore.path) })}</span>
            <pre dir="ltr" className="whitespace-pre-wrap break-all font-mono text-xs">
              {localIgnore.raw.trimEnd()}
            </pre>
          </div>
        </div>
      )}
      <div className="ss-code !overflow-hidden !p-0">
        <CodeMirror
          key={tab}
          value={editor.value}
          onChange={editor.onChange}
          readOnly={activeSaving}
          extensions={editor.extensions}
          theme="none"
          height={expanded ? 'calc(100vh - 13rem)' : '500px'}
          onCreateEditor={(view) => {
            editorRef.current = view;
          }}
          basicSetup={{
            lineNumbers: true,
            foldGutter: tab === 'config',
            highlightActiveLine: true,
            highlightSelectionMatches: true,
            bracketMatching: tab === 'config',
            indentOnInput: tab === 'config',
            autocompletion: false,
          }}
        />
      </div>
      <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2.5 @4xl:flex-nowrap">
        <span className="text-[13px] text-ink-3">{editor.hint}</span>
        <span className="flex flex-wrap items-center gap-2.5 @4xl:flex-nowrap">
          {tab === 'config' && (
            <Button
              variant="ghost"
              size="sm"
              onClick={handleBeautify}
              disabled={activeSaving}
              title={t('config.beautify.hint')}
            >
              <WandSparkles size={15} />
              {t('config.beautify')}
            </Button>
          )}
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setExpanded((v) => !v)}
            title={t(expanded ? 'config.collapse' : 'config.expand')}
          >
            {expanded ? <Minimize2 size={15} /> : <Maximize2 size={15} />}
            {t(expanded ? 'config.collapse' : 'config.expand')}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setShowRevertDialog(true)}
            disabled={!activeDirty || activeSaving}
          >
            {t('config.revert')}
          </Button>
          <Button
            variant="primary"
            size="sm"
            onClick={handleSave}
            disabled={activeSaving || !activeDirty}
          >
            <Save size={15} />
            {activeSaving ? t('config.saving') : t('config.save')}
          </Button>
        </span>
      </div>
    </div>
  );
  // The extensions tab renders its own branch and never this panel, but the type
  // cannot see that from here; AssistantPanel's default mode covers the dead case.
  const panelBlock = (
    <AssistantPanel
      mode={tab === 'extensions' ? undefined : tab}
      errors={tab === 'config' ? yamlErrors : []}
      changeCount={activeChangeCount}
      fieldPath={tab === 'config' ? fieldPath : null}
      cursorLine={cursorLine}
      source={editor.value}
      diff={tab === 'config' ? diff : { lines: [], changeCount: 0 }}
      editorRef={editorRef}
      onRevert={() => setShowRevertDialog(true)}
      ignoredSkills={ignoreData?.stats?.ignored_skills ?? []}
      ignoredAgents={agentIgnoreData?.stats?.ignored_agents ?? []}
    />
  );

  return (
    <div className="ss-wrap animate-page-in">
      <PageHeader
        className="!mb-0"
        title={t('layout.nav.settings')}
        subtitle={<ScopeSubtitle path={configDir} />}
      />
      <SettingsTabs current={tab === 'extensions' ? 'extensions' : 'files'} />

      {tab === 'extensions' ? (
        <ExtensionsSection isProjectMode={isProjectMode} />
      ) : (
        <>
          <div className="ss-note inf">
            <Info size={16} />
            <span className="flex-1">{t('config.filesIntro')}</span>
          </div>

          {showSyncBanner && (
            <div className="ss-note inf">
              <RefreshCw size={16} />
              <span className="flex-1">{t('config.banner.message')}</span>
              <Button variant="ghost" size="sm" onClick={() => setShowSyncBanner(false)}>
                {t('config.banner.dismiss')}
              </Button>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => {
                  setShowSyncPreview(true);
                  setShowSyncBanner(false);
                }}
              >
                {t('config.banner.previewSync')}
              </Button>
            </div>
          )}

          <div className="@container">
            <div className="grid grid-cols-1 items-start gap-5 @4xl:grid-cols-[140px_minmax(0,1fr)_240px]">
              <nav
                className="flex flex-wrap gap-1 @4xl:flex-col @4xl:flex-nowrap @4xl:gap-0"
                aria-label={t('settings.tab.files')}
              >
                {FILES.map(({ value, label }) => (
                  <button
                    key={value}
                    type="button"
                    className={`ss-nv ${tab === value ? 'on' : ''}`}
                    aria-current={tab === value ? 'page' : undefined}
                    onClick={() => handleTabChange(value)}
                  >
                    <FileCode size={15} className="shrink-0" />
                    <span
                      dir="ltr"
                      className="min-w-0 flex-1 truncate font-mono text-[13px] rtl:text-right"
                    >
                      {label}
                    </span>
                    {dirtyOf(value) && (
                      <span
                        className="n"
                        title={t('config.unsavedChanges')}
                        aria-label={t('config.unsavedChanges')}
                      >
                        •
                      </span>
                    )}
                  </button>
                ))}
              </nav>

              {expanded ? <div /> : editorBlock}

              {/* Sticky beside the editor: the file can be long, the panel should stay where the eye is */}
              <div className="top-6 min-w-0 @4xl:sticky">{!expanded && panelBlock}</div>
            </div>
          </div>
        </>
      )}

      <DialogShell
        open={expanded}
        onClose={() => setExpanded(false)}
        maxWidth="full"
        padding="none"
        preventClose
        ariaLabel={t('config.expand')}
      >
        <DialogHeader
          title={<bdi dir="ltr">{FILES.find((f) => f.value === tab)?.label}</bdi>}
          titleClassName="font-mono"
          onClose={() => setExpanded(false)}
        />
        <div className="db">
          <div className="@container">
            <div className="grid grid-cols-1 items-start gap-5 @2xl:grid-cols-[minmax(0,1fr)_360px]">
              {expanded && editorBlock}
              {expanded && panelBlock}
            </div>
          </div>
        </div>
      </DialogShell>

      <SyncPreviewModal open={showSyncPreview} onClose={() => setShowSyncPreview(false)} />

      {activeDirty && <UnsavedChangesGuard onDiscard={() => activeFile?.reset()} />}
      <ConfirmDialog
        open={showDiscardDialog}
        onConfirm={handleDiscard}
        onCancel={() => setShowDiscardDialog(false)}
        title={t('config.discard.title')}
        message={t('config.discard.message')}
        confirmText={t('config.discard.confirmText')}
        variant="danger"
      />

      <ConfirmDialog
        open={showRevertDialog}
        onConfirm={handleRevert}
        onCancel={() => setShowRevertDialog(false)}
        title={t('config.revert.title')}
        message={t('config.revert.message')}
        confirmText={t('config.revert.confirmText')}
        variant="danger"
      />

      <ConfirmDialog
        open={changedFile !== null}
        onConfirm={() => void reloadChanged()}
        onCancel={() => setChangedFile(null)}
        title={t('config.changed.title', {
          file: changedFile === 'config' ? 'config.yaml' : `.${changedFile}`,
        })}
        message={t('config.changed.message')}
        confirmText={t('config.changed.reload')}
        variant="danger"
        loading={configFetching || ignoreFetching || agentIgnoreFetching}
      />
    </div>
  );
}

// ─── ExtensionsSection ──────────────────────────────────────────────────────
// Manage transform extensions for the current mode: list installed ones,
// download bundled built-ins, and open the extensions directory in an editor.
function ExtensionsSection({ isProjectMode }: { isProjectMode: boolean }) {
  const t = useT();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  // Track every in-flight download by name so concurrent downloads each keep
  // their own spinner (a single string would let a later click clear an
  // earlier one's loading state).
  const [installing, setInstalling] = useState<Set<string>>(new Set());
  const [opening, setOpening] = useState(false);
  const [viewing, setViewing] = useState(false);
  const [removing, setRemoving] = useState<string | null>(null);
  // The extension pending removal confirmation, with the extras referencing it.
  const [removeTarget, setRemoveTarget] = useState<{ name: string; usedBy: string[] } | null>(null);

  const { data, isPending } = useQuery({
    queryKey: queryKeys.extensions,
    queryFn: () => api.listExtensions(),
    staleTime: staleTimes.extras,
  });
  const extensions = data?.extensions ?? [];
  const installed = extensions.filter((e) => e.installed);
  const available = extensions.filter((e) => !e.installed);
  const dirLabel = isProjectMode ? '.skillshare/extensions' : '~/.config/skillshare/extensions';

  const handleInstall = async (name: string) => {
    setInstalling((prev) => new Set(prev).add(name));
    try {
      await api.installExtension(name);
      toast(t('config.extensions.toast.installed', { name }, `Installed ${name}`), 'success');
      void invalidate(queryClient, 'extensionsChanged');
    } catch (err: any) {
      if (isConnectionLost(err)) {
        toast(t('common.connectionLost'), 'error');
        void invalidate(queryClient, 'extensionsChanged');
      } else {
        toast(err.message, 'error');
      }
    } finally {
      setInstalling((prev) => {
        const next = new Set(prev);
        next.delete(name);
        return next;
      });
    }
  };

  const handleOpenDir = async () => {
    setOpening(true);
    try {
      await api.openExtensionsDir();
      toast(t('config.extensions.toast.opened', {}, 'Opened extensions directory'), 'success');
    } catch (err: any) {
      toast(err.message, 'error');
    } finally {
      setOpening(false);
    }
  };

  // Open the confirmation dialog; the dialog body warns when the extension is
  // still referenced by one or more extras.
  const handleRemove = (ext: ExtensionInfo) => {
    setRemoveTarget({ name: ext.name, usedBy: ext.used_by ?? [] });
  };

  const confirmRemove = async () => {
    if (!removeTarget) return;
    const { name } = removeTarget;
    setRemoving(name);
    try {
      await api.removeExtension(name);
      toast(t('config.extensions.toast.removed', { name }, `Removed ${name}`), 'success');
      void invalidate(queryClient, 'extensionsChanged');
      setRemoveTarget(null);
    } catch (err: any) {
      toast(err.message, 'error');
    } finally {
      setRemoving(null);
    }
  };

  const removeInUse = (removeTarget?.usedBy.length ?? 0) > 0;

  return (
    <>
      <div className="flex items-start justify-between gap-6">
        <p className="max-w-[720px] text-[13px] leading-relaxed text-ink-2">
          {t(
            'config.extensions.description',
            {},
            'Extensions pass each file through a script during sync, so it arrives in the format a tool expects. Install one here, then select it on a target in Extras.',
          )}
        </p>
        <div className="flex shrink-0 gap-2">
          <Button variant="secondary" onClick={() => setViewing(true)}>
            <Eye size={15} />
            {t('config.extensions.viewFiles')}
          </Button>
          <Button variant="secondary" onClick={handleOpenDir} loading={opening}>
            <FolderOpen size={15} />
            {t('config.extensions.openDir', {}, 'Open directory')}
          </Button>
        </div>
      </div>
      {viewing && (
        <FilesDialog
          title={dirLabel}
          ariaLabel={t('config.extensions.viewFiles')}
          emptyText={t('config.extensions.emptyFolder')}
          files={{
            key: queryKeys.extensionFiles,
            list: () => api.extensionFiles().then((r) => r.files),
          }}
          file={(path) => ({
            key: queryKeys.extensionFile(path),
            read: () => api.extensionFile(path).then((r) => r.content),
          })}
          fresh
          onClose={() => setViewing(false)}
        />
      )}

      {isPending ? (
        <PageSkeleton />
      ) : (
        <div className="flex flex-col gap-8">
          <section>
            <div className="ss-sec">
              <h2>{t('config.extensions.installedHeading', {}, 'Installed')}</h2>
              <span className="ss-cnt">{installed.length}</span>
              <span dir="ltr" className="ml-auto font-mono text-xs text-ink-3">
                {dirLabel}
              </span>
            </div>
            {installed.length > 0 ? (
              <div className="ss-list">
                {installed.map((e) => (
                  <ExtensionItem
                    key={e.name}
                    ext={e}
                    onRemove={() => handleRemove(e)}
                    removing={removing === e.name}
                  />
                ))}
              </div>
            ) : (
              <EmptyState
                description={t('config.extensions.none', {}, 'No extensions installed yet.')}
              />
            )}
          </section>

          {available.length > 0 && (
            <section>
              <div className="ss-sec">
                <h2>{t('config.extensions.available', {}, 'Available to download')}</h2>
                <span className="ss-cnt">{available.length}</span>
              </div>
              <div className="ss-list">
                {available.map((e) => (
                  <ExtensionItem
                    key={e.name}
                    ext={e}
                    onInstall={() => handleInstall(e.name)}
                    installing={installing.has(e.name)}
                  />
                ))}
              </div>
            </section>
          )}
        </div>
      )}

      <ConfirmDialog
        open={removeTarget !== null}
        variant={removeInUse ? 'danger' : 'default'}
        title={
          removeInUse
            ? t('config.extensions.removeConfirm.inUseTitle', {}, 'Extension is in use')
            : t('config.extensions.removeConfirm.title', {}, 'Remove extension?')
        }
        message={
          removeInUse
            ? t(
                'config.extensions.removeConfirm.inUseMessage',
                { name: removeTarget?.name ?? '', extras: removeTarget?.usedBy.join(', ') ?? '' },
                `${removeTarget?.name} is used by: ${removeTarget?.usedBy.join(', ')}. Removing it will make those extras fail on next sync until you reinstall it or clear the extension from their targets. Remove anyway?`,
              )
            : t(
                'config.extensions.removeConfirm.message',
                { name: removeTarget?.name ?? '' },
                `Remove ${removeTarget?.name}? You can download it again later.`,
              )
        }
        confirmText={t('config.extensions.removeConfirm.confirm', {}, 'Remove')}
        loading={removing !== null}
        onConfirm={confirmRemove}
        onCancel={() => setRemoveTarget(null)}
      />
    </>
  );
}

// One extension row: name, what it does, and the action for its state.
function ExtensionItem({
  ext,
  onInstall,
  installing,
  onRemove,
  removing,
}: {
  ext: ExtensionInfo;
  onInstall?: () => void;
  installing?: boolean;
  onRemove?: () => void;
  removing?: boolean;
}) {
  const t = useT();
  return (
    <div className="ss-r">
      <FileCog size={16} className="shrink-0 text-ink-3" />
      <span className="flex min-w-0 flex-1 flex-col gap-px">
        <span className="nm m">{ext.name}</span>
        {ext.description && (
          <span className="truncate text-[13px] text-ink-2">{ext.description}</span>
        )}
      </span>
      {ext.builtin && <span className="ss-tag">built-in</span>}
      {ext.used_by && ext.used_by.length > 0 && (
        <span className="ss-tag">
          {t(
            'config.extensions.usedByBadge',
            { count: ext.used_by.length },
            `in use \u00b7 ${ext.used_by.length}`,
          )}
        </span>
      )}
      {onInstall ? (
        <Button variant="secondary" size="sm" onClick={onInstall} loading={installing}>
          <Download size={14} />
          {t('config.extensions.download', {}, 'Download')}
        </Button>
      ) : (
        <Button variant="ghost" size="sm" onClick={onRemove} loading={removing}>
          {t('config.extensions.remove', {}, 'Remove')}
        </Button>
      )}
    </div>
  );
}
