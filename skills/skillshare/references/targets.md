# Target Management

Manage AI CLI tool targets (Claude, Cursor, Windsurf, Firebender, etc.). Use `skillshare target list --json` to inspect configured targets; avoid assuming skill
and MCP client support are identical.

## Removing a target

`target remove` turns managed agent links into local copies independently of skills.
Links stay if another target uses the same agents folder or the folder is the source.
If the agents source is unavailable or empty, reconnect it before retrying.
Use `--force` only to discard unavailable links without copies.

## Global Targets

The global CLI resolves relative target paths from the current directory. Use absolute or `~/` paths in the dashboard and global YAML.

Pi Roam (`pi-roam`) uses `~/.config/pi/skills` and optionally `~/.config/pi/AGENTS.md`.
Use `skillshare project add ~/work/shop --target pi-roam` for a registered project
or `skillshare init -p --targets pi-roam` for repository mode. Both use `.pi/skills`,
which Pi CLI can also read. Manage Roam plugins and MCP separately.

Global `pi` and `omp` skills, `AGENTS.md` and `APPEND_SYSTEM.md` follow
`PI_CODING_AGENT_DIR`, after trimming whitespace; empty or relative values are ignored.
With both targets on they share that folder: if their filters, mode or naming differ, each
sync undoes the other, so run `skillshare target pi --skills=false` (or `omp`). When the
variable matches an OMP or Pi account's `config_dir` (including a symlink), plain `pi` and
`omp` keep their own folders. `init` offers them only when `~/.pi/agent` or `~/.omp` exists.
A saved OMP skills path stays pinned, its default included. Explicit skills paths and
account `config_dir` take precedence; project skills stay `.pi/skills` and `.omp/skills`.

```bash
skillshare target list                        # List all targets
skillshare target claude                      # Show target info
skillshare target add myapp ~/.myapp/skills   # Add custom target
skillshare target add claude-work --agent claude --config-dir ~/.claude-work   # Another account of an Agent
skillshare target remove myapp                # Remove target (safe)
```

Another account (`agent` + `config_dir` in config.yaml): `--agent` accepts `claude`
(`CLAUDE_CONFIG_DIR`), `codex` (`CODEX_HOME`), `opencode` (`OPENCODE_CONFIG_DIR`), `pi` and `omp` (both use
`PI_CODING_AGENT_DIR`), and `muse` (what Muse reads as `$XDG_CONFIG_HOME/muse`, a folder named `muse`). The skills path follows the directory (`<config_dir>/skills`
for Codex, OpenCode, Pi, OMP and Muse, even though Codex also
reads the shared `~/.agents/skills`); Claude, OpenCode and Muse also have an agents directory. Any number of
accounts can be added, and the target name is also valid in `mcp.targets` and a server's
`targets`. Optional `--cli <executable>` (`cli:` in config.yaml) runs the account's plugin
commands with a compatible CLI, such as `omo` for Pi: a name on PATH or an absolute path, no
arguments, shell aliases not seen. It also starts the account in `skillshare run`, and an
OpenCode account's hooks ask it for the version. A Muse account gets plugins only
with `--data-dir <dir>` (`data_dir:`): the folder its Muse reads as `$XDG_DATA_HOME/muse`,
named `muse`, never `~/.local/share/muse`. OMP accounts support
skills, instructions, files, MCP and native code hooks, and are plugin targets when
`config_dir` is a named profile's agent directory, `~/.omp/profiles/<name>/agent`.

Start an Agent on a target's account, in the current folder (macOS and Linux):

```bash
skillshare run                              # List targets that can be started (--json)
skillshare run claude-work -p "hi"          # Everything after the target goes to the Agent
skillshare run --dry-run claude-work        # Program, arguments, variable names; no values
```

`run`'s own options go before the target. It uses the global config and writes nothing. An
exported key such as `ANTHROPIC_API_KEY` can win over the account's login: name it in the
target's `unset_env: [ANTHROPIC_API_KEY]` (config.yaml only) to remove it for `run`.
`target list --json` gives accounts `agent`, `configDir`, `env` and `unsetEnv` for scripts;
OpenCode accounts have no `env`, so start those with `run`. `run` opens an interactive
Agent: do not call it from inside an Agent unless the user asks.

