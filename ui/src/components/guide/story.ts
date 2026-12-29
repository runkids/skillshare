import type { LucideIcon } from 'lucide-react';
import type { Shot, Spot } from './Stage';

/*
 * A clip as data: which things there are, and what happens to them at which step. Where they stand,
 * the lines between them, the pointer and the camera follow from that, for a wide screen and a phone.
 * Any text can be a translation key; `t` leaves everything else as it is.
 */

type Tone = 'new' | 'bad' | 'dim' | 'struck' | 'me' | 'strong' | 'warn';

/** What a row says from one step on, until the next one in its place. */
export interface Says {
  text: string;
  from?: number;
  until?: number;
  /** Seconds it waits within its step */
  wait?: number;
  icon?: LucideIcon;
  /** Logo of a tool in place of an icon */
  tool?: string;
  tone?: Tone;
  /** Words, not code */
  words?: boolean;
  /** Small, at the end of the row */
  end?: string;
  endTone?: Tone;
  indent?: number;
  /** Appears letter by letter */
  typed?: boolean;
}
/** A row can hold a control, which the pointer presses at the step `press`. */
export interface Row {
  says: Says[];
  control?: {
    kind: 'tick' | 'switch' | 'radio' | 'go';
    on?: boolean;
    press?: number;
    /** Steps at which it changes without being pressed */
    turns?: number[];
    /** For `go`, a small button: its words, and the steps it is there from and until */
    label?: string;
    from?: number;
    over?: number;
  };
  /** Steps at which it is being looked at */
  lit?: number[];
}

interface Base {
  id: string;
  from?: number;
  until?: number;
}
export interface Sheet extends Base {
  kind: 'sheet';
  name: string;
  icon?: LucideIcon;
  tool?: string;
  end?: string;
  rows: Row[];
  w: number;
  /** A terminal: light words on black */
  dark?: boolean;
  /** Steps at which it stands out from the others */
  lit?: number[];
}
export interface Folder extends Base {
  kind: 'folder';
  name: string;
  open: number[];
}
export interface Button extends Base {
  kind: 'button';
  name: string;
  icon?: LucideIcon;
  press?: number;
  /** Another button in its place later on */
  next?: { from: number; name: string; icon?: LucideIcon; press?: number }[];
}
/** A bar that fills up: `parts` of the whole, each from its step on. */
export interface Meter extends Base {
  kind: 'meter';
  name: string;
  parts: { size: number; from: number; until?: number; tone?: Tone; text?: string }[];
  /** Where the limit is */
  marks?: { at: number; from: number }[];
}
export interface Box extends Base {
  kind: 'box';
  name: string;
  open: number;
}
/** A folder one can look into: what it holds are cards. The first `inner.rows` are in a folder within. */
export interface Holder extends Base {
  kind: 'holder';
  name: string;
  icon?: LucideIcon;
  rows: Row[];
  w: number;
  inner?: { name: string; rows: number; from?: number };
  end?: string;
  /** Tools that work in it */
  tools?: { id: string; from?: number }[];
  /** From this step on it is ticked off, or left out */
  ticked?: number;
  faded?: number;
}
export type Item = Sheet | Folder | Button | Meter | Box | Holder;

/** `a` or `a.2`, the third row of a. */
export interface Link {
  from: string;
  to: string;
  on: number;
  until?: number;
  /** Downloaded again each time, not a link */
  dash?: boolean;
  label?: string;
  wait?: number;
}
export interface Fly {
  at: number;
  from: string;
  to: string;
  text: string;
  icon?: LucideIcon;
  wait?: number;
}
/** A line around things that belong together, with their name on it. */
export interface Frame {
  name: string;
  icon?: LucideIcon;
  around: string;
  from?: number;
}
export interface Story {
  /** How long each step lasts, in ms; the first is the time before anything happens */
  beats: number[];
  /** The steps at which a line of its subtitles begins; line n is `guide.say.<id>.<n>` */
  says: number[];
  /** Columns from left to right; on a phone from top to bottom */
  cols: Item[][];
  links?: Link[];
  flies?: Fly[];
  frames?: Frame[];
  /** What the camera takes in from a step on; '' is everything there is */
  look: Record<number, string>;
  /** The same for a phone, where everything at once would be too small */
  lookTall?: Record<number, string>;
  gap?: number;
}

