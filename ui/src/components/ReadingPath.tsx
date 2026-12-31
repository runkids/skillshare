import { useEffect, useState } from 'react';
import type { CSSProperties, ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import { ArrowRight, FileText, NotebookText } from 'lucide-react';
import { Link } from 'react-router-dom';
import { api } from '../api/client';
import { useAppContext } from '../context/AppContext';
import { useMeasure } from '../hooks/useMeasure';
import { plural, useT } from '../i18n';
import { fileName, shortenHome } from '../lib/paths';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { MEMORY, MEMORY_KEY, ROW, readingPath } from '../lib/readingPath';
import type { PathFile, PathHub, PathLine, PathPicture, PathSource } from '../lib/readingPath';
import AgentStack from './AgentStack';
import AgentTile from './AgentTile';
import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';
import { instructionsErrorMessage } from './instructions/instructionsView';
import Pile from './Pile';
import Tooltip from './Tooltip';
import Wire from './Wire';

const DIRECT = 'direct';

/** Every target's instruction file and the shared files it reads, in this scope. */
function useSources(): { found?: { sources: PathSource[]; hubs: PathHub[] }; error: Error | null } {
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
    return {
      error: project.error,
      found: project.data && {
        hubs: [
          {
            key: 'project',
            name: fileName(project.data.path),
            path: project.data.resolved ?? project.data.path,
          },
        ],
        sources: project.data.targets.map(({ target, file, how, reads }) => ({
          target,
          file,
          missing: how === 'missing',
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
      },
    };
  }
  return {
    error: shared.error,
    found: shared.data && {
      hubs: shared.data.files.map(({ name, path }) => ({ key: name, name, path })),
      sources: shared.data.targets.map((target) => ({
        target: target.name,
        file: fileName(target.path),
        path: target.path,
        missing: !target.exists,
        reads: target.assigned.map(({ name, mode, status }) => ({
          hub: name,
          how: mode,
          stale: status !== 'synced',
        })),
      })),
    },
  };
}

/** The drawing itself, in reading order: targets, the file each reads, the notes. */
function Picture({
  picture,
  width,
  page,
}: {
  picture: PathPicture;
  width: number;
  page: 'instructions' | 'memory';
}) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const [over, setOver] = useState('');
  // The page whose light has run and rests.
  const [rested, setRested] = useState('');
  // Once everything is in, what lights up or steps back does so at once.
  const [entered, setEntered] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setEntered(true), 1150);
    return () => clearTimeout(timer);
  }, []);
  const wait = (at: number) => (entered ? 0 : at);
  const { columns, rows, files, fileHeight, memoryY, lines } = picture;
  const memory = page === 'memory';

  // Everything on the path of the box that is pointed at, both ways.
  const lit = new Set<string>();
  const walk = (key: string, a: 'from' | 'to', b: 'from' | 'to') => {
    lit.add(key);
    for (const line of lines)
      if (line[a] === key && line[b]) {
        lit.add(line.key);
        walk(line[b], a, b);
      }
  };
  if (over) {
    walk(over, 'from', 'to');
    walk(over, 'to', 'from');
  }
  // On the AGENTS.md tab the way on to the notes steps back until a path is pointed at.
  const step = (line: PathLine) =>
    over ? (lit.has(line.key) ? 'lit' : 'faint') : !memory && line.x0 > columns.file ? 'back' : '';
  const point = (key: string) => ({
    onMouseEnter: () => setOver(key),
    onMouseLeave: () => setOver(''),
    onFocus: () => setOver(key),
    onBlur: () => setOver(''),
  });
  const say = (label: NonNullable<PathLine['label']>) => {
    if (typeof label === 'string') return t(`readingPath.${label}`);
    return label.how === DIRECT ? t('readingPath.direct') : label.how;
  };
  const about = (file: PathFile) => {
    const count = file.targets.length;
    if (file.missing) return t('readingPath.noFile');
    if (count === 1 && !file.hub) return t('readingPath.own');
    if (file.paths.length < 2) return t(plural('instructions.reads.count', count), { count });
    return file.names.length < 3 || file.paths.length < count
      ? file.names.join(t('instructions.shared.listSep'))
      : t(plural('readingPath.ownEach', count), { count });
  };
  const place = (x: number, y: number, w: number, h: number, at: number) =>
    ({ left: x, top: y - h / 2, width: w, height: h, '--at': `${wait(at)}s` }) as CSSProperties;

  return (
    <div className="relative" style={{ height: picture.height }}>
      {/* The plain lines on top of the dashed ones where they run together. */}
      {[...lines]
        .sort((a, b) => Number(a.tone === 'ok') - Number(b.tone === 'ok'))
        .map((line) => {
          const isLeft = line.x0 < columns.file;
          const look = step(line);
          return (
            <Wire
              {...line}
              key={line.key}
              width={width}
              className={look}
              at={wait(isLeft ? 0.18 : 0.56)}
              light={
                look === 'lit'
                  ? 'on'
                  : !over && rested !== page && (memory || isLeft)
                    ? 'twice'
                    : undefined
              }
              lightAt={wait(1.1)}
              onLightEnd={() => !over && setRested(page)}
            />
          );
        })}
      {rows.map((row, i) => (
        <div
          key={row.key}
          className={`ss-node ${over === row.key ? 'lit' : ''}`}
          style={place(0, row.y, columns.rowWidth, ROW, i * 0.04)}
          title={row.targets.join(t('instructions.shared.listSep'))}
          {...point(row.key)}
        >
          {row.targets.length === 1 ? (
            <AgentTile target={row.targets[0]} />
          ) : (
            <AgentStack targets={row.targets} max={3} showRest />
          )}
          <b className="min-w-0 truncate text-[13px]">
            {row.targets.length > 2
              ? t(plural('instructions.shared.count', row.targets.length), {
                  count: row.targets.length,
                })
              : row.targets.join(t('instructions.shared.listSep'))}
          </b>
        </div>
      ))}
      {files.map((file) => {
        const several = file.paths.length > 1;
        const look = `ss-node ${over === file.key ? 'lit' : file.hub && !memory ? 'main' : ''} ${several ? 'pile' : ''}`;
        const style = place(columns.file, file.y, columns.fileWidth, fileHeight, 0.42);
        const inside = (
          <>
            {several && <Pile />}
            <span className={`ss-node-i ${file.hub ? '' : 'plain'}`}>
              <FileText size={17} aria-hidden="true" />
            </span>
            <span className="min-w-0">
              <span className="flex min-w-0 items-center gap-1.5">
                <b className={`min-w-0 truncate text-[13px] ${several ? '' : 'font-mono'}`}>
                  {file.hub?.name ?? (several ? t('readingPath.ownFiles') : file.names[0])}
                </b>
                {file.hub && (
                  <span className="ss-tag shrink-0">
                    {t(isProjectMode ? 'app.project' : 'readingPath.shared')}
                  </span>
                )}
              </span>
              <span className="block truncate text-[11.5px] leading-[17px] text-ink-3">
                {about(file)}
              </span>
            </span>
          </>
        );
        return file.hub ? (
          <Link
            key={file.key}
            to={
              isProjectMode
                ? '?tab=instructions'
                : `?tab=instructions&file=${encodeURIComponent(file.hub.key)}`
            }
            className={look}
            style={style}
            title={file.hub.name}
            {...point(file.key)}
          >
            {inside}
          </Link>
        ) : (
          <div
            key={file.key}
            className={look}
            style={style}
            title={file.targets.join(t('instructions.shared.listSep'))}
            {...point(file.key)}
          >
            {inside}
          </div>
        );
      })}
      <Link
        to="?tab=memory"
        className={`ss-node ${over === MEMORY_KEY ? 'lit' : memory ? 'main' : lit.has(MEMORY_KEY) ? '' : 'back'}`}
        style={place(columns.memory, memoryY, columns.memoryWidth, MEMORY, 0.78)}
        {...point(MEMORY_KEY)}
      >
        <span className="ss-node-i">
          <NotebookText size={18} aria-hidden="true" />
        </span>
        <span className="min-w-0">
          <b className="block text-[13px]">{t('memory.title')}</b>
          <span className="block truncate text-[11.5px] text-ink-3">{t('readingPath.index')}</span>
          <span className="block truncate text-[11.5px] text-ink-3">
            {t('readingPath.related')}
          </span>
        </span>
      </Link>
      {lines.map((line) => {
        if (!line.label) return null;
        const mode = typeof line.label === 'object' && line.label.how !== DIRECT;
        const look = step(line);
        return (
          <span
            key={line.key}
            className={`ss-say ${mode ? 'mode' : ''} ${line.tone === 'ok' ? '' : line.tone} ${look === 'lit' || (line.tone === 'warn' && !over) ? '' : look}`}
            style={
              {
                left: line.x,
                top: line.y,
                maxWidth: line.room,
                '--at': `${wait(line.x0 < columns.file ? 0.24 : 0.62)}s`,
              } as CSSProperties
            }
          >
            <Tooltip
              content={
                typeof line.label === 'object' && line.label.how === 'copy'
                  ? t('extras.copyTip')
                  : undefined
              }
            >
              {say(line.label)}
            </Tooltip>
          </span>
        );
      })}
    </div>
  );
}

