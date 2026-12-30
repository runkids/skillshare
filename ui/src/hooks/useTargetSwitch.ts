import { useMutation, useQueryClient } from '@tanstack/react-query';
import { api, ApiError, type Skill } from '../api/client';
import { invalidate } from '../lib/queryEvents';

/**
 * The writes behind the Skills page's target switches (#1201), and the refresh after each. The
 * caller owns the confirm and the feedback.
 */
export function useTargetSwitch() {
  const queryClient = useQueryClient();
  // Adds the skills to the targets' exclude lists, or takes them off again.
  const exclude = useMutation({
    mutationFn: (v: { targets: string[]; names: string[]; exclude: boolean }) =>
      api.setTargetExclude(v.targets, v.names, v.exclude),
    onSettled: () => invalidate(queryClient, 'skillTargetFilterChanged'),
  });
  // The same for projects, by their stored root.
  const excludeInProjects = useMutation({
    mutationFn: (v: { projects: string[]; names: string[]; exclude: boolean }) =>
      api.setProjectExclude(v.projects, v.names, v.exclude),
    onSettled: () => invalidate(queryClient, 'skillProjectFilterChanged'),
  });
  // Drops each skill's own targets limit, one at a time; a refused skill does not stop the rest.
  // A busy project does: every further request would wait its full time and fail as well.
  const clearLimits = useMutation({
    mutationFn: async (skills: Skill[]) => {
      const failed: { skill: Skill; error: unknown }[] = [];
      for (const [i, skill] of skills.entries()) {
        try {
          await api.clearSkillTargets(skill.flatName);
        } catch (error) {
          if (error instanceof ApiError && error.code === 'project_busy') {
            failed.push(...skills.slice(i).map((rest) => ({ skill: rest, error })));
            break;
          }
          failed.push({ skill, error });
        }
      }
      return { done: skills.length - failed.length, failed };
    },
    onSettled: () => invalidate(queryClient, 'skillSyncChanged'),
  });
  return {
    exclude,
    excludeInProjects,
    clearLimits,
    busy: exclude.isPending || excludeInProjects.isPending || clearLimits.isPending,
  };
}
