import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useMemo, useRef, useState } from 'react';
import { AlertTriangle, ChevronRight, Info } from 'lucide-react';
import { api, ApiError } from '../../api/client';
import type { FileBackup, FileCleanupRequest } from '../../api/client';
import Button from '../Button';
import ConfirmDialog from '../ConfirmDialog';
import Reveal from '../Reveal';
import Spinner from '../Spinner';
import { useToast } from '../Toast';
import { formatDateTime, formatSize, plural, useI18n } from '../../i18n';
import { useAppContext } from '../../context/AppContext';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import {
  cleanupByFile,
  dateSpan,
  exactSize,
  fileBackupErrorMessage,
  fileLabel,
  handoffPlace,
} from './backupView';

/** Rows drawn at once: a cleanup can hold thousands. */
const STEP = 50;

/** Shows which file backups would go, then removes exactly those. */
export default function FileCleanupDialog({
  request,
  files,
  stays = [],
  note,
  onClose,
  focusNext,
}: {
  request: FileCleanupRequest;
  files: FileBackup[];
  /** What is left of the one file this is about: the file itself, its copy from before attaching. */
  stays?: ('file' | 'origin')[];
  /** What the reader has to know first, such as that this is the last copy. */
  note?: string;
  onClose: () => void;
  focusNext: () => HTMLElement | null;
}) {
  const { t, locale } = useI18n();
  const { isProjectMode } = useAppContext();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  // Read once: the list must not change under the pointer.
  const preview = useQuery({
    queryKey: queryKeys.fileCleanup(request),
    queryFn: ({ signal }) => api.cleanupFileBackups(request, signal),
    gcTime: 0,
    staleTime: Infinity,
    retry: false,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  });
  const run = useMutation({
    mutationFn: (token: string) => api.cleanupFileBackups({ ...request, token }),
    onSuccess: async (done) => {
      toast(
        t(plural('backup.files.cleanup.done', done.items.length), {
          count: done.items.length,
          size: formatSize(done.bytes, locale),
        }),
        'success',
      );
      // The rows go first, so the focus is not given to one that is about to.
      await invalidate(queryClient, 'fileBackupsChanged');
      onClose();
    },
    onError: () => {
      // Some may be gone before one could not be removed, or others came: show what is
      // there now, and wait for a new answer.
      void invalidate(queryClient, 'fileBackupsChanged');
      void preview.refetch();
    },
  });

  const [open, setOpen] = useState<string | null>(null);
  const [limit, setLimit] = useState(STEP);
  const list = useRef<HTMLDivElement>(null);

  const { action } = request;
  const title = t(`backup.files.cleanup.${action}.title`, {
    path: 'path' in request ? fileLabel(request.path) : '',
  });
  const one = 'path' in request;
  const says = [
    (!one || stays.includes('file')) && t(`backup.files.cleanup.${action}.subtitle`),
    // Which files have one is not in the preview of many.
    (action === 'missing' || stays.includes('origin')) &&
      t('backup.files.cleanup.originStays', { origin: t('backup.files.kind.origin') }),
  ].filter((line) => typeof line === 'string');
  const plan = preview.isFetching || preview.error ? undefined : preview.data;
  // Opening a row or drawing more must not group and sort thousands again.
  const rows = useMemo(() => cleanupByFile(plan?.items ?? []), [plan]);
  const byPath = useMemo(() => new Map(files.map((f) => [f.path, f])), [files]);
  const failed = changed(run.error) ? null : run.error;
  // One failure is enough to read, and the one of the deletion says how far it came.
  const error = failed ?? preview.error;

  const nothing = !!plan && rows.length === 0;
  const total = (bytes: number) =>
    bytes < 1024
      ? formatSize(bytes, locale)
      : `${formatSize(bytes, locale)} (${exactSize(bytes, locale)})`;

  return (
    <ConfirmDialog
      open
      wide
      variant="danger"
      title={title}
      titleClassName="[overflow-wrap:anywhere]"
      subtitle={
        says.length > 0
          ? says.map((line) => (
              <span key={line} className="block">
                {line}
              </span>
            ))
          : null
      }
      confirmText={t('backup.files.cleanup.confirm')}
      cancelText={nothing ? t('common.close') : undefined}
      hideConfirm={nothing}
      loading={run.isPending}
      disabled={!plan}
      onConfirm={() => plan && run.mutate(plan.token)}
      onCancel={onClose}
      focusNext={focusNext}
      message={
        <>
          {changed(run.error) && (
            <div className="ss-note warn" role="alert">
              <Info size={15} />
              <span className="flex-1">{t('backup.files.error.file_backup_changed')}</span>
            </div>
          )}
          {error && (
            <div className="ss-note bad" role="alert">
              <span className="flex-1 [overflow-wrap:anywhere]">
                {fileBackupErrorMessage(error, t)}
              </span>
            </div>
          )}
          {preview.error && !preview.isFetching ? null : !plan ? (
            <Spinner className="self-center" />
          ) : rows.length === 0 ? (
            <p className="text-[13px] text-ink-2">{t('backup.files.cleanup.nothing')}</p>
          ) : (
            <>
              {note && (
                <div className="ss-note warn">
                  <AlertTriangle size={15} />
                  <span className="flex-1">{note}</span>
                </div>
              )}
              <div
                ref={list}
                className="ss-list max-h-[320px] !overflow-y-auto !shadow-none"
                role="list"
                // What does not fit is scrolled with the keyboard too.
                tabIndex={rows.length > 5 || open ? 0 : undefined}
                aria-label={t('backup.files.cleanup.list')}
              >
                {rows.slice(0, limit).map((r) => (
                  <FileRow
                    key={r.path}
                    row={r}
                    place={handoffPlace(byPath.get(r.path) ?? { path: r.path }, t, isProjectMode)}
                    open={open === r.path}
                    onToggle={() => setOpen(open === r.path ? null : r.path)}
                  />
                ))}
                <More
                  shown={limit}
                  total={rows.length}
                  onMore={() => {
                    setLimit(limit + STEP);
                    if (limit + STEP >= rows.length) list.current?.focus();
                  }}
                />
              </div>
              <p className="text-[13px] text-ink-2">
                {t(plural('backup.files.cleanup.total', plan.items.length), {
                  count: plan.items.length,
                  size: total(plan.bytes),
                })}
              </p>
            </>
          )}
        </>
      }
    />
  );
}

