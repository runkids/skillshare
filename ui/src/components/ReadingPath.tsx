import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { ArrowRight, FileText, NotebookText } from 'lucide-react';
import { Link } from 'react-router-dom';
import { api } from '../api/client';
import type { MemoryGuidanceTarget } from '../api/memory';
import { useAppContext } from '../context/AppContext';
import { useT } from '../i18n';
import { fileName } from '../lib/paths';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { readingPath } from '../lib/readingPath';
import type { PathHub, PathLine, PathSource } from '../lib/readingPath';
import AgentStack from './AgentStack';
import AgentTile from './AgentTile';
import Button from './Button';
import { targetNames } from './instructions/instructionsView';

const CLOSED_KEY = 'skillshare:reading-path-closed';
const DIRECT = 'direct';

/** Every target's instruction file and the shared files it reads, in this scope. */
function useSources(
  guidance: MemoryGuidanceTarget[],
): { sources: PathSource[]; hubs: PathHub[] } | undefined {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const shared = useQuery({
    queryKey: queryKeys.instructions.shared,
    queryFn: () => api.listSharedInstructions(),
    enabled: !isProjectMode,
  });
  const project = useQuery({
    queryKey: queryKeys.instructions.project,
    queryFn: () => api.getProjectInstructions(),
    enabled: isProjectMode,
  });
  if (isProjectMode) {
    // AGENTS.md may be a link; the guidance then names the file behind it.
    const direct = project.data?.targets.filter(({ how }) => how === 'direct' || how === 'link');
    const real = guidance.find((g) => direct?.some(({ target }) => target === g.name))?.file;
    return (
      project.data && {
        hubs: [
          { key: 'project', name: fileName(project.data.path), path: real || project.data.path },
        ],
        sources: project.data.targets.map(({ target, file, how, reads }) => ({
          target,
          file: how === 'fallback' ? t('readingPath.noFile', { file }) : file,
          reads: reads
            ? [
                {
                  hub: 'project',
                  how: how === 'import' || how === 'link' ? how : DIRECT,
                  stale: false,
                },
              ]
            : [],
        })),
      }
    );
  }
  return (
    shared.data && {
      hubs: shared.data.files.map(({ name, path }) => ({ key: name, name, path })),
      sources: shared.data.targets.map((target) => ({
        target: target.name,
        file: fileName(target.path),
        reads: target.assigned.map(({ name, mode, status }) => ({
          hub: name,
          how: mode,
          stale: status !== 'synced',
        })),
      })),
    }
  );
}

