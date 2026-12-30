import {
  useEffect,
  useEffectEvent,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
  type ReactNode,
} from 'react';
import {
  Check,
  EyeOff,
  Folder,
  Play,
  Plus,
  RefreshCw,
  Repeat,
  Square,
  SquareTerminal,
  Webhook,
  X,
} from 'lucide-react';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import IconButton from '../IconButton';
import MapFoot from '../relation-map/MapFoot';
import { usePanZoom } from '../relation-map/usePanZoom';
import { plural, useT } from '../../i18n';
import {
  destName,
  destOf,
  ICON,
  matchWords,
  ownerState,
  ownerTitle,
  runsNow,
  slotName,
  slotWhat,
  uniq,
} from './hooksBoardData';
import { SLOTS, WALK, type Slot } from './hookMoments';
import { brokenHooks, type HookOwner, type ModelHook } from './hooksModel';
import { agentOfKey, rootName } from './hooksView';
import { useMediaQuery } from '../../hooks/useMediaQuery';
import useLeave from './useLeave';

/** Moments that always stand on the canvas; the others only when something runs there. */
const EXTRA: readonly Slot[] = ['git', 'code', 'other'];
const TOP = 34;
const SIZE = { m: 214, p: 292, d: 236 },
  SMALL = { m: 184, p: 240, d: 190 };
const M = { h: 48, low: 36 };
const P = { h: 40, step: 48, head: 34 };
const D = { h: 54, low: 36 };
const at = (x: number, y: number): CSSProperties => ({ transform: `translate(${x}px, ${y}px)` });
const place = (x: number, y: number, w: number, h: number): CSSProperties => ({
  ...at(x, y),
  width: w,
  height: h,
});
const port = (i: number, n: number, y: number, h: number) =>
  y + h / 2 + (i - (n - 1) / 2) * Math.min(7, (h - 14) / Math.max(1, n - 1));
const curve = (x0: number, y0: number, x1: number, y1: number) => {
  const b = (x1 - x0) * 0.46;
  return `M ${x0} ${y0} C ${x0 + b} ${y0} ${x1 - b} ${y1} ${x1} ${y1}`;
};
/** The same line in two, with a gap around its middle: it stops where the file should be. */
const broken = (x0: number, y0: number, x1: number, y1: number) => {
  const b = (x1 - x0) * 0.46,
    pts: [number, number][] = [
      [x0, y0],
      [x0 + b, y0],
      [x1 - b, y1],
      [x1, y1],
    ];
  const mix = (p: [number, number], q: [number, number], t: number): [number, number] => [
    p[0] + (q[0] - p[0]) * t,
    p[1] + (q[1] - p[1]) * t,
  ];
  const cut = (t: number) => {
    const [a, c, e] = [mix(pts[0], pts[1], t), mix(pts[1], pts[2], t), mix(pts[2], pts[3], t)],
      f = mix(a, c, t),
      g = mix(c, e, t);
    return { a, f, m: mix(f, g, t), g, e };
  };
  const at = 0.5,
    p = cut(0.49).m,
    q = cut(0.51).m,
    d = Math.min(0.1, (0.02 * 10) / Math.hypot(q[0] - p[0], q[1] - p[1])),
    l = cut(at - d),
    r = cut(at + d);
  const pt = (p: [number, number]) => p.join(' ');
  return {
    head: `M ${x0} ${y0} C ${pt(l.a)} ${pt(l.f)} ${pt(l.m)}`,
    tail: `M ${pt(r.m)} C ${pt(r.g)} ${pt(r.e)} ${x1} ${y1}`,
    at: cut(at).m,
  };
};
/** Rows of these heights over the whole height, never further apart than `most`. */
const column = (hs: number[], h: number, most: number) => {
  const sum = hs.reduce((a, b) => a + b, 0);
  const gap = hs.length > 1 ? Math.max(8, Math.min(most, (h - TOP - sum) / (hs.length - 1))) : 0;
  let y = TOP + Math.max(0, (h - TOP - sum - gap * (hs.length - 1)) / 2);
  return hs.map((x) => {
    const top = y;
    y += x + gap;
    return Math.round(top);
  });
};

/**
 * The left column is a conversation from top to bottom: what happens once stands on its own, what
 * happens again and again stands in a block that says how often. The rest is not part of a conversation.
 */
