import type {
  HookChange,
  HookEntry,
  HookExternalRule,
  HookFile,
  HookInventory,
  HookProblem,
  HookRunStats,
  HookRuns,
  NativeHook,
  NativeList,
} from '../../api/hooks';
import type { HookCatalog } from './hookCatalog';
import { commandScriptStem, eventHasMatcher } from './hookCatalog';
import { eventSlot, SLOTS, type Slot } from './hookMoments';
import { narrows, runsOf } from './hookTimeline';
import {
  agentOfKey,
  fileName,
  hookAccounts,
  hookRoots,
  isCodeAgent,
  ownerRoot,
  scopeEntries,
  scopePaths,
  scopePlan,
  scopeProblems,
  syncState,
} from './hooksView';

/**
 * `live`: in the Agent's file now. `wait`: in the source, written by the next sync. `leaving`: still
 * in the file, removed by the next sync. `off`: disabled. `held`: in the source, but sync leaves it
 * out or refuses it.
 */
export type HookState = 'live' | 'wait' | 'leaving' | 'off' | 'held';

/** One command on one event of one target, or one code file. */
export interface ModelHook {
  id: string;
  owner: string;
  /** The target: an Agent, or one account of it. */
  key: string;
  agent: string;
  slot: Slot;
  /** The Agent's own event name; a code file's name for a code Agent. */
  event: string;
  /** Blank when it runs every time. */
  matcher: string;
  /** The command's own `if`, which also makes it run for some calls only. */
  cond?: string;
  command: string;
  state: HookState;
  path: string;
  files: HookFile[];
  fresh: boolean;
  /** Why sync leaves it out. */
  reason?: string;
  native?: NativeHook;
}

/** One Skillshare hook, or everything one program wrote in one scope. */
export interface HookOwner {
  id: string;
  name: string;
  /** Kept in this config; `other` is one another Skillshare config keeps. */
  mine: boolean;
  other: boolean;
  /** The project root it belongs to; undefined for the global files. */
  project?: string;
  entry?: HookEntry;
  note: string;
  off: boolean;
  problem?: HookProblem;
  conflicts: HookChange[];
  /** What a file holds in place of a conflicting hook; shown with it instead of as somebody else's. */
  conflicting: ModelHook[];
  /** The rules that together name every hook of this program. */
  rules?: HookExternalRule[];
  /** The hooks.external rules that keep all of them off the page. */
  hidden?: HookExternalRule[];
  /** The hooks.blocked rules, once they name all of them. */
  blocked?: HookExternalRule[];
  hooks: ModelHook[];
  runs?: HookRunStats;
}

export interface HooksModel {
  owners: HookOwner[];
  /** The owners' hooks, each once. */
  hooks: ModelHook[];
}

const ownerId = (project: string | undefined, name: string) => `hook:${project ?? ''}:${name}`;

/** Agents that read a command's own `if`; elsewhere the field is not known to narrow anything. */
const IF_AGENTS = new Set(['claude', 'muse']);

/** An entry's own hooks on one target, as the source says they will be written. */
function sourceHooks(
  entry: HookEntry,
  key: string,
  agent: string,
  catalog: HookCatalog | undefined,
): Pick<ModelHook, 'slot' | 'event' | 'matcher' | 'cond' | 'command'>[] {
  const binding = entry.bindings[key] ?? {};
  if (agent === 'git')
    return Object.values(binding.commands ?? {}).flatMap((c) =>
      c.events.map((event) => ({ slot: 'git' as const, event, matcher: '', command: c.command })),
    );
  if (isCodeAgent(agent)) return [{ slot: 'code', event: '', matcher: '', command: '' }];
  return Object.entries(binding.events ?? {}).flatMap(([event, list]) =>
    runsOf(list, IF_AGENTS.has(agent)).map((run) => ({
      slot: eventSlot(catalog, agent, event),
      event,
      matcher:
        eventHasMatcher(catalog, agent, event) && narrows(run.matcher) ? run.matcher.trim() : '',
      cond: run.cond.trim() || undefined,
      command: run.command,
    })),
  );
}

const distinct = (rules: HookExternalRule[]) => [
  ...new Map(rules.map((r) => [JSON.stringify(r), r])).values(),
];

const bySlot = (a: ModelHook, b: ModelHook) => SLOTS.indexOf(a.slot) - SLOTS.indexOf(b.slot);

/**
 * Everything that hooks into an Agent, by who wrote it: the source's own hooks and what the Agents'
 * files hold now. A Skillshare hook that is in place shows what its file really runs; one that is
 * not shows what sync would write.
 */
