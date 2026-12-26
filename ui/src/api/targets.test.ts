import { afterEach, describe, expect, it, vi } from 'vitest';
import { targetsApi } from './targets';

describe('target removal intent', () => {
  afterEach(() => vi.unstubAllGlobals());

  it.each<[boolean | undefined, string]>([
    [undefined, ''],
    [true, '?force=true'],
  ])('encodes force=%s', async (force, query) => {
    const fetch = vi.fn().mockResolvedValue(new Response(JSON.stringify({ success: true })));
    vi.stubGlobal('fetch', fetch);
    await targetsApi.removeTarget('my tool', force);
    expect(fetch).toHaveBeenCalledWith(
      `/api/targets/my%20tool${query}`,
      expect.objectContaining({ method: 'DELETE' }),
    );
  });
});
