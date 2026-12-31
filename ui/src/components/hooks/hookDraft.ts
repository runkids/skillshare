/**
 * The create/edit form's own picture of a hook. Editing never rebuilds an entry: `toDraft` takes
 * only what the form can show truthfully, and `toEntry` writes just the parts that were changed
 * back into the entry it came from.
 */
import { hookAgents } from '../../api/hooks';
import type { HookBinding, HookEntry } from '../../api/hooks';
import { uniq } from '../../lib/uniq';
import { codeTemplate, timeoutUnit } from './hookCatalog';
import type { HookCatalog } from './hookCatalog';
import { COLS, MATCH, TOOLS, colEvent } from './hookMoments';
import type { Col, Tool } from './hookMoments';
import type { Recipe } from './hookRecipes';
import { HOOK_NAME, agentOfKey, eventsToRows, hookLabel, isCodeAgent, newRow } from './hooksView';

export type Kind = 'talk' | 'git' | 'code';
export interface DraftFile {
  id: string;
  name: string;
  content: string;
}
export interface Draft {
  kind: Kind;
  name: string;
  /** The name was typed, so it no longer follows the command. */
  named: boolean;
  note: string;
  /** The command, or for a code Agent the whole file. */
  command: string;
  /** Binding key to its moments: a `Col`, a Git event, or nothing for a code file. */
  at: Record<string, string[]>;
  tools: Tool[];
  /** A matcher typed by name, used in place of `tools`. */
  raw?: string;
  /** Seconds. */
  timeout: string;
  files: DraftFile[];
  recipe?: Recipe['id'];
  /** What has to be there first, as the AI that wrote it said. */
  need?: string;
  project?: string;
}

export interface DraftContext {
  catalog: HookCatalog;
  accounts: Record<string, string>;
}

export const GIT_EVENTS = ['pre-commit', 'commit-msg', 'pre-push', 'post-merge', 'post-checkout'];
export const TALK_AGENTS = hookAgents.filter((a) => a !== 'git' && !isCodeAgent(a));
export const CODE_AGENTS = hookAgents.filter(isCodeAgent);

export const kindOf = (agent: string): Kind =>
  agent === 'git' ? 'git' : isCodeAgent(agent) ? 'code' : 'talk';

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);
const isObject = (v: unknown): v is Record<string, unknown> =>
  Boolean(v) && typeof v === 'object' && !Array.isArray(v);
const omit = (o: Record<string, unknown>, keys: string[]) =>
  Object.fromEntries(Object.entries(o).filter(([k]) => !keys.includes(k)));

let seq = 0;
export const draftFile = (name: string, content: string): DraftFile => ({
  id: `file-${++seq}`,
  name,
  content,
});

/** Whether an Agent has a moment at all; Git's own events are all there. */
export const hasMoment = (ctx: DraftContext, key: string, slot: string) => {
  const agent = agentOfKey(ctx.accounts, key);
  return (
    agent === 'git' ||
    // An AI's answer can name a moment there is no such thing as.
    ((COLS as readonly string[]).includes(slot) &&
      Boolean(colEvent(ctx.catalog, agent, slot as Col)))
  );
};

export const toolSlot = (slot: string) => slot === 'pre' || slot === 'post';

/** The matcher one Agent gets for the picked tools; undefined means every tool. */
export function matcherOf(d: Pick<Draft, 'tools' | 'raw'>, agent: string): string | undefined {
  if (d.raw) return d.raw;
  if (d.tools.length === TOOLS.length) return undefined;
  return (
    d.tools
      .map((t) => MATCH[agent]?.[t])
      .filter(Boolean)
      .join('|') || undefined
  );
}

export const momentsOf = (d: Pick<Draft, 'at'>) => uniq(Object.values(d.at).flat());

/** Moments in the order they happen. */
export const sortSlots = (kind: Kind, slots: string[]) => {
  const order: readonly string[] = kind === 'git' ? GIT_EVENTS : COLS;
  return order.filter((s) => slots.includes(s));
};

export const blankDraft = (project?: string): Draft => ({
  kind: 'talk',
  name: '',
  named: false,
  note: '',
  command: '',
  at: { claude: [] },
  tools: [...TOOLS],
  timeout: '',
  files: [],
  project,
});

export const gitDraft = (project?: string): Draft => ({
  ...blankDraft(project),
  kind: 'git',
  at: { git: ['pre-commit'] },
});

