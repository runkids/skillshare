import { useQuery } from '@tanstack/react-query';
import { api } from '../../api/client';
import { useAppContext } from '../../context/AppContext';
import { queryKeys, staleTimes } from '../../lib/queryKeys';

/** The open handoffs of this checkout. They exist in a project only. */
export function useMemoryHandoffs() {
  const { isProjectMode } = useAppContext();
  return useQuery({
    queryKey: queryKeys.memory.handoffs,
    queryFn: ({ signal }) => api.listMemoryHandoffs(signal),
    enabled: isProjectMode,
    staleTime: staleTimes.extras,
  });
}