type Rest<T> = Partial<Omit<T, 'kind' | 'id' | 'name'>>;
export const sheet = (id: string, name: string, rows: Row[], rest: Rest<Sheet> = {}): Sheet => ({
  kind: 'sheet',
  id,
  name,
  rows,
  w: 270,
  ...rest,
});
export const folder = (
  id: string,
  name: string,
  open: number[] = [],
  rest: Rest<Folder> = {},
): Folder => ({ kind: 'folder', id, name, open, ...rest });
export const button = (
  id: string,
  name: string,
  press?: number,
  rest: Rest<Button> = {},
): Button => ({ kind: 'button', id, name, press, ...rest });
export const holder = (id: string, name: string, rows: Row[], rest: Rest<Holder> = {}): Holder => ({
  kind: 'holder',
  id,
  name,
  rows,
  w: 270,
  ...rest,
});
export const row = (text: string, rest: Omit<Says, 'text'> & Omit<Row, 'says'> = {}): Row => {
  const { control, lit, ...says } = rest;
  return { says: [{ text, ...says }], control, lit };
};
/** One place that says one thing after another. */
export const swap = (...says: Says[]): Row => ({ says });

const HEAD = 50;
const ROW = 34;
const PAD = 9;
/** The same for a holder: a card, the space above them, its front, and what a folder within adds */
const CARD = 44;
const TOP = 18;
const FRONT = 72;
const INNER = 34;
const UNDER = 14;
/** From the top of a thing to the middle of its row */
function rowAt(item: Item, i: number) {
  if (item.kind !== 'holder') return HEAD + PAD + (i + 0.5) * ROW;
  const within = item.inner ? INNER + (i >= item.inner.rows ? UNDER : 0) : 0;
  return TOP + within + (i + 0.5) * CARD;
}
interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}
function sizeOf(item: Item): [w: number, h: number] {
  switch (item.kind) {
    case 'sheet':
      return [item.w, item.rows.length ? HEAD + PAD * 2 + item.rows.length * ROW : HEAD];
    case 'holder':
      return [item.w, TOP + (item.inner ? INNER + UNDER : 0) + item.rows.length * CARD + FRONT];
    case 'folder':
      return [230, 176];
    case 'button':
      return [150, 44];
    case 'meter':
      return [330, 92];
    case 'box':
      return [200, 230];
  }
}

const STAGE = { wide: [1040, 500], tall: [388, 548] } as const;

