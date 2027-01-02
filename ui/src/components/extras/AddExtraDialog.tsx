import { Fragment, useState } from 'react';
import { Link } from 'react-router-dom';
import { CircleAlert, FileText, Folder, Plus, X } from 'lucide-react';
import { api } from '../../api/client';
import type { AvailableTarget } from '../../api/client';
import { joinFile, shortenHome } from '../../lib/paths';
import { useT } from '../../i18n';
import { segSlide } from '../../lib/segSlide';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import { useDraftClose } from '../../hooks/useDraftClose';
import DialogShell from '../DialogShell';
import { Select } from '../Input';
import Switch from '../Switch';
import { useToast } from '../Toast';
import { dropsLinks, isAgentsExtra } from '../instructions/instructionsView';
import { FILE_MODES, MODES, applyDraftChange } from './ExtraEditDialogs';
import MonoText, { marked } from './MonoText';
import { FileScene, FolderScene } from './ExtraScene';
import { TargetMark } from './TargetMark';
import { cleanRelPath, fullExtraName, leavesProject, projectSourceHint } from './projectExtras';

/** The project an extra is added to: its name and its folder. */
export interface TargetProject {
  name: string;
  path: string;
}

/** A file name typed where a path would be wrong. */
export const isPathLike = (name: string) => /[\\/]/.test(name);

export interface Draft {
  id: string; // stable key: paths can be empty or repeated while editing
  path: string;
  mode: string; // empty until one is picked, see modeOf
  flatten: boolean;
  extension: string;
  as: string; // single-file extra: target file name, empty keeps the source name
}

export const newDraft = (): Draft => ({
  id: crypto.randomUUID(),
  path: '',
  mode: '',
  flatten: false,
  extension: '',
  as: '',
});

/** The picked mode; until then a copy for a file whose tool ignores links, else merge. */
const modeOf = (d: Draft, fileName = '') =>
  d.mode || (dropsLinks(d.as.trim() || fileName) ? 'copy' : 'merge');

/** A single-file extra to start from, as a target page's "Share with Extras" asks for it. */
export interface FilePrefill {
  file: string;
  target: string; // the folder holding the file
}

/** An extra name from a file name: APPEND_SYSTEM.md → APPEND_SYSTEM, .goosehints → goosehints. */
export const nameFromFile = (file: string) => {
  const base = file
    .trim()
    .replace(/^.*[\\/]/, '')
    .replace(/^\.+/, '');
  return (base.replace(/\.[^.]*$/, '') || base)
    .replace(/[^a-zA-Z0-9_-]+/g, '-')
    .replace(/^[_-]+/, '');
};

/** A target's folder. In a project it follows a fixed `<project>/`, and one that leaves the project is marked. */
function PathInput({
  draft,
  onChange,
  project,
  placeholder,
  disabled,
}: {
  draft: Draft;
  onChange: (next: Draft) => void;
  project?: string;
  placeholder: string;
  disabled: boolean;
}) {
  const t = useT();
  const bad = project !== undefined && leavesProject(draft.path);
  return (
    <span dir="ltr" className={`ss-inp min-w-0 flex-1 ${bad ? 'err' : ''}`}>
      {project !== undefined && (
        <span className="shrink-0 font-mono text-[13px] text-ink-3">{project}/</span>
      )}
      <input
        className={project !== undefined ? 'font-mono' : undefined}
        value={draft.path}
        onChange={(e) => onChange({ ...draft, path: e.target.value })}
        placeholder={placeholder}
        aria-label={t('extras.modal.colPath')}
        aria-invalid={bad}
        disabled={disabled}
      />
    </span>
  );
}

/** Under a target row whose path leaves the project folder. */
function OutsideProject({ project }: { project: string }) {
  const t = useT();
  return (
    <div className="ss-r !min-h-0 !px-3 !pt-0 !pb-2.5 !border-t-0" role="alert">
      <span className="flex items-center gap-1.5 pl-[42px] text-[12.5px] text-bad">
        <CircleAlert size={14} className="shrink-0" />
        <span>{t('extras.project.outside', { project })}</span>
      </span>
    </div>
  );
}

