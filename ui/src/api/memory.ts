import { http } from './http';

/** Why log.md could not record a change. The note itself was saved. */
export interface LogFailure {
  log_error?: string;
  /** Names a reason the page can word itself. */
  log_code?: string;
}

export interface MemoryNote extends LogFailure {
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
  /** The server refuses to archive this file: an index, the lessons file or the log. */
  kept?: boolean;
  /** The note seems to hold a credential. Its title is its path then, and searches and the map leave it out. */
  sensitive?: boolean;
  /** What the note's frontmatter says. Left out when it has none. */
  metadata?: MemoryMetadata;
}

export interface MemorySource {
  resource: string;
  title?: string;
}

export interface MemoryMetadata {
  type?: string;
  description?: string;
  tags?: string[];
  status?: string;
  /** The day after which the note needs a review, as it is written. */
  stale_after?: string;
  /** Days between reviews. */
  review_days?: number;
  /** The latest check of the note as it reads now, and whose it was. */
  verified_at?: string;
  verified_by?: string;
  /** Where the note comes from. Shown, never opened by the server. */
  sources?: MemorySource[];
}

/** What a text's frontmatter says, for a form to start from. */
export interface MemoryPropertyState {
  metadata?: MemoryMetadata;
  /** A path inside the folder, or the link as written if it leads out of it. */
  superseded_by?: string;
  archived?: boolean;
}

/** Changes to a frontmatter. A field left out stays as it is, and an empty one is taken out. */
export interface MemoryPropertyEdits {
  type?: string;
  description?: string;
  tags?: string[];
  status?: string;
  superseded_by?: string;
  review_days?: number;
  stale_after?: string;
  sources?: MemorySource[];
}

export interface MemoryIndex {
  /** The file as the disk spells it; empty when the folder has no index. */
  path: string;
  /** Both names, when index.md and INDEX.md stand side by side. Neither is changed then. */
  conflict?: string[];
  version: string;
  /** The indexes of folders below the root, where the folder declares the format. */
  folders?: string[];
  /** Skillshare records changes in log.md. */
  log?: boolean;
  /** The folder declares the format, so searches leave out notes by their status. */
  declared?: boolean;
  unindexed: string[];
  broken_links: string[];
  error?: string;
}

/** passive agents update notes only when asked; active ones also save lasting facts. */
export type MemoryUpdateMode = 'passive' | 'active';

export type MemoryInstructions = Record<MemoryUpdateMode, string>;

export interface MemoryGuidanceTarget {
  name: string;
  /** Not a target: a tool found here because it reads this skills folder of one. */
  rider_path?: string;
  state: 'unconfigured' | 'configured' | 'outdated' | 'broken';
  file?: string;
  detail?: string;
  mode?: MemoryUpdateMode;
  /** The files that hold guidance, when it reads several. */
  blocks?: { file: string; mode: MemoryUpdateMode }[];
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
  /** Targets whose guidance was edited by hand and goes back to the standard text. */
  reset?: string[];
}

export interface MemoryNotesResponse {
  root: string;
  /** That folder for a text that is copied. Empty when it has no name that may be given away. */
  root_label?: string;
  initialized: boolean;
  notes: MemoryNote[];
  instructions: MemoryInstructions;
  index?: MemoryIndex;
}

export interface MemoryLinks {
  /** The listed notes each note links to. A note without links is left out. */
  links: Record<string, string[]>;
  /** Archived, replaced and deprecated notes that searches leave out too. */
  retired: string[];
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
  /** The file's, as a write needs it. */
  version: string;
  excerpt: string;
  /** Where the section stands: its folder and the headings above it, joined by " / ". */
  topic?: string;
  /** What was found here, lower case: the query's terms, or parts of a word in some scripts. */
  matched: string[] | null;
  /** Some of the query's terms are missing. */
  partial: boolean;
  /** The query's terms of which nothing was found here. */
  missing?: string[];
  /** Which parts hold a term. */
  where?: ('heading' | 'path' | 'keywords' | 'frontmatter' | 'text' | 'context')[];
  /** Only this older note matched; the section itself holds none of the terms. */
  via?: string;
  /** The older note that matched; this section belongs to its replacement. */
  replaces?: string;
  warning?: MemoryReplacementProblem;
  /** The query's terms found only in the section's `> Keywords:` line. */
  keywords?: string[];
  /** The note is archived; shown only when asked for. */
  archived?: boolean;
  /** The note's own status, such as draft, when it is not a current one. */
  status?: string;
}

export interface MemorySearch {
  hits: MemoryRecallHit[];
  /** Why there are no hits. */
  state?: 'missing' | 'empty' | 'no_match';
  /** All notes left out, by reason. `sensitive` ones seem to hold a credential and are never searched. */
  skipped?: Record<string, number>;
  /** Those of them, and archived or superseded ones, that hold every term. */
  left_out?: Record<string, number>;
  /** Files, and folders with a slash at the end. */
  unreadable?: string[];
}

export type MemoryReplacementProblem =
  | 'replacement_missing'
  | 'replacement_cycle'
  | 'replacement_invalid'
  | 'replacement_skipped'
  /** Only from the checks: the chain ends at a retired note that names no newer one. */
  | 'replacement_deprecated';

