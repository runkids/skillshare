import { useRef, useState } from 'react';
import type { ComponentProps } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { FileText, FileX, Trash2 } from 'lucide-react';
import { api } from '../../api/client';
import type {
  FileBackup,
  FileBackupRetention,
  FileBackupVersion,
  FileBackupVersions,
  FileCleanupRequest,
} from '../../api/client';
import AgentTile from '../AgentTile';
import Button from '../Button';
import EmptyState from '../EmptyState';
import { PageSkeleton } from '../Skeleton';
import Spinner from '../Spinner';
import { useToast } from '../Toast';
import { formatDateTime, formatNumber, formatSize, useI18n, plural } from '../../i18n';
import { useAppContext } from '../../context/AppContext';
import { shortenHome } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import {
  fileBackupErrorMessage,
  fileLabel,
  fileRetentionSummary,
  handoffPlace,
  kindTone,
  reasonKey,
} from './backupView';
import FileCleanupDialog from './FileCleanupDialog';
import FileRestoreDialog from './FileRestoreDialog';
import RetentionPopover from './RetentionPopover';
import { invalidate } from '../../lib/queryEvents';

function comparablePath(path: string) {
  // Preserve literal backslashes in POSIX names while accepting Windows history links.
  return /^[A-Za-z]:[\\/]|^\\\\/.test(path) ? path.replace(/\\/g, '/') : path;
}

type Cleanup = Pick<ComponentProps<typeof FileCleanupDialog>, 'request' | 'note' | 'stays'>;

/** Earlier versions of single files skillshare rewrote: files on the left, one file's versions on the right. */
export default function FileBackups() {
  const { t } = useI18n();
  const { isProjectMode } = useAppContext();
  const { data, isPending, error } = useQuery({
    queryKey: queryKeys.fileBackups.all,
    queryFn: () => api.listFileBackups(),
  });
  const [picked, setPicked] = useState<string | null>(null);
  const [params] = useSearchParams();
  const [cleanup, setCleanup] = useState<Cleanup | null>(null);
  const rootRef = useRef<HTMLDivElement>(null);

  const files = data?.files ?? [];
  const asked = picked ?? params.get('path');
  const found =
    asked === null
      ? undefined
      : files.find((f) => comparablePath(f.path) === comparablePath(asked));
  // A file that was here and lost its last backup gives way to the next one. A link to one that
  // never had any says so.
  const [seen, setSeen] = useState<string | null>(null);
  if (found && seen !== asked) setSeen(asked);
  const selected = found ?? (asked === seen ? files[0] : undefined);
  const startCleanup = (next: Cleanup) => {
    // Removing backups can change the order: the file that is open stays open.
    if (selected) setPicked(selected.path);
    setCleanup(next);
  };

  return (
    <div ref={rootRef} className="flex flex-col gap-4">
      <Tools
        hasFiles={files.length > 0}
        onCleanup={(action) =>
          startCleanup({
            request: { action },
            note: action === 'missing' ? t('backup.files.cleanup.missing.note') : undefined,
          })
        }
      />
      {isPending ? (
        <PageSkeleton />
      ) : error ? (
        <div className="ss-note bad">
          <span className="flex-1">{fileBackupErrorMessage(error, t)}</span>
        </div>
      ) : !selected ? (
        <EmptyState
          icon={FileText}
          title={t('backup.files.empty.title')}
          description={t('backup.files.empty.description')}
        />
      ) : (
        <div className="@container">
          <div className="grid grid-cols-1 items-start gap-5 @2xl:grid-cols-[360px_minmax(0,1fr)]">
            <div className="ss-list" role="list" aria-label={t('backup.files.listLabel')}>
              {files.map((f) => (
                <button
                  key={f.path}
                  type="button"
                  role="listitem"
                  aria-current={f === selected}
                  className={`ss-r link w-full text-left ${f === selected ? 'sel' : ''}`}
                  onClick={() => setPicked(f.path)}
                >
                  <AgentTile target={f.target} iconSize={16} fallback={<FileText size={15} />} />
                  <span className="flex min-w-0 flex-1 flex-col gap-px">
                    <span
                      dir="ltr"
                      className="truncate font-mono text-[13px] font-semibold rtl:text-right"
                      title={f.path}
                    >
                      {fileLabel(f.path)}
                    </span>
                    <span className="truncate text-xs text-ink-3">{ownerLine(f)}</span>
                  </span>
                  <span className="ss-cnt">{f.versions}</span>
                </button>
              ))}
            </div>
            <Versions key={selected.path} file={selected} onCleanup={startCleanup} />
          </div>
        </div>
      )}
      {cleanup && (
        <FileCleanupDialog
          request={cleanup.request}
          note={cleanup.note}
          stays={cleanup.stays}
          files={files}
          onClose={() => setCleanup(null)}
          focusNext={() =>
            rootRef.current?.querySelector<HTMLElement>('[aria-current="true"]') ??
            document.querySelector<HTMLElement>('.ss-seg [aria-current="page"]')
          }
        />
      )}
    </div>
  );

  function ownerLine(f: FileBackup) {
    const shared = f.extra ? t('backup.files.owner.shared', { name: f.extra }) : '';
    if (f.source) return shared;
    const handoff = handoffPlace(f, t, isProjectMode);
    if (handoff) return handoff;
    return [f.target ?? t('backup.files.owner.other'), shared].filter(Boolean).join(' · ');
  }
}

