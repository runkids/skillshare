import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  type PluginBinding,
  bindingStatus,
  nativeShareTarget,
  bindingVersion,
  manageableTargets,
  ompNpmSource,
  ompTarget,
  piShareCommand,
  pluginShareCommand,
  pluginsApi,
  shareAgent,
  syncAction,
} from './plugins';

afterEach(() => vi.unstubAllGlobals());

describe('pluginsApi.list', () => {
  it('reads a null installed list as empty', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValueOnce(
        Response.json({
          packages: {},
          hosts: [
            {
              target: 'opencode',
              version: '1.18.32',
              status: 'blocked',
              error: 'both opencode.json and opencode.jsonc exist',
              installed: null,
            },
          ],
        }),
      ),
    );
    const inv = await pluginsApi.list();
    expect(inv.hosts[0].installed).toEqual([]);
  });
});

describe('pluginShareCommand', () => {
  it('shares a bare-version policy without pinning the applied release', () => {
    const binding = {
      source: 'https://github.com/example/demo',
      track: 'release' as const,
      tagPrefix: '',
      releaseTag: '1.2.3',
    };
    expect(pluginShareCommand('demo', binding)).toBe(
      "skillshare plugin add https://github.com/example/demo --track release --tag-prefix '' -g",
    );
  });
  it('adds the plugin from its source with what picked it there', () => {
    expect(
      pluginShareCommand('mine', {
        source: 'https://github.com/owner/market.git',
        plugin: 'demo',
        sourceRef: 'v1.2',
      }),
    ).toBe(
      'skillshare plugin add https://github.com/owner/market.git --plugin demo --name mine --source-ref v1.2 -g',
    );
  });
  it('quotes values the shell would split', () => {
    expect(pluginShareCommand('demo', { source: 'https://example.com/a b.git' })).toBe(
      "skillshare plugin add 'https://example.com/a b.git' -g",
    );
  });
  it('offers nothing for a local directory', () => {
    expect(pluginShareCommand('demo', { source: '/Users/me/plugins/demo' })).toBe('');
  });
});

describe('ompTarget', () => {
  const definitions = [
    {
      target: 'omp-work',
      label: 'omp-work',
      project: false,
      operations: [],
      npm: true,
      agent: 'omp',
    },
    { target: 'pi-work', label: 'pi-work', project: false, operations: [], npm: true, agent: 'pi' },
  ];
  it('knows Oh My Pi and its accounts by their Agent', () => {
    expect(['omp', 'omp-work', 'pi-work', 'pi'].map((t) => ompTarget(definitions, t))).toEqual([
      true,
      true,
      false,
      false,
    ]);
  });
  it('shares a package to Oh My Pi only when Oh My Pi alone has it', () => {
    expect([['omp-work'], ['omp', 'pi'], []].map((t) => shareAgent(definitions, t))).toEqual([
      'omp',
      'pi',
      'pi',
    ]);
  });
  it('keeps the reviewed npm version for an Oh My Pi account', () => {
    const inventory = {
      targetDefinitions: definitions,
      hosts: [{ target: 'omp-work', installed: [{ id: 'tool@skillshare-1', version: '9.9.9' }] }],
    } as unknown as Parameters<typeof bindingVersion>[0];
    expect(
      bindingVersion(inventory, 'omp-work', {
        id: 'tool@skillshare-1',
        version: '1.0.0',
        source: 'npm:tool',
      }),
    ).toBe('1.0.0');
  });
});
describe('ompNpmSource', () => {
  it('takes a bare name or an exact version', () => {
    expect(
      ['npm:tool', 'npm:@acme/tool', 'npm:@acme/tool@1.2.0', 'npm:tool@v2.0.0-rc.1'].map(
        ompNpmSource,
      ),
    ).toEqual([true, true, true, true]);
  });
  it('refuses a range or tag, which can change after review', () => {
    expect(
      ['npm:tool@^1.2.0', 'npm:@acme/tool@next', 'npm:tool@1.x', 'npm:tool@1.2.0+build'].map(
        ompNpmSource,
      ),
    ).toEqual([false, false, false, false]);
  });
});
describe('piShareCommand', () => {
  it('names the built-in Pi target when nobody is asked', () => {
    expect(piShareCommand('pi-subagents', 'npm:pi-subagents', false)).toBe(
      'skillshare plugin add npm:pi-subagents --target pi -g',
    );
  });
  it('names Oh My Pi for a package only Oh My Pi has', () => {
    expect(piShareCommand('omp-tool', 'npm:omp-tool', false, 'omp')).toBe(
      'skillshare plugin add npm:omp-tool --target omp -g',
    );
  });
  it('leaves the target to the prompt when asking', () => {
    expect(piShareCommand('tools', 'npm:@acme/tools@1.2.0', true)).toBe(
      'skillshare plugin add npm:@acme/tools@1.2.0 -g',
    );
  });
  it('keeps a name the package would not get by itself', () => {
    expect(piShareCommand('mine', 'npm:@acme/tools', false)).toBe(
      'skillshare plugin add npm:@acme/tools --name mine --target pi -g',
    );
  });
  it('offers nothing for a package that is not from npm', () => {
    expect(piShareCommand('demo', '/Users/me/pkgs/demo', false)).toBe('');
  });
});

describe('syncAction', () => {
  const host = (managedMarketplaces?: string[]) => ({
    target: 'claude' as const,
    version: '1',
    status: 'ready',
    installed: [],
    managedMarketplaces,
  });
  const excluded = {
    id: 'demo@skillshare-demo-0123',
    source: 'https://example.com/demo',
    sync: false,
  };
  it('still has work for an excluded plugin whose Skillshare marketplace is left', () => {
    expect(syncAction(excluded, host(['skillshare-demo-0123']))).toBe('uninstall');
  });
  it("leaves an excluded plugin alone when its marketplace is gone or not Skillshare's", () => {
    expect(syncAction(excluded, host([]))).toBe('');
  });
  it("never claims an imported plugin's marketplace", () => {
    expect(syncAction({ id: 'demo@team', sync: false }, host(['team']))).toBe('');
  });
});

