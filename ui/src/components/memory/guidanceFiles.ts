import type {
  MemoryGuidancePlan,
  MemoryGuidanceRequest,
  MemoryGuidanceTarget,
  MemoryUpdateMode,
} from '../../api/memory';

/** An instruction file and the targets that read it. They share one block, so they change together. */
export interface GuidanceFile {
  key: string;
  file: string;
  targets: string[];
  /** Only tools that are not targets read it; they were found through this skills folder. */
  riderPath?: string;
  state: MemoryGuidanceTarget['state'];
  detail: string;
  mode?: MemoryUpdateMode;
  /** Every file its targets read guidance from, when there are several. */
  blocks: NonNullable<MemoryGuidanceTarget['blocks']>;
}

export function guidanceFiles(targets: MemoryGuidanceTarget[]): GuidanceFile[] {
  const files = new Map<string, GuidanceFile>();
  for (const target of targets) {
    const { rider_path, state, file = '', detail = '', mode, blocks = [] } = target;
    const key = [file || target.name, state, detail, mode ?? ''].join('\0');
    const known = files.get(key);
    if (known) {
      known.targets.push(target.name);
      known.riderPath &&= rider_path;
      known.blocks.push(...blocks.filter((b) => !known.blocks.some((k) => k.file === b.file)));
    } else
      files.set(key, {
        key,
        file,
        targets: [target.name],
        riderPath: rider_path,
        state,
        detail,
        mode,
        blocks: [...blocks],
      });
  }
  return [...files.values()];
}

/** Reads guidance that says to ask first and guidance that says not to. One way for all settles it. */
export const isMixed = (file: Pick<MemoryGuidanceTarget, 'state' | 'detail'>) =>
  file.state === 'broken' && file.detail === 'mixed_modes';

/** Can be connected, switched or disconnected here. The rest needs something else done first. */
export const canChange = (file: GuidanceFile) =>
  (file.state !== 'broken' || isMixed(file)) && file.file !== '';

/** A tool that is not a target and has no guidance that is known of: nobody asked for it, so nothing is missing. */
export const isOptional = ({
  rider_path,
  state,
  detail = '',
  blocks = [],
}: Pick<MemoryGuidanceTarget, 'rider_path' | 'state' | 'detail' | 'blocks'>) =>
  !!rider_path &&
  (state === 'unconfigured' ||
    (blocks.length === 0 && ['unreadable', 'unsupported'].includes(detail)));

/** Names a file among the ones that can be changed. A mixed one can be another row's file too. */
export const fileId = (file: GuidanceFile) => (isMixed(file) ? file.key : file.file);

/** The way a mixed file settles on by itself: what the most targets are told already. */
export function settledWay(mixed: GuidanceFile, files: GuidanceFile[]): MemoryUpdateMode {
  const readers = (path: string) =>
    files.reduce((sum, { file, targets }) => sum + (file === path ? targets.length : 0), 0);
  return mixed.blocks.reduce((best, block) =>
    readers(block.file) > readers(best.file) ? block : best,
  ).mode;
}

/** Its copy or link of a shared file is behind, so a sync is what it needs. */
export const needsFileSync = (file: Pick<MemoryGuidanceTarget, 'state' | 'detail'>) =>
  file.state === 'broken' && file.detail === 'not_synced';

export type GuidanceStep = 'add' | 'update' | 'mode' | 'settle' | 'remove' | null;

export interface GuidanceChange {
  file: GuidanceFile;
  step: GuidanceStep;
  /** How the file says to save notes once it is changed. */
  way: MemoryUpdateMode;
}

/** What a file's checkbox and Remove button come to. A connected file keeps its own way of saving
 *  until one is `chosen`. */
