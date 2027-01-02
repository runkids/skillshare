import { targetDisplay } from '../../lib/targetDisplay';
import type {
  AvailableTarget,
  Extra,
  Project,
  Skill,
  SyncMatrixEntry,
  Target,
} from '../../api/client';
import type { HookEntry, HookProject } from '../../api/hooks';
import type { MCPServer } from '../../api/mcp';
import type { PluginPackage } from '../../api/plugins';
import { shortenHome } from '../../lib/paths';
import {
  formatAgentDisplayName,
  formatSkillDisplayName,
  formatTrackedRepoName,
} from '../../lib/resourceNames';
import { parseRemoteURL } from '../../lib/parseRemoteURL';
import { repoOf } from '../../lib/resourceGrouping';
import { resolveSource } from '../SourceBadge';
import { mcpClient, projectReach, reachOf } from '../mcp/mcpView';
import { targetOf } from '../extras/TargetMark';
import { baseName } from '../projects/projectView';
import { receivesSkill } from '../sync/syncView';

/** The middle column, top to bottom. */
export const KINDS = ['skill', 'agent', 'extra', 'mcp', 'hooks', 'plugin'] as const;
export type Kind = (typeof KINDS)[number];
/** Kinds that go everywhere unless a filter stops them, so what is missing is worth saying. */
export const isFiltered = (kind: Kind): kind is 'skill' | 'agent' =>
  kind === 'skill' || kind === 'agent';

/** One skill, agent, extra, MCP server, hook or plugin. */
export interface Item {
  key: string;
  name: string;
  /** The repository a skill or agent came from; absent for one made here. */
  from?: string;
}

/** A card on the right: a target, a whole project, or an Agent or folder that is no target. */
export interface Dest {
  id: string;
  name: string;
  path: string;
  type: 'target' | 'account' | 'project' | 'other' | 'folder';
  /** The target behind it; a project has one for each of its tools' folders. */
  targets: Target[];
  /** Its name in the MCP list. Absent when MCP cannot be set for it here. */
  mcp?: string;
}

/** Why something does or does not reach a destination. */
export interface Fate {
  on: boolean;
  /**
   * all: symlink mode links the whole folder. off: Skills are off here. own: its own name is
   * excluded. pattern: a pattern excludes it. miss: no include pattern takes it. limited: the
   * skill names other targets. skipped: sync leaves it out.
   */
  why?: 'all' | 'off' | 'own' | 'pattern' | 'miss' | 'limited' | 'skipped' | 'none';
  /** The pattern that excludes it, or the targets it names. */
  detail?: string;
}

/** What the user asks for and has not saved: the wanted state, so it reads the same before and after a save. */
export interface TargetDraft {
  enabled?: boolean;
  mode?: string;
  skill?: Record<string, boolean>;
  agent?: Record<string, boolean>;
}
export interface Draft {
  targets: Record<string, TargetDraft>;
  /** Per server, the Agents switched on or off. */
  mcp: Record<string, Record<string, boolean>>;
}
export const NO_DRAFT: Draft = { targets: {}, mcp: {} };

export interface MCPSource {
  targets: string[] | null;
  servers: Record<string, MCPServer>;
  projects?: Parameters<typeof projectReach>[0]['projects'];
  accounts?: Record<string, { agent: string; configDir: string }>;
}

export interface MapInput {
  targets: Target[];
  matrix: SyncMatrixEntry[];
  skills: Skill[];
  extras: Extra[];
  /** Extras give their project by name; this has its folder. */
  projects?: Pick<Project, 'name' | 'path' | 'missing'>[];
  known: AvailableTarget[];
  mcp?: MCPSource;
  mcpPaths?: Record<string, string>;
  hooks?: { entries: Record<string, HookEntry>; projects?: Record<string, HookProject> };
  plugins?: Record<string, PluginPackage>;
}

export interface RelationMap {
  items: Record<Kind, Item[]>;
  dests: Dest[];
  byId: Map<string, Dest>;
  /** `target\tkind\tskill` → what the filters decide for it. */
  matrix: Map<string, SyncMatrixEntry>;
  /** What the filters would decide for targets the matrix leaves out: Skills off, or symlink mode. */
  previews: Map<string, SyncMatrixEntry>;
  /** The destination a synced file belongs to, by the extra's target path. */
  byPath: Map<string, string>;
  /** Kind → destination → what goes there, for the kinds without filters. */
  placed: Record<'extra' | 'mcp' | 'hooks' | 'plugin', Map<string, Map<string, string>>>;
  mcp?: MCPSource;
}

