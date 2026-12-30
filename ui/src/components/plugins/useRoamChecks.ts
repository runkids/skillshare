import { useQuery, useQueryClient } from '@tanstack/react-query';
import { pluginsApi, type RoamInventory } from '../../api/plugins';
import { staleTimes } from '../../lib/queryKeys';

export const roamKey = ['plugins', 'pi-roam', 'default'] as const;

export function useRoamChecks(enabled: boolean) {
  const cache = useQueryClient();
  const inventory = useQuery({
    queryKey: roamKey,
    queryFn: () => pluginsApi.roam(),
    enabled,
    retry: false,
    refetchOnWindowFocus: false,
  });
  const sources = enabled ? (inventory.data?.sources ?? []) : [];
  const eligible = sources.filter(
    (s) => !s.pinned && !s.source.startsWith('dir:') && s.state.kind === 'ready',
  );
  const check = useQuery({
    queryKey: ['plugins', 'pi-roam-check', eligible.map((s) => [s.source, s.running])],
    enabled: eligible.length > 0,
    staleTime: staleTimes.pluginCheck,
    retry: false,
    refetchOnWindowFocus: false,
    queryFn: async ({ signal }) => {
      const result = await pluginsApi.roamCheck();
      if (!signal.aborted) cache.setQueryData<RoamInventory>(roamKey, result);
      return result.revision ?? true;
    },
  });
  const count = eligible.reduce((n, s) => n + s.plugins.length, 0);
  return {
    sources,
    count,
    checking: check.isFetching,
    failed:
      enabled &&
      (inventory.isError ||
        check.isError ||
        eligible.some((s) => ['failed', 'blocked'].includes(s.update?.result.kind ?? ''))),
    updates: eligible.filter((s) => s.update?.result.kind === 'available').length,
    recheck: () => (eligible.length ? check.refetch() : inventory.refetch()),
  };
}
