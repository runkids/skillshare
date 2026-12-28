import type { HookEntry, HookInventory } from '../../api/hooks';
import { catalogEvent, eventHasMatcher, matchEvent, type HookCatalog } from './hookCatalog';
import { agentOfKey, hookAccounts, isCodeAgent } from './hooksView';

/**
 * The points of one conversation every command target is asked about, in the order they happen,
 * under Claude's names. `matchEvent` finds each target's own name for them.
 */
export const MOMENTS = [
  'SessionStart',
  'UserPromptSubmit',
  'PreToolUse',
  'PostToolUse',
  'Stop',
  'PreCompact',
  'SessionEnd',
] as const;
export type Moment = (typeof MOMENTS)[number];

/** Compaction only happens when the context fills up, so a walk through one conversation skips it. */
export const STEPS: readonly Moment[] = MOMENTS.filter((m) => m !== 'PreCompact');

/** The two loops inside a conversation: a turn per prompt, and a round per tool call. */
export const LOOPS = [
  { id: 'turn', from: 'Stop', to: 'UserPromptSubmit' },
  { id: 'tool', from: 'PostToolUse', to: 'PreToolUse' },
] as const satisfies readonly { id: string; from: Moment; to: Moment }[];

export const momentKey = (m: Moment) => `hooks.timeline.moment.${m.toLowerCase()}`;
export const whenKey = (m: Moment) => `hooks.timeline.when.${m.toLowerCase()}`;

/**
 * Events that happen at the same point as a moment's general one, for some calls only: one kind of
 * tool, or a call that failed. Each is offered to the targets whose catalog lists it.
 */
const ALSO: Partial<Record<Moment, string[]>> = {
  PreToolUse: ['beforeShellExecution', 'beforeMCPExecution', 'beforeReadFile'],
  PostToolUse: [
    'afterShellExecution',
    'afterMCPExecution',
    'afterFileEdit',
    'PostToolUseFailure',
    'postToolUseFailure',
  ],
};

/** One command a hook runs on an event. A blank matcher means every time. */
export interface HookRun {
  matcher: string;
  /** A condition of the command's own (`if`), which also makes it run for some calls only. */
  cond: string;
  command: string;
  timeout: string;
}

/** One hook on one event of one target. */
export interface HookPill {
  name: string;
  off: boolean;
  /** Sync is held until this hook is fixed, so it is not in the target. */
  broken: boolean;
  /** The event's name when it fires for some calls only; blank on a moment's general event. */
  only: string;
  runs: HookRun[];
}

/** A target's own event at a moment, with the hooks on it. */
export interface TimelineEvent {
  name: string;
  /** The catalog's English description; the page translates it by name. */
  description: string;
  pills: HookPill[];
}

export interface TimelineLane {
  /** The binding key: a target, or one account of it. */
  key: string;
  agent: string;
  /** Hooks bound to this target, wherever they run. */
  hooks: string[];
  /** One per moment, in order; null where the target has no such event. The first event is its general one. */
  cells: (TimelineEvent[] | null)[];
  /** Hooks on events that are none of the moments. Nothing bound is left out of the lane. */
  other: TimelineEvent[];
  /** Documented events that are none of the moments, with or without a hook. */
  rest: { name: string; description: string }[];
  timeoutUnit: string;
}

/**
 * Hooks that have no place on the line: code decides for itself, Git follows Git commands, `gone`
 * is a key that is no target any more, and `none` holds the hooks bound to no target at all.
 */
export interface OffLane {
  key: string;
  agent: string;
  kind: 'code' | 'git' | 'gone' | 'none';
  /** `off`: does not run, disabled or `broken`, which waits for a fix. */
  hooks: { name: string; off: boolean; broken: boolean }[];
}

export interface Timeline {
  lanes: TimelineLane[];
  off: OffLane[];
  /** Command targets nothing is bound to yet. */
  unused: string[];
}

/** Targets that read a command's own `if`; elsewhere the field is not known to narrow anything. */
const IF_AGENTS = new Set(['claude', 'muse']);

const isObject = (v: unknown): v is Record<string, unknown> =>
  Boolean(v) && typeof v === 'object' && !Array.isArray(v);
const COMMAND_KEYS = ['command', 'bash', 'powershell'];
const TIMEOUT_KEYS = ['timeout', 'timeoutSec', 'timeout_ms', 'timeoutMs'];
const text = (v: unknown) => (typeof v === 'string' || typeof v === 'number' ? String(v) : '');
const pick = (o: Record<string, unknown>, keys: string[]) =>
  text(keys.map((k) => o[k]).find((v) => v !== undefined && v !== ''));

