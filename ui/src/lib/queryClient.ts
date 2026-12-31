import { QueryClient } from '@tanstack/react-query';
import { queryKeys } from './queryKeys';

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 2 * 60 * 1000, // 2 min default
      gcTime: 10 * 60 * 1000, // 10 min
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});

// The notes are on this computer, so they can be read without a network too.
queryClient.setQueryDefaults(queryKeys.memory.all, { networkMode: 'always' });
