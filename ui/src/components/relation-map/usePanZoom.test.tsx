import { render, screen } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { usePanZoom } from './usePanZoom';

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
