import { useQuery } from '@tanstack/react-query';
import { FileText, TriangleAlert } from 'lucide-react';
import { useId, useState } from 'react';
import { api } from '../../api/client';
import type { MemoryNote } from '../../api/memory';
import { formatDateTime, plural, useI18n, useT } from '../../i18n';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import SegmentedControl from '../SegmentedControl';
import Spinner from '../Spinner';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import { findingText } from './findingText';
import { recapGroups, recapKinds } from './memoryView';

const PERIODS = ['7', '30', '90'] as const;

/** Which notes changed lately, and what the check says about them now. It reads only. */
export default function RecapDialog({
  notes,
  onOpen,
  onChecks,
  onClose,
}: {
  notes: MemoryNote[];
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
  const many = (data?.changes.length ?? 0) > 5;
  const kinds = recapKinds(data?.counts ?? {});
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      maxWidth={many ? '2xl' : 'xl'}
      ariaLabel={t('memory.recap')}
    >
      <DialogHeader title={t('memory.recap')} onClose={onClose} />
      <div className="db !gap-4">
        <div className="flex flex-wrap items-center gap-3">
          <span id={periodId} className="text-[13px] text-ink-2">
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
        </div>
        {error ? (
          <div className="ss-note bad">{instructionsErrorMessage(error, t)}</div>
        ) : !data ? (
          <div className="grid min-h-[160px] place-items-center">
            <Spinner />
          </div>
        ) : (
          <>
            <p className="text-[13px] text-ink-2 [overflow-wrap:anywhere]">
              {data.mode === 'file_times'
                ? t('memory.recap.fileTimes')
                : data.baseline
                  ? t('memory.recap.git', {
                      commit: data.baseline.slice(0, 7),
                      date: formatDateTime(data.baseline_date ?? '', locale),
                    })
                  : t('memory.recap.gitStart')}
            </p>
            {data.changes.length === 0 ? (
              <p role="status" className="text-[13.5px] text-ink-3">
                {t('memory.recap.empty')}
              </p>
            ) : (
              <>
                <div className="flex flex-wrap gap-2">
                  {kinds.map(([kind, count]) => (
                    <span key={kind} className="ss-tag">
                      {t(`memory.recap.kind.${kind}`, undefined, kind)} {count}
                    </span>
                  ))}
                </div>
                <div
                  className={`ss-list !overflow-y-auto ${many ? 'max-h-[min(44dvh,26rem)] min-h-32 !shrink [&>.ss-r]:min-h-10' : ''}`}
                >
                  {data.changes.map((change) => {
                    const row = (
                      <>
                        {many && (
                          <FileText size={15} aria-hidden="true" className="shrink-0 text-ink-3" />
                        )}
                        <span className="min-w-0 flex-1 font-mono text-[12.5px] [overflow-wrap:anywhere]">
                          <bdi>{change.path}</bdi>
                        </span>
                        <span className="max-w-[40%] shrink-0 text-end text-[12px] text-ink-3 tabular-nums [overflow-wrap:anywhere]">
                          {change.modified_at
                            ? formatDateTime(change.modified_at, locale)
                            : t(`memory.recap.kind.${change.kind}`, undefined, change.kind)}
                        </span>
                      </>
                    );
                    // A removed note has nothing to open.
                    return there.has(change.path) ? (
                      <button
                        key={change.path}
                        type="button"
                        className="ss-r link w-full text-start"
                        onClick={() => onOpen(change.path)}
                      >
                        {row}
                      </button>
                    ) : (
                      <div key={change.path} className="ss-r">
                        {row}
                      </div>
                    );
                  })}
                </div>
              </>
            )}
            {data.limitations
              .filter(({ code }) => code !== 'file_times')
              .map(({ code, paths = [] }) => (
                <div key={code} className="ss-note inf">
                  <span className="min-w-0 [overflow-wrap:anywhere]">
                    {t(`memory.recap.limit.${code}`, undefined, code)}
                    {paths.length > 0 && (
                      <>
                        {' '}
                        <bdi className="font-mono text-[12px]">{paths.join(', ')}</bdi>
                      </>
                    )}
                  </span>
                </div>
              ))}
            {groups.length > 0 && (
              <div className="flex flex-col gap-2">
                <h3 className="flex items-center gap-2 text-[13px] font-semibold">
                  <TriangleAlert size={15} aria-hidden="true" className="shrink-0 text-warn" />
                  {t('memory.recap.suggestions')}
                </h3>
                <ul className="flex flex-col gap-1.5 text-[13px] text-ink-2">
                  {groups.map(({ code, findings }) => (
                    <li key={code} className="flex items-center justify-between gap-3">
                      <span className="min-w-0 [overflow-wrap:anywhere]">
                        {findingText(findings[0], notes, t).title}
                      </span>
                      {findings.length > 1 && (
                        <span className="ss-tag warn shrink-0 tabular-nums">{findings.length}</span>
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
            )}
          </>
        )}
      </div>
      <div className="df">
        {groups.length > 0 && (
          <Button variant="ghost" onClick={onChecks}>
            {t('memory.check.title')}
          </Button>
        )}
        <span className="flex-1" />
        <Button variant="primary" onClick={onClose}>
          {t('common.close')}
        </Button>
      </div>
    </DialogShell>
  );
}
