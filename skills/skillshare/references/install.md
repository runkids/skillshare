# Install, Update, Uninstall, Move & New

Use `-p` for project resources or `-g` for global resources. For native agent workflows,
see [native-agents.md](native-agents.md). These examples use skills unless specified otherwise.

## install

Install skills from local paths, Git repositories or HTTPS URLs whose path ends in
`.zip`, `.tar`, `.tar.gz` or `.tgz`. Archive skills use the normal discovery, selection and audit; `check` and
`update` compare the files each skill was installed with to its member in the archive. Archives support skills only,
without Git tracking or refs. A URL with a query is never recorded: the skill
installs with a warning as an unmanaged copy, `check` and `update` skip it, and
installing the URL again with `--force` and the same `--name`/`--into` updates it.

`install --from-command "<command>"` installs the skills a CLI ships, such as `"yaak agent install"`: the command
runs without a shell in a temporary home folder and `update` runs it again. Typing it approves it on this computer
only; ask the user before running a command they did not give you, and never put a token in it (it is saved as plain
text). `check` does not run it. When a CLI renames its command, run `install --from-command "<new command>"`; no
`--force` is needed and the old copy goes to the trash. `update` also offers a source for unrecorded skills of Orca,
Herdr, Herdr Core, Rex, Yaak, msgvault and roborev when that CLI is installed, but asks in a terminal: with
`--json` or without a terminal it only names them.

Skills normally keep their directory name. For generic `skill` or `skills` directories,
a valid `SKILL.md` frontmatter `name` is used, lowercased with spaces normalized to hyphens
(e.g. `MinerU Document Extractor` → `mineru-document-extractor`). Missing, invalid,
or conflicting frontmatter names fall back to the directory name. `--name` overrides the default; updates
preserve existing install names. Tracked repository naming is unchanged.

Discovery skips target directories such as `.claude/` and `.agents/`, which usually
hold copies of a repository's skills. A repository with no other skills has its
root `.agents/skills/` discovered instead. Discovery follows links to folders inside
the repository (not into `.git`, and not from inside a skill folder); a skill reached
both directly and through a link is listed once, under its direct path. `--track`
installs do not follow these links.

The `.agents/skills/` fallback requires both `.agents` and `skills` to be real directories, not symlinks or junctions, even with `follow_source_links: true`. An intentionally followed repository root remains supported. Discovered agent installs and updates reject intermediate or final destination links; audits run before publication, and a blocked audit leaves existing agent contents unchanged. When a symlink in a skill, agent or tracked repository from a Git source leads outside the repository or into its `.git` folder, install and update stop with an error and leave nothing from that repository or commit installed, so a repository cannot copy a file from elsewhere on your machine into a skill or a copy-mode target. A link to another file or folder in the same repository is copied as that file or folder, also when you install a single folder of the repository. A folder reached through a second link, or a link back into a folder being copied, stops the install with an error.

For an explicit, untracked skill source, `install <source> --dry-run --json`
returns `planned: [{name, path}]`: canonical install names and repository-relative
Git paths (including a selected subdirectory), or `.` for a local skill. Use this
instead of scanning for `SKILL.md` or guessing names. Discovery, `.skillignore`, and
selection rules apply; without a filter JSON mode selects all. `skills` remains
empty during dry-run, and existing destinations do not block the preview. An empty discovered selection returns `planned: []`;
tracked and config-based installs omit the field. Check the exit status as well
as `error`, including when consuming JSON from older CLIs.

With `--json`, existing copies are skipped even when the project lock points to a different commit; add `--force` to follow that pin.

### Source Formats

```bash
# GitHub shorthand
user/repo                     # Browse repo for skills
user/repo/path/to/skill       # Direct path
user/repo/skill-name          # Fuzzy resolve (finds nested skill by name)

# GitLab / Bitbucket / other hosts
gitlab.com/user/repo          # GitLab shorthand
bitbucket.org/team/skills     # Bitbucket shorthand
git.company.com/team/skills   # Self-hosted

# Full URLs
github.com/user/repo          # Discovers skills in repo
github.com/user/repo/path     # Direct subdirectory
github.com/user/repo/agents/tutor.md  # One agent file (same record as `agents -a tutor`; not with --track)
github.com/user/repo/tree/v1.2.0/path  # Pinned to a tag, commit or branch (GitLab -/tree/<ref>/, Bitbucket src/<ref>/)
https://github.com/...        # HTTPS URL
git@github.com:...            # SSH URL
git@host:owner/repo//subdir   # SSH with subpath (// separator)

# Local
~/path/to/skill               # Local directory
```

