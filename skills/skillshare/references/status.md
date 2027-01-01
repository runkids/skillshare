# Status & Inspection Commands

Commands with auto-detection run in project mode when a project config (`.skillshare/config.yaml` or `skillshare/config.yaml`) is found. Use `-g` to force global.

## status

Overview of source, targets, and sync state.

```bash
skillshare status          # Auto-detects mode
skillshare status -g       # Force global
skillshare status --json   # JSON output (global and project)
```

Project mode output includes: source path, targets with sync mode, remote skills list.

**Sync drift detection:** Warns when a skill a target should have is not in place yet (merge and copy modes). Example: `! 3 skills not synced — run skillshare sync`. Run `skillshare sync` to fix.

**Filter warnings:** `status` also reports an include filter that matches nothing and an exclude filter that removes everything the include selects, for skills and agents. In `--json` they appear as `filter_warnings` on each entry in `targets` and `agents.targets`. An include list with an exclude made only of `*` is invalid config that sync skips; status reports it as `invalid config, sync skips this target: ...`.

**Agents extension:** when a target's agents extension cannot be loaded, `status` says `agents extension unavailable: ...` with the reason, because `sync` fails for that target's agents. In `--json` the reason is `extension_error` on the entry in `agents.targets`.

In Windows copy fallback, agent counts in `status` and `doctor` distinguish identical unowned files as `local preserved` (for example, `0/1 linked, 1 local preserved`). Up-to-date managed copies still count as linked.

## diff

Show differences between source and targets. Interactive TUI on TTY, plain text otherwise.

```bash
skillshare diff                # Interactive TUI (default on TTY)
skillshare diff claude         # Specific target
skillshare diff --stat         # File-level changes (plain text)
skillshare diff --patch        # Full unified diff (plain text)
skillshare diff --no-tui       # Plain text, skip TUI
skillshare diff --json         # JSON output (implies --no-tui)
skillshare diff -p             # Project mode
skillshare diff -g             # Force global
```

Suggested commands keep an explicit `-g` or `-p`. For example, inside a project, follow `skillshare diff -g` with `skillshare sync --force -g` only if you intend to replace local copies in global targets. Omitting `-g` would sync the project instead.

TUI features: left panel target list with status icons (`✓`/`!`/`✗`), right panel detail with categorized diffs. Enter expands file-level diff. `--stat` and `--patch` imply `--no-tui`.

## list

List installed skills. Interactive TUI on TTY, plain text otherwise.

```bash
skillshare list                # Interactive TUI (default on TTY)
skillshare list react          # Filter by name/path/source
skillshare list --type local   # Filter by type: tracked, local (includes local-path installs), github
skillshare list --status disabled # Filter by status: all (default), enabled, disabled
skillshare list --sort newest  # Sort: name (default), newest, oldest
skillshare list --verbose      # Detailed plain text view
skillshare list --json         # JSON output (recommended for AI usage)
skillshare list --no-tui       # Plain text, skip TUI
skillshare list -g             # Force global
```

TUI features: fuzzy filter (type to search), detail panel (description, path, files, synced targets). Use `--json` for programmatic inspection: `skillshare list --json | jq '.[] | {name, source, type}'`.

## search

Search GitHub for skills (repos containing SKILL.md).

```bash
skillshare search <query>           # Interactive (select to install)
skillshare search <query> --list    # List only
skillshare search <query> --json    # JSON output
skillshare search <query> -n 10     # Limit results (default: 20)
```

**Requires:** GitHub auth (`gh` CLI or `GITHUB_TOKEN` env var).

A result (or a `--hub` entry without `skill`) that is a whole repository or ZIP with several skills opens a second picker for which to install. Without a terminal, use `skillshare install <source> -s <names>` instead.

**Query examples:**
- `react performance` - Performance optimization
- `pr review` - Code review skills
- `commit` - Git commit helpers
- `changelog` - Changelog generation

## doctor

