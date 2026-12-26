import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook } from '@testing-library/react';
import type { ReactNode } from 'react';
import { expect, it, vi } from 'vitest';
import { api, ApiError, type Skill } from '../api/client';
import { useTargetSwitch } from './useTargetSwitch';

vi.mock('../api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../api/client')>();
  return { ...actual, api: { ...actual.api, clearSkillTargets: vi.fn() } };
});

const skills = ['a', 'b', 'c'].map((flatName) => ({ flatName, name: flatName }) as Skill);
const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
);

it('stops at a busy project, where every request waits, and reports the rest as failed', async () => {
  vi.mocked(api.clearSkillTargets)
    .mockResolvedValueOnce(undefined as never)
    .mockRejectedValue(new ApiError(409, 'busy', { code: 'project_busy' }));
  const { result } = renderHook(() => useTargetSwitch(), { wrapper });

  const { done, failed } = await result.current.clearLimits.mutateAsync(skills);

  expect(api.clearSkillTargets).toHaveBeenCalledTimes(2);
  expect(done).toBe(1);
  expect(failed.map((f) => f.skill.name)).toEqual(['b', 'c']);
});
