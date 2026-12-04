---
sidebar_position: 1
type: Reference
title: Appendix
description: Points to skillshare reference pages for environment variables, file structure, and URL formats, with a quick table of key Unix paths for config, backups, trash, logs, and cache.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:48:24Z" }
---

# Appendix

Technical reference appendix for skillshare.

## What are you looking for?

| Topic | Read |
|-------|------|
| Environment variables that affect skillshare | [Environment Variables](/docs/reference/appendix/environment-variables) |
| Where skillshare stores config, skills, logs, cache | [File Structure](/docs/reference/appendix/file-structure) |
| Supported git URL formats | [URL Formats](/docs/reference/appendix/url-formats) |
| Config file format and options | [Configuration](/docs/reference/targets/configuration) |
| All CLI commands | [Commands](/docs/reference/commands) |

## Quick Reference

### Key Paths (Unix)

| Path | Purpose |
|------|---------|
| `~/.config/skillshare/config.yaml` | Configuration file |
| `~/.config/skillshare/skills/` | Source directory (your skills) |
| `~/.config/skillshare/skills/.metadata.json` | Installed skill metadata (auto-managed) |
| `~/.local/share/skillshare/backups/` | Backup directory |
| `~/.local/share/skillshare/trash/` | Soft-deleted skills |
| `~/.local/state/skillshare/logs/` | Operation and audit logs |
| `~/.local/state/skillshare/projects/` | Machine-local project registrations and locks |
| `~/.cache/skillshare/ui/` | Downloaded web dashboard |

### Environment Variables

| Variable | Purpose |
|----------|---------|
| `SKILLSHARE_CONFIG` | Override config path |
| `GITHUB_TOKEN` | GitHub API authentication |

## See Also

- [Configuration](/docs/reference/targets/configuration) — Config file details
- [Commands](/docs/reference/commands) — All commands
