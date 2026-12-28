import { useMemo } from 'react';
import { useQueries, useQuery } from '@tanstack/react-query';
import { api, type SyncMatrixEntry } from '../../api/client';
import { pluginsApi } from '../../api/plugins';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import {
  useAvailableTargetsQuery,
  useHooksQuery,
  useMcpQuery,
  useSkillsQuery,
  useSyncedTargetsQuery,
} from '../../hooks/useSharedQueries';
import { useSyncMatrix } from '../../hooks/useSyncMatrix';
import { needsPreview, relationMap, withPreviews, type Draft, type RelationMap } from './mapModel';

/** The map from the lists the pages of each kind load. Null until the targets and skills are there. */
export function useRelationMap(): { map: RelationMap | null; error: Error | null } {
  const targets = useSyncedTargetsQuery();
  const skills = useSkillsQuery();
  const matrix = useSyncMatrix();
  const available = useAvailableTargetsQuery();
  const mcp = useMcpQuery({ staleTime: staleTimes.extras });
  const hooks = useHooksQuery({ staleTime: staleTimes.extras });
  const extras = useQuery({
    queryKey: queryKeys.extras,
    queryFn: () => api.listExtras(),
    staleTime: staleTimes.extras,
  });
  // Only the global config has projects, so the list is not asked for without one.
  const named = !!extras.data?.extras.some((e) => e.project);
  const projects = useQuery({
    queryKey: queryKeys.projects,
    queryFn: () => api.listProjects(),
    staleTime: staleTimes.targets,
    enabled: named,
  });
  const plugins = useQuery({
    queryKey: queryKeys.pluginPackages,
    queryFn: () => pluginsApi.list(false),
  });

  // A list that is missing would draw a map with things left out, so there is none without all of them.
  const lists = [
    targets,
    skills,
    available,
    mcp,
    hooks,
    extras,
    plugins,
    ...(named ? [projects] : []),
  ];
  const waiting =
    matrix.isLoading ||
    (!!matrix.error && matrix.matrix.length === 0) ||
    lists.some((q) => !q.data);
  const map = useMemo(
    () =>
      waiting || !targets.data || !skills.data
        ? null
        : relationMap({
            targets: targets.data.targets,
            matrix: matrix.matrix,
            skills: skills.data.resources,
            extras: extras.data?.extras ?? [],
            projects: projects.data?.projects,
            known: available.data?.targets ?? [],
            mcp: mcp.data?.source,
            mcpPaths: mcp.data?.paths,
            hooks: hooks.data?.source,
            plugins: plugins.data?.packages,
          }),
    [
      waiting,
      targets.data,
      matrix.matrix,
      skills.data,
      extras.data,
      projects.data,
      available.data,
      mcp.data,
      hooks.data,
      plugins.data,
    ],
  );
  return { map, error: lists.find((q) => q.error)?.error ?? matrix.error ?? null };
}

const entriesOf = (results: { data?: { entries: SyncMatrixEntry[] } }[]) =>
  results.flatMap((r) => r.data?.entries ?? []);

/** `base` with the filters worked out for targets whose Skills the draft turns on or takes out of symlink mode. */
export function useDraftPreviews(base: RelationMap, draft: Draft): RelationMap {
  const names = Object.keys(draft.targets).filter((id) => {
    const dest = base.byId.get(id);
    return dest && needsPreview(dest, draft);
  });
  const entries = useQueries({
    queries: names.map((name) => {
      const { include, exclude } = base.byId.get(name)!.targets[0];
      return {
        queryKey: queryKeys.syncMatrixPreview(name, include, exclude),
        queryFn: () => api.previewSyncMatrix(name, include, exclude),
        staleTime: staleTimes.syncMatrix,
      };
    }),
    combine: entriesOf,
  });
  return useMemo(() => withPreviews(base, entries), [base, entries]);
}
