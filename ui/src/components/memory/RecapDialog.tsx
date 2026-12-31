import { useQuery, useQueryClient } from '@tanstack/react-query';
import { FileText, TriangleAlert } from 'lucide-react';
import { useId, useRef, useState } from 'react';
import { api } from '../../api/client';
import type { MemoryIndex, MemoryNote } from '../../api/memory';
import { formatDateTime, plural, useI18n, useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import ConfirmDialog from '../ConfirmDialog';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import SegmentedControl from '../SegmentedControl';
import Spinner from '../Spinner';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import { findingText } from './findingText';
import { logFiles, memoryErrorMessage, recapGroups, recapKinds } from './memoryView';

const PERIODS = ['7', '30', '90'] as const;

/** Which notes changed lately, and what the check says about them now. It reads only, unless the change
 *  log is turned on here. */
export default function RecapDialog({
  notes,
  index,
  onOpen,
  onChecks,
  onClose,
}: {
  notes: MemoryNote[];
  /** Left out until the folder is set up, when there is nothing to turn on. */
  index?: MemoryIndex;
  onOpen: (path: string) => void;
  onChecks: () => void;
  onClose: () => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const periodId = useId();
  const [days, setDays] = useState<(typeof PERIODS)[number]>('7');
  const { data, error } = useQuery({
    queryKey: queryKeys.memory.recap(Number(days)),
    queryFn: ({ signal }) => api.recapMemory(Number(days), signal),
    staleTime: staleTimes.extras,
  });
  const there = new Set(notes.map((note) => note.path));
  const { groups, hidden } = recapGroups(data?.suggestions ?? []);
  const kinds = recapKinds(data?.counts ?? {});
  // How the period was read and what that leaves out, in one quiet place under the list.
  const limits = data?.limitations.filter(({ code }) => code !== data.mode) ?? [];
  const queryClient = useQueryClient();
  const [asking, setAsking] = useState(false);
  const [starting, setStarting] = useState(false);
  const [refused, setRefused] = useState('');
  const logLine = useRef<HTMLParagraphElement>(null);
  const files = logFiles(index, notes);
  const startLog = async () => {
    setStarting(true);
    setRefused('');
    try {
      await api.initMemory(true);
      await invalidate(queryClient, 'memoryNotesChanged');
    } catch (err) {
      setRefused(memoryErrorMessage(err, t));
    } finally {
      setStarting(false);
      setAsking(false);
    }
  };
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      maxWidth="2xl"
      ariaLabel={t('memory.recap')}
      className="ss-mem"
    >
      <DialogHeader title={t('memory.recap')} onClose={onClose} />
      <div className="db !gap-3.5">
        <div className="flex min-h-[34px] flex-wrap items-center gap-x-3 gap-y-2">
          <span id={periodId} className="text-[12.5px] font-medium text-ink-2">
            {t('memory.recap.period')}
          </span>
          <SegmentedControl
            labelledBy={periodId}
            value={days}
            onChange={setDays}
            options={PERIODS.map((value) => ({
              value,
              label: t('memory.recap.days', { count: value }),
            }))}
          />
          {data && (
            <div className="ms-auto flex flex-wrap gap-1.5">
              <span className="ss-tag inf">{t(`memory.recap.source.${data.mode}`)}</span>
              {kinds.map(([kind, count]) => (
                <span key={kind} className="ss-tag tabular-nums">
                  {t(`memory.recap.kind.${kind}`, undefined, kind)} {count}
                </span>
              ))}
            </div>
          )}
        </div>
        {error ? (
          <div className="ss-note bad">{instructionsErrorMessage(error, t)}</div>
        ) : !data ? (
          <div className="grid min-h-[200px] place-items-center">
            <Spinner />
          </div>
        ) : (
          <>
            {data.changes.length === 0 ? (
              <p
                role="status"
                className="ss-list grid min-h-[88px] place-items-center px-4 text-center text-[13px] text-ink-3 !shadow-none"
              >
                {t('memory.recap.empty')}
              </p>
            ) : (
              <div className="ss-list max-h-[min(38dvh,20rem)] !overflow-y-auto !shadow-none [&>.ss-r]:min-h-10">
                {data.changes.map((change, at) => {
                  const kind = t(`memory.recap.kind.${change.kind}`, undefined, change.kind);
                  const row = (
                    <>
                      <FileText size={15} aria-hidden="true" className="shrink-0 text-ink-3" />
                      <span className="min-w-0 flex-1 font-mono text-[12.5px] [overflow-wrap:anywhere]">
                        <bdi>{change.path}</bdi>
                        {change.from && (
                          <span className="block font-sans text-[12px] text-ink-3">
                            {t('memory.recap.from', { path: change.from })}
                          </span>
                        )}
                        {(change.events?.length ?? 0) > 1 && (
                          <span className="block font-sans text-[12px] text-ink-3 tabular-nums">
                            {change.events
                              ?.map(
                                (event) =>
                                  `${event.date.slice(5)} ${t(`memory.recap.kind.${event.kind}`, undefined, event.kind)}`,
                              )
                              .join(' · ')}
                          </span>
                        )}
                      </span>
                      {/* File times say only "modified", which the count above already does. */}
                      {(data.mode !== 'file_times' || !change.modified_at) && (
                        <span className="shrink-0 text-[12px] text-ink-2">{kind}</span>
                      )}
                      {change.modified_at && (
                        <span className="max-w-[45%] shrink-0 text-end text-[12px] text-ink-3 tabular-nums [overflow-wrap:anywhere]">
                          {formatDateTime(change.modified_at, locale)}
                        </span>
                      )}
                    </>
                  );
                  // A removed note has nothing to open, even if another one took its path.
                  return there.has(change.path) && change.kind !== 'removed' ? (
                    <button
                      key={at}
                      type="button"
                      className="ss-r link w-full text-start"
                      onClick={() => onOpen(change.path)}
                    >
                      {row}
                    </button>
                  ) : (
                    <div key={at} className="ss-r">
                      {row}
                    </div>
                  );
                })}
              </div>
            )}
            {groups.length > 0 && (
              <div className="ss-note warn !items-start">
                <TriangleAlert size={15} aria-hidden="true" className="mt-0.5 shrink-0 text-warn" />
                <div className="flex min-w-0 flex-1 flex-col gap-1.5">
                  <h3 className="text-[13px] font-semibold">{t('memory.recap.suggestions')}</h3>
                  <ul className="flex flex-col gap-1 text-[13px] text-ink-2">
                    {groups.map(({ code, findings }) => (
                      <li key={code} className="flex items-baseline gap-2">
                        <span className="min-w-0 [overflow-wrap:anywhere]">
                          {/* Several sources may be unchecked for different reasons: no one title fits. */}
                          {code === 'source_missing' && findings.length > 1
                            ? t('memory.fix.source_missing.group')
                            : findingText(findings[0], notes, t).title}
                        </span>
                        {findings.length > 1 && (
                          <span className="shrink-0 text-[12px] text-ink-3 tabular-nums">
                            ×{findings.length}
                          </span>
                        )}
                      </li>
                    ))}
                  </ul>
                  {hidden > 0 && (
                    <span className="text-[12px] text-ink-3">
                      {t(plural('memory.check.left', hidden), { count: hidden })}
                    </span>
                  )}
                </div>
                <Button variant="secondary" size="sm" className="shrink-0" onClick={onChecks}>
                  {t('memory.check.title')}
                </Button>
              </div>
            )}
            <div className="flex flex-col gap-1 pt-3 text-[12px] leading-[1.6] text-ink-3 [border-top:var(--sep)] [overflow-wrap:anywhere]">
              <p>
                {data.mode === 'file_times'
                  ? t('memory.recap.fileTimes')
                  : data.mode === 'log'
                    ? t('memory.recap.log')
                    : data.baseline
                      ? t('memory.recap.git', {
                          commit: data.baseline.slice(0, 7),
                          date: formatDateTime(data.baseline_date ?? '', locale),
                        })
                      : t('memory.recap.gitStart')}
              </p>
              {limits.map(({ code, paths = [] }) => (
                <p key={code}>
                  {t(`memory.recap.limit.${code}`, undefined, code)}
                  {paths.length > 0 && (
                    <>
                      {' '}
                      <bdi className="font-mono text-[11.5px]">{paths.join(', ')}</bdi>
                    </>
                  )}
                </p>
              ))}
              {index && (
                <div className="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1.5">
                  <p
                    ref={logLine}
                    tabIndex={-1}
                    role="status"
                    className="min-w-0 flex-1 basis-[240px] outline-none"
                  >
                    {refused ||
                      t(
                        index.log
                          ? 'memory.log.on'
                          : index.conflict
                            ? 'memory.log.conflict'
                            : 'memory.log.off',
                      )}
                  </p>
                  {!index.log && (
                    <Button
                      variant="secondary"
                      size="sm"
                      className="shrink-0"
                      disabled={!!index.conflict}
                      onClick={() => setAsking(true)}
                    >
                      {t('memory.log.start')}
                    </Button>
                  )}
                </div>
              )}
            </div>
          </>
        )}
      </div>
      <div className="df">
        <Button variant="secondary" onClick={onClose}>
          {t('common.close')}
        </Button>
      </div>
      <ConfirmDialog
        open={asking}
        title={t('memory.log.start')}
        message={
          <>
            <p>{t('memory.log.what')}</p>
            <p>
              {files.creates.length > 0 &&
                `${t('memory.log.creates', { files: files.creates.join(', ') })} `}
              {t('memory.log.adds', { index: files.index })}
            </p>
          </>
        }
        confirmText={t('memory.log.start')}
        loading={starting}
        onCancel={() => setAsking(false)}
        onConfirm={() => void startLog()}
        focusNext={() => logLine.current}
      />
    </DialogShell>
  );
}
