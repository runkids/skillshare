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
  /** The day the note was archived, as YYYY-MM-DD. Searches and briefs leave such a note out. */
  archived?: string;
  archive_reason?: string;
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
  changes: {
    path: string;
    before: string;
    after: string;
    targets: string[];
    created: boolean;
    /** The guidance is taken out; an empty file stays. */
    removed?: boolean;
  }[];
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

/** What a change of guidance asks for. A preview and its apply send the same one. */
export interface MemoryGuidanceRequest {
  /** Targets to connect, or whose mode changes. */
  targets: string[];
  modes: Record<string, MemoryUpdateMode>;
  /** Targets whose guidance is taken out. */
  remove: string[];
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
  /** Where the section stands: its folder and the headings above it, joined by " / ". */
  topic?: string;
  /** What was found here, lower case: the query's terms, or two-character pieces of a Han phrase. */
  matched: string[] | null;
  /** Some of the query's terms are missing. */
  partial: boolean;
  /** The older note that matched; this section belongs to its replacement. */
  replaces?: string;
  warning?: MemoryReplacementProblem;
  /** The query's terms found only in the section's `> Keywords:` line. */
  keywords?: string[];
  /** The note is archived; shown only when asked for. */
  archived?: boolean;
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
    | 'review_due'
    | 'archived_link'
    | 'unindexed'
    | 'unreadable'
    | 'large_index'
    | 'duplicate'
    | 'replacement'
    | 'source_changed'
    | 'source_missing';
  path: string;
  review?: { verified: string; due: string; today: string; version: string };
  /** Every note involved; a duplicate names both. */
  paths: string[];
  /** English advice from the CLI. */
  detail: string;
  /** Each place a duplicate stands, the same note twice included. */
  locations?: { path: string; start: number; end: number }[];
  start?: number;
  end?: number;
  /** The link's missing destination. For a watched source, the project file, with `#Heading` if one is named. */
  target?: string;
  reason?: string;
  chars?: number;
  limit?: number;
}

/** Which notes changed in a period. It holds paths, kinds and counts, never a note's text. */
export interface MemoryRecap {
  /** `git` compares with a commit; `file_times` only lists what the file system calls modified. */
  mode: 'git' | 'file_times';
  days: number;
  since: string;
  /** The commit compared with. Left out when the history starts inside the period. */
  baseline?: string;
  baseline_date?: string;
  counts: Record<string, number>;
  changes: { path: string; kind: string; modified_at?: string }[];
  limitations: { code: string; paths?: string[] }[];
  /** What the memory check finds now. */
  suggestions: MemoryFinding[];
}

/** One entry a brief could hold, in the order it is packed. */
export interface MemoryBriefSection {
  /** Names the entry in `exclude`. */
  key: string;
  kind: 'pinned' | 'match' | 'handoff' | 'index';
  path: string;
  start: number;
  end: number;
  heading: string;
  /** A match's place: its folder and the headings above it, joined by " / ". */
  topic?: string;
  /** What a match was found by. Left out for the other kinds. */
  matched?: string[];
  chars: number;
  included: boolean;
  /** Left out by hand, so it does not count as omitted. */
  excluded: boolean;
}

export interface MemoryBrief {
  sections: MemoryBriefSection[];
  text: string;
  truncated: boolean;
  /** How many matches did not fit the budget. */
  omitted: number;
  /** The most characters `text` may hold. */
  budget: number;
  /** The characters of `text`, the list of other files it ends with included. */
  used: number;
  /** Archived notes, which a brief never holds. */
  archived: number;
  /** Notes replaced by a newer one, which a brief holds in their place. */
  superseded: number;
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
  /** The checkout it belongs to. Left out for one that is not tied to a project. */
  project?: string;
  /** That folder is not there any more. */
  project_missing?: boolean;
  /** Empty in a preview, which writes nothing. */
  updated_at: string;
  current_branch?: string;
  current_commit?: string;
  warnings: ('branch_mismatch' | 'commit_mismatch')[];
}

