import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { Folder, Plus } from 'lucide-react';
import type { SharedInstructionsFile, SharedInstructionsTarget } from '../../api/client';
import { useDismiss } from '../../hooks/useDismiss';
import { useHeldWhileClosing, useMenuPresence } from '../../hooks/usePresence';
import { useT } from '../../i18n';
import { topDialog } from '../../lib/topDialog';
import AgentStack from '../AgentStack';
import RevealList from '../RevealList';
import SideScroll, { uncover } from '../SideScroll';
import AddReaders from './AddReaders';
import type { AddActions } from './AddReaders';
import ReaderPanel from './ReaderPanel';
import type { ReaderActions } from './ReaderPanel';
import type { Reader } from './instructionsView';
import { readerLabels, readerNames, readerProblem } from './instructionsView';

/** The key that opens the list of targets to add; no label has it. */
export const ADD = '+';
// The row sticks out this far on both sides; see .ss-readers.
const EDGE = 4;

/** Who reads a shared file: one label each on a line that scrolls sideways, the ones with a problem
 *  first, and a button at its end that adds more. A press on a label opens what there is to it. */
export default function Readers({
  file,
  targets,
  fileLinks,
  busy,
  adding,
  held,
  sought,
  open,
  setOpen,
  add,
  actions,
}: {
  file: SharedInstructionsFile;
  targets: SharedInstructionsTarget[];
  fileLinks: boolean;
  busy: boolean;
  adding: string | null;
  held: Record<string, string>;
  sought?: string;
  /** The label that is open, `ADD`, or neither. */
  open: string | null;
  setOpen: (key: string | null) => void;
  add: AddActions;
  actions: ReaderActions;
}) {
  const t = useT();
  const all = useMemo(() => readerLabels(targets, file), [targets, file]);
  // One that had a problem keeps its place once that is solved, rather than jump away from the pointer.
  const [first, setFirst] = useState<ReadonlySet<string>>(new Set());
  const fresh = all.filter((r) => r.trouble && !first.has(r.key));
  if (fresh.length > 0) setFirst(new Set([...first, ...fresh.map((r) => r.key)]));
  const readers = [...all.filter((r) => first.has(r.key)), ...all.filter((r) => !first.has(r.key))];

  const row = useRef<HTMLDivElement>(null);
  const labels = useRef<HTMLDivElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  // A label can go while it is open, as when it was removed elsewhere.
  const current = open === ADD || readers.some((r) => r.key === open) ? open : null;
  const menu = useMenuPresence(current !== null);
  const shown = useHeldWhileClosing(current, current !== null);
  const reader = useHeldWhileClosing(
    readers.find((r) => r.key === shown),
    current !== null,
  );

  const anchor = () => row.current?.querySelector<HTMLElement>('.ss-reader[aria-expanded="true"]');
  // Under its label, and inside the row.
  const [at, setAt] = useState({ left: 0, from: 0 });
  const place = useCallback(() => {
    const label = anchor()?.getBoundingClientRect();
    if (!label || !row.current || !panel.current) return;
    const box = row.current.getBoundingClientRect();
    const width = panel.current.offsetWidth;
    const rtl = getComputedStyle(row.current).direction === 'rtl';
    const left = Math.max(
      EDGE,
      Math.min((rtl ? label.right - width : label.left) - box.left, box.width - width - EDGE),
    );
    setAt({ left, from: label.left + label.width / 2 - box.left - left });
  }, []);
  useLayoutEffect(() => {
    if (current === null) return;
    uncover(anchor(), 'instant');
    place();
    window.addEventListener('resize', place);
    return () => window.removeEventListener('resize', place);
  }, [current, place]);
  // The keyboard goes on inside it; the list to add from puts the focus in its search.
  useEffect(() => {
    if (current !== null && current !== ADD) panel.current?.focus({ preventScroll: true });
  }, [current]);

  const close = (back: boolean) => {
    if (back) anchor()?.focus({ preventScroll: true });
    setOpen(null);
  };
  useDismiss(panel, current !== null, (e) => {
    // A dialog over it has the keys and the pointer.
    if (topDialog() || e.defaultPrevented) return;
    // A label switches it itself, and the open menu of a select belongs to it.
    if (
      e.type === 'mousedown' &&
      e.target instanceof Element &&
      e.target.closest('.ss-reader, [role="listbox"]')
    )
      return;
    close(e.type === 'keydown');
  });
  // A dialog opened from it gives the focus back to the label: the panel is gone by then.
  const leave =
    <A extends unknown[]>(run: (...args: A) => void) =>
    (...args: A) => {
      close(true);
      run(...args);
    };

  // One that was just added comes into view once it has grown in; one that went takes no focus along.
  const known = useRef<Set<string>>(undefined);
  const keys = all.map((r) => r.key).join('\n');
  useEffect(() => {
    const now = new Set(keys ? keys.split('\n') : []);
    const before = known.current ?? now;
    const added = [...now].filter((key) => !before.has(key));
    const gone = [...before].some((key) => !now.has(key));
    known.current = now;
    if (added.length !== 1 && !gone) return;
    const timer = setTimeout(() => {
      // The label that had the focus may be the one that went, or that is still shrinking away.
      const at = document.activeElement;
      if (
        gone &&
        !topDialog() &&
        (at === document.body ||
          (at instanceof HTMLElement && at.dataset.key && !now.has(at.dataset.key)))
      )
        row.current?.querySelector<HTMLElement>('.ss-reader.add')?.focus({ preventScroll: true });
      if (added.length !== 1) return;
      const list = [...(labels.current?.querySelectorAll<HTMLElement>('.ss-reader') ?? [])];
      uncover(list.find((el) => el.dataset.key === added[0]));
    }, 260);
    return () => clearTimeout(timer);
  }, [keys]);

  const label = (r: Reader) => {
    const names = r.target && [r.target, ...r.riders].map((tg) => tg.name);
    const problem = readerProblem(r, file, t);
    return (
      <button
        type="button"
        data-key={r.key}
        className={`ss-reader ${r.trouble ? 'warn' : ''}`}
        aria-haspopup="dialog"
        aria-expanded={current === r.key}
        title={problem || undefined}
        onClick={() => setOpen(current === r.key ? null : r.key)}
      >
        {names ? (
          <AgentStack targets={names} max={3} size="md" />
        ) : (
          <span className="ss-at !h-6 !w-6">
            <Folder size={14} className="text-ink-3" />
          </span>
        )}
        <span className="max-w-[240px] truncate">{readerNames(r, t, true)}</span>
        {problem && <span className="sr-only">{problem}</span>}
      </button>
    );
  };

  return (
    <div
      ref={row}
      className="ss-readers"
      // The button that adds stays where it is, and so does its list.
      onScrollCapture={() => current !== ADD && place()}
    >
      {readers.length > 0 && (
        <SideScroll>
          <div ref={labels} className="row">
            <RevealList items={readers} keyOf={(r) => r.key} className="side">
              {label}
            </RevealList>
          </div>
        </SideScroll>
      )}
      <button
        type="button"
        className={`ss-reader add ${readers.length > 0 ? '' : 'my-1 !ms-1'}`}
        aria-haspopup="dialog"
        aria-expanded={current === ADD}
        onClick={() => setOpen(current === ADD ? null : ADD)}
      >
        <Plus size={15} aria-hidden="true" />
        {t('instructions.readers.add')}
      </button>
      {menu.shown && (
        <div
          key={shown}
          ref={panel}
          role="dialog"
          tabIndex={-1}
          aria-label={reader ? readerNames(reader, t) : t('instructions.readers.add')}
          {...menu.exitProps}
          className={`ss-menu absolute top-full z-50 mt-1.5 max-w-[calc(100%-8px)] outline-none ${reader ? '!w-[336px] !p-0' : '!w-[290px]'} ${menu.motion}`}
          style={{ left: at.left, transformOrigin: `${at.from}px top` }}
          // Tabbing out of it closes it, or it would cover what the focus is on.
          onBlur={(e) => {
            const to = e.relatedTarget;
            if (to && !row.current?.contains(to) && !topDialog()) setOpen(null);
          }}
        >
          {reader ? (
            <ReaderPanel
              reader={reader}
              file={file}
              fileLinks={fileLinks}
              busy={busy}
              onMode={leave(actions.onMode)}
              onSync={leave(actions.onSync)}
              onResolve={leave(actions.onResolve)}
              onPeek={leave(actions.onPeek)}
              onStop={leave(actions.onStop)}
            />
          ) : (
            <AddReaders
              file={file}
              targets={targets}
              busy={busy}
              adding={adding}
              held={held}
              sought={sought}
              onAdd={add.onAdd}
              onOpen={(tg) => setOpen(tg.name)}
              onAddAll={add.onAddAll && leave(add.onAddAll)}
              onAddFolder={leave(add.onAddFolder)}
            />
          )}
        </div>
      )}
    </div>
  );
}