### Examples

```bash
# Global
skillshare install anthropics/skills              # Browse official skills
skillshare install anthropics/skills/skills/pdf   # Direct install
skillshare install ~/Downloads/my-skill           # Local
skillshare install github.com/team/repo --track   # Team repo
skillshare install                                # Install all remote skills from config

# Project
skillshare install anthropics/skills/skills/pdf -p    # Install to .skillshare/skills/
skillshare install github.com/team/repo --track -p    # Track in project
skillshare install -p                                 # Install all remote skills from config

# Organize into subdirectories
skillshare install anthropics/skills --into frontend  # → skills/frontend/
skillshare install user/repo --into tools -p          # → .skillshare/skills/tools/

# Selective install (non-interactive)
skillshare install anthropics/skills -s pdf,commit    # Specific skills
skillshare install anthropics/skills --all            # All skills
skillshare install anthropics/skills -y               # Auto-accept
skillshare install anthropics/skills -s pdf -p        # Selective + project mode
skillshare install user/repo --skip-audit             # Skip security scan
```

### Track a collection without a picker

`--track` keeps the repository (or Git subdirectory) as one checkout, with its
Git metadata for updates. It is useful for personal upstream collections as
well as team repositories. With a plain `owner/repo` source (no URL ref), omit
`--branch` to start tracking its default branch (usually `main`), then use
`update` to pull that branch's latest changes. Tracking does not
schedule updates. It does not need `--all` or `--yes`; both are rejected,
as are `--skill` and `--agent`. To install selected skills separately, use `-s`.
Combining `--skill` with `--track`, `--all`, or `--yes` is rejected.

```bash
skillshare install owner/repo --track --name team -g --dry-run
skillshare install owner/repo --track --name team -g
skillshare list -g --json
skillshare target claude -g
# Only if this target already uses an allowlist, add the desired discovered name/pattern:
skillshare target claude --add-include '_team__*' -g
skillshare sync -g --dry-run
skillshare sync -g
skillshare status -g --json
```

Preserve existing target filters. Adding the first include pattern creates an
allowlist and can exclude other skills. Patterns match flattened source names
reported by `list` (for example, `_team__skills__pdf`), even when target naming
produces a shorter folder name. Do not guess names from the repository basename.
Target filters control exposure without removing files from the tracked checkout;
install-time selection is a different operation. Symlink mode ignores filters;
choose merge/copy mode before relying on them.

Use `-p` instead of `-g` throughout for a project. Add `--branch BRANCH` to
follow a specific upstream branch. Tracked repositories must follow a branch;
to pin a tag or commit, install without `--track`. Use a source such as
`owner/repo/skills` to track only that Git subdirectory. A repository has one
tracked folder: a second subdirectory of it is refused with `--track`, so
install it without `--track` (or select skills with `-s`); `--track --force`
replaces the checkout and drops the subdirectory it held. Review audit findings
before applying; do not use `--force` as a noninteractive shortcut.

Later, run `check _team -g --json`, `update _team -g`, then `sync -g` (each with
the `skillshare` prefix). Sync does not fetch upstream changes. A complete native
plugin uses [the plugin lifecycle](plugins.md), not `install --track`.
If the tracked source contains both skills and agents, specify `--kind skill`
or `--kind agent` to choose which resource to manage.

A local folder is copied whole as one skill unless `-s <names>`, `-a <names>` or
`--kind agent` says what to take from it (`install ./pack -s pdf -a tutor -p`);
`--all` alone does not. A folder that holds no skill is refused and nothing is
copied. `check` and `update` then follow the picked files in that
folder. `--track --kind agent` on a repository without agents is refused.

### Flags