export function guidanceChange(
  file: GuidanceFile,
  chosen: MemoryUpdateMode | null,
  picked: boolean,
  removing: boolean,
): GuidanceChange {
  const now = file.mode ?? 'passive';
  const connected = file.state === 'configured' || file.state === 'outdated';
  const way = chosen ?? now;
  const step = () => {
    if (removing && connected) return 'remove';
    if (!picked) return null;
    if (isMixed(file)) return 'settle';
    if (!connected) return 'add';
    if (now !== way) return 'mode';
    return file.state === 'outdated' ? 'update' : null;
  };
  return { file, step: step(), way };
}

export function guidanceRequest(changes: GuidanceChange[]): MemoryGuidanceRequest {
  const writes = changes.filter(({ step }) => step !== null && step !== 'remove');
  return {
    targets: writes.flatMap(({ file }) => file.targets),
    modes: Object.fromEntries(
      writes.flatMap(({ file, way }) => file.targets.map((name) => [name, way])),
    ),
    remove: changes.filter(({ step }) => step === 'remove').flatMap(({ file }) => file.targets),
  };
}

type PlanWarnings = MemoryGuidancePlan['warnings'];

/** Targets that reach a file about to change another way, such as an import. They read the guidance too. */
export const alsoRead = ({ file, step, way }: GuidanceChange, warnings: PlanWarnings) => {
  if (step === null) return [];
  // A new way reaches every file that says otherwise.
  const switched = step === 'settle' || step === 'mode';
  const paths =
    switched && file.blocks.length > 0
      ? file.blocks.filter(({ mode }) => mode !== way).map((block) => block.file)
      : [file.file];
  const names = warnings.flatMap((w) =>
    w.code === 'also_read_by' && paths.includes(w.path) ? (w.targets ?? []) : [],
  );
  return [...new Set(names)].filter((name) => !file.targets.includes(name));
};

/** Every target that reads something else once the changes are written, each once. */
export const affectedTargets = (changes: GuidanceChange[], warnings: PlanWarnings) => [
  ...new Set([
    ...changes.flatMap(({ file }) => file.targets),
    ...changes.flatMap((change) => alsoRead(change, warnings)),
  ]),
];

/** Files the page shows in one row. */
export interface GuidanceRow extends GuidanceFile {
  files: number;
}

export interface GuidanceSummary {
  /** Targets that find the notes through their guidance, an older version included. */
  reading: string[];
  total: number;
  /** Files whose guidance is behind or broken. One that was never connected may be meant that way. */
  attention: number;
  /** What there is something to do about, the most pressing first. */
  open: GuidanceRow[];
  /** The rest, one row per way of saving. */
  configured: GuidanceRow[];
}

const OPEN_ORDER = ['broken', 'outdated', 'unconfigured'];

/** Files in one state share a row, however many there are. A file with a problem keeps its own row,
 *  as each is dealt with in its own place. */
function guidanceRows(files: GuidanceFile[]): GuidanceRow[] {
  const rows = new Map<string, GuidanceRow>();
  for (const file of files) {
    const key =
      file.state === 'broken'
        ? file.key
        : [file.state, file.detail, file.state === 'configured' ? file.mode : ''].join('\0');
    const row = rows.get(key);
    if (row) {
      row.targets = [...row.targets, ...file.targets];
      row.files += 1;
    } else rows.set(key, { ...file, key, files: 1 });
  }
  return [...rows.values()];
}

/** What the Memory tab says about its targets: one line, and the rows that need a hand. */
export function guidanceSummary(targets: MemoryGuidanceTarget[]): GuidanceSummary {
  const shown = targets.filter((target) => !isOptional(target));
  const files = guidanceFiles(shown);
  const rows = guidanceRows(files);
  return {
    reading: shown
      .filter(({ state }) => state === 'configured' || state === 'outdated')
      .map(({ name }) => name),
    total: shown.length,
    attention: files.filter(({ state }) => state === 'outdated' || state === 'broken').length,
    open: rows
      .filter(({ state }) => state !== 'configured')
      .sort((a, b) => OPEN_ORDER.indexOf(a.state) - OPEN_ORDER.indexOf(b.state)),
    configured: rows.filter(({ state }) => state === 'configured'),
  };
}
