import { useEffect, useMemo, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { CircleCheck, RefreshCw, TriangleAlert } from 'lucide-react';
import { api } from '../../api/client';
import { useSizeMotion } from '../../hooks/useSizeMotion';
import type { MemoryFinding, MemoryNote } from '../../api/memory';
import { plural, useT } from '../../i18n';
import Button from '../Button';
import EmptyState from '../EmptyState';
import { FilePane } from '../FileChange';
import OptionList from '../OptionList';
import Spinner from '../Spinner';
import SplitDialog from '../SplitDialog';
import { findingText } from './findingText';
import {
  findingKey,
  bundleUnlisted,
  HIDDEN_PATH,
  groupFindings,
  isSourceFinding,
  memoryErrorMessage,
  mergeFindings,
  watchLine,
} from './memoryView';
import type { EditReason } from './memoryView';
import type { NoteChange } from './noteFixes';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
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
  /** Opens the note to edit by hand, at the place the finding is about. */
  onEdit: (path: string, reason: EditReason) => void;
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
  const listBox = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const box = listBox.current;
    const on = box?.querySelector<HTMLElement>('[aria-pressed="true"]');
    if (!box || !on) return;
    // Only the list moves; scrollIntoView would take the page along. Layout sizes, not the ones on
    // screen: the dialog is still scaled while it comes in.
    const top = on.offsetTop;
    const bottom = top + on.offsetHeight;
    if (top < box.scrollTop) box.scrollTop = top;
    else if (bottom > box.scrollTop + box.clientHeight) box.scrollTop = bottom - box.clientHeight;
  }, [key, list.length]);
  /** The way back from each fix made here. */
  const [undo, setUndo] = useState<Record<string, NoteChange[]>>({});
  // The same button fixes the next finding once this one is done.
  const { moved, confirm } = useSecondPress();
  // A fix is shown as the text it changes. While a note seems to hold a credential, none is.
  const sensitive = new Set(findings.flatMap((f) => (f.code === 'sensitive_note' ? f.path : [])));
  const held =
    open &&
    current.code !== 'sensitive_note' &&
    [...current.paths, current.target ?? ''].some((path) => sensitive.has(path));
  const work = useNoteFix(open && !held ? current : undefined, notes);
  const { fix, fixes } = work;
  const text = current && findingText(current, notes, t);
  // Its label names the fix and it waits with a spinner: it glides to each width.
  const applyButton = useSizeMotion<HTMLButtonElement>(
    'width',
    `${key}\n${fix?.id ?? ''}\n${work.busy}`,
    200,
  );
  const left = list.filter((f) => live.has(findingKey(f))).length;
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
  // A reminder about a project file has no fix. Its note is shown as it is, so the line that names
  // the file can be read here; the project file itself is never read.
  const source = open && there && !held && isSourceFinding(current) ? current : undefined;
  const noted = useQuery({
    queryKey: queryKeys.memory.content(source?.path ?? ''),
    queryFn: () => api.readMemoryNote(source!.path),
    enabled: !!source,
    staleTime: staleTimes.extras,
  });
  const body = noted.data?.content;
  const marked = source && body != null ? watchLine(body, source) : undefined;
  const pane =
    source && body != null ? (
      <FilePane
        path={source.path}
        before={body}
        after={body}
        note={
          <>
            {t('memory.check.current')}
            {marked && (
              <span className="ss-tag warn ms-2 tabular-nums">
                {t('memory.check.atLine', { line: marked })}
              </span>
            )}
          </>
        }
        mark={marked}
      />
    ) : change ? (
      <>
        {fix!.changes.map((item) => (
          <FilePane key={item.path} {...item} note={t('problem.after')} />
        ))}
      </>
    ) : (
      <div className="grid flex-1 place-items-center p-10 text-center text-[13px] text-ink-3">
        {(open && work.loading) || (source && noted.isPending) ? (
          <Spinner />
        ) : held ? (
          t('memory.fix.sensitive_note.first')
        ) : open ? (
          t(fixes.length > 0 ? 'memory.review.choose' : 'memory.check.byHand')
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
      className="ss-mem"
      maxWidth="5xl"
      bodyClassName="md:h-[min(62dvh,26rem)]"
      pane={current ? pane : undefined}
      footer={
        <>
          <span className="flex min-w-[140px] flex-1 flex-wrap items-center gap-1">
            <span aria-live="polite" className="me-2 text-[12.5px] text-ink-3 tabular-nums">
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
              <Button variant="secondary" onClick={onClose}>
                {t('common.close')}
              </Button>
            </>
          ) : current ? (
            <>
              {current.code === 'review_due' && there && !there.kept && (
                <Button
                  variant="ghost"
                  disabled={work.busy || work.loading || there.version !== current.review?.version}
                  onClick={() => onArchive(there)}
                >
                  {t('memory.archive.confirm')}
                </Button>
              )}
              {there && (
                <Button
                  variant={fix ? 'ghost' : 'secondary'}
                  // Which note the fix changes is known only once it is read.
                  disabled={work.busy || work.loading}
                  onClick={() => {
                    onClose();
                    onEdit(change?.path ?? current.path, { finding: current, change });
                  }}
                >
                  {t('problem.selfEdit')}
                </Button>
              )}
              {!there && notes.some((note) => note.path === current.path) && (
                <Button
                  variant="secondary"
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
                  ref={applyButton}
                  variant="secondary"
                  loading={work.busy}
                  disabled={!work.ready}
                  onClick={() => confirm(() => void apply())}
                >
                  {current.code === 'review_due' ? text?.action(fix) : t('memory.check.apply')}
                </Button>
              )}
            </>
          ) : (
            <Button variant="secondary" onClick={onClose}>
              {t('common.close')}
            </Button>
          )}
        </>
      }
    >
      {error ? (
        <div className="ss-note bad">{memoryErrorMessage(error, t)}</div>
      ) : list.length === 0 ? (
        <EmptyState icon={CircleCheck} title={t('memory.check.clear')} />
      ) : (
        <div className="flex flex-col gap-2.5">
          {/* What the check is for, before the first finding is read. */}
          <p className="text-[12.5px] leading-[1.55] text-ink-3">{t('memory.check.intro')}</p>
          <div
            ref={listBox}
            className={`ss-list relative !shadow-none ${list.length > 3 ? 'max-h-[172px] !overflow-y-auto' : ''}`}
          >
            {list.map((f) => {
              const id = findingKey(f);
              const fixed = !live.has(id);
              const on = id === key;
              return (
                <button
                  key={id}
                  type="button"
                  aria-pressed={on}
                  disabled={work.busy}
                  className={`ss-r link !min-h-[52px] w-full !gap-3 !py-2 text-start ${on ? 'sel' : ''}`}
                  onClick={() => setPicked(id)}
                >
                  {fixed ? (
                    <CircleCheck size={16} className="shrink-0 text-ok" />
                  ) : (
                    <TriangleAlert size={16} className="shrink-0 text-warn" />
                  )}
                  <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                    <span className="text-[13px] font-semibold [overflow-wrap:anywhere]">
                      {findingText(f, notes, t).title}
                    </span>
                    <span
                      className={`line-clamp-2 text-[11.5px] text-ink-3 [overflow-wrap:anywhere] ${fixed ? '' : 'font-mono'}`}
                    >
                      {fixed
                        ? t('memory.check.fixed')
                        : f.path === HIDDEN_PATH || f.path === f.target
                          ? f.path === HIDDEN_PATH
                            ? null
                            : f.path
                          : f.paths.join(t('instructions.shared.listSep'))}
                    </span>
                  </span>
                </button>
              );
            })}
          </div>
        </div>
      )}
      {open && text && (
        <div className="flex flex-col gap-3.5 [overflow-wrap:anywhere]">
          <div className="flex flex-col gap-1">
            <h3 className="text-[12px] font-semibold text-ink-3">{t('problem.what')}</h3>
            <p className="text-[13px] leading-[1.6]">{text.problem}</p>
          </div>
          <div className="flex flex-col gap-1">
            <h3 className="text-[12px] font-semibold text-ink-3">
              {text.reasonTitle ?? t('problem.why')}
            </h3>
            <p className="text-[13px] leading-[1.6] text-ink-2">{text.reason}</p>
          </div>
          {work.error && <div className="ss-note bad">{memoryErrorMessage(work.error, t)}</div>}
          {fixes.length > 1 && (
            <OptionList
              label={t('problem.how')}
              value={fix?.id ?? ''}
              onChange={work.pick}
              disabled={work.busy}
              options={fixes.map((item) => ({ value: item.id, ...text.option(item) }))}
            />
          )}
        </div>
      )}
    </SplitDialog>
  );
}
