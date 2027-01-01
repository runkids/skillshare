import { EXTRA_STATUS } from '../extras/extraStatus';
import { ApiError } from '../../api/client';
import type { InstructionsWarning } from '../../api/client';
import { plural } from '../../i18n';
import type { useT } from '../../i18n';
import type {
  InstructionLocation,
  InstructionsAssignment,
  InstructionsEntry,
  SharedCopyResult,
  SharedInstructionsFile,
  SharedInstructionsTarget,
} from '../../api/client';
import { fileName, shortenHome } from '../../lib/paths';
import { targetDisplay } from '../../lib/targetDisplay';
import { targetLabel } from '../mcp/mcpView';
import type { LineDecor } from '../CodeEditor';

/** Why a new shared file name would be refused, checked as the user types. Same rule as the server. */
export function sharedNameProblem(name: string, taken: string[]): 'invalid' | 'taken' | null {
  const n = name.trim();
  if (!n) return null;
  if (!/^[A-Za-z0-9][A-Za-z0-9_-]*$/.test(n)) return 'invalid';
  // Names are folder names; macOS and Windows ignore case.
  return takenName(n, taken) ? 'taken' : null;
}

/** The existing name that a new name collides with, ignoring case. */
export function takenName(name: string, taken: string[]): string | undefined {
  const n = name.trim().toLowerCase();
  return taken.find((x) => x.toLowerCase() === n);
}

/** Whether an extra is a shared AGENTS.md, shown on the AGENTS.md tab. Every other extra (folders and other single files) is on the first tab. */
export const isAgentsExtra = (extra: { file?: string }) => extra.file === 'AGENTS.md';

/** Whether name is an extra on the first tab (not a shared AGENTS.md), so a name clash should say so. */
export const isOtherExtra = (name: string, extras: { name: string; file?: string }[]) =>
  extras.some((e) => e.name === name && !isAgentsExtra(e));

/** A free name for a new shared file made from a target: the target's name, else <name>-2, <name>-3, … */
export function defaultShareName(target: string, taken: string[]): string {
  const base =
    sharedNameProblem(target, []) === 'invalid'
      ? target.replace(/[^A-Za-z0-9_-]+/g, '-').replace(/^[^A-Za-z0-9]+/, '') || 'shared'
      : target;
  let name = base;
  for (let n = 2; takenName(name, taken); n++) name = `${base}-${n}`;
  return name;
}

/** Why a target's instruction file path would be refused, checked as the user types. Same rule as the server. */
export function setupPathProblem(
  path: string,
  project: boolean,
): 'directory' | 'absolute' | 'relative' | null {
  const p = path.trim();
  if (!p) return null;
  if (p.endsWith('/') || p.endsWith('\\')) return 'directory';
  const rooted = p.startsWith('/') || /^[A-Za-z]:[\\/]/.test(p);
  if (project) return rooted || p.startsWith('~') ? 'absolute' : null;
  return rooted || p.startsWith('~/') ? null : 'relative';
}

/** A target's current file written as the location form takes it: ~/… in global mode, relative to projectRoot in a project. */
export function setupPathOf(path: string, project: boolean, projectRoot = ''): string {
  if (project) {
    const root = projectRoot.replace(/\\/g, '/');
    const absolute = path.replace(/\\/g, '/');
    return root && absolute.startsWith(`${root}/`) ? absolute.slice(root.length + 1) : path;
  }
  const short = shortenHome(path);
  return short.startsWith('~\\') ? `~/${short.slice(2).replace(/\\/g, '/')}` : short;
}

/** What saving a shared file did to its copies: targets updated, and problems to show, each named by target. */
export function saveCopiesSummary(copies: SharedCopyResult[]): {
  updated: string[];
  warnings: string[];
  errors: string[];
} {
  return {
    updated: copies.filter((c) => !c.error).map((c) => c.target),
    warnings: copies.flatMap((c) => (c.warnings ?? []).map((w) => `${c.target}: ${w}`)),
    errors: copies.filter((c) => c.error).map((c) => `${c.target}: ${c.error}`),
  };
}

