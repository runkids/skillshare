export interface TrackedRepo {
  name: string;
  skillCount: number;
  variantCount: number;
  dirty: boolean;
  noCheckout?: boolean;
  /** The branch the repo records. */
  trackedBranch?: string;
  /** The checkout, set only when it differs from trackedBranch ("HEAD" when detached); update skips the repo. */
  branch?: string;
}

export interface Overview {
  source: string;
  agentsSource?: string;
  extrasSource?: string;
  skillCount: number;
  variantCount: number;
  agentCount: number;
  topLevelCount: number;
  targetCount: number;
  mode: string;
  version: string;
  trackedRepos: TrackedRepo[];
  isProjectMode: boolean;
  projectRoot?: string;
  /** That folder for a text that is copied. Empty when its name looks like a credential. */
  projectLabel?: string;
  /** Folder holding config.yaml */
  configDir: string;
}

export interface LinkedRepo {
  name: string;
  target: string;
}

export interface FolderInstall {
  /** Relative to the source. */
  path: string;
  source: string;
  type?: string;
  repoUrl?: string;
  branch?: string;
  version?: string;
}

export interface Skill {
  name: string;
  kind: 'skill' | 'agent';
  flatName: string;
  relPath: string;
  sourcePath: string;
  /** First-level source link followed by the current policy, and its resolved target. */
  linkName?: string;
  linkTarget?: string;
  isInRepo: boolean;
  /** Tracked repo root relative to the source (`_team`, or `org/_team` when installed with --into). */
  repoPath?: string;
  targets?: string[];
  installedAt?: string;
  source?: string;
  type?: string;
  repoUrl?: string;
  /** repoUrl in the form every clone URL of the repository shares (`github.com/o/r`). */
  repoKey?: string;
  version?: string;
  disabled?: boolean;
  /** disable-model-invocation: invocable by name, never loaded by the model on its own. */
  manualOnly?: boolean;
  /** Frontmatter description from the source file. */
  description?: string;
  /** Frontmatter `metadata.version` as written; `version` is the installed commit. */
  metadataVersion?: string;
  /** The program whose own installer, or public repository, provides the skill. */
  cli?: { id?: string; label: string };
  /** The folder of skills this one was installed with; it is checked and updated as one. */
  folderInstall?: FolderInstall;
  branch?: string;
  /** The unpacked plugin (bundles: entry) that owns this skill; it updates and is removed with that plugin. */
  bundle?: string;
}

/** One installed copy of a skill installed more than once from the same source. */
export interface DuplicateCopy {
  relPath: string;
  flatName: string;
  /** Source folder holding the copy; absent at the top level. */
  folder?: string;
  installedAt?: string;
  /** The branch it was installed from; absent for the default branch. */
  branch?: string;
}

/** A skill installed more than once from one repository and path (#1201). */
export interface DuplicateSet {
  /** The repository without scheme or `.git`, such as github.com/o/r. */
  repo: string;
  repoUrl: string;
  /** The skill's path in the repository, `.` for its root. */
  subdir: string;
  /** The copy the CLI suggests keeping comes first. */
  copies: DuplicateCopy[];
  /** The copies' files are not identical. */
  differ: boolean;
}

export interface SourceLink {
  name: string;
  target: string;
  available?: boolean;
  warning?: string;
}

export interface SkillPattern {
  name: string;
  description: string;
  scaffoldDirs: string[];
}

export interface SkillCategory {
  key: string;
  label: string;
}

export interface TemplatesResponse {
  patterns: SkillPattern[];
  categories: SkillCategory[];
}

export interface CreateSkillRequest {
  name: string;
  pattern: string;
  category?: string;
  description?: string;
  /** Folder under the source to create the skill in */
  into?: string;
  scaffoldDirs?: string[];
}

export interface CreateSkillResponse {
  skill: {
    name: string;
    flatName: string;
    relPath: string;
    sourcePath: string;
  };
  createdFiles: string[];
}

export interface SourceLinkRequest {
  path: string;
  name?: string;
  enable?: boolean;
}

export interface SourceLinkResult {
  path: string;
  target: string;
  kind: 'symlink' | 'junction';
  warning: string;
}

export interface SkillFileContent {
  content: string;
  contentType: string;
  filename: string;
}

/** A file of an installed skill that differs from the version it was installed at. */
export interface LocalFileChange {
  path: string;
  status: 'modified' | 'added' | 'deleted';
  /** Every line of the file, prefixed "+ ", "- " or "  ". */
  diff: string;
}

/** What updating a skill would change: installed commit `from` to latest commit `to`, diffed from installed to latest. */
export interface UpstreamChanges {
  from: string;
  to: string;
  files: LocalFileChange[];
}

export interface RepoUpstreamCommit {
  /** Short hash */
  hash: string;
  subject: string;
  author: string;
  /** RFC 3339 */
  date: string;
}

export interface RepoUpstreamFile {
  path: string;
  added: number;
  deleted: number;
  binary: boolean;
}

/** What pulling a tracked repo would bring in, as of the last update check. */
export interface RepoUpstreamChanges {
  from: string;
  to: string;
  total_commits: number;
  /** Newest first, at most 50 */
  commits: RepoUpstreamCommit[];
  files: RepoUpstreamFile[];
}

export interface BatchUninstallRequest {
  names: string[];
  kind?: 'skill' | 'agent';
  force?: boolean;
}

export interface BatchUninstallItemResult {
  name: string;
  success: boolean;
  movedToTrash?: boolean;
  error?: string;
  /** A refusal the dashboard has text for, such as `bundle_skill`. */
  code?: string;
}

export interface BatchUninstallResult {
  results: BatchUninstallItemResult[];
  summary: { succeeded: number; failed: number };
}

export interface MoveRequest {
  /** Skills (flat name, relPath or basename) or folder relPaths. */
  names: string[];
  /** Folder under the skills source; '.' is the source root. */
  dest: string;
  /** Accepts a name collision; nothing else. */
  force?: boolean;
  /** Plan only: nothing on disk or in the store changes. */
  dryRun?: boolean;
}

export interface MoveItemResult {
  name: string;
  success: boolean;
  from?: string;
  to?: string;
  flatName?: string;
  /** The skill had an install record, and it moved with it. */
  record?: boolean;
  /** For a folder: how many skills moved with it. */
  skills?: number;
  error?: string;
  /** Stable refusal code; the dashboard shows its own text for it, never `error`. */
  error_code?: string;
}

export interface MoveResult {
  results: MoveItemResult[];
  summary: { succeeded: number; failed: number };
  warnings: string[];
  dryRun: boolean;
}

export interface BatchToggleItemResult {
  name: string;
  success: boolean;
  disabled: boolean;
  error?: string;
}

export interface BatchToggleResult {
  results: BatchToggleItemResult[];
  summary: { updated: number; unchanged: number; failed: number };
}

export interface LocalSkillInfo {
  name: string;
  path: string;
  targetName: string;
  size: number;
  modTime: string;
  kind?: 'skill' | 'agent';
}

export interface CollectScanTarget {
  targetName: string;
  skills: LocalSkillInfo[];
}

export interface CollectScanResult {
  targets: CollectScanTarget[];
  totalCount: number;
  /** Targets a scan of every target could not read. */
  failed?: { targetName: string; error: string }[];
}

export interface CollectResult {
  pulled: string[];
  skipped: string[];
  warnings?: Record<string, string>;
  failed: Record<string, string>;
}
