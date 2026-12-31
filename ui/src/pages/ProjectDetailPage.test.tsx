import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { api, ApiError, type ProjectList } from '../api/client';
import { I18nProvider } from '../i18n';
import { ToastProvider } from '../components/Toast';
import ProjectDetailPage from './ProjectDetailPage';

const idle = { data: undefined, isPending: false, error: null };
vi.mock('../hooks/useSharedQueries', async (load) => ({
  ...(await load<typeof import('../hooks/useSharedQueries')>()),
  useMcpQuery: () => idle,
  useHooksQuery: () => idle,
  useAvailableTargetsQuery: () => idle,
}));
vi.mock('../api/client', async (load) => {
  const actual = await load<typeof import('../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      listProjects: vi.fn(),
      listTargets: vi.fn().mockResolvedValue({ targets: [], sourceSkillCount: 0 }),
      previewSyncMatrix: vi.fn().mockResolvedValue({ entries: [] }),
      removeProject: vi.fn(),
      saveProject: vi.fn(),
    },
  };
});

const everything = { mode: 'merge', include: [], exclude: [] };
const tools = [
  { name: 'claude', skillsPath: '.claude/skills', agentsPath: '' },
  { name: 'cursor', skillsPath: '.cursor/skills', agentsPath: '' },
];
const list = (origin: 'shared' | 'local', targets: string[]): ProjectList => ({
  projects: [
    {
      root: '/work/app',
      path: '/work/app',
      name: 'app',
      origin,
      sharedCopy: origin === 'local',
      targets,
      skills: everything,
      agents: null,
      groups: [],
      missing: false,
      hasOwnConfig: false,
    },
  ],
  convertible: [],
  tools,
});

describe('Project detail page', () => {
  // A kept draft of the removed copy would be saved into config.yaml for every machine.
  it("drops this machine's settings once only its copy is removed", async () => {
    const user = userEvent.setup();
    vi.mocked(api.listProjects)
      .mockResolvedValueOnce(list('local', ['claude', 'cursor']))
      .mockResolvedValue(list('shared', ['claude']));
    vi.mocked(api.removeProject).mockResolvedValue({
      success: true,
      root: '/work/app',
      origin: 'local',
      originPath: '',
      remaining: true,
    });
    render(
      <MemoryRouter initialEntries={['/projects/%2Fwork%2Fapp']}>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <Routes>
                <Route path="/projects/:root" element={<ProjectDetailPage />} />
              </Routes>
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click(await screen.findByRole('button', { name: 'Remove project' }));
    await user.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Remove project' }),
    );
    await waitFor(() => expect(api.listProjects).toHaveBeenCalledTimes(2));
    await waitFor(() => expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled());
  });

  // The save replaces the whole entry, so a custom name the page does not edit is sent back.
  it('keeps a custom name when saving other settings', async () => {
    const user = userEvent.setup();
    const named = list('shared', ['claude']);
    named.projects[0] = { ...named.projects[0], name: 'shop', customName: 'shop' };
    vi.mocked(api.listProjects).mockResolvedValue(named);
    vi.mocked(api.saveProject).mockResolvedValue({
      success: true,
      root: '/work/app',
      origin: 'shared',
      originPath: '',
    });
    render(
      <MemoryRouter initialEntries={['/projects/%2Fwork%2Fapp']}>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <Routes>
                <Route path="/projects/:root" element={<ProjectDetailPage />} />
              </Routes>
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click(
      await screen.findByRole('checkbox', { name: 'Keep synced files out of git status' }),
    );
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() =>
      expect(api.saveProject).toHaveBeenCalledWith(
        expect.objectContaining({ name: 'shop', gitExclude: true }),
      ),
    );
  });

  // The CLI's --no-skills --no-agents is allowed, so the page must be able to save it too.
  it('saves a project with skills and agents both off', async () => {
    const user = userEvent.setup();
    vi.mocked(api.listProjects).mockResolvedValue(list('shared', ['claude']));
    vi.mocked(api.saveProject).mockResolvedValue({
      success: true,
      root: '/work/app',
      origin: 'shared',
      originPath: '',
    });
    render(
      <MemoryRouter initialEntries={['/projects/%2Fwork%2Fapp']}>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <Routes>
                <Route path="/projects/:root" element={<ProjectDetailPage />} />
              </Routes>
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click(await screen.findByRole('switch', { name: 'Sync skills to this project' }));
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() =>
      expect(api.saveProject).toHaveBeenCalledWith(
        expect.objectContaining({ skills: null, agents: null }),
      ),
    );
  });

  it('forces a removal only after the server refused it for a missing source', async () => {
    const user = userEvent.setup();
    vi.mocked(api.listProjects).mockResolvedValue(list('shared', ['claude']));
    vi.mocked(api.removeProject)
      .mockReset()
      .mockRejectedValueOnce(new ApiError(500, 'disk full'))
      .mockRejectedValueOnce(
        new ApiError(409, 'no source', { code: 'source_unavailable', params: { path: '/mnt' } }),
      )
      .mockRejectedValueOnce(
        new ApiError(409, 'no source', { code: 'source_unavailable', params: { path: '/mnt' } }),
      )
      .mockResolvedValue({ success: true, root: '/work/app', origin: 'shared', originPath: '' });
    render(
      <MemoryRouter initialEntries={['/projects/%2Fwork%2Fapp']}>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <Routes>
                <Route path="/projects/:root" element={<ProjectDetailPage />} />
              </Routes>
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click(await screen.findByRole('button', { name: 'Remove project' }));
    const press = async (name: string) =>
      user.click(await within(screen.getByRole('dialog')).findByRole('button', { name }));
    // Any other failure keeps the plain removal.
    await press('Remove project');
    await screen.findByText('disk full');
    await press('Remove project');
    // Reopening the dialog asks the server again.
    await within(screen.getByRole('dialog')).findByRole('button', { name: 'Remove anyway' });
    await press('Cancel');
    await user.click(screen.getByRole('button', { name: 'Remove project' }));
    await press('Remove project');
    expect(api.removeProject).toHaveBeenLastCalledWith('/work/app', false, false);
    await press('Remove anyway');
    expect(api.removeProject).toHaveBeenLastCalledWith('/work/app', false, true);
  });
});
