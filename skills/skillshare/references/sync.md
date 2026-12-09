# Sync, Collect, Commit, Push & Pull

| Command | Direction | Project? |
|---------|-----------|:--------:|
| `sync` | Source → Targets | ✓ (auto) |
| `collect` | Targets → Source | ✓ (auto) |
| `push` | Source → Remote | ✗ |
| `pull` | Remote → Source → Targets | ✗ |

**Auto-detection:** `sync` and `collect` auto-detect project mode when `.skillshare/config.yaml` or `skillshare/config.yaml` is found. Use `-g` to force global.

## sync

Distribute skills from source to all targets using each target's sync mode (`merge` / `copy` / `symlink`).

```bash
skillshare sync                # Execute (auto-detects mode)
skillshare sync --all          # Sync skills + agents + extras + MCP + hooks
skillshare sync --dry-run      # Preview
skillshare sync --force        # Override conflicts
skillshare sync --json         # JSON output
skillshare sync -g             # Force global mode
```

With `--json`, each `details` entry carries that target's `warnings` (unmatched include, an exclude that removes every included skill, failed prunes). `sync agents --json` prints `{"agents": [...], "duration": ...}` with one row per agent target in the same shape; `sync --all --json` adds those rows as `agents`.

Before linking, `sync` adopts the install record of a skill moved by hand (`mv`) when exactly one unchanged copy with that name exists; it never removes a record. `--dry-run` adopts nothing.

In project mode, adoption updates only the moved declared skill's config entry,
ignore rule and existing lock pin. A stale record without a move leaves those
files unchanged; unrelated remote installs are not added to the project manifest.

Sync runs every target. A target whose sync fails, or whose own settings are invalid (for example a skills path that is a file), is reported as failed and skipped; the rest still sync and the command exits non-zero. Config-wide problems (source, global `mode`/`target_naming`, `git_root`, extras) still stop sync before any target runs. Under `target_naming: standard`, a skill name must equal its directory name and use at most 64 lowercase letters (any script), digits and single hyphens, with no leading or trailing `-` and no underscores; other skills are warned and skipped. Skills that share a name sync under their full path names (`_team-a__ui`, `_team-b__ui`) instead, and a skill at the top of the source keeps its name; if a full path name is itself another skill's name, that skill is warned and skipped. To give each its own name, rename one (its folder and its `name:`) or adjust filters. `target_naming: prefixed` (copy mode only; merge or symlink targets fail validation, and `status` and `doctor` flag them before sync, `target list` too for targets under `targets:`, with the fix `mode: copy`) applies the same rules except that `name:` need not match the directory (sync lists such skills), then names each skill inside a tracked repo `<repo>-<name>` (repo folder without `_`, e.g. `mattpocock-skills-prototype`) in both the folder and the copy's `name:`, so same-named skills from different repos both sync; a name already starting with the repo is kept, and prefixed names over 64 characters are skipped. Switching between namings renames managed entries in place; switching away from `prefixed`, a skill whose `name:` differs from its directory is copied again and its old copy pruned.

### Sync modes (quick reference)

- `merge` (default): per-skill symlinks, preserves local target skills.
- `copy`: real-file copies with `.skillshare-manifest.json` tracking managed entries.
- `symlink`: whole target directory symlinked to source.

Tracked repositories with `skills/<known-agent>/<skill-path>/SKILL.md` use exact
agent routing in merge/copy mode only when the same complete suffix occurs beneath
at least two distinct canonical agents under the same `skills/` parent. A lone
agent-like category remains ordinary. Canonical aliases and account `agent:`
identities match. Compatible targets sharing a skills folder select the union of
their agent identities, preserving each other's managed variants; incompatible
settings retain overlap/conflict diagnostics. Source-local target overrides beat nonempty
frontmatter targets, then variant inference, then old host-path inference. An empty
override sends that physical variant to all targets. Ignores and filters keep using
physical relative/flat names, and ambiguous aliases need an explicit selection.
Agent-named folders that contain their own SKILL.md remain ordinary skills, including their nested skills.
Source/repository status counts logical skills and reports physical variants;
resource rows, sync results, and context cost count actual files. Full-directory
symlink mode exposes all files. No conversion or sparse checkout is performed.
On upgrade, merge/copy removes previously managed variants that do not match the
target's Agent, with an automatic-routing warning (also in dry-run). Restore a
desired copy with a source-local target override; an empty override targets all.

