# Trash (Soft-Delete)

When moving a skill to trash across filesystems, nested file and directory links are preserved as links with their original target text; their targets are never copied or deleted. On Windows a junction stays a junction, so no Developer Mode is needed.

`skillshare uninstall` moves skills and agents to trash with 7-day retention instead of permanent deletion.

## Commands

```bash
skillshare trash list                    # List trashed skills (alias: ls)
skillshare trash restore <name>          # Restore to source
skillshare trash delete <name>           # Permanently delete one (alias: rm)
skillshare trash restore -p -- -local    # -- ends options for a restore/delete name starting with -
skillshare trash empty                   # Permanently delete all (confirmation required)
```

### Agent Trash

```bash
skillshare trash agents list             # List trashed agents
skillshare trash agents restore <name>   # Restore agent to source
skillshare trash agents delete <name>    # Permanently delete one agent
skillshare trash agents empty            # Empty agent trash
skillshare trash --all list              # List both skills and agents
```

## Project Mode

```bash
skillshare trash list -p                 # Project trash
skillshare trash restore <name> -p       # Restore to project source
skillshare trash agents list -p          # Project agent trash
```

Use `-p` or `-g` to select scope explicitly when both configurations exist.

## Behavior

- **7-day TTL**: Items auto-expire after 7 days
- **Restore**: Copies skill/agent back to source directory with its install source (remote stays remote); run `skillshare sync` / `skillshare sync agents` afterward. Entries under `replaced-by-init/<tool>/` (tool folders `init` replaced with links) are refused: copy them back from the trash folder by hand
- **Empty**: Requires interactive confirmation (`y/yes`)
- **List output**: Shows name, size, and age (minutes/hours/days)

## AI Usage

```bash
# Undo an accidental uninstall
skillshare trash list --no-tui          # Find the skill
skillshare trash restore my-skill       # Restore it
skillshare sync                         # Re-sync to targets

# Undo an agent uninstall
skillshare trash agents restore tutor   # Restore agent
skillshare sync agents                  # Re-sync agents

# Clean up
skillshare trash delete old-skill       # Remove specific item
```

**Note:** `trash empty` requires interactive confirmation — not suitable for non-interactive AI use.
