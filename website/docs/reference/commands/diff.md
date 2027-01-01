---
sidebar_position: 2
description: Reference for skillshare diff, which shows differences between the source and skill or agent targets in a TUI, with file-level stat and patch views and JSON output.
---

# diff

Show differences between source and targets.

```bash
skillshare diff              # All targets (interactive TUI)
skillshare diff claude       # Specific target
skillshare diff agents       # Agent targets only
skillshare diff --stat       # File-level changes
skillshare diff --patch      # Full unified diff
```

```text
skillshare diff --no-tui

claude, claude-work, gemini, opencode, universal
  New       remotion-captions

cursor
  Local only  cursor-shortcuts
  New         remotion-captions

Extras
✓ commands  ~/.claude/commands · in sync
✓ rules     ~/.claude/rules · in sync
✓ rules     ~/shared/rules · in sync
✓ team      ~/.codex · in sync
✓ team      ~/.claude · in sync
✓ team      ~/.gemini · in sync
✓ team      ~/notes · in sync

! 6 targets: 6 to sync

Next
  skillshare sync     apply the changes
  skillshare collect  copy local-only skills into source
```

Ambiguous agent variants appear as `(skill selection)` skip rows with a diagnostic. Use `include`/`exclude` or a source-local target override to select the desired variant. These rows explain skipped selection; they are not changes that sync can apply.

An `(empty source folder)` skip row names a source folder with nothing in it and how many of its skills, agents or extras files `sync` keeps in the target, for example because the folder's drive is not connected. See [Empty source folders](../targets/configuration.md#empty-source-folders). An `(unreadable source folder)` row does the same for a folder that cannot be read, for example because of its permissions. A `(missing source folder)` row names the folder that extras copies came from when it no longer exists, for example after the project moved: `sync extras --force` removes them.

An `(agent extension)` skip row means the target's agents [extension](./extras.md#extension-transforms) cannot be loaded, for example because its folder was deleted. `sync` fails for these agents until it can, so no changes are listed for them. Agents that an extension converts are listed by the name of the converted file. With `--json`, `source` holds the original file name for converted agents, or the source-relative path for nested skills when it differs from the target name.

## Interactive TUI

On a TTY, `diff` opens an interactive view: targets on the left, and what differs for the selected target on the right, down to file-level diffs. The keys are listed at the bottom of the screen. Use `--no-tui`, or pipe the output, for plain text.

## When to Use

- See exactly what's different between source and a target before syncing
- Find skills that exist only in a target (local-only, not yet collected)
- Identify local copies that could be replaced by symlinks
- Inspect file-level changes with `--stat` or full text diff with `--patch`

## Example Output

```
claude
  Local override  local-copy
  Local only      my-local-skill
  New             another-skill, missing-skill

✓ cursor    in sync

! 2 targets: 1 to sync, 1 in sync

Next
  skillshare sync          apply the changes
  skillshare sync --force  also replace local copies
  skillshare collect       copy local-only skills into source
```

Suggested commands keep an explicit `-g` or `-p`. For example, inside a project, follow `skillshare diff -g` with `skillshare sync --force -g` only if you intend to replace local copies in global targets. Omitting `-g` would sync the project instead.

### Grouped Multi-Target Output

When multiple targets have identical diff results, they are grouped into a single block to reduce noise:

```
agents, claude
  New       skill-1, skill-2

cursor
  New       skill-1

✓ codex, copilot  in sync
```

Targets with different results (e.g. due to `include`/`exclude` filters) are still shown separately.

## Labels

