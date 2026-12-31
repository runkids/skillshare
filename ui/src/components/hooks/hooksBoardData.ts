import {
  Archive,
  CheckCheck,
  DoorClosed,
  Ellipsis,
  FileCode,
  GitBranch,
  MessageCircle,
  MessageSquarePlus,
  ShieldQuestion,
  Wrench,
  type LucideIcon,
} from 'lucide-react';
import type { HookEntry } from '../../api/hooks';
import { plural, type useT } from '../../i18n';
import { rulePattern } from './hooksExternal';
import { copyDraft, type HookCatalog } from './hookCatalog';
import { uniq } from '../../lib/uniq';
import { matcherTool, MATCH, SLOTS, TOOLS, type Slot } from './hookMoments';
import { brokenHooks, type HookOwner, type ModelHook } from './hooksModel';
import {
  agentOfKey,
  bindingToDraft,
  draftToBinding,
  fileName,
  isCodeAgent,
  keyLabel,
  rootName,
} from './hooksView';

export const ICON: Record<Slot, LucideIcon> = {
  start: MessageSquarePlus,
  send: MessageCircle,
  pre: ShieldQuestion,
  post: Wrench,
  stop: CheckCheck,
  compact: Archive,
  end: DoorClosed,
  git: GitBranch,
  code: FileCode,
  other: Ellipsis,
};

type TFunction = ReturnType<typeof useT>;

/** The card a hook stands under on the right: its project's on the global page, else its Agent or account. */
export const destOf = (owner: HookOwner | undefined, hook: ModelHook, project?: string) =>
  owner?.project && !project ? `p:${owner.project}` : hook.key;

export const destName = (accounts: Record<string, string>, dest: string) =>
  dest.startsWith('p:') ? rootName(dest.slice(2)) : keyLabel(accounts, dest);

export const ownerTitle = (owner: HookOwner) => owner.note || owner.name;

/** A blocked program that has nothing left in any file is known only by its rule. */
export const ruleName = (rule: { command?: string; file?: string }) => {
  const pattern = rulePattern(rule);
  return fileName(pattern.split(' ')[0]) || pattern;
};

export const slotName = (t: TFunction, slot: Slot) => t(`hooks.board.slot.${slot}`);
export const slotWhat = (t: TFunction, slot: Slot) => t(`hooks.board.what.${slot}`);

/** One hook's moment in plain words, with the tool it waits for. */
export function whenOf(t: TFunction, hook: ModelHook): string {
  const { slot, event } = hook;
  if (slot === 'git') {
    const git = /^(pre|post)-(.+)$/.exec(event);
    return git ? t(`hooks.board.when.git.${git[1]}`, { action: git[2] }) : event;
  }
  if (slot === 'other') {
    if (/permission/i.test(event)) return t('hooks.board.when.permission');
    if (/error|fail/i.test(event)) return t('hooks.board.when.error');
    if (/notif/i.test(event)) return t('hooks.board.when.notify');
    return t('hooks.board.when.other');
  }
  if (/fail/i.test(event)) return t('hooks.board.when.toolFailed');
  const tool = slot === 'pre' || slot === 'post' ? matcherTool(hook.matcher) : undefined;
  return tool ? t(`hooks.board.when.${slot}.${tool}`) : t(`hooks.board.when.${slot}`);
}

/** The same for a few of them, as the line a row says. */
export function whenAll(t: TFunction, hooks: ModelHook[]) {
  const when = uniq(
    [...hooks]
      .sort((a, b) => SLOTS.indexOf(a.slot) - SLOTS.indexOf(b.slot))
      .map((h) => whenOf(t, h)),
  );
  return when.length > 2
    ? t('hooks.board.when.many', { count: when.length })
    : t('hooks.board.when.runs', { when: when.join(t('hooks.board.listSep')) });
}

/** The tools a matcher waits for, in words; the matcher itself when it is something else. */
export function matchWords(t: TFunction, agent: string, matcher: string) {
  if (!matcher) return '';
  const given = matcher.split('|');
  const names = (tool: (typeof TOOLS)[number]) => MATCH[agent]?.[tool]?.split('|') ?? [];
  const tools = TOOLS.filter((tool) => names(tool).some((x) => given.includes(x)));
  // One name with no word of its own would be left out without a trace.
  return given.every((x) => TOOLS.some((tool) => names(tool).includes(x)))
    ? tools.map((tool) => t(`hooks.board.tool.${tool}`)).join(t('hooks.board.listSep'))
    : matcher;
}

/** How many hooks, in how many Agents. */
export const countIn = (t: TFunction, hooks: number, agents: number) =>
  [
    t(plural('hooks.board.hookCount', hooks), { count: hooks }),
    t(plural('hooks.compose.agentCount', agents), { count: agents }),
  ].join(t('hooks.board.listSep'));

export interface OwnerState {
  tone: '' | 'bad' | 'warn' | 'wait';
  /** A translation key; blank when the hooks simply run. */
  key: string;
}

/** Missing-script hooks that can be removed: Skillshare's own go with their hook. */
export const removableLost = (owner: HookOwner, lost: ModelHook[]) =>
  owner.mine ? lost : lost.filter((h) => h.native?.removable);

