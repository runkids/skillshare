import { afterEach, expect, it, vi } from 'vitest';
import { memoryApi } from './memory';

afterEach(() => vi.unstubAllGlobals());

function recordRequests() {
  const requests: [string, string, unknown][] = [];
  vi.stubGlobal('fetch', async (url: string, init: RequestInit) => {
    requests.push([
      init.method ?? 'GET',
      url,
      typeof init.body === 'string' ? JSON.parse(init.body) : init.body,
    ]);
    return Response.json({});
  });
  return requests;
}

it('escapes the recall query and sends only the options that are set', async () => {
  const requests = recordRequests();
  await memoryApi.recallMemory('C++ & 測試');
  await memoryApi.recallMemory('docker', {
    limit: 20,
    includeSuperseded: true,
    includeSkipped: true,
  });
  expect(requests.map(([, url]) => url)).toEqual([
    '/api/extras/memory/recall?query=C%2B%2B+%26+%E6%B8%AC%E8%A9%A6',
    '/api/extras/memory/recall?query=docker&limit=20&include_superseded=true&include_skipped=true',
  ]);
});

it('asks for handoffs in a brief only when told to', async () => {
  const requests = recordRequests();
  await memoryApi.briefMemory('', 2000, false, []);
  await memoryApi.briefMemory('release', 500, true, ['match:3:9:a b.md', 'index:1:2:INDEX.md']);
  expect(requests.map(([, url]) => url)).toEqual([
    '/api/extras/memory/brief?query=&budget=2000',
    '/api/extras/memory/brief?query=release&budget=500&exclude=match%3A3%3A9%3Aa+b.md&exclude=index%3A1%3A2%3AINDEX.md&handoffs=true',
  ]);
});

it('previews without creating, and sends the read version when changing one', async () => {
  const requests = recordRequests();
  await memoryApi.previewMemoryHandoff('search', '## Goal');
  await memoryApi.createMemoryHandoff('search', '## Goal');
  await memoryApi.completeMemoryHandoff('search', 'v2');
  await memoryApi.deleteMemoryHandoff('search', 'v3', '/work/web');
  const url = '/api/extras/memory/handoffs';
  expect(requests).toEqual([
    ['POST', url, { action: 'preview', id: 'search', content: '## Goal' }],
    ['POST', url, { action: 'create', id: 'search', content: '## Goal' }],
    ['POST', url, { action: 'complete', id: 'search', version: 'v2' }],
    ['POST', url, { action: 'delete', id: 'search', version: 'v3', project: '/work/web' }],
  ]);
});
