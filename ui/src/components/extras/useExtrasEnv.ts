import { useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '../../api/client';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import { useAvailableTargetsQuery, useOverviewQuery } from '../../hooks/useSharedQueries';
import { joinFile } from '../../lib/paths';

/** What the extras dialogs and rows need to know about this machine: extensions, the known tools, and the shared extras folder. */
export function useExtrasEnv() {
  const { data: extData } = useQuery({
    queryKey: queryKeys.extrasExtensions,
    queryFn: () => api.listExtraExtensions(),
    staleTime: staleTimes.extras,
  });
  const { data: availData } = useAvailableTargetsQuery();
  const { data: overview } = useOverviewQuery();
  const extensions = extData?.extensions ?? [];
  const known = useMemo(() => availData?.targets ?? [], [availData]);
  // Mirrors config.ResolveExtrasSourceDir: extras_source, else "extras" next to the skills source
  const sharedDir =
    overview?.extrasSource ??
    joinFile((overview?.source ?? '').replace(/[\\/][^\\/]*[\\/]?$/, ''), 'extras');
  return { extensions, known, sharedDir };
}
