import type {
  InstructionsAssignment,
  SharedInstructionsFile,
  SharedInstructionsTarget,
} from '../../api/client';
import { fileName } from '../../lib/paths';
import type { Reader, SharedMode } from './instructionsView';
import {
  addableTargets,
  blockOwner,
  connectExtras,
  defaultMode,
  dropsLinks,
  isImportLine,
  managedBlock,
  managedBlocks,
  managedMode,
  pickedMode,
  readerLabels,
  readerUse,
  sharedOfImport,
  usesOf,
  wholeFileMode,
} from './instructionsView';

/** One file a shared one can go in: a target with the ones that read its file too, or a folder.
 *  `use` says how it gets the shared file now; one that does not read it has none. */
export type PickRow = Reader & { use?: Omit<InstructionsAssignment, 'name'> };

/** Every target, and every folder the file was put in. */
export function pickRows(
  targets: SharedInstructionsTarget[],
  file: SharedInstructionsFile,
): PickRow[] {
  return [
    ...readerLabels(targets, file).map((r) => ({ ...r, use: readerUse(r, file.name) })),
    ...addableTargets(targets, file.name).map((r) => ({
      ...r,
      key: r.target.name,
      trouble: false,
    })),
  ];
}

/** The order the list opens with: what does not read the file, what has a problem, the rest, then the folders. */
export function pickOrder(rows: PickRow[]): string[] {
  const rank = (r: PickRow) => (r.location ? 3 : !r.use ? 0 : r.trouble ? 1 : 2);
  return rows
    .map((r, i) => ({ key: r.key, rank: rank(r), i }))
    .sort((a, b) => a.rank - b.rank || a.i - b.i)
    .map((r) => r.key);
}

/** What was changed in the list and is not applied yet, by row. What is not in it is as it is now. */
export type Draft = Record<string, { on?: boolean; mode?: SharedMode }>;

export const rowOn = (row: PickRow, draft: Draft) => draft[row.key]?.on ?? !!row.use;

/** Ticks a row or takes its tick away. Back to where it was, it is not a change any more. */
export function toggleRow(row: PickRow, draft: Draft): Draft {
  const on = rowOn(row, draft);
  const rest = { ...draft };
  delete rest[row.key];
  return on === !!row.use ? { ...rest, [row.key]: { on: !on } } : rest;
}

/** Every target ticked, or none. Folders stay as they are: one that was taken off has to be added again. */
export const toggleAll = (rows: PickRow[], draft: Draft, on: boolean): Draft =>
  rows.reduce(
    (next, row) => (row.location || rowOn(row, next) === on ? next : toggleRow(row, next)),
    draft,
  );

/** A target with a file that no shared one is in yet: what the file holds is kept unless another place is picked. */
export const isFresh = (row: PickRow) =>
  !!row.target?.exists && !row.target.assigned.length && !row.target.linked_shared;

/** How a fresh target gets the shared file and keeps its own content. */
export const keepMode = (target: SharedInstructionsTarget): SharedMode =>
  target.import ? 'import' : 'prepend';

/** Whether all of the target's file is a shared one, by its mode or by a link made by hand. Another
 *  can only take its place then, also where the target follows @import. */
const holdsWhole = (target: SharedInstructionsTarget) =>
  !!target.linked_shared || target.assigned.some((a) => !managedMode(a.mode));

/** The shared files a target has once this one comes to it. */
const extrasWith = (target: SharedInstructionsTarget, name: string) =>
  holdsWhole(target) ? [name] : connectExtras(target, name);

/** How a row gets the shared file while it is ticked. `own`: its file holds something of its own. */
export function rowMode(row: PickRow, draft: Draft, fileLinks: boolean, own: boolean): SharedMode {
  const asked = draft[row.key]?.mode;
  if (asked) return asked;
  if (row.use) return pickedMode(row.use.mode) as SharedMode;
  const target = row.target!;
  if (holdsWhole(target)) return wholeFileMode(target.path, fileLinks);
  return isFresh(row) && own ? keepMode(target) : defaultMode(target, fileLinks);
}

/** One write that makes a row what its draft says. */
export type RowChange =
  | { kind: 'assign'; target: string; extras: string[]; mode?: SharedMode }
  | { kind: 'mode'; on: { target: string } | { path: string }; mode: SharedMode }
  /** A folder is in the way of the target's file, which the server cannot preview. */
  | { kind: 'restore'; target: string }
  | { kind: 'remove'; path: string };

