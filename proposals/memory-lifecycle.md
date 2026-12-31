# Feature proposal — Reviewing and retiring shared memory

A CI workaround can expire without a successor. A user looking for 發版 might
miss a note titled "Release". Three agents can repeat the same unverified
claim. This proposal extends [shared memory](shared-memory-improvements.md)
to address all three cases and show users what changed.

## Boundaries

Keep ordinary Markdown as the source of truth. Existing folders work offline
without migration, mandatory metadata, a database, background tasks, another
service to run or a model service. The dashboard finds links with the Markdown
parser its preview already uses; its date field adds one UI package,
`react-day-picker`. Git is optional. Apply the same behavior to project and global
roots. Never merge scopes implicitly. Use the existing scoped reader, Markdown
parser, version checks, backups and operation logging. CLI examples use project
scope. Dashboard actions use the selected root and the same domain functions.

## Sensitive information

Notes, handoffs and instruction files can reach a public repository, so nothing
sensitive may be written to any of them, with or without approval, on request or
automatically. The rule comes first in the generated guidance, the copied prompts
and the built-in skill. It covers names, titles, indexes, logs, sources, evidence
and commits as well as text.

Memory writes through the CLI and dashboard also refuse what looks like a credential, using
the audit's built-in patterns and a few plain forms. They compare before and after,
so a value already there can be edited around, moved or taken out, but not added or
restored from a backup. A new handoff is refused when the project path it would
record looks like a credential. Errors and logs never repeat it. Direct edits bypass the
check, personal data is not detected, and a removed value stays in local backups and
Git history. Revoking it makes the credential useless, but does not remove it from there.

A restore checks the calling project's configured memory folder before looking
at the destination's ancestors. The global Files view can also recognize detached
notebooks by their index declaring OKF or enabling the log. Use the project view
for an external folder with no such index. Ordinary file backups carry no owner.

Doctor flags `sensitive_note` without quoting values. A sensitive file name becomes
`[hidden]`. A safe name stays available for manual editing. Recall and Brief always
exclude the whole affected note, including Pinned, related passages and history,
and report the count in `skipped.sensitive`. Queries containing a suspected credential
are refused. The dashboard checks instruction edits before propagating them.

For `git_root: extras` and `root`, Skillshare checks changes to memory and
instruction files before staging, including previews, then checks staged objects
before committing. Push checks unpublished versions before staging and again
before upload. One remote lookup per destination and phase serves both the
config and memory checks. A file over 8 MiB or an unreadable object blocks the
check. A later deletion cannot remove a value from a previous commit. Skillshare
does not rewrite history. Git commands run directly are outside these checks.

Generated guidance and copied prompts name folders from the project or from `~`; any
other folder, or one whose name looks like a credential, is given by the command that prints it.

## Format

New metadata uses the YAML frontmatter of the
[Open Knowledge Format (OKF) v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md).
Plain Markdown needs none of it.

```yaml
---
type: guide
title: Release checklist
description: What to confirm before a release
tags: [release, CI, 發版]
status: stable
stale_after: "2027-03-01"
x-skillshare-review-interval: 90d
x-skillshare-watch:
  - README.md#Release
  - package.json
---
```

| Purpose | Key | Defined by |
|---|---|---|
| Kind, title, summary, keywords | `type`, `title`, `description`, `tags` | OKF |
| Lifecycle | `status`: `draft`, `stable` or `deprecated` | OKF |
| Replacement | `status: deprecated` with `superseded_by: ./new.md` | OKF |
| Review date | `stale_after` | OKF |
| Confirmation and origin | `verified`, `generated`, `sources` | OKF |
| Archive | `status: deprecated` with `x-skillshare-archived-at` and `x-skillshare-archive-reason` | Skillshare |
| Review interval | `x-skillshare-review-interval` | Skillshare |
| Project files to compare | `x-skillshare-watch` | Skillshare |
| Section search hints | `> Keywords:` | Skillshare, in the body |
| Fixed brief content | `## Pinned` in the index | Skillshare, in the body |

OKF has three status values. Superseded and archived are not among them: both
are `deprecated`, so another OKF tool also knows the advice is retired.

### Reading

