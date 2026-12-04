import type { Skill } from '../api/client';

/**
 * Skills installed from the same repository and branch are updated by one download: the server
 * fetches the repository for the first of them and settles the others with it (`skillBatch` in
 * internal/server/handler_update.go), so their results all arrive once that download is done.
 */
export function sharedFetchKey(unit: {
  isRepo: boolean;
  items: Pick<Skill, 'kind' | 'repoUrl' | 'branch'>[];
}): string | undefined {
  const skill = unit.items[0];
  if (unit.isRepo || skill?.kind !== 'skill' || !skill.repoUrl) return undefined;
  return `${skill.repoUrl}#${skill.branch ?? ''}`;
}

/** Splits names into runs that finish together: each shares one download, or stands alone. A run
 * sits where its first name was, so the flattened runs keep the order except for moving names that
 * share a download next to each other. */
export function groupBySharedFetch(
  names: string[],
  keyOf: (name: string) => string | undefined,
): string[][] {
  const groups = new Map<string, string[]>();
  const runs: string[][] = [];
  for (const name of names) {
    const key = keyOf(name);
    const group = key === undefined ? undefined : groups.get(key);
    if (group) {
      group.push(name);
      continue;
    }
    const run = [name];
    if (key !== undefined) groups.set(key, run);
    runs.push(run);
  }
  return runs;
}

/** Whether the rows under way are all waiting on one download, rather than each on its own (a row
 * retried mid-run is under way beside the run's own). */
export function sharesOneFetch(keys: (string | undefined)[]): boolean {
  return keys.length > 1 && keys[0] !== undefined && keys.every((k) => k === keys[0]);
}
