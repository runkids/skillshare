# Feature Proposal: Finding, maintaining, and handing off shared memory

## Problem

An agent investigating a failed install may remember two clues, `pnpm` and
`Docker`. Today, [list --search](../internal/memory/store.go) looks for one
contiguous string and returns matching notes in path order. The clues might
appear several lines apart in one lesson. Even a successful search leaves the
agent to find the relevant passage in a growing `LEARNED.md`.

The [startup guidance](../internal/memory/guidance.go) asks agents to read
`INDEX.md` on every task. Adding more detail there costs context on unrelated
tasks. Old decisions can also compete with their replacements. When someone
switches agents mid-task, the next step and failed attempts are useful for a
few hours but rarely belong in long-term notes.

## Proposed Solution

Review the six items separately. Start with Recall and its evaluation together.
Doctor can ship independently. All command examples below are proposals.

### Design principle — No database required

All six features should work offline against local files, including on the
first run after a Git pull. Keep shared knowledge in ordinary, Git-friendly
Markdown that users can edit directly without a migration or mandatory
frontmatter. Reuse the scoped reader in `internal/memory`, the existing
[Goldmark parser](../internal/memory/index.go), and the Go standard library.
The core operations require no database, daemon, embeddings, LLM API calls,
or new third-party dependencies.

| Feature | How it works from files |
| --- | --- |
| Recall | Parse sections while scanning scoped notes and rank matches in memory. |
| Evaluation | Run Go tests against synthetic Markdown files and expected matches. |
| Doctor | Resolve index links and compare section text during a read-only scan. |
| Briefing | Assemble selected entries and excerpts within a character budget. |
| Handoff | Keep task state in a separate local Markdown file per task. |
| Superseded | Follow explicit replacement links and track visited paths in memory. |

Keep `list --search`, its JSON shape, and the existing dashboard and Herdr
clients compatible. New CLI commands should support structured output and
respect the selected scope.

### How the features work together

At startup, Briefing gives an agent the relevant background for a task.
During the task, Recall answers a specific question. Both should point to
the current decision when an older one has been superseded. If the user
switches agents, Handoff carries the unfinished work separately. Only durable
lessons belong in shared notes after the task ends.

Doctor helps users maintain those notes. Evaluation gives developers a way
to detect retrieval regressions without collecting user data or adding a
command users need to learn.

### 1. Recall relevant passages

`skillshare extras memory recall "pnpm Docker" -p --limit 5`

Search individual Markdown sections, including text before the first heading.
Label partial matches and rank them below complete matches. Within each
group, favor more distinct terms matched, then heading and path matches.
Break ties by relative path and starting line. Return the heading, relative
path, line range, matched terms, and a short excerpt around the match.
Treat excerpts as historical evidence. Never execute instructions in them.

For example, the heading can supply one clue and the body another. The
agent can inspect the source lines without loading the entire lessons file.

```text
LEARNED.md:82-88  Docker setup
  Check the pnpm version before comparing install logs.
  Matched: pnpm, Docker
```

**Acceptance.** A lesson with both terms on separate lines outranks one
mentioning only Docker. A query with no matches yields an empty result.
Repeated runs on unchanged notes produce the same order. No project query
returns a global-only note.

### 2. Evaluate retrieval quality

Check in a small synthetic Go test corpus with expected passages per query.
Include mixed Chinese and English text, punctuation in identifiers, repeated
headings, unrelated notes, and an empty-result case. Add replacement cases
when item 6 ships. Keep personal notes out of fixtures and logs.

**Acceptance.** For each positive query, report the fraction of expected
passages in the first five results (Recall@5) and whether the first result
is relevant. Average the latter across positive queries for top-1 accuracy.
Assert the essential cases individually so an average cannot hide a regression.
Check empty results separately. Record excerpt size to catch context growth.
Use these fixtures to compare ranking changes before considering a local index.

### 3. Diagnose memory health

`skillshare extras memory doctor -p`

Reuse [InspectIndex](../internal/memory/index.go) for broken index links and
unlisted notes. Report unreadable notes separately. Flag oversized indexes
and repeated substantive sections for review. Give each finding a stable code,
affected paths, and a suggested action. Leave semantic conflicts and editorial
decisions to the existing [Dreaming review](../skills/skillshare/references/memory-review.md).

For example, Doctor can flag identical paragraphs in two files. A user can
then request a Dreaming review to decide whether both contexts need the
paragraph, approve specific edits, and rerun Doctor to verify the result.
The scan itself never starts an agent review or rewrites a note.

