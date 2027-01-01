import { useQueries } from '@tanstack/react-query';
import { api } from '../../api/client';
import type { InstructionsPreview, InstructionsWarning } from '../../api/client';
import { queryKeys } from '../../lib/queryKeys';
import type { RowChange } from './readerDraft';

export type RowPlan = { data?: InstructionsPreview; error: Error | null; isFetching: boolean };

/** What a change would write, read from the server. */
export async function previewChange(name: string, c: RowChange): Promise<InstructionsPreview> {
  switch (c.kind) {
    case 'assign':
      return api.previewSharedAssign([c.target], c.extras, c.mode);
    case 'mode':
      return api.previewSharedInstructionsMode(name, c.on, c.mode);
    case 'remove': {
      const p = await api.getLocationRestorePreview(name, c.path);
      const change = { target: c.path, path: p.path, before: p.current, after: p.content };
      return {
        token: '',
        changes: [
          {
            ...change,
            mode: 'copy',
            deleted: p.kind === 'delete' || undefined,
            link_to: p.link_to,
          },
        ],
      };
    }
    case 'restore':
      return { token: '', changes: [] };
  }
}

const planKey = (name: string, c: RowChange) => {
  const keys = queryKeys.instructions;
  switch (c.kind) {
    case 'assign':
      return keys.assignPreview(c.target, c.extras, c.mode);
    case 'mode':
      return keys.modePreview(name, c.on, c.mode);
    case 'remove':
      return keys.locationRemovePlan(name, c.path);
    case 'restore':
      return keys.assignPreview(c.target, [], 'restore');
  }
};

/** Writes what its preview showed. */
export async function applyChange(
  name: string,
  c: RowChange,
  { token }: InstructionsPreview,
): Promise<InstructionsWarning[]> {
  const res: { success: boolean; errors?: string[]; warnings?: InstructionsWarning[] } =
    c.kind === 'assign'
      ? await api.applySharedAssign([c.target], c.extras, c.mode, token)
      : c.kind === 'mode'
        ? await api.setSharedInstructionsMode(name, c.on, c.mode, token)
        : c.kind === 'remove'
          ? await api.removeInstructionLocation(name, c.path)
          : await api.restoreSharedInstructions(name, c.target);
  if (!res.success) throw new Error((res.errors ?? []).join('; '));
  return res.warnings ?? [];
}

/** The preview of each change, in the same order. Always asked for anew: a file can change meanwhile.
 *  Not while `paused`: a write makes all of them old, and the next ones are asked for once it is over. */
export const useChangePlans = (name: string, changes: RowChange[], paused: boolean): RowPlan[] =>
  useQueries({
    queries: changes.map((c) => ({
      queryKey: planKey(name, c),
      queryFn: () => previewChange(name, c),
      enabled: !paused,
      staleTime: 0,
      gcTime: 0,
      retry: false as const,
    })),
  });
