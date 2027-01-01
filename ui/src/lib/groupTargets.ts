import type { Project, Skill, SyncMatrixEntry } from '../api/client';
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
 * none, and a project's targets are one row of `groupProjects`, so both are left out. Disabled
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

/** One project's row: the same counts, for the one skills filter all its tools share. */
export interface GroupProject {
  /** The stored root, which names the project to the server. */
  root: string;
  name: string;
  on: number;
  total: number;
  open: number;
  /**
   * Why the switch cannot change it, as for a target. `off`: the project takes no skills.
   * `missing`: its folder is not there, so nothing says what it gets.
   */
  locked?: 'symlink' | 'targets' | 'off' | 'missing';
}

/**
 * The projects a group's switch lists, below the targets (#2199). A project gets a skill when any of
 * its tools does; a switch can send it there unless the skill's own targets field leaves out every
 * one of them. A project that takes no skills is listed too, locked, so it does not look forgotten.
 */
export function groupProjects(
  items: Skill[],
  matrix: SyncMatrixEntry[],
  projects: Project[],
): GroupProject[] {
  const names = new Set(items.filter((s) => !s.disabled).map((s) => s.flatName));
  const total = names.size;
  // Disabled skills sync nowhere: no row to switch, as for the targets.
  if (total === 0) return [];
  const byProject = new Map<string, SyncMatrixEntry[]>();
  for (const e of matrix) {
    const project = projectOf(e.target);
    if (!project || (e.kind ?? 'skill') !== 'skill' || !names.has(e.skill)) continue;
    const list = byProject.get(project);
    if (list) list.push(e);
    else byProject.set(project, [e]);
  }
  const skillsOf = (entries: SyncMatrixEntry[]) => new Set(entries.map((e) => e.skill)).size;
  return projects
    .flatMap(({ root, name, skills, missing }): GroupProject | [] => {
      const row = { root, name, on: 0, total, open: 0 };
      if (!skills) return { ...row, locked: 'off' };
      if (missing) return { ...row, locked: 'missing' };
      const entries = byProject.get(name);
      // No tool to send skills to.
      if (!entries) return [];
      const on = skillsOf(entries.filter(receivesSkill));
      // Symlink mode gets them all; `enabled: false` gets none, though the settings are there.
      if (entries.every((e) => e.status === 'na'))
        return on > 0 ? { ...row, on, open: on, locked: 'symlink' } : { ...row, locked: 'off' };
      const open = skillsOf(entries.filter((e) => e.status !== 'skill_target_mismatch'));
      return open === 0 ? { ...row, locked: 'targets' } : { ...row, on, open };
    })
    .sort((a, b) => a.name.localeCompare(b.name) || a.root.localeCompare(b.root));
}

/** A switch is on when every skill it can send there gets it. */
export const switchedOn = (r: { on: number; open: number }) => r.open > 0 && r.on === r.open;

/**
 * The skills whose own targets field keeps them out of a listed target, or of every tool of a
 * project: the locked and partly limited rows come from them.
 */
export function limitedSkills(items: Skill[], matrix: SyncMatrixEntry[]): Skill[] {
  const limited = new Set<string>();
  // Per project and skill, whether each tool seen so far is closed to it.
  const closed = new Map<string, { skill: string; all: boolean }>();
  for (const e of matrix) {
    if ((e.kind ?? 'skill') !== 'skill') continue;
    const mismatch = e.status === 'skill_target_mismatch';
    const project = projectOf(e.target);
    if (!project) {
      if (mismatch) limited.add(e.skill);
      continue;
    }
    const key = `${project}@${e.skill}`;
    closed.set(key, { skill: e.skill, all: mismatch && (closed.get(key)?.all ?? true) });
  }
  for (const { skill, all } of closed.values()) if (all) limited.add(skill);
  // A plugin's skill is left out: its SKILL.md is the plugin's, which the server refuses to rewrite.
  return items.filter((s) => limited.has(s.flatName) && !s.bundle);
}
