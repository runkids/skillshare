# Shared Memory Notes

Use when changing `internal/memory`, `extras memory`, memory reading guidance, or the dashboard Memory tab.

`internal/memory` owns note discovery, bounded UTF-8 reads, content-version
writes/deletes/moves, backups, index inspection/link append, and scope/hash-marked
guidance. CLI `extras memory` and dashboard handlers share its store and existing
extra source resolution. Initialization preserves notes and creates missing
`index.md`/`learned.md`; the source-only extra requires no targets. `library.go`
finds root files by the name on disk, so `INDEX.md`/`LEARNED.md` keep working.
Both spellings of an index, in any folder: report the conflict and offer no other
fix for either (links, duplicates, review). Dashboard fixes send `repair: true`, which
`RefuseRepair` rejects for them; undoing a fix is the user's own edit and is not refused; search works, and the user can write or delete either
file to merge them. A new second index is refused at the root, and in subfolders of a
declared library. No index is not a finding. Only an empty folder gets `okf_version: "0.3"` in its new index; it alone
makes Recall and Brief leave out indexes, logs, drafts, unknown and bare
`deprecated` statuses, counted in `skipped`. Unsupported
notes remain listed and do not block valid notes. `PlanIndexLink` previews the exact append. Applying rechecks the target's archive state,
index version and optional preview token under the write lock, backs up the index and preserves a created
note if linking fails. Broken and archived links are reported for the index that holds them (subfolders only when
declared); taking one out keeps the text beside it.
The CLI and `handler_memory_tools.go` share request-scoped operations in
`internal/memory`. `scanCatalog` visits readable and invalid notes once, resolves
whole-note replacement chains and retains only metadata.

The dashboard relation map combines the note list with `GET /api/extras/memory/graph`.
`ReadGraph` returns local links between listed notes and retired paths, without
note text. The browser walks links breadth-first from the index. At a retired
note it follows only the replacement. Reachability says nothing about what an
agent actually read. Only the explicit add action writes an index link.

Recall ranks Markdown passages by task terms, a whole word above a part of one, and
gives equal matches one passage per note in turn. Topics follow directory and heading
ancestry with a matched-word fallback. `fold` (NFC, lower case) makes text and query
comparable. Without the full term, `task.go` tries at most 32 adjacent Han pairs and the
longest shared stretch of Katakana, Hangul, Thai, Lao, Khmer and Burmese runs. The
server sends `terms`, `missing` and `where`; the UI never splits a query itself.
Search and advisory scans count unreadable entries. Lists and regular checks fail on unreadable folders.
CLI `show --lines A:B` keeps the whole-file version. `write --lines` splices body lines
in `lines.go` before the locked write. `write --preview` checks the draft without
saving. It and `doctor --suggest` compare Markdown prose locally (`suggestions.go`,
`similarity.go`). Matches are review candidates only.
Search rechecks files on every request. `search_index.go` can reuse the last notebook's parsed passages.
`signature.go` caches content hashes and trigram bit sets locally. See `BenchmarkMemoryIndex` in
`proposals/memory-lifecycle.md`. CLI `--related` follows local links and backlinks once. A queried
`brief --compact --json` omits navigation paths and lists only included sections.
Brief reuses that scan for ranked excerpts and current
index links, reserving space for pinned guidance first. Brief sections
report inclusion, topic, matched words and character counts. JSON also
reports the budget, used characters and archived, superseded and skipped note counts. Repeated `exclude` keys skip optional
entries without counting them as budget omissions. Doctor groups normalized
paragraphs by digest and reports index and replacement problems without writes.
Project Doctor and recap check `x-skillshare-watch` entries (`file#Heading`)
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

`parseMeta` is the only frontmatter reader; it returns the OKF v0.3 and flat
`x-skillshare-*` keys, their problems and the body offset. `editMeta` changes whole
lines of the named keys, reparses the result and refuses what it cannot edit safely.
Unknown keys, comments, line endings and the BOM stay. Never write `verified`,
`generated` or an unsupplied date, and never edit YAML in TypeScript. `PlanProperties` (`/api/extras/memory/metadata/plan`) does the same
for the Properties form: a field left out keeps its lines, a new interval never moves an existing date, and
removing a replacement names the status. There are no
quote markers. Doctor flags v0.38.10 replacement quotes as `legacy_replacement`
for approved migration during Dreaming. They never redirect.

