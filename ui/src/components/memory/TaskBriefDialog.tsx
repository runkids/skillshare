import { useEffect, useId, useLayoutEffect, useMemo, useRef, useState } from 'react';
import type { RefObject } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { ClipboardList, Info, Pin } from 'lucide-react';
import { ApiError, api } from '../../api/client';
import { useHeightMotion } from '../../hooks/useHeightMotion';
import { useSettled } from '../../hooks/useSettled';
import { useTooltip } from '../../hooks/useTooltip';
import { formatNumber, plural, useI18n, withoutIsolates } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import { Checkbox } from '../Checkbox';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { Textarea } from '../Input';
import Reveal from '../Reveal';
import SegmentedControl from '../SegmentedControl';
import { PasteText } from './PasteDialog';
import {
  BRIEF_BUDGETS,
  briefNotes,
  briefOmission,
  leftOut,
  briefParts,
  charCount,
  searchErrorMessage,
  skippedNotes,
  topicAbove,
} from './memoryView';

const LARGEST = BRIEF_BUDGETS[BRIEF_BUDGETS.length - 1];
// Stands where the count goes in the usage sentence, so the count can be set apart in any language.
const COUNT = '\uE000';

/** The notes about a task, as text to paste into a tool that does not read them by itself. */
export default function TaskBriefDialog({ onClose }: { onClose: () => void }) {
  const { t, locale } = useI18n();
  const n = (value: number) => formatNumber(value, locale);
  const sizeId = useId();
  const notesId = useId();
  const noMatchId = useId();
  const [task, setTask] = useState('');
  const [budget, setBudget] = useState<number>(BRIEF_BUDGETS[0]);
  // What was unchecked belongs to the task it was unchecked under.
  const [unchecked, setUnchecked] = useState<{ task: string; keys: string[] }>({
    task: '',
    keys: [],
  });
  const query = task.trim();
  // Each request reads every note, so it waits for a pause in the typing.
  const asked = useSettled(query);
  const exclude = useMemo(
    () => (unchecked.task === asked ? [...unchecked.keys].sort() : []),
    [unchecked, asked],
  );
  const result = useQuery({
    queryKey: queryKeys.memory.brief(asked, budget, false, exclude),
    // The task and the size travel with the text: an old text stays on screen, with its own
    // numbers, while the next one loads.
    queryFn: async ({ signal }) => ({
      ...(await api.briefMemory(asked, budget, false, exclude, signal)),
      task: asked,
      budget,
    }),
    enabled: asked !== '',
    placeholderData: keepPreviousData,
    // Agents edit the notes on disk: a brief is made fresh each time.
    staleTime: 0,
    // Too much in Pinned stays too much.
    retry: false,
  });
  const { error, isFetching, isPlaceholderData } = result;
  const data = query ? result.data : undefined;
  const { notes, parts } = useMemo(() => {
    const all = data ? briefNotes(data) : '';
    // Each note is its own block, so one that is found, checked or unchecked moves and the others stay.
    return { notes: all, parts: data && all ? briefParts(data, all) : [] };
  }, [data]);
  // The task goes out as it was typed or pasted, its indentation and blank lines too: only the
  // search leaves the blanks around it out. A text still on screen for another task keeps that one.
  const head = data
    ? withoutIsolates(t('memory.brief.head', { task: data.task === query ? task : data.task }))
    : '';
  const text = notes ? `${head}\n\n${notes}` : '';
  // Kept between renders: a block that stays is the same element, and only a new one moves.
  const shown = useMemo(
    () =>
      new Map(
        parts.map((part) => [
          part.key,
          <BriefBlock key={part.key} text={part.text} whole={part.key === 'all'} />,
        ]),
      ),
    [parts],
  );
  // An unchecked note has no text any more; its closed block is what shrinks away.
  const blocks = shown.has('all')
    ? ['all']
    : (data?.sections ?? []).filter((s) => shown.has(s.key) || s.excluded).map((s) => s.key);
  const ready = asked === query && !error && !isFetching && !isPlaceholderData && !!text;

  const pinned = data?.sections.some((section) => section.kind === 'pinned');
  const matches = data?.sections.filter((section) => section.kind === 'match') ?? [];
  const list = useHeightMotion<HTMLUListElement>(data);
  useRowMotion(list, data);
  // A note that joins a list already on screen comes in by itself; the list's own height moves for
  // the rest. A list that opens is moved by its Reveal, so its first notes stay still in it. A row
  // that stays is the same element: it keeps its focus and does not move again.
  const keys = matches.map((section) => section.key).join('\n');
  const [rows, setRows] = useState({ keys: '', fresh: new Set<string>() });
  if (rows.keys !== keys) {
    const before = new Set(rows.keys ? rows.keys.split('\n') : []);
    setRows({
      keys,
      fresh: new Set(
        before.size ? matches.filter((s) => !before.has(s.key)).map((s) => s.key) : [],
      ),
    });
  }
  // The notes that get copied, without the line about the task above them.
  const used = charCount(notes);
  const usage = t('memory.brief.usage', { used: COUNT, budget: n(data?.budget ?? 0) }).split(COUNT);
  const noRoom = matches.filter((section) => briefOmission(section) === 'noRoom').length;
  const { sensitive, inactive: skipped } = skippedNotes(data?.skipped);
  // Notes a brief never holds, whatever the task says.
  const retired = data
    ? [
        data.archived > 0 &&
          t(plural('memory.brief.archivedOut', data.archived), { count: n(data.archived) }),
        data.superseded > 0 &&
          t(plural('memory.brief.supersededOut', data.superseded), { count: n(data.superseded) }),
        skipped > 0 && t(plural('memory.brief.skippedOut', skipped), { count: n(skipped) }),
      ]
        .filter(Boolean)
        .join(' ')
    : '';
  const left = leftOut(data?.left_out).all;
  // The answer for another task starts at its top: its notes and its text, wherever the last ones
  // were left. Checking a note or changing the size keeps the task, and so the place.
  const rest = useRef<HTMLDivElement>(null);
  const answered = data?.task;
  useLayoutEffect(() => {
    const box = rest.current;
    if (!box) return;
    for (const el of [box, ...box.querySelectorAll('.res, .r, .r [role="region"]')]) {
      el.scrollTop = 0;
    }
  }, [answered]);
  const toggle = (key: string, on: boolean) => {
    setUnchecked((prev) => {
      const keys = prev.task === query ? prev.keys.filter((k) => k !== key) : [];
      return { task: query, keys: on ? keys : [...keys, key] };
    });
  };

  const failure =
    query && error
      ? error instanceof ApiError && error.code === 'memory_brief_pins_over_budget'
        ? // A larger size may hold them; the largest cannot.
          t(budget < LARGEST ? 'memory.brief.pinsOverSize' : 'memory.brief.pinsOver', {
            count: error.params?.chars as string,
            index: error.params?.index as string,
          })
        : searchErrorMessage(error, t)
      : '';

  return (
    // One height from the start: the task and its notes on the left, the text they make on the
    // right, so nothing moves the field while typing. The field, the size and the count stay in
    // place and only the notes under them scroll. In a narrow window it is one column: the same
    // three stay on top while the notes and the text scroll under them.
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      maxWidth="5xl"
      ariaLabel={t('memory.brief.title')}
      className="ss-mem max-md:h-[calc(100dvh-2rem)] md:h-[min(600px,calc(100dvh-2rem))]"
    >
      <DialogHeader title={t('memory.brief.title')} onClose={onClose} />
      <div className="ss-pair ss-brief flex-1">
        <div className="top">
          <Textarea
            autoFocus
            dir="auto"
            rows={2}
            label={t('memory.brief.next')}
            placeholder={t('memory.brief.nextPlaceholder')}
            // Two lines to start with, growing to about six, then it scrolls.
            className="field-sizing-content !min-h-[calc(2lh+20px)] max-h-[calc(6lh+20px)]"
            value={task}
            onChange={(e) => {
              setTask(e.target.value);
              setUnchecked({ task: '', keys: [] });
            }}
          />
          {/* Always in reach: when the pinned notes alone are too long, a larger size is the way out. */}
          <div className="flex flex-wrap items-center gap-x-3 gap-y-2.5">
            <span id={sizeId} className="text-[12.5px] font-medium text-ink-2">
              {t('memory.brief.size')}
            </span>
            <SegmentedControl
              labelledBy={sizeId}
              value={String(budget)}
              onChange={(value) => setBudget(Number(value))}
              options={BRIEF_BUDGETS.map((size) => ({ value: String(size), label: n(size) }))}
            />
            {data && !failure && (
              <div className="ms-auto flex min-w-[150px] flex-1 flex-col gap-1.5 sm:max-w-[240px]">
                <span className="sr-only" aria-live="polite">
                  {t('memory.brief.usage', { used: n(used), budget: n(data.budget) })}
                </span>
                {/* The count is always the real one; a new one only settles into place. */}
                <span
                  className="text-[12px] leading-tight text-ink-3 tabular-nums sm:text-end"
                  aria-hidden="true"
                >
                  {usage[0]}
                  <span key={used} className="inline-block animate-fade-in font-semibold text-ink">
                    {n(used)}
                  </span>
                  {usage[1]}
                </span>
                <span className="ss-prog" aria-hidden="true">
                  <i style={{ width: `${Math.min(100, (used / data.budget) * 100)}%` }} />
                </span>
              </div>
            )}
          </div>
        </div>
        <div ref={rest} className="rest">
          <div className="res">
            {/* Each block grows in and shrinks away, and the space around it with it. A message waits out the
            delay of the results it replaces, or the dialog would grow before it shrinks. */}
            {/* Each takes its own height only: Reveal's class would also share out the room left. */}
            <Reveal open={!!failure} className="!grow-0 shrink-0">
              <div className="ss-note bad mt-0.5 mb-[18px]" role="alert">
                <span className="flex-1">{failure}</span>
              </div>
            </Reveal>
            {/* In the open, not behind the mark: a pinned rule may be among them. */}
            <Reveal open={!failure && sensitive > 0} className="!grow-0 shrink-0">
              <div className="ss-note warn mt-0.5 mb-[18px]" role="status">
                <span className="flex-1">
                  {t(plural('memory.sensitiveOut', sensitive), { count: n(sensitive) })}
                </span>
              </div>
            </Reveal>
            <Reveal
              open={!failure && !!data && matches.length === 0}
              className="!grow-0 shrink-0 delay-100"
            >
              <div
                className="flex flex-col gap-1 pt-0.5 pb-[18px] text-[13px] leading-relaxed"
                role="status"
              >
                <p className="font-semibold [overflow-wrap:anywhere]">
                  <span id={noMatchId}>
                    {t('memory.brief.noMatch', { task: data?.task ?? '' })}
                  </span>
                  {retired && (
                    <>
                      {' '}
                      <BriefInfo labelledBy={noMatchId} text={retired} />
                    </>
                  )}
                </p>
                {left > 0 && (
                  <p className="text-ink-2">
                    {t(plural('memory.recall.leftOut', left), { count: n(left) })}
                  </p>
                )}
                <p className="text-ink-2">
                  {t(pinned ? 'memory.brief.noMatchPinned' : 'memory.brief.noMatchNothing')}
                </p>
              </div>
            </Reveal>
            <Reveal open={!failure && matches.length > 0} className="!grow-0 shrink-0">
              <div className="flex flex-col gap-2 pt-0.5 pb-[18px]">
                {/* What the list is and what it leaves out, said once, beside its name. */}
                <div className="flex items-center gap-1.5">
                  <h3 id={notesId} className="text-[13px] font-semibold">
                    {t('memory.brief.notes')}
                  </h3>
                  <BriefInfo
                    labelledBy={notesId}
                    text={[t('memory.brief.likely'), retired].filter(Boolean).join('\n')}
                  />
                </div>
                <ul ref={list} className="ss-list !shadow-none">
                  {matches.map((section) => {
                    const on = !exclude.includes(section.key);
                    const name = section.heading || section.path;
                    const above = topicAbove(section.topic, section.heading);
                    const matched = section.matched ?? [];
                    // A box just checked again has no reason until its answer comes.
                    const why = !on
                      ? 'unchecked'
                      : section.excluded
                        ? undefined
                        : briefOmission(section);
                    return (
                      <li
                        key={section.key}
                        data-row={section.key}
                        className={`ss-r !min-h-[44px] !items-start !gap-2.5 !px-3 !py-2 ${rows.fresh.has(section.key) ? 'new' : ''}`}
                      >
                        <Checkbox
                          hideLabel
                          size="sm"
                          className="mt-0.5"
                          label={`${name} ${section.path}`}
                          checked={on}
                          onChange={(checked) => toggle(section.key, checked)}
                        />
                        <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                          <span className="flex flex-wrap items-baseline gap-x-2">
                            <span className="min-w-0 text-[13px] font-semibold [overflow-wrap:anywhere]">
                              <bdi>{name}</bdi>
                            </span>
                            {above && (
                              <span className="text-[12px] text-ink-3 [overflow-wrap:anywhere]">
                                <bdi>{above}</bdi>
                              </span>
                            )}
                          </span>
                          <span className="flex flex-wrap gap-x-2.5 text-[11.5px] text-ink-3 [overflow-wrap:anywhere]">
                            <bdi className="font-mono">
                              {section.path}:{section.start}-{section.end}
                            </bdi>
                            <span>
                              {t(plural('memory.brief.chars', section.chars), {
                                count: n(section.chars),
                              })}
                            </span>
                            {matched.length > 0 && (
                              <span>
                                {t('memory.brief.matched', {
                                  terms: matched.join(t('instructions.shared.listSep')),
                                })}
                              </span>
                            )}
                          </span>
                        </span>
                        {why === 'noRoom' && (
                          <span className="ss-st warn">{t('memory.brief.noRoom')}</span>
                        )}
                        {why === 'unchecked' && (
                          <span className="ss-st off">{t('memory.brief.unchecked')}</span>
                        )}
                      </li>
                    );
                  })}
                  {pinned && (
                    <li data-row="" className="ss-r !min-h-[38px] !gap-2.5 !px-3 !py-1.5">
                      <Pin size={14} className="mx-[2px] shrink-0 text-ink-3" />
                      <span className="min-w-0 flex-1 text-[13px] font-semibold">Pinned</span>
                      <span className="text-[12px] text-ink-3">{t('memory.brief.pinned')}</span>
                    </li>
                  )}
                </ul>
                <div className="text-[12px] leading-[1.55] text-ink-3">
                  <Reveal open={noRoom > 0}>
                    <p className="text-ink-2" role="status">
                      {t(plural('memory.brief.noRoomCount', noRoom), { count: n(noRoom) })}{' '}
                      {t(
                        data && data.budget < LARGEST
                          ? 'memory.brief.larger'
                          : 'memory.brief.uncheck',
                      )}
                    </p>
                  </Reveal>
                </div>
              </div>
            </Reveal>
          </div>
          <div className="r">
            {!failure && text ? (
              // What is copied is always what the fields ask for.
              <PasteText
                fill
                title={t('memory.brief.pane')}
                copyLabel={t('memory.brief.copy')}
                value={text}
                ready={ready}
              >
                <p className="mb-4 text-ink-2">{head}</p>
                {blocks.map((key) => (
                  <Reveal key={key} open={shown.has(key)}>
                    {shown.get(key)}
                  </Reveal>
                ))}
              </PasteText>
            ) : (
              <div className="flex flex-col items-center justify-center gap-3 px-8 py-10 text-center text-ink-3 !flex-1">
                <ClipboardList size={28} strokeWidth={1.5} aria-hidden="true" />
                {!failure && !data && (
                  <p className="max-w-[280px] text-[13px] leading-relaxed">
                    {t('memory.brief.paneEmpty')}
                  </p>
                )}
              </div>
            )}
          </div>
        </div>
      </div>
    </DialogShell>
  );
}

