import { http } from './http';
import type { MCPServer } from './mcp';

/**
 * Unpacked plugins: an Agent Plugin's chosen skills and MCP servers, added to the
 * Skills and MCP lists as ordinary items and kept under `bundles:` in config.yaml.
 * Mirrors `internal/bundle/model.go`.
 */

/** Exactly one of include or exclude is set. `exclude: []` takes everything, new upstream items included. */
export interface BundleSelection {
  include?: string[];
  exclude?: string[];
}
export interface BundleMCPSelection extends BundleSelection {
  /** Agents the servers sync to; omitted means the MCP defaults. */
  targets?: string[];
}

export interface Bundle {
  name: string;
  source: string;
  sourceRef?: string;
  plugin?: string;
  into?: string;
  skills?: BundleSelection;
  mcp?: BundleMCPSelection;
}

export interface BundleSkillItem {
  name: string;
  description?: string;
  relPath: string;
  /** The plugin's MCP servers this skill's SKILL.md names: a guess, since the spec has no field for it. */
  mentions?: string[];
}
export interface BundleMCPItem {
  name: string;
  server: MCPServer;
  warnings?: string[];
}
/** A part of the plugin that is not unpacked: hooks, commands, agents, a server that needs the plugin's files. */
export interface BundleSkippedItem {
  kind: string;
  name: string;
  reason: string;
}
export interface BundlePluginInfo {
  name: string;
  version?: string;
  description?: string;
  path: string;
  skills: BundleSkillItem[];
  mcpServers: BundleMCPItem[];
  skipped?: BundleSkippedItem[];
  /** Set when the plugin cannot be unpacked. */
  problem?: string;
  /** The sentence the dashboard translates for `problem`, which stays the English fallback. */
  problemKey?: string;
}
export interface BundleDiscovery {
  source: string;
  sourceRef?: string;
  commit?: string;
  plugins: BundlePluginInfo[];
  warnings?: string[];
  /** With `bundle` asked: its plugin's servers it already owns, adopted ones included (no state on a fresh clone). */
  owned?: string[];
}

export type BundleItemAction =
  | 'install'
  | 'update'
  | 'remove'
  | 'up_to_date'
  | 'skipped'
  | 'blocked'
  | 'modified'
  | 'conflict';
export interface BundleItem {
  kind: 'skill' | 'mcp';
  /** The skill's path in the skills source, or the server's name. */
  name: string;
  action: BundleItemAction;
  reason?: string;
  details?: string[];
  /** A server that changes, or that an update adds, which waits for confirmMcp. */
  confirm?: boolean;
}

export interface BundleState {
  commit?: string;
  version?: string;
  skills?: string[];
  mcps?: Record<string, string>;
  /** Every skill the plugin offered at its last unpack or update, added or not. */
  knownSkills?: string[];
}
export interface BundleListItem {
  bundle: Bundle;
  state: BundleState;
  /** The same plugin is also installed as a plugin (plugins:). */
  nativeCoexists?: boolean;
  installedSkills: string[];
  installedMcps: string[];
}

export type BundleCheckStatus =
  | 'up_to_date'
  | 'update_available'
  | 'conflict'
  | 'modified'
  | 'error';
export interface BundleCheckResult {
  name: string;
  source: string;
  plugin?: string;
  status: BundleCheckStatus;
  currentVersion?: string;
  latestVersion?: string;
  currentCommit?: string;
  latestCommit?: string;
  items?: BundleItem[];
  newSkills?: string[];
  newMcps?: string[];
  warnings?: string[];
  error?: string;
}

export interface BundleUnpackResult {
  bundle: Bundle;
  version?: string;
  commit?: string;
  dryRun?: boolean;
  items: BundleItem[];
  skipped?: BundleSkippedItem[];
  warnings?: string[];
}
export interface BundleUpdateResult {
  name: string;
  /** needs_confirm: servers would be added or changed; nothing was written. */
  status: 'updated' | 'up_to_date' | 'skipped' | 'needs_confirm' | 'security_blocked' | 'failed';
  version?: string;
  /** The commit this update fetched: what accepting its findings is bound to. */
  latestCommit?: string;
  items?: BundleItem[];
  warnings?: string[];
  error?: string;
}
export interface BundleRemoveResult {
  name: string;
  dryRun?: boolean;
  items: BundleItem[];
  warnings?: string[];
}

/** What `skillshare plugin unpack` takes, without --force or --skip-audit. */
export interface BundleRequest {
  source: string;
  sourceRef?: string;
  plugin?: string;
  name?: string;
  into?: string;
  skills?: BundleSelection;
  mcp?: BundleMCPSelection;
  /** "Add anyway": accept the audit findings shown for `commit`; the server refuses another commit. */
  acceptAudit?: boolean;
  /** Apply after Review: the changes to what servers run, as shown for `commit`. */
  confirmMcp?: boolean;
  commit?: string;
}

/** What an update accepts after it stopped: the findings or server changes shown for `commit`. */
export interface BundleUpdateAccept {
  acceptAudit?: boolean;
  confirmMcp?: boolean;
  commit?: string;
}

/** A write answers with its result and its failure together: a blocked unpack still lists what the audit stopped. */
export interface BundleOutcome<T> {
  result: T | null;
  failure: string;
}

export const bundlesApi = {
  list: () => http.get<{ bundles: BundleListItem[] }>('/bundles'),
  check: () => http.get<{ results: BundleCheckResult[] }>('/bundles/check'),
  discover: (source: string, sourceRef?: string, bundle?: string) =>
    http.post<BundleDiscovery>('/bundles/discover', { source, sourceRef, bundle }),
  /** Plans the unpack without writing. The audit runs on apply, before anything is written. */
  preview: (request: BundleRequest) =>
    http.post<BundleOutcome<BundleUnpackResult>>('/bundles/preview', request),
  apply: (request: BundleRequest) =>
    http.post<BundleOutcome<BundleUnpackResult>>('/bundles/apply', request),
  update: (name: string, accept: BundleUpdateAccept = {}) =>
    http.post<BundleOutcome<BundleUpdateResult>>(
      `/bundles/${encodeURIComponent(name)}/update`,
      accept,
    ),
  remove: (name: string, dryRun = false) =>
    http.post<BundleOutcome<BundleRemoveResult>>(`/bundles/${encodeURIComponent(name)}/remove`, {
      dryRun,
    }),
};