export const codeDraft = (agent: string, project?: string): Draft => ({
  ...blankDraft(project),
  kind: 'code',
  command: codeTemplate(agent),
  at: { [agent]: [] },
});

// ---- Entry -> draft ---------------------------------------------------------------------------

/** Handler fields that change when or what runs, which the form does not show. */
const HIDDEN = ['if', 'args', 'exec', 'commandWindows', 'command_windows'];

interface Item {
  slot: string;
  command: string;
  /** Seconds, '' when the handler sets none. */
  timeout: string;
  matcher?: string;
  agent: string;
}

/** The events of one command binding as the form's items, or null when it cannot show them. */
function itemsOf(ctx: DraftContext, agent: string, events: unknown): Item[] | null {
  if (!isObject(events) || Object.keys(events).length === 0) return null;
  const items: Item[] = [];
  for (const [event, list] of Object.entries(events)) {
    const slot = COLS.find((col) => colEvent(ctx.catalog, agent, col) === event);
    if (!slot || !Array.isArray(list) || list.length !== 1) return null;
    const rows = eventsToRows({ [event]: list });
    if (!rows || rows.length !== 1) return null;
    const [row] = rows;
    const handler = row.handler;
    if (HIDDEN.some((k) => k in handler)) return null;
    if ('type' in handler && handler.type !== 'command') return null;
    const item = list[0] as Record<string, unknown>;
    const native = row.shape === 'group' ? (item.hooks as Record<string, unknown>[])[0] : item;
    if ('bash' in native && 'powershell' in native) return null;
    if ('command' in native && ('bash' in native || 'powershell' in native)) return null;
    const matcher = row.shape === 'group' ? item.matcher : handler.matcher;
    if (matcher !== undefined && typeof matcher !== 'string') return null;
    const every = matcher === undefined || matcher === '' || matcher === '*';
    // The form says "every time"; a matcher anywhere but on a tool would make that untrue.
    if (!toolSlot(slot) && !every) return null;
    let timeout = row.timeout;
    if (timeout) {
      const seconds =
        Number(timeout) / (timeoutUnit(ctx.catalog, agent) === 'milliseconds' ? 1000 : 1);
      if (!Number.isInteger(seconds) || seconds <= 0) return null;
      timeout = String(seconds);
    }
    items.push({
      slot,
      command: row.command,
      timeout,
      matcher: every ? undefined : matcher,
      agent,
    });
  }
  return items;
}

/** `A|B` and `B|A` wait for the same tools. */
const alternatives = (m: string | undefined) =>
  m === undefined || m.includes('(') ? m : m.split('|').sort().join('|');

const TOOL_SETS: Tool[][] = [
  ...TOOLS.map((t) => [t]),
  ['read', 'edit'],
  ['read', 'run'],
  ['edit', 'run'],
  [...TOOLS],
];

/** The one tool choice every tool item was written from, or null when they differ. */
function toolsOf(items: Item[]): { tools: Tool[]; raw?: string } | null {
  const waiting = items.filter((i) => toolSlot(i.slot));
  const tools = TOOL_SETS.find((set) =>
    waiting.every((i) => {
      const matcher = matcherOf({ tools: set }, i.agent);
      if (set.length < TOOLS.length && matcher === undefined) return false;
      return alternatives(matcher) === alternatives(i.matcher);
    }),
  );
  if (waiting.length === 0) return { tools: [...TOOLS] };
  if (tools) return { tools: [...tools] };
  const raw = waiting[0].matcher;
  return raw && waiting.every((i) => i.matcher === raw) ? { tools: [...TOOLS], raw } : null;
}

const filesKey = (files: Record<string, string> | undefined) =>
  JSON.stringify(Object.entries(files ?? {}).sort(([a], [b]) => a.localeCompare(b)));