/** Room left of the cards for the blocks around them. */
const SIDE = 20;
const BLOCK = { head: 26, pad: 10 };
function life(slots: Slot[], hs: number[], h: number) {
  const talk = slots.filter((s) => !EXTRA.includes(s)),
    rest = slots.filter((s) => EXTRA.includes(s));
  const fixed =
    hs.reduce((a, b) => a + b, 0) + BLOCK.head * 2 + BLOCK.pad * 2 + (rest.length ? P.head : 0);
  const gaps = slots.length - 1 - (rest.length ? 1 : 0);
  const gap = Math.max(10, Math.min(24, (h - TOP - fixed) / gaps));
  const y = new Map<string, number>();
  let at = TOP + Math.max(0, (h - TOP - fixed - gap * gaps) / 2);
  const block = { talk: [0, 0], tool: [0, 0] };
  talk.forEach((s) => {
    if (s === 'send') {
      block.talk[0] = at;
      at += BLOCK.head;
    }
    if (s === 'pre') {
      block.tool[0] = at;
      at += BLOCK.head;
    }
    y.set(s, Math.round(at));
    at += hs[slots.indexOf(s)];
    if (s === 'post') {
      at += BLOCK.pad;
      block.tool[1] = at;
    }
    if (s === 'stop') {
      at += BLOCK.pad;
      block.talk[1] = at;
    }
    at += gap;
  });
  const head = at - gap + 9;
  if (rest.length) at = head + P.head - 9;
  rest.forEach((s) => {
    y.set(s, Math.round(at));
    at += hs[slots.indexOf(s)] + gap;
  });
  return { y, block, head: rest.length ? head : null, talk };
}

export interface Pick {
  owner?: string;
  col?: Slot;
  agent?: string;
}
interface Edge {
  id: string;
  from: string;
  to: string;
  d: string;
  cut?: ReturnType<typeof broken>;
  hooks: ModelHook[];
  mid: [number, number];
}
interface Props {
  hooks: ModelHook[];
  owners: HookOwner[];
  /** Set on a project's tab, where the cards on the right are its Agents and not the project. */
  project?: string;
  /** Agent cards that stand there without a hook yet. */
  agents: string[];
  accounts: Record<string, string>;
  /** Owners saved a moment ago, lit until something else is picked. */
  fresh: string[];
  /** The picked card, and the view of it that stands beside the canvas. */
  pick: Pick | null;
  onPick: (p: Pick) => void;
  panel: ReactNode;
  onClose: () => void;
  /** A hook was just saved and is not in any Agent's file yet. */
  saved: boolean;
  /** How many hooks a sync would write. */
  pending: number;
  /** Hooks a row of the panel stands for, while it is pointed at. */
  near: string[];
  /** A message stands where the hint would. */
  quiet: boolean;
  /** Hooks on their way out. */
  leaving: ReadonlySet<string>;
  /** Programs kept off the canvas, and the list to bring them back from. */
  hidden: number;
  onHidden: () => void;
  /** Every Agent hooks can go to, those without one included. */
  onAllAgents: () => void;
  /** `when` is the moment it was added at. */
  onNew: (when?: string) => void;
  onSync: () => void;
  /** Agents the picked hook could also run on, and those it could stop running on. */
  wire: { add: string[]; remove: string[] };
  onWire: (agent: string, on: boolean) => void;
}

