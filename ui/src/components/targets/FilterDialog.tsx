import { useRef, useState } from 'react';
import type { KeyboardEvent, PointerEvent } from 'react';
import { Plus, Search, X } from 'lucide-react';
import type { SyncMatrixEntry } from '../../api/client';
import { plural, useT } from '../../i18n';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import Spinner from '../Spinner';
import Switch from '../Switch';
import { InfoTip } from '../mcp/ProjectSectionHead';
import { Highlight, NAMES, TargetLinks } from './FilterSection';
import {
  isGlob,
  isValidPattern,
  liveEntry,
  mergeablePrefix,
  patternMatches,
  patternName,
  previewReason,
  rowAction,
  searchEntries,
  suggestRules,
} from './targetView';
import type { FilterFeedback } from './useFilterFeedback';

type Filters = { include: string[]; exclude: string[] };

interface Props {
  kind: 'skill' | 'agent';
  include: string[];
  exclude: string[];
  /** Edits the page's draft as they happen, so the preview behind the dialog keeps up */
  onChange: (next: Filters) => void;
  /** Preview rows of this kind; undefined until the preview loads */
  entries: SyncMatrixEntry[] | undefined;
  /** Why the preview failed to load */
  error?: Error | null;
  /** Symlink mode links the whole folder: rules can go, but none can be added */
  symlink: boolean;
  feedback: FilterFeedback;
  onClose: () => void;
}

/**
 * The rules on the left, what they let through on the right. Edits go to the page draft live;
 * cancel puts back the rules the dialog opened with.
 */
export default function FilterDialog({
  kind,
  include,
  exclude,
  onChange,
  entries,
  error,
  symlink,
  feedback,
  onClose,
}: Props) {
  const t = useT();
  const [opened] = useState<Filters>({ include, exclude });
  const [query, setQuery] = useState('');
  const part = kind === 'agent' ? 'agents' : 'skills';
  const title = t(`targetDetail.filter.title.${part}`);
  const help = [
    t('targetDetail.help.wildcards'),
    ...(kind === 'agent' ? [] : [t('targetDetail.help.nested')]),
    t('targetDetail.help.order'),
    ...(kind === 'agent' ? [] : [t('targetDetail.help.declared')]),
  ].join(' ');
  // A rule under the pointer when the dialog goes would keep its rows lit on the page.
  const close = () => {
    feedback.setLit('');
    onClose();
  };
  const cancel = () => {
    onChange(opened);
    close();
  };
  // The preview trails the rules by a request; the rows answer from the rules at once.
  const rows = entries?.map((e) => liveEntry(e, include, exclude));
  const names = rows?.map(patternName);
  const shown = rows && searchEntries(rows, query);
  const synced = rows?.filter((e) => e.status === 'synced').length ?? 0;
  const { lit, changed } = feedback;

  return (
    <DialogShell open onClose={cancel} padding="none" maxWidth="4xl" ariaLabel={title}>
      <DialogHeader
        title={
          <span className="inline-flex items-center gap-1.5">
            {title}
            <InfoTip hint={help} />
          </span>
        }
        onClose={cancel}
      />
      <div className="ruled flex min-h-0 flex-col md:h-[560px] md:flex-row">
        <div className="db md:w-[340px] md:shrink-0 md:[border-right:var(--sep)]">
          {(['include', 'exclude'] as const).map((side) => (
            <RuleField
              key={side}
              side={side}
              kind={kind}
              patterns={side === 'include' ? include : exclude}
              onChange={(next) =>
                onChange(
                  side === 'include' ? { include: next, exclude } : { include, exclude: next },
                )
              }
              names={names}
              locked={symlink}
              feedback={feedback}
            />
          ))}
        </div>
        <div className="db min-w-0 flex-1">
          {symlink ? (
            <div className="ss-note inf">
              <span className="flex-1">{t('targetDetail.symlinkNoFilters')}</span>
            </div>
          ) : !shown && error ? (
            <div className="ss-note bad">
              <span className="flex-1">{error.message}</span>
            </div>
          ) : !shown ? (
            <div className="flex items-center gap-2 text-[13px] text-ink-2">
              <Spinner size="sm" />
              {t('targetDetail.loadingPreview')}
            </div>
          ) : (
            <>
              <div className="flex items-baseline gap-2">
                <h3 className="text-[13px] font-semibold">{t('targetDetail.filter.result')}</h3>
                <span className="min-w-0 flex-1 truncate text-xs text-ink-3">
                  {t(`targetDetail.filter.resultHint.${part}`)}
                </span>
                <span className="shrink-0 text-xs text-ink-3 tabular-nums">
                  {t('targetDetail.filter.count', { synced, total: rows.length })}
                </span>
              </div>
              <div className="flex items-center gap-3">
                <label className="ss-inp h-[34px] min-w-0 flex-1">
                  <Search size={14} className="shrink-0 text-ink-3" />
                  <input
                    type="search"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                    onKeyDown={(e) => {
                      // Esc clears the search; only an empty one lets the dialog close.
                      if (e.key === 'Escape' && query) {
                        e.preventDefault();
                        setQuery('');
                      }
                    }}
                    placeholder={t(`targetDetail.search.${part}`)}
                    aria-label={t(`targetDetail.search.${part}`)}
                  />
                </label>
              </div>
              <div className="ss-list">
                {shown.length === 0 && (
                  <p className="px-4 py-3 text-[13px] text-ink-3">
                    {query.trim()
                      ? t('targetDetail.searchNoMatches', { query: query.trim() })
                      : t(`projects.preview.none.${part}`)}
                  </p>
                )}
                {shown.map((e) => {
                  const name = patternName(e);
                  const on = e.status === 'synced';
                  // A skipped row is off and stays off when excluded, so a switch would not move.
                  const act = e.status === 'skipped' ? null : rowAction(e, include, exclude);
                  const tint = changed.has(e.skill)
                    ? 'ss-chg'
                    : lit && patternMatches(lit, name)
                      ? 'ss-lit'
                      : '';
                  return (
                    <div key={e.skill} className={`ss-r ss-fr !min-h-[44px] !py-1 ${tint}`}>
                      <span
                        className={`min-w-0 flex-1 truncate font-mono text-[13px] font-semibold ${on ? '' : 'text-ink-2'}`}
                      >
                        <Highlight text={name} query={query} />
                      </span>
                      {/* A rule that names the row itself says nothing the off switch doesn't. */}
                      {!on && !(e.status === 'excluded' && e.reason === name) && (
                        <span className="max-w-[45%] truncate text-xs text-ink-3">
                          {previewReason(t, e, include.length > 0)}
                        </span>
                      )}
                      <Switch
                        checked={on}
                        disabled={!act}
                        className="shrink-0"
                        aria-label={t('targetDetail.filter.switch', { name })}
                        onChange={() => act && onChange(act.next)}
                      />
                    </div>
                  );
                })}
              </div>
            </>
          )}
        </div>
      </div>
      <div className="df">
        <span className="flex-1 text-xs text-ink-3">{t('targetDetail.filter.saveNote')}</span>
        <Button variant="ghost" onClick={cancel}>
          {t('common.cancel')}
        </Button>
        <Button onClick={close}>{t('targetDetail.filter.done')}</Button>
      </div>
    </DialogShell>
  );
}