/** How a target gets to the shared file and the notes, drawn from the settings. */
export default function ReadingPath({ page }: { page: 'instructions' | 'memory' }) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const { data: guidance } = useQuery({
    queryKey: queryKeys.memory.guidance,
    queryFn: api.getMemoryGuidance,
    staleTime: staleTimes.extras,
  });
  const found = useSources(guidance?.targets ?? []);
  const [closed, setClosed] = useState(() => {
    try {
      return localStorage.getItem(CLOSED_KEY) === '1';
    } catch {
      return false;
    }
  });
  const flip = () => {
    setClosed(!closed);
    try {
      localStorage.setItem(CLOSED_KEY, closed ? '0' : '1');
    } catch {
      /* storage unavailable */
    }
  };
  if (!found || found.sources.length === 0) return null;
  const picture = readingPath(found.sources, found.hubs, guidance?.targets ?? []);
  const steps = t(`readingPath.${page}`).split('→');
  const say = (label: NonNullable<PathLine['label']>) => {
    if (typeof label === 'string') return t(`readingPath.${label}`);
    if ('way' in label) return t('readingPath.guide', { way: t(`memory.way.${label.way}`) });
    return label.how === DIRECT ? t('readingPath.direct') : label.how;
  };
  const { grouped } = picture;
  return (
    <section className="ss-list @container" aria-label={t('readingPath.title')}>
      <div
        className={`flex items-center gap-3 bg-sunken px-4 py-2.5 ${closed ? '' : '@min-[820px]:[border-bottom:var(--sep)]'}`}
      >
        <h2 className="shrink-0 text-[13px] font-semibold">{t('readingPath.title')}</h2>
        <p className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2.5 gap-y-1 text-[12.5px] text-ink-2">
          {steps.map((step, i) => (
            <span key={step} className="inline-flex items-center gap-2.5">
              {i > 0 && <ArrowRight size={13} className="shrink-0 text-ink-3" aria-hidden="true" />}
              {step.trim()}
            </span>
          ))}
        </p>
        <Button
          variant="ghost"
          size="sm"
          className="hidden shrink-0 @min-[820px]:inline-flex"
          aria-expanded={!closed}
          onClick={flip}
        >
          {t(closed ? 'readingPath.open' : 'readingPath.close')}
        </Button>
      </div>
      {!closed && (
        <div className="hidden px-5 py-5 @min-[820px]:block">
          <div className="relative" style={{ height: picture.height }}>
            <svg
              className="absolute inset-0 size-full overflow-visible"
              viewBox={`0 0 100 ${picture.height}`}
              preserveAspectRatio="none"
              aria-hidden="true"
            >
              {picture.lines.map((line) => (
                <path key={line.key} d={line.d} className={`ss-path ${line.tone}`} />
              ))}
            </svg>
            {picture.rows.map((row) => (
              <div
                key={row.key}
                className="ss-path-n"
                style={{
                  left: 0,
                  top: row.y,
                  width: grouped ? '26%' : '24%',
                  height: grouped ? 52 : 44,
                }}
              >
                {row.targets.length === 1 ? (
                  <AgentTile target={row.targets[0]} size="md" />
                ) : (
                  <AgentStack targets={row.targets} max={3} showRest />
                )}
                <span className="flex min-w-0 flex-col" title={row.targets.join(', ')}>
                  <b
                    className={`text-[13px] ${row.file ? 'truncate' : 'line-clamp-2 leading-snug'}`}
                  >
                    {targetNames(row.targets, t)}
                  </b>
                  {row.file && (
                    <span className="truncate font-mono text-[11.5px] text-ink-3">{row.file}</span>
                  )}
                </span>
              </div>
            ))}
            {picture.hubs.map((hub) => (
              <Link
                key={hub.key}
                to={
                  isProjectMode
                    ? '?tab=instructions'
                    : `?tab=instructions&file=${encodeURIComponent(hub.key)}`
                }
                className="ss-path-n"
                style={{
                  left: grouped ? '42%' : '40%',
                  top: hub.y,
                  width: grouped ? '20%' : '22%',
                  height: 58,
                }}
              >
                <FileText size={15} className="shrink-0 text-ink-3" />
                <span className="flex min-w-0 flex-col gap-0.5">
                  <span className="flex min-w-0 items-center gap-1.5" title={hub.name}>
                    <b className="truncate font-mono text-[13px]">{hub.name}</b>
                    <span className="ss-tag">
                      {t(isProjectMode ? 'app.project' : 'readingPath.shared')}
                    </span>
                  </span>
                  <span className="truncate text-[11.5px] text-ink-3">
                    {t('readingPath.everyTime')}
                  </span>
                </span>
              </Link>
            ))}
            <Link
              to="?tab=memory"
              className="ss-path-n"
              style={{ left: '78%', top: picture.height / 2, width: '22%', height: 72 }}
            >
              <NotebookText size={15} className="shrink-0 text-ink-3" />
              <span className="flex min-w-0 flex-col">
                <b className="text-[13px]">{t('memory.title')}</b>
                <span className="truncate text-[11.5px] text-ink-3">{t('readingPath.index')}</span>
                <span className="truncate text-[11.5px] text-ink-3">
                  {t('readingPath.related')}
                </span>
              </span>
            </Link>
            {picture.lines.map(
              ({ key, label, tone, x, y }) =>
                label && (
                  <span
                    key={key}
                    // Each of the three places has its own room; a label too long for it takes a second line.
                    className={`ss-path-l w-max ${x < 40 ? 'max-w-[12%]' : x > 62 ? 'max-w-[15%]' : grouped ? 'max-w-[20%]' : 'max-w-[22%]'} ${label === 'stale' ? 'warn' : tone}`}
                    style={{ left: `${x}%`, top: y }}
                  >
                    {say(label)}
                  </span>
                ),
            )}
          </div>
        </div>
      )}
    </section>
  );
}
