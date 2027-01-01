import { useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { pluginsApi, type RoamInventory } from '../../api/plugins';
import { staleTimes } from '../../lib/queryKeys';
import { useT } from '../../i18n';
import { isRoamNotRunning, pluginErrorMessage } from './pluginError';
import type { BatchItem } from './pluginsFlow';
import { roamMove, type RoamSource } from './roamCommand';

export const roamKey = ['plugins', 'pi-roam', 'default'] as const;

/** The sources a check covers, and what the last one found for them. */
function findings(inventory?: RoamInventory) {
  const eligible = (inventory?.sources ?? []).filter(
    (s) => !s.pinned && !s.source.startsWith('dir:') && s.state.kind === 'ready',
  );
  const behind = eligible.filter((s) => s.update?.result.kind === 'available');
  const planned = (action: string) => (s: RoamSource) =>
    !!inventory?.plans.some((p) => p.action === action && p.source === s.source);
  const inRoam = behind.filter((s) => !planned('update')(s));
  return {
    eligible,
    updates: behind.filter(planned('update')),
    /** Behind, but updated in Pi Roam: not managed here, or something there has to be settled first. */
    inRoam,
    /** Those of them Skillshare can start managing, and then update. */
    manageable: inRoam.filter(planned('import')),
    unchecked: eligible.filter((s) => ['failed', 'blocked'].includes(s.update?.result.kind ?? '')),
  };
}

/** What the user saw of a source's update before choosing it. */
const reviewed = (s?: RoamSource) => JSON.stringify([s?.plugins, s?.running, s?.update?.result]);

export function useRoamChecks(enabled: boolean) {
  const t = useT();
  const cache = useQueryClient();
  const [batch, setBatch] = useState<BatchItem[] | null>(null);
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState('');
  const stopped = useRef(false);
  const inventory = useQuery({
    queryKey: roamKey,
    queryFn: () => pluginsApi.roam(),
    enabled,
    retry: false,
    refetchOnWindowFocus: false,
  });
  const sources = enabled ? (inventory.data?.sources ?? []) : [];
  const { eligible, ...found } = findings(enabled ? inventory.data : undefined);
  // What an inventory that no longer answers last reported cannot be updated.
  const offered = inventory.isError ? findings() : found;
  const checkOf = (of: RoamSource[]) => ({
    queryKey: ['plugins', 'pi-roam-check', of.map((s) => [s.source, s.running])],
    retry: false,
    queryFn: async ({ signal }: { signal: AbortSignal }) => {
      const result = await pluginsApi.roamCheck().catch((e) => {
        // It stopped after the inventory was read, so let the inventory report that.
        if (isRoamNotRunning(e)) void inventory.refetch();
        throw e;
      });
      if (!signal.aborted) {
        cache.setQueryData<RoamInventory>(roamKey, result);
        setFailure('');
      }
      return result.revision ?? true;
    },
  });
  const check = useQuery({
    ...checkOf(eligible),
    // No automatic check while the inventory fails or a batch changes it; it runs once that is over.
    enabled: eligible.length > 0 && !inventory.isError && !busy,
    staleTime: staleTimes.pluginCheck,
    refetchOnWindowFocus: false,
  });

  /**
   * Updates the picked sources one after another, once `before` (the other plugins' batch) is done.
   * Each update changes the inventory's revision, so each source is read again first and is sent
   * only while it still offers what the user saw.
   */
  const update = async (picks: RoamSource[], before?: Promise<void>) => {
    stopped.current = false;
    setBusy(true);
    const waiting = picks.map((roam): BatchItem => ({
      name: roam.source,
      targets: ['pi-roam'],
      roam,
      status: 'waiting',
      versions: { moves: [roamMove(roam)], shared: true },
    }));
    // A retry puts its row back to waiting where it is.
    setBatch((prev) => [
      ...(prev ?? []).map((i) => waiting.find((w) => w.name === i.name) ?? i),
      ...waiting.filter((w) => !prev?.some((i) => i.name === w.name)),
    ]);
    const set = (name: string, patch: Partial<BatchItem>) =>
      setBatch((prev) => prev && prev.map((i) => (i.name === name ? { ...i, ...patch } : i)));
    await before;
    let moved = false;
    for (const pick of picks) {
      if (stopped.current) {
        set(pick.source, { status: 'skipped' });
        continue;
      }
      set(pick.source, { status: 'running' });
      try {
        const now = await pluginsApi.roam();
        const same = reviewed(now.sources.find((s) => s.source === pick.source)) === reviewed(pick);
        if (!same || !now.revision) {
          moved = true;
          set(pick.source, {
            status: 'skipped',
            stale: true,
            note: t('plugins.updateDialog.stale'),
          });
          continue;
        }
        await pluginsApi.roamChange('update', pick.source, now.revision);
        set(pick.source, { status: 'done' });
      } catch (e) {
        set(pick.source, { status: 'failed', note: pluginErrorMessage(e, t) });
      }
    }
    await inventory.refetch();
    setBusy(false);
    // A source that moved is offered again only by a fresh check.
    if (moved) void check.refetch();
  };
  const notRunning = enabled && isRoamNotRunning(inventory.error);
  const failed = enabled && (inventory.isError || check.isError || found.unchecked.length > 0);
  const count = eligible.reduce((n, s) => n + s.plugins.length, 0);
  return {
    sources,
    count,
    checking: check.isFetching,
    notRunning,
    failed,
    /** Why a check the user started got no answer, until one does or Pi Roam is stopped. */
    failure: failed && !notRunning ? failure : '',
    updates: offered.updates,
    inRoam: offered.inRoam,
    manageable: offered.manageable,
    unchecked: offered.unchecked,
    /** Checks again and tells whether it found anything for the update dialog to show. */
    recheck: async () => {
      setFailure('');
      try {
        // With nothing known to check, such as after Pi Roam was stopped, the inventory comes first.
        let known = eligible;
        if (!known.length) {
          const read = await inventory.refetch();
          if (read.error) throw read.error;
          known = findings(read.data).eligible;
        }
        if (known.length) await cache.fetchQuery({ ...checkOf(known), staleTime: 0 });
      } catch (error) {
        // A stopped Pi Roam has its own state in the tools list.
        if (!isRoamNotRunning(error)) setFailure(pluginErrorMessage(error, t));
        return false;
      }
      const now = findings(cache.getQueryData<RoamInventory>(roamKey));
      return now.updates.length + now.inRoam.length + now.unchecked.length > 0;
    },
    batch,
    busy,
    update,
    stop: () => {
      stopped.current = true;
    },
    closeBatch: () => setBatch(null),
  };
}
