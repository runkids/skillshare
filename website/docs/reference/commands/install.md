---
sidebar_position: 3
description: Reference for skillshare install, which adds skills from GitHub repos, git URLs or local paths, covering source formats, discovery mode, selective install, install from config and duplicate detection.
---

# install

Add skills from GitHub repos, git URLs, or local paths.

Tracked repositories report `Found N skills, M variants` when agent-specific copies
represent fewer logical skills. All physical variants remain installed in the source;
merge and copy sync select the matching agent's instructions.

## Overview

```mermaid
flowchart TD
    INSTALL["install"] --> SOURCE["source"]
    SOURCE --> SYNC1["sync"] --> TARGETS["targets"]
    SOURCE --> UPDATE["update"]
    SOURCE --> UNINSTALL["uninstall"] --> SYNC2["sync"] --> REMOVED["removed from targets"]
```

## When to Use

- Add a new skill from GitHub, GitLab, Bitbucket, Azure DevOps, or a local path
- Install an organization's shared skill repository (with `--track`)
- Re-install or update an existing skill (with `--update` or `--force`)

---

## Quick Examples

```bash
# From GitHub (shorthand)
skillshare install anthropics/skills/skills/pdf

# Browse available skills in a repo
skillshare install anthropics/skills

# From local path
skillshare install ~/Downloads/my-skill

# As tracked repo (for team sharing)
skillshare install github.com/team/skills --track

# Install into a subdirectory (organize by category)
skillshare install ~/my-skill --into frontend

# Install all skills from config (no arguments)
skillshare install
```

## Source Formats

### HTTPS Archives {#https-zip-archives}

```bash
skillshare install https://host/pack.zip -s brief --into legal
```

The URL's path must end in `.zip`, `.tar`, `.tar.gz` or `.tgz`; the downloaded bytes decide the format, so a URL may use either extension for either format. Archives go through the usual skill discovery, selection (`-s`, `--name`, `--into`) and security audit. Downloads are limited to 10 MiB and extraction to 25 MiB and 1,000 entries; [environment variables](../appendix/environment-variables.md#archive-limits) raise these limits. Archives with unsafe paths, links or `.git` entries are rejected. A default name taken from the URL or an archive member becomes a valid skill name (`brief-1.0.0` becomes `brief-1-0-0`).

Metadata keeps the URL, the selected member as `#skill=<path>` and a hash of the files it installed. [`check`](./check.md) and [`update`](./update.md) compare it with the same hash of the member's files in a fresh download, so a repacked archive or a change to another member is not an update. Archive sources install skills only, without Git tracking or refs; a version published under a new filename is installed from its new URL.

A URL with a query (`?…`), such as a signed download link, can carry a token, so it is never written to metadata or project config. The skill still installs, with a warning, as an unmanaged copy: any earlier record or project config entry for that path is removed, `check` and `update` skip it, and the dashboard will not save such a URL as a skill's source. To update it, install the URL again with `--force` and the same `--name` and `--into`.

### Skills That Come With a CLI {#cli-skills}

Some CLIs and apps ship their own skills and have a command that installs them. Give Skillshare that command:

```bash
skillshare install --from-command "yaak agent install"
```

