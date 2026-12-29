import type { SyncMatrixEntry, Target } from '../../api/client';
import type { api } from '../../api/client';
import { isShared, type MCPMutation } from '../../api/mcp';
import { receivesSkill } from '../sync/syncView';
import { targetFilterPatch, type FilterPatch } from '../../lib/targetFilter';
import {
  defaultsTakeServer,
  followsDefaults,
  keepsFollowing,
  mcpOrder,
  reachOf,
} from '../mcp/mcpView';
import {
  NO_DRAFT,
  entryOf,
  fate,
  isEditable,
  modeOf,
  skillsOn,
  type Dest,
  type Draft,
  type Group,
  type Kind,
  type RelationMap,
  type TargetDraft,
} from './mapModel';

export type TargetPatch = Parameters<typeof api.updateTarget>[1];

const without = <T>(record: Record<string, T>, key: string) => {
  const { [key]: _, ...rest } = record;
  return rest;
};
const isEmpty = (value: object) => Object.values(value).every((x) => x === undefined);

/** Sets one target's draft, dropping what is empty so an undone change is no change. */
function put(draft: Draft, id: string, next: TargetDraft): Draft {
  const clean: TargetDraft = {
    ...next,
    skill: next.skill && !isEmpty(next.skill) ? next.skill : undefined,
    agent: next.agent && !isEmpty(next.agent) ? next.agent : undefined,
  };
  const rest = without(draft.targets, id);
  return { ...draft, targets: isEmpty(clean) ? rest : { ...rest, [id]: clean } };
}

/** These targets and any that write the same Skills folder: set apart, each sync would undo the other. */
export function withSharers(map: RelationMap, dests: Dest[]): Dest[] {
  const ids = new Set(dests.map((d) => d.id));
  for (const dest of dests)
    for (const name of dest.targets[0]?.skillsSharedWith ?? [])
      if (map.byId.has(name)) ids.add(name);
  return map.dests.filter((d) => ids.has(d.id));
}

/** Skills that are off, or link the whole folder, have no filter: what the draft said about one skill goes. */
export function setSkills(draft: Draft, dests: Dest[], on: boolean): Draft {
  return dests.reduce((next, dest) => {
    const saved = skillsOn(dest, NO_DRAFT);
    return put(next, dest.id, {
      ...next.targets[dest.id],
      enabled: on === saved ? undefined : on,
      ...(!on && { skill: undefined }),
    });
  }, draft);
}

/** Picking a mode for a target whose Skills are off also turns them on. */
export function setMode(draft: Draft, dests: Dest[], mode: string): Draft {
  return dests.reduce(
    (next, dest) =>
      put(next, dest.id, {
        ...next.targets[dest.id],
        mode: mode === modeOf(dest, 'skill', NO_DRAFT) ? undefined : mode,
        ...(mode === 'symlink' && { skill: undefined }),
      }),
    setSkills(draft, dests, true),
  );
}

/** Whether one thing can be switched for all of these from here, without editing a pattern someone wrote. */
export function canToggle(map: RelationMap, dests: Dest[], kind: Kind, key: string, draft: Draft) {
  if (kind === 'mcp') {
    const server = map.mcp?.servers[key];
    return (
      !!server &&
      !isShared(server) &&
      !server.disabled &&
      dests.every((d) => d.mcp && defaultsTakeServer([d.mcp], !!server.url))
    );
  }
  if (kind !== 'skill' && kind !== 'agent') return false;
  return dests.every((dest) => {
    if (!isEditable(dest)) return false;
    if (kind === 'skill' && (!skillsOn(dest, draft) || modeOf(dest, kind, draft) === 'symlink'))
      return false;
    const entry = entryOf(map, dest, kind, key, draft);
    return !!entry && targetFilterPatch(entry, dest.targets[0], kind, key) !== null;
  });
}