/** Whether a version can bring text back. */
const hasText = (v: FileBackupVersion) => !v.none && !v.link_to;

/** The limits, and what removes backups of more than one file. */
function Tools({
  hasFiles,
  onCleanup,
}: {
  hasFiles: boolean;
  onCleanup: (action: 'prune' | 'missing') => void;
}) {
  const { t, locale } = useI18n();
  const { isProjectMode } = useAppContext();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const { data, error } = useQuery({
    queryKey: queryKeys.fileBackups.retention,
    queryFn: ({ signal }) => api.getFileBackupRetention(signal),
  });
  const save = useMutation({
    mutationFn: (limits: FileBackupRetention) => api.saveFileBackupRetention(limits),
    onSuccess: async () => {
      await invalidate(queryClient, 'fileBackupsChanged');
      toast(t('settings.toast.saved'), 'success');
    },
    onError: (e) => toast(fileBackupErrorMessage(e, t), 'error'),
  });

  const kinds = t('backup.files.retention.kinds', {
    history: t('backup.files.kind.history'),
    drift: t('backup.files.kind.drift'),
  });

  return (
    <div className="relative flex flex-wrap items-center gap-2">
      <span className="flex-1" />
      {error ? (
        <span className="text-[13px] text-bad">{fileBackupErrorMessage(error, t)}</span>
      ) : (
        data && (
          <RetentionPopover
            summary={fileRetentionSummary(t, data, locale)}
            title={t('backup.retention.title')}
            hint={
              <>
                {t('backup.files.retention.hint')}
                <span className="block">{kinds}</span>
              </>
            }
            applies={t('backup.files.retention.applies')}
            fields={[
              {
                key: 'keep',
                label: t('backup.files.retention.keep'),
                value: data.keep,
                choices: [5, 10, 20, 50, 0],
                text: (n) => formatNumber(n, locale),
              },
              {
                key: 'days',
                label: t('backup.retention.maxAge'),
                value: data.days,
                choices: [30, 90, 180, 365, 0],
                text: (n) => formatNumber(n, locale),
              },
              {
                key: 'max_mb',
                label: `${t('backup.files.retention.maxSize')} (MiB)`,
                value: data.max_mb,
                choices: [50, 100, 500, 1000, 0],
                text: (n) => formatNumber(n, locale),
              },
            ]}
            editable={!isProjectMode}
            readOnlyHint={data.keep > 0 && kinds}
            saving={save.isPending}
            onSave={(limits) => save.mutateAsync(limits)}
          />
        )
      )}
      {hasFiles && (
        <>
          <button type="button" className="ss-btn sm ghost" onClick={() => onCleanup('prune')}>
            <Trash2 size={14} />
            {t('backup.actions.cleanup')}
          </button>
          <button type="button" className="ss-btn sm ghost" onClick={() => onCleanup('missing')}>
            <FileX size={14} />
            {t('backup.files.cleanup.missing')}
          </button>
        </>
      )}
    </div>
  );
}

