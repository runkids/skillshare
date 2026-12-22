import { useMutation, useQueryClient } from '@tanstack/react-query';
import { api, type Skill } from '../api/client';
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
  // Drops each skill's own targets limit, one at a time; a refused skill does not stop the rest.
  const clearLimits = useMutation({
    mutationFn: async (skills: Skill[]) => {
      const failed: { skill: Skill; error: unknown }[] = [];
      for (const skill of skills) {
        try {
          await api.clearSkillTargets(skill.flatName);
        } catch (error) {
          failed.push({ skill, error });
        }
      }
      return { done: skills.length - failed.length, failed };
    },
    onSettled: () => invalidate(queryClient, 'skillSyncChanged'),
  });
  return { exclude, clearLimits, busy: exclude.isPending || clearLimits.isPending };
}
