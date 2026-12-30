import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { api, type Target } from '../api/client';
import { ToastProvider } from '../components/Toast';
import { I18nProvider } from '../i18n';
import TargetsPage from './TargetsPage';

const offline = vi.hoisted(() => () => Promise.reject(new Error('offline')));
vi.mock('../api/client', async (load) => ({
  ...(await load<typeof import('../api/client')>()),
  api: {
    listTargets: vi.fn(),
    availableTargets: vi.fn(offline),
    listSharedInstructions: vi.fn(offline),
  },
}));
vi.mock('../api/mcp', async (load) => ({
  ...(await load<typeof import('../api/mcp')>()),
  mcpApi: { list: vi.fn(offline) },
}));
vi.mock('../api/hooks', async (load) => ({
  ...(await load<typeof import('../api/hooks')>()),
  hooksApi: { list: vi.fn(offline) },
}));

const target = (name: string, over: Partial<Target>) =>
  ({
    name,
    path: `/home/me/.${name}/skills`,
    agentPath: `/home/me/.${name}/agents`,
    mode: 'merge',
    status: 'merged',
    linkedCount: 3,
    localCount: 0,
    expectedSkillCount: 3,
    skillsEnabled: true,
    ...over,
  }) as Target;

describe('Targets list agents', () => {
  it('shows local agents, with or without synced ones', async () => {
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [
        target('claude', { agentLinkedCount: 0, agentLocalCount: 2 }),
        target('codex', { agentLinkedCount: 1, agentLocalCount: 1 }),
        target('cursor', { agentLinkedCount: 1, agentLocalCount: 0 }),
        target('gemini', { agentLinkedCount: 0, agentLocalCount: 0 }),
      ],
      sourceSkillCount: 3,
    });
    render(
      <MemoryRouter>
        <QueryClientProvider
          client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
          <I18nProvider>
            <ToastProvider>
              <TargetsPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );

    const links = await screen.findAllByRole('link', { name: /^Agents/ });
    expect(links.map((a) => [a.getAttribute('href'), a.textContent])).toEqual([
      ['/targets/claude?tab=agents', 'Agents2 local'],
      ['/targets/codex?tab=agents', 'Agents1 · 1 local'],
      ['/targets/cursor?tab=agents', 'Agents1'],
    ]);
  });
});
