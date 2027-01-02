---
sidebar_position: 4
description: How skillshare's automatic backups work and how to use skillshare backup and restore to list, restore and clean up target backups and recover from common mistakes.
---

# Backup & Restore

Protect your skills and recover from mistakes.

## Overview

skillshare maintains automatic backups and provides manual backup/restore commands.

```mermaid
flowchart LR
    T1["TARGETS"] -- backup --> B["~/.local/share/skillshare/backups/"]
    B -- restore --> T2["TARGETS"]
```

---

## Automatic Backups

Backups are created automatically before:

- `skillshare sync` (skill targets and agent targets)
- `skillshare sync agents` (agent targets only)
- `skillshare target remove`

**Location:** `~/.local/share/skillshare/backups/<timestamp>/` (agent backups appear as `<target>-agents/` next to the regular `<target>/` directories).

**Scope:** Only local target content is captured. Merge-mode symlinks are skipped because they point into your source — `sync` recreates them. See [What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up).

---

## Manual Backup

### All targets

```bash
skillshare backup
```

### Specific target

```bash
skillshare backup claude
```

### Preview

```bash
skillshare backup --dry-run
```

---

## List Backups

```bash
skillshare backup --list
```

**Example output:**
```text
All backups in ~/.local/share/skillshare/backups (56.3 KB total)
─────────────────────────────────────────
  2026-09-28_12-52-50  claude, claude-work, cursor, gemini, opencode, universal   11.3 KB  ~/.local/share/skillshare/backups/2026-09-28_12-52-50
  2026-09-28_12-41-50  claude, claude-work, cursor, gemini, opencode, universal   11.2 KB  ~/.local/share/skillshare/backups/2026-09-28_12-41-50
  2026-09-28_12-39-56  claude, claude-work, cursor, gemini, opencode, universal   11.2 KB  ~/.local/share/skillshare/backups/2026-09-28_12-39-56
```

In the dashboard, **Settings → Backup → Target folders** lists the same snapshots:

![Settings › Backup › Target folders with snapshots and restore actions](/img/backup-target-folders.png)

---

## Restore

### From latest backup

```bash
skillshare restore claude --force
```

### From specific backup

```bash
skillshare restore claude --from 2026-01-19_10-00-00 --force
```

### Preview

```bash
skillshare restore claude --dry-run
```

If the target folder already has files in it, `restore` stops unless you add `--force`. That replaces the whole folder, so files added after the backup are removed. Run the command with `--dry-run` first to see which backup it would use. A target in `symlink` mode does not need `--force`.

---

## What Restore Does

```mermaid
flowchart TD
    TITLE["skillshare restore claude --force"]
    S1["1. Find latest backup"]
    S2["2. Prepare a copy beside the target"]
    S3["3. Move the target aside and install the copy"]
    TITLE --> S1 --> S2 --> S3
```

**Note:** A restore brings back your local files and the links you made yourself. Links to synced skills are not in the backup; run `skillshare sync` to create them again.

If the target now points to another folder than the one the backup was made from, restore shows both and asks first. See [Backups From Another Folder](/docs/reference/commands/restore#other-folder).

---

## Cleanup Old Backups

```bash
skillshare backup --cleanup
```

Removes completed snapshots beyond the configured retention limits and abandoned `.snapshot-*` directories left by interrupted backups. Abandoned incomplete directories are removed regardless of retention limits, even when no completed snapshots exist. Cleanup skips the backup directory while a backup is running; retry after it finishes. Cleanup also runs automatically after backups created by `sync`, so this command is for on-demand cleanup.

To check how much space snapshots use:

```bash
du -sh ~/.local/share/skillshare/backups
skillshare backup --cleanup --dry-run   # Preview what would be removed
```

See [Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space) for how backup scope differs from `.gitignore` and `ignore:`.

---

## Recovery Scenarios

### Accidentally deleted a skill through symlink

```bash
cd ~/.config/skillshare/skills
git checkout -- deleted-skill/
```

`skillshare restore` does not bring it back: it writes to target folders, not to the source, and a backup leaves out the links to synced skills. Only Git protects the source from this; the [trash](/docs/reference/commands/trash) keeps what skillshare itself removes (for example `uninstall` or `update --prune`), not what you delete by hand or through a link.

### Messed up sync mode

```bash
skillshare restore claude --force
skillshare target claude --mode merge
skillshare sync
```

### Want to undo recent changes

```bash
skillshare backup --list
skillshare restore claude --from <earlier-timestamp> --force
```

### Recover an agent

Agents have their own backup entries (`<target>-agents`) and follow the same flow as skills:

```bash
# Manual agent backup
skillshare backup agents claude

# Restore from latest
skillshare restore agents claude --force

# Restore from a specific timestamp
skillshare restore agents claude --from 2026-01-19_10-00-00 --force
```

In project mode, only agents can be backed up or restored — `skillshare backup -p agents` works, but plain `skillshare backup -p` errors. See [backup](/docs/reference/commands/backup#agent-backup) for the project-mode rule.

### Get back an earlier version of a file

If a skill, agent, instruction file or tool settings file changes on disk while you edit it in the dashboard, saving stops. Copy your draft before reloading the page, then merge your edits into the latest file and save again.

skillshare also keeps earlier versions of single files it rewrites, such as `AGENTS.md`, `CLAUDE.md`, the locations of shared files, `config.yaml` saved in the dashboard's editor, and skill or agent files you change from the dashboard or through MCP `apply_skill_edit`:

```bash
skillshare backup files                               # Files with saved versions
skillshare backup files show ~/.claude/CLAUDE.md      # Pick a version ID
skillshare backup files restore ~/.claude/CLAUDE.md <id>
```

The dashboard has the same under **Settings › Backup › Files**, with a diff before restoring. See [File History](/docs/reference/commands/backup#file-history).

---

## Best Practices

### Before risky operations

```bash
skillshare backup
```

### After major changes

```bash
skillshare push -m "Major update"  # Git backup
```

### Weekly maintenance

```bash
skillshare backup --cleanup
```

---

## Git as Backup

Git provides an additional backup layer:

```bash
# Recover deleted skill
cd ~/.config/skillshare/skills
git checkout -- deleted-skill/

# See history
git log --oneline

# Restore to previous commit
git checkout <commit-hash> -- specific-skill/
```

---

## See Also

- [backup](/docs/reference/commands/backup) — Backup command reference
- [restore](/docs/reference/commands/restore) — Restore command reference
- [trash](/docs/reference/commands/trash) — Soft-delete management
- [Troubleshooting](/docs/troubleshooting) — When things go wrong
