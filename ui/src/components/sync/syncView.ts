import { targetWarning } from '../targets/targetView';
import {
  api,
  ApiError,
  type DiffTarget,
  type ExtraDiffResult,
  type ListingChange,
  type ListingSettings,
  type Skill,
  type SyncMatrixEntry,
  type SyncResponse,
  type Target,
} from '../../api/client';
import { hooksApi, type HookPlan } from '../../api/hooks';
import { mcpApi, type MCPPlan } from '../../api/mcp';
import { formatAgentDisplayName } from '../../lib/resourceNames';
import { shortenHome } from '../../lib/paths';
import { groupByFile as hookFiles, hookMessage } from '../hooks/hooksView';
import { describeMessage, groupByFile, projectOf, type MCPChange } from '../mcp/mcpView';

export type Part = 'skill' | 'agent' | 'extra' | 'mcp' | 'hooks';
export type RowIcon = 'add' | 'adopt' | 'update' | 'remove' | 'kept' | 'conflict';

export interface ChangeRow {
  key: string;
  part: Part;
  name: string;
  /** The agent's file in the source, when `name` is its converted file */
  source?: string;
  icon: RowIcon;
  /** i18n key, or null when `detail` is backend text shown as is */
  text: string | null;
  detail?: string;
  /** False for rows sync leaves alone (kept local copies, conflicts) */
  counts: boolean;
  /** Edited inside the target, or its source folder is empty: sync keeps it unless Force is on */
  edited?: boolean;
  /** A copy whose files differ from the source: the name (an extra's file) its changes are asked for by */
  diff?: string;
  /** An MCP switch: added, it turns a global server off in a project; removed, back on */
  switch?: boolean;
}

export interface ChangeGroup {
  key: string;
  part: 'target' | 'extra' | 'mcp' | 'hooks';
  name: string;
  mode?: string;
  path?: string;
  /** Set on Claude Code's off list, which sits in the global file: the project it is for */
  project?: string;
  /** An MCP or hooks file of a project: the mcp.projects or hooks.projects root it belongs to */
  root?: string;
  /** An MCP or hooks file sync writes into, whose changes can be shown */
  diffs?: boolean;
  rows: ChangeRow[];
}

/** The server's reason (FolderLinkReason) for an agents or extras folder that left symlink mode and is still one link. */
const FOLDER_LINK = 'still a link to the whole source folder';

/** The server's reason (CopyToLinkReason) for a copy left by copy mode that a merge sync turns into a link. */
const COPY_TO_LINK = 'copy mode copy (sync replaces with link)';
/** The server's reason for a copy whose files differ from the source. */
const CONTENT_CHANGED = 'content changed';
/** EditedCopyReason is also appended to rename previews, where the old path still holds the copy. */
const EDITED_COPY = 'edited copy or unverifiable contents (sync --force to replace)';

/** The start of the server's reasons (ForeignLinkReason, ForeignAgentLinkReason, ForeignExtraLinkReason) for a link of the user's own that sync keeps. */
const FOREIGN_LINK = /^link (from another tool|that leads elsewhere)/;

/** Something sync replaces only with force; a link that leads elsewhere says so. */
const editedRow = (force: boolean, elsewhere = false) =>
  ({
    icon: force ? 'update' : 'kept',
    text: elsewhere
      ? force
        ? 'sync.row.forceRelink'
        : 'sync.row.linkedElsewhere'
      : force
        ? 'sync.row.forceReplace'
        : 'sync.row.kept',
    counts: force,
    edited: true,
  }) as const;

/** What sync keeps because its source folder is empty, gone or cannot be read, or null for any other item. */
const keptFolderRow = (item: string, reason = '', force: boolean) => {
  if (item === '(empty source folder)')
    return {
      name: /([^\\/]+), which is empty/.exec(reason)?.[1] ?? item,
      icon: force ? 'remove' : 'kept',
      text: force ? 'sync.row.forceEmptyFolder' : 'sync.row.emptyFolder',
      detail: reason,
      counts: force,
      edited: true,
    } as const;
  if (item === '(missing source folder)')
    return {
      name: /([^\\/]+), which no longer exists/.exec(reason)?.[1] ?? item,
      icon: force ? 'remove' : 'kept',
      text: force ? 'sync.row.forceMissingFolder' : 'sync.row.missingFolder',
      detail: reason,
      counts: force,
      edited: true,
    } as const;
  // Force removes nothing here either: what the folder holds is unknown.
  if (item === '(unreadable source folder)')
    return {
      name: /([^\\/]+), which cannot be read/.exec(reason)?.[1] ?? item,
      icon: 'kept',
      text: 'sync.row.unreadableFolder',
      detail: reason,
      counts: false,
    } as const;
  return null;
};

