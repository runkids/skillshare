import { useEffect, useMemo, useRef, useState } from 'react';
import type { CSSProperties, KeyboardEvent } from 'react';
import { ChevronDown, Search } from 'lucide-react';
import { usePresence } from '../../../hooks/usePresence';
import { useT } from '../../../i18n';
import { folderColour, foldersThatFit } from './noteGraph';
import type { NoteGraph } from './noteGraph';

/** Measures names as the row draws them. Without a canvas (jsdom) it guesses. */
function measurer(size: number) {
  const pen = document.createElement('canvas').getContext('2d');
  if (pen) pen.font = `600 ${size}px ${getComputedStyle(document.body).fontFamily}`;
  return (text: string) => pen?.measureText(text).width ?? text.length * 7;
}

/** The folders in one row, however many there are: what fits, and the rest in a menu. */
export default function GraphFolders({
  folders,
  chosen,
  room,
  compact,
  className,
  onChoose,
  onHover,
}: {
  folders: NoteGraph['folders'];
  chosen: string;
  room: number;
  compact: boolean;
  className: string;
  onChoose: (name: string) => void;
  onHover: (name: string) => void;
}) {
  const t = useT();
  const [open, setOpen] = useState(false);
  // Up to a thousand rows, which a closed menu does not keep.
  const { shown: filled } = usePresence(open, 150);
  const [query, setQuery] = useState('');
  const box = useRef<HTMLDivElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const field = useRef<HTMLInputElement>(null);
  const all = t('memory.graph.allFolders', { count: folders.length });
  const shown = useMemo(() => {
    const wide = measurer(compact ? 12 : 12.5);
    const count = new Map(folders.map((f) => [f.name, `${f.count}`]));
    const width = (name: string) => wide(name) + (compact ? 27 : 42 + wide(count.get(name) ?? ''));
    return new Set(
      foldersThatFit(
        folders.map((f) => f.name),
        width,
        room - 8,
        wide(all) + 44,
        chosen,
      ),
    );
  }, [folders, chosen, room, compact, all]);

  useEffect(() => {
    if (!open) return;
    field.current?.focus({ preventScroll: true });
    const away = (e: PointerEvent) => {
      if (!box.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener('pointerdown', away, true);
    return () => document.removeEventListener('pointerdown', away, true);
  }, [open]);
  const shut = () => {
    setOpen(false);
    onHover('');
    button.current?.focus({ preventScroll: true });
  };
  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === 'Escape') {
      // Only the menu closes, not what is behind it.
      e.preventDefault();
      shut();
      return;
    }
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
    e.preventDefault();
    const stops = [...e.currentTarget.querySelectorAll<HTMLElement>('input, button')];
    const at = stops.indexOf(document.activeElement as HTMLElement);
    const next = at + (e.key === 'ArrowDown' ? 1 : -1);
    stops[Math.max(0, Math.min(stops.length - 1, next))].focus();
  };

  if (!folders.length) return null;
  const asked = query.trim().toLowerCase();
  const listed = filled ? folders.filter((f) => f.name.toLowerCase().includes(asked)) : [];
  const dot = (name: string) => (
    <i
      aria-hidden
      style={{ '--dot': folderColour({ folders }, name, name === chosen) } as CSSProperties}
    />
  );
  const hover = (name: string) => ({
    onMouseEnter: () => onHover(name),
    onMouseLeave: () => onHover(''),
  });
  return (
    <div
      ref={box}
      role="group"
      aria-label={t('memory.graph.folders')}
      className={`ss-map-tools ss-graph-folders ${compact ? 'compact' : ''} ${className}`}
    >
      {folders
        .filter((f) => shown.has(f.name))
        .map(({ name, count }) => (
          <button
            key={name}
            type="button"
            className="ss-btn ghost sm"
            aria-pressed={name === chosen}
            onClick={() => onChoose(name)}
            {...hover(name)}
          >
            {dot(name)}
            <bdi className="truncate">{name}</bdi>
            {!compact && <small>{count}</small>}
          </button>
        ))}
      {shown.size < folders.length && (
        <button
          ref={button}
          type="button"
          className="ss-btn ghost sm"
          aria-expanded={open}
          onClick={() => {
            setQuery('');
            setOpen(!open);
          }}
        >
          {all}
          <ChevronDown size={12} strokeWidth={2} aria-hidden />
        </button>
      )}
      <div className={`ss-graph-menu ${open ? 'on' : ''}`} inert={!open} onKeyDown={onKeyDown}>
        <label>
          <Search size={14} className="shrink-0" />
          <input
            ref={field}
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t('memory.graph.findFolder')}
            aria-label={t('memory.graph.findFolder')}
          />
        </label>
        <div className="list">
          {listed.map(({ name, count }) => (
            <button
              key={name}
              type="button"
              className="ss-graph-row"
              aria-pressed={name === chosen}
              title={name}
              onClick={() => {
                onChoose(name);
                shut();
              }}
              {...hover(name)}
            >
              {dot(name)}
              <bdi className="min-w-0 flex-1 truncate">{name}</bdi>
              <small>{count}</small>
            </button>
          ))}
          {filled && listed.length === 0 && <p>{t('memory.graph.noFolder')}</p>}
        </div>
      </div>
    </div>
  );
}
