import type { DuplicateCopy, DuplicateSet } from '../api/types/resources';
import type { DiffOp } from '../components/skill-editor/DiffView';

/** Which copy of each duplicated skill to keep unless the user picks another. */
export type KeepRule = 'folder' | 'top' | 'newest';

export const setKey = (s: DuplicateSet) => `${s.repo}\0${s.subdir}`;

/** The copy rule keeps; the first copy, as the CLI suggests, when none fits. */
export function keptCopy(s: DuplicateSet, rule: KeepRule): DuplicateCopy {
  const [first] = s.copies;
  if (rule === 'folder') return s.copies.find((c) => c.folder) ?? first;
  if (rule === 'top') return s.copies.find((c) => !c.folder) ?? first;
  return s.copies.reduce((best, c) =>
    (c.installedAt ?? '') > (best.installedAt ?? '') ? c : best,
  );
}

/** The copy picked for s, if it is still one of its copies; a refetch can drop it. */
export const pickedCopy = (s: DuplicateSet, picked: Record<string, string>) =>
  s.copies.find((c) => c.relPath === picked[setKey(s)])?.relPath;

/**
 * The flat names to disable so each set keeps only its picked copy (relPath by set key),
 * or its first copy when none of its copies is picked.
 */
export function copiesToDisable(sets: DuplicateSet[], picked: Record<string, string>): string[] {
  return sets.flatMap((s) => {
    const keep = pickedCopy(s, picked) ?? s.copies[0].relPath;
    return s.copies.filter((c) => c.relPath !== keep).map((c) => c.flatName);
  });
}

/** Flat names of every copy in a set, for marking rows. */
export const duplicateNames = (sets: DuplicateSet[] | undefined) =>
  new Set((sets ?? []).flatMap((s) => s.copies.map((c) => c.flatName)));

export type DiffCell = { n: number; text: string } | null;
export interface DiffRow {
  left: DiffCell;
  right: DiffCell;
  changed: boolean;
}

/**
 * Lines of a and b side by side: equal lines share a row, and each run of
 * changes pairs its removed and added lines, padding the shorter side.
 * `changes` counts the runs.
 */
export function sideBySide(ops: DiffOp[]): { rows: DiffRow[]; changes: number } {
  const rows: DiffRow[] = [];
  let i = 0;
  let j = 0;
  let changes = 0;
  let dels: DiffCell[] = [];
  let ins: DiffCell[] = [];
  const flush = () => {
    if (!dels.length && !ins.length) return;
    changes++;
    for (let k = 0; k < Math.max(dels.length, ins.length); k++)
      rows.push({ left: dels[k] ?? null, right: ins[k] ?? null, changed: true });
    dels = [];
    ins = [];
  };
  for (const op of ops) {
    if (op.t === 'eq') {
      flush();
      rows.push({ left: { n: ++i, text: op.a }, right: { n: ++j, text: op.b }, changed: false });
    } else if (op.t === 'del') dels.push({ n: ++i, text: op.a });
    else ins.push({ n: ++j, text: op.b });
  }
  flush();
  return { rows, changes };
}

/** The repository as people name it: github.com/o/r becomes o/r. */
export const repoLabel = (repo: string) => repo.replace(/^[^/]*\.[^/]*\//, '');

/** The skill's name: the last part of its path in the repository. */
export const skillLabel = (s: DuplicateSet) =>
  s.subdir === '.' ? repoLabel(s.repo).split('/').pop()! : s.subdir.split('/').pop()!;
