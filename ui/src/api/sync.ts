import { http, BASE, createSSEStream } from './http';
import type {
  DiffTarget,
  FolderConflict,
  IgnoreSources,
  SyncMatrixEntry,
  SyncResponse,
} from './types/sync';
import type { LocalFileChange } from './types/resources';

export const syncApi = {
  getSyncMatrix: (target?: string) =>
    http.get<{ entries: SyncMatrixEntry[] }>(
      `/sync-matrix${target ? '?target=' + encodeURIComponent(target) : ''}`,
    ),
  previewSyncMatrix: (
    target: string,
    include: string[],
    exclude: string[],
    agentInclude?: string[],
    agentExclude?: string[],
  ) =>
    http.post<{ entries: SyncMatrixEntry[] }>('/sync-matrix/preview', {
      target,
      include,
      exclude,
      ...(agentInclude && { agent_include: agentInclude }),
      ...(agentExclude && { agent_exclude: agentExclude }),
    }),
  /** `project` (a root under projects) limits the sync to that project's targets. */
  sync: (opts: { dryRun?: boolean; force?: boolean; kind?: 'skill' | 'agent'; project?: string }) =>
    http.post<SyncResponse>('/sync', opts),
  /** The copies of a skill or agent against what sync would write, targets with the same differences grouped. */
  /** An extra's targets are its paths, and file names one of its files. */
  diffChanges: (kind: 'skill' | 'agent' | 'extra', name: string, targets: string[], file = '') =>
    http.get<{ groups: { targets: string[]; files: LocalFileChange[] }[] }>(
      `/diff/changes?${new URLSearchParams([['kind', kind], ['name', name], ['file', file], ...targets.map((t) => ['target', t])])}`,
    ),
  /** The MCP entries a sync writes into one Agent file, secrets hidden; project picks Claude Code's off list. */
  mcpChanges: (path: string, project = '') =>
    http.get<{ groups: { targets: string[]; files: LocalFileChange[] }[] }>(
      `/mcp/changes?${new URLSearchParams({ path, project })}`,
    ),
  /** The hooks a sync writes into one Agent file, secrets hidden. */
  hooksChanges: (path: string) =>
    http.get<{ groups: { targets: string[]; files: LocalFileChange[] }[] }>(
      `/hooks/changes?${new URLSearchParams({ path })}`,
    ),
  diff: (target?: string) =>
    http.get<
      {
        diffs: DiffTarget[];
        folder_conflicts?: FolderConflict[];
        /** Followed source links that could not be read; sync prunes nothing until they are back. */
        unavailable_source_links?: string[];
      } & IgnoreSources
    >(`/diff${target ? '?target=' + encodeURIComponent(target) : ''}`),
  diffStream: (
    onDiscovering: () => void,
    onStart: (total: number) => void,
    onResult: (diff: DiffTarget, checked: number) => void,
    onDone: (data: { diffs: DiffTarget[] } & IgnoreSources) => void,
    onError: (err: Error) => void,
  ): EventSource =>
    createSSEStream(
      BASE + '/diff/stream',
      {
        discovering: () => onDiscovering(),
        start: (d) => onStart(d.total),
        result: (d) => onResult(d.diff, d.checked),
        done: onDone,
      },
      onError,
      'Diff stream failed',
    ),
};
