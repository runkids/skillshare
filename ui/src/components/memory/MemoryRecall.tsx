import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { ChevronRight, Search } from 'lucide-react';
import { useId, useState } from 'react';
import { api } from '../../api/client';
import type { MemoryNote, MemoryRecallHit } from '../../api/memory';
import { useSettled } from '../../hooks/useSettled';
import { plural, useT } from '../../i18n';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import EmptyState from '../EmptyState';
import Spinner from '../Spinner';
import Switch from '../Switch';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import { markTerms, searchTerms } from './memoryView';

const LIMIT = 20;

function Marked({ text, terms }: { text: string; terms: string[] }) {
  return markTerms(text, terms).map((run, i) =>
    run.hit ? (
      <mark key={i} className="ss-hit">
        {run.text}
      </mark>
    ) : (
      run.text
    ),
  );
}

/** The sections that match a search, in place of the note. */
export default function MemoryRecall({
  query,
  notes,
  onOpen,
}: {
  query: string;
  /** Known to the page, so a superseded passage can say so. */
  notes: MemoryNote[];
  onOpen: (path: string) => void;
}) {
  const t = useT();
  const switchId = useId();
  const [superseded, setSuperseded] = useState(false);
  // Each request reads every note, so it waits for a pause in the typing, the first one too.
  const settled = useSettled(query, '');
  const { data, error } = useQuery({
    queryKey: queryKeys.memory.recall(settled, superseded),
    // The query travels with its hits: while the next one loads, the old hits keep their own terms.
    queryFn: async ({ signal }) => ({
      query: settled,
      hits: (
        await api.recallMemory(settled, { limit: LIMIT, includeSuperseded: superseded }, signal)
      ).hits,
    }),
    enabled: settled !== '',
    placeholderData: keepPreviousData,
    staleTime: staleTimes.extras,
  });
  const terms = searchTerms(data?.query ?? '');
  const hits = data?.hits ?? [];
  const old = new Set(notes.filter((note) => note.superseded_by).map((note) => note.path));
  const note = (hit: MemoryRecallHit) => {
    const missing = terms.filter((term) => !hit.matched.includes(term));
    return [
      hit.replaces && t('memory.recall.replaces', { path: hit.replaces }),
      missing.length > 0 && t('memory.recall.missing', { terms: missing.join(', ') }),
      hit.warning && t(`memory.check.reason.${hit.warning}`, undefined, hit.warning),
    ].filter((text): text is string => !!text);
  };
  const groups = [
    { title: t('memory.recall.all'), hits: hits.filter((hit) => !hit.partial) },
    { title: t('memory.recall.partial'), hits: hits.filter((hit) => hit.partial) },
  ].filter((group) => group.hits.length > 0);
  return (
    <section
      className="flex min-h-0 min-w-0 flex-1 flex-col gap-4"
      aria-label={t('memory.recall.title')}
    >
      <div className="flex flex-wrap items-center gap-3">
        <h2 className="text-[17px] font-bold" aria-live="polite">
          {hits.length === LIMIT
            ? t('memory.recall.first', { count: LIMIT })
            : hits.length > 0 &&
              t(plural('memory.recall.count', hits.length), { count: hits.length })}
        </h2>
        <span className="flex-1" />
        <span className="flex items-center gap-2 text-[13px] text-ink-2">
          <Switch checked={superseded} onChange={setSuperseded} aria-labelledby={switchId} />
          <span id={switchId}>{t('memory.recall.includeSuperseded')}</span>
        </span>
      </div>
      {error ? (
        <div className="ss-note bad">{instructionsErrorMessage(error, t)}</div>
      ) : !data ? (
        <div className="grid min-h-[200px] place-items-center">
          <Spinner />
        </div>
      ) : hits.length === 0 ? (
        <div role="status">
          <EmptyState
            icon={Search}
            title={t('memory.noMatches')}
            description={t('memory.recall.noMatchesHint')}
          />
        </div>
      ) : (
        <div className="ss-list min-h-0 !overflow-y-auto">
          {groups.flatMap((group) => [
            <div key={group.title} className="ss-gh">
              {group.title}
              <span className="ss-cnt">{group.hits.length}</span>
            </div>,
            ...group.hits.map((hit) => (
              <button
                key={`${hit.path}:${hit.start}:${hit.replaces ?? ''}`}
                type="button"
                className="ss-r link w-full !items-start !py-3.5 text-start"
                onClick={() => onOpen(hit.path)}
              >
                <span className="flex min-w-0 flex-1 flex-col gap-1.5">
                  <span className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
                    {hit.heading && (
                      <span className="nm">
                        <bdi>
                          <Marked text={hit.heading} terms={terms} />
                        </bdi>
                      </span>
                    )}
                    <span className="font-mono text-[12px] text-ink-3 [overflow-wrap:anywhere]">
                      <bdi>
                        <Marked text={hit.path} terms={terms} />:{hit.start}-{hit.end}
                      </bdi>
                    </span>
                    {old.has(hit.path) && (
                      <span className="ss-tag" title={t('memory.superseded')}>
                        {t('memory.supersededTag')}
                      </span>
                    )}
                  </span>
                  {hit.excerpt && (
                    <span className="text-[13px] leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
                      <bdi>
                        <Marked text={hit.excerpt} terms={terms} />
                      </bdi>
                    </span>
                  )}
                  {note(hit).map((text) => (
                    <span key={text} className="text-[12.5px] text-ink-3">
                      {text}
                    </span>
                  ))}
                </span>
                <ChevronRight size={14} className="mt-1 shrink-0 text-ink-3" />
              </button>
            )),
          ])}
        </div>
      )}
    </section>
  );
}
