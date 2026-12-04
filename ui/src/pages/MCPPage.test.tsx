import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { I18nProvider } from '../i18n';
import { mcpApi } from '../api/mcp';
import type { MCPServer } from '../api/mcp';
import { ToastProvider } from '../components/Toast';
import MCPPage from './MCPPage';

vi.mock('../context/AppContext', () => ({ useAppContext: () => ({ isProjectMode: false }) }));
vi.mock('../api/mcp', async (load) => ({
  ...(await load<typeof import('../api/mcp')>()),
  mcpApi: {
    list: vi.fn(),
    preview: vi.fn(),
    import: vi.fn().mockResolvedValue({ candidates: [] }),
    save: vi.fn(),
    open: vi.fn().mockResolvedValue({ editor: 'code', path: '/.claude.json', pid: 1 }),
    render: vi.fn().mockResolvedValue({ rendered: [] }),
  },
}));

describe('MCP page', () => {
  it("shows a shared server as saved, so each project's own targets decide its files", async () => {
    const user = userEvent.setup();
    vi.mocked(mcpApi.list).mockResolvedValue({
      source: {
        path: '',
        configPath: '',
        targets: ['claude'],
        servers: { docs: { url: 'https://docs.example/mcp', global: false, targets: ['cursor'] } },
        projects: {
          '/work/api': { use: ['docs'] },
          '/work/billing': { use: ['docs'], overrides: { docs: { targets: ['pi'] } } },
        },
      },
      projectConfigs: [],
      paths: {},
      detected: [],
      local: false,
      openable: [],
      projectPaths: {},
      projectExisting: {},
      previewError: '',
      backups: [],
      unmanaged: [],
      plan: null,
    } as Awaited<ReturnType<typeof mcpApi.list>>);
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <MCPPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click(await screen.findByRole('button', { name: 'More actions for docs' }));
    await user.click(await screen.findByRole('menuitem', { name: /View what each Agent gets/ }));
    await waitFor(() =>
      expect(mcpApi.render).toHaveBeenCalledWith(
        expect.objectContaining({ server: expect.objectContaining({ targets: ['cursor'] }) }),
      ),
    );
  });

  it("opens an Agent's config file by target, not by path", async () => {
    const user = userEvent.setup();
    vi.mocked(mcpApi.list).mockResolvedValue({
      source: { path: '', configPath: '', targets: ['claude'], servers: {} },
      projectConfigs: [],
      paths: { claude: '/.claude.json' },
      detected: ['claude'],
      local: false,
      openable: ['claude'],
      projectPaths: {},
      projectExisting: {},
      previewError: '',
      backups: [],
      unmanaged: [],
      plan: null,
    } as Awaited<ReturnType<typeof mcpApi.list>>);
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <MCPPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click(await screen.findByRole('button', { name: /^Open in editor · Claude/ }));
    expect(mcpApi.open).toHaveBeenCalledWith('claude', {});
  });

  it("imports a project's conflicting entry from that project's Agent file", async () => {
    const user = userEvent.setup();
    vi.mocked(mcpApi.list).mockResolvedValue({
      source: {
        path: '',
        configPath: '',
        targets: ['claude'],
        servers: {},
        projects: { '/work/app': { targets: ['cursor'], servers: { docs: { command: 'npx' } } } },
      },
      projectConfigs: [],
      paths: { claude: '/.claude.json', cursor: '/.cursor/mcp.json' },
      detected: ['claude', 'cursor'],
      local: false,
      openable: [],
      projectPaths: {},
      projectExisting: {},
      previewError: '',
      backups: [],
      unmanaged: [],
      plan: {
        revision: '',
        sourcePath: '',
        blocked: true,
        changes: [
          {
            target: 'cursor',
            path: '/work/app/.cursor/mcp.json',
            name: 'docs',
            root: '/work/app',
            action: 'conflict',
            message: 'existing entry is not managed; import it to explicitly adopt it',
          },
        ],
      },
    } as Awaited<ReturnType<typeof mcpApi.list>>);
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <MCPPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click(await screen.findByRole('button', { name: 'Import from Cursor' }));
    await waitFor(() =>
      expect(mcpApi.import).toHaveBeenCalledWith({ from: 'cursor', root: '/work/app' }),
    );
  });

  // Replacing one Agent at a time left the other conflict blocking the sync, so the dialog could never apply.
  it('replaces every conflicting entry of the server at once', async () => {
    const user = userEvent.setup();
    const unmanaged = 'existing entry is not managed; import it to explicitly adopt it';
    vi.mocked(mcpApi.list).mockResolvedValue({
      source: {
        path: '',
        configPath: '',
        targets: ['claude', 'codex'],
        servers: { docs: { command: 'npx' } },
      },
      projectConfigs: [],
      paths: { claude: '/.claude.json', codex: '/.codex/config.toml' },
      detected: ['claude', 'codex'],
      local: false,
      openable: [],
      projectPaths: {},
      projectExisting: {},
      previewError: '',
      backups: [],
      unmanaged: [],
      plan: {
        revision: '',
        sourcePath: '',
        blocked: true,
        changes: [
          {
            target: 'claude',
            path: '/.claude.json',
            name: 'docs',
            action: 'conflict',
            message: unmanaged,
          },
          {
            target: 'codex',
            path: '/.codex/config.toml',
            name: 'docs',
            action: 'conflict',
            message: unmanaged,
          },
        ],
      },
    } as Awaited<ReturnType<typeof mcpApi.list>>);
    vi.mocked(mcpApi.preview).mockResolvedValue({
      revision: '',
      sourcePath: '',
      blocked: false,
      changes: [],
    });
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <MCPPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click((await screen.findAllByRole('button', { name: 'Replace with source' }))[0]);
    expect(mcpApi.preview).toHaveBeenCalledWith({
      resolutions: [
        { target: 'claude', name: 'docs', action: 'replace' },
        { target: 'codex', name: 'docs', action: 'replace' },
      ],
    });
  });

  // Each save sends the revision it previewed; a second one racing it would be refused.
  it('holds the other toggles while a save is on its way', async () => {
    const user = userEvent.setup();
    vi.mocked(mcpApi.list).mockResolvedValue({
      source: {
        path: '',
        configPath: '',
        targets: ['claude'],
        servers: { a: { command: 'npx' }, b: { command: 'npx' } },
      },
      projectConfigs: [],
      paths: { claude: '/.claude.json' },
      detected: ['claude'],
      local: false,
      openable: ['claude'],
      projectPaths: {},
      projectExisting: {},
      previewError: '',
      backups: [],
      unmanaged: [],
      plan: null,
    } as Awaited<ReturnType<typeof mcpApi.list>>);
    vi.mocked(mcpApi.save).mockReturnValue(new Promise(() => {}));
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <MCPPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click(await screen.findByRole('button', { name: 'Choose which agents get a' }));
    await user.click(screen.getByRole('button', { name: 'Choose which agents get b' }));
    const [first, second] = screen.getAllByRole('checkbox', { name: /Claude/ });
    await user.click(first);
    expect(second).toBeDisabled();
  });

  it("drops only the server's own targets when it goes back to the defaults", async () => {
    const user = userEvent.setup();
    vi.mocked(mcpApi.save)
      .mockClear()
      .mockResolvedValue(undefined as never);
    vi.mocked(mcpApi.list).mockResolvedValue({
      source: {
        path: '',
        configPath: '',
        targets: ['claude'],
        servers: {
          docs: { url: 'https://docs.example/mcp', headers: { 'X-Team': 'docs' }, targets: [] },
        },
      },
      projectConfigs: [],
      paths: { claude: '/.claude.json' },
      detected: ['claude'],
      local: false,
      openable: [],
      projectPaths: {},
      projectExisting: {},
      previewError: '',
      backups: [],
      unmanaged: [],
      plan: null,
    } as Awaited<ReturnType<typeof mcpApi.list>>);
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <MCPPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    await user.click(await screen.findByRole('button', { name: 'Choose which agents get docs' }));
    await user.click(screen.getByRole('button', { name: 'Use default targets' }));
    await waitFor(() => expect(mcpApi.save).toHaveBeenCalled());
    // As sent over the wire: a missing key, which the source reads as following the defaults.
    expect(JSON.parse(JSON.stringify(vi.mocked(mcpApi.save).mock.lastCall?.[0]))).toEqual({
      name: 'docs',
      server: { url: 'https://docs.example/mcp', headers: { 'X-Team': 'docs' } },
      replace: true,
    });
  });

  // The list reads back what the last save sent, as the source would.
  const listWith = (targets: string[] | undefined) => {
    let server: MCPServer = { url: 'https://docs.example/mcp', targets };
    vi.mocked(mcpApi.save)
      .mockClear()
      .mockImplementation(async (m) => {
        server = m.server ?? server;
        return undefined as never;
      });
    vi.mocked(mcpApi.list).mockImplementation(
      async () =>
        ({
          source: {
            path: '',
            configPath: '',
            targets: ['claude', 'codex'],
            servers: { docs: server },
          },
          projectConfigs: [],
          paths: { claude: '/.claude.json', codex: '/.codex/config.toml' },
          detected: ['claude', 'codex'],
          local: false,
          openable: [],
          projectPaths: {},
          projectExisting: {},
          previewError: '',
          backups: [],
          unmanaged: [],
          plan: null,
        }) as Awaited<ReturnType<typeof mcpApi.list>>,
    );
  };
  const renderPage = () =>
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>
              <MCPPage />
            </ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
  // The targets each save sent, as they go over the wire.
  const sentTargets = () =>
    vi
      .mocked(mcpApi.save)
      .mock.calls.map(
        ([m]) => JSON.parse(JSON.stringify(m)).server.targets as string[] | undefined,
      );

  it('follows the defaults again when a row that followed them is ticked back to them', async () => {
    const user = userEvent.setup();
    listWith(undefined);
    renderPage();
    await user.click(await screen.findByRole('button', { name: 'Choose which agents get docs' }));
    await user.click(screen.getByRole('checkbox', { name: /Codex/ }));
    await waitFor(() => expect(screen.getByRole('checkbox', { name: /Codex/ })).toBeEnabled());
    await user.click(screen.getByRole('checkbox', { name: /Codex/ }));
    await waitFor(() => expect(mcpApi.save).toHaveBeenCalledTimes(2));
    expect(sentTargets()).toEqual([['claude'], undefined]);
  });

  it("keeps a row's own list when it is ticked to match the defaults", async () => {
    const user = userEvent.setup();
    listWith(['claude']);
    renderPage();
    await user.click(await screen.findByRole('button', { name: 'Choose which agents get docs' }));
    await user.click(screen.getByRole('checkbox', { name: /Codex/ }));
    await waitFor(() => expect(mcpApi.save).toHaveBeenCalledTimes(1));
    expect(sentTargets()).toEqual([['claude', 'codex']]);
  });

  it('keeps following the defaults it was just set back to when an Agent is ticked off and on', async () => {
    const user = userEvent.setup();
    listWith(['claude']);
    renderPage();
    await user.click(await screen.findByRole('button', { name: 'Choose which agents get docs' }));
    await user.click(screen.getByRole('button', { name: 'Use default targets' }));
    await user.click(
      within(await screen.findByRole('dialog')).getByRole('button', {
        name: 'Use default targets',
      }),
    );
    await waitFor(() => expect(mcpApi.save).toHaveBeenCalledTimes(1));
    await waitFor(() => expect(screen.getByRole('checkbox', { name: /Codex/ })).toBeChecked());
    await user.click(screen.getByRole('checkbox', { name: /Codex/ }));
    await waitFor(() => expect(screen.getByRole('checkbox', { name: /Codex/ })).toBeEnabled());
    await user.click(screen.getByRole('checkbox', { name: /Codex/ }));
    await waitFor(() => expect(mcpApi.save).toHaveBeenCalledTimes(3));
    expect(sentTargets()).toEqual([undefined, ['claude'], undefined]);
  });
});
