import { drawDots, drawLines, drawRings, readColours } from './drawGraph';
import type { Colours, Dot, Frame, Line } from './drawGraph';
import { drawNames } from './drawNames';
import { COLOURS, noteToward, placeNotes } from './noteGraph';
import type { GraphEdge, GraphNode, NoteGraph } from './noteGraph';

/** What the page asks the picture to show. */
interface Look {
  /** The note whose panel is open. */
  picked: string;
  query: string;
  /** The folder shown alone. */
  folder: string;
  /** Goes from the index along the links, to show what it leads to. */
  walking: boolean;
  /** The links may have changed since, so no note is shown as lost. */
  stale: boolean;
}

interface Events {
  /** A note was pressed, or nothing where there is none. */
  pick: (path: string) => void;
  /** The walk from the index has reached the last note. */
  walked: () => void;
}

const PANEL = 340;
const MIN_ZOOM = 0.18;
const MAX_ZOOM = 4;
/** How long the walk stays on each step. */
const STEP_MS = 260;
/** How far from the pointer the others make room, and how much at most, in pixels. */
const ROOM = 118;
const PUSH = 15;

/** A spring given as a length and a bounce. In closed form: a frame that comes late lands where it should. */
function spring(t: number, seconds: number, bounce: number) {
  if (t <= 0) return 0;
  const z = 1 - bounce;
  const w = (2 * Math.PI) / seconds;
  const d = w * Math.sqrt(1 - z * z);
  return 1 - Math.exp(-z * w * t) * (Math.cos(d * t) + ((z * w) / d) * Math.sin(d * t));
}
const ease = (now: number, to: number, dt: number, ms: number) =>
  now + (to - now) * (1 - Math.exp(-dt / ms));
const between = (low: number, value: number, high: number) => Math.max(low, Math.min(high, value));

/** Draws the notes on a canvas and moves them. It draws only while something moves. */
export class GraphView {
  private readonly pen: CanvasRenderingContext2D | null;
  private readonly stop = new AbortController();
  private readonly watch: ResizeObserver;
  private readonly motion = window.matchMedia?.('(prefers-reduced-motion: reduce)');
  private graph?: NoteGraph;
  private dots: Dot[] = [];
  private lines: Line[] = [];
  /** Names are placed in this order: the index, then the busiest notes. */
  private order: Dot[] = [];
  private look: Look = { picked: '', query: '', folder: '', walking: false, stale: false };
  private colours?: Colours;
  private frame = 0;
  private last = 0;
  private w = 0;
  private h = 0;
  private tall = false;
  private narrow = false;
  private rtl = false;
  /** Where the camera is, and where it is going. */
  private cam = { x: 0, y: 0, k: 1 };
  private aim = { x: 0, y: 0, k: 1 };
  private quick = false;
  /** All notes are in view, and not a part that the reader went to. */
  private whole = true;
  private middle = { x: 0, y: 0 };
  /** How far the picture has moved over for the panel. */
  private aside = 0;
  /** A picture that needs it can be seen smaller than `MIN_ZOOM`. */
  private least = MIN_ZOOM;
  private entered = 0;
  private walkedFrom = 0;
  private walkTimer?: ReturnType<typeof setTimeout>;
  private loose = false;
  private hovered = -1;
  private pushed = -1;
  private hoveredFolder = '';
  /** Where the reader put notes down, by path. They stay there until the view is reset. */
  private put = new Map<string, { x: number; y: number }>();
  private drag?: { at: number; dx: number; dy: number; x: number; y: number };
  private pan?: { x: number; y: number; t: number };
  private pinch?: { apart: number; k: number };
  private glide = { x: 0, y: 0 };
  private pointers = new Map<number, { x: number; y: number }>();
  private press?: { x: number; y: number; at: number };
  private moved = 0;

  private readonly canvas: HTMLCanvasElement;
  private readonly percent: { current: HTMLElement | null };
  private readonly on: Events;