| Flag | Description |
|------|-------------|
| `-p, --project` | Install to project source |
| `--name <n>` | Override skill name |
| `--kind <skill\|agent>` | Restrict resource discovery |
| `--agent, -a <names>` | Select agents by name (comma-separated) |
| `--branch, -b <name>` | Select a Git branch, tag or commit SHA (overrides a ref in a web URL) |
| `--force, -f` | Overwrite existing and explicitly override audit blocking from findings (not a failed scan); if the new version fails to install or is blocked, the installed skill is kept. A skill whose folder contains another separately installed skill is refused |
| `--update, -u` | In a project, equivalent local paths with the same `--into` keep the installed alias. Individual Git and local-path skills with recorded hashes refuse local changes without `--force`, including in previews. A skill is refreshed only from the source it was installed from; a skill of the same name from elsewhere, or made by hand, is refused without `--force` |
| `--track, -t` | Track for updates (preserves .git); a local path works if it is a git repository. Rejects `--all`, `--yes`, `--skill`, and `--agent` |
| `--skill, -s <names>` | Select specific skills from multi-skill repo by name, glob, or path relative to the source such as `skills/pdf` (comma-separated). A name that several skills share is refused with their paths, unless it is also one of those paths; `.` is the skill at the source's root. Rejects `--track`, `--all`, and `--yes` |
| `--into <dir>` | Install into subdirectory (e.g., `--into frontend`) |
| `--all` | Install all discovered skills without the selection prompt |
| `--yes, -y` | Auto-accept all prompts (CI/CD friendly). Audit findings are still asked about on a terminal |
| `--exclude <name>` | Skip specific skills during multi-skill install (repeatable) |
| `--skip-audit` | Skip security audit for this install |
| `--audit-threshold <t>` / `--threshold <t>` / `-T <t>` | Override block threshold for this run (`critical\|high\|medium\|low\|info`; shorthand: `c\|h\|m\|l\|i`, plus `crit`, `med`) |
| `--json` | Noninteractive JSON; selects all when no skill/agent filter is given; requires `--force` to overwrite existing items; reports skipped names in `skipped`; a project install from config lists skills that followed a teammate's move in `moved` (each is also in `skills`, `skipped` or `failed`) and its notes in `warnings`; retains audit blocking; when every skill fails or is blocked it exits non-zero with an `error` field naming each one, while a partial skill failure lists names in `failed` and exits 0; any failed agent exits non-zero; with `--frozen`, any mismatch or failed install exits 1 and its skills are listed in `failed`, with local source failures reported separately from lock mismatches; a project that cannot be found or created (such as `-p --dry-run` in a folder with no project) prints only `{"error"}` |
| `--dry-run, -n` | Preview |
| `--frozen` | With `-p` and no source: fail unless every remote skill matches `.skillshare/skills.lock.json` (missing entry, other source, no full commit, other commit, a folder without an install record, local changes, or files that differ from the locked `tree_hash`); installs only missing skills at the locked commit and never moves an installed copy; checks tracked agent repos the same way against `.skillshare/agents.lock.json`; never writes a lockfile or `config.yaml`; rejects `--dry-run`, `--force`, a source argument, global mode, and a project with no config. `--json` adds a `frozen` array |

**Fuzzy subdirectory resolution:** When a monorepo has nested skill directories, you can specify just the skill name — e.g., `user/repo/vue-best-practices` finds `skills/vue-best-practices/` automatically. Fails with an error if multiple matches exist.

**Git submodules:** skillshare does not fetch submodules. A path that is, or lies inside, a submodule fails with an error naming its upstream URL; install from that upstream instead. Whole-repo browsing, `--track` and `update` warn about each submodule they skip.