const flatKey = (name: string) => name.replace(/\//g, '__').replace(/\.md$/i, '');

/**
 * One group per target with pending skill or agent changes, in name order (the API order changes between requests).
 * Local-only items are listed elsewhere. `ignored` names the .skillignore/.agentignore matches, which prune like deleted items.
 */
export function resourceGroups(
  diffs: DiffTarget[],
  targets: Target[],
  parts: Set<Part>,
  force: boolean,
  ignored: { skill?: string[]; agent?: string[] } = {},
): { groups: ChangeGroup[]; inSync: string[] } {
  const groups: ChangeGroup[] = [];
  const inSync: string[] = [];
  const ignoredKeys = {
    skill: new Set((ignored.skill ?? []).map(flatKey)),
    agent: new Set((ignored.agent ?? []).map(flatKey)),
  };
  for (const d of [...diffs].sort((a, b) => a.target.localeCompare(b.target))) {
    const target = targets.find((t) => t.name === d.target);
    const rows: ChangeRow[] = [];
    for (const item of d.items ?? []) {
      const part = item.kind === 'agent' ? 'agent' : 'skill';
      if (!parts.has(part) || item.action === 'local') continue;
      const copy = (part === 'agent' ? target?.agentMode : target?.mode) === 'copy';
      const keptFolder = keptFolderRow(item.skill, item.reason, force);
      const warning =
        item.skill === '(target naming)' ||
        item.skill === '(sync manifest)' ||
        item.skill === '(skill selection)' ||
        !!keptFolder;
      const row = {
        key: `${d.target}/${part}/${item.skill}${warning ? `/${item.reason}` : ''}`,
        part,
        name: part === 'agent' ? formatAgentDisplayName(item.skill) : item.skill,
        ...(item.source && { source: item.source }),
      } as const;
      // A kept item: a local folder holds the new name, so sync keeps the old entry, with or without force.
      if (item.skill === '(skill selection)')
        rows.push({
          ...row,
          name: targetWarning(item.reason ?? '')?.path ?? d.target,
          icon: 'kept',
          text: 'sync.skipped.ambiguousVariant',
          counts: false,
        });
      else if (keptFolder) rows.push({ ...row, ...keptFolder });
      else if (item.reason === FOLDER_BLOCKS)
        rows.push({ ...row, icon: 'kept', text: 'sync.row.extraFolderInPlace', counts: false });
      else if (warning || item.action === 'kept')
        rows.push({ ...row, icon: 'kept', text: null, detail: item.reason, counts: false });
      else if (item.reason === FOLDER_LINK)
        rows.push({
          ...row,
          name: target?.agentPath ?? item.skill,
          icon: 'update',
          text: 'sync.row.folderUnlink',
          counts: true,
        });
      else if (item.skill === '(entire directory)')
        rows.push({
          ...row,
          name: (part === 'agent' ? target?.agentPath : target?.path) ?? item.skill,
          ...(part === 'agent' && item.action === 'skip'
            ? editedRow(force, FOREIGN_LINK.test(item.reason ?? ''))
            : { icon: 'add', text: 'sync.row.folder', counts: true }),
        });
      else if (item.action === 'link')
        rows.push({
          ...row,
          icon: 'add',
          text: item.reason?.startsWith('missing')
            ? 'sync.row.recopy'
            : copy
              ? 'sync.row.newCopy'
              : 'sync.row.newLink',
          counts: true,
        });
      else if (item.action === 'update' && item.reason?.endsWith(', ' + EDITED_COPY))
        rows.push({
          ...row,
          icon: 'update',
          text: force ? 'sync.row.forceReplace' : null,
          detail: item.reason,
          counts: true,
          edited: true,
        });
      else if (item.action === 'update')
        rows.push({
          ...row,
          icon: 'update',
          text:
            item.reason === COPY_TO_LINK
              ? 'sync.row.copyToLink'
              : copy
                ? 'sync.row.updateCopy'
                : 'sync.row.updateLink',
          counts: true,
          // Only a copy is reported with this reason, including an agent copied where file links are unavailable.
          ...(item.reason === CONTENT_CHANGED && { diff: item.skill }),
        });
      else if (item.reason === 'edited copy or unverifiable contents (sync --force to remove)')
        rows.push({
          ...row,
          icon: force ? 'remove' : 'kept',
          text: force ? 'sync.row.prune' : 'sync.row.kept',
          counts: force,
          edited: true,
        });
      else if (item.action === 'prune')
        rows.push({
          ...row,
          icon: 'remove',
          text: ignoredKeys[part].has(flatKey(item.skill))
            ? 'sync.row.pruneIgnored'
            : 'sync.row.prune',
          counts: true,
        });
      else if (item.action === 'skip')
        rows.push({
          ...row,
          ...editedRow(force, FOREIGN_LINK.test(item.reason ?? '')),
          ...(item.reason === EDITED_COPY && { diff: item.skill }),
        });
    }
    if (rows.length)
      groups.push({
        key: `target/${d.target}`,
        part: 'target',
        name: d.target,
        mode: target?.mode,
        path: target?.path,
        rows,
      });
    else inSync.push(d.target);
  }
  return { groups, inSync };
}

// A regular file where a link belongs, or a copy that differs, is only overwritten with force (syncOneExtraFile).
const EXTRA_EDITED = new Set(['not a symlink', 'content differs']);
/** The server's reason for a copy it could not read or compare: kept like an edited one, with no file to compare. */
const UNREADABLE = 'cannot compare contents';
/** The server's reason for an empty folder where a file belongs: only force replaces it. */
const FOLDER_IN_PLACE = 'a folder is in its place';
/** The server's reason for a folder of the user's where a file belongs: no sync replaces it. */
const FOLDER_BLOCKS = 'a folder is in its place; move it out first';
/** The server's reason for an unedited copy of sync's own: a plain sync replaces it. */
const OUTDATED_COPY = 'outdated copy made by sync';
/** The server's reason for removing a file that a filter leaves out or flatten puts elsewhere. */
const LEFT_OUT = 'still in source, but no longer goes here';
/** The extras reason and status for a symlink-mode folder of the user's own files: sync refuses it even with force. */
export const HOLDS_OWN_FILES = 'holds files skillshare did not place';
/** The server's reasons for a file no sync writes, even with force, and what the row says. */
const EXTRA_BLOCKED: Record<string, string | undefined> = {
  [HOLDS_OWN_FILES]: 'sync.row.extraHoldsOwnFiles',
  [FOLDER_BLOCKS]: 'sync.row.extraFolderInPlace',
  'overlaps its own source; use a different source or target folder': 'sync.row.extraOwnSource',
  'a link to a folder is not copied; use merge mode, or a real folder in the source':
    'sync.row.extraFolderLink',
  'its source is not a file that can be read': 'sync.row.extraSourceFile',
};
/** Whether a plain sync leaves the file undelivered until the user moves something or uses force. */
export const extraUndelivered = (reason: string) =>
  reason === FOLDER_IN_PLACE || !!EXTRA_BLOCKED[reason];
/** The server's reason for a symlink-mode folder that links elsewhere. */
const LINKED_ELSEWHERE = 'linked elsewhere';
const linksElsewhere = (reason: string) => reason === LINKED_ELSEWHERE || FOREIGN_LINK.test(reason);
/**
 * Whether sync writes a file to compare: a copy, a file standing in a link's place, a single file's
 * drift. A wrong link is kept or relinked, and a block edited by hand is refused, so neither has one; a
 * symlink-mode folder is linked as a whole, so it has no file either.
 */
const extraDiffs = (reason: string, mode: string) =>
  ((EXTRA_EDITED.has(reason) || reason === OUTDATED_COPY) && mode !== 'symlink') ||
  (reason === 'drift' && !['merge', 'symlink'].includes(mode)) ||
  (reason === 'modified' && ['merge', 'symlink', 'copy'].includes(mode));

const extraRow = (i: ExtraDiffResult['items'][number], force: boolean) => {
  const kept = keptFolderRow(i.file, i.reason, force);
  if (kept) return kept;
  const blocked = EXTRA_BLOCKED[i.reason];
  if (blocked) return { icon: 'kept', text: blocked, counts: false } as const;
  if (i.action === 'prune')
    return {
      icon: 'remove',
      text: i.reason === LEFT_OUT ? 'sync.row.pruneLeftOut' : 'sync.row.prune',
      counts: true,
    } as const;
  if (i.reason === FOLDER_IN_PLACE)
    return {
      icon: force ? 'update' : 'kept',
      text: force ? 'sync.row.extraUpdate' : 'sync.row.extraFolderInPlace',
      counts: force,
      edited: true,
    } as const;
  if (linksElsewhere(i.reason) || EXTRA_EDITED.has(i.reason) || i.reason === UNREADABLE)
    return editedRow(force, linksElsewhere(i.reason));
  if (i.reason === FOLDER_LINK)
    return { icon: 'update', text: 'sync.row.folderUnlink', counts: true } as const;
  return i.action === 'update'
    ? ({ icon: 'update', text: 'sync.row.extraUpdate', counts: true } as const)
    : ({ icon: 'add', text: 'sync.row.extraCreate', counts: true } as const);
};

export function extraGroups(diffs: ExtraDiffResult[], force: boolean): ChangeGroup[] {
  return diffs
    .filter((d) => d.items?.length)
    .map((d) => ({
      key: `extra/${d.name}/${d.target}`,
      part: 'extra',
      name: d.name,
      mode: d.mode,
      path: d.target,
      // Without a source folder the sync only creates it, so nothing lands in the target.
      rows: d.items.map((i) =>
        i.reason === 'no source directory'
          ? {
              key: `${d.name}/${d.target}/*`,
              part: 'extra',
              name: d.name,
              icon: 'kept',
              text: 'sync.row.extraNoSource',
              counts: false,
            }
          : {
              // A folder extra can keep files for several empty source folders, all under one name.
              key: `${d.name}/${d.target}/${i.file}${i.action === 'skip' ? `/${i.reason}` : ''}`,
              part: 'extra',
              name: i.file,
              ...(extraDiffs(i.reason, d.mode) && { diff: i.file }),
              ...extraRow(i, force),
            },
      ),
    }));
}

/** MCP and hooks actions that write into the file */
const WRITES = new Set(['add', 'update', 'restore', 'remove']);

const MCP_ICON: Record<string, RowIcon> = {
  add: 'add',
  adopt: 'adopt',
  update: 'update',
  remove: 'remove',
  conflict: 'conflict',
};

export function mcpGroups(plan: MCPPlan | null | undefined): ChangeGroup[] {
  return groupByFile((plan?.changes ?? []).filter((c) => MCP_ICON[c.action])).map((file) => ({
    key: `mcp/${file.key}`,
    part: 'mcp',
    name: file.target,
    path: file.path,
    project: file.offListFor,
    root: file.changes[0].root,
    diffs: file.changes.some((c) => WRITES.has(c.action)),
    rows: file.changes.map((c: MCPChange) => ({
      key: `${file.key}/${c.name}`,
      part: 'mcp',
      name: c.name,
      icon: MCP_ICON[c.action],
      // A switch-only entry adds or removes no server: it turns one off for a project, or back on.
      text:
        c.action === 'conflict'
          ? null
          : c.switch && c.action !== 'update'
            ? `sync.row.mcp.switch.${c.action}`
            : `sync.row.mcp.${c.action}`,
      detail:
        [
          c.message,
          ...(c.fields?.added ?? []).map((key) => `+ ${key}`),
          ...(c.fields?.updated ?? []).map((key) => `~ ${key}`),
          ...(c.fields?.removed ?? []).map((key) => `− ${key}`),
        ]
          .filter(Boolean)
          .join(' · ') || undefined,
      counts: c.action !== 'conflict',
      switch: c.switch,
    })),
  }));
}

const HOOK_ICON: Record<string, RowIcon> = {
  add: 'add',
  adopt: 'adopt',
  update: 'update',
  restore: 'update',
  remove: 'remove',
  conflict: 'conflict',
};

/** One group per native file; a project's file names its folder. */
export function hooksGroups(plan: HookPlan | null | undefined): ChangeGroup[] {
  return hookFiles((plan?.changes ?? []).filter((c) => HOOK_ICON[c.action])).map((file) => ({
    key: `hooks/${file.path}`,
    part: 'hooks',
    name: file.target,
    path: file.path,
    project: file.changes[0].root,
    root: file.changes[0].root,
    // Git's hooks are scripts and config lines, which the changes do not cover.
    diffs: file.target !== 'git' && file.changes.some((c) => WRITES.has(c.action)),
    rows: file.changes.map((c) => ({
      key: `${file.path}/${c.name}`,
      part: 'hooks',
      name: c.name,
      icon: HOOK_ICON[c.action],
      text:
        c.action === 'conflict'
          ? null
          : `sync.row.hooks.${c.action === 'restore' ? 'update' : c.action}`,
      detail: c.message,
      counts: c.action !== 'conflict',
    })),
  }));
}

/** Targets already in sync, the global ones apart from each project's: a project target is `<project>@<tool>`. */
export function groupInSync(names: string[]) {
  const global: string[] = [];
  const projects = new Map<string, string[]>();
  for (const name of names) {
    const at = name.lastIndexOf('@');
    if (at < 0) global.push(name);
    else
      projects.set(name.slice(0, at), [
        ...(projects.get(name.slice(0, at)) ?? []),
        name.slice(at + 1),
      ]);
  }
  return { global, projects: [...projects].map(([project, tools]) => ({ project, tools })) };
}

/** The top folder every name sits in, such as a repo the ignore rules skip whole; '' when they do not share one. */
export function sharedTopFolder(names: string[]) {
  const top = names[0]?.split('/')[0] ?? '';
  return names.length > 1 && names.every((n) => n.includes('/') && n.split('/')[0] === top)
    ? top
    : '';
}

/** Names by folder, so a shared prefix such as `security/` is written once. */
export function groupByFolder(names: string[]) {
  const folders = new Map<string, string[]>();
  for (const name of names) {
    const slash = name.lastIndexOf('/');
    const folder = slash < 0 ? '' : name.slice(0, slash + 1);
    folders.set(folder, [...(folders.get(folder) ?? []), name.slice(slash + 1)]);
  }
  return [...folders].map(([folder, items]) => ({ folder, items }));
}

/** A link and a copy of the same new or updated skill are one change; only a copy can show its files. */
const SAME_CHANGE: Record<string, string> = {
  'sync.row.newLink': 'new',
  'sync.row.newCopy': 'new',
  'sync.row.updateLink': 'update',
  'sync.row.updateCopy': 'update',
};

/** A synced plugin skill is named synced__<ids>__<name>; the ids say nothing to a reader. */
export const shortSkillName = (name: string) =>
  name.startsWith('synced__') ? `synced__…${name.slice(name.lastIndexOf('__'))}` : name;

/**
 * A label for each MCP or hooks root, which stands for its project in target names
 * (`<label>@<tool>`). A managed project's root, as stored or resolved, takes the project's name;
 * any other root takes its folder's name, with as many parent folders as it needs to differ from
 * the projects' names and the other roots' labels. One folder written two ways is one root.
 */
export function projectLabels(
  roots: string[],
  projects: readonly { root: string; path: string; name: string }[],
): Map<string, string> {
  // A root may be written from home (~/…) or in full, with or without a trailing separator.
  const key = (path: string) => shortenHome(path).replace(/[\\/]+$/, '');
  const labels = new Map<string, string>();
  const names = new Set(projects.map((p) => p.name));
  const others = new Map<string, { roots: string[]; parts: string[]; depth: number }>();
  for (const root of roots) {
    const project = projects.find((p) => key(p.root) === key(root) || key(p.path) === key(root));
    if (project) labels.set(root, project.name);
    else {
      const other = others.get(key(root)) ?? {
        roots: [],
        parts: key(root)
          .split(/[\\/]+/)
          .filter(Boolean),
        depth: 1,
      };
      other.roots.push(root);
      others.set(key(root), other);
    }
  }
  const label = (o: { parts: string[]; depth: number }) => o.parts.slice(-o.depth).join('/');
  for (;;) {
    const seen = new Map<string, number>();
    for (const o of others.values()) seen.set(label(o), (seen.get(label(o)) ?? 0) + 1);
    const clashing = [...others.values()].filter(
      (o) => (names.has(label(o)) || seen.get(label(o))! > 1) && o.depth < o.parts.length,
    );
    if (clashing.length === 0) break;
    for (const o of clashing) o.depth++;
  }
  for (const o of others.values()) for (const root of o.roots) labels.set(root, label(o));
  return labels;
}

/** One thing sync changes: a row, with every target that gets exactly that change. */
export interface SyncItem {
  key: string;
  row: ChangeRow;
  /** The first group holding the row: an extra, MCP or hooks file has only one */
  group: ChangeGroup;
  /** The targets getting it; an extra, MCP or hooks row names its own group */
  targets: string[];
}

/**
 * One item per change, so a skill updated in three targets reads, and counts, as one.
 * A skill or agent merges across targets only when the change is the same in each; an extra,
 * MCP or hooks row stays per file, since it writes one file and opens that file's changes.
 */
export function syncItems(groups: ChangeGroup[]): SyncItem[] {
  const items = new Map<string, SyncItem>();
  for (const g of groups) {
    for (const r of g.rows) {
      const key =
        g.part === 'target'
          ? [
              r.part,
              r.name,
              r.icon,
              SAME_CHANGE[r.text ?? ''] ?? r.text,
              r.detail ?? '',
              r.diff ?? '',
              r.edited ? 1 : 0,
            ].join('\t')
          : `${g.key}\t${r.key}`;
      const item = items.get(key);
      if (item) item.targets.push(g.name);
      else items.set(key, { key, row: r, group: g, targets: [g.name] });
    }
  }
  return [...items.values()];
}

/** Items sync writes, the count the Sync page and the sidebar badge show. */
export const countItems = (groups: ChangeGroup[]) =>
  syncItems(groups).filter((i) => i.row.counts).length;

/** Rows per icon, conflicts counted as kept: both leave the target's copy alone. */
export function tally(rows: ChangeRow[]): Partial<Record<RowIcon, number>> {
  const n: Partial<Record<RowIcon, number>> = {};
  for (const r of rows) {
    const icon = r.icon === 'conflict' ? 'kept' : r.icon;
    n[icon] = (n[icon] ?? 0) + 1;
  }
  return n;
}

/**
 * Whether a target gets a skill: by its filters, or always when it links the whole source folder.
 * The matrix marks symlink-mode targets `na` since filters don't apply, yet every source skill is live there.
 */
export const receivesSkill = (e: SyncMatrixEntry) =>
  e.status === 'synced' || e.reasonCode === 'sync_matrix.symlink_filters_not_applicable';

/**
 * The skills Discard all moves to trash: never synced anywhere yet, so new in every target that should get them.
 * `expected` names the targets a skill syncs to (the sync matrix). A skill already in one of them was synced before
 * and stays, even when a new target is about to get it. Install times can't tell this: tracked repo skills have none.
 * A tracked repo counts only as a whole, since uninstalling one skill of it removes the repo.
 */
export function discardable(
  groups: ChangeGroup[],
  skills: Skill[],
  expected: (flatName: string) => string[],
): Skill[] {
  const added = new Map<string, Set<string>>();
  for (const g of groups) {
    for (const r of g.rows) {
      if (r.part !== 'skill' || r.icon !== 'add' || r.text === 'sync.row.recopy') continue;
      added.set(r.name, (added.get(r.name) ?? new Set()).add(g.name));
    }
  }
  const fresh = (s: Skill) =>
    s.kind === 'skill' &&
    added.has(s.flatName) &&
    expected(s.flatName).every((t) => added.get(s.flatName)!.has(t));
  // A tracked repo uninstalls whole, so it qualifies only when every skill in it is new.
  const keptRepos = new Set(
    skills.filter((s) => s.kind === 'skill' && s.repoPath && !fresh(s)).map((s) => s.repoPath),
  );
  return skills.filter((s) => fresh(s) && !(s.repoPath && keptRepos.has(s.repoPath)));
}

export const countChanges = (groups: ChangeGroup[]) =>
  groups.reduce((n, g) => n + g.rows.filter((r) => r.counts).length, 0);
/** Changes a plain sync of every part would apply (the sidebar badge). A blocked MCP or hooks plan applies nothing. */
export function pendingCount(
  diffs: DiffTarget[],
  targets: Target[],
  extras: ExtraDiffResult[],
  plan: MCPPlan | null | undefined,
  hooks?: HookPlan | null,
): number {
  const parts = new Set<Part>(['skill', 'agent', 'extra', 'mcp', 'hooks']);
  const config = reviewSyncConfig(plan, hooks);
  return (
    countItems(resourceGroups(diffs, targets, parts, false).groups) +
    countChanges(extraGroups(extras, false)) +
    config.count
  );
}
export const countEdited = (groups: ChangeGroup[]) =>
  groups.reduce((n, g) => n + g.rows.filter((r) => r.edited).length, 0);

/** Thrown when the MCP plan no longer matches the one on screen. */
export const MCP_CHANGED = 'mcp-changed';
/** Thrown when the hooks plan no longer matches the one on screen. */
export const HOOKS_CHANGED = 'hooks-changed';
/** Why a sync stopped, in words to show. */
export function runErrorText(t: (key: string) => string, err: unknown) {
  const { message } = err as Error;
  if (message === MCP_CHANGED) return t('sync.mcpChanged');
  return message === HOOKS_CHANGED ? t('sync.hooksChanged') : message;
}

/** The plan's changes for one mcp.projects root. */
export const projectChanges = (plan: MCPPlan | null | undefined, root: string) =>
  (plan?.changes ?? []).filter((c) => projectOf([root], c) === root);

/** Use the same scoped eligibility for the preview, its count, and the submitted plans. */
export function reviewSyncConfig(
  mcp: MCPPlan | null | undefined,
  hooks: HookPlan | null | undefined,
  root?: string,
) {
  const changes = root ? projectChanges(mcp, root) : (mcp?.changes ?? []);
  const hookChanges = (hooks?.changes ?? []).filter((c) => !root || c.root === root);
  const conflicts = changes.filter((c) => c.action === 'conflict');
  const mcpBlocked = root ? conflicts.length > 0 : !!mcp?.blocked;
  const hooksBlocked = root ? hookChanges.some((c) => c.action === 'conflict') : !!hooks?.blocked;
  const mcpRows = mcpGroups(mcp && { ...mcp, changes });
  const hookRows = hooksGroups(hooks && { ...hooks, changes: hookChanges });
  const reviewedMcp =
    mcp && !mcpBlocked && (mcp.migrates || changes.some((c) => c.action !== 'unchanged'))
      ? mcp
      : null;
  const reviewedHooks =
    hooks && !hooksBlocked && hookChanges.some((c) => c.action !== 'unchanged') ? hooks : null;
  const migrationOnly = !!reviewedMcp?.migrates && !root && !countChanges(mcpRows);
  return {
    migrationOnly,
    mcpRows,
    hookRows,
    conflicts,
    hookChanges,
    mcpBlocked,
    hooksBlocked,
    count:
      (reviewedMcp ? countChanges(mcpRows) : 0) +
      (reviewedHooks ? countChanges(hookRows) : 0) +
      Number(migrationOnly),
    run: { mcp: reviewedMcp, hooks: reviewedHooks },
  };
}

// Revisions move on any config write, including the resource sync; only the reviewed changes must hold.
const changeKey = (plan: MCPPlan, root?: string) =>
  (root ? projectChanges(plan, root) : plan.changes)
    .filter((c) => c.action !== 'unchanged')
    .map((c) => JSON.stringify([c.target, c.name, c.action]))
    .sort()
    .join();

const hookKey = (plan: HookPlan, root?: string) =>
  plan.changes
    .filter((c) => (root ? c.root === root : true) && c.action !== 'unchanged')
    .map((c) => JSON.stringify([c.target, c.path, c.name, c.action]))
    .sort()
    .join();

export interface SyncRun {
  resources: 'skill' | 'agent' | 'both' | null;
  extras: boolean;
  /** The MCP plan the user reviewed, or null to leave MCP alone */
  mcp: MCPPlan | null;
  /** The hooks plan the user reviewed, or null to leave hooks alone */
  hooks?: HookPlan | null;
  force: boolean;
  /** Write one project only: `root` as declared under projects, `path` its folder (the mcp.projects key) */
  project?: { root: string; path: string };
}

/** A target that failed to sync; the rest of the run still went ahead. */
export interface SyncFailure {
  target: string;
  /** 'config': the target's settings are invalid, so it was skipped */
  part: 'skill' | 'agent' | 'extra' | 'config';
  /** The extra's name, for an extras target */
  extra?: string;
  error: string;
  /** A symlink points elsewhere; Force replaces it */
  conflict?: boolean;
  /** The target kept its own edits; Force discards them */
  local_edits?: boolean;
}

/** Whether syncing again with Force would get past this failure. */
export const forceFixes = (f: SyncFailure) => !!(f.conflict || f.local_edits);

// OS error texts (Go's syscall messages) and the explanation each gets; read-only first, as it also denies writes.
const KNOWN_ERRORS: [string, string][] = [
  ['read-only file system', 'sync.result.why.readOnly'],
  ['permission denied', 'sync.result.why.permission'],
  ['access is denied', 'sync.result.why.permission'],
  ['not a directory', 'sync.result.why.notDir'],
  ['the directory name is invalid', 'sync.result.why.notDir'],
  ['no such file or directory', 'sync.result.why.missing'],
  ['cannot find the path specified', 'sync.result.why.missing'],
  ['cannot find the file specified', 'sync.result.why.missing'],
];

/** An i18n key explaining a failed target in plain words, or null when the error is not a known case. */
export function failureExplanation(f: SyncFailure): string | null {
  if (f.part === 'config') return 'sync.result.why.config';
  if (f.conflict) return 'sync.result.why.conflict';
  const error = f.error.toLowerCase();
  // The explanations are about the target's folder.
  if (error.includes('source is not a directory')) return null;
  return KNOWN_ERRORS.find(([text]) => error.includes(text))?.[1] ?? null;
}

/** The sync warnings that are not also reported as a failed target. */
export const otherWarnings = (res: SyncResponse | null | undefined) => {
  const failed = new Set((res?.failed ?? []).map((f) => f.message));
  return (res?.warnings ?? []).filter((w) => !failed.has(w));
};

/** What a sync does to an Agent's own skill listing key. A key already in place is not news, so it is left out. */
export const listingRows = (settings?: ListingSettings): ListingChange[] =>
  (settings?.changes ?? []).filter((c) => ['add', 'update', 'remove'].includes(c.action));

/** A sync whose skills synced but whose skill listing limit could not be written answers 500 with the full result. */
export function listingFailure(err: unknown): { resources: SyncResponse; error: string } | null {
  if (!(err instanceof ApiError)) return null;
  const data = err.data as (Partial<SyncResponse> & { listing_error?: unknown }) | undefined;
  return typeof data?.listing_error === 'string' && Array.isArray(data.results)
    ? { resources: data as SyncResponse, error: data.listing_error }
    : null;
}

/**
 * Writes each included part in order. MCP is checked before anything is written and again right before it applies.
 * A failed target does not stop the run: it is returned in `failures`, like `skillshare sync --all` reports it.
 */
export async function runSync(run: SyncRun) {
  const reviewed = run.mcp;
  const recheck = async () => {
    const fresh = await mcpApi.preview();
    const root = run.project?.path;
    const blocked = root
      ? projectChanges(fresh, root).some((c) => c.action === 'conflict')
      : fresh.blocked;
    if (blocked || changeKey(fresh, root) !== changeKey(reviewed!, root))
      throw new Error(MCP_CHANGED);
    return fresh.revision;
  };
  const reviewedHooks = run.hooks;
  const recheckHooks = async () => {
    const fresh = await hooksApi.preview();
    const root = run.project?.path;
    const blocked = root
      ? fresh.changes.some((c) => c.root === root && c.action === 'conflict')
      : fresh.blocked;
    if (
      blocked ||
      fresh.fingerprint !== reviewedHooks!.fingerprint ||
      hookKey(fresh, root) !== hookKey(reviewedHooks!, root)
    )
      throw new Error(HOOKS_CHANGED);
    return fresh.revision;
  };
  if (reviewed) await recheck();
  if (reviewedHooks) await recheckHooks();
  let resources: SyncResponse | undefined;
  let listingError = '';
  if (run.resources) {
    try {
      resources = await api.sync({
        force: run.force,
        ...(run.resources !== 'both' && { kind: run.resources }),
        ...(run.project && { project: run.project.root }),
      });
    } catch (err) {
      // The skills synced; only the Agent's listing setting was not written, so the rest of the run goes ahead.
      const failed = listingFailure(err);
      if (!failed) throw err;
      resources = failed.resources;
      listingError = failed.error;
    }
  }
  const failures: SyncFailure[] = (resources?.failed ?? []).map(
    ({ target, part, error, conflict, local_edits }) => ({
      target,
      part,
      error,
      conflict,
      local_edits,
    }),
  );
  const extraWarnings: string[] = [];
  if (run.extras) {
    const extras = await api.syncExtras({
      force: run.force,
      ...(run.project && { project: run.project.root }),
    });
    for (const e of extras.extras) {
      for (const t of e.targets) {
        const error = t.error || t.errors?.join('; ');
        if (error) failures.push({ target: t.target, part: 'extra', extra: e.name, error });
        for (const w of t.warnings ?? []) extraWarnings.push(`${e.name} → ${t.target}: ${w}`);
      }
    }
  }
  if (reviewed) {
    if (run.project) await mcpApi.syncProject(run.project.path, await recheck());
    else await mcpApi.configure({}, await recheck(), true);
  }
  let hookWarnings: string[] | undefined;
  if (reviewedHooks) {
    const revision = await recheckHooks();
    const { plan } = run.project
      ? await hooksApi.syncProject(run.project.path, revision)
      : await hooksApi.configure({}, revision, true);
    hookWarnings = plan?.warnings;
  }
  return {
    resources,
    failures,
    ...(extraWarnings.length > 0 && { extraWarnings }),
    ...(hookWarnings && { hookWarnings }),
    ...(listingError && { listingError }),
  };
}

/** Each independent remedy needed for the skipped skills. */
export function skippedHintKeys(d: DiffTarget) {
  const keys = [];
  if (d.namingSkippedCount) keys.push('sync.skipped.hintNaming' as const);
  if (
    d.items.some((item) => item.skill === '(skill selection)') ||
    (!d.namingSkippedCount && !d.sharedNameSkippedCount && d.skippedCount)
  )
    keys.push('sync.skipped.hintSelection' as const);
  if (d.sharedNameSkippedCount) keys.push('sync.skipped.hintSharedName' as const);
  return keys;
}

/** Reasons the status mark already says; a row shows only the ones that add something. */
const IMPLIED = new Set([
  'sync.row.newLink',
  'sync.row.newCopy',
  'sync.row.updateLink',
  'sync.row.updateCopy',
  'sync.row.prune',
  'sync.row.extraCreate',
  'sync.row.extraUpdate',
  'sync.row.mcp.add',
  'sync.row.mcp.update',
  'sync.row.mcp.remove',
  'sync.row.hooks.add',
  'sync.row.hooks.update',
  'sync.row.hooks.remove',
]);

/** Why a row changes, when its status mark does not already say it. */
export function rowReason(t: (key: string) => string, r: ChangeRow) {
  if (r.text && !IMPLIED.has(r.text)) return t(r.text);
  if (!r.detail) return '';
  if (r.part === 'mcp') return describeMessage(t, r.detail);
  if (r.part === 'hooks') return hookMessage(t, r.detail);
  return r.detail;
}
