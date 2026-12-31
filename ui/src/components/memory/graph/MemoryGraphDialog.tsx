import { useEffect, useMemo, useRef, useState } from 'react';
import type { KeyboardEvent } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Play, Search, Square } from 'lucide-react';
import { ApiError, api } from '../../../api/client';
import type { MemoryFinding, MemoryIndex, MemoryNote } from '../../../api/memory';
import { useTheme } from '../../../context/ThemeContext';
import { useMeasure } from '../../../hooks/useMeasure';
import { usePresence } from '../../../hooks/usePresence';
import { plural, useT } from '../../../i18n';
import { invalidate } from '../../../lib/queryEvents';
import { queryKeys, staleTimes } from '../../../lib/queryKeys';
import Button from '../../Button';
import DialogHeader from '../../DialogHeader';
import DialogShell from '../../DialogShell';
import Spinner from '../../Spinner';
import { useToast } from '../../Toast';
import MapFoot from '../../relation-map/MapFoot';
import { memoryErrorMessage, takesLinks } from '../memoryView';
import { useLogWarning } from '../useLogWarning';
import GraphFolders from './GraphFolders';
import GraphPanel from './GraphPanel';
import { GraphView } from './graphView';
import { buildGraph, mapNotes, reach } from './noteGraph';

const ARROWS: Record<string, [number, number]> = {
  ArrowRight: [1, 0],
  ArrowLeft: [-1, 0],
  ArrowDown: [0, 1],
  ArrowUp: [0, -1],
};

/** The picture takes the focus, so the arrow keys work at once and a phone shows no keyboard. */
const focusPicture = (el: HTMLCanvasElement | null) => el?.focus({ preventScroll: true });