Superseded is `status: deprecated` with `superseded_by`. Archived is
`status: deprecated` with `x-skillshare-archived-at`/`-archive-reason`. `Archive`
and `Restore` are versioned writes of those keys only; an index and a lessons
file are refused, and so is restoring a bare `deprecated`. Brief omits archived notes. Recall includes them only
with `History.Archived`. Doctor skips their text comparison and reports index
links to them as `archived_link`. `> Keywords:` quote lines in a section are
retrieval hints parsed from the Markdown AST, so fenced examples stay prose.
Doctor reports `review_due` once the moment in `stale_after` has passed: a plain date
means midnight UTC, whatever the host's time zone. Archived notes, resolved replacements
and notes that `skips` calls `deprecated` are left out, also of Watch; a note without a
date is never stale. `x-skillshare-review-interval` only gives the next date. `PlanReview`
(`/api/extras/memory/review/plan`) returns changed text for the dashboard to save
with a version. Without an interval it asks for a date. The reminder does not
change what Recall and Brief include. Search extracts keyword hints while splitting
sections, leaving pinned Markdown unchanged.

`Recap` reads note bodies locally but omits them from its report. It compares the tree
with the last commit before the period through Git plumbing in `internal/gitenv`
(no fetch, no prompt, blob sizes checked before reading). Partial clones,
shallow history without a baseline, untracked folders and Git failures fall back to the
change log (`log` mode: recorded operations, each note once with its events), then to file
modification times, and name the reason as a limitation code. A note without an entry
is `modified` with its file time only.

`log.go` keeps the change log. `Write`, `Delete` and `Move` call `logChange` after the note is
committed, under the same lock; a failure goes into `Note.LogError` (`log_error`) and
never undoes the note. Only `x-skillshare-log: true` in a root index turns it on
(`library.log`): new folders have it, `Init(root, true)` adds it after `checkLog`. Entries
hold a date, an event and paths. Index, log and starter writes are not events. `addToLog` parses the
file before and after each append. At 1 MiB, `nextLog` trims old generated entries
only after planning a rotation. Publishing requires a verified local backup. Recap
uses the active log only. The same `backup files` retention applies to rotated logs. `RestoreBackupIn` checks the caller's
memory root first, including external sources, then looks for the owner on disk. A new way to change a note must go through these functions, or the log misses
it; `extras collect` and Git pulls do.

Sensitive information: `privacyRule` opens every guidance block, and `agentPrompt`
(`ui/src/components/memory/memoryView.ts`) puts `memory.privacyRule` before every copied
text; Brief has one line instead. A new prompt must go through it. A copied text names a folder
only by the server's `root_label`, `project_label` or `projectLabel` (`memory.PathLabel`), which
is empty for a private or credential-like path; the text then says how to find it. `audit.AddsSecret` compares the text before and after a write
with the built-in `hardcoded-secret-*` rules, whatever the user's audit settings, and a few
plain forms that audit scans do not use. Each line of a private key counts, so replacing a key
is an addition. `refuseSecret` calls it in `Write`, `Move`, `Archive`
and handoffs before anything is written, and `RestoreBackup` on the content it is about to
write (`RestoreFileBackupIf`). Only what a write adds counts, so a value can be taken out.
Errors go through `SafeError`, logged names and messages through `Loggable`/`LoggableArgs`. Direct edits bypass write checks. Personal data can pass.
Doctor flags `sensitive_note`. Recall and Brief always skip it (including Pinned)
and count it in `skipped.sensitive`. For root/extras Git scopes, `internal/git/memory_guard.go`
checks notes and instructions in the worktree, index and unpublished history.

`Note` includes the file's UTC `modified_at` and a `starter` flag for content that
exactly matches an untouched built-in starter, old or new. The dashboard lists up to four
recently modified readable non-starter notes and links to the existing Memory
browser; its summary uses the unfiltered notes even while searching.
The dashboard uses `/api/extras/memory/recent`: it counts entries from metadata
and reads the root index and lessons file, each in every spelling found, plus at most four
recent candidates. The full list and
content APIs remain available to the Memory browser. More actions switches between source and preview.

`memory.Instructions` generates CLI and dashboard guidance for both modes.
It names the index as it is on disk (or says there is none, or two), scopes recall and explains both handoff scopes.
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
broken/`mixed_modes` (files in `blocks`); naming it with a mode rewrites every
block it reads that differs. A switched or added block takes along its readers'
other blocks; a hand-edited one is skipped as `modified`.
Intact outdated blocks can be updated after review; modified/malformed blocks
are protected. Non-UTF-8 instruction files are reported as broken/unsupported
and skipped without rewriting their bytes; instruction files have no size
cap, and known character limits are review warnings. Guidance paths inside a project are relative to the project root;
other folders start with `~/`, and one outside home is
described by the command that prints it (`folderName`), so a committed file holds no private path. GET reports file-based configuration state,
never agent reads. Fresh-session read events verify by hand.

The Memory tab puts the notes first. One line above them says how many targets
read them; files to decide on show under it. Its **Details** hold
connected targets and the read check; **Reading path** opens the
AGENTS.md tab's dialog. The task preview
(2,000, 6,000 and 20,000 character budgets), review prompts and read-only recap
sit beside the **Notes** heading, guidance copy in the connection settings.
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
backed-up replacement. History/restore links open Backup → Files filtered by absolute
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
