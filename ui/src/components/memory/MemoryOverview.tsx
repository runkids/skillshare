import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { BookOpen, ChevronRight, Plus } from 'lucide-react';
import { api } from '../../api/client';
import type { MemoryGuidanceTarget } from '../../api/memory';
import { formatDateTime, formatRelativeTime, plural, useI18n, useT } from '../../i18n';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import AgentStack from '../AgentStack';
import Button from '../Button';
import EmptyState from '../EmptyState';
import Skeleton from '../Skeleton';
import { targetNames } from '../instructions/instructionsView';
import ConnectDialog from './ConnectDialog';
import { isOptional } from './guidanceFiles';

/** Who reads the shared notes, and the latest ones, on the dashboard. */
export default function MemoryOverview() {
  const t = useT();
  const { locale } = useI18n();
  const [connecting, setConnecting] = useState(false);
  const { data, isPending, error } = useQuery({
    queryKey: queryKeys.memory.overview,
    queryFn: api.getMemoryOverview,
    staleTime: staleTimes.extras,
  });
  const { data: guidance, error: guidanceError } = useQuery({
    queryKey: queryKeys.memory.guidance,
    queryFn: api.getMemoryGuidance,
    enabled: !!data?.initialized,
    staleTime: staleTimes.extras,
  });
  const notes = data?.notes ?? [];
  const onlyStarters = notes.length > 0 && notes.every((note) => note.starter);
  const fresh = !!data && !data.initialized;
  const targets = (guidance?.targets ?? []).filter((target) => !isOptional(target));
  const inState = (...states: MemoryGuidanceTarget['state'][]) =>
    targets.filter((target) => states.includes(target.state)).map((target) => target.name);
  const reading = inState('configured');
  const behind = inState('outdated', 'broken');
  const left = inState('unconfigured');
  const names = (list: string[]) => targetNames(list, t);
  const rest = [
    behind.length > 0 && t('memory.overview.behind', { targets: names(behind) }),
    left.length > 0 && t('memory.overview.left', { targets: names(left) }),
  ].filter(Boolean);
  const create = (
    <Button variant="primary" onClick={() => setConnecting(true)}>
      <Plus size={15} />
      {t('memory.init')}
    </Button>
  );
  return (
    <section aria-label={t('memory.title')}>
      <div className="ss-sec">
        <h2>{t('memory.title')}</h2>
        {data && (
          <span className="text-[13px] text-ink-3">
            {t(plural('memory.noteCount', data.count), { count: data.count })}
          </span>
        )}
        <Link to="/extras?tab=memory" className="more">
          {t('memory.open')}
        </Link>
      </div>
      {isPending ? (
        <Skeleton variant="card" />
      ) : error ? (
        <div className="ss-note bad">{error.message}</div>
      ) : fresh && data.count === 0 ? (
        <EmptyState
          icon={BookOpen}
          title={t('memory.empty')}
          description={t('memory.startHint')}
          action={create}
        />
      ) : (
        <div className="ss-list">
          {fresh ? (
            <div className="ss-r !min-h-[60px] flex-wrap bg-sunken !gap-y-2">
              <span className="min-w-0 flex-1 text-[13px] text-ink-2">{t('memory.startHint')}</span>
              {create}
            </div>
          ) : guidanceError ? (
            <div className="ss-r bg-sunken text-[13px] text-bad">{guidanceError.message}</div>
          ) : (
            targets.length > 0 && (
              <div className="ss-r !min-h-[60px] flex-wrap bg-sunken !gap-y-2">
                {reading.length > 0 && <AgentStack targets={reading} max={4} showRest />}
                <span className="flex min-w-0 flex-[1_1_200px] flex-col gap-0.5">
                  <span className="nm">
                    {reading.length > 0
                      ? t('memory.overview.ready', { targets: names(reading) })
                      : t('memory.overview.nobody')}
                  </span>
                  <span className="text-[13px] text-ink-2">
                    {rest.length > 0
                      ? rest.join(t('instructions.shared.listSep'))
                      : t('memory.overview.allSet')}
                  </span>
                </span>
                {behind.length > 0 ? (
                  <Link to="/extras?tab=memory" className="ss-btn sm">
                    {t('memory.overview.fix')}
                  </Link>
                ) : (
                  left.length > 0 && (
                    <Button variant="secondary" size="sm" onClick={() => setConnecting(true)}>
                      {t('memory.reads.connect')}
                    </Button>
                  )
                )}
              </div>
            )
          )}
          {onlyStarters && (
            <div className="ss-r text-[13px] text-ink-2">{t('memory.starterHint')}</div>
          )}
          {notes.length === 0 && (
            <div className="ss-r text-[13px] text-ink-3">
              {t(data.count ? 'memory.invalid' : 'memory.empty')}
            </div>
          )}
          {notes.map((note) => (
            <Link
              key={note.path}
              className="ss-r link !min-h-[56px]"
              to={`/extras?tab=memory&note=${encodeURIComponent(note.path)}`}
            >
              <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="nm truncate">{note.path}</span>
                <span className="truncate text-[13px] text-ink-3">{note.title}</span>
              </span>
              {!note.starter && note.modified_at && (
                <time
                  dateTime={note.modified_at}
                  title={formatDateTime(note.modified_at, locale)}
                  className="shrink-0 text-[12.5px] text-ink-3"
                >
                  {formatRelativeTime(note.modified_at, locale)}
                </time>
              )}
              <ChevronRight size={15} className="shrink-0 text-ink-3" />
            </Link>
          ))}
        </div>
      )}
      {connecting && (
        <ConnectDialog fresh={fresh} preselect={left} onClose={() => setConnecting(false)} />
      )}
    </section>
  );
}