const entryKey = (target: string, kind: 'skill' | 'agent', key: string) =>
  `${target}\t${kind}\t${key}`;
const byEntry = (entries: SyncMatrixEntry[]) =>
  new Map(entries.map((e) => [entryKey(e.target, e.kind ?? 'skill', e.skill), e]));
export const withPreviews = (map: RelationMap, entries: SyncMatrixEntry[]): RelationMap =>
  entries.length > 0 ? { ...map, previews: byEntry(entries) } : map;
const byName = (a: Item, b: Item) => a.name.localeCompare(b.name);

function put(map: Map<string, Map<string, string>>, dest: string, key: string, note = '') {
  const here = map.get(dest) ?? new Map<string, string>();
  if (!here.has(key)) here.set(key, note);
  map.set(dest, here);
}

/** Everything the map shows, read from what the pages of each kind already load. */
export function relationMap(input: MapInput): RelationMap {
  const dests: Dest[] = [];
  const byId = new Map<string, Dest>();
  const add = (dest: Dest) => {
    dests.push(dest);
    byId.set(dest.id, dest);
    return dest;
  };
  const project = (root: string) =>
    byId.get(`project:${root}`) ??
    add({
      id: `project:${root}`,
      name: baseName(root),
      path: shortenHome(root),
      type: 'project',
      targets: [],
    });

  const own = input.targets
    .filter((tg) => !tg.project)
    .sort((a, b) => a.name.localeCompare(b.name));
  const accounts = input.mcp?.accounts ?? {};
  const clients = new Set(Object.keys(input.mcpPaths ?? {}));
  for (const tg of own) {
    const client = accounts[tg.name] ? tg.name : mcpClient(tg.name);
    add({
      id: tg.name,
      name: targetDisplay(tg.name),
      path: shortenHome(tg.configDir || tg.path),
      type: tg.agent ? 'account' : 'target',
      targets: [tg],
      ...((accounts[tg.name] || clients.has(client)) && { mcp: client }),
    });
  }
  // The API walks a map: without an order of their own, a project's card would change between requests.
  for (const tg of [...input.targets].sort((a, b) => a.name.localeCompare(b.name)))
    if (tg.project) project(tg.project).targets.push(tg);
  // Two projects may share a name when one folder is not on this machine; the extras are the other's.
  const projectRoots = new Map(
    (input.projects ?? []).filter((p) => !p.missing).map((p) => [p.name, p.path]),
  );
  // MCP, hooks and plugins name Agents, which need not be targets here. Two targets can share one MCP file.
  const agents = (name: string): Dest[] => {
    const found = dests.filter((d) => d.id === name || d.mcp === name);
    return found.length > 0
      ? found
      : [
          add({
            id: name,
            name: targetDisplay(name),
            path: shortenHome(input.mcpPaths?.[name] ?? ''),
            type: 'other',
            targets: [],
            ...(clients.has(name) && { mcp: name }),
          }),
        ];
  };
  const placeAll = (map: Map<string, Map<string, string>>, name: string, key: string) =>
    agents(name).forEach((dest) => put(map, dest.id, key));

  const placed: RelationMap['placed'] = {
    extra: new Map(),
    mcp: new Map(),
    hooks: new Map(),
    plugin: new Map(),
  };
  const byPath = new Map<string, string>();
  for (const extra of input.extras) {
    for (const tg of extra.targets) {
      const note = tg.extension || tg.mode;
      const at = shortenHome(tg.path);
      if (extra.project) {
        const dest = project(projectRoots.get(extra.project) ?? extra.project);
        byPath.set(tg.path, dest.id);
        put(placed.extra, dest.id, extra.name, note);
        continue;
      }
      const tool = own.find((x) => x.configDir && within(tg.path, x.configDir))?.name;
      const known = tool ?? targetOf(tg.path, input.known);
      const dest = known
        ? (byId.get(known) ?? agents(known)[0])
        : (byId.get(`folder:${at}`) ??
          add({
            id: `folder:${at}`,
            name: baseName(tg.path),
            path: at,
            type: 'folder',
            targets: [],
          }));
      byPath.set(tg.path, dest.id);
      put(placed.extra, dest.id, extra.name, note);
    }
  }
  const servers = Object.entries(input.mcp?.servers ?? {});
  for (const [name, server] of servers) {
    // A disabled entry turns the server off where it goes.
    if (server.global === false || server.disabled) continue;
    for (const client of reachOf(server, input.mcp?.targets ?? []))
      placeAll(placed.mcp, client, name);
  }
  // The global servers a project also loads come through the Agent, so only its own and the shared ones are its line.
  for (const root of Object.keys(input.mcp?.projects ?? {})) {
    const reach = projectReach({ ...input.mcp!, targets: input.mcp!.targets ?? [] }, root);
    for (const server of [...reach.shared, ...reach.own])
      if (server.targets.length > 0) put(placed.mcp, project(root).id, server.name);
  }
  for (const [name, hook] of Object.entries(input.hooks?.entries ?? {})) {
    if (hook.enabled === false) continue;
    for (const target of Object.keys(hook.bindings)) placeAll(placed.hooks, target, name);
  }
  for (const [root, { entries }] of Object.entries(input.hooks?.projects ?? {}))
    for (const [name, hook] of Object.entries(entries ?? {}))
      if (hook.enabled !== false && Object.keys(hook.bindings).length > 0)
        put(placed.hooks, project(root).id, name);
  for (const [name, plugin] of Object.entries(input.plugins ?? {}))
    for (const [target, binding] of Object.entries(plugin.bindings))
      if (binding && binding.sync !== false) placeAll(placed.plugin, target, name);

  const listed = (names: Iterable<string>) =>
    [...new Set(names)].map((key) => ({ key, name: key })).sort(byName);
  const resources = (kind: 'skill' | 'agent') =>
    input.skills
      .filter((s) => s.kind === kind && !s.disabled)
      .map((s) => ({
        key: s.flatName,
        name:
          kind === 'agent'
            ? formatAgentDisplayName(s.flatName)
            : (s.isInRepo ? formatTrackedRepoName : formatSkillDisplayName)(
                s.relPath || s.flatName,
              ),
        ...(resolveSource(s.type, s.isInRepo) !== 'local' && {
          from: repoOf(s) ?? s.repoKey ?? s.source ?? s.type,
        }),
      }))
      .sort(byName);
  const placedNames = (kind: 'mcp' | 'hooks') =>
    [...placed[kind].values()].flatMap((here) => [...here.keys()]);

  const order: Dest['type'][] = ['target', 'account', 'other', 'folder', 'project'];
  dests.sort((a, b) => order.indexOf(a.type) - order.indexOf(b.type));
  return {
    items: {
      skill: resources('skill'),
      agent: resources('agent'),
      extra: listed(input.extras.map((e) => e.name)),
      mcp: listed([...servers.map(([name]) => name), ...placedNames('mcp')]),
      hooks: listed([...Object.keys(input.hooks?.entries ?? {}), ...placedNames('hooks')]),
      plugin: listed(Object.keys(input.plugins ?? {})),
    },
    dests,
    byId,
    matrix: byEntry(input.matrix),
    previews: new Map(),
    byPath,
    placed,
    mcp: input.mcp,
  };
}