const changed = (e: unknown) => e instanceof ApiError && e.code === 'file_backup_changed';

/** One file and what goes from it; opened, each version by its own ID. */
function FileRow({
  row,
  place,
  open,
  onToggle,
}: {
  row: ReturnType<typeof cleanupByFile>[number];
  place: string;
  open: boolean;
  onToggle: () => void;
}) {
  const { t, locale } = useI18n();
  const [limit, setLimit] = useState(STEP);
  const list = useRef<HTMLUListElement>(null);
  const { path, versions } = row;
  return (
    <div role="listitem">
      <button
        type="button"
        className="ss-r link w-full text-start"
        aria-expanded={open}
        onClick={onToggle}
      >
        <ChevronRight
          size={15}
          className={`shrink-0 text-ink-3 transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${open ? 'rotate-90' : 'rtl:rotate-180'}`}
        />
        <span className="flex min-w-0 flex-1 flex-col gap-px">
          <span
            className="font-mono text-[13px] font-semibold [overflow-wrap:anywhere]"
            title={path}
          >
            <bdi dir="ltr">{fileLabel(path)}</bdi>
          </span>
          <span className="text-xs text-ink-3">
            {[
              place,
              t(plural('backup.footer.count', versions.length), { count: versions.length }),
              dateSpan(row.oldest, row.newest, locale),
            ]
              .filter(Boolean)
              .join(' · ')}
          </span>
        </span>
        <span className="shrink-0 font-mono text-[13px] text-ink-2">
          {formatSize(row.bytes, locale)}
        </span>
      </button>
      <Reveal open={open} still className="ss-rv">
        {open && (
          <div className="ss-r fold !block !py-2 !ps-4 sm:!ps-[43px]">
            <ul ref={list} tabIndex={-1} className="outline-none">
              {versions.slice(0, limit).map((v) => (
                <li key={v.id} className="flex items-baseline gap-3 py-1 text-xs text-ink-3">
                  <span className="flex min-w-0 flex-1 flex-wrap items-baseline gap-x-3">
                    <span className="text-[13px] text-ink-2">
                      {formatDateTime(v.time, locale, { dateStyle: 'medium', timeStyle: 'medium' })}
                    </span>
                    <bdi dir="ltr" className="font-mono [overflow-wrap:anywhere]">
                      {v.id}
                    </bdi>
                  </span>
                  <span className="shrink-0 font-mono">{exactSize(v.size, locale)}</span>
                </li>
              ))}
            </ul>
            <More
              shown={limit}
              total={versions.length}
              onMore={() => {
                setLimit(limit + STEP);
                // The button goes with the last rows, and must not take the focus along.
                if (limit + STEP >= versions.length) list.current?.focus();
              }}
            />
          </div>
        )}
      </Reveal>
    </div>
  );
}

function More({ shown, total, onMore }: { shown: number; total: number; onMore: () => void }) {
  const { t } = useI18n();
  if (shown >= total) return null;
  return (
    <div className="flex items-center justify-between gap-3 px-4 py-2 text-xs text-ink-3">
      {t('resources.shown', { shown, total })}
      <Button variant="ghost" size="sm" onClick={onMore}>
        {t('resources.showMore')}
      </Button>
    </div>
  );
}
