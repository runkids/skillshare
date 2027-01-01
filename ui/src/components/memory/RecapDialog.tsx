import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { ChevronRight, FileText, TriangleAlert } from 'lucide-react';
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
import {
  findingKey,
  logFiles,
  memoryErrorMessage,
  recapGroups,
  recapKinds,
  recapLimits,
} from './memoryView';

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
  /** Opens the check, at one finding when a key names it. */
  onChecks: (finding?: string) => void;
  onClose: () => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const periodId = useId();
  const checksId = useId();
  const [days, setDays] = useState<(typeof PERIODS)[number]>('7');
  const { data, error } = useQuery({
    queryKey: queryKeys.memory.recap(Number(days)),
    queryFn: ({ signal }) => api.recapMemory(Number(days), signal),
    staleTime: staleTimes.extras,
    // Another period takes the place of this one once it is here, so the list does not blink.
    placeholderData: keepPreviousData,
  });
  const there = new Set(notes.map((note) => note.path));
  const { groups, hidden } = recapGroups(data?.suggestions ?? []);
  const found = groups.reduce((sum, group) => sum + group.findings.length, hidden);
  const kinds = recapKinds(data?.counts ?? {});
  // How the period was read and what that leaves out, in one quiet place under the list.
  const limits = data ? recapLimits(data) : [];
  const queryClient = useQueryClient();
  const [asking, setAsking] = useState(false);
  const [starting, setStarting] = useState(false);
  const [refused, setRefused] = useState('');
  const line = useRef<HTMLParagraphElement>(null);
  /** That the log is on is news only when it was turned on here. */
  const [wasOff] = useState(!!index && !index.log);
  const files = logFiles(index, notes);
  // A history that starts inside the period says so among the limits.
  const how =
    data?.mode === 'file_times'
      ? t('memory.recap.fileTimes')
      : data?.mode === 'log'
        ? t('memory.recap.log')
        : data?.baseline
          ? t('memory.recap.git', {
              commit: data.baseline.slice(0, 7),
              date: formatDateTime(data.baseline_date ?? '', locale),
            })
          : '';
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
              <section aria-labelledby={checksId} className="flex flex-col gap-2">
                <h3 id={checksId} className="text-[13px] font-semibold">
                  {t(plural('memory.check.count', found), { count: found })}
                </h3>
                <div className="ss-list !shadow-none">
                  {groups.map(({ code, findings }) => {
                    const { title, problem, reason } = findingText(findings[0], notes, t);
                    return (
                      <button
                        key={code}
                        type="button"
                        className="ss-r link w-full !gap-3 text-start"
                        onClick={() => onChecks(findingKey(findings[0]))}
                      >
                        <TriangleAlert size={15} aria-hidden className="shrink-0 text-warn" />
                        <span className="flex min-w-0 flex-1 flex-col gap-0.5 [overflow-wrap:anywhere] [text-spacing-trim:trim-start]">
                          <span className="text-[13px] font-medium">
                            {/* Several sources may be unchecked for different reasons: no one title fits. */}
                            {code === 'source_missing' && findings.length > 1
                              ? t('memory.fix.source_missing.group')
                              : title}
                            {findings.length > 1 && (
                              <span className="ms-2 text-[12px] font-normal text-ink-3 tabular-nums">
                                ×{findings.length}
                              </span>
                            )}
                          </span>
                          <span className="line-clamp-2 text-[12px] text-ink-3">
                            {/* That a note is not listed is all its title says: tell why it matters. */}
                            {code === 'unindexed' ? reason : problem}
                          </span>
                        </span>
                        <ChevronRight
                          size={15}
                          aria-hidden
                          className="shrink-0 text-ink-3 rtl:rotate-180"
                        />
                      </button>
                    );
                  })}
                  {hidden > 0 && (
                    <button
                      type="button"
                      className="ss-r link !min-h-10 w-full text-start text-[12.5px] text-ink-2"
                      onClick={() => onChecks()}
                    >
                      {t(plural('memory.check.left', hidden), { count: hidden })}
                    </button>
                  )}
                </div>
              </section>
            )}
            <div className="flex flex-col gap-1.5 text-[12px] leading-[1.6] text-ink-3 [overflow-wrap:anywhere]">
              {how && <p>{how}</p>}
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
              {index && (!index.log || wasOff) && (
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
                  <p
                    ref={line}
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
        focusNext={() => line.current}
      />
    </DialogShell>
  );
}