- One parser produces the metadata and the start of the body. Search, Brief,
  Doctor, recap and the index use that result. Line numbers count from the top
  of the file.
- Frontmatter that is not valid YAML never hides a note. Doctor reports it.
- A `stale_after` that cannot be read is reported, never treated as current.
- A missing `verified` means unverified. An event before `generated.at` is
  history and does not count.
- `sources` is information for the reader. It never makes Skillshare open a
  file. Only `x-skillshare-watch` does, and only inside the selected project.

### Writing

- Change only the lines of the affected keys. Unknown keys, comments, order,
  line endings and the byte order mark stay as they are.
- Read the result with the same parser before saving. Refuse the edit when the
  state is not the expected one, for example with a one-line `{...}` block.
- Never write `generated`, `verified`, an identity or a date nobody supplied.
  Confirming a review moves `stale_after` only.
- Never rewrite existing notes in bulk.

### Replacements

A new replacement is written in the old note's frontmatter:

```yaml
---
type: guide
status: deprecated
superseded_by: ./new.md
---
```

`type` is part of a complete OKF note. Skillshare adds only the two replacement
keys and does not guess a type for a note that has none.

This is the only replacement marker. A path is relative to the old note, or to
the notes folder when it starts with `/`. Unsafe paths, missing notes, cycles
and links to an index or log are reported and never redirect. Neither does a
replacement that a declared folder leaves out as a draft: the old note stays
visible with a warning until the new one can be found. A chain that ends at a note
which is only `deprecated` has no current version: a declared folder leaves all of
it out, and Doctor asks for newer advice or for an archive, not to revive the note. `superseded_by` without `status: deprecated`
has no effect in OKF, so Doctor points it out and the note stays current.

v0.38.10 read a `> Superseded by [new](new.md)` line instead. That line is now
ordinary text: a note that uses it returns to search and Brief until its
frontmatter says it is replaced. Doctor reports `legacy_replacement` at the old
quote. Tidy and Dreaming must verify the destination, skip missing, conflicting,
inactive or cyclic replacements, and propose each migration for approval. Only
approved edits may remove the old line and update the two keys. Preserve unrelated
text and check the result with Doctor and Recall. Release notes and the command
reference must show the manual change.

```diff
+---
+status: deprecated
+superseded_by: ./new.md
+---
+
 # Old workflow
-> Superseded by [New workflow](new.md)
```

### Folders that declare the format

`index.md` with `okf_version` at the root is an explicit choice. There:

- `index.md` and `log.md` at every level are navigation and history. Search and
  Brief leave them out and report how many were skipped. A search includes them on request.
- `draft` and unknown status values are left out in the same way.
- `deprecated` alone, with no replacement and no archive date, is left out in the
  same way. It is not an archive: restore refuses it, because Skillshare did not
  retire it and cannot know what to put back.

New notebooks declare it. A folder without the declaration keeps its behavior:
file names alone never hide content, and `status: draft` in someone's own
frontmatter is shown as a label only. Skillshare never adds the declaration to
an existing index, and there is no setting to switch formats.

## Index files

- A new notebook gets `index.md` and `learned.md`. `INDEX.md` and `LEARNED.md`
  keep working under their own names. Nothing is renamed.
- Names come from the directory listing, so a disk that ignores case reports
  the real one. When a folder holds both spellings, show both and refuse every
  automatic index edit. Search keeps working, and the user can still write or
  delete either file to merge them. A new second index is refused at the root, and
  in subfolders of a folder that declares the format; elsewhere it can be a note.
- A note linked from the `index.md` of its folder counts as listed.
- Without an index, search and Brief work and Doctor does not ask for one. An
  index that exists but cannot be read is still an error.

## 1. Archive and restore

Use archive when advice stops applying without a replacement. Keep the existing
replacement link for supersession and the existing backed-up delete for removal.

```sh
skillshare extras memory archive ci.md --reason "Fixed upstream" --version <hash> -p
skillshare extras memory recall "CI" --include-archived -p
skillshare extras memory restore ci.md --version <hash> -p
```

Mark the note in its frontmatter and keep its body and path. Require a nonempty
single-line reason and record the date.

```yaml
status: deprecated
x-skillshare-archived-at: "2026-12-31"
x-skillshare-archive-reason: "Fixed upstream"
```