/** Copilot's other shape: a program and its arguments, shown as the line it comes to. */
const execOf = (h: Record<string, unknown>) =>
  [text(h.exec), ...(Array.isArray(h.args) ? h.args.map(text) : [])].filter(Boolean).join(' ');

/** What one event's list runs, in any native shape; an item that is not understood still counts as one run. */
export function runsOf(list: unknown, conditions = false): HookRun[] {
  const items = Array.isArray(list) ? list : [list];
  return items.flatMap((item): HookRun[] => {
    if (!isObject(item)) return [{ matcher: '', cond: '', command: '', timeout: '' }];
    const matcher = text(item.matcher);
    const handlers = Array.isArray(item.hooks) ? item.hooks.filter(isObject) : [item];
    return handlers.map((h) => ({
      matcher: matcher || text(h.matcher),
      cond: conditions ? text(h.if) : '',
      command: pick(h, COMMAND_KEYS) || execOf(h),
      timeout: pick(h, TIMEOUT_KEYS),
    }));
  });
}

/** Whether a matcher narrows when a command runs; `*` and blank match everything. */
export const narrows = (matcher: string) => !['', '*', '.*'].includes(matcher.trim());
/** What one command waits for, if anything: its matcher, its own condition, or both. */
export const waitsFor = (run: HookRun): string[] =>
  [narrows(run.matcher) ? run.matcher.trim() : '', run.cond.trim()].filter(Boolean);

export type Fate = 'off' | 'always' | 'some';
/**
 * Whether a hook runs every time its moment comes, or for some calls only: its event is one of the
 * narrower ones, or every command it runs there waits for a matcher or a condition of its own.
 */
export const pillFate = (pill: HookPill): Fate =>
  pill.off || pill.broken
    ? 'off'
    : pill.only || pill.runs.every((r) => waitsFor(r).length > 0)
      ? 'some'
      : 'always';

/** What narrows a hook that runs for some calls only: its event, then its matchers. */
export const pillOnly = (pill: HookPill): string[] => [
  ...new Set([
    ...(pill.only ? [pill.only] : []),
    ...(pill.runs.every((r) => waitsFor(r).length > 0) ? pill.runs.flatMap(waitsFor) : []),
  ]),
];

/**
 * The hooks of one point, each once. A hook on two of its events counts by the first, the general
 * one: the others run for some calls only, so none of them can run more often than it does.
 */
export interface CellHook {
  name: string;
  /** Does not run: disabled, or `broken`, which is waiting for a fix. */
  off: boolean;
  broken: boolean;
  fate: Fate;
}
export function cellHooks(events: TimelineEvent[]): CellHook[] {
  const out = new Map<string, CellHook>();
  for (const pill of events.flatMap((e) => e.pills)) {
    const fate = pillFate(pill);
    if (!out.has(pill.name))
      out.set(pill.name, { name: pill.name, off: fate === 'off', broken: pill.broken, fate });
  }
  return [...out.values()];
}

/** The events a target has at a moment: its general one first, then the ones for some calls only. */
export function momentEvents(catalog: HookCatalog, agent: string, moment: Moment): string[] {
  const match = matchEvent(catalog, agent, moment);
  if (match.kind === 'none') return [];
  const also = (ALSO[moment] ?? []).filter(
    (n) => n !== match.event && catalogEvent(catalog, agent, n),
  );
  return [match.event, ...also];
}

