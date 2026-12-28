import type { AvailableTarget, Extra, ExtraTarget } from '../../api/client';
import { joinFile, shortenHome } from '../../lib/paths';
import { baseName } from '../projects/projectView';
import { bareExtraName, relPathOf, underProject } from './projectExtras';
import { targetOf } from './TargetMark';

export type MapSide = 'extra' | 'target';

export interface MapExtra {
  id: string;
  side: 'extra';
  name: string;
  extra: Extra;
  /** Its source is not there. */
  gone: boolean;
}

export interface MapTarget {
  id: string;
  side: 'target';
  name: string;
  /** The tool the folder belongs to. Without one it is named by the folder. */
  target?: string;
}

export type MapItem = MapExtra | MapTarget;

/** An extra in one target. Two folders of the same target are one link. */
export interface MapLink {
  key: string;
  extra: string;
  target: string;
  paths: string[];
  /** The mode, or the extension that writes the copy. */
  tag: string;
  copies: boolean;
  /** The status, when it is not in sync. */
  trouble?: string;
  gone: boolean;
}

export interface ExtrasMap {
  extras: MapExtra[];
  targets: MapTarget[];
  links: MapLink[];
}

const parentOf = (path: string) => path.replace(/[\\/]+$/, '').replace(/[\\/][^\\/]*$/, '');

/** Where a folder that is no known tool's is: the folder that holds it, unless that is home or the root. */
function placeOf(path: string, file: boolean): string {
  const own = shortenHome(path.replace(/[\\/]+$/, ''));
  const parent = shortenHome(parentOf(path));
  return file || parent === '' || parent === '~' || /^[A-Za-z]:$/.test(parent) ? own : parent;
}

/** Which extras go to which targets. `root` is the project's folder when they are its own extras. */
export function extrasMap(extras: Extra[], known: AvailableTarget[], root?: string): ExtrasMap {
  const targets: MapTarget[] = [];
  const links: MapLink[] = [];
  const targetFor = (extra: Extra, tg: ExtraTarget): MapTarget => {
    if (root !== undefined) {
      const folder = underProject(relPathOf(tg)).split(/[\\/]/)[0];
      // The project itself is `t:`, apart from a folder of the same name in it.
      return { id: `t:${folder}`, side: 'target', name: folder || baseName(root) };
    }
    const tool = targetOf(tg.path, known);
    if (tool) return { id: `t:${tool}`, side: 'target', name: tool, target: tool };
    const name = placeOf(tg.path, extra.file !== undefined);
    return { id: `t:${name}`, side: 'target', name };
  };
  const nodes = extras.map((extra): MapExtra => {
    const id = `e:${extra.name}`;
    for (const tg of extra.targets) {
      const made = targetFor(extra, tg);
      const target = targets.find((item) => item.id === made.id) ?? made;
      if (target === made) targets.push(made);
      const folder = root === undefined ? shortenHome(tg.path) : underProject(relPathOf(tg));
      const file = extra.file && (tg.as || extra.file);
      const path = file ? (folder ? joinFile(folder, file) : file) : folder || '.';
      const tag = tg.extension || tg.mode;
      const gone = !extra.source_exists || tg.status === 'no source';
      const trouble = gone || tg.status === 'synced' ? undefined : tg.status;
      const link = links.find((item) => item.extra === id && item.target === target.id);
      if (link) {
        link.paths.push(path);
        if (!link.tag.split(', ').includes(tag)) link.tag += `, ${tag}`;
        link.copies ||= tg.mode === 'copy';
        link.trouble ??= trouble;
        link.gone ||= gone;
      } else
        links.push({
          key: `${id}>${target.id}`,
          extra: id,
          target: target.id,
          paths: [path],
          tag,
          copies: tg.mode === 'copy',
          trouble,
          gone,
        });
    }
    return { id, side: 'extra', name: bareExtraName(extra), extra, gone: !extra.source_exists };
  });
  // Tools first, then folders; each near the extras that go to it, so the list reads like the other one.
  const near = (target: MapTarget) => {
    const at = links
      .filter((link) => link.target === target.id)
      .map((link) => nodes.findIndex((node) => node.id === link.extra));
    return at.reduce((a, b) => a + b, 0) / at.length;
  };
  targets.sort((a, b) => Number(!a.target) - Number(!b.target) || near(a) - near(b));
  return { extras: nodes, targets, links };
}

export const linksOf = (map: ExtrasMap, id: string) =>
  map.links.filter((link) => link.extra === id || link.target === id);

/** What to pick when the other list is opened: something the picked item is tied to. */
export function neighbor(map: ExtrasMap, id: string, side: MapSide): string | undefined {
  const [link] = linksOf(map, id);
  return link?.[side] ?? (side === 'extra' ? map.extras : map.targets)[0]?.id;
}

export interface MapBox {
  id: string;
  x: number;
  y: number;
  w: number;
  h: number;
  /** The picked item. */
  main: boolean;
  /** A card without room for a second line. */
  slim: boolean;
  /** What ties a card to the picked item. */
  link?: MapLink;
}

const EDGE = 44;
const MAIN = { w: 232, h: 154 };
const CARD_WIDTH = 320;
// The least room for the lines between the picked item and its cards.
const LINES = 160;
const LIST_ROW = 36;
export const SEARCH_PAST = 12;

/** One height for every pick, so the dialog never jumps. */
export function mapHeight(map: ExtrasMap): number {
  const most = Math.max(
    0,
    ...[...map.extras, ...map.targets].map(({ id }) => linksOf(map, id).length),
  );
  const long = Math.max(map.extras.length, map.targets.length);
  const list = long * LIST_ROW + (long > SEARCH_PAST ? 110 : 76);
  return Math.max(500, Math.min(680, 100 + Math.max(most * 66 + 40, list)));
}

/** The picked item large on its side, and a card across from it for each item it is tied to. */
export function mapLayout(
  map: ExtrasMap,
  focus: string,
  width: number,
  view: number,
): { depth: number; boxes: MapBox[] } {
  const links = linksOf(map, focus);
  const left = map.extras.some((item) => item.id === focus);
  const count = links.length;
  const picked = map.extras.find((item) => item.id === focus);
  // A few cards have room to name both folders of a target.
  const two = left && count < 6 && links.some((link) => link.paths.length === 2);
  const step = Math.max(46, Math.min(two ? 96 : 84, (view - 40) / Math.max(1, count)));
  const depth = Math.round(count * step + 40 > view + 1 ? count * step + 64 : view);
  const top = depth > view ? 32 : (view - count * step) / 2;
  const slim = step < 60;
  const card = Math.min(CARD_WIDTH, width - EDGE * 2 - MAIN.w - LINES);
  const far = width - EDGE;
  const h = MAIN.h + (picked?.extra.source_type === 'per-extra' ? 18 : 0);
  return {
    depth,
    boxes: [
      {
        id: focus,
        x: count === 0 ? (width - MAIN.w) / 2 : left ? EDGE : far - MAIN.w,
        y: (view - h) / 2,
        w: MAIN.w,
        h,
        main: true,
        slim: false,
      },
      ...links.map((link, i): MapBox => {
        const tall = slim ? step - 8 : two && link.paths.length === 2 ? 76 : 58;
        return {
          id: left ? link.target : link.extra,
          x: left ? far - card : EDGE,
          y: top + i * step + (step - tall) / 2,
          w: card,
          h: tall,
          main: false,
          slim,
          link,
        };
      }),
    ],
  };
}