Copy mode note:
- `skillshare doctor` duplicate checks ignore manifest-managed copy entries (expected mirrors of source).
- Duplicate warnings in copy mode are for true local copies that collide with source skill names.

## Agents and MCP

`skillshare sync agents` distributes native agents. `skillshare sync mcp` applies
MCP settings; see [native-agents.md](native-agents.md) and [mcp.md](mcp.md).

## sync plugins

`skillshare sync plugins [name]` is an alias for `plugin sync [name]`.
It uses native clients to install selected bindings and uninstall deselected ones,
retaining their definitions. `plugin enable` / `plugin disable` only save selection.
Plugins are excluded from `sync --all` because plugin sync runs each Agent's native
installer (network, snapshots, slower, more ways to fail); add `--plugins` to run it
last (`sync --all --plugins`, no TUI, `plugins` in `--json`). Ordinary sync flags such
as `--force` do not apply. See [plugins.md](plugins.md) for compatibility and recovery.

```bash
skillshare sync plugins --dry-run --json
skillshare sync plugins demo --target claude --no-tui
```

## sync extras

Sync non-skill resources (rules, commands, prompts) to arbitrary directories. Supports both global and project mode.

```bash
skillshare sync extras            # Sync all configured extras
skillshare sync extras --dry-run  # Preview
skillshare sync extras --force    # Overwrite conflicts
```

Config example:
```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
        mode: copy
```

Source: `~/.config/skillshare/extras/<name>/` (global) or `.skillshare/extras/<name>/` (project). Modes: `merge` (default, per-file symlinks), `copy`, `symlink`.

`--json` returns a non-zero exit status when extras sync has errors. `sync --all` also exits non-zero when an extras target fails, with or without `--json`. An extra whose source directory does not exist is skipped with a hint, not created. For single-file extras, `--dry-run` also reports edits that would be backed up before replacement.

Identical local files are preserved and reported as `local preserved`; `sync extras` does not suggest `--force` for them. They remain local files, not managed links.

Shared extras (`shared.path`): a global `sync extras`, `sync --all`, `pull` and the dashboard's full Sync record on this machine what they place, then detach a shared extra that was removed, skipped, moved to another target, or replaced by a `config.yaml` extra delivering elsewhere. Only recorded links (including ones sync found in place) and copies are checked: a link still into the source (or broken) or a copy whose hash matches is removed (`Detached <path>`); any other recorded entry (edited copy, a link or folder where a copy was, a file where a link was, a replaced parent folder) stays and an edited single file is saved as a drift backup (`Kept <path>`, the backup's path). Files sync never placed are untouched; narrowing a filter detaches nothing. `--json` adds `detached.removed` and `detached.retained`; `sync --all --json` warns `extra content kept: <path>`; the dashboard's pull returns them as `retained`. A dashboard or `extras list` TUI sync of one extra detaches only that extra's own departed deliveries (e.g. its old target); a dashboard sync of one project records but does not detach; the rest waits for the next full sync. If the placement record cannot be saved, the target reports the error and the entries a folder extra in `merge` or `copy` mode (or with an extension) created or changed for it are rolled back (links already in place stay), so the next sync places and records them again; a single-file extra or a `symlink` folder stays in place and the next sync records it. If the record cannot be read, the global extras sync stops with the error and places no extra, shared or not; `sync --all` still syncs skills, agents, MCP and hooks but exits non-zero.

