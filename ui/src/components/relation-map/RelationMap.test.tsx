import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitForElementToBeRemoved } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { RouterProvider, createMemoryRouter } from 'react-router-dom';
import { beforeEach, expect, it, vi } from 'vitest';
import { api, type Target } from '../../api/client';
import { mcpApi } from '../../api/mcp';
import { I18nProvider } from '../../i18n';
import RelationMap from './RelationMap';

vi.mock('../../api/client', async (load) => ({
  ...(await load<typeof import('../../api/client')>()),
  api: {
    listTargets: vi.fn(),
    availableTargets: vi.fn(() => Promise.resolve({ targets: [] })),
    listProjects: vi.fn(() => Promise.resolve({ projects: [] })),
    listSkills: vi.fn(),
    getSyncMatrix: vi.fn(),
    listExtras: vi.fn(() => Promise.resolve({ extras: [] })),
    diff: vi.fn(() => Promise.resolve({ diffs: [], ignored_skills: [] })),
    diffExtras: vi.fn(() => Promise.resolve({ extras: [] })),
    updateTarget: vi.fn(),
    sync: vi.fn(),
  },
}));
vi.mock('../../api/mcp', async (load) => ({
  ...(await load<typeof import('../../api/mcp')>()),
  mcpApi: { list: vi.fn(), saveBatch: vi.fn() },
}));
vi.mock('../../api/hooks', async (load) => ({
  ...(await load<typeof import('../../api/hooks')>()),
  hooksApi: { list: vi.fn(() => Promise.resolve({ source: { hooks: {} } })) },
}));
vi.mock('../../api/plugins', async (load) => ({
  ...(await load<typeof import('../../api/plugins')>()),
  pluginsApi: { list: vi.fn(() => Promise.resolve({ packages: [] })) },
}));

const target = (name: string) =>
  ({
    name,
    path: `/h/.${name}/skills`,
    mode: 'merge',
    targetNaming: 'flat',
    status: 'merged',
    include: [],
    exclude: [],
    skillsEnabled: true,
  }) as unknown as Target;

beforeEach(() => {
  vi.clearAllMocks();
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      disconnect() {}
    },
  );
  vi.mocked(api.listTargets).mockResolvedValue({
    targets: [target('claude'), target('cursor')],
    sourceSkillCount: 1,
  });
  vi.mocked(api.listSkills).mockResolvedValue({
    resources: [{ name: 'pdf', kind: 'skill', flatName: 'pdf', relPath: 'pdf' }],
  } as never);
  vi.mocked(api.getSyncMatrix).mockResolvedValue({
    entries: ['claude', 'cursor'].map((to) => ({
      skill: 'pdf',
      target: to,
      status: 'synced',
      reason: '',
      kind: 'skill',
    })),
  } as never);
  vi.mocked(mcpApi.list).mockResolvedValue({
    source: { targets: [], servers: {} },
    paths: {},
  } as never);
});

function open() {
  const router = createMemoryRouter([
    { path: '/', element: <RelationMap active onDirty={() => {}} /> },
  ]);
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <I18nProvider>
        <RouterProvider router={router} />
      </I18nProvider>
    </QueryClientProvider>,
  );
}

async function pickMode(user: ReturnType<typeof userEvent.setup>, dest: string, mode: string) {
  await user.click(await screen.findByRole('button', { name: new RegExp(`^${dest}`) }));
  await user.click(await screen.findByRole('button', { name: `Skills to ${dest}: merge` }));
  await user.click(await screen.findByRole('button', { name: new RegExp(`^${mode}`) }));
}

it('keeps what was not saved, with the reason, when a save fails partway', async () => {
  const user = userEvent.setup();
  vi.mocked(api.updateTarget).mockImplementation((name) =>
    name === 'cursor' ? Promise.reject(new Error('disk full')) : Promise.resolve({} as never),
  );
  open();
  await pickMode(user, 'claude', 'copy');
  await pickMode(user, 'cursor', 'symlink');
  await user.click(screen.getByRole('button', { name: 'Save' }));

  await screen.findByText(/not saved: disk full/);
  expect(vi.mocked(api.updateTarget).mock.calls).toEqual([
    ['claude', { mode: 'copy' }],
    ['cursor', { mode: 'symlink' }],
  ]);
  expect(screen.getByText('1 change not saved')).toBeInTheDocument();
});

it('still says MCP was left out after a sync did the rest', async () => {
  const user = userEvent.setup();
  vi.mocked(api.updateTarget).mockResolvedValue({} as never);
  vi.mocked(mcpApi.list).mockResolvedValue({
    source: { targets: [], servers: {} },
    paths: {},
    previewError: 'jira is set twice',
  } as never);
  vi.mocked(api.diff).mockResolvedValue({
    diffs: [{ target: 'claude', items: [{ skill: 'pdf', action: 'link', reason: 'new' }] }],
  } as never);
  vi.mocked(api.sync).mockImplementation(() => {
    vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as never);
    return Promise.resolve({ results: [] } as never);
  });
  open();
  await pickMode(user, 'claude', 'copy');
  await user.click(screen.getByRole('button', { name: 'Save' }));
  await user.click(await screen.findByRole('button', { name: /^Sync/ }));

  await screen.findByText('Sync complete');
  await waitForElementToBeRemoved(() => screen.queryByText('Sync complete'), { timeout: 4000 });
  expect(screen.getByText(/jira is set twice/)).toBeInTheDocument();
});

it('links a project that only has extras to its page', async () => {
  const user = userEvent.setup();
  vi.mocked(api.listExtras).mockResolvedValueOnce({
    extras: [
      { name: 'app@rules', project: 'app', targets: [{ path: '/work/app/rules', mode: 'merge' }] },
    ],
  } as never);
  vi.mocked(api.listProjects).mockResolvedValueOnce({
    projects: [{ name: 'app', path: '/work/app', missing: false }],
  } as never);
  open();
  await user.click(await screen.findByRole('button', { name: /^app/ }));
  await user.click(await screen.findByRole('button', { name: /^Extras to app/ }));
  expect(await screen.findByRole('link', { name: /Projects/ })).toHaveAttribute(
    'href',
    '/projects/%2Fwork%2Fapp?tab=extras',
  );
});

it('does not ask for projects when no extra belongs to one', async () => {
  open();
  await screen.findByRole('button', { name: /^claude/ });
  expect(api.listProjects).not.toHaveBeenCalled();
});

it('finds a converted agent on the map by its source file', async () => {
  const user = userEvent.setup();
  vi.mocked(api.listSkills).mockResolvedValue({
    resources: [{ name: 'guide', kind: 'agent', flatName: 'guide.md', relPath: 'guide.md' }],
  } as never);
  vi.mocked(api.getSyncMatrix).mockResolvedValue({
    entries: [{ skill: 'guide.md', target: 'claude', status: 'synced', reason: '', kind: 'agent' }],
  } as never);
  vi.mocked(api.diff).mockResolvedValue({
    diffs: [
      {
        target: 'claude',
        items: [
          { skill: 'guide.txt', source: 'guide.md', action: 'link', reason: 'x', kind: 'agent' },
        ],
      },
    ],
  } as never);
  open();
  await user.click(await screen.findByRole('button', { name: 'See the list' }));
  await user.click(await screen.findByRole('button', { name: /guide\.txt/ }));
  expect(await screen.findByRole('button', { name: /^guide.*goes to/ })).toBeInTheDocument();
});
