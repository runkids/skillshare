import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError, api } from '../api/client';
import type { Overview, Target } from '../api/client';
import { hooksApi } from '../api/hooks';
import type { HookInventory } from '../api/hooks';
import { mcpApi } from '../api/mcp';
import { pluginsApi } from '../api/plugins';
import { ToastProvider } from '../components/Toast';
import { I18nProvider } from '../i18n';
import { queryKeys } from '../lib/queryKeys';
import DashboardPage from './DashboardPage';

const appContext = vi.hoisted(() => ({ isProjectMode: false }));
vi.mock('../context/AppContext', () => ({ useAppContext: () => appContext }));
vi.mock('../api/client', async (load) => {
  const actual = await load<typeof import('../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      getOverview: vi.fn(),
      listTargets: vi.fn(),
      listExtras: vi.fn(),
      listLog: vi.fn(),
      auditAll: vi.fn(),
      check: vi.fn(),
      getVersionCheck: vi.fn(),
      getUpdatePolicy: vi.fn(),
      deleteRepo: vi.fn(),
      update: vi.fn(),
    },
  };
});
vi.mock('../api/mcp', async (load) => {
  const actual = await load<typeof import('../api/mcp')>();
  return { ...actual, mcpApi: { ...actual.mcpApi, list: vi.fn() } };
});
vi.mock('../api/hooks', async (load) => {
  const actual = await load<typeof import('../api/hooks')>();
  return { ...actual, hooksApi: { ...actual.hooksApi, list: vi.fn() } };
});
vi.mock('../api/plugins', async (load) => {
  const actual = await load<typeof import('../api/plugins')>();
  return { ...actual, pluginsApi: { ...actual.pluginsApi, list: vi.fn() } };
});

vi.mock('../components/relation-map/RelationMap', () => ({
  default: () => <input aria-label="unsaved" />,
}));

function target(name: string, status: string): Target {
  return {
    name,
    path: `/home/dev/.${name}/skills`,
    mode: 'merge',
    targetNaming: 'flat',
    status,
    skillsEnabled: true,
    linkedCount: 3,
    localCount: 0,
    include: [],
    exclude: [],
    expectedSkillCount: 3,
    missingSkillCount: 0,
  } as Target;
}

