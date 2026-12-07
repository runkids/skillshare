/**
 * Reads the details an unpacked plugin's server update carries (internal/bundle
 * mcpRunChanges and describeMCPDiff): "changed: args, env", then per field that
 * decides what the server runs, "args: old → new", or "args: now new" when the old
 * value is not the plugin's to show.
 */
export interface RunChange {
  field: string;
  before?: string;
  after: string;
}
export interface RunDiff {
  changes: RunChange[];
  /** Changed fields whose values are not shown, such as env or headers. */
  also: string[];
  /** Any line this does not read, shown as it came. */
  other: string[];
}

const ARROW = ' → ';

export function parseRunDiff(details: string[]): RunDiff {
  const changes: RunChange[] = [];
  let changed: string[] = [];
  const other: string[] = [];
  for (const line of details) {
    if (line.startsWith('changed: ')) {
      changed = line.slice('changed: '.length).split(', ');
      continue;
    }
    const m = /^(command|args|url): (.*)$/.exec(line);
    if (!m) {
      if (line !== 'configuration updated') other.push(line);
      continue;
    }
    const [, field, rest] = m;
    const at = rest.indexOf(ARROW);
    // "now" first: the new value alone may hold an arrow of its own.
    if (rest.startsWith('now ')) changes.push({ field, after: rest.slice('now '.length) });
    else if (at >= 0)
      changes.push({ field, before: rest.slice(0, at), after: rest.slice(at + ARROW.length) });
    else changes.push({ field, after: rest });
  }
  const shown = new Set(changes.map((c) => c.field));
  return { changes, also: changed.filter((f) => !shown.has(f)), other };
}

/** The words of a value, each marked when it is not in the other value's common start or end. */
export function markWords(value: string, other: string): { text: string; changed: boolean }[] {
  const a = value.split(' ');
  const b = other.split(' ');
  let head = 0;
  while (head < a.length && head < b.length && a[head] === b[head]) head++;
  let tail = 0;
  while (
    tail < a.length - head &&
    tail < b.length - head &&
    a[a.length - 1 - tail] === b[b.length - 1 - tail]
  )
    tail++;
  return a.map((text, i) => ({ text, changed: i >= head && i < a.length - tail }));
}
