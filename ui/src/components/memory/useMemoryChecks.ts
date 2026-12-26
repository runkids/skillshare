import { useQuery } from '@tanstack/react-query';
import { api } from '../../api/client';
import { queryKeys, staleTimes } from '../../lib/queryKeys';

/** What the check of the notes found. Asked for once there are notes. */
export function useMemoryChecks(enabled = true) {
  return useQuery({
    queryKey: queryKeys.memory.doctor,
    queryFn: async ({ signal }) => (await api.checkMemory(signal)).findings,
    enabled,
    staleTime: staleTimes.extras,
  });
}
