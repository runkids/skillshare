import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { useSettled } from './useSettled';

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

it('gives only the value typing stops at, and the first one after a pause when told to', () => {
  const seen = new Set<string>();
  const { rerender } = renderHook(
    ({ value }) => {
      seen.add(useSettled(value, ''));
    },
    { initialProps: { value: 'd' } },
  );
  const wait = (ms: number) =>
    act(() => {
      vi.advanceTimersByTime(ms);
    });
  for (const value of ['do', 'doc']) {
    wait(100);
    rerender({ value });
  }
  wait(300);
  expect([...seen]).toEqual(['', 'doc']);
});
