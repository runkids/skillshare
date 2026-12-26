import { useQuery } from '@tanstack/react-query';
import { api } from '../../api/client';
import { queryKeys, staleTimes } from '../../lib/queryKeys';

/** The handoffs, open and closed: this project's, or in global mode the global ones and every project's. */
export function useMemoryHandoffs() {
  return useQuery({
    queryKey: queryKeys.memory.handoffs,
    queryFn: ({ signal }) => api.listMemoryHandoffs(signal),
    staleTime: staleTimes.extras,
    // Agents save and take them from a terminal, so look again on the way back from one.
    refetchOnWindowFocus: 'always',
  });
}
