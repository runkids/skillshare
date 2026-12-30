import type { HookCandidate, HookEntry } from '../../api/hooks';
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
      const theirs = runsOf(list);
      if (!events[event] || !theirs.some((r) => commands.includes(r.command))) continue;
      // A list with more than the changed command also holds elements that are in place.
      if (runsOf(events[event]).length !== theirs.length) return undefined;
      events[event] = list;
      changed = true;
    }
  }
  return changed
    ? { ...entry, bindings: { ...entry.bindings, [key]: { ...binding, events } } }
    : undefined;
}