/** The entry as the form shows it, or null when only the full editor can show all of it. */
export function toDraft(ctx: DraftContext, name: string, entry: HookEntry): Draft | null {
  const keys = Object.keys(entry.bindings ?? {});
  if (keys.length === 0) return null;
  const bound = keys.map((raw) => {
    const key = raw === 'factory' ? 'droid' : raw;
    return { key, agent: agentOfKey(ctx.accounts, key), binding: entry.bindings[raw] };
  });
  if (bound.some((b) => !isObject(b.binding))) return null;
  if (bound.some((b) => !(hookAgents as readonly string[]).includes(b.agent))) return null;
  if (uniq(bound.map((b) => b.key)).length !== bound.length) return null;
  const kind = kindOf(bound[0].agent);
  if (bound.some((b) => kindOf(b.agent) !== kind)) return null;
  if (bound.some((b) => b.binding.package || b.binding.codeFile)) return null;
  const base: Draft = {
    ...blankDraft(),
    kind,
    name,
    named: true,
    note: entry.description ?? '',
    at: {},
  };

  if (kind === 'code') {
    const [{ key, binding }] = bound;
    if (bound.length > 1 || typeof binding.code !== 'string' || !binding.code.trim()) return null;
    if (binding.events || binding.commands || binding.files || binding.filesFrom) return null;
    return { ...base, command: binding.code, at: { [key]: [] } };
  }

  const files = bound[0].binding.files;
  if (bound.some((b) => filesKey(b.binding.files) !== filesKey(files))) return null;
  base.files = Object.entries(files ?? {}).map(([n, content]) => draftFile(n, content));

  if (kind === 'git') {
    const [{ binding }] = bound;
    if (bound.length > 1 || binding.events || binding.code) return null;
    const commands = Object.values(binding.commands ?? {});
    if (commands.length !== 1) return null;
    const [{ command, events }] = commands;
    if (typeof command !== 'string' || !Array.isArray(events) || events.length === 0) return null;
    if (events.some((e) => !GIT_EVENTS.includes(e)) || uniq(events).length !== events.length)
      return null;
    return { ...base, command, at: { git: sortSlots('git', events) } };
  }

  const items: Item[] = [];
  for (const { key, agent, binding } of bound) {
    if (binding.code || binding.commands) return null;
    const own = itemsOf(ctx, agent, binding.events);
    if (!own) return null;
    items.push(...own);
    base.at[key] = sortSlots(
      'talk',
      own.map((i) => i.slot),
    );
  }
  const [{ command, timeout }] = items;
  if (items.some((i) => i.command !== command || i.timeout !== timeout)) return null;
  // Without scripts `{files}` is plain text to the server, and the form would call it a mistake.
  if (command.includes('{files}') && base.files.length === 0) return null;
  const tools = toolsOf(items);
  return tools && { ...base, ...tools, command, timeout };
}

// ---- Draft -> entry ---------------------------------------------------------------------------

export interface Origin {
  entry: HookEntry;
  draft: Draft;
}

const fileMap = (files: DraftFile[]) =>
  Object.fromEntries(files.filter((f) => f.name.trim()).map((f) => [f.name.trim(), f.content]));

/** Writes the picked scripts into a binding, keeping the reference of one that is as it was read. */
function withFiles(binding: HookBinding, files: DraftFile[], origin?: HookEntry): HookBinding {
  const next: HookBinding = { ...binding };
  const map = fileMap(files);
  const from: Record<string, string> = {};
  for (const [name, content] of Object.entries(map))
    for (const other of [binding, ...Object.values(origin?.bindings ?? {})]) {
      const path = other.filesFrom?.[name];
      if (path && other.files?.[name] === content) from[name] ??= path;
    }
  delete next.files;
  delete next.filesFrom;
  if (Object.keys(map).length > 0) next.files = map;
  if (Object.keys(from).length > 0) next.filesFrom = from;
  return next;
}

interface Changes {
  command: boolean;
  timeout: boolean;
  tools: boolean;
}

