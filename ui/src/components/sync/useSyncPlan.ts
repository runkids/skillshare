import { useMemo } from 'react';
import {
  useDiffQuery,
  useExtrasDiffQuery,
  useHooksQuery,
  useMcpQuery,
  useSyncedTargetsQuery,
} from '../../hooks/useSharedQueries';
import { staleTimes } from '../../lib/queryKeys';
import { extraGroups, resourceGroups, reviewSyncConfig, syncItems, type Part } from './syncView';

/** A part a sync leaves out: it has conflicts, or what it would write could not be worked out. */
export interface Blocked {
  part: 'mcp' | 'hooks';
  error?: string;
}

const ALL: Set<Part> = new Set<Part>(['skill', 'agent', 'extra', 'mcp', 'hooks']);

/**
 * What a sync would do now: the same list as the Sync page with every part on. The sidebar keeps
 * these comparisons fresh, so reading them here asks for nothing more.
 */
export function useSyncPlan() {
  const targets = useSyncedTargetsQuery();
  const diff = useDiffQuery();
  const extras = useExtrasDiffQuery();
  const mcp = useMcpQuery({ staleTime: staleTimes.extras });
  const hooks = useHooksQuery({ staleTime: staleTimes.extras });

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
    // A comparison that failed is left out like one with conflicts: the rest is still known.
    const blocked: Blocked[] = [
      {
        part: 'mcp' as const,
        error: mcp.data?.previewError ?? mcp.error?.message,
        conflict: config.mcpBlocked,
      },
      {
        part: 'hooks' as const,
        error: hooks.data?.previewError ?? hooks.error?.message,
        conflict: config.hooksBlocked,
      },
    ].filter((x) => x.error || x.conflict);
    return {
      items,
      /** What the parts left out would change: of the targets these go to, nothing can be said. */
      held: syncItems([
        ...(config.mcpBlocked ? config.mcpRows : []),
        ...(config.hooksBlocked ? config.hookRows : []),
      ]),
      /** A part could not be compared at all: where nothing else waits, nothing can be said. */
      unsure: blocked.some((x) => x.error),
      config,
      blocked,
      count: planned.filter((i) => i.row.counts).length + config.count,
    };
  }, [diff.data, targets.data, extras.data, mcp.data, hooks.data, mcp.error, hooks.error]);
  return {
    plan,
    /** Not known yet, or the comparison of skills, agents or extras failed: there is nothing to offer. */
    ready:
      [diff, targets, extras].every((q) => q.data) &&
      [mcp, hooks].every((q) => q.data || q.isError),
    hasExtras: !!extras.data?.extras.length,
  };
}