Skillshare runs the command with a temporary home folder, then audits the skills it wrote there and copies them to your source. [`update`](./update.md#cli-skills) runs the same command again, so you do not have to remember it. `-s`, `--name` and `--into` work as for other sources; `--track`, `--branch` and agents do not.

- **Approval stays on this computer.** Typing the command approves it here. On another computer, Skillshare shows the command and asks before it runs; without a terminal or with `--json` it refuses. A changed command has to be approved again. Approvals are kept in `~/.local/state/skillshare/approved-commands.json`, and removed when no installed skill uses the command any more, for example after you uninstall its last skill or switch to a new command. To withdraw one sooner, remove its entry from that list; delete the file to withdraw all of them.
- **One command, without a shell.** Pipes, variables and redirects are rejected, and the command has two minutes. It gets `PATH` and your language settings, but none of your other environment variables.
- **Use it only with programs you trust.** The temporary home folder is not a sandbox: a program that ignores `HOME` can still write to your own files.
- **Keep passwords and tokens out of the command.** It is saved as plain text in `.metadata.json` and, in a project, in `.skillshare/config.yaml`.

When a CLI renames its install command, run `skillshare install --from-command "<new command>"`. It replaces the skill the old command installed without `--force`, and the previous copy goes to the [trash](./trash.md). For a skill in a folder or under another name, add its `--into`, `-s` and `--name` too; a failed `update` prints the whole command.

`install -p --frozen` cannot install these skills, because a command has no commit to pin.

### GitHub Shorthand

Use `owner/repo` format — automatically expands to `github.com/owner/repo`:

```bash
skillshare install anthropics/skills                    # Browse mode
skillshare install anthropics/skills/skills/pdf         # Direct install
skillshare install ComposioHQ/awesome-claude-skills     # Another repo
```

### GitLab / Bitbucket / Other Hosts

Use `domain/owner/repo` format for non-GitHub hosts:

```bash
skillshare install gitlab.com/user/repo                 # GitLab
skillshare install bitbucket.org/team/skills            # Bitbucket
skillshare install git.company.com/team/skills          # Self-hosted
```

Full URLs and SSH also work:

```bash
skillshare install https://gitlab.com/user/repo.git
skillshare install git@gitlab.com:user/repo.git
```

:::tip Self-managed GitLab on custom domains
Hosts containing `gitlab` or `jihulab` in the name are automatically detected with nested subgroup support. For other self-managed GitLab instances on custom domains (e.g., `git.company.com`), add the hostname to [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts) in your config so skillshare treats the full URL path as the repository. Without config, you can append `.git` as a workaround: `git.company.com/team/frontend/ui.git`.
:::

### Azure DevOps

Use the `ado:` shorthand or full Azure DevOps URLs:

```bash
# Shorthand (ado:org/project/repo)
skillshare install ado:myorg/myproject/myrepo
skillshare install ado:myorg/myproject/myrepo/skills/react    # With subdir

# Full HTTPS URL
skillshare install https://dev.azure.com/myorg/myproject/_git/myrepo

# Legacy format (auto-normalized)
skillshare install https://myorg.visualstudio.com/myproject/_git/myrepo

# SSH
skillshare install git@ssh.dev.azure.com:v3/myorg/myproject/myrepo
```

## Discovery Mode (Browse Skills)

When you don't specify a path, skillshare clones the repo, scans for skills, and presents an interactive picker:

```bash
skillshare install anthropics/skills
```

```text
$ skillshare install anthropics/skills
✓ Source    github.com/anthropics/skills
  Found     20 skills

? Install which skills?
› ○ academy-guide        Complete terms in LICENSE.txt
  ○ algorithmic-art      Complete terms in LICENSE.txt
  ○ brand-guidelines     Complete terms in LICENSE.txt
  ○ canvas-design        Complete terms in LICENSE.txt
  ○ claude-api           Complete terms in LICENSE.txt
  ○ discernment-nudge
  ○ doc-coauthoring
  ○ docx                 Proprietary. LICENSE.txt has complete terms
  …

  ↑↓ move · space toggle · ctrl+a all · enter confirm · / filter · esc cancel
```

Discovery scans all directories for `SKILL.md` files except `.git` and target directories such as `.claude/` and `.agents/`, which usually hold copies of the repository's skills. Other hidden directories like `.curated/` or `.system/` are scanned, so their skills are discovered automatically. A repository with no other skills has its root `.agents/skills/` scanned instead. Discovery also follows links to folders inside the repository, except into `.git` or from inside a skill folder, where a link is part of that skill. A skill reachable both directly and through a link is listed once, under its direct path. `--track` installs do not follow these links, matching what `sync` sees. When multiple skills are found, the prompt lists skills from the same folder together and shows each one's description and folder; press `/` to narrow a long list.

The `.agents/skills/` fallback requires both `.agents` and `skills` to be real directories, not symlinks or junctions, even with `follow_source_links: true`. An intentionally followed repository root remains supported. Discovered agent installs and updates reject intermediate or final destination links; audits run before publication, and a blocked audit leaves existing agent contents unchanged. When a symlink in a skill, agent or tracked repository from a Git source leads outside the repository or into its `.git` folder, install and update stop with an error and leave nothing from that repository or commit installed, so a repository cannot copy a file from elsewhere on your machine into a skill or a copy-mode target. A link to another file or folder in the same repository is copied as that file or folder, also when you install a single folder of the repository. A folder reached through a second link, or a link back into a folder being copied, stops the install with an error.

If the repository contains a `.skillignore` file at its root, matching skills are automatically excluded from discovery. See [.skillignore](#skillignore) below.

If a skill's `SKILL.md` includes a `license:` frontmatter field, the license is shown in the selection prompt (e.g., `my-skill (MIT)`) and in the confirmation screen for single-skill installs.

**Tip**: Use `--dry-run` to preview without installing:
```bash
skillshare install anthropics/skills --dry-run
```

## Selective Install (Non-Interactive)

Pick specific skills from a multi-skill repo without prompts. The `--skill` flag supports **fuzzy matching** and **glob patterns** — if an exact name isn't found, it tries glob matching (`*`, `?`, `[...]`), then falls back to the closest substring match, and last to the path of a skill relative to the source:

```bash
# Install specific skills by name (exact or fuzzy)
skillshare install anthropics/skills -s pdf,commit

# Install skills matching a glob pattern
skillshare install anthropics/skills -s "core-*"

# Install the skill at a path relative to the source, for example when two share a name
skillshare install anthropics/skills -s skills/pdf

# Install all discovered skills
skillshare install anthropics/skills --all

# Auto-accept (same as --all for multi-skill repos)
skillshare install anthropics/skills -y

# Combine with other flags
skillshare install anthropics/skills -s pdf --dry-run
skillshare install anthropics/skills --all -p
```

Glob matching is case-insensitive: `"Core-*"` matches `core-auth`, `CORE-DB`, etc.

When several skills of the source share a name, `-s` lists their paths and installs none of them; pass the path of the one you want, or `.` for the skill at the root of the source. If the name is also one of those paths, such as `pdf` for a top-level `pdf/` folder, that skill is installed. From a Git source, `--all` and glob patterns install one of them and print the command that adds another; with `--update`, or from a ZIP, they stop instead.

:::tip Shell glob protection
Always quote glob patterns (`"core-*"`) to prevent your shell from expanding `*` into file names in the current directory.
:::

Useful for CI/CD pipelines and scripted workflows.

## Direct Install (Specific Path)

Provide the full path to install immediately:

```bash
# GitHub with subdirectory
skillshare install anthropics/skills/skills/pdf
skillshare install google-gemini/gemini-cli/packages/core/src/skills/builtin/skill-creator

# Fuzzy subdirectory — if exact path doesn't exist, matches by skill name
skillshare install runkids/my-skills/vue-best-practices

# Full URL
skillshare install github.com/user/repo/path/to/skill

# SSH URL
skillshare install git@github.com:user/repo.git

# SSH URL with subdirectory (use // separator)
skillshare install git@github.com:user/repo.git//path/to/skill

# Local path
skillshare install ~/Downloads/my-skill
skillshare install /absolute/path/to/skill
```

A local path is copied into the source directory. In global mode, a relative path such as `./my-skill` is recorded as an absolute path, so `update` and [`check`](./check.md#local-path-installs) find it from any directory. In project mode it is recorded as written, because `.skillshare/config.yaml` is shared across machines. A folder without a skill, for example a mistyped path, is refused and nothing is copied. Skills inside tool folders such as `.claude` do not count. A skill copied into a project from an absolute path is not recorded in `config.yaml`, since teammates do not have that folder: commit the skill's files instead. With `--track`, or when the skills folder is outside the project, it is recorded anyway, and the install warns that teammates cannot get it.

:::tip Fuzzy subdirectory resolution
When specifying a subdirectory path like `owner/repo/skill-name`, if the exact path doesn't exist in the repo, skillshare scans all `SKILL.md` files and matches by directory basename. If multiple skills share the same name, an ambiguity error is shown with full paths so you can specify the exact one.
:::

:::note Git submodules are not fetched
skillshare does not fetch git submodules. Installing a path that is a submodule, or lies inside one, fails with an error that names the submodule, its pinned commit, and its upstream URL; install from that upstream repository instead, or copy the files into the hub. When you browse a whole repository, `install`, `--track` and `update` warn about each submodule they skip.
:::

## Install from Config (No Arguments) {#install-from-config-no-arguments}

When run without a source argument, `skillshare install` reads the recorded remote skill metadata (global mode) or the project `skills:` manifest (project mode) and installs all remote skills that don't already exist locally. It also installs missing agents: the [recorded agents](#recorded-agents) in global mode, and the [`agents:` list](/docs/understand/agents#share-project-agents) in a project:

```bash
# Global — reads ~/.config/skillshare/skills/.metadata.json and agents/.metadata.json
skillshare install

# Project — reads .skillshare/config.yaml
skillshare install -p
```

This makes the recorded metadata/manifest a **portable skill setup** — share it to reproduce the same skills on any machine:

```bash
# New machine setup
skillshare install       # Rehydrates remote skills and tracked repos from metadata
skillshare sync          # Sync to targets

# New team member onboarding
git clone github.com/team/project && cd project
skillshare install -p    # Install the remote skills and agents of the project config
skillshare sync
```

Skills with `tracked: true` are cloned with full git history (same as `--track`), so `skillshare update` works correctly. Skills already present on disk are skipped unless a project lock pin has changed or a tracked repo's folder [has no `.git`](/docs/understand/tracked-repositories#files-without-git). Even then, a skill you edited, a repo with commits of your own, and a folder without an install record, such as a skill you wrote, are only replaced with `--force`; see [Lockfile](/docs/understand/project-skills#lockfile). In a project, a skill that a teammate moved in the config [moves on your machine too](/docs/understand/project-skills#teammate-moves) instead of being installed again. This is the recovery command to run after a fresh clone when tracked repo directories were gitignored and are missing locally. With `--json`, existing copies are skipped even when the project lock points to a different commit; add `--force` to follow that pin. Skills that moved are listed in `moved`, and each is also in `skills`, `skipped` or `failed`; `warnings` says when a move changed whether a skill is enabled.

### Recorded agents {#recorded-agents}

In global mode, agents and tracked agent repos that you installed are recorded in `.metadata.json` in the agents source (`~/.config/skillshare/agents/` by default), and `skillshare install -g` installs the ones that are missing, each from its recorded source and branch. It never replaces a file or folder that is there. An agent you deleted by hand comes back; to remove it for good, run `skillshare uninstall agents <name> -g`, which also works after its files are gone.

A tracked agent repo installed by an earlier version has no record yet. The next `skillshare update agents --all -g` or `skillshare install -g` adds it, except for a repo installed from a subfolder: install that one again to record it.

An agent that cannot be installed is listed, and in `failed` with `--json`. The command exits non-zero when none of the recorded agents is in place and no skills are recorded, or when every skill fails.

The record reaches another machine when that file does. `skillshare push` and `pull` carry the skills source by default, so set [`git_root`](/docs/reference/targets/configuration#git-root) to `agents` or `root` for them to carry it. A project lists its agents in `config.yaml` instead: see [Share project agents with your team](/docs/understand/agents#share-project-agents). A single agent's source is recorded as you typed it, like a skill's, because updates use it: for a private repository, use SSH or [an environment variable](#private-repositories) instead of a token in the URL.

A skill that could not be installed, for example because its source was unreachable, stays in the project config or the global records, so running `skillshare install` again retries it. Installing or moving another skill does not take it off that list. In global mode, a skill you decline at the audit prompt loses its record; leaving the prompt with Esc or Ctrl-C keeps it. To stop installing a skill whose source is gone, run [`skillshare uninstall <name>`](./uninstall.md#skills-without-a-folder).

:::tip push/pull vs install from config
`push`/`pull` syncs actual skill **files** via git. `install` from config re-downloads from **source URLs**. They're complementary — see [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync#alternative-install-from-config) for when to use which.
:::

When using no-arg install, `--name`, `--into`, `--track`, `--skill`, `--exclude`, `--all`, `--yes`, and `--update` are not supported (they require a source argument). `--dry-run`, `--force`, `--skip-audit`, and threshold overrides (`--audit-threshold` / `--threshold` / `-T`) work as expected. In a project, `--dry-run` does not fetch: when a tracked repository, or a skill with its own `.git`, has local commits, it only warns that the move to the locked commit may be refused.

### Frozen install for CI {#frozen-install}

With `-p`, `--frozen` turns the no-argument install into a check against `.skillshare/skills.lock.json`. It never writes the lockfile or `config.yaml`. The install fails with exit code 1 when a remote skill in `config.yaml`:

- has no lock entry, or its entry was made for another source;
- has an entry without a full commit SHA, so it cannot be verified;
- is installed at another commit. `--frozen` never moves an installed copy, so run `skillshare install -p` to bring it to the locked commit;
- has the name of a folder without an install record, such as a skill you wrote. Rename the folder, or replace it with `skillshare install -p --force`. For a tracked repo missing `.git`, `install -p` compares files with the pinned commit even without `.metadata.json`. If they match, it restores only `.git`. If they differ, even `--force` leaves the folder untouched.
- has local changes: files that differ from the locked `tree_hash` or from what was installed, or uncommitted changes in a tracked repository checkout.

A lock that cannot be relied on fails before anything is installed. Only skills that are missing are installed at their locked commit, with the audit as usual, so a fresh CI checkout passes. Skills with a local path source are not locked and are shown as such. If one cannot be installed, the command also exits 1 and reports it separately from lock mismatches.

If `config.yaml` has no `skills:` list but the local install record names remote skills that are not installed, `install -p` writes the list back (commit it), and `--frozen` fails.

Tracked agent repos are checked the same way against `.skillshare/agents.lock.json`: each has to be at its locked commit without uncommitted changes. An agent file that is there is not checked, because the project's own commit already says which version it is. Agents that are missing are installed at their locked commit.

```bash
skillshare install -p --frozen
skillshare check -p --exit-code
```

The first command fails the job when the lock and the config disagree. The second fails it when upstream has commits the lock does not have yet. `--frozen` cannot be combined with a source argument, `--dry-run` or `--force`, and it fails instead of creating `.skillshare/config.yaml` when the project has none. It works only in project mode (`-p`, or run inside the project, since global mode has no lockfile). It is never turned on automatically.

With `--json`, `failed` also lists skills that mismatch or fail to install, and a `frozen` array lists `{name, status, commit}` per skill, and per agent with `"kind": "agent"`. `status` is `match`, `local`, `not_locked`, `source_differs`, `no_commit`, `commit_differs`, `tree_differs`, or `install_failed`.

## Project Mode

Install skills into a project's `.skillshare/skills/` directory:

```bash
# Install a skill into the project
skillshare install anthropics/skills/skills/pdf -p

# Install into a subdirectory within the project
skillshare install anthropics/skills -s pdf --into tools -p
# → .skillshare/skills/tools/pdf/

# Install all remote skills from config (for new team members)
skillshare install -p
```

:::caution Don't install the project root into itself
In project mode, installing a local path that resolves to the project root (e.g. `skillshare install ./ -p`) is rejected — copying the root into its own `.skillshare/skills/` subtree would recurse into the destination. Point at a specific skill subdirectory instead:

```bash
skillshare install ./my-skill -p
```

This guard applies to both the CLI and the Web UI ([`skillshare ui`](./ui.md)).
:::

### How It Differs

| | Global | Project (`-p`) |
|---|---|---|
| Destination | `~/.config/skillshare/skills/` | `.skillshare/skills/` |
| `--track` | Supported | Supported |
| Config update | Auto-reconciles `config.yaml` `skills:` | Auto-reconciles `.skillshare/config.yaml` `skills:` |
| No-arg install | Installs all skills listed in config | Installs all skills listed in config |

Installing a skill again from another source or branch (after an uninstall, or over the existing copy with `--force`) replaces its entry in `.skillshare/config.yaml` and its pin in `skills.lock.json`, so teammates install from the new source. Other entries are never rewritten from this machine's install records.

Commands that change a project's installed skills or agents take turns: `install -p`, `update`, `uninstall`, `move`, `link`, `unlink`, `trash restore`, installs from `search`, plugin bundles and the same actions in the dashboard. This works as long as every run uses the same state directory (`XDG_STATE_HOME`) and, on macOS, spells the project path with the same upper and lower case. While one of them runs, another waits up to a minute (10 seconds in the dashboard) for it to finish, then stops without changing anything, with `another skillshare process is still changing this project; retry when it finishes`. (`plugin update --all` updates native plugins first and waits only for its bundles.) A command waiting at a prompt also holds the project, so answer or cancel the prompt to let the other one continue. `--dry-run` waits only when `.skillshare/config.yaml` is missing and ignored by Git (`init -p --config local`), because it then writes a new one. When the state directory cannot be used (not writable, as for a CI user without a home folder, or not an absolute path), the command goes on without waiting and prints a warning (with `--json`, `install` puts it in `warnings` and the others print it to stderr; the dashboard writes it to its log, and the trash screen does not show it): run one command at a time there.

**Tracked repos in project mode** work the same as global — the repo is cloned with `.git` preserved and added to `.skillshare/.gitignore` (which also ignores `.skillshare/logs/`, `.skillshare/trash/`, `.skillshare/backups/`, and the `.metadata.json` files by default). The `tracked: true` flag is auto-recorded in `.skillshare/config.yaml`:

```bash
skillshare install github.com/team/skills --track -p
skillshare sync
```

See [Project Setup](/docs/how-to/sharing/project-setup) for the full guide.

## Options

| Flag | Short | Description |
|------|-------|-------------|
| `--name <name>` | | Override installed name when exactly one skill is installed |
| `--into <dir>` | | Install into subdirectory (e.g. `--into frontend` or `--into frontend/react`) |
| `--force` | `-f` | Overwrite existing skill; override audit blocking from findings (not a failed scan) and cross-path duplicate check. If the new version fails to install or is blocked, the installed skill is kept. A skill whose folder contains another separately installed skill is refused |
| `--update` | `-u` | Update if exists (git pull or reinstall) |
| `--branch <ref>` | `-b` | Git branch, tag, or commit SHA to install from (default: remote default branch) |
| `--track` | `-t` | Keep `.git` for tracked repos. Cannot combine with `--all`, `--yes`, `--skill`, or `--agent`. |
| `--kind <skill\|agent>` | | Limit install to one resource kind |
| `--agent <names>` | `-a` | Select specific agents from a repo or local folder (comma-separated) |
| `--skill` | `-s` | Select specific skills from a multi-skill repo or local folder (comma-separated; supports glob patterns like `core-*` and paths relative to the source like `skills/pdf`). Rejects `--all` and `--yes`. |
| `--exclude` | | Skip specific skills during install (comma-separated; supports glob patterns like `test-*`) |
| `--all` | | Install all discovered skills without the selection prompt |
| `--yes` | `-y` | Auto-accept all prompts (CI/CD friendly). Audit findings are still asked about on a terminal |
| `--skip-audit` | | Skip security audit for this install |
| `--audit-threshold <t>`, `--threshold <t>` | `-T` | Override audit block threshold for this command (`critical|high|medium|low|info`; shorthand: `c|h|m|l|i`, plus `crit`, `med`) |
| `--audit-verbose` | | Show full audit findings per skill (default: compact summary) |
| `--project` | `-p` | Install into project `.skillshare/skills/` |
| `--global` | `-g` | Install into global `~/.config/skillshare/skills/` |
| `--dry-run` | `-n` | Preview only |
| `--frozen` | | With `-p` and no source argument: fail unless every remote skill matches `.skillshare/skills.lock.json` and every tracked agent repo `.skillshare/agents.lock.json`, and never write either ([Frozen install for CI](#frozen-install)) |
| `--from-command <command>` | | Install the skills a CLI ships by running its install command, and run it again on update ([Skills That Come With a CLI](#cli-skills)). Takes the place of a source argument |
| `--json` | | Output as noninteractive JSON; selects all when no `--skill`/`--agent` filter is given. Existing skills and agents require `--force` to overwrite; audit blocking still applies |

## JSON Output

```bash
skillshare install anthropics/skills --json
```

JSON output alone preserves existing skills and agents. Pass `--force` explicitly to overwrite them. The `skipped` array reports names skipped by duplicate checks; other conflicts return an `error` or appear in `failed`. The `skills` array contains installed names only. When the project cannot be found or created, such as `install -p --dry-run` in a folder with no project, the output is only `{"error": "..."}`.

For an explicit, untracked skill source, add `--dry-run --json` to read a `planned` array of `{name, path}` objects without installing. For Git sources, the dry-run output also includes `clone_url` (the resolved Git clone URL) and, when a branch or ref is resolved, `branch`. Names are the CLI's install names; Git paths are relative to the repository root (including any selected subdirectory), and a local skill uses `.`, or its path in the folder when picked with `--skill`. Agents the install would add are listed too, with `"kind": "agent"`. The plan follows discovery, `.skillignore`, and selection rules. Without a selection filter, JSON mode selects all skills. `skills` still reports only installed names and stays empty in a dry run. A discovered source with no selected skills returns `planned: []`; tracked and config-based installs do not provide this field. Existing destinations and cross-path duplicates do not block this read-only preview.

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "skills": ["pdf", "commit", "review"],
  "skipped": [],
  "failed": [],
  "duration": "2.345s"
}
```

When `--into` is used, the `into` field is included:

```bash
skillshare install anthropics/skills --json --into frontend
```

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "into": "frontend",
  "skills": ["pdf", "commit"],
  "skipped": [],
  "failed": [],
  "duration": "1.890s"
}
```

For agent-only installs, the JSON output still uses the `skills` array to report installed names:

```bash
skillshare install github.com/user/agents --kind agent --json
```

```json
{
  "source": "github.com/user/agents",
  "tracked": false,
  "dry_run": false,
  "skills": ["reviewer", "tutor"],
  "skipped": [],
  "failed": [],
  "duration": "1.234s"
}
```

When the install fails as a whole, for example when the security audit blocks a tracked repository, a single skill, or every skill from a source or from config, the command exits non-zero and the `error` field says why, naming each failed skill. When only some skills fail, they are listed in `failed` and the command exits 0. A config install exits non-zero when a skill's `group` cannot hold it (the group is a skill, is inside one, is a file or is inside a tracked repo), also with `--dry-run` and when other skills installed. When an install from a source is interrupted or cannot save its records, `failed` also lists the skills it did not reach, and the command exits non-zero. If any selected agent fails, the command exits non-zero and `error` names each failed agent, even when skills installed. Add `--force` to install despite audit findings. With `--frozen`, any mismatch or failed install exits 1 and its skills are listed in `failed`, even when others match.

```json
{
  "source": "github.com/user/evil-skills",
  "tracked": true,
  "dry_run": false,
  "skills": [],
  "skipped": [],
  "failed": [],
  "duration": "0.412s",
  "error": "blocked by security audit (use --force to override)"
}
```

## Duplicate Detection

skillshare automatically detects when you're about to install something that already exists:

### Same-repo reinstall

If a skill already exists and was installed from the **same repo**, skillshare skips it with a warning instead of failing:

```bash
skillshare install anthropics/skills/skills/pdf
# ✓ Installed pdf

skillshare install anthropics/skills/skills/pdf
# ⊘ pdf — already installed from same repo
```

Use `--update` to refresh, or `--force` to overwrite.

For individual Git and local-path skills with recorded file hashes, `install --update` checks for local edits, additions and deletions, including in `--dry-run`. Save those changes elsewhere before using `--force` to discard them.

For a skill, `--update` refreshes only what was installed from that source. If the folder it would write to, for example through `--name`, holds a skill you wrote yourself or one from elsewhere, the install fails; add `--force` to overwrite it. A folder of several skills that something was added to is replaced only by `--force` without `--update`.

Only the same skill of that repo is skipped. If another skill of the same repo would take the folder, for example through `--name`, the install fails as a conflict, as described [below](#conflict-with-different-repo).

`--update` on a tracked repo checked out off its recorded branch refuses to pull, as [`update`](./update.md#handling-conflicts) does.

`--update` on a tracked repo behind a [followed source link](../targets/configuration.md#follow_source_links) refuses to pull while that checkout has uncommitted changes. Commit or stash first.

### Cross-path duplicate

If a repo is already installed at one location and you try to install it at a **different** location, skillshare blocks the operation:

```bash
# First install (into a subdirectory)
skillshare install runkids/feature-radar --into feature-radar

# Later, forget about the first install
skillshare install runkids/feature-radar
# ✗ this repo is already installed at skills/feature-radar/scan (and 2 more)
#   Use 'skillshare update' to refresh, or reinstall with --force to allow duplicates
```

This prevents accidental duplicates across different paths. Use `--force` to allow it intentionally.

### Conflict with different repo

If the destination directory exists but was installed from a **different** repo, the error message includes the original source:

```bash
skillshare install owner/repo-b --name my-skill
# ✗ my-skill already exists (installed from https://github.com/owner/repo-a.git). To overwrite, run the same install again with --force ("Force overwrite" in the dashboard). --force replaces everything the install selects and accepts its audit findings; to replace only one, select it with -s <name> instead of --all or --yes.
```

Run your own command again with `--force` added, and keep its other options, such as `--name` and `--into`. `--force` applies to everything the command selects, and accepts their audit findings, so to replace only some skills, use `--skill` in place of `--all` or `--yes`. `--json` also selects everything unless you name them. With `--track`, it always replaces the whole repo.

If the name belongs to a folder that groups other skills, `--force` deletes that folder with every skill in it, so install under another name (`--name`) or into another folder (`--into`) instead.

### Folder without an install record

A folder can lack its install record, for example when the disk was full while the record was saved. Run the same install again: if the folder holds exactly the skill you are installing, only the record is added and the folder stays as it is. If anything differs, apart from files your system adds such as `.DS_Store`, the folder is kept and the install reports that it already exists.

## Common Scenarios

**Default install names:** Skills keep their directory name. If that name is the generic `skill` or `skills`, a valid `SKILL.md` frontmatter `name` is used instead, lowercased with spaces normalized to hyphens (for example, `MinerU Document Extractor` → `mineru-document-extractor`). Missing, invalid, or conflicting frontmatter names fall back to the directory name. `--name` overrides this default. Updates preserve existing install names, and `--track` keeps its existing repository naming.

**Install with custom name:**
```bash
skillshare install google-gemini/gemini-cli/.../skill-creator --name my-creator
# Installed as: ~/.config/skillshare/skills/my-creator/
```

`--name` only works when install resolves to a single skill.
In `--track` mode, custom names are stored as tracked repo directories (auto-prefixed with `_`) and must not contain path separators or `..`.
`--track` accepts a local path when that path is the root of a git repository (it is cloned like `file:///path`); for any other local folder, install it without `--track`. With `--track --force`, the existing tracked repo is replaced only after the new clone succeeds, so a failed reinstall keeps the old one; a local source (path or `file://` URL) that is, or lies inside, that tracked repo is refused. A tracked repo installed from a subdirectory holds only that subdirectory; tracking another subdirectory of the same repository is refused instead of skipped as already installed (see [Tracked Repositories](../../understand/tracked-repositories.md#installing-a-tracked-repo)).

```bash
# ✅ Single skill (works)
skillshare install comeonzhj/Auto-Redbook-Skills --name haha

# ❌ Multiple discovered skills (errors)
skillshare install anthropics/skills --name my-skill
```

**Force overwrite existing:**
```bash
skillshare install ~/my-skill --force
```

**Update existing skill:**
```bash
# By skill name (uses stored source)
skillshare install pdf --update

# By its path, when it is in a folder
skillshare install tools/docx --update

# By source URL
skillshare install anthropics/skills/skills/pdf --update
```

In project mode, `--update` keeps the installed alias when a relative and an absolute path refer to the same local source. Keep the same `--into` folder.

With `--update`, the path of an installed skill wins over the GitHub shorthand `owner/repo` that looks the same. To install from that repository, use its full URL, or name what you want with `--skill` or `--track`.

**Install into a subdirectory:**
```bash
# Organize by category
skillshare install ~/my-skill --into frontend
# → ~/.config/skillshare/skills/frontend/my-skill/

# Multi-level nesting
skillshare install anthropics/skills -s pdf --into frontend/react
# → ~/.config/skillshare/skills/frontend/react/pdf/

# After sync, target shows flat name: frontend__my-skill, frontend__react__pdf
```

See [Organizing Skills](/docs/how-to/daily-tasks/organizing-skills) for folder strategies.

**Install from a specific branch:**
```bash
# Regular install from a branch
skillshare install github.com/team/skills --branch develop --all

# Track a specific branch
skillshare install github.com/team/skills --track --branch frontend

# Same repo, different branches (use --name to avoid collision)
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

**Pin to a tag or commit SHA (reproducible installs):**
```bash
# Pin to a release tag
skillshare install github.com/team/skills --branch v1.2.0 --all

# Pin to an exact commit (full or abbreviated SHA)
skillshare install github.com/team/skills --branch 8f14e45fceea167a5a36dedd4bea2543ce848564 --all
```

A web URL pins the same way: `skillshare install github.com/team/skills/tree/v1.2.0/skills/foo` installs from tag `v1.2.0`. GitLab (`-/tree/<ref>/`) and Bitbucket (`src/<ref>/`) URLs work too. Branch names containing `/`, such as `tree/feature/x/skills/foo`, are matched against the remote's branches and tags. A ref the remote no longer has, such as `tree/master/` after a rename to `main`, fails the install instead of falling back to the default branch. `tree/HEAD/` links, which GitHub uses for the default branch, install from the remote's default branch. An explicit `--branch` overrides the ref in the URL.

In a project you usually do not need this: `.skillshare/skills.lock.json` already pins every remote skill to the commit it was installed from, and `skillshare update` moves the pin. See [Lockfile](/docs/understand/project-skills#lockfile).

The pinned ref is stored in skill metadata, so `skillshare update` reinstalls the same revision and `skillshare check` reports a SHA pin as up to date without contacting the remote. `--track` requires a branch: a tag or commit SHA leaves the clone detached with nothing for `skillshare update` to pull, so the install is rejected.

**Install team repo (tracked):**
```bash
skillshare install addyosmani/web-quality-skills --track --name team-skills
```

```text
$ skillshare install addyosmani/web-quality-skills --track --name team-skills
✓ Source    github.com/addyosmani/web-quality-skills
  Found     6 skills
  Skills    accessibility, best-practices, core-web-vitals, performance, seo, web-quality-audit
! Audit     63 findings: HIGH=1, MEDIUM=1, LOW=60, INFO=1 — findings detected, but none at/above block threshold (CRITICAL) · risk CRITICAL (100/100)
✓ Install   _team-skills → ~/.config/skillshare/skills/_team-skills · 1.9s

Next
  skillshare sync                 link them into your targets
  skillshare update _team-skills  update this repo later
```

## Private Repositories {#private-repositories}

### SSH (recommended)

SSH is the simplest method — if your SSH key is configured, it just works:

```bash
skillshare install git@github.com:org/private-skills.git --track
skillshare install git@gitlab.com:org/skills.git --track
skillshare install git@bitbucket.org:team/skills.git --track
skillshare install git@ssh.dev.azure.com:v3/org/project/skills --track

# With subdirectory
skillshare install git@github.com:org/skills.git//frontend-react
```

### HTTPS with Token

Set the appropriate environment variable and use a regular HTTPS URL. skillshare automatically detects the token and injects it during clone:

```bash
export GITHUB_TOKEN=ghp_your_token
skillshare install https://github.com/org/private-skills.git --track
```

| Platform | Env Var | Token Type |
|----------|---------|------------|
| `github.com` | `GITHUB_TOKEN` | Personal access token (`repo` scope) |
| `gitlab.com` | `GITLAB_TOKEN` | Personal access or CI job token |
| Bitbucket | `BITBUCKET_TOKEN` | Repository token, or app password (with `BITBUCKET_USERNAME`) |
| Azure DevOps | `AZURE_DEVOPS_TOKEN` | Personal Access Token (Code: Read scope) |
| Gitea | `GITEA_TOKEN` | Access token (repository: Read) |
| CNB | `CNB_TOKEN` | Access token with repository read permission |
| Any host | `SKILLSHARE_GIT_TOKEN` | Generic fallback |

Provider tokens are sent only over HTTPS on the default port (or 443): `github.com`, `gitlab.com`, `bitbucket.org`, `dev.azure.com`, `*.visualstudio.com`, `gitea.com`, and `cnb.cool`. Self-hosted Gitea/CNB requires an exact hostname in `gitea_hosts`/`cnb_hosts`, even if its name contains the provider name. For self-hosted GitHub/GitLab or other hosts, use a host-scoped Git credential helper, or set `SKILLSHARE_GIT_TOKEN` only for the intended invocation. That generic fallback can be sent to **any HTTPS source**; provider-looking names do not authorize provider tokens.

Platform-specific variables take priority over `SKILLSHARE_GIT_TOKEN`.

The token reaches git through a credential helper scoped to the host and port of the URL, so it never appears in process arguments such as `ps` output. While a token applies to a host and port, git does not ask your own credential helper or keychain for that address and stores nothing there.

Keep the token out of the URL itself. A project's `config.yaml` and `skills.lock.json`, and the index that [`hub index`](./hub.md) writes, leave out the login of a source URL, so teammates need their own access to the repository. The machine that installed with the login keeps it for updates, in the install record (`.metadata.json`) and in the clone of a tracked repo; `skillshare push` carries the global record. Up to v0.38.10 the project files and the index held the login too. Run `hub index` again for a clean index. Updates and `install -p` leave project entries that already hold a login as they are, since teammates may install with it: [`skillshare doctor -p`](./doctor.md) lists them. Take the login out of the URL in both files, and revoke a token that was committed. A machine that installed with it keeps using it until you install again from the URL without the login, with the same options, such as `--track` or `--into`, and `--force`, which discards local changes.

Official token documentation:
- GitHub: [Managing your personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)
- GitLab: [Token overview](https://docs.gitlab.com/security/tokens/)
- Bitbucket: [Access tokens](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)
- Azure DevOps: [Use Personal Access Tokens](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

For Bitbucket app passwords, also set your username:

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### CI/CD Examples

**GitHub Actions:**

```yaml
- name: Install shared skills
  env:
    GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
  run: skillshare install https://github.com/org/skills.git --track
```

**GitLab CI:**

```yaml
install-skills:
  script:
    - skillshare install https://gitlab.com/org/skills.git --track
  variables:
    GITLAB_TOKEN: $CI_JOB_TOKEN
```

**Bitbucket Pipelines:**

```yaml
- step:
    name: Install shared skills
    script:
      - skillshare install https://bitbucket.org/team/skills.git --track
    env:
      BITBUCKET_USERNAME: $BITBUCKET_USERNAME   # for app passwords
      BITBUCKET_TOKEN: $BITBUCKET_TOKEN
```

**Azure Pipelines:**

```yaml
- script: skillshare install https://dev.azure.com/org/project/_git/skills --track
  env:
    AZURE_DEVOPS_TOKEN: $(System.AccessToken)
```

## Security Scanning

Every skill is automatically scanned for security threats during installation:

- Findings at or above the block threshold **block installation**. The threshold is `audit.block_threshold`, else the level of `audit.profile`, else `CRITICAL`; a project takes what it does not set from the global config. On a terminal you are asked first: see [Interactive confirmation](#interactive-confirmation)
- If the scan cannot run (for example, `audit-rules.yaml` has an invalid regex), the install is blocked and removed. `--force` does not override this; fix the cause or use `--skip-audit`
- Lower findings are shown as warnings and include risk score context
- `audit.block_threshold` only controls block level; it does **not** disable scanning
- There is no config switch to always skip audit; use `--skip-audit` per command when needed
- You can override threshold per command with `--audit-threshold`, `--threshold`, or `-T`

Threshold config example:

```yaml
audit:
  block_threshold: HIGH
```

```bash
# Blocked — critical threat detected
skillshare install evil-skill
# → Installation blocked at active threshold. Use --force to override.

# Force install despite warnings
skillshare install suspicious-skill --force

# Skip scan entirely (use with caution)
skillshare install suspicious-skill --skip-audit

# Per-command threshold override (same meaning)
skillshare install suspicious-skill --audit-threshold high
skillshare install suspicious-skill --threshold high
skillshare install suspicious-skill -T h
```

Use `--force` to override block decisions from findings, or `--skip-audit` to bypass scanning entirely. See [audit](/docs/reference/commands/audit) for scanning details.

### Interactive confirmation {#interactive-confirmation}

On a terminal, a skill or agent whose findings reach the threshold is not blocked outright. `install` lists the findings and asks, with **No** as the default. This covers every skill of an `--all` or multi-skill install and an install from config:

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Destructive command in a shell snippet (SKILL.md:12)
? Install anyway?   Yes   No
```

- **Yes** installs the skill and records the accepted findings in `.metadata.json`, as `--force` does, so a later `skillshare update` does not block on those findings again
- **No** prints `Cancelled. Nothing was installed.` and writes nothing. A skill that was already installed stays as it was. The command reports it as blocked by the security audit and exits with a non-zero code

Without a terminal, and with `--json`, nothing is asked: the install is blocked and the command exits with a non-zero code, as before. `--force` and `--skip-audit` keep their meaning. A scan that cannot run is never offered for confirmation. `--yes` only selects every skill; it does not answer this question. Tracked repositories installed with `--track` are not asked; they stay blocked unless you use `--force`. A checkout moved to the commit pinned in the lock file is asked the same way, except with `--frozen`, which never asks.

The install decision uses **finding severity vs threshold**. Risk score/label is reported for context and does not by itself block installs. By default, audit findings are shown as a compact summary (grouped by severity and message). Use `--audit-verbose` to see the full list.

### Tracked Repo Audit Gate (`--track`)

Tracked repos use the same threshold model, but the scan scope and failure handling are stricter:

- Fresh `--track` install scans the **entire cloned repository** (not just one skill folder)
- Findings at/above threshold block install unless `--force` is used
- A scan that cannot run also blocks install, even with `--force`
- On blocked fresh install, skillshare automatically removes the cloned repo from source
- If automatic cleanup fails, install returns an explicit error and tells you to remove the path manually

Tracked repo updates through install (`skillshare install <repo> --track --update`) use the same isolated-candidate audit gate:

- Pull and audit happen in a temporary checkout, not the active source directory
- Rejection or a scan error leaves the active checkout and metadata unchanged
- Approval publishes the exact audited commit without another upstream pull
- `--force` can override findings, but cannot override a scan error

### `--force` vs `--skip-audit`

Both can unblock installation, but they do different things:

| Flag | Audit execution | What happens |
|------|------------------|--------------|
| `--force` | Audit still runs | Findings are still generated/logged; install continues even if threshold is hit |
| `--skip-audit` | Audit is skipped | No scan is performed for this install |

Recommended usage:

- Prefer `--force` when you still want visibility into findings.
- Use `--skip-audit` only when you intentionally need to bypass scanning.
- If both are set, `--skip-audit` takes precedence in practice (scan is skipped).

## Excluding Skills {#excluding-skills}

### `--exclude` flag

Skip specific skills when installing from a multi-skill repo. Supports both exact names and **glob patterns**:

```bash
# Install all except specific skills
skillshare install anthropics/skills --all --exclude cli-sentry,delayed-command

# Exclude by glob pattern
skillshare install anthropics/skills --all --exclude "test-*"

# Works with -y too
skillshare install org/skills -y --exclude internal-tool

# Combine with --skill for fine-grained control
skillshare install org/skills -s pdf,commit,docs --exclude docs
```

When skills are excluded, a message shows what was skipped: `Excluded 2 skills: cli-sentry, delayed-command`.

`--exclude` takes names, not paths. With skills named `b[2]` and `b2`, `--exclude "b[2]"` skips only `b[2]`: an exact name wins over a pattern.

:::note Requires multi-skill discovery
`--exclude` only works when installing from a **git repo**, or a local folder with `--skill`, that contains multiple skills. It works with `--all`, `--yes`, `--skill`, and interactive selection modes. For direct installs (a local folder installed whole, or single-skill git URLs), `--exclude` is not applicable — a warning is shown if specified.
:::

### .skillignore {#skillignore}

Repository maintainers can create a `.skillignore` file at the repo root to hide skills from discovery. Users installing from the repo will never see these skills in the selection prompt.

```text title=".skillignore"
# Internal tooling — not for public use
validation-scripts
scaffold-template

# Exclude all test/eval skills
prompt-eval-*

# Exclude an entire group directory
internal-tools
```

**Real-world example** — [`runkids/my-skills`](https://github.com/runkids/my-skills) uses `.skillignore` to exclude non-skill directories and internal tooling:

```text title=".skillignore"
skillshare
feature-radar
```

Combined with `--exclude`, users can further narrow the selection:

```bash
skillshare install runkids/my-skills --exclude seo
```

**Format** — uses [gitignore syntax](https://git-scm.com/docs/gitignore):

| Pattern | Example | Behavior |
|---------|---------|----------|
| Exact name | `validation-scripts` | Matches a skill at that path |
| Group match | `feature-radar` | Matches **all** skills under `feature-radar/` |
| Precise path | `feature-radar/feature-radar` | Only that specific skill |
| `*` wildcard | `prompt-eval-*` | Matches one segment (does not cross `/`) |
| `**` | `**/temp` | Matches at any directory depth |
| `?` | `?.md` | Matches a single character |
| `[abc]` | `[Tt]est` | Character class |
| `!pattern` | `!important` | Negation — un-ignore a previously matched skill |
| `/pattern` | `/root-only` | Anchored to the `.skillignore` location |
| `pattern/` | `build/` | Directory-only match |
| `\#`, `\!` | `\#file` | Escaped literal characters |

Lines starting with `#` are comments. Empty lines are ignored.

**Recommended scenarios:**
- Publishing a multi-skill repository while hiding internal tools or work-in-progress skills
- Using a monorepo with grouped skill directories and excluding an entire group (for example, `internal-tools`)
- Enforcing maintainer-level visibility rules so all installers never discover certain skills

**Not a fit:**
- Direct local-path installs (these skip discovery)
- Single-skill direct installs (similar to `--exclude`, which is ignored for direct install paths)

`.skillignore` is applied during git repo discovery, so it affects all discovery-based install paths: `--all`, `--skill`, `--yes`, and interactive selection. It does **not** apply to direct local-path installs (which skip discovery entirely).

:::tip .skillignore scope
**Repo-level** `.skillignore` (in a repository root) controls which skills are discoverable when users install from your repo. After installation, tracked repos retain their `.skillignore` — it is also respected by `doctor`, `status`, `list`, `sync`, `audit`, `diff`, and `check`.

**Source-root** `.skillignore` (`~/.config/skillshare/skills/.skillignore`) applies globally to all skills — tracked and non-tracked. Use it to temporarily mute skills or exclude patterns (e.g., `draft-*`) without uninstalling.
:::

### `.skillignore` vs `--exclude`

| | `.skillignore` | `--exclude` |
|---|---|---|
| **Who controls it** | Repo maintainer | Installing user |
| **Where it lives** | `.skillignore` in repo root | CLI flag |
| **When it applies** | During discovery (before selection) | After discovery (before prompt) |
| **Scope** | All users installing from this repo | This install only |
| **Requires** | Git repo with multiple skills, or a local folder with `-s` | Git repo with multiple skills, or a local folder with `-s` |

## Agent Support

When installing a repository, skillshare auto-detects agents (standalone `.md` files) alongside skills:

- If the repo contains an `agents/` directory, `.md` files inside are discovered as agent candidates
- If the repo has both `skills/` and `agents/`, both are installed
- If the repo has only loose `.md` files at root (no `SKILL.md`), they are treated as agents

### Explicit agent flags

```bash
# Install only agents from a repo
skillshare install github.com/user/repo --kind agent

# Install specific agents by name (-a shorthand)
skillshare install github.com/user/repo -a tutor,reviewer

# Install one agent by its file path
skillshare install github.com/user/repo/agents/tutor.md

# Combine with project mode
skillshare install github.com/user/repo --kind agent -p
```

The `-a <name>` flag is the agent equivalent of `-s <name>` for skills. Agents are installed into `~/.config/skillshare/agents/` (global) or `.skillshare/agents/` (project). See [Agents](/docs/understand/agents) for the full concepts.

A path to one agent file installs only that agent and records the same source as `-a`, so later updates read the file's directory. It cannot be combined with `--track`.

A local folder is searched in the same way when you say what to take from it: `-s <names>`, `-a <names>` or `--kind agent` installs only those. Without one of them the whole folder is installed as one skill, also with `--all`. To track the agents of a local git repository instead, commit them and give its root folder with `--track --kind agent`. A repository that has no agents is refused there.

### Scoping skills vs agents in a mixed repo

When a repo contains both skills and agents, the filters control exactly what is installed:

| Flags | What gets installed |
|-------|---------------------|
| _(none)_ | All skills and all agents |
| `--all` / `--yes` | All skills and all agents |
| `-s <names>` | Only the named skills — **no agents** |
| `-s <names> -a <names>` | The named skills and the named agents |
| `-a <names>` | Only the named agents |
| `--kind agent` | Only agents — **no skills** |

```bash
# Install just one skill from a mixed repo — agents are NOT pulled in
skillshare install github.com/user/repo -s pdf

# Install one skill and one agent together
skillshare install github.com/user/repo -s pdf -a tutor
```

An unknown `-a` name fails the whole command up front — before any skill is installed — so automation never sees a half-completed install.

## After Installing

Always sync to distribute to targets:

```bash
skillshare install anthropics/skills/skills/pdf
skillshare sync  # ← Don't forget!
```

## See Also

- [list](/docs/reference/commands/list) — View installed skills
- [update](/docs/reference/commands/update) — Update skills or tracked repos
- [upgrade](/docs/reference/commands/upgrade) — Upgrade CLI and built-in skill
- [uninstall](/docs/reference/commands/uninstall) — Remove skills
- [sync](/docs/reference/commands/sync) — Sync skills to targets
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) — Organization sharing with tracked repos