export function rowChange(
  row: PickRow,
  name: string,
  draft: Draft,
  mode: SharedMode,
): RowChange | null {
  const on = rowOn(row, draft);
  const { target, location, use } = row;
  if (!use)
    return on
      ? { kind: 'assign', target: target!.name, extras: extrasWith(target!, name), mode }
      : null;
  if (on)
    return mode === pickedMode(use.mode)
      ? null
      : { kind: 'mode', on: target ? { target: target.name } : { path: location.path }, mode };
  if (location) return { kind: 'remove', path: location.path };
  if (use.reason) return { kind: 'restore', target: target.name };
  return {
    kind: 'assign',
    target: target.name,
    extras: usesOf(target).filter((n) => n !== name),
  };
}

/** The shared file a target stops reading when this one takes its place, also one it was linked to by hand. */
export const leaves = (row: PickRow, name: string): string | undefined =>
  !row.use && row.target && holdsWhole(row.target)
    ? usesOf(row.target).find((n) => n !== name) ||
      (row.target.linked_shared !== name && row.target.linked_shared) ||
      undefined
    : undefined;

/** Other shared files that stay in the same file. Only a mode that writes a part of it leaves them there. */
export const joins = (row: PickRow, name: string): string[] =>
  row.target && extrasWith(row.target, name).length > 1
    ? usesOf(row.target).filter((n) => n !== name)
    : [];

/** Where the shared content is in the file: over what it holds, under it, or in its place. */
export type Way = 'top' | 'end' | 'only';
export const WAYS: Way[] = ['top', 'end', 'only'];

export const wayOf = (mode: string): Way =>
  mode === 'append' ? 'end' : managedMode(mode) ? 'top' : 'only';

/** The modes behind each way, the recommended one first. One that is in use is never left out. */
export function wayModes(
  row: PickRow,
  name: string,
  fileLinks: boolean,
): Record<Way, SharedMode[]> {
  const path = row.target ? row.target.path : row.location.file;
  const now = row.use && pickedMode(row.use.mode);
  // Nothing says whether the tool that reads a folder's file follows @import; Claude Code does.
  const imports = row.target ? row.target.import : fileName(path) === 'CLAUDE.md';
  const offered = row.target ? row.target.import || now === 'import' : true;
  const whole: SharedMode[] =
    wholeFileMode(path, fileLinks) === 'symlink'
      ? ['symlink', 'copy']
      : now === 'symlink' && dropsLinks(path)
        ? ['copy', 'symlink']
        : ['copy'];
  return {
    top: imports ? ['import', 'prepend'] : offered ? ['prepend', 'import'] : ['prepend'],
    end: ['append'],
    only: joins(row, name).length ? [] : whole,
  };
}

/** The modes behind each way for a folder's file that is not there yet. Nothing says which tool will
 *  read it, so a link is offered for a file name whose tool ignores links too, just not first. */
export function newFileModes(path: string, fileLinks: boolean): Record<Way, SharedMode[]> {
  const whole: SharedMode[] = dropsLinks(path) ? ['copy', 'symlink'] : ['symlink', 'copy'];
  return {
    top: fileName(path) === 'CLAUDE.md' ? ['import', 'prepend'] : ['prepend', 'import'],
    end: ['append'],
    only: fileLinks ? whole : ['copy'],
  };
}

/** One stretch of an instruction file: a shared file's content, or what the file holds of its own. */
export type FilePart = { shared?: string; text: string };

const clean = (text: string) => text.replace(/<!--[\s\S]*?-->/g, '').trim();

/** An instruction file split by whose content is where, in its own order.
 *  `texts` holds the shared files an @import line can stand for, `paths` where they are if known. */
export function fileParts(
  content: string,
  texts: Record<string, string>,
  paths: Record<string, string> = {},
): FilePart[] {
  const lines = content.split('\n');
  const names = Object.keys(texts);
  const found = managedBlocks(content).map((b) => ({
    start: b.start,
    end: b.end,
    parts: [
      {
        shared: blockOwner(b, names, paths) ?? b.src.split('/').at(-2) ?? '',
        text: clean(lines.slice(b.start, b.end - 1).join('\n')),
      },
    ] as FilePart[],
  }));
  const imports = managedBlock(lines);
  if (imports)
    found.push({
      start: imports[0],
      end: imports[1],
      parts: lines
        .slice(imports[0], imports[1] - 1)
        .filter(isImportLine)
        .map((line) => {
          const shared = sharedOfImport(line, names, paths);
          return shared ? { shared, text: clean(texts[shared]) } : { text: line.trim() };
        }),
    });
  found.sort((a, b) => a.start - b.start);
  const parts: FilePart[] = [];
  const own = (from: number, to: number) => {
    const text = clean(lines.slice(from, to).join('\n'));
    if (text) parts.push({ text });
  };
  let at = 0;
  for (const b of found) {
    own(at, b.start - 1);
    parts.push(...b.parts);
    at = b.end;
  }
  own(at, lines.length);
  return parts;
}
