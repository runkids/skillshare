/** One resource kind of a project; null means the project does not take it. */
export interface ProjectResource {
  mode: string;
  targetNaming?: string;
  include: string[];
  exclude: string[];
}

export interface Project {
  /** The stored root key, as written */
  root: string;
  /** Absolute folder */
  path: string;
  name: string;
  customName?: string;
  /** Absent for undeclared candidate rows and older servers. */
  origin?: 'shared' | 'local';
  originPath?: string;
  /** A local project that config.yaml also declares; removing this machine's copy brings the shared one back. */
  sharedCopy?: boolean;
  targets: string[];
  skills: ProjectResource | null;
  agents: ProjectResource | null;
  /** The project's own git_exclude; null takes projects_git_exclude. Saving sends it back unchanged. */
  gitExclude?: boolean | null;
  /** The git exclude setting in effect: gitExclude, or projects_git_exclude when that is null. */
  gitExcludeOn?: boolean;
  /** Tools that share a skills folder are one group, written once */
  groups: { target: string; tools: string[]; skillsPath: string; agentsPath: string }[];
  /** Extras declared in the project's config entry, with absolute paths. The Extras tab of the project's page edits them; a project save keeps them. */
  extras?: { name: string; file?: string; source: string; targets: string[] }[];
  missing: boolean;
  hasOwnConfig: boolean;
}

export type ProjectInput = Pick<
  Project,
  'root' | 'targets' | 'skills' | 'agents' | 'gitExclude'
> & {
  name?: string;
  create?: boolean;
  /** Where a new project is saved; used only with `create`. */ storage?: ProjectStorage;
};

export type ProjectStorage = 'shared' | 'local';

/** A project add that also adds each Git checkout below the scan folders. */
export type ProjectScanInput = Omit<ProjectInput, 'create'> & { scan: string[]; dryRun: boolean };

/** One folder a scan considered: the picked folder or a checkout below it. */
export interface ProjectScanRow {
  /** The stored root key */
  root: string;
  /** Relative to the picked folder; "." for the folder itself */
  path: string;
  name: string;
  result: 'added' | 'kept' | 'skipped';
  /** Why the folder was skipped, as a code */
  skip?: string;
  /** The CLI's English reason, shown for a skip code the dashboard does not know */
  reason?: string;
}

export interface ProjectScanWarning {
  kind: 'missing' | 'unreadable';
  folder: string;
  detail?: string;
}

export interface ProjectScan {
  /** False for a dry run, or when nothing new was found */
  applied: boolean;
  rows: ProjectScanRow[];
  /** Scan folders that do not exist, and folders that could not be read */
  warnings: ProjectScanWarning[];
}

export interface ProjectMutation {
  success: boolean;
  root: string;
  origin: 'shared' | 'local';
  originPath: string;
  /** Removal only: config.yaml's copy still applies. */
  remaining?: boolean;
}

export interface ProjectList {
  projects: Project[];
  /** Ordinary targets whose folders are one project's tool paths */
  convertible: { root: string; targets: string[]; tools: string[]; agents: boolean }[];
  /** Every tool with a project skills path, relative to the project folder */
  tools: { name: string; skillsPath: string; agentsPath: string }[];
  /** Where a new project is saved by default */
  storage?: ProjectStorage;
  /** The file each layer is saved in */
  storagePaths?: Record<ProjectStorage, string>;
  /** projects_git_exclude: the git exclude setting of a project that sets none */
  gitExclude?: boolean;
}

/** The skill listing limit a target's Agent applies, and the skills.listing_budget that can set it. */
export interface TargetSkillListing {
  agent: string;
  /** listing_budget's unit: a share of the context window, estimated tokens or characters. */
  unit: 'fraction' | 'tokens' | 'chars';
  /** The highest budget the Agent takes; absent when there is no upper bound. */
  max?: number;
  budget?: number;
  /** applied: the Agent's setting holds it; pending: the next sync writes it; conflict: the setting holds another value; invalid: sync refuses it; disagree: a target sharing the setting sets a different budget, so sync writes neither; compare: it only changes the comparison. */
  budgetState?: 'applied' | 'pending' | 'conflict' | 'invalid' | 'compare' | 'disagree';
  budgetError?: string;
  /** The limit in use, in limitUnit; a fraction is `fraction` of a `window`-token window. */
  limit: number;
  limitUnit: 'tokens' | 'chars';
  fraction?: number;
  window?: number;
  limitSource: 'default' | 'listing_budget' | 'agent setting';
  /** The Agent's own key a global sync writes the budget to, its file, and the value it holds now. */
  setting?: string;
  settingFile?: string;
  agentValue?: number;
  /** Other targets whose budget writes the same setting. */
  sharedWith?: string[];
}

export interface Target {
  name: string;
  /** Root of the project this target belongs to */
  project?: string;
  /** The built-in Agent this target is another config folder of */
  agent?: string;
  /** That config folder; the skills and agents paths follow it */
  configDir?: string;
  /** The executable that runs its plugin commands, when not the Agent's own */
  cli?: string;
  /** A Muse account's plugin data folder, read as $XDG_DATA_HOME/muse */
  dataDir?: string;
  /** Starts this account in a terminal; absent for a target `skillshare run` does not cover, and on Windows */
  runCommand?: string;
  path: string;
  mode: string;
  targetNaming: string;
  status: string;
  linkedCount: number;
  localCount: number;
  include: string[];
  exclude: string[];
  expectedSkillCount: number;
  missingSkillCount: number;
  skippedSkillCount?: number;
  namingSkippedSkillCount?: number;
  sharedNameSkippedSkillCount?: number;
  selectionSkippedSkillCount?: number;
  warnings?: string[];
  agentPath?: string;
  agentMode?: string;
  agentExtension?: string; // converts each agent; implies copy mode
  agentInclude?: string[];
  agentExclude?: string[];
  agentLinkedCount?: number;
  agentLocalCount?: number;
  agentExpectedCount?: number;
  /** False when skillshare writes no skills to this target; its other content still syncs. */
  skillsEnabled: boolean;
  /** Other enabled targets whose skills folder this tool reads, with its own skills on or off. */
  skillsReadFrom?: string[];
  /** Targets with skills off whose folder this tool reads, even when it is the tool's own folder. */
  skillsReadFromOff?: string[];
  /** Targets with skills off that read this target's skills folder. */
  skillsAlsoReadBy?: string[];
  /** Other targets with skills on that write to this target's skills folder. */
  skillsSharedWith?: string[];
  /** Absent when the Agent documents no skill listing limit. */
  skillListing?: TargetSkillListing | null;
}

export interface SkillsDetach {
  removed: string[];
  kept: string[];
  copies?: string[];
}

export interface SkillsOffPreview {
  remove: string[];
  keep: string[];
  /** Copies copy mode made: kept, but loaded twice if the tool reads the skills elsewhere too. */
  copies?: string[];
  /** The enabled target that uses the same folder; nothing is removed then. */
  sharedWith?: string;
}
