---
sidebar_position: 1
description: Reference for skillshare target, which adds, removes, lists and configures sync targets, including sync mode, naming and include or exclude filters.
---

# target

Manage sync targets (AI CLI skill directories).

```bash
skillshare target add <name> <path>    # Add a target
skillshare target remove <name>        # Remove a target
skillshare target list                 # List all targets
skillshare target <name>               # Show target info
skillshare target <name> --mode merge  # Change sync mode
skillshare target <name> --target-naming standard  # Change naming
skillshare target <name> --skills=false    # Stop syncing skills
```

## When to Use

- Add a new AI CLI target after installing a new tool
- Remove a target you no longer use
- Change sync mode (merge, copy, or symlink) for a target
- Change target naming (flat, standard, or prefixed) for a target
- Tune compatibility target-by-target instead of forcing one global mode
- Set up include/exclude filters for selective skill syncing
- Stop syncing skills to a tool that already reads another target's folder, while keeping its agents, MCP servers and instructions managed

## Subcommands

### target add

In global mode the CLI saves a relative target path as an absolute path from your current directory. In the dashboard or config file use an absolute path or start with `~/`.

Add a new target for skill synchronization.

```bash
skillshare target add windsurf ~/.codeium/windsurf/skills
```

The command validates:
- Path exists or parent directory exists
- Path looks like a skills directory
- Target name is unique

Add `--no-skills` to add a target without syncing skills to it. Its agents, MCP servers and instructions are still managed, and the skills folder does not need to exist:

```bash
skillshare target add gemini ~/.gemini/skills --no-skills
# Added target: gemini -> ~/.gemini/skills (skills off)
```

