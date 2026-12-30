# Shared Memory Notes

Use when changing `internal/memory`, `extras memory`, memory reading guidance, or the dashboard Memory tab.

`internal/memory` owns note discovery, bounded UTF-8 reads, content-version
writes/deletes/moves, backups, index inspection/link append, and scope/hash-marked
guidance. CLI `extras memory` and dashboard handlers share its store and existing
extra source resolution. Initialization preserves notes and creates missing
`INDEX.md`/`LEARNED.md`; the source-only extra requires no targets. Dashboard
initialization requires both readable starters and the configured extra; note
creation repairs missing starters before using the refreshed index. Unsupported
notes remain listed and do not block valid notes. `PlanIndexLink` previews the exact append. Applying checks the index
version and optional preview token, backs up the file and preserves a created
note if linking fails. Broken links are reported without rewriting user-owned index sections.
The CLI and `handler_memory_tools.go` share request-scoped operations in
`internal/memory`. `scanCatalog` visits readable and invalid notes once, resolves
whole-note replacement chains, and discards bodies after each visitor. Recall
ranks Markdown passages by task terms. Topics follow directory and heading
ancestry with a matched-word fallback. For unspaced Han text, try at most
32 adjacent pairs after full terms. Brief reuses that scan for ranked excerpts and current
index links, reserving space for pinned guidance first. Brief sections
report inclusion, topic, matched words and character counts. JSON also
reports the budget, used characters and archived and superseded note counts. Repeated `exclude` keys skip optional
entries without counting them as budget omissions. Doctor groups normalized
paragraphs by digest and reports index and replacement problems without writes.
Project Doctor and recap check explicit `> Watch: file#Heading` quotes
against the project root. A newer modification time or an unavailable source
prompts manual review. A `source_missing` finding carries `reason: heading_missing`
only after a successful read. Otherwise it reports `file_unavailable`.
Saving the note resets the comparison. Never follow
links or watch global sources. Evaluation uses synthetic Go fixtures. The browser list adds `superseded_by`
without changing the legacy CLI list or the metadata-only recent scan.

Local handoffs use global or canonical checkout keys. Only the global list
aggregates projects. Updates match stored paths even after checkout removal.
Preview and resume are reads. Mutations and restores share a local file lock.
Deletion requires a completed task, current version and verified backup.
Reused IDs have new versions. Exports carry neither working trees nor shared ownership.
Keep snapshot bodies and owner names out of operation logs.

Prepared writes and deletions recheck the version after backup immediately before
replacement/removal; new notes use exclusive creation to reject concurrent creates.

