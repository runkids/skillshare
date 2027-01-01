# AGENTS.md — skillshare

skillshare is a Go CLI with a React dashboard and a Docusaurus documentation site. It synchronizes skills, agents, extras, MCP servers, and plugins across AI coding tools. This file contains only rules needed for every task; load task-specific details through the context topics below.

## Language

- Instruction files, internal documentation, public English documentation, code, identifiers, comments, and commit messages use English.
- Reply to users in their language; default to Traditional Chinese when the user writes Chinese.
- `README.md` is the public English source. Keep translated READMEs aligned with its existing localization conventions. Preserve history files in their original language.

## Always Applies

- **Use executable evidence.** Verify facts that affect conclusions or implementation against current source, configuration, installed versions, or actual command output. Distinguish facts, assumptions, and uncertainty.
- **Preserve user changes and keep scope minimal.** Inspect the working tree before editing, then trace relevant definitions, callers, tests, and existing patterns. Never overwrite unrelated changes or perform opportunistic cleanup.
- **Keep the docs true.** When documentation disagrees with code, verify the code and fix the stale documentation in the same task. Update a topic whenever a change alters behavior it describes. Put completed milestone logs in `wiki/history/` and add them to the index. Run `make docs-check` after documentation changes. The maintenance procedure is in the `ai-context` topic.
- **Run commands in the correct environment.** Execute the skillshare CLI, Go builds/tests, UI tooling, and website tooling inside the devcontainer. The host is only for file edits, read-only searches, Git inspection, documentation checks and the read-only disk report. Load `testing` before execution or debugging.
- **Isolate parallel work.** Use a separate branch and worktree per writer. Prefer the `cow-worktree` skill when installed. Reuse your assigned worktree or create one with `git worktree add` if none is assigned. When disk space runs low, run `make devc-disk` on the host to inspect usage before considering cleanup.
- **Protect local data.** Before authorized worktree removal, confirm work is finished, saved and merged. Stop all writers, check Git status and inventory every ignored file, even inside caches. Keep the worktree if dirty, the inventory is incomplete or any ignored files remain. Never force removal.
- **Verify in proportion to risk.** Start with the narrowest check that proves the change. Reproduce bugs and add regression tests when practical. Never skip, disable, or weaken validation to obtain a passing result.
- **Review finished work.** After completing a requested change, and again before opening a pull request, run the `skillshare-code-review` project skill with `fix` on your own change. A review the user requests stays read-only.
- **Respect authorization boundaries.** Reviews, investigations, and diagnoses are read-only by default. Do not commit, push, publish, deploy, install global tools, or perform destructive or irreversible actions unless explicitly authorized.
- **Use Git safely.** Never overwrite user changes. Worktrees share one `.git`: never run `git stash`, or `git worktree prune` in a container (`testing`). When asked to commit, stage only task-owned files and follow repository conventions; otherwise use an English Conventional Commit with a body explaining why.
- **Keep helper files in the repository.** Put reusable helper scripts in `scripts/<area>/` and test runbooks in `ai_docs/tests/`. Do not store persistent task artifacts outside the repository.
- **Report outcomes precisely.** State what changed, why, actual verification results, limitations, and preserved unrelated changes. Explicitly identify checks that were not run.

## Hard Limits

- Never run `ss`, `skillshare`, `go test`, `make test`, or frontend package scripts on the host. Exception: on explicit user request, the installed CLI may manage the user's own shared memory on the host (`skillshare extras memory ... -g`).
- Never expose, hardcode, or commit secrets, tokens, credentials, or private user-path contents. This includes memory notes, handoffs and instruction files (`AGENTS.md`, `CLAUDE.md`), whoever approves the write.
- Never bypass audits, hooks, tests, trust prompts, or native client confirmation.
- Never change permissions, delete persistent data, rewrite Git history, commit, tag, push, or release without explicit authorization.
- Resolve and confirm the exact target before a destructive action. Never recursively delete a workspace root, home directory, or unresolved broad path.

## Code Review Rules

These apply to automated pull request review, including Codex.

- Report a finding only when a user can reach it through a supported command, dashboard action, or configuration skillshare writes. Hand-edited metadata, input no real file uses, and combinations of unrelated manual edits are out of scope.
- Report a class of bug once and list every place in the diff where it occurs.
- On a re-review, review the commits since the last reviewed commit and the regressions they cause. Do not reopen scope that earlier rounds settled.
- Skip style, naming, and cleanup-only findings; CI covers formatting and lint.

## Load Context Per Task

```sh
python3 scripts/ai-context.py list
python3 scripts/ai-context.py --find <symbol>
python3 scripts/ai-context.py --suggest "<task>"
python3 scripts/ai-context.py --pack <topic> <topic> --budget <bytes>
python3 scripts/ai-context.py <topic>   # print only that topic's sources
python3 scripts/ai-context.py check     # validate paths, headings, orphans, and byte budgets
```

The router runs on the host and needs only Python 3.8+. On Windows, use `py` or `python` when `python3` is not available.

| Topic | Use when |
|---|---|
| `architecture` | Tracing repository structure, data flow, or CLI/Web API boundaries |
| `install-sources` | Changing installs, checks or updates from HTTPS archives or a CLI's own install command, or how the dashboard lists a Git repository |
| `cli-development` | Adding or changing Go CLI commands, flags, handlers, TUIs, or mutating behavior |
| `testing` | Building, testing, reproducing bugs, or using the devcontainer/ssenv |
| `e2e-runbooks` | Writing or running `ai_docs/tests` E2E runbooks, or verifying on a Windows guest |
| `frontend` | Changing React, CSS, layout, or visual behavior in `ui/` or `website/` |
| `motion` | Designing or building an animation that explains what a dashboard feature does |
| `feature-guide` | Adding a user-facing feature, a new dashboard page or a more complex screen: it may need a film in the feature guide |
| `memory` | Changing shared memory notes, `extras memory`, memory guidance, or the dashboard Memory tab |
| `herdr` | Changing the native Herdr panel, gallery packages, or layout integration |
| `documentation` | Updating README files, website docs, command flags, translations, or the built-in skill |
| `release` | Writing changelogs or release notes, bumping versions, tagging, or releasing |
| `audit` | Read-only consistency checks for flags, docs, tests, targets, handler splits, oplog, or Web API |
| `pull-requests` | Opening a pull request or handling its review comments, including Codex review |
| `ai-context` | Adding, moving, or splitting wiki topics, or fixing router checks |

Pick the single closest topic by default. Load a second only when a task genuinely crosses two seams. For ambiguous tasks, verify `--suggest` against the table. If no topic fits, read `wiki/README.md`.

To add a topic:

1. Put its content in `wiki/`.
2. Map it in `wiki/ai-context.json`.
3. Add it to this table and `wiki/README.md`.
4. Run `make docs-check`.

Split an over-budget topic instead of raising its cap. Skills are workflow adapters that load topics; they are not the sole source of repository rules.

## Verification

```sh
make docs-check  # router check and local Markdown links

# Code changes: run inside the devcontainer after loading `testing`
make check
```