Instruction file of a custom target (`instructions` in config.yaml; `target add` has no
flag for it, the dashboard sets it in the Custom target dialog or the target's file tab):

```yaml
targets:
  myapp:
    path: ~/.myapp/skills
    instructions:
      path: ~/.myapp/AGENTS.md   # global: absolute or ~/; project: relative to the root
      import: true               # the tool follows @path lines
```

Other files a tool reads (`files` in config.yaml, dashboard only): each entry is relative
to the tool's folder (`~/.pi/agent` or `PI_CODING_AGENT_DIR` for pi; `.pi` in a project) and gets its own tab.
Pi and oh-my-pi already get `APPEND_SYSTEM.md`. Removing an entry never deletes the file.

```yaml
targets:
  pi:
    files: [SYSTEM.md, prompts/review.md]
```

## Claw Code, DeepSeek Harness and GitLab Duo

Built-in skills targets: `claw` uses `~/.claw/skills` globally and `.claw/skills` in projects. `CLAW_CONFIG_HOME` selects `<CLAW_CONFIG_HOME>/skills`; empty or whitespace-only values use the default `~/.claw/skills`. Claw Code also scans the project `.agents/skills` root and the shared `.omc/skills`, `.codex/skills` and `.claude/skills` roots, and `~/.claude/skills/omc-learned`. The `claw-code` alias selects this target.

`deepseek-harness` uses `~/.dsh/skills` globally and
`.dsh/skills` in projects; `gitlab-duo` uses `~/.gitlab/duo/skills` globally and
`skills` in projects. Windows Duo defaults to `%APPDATA%\GitLab\duo\skills`.
Run skillshare with the same `CLAW_CONFIG_HOME`, `DSH_HOME`, `GLAB_CONFIG_DIR`, or `XDG_CONFIG_HOME`
overrides as the tool (and the tool folder variables under "Targets under ~/.config"); an explicit skills path stays pinned. Other native overrides,
including `DSH_AGENTS_HOME`, require an explicit target path.
Duo must enable experimental global discovery with
`glab duo cli --enable-global-skills true` or `GITLAB_ENABLE_GLOBAL_SKILLS=true`.
Both tools also read the default shared `~/.agents/skills` directory.

## Targets under ~/.config

With an absolute `XDG_CONFIG_HOME`, skillshare moves the `~/.config` folders of `crush` (`crush`, `agents`), `kilocode` (`kilo`), `muse` and `opencode` under it on every platform, `goose` on Linux and macOS, and `zed` on Linux. Run skillshare with the tool's value. A skills or agents path in `config.yaml` that is the `~/.config` default moves too; any other path stays as written. `init`, `target add` and the dashboard save the default, not the folder a variable gives.

Each tool's own absolute folder variable moves its files, and wins over `XDG_CONFIG_HOME`: `CLAUDE_CONFIG_DIR`, `COPILOT_HOME`, `GROK_HOME`, `HERMES_HOME`, `KIMI_CODE_HOME`, `CONTINUE_GLOBAL_DIR`, `LETTA_CONFIG_DIR` and `VIBE_HOME` move everything skillshare keeps in that tool's folder (skills, and agents and instructions where the target has them); `CODEX_HOME` moves `AGENTS.md` and the scanned `~/.codex/skills`, while skills stay in `~/.agents/skills`; `OPENCODE_CONFIG_DIR` moves OpenCode's skills, agents and `AGENTS.md`; `PI_CODING_AGENT_DIR` moves Pi's and OMP's files (see Global Targets); `KILO_CONFIG_DIR` moves only Kilo's `AGENTS.md`; `GOOSE_PATH_ROOT` moves `.goosehints` and the scanned `~/.config/goose/skills` to `<root>/config`; `CRUSH_SKILLS_DIR` moves Crush's skills. Give absolute values: Goose ignores relative ones, Letta Code refuses them and the others resolve them from where the tool starts. Without `CRUSH_SKILLS_DIR`, Crush's `options.global_skills_paths` (`~` and leading `$VAR` expanded) in its system, global or data `crush.json` (`CRUSH_GLOBAL_CONFIG`, `CRUSH_GLOBAL_DATA` honored), or in plain top-level `option global-skill-path` lines of its global `crushrc` and plugins (read, never run; reading stops at a line that may `exit` or `return`), does the same: skills go to Crush's own skills folder if listed, else the first entry. Other lines (conditions, loops, functions, commands, script-set variables) are skipped; pin an explicit skills path then. A project's own Crush config does not move the target; if it sets the list, the target's folder must be in it. A `CLAUDE_CONFIG_DIR`, `CODEX_HOME` or `OPENCODE_CONFIG_DIR` equal to an account's `config_dir` leaves the plain target in the tool's own folder.

## Crow

Crow reads `~/.agents/skills`, the `universal` folder. In a project it reads `.agents/skills` and the `skills/` folder of every other hidden folder up to the Git root. When `~/.agents/crow` exists, `skillshare init` lists Crow under `universal` so the shared folder syncs once. In a project, use `skillshare target add crow -p`.

## WorkBuddy

`workbuddy` syncs skills to `~/.workbuddy/skills` globally and `.workbuddy/skills`
in projects. It does not sync WorkBuddy MCP settings.

## CUGA Agent

`cuga` is a project target only: `.cuga/skills`. CUGA reads it only with
`[skills] enabled = true` in its `settings.toml` and while `[skills] root` keeps
its default `cuga`.

## Skills Off

For a tool that already reads another target's folder (Pi and OMP also read `~/.agents/skills`
of `universal`), stop syncing skills to it so it does not find each skill twice. Agents, MCP
servers and instructions stay managed.

