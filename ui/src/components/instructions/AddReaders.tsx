import { Fragment, useEffect, useRef, useState } from 'react';
import { Check, Folder, ListChecks, Plus, Search } from 'lucide-react';
import type { SharedInstructionsFile, SharedInstructionsTarget } from '../../api/client';
import { useT } from '../../i18n';
import AgentStack from '../AgentStack';
import Spinner from '../Spinner';
import {
  addableTargets,
  hintText,
  isProblem,
  labelNames,
  ridersOf,
  rowHint,
} from './instructionsView';

export type AddActions = {
  onAdd: (target: SharedInstructionsTarget) => void;
  /** Left out when there is nothing more to add than what one press does. */
  onAddAll?: () => void;
  onAddFolder: () => void;
};

/** The targets that do not read a shared file yet. A press adds one, and it stays in the list with a
 *  check mark, so the next one can be pressed without the rows moving. */
export default function AddReaders({
  file,
  targets,
  busy,
  adding,
  held,
  sought,
  onAdd,
  onOpen,
  onAddAll,
  onAddFolder,
}: AddActions & {
  /** Opens the label of one that reads it already. */
  onOpen: (target: SharedInstructionsTarget) => void;
  file: SharedInstructionsFile;
  targets: SharedInstructionsTarget[];
  busy: boolean;
  /** The target being added. */
  adding: string | null;
  /** Why the server refused a target, by name. */
  held: Record<string, string>;
  /** What the search starts with. */
  sought?: string;
}) {
  const t = useT();
  const addable = addableTargets(targets, file.name);
  const [offered] = useState(() => new Set(addable.map((row) => row.target.name)));
  const [query, setQuery] = useState(sought ?? '');
  const search = useRef<HTMLInputElement>(null);
  useEffect(() => search.current?.focus({ preventScroll: true }), []);

  const off = busy || adding !== null;
  const open = new Set(addable.map((row) => row.target.name));
  const rows = targets
    .filter((tg) => !tg.same_as)
    .map((target) => ({ target, riders: ridersOf(targets, target) }));
  const wanted = query.trim().toLowerCase();
  // Looking for one that reads it already finds it too: with many labels it can be out of sight.
  // With none left to add, those are the list.
  const reads = (name: string) => !offered.has(name) && !open.has(name);
  const left = rows.some(({ target }) => !reads(target.name));
  const shown = rows.filter(
    ({ target, riders }) =>
      (wanted || !left || !reads(target.name)) &&
      [target, ...riders].some((tg) => tg.name.toLowerCase().includes(wanted)),
  );

  return (
    <>
      {rows.length > 0 && (
        <label className="ss-inp mx-[3px] mt-[3px] mb-1.5 shrink-0">
          <Search size={14} />
          <input
            ref={search}
            type="search"
            value={query}
            placeholder={t('instructions.search.targets')}
            aria-label={t('instructions.search.targets')}
            onChange={(e) => setQuery(e.target.value)}
          />
        </label>
      )}
      {/* The rows of a menu, without the frame of one. */}
      <div className="ss-menu rows max-h-[min(320px,45vh)] overflow-y-auto">
        {shown.map(({ target, riders }) => {
          const label = labelNames([target, ...riders], t);
          const done = !open.has(target.name);
          const reading = reads(target.name);
          const hint = done ? null : rowHint(target, file);
          const says = hint && hintText(hint, file, t);
          return (
            <Fragment key={target.name}>
              <button
                type="button"
                className="!h-auto min-h-[38px] shrink-0 !py-1.5"
                aria-label={
                  reading
                    ? undefined
                    : [t('instructions.readers.addOne', { target: label, name: file.name }), says]
                        .filter(Boolean)
                        .join('. ')
                }
                aria-pressed={reading ? undefined : done}
                // Not `disabled`, which would drop the focus of whoever pressed it.
                aria-disabled={(!reading && (done || off)) || undefined}
                onClick={() => (reading ? onOpen(target) : !done && !off && onAdd(target))}
              >
                <AgentStack targets={[target, ...riders].map((tg) => tg.name)} max={3} size="md" />
                <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span className="truncate">{label}</span>
                  {hint && (
                    <span
                      className={`text-[12px] font-normal ${isProblem(hint) ? 'text-warn' : 'text-ink-3'}`}
                    >
                      {says}
                    </span>
                  )}
                </span>
                {adding === target.name ? (
                  <Spinner size="sm" />
                ) : done ? (
                  <Check size={16} className="shrink-0 text-ok" aria-hidden="true" />
                ) : (
                  <Plus size={16} className="shrink-0 text-ink-3" aria-hidden="true" />
                )}
              </button>
              {held[target.name] && (
                <p role="alert" className="px-[9px] pb-2 text-[12.5px] text-bad">
                  {held[target.name]}
                </p>
              )}
            </Fragment>
          );
        })}
        {rows.length > 0 && shown.length === 0 && (
          <p className="px-[9px] py-2 text-[13px] text-ink-3">{t('instructions.search.none')}</p>
        )}
      </div>
      {rows.length > 0 && <hr />}
      {onAddAll && (
        <button type="button" disabled={busy} onClick={onAddAll}>
          <ListChecks size={15} aria-hidden="true" />
          {t('instructions.readers.addAll')}
        </button>
      )}
      <button type="button" disabled={busy} onClick={onAddFolder}>
        <Folder size={15} aria-hidden="true" />
        {t('instructions.readers.addFolder')}
      </button>
    </>
  );
}