const ROW_MOVE = 'brief-row';

/**
 * A row that stays in the list glides to its new place when others join or leave above it, instead
 * of jumping there: the length and curve of the list's own height, so the two move as one. Only
 * rows marked `data-row` in this list, by that key. A move cut short goes on from where the row is.
 * The moving row is drawn over the ones coming in, so they do not show through it.
 */
function useRowMotion(list: RefObject<HTMLElement | null>, content: unknown) {
  const last = useRef<{ el: HTMLElement; tops: Map<string, number> } | null>(null);
  useLayoutEffect(() => {
    const el = list.current;
    if (!el) return;
    const before = last.current?.el === el ? last.current.tops : undefined;
    const tops = new Map<string, number>();
    last.current = { el, tops };
    const still =
      typeof el.animate !== 'function' ||
      window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
    let surface = '';
    for (const row of el.children) {
      const key = row instanceof HTMLElement ? row.dataset.row : undefined;
      if (!(row instanceof HTMLElement) || key === undefined) continue;
      // Where the row is laid out in the list: a move in progress does not change it.
      const top = row.offsetParent === el ? row.offsetTop : row.offsetTop - el.offsetTop;
      tops.set(key, top);
      const from = before?.get(key);
      if (still || from === undefined) continue;
      const moving = row.getAnimations().find((a) => a.id === ROW_MOVE);
      const offset = moving ? new DOMMatrixReadOnly(getComputedStyle(row).transform).m42 : 0;
      moving?.cancel();
      const shift = from + offset - top;
      if (Math.abs(shift) < 1) continue;
      const clear = getComputedStyle(row).backgroundColor === 'rgba(0, 0, 0, 0)';
      if (clear) surface ||= getComputedStyle(el).backgroundColor;
      row.animate(
        {
          transform: [`translateY(${shift}px)`, 'translateY(0)'],
          zIndex: [1, 1],
          ...(clear && { backgroundColor: [surface, surface] }),
        },
        { id: ROW_MOVE, duration: 250, easing: 'cubic-bezier(0.3, 0.7, 0.3, 1)' },
      );
    }
  }, [list, content]);
}

