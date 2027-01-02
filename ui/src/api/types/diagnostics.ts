import type { PathOverlap } from './sync';

export interface VersionCheck {
  autoCheckEnabled?: boolean;
  autoCheckConfigured?: boolean;
  autoCheckEnvOverride?: boolean;
  cliVersion: string;
  cliLatest?: string;
  cliUpdateAvailable: boolean;
  /** The last automatic check got no answer, so no update does not mean up to date. */
  cliCheckFailed?: boolean;
  cliDevMode?: boolean;
  /** Set for a Nix install: the command that updates the CLI, or "" when a Nix configuration provides it. */
  nixUpgradeCommand?: string | null;
  /** Set for a PyPI install: the pip, uv, pipx or pixi command that updates the CLI. */
  pypiUpgradeCommand?: string | null;
  /** Set for a conda package pixi installed: the pixi command that updates the CLI. */
  pixiUpgradeCommand?: string | null;
  skillVersion: string;
  /** .skillignore disables the built-in skill, so sync leaves it out of every target. */
  skillDisabled?: boolean;
  skillLatest?: string;
  skillUpdateAvailable: boolean;
}

// Doctor health check types
export interface DoctorCheck {
  update_available?: boolean;
  name: string;
  /** pending is only streamed, for a check still running in the background. */
  status: 'pass' | 'warning' | 'error' | 'info' | 'pending';
  message: string;
  details?: string[];
  suggestions?: string[];
  /** cross_target_discovery: the overlaps its details describe, one detail line each, last */
  overlaps?: PathOverlap[];
}

export interface DoctorSummary {
  total: number;
  pass: number;
  warnings: number;
  errors: number;
  info: number;
}

export interface DoctorVersion {
  current: string;
  latest?: string;
  update_available: boolean;
  dev_mode?: boolean;
}

export interface DoctorResponse {
  checks: DoctorCheck[];
  summary: DoctorSummary;
  version?: DoctorVersion;
}

// Analyze types
export interface AnalyzeLintIssue {
  rule: string;
  severity: 'error' | 'warning';
  category: string;
  message: string;
}

export interface AnalyzeSkill {
  name: string;
  /** Set when the name to show differs from `name`, e.g. "skill-creator (claude.ai)". */
  display_name?: string;
  description_chars: number;
  description_tokens: number;
  body_chars: number;
  body_tokens: number;
  lint_issues?: AnalyzeLintIssue[];
  /** Lives in the target folder itself, not in the skillshare source. */
  local?: boolean;
  /** Disabled in .skillignore but still exposed by a symlink-mode target. */
  disabled?: boolean;
  path: string;
  is_tracked: boolean;
  targets?: string[];
  description?: string;
  /** Set when the target's tool has usage data; a count of 0 then means "not used". */
  usage?: AnalyzeSkillUsage;
}

/** How often a skill was loaded, read from the tool's session logs on this computer. */
export interface AnalyzeSkillUsage {
  count: number;
  /** Only when the target's `usage.who` is true. */
  by_user?: number;
  by_agent?: number;
  last_used?: string;
  /** Other targets that counted some of these loads too. */
  shared?: string[];
}

export interface AnalyzeTargetUsage {
  /** The window the counts cover. */
  days: number;
  /** True when the counts tell loads the user typed from loads the tool started. */
  who: boolean;
  unused_skills: number;
  unused_tokens: number;
  /** Set for a target that keeps no log, such as universal: the agents whose logs counted it. */
  from?: string[];
  /** Other targets that counted some of the same loads, such as codex and universal, which share ~/.agents/skills. */
  shared?: string[];
}

export interface AnalyzeTarget {
  name: string;
  skill_count: number;
  always_loaded: { chars: number; estimated_tokens: number };
  on_demand_max: { chars: number; estimated_tokens: number };
  skills: AnalyzeSkill[];
  /** Absent when the tool keeps no usage data, or has no session in the window. */
  usage?: AnalyzeTargetUsage;
  /** Each Agent reading this target's folder whose listing is over its own limit, so it hides some descriptions. */
  skill_listing?: AnalyzeSkillListing[];
  /** Each Agent reading this target's folder, with its listing against its limit, over or not. */
  listing_usage?: AnalyzeSkillListing[];
}

/** A target whose skill listing (names and descriptions) is over its Agent's limit. */
export interface AnalyzeSkillListing {
  target: string;
  agent: string;
  /** What listing and limit count: estimated tokens, or characters. */
  unit: 'tokens' | 'chars';
  listing: number;
  limit: number;
  /** Set when the limit is a share of the context window, compared at window tokens. */
  fraction?: number;
  window?: number;
  /** Set when the skills share the limit with other entries; `listing` then includes `pool_tokens`. */
  shared?: boolean;
  /** MCP tool definitions the last live check counted toward a shared limit. */
  pool_tokens?: number;
  /** MCP servers of the target no live check has counted yet. */
  pool_uncounted?: number;
  /** The program whose limit this is, when several read the target's folder. */
  reader?: string;
  /** How the other programs reading the folder list skills, in English. */
  others?: string;
  limit_source: 'default' | 'listing_budget' | 'agent setting';
  overflow: string;
  /** The Agent's own key for the limit, which skills.listing_budget writes. */
  setting?: string;
  /** The target whose folder `target` shares with other Agents. */
  group?: string;
  /** Other targets writing the same folder for the same Agent setting, compared once with this one. */
  also?: string[];
  /**
   * The global target whose skills.listing_budget a global sync writes to `setting`. Unset when the
   * Agent has no setting, when a project target's own skills.listing_budget sets the limit, which
   * only changes the comparison, when the target's budget does not apply because sync refuses or
   * cannot write it, and when a global target's limit is the value already in the Agent's setting.
   */
  budget_target?: string;
}

export interface AnalyzeResponse {
  targets: AnalyzeTarget[];
}
