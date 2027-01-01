import {
  isMap,
  isScalar,
  isSeq,
  parse,
  parseDocument,
  type Node,
  type YAMLMap,
  type YAMLSeq,
} from 'yaml';
import {
  exactValues,
  isEmptyField,
  serializeField,
  serializeFrontmatter,
  type Frontmatter,
  type FrontmatterValue,
  type ParsedSkillMarkdown,
} from './frontmatter';

type Fields = Record<string, unknown>;

interface Splice {
  start: number;
  end: number;
  text: string;
}

const isFields = (value: unknown): value is Fields =>
  value != null && typeof value === 'object' && !Array.isArray(value);

/** Same values, whatever order the keys are in. */
export function sameValue(a: unknown, b: unknown): boolean {
  if (Object.is(a, b)) return true;
  if (Array.isArray(a) && Array.isArray(b)) {
    return a.length === b.length && a.every((item, i) => sameValue(item, b[i]));
  }
  if (!isFields(a) || !isFields(b)) return false;
  const keys = Object.keys(a);
  return (
    keys.length === Object.keys(b).length &&
    keys.every((key) => Object.hasOwn(b, key) && sameValue(a[key], b[key]))
  );
}

/**
 * The file with the edited fields and body. Only the lines of a changed field differ:
 * comments, quotes, order and line endings elsewhere stay as written, so undoing an edit
 * gives the original file back and a tracked repository is clean again.
 */
export function applyEdits(parsed: ParsedSkillMarkdown, fm: Frontmatter, body: string): string {
  const { bom, opening, header, closing } = parsed;
  const eol = (opening || parsed.body).includes('\r\n') ? '\r\n' : '\n';
  const before = parsed.frontmatter;
  // An empty field is not written, but a key the file already has without a value stays.
  const wanted: Frontmatter = {};
  for (const [key, value] of Object.entries(fm)) {
    if (!isEmptyField(value)) wanted[key] = value;
    else if (Object.hasOwn(before, key) && isEmptyField(before[key])) wanted[key] = before[key];
  }

  let head = opening + header + closing;
  if (!sameValue(before, wanted)) {
    const rebuilt = () =>
      serializeFrontmatter(wanted, undefined, parsed.rawFrontmatter)
        .slice('---\n'.length, -'---'.length)
        .replace(/\n/g, eol);
    head = parsed.hasFrontmatter
      ? opening + (editHeader(header, before, wanted, eol) ?? rebuilt()) + closing
      : `---${eol}${rebuilt()}---${eol}`;
  }
  // A textarea reports its text with \n only.
  const text =
    body !== parsed.body && parsed.body.includes('\r\n') ? body.replace(/\r?\n/g, '\r\n') : body;
  const gap = head && text && !head.endsWith('\n') ? eol : '';
  return bom + head + gap + text;
}

/** Undefined when the header cannot be edited in place, such as one that is not valid YAML. */
function editHeader(
  header: string,
  before: Frontmatter,
  wanted: Frontmatter,
  eol: string,
): string | undefined {
  try {
    const doc = parseDocument(header);
    if (doc.errors.length > 0) return undefined;
    const splices: Splice[] = [];
    if (isMap(doc.contents) && !doc.contents.flow) {
      editMap(header, doc.contents, before, wanted, exactValues(header), eol, splices, true);
    } else if (doc.contents === null) {
      for (const key of Object.keys(wanted)) {
        const text = serializeField(key, wanted[key], undefined, false).replace(/\n/g, eol) + eol;
        splices.push({ start: header.length, end: header.length, text });
      }
    } else {
      return undefined;
    }
    let out = '';
    let at = 0;
    for (const { start, end, text } of splices.sort((a, b) => a.start - b.start)) {
      out += header.slice(at, start) + text;
      at = end;
    }
    out += header.slice(at);
    // Anchors can make one field depend on another; never save a header that reads differently.
    return sameValue(parse(out) ?? {}, wanted) ? out : undefined;
  } catch {
    return undefined;
  }
}

