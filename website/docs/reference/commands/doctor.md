---
sidebar_position: 1
description: Reference for skillshare doctor, which checks the environment and diagnoses setup problems in global or project mode, listing each check performed, common issues and JSON output.
---

# doctor

Check environment and diagnose issues with your skillshare setup.

```bash
skillshare doctor
skillshare doctor -p        # Project mode (.skillshare/config.yaml)
skillshare doctor -g        # Force global mode
skillshare doctor --json    # Structured JSON output for CI
```

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 43 skills
✓ Agents       ~/.config/skillshare/agents · 2 agents
  Skillignore  not configured
✓ Links        supported
! Git          not initialized (recommended for backup)
✓ Integrity    27/27 skills verified

Targets
✓ claude    skills  merged · merge · 43 shared
✓           agents  synced · merge · 2/2 linked
✓ cursor    skills  merged · merge · 43 shared, 1 local
✓           agents  synced · merge · 2/2 linked
✓ gemini    skills  merged · merge · 43 shared
…
! gemini will see content from: universal
  ~/.agents/skills ← universal
  suggestion: …
…
✗ claude: 1 broken symlink: frontend__css-review
…

Extras
✓ rules     2 files · 2/2 targets OK
✓ commands  1 file · 1/1 targets OK
✓ team      1 file · 4/4 targets OK

Storage
  Backups      last 2026-09-28_12-41-50 · 10m ago
  Trash        1 item, 247 B · oldest under a day

✗ 6 errors, 4 warnings · 1.2s

Next
  skillshare sync  bring the targets up to date
```

For tracked repositories with agent variants, the Source line shows `N skills, M variants`: logical skills and physical copies. The `variant_routing` check warns when symlink mode exposes all variants instead of selecting by agent; use merge or copy mode for selective routing.

Bundled references use the audit structural checker in both modes: missing or incomplete checks are warnings, root escapes are errors. Global/project `audit-rules.yaml` disables apply. JSON entries use `bundled_references` and include the rule ID, source file, line and snippet. See [bundled reference checks](../../understand/audit-engine.md).

## When to Use

- Something isn't working and you don't know why
- After upgrading skillshare or your OS
- Verify all targets, git, and symlinks are healthy
- First diagnostic step before filing a bug report

## What It Checks

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Skillignore  2 patterns, 1 skill ignored
✓ Links        supported
✓ Git          initialized with remote
✓ Integrity    12/12 skills verified

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
✓ codex     skills  merged · merge · 8 shared
✓ cursor    skills  copied · copy · 8 managed
✓           agents  synced · merge · 8/8 linked

Extras
✓ commands  3 files · 1/1 targets OK
✓ rules     4 files · 1/1 targets OK

MCP, hooks and plugins
✓ MCP          all 2 servers OK
✓ Hooks        all 1 hook in sync
  Plugins      none configured

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        empty

Version
✓ CLI          0.23.5
✓ Skill        0.23.5

✓ All checks passed · 0.4s
```

## Checks Performed

### Environment

