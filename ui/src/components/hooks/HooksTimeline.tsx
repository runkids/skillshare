import {
  useEffect,
  useLayoutEffect,
  useMemo,
  useState,
  type CSSProperties,
  type KeyboardEvent,
  type ReactNode,
  useRef,
} from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  Ban,
  CircleOff,
  Code,
  GitBranch,
  Layers,
  Pencil,
  Play,
  Plus,
  Repeat,
  Square,
  Table,
  Unplug,
} from 'lucide-react';
import type { HookInventory } from '../../api/hooks';
import { useMediaQuery } from '../../hooks/useMediaQuery';
import { plural, useI18n, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import HookPicture from './HookPicture';
import EmptyState from '../EmptyState';
import Spinner from '../Spinner';
import MapFoot from '../relation-map/MapFoot';
import { Panel } from '../relation-map/MapMenus';
import { anchorIn, type Anchor } from '../relation-map/mapLayout';
import { useMapMenu, usePressOutside } from '../relation-map/useMapMenu';
import { usePanZoom } from '../relation-map/usePanZoom';
import { joinList } from '../targets/targetView';
import { catalogQuery, eventDescription, type HookCatalog } from './hookCatalog';
import HooksMomentDialog from './HooksMomentDialog';
import HooksTimelineList from './HooksTimelineList';
import {
  LOOPS,
  MOMENTS,
  STEPS,
  cellHooks,
  hookTimeline,
  momentKey,
  waitsFor,
  pillFate,
  pillOnly,
  playStep,
  whenKey,
  type HookPill,
  type Moment,
  type OffLane,
  type Timeline,
  type TimelineEvent,
  type TimelineLane,
} from './hookTimeline';
import { agentOfKey, keyLabel } from './hooksView';
import { G, barRoom, clearsBar, colX, layoutOf } from './timelineLayout';

export interface TimelineProps {
  data: HookInventory;
  accounts: Record<string, string>;
  paths: Record<string, string>;
  onEdit: (name: string) => void;
  onAdd: () => void;
}

/** How long a walk stays on one moment: long enough to read what runs there. */
const STEP_MS = 2200;
const MENU_W = 300;
const WIDE = '(min-width: 768px)';
/** What the buttons keep clear on each side of them. */
const TOOL_GAP = 32;
/** Hooks named on a row beside the line; the rest are counted, and the list tab has them all. */
const OFF_SHOWN = 4;
const OFF_ICON = { code: Code, git: GitBranch, gone: Unplug, none: CircleOff } as const;

const at = (x: number, y: number): CSSProperties => ({ transform: `translate(${x}px, ${y}px)` });

/** The hooks along one conversation: a line per target, a point per moment. */
export default function HooksTimeline(props: TimelineProps) {
  const { data: catalog, error } = useQuery(catalogQuery);
  const wide = useMediaQuery(WIDE);
  const t = useT();
  const timeline = useMemo(
    () => (catalog ? hookTimeline(props.data, catalog) : null),
    [props.data, catalog],
  );
  if (!timeline || !catalog)
    return error ? (
      <div className="ss-note bad">
        <span className="flex-1">{error.message}</span>
      </div>
    ) : (
      <div className="grid h-40 place-items-center">
        <Spinner />
      </div>
    );
  // Nothing to draw a line for: say so, as the list does, instead of seven moments over nothing.
  if (timeline.lanes.length === 0 && timeline.off.length === 0)
    return (
      <EmptyState
        picture={<HookPicture />}
        title={t('hooks.empty')}
        pictureText={t('hooks.emptyHint')}
        action={
          <Button variant="primary" onClick={props.onAdd}>
            <Plus size={15} />
            {t('hooks.add')}
          </Button>
        }
      />
    );
  return wide ? (
    <div className="ss-map-pane">
      <Drawing {...props} timeline={timeline} catalog={catalog} />
    </div>
  ) : (
    <HooksTimelineList {...props} timeline={timeline} />
  );
}

/** A menu names what it is about, not where that stands: the lanes can change under it. */
type Menu =
  | { type: 'cell'; lane: string; col: number; at: Anchor }
  | { type: 'moment'; col: number; at: Anchor }
  | { type: 'lane'; lane: string; at: Anchor }
  | { type: 'unused'; at: Anchor }
  /** The hooks of a row beside the line that the row has no room to name. */
  | { type: 'more'; row: string; at: Anchor };

function Drawing({
  data,
  accounts,
  paths,
  onEdit,
  onAdd,
  timeline,
  catalog,
}: TimelineProps & { timeline: Timeline; catalog: HookCatalog }) {
  const t = useT();
  const { locale } = useI18n();
  /** The box's size, and whether the bar fits between the two groups of buttons; above them when not. */
  const [fits, setFits] = useState({ w: 1200, h: 700, beside: true });
  const { beside } = fits;
  const [layout, roomy] = useMemo(() => {
    const bare = layoutOf(timeline, 0);
    return [
      layoutOf(timeline, barRoom(fits, bare, fits.beside)),
      clearsBar(fits, bare, fits.beside),
    ];
  }, [timeline, fits]);
  /** The walk took the whole pane itself, for want of room, and gives it back when it ends. */
  const tookPane = useRef(false);
  const { menu, setMenu, openMenu, opener } = useMapMenu<Menu>();
  const [full, setFull] = useState(false);
  /** The step of a walk through one conversation; null while it is not playing. */
  const [step, setStep] = useState<number | null>(null);
  const [comparing, setComparing] = useState<Moment | null>(null);
  const {
    box,
    world,
    percent,
    onPointerDown,
    onPointerMove,
    endDrag,
    reveal,
    fit,
    zoomIn,
    zoomOut,
    hold,
    toBox,
  } = usePanZoom({
    h: layout.h,
    w: layout.w,
    focus: null,
    onMove: () => setMenu(null),
    onLift: () => {},
  });

  useEffect(() => {
    if (step === null) return;
    const id = window.setTimeout(
      () => setStep((s) => (s !== null && s + 1 < STEPS.length ? s + 1 : null)),
      STEP_MS,
    );
    return () => clearTimeout(id);
  }, [step]);
  // However the walk ends (its last step, Stop, Escape), a pane it took goes back.
  useEffect(() => {
    if (step !== null || !tookPane.current) return;
    tookPane.current = false;
    hold();
    setFull(false);
  }, [step, hold]);
  usePressOutside(box, menu !== null, () => setMenu(null));
  // The buttons are as wide as their words, so the room they leave is measured, not assumed.
  useLayoutEffect(() => {
    const el = box.current;
    if (!el || typeof ResizeObserver === 'undefined') return;
    const tools = [...el.querySelectorAll<HTMLElement>('.ss-map-foot .ss-map-tools')];
    const bar = el.querySelector<HTMLElement>('.ss-tl-bar');
    const look = () => {
      const next = {
        // In steps, so a window being dragged lays the drawing out again only now and then.
        w: Math.floor(el.clientWidth / 40) * 40,
        h: Math.floor(el.clientHeight / 40) * 40,
        beside:
          el.clientWidth - (bar?.offsetWidth ?? 0) >=
          2 * (Math.max(0, ...tools.map((x) => x.offsetWidth)) + TOOL_GAP),
      };
      setFits((was) =>
        was.w === next.w && was.h === next.h && was.beside === next.beside ? was : next,
      );
    };
    const ro = new ResizeObserver(look);
    [el, ...tools].forEach((x) => ro.observe(x));
    look();
    return () => ro.disconnect();
  }, [box]);

  const label = (key: string) => keyLabel(accounts, key);
  const names = (keys: string[]) => joinList(keys.map(label), locale);
  const say = (lane: TimelineLane, e: TimelineEvent) =>
    eventDescription(t, lane.agent, e.name, e.description);
  /** A dialog opened from a menu goes back to what opened the menu: the menu's row is gone by then. */
  const leaveMenu = (then: () => void) => {
    opener.current?.focus({ preventScroll: true });
    setMenu(null);
    then();
  };
  const anchor = (x: number, y0: number, y1: number) => anchorIn(toBox, x, y0, y1, MENU_W);
  /** Under the button that was pressed, wherever its row's text put it. */
  const under = (e: { currentTarget: Element }) => {
    const b = e.currentTarget.getBoundingClientRect();
    const r = box.current!.getBoundingClientRect();
    const here = (_: number, y: number) => ({
      x: (b.left + b.right) / 2 - r.left,
      y: y - r.top,
      w: r.width,
      h: r.height,
    });
    return anchorIn(here, 0, b.top, b.bottom, MENU_W);
  };
  const toggleFull = () => {
    tookPane.current = false;
    hold();
    setFull(!full);
    setMenu(null);
  };
  /** Starts or ends the walk. Where the bar would cover rows, the walk has the whole pane meanwhile. */
  const walk = (on: boolean) => {
    setMenu(null);
    setStep(on ? 0 : null);
    if (on && !full && !roomy) {
      tookPane.current = true;
      hold();
      setFull(true);
    }
  };
  const onEsc = (e: KeyboardEvent) => {
    if (e.key !== 'Escape' || !(menu || step !== null || full)) return;
    e.stopPropagation();
    e.preventDefault();
    if (menu) {
      setMenu(null);
      opener.current?.focus({ preventScroll: true });
    } else if (step !== null) walk(false);
    else toggleFull();
  };

  const playing = step !== null;
  const now = playing ? MOMENTS.indexOf(STEPS[step]) : -1;
  const told = playing ? playStep(timeline.lanes, STEPS[step]) : null;
  const inLoop = (id: (typeof LOOPS)[number]['id']) => {
    const loop = LOOPS.find((l) => l.id === id)!;
    return now >= MOMENTS.indexOf(loop.to) && now <= MOMENTS.indexOf(loop.from);
  };
  const midY = G.momentY + G.momentH / 2;
  const railEnd = colX(MOMENTS.length - 1) + 40;

  /* What a press on a point, a moment or a target shows. */
  const hookRow = (lane: TimelineLane, pill: HookPill) => {
    const fate = pillFate(pill);
    const when = pill.broken
      ? t('hooks.fix.needed')
      : pill.off
        ? t('hooks.timeline.cell.off')
        : fate === 'some'
          ? t('hooks.timeline.cell.only', { matcher: pillOnly(pill).join(', ') })
          : t('hooks.timeline.cell.always');
    const unit = t(`hooks.unit.${lane.timeoutUnit}`);
    // A hook that always runs can still have commands of its own that wait for a matcher.
    const several = pill.runs.length > 1;
    return (
      <button
        key={pill.name}
        type="button"
        className="hook"
        onClick={() => leaveMenu(() => onEdit(pill.name))}
      >
        <span className="grow">
          <b>{pill.name}</b>
          <small>{when}</small>
          {pill.runs.map((run, n) => {
            const notes = [
              several && fate === 'always' && waitsFor(run).length > 0
                ? t('hooks.timeline.cell.only', { matcher: waitsFor(run).join(', ') })
                : '',
              run.timeout ? t('hooks.timeline.cell.timeout', { n: run.timeout, unit }) : '',
            ].filter(Boolean);
            return (
              (run.command || notes.length > 0) && (
                <span key={n} className="contents">
                  {run.command && (
                    <small className="cmd" title={run.command}>
                      {run.command}
                    </small>
                  )}
                  {notes.length > 0 && <small>{notes.join(' · ')}</small>}
                </span>
              )
            );
          })}
        </span>
        <Pencil size={14} className="shrink-0 text-ink-3" />
      </button>
    );
  };
  const addRow = (
    <button type="button" onClick={() => leaveMenu(onAdd)}>
      <Plus size={14} className="text-ink-3" />
      {t('hooks.add')}
    </button>
  );
  // What a menu is about can go while it is open: the page reads the hooks again after every change.
  const laneOf = (key: string) => timeline.lanes.find((l) => l.key === key);
  const menuLane = menu?.type === 'cell' || menu?.type === 'lane' ? laneOf(menu.lane) : undefined;
  const menuEvents =
    menu?.type === 'cell' && menuLane
      ? menu.col >= MOMENTS.length
        ? menuLane.other
        : menuLane.cells[menu.col]
      : null;
  const offKey = (lane: OffLane) => `${lane.kind}:${lane.key}`;
  const offText = (h: { broken: boolean }) =>
    t(h.broken ? 'hooks.fix.needed' : 'hooks.timeline.cell.off');
  const offLabel = (lane: OffLane) =>
    lane.kind === 'none' ? t('hooks.timeline.off.noneTitle') : label(lane.key);
  let panel: ReactNode = null;
  if (menu?.type === 'cell' && menuLane && menuEvents && menuEvents.length > 0) {
    const lane = menuLane;
    const other = menu.col >= MOMENTS.length;
    const events = menuEvents;
    const title = other ? t('hooks.timeline.other') : t(momentKey(MOMENTS[menu.col]));
    const shown = events.filter((e, i) => e.pills.length > 0 || (!other && i === 0));
    panel = (
      <Panel
        key={`cell:${lane.key}:${menu.col}`}
        at={menu.at}
        label={`${label(lane.key)}, ${title}`}
        width={MENU_W}
      >
        <div className="head">
          <b>{title}</b>
          <span>{label(lane.key)}</span>
        </div>
        {shown.map((e) => (
          <div key={e.name} className="contents">
            <hr />
            <p className="ev">
              <code>{e.name}</code>
              {say(lane, e)}
            </p>
            {e.pills.map((pill) => hookRow(lane, pill))}
            {e.pills.length === 0 && <p className="none">{t('hooks.timeline.cell.empty')}</p>}
          </div>
        ))}
        {!other && events.length > shown.length && (
          <p className="ev">
            {t('hooks.timeline.cell.narrower', {
              events: events
                .filter((e) => !shown.includes(e))
                .map((e) => e.name)
                .join(', '),
            })}
          </p>
        )}
        <hr />
        {addRow}
      </Panel>
    );
  } else if (menu?.type === 'moment') {
    const moment = MOMENTS[menu.col];
    panel = (
      <Panel key={`moment:${menu.col}`} at={menu.at} label={t(momentKey(moment))} width={MENU_W}>
        <div className="head">
          <b>{t(momentKey(moment))}</b>
          <span>{t(whenKey(moment))}</span>
        </div>
        {layout.lanes.length > 0 && <hr />}
        {layout.lanes.map(({ lane }) => {
          const events = lane.cells[menu.col];
          return (
            <div key={lane.key} className="row">
              <AgentIcon target={lane.agent} size={14} />
              <span className="truncate">{label(lane.key)}</span>
              {events ? (
                <code className="ev">
                  {events[0].name}
                  {events.length > 1 && ' …'}
                </code>
              ) : (
                <small>{t('hooks.timeline.noMoment')}</small>
              )}
            </div>
          );
        })}
        <hr />
        <button type="button" onClick={() => leaveMenu(() => setComparing(moment))}>
          <Table size={14} className="text-ink-3" />
          {t('hooks.timeline.compare')}
        </button>
      </Panel>
    );
  } else if (menu?.type === 'lane' && menuLane) {
    const lane = menuLane;
    const path = paths[lane.key];
    panel = (
      <Panel key={`lane:${lane.key}`} at={menu.at} label={label(lane.key)} width={MENU_W}>
        <div className="head">
          <b>{label(lane.key)}</b>
          {path && (
            <span>
              {t('hooks.timeline.lane.writes')} <code>{shortenHome(path)}</code>
            </span>
          )}
        </div>
        {lane.rest.length > 0 && (
          <>
            <hr />
            <p>{t('hooks.timeline.lane.rest', { name: label(lane.key) })}</p>
            <div className="scroll">
              {lane.rest.map((e) => (
                <div key={e.name} className="row rest">
                  <code>{e.name}</code>
                  <small>{eventDescription(t, lane.agent, e.name, e.description)}</small>
                </div>
              ))}
            </div>
          </>
        )}
      </Panel>
    );
  } else if (menu?.type === 'unused' && timeline.unused.length > 0) {
    const title = t(plural('hooks.timeline.unused', timeline.unused.length), {
      count: timeline.unused.length,
    });
    panel = (
      <Panel key="unused" at={menu.at} label={title} width={MENU_W}>
        <div className="head">
          <b>{title}</b>
        </div>
        <hr />
        <div className="scroll">
          {timeline.unused.map((key) => (
            <div key={key} className="row">
              <AgentIcon target={agentOfKey(accounts, key)} size={14} />
              <span className="truncate">{label(key)}</span>
            </div>
          ))}
        </div>
        <hr />
        {addRow}
      </Panel>
    );
  }
  const moreOf = menu?.type === 'more' ? timeline.off.find((l) => offKey(l) === menu.row) : null;
  if (menu?.type === 'more' && moreOf && moreOf.hooks.length > OFF_SHOWN)
    panel = (
      <Panel key={`more:${menu.row}`} at={menu.at} label={offLabel(moreOf)} width={MENU_W}>
        <div className="head">
          <b>{offLabel(moreOf)}</b>
          <span>{t(`hooks.timeline.off.${moreOf.kind}`)}</span>
        </div>
        <hr />
        <div className="scroll">
          {moreOf.hooks.slice(OFF_SHOWN).map((h) => (
            <button
              key={h.name}
              type="button"
              className="hook"
              onClick={() => leaveMenu(() => onEdit(h.name))}
            >
              <span className="grow">
                <b>{h.name}</b>
                {h.off && <small>{offText(h)}</small>}
              </span>
              <Pencil size={14} className="shrink-0 text-ink-3" />
            </button>
          ))}
        </div>
      </Panel>
    );
  const menuGone = menu !== null && panel === null;
  useEffect(() => {
    if (!menuGone) return;
    // The focus was in the menu: keep it in the drawing, where Escape and the arrows still work.
    (opener.current?.isConnected ? opener.current : box.current)?.focus({ preventScroll: true });
    setMenu(null);
  }, [menuGone, setMenu, opener, box]);

  /* One point of a lane: the target's own event, and the hooks on it. */
  const cell = (
    lane: TimelineLane,
    i: number,
    y: number,
    col: number,
    events: TimelineEvent[],
    title: string,
  ) => {
    const hooks = cellHooks(events);
    const shown = events.find((e) => e.pills.length > 0)?.name ?? events[0].name;
    const live = col === now;
    const fires = live && hooks.some((h) => h.fate === 'always');
    const open = menu?.type === 'cell' && menu.lane === lane.key && menu.col === col;
    const top = y + G.cardH / 2 - 34;
    const height = 48 + Math.max(1, hooks.length) * G.pill;
    const spoken = hooks.length
      ? hooks
          .map((h) =>
            h.off
              ? `${h.name} (${t(h.broken ? 'hooks.fix.needed' : 'hooks.timeline.cell.off')})`
              : h.name,
          )
          .join(', ')
      : t('hooks.timeline.cell.empty');
    return (
      <button
        key={`${lane.key}:${col}`}
        type="button"
        className={`ss-tl-cell ${hooks.length ? '' : 'empty'} ${live ? 'live' : ''} ${fires ? 'fires' : ''}`}
        style={{
          left: colX(col) - G.cellW / 2,
          top,
          width: G.cellW,
          height,
          animationDelay: `${260 + col * 40}ms`,
        }}
        aria-expanded={open}
        aria-label={`${label(lane.key)}, ${title}, ${events.map((e) => e.name).join(', ')}: ${spoken}`}
        onClick={() =>
          openMenu({
            type: 'cell',
            lane: lane.key,
            col,
            at: anchor(colX(col), top, top + height),
          })
        }
      >
        <span className="nm">
          <span title={shown}>{shown}</span>
          {events.length > 1 && <Layers size={11} />}
        </span>
        <span className="dot" />
        <span className="hk">
          {hooks.map((h) => {
            const state = !live
              ? ''
              : h.fate === 'always'
                ? 'run'
                : h.fate === 'some'
                  ? 'cond'
                  : 'skip';
            return (
              <span
                key={h.name}
                className={`ss-tl-hk ${h.off ? 'off' : ''} ${state}`}
                style={live ? { transitionDelay: `${i * 45}ms` } : undefined}
              >
                {h.off && <Ban size={11} />}
                <span>{h.name}</span>
              </span>
            );
          })}
          {hooks.length === 0 && (
            <span className="ss-tl-add">
              <Plus size={11} />
              {t('hooks.timeline.cell.add')}
            </span>
          )}
        </span>
      </button>
    );
  };
  return (
    <>
      <section
        ref={box}
        tabIndex={-1}
        aria-label={t('hooks.tab.timeline')}
        className={`ss-map ss-tl ${full ? 'full' : ''} ${playing ? 'playing' : ''} ${beside ? '' : 'above'}`}
        onKeyDown={onEsc}
        onFocus={reveal}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={(e) => {
          if (endDrag(e)) setMenu(null);
        }}
        onPointerCancel={endDrag}
      >
        <div className="ss-map-grid" />
        <div ref={world} className="ss-map-world" style={{ width: layout.w, height: layout.h }}>
          <div className="ss-map-head" style={at(colX(0) - G.cellW / 2, G.momentY - 26)}>
            {t('hooks.timeline.session')}
          </div>
          {layout.lanes.length > 0 && (
            <div className="ss-map-head" style={at(0, G.laneTop - 26)}>
              {t('layout.nav.targets')}
            </div>
          )}
          {/* The column a walk stands on. */}
          <div
            className="ss-tl-band"
            style={{
              ...at(colX(Math.max(0, now)) - G.cellW / 2, G.momentY - 8),
              width: G.cellW,
              height: layout.guides - G.momentY + 16,
            }}
          />
          <svg className="ss-map-lines" width={layout.w} height={layout.h} aria-hidden="true">
            <path
              d={`M ${colX(0)} ${midY} L ${colX(MOMENTS.length - 1)} ${midY}`}
              className="spine"
            />
            {MOMENTS.slice(1).map((m, c) => {
              const x = (colX(c) + colX(c + 1)) / 2;
              return (
                <path
                  key={m}
                  d={`M ${x - 2} ${midY - 4} L ${x + 2} ${midY} L ${x - 2} ${midY + 4}`}
                  className="tip"
                />
              );
            })}
            {LOOPS.map((loop) => {
              const x1 = colX(MOMENTS.indexOf(loop.from));
              const x2 = colX(MOMENTS.indexOf(loop.to));
              const lift = G.lift[loop.id];
              return (
                <g key={loop.id} className={inLoop(loop.id) ? 'on' : ''}>
                  {/* The dots stop where the head begins: one inside it reads as a second head. */}
                  <path
                    className="ss-tl-arc"
                    d={`M ${x1} ${G.momentY} C ${x1} ${G.momentY - lift} ${x2} ${G.momentY - lift} ${x2} ${G.momentY - 10}`}
                  />
                  <path
                    className="tip"
                    d={`M ${x2 - 4} ${G.momentY - 9} L ${x2} ${G.momentY - 4} L ${x2 + 4} ${G.momentY - 9}`}
                  />
                </g>
              );
            })}
            {MOMENTS.map((m, c) => (
              <path
                key={m}
                d={`M ${colX(c)} ${G.momentY + G.momentH} L ${colX(c)} ${layout.guides}`}
                className="guide"
              />
            ))}
            {layout.lanes.map(({ lane, y }) => {
              const ry = y + G.cardH / 2;
              let x: number = G.cardW;
              return lane.cells.map((events, c) => {
                const from = x;
                x = c < MOMENTS.length - 1 ? colX(c) + G.step / 2 : railEnd;
                return (
                  <path
                    key={`${lane.key}:${c}`}
                    d={`M ${from} ${ry} L ${x} ${ry}`}
                    className={events ? 'rail' : 'rail none'}
                  />
                );
              });
            })}
            {layout.lanes.map(
              ({ lane, y }) =>
                lane.other.length > 0 && (
                  <path
                    key={lane.key}
                    d={`M ${railEnd} ${y + G.cardH / 2} L ${colX(MOMENTS.length) - 10} ${y + G.cardH / 2}`}
                    className="rail none"
                  />
                ),
            )}
          </svg>
          {LOOPS.map((loop) => (
            <div
              key={loop.id}
              className={`ss-tl-loop ${inLoop(loop.id) ? 'on' : ''}`}
              style={{
                left: (colX(MOMENTS.indexOf(loop.from)) + colX(MOMENTS.indexOf(loop.to))) / 2,
                top: G.momentY - G.lift[loop.id] * 0.75,
              }}
            >
              <Repeat size={12} />
              {t(`hooks.timeline.loop.${loop.id}`)}
            </div>
          ))}
          {MOMENTS.map((m, c) => (
            <div
              key={m}
              className="ss-map-node"
              style={{
                ...at(colX(c) - G.cellW / 2, G.momentY),
                width: G.cellW,
                height: G.momentH,
                animationDelay: `${40 + c * 25}ms`,
              }}
            >
              <button
                type="button"
                className={`ss-map-card ss-tl-m ${m === 'PreCompact' ? 'low' : ''} ${c === now ? 'now' : ''}`}
                aria-expanded={menu?.type === 'moment' && menu.col === c}
                onClick={() =>
                  openMenu({
                    type: 'moment',
                    col: c,
                    at: anchor(colX(c), G.momentY, G.momentY + G.momentH),
                  })
                }
              >
                <b>{t(momentKey(m))}</b>
              </button>
            </div>
          ))}
          <div
            className="ss-tl-note"
            style={{ left: colX(MOMENTS.indexOf('PreCompact')), top: G.momentY + G.momentH + 5 }}
          >
            {t('hooks.timeline.compactNote')}
          </div>
          {layout.hasOther && (
            <div className="ss-map-head" style={at(colX(MOMENTS.length) - 30, G.laneTop - 26)}>
              {t('hooks.timeline.other')}
            </div>
          )}
          {layout.lanes.map(({ lane, y }, i) => (
            <div key={lane.key} className="contents">
              <div
                className="ss-map-node dest"
                style={{
                  ...at(0, y),
                  width: G.cardW,
                  height: G.cardH,
                  animationDelay: `${120 + i * 25}ms`,
                }}
              >
                <button
                  type="button"
                  className="ss-map-card"
                  aria-expanded={menu?.type === 'lane' && menu.lane === lane.key}
                  onClick={() =>
                    openMenu({
                      type: 'lane',
                      lane: lane.key,
                      at: anchor(G.cardW / 2, y, y + G.cardH),
                    })
                  }
                >
                  <span className="logo target">
                    <AgentIcon target={lane.agent} size={19} />
                  </span>
                  <span className="two">
                    <b className="truncate">{label(lane.key)}</b>
                    <small className="truncate">
                      {t(plural('hooks.timeline.count', lane.hooks.length), {
                        count: lane.hooks.length,
                      })}
                    </small>
                  </span>
                </button>
              </div>
              {lane.cells.map((events, c) =>
                events ? (
                  cell(lane, i, y, c, events, t(momentKey(MOMENTS[c])))
                ) : (
                  <div
                    key={c}
                    className="ss-tl-none"
                    style={{
                      left: colX(c) - G.cellW / 2,
                      top: y + G.cardH / 2 + 10,
                      width: G.cellW,
                    }}
                  >
                    <span>{t('hooks.timeline.noMoment')}</span>
                  </div>
                ),
              )}
              {lane.other.length > 0 &&
                cell(lane, i, y, MOMENTS.length, lane.other, t('hooks.timeline.other'))}
            </div>
          ))}
          {layout.off.map(({ lane, y }) => {
            const Icon = OFF_ICON[lane.kind];
            return (
              <div key={offKey(lane)} className="contents">
                <div
                  className="ss-map-node"
                  style={{ ...at(0, y), width: G.cardW, height: G.row - 10 }}
                >
                  <div className="ss-map-card ss-tl-off">
                    {lane.kind === 'none' || lane.kind === 'gone' ? (
                      <Icon size={15} className="text-ink-3" />
                    ) : (
                      <AgentIcon target={lane.agent} size={16} />
                    )}
                    <b className="truncate">{offLabel(lane)}</b>
                  </div>
                </div>
                <div className="ss-tl-side" style={{ left: G.cardW + 18, top: y + 8 }}>
                  {lane.kind !== 'none' && lane.kind !== 'gone' && <Icon size={13} />}
                  {lane.hooks.slice(0, OFF_SHOWN).map((h) => (
                    <button
                      key={h.name}
                      type="button"
                      className={`ss-tl-hk ${h.off ? 'off' : ''}`}
                      aria-label={h.off ? `${h.name} (${offText(h)})` : undefined}
                      onClick={() => {
                        setMenu(null);
                        onEdit(h.name);
                      }}
                    >
                      {h.off && <Ban size={11} />}
                      <span>{h.name}</span>
                    </button>
                  ))}
                  {lane.hooks.length > OFF_SHOWN && (
                    <button
                      type="button"
                      className="ss-tl-hk off"
                      aria-expanded={menu?.type === 'more' && menu.row === offKey(lane)}
                      aria-label={lane.hooks
                        .slice(OFF_SHOWN)
                        .map((h) => h.name)
                        .join(', ')}
                      onClick={(e) => openMenu({ type: 'more', row: offKey(lane), at: under(e) })}
                    >
                      <span>+{lane.hooks.length - OFF_SHOWN}</span>
                    </button>
                  )}
                  <span>{t(`hooks.timeline.off.${lane.kind}`)}</span>
                </div>
              </div>
            );
          })}
          {layout.unused !== null && (
            <button
              type="button"
              className="ss-tl-side unused"
              style={{ left: 0, top: layout.unused + 8 }}
              aria-expanded={menu?.type === 'unused'}
              onClick={() =>
                openMenu({
                  type: 'unused',
                  at: anchor(G.cardW / 2, layout.unused! + 4, layout.unused! + G.row - 12),
                })
              }
            >
              {timeline.unused.slice(0, 6).map((key) => (
                <AgentIcon key={key} target={agentOfKey(accounts, key)} size={15} />
              ))}
              <span>
                {t(plural('hooks.timeline.unused', timeline.unused.length), {
                  count: timeline.unused.length,
                })}
              </span>
            </button>
          )}
        </div>
        <div className="ss-map-fade" />

        <MapFoot
          percent={percent}
          zoomIn={zoomIn}
          zoomOut={zoomOut}
          fit={() => {
            setMenu(null);
            fit();
          }}
          full={full}
          toggleFull={toggleFull}
        />

        <div className="ss-map-bar ss-tl-bar" data-still>
          <div className="nowbox">
            <div>
              <div className="pad" aria-live="polite">
                {told && (
                  <div key={`now:${step}`} className="now">
                    {told.runs.length > 0 && (
                      <span>
                        <b>{t('hooks.timeline.say.runs')}</b>
                        {told.runs.map((r, n) => (
                          <span key={r.name}>
                            {n > 0 && <i>·</i>}
                            <code>{r.name}</code>{' '}
                            {t('hooks.timeline.say.in', { targets: names(r.lanes) })}
                          </span>
                        ))}
                      </span>
                    )}
                    {told.some.length > 0 && (
                      <span>
                        <b>{t('hooks.timeline.say.matched')}</b>
                        {told.some.map((r, n) => (
                          <span key={r.name}>
                            {n > 0 && <i>·</i>}
                            <code>{r.name}</code>{' '}
                            {t('hooks.timeline.say.in', { targets: names(r.lanes) })}
                          </span>
                        ))}
                      </span>
                    )}
                    {told.empty.length + told.absent.length > 0 && (
                      <span>
                        {told.empty.length > 0 &&
                          t('hooks.timeline.say.empty', { targets: names(told.empty) })}
                        {told.empty.length > 0 && told.absent.length > 0 && <i>·</i>}
                        {told.absent.length > 0 &&
                          t(plural('hooks.timeline.say.absent', told.absent.length), {
                            targets: names(told.absent),
                          })}
                      </span>
                    )}
                  </div>
                )}
                {playing && (
                  <i
                    key={`tick:${step}`}
                    className="tick"
                    style={{ animationDuration: `${STEP_MS}ms` }}
                  />
                )}
              </div>
            </div>
          </div>
          <div className="line">
            {playing ? (
              <span key={step} className="step">
                <b>{t(momentKey(STEPS[step]))}</b>
                <span>{t('hooks.timeline.step', { n: step + 1, total: STEPS.length })}</span>
              </span>
            ) : (
              <span className="rest">{t('hooks.timeline.hint')}</span>
            )}
            <button
              type="button"
              className="ss-btn sm ml-auto"
              // With no line to walk along, a walk would have nothing to say.
              disabled={timeline.lanes.length === 0}
              onClick={() => walk(!playing)}
            >
              {playing ? <Square size={12} /> : <Play size={13} />}
              {t(playing ? 'hooks.timeline.stop' : 'hooks.timeline.play')}
            </button>
          </div>
        </div>

        {panel}
      </section>
      {comparing && (
        <HooksMomentDialog
          moment={comparing}
          catalog={catalog}
          targets={data.targets}
          onClose={() => setComparing(null)}
        />
      )}
    </>
  );
}
