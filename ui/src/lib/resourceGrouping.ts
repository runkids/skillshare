import type { Skill, SourceLink, SyncMatrixEntry } from '../api/client';
import type { useT } from '../i18n';
import { resolveSource, type SourceType } from '../components/SourceBadge';
import { receivesSkill } from '../components/sync/syncView';
import { parseRemoteURL } from './parseRemoteURL';
import { folderOf, formatTrackedRepoName } from './resourceNames';

export type SourceFilter = 'all' | SourceType;
export type SortType = 'name-asc' | 'name-desc' | 'newest' | 'oldest';

export const SOURCE_ORDER: SourceType[] = ['tracked', 'github', 'remote', 'local'];
// Source names stay in English, like the CLI.
export const SOURCE_LABEL: Record<SourceFilter, string> = {
  all: 'All',
  tracked: 'Tracked',
  github: 'GitHub',
  remote: 'Remote',
  local: 'Local',
};

/** "1 skill" / "3 agents". These keys are named by kind, not `.one`/`.other`, so `plural` does not fit them. */
export function countLabel(t: ReturnType<typeof useT>, kind: Skill['kind'], count: number): string {
  return t(`resources.count.${kind}${count === 1 ? '' : 's'}`, { count });
}

/**
 * Which of `items` each target actually receives, keyed by target name.
 * Reads the sync matrix — the same source the Targets column renders — so a
 * filter result always matches the icons the rows show.
 */
export function syncedByTarget(
  items: Skill[],
  matrix: SyncMatrixEntry[],
): Map<string, Set<string>> {
  const names = new Set(items.map((s) => s.flatName));
  const byTarget = new Map<string, Set<string>>();
  for (const e of matrix) {
    if (!receivesSkill(e) || !names.has(e.skill)) continue;
    let set = byTarget.get(e.target);
    if (!set) byTarget.set(e.target, (set = new Set()));
    set.add(e.skill);
  }
  return byTarget;
}

/** The project a target name belongs to, or '' for a global target. */
export const projectOf = (name: string) =>
  name.includes('@') ? name.slice(0, name.lastIndexOf('@')) : '';

/**
 * Where one item goes, from its matrix entries: the targets that get it, the projects it could
 * sync to, and why it reaches no target: `off` when every target has skills switched off,
 * `filtered` when filters or its own targets field keep it out.
 */
export function targetReach(entries: SyncMatrixEntry[]): {
  synced: string[];
  reachable: string[];
  none: 'off' | 'filtered' | null;
} {
  const synced = entries
    .filter(receivesSkill)
    .map((e) => e.target)
    .sort();
  // 'na' without the symlink reason is a target with skills off: nothing can sync there.
  const open = entries.filter((e) => e.status !== 'na' || receivesSkill(e));
  const reachable = [...new Set(open.map((e) => projectOf(e.target)).filter(Boolean))].sort();
  const none =
    synced.length > 0 || entries.length === 0 ? null : open.length === 0 ? 'off' : 'filtered';
  return { synced, reachable, none };
}

/**
 * Folds each project's targets into one filter entry keyed `<project>@`, holding what any of its
 * tools receives; global targets keep their own entries.
 */
export function byTargetOrProject(byTarget: Map<string, Set<string>>): Map<string, Set<string>> {
  const out = new Map<string, Set<string>>();
  for (const [name, names] of byTarget) {
    const project = projectOf(name);
    const key = project ? `${project}@` : name;
    out.set(key, new Set([...(out.get(key) ?? []), ...names]));
  }
  return out;
}

// Group key for sorting: tracked repo name or first dir segment.
function sortGroup(s: Skill): string {
  const slash = s.relPath.indexOf('/');
  return slash > 0 ? s.relPath.slice(0, slash) : '';
}

export function sortSkills(skills: Skill[], sortType: SortType): Skill[] {
  const byName = (a: Skill, b: Skill) =>
    sortGroup(a).localeCompare(sortGroup(b)) || a.name.localeCompare(b.name);
  const byDate = (dir: 1 | -1) => (a: Skill, b: Skill) => {
    if (!a.installedAt && !b.installedAt) return byName(a, b);
    if (!a.installedAt) return 1;
    if (!b.installedAt) return -1;
    return dir * (new Date(a.installedAt).getTime() - new Date(b.installedAt).getTime());
  };
  const sorted = [...skills];
  switch (sortType) {
    case 'name-asc':
      return sorted.sort(byName);
    case 'name-desc':
      return sorted.sort(
        (a, b) => sortGroup(a).localeCompare(sortGroup(b)) || b.name.localeCompare(a.name),
      );
    case 'newest':
      return sorted.sort(byDate(-1));
    case 'oldest':
      return sorted.sort(byDate(1));
  }
}

