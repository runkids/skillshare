import { useState } from 'react';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { useQueries, useQuery } from '@tanstack/react-query';
import { FileText, RotateCcw, TriangleAlert } from 'lucide-react';
import { api } from '../../api/client';
import type { SharedInstructionsFile, SharedInstructionsTarget } from '../../api/client';
import { useT } from '../../i18n';
import { fileName, shortenHome } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import AgentTile from '../AgentTile';
import Button from '../Button';
import Spinner from '../Spinner';
import { useSteps } from '../explain/useSteps';
import { Lines } from './ReaderFilePicture';
import type { FilePart, PickRow, Way } from './readerDraft';
import { WAYS, fileParts, joins, wayModes, wayOf } from './readerDraft';
import type { RowPlan } from './readerPlans';
import type { Reader, SharedMode } from './instructionsView';
import {
  blockMode,
  dropsLinks,
  hasOwnContent,
  hintText,
  instructionsErrorMessage,
  isBehind,
  labelNames,
  managedMode,
  modifiedText,
  pickedMode,
  readerHint,
  readerNames,
  usesOf,
} from './instructionsView';

/** A file shows this many lines of each part until it is asked for all. */
const CUT = 6;
// Nothing yet; the line in the shared file and where it is linked; 同步 is pressed; the line in the copy.
const WAITS = [350, 1000, 180, 1] as const;

/** Two small files: a new line in the shared one turns up in the other at once, or after a sync. */
function Pass({
  name,
  who,
  logo,
  direct,
  step,
}: {
  name: string;
  who: string;
  logo?: string;
  direct: boolean;
  step: number;
}) {
  const t = useT();
  const sheet = (head: ReactNode, on: boolean) => (
    <span className="ss-leaf">
      <b>{head}</b>
      <Lines widths={[88, 64]} />
      <i className={`new ${on ? 'on' : ''}`} style={{ width: '78%' }} />
    </span>
  );
  const rail = <span className={`rail ${direct ? '' : 'copy'}`} />;
  return (
    <span className="ss-pass" dir="ltr" aria-hidden="true">
      {sheet(name, step >= 2)}
      {rail}
      {!direct && (
        <>
          <span className={`go ${step === 3 ? 'down' : ''}`}>{t('extras.sync')}</span>
          {rail}
        </>
      )}
      {sheet(
        <>
          {logo ? (
            <AgentTile target={logo} size="sm" className="!h-[18px] !w-[18px]" />
          ) : (
            <FileText size={12} className="shrink-0" />
          )}
          {who}
        </>,
        step >= (direct ? 2 : 4),
      )}
    </span>
  );
}

/** What happens when the shared file changes, played once it is on screen. A part of its own, so it is
 *  there from its first render, as `useSteps` needs. */
function Changes({
  title,
  hint,
  children,
}: {
  title: string;
  hint: string;
  children: (step: number) => ReactNode;
}) {
  const t = useT();
  const { box, step, replay } = useSteps(WAITS);
  return (
    <section ref={box}>
      <h3 className="mb-2 flex flex-wrap items-center gap-x-2.5 text-[13px] font-semibold">
        <span>{title}</span>
        {hint && <span className="font-normal text-ink-2">{hint}</span>}
        <span className="flex-1" />
        <button type="button" className="ss-ex-replay !h-6 !px-0 !font-normal" onClick={replay}>
          <RotateCcw size={12} aria-hidden="true" />
          {t('instructions.who.again')}
        </button>
      </h3>
      {children(step)}
    </section>
  );
}

