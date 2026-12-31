import type { DoctorCheck } from '../api/client';

type Status = DoctorCheck['status'];

/** All the checks doctor reported under one name, shown as one entry. */
export interface DoctorGroup {
  name: string;
  /** The most urgent status among its checks. */
  status: Status;
  checks: DoctorCheck[];
}

// Problems first; a check still running outranks a settled pass, since its result may be a problem.
const URGENCY: Record<Status, number> = { error: 0, warning: 1, pending: 2, info: 3, pass: 4 };

/**
 * Doctor reports some checks once per finding (one bundled reference per broken link), so
 * one check name can arrive many times. Groups keep the order their first check arrived in.
 * A filter keeps only the checks it matches, so a name with an error and warnings shows under both.
 */
export function groupDoctorChecks(
  checks: DoctorCheck[],
  filter: DoctorFilter = 'all',
): DoctorGroup[] {
  const groups = new Map<string, DoctorGroup>();
  for (const check of checks) {
    if (!matchesDoctorFilter(check.status, filter)) continue;
    const group = groups.get(check.name);
    if (!group) {
      groups.set(check.name, { name: check.name, status: check.status, checks: [check] });
      continue;
    }
    group.checks.push(check);
    if (URGENCY[check.status] < URGENCY[group.status]) group.status = check.status;
  }
  return [...groups.values()];
}

/** Errors and warnings in a group; a check can pass for some targets and fail for others. */
export function problemCount(group: DoctorGroup): number {
  return group.checks.filter((c) => c.status === 'error' || c.status === 'warning').length;
}

export type DoctorFilter = 'all' | 'error' | 'warning' | 'pass';

/** A check still running shows under every filter: its result may belong to any. */
export function matchesDoctorFilter(status: Status, filter: DoctorFilter): boolean {
  if (filter === 'all' || status === 'pending') return true;
  if (filter === 'pass') return status === 'pass' || status === 'info';
  return status === filter;
}

export const DOCTOR_CATEGORIES = [
  'setup',
  'skills',
  'targets',
  'extensions',
  'maintenance',
  'other',
] as const;
export type DoctorCategory = (typeof DOCTOR_CATEGORIES)[number];

const CATEGORY: Record<string, DoctorCategory> = {
  source: 'setup',
  agents_source: 'setup',
  agents_source_links: 'setup',
  project_agents: 'setup',
  hermes_project_skills: 'targets',
  symlink_support: 'setup',
  git_status: 'setup',
  skillignore: 'setup',
  undeclared_source_links: 'setup',
  leftover_folders: 'maintenance',
  theme: 'setup',
  skills_validity: 'skills',
  skill_integrity: 'skills',
  lockfile: 'skills',
  source_logins: 'skills',
  skill_targets_field: 'skills',
  bundled_references: 'skills',
  duplicate_skills: 'skills',
  duplicate_installs: 'skills',
  shared_skill_names: 'skills',
  cross_scope_skill_names: 'skills',
  targets: 'targets',
  sync_drift: 'targets',
  broken_symlinks: 'targets',
  shared_target_paths: 'targets',
  skill_listing: 'targets',
  cross_target_discovery: 'targets',
  variant_routing: 'targets',
  extras: 'extensions',
  mcp: 'extensions',
  hooks: 'extensions',
  plugins: 'extensions',
  tracked_repos: 'extensions',
  backup: 'maintenance',
  trash: 'maintenance',
  cli_version: 'maintenance',
  skill_version: 'maintenance',
};

/** A check the dashboard does not know yet still shows, under "other". */
export function doctorCategory(name: string): DoctorCategory {
  if (name.startsWith('agent_target_')) return 'targets';
  return CATEGORY[name] ?? 'other';
}

/** One problem doctor found at a line of a file, such as a broken bundled reference. */
export interface DoctorFinding {
  line: number;
  rule: string;
  text: string;
  status: Status;
  /** The line as written, when doctor sent it. */
  snippet?: string;
}

const FINDING = /^(.+?):(\d+): ([a-z0-9][a-z0-9-]*): (.+)$/s;

/**
 * Splits checks whose message reads `path:line: rule: text` into findings per file, in the
 * order they arrived. Any other check is returned as it is, to show on its own.
 */
export function findingsByFile(checks: DoctorCheck[]): {
  files: { path: string; findings: DoctorFinding[] }[];
  others: DoctorCheck[];
} {
  const files = new Map<string, DoctorFinding[]>();
  const others: DoctorCheck[] = [];
  for (const check of checks) {
    const m = FINDING.exec(check.message);
    if (!m) {
      others.push(check);
      continue;
    }
    const finding: DoctorFinding = {
      line: Number(m[2]),
      rule: m[3],
      text: m[4],
      status: check.status,
      snippet: check.details?.find((d) => d.trim() !== ''),
    };
    const list = files.get(m[1]);
    if (list) list.push(finding);
    else files.set(m[1], [finding]);
  }
  return { files: [...files].map(([path, findings]) => ({ path, findings })), others };
}

/**
 * The skill a reported file belongs to: doctor names files by the skill's folder and the path
 * inside it, so the skill is the one whose folder is the deepest that holds the file.
 */
export function skillForFile<T extends { relPath: string }>(
  path: string,
  skills: T[],
): T | undefined {
  let found: T | undefined;
  for (const skill of skills) {
    if (
      path.startsWith(`${skill.relPath}/`) &&
      skill.relPath.length > (found?.relPath.length ?? -1)
    )
      found = skill;
  }
  return found;
}