export function repoOf(s: Skill): string | undefined {
  return s.isInRepo ? folderOf(s) : undefined;
}

/** The resources with each folder install in place of the skills that came with it, since a check or
 * an update names the folder. */
export function foldersAsItems(resources: Skill[]): Skill[] {
  const folders = new Map<string, Skill>();
  const rest: Skill[] = [];
  for (const s of resources) {
    const folder = s.folderInstall;
    if (!folder) {
      rest.push(s);
    } else if (!folders.has(folder.path)) {
      folders.set(folder.path, {
        name: folder.path.split('/').pop()!,
        kind: s.kind,
        flatName: folder.path.replaceAll('/', '__'),
        relPath: folder.path,
        sourcePath: '',
        isInRepo: false,
        source: folder.source,
        type: folder.type,
        repoUrl: folder.repoUrl,
        branch: folder.branch,
        version: folder.version,
        folderInstall: folder,
      });
    }
  }
  return [...rest, ...folders.values()];
}

/** An unpacked plugin owns its skills: its next update would install one again, so deselect it from the plugin instead. */
export const canUninstall = (s: Skill) => !s.bundle;

export function sourceLinkOf(s: Skill): SourceLink | undefined {
  return s.kind === 'skill' && s.linkName && s.linkTarget
    ? { name: s.linkName, target: s.linkTarget }
    : undefined;
}

/** Parent folder shown under the name. Inside a repo group the repo prefix is already in the header. */
export function parentPath(s: Skill, inGroup = false): string {
  const i = s.relPath.lastIndexOf('/');
  if (i <= 0) return '';
  const dir = s.relPath.slice(0, i);
  const repo = inGroup ? (sourceLinkOf(s)?.name ?? repoOf(s)) : undefined;
  if (repo) return dir === repo ? '' : dir.slice(repo.length + 1);
  return s.isInRepo ? formatTrackedRepoName(dir) : dir;
}

export function sourceName(s: Skill): string {
  const link = sourceLinkOf(s);
  if (link) return link.name;
  const repo = repoOf(s);
  if (repo) return formatTrackedRepoName(repo);
  if (s.cli) return s.cli.label;
  if (s.source) return parseRemoteURL(s.source)?.ownerRepo ?? s.source;
  return SOURCE_LABEL.local;
}

/* -- Source groups -------------------------------- */

export interface Group {
  key: string;
  source: SourceType;
  /** A tracked repo's folder. */
  repo?: string;
  /** The repository loose installs came from (`github.com/o/r`), one group per repository. */
  upstream?: string;
  link?: SourceLink;
  /** The unpacked plugin these skills come from; each one is its own group. */
  bundle?: string;
  /** The CLI these skills come with. */
  cli?: Skill['cli'];
  items: Skill[];
}

export function groupBySource(items: Skill[], links: SourceLink[] = []): Group[] {
  const groups = new Map<string, Group>();
  for (const s of items) {
    const source = resolveSource(s.type, s.isInRepo);
    const bundle = s.bundle;
    const link = bundle ? undefined : sourceLinkOf(s);
    const repo = bundle ? undefined : repoOf(s);
    const cli = bundle || link || repo ? undefined : s.cli;
    const upstream =
      !cli && !bundle && !link && !repo && (source === 'github' || source === 'remote')
        ? s.repoKey
        : undefined;
    const key = bundle
      ? `bundle:${bundle}`
      : link
        ? `link:${link.name}`
        : (repo ?? (cli ? `cli:${cli.id || cli.label}` : upstream ? `up:${upstream}` : source));
    if (!groups.has(key))
      groups.set(key, { key, source, repo, upstream, link, bundle, cli, items: [] });
    groups.get(key)!.items.push(s);
  }
  for (const link of links) {
    const key = `link:${link.name}`;
    const group = groups.get(key);
    if (group) group.link = link;
    else groups.set(key, { key, source: 'local', link, items: [] });
  }
  // Plugins come first, before the other sources.
  const rank = (g: Group) => (g.bundle ? -1 : SOURCE_ORDER.indexOf(g.source));
  return [...groups.values()].sort((a, b) => rank(a) - rank(b) || a.key.localeCompare(b.key));
}

