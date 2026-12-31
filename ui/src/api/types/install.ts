import type { LinkedRepo } from './resources';

export interface HubIndex {
  schemaVersion: number;
  generatedAt: string;
  sourcePath?: string;
  skills: { name: string; description?: string; source?: string }[];
}

export interface SearchResult {
  name: string;
  description: string;
  source: string;
  skill?: string;
  stars: number;
  owner: string;
  repo: string;
  tags?: string[];
  /** Branch or tag the source names; empty or absent means the default branch. */
  ref?: string;
}

export interface SkillPreview {
  name: string;
  description: string;
  license?: string;
  tags?: string[];
  content: string;
  source: string;
  stars: number;
  owner: string;
  repo: string;
}

export interface InstallResult {
  skillName?: string;
  repoName?: string;
  action: string;
  warnings: string[];
  /** What the skills still need to reach teammates of the project. */
  notes?: string[] | null;
  skillCount?: number;
  skills?: string[];
}

export interface DiscoveredSkill {
  name: string;
  path: string;
  description?: string;
  kind?: 'skill' | 'agent';
}

export interface DiscoveredAgent {
  name: string;
  path: string;
  fileName: string;
  kind: 'agent';
}

export interface DiscoverResult {
  needsSelection: boolean;
  skills: DiscoveredSkill[];
  agents: DiscoveredAgent[];
  warnings?: string[];
}

export interface BatchInstallResultItem {
  name: string;
  action?: string;
  warnings?: string[];
  error?: string;
}

export interface BatchInstallResult {
  results: BatchInstallResultItem[];
  summary: string;
  /** What the skills still need to reach teammates of the project. */
  notes?: string[] | null;
}

// Check types
export interface RepoCheckResult {
  name: string;
  status: string;
  behind: number;
  message?: string;
}

export interface SkillCheckResult {
  name: string;
  kind?: 'skill' | 'agent';
  source: string;
  version: string;
  status: string;
  installed_at?: string;
  message?: string;
  /** The branch the remote HEAD points at, for a source that recorded no branch. */
  default_branch?: string;
}

export interface ConfigEntry {
  /** The CLI command that provides it, when it is not approved on this computer. */
  command?: string;
  missingGit?: boolean;
  kind: 'skill' | 'agent';
  name: string;
  source: string;
  tracked: boolean;
  branch?: string;
}

export interface InstallFromConfigResult {
  restoredRepos?: number;
  installed: number;
  installedRepos: number;
  /** The skills in those repos, or the agents when agents were installed. */
  installedRepoSkills: number;
  skipped: number;
  /** Already installed at another path and moved. Each also counts as installed, skipped or failed. */
  moved: number;
  /** What to know about the moves, such as a skill that `.skillignore` now enables. */
  warnings: string[] | null;
  failed: string[];
  /** Why each entry in `failed` was not installed. */
  failures: { name: string; error: string; code?: string }[];
}

/** A skill added to its source repo after the last install or update from it, and not installed. */
export interface NewUpstreamSkill {
  name: string;
  /** The repo's clone URL: what install takes. */
  source: string;
  /** Set when the source is not on its default branch. */
  branch?: string;
  /** The skill's folder in the repo. */
  path: string;
  /** The folder the skills already installed from this source share. */
  into?: string;
}

export interface CheckResult {
  linked_repos?: LinkedRepo[];
  tracked_repos: RepoCheckResult[];
  skills: SkillCheckResult[];
  /** Only a full check reports it: skills added upstream since the last install or update. */
  new_skills?: NewUpstreamSkill[];
  /** Only a full stream check reports agents, each by its path without `.md`. */
  agents?: SkillCheckResult[];
}

// Hub saved config types
export interface HubSavedEntry {
  label: string;
  url: string;
  builtIn?: boolean;
}

export interface HubConfigResponse {
  hubs: HubSavedEntry[];
  default: string;
}