/** How the notes link to each other, and which ones the index does not lead to. */
export default function MemoryGraphDialog({
  notes,
  index,
  findings,
  onOpen,
  onClose,
}: {
  notes: MemoryNote[];
  index?: MemoryIndex;
  /** What the check found: a note past its review date is marked. */
  findings: MemoryFinding[];
  /** Shows the note on the page behind. */
  onOpen: (path: string) => void;
  onClose: () => void;
}) {
  const t = useT();
  const { toast } = useToast();
  const client = useQueryClient();
  const warnLog = useLogWarning();
  const { style, customTheme, resolvedMode } = useTheme();
  const { data, error, refetch } = useQuery({
    queryKey: queryKeys.memory.graph,
    queryFn: ({ signal }) => api.getMemoryLinks(signal),
    staleTime: staleTimes.extras,
  });
  useEffect(() => {
    // Agents write notes too, so the picture starts from the files as they are now.
    void invalidate(client, 'memoryRefreshed').catch(() => {});
  }, [client]);
  const [picked, setPicked] = useState('');
  /** The panel keeps its note while it slides away. */
  const [shown, setShown] = useState('');
  /** The lost note looked at last, and where it stood among them. */
  const [last, setLast] = useState({ path: '', at: 0 });
  const [query, setQuery] = useState('');
  const [folder, setFolder] = useState('');
  const [walk, setWalk] = useState<'' | 'going' | 'done'>('');
  const [adding, setAdding] = useState(false);
  const [measure, width] = useMeasure<HTMLDivElement>('clientWidth');
  const narrow = width > 0 && width < 720;

  const graph = useMemo(() => {
    const due = new Set(findings.flatMap((f) => (f.code === 'review_due' ? [f.path] : [])));
    return data && buildGraph(notes, index, data.links, { due, retired: data.retired });
  }, [notes, index, data, findings]);
  const node = graph?.nodes.find((n) => n.path === shown);
  // Deleted or moved while its panel is open.
  if (picked && graph && !graph.nodes.some((n) => n.path === picked)) setPicked('');
  if (folder && graph && !graph.folders.some((f) => f.name === folder)) setFolder('');
  const open = !!picked && !!node;
  // A note can have thousands of links, which a closed panel does not keep.
  const { shown: filled } = usePresence(open, 320);
  /** The links are from before the last read, which failed: what they lead to may have changed. */
  const stale = !!error && !!graph;
  if (stale && walk) setWalk('');

  const canvas = useRef<HTMLCanvasElement>(null);
  const percent = useRef<HTMLSpanElement>(null);
  const panel = useRef<HTMLElement>(null);
  const [view, setView] = useState<GraphView>();
  const pick = (path: string) => {
    setPicked(path);
    if (path) setShown(path);
  };
  useEffect(() => {
    const made = new GraphView(canvas.current!, percent, {
      pick,
      walked: () => setWalk('done'),
    });
    setView(made);
    // After the dialog has noted which button to give the focus back to.
    focusPicture(canvas.current);
    return () => made.destroy();
  }, []);
  useEffect(() => {
    if (graph) view?.show(graph);
  }, [view, graph]);
  useEffect(() => {
    view?.set({ picked, query, folder, walking: !!walk, stale });
  }, [view, picked, query, folder, walk, stale]);
  useEffect(() => {
    // After the theme's attributes and styles are on the page.
    const frame = requestAnimationFrame(() => view?.paintAgain());
    return () => cancelAnimationFrame(frame);
  }, [view, style, customTheme, resolvedMode]);

  const shut = () => {
    // The button or row that had the focus goes with the panel.
    if (panel.current?.contains(document.activeElement)) focusPicture(canvas.current);
    pick('');
  };
  const onKeyDown = (e: KeyboardEvent) => {
    // The panel closes first, then the dialog.
    if (e.key !== 'Escape' || e.defaultPrevented || !open) return;
    e.preventDefault();
    shut();
  };
  const onPictureKey = (e: KeyboardEvent) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    const way = ARROWS[e.key];
    if (way) {
      const path = view?.toward(...way);
      if (path) pick(path);
    } else if (e.key === '0') view?.reset();
    else return;
    e.preventDefault();
  };

  const { found, lost } = useMemo(() => (graph ? reach(graph) : { found: 0, lost: [] }), [graph]);
  const nextLost = () => {
    // From the one that is open or was open last. One that was added to the index has made room for the next.
    const where = (path: string) => lost.findIndex((n) => n.path === path);
    const at = where(where(picked) < 0 ? last.path : picked);
    const next = (at < 0 ? last.at : at + 1) % lost.length;
    setLast({ path: lost[next].path, at: next });
    pick(lost[next].path);
    // On a phone the panel covers the button that was pressed.
    if (narrow) focusPicture(canvas.current);
  };
  const toggleWalk = () => {
    pick('');
    setQuery('');
    setFolder('');
    setLast({ path: '', at: 0 });
    setWalk(walk ? '' : 'going');
  };

  const count = mapNotes(notes).length;
  const canAdd =
    !!node &&
    !stale &&
    !!index?.version &&
    takesLinks(index, notes) &&
    !node.past &&
    node.path !== index.path &&
    (node.lost || index.unindexed.includes(node.path));
  const add = async () => {
    if (!canAdd || adding) return;
    setAdding(true);
    try {
      warnLog(await api.linkMemoryIndex(node.path, index.version));
      toast(t('memory.fix.done'), 'success');
      // The button is gone once the note is listed.
      panel.current?.focus({ preventScroll: true });
    } catch (err) {
      toast(
        err instanceof ApiError && err.code === 'memory_conflict'
          ? t('memory.fix.changed')
          : memoryErrorMessage(err, t),
        'error',
      );
    } finally {
      // Also after a refusal: the next try has to start from the index as it is now.
      await invalidate(client, 'memoryNotesChanged').catch(() => {});
      setAdding(false);
    }
  };

  const hidden = narrow && open ? 'away' : '';
  const indexName = index?.path ?? '';
  return (
    <DialogShell
      open
      onClose={onClose}
      maxWidth="full"
      padding="none"
      ariaLabel={t('memory.graph.title')}
      className="ss-graph-dlg h-[calc(100dvh-2rem)]"
    >
      <div className="flex min-h-0 flex-1 flex-col" onKeyDown={onKeyDown}>
        <DialogHeader
          title={
            <>
              {t('memory.graph.title')}
              <small className="text-[13px] font-normal text-ink-2">
                {t(plural('memory.noteCount', count), {
                  count: count.toLocaleString(),
                })}
              </small>
            </>
          }
          titleClassName="flex min-w-0 items-baseline gap-2.5"
          className="sep"
          onClose={onClose}
        >
          <label className="ss-inp ss-graph-find">
            <Search size={15} className="shrink-0 text-ink-3" />
            <input
              type="search"
              value={query}
              onChange={(e) => {
                setQuery(e.target.value);
                setWalk('');
                pick('');
              }}
              placeholder={t('memory.searchShort')}
              aria-label={t('memory.searchShort')}
            />
          </label>
        </DialogHeader>
        <div ref={measure} className={`ss-graph ss-stage ${open ? 'open' : ''}`}>
          <canvas
            ref={canvas}
            tabIndex={0}
            role="application"
            aria-label={t('memory.graph.picture')}
            onKeyDown={onPictureKey}
          />
          <p className="sr-only" aria-live="polite">
            {open ? node.title : ''}
          </p>
          {error && !graph ? (
            <div role="alert" className="ss-note bad ss-graph-note">
              {memoryErrorMessage(error, t)}
            </div>
          ) : !graph ? (
            <Spinner className="ss-graph-note" />
          ) : (
            <>
              <GraphFolders
                className={hidden}
                folders={graph.folders}
                chosen={folder}
                room={width - (narrow ? 24 : 40)}
                compact={narrow}
                onChoose={(name) => {
                  pick('');
                  setFolder(name === folder ? '' : name);
                }}
                onHover={(name) => view?.hoverFolder(name)}
              />
              <div className={`ss-graph-foot ${hidden}`}>
                <MapFoot
                  percent={percent}
                  zoomIn={() => view?.zoomIn()}
                  zoomOut={() => view?.zoomOut()}
                  fit={() => view?.reset()}
                  start={
                    graph.root >= 0 &&
                    !stale && (
                      <div className="ss-map-tools">
                        <button type="button" className="ss-btn ghost sm" onClick={toggleWalk}>
                          {walk ? <Square size={14} /> : <Play size={14} />}
                          {walk
                            ? t('memory.graph.stop')
                            : narrow
                              ? t('memory.graph.walkShort')
                              : t('memory.graph.walk', { index: indexName })}
                        </button>
                      </div>
                    )
                  }
                >
                  {width > 780 && !open && !walk && !query && (
                    <p className="ss-map-hint">{t('memory.graph.hint')}</p>
                  )}
                </MapFoot>
              </div>
              <div
                role="status"
                className={`ss-graph-bar ${(walk === 'done' || stale) && !hidden ? 'on' : ''}`}
                inert={(walk !== 'done' && !stale) || !!hidden}
              >
                {stale && (
                  <>
                    <span>{memoryErrorMessage(error, t)}</span>
                    <Button
                      size="sm"
                      onClick={() => {
                        // The button goes once the links are read.
                        focusPicture(canvas.current);
                        void refetch();
                      }}
                    >
                      {t('syncPreview.retryButton')}
                    </Button>
                  </>
                )}
                {walk === 'done' && (
                  <span>
                    {lost.length
                      ? t(plural('memory.graph.lost', lost.length), {
                          found: found.toLocaleString(),
                          count: lost.length.toLocaleString(),
                        })
                      : t(plural('memory.graph.allFound', found), {
                          count: found.toLocaleString(),
                        })}
                  </span>
                )}
                {!stale && lost.length > 0 && (
                  <Button size="sm" onClick={nextLost}>
                    {t(open || last.path ? 'memory.graph.next' : 'memory.graph.each')}
                  </Button>
                )}
              </div>
              <GraphPanel
                ref={panel}
                open={open}
                node={filled ? node : undefined}
                graph={graph}
                indexName={indexName}
                problem={stale ? memoryErrorMessage(error, t) : ''}
                adding={adding}
                onAdd={canAdd ? () => void add() : undefined}
                onOpen={() => node && onOpen(node.path)}
                onPick={(path) => {
                  pick(path);
                  // The row that was pressed belongs to the note before.
                  panel.current?.focus({ preventScroll: true });
                }}
                onHover={(path) => view?.hover(path)}
                onClose={shut}
              />
            </>
          )}
        </div>
      </div>
    </DialogShell>
  );
}