export default function HooksBoard({
  hooks,
  owners,
  project,
  agents,
  accounts,
  fresh,
  pick,
  onPick,
  panel,
  onClose,
  saved,
  pending,
  near,
  quiet,
  leaving,
  hidden,
  onHidden,
  onAllAgents,
  onNew,
  onSync,
  wire,
  onWire,
}: Props) {
  const t = useT();
  const open = Boolean(pick);
  const pane = useRef<HTMLDivElement>(null);
  const [room, setRoom] = useState({ w: 1200, h: 720 });
  const medium = useMediaQuery('(max-width: 1420px)');
  const narrow = useMediaQuery('(max-width: 1279px)');
  const [hover, setHover] = useState<string | null>(null);
  const [full, setFull] = useState(false);
  const [step, setStep] = useState(-1);
  const [sent, setSent] = useState<string[]>([]);
  const away = useRef(0);
  const byId = useMemo(() => new Map(owners.map((o) => [o.id, o])), [owners]);
  const dest = (h: ModelHook) => destOf(byId.get(h.owner), h, project);
  const gone = (h: ModelHook) => brokenHooks([h]).length > 0;
  const twins = (o: HookOwner) =>
    owners.some((x) => x !== o && x.mine === o.mine && ownerTitle(x) === ownerTitle(o));
  const waiting = (h: ModelHook) => h.state !== 'live' && h.state !== 'off';

  /* Rows of each column. */
  const slots = SLOTS.filter((s) => !EXTRA.includes(s) || hooks.some((h) => h.slot === s));
  const order = (id: string) => {
    const i = hooks.filter((h) => h.owner === id).map((h) => SLOTS.indexOf(h.slot));
    return i.reduce((a, b) => a + b, 0) / (i.length || 1);
  };
  const inCol = (mine: boolean) =>
    owners
      .filter((o) => o.mine === mine && (mine || hooks.some((h) => h.owner === o.id)))
      .sort((a, b) => order(a.id) - order(b.id));
  const groups = [
    { mine: false, title: t('hooks.board.col.others'), list: inCol(false) },
    { mine: true, title: t('hooks.board.col.mine'), list: inCol(true) },
  ].filter((g) => g.list.length || (!g.mine && hidden > 0));
  const count = (d: string) => hooks.filter((h) => dest(h) === d).length;
  const picked = pick?.owner ? byId.get(pick.owner) : undefined;
  const dests = uniq([...hooks.map(dest), ...agents]).sort(
    (a, b) => Number(a.startsWith('p:')) - Number(b.startsWith('p:')) || count(b) - count(a),
  );

  /* Where everything stands. The columns spread as far as the canvas is wide, so nothing is drawn small beside empty room. */
  const rows = groups.reduce((n, g) => n + g.list.length, 0);
  const tall =
    rows * P.step +
    (groups.length - 1) * (P.head + 6) -
    (P.step - P.h) +
    (groups.some((g) => g.mine) ? BLOCK.pad : 0);
  const mh = slots.map((s) => (hooks.some((h) => h.slot === s) ? M.h : M.low + 8));
  const dh = dests.map((d) => (count(d) ? D.h : D.low));
  // Beside the panel on a small screen the cards get narrower, so their words keep their size.
  const small = room.w < 1000,
    base = small ? SMALL : SIZE;
  // The moments' names differ a lot in length between languages: the column is as wide as they need.
  const need = Math.max(
    ...slots.map((s) => Math.max(slotName(t, s).length * 8, slotWhat(t, s).length * 5.8)),
  );
  const ww = {
    ...base,
    m: Math.round(Math.min(small ? 230 : 276, Math.max(base.m, need + 72))),
  };
  const steps = mh.reduce((a, b) => a + b + 10, 0) + BLOCK.head * 2 + BLOCK.pad * 2 + P.head;
  const least = (hs: number[]) => hs.reduce((a, b) => a + b + 8, 0);
  const H = TOP + Math.max(tall, steps, least(dh), 420) + 4;
  // On a narrow page the bar stands above the buttons, so the cards end higher to stay clear of it.
  const spare =
    !full && ((medium && step >= 0) || (narrow && pending > 0 && !open && !quiet)) ? 84 : 0;
  const W = Math.round(
    Math.max(
      SIDE + ww.m + ww.p + ww.d + (small ? 150 : 200),
      Math.min(1560, ((H + spare) * (room.w - 64)) / (room.h - 104)),
    ),
  );
  const gap = (W - SIDE - ww.m - ww.p - ww.d) / 2;
  const at0 = { m: SIDE, p: Math.round(SIDE + ww.m + gap), d: W - ww.d };
  const flow = life(slots, mh, H);
  const my = flow.y;
  const dy = new Map(column(dh, H, 34).map((y, i) => [dests[i], y]));
  const py = new Map<string, number>();
  const heads: [string, number][] = [];
  let y = TOP + Math.max(0, (H - TOP - 4 - tall) / 2);
  /** Skillshare's own stand together on their colour, so they are told apart at a glance, dimmed or not. */
  let ours: [number, number] | null = null;
  groups.forEach((g, i) => {
    const top = i ? y : y - TOP;
    if (i) y += P.head + 2;
    if (!g.mine) heads.push([g.title, top]);
    g.list.forEach((o) => {
      py.set(o.id, Math.round(y));
      y += P.step;
    });
    if (g.mine)
      ours = [Math.round(py.get(g.list[0].id)! - 32), Math.round(y - (P.step - P.h) + BLOCK.pad)];
    y += 4;
  });
  const box0 = ours as [number, number] | null;
  const tint = (hs: ModelHook[]) => {
    const mine = hs.some((h) => byId.get(h.owner)?.mine);
    return {
      '--l': mine ? 'var(--c-hooks)' : 'var(--ink-2)',
      '--l-bg': mine ? 'var(--c-hooks-bg)' : 'var(--sunken)',
    } as CSSProperties;
  };

  const edges = useMemo(() => {
    const left = new Map<string, ModelHook[]>(),
      right = new Map<string, ModelHook[]>();
    hooks.forEach((h) => {
      const a = `${h.slot}\t${h.owner}`,
        b = `${h.owner}\t${dest(h)}`;
      left.set(a, [...(left.get(a) ?? []), h]);
      right.set(b, [...(right.get(b) ?? []), h]);
    });
    const list = (
      m: Map<string, ModelHook[]>,
      x0: number,
      x1: number,
      ay: Map<string, number>,
      ah: (k: string) => number,
      by: Map<string, number>,
      bh: (k: string) => number,
      side: string,
    ): Edge[] => {
      const all = [...m].map(([k, hs]) => {
        const [a, b] = k.split('\t');
        return { a, b, hs };
      });
      return all.map(({ a, b, hs }) => {
        const outs = all.filter((e) => e.a === a).sort((p, q) => by.get(p.b)! - by.get(q.b)!),
          ins = all.filter((e) => e.b === b).sort((p, q) => ay.get(p.a)! - ay.get(q.a)!);
        const y0 = port(
          outs.findIndex((e) => e.b === b),
          outs.length,
          ay.get(a)!,
          ah(a),
        );
        const y1 = port(
          ins.findIndex((e) => e.a === a),
          ins.length,
          by.get(b)!,
          bh(b),
        );
        return {
          id: `${side}:${a}>${b}`,
          from: side === 'l' ? `m:${a}` : `o:${a}`,
          to: side === 'l' ? `o:${b}` : `d:${b}`,
          d: curve(x0, y0, x1, y1),
          cut: side === 'l' && hs.every(gone) ? broken(x0, y0, x1, y1) : undefined,
          hooks: hs,
          mid: [
            x0 + (x1 - x0) * (side === 'l' ? 0.3 : 0.72),
            y0 + (y1 - y0) * (side === 'l' ? 0.2 : 0.8),
          ],
        };
      });
    };
    return [
      ...list(
        left,
        at0.m + ww.m,
        at0.p,
        my,
        () => M.h,
        py,
        () => P.h,
        'l',
      ),
      ...list(
        right,
        at0.p + ww.p,
        at0.d,
        py,
        () => P.h,
        dy,
        () => D.h,
        'r',
      ),
    ];
    // The positions follow from these; the maps are rebuilt on every render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [hooks, owners, W, H, ww]);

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
    still,
  } = usePanZoom({ h: H + spare, w: W, focus: null, onMove: () => {}, onLift: () => {} });
  useEffect(() => {
    const el = box.current;
    if (!el || typeof ResizeObserver === 'undefined') return;
    const o = new ResizeObserver(() => setRoom({ w: el.clientWidth, h: el.clientHeight }));
    o.observe(el);
    return () => o.disconnect();
  }, [box]);
  // Opening or closing the panel changes the canvas's width: it glides there instead of jumping.
  const side = useLeave(open && panel, 180);
  const was = useRef(open);
  useEffect(() => {
    if (was.current === open) return;
    was.current = open;
    hold();
  }, [open, hold]);

  // A panel that goes takes the focused button with it; the canvas keeps the keyboard's place.
  const shows = Boolean(side.item);
  const had = useRef(shows);
  useEffect(() => {
    if (had.current && !shows && document.activeElement === document.body)
      box.current?.focus({ preventScroll: true });
    had.current = shows;
  }, [shows]);

  /* One conversation, a moment at a time. */
  useEffect(() => {
    if (step < 0) return;
    const id = setTimeout(() => setStep(step + 1 < WALK.length ? step + 1 : -1), 2300);
    return () => clearTimeout(id);
  }, [step]);
  const now = step >= 0 ? (WALK[step] as Slot) : undefined;
  // A line that has just been written lights up once.
  const waits = hooks
    .filter((h) => h.state === 'wait')
    .map((h) => `${h.owner}\t${dest(h)}`)
    .join('\n');
  const old = useRef(waits);
  useEffect(() => {
    const before = old.current.split('\n').filter(Boolean);
    old.current = waits;
    const done = before.filter(
      (k) => !waits.split('\n').includes(k) && hooks.some((h) => `${h.owner}\t${dest(h)}` === k),
    );
    if (!done.length) return;
    setSent(done);
    const id = setTimeout(() => setSent([]), 1500);
    return () => clearTimeout(id);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [waits]);

  /* What is lit. */
  const act = now
    ? `m:${now}`
    : pick
      ? pick.owner
        ? `o:${pick.owner}`
        : pick.agent
          ? `d:${pick.agent}`
          : pick.col
            ? `m:${pick.col}`
            : null
      : hover;
  const key = act?.slice(2);
  const on = (h: ModelHook) =>
    (act?.[0] === 'o' ? h.owner === key : act?.[0] === 'd' ? dest(h) === key : h.slot === key) &&
    (!now || runsNow(h) || gone(h));
  const lit = act
    ? hooks.filter((h) => on(h) && (now || !open || !near.length || near.includes(h.id)))
    : fresh.length
      ? hooks.filter((h) => fresh.includes(h.owner))
      : [];
  const busy = Boolean(act) || fresh.length > 0;
  const nodes = new Set([
    act,
    ...lit.flatMap((h) => [`m:${h.slot}`, `o:${h.owner}`, `d:${dest(h)}`]),
  ]);

  /* A hook of the user's own can go to another Agent from here. */
  const offers = now ? [] : wire.add;
  const dim = (id: string) =>
    !busy || nodes.has(id) || (id[0] === 'd' && offers.includes(id.slice(2))) ? 1 : 0.3;

  const toggle = (id: string, p: Pick) => {
    setStep(-1);
    setHover(null);
    if (act === id && pick) onClose();
    else onPick(p);
  };
  const hovers = (id: string) => ({
    onMouseEnter: () => {
      clearTimeout(away.current);
      if (!pick && still()) setHover(id);
    },
    onMouseMove: () => {
      if (!pick && hover !== id && still()) setHover(id);
    },
    onMouseLeave: () => {
      clearTimeout(away.current);
      away.current = window.setTimeout(() => setHover(null), 60);
    },
    onFocus: () => {
      clearTimeout(away.current);
      if (!pick) setHover(id);
    },
    onBlur: () => setHover(null),
  });
  // Pressing a row in the panel replaces it, and the focus goes with it: Escape is heard from anywhere but a dialog.
  const onEsc = useEffectEvent((e: KeyboardEvent) => {
    if (
      e.key !== 'Escape' ||
      e.defaultPrevented ||
      !(open || step >= 0 || full) ||
      document.querySelector('[role="dialog"], [role="alertdialog"], [role="listbox"]')
    )
      return;
    if (step >= 0) setStep(-1);
    else if (open) {
      onClose();
      box.current?.focus({ preventScroll: true });
    } else {
      hold();
      setFull(false);
    }
  });
  useEffect(() => {
    addEventListener('keydown', onEsc);
    return () => removeEventListener('keydown', onEsc);
  }, []);

  const matchOf = (e: Edge) => {
    const h = e.hooks.find((x) => x.cond || x.matcher);
    return h ? h.cond || matchWords(t, h.agent, h.matcher) : '';
  };
  const light = (e: Edge) =>
    now
      ? e.hooks.some((h) => lit.includes(h) && (runsNow(h) || (gone(h) && e.cut)))
      : e.hooks.some((h) => sent.includes(`${h.owner}\t${dest(h)}`));
  const lateOf = (id: string) => (id[0] === 'r' ? 0.62 : 0.1);
  const ran = uniq(lit.filter((h) => runsNow(h)).map((h) => h.owner));
  const dead = uniq(lit.filter(gone).map((h) => h.owner)).filter((n) => !ran.includes(n)).length;
  const mid = (d: string) => dy.get(d)! + (count(d) ? D.h : D.low) / 2;

  return (
    <div ref={pane} className={`ss-map-pane hb ${full ? 'full' : ''}`}>
      <section
        ref={box}
        tabIndex={-1}
        aria-label="Hooks"
        className="ss-map"
        onFocus={reveal}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerCancel={endDrag}
        onPointerUp={(e) => {
          if (endDrag(e) && (open || step >= 0)) {
            setStep(-1);
            onClose();
          }
        }}
      >
        <div className="ss-map-grid" />
        <div ref={world} className="ss-map-world" dir="ltr" style={{ width: W, height: H }}>
          <div
            className="hb-block"
            style={{
              ...place(
                at0.m - SIDE,
                flow.block.talk[0],
                ww.m + SIDE * 2,
                flow.block.talk[1] - flow.block.talk[0],
              ),
              opacity: busy ? 0.55 : 1,
            }}
          >
            <span style={{ paddingInlineStart: SIDE + 39 }}>
              <Repeat size={12} />
              {t('hooks.board.loop.message')}
            </span>
          </div>
          <div
            className="hb-block in"
            style={{
              ...place(
                at0.m - SIDE / 2,
                flow.block.tool[0],
                ww.m + SIDE,
                flow.block.tool[1] - flow.block.tool[0],
              ),
              opacity: busy ? 0.55 : 1,
            }}
          >
            <span style={{ paddingInlineStart: SIDE / 2 + 39 }}>
              <Repeat size={12} />
              {t('hooks.board.loop.tool')}
            </span>
          </div>
          <div className="ss-map-head" style={at(at0.m, flow.y.get('start')! - TOP)}>
            {t('hooks.board.talk')}
          </div>
          {flow.head !== null && (
            <div className="ss-map-head" style={at(at0.m, Math.round(flow.head))}>
              {t('hooks.board.outside')}
            </div>
          )}
          {box0 && (
            <div
              className="hb-block ours"
              style={place(at0.p - 12, box0[0], ww.p + 24, box0[1] - box0[0])}
            >
              <span>
                <Webhook size={13} />
                {t('hooks.board.col.mine')}
              </span>
            </div>
          )}
          {heads.map(([title, top]) => (
            <div
              key={title}
              className="ss-map-head"
              style={{ ...at(at0.p, Math.round(top)), width: ww.p }}
            >
              {title}
              {hidden > 0 && (
                <button type="button" className="hb-hid" onClick={onHidden}>
                  <EyeOff size={12} />
                  {t(plural('hooks.board.hiddenCount', hidden), { count: hidden })}
                </button>
              )}
            </div>
          ))}
          <div className="ss-map-head" style={{ ...at(at0.d, 0), width: ww.d }}>
            <span>{t('hooks.board.col.agents')}</span>
            <button type="button" className="hb-hid" onClick={onAllAgents}>
              {t('hooks.board.seeAgents')}
            </button>
          </div>
          <svg className="ss-map-lines" width={W} height={H} aria-hidden="true">
            {edges.map((e) => {
              const dead = e.hooks.every(gone),
                wait = e.hooks.every(waiting),
                off = e.hooks.every((h) => h.state === 'off');
              const hot = e.hooks.some((h) => lit.includes(h));
              const opacity = e.hooks.every((h) => leaving.has(h.id))
                ? 0
                : hot
                  ? off
                    ? 0.45
                    : 1
                  : busy
                    ? 0.07
                    : off
                      ? 0.18
                      : 0.42;
              // Nothing gets past a file that is not there: the line stops half way, and what follows is only dotted.
              if (dead)
                return (
                  <g key={e.id} style={{ stroke: 'var(--bad)' }}>
                    {e.cut && <path d={e.cut.head} style={{ opacity }} />}
                    <path
                      d={e.cut?.tail ?? e.d}
                      className="hb-dead"
                      style={{ opacity: opacity * 0.6 }}
                    />
                    {e.cut && (
                      <path
                        d={`M ${e.cut.at[0] - 3.5} ${e.cut.at[1] - 3.5} l 7 7 m 0 -7 l -7 7`}
                        className="hb-x"
                        style={{ opacity: !opacity ? 0 : hot ? 1 : busy ? 0.12 : 0.85 }}
                      />
                    )}
                  </g>
                );
              return (
                <path
                  key={e.id}
                  d={e.d}
                  strokeDasharray={wait ? '5 5' : undefined}
                  style={
                    {
                      ...tint(e.hooks),
                      stroke: 'var(--l)',
                      opacity,
                      d: `path("${e.d}")`,
                    } as CSSProperties
                  }
                />
              );
            })}
            {flow.talk.slice(1).map((s, i) => {
              const from = flow.talk[i],
                x = at0.m + 20,
                y0 = my.get(from)! + mh[i],
                y1 = my.get(s)!;
              const passed = now && flow.talk.indexOf(now) > i;
              return (
                <path
                  key={`v${s}`}
                  className="hb-next"
                  d={`M ${x} ${y0 + 3} V ${y1 - 4} m -4 -4 l 4 4 l 4 -4`}
                  style={{
                    stroke: passed ? 'var(--ink)' : 'var(--ink-3)',
                    opacity: passed ? 1 : busy && !now ? 0.35 : 0.8,
                  }}
                />
              );
            })}
            {picked &&
              offers.map((d) => (
                <path
                  key={`+${d}`}
                  d={curve(at0.p + ww.p, py.get(picked.id)! + P.h / 2, at0.d, mid(d))}
                  strokeDasharray="2 6"
                  style={{ stroke: 'var(--ink-3)', opacity: 0.5 }}
                />
              ))}
          </svg>
          {(now || sent.length > 0) && (
            <svg key={now ?? 'sent'} className="hb-light" width={W} height={H} aria-hidden="true">
              {edges.filter(light).map((e) => (
                <path
                  key={e.id}
                  className={e.cut ? 'stop' : undefined}
                  d={e.cut?.head ?? e.d}
                  pathLength={1}
                  style={{
                    animationDelay: `${lateOf(e.id)}s`,
                    ...tint(e.hooks),
                    ...(e.cut && { stroke: 'var(--bad)' }),
                  }}
                />
              ))}
            </svg>
          )}
          {slots.map((s, i) => {
            const id = `m:${s}`,
              Icon = ICON[s],
              low = mh[i] !== M.h,
              top = my.get(s)!;
            return (
              <div
                key={id}
                className="ss-map-node hb-when"
                style={{ ...place(at0.m, top, ww.m, mh[i]), animationDelay: `${i * 18}ms` }}
              >
                <button
                  type="button"
                  className={`ss-map-card ${low ? 'low' : ''} ${now === s ? 'now' : ''}`}
                  aria-pressed={pick?.col === s}
                  style={{ opacity: dim(id) }}
                  onClick={() => toggle(id, { col: s })}
                  {...hovers(id)}
                >
                  <Icon size={16} data-mo={s} className="shrink-0" />
                  <span className="two pe-6">
                    <b className="truncate">{slotName(t, s)}</b>
                    <small className="truncate">{slotWhat(t, s)}</small>
                  </span>
                </button>
                {s !== 'code' && s !== 'other' && (
                  <IconButton
                    className="side"
                    style={{ opacity: dim(id) }}
                    icon={<Plus size={15} />}
                    label={t('hooks.board.addAt', { moment: slotName(t, s) })}
                    onClick={() => {
                      setStep(-1);
                      onNew(s);
                    }}
                  />
                )}
              </div>
            );
          })}
          {groups
            .flatMap((g) => g.list)
            .map((o, i) => {
              const id = `o:${o.id}`,
                hs = hooks.filter((h) => h.owner === o.id),
                state = ownerState(o, hs);
              const fire = now && hs.some((h) => lit.includes(h) && runsNow(h));
              return (
                <div
                  key={id}
                  className="ss-map-node"
                  style={{
                    ...place(at0.p, py.get(o.id)!, ww.p, P.h),
                    animationDelay: `${60 + i * 14}ms`,
                    opacity: hs.length && hs.every((h) => leaving.has(h.id)) ? 0 : undefined,
                  }}
                >
                  <button
                    type="button"
                    className={`ss-map-card hb-prog ${fire ? 'fire' : ''} ${o.off || o.blocked ? 'off' : ''}`}
                    aria-pressed={pick?.owner === o.id}
                    style={{ ...tint(hs), opacity: dim(id) }}
                    onClick={() => toggle(id, { owner: o.id })}
                    {...hovers(id)}
                  >
                    <span className={`ss-cat sm ${o.mine ? 'hooks' : 'plain'}`}>
                      {o.mine ? <Webhook size={14} /> : <SquareTerminal size={14} />}
                    </span>
                    <b className="min-w-0 flex-1 truncate" title={o.note ? o.name : undefined}>
                      {ownerTitle(o)}
                    </b>
                    {/* Two programs of one name are told apart by where they belong. */}
                    {!state.key && o.project && twins(o) && (
                      <small className="text-ink-3">{rootName(o.project)}</small>
                    )}
                    {state.key && <small className={`hb-st ${state.tone}`}>{t(state.key)}</small>}
                  </button>
                </div>
              );
            })}
          {dests.map((d, i) => {
            const id = `d:${d}`,
              hs = hooks.filter((h) => dest(h) === d),
              folder = d.startsWith('p:');
            const lost = hs.filter(gone).length,
              wait = hs.filter((h) => h.state === 'wait').length,
              low = !hs.length;
            const agent = agentOfKey(accounts, d);
            const name = destName(accounts, d);
            return (
              <div
                key={id}
                className="ss-map-node"
                style={{
                  ...place(at0.d, dy.get(d)!, ww.d, dh[i]),
                  animationDelay: `${120 + i * 18}ms`,
                }}
              >
                <button
                  type="button"
                  className={`ss-map-card ${low ? 'low' : ''} ${now && hs.some((h) => lit.includes(h) && runsNow(h)) ? 'fire late' : ''}`}
                  aria-pressed={pick?.agent === d}
                  style={{
                    ...tint(hs.filter((h) => lit.includes(h) && !gone(h))),
                    opacity: dim(id),
                  }}
                  onClick={() => toggle(id, { agent: d })}
                  {...hovers(id)}
                >
                  {low ? (
                    <>
                      <span className="grid w-7 place-items-center">
                        <AgentIcon target={agent} size={16} />
                      </span>
                      <b>{name}</b>
                      <small>{t('hooks.board.noHooksYet')}</small>
                    </>
                  ) : (
                    <>
                      <span className={`logo ${folder ? 'project' : ''}`}>
                        {folder ? <Folder size={17} /> : <AgentIcon target={agent} size={19} />}
                      </span>
                      <span className="two">
                        <span className="flex items-center gap-1.5">
                          <b className="truncate">{name}</b>
                          {folder && <span className="ss-tag">{t('hooks.board.projectTag')}</span>}
                        </span>
                        <small className={`state ${wait ? 'warn' : ''}`}>
                          {wait > 0 && <b>{t('hooks.board.state.wait')}</b>}
                          <span className={`truncate ${lost ? 'text-bad' : ''}`}>
                            {lost
                              ? t(plural('hooks.board.missingCount', lost), { count: lost })
                              : t(plural('hooks.board.hookCount', hs.length), { count: hs.length })}
                          </span>
                        </small>
                      </span>
                    </>
                  )}
                </button>
              </div>
            );
          })}
          {picked &&
            !now &&
            edges
              .filter((e) => e.from[0] === 'm' && e.to === `o:${picked.id}` && matchOf(e))
              .map((e) => (
                <span key={e.id} className="ss-map-label" style={{ left: e.mid[0], top: e.mid[1] }}>
                  <span>{matchOf(e)}</span>
                </span>
              ))}
          {picked &&
            !now &&
            wire.remove.map(
              (d) =>
                dy.has(d) && (
                  <button
                    key={d}
                    type="button"
                    className="ss-map-label"
                    style={{ left: at0.d - 46, top: mid(d) }}
                    aria-pressed
                    aria-label={t('hooks.board.wire.stop', {
                      agent: destName(accounts, d),
                      name: ownerTitle(picked),
                    })}
                    onClick={() => onWire(d, false)}
                  >
                    <Check size={13} />
                    <span>{t('hooks.board.wire.runs')}</span>
                  </button>
                ),
            )}
          {picked &&
            offers.map((d) => (
              <button
                key={d}
                type="button"
                className="ss-map-label"
                style={{ left: at0.d - 46, top: mid(d) }}
                aria-label={t('hooks.board.wire.start', {
                  agent: destName(accounts, d),
                  name: ownerTitle(picked),
                })}
                onClick={() => onWire(d, true)}
              >
                <Plus size={13} />
                <span>{t('hooks.board.wire.also')}</span>
              </button>
            ))}
        </div>
        <div className="ss-map-fade" />
        <MapFoot
          section="hooks"
          percent={percent}
          zoomIn={zoomIn}
          zoomOut={zoomOut}
          fit={fit}
          full={full}
          toggleFull={() => {
            hold();
            setFull(!full);
          }}
          start={
            <div className="ss-map-tools" data-still>
              <button
                type="button"
                className="ss-btn ghost sm"
                onClick={() => {
                  onClose();
                  setStep(step >= 0 ? -1 : 0);
                }}
              >
                {step >= 0 ? <Square size={14} /> : <Play size={14} />}
                {t(step >= 0 ? 'hooks.board.stop' : 'hooks.board.playTalk')}
              </button>
            </div>
          }
        >
          {!open && !pending && !now && !quiet && (
            <p className="ss-map-hint">{t('hooks.board.hint')}</p>
          )}
        </MapFoot>
        {now ? (
          <div className="ss-map-bar hb-bar" data-still role="status">
            <div className="line">
              <b className="min-w-0 truncate">{t(`hooks.board.scene.${now}`)}</b>
              <span className="flex-1" />
              <span className="pe-3 text-ink-2">
                {ran.length
                  ? t(plural('hooks.board.willRun', ran.length), { count: ran.length })
                  : t('hooks.board.nothingRuns')}
                {dead > 0 && (
                  <>
                    {t('hooks.board.listSep')}
                    <span className="text-bad">
                      {t(plural('hooks.board.missingCount', dead), { count: dead })}
                    </span>
                  </>
                )}
              </span>
            </div>
          </div>
        ) : (
          pending > 0 &&
          !open &&
          !quiet && (
            <div className="ss-map-bar hb-bar short" data-still>
              <div className="line">
                <span className="min-w-0 flex-1 truncate">
                  {saved
                    ? t('hooks.board.saved')
                    : t(plural('hooks.board.pending', pending), { count: pending })}
                </span>
                <Button variant="primary" size="sm" onClick={onSync}>
                  <RefreshCw size={14} />
                  {t('hooks.board.reviewSync')}
                </Button>
              </div>
            </div>
          )
        )}
      </section>
      {side.item && (
        <aside
          className={`hb-side ${side.out ? 'out' : ''}`}
          inert={side.out}
          aria-label={t('hooks.board.details')}
        >
          <div className="hb-body">{side.item}</div>
          <IconButton
            icon={<X size={16} />}
            label={t('common.close')}
            className="!absolute right-2.5 top-2.5 z-[3]"
            onClick={onClose}
          />
        </aside>
      )}
    </div>
  );
}
