import { useMemo, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import {
  useDiffQuery,
  useExtrasDiffQuery,
  useHooksQuery,
  useMcpQuery,
  useSyncedTargetsQuery,
} from '../../hooks/useSharedQueries';
import { plural, useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { staleTimes } from '../../lib/queryKeys';
import {
  extraGroups,
  resourceGroups,
  reviewSyncConfig,
  runErrorText,
  runSync,
  syncItems,
  type Part,
  type SyncItem,
} from '../sync/syncView';
import { mcpClient } from '../mcp/mcpView';
import type { RelationMap } from './mapModel';

/** A part a sync leaves out: it has conflicts, or what it would write could not be worked out. */
export interface Blocked {
  part: 'mcp' | 'hooks';
  error?: string;
}

const ALL: Set<Part> = new Set<Part>(['skill', 'agent', 'extra', 'mcp', 'hooks']);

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
              d.targets.some((tg) => tg.name === name) ||
              (group.part === 'mcp' && d.mcp === mcpClient(name)),
          )
          .map((d) => d.id),
      ),
    ),
  ];
}

/** What a sync would do now, and doing all of it. The same list and the same run as the Sync page with every part on. */
export function useMapSync(map: RelationMap) {
  const t = useT();
  const queryClient = useQueryClient();
  const targets = useSyncedTargetsQuery();
  const diff = useDiffQuery();
  const extras = useExtrasDiffQuery();
  const mcp = useMcpQuery({ staleTime: staleTimes.extras });
  const hooks = useHooksQuery({ staleTime: staleTimes.extras });
  const [error, setError] = useState('');

  const plan = useMemo(() => {
    const resources = resourceGroups(
      diff.data?.diffs ?? [],
      targets.data?.targets ?? [],
      ALL,
      false,
      { skill: diff.data?.ignored_skills, agent: diff.data?.agent_ignored_skills },
    ).groups;
    const config = reviewSyncConfig(mcp.data?.plan, hooks.data?.plan);
    const planned = syncItems([...resources, ...extraGroups(extras.data?.extras ?? [], false)]);
    // A part with conflicts is left out of the sync as a whole.
    const items = [
      ...planned,
      ...syncItems([
        ...(config.mcpBlocked ? [] : config.mcpRows),
        ...(config.hooksBlocked ? [] : config.hookRows),
      ]),
    ];
    const blocked: Blocked[] = [
      { part: 'mcp' as const, error: mcp.data?.previewError, conflict: config.mcpBlocked },
      { part: 'hooks' as const, error: hooks.data?.previewError, conflict: config.hooksBlocked },
    ].filter((x) => x.error || x.conflict);
    return {
      items,
      config,
      blocked,
      count: planned.filter((i) => i.row.counts).length + config.count,
      late: new Set(items.filter((i) => i.row.counts).flatMap((i) => destsOf(map, i))),
    };
  }, [map, diff.data, targets.data, extras.data, mcp.data, hooks.data]);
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
        extras: !!extras.data?.extras.length,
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
    /** Not known yet, or the comparison itself failed: there is nothing to offer. */
    ready: [diff, targets, extras, mcp, hooks].every((q) => q.data),
    running: !!doing,
    error,
    clearError: () => setError(''),
    run,
  };
}
