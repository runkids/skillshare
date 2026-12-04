---
sidebar_position: 6
type: Guide
title: Project Workflow
description: The edit, sync and commit cycle for project-level skills in .skillshare/skills/, including team collaboration, managing project targets, status checks and the web dashboard.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:33:16Z" }
---

# Project Workflow

The edit → sync → commit cycle for project-level skill management.

## Overview

```mermaid
flowchart LR
    EDIT["EDIT"] --> SYNC["SYNC"] --> COMMIT["COMMIT"] --> PUSH["PUSH"]
    EDIT --- SRC[".skillshare/skills/"]
    SYNC --- TGT[".claude/ .cursor/ etc."]
    PUSH --> REMOTE["Remote"]
    REMOTE --> TEAM["Team"]
    TEAM -.-> EDIT
```

---

## Team Collaboration Scenario

A typical team workflow showing how project skills stay in sync:

```
Alice (adds a skill)                    Bob (gets the update)
──────────────────────                  ──────────────────────
skillshare new api-guide -p
$EDITOR .skillshare/skills/api-guide/
skillshare sync
git add . && git commit && git push
                                        git pull
                                        skillshare install -p
                                        skillshare sync
                                        → api-guide now in .claude/skills/
```

Bob doesn't need to know which skills were added — `skillshare install -p` reads the config and installs everything listed.

---

## Common Operations

### Add a New Skill

```bash
# Create the skill
skillshare new my-skill -p
$EDITOR .skillshare/skills/my-skill/SKILL.md

# Sync to targets
skillshare sync

# Commit
git add .skillshare/
git commit -m "Add my-skill"
```

### Add a New Agent

Agents are single `.md` files; create them directly under `.skillshare/agents/`:

```bash
# Create an agent file
$EDITOR .skillshare/agents/my-agent.md

# Sync to agent-capable targets (claude, cursor, augment, opencode)
skillshare sync agents

# Commit
git add .skillshare/agents/
git commit -m "Add my-agent"
```

`skillshare sync` (without `agents`) syncs both skills and agents in one shot. Use `skillshare disable my-agent --kind agent -p` to add an entry to `.skillshare/agents/.agentignore` without deleting the file.

### Install a Remote Skill

```bash
# Install from GitHub
skillshare install anthropics/skills/skills/pdf -p

# Sync to targets
skillshare sync

# Commit config changes
git add .skillshare/
git commit -m "Add pdf skill from anthropic"
```

### Update Remote Skills

```bash
# Update a specific skill
skillshare update pdf -p

# Or update all remote skills
skillshare update --all -p

# Sync updated skills
skillshare sync

# Commit if config changed
git add .skillshare/
git commit -m "Update remote skills"
```

### Remove a Skill

```bash
# Uninstall
skillshare uninstall my-skill -p

# Sync to clean up symlinks
skillshare sync

# Commit
git add .skillshare/
git commit -m "Remove my-skill"
```

### Anyone Joins the Project

Whether it's a new team member, an open source contributor, or someone trying a community template — the setup is the same:

```bash
# Clone the project
git clone github.com/team/project
cd project

# Install remote skills listed in config
skillshare install -p

# Sync to targets
skillshare sync
```

The `config.yaml` acts as a portable skill manifest — no manual skill hunting required.

---

## Managing Targets

### Add a Target

```bash
# Add a known target
skillshare target add windsurf -p

# Add a custom target with path
skillshare target add custom-tool ./tools/ai/skills -p

# Sync to new target
skillshare sync
```

### Remove a Target

```bash
skillshare target remove windsurf -p
```

### List Targets

```bash
skillshare target list -p
```

```
claude
  Skills    .claude/skills  merge · flat · merged · 3 shared

cursor
  Skills    .cursor/skills  merge · flat · merged · 3 shared

2 targets
```

---

## Check Status

```bash
skillshare status
```

```
Source
  skills    .skillshare/skills  3 skills
  agents    .skillshare/agents  4 agents
  .skillignore: 3 patterns, 0 skills ignored

Targets                   skills      agents
  claude  .claude/skills  ✓ 3 linked  ✓ 4
  cursor  .cursor/skills  ✓ 3 linked  ✓ 4
  all use merge
```

---

## List Skills

```bash
skillshare list
```

```
Skills · project
  my-skill  local
  pdf       anthropic/skills/pdf
  review    github.com/team/tools

3 skills · 2 remote, 1 local
  Add -v for sources and install dates
```

---

## Web Dashboard

Use the web UI for visual project skill management:

```bash
skillshare ui -p
```

Or just `skillshare ui` if `.skillshare/config.yaml` exists (auto-detected). The dashboard hides Git Sync (use your project's own git) and edits `.skillshare/config.yaml` directly.

---

## Tips

### Auto-Detection

Once `.skillshare/config.yaml` exists, most commands auto-detect project mode:

```bash
cd my-project/
skillshare sync          # Auto project mode
skillshare status        # Auto project mode
skillshare list          # Auto project mode
```

:::tip Zero Config
Just `cd` into a project directory — skillshare detects `.skillshare/config.yaml` and automatically switches to project mode. No flags needed.
:::

### Edit and See Changes Instantly

Skills are symlinked — editing in `.skillshare/skills/` is immediately visible in targets:

```bash
$EDITOR .skillshare/skills/my-skill/SKILL.md
# Change is already in .claude/skills/my-skill/ (symlink)
```

Only run `sync` when adding/removing skills or targets.

### Preview Before Syncing

```bash
skillshare sync --dry-run
```

---

## See Also

- [Project Skills](/docs/understand/project-skills) — Concept explanation
- [Project Setup](/docs/how-to/sharing/project-setup) — Initial setup guide
- [Daily Workflow](./daily-workflow.md) — Global mode daily usage