| Check | What It Verifies |
|-------|-----------------|
| Config | Checks that the config file exists and is valid. Settings that block sync, such as an unknown mode or a missing target path, appear under `config_sync` in JSON. If a global target points to the skills source itself, see `targets`. |
| Source | Source directory exists and is readable |
| Agents | Agents source directory exists (if configured) and is readable |
| Skillignore | `.skillignore` (and `.skillignore.local`) active patterns and ignored skill count |
| Source link | One line per first-level symlink or Windows junction in the skills source. With [`follow_source_links`](../targets/configuration.md#follow_source_links) off (the default): info, `not followed by discovery; its contents are invisible to skillshare. Set follow_source_links: true to follow it`. With it on: info `followed as a directory (follow_source_links)`, or a warning `not followed: <reason>` (target missing, the source root or a parent, or a sync target overlap) |
| Agents link | One line per first-level symlink or Windows junction in the agents source that points to a folder or a missing place: info, `not followed by agent discovery; its contents are invisible to skillshare`. [`follow_source_links`](../targets/configuration.md#follow_source_links) does not apply to agents. A link named `*.md` counts as an agent and gets no line. In `--json` the check is `agents_source_links` |
| Leftovers | Shown only when there are any: hidden `.skillshare-*` folders that an interrupted install, update or `collect` left in the skills source. They are not listed as skills, and `commit`, `push` and `pull` leave them out. Doctor never deletes them. It suggests `skillshare uninstall <folder>`, which moves them to trash, or renaming the folder back when it is the only copy of the skill. In `--json` the check is `leftover_folders` |
| Lockfile | Project mode, shown only when `.skillshare/skills.lock.json` cannot be read, such as after a merge conflict. This is an error. In `--json` the check is `lockfile` |
| Source logins | Project mode, shown only when a source URL in `config.yaml` or `.skillshare/skills.lock.json` holds a login, as releases up to v0.38.10 wrote it. A warning that names the entries: take the login out of the URL in each file, and revoke a password or token that was committed. In `--json` the check is `source_logins` |
| Agents | Project mode, shown only on a problem: an error when `.skillshare/agents.lock.json` cannot be read, and a warning for a tracked agent repo that `.skillshare/agents/.gitignore` names but `config.yaml` does not, when it is not installed here. In `--json` the check is `project_agents` |
| Hermes | Project mode with a `hermes` target at `.hermes/skills`, shown only on a problem: a warning when the project folder does not hold `.git`, when Hermes has `skills.project_discovery` off, or when the project is not in Hermes's `skills.trusted_project_dirs`. In each case Hermes does not load the project's skills from that folder. In `--json` the check is `hermes_project_skills` |
| Links | System can create symlinks |
| Git | Repository status and remote configuration of the folder [`git_root`](./commit.md#git-root-scope) selects. Warns about what `commit` and `push` refuse: a `git_root` that is not a valid scope, a repository in another folder, and a subfolder with its own `.git` that is neither ignored nor a submodule |

Source-link checks apply in both global and project mode. The source root is resolved as in discovery; only its first-level entries are checked. No source-link output is added when there are none. Each link also appears as an `undeclared_source_links` check in `doctor --json`, with status `info`, or `warning` for a link the policy skipped.

### Targets

Each target shows sub-items for **skills** and **agents** (when agents are configured):
- Skills: path, sync mode, sync state, shared/local counts
  - "N skills not synced" counts only skills `sync` would place; ones it skips on purpose (an invalid name under `standard` or `prefixed` naming) are left out
- Agents: sync mode, linked count, drift detection. On Windows without Developer Mode, `merge` shows as `copy`; up-to-date managed copies count as linked. Identical local files that skillshare does not own are preserved. In copy fallback, agent counts show them separately as `local preserved`, for example `0/1 linked, 1 local preserved`. An agents extension that cannot be loaded is an error, because `sync` fails for that target.
- No broken symlinks
- Broken target links: a skills, agents or extras folder that is, or sits under, a link to a place that does not exist is an error that names the link and that place, because `sync` cannot use it. In symlink mode only a link above the folder counts
- Duplicate-skill checks for unintended local collisions:
  - `merge` mode: skipped (local skills are expected)
  - `copy` mode: manifest-managed copies are ignored; only local colliding copies are warned
- Shared skill names: under `standard` or `prefixed` naming, two skills a target syncs share a `name:`. Sync gives them their full path names, but a tool that loads skills by name may load only one, so doctor warns and lists them
- Include/exclude filters for skills and agents: an invalid glob pattern is an error. An `include` pattern that matches nothing in the source, and an `exclude` that removes everything the `include` selects (such as `include: [tdd]` with `exclude: ["t*"]`), are warnings that name the target, because it gets nothing from them. `--json` reports them as `skills_filter_<target>` and `agents_filter_<target>` checks
- An `include` list with an `exclude` pattern made only of `*`, such as `exclude: ["*"]`, is an error, because sync rejects that target
- Naming and mode: a target that resolves to `prefixed` outside copy mode is an error, because sync would skip it
- Info-level per-target compatibility hint when applicable (example target priority: `cursor` → `antigravity` → `copilot` → `opencode`; no hint when these targets are absent)

### Path Overlap

Doctor flags three classes of duplicate-skill risk before they reach the runtime picker:

**`shared_target_paths`** — fires when two or more enabled targets resolve to the same primary path. Common cause: enabling both `universal` and a tool that writes to `~/.agents/skills` (e.g. `warp`, `witsy`).

```text
! Shared path ~/.agents/skills ← universal, warp
```

Resolution: turn skills off for one of the overlapping targets with `skillshare target <name> --skills=false`, or give it a folder of its own by setting `skills.path` under that target in `config.yaml`.

When the targets sharing a path have different `include` or `exclude` filters, `mode`, or `target_naming` (filters and naming don't matter when both targets use `symlink` mode, which links the whole folder), each sync redoes the folder the way one target wants and undoes the other's work, so the folder never settles and `sync` keeps showing the same pending changes. Doctor marks these and suggests turning skills off for all but one target (`universal` when it is one of them) instead of removing a target:

```text
! Shared path ~/.agents/skills ← codex, universal (different settings, so they undo each other on every sync)
  suggestion: Keep universal syncing skills to ~/.agents/skills and stop the rest with `skillshare target codex --skills=false`.
```

`sync` prints the same targets with the command to run, and the dashboard's Sync page has a button that stops syncing skills for the target to drop, or, for a project target, a link to edit its project. Targets sharing a path with identical settings keep the resolution above.

A target from a registered project (`<project>@<tool>`) has no skills switch of its own, because a project's skills setting covers all its targets. For one, the command drops only that tool from the project, `skillshare project edit <root> --target <other tools>`, or turns skills off with `skillshare project edit <root> --no-skills` when it is the project's only target.

A project that declares no skills still has a target for each of its tools, and every sync prunes the skills other targets link into that folder. When it shares a folder, doctor says so instead of "different settings", keeps the project's target, and suggests stopping the others; the message no longer warns of duplicate skills when that is the only kind of shared path.

**`cross_target_discovery`** — fires when an enabled target's runtime is documented to also scan a directory another enabled target writes to. For example, a config left over from an older setup still points `codex` at the legacy `~/.codex/skills`, while `universal` writes to `~/.agents/skills` — which Codex also reads. Enabling both makes Codex see universal's content on top of its own.

```text
! codex will see content from: universal
  ~/.agents/skills ← universal
```

Resolution: start by removing the scanning target (`codex` above). Its runtime already reads the shared directory, and no other tool is affected. Preview with `skillshare target remove codex --dry-run`. Removing the writer (`universal`) instead also hides those skills from every other tool that reads `~/.agents/skills`. Keep both targets only if the scanning target carries skills the writer filters out, and accept the duplicate listings in the runtime picker.

OpenCode keeps one skill per name across `~/.claude/skills`, `~/.agents/skills`, and its own folder, so a skill synced from the source to both folders loads once. For `opencode`, the check only warns about skills it loads from another target's folder that are missing from OpenCode's own folder, and names them. A skill can be missing because sync leaves it out (through `targets:`, include/exclude, or a `target_naming: standard` skip) or because you keep it by hand in the other folder:

```text
! opencode loads 1 skill missing from its own folder, from: claude
  ~/.claude/skills ← claude: claude-only
```

When a writer such as `claude` uses symlink mode and `opencode` does not, its folder is the source itself, so the check cannot tell which skills OpenCode receives there and shows the general warning.

Resolution: when every skill `opencode` receives also goes to the folder it reads, turn its skill sync off (`skillshare target opencode --skills=false`, or the **Sync skills to opencode** switch on its target page in the dashboard) so it uses that folder's skills; the suggestion says so. Otherwise sync those skills to `opencode` too. Either way, you can instead set `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS=1` (or `OPENCODE_DISABLE_EXTERNAL_SKILLS=1`, which also skips `.agents/skills`) where OpenCode runs. skillshare only sees its own environment: when the variable is also set where you run skillshare, `doctor`, `sync`, and the dashboard treat that folder as skipped, and `doctor` notes it:

```text
opencode skips ~/.claude/skills: OPENCODE_DISABLE_CLAUDE_CODE_SKILLS is set in this environment
```

If OpenCode starts with a different environment, for example from a desktop launcher, set the variable there as well.

OMP (`omp`) also keeps one skill per name, across `~/.agents/skills`, a project's `.claude/skills` and its own folder, so the same check applies to it: it warns only about skills it loads from `universal`'s or, in a project, `claude`'s folder that are missing from its own. OMP reads `~/.claude/skills` only when its `skills.enableClaudeUser` setting is on, which it is not by default, so skillshare does not count that folder.

JCode (`jcode`) keeps one skill per name too, across `~/.agents/skills`, a project's `.agents/skills` and `.claude/skills`, and its own folder, so the same check applies: it warns only about skills JCode loads from `universal`'s or, in a project, `claude`'s folder that are missing from its own.

`shared_target_paths` compares the configured paths. It also follows links, and reports targets with different settings that meet in one folder that way. `cross_target_discovery` also reads the built-in `also_scans` table, and for `opencode`, `omp`, `claw` and `jcode` the skills each target receives.

In global mode, `cross_target_discovery` also checks each [registered project](./project.md)'s targets against the folders their tools read in that project: `app@goose` reads the `.claude/skills` that `app@claude` writes. Global `sync` and the dashboard count these overlaps too. Tools that share a folder are one target; it reads what each of them reads, and counts as keeping one skill per name only when all of them do. Its suggestion drops the tool from the project, as described above, since a project's target cannot be removed on its own.

**`cross_scope_skill_names`** — fires when a project folder gives a tool a skill under the same name (its folder or its `name:`) as a different skill in a global folder that tool also reads, such as `~/.claude/skills` and a project's `.claude/skills`. skillshare writes both. Which one the tool loads is the tool's own rule, so an edit to one copy may not be the one that runs. In global mode the check compares [registered projects](./project.md) with the global targets; `doctor -p` compares the project with the global config and skips the check when there is none. A skill synced to both scopes, or an identical copy, is not reported. Symlink-mode targets are skipped. An [account target](../targets/configuration.md#agent-config-dir) is checked under its own name: it reads its Agent's folders, with its own config directory's skills folder in place of the default account's, and the same project folders.

```text
! app@claude: project skill team/review and global skill review (claude) share the name review; claude reads both folders and may load only one of them
```

Resolution: rename one of each pair (its folder and the `name:` in its SKILL.md), or keep one of them out of that folder with include/exclude filters.

**`project_git_exclude`** — runs in global mode when a [registered project](./project.md) has [`git_exclude`](./project.md#git-exclude) on. It warns about a project folder that is not inside a Git work tree, and about a delivered path the repository already tracks, which `info/exclude` cannot hide. Without such a project the check does not run.

```text
! Git exclude: ~/work/shop-web: the repository tracks AGENTS.md, so git status still shows changes to it
```

Resolution: stop tracking the file (`git rm --cached`) if it should not be committed, or keep it and accept that its changes show in `git status`.

**`hermes_project_skills`** — runs in project mode when the project has a `hermes` target with skills on. [Hermes](../targets/supported-targets.md#hermes) loads a project's skills only from the folder that holds `.git`, and only once that folder is trusted, so a sync that reports `linked` can leave Hermes with nothing. The check reads `config.yaml` in Hermes's home folder (`HERMES_HOME`, or `~/.hermes`). A project folder without `.git` always warns. The other two warnings say nothing where skillshare cannot tell what Hermes reads: when that folder is missing or the file cannot be read, when a Hermes profile other than `default` is active or `HERMES_DATA_DIR_SUFFIX` is set, on Windows without `HERMES_HOME`, and when the trusted list holds a relative path. The whole check is skipped when the target has its own skills path and when the project is your home folder.

```text
! hermes: this project is not in skills.trusted_project_dirs of ~/.hermes/config.yaml, so Hermes does not load its skills
  suggestion: Run `hermes skills trust` in this project (Hermes 0.20.3 or later; earlier releases read no project skills).
```

### Version

- CLI version
- skillshare skill version, with a warning when a newer skill is published (`skillshare upgrade --skill`) or when `.skillignore` disables it (`skillshare enable skillshare`)
- Checks for available updates

### Duplicate Installs

Warns when one skill is installed more than once from the same repository and path, from any branch, for example once at the top level and once into a group folder. Each copy has its own folder and name, so every copy syncs to every target, and a target exclude written for one copy's name misses the others.

```text
! Duplicates   3 skills are installed twice from the same repo and path
               skills/grill-me     matt-pocock/grill-me, grill-me
               skills/tdd          matt-pocock/tdd, tdd
               skills/write-a-prd  matt-pocock/write-a-prd, write-a-prd
               from github.com/mattpocock/skills; every copy syncs to every target
```

The suggested `skillshare disable` keeps the first copy of each skill, one inside a folder when there is one. Disabled copies, tracked repositories and local skills are not counted, so the warning clears once one copy of each is left enabled. The dashboard's Skills page offers the same choice per skill and can compare the copies' files first.

### Skill Integrity

For installed skills with file hash metadata, doctor verifies that no files have been tampered with since installation:

- Compares current SHA-256 hashes against stored hashes
- Reports modified, missing, and added files per skill
- Local skills (not in `.metadata.json`) are silently skipped — this is expected
- Installed skills with metadata but missing `file_hashes` are flagged with their names

```text
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified, 1 missing
!              1 skill missing file hashes: _old-repo__legacy-skill
```

### Extras

When extras are configured, verifies:
- Each extra's settings are valid (mode, `flatten`, `as`) and no two extras claim the same file
- Source directory exists for each extra
- Target directories are reachable
- Broken symlinks in each directory target (error)
- Files that differ from the source, as `skillshare diff` reports them. For a target with `flatten` or `extension`, doctor shows only the overall status, as `skillshare extras list` does.

```text
✗ rules     → ~/.claude/rules: broken symlink gone.md
!           → ~/.claude/rules: 1 file out of sync: a.md missing in target
```

### MCP

Runs the static part of [`mcp check`](./mcp.md): referenced environment variables are set, `command` resolves on `PATH`, a package or image launched by `npx`, `uvx`, `pipx run`, `docker run` or `podman run` has a pinned version, client rules accept the server, and every entry is synced. Doctor does not resolve hosts or start servers; run `skillshare mcp check` or `skillshare mcp check --live` for that. A server you removed that is still in an Agent's file is a warning until `skillshare sync mcp` removes it, or an error when the entry was edited there and sync refuses to. Shows `info` when no server is configured and none is left to remove.

```text
✗ MCP          docs: command no-such-mcp-binary was not found on PATH
!              docs → claude: not synced yet; run skillshare sync mcp
!              old → claude: not synced yet; the next sync removes it from this Agent
```

### Hooks

Previews `skillshare sync hooks` without writing. A failed preview is an error. Entries that sync would still add, update or remove, conflicts with native hooks, and advisory warnings (such as an event name the Agent does not document) are warnings. Shows `info` when no hook is configured.

```text
! Hooks        bash-log → claude: not synced (add)
```

### Plugins

Previews plugin sync. A missing local source installation or a changed shared ref
may require fetching the source to construct the preview. Blocked bindings,
skipped bindings (including **Import required on this machine**), and pending
installation or cleanup are warnings. Legacy reads save local migration hints
without changing shared YAML. Checking an unchanged source for new releases stays
in `skillshare plugin check`. Shows `info` when no package is configured.

If a plugin source cannot be fetched, doctor reports an error for that plugin and still lists the other results.

### Other

- Skills without `SKILL.md` files
- Skill-level `targets:` field validation (warns on unknown target names)
- Last backup timestamp (global mode)
- Trash status (item count, total size, oldest item age)
- Skill listing limits (global mode): an error when the `listing/pending.json` journal or the `listing/state.json` record under the state directory cannot be read, which stops every global `sync` from writing the Agents' [listing keys](./sync.md#skill-listing-limits) until it is repaired; otherwise how many keys skillshare wrote, when it wrote any
- Broken symlinks in targets. Target links behind a source link whose target is unavailable (an unmounted drive) are reported separately as a warning, `N links behind an unavailable source link, kept until it is back`, with no prune suggestion: `sync` keeps them on purpose, and the `broken_symlinks` check is `warning` instead of `error` in `doctor --json`. Links into an [empty source folder](../targets/configuration.md#empty-source-folders) are a warning too, because `sync` keeps them.

:::note Project Mode
When a project has `.skillshare/config.yaml`, `skillshare doctor` auto-runs in project mode.

In project mode:
- Config/source checks use `.skillshare/config.yaml` and `.skillshare/skills`
- Trash status uses `.skillshare/trash`
- Backups show `not used in project mode`
:::

## Common Issues

### "Needs sync"

Target mode was changed but not applied:

```bash
skillshare sync
```

### "Not synced"

A skill the target should have is not in place yet (e.g. after installing new skills):

```bash
skillshare sync
```

### "Has uncommitted changes"

Tracked repo has local changes:

```bash
cd ~/.config/skillshare/skills/_team-repo
git status
# Commit or discard changes
```

### "Broken symlink"

A skill was removed from source but symlink remains:

```bash
skillshare sync  # Will prune orphaned symlinks
```

If the line says `behind an unavailable source link, kept until it is back` instead, the skill lives behind a [followed source link](../targets/configuration.md#follow_source_links) whose target is away. Nothing to prune: mount the drive or restore the checkout and run `skillshare sync`.

While a followed source link is unavailable, `sync` prunes nothing, so a broken link it would otherwise prune is reported as `broken symlink kept while a source link is unavailable` with a warning instead of an error. `sync` removes it once the link is back.

If the line says `kept N skills from <folder>, which is empty` instead, the skills' source folder has nothing in it. Connect its drive and run `skillshare sync`. If you deleted the skills on purpose, delete the empty folder too, or run `skillshare sync --force`. For agents or extras files, run `skillshare sync agents --force` or `skillshare sync extras --force` instead. If it says `which cannot be read`, check the folder's permissions and its drive, then run `skillshare sync`; `--force` keeps those links too.

If the line says `broken link skillshare did not create, kept` instead, the link points outside the source and the manifest does not record it, so another tool or you made it. `sync` keeps it, and the `broken_symlinks` check is `warning` instead of `error` in `doctor --json`. Delete the link yourself if it is stale. A broken link under a name the manifest does record is reported as a broken symlink once no skill in the source uses that name, because `sync` prunes it.

### "Skills without SKILL.md"

Skill folders missing required file:

```bash
# Add SKILL.md to each skill, or remove the folder
skillshare new my-skill  # Creates proper structure
```

### "Link not supported"

`doctor` links a test folder inside the system temp directory (`%TEMP%` on Windows, `$TMPDIR` or `/tmp` elsewhere). On Windows that link is an NTFS junction, which needs neither Administrator nor Developer Mode, so turning on Developer Mode does not fix this error. The `junction error:` line in the message shows why Windows refused. Check that the temp directory:

1. Is on a local NTFS drive, not FAT32, exFAT, or a network share (junctions only work on NTFS)
2. Is writable by your account, and not blocked by antivirus or security software

This check does not test file links. Without Developer Mode, agents and extras that link single files are copied instead; see [Windows troubleshooting](../../troubleshooting/windows.md#file-links-need-windows-developer-mode-copying-instead).

## Example Output with Issues

```
Environment
✓ Config       ~/.config/skillshare/config.yaml
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Links        supported
! Git          3 uncommitted changes
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified
! Skills without SKILL.md: test-dir, temp

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
! codex     skills  linked · merge · needs sync
✓ cursor    skills  merged · merge · 6 shared
! claude    1 skill not synced · 2/3 linked
✗ cursor: 2 broken symlinks: old-skill, removed-skill

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        2 items, 45.2 KB · oldest 3 days

Version
✓ CLI          1.2.0
✓ Skill        0.16.0
  Update       v1.2.0 → v1.3.0 available

✗ 1 error, 5 warnings · 0.6s

Next
  skillshare sync          bring the targets up to date
  brew upgrade skillshare  update to v1.3.0
```

A `nix profile` install gets `nix profile upgrade skillshare` as its Next line. When NixOS or Home Manager provides skillshare, the Update row says to update your Nix configuration and rebuild, and there is no Next line for it.

A uv, pipx or pip install gets its installer's command as its Next line, such as `uv tool upgrade skillshare-cli`.

## Exit Codes

| Condition | Exit Code |
|-----------|-----------|
| All checks pass (or warnings only) | `0` |
| Any check has `error` status | `1` |

## JSON Output

In global mode, unknown keys in `config.yaml` produce a warning. For example, change `targets.claude.skills.excludes` to `targets.claude.skills.exclude`. The misspelled key has no effect, so sync can still copy or link skills you meant to exclude. The JSON check is `config_unknown_keys`.

In global mode, `skillshare doctor` warns when a setting in `sources` overrides a legacy key. Update the nested value and remove the redundant key. `sources.skills` → `source`, `sources.agents` → `agents_source`, `sources.extras` → `extras_source`. (`--json` → `shadowed_source_settings`)

Use `--json` for machine-readable output in CI pipelines and automation:

```bash
skillshare doctor --json
```

```json
{
  "checks": [
    { "name": "source", "status": "pass", "message": "Source: ~/.config/skillshare/skills (12 skills)" },
    { "name": "skillignore", "status": "pass", "message": ".skillignore: 3 patterns, 2 skills ignored", "details": ["test-*", "vendor/", "!important", "---", "test-draft", "vendor/lib"] },
    { "name": "sync_drift", "status": "warning", "message": "claude: 1 skill(s) not synced (7/8 linked)", "details": ["new-skill"] },
    { "name": "shared_target_paths", "status": "warning", "message": "1 shared target path(s) — enabled targets writing to the same directory may produce duplicate skills in runtime pickers", "details": ["~/.agents/skills ← universal, warp"], "suggestions": ["Choose one authoritative target for ~/.agents/skills; preview removing duplicate targets with `skillshare target remove <name> --global --dry-run` (currently: universal, warp)."] },
    { "name": "broken_symlinks", "status": "error", "message": "cursor: 1 broken symlink(s)", "details": ["old-skill"] }
  ],
  "summary": { "total": 14, "pass": 12, "warnings": 1, "errors": 1, "info": 0 },
  "version": { "current": "0.17.4", "latest": "0.18.0", "update_available": true }
}
```

Check statuses: `pass`, `warning`, `error`, `info`. The `info` status is used for informational checks (e.g., `.skillignore` not found) that are neither passing nor failing. Info checks count toward `total` but not toward `pass`, `warnings`, or `errors`.

Some warning checks (e.g. `shared_target_paths`, `cross_target_discovery`) also include an optional `suggestions` array with actionable remediation steps. The field is omitted when there is nothing to suggest.

`cross_target_discovery` also lists its overlaps in an optional `overlaps` array, one entry per folder a target also reads: `scanner`, the writers in `targets`, `path`, the `skills` it loads from there, `unknown` when those cannot be told, `turn_off_skills` when turning the scanner's skill sync off loses none of its skills, and `skip_var` when an environment variable makes its tool skip the folder. Its last `details` lines describe the same overlaps, one each.

### CI Example

```bash
# Fail pipeline if doctor finds errors
skillshare doctor --json | jq -e '.summary.errors == 0'

# Extract warnings for notification
skillshare doctor --json | jq '[.checks[] | select(.status == "warning")]'
```

:::tip Web Dashboard
The **Health** tab under **Settings** in the web dashboard (`skillshare ui`) shows the same checks as `doctor --json`, listed by area with filter toggles. A check reported many times, such as one bundled reference per broken link, shows as one entry; select it to see every finding, grouped by file. The page counts checks, not findings, so its totals can be lower than the `doctor` summary.
:::

## See Also

- [status](/docs/reference/commands/status) — Quick status check
- [sync](/docs/reference/commands/sync) — Fix sync issues
- [upgrade](/docs/reference/commands/upgrade) — Update CLI and skill
