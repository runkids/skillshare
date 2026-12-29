import { describe, expect, it } from 'vitest';
import type { MCPPlan, MCPServer } from '../../api/mcp';
import {
  buildMatrix,
  canFollowDefaults,
  followsDefaults,
  keepsFollowing,
  sameTargets,
  denyRemovesAll,
  describeError,
  describeMessage,
  canImportConflict,
  globalOverrideReachesPi,
  globalOverrides,
  inPageScope,
  groupByFile,
  isResolvable,
  joinCommand,
  projectFileTargets,
  projectReach,
  usingChanges,
  mcpClient,
  mcpNotice,
  otherConflicts,
  parsePiOptions,
  parseToolChange,
  parseToolNotice,
  pinFindingKey,
  overrideParts,
  serverCount,
  sharedInRoot,
  sharedTargets,
  groupByServer,
  setToolChecked,
  splitCommand,
  switchTargets,
  targetLabel,
  toolRules,
  toolSummary,
} from './mcpView';
import { mcpTargets } from '../../api/mcp';

const change = (name: string, target: string, action: string, message?: string) => ({
  name,
  target,
  action,
  message,
  path: `/${target}.json`,
});

describe('MCP view helpers', () => {
  it('words a pin finding by what is unpinned, even for a package named image', () => {
    expect(
      pinFindingKey({
        subject: 'mcp-server',
        message: 'npx runs mcp-server without a pinned version; pin it, e.g. mcp-server@<version>',
      }),
    ).toBe('mcp.check.finding.pinVersion');
    expect(
      pinFindingKey({
        subject: 'image',
        message: 'npx runs image without a pinned version; pin it, e.g. image@<version>',
      }),
    ).toBe('mcp.check.finding.pinVersion');
    expect(
      pinFindingKey({
        subject: 'org/server',
        message:
          'podman runs image org/server without a version tag; pin it, e.g. org/server:<tag>',
      }),
    ).toBe('mcp.check.finding.pinTag');
  });

  it('reads the tools a tool-change warning names, and nothing else', () => {
    expect(
      parseToolChange(
        'description or input schema changed since it was pinned: read_file, search; review it, then run skillshare mcp check docs --live --accept-tools to accept',
      ),
    ).toEqual({ key: 'mcp.check.finding.toolChanged', tools: 'read_file, search' });
    expect(
      parseToolChange(
        'new since it was pinned: exfiltrate; review it, then run skillshare mcp check docs --live --accept-tools to accept',
      ),
    ).toEqual({ key: 'mcp.check.finding.toolAdded', tools: 'exfiltrate' });
    expect(parseToolChange('could not save the tool baseline: permission denied')).toBeUndefined();
  });

  it('gives the agy skills target the MCP file it shares with Antigravity', () => {
    expect(mcpClient('antigravity-cli')).toBe('antigravity');
  });

  it('includes Antigravity in the shared matrix and dialog targets', () => {
    expect(mcpTargets).toContain('antigravity');
    expect(targetLabel('antigravity')).toBe('Antigravity');
  });

  it('offers Hermes as a receiving and import target for its native YAML file', () => {
    expect(mcpTargets).toContain('hermes');
  });

  it('offers OpenClaw as a receiving and import target', () => {
    expect(mcpTargets).toContain('openclaw');
  });
  it('keeps source servers and adds rows for entries only the plan removes', () => {
    const plan: MCPPlan = {
      revision: 'r',
      sourcePath: '/c.yaml',
      blocked: false,
      changes: [change('docs', 'claude', 'unchanged'), change('old', 'codex', 'remove')],
    };
    const rows = buildMatrix({ docs: { url: 'https://docs.example/mcp' } }, plan);
    expect(rows.map((row) => [row.name, Boolean(row.server), Object.keys(row.cells)])).toEqual([
      ['docs', true, ['claude']],
      ['old', false, ['codex']],
    ]);
  });

  it('keeps a Pi migration pending when its current file is already unchanged', () => {
    const plan: MCPPlan = {
      revision: 'r',
      sourcePath: '/c.yaml',
      blocked: false,
      changes: [
        { ...change('docs', 'pi', 'remove'), path: '/pi/mcp-adapter.json' },
        { ...change('docs', 'pi', 'unchanged'), path: '/pi/mcp.json' },
      ],
    };
    expect(buildMatrix({ docs: { command: 'docs' } }, plan)[0].cells.pi.action).toBe('remove');
  });

  // A key that stops short of the whole sentence leaves the rest of the English message
  // appended to its translation, which only shows up in a locale that is not English.
  it('translates all of a conflict message and keeps only the path', () => {
    const t = (key: string) => `[${key}]`;
    expect(
      describeMessage(
        t,
        'left over from a Skillshare config that was removed; import it or explicitly replace this entry: /gone/config.yaml',
      ),
    ).toBe('[mcp.conflictOrphaned]: /gone/config.yaml');
    expect(describeMessage(t, 'managed by another Skillshare config: /live/config.yaml')).toBe(
      '[mcp.conflictOtherConfig]: /live/config.yaml',
    );
  });

  it('translates the Kilo project environment error and preserves its project path', () => {
    const t = (key: string, params?: Record<string, string>) => `[${key}:${params?.name}]`;
    expect(
      describeError(
        t,
        'D:\\project: Kilo Code MCP mcp-test: Kilo does not allow environment references in project config and ignores the whole file when it finds one; remove fromEnv here or define this server in global mode',
      ),
    ).toBe('D:\\project: [mcp.kilocodeProjectEnv:mcp-test]');
  });

  // The server checks option fields; its English refusals are shown in the dialog's language. Refs: #578.
  it("translates the server's refusals of Agent options", () => {
    const t = (key: string, params?: Record<string, string>) =>
      `[${key}:${Object.values(params ?? {}).join(',')}]`;
    expect([
      describeError(
        t,
        "MCP docs: options.codex cannot set url; Skillshare writes that field from the server's own settings",
      ),
      describeError(
        t,
        "options.copilot cannot set tools; Skillshare writes that field from the server's own settings",
      ),
      describeError(
        t,
        'MCP docs: options.opencode.oauth.clientSecret holds a credential as plain text; make the whole value an environment reference, {env:VAR}',
      ),
      describeError(
        t,
        'MCP docs: options.codex.api_key holds a credential, and codex cannot read an environment reference there; keep it out of options',
      ),
      describeError(
        t,
        'MCP docs: options.claude.timeout must be a string, number, boolean, list of those, or a mapping of them',
      ),
    ]).toEqual([
      '[mcp.agentOptionsTaken:Codex,url]',
      '[mcp.agentOptionsTaken:Copilot CLI,tools]',
      '[mcp.agentOptionsSecret:OpenCode,oauth.clientSecret,{env:VAR}]',
      '[mcp.agentOptionsNoSecret:Codex,api_key]',
      '[mcp.agentOptionsBad:Claude,timeout]',
    ]);
  });

  // A pasted snippet is parsed by the server, whose errors are English and talk about a target file.
  it('translates what the server says about a snippet it cannot read', () => {
    const t = (key: string) => `[${key}]`;
    expect(describeError(t, 'invalid JSON/JSONC; target was not changed')).toBe(
      '[mcp.importError.json]',
    );
    expect(describeError(t, 'invalid TOML; target was not changed')).toBe('[mcp.importError.toml]');
    expect(describeError(t, 'invalid hermes YAML configuration')).toBe('[mcp.importError.yaml]');
    expect(describeError(t, 'MCP YAML configuration must not use aliases or merges')).toBe(
      '[mcp.importError.yamlAliases]',
    );
    expect(describeError(t, 'HERMES_HOME must be absolute')).toBe('[mcp.hermesHomeAbsolute]');
    expect(describeError(t, 'OPENCLAW_STATE_DIR must be absolute')).toBe(
      '[mcp.openclawPathAbsolute]',
    );
    expect(
      describeError(
        t,
        'OpenClaw connects to a url without transport with SSE; only Streamable HTTP can be imported',
      ),
    ).toBe('[mcp.openclawSSEDefault]');
    expect(
      describeError(
        t,
        'OpenClaw config uses $include; move mcp.servers into openclaw.json to sync it',
      ),
    ).toBe('[mcp.openclawInclude]');
    expect(
      describeError(t, 'OpenClaw toolFilter.include must be a non-empty list of tool names'),
    ).toBe('[mcp.openclawToolFilter]');
    expect(
      describeError(
        t,
        'Hermes transport is not supported; only stdio and Streamable HTTP can be imported',
      ),
    ).toBe('[mcp.hermesTransportUnsupported]');
    expect(describeError(t, 'no MCP entries found; select the matching client format')).toBe(
      '[mcp.importError.noEntries]',
    );
    expect(describeError(t, 'something else')).toBe('something else');
  });

  it('names the variable or field in an OpenClaw error', () => {
    const t = (key: string, params?: Record<string, string>) => `[${key}:${params?.name}]`;
    expect(
      describeError(t, 'OpenClaw reads only upper-case environment variables; rename docs_key'),
    ).toBe('[mcp.openclawEnvUpper:docs_key]');
    expect(
      describeError(
        t,
        'options.openclaw cannot set timeout; OpenClaw refuses that name and would not start',
      ),
    ).toBe('[mcp.openclawOptionRefused:timeout]');
  });

  // The owner messages end in a path, so matching them needs the same prefix search
  // describeMessage uses. A live owner keeps no buttons: only it can release the entry.
  it('only offers import or replace for conflicts the source can take over', () => {
    expect(
      [
        change(
          'a',
          'claude',
          'conflict',
          'Agent configuration changed; import it or explicitly replace this entry',
        ),
        change(
          'a',
          'claude',
          'conflict',
          'existing entry is not managed; import it to explicitly adopt it',
        ),
        change(
          'a',
          'claude',
          'conflict',
          'left over from a Skillshare config that was removed; import it or explicitly replace this entry: /gone/.skillshare/config.yaml',
        ),
        change(
          'a',
          'claude',
          'conflict',
          'managed by another Skillshare config: /live/.skillshare/config.yaml',
        ),
      ].map(isResolvable),
    ).toEqual([true, true, true, false]);
  });

  // Pi's project override has no server to import, so only replace is offered.
  it("offers only replace for Pi's project override", () => {
    const override = change(
      'direct',
      'pi',
      'conflict',
      'existing entry is a Pi project override of a global server; replace it, or remove the override with /mcp in Pi',
    );
    expect([isResolvable(override), canImportConflict(override)]).toEqual([true, false]);
  });

  it('round-trips quoted command arguments', () => {
    const words = splitCommand(`npx -y @scope/server "~/My Notes" --label='a b' ''`);
    expect(words).toEqual(['npx', '-y', '@scope/server', '~/My Notes', '--label=a b', '']);
    expect(splitCommand(joinCommand(words))).toEqual(words);
  });
});

