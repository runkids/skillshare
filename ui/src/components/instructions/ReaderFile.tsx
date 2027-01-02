import { useState } from 'react';
import { useQueries, useQuery } from '@tanstack/react-query';
import { FileText, TriangleAlert } from 'lucide-react';
import { api } from '../../api/client';
import type { SharedInstructionsFile } from '../../api/client';
import { useT } from '../../i18n';
import { fileName, shortenHome } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import Spinner from '../Spinner';
import { ModeChoices, WayPictures } from './ReaderChoices';
import type { FilePart, PickRow, Way } from './readerDraft';
import { WAYS, fileParts, joins, wayModes, wayOf } from './readerDraft';
import type { RowPlan } from './readerPlans';
import type { Reader, SharedMode } from './instructionsView';
import {
  blockMode,
  hasOwnContent,
  hintText,
  instructionsErrorMessage,
  isBehind,
  managedMode,
  modifiedText,
  pickedMode,
  readerHint,
  readerNames,
  usesOf,
} from './instructionsView';

/** A file shows this many lines of each part until it is asked for all. */
const CUT = 6;
/** `alone`: the whole file is a shared one, as its header says, so there is nothing to tell apart. */
function Part({ part, alone }: { part: FilePart; alone: boolean }) {
  const t = useT();
  const [all, setAll] = useState(false);
  const lines = part.text.split('\n');
  const cut = lines.length > CUT + 2;
  return (
    <section className={part.shared && !alone ? 'shared' : ''}>
      {!alone && (
        <h4 className={part.shared ? 'font-mono' : ''}>
          {part.shared ?? t('instructions.who.own')}
        </h4>
      )}
      <pre>{(cut && !all ? lines.slice(0, CUT) : lines).join('\n')}</pre>
      {cut && (
        <button
          type="button"
          className="ss-more mt-1.5 min-h-6"
          aria-expanded={all}
          onClick={() => setAll(!all)}
        >
          {t(all ? 'instructions.preview.collapse' : 'instructions.preview.expand')}
        </button>
      )}
    </section>
  );
}

/** What one target or folder reads: where the shared content goes, what happens when it changes,
 *  and the file as it is or will be. */