/** One command binding's events: kept items are patched, only new moments are written fresh. */
function talkEvents(
  ctx: DraftContext,
  d: Draft,
  key: string,
  old: Record<string, unknown> | undefined,
  changed: Changes,
): Record<string, unknown> {
  const agent = agentOfKey(ctx.accounts, key);
  const unit = timeoutUnit(ctx.catalog, agent) === 'milliseconds' ? 1000 : 1;
  const timeout = d.timeout ? Number(d.timeout) * unit : undefined;
  const slots = sortSlots('talk', d.at[key]).filter((s) => hasMoment(ctx, key, s));
  const template = eventsToRows(old)?.[0];
  const setMatcher = (target: Record<string, unknown>) => {
    const matcher = matcherOf(d, agent);
    delete target.matcher;
    if (matcher !== undefined) target.matcher = matcher;
  };
  const events: Record<string, unknown> = {};
  const kept = new Set<string>();
  for (const [event, list] of Object.entries(old ?? {})) {
    const slot = slots.find((s) => colEvent(ctx.catalog, agent, s as Col) === event);
    if (!slot) continue;
    kept.add(slot);
    const item = { ...(list as Record<string, unknown>[])[0] };
    const group = Array.isArray(item.hooks);
    const handler = group ? { ...(item.hooks as Record<string, unknown>[])[0] } : item;
    const [row] = eventsToRows({ [event]: list as unknown[] })!;
    if (changed.command) handler[row.commandKey] = d.command;
    if (changed.timeout) {
      const timeoutKey = ['timeout', 'timeoutSec', 'timeout_ms', 'timeoutMs'].find(
        (k) => k in handler,
      );
      const at = timeoutKey ?? newRow(agent, event).timeoutKey;
      if (timeout === undefined) delete handler[at];
      else handler[at] = timeout;
    }
    if (changed.tools && toolSlot(slot)) setMatcher(group ? item : handler);
    if (group) item.hooks = [handler];
    events[event] = [item];
  }
  for (const slot of slots) {
    if (kept.has(slot)) continue;
    const event = colEvent(ctx.catalog, agent, slot as Col);
    const row = newRow(agent, event);
    // A new moment keeps what the Agent's other registration says beside the command.
    const extra = template ? omit(template.handler, ['matcher']) : {};
    const handler: Record<string, unknown> = {
      ...row.handler,
      ...extra,
      [template?.commandKey ?? row.commandKey]: d.command,
      ...(timeout !== undefined && { [row.timeoutKey]: timeout }),
    };
    const item: Record<string, unknown> = row.shape === 'group' ? { hooks: [handler] } : handler;
    if (toolSlot(slot)) setMatcher(item);
    // Matcher first, the way Agents' own documentation writes a group.
    events[event] = [
      row.shape === 'group' && item.matcher !== undefined
        ? { matcher: item.matcher, hooks: [handler] }
        : item,
    ];
  }
  return events;
}

const gitCommand = (binding: HookBinding | undefined) => Object.entries(binding?.commands ?? {})[0];

/**
 * The entry to save. With `origin`, everything the form did not change stays exactly as it was,
 * down to the object: an untouched draft gives back the original entry.
 */
export function toEntry(ctx: DraftContext, d: Draft, origin?: Origin): HookEntry {
  const before = origin?.draft;
  const changed = {
    command: !before || d.command !== before.command,
    timeout: !before || d.timeout !== before.timeout,
    tools: !before || !same(d.tools, before.tools) || d.raw !== before.raw,
    files: !before || !same(fileMap(d.files), fileMap(before.files)),
  };
  const noteChanged = !before || d.note !== before.note;
  const oldKey = (key: string) =>
    key === 'droid' && origin?.entry.bindings.factory ? 'factory' : key;
  const oldKeys = Object.keys(origin?.entry.bindings ?? {});
  const place = (key: string) => {
    const i = oldKeys.indexOf(oldKey(key));
    return i < 0 ? oldKeys.length : i;
  };
  const order = Object.keys(d.at).sort((a, b) => place(a) - place(b));
  let untouched = before !== undefined && same(Object.keys(before.at).sort(), [...order].sort());

  const bindings: Record<string, HookBinding> = {};
  for (const key of order) {
    const old = origin?.entry.bindings[oldKey(key)];
    const moved = !old || !before || !same(d.at[key], before.at[key]);
    const dirty = moved || changed.command || changed.timeout || changed.tools || changed.files;
    if (!dirty) {
      bindings[oldKey(key)] = old!;
      continue;
    }
    untouched = false;
    let next: HookBinding;
    if (d.kind === 'code') next = { ...old, code: d.command };
    else if (d.kind === 'git') {
      const [friendly, command] = gitCommand(old) ?? [d.name, undefined];
      next = {
        ...old,
        commands: {
          [friendly]: {
            ...command,
            events: moved ? sortSlots('git', d.at[key]) : command!.events,
            command: d.command,
          },
        },
      };
    } else next = { ...old, events: talkEvents(ctx, d, key, old?.events, changed) };
    if (d.kind !== 'code' && (changed.files || !old))
      next = withFiles(next, d.files, origin?.entry);
    bindings[oldKey(key)] = next;
  }

  if (origin) {
    if (untouched && !noteChanged) return origin.entry;
    const entry: HookEntry = {
      ...origin.entry,
      bindings: untouched ? origin.entry.bindings : bindings,
    };
    if (noteChanged) {
      delete entry.description;
      if (d.note.trim()) entry.description = d.note.trim();
    }
    return entry;
  }
  return { ...(d.note.trim() && { description: d.note.trim() }), bindings };
}

