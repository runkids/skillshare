import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { useStuck } from '../useStuck';

let report: (entry: Partial<IntersectionObserverEntry>) => void;

beforeEach(() => {
  vi.stubGlobal(
    'IntersectionObserver',
    class {
      constructor(cb: IntersectionObserverCallback) {
        report = (entry) => cb([entry as IntersectionObserverEntry], this as never);
      }
      observe() {}
      disconnect() {}
    },
  );
});
afterEach(() => vi.unstubAllGlobals());

const mount = () => {
  const hook = renderHook(() => useStuck());
  act(() => {
    hook.result.current[0](document.createElement('div'));
  });
  return hook;
};
const marker = (isIntersecting: boolean, top: number) =>
  act(() => report({ isIntersecting, boundingClientRect: { top } as DOMRectReadOnly }));

it('is stuck once the marker scrolls above the viewport', () => {
  const { result } = mount();
  marker(false, -40);
  expect(result.current[1]).toBe(true);
});

it('is not stuck while the marker is still below the fold', () => {
  const { result } = mount();
  marker(false, 900);
  expect(result.current[1]).toBe(false);
});

it('lets go once the marker scrolls back into view', () => {
  const { result } = mount();
  marker(false, -40);
  marker(true, 10);
  expect(result.current[1]).toBe(false);
});