/** The one word a card says about its hooks, the worst first. */
export function ownerState(owner: HookOwner, hooks: ModelHook[] = owner.hooks): OwnerState {
  if (owner.blocked) return { tone: '', key: 'hooks.board.state.blocked' };
  if (owner.problem) return { tone: 'bad', key: 'hooks.fix.needed' };
  if (brokenHooks(hooks).length) return { tone: 'bad', key: 'hooks.board.state.missing' };
  if (owner.off) return { tone: '', key: 'hooks.disabled' };
  if (owner.conflicts.length) return { tone: 'warn', key: 'hooks.board.state.conflict' };
  if (hooks.some((h) => h.state === 'wait')) return { tone: 'wait', key: 'hooks.board.state.wait' };
  if (hooks.some((h) => h.state === 'leaving'))
    return { tone: 'wait', key: 'hooks.board.state.leaving' };
  if (hooks.some((h) => h.state === 'held')) return { tone: 'warn', key: 'hooks.board.state.held' };
  return { tone: '', key: '' };
}

/** What an Agent runs today: written to its file, and its script there to run. */
export const runsNow = (hook: ModelHook) =>
  (hook.state === 'live' ||
    hook.state === 'leaving' ||
    // Held, but still in the file: sync could not take it out.
    (hook.state === 'held' && Boolean(hook.native))) &&
  brokenHooks([hook]).length === 0;

/** A command entry's events rewritten for another Agent, or undefined when something would be lost. */
export function wireBinding(
  catalog: HookCatalog | undefined,
  entry: HookEntry,
  accounts: Record<string, string>,
  to: string,
): HookEntry['bindings'][string] | undefined {
  const from = Object.keys(entry.bindings).find((key) => entry.bindings[key].events);
  if (!from) return undefined;
  const agent = agentOfKey(accounts, to);
  const source = agentOfKey(accounts, from);
  if (agent === 'git' || isCodeAgent(agent) || !catalog?.[agent]) return undefined;
  const binding = entry.bindings[from];
  // A field the copy does not carry would be dropped without a word.
  const plain = Object.values(binding.events ?? {}).every(
    (list) =>
      Array.isArray(list) &&
      list.every((item: Record<string, unknown>) => {
        const handlers = Array.isArray(item.hooks) ? item.hooks : [item];
        const known = ['type', 'command', 'bash', 'timeout', 'timeoutSec', 'matcher', 'hooks'];
        return [item, ...handlers].every((h) =>
          Object.keys(h as object).every((k) => known.includes(k)),
        );
      }),
  );
  if (!plain) return undefined;
  const draft = bindingToDraft(source, binding);
  if (draft.mode !== 'simple') return undefined;
  // Tool names differ per Agent, so a matcher is carried over only as the one tool it names.
  let lost = false;
  const rows = draft.rows.map((row) => {
    const own = row.handler.matcher;
    const matcher = row.shape !== 'flat' ? row.matcher : typeof own === 'string' ? own : '';
    if (!matcher.trim()) return row;
    const tool = matcherTool(matcher);
    const name = tool && MATCH[agent]?.[tool];
    if (!name) lost = true;
    return { ...row, matcher: name ?? '' };
  });
  if (lost) return undefined;
  const copy = copyDraft(catalog, source, agent, { ...draft, rows });
  if (copy.notes.some((n) => n.kind === 'none') || copy.droppedMatchers.length) return undefined;
  return draftToBinding(agent, copy.draft);
}

/** The hooks of a program that can be taken out of their files. */
export const removableIds = (owner: HookOwner) =>
  owner.hooks.filter((h) => h.native?.removable).map((h) => h.id);
export const adoptable = (owner: HookOwner) => owner.hooks.some((h) => h.native?.importable);

/** The hooks that reach one Agent card. */
export const destHooks = (
  hooks: ModelHook[],
  owners: HookOwner[],
  dest: string,
  project?: string,
) =>
  hooks.filter(
    (h) =>
      destOf(
        owners.find((o) => o.id === h.owner),
        h,
        project,
      ) === dest,
  );

const URGENT = ['bad', 'warn', 'wait', ''];
/** What needs a hand comes first, what is off or blocked last; the rest keeps its order. */
export const urgency = (owner: HookOwner, hooks: ModelHook[]) =>
  owner.off || owner.blocked ? URGENT.length : URGENT.indexOf(ownerState(owner, hooks).tone);

/**
 * How many rows each group gets when only `most` can be drawn at a size that reads. A group that
 * gets fewer than it has gives its last row to the one that says how many there are.
 */
export function shareRows(sizes: number[], most: number): number[] {
  let left = most;
  const rows = sizes.map(() => 0);
  // The smallest first: what it does not need goes to the others.
  [...sizes.keys()]
    .sort((a, b) => sizes[a] - sizes[b])
    .forEach((i, n, all) => {
      rows[i] = Math.min(sizes[i], Math.max(3, Math.floor(left / (all.length - n))));
      left -= rows[i];
    });
  return rows;
}