```bash
skillshare target pi --skills=false --dry-run   # Preview what is removed
skillshare target pi --skills=false             # Save skills.enabled: false, remove links into the source
skillshare target pi --skills=true              # Back on; next `skillshare sync` syncs again
skillshare target add gemini ~/.gemini/skills --no-skills   # Add with skills off
```

Merge mode removes the links; symlink mode removes the folder link; copy mode keeps the
copies and lists them apart (the tool still loads them; delete them to avoid duplicates);
a folder an enabled target also writes to, directly or through a symlink, is left alone; a folder that is the user's own
symlink to another directory stays, and only the links into the source go from that directory.
`sync`/`diff`/`status`/`doctor` skip the target's skills. `--skills` cannot be combined with include/exclude flags in one
command. Works with `-p`.

When `sync` warns that two targets "sync skills to <folder> with different settings, so each
sync undoes the other", run the `skillshare target <name> --skills=false` it prints. For a
project target (`<project>@<tool>`) it prints `skillshare project edit <root> --target <other tools>`,
which drops only that tool, or `--no-skills` when it is the project's only target.
When the kept target "syncs no skills" (a project that declares none), it only prunes the
folder; stop the other targets with the printed command.

## Skill Listing Limit

Claude Code, Codex, Copilot, Qwen Code and Antigravity show only part of a long skill listing.
`sync` and `analyze` warn `Skill listing is over the Agent's limit` with the estimate and what the
Agent then hides. Raise the limit on the global target the warning names (an account target with
its own `config_dir` has its own limit), and a global `sync` writes it to the Agent:

```yaml
targets:
  claude:
    skills:
      listing_budget: 0.02   # Claude Code: share of the context window (skillListingBudgetFraction)
  codex:
    skills:
      listing_budget: 8000   # Codex: tokens, up to 10000 (skills.max_context_tokens)
```

