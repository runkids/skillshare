import { useMemo, useState } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Pin } from 'lucide-react';
import { ApiError, api } from '../../api/client';
import { useSettled } from '../../hooks/useSettled';
import { useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import CopyButton from '../CopyButton';
import { Input } from '../Input';
import Reveal from '../Reveal';
import SplitDialog from '../SplitDialog';
import { instructionsErrorMessage } from '../instructions/instructionsView';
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
  const toggle = (key: string, on: boolean) => {
    setUnchecked((prev) => {
      const keys = prev.task === query ? prev.keys.filter((k) => k !== key) : [];
      return { task: query, keys: on ? keys : [...keys, key] };
    });
  };

  return (
    <SplitDialog
      title={t('memory.brief.title')}
      onClose={onClose}
      pane={
        <div className="flex min-h-0 flex-1 flex-col">
          <h3 className="px-[18px] pt-4 text-[13px] font-semibold">{t('memory.brief.pane')}</h3>
          {query && error ? (
            <div className="p-4">
              <div className="ss-note bad" role="alert">
                <span className="flex-1">
                  {error instanceof ApiError && error.code === 'memory_brief_pins_over_budget'
                    ? t('memory.brief.pinsOver', { count: error.params?.chars as string })
                    : instructionsErrorMessage(error, t)}
                </span>
              </div>
            </div>
          ) : text ? (
            <div
              dir="auto"
              role="region"
              tabIndex={0}
              aria-label={t('memory.brief.pane')}
              aria-busy={!ready}
              className="ss-old max-h-[420px] min-h-[260px] flex-1 overflow-y-auto px-[18px] pt-2 pb-4 text-[13px] leading-[1.75] whitespace-pre-wrap [overflow-wrap:anywhere]"
            >
              <p className="mb-[1lh]">{head}</p>
              {blocks.map((key) => (
                <Reveal key={key} open={shown.has(key)}>
                  {shown.get(key)}
                </Reveal>
              ))}
            </div>
          ) : (
            <p className="min-h-[260px] px-[18px] pt-2 text-[13px] leading-relaxed text-ink-3">
              {!data && t('memory.brief.paneEmpty')}
            </p>
          )}
        </div>
      }
      footer={
        <>
          <span className="flex-1" />
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t('common.close')}
          </Button>
          {/* What is copied is always what the fields ask for. */}
          <CopyButton
            value={text}
            disabled={!ready}
            title={t('memory.brief.copy')}
            label={t('memory.brief.copy')}
            copiedLabel={t('memory.copied')}
            errorMessage={t('memory.copyFailed')}
            size={14}
            unstyled
            className="ss-btn pri sm"
          />
        </>
      }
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
      {data && matches.length === 0 && (
        <div className="ss-in flex flex-col gap-1 text-[13px] leading-relaxed" role="status">
          <p className="font-semibold [overflow-wrap:anywhere]">
            {t('memory.brief.noMatch', { task: data.task })}
          </p>
          <p className="text-ink-2">
            {t(pinned ? 'memory.brief.noMatchPinned' : 'memory.brief.noMatchNothing')}
          </p>
        </div>
      )}
      {data && matches.length > 0 && (
        <div className="ss-in flex flex-col gap-2">
          <h3 className="text-[13px] font-semibold">{t('memory.brief.notes')}</h3>
          <ul className="ss-list max-h-[300px] !overflow-y-auto !shadow-none">
            {matches.map((section) => {
              const on = !exclude.includes(section.key);
              const name = section.heading || section.path;
              return (
                <li key={section.key} className="[&+li]:[border-top:var(--sep)]">
                  {/* It grows in when it is found and goes at once, so no old result stays on screen. */}
                  <div className="ss-collapse grow">
                    <div className="ss-r">
                      <span className="ss-first">
                        <Checkbox
                          hideLabel
                          size="sm"
                          label={`${name} ${section.path}`}
                          checked={on}
                          onChange={(checked) => toggle(section.key, checked)}
                        />
                        <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                          <span className="text-[13px] font-semibold [overflow-wrap:anywhere]">
                            <bdi>{name}</bdi>
                          </span>
                          <span className="truncate font-mono text-[11.5px] text-ink-3">
                            {section.path}
                          </span>
                        </span>
                      </span>
                      {on && !section.included && !section.excluded && (
                        <span className="ss-st warn">{t('memory.brief.noRoom')}</span>
                      )}
                    </div>
                  </div>
                </li>
              );
            })}
            {pinned && (
              <li className="ss-r [border-top:var(--sep)]">
                <Pin size={14} className="mx-[2px] shrink-0 text-ink-3" />
                <span className="min-w-0 flex-1 text-[13px] font-semibold">Pinned</span>
                <span className="text-[12px] text-ink-3">{t('memory.brief.pinned')}</span>
              </li>
            )}
          </ul>
        </div>
      )}
    </SplitDialog>
  );
}
