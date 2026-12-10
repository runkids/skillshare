import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useQueryClient } from '@tanstack/react-query';
import {
  ArrowUpRight,
  Ellipsis,
  FileText,
  FoldVertical,
  FolderPlus,
  Link2,
  ListFilter,
  Pencil,
  Plus,
  Puzzle,
  RefreshCw,
  Trash2,
  Zap,
} from 'lucide-react';
import { api } from '../../api/client';
import type { Extra, ExtraTarget, Project } from '../../api/client';
import { queryKeys } from '../../lib/queryKeys';
import { invalidate } from '../../lib/queryEvents';
import { buildSyncToast, sumEntry, syncToastType } from '../../lib/extrasSyncToast';
import { joinFile, shortenHome } from '../../lib/paths';
import { useT, plural } from '../../i18n';
import ConfirmDialog from '../ConfirmDialog';
import { SkillContextMenu, type ContextMenuItem } from '../TargetMenu';
import { useToast } from '../Toast';
import { HOLDS_OWN_FILES } from '../sync/syncView';
import { projectUrl } from '../projects/projectView';
import { AddTargetRow, type Draft, type TargetProject } from './AddExtraDialog';
import RemoveProjectExtraDialog from './RemoveProjectExtraDialog';
import {
  bareExtraName,
  cleanRelPath,
  groupActions,
  relPathOf,
  underProject,
  type GroupAction,
} from './projectExtras';
import { EditExtraDialog, EditTargetDialog, FILE_MODES, MODES } from './ExtraEditDialogs';
import { TargetMark } from './TargetMark';
import { useExtrasEnv } from './useExtrasEnv';

const STATUS: Record<string, { tone: string; labelKey: string }> = {
  synced: { tone: 'ok', labelKey: 'extras.status.synced' },
  drift: { tone: 'warn', labelKey: 'extras.status.drift' },
  modified: { tone: 'warn', labelKey: 'extras.status.modified' },
  'not synced': { tone: 'warn', labelKey: 'extras.status.notSynced' },
  'no source': { tone: 'bad', labelKey: 'extras.status.sourceMissing' },
  [HOLDS_OWN_FILES]: { tone: 'warn', labelKey: 'extras.status.holdsOwnFiles' },
};

/** Which project declares a read-only extra, linking to the project's page when it is known. */
function ProjectTag({ name, projects }: { name: string; projects?: Project[] }) {
  const t = useT();
  const project = projects?.find((p) => p.name === name);
  return (
    <span className="ss-tag shrink-0" title={t('extras.project.declaredBy', { name })}>
      {project ? (
        <Link to={projectUrl(project.path)} className="hover:text-ink">
          {name}
        </Link>
      ) : (
        name
      )}
    </span>
  );
}

function TargetTags({ target, total }: { target: ExtraTarget; total: number }) {
  const t = useT();
  const filtered = (target.include?.length ?? 0) + (target.exclude?.length ?? 0) > 0;
  return (
    <span className="flex w-[210px] shrink-0 items-center gap-1.5">
      {target.extension && (
        <span className="ss-tag">
          <Puzzle size={11} />
          {target.extension}
        </span>
      )}
      <span className="ss-tag">{target.mode}</span>
      {target.flatten && <span className="ss-tag">flatten</span>}
      {filtered && (
        <span className="ss-tag">
          <ListFilter size={11} />
          {t('extras.filteredFiles', { count: target.file_count, total })}
        </span>
      )}
    </span>
  );
}

