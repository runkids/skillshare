export interface InstructionsWarning {
  code: string;
  params: Record<string, string>;
  message: string;
}

// Instruction files (CLAUDE.md, AGENTS.md, ...)
export interface InstructionsAssignment {
  name: string; // shared instruction file (a single-file extra)
  mode: string; // import | symlink | copy
  status: string; // synced | drift | modified | not synced | no source
  reason?: 'folder_link' | 'directory'; // why it is not synced: a folder link (Windows junction) the tool cannot read, or a real folder in the way
}

export interface InstructionsEntry {
  path: string;
  kind: 'main' | 'fallback' | 'rules' | 'unread';
  exists: boolean;
  read: boolean;
  count?: number;
}

export interface TargetInstructions {
  contentVersion?: string;
  target: string;
  project: boolean;
  supported: boolean;
  custom: boolean; // the file is one the user set for this target
  setup?: TargetInstructionsSetup; // that setting as written
  path?: string;
  exists: boolean;
  content: string;
  size: number;
  link_to?: string;
  link_shared?: string; // the shared instruction file link_to points to
  import: boolean;
  no_import?: string; // another tool that reads the same file but not its @import lines
  max_chars?: number;
  read_order: InstructionsEntry[];
  import_lines: number[];
  shared: InstructionsAssignment[];
  convert: ConvertMethod[];
  convert_blocked?: Partial<Record<ConvertMethod, string>>;
  rider_of?: string; // not a target: reads this target's skills
  riders: InstructionsRider[]; // tools reading this target's skills from their own file
  read_by: string[]; // other tools that read this very file
  default_path?: string; // the built-in file, used when no location is set
}

/** Another file a target's tool reads, shown as its own tab on the target page. */
export interface TargetFile {
  path: string; // relative to the list's root, with /
  abs: string;
  builtin: boolean; // skillshare knows the tool reads it; the user can't remove it
  exists: boolean;
  size: number;
  link_to?: string;
  link_shared?: string; // the extra the file links to
}

export interface TargetFileList {
  target: string;
  project: boolean;
  root: string; // where added files may live; empty when the target can't add any
  files: TargetFile[];
}

/** Why adding a target file was refused (`reason` of a target_file_invalid_path error). */
export type TargetFileRefusal = 'outside' | 'absolute' | 'empty' | 'is_dir' | 'listed' | 'no_root';

/** A tool that reads a target's skills but keeps its own instruction file. */
export interface InstructionsRider {
  name: string;
  path: string;
  exists: boolean;
}

/** The instruction file a user set for a target skillshare does not know. */
export interface TargetInstructionsSetup {
  path: string;
  import?: boolean;
}

export type ConvertMethod = 'import' | 'rename' | 'copy';

export interface InstructionsChange {
  path: string;
  status: 'new' | 'modified' | 'removed';
  before: string;
  after: string;
}

export type InstructionsMode = 'import' | 'prepend' | 'append' | 'symlink' | 'copy';

/** One file a reviewed change of a shared file writes. */
export interface InstructionsPreviewChange {
  target: string; // a target, or another location's folder as stored
  path: string; // the file itself
  before: string;
  after: string;
  mode: InstructionsMode;
  created?: boolean;
  deleted?: boolean; // the file goes away: there was none before it was connected
  link_to?: string; // the file becomes a link to this
  edited?: boolean; // changed outside skillshare: backed up before it is replaced
}

export interface InstructionsPreview {
  changes: InstructionsPreviewChange[];
  token: string; // sent back to write exactly this
}

export interface SharedInstructionsFile {
  name: string;
  file: string;
  path: string;
  exists: boolean;
  size: number;
  chars: number;
  targets: number;
  locations?: InstructionLocation[]; // other folders the file is put in; an older server leaves it out
}

/** A folder, not a tool's instruction file, that a shared file is put in. */
export interface InstructionLocation {
  path: string; // the folder as stored in config; names the location in the calls below
  file: string; // the file written
  as?: string; // custom file name
  mode: 'import' | 'prepend' | 'append' | 'symlink' | 'copy';
  status: string; // same values as InstructionsAssignment.status
  reason?: 'folder_link' | 'directory';
}

export interface SharedInstructionsTarget {
  name: string;
  path: string;
  import: boolean;
  no_import?: string; // another tool that reads the same file but not its @import lines
  exists: boolean;
  same_as?: string;
  rider_of?: string; // not a target: reads this target's skills
  rider_path?: string; // the skills folder of that target
  linked_shared?: string; // the shared file whose source the target's path is (a link or a tracked copy)
  max_chars?: number;
  assigned: InstructionsAssignment[];
}

/** A copy target rewritten when its shared file was saved. */
export interface SharedCopyResult {
  target: string;
  warnings?: string[];
  error?: string;
}

/** What restoring one target puts back, from the record made when it was attached. */
export interface SharedRestorePreview {
  kind: 'content' | 'delete' | 'link';
  path: string;
  content: string; // the file after restore (kind content)
  current: string; // the file now
  link_to?: string; // kind link
  recorded_at?: string;
  drift: boolean; // edits made after attaching are backed up, not restored
}

export interface ProjectInstructionsReach {
  target: string;
  file: string;
  how: 'direct' | 'fallback' | 'import' | 'link' | 'shadowed' | 'missing';
  reads: boolean;
  shim?: 'import' | 'link';
}

export interface ProjectInstructions {
  resolved?: string;
  contentVersion?: string;
  path: string;
  exists: boolean;
  content: string;
  size: number;
  targets: ProjectInstructionsReach[];
}
