import { act, fireEvent, renderHook } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { useDismiss } from '../useDismiss';

// It listens from the task after it opens.
const tick = () => act(() => new Promise((resolve) => setTimeout(resolve)));
const mount = async (open = true) => {
  const box = document.body.appendChild(document.createElement('div'));
  const inner = box.appendChild(document.createElement('button'));
  const trigger = document.body.appendChild(document.createElement('button'));
  const ref = { current: box };
  const close = vi.fn();
  const hook = renderHook(
    (isOpen: boolean) => useDismiss(ref, isOpen, close, { current: trigger }),
    { initialProps: open },
  );
  await tick();
  return { inner, trigger, close, ...hook };
};
const dismissBoth = () => {
  fireEvent.mouseDown(document.body);
  fireEvent.keyDown(document.body, { key: 'Escape' });
};

afterEach(() => document.body.replaceChildren());

it('closes on a mousedown outside', async () => {
  const { close } = await mount();
  fireEvent.mouseDown(document.body);
  expect(close).toHaveBeenCalledTimes(1);
});

it('stays open on a mousedown inside', async () => {
  const { inner, close } = await mount();
  fireEvent.mouseDown(inner);
  expect(close).not.toHaveBeenCalled();
});

it('closes on Escape only, passing the event', async () => {
  const { inner, close } = await mount();
  fireEvent.keyDown(inner, { key: 'Enter' });
  expect(close).not.toHaveBeenCalled();
  fireEvent.keyDown(inner, { key: 'Escape' });
  expect(close).toHaveBeenCalledWith(expect.any(KeyboardEvent));
});

it('does nothing while closed', async () => {
  const { close } = await mount(false);
  dismissBoth();
  expect(close).not.toHaveBeenCalled();
});

it.each(['close', 'unmount'])('stops listening after %s', async (how) => {
  const { close, rerender, unmount } = await mount();
  if (how === 'close') rerender(false);
  else unmount();
  dismissBoth();
  expect(close).not.toHaveBeenCalled();
});

it('stays open on a mousedown on its trigger', async () => {
  const { trigger, close } = await mount();
  fireEvent.mouseDown(trigger);
  expect(close).not.toHaveBeenCalled();
});

// A menu item opens a panel on mousedown, and that press then reaches the document.
it('does not count the press that opened it as outside', async () => {
  const box = document.body.appendChild(document.createElement('div'));
  const close = vi.fn();
  const { rerender } = renderHook(
    (isOpen: boolean) => useDismiss({ current: box }, isOpen, close),
    {
      initialProps: false,
    },
  );
  rerender(true);
  fireEvent.mouseDown(document.body);
  expect(close).not.toHaveBeenCalled();
  await tick();
  fireEvent.mouseDown(document.body);
  expect(close).toHaveBeenCalledTimes(1);
});