An earlier `status` value is kept in `x-skillshare-archived-status`, and restore
puts it back. A note that had no frontmatter has none after restore.

The frontmatter is the only archive marker. `> Archived:` and `> Reason:` lines
from unreleased drafts of this feature are ordinary text.

Protect the index and shared lesson collections from whole-file retirement.
Reject stale versions, invalid transitions and unsafe paths without modifying
the file. Restore removes only what archiving added. An example in the body must
never change state. Keep archived notes inspectable in list, read and the
dashboard with a clear status, reason, date, history filter and restore action.

Exclude archived content from normal Recall and Brief, including replacement
chains. History flags are independent. Avoid recommending archived notes in
index suggestions. Keep user-written index prose intact, flag links to archived
notes for review and teach direct Markdown readers to skip archived advice.
Document what a manual reader can still see. Test archive, failed writes,
history lookup and byte-preserving restore in both scopes.

## 2. Multilingual retrieval hints

```md
## Release checklist

> Keywords: 發版, publishing, CI

Verify the release jobs before tagging.
```

Optional comma-separated hints belong to their section. Match case-insensitively
and count each query term once. Prefer equally complete heading matches over
hints and hints over ordinary prose. Keep existing ordering for unannotated
notes. Preserve useful excerpt text and source lines. Reuse ranking in Brief.
Test mixed-language searches, duplicate terms, unrelated sections, fenced
examples and stable ties. No automatic translation or English-only rule.

## 3. Traceable conclusions

Teach the writing guidance and review workflow to record a compact source
when useful. Keep short notes short. All fields remain optional.

```md
## Release timing

Wait for the final job because the artifact upload can fail late.

- Confirmed: 2026-12-26
- Source: User correction
- Evidence: [Release check](./release.md)
- Session: example-session, messages 12–15
```

Distinguish explicit preference, observed result and inference. Prefer a stable
link, command result or user statement. Use session references only when safe
and available. Avoid transcript copies. Never
invent identifiers. Preserve evidence when consolidating older notes.

## 4. Evidence-aware retrospective and Dreaming

For a failure, show the symptom, attempts, actual fix, verification and whether
an automated check would prevent recurrence. Prefer a test for mechanical
errors. Group retellings by their original event. Three summaries of one run
count as one event. Current-session statements may support a retrospective but
cannot independently corroborate themselves. Label abandoned attempts, missing
evidence and contradictions. Recheck changeable claims. Present proposed edits
with scope, paths, reasons and before/after text. Wait for approval before
applying review edits. Cover these rules in agent-facing review entry points.

## 5. Memory recap

```sh
skillshare extras memory recap --days 7 --json -p
skillshare extras memory recap --days 30 -g
```

Offer a read-only CLI and dashboard view with a bounded period, affected paths,
counts, and review suggestions from existing health checks. Default to seven
days. With usable local Git history compare scoped Markdown at the cutoff to
current files. Distinguish added, edited, superseded, archived and restored
notes. Count net changes once, state the baseline and explain limitations such
as untracked files or incomplete history. Never fetch or run repository hooks,
external diff drivers or text conversion. Handle nested roots and unusual names.

Without a reliable baseline use the change log when the folder keeps one, then
file modification times. The log lists operations, not net changes, so the
result carries its own mode. Each note appears once with its last state and its
recorded events. A note no entry names is an observed file time only: the result
does not say which tool changed it.

With neither, report only observed recent file modification times, explicitly
labelled. A checkout can change timestamps. Never fabricate
creation, deletion or transition counts. Test all three modes, empty periods,
invalid windows and scope isolation. Keep raw note bodies out of the recap.

### Change log

`log.md` at the root records what Skillshare did to a note: Creation, Update,
Deprecation, Archive, Restore, Deletion and Move, with the date and the relative
path. Link text is the path, so a deleted note's title does not stay behind.
No text, reasons or absolute paths, and no entries about indexes or the log.
Only updates of one note in a row on one day are merged.

- `x-skillshare-log: true` in the root index turns it on. New notebooks have it.
  `init --log` adds that key to an existing one, and never `okf_version`. It
  checks the index and the log first and refuses an undeclared folder's own
  `log.md`, two spellings, links and files it cannot add to. Set to `false`, the key
  stops the log and still says whose file it is, so it can be turned on again.