A note is archived by an exact generated prefix at byte 0 (`> Archived:` date,
`> Reason:` line, blank line, in the note's own line endings). `Archive` and
`Restore` are versioned writes that add or strip only that prefix; `INDEX.md` and
`LEARNED.md` are refused. Brief omits archived notes. Recall includes them only
with `History.Archived`. Doctor skips their text comparison and reports index
links to them as `archived_link`. `> Keywords:` quote lines in a section are
retrieval hints parsed from the Markdown AST, so fenced examples stay prose.
One top-level quote with adjacent `> Verified: YYYY-MM-DD` and `> Review after: 90d`
lines opts a note into review. Doctor reports `review_due` starting on the verified
date plus the positive interval in calendar days, using the host date. Archived
notes and resolved replacements are skipped. No schedule, invalid dates, multiple
schedules and fenced examples produce no reminder. The dashboard checks the
revision and line before offering a versioned date-only edit. Due notes remain
eligible for Recall and Brief. Search extracts keyword hints while splitting
sections, leaving pinned Markdown unchanged.

`Recap` reads note bodies locally but omits them from its report. It compares the tree
with the last commit before the period through Git plumbing in `internal/gitenv`
(no fetch, no prompt, blob sizes checked before reading). Partial clones,
shallow history without a baseline, untracked folders and Git failures fall back to file modification
times and name the reason as a limitation code.

`Note` includes the file's UTC `modified_at` and a `starter` flag for content that
exactly matches an untouched built-in starter. The dashboard lists up to four
recently modified readable non-starter notes and links to the existing Memory
browser; its summary uses the unfiltered notes even while searching.
The dashboard uses `/api/extras/memory/recent`: it counts entries from metadata
and reads at most the two starters and four recent candidates. The full list and
content APIs remain available to the Memory browser. More actions switches between source and preview.

`memory.Instructions` generates CLI and dashboard guidance for both modes.
It keeps the initial index read, scopes recall and explains both handoff scopes.
Brief and doctor are optional. Agents can read Markdown
directly without CLI access. Existing blocks go through the normal review flow.

`handler_memory_guidance.go` only resolves existing target read chains and
instruction assignments into `memory.GuidanceInput` (including which file
receives a new block) and converts results to JSON;
`internal/memory/guidance_plan.go` owns status, plan, and apply
(`GuidanceStatus`, `PlanGuidance`, `ApplyGuidance`), tested against a temp
directory. Plan returns per-file before/after content, skips, reader/size
warnings, and a token; apply recomputes it before backed-up writes, and a
callback lets the server sync shared copies after each written file. Each file
is checked against its reviewed content and existence before writing, including
after backup. A later conflict preserves that file and reports
`memory_guidance_stale` in the partial result alongside applied paths.
New guidance files use exclusive creation; a competing creator also produces
`memory_guidance_stale` without overwriting its file.
One plan can add, update and remove intact scoped blocks. Removal leaves
empty files in place and preserves unrelated content and assignments.
Assignment, mode changes and selective sync preview the same sync dry runs.
Tokens bind reviewed content, targets and resolved paths. Sync resolves every target name
sharing a path and writes that path once. Import
conversions record the moved text so restore can keep later local edits.
Embedded copies and local lines are checked separately to track guidance ownership.
Each block records its update mode (`passive`, the default and unmarked, or
`active`) in its begin marker, and status is checked against that mode's text.
Plan and apply take a mode per target; a target left out keeps its block's mode.
Targets reading one file share its block, so different modes for one file are
rejected. A target whose live chain holds blocks of both modes is
broken/`mixed_modes`; switching a target that reads blocks in several files is
skipped as `multiple_blocks`, since rewriting one file would leave the others.
Intact outdated blocks can be updated after review; modified/malformed blocks
are protected. Non-UTF-8 instruction files are reported as broken/unsupported
and skipped without rewriting their bytes; instruction files have no size
cap, and known character limits are review warnings. Guidance paths inside a project are relative to the project root;
external sources remain absolute. GET reports file-based configuration state,
never agent reads. Fresh-session read events provide manual verification only.

The Memory tab opens with a manual save/read/cleanup check, a task preview with
2,000, 6,000 and 20,000 character budgets, review prompts and a read-only recap. Guidance copy is
in the connection settings, refresh beside the note search.
The dashboard links to Memory. The recent endpoint includes the source root
without extra note reads. Retrospectives review available session evidence
for durable lessons and separate memory proposals from project-check advice.
Dreaming may propose promoting recurring lessons to a guide, common rule or
test. Project changes need separate approval. Preserve provenance. No private
history scan or transcript archive is required. The dialog shows the full
scoped prompt. Copying stays disabled until
the overview confirms global/project scope and, for projects, the project root.
Both review prompts require versioned CLI writes and stop on a source mismatch,
unavailable CLI, or conflict. The built-in skill routes
to `references/memory-review.md` for host-owned review and approved versioned
writes. Reading guidance suggests review opportunities once, without starting
one. The read prompt omits the test value. Both guidance modes request
decision/lesson provenance and
successful-write reports naming the content, scope and file path. Existing
blocks update only through the reviewed guidance flow. Prompts do not execute
agents or provide read telemetry.

The Memory tab uses the shared tree/Markdown editor. Conflicts retain drafts,
display latest saved content, and require confirmation before a version-checked,
backed-up replacement. History/restore links filter Backup Files by absolute
note path, and a requested path without backups shows an empty state.
Windows history links compare normalized separators while backup API calls retain
the native path; POSIX names retain literal backslashes. Project
backup scope includes its configured memory source and its own handoff store.
Backup handlers hold the configuration lock from scope validation through reads
or restore writes, so removing a memory extra cannot invalidate an active check.
Initialization failures, including partial file creation, are logged.
Dashboard move/rename preserves note content and permissions, creates
missing parent folders, rejects stale versions and existing destinations, and
backs up the source path. Links and path-keyed history remain at their original
paths; index inspection reports broken links after a move. Native automatic
memory, telemetry, and Obsidian integration are outside this boundary.