function Part({ part }: { part: FilePart }) {
  const t = useT();
  const [all, setAll] = useState(false);
  const lines = part.text.split('\n');
  const cut = lines.length > CUT + 2;
  return (
    <section className={part.shared ? 'shared' : ''}>
      <h4 className={part.shared ? 'font-mono' : ''}>{part.shared ?? t('instructions.who.own')}</h4>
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
    return { parts: on && !managedMode(mode) ? whole(text) : fileParts(text, texts) };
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

  const direct = (m: SharedMode) => m === 'symlink' || m === 'import';
  const why = (m: SharedMode) => {
    if (m === 'symlink') return dropsLinks(path) ? t('instructions.warning.goose_link') : '';
    if (m === 'import') return location ? t('instructions.who.why.import') : '';
    if (m === 'copy')
      return !fileLinks
        ? t('instructions.fileLinks.tooltip')
        : modes.length > 1 && !dropsLinks(path)
          ? t('instructions.who.why.copy', { target: who })
          : '';
    return modes.length > 1 && modes[0] !== m ? t('instructions.who.why.write') : '';
  };
  const says = (m: SharedMode) => (
    <span className="text-[13px] leading-5">
      {t(`instructions.who.${direct(m) ? 'now' : 'later'}`, { name, target: who })}
      {why(m) && <span className="block text-ink-2">{why(m)}</span>}
    </span>
  );
  const pass = (m: SharedMode, step: number) => (
    <Pass name={name} who={who} logo={target?.name} direct={direct(m)} step={step} />
  );

  const { problem, note } = use ? readerHint(row, file) : {};
  const modified = use?.status === 'modified';
  const page = (tg: SharedInstructionsTarget) =>
    tg.rider_of
      ? `/targets/${encodeURIComponent(tg.rider_of)}?tab=instructions&tool=${encodeURIComponent(tg.name)}`
      : `/targets/${encodeURIComponent(tg.name)}?tab=instructions`;
  const title = t('instructions.who.page', { target: readerNames(row, t) });
  const after = t('instructions.who.after', { name });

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
        <div role="radiogroup" aria-label={title} className="flex gap-2">
          {WAYS.filter((w) => ways[w].length > 0).map((w) => (
            <button
              key={w}
              type="button"
              role="radio"
              aria-checked={way === w}
              disabled={busy}
              className="ss-way flex-1"
              onClick={() => way !== w && pickWay(w)}
            >
              <span className="pic" dir="ltr" aria-hidden="true">
                {w === 'end' && (
                  <span className="rest own">
                    <Lines widths={[82, 60]} />
                  </span>
                )}
                <span className={w === 'only' ? 'rest' : ''}>
                  {name}
                  <Lines widths={w === 'only' ? [80, 62, 74, 50] : [70]} />
                </span>
                {w === 'top' && (
                  <span className="rest own">
                    <Lines widths={[82, 60, 72]} />
                  </span>
                )}
              </span>
              <span className="flex items-center gap-2 text-[13px] font-semibold">
                <span className={`ss-chk rad ${way === w ? 'on' : ''}`} aria-hidden="true" />
                <span className="min-w-0 [overflow-wrap:anywhere]">
                  {t(`instructions.who.way.${w}`, { name })}
                </span>
              </span>
            </button>
          ))}
        </div>
      )}

      {on && (
        <Changes title={after} hint={modes.length > 1 ? t('instructions.who.unsure') : ''}>
          {(step) =>
            modes.length > 1 ? (
              <div role="radiogroup" aria-label={after} className="grid gap-2 sm:grid-cols-2">
                {modes.map((m, i) => (
                  <button
                    key={m}
                    type="button"
                    role="radio"
                    aria-checked={mode === m}
                    disabled={busy}
                    className="ss-way !gap-1 !p-3"
                    onClick={() => mode !== m && onMode(m)}
                  >
                    {pass(m, step)}
                    <span className="mt-2 flex items-center gap-2">
                      <span className={`ss-chk rad ${mode === m ? 'on' : ''}`} aria-hidden="true" />
                      <span className="font-mono text-[13px] font-semibold">{m}</span>
                      {i === 0 && (
                        <span className="ss-tag ok">{t('instructions.convert.recommended')}</span>
                      )}
                    </span>
                    {says(m)}
                  </button>
                ))}
              </div>
            ) : (
              <div className="ss-way !flex-row flex-wrap items-center !gap-x-[18px] !p-3">
                <span className="min-w-0 flex-[0_1_270px]">{pass(mode, step)}</span>
                <span className="flex min-w-0 flex-[1_1_160px] flex-col gap-1">
                  <span className="font-mono text-[13px] font-semibold">{mode}</span>
                  {says(mode)}
                </span>
              </div>
            )
          }
        </Changes>
      )}

      <article className="ss-whose" aria-label={shortenHome(path)}>
        <header>
          <FileText size={14} className="shrink-0 text-ink-3" aria-hidden="true" />
          <span className="min-w-0 flex-1 [overflow-wrap:anywhere]">{shortenHome(path)}</span>
          {on && !replaced && fresher.parts.length > 0 && (
            <span className="shrink-0 font-[family-name:var(--f)] font-semibold text-link">
              {t(`instructions.who.is.${blockMode(mode) ? 'block' : mode}`, { name })}
            </span>
          )}
        </header>
        {fresher.parts.map((part, i) => (
          <Part key={`${part.shared ?? ''}:${i}`} part={part} />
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
      {target && (
        <p className="flex flex-wrap items-center gap-x-2.5 text-[13px] text-ink-2">
          {t('instructions.peek.open')}
          {[target, ...row.riders].map((tg) => (
            <Link key={tg.name} to={page(tg)} className="ss-more inline-flex min-h-6 items-center">
              {labelNames([tg], t)}
            </Link>
          ))}
        </p>
      )}
    </div>
  );
}
