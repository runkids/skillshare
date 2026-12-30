---
sidebar_position: 4
description: Reference for skillshare trash, which lists, restores, deletes and empties uninstalled skills and agents kept in the trash for 7 days.
---

# trash

Manage uninstalled skills and agents in the trash directory.

```bash
skillshare trash list                    # Interactive TUI (in TTY)
skillshare trash list --no-tui           # Plain text output
skillshare trash restore my-skill        # Restore from trash
skillshare trash restore my-skill -p     # Restore in project mode
skillshare trash restore -p -- -local    # End options for a name starting with -
skillshare trash delete my-skill         # Permanently delete from trash
skillshare trash empty                   # Empty the trash
skillshare trash agents list             # List trashed agents
skillshare trash agents restore tutor    # Restore an agent from trash
skillshare trash --all list              # List trashed skills + agents
```

## When to Use

- Recover a skill or agent you recently uninstalled (within 7 days)
- Permanently delete trashed items to free space
- Check what's in the trash before it auto-expires

## Interactive TUI

In a TTY, `trash list` opens an interactive list of trashed items, newest first. Select one or more to restore them or delete them permanently, or empty the whole trash; each asks first. Opening an item shows its files, so you can check it before restoring. The keys are listed at the bottom of the screen. With `--all`, skills and agents are listed together. Otherwise the list shows one kind: skills by default, agents with the `agents` keyword.

If some items fail, for example restoring a skill whose name already exists in source, the rest are still processed and the result lists what failed.

Use `--no-tui` to skip the TUI and print plain text instead:

```bash
skillshare trash list --no-tui           # Plain text output
skillshare trash list --no-tui | less    # Pipe to pager manually
```

## Kind Filter

By default, trash operates on **skills**. Use the `agents` positional keyword to target agents, or `--all` to include both:

```bash
skillshare trash list                    # Skills only (default)
skillshare trash agents list             # Agents only
skillshare trash --all list              # Both skills and agents
skillshare trash agents restore tutor    # Restore a trashed agent
skillshare trash agents empty            # Empty agent trash only
skillshare trash --all empty             # Empty both
```

Only `list` and `ls` accept the kind after the command, as in `skillshare trash list agents`. Specify the kind only once.

With `--all`, `restore` and `delete` find the name among skills and agents. When a skill and an agent in the trash share the name, they change nothing and exit 1: pick one with `trash skills` or `trash agents` instead of `--all`, for example `skillshare trash agents restore tutor`. `restore`, `delete` and `empty` also refuse `--all` together with `skills` or `agents`.

## Subcommands

### list (alias: `ls`)

Show all items currently in the trash. Launches the interactive TUI in a terminal, or prints plain text with `--no-tui` or in non-TTY:

```bash
skillshare trash list
skillshare trash agents list
skillshare trash --all list --no-tui
```

Plain text output:

```
Trash
  my-skill      1.2 KB · 2d ago
  old-helper    800 B · 5d ago

2 items, 2.0 KB
  Each item is removed for good 7 days after it was trashed
```

### restore

The CLI restores or deletes the newest entry with that name. The dashboard acts on the version you selected. If it is gone, refresh the list.

Restore the most recent trashed version back to the source directory:

```bash
skillshare trash restore my-skill
skillshare trash agents restore tutor
```

```
✓ Restore   my-skill → ~/.config/skillshare/skills · trashed 2d ago

Next
  skillshare sync  link it into your targets again
```

For agents, the restore hint will suggest `skillshare sync agents` instead.

When you restore a skill you deselected from an unpacked plugin, it becomes an independent skill. The next plugin update leaves it in place.

Entries under `plugin-copies/` are old plugin copies that [`plugin prune`](./plugin.md#prune-copies) moved here. They are listed with the skills, and `restore` puts one back in Skillshare's state folder instead of the source, so no sync is needed.

Folders under `replaced-by-init/<tool>/` are the exception: [`init`](./init.md) put them there when it replaced a tool's folder with a link, and the source already holds the same skill, so `restore` refuses them. Copy one back from the trash folder by hand if you need it.

A skill you keep in a source folder named `agents` is trashed among the agents. `restore` refuses it as well; copy it back from the trash folder by hand.

Restore also brings back what the install recorded: a skill, tracked repo or agent installed from GitHub or another remote keeps its source, so `update` and `check` still work. Items trashed by an older version come back as local. A skill that comes from a [CLI's install command](./install.md#cli-skills) may need the command approved again at the next `update`.

A trashed [source link](../targets/configuration.md#follow_source_links) is listed as `link → <target>` and restored as a link (or junction) again, never as a copy of its target. A skill trashed from behind a followed link (`_dev-skills/foo`) is restored into the real checkout when `follow_source_links` is on; the restore fails and keeps the trash entry when the setting is off or a nested link below the checkout leads elsewhere.

If an item with the same name already exists in source, restore will fail. Uninstall the existing item first or use a different name.

### delete (alias: `rm`)

Permanently delete a single item from the trash:

```bash
skillshare trash delete my-skill
skillshare trash agents delete tutor
```

```
✓ Permanently deleted my-skill
```

### empty

Permanently delete all items from the trash (with confirmation prompt):

```bash
skillshare trash empty
skillshare trash agents empty
```

```
! This will permanently delete 3 items from trash
? Continue? [y/N] y
✓ Emptied trash: 3 items permanently deleted · 0.1s
```

## Backup vs Trash

These two safety mechanisms protect different things:

| | backup | trash |
|---|---|---|
| **Protects** | target directories (sync snapshots) | source skills and agents (uninstall) |
| **Location** | `~/.local/share/skillshare/backups/` | `~/.local/share/skillshare/trash/` (skills), `.../trash/agents/` (agents) |
| **Triggered by** | `sync`, `target remove` | `uninstall` |
| **Restore with** | `skillshare restore <target>` | `skillshare trash restore <name>` |
| **Auto-cleanup** | after each `sync` (10 snapshots, 30 days, 500 MB) | 7 days |

## Options

| Flag | Description |
|------|-------------|
| `--` | End options; allow a `restore` or `delete` name starting with `-` |
| `agents` | Positional keyword — operate on agents instead of skills |
| `--all` | Include both skills and agents |
| `--force, -f` | `empty`: skip the confirmation |
| `--no-tui` | Disable interactive TUI, use plain text output |
| `--project, -p` | Use project-level trash (`.skillshare/trash/`) |
| `--global, -g` | Use global trash |
| `--help, -h` | Show help |

## Auto-Cleanup

Expired trash items (older than 7 days) are automatically cleaned up when you run `uninstall` or `sync`. No cron or scheduled task is needed.

## See Also

- [uninstall](/docs/reference/commands/uninstall) — Remove skills (moves to trash)
- [backup](/docs/reference/commands/backup) — Backup target directories
- [restore](/docs/reference/commands/restore) — Restore targets from backup