/** The read-order entries shown as a chain: files the target reads in turn, without a rules folder that holds no files. */
export const readChain = (entries: InstructionsEntry[]) =>
  entries.filter((e) => e.kind !== 'unread' && !(e.kind === 'rules' && !e.count));

/** An @path line: tool-specific import syntax, as the server's ImportLines sees it. A space in the path is written as "\ ". */
export const isImportLine = (text: string) => /^\s*@(?:\\ |\S)+\s*$/.test(text);

/** The path an import line points at, with its escaped spaces restored. */
const importPath = (line: string) => line.trim().slice(1).replaceAll('\\ ', ' ');

/** 1-based first and last lines of the managed import block (markers included), as the server's ManagedImportLines sees it. */
export function managedBlock(lines: string[]): [number, number] | null {
  const begin = lines.findIndex((l) => l.trim() === '<!-- skillshare:instructions:begin -->');
  if (begin === -1) return null;
  const end = lines.findIndex(
    (l, i) => i > begin && l.trim() === '<!-- skillshare:instructions:end -->',
  );
  return end === -1 ? null : [begin + 1, end + 1];
}

/** The shared file an import line of the managed block points at: its folder under extras. */
export function sharedOfImport(
  line: string,
  names: string[],
  paths: Record<string, string> = {},
): string | undefined {
  const path = importPath(line);
  const parts = path.split(/[\\/]/);
  return (
    names.find((n) => paths[n] && leadsTo(path, paths[n])) ??
    names.find((n) => n === parts[parts.length - 2])
  );
}

/** Whether a path written into a file, in full or relative to it, is that of a shared file. */
function leadsTo(written: string, path: string): boolean {
  const [from, to] = [written, path].map((p) => p.replaceAll('\\', '/'));
  const full = /^(\/|[a-z]:)/i.test(from);
  return from === to || (!full && to.endsWith(`/${from.replace(/^(\.\.?\/)+/, '')}`));
}

/**
 * An instruction file split for preview: the managed import block becomes the
 * list of what it imports (shared file names where known), and HTML comments,
 * which Markdown would show as text, are dropped.
 */
export function previewParts(
  content: string,
  names: string[],
): { before: string; imports: string[]; after: string } {
  const strip = (s: string) => s.replace(/<!--[\s\S]*?-->/g, '');
  const lines = content.split('\n');
  const blk = managedBlock(lines);
  if (!blk) return { before: strip(content), imports: [], after: '' };
  const imports = lines
    .slice(blk[0], blk[1] - 1)
    .filter(isImportLine)
    .map((l) => sharedOfImport(l, names) ?? importPath(l));
  return {
    before: strip(lines.slice(0, blk[0] - 1).join('\n')),
    imports,
    after: strip(lines.slice(blk[1]).join('\n')),
  };
}

/**
 * Line styling for an instruction file: the managed import block and every
 * @import line are tinted; each @import line gets note(line, inBlock) at its end.
 */
export function importDecor(
  lines: string[],
  note: (line: string, inBlock: boolean) => string,
): LineDecor[] {
  const imports = new Set(importLines(lines.join('\n')));
  const blk = managedBlock(lines);
  return lines.map((line, i) => {
    const inBlock = blk !== null && i + 1 >= blk[0] && i + 1 <= blk[1];
    if (imports.has(i + 1)) return { block: true, note: note(line, inBlock) };
    return inBlock ? { block: true } : null;
  });
}

/** 1-based numbers of the @import lines outside code fences. */
export function importLines(content: string): number[] {
  const out: number[] = [];
  let fence = false;
  content.split('\n').forEach((line, i) => {
    if (line.trim().startsWith('```')) fence = !fence;
    else if (!fence && isImportLine(line)) out.push(i + 1);
  });
  return out;
}