export function hooksModel(
  data: HookInventory,
  native: NativeList | undefined,
  catalog: HookCatalog | undefined,
  runs?: HookRuns,
): HooksModel {
  const accounts = hookAccounts(data.targets);
  const owners = new Map<string, HookOwner>();
  const rows = new Map<string, NativeHook[]>();
  for (const row of native?.hooks ?? []) rows.set(row.group, [...(rows.get(row.group) ?? []), row]);

  const fromNative = (row: NativeHook, owner: string, state: HookState): ModelHook => {
    const agent = agentOfKey(accounts, row.target);
    const event = row.event ?? row.source ?? fileName(row.path);
    const matcher = (row.matcher ?? '').trim();
    return {
      id: row.id,
      owner,
      key: row.target,
      agent,
      slot: row.event ? eventSlot(catalog, agent, row.event) : 'code',
      event,
      matcher: narrows(matcher) && eventHasMatcher(catalog, agent, event) ? matcher : '',
      cond: (IF_AGENTS.has(agent) && row.condition?.trim()) || undefined,
      command: (row.commands ?? []).join('\n') || row.type || '',
      state,
      path: row.path,
      files: row.files ?? [],
      fresh: Boolean(row.new) && Boolean(native?.recorded),
      native: row,
    };
  };

  for (const project of [undefined, ...hookRoots(data)]) {
    const plan = scopePlan(data, project);
    const problems = scopeProblems(data, project);
    const paths = scopePaths(data, project);
    for (const [name, entry] of Object.entries(scopeEntries(data, project))) {
      const id = ownerId(project, name);
      const written = rows.get(id) ?? [];
      const changes = (plan?.changes ?? []).filter((c) => c.name === name);
      const off = entry.enabled === false;
      const hooks = Object.keys(entry.bindings ?? {}).flatMap((key): ModelHook[] => {
        const agent = agentOfKey(accounts, key);
        const sync = syncState(plan, name, key);
        const here = written.filter((r) => r.target === key);
        const settled = sync === 'synced' || sync === 'none';
        if (!off && !problems[name] && settled && here.length > 0)
          return here.map((r) => fromNative(r, id, 'live'));
        const change = changes.find((c) => c.target === key);
        // Only ownership left to record: the file already holds the hook, so nothing is waiting to run.
        const claims = changes.every((c) => c.target !== key || c.action === 'adopt');
        const state: HookState = off
          ? 'off'
          : problems[name] || sync === 'inactive'
            ? 'held'
            : (sync === 'pending' && !claims) ||
                sync === 'conflict' ||
                (sync === 'none' && native && agent !== 'git')
              ? 'wait'
              : 'live';
        const path = change?.path || paths[agent] || '';
        return sourceHooks(entry, key, agent, catalog).map((h, i) => ({
          ...h,
          event: h.event || fileName(path) || name,
          id: `${id}:${key}:${i}`,
          owner: id,
          key,
          agent,
          state,
          path,
          files: [],
          fresh: false,
          reason: change?.inactiveReason || change?.message,
        }));
      });
      // Targets the entry no longer names, whose files still hold it.
      const keys = new Set(Object.keys(entry.bindings ?? {}));
      const leaving = written
        .filter((r) => !keys.has(r.target))
        .map((r) => fromNative(r, id, 'leaving'));
      owners.set(id, {
        id,
        name,
        mine: true,
        other: false,
        project,
        entry,
        note: entry.description ?? '',
        off,
        problem: problems[name],
        conflicts: changes.filter((c) => c.action === 'conflict'),
        conflicting: [],
        hooks: [...hooks, ...leaving].sort(bySlot),
        runs: runs?.groups[id],
      });
    }
  }

  for (const [id, list] of rows) {
    if (owners.has(id)) continue;
    const first = list[0];
    const mine = Boolean(first.entry) && !first.other;
    // A blocked hook in a linked file or a folder: sync will not touch it, and the plan says why.
    const stays = (r: NativeHook) =>
      r.blocked &&
      scopePlan(data, r.project)?.changes.find(
        (c) => c.blocked && c.action === 'inactive' && c.target === r.target && c.path === r.path,
      );
    owners.set(id, {
      id,
      name: first.entry || first.program || first.source || first.type || fileName(first.path),
      mine,
      other: Boolean(first.other),
      project: first.project,
      note: '',
      off: false,
      conflicts: [],
      conflicting: [],
      rules: distinct(list.flatMap((r) => r.rule ?? [])),
      hidden: list.every((r) => r.hidden) ? distinct(list.map((r) => r.hidden!)) : undefined,
      blocked: list.every((r) => r.blocked) ? distinct(list.map((r) => r.blocked!)) : undefined,
      // One of ours that is not in the source any more goes with the next sync.
      hooks: list
        .map((r) => {
          const kept = stays(r);
          return kept
            ? { ...fromNative(r, id, 'held'), reason: kept.message }
            : fromNative(r, id, mine || r.blocked ? 'leaving' : 'live');
        })
        .sort(bySlot),
      runs: runs?.groups[id],
    });
  }

  // Git hooks from the user's own Git config: listed only, one per name.
  for (const u of data.unmanaged.filter((x) => x.target === 'git'))
    for (const name of u.names) {
      const project = u.project ?? ownerRoot(data, u.path);
      const id = `git:${project ?? ''}:${u.path}:${name}`;
      const { command = '', events } = u.git?.[name] ?? {};
      owners.set(id, {
        id,
        name,
        mine: false,
        other: false,
        project,
        note: '',
        off: false,
        conflicts: [],
        conflicting: [],
        hooks: (events?.length ? events : ['']).map((event) => ({
          id: `${id}:${event}`,
          owner: id,
          key: 'git',
          agent: 'git',
          slot: 'git',
          event,
          matcher: '',
          command,
          state: 'live',
          path: u.path,
          files: [],
          fresh: false,
        })),
      });
    }

  attachConflicting(owners);

  const list = [...owners.values()].sort(
    (a, b) => Number(b.mine) - Number(a.mine) || a.name.localeCompare(b.name),
  );
  return { owners: list, hooks: list.flatMap((o) => o.hooks) };
}

