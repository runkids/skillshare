import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { canReload, isLoadFailure, reloadOnce } from './loadFailure';

const run = (file: string) => {
  document.head.innerHTML = `<script type="module" src="/assets/${file}"></script>`;
};

const reload = vi.fn();

beforeEach(() => {
  reload.mockClear();
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true }));
  sessionStorage.clear();
  run('index-old.js');
});
afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it('tells code that could not be loaded from any other error', () => {
  const failed = new TypeError('Importing a module script failed.');
  window.dispatchEvent(Object.assign(new Event('vite:preloadError'), { payload: failed }));
  expect(isLoadFailure(failed)).toBe(true);
  expect(isLoadFailure(new TypeError('Importing a module script failed.'))).toBe(false);
});

it('reloads a build once', async () => {
  expect(canReload()).toBe(true);
  expect(await reloadOnce(reload)).toBe(true);
  expect(reload).toHaveBeenCalledOnce();
  // The service worker answers a GET from its cache, server or not.
  expect(fetch).toHaveBeenCalledWith(
    window.location.href,
    expect.objectContaining({ method: 'HEAD' }),
  );
  expect(canReload()).toBe(false);
});

it('reloads again after the next update', async () => {
  await reloadOnce(reload);
  run('index-new.js');
  expect(canReload()).toBe(true);
});

it('stays on the page while the server is down, and keeps the reload for later', async () => {
  vi.mocked(fetch).mockRejectedValue(new TypeError('Failed to fetch'));
  expect(await reloadOnce(reload)).toBe(false);
  expect(reload).not.toHaveBeenCalled();
  expect(canReload()).toBe(true);
});

it('does not reload when nothing can remember it', () => {
  vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
    throw new Error('denied');
  });
  expect(canReload()).toBe(false);
});
