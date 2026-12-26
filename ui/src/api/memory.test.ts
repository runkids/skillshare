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
  await memoryApi.recallMemory('docker', { limit: 20, includeSuperseded: true });
  expect(requests.map(([, url]) => url)).toEqual([
    '/api/extras/memory/recall?query=C%2B%2B+%26+%E6%B8%AC%E8%A9%A6',
    '/api/extras/memory/recall?query=docker&limit=20&include_superseded=true',
  ]);
});

it('asks for handoffs in a brief only when told to, as the global scope refuses them', async () => {
  const requests = recordRequests();
  await memoryApi.briefMemory('', 2000, false);
  await memoryApi.briefMemory('release', 500, true);
  expect(requests.map(([, url]) => url)).toEqual([
    '/api/extras/memory/brief?query=&budget=2000',
    '/api/extras/memory/brief?query=release&budget=500&handoffs=true',
  ]);
});

it('previews without creating, and sends the read version when claiming or completing', async () => {
  const requests = recordRequests();
  await memoryApi.previewMemoryHandoff('search', '## Goal');
  await memoryApi.createMemoryHandoff('search', '## Goal');
  await memoryApi.claimMemoryHandoff('search', 'v1', 'codex');
  await memoryApi.completeMemoryHandoff('search', 'v2');
  const url = '/api/extras/memory/handoffs';
  expect(requests).toEqual([
    ['POST', url, { action: 'preview', id: 'search', content: '## Goal' }],
    ['POST', url, { action: 'create', id: 'search', content: '## Goal' }],
    ['POST', url, { action: 'claim', id: 'search', version: 'v1', owner: 'codex' }],
    ['POST', url, { action: 'complete', id: 'search', version: 'v2' }],
  ]);
});