/** "3", "3–4" or "3, 7–8": line numbers folded into ranges. */
export function lineRanges(lines: number[]): string {
  const parts: string[] = [];
  for (let i = 0; i < lines.length; i++) {
    let j = i;
    while (j + 1 < lines.length && lines[j + 1] === lines[j] + 1) j++;
    parts.push(j > i ? `${lines[i]}–${lines[j]}` : `${lines[i]}`);
    i = j;
  }
  return parts.join(', ');
}

export type DiffLine = { kind: 'add' | 'del' | 'same'; text: string };

/** A line diff (LCS) of two small files, for change previews. */
export function lineDiff(before: string, after: string): DiffLine[] {
  const a = before ? before.replace(/\n$/, '').split('\n') : [];
  const b = after ? after.replace(/\n$/, '').split('\n') : [];
  const lcs = Array.from({ length: a.length + 1 }, () => new Uint32Array(b.length + 1));
  for (let i = a.length - 1; i >= 0; i--) {
    for (let j = b.length - 1; j >= 0; j--) {
      lcs[i][j] = a[i] === b[j] ? lcs[i + 1][j + 1] + 1 : Math.max(lcs[i + 1][j], lcs[i][j + 1]);
    }
  }
  const out: DiffLine[] = [];
  let i = 0;
  let j = 0;
  while (i < a.length || j < b.length) {
    if (i < a.length && j < b.length && a[i] === b[j]) {
      out.push({ kind: 'same', text: a[i] });
      i++;
      j++;
    } else if (j < b.length && (i >= a.length || lcs[i][j + 1] >= lcs[i + 1][j])) {
      out.push({ kind: 'add', text: b[j++] });
    } else {
      out.push({ kind: 'del', text: a[i++] });
    }
  }
  return out;
}

/** lineDiff in Git's order: within each run of changed lines, removals come before additions. */
export function gitDiff(before: string, after: string): DiffLine[] {
  const lines: DiffLine[] = [];
  let run: DiffLine[] = [];
  for (const l of [...lineDiff(before, after), null]) {
    if (l && l.kind !== 'same') {
      run.push(l);
      continue;
    }
    lines.push(...run.filter((r) => r.kind === 'del'), ...run.filter((r) => r.kind === 'add'));
    run = [];
    if (l) lines.push(l);
  }
  return lines;
}

/** Tone of an assignment's status for .ss-st. */
export function statusTone(status: string): string {
  if (status === 'synced') return 'ok';
  if (status === 'no source') return 'bad';
  return 'warn';
}

/** A file's sync status in words, the same ones the Folders tab uses. */
/** Up to three targets by name, more as a count, so a long list stays one line. */
export const targetNames = (names: string[], t: ReturnType<typeof useT>) =>
  names.length > 3
    ? t(plural('instructions.shared.count', names.length), { count: names.length })
    : names.join(t('instructions.shared.listSep'));

export const statusLabel = (status: string, t: ReturnType<typeof useT>) =>
  EXTRA_STATUS[status] ? t(EXTRA_STATUS[status].labelKey) : status;

/** The status that most needs attention among a target's shared files. */
export function worstStatus(assigned: InstructionsAssignment[]): string | null {
  const order = ['no source', 'modified', 'drift', 'not synced', 'synced'];
  let worst: string | null = null;
  for (const a of assigned) {
    if (worst === null || order.indexOf(a.status) < order.indexOf(worst)) worst = a.status;
  }
  return worst;
}

export const formatSize = (bytes: number) =>
  bytes < 1024 ? `${bytes} B` : `${(bytes / 1024).toFixed(1)} KB`;

/** Shared files over the limit of a target that cuts its global file short. */
export function overLimit(
  target: SharedInstructionsTarget,
  files: SharedInstructionsFile[],
): SharedInstructionsFile[] {
  if (!target.max_chars) return [];
  return files.filter(
    (f) => f.chars > target.max_chars! && target.assigned.some((a) => a.name === f.name),
  );
}

