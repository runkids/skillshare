---
sidebar_position: 3
description: Reference for skillshare check, which reports available updates for tracked repositories and installed skills without applying them, with exit status, JSON output and local edit diffs.
---

# check

Check for available updates to tracked repositories and installed skills without applying changes.

```bash
skillshare check                      # Check all repos and skills
skillshare check my-skill             # Check a single skill
skillshare check ./my-skill           # Check only the one at the top of the source
skillshare check a b c                # Check multiple skills
skillshare check --group frontend     # Check all skills in frontend/
skillshare check x -G backend         # Mix names and groups
skillshare check --json               # Machine-readable output
skillshare check my-skill --diff      # Show what you changed in a skill since install
```

## When to Use

### Before Updating

Preview what would change before running `update`:

```bash
skillshare check         # See what has updates
skillshare update --all  # Apply updates
skillshare sync          # Distribute changes
```

### CI/CD Pipeline

Check for stale skills in CI:

```bash
result=$(skillshare check --json)
# Parse JSON to detect outdated skills
```

## Exit Status

`check` exits with code `1` if any checked item has status `error` (for example, an unreachable remote or a missing local source). Available updates, stale items, and local modifications alone do not cause failure. With `--json`, stdout still contains the complete results; inspect each item's `status` and `message` for details. When the names or groups you pass match nothing to check, `check` exits with code `1`; with `--json` it prints `{"error": "..."}` in place of the results. With `--json`, a name that is skipped while others are checked is listed in a `warnings` array in the result. Any other failure with `--json`, such as an invalid flag combination or a missing config, is reported as the same `error` object. In project mode, checking skills also exits with code `1`, before checking anything, when `.skillshare/skills.lock.json` cannot be read.

Pass `--exit-code` to also exit with code `1` when every item could be checked but something is not up to date: an available update, a stale or locally modified skill, or a tracked repository that is behind, has uncommitted changes, or is missing. Only items whose status is `local` (nothing to compare) are left out; a skill installed from a local path whose source has changed is an available update and does count. The same applies to `check agents` and `check --all`, where an agent whose file changed since install also counts. It works with `--json` and cannot be combined with `--diff`.

## What It Does

`check` inspects your source directory and reports update status for:

1. **Tracked repositories** — Fetches from origin, shows how many commits you're behind. A repository checked out on another branch than the one it records reports `"status": "error"` with a message such as `checked out feature, tracking main`, because [`update`](./update.md#handling-conflicts) skips it. A [linked checkout](./link.md) instead reports `"status": "local"` when it is off its recorded branch, or when it is clean and origin has no branch with the same name. Its message then says why, such as `not checked: checked out feature, tracking main`, and this is not a failure
2. **Installed skills (with metadata)** — Compares installed version against the remote HEAD. When they differ, a skill installed from a repository subfolder is still up to date if that subfolder did not change
3. **Stale skills** — Detects skills whose subdirectory, or the `SKILL.md` in it, was deleted from the upstream repository
4. **Locally modified skills** — Compares the files of a skill installed from a repository with the files recorded at install time, and reports `"status": "modified"` when you edited, added, or deleted any of them
5. **Local-path installs** — Compares the files at the path you installed from with the files recorded at install time (see [Local-Path Installs](#local-path-installs))
6. **Local skills** — Marks skills without install metadata as "local source" (nothing to compare)
7. **Skill-level `targets` validation** — Warns about unknown target names in SKILL.md `targets` frontmatter fields
8. **New skills upstream** — Lists skills added to a source repository since you last installed or updated from it (see [New Skills Upstream](#new-skills-upstream))
9. **HTTPS archive skills** — Downloads each recorded URL once and compares the files each skill was installed with to its member's files now, so a repacked archive or a change to another member is not reported; a member missing from the archive is an error; `check <name> --diff` lists the changed files without line diffs. A skill installed from a URL with a query has no recorded URL and is not checked
10. **Skills that come with a CLI** — Not checked, because only [`update`](./update.md#cli-skills) runs the command; the row shows which command that is

Unlike `update`, `check` never modifies any files.

## Local-Path Installs {#local-path-installs}

For an individual skill installed from a local path (including `-s`), `check` reports **modified** if the installed copy differs from its recorded hashes. Use `check <name> --diff` to list changed files. Updates skip it even with `--merge` because there is no recorded commit. Save your edits elsewhere before using `update <name> --force` to replace the copy.

A skill installed from a directory on disk (`skillshare install /path/to/skill`) records that path and the hash of every file it copied. `check` re-hashes the files at that path and reports:

- **up to date** — the files match what was installed
- **update available** — a file was changed, added, or removed at the source path
- **error** — the source path no longer exists (`local source not found: <path>`)

This is useful for skills that another application ships and updates, such as a skill inside an app bundle:

```bash
skillshare install /Applications/Surge.app/Contents/Resources/Skills/surge

# After the app updates:
skillshare check surge     # → Update available
skillshare update surge    # Re-copies from the path and runs the security audit
skillshare sync
```

Skills installed before file hashes were recorded keep the "local source" status until they are updated or reinstalled. In project mode, a relative path (such as `./vendor/my-skill`) is resolved against the project root.

When the dashboard or `install -s` picks the root of a directory that also contains child skills, it copies only that root's `SKILL.md`. `check` then compares only `SKILL.md`, and `update` re-copies only `SKILL.md`.

Skills and agents picked from a local folder (`skillshare install ./pack -s pdf -a tutor`, or picked in the dashboard) are compared with their own files in that folder. Skills nested inside a picked skill are not part of it: `check` ignores them and `update` leaves them out.

## New Skills Upstream {#new-skills-upstream}

A skill counts as new when it is in the source repository now, is not installed, and was not in that repository the last time you installed or updated from it. `check` lists these skills in a **New upstream** section and counts them in its last line; `skillshare update --all --discover` installs them (see [Install New Skills](/docs/reference/commands/update#discover)).

Every install and update of a skill records the skills its repository held at that moment. `check` compares the repository's current list with that record, so:

- A skill you left out when you installed from a repository with several is not new: the repository already had it.
- A source installed before this record existed reports nothing until you next install or update from it.
- Updating without `--discover` moves the record, so those skills are not listed again.
- Tracked repositories (`_repo`) and agents are not part of it: a tracked repository checks out every skill in it.
- A skill that is reachable only through a symlink is reported by neither `check` nor `--discover`.

`check` finds them from the repository listing it already fetches for the update check, so it makes no extra request, and it never installs anything. New skills do not count for `--exit-code`.

## Example Output

```
$ skillshare check
! _shared-rules   3 commits behind
! _design-system  uncommitted changes · 2 commits behind
! commit          update available · github.com/anthropics/skills
! old-helper      stale — no longer in the upstream repository

New upstream
  pptx  anthropics/skills · skills/pptx
  xlsx  anthropics/skills · skills/xlsx

! Updates available for 1 repo, 1 skill, 2 up to date, 1 local skipped, 1 stale, 1 repo with uncommitted changes, 2 new upstream · 3.4s

Next
  skillshare update --all            pull the updates
  skillshare update --all --prune    remove stale skills
  skillshare update --all --discover also install the 2 new skills
```

## Check Specific Skills

You can check one or more skills by name instead of scanning everything:

```bash
skillshare check my-skill                # Single skill
skillshare check skill-a skill-b         # Multiple skills
```

With `follow_source_links: true`, you can also check a followed Git checkout by its link name, for example `skillshare check _dev-skills`.

Use `--group` / `-G` to check all updatable skills in a group directory:

```bash
skillshare check --group frontend        # All skills under frontend/
skillshare check -G frontend -G backend  # Multiple groups
skillshare check my-skill -G frontend    # Mix names and groups
```

If a positional name matches a group directory (not a repo or skill itself), it is automatically expanded:

```bash
skillshare check frontend               # Auto-detected as group
```

Skills without metadata (local-only) are skipped when expanding groups.

## Options

| Flag | Description |
|------|-------------|
| `--all` | Check agents as well as skills. Cannot be combined with names or `--group` |
| `--group`, `-G` `<name>` | Check all updatable skills in a group (repeatable) |
| `--project`, `-p` | Check project-level skills (`.skillshare/`) |
| `--global`, `-g` | Check global skills (`~/.config/skillshare`) |
| `--json` | Output as JSON (for scripting/CI) |
| `--diff` | For the named skills, show each file changed since install as a line diff against the installed version. Needs a name or `--group`; cannot be combined with `--json` |
| `--exit-code` | Exit with code `1` when anything is not up to date (for CI). Cannot be combined with `--diff` |
| `--help`, `-h` | Show help |

:::tip Auto-detection
If neither `--project` nor `--global` is specified, skillshare auto-detects: if `.skillshare/config.yaml` exists in the current directory, it defaults to project mode; otherwise global mode.
:::

## JSON Output

```bash
skillshare check --json
```

```json
{
  "tracked_repos": [
    {"name": "_team-skills", "status": "up_to_date", "behind": 0, "branch": "main"},
    {"name": "_shared-rules", "status": "behind", "behind": 3, "branch": "develop"}
  ],
  "skills": [
    {"name": "pdf", "source": "anthropics/skills", "version": "a1b2c3d",
     "status": "up_to_date", "installed_at": "2024-06-01T10:00:00Z"},
    {"name": "commit", "source": "anthropics/skills", "version": "x9y8z7w",
     "status": "update_available", "installed_at": "2024-05-15T08:30:00Z"},
    {"name": "old-helper", "source": "anthropics/skills", "version": "d4e5f6g",
     "status": "stale", "installed_at": "2024-03-10T09:00:00Z"},
    {"name": "my-review", "source": "anthropics/skills", "version": "a1b2c3d",
     "status": "modified", "installed_at": "2024-06-01T10:00:00Z",
     "message": "local changes since install"},
    {"name": "local-skill", "source": "", "version": "",
     "status": "local", "installed_at": "2024-04-20T12:00:00Z"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

`new_skills` lists the [skills added upstream](#new-skills-upstream) and is `[]` when there are none. Each item has the skill's `name`, the repository's clone URL as `source`, and its folder in the repository as `path` (`.` for a skill at the repository root); `branch` is added when the source is not on its default branch.

Skills with `"status": "error"` include a `message` field when the reason is known, for example `"message": "local source not found: /path/to/skill"`.

## Status Indicators

| Icon | Meaning |
|------|---------|
| `✓` | Up to date |
| `⬇` | Update available (tracked repo: commits behind; skill: newer version) |
| `⚠` | Stale — subdirectory or its `SKILL.md` deleted or renamed upstream |
| `!` | Has uncommitted changes (tracked repo) or local changes since install (skill) |
| `•` | Local source (no install metadata to compare) |

:::info Stale skills
When a skill's subdirectory was renamed or deleted upstream, or no longer has a `SKILL.md` because the skill was split into smaller ones, `check` reports it as **stale**. Use `update --prune` to clean up stale skills.
:::

:::info Locally modified Git skills
A skill you edited after installing it is reported as **modified**, even when upstream has a newer version; its `message` then ends with `update available upstream` and `--json` sets `"upstream_changed": true`. `update` leaves it alone until you run `skillshare update <name> --merge`, which keeps your changes and merges upstream's into them, or `skillshare update <name> --force`, which discards your changes and reinstalls it. OS metadata files (`.DS_Store`, `Thumbs.db`, `desktop.ini`) do not count as local changes.

To see the changes first, run `skillshare check <name> --diff`. It fetches the commit the skill was installed at, so the diff shows only your edits even when upstream has moved on:

```
! my-skill  2 files changed since install
            modified SKILL.md
                # My Skill
              - Run the tests.
              + Run the tests with -race.
            added NOTES.md
              + my notes
```
:::

:::tip Monorepo awareness
For skills installed from a subdirectory, `check` only reports "update available" when that specific directory changed — not when unrelated parts of the repo have new commits. For a skill installed through a link to a folder, such as `.agents/skills/<name>`, that is the folder the link leads to.
:::

## Project Mode

```bash
skillshare check -p                    # Check all project skills
skillshare check -p my-skill           # Check specific project skill
skillshare check -p --group frontend   # Check project group
skillshare check -p --json             # JSON output for project
```

## Agent Support

`skillshare check agents` scopes the check to agents only, reporting drift and update status for `.md` files in the agents source directory:

```bash
skillshare check agents              # Check all agents
skillshare check agents reviewer -G team  # Check one agent plus all agents in team/
skillshare check agents --json       # JSON output for agents
skillshare check agents -p           # Check project agents
skillshare check --all               # Check skills and agents together
```

Names and `--group` select agents as in [`update agents`](/docs/reference/commands/update): every agent matched by either is checked once, and a name or group that matches no agent makes the command exit with code `1` before anything is checked.

Each agent is compared with the branch or local folder it was installed from. When that branch has moved on but the agent's file did not change, the agent is still up to date. An agent you edited since install is reported as drifted; when upstream also has a newer version, its `message` ends with `update available upstream`, `--json` sets `"upstreamChanged": true`, and `skillshare update agents <name> --merge` merges it. An agent whose recorded source was lost by an earlier `update agents` reports `error` and asks you to reinstall it; see [Troubleshooting](/docs/troubleshooting/common-errors#agent-source-lost).

Without the `agents` argument or `--all`, `check` operates on skills only (default behavior). See [Agents](/docs/understand/agents) for background.

Pass `--all` to check skills and agents in one run. The text output has a Skills and an Agents section, `--json` adds an `agents` array beside `tracked_repos` and `skills`, and `--exit-code` counts both. `--all` cannot be combined with names or `--group`.

## See Also

- [update](/docs/reference/commands/update) — Apply updates
- [list](/docs/reference/commands/list) — View installed skills
- [status](/docs/reference/commands/status) — Show sync status
- [Agents](/docs/understand/agents) — Agent concepts