// ---- Checks -----------------------------------------------------------------------------------

export const SCRIPT_NAME = /^[A-Za-z0-9_][A-Za-z0-9_.-]*$/;

export const badMatcher = (raw?: string) => {
  try {
    new RegExp(raw ?? '');
    return false;
  } catch {
    return true;
  }
};

/** Tools an Agent has no name for, while it waits for a tool: it would run on every one. */
export function lostTools(ctx: DraftContext, d: Draft, key: string): Tool[] {
  const limited = d.kind === 'talk' && !d.raw && d.tools.length < TOOLS.length;
  if (!limited || !d.at[key]?.some(toolSlot)) return [];
  return d.tools.filter((t) => !MATCH[agentOfKey(ctx.accounts, key)]?.[t]);
}

/** An Agent with no name for any picked tool cannot be limited to them at all. */
export const stuckTools = (ctx: DraftContext, d: Draft, key: string) =>
  lostTools(ctx, d, key).length === d.tools.length;

/** A script folder is named only by a command whose hook carries scripts. */
export const filesMissing = (d: Draft) =>
  d.kind !== 'code' && d.command.includes('{files}') && d.files.length === 0;

export const badFile = (d: Draft, f: DraftFile) =>
  !SCRIPT_NAME.test(f.name.trim()) ||
  d.files.filter((x) => x.name.trim() === f.name.trim()).length > 1;

export type NameProblem = 'invalid' | 'taken' | 'git';
export function nameProblem(
  d: Pick<Draft, 'kind' | 'name'>,
  taken: readonly string[],
): NameProblem | undefined {
  if (!HOOK_NAME.test(d.name)) return 'invalid';
  if (taken.includes(d.name)) return 'taken';
  // Git reads the name as `hook.<name>`, which may not be one of its own events.
  if (
    d.kind === 'git' &&
    (d.name.startsWith('_') ||
      d.name.includes('..') ||
      d.name.endsWith('.') ||
      GIT_EVENTS.includes(d.name))
  )
    return 'git';
  return undefined;
}

export type Missing = 'command' | 'files' | 'when' | 'agent' | 'name' | 'tool' | 'matcher' | 'file';

/** The first thing that stops a save, in the order the form asks. */
export function firstMissing(
  ctx: DraftContext,
  d: Draft,
  taken: readonly string[] | null,
): Missing | undefined {
  const agents = Object.keys(d.at);
  if (!d.command.trim()) return 'command';
  if (filesMissing(d)) return 'files';
  if (agents.length === 0) return 'agent';
  if (d.kind !== 'code' && agents.some((a) => d.at[a].length === 0)) return 'when';
  if (agents.some((a) => stuckTools(ctx, d, a))) return 'tool';
  if (badMatcher(d.raw)) return 'matcher';
  if (d.files.some((f) => badFile(d, f))) return 'file';
  // No list means an existing hook, whose name stays.
  if (taken && nameProblem(d, taken)) return 'name';
  return undefined;
}

// ---- Names and scripts ------------------------------------------------------------------------

