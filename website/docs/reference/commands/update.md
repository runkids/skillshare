---
sidebar_position: 2
description: Reference for skillshare update, which updates installed skills, groups, agents or tracked repositories to their latest version, optionally merging local edits.
---

# update

Update one or more skills or tracked repositories to the latest version.

```bash
skillshare update my-skill           # Update single skill
skillshare update ./my-skill         # Update only the one at the top of the source
skillshare update a b c              # Update multiple at once
skillshare update --group frontend   # Update all skills in a group
skillshare update team-skills        # Update tracked repo
skillshare update --all              # Update everything
skillshare update my-skill --merge   # Keep your edits and merge upstream changes into them
skillshare update agents --all       # Update all tracked/updatable agents
```

With `./name`, a folder `name` at the top of your source wins over the tracked repo `_name`.

## When to Use

- A tracked repository has new commits (found via `check`)
- An installed skill has a newer version available
- You want to re-download a skill from its original source

```text
$ skillshare update pdf
✓ Update    pdf · from github.com/anthropics/skills/skills/pdf · 1.9s
✓ Audit     no findings

Next
  skillshare sync  link the changes into your targets
```

## What Happens

### For Tracked Repositories

```mermaid
flowchart TD
    TITLE["skillshare update _team-skills"]
    S1["1. Check the branch and uncommitted changes"]
    S2["2. Pull into isolated candidate"]
    S3["3. Security audit gate"]
    S4["4. Publish audited commit"]
    TITLE --> S1 -- "clean, or already upstream files" --> S2 --> S3
    S3 -- pass --> S4
    S3 -- "At/above threshold" --> RB["Reject; checkout unchanged"]

    style RB fill:#ef4444,color:#fff
```

When only some folders of a repository are tracked and upstream renamed or removed all of them, the update is refused, with or without `--force`, and the installed version stays. If the folder moved, replace the installed version with the new folder: `skillshare install <repo>//<folder> --track --force`. `update --all` names such a repository, updates the others and exits with an error.

### For Regular Skills

