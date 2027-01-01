export const queryKeys = {
  overview: ['overview'] as const,
  versionCheck: ['version-check'] as const,
  updatePolicy: ['update-policy'] as const,
  manualVersionCheck: ['manual-version-check'] as const,

  skills: {
    all: ['skills'] as const,
    detail: (name: string) => ['skills', name] as const,
    detailOfKind: (name: string, kind?: string) => ['skills', name, kind] as const,
    files: ['skill-file'] as const,
    file: (name: string, path: string) => ['skill-file', name, path] as const,
    localChanges: (relPath: string) => ['skill-local-changes', relPath] as const,
    upstreamChanges: (relPath: string) => ['skill-upstream-changes', relPath] as const,
  },

  repoUpstreamChanges: (name: string) => ['repo-upstream-changes', name] as const,

  /** A dry-run of the move dialog: what a move to `dest` would do. */
  movePreview: (names: string[], dest: string) => ['move-preview', names, dest] as const,

  targets: {
    all: ['targets'] as const,
    available: ['targets', 'available'] as const,
    /** Own and project targets together */
    synced: ['targets', 'all'] as const,
    projects: ['targets', 'projects'] as const,
    skillsOffPreview: (name: string) => ['targets', 'skills-off-preview', name] as const,
  },
  projects: ['projects'] as const,

  diff: (target?: string) => ['diff', target ?? '__all'] as const,
  diffChanges: (kind: string, name: string, file: string, targets: string[]) =>
    ['diff-changes', kind, name, file, ...targets] as const,
  // Prefix: every target's diff, where `diff()` is only the all-targets one.
  diffAll: ['diff'] as const,
  collectScan: (target?: string) => ['collect-scan', target ?? '__all'] as const,
  collectScanScope: (target: string | undefined, scope: string) =>
    ['collect-scan', target ?? '__all', scope] as const,

  backups: ['backups'] as const,
  restoreValidate: (timestamp: string, target: string) =>
    ['restore-validate', timestamp, target] as const,
  /** Not under `file-backups`: what a dialog shows must not change because something else did. */
  fileCleanup: (request: object) => ['file-cleanup', request] as const,
  fileBackups: {
    all: ['file-backups'] as const,
    versions: (path: string) => ['file-backups', 'versions', path] as const,
    version: (path: string, id: string) => ['file-backups', 'version', path, id] as const,
    retention: ['file-backups', 'retention'] as const,
  },
  trash: ['trash'] as const,
  gitStatus: ['git-status'] as const,
  gitBranches: ['git-branches'] as const,

  audit: {
    all: (kind?: string) => ['audit', kind ?? 'skills'] as const,
    skillOfKind: (name: string, kind?: string) => ['audit', 'skill', name, kind] as const,
    skills: ['audit', 'skill'] as const,
    rules: ['audit', 'rules'] as const,
    compiled: ['audit', 'rules', 'compiled'] as const,
  },

  log: (type: string, limit: number, filters?: Record<string, string>) =>
    ['log', type, limit, filters ?? {}] as const,
  logStats: (type: string, filters?: Record<string, string>) =>
    ['log-stats', type, filters ?? {}] as const,
  // Prefixes: every log and log-stats query, whatever its type and filters.
  logAll: ['log'] as const,
  logStatsAll: ['log-stats'] as const,

  config: ['config'] as const,
  check: ['check'] as const,
  missingConfigEntries: ['missing-config-entries'] as const,
  // Last update check, kept client-side (see UpdatePage) and shared by the Updates tab and its count.
  updateCheck: ['update-check'] as const,
  // Skills the last full check found added upstream, kept client-side (see UpdatePage).
  updateNewSkills: ['update-new-skills'] as const,
  // Skills that CLIs provide, and the CLIs installed on this computer.
  cliSkills: ['cli-skills'] as const,
  // The default branch of each remote a check reached, kept client-side (see UpdatePage).
  defaultBranches: ['default-branches'] as const,
  syncMatrix: (target?: string) => ['sync-matrix', target ?? '__all'] as const,
  // Prefix: every target's matrix, where `syncMatrix()` is only the all-targets one.
  syncMatrixAll: ['sync-matrix'] as const,
  syncMatrixPreview: (...parts: unknown[]) => ['sync-matrix-preview', ...parts] as const,

  templates: ['templates'] as const,
  skillPreview: (req: object) => ['skill-preview', req] as const,
  extras: ['extras'] as const,
  extrasPreview: (...parts: unknown[]) => ['extras-preview', ...parts] as const,
  // Under `extras`, so invalidating that key refreshes both.
  extrasExtensions: ['extras', 'extensions'] as const,
  extensions: ['extensions'] as const,
  extensionFiles: ['extension-files'] as const,
  extensionFile: (path: string) => ['extension-file', path] as const,
  memory: {
    all: ['memory'] as const,
    overview: ['memory', 'overview'] as const,
    list: ['memory', 'notes'] as const,
    graph: ['memory', 'graph'] as const,
    content: (path: string) => ['memory', 'content', path] as const,
    properties: (path: string, content: string) => ['memory', 'properties', path, content] as const,
    guidance: ['memory', 'guidance'] as const,
    recall: (query: string, superseded: boolean, archived: boolean, skipped: boolean) =>
      ['memory', 'recall', query, superseded, archived, skipped] as const,
    recap: (days: number) => ['memory', 'recap', days] as const,
    doctor: ['memory', 'doctor'] as const,
    briefs: ['memory', 'brief'] as const,
    brief: (query: string, budget: number, handoffs: boolean, exclude: string[]) =>
      ['memory', 'brief', query, budget, handoffs, exclude] as const,
    guidancePlan: (request: object) => ['memory', 'guidance', 'plan', request] as const,
    fix: (finding: string) => ['memory', 'fix', finding] as const,
    handoffs: ['memory', 'handoffs'] as const,
  },
  instructions: {
    all: ['instructions'] as const,
    target: (name: string) => ['instructions', 'target', name] as const,
    shared: ['instructions', 'shared'] as const,
    sharedContent: (name: string) => ['instructions', 'shared', name] as const,
    restorePreview: (name: string, target: string) =>
      ['instructions', 'restore-preview', name, target] as const,
    locationRestorePreview: (name: string, path: string) =>
      ['instructions', 'location-restore-preview', name, path] as const,
    locationRemovePlan: (name: string, path: string) =>
      ['instructions', 'location-remove-plan', name, path] as const,
    assignPreview: (target: string, extras: string[], mode?: string) =>
      ['instructions', 'assign-preview', target, extras, mode] as const,
    modePreview: (name: string, on: { target: string } | { path: string }, mode: string) =>
      ['instructions', 'mode-preview', name, on, mode] as const,
    syncPreview: (name: string, targets: string[]) =>
      ['instructions', 'sync-preview', name, targets] as const,
    project: ['instructions', 'project'] as const,
    convert: (target: string, body: unknown) => ['instructions', 'convert', target, body] as const,
  },
  // Everything under `target-files`, so invalidating a target's list also refreshes its files.
  targetFiles: {
    list: (name: string) => ['target-files', name] as const,
    content: (name: string, path: string) => ['target-files', name, 'content', path] as const,
  },
  mcp: ['mcp'] as const,
  mcpFile: (target: string, project = '') => ['mcp-file', target, project] as const,
  // Under `mcp`, so every MCP change refreshes it too.
  mcpCosts: ['mcp', 'costs'] as const,
  mcpRender: (mutation: string) => ['mcp', 'render', mutation] as const,
  mcpRemovePreview: (project: string | undefined, name: string) =>
    ['mcp-remove-preview', project, name] as const,
  mcpRestorePreview: (id: string) => ['mcp-restore-preview', id] as const,
  mcpImport: (source: string, project?: string) => ['mcp-import', source, project] as const,
  mcpImportPaste: (pasted: string, tomlFrom: unknown) =>
    ['mcp-import-paste', pasted, tomlFrom] as const,
  piExtensions: (name: string) => ['pi-extensions', name] as const,
  // Every Pi target's Extensions tab, which lists the packages Plugins syncs to Pi.
  piExtensionsAll: ['pi-extensions'] as const,
  piExtensionsPreview: (name: string, changes: unknown) =>
    ['pi-extensions-preview', name, changes] as const,
  ompExtensions: (name: string) => ['omp-extensions', name] as const,
  ompExtensionsAll: ['omp-extensions'] as const,
  ompExtensionsPreview: (name: string, revision: string, changes: unknown) =>
    ['omp-extensions-preview', name, revision, changes] as const,
  hooks: ['hooks'] as const,
  hooksCatalog: ['hooks', 'catalog'] as const,
  hooksNative: ['hooks', 'native'] as const,
  hooksNativeFile: (id: string, path: string) => ['hooks', 'native-file', id, path] as const,
  hooksDropPreview: (ids: readonly string[]) => ['hooks-drop-preview', ids] as const,
  hooksBlockPreview: (rule: string) => ['hooks-block-preview', rule] as const,
  // Outside the hooks root: reading session logs is slow, and saving a hook does not change them.
  hooksRuns: ['hooks-runs'] as const,
  hooksImport: (project: string, from: string) => ['hooks', 'import', project, from] as const,
  hooksRender: (mutation: string) => ['hooks', 'render', mutation] as const,
  hooksExternalMatch: (rules: string) => ['hooks', 'external', rules] as const,
  hooksCodexTrustPreview: () => ['hooks-codex-trust-preview'] as const,
  hooksSyncPreview: (project: string, replacing: readonly string[], rows: readonly string[] = []) =>
    ['hooks-sync-preview', project, replacing, rows] as const,
  hooksRemovePreview: (project: string | undefined, name: string) =>
    ['hooks-remove-preview', project, name] as const,
  hooksRestorePreview: (id: string) => ['hooks-restore-preview', id] as const,
  plugins: ['plugins'] as const,
  pluginFiles: (name: string) => ['plugin-files', name] as const,
  pluginFile: (name: string, path: string) => ['plugin-file', name, path] as const,
  pluginDiscover: (...parts: unknown[]) => ['plugin-discover', ...parts] as const,
  // Under `plugins`, so writes refresh inventory and update checks together.
  pluginCheck: ['plugins', 'check'] as const,
  pluginPackages: ['plugins', 'packages'] as const,
  // Not under `plugins`: it hashes every copy, so only the clean-up dialog asks for it.
  pluginCopies: ['plugin-copies'] as const,
  // Unpacked plugins (bundles:). Under `bundles`, so writes refresh the list and update checks together.
  bundles: ['bundles'] as const,
  bundleCheck: ['bundles', 'check'] as const,
  bundleDiscover: (...parts: unknown[]) => ['bundle-discover', ...parts] as const,
  // Not under `bundles`: the dry run must not refetch once the real removal has run.
  bundleRemovePreview: (name: string) => ['bundle-remove-preview', name] as const,
  hubConfig: ['hub-config'] as const,
  // Everything under `hub`, so invalidating `hub.drafts` also refreshes each draft.
  hub: {
    drafts: ['hub', 'drafts'] as const,
    draft: (id: string) => ['hub', 'drafts', id] as const,
    contents: (url: string) => ['hub', 'contents', url] as const,
    refs: (source: string) => ['hub', 'refs', source] as const,
    gitRefs: (source: string) => ['hub', 'git-refs', source] as const,
    candidates: ['hub', 'candidates'] as const,
  },
  preview: (source: string) => ['preview', source] as const,
  extrasDiff: (name?: string) => ['extras-diff', name ?? '__all'] as const,
  analyze: ['analyze'] as const,
  // Under `analyze`, so invalidating that refreshes it too.
  analyzeCachedUsage: ['analyze', 'cached-usage'] as const,
  doctor: ['doctor'] as const,
  skillignore: ['skillignore'] as const,
  agentignore: ['agentignore'] as const,
};

