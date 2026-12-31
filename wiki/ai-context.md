# AI Context Router

This page is the complete in-repository manual for maintaining agent documentation routing without an external skill. Load it with `python3 scripts/ai-context.py ai-context`.

Run `python3 scripts/ai-context.py --version` to identify the installed copy. Before upgrading, compare the script and manual with their original release tag. Save `list`, `check` and the rendered topics, test the new script with a copy of the config and compare outputs before switching.

## Layers

1. **Kernel:** root `AGENTS.md`, loaded for every task. It contains only universal rules and topic triggers.
2. **Scoped instructions:** package- or app-specific nested `AGENTS.md` files. Every scoped file must be loaded by at least one topic.
3. **Topics:** `wiki/ai-context.json` maps topics to complete files or exact headings. `scripts/ai-context.py <topic>` prints only those sections.
4. **History:** `wiki/history/` stores milestone logs in their original language. History is not loaded by default and is indexed in `wiki/README.md`.

`wiki/ai-context.json` is the single source of truth. The tables in `AGENTS.md` and `wiki/README.md` are discovery mirrors.

## Load context

Run commands from the project root. From `wiki/`, use `python3 ../scripts/ai-context.py list`. For shared installations, use absolute paths for the script, root and config when changing directories.

Load a clear table match directly. Use `python3 scripts/ai-context.py list` to discover topics. If you know only a symbol, `python3 scripts/ai-context.py --find <symbol>` reports its first matching line per topic. Search is literal and case-sensitive. A miss prints nothing. Read failures stop the entire request.

For an ambiguous task, try `python3 scripts/ai-context.py --suggest "release checklist"`. It ranks up to three topics by matching terms in names, optional topic `aliases` (a list of strings), descriptions, headings and routed text. Each recommendation adds a matched term. Ranking favors shorter guides and filters weak matches in long prompts. A matching shared rule can make extra topics unnecessary. Use aliases for translations. Verify the choices before loading them. The estimate includes separators and excludes the final newline.

Use `python3 scripts/ai-context.py --pack frontend motion --budget 24000` to reuse repeated or nested sections in source order. Conflicting orders can require repeats. The optional limit counts UTF-8 stdout bytes including markers and the final newline. Statistics go to stderr. An insufficient budget or missing requirement fails without emitting context.

For single-call integrations, run `python3 scripts/ai-context.py --pack --suggest "release checklist" --budget 32000` locally before inference. Send the task, shared rules and stdout once. Topic names and diagnostics stay on stderr. Empty stdout with exit 0 means no recommendation. Check whether the shared rules suffice before proceeding.

Load one topic by name. Multiple names print in order, including repeated sources. Edit the files named in the output comments.

## When Documentation Must Change

Update documentation in the same change that makes it stale:

| Change | Update |
|---|---|
| Changed behavior described by a topic | That topic page |
| Found documentation that contradicts code | Verify the code, fix the documentation, and mention it in the handoff |
| Learned a cross-task lesson from a failure | A one-line behavior rule in the kernel plus the procedure in its topic |
| Finished a milestone | `wiki/history/<milestone>.md` and the `wiki/README.md` history index |
| Added a recurring kind of task | A new topic, JSON entry, and both topic tables |
| Added a nested `AGENTS.md` | Map it to a topic |

Do not put volatile state in the wiki, including progress counts, current owners, or today's blocker. Keep that information in the tracker.

## Evidence and review

For consequential claims (safety, compatibility, limits or verification), keep a nearby source path/heading, test or decision reference, its revision/date when relevant, and status: observed, intended, inferred or unresolved. Distinguish a recorded test result from a current guarantee. Reuse existing evidence; no new metadata system is needed.

When a topic is incomplete, stale or contradictory, follow its source comments and inspect the relevant raw file, code, tests or decision. Load only what resolves the gap. Record unresolved conflicts rather than silently treating implementation as policy.

Before moving text, changing heading levels or editing a route, capture each affected topic with `python3 scripts/ai-context.py <topic>`. Include every topic that uses the edited page. Keep the output outside the wiki. After editing, run the same commands and compare the text. Account for each removed instruction, especially limits, verification and rollback steps. If the original output is unavailable, report that gap.

For example, a new `## Recovery` after `## Deploy` moves rollback steps out of a route selecting `Deploy`. Both headings still exist and `check` can pass. Keep recovery under `### Recovery` or map the new section explicitly if deployment still needs it. Verify the rendered procedure against its source.

Add `"required": ["Run these inside the devcontainer:"]` beside a topic's `sources` to make `check` and `--pack` fail when the selected text loses a case-sensitive single-line substring. Source labels do not count. A matching example or comment can still pass. Review the surrounding procedure.

Use `python3 scripts/ai-context.py --diff HEAD` to compare all topics with a local commit, including route changes. Both versions use the current renderer. Review lost baseline requirements and multi-word inline code. A location in another configured guide may be a pre-existing example. A missing match can mean an edit, deletion or move outside configured documents. Differences exit 0, read errors exit 1. The baseline needs tracked regular files and config under the project root. For symlinks, external configs or uncommitted baselines, compare saved output instead.

## Adding or Changing a Topic

1. Put the content in `wiki/<page>.md`. A topic should represent a recognizable kind of work, not one ticket or file.
2. Map it in `wiki/ai-context.json` using a complete file or exact heading.
3. Add it to the tables in `AGENTS.md` and `wiki/README.md`.
4. Run `make docs-check`.
5. Render the topic and read it as an agent would; it must be sufficient on its own for the task.

Heading references must be unique and exact. A section ends at the next heading of the same or higher level. Never use line ranges.

## What Check Enforces

- Every path stays inside the repository and exists, and every heading matches exactly once.
- `AGENTS.md` and every topic stay within byte budgets. Split an over-budget topic instead of raising its cap.
- Every JSON topic appears in `AGENTS.md`.
- There are no orphans:
  - every non-history wiki page is loaded by a topic;
  - every history file is indexed in `wiki/README.md`;
  - every nested `AGENTS.md` is loaded by a topic.

Discovery matches nested instruction filenames case-insensitively. The six public `understand/agents.md` pages describe the Agents feature. Keep these exceptions exact so new instruction files still need a route. Only genuine human-only exceptions belong in the JSON `unrouted` map, and every exception requires a reason.

## Skills and CI

Skills retain workflow phases, report templates, and helper invocation. They load the applicable topic before acting; repository rules must not exist only in a skill.

Run `python3 scripts/ai-context.py check` to check routing alone. `scripts/docs/check-links.py` separately validates relative Markdown links in routed sources and the wiki. Both checks run through the `Makefile` `docs-check`/`check` targets and the test and website workflows. After changing the router, run:

```sh
make docs-check
```