**Tracked repos:** Prefixed with `_`, nested with `__` (e.g., `_team__frontend__ui`).
Tracked custom names must not contain path separators (`/`, `\`) or `..`.

**No-arg install:** `skillshare install -g` restores missing skills from `.metadata.json` in the skills source (usually `~/.config/skillshare/skills/`). Global `config.yaml` holds machine settings. Keep the record private because it may contain credentials or commands. Do not overwrite an existing record. Back up local edits separately. In a project, `skillshare install -p` reads `.skillshare/config.yaml`.

**Sharing a project's installed skills:** `config.yaml` declares skills from a repository and from relative local paths; teammates get them with `install -p`. Commit the files of a skill copied from an absolute path, and of every installed skill when the project was set up with `init -p --config local`; the install output names the folders (not with `--json`). A skill from an absolute path is still declared with `--track` or when the skills folder is outside the project; the install warns that teammates cannot get it. An existing entry or ignore rule stays: the install warns and says what to change. A tracked repo cannot be committed, so with a local config it stays on one machine.

**Parallel commands (project mode):** `install`, `update`, `uninstall`, `move`, `link`, `unlink`, `trash restore`, installs from `search`, plugin bundles and the same dashboard actions in one project take turns. A second one waits up to a minute, then exits 1 (the dashboard waits 10 seconds, then shows an error) with `another skillshare process is still changing this project; retry when it finishes` and changes nothing (`plugin update --all` has updated the native plugins by then): run it again. With a warning that the change is not protected (the state directory is not writable or not an absolute path), run them one at a time.

**Lockfile (project mode):** `.skillshare/skills.lock.json` pins every remote skill to the commit it was installed from. It is written automatically and meant to be committed. `install -p` installs the pinned commits, and moves an already-installed skill that is at another commit. A skill edited since install, or a tracked repo with local commits, is left alone and reported as failed; `install -p --force` replaces it. A Git checkout (a tracked repo, or a skill folder that has its own `.git`) with uncommitted changes is not moved even then: commit or discard them first. `install -p --dry-run` does not fetch, so for a Git checkout with local commits it only warns that the move may be refused. A same-named folder without an install record, such as a hand-written skill, is left alone and reported as failed (with `--json` and no `--force`, it is listed in `skipped`); rename it, or replace it with `install -p --force` (which also overrides audit blocks; deleting the folder and running `install -p` does not). A folder whose files are committed to the project is skipped without an error, also when it was edited since; `--frozen` fails for both. `update -p` moves a skill forward and rewrites its pin; `uninstall -p` removes it. Never edit the file by hand. When a teammate moved a skill in `config.yaml`, `install -p` moves the installed copy from the same source to the new path with its edits (when several fit, the one with the same folder name; not with `--frozen`, for tracked repos, links or skills of an unpacked plugin, when the names do not settle it, or when the folder holds files the team committed), and names installed skills that `config.yaml` no longer lists. For CI, `install -p --frozen` fails instead of changing the lock, and `check -p --exit-code` fails when upstream moved.

**`.skillignore`:** Repo authors can add a `.skillignore` file at the repo root to hide skills from discovery. Supports exact match (`my-skill`), trailing wildcard (`prefix-*`), and group match (`feature-radar` excludes all skills under that directory). Applied before any selection prompt.

**`--exclude`:** Skip specific skills during multi-skill install. Filters before the interactive prompt so excluded skills never appear. Accepts globs (`"test-*"`); a skill called exactly like the pattern, such as `b[2]`, wins and is the only one skipped. Example: `skillshare install user/repo --exclude debug --exclude experimental`.

**License display:** If a SKILL.md has a `license` frontmatter field, it's shown in selection prompts (e.g., `my-skill (MIT)`) and in the single-skill confirmation box.

**Security audit:** Install auto-scans skills after download. Blocking follows the active threshold (default `CRITICAL`), while aggregate risk is reported separately for context. Use `--force` to override blocking, `--skip-audit` to skip scanning, or `--audit-threshold` / `--threshold` / `-T` to override threshold per command. On a terminal, findings at/above the threshold are listed and `install` asks "Install anyway?" (default No) instead of only blocking: yes installs and records the accepted findings, no installs nothing. Without a terminal or with `--json` it never asks and blocks as before. A scan that cannot run (for example, an invalid `audit-rules.yaml`) blocks the install, and `--force` does not override it.

**Private repos (HTTPS):** Provider tokens are sent only over HTTPS on the default port (or 443): `github.com`, `gitlab.com`, `bitbucket.org`, `dev.azure.com`, `*.visualstudio.com`, `gitea.com`, and `cnb.cool`. Self-hosted Gitea/CNB requires an exact hostname in `gitea_hosts`/`cnb_hosts`, even if its name contains the provider name. For self-hosted GitHub/GitLab or other hosts, use a host-scoped Git credential helper, or set `SKILLSHARE_GIT_TOKEN` only for the intended invocation. That generic fallback can be sent to **any HTTPS source**; provider-looking names do not authorize provider tokens. SSH and host-scoped Git credential helpers work as usual. Do not put a token in the source URL: a project's `config.yaml` and `skills.lock.json` and a `hub index` leave the login out, so teammates need their own access, while the install record keeps it for updates.

**After install:** `skillshare sync`

## check

Check for available updates and validate skill metadata.

```bash
skillshare check             # Show update status for all repos/skills
skillshare check --json      # JSON output (CI-friendly)
skillshare check --exit-code # Exit 1 when anything is not up to date (CI gate)
skillshare check -p          # Check project skills
skillshare check my-skill --diff  # Show local edits vs the installed version
```

With `--json`, a failure is one object on stdout, `{"error": "..."}`, with exit
code 1: a name or group that matches nothing to check, an invalid flag
combination, or a missing config. When some names match and others do not, the
result lists the skipped ones in `warnings`.

- **Tracked repos:** Fetches from origin, shows commits behind
- **Remote skills:** Compares installed version with remote HEAD
- **Local-path skills:** For an individual skill installed from a local path (including `-s`), `check` reports **modified** if the installed copy differs from its recorded hashes. Use `check <name> --diff` to list changed files. Updates skip it even with `--merge` because there is no recorded commit. Save your edits elsewhere before using `update <name> --force` to replace the copy.
- **Modified skills:** Remote skills edited since install are `modified`; `update` skips them unless given `--merge` (keep edits, merge upstream) or `--force` (discard edits). `check <name> --diff` shows the edits
- **Local skills:** Shown as "local source"
- **New upstream:** Lists skills added to a source repo since the last install or update from it and not installed (`new_skills` in `--json`). Read-only; `update --discover` installs them. A source installed before this record existed reports none until its next install or update
- **Targets validation:** Warns about unknown target names in skill-level `targets` field

With `follow_source_links: true`, check a followed Git checkout by its link name:
`skillshare check _dev-skills`.

## update

When you specify `-g` or `-p`, the commands suggested by `update` and `check` keep that scope. Inside a project, use `skillshare update my-skill --force -g` to discard only the global edits. Omitting `-g` would discard the project edits instead.

Update installed skills or tracked repositories.

- **Tracked repos (`_repo-name`):** Runs `git pull`
- **Regular skills:** Reinstalls from stored source metadata. `--all`, `--group`, and several skills named at once skip the ones already at the upstream commit and report them as up to date; `--force` reinstalls them anyway
- **Failures:** a skill or tracked repo that cannot be fetched or updated is named with its reason, the rest still update, and the command exits 1; with `--json` it is an item with `"status": "failed"`, or `"skipped"` for a tracked repo with local changes or on another branch

```bash
# Global
skillshare update my-skill       # Update from stored source
skillshare update ./my-skill     # Only the one at the top of the source
skillshare update a b c          # Update multiple at once
skillshare update _team-skills   # Git pull tracked repo
skillshare update --group front  # Update all in a group
skillshare update --all          # All tracked repos + skills
skillshare update --all -n       # Preview updates
skillshare update --all --diff   # Show file-level change summary
skillshare update my-skill --merge  # Keep local edits, merge upstream changes
skillshare update --all --discover  # Also install skills added upstream since the last install/update

# Project
skillshare update my-skill -p       # Update project skill
skillshare update "core-*" -p       # Match by basename; an exact name wins
skillshare update _team-skills -p   # Pull tracked repo in project
skillshare update --all -p          # All project remote/tracked skills
skillshare update _repo --force -p  # Discard uncommitted changes, keep commits
```

**Unpacked plugin skills** (`bundles:`) update with their plugin: `skillshare plugin update <name>`. `update` and `check` skip them in `--all`/`--group` and refuse them by name, pointing at `plugin update` or `plugin check`. In the dashboard they are managed from the Plugins page, and their SKILL.md is not editable.

### Flags

| Flag | Description |
|------|-------------|
| `--all, -a` | Update all tracked repos and skills with metadata |
| `--group, -G <name>` | Update all updatable skills in a group (repeatable) |
| `--force, -f` | Discard uncommitted changes and skill edits, and let audit findings through. A tracked repo keeps its unpushed commits, with upstream merged in; if they conflict, nothing changes and it exits non-zero. A skill whose folder contains another separately installed skill is refused |
| `--merge` | 3-way merge upstream changes into a locally modified skill or agent; a conflict changes nothing and exits non-zero. Does not apply to tracked repos: commit there instead |
| `--dry-run, -n` | Preview without making changes or checking upstream; a local source that is missing or holds no skill anymore is an error and exits non-zero |
| `--skip-audit` | Skip security audit gate |
| `--json` | JSON output |
| `--diff` | Show file-level change summary after update |
| `--discover` | Also install skills added to a source repo since the last install or update from it, through the same audit as `install`; not with `--dry-run`, skills only |

`--discover` installs each new skill beside the skills already installed from its source (their shared group, else the top level); a name already in use is skipped. A blocked skill's row names its first finding, and Next names a `skillshare install` for each blocked, failed or not attempted one, since the update records it as seen. Without it, an update that finds new skills prints how many were left, and the next `check` no longer lists them. With `--json`, the new skills an update left uninstalled are in `new_skills`. Problems found while selecting skills, such as a missing name or a broken source link, are in the optional `warnings` array; they do not increase `skipped` or fail an otherwise successful update. If every requested name or group is rejected, the output is only `error`, with the reasons.

`--all` updates a folder installed with several skills, from a local path or a repository, as one item. It leaves the folder alone, with `--force` too, when a skill, a Git repository or a link to a folder was added to it, one of its skills was taken out or is gone from its source, its source has no skills, or its install record lists no files, and says why in a warning (`warnings` with `--json`); the folder then counts in `skipped`. A skill folder that contains a separately installed skill is skipped too. Move an addition out first: `skillshare update <folder>` and `--group` refuse the folder too while it holds one, `--force` included, and exit non-zero. For the other reasons, `skillshare update <folder>` replaces the folder with a fresh copy, which brings back removed skills and deletes those its source no longer has (a repository's folder you changed, or took a skill out of, also needs `--force`); it refuses a source with no skills at all and, when the record lists no files, a folder with a skill its source lacks.

With `follow_source_links: true`, `update --all` skips followed Git checkouts,
even with `--force`; update them by name instead.

**Safety:** Tracked repos with uncommitted changes are skipped, unless every file already is the upstream file (a file sync copied them without `.git`); then the new commit is audited and the branch moves without writing files. The refusal marks such paths `(already matches upstream)`; `--dry-run` does not compare. Repos whose git status cannot be read fail. A remote skill whose files changed since install is skipped too; `check` reports it as `modified`. Use `--force` to override all three, or `--merge` to keep a modified skill's edits and merge upstream's changes into them. After a clean merge the skill stays `modified`, so later updates need `--merge` again. A tracked repo checked out on another branch than the one it records is skipped with an error (`checked out feature, tracking main`), and `--force` does not change that; `git switch` back first.

**Tracked repo without `.git`:** When a file sync copied the files but not `.git`, `update` skips the repo with `files are here, Git data (.git) is missing`. Run `skillshare install -g` (or `-p`): if every file matches upstream, apart from ignored files, untracked OS files such as `.DS_Store` and an untracked root `.skillignore.local`, and passes the audit, it adds `.git` without rewriting them; otherwise it changes nothing and lists what differs. In a pinned project, the comparison uses the locked commit even without `.metadata.json`. `--force` does not override that comparison. If the files are from an older commit, run `update` on the machine that has `.git`, let the sync finish, then run `install` again.

Only one skillshare process updates a Git checkout at a time; another waits up to a minute, then fails with `another skillshare process is still updating <path>`.

**Security:** Tracked updates (including `install --track --update`) pull and audit
an isolated candidate, then publish the exact approved commit. Rejection or scan
errors leave the active checkout and metadata unchanged; existing target links
keep reading old content until approval. Publication is not an atomic multi-file switch.
`--audit-threshold` / `--threshold` / `-T` overrides the threshold for the run.
Explicit `--force` can discard local changes and override findings, but not scan errors;
`--skip-audit` skips scanning. Review findings before selecting either override.
On a terminal, `update` (tracked repos and regular skills) lists blocking findings and asks
"Apply anyway?" (default No); yes records the accepted findings, no keeps the installed
version. Without a terminal or with `--json` it never asks: the update is blocked and exits non-zero.

**After update:** `skillshare sync` applies remaining target changes. Existing symlinks already read updated source content; managed copies and added, removed, or renamed links may still need sync. The dashboard's Updates tab checks that kind's pending changes before offering **Sync Now**, reports when no sync is needed, and offers **Retry** if the check fails.

## uninstall

Remove one or more skills from source. Installed content moves to trash (7-day retention) instead of permanent deletion. A skill or tracked repo with no folder here is removed as metadata only.

```bash
# Single skill
skillshare uninstall my-skill              # With confirmation → moves to trash
skillshare uninstall ./my-skill            # Only the one at the top of the source
skillshare uninstall my-skill --force      # Skip confirmation

# Multiple skills
skillshare uninstall a b c --force         # Batch removal

# Group removal (prefix match)
skillshare uninstall --group frontend      # Remove all skills under frontend/
skillshare uninstall -G frontend -G backend --force  # Multiple groups
skillshare uninstall my-skill -G frontend --force    # Mix names and groups

# Project
skillshare uninstall my-skill -p
skillshare uninstall -G frontend -p --force

# Preview
skillshare uninstall --group frontend --dry-run

# JSON output, global or -p (skips confirmation; dirty tracked repos still require --force;
# when every skill fails, or any agent fails, it exits non-zero and "error" gives the reasons)
skillshare uninstall my-skill --json
# Unresolved inputs and reasons also appear in "failed", including dry runs.
```

**Plugin bundle skills:** a skill that an unpacked plugin bundle under `bundles:` owns is refused, `--force` included (code `bundle_skill` in `--json`); groups and batches skip it. Deselect it from the bundle instead: `skillshare plugin unpack <source> --name <bundle> --skills <the skills to keep>`, or **Choose skills and MCP servers…** on the dashboard's Plugins page.

**Tracked repo names:** `uninstall org/team` accepts the shorthand for `org/_team` installed with `--into org`. An existing skill or folder at the typed path wins; use `org/_team` to explicitly remove the repo. Ambiguous short names require the full path.

`uninstall --json` includes an optional `record_only` subset of `removed` for records removed without a checkout or skill folder; these names have no trash undo. The field is omitted for an empty subset. In dry runs both arrays describe planned actions. CLI uninstall log entries also include the `record_only` subset; JSON previews carry `dry_run: true` in the log.

**Declarations without checkouts (global; for projects see below):** Deleting a checkout by hand leaves its tracked declaration and audit acceptances. An explicit `skillshare uninstall org/_team -g` removes that declaration and its acceptances without contacting the source, even when it is unreachable. While it remains a tracked declaration without a checkout, a plain folder or link to a non-checkout at that path is untouched; `.gitignore` is unchanged, no Git check runs, and nothing goes to trash. Use the canonical recorded name including `_` and any group: shorthand can select an existing skill or folder. Globs, `--all`, and `--group` do not select these declarations. To restore missing checkouts instead, use `skillshare install -g` with reachable sources and free destinations.

**Skills without a folder:** A skill that `skillshare install` could not install keeps its record (`not_installed` in `.metadata.json`), so the next bare `install` retries it, also after `install <source>` or `move`. In global mode, one declined at the audit prompt loses its record (Esc or Ctrl-C keeps it). `skillshare uninstall <full recorded path>` removes such a record and its acceptances, and in project mode its `config.yaml` entry, lockfile pin and ignore rule, also for a skill or tracked repo never installed here; nothing goes to trash. A plain folder at a project repo's declared path does go to trash.

**Folders without a record:** When saving the record failed (a full disk, for example), run the same install again without `--force`: a folder that holds exactly the skill being installed only gets its record. A folder that differs in any way, apart from files the system adds such as `.DS_Store`, is kept and reported as `already exists`.

**After reconcile:** If `install` or another reconcile walks a followed link to a non-checkout at the declared path, the entry becomes an ordinary record (`Tracked=false`). Ordinary uninstall then moves the occupant to trash. A plain folder, an absent path or an unfollowed or unavailable link is not normalized this way.

**Linked roots:** Use `unlink` for a linked root containing `SKILL.md`. Even with `--force`, `uninstall` refuses that root and a batch reports it as failed while processing other items. Uninstalling a child can move it out of the actual checkout. A real folder and its child named together move to trash only once.

**Unlink:** `skillshare unlink dev` removes the link `_dev` only when no entry named `dev` exists. Use the stored name (`_dev`) for trash restore. `skillshare unlink <name>` also forgets the install records, audit acceptances and target overrides at or below that name, while leaving the link target untouched. In project mode, `config.yaml` entries and `skills.lock.json` pins stay, so a later `install -p` can install a declared skill again if its folder is missing, including into another folder linked under the same name; to drop the entry and its pin, run `skillshare uninstall <name>/<skill> -p` before reusing the name, with `--force` when there is no terminal to confirm in (it cancels and exits 0 otherwise). To link the same folder again with its records, use `skillshare trash restore <name>`, not `link`. If metadata cleanup fails, the link is already in trash and a warning says its record may remain; resolve the metadata error before installing again.

**Safety:** Tracked repos with uncommitted changes are skipped, and repos whose git status cannot be read fail. A folder holding such a repo is refused as a whole, also with `--all`. Use `--force` to override both.

**Group auto-detection:** When uninstalling a directory that contains sub-skills, skillshare shows its path and `group, N skills` before asking. A folder installed as one unit (`install ./pack --into team`) counts as one item with `--group`, unless it holds a tracked repo; `removed` in `--json` then names the folder, not each skill in it.

**Undo:** `skillshare trash restore <name>` recovers content moved to trash; it cannot undo metadata-only declaration removal. See [trash.md](trash.md).

**After uninstall:** `skillshare sync`

## move

Move installed skills, or whole folders, to another folder of the source, keeping install
records, audit acceptances and (project mode) the lock pin and config group. Nothing is
downloaded again. Use it instead of `mv` for installed skills.

```bash
skillshare move react-best-practices frontend      # Skill -> frontend/react-best-practices
skillshare move pdf docx office                    # Several skills into office/
skillshare move frontend archive                   # Folder -> archive/frontend/
skillshare move archive/old-skill .                # Back to the source root
skillshare move my-skill frontend --dry-run        # Preview
skillshare move my-skill frontend -p --json        # Project mode, JSON output
```

The last argument is the destination folder relative to the skills source; `.` is the source
root. A name resolves as exact skill path, exact folder path, flat name (`grp__demo`), then
unique skill base name. A skill with nested skills moves with them.

| Flag | Description |
|------|-------------|
| `--dry-run, -n` | Preview, change nothing |
| `--force, -f` | Accept a target-name collision only; never overwrites or moves tracked or linked content |
| `--json` | JSON output: `moved`, `failed` (with `code`), `skipped`, `warnings`, `dry_run`, `duration` |
| `--project, -p` / `--global, -g` | Select mode |

Agents are not supported (no `--kind`). Refusals use stable codes in `failed[].code`:
`skill_not_found`, `ambiguous_name`, `dest_exists` (never overwritten),
`dest_declared` (project mode only: the project's `config.yaml` already declares a skill at an overlapping path;
choose another folder, or remove that entry if the project no longer needs it; `--force` does not change it), `inside_tracked_repo`,
`dest_inside_tracked_repo`, `linked_folder`, `dest_is_skill`, `invalid_dest`,
`dest_inside_source_folder`, `duplicate_dest`, `overlapping_sources`, `same_folder` (no-op),
`name_collision` (including collisions between unmoved skills enabled by rewritten `.skillignore` rules), `ambiguous_record`, `bundle_skill`. A folder holding a tracked repo is refused as a whole before anything is renamed.
The exit code is non-zero when `failed` is not empty.

**After move:** `skillshare sync`. Move does not sync, so old target links dangle until then.
Target `include`/`exclude` filters match flat names and are not rewritten; `move` warns when a
filter result changes.

## new

Create a new skill template.

```bash
# Global
skillshare new <name> -P none       # Minimal template without pattern selection
skillshare new <name> -P reviewer   # Reviewer scaffold

# Project
skillshare new <name> -p            # Create in .skillshare/skills/
skillshare new <name> --dry-run -p  # Preview
```

Without `-P`, a terminal may offer pattern selection. Available patterns: `tool-wrapper`,
`generator`, `reviewer`, `inversion`, `pipeline`, `none`.

**After create:** Edit SKILL.md → `skillshare sync`