Skills installed from a remote source are reinstalled from it. Skills installed from a local path (`skillshare install /path/to/skill`) are re-copied from that path, so `update` picks up changes made there; [`check`](./check.md#local-path-installs) reports when that path has changed. The same goes for a skill or agent picked from a local folder with `-s` or `-a`.

```mermaid
flowchart TD
    TITLE["skillshare update my-skill"]
    S1["1. Read metadata"]
    S2["2. Re-install from source"]
    S3["3. Security audit gate"]
    TITLE --> S1 --> S2 --> S3
```

### For HTTPS Archive Skills

`update` downloads the recorded URL and reinstalls the selected member only when its files differ from those it was installed with. A failed download, extraction or audit leaves the installed copy untouched. Local edits are protected as usual; `--merge` cannot merge them into an archive skill, and `--force` restores the upstream copy. A skill installed from a URL with a query has no recorded URL, so `update` skips it; install the URL again with `--force` and the same `--name` and `--into` instead.

### For Skills That Come With a CLI {#cli-skills}

A skill installed with [`install --from-command`](./install.md#cli-skills) is updated by running that command again. If the CLI is missing, the command fails or the audit blocks the result, the installed copy stays as it is and the CLI's own message is shown. A command that is not approved on this computer is shown first; without a terminal or with `--json` the skill is skipped.

Skillshare also knows some CLIs whose skills you may have copied into your source by hand or with [`collect`](./collect.md):

| CLI | Updates from |
|-----|--------------|
| Orca | `github.com/stablyai/orca/skills` |
| Herdr | `github.com/herdrdev/herdr/skills` |
| Herdr Core (`hc`) | `github.com/herdrdev/herdr-core/skills` |
| Rex | `rex skill setup --agent claude --autostart=false` |
| Yaak | `yaak agent install` |
| msgvault | `msgvault skills install` |
| roborev | `roborev agent skills install` |

When such a skill has no install record and its CLI is on this computer, `update <name>` and `update --all` show where it would update from and ask once. Answer yes and your copy goes to the trash, the CLI's version takes its place, and later updates include it. `--dry-run`, `--json` and runs without a terminal only name the skill. A skill from GitHub can be slightly newer than the CLI version you have installed.

## Options

| Flag | Description |
|------|-------------|
| `--all, -a` | Update all tracked repos/skills, or all agents when used as `update agents --all`. A tracked repo behind a [followed source link](../targets/configuration.md#follow_source_links) is skipped with a warning, since it is your own checkout; update it by name |
| `--group, -G <name>` | Update all updatable skills in a group, or all agents in an agent subdirectory |
| `--force, -f` | Discard uncommitted changes and edits to skills or agents, proceed despite audit findings, and reinstall remote skills that are already at the upstream commit. It does not update a tracked repo checked out off its recorded branch; see [Handling Conflicts](#handling-conflicts) |
| `--merge` | Keep the local changes to a skill or agent installed from a repository and merge the upstream changes into them; see [Merging upstream changes](#merging-upstream-changes). Cannot be combined with `--force` |
| `--dry-run, -n` | Preview without making changes or checking upstream. A skill whose local source is missing or holds no skill anymore is reported as an error, and the exit code is non-zero |
| `--skip-audit` | Skip the security audit gate |
| `--audit-threshold <t>`, `--threshold <t>`, `-T <t>` | Override update audit block threshold (`critical|high|medium|low|info`; shorthand: `c|h|m|l|i`, plus `crit`, `med`) |
| `--diff` | Show file-level change summary after skill/repo update |
| `--audit-verbose` | Show detailed per-skill audit findings in batch mode |
| `--prune` | Remove stale skills (deleted upstream) instead of warning |
| `--discover` | Also install skills added to a source repository since you last installed or updated from it; see [Install New Skills](#discover). Cannot be combined with `--dry-run` |
| `--project, -p` | Use project-level config in current directory |
| `--global, -g` | Use global config (`~/.config/skillshare`) |
| `--json` | Output as JSON |
| `--help, -h` | Show help |

`update agents` supports: `--all`, `--group`, `--force`, `--merge`, `--dry-run`, `--skip-audit`, `--audit-threshold` / `--threshold` / `-T`, `--json`, plus `--project` / `--global`. It does **not** support `--diff`, `--audit-verbose`, `--prune`, or `--discover`.

## JSON Output

```bash
skillshare update --all --json
```

```json
{
  "updated": 3,
  "skipped": 1,
  "security_failed": 0,
  "pruned": 0,
  "dry_run": false,
  "duration": "4.567s",
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "updated"},
    {"name": "my-skill", "type": "skill", "status": "updated"},
    {"name": "another-skill", "type": "skill", "status": "updated"},
    {"name": "local-only", "type": "skill", "status": "skipped"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

Possible `status` values: `updated`, `merged`, `conflict`, `skipped`, `failed`, `security_blocked`, and `installed` for a new skill that `--discover` installed. When an item fails, the `error` field is included. A remote skill skipped for its local changes is a `skipped` item with `"error": "local changes since install"`. With `--merge`, a skill whose upstream changes were merged into its edits is a `merged` item and counts as updated; one that could not be merged is a `conflict` item whose `error` names the conflicting files, and counts as skipped. A tracked repo whose own commits conflict with upstream is a `conflict` item too, with or without `--force`.

When a batch update finds remote skills or tracked repos already at the upstream commit, it leaves them alone and counts them in an `up_to_date` field. The field is omitted when the count is zero.

Skills counted in `up_to_date` or `pruned` have no entry in `items`.

The optional `warnings` array lists problems found while selecting skills, such as a missing name or a broken source link. It also says why `--all` skipped an installed folder, which counts in `skipped` and has its own item. The other warnings do not increase `skipped`, and none cause an otherwise successful update to fail. If every requested name or group is rejected, the output is only `error`, with the reasons.

`new_skills` lists the [skills added upstream](/docs/reference/commands/check#new-skills-upstream) that the update recorded as seen without installing, in the same form as `check --json`: every new skill it found without `--discover`, and with `--discover` the ones the audit blocked, whose install failed, or that an interrupted run did not reach. It is `[]` when there are none and with `--dry-run`. A later `update` or `check` no longer reports them, so a script that runs `update --json` should act on this list.

When tracked repos are declared in metadata but missing on disk, each is reported as a skipped `repo` item with a concise `error` (`clone directory absent`, or `files are here, Git data (.git) is missing`), and an aggregated `missing_tracked_repos` summary carries the names plus a one-shot rehydration hint:

```json
{
  "updated": 0,
  "skipped": 1,
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "skipped", "error": "clone directory absent"}
  ],
  "missing_tracked_repos": {
    "names": ["_team-skills"],
    "hint": "Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration"
  }
}
```

The `missing_tracked_repos` field is omitted when no tracked repos are missing.

When the update fails as a whole, it exits non-zero and the top-level `error` field holds the message. An update that never started, such as `update -p --dry-run` in a folder with no project, prints only `{"error": "..."}`.

### Agent JSON Output

```bash
skillshare update agents --all --json
```

```json
{
  "agents": [
    {"name": "reviewer", "status": "updated", "source": "github.com/user/agents/reviewer.md"},
    {"name": "team/tutor", "status": "up_to_date", "source": "github.com/user/agents/team/tutor.md"}
  ],
  "dry_run": false,
  "duration": "1.234s"
}
```

Possible agent `status` values include `updated`, `merged`, `conflict`, `failed`, `skipped`, `up_to_date`, `update_available`, `dirty`, `drifted`, `local`, and `error`. An `error` agent could not be checked, for example because its remote is unreachable or its metadata is unreadable. The command then exits with a non-zero code instead of reporting the agents as up to date. As with skills, an agent update that fails adds a top-level `error` field with the message.

## Updating Agents

Use the `agents` kind selector when you only want to update standalone `.md` agents:

```bash
skillshare update agents reviewer
skillshare update agents --group team
skillshare update agents reviewer -G team  # Update one agent plus all agents in team/
skillshare update agents --all -T high
skillshare update agents --all --json
```

Names and groups can be combined: every agent matched by either is updated once. One unmatched agent name or group fails the whole command; an unmatched skill name only warns when others match.

Agent updates follow the same audit gate as skills:

- tracked agent repos run `git pull`, then audit the updated repo
- metadata-backed single-file agents reinstall from source, audit the staged `.md`, and only replace the local file on success

## Update Multiple

Update several skills at once:

```bash
skillshare update skill-a skill-b skill-c
```

Only updatable skills (tracked repos or skills with metadata) are processed. Skills not found are warned but don't cause failure. However, if any skill is **blocked by the security audit gate**, the batch command exits with a non-zero code.

If a skill or tracked repo fails to update, the command reports the reason, continues with the rest, then exits with code 1. `--group` and `--all` do the same.

### Glob Patterns

Skill names support glob patterns (`*`, `?`, `[...]`) for batch operations:

```bash
skillshare update "core-*" -p           # Update matching skills in a project
skillshare update "core-*"              # Update all skills matching core-*
skillshare update "_team-?"             # Single-character wildcard
skillshare update "core-*" "util-*"     # Multiple patterns
```

Glob patterns match against the **basename** (last path component) of each skill or tracked repo. For example, `"react-*"` matches `frontend/react-hooks` because the basename is `react-hooks`.

Glob matching is case-insensitive: `"Core-*"` matches `core-auth`, `CORE-DB`, etc.

An exact name wins over a pattern. With skills named `b[2]` and `b2`, `update "b[2]"` updates only `b[2]`.

:::tip Shell glob protection
Always quote glob patterns (`"core-*"`) to prevent your shell from expanding `*` into file names in the current directory.
:::

## Update Group

Update all updatable skills within a group directory:

```bash
skillshare update --group frontend        # Update all in frontend/
skillshare update -G frontend -G backend  # Multiple groups
skillshare update x -G backend            # Mix names and groups
```

Local skills (without metadata or `.git`) inside the group are silently skipped.

A positional argument that matches a group directory (not a repo or skill) is auto-expanded:

```bash
skillshare update frontend   # Same as --group frontend
#   'frontend' is a group — expanding to 3 updatable skills
```

:::note
`--all` cannot be combined with skill names or `--group`.
:::

## Update All

Update everything at once:

```bash
skillshare update --all
```

This updates:
1. All tracked repositories (git pull)
2. All skills with source metadata (reinstall when upstream changed). A folder installed with several skills, from a local path or a repository, is updated as one item. See [Folders Skipped by `--all`](#folders-skipped-by---all).

`update --all` and `update --group` group remote skills by repository and fetch from each repository once. They download only the folders of the skills to reinstall, so a large repository takes no longer than its skills need. The whole repository is cloned only when that is not enough: a skill at the repository root, a skill installed through a link or with links to files outside its folder, or a Git version or server that cannot download single folders. They leave alone any skill whose folder did not change upstream and count it as up to date. A skill whose folder contains a symlink is the exception: its files can change without the folder changing, so it is reinstalled whenever the upstream commit moves. A skill installed through a link to a folder, such as `.agents/skills/<name>`, is compared by the folder the link leads to. Several skills named in one command work the same way. Use `--force` to reinstall every skill anyway. A single skill is always reinstalled. A reinstall from a repository subfolder that brings the same files leaves `.metadata.json` as it was, so a skills source under Git stays clean. A skill whose files you changed since install is skipped in every case until you add `--merge` or `--force` (see [Handling Conflicts](#handling-conflicts)). When a repository cannot be fetched, its skills count as skipped and `update` prints a warning naming the repository and the error, with any credentials in the URL removed.

Only one skillshare process updates a git checkout at a time. When another `update` or dashboard is already updating the same tracked repo or git-installed skill, the update waits for it to finish. After a minute it gives up with `another skillshare process is still updating <path>`.

`pull`, `push --pull` and the dashboard's pull take the same lock on the skills repository, so several terminals that pull at startup take turns.

### Example Output

```
$ skillshare update --all

✓ Audit     3 skills, no findings

✓ Updated 4, 12 up to date, 1 skipped · 6.2s

Next
  skillshare sync  link the changes into your targets
```

When an update finds skills that were added to a source repository and are not installed, it says so above the summary and leaves them alone. The update records them as seen, so `check` and a later `update --discover` no longer list them; Next names an `install` command for each, by its path in the repository:

```
  2 new skills upstream were not installed

✓ Updated 4, 12 up to date · 6.2s

Next
  skillshare sync                                          link the changes into your targets
  skillshare install github.com/acme/skills/skills/review  install review
  skillshare install github.com/acme/skills/skills/deploy  install deploy
```

### Missing Tracked Repositories

If `.metadata.json` declares a tracked repo (`tracked: true`) but its clone directory is absent on disk — common on a fresh machine, since clone directories live in the managed `.gitignore` block — `update --all` no longer skips it silently. It reports each missing repo and points you to rehydrate:

```
! 1 tracked repo with Git data missing on disk
! _team-skills  clone directory absent
  Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration
```

This applies to both global and project (`-p`) mode. To recreate the clones from metadata, run no-argument [install](/docs/reference/commands/install) (see [Rehydrating After a Fresh Clone](/docs/understand/tracked-repositories#rehydrating-after-a-fresh-clone)).

A repo whose folder is there but has no `.git` is reported the same way, with the reason `files are here, Git data (.git) is missing`, and no-argument `install` [adds the Git data](/docs/understand/tracked-repositories#files-without-git).

In global mode, you can instead run `skillshare uninstall <name> -g` to remove an unwanted declaration without a checkout; nothing moves to trash and there is no trash undo. In project mode, `skillshare uninstall <name> -p` also removes it from the shared `config.yaml`.

### Folders Skipped by `--all`

Updating a folder that holds several skills replaces all of it, whether it came from a local path or a repository. `update --all` therefore leaves it as it is, with `--force` too, and says why when:

- it contains a skill it was not installed with, a Git repository, or a link to a folder
- a skill it was installed with was uninstalled, moved out or deleted, and is still in its source
- its source no longer has one of the skills, or any skills at all, for example because a disk is not mounted
- its install record does not list its files, as in very old installs
- it was installed without a skill, which older versions allowed with a warning; `skillshare uninstall <name>` removes it

A skill folder that contains another separately installed skill is skipped as well. Move what was added out first, with `skillshare move` for a skill. To get the whole folder as it is in its source, name it: `skillshare update team/pack`. That brings back the skills you removed and deletes the ones its source no longer has. A folder from a repository also needs `--force` when you changed it, and taking a skill out counts as a change. It is refused, with `--force` too, while the folder contains anything it was not installed with from the first item above or a separately installed skill, or when its source has no skills at all. The same goes for `--group`. A very old install record does not list its files, so a skill that its source no longer has counts as added there: move it out too. To replace the folder together with the skills and Git repositories you added by hand, which deletes them, install it again with `skillshare install <source> --force` and the same `--into`. Updating an entire local collection without a root `SKILL.md` still replaces edited files and removes additions.

For an individual skill installed from a local path (including `-s`), `check` reports **modified** if the installed copy differs from its recorded hashes. Use `check <name> --diff` to list changed files. Updates skip it even with `--merge` because there is no recorded commit. Save your edits elsewhere before using `update <name> --force` to replace the copy.

The dashboard follows the same rules for **Update all** and **Update N selected**. **Update** in the menu of the folder's row replaces the folder, as naming it does.

`--dry-run` downloads nothing. Its preview therefore lists a repository's folder as one that would be updated even when the update will skip it because the repository no longer has one of its skills.

## Unpacked Plugin Skills

A skill that an unpacked plugin added (listed under `bundles:`) is updated with its plugin, by `skillshare plugin update <name>`. `skillshare update` and `skillshare check` leave it alone: `--all` and `--group` skip it, and naming it, or naming the plugin, fails with a hint that gives the `plugin update` (or `plugin check`) command. A skill, group or tracked repo of the same name as a plugin is resolved first. Its SKILL.md cannot be saved from the dashboard either: an edited skill no longer updates with its plugin.

## Install New Skills (`--discover`) {#discover}

`update` only moves the skills you already have. With `--discover` it also installs the skills that were added to their source repository since you last installed or updated from it:

```bash
skillshare check                      # See what is new upstream
skillshare update --all --discover    # Update everything and install the new skills
skillshare update my-skill --discover # Scan only the source of my-skill
```

```text
$ skillshare update --all --discover
...

New upstream
✓ pptx  anthropics/skills · skills/pptx
✓ xlsx  anthropics/skills · skills/xlsx
! docx  anthropics/skills · skills/docx · name already in use
```

- **Which skills.** The same ones [`check`](/docs/reference/commands/check#new-skills-upstream) lists. With `--all` or `--group`, every source of the skills being updated is scanned; with names, only the sources of those skills.
- **Where they go.** Each skill installs beside the skills already installed from its source, in their folder when they share one, otherwise at the top level of the skills source.
- **Security.** Each one goes through the same install and audit as `skillshare install`. In a terminal, findings at or above the threshold ask whether to install anyway; without a terminal, or with `--json`, they block the skill, which is listed as `✗` with its first finding (every finding with `--audit-verbose`) and makes the command exit non-zero. Findings below the threshold are listed under the rows, named by skill. `--skip-audit` and `-T` apply as for an update. `--force` does not override the audit for these skills; Next names a `skillshare install` for each blocked one, which shows the findings and asks again in a terminal, or installs with `--force` once you have read them.
- **Name already in use.** A skill whose name is taken by a skill you already have is skipped and listed; nothing is overwritten.
- **Once.** The update moves the repository's record, so a skill that was installed, skipped or blocked is not offered again by the next `check` or `update --discover`. Next names the install for a blocked skill, one whose install failed, or one an interrupted run did not reach; install a skipped one by hand with `skillshare install`.

`--discover` cannot be combined with `--dry-run`. It applies to skills; agents and tracked repositories are not scanned.

## Stale Skill Cleanup (`--prune`)

When an upstream repository renames or removes a skill, or removes the `SKILL.md` from its folder (for example when it is split into smaller skills), `update` detects it as **stale** and warns you:

```
Deleted upstream
! frontend/old-skill  stale — no longer in the upstream repository
  Run with --prune to remove them
```

Add `--prune` to automatically remove stale skills (moved to trash, not permanently deleted):

```bash
skillshare update --all --prune
```

`check` also reports stale skills:

```bash
skillshare check --all
# ! old-skill  stale — no longer in the upstream repository
```

A folder installed with several skills is stale only when the whole folder is gone from its repository. `--prune` then moves all of it to the trash. It leaves a folder you changed alone until you add `--force`, and one that holds a skill, a Git repository or a link to a folder that you added in every case.

:::note
Tracked repositories (`_repo`) are not affected by `--prune`. When a tracked repo removes a skill internally, `sync` automatically cleans up orphan symlinks via `PruneOrphanLinks`.
:::

## Security Audit Gate {#security-audit-gate}

Before publishing tracked updates, `update` audits an isolated candidate. The active checkout and existing target links keep serving the old content until approval:

- **Tracked repos (`git pull`)** pull and scan in a private checkout at the active threshold (`audit.block_threshold`, else the level of `audit.profile`, default `CRITICAL`), then publish the exact audited commit without another upstream pull
- **Regular skills (reinstall path)** use the same threshold policy
- For all update types, risk label/score is displayed for review context

```
→ risk: LOW (12/100)
```

### Interactive Mode (TTY) {#interactive-mode}

When findings are detected at or above the active threshold, you're prompted to decide. This applies to tracked repos, to regular skills and to agents, including each skill of `update --all` and `update --group`:

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Source repository link detected — may be used for supply-chain redirects (SKILL.md:5)
? Apply anyway?   Yes   No
```

- **Yes** — Accept the update despite findings. The findings are recorded as accepted (see [Accepted Findings](#accepted-findings)), so the next update of that skill does not ask about them again
- **No** (default) — Discard the candidate and print `Cancelled. Nothing was applied.`. The installed skill or checkout stays as it was. The command still exits with a non-zero code. The closing summary of `update --all` and `update --group` counts the skill as declined instead of listing it again under the blocked skills

`--force` still overrides without asking, and `--skip-audit` still skips the scan.

### Non-Interactive Mode (CI/CD)

Without a terminal, and with `--json`, nothing is asked: blocking findings reject the candidate and the command exits with a non-zero code. Scan errors also leave the active checkout and metadata unchanged, even with `--force`. Publication is not an atomic multi-file switch.

```bash
# Bypass the audit gate when you trust the source
skillshare update --all --skip-audit
```

:::caution
`--skip-audit` disables the security scan entirely. Use it only when you trust the source or have an external audit process. It does not let a tracked repository or a whole-repository skill take a new commit with a symlink that leads outside the repository or into its `.git` folder: that update stops with an error, and `--force` does not override it.
:::

### Accepted Findings {#accepted-findings}

When you override the gate with `--force` (or answer `y` at the prompt), the findings you accepted are recorded in `.metadata.json` under `audit_accepted`. Later updates of the same skill no longer block on those exact findings, so you do not have to repeat `--force` on every `update --all`. Force Retry on the dashboard's **Updates** tab records them the same way, and both honor findings accepted from either one. `skillshare audit --respect-accepted` and the dashboard's **Audit** page honor them too, and the Audit page can accept a single finding or take an acceptance back; see [audit — Accepted findings](/docs/reference/commands/audit#accepted-findings).

```
  1 previously accepted finding skipped
```

Acceptance keys ignore line numbers and include the rule, file, matched text, and any detector-specific evidence. For `whitespace-padding`, changed padded content produces a new key; density findings use all eligible file content as evidence. New findings or changed evidence block again. This suits skills that legitimately quote attack strings as examples (security scanners, red-team docs) while still catching new payloads in later versions.

You can override threshold per command with `--audit-threshold`, `--threshold`, or `-T`:

```bash
skillshare update _team-skills --threshold high
skillshare update --all -T h
```

## File Change Summary (`--diff`)

Use `--diff` to see a file-level change summary after each update:

```bash
skillshare update team-skills --diff
skillshare update --all --diff
```

For **tracked repositories**, the diff uses `git diff` and includes line-level statistics:

```
Files changed
  ~ SKILL.md (+12 -3)
  + scripts/deploy.sh (+45 -0)
  - old-helper.sh (+0 -22)
  ~ utils/format.md (+5 -2)
```

For **regular skills** (installed from a remote source), the diff compares file hashes before and after the reinstall:

```
Files changed
  ~ SKILL.md
  + new-helper.sh
```

Markers: `+` added, `-` deleted, `~` modified. Shows up to 20 files; additional files are summarized as "... and N more file(s)".

## Handling Conflicts

If a tracked repo has uncommitted changes:

```bash
# Option 1: Commit your changes first
cd ~/.config/skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update _team-skills

# Option 2: Discard and force update
skillshare update _team-skills --force
```

`--merge` does not apply here: a repo with changes of its own is left as it is and `update` says so, also with `--all`. `--force` discards every uncommitted change in the repo and also lets audit findings through. It keeps commits you made in the repo and have not pushed, and merges upstream into them, as `update` does without it. If both changed the same lines, `update` changes nothing, names the files, and exits with an error, also with `--all`; merge them with git in the checkout. Without such commits, `--force` moves the repo to upstream even when upstream rewrote its history.

Uncommitted changes that already are the upstream files do not stop the update. This happens when a file sync such as Syncthing carries the repo's files to another machine but not its `.git`. `update` fetches and compares the whole checkout with upstream. If every file matches, nothing is staged, and the checkout has no commits of its own, it audits the new commit, moves the branch to it without writing any file, and reports the repo as updated. Otherwise the refusal lists your own changes first and marks the rest `(already matches upstream)`. `--dry-run` does not fetch, so it reports such a repo as having uncommitted changes. If the audit blocks, the files stay in the checkout, because the other tool put them there.

If skillshare cannot read the repo's git status, the update fails for that repo with `failed to check git status`; `--force` skips the check.

A tracked repo records the branch it was cloned on: the one named with `--branch`, or the remote's default branch. When its checkout is on another branch or a detached HEAD, `update` does not pull, because the pull would merge upstream into the branch you have checked out. It skips the repo with the reason, such as `checked out feature, tracking main`, and exits with an error. This holds with `--all` and with `--force`, and `--dry-run` reports the repo the same way. Switch back and update again:

```bash
cd ~/.config/skillshare/skills/_team-skills
git switch main
skillshare update _team-skills
```

`install --track --update` refuses the repo the same way, the dashboard's **Updates** tab skips it with the same reason, and [`check`](./check.md) reports it as an error. The dashboard's tracked repositories list shows the branch each repo records and marks such a repo **On another branch**. A repo whose metadata records no branch keeps following the branch it has checked out.

A skill installed from a repository is protected the same way. When its files no longer match the ones recorded at install time, `update` skips it and reports `local changes since install`; `skillshare check` lists it as modified, and `skillshare check <name> --diff` shows what you changed. Copy your edits elsewhere if you want to keep them, then discard them:

```bash
skillshare update my-skill --force
```

When you specify `-g` or `-p`, the commands suggested by `update` and `check` keep that scope. Inside a project, use `skillshare update my-skill --force -g` to discard only the global edits. Omitting `-g` would discard the project edits instead.

To keep your edits and take the upstream changes as well, use `--merge` instead; see [Merging upstream changes](#merging-upstream-changes).

On the dashboard's **Updates** tab, the skill shows **Modified locally** and a **View changes** button that shows its changes and offers **Merge** or **Force overwrite local edits**; you can also tick **Force overwrite local edits** before updating it, or use **Merge** or **Force Retry** on the skipped row. Updating it from the skill's own page shows the changes and offers **Merge** beside discarding them. `update --dry-run` reports the skill as one it would skip, whether you name it or use `--all`. It does not check upstream, so the preview cannot tell which of the other skills changed or were deleted there. A modified skill that was also deleted upstream is kept until you add `--force`, even with `--prune`.

`update` and `install --force` refuse to replace a skill whose folder contains another separately installed skill, because replacing the folder would delete it. If a plugin unpacked the inner skill, unpack the plugin again with a different `--into`, then use `skillshare move` on any edited copy left behind. If the inner folder is a tracked repo, push or copy your changes in it, uninstall it, and install it again outside the skill. Otherwise move the inner skill out with `skillshare move`.

An agent edited since install is protected as well. When a newer version would overwrite the edits, the update is skipped: `skillshare check agents` reports the agent with `update available upstream`, and `update agents` lists it under **Modified locally**. Merge with `skillshare update agents <name> --merge`, or on the dashboard use **Merge** or **Force Retry** on the skipped row, or update from the agent's own page. An agent installed from a local folder has no recorded version to merge from: to replace your edits, run `skillshare update agents <name> --force`, or use **Force Retry** on the dashboard. `update agents --force` puts the upstream version back, also when upstream has not changed.

Use `skillshare update agents <name> --force --dry-run` to preview which edits would be discarded. Git resets the whole tracked repository, so the command refuses to proceed if tracked files outside the selection have uncommitted changes. Commit or stash those changes first. The update also stops if it would overwrite an untracked file, including one ignored by Git.

### Merging upstream changes {#merging-upstream-changes}

`--merge` combines your edits with upstream's instead of choosing one. It fetches the commit the skill or agent was installed at and uses it as the base of a 3-way merge, file by file, like `git merge`:

```text
$ skillshare update my-skill --merge
✓ Update    my-skill · merged local changes · from github.com/team/skills/my-skill
```

- A file only you changed keeps your version, a file only upstream changed takes upstream's, and a file both changed is merged line by line.
- When both sides changed the same lines, deleted a file the other side changed, or changed the same binary file, nothing is written. The skill stays as it was, `update` lists the conflicting files and exits with an error, and you can resolve it by hand or discard your edits with `--force`.
- After a clean merge the skill still differs from what upstream published, so it stays **modified**: a plain `update` keeps skipping it, and the next `update --merge` merges from the new version.
- When upstream changed nothing in the skill, the files are left alone and the skill is reported as up to date.
- Only files take part. A symlink to a directory or an empty directory you added to the skill is not kept, as with any update.
- A skill with no local changes is updated normally. `--merge` does not apply to tracked repositories (`_repo`): commit your changes there and let `git pull` merge them.

`update --all --merge` and `update --group <name> --merge` merge every modified skill and update the rest; the ones that conflict are listed under **Not merged**. `--merge` needs the installed commit to rebuild the base: a skill whose recorded files cannot be reproduced from it fails with `cannot rebuild the installed version to merge against`. A skill behind a [followed source link](../targets/configuration.md#follow_source_links) is your own checkout; merge there with git.

## After Updating

Run `skillshare sync` to distribute changes to all targets:

```bash
skillshare update --all --diff   # Update with file-level change summary
skillshare sync
```

## Project Mode

Update skills and tracked repos in the project:

```bash
skillshare update pdf -p              # Update single skill (reinstall)
skillshare update a b c -p            # Update multiple skills
skillshare update --group frontend -p # Update all in a group
skillshare update team-skills -p      # Update tracked repo (git pull)
skillshare update --all -p            # Update everything
skillshare update --all -p --dry-run  # Preview
skillshare update --all -p --diff     # Update with file change summary
skillshare update --all -p --skip-audit  # Skip security audit gate
```

### How It Works

| Type | Method | Detected by |
|------|--------|-------------|
| **Tracked repo** (`_repo`) | `git pull` | `_`-prefixed folder with a `.git/` directory |
| **Remote skill** (with metadata) | Reinstall from source when upstream changed | Listed in `.metadata.json` |
| **Local-path install** | Re-copy from the recorded path | Listed in `.metadata.json` with `type: local` |
| **Local skill** | Skipped | Not listed in `.metadata.json` |

The `_` prefix is optional, on the last path segment too — `skillshare update team-skills -p` auto-detects `_team-skills`, and `skillshare update devops/team-skills -p` finds a repo installed with `--into devops` at `devops/_team-skills`.

### Lockfile

`update -p` is how a pinned commit moves forward. Each skill or tracked repo that lands on a new commit gets its entry in `.skillshare/skills.lock.json` rewritten; skills that did not change keep their pin. Commit the lockfile so teammates get the same commit on their next `skillshare install -p`. See [Lockfile](/docs/understand/project-skills#lockfile).

`update agents --all -p` does the same for agents in `.skillshare/agents.lock.json`: see [Share project agents with your team](/docs/understand/agents#share-project-agents).

### Handling Conflicts

Tracked repos with uncommitted changes are blocked by default, unless every file already matches upstream, as in global mode:

```bash
# Option 1: Commit changes first
cd .skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update team-skills -p

# Option 2: Discard and force update
skillshare update team-skills -p --force
```

If skillshare cannot read the repo's git status, the update fails for that repo with `failed to check git status`; `--force` skips the check.

A tracked repo checked out on another branch than the one it records is skipped, as in [global mode](#handling-conflicts).

### Typical Workflow

```bash
skillshare update --all -p
skillshare sync
git add .skillshare/ && git commit -m "Update remote skills"
```

## See Also

- [install](/docs/reference/commands/install) — Install skills
- [upgrade](/docs/reference/commands/upgrade) — Upgrade CLI and built-in skill
- [sync](/docs/reference/commands/sync) — Sync to targets
- [Project Skills](/docs/understand/project-skills) — Project mode concepts
