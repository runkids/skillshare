---
sidebar_position: 2
description: Reference for skillshare pull, which pulls the skills source from its git remote and then syncs to all targets.
---

# pull

Pull from git remote, install the tracked repos that are missing here, and sync to all targets.

```bash
skillshare pull              # Pull, install missing tracked repos, and sync
skillshare pull --dry-run    # Preview
skillshare pull --force      # Replace local with remote on first pull
skillshare pull --no-install # Pull and sync without installing missing tracked repos
```

## When to Use

- Sync skills from another machine that pushed changes
- Get the latest skills after someone else pushed updates
- Start working on a new machine after `init --remote`

## What Happens

```mermaid
flowchart TD
    CMD["skillshare pull"]
    CHECK["1. Check repository status"]
    PULL["2. Pull from remote"]
    INSTALL["3. Install missing<br/>tracked repos"]
    SYNC["4. Sync to all targets"]
    CMD --> CHECK --> PULL --> INSTALL --> SYNC
```

## Installing Missing Tracked Repos {#installing-tracked-repos}

Plain skills are committed to the skills repository, so they arrive with the pull itself. A [tracked repository](/docs/understand/tracked-repositories) is a nested Git checkout that the skills repository ignores: only its record in `.metadata.json` arrives. After merging, `pull` clones each tracked repo whose checkout is missing on this machine, the same way a bare [`skillshare install`](/docs/reference/commands/install) does, then syncs. On a new machine, `pull` is all it takes to get the tracked repos another machine installed.

It reports the result in one `Install` row after the pulled commits:

```bash
✓ Install   Installed 1 tracked repo (3 skills)
```

- A repository with no missing tracked repo prints no `Install` row.
- A plain skill whose folder is missing is left alone: `pull` does not reinstall a skill you deleted.
- The [audit threshold](/docs/reference/commands/audit) applies as in a bare `install`. A tracked repo the audit blocks fails with `blocked by security audit` and is not installed: `pull` cannot override the audit, and its `--force` is force-pull. The `Next` block prints the command that installs it anyway, `skillshare install <source> --track --kind skill --name <name> [--into <group>] [--branch <branch>] --force -g`, with the hint `install <name> despite the audit, then push`.
- When some tracked repos fail (an unreachable source, for example), each is listed, the others are still installed, targets still sync, and `pull` exits 0. Run `skillshare pull` again to retry them, as the `Next` block suggests; it installs only missing tracked repos and removes nothing. When every missing tracked repo fails, `pull` exits non-zero.
- A tracked repo that can never install (its source was deleted, for example) is retried and reported on every pull. `--no-install` skips this step.
- `--dry-run` lists the missing tracked repos already in this machine's `.metadata.json` (`would install 2 missing tracked repos: _a, _b`) and writes nothing. Tracked repos the pull would bring in are not listed until it runs.
- Installing leaves `git status` of the skills repository clean, so the next `pull` runs as usual. If a tracked repo changed upstream after it was recorded, the restored copy differs from its record and [`skillshare audit`](/docs/reference/commands/audit) reports it as changed until you run `skillshare update <repo> -g` and push. `pull` names such repos in a note: `_team changed upstream since it was recorded; audit reports the difference until skillshare update _team -g records it and you push`.
- `pull` never migrates a legacy `registry.yaml`. While the skills repository still has one and no `.metadata.json`, `pull` and `push --pull` (and their `--dry-run`) install nothing and print `registry.yaml is legacy: run skillshare install -g to migrate it and restore tracked repos, then push`. `skillshare install -g` migrates it to `.metadata.json` and installs the missing tracked repos; then `skillshare push` shares the migration.
- This step runs when `git_root` is `skills` or `root`. At `agents` or `extras`, `pull` does not read the skills store. Tracked agent repositories and extras are not installed.

[`skillshare log`](/docs/reference/commands/log) shows the installed and failed names on the `pull` or `push` entry (`installed=_team, failed=_broken`); some failures mark it `partial`.

## Options

