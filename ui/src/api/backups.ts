import { http, kindQuery } from './http';
import type { LogFailure } from './memory';
import type {
  BackupListResponse,
  FileBackup,
  FileBackupRetention,
  FileBackupVersions,
  FileCleanup,
  FileCleanupRequest,
  RestoreValidateResponse,
  TrashListResponse,
} from './types/backups';

export const backupsApi = {
  listBackups: () => http.get<BackupListResponse>('/backups'),
  createBackup: (target?: string) =>
    http.post<{ success: boolean; backedUpTargets: string[] }>('/backup', { target: target ?? '' }),
  cleanupBackups: () => http.post<{ success: boolean; removed: number }>('/backup/cleanup'),
  restore: (opts: { timestamp: string; target: string; force?: boolean; otherFolder?: boolean }) =>
    http.post<{ success: boolean; target: string; timestamp: string }>('/restore', opts),
  validateRestore: (opts: { timestamp: string; target: string }) =>
    http.post<RestoreValidateResponse>('/restore/validate', opts),
  deleteAllBackups: () => http.delete<{ success: boolean; removed: number }>('/backups'),
  deleteBackup: (timestamp: string) =>
    http.delete<{ success: boolean }>(`/backups/${encodeURIComponent(timestamp)}`),
  // File history: earlier versions of single files skillshare rewrote
  listFileBackups: () => http.get<{ files: FileBackup[] }>('/file-backups'),
  getFileBackupVersions: (path: string) =>
    http.get<FileBackupVersions>(`/file-backups/versions?path=${encodeURIComponent(path)}`),
  getFileBackupVersion: (path: string, id: string) =>
    http.get<{ content: string; current: string }>(
      `/file-backups/version?path=${encodeURIComponent(path)}&id=${encodeURIComponent(id)}`,
    ),
  restoreFileBackup: (body: { path: string; id: string; unlink?: boolean }) =>
    http.post<{ success: boolean; backup_id?: string } & LogFailure>('/file-backups/restore', body),
  getFileBackupRetention: (signal?: AbortSignal) =>
    http.get<FileBackupRetention>('/file-backups/retention', signal),
  saveFileBackupRetention: (limits: FileBackupRetention) =>
    http.put<FileBackupRetention>('/file-backups/retention', limits),
  /** Without a token this only says what would go. */
  cleanupFileBackups: (body: FileCleanupRequest & { token?: string }, signal?: AbortSignal) =>
    http.post<FileCleanup>('/file-backups/cleanup', body, signal),
  listTrash: () => http.get<TrashListResponse>('/trash'),
  restoreTrash: (name: string, kind: 'skill' | 'agent', timestamp: string) =>
    http.post<{ success: boolean; warning?: string }>(
      `/trash/${encodeURIComponent(name)}/restore${kindQuery(kind)}&timestamp=${encodeURIComponent(timestamp)}`,
    ),
  deleteTrash: (name: string, kind: 'skill' | 'agent', timestamp: string) =>
    http.delete<{ success: boolean }>(
      `/trash/${encodeURIComponent(name)}${kindQuery(kind)}&timestamp=${encodeURIComponent(timestamp)}`,
    ),
  emptyTrash: (kind: 'skill' | 'agent' | 'all' = 'all') =>
    http.post<{ success: boolean; removed: number }>(`/trash/empty${kindQuery(kind)}`),
};
