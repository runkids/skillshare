import { useMemo, useState } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Pin } from 'lucide-react';
import { ApiError, api } from '../../api/client';
import { useHeightMotion } from '../../hooks/useHeightMotion';
import { useSettled } from '../../hooks/useSettled';
import { useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import { Checkbox } from '../Checkbox';
import { Input } from '../Input';
import Reveal from '../Reveal';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import PasteDialog, { PasteText } from './PasteDialog';
import { briefNotes, briefParts } from './memoryView';

// The most the server takes. A search finds only a few passages, so they nearly always fit.
const BUDGET = 20000;

/** The notes about a task, as text to paste into a tool that does not read them by itself. */
export default function TaskBriefDialog({ onClose }: { onClose: () => void }) {
  const t = useT();
  const [task, setTask] = useState('');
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
    queryKey: queryKeys.memory.brief(asked, BUDGET, false, exclude),
    // The task travels with the text: an old text stays on screen while the next one loads.
    queryFn: async ({ signal }) => ({
      ...(await api.briefMemory(asked, BUDGET, false, exclude, signal)),
      task: asked,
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
  const head = data ? t('memory.brief.head', { task: data.task }) : '';
  const text = notes ? `${head}\n\n${notes}` : '';
  const shown = new Map(parts.map((part) => [part.key, part.text]));
  // An unchecked note has no text any more; its closed block is what shrinks away.
  const blocks = shown.has('all')
    ? ['all']
    : (data?.sections ?? []).filter((s) => shown.has(s.key) || s.excluded).map((s) => s.key);
  const ready = asked === query && !error && !isFetching && !isPlaceholderData && !!text;

  const pinned = data?.sections.some((section) => section.kind === 'pinned');
  const matches = data?.sections.filter((section) => section.kind === 'match') ?? [];
  const list = useHeightMotion<HTMLUListElement>(data);
  const toggle = (key: string, on: boolean) => {
    setUnchecked((prev) => {
      const keys = prev.task === query ? prev.keys.filter((k) => k !== key) : [];
      return { task: query, keys: on ? keys : [...keys, key] };
    });
  };

  const failure =
    query && error
      ? error instanceof ApiError && error.code === 'memory_brief_pins_over_budget'
        ? t('memory.brief.pinsOver', { count: error.params?.chars as string })
        : instructionsErrorMessage(error, t)
      : '';

  return (
    // Held near the top: it grows downwards as notes are found, so the field stays put while typing.
    <PasteDialog
      title={t('memory.brief.title')}
      onClose={onClose}
      className="mt-[8dvh] !max-h-[90dvh] self-start"
    >
      <p className="text-[13px] leading-relaxed text-ink-2">{t('memory.brief.intro')}</p>
      <Input
        autoFocus
        label={t('memory.brief.next')}
        placeholder={t('memory.brief.nextPlaceholder')}
        value={task}
        onChange={(e) => {
          setTask(e.target.value);
          setUnchecked({ task: '', keys: [] });
        }}
      />
      {/* Each block grows in and shrinks away, its own gap with it. A message waits out the delay of the
          results it replaces, or the dialog would grow before it shrinks. */}
      <Reveal open={!!failure} className="-mt-5">
        <div className="ss-note bad mt-5" role="alert">
          <span className="flex-1">{failure}</span>
        </div>
      </Reveal>
      <Reveal open={!failure && !!data && matches.length === 0} className="-mt-5 delay-100">
        <div className="flex flex-col gap-1 pt-5 text-[13px] leading-relaxed" role="status">
          <p className="font-semibold [overflow-wrap:anywhere]">
            {t('memory.brief.noMatch', { task: data?.task ?? '' })}
          </p>
          <p className="text-ink-2">
            {t(pinned ? 'memory.brief.noMatchPinned' : 'memory.brief.noMatchNothing')}
          </p>
        </div>
      </Reveal>
      <Reveal open={!failure && matches.length > 0} className="-mt-5">
        <div className="flex flex-col gap-2 pt-5">
          <h3 className="text-[13px] font-semibold">{t('memory.brief.notes')}</h3>
          <ul ref={list} className="ss-list max-h-[min(230px,20dvh)] overflow-y-auto !shadow-none">
            {matches.map((section) => {
              const on = !exclude.includes(section.key);
              const name = section.heading || section.path;
              return (
                <li key={section.key} className="ss-r !min-h-[38px] !py-1.5">
                  <Checkbox
                    hideLabel
                    size="sm"
                    label={`${name} ${section.path}`}
                    checked={on}
                    onChange={(checked) => toggle(section.key, checked)}
                  />
                  <span className="min-w-0 flex-1 truncate text-[13px] font-semibold">
                    <bdi>{name}</bdi>
                  </span>
                  <span className="max-w-[45%] truncate font-mono text-[11.5px] text-ink-3">
                    {section.path}
                  </span>
                  {on && !section.included && !section.excluded && (
                    <span className="ss-st warn">{t('memory.brief.noRoom')}</span>
                  )}
                </li>
              );
            })}
            {pinned && (
              <li className="ss-r !min-h-[38px] !py-1.5">
                <Pin size={14} className="mx-[2px] shrink-0 text-ink-3" />
                <span className="min-w-0 flex-1 text-[13px] font-semibold">Pinned</span>
                <span className="text-[12px] text-ink-3">{t('memory.brief.pinned')}</span>
              </li>
            )}
          </ul>
        </div>
      </Reveal>
      <Reveal open={!failure && !!text} className="-mt-5">
        {/* What is copied is always what the fields ask for. */}
        <div className="pt-5">
          <PasteText
            title={t('memory.brief.pane')}
            copyLabel={t('memory.brief.copy')}
            value={text}
            ready={ready}
          >
            <p className="mb-[1lh]">{head}</p>
            {blocks.map((key) => (
              <Reveal key={key} open={shown.has(key)}>
                {shown.get(key)}
              </Reveal>
            ))}
          </PasteText>
        </div>
      </Reveal>
      <Reveal open={!failure && !data} className="-mt-5 delay-100">
        <p className="pt-5 text-[13px] text-ink-3">{t('memory.brief.paneEmpty')}</p>
      </Reveal>
    </PasteDialog>
  );
}
