---
sidebar_position: 3
description: Reference for skillshare restore, which restores a target from its latest or a specific backup, with an interactive TUI for browsing backups and trash.
---

# restore

Restore a target from a backup.

```bash
skillshare restore                                     # Interactive TUI (browse + restore)
skillshare restore claude                              # Latest backup
skillshare restore claude --from 2026-01-19_10-00-00   # Specific backup
skillshare restore claude --dry-run                    # Preview
```

## When to Use

- A sync went wrong and you need to revert a target to its previous state
- You accidentally removed skills from a target
- Browse backup versions interactively and compare against current state

## Interactive TUI

On a TTY, `skillshare restore` with no arguments first asks whether to restore from a backup or from the trash. For a backup, pick a target and browse its backup versions: each shows its date, size, and what it would add or remove compared with the target now, and old versions can be deleted from there. Trash opens the trash TUI. The keys are listed at the bottom of the screen.

Use `--no-tui` to skip the TUI and show a plain backup list instead.

## What Happens

```mermaid
flowchart TD
    CMD["skillshare restore claude"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

If the swap fails, restore tries to put the original back. If that fails too, the error tells you where to find the original.

New backups record the resource kind and a fingerprint of the target directory. Even with `--force`, restore refuses a different kind or directory. Older backups lack this check. Verify their contents before restoring, especially after reusing a target name.

## Options

| Flag | Description |
|------|-------------|
| `--all` | Restore both skills and agents |
| `--project, -p` | Use project mode (`.skillshare/backups/`); **agents only** |
| `--global, -g` | Use global mode (default for skills) |
| `--from, -f <timestamp>` | Restore from specific backup |
| `--force` | Overwrite without confirmation |
| `--dry-run, -n` | Preview without making changes |
| `--no-tui` | Skip interactive TUI, show backup list instead |

`restore` also accepts a positional kind argument: `skillshare restore agents claude` restores the agent backup for the `claude` target.

## Finding Backups

List available backups:

```bash
skillshare backup --list
```

```
Backups  ~/.local/share/skillshare/backups
  2026-01-20_15-30-00  claude, cursor · 4.2 MB
  2026-01-19_10-00-00  claude · 2.1 MB
  2026-01-18_09-00-00  claude, cursor · 4.0 MB

3 backups, 10.3 MB

Next
  skillshare restore <target> --from <timestamp>  roll a target back
```

## Examples

```bash
# Restore from latest backup
skillshare restore claude

# Restore from specific backup
skillshare restore claude --from 2026-01-19_10-00-00

# Preview restore
skillshare restore claude --dry-run

# Force restore (skip confirmation)
skillshare restore claude --force
```

## After Restoring

`restore` replaces the target directory with the snapshot's contents. Backups leave out the links to synced skills (see [What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up)), so run `sync` afterwards to bring them back:

```bash
skillshare restore claude    # Restore local content from backup
skillshare sync              # Recreate symlinks for synced skills
```

Restored local files are regular files, and links you made yourself come back as links. If the target only ever held local skills, the restore alone is enough.

## Use Cases

### Accidental Deletion

If you accidentally deleted a skill:

```bash
skillshare restore claude --from 2026-01-19_10-00-00
```

### Reverting Changes

If a sync went wrong:

```bash
skillshare restore claude  # Go back to pre-sync state
```

### Testing

Restore to test old skill versions:

```bash
skillshare restore claude --from 2026-01-15_10-00-00
# Test old skills...
skillshare sync  # Return to current state
```

### Agent Restore

Agent restore mirrors skill restore but operates on the parallel `<target>-agents` backup entries created by `backup agents` (and the auto-backup that runs before `sync agents`):

```bash
skillshare restore agents claude                       # Latest agent backup for claude
skillshare restore agents claude --from 2026-01-19_10-00-00
skillshare restore agents claude -p                    # Project agents
skillshare restore --all claude -p                     # Project agents only
skillshare restore --all claude                        # Skills + agents in one shot
```

With `--all -g`, skills or agents without a backup are reported as nothing to restore, and the other still runs. For example, a target that holds only links to synced skills has no skills backup. The command fails only when neither has one. If a configured skills target shares the agent backup name (for example, `claude-agents`), global agent restore refuses the ambiguous entry and reports an error.

In project mode, restore — like backup — only operates on agents. Use `agents` or `--all`. Omitting both gives this error:

```
restore is not supported in project mode (except for agents)
```

When listing backups via `skillshare backup --list`, agent backups show as separate entries with the `-agents` suffix (e.g. `claude-agents`).

## See Also

- [backup](/docs/reference/commands/backup) — Create and manage backups
- [sync](/docs/reference/commands/sync) — Re-sync after restore
- [Agents](/docs/understand/agents) — Agent resource model
