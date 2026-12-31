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
  state: MemoryGuidanceTarget['state'];
  detail: string;
  mode?: MemoryUpdateMode;
}

export function guidanceFiles(targets: MemoryGuidanceTarget[]): GuidanceFile[] {
  const files = new Map<string, GuidanceFile>();
  for (const target of targets) {
    const { state, file = '', detail = '', mode } = target;
    const key = [file || target.name, state, detail, mode ?? ''].join('\0');
    const known = files.get(key);
    if (known) known.targets.push(target.name);
    else files.set(key, { key, file, targets: [target.name], state, detail, mode });
  }
  return [...files.values()];
}

/** Can be connected, switched or disconnected here. The rest needs something else done first. */
export const canChange = (file: GuidanceFile) => file.state !== 'broken' && file.file !== '';

/** Its copy or link of a shared file is behind, so a sync is what it needs. */
export const needsFileSync = (file: Pick<MemoryGuidanceTarget, 'state' | 'detail'>) =>
  file.state === 'broken' && file.detail === 'not_synced';

export type GuidanceStep = 'add' | 'update' | 'mode' | 'remove' | null;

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
export const alsoRead = ({ file, step }: GuidanceChange, warnings: PlanWarnings) =>
  step === null
    ? []
    : warnings.flatMap((w) =>
        w.code === 'also_read_by' && w.path === file.file ? (w.targets ?? []) : [],
      );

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
  const files = guidanceFiles(targets);
  const rows = guidanceRows(files);
  return {
    reading: targets
      .filter(({ state }) => state === 'configured' || state === 'outdated')
      .map(({ name }) => name),
    total: targets.length,
    attention: files.filter(({ state }) => state === 'outdated' || state === 'broken').length,
    open: rows
      .filter(({ state }) => state !== 'configured')
      .sort((a, b) => OPEN_ORDER.indexOf(a.state) - OPEN_ORDER.indexOf(b.state)),
    configured: rows.filter(({ state }) => state === 'configured'),
  };
}
