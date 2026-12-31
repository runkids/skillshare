export interface SyncMatrixEntry {
  skill: string;
  target: string;
  status: 'synced' | 'excluded' | 'not_included' | 'skill_target_mismatch' | 'skipped' | 'na';
  reason: string;
  reasonCode?: string;
  reasonParams?: Record<string, string>;
  kind?: 'skill' | 'agent';
}

export interface SyncResult {
  target: string;
  linked: string[];
  updated: string[];
  skipped: string[];
  pruned: string[];
  dir_created?: string;
}

export interface IgnoreSources {
  ignored_count: number;
  ignored_skills: string[];
  ignore_root: string;
  ignore_repos: string[];
  agent_ignore_root?: string;
  agent_ignored_count?: number;
  agent_ignored_skills?: string[];
}

export interface ContextCostGroup {
  targets: string[];
  always_loaded_tokens: number;
  on_demand_tokens: number;
}

export interface ContextCostOffender {
  name: string;
  tokens: number;
}

export interface ContextCostWarning {
  type: 'always_loaded' | 'on_demand';
  target: string;
  actual: number;
  budget: number;
  top_offenders: ContextCostOffender[];
  /** Skills of the target not loaded lately; set when the last analyze counted them. */
  unused?: { days: number; unused_skills: number; unused_tokens: number };
}

export interface ContextCost {
  groups: ContextCostGroup[];
  warnings?: ContextCostWarning[];
}

export function formatTokenK(n: number): string {
  if (n < 1000) return String(n);
  return (n / 1000).toFixed(1) + 'K';
}

/** A target that failed to sync while the others went ahead. */
export interface SyncTargetFailure {
  target: string;
  /** 'config': the target's settings are invalid, so it was skipped */
  part: 'skill' | 'agent' | 'config';
  error: string;
  /** The same text as its entry in warnings */
  message: string;
  /** A symlink points elsewhere; Force replaces it */
  conflict?: boolean;
  /** The target kept its own edits; Force discards them */
  local_edits?: boolean;
}

export interface SyncResponse extends IgnoreSources {
  results: SyncResult[];
  warnings?: string[];
  /** Targets whose include filter selects no skill */
  unmatched?: UnmatchedInclude[];
  shared_names?: SharedName[] | null;
  failed?: SyncTargetFailure[];
  folder_conflicts?: FolderConflict[];
  /** How targets' skills folders overlap: who reads whose folder, or who shares one. */
  path_overlaps?: PathOverlap[] | null;
  context_cost?: ContextCost;
  /** Agent settings that hold skill listing limits, when the sync planned or made changes to them. */
  listing_settings?: ListingSettings;
}

/** The native keys a sync writes skill listing limits to. */
export interface ListingSettings {
  changes: ListingChange[];
  /** False for a dry run, and for a run that failed before writing. */
  applied: boolean;
}

export interface ListingChange {
  targets: string[];
  file: string;
  key: string;
  /** conflict is also reported in `warnings`. */
  action: 'add' | 'update' | 'remove' | 'unchanged' | 'conflict';
  value?: string;
  current?: string;
}

/** A target whose include filter selects no skill. */
export interface UnmatchedInclude {
  target: string;
  /** The project folder of a project target (`project@tool`) */
  root?: string;
  patterns: string[];
  /** Source path names the patterns likely meant */
  suggestions?: string[];
  /** No include pattern selects anything, so the target gets no skills */
  all: boolean;
}

/** A name skills share on a target, so they sync under their full path names. */
export interface SharedName {
  target: string;
  name: string;
  paths: string[];
  /** Their SKILL.md names match, so a tool that loads skills by name may load only one */
  same_name: boolean;
}

/** A target that also reads a folder other targets sync to, or (no scanner) targets syncing to one folder. */
export interface PathOverlap {
  scanner?: string;
  targets: string[];
  path: string;
  /** What scanner loads from path that is not synced to it */
  skills?: string[];
  /** The skills it loads from there cannot be told */
  unknown?: boolean;
  /** Targets sharing path: one that syncs every skill the others do there */
  keep?: string;
  /** scanner loses no skill with its skill sync off */
  turn_off_skills?: boolean;
  /** Doctor only: an environment variable that makes scanner's tool skip path */
  skip_var?: string;
}

/** A skills folder two or more targets sync into with different settings, so each sync undoes the other. */
export interface FolderConflict {
  path: string;
  targets: string[];
  /** The target to keep syncing skills */
  keep: string;
  /** The targets to stop syncing skills for */
  stop: string[];
  /** keep is a target of a project that declares no skills: it only prunes the folder */
  keep_writes_no_skills?: boolean;
}

export interface DiffTarget {
  target: string;
  warnings?: string[];
  items: {
    skill: string;
    action: string;
    reason?: string;
    kind?: 'skill' | 'agent';
    /** The agent's file in the source, when `skill` names its converted file instead. */
    source?: string;
    /** A "local" item that is another tool's skill: listed, but collect leaves it. */
    foreign?: boolean;
  }[];
  skippedCount?: number;
  /** How many of skippedCount break naming rules */
  namingSkippedCount?: number;
  sharedNameSkippedCount?: number;
}
