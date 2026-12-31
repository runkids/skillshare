import type { HookCatalog } from './hookCatalog';
import { momentEvents, type Moment } from './hookTimeline';

/** The points of one conversation, in the order they happen. */
export const COLS = ['start', 'send', 'pre', 'post', 'stop', 'compact', 'end'] as const;
export type Col = (typeof COLS)[number];
/** Where a hook sits: a point of the conversation, a Git command, an Agent loading a code file, or another event. */
export type Slot = Col | 'git' | 'code' | 'other';
export const SLOTS: readonly Slot[] = [...COLS, 'git', 'code', 'other'];

/** One conversation from start to end; compaction only happens when the context fills up. */
export const WALK: readonly Col[] = COLS.filter((c) => c !== 'compact');

export const COL_MOMENT: Record<Col, Moment> = {
  start: 'SessionStart',
  send: 'UserPromptSubmit',
  pre: 'PreToolUse',
  post: 'PostToolUse',
  stop: 'Stop',
  compact: 'PreCompact',
  end: 'SessionEnd',
};

/** The event an Agent calls this point by, or '' when it has none. */
export const colEvent = (catalog: HookCatalog | undefined, agent: string, col: Col): string =>
  catalog?.[agent] ? (momentEvents(catalog, agent, COL_MOMENT[col])[0] ?? '') : '';

/** The point of the conversation a command Agent's event belongs to. */
export function eventSlot(catalog: HookCatalog | undefined, agent: string, event: string): Slot {
  if (agent === 'git') return 'git';
  if (!catalog?.[agent]) return 'other';
  // Copilot reads two spellings of the same event; the others know only their own.
  const same = (catalog[agent].aliases ?? []).includes(event)
    ? (name: string) => name.toLowerCase() === event.toLowerCase()
    : (name: string) => name === event;
  return COLS.find((col) => momentEvents(catalog, agent, COL_MOMENT[col]).some(same)) ?? 'other';
}

export type Tool = 'read' | 'edit' | 'run';
export const TOOLS: readonly Tool[] = ['read', 'edit', 'run'];

/**
 * The tool names each Agent's matcher sees, from its own documentation (checked 2026-12-30). A
 * missing tool cannot be picked for that Agent.
 */
export const MATCH: Record<string, Partial<Record<Tool, string>>> = {
  claude: { read: 'Read', edit: 'Edit|Write', run: 'Bash' },
  codex: { edit: 'apply_patch', run: 'Bash' },
  gemini: {
    read: 'read_file|read_many_files',
    edit: '^(write_file|replace)$',
    run: 'run_shell_command',
  },
  copilot: { read: 'view', edit: 'edit|create|apply_patch', run: 'bash|powershell' },
  cursor: { read: 'Read', edit: 'Write', run: 'Shell' },
  droid: { read: 'Read', edit: 'Edit|Create|ApplyPatch', run: 'Execute' },
  qwen: { read: '^read_file$', edit: '^(write_file|edit)$', run: '^run_shell_command$' },
  antigravity: { read: 'read_file', edit: 'write_file|edit_file', run: 'run_command' },
  muse: { read: 'Read', edit: 'Edit|Write', run: 'Bash' },
};

/** The one kind of tool a matcher waits for, in any Agent's spelling; undefined when it is something else. */
export function matcherTool(matcher: string): Tool | undefined {
  const words = matcher.match(/[A-Za-z_]+/g) ?? [];
  if (words.length === 0) return undefined;
  const names = (tool: Tool) =>
    new Set(Object.values(MATCH).flatMap((m) => m[tool]?.match(/[A-Za-z_]+/g) ?? []));
  return TOOLS.find((tool) => {
    const known = names(tool);
    return words.every((w) => known.has(w));
  });
}
