import { afterEach, expect, it, vi } from 'vitest';
import { configApi } from './config';

afterEach(() => vi.unstubAllGlobals());

it('sends the loaded revision with the saved text', async () => {
  const fetch = vi.fn<typeof globalThis.fetch>().mockResolvedValue(Response.json({}));
  vi.stubGlobal('fetch', fetch);
  await configApi.putConfig('mode: copy\n', 'rev-1');
  const body = fetch.mock.calls[0][1]?.body;
  expect(typeof body === 'string' && JSON.parse(body)).toEqual({
    raw: 'mode: copy\n',
    revision: 'rev-1',
  });
});
