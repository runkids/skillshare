---
sidebar_position: 2
description: Reference for skillshare backup, which creates, lists, cleans up and deletes backups of skill and agent target directories, and explains what gets backed up and disk usage.
---

# backup

Create, list, and manage backups of target directories.

```bash
skillshare backup              # Backup all skill targets
skillshare backup claude       # Backup specific target
skillshare backup agents       # Backup all agent targets
skillshare backup --all        # Backup skills + agents
skillshare backup --list       # List all backups
skillshare backup --cleanup    # Remove old snapshots and abandoned incomplete directories
skillshare backup --delete 2026-01-19_10-00-00  # Delete one backup
skillshare backup files        # Versions of single files skillshare rewrote
```

## When to Use

- Create a manual backup before risky changes
- List existing backups to check recovery options
- Clean up old snapshots and abandoned incomplete directories, or delete a backup you no longer need
- Get back an earlier version of a file such as `AGENTS.md` or `CLAUDE.md`

## Automatic Backups

Backups are created **automatically** before:
- `skillshare sync` (skill targets and agent targets)
- `skillshare sync agents` (agent targets only)
- `skillshare target remove`

Location: `~/.local/share/skillshare/backups/<timestamp>/` (global), `.skillshare/backups/` (project mode, agents only)

If backups run in the same second, a changed version gets a later timestamp. A single unchanged target can reuse the latest snapshot. Targets backed up as a batch share a timestamp so cleanup can keep them together.

Retention is applied automatically after each automatic backup, using the same policy as `--cleanup`. You do not need to prune snapshots by hand.

## Commands

### Create Backup

```bash
skillshare backup              # All targets
skillshare backup claude       # Specific target
skillshare backup --dry-run    # Preview
```

### List Backups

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

### Cleanup Old Backups

```bash
skillshare backup --cleanup           # Remove old snapshots and abandoned incomplete directories
skillshare backup --cleanup --dry-run # Preview cleanup
```

Default retention policy for completed snapshots:
- Keep last 10 backups
- Remove backups older than 30 days
- Cap total size at 500 MB

Change the count and size limits in the global config, or from the retention summary on the dashboard's **Target folders** tab. `0` means no limit. The 30-day limit is fixed, and project snapshots keep the defaults.

```yaml
backup:
  max_count: 20      # default 10
  max_size_mb: 1000  # default 500
```

The newest snapshot is always kept, even when it is older than 30 days or alone exceeds the size cap — you are never left without a restore point. All target backups from one `sync` share a snapshot, so the limits never remove some of them before the sync replaces files.

This same policy runs automatically after every `sync`, so `--cleanup` is only needed to prune on demand.

Cleanup also removes incomplete `.snapshot-*` directories left by an interrupted backup, even if there are no completed snapshots. These directories are not listed by `--list` or included in its size total. `--cleanup --dry-run` includes them in the preview without deleting them. If a backup is still being written, cleanup skips that backup directory; run cleanup again after it finishes.

### Delete a Backup

```bash
skillshare backup --delete 2026-01-19_10-00-00            # Delete one snapshot
skillshare backup --delete 2026-01-19_10-00-00 --dry-run  # Show what would be deleted
skillshare backup --delete 2026-01-19_10-00-00 -p         # From the project's .skillshare/backups/
```

The timestamp is the folder name shown by `--list`. The whole snapshot is deleted, including every target in it.

### File History {#file-history}

