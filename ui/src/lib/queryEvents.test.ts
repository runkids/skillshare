import { QueryClient } from '@tanstack/react-query';
import { expect, it } from 'vitest';

import { invalidate, type QueryEvent } from './queryEvents';
import { queryKeys as k } from './queryKeys';

// One cached query per label. Several sit under another key, or beside it for a second target,
// to show which events reach them by prefix.
const cached = {
  overview: k.overview,
  version: k.versionCheck,
  policy: k.updatePolicy,
  skills: k.skills.all,
  skill: k.skills.detailOfKind('a', 'skill'),
  skillFile: k.skills.file('a', 'references/guide.md'),
  targets: k.targets.all,
  targetsAvailable: k.targets.available,
  projects: k.projects,
  diff: k.diff(),
  diffClaude: k.diff('claude'),
  collectScan: k.collectScanScope(undefined, 'global'),
  collectScanClaude: k.collectScanScope('claude', 'global'),
  backups: k.backups,
  fileBackups: k.fileBackups.versions('/a'),
  trash: k.trash,
  gitStatus: k.gitStatus,
  gitBranches: k.gitBranches,
  auditRules: k.audit.rules,
  auditSkill: k.audit.skillOfKind('a', 'skill'),
  auditCompiled: k.audit.compiled,
  log: k.log('ops', 10),
  logStats: k.logStats('ops'),
  config: k.config,
  missingConfigEntries: k.missingConfigEntries,
  syncMatrix: k.syncMatrix(),
  syncMatrixClaude: k.syncMatrix('claude'),
  extras: k.extras,
  extrasExtensions: k.extrasExtensions,
  extensions: k.extensions,
  extrasDiff: k.extrasDiff(),
  memory: k.memory.list,
  memoryOverview: k.memory.overview,
  memoryRecall: k.memory.recall('docker', false, false, false),
  memoryDoctor: k.memory.doctor,
  memoryBrief: k.memory.brief('docker', 2000, true, []),
  memoryHandoffs: k.memory.handoffs,
  instructions: k.instructions.shared,
  targetFiles: k.targetFiles.list('claude'),
  targetFile: k.targetFiles.content('claude', 'a.md'),
  targetFilesCodex: k.targetFiles.list('codex'),
  mcp: k.mcp,
  mcpRender: k.mcpRender('{}'),
  mcpCosts: k.mcpCosts,
  pi: k.piExtensions('pi'),
  pi2: k.piExtensions('pi2'),
  omp: k.ompExtensions('omp'),
  hooks: k.hooks,
  hooksCatalog: k.hooksCatalog,
  plugins: k.plugins,
  pluginPackages: k.pluginPackages,
  pluginCheck: k.pluginCheck,
  bundles: k.bundles,
  bundleCheck: k.bundleCheck,
  hubConfig: k.hubConfig,
  hubDrafts: k.hub.drafts,
  hubDraft1: k.hub.draft('1'),
  hubDraft2: k.hub.draft('2'),
  doctor: k.doctor,
  analyze: k.analyze,
  skillignore: k.skillignore,
  agentignore: k.agentignore,
};
type Label = keyof typeof cached;

const S: Label[] = ['skills', 'skill', 'analyze', 'auditSkill'];
const T: Label[] = ['targets', 'targetsAvailable'];
const X: Label[] = ['extras', 'extrasExtensions'];
const N: Label[] = [
  'memory',
  'memoryOverview',
  'memoryRecall',
  'memoryDoctor',
  'memoryBrief',
  'memoryHandoffs',
];
const M: Label[] = ['mcp', 'mcpRender', 'mcpCosts'];
const H: Label[] = ['hooks', 'hooksCatalog'];
const P: Label[] = ['plugins', 'pluginPackages', 'pluginCheck'];
const SM: Label[] = ['syncMatrix', 'syncMatrixClaude'];
const TARGETS: Label[] = [...T, 'projects', 'config', 'overview', 'diff', 'syncMatrix'];
const CONFIG_READS: Label[] = [
  'bundles',
  ...P,
  'policy',
  'version',
  'config',
  'auditCompiled',
  ...M,
  'overview',
  ...T,
  'projects',
  ...S,
  ...X,
  'extrasDiff',
  'diff',
  'syncMatrix',
  'doctor',
  'instructions',
  ...N,
  'fileBackups',
];

