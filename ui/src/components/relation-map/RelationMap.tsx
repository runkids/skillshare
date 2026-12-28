import {
  useEffect,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
  type KeyboardEvent,
} from 'react';
import { Link } from 'react-router-dom';
import { useQueries, useQueryClient } from '@tanstack/react-query';
import {
  Check,
  ChevronDown,
  FileCode,
  Folder,
  GitBranch,
  List,
  LocateFixed,
  Maximize,
  Minimize,
  Minus,
  Pencil,
  Plus,
  Search,
  TriangleAlert,
  X,
} from 'lucide-react';
import { api, type SkillsOffPreview } from '../../api/client';
import { mcpApi } from '../../api/mcp';
import { plural, useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import AgentIcon from '../AgentIcon';
import EmptyState from '../EmptyState';
import IconButton from '../IconButton';
import Spinner from '../Spinner';
import UnsavedChangesGuard from '../UnsavedChangesGuard';
import { describeError } from '../mcp/mcpView';
import type { SyncItem } from '../sync/syncView';
import { previewReason } from '../targets/targetView';
import MapBar from './MapBar';
import { FindMenu, GroupMenu, LineMenu, RepoMenu, type Anchor } from './MapMenus';
import {
  canToggle,
  changedAlone,
  configLines,
  countDraft,
  isChanged,
  isDirty,
  saveDraft,
  splitGroup,
  toggle,
  withSharers,
} from './mapDraft';
import { KIND_ICON, KIND_LABEL, kindColor } from './mapLabels';
import { MAP, besideCard, chipSpots, mapLayout, type Edge } from './mapLayout';
import {
  KINDS,
  NO_DRAFT,
  broughtBy,
  entryOf,
  fate,
  fits,
  groupDests,
  isFiltered,
  modeOf,
  reposOf,
  skillsOn,
  spread,
  taken,
  type Dest,
  type Draft,
  type Fate,
  type Kind,
  type RelationMap as Model,
  type Source,
} from './mapModel';
import { destsOf, useMapSync } from './useMapSync';
import { usePanZoom } from './usePanZoom';
import { useDraftPreviews, useRelationMap } from './useRelationMap';

/** The way relations from one source, kind or card light up, and which menu is open. */
type Menu =
  | { type: 'find'; kind: Kind; at: Anchor }
  | { type: 'group'; group: string; at: Anchor }
  | { type: 'repos'; at: Anchor }
  | { type: 'line'; edge: string; at: Anchor };

const SOURCE_ICON = { repos: GitBranch, local: Folder, config: FileCode } as const;
/** Logos a shared card shows before it counts the rest. */
const LOGOS = 7;
/** Room a menu needs below its card before it opens above it instead. */
const MENU_ROOM = 340;
/** The kinds a sync covers besides skills. */
const SYNCED = ['agent', 'extra', 'mcp', 'hooks'] as const;

const pct = (n: number): CSSProperties => ({ opacity: n });
const at = (x: number, y: number): CSSProperties => ({ transform: `translate(${x}px, ${y}px)` });
const place = ({ x, w, h }: { x: number; w: number; h: number }, y: number): CSSProperties => ({
  ...at(x, y),
  width: w,
  height: h,
});

/** Loads what the map is drawn from; the map itself keeps the draft. */
export default function RelationMap({
  active,
  onDirty,
}: {
  /** Its tab is the open one. It stays mounted behind the other, so a draft is not lost. */
  active: boolean;
  onDirty: (dirty: boolean) => void;
}) {
  const t = useT();
  const { map, error } = useRelationMap();
  // A failed refetch keeps the map that is there, and the draft on it.
  if (map) return <LoadedMap base={map} active={active} onDirty={onDirty} />;
  return (
    <div className="grid h-full place-items-center">
      {error ? (
        <EmptyState
          tone="bad"
          icon={TriangleAlert}
          title={t('dashboard.error.title')}
          description={error.message}
        />
      ) : (
        <Spinner />
      )}
    </div>
  );
}

function LoadedMap({
  base,
  active,
  onDirty,
}: {
  base: Model;
  active: boolean;
  onDirty: (dirty: boolean) => void;
}) {
  const t = useT();
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState<Draft>(NO_DRAFT);
  const map = useDraftPreviews(base, draft);
  const dirty = isDirty(draft);
  /** The picked card: `s:` a source, `k:` a kind, `d:` a destination. */
  const [sel, setSel] = useState<string | null>(null);
  const [hover, setHover] = useState<string | null>(null);
  /** One thing picked from a kind, such as one skill. */
  const [one, setOne] = useState<{ kind: Kind; key: string } | null>(null);
  /** A target taken out of a shared card, to change it alone. */
  const [solo, setSolo] = useState<{ group: string; dest: string } | null>(null);
  /** Targets changed that way and not saved yet. */
  const [alone, setAlone] = useState<ReadonlySet<string>>(new Set());
  const [menu, setMenu] = useState<Menu | null>(null);
  const [full, setFull] = useState(false);
  const [listOpen, setListOpen] = useState(false);
  /** Something was saved here and not synced since, so a sync that leaves a part out has to say so. */
  const [saved, setSaved] = useState(false);
  const [saving, setSaving] = useState<'' | 'saving' | 'checking'>('');
  const [error, setError] = useState('');
  const [note, setNote] = useState('');
  const sync = useMapSync(map);
  const opener = useRef<HTMLElement | null>(null);
  const away = useRef(0);
  const quiet = useRef(0);

  // Cards stay put while there are changes; they are grouped again when those are saved.
  const live = useMemo(() => groupDests(base), [base]);
  const [held, setHeld] = useState(live);
  if (!dirty && held !== live) setHeld(live);
  const groups = useMemo(
    () =>
      (dirty ? held : live)
        .map((g) => ({ ...g, dests: g.dests.flatMap((d) => base.byId.get(d.id) ?? []) }))
        .filter((g) => g.dests.length > 0),
    [base, dirty, held, live],
  );
  const shared = groups.some((g) => g.dests.length > 1);
  const groupOf = useMemo(
    () => new Map(groups.flatMap((g) => g.dests.map((d) => [d.id, g] as const))),
    [groups],
  );
  const picked = sel?.startsWith('d:') ? `d:${groupOf.get(sel.slice(2))?.id}` : sel;
  // With many targets a card sits far from the library: picking it brings the two side by side. They
  // stay there until all of the map is shown again, so nothing leaves the screen by itself.
  const atRest = useMemo(() => mapLayout(base, groups, shared), [base, groups, shared]);
  const focus = useMemo(() => {
    if (!picked?.startsWith('d:')) return null;
    const kinds = atRest.edges
      .filter((e) => e.to === picked && (e.kind !== 'mcp' || base.items.mcp.length > 0))
      .map((e) => e.kind);
    return besideCard(atRest, picked.slice(2), kinds);
  }, [atRest, base, picked]);
  const [lift, setLift] = useState(0);
  const layout = useMemo(
    () => (lift ? mapLayout(base, groups, shared, lift) : atRest),
    [atRest, base, groups, shared, lift],
  );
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
    still,
  } = usePanZoom({
    h: layout.h,
    focus,
    onMove: () => setMenu(null),
    onLift: setLift,
  });

  useEffect(() => onDirty(dirty), [dirty, onDirty]);
  useEffect(
    () => () => {
      clearTimeout(away.current);
      clearTimeout(quiet.current);
    },
    [],
  );
  // A press outside the map closes its menu; one inside is handled where it lands.
  useEffect(() => {
    if (!menu) return;
    const onDown = (e: MouseEvent) => {
      if (!box.current?.contains(e.target as Node)) setMenu(null);
    };
    document.addEventListener('mousedown', onDown);
    return () => document.removeEventListener('mousedown', onDown);
  }, [menu, box]);

  /* What each card stands for, and what reaches it. */
  const cards = useMemo(
    () =>
      new Map(
        groups.map((g) => {
          const { together, apart } = splitGroup(g, alone, draft);
          const out = solo?.group === g.id ? base.byId.get(solo.dest) : undefined;
          const who = out ? [out] : together;
          const got = Object.fromEntries(
            KINDS.map((k) => [k, taken(map, who[0], k, draft).length]),
          ) as Record<Kind, number>;
          return [g.id, { group: g, who, apart: out ? [] : apart, solo: !!out, got }] as const;
        }),
      ),
    [groups, alone, draft, solo, base, map],
  );
  const label = (who: Dest[]) =>
    who.length > 1 ? t('relationMap.targets.other', { count: who.length }) : who[0].name;
  const warnings = useOffWarnings(map, draft);

  /* What is lit. */
  const act = picked ?? hover;
  const here = (e: Edge) => {
    if (!e.out || e.kind !== 'mcp') return true;
    const card = cards.get(e.to.slice(2))!;
    return one?.kind === 'mcp'
      ? fate(map, card.who[0], 'mcp', one.key, draft).on
      : card.got.mcp > 0;
  };
  const lit = new Set<string>();
  const nodes = new Set<string>();
  if (act) {
    nodes.add(act);
    const shown = layout.edges.filter(here);
    const take = (e: Edge) => {
      lit.add(e.id);
      nodes.add(e.from);
      nodes.add(e.to);
    };
    for (const e of shown) {
      if (e.from !== act && e.to !== act) continue;
      take(e);
      // A source lights what its kinds feed; a card lights the sources behind its kinds.
      if (act[0] === 's') shown.filter((x) => x.from === e.to).forEach(take);
      if (act[0] === 'd') shown.filter((x) => x.to === e.from).forEach(take);
    }
  }
  const crowded = act?.[0] === 's' && layout.feeds[act.slice(2) as Source].length > 1;
  // An MCP server that could be connected shows its line only while a card on it is picked.
  const offered = (e: Edge) =>
    map.items.mcp.length > 0 &&
    !here(e) &&
    !!cards.get(e.to.slice(2))?.who[0].mcp &&
    !!picked &&
    (e.from === picked || e.to === picked);
  const offers = new Set(layout.edges.filter(offered).flatMap((e) => [e.from, e.to]));
  const dim = (id: string) => (!act || nodes.has(id) ? 1 : offers.has(id) ? 0.7 : 0.35);
  const nameOf = (kind: Kind, key: string) =>
    map.items[kind].find((i) => i.key === key)?.name ?? key;

  /* Actions. */
  const locked = saving !== '' || sync.running;
  const anchor = (x: number, y0: number, y1: number, width: number): Anchor => {
    const below = toBox(x, y1);
    const above = toBox(x, y0);
    const half = width / 2 + 12;
    const at = Math.max(half, Math.min(below.w - half, below.x));
    const room = below.h - Math.max(0, below.y) - 20;
    return room >= MENU_ROOM || room >= above.y
      ? { x: at, top: Math.max(8, below.y + 8), room: Math.max(160, room) }
      : { x: at, bottom: Math.max(8, below.h - above.y + 8), room: Math.max(160, above.y - 20) };
  };
  const openMenu = (next: Menu) => {
    opener.current = document.activeElement as HTMLElement | null;
    setMenu((was) =>
      was && JSON.stringify({ ...was, at: 0 }) === JSON.stringify({ ...next, at: 0 }) ? null : next,
    );
  };
  // What was pressed is gone; keep the keyboard on the map, so Esc still goes back.
  const focusOn = (selector: string) =>
    setTimeout(
      () => box.current?.querySelector<HTMLElement>(selector)?.focus({ preventScroll: true }),
      30,
    );
  const clear = () => {
    setSel(null);
    setOne(null);
    setSolo(null);
    setMenu(null);
  };
  const pick = (id: string) => {
    const again = picked === id && !one;
    setSel(again ? null : id);
    setHover(null);
    setOne(null);
    setMenu(null);
    if (again || solo?.group !== id.slice(2)) setSolo(null);
  };
  const find = (kind: Kind, key: string) => {
    setSel(`k:${kind}`);
    setOne({ kind, key });
    setHover(null);
    setMenu(null);
    focusOn('.unfind');
  };
  const putBack = () => {
    const group = solo?.group;
    setSolo(null);
    setMenu(null);
    if (group) focusOn(`[data-group="${CSS.escape(group)}"]`);
  };
  // Passing over the gap between two cards should not flash the whole map back to full strength.
  const hovers = (id: string) => ({
    // Zooming moves the cards under a pointer that stays put: that is not pointing at one.
    onMouseEnter: () => {
      clearTimeout(away.current);
      if (!sel && still()) setHover(id);
    },
    onMouseMove: () => {
      if (!sel && hover !== id && still()) setHover(id);
    },
    onMouseLeave: () => {
      clearTimeout(away.current);
      away.current = window.setTimeout(() => setHover(null), 60);
    },
    onFocus: () => {
      clearTimeout(away.current);
      if (!sel) setHover(id);
    },
    onBlur: () => setHover(null),
  });
  const change = (next: Draft) => {
    setDraft(next);
    setError('');
    setNote('');
    setAlone(changedAlone(groups, alone, draft, next));
  };
  const toggleFull = () => {
    hold();
    setFull(!full);
    setMenu(null);
  };

  // The button that was pressed goes away; from here Esc still goes back.
  const keepFocus = () => box.current?.focus({ preventScroll: true });
  const save = async () => {
    keepFocus();
    setSaving('saving');
    setError('');
    setMenu(null);
    const result = await saveDraft(map, draft, {
      updateTarget: api.updateTarget,
      saveMCP: mcpApi.saveBatch,
    });
    setListOpen(false);
    setSaving('checking');
    // The draft stays on until the saved settings are read back, so nothing on the map jumps.
    await Promise.all([
      Object.keys(draft.targets).length > 0 && invalidate(queryClient, 'targetsChanged'),
      Object.keys(draft.mcp).length > 0 && invalidate(queryClient, 'mcpChanged'),
    ]);
    setDraft(result.left);
    if (result.error)
      setError(
        t('relationMap.bar.notSaved', { error: describeError(t, (result.error as Error).message) }),
      );
    else {
      if (solo) setSel(one ? sel : `d:${solo.dest}`);
      setSaved(true);
      setAlone(new Set());
      setSolo(null);
      if (solo && !one) focusOn('.dest .ss-map-card[aria-pressed="true"]');
    }
    setSaving('');
  };
  const discard = () => {
    keepFocus();
    setListOpen(false);
    setDraft(NO_DRAFT);
    setAlone(new Set());
    setSolo(null);
    setMenu(null);
    setError('');
  };
  const runSync = async () => {
    keepFocus();
    setListOpen(false);
    setMenu(null);
    setNote('');
    if (!(await sync.run())) return;
    setSaved(sync.blocked.length > 0);
    setNote(t('sync.toast.done'));
    clearTimeout(quiet.current);
    quiet.current = window.setTimeout(() => setNote(''), 2600);
  };
  // From a row of the list to the same thing on the map.
  const show = (item: SyncItem, folded: boolean) => {
    const { row, group } = item;
    const to = destsOf(map, item);
    const kind: Kind = row.part;
    const key =
      kind === 'extra'
        ? group.name
        : map.items[kind].find((i) => i.key === row.name || i.name === row.name)?.key;
    setHover(null);
    setSolo(null);
    setMenu(null);
    setSel(!folded && to.length === 1 && !key ? `d:${to[0]}` : `k:${kind}`);
    setOne(!folded && key ? { kind, key } : null);
  };
  const onEsc = (e: KeyboardEvent) => {
    if (e.key !== 'Escape' || !(menu || sel || solo || listOpen || full)) return;
    e.stopPropagation();
    e.preventDefault();
    if (menu) {
      setMenu(null);
      opener.current?.focus({ preventScroll: true });
    } else if (solo) putBack();
    else if (sel) clear();
    else if (listOpen) setListOpen(false);
    else toggleFull();
  };

  /* Lines and the labels on them. */
  const lines = layout.edges.map((edge) => {
    const card = edge.out ? cards.get(edge.to.slice(2))! : null;
    const on = here(edge);
    const offer = offered(edge);
    const f =
      card && one?.kind === edge.kind ? fate(map, card.who[0], one.kind, one.key, draft) : null;
    const off = card && edge.kind === 'skill' && !skillsOn(card.who[0], draft);
    const absent = f?.why === 'none' && edge.kind !== 'mcp';
    // It can go there, and nothing does yet.
    const bare = !!card && on && !f && card.got[edge.kind] === 0;
    const dashed = offer || off || bare || (f && !f.on);
    const opacity = absent
      ? 0.1
      : offer
        ? 0.35
        : !on
          ? 0
          : f && !f.on
            ? 0.45
            : !act
              ? bare
                ? 0.3
                : 0.5
              : lit.has(edge.id)
                ? bare
                  ? 0.6
                  : 1
                : 0.1;
    const labelled =
      card && !absent && !crowded && (offer || (on && lit.has(edge.id))) ? card : null;
    return { edge, dashed: !!dashed, opacity, label: labelled, f, offer, card, shown: on && !off };
  });
  /* At rest a line that a filter holds something back from says how many get through; the cards say
     how many each target takes. They stay in place while a card is lit, out of sight, so coming back
     to rest does not play their entrance again. */
  const chips = lines.flatMap(({ edge, card, shown }) => {
    if (!card || !shown || one || !isFiltered(edge.kind)) return [];
    const count = card.got[edge.kind];
    const total = map.items[edge.kind].length;
    return count < total ? [{ edge, card, count, total }] : [];
  });
  const spots = chipSpots(chips.map((c) => c.edge));
  const chip = ({ edge, card, count, total }: (typeof chips)[number]) => {
    const [x, y] = spots.get(edge.id)!;
    // Pressing it opens what holds the rest back.
    return (
      <button
        key={edge.id}
        type="button"
        className={`ss-map-chip ${act ? 'off' : ''}`}
        style={{ left: x, top: y }}
        disabled={locked || !!act}
        aria-label={`${t('relationMap.line', {
          what: KIND_LABEL[edge.kind],
          where: label(card.who),
        })}: ${t('relationMap.label.count', { count, total })}`}
        aria-expanded={menu?.type === 'line' && menu.edge === edge.id}
        onClick={() =>
          openMenu({ type: 'line', edge: edge.id, at: anchor(x, y - 10, y + 10, 272) })
        }
      >
        {count}/{total}
      </button>
    );
  };

  const lineLabel = ({ edge, label: card, f, offer }: (typeof lines)[number]) => {
    if (!card) return null;
    const { who, got } = card;
    const dest = who[0];
    const { kind } = edge;
    const many = who.length > 1;
    const say = (each: string, all: string) =>
      many ? t(`relationMap.label.${all}`, { count: who.length }) : t(`relationMap.label.${each}`);
    const targets = kind === 'skill' ? withSharers(map, who) : who;
    const can = !!f && !locked && canToggle(map, targets, kind, one!.key, draft);
    const direct = can && (f.on || kind === 'mcp' || f.why === 'pattern' || f.why === 'own');
    let text: string;
    if (f) text = fateText(f, kind, dest, direct, say);
    else if (kind === 'skill' && !skillsOn(dest, draft)) text = t('targets.skillsOff');
    else {
      const total = map.items[kind].length;
      text = isFiltered(kind)
        ? modeOf(dest, kind, draft) +
          (got[kind] < total
            ? ` · ${t('relationMap.label.count', { count: got[kind], total })}`
            : '')
        : got[kind] > 0
          ? t(plural('relationMap.items', got[kind]), { count: got[kind] })
          : t('relationMap.label.connect');
    }
    const [x, y] = edge.to === act ? edge.near : edge.far;
    const id = { type: 'line', edge: edge.id } as const;
    const where = label(who);
    return (
      <button
        key={edge.id}
        type="button"
        className="ss-map-label"
        style={{ left: x, top: y }}
        disabled={!picked || locked}
        aria-label={`${t('relationMap.line', {
          what: one && f ? nameOf(kind, one.key) : KIND_LABEL[kind],
          where,
        })}: ${text}`}
        aria-pressed={direct ? f.on : undefined}
        aria-expanded={direct ? undefined : menu?.type === 'line' && menu.edge === edge.id}
        onClick={() =>
          direct
            ? change(toggle(draft, map, targets, kind, one!.key, !f.on))
            : openMenu({ ...id, at: anchor(x, y - 13, y + 13, 272) })
        }
      >
        {(offer || (direct && !f.on)) && <Plus size={13} />}
        {f?.on && (isFiltered(kind) || kind === 'mcp') && <Check size={13} />}
        <span>{text}</span>
        {picked && !direct && <ChevronDown size={13} className="-me-[3px]" />}
      </button>
    );
  };
  const fateText = (
    f: Fate,
    kind: Kind,
    dest: Dest,
    direct: boolean,
    say: (each: string, all: string) => string,
  ) => {
    if (!isFiltered(kind)) {
      if (!f.on) return say('connect', 'connectAll');
      const mode = kind === 'extra' ? map.placed.extra.get(dest.id)?.get(one!.key) : '';
      return mode || say('connected', 'connectedAll');
    }
    if (f.on) return say('syncs', 'syncsAll');
    if (direct) return say('sync', 'syncAll');
    if (f.why === 'off') return t('targets.skillsOff');
    const entry = entryOf(map, dest, kind, one!.key, draft);
    return (entry && previewReason(t, entry, true)) || t('relationMap.label.connect');
  };

  const kindCard = (kind: Kind) => {
    const id = `k:${kind}`;
    const Icon = KIND_ICON[kind];
    const mine = one?.kind === kind ? one : null;
    const to = mine && spread(map, kind, mine.key, draft);
    const y = layout.kindY[kind];
    const h = layout.kindH[kind];
    const none = map.items[kind].length === 0;
    const opacity = dim(id);
    return (
      <div
        key={id}
        className="ss-map-node"
        style={{
          ...place({ ...MAP.kind, h }, y),
          animationDelay: `${40 + KINDS.indexOf(kind) * 25}ms`,
        }}
      >
        <button
          type="button"
          className={`ss-map-card ${none ? 'low' : ''}`}
          aria-pressed={picked === id}
          style={pct(opacity)}
          onClick={() => pick(id)}
          {...hovers(id)}
        >
          <span className={`ss-cat ${kind} ${none ? 'sm' : ''}`}>
            <Icon size={none ? 14 : 17} />
          </span>
          {none && (
            <>
              <b>{KIND_LABEL[kind]}</b>
              <small>{t('projects.content.none')}</small>
            </>
          )}
          <span className="two pe-8" hidden={none}>
            <b className="truncate" title={mine ? nameOf(kind, mine.key) : undefined}>
              {mine ? nameOf(kind, mine.key) : KIND_LABEL[kind]}
            </b>
            <small className="truncate">
              {to
                ? `${KIND_LABEL[kind]} · ${
                    isFiltered(kind) || kind === 'mcp'
                      ? t('relationMap.reachOf', to)
                      : t('relationMap.reach', { to: to.to })
                  }`
                : t(plural('relationMap.items', map.items[kind].length), {
                    count: map.items[kind].length,
                  })}
            </small>
          </span>
        </button>
        {mine ? (
          <IconButton
            className="side unfind"
            style={pct(opacity)}
            icon={<X size={15} />}
            label={t('relationMap.find.all')}
            onClick={clear}
          />
        ) : (
          map.items[kind].length > 0 && (
            <IconButton
              className="side"
              style={pct(opacity)}
              icon={<Search size={15} />}
              label={t('relationMap.find.open')}
              aria-expanded={menu?.type === 'find' && menu.kind === kind}
              onClick={() =>
                openMenu({
                  type: 'find',
                  kind,
                  at: anchor(MAP.kind.x + 150, y, y + h, 300),
                })
              }
            />
          )
        )}
      </div>
    );
  };

  const destCard = (dest: Dest) => {
    const group = groupOf.get(dest.id);
    if (!group) return null;
    const y = layout.destY.get(group.id)!;
    // Every target has its place in the list, so a card that splits off slides out of the one it was in.
    const node = (children: React.ReactNode) => (
      <div
        key={dest.id}
        className="ss-map-node dest"
        style={{
          ...place({ ...MAP.dest, h: layout.cardH }, y),
          animationDelay: `${120 + groups.indexOf(group) * 25}ms`,
        }}
      >
        {children}
      </div>
    );
    if (group.id !== dest.id) return node(null);
    const { who, apart, solo: out, got } = cards.get(group.id)!;
    const id = `d:${group.id}`;
    const first = who[0];
    const onlyOff =
      one && fits(map, one.kind, first) && !fate(map, first, one.kind, one.key, draft).on;
    const opacity = onlyOff ? 0.6 : dim(id);
    const flag =
      !saving && who.some((d) => isChanged(d, draft))
        ? t('relationMap.flag.unsaved')
        : apart.length > 0
          ? t('relationMap.flag.apart', { name: label(apart) })
          : '';
    const gets = KINDS.flatMap((k) => {
      if (k === 'skill' && first.targets.length > 0 && !skillsOn(first, draft))
        return [t('targets.skillsOff')];
      const all = map.items[k].length;
      // A filter that stops all of a kind is worth saying; a kind that never goes there is not.
      const held = isFiltered(k) && got[k] < all && fits(map, k, first);
      if (got[k] === 0 && !held) return [];
      return [`${held ? `${got[k]}/${all}` : got[k]} ${KIND_LABEL[k]}`];
    });
    // A sync does not cover plugins, and leaves out a part with conflicts: of those nothing is known.
    const known =
      sync.ready &&
      !sync.running &&
      !saving &&
      !dirty &&
      (first.targets.length > 0 || SYNCED.some((k) => got[k] > 0)) &&
      !sync.blocked.some((b) => got[b.part] > 0);
    const state = !known ? '' : who.some((d) => sync.late.has(d.id)) ? 'warn' : 'ok';
    const status = (
      <small className={`state ${state}`}>
        {/* Only what waits is marked: a card with no mark is in step. */}
        {state === 'warn' && <b>{t('relationMap.flag.waiting')}</b>}
        <span className="truncate">
          {[...(out ? [t('relationMap.only')] : []), ...gets].join(' · ') ||
            t('projects.content.none')}
        </span>
      </small>
    );
    return node(
      <>
        <button
          type="button"
          className="ss-map-card"
          aria-pressed={picked === id}
          style={pct(opacity)}
          onClick={() => pick(id)}
          {...hovers(id)}
        >
          {who.length > 1 ? (
            <span className="two pe-8">
              <span className="flex h-[18px] items-center gap-[7px]" title={t('relationMap.same')}>
                <b className="me-0.5 flex-none">{label(who)}</b>
                {who.slice(0, LOGOS).map((d) => (
                  <AgentIcon key={d.id} target={d.id} size={16} />
                ))}
                {who.length > LOGOS && <small>+{who.length - LOGOS}</small>}
              </span>
              {status}
            </span>
          ) : (
            <>
              <span className={`logo ${first.type}`}>
                {first.type === 'project' || first.type === 'folder' ? (
                  <Folder size={17} />
                ) : (
                  <AgentIcon target={first.id} size={19} />
                )}
              </span>
              <span className={`two ${group.dests.length > 1 ? 'pe-8' : ''}`}>
                <span className="flex items-center gap-1.5" title={first.path}>
                  <b className="truncate">{first.name}</b>
                  {first.type === 'account' && (
                    <span className="ss-tag" title={t('relationMap.account.tip')}>
                      {t('relationMap.account')}
                    </span>
                  )}
                  {first.type === 'project' && <span className="ss-tag">{t('app.project')}</span>}
                </span>
                {status}
              </span>
            </>
          )}
        </button>
        {group.dests.length > 1 &&
          (out ? (
            <IconButton
              className="side"
              style={pct(opacity)}
              icon={<X size={15} />}
              label={t('relationMap.single.back', { count: group.dests.length })}
              onClick={putBack}
            />
          ) : (
            <IconButton
              className="side"
              style={pct(opacity)}
              data-group={group.id}
              icon={<List size={15} />}
              label={t('relationMap.single.open')}
              aria-expanded={menu?.type === 'group' && menu.group === group.id}
              onClick={() =>
                openMenu({
                  type: 'group',
                  group: group.id,
                  at: anchor(MAP.dest.x + 200, y, y + layout.cardH, 288),
                })
              }
            />
          ))}
        {flag && (
          <span style={pct(opacity)} className="flag">
            {flag}
          </span>
        )}
      </>,
    );
  };

  const menuLine = menu?.type === 'line' ? layout.edges.find((e) => e.id === menu.edge) : undefined;
  const menuCard = menuLine && cards.get(menuLine.to.slice(2));
  const menuGroup = menu?.type === 'group' ? cards.get(menu.group) : undefined;
  const barShown =
    active &&
    (dirty ||
      !!saving ||
      !!error ||
      !!sync.error ||
      !!note ||
      (sync.ready && (sync.count > 0 || (saved && sync.blocked.length > 0))));

  return (
    <>
      {/* The dialog below stands outside the map, so its keys and presses are not the map's. */}
      <section
        ref={box}
        tabIndex={-1}
        aria-label={t('dashboard.tab.map')}
        className={`ss-map ${full ? 'full' : ''}`}
        onKeyDown={onEsc}
        onFocus={reveal}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={(e) => {
          if (endDrag(e)) clear();
        }}
        onPointerCancel={endDrag}
      >
        <div className="ss-map-grid" />
        <div ref={world} className="ss-map-world" style={{ width: MAP.w, height: layout.h }}>
          <div className="ss-map-head" style={at(MAP.source.x, lift)}>
            {t('relationMap.sources')}
          </div>
          <div className="ss-map-head" style={at(MAP.kind.x, lift)}>
            {t('layout.group.library')}
          </div>
          <div className="ss-map-head" style={at(MAP.dest.x, 0)}>
            {t('layout.nav.targets')}
          </div>
          {/* A new set of cards slides into place first; its lines come in after. */}
          <svg
            key={groups.map((g) => g.id).join('\n')}
            className="ss-map-lines"
            width={MAP.w}
            height={layout.h}
            aria-hidden="true"
          >
            {lines.map(({ edge, dashed, opacity }) => (
              <path
                key={edge.id}
                d={edge.d}
                style={
                  { stroke: kindColor(edge.kind), opacity, d: `path("${edge.d}")` } as CSSProperties
                }
                strokeDasharray={dashed ? '5 5' : undefined}
              />
            ))}
          </svg>
          {layout.sources.map((source) => {
            const id = `s:${source}`;
            const Icon = SOURCE_ICON[source];
            const y = layout.sourceY[source];
            const repos = source === 'repos' ? reposOf(map).length : 0;
            const brought = broughtBy(map, source);
            return (
              <div key={id} className="ss-map-node" style={place(MAP.source, y)}>
                <button
                  type="button"
                  className="ss-map-card"
                  aria-pressed={picked === id}
                  style={pct(dim(id))}
                  onClick={() => pick(id)}
                  {...hovers(id)}
                >
                  <Icon size={16} className="shrink-0 text-ink-3" />
                  <span className={`two ${repos ? 'pe-7' : ''}`}>
                    {source === 'config' ? (
                      <b className="font-mono !text-[13px]">config.yaml</b>
                    ) : (
                      <b className="truncate" title={t(`relationMap.from.${source}.tip`)}>
                        {t(`relationMap.from.${source}`)}
                      </b>
                    )}
                    <small className="truncate">
                      {repos
                        ? t(plural('relationMap.repos', repos), { count: repos })
                        : t(plural('relationMap.items', brought), { count: brought })}
                    </small>
                  </span>
                </button>
                {repos > 0 && (
                  <IconButton
                    className="side"
                    style={pct(dim(id))}
                    icon={<List size={15} />}
                    label={t('relationMap.from.list')}
                    aria-expanded={menu?.type === 'repos'}
                    onClick={() =>
                      openMenu({
                        type: 'repos',
                        at: anchor(MAP.source.x + 130, y, y + MAP.source.h, 272),
                      })
                    }
                  />
                )}
              </div>
            );
          })}
          {KINDS.map(kindCard)}
          {map.dests.map(destCard)}
          {chips.map(chip)}
          {lines.map(lineLabel)}
        </div>
        <div className="ss-map-fade" />

        <div className="ss-map-foot">
          <div className="ss-map-tools" data-still>
            <IconButton
              icon={<Minus size={15} />}
              label={t('relationMap.zoomOut')}
              onClick={zoomOut}
            />
            <span ref={percent} />
            <IconButton
              icon={<Plus size={15} />}
              label={t('relationMap.zoomIn')}
              onClick={zoomIn}
            />
            <IconButton
              icon={<LocateFixed size={15} />}
              label={t('relationMap.fit')}
              onClick={() => {
                setMenu(null);
                fit();
              }}
            />
          </div>
          {!sel && !barShown && <p className="ss-map-hint">{t('relationMap.hint')}</p>}
          <div className="ss-map-tools" data-still>
            <Link to="/config" className="ss-btn ghost sm">
              <Pencil size={14} />
              {t('relationMap.editConfig')}
            </Link>
            <button
              type="button"
              className="ss-btn ghost sm"
              aria-pressed={full}
              onClick={toggleFull}
            >
              {full ? <Minimize size={14} /> : <Maximize size={14} />}
              {t(full ? 'relationMap.exitFull' : 'relationMap.full')}
            </button>
          </div>
        </div>

        {menu?.type === 'find' && (
          <FindMenu
            key={menu.kind}
            at={menu.at}
            map={map}
            kind={menu.kind}
            draft={draft}
            onFind={(key) => find(menu.kind, key)}
          />
        )}
        {menu?.type === 'repos' && <RepoMenu at={menu.at} repos={reposOf(map)} />}
        {menu?.type === 'group' && menuGroup && (
          <GroupMenu
            at={menu.at}
            dests={menuGroup.group.dests}
            apart={menuGroup.apart}
            onPick={(dest) => {
              setSolo({ group: menuGroup.group.id, dest: dest.id });
              if (!one) setSel(`d:${menuGroup.group.id}`);
              setHover(null);
              setMenu(null);
              focusOn(`.dest .ss-map-card[aria-pressed="true"]`);
            }}
          />
        )}
        {menu?.type === 'line' && menuLine && menuCard && (
          <LineMenu
            key={menu.edge}
            at={menu.at}
            map={map}
            kind={menuLine.kind}
            who={menuCard.who}
            where={label(menuCard.who)}
            one={one?.kind === menuLine.kind ? one.key : null}
            draft={draft}
            onDraft={change}
            onFind={(key) => find(menuLine.kind, key)}
            onClose={() => {
              setMenu(null);
              opener.current?.focus({ preventScroll: true });
            }}
          />
        )}
        {barShown && (
          <MapBar
            map={map}
            changes={dirty ? countDraft(groups, draft) : 0}
            lines={listOpen && dirty ? configLines(map, draft) : []}
            warnings={warnings.texts}
            checkingOff={warnings.waiting}
            blocked={sync.ready ? sync.blocked : []}
            busy={saving || (sync.running ? 'syncing' : '')}
            items={sync.items}
            pending={sync.ready ? sync.count : 0}
            note={note}
            error={error || sync.error}
            onClearError={() => {
              setError('');
              sync.clearError();
            }}
            open={listOpen}
            onOpen={setListOpen}
            picked={one ? `${one.kind}\t${one.key}` : null}
            onShow={show}
            onSave={() => void save()}
            onDiscard={discard}
            onSync={() => void runSync()}
          />
        )}
      </section>
      {dirty && (
        <UnsavedChangesGuard
          shouldBlock={({ currentLocation, nextLocation }) =>
            currentLocation.pathname !== nextLocation.pathname
          }
        />
      )}
    </>
  );
}

