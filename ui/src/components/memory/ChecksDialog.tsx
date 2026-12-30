import { useMemo, useState } from 'react';
import { CircleCheck, RefreshCw, TriangleAlert } from 'lucide-react';
import type { MemoryFinding, MemoryNote } from '../../api/memory';
import { plural, useT } from '../../i18n';
import Button from '../Button';
import EmptyState from '../EmptyState';
import { FilePane } from '../FileChange';
import OptionList from '../OptionList';
import Spinner from '../Spinner';
import SplitDialog from '../SplitDialog';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import { findingText } from './findingText';
import {
  archiveKept,
  findingKey,
  bundleUnlisted,
  groupFindings,
  mergeFindings,
} from './memoryView';
import type { NoteChange } from './noteFixes';
import { useMemoryChecks } from './useMemoryChecks';
import { useNoteFix } from './useNoteFix';
import { useSecondPress } from './useSecondPress';

const NONE: MemoryFinding[] = [];

/** Everything the check found, one at a time: why it matters on the left, the fix on the right. */
export default function ChecksDialog({
  notes,
  initial,
  onArchive,
  onOpen,
  onEdit,
  onOrganize,
  onClose,
}: {
  notes: MemoryNote[];
  initial?: string;
  onArchive: (note: MemoryNote) => void;
  onOpen: (path: string) => void;
  onEdit: (path: string) => void;
  onOrganize: () => void;
  onClose: () => void;
}) {
  const t = useT();
  const { data, error, isFetching, refetch } = useMemoryChecks();
  const findings = useMemo(() => bundleUnlisted(data ?? NONE), [data]);
  // The rows since the dialog opened. A fixed one stays among them, ticked.
  const [seen, setSeen] = useState(findings);
  const [rows, setRows] = useState(findings);
  if (findings !== seen) {
    setSeen(findings);
    setRows(mergeFindings(rows, findings));
  }
  const live = new Set(findings.map(findingKey));
  const list = groupFindings(rows).flatMap((group) => group.findings);
  const [picked, setPicked] = useState(initial ?? '');
  const current =
    list.find((f) => findingKey(f) === picked) ??
    list.find((f) => live.has(findingKey(f))) ??
    list[0];
  const key = current ? findingKey(current) : '';
  const open = live.has(key);
  /** The way back from each fix made here. */
  const [undo, setUndo] = useState<Record<string, NoteChange[]>>({});
  // The same button fixes the next finding once this one is done.
  const { moved, confirm } = useSecondPress();
  const work = useNoteFix(open ? current : undefined, notes);
  const { fix, fixes } = work;
  const text = current && findingText(current, notes, t);
  const left = list.filter((f) => live.has(findingKey(f))).length;
  // INDEX.md is also reported when it is missing.
  const there = current && notes.find((note) => note.path === current.path && !note.invalid);

  const apply = async () => {
    const back = await work.apply();
    if (!back) return;
    setUndo((prev) => ({ ...prev, [key]: back }));
    // On to the next open one. After the last, stay: its row says it is fixed.
    setPicked(left > 1 ? '' : key);
    moved();
  };
  const revert = async () => {
    if (await work.undo(undo[key]))
      setUndo((prev) => Object.fromEntries(Object.entries(prev).filter(([id]) => id !== key)));
  };
  const change = open ? fix?.changes[0] : undefined;
  const pane = change ? (
    <>
      {fix!.changes.map((item) => (
        <FilePane key={item.path} {...item} note={t('problem.after')} />
      ))}
    </>
  ) : (
    <div className="grid flex-1 place-items-center p-10 text-center text-[13px] text-ink-3">
      {open && work.loading ? (
        <Spinner />
      ) : open ? (
        t('memory.check.byHand')
      ) : (
        <span className="ss-st ok">{t('memory.check.fixed')}</span>
      )}
    </div>
  );
  return (
    <SplitDialog
      title={t('memory.check.title')}
      busy={work.busy}
      onClose={onClose}
      bodyClassName="md:h-[min(45vw,32rem)]"
      pane={current ? pane : undefined}
      footer={
        <>
          <span className="flex min-w-[140px] flex-1 flex-wrap items-center gap-1 text-[13px] text-ink-2">
            <span aria-live="polite">
              {left > 0
                ? t(plural('memory.check.left', left), { count: left })
                : list.length > 0 && t('memory.check.allDone')}
            </span>
            <Button variant="ghost" size="sm" loading={isFetching} onClick={() => void refetch()}>
              <RefreshCw size={14} />
              {t('memory.check.again')}
            </Button>
            <Button variant="ghost" size="sm" disabled={work.busy} onClick={onOrganize}>
              {t('memory.check.organize')}
            </Button>
          </span>
          {current && !open ? (
            <>
              {undo[key] && (
                <Button variant="ghost" loading={work.busy} onClick={() => void revert()}>
                  {t('memory.connect.undo')}
                </Button>
              )}
              <Button variant="primary" onClick={onClose}>
                {t('common.close')}
              </Button>
            </>
          ) : current ? (
            <>
              {current.code === 'review_due' && there && !archiveKept(there.path) && (
                <Button
                  variant="ghost"
                  disabled={work.busy || !work.ready || there.version !== current.review?.version}
                  onClick={() => onArchive(there)}
                >
                  {t('memory.archive.confirm')}
                </Button>
              )}
              {there && (
                <Button
                  variant={fix ? 'ghost' : 'primary'}
                  disabled={work.busy}
                  onClick={() => {
                    onClose();
                    onEdit(change?.path ?? current.path);
                  }}
                >
                  {t('problem.selfEdit')}
                </Button>
              )}
              {!there && notes.some((note) => note.path === current.path) && (
                <Button
                  variant="primary"
                  onClick={() => {
                    onClose();
                    onOpen(current.path);
                  }}
                >
                  {t('memory.check.open')}
                </Button>
              )}
              {fix && (
                <Button
                  variant="primary"
                  loading={work.busy}
                  disabled={!work.ready}
                  onClick={() => confirm(() => void apply())}
                >
                  {current.code === 'review_due' ? text?.action(fix) : t('memory.check.apply')}
                </Button>
              )}
            </>
          ) : (
            <Button variant="primary" onClick={onClose}>
              {t('common.close')}
            </Button>
          )}
        </>
      }
    >
      {error ? (
        <div className="ss-note bad">{instructionsErrorMessage(error, t)}</div>
      ) : list.length === 0 ? (
        <EmptyState icon={CircleCheck} title={t('memory.check.clear')} />
      ) : (
        <div
          className={`ss-list !shadow-none ${list.length > 5 ? 'max-h-[300px] !overflow-y-auto' : ''}`}
        >
          {list.map((f) => {
            const id = findingKey(f);
            const fixed = !live.has(id);
            return (
              <button
                key={id}
                type="button"
                aria-pressed={id === key}
                disabled={work.busy}
                className={`ss-r link !min-h-[56px] w-full text-start ${id === key ? 'sel' : ''}`}
                onClick={() => setPicked(id)}
              >
                {fixed ? (
                  <CircleCheck size={16} className="shrink-0 text-ok" />
                ) : (
                  <TriangleAlert size={16} className="shrink-0 text-warn" />
                )}
                <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span className="text-[13.5px] font-semibold [overflow-wrap:anywhere]">
                    {findingText(f, notes, t).title}
                  </span>
                  <span className="line-clamp-2 text-[12px] text-ink-3 [overflow-wrap:anywhere]">
                    {fixed
                      ? t('memory.check.fixed')
                      : f.path === 'INDEX.md'
                        ? f.path
                        : f.paths.join(t('instructions.shared.listSep'))}
                  </span>
                </span>
              </button>
            );
          })}
        </div>
      )}
      {open && text && (
        <>
          <div className="flex flex-col gap-1 text-[13px] leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
            <p>{text.problem}</p>
            <p>{text.reason}</p>
          </div>
          {work.error && (
            <div className="ss-note bad">{instructionsErrorMessage(work.error, t)}</div>
          )}
          {fixes.length > 1 && fix && (
            <OptionList
              value={fix.id}
              onChange={work.pick}
              disabled={work.busy}
              options={fixes.map((item) => ({ value: item.id, ...text.option(item) }))}
            />
          )}
        </>
      )}
    </SplitDialog>
  );
}