/** The source's hooks laid along a conversation, one lane per target they are bound to. */
export function hookTimeline(
  data: { source: Pick<HookInventory['source'], 'entries' | 'problems'> } & Pick<
    HookInventory,
    'targets'
  >,
  catalog: HookCatalog,
): Timeline {
  const entries = data.source.entries;
  const accounts = hookAccounts(data.targets);
  const kindOf = new Map(data.targets.map((t) => [t.name, t.kind]));
  const broken = new Set((data.source.problems ?? []).filter((p) => !p.project).map((p) => p.name));
  const bound = new Map<string, [string, HookEntry][]>();
  const loose: [string, HookEntry][] = [];
  for (const [name, entry] of Object.entries(entries)) {
    const keys = Object.keys(entry.bindings ?? {});
    if (keys.length === 0) loose.push([name, entry]);
    for (const raw of keys) {
      const key = raw === 'factory' ? 'droid' : raw;
      bound.set(key, [...(bound.get(key) ?? []), [name, entry]]);
    }
  }
  const binding = (entry: HookEntry, key: string) =>
    entry.bindings[key] ?? (key === 'droid' ? entry.bindings.factory : undefined);
  const chips = (hooks: [string, HookEntry][]) =>
    hooks.map(([name, entry]) => ({
      name,
      off: entry.enabled === false || broken.has(name),
      broken: broken.has(name),
    }));

  const order = data.targets.map((t) => t.name);
  const keys = [...bound.keys()].sort(
    (a, b) => (order.indexOf(a) + 1 || 999) - (order.indexOf(b) + 1 || 999) || a.localeCompare(b),
  );
  const timeline: Timeline = { lanes: [], off: [], unused: [] };
  for (const key of keys) {
    const agent = agentOfKey(accounts, key);
    const hooks = bound.get(key)!;
    const kind = kindOf.get(key) ?? (isCodeAgent(agent) ? 'code' : agent === 'git' ? 'git' : '');
    if (kind === 'code' || kind === 'git' || !catalog[agent]) {
      timeline.off.push({
        key,
        agent,
        // A key that is no target and no Agent the catalog knows: an account that was removed.
        kind: kind === 'git' ? 'git' : kind === 'code' ? 'code' : 'gone',
        hooks: chips(hooks),
      });
      continue;
    }
    const documented = catalog[agent].events;
    const describe = (name: string) => documented.find((e) => e.name === name)?.description ?? '';
    const general = new Set(MOMENTS.map((m) => momentEvents(catalog, agent, m)[0]).filter(Boolean));
    const onLine = new Set(MOMENTS.flatMap((m) => momentEvents(catalog, agent, m)));
    // Each event the hooks name, with the hooks on it, under the name the config wrote: a name in
    // another case is another event to the target, so it is not put on the documented one.
    // ...except a spelling the target itself documents as the same event (Copilot's `PreToolUse`).
    const aliases = catalog[agent].aliases ?? [];
    const named = (event: string) =>
      (aliases.includes(event) &&
        documented.find((e) => e.name.toLowerCase() === event.toLowerCase())?.name) ||
      event;
    const on = new Map<string, HookPill[]>();
    for (const [name, entry] of hooks)
      for (const [written, list] of Object.entries(binding(entry, key)?.events ?? {})) {
        const event = named(written);
        const matched = eventHasMatcher(catalog, agent, event);
        // An event that takes no matcher ignores one that was written anyway.
        const runs = runsOf(list, IF_AGENTS.has(agent)).map((r) =>
          matched ? r : { ...r, matcher: '' },
        );
        const here = on.get(event) ?? [];
        // Written under the event's name and under its alias: one hook there, with the runs of both.
        const same = here.find((p) => p.name === name);
        if (same) same.runs.push(...runs);
        else
          here.push({
            name,
            off: entry.enabled === false,
            broken: broken.has(name),
            only: onLine.has(event) && !general.has(event) ? event : '',
            runs,
          });
        on.set(event, here);
      }
    const take = (name: string): TimelineEvent => ({
      name,
      description: describe(name),
      pills: on.get(name) ?? [],
    });
    const cells = MOMENTS.map((moment) => {
      const names = momentEvents(catalog, agent, moment);
      return names.length > 0 ? names.map(take) : null;
    });
    timeline.lanes.push({
      key,
      agent,
      hooks: hooks.map(([name]) => name),
      cells,
      other: [...on.keys()].filter((k) => !onLine.has(k)).map(take),
      rest: documented.filter((e) => !onLine.has(e.name)),
      timeoutUnit: catalog[agent].timeoutUnit || 'seconds',
    });
  }
  if (loose.length > 0)
    timeline.off.push({ key: '', agent: '', kind: 'none', hooks: chips(loose) });
  timeline.unused = data.targets
    .filter((t) => t.kind === 'command' && !bound.has(t.name))
    .map((t) => t.name);
  return timeline;
}

/** What happens across the lanes when a conversation reaches a moment. */
export interface PlayStep {
  /** Hooks that run every time, with the lanes they run in. */
  runs: { name: string; lanes: string[] }[];
  /** Hooks that run for some calls only: a matcher or a narrower event decides. */
  some: { name: string; lanes: string[] }[];
  /** Lanes that have the moment and no hook that could run on it. */
  empty: string[];
  /** Lanes with no such moment. */
  absent: string[];
}

export function playStep(lanes: TimelineLane[], moment: Moment): PlayStep {
  const col = MOMENTS.indexOf(moment);
  const step: PlayStep = { runs: [], some: [], empty: [], absent: [] };
  const add = (list: PlayStep['runs'], name: string, lane: string) => {
    const row = list.find((x) => x.name === name);
    if (row) row.lanes.push(lane);
    else list.push({ name, lanes: [lane] });
  };
  for (const lane of lanes) {
    const cell = lane.cells[col];
    if (!cell) {
      step.absent.push(lane.key);
      continue;
    }
    const live = cellHooks(cell).filter((h) => h.fate !== 'off');
    if (live.length === 0) step.empty.push(lane.key);
    for (const hook of live)
      add(hook.fate === 'always' ? step.runs : step.some, hook.name, lane.key);
  }
  return step;
}