/** Names of the shared files a target uses. */
export const usesOf = (target: SharedInstructionsTarget) => target.assigned.map((a) => a.name);

/** Targets connected to a shared file, leaving out ones that only read another target's file. */
export const connectedTo = (targets: SharedInstructionsTarget[], name: string) =>
  targets.filter((tg) => !tg.same_as && usesOf(tg).includes(name));

/** Every target that ends up reading the file, the ones that read a connected target's file included. */
export const readersOf = (targets: SharedInstructionsTarget[], name: string) => {
  const connected = new Set(connectedTo(targets, name).map((tg) => tg.name));
  return targets.filter((tg) => connected.has(tg.same_as || tg.name));
};

/** A mode that keeps a managed part of the target file (an @import line or a content block) rather than replacing the whole file; several can share one file. */
export const managedMode = (mode: string) =>
  mode === 'import' || mode === 'prepend' || mode === 'append';

/** Whether the target's file already holds a shared file in a managed part (an @import line or a block), so another one can join it. */
export const holdsManaged = (target: SharedInstructionsTarget) =>
  target.assigned.some((a) => managedMode(a.mode));

/** What a target should use after connecting it: a target holding managed files adds one more, a link or copy target holds one. */
export const connectExtras = (target: SharedInstructionsTarget, name: string) =>
  target.import || holdsManaged(target)
    ? [...usesOf(target).filter((n) => n !== name), name]
    : [name];

/** Whether a file holds more than the blocks skillshare writes for shared files. */
export const hasOwnContent = (content: string) =>
  content
    .replace(/<!-- skillshare:extra [\s\S]*?<!-- \/skillshare:extra -->/g, '')
    .replace(
      /<!-- skillshare:instructions:begin -->[\s\S]*?<!-- skillshare:instructions:end -->/g,
      '',
    )
    .trim() !== '';

export type ConnectStep = {
  target: string;
  extras: string[];
  note: 'import' | 'block' | 'link' | 'copy' | 'tooLong' | 'held';
  other?: string;
  max?: number;
};

/**
 * One step per target that would be connected to file, with what changes for it.
 * A target another shared file holds (its file links to or copies that file,
 * or it is assigned in link or copy mode) is skipped (held): connecting it
 * would change that file or silently take the target away from it.
 */
export function connectPlan(
  targets: SharedInstructionsTarget[],
  file: SharedInstructionsFile,
): ConnectStep[] {
  return targets
    .filter((tg) => !tg.same_as && !usesOf(tg).includes(file.name))
    .map((tg) => {
      const step: Omit<ConnectStep, 'note'> = {
        target: tg.name,
        extras: connectExtras(tg, file.name),
      };
      if (tg.linked_shared && tg.linked_shared !== file.name)
        return { ...step, note: 'held', other: tg.linked_shared };
      const holder = tg.assigned.find((a) => !managedMode(a.mode));
      if (holder) return { ...step, note: 'held', other: holder.name };
      if (tg.max_chars && file.chars > tg.max_chars)
        return { ...step, note: 'tooLong', max: tg.max_chars };
      const own = dropsLinks(tg.path) ? 'copy' : 'link';
      return { ...step, note: tg.import ? 'import' : holdsManaged(tg) ? 'block' : own };
    });
}

export type SharedMode = 'import' | 'prepend' | 'append' | 'symlink' | 'copy';
export type ModeOption = {
  mode: SharedMode;
  isDefault: boolean;
  blocked?: 'fileLinks';
};

/** Whether the tool reading this file ignores a link that leads outside the file's folder: Goose and its .goosehints. */
export const dropsLinks = (path: string) => fileName(path) === '.goosehints';

/** How a file gets the whole shared file: a link, or a copy when its tool ignores links or file links are unavailable. */
export const wholeFileMode = (path: string, fileLinks: boolean): 'symlink' | 'copy' =>
  fileLinks && !dropsLinks(path) ? 'symlink' : 'copy';