/* -- Folder groups -------------------------------- */

export interface FolderGroup {
  key: string;
  repo: boolean;
  link?: SourceLink;
  items: Skill[];
}

/** Root first, then folder name A→Z; items keep the order they came in (the current sort). */
export function groupByFolder(items: Skill[], links: SourceLink[] = []): FolderGroup[] {
  const groups = new Map<string, FolderGroup>();
  for (const s of items) {
    const link = sourceLinkOf(s);
    const key = link?.name ?? folderOf(s);
    if (!groups.has(key)) groups.set(key, { key, repo: !!repoOf(s), link, items: [] });
    groups.get(key)!.items.push(s);
  }
  for (const link of links) {
    const group = groups.get(link.name);
    if (group) group.link = link;
    else groups.set(link.name, { key: link.name, repo: false, link, items: [] });
  }
  const label = (g: FolderGroup) => (g.repo ? formatTrackedRepoName(g.key) : g.key);
  return [...groups.values()].sort((a, b) => label(a).localeCompare(label(b)));
}

/** Cut groups down to the first `limit` items, preserving standalone empty groups. */
export function limitGroups<G extends { items: Skill[] }>(
  groups: G[],
  limit: number,
  collapsed: (g: G) => boolean = () => false,
): G[] {
  const out: G[] = [];
  let left = limit;
  for (const g of groups) {
    // A collapsed group shows only its head, so its items cost nothing.
    if (collapsed(g)) {
      out.push(g);
      continue;
    }
    if (left <= 0 && g.items.length > 0) continue;
    out.push({ ...g, items: g.items.slice(0, left) });
    left -= g.items.length;
  }
  return out;
}

/* -- Nested skills -------------------------------- */

export interface Nest {
  roots: Skill[];
  children: Map<string, Skill[]>;
}

/** Puts each skill under the nearest skill in `items` whose folder holds it; both lists keep the order of `items`. */
export function nestSkills(items: Skill[]): Nest {
  const byPath = new Map(items.map((s) => [s.relPath, s]));
  const roots: Skill[] = [];
  const children = new Map<string, Skill[]>();
  for (const s of items) {
    let parent: Skill | undefined;
    for (
      let i = s.relPath.lastIndexOf('/');
      i > 0 && !parent;
      i = s.relPath.lastIndexOf('/', i - 1)
    )
      parent = byPath.get(s.relPath.slice(0, i));
    if (!parent) {
      roots.push(s);
      continue;
    }
    if (!children.has(parent.flatName)) children.set(parent.flatName, []);
    children.get(parent.flatName)!.push(s);
  }
  return { roots, children };
}

/** How many skills in `items` sit anywhere under `s`'s folder. */
export function descendantCount(s: Skill, items: Skill[]): number {
  const prefix = `${s.relPath}/`;
  return items.reduce((n, x) => n + (x.relPath.startsWith(prefix) ? 1 : 0), 0);
}

/** The skills in `list` that none of `holders` holds in its folder; removing those folders removes the rest. */
export function outermost(list: Skill[], holders: Skill[] = list): Skill[] {
  return list.filter((s) => !holders.some((p) => s.relPath.startsWith(`${p.relPath}/`)));
}

/** `matched` plus each skill in `all` whose folder holds one of them, in the order of `all`, so a match keeps its packages around it. */
export function withAncestors(matched: Skill[], all: Skill[]): Skill[] {
  const keep = new Set(matched.map((s) => s.relPath));
  for (const s of matched) {
    for (let i = s.relPath.lastIndexOf('/'); i > 0; i = s.relPath.lastIndexOf('/', i - 1))
      keep.add(s.relPath.slice(0, i));
  }
  return all.filter((s) => keep.has(s.relPath));
}

/** Splits target names into global tools and projects; `myapp@claude` is claude in the myapp project. */
export function splitTargets(names: string[]): {
  global: string[];
  projects: [string, string[]][];
} {
  const global: string[] = [];
  const projects = new Map<string, string[]>();
  for (const n of names) {
    const i = n.lastIndexOf('@');
    if (i < 0) {
      global.push(n);
      continue;
    }
    const project = n.slice(0, i);
    projects.set(project, [...(projects.get(project) ?? []), n.slice(i + 1)]);
  }
  return { global, projects: [...projects] };
}
