import { useMemo } from 'react';
import type { Target } from '../../api/client';
import { useAvailableTargetsQuery, useMcpQuery } from '../../hooks/useSharedQueries';
import { staleTimes } from '../../lib/queryKeys';
import { lateTargets } from '../relation-map/useMapSync';
import { useSyncPlan } from './useSyncPlan';

/** Where a target stands against what a sync would do now. */
export type SyncMark = 'late' | 'ok' | 'unknown';

/**
 * One rule for the Overview, the Targets page and the relation map. Something waits for the target:
 * late, whatever else is unknown. Nothing waits: in step, unless the comparison is not done or a part
 * left out of the sync (`held`) would have changed the target.
 */
export const syncMark = (late: boolean, held: boolean, ready: boolean): SyncMark =>
  late ? 'late' : held || !ready ? 'unknown' : 'ok';

/**
 * What a list of targets shows for one that has no problem of its own. Its count of skills still to
 * link says more than "not synced" and is known before the plan is, so it is shown in both cases.
 */
export const targetStatus = (
  mark: SyncMark,
  pending: number,
  ready: boolean,
): 'pending' | 'late' | 'ok' | 'none' =>
  pending > 0 && (mark === 'late' || !ready)
    ? 'pending'
    : mark === 'late'
      ? 'late'
      : mark === 'ok'
        ? 'ok'
        : 'none';

/** The mark of each target by name, for a page that lists targets. */
export function useTargetMarks(targets: Target[]) {
  const { plan, ready } = useSyncPlan();
  const { data: known } = useAvailableTargetsQuery();
  const { data: mcp } = useMcpQuery({ staleTime: staleTimes.extras });
  return useMemo(() => {
    const accounts = mcp?.source.accounts;
    const late = lateTargets(plan.items, targets, known?.targets ?? [], accounts);
    const held = lateTargets(plan.held, targets, known?.targets ?? [], accounts, true);
    return (name: string) => syncMark(late.has(name), plan.unsure || held.has(name), ready);
  }, [plan, ready, targets, known, mcp]);
}
