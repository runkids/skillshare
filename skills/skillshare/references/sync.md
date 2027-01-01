# Sync, Collect, Commit, Push & Pull

| Command | Direction | Project? |
|---------|-----------|:--------:|
| `sync` | Source → Targets | ✓ (auto) |
| `collect` | Targets → Source | ✓ (auto) |
| `push` | Source → Remote | ✗ |
| `pull` | Remote → Source → Targets | ✗ |

**Auto-detection:** `sync` and `collect` auto-detect project mode when `.skillshare/config.yaml` or `skillshare/config.yaml` is found. Use `-g` to force global.

## sync

Skill discovery skips `node_modules` inside a skill, even without an `ignore` pattern. A dependency's `SKILL.md` won't become a separate skill. Keep `**/node_modules/**` in `ignore` to exclude the dependency files from copies. Links still expose the original files, so `audit` continues to check them. When a symlink target exposes the whole source, `analyze` and the sync summary count these nested skills without installing them separately.

Distribute skills from source to all targets using each target's sync mode (`merge` / `copy` / `symlink`).

A single name such as `targets: cursor` means the same as `targets: [cursor]`. In merge and copy modes, if sync detects an unreadable `targets` field or `targets: ["*"]` on a skill or agent, it warns and keeps existing entries without adding new ones. Symlink mode links the entire directory.

```bash
skillshare sync                # Execute (auto-detects mode)
skillshare sync --all          # Sync skills + agents + extras + MCP + hooks
skillshare sync --dry-run      # Preview
skillshare sync --force        # Override conflicts
skillshare sync --json         # JSON output
skillshare sync -g             # Force global mode
```

With `--json`, each `details` entry carries that target's `warnings` (unmatched include, an exclude that removes every included skill, failed prunes). `sync agents --json` prints `{"agents": [...], "duration": ...}` with one row per agent target in the same shape; `sync --all --json` adds those rows as `agents`. A run that stops before syncing any target gives the reason in a top-level `error`.

When registered project folders are missing, global `sync` and `sync --all` report the number skipped in the top-level `warnings` array, including during `--dry-run`.

Before linking, `sync` adopts the install record of a skill moved by hand (`mv`) when exactly one unchanged copy with that name exists; it never removes a record. `--dry-run` adopts nothing.

In project mode, adoption updates only the moved declared skill's config entry,
ignore rule and existing lock pin. A stale record without a move leaves those
files unchanged; unrelated remote installs are not added to the project manifest.

Sync runs every target. A target whose sync fails, or whose own settings are invalid (for example a skills path that is a file), is reported as failed and skipped; the rest still sync and the command exits non-zero. Links and copies of skills, agents and extras whose source folder is empty are kept with a warning, because the folder's drive may not be connected: ask the user whether they deleted the files before you delete that folder or sync with `--force` (`sync --force` covers skills only; agents and extras need `sync agents --force` or `sync extras --force`, with the same `-g` or `-p`). Extras copies (where file links are unavailable) whose recorded source folder no longer exists, for example after the project moved, are kept too, as they may be the only ones left: ask before `sync extras --force`. A source folder that cannot be read keeps them too, with `--force` as well (sync warns for skills and copied agents, not for extras): fix its permissions or its drive, then sync again. Config-wide problems (source, global `mode`/`target_naming`, `git_root`, extras) still stop sync before any target runs. Under `target_naming: standard`, a skill name must equal its directory name and use at most 64 lowercase letters (any script), digits and single hyphens, with no leading or trailing `-` and no underscores; other skills are warned and skipped. Skills that share a name sync under their full path names (`_team-a__ui`, `_team-b__ui`) instead, and a skill at the top of the source keeps its name; if a full path name is itself another skill's name, that skill is warned and skipped. To give each its own name, rename one (its folder and its `name:`) or adjust filters. `target_naming: prefixed` (copy mode only; merge or symlink targets fail validation, and `status` and `doctor` flag them before sync, `target list` too for targets under `targets:`, with the fix `mode: copy`) applies the same rules except that `name:` need not match the directory (sync lists such skills), then names each skill inside a tracked repo `<repo>-<name>` (repo folder without `_`, e.g. `mattpocock-skills-prototype`) in both the folder and the copy's `name:`, so same-named skills from different repos both sync; a name already starting with the repo is kept, and prefixed names over 64 characters are skipped. Switching between namings renames managed entries in place. From `prefixed` to `flat` that includes a skill whose `name:` differs from its directory; `standard` skips such a skill and its copy is pruned.

### Sync modes (quick reference)

- `merge` (default): per-skill symlinks, preserves local target skills.
- `copy`: real-file copies with `.skillshare-manifest.json` tracking managed entries.
- Sync keeps a copy that was edited in the target, or cannot be verified, when its source changes or is deleted, and warns; only `--force` replaces or removes it, so ask first.
- Agents in merge and copy mode: the user's own file, or a live link that leads outside the agents source, on an agent's name is kept and reported as `kept local agents`; only `--force` on agents (`sync agents --force`, `sync --all --force`) replaces it, so ask first. A folder with that name that holds anything is never replaced, not even by an `extension`; the user moves it out. A target with an `extension` overwrites what has the name of its output.
- `symlink`: whole target directory symlinked to source. Switching a target to it stops with `local edits would be lost` when target files differ from the source. Show the user the named files before running `sync --force`, which keeps the source's version; project skill targets have no backup.

**Tracked repo roots are an exception to the directory-name rule above.**
Under `target_naming: standard`, a top-level `SKILL.md` in `_tools` with
`name: review` syncs as `review`, including when switching from `prefixed`.
The name must still be valid. If `team/review` shares that name, the next
sync uses the full path names `_tools` and `team__review` for the two skills.
Nested skills still have to match their directory names.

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

