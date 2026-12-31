import type { InvalidateQueryFilters, QueryClient, QueryKey } from '@tanstack/react-query';

import { queryKeys as k } from './queryKeys';

const keys = (...list: QueryKey[]): InvalidateQueryFilters[] =>
  list.map((queryKey) => ({ queryKey }));

/**
 * Everything read from the skills themselves: the list, what they cost on the Context page and
 * each one's audit. The list is a large payload: add this to an event only when the skills really change.
 */
const skills = [k.skills.all, k.analyze, k.audit.skills, k.cliSkills];
/** Everything that shows a target's config or its effect. */
const targets = [k.targets.all, k.projects, k.config, k.overview, k.diff(), k.syncMatrix()];
const sourceLinks = [...skills, k.overview, k.config, k.diff(), k.syncMatrix(), k.versionCheck];
const ignoreFile = [k.diff(), k.overview, ...skills, k.doctor];
/** The unpacked plugins and what they own, without their update check, which fetches every source. */
const bundleList: InvalidateQueryFilters = { queryKey: k.bundles, exact: true };
/** What the Agents report about plugins, without the update check that also sits under `plugins`. */
const pluginReads = (): InvalidateQueryFilters[] => [
  { queryKey: k.plugins, exact: true },
  ...keys(k.pluginPackages, k.config, k.piExtensionsAll, k.ompExtensionsAll),
];
/** What shows config.yaml or something derived from it. */
const configReads = (): InvalidateQueryFilters[] => [
  bundleList,
  ...keys(
    k.fileBackups.all,
    k.plugins,
    k.updatePolicy,
    k.versionCheck,
    k.config,
    k.audit.compiled,
    k.mcp,
    k.overview,
    k.targets.all,
    k.projects,
    ...skills,
    k.extras,
    k.extrasDiff(),
    k.diff(),
    k.syncMatrix(),
    k.doctor,
    k.instructions.all,
    k.memory.all,
  ),
];

/**
 * What each event makes stale. A mutation names what happened; the queries to refetch are listed here, once.
 * `skills.all` is a large payload: add it to an event only when the list really changes.
 * `syncMatrixAll` and `diffAll` are prefixes that reach every target; `syncMatrix()` and `diff()` are the all-targets query only.
 */
