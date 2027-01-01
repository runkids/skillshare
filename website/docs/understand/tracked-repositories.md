---
sidebar_position: 4
description: How git repos installed with --track keep their .git directory for team sharing, covering the underscore prefix, nested skill flattening, rehydration, updates, branch tracking and collision detection.
---

# Tracked Repositories

Git repos installed with `--track` for team sharing and easy updates.

:::tip When does this matter?
Tracked repos are how organizations distribute shared skills. Install once with `--track`, then update with a single command. Changes flow from the maintainer's repo to every team member.
:::

## Overview

Tracked repositories are git repos cloned into your source with their `.git` directory preserved. This enables:

- **Team sharing**: Everyone installs the same repo
- **Easy updates**: `skillshare update <name>` runs git pull
- **Version control**: Track which commit you're on

```mermaid
flowchart TD
    GH["GitHub: team/shared-skills"]
    SRC["Source: _team-skills/"]
    GH -->|"install --track"| SRC
```

---

## Regular Skills vs Tracked Repos

| Aspect | Regular Skill | Tracked Repo |
|--------|---------------|--------------|
| Source | Copied to source | Cloned with `.git` |
| Update | `install --update` | `update <name>` (git pull) |
| Prefix | None | `_` prefix |
| Nested skills | Flattened | Flattened with `__` |

---

## Installing a Tracked Repo

```bash
skillshare install github.com/team/shared-skills --track
skillshare sync
```

**What happens:**
1. Repo is cloned to `~/.config/skillshare/skills/_team-shared-skills/`
2. `.git` directory is preserved
3. The clone directory is added to the managed `.gitignore` block so it stays machine-local and is not committed as a nested git repository
4. Entire repo is security-audited using active install threshold (`--threshold`, else `audit.block_threshold`, else the level of `audit.profile`)
5. Nested skills are flattened for AI CLIs

If findings hit the threshold, install is blocked unless `--force` is used. A scan that cannot run also blocks it, even with `--force`. On block, skillshare removes the cloned repo automatically; if cleanup fails, the command reports the exact path for manual cleanup.

A source with a subdirectory, such as `github.com/team/shared-skills/skills/pdf`, clones only that subdirectory (a sparse checkout), still into `_team-shared-skills`. A repository has one tracked folder, so tracking a second subdirectory of it is refused: the error shows how to install that skill without `--track`. `--track --force` replaces the checkout with the new subdirectory and warns which subdirectory it drops. To keep several skills from one repository, install them without `--track`, for example `skillshare install team/shared-skills --skill pdf,docx`.

---

## The Underscore Prefix

Tracked repos are prefixed with `_` to distinguish them from regular skills:

```
~/.config/skillshare/skills/
├── my-skill/           # Regular skill (no prefix)
├── code-review/        # Regular skill
└── _team-skills/       # Tracked repo (underscore prefix)
```

The directory name comes from the owner and repo (`_<owner>-<repo>`), so `alice/skills` and `bob/skills` install as `_alice-skills` and `_bob-skills` instead of colliding. Use `--name` to pick a different name. Repos you installed earlier keep their current names.

A tracked repo installed with `--into` sits inside a folder, such as `devops/_team-skills/`. It is still treated as one repo: its skills are grouped under it, `status` counts them, and you update or uninstall it as `devops/_team-skills`. An `_` folder counts as a tracked repo only when it is a git clone or, at the top level, when it is still recorded as tracked but its Git data is missing, so a plain folder like `_drafts/` or `devops/_drafts/` stays a regular folder.

---

## Nested Skills & Auto-Flattening {#nested-skills--auto-flattening}

Skill repos often organize skills in folders. skillshare automatically flattens them for AI CLIs:

```
SOURCE                              TARGET
(your organization)                 (what AI CLI sees)
────────────────────────────────────────────────────────────
_team-skills/
├── frontend/
│   ├── react/          ───►   _team-skills__frontend__react/
│   └── vue/            ───►   _team-skills__frontend__vue/
├── backend/
│   └── api/            ───►   _team-skills__backend__api/
└── devops/
    └── deploy/         ───►   _team-skills__devops__deploy/

• Tracked repository names start with _ (local names can too)
• __ (double underscore) = path separator
```

### Why Auto-Flattening?

| Benefit | Description |
|---------|-------------|
| **AI CLI compatibility** | Most AI CLIs expect skills in a flat directory, not nested folders |
| **Preserve organization** | Keep logical folder structure in source while meeting CLI requirements |
| **Traceability** | Flattened name shows origin path (e.g., `_team__frontend__react` → came from `_team/frontend/react/`) |
| **No manual work** | skillshare handles the transformation automatically during sync |

**You organize, skillshare adapts.** Write skills in any folder structure; they'll work everywhere.

