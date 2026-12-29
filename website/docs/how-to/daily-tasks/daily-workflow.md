---
sidebar_position: 2
description: The everyday edit, sync, commit, push and pull cycle for global skills, including Git checkpoints and keeping skills in step across machines.
---

# Daily Workflow

The edit → sync → commit/push/pull cycle for everyday skill management.

## Overview

```mermaid
flowchart LR
    EDIT["EDIT"] --> SYNC["SYNC"] --> COMMIT["COMMIT"] --> PUSH["PUSH"] --> REMOTE["Remote"]
    EDIT --- SRC["Source"]
    SYNC --- TGT["Targets"]
    REMOTE --> PULL["Pull"]
    PULL -.-> EDIT
```

---

## Editing Skills

### Option 1: Edit in source (recommended)

```bash
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md
```

Changes are immediately visible in all targets (via symlinks).

### Option 2: Edit in target

```bash
$EDITOR ~/.claude/skills/my-skill/SKILL.md
```

Because targets are symlinked, this edits the source file directly.

---

## Syncing

After editing, sync is **usually not needed** because of symlinks. However, run sync when:

- You've installed or removed skills
- You've changed sync mode
- You've added or removed targets
- You see "out of sync" in status

```bash
skillshare sync
```

:::tip Why is sync a separate step?
Sync is intentionally decoupled from install/update/uninstall. This lets you batch multiple changes (e.g., install 3 skills → sync once), preview with `--dry-run` before propagating, and review target link and copy changes. Existing symlinks still expose source content changes immediately. See [Source & Targets: Why Sync is a Separate Step](/docs/understand/source-and-targets#why-sync-is-a-separate-step) for details.
:::

### Preview first

```bash
skillshare sync --dry-run
```

The dashboard's **Sync** page shows the same preview for each target before anything is written:

![Sync page previewing changes per target before writing](/img/web-sync-demo.png)

### Sync agents only

If you only changed agents (or only want to push agents to agent-capable targets), scope the sync:

```bash
skillshare sync agents
```

Plain `skillshare sync` syncs skills only; use `skillshare sync --all` to sync skills, agents, extras, MCP, and hooks together (add `--plugins` to include plugins). See [Agents](/docs/understand/agents) for the agent file format and supported targets.

---

## Git Checkpoints and Cross-Machine Sync

### Commit locally

Use `commit` when you want a local restore point without pushing to a remote:

```bash
skillshare commit -m "Update draft skill"
```

This runs:
1. `git add .`
2. `git commit -m "Update draft skill"`

`commit` works even when the source repo has no remote configured.

### Push changes (from this machine)

If you use a git remote, `push` commits and shares changes in one command:

```bash
skillshare push -m "Add new skill"
```

This runs:
1. `git add .`
2. `git commit -m "Add new skill"`
3. `git push`

If other machines push too, use `skillshare push --pull -m "Add new skill"` instead: it merges their changes before pushing and syncs targets afterwards. See [Push and Pull Together](/docs/reference/commands/push#push-and-pull-together).

### Pull changes (to this machine)

```bash
skillshare pull
```

This runs:
1. `git pull`
2. `skillshare sync`

---

## Common Daily Tasks

### Create a new skill

```bash
skillshare new code-review
$EDITOR ~/.config/skillshare/skills/code-review/SKILL.md
skillshare sync
```

### Edit or add an agent

Agents are single `.md` files in `~/.config/skillshare/agents/`. Create or edit them directly with your editor:

```bash
mkdir -p ~/.config/skillshare/agents   # first agent only
$EDITOR ~/.config/skillshare/agents/reviewer.md
skillshare sync agents
```

`disable` / `enable` toggle individual agents via `.agentignore` without deleting them:

```bash
skillshare disable reviewer --kind agent     # Excludes from sync
skillshare enable reviewer --kind agent      # Re-enables
```

### Update a tracked repo

```bash
skillshare update _team-skills
skillshare sync
```

### Update all tracked repos

```bash
skillshare update --all
skillshare sync
```

### Check status

```bash
skillshare status
```

Shows:
- Source directory status
- Git status (commits ahead/behind)
- Target sync status

---

## Tips

### Make it automatic

Add to your shell startup:
```bash
# ~/.bashrc or ~/.zshrc
alias ss="skillshare"
alias sss="skillshare sync"
alias ssc="skillshare commit"
alias ssp="skillshare push"
alias ssl="skillshare pull"
```

### Check before important work

```bash
# Start of day
skillshare pull
skillshare status

# Before committing
skillshare diff
```

### Keep things clean

```bash
# Weekly maintenance
skillshare audit             # Scan for security threats
skillshare backup --cleanup  # Remove old snapshots and abandoned incomplete directories
skillshare doctor            # Check for issues
```

---

## See Also

- [sync](/docs/reference/commands/sync) — Core sync command
- [status](/docs/reference/commands/status) — Check sync state
- [commit](/docs/reference/commands/commit) — Local git checkpoint without pushing
- [push](/docs/reference/commands/push) / [pull](/docs/reference/commands/pull) — Cross-machine sync
- [Skill Discovery](/docs/how-to/daily-tasks/skill-discovery) — Find new skills
