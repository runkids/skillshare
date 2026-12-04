---
sidebar_position: 1
type: Guide
title: Workflows
description: Picks the right skillshare workflow guide for daily use, memory sharing, discovery, backup, or project skills, with quick command sequences for the daily, discovery, and safety cycles.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:48:24Z" }
---

# Workflows

Common usage patterns for skillshare.

## Choose Your Workflow

| I want to... | Workflow |
|-------------|----------|
| Use skills day-to-day | [Daily Workflow](./daily-workflow.md) |
| Share memory across AI tools | [Sharing Memory](./sharing-memory.md) |
| Find and install new skills | [Skill Discovery](./skill-discovery.md) |
| Protect my skills | [Backup & Restore](./backup-restore.md) |
| Manage project-scoped skills | [Project Workflow](./project-workflow.md) |
| Fix something broken | [Troubleshooting](/docs/troubleshooting) |

---

## Quick Reference

### Daily cycle
```bash
# Edit skills (in source or any target)
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md

# Sync to all targets (if needed)
skillshare sync

# Push to remote (if using cross-machine sync)
skillshare push -m "Update my-skill"
```

### Discovery cycle
```bash
# Search for skills
skillshare search pdf

# Browse a repository
skillshare install anthropics/skills

# Install and sync
skillshare install anthropics/skills/skills/pdf
skillshare sync
```

### Safety cycle
```bash
# Before risky changes
skillshare backup

# If something breaks
skillshare restore claude

# Check health
skillshare doctor
```