export function toggle(
  draft: Draft,
  map: RelationMap,
  dests: Dest[],
  kind: Kind,
  key: string,
  on: boolean,
): Draft {
  if (kind === 'mcp') {
    let row = draft.mcp[key] ?? {};
    for (const { mcp, id } of dests) {
      if (!mcp) continue;
      const saved = map.placed.mcp.get(id)?.has(key) ?? false;
      row = on === saved ? without(row, mcp) : { ...row, [mcp]: on };
    }
    const rest = without(draft.mcp, key);
    return { ...draft, mcp: isEmpty(row) ? rest : { ...rest, [key]: row } };
  }
  if (kind !== 'skill' && kind !== 'agent') return draft;
  return dests.reduce((next, dest) => {
    const here = next.targets[dest.id] ?? {};
    const others = put(next, dest.id, { ...here, [kind]: without(here[kind] ?? {}, key) });
    const same = fate(map, dest, kind, key, others).on === on;
    return same ? others : put(next, dest.id, { ...here, [kind]: { ...here[kind], [key]: on } });
  }, draft);
}

/** What saves one target's draft, as its own page would send it. */
export function targetPatch(map: RelationMap, dest: Dest, draft: TargetDraft): TargetPatch {
  const whole: Draft = { ...NO_DRAFT, targets: { [dest.id]: draft } };
  let target: Target = dest.targets[0];
  const patch: TargetPatch = {};
  if (draft.enabled !== undefined) patch.skills_enabled = draft.enabled;
  if (draft.mode !== undefined) patch.mode = draft.mode;
  for (const kind of ['skill', 'agent'] as const) {
    for (const [key, wanted] of Object.entries(draft[kind] ?? {})) {
      const entry: SyncMatrixEntry | undefined = entryOf(map, dest, kind, key, whole);
      // Changed the same way somewhere else since: another switch would undo it.
      if (entry && receivesSkill(entry) === wanted) continue;
      const step: FilterPatch | null =
        (entry && targetFilterPatch(entry, target, kind, key)) || null;
      if (!step) continue;
      // Each name builds on the lists the one before it left.
      target = {
        ...target,
        include: step.include ?? target.include,
        exclude: step.exclude ?? target.exclude,
        agentInclude: step.agent_include ?? target.agentInclude,
        agentExclude: step.agent_exclude ?? target.agentExclude,
      };
      for (const [field, value] of Object.entries(step))
        if (value) patch[field as keyof FilterPatch] = value;
    }
  }
  return patch;
}

/** One save for every MCP server the draft changes. A server that followed the defaults still does when it matches them. */
export function mcpMutations(map: RelationMap, draft: Draft): MCPMutation[] {
  const source = map.mcp;
  if (!source) return [];
  const defaults = source.targets ?? [];
  const order = mcpOrder(source.accounts);
  return Object.entries(draft.mcp).flatMap(([name, wanted]) => {
    const server = source.servers[name];
    if (!server) return [];
    const now = reachOf(server, defaults);
    const next = order.filter((x) => wanted[x] ?? now.includes(x));
    const follow = keepsFollowing(followsDefaults(server), next, defaults, server.disabled);
    return [{ name, server: { ...server, targets: follow ? undefined : next }, replace: true }];
  });
}

export const isDirty = (draft: Draft) => !isEmpty(draft.targets) || !isEmpty(draft.mcp);

/** The separate things a destination's draft changes, each as one text. */
function fieldsOf(dest: Dest, draft: Draft): string[] {
  const { enabled, mode, skill, agent } = draft.targets[dest.id] ?? {};
  const names = (kind: string, row: Record<string, boolean> = {}) =>
    Object.entries(row).map(([key, on]) => `${kind}\t${key}\t${on}`);
  return [
    ...(enabled === undefined ? [] : [`enabled\t${enabled}`]),
    ...(mode === undefined ? [] : [`mode\t${mode}`]),
    ...names('skill', skill),
    ...names('agent', agent),
    ...Object.entries(draft.mcp).flatMap(([server, row]) =>
      dest.mcp && row[dest.mcp] !== undefined ? [`mcp\t${server}\t${row[dest.mcp]}`] : [],
    ),
  ];
}
export const isChanged = (dest: Dest, draft: Draft) => fieldsOf(dest, draft).length > 0;

/** Changes as the map shows them: one press on a card of nine targets is one. */
export const countDraft = (groups: Group[], draft: Draft) =>
  new Set(
    groups.flatMap((g) => g.dests.flatMap((d) => fieldsOf(d, draft).map((f) => `${g.id}\t${f}`))),
  ).size;

