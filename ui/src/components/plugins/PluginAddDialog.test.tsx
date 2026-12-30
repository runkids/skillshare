import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ToastProvider } from '../Toast';
import PluginAddDialog from './PluginAddDialog';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { bundlesApi } from '../../api/bundles';
import { pluginsApi } from '../../api/plugins';

const context = vi.hoisted(() => ({ isProjectMode: false }));
vi.mock('../../context/AppContext', () => ({ useAppContext: () => context }));
vi.mock('../../i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../../i18n')>()),
  useT: () => (key: string) => key,
}));
vi.mock('../../api/plugins', async (original) => ({
  ...(await original<typeof import('../../api/plugins')>()),
  pluginsApi: { discover: vi.fn(), roamPreview: vi.fn(), roamConfirm: vi.fn() },
}));

describe('PluginAddDialog targets', () => {
  it.each([
    ['example/suite', 'https://github.com/example/suite.git'],
    ['npm:@acme/polls', 'npm:@acme/polls'],
    ['pi-roam plugin install npm:@acme/polls', 'npm:@acme/polls'],
  ])('installs %s only after confirming its native preview', async (source, arg) => {
    vi.mocked(pluginsApi.roamPreview).mockResolvedValue({
      version: '1.12.0',
      previewID: 'review',
      preview: {
        source: arg,
        artifact: { version: '1' },
        warnings: ['review warning'],
        plugins: ['demo.one', 'demo.two'].map((name) => ({
          name,
          title: name,
          version: '1',
          description: '',
          requires: [],
        })),
      },
    });
    vi.mocked(pluginsApi.discover).mockResolvedValue({
      roamSource: arg,
      source: arg,
      digest: '',
      candidates: [],
    });
    const preview = vi.fn();
    render(
      <ToastProvider>
        <PluginAddDialog showRoam onClose={() => {}} onPreview={preview} />
      </ToastProvider>,
    );
    const input = screen.getByPlaceholderText('owner/repo');
    fireEvent.change(input, { target: { value: source } });
    fireEvent.submit(input.closest('form')!);
    if (source.startsWith('npm:')) {
      fireEvent.click(await screen.findByRole('checkbox', { name: 'Pi Roam' }));
      fireEvent.click(screen.getByText('plugins.preview'));
    }
    expect(await screen.findByRole('checkbox', { name: 'demo.one' })).toBeTruthy();
    expect(screen.getByText('review warning')).toBeTruthy();
    expect(pluginsApi.roamPreview).toHaveBeenCalledWith(arg);
    expect(pluginsApi.roamConfirm).not.toHaveBeenCalled();
    expect(screen.getByText('plugins.roamInstallManage').closest('button')?.disabled).toBe(true);
    fireEvent.click(screen.getByText('resources.select.selectAll'));
    expect((screen.getByRole('checkbox', { name: 'demo.two' }) as HTMLInputElement).checked).toBe(
      true,
    );
    fireEvent.click(screen.getByText('resources.select.clear'));
    expect(screen.getByText('plugins.roamInstallManage').closest('button')?.disabled).toBe(true);
    fireEvent.click(screen.getByRole('checkbox', { name: 'demo.one' }));
    fireEvent.click(screen.getByText('plugins.roamInstallManage'));
    await waitFor(() =>
      expect(pluginsApi.roamConfirm).toHaveBeenCalledWith('install', 'review', ['demo.one']),
    );
    if (source.includes('npm:')) expect(pluginsApi.discover).not.toHaveBeenCalled();
    else
      expect(pluginsApi.discover).toHaveBeenCalledWith(
        source,
        undefined,
        undefined,
        undefined,
        true,
      );
    expect(preview).not.toHaveBeenCalled();
  });

  beforeEach(() => {
    vi.clearAllMocks();
    context.isProjectMode = false;
    vi.mocked(pluginsApi.discover).mockResolvedValue({
      targetDefinitions: [
        { target: 'cursor', label: 'Cursor', project: false, operations: ['add'] },
        { target: 'antigravity', label: 'Antigravity Desktop', project: true, operations: ['add'] },
        { target: 'pi', label: 'Pi', project: true, operations: ['add'] },
        { target: 'opencode', label: 'OpenCode', project: true, operations: ['add'] },
      ],
      source: '/demo',
      digest: 'abc',
      candidates: [
        {
          name: 'demo',
          description: '',
          version: '1',
          components: ['skills'],
          targets: ['cursor', 'antigravity', 'pi', 'opencode'],
        },
      ],
    });
  });
  it('protects the entered source while the bundle tab loads', async () => {
    const onClose = vi.fn();
    const list = vi.spyOn(bundlesApi, 'list').mockResolvedValue({ bundles: [] });
    const discover = vi
      .spyOn(bundlesApi, 'discover')
      .mockImplementation(() => new Promise(() => {}));
    render(
      <QueryClientProvider client={new QueryClient()}>
        <PluginAddDialog onClose={onClose} onPreview={vi.fn()} />
      </QueryClientProvider>,
    );
    fireEvent.change(screen.getByLabelText('plugins.source'), { target: { value: '/demo' } });
    fireEvent.click(screen.getByRole('button', { name: 'plugins.discover' }));
    fireEvent.click(await screen.findByText('bundle.add.tabBundle'));
    fireEvent.keyDown(document, { key: 'Escape' });
    expect(onClose).not.toHaveBeenCalled();
    expect(screen.getByText('config.discard.title')).toBeVisible();
    list.mockRestore();
    discover.mockRestore();
  });
  it('shows the Claude folder and release ref before preview', async () => {
    vi.mocked(pluginsApi.discover).mockResolvedValue({
      source: 'https://github.com/example/plugins.git',
      digest: 'abc',
      candidates: [
        {
          name: 'demo',
          description: '',
          version: '',
          targets: ['claude'],
          components: [],
          targetInfo: {
            claude: {
              manifest: '',
              components: [],
              gitSubdir: {
                repo: 'example/plugins',
                path: 'plugins/claude',
                ref: 'release/claude',
              },
            },
          },
        },
      ],
    });
    const preview = vi.fn().mockResolvedValue(undefined);
    render(
      <PluginAddDialog initialSource="example/plugins" onClose={() => {}} onPreview={preview} />,
    );
    fireEvent.click(screen.getByRole('button', { name: 'plugins.discover' }));
    expect(
      await screen.findByText(/example\/plugins · plugins\/claude · release\/claude/),
    ).toBeVisible();
    fireEvent.click(screen.getByRole('button', { name: 'plugins.preview' }));
    expect(preview).toHaveBeenCalledWith(
      expect.objectContaining({
        source: 'https://github.com/example/plugins.git',
        sourceRef: undefined,
        plugin: 'demo',
      }),
    );
  });
  it('offers all compatible new targets and submits Antigravity identity', async () => {
    const preview = vi.fn().mockResolvedValue(undefined);
    render(<PluginAddDialog initialSource="/demo" onClose={() => {}} onPreview={preview} />);
    fireEvent.click(screen.getByRole('button', { name: 'plugins.discover' }));
    const agy = await screen.findByRole('checkbox', { name: 'Antigravity Desktop' });
    for (const name of ['Cursor', 'Antigravity Desktop', 'Pi', 'OpenCode'])
      expect(screen.getByRole('checkbox', { name })).toBeEnabled();
    expect(screen.queryByRole('checkbox', { name: 'Gemini' })).not.toBeInTheDocument();
    fireEvent.click(agy);
    fireEvent.click(screen.getByRole('button', { name: 'plugins.preview' }));
    await waitFor(() =>
      expect(preview).toHaveBeenCalledWith(expect.objectContaining({ targets: ['antigravity'] })),
    );
  });
  it('ticks every Agent that can take the plugin from select all', async () => {
    const preview = vi.fn().mockResolvedValue(undefined);
    render(<PluginAddDialog initialSource="/demo" onClose={() => {}} onPreview={preview} />);
    fireEvent.click(screen.getByRole('button', { name: 'plugins.discover' }));
    fireEvent.click(await screen.findByRole('button', { name: 'resources.select.selectAll' }));
    fireEvent.click(screen.getByRole('button', { name: 'plugins.preview' }));
    await waitFor(() =>
      expect(preview).toHaveBeenCalledWith(
        expect.objectContaining({ targets: ['cursor', 'antigravity', 'pi', 'opencode'] }),
      ),
    );
  });
  it('keeps discovery-only formats out of the picker and sends the Git ref with the source', async () => {
    vi.mocked(pluginsApi.discover).mockResolvedValue({
      source: 'https://github.com/example/plugin.git',
      digest: 'abc',
      sourceRef: 'v1',
      commit: 'abc123',
      targetDefinitions: [
        { target: 'copilot', label: 'GitHub Copilot CLI', project: false, operations: ['add'] },
        {
          target: 'kimi',
          label: 'Kimi Code',
          project: false,
          operations: [],
          reason: 'Use native Kimi plugins',
        },
      ],
      candidates: [
        {
          name: 'demo',
          description: '',
          version: '1',
          components: [],
          targets: ['copilot', 'kimi'],
        },
      ],
    });
    const preview = vi.fn().mockResolvedValue(undefined);
    render(
      <PluginAddDialog initialSource="example/plugin" onClose={() => {}} onPreview={preview} />,
    );
    fireEvent.change(screen.getByLabelText(/plugins\.sourceRef/), { target: { value: 'v1' } });
    fireEvent.click(screen.getByRole('button', { name: 'plugins.discover' }));
    expect(await screen.findByRole('checkbox', { name: 'GitHub Copilot CLI' })).toBeEnabled();
    expect(screen.queryByRole('checkbox', { name: 'Kimi Code' })).not.toBeInTheDocument();
    expect(screen.queryByText('Use native Kimi plugins')).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /plugins\.targetsBlocked/ }));
    expect(screen.getByText('Use native Kimi plugins')).toBeInTheDocument();
    expect(pluginsApi.discover).toHaveBeenCalledWith('example/plugin', 'v1', undefined);
    fireEvent.click(screen.getByRole('checkbox', { name: 'GitHub Copilot CLI' }));
    fireEvent.click(screen.getByRole('button', { name: 'plugins.preview' }));
    await waitFor(() =>
      expect(preview).toHaveBeenCalledWith(
        expect.objectContaining({ sourceRef: 'v1', targets: ['copilot'] }),
      ),
    );
  });
  it.each([undefined, 'catalog'])(
    'opens blocked Agents on the catalog ref %s',
    async (sourceRef) => {
      render(
        <PluginAddDialog
          initialSource="https://github.com/example/plugins.git"
          initialName="demo"
          bound={{
            claude: {
              id: 'demo@market',
              source: 'https://github.com/example/plugins/tree/HEAD/plugins/claude',
              sourceRef: 'release/claude',
            },
          }}
          recorded={{ plugin: 'demo', sourceRef }}
          onClose={() => {}}
          onPreview={vi.fn()}
        />,
      );
      await waitFor(() =>
        expect(pluginsApi.discover).toHaveBeenCalledWith(
          'https://github.com/example/plugins.git',
          sourceRef,
          undefined,
        ),
      );
    },
  );
  it('shows why other Agents cannot take a plugin that is being extended', async () => {
    vi.mocked(pluginsApi.discover).mockResolvedValue({
      source: '/demo',
      digest: 'abc',
      targetDefinitions: [
        { target: 'cursor', label: 'Cursor', project: false, operations: ['add'] },
        {
          target: 'kimi',
          label: 'Kimi Code',
          project: false,
          operations: [],
          reason: 'Use native Kimi plugins',
        },
      ],
      candidates: [
        {
          name: 'demo',
          description: '',
          version: '1',
          components: [],
          targets: ['cursor', 'kimi'],
        },
      ],
    });
    render(
      <PluginAddDialog
        initialSource="/demo"
        initialName="demo"
        bound={{ cursor: { id: 'demo' } }}
        recorded={{ plugin: 'demo' }}
        onClose={() => {}}
        onPreview={vi.fn()}
      />,
    );
    expect(await screen.findByText('Use native Kimi plugins')).toBeInTheDocument();
  });
  it('sends a Herdr launcher entry with the first discovery', async () => {
    render(
      <PluginAddDialog initialSource="owner/lantern" onClose={() => {}} onPreview={vi.fn()} />,
    );
    fireEvent.change(screen.getByLabelText(/plugins\.launcherEntry/), {
      target: { value: 'bin/lantern-app' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'plugins.discover' }));
    await waitFor(() =>
      expect(pluginsApi.discover).toHaveBeenCalledWith(
        'owner/lantern',
        undefined,
        'bin/lantern-app',
      ),
    );
  });
  it('keeps an OpenCode entry out of the launcher field after going back', async () => {
    vi.mocked(pluginsApi.discover).mockResolvedValue({
      source: 'owner/tool',
      digest: 'abc',
      targetDefinitions: [
        { target: 'opencode', label: 'OpenCode', project: true, operations: ['add'] },
      ],
      candidates: [
        {
          name: 'tool',
          version: '',
          description: '',
          targets: ['opencode'],
          components: [],
          targetInfo: {
            opencode: { manifest: 'package.json', components: [], problem: 'No entry found' },
          },
        },
      ],
    });
    render(<PluginAddDialog initialSource="owner/tool" onClose={() => {}} onPreview={vi.fn()} />);
    fireEvent.click(screen.getByRole('button', { name: 'plugins.discover' }));
    fireEvent.click(await screen.findByRole('button', { name: 'plugins.entrySet' }));
    fireEvent.change(screen.getByLabelText('plugins.entry'), {
      target: { value: 'dist/index.js' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'common.back' }));
    expect(screen.getByLabelText(/plugins\.launcherEntry/)).toHaveValue('');
  });
  it('previews the linked Herdr mod with its only target and no launcher entry', async () => {
    const source = 'https://github.com/owner/repo/blob/main/gallery/mods/demo/main.js';
    vi.mocked(pluginsApi.discover).mockResolvedValue({
      source,
      digest: 'abc',
      targetDefinitions: [
        { target: 'herdr-app', label: 'Herdr app', project: false, operations: ['add'] },
      ],
      candidates: [
        {
          name: 'demo',
          version: '',
          description: '',
          targets: ['herdr-app'],
          components: ['mods'],
        },
      ],
    });
    const preview = vi.fn().mockResolvedValue(undefined);
    render(<PluginAddDialog initialSource={source} onClose={() => {}} onPreview={preview} />);
    fireEvent.click(screen.getByRole('button', { name: 'plugins.discover' }));
    const next = await screen.findByRole('button', { name: 'plugins.preview' });
    expect(preview).not.toHaveBeenCalled();
    fireEvent.click(next);
    await waitFor(() =>
      expect(preview).toHaveBeenCalledWith(
        expect.objectContaining({
          source,
          plugin: 'demo',
          targets: ['herdr-app'],
          entry: undefined,
        }),
      ),
    );
  });
  it('previews installation and display together for a mod that declares a dock', async () => {
    const source = 'https://github.com/owner/repo/tree/main/herdr/demo';
    vi.mocked(pluginsApi.discover).mockResolvedValue({
      source,
      digest: 'abc',
      targetDefinitions: [
        { target: 'herdr-app', label: 'Herdr app', project: false, operations: ['add'] },
      ],
      candidates: [
        {
          name: 'demo',
          version: '',
          description: '',
          targets: ['herdr-app'],
          components: ['mods'],
          targetInfo: {
            'herdr-app': { manifest: '', components: ['mods'], herdrDock: { place: 'right' } },
          },
        },
      ],
    });
    const preview = vi.fn().mockResolvedValue(undefined);
    render(<PluginAddDialog initialSource={source} onClose={() => {}} onPreview={preview} />);
    fireEvent.click(screen.getByRole('button', { name: 'plugins.discover' }));
    expect(await screen.findByRole('checkbox', { name: 'plugins.herdrDockAttach' })).toBeChecked();
    expect(preview).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole('button', { name: 'plugins.preview' }));
    await waitFor(() =>
      expect(preview).toHaveBeenCalledWith(
        expect.objectContaining({
          source,
          plugin: 'demo',
          targets: ['herdr-app'],
          herdrAuto: true,
        }),
      ),
    );
  });
  it('reviews selected Herdr mods together without installing unselected mods or layouts', async () => {
    const source = 'https://github.com/owner/repo/tree/main';
    vi.mocked(pluginsApi.discover).mockResolvedValue({
      source,
      sourceRef: 'main',
      digest: 'abc',
      targetDefinitions: [
        { target: 'herdr-app', label: 'Herdr app', project: false, operations: ['add'] },
      ],
      candidates: ['one', 'two', 'three'].map((name) => ({
        name,
        version: '',
        description: '',
        targets: ['herdr-app'],
        components: ['mods'],
      })),
    });
    const preview = vi.fn().mockResolvedValue(undefined);
    render(<PluginAddDialog initialSource={source} onClose={() => {}} onPreview={preview} />);
    fireEvent.click(screen.getByRole('button', { name: 'plugins.discover' }));
    const next = await screen.findByRole('button', { name: 'plugins.preview' });
    expect(next).toBeDisabled();
    fireEvent.click(screen.getByRole('button', { name: 'resources.select.selectAll' }));
    expect(screen.getByRole('checkbox', { name: 'three' })).toBeChecked();
    fireEvent.click(screen.getByRole('checkbox', { name: 'three' }));
    expect(preview).not.toHaveBeenCalled();
    fireEvent.click(next);
    await waitFor(() =>
      expect(preview).toHaveBeenCalledExactlyOnceWith({
        action: 'add',
        source,
        sourceRef: 'main',
        plugins: ['one', 'two'],
        targets: ['herdr-app'],
      }),
    );
  });
  const piDefinitions = [
    { target: 'pi', label: 'Pi', project: true, operations: ['add'], npm: true },
    { target: 'pi-work', label: 'pi-work', project: false, operations: ['add'], npm: true },
    { target: 'opencode', label: 'OpenCode', project: true, operations: ['add'] },
  ];
  it('adds an npm package to Pi targets without discovering it, after saying Pi runs its install scripts', async () => {
    const preview = vi.fn().mockResolvedValue(undefined);
    render(
      <PluginAddDialog
        initialSource="npm:@team/tools"
        definitions={piDefinitions}
        onClose={() => {}}
        onPreview={preview}
      />,
    );
    fireEvent.click(screen.getByRole('button', { name: 'plugins.npmContinue' }));
    expect(screen.queryByText('plugins.npmNotice')).not.toBeInTheDocument();
    expect(screen.getByLabelText('resources.col.name')).toHaveAttribute('placeholder', 'tools');
    expect(screen.queryByRole('checkbox', { name: 'OpenCode' })).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole('checkbox', { name: 'Pi' }));
    expect(screen.getByText('plugins.npmNotice')).toBeInTheDocument();
    expect(screen.queryByText('plugins.npmOmpNotice')).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'plugins.preview' }));
    await waitFor(() =>
      expect(preview).toHaveBeenCalledWith({
        action: 'add',
        source: 'npm:@team/tools',
        name: undefined,
        targets: ['pi'],
      }),
    );
    expect(pluginsApi.discover).not.toHaveBeenCalled();
  });
  it("says Oh My Pi installs Skillshare's copy only when an Oh My Pi account is ticked", () => {
    render(
      <PluginAddDialog
        initialSource="npm:tools"
        definitions={[
          ...piDefinitions,
          {
            target: 'omp-work',
            label: 'omp-work',
            project: false,
            operations: ['add'],
            npm: true,
            agent: 'omp',
          },
        ]}
        onClose={() => {}}
        onPreview={vi.fn()}
      />,
    );
    fireEvent.click(screen.getByRole('button', { name: 'plugins.npmContinue' }));
    fireEvent.click(screen.getByRole('checkbox', { name: 'omp-work' }));
    expect(screen.getByText('plugins.npmOmpNotice')).toBeInTheDocument();
    expect(screen.queryByText('plugins.npmNotice')).not.toBeInTheDocument();
  });
  it('keeps the npm source of a pasted pi install command', () => {
    render(<PluginAddDialog definitions={piDefinitions} onClose={() => {}} onPreview={vi.fn()} />);
    fireEvent.change(screen.getByLabelText('plugins.source'), {
      target: { value: 'pi install npm:pi-cc-extensions' },
    });
    expect(screen.getByLabelText('plugins.source')).toHaveValue('npm:pi-cc-extensions');
  });
  it('reads the npm package of a pi.dev page', () => {
    render(<PluginAddDialog definitions={piDefinitions} onClose={() => {}} onPreview={vi.fn()} />);
    fireEvent.change(screen.getByLabelText('plugins.source'), {
      target: { value: 'https://pi.dev/packages/@vanillagreen/pi-tool-renderer' },
    });
    expect(screen.getByLabelText('plugins.source')).toHaveValue(
      'npm:@vanillagreen/pi-tool-renderer',
    );
  });
  it('leaves a pi.dev address it cannot decode as it was typed', () => {
    render(<PluginAddDialog definitions={piDefinitions} onClose={() => {}} onPreview={vi.fn()} />);
    fireEvent.change(screen.getByLabelText('plugins.source'), {
      target: { value: 'https://pi.dev/packages/%E0x' },
    });
    expect(screen.getByLabelText('plugins.source')).toHaveValue('https://pi.dev/packages/%E0x');
  });
});
