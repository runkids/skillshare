import { useMutation, useQueryClient } from '@tanstack/react-query';
import { api, type BatchToggleResult, type Skill } from '../api/client';
import { invalidate } from '../lib/queryEvents';
import { queryKeys } from '../lib/queryKeys';
import { resourceId } from '../lib/resourceNames';

type One = { s: Skill; disable: boolean };
type Many = { names: string[]; enable: boolean; kind: Skill['kind'] };
type Feedback = {
  onOne: (input: One) => void;
  onMany: (result: BatchToggleResult, input: Many) => void;
  onError: (error: Error) => void;
};
type List = Awaited<ReturnType<typeof api.listSkills>>;

// Both endpoints write the same flags. Queue writes (including reconciliation) across hook instances.
const scope = { id: 'resource-toggle' };
const queryKey = queryKeys.skills.all;

export function useResourceToggle(feedback: Feedback) {
  const client = useQueryClient();

  async function optimistic<T>(
    kind: Skill['kind'],
    names: string[],
    disabled: boolean,
    request: () => Promise<T>,
    failedNames?: (result: T) => string[],
  ) {
    await client.cancelQueries({ queryKey, exact: true });
    const selected = new Set(names);
    const previous = new Map<string, boolean | undefined>();
    client.setQueryData<List>(
      queryKey,
      (list) =>
        list && {
          ...list,
          resources: list.resources.map((s) => {
            if (s.kind !== kind || !selected.has(resourceId(s))) return s;
            previous.set(resourceId(s), s.disabled);
            return { ...s, disabled };
          }),
        },
    );
    function restore(failed: Set<string>) {
      if (!failed.size) return;
      client.setQueryData<List>(
        queryKey,
        (list) =>
          list && {
            ...list,
            resources: list.resources.map((s) =>
              s.kind === kind && failed.has(resourceId(s)) && previous.has(resourceId(s))
                ? { ...s, disabled: previous.get(resourceId(s)) }
                : s,
            ),
          },
      );
    }
    try {
      const result = await request();
      if (failedNames) restore(new Set(failedNames(result)));
      return result;
    } catch (error) {
      restore(selected);
      throw error;
    }
  }

  const toggleOne = useMutation({
    scope,
    mutationFn: ({ s, disable }: One) =>
      optimistic(s.kind, [resourceId(s)], disable, () =>
        disable
          ? api.disableResource(resourceId(s), s.kind)
          : api.enableResource(resourceId(s), s.kind),
      ),
    onSuccess: (_, input) => feedback.onOne(input),
    onError: feedback.onError,
    onSettled: () => invalidate(client, 'skillSyncChanged'),
  });
  const toggleMany = useMutation({
    scope,
    mutationFn: ({ kind, names, enable }: Many) =>
      optimistic(
        kind,
        names,
        !enable,
        () => api.batchToggleResources(names, enable, kind),
        (result) => result.results.filter((r) => !r.success).map((r) => r.name),
      ),
    onSuccess: (result, input) => feedback.onMany(result, input),
    onError: feedback.onError,
    onSettled: () => invalidate(client, 'skillsToggled'),
  });
  return { toggleOne, toggleMany };
}