  constructor(canvas: HTMLCanvasElement, percent: { current: HTMLElement | null }, on: Events) {
    this.canvas = canvas;
    this.percent = percent;
    this.on = on;
    this.pen = canvas.getContext('2d');
    this.watch = new ResizeObserver(() => {
      const turned = this.measure();
      const picked = turned && this.find(this.look.picked);
      // A place the reader went to stays in view. Turning the screen lays the notes out again.
      if (picked) this.lookAt(picked.n);
      else if (turned || this.whole) this.fit(true);
    });
    this.watch.observe(canvas.parentElement!);
    const { signal } = this.stop;
    canvas.addEventListener('pointerdown', this.down, { signal });
    canvas.addEventListener('pointermove', this.move, { signal });
    canvas.addEventListener('pointerup', this.up, { signal });
    canvas.addEventListener('pointercancel', this.up, { signal });
    canvas.addEventListener('pointerleave', () => this.drag || this.hover(''), { signal });
    canvas.addEventListener('dblclick', () => this.reset(), { signal });
    // Not passive: the page behind must not scroll or zoom.
    canvas.addEventListener('wheel', this.wheel, { signal, passive: false });
    this.motion?.addEventListener('change', this.wake, { signal });
    this.measure();
  }

  destroy() {
    cancelAnimationFrame(this.frame);
    clearTimeout(this.walkTimer);
    this.watch.disconnect();
    this.stop.abort();
  }

  /** The first graph opens out of the index. A later one, of the notes read again, moves what changed. */
  show(graph: NoteGraph) {
    const first = !this.graph;
    const before = new Map(this.dots.map((d) => [d.n.path, d]));
    const drawn = new Set(this.lines.map((e) => this.pathsOf(e)));
    const rested = this.find(this.look.picked)?.n;
    this.graph = graph;
    this.layOut(graph);
    this.dots = graph.nodes.map((n) => {
      const old = before.get(n.path);
      if (old) return Object.assign(old, { n, width: 0 });
      // A new one comes from the note that leads to it.
      const from = first ? n : (before.get(graph.nodes[n.via]?.path ?? '') ?? n);
      return {
        n,
        x: from.x,
        y: from.y,
        vx: 0,
        vy: 0,
        sx: 0,
        sy: 0,
        out: 0,
        alpha: first ? 1 : 0,
        name: 0,
        hot: 0,
        missed: 0,
        hit: true,
        width: 0,
      };
    });
    const now = performance.now();
    this.lines = graph.edges.map((e) => ({
      ...e,
      born: first || this.still || drawn.has(this.pathsOf(e)) ? -Infinity : now,
    }));
    const links = (d: Dot) => d.n.in.length + d.n.out.length;
    this.order = [...this.dots].sort(
      (a, b) => +(b.n.at === graph.root) - +(a.n.at === graph.root) || links(b) - links(a),
    );
    this.seek();
    this.hovered = -1;
    this.drag = undefined;
    // It names a note by its place in the list before.
    this.press = undefined;
    if (first) {
      this.entered = now;
      this.fit(true);
    } else {
      this.settle();
      const picked = this.find(this.look.picked);
      // Followed to its new place, but left alone when only something else changed.
      if (picked && rested && Math.hypot(picked.n.x - rested.x, picked.n.y - rested.y) > 1)
        this.lookAt(picked.n);
    }
    this.wake();
  }

  /** Shows what the page asks for. The camera goes to what is new. */
  set(look: Look) {
    const { picked, query, folder, walking } = this.look;
    this.look = look;
    if (!this.graph) return;
    const chosen = look.picked !== picked && this.find(look.picked);
    if (chosen) {
      this.hovered = -1;
      this.lookAt(chosen.n);
    } else if (look.walking && !walking) this.fit();
    else if (look.query !== query) {
      this.seek();
      const hits = this.dots.filter((d) => d.hit).map((d) => d.n);
      this.frameOf(hits.length ? hits : this.graph.nodes);
    } else if (look.folder !== folder && this.graph.folders.length > COLOURS)
      // Of many folders the chosen one can be small and far off, so the view goes there and comes back.
      this.frameOf(
        look.folder ? this.graph.nodes.filter((n) => n.folder === look.folder) : this.graph.nodes,
      );
    if (look.walking !== walking) {
      clearTimeout(this.walkTimer);
      this.walkedFrom = performance.now();
      if (look.walking)
        this.walkTimer = setTimeout(
          this.on.walked,
          this.still ? 0 : (this.graph.far + 1) * STEP_MS + 250,
        );
    }
    this.wake();
  }