const plain = (path: string) => path.replaceAll('\\', '/').replace(/\/+$/, '');
export const within = (path: string, dir: string) => `${plain(path)}/`.startsWith(`${plain(dir)}/`);

/* ── Where things come from ── */

/** The left column, top to bottom: repositories, what was made here, and the settings file. */
export const SOURCES = ['repos', 'local', 'config'] as const;
export type Source = (typeof SOURCES)[number];

const cameFrom = (map: RelationMap, kind: Kind) => map.items[kind].filter((item) => item.from);

// Only skills and agents can come from either source. Keep the full map for edits and sync.
export function forSource(map: RelationMap, source?: Source): RelationMap {
  if (!source || source === 'config') return map;
  const matches = (item: Item) => !!item.from === (source === 'repos');
  return {
    ...map,
    items: {
      ...map.items,
      skill: map.items.skill.filter(matches),
      agent: map.items.agent.filter(matches),
    },
  };
}

/** The kinds each source brings. One that brings nothing is left off the map. */
export function feedsOf(map: RelationMap): Record<Source, Kind[]> {
  return {
    repos: KINDS.filter((kind) => cameFrom(map, kind).length > 0),
    // Skills, agents and extras are made in the source folders, so that is where an empty kind starts.
    local: ['skill', 'agent', 'extra'],
    config: ['mcp', 'hooks', 'plugin'],
  };
}

