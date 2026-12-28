import { render, screen } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { isNotched, usePanZoom } from './usePanZoom';

function Host() {
  const { box, world, reveal } = usePanZoom({
    h: 400,
    focus: null,
    onMove: vi.fn(),
    onLift: vi.fn(),
  });
  return (
    <section ref={box} onFocus={reveal}>
      <div ref={world} data-testid="world">
        <button>one</button>
        <button>two</button>
      </div>
    </section>
  );
}

/** jsdom has no layout: gives an element a place on screen, and its own size. */
function place(el: Element, left: number, top: number, width: number, height: number) {
  el.getBoundingClientRect = () => new DOMRect(left, top, width, height);
  for (const [name, value] of Object.entries({
    clientWidth: width,
    clientHeight: height,
    offsetWidth: width,
  }))
    Object.defineProperty(el, name, { value });
}

afterEach(() => vi.unstubAllGlobals());

it('moves the map once for two cards focused while it is still gliding', () => {
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      disconnect() {}
    },
  );
  render(<Host />);
  const world = screen.getByTestId('world');
  const [one, two] = screen.getAllByRole('button');
  place(world.parentElement!, 0, 0, 1000, 600);
  // Nothing on screen has moved yet when the second card gets the focus.
  place(world, 0, 0, 1200, 400);
  place(one, -300, 100, 200, 50);
  place(two, -300, 200, 200, 50);
  for (const card of [one, two]) Object.defineProperty(card, 'matches', { value: () => true });

  one.focus();
  two.focus();

  expect(world.style.transform).toBe('translate(324px, 0px) scale(1)');
});

const wheel = (deltaY: number, wheelDeltaY: number, ctrlKey = false) => ({
  deltaMode: 0,
  deltaX: 0,
  deltaY,
  ctrlKey,
  wheelDeltaY,
});

it('takes a trackpad pinch for what it is, though it reports a whole notch', () => {
  // As Chrome sends them: Ctrl set, a few pixels, and always 120.
  expect([isNotched(wheel(0.71, -120, true)), isNotched(wheel(-25.42, 120, true))]).toEqual([
    false,
    false,
  ]);
});

it('knows a mouse wheel, with Ctrl held or not', () => {
  expect([isNotched(wheel(100, -120)), isNotched(wheel(100, -120, true))]).toEqual([true, true]);
});

it('leaves a trackpad scroll to follow the fingers', () => {
  expect([isNotched(wheel(1, -3)), isNotched(wheel(40, -120))]).toEqual([false, false]);
});

it('knows a wheel on a dense screen, where a notch is few pixels, and a wheel that counts in lines', () => {
  const lines = { deltaMode: 1, deltaX: 0, deltaY: 3, ctrlKey: false };
  expect([
    isNotched(wheel(100 / 3, -120, true), 3),
    isNotched(lines),
    isNotched({ ...lines, deltaX: 3, deltaY: 0 }),
  ]).toEqual([true, true, false]);
});