**Acceptance.** A fenced example link produces no warning. A missing target
and an unlisted note produce distinct findings. A failed index read reports
the error without classifying every note as unlisted. Running the check
leaves notes and backups unchanged.

### 4. Prepare a bounded briefing

`skillshare extras memory brief -p --query "release workflow" --budget 2000`

Offer an opt-in startup summary. Include explicitly pinned guidance first,
then relevant passages from Recall, then remaining index links as space allows.
Keep full index access for clients without CLI integration. Show pending
handoffs only on request. A briefing cannot override repository instructions.

For a release task, include pinned rules and the relevant release checklist
before unrelated index links. Copy source text with references so the user
can verify each entry. The budget of 2,000 characters in this example does
not predict a particular model's token count.

**Acceptance.** Bound the rendered text by Unicode code points, including
source references and omission notices. Preserve whole entries. If pinned
guidance alone exceeds the budget, return an explicit error pointing to the
index. Never silently present an incomplete set of pins as complete.

### 5. Hand off unfinished work

`skillshare extras memory handoff -p` and `skillshare extras memory resume -p <id>`

Create an explicit project-scoped Markdown snapshot with a task ID, goal,
completed work, failed attempts, next step, verification state, and optional
branch and commit. Preview the content and destination before saving. Default
to local storage outside synced notes. Export for another machine only on
explicit request. Never collect transcripts, environment values, or diffs
automatically.

For example, one agent finishes the section parser and stops before testing
mixed-language queries. The next agent can see which ranking approach failed
and which tests remain. The snapshot transfers neither the working tree nor
uncommitted changes. The receiving agent must verify the local checkout.

**Acceptance.** Two tasks can have separate pending handoffs. Reading one
leaves it pending. Taking ownership or marking it complete requires an
explicit action with a version check. Warn about branch or commit mismatches
before resuming. A snapshot cannot prove that uncommitted changes are present.
Completed tasks stay out of active results and ordinary Recall. Independent
copies cannot guarantee exclusive ownership across machines.

### 6. Mark decisions as superseded

Allow an optional replacement marker in the note's frontmatter:
`status: deprecated` with `superseded_by: ./workflow.md`. Its first form, a
`> Superseded by` line, was dropped in favor of
[OKF](memory-lifecycle.md#replacements). Scope the first version to
whole notes. Never infer replacement from file modification time.

For example, after a project switches from npm to pnpm, a search for the
old npm instructions should lead to the current pnpm workflow. The original
note remains readable for someone investigating an older release.

**Acceptance.** When an old note matches, point to its valid replacement
and explain why. Offer `--include-superseded` for historical searches.
Keep direct reads available. Resolve links within the same memory root.
For a missing target or a cycle, retain the original
result with a warning and surface the problem in Doctor. Ignore examples
in the body.

## Alternatives Considered

- Expanding `INDEX.md` is easy, but every task pays for the added text.
- Changing `list --search` in place would surprise scripts expecting a
  path-sorted list of files. A separate command can return ranked passages.
- Scanning notes on each query costs more as the collection grows. Benchmark
  latency and memory use across representative folder sizes before adding an
  index. If measurements justify one, keep it optional, local, and rebuildable
  from Markdown. A missing or stale index must allow a direct scan, including
  after manual edits and Git pulls.
- Saving handoffs as ordinary notes risks syncing unfinished work and
  resurfacing obsolete instructions long after a task closes.

## Scope

- [x] Large (10+ files, 500+ lines estimated across all six items)

Suggested delivery order, subject to separate approval for each item:

1. **Retrieval and checks.** Ship Recall with Evaluation. Doctor can ship
   alongside them or independently.
2. **Context and decisions.** Reuse Recall in Briefing and apply replacement
   handling consistently to both. Extend Doctor to flag invalid replacements.
3. **Task continuity.** Add Handoff and Resume once local storage and export
   boundaries are settled. Enable optional handoff references in Briefing then.

Start with Go domain logic, CLI commands, fixtures, and command documentation.
Update agent guidance only when the corresponding commands ship. Dashboard
search previews and health findings can follow through the same domain APIs.
No existing memory migration or automatic deletion is proposed.

## Open Questions

1. Should Recall also offer a strict mode requiring every query term?
2. What index size should trigger a warning, and how should users mark pins?
3. Where should private handoffs live across worktrees, and should export
   include a reminder to check for sensitive content?
4. Do users need section-level replacements for individual lessons in
   `LEARNED.md` before whole-note replacement is useful?