/** Folder · File name · Mode for a single-file extra, shared by the Add extra dialog and the inline Add target row. */
function FileDraftFields({
  draft,
  onChange,
  fileName,
  known,
  project,
  disabled,
}: {
  draft: Draft;
  onChange: (next: Draft) => void;
  fileName: string;
  known: AvailableTarget[];
  project?: string; // a project's extra: paths are relative to its folder
  disabled: boolean;
}) {
  const t = useT();
  return (
    <>
      <TargetMark path={project ? '' : draft.path} known={known} />
      <PathInput
        draft={draft}
        onChange={onChange}
        project={project}
        placeholder={project ? '.' : '~/.claude'}
        disabled={disabled}
      />
      <span className={`ss-inp w-[170px] shrink-0 ${isPathLike(draft.as) ? 'err' : ''}`}>
        <input
          value={draft.as}
          onChange={(e) => onChange({ ...draft, as: e.target.value })}
          placeholder={fileName || 'CONVENTIONS.md'}
          aria-label={t('extras.modal.fileName')}
          aria-invalid={isPathLike(draft.as)}
          title={isPathLike(draft.as) ? t('extras.modal.fileNameInvalid') : undefined}
          disabled={disabled}
        />
      </span>
      <Select
        className="w-[104px] shrink-0"
        value={modeOf(draft, fileName)}
        onChange={(v) => onChange(applyDraftChange(draft, { mode: v }))}
        options={FILE_MODES.map((m) => ({
          value: m,
          label: m,
          description: t(`extras.fileModeDescription.${m}`),
        }))}
        disabled={disabled}
      />
    </>
  );
}

/** Folder · Extension · Mode · flatten, shared by the Add extra dialog and the inline Add target row. */
function DraftFields({
  draft,
  onChange,
  extensions,
  known,
  project,
  disabled,
}: {
  draft: Draft;
  onChange: (next: Draft) => void;
  extensions: string[];
  known: AvailableTarget[];
  project?: string;
  disabled: boolean;
}) {
  const t = useT();
  const locked = draft.extension !== '';
  return (
    <>
      <TargetMark path={project ? '' : draft.path} known={known} />
      <PathInput
        draft={draft}
        onChange={onChange}
        project={project}
        placeholder={project ? '.cursor/rules' : '~/.claude/commands'}
        disabled={disabled}
      />
      <Select
        className="w-[170px] shrink-0"
        value={draft.extension}
        onChange={(v) => onChange(applyDraftChange(draft, { extension: v }))}
        options={[
          { value: '', label: t('extras.noExtension') },
          ...extensions.map((e) => ({ value: e, label: e })),
        ]}
        disabled={disabled || extensions.length === 0}
      />
      <Select
        className="w-[104px] shrink-0"
        value={locked ? 'copy' : draft.mode || 'merge'}
        onChange={(v) => onChange(applyDraftChange(draft, { mode: v }))}
        options={MODES.map((m) => ({
          value: m,
          label: m,
          description: t(`extras.modeDescription.${m}`),
        }))}
        disabled={disabled || locked}
      />
      <span className="flex w-[96px] shrink-0 items-center gap-2">
        <Switch
          checked={draft.flatten}
          aria-label={t('extras.flatten')}
          onChange={() => onChange({ ...draft, flatten: !draft.flatten })}
          disabled={disabled || draft.mode === 'symlink'}
        />
        <span className="text-xs text-ink-2">flatten</span>
      </span>
    </>
  );
}