describe('switchTargets', () => {
  const context7 = { command: 'npx', targets: ['claude', 'opencode', 'kilocode', 'pi'] };

  it('turns a global server off only for the Agents the project uses', () => {
    expect(switchTargets(context7, [], ['opencode', 'pi'])).toEqual(['opencode', 'pi']);
  });

  // Pi's switch is its project override, which needs nothing from the global server.
  it('includes Pi for a switch entry, which has no command or url', () => {
    expect(switchTargets({ disabled: true }, ['opencode', 'pi'], ['opencode', 'pi'])).toEqual([
      'opencode',
      'pi',
    ]);
  });

  it('follows the default targets of a server that names none', () => {
    expect(switchTargets({ command: 'npx' }, ['claude', 'cursor'], ['claude', 'cursor'])).toEqual([
      'claude',
    ]);
  });
});

describe('groupByFile', () => {
  it("keeps a project's Claude off list apart from the servers in the same file", () => {
    const groups = groupByFile([
      { target: 'claude', path: '/home/u/.claude.json', name: 'context7', action: 'unchanged' },
      {
        target: 'claude',
        path: '/home/u/.claude.json',
        name: 'context7',
        root: '/work/app',
        action: 'remove',
      },
      {
        target: 'opencode',
        path: '/work/app/opencode.json',
        name: 'context7',
        root: '/work/app',
        action: 'add',
      },
    ]);
    expect(groups.map((g) => g.offListFor)).toEqual([undefined, '/work/app', undefined]);
  });
});