The universal target gets Codex's limit and setting, since Codex reads `~/.agents/skills`.
Claude Code and VS Code (the copilot target) do not list skills with `disable-model-invocation: true`, so they do not count there.
Claude Code's share is compared in characters at a 1M window (30,000 by default); a session on a 200K window
gets a fifth of that and can hide descriptions without a warning. Codex's default is compared at 272K (5,440 tokens).
Copilot (VS Code's limit; Copilot CLI documents none) and Qwen Code count characters, and
Antigravity tokens it shares with MCP tools, whose counted definitions the comparison adds; for them
`listing_budget` only changes the comparison. `sync --dry-run` previews the write. A value set or changed outside skillshare is
reported, never overwritten, and stays the limit compared, as the Agent's own value does when
`listing_budget` is invalid or two targets set different values for one key. Each write keeps a backup of the replaced value and a journal under
`listing/` in the state directory, so the next `sync` finishes an interrupted one. Removing
`listing_budget` removes the key on the next `sync`. Project
targets compare only. `CLAUDE_CONFIG_DIR` and `CODEX_HOME` are followed; a sync run with the variable and one without
it each write their directory, and both follow `listing_budget` until it is removed.
Disabling unused skills is the other fix.

## Project Targets (`-p`)

```bash
skillshare target list -p                              # List project targets
skillshare target claude -p                       # Show project target info
skillshare target add windsurf -p                      # Add known target
skillshare target add custom-tool ./tools/skills -p    # Add custom path (relative)
skillshare target remove windsurf -p                   # Remove project target
```

**Config format** (`.skillshare/config.yaml`):

```yaml
targets:
  - claude                    # Short: known target, merge mode
  - name: cursor                   # Long: with explicit mode
    mode: symlink
  - name: custom-ide               # Long: with custom path
    path: ./tools/ide/skills
    mode: merge
```

## Project Folders From the Global Config (`projects`)

Use when projects should get **different** skills. Global targets already give every project the same set; project mode (`-p`) keeps the setup in the repo for teammates. For personal projects, add folders with `skillshare project add`; they are saved under `projects:` in the global config, or on this machine only with `--machine-local`. One `skillshare sync` writes them all.

```yaml
projects:
  ~/work/shop-web:
    targets: [claude, cursor, codex]   # tools used there; paths are derived
    skills: { mode: copy, include: ["frontend-*"] }   # present = on, empty = all
    agents: {}
```

- Shows up in `sync`/`status`/`diff` as `<name>@<target>` (e.g. `shop-web@claude`). Tools sharing a folder (`.agents/skills`) are one target.
- A missing folder is skipped with a warning, never recreated.
- With agents on, a tool with no project agents folder (e.g. `codex`) gets none; when no tool of the project has one, `project add`/`edit`/`sync` warn `No agents folder: <tools>`.
- `skillshare target` and `collect` ignore these; use `skillshare project` or the dashboard's Projects page. The Skills page's **Set targets** menu also switches skills on or off per project.
- MCP for the same folders lives under `mcp.projects` (see [mcp.md](mcp.md)).

### Manage projects with `project`

```bash
skillshare project list --json
skillshare project show shop-web --json
skillshare project add ~/work/shop-web --target claude,codex --skills-mode copy --agents --dry-run
skillshare project add ~/work/shop-web --target claude,codex --skills-mode copy --agents --sync
skillshare project edit shop-web --skills-include 'frontend-*' --skills-exclude=
skillshare project edit shop-web --add-exclude legacy-review   # keeps the other patterns
skillshare project edit shop-web --name= --skills-mode= --skills-naming=
skillshare project sync shop-web --json
skillshare project remove shop-web --dry-run --json
skillshare project remove shop-web --yes --json
skillshare project add ~/work/scratch --target claude --machine-local --dry-run
skillshare project localize shop-web --dry-run --json
skillshare project share scratch --dry-run --json
skillshare project add ~/work/suite --scan . --scan .worktrees --target codex --dry-run --json
```

If a rename would change which skills or agents reach the project, the CLI and API list the changes and stop before saving. To keep a skill limited to `app@claude` when renaming `app` to `shop`, add `shop@claude` to its `targets` first. Remove the old name after the rename.

Always global (explicit `-g` accepted, `-p` rejected), even inside a project. Add requires
an existing root and `--target` (repeat or comma list); skills default on, agents off.
Show/edit/sync/remove accept an effective name or root; use `./path` to select a relative
root explicitly. Ambiguous name/root matches fail instead of choosing one.

Edit changes only supplied settings. `--target`, `--skills-include`, `--skills-exclude`,
`--agents-include`, and `--agents-exclude` replace their lists; repeat filter flags for
multiple patterns, use an empty value to clear. To change single patterns and keep the rest, use
`--add-include` / `--add-exclude` / `--remove-include` / `--remove-exclude` (skills) or
`--add-agent-include` and so on (agents), as with `target`: edit only, never together with the
replacing flag for the same list, and only while that resource is on and not in symlink mode
(they never turn it on). Removing the last include pattern syncs every skill again. `--skills` / `--no-skills` and
`--agents` / `--no-agents` toggle resources. Any resource setting turns on that resource
when it is omitted from the project. Enabling an existing resource keeps its settings.
`--skills-mode` / `--agents-mode` accept merge, symlink or copy; an empty value inherits.
`--skills-naming` accepts flat, standard or prefixed; empty inherits. There is no agents
naming flag, and agents filters with symlink mode are rejected. `--git-exclude` /
`--no-git-exclude` set `git_exclude` (default: `projects_git_exclude`): each sync rewrites a
`# BEGIN/END SKILLSHARE PROJECT <root>` block in the checkout's `info/exclude` listing what it
delivered there (transform-extension outputs included); add/edit and dashboard saves rewrite
it at once, `project remove` drops it; tracked paths are left out and `doctor` warns.

A `projects:` entry can list `extras` with the fields of a top-level extra. `source` defaults
to `projects/<name>` under the extras source (relative resolves against it); `targets` default
to the folder (relative paths resolve against it and cannot leave it). They sync with
`sync --all` / `sync extras` / `project sync` / `--sync` as `<name>@<extra>`, skip a missing
folder, move with `localize`/`share`, show in `project show` (`extras` in JSON), and
`project remove` restores their targets. Renaming the project writes
`source: projects/<old name>` on extras without one, so they keep their folder. A project
later given the old name defaults to that folder too; set `source` on one of them. A
top-level directory extra whose source holds theirs (one named `projects`) fails sync. The
`skillshare extras <project>@<extra>` and the dashboard Extras page edit them (target paths
relative to the folder; `remove --prune` clears what they delivered).

`--dry-run` / `-n` previews add/edit/sync/remove/localize/share without writes or prompts. `--sync`
on add/edit saves first and syncs only that project, without force. On sync failure,
exit 1 does not undo the saved registration: inspect `sync.failed` and retry with
`project sync`. List JSON is `{ "projects": [] }`, show JSON wraps `project`, and
mutation JSON includes `action`, `project`, `applied`, `affected`, and `warnings`.
No-op edits report `applied: false, unchanged: true`.

`--scan DIR` (add only, repeatable, relative to the root) also registers each Git checkout
below DIR (`.git` folder or worktree `.git` file) as an ordinary project with the same
settings. Hidden folders below DIR, `node_modules` and links are skipped; missing or
unreadable folders are skipped with a warning. It only adds:
registered folders (root included) are `kept` or, with different settings, `skipped`;
checkouts with their own `.skillshare/` are `skipped` (`skip`: `own-config`, or
`still-registered` if already registered: sync still writes to them). A name clash names the checkout
from its path (`.worktrees/app-a` → `worktrees-app-a`). JSON adds a `scan` array of
`root`, `path` (`.` for the root), `name`, `result`, and for a skipped folder
`skip` and `reason`; with `--sync`, each row's `sync` and `error`. Rerun it after a new clone or worktree.

Removal asks for confirmation unless `--yes` or previewing; JSON removal requires
`--yes` unless previewing. Whole-folder links are removed; merge links become local
copies while source content exists; copy files remain and their manifest is removed.
Agents stay. Inspect `detach` and `registration` after failure: earlier detaches can
remain even when a later detach or save fails. There is no rollback. MCP and hooks
project definitions are outside this command's scope.

## Target Filters

Control which skills and agents sync to each target using include/exclude glob patterns.

```bash
# Add skill filters
skillshare target claude --add-include "team-*"       # Only sync matching skills
skillshare target claude --add-exclude "_legacy*"     # Skip matching skills
skillshare target claude --add-include "team-*" -p    # Project target filter

# Add agent filters
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"

# Remove filters
skillshare target claude --remove-include "team-*"
skillshare target claude --remove-exclude "_legacy*"
skillshare target claude --remove-agent-include "team-*"
```

**Config format** with filters:

```yaml
targets:
  - name: claude
    include: ["team-*", "core-*"]
    exclude: ["_legacy*"]
  - cursor                          # No filters = sync all skills
```

**Pattern syntax:** `filepath.Match` globs — `*` matches any non-separator chars, `?` matches single char.

**Precedence:** Include filters apply first (whitelist), then exclude filters remove from that set. No filters = all matching resources. Agent filters require a target with an agents path, and they are ignored in `symlink` mode. `sync` and `doctor` warn when an include pattern matches nothing, or when exclude removes everything include selected (for example `include: [tdd]` with `exclude: ["t*"]`), since that target then receives nothing. An include list with an exclude pattern made only of `*` (such as `exclude: ["*"]`) is invalid config: sync skips the target, and the `target` and `project` commands and the dashboard refuse to save it.

## Skill-Level Targets

Skills can declare which targets they should sync to via `metadata.targets` in SKILL.md. Top-level `targets` is still supported for older skills, but `metadata.targets` wins when both are present:

```yaml
---
name: enterprise-skill
metadata:
  targets: [claude, cursor]
---
```

- Dashboard target overrides for installed skills take precedence over `SKILL.md`. Without a target list or override, all targets are eligible, subject to filters.
- `check` warns about unknown target names in the `targets` field
- Works with both global and project mode target names
- A different tool matches only when both have the same default skills folder in the mode being synced: `targets: [cursor]` also matches `codex` in a project (both `.agents/skills`), not globally. An agent file's `targets` compares agents folders instead

## Sync Modes

Per-target mode (both global and project):

```bash
skillshare target claude --mode merge         # Per-skill symlinks (default)
skillshare target claude --mode copy          # Real-file copies with manifest tracking
skillshare target claude --mode symlink       # Entire dir symlinked
skillshare target claude --mode copy -p       # Project target mode
skillshare target claude --mode copy --target-naming prefixed  # Several settings are checked together and saved once
```

| Mode | Description | Local Skills |
|------|-------------|--------------|
| `merge` | Individual symlinks per skill (default) | Preserved |
| `copy` | Real-file copies with `.skillshare-manifest.json` | Preserved |
| `symlink` | Single symlink for entire dir | Not possible |

Copy mode is useful for AI CLIs that can't follow symlinks. Use `sync --force` to re-copy all files.

## Unified Target Names

Global and project modes use the **same short names** (e.g., `claude`, `cursor`, `windsurf`). Old project-only names (e.g., `claude-code`) are supported as aliases for backward compatibility.

## Safety

Use `target remove <name>` to detach one target or `target remove --all` to detach every target. Combining a name with `--all` or `-a` fails without changes, even with `--force` or `--dry-run`. When another target uses the same skills folder, only the configuration entry is removed. A user-owned link to a dotfiles folder stays in place and cleanup happens in its destination.
If a skill can't be copied back, its target keeps its links and config entry, and the command exits
with an error; `--all` still removes the targets without a failure. A target
whose links lead into a source folder that is not available or is empty (such as an unmounted drive, also when it is mounted on a folder inside the source) is also kept: ask
the user before adding `--force`, which removes the links and the target without copying those skills back.

If you remove the account `work`, check the warnings for plugin bindings and MCP targets. Run `skillshare plugin remove review --target work -g` to drop just that binding. This leaves the former account’s native installation alone. For each affected MCP server, run `skillshare mcp edit docs --target cursor -g` to reassign it or `skillshare mcp remove docs -g` to remove it. Replace the example names with yours. If `mcp.targets` includes `work`, remove it there first. Finish all repairs before syncing.

Inspect whether a path is a symlink before filesystem operations. Removing a symlink
itself and traversing its target are different operations; `target remove` handles the
managed relationship without requiring manual recursive deletion.

Project add can be repeated with identical settings: it returns unchanged and
still honors `--sync`. Different settings require `project edit`. Edits detach
dropped skill paths, preserving paths owned by surviving enabled targets and
all agent files. Partial failures report completed detach work and whether the
registration was saved. Merge-mode links into a source folder that is not available or is empty
(such as an unmounted drive) cannot be copied back, so `project remove` and an edit that
drops them change nothing and fail: ask the user before adding `--force`, which removes
the links without copying those skills back. CLI and dashboard project mutations share a config
lock and reload after acquisition; other config writers remain outside it.

## Where projects are saved

A project is saved in `config.yaml` (`origin: shared`, default) or in this machine's registry (`origin: local`). `project add --machine-local` saves on this machine only; `projects_storage: machine-local` in `config.yaml` makes that the default, and `add --shared` overrides it. A project change that writes `config.yaml` is refused when that file fails without this machine's registry, such as a duplicate name a local rename hides; change the project being saved, or the other one in `config.yaml` (`edit` changes only the local copy of a local project). Edits and removals stay where the project is saved; removing a `config.yaml` project removes it for every machine using that file. A local entry replaces the whole `config.yaml` entry at a normalized root (`sharedCopy: true` in JSON); removing it deletes only the local copy, the `config.yaml` version applies again (`remaining` in JSON), and `remove --shared` deletes both. Removal keeps the folder's `mcp.projects` and `hooks.projects` entries and warns for each; delete them on the dashboard's Projects page or in `config.yaml`. `localize` copies a `config.yaml` project to this machine without detach, sync, or `config.yaml` changes. `share` moves a local project into `config.yaml` and deletes the local copy; when `config.yaml` has different settings it asks, and needs `--yes` with `--json`. Both repeat as noops. Exclusions saved by v0.29.0 stay until the project is added again. JSON adds `origin` and `originPath`. All project commands skip startup maintenance. Storage: `$XDG_STATE_HOME/skillshare/projects/<identity>.yaml`, otherwise `~/.local/state/skillshare/projects` on Unix or `%LOCALAPPDATA%\skillshare\state\projects` on Windows. Identity follows the resolved config destination, so config symlink aliases share state. Moving the destination starts fresh. Reads create nothing; invalid state fails closed. Duplicate names at distinct roots and duplicate normalized roots in one layer fail.

The dashboard Convert action writes `config.yaml` and refuses locally hidden or overridden roots. Raw editor submissions are validated with the local overlay. Project mutations lock and reload; candidates reject changed shared/local snapshots before detach or write. General shared writers do not use this concurrency guard.
