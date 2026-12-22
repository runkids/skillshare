import type { Skill, SyncMatrixEntry } from '../api/client';
import { receivesSkill } from '../components/sync/syncView';
import { projectOf } from './resourceGrouping';

/** How many of a group's skills one target gets. */
export interface GroupTarget {
  target: string;
  /** The skills it gets. */
  on: number;
  /** The skills it could list: every enabled one, as the row logos show them. */
  total: number;
  /** Those a switch can send there: the others' own targets field leaves it out. */
  open: number;
  /**
   * Why the switch cannot change it. `symlink`: the target links the whole source, so it gets every
   * skill and no filter applies. `targets`: each skill's own targets field keeps it out.
   */
  locked?: 'symlink' | 'targets';
}

/**
 * The targets a group's switch lists, with how many of its skills each gets: the targets the rows
 * show. A symlink-mode target gets them all and cannot be switched; a target with skills off gets
 * none, and a project's target belongs to that project's config, so both are left out. Disabled
 * skills have no matrix rows, so `total` counts the enabled ones. A skill whose targets field leaves
 * the target out counts in `total` but not in `open`, as no switch can send it there: the switch on
 * a skill's page is locked for it too. Sorted by name alone, so a row stays put when it is switched.
 */
export function groupTargets(items: Skill[], matrix: SyncMatrixEntry[]): GroupTarget[] {
  const names = new Set(items.map((s) => s.flatName));
  const byTarget = new Map<string, SyncMatrixEntry[]>();
  for (const e of matrix) {
    if ((e.kind ?? 'skill') !== 'skill' || !names.has(e.skill) || projectOf(e.target)) continue;
    const list = byTarget.get(e.target);
    if (list) list.push(e);
    else byTarget.set(e.target, [e]);
  }
  const rows: GroupTarget[] = [];
  for (const [target, entries] of byTarget) {
    const on = entries.filter(receivesSkill).length;
    if (entries.every((e) => e.status === 'na')) {
      if (on === entries.length) rows.push({ target, on, total: on, open: on, locked: 'symlink' });
      continue;
    }
    const open = entries.filter((e) => e.status !== 'skill_target_mismatch').length;
    if (open === 0) rows.push({ target, on: 0, total: entries.length, open, locked: 'targets' });
    else rows.push({ target, on, total: entries.length, open });
  }
  return rows.sort((a, b) => a.target.localeCompare(b.target));
}

/** A target's switch is on when every skill a switch can send there gets it. */
export const switchedOn = (r: GroupTarget) => r.open > 0 && r.on === r.open;

/**
 * The skills whose own targets field keeps them out of a listed target: the locked and partly
 * limited rows come from them. A project's targets are not listed, so a limit only they meet is not.
 */
export function limitedSkills(items: Skill[], matrix: SyncMatrixEntry[]): Skill[] {
  const limited = new Set(
    matrix
      .filter(
        (e) =>
          (e.kind ?? 'skill') === 'skill' &&
          e.status === 'skill_target_mismatch' &&
          !projectOf(e.target),
      )
      .map((e) => e.skill),
  );
  // A plugin's skill is left out: its SKILL.md is the plugin's, which the server refuses to rewrite.
  return items.filter((s) => limited.has(s.flatName) && !s.bundle);
}