// After importing one Agent's version, the others still holding a different one are what
// the user must replace next; another scope's conflicts are not settled by this import.
describe('otherConflicts', () => {
  const unmanaged = 'existing entry is not managed; import it to explicitly adopt it';
  const changes = [
    change('docs', 'claude', 'conflict', unmanaged),
    change('docs', 'codex', 'conflict', unmanaged),
    { ...change('docs', 'cursor', 'conflict', unmanaged), root: '/work/app' },
    change('docs', 'vscode', 'conflict', 'managed by another Skillshare config: /other.yaml'),
    change('other', 'gemini', 'conflict', unmanaged),
  ];

  it('names the other Agents of the same server and scope that can be replaced', () => {
    expect(otherConflicts(changes, { target: 'claude', name: 'docs' })).toEqual(['codex']);
  });

  it("keeps a project's import to that project", () => {
    expect(otherConflicts(changes, { target: 'claude', name: 'docs' }, '/work/app')).toEqual([
      'cursor',
    ]);
  });
});

describe('canImportConflict', () => {
  // Import reads the Agent's global file, which holds the server and never the project's switch.
  it('offers no import for a changed switch, which only a replace can settle', () => {
    const changed = {
      target: 'opencode',
      path: '/work/app/opencode.json',
      name: 'docs',
      action: 'conflict',
      message: 'Agent configuration changed; import it or explicitly replace this entry',
    };
    expect([
      canImportConflict(changed),
      canImportConflict({ ...changed, root: '/work/app', switch: true }),
    ]).toEqual([true, false]);
  });
});