Diagnose configuration and environment issues. Also checks sync drift for skills, agents and extras, plus MCP servers, hooks and plugins (offline; `mcp check --live` and `plugin check` go further). A skills, agents or extras target folder that is, or sits under, a link to a missing place is an error; `sync` refuses it and never deletes the link, except where symlink mode replaces the target's own link. Remove a link an older sync left; ask before removing one the user made.

In global and project mode, each first-level symlink or Windows junction in the skills source gets a line. With `follow_source_links` off (default) it is info: discovery does not follow it, so its contents are invisible to skillshare; set `follow_source_links: true` in the global or project config to follow such links one level. With it on, the line says `followed as a directory`, or warns `not followed: <reason>` (target missing, source root, or sync target overlap); target links behind an unavailable link are reported as kept, not as broken links to prune; while any link is unavailable, sync prunes nothing, so other broken links it would prune are reported as kept too. With no such links, it adds no output. In `doctor --json`, each link is an `undeclared_source_links` check with status `info` or `warning`.

A first-level link to a folder, or to a missing place, in the agents source is info too: agent discovery never follows it, and `follow_source_links` does not apply to agents. Move the agent files into the agents source, or link each `.md` file instead. A link named `*.md` counts as an agent and gets no line. In `doctor --json`, each reported link is an `agents_source_links` check.

In project mode, a `.skillshare/skills.lock.json` that cannot be read, such as after a merge conflict, is a `lockfile` error; without a problem the check is not listed. The same goes for `project_agents`: an error for an unreadable `.skillshare/agents.lock.json`, a warning for a tracked agent repo that `agents/.gitignore` names but `config.yaml` does not. `source_logins` is a warning for a source URL in `config.yaml` or the lockfile that holds a login, as older releases wrote it.

In project mode with a `hermes` target, `hermes_project_skills` warns when Hermes will load none of the synced skills: the project folder does not hold `.git`, Hermes has `skills.project_discovery` off, or the project is not trusted yet (`hermes skills trust`, Hermes 0.20.3 or later). It reads the Hermes home (`HERMES_HOME`, or `~/.hermes`) and says nothing about trust when another Hermes profile is active.

Hidden `.skillshare-*` folders that an interrupted install, update or `collect` left in the source are a `leftover_folders` warning. They are not skills, and `commit`, `push` and `pull` leave them out. Doctor suggests `skillshare uninstall <folder>` (moves it to trash), or renaming it back when it is the only copy of the skill; never delete one without checking that.

The `git_status` check warns about what `commit` and `push` refuse: an invalid `git_root`, a repository in another folder than `git_root` selects, and a nested repository that is neither ignored nor a submodule. Its suggestion says how to fix it.

A skill installed more than once from the same repository and path, from any branch (for example once at the top level and once into a group folder) is a `duplicate_installs` warning: every copy syncs, and a target exclude for one copy's name misses the others. Its suggestion disables all but one copy (`skillshare disable tdd` writes `/tdd` when `matt-pocock/tdd` also exists, so only the top-level copy stops). `status` shows the count as `· N installed twice` and `duplicate_count` in JSON.

```bash
skillshare doctor
```

## analyze

Use `skillshare analyze --json` to inspect description/body size and estimated context
cost per target. Estimates describe loaded skill text, not measured billing or cache savings.
Use `--no-tui` for plain terminal output. A whole-source run also lists MCP tool-definition
tokens per MCP target (and `--json` adds `mcp`) once `skillshare mcp check --live` has counted
servers. The lint warns when a SKILL.md body passes 500 lines (`body-too-long`) or about 5000
tokens, when name and description pass about 300 tokens, and on hidden files or symlinks in
the skill folder. `skillshare analyze --fail-on error` (or `warning`) exits 1 when any source
skill has lint issues at that severity or worse, for CI.

