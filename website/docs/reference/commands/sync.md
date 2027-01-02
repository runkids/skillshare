---
sidebar_position: 2
description: Reference for skillshare sync, which pushes skills from source to all targets.
---

# sync

Push skills from source to all targets.

Use `skillshare sync hooks` for native hooks (see [hooks](./hooks.md)).
Use `skillshare sync mcp` for MCP connection settings, or `skillshare sync --all`
to include skills, agents, extras, MCP and hooks. MCP synchronization uses entry
ownership and conflict checks rather than skill symlinks. See [mcp](/docs/reference/commands/mcp).

:::info Why is sync a separate command?
Operations like `install` and `uninstall` only modify source — sync propagates to targets. This lets you batch changes, preview with `--dry-run`, and control when targets update. See [Why Sync is a Separate Step](/docs/understand/source-and-targets#why-sync-is-a-separate-step).
:::

## Agent-specific skill variants

In a tracked repository, `skills/<known-agent>/<skill-path>/SKILL.md` is recognized as an agent-specific variant only when the same complete skill path exists under at least two distinct canonical agents beneath the same `skills/` parent. Aliases of one agent alone do not qualify. A lone category such as `skills/agents/planner` remains an ordinary skill.

In merge/copy mode, variants route to the matching agent, including aliases and account targets. Compatible targets sharing one skills folder select the union of their agent identities: Codex and `universal` sharing `~/.agents/skills` keep the Codex variants. Each reader sees that shared union; incompatible settings still produce overlap/conflict diagnostics. Explicit source-local target overrides and frontmatter routing retain precedence, and ignores and include/exclude filters still apply.

Source and repository summaries count logical skills once and show physical variants separately, for example `2 skills, 4 variants`. Per-target sync operations remain physical counts. Whole-directory symlink mode exposes every variant; `status` and `doctor` explain this limitation and recommend merge or copy for automatic routing.

## When to Use

- After installing, uninstalling, or editing skills — propagate changes to all targets
- After changing a target's sync mode — apply the new mode
- Periodically to ensure all targets are in sync

## Command Overview

| Type | Command | Direction |
|------|---------|-----------|
| **Local sync** | `sync` / `collect` | Source ↔ Targets |
| **Remote sync** | `push` / `pull` | Source ↔ Git Remote |

- `sync` = Distribute from Source to Targets
- `collect` = Collect from Targets back to Source
- `push` = Push to git remote
- `pull` = Pull from git remote and sync

## Overview

```mermaid
flowchart TD
    REMOTE["`Remote
(git)`"]
    SOURCE["`SOURCE
~/.config/skillshare/skills/`"]
    CLAUDE["Claude"]
    CURSOR["Cursor"]
    CODEX["Codex"]

    SOURCE -- push --> REMOTE
    REMOTE -- pull --> SOURCE
    SOURCE -- sync --> CLAUDE
    SOURCE -- sync --> CURSOR
    SOURCE -- sync --> CODEX
    CLAUDE -- collect --> SOURCE
    CURSOR -- collect --> SOURCE
    CODEX -- collect --> SOURCE
```

| Command | Direction | Description |
|---------|-----------|-------------|
| `sync` | Source → Targets | Push skills to all targets |
| `collect <target>` | Target → Source | Collect skills from target to source |
| `push` | Source → Remote | Commit and push to git |
| `pull` | Remote → Source → Targets | Pull from git, then sync |

---

## Project Mode

When `.skillshare/config.yaml` exists in the current directory, sync auto-detects project mode:

```bash
cd my-project/
skillshare sync          # Auto-detected project mode
skillshare sync -p       # Explicit project mode
```

**Project sync** defaults to merge mode (per-skill symlinks), but each target can be set to copy or symlink mode via `skillshare target <name> --mode copy -p`. Project skill targets are not backed up, because they are reproducible from source. Agent targets are, in `.skillshare/backups/`.

When sync adopts a hand-moved declared skill, only that skill's project entry,
ignore rule and existing lock pin follow the move. A stale install record alone
does not change `config.yaml`, `.gitignore` or `skills.lock.json`, and other
remote installs in the source are not added to the project's `skills:` list.

```
.skillshare/skills/                 .claude/skills/
├── my-skill/          ────────►    ├── my-skill/ → (symlink)
├── pdf/               ────────►    ├── pdf/      → (symlink)
└── ...                             └── local/    (preserved)
```

### Cleanup after a default path moves {#project-path-cleanup}

A project config stores target names, not paths, so a target follows its built-in
default. When a tool changes that default — as goose and openhands did when they
adopted `.agents/skills` — the skills skillshare wrote to the old directory stay
behind, and the tool reads both locations and lists every skill twice.

Project sync removes them. For each target without an explicit `path:`, it looks
at the directories that target's runtime also scans, and in any of them that no
configured target writes to, it removes the entries skillshare created. Folders
you made yourself and symlinks pointing outside the project are never touched.
The same cleanup runs when you delete a target from `.skillshare/config.yaml`
whose folder another target reads: drop `claude` and keep `goose`, and goose's
sync removes the links skillshare left in `.claude/skills`. `target remove`
turns those links into copies instead, which this cleanup leaves alone; it
warns which targets still read them.

```
  Cleaned 1 leftover skill from .goose/skills: 'goose' also reads that folder; its skills are in .agents/skills
```

Setting an explicit `path:` for a target opts it out of the cleanup, and
`--dry-run` previews what would be removed without changing anything.

---

## Sync

Push skills from source to all targets.

```bash
skillshare sync              # Sync skills to all targets
skillshare sync agents       # Sync agents only
skillshare sync --all        # Sync skills + agents + extras + MCP + hooks
skillshare sync --dry-run    # Preview changes
skillshare sync -n           # Short form
skillshare sync --force      # Overwrite all managed skills
skillshare sync -f           # Short form
```

| Flag | Short | Description |
|------|-------|-------------|
| `--all` | | Also sync agents, extras, MCP and hooks after skills (plugins only with `--plugins`) |
| `--plugins` | | With `--all`, also sync plugins as the last step; an error without `--all` |
| `--dry-run` | `-n` | Preview changes without writing |
| `--force` | `-f` | Overwrite all managed entries regardless of checksum (copy mode) or replace existing directories with symlinks (merge mode), and remove what an [empty source folder](../targets/configuration.md#empty-source-folders) left in the targets. Agents and extras need `sync agents --force`, `sync extras --force` or `--all` |
| `--json` | | Output as JSON |
| `--quiet` | `-q` | Suppress token summary, budget warnings and the pending agent hint |

### JSON Output

In global mode, unknown keys in `config.yaml` produce a warning. For example, change `targets.claude.skills.excludes` to `targets.claude.skills.exclude`. The misspelled key has no effect, so sync can still copy or link skills you meant to exclude. The top-level `warnings` array lists these keys, including during `--dry-run`.

When registered project folders are missing, global `sync` and `sync --all` report the number skipped in the top-level `warnings` array, including during `--dry-run`.

```bash
skillshare sync --json
```

```json
{
  "targets": 3,
  "linked": 12,
  "local": 2,
  "updated": 0,
  "pruned": 1,
  "ignored_count": 2,
  "ignored_skills": ["_team/vendor/lib", "test-draft"],
  "dry_run": false,
  "duration": "0.234s",
  "warnings": ["source link _dev-skills not followed: target is missing; kept existing target entries, nothing pruned this run"],
  "details": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 8,
      "local": 2,
      "updated": 0,
      "pruned": 1
    },
    {
      "name": "cursor",
      "mode": "merge",
      "linked": 4,
      "local": 0,
      "updated": 0,
      "pruned": 0
    }
  ],
  "context_cost": {
    "groups": [
      {
        "targets": ["claude", "cursor"],
        "always_loaded_tokens": 12400,
        "on_demand_tokens": 58200
      }
    ]
  }
}
```

The `ignored_count` and `ignored_skills` fields show skills excluded by `.skillignore` (and `.skillignore.local` if present). These are filtered at discovery time and reach only symlink mode targets, where `context_cost` still counts them. When `.skillignore.local` is active, the text output includes a `.local` source hint. See [.skillignore](/docs/reference/appendix/file-structure#skillignore-optional) for pattern syntax.

`warnings` appears when a first-level source link was not followed (see [`follow_source_links`](../targets/configuration.md#follow_source_links)), or when two skills a `standard` or `prefixed` target syncs share a name: they sync under their full path names, and the warning names them. A run that kept target entries because the link's target was unavailable says so there; `pruned` is `0` in that case by design. It also lists each target that could not be backed up before the sync (`backup failed for <target>`), and a failed cleanup of old backups (`backup cleanup failed`). A plain sync still runs; with `--force`, a target that could not be backed up is left unchanged and reported as failed. `sync agents --json` reports those in a top-level `warnings` too.

When a run stops before syncing skills to any target, for example because the skills source folder is missing, the top-level `error` gives the reason. In a project, `sync --all --json` still syncs agents when that folder is missing, and lists them under `agents`.

Each `details` entry can have its own `warnings`: the lines the text output prints under that target, such as an include filter that matches no skill, an exclude filter that removes every skill the include filter selects, an entry that could not be pruned, a skill copy mode left out because a link in it cannot be followed, old copies kept because such a skill was left out, or skills kept because [their source folder is empty or cannot be read](../targets/configuration.md#empty-source-folders).

`sync agents --json` prints one row per agent target, in the same shape as a `details` entry, with `error` set when that target failed. A run that stops before syncing any target, for example because the agents source cannot be read, sets the top-level `error`. `sync --all --json` adds the same rows as `agents`:

```json
{
  "agents": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 0,
      "local": 0,
      "updated": 0,
      "pruned": 0,
      "warnings": ["claude: agents include filter \"tutr\" matches no agent in the source, so it adds nothing to this target"]
    }
  ],
  "duration": "1ms"
}
```

### What Happens

```mermaid
flowchart TD
    TITLE["skillshare sync"]
    S1["1. Backup targets (in a project, agents only)"]
    S2["2. For each target"]
    MERGE["merge mode"]
    SYMLINK["symlink mode"]
    S3["3. Report results"]
    TITLE --> S1 --> S2
    COPY["copy mode"]
    S2 --> MERGE --> S3
    S2 --> COPY --> S3
    S2 --> SYMLINK --> S3
```

A [project](./project.md) with [`git_exclude`](./project.md#git-exclude) on also gets what sync delivered into it listed in its checkout's `.git/info/exclude`. A dry run leaves that file alone.

### When a target fails {#when-a-target-fails}

Sync runs every target; one failed target does not stop the others. A target fails when syncing it hits an error, or when its own settings in the config are invalid, for example its skills path is a file instead of a folder or its `mode` is unknown. A target with invalid settings is skipped for skills and agents in that run. Each failed target is reported (`✗ <target>  invalid config: …` in text output, `error` in its `--json` `details` entry), and the command exits non-zero after the other targets have synced.

Problems with the config as a whole still stop sync before any target runs: a missing or invalid source folder, an invalid global `mode` or `target_naming`, an invalid `git_root`, or invalid extras.

### Example Output

```text
$ skillshare sync
✓ Backup       claude, claude-work, cursor, gemini, opencode, universal → ~/.local/share/skillshare/backups/2026-09-28_12-52-50
✓ claude       43 linked · 1 pruned
✓ claude-work  43 linked · 1 pruned
✓ cursor       43 linked · 1 local · 1 pruned
✓ gemini       43 linked · 1 pruned
✓ opencode     43 linked · 1 pruned
✓ universal    43 linked · 1 pruned

✓ Synced 43 skills to 6 targets · 0.0s
  Context  ~1.2K tokens always loaded · ~18.5K on demand
```

When a folder you made already sits on the name a skill syncs to, sync keeps your folder and does not install the skill. The same goes for a link another tool put there: one that points outside the source and that the manifest does not record. Each target with such folders gets one line naming the first few (`kept local: a, b (sync --force replaces them)`), and they count as `local` instead of `up to date`. `skillshare diff` lists them as `Local override`.

---

## Collect

Collect skills from a target back to source.

```bash
skillshare collect claude           # Collect from Claude
skillshare collect claude --dry-run # Preview
skillshare collect --all            # Collect from all targets
```

**When to use**: You created/edited a skill directly in a target (e.g., `~/.claude/skills/`) and want to bring it to source.

```mermaid
flowchart TD
    TITLE["skillshare collect claude"]
    S1["1. Find local skills in target"]
    S2["2. Copy to source"]
    S3["3. Replace with symlink"]
    TITLE --> S1 --> S2 --> S3
```

**After collecting:**
```bash
skillshare collect claude
skillshare sync  # ← Distribute to other targets
```

---

## Pull

Pull from git remote and sync to all targets.

```bash
skillshare pull              # Pull from git remote
skillshare pull --dry-run    # Preview
```

**When to use**: You pushed changes from another machine and want to sync them here.

```mermaid
flowchart TD
    TITLE["skillshare pull"]
    S1["1. git pull"]
    S2["2. skillshare sync"]
    TITLE --> S1 --> S2
```

---

## Push

Commit and push source to git remote.

```bash
skillshare push                  # Auto-generated message
skillshare push -m "Add pdf"     # Custom message
```

```mermaid
flowchart TD
    TITLE["skillshare push -m 'Add pdf skill'"]
    S1["`cd source
git add → commit → push`"]
    TITLE --> S1
```

**Conflict handling:**
- If remote is ahead, `push` fails → run `pull` first

---

## Dotfiles Manager Compatibility {#dotfiles-manager-compatibility}

If you use a dotfiles manager (GNU Stow, chezmoi, yadm, bare-git) that symlinks your source or target directories, skillshare handles it transparently:

```
# Dotfiles manager creates:
~/.config/skillshare/skills/ → ~/dotfiles/ss-skills/     # symlinked source
~/.claude/skills/            → ~/dotfiles/claude-skills/  # symlinked target
```

- **Symlinked source** — all commands (`sync`, `update`, `uninstall`, `list`, `diff`, `install`) resolve the symlink before walking, so skills are discovered correctly. Chained symlinks (link → link → real dir) also work.
- **Symlinked target** — `sync` detects that the target symlink was **not** created by skillshare and preserves it. Skills are synced into the resolved directory.
- **Status/diff/collect** — `status`, `diff`, and `collect` follow external target symlinks instead of reporting conflicts.
- **Backup/restore** — `backup` and `restore` use the directory an external target symlink leads to and keep the link. `target remove` keeps the link and cleans up the directory it leads to.

:::info How sync decides
When a target directory is a symlink, sync checks whether it points to the skillshare source directory. Only symlinks created by skillshare's own symlink mode are removed during mode conversion — external symlinks (from dotfiles managers) are always preserved.
:::

---

## Sync Modes

| Mode | Behavior | Use case |
|------|----------|----------|
| `merge` | Each skill symlinked individually | **Default.** Preserves local skills. |
| `copy` | Each skill copied as real files | Compatibility-first setups, vendoring skills into a project repo, or environments where symlink behavior is unreliable. |
| `symlink` | Entire directory is one symlink | Exact copies everywhere. |

Per-target override remains the primary tuning knob:

```bash
skillshare target <name> --mode copy
skillshare sync
```

The compatibility hint is printed by [`doctor`](./doctor.md), not by `sync`. Its example target is chosen in this priority:
`cursor` → `antigravity` → `copilot` → `opencode`.
If none of these targets exist (or they already run `copy`), no compatibility hint is shown.

See [Sync Modes](/docs/understand/sync-modes) for a neutral decision matrix.

### Per-target include/exclude filters {#per-target-includeexclude-filters}

In merge and copy modes, each target can define `include` / `exclude` patterns in config:

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*]
  claude:
    path: ~/.claude/skills
    exclude: [codex-*]
```

- Matching is against flat target names (for example `team__frontend__ui`)
- An `include` pattern that matches no skill is reported, because such a target syncs nothing and drops what a previous pattern linked. Filters keep using flat names even when `target_naming: standard` or `prefixed` names the target entry after `SKILL.md`
- An `exclude` that removes every skill the `include` selects, such as `include: [tdd]` with `exclude: ["t*"]`, is reported too, because the target gets no skills. Agent filters get both warnings
- An `include` list with an `exclude` pattern made only of `*`, such as `exclude: ["*"]`, is invalid config, because nothing can ever sync: `sync` skips that target and reports the error, `status` and `doctor` show it, and the `target` and `project` commands, the target list TUI and the dashboard refuse to save it. `exclude: ["*"]` without `include` is still allowed
- `include` is applied first, then `exclude`
- `diff`, `status`, `doctor`, and UI drift all use the filtered expected set
- In symlink mode, filters are ignored
- In copy mode, filters work the same way as merge mode
- `sync` removes existing source-linked or managed entries that are now excluded
- Targets that share one folder need the same filters, mode and target naming (filters and naming don't matter when both use `symlink` mode); otherwise each sync undoes the other and `sync` warns (see [`sync` keeps showing the same changes](/docs/troubleshooting/common-errors#sync-keeps-showing-the-same-changes))

See [Configuration](/docs/reference/targets/configuration#include--exclude-target-filters) for full details.

:::tip
These are just one of three filtering layers. See [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) for a complete guide covering `.skillignore`, SKILL.md `targets`, and target filters.
:::

### Filter behavior examples {#filter-behavior-examples}

Assume source contains:
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`
- `team__frontend__ui`

#### `include` only

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*, core-*]
```

After `sync`, codex receives:
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`

Use this when a target should receive only a curated subset.

#### `exclude` only

```yaml
targets:
  claude:
    path: ~/.claude/skills
    exclude: ["codex-*", "*-experimental"]
```

After `sync`, claude receives:
- `core-auth`
- `core-docs`
- `team__frontend__ui`

Use this when a target should get "almost everything" except specific groups.

#### `include` + `exclude`

```yaml
targets:
  cursor:
    path: ~/.cursor/skills
    include: [core-*, codex-*]
    exclude: ["*-experimental"]
```

After `sync`, cursor receives:
- `core-auth`
- `core-docs`
- `codex-agent`

`codex-experimental` is first included, then removed by `exclude`.

#### What gets removed when filters change

When a filter is updated and `sync` runs:
- Links skillshare created for source skills that are now filtered out are pruned
- A live symlink/junction into the source that skillshare never tracked is preserved and counted as local
- Local non-symlink folders already in target are preserved

### Merge Mode (Default)

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/                         ~/.claude/skills/
├── my-skill/        ────────►  ├── my-skill/ → (symlink)
├── another/         ────────►  ├── another/  → (symlink)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

### Copy Mode

```
Source                          Target (cursor)
─────────────────────────────────────────────────────────────
skills/                         ~/.cursor/skills/
├── my-skill/        ────copy►  ├── my-skill/    (real files)
├── another/         ────copy►  ├── another/     (real files)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

Both merge and copy modes write `.skillshare-manifest.json` to track managed skills. In copy mode, checksums enable incremental sync (unchanged skills are skipped); `--force` overwrites all.

When a skill disappears from the source, copy and merge modes keep its target copy if it has local edits or cannot be verified. Use `--force` to remove it.

### Symlink Mode

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/              ────────►  ~/.claude/skills → (symlink to source)
├── my-skill/
├── another/
└── ...
```

### Change Mode

```bash
skillshare target claude --mode merge
skillshare target claude --mode copy
skillshare target claude --mode symlink
skillshare sync  # Apply change
```

### Safety Warning

> **In symlink mode, deleting through target deletes source!**
> ```bash
> rm -rf ~/.claude/skills/my-skill  # ❌ Deletes from SOURCE
> skillshare target remove claude   # ✅ Safe way to unlink
> ```

---

## Backup

Backups are created **automatically** before `sync` and `target remove`.

Location: `~/.local/share/skillshare/backups/<timestamp>/`

A snapshot captures only **local** target content. Merge-mode symlinks are skipped — they point into your source and `sync` recreates them — so snapshots stay small no matter how large your skills are. Retention is applied automatically after each sync. See [What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up) and [Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space).

If a backup fails, a plain `sync` warns and goes on, because it keeps local files. `sync --force` replaces them, so it changes nothing in a target it could not back up, reports that target as failed, and syncs the others.

### Manual Backup

```bash
skillshare backup              # Backup all targets
skillshare backup claude       # Backup specific target
skillshare backup --list       # List all backups
skillshare backup --cleanup    # Remove old snapshots and abandoned incomplete directories
skillshare backup --dry-run    # Preview
```

### Example Output

```
$ skillshare backup --list

Backups
─────────────────────────────────────────
  2026-01-20_15-30-00/
    claude/    5 skills, 2.1 MB
    cursor/    5 skills, 2.1 MB
  2026-01-19_10-00-00/
    claude/    4 skills, 1.8 MB
```

---

## Restore

Restore targets from backup.

```bash
skillshare restore claude --force                             # Latest backup
skillshare restore claude --from 2026-01-19_10-00-00 --force  # Specific backup
skillshare restore claude --dry-run                           # Preview
```

`--force` replaces the whole folder, so files added after the backup are removed. Run the command with `--dry-run` first to check.

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

---

## Agent Sync {#agent-sync}

Agents are synced separately from skills. Use `sync agents` for agent-only sync, or `sync --all` to include skills, agents, extras, MCP, and hooks:

```bash
skillshare sync              # Sync skills only (default)
skillshare sync agents       # Sync agents only
skillshare sync --all        # Sync skills + agents + extras + MCP + hooks
```

After a successful `skillshare sync`, a hint suggests `skillshare sync agents` if agents need to be added or updated. An agent missing from several targets counts once. The hint is omitted with `--quiet`, `--json`, `--dry-run` or an explicit `sync skills`.

Agent sync supports all three modes (merge, copy, symlink), matching the target's configured mode. On Windows without Developer Mode, merge mode copies agent files instead of linking them and prints `! <target>: agents file links need Windows Developer Mode; copying instead`; see [Windows troubleshooting](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead). Only targets with an `agents` path definition receive agent syncs. See [Agents — Supported Targets](/docs/understand/agents#supported-targets) for the full list.

Orphan cleanup, `.agentignore` filtering, and per-target include/exclude filters all work the same way as for skills. In merge mode, orphan cleanup removes only broken links and links that point into the agents source; live links to agent files elsewhere and local files are preserved.

When your own file, or a live link to a file elsewhere, already has an agent's name, sync keeps it in merge and copy mode and prints `! <target>: kept local agents: reviewer.md (sync agents --force replaces them)`. `diff agents` lists it as `Local override`. A folder with that name that holds anything stays even with `--force`: move it out first. A target with an [extension](/docs/understand/agents#extensions) overwrites what has the name of its output.

---

## Sync Plugins

`sync plugins [name]` is an alias for [`plugin sync`](./plugin.md). Plugins are
**excluded from `sync --all`** unless you add `--plugins`, and use native
installation operations instead of skill sync modes.

Plugins are opt-in because plugin sync is a different kind of work. Skills, agents,
extras, MCP and hooks only write files; plugin sync runs each Agent's native
installer, which can use the network, prepare source snapshots, take longer and fail
in more ways. `skillshare sync --all --plugins` runs plugin sync last, after every
other kind, exactly as `sync plugins` with no `--target` does, in global or project
mode and with `--dry-run` and `--json`. It never opens the plugin TUI. `--force` and
`--quiet` do not apply to the plugin step. A plugin failure makes the command exit
non-zero, like a failure in any other kind. The plugin step does not run when any
earlier step failed, extras included. With `--json` the result is added as
`plugins` (`plan`, plus `result` unless `--dry-run`, and `error` on failure). `--plugins`
without `--all` is an error; use `skillshare sync plugins`.

```bash
skillshare sync plugins --dry-run --json
skillshare sync plugins demo --target claude --no-tui
```

`plugin enable` and `plugin disable` save target selection only. The next plugin
sync installs selected bindings and uninstalls deselected ones while keeping their
definitions. Unmanaged plugins are unaffected. Plugin sync accepts `--target`,
`--dry-run`, `--json`, `--no-tui`, `--revision`, and mode flags; `--force` and `--quiet`
do not apply, and `sync plugins` itself takes no `--all` (use `sync --all --plugins`). See [plugin](./plugin.md) for
native client requirements, project scope, and partial-failure recovery.

A plugin sync skips an Agent whose CLI is not installed on this machine, printing
`skipped: <agent> (not installed here)` once per Agent and listing it in
`skippedTargets` with `--json`; naming it with `--target` still fails. A CLI that is
installed but fails still blocks the sync.

## Sync Extras {#sync-extras}

Sync non-skill resources (rules, commands, prompts, etc.) to arbitrary directories. Extras are configured separately from skills and have their own source directories.

```bash
skillshare sync extras            # Sync all configured extras
skillshare sync extras --dry-run  # Preview changes
skillshare sync extras --force    # Overwrite conflicting files
skillshare sync --all             # Sync skills + agents + extras + MCP + hooks
```

| Flag | Short | Description |
|------|-------|-------------|
| `--dry-run` | `-n` | Preview changes without writing |
| `--force` | `-f` | Overwrite conflicting files at target. A replaced file is kept in the [file history](/docs/reference/commands/backup#file-history) |

`--json` returns a non-zero exit status when extras sync has errors. `sync --all` also exits
non-zero when an extras target fails, with or without `--json`. An extra whose source
directory does not exist is skipped with a hint, not created. For single-file extras,
`--dry-run` also reports edits that would be backed up before replacement.

:::info Both modes supported
`sync extras` works in both global and project mode. Use `sync --all` to sync skills, agents, extras, MCP, and hooks together, or `sync extras` to sync extras only. In project mode, extras source is `.skillshare/extras/<name>/`. Global mode also syncs the extras declared inside [`projects:`](/docs/reference/targets/configuration#projects) entries, named `<project>@<extra>`.
:::

### Configuration

Add an `extras` section to your config (`~/.config/skillshare/config.yaml` for global, `.skillshare/config.yaml` for project):

```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: commands
    targets:
      - path: ~/.claude/commands
```

Each extra has:
- **`name`** — directory name under `extras/` in your config directory
- **`targets`** — list of target paths with optional `mode`

Source files live under the `extras/` subdirectory:

```
~/.config/skillshare/
├── config.yaml
├── skills/              ← skill source
└── extras/              ← extras source root
    ├── rules/           ← extras: rules
    │   ├── coding.md
    │   └── testing.md
    └── commands/        ← extras: commands
        └── deploy.md
```

### Sync modes

| Mode | Behavior |
|------|----------|
| `merge` | Per-file symlink from target to source **(default)** |
| `copy` | Per-file copy |
| `symlink` | Entire source directory symlinked to target path |

In merge mode, only broken symlinks and symlinks into the extra's source are pruned — user-created local files and live links to other locations are preserved. `--dry-run` counts those links, and `skillshare diff` and the dashboard's Sync page name them, before a sync removes them.

For an extra that is a folder, in merge and copy mode, a file of your own under a synced name, or a link there that leads somewhere else, is kept too: sync counts it as skipped, and `--force` replaces it. Broken links and links into the extra's source are replaced without `--force`. If the source file is itself a link and yours leads to the same file, merge mode leaves your link and copy mode replaces it with a copy. When two extras in one folder have a file with the same name, the one already there stays and the other is skipped; give one of them another folder to sync both.

On Windows without Developer Mode, merge mode (and a [single-file extra](./extras.md#single-file-extras) in symlink mode) copies files instead, reports the target as `(copy)`, and prints `file links need Windows Developer Mode; copying instead` under it. These copies are updated and pruned like links, and replaced with links once file links work.

Identical local files are reported as `local preserved`; `sync extras` does not suggest `--force` for them. They remain local files, not managed links.

### What happens

```mermaid
flowchart TD
    CMD["skillshare sync extras"]
    WALK["1. Discover files in source"]
    EACH["2. For each target"]
    SYNC["Sync files (symlink/copy)"]
    PRUNE["3. Prune orphans"]
    CMD --> WALK --> EACH --> SYNC --> PRUNE
```

1. Walks the source directory (`~/.config/skillshare/extras/<name>/`)
2. For each target, creates symlinks or copies per configured mode
3. Removes orphan files in the target that no longer exist in source, unless their [source folder is empty](../targets/configuration.md#empty-source-folders)

### Example output

```
$ skillshare sync extras

Extras
✓ rules     ~/.claude/rules  2 files linked
✓ rules     ~/shared/rules  2 files copied
✓ commands  ~/.claude/commands  1 files linked

✓ Synced 2 extras to 3 folders · 0.0s
```

---

## Context Cost {#context-cost}

After syncing, skillshare displays a token cost summary:

```
✓ Synced 47 skills to 4 targets · 0.3s
  Context  ~12.4K tokens always loaded · ~58.2K on demand
```

- **Always-loaded**: frontmatter name + description (loaded every request)
- **On-demand**: skill body (loaded when triggered)

Targets with identical token counts are grouped on one line.

### Budget Warnings

Configure warning thresholds in your config:

```yaml
context_budget:
  warn_always_loaded_tokens: 10000   # default; 0 = disabled
  warn_on_demand_tokens: 100000      # default; 0 = disabled
  warn_mcp_tool_tokens: 30000        # default; 0 = disabled
```

When a threshold is exceeded, one warning per budget lists the targets over it, with targets at the same count on one line, and names the three largest skills across them:

```
! Always-loaded context is over budget (10,000 tokens) on 3 targets
   claude                              ~50,123 tokens
   cursor, windsurf                    ~12,400 tokens
   Largest: my-big-skill ~8,200, another-verbose-skill ~6,400, chatgpt-system-prompt ~5,100
   Not used in 30 days: 96 skills, ~6,104 tokens
   Run `skillshare analyze` for details.
```

The `Not used in 30 days` line appears for Claude Code, Codex, Pi and OMP targets, and for a target they read such as `universal`, once [`skillshare analyze`](/docs/reference/commands/analyze#skill-usage) has counted how often each skill was loaded. `sync` reuses that count and reads no session log itself, so the line is as fresh as the last `analyze` run or Context page visit, and is left out when that was more than 7 days ago.

### Skill Listing Limits {#skill-listing-limits}

Claude Code, Codex, Copilot, Qwen Code and Antigravity show the model the names and descriptions of their skills only up to a limit of their own, and hide the rest without telling you. `sync` compares each of those targets with the limit its Agent applies, in the Agent's own unit: characters for Claude Code, Copilot and Qwen Code, and estimated tokens for the others. A limit given as a share of the context window is compared at the window the Agent's current models have. For Claude Code that is 1M, where 1% is 30,000 characters. A 200K session (an older model, or `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`) gets only 6,000 characters, so Claude Code can hide descriptions there without a warning from `sync`. Codex's 2% is compared as 5,440 tokens, its share of a 272K window, the smallest its current models have. Claude Code's own skills take about 7,000 of its characters, and skillshare counts only the skills it syncs, so Claude Code can already shorten descriptions somewhat below the limit. The copilot target's limit is the one VS Code applies, since VS Code reads the same folder; the warning says so, and that Copilot CLI documents no limit. The universal target writes `~/.agents/skills`, which Codex reads as its own folder, so it is compared with Codex's limit, once when the codex target writes the same folder. Antigravity shares its limit with MCP tools, subagents and workflows, so the comparison adds the MCP tool definitions the last [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens) counted for the target and names its servers no live check has counted yet. Subagents and workflows are not counted. Claude Code and VS Code leave a skill with `disable-model-invocation: true` out of their listings, so such a skill does not count for the claude and copilot targets. Claude Code's per-skill cap of 1,536 characters covers `description` and `when_to_use` together and can be changed with `skillListingMaxDescChars`; skillshare counts `description` alone, at the default cap. A description longer than the Agent's per-skill cap counts only up to the cap:

```
! Skill listing is over the Agent's limit on 1 target
   claude       40,000 characters, limit 30,000 characters (1% of a 1M window)
                lists every skill by name, but shortens or drops descriptions to fit
   Skills from other sources, such as plugins, count toward the same limit.
   Raise it with skills.listing_budget on the global target claude; a global sync writes it to the Agent.
```

This warning comes in addition to `warn_always_loaded_tokens`, which stays the same for every Agent. The limit is the target's [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget) when it applies, else the value already in the Agent's own setting, else the documented default; the warning names the first two. A global target's `listing_budget` applies once `sync` can write it: when the value is invalid, when the key holds a value set outside skillshare, or when two targets, such as codex and universal, set different values for the same key, the Agent keeps its own value and the comparison uses that. When a global target's limit is the value already in the Agent's setting, the warning says to raise it there rather than with `listing_budget`, since `sync` leaves that value in place. A global `sync` writes `listing_budget` to the Agent's own setting where there is one:

```
✓ Set skillListingBudgetFraction in /home/me/.claude/settings.json = 0.02 (claude)
```

`sync` compares after it writes, so the warning uses the value the Agent reads from then on. `--dry-run` prints `Would set`, writes nothing and compares with the value it would leave. A value set or changed outside skillshare is never overwritten: `sync` warns `Skill listing limit not written`, says where to change it, and compares with that value, which the Agent keeps applying. A key that cannot be read or written fails the run, and each write is logged as `sync listing` in the operations log. Before each write, `sync` keeps the value it replaces in `listing/backups/` under the state directory, and a `listing/pending.json` journal until the write is recorded, so the next `sync` finishes one that was interrupted. A second `sync` that starts while one writes these keys stops with an error, and a key changed while `sync` runs is left in place and fails the run, so `sync` can be run again. `--quiet` hides the comparison but not the writes or their warnings. A project sync compares only. The dashboard's Sync writes the same keys and returns them as `listing_settings`; when one fails, its 500 response still carries what the run synced, with `listing_error`.

### MCP Tool Definitions

`skillshare sync mcp` and `skillshare sync --all` also print, after the MCP step (even when no file changed), what each MCP target's tool definitions cost, and warn when a target (or an `mcp.projects` root) passes `warn_mcp_tool_tokens`. The counts come from [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens), so nothing is printed until a live check has counted a server; servers not counted yet are named, never counted as 0:

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K
! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
```

### Quiet Mode

Use `--quiet` or `-q` to suppress token summary and budget warnings:

```bash
skillshare sync --quiet
```

JSON output (`--json`) always includes `context_cost` regardless of `--quiet`. An always-loaded warning there also carries `unused` (`days`, `unused_skills`, `unused_tokens`) when the last `analyze` counted that target's skill usage. `context_cost.skill_listing` lists the targets over their Agent's listing limit (`target`, `agent`, `unit`, `listing`, `limit`, `limit_source` (`default`, `listing_budget` or `agent setting`), `fraction` and `window` for a share of the window, `shared` with `pool_tokens` (the MCP tool definitions `listing` includes) and `pool_uncounted` (MCP servers not counted yet), `reader` and `others` (the program whose limit it is, and how the other programs reading the folder list skills), `overflow`, `setting`, `group`, the analyzed target, when `target` is one of several Agents sharing its folder, `also`, the other targets writing the same folder for the same Agent setting, which the one comparison stands for, and `budget_target`, the global target whose `skills.listing_budget` sets the limit: the target itself, such as an account target with its own `config_dir`, or the Agent's global target for a project target, and unset when the Agent has no setting skillshare writes, when a project target's own `skills.listing_budget` sets the limit, which only changes the comparison, when the target's budget does not apply because `sync` refuses or cannot write it, or when a global target's limit is the value already in the Agent's setting), `context_cost.listing_settings` what `sync` did to the Agents' native keys (`changes` with `targets`, `file`, `key`, `action` (`add`, `update`, `remove`, `unchanged` or `conflict`), `value`, `current` and `message`), and `context_cost.listing_settings_error` why a key could not be read or written.

---

## See Also

- [status](/docs/reference/commands/status) — Show sync state
- [diff](/docs/reference/commands/diff) — Show differences
- [Targets](/docs/reference/targets) — Manage targets
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) — Sync across computers
- [install](/docs/reference/commands/install) — Install skills
- [Configuration](/docs/reference/targets/configuration#extras) — Extras config reference