function editMap(
  text: string,
  map: YAMLMap,
  before: Fields,
  wanted: Fields,
  exact: Fields,
  eol: string,
  splices: Splice[],
  root = false,
) {
  const field = (key: string, blockList = false) =>
    serializeField(key, wanted[key] as FrontmatterValue, exact[key], blockList)
      .split('\n')
      .map((line) => line && indent + line)
      .join(eol);
  let indent = '';
  let last = 0;
  for (const [i, { key: keyNode, value: node }] of map.items.entries()) {
    if (!isScalar(keyNode) || !keyNode.range) throw new Error('unsupported key');
    const start = text.lastIndexOf('\n', keyNode.range[0] - 1) + 1;
    const lead = text.slice(start, keyNode.range[0]);
    if (i === 0) indent = lead;
    if (lead.trim() || lead !== indent) throw new Error('unsupported key position');
    const key = String((keyNode.value as string | number | null) ?? '');
    const valueEnd = (node as Node | null)?.range?.[1];
    if (valueEnd === undefined) throw new Error('unsupported value');
    const lineEnd = endOfLine(text, valueEnd);
    last = lineEnd;
    if (!Object.hasOwn(wanted, key)) {
      splices.push({ start, end: lineEnd, text: '' });
    } else if (!sameValue(before[key], wanted[key])) {
      const [old, next] = [before[key], wanted[key]];
      if (
        isMap(node) &&
        !node.flow &&
        isFields(old) &&
        isFields(next) &&
        Object.keys(next).length
      ) {
        editMap(text, node, old, next, isFields(exact[key]) ? exact[key] : {}, eol, splices);
        continue;
      }
      const isBlockList = isSeq(node) && !node.flow;
      if (isBlockList && Array.isArray(old) && Array.isArray(next) && next.length) {
        editList(text, node, old, next, eol, splices);
        continue;
      }
      const entry = field(key, isBlockList);
      // The comment of a `>-` or `|` value is on its first line.
      const firstLine = isScalar(node) && node.type?.startsWith('BLOCK_') && node.range;
      const rest = firstLine
        ? (/^\S+(.*)/.exec(text.slice(firstLine[0]))?.[1] ?? '').trimEnd()
        : text.slice(valueEnd, lineEnd).trimEnd();
      const comment = rest.trimStart();
      let kept = entry;
      // A comment cannot follow a value of several lines, so it moves above the field.
      if (comment && entry.includes('\n')) kept = indent + comment + eol + entry;
      else if (comment) kept = entry + (rest === comment ? ' ' : '') + rest;
      splices.push({ start, end: lineEnd, text: kept + eol });
    }
  }
  const at = root ? text.length : last;
  for (const key of Object.keys(wanted)) {
    if (!Object.hasOwn(before, key)) splices.push({ start: at, end: at, text: field(key) + eol });
  }
}

/** Keeps the lines of the items that stay, with their comments. */
function editList(
  text: string,
  list: YAMLSeq,
  before: unknown[],
  wanted: unknown[],
  eol: string,
  splices: Splice[],
) {
  let lead = '';
  let used = 0;
  let last = 0;
  const lines = (items: unknown[]) =>
    items
      .map((item) => {
        const entry = serializeField('x', [item as FrontmatterValue], undefined, true);
        return (
          entry
            .split('\n')
            .slice(1)
            .map((line) => line && lead + line.slice(2))
            .join(eol) + eol
        );
      })
      .join('');
  for (const [i, node] of (list.items as (Node | null)[]).entries()) {
    if (!node?.range) throw new Error('unsupported item');
    const start = text.lastIndexOf('\n', node.range[0] - 1) + 1;
    const dash = /^([ \t]*)- +$/.exec(text.slice(start, node.range[0]));
    if (!dash) throw new Error('unsupported item position');
    lead = dash[1];
    last = endOfLine(text, node.range[1]);
    const at = wanted.findIndex((item, j) => j >= used && sameValue(item, before[i]));
    if (at === -1) {
      splices.push({ start, end: last, text: '' });
    } else {
      splices.push({ start, end: start, text: lines(wanted.slice(used, at)) });
      used = at + 1;
    }
  }
  splices.push({ start: last, end: last, text: lines(wanted.slice(used)) });
}

function endOfLine(text: string, at: number): number {
  if (text[at - 1] === '\n') return at;
  const next = text.indexOf('\n', at);
  return next === -1 ? text.length : next + 1;
}