const stale: Record<QueryEvent, Label[] | { args: string[]; stale: Label[] }> = {
  skillsChanged: [...S, 'overview', 'diff', 'version', 'doctor'],
  skillBranchSwitched: [...S, 'overview', 'diff', 'config'],
  skillEdited: { args: ['a'], stale: S },
  installDialogClosed: [...S, 'version', 'doctor'],
  reposChanged: [...S, 'overview', 'trash', 'missingConfigEntries', 'doctor'],
  skillsMoved: [...S, 'overview', ...SM, 'diff', 'version', 'doctor'],
  skillsUninstalled: [...S, 'overview', 'trash', ...SM, 'diff', 'version', 'doctor', 'bundles'],
  trashChanged: ['trash', ...S, ...SM, 'version', 'doctor', 'bundles'],
  skillSyncChanged: [...S, ...SM, 'version'],
  skillsToggled: [...S, ...SM, 'overview', 'version', 'doctor', 'skillignore', 'agentignore'],
  skillTargetFilterChanged: [...T, 'config', ...SM, 'diff', 'diffClaude', 'analyze'],
  skillProjectFilterChanged: ['projects', ...T, 'config', ...SM, 'diff', 'diffClaude', 'analyze'],
  sourceLinked: [...S, 'overview', 'config', 'diff', 'syncMatrix', 'version'],
  sourceUnlinked: [
    ...S,
    'overview',
    'config',
    'diff',
    'syncMatrix',
    'trash',
    'missingConfigEntries',
    'version',
  ],
  collected: {
    args: ['claude'],
    stale: [...S, 'overview', ...T, 'diff', 'syncMatrix', 'collectScanClaude', 'version'],
  },
  configInstalled: ['missingConfigEntries', ...S, 'overview', ...SM, 'diff', 'version'],

  targetsChanged: [...TARGETS, 'instructions', 'analyze'],
  listingBudgetChanged: [...TARGETS, 'instructions', 'analyze'],
  synced: [...T, 'overview', 'diff', 'analyze'],
  syncRan: [...TARGETS, 'extrasDiff', ...X, ...M, ...H, 'log', 'analyze'],
  projectSynced: [...TARGETS, 'extrasDiff', ...X, ...M, ...H, 'log', 'analyze'],
  projectChanged: [...TARGETS, 'extrasDiff', ...X, ...M, ...H],
  projectAdded: [...TARGETS, 'extrasDiff', ...X, ...M, ...H],
  targetFilesChanged: { args: ['claude'], stale: ['targetFiles', 'targetFile'] },
  targetFileRemoved: { args: ['claude'], stale: ['targetFiles'] },

  configSaved: CONFIG_READS,
  updatePolicyChanged: ['version', 'doctor'],
  settingsSaved: ['policy', 'config', 'version', 'doctor'],
  skillignoreSaved: ['skillignore', 'diff', 'overview', ...S, 'doctor', 'version'],
  agentignoreSaved: ['agentignore', 'diff', 'overview', ...S, 'doctor'],
  extensionsChanged: ['extensions', 'extrasExtensions'],
  auditRulesChanged: ['auditRules', 'auditCompiled', 'auditSkill'],
  auditPolicyChanged: ['auditCompiled', 'auditSkill', 'config', 'doctor', 'log'],
  auditFindingAccepted: ['auditSkill', 'log'],

  extrasChanged: [...X, 'extrasDiff', 'config', 'overview', ...N],
  projectExtrasChanged: [...X, 'extrasDiff', 'projects', 'config', 'overview'],
  instructionsChanged: ['instructions', ...X, 'extrasDiff', 'config', ...N],
  managedFilesChanged: [...CONFIG_READS, 'skillFile'],
  memoryNotesChanged: [...N, ...X, 'fileBackups'],
  memoryRefreshed: N,
  memoryHandoffsChanged: ['fileBackups', 'memoryHandoffs', 'memoryBrief'],

  mcpChanged: [...M, 'config', 'bundles'],
  mcpSynced: [...M, 'log'],
  mcpToolsCounted: ['mcpCosts'],
  mcpRestored: M,
  hooksChanged: [...H, 'config'],
  hooksSynced: [...H, 'log'],
  hooksRestored: H,
  pluginsChanged: [...P, 'config', 'pi', 'pi2', 'omp'],
  bundlesChanged: [
    'bundles',
    'bundleCheck',
    ...S,
    ...M,
    'config',
    'overview',
    'diff',
    ...SM,
    'trash',
    'doctor',
  ],
  pluginTargetsToggled: ['plugins', 'pluginPackages', 'config', 'pi', 'pi2', 'omp'],
  pluginAgentsRefreshed: [
    'targetsAvailable',
    'plugins',
    'pluginPackages',
    'config',
    'pi',
    'pi2',
    'omp',
  ],
  piExtensionsStale: { args: ['pi'], stale: ['pi'] },
  piExtensionsChanged: { args: ['pi'], stale: ['pi', ...P] },
  ompExtensionsStale: { args: ['omp'], stale: ['omp'] },
  ompExtensionsChanged: { args: ['omp'], stale: ['omp', ...P] },

  backupsChanged: ['backups'],
  fileBackupsChanged: ['fileBackups'],
  backupLimitsSaved: ['backups', 'config'],
  backupRestored: ['backups', ...T],
  logsCleared: ['log', 'logStats'],
  gitFetched: ['gitStatus'],
  gitChanged: [
    'gitStatus',
    'gitBranches',
    ...S,
    'overview',
    'config',
    'skillignore',
    'agentignore',
    ...T,
    'diff',
    'version',
    'bundles',
  ],
  sourceDiscarded: Object.keys(cached) as Label[],
  appUpgraded: ['version'],

  hubAdded: ['hubConfig'],
  hubDraftsChanged: ['hubDrafts'],
  hubDraftReverted: { args: ['1'], stale: ['hubDraft1'] },
};

it.each(Object.entries(stale))('%s makes exactly its queries stale', async (event, want) => {
  const client = new QueryClient();
  for (const key of Object.values(cached)) client.setQueryData(key, 1);
  const { args, stale: labels } = Array.isArray(want) ? { args: [], stale: want } : want;

  await (invalidate as (c: QueryClient, e: string, ...a: string[]) => Promise<unknown>)(
    client,
    event,
    ...args,
  );

  const got = (Object.keys(cached) as Label[]).filter(
    (label) => client.getQueryState(cached[label])?.isInvalidated,
  );
  expect(got.sort()).toEqual([...labels].sort());
});
