import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Check, ChevronDown, ChevronRight, Search } from 'lucide-react';
import { useMemo, useRef, useState } from 'react';
import { api } from '../../api/client';
import type { MemoryNote, MemoryRecallHit } from '../../api/memory';
import { useSettled } from '../../hooks/useSettled';
import { plural, useT } from '../../i18n';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import EmptyState from '../EmptyState';
import Spinner from '../Spinner';
import { SkillContextMenu } from '../TargetMenu';
import {
  leftOut,
  recallExcerpt,
  markTerms,
  searchErrorMessage,
  skippedNotes,
  statusText,
  topicAbove,
} from './memoryView';

const LIMIT = 20;

// A passage shown for the note it replaces can come with no terms at all.
function Marked({ text, terms }: { text: string; terms: string[] | null }) {
  return markTerms(text, terms ?? []).map((run, i) =>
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
  onOpen: (hit: MemoryRecallHit) => void;
}) {
  const t = useT();
  const [superseded, setSuperseded] = useState(false);
  const [archived, setArchived] = useState(false);
  const [inactive, setInactive] = useState(false);
  // Each request reads every note, so it waits for a pause in the typing, the first one too.
  const settled = useSettled(query, '');
  const { data, error } = useQuery({
    queryKey: queryKeys.memory.recall(settled, superseded, archived, inactive),
    // The query travels with its hits: while the next one loads, the old hits keep their own terms.
    queryFn: async ({ signal }) => ({
      query: settled,
      ...(await api.recallMemory(
        settled,
        {
          limit: LIMIT,
          includeSuperseded: superseded,
          includeArchived: archived,
          includeSkipped: inactive,
        },
        signal,
      )),
    }),
    enabled: settled !== '',
    placeholderData: keepPreviousData,
    staleTime: staleTimes.extras,
  });
  const hits = data?.hits ?? [];
  const { sensitive, inactive: skipped } = skippedNotes(data?.skipped);
  // Stays once offered, so the choice does not come and go with each search.
  const scope = useRef<HTMLButtonElement>(null);
  const [anchor, setAnchor] = useState<{ x: number; y: number }>();
  const [offered, setOffered] = useState(false);
  if (skipped > 0 && !offered) setOffered(true);
  const old = useMemo(
    () => new Set(notes.filter((note) => note.superseded_by).map((note) => note.path)),
    [notes],
  );
  const note = (hit: MemoryRecallHit) => {
    const missing = hit.missing ?? [];
    return [
      hit.via
        ? t('memory.recall.via', { path: hit.via })
        : hit.replaces && t('memory.recall.replaces', { path: hit.replaces }),
      hit.keywords?.length && t('memory.recall.keywords', { terms: hit.keywords.join(', ') }),
      // The row shows every other place itself.
      hit.where?.includes('frontmatter') && t('memory.recall.about'),
      missing.length > 0 && t('memory.recall.missing', { terms: missing.join(', ') }),
      hit.warning && t(`memory.check.reason.${hit.warning}`, undefined, hit.warning),
    ].filter((text): text is string => !!text);
  };
  const unreadable = data?.unreadable ?? [];
  const left = leftOut(data?.left_out);
  const kinds = [
    {
      key: 'superseded',
      label: t('memory.recall.includeSuperseded'),
      on: superseded,
      set: setSuperseded,
      left: left.superseded,
    },
    {
      key: 'archived',
      label: t('memory.recall.includeArchived'),
      on: archived,
      set: setArchived,
      left: left.archived,
    },
    {
      key: 'inactive',
      label: t('memory.recall.includeSkipped'),
      on: inactive,
      set: setInactive,
      left: left.inactive,
    },
  ];
  const added = kinds.filter((kind) => kind.on).length;
  const more = kinds.filter((kind) => kind.left > 0);
  const nothing = {
    missing: t('memory.noFolder'),
    empty: t('memory.empty'),
    no_match: t('memory.noMatches'),
  }[data?.state ?? 'no_match'];
  const groups = [
    { title: t('memory.recall.all'), hits: hits.filter((hit) => !hit.partial) },
    { title: t('memory.recall.partial'), hits: hits.filter((hit) => hit.partial) },
  ].filter((group) => group.hits.length > 0);
  return (
    <section
      className="flex min-h-0 min-w-0 flex-1 flex-col gap-2.5"
      aria-label={t('memory.recall.title')}
    >
      <div className="flex min-h-[34px] shrink-0 items-center gap-3">
        <h2 className="min-w-0 flex-1 text-[17px] font-bold" aria-live="polite">
          {hits.length === LIMIT
            ? t('memory.recall.first', { count: LIMIT })
            : hits.length > 0 &&
              t(plural('memory.recall.count', hits.length), { count: hits.length })}
        </h2>
        <button
          ref={scope}
          type="button"
          className="ss-btn sm secondary shrink-0"
          title={t('memory.recall.scopeTitle')}
          aria-haspopup="menu"
          aria-expanded={!!anchor}
          onClick={(e) => {
            const box = e.currentTarget.getBoundingClientRect();
            const rtl = document.documentElement.dir === 'rtl';
            setAnchor({ x: rtl ? box.left : box.right, y: box.bottom + 4 });
          }}
        >
          {added > 0 ? t('memory.recall.scopeMore', { count: added }) : t('memory.recall.scope')}
          <ChevronDown size={14} aria-hidden />
        </button>
        <SkillContextMenu
          open={!!anchor}
          onClose={() => setAnchor(undefined)}
          anchorPoint={anchor}
          align={document.documentElement.dir === 'rtl' ? 'start' : 'end'}
          items={kinds
            .filter((kind) => kind.key !== 'inactive' || offered)
            .map((kind) => ({
              key: kind.key,
              label: kind.label,
              checked: kind.on,
              // Always there, so the labels line up whether ticked or not.
              icon: <Check size={14} className={kind.on ? '' : 'invisible'} />,
              description:
                kind.key === 'inactive' && !kind.on && skipped > 0
                  ? t('memory.recall.skippedNow', { count: skipped })
                  : undefined,
              onSelect: () => kind.set(!kind.on),
            }))}
        />
      </div>
      {!error && unreadable.length > 0 && (
        <div className="ss-note warn shrink-0 [overflow-wrap:anywhere]">
          {t(plural('memory.recall.unreadable', unreadable.length), {
            count: unreadable.length,
            files: unreadable.join(', '),
          })}
        </div>
      )}
      {!error && sensitive > 0 && (
        <div className="ss-note warn shrink-0">
          {t(plural('memory.sensitiveOut', sensitive), { count: sensitive })}
        </div>
      )}
      {error ? (
        <div className="ss-note bad">{searchErrorMessage(error, t)}</div>
      ) : !data ? (
        <div className="grid min-h-[200px] place-items-center">
          <Spinner />
        </div>
      ) : hits.length === 0 ? (
        <div role="status">
          <EmptyState
            icon={Search}
            title={nothing}
            description={
              left.all > 0
                ? t(plural('memory.recall.leftOut', left.all), { count: left.all })
                : data.state === 'no_match' && t('memory.recall.noMatchesHint')
            }
            action={
              more.length > 0 && (
                <span className="flex flex-wrap justify-center gap-2">
                  {more.map((kind) => (
                    <button
                      key={kind.key}
                      type="button"
                      className="ss-btn sm"
                      onClick={() => {
                        // The button goes away with the answer, so the focus moves to the choice it made.
                        kind.set(true);
                        scope.current?.focus();
                      }}
                    >
                      {kind.label}
                      <span className="ss-cnt">{kind.left}</span>
                    </button>
                  ))}
                </span>
              )
            }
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
                onClick={() => onOpen(hit)}
              >
                <span className="flex min-w-0 flex-1 flex-col gap-1.5">
                  <span className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
                    {hit.heading && (
                      <span className="nm min-w-0 [overflow-wrap:anywhere]">
                        <bdi>
                          <Marked text={hit.heading} terms={hit.matched} />
                        </bdi>
                      </span>
                    )}
                    <span className="font-mono text-[12px] text-ink-3 [overflow-wrap:anywhere]">
                      <bdi>
                        <Marked text={hit.path} terms={hit.matched} />:{hit.start}-{hit.end}
                      </bdi>
                    </span>
                    {topicAbove(hit.topic, hit.heading) && (
                      <span className="text-[12px] text-ink-3 [overflow-wrap:anywhere]">
                        <bdi>
                          <Marked text={topicAbove(hit.topic, hit.heading)} terms={hit.matched} />
                        </bdi>
                      </span>
                    )}
                    {hit.archived && (
                      <span className="ss-tag" title={t('memory.archived')}>
                        {t('memory.archivedTag')}
                      </span>
                    )}
                    {hit.status && <span className="ss-tag">{statusText(hit.status, t)}</span>}
                    {old.has(hit.path) && (
                      <span className="ss-tag" title={t('memory.superseded')}>
                        {t('memory.supersededTag')}
                      </span>
                    )}
                  </span>
                  {hit.excerpt && (
                    <span className="whitespace-pre-line text-[13px] leading-relaxed text-ink-2 [overflow-wrap:anywhere]">
                      <bdi>
                        <Marked
                          text={recallExcerpt(hit.excerpt, hit.matched ?? [])}
                          terms={hit.matched}
                        />
                      </bdi>
                    </span>
                  )}
                  {note(hit).map((text) => (
                    <span key={text} className="text-[12.5px] text-ink-3 [overflow-wrap:anywhere]">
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