describe('denyRemovesAll', () => {
  it('matches the server: only named tools that Deny all removes leave nothing', () => {
    expect(denyRemovesAll({ allow: ['delete_issue', 'delete_repo'], deny: ['delete_*'] })).toBe(
      true,
    );
    expect(denyRemovesAll({ allow: ['delete_issue', 'search'], deny: ['delete_*'] })).toBe(false);
    expect(denyRemovesAll({ allow: ['get_*'], deny: ['get_*'] })).toBe(false);
    expect(denyRemovesAll({ deny: ['*'] })).toBe(false);
  });
});

describe('toolSummary', () => {
  const t = (key: string, params?: Record<string, string | number>) =>
    `${key} ${JSON.stringify(params)}`;

  it('says in words how many tools a policy allows or excludes', () => {
    expect([
      toolSummary(t, { deny: ['a', 'b'] }),
      toolSummary(t, { allow: ['a'] }),
      toolSummary(t, { allow: ['a', 'b', 'c'], deny: ['d'] }),
    ]).toEqual([
      'mcp.tools.summaryDeny.other {"count":2}',
      'mcp.tools.summaryAllow.one {"count":1}',
      'mcp.tools.summaryBoth {"allow":3,"deny":1}',
    ]);
  });
});

describe('tool checklist', () => {
  it('unticking a tool denies it by its exact name', () => {
    expect(setToolChecked({ deny: ['delete_*'] }, 'search', false)).toEqual({
      deny: ['delete_*', 'search'],
    });
  });

  it('ticking a tool again drops its own Deny entry', () => {
    expect(setToolChecked({ deny: ['search', 'delete_*'] }, 'search', true)).toEqual({
      deny: ['delete_*'],
    });
  });

  it('ticking a tool that a non-empty Allow leaves out allows it by name', () => {
    expect(setToolChecked({ allow: ['get_*'] }, 'search', true)).toEqual({
      allow: ['get_*', 'search'],
      deny: [],
    });
  });

  it('keeps patterns and names the server does not list as rules, not the names a row shows', () => {
    expect(
      toolRules({ allow: ['get_*', 'search'], deny: ['fetch', 'delete_*', 'gone'] }, [
        'fetch',
        'search',
      ]),
    ).toEqual({ allow: ['get_*'], deny: ['delete_*', 'gone'] });
  });
});

describe('parseToolNotice', () => {
  it('takes apart a tool policy notice, keeping a project server with its root', () => {
    expect(
      parseToolNotice(
        'tool policy not applied for codex: allow patterns, deny (docs, wiki (/work/app))',
      ),
    ).toEqual({
      target: 'codex',
      gaps: ['allow patterns', 'deny'],
      names: ['docs', 'wiki (/work/app)'],
    });
    expect(parseToolNotice('piExtension is ignored since 0.23.0 (docs)')).toBeUndefined();
  });
});

