# Backup & Restore

**Skills: global mode only** (project skill targets are reproducible via `install -p && sync`). **Agents: both modes** — `backup -p agents` works in project mode; plain `backup -p` errors.

## backup

Create backups of target skill directories.

```bash
skillshare backup                # All targets
skillshare backup claude         # Specific target
skillshare backup agents         # Agent targets
skillshare backup --all          # Skills + agents
skillshare backup --list [-p]    # List existing backups (-p: the project's)
skillshare backup --cleanup [-p] # Remove old snapshots and abandoned incomplete directories
skillshare backup --delete <timestamp> [-p] [--dry-run]  # Delete one backup (timestamp from --list; `backup agents` in a project implies -p)
```

**Location:** `~/.local/share/skillshare/backups/<timestamp>/` (XDG data dir, not config). Project agent backups: `.skillshare/backups/`.

If backups run in the same second, a changed version gets a later timestamp. A single unchanged target can reuse the latest snapshot. Targets backed up as a batch share a timestamp so cleanup can keep them together.

**Scope:** Local target content only. Merge-mode symlinks are skipped — they point into the source, which is already the source of truth, and `sync` recreates them. A target holding only symlinks, skillshare's own `.skillshare-manifest.json` and OS files like `.DS_Store` produces no backup. Retention (10 snapshots / 30 days / 500 MB, newest always kept) runs automatically after every `sync`. Change the count and size in the global config with `backup.max_count` and `backup.max_size_mb` (`0` = no limit).

Cleanup also removes incomplete `.snapshot-*` directories left by interrupted backups, including when there are no completed snapshots. `--list` and its size total exclude them; `backup --cleanup --dry-run` previews their removal. Cleanup skips the backup directory while a backup is being written; retry after it finishes.

## backup files

Earlier versions of single files skillshare rewrote (AGENTS.md, CLAUDE.md, shared-file locations, `config.yaml` saved in the dashboard's editor, and skill or agent files changed by the dashboard editor, its target setting, or MCP `apply_skill_edit`).

```bash
skillshare backup files [list] [-p|-g]                        # Files with saved versions
skillshare backup files show <path>                           # Versions, newest first
skillshare backup files restore <path> <id> [--unlink] [--dry-run]
```

IDs: `<time>[.<reason>]` (saved before a write; reason `convert`, `shim`, `edit`, `collect`, `attach`, `delete`, `restore`), `drift:<time>[.<reason>]` (a user edit skillshare replaced; `overwrite`, `mode`, `restore`), `origin` (the file before a shared file was first attached). Restore saves the current content first; a symlinked path needs `--unlink`. Project mode covers its files, skills, agents and configured memory sources and its own handoff backups. Use `-g` to restore a deleted handoff when the checkout is gone. A target named `files` needs `backup -t files`.

### File history cleanup

Use the selected scope explicitly. A request to tidy notes, forget one fact or
remove a secret from a note does not authorize deleting backups.

```bash
skillshare backup files retention -g
skillshare backup files retention --keep 10 --days 30 --max-mb 500 -g
skillshare backup files cleanup -p
skillshare backup files cleanup --missing -p
skillshare backup files delete "$path" "$id" -p
skillshare backup files purge "$path" -p
```

The second command changes machine-wide limits immediately, so use it only with
explicit approval. Defaults are 10 versions per path and kind, unlimited days and
unlimited total MiB. Zero disables a limit. Automatic pruning runs on new backups,
preserving the newest history and drift copies even above budget.

The last four commands preview. Report safe paths, version IDs, total bytes and
what recovery will be lost. `--missing` skips handoffs and unavailable parents.
It can remove the last copy, as can `delete` and `purge`. Only after the user
approves that exact list, repeat the same command with `--confirm <token>` from
its preview. On conflict, preview again and ask again. Verify with `show` or
`list`. Never promise complete erasure. The current file, attach-time `origin`,
other machines and Git history are outside this cleanup. Revoke exposed credentials.

The dashboard's **Settings › Backup** has the same in three tabs: **Target folders**, **Files**, **MCP** (also in project mode, scoped to the project).

## restore

Restore prepares a copy beside the target before moving the original aside. If replacement fails, it tries to put the original back and reports its location if that also fails.

```bash
skillshare restore claude --force                          # Latest backup
skillshare restore claude --from 2026-01-14_21-22 --force  # Specific backup
skillshare restore claude --force --yes                    # Also when the backup was made from another folder
```

A target folder that is not empty needs `--force`, which replaces the whole folder:
files added after the backup are removed. Preview with `--dry-run` and get approval first.

For native agents, use `restore agents <target>` (and `-p` for project agents).
`restore --all <target> -g` restores global skills + agents, skipping the one without a
backup (it fails when neither has one); with `-p` it restores project agents only.
Backups record what they hold and the folder they were made from. When the target now
points to another folder, restore names both and asks. `--force` does not answer that and
a run without a terminal fails, so preview with `--dry-run`, show the user both folders,
and add `--yes` only after they agree. Backups are never used for the other kind; an older
backup that could be either is refused, and the error names the folder to copy from.
MCP recovery is separate: `mcp restore <backup-id>` restores managed native entries
without changing source definitions; see [mcp.md](mcp.md).

## Best Practices

- Run `backup` before major changes
- Use `--dry-run` with restore to preview
- Run `sync` after `restore` to recreate symlinks for synced skills
- Retention is automatic; use `--cleanup` only to prune on demand