/**
 * A small mark beside a heading that says more about it: on hover, on keyboard focus and on a tap.
 * The heading names the button and the text describes it, so a screen reader has both without the tip.
 */
function BriefInfo({ labelledBy, text }: { labelledBy: string; text: string }) {
  const textId = useId();
  const { handlers, tip } = useTooltip({
    // A light card, as the dialog it stands in. Its text wraps in a narrow column, and inside the
    // window on a phone.
    content: (
      <span className="block max-w-[min(20rem,calc(100vw-48px))] leading-[1.55] font-normal text-ink-2">
        {text}
      </span>
    ),
    card: true,
  });
  const hide = handlers.onBlur;
  const open = Boolean(tip);
  // Whether the press that ends in this click found the tip open, and so put it away.
  const closed = useRef(false);
  // The tip stays where it was placed, so it goes when anything under it scrolls. Escape puts the
  // tip away first and is used up by it; the dialog closes on the next one.
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return;
      e.preventDefault();
      hide();
    };
    window.addEventListener('scroll', hide, true);
    window.addEventListener('keydown', onKey, true);
    return () => {
      window.removeEventListener('scroll', hide, true);
      window.removeEventListener('keydown', onKey, true);
    };
  }, [open, hide]);
  return (
    <>
      <button
        type="button"
        aria-labelledby={labelledBy}
        aria-describedby={textId}
        className="relative inline-flex size-[18px] shrink-0 cursor-help items-center justify-center rounded-full align-[-3px] text-ink-3 transition-colors after:absolute after:-inset-2 hover:text-ink-2 focus-visible:text-ink-2"
        {...handlers}
        onMouseDown={() => {
          closed.current = open;
          hide();
        }}
        // A tap has no hover: it brings the tip up, and the next one puts it away.
        onClick={(e) => {
          if (!closed.current) handlers.onMouseEnter(e);
          closed.current = false;
        }}
      >
        <Info size={14} aria-hidden="true" />
      </button>
      <span id={textId} className="sr-only">
        {text}
      </span>
      {tip}
    </>
  );
}

/**
 * One note of the text, set apart from the next. Its first line says where it comes from and stands
 * out; the text itself is the copied one, character for character. `whole` is the text in one piece,
 * when it could not be told apart by note.
 */
function BriefBlock({ text, whole }: { text: string; whole: boolean }) {
  const end = text.indexOf('\n');
  const source = whole ? '' : end < 0 ? text : text.slice(0, end);
  return (
    <div className="pb-2">
      <div className="rounded-[var(--r-inner)] border border-line bg-surface px-3.5 py-2.5">
        {source && (
          <span dir="ltr" className="font-mono text-[12px] font-semibold">
            {source}
          </span>
        )}
        {text.slice(source.length)}
      </div>
    </div>
  );
}
