import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { ArrowLeft, Check, Ellipsis, Folder, FolderPlus, Search } from 'lucide-react';
import { ApiError } from '../../api/client';
import type {
  InstructionsPreview,
  SharedInstructionsFile,
  SharedInstructionsTarget,
} from '../../api/client';
import { useT } from '../../i18n';
import { topDialog } from '../../lib/topDialog';
import { invalidate } from '../../lib/queryEvents';
import AgentStack from '../AgentStack';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { useToast } from '../Toast';
import ReaderFile from './ReaderFile';
import ReaderFilePicture from './ReaderFilePicture';
import type { Draft, PickRow, RowChange } from './readerDraft';
import {
  isFresh,
  joins,
  keepMode,
  leaves,
  pickOrder,
  pickRows,
  rowChange,
  rowMode,
  rowOn,
  toggleAll,
  toggleRow,
  wayOf,
} from './readerDraft';
import { applyChange, previewChange, useChangePlans } from './readerPlans';
import type { Reader, SharedMode } from './instructionsView';
import {
  hasOwnContent,
  hintText,
  instructionsErrorMessage,
  instructionsWarningMessage,
  managedMode,
  readerNames,
  readerProblem,
} from './instructionsView';

const stale = () => new ApiError(409, '', { code: 'instructions_preview_stale' });