  /** Reads the theme's colours again. */
  paintAgain() {
    this.colours = undefined;
    for (const d of this.dots) d.width = 0;
    this.wake();
  }

  /** Marks a note from outside the picture, like a row in the panel. */
  hover(path: string) {
    this.hovered = path ? (this.find(path)?.n.at ?? -1) : -1;
    this.wake();
  }

  hoverFolder(name: string) {
    this.hoveredFolder = name;
    this.wake();
  }

  zoomIn = () => this.zoomAt(this.aim.k * 1.35, this.middle.x, this.middle.y);
  zoomOut = () => this.zoomAt(this.aim.k / 1.35, this.middle.x, this.middle.y);
  /** Every note back in its own place, and all of them in view. */
  reset = () => {
    if (this.graph && this.put.size) {
      this.put.clear();
      this.layOut(this.graph);
      this.settle();
    }
    this.fit();
  };
  private fit(now = false) {
    this.frameOf(this.graph?.nodes ?? [], now);
  }

  /** The note an arrow key leads to from the picked one. */
  toward(dx: number, dy: number) {
    if (!this.graph) return '';
    const from = this.find(this.look.picked)?.n;
    if (!from) return this.graph.nodes[Math.max(0, this.graph.root)]?.path ?? '';
    return noteToward(this.graph, from, dx, dy)?.path ?? '';
  }

  private get still() {
    return !!this.motion?.matches;
  }
  private find(path: string) {
    return path ? this.dots.find((d) => d.n.path === path) : undefined;
  }
  private pathsOf = (e: GraphEdge) =>
    [this.dots[e.from]?.n.path, this.dots[e.to]?.n.path].sort().join('\0');
  private seek() {
    const query = this.look.query.trim().toLowerCase();
    for (const d of this.dots)
      d.hit = !query || `${d.n.title} ${d.n.path}`.toLowerCase().includes(query);
  }

  /** Every note in its own place, or where the reader put it. */
  private layOut(graph: NoteGraph) {
    placeNotes(graph, this.tall);
    for (const n of graph.nodes) Object.assign(n, this.put.get(n.path));
  }

  /** Whether the picture went from wide to tall, or back. */
  private measure() {
    const { clientWidth, clientHeight } = this.canvas.parentElement!;
    const density = window.devicePixelRatio || 1;
    this.w = clientWidth;
    this.h = clientHeight;
    this.narrow = clientWidth < 720;
    this.rtl = getComputedStyle(this.canvas).direction === 'rtl';
    this.canvas.width = Math.round(clientWidth * density);
    this.canvas.height = Math.round(clientHeight * density);
    this.pen?.setTransform(density, 0, 0, density, 0, 0);
    const tall = clientHeight > clientWidth;
    const turned = tall !== this.tall;
    if (turned) {
      this.tall = tall;
      if (this.graph) {
        this.layOut(this.graph);
        this.jump();
      }
    }
    this.wake();
    return turned;
  }

  private wake = () => {
    if (this.frame || this.stop.signal.aborted) return;
    this.last = 0;
    this.frame = requestAnimationFrame(this.draw);
  };
  private jump() {
    for (const d of this.dots) Object.assign(d, { x: d.n.x, y: d.n.y, vx: 0, vy: 0 });
    this.loose = false;
  }
  private settle() {
    if (this.still) this.jump();
    else this.loose = true;
  }