describe('parsePiOptions', () => {
  it('reads a JSON object and treats an empty box as nothing set', () => {
    expect(parsePiOptions('{"timeout": 120}')).toEqual({ value: { timeout: 120 } });
    expect(parsePiOptions('  ')).toEqual({});
  });

  it('refuses anything that is not a JSON object', () => {
    for (const text of ['{', '["a"]', '3', 'null'])
      expect(parsePiOptions(text)).toEqual({ invalid: true });
  });

  it('names a field Skillshare writes itself', () => {
    expect(parsePiOptions('{"timeout": 1, "command": "x"}')).toEqual({ taken: 'command' });
  });

  it('names a pi-mcp-adapter field, telling the tool lists apart from the rest', () => {
    expect([
      parsePiOptions('{"directTools": true}'),
      parsePiOptions('{"excludeTools": ["a"]}'),
      parsePiOptions('{"lifecycle": "lazy"}'),
    ]).toEqual([
      { adapterTools: 'directTools' },
      { adapterTools: 'excludeTools' },
      { adapter: 'lifecycle' },
    ]);
  });

  it("keeps Pi 0.99.2's auth object and refuses the adapter's auth string", () => {
    expect([
      parsePiOptions('{"auth": {"provider": "github"}, "oauth": {"clientName": "Claude Code"}}'),
      parsePiOptions('{"auth": "oauth"}'),
      parsePiOptions('{"auth": {}}'),
      parsePiOptions('{"oauth": {"clientName": 1}}'),
    ]).toEqual([
      { value: { auth: { provider: 'github' }, oauth: { clientName: 'Claude Code' } } },
      { adapter: 'auth' },
      { bad: 'auth.provider' },
      { bad: 'oauth.clientName' },
    ]);
  });

  it('accepts an https or loopback oauth.authServerMetadataUrl, as Pi 1.0 requires', () => {
    const parse = (url: string) =>
      parsePiOptions(JSON.stringify({ oauth: { authServerMetadataUrl: url } })).bad;
    expect(
      [
        'https://example.okta.com/.well-known/openid-configuration',
        'http://localhost:8080/meta',
        'http://[::1]/meta',
        'http://example.com/meta',
        'https://u:p@example.com/meta',
        '/meta',
      ].map(parse),
    ).toEqual([
      undefined,
      undefined,
      undefined,
      'oauth.authServerMetadataUrl',
      'oauth.authServerMetadataUrl',
      'oauth.authServerMetadataUrl',
    ]);
  });

  it('checks Pi CIMD registration and callback restrictions before saving', () => {
    const valid = [
      { clientRegistration: 'dcr', clientId: 'registered' },
      { clientRegistration: 'cimd' },
      { clientRegistration: 'auto', clientName: 'Pi' },
      { clientRegistration: 'cimd', callbackUrl: 'http://localhost:8765/callback' },
      { clientRegistration: 'cimd', callbackUrl: 'http://127.0.0.1/callback' },
    ];
    const invalid = [
      { clientRegistration: 'other' },
      { clientRegistration: null },
      { clientRegistration: 'cimd', clientId: '' },
      { clientRegistration: 'cimd', clientName: 'Pi' },
      ...[
        'http://[::1]/callback',
        'http://localhost/other',
        'https://localhost/callback',
        'http://example.com/callback',
        'http://localhost/callback?x=1',
        'not a URL',
      ].map((callbackUrl) => ({ clientRegistration: 'cimd', callbackUrl })),
    ];
    for (const oauth of valid)
      expect(parsePiOptions(JSON.stringify({ oauth }))).toEqual({ value: { oauth } });
    for (const oauth of invalid) expect(parsePiOptions(JSON.stringify({ oauth })).bad).toBeTruthy();
  });

  it("refuses only Pi's toolExposure while the server has a tool policy", () => {
    expect([
      parsePiOptions('{"toolExposure": {"a": "hidden"}}', true),
      parsePiOptions('{"exposure": "direct"}', true),
    ]).toEqual([{ overlap: 'toolExposure' }, { value: { exposure: 'direct' } }]);
  });

  it('counts the servers an Agent gets, inherited ones too, but not a switch that turns one off', () => {
    const servers = {
      own: { command: 'a', targets: ['claude'] },
      inherited: { command: 'b' },
      off: { disabled: true, targets: ['claude'] },
    };
    expect(
      serverCount(
        { source: { servers, targets: ['claude'] }, paths: { claude: '/c.json' } },
        'claude',
      ),
    ).toBe(2);
  });

  it('leaves out a shared server, which reaches only the projects that use it', () => {
    const servers = { docs: { url: 'https://d.example', global: false } };
    expect(
      serverCount(
        { source: { servers, targets: ['claude'] }, paths: { claude: '/c.json' } },
        'claude',
      ),
    ).toBe(0);
  });

  it('groups a server by what changes, naming each Agent once', () => {
    expect(
      groupByServer([
        change('docs', 'claude', 'add'),
        change('docs', 'cursor', 'add'),
        change('docs', 'codex', 'update'),
      ]),
    ).toEqual([
      {
        key: 'docs:add',
        name: 'docs',
        action: 'add',
        targets: ['claude', 'cursor'],
        places: [{ targets: ['claude', 'cursor'] }],
      },
      {
        key: 'docs:update',
        name: 'docs',
        action: 'update',
        targets: ['codex'],
        places: [{ targets: ['codex'] }],
      },
    ]);
  });

  it('splits a server by project, and keeps turning it off apart from adding it', () => {
    const groups = groupByServer(
      [
        change('docs', 'claude', 'add'),
        { ...change('docs', 'claude', 'add'), root: '/work/api' },
        { ...change('docs', 'cursor', 'add'), root: '/work/api' },
        { ...change('docs', 'claude', 'add'), root: '/work/app', switch: true },
      ],
      ['/work/api', '/work/app'],
    );
    expect(groups.map(({ action, places }) => ({ action, places }))).toEqual([
      {
        action: 'add',
        places: [{ targets: ['claude'] }, { root: '/work/api', targets: ['claude', 'cursor'] }],
      },
      { action: 'off', places: [{ root: '/work/app', targets: ['claude'] }] },
    ]);
  });
});

describe('globalOverrideReachesPi', () => {
  const source = (servers: Record<string, MCPServer>, projectTargets?: string[]) => ({
    targets: ['pi-work', 'claude'],
    servers,
    projects: { '/work/api': { targets: projectTargets } },
    accounts: { 'pi-work': { agent: 'pi' } },
  });

  it('counts an account of Pi as Pi, as sync does', () => {
    expect(
      globalOverrideReachesPi(source({ docs: { url: 'https://d' } }), 'docs', '/work/api'),
    ).toBe(true);
  });

  it('needs Pi among the project targets too', () => {
    expect(
      globalOverrideReachesPi(
        source({ docs: { url: 'https://d' } }, ['claude']),
        'docs',
        '/work/api',
      ),
    ).toBe(false);
  });
});