function RuleField({
  side,
  kind,
  patterns,
  onChange,
  names,
  locked,
  feedback,
}: {
  side: 'include' | 'exclude';
  kind: 'skill' | 'agent';
  patterns: string[];
  onChange: (next: string[]) => void;
  names: string[] | undefined;
  locked: boolean;
  feedback: FilterFeedback;
}) {
  const t = useT();
  const [draft, setDraft] = useState('');
  const [open, setOpen] = useState(false);
  // Nothing is picked until an arrow key picks it, so Enter adds what was typed.
  const [active, setActive] = useState(-1);
  const [invalid, setInvalid] = useState(false);
  const field = useRef<HTMLInputElement>(null);
  const { lit, setLit } = feedback;
  const part = kind === 'agent' ? 'agents' : 'skills';
  const id = `filter-${side}`;
  const options = open ? suggestRules(draft, names, patterns) : [];
  const merge = names && mergeablePrefix(patterns, names);
  // Touch screens send a pointer enter on tap; only a mouse hovers.
  const hover = (p: string) => (e: PointerEvent) => e.pointerType === 'mouse' && setLit(p);

  const add = (value: string) => {
    const v = value.trim();
    // The server turns down the whole preview over a pattern it cannot read, so it stays in the field.
    if (v && !isValidPattern(v)) return setInvalid(true);
    if (v && !patterns.includes(v)) onChange([...patterns, v]);
    setDraft('');
    setActive(-1);
  };
  // The button pressed goes with what it changed; the field keeps the focus inside the dialog.
  const replace = (next: string[]) => {
    setLit('');
    onChange(next);
    field.current?.focus();
  };
  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      if (!options.length) return;
      e.preventDefault();
      const n = options.length;
      setActive(e.key === 'ArrowDown' ? (active + 1) % n : active <= 0 ? n - 1 : active - 1);
    } else if (e.key === 'Enter' && draft.trim()) {
      e.preventDefault();
      add(options[active]?.value ?? draft);
    } else if (e.key === 'Escape' && options.length) {
      // Close the suggestions, not the dialog.
      e.preventDefault();
      setOpen(false);
    }
  };

  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-baseline gap-1.5 text-xs text-ink-3">
        <label htmlFor={id} className="text-[13px] font-semibold text-ink">
          {t(`targetDetail.${side}`)}
        </label>
        {patterns.length > 0 && <span className="font-semibold">{patterns.length}</span>}
        <span>· {t(`targetDetail.${side}Short`)}</span>
        {patterns.length >= 2 && (
          <button type="button" className="ss-more ml-auto text-xs" onClick={() => replace([])}>
            {t('targetDetail.filter.clear')}
          </button>
        )}
      </div>
      <div className="ss-inp !h-auto flex-col !items-stretch !gap-0 overflow-hidden !p-0">
        {patterns.map((p) => {
          const glob = isGlob(p);
          // Unknown until the preview loads.
          const count = names?.filter((n) => patternMatches(p, n)).length;
          return (
            <div
              key={p}
              className={`ss-rule ${lit === p ? 'hot' : ''}`}
              onPointerEnter={hover(p)}
              onPointerLeave={() => setLit('')}
            >
              <span
                dir="ltr"
                className="min-w-0 flex-1 truncate font-mono text-[12px] rtl:text-right"
              >
                {p}
              </span>
              {count === 0 ? (
                <span className="ss-tag warn shrink-0 !font-sans">
                  {t(`targetDetail.pattern.noMatch.${part}`)}
                </span>
              ) : (
                glob &&
                count !== undefined && (
                  <span className="shrink-0 text-[11px] font-semibold text-ink-3">
                    {t(plural('targetDetail.pattern.matches', count), { count })}
                  </span>
                )
              )}
              <button
                type="button"
                className="ss-ib !h-[26px] !w-[26px] shrink-0 text-ink-3"
                aria-label={t('targetDetail.removePattern', { pattern: p })}
                onClick={() => replace(patterns.filter((x) => x !== p))}
                onFocus={() => setLit(p)}
                onBlur={() => setLit('')}
              >
                <X size={12} />
              </button>
            </div>
          );
        })}
        <div className="flex h-[34px] items-center gap-2 px-2.5 text-ink-3">
          <Plus size={13} className="shrink-0" />
          <input
            id={id}
            role="combobox"
            aria-expanded={options.length > 0}
            aria-controls={`${id}-options`}
            aria-activedescendant={
              active >= 0 && options.length ? `${id}-option-${active}` : undefined
            }
            aria-invalid={invalid || undefined}
            aria-describedby={invalid ? `${id}-invalid` : undefined}
            autoComplete="off"
            className="h-full min-w-0 flex-1 bg-transparent font-mono text-[12px] text-ink outline-none"
            ref={field}
            value={draft}
            placeholder={t('targetDetail.addPattern')}
            disabled={locked}
            onChange={(e) => {
              setDraft(e.target.value);
              setOpen(true);
              setActive(-1);
              setInvalid(false);
            }}
            onFocus={() => setOpen(true)}
            onBlur={() => {
              setOpen(false);
              add(draft);
            }}
            onKeyDown={onKeyDown}
          />
        </div>
        {options.length > 0 && (
          <ul id={`${id}-options`} role="listbox" className="p-1 [border-top:var(--sep)]">
            {options.map((o, i) => (
              <li
                key={o.value}
                id={`${id}-option-${i}`}
                role="option"
                aria-selected={i === active}
                className={`flex h-8 cursor-pointer items-center gap-2 rounded-[var(--r-in)] px-2 font-mono text-[12px] ${i === active ? 'bg-sel text-[var(--sel-ink)]' : 'text-ink-2'}`}
                // Keep the focus in the field, which a blur would close.
                onMouseDown={(e) => {
                  e.preventDefault();
                  add(o.value);
                }}
                onMouseEnter={() => setActive(i)}
              >
                {o.pattern && <span className="ss-tag shrink-0 !font-sans">pattern</span>}
                <span className="min-w-0 flex-1 truncate">
                  <Highlight text={o.value} query={o.pattern ? '' : draft} />
                </span>
                {o.count !== undefined && (
                  <span className="shrink-0 font-sans text-[11px] font-semibold text-ink-3">
                    {t(plural('targetDetail.pattern.matches', o.count), { count: o.count })}
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}
      </div>
      {invalid && (
        <p id={`${id}-invalid`} className="text-xs text-bad" role="alert">
          {t('targetDetail.filter.invalid')}
        </p>
      )}
      {merge && (
        <div className="ss-note !items-center !py-2.5">
          <div className="flex min-w-0 flex-1 flex-col gap-0.5 text-xs leading-normal">
            <TargetLinks
              sentence={t('targetDetail.filter.mergeHint', { count: merge.count, pattern: NAMES })}
              names={[`${merge.prefix}*`]}
              renderName={(n) => <code className="font-mono text-ink">{n}</code>}
            />
            <span className="text-ink-3">{t(`targetDetail.filter.mergeNote.${part}`)}</span>
          </div>
          <Button variant="link" size="sm" className="shrink-0" onClick={() => replace(merge.next)}>
            {t('targetDetail.filter.merge')}
          </Button>
        </div>
      )}
    </div>
  );
}