For full extras management (`init`, `list`, `remove`, `collect`), see [extras.md](extras.md).

## collect

Import skills or agents from target(s) to source.

```bash
# Global
skillshare collect claude      # From specific target
skillshare collect --all       # From all targets
skillshare collect --dry-run   # Preview
skillshare collect claude --json   # JSON output; existing items still require --force to overwrite
skillshare collect agents claude   # Collect agents instead of skills

# Project (auto-detected or -p)
skillshare collect claude     # From project target
skillshare collect --all           # All project targets
skillshare collect --all --force   # Skip confirmation
skillshare collect -p --json       # Project JSON output
skillshare collect -p agents --json   # Project agent JSON output
```

## commit and Git scope

`skillshare commit -m "Update resources"` creates a local checkpoint without pushing.
Global `commit`, `push`, and `pull` use `git_root`: `skills` (default), `agents`,
`extras`, or `root`. Inspect the configured repository rather than assuming it is
always the skills directory. A Git-root mismatch is an error; do not relocate `.git`
or initialize a replacement repository as an automatic recovery step.
If the shared extras file (`shared.path`) is inside the Git root, `commit` and its
`--dry-run` first check it for unusable settings and secret patterns, and stage
nothing if the check fails.

## push

Git commit and push source to remote. **Global mode only.**

```bash
skillshare push                # Default message
skillshare push -m "message"   # Custom message
skillshare push --pull         # Merge remote changes, push, then sync targets
skillshare push --dry-run      # Preview
```

At `git_root: root`, unpushed commits that add or modify `config.yaml` (including
its directory tree) block push, `--pull`, and `--dry-run`. Unpushed means on no
ref of the push remote (upstream remote, or `origin` before the first push);
push always sends only the current branch there. Remove the file from the listed
commits with the `git rebase -i <commit>` shown in the error and amend them
before retrying; skillshare never rewrites history automatically. A later
removal does not erase earlier contents. Removal-only commits remain pushable.

When the shared file is inside the Git root, `push` checks it as `commit` does,
with each outgoing version under `config.shared.yaml`, `shared.path` and its link
target (fully), and under earlier in-root names this machine recorded for them
(secret patterns only), before staging and any `--pull` and again right before
uploading. It refuses with each commit, file and reason, never the value, and the
`git rebase -i` command; a commit refused only by the final check stays local.
`--dry-run` checks the file and existing commits, not what it would commit.

**Project mode:** Use `git push` directly on the project repo.

## pull

Git pull from remote and sync to all targets. **Global mode only.**

```bash
skillshare pull                # Pull + sync
skillshare pull --dry-run      # Preview
```

If both machines committed, `pull` merges them and resolves `.metadata.json` conflicts automatically. A conflict in any other file stops the pull, undoes the merge, and names the files; the user resolves it with git in the source directory.

With `shared.path` set, the `sync extras` a `root` or `extras` pull runs also applies the shared extras. If the shared file cannot be used, `pull` still fetches and merges, then exits non-zero naming the cause; fix the file on the machine that published it and push.

**Project mode:** Use `git pull` directly, then `skillshare sync`.

## Common Workflows

**Local editing:** Edit the source → `sync`. Editing a merge/symlink target also edits
the source; editing a copy target does not. Inspect `diff` before collecting copies.

**Import local changes:** `collect <target>` → `sync`

**Cross-machine sync (global):** Machine A: `push` → Machine B: `pull`. `pull` syncs
only what `git_root` holds. Plugins, hooks and MCP live in `config.yaml`, which no
scope tracks: run `sync --all --plugins` after `pull`, re-add plugins from an
HTTPS source on each machine (imports are not portable), and keep MCP in a
`sources.mcp` file inside a `root`-scope repository to version it.

**Team sharing (project):** Edit `.skillshare/skills/` → `git commit && git push` → Team: `git pull && skillshare install -p && skillshare sync`