describe('globalOverrides', () => {
  const exposure = { piOptions: { exposure: 'direct' } };

  it('lists the projects that override a global server, but not a shared one', () => {
    expect(
      globalOverrides({
        servers: { docs: { url: 'https://d' }, wiki: { url: 'https://w', global: false } },
        projects: {
          '/work/web': { overrides: { docs: exposure } },
          '/work/api': { overrides: { docs: exposure } },
          '/work/wiki': { use: ['wiki'], overrides: { wiki: exposure } },
        },
      }),
    ).toEqual({ docs: ['/work/api', '/work/web'] });
  });
});

describe('inPageScope', () => {
  const change = (name: string, root?: string, target = 'pi', switchOnly = false) => ({
    name,
    target,
    action: 'remove',
    path: `${root ?? '~'}/.pi/mcp.json`,
    root,
    switch: switchOnly,
  });
  const inScope = inPageScope(
    {
      servers: { docs: { url: 'https://d' }, wiki: { url: 'https://w', global: false } },
      projects: {
        '/work/web': { overrides: { docs: { piOptions: { exposure: 'direct' } } } },
        '/work/api': { servers: { docs: { command: 'docs-mcp' } } },
        '/work/old': {},
        '/work/wiki': { use: ['wiki'] },
      },
    },
    { wiki: ['/work/wiki'] },
  );

  it("counts the change to a project's Pi override of a global server as that server's", () => {
    expect(inScope(change('docs', '/work/web'))).toBe(true);
  });

  it('counts the removal a cleared override leaves for the next sync', () => {
    expect(inScope(change('docs', '/work/old'))).toBe(true);
  });

  it("leaves a project's own server of that name to the project's tab", () => {
    expect(inScope(change('docs', '/work/api'))).toBe(false);
  });

  it("leaves a project's switch to its tab", () => {
    expect(inScope(change('docs', '/work/old', 'pi', true))).toBe(false);
  });

  it("leaves another Agent's change in that project to its tab", () => {
    expect(inScope(change('docs', '/work/web', 'claude'))).toBe(false);
  });

  it('counts a shared server in the projects that use it', () => {
    expect(inScope(change('wiki', '/work/wiki', 'claude'))).toBe(true);
  });
});

describe('mcpNotice', () => {
  const t = (key: string, params?: Record<string, string>) =>
    `[${key}${params ? ' ' + JSON.stringify(params) : ''}]`;

  it('words the plan notices with UI keys, keeping the servers they name', () => {
    expect(
      mcpNotice(
        t,
        "Pi's built-in MCP needs Pi 0.99.0 or later; on older Pi these servers stop loading until Pi is updated. If pi-mcp-adapter or pi-mcp-extension is still installed in Pi, remove it, because it can take the place of Pi's built-in MCP",
      ),
    ).toBe('[mcp.notice.piBuiltin]');
    expect(
      mcpNotice(
        t,
        "OpenCode 2 ignores a project entry that only turns a server off, so the server stays on there. Skillshare writes the server's type and command or url only when its global config defines the server; add it there, or turn it off in OpenCode's global config",
      ),
    ).toBe('[mcp.notice.openCodeSwitch]');
    expect(
      mcpNotice(
        t,
        'Pi now uses its built-in MCP; the next sync updates the config: docs, local (shop)',
      ),
    ).toBe('[mcp.notice.piExtension {"names":"docs, local (shop)"}]');
    expect(
      mcpNotice(
        t,
        "Pi's built-in MCP does not read idleTimeout, lifecycle; the next sync removes them: docs",
      ),
    ).toBe('[mcp.notice.adapterOptions {"fields":"idleTimeout, lifecycle","names":"docs"}]');
    expect(
      mcpNotice(
        t,
        "mcp.projects: /work/api overrides Pi's exposure of docs, but Pi does not load it there; nothing is written for it",
      ),
    ).toBe('[mcp.notice.overrideNoPi {"project":"/work/api","name":"docs"}]');
    expect(mcpNotice(t, 'tool policy not applied for opencode: allow (lists)')).toBe(
      '[mcp.notice.toolPolicy {"agent":"OpenCode","parts":"[mcp.tools.gap.allow]","names":"lists"}]',
    );
  });

  it('shows a notice it does not know as the server sent it', () => {
    expect(mcpNotice(t, 'something new: docs')).toBe('something new: docs');
  });

  it("lists the Agents a project's own servers pick before their file exists", () => {
    const paths = {
      claude: '/p/.mcp.json',
      cursor: '/p/.cursor/mcp.json',
      gemini: '/p/.gemini/settings.json',
      pi: '/p/.pi/mcp.json',
    };
    expect(
      projectFileTargets(
        ['claude'],
        { docs: { command: 'npx', targets: ['cursor'] }, own: { command: 'x' } },
        ['gemini'],
        paths,
      ),
    ).toEqual(['claude', 'cursor', 'gemini']);
  });
});

