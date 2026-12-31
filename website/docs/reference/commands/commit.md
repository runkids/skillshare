---
sidebar_position: 1
description: Reference for skillshare commit, which creates a local git commit of source skills without pushing, covering its message and dry-run options and git root scope.
---

# commit

Create a local git commit for source skills without pushing.

```bash
skillshare commit                         # Commit with default message
skillshare commit -m "Update skill"       # Custom message
skillshare commit --dry-run               # Preview
```

## When to Use

- Save a local checkpoint before experimenting with skill edits
- Commit changes on a machine or source repo that does not have a remote configured
- Keep local history separate from sharing changes across machines

Use [`push`](./push.md) when you want to commit **and** push to a git remote.

## What Happens

```mermaid
flowchart TD
    CMD["skillshare commit"]
    CHECK["1. Check repository status"]
    STAGE["2. Stage eligible changes"]
    COMMIT["3. Commit"]
    CMD --> CHECK --> STAGE --> COMMIT
```

Untracked `.skillignore.local` and `.agentignore.local` stay local. Git still includes changes to tracked copies. Resolve merge conflicts first, even for a dry run.

Skillshare skips Python caches (`__pycache__/` and `*.pyc`) without an ignored-file warning. The next commit stops tracking regular files matching those patterns and keeps the local copies. Other machines may lose those copies on pull.

If Git ignores untracked files inside skill folders, the warning lists up to five paths, even on a dry run. These files stay local. Check the skill’s `.gitignore` and your global Git ignore rules if another machine needs them.

`commit` stages eligible changes in the configured Git repository, except [leftover folders](./doctor.md#environment) from an interrupted write, and creates a git commit. It does not require a remote and never runs `git push`. While a merge has unresolved conflicts, `commit` stops and names the files; finish the merge with `git add` and `git commit` first.

## Options

| Flag | Description |
|------|-------------|
| `-m, --message <msg>` | Commit message (default: "Update skills") |
| `--dry-run, -n` | Preview without making changes |

## Git Root Scope {#git-root-scope}

`commit` operates on the directory selected by the `git_root` config field (default: `skills` source). Use `skillshare init --git-root <scope>` to change which directory is versioned. Valid scopes:

| Scope | Directory |
|-------|-----------|
| `skills` (default) | Skills source (`~/.config/skillshare/skills/`) |
| `agents` | Agents source (`~/.config/skillshare/agents/`) |
| `extras` | Extras source (`~/.config/skillshare/extras/`) |
| `root` | Config root (`~/.config/skillshare/`) — versions skills + agents + extras in one repo |

If `git_root` was changed but the git repo still lives in another scope's directory, `commit` prints a "Git root mismatch" error that says how to fix it: set `git_root` back to the scope that has the repo or, where possible, start a fresh repo at the configured scope. See [Changing the scope after init](/docs/reference/targets/configuration#git-root).

If you moved a source (skills, agents, extras, or the `mcp.yaml` that `sources.mcp` names) out of this Git repository, `commit` stops before staging anything when committing would delete the source's files from the repository. This also applies to `--dry-run`. See [how to continue](/docs/troubleshooting/common-errors#source-moved-out-of-git).

With `git_root` set to `extras` or `root`, `commit` also stops, including with `--dry-run`, when a memory note or instruction file looks like it holds a credential. It names the files without showing the value. Take the value out and revoke it. Git commands you run yourself are not checked. See [Sensitive information](./extras.md#sensitive-information).

## Prerequisites

Your skills source directory must be a git repository:

```bash
skillshare init
```

If the source is not a git repository, `commit` prints a setup hint and exits without changing files.

## Examples

```bash
# Commit with the default message
skillshare commit

# Commit with a custom message
skillshare commit -m "Update review skill"

# Preview staged files and message without committing
skillshare commit --dry-run
```

## See Also

- [push](./push.md) — Commit and push to a git remote
- [pull](./pull.md) — Pull from remote and sync to targets
- [status](./status.md) — Check git and sync state
