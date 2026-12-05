import type { HookExternalRule, HookInventory, HookUnmanaged } from '../../api/hooks';
import { bindingLines } from './hookCatalog';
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

const commandsOf = (row: ImportRow) =>
  bindingLines(row.candidate.entry.bindings[row.target]).map((l) => l.command);

/** Whether the rule names this hook as another tool's: its file, or every command it runs. */
export function ruleMatchesRow(rule: HookExternalRule, row: ImportRow) {
  if (rule.file !== undefined)
    return Boolean(row.candidate.source) && wildcard(rule.file, row.candidate.source!);
  const commands = commandsOf(row);
  return commands.length > 0 && commands.every((c) => c !== '' && wildcard(rule.command ?? '', c));
}

/**
 * A rule for the tool that installed this hook: its file name, or its program in any folder with
 * any arguments, so the rule still holds after the tool moves or changes its arguments.
 */
export function suggestRule(row: ImportRow, agent: string): HookExternalRule {
  if (ruleKind(agent) === 'file') return { file: row.candidate.source ?? '' };
  const command = commandsOf(row)[0]?.trim() ?? '';
  // A quoted program can hold spaces; its closing quote stays in the rule, as in the command.
  const [, program = '', args = ''] = /^("[^"]*"|'[^']*'|\S+)(\s[\s\S]*)?$/.exec(command) ?? [];
  const cut = Math.max(program.lastIndexOf('/'), program.lastIndexOf('\\'));
  const base = cut >= 0 ? `*${program.slice(cut)}` : program;
  return { command: args ? `${base} *` : base };
}

/** How many of the listed hooks are in this scope, in all and per target in first-seen order. */
export function scopeCounts(data: HookInventory, list: HookUnmanaged[], project?: string) {
  const scoped = scopeUnmanaged({ ...data, unmanaged: list }, project);
  const byTarget = new Map<string, number>();
  for (const u of scoped) byTarget.set(u.target, (byTarget.get(u.target) ?? 0) + u.names.length);
  const names = scoped.flatMap((u) => u.names);
  return { count: names.length, names, byTarget: [...byTarget] };
}