Before skillshare rewrites or replaces a single file — an instruction file such as `AGENTS.md` or `CLAUDE.md`, a location of a [shared file](/docs/how-to/daily-tasks/sharing-instructions#backups), `config.yaml` when you save it in the dashboard's editor, or a skill or agent file in your source that the dashboard editor, the dashboard's target setting, or MCP [`apply_skill_edit`](/docs/reference/commands/mcp#edit-skills-over-mcp) changes — it saves the old content. `backup files` lists and restores those versions. A local file that `sync extras --force` replaces is saved the same way.

```bash
skillshare backup files                                   # Files with saved versions
skillshare backup files show ~/.claude/CLAUDE.md          # Versions of one file, newest first
skillshare backup files restore ~/.claude/CLAUDE.md origin
skillshare backup files restore ./CLAUDE.md 1769000000000000000.shim --dry-run
```

```
Versions  ~/.claude/CLAUDE.md
  1769000000000000000.edit        2026-01-21 12:53:20  history/edit          2.1 KB  # Team rules
  drift:1768900000000000000.mode  2026-01-20 09:06:40  drift/mode            1.9 KB  # Team rules
  origin                          2026-01-10 08:00:00  origin                1.2 KB  # My notes
```

Each version has an ID:

| ID | Kind | Meaning |
|----|------|---------|
| `<time>[.<reason>]` | `history` | Saved before skillshare wrote the file |
| `drift:<time>[.<reason>]` | `drift` | An edit of yours that skillshare replaced |
| `origin` | `origin` | The file as it was when a shared file was first attached; removing that location restores it automatically. If there was no file, restoring it deletes the current one |

The reason says what skillshare was about to do:

| Kind | Reason | Saved before |
|------|--------|--------------|
| `history` | `convert` | Converting the file to, or renaming it as, `AGENTS.md` |
| `history` | `shim` | Adding `@AGENTS.md` to a project file |
| `history` | `edit` | An edit saved from the dashboard or over MCP |
| `history` | `collect` | Collecting a target's changes into the shared file |
| `history` | `attach` | The shared file replaced it when first attached |
| `history` | `delete` | Deleting a note or completed handoff |
| `history` | `restore` | Restoring an older version |
| `history` | `pull` | `init` replacing the file with the one from the repository it connects to |
| `history` | `migrate` | A sync saving the config without the MCP settings 0.23.0 retired. See [Upgrading Pi from 0.22](/docs/reference/commands/mcp#pi-migration) |
| `drift` | `overwrite` | You edited the file directly and chose **Overwrite** |
| `drift` | `mode` | Switching the location's mode |
| `drift` | `restore` | Restoring the location |

Versions saved by older releases have no reason. By default, each file keeps its last 10 versions of each kind.

`restore` saves the current content first as a new version with reason `restore`, then writes the chosen one. If the path is a symlink, it refuses unless you add `--unlink`, which replaces the link and leaves the file it leads to unchanged.

`backup files` follows the mode: inside a project (or with `-p`) it lists project files, its skills, agents and configured memory sources and its own handoff backups, and `show` / `restore` refuse other paths; `-g` covers every file. Because `files` is a subcommand, back up a target that is literally named `files` with `skillshare backup -t files`.

Use `retention` to read this machine’s limits. Only `-g` can change them. `--keep` counts each kind per file, `--days` sets age and `--max-mb` sets a total MiB budget. Zero disables a limit. Saving settings keeps existing copies. The next backup prunes that file, or all files when a size budget is set. The newest copy of each kind survives even above budget.

```bash
skillshare backup files retention -g
skillshare backup files retention --keep 10 --days 30 --max-mb 500 -g
skillshare backup files cleanup -p
skillshare backup files cleanup --missing -p
skillshare backup files delete ./AGENTS.md 1769000000000000000.shim -p
skillshare backup files purge ./AGENTS.md -p
```

Preview the selected scope with `cleanup`. `--missing` instead selects all versions of missing files with an available parent, excluding handoffs and links. `delete` targets one version and `purge` targets all versions of one file. These three actions can remove the last copy. Review the paths, IDs and bytes, then repeat with `--confirm <token>` from that preview. Preview again after a conflict or partial failure. Source files, `origin` and Git history stay intact.

## Dashboard {#dashboard}

**Settings › Backup** in [`skillshare ui`](/docs/reference/commands/ui) has three tabs:

- **Target folders** — the snapshots above, grouped by day. Filter by target or **Agents only**. Open a snapshot to see each folder's file count and size, **Restore** any one of them (skill and agent entries alike), **Copy path**, or **Delete this backup**. **Back up now** and **Clean up old backups** match `backup` and `--cleanup`. The retention summary next to them opens a panel to change the count and size limits, and **Delete all** removes every snapshot after you confirm. Files, MCP and Hooks backups are not affected.
- **Files** — the file history above. Pick a file to see its versions with their reason, then **Preview and restore** shows the diff with the current file or the full version. A link is replaced only after you confirm **Restore and cut the link**. In global mode, select the summary above the list to change retention limits. In project mode the limits are read-only. **Clean up old backups** previews versions beyond those limits. **Remove leftovers** previews backups of missing files only when the parent folder is available. It skips handoffs and links. Use the trash button for one version or **Delete all** for one file’s history. Expand a file to check IDs, times and sizes before confirming. The attach-time `origin` stays.
- **MCP** — the backups taken before each MCP config write, grouped by Agent config, with the servers each one added, changed or removed. **Preview and restore** opens the same restore dialog as the **MCP** page (or [`mcp restore`](/docs/reference/commands/mcp) on the command line).

![Settings › Backup › Files: preview an earlier CLAUDE.md version before restoring](/img/backup-files-preview.png)

In project mode the page covers only the project: its agent snapshots in `.skillshare/backups/`, files inside the project, its handoffs, and the backups of its MCP configs. Deleted skills and agents are not here; they go to the **Trash** tab of **Skills** and **Agents**.

## Options

| Flag | Description |
|------|-------------|
| `--all` | Backup both skills and agents |
| `--project, -p` | Use project mode (`.skillshare/backups/`); **agents only** |
| `--global, -g` | Use global mode (default for skills) |
| `--list, -l` | List all backups; with `-p`, the project's |
| `--cleanup, -c` | Remove old snapshots and abandoned incomplete directories; with `-p`, the project's |
| `--delete <timestamp>` | Delete one backup; with `-p`, or `backup agents` inside a project, from `.skillshare/backups/` |
| `--target, -t <name>` | Target specific backup (alternative to positional arg) |
| `--dry-run, -n` | Preview without making changes |

[File History](#file-history)

```text
backup files [-p | -g]
backup files restore <path> <id> [--unlink] [--dry-run | -n]
backup files retention [--keep N] [--days N] [--max-mb N]
backup files cleanup [--missing] [--dry-run | -n | --confirm <token>]
backup files delete <path> <id> [--dry-run | -n | --confirm <token>]
backup files purge <path> [--dry-run | -n | --confirm <token>]
```

`backup` also accepts a positional kind argument: `skillshare backup agents` scopes the backup to agent targets only.

## Backup Structure

```
~/.local/share/skillshare/backups/
├── 2026-01-20_15-30-00/
│   ├── claude/
│   │   ├── skill-a/
│   │   └── skill-b/
│   └── cursor/
│       ├── skill-a/
│       └── skill-b/
└── 2026-01-19_10-00-00/
    └── claude/
        └── ...
```

The skill directories present depend on the target's mode — see [What Gets Backed Up](#what-gets-backed-up).

## What Gets Backed Up {#what-gets-backed-up}

A backup protects only what `sync` could destroy: **local content that exists in the target but not in your source.**

- Regular files and directories in targets are backed up
- Per-skill symlinks in merge-mode targets are **skipped** — they point into your source, which is the single source of truth and already safe. `skillshare sync` recreates them
- Other links, such as one you made to a skill in your work folder or a link inside a local skill, are kept **as links**. The files they lead to are not copied, and `restore` creates the links again

This means:
- In merge mode: Only local (non-symlinked) skills are backed up. Synced skills live in the source
- In copy mode: All managed skill directories are backed up (they are real files)
- In symlink mode: Nothing is backed up (entire directory is a single symlink)
- A target folder that is another tool's link (a dotfiles manager) is backed up from the directory it leads to; `restore` replaces that directory's contents and keeps the link

If a target contains nothing but symlinks, skillshare's own `.skillshare-manifest.json`, and OS files like `.DS_Store`, no backup is created and `backup` reports nothing to do — an empty restore point is not useful.

## Backups & Disk Space {#backups--disk-space}

Snapshots never copy your source, so they stay small; the [file history](#file-history) keeps only the single source files skillshare itself rewrote. Three separate mechanisms are easy to confuse:

| Mechanism | Scope | What it controls |
|-----------|-------|------------------|
| `.gitignore` in your source | Git only | What Git tracks. Ignored files still exist on disk |
| `ignore:` in `config.yaml` | `sync` | Which files `sync` copies into targets (mainly copy mode). See [sync](/docs/reference/commands/sync) |
| Backup | Snapshot | Local target content only — symlinks are not followed, so source artifacts are excluded |

Because symlinked skills are not followed, heavy artifacts living inside a source skill (model weights, `.venv`, browser profiles, media) are **never** copied into a snapshot, whether or not `.gitignore` or `ignore:` mentions them.

Retention runs automatically after every `sync`, using the default policy below. To inspect usage manually:

```bash
du -sh ~/.local/share/skillshare/backups   # Total size on disk
skillshare backup --list                   # Per-snapshot sizes
skillshare backup --cleanup --dry-run      # Preview cleanup, including abandoned incomplete directories
```

Copy-mode targets are the one case where snapshots can still grow: those are real files, so anything under a skill directory is copied. Keep runtime caches and large artifacts outside the skill tree, or exclude them with `ignore:` so they never reach the target in the first place.

## Agent Backup {#agent-backup}

Agents have their own backup flow that runs alongside skill backups, with two distinctions worth knowing:

**Entry naming.** Agent backups are stored under `<target>-agents/` inside each timestamp directory, parallel to the skill backup. For example, after `skillshare backup --all` the layout looks like:

```
~/.local/share/skillshare/backups/2026-01-20_15-30-00/
├── claude/          # Skills backup for claude
├── claude-agents/   # Agents backup for claude
└── cursor/
```

A small hidden file beside each folder, such as `.claude-agents.origin.json`, records whether it holds skills or agents and which folder it was made from. `restore` uses it to [ask before restoring into another folder](/docs/reference/commands/restore#other-folder).

**Project mode is the inverse of skills.** In project mode (`-p`), `backup` refuses to back up skill targets but **does** back up agent targets. The error you'll see if you forget the `agents` filter:

```
backup is not supported in project mode (except for agents)
```

So in project mode you must say either `skillshare backup -p agents` or `skillshare backup -p --all`. `--list -p` and `--cleanup -p` need no filter; they work on `.skillshare/backups/`.

```bash
skillshare backup agents                  # All agent targets (global)
skillshare backup agents claude           # Only claude's agents
skillshare backup agents -p               # Project agent targets
skillshare backup --all                   # Skills + agents in one shot
```

See [Agents](/docs/understand/agents) for the agent resource model and [restore](/docs/reference/commands/restore) for recovery.

## See Also

- [restore](/docs/reference/commands/restore) — Restore from backup
- [sync](/docs/reference/commands/sync) — Auto-creates backups
- [target remove](/docs/reference/commands/target) — Auto-creates backups
