import { useEffect, useRef, useState } from 'react';
import type { CSSProperties } from 'react';
import { FileText, Folder, FolderPlus, TriangleAlert } from 'lucide-react';
import type { AvailableTarget, Extra } from '../../api/client';
import { useMeasure } from '../../hooks/useMeasure';
import { plural, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { lightLags, wire, wirePoint } from '../../lib/wires';
import AgentTile from '../AgentTile';
import { statusLabel } from '../instructions/instructionsView';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { Input } from '../Input';
import Pile from '../Pile';
import ScrollList, { MoreBelow } from '../ScrollList';
import SegmentedControl from '../SegmentedControl';
import Tooltip from '../Tooltip';
import Wire from '../Wire';
import { SEARCH_PAST, extrasMap, linksOf, mapHeight, mapLayout, neighbor } from './extrasMap';
import type { MapBox, MapItem, MapLink, MapSide } from './extrasMap';

// The width the picture has in a full-size dialog, until it is measured.
const WIDTH = 886;
const ICON = 34;
// How long a pick takes to settle, with the last card's delay.
const MOVE_MS = 1100;
const LEAVE_MS = 200;

interface Props {
  extras: Extra[];
  known: AvailableTarget[];
  /** Set for a project's own extras: its targets are folders in this one. */
  project?: { name: string; path: string };
  /** The extra to open on. */
  start?: string;
  /** Project extras exist, and are not in here. */
  elsewhere?: boolean;
  onClose: () => void;
}

interface Leaving {
  box: MapBox;
  dx: number;
  dy: number;
}

/** A folder of files, or a single one. */
function ExtraIcon({ extra, size, className }: { extra: Extra; size: number; className?: string }) {
  const Icon = extra.file ? FileText : FolderPlus;
  return <Icon size={size} className={className} aria-hidden="true" />;
}

function ItemMark({ item }: { item: MapItem }) {
  if (item.side === 'target')
    return (
      <AgentTile
        target={item.target}
        iconSize={20}
        className="!h-[34px] !w-[34px]"
        fallback={<Folder size={18} className="text-ink-3" />}
      />
    );
  return (
    <span className={`ss-node-i ${item.gone ? 'plain' : ''}`}>
      <ExtraIcon extra={item.extra} size={18} />
    </span>
  );
}

/** A path short enough for a card, keeping its end: that is what tells folders apart. */
const shortName = (name: string) =>
  name.length <= 24 ? name : `…${name.slice(-23).replace(/^[^\\/]*(?=[\\/])/, '')}`;

/** Which targets each extra syncs to: a list, and beside it what the picked item is tied to. */
export default function ExtrasMapDialog({
  extras,
  known,
  project,
  start,
  elsewhere,
  onClose,
}: Props) {
  const t = useT();
  const map = extrasMap(extras, known, project?.path);
  const items: MapItem[] = [...map.extras, ...map.targets];
  const [picked, setPicked] = useState(start === undefined ? '' : `e:${start}`);
  const focus =
    items.find((item) => item.id === picked) ??
    // Opens on something to see: an extra without targets has no lines.
    map.extras.find((item) => linksOf(map, item.id).length > 0) ??
    map.extras[0];
  const [query, setQuery] = useState('');
  const [over, setOver] = useState('');
  const [leaving, setLeaving] = useState<Leaving[]>([]);
  // Which way the picked box comes in: along the list, or 0 when it was already there.
  const [turn, setTurn] = useState(0);
  const [moving, setMoving] = useState(false);
  const [scroll, setScroll] = useState(0);
  // A pick from a scrolled picture starts it anew: there is no place to move from.
  const [round, setRound] = useState(0);
  const [stageRef, stageWidth] = useMeasure<HTMLDivElement>('clientWidth');
  const [viewRef, viewHeight] = useMeasure<HTMLDivElement>('offsetHeight');
  const scroller = useRef<HTMLDivElement>(null);
  const list = useRef<HTMLDivElement>(null);
  // Set when a pick takes the focused card away: the focus then goes to the picked row.
  const refocus = useRef(false);
  const wanted = mapHeight(map);
  const width = stageWidth || WIDTH;
  const view = viewHeight || wanted;

  useEffect(() => {
    if (!moving) return;
    const gone = setTimeout(() => setLeaving([]), LEAVE_MS);
    const still = setTimeout(() => setMoving(false), MOVE_MS);
    return () => {
      clearTimeout(gone);
      clearTimeout(still);
    };
    // Each pick starts both over.
  }, [moving, picked]);
  const focusId = focus?.id;
  useEffect(() => {
    const row = list.current?.querySelector<HTMLElement>('[aria-pressed="true"]');
    row?.scrollIntoView?.({ block: 'nearest' });
    if (refocus.current) row?.focus();
    refocus.current = false;
  }, [focusId]);

  if (!focus) return null;
  const { depth, boxes } = mapLayout(map, focus.id, width, view);
  const left = focus.side === 'extra';

  const pick = (id: string) => {
    if (id === focus.id) return;
    const next = items.find((item) => item.id === id)!;
    const same = next.side === focus.side;
    const order = Math.sign(items.indexOf(next) - items.indexOf(focus));
    const kept = new Set(mapLayout(map, id, width, view).boxes.map((box) => box.id));
    setOver('');
    // A search in the other list says nothing about this one.
    if (!same) setQuery('');
    setTurn(same ? order : 0);
    setPicked(id);
    if (scroll > 0) {
      // The cards are made anew, so a focus on one of them would be lost.
      refocus.current = scroller.current?.contains(document.activeElement) ?? false;
      if (scroller.current) scroller.current.scrollTop = 0;
      setScroll(0);
      setRound(round + 1);
      setLeaving([]);
      return;
    }
    setMoving(true);
    setLeaving(
      boxes
        .filter((box) => !kept.has(box.id))
        .map((box) => ({
          box,
          dx: box.main || !same ? 0 : left ? 10 : -10,
          dy: box.main ? -44 * order : 0,
        })),
    );
  };
  const show = (side: MapSide) => {
    if (side === focus.side) return;
    const to = neighbor(map, focus.id, side);
    if (to) pick(to);
  };

  const files = (item: MapItem) =>
    item.side === 'target'
      ? ''
      : item.gone
        ? t('extras.status.sourceMissing')
        : item.extra.file
          ? t('extras.singleFile')
          : t(plural('extras.files', item.extra.file_count), { count: item.extra.file_count });
  const nameOf = (item: MapItem) =>
    item.side === 'target' && !item.target ? shortName(item.name) : item.name;
  const mono = (item: MapItem) => (item.side === 'target' && item.target ? '' : 'font-mono');
  const troubles = (links: MapLink[]) => links.filter((link) => link.trouble).length;

  const find = map.extras.length > SEARCH_PAST || map.targets.length > SEARCH_PAST;
  const wantedText = query.trim().toLowerCase();
  const rows = (left ? map.extras : map.targets).filter((item) =>
    item.name.toLowerCase().includes(wantedText),
  );
  const firstFolder = map.targets.some((item) => item.target)
    ? rows.find((item) => item.side === 'target' && !item.target)
    : undefined;
  const trouble = troubles(map.links);

  // The picked box stays in sight while its cards scroll.
  const at = (box: MapBox) => ({ ...box, y: box.y + (box.main ? scroll : 0) });
  const main = at(boxes[0]);
  const scrolls = depth > view;
  const lines = boxes.slice(1).map((box) => {
    const [from, to] = left ? [main, box] : [box, main];
    const ends = [from.x + from.w, from.y + from.h / 2, to.x, to.y + to.h / 2] as const;
    // A line to a card out of sight would only fill the edge.
    const y = box.y + box.h / 2 - scroll;
    const sight = scrolls ? Math.max(0, Math.min(1, (y - 2) / 24, (view - 34 - y) / 24)) : 1;
    const link = box.link!;
    return {
      link,
      box,
      from: link.extra,
      to: link.target,
      d: wire(...ends),
      x0: ends[0],
      x1: ends[2],
      tone: link.gone ? ('none' as const) : link.trouble ? ('warn' as const) : ('ok' as const),
      sight,
      say: wirePoint(...ends, left ? 0.8 : 0.2),
    };
  });
  const lit = lines.filter((line) => line.tone === 'ok');
  const lags = lightLags(lit);
  const below = boxes.filter((box) => !box.main && box.y + box.h / 2 - scroll > view - 34).length;

  const card = (raw: MapBox, out?: Leaving) => {
    const box = at(raw);
    const item = items.find(({ id }) => id === box.id)!;
    const { link, h, slim } = box;
    const own = linksOf(map, item.id);
    const gone = item.side === 'extra' && item.gone;
    const two = !slim && link?.paths.length === 2 && h > 60 && item.side === 'target';
    const up = two ? 9 : 0;
    const size = box.main ? 50 : slim ? 24 : ICON;
    const nameX = slim ? 44 : 58;
    const icon: CSSProperties = {
      left: box.main ? (box.w - size) / 2 : slim ? 10 : 12,
      top: box.main ? 22 : (h - size) / 2,
      scale: size / ICON,
    };
    const tag = link && !gone ? link.tag : '';
    const name: CSSProperties = box.main
      ? // Centered by its own width, which it is then drawn 1.2 times of.
        { left: '50%', top: 82, scale: 1.2, translate: '-60% 0', maxWidth: 170 }
      : {
          left: nameX,
          top: slim ? h / 2 - 9 : h / 2 - 18 - up,
          scale: 1,
          translate: '0 0',
          maxWidth: box.w - nameX - 24 - (tag ? tag.length * 6.7 + 14 : 0),
        };
    const pile = item.side === 'extra' && !item.extra.file && box.main;
    const path = link?.paths[0] ?? '';
    const more = (link?.paths.length ?? 0) - 1;
    const order = boxes.findIndex((other) => other.id === box.id);
    const style: Record<string, string | number> = {
      width: box.w,
      height: h,
      transform: `translate(${box.x}px, ${box.y}px)`,
      '--at': `${box.main ? 0 : 0.15 + Math.min(0.24, 0.024 * order)}s`,
      '--dx': `${out ? out.dx : box.main ? 0 : left ? -14 : 14}px`,
      '--dy': `${out ? out.dy : box.main ? 44 * turn : 0}px`,
    };
    return (
      <button
        key={item.id}
        type="button"
        tabIndex={out ? -1 : undefined}
        aria-hidden={out ? true : undefined}
        aria-current={box.main || undefined}
        className={`ss-node ss-mapbox ${box.main ? 'on' : ''} ${pile ? 'pile' : ''} ${gone ? 'gone' : ''} ${gone || item.side === 'target' ? 'quiet' : ''} ${out ? 'out' : ''}`}
        style={style as CSSProperties}
        title={[item.name, ...(link?.paths ?? [])].join('\n')}
        onClick={() => pick(item.id)}
        onMouseEnter={() => setOver(box.main ? '' : item.id)}
        onMouseLeave={() => setOver('')}
        onFocus={() => setOver(box.main ? '' : item.id)}
        onBlur={() => setOver('')}
      >
        {pile && <Pile />}
        <span className="i" style={icon}>
          <ItemMark item={item} />
        </span>
        <span className={`n truncate ${mono(item)}`} style={name}>
          {nameOf(item)}
        </span>
        {tag && (
          <span className="ss-tag" style={{ right: 12, top: slim ? h / 2 - 10 : h / 2 - 19 - up }}>
            <Tooltip content={link?.copies ? t('extras.copyTip') : undefined}>{tag}</Tooltip>
          </span>
        )}
        {!slim && !box.main && (
          <span
            className={`s text-[11.5px] leading-[17px] ${gone ? 'text-bad' : 'text-ink-3'} ${item.side === 'target' ? 'font-mono' : ''}`}
            style={{ left: nameX, right: 12, top: h / 2 + 1 - up }}
          >
            <span
              dir={item.side === 'extra' || (more > 0 && !two) ? undefined : 'ltr'}
              className="block truncate rtl:text-right"
            >
              {item.side === 'extra'
                ? files(item)
                : more > 0 && !two
                  ? t(plural('extras.map.more', more), { path, count: more })
                  : path}
            </span>
            {two && (
              <span dir="ltr" className="block truncate rtl:text-right">
                {link?.paths[1]}
              </span>
            )}
          </span>
        )}
        {box.main && (
          <span
            className={`b inset-x-3 bottom-5 text-center text-[12.5px] leading-[18px] ${gone ? 'text-bad' : 'text-ink-2'}`}
          >
            <span className="block truncate">
              {(item.side === 'extra'
                ? [
                    files(item),
                    own.length > 0
                      ? t(plural('instructions.shared.count', own.length), { count: own.length })
                      : t('extras.map.noTargets'),
                  ]
                : [
                    item.target ? '' : t('extras.modal.syncFolder'),
                    t(plural('projects.content.extras', own.length), { count: own.length }),
                  ]
              )
                .filter(Boolean)
                .join(' · ')}
            </span>
            {item.side === 'extra' && item.extra.source_type === 'per-extra' && (
              <span className="block truncate text-xs text-ink-3">
                {t('extras.map.source', { path: shortName(shortenHome(item.extra.source_dir)) })}
              </span>
            )}
          </span>
        )}
      </button>
    );
  };

  const title = project
    ? t('extras.map.projectTitle', { project: project.name })
    : t('extras.map.title');
  return (
    <DialogShell open onClose={onClose} maxWidth="6xl" padding="none" ariaLabel={title}>
      <DialogHeader
        title={title}
        subtitle={t(
          project
            ? 'extras.map.projectLead'
            : elsewhere
              ? 'extras.map.elsewhere'
              : 'extras.map.lead',
        )}
        onClose={onClose}
        className="sep"
      >
        {trouble > 0 && (
          <span className="ss-st warn ml-auto shrink-0 self-center">
            {t(plural('extras.map.needSync', trouble), { count: trouble })}
          </span>
        )}
      </DialogHeader>
      <div className="flex min-h-0" style={{ height: wanted }}>
        <div className="flex w-[264px] shrink-0 flex-col [border-right:var(--sep)]">
          <div className="flex flex-col gap-2 p-3 pb-2">
            <SegmentedControl
              className="!flex !flex-nowrap *:flex-1"
              value={focus.side}
              onChange={show}
              options={[
                { value: 'extra', label: t('extras.title'), count: map.extras.length },
                {
                  value: 'target',
                  label: t('targets.title'),
                  count: map.targets.length,
                  disabled: map.targets.length === 0,
                },
              ]}
            />
            {find && (
              <Input
                size="sm"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                aria-label={t('mcp.tools.search')}
                placeholder={t('mcp.tools.search')}
              />
            )}
          </div>
          <div ref={list} className="flex min-h-0 flex-1 flex-col">
            <ScrollList
              key={focus.side}
              className=""
              more={(count) => t(plural('extras.map.below', count), { count })}
            >
              {rows.map((item) => {
                const links = linksOf(map, item.id);
                const gone = item.side === 'extra' && item.gone;
                const need = troubles(links);
                const on = item.id === focus.id;
                const why = t(plural('extras.map.needSync', need), { count: need });
                return (
                  <div key={item.id} className="px-3 last:pb-3">
                    {item === firstFolder && (
                      <div className="ss-nvg">{t('extras.map.folders')}</div>
                    )}
                    <button
                      type="button"
                      aria-pressed={on}
                      title={item.name}
                      className={`ss-nv w-full text-left text-[13px] ${on ? 'on' : ''}`}
                      onClick={() => pick(item.id)}
                    >
                      {item.side === 'extra' && (
                        <ExtraIcon
                          extra={item.extra}
                          size={16}
                          className={`shrink-0 ${on ? '' : 'text-ink-3'}`}
                        />
                      )}
                      {item.side === 'target' && (
                        <AgentTile
                          target={item.target}
                          size="sm"
                          fallback={<Folder size={12} className="text-ink-3" />}
                        />
                      )}
                      <span className={`min-w-0 flex-1 truncate ${mono(item)}`}>
                        {nameOf(item)}
                      </span>
                      {gone && (
                        // An icon, so it does not take only its color to tell it from the dot.
                        <span
                          role="img"
                          aria-label={t('extras.status.sourceMissing')}
                          title={t('extras.status.sourceMissing')}
                          className="shrink-0 text-bad"
                        >
                          <TriangleAlert size={14} aria-hidden="true" />
                        </span>
                      )}
                      {!gone && links.length === 0 && (
                        <span className="shrink-0 text-xs font-normal text-ink-3">
                          {t('extras.map.noTargets')}
                        </span>
                      )}
                      {!gone && need > 0 && (
                        <span
                          role="img"
                          aria-label={why}
                          title={why}
                          className="size-[7px] shrink-0 rounded-full bg-warn"
                        />
                      )}
                    </button>
                  </div>
                );
              })}
              {rows.length === 0 && (
                <p className="px-5 py-2 text-[13px] text-ink-3">{t('resources.noMatches.title')}</p>
              )}
            </ScrollList>
          </div>
        </div>
        <div ref={stageRef} className="ss-rel ss-stage relative min-w-0 flex-1">
          <div ref={viewRef} className="pointer-events-none absolute inset-0" />
          <div
            ref={scroller}
            className="absolute inset-0 overflow-y-auto overflow-x-hidden"
            onScroll={(e) => {
              setMoving(false);
              setLeaving((boxes) => (boxes.length > 0 ? [] : boxes));
              setScroll(e.currentTarget.scrollTop);
            }}
          >
            <div
              key={round}
              className={`relative ${moving ? 'moving' : ''}`}
              style={{ height: depth }}
            >
              {/* The plain lines on top of the dashed ones where they run together. */}
              {[...lines]
                .sort((a, b) => Number(a.tone === 'ok') - Number(b.tone === 'ok'))
                .map((line) => (
                  <Wire
                    key={line.link.key}
                    d={line.d}
                    x0={line.x0}
                    x1={line.x1}
                    tone={line.tone}
                    width={width}
                    start={left ? 'left' : 'right'}
                    at={0.08}
                    className={over === '' ? '' : over === line.box.id ? 'lit' : 'faint'}
                    opacity={line.sight < 1 ? line.sight : undefined}
                    light="on"
                    lightAt={0.45}
                    lag={lags[lit.indexOf(line)]}
                  />
                ))}
              {lines.map(
                ({ link, say, sight }) =>
                  link.trouble && (
                    <span
                      key={`${focus.id} ${link.key}`}
                      className="ss-say warn pointer-events-none whitespace-nowrap"
                      style={
                        {
                          left: say.x,
                          top: say.y,
                          transform: 'translate(-50%, -50%)',
                          opacity: sight < 1 ? sight : undefined,
                          '--at': '0.35s',
                        } as CSSProperties
                      }
                    >
                      {statusLabel(link.trouble, t)}
                    </span>
                  ),
              )}
              {/* In one fixed order: a box keeps its element, and so its place, from pick to pick. */}
              {items.map((item) => {
                const box = boxes.find(({ id }) => id === item.id);
                const out = leaving.find((gone) => gone.box.id === item.id);
                return box ? card(box) : out && card(out.box, out);
              })}
            </div>
          </div>
          {scrolls && below > 0 && (
            <MoreBelow
              text={t(plural('extras.map.below', below), { count: below })}
              onClick={() => scroller.current?.scrollTo({ top: depth, behavior: 'smooth' })}
            />
          )}
        </div>
      </div>
    </DialogShell>
  );
}