/**
 * The targets a shared card still stands for, and the ones changed apart from it. `alone` holds the
 * ones picked out by hand; one set back to what the rest have is part of the card again.
 */
export function splitGroup(group: Group, alone: ReadonlySet<string>, draft: Draft) {
  const same = (d: Dest) => fieldsOf(d, draft).sort().join('\n');
  const base = group.dests.find((d) => !alone.has(d.id));
  const apart = group.dests.filter((d) => alone.has(d.id) && base && same(d) !== same(base));
  return { together: group.dests.filter((d) => !apart.includes(d)), apart };
}

/**
 * `alone` after a change: with the targets it reached on a card that others on it did not follow.
 * That is the one taken out of its card, and any target that writes the same folder, wherever it is.
 */
export function changedAlone(
  groups: Group[],
  alone: ReadonlySet<string>,
  was: Draft,
  now: Draft,
): ReadonlySet<string> {
  const next = new Set(alone);
  for (const { dests } of groups) {
    const same = (d: Dest) => fieldsOf(d, was).join('\n') === fieldsOf(d, now).join('\n');
    // The last ones nobody has changed apart keep standing for the card.
    if (dests.some((d) => same(d) && !alone.has(d.id)))
      dests.filter((d) => !same(d)).forEach((d) => next.add(d.id));
  }
  return next;
}

/** A line of config.yaml that saving changes, and where it sits. */
export interface ConfigLine {
  at: string;
  was: string;
  now: string;
}

const list = (key: string, values: readonly string[] | undefined) =>
  values?.length ? `${key}: [${values.join(', ')}]` : '';

export function configLines(map: RelationMap, draft: Draft): ConfigLine[] {
  const lines: ConfigLine[] = [];
  for (const [id, part] of Object.entries(draft.targets)) {
    const dest = map.byId.get(id);
    if (!dest) continue;
    const target = dest.targets[0];
    const patch = targetPatch(map, dest, part);
    const line = (section: string, was: string, now: string) =>
      lines.push({ at: `targets › ${id} › ${section}`, was, now });
    if (patch.skills_enabled !== undefined)
      line(
        'skills',
        patch.skills_enabled ? 'enabled: false' : '',
        patch.skills_enabled ? '' : 'enabled: false',
      );
    if (patch.mode) line('skills', `mode: ${target.mode}`, `mode: ${patch.mode}`);
    if (patch.include)
      line('skills', list('include', target.include), list('include', patch.include));
    if (patch.exclude)
      line('skills', list('exclude', target.exclude), list('exclude', patch.exclude));
    if (patch.agent_include)
      line('agents', list('include', target.agentInclude), list('include', patch.agent_include));
    if (patch.agent_exclude)
      line('agents', list('exclude', target.agentExclude), list('exclude', patch.agent_exclude));
  }
  for (const { name, server } of mcpMutations(map, draft)) {
    const was = map.mcp?.servers[name!].targets;
    lines.push({
      at: `mcp › servers › ${name}`,
      was: was ? `targets: [${was.join(', ')}]` : '',
      now: server!.targets ? `targets: [${server!.targets.join(', ')}]` : '',
    });
  }
  return lines;
}

export interface SaveCalls {
  updateTarget: (name: string, patch: TargetPatch) => Promise<unknown>;
  saveMCP: (mutations: MCPMutation[]) => Promise<unknown>;
}

/**
 * Saves a draft: one request per target, then MCP in one. It stops at the first refusal, and
 * `left` holds what was not saved, so nothing the user asked for is dropped.
 */
export async function saveDraft(
  map: RelationMap,
  draft: Draft,
  calls: SaveCalls,
): Promise<{ left: Draft; error?: unknown }> {
  let left = draft;
  try {
    for (const [id, part] of Object.entries(draft.targets)) {
      const dest = map.byId.get(id);
      if (dest) await calls.updateTarget(id, targetPatch(map, dest, part));
      left = { ...left, targets: without(left.targets, id) };
    }
    const mutations = mcpMutations(map, draft);
    if (mutations.length > 0) await calls.saveMCP(mutations);
    return { left: NO_DRAFT };
  } catch (error) {
    return { left, error };
  }
}
