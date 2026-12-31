import { parse as parseYaml } from 'yaml';
import { parseSkillMarkdown } from './frontmatter';
import { scalarText } from './scalarText';

export type HNode = {
  type: string;
  tagName?: string;
  value?: string;
  properties?: Record<string, unknown>;
  children?: HNode[];
};

export type Placed = HNode & { position?: { start: { line: number }; end: { line: number } } };

/** Puts the blocks that hold any of the lines `from` to `to` in one marked box, so a page can show
 *  and scroll to them. */
export function rehypePassage({ from, to }: { from: number; to: number }) {
  return (tree: Placed) => {
    const kids = (tree.children ?? []) as Placed[];
    const holds = ({ type, position: at }: Placed) =>
      type === 'element' && !!at && at.end.line >= from && at.start.line <= to;
    const found = kids.filter(holds);
    if (found.length === 0) return;
    const first = kids.indexOf(found[0]);
    const count = kids.indexOf(found[found.length - 1]) - first + 1;
    kids.splice(first, count, {
      type: 'element',
      tagName: 'div',
      properties: { dataPassage: '' },
      children: kids.slice(first, first + count),
    });
  };
}

/** A leading --- block is frontmatter only when it is a YAML map; otherwise it is a rule and text. */
function isYamlMap(text: string) {
  try {
    const v: unknown = parseYaml(text);
    return v !== null && typeof v === 'object' && !Array.isArray(v);
  } catch {
    return false;
  }
}

const cell = (v: unknown): string =>
  v == null
    ? ''
    : Array.isArray(v)
      ? v.map(cell).join(', ')
      : typeof v === 'object'
        ? JSON.stringify(v)
        : scalarText(v);

/** A leading frontmatter block as table rows, and the markdown after it. */
export function splitFrontmatter(text: string): {
  rows: string[][];
  body: string;
  /** The values as the YAML holds them. */
  raw: Record<string, unknown>;
} {
  // Some editors start a file with a byte order mark.
  const md = text.replace(/^\uFEFF/, '');
  if (!/^---\r?\n/.test(md)) return { rows: [], body: md, raw: {} };
  const parsed = parseSkillMarkdown(md);
  if (!parsed.hasFrontmatter || !isYamlMap(parsed.rawFrontmatter))
    return { rows: [], body: md, raw: {} };
  const rows = Object.entries(parsed.frontmatter).flatMap(([k, v]) =>
    v && typeof v === 'object' && !Array.isArray(v)
      ? Object.entries(v).map(([sub, x]) => [`${k}.${sub}`, cell(x)])
      : [[k, cell(v)]],
  );
  return { rows, body: parsed.body, raw: parsed.frontmatter };
}

/** How many lines of `text` stand above `body`, which is the end of it. */
export const linesAbove = (text: string, body: string) =>
  text.split('\n').length - body.split('\n').length;