  /** Every note hangs on a spring at its own place. A dragged one takes the linked ones along. */
  private step() {
    const { drag, cam } = this;
    const held = drag && this.dots[drag.at];
    const near = new Set(held ? [...held.n.in, ...held.n.out] : []);
    const over = !drag && !this.still ? this.dots[this.hovered]?.n : undefined;
    const room = ROOM / cam.k;
    let most = 0;
    for (const d of this.dots) {
      let { x, y } = d.n;
      if (over && over !== d.n) {
        // The others make a little room for the note under the pointer, the nearest the most.
        const ax = x - over.x;
        const ay = y - over.y;
        const away = Math.hypot(ax, ay) || 1;
        if (away < room) {
          const push = (PUSH / cam.k) * (1 - away / room);
          x += (ax / away) * push;
          y += (ay / away) * push;
        }
      }
      if (drag && held) {
        if (d === held) {
          Object.assign(d, { x: drag.x, y: drag.y, vx: 0, vy: 0 });
          continue;
        }
        if (near.has(d.n.at)) {
          x += (drag.x - held.n.x) * 0.38;
          y += (drag.y - held.n.y) * 0.38;
        }
        const ax = d.x - drag.x;
        const ay = d.y - drag.y;
        const away = Math.hypot(ax, ay) || 1;
        if (away < 34) {
          x += (ax / away) * (34 - away);
          y += (ay / away) * (34 - away);
        }
      }
      d.vx = (d.vx + (x - d.x) * 0.075) * 0.77;
      d.vy = (d.vy + (y - d.y) * 0.075) * 0.77;
      d.x += d.vx;
      d.y += d.vy;
      most = Math.max(
        most,
        Math.abs(x - d.x) + Math.abs(y - d.y) + Math.abs(d.vx) + Math.abs(d.vy),
      );
    }
    if (!drag && most < 0.04) this.loose = false;
  }

  private draw = (now: number) => {
    this.frame = 0;
    if (!this.pen || !this.graph || !this.w) return;
    const dt = this.last ? Math.min(40, now - this.last) : 16;
    this.last = now;
    let busy = false;
    if (this.hovered !== this.pushed) {
      this.pushed = this.hovered;
      if (!this.still) this.loose = true;
    }
    if (this.loose) {
      for (let i = Math.max(1, Math.round(dt / 16)); i > 0 && this.loose; i--) this.step();
      busy = true;
    }
    const { cam, aim, glide } = this;
    if (!this.pan && Math.hypot(glide.x, glide.y) > 0.02 && !this.still) {
      for (const c of [cam, aim]) {
        c.x -= (glide.x * dt) / cam.k;
        c.y -= (glide.y * dt) / cam.k;
      }
      const slower = Math.exp(-dt / 180);
      glide.x *= slower;
      glide.y *= slower;
      busy = true;
    }
    if (
      Math.abs(aim.x - cam.x) + Math.abs(aim.y - cam.y) > 0.05 ||
      Math.abs(aim.k / cam.k - 1) > 0.0005
    ) {
      const ms = this.still ? 0.01 : this.quick ? 45 : 110;
      cam.x = ease(cam.x, aim.x, dt, ms);
      cam.y = ease(cam.y, aim.y, dt, ms);
      cam.k = Math.exp(ease(Math.log(cam.k), Math.log(aim.k), dt, ms));
      busy = true;
    } else Object.assign(cam, aim);
    if (this.paint(this.pen, this.graph, now, dt)) busy = true;
    if (busy) this.frame = requestAnimationFrame(this.draw);
    else this.last = 0;
  };

  private place = (p: { x: number; y: number }) => [
    (p.x - this.cam.x) * this.cam.k + this.middle.x,
    (p.y - this.cam.y) * this.cam.k + this.middle.y,
  ];

