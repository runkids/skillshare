import type { CSSProperties, Ref } from 'react';
import { ArrowUpRight, Plus, TriangleAlert, X } from 'lucide-react';
import { useT } from '../../../i18n';
import IconButton from '../../IconButton';
import Spinner from '../../Spinner';
import { folderColour } from './noteGraph';
import type { GraphNode, NoteGraph } from './noteGraph';

/** What the picture says about a note: its dot in a list looks the same. */
function Row({
  n,
  graph,
  onPick,
  onHover,
}: {
  n: GraphNode;
  graph: NoteGraph;
  onPick: (path: string) => void;
  onHover: (path: string) => void;
}) {
  return (
    <button
      type="button"
      className="ss-graph-row"
      title={n.path}
      onClick={() => onPick(n.path)}
      onMouseEnter={() => onHover(n.path)}
      onMouseLeave={() => onHover('')}
    >
      <i
        aria-hidden
        className={n.lost ? 'lost' : n.past ? 'past' : ''}
        style={{ '--dot': folderColour(graph, n.folder) } as CSSProperties}
      />
      <span className="min-w-0 flex-1">{n.title}</span>
    </button>
  );
}

/** One note beside the picture: what is to know about it, and what it is linked with. */
export default function GraphPanel({
  ref,
  open,
  node,
  graph,
  indexName,
  problem,
  adding,
  onAdd,
  onOpen,
  onPick,
  onHover,
  onClose,
}: {
  ref: Ref<HTMLElement>;
  open: boolean;
  /** Stays while the panel slides away. */
  node?: GraphNode;
  graph: NoteGraph;
  indexName: string;
  /** Why the links could not be read again. Whether the note is lost is not known then. */
  problem: string;
  adding: boolean;
  /** Lists the note in the index. Left out when it is listed, or cannot be. */
  onAdd?: () => void;
  onOpen: () => void;
  onPick: (path: string) => void;
  onHover: (path: string) => void;
  onClose: () => void;
}) {
  const t = useT();
  const note = node?.note;
  const newer = graph.nodes.find((n) => n.path === note?.superseded_by);
  const notice = !note
    ? ''
    : note.invalid
      ? t('memory.invalid')
      : note.archived
        ? t('memory.archive.notice', { date: note.archived, reason: note.archive_reason ?? '' })
        : note.superseded_by
          ? t('memory.fix.superseded.notice', { name: newer?.title ?? note.superseded_by })
          : node.lost
            ? problem || t('memory.fix.unindexed.notice', { index: indexName })
            : node.due
              ? t('memory.fix.review_due.notice')
              : '';
  const lists = node
    ? [
        { name: t('memory.graph.linksTo'), rows: node.out },
        { name: t('memory.graph.linkedFrom'), rows: node.in },
      ].filter(({ rows }) => rows.length > 0)
    : [];
  return (
    <aside
      ref={ref}
      tabIndex={-1}
      aria-label={node?.title}
      className={`ss-graph-panel ${open ? 'on' : ''}`}
      inert={!open}
    >
      {node && (
        <>
          <div className="flex shrink-0 items-start gap-2 pt-2.5 pe-2.5 pb-2.5 ps-[18px]">
            <div className="min-w-0 flex-1 pt-[7px]">
              <h3 className="line-clamp-3 text-[15px] font-semibold leading-[1.3] [overflow-wrap:anywhere]">
                {node.title}
              </h3>
              <p
                dir="ltr"
                title={node.path}
                className="mt-0.5 line-clamp-2 font-mono text-[12px] text-ink-3 [overflow-wrap:anywhere] rtl:text-right"
              >
                {node.path}
              </p>
            </div>
            <IconButton icon={<X size={16} />} label={t('common.close')} onClick={onClose} />
          </div>
          {/* Another note starts at the top. */}
          <div key={node.path} className="ss-graph-about">
            {note?.metadata?.description && (
              <p className="mx-[18px] mb-2.5 text-[13px] leading-[1.55] text-ink-2 [overflow-wrap:anywhere]">
                {note.metadata.description}
              </p>
            )}
            {notice && (
              <p className="mx-[18px] mb-2.5 flex gap-2 text-[13px] leading-[1.5] [overflow-wrap:anywhere]">
                <TriangleAlert size={14} className="mt-[3px] shrink-0 text-warn" aria-hidden />
                <span className="min-w-0">{notice}</span>
              </p>
            )}
            <div className="ss-graph-links">
              {lists.length === 0 && <p>{t('memory.graph.noLinks')}</p>}
              {lists.map(({ name, rows }) => (
                <section key={name} aria-label={name}>
                  <h4>{name}</h4>
                  {rows.map((at) => (
                    <Row
                      key={at}
                      n={graph.nodes[at]}
                      graph={graph}
                      onPick={onPick}
                      onHover={onHover}
                    />
                  ))}
                </section>
              ))}
            </div>
          </div>
          <div className="ss-graph-acts">
            {onAdd && (
              <button type="button" className="ss-graph-row" onClick={onAdd} disabled={adding}>
                {adding ? <Spinner size="sm" /> : <Plus size={16} aria-hidden />}
                <span>{t('memory.fix.unindexed.action', { index: indexName })}</span>
              </button>
            )}
            <button type="button" className="ss-graph-row" onClick={onOpen}>
              <ArrowUpRight size={16} aria-hidden />
              <span>{t('memory.graph.open')}</span>
            </button>
          </div>
        </>
      )}
    </aside>
  );
}
