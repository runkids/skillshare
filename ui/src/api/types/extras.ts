export interface CreateExtraRequest {
  name: string;
  source?: string;
  folder?: string; // a folder in the shared extras folder; the server stores it as the source
  file?: string; // single-file extra: the file in the source folder
  targets: Array<{
    path: string;
    mode: string;
    flatten?: boolean;
    extension?: string;
    as?: string;
  }>;
}

export interface EditExtraTarget {
  path: string;
  mode: string;
  flatten: boolean;
  extension: string;
  as: string;
  include: string[];
  exclude: string[];
}

export interface ExtensionActionResult {
  success: boolean;
  name: string;
}

export interface ExtraTarget {
  path: string;
  rel_path?: string; // project extra: the path from the project folder, `.` for the folder itself
  mode: string;
  flatten: boolean;
  extension?: string; // transform extension name; presence implies copy mode
  as?: string; // single-file extra: target filename
  include?: string[];
  exclude?: string[];
  file_count: number; // source files this target syncs after include/exclude
  status: string; // "synced" | "drift" | "modified" | "not synced" | "no source"
}

export interface Extra {
  name: string;
  /** The project that declares it, when the name is `<project>@<extra>`; edited from the project's page */
  project?: string;
  file?: string; // single-file extra: the file in source_dir (AGENTS.md ones are shared instruction files)
  source_dir: string;
  source_type: 'per-extra' | 'extras_source' | 'default';
  file_count: number;
  source_exists: boolean;
  targets: ExtraTarget[];
}

export interface ExtraFilterEntry {
  file: string;
  status: 'synced' | 'not_included' | 'excluded';
  reason?: string; // the exclude pattern that dropped the file
}

/** What an edit that moves files returns: the sync it ran and any old-location cleanup errors. */
export interface ExtraEditResult {
  success: boolean;
  extras?: ExtrasSyncResult[];
  prune_errors?: string[];
}

export interface ExtensionInfo {
  name: string;
  description?: string;
  builtin: boolean;
  installed: boolean;
  used_by?: string[]; // names of extras referencing this extension
}

export interface ExtraDiffItem {
  action: string; // "create" | "update" | "prune"
  file: string;
  reason: string;
}

export interface ExtraDiffResult {
  name: string;
  target: string;
  mode: string;
  synced: boolean;
  items: ExtraDiffItem[];
}

export interface ExtrasSyncResult {
  name: string;
  targets: Array<{
    target: string;
    mode: string;
    synced: number;
    skipped: number;
    pruned: number;
    errors?: string[];
    error?: string;
  }>;
}

/** What a global extras sync, full or for one named extra, took out of shared extras that no longer apply; `retained` is edited content it kept. */
export interface ExtrasDetachReport {
  removed: string[] | null;
  copiedBack: string[] | null;
  retained: string[] | null;
}