  /** Draws one frame. Returns whether another one is needed. */
  private paint(g: CanvasRenderingContext2D, graph: NoteGraph, now: number, dt: number) {
    const { dots, look, narrow } = this;
    const { many, root } = graph;
    const c = (this.colours ??= readColours(this.canvas.parentElement!));
    const { k } = this.cam;
    let busy = false;
    const toward = (from: number, to: number, ms: number) => {
      const next = ease(from, to, dt, this.still ? 0.01 : ms);
      if (Math.abs(next - to) > 0.01) busy = true;
      return next;
    };

    const zoom = `${Math.round(k * 100)}%`;
    const label = this.percent.current;
    if (label && label.textContent !== zoom) label.textContent = zoom;
    // The panel covers one side, or the lower half on a phone.
    this.aside = toward(this.aside, look.picked && !narrow ? 1 : 0, 90);
    this.middle.x = this.w / 2 + (this.rtl ? 1 : -1) * (PANEL / 2) * this.aside;
    this.middle.y = this.h / 2 - (narrow && look.picked ? this.h * 0.25 : 0);

    g.clearRect(0, 0, this.w, this.h);
    const picked = this.find(look.picked)?.n.at ?? -1;
    const at = this.hovered >= 0 ? this.hovered : (this.drag?.at ?? picked);
    const lit = at >= 0 ? new Set([at, ...dots[at].n.in, ...dots[at].n.out]) : null;
    const searching = !!look.query.trim();
    const only = this.hoveredFolder || look.folder;
    const walk = !look.walking ? -1 : this.still ? Infinity : (now - this.walkedFrom) / STEP_MS;
    const walked = walk > graph.far + 1;
    if (look.walking && walk < graph.far + 4) busy = true;

    const since = this.still ? Infinity : (now - this.entered) / 1000;
    const [ox, oy] = this.place(dots[root] ?? { x: 0, y: 0 });
    for (const d of dots) {
      const { n } = d;
      // Out of the index to its place. What is closer to the index goes first.
      const wait = many
        ? (n.depth < 0 ? 5 : n.depth) * 0.07
        : (n.depth < 0 ? 4 : n.depth) * 0.055 + (n.at % 7) * 0.008;
      const out = since === Infinity ? 1 : spring(since - Math.min(wait, 0.9), 0.75, 0.16);
      if (since < Math.min(wait, 0.9) + 1.5) busy = true;
      const [x, y] = this.place(d);
      d.sx = ox + (x - ox) * out;
      d.sy = oy + (y - oy) * out;
      d.out = between(0, out, 1);
      let to = 1;
      if (lit && !lit.has(n.at)) to = 0.13;
      if (searching && !d.hit) to = 0.1;
      if (only && n.folder !== only) to = 0.1;
      if (look.walking && to === 1 && !(n.depth >= 0 && walk >= n.depth))
        to = n.depth < 0 && walked ? 1 : 0.28;
      d.alpha = toward(d.alpha, to, 55);
      d.missed = toward(d.missed, walked && n.lost ? 1 : 0, 110);
      d.hot = toward(d.hot, n.at === at ? 1 : 0, 55);
    }

    const frame: Frame = {
      g,
      graph,
      dots,
      colours: c,
      w: this.w,
      h: this.h,
      k,
      now,
      at,
      picked,
      lit,
      searching,
      walk,
      folders: [look.folder, this.hoveredFolder],
      stale: look.stale,
      size: between(0.62, Math.pow(k, 0.72), 1.9),
      place: this.place,
      toward,
    };
    g.lineCap = 'round';
    // The rings a few notes stand on open with them.
    drawRings(frame, since === Infinity ? 1 : spring(since, 0.75, 0.16));
    if (drawLines(frame, this.lines)) busy = true;
    drawDots(frame);
    // Judged at rest, so that names stay put while the dots make room.
    const rest = (d: Dot) => (this.drag ? [d.sx, d.sy] : this.place(d.n));
    if (drawNames(frame, this.order, rest)) busy = true;
    g.globalAlpha = 1;
    return busy;
  }