export function AddExtraDialog({
  onClose,
  onCreated,
  extensions,
  known,
  sharedDir,
  folders,
  initial,
  project,
}: {
  onClose: () => void;
  onCreated: (agents: boolean) => void;
  extensions: string[];
  known: AvailableTarget[];
  sharedDir: string;
  folders: string[]; // folders in sharedDir that single-file extras already use
  initial?: FilePrefill;
  /** Add the extra to this project's entry: its source is fixed and its target paths are relative to its folder. */
  project?: TargetProject;
}) {
  const { toast } = useToast();
  const t = useT();
  const [name, setName] = useState(initial ? nameFromFile(initial.file) : '');
  // A single file's name follows its file name until the user types one.
  const [nameTyped, setNameTyped] = useState(false);
  const [single, setSingle] = useState(Boolean(initial));
  const [file, setFile] = useState(initial?.file ?? '');
  const changeFile = (next: string) => {
    setFile(next);
    if (!nameTyped) setName(nameFromFile(next));
  };
  const [custom, setCustom] = useState(false);
  const [source, setSource] = useState('');
  const [folder, setFolder] = useState('');
  const [drafts, setDrafts] = useState<Draft[]>(() => [
    { ...newDraft(), path: initial?.target ?? '' },
  ]);
  // The picture below the list follows the target changed last.
  const [changed, setChanged] = useState('');
  const shown = drafts.find((d) => d.id === changed) ?? drafts[0];
  const changeDraft = (i: number, next: Draft) => {
    setDrafts(drafts.map((x, j) => (j === i ? next : x)));
    setChanged(next.id);
  };
  const [saving, setSaving] = useState(false);
  const { requestClose, confirmation } = useDraftClose(onClose, {
    name,
    single,
    file,
    custom,
    source,
    folder,
    drafts,
  });
  const title = project
    ? t('extras.project.addTitle', { project: project.name })
    : t('extras.addExtraTitle');
  const valid = drafts.filter((d) => d.path.trim());
  // The first target whose path leaves the project folder.
  const outside = project ? drafts.findIndex((d) => leavesProject(d.path)) : -1;
  const fileName = file.trim();
  // A single file in the shared folder can use another extra's folder; empty means the extra's name.
  const folderName = single && !custom ? folder.trim() : '';
  const fileOk =
    !single ||
    (fileName !== '' &&
      !isPathLike(fileName) &&
      !isPathLike(folderName) &&
      valid.every((d) => !isPathLike(d.as.trim())));
  const canCreate =
    name.trim() !== '' &&
    valid.length > 0 &&
    (!custom || source.trim() !== '') &&
    fileOk &&
    outside < 0 &&
    !saving;
  // A project's AGENTS.md extra stays in its own list.
  const agents = !project && single && isAgentsExtra({ file: fileName });
  // The separator between the source folder and the file name, a backslash on Windows.
  const sourceSep = joinFile(custom ? source : sharedDir, '').slice(-1);

  // Keep each target's mode valid for the chosen kind.
  const switchKind = (toSingle: boolean) => {
    const modes: readonly string[] = toSingle ? FILE_MODES : MODES;
    setSingle(toSingle);
    setDrafts(drafts.map((d) => (modes.includes(d.mode) ? d : { ...d, mode: '' })));
  };

  const create = async () => {
    if (!canCreate) return;
    setSaving(true);
    try {
      const rel = (d: Draft) => (project ? cleanRelPath(d.path) : d.path.trim());
      await api.createExtra({
        name: project ? fullExtraName(project.name, name.trim()) : name.trim(),
        ...(custom && { source: source.trim() }),
        ...(folderName && folderName !== name.trim() && { folder: folderName }),
        ...(single && { file: fileName }),
        targets: valid.map((d) =>
          single
            ? { path: rel(d), mode: modeOf(d, fileName), ...(d.as.trim() && { as: d.as.trim() }) }
            : {
                path: rel(d),
                mode: d.extension ? 'copy' : d.mode || 'merge',
                flatten: d.flatten,
                ...(d.extension && { extension: d.extension }),
              },
        ),
      });
      toast(t('extras.toast.created', { name: name.trim() }), 'success');
      onCreated(agents);
    } catch (err) {
      toast((err as Error).message, 'error');
      setSaving(false);
    }
  };

  return (
    <DialogShell
      open
      onClose={requestClose}
      padding="none"
      preventClose={saving}
      ariaLabel={title}
      className="!max-w-[800px]"
    >
      <DialogHeader
        title={title}
        subtitle={
          project ? (
            <MonoText
              text={t(
                'extras.project.addSubtitle',
                marked({ project: project.name, path: shortenHome(project.path) }, ['path']),
              )}
            />
          ) : (
            t('extras.modal.subtitle')
          )
        }
        onClose={requestClose}
        closeDisabled={saving}
      />
      <div className="db">
        <div className="grid grid-cols-2 gap-3.5">
          <div className="ss-fld">
            <label htmlFor="extra-name">{t('extras.modal.name')}</label>
            <span className="ss-inp">
              <input
                id="extra-name"
                autoFocus
                value={name}
                onChange={(e) => {
                  setName(e.target.value);
                  setNameTyped(e.target.value !== '');
                }}
                placeholder={t('extras.modal.namePlaceholder')}
                disabled={saving}
              />
            </span>
            <span className="hp">
              {project ? (
                <MonoText
                  text={t(
                    'extras.project.nameHint',
                    marked({ name: fullExtraName(project.name, name.trim() || '…') }, ['name']),
                  )}
                />
              ) : (
                t(
                  single
                    ? 'extras.modal.nameHintFile'
                    : custom
                      ? 'extras.modal.nameHintCustom'
                      : 'extras.modal.nameHint',
                )
              )}
            </span>
          </div>
          <div className="ss-fld">
            <span id="extra-kind" className="text-[13px] font-semibold">
              {t('extras.modal.sync')}
            </span>
            <div
              ref={segSlide}
              className="ss-seg self-start"
              role="radiogroup"
              aria-labelledby="extra-kind"
            >
              {[false, true].map((on) => (
                <button
                  key={String(on)}
                  type="button"
                  role="radio"
                  aria-checked={single === on}
                  className={single === on ? 'on' : ''}
                  onClick={() => switchKind(on)}
                  disabled={saving}
                >
                  {on ? <FileText size={14} /> : <Folder size={14} />}
                  {t(on ? 'extras.modal.syncFile' : 'extras.modal.syncFolder')}
                </button>
              ))}
            </div>
          </div>
          <div className="ss-fld">
            <span className="text-[13px] font-semibold">{t('extras.modal.source')}</span>
            {project ? (
              <span className="ss-inp">
                <span className="truncate">{t('extras.project.sourceFixed')}</span>
              </span>
            ) : (
              <Select
                value={custom ? 'custom' : 'shared'}
                onChange={(v) => setCustom(v === 'custom')}
                options={[
                  { value: 'shared', label: t('extras.sourceType.shared') },
                  { value: 'custom', label: t('extras.sourceType.custom') },
                ]}
                disabled={saving}
              />
            )}
            {project ? (
              <span dir="ltr" className="hp truncate font-mono rtl:text-right">
                {projectSourceHint(
                  shortenHome(sharedDir),
                  project.name,
                  single ? undefined : name.trim() || '…',
                )}
              </span>
            ) : single ? null : custom ? (
              <span className="ss-inp">
                <input
                  dir={source ? 'ltr' : undefined}
                  value={source}
                  onChange={(e) => setSource(e.target.value)}
                  placeholder={t('extras.modal.sourcePathPlaceholder')}
                  aria-label={t('extras.sourceType.custom')}
                  disabled={saving}
                />
              </span>
            ) : (
              <span dir="ltr" className="hp truncate font-mono rtl:text-right">
                {joinFile(shortenHome(sharedDir), name.trim() || '…')}
              </span>
            )}
          </div>
          {single && (
            <div className="ss-fld col-span-2">
              <span className="text-[13px] font-semibold">{t('extras.modal.sourceFile')}</span>
              {/* The source file as one path: <folder> <sep> <file name>. */}
              <div dir="ltr" className="flex min-w-0 items-center gap-1.5">
                {project ? null : custom ? (
                  <span className="ss-inp flex-[3]">
                    <input
                      value={source}
                      onChange={(e) => setSource(e.target.value)}
                      placeholder={t('extras.modal.sourcePathPlaceholder')}
                      aria-label={t('extras.sourceType.custom')}
                      disabled={saving}
                    />
                  </span>
                ) : (
                  <>
                    <span
                      className="max-w-[40%] shrink-0 truncate font-mono text-[12.5px] text-ink-3"
                      title={sharedDir}
                    >
                      {joinFile(shortenHome(sharedDir), '')}
                    </span>
                    <span className={`ss-inp flex-1 ${isPathLike(folderName) ? 'err' : ''}`}>
                      <input
                        value={folder}
                        onChange={(e) => setFolder(e.target.value)}
                        placeholder={name.trim() || t('extras.modal.sourceFolder')}
                        aria-label={t('extras.modal.sourceFolder')}
                        aria-invalid={isPathLike(folderName)}
                        disabled={saving}
                      />
                    </span>
                  </>
                )}
                {!project && <span className="font-mono text-ink-3">{sourceSep}</span>}
                <span className={`ss-inp flex-[2] ${isPathLike(fileName) ? 'err' : ''}`}>
                  <input
                    value={file}
                    onChange={(e) => changeFile(e.target.value)}
                    placeholder="CONVENTIONS.md"
                    aria-label={t('extras.modal.fileName')}
                    aria-invalid={isPathLike(fileName)}
                    disabled={saving}
                  />
                </span>
              </div>
              {/* Folders other single-file extras use, one click to share one. */}
              {!custom && !project && folders.length > 0 && (
                <span className="flex flex-wrap items-center gap-1.5 text-[12.5px] text-ink-3">
                  {t('extras.modal.existingFolders')}
                  {folders.map((f) => (
                    <button
                      key={f}
                      type="button"
                      className={`ss-tag font-mono hover:text-ink ${folderName === f ? '!text-ink' : ''}`}
                      aria-pressed={folderName === f}
                      onClick={() => setFolder(f)}
                      disabled={saving}
                    >
                      {f}
                    </button>
                  ))}
                </span>
              )}
              {isPathLike(folderName) ? (
                <span className="hp text-bad">{t('extras.modal.sourceFolderInvalid')}</span>
              ) : isPathLike(fileName) ? (
                <span className="hp text-bad">{t('extras.modal.fileNameInvalid')}</span>
              ) : (
                !custom &&
                !project && <span className="hp">{t('extras.modal.sourceFolderHint')}</span>
              )}
            </div>
          )}
          {agents && (
            <div className="ss-note inf col-span-2">
              <span className="flex-1">{t('extras.modal.agentsNote')}</span>
            </div>
          )}
        </div>

        <div className="flex flex-col gap-1.5">
          <span className="text-[13px] font-semibold">{t('extras.modal.targets')}</span>
          <div className="ss-list !shadow-none">
            <div className="ss-lh !px-3">
              <span className="w-[30px]" />
              <span className="flex-1">{t('extras.modal.colPath')}</span>
              <span className="w-[170px]">
                {t(single ? 'extras.modal.fileName' : 'extras.modal.colExtension')}
              </span>
              <span className="w-[104px]">{t('extras.modal.colMode')}</span>
              {!single && <span className="w-[96px]" />}
              <span className="w-[30px]" />
            </div>
            {drafts.map((d, i) => (
              <Fragment key={d.id}>
                <div className="ss-r !min-h-[52px] !px-3 !py-1.5">
                  {single ? (
                    <FileDraftFields
                      draft={d}
                      onChange={(next) => changeDraft(i, next)}
                      fileName={fileName}
                      known={known}
                      project={project?.name}
                      disabled={saving}
                    />
                  ) : (
                    <DraftFields
                      draft={d}
                      onChange={(next) => changeDraft(i, next)}
                      extensions={extensions}
                      known={known}
                      project={project?.name}
                      disabled={saving}
                    />
                  )}
                  <button
                    type="button"
                    className="ss-ib shrink-0 disabled:invisible"
                    aria-label={t('extras.removeTarget')}
                    onClick={() => setDrafts(drafts.filter((_, j) => j !== i))}
                    disabled={saving || drafts.length === 1}
                  >
                    <X size={16} />
                  </button>
                </div>
                {project && leavesProject(d.path) && <OutsideProject project={project.name} />}
              </Fragment>
            ))}
            <div className="ss-r !min-h-10 !px-3">
              <button
                type="button"
                className="flex items-center gap-[7px] pl-4 text-[13px] text-ink-2 hover:text-ink"
                onClick={() => setDrafts([...drafts, newDraft()])}
                disabled={saving}
              >
                <Plus size={14} />
                {t('extras.addTarget')}
              </button>
            </div>
          </div>
          {!single && extensions.length === 0 && (
            <span className="text-[12.5px] text-ink-3">
              {t('extras.hint.extension')}{' '}
              <Link to="/config?tab=extensions" className="font-semibold text-ink-2 hover:text-ink">
                {t('extras.installExtensionHint')}
              </Link>
            </span>
          )}
          {project && (
            <span className="text-[12.5px] text-ink-3">
              <MonoText
                text={t(
                  single ? 'extras.project.pathHintFile' : 'extras.project.pathHint',
                  marked(
                    {
                      first: single ? '.' : 'AGENTS.md',
                      second: single ? 'docs' : '.cursor/rules',
                    },
                    ['first', 'second'],
                  ),
                )}
              />
            </span>
          )}
        </div>
        {single ? (
          <FileScene mode={modeOf(shown, fileName)} />
        ) : (
          <FolderScene
            mode={shown.extension ? 'copy' : shown.mode || 'merge'}
            flatten={shown.flatten}
            extension={shown.extension !== ''}
          />
        )}
      </div>
      <div className="df">
        {outside >= 0 ? (
          <span className="flex-1 text-[13px] text-bad">
            {t('extras.project.fixTarget', { n: outside + 1 })}
          </span>
        ) : (
          <span className="flex-1" />
        )}
        <Button variant="ghost" onClick={requestClose} disabled={saving}>
          {t('extras.cancel')}
        </Button>
        <Button variant="primary" loading={saving} disabled={!canCreate} onClick={create}>
          {t('extras.create')}
        </Button>
      </div>
      {confirmation}
    </DialogShell>
  );
}

