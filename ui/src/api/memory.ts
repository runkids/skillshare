import { http } from './http';

export interface MemoryNote {
  path: string;
  title: string;
  version: string;
  content?: string;
  invalid?: string;
  modified_at?: string;
  starter?: boolean;
  /** The note that replaced this one, when its link resolves. */
  superseded_by?: string;
}

export interface MemoryIndex {
  version: string;
  unindexed: string[];
  broken_links: string[];
  error?: string;
}

/** passive agents update notes only when asked; active ones also save lasting facts. */
export type MemoryUpdateMode = 'passive' | 'active';

export type MemoryInstructions = Record<MemoryUpdateMode, string>;

export interface MemoryGuidanceTarget {
  name: string;
  state: 'unconfigured' | 'configured' | 'outdated' | 'broken';
  file?: string;
  detail?: string;
  mode?: MemoryUpdateMode;
}

export interface MemoryGuidance {
  scope: 'global' | 'project';
  instructions: MemoryInstructions;
  targets: MemoryGuidanceTarget[];
}

export interface MemoryGuidancePlan {
  token: string;
  changes: { path: string; before: string; after: string; targets: string[]; created: boolean }[];
  skipped: { target: string; reason: string }[];
  warnings: {
    code: string;
    path: string;
    targets?: string[];
    target?: string;
    limit?: number;
    chars?: number;
  }[];
}

export interface MemoryNotesResponse {
  root: string;
  initialized: boolean;
  notes: MemoryNote[];
  instructions: MemoryInstructions;
  index?: MemoryIndex;
}

export interface MemoryOverviewResponse {
  root: string;
  count: number;
  initialized: boolean;
  notes: MemoryNote[];
}

export interface MemoryRecallHit {
  path: string;
  heading: string;
  start: number;
  end: number;
  excerpt: string;
  /** The query's terms this section holds, lower case. */
  matched: string[];
  /** Some of the query's terms are missing. */
  partial: boolean;
  /** The older note that matched; this section belongs to its replacement. */
  replaces?: string;
  warning?: MemoryReplacementProblem;
}

export type MemoryReplacementProblem =
  | 'replacement_missing'
  | 'replacement_cycle'
  | 'replacement_invalid'
  | 'replacement_conflict';

export interface MemoryFinding {
  code:
    | 'index_error'
    | 'broken_link'
    | 'unindexed'
    | 'unreadable'
    | 'large_index'
    | 'duplicate'
    | 'replacement';
  path: string;
  /** Every note involved; a duplicate names both. */
  paths: string[];
  /** English advice from the CLI. */
  detail: string;
  /** Each place a duplicate stands, the same note twice included. */
  locations?: { path: string; start: number; end: number }[];
  start?: number;
  end?: number;
  /** The link's missing destination. */
  target?: string;
  reason?: string;
  chars?: number;
  limit?: number;
}

export interface MemoryBrief {
  text: string;
  truncated: boolean;
  /** How many matches did not fit the budget. */
  omitted: number;
}

export interface MemoryHandoff {
  id: string;
  content: string;
  status: 'pending' | 'claimed' | 'completed';
  version: string;
  owner?: string;
  branch?: string;
  commit?: string;
  path: string;
  /** Empty in a preview, which writes nothing. */
  updated_at: string;
  current_branch?: string;
  current_commit?: string;
  warnings: ('branch_mismatch' | 'commit_mismatch')[];
}

export interface MemoryHandoffsResponse {
  /** Pending and claimed ones. A completed one is left out but still holds its ID. */
  handoffs: MemoryHandoff[];
  invalid: { path: string; error: string }[];
  root: string;
  template: string;
}

const writeHandoff = (body: Record<string, string>) =>
  http.post<MemoryHandoff>('/extras/memory/handoffs', body);

export const memoryApi = {
  getMemoryOverview: () => http.get<MemoryOverviewResponse>('/extras/memory/recent'),
  listMemoryNotes: () => http.get<MemoryNotesResponse>('/extras/memory/notes'),
  recallMemory: (
    query: string,
    opts: { limit?: number; includeSuperseded?: boolean } = {},
    signal?: AbortSignal,
  ) => {
    const params = new URLSearchParams({ query });
    if (opts.limit) params.set('limit', String(opts.limit));
    if (opts.includeSuperseded) params.set('include_superseded', 'true');
    return http.get<{ hits: MemoryRecallHit[] }>(`/extras/memory/recall?${params}`, signal);
  },
  checkMemory: (signal?: AbortSignal) =>
    http.get<{ findings: MemoryFinding[] }>('/extras/memory/doctor', signal),
  /** `handoffs` works in a project only. */
  briefMemory: (query: string, budget: number, handoffs: boolean, signal?: AbortSignal) => {
    const params = new URLSearchParams({ query, budget: String(budget) });
    if (handoffs) params.set('handoffs', 'true');
    return http.get<MemoryBrief>(`/extras/memory/brief?${params}`, signal);
  },
  // Handoffs exist in a project only.
  listMemoryHandoffs: (signal?: AbortSignal) =>
    http.get<MemoryHandoffsResponse>('/extras/memory/handoffs', signal),
  previewMemoryHandoff: (id: string, content: string) =>
    writeHandoff({ action: 'preview', id, content }),
  createMemoryHandoff: (id: string, content: string) =>
    writeHandoff({ action: 'create', id, content }),
  claimMemoryHandoff: (id: string, version: string, owner: string) =>
    writeHandoff({ action: 'claim', id, version, owner }),
  completeMemoryHandoff: (id: string, version: string) =>
    writeHandoff({ action: 'complete', id, version }),
  initMemory: () => http.post<{ success: boolean; root: string }>('/extras/memory/init'),
  getMemoryGuidance: () => http.get<MemoryGuidance>('/extras/memory/guidance'),
  planMemoryGuidance: (targets: string[], modes: Record<string, MemoryUpdateMode>) =>
    http.post<MemoryGuidancePlan>('/extras/memory/guidance/plan', { targets, modes }),
  applyMemoryGuidance: (
    targets: string[],
    modes: Record<string, MemoryUpdateMode>,
    token: string,
  ) =>
    http.post<{
      success: boolean;
      applied: string[];
      errors: { path: string; error: string }[];
      targets: MemoryGuidanceTarget[];
    }>('/extras/memory/guidance/apply', { targets, modes, token }),
  linkMemoryIndex: (path: string, version: string) =>
    http.put<MemoryNote>('/extras/memory/index', { path, version }),
  readMemoryNote: (path: string) =>
    http.get<MemoryNote>(`/extras/memory/notes/content?path=${encodeURIComponent(path)}`),
  writeMemoryNote: (path: string, content: string, version: string) =>
    http.put<MemoryNote>('/extras/memory/notes/content', { path, content, version }),
  moveMemoryNote: (path: string, newPath: string, version: string) =>
    http.post<MemoryNote>('/extras/memory/move', { path, new_path: newPath, version }),
  deleteMemoryNote: (path: string, version: string) =>
    http.delete<{ success: boolean; path: string }>('/extras/memory/notes/content', {
      path,
      version,
    }),
};
