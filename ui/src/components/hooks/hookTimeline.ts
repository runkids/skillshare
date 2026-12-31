import { catalogEvent, matchEvent, type HookCatalog } from './hookCatalog';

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

export const momentKey = (m: Moment) => `hooks.timeline.moment.${m.toLowerCase()}`;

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
/** The events a target has at a moment: its general one first, then the ones for some calls only. */
export function momentEvents(catalog: HookCatalog, agent: string, moment: Moment): string[] {
  const match = matchEvent(catalog, agent, moment);
  if (match.kind === 'none') return [];
  const also = (ALSO[moment] ?? []).filter(
    (n) => n !== match.event && catalogEvent(catalog, agent, n),
  );
  return [match.event, ...also];
}