/** The extras list: a group per extra with a row per target, and the menus and dialogs that edit them. */
export default function ExtrasList({
  extras,
  projects,
  project,
}: {
  extras: Extra[];
  projects?: Project[];
  /** Shown on this project's page, where its extras are edited. Without it, project extras are read-only. */
  project?: TargetProject;
}) {
  const { toast } = useToast();
  const t = useT();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const onProjectPage = project !== undefined;
  // A project's extra changes the project list and its health too.
  const changed = (extra: Pick<Extra, 'project'>) =>
    void invalidate(queryClient, extra.project ? 'projectExtrasChanged' : 'extrasChanged');
  const { extensions, known, sharedDir } = useExtrasEnv();
  const [addingTo, setAddingTo] = useState<string | null>(null);
  const [menu, setMenu] = useState<{ x: number; y: number; items: ContextMenuItem[] } | null>(null);
  const [removeExtra, setRemoveExtra] = useState<Extra | null>(null);
  const [removeTarget, setRemoveTarget] = useState<{ extra: Extra; path: string } | null>(null);
  const [removing, setRemoving] = useState(false);
  const [editing, setEditing] = useState<{ extra: Extra; target?: ExtraTarget } | null>(null);
  const closeEdit = () => {
    if (editing) changed(editing.extra);
    setEditing(null);
  };

  const openMenu = (e: React.MouseEvent<HTMLButtonElement>, items: ContextMenuItem[]) => {
    const r = e.currentTarget.getBoundingClientRect();
    setMenu({ x: r.left, y: r.bottom + 4, items });
  };

  const sync = async (extra: Extra, force: boolean) => {
    const { name } = extra;
    try {
      const res = await api.syncExtras({ name, force });
      const totals = sumEntry(res.extras.find((e) => e.name === name));
      toast(
        buildSyncToast(
          t('extras.toast.syncOne', { name }),
          t('extras.toast.syncOneFailed', { name }),
          totals,
          force,
          t,
        ),
        syncToastType(totals),
      );
      changed(extra);
    } catch (err) {
      toast((err as Error).message, 'error');
    }
  };

  const changeTarget = async (
    extra: Extra,
    target: ExtraTarget,
    patch: { mode?: string; flatten?: boolean; extension?: string },
    message: string,
  ) => {
    const { name } = extra;
    // Show the choice right away instead of waiting for the PATCH and refetch
    const prev = queryClient.getQueryData<{ extras: Extra[] }>(queryKeys.extras);
    queryClient.setQueryData<{ extras: Extra[] }>(
      queryKeys.extras,
      (old) =>
        old && {
          extras: old.extras.map((e) =>
            e.name !== name
              ? e
              : {
                  ...e,
                  targets: e.targets.map((tg) =>
                    tg.path !== target.path ? tg : { ...tg, ...patch },
                  ),
                },
          ),
        },
    );
    try {
      await api.setExtraMode(
        name,
        target.path,
        patch.mode ?? target.mode,
        patch.flatten,
        patch.extension,
      );
      toast(message, 'success');
      changed(extra);
    } catch (err) {
      if (prev) queryClient.setQueryData(queryKeys.extras, prev);
      toast((err as Error).message, 'error');
    }
  };

  const addTarget = async (extra: Extra, d: Draft) => {
    const { name } = extra;
    // A project's target is a path from its folder.
    const path = extra.project ? cleanRelPath(d.path) : d.path.trim();
    try {
      await api.addExtraTarget(
        name,
        extra.file
          ? { path, mode: d.mode, ...(d.as.trim() && { as: d.as.trim() }) }
          : { path, mode: d.extension ? 'copy' : d.mode, flatten: d.flatten },
      );
      // The add endpoint takes no extension, so set it on the new target afterwards
      if (d.extension) await api.setExtraMode(name, path, 'copy', undefined, d.extension);
      toast(t('extras.toast.targetAdded', { path }), 'success');
      setAddingTo(null);
      changed(extra);
      return true;
    } catch (err) {
      toast((err as Error).message, 'error');
      changed(extra);
      return false;
    }
  };

  const extraMenu = (extra: Extra): ContextMenuItem[] => {
    const owner = extra.project ? projects?.find((p) => p.name === extra.project) : undefined;
    const items: Record<GroupAction, ContextMenuItem> = {
      sync: {
        key: 'sync',
        label: t('extras.sync'),
        icon: <RefreshCw size={14} />,
        onSelect: () => void sync(extra, false),
      },
      force: {
        key: 'force',
        label: t('extras.forceSync'),
        icon: <Zap size={14} />,
        onSelect: () => void sync(extra, true),
      },
      edit: {
        key: 'edit',
        label: t('extras.editExtra'),
        icon: <Pencil size={14} />,
        onSelect: () => setEditing({ extra }),
      },
      remove: {
        key: 'remove',
        label: t('extras.removeConfirm.title'),
        icon: <Trash2 size={14} />,
        danger: true,
        onSelect: () => setRemoveExtra(extra),
      },
      editInProject: {
        key: 'editInProject',
        label: t('extras.project.editThere', { project: extra.project ?? '' }),
        icon: <ArrowUpRight size={14} />,
        separatorBefore: true,
        onSelect: () => owner && void navigate(projectUrl(owner.path, 'extras')),
      },
    };
    return groupActions(extra, onProjectPage)
      .filter((action) => action !== 'editInProject' || owner)
      .map((action) => items[action]);
  };

  // Single files: merge, copy or import; symlink only when a target already uses it.
  const fileTargetMenu = (extra: Extra, tg: ExtraTarget): ContextMenuItem[] => [
    {
      key: 'mode',
      label: t('extras.modal.colMode'),
      icon: <Link2 size={14} />,
      items: [...FILE_MODES, ...(tg.mode === 'symlink' ? ['symlink'] : [])].map((m) => ({
        key: m,
        label: m,
        selected: tg.mode === m,
        onSelect: () =>
          void changeTarget(extra, tg, { mode: m }, t('extras.toast.modeChanged', { mode: m })),
      })),
    },
    {
      key: 'edit',
      label: t('extras.editTarget'),
      icon: <Pencil size={14} />,
      onSelect: () => setEditing({ extra, target: tg }),
    },
    ...(extra.targets.length > 1
      ? [
          {
            key: 'remove',
            label: t('extras.removeTarget'),
            icon: <Trash2 size={14} />,
            danger: true,
            onSelect: () => setRemoveTarget({ extra, path: tg.path }),
          },
        ]
      : []),
  ];

  const targetMenu = (extra: Extra, tg: ExtraTarget): ContextMenuItem[] =>
    extra.file
      ? fileTargetMenu(extra, tg)
      : [
          ...(extensions.length > 0 || tg.extension
            ? [
                {
                  key: 'extension',
                  label: t('extras.modal.colExtension'),
                  icon: <Puzzle size={14} />,
                  items: [
                    {
                      key: '',
                      label: t('extras.noExtension'),
                      selected: !tg.extension,
                      onSelect: () =>
                        void changeTarget(
                          extra,
                          tg,
                          { extension: '' },
                          t('extras.toast.extensionCleared'),
                        ),
                    },
                    ...[...new Set([...extensions, ...(tg.extension ? [tg.extension] : [])])].map(
                      (e) => ({
                        key: e,
                        label: extensions.includes(e)
                          ? e
                          : t('extras.extensionMissing', { extension: e }),
                        selected: tg.extension === e,
                        onSelect: () =>
                          void changeTarget(
                            extra,
                            tg,
                            { mode: 'copy', extension: e },
                            t('extras.toast.extensionChanged', { extension: e }),
                          ),
                      }),
                    ),
                  ],
                },
              ]
            : []),
          ...(tg.extension
            ? []
            : [
                {
                  key: 'mode',
                  label: t('extras.modal.colMode'),
                  icon: <Link2 size={14} />,
                  items: MODES.map((m) => ({
                    key: m,
                    label: m,
                    selected: tg.mode === m,
                    onSelect: () =>
                      void changeTarget(
                        extra,
                        tg,
                        { mode: m, ...(m === 'symlink' && tg.flatten ? { flatten: false } : {}) },
                        t('extras.toast.modeChanged', { mode: m }),
                      ),
                  })),
                },
              ]),
          ...(tg.mode === 'symlink'
            ? []
            : [
                {
                  key: 'flatten',
                  label: t('extras.flatten'),
                  icon: <FoldVertical size={14} />,
                  items: [true, false].map((on) => ({
                    key: String(on),
                    label: t(on ? 'extras.flattenOn' : 'extras.flattenOff'),
                    selected: tg.flatten === on,
                    onSelect: () =>
                      void changeTarget(
                        extra,
                        tg,
                        { flatten: on },
                        t('extras.toast.flattenChanged', { flatten: String(on) }),
                      ),
                  })),
                },
              ]),
          // The last target can't go: an extra needs somewhere to sync to
          {
            key: 'edit',
            label: t('extras.editTarget'),
            icon: <Pencil size={14} />,
            onSelect: () => setEditing({ extra, target: tg }),
          },
          ...(extra.targets.length > 1
            ? [
                {
                  key: 'remove',
                  label: t('extras.removeTarget'),
                  icon: <Trash2 size={14} />,
                  danger: true,
                  onSelect: () => setRemoveTarget({ extra, path: tg.path }),
                },
              ]
            : []),
        ];

  return (
    <>
      <div className="ss-list">
        {extras.map((extra) => (
          <div key={extra.name} className="contents">
            <div className="ss-gh !min-h-12">
              <span className="ss-cat sm extra">
                {extra.file ? <FileText size={14} /> : <FolderPlus size={14} />}
              </span>
              {/* One line, truncated only when the actions would not fit: the source beside it
                  takes just the room left over, so it gives way first. */}
              <span className="min-w-0 truncate font-mono font-semibold">
                {onProjectPage ? bareExtraName(extra) : extra.name}
              </span>
              {extra.project && !onProjectPage && (
                <ProjectTag name={extra.project} projects={projects} />
              )}
              {extra.file && !extra.source_exists && (
                <span className="ss-tag bad shrink-0">{t('extras.sourceFileMissing')}</span>
              )}
              <span className="flex min-w-0 flex-1 items-center gap-2.5 overflow-hidden">
                {extra.file ? (
                  <>
                    <span
                      className="min-w-0 truncate font-mono text-ink-3"
                      title={joinFile(extra.source_dir, extra.file)}
                    >
                      {joinFile(shortenHome(extra.source_dir), '')}
                      <span className="font-semibold text-ink">{extra.file}</span>
                    </span>
                    <span className="max-w-full shrink-0 truncate text-ink-3">
                      · {t('extras.singleFile')}
                    </span>
                  </>
                ) : (
                  <>
                    <span
                      className="min-w-0 truncate font-mono text-ink-3"
                      title={extra.source_dir}
                    >
                      {shortenHome(extra.source_dir)}
                    </span>
                    <span className="max-w-full shrink-0 truncate text-ink-3">
                      · {t(plural('extras.files', extra.file_count), { count: extra.file_count })}
                    </span>
                  </>
                )}
              </span>
              <button
                type="button"
                className="ss-ib"
                aria-label={t('extras.moreActions', { name: extra.name })}
                onClick={(e) => openMenu(e, extraMenu(extra))}
              >
                <Ellipsis size={16} />
              </button>
            </div>
            {extra.targets.map((tg) => {
              const status = STATUS[tg.status];
              const dest = extra.file ? joinFile(tg.path, tg.as || extra.file) : tg.path;
              return (
                <div key={tg.path} className="ss-r !min-h-[46px]">
                  <TargetMark path={tg.path} known={known} />
                  <span className="min-w-0 flex-1 truncate font-mono text-[13px]" title={dest}>
                    {onProjectPage ? (
                      <>
                        <span className="text-ink-3">{extra.project}/</span>
                        {[underProject(relPathOf(tg)), extra.file && (tg.as || extra.file)]
                          .filter(Boolean)
                          .join('/')}
                      </>
                    ) : (
                      shortenHome(dest)
                    )}
                  </span>
                  <TargetTags target={tg} total={extra.file_count} />
                  <span className="w-[120px] shrink-0">
                    <span className={`ss-st ${status?.tone ?? ''}`}>
                      {status ? t(status.labelKey) : tg.status}
                    </span>
                  </span>
                  {extra.project && !onProjectPage ? (
                    <span className="w-7 shrink-0" />
                  ) : (
                    <button
                      type="button"
                      className="ss-ib"
                      aria-label={t('extras.targetActions', { path: tg.path })}
                      onClick={(e) => openMenu(e, targetMenu(extra, tg))}
                    >
                      <Ellipsis size={16} />
                    </button>
                  )}
                </div>
              );
            })}
            {extra.project && !onProjectPage ? null : addingTo === extra.name ? (
              <AddTargetRow
                onAdd={(d) => addTarget(extra, d)}
                onCancel={() => setAddingTo(null)}
                extensions={extensions}
                known={known}
                file={extra.file}
                project={extra.project}
              />
            ) : (
              <div className="ss-r !min-h-10">
                <button
                  type="button"
                  className="flex items-center gap-[7px] text-[13px] text-ink-2 hover:text-ink"
                  onClick={() => setAddingTo(extra.name)}
                >
                  <Plus size={14} />
                  {t('extras.addTarget')}
                </button>
              </div>
            )}
          </div>
        ))}
      </div>
      {editing &&
        (editing.target ? (
          <EditTargetDialog
            extra={editing.extra}
            target={editing.target}
            extensions={extensions}
            markFor={(path) => <TargetMark path={path} known={known} />}
            onClose={() => setEditing(null)}
            onSaved={closeEdit}
          />
        ) : (
          <EditExtraDialog
            extra={editing.extra}
            sharedDir={sharedDir}
            onClose={() => setEditing(null)}
            onSaved={closeEdit}
          />
        ))}
      <SkillContextMenu
        open={!!menu}
        anchorPoint={menu ?? undefined}
        items={menu?.items ?? []}
        onClose={() => setMenu(null)}
      />
      <ConfirmDialog
        open={removeExtra !== null && !removeExtra.project}
        title={t('extras.removeConfirm.title')}
        message={t('extras.removeConfirm.message', { name: removeExtra?.name ?? '' })}
        confirmText={t('extras.removeConfirm.confirmText')}
        variant="danger"
        onConfirm={async () => {
          const extra = removeExtra!;
          setRemoveExtra(null);
          try {
            await api.deleteExtra(extra.name);
            toast(t('extras.toast.removed', { name: extra.name }), 'success');
            changed(extra);
          } catch (err) {
            toast((err as Error).message, 'error');
          }
        }}
        onCancel={() => setRemoveExtra(null)}
      />
      {removeExtra?.project && (
        <RemoveProjectExtraDialog
          extra={removeExtra}
          loading={removing}
          onCancel={() => setRemoveExtra(null)}
          onConfirm={async (prune) => {
            const extra = removeExtra;
            setRemoving(true);
            try {
              await api.deleteExtra(extra.name, prune);
              toast(t('extras.toast.removed', { name: extra.name }), 'success');
              setRemoveExtra(null);
            } catch (err) {
              toast((err as Error).message, 'error');
            } finally {
              setRemoving(false);
            }
            changed(extra);
          }}
        />
      )}
      <ConfirmDialog
        open={removeTarget !== null}
        title={t('extras.removeTargetConfirm.title')}
        message={t('extras.removeTargetConfirm.message', { path: removeTarget?.path ?? '' })}
        confirmText={t('extras.removeConfirm.confirmText')}
        variant="danger"
        onConfirm={async () => {
          const target = removeTarget!;
          setRemoveTarget(null);
          try {
            await api.removeExtraTarget(target.extra.name, target.path);
            toast(t('extras.toast.targetRemoved', { path: target.path }), 'success');
            changed(target.extra);
          } catch (err) {
            toast((err as Error).message, 'error');
          }
        }}
        onCancel={() => setRemoveTarget(null)}
      />
    </>
  );
}