// Stale times per data type
export const staleTimes = {
  overview: 30 * 1000, // 30s — dashboard, refreshed often
  skills: 2 * 60 * 1000, // 2min — large payload
  diff: 30 * 1000, // 30s — fast-changing
  gitStatus: 30 * 1000, // 30s
  log: 30 * 1000, // 30s
  targets: 60 * 1000, // 1min — changes after sync
  version: 5 * 60 * 1000, // 5min — rarely changes
  config: 5 * 60 * 1000, // 5min
  auditRules: 5 * 60 * 1000, // 5min
  backups: 2 * 60 * 1000, // 2min
  trash: 2 * 60 * 1000, // 2min
  audit: 5 * 60 * 1000, // 5min — full audit scan, expensive
  auditSkill: 5 * 60 * 1000, // 5min — per-skill audit, rarely changes
  check: 60 * 1000, // 1min
  pluginCheck: 24 * 60 * 60 * 1000, // 1 day — asks every Agent's CLI and the network; a change or the button checks sooner
  missingConfigEntries: 60 * 1000, // 1min
  syncMatrix: 30 * 1000, // 30s — changes after filter edits
  extras: 30 * 1000, // 30s — fast-changing like diff
  analyze: 2 * 60 * 1000, // 2min — walks every skill file
  doctor: 60 * 1000, // 1min — health checks
  skillignore: 5 * 60 * 1000, // 5min — rarely changes
  agentignore: 5 * 60 * 1000, // 5min — rarely changes
  refs: 5 * 60 * 1000, // 5min — a source's branches and tags (ls-remote)
};