const offTotals = (results: { data?: SkillsOffPreview; isPending: boolean; error: unknown }[]) => ({
  waiting: results.some((r) => r.isPending),
  failed: results.some((r) => r.error),
  links: results.reduce((n, r) => n + (r.data?.remove?.length ?? 0), 0),
  copies: results.reduce((n, r) => n + (r.data?.copies?.length ?? 0), 0),
});

/** What saving removes at once: turning Skills off takes the links away without waiting for a sync. */
function useOffWarnings(map: Model, draft: Draft): { texts: string[]; waiting: boolean } {
  const t = useT();
  const off = Object.keys(draft.targets).filter((id) => draft.targets[id].enabled === false);
  const totals = useQueries({
    queries: off.map((name) => ({
      queryKey: queryKeys.targets.skillsOffPreview(name),
      queryFn: () => api.skillsOffPreview(name),
      staleTime: 0,
    })),
    combine: offTotals,
  });
  if (off.length === 0) return { texts: [], waiting: false };
  const name =
    off.length > 1
      ? t('relationMap.targets.other', { count: off.length })
      : (map.byId.get(off[0])?.name ?? off[0]);
  // Each answer counts on the others that write the same folder to keep it, so none of them says
  // what goes when they all stop.
  const together = off.some((id) => {
    const sharers = map.byId.get(id)?.targets[0]?.skillsSharedWith ?? [];
    return sharers.length > 0 && sharers.every((x) => off.includes(x));
  });
  const texts = [
    together || totals.failed
      ? t('relationMap.warn.linksGo', { name })
      : totals.links > 0 &&
        t(plural('relationMap.warn.links', totals.links), { name, count: totals.links }),
    totals.copies > 0 &&
      t(plural('relationMap.warn.copies', totals.copies), { name, count: totals.copies }),
  ].filter((x): x is string => !!x);
  return { texts, waiting: totals.waiting };
}