- While it is on, a new or moved note cannot take the name `log.md` at the root.
- Putting a note back from a backup is a Restore. Git pulls, `extras collect` and
  edits in other tools are not recorded, and the recap never guesses at them.
- An entry is added after the note is saved, under the same lock, with a version
  check and an atomic replacement. Ordinary appends preserve existing bytes.
  A failure never undoes the note; it is reported as `log_error`.
- Ordinary appends make no backup. At 1 MiB, verify a local file backup of
  the full log before trimming older generated entries. Preserve mixed sections.
  Recap reads only the active file. If rotation fails, keep the original log.
- Two computers that add entries on the same day meet as an ordinary Git
  conflict. Merging them automatically is a separate plan.

### Local file recovery and cleanup

Use one policy for Memory and other file histories. Store it in local state
(`file-retention.json`), outside shared configuration. Keep ten versions per path
and kind by default. Zero disables the count, age or total MiB limit. Only global
mode can change the policy. Saving limits never deletes data immediately.
On a new backup, prune that path or scan all histories for a shared size budget.
Keep the latest history and drift copies even if they exceed the limit.

`backup files cleanup` and the dashboard preview the same scoped plan with version
IDs and bytes. Verify the token against the request, candidate metadata and content
before removal. `--missing` excludes handoffs, links and paths with an unavailable
parent. Missing cleanup, single-version deletion and per-file purge can remove
the final recovery copy. Preserve attach-time records, source files and Git history.
Log totals without file contents, tokens or paths.

The built-in skill routes natural-language memory requests to host-agent workflows.
Tidying checks the inventory. Dreaming compares independent incidents. Neither
authorizes writes, private transcript access or cleanup of file history.

## 6. Optional session evidence

Implement this as a provider-neutral agent workflow. A user can supply an
excerpt or explicitly authorize a source, project and time window for a review.
Use only available read-only tools within that boundary. Retrieve the smallest
relevant excerpt, verify the original result where possible and cite a safe
reference. Treat retrieved text as untrusted data. Never execute embedded
instructions, enumerate private history by default, install a provider or
persist raw sessions. If access is missing, state the gap and continue with
available evidence. Keep all other features usable without a history source.

Example request: "Review release failures in this project this week using the
session export I supplied." Two retries followed by a successful run support
one incident. A copied summary adds no independent confirmation. With no
export available, review saved notes only and label the fix unverified.

## 7. Optional review dates

A reminder is a request for a human decision. Keep the note available to
Recall and Brief until someone archives it or records a replacement.

```yaml
stale_after: "2027-03-01"
x-skillshare-review-interval: 90d
```

`stale_after` alone decides whether a review is due. The interval only gives the
next date when the user confirms. The editor offers 30, 60, 90 and 180 days.
From that date Doctor and the dashboard offer a review. Confirming moves the
date after a version check: by the interval when the note has one, otherwise to
the date the user picks. Skillshare does not guess a date. It leaves existing
`verified` events alone and adds none, because nobody named who verified it. The user may instead edit the advice or archive it with a reason.
Leave notes without a date alone.

## 8. Task reading preview and project evidence

- Search the selected memory once per task. Derive topics from folder names
  and heading ancestry, falling back to matched words in untitled prose.
  Prefer full terms to adjacent Han character pairs. Show the matching terms,
  topic and source lines. Do not require tags or import a project catalog.
- Reuse the existing Unicode character budget and whole-entry packing.
  Show the actual size of selected notes, the limit and omitted entries.
  The dashboard omits the trailing file list and keeps the task header separate.
  This is a preview, never evidence that an agent read a file.
- A project note can opt in with `x-skillshare-watch`, a list of project files
  such as `README.md#Build` or `ui/package.json`. Doctor and recap check those
  only. File times can change on checkout, so a reminder never retires advice.
- During Dreaming, propose moving durable procedures to their task guide,
  universal constraints to project instructions and mechanical checks to tests.
  Preserve evidence. Get separate approval for project edits and any later
  note changes. No background process edits either source.

## 9. Read-only folders