/** The mode a newly connected target gets, as the server picks it: import where the tool reads @import lines; a block when its file already holds a shared file in one; else a link, or a copy when the tool ignores links or file links are unavailable (Windows without Developer Mode). */
export const defaultMode = (target: SharedInstructionsTarget, fileLinks: boolean): SharedMode =>
  target.import
    ? 'import'
    : holdsManaged(target)
      ? 'prepend'
      : wholeFileMode(target.path, fileLinks);

/** The picker's value for an assignment's mode: a single file written with merge is linked, as symlink does. */
export const pickedMode = (mode: string) => (mode === 'merge' ? 'symlink' : mode);

export type RowHint =
  | { kind: 'sameAs'; name: string }
  | { kind: 'folderLink' }
  | { kind: 'directory' }
  | { kind: 'notSynced' | 'drift'; mode: string }
  | { kind: 'noSource' }
  | { kind: 'gooseLink' }
  | { kind: 'tooLong'; max: number }
  | { kind: 'usesOther'; name: string }
  | { kind: 'alsoUses'; names: string[] };

/** The one line under a target row that says what matters most about it for file. */
export function rowHint(
  target: SharedInstructionsTarget,
  file: SharedInstructionsFile,
): RowHint | null {
  if (target.same_as) return { kind: 'sameAs', name: target.same_as };
  const a = target.assigned.find((x) => x.name === file.name);
  if (a?.reason === 'folder_link') return { kind: 'folderLink' };
  if (a?.reason === 'directory') return { kind: 'directory' };
  if (a?.status === 'not synced' || a?.status === 'drift')
    return { kind: a.status === 'drift' ? 'drift' : 'notSynced', mode: a.mode };
  if (a?.status === 'no source') return { kind: 'noSource' };
  if (a && pickedMode(a.mode) === 'symlink' && dropsLinks(target.path))
    return { kind: 'gooseLink' };
  if (target.max_chars && file.chars > target.max_chars)
    return { kind: 'tooLong', max: target.max_chars };
  const others = usesOf(target).filter((n) => n !== file.name);
  if (!others.length) return null;
  // A managed part joins the others; a link or copy would take the other file's place.
  const joins = target.import || (a ? managedMode(a.mode) : holdsManaged(target));
  return joins ? { kind: 'alsoUses', names: others } : { kind: 'usesOther', name: others[0] };
}

/** A mode that writes the shared file into the target as a content block, so Collect and Reapply touch only that block. */
export const blockMode = (mode: string) => mode === 'prepend' || mode === 'append';

/** A managed block in a target file: the source it was written from and its 1-based line range, markers included. */
export interface ManagedBlock {
  src: string;
  start: number;
  end: number;
}

// ponytail: markers inside code fences are taken as real; the server's parser decides what counts, this only tints lines.
/** The managed blocks in a target file's content. */
export function managedBlocks(content: string): ManagedBlock[] {
  const out: ManagedBlock[] = [];
  let open: ManagedBlock | null = null;
  content.split('\n').forEach((raw, i) => {
    const line = raw.trim();
    const m = /^<!-- skillshare:extra src="([^"]+)" sha256=[0-9a-f]{16} -->$/.exec(line);
    if (m && !open) open = { src: m[1], start: i + 1, end: i + 1 };
    else if (line === '<!-- /skillshare:extra -->' && open) {
      out.push({ ...open, end: i + 1 });
      open = null;
    }
  });
  return out;
}

/** The shared file a block was written from: by its path where that is known, as it can be kept
 *  anywhere, else by the extras folder named in the block. */
export const blockOwner = (
  block: ManagedBlock,
  names: string[],
  paths: Record<string, string> = {},
) =>
  names.find((n) => paths[n] && leadsTo(block.src, paths[n])) ??
  names.find((n) => block.src.split('/').slice(0, -1).at(-1) === n) ??
  null;

/** What a file holds of a shared file's block, with the line ends the server reads it with; nothing
 *  without one. */