const events = {
  // Skills and agents
  // Doctor reports skills installed twice, so events that add, remove or disable a skill refresh it.
  skillsChanged: () => keys(...skills, k.overview, k.diff(), k.versionCheck, k.doctor),
  // A project's config.yaml declares the branch, so the config editor reloads too.
  skillBranchSwitched: () => keys(...skills, k.overview, k.diff(), k.config),
  // The list shows frontmatter (description, manual only), so an edit refreshes it too.
  skillEdited: (name: string) => keys(...skills, k.skills.detail(name)),
  // The version card reads the built-in skill and .skillignore from the source, so events that add, remove or disable a skill refresh it.
  installDialogClosed: () => keys(...skills, k.versionCheck, k.doctor),
  reposChanged: () => keys(k.overview, ...skills, k.trash, k.missingConfigEntries, k.doctor),
  skillsMoved: () =>
    keys(...skills, k.overview, k.syncMatrixAll, k.diff(), k.versionCheck, k.doctor),
  // An unpacked plugin's skill can be uninstalled or restored, which changes what the plugin owns.
  skillsUninstalled: () => [
    ...keys(...skills, k.overview, k.trash, k.syncMatrixAll, k.diff(), k.versionCheck, k.doctor),
    bundleList,
  ],
  trashChanged: () => [
    ...keys(k.trash, ...skills, k.syncMatrixAll, k.versionCheck, k.doctor),
    bundleList,
  ],
  skillSyncChanged: () => keys(...skills, k.syncMatrixAll, k.versionCheck),
  // Disabling a skill or agent writes its ignore file, which the config editor shows.
  skillsToggled: () =>
    keys(
      ...skills,
      k.syncMatrixAll,
      k.overview,
      k.versionCheck,
      k.doctor,
      k.skillignore,
      k.agentignore,
    ),
  skillTargetFilterChanged: () =>
    keys(k.targets.all, k.config, k.syncMatrixAll, k.diffAll, k.analyze),
  skillProjectFilterChanged: () =>
    keys(k.projects, k.targets.all, k.config, k.syncMatrixAll, k.diffAll, k.analyze),
  sourceLinked: () => keys(...sourceLinks),
  sourceUnlinked: () => keys(...sourceLinks, k.trash, k.missingConfigEntries),
  collected: (target?: string) =>
    keys(
      ...skills,
      k.overview,
      k.targets.all,
      k.diff(),
      k.syncMatrix(),
      k.collectScan(target),
      k.versionCheck,
    ),
  configInstalled: () =>
    keys(k.missingConfigEntries, ...skills, k.overview, k.syncMatrixAll, k.diff(), k.versionCheck),

  // Targets, projects and sync
  // Filters and skills on or off change what a target lists, which the listing usage counts.
  targetsChanged: () => keys(...targets, k.instructions.all, k.analyze),
  // A sync changes what each target lists and writes or removes the Agents' listing settings.
  synced: () => keys(k.targets.all, k.overview, k.diff(), k.analyze),
  // The listing budget moves the limit the Context page compares against.
  listingBudgetChanged: () => keys(...targets, k.instructions.all, k.analyze),
  syncRan: () => keys(...targets, k.extrasDiff(), k.extras, k.mcp, k.hooks, k.logAll, k.analyze),
  projectSynced: () =>
    keys(...targets, k.extrasDiff(), k.extras, k.mcp, k.hooks, k.logAll, k.analyze),
  projectChanged: () => keys(...targets, k.extrasDiff(), k.extras, k.mcp, k.hooks),
  projectAdded: () => keys(...targets, k.extrasDiff(), k.extras, k.mcp, k.hooks),
  targetFilesChanged: (target: string) => keys(k.targetFiles.list(target)),
  // Only the list: the removed file's content query is still mounted and would fetch again.
  targetFileRemoved: (target: string): InvalidateQueryFilters[] => [
    { queryKey: k.targetFiles.list(target), exact: true },
  ],

  // Config
  configSaved: configReads,
  updatePolicyChanged: () => keys(k.versionCheck, k.doctor),
  settingsSaved: () => keys(k.updatePolicy, k.config, k.versionCheck, k.doctor),
  skillignoreSaved: () => keys(k.skillignore, ...ignoreFile, k.versionCheck),
  agentignoreSaved: () => keys(k.agentignore, ...ignoreFile),
  extensionsChanged: () => keys(k.extensions, k.extrasExtensions),
  auditRulesChanged: () => keys(k.audit.rules, k.audit.compiled, k.audit.skills),
  // The full scans are scored against the policy too. The Audit page runs the one it shows
  // again itself; other pages call clearAuditCache.
  auditPolicyChanged: () => keys(k.audit.compiled, k.audit.skills, k.config, k.doctor, k.logAll),
  // Not the full scan: the Audit page runs that again itself and shows the old one meanwhile.
  auditFindingAccepted: () => keys(k.audit.skills, k.logAll),

  // Extras, instructions and memory
  extrasChanged: () => keys(k.extras, k.extrasDiff(), k.config, k.overview, k.memory.all),
  // A project's extras also count in the project list and in its health.
  projectExtrasChanged: () => keys(k.extras, k.extrasDiff(), k.projects, k.config, k.overview),
  instructionsChanged: () =>
    keys(k.instructions.all, k.extras, k.extrasDiff(), k.config, k.memory.all),
  // Restoring a version can rewrite config.yaml, or a skill or agent file.
  managedFilesChanged: () => [...configReads(), ...keys(k.skills.files)],
  memoryNotesChanged: () => keys(k.memory.all, k.extras, k.fileBackups.all),
  memoryRefreshed: () => keys(k.memory.all),
  // A brief can list the open handoffs, and deleting one backs it up. Notes stay as they are.
  memoryHandoffsChanged: () => keys(k.memory.handoffs, k.memory.briefs, k.fileBackups.all),

  // MCP, hooks and plugins
  // The MCP page tags a server with the unpacked plugin that owns it.
  mcpChanged: () => [...keys(k.mcp, k.config), bundleList],
  mcpSynced: () => keys(k.mcp, k.logAll),
  mcpRestored: () => keys(k.mcp),
  // A live check records each server's tool token count.
  mcpToolsCounted: () => keys(k.mcpCosts),
  hooksChanged: () => keys(k.hooks, k.config),
  hooksSynced: () => keys(k.hooks, k.logAll),
  hooksRestored: () => keys(k.hooks),
  pluginsChanged: () => keys(k.plugins, k.config, k.piExtensionsAll, k.ompExtensionsAll),
  // An unpacked plugin writes skills, mcp.servers and bundles:, and its removals go to the trash.
  bundlesChanged: () =>
    keys(
      k.bundles,
      ...skills,
      k.mcp,
      k.config,
      k.overview,
      k.diff(),
      k.syncMatrixAll,
      k.trash,
      k.doctor,
    ),
  // Turning an Agent on or off moves no source or version, so the update check (also under `plugins`) stands.
  pluginTargetsToggled: () => pluginReads(),
  // The Tools panel asks the Agents again; checking for updates is the header button's job.
  pluginAgentsRefreshed: () => [...pluginReads(), ...keys(k.targets.available)],
  piExtensionsStale: (target: string) => keys(k.piExtensions(target)),
  piExtensionsChanged: (target: string) => keys(k.piExtensions(target), k.plugins),
  ompExtensionsStale: (target: string) => keys(k.ompExtensions(target)),
  ompExtensionsChanged: (target: string) => keys(k.ompExtensions(target), k.plugins),

  // Backups, logs, git and the app itself
  backupsChanged: () => keys(k.backups),
  fileBackupsChanged: () => keys(k.fileBackups.all),
  backupLimitsSaved: () => keys(k.backups, k.config),
  backupRestored: () => keys(k.backups, k.targets.all),
  logsCleared: () => keys(k.logAll, k.logStatsAll),
  gitFetched: () => keys(k.gitStatus),
  gitChanged: () => [
    bundleList,
    ...keys(
      k.gitStatus,
      k.gitBranches,
      ...skills,
      k.overview,
      k.config,
      k.skillignore,
      k.agentignore,
      k.targets.all,
      k.diff(),
      k.versionCheck,
    ),
  ],
  // Root scope can change any of the source resources shown elsewhere.
  sourceDiscarded: (): InvalidateQueryFilters[] => [{}],
  appUpgraded: () => keys(k.versionCheck),

  hubAdded: () => keys(k.hubConfig),
  // Hub drafts: the list only, since each draft's query sits under it and is written directly.
  hubDraftsChanged: (): InvalidateQueryFilters[] => [{ queryKey: k.hub.drafts, exact: true }],
  hubDraftReverted: (id: string) => keys(k.hub.draft(id)),
};

export type QueryEvent = keyof typeof events;

/** Mark what `event` made stale and refetch the queries on screen. Resolves when those refetches finish. */
export function invalidate<E extends QueryEvent>(
  queryClient: QueryClient,
  event: E,
  ...args: Parameters<(typeof events)[E]>
) {
  const filters = (events[event] as (...a: unknown[]) => InvalidateQueryFilters[])(...args);
  return Promise.all(filters.map((f) => queryClient.invalidateQueries(f)));
}