/** Programs that run many unrelated hooks, so sharing one says nothing. */
const COMMON =
  /^(sh|bash|zsh|dash|ksh|fish|env|sudo|node|deno|bun|tsx|python3?|ruby|perl|php|npx|bunx|uvx?|pnpm|yarn|npm|go|cargo|make|just|task|docker|git|gh|curl|wget|jq|cat|echo|printf|touch|cp|mv|rm|test|\[|date|grep|sed|awk|osascript|notify-send|say|afplay|pwsh|powershell|cmd)(\.exe)?$/;

/**
 * Whether a hook in the file is likely ours after an edit, since taking ours back removes it. A
 * script's or a program's own name says so. A common program such as `make` also runs hooks of
 * the user's own, so its next word has to agree too, and inline code never does.
 */
const edited = (ours: ModelHook, theirs: ModelHook) => {
  if (ours.slot !== theirs.slot) return false;
  const script = commandScriptStem(ours.command);
  if (script) return script === commandScriptStem(theirs.command);
  const [program = '', next = ''] = ours.command.trim().split(/\s+/);
  const [other, otherNext = ''] = theirs.command.trim().split(/\s+/);
  return (
    ours.matcher === theirs.matcher &&
    program === other &&
    (!COMMON.test(program.replace(/^.*[\\/]/, '')) || (/^\w/.test(next) && next === otherNext))
  );
};

/**
 * An element changed by hand in an Agent's file is read back as somebody else's hook. When it sits
 * where a conflicting hook writes and runs the same program, it is that hook, so it goes with it.
 */
function attachConflicting(owners: Map<string, HookOwner>) {
  for (const owner of owners.values()) {
    for (const change of owner.conflicts) {
      const ours = owner.hooks.filter((h) => h.key === change.target && h.command);
      const theirs = (h: ModelHook) => h.key === change.target && ours.some((o) => edited(o, h));
      for (const other of owners.values()) {
        if (other.mine || other.other || other.project !== owner.project) continue;
        const taken = other.hooks.filter(theirs);
        if (taken.length === 0) continue;
        owner.conflicting.push(...taken);
        // The file runs its own version already, so the hook is not waiting and its runs are that one's.
        for (const o of ours) {
          const there = taken.find((h) => edited(o, h));
          if (there) Object.assign(o, { id: there.id, state: 'live' });
        }
        other.hooks = other.hooks.filter((h) => !taken.includes(h));
        if (other.hooks.length === 0) owners.delete(other.id);
      }
    }
  }
}

/** Runs of some of the hooks, added up: per day, with the slowest of their usual times. Undefined without a record. */
export function sumRuns(
  hooks: readonly ModelHook[],
  runs: HookRuns | undefined,
): HookRunStats | undefined {
  const all = hooks.flatMap((h) => runs?.hooks[h.id] ?? []);
  if (!runs || all.length === 0) return undefined;
  return {
    days: runs.dates.map((_, i) => all.reduce((n, r) => n + (r.days[i] ?? 0), 0)),
    p50: Math.max(...all.map((r) => r.p50)),
    p95: Math.max(...all.map((r) => r.p95)),
  };
}

/** Scripts the hooks run that are not on this computer, each once. */
export const missingFiles = (hooks: readonly ModelHook[]): string[] => [
  ...new Set(hooks.flatMap((h) => h.files.filter((f) => f.missing).map((f) => f.path))),
];
/** Hooks that run nothing because their script is gone. */
export const brokenHooks = (hooks: readonly ModelHook[]) =>
  hooks.filter((h) => h.files.some((f) => f.missing));