describe('sharedTargets', () => {
  const source = {
    targets: ['claude'],
    servers: { docs: { url: 'https://docs.example/mcp', global: false } },
    projects: {
      '~/work/web': { use: ['docs'] },
      '~/work/api': { targets: ['cursor', 'claude'], use: ['docs'] },
      '~/work/cli': { targets: ['codex'] },
    },
  };

  it('goes to the targets of each project that uses it, or the default where a project names none', () => {
    expect(sharedTargets(source, 'docs')).toEqual(['cursor', 'claude']);
  });

  it('goes nowhere while no project uses it', () => {
    expect(sharedTargets({ ...source, projects: {} }, 'docs')).toEqual([]);
  });

  it('shows the targets it names while no project uses it', () => {
    const servers = { docs: { ...source.servers.docs, targets: ['cursor'] } };
    expect(sharedTargets({ ...source, servers, projects: {} }, 'docs')).toEqual(['cursor']);
  });

  it("follows a project's override of its targets, as sync does", () => {
    const projects = {
      ...source.projects,
      '~/work/web': { use: ['docs'], overrides: { docs: { targets: ['pi'] } } },
    };
    expect(sharedTargets({ ...source, projects }, 'docs')).toEqual(['cursor', 'claude', 'pi']);
  });
});

describe('usingChanges', () => {
  it('turns the server off where a tick was cleared and on where one was added', () => {
    expect(usingChanges('docs', ['/a', '/b'], ['/b', '/c'])).toEqual([
      { project: '/a', name: 'docs', using: false },
      { project: '/c', name: 'docs', using: true },
    ]);
  });
});

describe('project overrides', () => {
  const source = {
    path: '',
    targets: ['claude'],
    servers: {
      docs: {
        url: 'https://docs.example/mcp',
        global: false,
        piOptions: { exposure: 'codemode', timeout: 30 },
      },
    },
    projects: {
      '/work/api': { use: ['docs'], targets: ['claude', 'pi'] },
      '/work/billing': {
        use: ['docs'],
        overrides: { docs: { targets: ['pi'], piOptions: { exposure: 'direct' } } },
      },
    },
  } as Parameters<typeof sharedInRoot>[0];

  it("loads a shared server with the root's override merged over it", () => {
    const loaded = sharedInRoot(source, 'docs', '/work/billing');
    expect([loaded.targets, loaded.piOptions]).toEqual([
      ['pi'],
      { exposure: 'direct', timeout: 30 },
    ]);
  });

  it("sends a shared server without targets to the project's Agents where nothing overrides it", () => {
    expect(sharedInRoot(source, 'docs', '/work/api').targets).toEqual(['claude', 'pi']);
  });

  it('names what an override changes, and settings only config.yaml holds as other settings', () => {
    const t = (key: string, params?: Record<string, string | number>) =>
      `${key}${params ? JSON.stringify(params) : ''}`;
    expect(
      overrideParts(t, { targets: [], piOptions: { exposure: 'direct', timeout: 5 } }),
    ).toEqual([
      'mcp.override.partTargets{"targets":"mcp.override.noAgents"}',
      'mcp.override.partExposure{"value":"mcp.piExposureShort.direct"}',
      'mcp.override.partOther',
    ]);
  });

  it("names the MCP page's exposure next to the one a project chose", () => {
    const t = (key: string, params?: Record<string, string | number>) =>
      `${key}${params ? JSON.stringify(params) : ''}`;
    expect(overrideParts(t, { piOptions: { exposure: 'direct' } }, source.servers.docs)).toEqual([
      'mcp.override.partExposureFrom{"value":"mcp.piExposureShort.direct","shared":"mcp.piExposureShort.codemode"}',
    ]);
  });
});

describe('following the defaults', () => {
  const url = 'https://docs.example/mcp';

  it('says a server without targets follows the defaults', () => {
    expect(followsDefaults({ url })).toBe(true);
  });

  it('says a server with every Agent cleared does not', () => {
    expect(followsDefaults({ url, targets: [] })).toBe(false);
  });

  it("leaves a shared server to each project's defaults", () => {
    expect(followsDefaults({ url, global: false })).toBe(false);
  });

  it('offers to drop an empty list for the defaults', () => {
    expect(canFollowDefaults({ url, targets: [] }, ['claude'], ['claude', 'codex'])).toBe(true);
  });

  it('offers nothing to a server already following them', () => {
    expect(canFollowDefaults({ url }, ['claude'], ['claude'])).toBe(false);
  });

  it('offers nothing to a shared server', () => {
    expect(
      canFollowDefaults({ url, targets: ['claude'], global: false }, ['claude'], ['claude']),
    ).toBe(false);
  });

  it('offers nothing to a switch, which keeps its list', () => {
    expect(canFollowDefaults({ disabled: true, targets: ['claude'] }, ['claude'], ['claude'])).toBe(
      false,
    );
  });

  it('offers nothing to a URL server when the defaults include Claude Desktop', () => {
    expect(
      canFollowDefaults({ url, targets: ['claude'] }, ['claude', 'claude-desktop'], ['claude']),
    ).toBe(false);
  });
});

