---
sidebar_position: 3
description: Reference for skillshare uninstall, which moves skills, groups or tracked repositories from the source to the trash for 7 days.
---

# uninstall

Remove one or more skills or tracked repositories from the source directory. Skills are moved to trash and kept for 7 days before automatic cleanup.

A skill or tracked repository with no folder here is removed as metadata only; see [Skills Without a Folder](#skills-without-a-folder) and [Tracked Repositories](#tracked-repositories).

```bash
skillshare uninstall my-skill              # Remove a single skill
skillshare uninstall ./my-skill            # Remove only the one at the top of the source
skillshare uninstall a b c --force         # Remove multiple skills at once
skillshare uninstall --all                 # Remove all enabled skills
skillshare uninstall --group frontend      # Remove all skills in a group
skillshare uninstall team-repo             # Remove tracked repository (_ prefix optional)
```

With `./name`, a folder `name` at the top of your source wins over the tracked repo `_name`.

## When to Use

- Remove skills you no longer need (they move to trash for 7 days)
- Clean up a tracked repository you've stopped using
- Batch-remove an entire group of skills at once
- Remove **all** enabled skills at once with `--all`

```text
$ skillshare uninstall css-review
  frontend/css-review  ~/.config/skillshare/skills/frontend/css-review · 1 file
✓ Uninstall frontend/css-review → trash, kept 7 days

Next
  skillshare sync --global                      remove it from claude, cursor
  skillshare trash restore frontend/css-review  undo
```

## What Happens

```mermaid
flowchart TD
    TITLE["skillshare uninstall"]
    S1["1. Resolve targets"]
    S2["2. Pre-flight checks"]
    S3["3. Confirm and move to trash"]
    TITLE --> S1 --> S2 --> S3
```

Folders inside the source that this leaves empty are removed too. The source folder itself always stays.

When this removes the last skill that uses a [CLI's install command](./install.md#cli-skills), the approval of that command on this computer goes too. If you restore the skill, `update` asks before it runs the command again.

## Options

| Flag | Description |
|------|-------------|
| `--all` | Remove **all** enabled skills from source (requires confirmation) |
| `--group, -G <name>` | Remove all skills in a group (prefix match, repeatable) |
| `--force, -f` | Skip confirmation and ignore uncommitted changes |
| `--dry-run, -n` | Preview without making changes |
| `--project, -p` | Use project-level config in current directory |
| `--global, -g` | Use global config (`~/.config/skillshare`) |
| `--json` | Output JSON and skip confirmation; dirty tracked repositories still require `--force` |
| `--help, -h` | Show help |

## JSON Output

```bash
skillshare uninstall my-skill another-skill --json
```

```json
{
  "removed": ["my-skill", "another-skill"],
  "failed": [],
  "skipped": 0,
  "dry_run": false,
  "duration": "0.089s"
}
```

The optional `record_only` array is the subset of `removed` names whose records were removed without a checkout, skill folder or agent file. These names have no trash entry or trash undo; other successfully removed names move to trash. With `dry_run: true`, both arrays describe planned actions, and nothing has been removed. `record_only` is omitted when the subset is empty. CLI uninstall log entries also use the optional `record_only` subset; JSON previews add `dry_run: true` to the log.

Combine with `--dry-run` to preview:

```bash
skillshare uninstall --all --json --dry-run
```

Unresolved inputs are included in `failed` with their reasons, including dry runs and requests where no input resolves.

When every skill fails to uninstall, the command exits non-zero and the `error` field names each skill with its reason; when only some fail, they are listed in `failed` with their reasons and the command exits 0. `uninstall agents --json` exits non-zero when any agent fails, lists the failed names in `failed`, and gives each reason in `error`. JSON output works in project mode (`-p`) too.

## Multiple Skills

Remove several skills in one command:

```bash
skillshare uninstall alpha beta gamma --force
```

When some skills are not found, the command **skips them with a warning** and continues removing the rest. It only fails if **all** specified skills are invalid.

### Glob Patterns

Skill names support glob patterns (`*`, `?`, `[...]`) for batch removal:

```bash
skillshare uninstall "core-*"              # Remove all skills matching core-*
skillshare uninstall "test-?" --force      # Single-character wildcard
skillshare uninstall "core-*" "util-*"     # Multiple patterns
```

Glob matching is case-insensitive: `"Core-*"` matches `core-auth`, `CORE-DB`, etc.

An exact name wins over a pattern. With skills named `b[2]` and `b2`, `uninstall "b[2]"` removes only `b[2]`.

:::note Top-level matching only
Glob patterns match against **top-level directory names** in the source folder. Nested skills (e.g. `frontend/react-hooks`) are not matched by `"react-*"` — use `--group frontend` to target skills within a subdirectory.
:::

`--group` refuses a [followed source link](../targets/configuration.md#follow_source_links) such as `_dev-skills`, because it would move every skill out of the real checkout. Use `skillshare unlink _dev-skills` to remove the link entry, or name the skills (`skillshare uninstall _dev-skills/foo`) to trash them from the checkout.

If the linked folder itself contains `SKILL.md`, uninstall refuses that root skill: moving it would remove the link and hide all nested skills. Use [`unlink`](./unlink.md) to remove only the link; the checkout stays untouched. When several names, a glob, `--group`, or `--all` select other skills too, the linked root skill is skipped with a warning (and listed under `failed` with `--json`) and the rest are uninstalled.

## Remove All

Use `--all` to remove every enabled skill from the source directory at once:

```bash
skillshare uninstall --all                 # Interactive confirmation
skillshare uninstall --all --force         # Skip confirmation
skillshare uninstall --all -n              # Preview what would be removed
```

`--all` keeps skills disabled in the source's own `.skillignore` or `.skillignore.local`, any skill with one nested inside it, and the whole of any tracked repository or followed source link that contains one. A skill hidden only by a tracked repository's own `.skillignore` is removed with the repository when another skill there is enabled. To remove a kept tracked repository, name the repository, not a skill inside it.

`--all` cannot be combined with skill names or `--group`.

:::tip Shell glob protection
Running `skillshare uninstall *` without quotes causes your shell to expand `*` into file names in the current directory. skillshare detects this and suggests using `--all` instead. Always quote the wildcard (`"*"`) or use `--all`.
:::

## Group Removal

When you uninstall a directory that contains sub-skills, skillshare automatically detects it as a **group** and shows its path and the number of skills it holds before asking for confirmation:

```
  feature-radar  ~/.config/skillshare/skills/feature-radar · group, 5 skills
? Uninstall group feature-radar? moved to trash for 7 days   Yes   No
```

The `--group` flag removes all skills under a directory using **prefix matching**:

```bash
# Remove all skills under frontend/
skillshare uninstall --group frontend

# Also removes nested skills: frontend/react/hooks, frontend/vue/composables
skillshare uninstall --group frontend --force

# Preview what would be removed
skillshare uninstall --group frontend --dry-run
```

A folder installed as one unit, such as a local folder of several skills (`skillshare install ./pack --into team`), counts as one item unless it contains a tracked repo. `--group team` lists and removes `team/pack` with everything in it, and `skillshare trash restore team/pack` brings it all back.

When group removal is applied (including auto-detected directory groups), each removed member also loses its install record in `.metadata.json` and, in project mode, its entry in the `skills:` list of `.skillshare/config.yaml`.

You can combine positional names with `--group`, and even use `-G` multiple times:

```bash
# Mix names and groups
skillshare uninstall standalone-skill -G frontend -G backend --force

# Duplicates are automatically deduplicated
skillshare uninstall frontend/hooks -G frontend --force  # hooks removed once
skillshare uninstall frontend frontend/hooks --force  # frontend removed once, hooks with it
```

## Plugin Bundle Skills

A skill that an unpacked plugin bundle owns cannot be uninstalled while the bundle is still listed under `bundles:`, because the next `skillshare plugin update` would install it again. `--force` does not override this. The command fails with:

```text
skill "alpha" comes from unpacked plugin bundle "own-probe" and cannot be uninstalled; deselect it from the bundle with: skillshare plugin unpack <source> --name own-probe --skills <the skills to keep>
```

In the dashboard, Uninstall is hidden for these skills; choose "Choose skills and MCP servers…" from the plugin's menu on the Plugins page instead. The API refuses with the code `bundle_skill`.

When several names, a glob, `--group` or `--all` are given, the bundle's skills are skipped with a warning (and listed under `failed` with `--json`) and the rest are uninstalled. A skill whose bundle was removed with `plugin remove` is an ordinary skill and can be uninstalled.

## Skills Without a Folder {#skills-without-a-folder}

A skill can be recorded but have no folder, for example when `skillshare install` could not reach its source. `skillshare uninstall <name>` with the full recorded path, such as `frontend/hooks`, removes only the record and its audit acceptances. No skill files are deleted and nothing goes to trash, so `trash restore` cannot undo it. A skill recorded below that path, such as `frontend/hooks/extra`, stays. Globs, `--all`, and `--group` do not select these records.

In project mode, the same command removes the entry from `.skillshare/config.yaml` and its pin from `.skillshare/skills.lock.json`, also when the skill or tracked repo was never installed on this machine. Both files are shared, so your teammates stop getting it too.

If you moved the skill to another folder by hand and did not edit it, `uninstall` finds the moved folder by the old name and moves it to trash together with its record. If you edited it, only the record goes and the folder stays.

## Tracked Repositories

For existing checkouts (including links to Git checkouts):

- Checks for uncommitted changes (use `--force` to override), also when you select a folder above the repo or use `--all`. The whole folder then stays
- Fails with `failed to check git status` when skillshare cannot read the repo's git status; other items in the batch are still removed, and `--force` skips the check
- Automatically removes the entry from `.gitignore`
- The `_` prefix is optional when uninstalling
- A repo installed with `--into` is named by its path, such as `devops/_team-skills`
- For `--into` repos, the final `_` is optional too: `devops/team-skills` resolves to `devops/_team-skills`. An existing skill or folder at the typed path takes precedence; use the explicit `_` path to remove the repo. Ambiguous short names fail and require the full path.
- A skill or folder inside a tracked repo cannot be removed on its own, even with `--force`; the command fails with `inside a tracked repo; uninstall the repo instead`. Skills below a followed source link can still be removed one at a time

```bash
skillshare uninstall _team-skills        # With prefix
skillshare uninstall team-skills         # Without prefix (auto-detected)
skillshare uninstall _team-skills --force # Force remove with uncommitted changes
skillshare uninstall devops/_team-skills # Repo installed with --into devops
skillshare uninstall devops/team-skills  # Same repo, unless this path already exists
```

- In global mode, an explicitly named tracked declaration with no checkout here (absent, a plain folder, or a link to a non-checkout) can be removed without contacting its source, even if the source is unreachable. Only its record and audit acceptances are removed: the occupant and `.gitignore` stay untouched, no Git check runs, and nothing goes to trash. `trash restore` cannot undo this removal. Use the canonical `_` name or full recorded path, such as `skillshare uninstall devops/_team-skills -g`; shorthand can select an existing skill or folder. Globs, `--all`, and `--group` do not select declarations without checkouts. For project mode, see [Skills Without a Folder](#skills-without-a-folder).

Deleting a checkout by hand leaves its global declaration. To restore missing checkouts instead of dropping their declarations, run `skillshare install -g` with reachable sources. Each destination must be free or hold [the repo's files without `.git`](/docs/understand/tracked-repositories#files-without-git). If a later `install` or reconcile walks a followed link to a non-checkout at a declared path, it normalizes the entry to an ordinary record (`Tracked=false`); ordinary uninstall then moves the occupant to trash. Plain folders, absent paths and unfollowed or unavailable links are not normalized this way.

An agent or tracked agent repo whose files you deleted by hand also keeps its record, and `install -g` would bring it back. `skillshare uninstall agents <name>`, `--group` and `--all` remove such a record too; nothing goes to trash. Another agent that only shares the name stays. `--all` leaves the records of agents that `.agentignore` disables.

## Examples

```bash
# Remove a single skill
skillshare uninstall my-skill

# Remove multiple skills
skillshare uninstall skill-a skill-b skill-c --force

# Remove all enabled skills
skillshare uninstall --all
skillshare uninstall --all --force
skillshare uninstall --all -n              # Preview

# Remove by group
skillshare uninstall --group frontend --force

# Preview removal
skillshare uninstall my-skill --dry-run
skillshare uninstall --group frontend -n

# Remove tracked repository
skillshare uninstall team-repo

# Mix names and groups
skillshare uninstall my-skill -G frontend --force
```

## Safety

Uninstalled skills are **moved to trash**, not permanently deleted:

- **Location:** `~/.local/share/skillshare/trash/` (global) or `.skillshare/trash/` (project)
- **Retention:** 7 days, then automatically cleaned up
- **Reinstall hint:** If the skill was installed from a remote source, the reinstall command is shown
- **Restore:** Use `skillshare trash restore <name>` to recover from trash

Single skill (verbose):

```
  my-skill  ~/.config/skillshare/skills/my-skill · 2 files
✓ Uninstall my-skill → trash, kept 7 days

Next
  skillshare sync --global                          remove it from claude, cursor
  skillshare trash restore my-skill                 undo
  skillshare install github.com/user/repo/my-skill  reinstall it later
```

Multiple skills (batch):

```
Failed
✗ bad-skill  failed to move to trash: ...

Removed
✓ pdf       skill
✓ tdd       skill
✓ security  group, 2 skills

! Uninstalled 3, 1 failed · 0.1s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

Large batches use a condensed format:

```
Failed
✗ bad-a     failed to move to trash: permission denied
✗ bad-b     failed to move to trash: permission denied

Removed
✓ 920 uninstalled

! Uninstalled 920, 2 failed · 1.2s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

To restore an accidentally uninstalled skill:

```bash
skillshare trash list                  # See what's in trash
skillshare trash restore my-skill      # Restore to source
skillshare sync                        # Sync back to targets
```

## After Uninstalling

Run `skillshare sync` to remove the skill from all targets:

```bash
skillshare uninstall old-skill
skillshare sync  # Remove from Claude, Pi, etc.
```

## Project Mode

Uninstall skills or tracked repos from the project's `.skillshare/skills/`:

```bash
skillshare uninstall my-skill -p                  # Remove a skill
skillshare uninstall a b c -p -f                  # Remove multiple skills
skillshare uninstall --all -p -f                   # Remove all enabled project skills
skillshare uninstall --group frontend -p -f        # Remove a group
skillshare uninstall team-skills -p                # Tracked repo (_ prefix optional)
```

In project mode, uninstall:
- Moves the skill directory to `.skillshare/trash/` (kept 7 days)
- Removes the skill's entry from `.skillshare/config.yaml` `skills:` list (for remote skills)
- Removes the entry from `.skillshare/.gitignore` (for remote/tracked skills)
- Removes the skill's pin from `.skillshare/skills.lock.json` (for a group, every pin under it)
- For tracked repos: checks for uncommitted changes, and fails when the git status cannot be read (use `--force` to override both)
- The `_` prefix is optional — auto-detected
- Repos installed with `--into` work as in global mode: `devops/team-skills -p` resolves to `devops/_team-skills`, and a skill or folder inside a tracked repo cannot be removed on its own

```bash
skillshare uninstall pdf -p
skillshare sync
git add .skillshare/ && git commit -m "Remove pdf skill"
```

## Agent Support

Use `uninstall agents` to uninstall agents instead of skills:

```bash
skillshare uninstall agents tutor              # Remove an agent
skillshare uninstall agents tutor reviewer -f  # Remove multiple agents
skillshare uninstall agents _team-agents       # Remove a tracked agent repo
skillshare uninstall agents --all              # Remove all agents
```

Agent uninstall follows the same trash-and-retain behavior as skills (moved to trash, kept 7 days). `--all` leaves agents disabled by `.agentignore` in place; name one or use `--group` to remove it. A name that is an agent's path (`archive/reviewer`) or flat name selects that agent, even a disabled one, and the path wins if both match; a plain agent name shared by several agents selects an enabled one first. See [Agents](/docs/understand/agents) for background.

In a project, this also removes the agent from `agents:` in `config.yaml` and from `agents.lock.json`, even when its files are not on your machine. Commit both so that teammates stop getting it.

A [tracked agent repo](/docs/understand/tracked-repositories) is removed as a whole, so name the repo (`_team-agents`; the `_` is optional). An agent inside one cannot be removed on its own, and neither can a subfolder with `--group`. As for skills, a repo with uncommitted changes needs `--force`; `--json` alone does not override that check. `--all` removes every tracked repo with at least one enabled agent, along with the disabled agents in it. A repo with no enabled agent stays.

## See Also

- [install](/docs/reference/commands/install) — Install skills
- [list](/docs/reference/commands/list) — List installed skills
- [trash](/docs/reference/commands/trash) — Manage trashed skills
- [Project Skills](/docs/understand/project-skills) — Project mode concepts
- [Agents](/docs/understand/agents) — Agent concepts
