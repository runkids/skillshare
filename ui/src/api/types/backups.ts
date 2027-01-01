// Trash types
export interface TrashedSkill {
  name: string;
  kind?: 'skill' | 'agent';
  timestamp: string;
  date: string;
  size: number;
  path: string;
  /** Set for a copy that plugin clean-up moved here: the plugin it holds. */
  plugin?: string;
}

export interface TrashListResponse {
  items: TrashedSkill[];
  totalSize: number;
}

// Backup types
export interface BackupInfo {
  timestamp: string;
  path: string;
  targets: string[];
  /** Each snapshot folder's size and file count, in `targets` order. */
  entries?: {
    name: string;
    target: string;
    kind: 'skills' | 'agents';
    sizeBytes: number;
    files: number;
  }[];
  date: string;
  sizeBytes: number;
}

/** Limits applied after each sync and by Clean up; 0 means no limit. */
export interface BackupRetention {
  maxAgeDays: number;
  maxCount: number;
  maxSizeMB: number;
}

export interface BackupListResponse {
  backups: BackupInfo[];
  totalSizeBytes: number;
  retention: BackupRetention;
}

/** A file with earlier versions kept. `target`/`extra` name who uses the path, when known. */
export interface FileBackup {
  path: string;
  versions: number;
  latest: string;
  target?: string;
  extra?: string;
  /** The shared file itself, not a place it is put. */
  source?: boolean;
  /** The project a handoff belongs to; a global one has none. */
  project?: string;
}

/** `history`: saved before a write; `drift`: edits a write replaced; `origin`: the file before it was first attached. */
export interface FileBackupVersion {
  id: string;
  kind: 'history' | 'drift' | 'origin';
  reason: string;
  time: string;
  size: number;
  preview: string;
  /** The path was a link to this destination. */
  link_to?: string;
  /** There was no file. */
  none?: boolean;
}

/** Limits on this computer's file backups, applied when a file is next backed up; 0 means no limit. */
export interface FileBackupRetention {
  /** Backups of each kind kept for one file. */
  keep: number;
  days: number;
  /** All files together, in MiB. */
  max_mb: number;
}

/** `prune`: past the limits; `missing`: of files that are gone; `delete`: one; `purge`: all of one file. */
export type FileCleanupRequest =
  | { action: 'prune' | 'missing' }
  | { action: 'delete'; path: string; id: string }
  | { action: 'purge'; path: string };

export interface FileCleanup {
  items: { path: string; id: string; size: number; time: string }[];
  bytes: number;
  /** Names exactly these items; the server deletes nothing else for it. */
  token: string;
}

export interface FileBackupVersions {
  path: string;
  current: { exists: boolean; link_to?: string };
  versions: FileBackupVersion[];
}

export interface RestoreValidateResponse {
  valid: boolean;
  error: string;
  conflicts: string[];
  backupSizeBytes: number;
  currentIsSymlink: boolean;
  /** The folder the backup restores into. */
  path: string;
  /** The folder the backup was made from, when it is another one. */
  madeFrom: string;
  /** What the backup may hold instead, when it does not say and two targets share its name. */
  mayHold: { target: string; kind: 'skills' | 'agents' } | null;
}