| Label | Meaning | Action |
|-------|---------|--------|
| New | In source, missing in target | `sync` will add it |
| Restore | Was in target, deleted | `sync` will restore it |
| Modified | Content or target naming changed (copy mode), or an unedited copy-mode copy that merge sync replaces with a link | `sync` will update it |
| Executable bit changed | Same content, but a file became executable in the source or stopped being so (copy mode). Not listed for a skill that holds symlinks or a target whose manifest is tracked in Git | `sync` will update it |
| Renamed | Managed entry still under the name an earlier `target_naming` gave it | `sync` will rename it |
| Local only, skill kept under old name | A local folder holds the name the current `target_naming` gives a skill, so the skill stays under its old managed entry, shown as `name (stays at old-name)` | Rename or remove the folder, then `sync` |
| Local override | Local copy instead of symlink (including a copy-mode copy you edited) | `sync --force` to replace |
| Orphan | In manifest but not in source. A link of your own that replaced the entry is not one. Not listed while a followed source link is unavailable, since sync then prunes nothing | `sync` will prune it. In copy mode, it first waits until every skill left out for [a link that cannot be followed](/docs/understand/sync-modes#how-updates-work) is fixed |
| Local only | A skill folder (with `SKILL.md`) only in the target, not in source | `collect` to import |
| From another tool | A link to a skill outside the source that skillshare did not make, such as one another tool installed | None: sync and `collect` leave it alone |

In copy mode, if you removed execute permission from a target script, a timestamp change or upgrade alone will not grant it again. Resolve any conflicting permission edits before syncing. If a source link is broken, the preview marks the affected skill and any copies kept from pruning as skipped.

## File-Level Details

### `--stat`

Shows which files differ within each skill:

```bash
skillshare diff --stat
```

```
claude
  Modified  my-skill
            + new-file.md (120 bytes)
            ~ SKILL.md (840 → 912 bytes)
            - old-file.md (64 bytes)
```

### `--patch`

Shows full unified text diff for modified files:

```bash
skillshare diff --patch
```

```
claude
  Modified  my-skill
            ~ SKILL.md (840 → 912 bytes)
            --- SKILL.md
            - old line
            + new line
```

Both `--stat` and `--patch` imply `--no-tui` (plain text output).

For a copy-mode target, file-level details leave out the files sync does not copy: those matching [`ignore`](/docs/reference/targets/configuration#ignore) or its default patterns.

## What Diff Shows

### Merge Mode Targets

For targets using merge mode (default):
- Lists skills in source not yet symlinked to target
- Shows skills that exist as local copies instead of symlinks
- Identifies local-only skills in target (not in source — preserved by sync)
- Lists links to other tools' skills, which sync and `collect` leave alone
- Shows links to skills no longer in source (will be pruned on sync)

### Copy Mode Targets

For targets using copy mode:
- Lists skills in source not yet managed (missing from manifest)
- Shows content changes via checksum comparison
- Shows orphan managed copies no longer in source (will be pruned on sync)
- Identifies local-only skills (not in source and not managed)
- Lists links to other tools' skills, which sync and `collect` leave alone

### Symlink Mode Targets

For targets using symlink mode:
- Simply checks if symlink points to correct source
- Shows "in sync" or warns about wrong symlink
- Reports a pending change while the target is still a real folder. The next sync moves your own files in it into the source, then replaces the folder with the link. If a file would be lost, sync stops, and `diff` says so

A merge or copy target whose folder is still a link to the source lists every selected skill as new, because the next sync replaces the link with a real folder and fills it. A folder that is another tool's link (a dotfiles manager) is compared as the directory it leads to; if that link leads nowhere, `diff` reports it instead of listing every skill.

## Use Cases

### Before Sync

Check what will change:

```bash
skillshare diff
# See what sync will do, then:
skillshare sync
```

### Finding Local Skills

Discover skills you created directly in a target:

```bash
skillshare diff claude
# Shows: Local only  my-local-skill

skillshare collect claude  # Import to source
```

### Inspecting Changes

See exactly what changed in a skill before syncing:

```bash
skillshare diff --patch claude   # Full text diff
skillshare diff --stat claude    # File-level summary
```

### Troubleshooting

When sync status shows issues:

```bash
skillshare status          # Shows "needs sync"
skillshare diff claude     # See exactly what's different
skillshare sync            # Fix it
```

## Agent Diff {#agent-diff}

Use the `agents` keyword to diff only agent targets:

```bash
skillshare diff agents             # All agent-capable targets
skillshare diff agents claude      # Specific target
skillshare diff agents --json      # JSON output
```

Agent diff shows missing agents (need sync), orphan links and agent copies that sync will prune, and local-only agent files. Only targets with an `agents` path configuration are included. See [Agents — Supported Targets](/docs/understand/agents#supported-targets) for the full list.

---

## Options

| Flag | Description |
|------|-------------|
| `--project, -p` | Use project mode |
| `--global, -g` | Use global mode |
| `--stat` | Show file-level changes (implies `--no-tui`) |
| `--patch` | Show full unified diff (implies `--no-tui`) |
| `--no-tui` | Plain text output (skip interactive TUI) |
| `--json` | Output as JSON (implies `--no-tui`) |

## JSON Output

```bash
skillshare diff --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "mode": "merge",
      "synced": false,
      "items": [
        {"action": "add", "name": "missing-skill", "kind": "skill", "reason": "source only", "is_sync": true},
        {"action": "modify", "name": "local-copy", "kind": "skill", "reason": "local copy (sync --force to replace)", "is_sync": true},
        {"action": "remove", "name": "my-own-skill", "kind": "skill", "reason": "local only", "is_sync": false},
        {"action": "kept", "name": "prototype", "kind": "skill", "reason": "local folder; the skill stays at _emil-design__skills__prototype", "is_sync": false}
      ],
      "include": [],
      "exclude": []
    }
  ],
  "duration": "0.045s"
}
```

`synced` is `true` when `sync` has nothing to do for the target. Items with `"is_sync": false`, such as folders that exist only in the target, are still listed but do not make it `false`. The text output likewise counts a target with only local-only folders as in sync.

`action` is `add`, `modify`, `remove`, or `kept`. `kept` means a local folder holds the name the current `target_naming` gives the skill, so the skill stays under its old name and sync leaves the folder alone.

## See Also

- [sync](/docs/reference/commands/sync) — Sync to targets
- [collect](/docs/reference/commands/collect) — Import local skills
- [status](/docs/reference/commands/status) — Quick overview