:::tip
Auto-flattening works for **all skills**, not just tracked repos. You can organize your personal skills in folders too. See [Organize with Folders](/docs/understand/source-and-targets#organize-with-folders-auto-flattening).
:::

Target directories inside a tracked repo, such as `.claude/skills/` or `.agents/skills/`, usually hold copies of the repo's skills, so sync skips them. The exception is a repo whose only skills are in its root `.agents/skills/`: those skills are discovered, so `_psychopomp/.agents/skills/explainer-motion/` syncs as `_psychopomp__.agents__skills__explainer-motion`.

---

## Rehydrating After a Fresh Clone {#rehydrating-after-a-fresh-clone}

Tracked repo clone directories are intentionally ignored by git because they contain their own `.git` directory. If you clone or pull your skillshare source repo on a new machine, `.metadata.json` may already declare tracked repos while the `_team-skills/` clone directory is still missing.

Run no-argument install to recreate missing tracked repo clones from metadata:

```bash
skillshare install
skillshare sync
```

For project mode, run:

```bash
skillshare install -p
skillshare sync -p
```

`status --json`, `check`, `update`, and `doctor --json` report tracked repos whose clone or `.git` is missing and suggest `skillshare install` instead of silently ignoring them.

### Files synced without `.git` {#files-without-git}

A file sync such as Syncthing can bring a tracked repo's files to another machine without its `.git`. The same `install` command then adds the Git data. It compares the folder with upstream (with `-p`, with the commit in the lockfile) and audits it; if every file matches, apart from ignored files, untracked OS files such as `.DS_Store` and an untracked `.skillignore.local` at the repo root, which stay in place, it adds `.git` and rewrites none of the repo's files. Otherwise it leaves the folder as it is and lists up to 20 paths that differ. `--force` overrides the audit, not this comparison.

If the files differ because they were synced from an older commit, run `skillshare update` on the machine that has `.git`, let the sync finish, then run `install` again. If the repo was installed from a subdirectory, do not make its files match the whole repo; reinstall it with `skillshare install <url>//<subdir> --track --name <name> --force`.

---

## Updating Tracked Repos

### Single repo

```bash
skillshare update _team-skills
skillshare sync
```

### All tracked repos

```bash
skillshare update --all
skillshare sync
```

**What happens:**
```text
Branch check → isolated candidate → git pull → audit → publish approved commit
```

A repo checked out on another branch than the one it records, or on a detached HEAD, is skipped: the pull would merge upstream into that branch. See [update — Handling Conflicts](/docs/reference/commands/update#handling-conflicts).

**Security behavior during updates:**
- Pull and audit run in an isolated candidate; existing target links keep reading the active checkout.
- Sparse-checkout selection and existing integrity hashes are preserved. A symlink whose target is missing inside the candidate, such as a root file pointing into a directory that sparse checkout excludes, is accepted. Links that escape the candidate, or that cannot be resolved for another reason such as a loop, reject the update as a scan error. A link that leaves the candidate or enters its `.git` folder rejects the update even with `--skip-audit`, as it rejects a first install.
- Blocking uses the active threshold (`audit.block_threshold`, else the level of `audit.profile`, by default, or per-command `--threshold`/`-T` override).
- In TTY mode, `skillshare update` prompts when findings hit threshold; in non-TTY mode it rejects the candidate unless overridden.
- Rejection or a scan error leaves the active checkout and metadata unchanged. `--force` cannot override scan errors; `--skip-audit` disables scanning.
- Approval publishes the exact audited commit without another upstream pull. Publication is not an atomic multi-file switch.

---

## Uninstalling

```bash
skillshare uninstall _team-skills
```

For existing checkouts (including links to Git checkouts):

**What happens:**
1. Checks for uncommitted changes and stops if it finds any, or if it cannot read the git status (`--force` overrides)
2. Moves the directory to trash (kept 7 days)
3. Next `sync` removes the symlinks from targets

In global mode, an explicitly named tracked declaration with no checkout here (absent, a plain folder, or a link to a non-checkout) can be removed without contacting its source, even if the source is unreachable. Only its record and audit acceptances are removed: the occupant and `.gitignore` stay untouched, no Git check runs, and nothing goes to trash. `trash restore` cannot undo this removal. Use the canonical `_` name or full recorded path, such as `skillshare uninstall devops/_team-skills -g`; shorthand can select an existing skill or folder. Globs, `--all`, and `--group` do not select declarations without checkouts. For project mode, see [Skills Without a Folder](../reference/commands/uninstall.md#skills-without-a-folder).

Deleting a checkout by hand leaves its global declaration. To restore missing checkouts instead of dropping their declarations, run `skillshare install -g` with reachable sources. Each destination must be free or hold [the repo's files without `.git`](/docs/understand/tracked-repositories#files-without-git). If a later `install` or reconcile walks a followed link to a non-checkout at a declared path, it normalizes the entry to an ordinary record (`Tracked=false`); ordinary uninstall then moves the occupant to trash. Plain folders, absent paths and unfollowed or unavailable links are not normalized this way.

`unlink` also forgets the install records, audit acceptances and target overrides kept at or below that link name; its target remains untouched. In project mode, `config.yaml` entries and `skills.lock.json` pins stay, so a later `install -p` can install a declared skill again if its folder is missing, including into another folder linked under the same name.

---

## Project Mode

Tracked repos also work in project mode. The repo is cloned into `.skillshare/skills/` and added to `.skillshare/.gitignore` (so the tracked repo's git history doesn't conflict with your project's git). Project logs (`.skillshare/logs/`), trash (`.skillshare/trash/`), backups (`.skillshare/backups/`), and install metadata (`.skillshare/skills/.metadata.json`) are also ignored by default.

Installing a tracked repo auto-records `tracked: true` in `.skillshare/config.yaml`, so new team members get the correct clone behavior via `skillshare install -p`:

```yaml
skills:
  - name: _team-shared-skills
    source: github.com/team/shared-skills
    tracked: true
```

```bash
# Install tracked repo into project
skillshare install github.com/team/shared-skills --track -p
skillshare sync

# Update via git pull
skillshare update team-skills -p
skillshare sync

# Force update (discard uncommitted changes)
skillshare update team-skills -p --force

# Uninstall
skillshare uninstall team-skills -p
```

**Directory structure:**

```
<project-root>/
└── .skillshare/
    ├── .gitignore           # Contains: /logs/, /trash/, skills/.metadata.json, and skills/_team-skills
    └── skills/
        └── _team-skills/    # Tracked repo with .git/ preserved
            ├── .git/
            ├── frontend/ui/
            └── backend/api/
```

If you intentionally want to commit project logs, add `!logs/` and `!logs/*.log` after the managed block in `.skillshare/.gitignore`.

Nested skills are auto-flattened the same way as global mode — `_team-skills/frontend/ui` becomes `_team-skills__frontend__ui` in targets.

---

## Custom Name

```bash
skillshare install github.com/team/skills --track --name acme-skills
# Installed as: _acme-skills/
```

Name constraints for `--track --name`:
- Must resolve to a tracked repo directory name starting with `_`.
- Must not contain path separators (`/`, `\`) or parent traversal (`..`).
- Invalid names are rejected before clone.

---

## Branch Tracking

You can track a specific branch of a repository:

```bash
skillshare install github.com/team/skills --track --branch frontend
```

The tracked repo clones and follows the specified branch. Updates via `skillshare update` pull from that branch while it is checked out; if you switch the checkout to another branch, `update` skips the repo until you switch back. Without `--branch`, the repo records the remote's default branch.

To install the same repo on multiple branches, use `--name` to avoid name collisions:

```bash
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

Branch also works with regular (non-tracked) installs:

```bash
skillshare install github.com/team/skills --branch develop --all
```

The branch is persisted in skill metadata, so `skillshare update` and `skillshare check` use the correct branch automatically.

For reproducible installs, `--branch` also accepts a tag or a commit SHA:

```bash
skillshare install github.com/team/skills --branch v1.2.0 --all
skillshare install github.com/team/skills --branch 8f14e45 --all
```

Tags and commit SHAs cannot be combined with `--track`: a tracked repo pulls from a branch, and a detached checkout has nothing to pull. Pin tags or SHAs with regular installs instead.

---

## Collision Detection

When multiple skills share the same `name` field, sync checks whether they actually land on the same target after `include`/`exclude` filters are applied.

**Filters isolate the collision** — nothing is printed; the skills never reach the same target.

**Collision reaches the same target** — actionable warning:

```
! 1 duplicate skill names detected; those skills sync under their full path name
  ui                              _team-a/ vs _team-b/
  Rename one of them (its folder and the name in its SKILL.md) or adjust include/exclude filters
```

Both skills still reach the target, as `_team-a__ui` and `_team-b__ui`.

With `target_naming: prefixed`, a tracked skill can also collide with a skill that already has its prefixed name (`_alpha/prototype` becomes `alpha-prototype`). A tracked skill cannot be renamed in `SKILL.md`, so sync suggests renaming the other skill or re-tracking the repo with `--name`.

**Best practice** — namespace your skills or use filters:

```yaml
# Option 1: Rename the folder and the name in its SKILL.md
name: team-a-ui

# Option 2: Route with filters (global config)
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]
```

```yaml
# Option 2: Route with filters (project config)
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

See [Target Filters](/docs/reference/targets/configuration#include--exclude-target-filters) for full syntax and examples.

---

## See Also

- [install](/docs/reference/commands/install) — Install with `--track`
- [update](/docs/reference/commands/update) — Pull latest changes
- [check](/docs/reference/commands/check) — See available updates
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) — Team sharing guide