export function blockOf(content: string, name: string, path: string): string {
  const block = managedBlocks(content).find((b) => blockOwner(b, [name], { [name]: path }));
  return block
    ? content
        .split('\n')
        .slice(block.start, block.end - 1)
        .join('\n')
        .replaceAll('\r', '')
    : '';
}

/** Other locations a sync would fix: the file or its link is gone, or points elsewhere. */
export const staleLocations = (locations: InstructionLocation[]) =>
  locations.filter((l) => ['not synced', 'drift'].includes(l.status));

/** The modes a location can get: a folder has no tool deciding for it, so symlink is the default where file links work and the tool reading path follows them. */
export function locationModeOptions(fileLinks: boolean, path = ''): ModeOption[] {
  const def = wholeFileMode(path, fileLinks);
  return (['symlink', 'copy', 'import', 'prepend', 'append'] as const).map((mode) =>
    mode === 'symlink' && !fileLinks
      ? { mode, isDefault: false, blocked: 'fileLinks' as const }
      : { mode, isDefault: mode === def },
  );
}

/** The file a location writes: the folder as typed, then the custom name or the shared file's own. */
export function locationFile(folder: string, as: string, file: string): string {
  const dir = folder.trim().replace(/[\\/]+$/, '');
  const sep = dir.includes('\\') && !dir.includes('/') ? '\\' : '/';
  return `${dir}${sep}${as.trim() || file}`;
}

/** The file a project location writes, relative to the project root: ./docs/ai/AGENTS.md, or ./AGENTS.md for the root. */
export function projectLocationFile(folder: string, as: string, file: string): string {
  const dir = folder
    .trim()
    .replace(/\\/g, '/')
    .replace(/^(\.\/)+/, '')
    .replace(/\/+$/, '');
  const name = as.trim() || file;
  if (dir === '' || dir === '.') return `./${name}`;
  // A path the server will refuse (../x, /x, ~/x) is shown as typed, not as ./../x.
  return /^(\.\.|\/|~)/.test(dir) ? `${dir}/${name}` : `./${dir}/${name}`;
}

/** How a project's location row names its file: relative to the project root. */
export const locationLabel = (l: InstructionLocation) =>
  projectLocationFile(l.path, '', fileName(l.file));

/** A project's shared file named from the project root (.skillshare/extras/…), else by its full path. */
export function projectSourcePath(path: string): string {
  const i = path.search(/[\\/]\.skillshare[\\/]/);
  return i >= 0 ? path.slice(i + 1).replace(/\\/g, '/') : shortenHome(path);
}

export type LocationHint =
  | 'folderLink'
  | 'directory'
  | 'noSource'
  | 'notSynced'
  | 'drift'
  | 'driftImport'
  | 'gooseLink'
  | 'import';

/** The one line under a location row: a problem first, else what import leaves in the file. In a project, Goose follows a link that stays inside it, and sync warns about one that does not. */
export function locationHint(l: InstructionLocation, project = false): LocationHint | null {
  if (l.reason === 'folder_link') return 'folderLink';
  if (l.reason === 'directory') return 'directory';
  if (l.status === 'no source') return 'noSource';
  // modified: the row shows a note with collect and reapply instead.
  if (l.status === 'modified') return null;
  if (l.status === 'not synced') return 'notSynced';
  if (l.status === 'drift') return l.mode === 'import' ? 'driftImport' : 'drift';
  if (!project && pickedMode(l.mode) === 'symlink' && dropsLinks(l.file)) return 'gooseLink';
  return l.mode === 'import' ? 'import' : null;
}

/** Row hints that say something is wrong, or stands in the way, whether the target is on or off. */
const PROBLEMS: RowHint['kind'][] = [
  'folderLink',
  'directory',
  'noSource',
  'notSynced',
  'gooseLink',
  'tooLong',
];

export const isProblem = (hint: RowHint) => PROBLEMS.includes(hint.kind);