export default function ReaderFile({
  row,
  file,
  fileLinks,
  on,
  mode,
  fresh,
  plan,
  busy,
  onMode,
  onSync,
  onResolve,
}: {
  row: PickRow;
  file: SharedInstructionsFile;
  fileLinks: boolean;
  /** Ticked, and how it gets the file then. */
  on: boolean;
  mode: SharedMode;
  /** Whether a file no shared one is in yet holds something; not asked for the others. */
  fresh?: boolean;
  /** What applying would write; none while the row is as it was. */
  plan?: RowPlan;
  busy: boolean;
  onMode: (mode: SharedMode) => void;
  onSync: (reader: Reader) => void;
  onResolve: (reader: Reader, action: 'collect' | 'reapply') => void;
}) {
  const t = useT();
  const name = file.name;
  const { target, location, use } = row;
  // A folder goes by its last part here: the whole path is above the file.
  const who = target
    ? readerNames(row, t, true)
    : fileName(location.path.replace(/[\\/]+$/, '')) || location.path;
  const path = target ? target.path : location.file;
  // The file as it is, and what it held before the shared one came.
  const now = useQuery({
    queryKey: target
      ? queryKeys.instructions.restorePreview(name, target.name)
      : queryKeys.instructions.locationRestorePreview(name, location.path),
    queryFn: () =>
      target
        ? api.getSharedRestorePreview(name, target.name)
        : api.getLocationRestorePreview(name, location.path),
    enabled: !!use && !use.reason,
    gcTime: 0,
    retry: false,
  });
  // An @import line stands for a file whose text is elsewhere.
  const others = target ? usesOf(target).filter((n) => n !== name) : [];
  const names = [name, ...others];
  const shared = useQueries({
    queries: names.map((n) => ({
      queryKey: queryKeys.instructions.sharedContent(n),
      queryFn: () => api.getSharedInstructionsContent(n),
    })),
  });
  const texts = Object.fromEntries(names.map((n, i) => [n, shared[i].data?.content ?? '']));
  const paths = Object.fromEntries(names.map((n, i) => [n, shared[i].data?.path ?? '']));

  const change = plan?.data?.changes[0];
  const loading =
    (!!use && !use.reason && now.isPending) ||
    shared.some((q) => q.isPending) ||
    (!!plan && !plan.data && !plan.error);
  // A link or copy someone wrote over, or a link that leads elsewhere, holds other text than the shared one.
  const replaced =
    !change &&
    !!use &&
    ((use.status === 'modified' && !blockMode(use.mode)) ||
      (use.status === 'drift' && pickedMode(use.mode) === 'symlink'));
  const whole = (text: string): FilePart[] =>
    text.trim() ? [{ shared: replaced ? undefined : name, text: text.trim() }] : [];
  const view = (): { parts: FilePart[]; note?: string } => {
    if (plan?.data && !on) {
      if (!change) return { parts: [], note: t('instructions.off.unchanged') };
      if (change.deleted) return { parts: [], note: t('instructions.who.gone') };
      if (change.link_to)
        return {
          parts: [],
          note: t('instructions.off.link', { path: shortenHome(change.link_to) }),
        };
    }
    const text = change?.after ?? now.data?.current ?? '';
    return {
      parts: on && !managedMode(mode) ? whole(text) : fileParts(text, texts, paths),
    };
  };
  // The next preview takes a moment; what was on screen stays until it is there.
  const [held, setHeld] = useState<ReturnType<typeof view> | null>(null);
  const fresher = loading ? held : view();
  if (fresher && JSON.stringify(fresher) !== JSON.stringify(held)) setHeld(fresher);

  const company = joins(row, name).length > 0;
  const own = use
    ? now.data?.kind === 'content' && hasOwnContent(now.data.content)
    : (fresh ?? false);
  const ways = wayModes(row, name, fileLinks);
  const way = wayOf(mode);
  const usual = target?.import ? 'top' : 'only';
  const choose = on && (own || company || (!!use && wayOf(use.mode) !== usual));
  const pickWay = (to: Way) => {
    const was = use && (pickedMode(use.mode) as SharedMode);
    onMode(was && wayOf(was) === to ? was : ways[to][0]);
  };
  const modes = ways[way];

  const { problem, note } = use ? readerHint(row, file) : {};
  const modified = use?.status === 'modified';
  const title = t('instructions.who.page', { target: readerNames(row, t) });

  if (!fresher)
    return (
      <div className="grid flex-1 place-items-center p-10">
        {plan?.error ? (
          <p role="alert" className="text-[13px] text-bad">
            {instructionsErrorMessage(plan.error, t)}
          </p>
        ) : (
          <Spinner className="animate-fade-in" />
        )}
      </div>
    );
  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3.5 overflow-y-auto px-[22px] pt-1 pb-5 [&>*]:shrink-0">
      {plan?.error && (
        <div role="alert" className="ss-note bad">
          {instructionsErrorMessage(plan.error, t)}
        </div>
      )}
      {(problem || modified) && (
        <div className="ss-note warn flex-wrap !items-center">
          <span className="flex min-w-[200px] flex-1 flex-col gap-1">
            {[
              problem && hintText(problem, file, t),
              modified && modifiedText(use.mode, name, t),
            ].map(
              (text) =>
                text && (
                  <span key={text} className="flex gap-2">
                    <TriangleAlert size={15} className="mt-0.5 shrink-0" aria-hidden="true" />
                    {text}
                  </span>
                ),
            )}
          </span>
          {isBehind(row, name) && (
            <Button variant="primary" size="sm" disabled={busy} onClick={() => onSync(row)}>
              {t('extras.sync')}
            </Button>
          )}
          {modified &&
            (['collect', 'reapply'] as const).map((action) => (
              <Button
                key={action}
                variant="secondary"
                size="sm"
                disabled={busy}
                onClick={() => onResolve(row, action)}
              >
                {t(`instructions.who.${action}`)}
              </Button>
            ))}
        </div>
      )}

      {choose && (
        <WayPictures
          label={title}
          name={name}
          ways={WAYS.filter((w) => ways[w].length > 0)}
          way={way}
          busy={busy}
          onWay={pickWay}
        />
      )}

      {on && (
        <ModeChoices
          name={name}
          who={who}
          logo={target?.name}
          path={path}
          folder={!!location}
          fileLinks={fileLinks}
          modes={modes}
          mode={mode}
          busy={busy}
          onMode={(m) => m !== mode && onMode(m)}
        />
      )}

      <article className="ss-whose" aria-label={shortenHome(path)}>
        <header>
          <FileText size={14} className="shrink-0 text-ink-3" aria-hidden="true" />
          <span dir="ltr" className="min-w-0 flex-1 [overflow-wrap:anywhere] rtl:text-right">
            {shortenHome(path)}
          </span>
          {on && !replaced && fresher.parts.some((p) => p.shared === name) && (
            <span className="shrink-0 font-[family-name:var(--f)] font-semibold text-ink-2">
              {t(`instructions.who.is.${blockMode(mode) ? 'block' : mode}`, { name })}
            </span>
          )}
        </header>
        {fresher.parts.map((part, i) => (
          <Part
            key={`${part.shared ?? ''}:${i}`}
            part={part}
            alone={on && part.shared === name && fresher.parts.length === 1}
          />
        ))}
        {fresher.note && (
          <section className="text-[13px] text-ink-2 [overflow-wrap:anywhere]">
            {fresher.note}
          </section>
        )}
      </article>

      {(now.data?.drift && !on) || note || target?.rider_of ? (
        <div className="flex flex-col gap-1 text-[13px] text-ink-2">
          {now.data?.drift && !on && (
            <span>{t('instructions.restorePreview.drift', { target: who })}</span>
          )}
          {note && <span>{hintText(note, file, t)}</span>}
          {target?.rider_of && (
            <span>{t('instructions.hint.riderOf', { name: target.rider_of })}</span>
          )}
        </div>
      ) : null}
    </div>
  );
}
