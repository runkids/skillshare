import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { beforeEach, expect, it, vi } from 'vitest';
import PluginList from './PluginList';
import { pluginsApi, type PluginInventory } from '../../api/plugins';

vi.mock('../../context/AppContext', () => ({ useAppContext: () => ({ isProjectMode: false }) }));
vi.mock('../../i18n', async (original) => ({
  ...(await original<typeof import('../../i18n')>()),
  useT: () => (key: string) => key,
}));
vi.mock('../../api/plugins', async (original) => ({
  ...(await original<typeof import('../../api/plugins')>()),
  pluginsApi: { discover: vi.fn() },
}));
beforeEach(() => vi.clearAllMocks());
const show = (inventory: PluginInventory, onAdd = vi.fn()) => {
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <PluginList
        inventory={inventory}
        names={['demo']}
        busy={false}
        working=""
        onToggle={vi.fn()}
        onMenu={vi.fn()}
        onGroupMenu={vi.fn()}
        onAdd={onAdd}
        onBlocked={vi.fn()}
      />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole('button', { name: 'mcp.chooseAgents' }));
};
it('adds Codex from the catalog, not the previously installed Claude release folder', async () => {
  const source = 'https://github.com/example/plugins.git';
  vi.mocked(pluginsApi.discover).mockResolvedValue({
    source,
    digest: 'abc',
    candidates: [
      { name: 'demo', targets: ['codex'], description: '', version: '', components: [] },
    ],
  });
  const onAdd = vi.fn();
  show(
    {
      targetDefinitions: [
        { target: 'claude', label: 'Claude', project: true, operations: ['add'] },
        { target: 'codex', label: 'Codex', project: true, operations: ['add'] },
      ],
      packages: {
        demo: {
          source,
          bindings: {
            claude: {
              id: 'demo@market',
              source: 'https://github.com/example/plugins/tree/HEAD/plugins/claude',
              sourceRef: 'release/claude',
            },
          },
        },
      },
      hosts: [],
    },
    onAdd,
  );
  fireEvent.click(await screen.findByRole('checkbox', { name: 'Codex' }));
  expect(pluginsApi.discover).toHaveBeenCalledWith(source, undefined, undefined, 'demo');
  expect(onAdd).toHaveBeenCalledWith(
    expect.objectContaining({ source, targets: ['codex'] }),
    'demo:codex',
  );
});
it('adds another Pi account from an explicit npm recipe without Git discovery', () => {
  const onAdd = vi.fn();
  show(
    {
      targetDefinitions: [
        { target: 'pi', label: 'Pi', project: true, operations: ['add'], npm: true },
        { target: 'pi-work', label: 'Pi work', project: false, operations: ['add'], npm: true },
      ],
      packages: { demo: { source: 'npm:demo@1.2.3', bindings: { pi: { id: '' } } } },
      hosts: [],
    },
    onAdd,
  );
  expect(pluginsApi.discover).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole('checkbox', { name: 'Pi work' }));
  expect(onAdd).toHaveBeenCalledWith(
    { action: 'add', source: 'npm:demo@1.2.3', name: 'demo', targets: ['pi-work'] },
    'demo:pi-work',
  );
});
it('turns syncing of a Herdr mod that only Herdr can take off from its switch', () => {
  const onToggle = vi.fn();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PluginList
        inventory={{
          targetDefinitions: [
            { target: 'herdr-app', label: 'Herdr app', project: false, operations: ['add'] },
          ],
          packages: { demo: { bindings: { 'herdr-app': { id: 'demo' } } } },
          hosts: [],
        }}
        names={['demo']}
        kind="herdr"
        busy={false}
        working=""
        onToggle={onToggle}
        onMenu={vi.fn()}
        onGroupMenu={vi.fn()}
        onAdd={vi.fn()}
        onBlocked={vi.fn()}
      />
    </QueryClientProvider>,
  );
  expect(screen.queryByRole('button', { name: 'mcp.chooseAgents' })).not.toBeInTheDocument();
  fireEvent.click(screen.getByRole('switch', { name: 'plugins.targets Herdr app' }));
  expect(onToggle).toHaveBeenCalledWith('demo', 'herdr-app', false);
});
const repo = 'https://github.com/owner/pixel/tree/main';
const grouped = (
  onToggle = vi.fn(),
  onGroupMenu = vi.fn(),
  updates?: React.ComponentProps<typeof PluginList>['updates'],
) => {
  vi.mocked(pluginsApi.discover).mockResolvedValue({ source: repo, candidates: [] } as never);
  const mod = (sync?: boolean) => ({
    bindings: { 'herdr-app': { id: 'x', source: repo, ...(sync === false && { sync }) } },
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PluginList
        inventory={{
          targetDefinitions: [
            { target: 'herdr-app', label: 'Herdr app', project: false, operations: ['add'] },
          ],
          packages: {
            'company-a': mod(),
            'company-b': mod(false),
            other: { bindings: { 'herdr-app': { id: 'other' } } },
          },
          hosts: [],
        }}
        names={['company-a', 'company-b', 'other']}
        updates={updates}
        kind="herdr"
        busy={false}
        working=""
        onToggle={onToggle}
        onMenu={vi.fn()}
        onGroupMenu={onGroupMenu}
        onAdd={vi.fn()}
        onBlocked={vi.fn()}
      />
    </QueryClientProvider>,
  );
};
it('opens a group to the switch of each package in it', () => {
  const onToggle = vi.fn();
  grouped(onToggle);
  fireEvent.click(screen.getByRole('button', { name: 'plugins.groupShow' }));
  expect(screen.getAllByRole('switch')).toHaveLength(3);
  fireEvent.click(screen.getAllByRole('switch')[1]);
  expect(onToggle).toHaveBeenCalledWith('company-b', 'herdr-app', true);
});
it('hands the group menu every package in the group', () => {
  const onGroupMenu = vi.fn();
  grouped(vi.fn(), onGroupMenu);
  fireEvent.click(screen.getAllByRole('button', { name: 'mcp.moreActions' })[0]);
  expect(onGroupMenu).toHaveBeenCalledWith(expect.anything(), ['company-a', 'company-b']);
});
it('names what an update adds on the row, and on its group while closed', () => {
  const added = { 'herdr-app': { version: '2.0.0', addedComponents: ['hooks'] } };
  grouped(vi.fn(), vi.fn(), { 'company-a': added, other: added });
  expect(screen.getAllByText('plugins.addedComponents hooks')).toHaveLength(2);
});