Plain `skillshare sync` only syncs skills. If agents need to be added or updated,
it suggests `skillshare sync agents` in the same scope. The hint counts each
agent once across targets and is omitted with `--quiet`, `--json`, `--dry-run`
or explicit `sync skills`.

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
skillshare sync extras --force    # Overwrite conflicts; replaced files stay in `backup files`
```

Config example:
```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
```

Source: `~/.config/skillshare/extras/<name>/` (global) or `.skillshare/extras/<name>/` (project). Modes: `merge` (default, per-file symlinks), `copy`, `symlink`.

`--json` returns a non-zero exit status when extras sync has errors. `sync --all` also exits non-zero when an extras target fails, with or without `--json`. An extra whose source directory does not exist is skipped with a hint, not created. For single-file extras, `--dry-run` also reports edits that would be backed up before replacement.

Identical local files are preserved and reported as `local preserved`; `sync extras` does not suggest `--force` for them. They remain local files, not managed links.

For full extras management (`init`, `list`, `remove`, `collect`), see [extras.md](extras.md).

## collect

Import skills or agents from target(s) to source.

Collect searches subfolders until it finds a skill. It copies `mlops/axolotl` into the source as `mlops__axolotl`. If two paths in one target produce the same name, the scan fails for that target. Rename one of the folders and try again.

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

A skill folder whose name is disabled in the source root's `.skillignore` or `.skillignore.local` is not collected, even with `--force`. The same goes for agents disabled in the agents source's `.agentignore` or `.agentignore.local`.

If several targets hold the same name, `collect --all` takes it from the first target in name order and skips the others, even with `--force`. To take another version, run `collect <target>` (agents: `collect agents <target>`), with `--force` if the source already has the name.

Exits 1 when a target could not be read (`scan_errors` in JSON, by target) or an item failed to copy (`failed`, by item); everything else is still collected. A failed copy leaves the source unchanged, so fix the cause and rerun.

Even with `--force`, a skill is skipped if its source folder is a group (skills in a folder with no `SKILL.md` of its own), or a skill with nested skills that the target's copy lacks, because replacing it could delete them; rename its folder in the
target, and the `name:` in its `SKILL.md` to match, to collect it.

## commit and Git scope

If Git ignores untracked files inside skill folders, the warning lists up to five paths, even on a dry run. These files stay local. Check the skill’s `.gitignore` and your global Git ignore rules if another machine needs them.

Resolve merge conflicts before `commit` or `push`, even for a dry run. Both leave untracked `.skillignore.local` and `.agentignore.local` files out. Git still includes changes to tracked copies.

Skillshare skips Python caches (`__pycache__/` and `*.pyc`) without an ignored-file warning. The next commit stops tracking regular files matching those patterns and keeps the local copies. Other machines may lose those copies on pull.

`skillshare commit -m "Update resources"` creates a local checkpoint without pushing.
Global `commit`, `push`, and `pull` use `git_root`: `skills` (default), `agents`,
`extras`, or `root`. Inspect the configured repository rather than assuming it is
always the skills directory. A Git-root mismatch is an error; do not relocate `.git`
or initialize a replacement repository as an automatic recovery step.

## push

Git commit and push source to remote. **Global mode only.**

```bash
skillshare push                # Default message
skillshare push -m "message"   # Custom message
skillshare push --pull         # Merge remote changes, push, then sync targets
skillshare push --dry-run      # Preview
```

Git reports `fetch first` or `non-fast-forward` when the remote has commits you need to pull. If you see `[remote rejected]`, check the server’s reason above the error. Pulling cannot fix a branch protection rule or a file size limit.

At `git_root: root`, unpushed commits that add or modify `config.yaml` (including
its directory tree) block push, `--pull`, and `--dry-run`. Unpushed means on no
ref of the push remote (upstream remote, or `origin` before the first push);
push always sends only the current branch there. Remove the file from the listed
commits with the `git rebase -i <commit>` shown in the error and amend them
before retrying; skillshare never rewrites history automatically. A later
removal does not erase earlier contents. Removal-only commits remain pushable.

If the user moved a source (skills, agents, extras, or the `mcp.yaml` that `sources.mcp`
names) from its place in the Git repository to a folder outside it, `commit` and `push` (dry runs included) refuse when committing would delete
its files from the repository, because other machines would lose them on their next pull.
Ask the user which they want: move it back, replacing any link at its old
location, and restore its path in `config.yaml` if it changed; or stop backing it up there
by running the last two commands in the error. Its `git commit -a` also commits every other
pending change to tracked files. If a link remains at the old location, `push` would upload
it, so first add the path the error names to `.gitignore`, without a trailing slash, and run
the `git rm -r --cached` command it shows. Never swap in another folder: that deletes its
backup. Otherwise `push` succeeds and warns that it does not back up that source (a moved
`mcp.yaml` gets no such warning).

**Project mode:** Use `git push` directly on the project repo.

## pull

Git pull from remote and sync to all targets. **Global mode only.**

```bash
skillshare pull                # Pull + sync
skillshare pull --dry-run      # Preview
```

Even on the first pull, skillshare merges `.metadata.json` by entry and combines additions to the managed block in `.gitignore`. A rule removed on either machine stays removed. Conflicting edits outside the block still require manual resolution. Other conflicts stop the pull, undo the merge and list the affected files.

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

**Registered projects:** `skillshare project share <project>` moves a machine-local
registration into the global `config.yaml`. Neither `push` nor `pull` transfers that
file. On another machine, register the checkout at its local path with
`skillshare project add <root> --target <target>` or share the configuration separately.

**Team sharing (project):** Edit `.skillshare/skills/` → `git commit && git push` → Team: `git pull && skillshare install -p && skillshare sync`
