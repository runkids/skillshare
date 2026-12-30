# Feature proposal — Reviewing and retiring shared memory

A CI workaround can expire without a successor. A user looking for 發版 might
miss a note titled "Release". Three agents can repeat the same unverified
claim. This proposal extends [shared memory](shared-memory-improvements.md)
to address all three cases and show users what changed.

## Boundaries

Keep ordinary Markdown as the source of truth. Existing folders work offline
without migration, mandatory metadata, a database, background tasks, new
dependencies or a model service. Apply the same behavior to project and global
roots. Never merge scopes implicitly. Use the existing scoped reader, Markdown
parser, version checks, backups and operation logging. CLI examples use project
scope. Dashboard actions use the selected root and the same domain functions.

## 1. Archive and restore

Use archive when advice stops applying without a replacement. Keep the existing
replacement link for supersession and the existing backed-up delete for removal.

```sh
skillshare extras memory archive ci.md --reason "Fixed upstream" --version <hash> -p
skillshare extras memory recall "CI" --include-archived -p
skillshare extras memory restore ci.md --version <hash> -p
```

Store a recognizable top-level marker at the start of the file. Preserve the
body and path. Require a nonempty single-line reason and record the date.

```md
> Archived: 2026-12-31
> Reason: Fixed upstream
```

Protect INDEX.md and shared lesson collections from whole-file retirement.
Reject stale versions, invalid transitions and unsafe paths without modifying
the file. Restore removes only the generated prefix. A fenced example must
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
and available. Avoid private paths, credentials and transcript copies. Never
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

Without a reliable baseline report only observed recent file modification
times, explicitly labelled. A checkout can change timestamps. Never fabricate
creation, deletion or transition counts. Test both modes, empty periods,
invalid windows and scope isolation. Keep raw note bodies out of the recap.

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

## 7. Optional review intervals

A reminder is a request for a human decision. Keep the note available to
Recall and Brief until someone archives it or records a replacement.

```markdown
> Verified: 2026-12-01
> Review after: 90d
```

Use adjacent lines in a top-level quote. The editor offers 30, 60, 90 and
180 days. On the due date, Doctor and the dashboard offer a review. Confirming
updates only the date after a version check. The user may instead edit the
advice or archive it with a reason. Ignore fenced examples and leave existing
notes without a schedule alone.

## 8. Task reading preview and project evidence

- Search the selected memory once per task. Derive topics from folder names
  and heading ancestry, falling back to matched words in untitled prose.
  Prefer full terms to adjacent Han character pairs. Show the matching terms,
  topic and source lines. Do not require tags or import a project catalog.
- Reuse the existing Unicode character budget and whole-entry packing.
  Show the actual size of selected notes, the limit and omitted entries.
  The dashboard omits the trailing file list and keeps the task header separate.
  This is a preview, never evidence that an agent read a file.
- A project note can opt in with `> Watch: README.md#Build` or
  `> Watch: ui/package.json`. Doctor and recap check explicit project sources
  only. File times can change on checkout, so a reminder never retires advice.
- During Dreaming, propose moving durable procedures to their task guide,
  universal constraints to project instructions and mechanical checks to tests.
  Preserve evidence. Get separate approval for project edits and any later
  note changes. No background process edits either source.

## Delivery and acceptance

Ship these parts together. Exercise domain rules, CLI text and JSON, HTTP
handlers, dashboard interactions and localized strings. Update command help,
the built-in skill, review prompts, user documentation and matching translations.
Include a runbook covering a bilingual note, archive and restore, both recap
modes and a review with and without supplied evidence. Use synthetic fixtures.
Verify the dashboard in a headless browser, run the repository checks and
review the resulting diff. No real memory edits are needed for acceptance.
