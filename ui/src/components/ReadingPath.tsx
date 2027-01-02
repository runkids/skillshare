import { useEffect, useRef, useState } from 'react';
import type { CSSProperties, ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import { ArrowRight, FileText, NotebookText } from 'lucide-react';
import { Link } from 'react-router-dom';
import { api } from '../api/client';
import { useAppContext } from '../context/AppContext';
import { useMeasure } from '../hooks/useMeasure';
import { plural, useT } from '../i18n';
import { fileName } from '../lib/paths';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { MEMORY, MEMORY_KEY, ROW, readingPath } from '../lib/readingPath';
import type { PathFile, PathHub, PathLine, PathPicture, PathSource } from '../lib/readingPath';
import AgentStack from './AgentStack';
import AgentTile from './AgentTile';
import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';
import { instructionsErrorMessage } from './instructions/instructionsView';
import { isOptional } from './memory/guidanceFiles';
import Pile from './Pile';
import Tooltip from './Tooltip';
import Wire from './Wire';

const DIRECT = 'direct';
// Kept free above and below a path that is scrolled to.
const ROOM = 20;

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
        rider: !!target.rider_of,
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

/** Scrolls until the whole path is in view, or the box that was pressed when the path is too tall. */
function showPath(picture: HTMLElement) {
  const box = picture.closest('[data-scroll]');
  const pressed = picture.querySelector('.ss-node:has([aria-pressed="true"])');
  if (!box || !pressed) return;
  const view = box.getBoundingClientRect();
  const ends = [...picture.querySelectorAll('.ss-node.lit')].map((el) =>
    el.getBoundingClientRect(),
  );
  let top = Math.min(...ends.map((r) => r.top)) - ROOM;
  let bottom = Math.max(...ends.map((r) => r.bottom)) + ROOM;
  if (bottom - top > view.height) {
    const at = pressed.getBoundingClientRect();
    top = at.top - ROOM;
    bottom = at.bottom + ROOM;
  }
  const by = top < view.top ? top - view.top : Math.max(0, bottom - view.bottom);
  // The box glides there by its own scroll-behavior.
  box.scrollTop += by;
}

/** The drawing itself, in reading order: targets, the file each reads, the notes. Pressing a box keeps
 *  its path and lets the rest step back, until it or the empty space is pressed. */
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
  const [pointed, setPointed] = useState('');
  const [pressed, setPressed] = useState('');
  const root = useRef<HTMLDivElement>(null);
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
  // A box can be gone after the settings changed.
  const kept = [...rows, ...files, { key: MEMORY_KEY }].some(({ key }) => key === pressed)
    ? pressed
    : '';
  const over = kept || pointed;
  useEffect(() => {
    if (kept) showPath(root.current!);
  }, [kept]);

  // Everything on the path of the box that is pressed or pointed at, both ways.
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
    onMouseEnter: () => setPointed(key),
    onMouseLeave: () => setPointed(''),
    onFocus: () => setPointed(key),
    onBlur: () => setPointed(''),
  });
  // While a path is kept, all of it stands out and the rest steps back.
  const stand = (key: string) =>
    kept ? (lit.has(key) ? 'lit' : 'away') : pointed === key ? 'lit' : '';
  /** Covers its box, so a press anywhere on it counts. */
  const press = (key: string) => ({
    type: 'button' as const,
    'aria-pressed': kept === key,
    className:
      'flex min-w-0 flex-1 items-center gap-[11px] text-start outline-none after:absolute after:inset-0 after:rounded-[inherit]',
    onClick: () => setPressed(kept === key ? '' : key),
  });
  const open = (key: string, name: string, to: string) =>
    kept === key && (
      <Link
        to={to}
        aria-label={`${t('memory.check.open')} ${name}`}
        className="ss-more ss-swap relative z-1 shrink-0 text-[12.5px]"
      >
        {t('memory.check.open')}
      </Link>
    );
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
    <div ref={root} className="relative" style={{ height: picture.height }}>
      {/* The empty space, its margin included. */}
      <div
        aria-hidden="true"
        className="absolute -inset-x-5 -inset-y-6"
        onClick={() => setPressed('')}
      />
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
          className={`ss-node ${stand(row.key)}`}
          style={place(0, row.y, columns.rowWidth, ROW, i * 0.04)}
          title={row.targets.join(t('instructions.shared.listSep'))}
          {...point(row.key)}
        >
          <button {...press(row.key)}>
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
          </button>
        </div>
      ))}
      {files.map((file) => {
        const several = file.paths.length > 1;
        const look = stand(file.key) || (file.hub && !memory ? 'main' : '');
        return (
          <div
            key={file.key}
            className={`ss-node ${look} ${several ? 'pile' : ''}`}
            style={place(columns.file, file.y, columns.fileWidth, fileHeight, 0.42)}
            title={file.hub?.name ?? file.targets.join(t('instructions.shared.listSep'))}
            {...point(file.key)}
          >
            {several && <Pile />}
            <button {...press(file.key)}>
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
            </button>
            {file.hub &&
              open(
                file.key,
                file.hub.name,
                isProjectMode
                  ? '?tab=instructions'
                  : `?tab=instructions&file=${encodeURIComponent(file.hub.key)}`,
              )}
          </div>
        );
      })}
      <div
        className={`ss-node ${stand(MEMORY_KEY) || (memory ? 'main' : lit.has(MEMORY_KEY) ? '' : 'back')}`}
        style={place(columns.memory, memoryY, columns.memoryWidth, MEMORY, 0.78)}
        {...point(MEMORY_KEY)}
      >
        <button {...press(MEMORY_KEY)}>
          <span className="ss-node-i">
            <NotebookText size={18} aria-hidden="true" />
          </span>
          <span className="min-w-0">
            <b className="block text-[13px]">{t('memory.title')}</b>
            <span className="block truncate text-[11.5px] text-ink-3">
              {t('readingPath.index')}
            </span>
            <span className="block truncate text-[11.5px] text-ink-3">
              {t('readingPath.related')}
            </span>
          </span>
        </button>
        {!memory && open(MEMORY_KEY, t('memory.title'), '?tab=memory')}
      </div>
      {lines.map((line) => {
        if (!line.label) return null;
        const mode = typeof line.label === 'object' && line.label.how !== DIRECT;
        // It can speak for the line beside it too, which then has no words of its own.
        const spoken = [line, ...lines.filter((l) => l.from === line.from && !l.label)];
        const look = step(spoken.find((l) => lit.has(l.key)) ?? line);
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

/** How a target gets to the shared file and the notes, drawn from the settings. */
function ReadingPath({
  page,
  empty,
}: {
  page: 'instructions' | 'memory';
  /** In its place when no target has an instruction file. */
  empty: ReactNode;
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
  if (!found && error)
    return (
      <p className="px-[22px] py-5 text-[13px] text-bad">{instructionsErrorMessage(error, t)}</p>
    );
  if (isPending || !found) return null;
  const guided = guidance?.targets ?? [];
  // A tool that is not a target is drawn once it is connected to something.
  const connected = (name: string) => guided.some((g) => g.name === name && !isOptional(g));
  const sources = found.sources.filter(
    (s) => !s.rider || s.reads.length > 0 || connected(s.target),
  );
  if (sources.length === 0) return empty;
  const picture = width > 0 && readingPath(sources, found.hubs, guided, width);
  const steps = t(`readingPath.${page}`).split(/[→←]/);
  return (
    <section
      className="ss-rel @container [border-top:var(--sep)]"
      aria-label={t('readingPath.title')}
    >
      <div className="flex items-center gap-3 bg-sunken px-4 py-2.5 @min-[820px]:[border-bottom:var(--sep)]">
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

/** The reading path. The AGENTS.md and the Memory tab each open it with their own part lit. */
export function ReadingPathDialog({
  page,
  onClose,
}: {
  page: 'instructions' | 'memory';
  onClose: () => void;
}) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const title = t('readingPath.title');
  return (
    <DialogShell open onClose={onClose} maxWidth="5xl" padding="none" ariaLabel={title}>
      <DialogHeader className="sep" title={title} onClose={onClose} />
      {/* A box in the picture leads to its page, which is behind the dialog. */}
      <div
        data-scroll=""
        className="overflow-y-auto scroll-smooth motion-reduce:scroll-auto sm:min-h-[120px]"
        onClick={(e) => e.target instanceof Element && e.target.closest('a') && onClose()}
      >
        <ReadingPath
          page={page}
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
