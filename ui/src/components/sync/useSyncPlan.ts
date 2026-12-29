import { useMemo } from 'react';
import {
  useDiffQuery,
  useExtrasDiffQuery,
  useHooksQuery,
  useMcpQuery,
  useSyncedTargetsQuery,
} from '../../hooks/useSharedQueries';
import { staleTimes } from '../../lib/queryKeys';
import {
  extraGroups,
  resourceGroups,
  reviewSyncConfig,
  syncItems,
  type Part,
  type SyncItem,
} from './syncView';

/** A part a sync leaves out: it has conflicts, or what it would write could not be worked out. */
export interface Blocked {
  part: 'mcp' | 'hooks';
  error?: string;
}

const ALL: Set<Part> = new Set<Part>(['skill', 'agent', 'extra', 'mcp', 'hooks']);

/** A stand-in change for each place a part writes to, for a part whose real changes are unknown. */
export const reachItems = (part: 'mcp' | 'hooks', names: string[], roots = false): SyncItem[] =>
  names.map((name) => ({
    key: `${part}:${name}`,
    row: { key: name, part, name, icon: 'conflict', text: null, counts: false },
    group: { key: name, part, name, rows: [], ...(roots && { root: name }) },
    targets: [name],
  }));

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
        error: mcp.data?.previewError || mcp.error?.message,
        conflict: config.mcpBlocked,
      },
      {
        part: 'hooks' as const,
        error: hooks.data?.previewError || hooks.error?.message,
        conflict: config.hooksBlocked,
      },
    ].filter((x) => x.error || x.conflict);
    // A part that could not be compared: everywhere it writes when that is known. The hooks list
    // names every target and project root; MCP's paths leave out a file it could not settle on, which
    // may be the very reason it failed, so there is no list for it.
    const reach = {
      mcp: undefined,
      hooks: hooks.data?.targets && [
        ...reachItems(
          'hooks',
          hooks.data.targets.map((tg) => tg.name),
        ),
        ...reachItems(
          'hooks',
          Object.keys({ ...hooks.data.source?.projects, ...hooks.data.projectPaths }),
          true,
        ),
      ],
    };
    const failed = blocked.filter((x) => x.error);
    return {
      items,
      /**
       * Where a part left out could write: what it would change when it has conflicts, everywhere it
       * goes when it could not be compared. Of these targets nothing can be said.
       */
      held: [
        ...syncItems([
          ...(config.mcpBlocked ? config.mcpRows : []),
          ...(config.hooksBlocked ? config.hookRows : []),
        ]),
        ...failed.flatMap((x) => reach[x.part] ?? []),
      ],
      /** A part failed before it could even say where it goes: nothing can be said of any target. */
      unsure: failed.some((x) => !reach[x.part]),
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
