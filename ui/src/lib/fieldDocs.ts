export interface FieldDoc {
  description: string;
  type: string;
  allowedValues?: string[];
  example: string;
}

export const fieldDocs: Record<string, FieldDoc> = {
  plugins: {
    description:
      'Complete native plugins managed by Skillshare. Use the Plugins page or plugin commands to add or import packages.',
    type: 'object',
    example: 'plugins:\n  packages: {}',
  },
  'plugins.packages': {
    description: 'Named plugin packages. Each package has native bindings for its receiving tools.',
    type: 'object',
    example: 'packages:\n  review:\n    bindings:\n      claude:\n        id: review@team',
  },
  'plugins.packages.bindings': {
    description:
      'Native plugin identities per target (see plugin target capabilities). Plugin contents stay together.',
    type: 'object',
    example: 'bindings:\n  claude:\n    id: review@team\n    sync: true',
  },
  'plugins.packages.bindings.id': {
    description:
      'Native identifier: marketplace ID, local plugin name, package source, or file URL. Import existing installations instead of guessing this identifier.',
    type: 'string',
    example: 'id: review@team',
  },
  'plugins.packages.bindings.sync': {
    description:
      'Whether to sync this plugin to the target. False schedules removal on the next sync while retaining its definition. Does not change native enable settings.',
    type: 'boolean',
    example: 'sync: false',
  },
  'plugins.packages.bindings.source': {
    description:
      'Original directory or HTTPS Git repository used to acquire the complete package. Omitted for imported native installations.',
    type: 'string',
    example: 'source: https://github.com/example/plugins.git',
  },
  'plugins.packages.bindings.source_ref': {
    description: 'Git branch, tag or commit selected when acquiring the source.',
    type: 'string',
    example: 'source_ref: v1.0.0',
  },
  'plugins.packages.bindings.commit': {
    description: 'Resolved Git commit of the reviewed source snapshot. Managed by Skillshare.',
    type: 'string',
    example: 'commit: <git-sha>',
  },
  'plugins.packages.bindings.entry': {
    description: 'Reviewed OpenCode JavaScript or TypeScript entry, relative to the package root.',
    type: 'string',
    example: 'entry: dist/index.js',
  },
  'plugins.packages.bindings.plugin': {
    description: 'Selected plugin name within the source marketplace.',
    type: 'string',
    example: 'plugin: review',
  },
  'plugins.packages.bindings.digest': {
    description:
      'Recorded source content digest. Changed source content must be reviewed through plugin update.',
    type: 'string',
    example: 'digest: <sha256>',
  },
  'plugins.packages.bindings.version': {
    description:
      'Version declared by the source manifest or imported native installation; not proof of runtime activation.',
    type: 'string',
    example: 'version: 1.0.0',
  },
  'plugins.packages.bindings.pending': {
    description:
      'An unfinished native operation. Sync retries it; do not edit this field to bypass verification.',
    type: 'string',
    example: 'pending: install',
  },
  'plugins.packages.bindings.components': {
    description:
      'Component kinds observed in the source manifest and package tree. This inventory does not prove runtime activation.',
    type: 'string[]',
    example: 'components: [skills, mcpServers]',
  },
  'sources.mcp': {
    description:
      'Optional MCP YAML file, relative to config.yaml or an absolute path. Its root contains servers. Use this instead of inline mcp.servers; do not define both.',
    type: 'string',
    example: 'sources:\n  mcp: ./mcp.yaml',
  },
  bundles: {
    description:
      'Unpacked plugins: an Agent Plugin whose chosen skills and MCP servers Skillshare added to the Skills and MCP lists. Manage them on the Plugins page or with skillshare plugin unpack, update and remove.',
    type: 'array',
    example:
      'bundles:\n  - name: aws-core\n    source: github.com/acme/agent-plugins\n    plugin: aws-core',
  },
  'bundles.name': {
    description:
      'What the unpacked plugin is saved as. It owns the skills and servers it added and stays when you change what it adds.',
    type: 'string',
    example: 'name: aws-core',
  },
  'bundles.source': {
    description: 'The directory or Git repository the plugin is read from.',
    type: 'string',
    example: 'source: github.com/acme/agent-plugins',
  },
  'bundles.source_ref': {
    description: 'Git branch, tag or commit to read the source at.',
    type: 'string',
    example: 'source_ref: v1.0.0',
  },
  'bundles.plugin': {
    description: 'Which plugin of the source to unpack, when it holds more than one.',
    type: 'string',
    example: 'plugin: aws-core',
  },
  'bundles.into': {
    description:
      'Folder of the skills source to put its skills in, so their names cannot clash with skills you already have.',
    type: 'string',
    example: 'into: vendor',
  },
  'bundles.skills': {
    description:
      'Which of its skills to add: include names them, exclude takes the rest. exclude: [] takes every skill, new ones included.',
    type: 'object',
    example: 'skills:\n  include:\n    - aws-cdk',
  },
  'bundles.skills.include': {
    description: 'Only these skills are added; new skills of the plugin are left out.',
    type: 'string[]',
    example: 'include:\n  - aws-cdk',
  },
  'bundles.skills.exclude': {
    description: 'Every skill but these is added, new skills of the plugin included.',
    type: 'string[]',
    example: 'exclude: []',
  },
  'bundles.mcp': {
    description: 'Which of its MCP servers to add, as for skills, and the Agents they sync to.',
    type: 'object',
    example: 'mcp:\n  include:\n    - aws-mcp\n  targets:\n    - claude',
  },
  'bundles.mcp.include': {
    description: 'Only these servers are added; new servers of the plugin are left out.',
    type: 'string[]',
    example: 'include:\n  - aws-mcp',
  },
  'bundles.mcp.exclude': {
    description: 'Every server but these is added, new servers of the plugin included.',
    type: 'string[]',
    example: 'exclude: []',
  },
  'bundles.mcp.targets': {
    description: 'Agents its servers sync to. Omitted means the MCP defaults (mcp.targets).',
    type: 'string[]',
    example: 'targets:\n  - claude\n  - codex',
  },
  mcp: {
    description:
      'MCP connection settings. Define servers here, or use sources.mcp for a separate file. Skillshare writes client configuration files; it does not run servers.',
    type: 'object',
    example:
      'mcp:\n  servers:\n    docs:\n      url: https://example.com/mcp\n      targets: [claude]',
  },
  hooks: {
    description:
      "Agent hooks that Skillshare writes into each Agent's own hook configuration. It does not run them; each Agent decides whether to trust and load them.",
    type: 'object',
    example:
      'hooks:\n  entries:\n    guard:\n      bindings:\n        claude:\n          events: {}',
  },
  'hooks.entries': {
    description:
      'Named hooks. Names are your own labels; each hook lists what it writes for every Agent under bindings.',
    type: 'object',
    example: 'entries:\n  guard:\n    bindings: {}',
  },
  'hooks.entries.description': {
    description: 'Optional note shown on the hook card.',
    type: 'string',
    example: 'description: Block pushes to main',
  },
  'hooks.entries.enabled': {
    description:
      'Defaults to true. A disabled hook keeps its definition and is removed from the Agents at the next sync.',
    type: 'boolean',
    example: 'enabled: false',
  },
  'hooks.entries.bindings': {
    description:
      "What each Agent receives, keyed by Agent name. Written in that Agent's own format without translation.",
    type: 'object',
    example: 'bindings:\n  claude:\n    events: {}',
  },
  'hooks.entries.bindings.events': {
    description:
      "The Agent's own event map, such as SessionStart or Stop, copied into its hook file as written.",
    type: 'object',
    example: 'events:\n  Stop:\n    - command: echo done',
  },
  'hooks.entries.bindings.code': {
    description:
      'For Agents whose hooks are code (Pi, Pi Roam, Oh My Pi, Amp, OpenCode): one TypeScript or JavaScript extension or plugin. For a whole OpenCode v2 directory, use package instead.',
    type: 'string',
    example: 'code: |\n  export default function (pi) {}',
  },
  'hooks.entries.bindings.codeFile': {
    description:
      "Instead of code: a path, relative to this config's folder, whose contents are used as the code. Read every time the config is read.",
    type: 'string',
    example: 'codeFile: hooks/lint.pi.ts',
  },
  'hooks.entries.bindings.package': {
    description:
      'OpenCode v2 only, instead of code: a whole plugin directory as relative filename → UTF-8 contents, including package.json. Dependencies are kept as declared and never installed.',
    type: 'object',
    example:
      'package:\n  package.json: |\n    {"name": "guard", "exports": "./index.ts"}\n  index.ts: |\n    export default {}',
  },
  'hooks.entries.bindings.files': {
    description:
      "Script files the hook calls, written to <Agent config dir>/hooks/skillshare/<hook>/. A value is the contents or {from: path}, a path relative to this config's folder.",
    type: 'object',
    example: 'files:\n  check.sh:\n    from: hooks/check.sh',
  },
  'hooks.projects': {
    description:
      'Hooks for other projects, keyed by project path, so one sync from the global config reaches each project.',
    type: 'object',
    example: 'projects:\n  /work/app:\n    entries: {}',
  },
  'hooks.external': {
    description:
      'Hooks another program owns, matched by command or file name. They list as ignored and are never imported or changed.',
    type: 'object[]',
    example: "external:\n  - command: '*/tool-hook *'",
  },
  'hooks.blocked': {
    description:
      'Hooks each sync removes from the Agents, matched by command or file name. Each file is backed up first. v0.38.10 and earlier reject a config with it.',
    type: 'object[]',
    example: "blocked:\n  - command: '*/tool-hook *'",
  },
  'mcp.targets': {
    description: 'Default MCP clients. Individual servers can override this list.',
    type: 'string[]',
    example: 'targets: [claude, codex, cursor, vscode, opencode, grok, antigravity]',
  },
  'mcp.servers': {
    description:
      'Named MCP connections. Names such as docs are your own labels, not built-in services. Each connection needs a command or a URL.',
    type: 'object',
    example: 'servers:\n  docs:\n    url: https://example.com/mcp',
  },
  'mcp.servers.command': {
    description:
      'Executable launched locally by the client for stdio. Use command or url, never both.',
    type: 'string',
    example: 'command: my-mcp-server',
  },
  'mcp.servers.args': {
    description: 'Arguments passed to the local command, one list item per argument.',
    type: 'string[]',
    example: 'args: [--directory, /workspace]',
  },
  'mcp.servers.url': {
    description:
      'HTTP or HTTPS MCP endpoint. The client connects to this service. Do not put credentials in the URL.',
    type: 'string',
    example: 'url: https://example.com/mcp',
  },
  'mcp.servers.disabled': {
    description:
      "Project mode only. Turns off a server that the Agent's own global config defines, by writing only the switch; for opencode it also writes the global server's type and executable name or URL origin, because OpenCode 2 ignores a bare switch. Use it alone with targets. Works with claude, opencode and kilocode.",
    type: 'boolean',
    allowedValues: ['true'],
    example: 'disabled: true',
  },
  'mcp.servers.global': {
    description:
      "Global config only. false makes it a shared server: it is written to no Agent's global file, only to the mcp.projects roots that list it under use. Defaults to true.",
    type: 'boolean',
    allowedValues: ['true', 'false'],
    example: 'global: false',
  },
  'mcp.servers.transport': {
    description: 'Optional transport. Inferred from command (stdio) or url (streamable-http).',
    type: 'string',
    allowedValues: ['stdio', 'streamable-http'],
    example: 'transport: stdio',
  },
  'mcp.servers.targets': {
    description:
      'Clients receiving this connection; overrides mcp.targets. An explicit list must not be empty.',
    type: 'string[]',
    example: 'targets: [claude, codex]',
  },
  'mcp.servers.env': {
    description:
      'Environment variables for the local command. Use fromEnv for secrets, rather than storing their values.',
    type: 'object',
    example: 'env:\n  API_TOKEN:\n    fromEnv: API_TOKEN',
  },
  'mcp.servers.env.fromEnv': {
    description:
      'Name of an environment variable available to the client. Skillshare stores a reference and does not read its secret value.',
    type: 'string',
    example: 'fromEnv: API_TOKEN',
  },
  'mcp.servers.headers': {
    description:
      'HTTP request headers. Values can be literals or environment references; sensitive values require fromEnv.',
    type: 'object',
    example: 'headers:\n  X-API-Key:\n    fromEnv: API_KEY',
  },
  'mcp.servers.headers.fromEnv': {
    description: 'Environment variable supplying this HTTP header when the client connects.',
    type: 'string',
    example: 'fromEnv: API_KEY',
  },
  'mcp.servers.bearerToken': {
    description:
      'Bearer authentication using an environment variable reference. Keep the token itself outside this file.',
    type: 'object',
    example: 'bearerToken:\n  fromEnv: MCP_TOKEN',
  },
  'mcp.servers.bearerToken.fromEnv': {
    description: 'Environment variable containing the bearer token, available to the client.',
    type: 'string',
    example: 'fromEnv: MCP_TOKEN',
  },
  // --- Top-level ---
  sync_mode: {
    description:
      'Alias for "mode". Controls how skills are synced from source to target directories.',
    type: 'string',
    allowedValues: ['merge', 'symlink', 'copy'],
    example: 'sync_mode: merge',
  },
  source: {
    description:
      'Path to the skill source directory. This is the single source of truth for all skills.',
    type: 'string',
    example: 'source: ~/.config/skillshare/skills',
  },
  extras_source: {
    description:
      'Default extras source directory. Individual extras can override this with their own source.',
    type: 'string',
    example: 'extras_source: ~/.config/skillshare/extras',
  },
  sources: {
    description:
      'Custom source paths. skills, agents, and extras select directories; mcp selects an optional YAML file instead of inline mcp.servers. Directory defaults are .skillshare/<type>/ in project mode and <base>/<type>/ in global mode (or the legacy source fields).',
    type: 'object',
    example: 'sources:\n  skills: ./docs/skills\n  agents: ./docs/agents\n  extras: ./docs/extras',
  },
  'sources.skills': {
    description:
      'Custom skills source directory. Relative paths resolve from the project root (project mode); absolute paths and ~ are supported (both modes). Project mode default: .skillshare/skills/. Global mode default: <base>/skills/ (or the legacy `source` field). Project-mode sync rejects configs where this aliases or nests with a target path.',
    type: 'string',
    example: 'sources:\n  skills: ./docs/skills',
  },
  'sources.agents': {
    description:
      'Custom agents source directory. Relative paths resolve from the project root (project mode). Project mode default: .skillshare/agents/. Global mode default: <base>/agents/ (or the legacy `agents_source` field).',
    type: 'string',
    example: 'sources:\n  agents: ./docs/agents',
  },
  'sources.extras': {
    description:
      'Custom extras source directory. Relative paths resolve from the project root (project mode). Project mode default: .skillshare/extras/. Global mode default: the `extras` sibling of the skills source (or the legacy `extras_source` field).',
    type: 'string',
    example: 'sources:\n  extras: ./docs/extras',
  },
  mode: {
    description: 'Default sync mode for all targets. Can be overridden per target.',
    type: 'string',
    allowedValues: ['merge', 'symlink', 'copy'],
    example: 'mode: merge',
  },
  target_naming: {
    description:
      'Default target entry naming strategy for merge/copy sync. "flat" keeps flattened parent directory prefixes; "standard" uses the SKILL.md name and enforces the Agent Skills naming rules; "prefixed" (copy mode only) is standard plus the tracked repo name in front, "<repo>-<name>", for folder and name: in the copy.',
    type: 'string',
    allowedValues: ['flat', 'standard', 'prefixed'],
    example: 'target_naming: standard',
  },
  git_root: {
    description:
      'Directory that "skillshare commit/push/pull" version-controls. "skills" (default) tracks only the skills source; "agents" and "extras" track those sources; "root" tracks the whole skillshare base directory (skills, agents, and extras together, excluding config.yaml). Changing this does NOT move an existing repository — to start a new one, run "skillshare init --git-root <scope>" (from "root", see "Changing the scope after init" in config docs). To keep history, leave git_root where it is.',
    type: 'string',
    allowedValues: ['skills', 'agents', 'extras', 'root'],
    example: 'git_root: root',
  },
  tui: {
    description: 'Enable or disable interactive TUI prompts. Set to false for CI/scripting.',
    type: 'boolean',
    example: 'tui: false',
  },
  ignore: {
    description: 'List of skill name patterns to ignore globally. Uses gitignore-style patterns.',
    type: 'string[]',
    example: 'ignore:\n  - _deprecated*\n  - test-*',
  },
  gitlab_hosts: {
    description: 'List of self-hosted GitLab instances for skill installation and search.',
    type: 'string[]',
    example: 'gitlab_hosts:\n  - gitlab.company.com',
  },
  azure_hosts: {
    description: 'List of self-hosted Azure DevOps Server instances for skill installation.',
    type: 'string[]',
    example: 'azure_hosts:\n  - azuredevops.mycompany.com',
  },

  // --- Targets ---
  targets: {
    description:
      'Map of target AI tools to configure. Each target uses skills: and agents: sub-keys for per-resource-kind configuration.',
    type: 'object',
    example:
      'targets:\n  claude:\n    skills:\n      mode: merge\n      include: ["team-*"]\n  cursor:\n    skills:\n      mode: symlink',
  },
  'targets.name': {
    description:
      'Target name. Use a built-in name (e.g., claude, cursor, codex) for automatic path resolution, or any custom name with an explicit path under skills:.',
    type: 'string',
    example: '- name: claude\n  skills:\n    mode: merge',
  },
  'targets.skills': {
    description:
      'Skills-specific target configuration. Controls path, sync mode, and include/exclude filters for skills.',
    type: 'object',
    example:
      'skills:\n  path: ~/.claude/skills\n  mode: merge\n  include: ["team-*"]\n  exclude: ["wip-*"]',
  },
  'targets.skills.path': {
    description:
      'Override the target skills directory path. If omitted, the built-in default for this target is used.',
    type: 'string',
    example: 'path: ~/.claude/skills',
  },
  'targets.skills.mode': {
    description:
      'Sync mode for skills in this target. If omitted, inherits the top-level mode (defaults to merge).',
    type: 'string',
    allowedValues: ['merge', 'symlink', 'copy'],
    example: 'mode: symlink',
  },
  'targets.skills.target_naming': {
    description:
      'Target entry naming strategy for skills in this target. If omitted, inherits the top-level target_naming. "flat" and "standard" are ignored in symlink mode; "prefixed" requires copy mode.',
    type: 'string',
    allowedValues: ['flat', 'standard', 'prefixed'],
    example: 'target_naming: standard',
  },
  'targets.skills.include': {
    description:
      'Glob patterns — only matching skills are synced to this target (merge and copy modes).',
    type: 'string[]',
    example: 'include: ["team-*", "shared-*"]',
  },
  'targets.skills.exclude': {
    description:
      'Glob patterns — matching skills are excluded from sync to this target (merge and copy modes).',
    type: 'string[]',
    example: 'exclude: ["draft-*", "wip-*"]',
  },
  'targets.skills.listing_budget': {
    description:
      "Raises the Agent's own limit for the list of skill names and descriptions it shows the model. Claude Code: a share of the context window, at most 1 (default 0.01). Codex, and the universal target whose folder Codex reads: tokens, up to 10000. A global sync writes the value to the Agent's settings and never overwrites a value set outside skillshare. Copilot and Qwen Code (characters) and Antigravity (tokens) compare only.",
    type: 'number',
    example: 'listing_budget: 0.02',
  },
  'targets.agents': {
    description:
      'Agents-specific target configuration. Controls path, sync mode, and include/exclude filters for agents.',
    type: 'object',
    example:
      'agents:\n  path: ~/.claude/agents\n  mode: merge\n  include: ["tutor-*"]\n  exclude: ["draft-*"]',
  },
  'targets.agents.path': {
    description:
      'Override the target agents directory path. If omitted, the built-in default for this target is used.',
    type: 'string',
    example: 'path: ~/.claude/agents',
  },
  'targets.agents.mode': {
    description:
      'Sync mode for agents in this target. If omitted, inherits the top-level mode (defaults to merge).',
    type: 'string',
    allowedValues: ['merge', 'symlink', 'copy'],
    example: 'mode: merge',
  },
  'targets.agents.target_naming': {
    description:
      'Target entry naming strategy for agents in this target. If omitted, inherits the top-level target_naming. Ignored in symlink mode.',
    type: 'string',
    allowedValues: ['flat', 'standard'],
    example: 'target_naming: standard',
  },
  'targets.agents.include': {
    description:
      'Glob patterns — only matching agents are synced to this target (merge and copy modes).',
    type: 'string[]',
    example: 'include: ["tutor-*", "team-*"]',
  },
  'targets.agents.exclude': {
    description:
      'Glob patterns — matching agents are excluded from sync to this target (merge and copy modes).',
    type: 'string[]',
    example: 'exclude: ["draft-*", "wip-*"]',
  },
  // Legacy flat fields (kept for backward compat display)
  'targets.include': {
    description: '[Legacy] Use skills.include instead. Glob patterns for skill include filter.',
    type: 'string[]',
    example: 'skills:\n  include: ["skill-a"]',
  },
  'targets.exclude': {
    description: '[Legacy] Use skills.exclude instead. Glob patterns for skill exclude filter.',
    type: 'string[]',
    example: 'skills:\n  exclude: ["debug-only"]',
  },
  'targets.mode': {
    description: '[Legacy] Use skills.mode instead. Sync mode override for this target.',
    type: 'string',
    allowedValues: ['merge', 'symlink', 'copy'],
    example: 'skills:\n  mode: symlink',
  },
  'targets.path': {
    description: '[Legacy] Use skills.path instead. Custom path for the target skills directory.',
    type: 'string',
    example: 'skills:\n  path: ~/.cursor/skills',
  },

  // --- Extras ---
  extras: {
    description:
      'List of extra file bundles to sync alongside skills. Each extra has a name, source, and target list.',
    type: 'ExtraConfig[]',
    example:
      'extras:\n  - name: prompts\n    source: ~/prompts\n    targets:\n      - path: ~/.claude\n        mode: merge',
  },
  'extras.name': {
    description: 'Unique name for this extra bundle.',
    type: 'string',
    example: 'name: my-prompts',
  },
  'extras.source': {
    description: 'Path to the source directory for this extra bundle.',
    type: 'string',
    example: 'source: ~/my-extras/prompts',
  },
  'extras.targets': {
    description: 'List of target directories for this extra bundle.',
    type: 'ExtraTarget[]',
    example: 'targets:\n  - path: ~/.claude\n    mode: merge',
  },
  'extras.targets.path': {
    description: 'Target directory path for this extra.',
    type: 'string',
    example: 'path: ~/.claude',
  },
  'extras.targets.mode': {
    description: 'Sync mode for this extra target.',
    type: 'string',
    allowedValues: ['merge', 'symlink', 'copy'],
    example: 'mode: merge',
  },
  'extras.targets.flatten': {
    description:
      'When true, files from subdirectories are synced directly into the target root. Cannot be used with symlink mode.',
    type: 'boolean',
    example: 'flatten: true',
  },

  // --- Audit ---
  audit: {
    description: 'Configure security audit behavior for skill scanning.',
    type: 'object',
    example: 'audit:\n  block_threshold: HIGH\n  profile: strict',
  },
  'audit.block_threshold': {
    description:
      'Minimum severity to block installation. Skills with findings at or above this level are blocked.',
    type: 'string',
    allowedValues: ['CRITICAL', 'HIGH', 'MEDIUM', 'LOW', 'INFO'],
    example: 'block_threshold: HIGH',
  },
  'audit.profile': {
    description: 'Audit profile that controls which rules are active and their sensitivity.',
    type: 'string',
    allowedValues: ['default', 'strict', 'permissive'],
    example: 'profile: strict',
  },
  'audit.dedupe_mode': {
    description: 'How to handle duplicate findings across skills.',
    type: 'string',
    allowedValues: ['legacy', 'global'],
    example: 'dedupe_mode: global',
  },
  'audit.enabled_analyzers': {
    description: 'Allowlist of analyzers to run. Empty means all analyzers are active.',
    type: 'string[]',
    example: 'enabled_analyzers:\n  - shell-injection\n  - secrets',
  },

  // --- Hub ---
  hub: {
    description: 'Configure the skill hub for search and discovery.',
    type: 'object',
    example: 'hub:\n  default: github',
  },
  'hub.default': {
    description: 'Default hub to use for search commands.',
    type: 'string',
    example: 'default: github',
  },
  'hub.hubs': {
    description: 'List of custom hub endpoints for skill discovery.',
    type: 'HubEntry[]',
    example: 'hubs:\n  - label: internal\n    url: https://hub.company.com',
  },

  // --- Backup ---
  backup: {
    description:
      'Retention limits for target folder backups. Backups older than 30 days are always removed, except the newest one.',
    type: 'object',
    example: 'backup:\n  max_count: 20\n  max_size_mb: 1000',
  },
  'backup.max_count': {
    description: 'Most backups to keep. 0 for unlimited.',
    type: 'number',
    example: 'max_count: 10',
  },
  'backup.max_size_mb': {
    description:
      'Most total size of backups in MB. 0 for unlimited. The newest backup is always kept.',
    type: 'number',
    example: 'max_size_mb: 500',
  },

  // --- Log ---
  log: {
    description: 'Configure the operations log.',
    type: 'object',
    example: 'log:\n  max_entries: 500',
  },
  'log.max_entries': {
    description: 'Maximum number of log entries to keep. 0 for unlimited.',
    type: 'number',
    example: 'max_entries: 1000',
  },
};