/** Ticks who reads a shared file. Nothing is written before Apply, and then only what the previews showed. */
export default function ReaderPicker({
  file,
  targets,
  fileLinks,
  memory,
  start,
  sought = '',
  onAddFolder,
  onSync,
  onResolve,
  onClose,
}: {
  file: SharedInstructionsFile;
  targets: SharedInstructionsTarget[];
  fileLinks: boolean;
  /** The shared file says where the memory notes are; who stops reading it no longer knows. */
  memory: boolean;
  /** The row whose file is open first. */
  start?: string;
  /** What the search starts with. */
  sought?: string;
  onAddFolder: () => void;
  onSync: (readers: Reader[]) => void;
  onResolve: (reader: Reader, action: 'collect' | 'reapply') => void;
  onClose: () => void;
}) {
  const t = useT();
  const { toast } = useToast();
  const client = useQueryClient();
  const name = file.name;
  const all = pickRows(targets, file);
  // Kept as it opened, so a row that is ticked or synced stays where it is.
  const [order] = useState(() => pickOrder(all));
  const at = (r: PickRow) => order.indexOf(r.key) + 1 || order.length + 1;
  const rows = [...all].sort((a, b) => at(a) - at(b));
  const [draft, setDraft] = useState<Draft>({});
  const [query, setQuery] = useState(sought);
  const [opened, setOpened] = useState(start);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState<Record<string, string>>({});
  const box = useRef<HTMLDivElement>(null);

  // Whether a file that no shared one is in yet holds something. Until that is known it does.
  const fresh = rows.filter((r) => isFresh(r) && rowOn(r, draft));
  const kept = useChangePlans(
    name,
    fresh.map((r): RowChange => ({
      kind: 'assign',
      target: r.target!.name,
      extras: [name],
      mode: keepMode(r.target!),
    })),
    busy,
  );
  const holds = (r: PickRow) => {
    const plan = kept[fresh.indexOf(r)]?.data;
    return !plan || !!plan.changes[0]?.before.trim();
  };
  const modeOf = (r: PickRow) => rowMode(r, draft, fileLinks, holds(r));
  const changed = rows.flatMap((row) => {
    const change = rowChange(row, name, draft, modeOf(row));
    return change ? [{ row, change }] : [];
  });
  const plans = useChangePlans(
    name,
    changed.map((c) => c.change),
    busy,
  );
  const planOf = (r: PickRow) => plans[changed.findIndex((c) => c.row === r)];
  const ready = plans.some((p) => p.data) && plans.every((p) => !p.isFetching);

  const page = rows.find((r) => r.key === opened);
  const forget = (r: PickRow) => setFailed((now) => ({ ...now, [r.key]: '' }));
  const toggle = (r: PickRow) => {
    setDraft(toggleRow(r, draft));
    forget(r);
  };
  const setMode = (r: PickRow, mode: SharedMode) => {
    setDraft({ ...draft, [r.key]: { ...draft[r.key], mode } });
    forget(r);
  };

  // The keyboard follows from the list into a file and back to the row it came from.
  const back = useRef<string>(undefined);
  useEffect(() => {
    const to = opened
      ? box.current?.querySelectorAll<HTMLElement>('[data-back]')
      : [...(box.current?.querySelectorAll<HTMLElement>('.end > button') ?? [])].filter(
          (el) => el.parentElement?.dataset.key === back.current,
        );
    // One of a row's two buttons is hidden, and takes no focus.
    to?.forEach((el) => el.focus({ preventScroll: true }));
    back.current = opened;
  }, [opened]);

  // A refused row can be far down the list. Gone to after an Apply only, not with each tick that follows.
  const [refusals, setRefusals] = useState(0);
  useEffect(() => {
    if (refusals)
      box.current?.querySelector('[role="alert"]')?.scrollIntoView?.({ block: 'center' });
  }, [refusals]);

  const reason = (err: unknown) =>
    err instanceof ApiError && err.code === 'instructions_preview_stale'
      ? t('memory.guidanceStale')
      : instructionsErrorMessage(err, t);
  const apply = async () => {
    if (!ready || busy) return;
    setBusy(true);
    setFailed({});
    const errors: Record<string, string> = {};
    let wrote = false;
    for (const [i, { row, change }] of changed.entries()) {
      // What is on screen now; nothing else is written. One the server refused says why in its row.
      const seen = plans[i].data;
      if (!seen) {
        errors[row.key] = reason(plans[i].error);
        continue;
      }
      try {
        let plan = seen;
        // Each write outdates the tokens of the rest, and a folder's has none: ask again, and go on only if nothing differs.
        if (wrote || change.kind === 'remove') {
          plan = await previewChange(name, change);
          if (JSON.stringify(plan.changes) !== JSON.stringify(seen.changes)) throw stale();
        }
        wrote = true;
        (await applyChange(name, change, plan)).forEach((w) =>
          toast(instructionsWarningMessage(w, t), 'warning'),
        );
      } catch (err) {
        errors[row.key] = reason(err);
      }
    }
    const left = Object.keys(errors).length;
    if (left < changed.length) toast(t('instructions.who.saved', { name }), 'success');
    if (!left) onClose();
    await invalidate(client, 'instructionsChanged');
    setBusy(false);
    if (!left) return;
    setFailed(errors);
    setRefusals((n) => n + 1);
    setOpened(undefined);
    setQuery('');
  };

  const size = (r: PickRow) => (r.target ? 1 + r.riders.length : 0);
  const count = (rs: PickRow[]) => rs.reduce((n, r) => n + size(r), 0);
  const wanted = query.trim().toLowerCase();
  const shown = (r: PickRow) =>
    (r.target ? [r.target, ...r.riders].map((tg) => tg.name) : [r.key]).some((n) =>
      n.toLowerCase().includes(wanted),
    );
  // All is about the targets the search leaves on screen; a tool that is not one is ticked by itself.
  // The tools that are not targets are a group of their own, after everything else.
  const own = rows.filter((r) => !r.target?.rider_of);
  const outside = rows.filter((r) => r.target?.rider_of);
  const choices = own.filter((r) => r.target && shown(r));
  const ticked = choices.filter((r) => rowOn(r, draft));
  const allOn = choices.length > 0 && ticked.length === choices.length;
  const loses = memory && changed.some((c) => !rowOn(c.row, draft));

  // Whether something besides the shared file is in a row's file afterwards; a guess until the preview is there.
  const ownIn = (r: PickRow, change?: InstructionsPreview['changes'][number]) =>
    change
      ? hasOwnContent(change.after) || joins(r, name).length > 0
      : r.target
        ? r.target.exists
        : true;
  // A file of its own that this one takes the place of.
  const replaces = changed.some(
    ({ row }) => rowOn(row, draft) && !managedMode(modeOf(row)) && isFresh(row) && holds(row),
  );

  const line = (r: PickRow) => {
    const on = rowOn(r, draft);
    const mode = on ? modeOf(r) : undefined;
    const isChanged = changed.some((c) => c.row === r);
    const plan = isChanged ? planOf(r) : undefined;
    const change = plan?.data?.changes[0];
    const label = readerNames(r, t);
    const problem = r.use ? readerProblem(r, file, t) : '';
    const other = leaves(r, name);
    const gone = !on && !!change?.deleted;
    const max = r.target?.max_chars;
    // Only what is lost is put in words; the picture says the rest.
    const says = isChanged
      ? [
          on && other && t('instructions.who.leaves', { name: other }),
          gone && t('instructions.who.removes'),
          !on && r.use?.reason && problem,
          on && !r.use && max && file.chars > max && hintText({ kind: 'tooLong', max }, file, t),
          (change?.edited || r.use?.status === 'modified') && t('instructions.plan.modified'),
        ]
          .filter(Boolean)
          .join(' · ')
      : '';
    const error = failed[r.key] || (plan?.error ? instructionsErrorMessage(plan.error, t) : '');
    return (
      <div key={r.key} role="group" aria-label={label} hidden={!shown(r)}>
        <div className={`ss-reader-row ${isChanged ? 'on' : ''}`}>
          <label className="who" title={problem || undefined}>
            <input
              type="checkbox"
              className="sr-only ss-chk-input"
              checked={on}
              disabled={busy}
              onChange={() => toggle(r)}
            />
            <span className={`ss-chk ${on ? 'on' : ''}`}>
              {on && <Check size={12} strokeWidth={3} />}
            </span>
            <span className="relative inline-flex shrink-0">
              {r.target ? (
                <AgentStack
                  targets={[r.target, ...r.riders].map((tg) => tg.name)}
                  max={3}
                  size="md"
                />
              ) : (
                <span className="ss-at !h-6 !w-6">
                  <Folder size={14} className="text-ink-3" />
                </span>
              )}
              {r.trouble && !isChanged && <span className="dot" />}
            </span>
            <span className="flex min-w-0 flex-1 flex-col sm:flex-row sm:items-center sm:gap-3">
              <span className="truncate text-[14px] font-semibold sm:max-w-[60%] sm:shrink-0">
                {label}
              </span>
              {problem && <span className="sr-only">{problem}</span>}
              <span
                className="truncate text-[13px] sm:flex-1 sm:text-end max-sm:text-[12px]"
                title={says || undefined}
              >
                {says}
              </span>
            </span>
          </label>
          <span className="end" data-key={r.key}>
            <ReaderFilePicture
              show={isChanged}
              name={name}
              way={mode ? wayOf(mode) : null}
              own={on ? managedMode(mode!) && ownIn(r, change) : !gone}
              other={other}
              gone={gone}
              label={t('instructions.peek.label', { target: label })}
              onOpen={() => setOpened(r.key)}
            />
            {on && !isChanged && (
              <button
                type="button"
                className="ss-ib more"
                aria-label={t('instructions.who.settings', { target: label })}
                onClick={() => setOpened(r.key)}
              >
                <Ellipsis size={16} />
              </button>
            )}
          </span>
        </div>
        {error && (
          <p role="alert" className="px-3.5 pt-1 pb-2 text-[12.5px] text-bad">
            {error}
          </p>
        )}
      </div>
    );
  };

  // Escape goes one step back at a time, so the ticks are not lost with it. It is heard before the
  // dialog hears it, and wherever the focus is: a click on plain text leaves it on the page.
  const stepBack = useEffectEvent((e: KeyboardEvent) => {
    if (e.key !== 'Escape' || busy || !(page || query)) return;
    if (!topDialog()?.contains(box.current)) return;
    e.preventDefault();
    if (page) setOpened(undefined);
    else setQuery('');
  });
  useEffect(() => {
    const hear = (e: KeyboardEvent) => stepBack(e);
    document.addEventListener('keydown', hear, true);
    return () => document.removeEventListener('keydown', hear, true);
  }, []);

  const title = page
    ? t('instructions.who.page', { target: readerNames(page, t) })
    : t('instructions.who.title', { name });
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      padding="none"
      ariaLabel={title}
      className="!h-[700px] !max-w-[640px]"
    >
      <div ref={box} className="contents">
        {page ? (
          <div className="dh !items-center !justify-start !gap-2 !pt-3 !pb-2.5">
            <button
              type="button"
              data-back
              className="ss-ib -ms-1.5"
              aria-label={t('common.back')}
              onClick={() => setOpened(undefined)}
            >
              <ArrowLeft size={17} className="rtl:rotate-180" />
            </button>
            <DialogHeader
              className="min-w-0 flex-1 !p-0"
              title={title}
              titleClassName="truncate"
              onClose={onClose}
              closeDisabled={busy}
            />
          </div>
        ) : (
          <DialogHeader className="!pb-2" title={title} onClose={onClose} closeDisabled={busy} />
        )}
        {page && (
          <ReaderFile
            key={page.key}
            row={page}
            file={file}
            fileLinks={fileLinks}
            on={rowOn(page, draft)}
            mode={modeOf(page)}
            fresh={isFresh(page) && holds(page)}
            plan={planOf(page)}
            busy={busy}
            onMode={(mode) => setMode(page, mode)}
            onSync={(r) => onSync([r])}
            onResolve={onResolve}
          />
        )}
        {/* Hidden, not gone: coming back finds it scrolled where it was. */}
        <div className={page ? 'hidden' : 'flex min-h-0 flex-1 flex-col'}>
          <div className="flex flex-wrap items-center gap-x-3.5 gap-y-2 px-[30px] pb-2.5">
            {own.some((r) => r.target) && (
              <span className="flex min-h-[34px] items-center gap-2 text-[13px] text-ink-3">
                <Checkbox
                  size="sm"
                  label={t('instructions.who.all')}
                  checked={allOn}
                  indeterminate={!allOn && ticked.length > 0}
                  disabled={busy || !choices.length}
                  onChange={() => {
                    setDraft(toggleAll(choices, draft, !allOn));
                    setFailed({});
                  }}
                />
                {count(ticked)} / {count(choices)}
              </span>
            )}
            <span className="flex-1" />
            <label className="ss-inp h-[34px] flex-[0_1_240px]">
              <Search size={15} className="shrink-0 text-ink-3" />
              <input
                type="search"
                value={query}
                placeholder={t('instructions.search.targets')}
                aria-label={t('instructions.search.targets')}
                onChange={(e) => setQuery(e.target.value)}
              />
            </label>
          </div>
          <div className="relative flex min-h-0 flex-1 flex-col gap-px overflow-y-auto border-t border-line-soft px-4 pt-1.5 pb-2.5 [&>*]:shrink-0">
            {own.map(line)}
            {!rows.some(shown) && (
              <p className="px-3.5 py-3 text-[13px] text-ink-2">{t('instructions.search.none')}</p>
            )}
            <button
              type="button"
              className="ss-reader-row w-full !gap-[11px] text-start text-[13px] font-medium text-ink-2 hover:bg-sunken"
              disabled={busy}
              onClick={onAddFolder}
            >
              <FolderPlus size={17} className="text-ink-3" aria-hidden="true" />
              {t('instructions.who.folder')}
            </button>
            {outside.some(shown) && (
              <h3 className="px-3.5 pt-4 pb-1 text-[13px] font-semibold">
                {t('instructions.who.outside', { path: outside[0].target!.rider_path ?? '' })}
              </h3>
            )}
            {outside.map(line)}
          </div>
        </div>
        <div className="df">
          <span className={`min-w-0 flex-1 text-[13px] ${loses ? 'text-warn' : 'text-ink-2'}`}>
            {loses
              ? t('instructions.off.memory')
              : ((page && changed.some((c) => c.row === page)) || replaces) &&
                t('instructions.who.backup')}
          </span>
          <Button variant="ghost" disabled={busy} onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button variant="primary" loading={busy} disabled={!ready} onClick={() => void apply()}>
            {t('instructions.who.apply')}
          </Button>
        </div>
      </div>
    </DialogShell>
  );
}