For Claude Code, Codex, Pi and OMP targets (and targets they read, such as `universal`), `analyze` also reads the tool's own session logs
(read-only; for Pi also the folder `PI_CODING_AGENT_SESSION_DIR`, or an absolute or `~` `sessionDir` in its global
`settings.json`, names, but not `--session-dir` or a relative or project `sessionDir`) and adds `usage` to each skill (`count` in the last 30 days, `last_used`, and for
Claude `by_user`/`by_agent`) and to the target (`unused_skills`, `unused_tokens`). A skill with
`usage.count: 0` is a candidate to disable; a target or skill without `usage` has no data,
which is not the same as unused. `usage.shared` (on a target and on each skill) names other targets that
counted some of the same loads (such as `codex` and `universal`, which share `~/.agents/skills`), so
do not add their counts. `sync`'s budget warning repeats the unused total from the
last `analyze` run, as text and as `unused` on the warning in `sync --json`.

## updates

Automatic release-version checks and notifications are enabled by default.
Use `skillshare updates off` / `on` to save global `updates.auto_check`, even from
a project directory. `skillshare updates --json` reports `enabled`, `configured`
and `envOverride`. `SKILLSHARE_AUTO_UPDATE_CHECK=false` overrides the saved value
without writing it. The CLI, dashboard and compatible desktop app releases share the preference; desktop
support requires an app release that includes skillshare-app#126.
Disabled checks suppress cached notifications, dialogs and desktop version badges.
Manual `skillshare updates check` (CLI version), UI check buttons and upgrades remain
available. Source updates for installed resources are unaffected.

## upgrade

Upgrade CLI binary and/or built-in skillshare skill.

The macOS/Linux install script defaults to `~/.local/bin`, so normal updates do not
need `sudo`. Keep that directory first in PATH; the installer warns if an older
binary takes precedence. Existing installations stay in place, and updates to a
protected custom directory can still require `sudo`.

```bash
skillshare upgrade              # Both CLI + skill
skillshare upgrade --cli        # CLI only
skillshare upgrade --skill      # Skill only
skillshare upgrade --force      # Skip confirmation
skillshare upgrade --dry-run    # Preview
```

**Missing built-in skill:** `upgrade --skill` prompts before installing it;
`upgrade --skill --force` installs without that prompt. Use this only when installation
is requested. `init --skill` also opts in explicitly.

**Disabled built-in skill:** when `.skillignore` disables it, sync leaves it out of
every target not in symlink mode, and `doctor` and `status` warn. Run `skillshare enable skillshare -g && skillshare sync -g`.

**Nix installs:** the CLI binary is never replaced, even with `--force`; `upgrade` prints
`nix profile upgrade skillshare` or says to rebuild the Nix configuration. The skill still updates.

**PyPI installs** (`skillshare-cli` from uv, pipx, pip or pixi): the CLI binary is never replaced, even with
`--force`; `upgrade` prints the installer's command, such as `uv tool upgrade skillshare-cli`. The skill still updates.

**pixi installs** (the `skillshare` conda package): the CLI binary is never replaced, even with `--force`;
`upgrade` prints `pixi global update skillshare`, or `pixi upgrade skillshare` in a pixi project. The skill still updates.

**Built-in skill kept out of Git:** when the source's repository ignores the skill folder and does not
track it, but does not ignore `.metadata.json`, `upgrade` installs it without writing `.metadata.json`
and reports `local to this machine`; `update` does not update it (use `upgrade`). If a `.metadata.json`
that Git tracks still has its entry, the first such `upgrade` removes that entry, which the user
commits once.

**After upgrading skill:** `skillshare sync`

`list` and `status` warn when an enabled `follow_source_links` policy skips an unavailable first-level source link; healthy skills remain in the inventory. With `--json`, warnings go to stderr so stdout stays valid JSON.

The dashboard Updates tab lists followed Git checkouts as information only, with the link name and target path. It does not check, update, or force-retry them; manage them yourself or use `skillshare update <link>` explicitly.

Global `doctor` reports `shadowed_source_settings` when `sources.skills`, `sources.agents`, or `sources.extras` overrides `source`, `agents_source`, or `extras_source`, respectively. Update the nested value and remove the redundant key.