export function layOut(story: Story, tall: boolean) {
  const rects: Record<string, Rect> = {};
  const gap = tall ? 58 : (story.gap ?? 130);
  const inner = tall ? 20 : 26;
  let along = 0;
  for (const col of story.cols) {
    const sizes = col.map(sizeOf);
    const height = sizes.reduce((sum, [, h]) => sum + h, inner * (sizes.length - 1));
    const width = Math.max(...sizes.map(([w]) => w));
    let y = tall ? along : -height / 2;
    col.forEach((item, i) => {
      const [w, h] = sizes[i];
      rects[item.id] = { x: tall ? 0 : along + width / 2, y: y + h / 2, w, h };
      y += h + inner;
    });
    along += (tall ? height : width) + gap;
  }
  const items = story.cols.flat();
  const find = (ref: string) => {
    const [id, n] = ref.split('.');
    const rect = rects[id];
    const y =
      n === undefined
        ? rect.y
        : rect.y -
          rect.h / 2 +
          rowAt(
            items.find((item) => item.id === id)!,
            Number(n),
          );
    return { ...rect, y, top: rect.y - rect.h / 2, bottom: rect.y + rect.h / 2 };
  };

  const frames = (story.frames ?? []).map((frame) => {
    const boxes = frame.around.split(' ').map((id) => rects[id]);
    const left = Math.min(...boxes.map((r) => r.x - r.w / 2)) - 22;
    const right = Math.max(...boxes.map((r) => r.x + r.w / 2)) + 22;
    const top = Math.min(...boxes.map((r) => r.y - r.h / 2)) - 52;
    const bottom = Math.max(...boxes.map((r) => r.y + r.h / 2)) + 20;
    const rect = { x: (left + right) / 2, y: (top + bottom) / 2, w: right - left, h: bottom - top };
    return { ...frame, rect };
  });

  const line = ({ from, to }: { from: string; to: string }) => {
    const [a, b] = [find(from), find(to)];
    if (tall) {
      const next = !from.includes('.') && !to.includes('.') && b.top - a.bottom < 70;
      if (next) return `M0 ${a.bottom + 5}V${b.top - 5}`;
      // Down beside the things in between
      const rail = Math.min(a.x - a.w / 2, b.x - b.w / 2) - 16;
      const [p, q] = [a.x - a.w / 2 - 4, b.x - b.w / 2 - 4];
      const r = a.y < b.y ? 12 : -12;
      return `M${p} ${a.y}H${rail + 12}Q${rail} ${a.y} ${rail} ${a.y + r}V${b.y - r}Q${rail} ${b.y} ${rail + 12} ${b.y}H${q}`;
    }
    const [x1, x2] = [a.x + a.w / 2 + 6, b.x - b.w / 2 - 6];
    const bend = (x2 - x1) * 0.5;
    return `M${x1} ${a.y}C${x1 + bend} ${a.y} ${x2 - bend} ${b.y} ${x2} ${b.y}`;
  };
  const arc = ({ from, to }: { from: string; to: string }) => {
    const [a, b] = [find(from), find(to)];
    const [dx, dy] = [b.x - a.x, b.y - a.y];
    const lift = Math.min(130, Math.hypot(dx, dy) * 0.3);
    return tall
      ? `M${a.x} ${a.y}Q${(a.x + b.x) / 2 + lift} ${(a.y + b.y) / 2} ${b.x} ${b.y}`
      : `M${a.x} ${a.y}Q${(a.x + b.x) / 2} ${Math.min(a.y, b.y) - lift} ${b.x} ${b.y}`;
  };
  const middle = ({ from, to }: { from: string; to: string }): Spot => {
    const [a, b] = [find(from), find(to)];
    return tall
      ? [0, (a.bottom + b.top) / 2]
      : [(a.x + a.w / 2 + b.x - b.w / 2) / 2, (a.y + b.y) / 2];
  };

  const shot = (step: number): Shot => {
    const look = (tall && story.lookTall) || story.look;
    const at = Object.keys(look)
      .map(Number)
      .filter((from) => from <= step)
      .at(-1)!;
    const names = look[at];
    const seen = names
      ? names.split(' ')
      : items.filter((i) => i.until === undefined || step < i.until).map((i) => i.id);
    const boxes = seen.map((id) => frames.find((f) => f.name === id)?.rect ?? rects[id]);
    if (!names) boxes.push(...frames.map((f) => f.rect));
    const left = Math.min(...boxes.map((r) => r.x - r.w / 2)) - (tall && boxes.length > 1 ? 18 : 0);
    const right = Math.max(...boxes.map((r) => r.x + r.w / 2));
    const top = Math.min(...boxes.map((r) => r.y - r.h / 2));
    const bottom = Math.max(...boxes.map((r) => r.y + r.h / 2));
    const [w, h] = STAGE[tall ? 'tall' : 'wide'];
    return {
      at: [(left + right) / 2, (top + bottom) / 2],
      zoom: Math.min(w / (right - left), h / (bottom - top), tall ? 1.12 : 1.55),
      lean: names || tall ? 0 : 8,
    };
  };

  /** Where the pointer goes: to each control a step before it is pressed. */
  const presses = items
    .flatMap((item): { step: number; at: Spot }[] => {
      const { x, y, w } = rects[item.id];
      if (item.kind === 'button')
        return [item, ...(item.next ?? [])].flatMap(({ press }) =>
          press ? [{ step: press, at: [x + 34, y + 8] as Spot }] : [],
        );
      if (item.kind !== 'sheet' && item.kind !== 'holder') return [];
      return item.rows.flatMap(({ control }, i) => {
        if (!control?.press) return [];
        const spot: Spot = [
          control.kind === 'switch' || control.kind === 'go' ? x + w / 2 - 36 : x - w / 2 + 28,
          find(`${item.id}.${i}`).y + 4,
        ];
        return [{ step: control.press, at: spot }];
      });
    })
    .sort((a, b) => a.step - b.step);
  const hand = (step: number) => {
    const next = presses.find((p) => p.step >= step) ?? presses.at(-1);
    return (
      next && {
        at: next.at,
        on: step >= next.step - 1 && step <= next.step,
        down: step === next.step,
      }
    );
  };
  return { rects, frames, line, arc, middle, shot, hand };
}

export function cuesOf({ beats }: Story) {
  let now = 0;
  return beats.map((beat) => (now += beat));
}

/** Characters that say about as much as half a word does elsewhere */
const DENSE = /[\u3040-\u30ff\u3400-\u9fff\uac00-\ud7af]/g;
const readingTime = (line: string) =>
  1000 + line.length * 55 + (line.match(DENSE)?.length ?? 0) * 95;
/** Holds the last step of a subtitle until there was time to read it; `lines` are in the reader's language. */
export function paced(cues: readonly number[], says: readonly number[], lines: string[]) {
  const start = (step: number) => (step ? cues[step - 1] : 0);
  let late = 0;
  let next = 1;
  return cues.map((cue, i) => {
    const step = i + 1;
    if (step === (says[next] ?? cues.length)) {
      late += Math.max(0, readingTime(lines[next - 1]) - (cue - start(says[next - 1])));
      next += 1;
    }
    return cue + late;
  });
}