/** Something the keeper has to see in a target's row. */
function targetTrouble(target: SharedInstructionsTarget, file: SharedInstructionsFile) {
  const status = target.assigned.find((a) => a.name === file.name)?.status;
  const hint = rowHint(target, file);
  return status === 'modified' || status === 'drift' || (!!hint && isProblem(hint));
}

const locationTrouble = (l: InstructionLocation) =>
  l.status === 'modified' || ![null, 'import'].includes(locationHint(l));

/** One label over a shared file: a target with the ones that read its file too, or another location. */
export type Reader = {
  /** The target's name, or the location's path. */
  key: string;
  trouble: boolean;
} & (
  | { target: SharedInstructionsTarget; riders: SharedInstructionsTarget[]; location?: never }
  | { location: InstructionLocation; target?: never; riders?: never }
);

/** Targets that end up reading the same file as `target`. */
export const ridersOf = (targets: SharedInstructionsTarget[], target: SharedInstructionsTarget) =>
  targets.filter((tg) => tg.same_as === target.name);

/** Everything that reads a shared file, one label per file it is written to. */
export function readerLabels(
  targets: SharedInstructionsTarget[],
  file: SharedInstructionsFile,
): Reader[] {
  return [
    ...connectedTo(targets, file.name).map((target) => ({
      key: target.name,
      trouble: targetTrouble(target, file),
      target,
      riders: ridersOf(targets, target),
    })),
    ...(file.locations ?? []).map((location) => ({
      key: location.path,
      trouble: locationTrouble(location),
      location,
    })),
  ];
}

/** What targets that read one file are called together; `short` for a label, which has room for two. */
export function labelNames(
  targets: SharedInstructionsTarget[],
  t: ReturnType<typeof useT>,
  short = false,
) {
  // A tool that is not a target of its own goes by its product name.
  const names = targets.map((tg) => (tg.rider_of ? targetLabel(tg.name) : targetDisplay(tg.name)));
  return short && names.length > 2
    ? `${names[0]} +${names.length - 1}`
    : names.join(t('instructions.shared.listSep'));
}

export const readerNames = (r: Reader, t: ReturnType<typeof useT>, short = false) =>
  r.target ? labelNames([r.target, ...r.riders], t, short) : shortenHome(r.location.path);

/** How a label's file gets the shared one, and how that stands. */
export const readerUse = (r: Reader, name: string): Omit<InstructionsAssignment, 'name'> =>
  r.location ?? r.target.assigned.find((a) => a.name === name)!;

/** Whether a sync would put a label's file right. A folder in the way has to be dealt with first; its label says so. */
export function isBehind(r: Reader, name: string) {
  const { status, reason } = readerUse(r, name);
  return !reason && ['not synced', 'drift'].includes(status);
}

const locationRowHint = (l: InstructionLocation): RowHint | null => {
  const kind = locationHint(l);
  if (!kind || kind === 'import') return null;
  if (kind === 'driftImport') return { kind: 'drift', mode: l.mode };
  return kind === 'drift' || kind === 'notSynced' ? { kind, mode: l.mode } : { kind };
};

/** What is wrong with a label's file, and what else there is to say about it. */
export function readerHint(
  r: Reader,
  file: SharedInstructionsFile,
): { problem?: RowHint; note?: RowHint } {
  const hint = r.target ? rowHint(r.target, file) : locationRowHint(r.location);
  if (!hint) return {};
  return isProblem(hint) || hint.kind === 'drift' ? { problem: hint } : { note: hint };
}

/** What is wrong with a label's file in words, or nothing. */
export function readerProblem(
  r: Reader,
  file: SharedInstructionsFile,
  t: ReturnType<typeof useT>,
): string {
  const { problem } = readerHint(r, file);
  if (problem) return hintText(problem, file, t);
  const { mode, status } = readerUse(r, file.name);
  return status === 'modified' ? modifiedText(mode, file.name, t) : '';
}

/** What it means that a file, or only its block, was edited outside skillshare. */
export const modifiedText = (mode: string, name: string, t: ReturnType<typeof useT>) =>
  t(blockMode(mode) ? 'instructions.row.modifiedBlock' : 'instructions.row.modified', { name });