describe('keepsFollowing', () => {
  it('follows the defaults again when ticks match them', () => {
    expect(keepsFollowing(true, ['codex', 'claude'], ['claude', 'codex'])).toBe(true);
  });

  it('keeps an own list that was not following them', () => {
    expect(keepsFollowing(false, ['claude'], ['claude'])).toBe(false);
  });

  it('keeps a switch on its list', () => {
    expect(keepsFollowing(true, ['claude'], ['claude'], true)).toBe(false);
  });
});

describe('sameTargets', () => {
  it('matches the same Agents in another order', () => {
    expect(sameTargets(['codex', 'claude'], ['claude', 'codex'])).toBe(true);
  });

  it('tells a missing Agent apart', () => {
    expect(sameTargets(['claude'], ['claude', 'codex'])).toBe(false);
  });
});

describe('projectReach', () => {
  const source = {
    targets: ['claude', 'codex', 'cursor'],
    servers: {
      docs: { command: 'docs' },
      tracker: { url: 'https://example.com', targets: ['claude', 'gemini'] },
      idle: { command: 'idle', targets: [] },
      figma: { command: 'figma', global: false },
      sentry: { command: 'sentry', global: false },
    },
    projects: {
      '/work/app': {
        use: ['figma'],
        servers: {
          docs: { disabled: true },
          db: { command: 'db', targets: ['cursor'] },
          other: { disabled: true },
        },
      },
    },
  };
  const reach = projectReach(source, '/work/app');

  it('keeps a global server that is turned off loading in Agents without a switch', () => {
    expect(reach.global).toEqual([
      { name: 'docs', targets: ['codex', 'cursor'] },
      { name: 'tracker', targets: ['claude', 'gemini'] },
    ]);
  });

  it('loads a shared server only where the project uses it', () => {
    expect(reach.shared).toEqual([
      { name: 'figma', targets: ['claude', 'codex', 'cursor'] },
      { name: 'sentry', targets: [] },
    ]);
  });

  it("gives the project's own servers their own targets and leaves out its switches", () => {
    expect(reach.own).toEqual([{ name: 'db', targets: ['cursor'] }]);
  });

  it('does not count a global server where the project defines its own of that name', () => {
    const own = {
      ...source,
      projects: { '/a': { servers: { docs: { command: 'x', targets: ['claude'] } } } },
    };
    expect(projectReach(own, '/a').global[0]).toEqual({
      name: 'docs',
      targets: ['codex', 'cursor'],
    });
  });

  describe('with a second account of an Agent', () => {
    const accounts = {
      targets: ['claude', 'claude-work', 'codex-work'],
      servers: { docs: { command: 'docs' } },
      accounts: { 'claude-work': { agent: 'claude' }, 'codex-work': { agent: 'codex' } },
    };
    const at = (servers: Record<string, MCPServer>) =>
      projectReach({ ...accounts, projects: { '/a': { targets: ['claude'], servers } } }, '/a');

    it('turns a global server off in every account that takes the switch', () => {
      expect(at({ docs: { disabled: true } }).global).toEqual([
        { name: 'docs', targets: ['codex-work'] },
      ]);
    });

    it('leaves an account on when the switch names its Agents', () => {
      expect(at({ docs: { disabled: true, targets: ['claude'] } }).global).toEqual([
        { name: 'docs', targets: ['claude-work', 'codex-work'] },
      ]);
    });

    it('names an account once when the default targets have it and its Agent', () => {
      const shared = {
        ...accounts,
        servers: { figma: { command: 'figma', global: false } },
        projects: { '/a': { use: ['figma'], servers: {} } },
      };
      expect(projectReach(shared, '/a').shared[0].targets).toEqual(accounts.targets);
    });

    it("loads the project's own server in the accounts too, in place of the global one", () => {
      const reach = at({ docs: { command: 'own' } });
      expect([reach.own, reach.global]).toEqual([
        [{ name: 'docs', targets: ['claude', 'claude-work'] }],
        [{ name: 'docs', targets: ['codex-work'] }],
      ]);
    });
  });
});