function renderPage(
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } }),
  at = '/',
) {
  return render(
    <MemoryRouter initialEntries={[at]}>
      <QueryClientProvider client={client}>
        <I18nProvider>
          <ToastProvider>
            <DashboardPage />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
}

describe('DashboardPage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    appContext.isProjectMode = false;
    vi.mocked(api.getOverview).mockResolvedValue({
      skillCount: 3,
      agentCount: 0,
      source: '/home/dev/skills',
      trackedRepos: [],
    } as unknown as Overview);
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [target('codex', 'merged'), target('cursor', 'not exist')],
      sourceSkillCount: 3,
    } as Awaited<ReturnType<typeof api.listTargets>>);
    vi.mocked(api.listExtras).mockResolvedValue({ extras: [] } as unknown as Awaited<
      ReturnType<typeof api.listExtras>
    >);
    vi.mocked(api.listLog).mockResolvedValue({ entries: [] } as unknown as Awaited<
      ReturnType<typeof api.listLog>
    >);
    vi.mocked(api.auditAll).mockReturnValue(new Promise(() => {}));
    vi.mocked(api.check).mockReturnValue(new Promise(() => {}));
    vi.mocked(api.getVersionCheck).mockReturnValue(new Promise(() => {}));
    vi.mocked(api.getUpdatePolicy).mockReturnValue(new Promise(() => {}));
    vi.mocked(mcpApi.list).mockReturnValue(new Promise(() => {}));
    vi.mocked(pluginsApi.list).mockReturnValue(new Promise(() => {}));
    vi.mocked(hooksApi.list).mockResolvedValue({
      source: { entries: { lint: { bindings: {} }, fmt: { bindings: {} } } },
    } as unknown as HookInventory);
  });

  it('keeps what is not saved on the relation map when a refetch fails', async () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    renderPage(client, '/?tab=map');
    await userEvent.type(await screen.findByLabelText('unsaved'), 'draft');
    vi.mocked(api.getOverview).mockRejectedValue(new Error('server stopped'));
    await act(async () => {
      await client.invalidateQueries({ queryKey: queryKeys.overview });
      // The page hears of the failure in a task of its own.
      await new Promise((resolve) => setTimeout(resolve));
    });
    expect(client.getQueryState(queryKeys.overview)?.status).toBe('error');
    expect(screen.getByLabelText('unsaved')).toHaveValue('draft');
  });

  it('does not call the CLI up to date after a failed check', async () => {
    vi.mocked(api.getUpdatePolicy).mockResolvedValue({ enabled: true } as Awaited<
      ReturnType<typeof api.getUpdatePolicy>
    >);
    vi.mocked(api.getVersionCheck).mockResolvedValue({
      cliVersion: '1.2.3',
      cliUpdateAvailable: false,
      cliCheckFailed: true,
      skillVersion: '1.2.3',
      skillLatest: '1.2.3',
      skillUpdateAvailable: false,
    });
    renderPage();
    expect(await screen.findByText('Check failed')).toBeInTheDocument();
  });

  it('shows pending replacements even when the linked count matches', async () => {
    vi.mocked(api.listTargets).mockResolvedValue({
      targets: [{ ...target('codex', 'merged'), missingSkillCount: 1 }],
      sourceSkillCount: 3,
    } as Awaited<ReturnType<typeof api.listTargets>>);
    renderPage();
    expect((await screen.findAllByText('1 pending')).length).toBeGreaterThan(0);
  });

  describe('updating a tracked repo', () => {
    beforeEach(() => {
      vi.mocked(api.getOverview).mockResolvedValue({
        skillCount: 3,
        agentCount: 0,
        source: '/home/dev/skills',
        trackedRepos: [{ name: '_team', skillCount: 1, dirty: false }],
      } as unknown as Overview);
      vi.mocked(api.check).mockResolvedValue({
        tracked_repos: [{ name: '_team', status: 'behind', behind: 2 }],
        linked_repos: [],
        skills: [],
      } as unknown as Awaited<ReturnType<typeof api.check>>);
    });

    it('offers Update only after a check finds the repo behind', async () => {
      renderPage();
      await screen.findByRole('button', { name: 'Repo actions' });
      expect(screen.queryByRole('button', { name: 'Update' })).not.toBeInTheDocument();
      await userEvent.click(screen.getByRole('button', { name: 'Check for updates' }));
      expect(await screen.findByRole('button', { name: 'Update' })).toBeInTheDocument();
    });

    it('drops Update once the repo is pulled', async () => {
      vi.mocked(api.update).mockResolvedValue({
        results: [{ name: '_team', action: 'updated', message: 'done' }],
      } as unknown as Awaited<ReturnType<typeof api.update>>);
      renderPage();
      await userEvent.click(await screen.findByRole('button', { name: 'Check for updates' }));
      await userEvent.click(await screen.findByRole('button', { name: 'Update' }));
      await waitFor(() =>
        expect(screen.queryByRole('button', { name: 'Update' })).not.toBeInTheDocument(),
      );
    });

    it('forgets the check after leaving the Dashboard, since updates elsewhere do not touch it', async () => {
      const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
      const { unmount } = renderPage(client);
      await userEvent.click(await screen.findByRole('button', { name: 'Check for updates' }));
      await screen.findByRole('button', { name: 'Update' });
      unmount();
      renderPage(client);
      await screen.findByRole('button', { name: 'Repo actions' });
      expect(screen.queryByRole('button', { name: 'Update' })).not.toBeInTheDocument();
    });
  });

  describe('a tracked repo on another branch than it records', () => {
    beforeEach(() => {
      vi.mocked(api.getOverview).mockResolvedValue({
        skillCount: 3,
        agentCount: 0,
        source: '/home/dev/skills',
        trackedRepos: [
          { name: '_team', skillCount: 1, dirty: false, trackedBranch: 'main', branch: 'feature' },
        ],
      } as unknown as Overview);
      vi.mocked(api.check).mockResolvedValue({
        tracked_repos: [
          { name: '_team', status: 'error', message: 'checked out feature, tracking main' },
        ],
        linked_repos: [],
        skills: [],
      } as unknown as Awaited<ReturnType<typeof api.check>>);
    });

    it('shows the branch it records and why update skips it', async () => {
      renderPage();
      const row = (await screen.findByRole('button', { name: 'Repo actions' })).closest('.ss-r')!;
      expect([
        within(row as HTMLElement).getByText('main').textContent,
        within(row as HTMLElement).getByText('On another branch').textContent,
        within(row as HTMLElement).getByText(
          'Checked out feature, tracking main. Switch back to main to update it.',
        ).textContent,
      ]).toHaveLength(3);
    });

    it('warns that a check failed instead of reporting all up to date', async () => {
      renderPage();
      await userEvent.click(await screen.findByRole('button', { name: 'Check for updates' }));
      // One in the toast, one in Needs attention.
      expect(await screen.findAllByText('1 check failed')).toHaveLength(2);
      expect(screen.queryByText('All up to date')).not.toBeInTheDocument();
    });
  });

  it('lists a skill deleted upstream instead of reporting all up to date', async () => {
    vi.mocked(api.check).mockResolvedValue({
      tracked_repos: [],
      linked_repos: [],
      skills: [{ name: 'split', source: 's', version: 'v', status: 'stale' }],
    } as unknown as Awaited<ReturnType<typeof api.check>>);
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Check for updates' }));
    expect(await screen.findByText('Deleted upstream · 1')).toBeInTheDocument();
    expect(screen.queryByText('All up to date')).not.toBeInTheDocument();
  });

  describe('removing a tracked declaration without a checkout', () => {
    beforeEach(() => {
      vi.mocked(api.getOverview).mockResolvedValue({
        skillCount: 0,
        agentCount: 0,
        source: '/home/dev/skills',
        trackedRepos: [{ name: '_team', skillCount: 0, dirty: false, noCheckout: true }],
      } as unknown as Overview);
      vi.mocked(api.check).mockResolvedValue({
        tracked_repos: [{ name: '_team', status: 'behind', behind: 2 }],
        linked_repos: [],
        skills: [],
      } as unknown as Awaited<ReturnType<typeof api.check>>);
    });

    async function openConfirmation() {
      renderPage();
      const row = (await screen.findByText('No checkout on this machine')).closest('.ss-r')!;
      expect(
        within(row as HTMLElement).queryByText(/skills|Clean|Modified/),
      ).not.toBeInTheDocument();
      await userEvent.click(await screen.findByRole('button', { name: 'Check for updates' }));
      expect(screen.queryByRole('button', { name: 'Update' })).not.toBeInTheDocument();
      await userEvent.click(screen.getByRole('button', { name: 'Repo actions' }));
      await userEvent.click(screen.getByRole('menuitem', { name: 'Uninstall' }));
      expect(screen.getByRole('dialog')).toHaveTextContent(
        'Remove the record of "_team"? Nothing on disk is deleted; a folder or link at that path stays.',
      );
    }

    it('removes only the record, refreshes the row and reports record removal', async () => {
      vi.mocked(api.deleteRepo).mockImplementation(async () => {
        vi.mocked(api.getOverview).mockResolvedValue({
          skillCount: 0,
          agentCount: 0,
          source: '/home/dev/skills',
          trackedRepos: [],
        } as unknown as Overview);
        return { success: true, name: '_team', movedToTrash: false };
      });
      await openConfirmation();
      await userEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
      expect(await screen.findByText('Removed repository record "_team"')).toBeInTheDocument();
      await waitFor(() =>
        expect(screen.queryByText('No checkout on this machine')).not.toBeInTheDocument(),
      );
      expect(vi.mocked(api.deleteRepo).mock.calls).toEqual([['_team', false, true]]);
    });

    it.each([false, true])(
      'requires a fresh checkout confirmation after restore (dirty=%s)',
      async (dirty) => {
        vi.mocked(api.deleteRepo).mockRejectedValueOnce(
          new ApiError(409, 'Checkout restored', { code: 'repo_checkout_restored' }),
        );
        await openConfirmation();
        vi.mocked(api.getOverview).mockResolvedValue({
          skillCount: 1,
          agentCount: 0,
          source: '/home/dev/skills',
          trackedRepos: [{ name: '_team', skillCount: 1, dirty }],
        } as unknown as Overview);
        await userEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
        expect(screen.queryByRole('button', { name: 'Retry with Force' })).not.toBeInTheDocument();
        expect(vi.mocked(api.deleteRepo).mock.calls).toEqual([['_team', false, true]]);
        await screen.findByText(dirty ? 'Modified' : 'Clean');
        await userEvent.click(screen.getByRole('button', { name: 'Repo actions' }));
        await userEvent.click(screen.getByRole('menuitem', { name: 'Uninstall' }));
        expect(screen.getByRole('dialog')).toHaveTextContent(
          'This will move all skills in the repo to trash.',
        );
        expect(screen.getByRole('dialog')).not.toHaveTextContent('Nothing on disk is deleted');
        if (dirty)
          vi.mocked(api.deleteRepo).mockRejectedValueOnce(
            new ApiError(409, 'Dirty checkout', { code: 'repo_dirty' }),
          );
        else
          vi.mocked(api.deleteRepo).mockResolvedValueOnce({
            success: true,
            name: '_team',
            movedToTrash: true,
          });
        await userEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
        if (dirty) {
          vi.mocked(api.deleteRepo).mockResolvedValueOnce({
            success: true,
            name: '_team',
            movedToTrash: true,
          });
          await userEvent.click(await screen.findByRole('button', { name: 'Retry with Force' }));
        }
        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
        expect(vi.mocked(api.deleteRepo).mock.calls).toEqual(
          dirty
            ? [
                ['_team', false, true],
                ['_team', false, false],
                ['_team', true, false],
              ]
            : [
                ['_team', false, true],
                ['_team', false, false],
              ],
        );
      },
    );

    it('keeps a failed declaration and never offers force for a nonforceable error', async () => {
      vi.mocked(api.deleteRepo).mockRejectedValue(new ApiError(500, 'Record removal failed'));
      await openConfirmation();
      await userEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
      expect(await screen.findByText('Record removal failed')).toBeInTheDocument();
      expect(screen.getByText('No checkout on this machine')).toBeInTheDocument();
      expect(screen.queryByRole('button', { name: 'Retry with Force' })).not.toBeInTheDocument();
      expect(screen.queryByText('Repository "team" uninstalled.')).not.toBeInTheDocument();
      expect(screen.queryByText('Removed repository record "_team"')).not.toBeInTheDocument();
      expect(vi.mocked(api.deleteRepo).mock.calls).toEqual([['_team', false, true]]);
    });
  });

  describe('uninstalling a tracked repo', () => {
    const dirty = new ApiError(409, 'uncommitted changes (use force to override)', {
      code: 'repo_dirty',
    });

    async function confirmUninstall() {
      vi.mocked(api.getOverview).mockResolvedValue({
        skillCount: 3,
        agentCount: 0,
        source: '/home/dev/skills',
        trackedRepos: [{ name: '_team', skillCount: 1, dirty: false }],
      } as unknown as Overview);
      renderPage();
      await userEvent.click(await screen.findByRole('button', { name: 'Repo actions' }));
      await userEvent.click(screen.getByRole('menuitem', { name: 'Uninstall' }));
      await userEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
    }

    it('removes a clean repo in one request without force', async () => {
      vi.mocked(api.deleteRepo).mockResolvedValue({
        success: true,
        name: '_team',
        movedToTrash: true,
      });
      await confirmUninstall();
      await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
      expect(vi.mocked(api.deleteRepo).mock.calls).toEqual([['_team', false, false]]);
    });

    it('reports record-only removal when the selected checkout is now absent', async () => {
      vi.mocked(api.deleteRepo).mockResolvedValue({
        success: true,
        name: '_team',
        movedToTrash: false,
      });
      await confirmUninstall();
      expect(await screen.findByText('Removed repository record "_team"')).toBeInTheDocument();
      expect(vi.mocked(api.deleteRepo).mock.calls).toEqual([['_team', false, false]]);
    });

    it('retries a dirty repo with force once the user confirms', async () => {
      vi.mocked(api.deleteRepo)
        .mockRejectedValueOnce(dirty)
        .mockResolvedValue({ success: true, name: '_team', movedToTrash: true });
      await confirmUninstall();
      expect(await screen.findByText(/"team" has uncommitted changes/)).toBeInTheDocument();
      await userEvent.click(screen.getByRole('button', { name: 'Retry with Force' }));
      await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
      expect(vi.mocked(api.deleteRepo).mock.calls).toEqual([
        ['_team', false, false],
        ['_team', true, false],
      ]);
    });

    it('leaves a dirty repo alone when the user cancels', async () => {
      vi.mocked(api.deleteRepo).mockRejectedValue(dirty);
      await confirmUninstall();
      await screen.findByRole('button', { name: 'Retry with Force' });
      await userEvent.click(screen.getByRole('button', { name: 'Cancel' }));
      await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
      expect(vi.mocked(api.deleteRepo).mock.calls).toEqual([['_team', false, false]]);
    });
  });
});