See [Skills on or off](#skills-off).

#### Another account of an Agent {#another-account}

If you run a second account of an Agent from its own config directory, such as Claude Code with `CLAUDE_CONFIG_DIR=~/.claude-work`, Codex with `CODEX_HOME`, OpenCode with `OPENCODE_CONFIG_DIR` or Pi with `PI_CODING_AGENT_DIR`, add that directory as a target. Skillshare works out the skills and agents paths from it:

```bash
skillshare target add claude-work --agent claude --config-dir ~/.claude-work
# Added target: claude-work -> ~/.claude-work/skills
```

Add as many accounts as you have, each under its own name. The name also works as an [MCP target](./mcp.md#accounts), so one sync reaches the skills, the agents and the MCP servers of every account.

If the account runs a compatible CLI, such as omo for Pi, `--cli` makes its [plugin commands](./plugin.md#accounts) and [`skillshare run`](./run.md) use that CLI:

```bash
skillshare target add omo --agent pi --config-dir ~/.omo/agent --cli omo
```

A Muse account keeps its plugins apart from yours only with `--data-dir`, the folder that account's Muse reads as `$XDG_DATA_HOME/muse`. With it, the account is also a [plugin target](./plugin.md#accounts):

```bash
skillshare target add muse-work --agent muse --config-dir ~/.muse-work/muse --data-dir ~/.local/share/muse-work/muse
```

`--agent` accepts `claude` (`CLAUDE_CONFIG_DIR`), `codex` (`CODEX_HOME`), `opencode` (`OPENCODE_CONFIG_DIR`), `pi` and `omp` (both use `PI_CODING_AGENT_DIR`), and `muse` (the directory Muse reads as `$XDG_CONFIG_HOME/muse`). A Codex, OpenCode, Pi, OMP or Muse account syncs its skills to `<config_dir>/skills`; Claude, OpenCode and Muse also have an agents directory. Muse accounts support skills, agents, MCP and hooks, and plugins when they have `--data-dir`. OMP accounts support skills, instructions, files, MCP and native code hooks, and plugins when `config_dir` is a named profile's agent directory, `~/.omp/profiles/<name>/agent`. The directory must be absolute or start with `~`, must not be the Agent's default one, and cannot be shared by two targets.

Removing such a target never fails because of MCP: if `mcp.targets` or a server's `targets` still names it, `skillshare target remove` removes the target and warns you to take the name out there too.

If you remove the account `work`, check the warnings for plugin bindings and MCP targets. Run `skillshare plugin remove review --target work -g` to drop just that binding. This leaves the former account’s native installation alone. For each affected MCP server, run `skillshare mcp edit docs --target cursor -g` to reassign it or `skillshare mcp remove docs -g` to remove it. Replace the example names with yours. If `mcp.targets` includes `work`, remove it there first. Finish all repairs before syncing.

### target remove

Remove a target and restore its skills and agents to regular files.

```bash
skillshare target remove cursor           # Remove single target
skillshare target remove --all            # Remove all targets
skillshare target remove cursor --dry-run # Preview
skillshare target remove cursor --force   # The source folder is gone for good
```

**What happens:**
1. Creates backup of target
2. Detects sync mode:
   - **Symlink mode:** Removes the directory symlink, copies source contents back as a real directory.
   - **Merge mode:** Removes only symlinks pointing to source (by path prefix), copies each skill back as real files. Local (non-symlink) skills are preserved.
   - **Copy mode:** Removes `.skillshare-manifest.json`. Managed copies and local skills are preserved as regular directories.
3. Removes target from config

If a skill can't be copied in step 2, the links and the target stay, and the command exits with an error. `--all` still removes the targets without a failure.

If the source folder, or a folder in it such as one you added with [`link`](/docs/reference/commands/link), is not available or is empty, for example because its drive is not connected, its skills cannot be copied back. A target that links to it keeps its links and its settings, and the command exits with an error. Make the source available again, or add `--force` to remove the links and the target without copying those skills. In symlink mode, the empty source folder of a new project, whose `config.yaml` lists no skills, only means that it has no skills yet, so the target is removed.

If another target writes to the same skills folder, such as `codex` and `universal` in `~/.agents/skills`, step 2 is skipped: the skills stay linked for that target, and only the removed one leaves the config.

If the skills folder is another tool's link (a dotfiles manager), the link stays and step 2 runs in the directory it leads to. A target whose folder leads to the same directory as another target's counts as sharing it.

A target with [skills off](#skills-off) has no skills synced, so step 2 is skipped for it too and its skills folder is left as is.

Agent links become plain copies, decided separately from skills: they are left as is only if another target syncs agents to the same folder, or that folder is the agents source. Sharing a skills folder or having skills off does not keep them linked.

If a target's skills cannot be detached or its agents cannot be copied, it stays in the config and the command exits with an error. If an agent link cannot be replaced after that, the command also exits with an error, but the target is already removed. If the agents source is unavailable or empty, reconnect it or use `--force` to remove the links without copies.

If another target's tool also reads the folder, such as goose reading a project's `.claude/skills`, it keeps loading the skills step 2 leaves there, which no longer follow your source. `target remove` warns which targets read them, and `--dry-run` shows the same warning first; delete them if those tools should not load them.

### target list

List all configured targets.

```bash
skillshare target list                 # Interactive TUI (default on TTY)
skillshare target list --no-tui        # Plain text output
skillshare target list --json          # JSON output for CI/scripts
```

#### Interactive TUI

On a TTY, `target list` opens an interactive view: targets on the left, and the selected target's paths, mode and filters on the right. From there you can change a target's sync mode, naming, and include/exclude filters, or remove it (backed up and unlinked, same as `target remove`). The keys are listed at the bottom of the screen.

Changes are saved to config immediately. Run `skillshare sync` to apply them.

Use `--no-tui` to skip the TUI and print plain text instead:

```
claude
  Skills    ~/.claude/skills  merge · flat · merged · 43 shared
  Agents    ~/.claude/agents  merge · 2/2 linked

cursor
  Skills    ~/.cursor/skills  merge · flat · merged · 43 shared, 1 local
  Agents    ~/.cursor/agents  merge · 2/2 linked

codex
  Skills    ~/.agents/skills  symlink · flat · linked

3 targets
```

#### JSON Output {#json-output}

```bash
skillshare target list --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "path": "~/.claude/skills",
      "mode": "merge",
      "targetNaming": "flat",
      "include": [],
      "exclude": [],
      "skillsEnabled": true
    },
    {
      "name": "cursor",
      "path": "~/.cursor/skills",
      "mode": "merge",
      "targetNaming": "standard",
      "include": [],
      "exclude": [],
      "skillsEnabled": true
    }
  ]
}
```

`warning` is added only when the target's config has a mistake: sync would reject it, for example `prefixed` naming outside copy mode, or `skillshare run` cannot start it because an `unset_env` entry is not a variable name.

A target that is [another account of an Agent](/docs/reference/targets/configuration#agent-config-dir) also has what a script needs to start that Agent itself:

```json
{
  "name": "claude-work",
  "agent": "claude",
  "configDir": "/home/me/.claude-work",
  "env": { "CLAUDE_CONFIG_DIR": "/home/me/.claude-work" },
  "unsetEnv": ["ANTHROPIC_API_KEY"]
}
```

| Field | Description |
|-------|-------------|
| `agent`, `configDir` | The Agent and the account's folder, as an absolute path |
| `cli`, `dataDir` | The target's `cli` and `data_dir`, when set |
| `env` | Variables to set. An OpenCode account does not have this field, because the variable alone can open the wrong account; start it with [`skillshare run`](/docs/reference/commands/run) |
| `unsetEnv` | Variables to remove before setting `env`, including the target's [`unset_env`](/docs/reference/commands/run#unset-env). A plain target with `unset_env` also has `unsetEnv` |

To start the Agent from a terminal, use [`skillshare run`](/docs/reference/commands/run).

### target info / settings

Show target details or change settings.

```bash
# Show info
skillshare target claude

# Change mode
skillshare target claude --mode symlink
skillshare target claude --mode merge

# Change target naming
skillshare target claude --target-naming standard
skillshare target claude --target-naming flat

skillshare sync  # Apply changes
```

## Sync Modes

| Mode | Behavior |
|------|----------|
| `merge` | Each skill symlinked individually. Preserves local skills. **Default.** |
| `copy` | Each skill copied as real files. For AI CLIs that can't follow symlinks. |
| `symlink` | Entire directory is one symlink. Exact copies everywhere. |

`target --mode` is the main compatibility control surface. Keep your global default simple, then override only where needed.

## Target Naming

| Naming | Behavior |
|--------|----------|
| `flat` | Nested skills flattened with `__` separators (e.g. `frontend__dev`). **Default.** |
| `standard` | Uses SKILL.md `name` field directly (e.g. `dev`). Follows the [Agent Skills spec](https://agentskills.io/specification). |
| `prefixed` | Copy mode only. Like `standard`, but `name:` need not match the folder, and a skill inside a tracked repo is named `<repo>-<name>`, in the folder and in the copy's `name:` (e.g. `mattpocock-skills-prototype`). |

`target --target-naming` controls how skill directories are named in targets. In `standard` and `prefixed` mode, skills with invalid names are warned and skipped, and skills that share a name sync under their full path name. `flat` and `standard` are ignored in symlink mode. `--target-naming prefixed` is refused unless the target syncs skills in copy mode, and `--mode` refuses to leave copy mode while the target uses `prefixed`. To switch both at once, pass them together: `skillshare target cursor --mode copy --target-naming prefixed`. `--mode`, `--agent-mode` and `--target-naming` can be combined this way: they are checked together and saved once, and a value the target already has is reported as unchanged. They cannot be combined with `--skills` or the include/exclude flags; run those as separate commands. See [Target Naming](/docs/understand/sync-modes#target-naming).

```bash
# Set target to copy mode (for Cursor, Copilot CLI, etc.)
skillshare target cursor --mode copy
skillshare sync  # Apply the change
```

### Mixed strategy example

```bash
# Keep default merge behavior for most targets
skillshare target claude --mode merge

# Compatibility-first for one target
skillshare target cursor --mode copy

# Exact mirror for another target
skillshare target codex --mode symlink

skillshare sync
```

## Target Filters (include/exclude) {#target-filters-includeexclude}

Manage per-target include/exclude filters for both skills and agents from the CLI:

```bash
# Skills
skillshare target claude --add-include "team-*"
skillshare target claude --add-exclude "_legacy*"
skillshare target claude --remove-include "team-*"
skillshare target claude --remove-exclude "_legacy*"

# Agents
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare target claude --remove-agent-include "team-*"
skillshare target claude --remove-agent-exclude "draft-*"
```

After changing filters, run `skillshare sync` to apply.

Filters work in **merge and copy modes**. Patterns use Go `filepath.Match` syntax (`*`, `?`, `[...]`). In symlink mode, filters are ignored.

Agent filters are only available for targets that have an agents path, either from a built-in target definition or an explicit `agents.path` override in config.

See [Configuration](/docs/reference/targets/configuration#include--exclude-target-filters) for pattern cheat sheet and scenarios.

:::tip
Target filters are one of three filtering layers. See [Filtering Reference](/docs/reference/filtering) for how they interact with `.skillignore` and SKILL.md `targets`.
:::

## Skills On or Off {#skills-off}

Some tools read skills from another target's folder as well as their own. Pi, for example, reads `~/.pi/agent/skills` and also `~/.agents/skills`, the folder of the `universal` target. Syncing skills into both makes Pi find each skill twice: Pi keeps the first and warns about the other, and some tools list both. Turn skills off for that target, and skillshare keeps managing its agents, MCP servers and instructions but leaves its skills folder alone:

```bash
skillshare target pi --skills=false --dry-run   # Preview
skillshare target pi --skills=false
```

```
✓ Removed   2 links  alpha, beta
  Kept      1 local skill  my-notes

✓ Skills off for pi
  Agents, MCP servers and instructions are still managed
```

Turning skills off saves `skills.enabled: false` in the config, then cleans the folder:

- **Merge mode:** removes the links into the source. Your own skills stay.
- **Symlink mode:** removes the folder's link to the source, never what it points to.
- **Copy mode:** keeps the copies, since they are real folders you may have edited, and lists them apart. The tool still loads them, so if it reads the same skills from another folder, delete the copies yourself:

  ```
  ! Kept      2 copied skills  alpha, beta

  ✓ Skills off for pi
    The tool still loads these copies; delete them if it reads the same skills elsewhere
    Agents, MCP servers and instructions are still managed
  ```

- **Linked folder:** if the skills folder is your own symlink to another directory, the symlink stays and the links into the source are removed from that directory.
- **Shared folder:** if an enabled target writes to the same folder, directly or through a symlink, nothing is removed.

From then on, `sync`, `diff`, `status` and `doctor` skip the target's skills; `status` and `sync` show it as `skills off`. Turn skills back on with `--skills=true`; the next `skillshare sync` syncs them again.

`--skills` cannot be combined with include/exclude flags in one command; run them separately. It works the same in project mode (`-p`).

In the web dashboard, turn off the **Sync skills to** switch at the top of the target's Skills tab. Before anything is removed, it lists what goes and what stays, and warns when other tools read the same folder.

## Options

### target add

| Flag | Description |
|------|-------------|
| `--agent <agent>` | Add [another account](#another-account) of this Agent instead of a path. Goes with `--config-dir` |
| `--config-dir <dir>` | The config directory that account uses |
| `--cli <executable>` | Runs that account's plugin commands, and starts it with `skillshare run`, using this compatible CLI instead of the Agent's. A name on `PATH` or an absolute path |
| `--data-dir <dir>` | For a Muse account: the folder its Muse reads as `$XDG_DATA_HOME/muse`, named `muse`. Makes the account a plugin target |
| `--no-skills` | Add the target with [skills off](#skills-off) |

### target remove

| Flag | Description |
|------|-------------|
| `--all, -a` | Remove all targets. Cannot be combined with a target name. |
| `--dry-run, -n` | Preview without making changes |
| `--force, -f` | Remove the target even when a source folder is not available or empty; its skills are not copied back and its agent links are removed without copies |

### target list

| Flag | Description |
|------|-------------|
| `--json` | Output as JSON |
| `--no-tui` | Disable interactive TUI, use plain text output |

### target info / settings

| Flag | Description |
|------|-------------|
| `--mode, -m <mode>` | Set sync mode (merge, copy, or symlink) |
| `--agent-mode <mode>` | Set agents sync mode (merge, copy, or symlink) |
| `--target-naming <naming>` | Set target naming (flat, standard, or prefixed; prefixed needs copy mode) |
| `--skills <true\|false>` | Turn skills sync [on or off](#skills-off); also `--skills=false` |
| `--dry-run, -n` | With `--skills=false`, preview what would be removed |
| `--add-include <pattern>` | Add an include filter pattern |
| `--add-exclude <pattern>` | Add an exclude filter pattern |
| `--remove-include <pattern>` | Remove an include filter pattern |
| `--remove-exclude <pattern>` | Remove an exclude filter pattern |
| `--add-agent-include <pattern>` | Add an agent include filter pattern |
| `--add-agent-exclude <pattern>` | Add an agent exclude filter pattern |
| `--remove-agent-include <pattern>` | Remove an agent include filter pattern |
| `--remove-agent-exclude <pattern>` | Remove an agent exclude filter pattern |

## Supported AI CLIs

skillshare auto-detects these during `init`:

| CLI | Default Path |
|-----|-------------|
| Claude Code | `~/.claude/skills` |
| Cursor | `~/.cursor/skills` |
| OpenCode | `~/.config/opencode/skills` |
| Windsurf | `~/.codeium/windsurf/skills` |
| Codex | `~/.agents/skills` |
| Antigravity (app) | `~/.gemini/config/skills` |
| Antigravity CLI | `~/.gemini/antigravity-cli/skills` |
| Gemini CLI | `~/.gemini/skills` |
| Amp | `~/.config/agents/skills` |
| ... and 45+ more | See [supported targets](/docs/reference/targets/supported-targets) |

## Examples

```bash
# Add custom target
skillshare target add my-tool ~/my-tool/skills

# Check target status
skillshare target claude

# Switch to copy mode (for AI CLIs that can't read symlinks)
skillshare target cursor --mode copy
skillshare sync

# Switch to symlink mode
skillshare target claude --mode symlink
skillshare sync

# Configure agent sync mode
skillshare target claude --agent-mode copy
skillshare sync

# Add/remove skill filters
skillshare target claude --add-include "team-*"
skillshare target claude --add-exclude "_legacy*"
skillshare target claude --remove-include "team-*"
skillshare sync

# Add/remove agent filters
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare sync

# Remove target (restores skills)
skillshare target remove cursor
```

## Project Mode

Manage targets for the current project:

```bash
skillshare target add windsurf -p                                # Add known target
skillshare target add custom ./tools/ai/skills -p                # Add custom path
skillshare target remove cursor -p                                # Remove target
skillshare target list -p                                         # List project targets
skillshare target claude -p                                  # Show target info
skillshare target claude --add-include "team-*" -p          # Add filter
skillshare target claude --add-agent-include "team-*" -p    # Add agent filter
```

### How It Differs

| | Global | Project (`-p`) |
|---|---|---|
| Config | `~/.config/skillshare/config.yaml` | `.skillshare/config.yaml` |
| Paths | Absolute (e.g., `~/.claude/skills`) | Relative or absolute (e.g., `.claude/skills`) |
| Sync mode | Merge, copy, or symlink | Merge, copy, or symlink (default merge) |
| Mode change | `--mode` flag | `--mode` flag |

### Project Target List Example

```
claude
  Skills    .claude/skills  merge · flat · merged · 3 shared

cursor
  Skills    .cursor/skills  merge · flat · merged · 3 shared

custom-tool
  Skills    ./tools/ai/skills  merge · flat · merged · 3 shared

3 targets
```

Targets in project mode support:
- **Known target names** (e.g., `claude`, `cursor`) — resolved to project-local paths
- **Custom paths** — relative to project root or absolute with `~` expansion

## See Also

- [sync](/docs/reference/commands/sync) — Sync skills to targets
- [status](/docs/reference/commands/status) — Show target status
- [Targets](/docs/reference/targets) — Target management guide
- [Project Skills](/docs/understand/project-skills) — Project mode concepts
