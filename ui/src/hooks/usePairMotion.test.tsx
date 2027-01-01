import { render } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { usePairMotion } from './usePairMotion';

let height = 0;
const animate = vi.fn((_frames: PropertyIndexedKeyframes) => ({
  cancel: vi.fn(),
  currentTime: 100,
}));

function Pair() {
  return <div ref={usePairMotion()} />;
}

beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockImplementation(() => height);
  Object.assign(HTMLElement.prototype, { animate });
});
afterEach(() => {
  vi.restoreAllMocks();
  animate.mockClear();
  delete (HTMLElement.prototype as Partial<HTMLElement>).animate;
});

it('moves to the new height only when a render changes it', () => {
  height = 300;
  const { rerender } = render(<Pair />);
  rerender(<Pair />);
  expect(animate).not.toHaveBeenCalled();
  height = 500;
  rerender(<Pair />);
  expect(animate.mock.calls.map(([frames]) => frames.height)).toEqual([['300px', '500px']]);
});