/** A repository as people name it: a tracked folder without its mark, a URL as owner and name. */
const repoName = (from: string) =>
  from.startsWith('_')
    ? formatTrackedRepoName(from)
    : ((parseRemoteURL(from) ?? parseRemoteURL(`https://${from}`))?.ownerRepo ?? from);

/** The repositories things came from, with how many each brought, the largest first. */
export function reposOf(map: RelationMap): { name: string; count: number }[] {
  const counts = new Map<string, { name: string; count: number }>();
  for (const kind of KINDS)
    for (const item of cameFrom(map, kind)) {
      // One repository whatever the case: an install's key is lowercased, a tracked folder is not.
      const name = repoName(item.from!);
      const key = name.toLowerCase();
      const seen = counts.get(key);
      counts.set(key, {
        name: seen && seen.name !== key ? seen.name : name,
        count: (seen?.count ?? 0) + 1,
      });
    }
  return [...counts.values()].sort((a, b) => b.count - a.count || a.name.localeCompare(b.name));
}

/** How many things a source brings. */
export function broughtBy(map: RelationMap, source: Source): number {
  if (source === 'repos') return reposOf(map).reduce((sum, repo) => sum + repo.count, 0);
  const { items } = forSource(map, source);
  return feedsOf(map)[source].reduce((sum, kind) => sum + items[kind].length, 0);
}

/* ── One destination, with the draft on top ── */

const main = (dest: Dest): Target | undefined => dest.targets[0];
const draftOf = (dest: Dest, draft: Draft) => draft.targets[dest.id];

export const isEditable = (dest: Dest) => dest.type === 'target' || dest.type === 'account';
export const skillsOn = (dest: Dest, draft: Draft) =>
  draftOf(dest, draft)?.enabled ?? dest.targets.some((tg) => tg.skillsEnabled !== false);
export const modeOf = (dest: Dest, kind: 'skill' | 'agent', draft: Draft) =>
  kind === 'skill'
    ? (draftOf(dest, draft)?.mode ?? main(dest)?.mode ?? 'merge')
    : (main(dest)?.agentMode ?? 'merge');

/** Whether a kind can go to a destination at all. */
export function fits(map: RelationMap, kind: Kind, dest: Dest): boolean {
  if (kind === 'skill') return dest.targets.length > 0;
  if (kind === 'agent') return dest.targets.some((tg) => tg.agentPath);
  if (kind === 'mcp') return !!dest.mcp || map.placed.mcp.has(dest.id);
  return map.placed[kind].has(dest.id);
}

/** The matrix entry of the first of a project's folders that takes it, or the first one's reason. */
export function entryOf(
  map: RelationMap,
  dest: Dest,
  kind: 'skill' | 'agent',
  key: string,
  draft: Draft,
) {
  const entries = dest.targets
    .map((tg) => map.matrix.get(entryKey(tg.name, kind, key)))
    .filter((e) => e !== undefined);
  const entry = entries.find(receivesSkill) ?? entries[0];
  // Skills are off or link the whole folder in the saved settings, and the draft changes that: the
  // filters count again, as the server works them out.
  return kind === 'skill' && needsPreview(dest, draft)
    ? map.previews.get(entryKey(dest.id, kind, key))
    : entry;
}

function filteredFate(entry: SyncMatrixEntry | undefined): Fate {
  switch (entry?.status) {
    case 'synced':
      return { on: true };
    case 'excluded':
      return { on: false, why: 'pattern', detail: entry.reason };
    case 'not_included':
      return { on: false, why: 'miss' };
    case 'skill_target_mismatch':
      return { on: false, why: 'limited', detail: entry.reason };
    case 'skipped':
      return { on: false, why: 'skipped' };
    default:
      return entry && receivesSkill(entry) ? { on: true, why: 'all' } : { on: false, why: 'none' };
  }
}