  private spot(e: MouseEvent) {
    const box = this.canvas.getBoundingClientRect();
    // The dialog opens a little smaller than it is.
    const scale = box.width / this.w || 1;
    return { x: (e.clientX - box.left) / scale, y: (e.clientY - box.top) / scale };
  }
  private noteAt(e: PointerEvent) {
    const p = this.spot(e);
    let at = -1;
    let least = e.pointerType === 'touch' ? 24 : 15;
    for (const d of this.dots) {
      const away = Math.hypot(d.sx - p.x, d.sy - p.y) - d.n.r * Math.min(1.6, this.cam.k);
      if (away < least) {
        least = away;
        at = d.n.at;
      }
    }
    return { ...p, at };
  }
  private world = (x: number, y: number) => ({
    x: (x - this.middle.x) / this.cam.k + this.cam.x,
    y: (y - this.middle.y) / this.cam.k + this.cam.y,
  });

  private down = (e: PointerEvent) => {
    if (e.button !== 0) return;
    const p = this.noteAt(e);
    this.canvas.setPointerCapture?.(e.pointerId);
    this.pointers.set(e.pointerId, p);
    this.glide = { x: 0, y: 0 };
    if (this.pointers.size === 2) {
      const [a, b] = [...this.pointers.values()];
      if (this.drag) this.settle();
      this.drag = undefined;
      this.pan = undefined;
      this.pinch = { apart: Math.hypot(a.x - b.x, a.y - b.y) || 1, k: this.cam.k };
      return;
    }
    this.moved = 0;
    this.press = p;
    if (p.at >= 0) {
      const dot = this.dots[p.at];
      const w = this.world(p.x, p.y);
      this.drag = { at: p.at, dx: dot.x - w.x, dy: dot.y - w.y, x: dot.x, y: dot.y };
    } else this.pan = { x: p.x, y: p.y, t: e.timeStamp };
    this.wake();
  };

  private move = (e: PointerEvent) => {
    const p = this.noteAt(e);
    if (this.pointers.has(e.pointerId)) this.pointers.set(e.pointerId, p);
    if (this.pinch && this.pointers.size >= 2) {
      const [a, b] = [...this.pointers.values()];
      this.moved = Infinity;
      const k = (this.pinch.k * Math.hypot(a.x - b.x, a.y - b.y)) / this.pinch.apart;
      this.zoomAt(k, (a.x + b.x) / 2, (a.y + b.y) / 2);
      Object.assign(this.cam, this.aim);
      return;
    }
    if (this.press)
      this.moved = Math.max(this.moved, Math.hypot(p.x - this.press.x, p.y - this.press.y));
    if (this.drag) {
      if (this.moved <= 4) return;
      const w = this.world(p.x, p.y);
      this.drag.x = w.x + this.drag.dx;
      this.drag.y = w.y + this.drag.dy;
      this.hovered = this.drag.at;
      this.loose = true;
    } else if (this.pan) {
      const dt = Math.max(1, e.timeStamp - this.pan.t);
      const dx = p.x - this.pan.x;
      const dy = p.y - this.pan.y;
      for (const c of [this.cam, this.aim]) {
        c.x -= dx / this.cam.k;
        c.y -= dy / this.cam.k;
      }
      this.aim.k = this.cam.k;
      this.whole = false;
      this.glide = {
        x: this.glide.x * 0.6 + (dx / dt) * 0.4,
        y: this.glide.y * 0.6 + (dy / dt) * 0.4,
      };
      this.pan = { x: p.x, y: p.y, t: e.timeStamp };
    } else if (e.pointerType !== 'touch') {
      this.hovered = p.at;
      this.canvas.style.cursor = p.at >= 0 ? 'pointer' : '';
    }
    this.wake();
  };