/** Targets that could read a shared file and do not yet, each with the ones that would come along. */
export const addableTargets = (targets: SharedInstructionsTarget[], name: string) =>
  targets
    .filter((tg) => !tg.same_as && !usesOf(tg).includes(name))
    .map((target) => ({ target, riders: ridersOf(targets, target) }));

/** What a target's hint says, in words. */
export function hintText(h: RowHint, file: SharedInstructionsFile, t: ReturnType<typeof useT>) {
  const name = file.name;
  switch (h.kind) {
    case 'sameAs':
      return t('instructions.hint.sameAs', { name: h.name });
    case 'folderLink':
      return t('instructions.hint.folderLink');
    case 'directory':
      return t('instructions.hint.directory');
    case 'notSynced':
      return t(
        h.mode === 'symlink' ? 'instructions.hint.missingLink' : 'instructions.hint.missingFile',
      );
    case 'noSource':
      return t('instructions.hint.noSource', { name });
    case 'gooseLink':
      return t('instructions.warning.goose_link');
    case 'tooLong':
      return t('instructions.shared.tooLong', {
        name,
        chars: file.chars.toLocaleString(),
        max: h.max.toLocaleString(),
      });
    case 'usesOther':
      return t('instructions.hint.usesOther', { name: h.name });
    case 'alsoUses':
      return t('instructions.hint.alsoUses', {
        names: h.names.join(t('instructions.shared.listSep')),
      });
    case 'drift':
      if (h.mode === 'import') return t('instructions.hint.driftImport');
      return pickedMode(h.mode) === 'symlink'
        ? t('instructions.hint.drift', { name })
        : t(blockMode(h.mode) ? 'instructions.row.driftBlock' : 'instructions.row.drift');
  }
}

const MEMORY_BLOCK =
  /^<!-- skillshare:memory scope=(?:global|project)(?: mode=(passive|active))? sha256=[0-9a-f]{16} -->\r?\n[\s\S]*?^<!-- \/skillshare:memory -->[^\n]*\n?/m;

/** Content around its memory guidance block, and how that block says to save notes (null without one). */
export function splitMemoryBlock(content: string): {
  before: string;
  after: string;
  mode: 'passive' | 'active' | null;
} {
  const found = MEMORY_BLOCK.exec(content);
  if (!found) return { before: content, after: '', mode: null };
  return {
    before: content.slice(0, found.index),
    after: content.slice(found.index + found[0].length),
    mode: found[1] === 'active' ? 'active' : 'passive',
  };
}

/** Line count of a file as an editor shows it: a trailing newline does not start a new line. */
export const lineCount = (content: string) =>
  content ? content.replace(/\n$/, '').split('\n').length : 0;

/** Translate backend messages while keeping unknown codes readable. */
export function instructionsWarningMessage(
  warning: InstructionsWarning,
  t: ReturnType<typeof useT>,
): string {
  const params = Object.fromEntries(
    Object.entries(warning.params).map(([key, value]) => [key, shortenHome(value)]),
  );
  return t(`instructions.warning.${warning.code}`, params, warning.message).replace(
    /\/(?:Users|home)\/[^/\s]+|[A-Z]:\\Users\\[^\\\s]+/gi,
    shortenHome,
  );
}

export function instructionsErrorMessage(error: unknown, t: ReturnType<typeof useT>): string {
  let message = (error as Error).message;
  if (error instanceof ApiError && error.code?.startsWith('instructions_')) {
    const params = Object.fromEntries(
      Object.entries(error.params ?? {}).map(([key, value]) => [
        key,
        typeof value === 'string' ? shortenHome(value) : String(value),
      ]),
    );
    message = t(`instructions.error.${error.code}`, params, message);
  }
  return message.replace(/\/(?:Users|home)\/[^/\s]+|[A-Z]:\\Users\\[^\\\s]+/gi, shortenHome);
}