/** Whether one thing reaches a destination, and what stops it. */
export function fate(map: RelationMap, dest: Dest, kind: Kind, key: string, draft: Draft): Fate {
  if (!isFiltered(kind)) {
    const wanted = kind === 'mcp' && dest.mcp ? draft.mcp[key]?.[dest.mcp] : undefined;
    const on = wanted ?? map.placed[kind].get(dest.id)?.has(key) ?? false;
    return on ? { on } : { on, why: 'none' };
  }
  if (kind === 'skill' && !skillsOn(dest, draft)) return { on: false, why: 'off' };
  if (kind === 'skill' && modeOf(dest, kind, draft) === 'symlink') return { on: true, why: 'all' };
  const wanted = draftOf(dest, draft)?.[kind]?.[key];
  if (wanted !== undefined) return wanted ? { on: true } : { on: false, why: 'own' };
  const entry = entryOf(map, dest, kind, key, draft);
  // Still on its way from the server.
  if (!entry && kind === 'skill' && needsPreview(dest, draft)) return { on: true };
  return filteredFate(entry);
}
/** Whether the draft needs the server to work out this target's filters. */
export const needsPreview = (dest: Dest, draft: Draft) => {
  const tg = main(dest);
  return (
    !!tg &&
    isEditable(dest) &&
    (tg.skillsEnabled === false || tg.mode === 'symlink') &&
    skillsOn(dest, draft) &&
    modeOf(dest, 'skill', draft) !== 'symlink'
  );
};

const reaches = (map: RelationMap, dest: Dest, kind: Kind, key: string, draft: Draft) =>
  fate(map, dest, kind, key, draft).on;
/** The names of one kind that go to a destination. */
export const taken = (map: RelationMap, dest: Dest, kind: Kind, draft: Draft) =>
  map.items[kind].filter((item) => reaches(map, dest, kind, item.key, draft));
export const missing = (map: RelationMap, dest: Dest, kind: Kind, draft: Draft) =>
  fits(map, kind, dest)
    ? map.items[kind].filter((item) => !reaches(map, dest, kind, item.key, draft))
    : [];
/**
 * How many destinations get one thing, of those that could, and which do not. A skill read from
 * another target's folder counts: the tool has it, though nothing is synced to it.
 */
export function spread(map: RelationMap, kind: Kind, key: string, draft: Draft) {
  const able = map.dests.filter((d) => fits(map, kind, d));
  const has = able.filter(
    (d) =>
      reaches(map, d, kind, key, draft) ||
      (kind === 'skill' && readsOf(map, [d], draft, key).length > 0),
  );
  return { to: has.length, of: able.length, has, not: able.filter((d) => !has.includes(d)) };
}

/** A skill that some destinations do not have, told by the shorter of the two lists. */
export interface Uneven {
  item: Item;
  /** Whether `who` are those that have it; otherwise they are those that do not. */
  only: boolean;
  who: Dest[];
  of: number;
}
/** The skills that not every destination has: the ones that set the fewest apart first. */
export function unevenSkills(map: RelationMap, draft: Draft): Uneven[] {
  const at = new Map(map.dests.map((d, i) => [d, i]));
  return map.items.skill
    .flatMap((item) => {
      const { has, not, of } = spread(map, 'skill', item.key, draft);
      const only = has.length <= not.length;
      return not.length > 0 ? [{ item, only, who: only ? has : not, of }] : [];
    })
    .sort(
      (a, b) =>
        a.who.length - b.who.length ||
        Number(b.only) - Number(a.only) ||
        (at.get(a.who[0]) ?? 0) - (at.get(b.who[0]) ?? 0),
    );
}