/** A short name from the first words of a command, free among `taken`. */
export function slug(command: string, taken: readonly string[]) {
  const word = command
    .trim()
    .split(/\s+/)
    .filter((x) => !/^(npx|sh|bash|-.*|"?\$.*|run)$/.test(x))
    .slice(0, 2)
    .map((x) =>
      x
        .split('/')
        .pop()!
        .replace(/\.\w+$/, ''),
    )
    .join('-')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '')
    .slice(0, 28);
  return word ? freeName(word, taken) : '';
}

export function freeName(name: string, taken: readonly string[]) {
  let free = name;
  for (let i = 2; taken.includes(free); i++) free = `${name}-${i}`;
  return free;
}

const runScript = (name: string) => `sh {files}/${name}`;
/** The command is still the one attaching a script wrote. */
export const autoCommand = (d: Pick<Draft, 'command' | 'files'>, name: string) =>
  Boolean(name) && d.command === runScript(name);

export function attachScript(d: Draft): Pick<Draft, 'files' | 'command'> {
  const name = d.files.some((f) => f.name === 'check.sh') ? '' : 'check.sh';
  return {
    files: [...d.files, draftFile(name, '')],
    command: name && !d.command.trim() ? runScript(name) : d.command,
  };
}

export function renameScript(d: Draft, id: string, name: string): Pick<Draft, 'files' | 'command'> {
  const old = d.files.find((f) => f.id === id)!.name;
  const files = d.files.map((f) => (f.id === id ? { ...f, name } : f));
  // An emptied box leaves nothing to follow, so typing again starts the command over.
  const follows = autoCommand(d, old) || (!d.command.trim() && d.files.length === 1);
  return { files, command: follows ? (name ? runScript(name) : '') : d.command };
}

export function removeScript(d: Draft, id: string): Pick<Draft, 'files' | 'command'> {
  const file = d.files.find((f) => f.id === id);
  return {
    files: d.files.filter((f) => f.id !== id),
    command: file && autoCommand(d, file.name) ? '' : d.command,
  };
}

// ---- Asking an AI -----------------------------------------------------------------------------

/** The pages Skillshare's own hook support was written from. */
const DOCS: Record<string, string> = {
  claude: 'https://code.claude.com/docs/en/hooks',
  codex: 'https://learn.chatgpt.com/docs/hooks',
  gemini: 'https://github.com/google-gemini/gemini-cli/tree/main/docs/hooks',
  copilot: 'https://docs.github.com/en/copilot/reference/hooks-reference',
  droid: 'https://docs.factory.com/harness/hooks',
  qwen: 'https://qwenlm.github.io/qwen-code-docs/en/users/features/hooks/',
  antigravity: 'https://antigravity.google/docs/hooks',
  muse: 'https://meta-models.github.io/muse-code-sdk/1.5/guides/extend/hooks/',
  pi: 'https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/extensions.md',
  'pi-roam': 'https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md',
  omp: 'https://github.com/can1357/oh-my-pi/blob/v18.6.1/docs/extensions.md',
  amp: 'https://ampcode.com/docs/plugin-api',
  opencode: 'https://opencode.ai/docs/plugins/',
  git: 'https://git-scm.com/docs/githooks',
};
const OPENING = 'Write me a hook';
const MOMENT_EN: Record<string, string> = {
  start: 'a conversation starts',
  send: 'you send a message',
  pre: 'before a tool runs',
  post: 'after a tool runs',
  stop: 'the reply ends',
  compact: 'before the conversation is compacted',
  end: 'a conversation ends',
};
const TOOL_EN: Record<Tool, string> = {
  read: 'reading files',
  edit: 'editing files',
  run: 'running commands',
};

export interface Now {
  when: string[];
  tools: Tool[];
  command: string;
  files: { name: string; content: string }[];
}

/** The prompt an AI is given: English but for the user's own sentence. */
export function askPrompt(
  ctx: DraftContext,
  want: string,
  keys: string[],
  system: string,
  now?: Now,
) {
  const agents = keys.map((k) => agentOfKey(ctx.accounts, k));
  const kind = kindOf(agents[0]);
  const fixed = now?.when ?? [];
  const slots: readonly string[] =
    kind === 'git' ? GIT_EVENTS : COLS.filter((c) => keys.some((k) => hasMoment(ctx, k, c)));
  const native = (slot: string) =>
    uniq(agents.map((a) => colEvent(ctx.catalog, a, slot as Col)).filter(Boolean)).join(', ');
  const moment = (s: string) =>
    kind === 'git' ? `- ${s}` : `- ${s}: ${MOMENT_EN[s]} (${native(s)})`;
  const tools = kind === 'talk' ? TOOLS.filter((t) => agents.every((a) => MATCH[a]?.[t])) : [];
  const picks = kind !== 'code' && fixed.length === 0;
  const limited = fixed.some(toolSlot) && now!.tools.length < TOOLS.length;
  const shape = {
    name: 'lowercase letters, digits and -',
    note: 'one sentence about what it does',
    ...(picks && { when: ['pick from above'] }),
    ...(picks && tools.length > 0 && { tools: ['pick from above, empty for every tool'] }),
    ...(kind === 'code'
      ? { code: 'the whole file' }
      : {
          command: 'the command to run',
          files: [{ name: 'check.sh', content: 'script contents' }],
        }),
    needs: 'what has to be installed or prepared, and what you are unsure of; empty if nothing',
  };
  const what =
    kind === 'code'
      ? `a code file ${hookLabel(agents[0])} loads when it starts`
      : kind === 'git'
        ? 'a command Git runs by itself at a fixed moment'
        : 'a command an AI coding agent runs by itself at a fixed moment';
  const rules = [
    'Rules:',
    `- Read the official documentation first and confirm ${kind === 'code' ? 'which events exist and how to block an action' : 'what this moment receives, how to block the action and whether the output reaches the agent'}; do not guess`,
    '- It runs without asking me. Unless I asked for it, do not delete files, send data anywhere or write passwords or tokens',
    ...(kind === 'code'
      ? []
      : [
          '- If it does not fit on one line, put it in files and run it in command as {files}/<file name>; otherwise leave files empty',
        ]),
  ];
  return [
    `${OPENING}. It is ${what}.`,
    `What I want:\n${want.trim() || '(not written yet)'}`,
    `Where it runs:\n${agents.map((a) => `- ${hookLabel(a)}${DOCS[a] ? `, documentation ${DOCS[a]}` : ''}`).join('\n')}\n- The computer runs ${system}`,
    kind !== 'code' &&
      (picks
        ? `Possible moments, pick the best one or several:\n${slots.map(moment).join('\n')}`
        : `The moments are already chosen:\n${fixed.map(moment).join('\n')}${limited ? `\nRun only when: ${now!.tools.map((t) => TOOL_EN[t]).join(', ')}` : ''}`),
    picks &&
      tools.length > 0 &&
      `pre and post can be limited to some tools: ${tools.map((t) => `${t} (${TOOL_EN[t]})`).join(', ')}`,
    kind === 'code' &&
      codeTemplate(agents[0]) &&
      `Start from this:\n${codeTemplate(agents[0]).trim()}`,
    Boolean(now?.command.trim()) &&
      now!.command !== codeTemplate(agents[0]) &&
      `What there is now, change this one:\n${now!.command.trim()}${now!.files.map((f) => `\n\nFile ${f.name}:\n${f.content.trim()}`).join('')}`,
    rules.join('\n'),
    `Answer with one JSON block only, which I paste back into Skillshare:\n\`\`\`json\n${JSON.stringify(shape, null, 2)}\n\`\`\``,
  ]
    .filter(Boolean)
    .join('\n\n');
}

export interface Answer {
  name: string;
  note: string;
  when: string[];
  tools: Tool[];
  command: string;
  files: { name: string; content: string }[];
  needs: string;
}
export type AnswerError = 'prompt' | 'json' | 'noCode' | 'noCommand';

const text = (x: unknown) => (typeof x === 'string' ? x.trim() : '');
const listOf = (x: unknown): unknown[] => (Array.isArray(x) ? x : typeof x === 'string' ? [x] : []);

/** What the AI wrote, or why it cannot be used. */
export function readAnswer(ctx: DraftContext, reply: string, keys: string[]): Answer | AnswerError {
  if (reply.trimStart().startsWith(OPENING)) return 'prompt';
  const kind = kindOf(agentOfKey(ctx.accounts, keys[0]));
  const blocks = [...reply.matchAll(/```[^\s`]*[ \t]*\n([\s\S]*?)\n[ \t]*```/g)]
    .map((m) => m[1])
    .reverse();
  let found: Record<string, unknown> | undefined;
  for (const block of [...blocks, reply.slice(reply.indexOf('{'), reply.lastIndexOf('}') + 1)]) {
    try {
      const value: unknown = JSON.parse(block);
      if (isObject(value)) {
        found = value;
        break;
      }
    } catch {
      // Try the next block.
    }
  }
  if (!found) return 'json';
  const command = text(kind === 'code' ? (found.code ?? found.command) : found.command);
  if (!command) return kind === 'code' ? 'noCode' : 'noCommand';
  return {
    name: text(found.name)
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-|-$/g, '')
      .slice(0, 40),
    note: text(found.note),
    command,
    needs: text(found.needs),
    when: listOf(found.when)
      .map(String)
      .filter((s) =>
        kind === 'git' ? GIT_EVENTS.includes(s) : keys.some((k) => hasMoment(ctx, k, s)),
      ),
    tools: TOOLS.filter((t) => listOf(found.tools).includes(t)),
    // A name with a folder in it would leave the hook's own folder.
    files:
      kind === 'code'
        ? []
        : listOf(found.files)
            .filter(isObject)
            .filter((f) => text(f.name) && typeof f.content === 'string')
            .map((f) => ({
              name: text(f.name).split(/[\\/]/).pop()!,
              content: f.content as string,
            })),
  };
}