export function AddTargetRow({
  onAdd,
  onCancel,
  extensions,
  known,
  file,
  project,
}: {
  onAdd: (draft: Draft) => Promise<boolean>;
  onCancel: () => void;
  extensions: string[];
  known: AvailableTarget[];
  file?: string; // single-file extra: the source file name
  project?: string; // a project's extra: the path is relative to this project's folder
}) {
  const t = useT();
  const [draft, setDraft] = useState(newDraft);
  const [busy, setBusy] = useState(false);
  const outside = project !== undefined && leavesProject(draft.path);
  const ready = draft.path.trim() !== '' && !isPathLike(draft.as.trim()) && !outside;
  const add = async () => {
    if (!ready || busy) return;
    setBusy(true);
    if (!(await onAdd({ ...draft, mode: modeOf(draft, file) }))) setBusy(false);
  };
  return (
    <>
      <form
        className="ss-r !min-h-[52px] !py-1.5"
        onSubmit={(e) => {
          e.preventDefault();
          void add();
        }}
      >
        {file ? (
          <FileDraftFields
            draft={draft}
            onChange={setDraft}
            fileName={file}
            known={known}
            project={project}
            disabled={busy}
          />
        ) : (
          <DraftFields
            draft={draft}
            onChange={setDraft}
            extensions={extensions}
            known={known}
            project={project}
            disabled={busy}
          />
        )}
        <Button type="submit" variant="primary" size="sm" loading={busy} disabled={!ready}>
          {t('extras.addTarget')}
        </Button>
        <button
          type="button"
          className="ss-ib shrink-0"
          aria-label={t('extras.cancel')}
          onClick={onCancel}
          disabled={busy}
        >
          <X size={16} />
        </button>
      </form>
      {outside && <OutsideProject project={project} />}
    </>
  );
}
