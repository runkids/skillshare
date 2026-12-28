import type { Extra, ExtraTarget } from '../../api/client';
import { joinFile } from '../../lib/paths';

/** The name every extras call takes for a project's extra. */
export const fullExtraName = (project: string, name: string) => `${project}@${name}`;

/** An extra's own name: a project extra is listed as <project>@<extra>. */
export const bareExtraName = (extra: Pick<Extra, 'name' | 'project'>) =>
  extra.project && extra.name.startsWith(`${extra.project}@`)
    ? extra.name.slice(extra.project.length + 1)
    : extra.name;

/** Where a project extra's source files live: <extras source>/projects/<project>/<name>/, or the folder alone for a single file. */
export const projectSourceHint = (sharedDir: string, project: string, name?: string) =>
  joinFile(joinFile(joinFile(sharedDir, 'projects'), project), name ?? '');

/** A target path typed for a project: true when it is absolute or climbs out of the project folder. `.` is the folder itself. */
export function leavesProject(path: string): boolean {
  const p = path.trim();
  if (/^([\\/]|~|[A-Za-z]:)/.test(p)) return true;
  let depth = 0;
  for (const part of p.split(/[\\/]/)) {
    if (part === '' || part === '.') continue;
    if (part === '..') {
      if (--depth < 0) return true;
    } else depth++;
  }
  return false;
}

/** A path inside the project as the API takes it: `/` separators, no `.` or `x/..` steps, `.` for the folder, empty for nothing typed. */
export function cleanRelPath(path: string): string {
  const p = path.trim();
  if (p === '') return '';
  const out: string[] = [];
  for (const part of p.split(/[\\/]/)) {
    if (part === '' || part === '.') continue;
    if (part === '..') out.pop();
    else out.push(part);
  }
  return out.join('/') || '.';
}

/** A project target's path from the project folder. Older servers send none, so the listed path stands in. */
export const relPathOf = (target: Pick<ExtraTarget, 'path' | 'rel_path'>) =>
  target.rel_path ?? target.path;

/** What the project's folder name stands in front of: `.` is the folder itself. */
export const underProject = (rel: string) => (rel === '.' ? '' : rel);

/** Where a project's target writes, as the dialogs name it: <project>/<path>, with the file name for a single-file extra. */
export const projectDest = (project: string, rel: string, file?: string) =>
  `${project}/${[underProject(rel), file].filter(Boolean).join('/')}`;

export type GroupAction = 'map' | 'sync' | 'force' | 'edit' | 'remove' | 'editInProject';

/**
 * The actions in an extra's group menu. A project's extra is edited on its project's page,
 * so the Extras page offers a link there instead of edit and remove. Its relation map is there too.
 */
export function groupActions(extra: Pick<Extra, 'project'>, onProjectPage: boolean): GroupAction[] {
  if (extra.project && !onProjectPage) return ['sync', 'force', 'editInProject'];
  return ['map', 'sync', 'force', 'edit', 'remove'];
}