| Flag | Description |
|------|-------------|
| `--dry-run, -n` | Preview without making changes; lists only the missing tracked repos already recorded on this machine |
| `--force, -f` | On first pull conflict, replace local skills with remote |
| `--no-install` | Do not install tracked repos that are missing on this machine, for example to get past one that can never install (see [Installing Missing Tracked Repos](#installing-tracked-repos)) |

## Git Root Scope

`pull` operates on the directory selected by the `git_root` config field (default: `skills` source). See [commit — Git Root Scope](./commit.md#git-root-scope) for the scope table. If `git_root` was changed but the git repo still lives in another scope's directory, `pull` prints a "Git root mismatch" error with the exact `git init` / `mv` commands to fix it. See [Changing the scope after init](/docs/reference/targets/configuration#git-root).

After pulling (and, for `skills` and `root`, installing missing tracked repos), `pull` syncs what the scope holds: `skills` runs `sync`, `agents` runs `sync agents`, `extras` runs `sync extras`, and `root` runs all three.

Plugins, MCP servers and hooks are settings in `config.yaml`, which no scope tracks, so `pull` neither brings nor applies them. See [Cross-Machine Sync — Plugins, MCP and Hooks](/docs/how-to/sharing/cross-machine-sync#plugins-mcp-hooks).

## Prerequisites

Your source directory must be a git repository with a remote:

```bash
# Check if ready:
skillshare status
# Shows: Git: initialized with remote
```

## Local Changes Warning

If you have uncommitted changes, `pull` will fail:

```bash
$ skillshare pull
✗ Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash -u
```

Solutions:
```bash
# Option 1: Commit locally first, without pushing
skillshare commit -m "Local changes"
skillshare pull

# Option 2: Push your changes first
skillshare push
skillshare pull

# Option 3: Stash your changes
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

## When Both Machines Committed

If this machine has commits the remote lacks and the remote has commits this machine lacks, `pull` merges the two histories into a merge commit, then syncs. Push afterwards to share the merge.

Both machines rewrite `.metadata.json` whenever they install or update a skill, so it often conflicts. `pull` resolves those conflicts on its own: each skill's entry is merged separately, and when both machines changed the same entry, the one with the later `installed_at` wins.

A conflict in any other file stops the pull, undoes the merge, and names the files:

```bash
$ skillshare pull
✗ git pull failed
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

The repository is left as it was before the pull. To resolve the conflict yourself:

```bash
cd ~/.config/skillshare/skills
git pull --no-rebase             # redo the merge and keep the conflicts
# edit the conflicted files, then
git add . && git commit --no-edit
skillshare push
skillshare sync
```

## First Pull with Existing Skills

On first pull (no upstream yet), if the local repository already holds content (any directory, or any tracked or non-ignored file other than `.gitignore`),
`pull` attempts a **merge** to combine both sides. If the merge succeeds, both local and remote content is preserved. Only a repository with nothing else is reset to the remote branch.

At `git_root: root`, `config.yaml` is machine-specific. If the remote repository tracks `config.yaml`, a first pull refuses with an error so local configuration is never overwritten. Untrack `config.yaml` on the remote first (via `skillshare push` on the machine that tracks it) before pulling. Later pulls keep this machine's `config.yaml` and warn instead; run `skillshare push` to remove it from the remote.

If there are **merge conflicts**, `pull` fails with a non-zero exit code:

```bash
$ skillshare pull
✗ Pull failed
  Resolve manually: cd ~/.config/skillshare/skills && git merge --allow-unrelated-histories <remote branch>
  Or force-pull: skillshare pull --force  (replaces local with remote)
```

Resolve options:

```bash
# Resolve conflicts manually, then push
cd ~/.config/skillshare/skills
git add . && git commit
skillshare push

# Or discard local and take remote
skillshare pull --force
```

## Examples

```bash
# Standard pull (most common)
skillshare pull

# Preview what would happen
skillshare pull --dry-run

# Replace local with remote on first-pull conflict
skillshare pull --force
```

## Workflow

Typical workflow on a secondary machine:

```bash
# Start of day: get latest skills
skillshare pull

# ... work with AI tools ...

# End of day: share any new skills
skillshare collect claude    # If you created new skills
skillshare push -m "Add new skill"
```

## See Also

- [commit](/docs/reference/commands/commit) — Commit locally without pushing
- [push](/docs/reference/commands/push) — Push to remote
- [sync](/docs/reference/commands/sync) — Manual sync without pull
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) — Full setup