function Versions({
  file,
  onCleanup,
}: {
  file: FileBackup;
  onCleanup: (cleanup: Cleanup) => void;
}) {
  const { t, locale } = useI18n();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const { data, error } = useQuery({
    queryKey: queryKeys.fileBackups.versions(file.path),
    queryFn: () => api.getFileBackupVersions(file.path),
  });
  const [restoring, setRestoring] = useState<FileBackupVersion | null>(null);
  /** What to know before removing these. The other versions can be gone by the time the list of the
   *  dialog loads, so it always says that this may be the last one. */
  const cleanupOf = (
    request: FileCleanupRequest,
    { current, versions }: FileBackupVersions,
    removed: FileBackupVersion[],
  ): Cleanup => ({
    request,
    stays: [
      ...(current.exists ? (['file'] as const) : []),
      ...(request.action === 'purge' && versions.some((v) => v.kind === 'origin')
        ? (['origin'] as const)
        : []),
    ],
    note:
      current.exists || versions.some((v) => hasText(v) && !removed.includes(v))
        ? t('backup.files.cleanup.mayBeLast')
        : t('backup.files.cleanup.lastCopy'),
  });

  return (
    <div className="ss-list">
      <div className="ss-gh !min-h-[52px]">
        <span className="flex min-w-0 flex-1 flex-col gap-px">
          <span
            dir="ltr"
            className="truncate font-mono font-semibold rtl:text-right"
            title={file.path}
          >
            {fileLabel(file.path)}
          </span>
          <span className="text-xs text-ink-3">
            {t(plural('backup.files.versionsCount', data?.versions.length ?? file.versions), {
              count: data?.versions.length ?? file.versions,
            })}
          </span>
        </span>
        {file.extra && (
          <Link
            to={`/extras?tab=instructions&file=${encodeURIComponent(file.extra)}`}
            className="ss-btn sm ghost"
          >
            {t('backup.files.toShared')}
          </Link>
        )}
        {/* The state before attaching is not removed: taking the location off needs it. */}
        {data?.versions.some((v) => v.kind !== 'origin') && (
          <button
            type="button"
            className="ss-btn sm ghost !text-bad"
            onClick={() =>
              onCleanup(
                cleanupOf(
                  { action: 'purge', path: file.path },
                  data,
                  data.versions.filter((v) => v.kind !== 'origin'),
                ),
              )
            }
          >
            <Trash2 size={14} />
            {t('backup.actions.deleteAll')}
          </button>
        )}
      </div>
      {error ? (
        <div className="p-4">
          <div className="ss-note bad">
            <span className="flex-1">{fileBackupErrorMessage(error, t)}</span>
          </div>
        </div>
      ) : !data ? (
        <div className="flex justify-center p-6">
          <Spinner />
        </div>
      ) : (
        data.versions.map((v) => (
          <div key={v.id} className="ss-r flex-wrap !items-start gap-3 !py-3">
            <span className={`ss-st mt-[6px] ${kindTone[v.kind]}`} aria-hidden="true" />
            <span className="flex min-w-0 flex-1 basis-40 flex-col gap-1">
              <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
                <span className="text-[13px] font-semibold">
                  {formatDateTime(v.time, locale, { dateStyle: 'medium', timeStyle: 'short' })}
                </span>
                <span className={`ss-tag ${kindTone[v.kind]}`}>
                  {t(`backup.files.kind.${v.kind}`)}
                </span>
                {!v.none && !v.link_to && (
                  <span className="font-mono text-xs text-ink-3">{formatSize(v.size, locale)}</span>
                )}
              </span>
              {/* An old backup has no reason; its pill already says it all. */}
              {(v.kind !== 'history' || v.reason) && (
                <span className="text-[13px] text-ink-2">
                  {t(reasonKey(v), { dest: shortenHome(v.link_to ?? '') })}
                </span>
              )}
              {v.none ? (
                <span className="text-xs text-ink-3">{t('backup.files.noFile')}</span>
              ) : v.preview && v.preview !== '---' && !v.link_to ? (
                <span className="truncate font-mono text-xs text-ink-3">{v.preview}</span>
              ) : null}
            </span>
            <Button variant="secondary" size="sm" onClick={() => setRestoring(v)}>
              {t('backup.files.previewRestore')}
            </Button>
            {v.kind !== 'origin' && (
              <button
                type="button"
                className="ss-ib shrink-0"
                aria-label={t('backup.files.deleteOne', {
                  time: formatDateTime(v.time, locale, { dateStyle: 'medium', timeStyle: 'short' }),
                })}
                title={t('backup.actions.delete')}
                onClick={() =>
                  onCleanup(cleanupOf({ action: 'delete', path: file.path, id: v.id }, data, [v]))
                }
              >
                <Trash2 size={15} />
              </button>
            )}
          </div>
        ))
      )}
      {restoring && data && (
        <FileRestoreDialog
          path={file.path}
          current={data.current}
          version={restoring}
          onClose={() => setRestoring(null)}
          onDone={() => {
            setRestoring(null);
            toast(t('backup.files.toast.restored', { path: fileLabel(file.path) }), 'success');
            void invalidate(queryClient, 'managedFilesChanged');
          }}
        />
      )}
    </div>
  );
}