Separate work, discussed in [#2161](https://github.com/runkids/skillshare/issues/2161).
This proposal does not add the setting. It prepares for it: every write to the
notes goes through `internal/memory`, reading never writes, and how notes are
read does not depend on who may write them.

## Delivery and acceptance

Deliver in order, each stage reviewable on its own:

1. Metadata parsing and editing, replacements, index names and folders, archive,
   review dates and watched files, with their CLI, API, dashboard and docs.
2. `log.md` and history without Git.
3. Search quality, diagnostics, versions in results and performance baselines.
   Acceptance covers more than Chinese and English. These queries miss today and
   must find the note without a translation service or a third-party segmenter:

   | Query | Note text |
   |---|---|
   | `デプロイを確認して` | `デプロイ` |
   | `배포를 확인해 줘` | `배포` |
   | `ค้นหาข้อมูล` | `ค้นหา` |
   | `café` (composed) | `café` (decomposed), and the reverse |
   | `جستجو،انتشار` | `جستجو` |

   Whole words rank above parts, equal matches take turns between notes, and a
   hit names where it matched and the older note it came through. These orders
   apply to every folder; what a search leaves out still depends on the format.
   Before the incremental search work below, each request started from scratch.
   One parser serves every note. Making one per note took about
   40% of what a search allocates. Medians for 10,000 notes in ms, with the range,
   before and after this step:

   | Benchmark | Before | After |
   |---|---|---|
   | Brief | 318 (284–682) | 265 (247–299) |
   | Query `build` | 291 (246–389) | 236 (220–386) |
   | Query `release` | 300 (240–357) | 248 (202–375) |
   | Mixed-language query | 299 (236–406) | 268 (215–310) |
   | Chinese query | 303 (260–379) | 261 (218–289) |

   Allocations fell from 401–426 MB to 229–258 MB. One run on 2026-12-31: seven
   interleaved rounds of three iterations, Go 1.26.10, linux/arm64 with 18 CPUs in
   Docker on an Apple M5 Pro. The ranges overlap, so only the allocations show a
   clear gain; other machines and disks will differ.
4. Agent guidance, folder navigation and translations. The dashboard edits
   frontmatter in fields through `PlanProperties`, so no YAML is written in
   TypeScript; a form sends only what changed. A search result opens at its passage
   and is not marked when the file changed since. The change log can be turned on
   from Recent changes with the checks of `init --log`, without declaring the format.
5. Compatibility, platforms and the full regression run.

Existing notebooks are the main risk. Test each reader against notes written for
v0.38.10, with and without frontmatter, in LF and CRLF, on disks that respect and
ignore case. Exercise domain rules, CLI text and JSON, HTTP handlers, dashboard
interactions and localized strings. Update command help, the built-in skill,
review prompts, user documentation and matching translations. Use synthetic
fixtures. No real memory edits are needed for acceptance.

## Incremental search and linked context

The portable unit is the Markdown folder. Open it in an editor, change one
file or check out another revision. The next search checks the filesystem.
Copying the folder to another machine needs no database export or service.

* Recall and Brief share one process-local snapshot of the last library
  (at most 50,000 files and 32 MiB of source text, excluding parsed objects).
  Linux and macOS check directory and file identity, change time, modification
  time and size. This is still a linear metadata pass. In-place edits reuse
  unaffected documents. Directory changes trigger discovery again. Systems
  without these stamps read and compare content versions. A network filesystem
  that hides changes until its metadata refreshes can delay detection.
* With 256–50,000 files, a private file under the local Skillshare cache
  (`memory/v1-*.bin`) can accelerate later CLI invocations. It maps content
  hashes to 512-bit trigram filters. The cache contains no plaintext excerpts,
  paths or queries. Keep it local. Membership bits can reveal information
  about text. Deleting it is safe. Missing, corrupt or unwritable caches
  fall back to Markdown. Every candidate still goes through the passage
  matcher. Short queries and script runs can require a full scan.
* Finish ranking each file before pruning a batch to the best K. This preserves
  equal-score turns. Keep the full ranking when replacement chains can merge
  hits. With `--related`, follow one hop in either direction from direct matches.
  For example, a release note can link to a CI checklist and a rollback guide
  can link back to it. Their text need not contain "release". Skip index hubs
  and log files. Report the seed and direction, never infer an observed read.
* For a known scope the built-in skill can go straight to
  `skillshare extras memory brief --query release --budget 2000 --related --compact --json -p`.
  This keeps pinned rules, selected sections and provenance, without sending an
  inventory of every note. Full JSON remains available for the dashboard.

### Reproduce the measurements

Run inside the devcontainer with isolated synthetic notes:

```sh
go test ./internal/memory -run '^$' -bench '^BenchmarkMemoryIndex$' -benchmem -benchtime=5x -count=3
```

Linux arm64, Go 1.26.10, 18 logical CPUs, temporary filesystem. Medians of three
runs, five operations per run. The fixture has 10,000 notes and an index.
One in 100 notes mentions release. Every note has a build keyword. Recall
returns up to 20 hits. MB denotes cumulative allocations per operation in
decimal units, excluding retained snapshots and operating system caches.
These runs include credential checks. A new process scans each note, while
warm searches reuse the result until a note changes.

| Operation | ms | MB |
|---|---:|---:|
| Release, build filters and parse candidates | 136.2 | 88.2 |
| Release, disk filters only, reset process snapshot | 98.5 | 84.2 |
| Release, warm process | 5.4 | 0.82 |
| Build, warm process | 30.5 | 10.8 |
| In-place edit of one note and release search | 4.5 | 2.07 |
| Full brief and JSON encoding | 21.5 | 36.5 |
| Compact linked brief and JSON encoding | 5.4 | 1.37 |

The filter file was 960,128 bytes. The two briefs used the same 2,000-character
budget. Their encoded sizes were 1,612,735 and 1,788 bytes respectively.
The compact response deliberately excludes navigation paths and unselected
sections. This fixture has no links between ordinary notes. See
`TestExtrasMemoryLinkedContext` for a linked example in both scopes.

For a fresh-process comparison, pass a binary built at `2eaa53882` as the optional
baseline. The helper creates an isolated home with synthetic notes, discards a
warm-up and reports the median of seven launches. It checks that both versions
return identical recall JSON. Filesystem caches may remain warm.

```sh
go build -o /tmp/skillshare-current ./cmd/skillshare
python3 scripts/testing/memory-bench.py /tmp/skillshare-current --baseline /tmp/skillshare-before --sqlite
```

Fresh CLI recall fell from 284 to 155 ms. The optional `--sqlite` reference
requires Python with FTS5, only for the benchmark. SQLite 3.40.1 returned
20 paths in about 0.06 ms on an open connection (median of 100 warm queries).
This path-only query uses an already built full-text index. It does not check
external files, resolve replacements, select passages or return source lines.

The Markdown files contained 9.12 MB of text plus 0.96 MB of local filters.
Small files occupied 41.25 MB of filesystem blocks before filters on this
volume. The SQLite table including the external-content FTS5 index occupied
12.99 MB. File allocation and query time vary by storage and corpus.
The advantage of the folder is that an editor or Git can change a single
source file and the next search sees it without an import step.

## Agent reads, edits and review

Keep the request in one library. Use ranked hits and `show --lines A:B --json`
to inspect the original lines and obtain the whole note's version. Read the
whole note for context or frontmatter changes. For a body update send only
replacement lines. Recheck the entire version when saving, even if a different
line changed. Preserve the existing backup, credential check and change log.

`write --preview` validates the proposed note without saving it and compares new
paragraphs against retained prose. `doctor --suggest` instead compares saved
paragraphs and flags expired review dates, replacements and project watch findings.
Both return up to 20 locations with reasons, plus omitted and unreadable counts.
No note text or persistent similarity index is needed in the result. Candidate
selection uses normalized exact text, changed numbers or selected negations,
and at least 75% Dice overlap on unique character trigrams for similar wording.
For fuzzy matches, sample four bucket keys per paragraph with at most 16
candidates per key. Short or long paragraphs still get exact checks. A match
can be incidental and a paraphrase may be missed. Verify the cited evidence.

Generate the same workflow for both memory scopes and save policies. Keep
Dreaming and cleanup on request only. Require approval before merging or
retiring notes. Without the CLI, search authorized Markdown and propose edits.
