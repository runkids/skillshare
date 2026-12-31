import type { HookCandidate, HookEntry } from '../../api/hooks';
import { lineDiff } from '../instructions/instructionsView';
import { runsOf } from './hookTimeline';

/** The named events of a hooks file, as text to read side by side; the whole text when it is not such a file. */
export function eventsText(text: string, events: readonly string[]): string {
  try {
    const hooks = (JSON.parse(text) as { hooks?: Record<string, unknown> }).hooks;
    const picked = events.filter((e) => hooks?.[e] !== undefined);
    if (!picked.length) return text;
    return JSON.stringify(
      { hooks: Object.fromEntries(picked.map((e) => [e, hooks![e]])) },
      null,
      2,
    );
  } catch {
    return text;
  }
}

/** The 0-based lines only one side has, for each side. */
export function changedLines(before: string, after: string) {
  const at = { del: 0, add: 0 };
  const out = { del: [] as number[], add: [] as number[] };
  for (const { kind } of lineDiff(before, after)) {
    if (kind !== 'same') out[kind].push(at[kind]);
    if (kind !== 'add') at.del++;
    if (kind !== 'del') at.add++;
  }
  return out;
}

/**
 * The entry with what the file holds in place of the changed events, or undefined when that would
 * lose something: the file must hold every command of the events being replaced, or their stand-ins.
 */
export function keepFile(
  entry: HookEntry,
  key: string,
  candidates: HookCandidate[],
  commands: readonly string[],
): HookEntry | undefined {
  const binding = entry.bindings[key];
  if (!binding?.events) return undefined;
  const events = { ...binding.events };
  let changed = false;
  for (const candidate of candidates) {
    for (const [event, list] of Object.entries(candidate.entry.bindings[key]?.events ?? {})) {
      if (!events[event] || !Array.isArray(list)) continue;
      // Hooks of others at the same moment stay theirs.
      const copies = list.filter((item) => {
        const runs = runsOf([item]);
        return runs.length > 0 && runs.every((r) => commands.includes(r.command));
      });
      const theirs = runsOf(copies);
      if (theirs.length === 0) continue;
      // A list with more than the changed command also holds elements that are in place.
      if (runsOf(events[event]).length !== theirs.length) return undefined;
      events[event] = copies;
      changed = true;
    }
  }
  return changed
    ? { ...entry, bindings: { ...entry.bindings, [key]: { ...binding, events } } }
    : undefined;
}