describe('host-local bindings', () => {
  const host = { target: 'omp', version: '1', status: 'ready', installed: [] };
  it('keeps an unbound import visible without proposing an install', () => {
    const binding = { id: '', imported: true };
    expect(syncAction(binding, host)).toBe('');
    expect(bindingStatus(binding, host)).toBe('plugins.importRequired');
    expect(bindingStatus(binding)).toBe('plugins.importRequired');
  });
  it('lets sync install a declared native ID, or record one already installed', () => {
    const binding = { id: '', imported: true, native: 'demo@market' };
    expect(syncAction(binding, host)).toBe('install');
    expect(
      syncAction(binding, {
        ...host,
        installed: [{ id: 'demo@market', enabled: true }],
      }),
    ).toBe('import');
    expect(syncAction({ ...binding, sync: false }, host)).toBe('');
    expect(syncAction(binding)).toBe('');
  });
  it('says a declared native ID needs installing, not importing', () => {
    expect(bindingStatus({ id: '', imported: true, native: 'demo@market' })).toBe(
      'plugins.nativeRequired',
    );
  });
  it('shares native IDs only for Claude and Codex, accounts included', () => {
    const defs = [
      { target: 'work', label: 'Work', project: false, operations: [], agent: 'claude' },
      { target: 'pi', label: 'Pi', project: true, operations: [] },
    ];
    expect(nativeShareTarget(defs, 'work')).toBe(true);
    expect(nativeShareTarget(defs, 'codex')).toBe(true);
    expect(nativeShareTarget(defs, 'pi')).toBe(false);
  });
  it('shows cleanup even if the shared target was removed', () => {
    const binding = { id: 'demo@old', cleanup: true };
    expect(syncAction(binding, host)).toBe('remove');
    expect(bindingStatus(binding, host)).toBe('plugins.cleanup');
  });
  it('does not propose commands through a changed native account', () => {
    const binding = { id: 'demo@old', cleanup: true, contextChanged: true };
    expect(syncAction(binding, host)).toBe('');
    expect(bindingStatus(binding, host)).toBe('plugins.accountChanged');
  });
  it('shows a retained local import when the shared recipe has changed', () => {
    const binding = { id: 'demo@local', imported: true, importRetained: true };
    const installed = { ...host, installed: [{ id: binding.id, enabled: true }] };
    expect(bindingStatus(binding)).toBe('plugins.importRetained');
    expect(bindingStatus(binding, installed)).toBe('plugins.importRetained');
    expect(bindingStatus({ ...binding, importRetained: false }, installed)).toBe('');
    expect(bindingStatus({ ...binding, cleanup: true }, installed)).toBe('plugins.cleanup');
  });
});

describe('shared ref reconciliation', () => {
  const binding: PluginBinding = { id: '/local/old', source: 'owner/repo', refChanged: true };
  const ready = {
    target: 'pi',
    version: '1',
    status: 'ready',
    installed: [{ id: binding.id, enabled: true }],
  };
  it.each([
    [{}, ready, 'update'],
    [{}, { ...ready, installed: [] }, 'install'],
    [{ sync: false }, ready, 'uninstall'],
    [{ sync: false }, { ...ready, installed: [] }, ''],
    [{ cleanup: true }, ready, 'remove'],
    [{ contextChanged: true }, ready, ''],
    [{ imported: true, id: '' }, ready, ''],
    [{ pending: 'remove' }, ready, 'update'],
    [{}, undefined, ''],
    [{}, { ...ready, status: 'missing', installed: [] }, 'install'],
    [{}, { ...ready, error: 'unavailable' }, ''],
  ] as [Partial<PluginBinding>, typeof ready | undefined, string][])(
    'keeps reconciliation precedence: %o / %o',
    (changes, host, action) => {
      expect(syncAction({ ...binding, ...changes }, host)).toBe(action);
    },
  );
});

describe('bindingVersion', () => {
  const inventory = {
    targetDefinitions: [],
    hosts: [{ target: 'codex', installed: [{ id: 'demo@market', version: '0.4.1' }] }],
  } as unknown as Parameters<typeof bindingVersion>[0];

  it('reads an imported plugin from the Agent, which updates it on its own', () => {
    expect(
      bindingVersion(inventory, 'codex', { id: 'demo@market', version: '0.3.0', imported: true }),
    ).toBe('0.4.1');
  });

  it('keeps the version reviewed from a source', () => {
    expect(
      bindingVersion(inventory, 'codex', {
        id: 'demo@market',
        version: '0.3.0',
        source: 'acme/demo',
      }),
    ).toBe('0.3.0');
  });
});

describe('manageableTargets', () => {
  const inventory = (source: string, sync?: boolean) => ({
    packages: {
      demo: {
        source,
        bindings: {
          claude: { id: 'demo@skillshare-demo-1', source },
          codex: { id: 'demo@team', imported: true, sync },
        },
      },
    },
    hosts: [],
  });

  it('offers an import of a plugin that has a source', () => {
    expect(manageableTargets(inventory('https://github.com/acme/demo'), 'demo')).toEqual(['codex']);
  });

  it('leaves an npm package to npm', () => {
    expect(manageableTargets(inventory('npm:demo'), 'demo')).toEqual([]);
  });

  it('leaves out an import that sync skips, which the next sync would remove', () => {
    expect(manageableTargets(inventory('https://github.com/acme/demo', false), 'demo')).toEqual([]);
  });
});