  private up = (e: PointerEvent) => {
    if (!this.pointers.delete(e.pointerId)) return;
    const pressed = e.type === 'pointerup' && !this.pinch && this.moved <= 4 && this.press;
    // A pan that stopped before it was let go does not glide on.
    if (this.pan && e.timeStamp - this.pan.t > 60) this.glide = { x: 0, y: 0 };
    if (this.drag && !pressed) {
      const n = this.dots[this.drag.at]?.n;
      if (n && e.type === 'pointerup') {
        const { x, y } = this.drag;
        Object.assign(n, { x, y });
        this.put.set(n.path, { x, y });
      }
      this.settle();
    }
    this.drag = undefined;
    this.pan = undefined;
    if (e.pointerType === 'touch') this.hovered = -1;
    if (!this.pointers.size) {
      this.pinch = undefined;
      this.press = undefined;
    }
    if (pressed) this.on.pick(this.dots[pressed.at]?.n.path ?? '');
    this.wake();
  };

  private wheel = (e: WheelEvent) => {
    e.preventDefault();
    const { x, y } = this.spot(e);
    // Lines and pages, as some mice report, are turned into pixels.
    const delta = e.deltaY * (e.deltaMode === 1 ? 16 : e.deltaMode === 2 ? this.h : 1);
    this.zoomAt(this.aim.k * Math.exp(-delta * (e.ctrlKey ? 0.01 : 0.0022)), x, y);
    this.quick = true;
  };

  /** Zooms round a point of the screen, which stays where it is. */
  private zoomAt(zoom: number, x: number, y: number) {
    const k = between(this.least, zoom, MAX_ZOOM);
    const wx = (x - this.middle.x) / this.aim.k + this.aim.x;
    const wy = (y - this.middle.y) / this.aim.k + this.aim.y;
    this.aim = { k, x: wx - (x - this.middle.x) / k, y: wy - (y - this.middle.y) / k };
    this.quick = false;
    this.whole = false;
    this.wake();
  }

  private goTo(aim: { x: number; y: number; k: number }, whole = false) {
    this.aim = aim;
    this.whole = whole;
    this.quick = false;
    this.glide = { x: 0, y: 0 };
    this.wake();
  }
  /** Brings these notes into view, clear of the buttons round the edge. */
  private frameOf(notes: GraphNode[], now = false) {
    if (!notes.length || !this.w) return;
    // The middle of the rings is the middle of the window.
    const ring = notes === this.graph?.nodes ? this.graph.orbits.at(-1) : undefined;
    let [x0, x1, y0, y1] = ring
      ? [-ring.rx, ring.rx, -ring.ry, ring.ry]
      : [Infinity, -Infinity, Infinity, -Infinity];
    for (const { x, y } of notes) {
      x0 = Math.min(x0, x);
      x1 = Math.max(x1, x);
      y0 = Math.min(y0, y);
      y1 = Math.max(y1, y);
    }
    const panel = this.look.picked && !this.narrow ? PANEL : 0;
    const low = this.w < 1000;
    const k = Math.min(
      Math.max(40, this.w - panel - (this.narrow && !ring ? 96 : 150)) / Math.max(60, x1 - x0),
      Math.max(40, this.h - (low ? 230 : 190)) / Math.max(60, y1 - y0),
      1.5,
    );
    this.least = Math.min(this.least, k);
    this.goTo(
      { x: (x0 + x1) / 2, y: (y0 + y1) / 2 + (low ? 34 : 12) / k, k },
      notes === this.graph?.nodes,
    );
    if (now) Object.assign(this.cam, this.aim);
  }
  /** The note in the middle, with all it is linked to still in sight. */
  private lookAt(n: GraphNode) {
    const { nodes, root, many } = this.graph!;
    const near = [...n.in, ...n.out].map((i) => nodes[i]);
    if (!near.length && nodes[root]) near.push(nodes[root]);
    const w = this.w - (this.narrow ? 0 : PANEL);
    const h = this.narrow ? this.h * 0.48 : this.h;
    const dx = Math.max(60, ...near.map((m) => Math.abs(m.x - n.x)));
    const dy = Math.max(60, ...near.map((m) => Math.abs(m.y - n.y)));
    const k = Math.min((w / 2 - 70) / dx, (h / 2 - (this.narrow ? 60 : 100)) / dy);
    this.goTo({ x: n.x, y: n.y, k: between(0.35, k, many ? 2.4 : 1.6) });
  }
}