export interface MemoryFinding {
  code:
    | 'index_error'
    | 'index_conflict'
    | 'metadata'
    | 'broken_link'
    | 'review_due'
    | 'archived_link'
    | 'unindexed'
    | 'unreadable'
    | 'large_index'
    | 'duplicate'
    | 'replacement'
    | 'source_changed'
    | 'source_missing'
    /** An old `> Superseded by` line, which no longer means anything. `start` and `end` name it. */
    | 'legacy_replacement'
    /** The note seems to hold a credential, so searches leave it out. */
    | 'sensitive_note'
    /** A line that reads like an instruction planted for an agent. `start` names it, `reason` the kind. */
    | 'suspicious_note';
  /** `[hidden]` when the path itself seems to hold a credential. */
  path: string;
  /** `days` is the note's own interval; without one the next date is the reader's to choose. */
  review?: { due: string; days?: number; version: string };
  /** Every note involved; a duplicate names both. */
  paths: string[];
  /** English advice from the CLI. */
  detail: string;
  /** Each place a duplicate stands, the same note twice included. */
  locations?: { path: string; start: number; end: number }[];
  start?: number;
  end?: number;
  /** The link's missing destination, the index an unlisted note belongs in, or the value of a
   *  metadata key that cannot be read. For a watched source, the project file, with `#Heading` if one is named. */
  target?: string;
  reason?: string;
  chars?: number;
  limit?: number;
}

/** Which notes changed in a period. It holds paths, kinds and counts, never a note's text. */
export interface MemoryRecap {
  /** `git` compares with a commit, `log` lists what log.md recorded, and `file_times` only what the
   *  file system calls modified. */
  mode: 'git' | 'log' | 'file_times';
  days: number;
  since: string;
  /** The commit compared with. Left out when the history starts inside the period. */
  baseline?: string;
  baseline_date?: string;
  counts: Record<string, number>;
  changes: {
    path: string;
    kind: string;
    modified_at?: string;
    /** Where a moved note was before. */
    from?: string;
    /** What was recorded, oldest first. */
    events?: { date: string; kind: string }[];
  }[];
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
  /** Notes a folder that declares the format leaves out, by reason: index, log, draft and so on. */
  skipped?: Record<string, number>;
  state?: MemorySearch['state'];
  left_out?: MemorySearch['left_out'];
  unreadable?: string[];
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
  /** That folder for a text that is copied. Left out when it has no name that may be given away. */
  project_label?: string;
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
  getMemoryLinks: (signal?: AbortSignal) => http.get<MemoryLinks>('/extras/memory/graph', signal),
  recallMemory: (
    query: string,
    opts: {
      limit?: number;
      includeSuperseded?: boolean;
      includeArchived?: boolean;
      includeSkipped?: boolean;
    } = {},
    signal?: AbortSignal,
  ) => {
    const params = new URLSearchParams({ query });
    if (opts.limit) params.set('limit', String(opts.limit));
    if (opts.includeSuperseded) params.set('include_superseded', 'true');
    if (opts.includeArchived) params.set('include_archived', 'true');
    if (opts.includeSkipped) params.set('include_skipped', 'true');
    return http.get<MemorySearch>(`/extras/memory/recall?${params}`, signal);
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
  /** `log` also starts the change log of a folder in use. It never declares the format. */
  initMemory: (log = false) =>
    http.post<{ success: boolean; root: string }>('/extras/memory/init', { log }),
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
  /** `repair` marks a change worked out here. The server refuses it for an index in two spellings. */
  writeMemoryNote: (path: string, content: string, version: string, repair?: true) =>
    http.put<MemoryNote>('/extras/memory/notes/content', { path, content, version, repair }),
  moveMemoryNote: (path: string, newPath: string, version: string) =>
    http.post<MemoryNote>('/extras/memory/move', { path, new_path: newPath, version }),
  /** A note's text with its next review set, for a draft or a preview. Nothing is written. */
  planMemoryReview: (
    content: string,
    plan: { confirm: true } | { days: number } | { until: string },
  ) => http.post<{ content: string }>('/extras/memory/review/plan', { content, ...plan }),
  /** The text with its frontmatter changed, and what that says then. Nothing is written. */
  planMemoryProperties: (path: string, content: string, edits: MemoryPropertyEdits) =>
    http.post<{ content: string } & MemoryPropertyState>('/extras/memory/metadata/plan', {
      path,
      content,
      ...edits,
    }),
  /** Marks a note as no longer applying. Its text stays, and `restoreMemoryNote` takes the mark off. */
  archiveMemoryNote: (path: string, reason: string, version: string) =>
    http.post<MemoryNote>('/extras/memory/archive', { path, reason, version }),
  restoreMemoryNote: (path: string, version: string) =>
    http.post<MemoryNote>('/extras/memory/restore', { path, version }),
  deleteMemoryNote: (path: string, version: string) =>
    http.delete<{ success: boolean; path: string } & LogFailure>('/extras/memory/notes/content', {
      path,
      version,
    }),
};