/** In global mode this holds the global ones and those of every project on this computer. */
export interface MemoryHandoffsResponse {
  /** Pending and claimed ones. */
  handoffs: MemoryHandoff[];
  /** Closed ones. Each holds its ID until it is deleted. */
  completed: MemoryHandoff[];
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
    opts: { limit?: number; includeSuperseded?: boolean; includeArchived?: boolean } = {},
    signal?: AbortSignal,
  ) => {
    const params = new URLSearchParams({ query });
    if (opts.limit) params.set('limit', String(opts.limit));
    if (opts.includeSuperseded) params.set('include_superseded', 'true');
    if (opts.includeArchived) params.set('include_archived', 'true');
    return http.get<{ hits: MemoryRecallHit[] }>(`/extras/memory/recall?${params}`, signal);
  },
  recapMemory: (days: number, signal?: AbortSignal) =>
    http.get<MemoryRecap>(`/extras/memory/recap?days=${days}`, signal),
  checkMemory: (signal?: AbortSignal) =>
    http.get<{ findings: MemoryFinding[] }>('/extras/memory/doctor', signal),
  briefMemory: (
    query: string,
    budget: number,
    handoffs: boolean,
    exclude: string[],
    signal?: AbortSignal,
  ) => {
    const params = new URLSearchParams({ query, budget: String(budget) });
    exclude.forEach((key) => params.append('exclude', key));
    if (handoffs) params.set('handoffs', 'true');
    return http.get<MemoryBrief>(`/extras/memory/brief?${params}`, signal);
  },
  listMemoryHandoffs: (signal?: AbortSignal) =>
    http.get<MemoryHandoffsResponse>('/extras/memory/handoffs', signal),
  previewMemoryHandoff: (id: string, content: string) =>
    writeHandoff({ action: 'preview', id, content }),
  createMemoryHandoff: (id: string, content: string) =>
    writeHandoff({ action: 'create', id, content }),
  /** `project` picks one project's from the global dashboard; without it, this dashboard's own. */
  completeMemoryHandoff: (id: string, version: string, project?: string) =>
    writeHandoff({ action: 'complete', id, version, ...(project && { project }) }),
  /** Closed ones only. The server backs the file up first. */
  deleteMemoryHandoff: (id: string, version: string, project?: string) =>
    http.post<{ id: string; path: string }>('/extras/memory/handoffs', {
      action: 'delete',
      id,
      version,
      ...(project && { project }),
    }),
  initMemory: () => http.post<{ success: boolean; root: string }>('/extras/memory/init'),
  getMemoryGuidance: () => http.get<MemoryGuidance>('/extras/memory/guidance'),
  planMemoryGuidance: (request: MemoryGuidanceRequest, signal?: AbortSignal) =>
    http.post<MemoryGuidancePlan>('/extras/memory/guidance/plan', request, signal),
  applyMemoryGuidance: (request: MemoryGuidanceRequest, token: string) =>
    http.post<{
      success: boolean;
      applied: string[];
      errors: { path: string; error: string; code?: string }[];
      targets: MemoryGuidanceTarget[];
    }>('/extras/memory/guidance/apply', { ...request, token }),
  /** `token` is the preview's: the link is refused if it would now write something else. */
  linkMemoryIndex: (path: string, version: string, token?: string) =>
    http.put<MemoryNote>('/extras/memory/index', { path, version, token }),
  previewMemoryIndexLink: (path: string, version: string) =>
    http.put<{ before: string; after: string; token: string }>('/extras/memory/index', {
      path,
      version,
      dry_run: true,
    }),
  readMemoryNote: (path: string) =>
    http.get<MemoryNote>(`/extras/memory/notes/content?path=${encodeURIComponent(path)}`),
  writeMemoryNote: (path: string, content: string, version: string) =>
    http.put<MemoryNote>('/extras/memory/notes/content', { path, content, version }),
  moveMemoryNote: (path: string, newPath: string, version: string) =>
    http.post<MemoryNote>('/extras/memory/move', { path, new_path: newPath, version }),
  /** Marks a note as no longer applying. Its text stays, and `restoreMemoryNote` takes the mark off. */
  archiveMemoryNote: (path: string, reason: string, version: string) =>
    http.post<MemoryNote>('/extras/memory/archive', { path, reason, version }),
  restoreMemoryNote: (path: string, version: string) =>
    http.post<MemoryNote>('/extras/memory/restore', { path, version }),
  deleteMemoryNote: (path: string, version: string) =>
    http.delete<{ success: boolean; path: string }>('/extras/memory/notes/content', {
      path,
      version,
    }),
};
