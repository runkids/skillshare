import { hookAgentOf } from '../hooks/hooksView';
import { useMemo, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import type { AvailableTarget, Target } from '../../api/client';
import { plural, useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { targetOf } from '../extras/TargetMark';
import { mcpClient } from '../mcp/mcpView';
import { runErrorText, runSync, type SyncItem } from '../sync/syncView';
import { useSyncPlan } from '../sync/useSyncPlan';
import { within, type RelationMap } from './mapModel';

export type { Blocked } from '../sync/useSyncPlan';

/** The destinations on the map that one change goes to. */
export function destsOf(map: RelationMap, { group, targets }: SyncItem): string[] {
  if (group.root) return [`project:${group.root}`].filter((id) => map.byId.has(id));
  if (group.part === 'extra') return [map.byPath.get(group.path ?? '') ?? ''].filter(Boolean);
  return [
    ...new Set(
      targets.flatMap((name) =>
        map.dests
          .filter(
            (d) =>
              d.id === name ||
              d.targets.some(
                (tg) =>
                  tg.name === name ||
                  // A target that shares another's hooks file (the Antigravity CLI) is named by it.
                  (group.part === 'hooks' && hookAgentOf(tg.name) === name),
              ) ||
              (group.part === 'mcp' && d.mcp === mcpClient(name)),
          )
          .map((d) => d.id),
      ),
    ),
  ];
}

/**
 * The targets, by name, that a change goes to: the rule of `destsOf` for a page that lists targets
 * and has no map. Keep the two in step.
 */
export function lateTargets(
  items: SyncItem[],
  targets: Target[],
  known: AvailableTarget[],
  accounts: Record<string, unknown> = {},
  /** Rows a sync would not write count too: a conflict in a part that is held back. */
  every = false,
): Set<string> {
  const own = targets.filter((tg) => !tg.project);
  const client = (name: string) => (accounts[name] ? name : mcpClient(name));
  const late = new Set<string>();
  for (const { row, group, targets: names } of items) {
    if (!row.counts && !every) continue;
    if (group.root) {
      for (const tg of targets) if (tg.project === group.root) late.add(tg.name);
    } else if (group.part === 'extra') {
      const path = group.path ?? '';
      const name =
        own.find((tg) => tg.configDir && within(path, tg.configDir))?.name ?? targetOf(path, known);
      if (name && own.some((tg) => tg.name === name)) late.add(name);
    } else {
      for (const name of names)
        for (const tg of own)
          if (
            tg.name === name ||
            (group.part === 'mcp' && client(tg.name) === mcpClient(name)) ||
            (group.part === 'hooks' && hookAgentOf(tg.name) === name)
          )
            late.add(tg.name);
    }
  }
  return late;
}

/** What a sync would do now, and doing all of it. The same list and the same run as the Sync page with every part on. */
export function useMapSync(map: RelationMap) {
  const t = useT();
  const queryClient = useQueryClient();
  const { plan: base, ready, hasExtras } = useSyncPlan();
  const [error, setError] = useState('');

  const plan = useMemo(
    () => ({
      ...base,
      late: new Set(base.items.filter((i) => i.row.counts).flatMap((i) => destsOf(map, i))),
      // Conflicts too: the part they hold back says nothing of where they are.
      held: new Set(base.held.flatMap((i) => destsOf(map, i))),
    }),
    [map, base],
  );
  // A running sync keeps showing what it is doing, not what is left as each comparison comes back.
  const [doing, setDoing] = useState<typeof plan | null>(null);

  /** True when everything synced; otherwise `error` says what did not. */
  const run = async () => {
    setDoing(plan);
    setError('');
    let done = false;
    try {
      const { failures, listingError } = await runSync({
        resources: 'both',
        extras: hasExtras,
        ...plan.config.run,
        force: false,
      });
      if (failures.length > 0)
        setError(
          `${t(plural('sync.toast.failed', failures.length), { count: failures.length })}: ${failures[0].target}, ${failures[0].error}`,
        );
      else if (listingError) setError(`${t('sync.listing.failed')} ${listingError}`);
      else done = true;
    } catch (err) {
      setError(runErrorText(t, err));
    }
    await invalidate(queryClient, 'syncRan');
    setDoing(null);
    return done;
  };
  return {
    ...(doing ?? plan),
    ready,
    running: !!doing,
    error,
    clearError: () => setError(''),
    run,
  };
}
