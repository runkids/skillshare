import type { HookExternalRule, HookInventory, HookUnmanaged } from '../../api/hooks';
import { rowEvents } from './hooksImport';
import type { ImportRow } from './hooksImport';
import { isCodeAgent, scopeUnmanaged } from './hooksView';

export type RuleKind = 'command' | 'file';

/** Hooks of a code Agent, and Copilot's, are files, matched by name; the rest are matched by command. */
export const ruleKind = (agent: string): RuleKind =>
  isCodeAgent(agent) || agent === 'copilot' ? 'file' : 'command';

export const rulePattern = (rule: HookExternalRule) => rule.command ?? rule.file ?? '';

export const makeRule = (kind: RuleKind, pattern: string): HookExternalRule => ({
  [kind]: pattern.trim(),
});

/** Mirrors the server: s matches pattern as a whole, * standing for any run of characters. */
export function wildcard(pattern: string, s: string) {
  const parts = pattern.split('*');
  if (parts.length === 1) return s === pattern;
  const first = parts[0];
  const last = parts[parts.length - 1];
  if (!s.startsWith(first) || !s.slice(first.length).endsWith(last)) return false;
  let rest = s.slice(first.length, s.length - last.length);
  for (const part of parts.slice(1, -1)) {
    const i = rest.indexOf(part);
    if (i < 0) return false;
    rest = rest.slice(i + part.length);
  }
  return true;
}

/** Why the server would refuse the rule, as an i18n key, or '' when it would take it. */
export function ruleProblem(rule: HookExternalRule) {
  const pattern = rulePattern(rule);
  if (!pattern) return 'hooks.external.needPattern';
  if (pattern.replace(/\*/g, '') === '') return 'hooks.external.matchesAll';
  if (rule.file !== undefined && /[/\\]/.test(pattern)) return 'hooks.external.notAPath';
  return '';
}

type Obj = Record<string, unknown>;
const isObj = (v: unknown): v is Obj => Boolean(v) && typeof v === 'object' && !Array.isArray(v);

/** Mirrors the server: the handlers of an element, a matcher group's hooks or a named block's. */
function handlers(item: unknown): Obj[] {
  if (!isObj(item)) return [];
  if (Array.isArray(item.hooks)) return item.hooks.filter(isObj);
  if (['type', 'command', 'bash', 'powershell', 'exec', 'prompt', 'url'].some((k) => k in item))
    return [item];
  return Object.values(item).flatMap((v) => (Array.isArray(v) ? v.flatMap(handlers) : []));
}

/** Mirrors the server: what a command handler runs, with a Muse handler's Windows command and onFailure handler; other handler types run none. */
function handlerCommands(h: Obj): string[] {
  if ('type' in h && h.type !== 'command') return [];
  const out = ['command', 'bash', 'powershell', 'commandWindows', 'command_windows'].flatMap((k) =>
    typeof h[k] === 'string' ? [h[k] as string] : [],
  );
  if (typeof h.exec === 'string') {
    const args = Array.isArray(h.args) ? h.args.filter((a) => typeof a === 'string') : [];
    out.push([h.exec, ...args].join(' '));
  }
  if (isObj(h.onFailure)) out.push(...handlerCommands(h.onFailure));
  return out;
}

/** An element's commands, or none when a handler of it runs no command: such an element is never ignored. */
const elementCommands = (items: unknown[]): string[] => {
  const hs = items.flatMap(handlers);
  const commands = hs.map(handlerCommands);
  return hs.length > 0 && commands.every((c) => c.length > 0) ? commands.flat() : [];
};

/**
 * The commands of each element of the hook: an event holds one element per matcher group, while
 * an Antigravity hook is one named block, matched whole across its events.
 */
const elementsOf = (row: ImportRow): string[][] => {
  const lists = Object.values(rowEvents(row)).map((list) => (Array.isArray(list) ? list : []));
  if (row.target === 'antigravity') return [elementCommands(lists.flat())];
  return lists.flatMap((list) => list.map((item) => elementCommands([item])));
};

/** The file or package folder a file rule names this hook by, or '' when it has none. */
export const ruleFile = (row: ImportRow) => row.candidate.source ?? row.candidate.package ?? '';

/** Every command the hook runs, in order. */
export const rowCommands = (row: ImportRow) => elementsOf(row).flat();

/**
 * Whether the rule names some of this hook to ignore: its file, or an element whose every
 * command it matches. The rest of an event stays listed, as the server sorts element by element.
 */
export function ruleMatchesRow(rule: HookExternalRule, row: ImportRow) {
  if (rule.file !== undefined) return ruleFile(row) !== '' && wildcard(rule.file, ruleFile(row));
  return elementsOf(row).some(
    (commands) => commands.length > 0 && commands.every((c) => wildcard(rule.command ?? '', c)),
  );
}

/** A rule for a command's program in any folder, with any arguments. */
export const programRule = (command: string): HookExternalRule => {
  // A quoted program can hold spaces; its closing quote stays in the rule, as in the command.
  const [, program = '', args = ''] =
    /^("[^"]*"|'[^']*'|\S+)(\s[\s\S]*)?$/.exec(command.trim()) ?? [];
  const cut = Math.max(program.lastIndexOf('/'), program.lastIndexOf('\\'));
  const base = cut >= 0 ? `*${program.slice(cut)}` : program;
  return { command: args ? `${base} *` : base };
};

/**
 * A rule for the tool that installed this hook: its file name, or its program in any folder with
 * any arguments, so the rule still holds after the tool moves or changes its arguments. Of an
 * event's commands, the first whose rule names a whole element.
 */
export function suggestRule(row: ImportRow, agent: string): HookExternalRule {
  if (ruleKind(agent) === 'file') return { file: ruleFile(row) };
  return commandRules(row)[0]?.rule ?? programRule(elementsOf(row).flat()[0] ?? '');
}

/**
 * The rules a settings-file hook offers, one per distinct rule its commands give that names a whole
 * element. An event can hold the user's own hooks next to the tool's, so the user picks the command.
 */
export function commandRules(row: ImportRow) {
  const seen = new Set<string>();
  return elementsOf(row)
    .flat()
    .map((command) => ({ command, rule: programRule(command) }))
    .filter(({ rule }) => {
      const key = rulePattern(rule);
      if (seen.has(key) || !ruleMatchesRow(rule, row)) return false;
      seen.add(key);
      return true;
    });
}

/** One hook a rule ignores: its target, its event or file name, and the commands the rule matched. */
export interface IgnoredHook {
  target: string;
  name: string;
  commands: string[];
}

/** The listed hooks in this scope, in the order the server lists them. */
export function scopeHooks(
  data: HookInventory,
  list: HookUnmanaged[],
  project?: string,
): IgnoredHook[] {
  return scopeUnmanaged({ ...data, unmanaged: list }, project).flatMap((u) =>
    u.names.map((name) => ({ target: u.target, name, commands: u.commands?.[name] ?? [] })),
  );
}