/** How a target gets to the shared file and the notes, drawn from the settings: one part of the Memory
 *  tab's details, and a dialog of its own for the instruction files. */
export default function ReadingPath({
  page,
  empty = null,
}: {
  page: 'instructions' | 'memory';
  /** In its place when no target has an instruction file. */
  empty?: ReactNode;
}) {
  const t = useT();
  const { data: guidance, isPending } = useQuery({
    queryKey: queryKeys.memory.guidance,
    queryFn: api.getMemoryGuidance,
    staleTime: staleTimes.extras,
  });
  const { found, error } = useSources();
  const [measure, width] = useMeasure<HTMLDivElement>('clientWidth');
  // Drawn once both are here, so nothing moves after it is drawn.
  // The dialog has nothing else to show; the Memory tab says what is wrong itself.
  if (!found && error && page === 'instructions')
    return (
      <p className="px-[22px] py-5 text-[13px] text-bad">{instructionsErrorMessage(error, t)}</p>
    );
  if (isPending || !found) return null;
  if (found.sources.length === 0) return empty;
  const picture =
    width > 0 && readingPath(found.sources, found.hubs, guidance?.targets ?? [], width);
  const steps = t(`readingPath.${page}`).split(/[→←]/);
  return (
    <section
      className="ss-rel @container [border-top:var(--sep)]"
      aria-label={t('readingPath.title')}
    >
      <div className="flex items-center gap-3 bg-sunken px-4 py-2.5 @min-[820px]:[border-bottom:var(--sep)]">
        {page === 'memory' && (
          <h2 className="shrink-0 text-[13px] font-semibold">{t('readingPath.title')}</h2>
        )}
        <p className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2.5 gap-y-1 text-[12.5px] text-ink-2">
          {steps.map((step, i) => (
            <span key={step} className="inline-flex items-center gap-2.5">
              {step.trim()}
              {/* After its step, so a wrapped line never starts with one. */}
              {i < steps.length - 1 && (
                <ArrowRight size={13} className="shrink-0 text-ink-3" aria-hidden="true" />
              )}
            </span>
          ))}
        </p>
      </div>
      <div className="hidden px-5 py-6 @min-[820px]:block">
        <div ref={measure}>
          {picture && <Picture picture={picture} width={width} page={page} />}
        </div>
      </div>
    </section>
  );
}

/** The reading path of the instruction files, opened from the AGENTS.md tab. */
export function ReadingPathDialog({ onClose }: { onClose: () => void }) {
  const t = useT();
  const { isProjectMode, projectRoot } = useAppContext();
  const title = t('readingPath.title');
  return (
    <DialogShell open onClose={onClose} maxWidth="5xl" padding="none" ariaLabel={title}>
      <DialogHeader
        className="sep"
        title={title}
        subtitle={t(`readingPath.scope.${isProjectMode ? 'project' : 'global'}`, {
          path: shortenHome(projectRoot ?? ''),
        })}
        onClose={onClose}
      />
      {/* A box in the picture leads to its page, which is behind the dialog. */}
      <div
        className="min-h-[120px] overflow-y-auto"
        onClick={(e) => e.target instanceof Element && e.target.closest('a') && onClose()}
      >
        <ReadingPath
          page="instructions"
          empty={
            <p className="px-[22px] py-5 text-[13px] text-ink-2">
              {t(isProjectMode ? 'instructions.project.noTargets' : 'memory.noTargets')}
            </p>
          }
        />
      </div>
    </DialogShell>
  );
}