/** A skills folder of other targets that a tool reads besides what is synced to it. */
export interface Read {
  path: string;
  /** The target the folder is named after, first, and the others that sync to it. */
  from: Dest[];
  /** Which of the targets asked about read it. */
  by: Dest[];
  /** The skills they find only there: not the ones synced to them. */
  items: Item[];
}
/** What these targets read from other targets' folders, as the draft leaves them; `key` asks about one skill. */
export function readsOf(map: RelationMap, who: Dest[], draft: Draft, key?: string): Read[] {
  const folder = (dest: Dest) => plain(shortenHome(main(dest)?.path ?? ''));
  const items = key === undefined ? map.items.skill : [{ key, name: key }];
  const reads = new Map<string, Read>();
  for (const dest of who) {
    if (!isEditable(dest)) continue;
    // The draft may turn a source on or off; one that is off gives nothing.
    const { skillsReadFrom = [], skillsReadFromOff = [] } = main(dest) ?? {};
    for (const name of [...skillsReadFrom, ...skillsReadFromOff]) {
      const from = map.byId.get(name);
      if (!from) continue;
      // Skills the draft turns on go to that same folder, so it is no longer another one.
      if (skillsOn(dest, draft) && folder(from) === folder(dest)) continue;
      const found = items.filter(
        (item) =>
          reaches(map, from, 'skill', item.key, draft) &&
          !reaches(map, dest, 'skill', item.key, draft),
      );
      if (found.length === 0) continue;
      const path = folder(from);
      const read = reads.get(path) ?? { path, from: [], by: [], items: [] };
      // The shared folder is known as universal's, whoever else writes there.
      if (!read.from.includes(from)) read.from[from.id === 'universal' ? 'unshift' : 'push'](from);
      if (!read.by.includes(dest)) read.by.push(dest);
      read.items = [...new Set([...read.items, ...found])];
      reads.set(path, read);
    }
  }
  return [...reads.values()];
}

/* ── Cards ── */

/** Up to this many destinations each have a card; past it, those set up the same share one. */
const ALONE_UP_TO = 7;
const TROUBLE = ['broken', 'conflict', 'not exist'];

function setup(map: RelationMap, dest: Dest): string {
  const tg = main(dest);
  // A project keeps its own card, and so does a target with a problem to see to.
  if (!isEditable(dest) || !tg || TROUBLE.includes(tg.status)) return dest.id;
  return JSON.stringify([
    tg.skillsEnabled !== false,
    tg.mode,
    [...tg.include].sort(),
    [...tg.exclude].sort(),
    tg.agentPath ? [tg.agentMode, tg.agentInclude ?? [], tg.agentExclude ?? []] : null,
    !!dest.mcp,
    KINDS.map((kind) => {
      // The filters name what they leave out, but a skill can also name its targets.
      const gone = isFiltered(kind)
        ? missing(map, dest, kind, NO_DRAFT)
        : taken(map, dest, kind, NO_DRAFT);
      return gone.map((item) => item.key);
    }),
    // Only a target that finds more there: most tools read a shared folder and get it all synced anyway.
    readsOf(map, [dest], NO_DRAFT).map((read) => read.path),
  ]);
}

export interface Group {
  /** The first destination on the card, which names it. */
  id: string;
  dests: Dest[];
}

export function groupDests(map: RelationMap): Group[] {
  const groups = new Map<string, Group>();
  for (const dest of map.dests) {
    const key = map.dests.length > ALONE_UP_TO ? setup(map, dest) : dest.id;
    const group = groups.get(key);
    if (group) group.dests.push(dest);
    else groups.set(key, { id: dest.id, dests: [dest] });
  }
  // A card stands level with the kinds it takes, so fewer lines cross: one that takes only skills
  // goes to the top, one that takes only what is lower in the library to the bottom. Cards level
  // with each other keep the order of the config.
  // A tool that could take MCP servers and has none draws no line, so it does not count.
  const takes = (kind: Kind, dest: Dest) =>
    kind === 'mcp' ? map.placed.mcp.has(dest.id) : fits(map, kind, dest);
  const level = (group: Group) => {
    const taken = KINDS.flatMap((kind, i) =>
      group.dests.some((dest) => takes(kind, dest)) ? [i] : [],
    );
    return taken.reduce((sum, i) => sum + i, 0) / Math.max(1, taken.length);
  };
  const levels = new Map([...groups.values()].map((group) => [group, level(group)]));
  return [...groups.values()].sort((a, b) => levels.get(a)! - levels.get(b)!);
}
