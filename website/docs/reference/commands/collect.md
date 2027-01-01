---
sidebar_position: 1
description: Reference for skillshare collect, which copies local skills or agents from one or all targets back into the source, with dry-run, JSON output and conflict handling.
---

# collect

Collect local skills or agents from targets back to source.

```bash
skillshare collect claude           # From specific target
skillshare collect --all            # From all targets
skillshare collect claude --dry-run # Preview
skillshare collect agents claude    # Collect agents instead of skills
```

## When to Use

Use `collect` when you've created or edited resources directly in a target directory and want to pull them back into the source of truth:

1. Add them to your source for sharing
2. Sync them to other AI CLIs
3. Back them up with git

Examples:

- Skills: `~/.claude/skills/my-skill/`
- Agents: `~/.claude/agents/tutor.md`

A skill folder must contain a `SKILL.md`; other folders in a target (such as scratch directories) are not collected. A link to a skill outside the source that skillshare did not make, such as one another tool installed, stays with that tool and is not collected either. `diff` and the dashboard list it as **From another tool**. After you switch a target from copy to merge mode, an unedited copy that skillshare made is not collected, even before the next `sync` or when its skill is no longer in the source. A copy whose `name:` was rewritten for `target_naming: prefixed` counts as edited: syncing first removes it and any edits, unless a source skill syncs under its name or a source link is unavailable. A skill folder whose name is [disabled](/docs/reference/commands/enable) in the source root's `.skillignore` or `.skillignore.local` is not collected, even with `--force`. With `standard` or `prefixed` [target naming](/docs/understand/sync-modes#target-naming), a nested skill disabled by its path, such as `frontend/foo`, is not recognized from the target folder's name, so a local `foo` is still collected, as a separate skill. An agent disabled in the agents source's `.agentignore` or `.agentignore.local` is not collected either.

Collect searches subfolders until it finds a skill. It copies `mlops/axolotl` into the source as `mlops__axolotl`. If two paths in one target produce the same name, the scan fails for that target. Rename one of the folders and try again.

## What Happens

```mermaid
flowchart TD
    CMD["skillshare collect claude"]
    FIND["1. Find local items in target"]
    CONFIRM["2. Confirm collection"]
    COPY["3. Copy to source"]
    CMD --> FIND --> CONFIRM --> COPY
```

:::tip
`.git/` directories are automatically excluded during collection. If you've git-cloned a skill repo directly into a target directory, only the skill content is copied — repository metadata stays behind.
:::

## Options

| Flag | Description |
|------|-------------|
| `--all, -a` | Collect from all targets |
| `--force, -f` | Overwrite existing items in source and skip confirmation |
| `--dry-run, -n` | Preview without making changes |
| `--json` | Output JSON and skip confirmation; existing items in source still require `--force` to overwrite |

## JSON Output

```bash
skillshare collect claude --json
```

```json
{
  "pulled": ["new-skill", "another-skill"],
  "skipped": [],
  "failed": {},
  "dry_run": false,
  "duration": "0.123s"
}
```

A target that cannot be read, such as a file where its skills folder should be, is listed by name in `scan_errors`; the field is left out when every target was read. The other targets are still collected.

Combine with `--dry-run` to preview without changes:

```bash
skillshare collect claude --json --dry-run
skillshare collect -p --json
skillshare collect -p agents --json
```

## Example Output

```bash
$ skillshare collect claude
Local skills in targets
  another-skill  claude · ~/.claude/skills/another-skill
  new-skill      claude · ~/.claude/skills/new-skill
? Collect these skills to source? [y/N] y

✓ another-skill  copied to source
✓ new-skill      copied to source

✓ Collected 2 skills · 0.1s

Next
  skillshare sync    link them into every target
  skillshare commit  save them in git
```

## When Something Fails

`collect` exits with status 1 when a target could not be read or an item failed to copy, with or without `--json`. Items that were skipped do not count as failures.

A failed copy leaves the source as it was: nothing is added for a new item, and `--force` keeps the existing one. Fix the cause and run `collect` again.

## Handling Conflicts {#handling-conflicts}

If an item already exists in source, collection skips it by default:

```bash
$ skillshare collect claude
Local skills in targets
  my-skill  claude · ~/.claude/skills/my-skill
? Collect these skills to source? [y/N] y

! my-skill  already exists in source · use --force to overwrite

! Collected 0 skills, 1 skipped · 0.0s

# To overwrite:
$ skillshare collect claude --force

$ skillshare collect agents claude
Local agents in targets
  tutor.md  claude · ~/.claude/agents/tutor.md
? Collect these agents to source? [y/N] y

! tutor.md  already exists in source · use --force to overwrite

! Collected 0 agents, 1 skipped · 0.0s
```

Even with `--force`, `collect` skips a skill if its source folder is a group (skills in a folder with no `SKILL.md` of its own), or a skill with nested skills that the target's copy lacks, because replacing the folder could delete them. To collect it anyway, rename its folder in the target, and the `name:` in its `SKILL.md` to match.

If several targets hold an item with the same name, `collect --all` takes the one from the first target in name order and skips the others, with or without `--force`.

To take another target's version, collect from that target: `skillshare collect cursor` (agents: `skillshare collect agents cursor`). Add `--force` if the source already has the name.

## Workflow

Typical workflow after creating a skill in a target:

```bash
# 1. Create skill in Claude
# (edit ~/.claude/skills/my-new-skill/SKILL.md)

# 2. Collect to source
skillshare collect claude

# 3. Sync to all other targets
skillshare sync

# 4. Commit to git (optional)
skillshare push -m "Add my-new-skill"
```

For agents, use the agent-specific collect/sync pair:

```bash
skillshare collect agents claude
skillshare sync agents
```

## See Also

- [sync](/docs/reference/commands/sync) — Sync from source to targets
- [diff](/docs/reference/commands/diff) — See local-only skills
- [push](/docs/reference/commands/push) — Push to git remote
