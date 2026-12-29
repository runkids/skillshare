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

// Past this many files the ones in the same state share a row.
const MAX_ROWS = 6;

/** The page's rows: one per file, or one per state when there are many. A file with a problem keeps
 *  its own row, as each is dealt with in its own place. */
export function guidanceRows(files: GuidanceFile[]): (GuidanceFile & { files: number })[] {
  if (files.length <= MAX_ROWS) return files.map((file) => ({ ...file, files: 1 }));
  const rows = new Map<string, GuidanceFile & { files: number }>();
  for (const file of files) {
    const key =
      file.state === 'broken' ? file.key : [file.state, file.detail, file.mode ?? ''].join('\0');
    const row = rows.get(key);
    if (row) {
      row.targets = [...row.targets, ...file.targets];
      row.files += 1;
    } else rows.set(key, { ...file, key, files: 1 });
  }
  return [...rows.values()];
}
