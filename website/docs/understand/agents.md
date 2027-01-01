---
sidebar_position: 6
description: How skillshare manages agents, single-file .md resources kept apart from skill directories, covering their source directory, file format, supported targets, sync and collect behavior and .agentignore.
---

# Agents

Single-file `.md` resources managed alongside skills — same sync, audit, and lifecycle, different shape.

:::tip When does this matter?
Some AI CLIs (Claude Code, Cursor, OpenCode, Augment, Copilot CLI, Droid, Junie, Muse Code, and Pi through an extension) distinguish between **skills** (directories with `SKILL.md`) and **agents** (standalone `.md` files). If your targets support agents, skillshare can manage both from a single source of truth.
:::

## Skills vs Agents

| | Skill | Agent |
|---|---|---|
| **Shape** | Directory containing `SKILL.md` + optional files | Single `.md` file |
| **Name resolution** | `SKILL.md` frontmatter `name` field | Filename (e.g. `tutor.md` = "tutor"), optional frontmatter `name` override |
| **Source directory** | `~/.config/skillshare/skills/` | `~/.config/skillshare/agents/` (customizable via `sources.agents`) |
| **Project source** | `.skillshare/skills/` | `.skillshare/agents/` |
| **Ignore file** | `.skillignore` | `.agentignore` |
| **Sync unit** | Directory symlink (merge), whole-dir symlink (symlink), directory copy (copy) | File symlink (merge), whole-dir symlink (symlink), file copy (copy) |
| **Nested support** | `path/to/skill` flattens to `path__to__skill` | `dir/file.md` flattens to `dir__file.md` |
| **Tracking** | Supported | Supported |
| **Audit** | Supported | Supported |
| **Collect** | Supported | Supported |

---

## Directory Structure

### Global

```
~/.config/skillshare/
├── skills/              # Skill source (directories)
│   ├── my-skill/
│   │   └── SKILL.md
│   └── .skillignore
├── agents/              # Agent source (files)
│   ├── tutor.md
│   ├── reviewer.md
│   └── .agentignore
└── config.yaml
```

### Project

```
.skillshare/
├── skills/
│   └── api-conventions/
│       └── SKILL.md
├── agents/
│   ├── onboarding.md
│   └── .agentignore
└── config.yaml
```

### Custom Source Directory

In global mode, the agent source defaults to `~/.config/skillshare/agents/`. To use a custom location, set `sources.agents` in `config.yaml`:

```yaml
sources:
  agents: ~/my-agents
```

In global mode, `skillshare doctor` warns when a setting in `sources` overrides a legacy key. Update the nested value and remove the redundant key. (`sources.agents` → `agents_source`)

Project mode uses `.skillshare/agents/` by default (customizable via `sources.agents` in `.skillshare/config.yaml`) and does not support the legacy top-level `agents_source` key.

See [Configuration — sources.agents](/docs/reference/targets/configuration#agents-source) for details.

---

## Agent File Format {#agent-file-format}

An agent is a plain `.md` file. Frontmatter is optional:

```markdown
---
name: math-tutor
description: Helps with math problems step by step
targets: [claude, cursor]   # optional — only sync to these targets
---

# Math Tutor

You are a patient math tutor. Walk through problems step by step.
```

**Per-agent targets:** the optional `targets` name or list restricts an agent to the listed targets (aliases such as `claude-code` match `claude`). A tool name also matches the accounts added for it with `--agent`, such as `claude-work`; name the account target to restrict an agent to that account. Another target matches only when its default agents folder is the same as a listed target's in the mode being synced (project or global); sharing a skills folder does not count. Omit it to sync everywhere. Other frontmatter fields are passed through verbatim — skillshare does not translate them between tools unless the target uses an [extension](#extensions), so an agent written for one harness may not be understood by another. Use `targets` to keep a per-harness variant of the same agent side by side (for example `reviewer.md` with `targets: claude` and `reviewer-opencode.md` with `targets: [opencode]`).

**Naming rules:**
- Filename determines the agent name: `tutor.md` = "tutor"
- Optional `name` field in YAML frontmatter overrides the filename
- Filenames must start with a letter or number, containing only `a-z`, `A-Z`, `0-9`, `_`, `-`, `.`
- Maximum name length: 128 characters

**Conventional excludes** — these filenames are always skipped during discovery:
`README.md`, `CHANGELOG.md`, `LICENSE.md`, `HISTORY.md`, `SECURITY.md`, `SKILL.md`

---

## Supported Targets {#supported-targets}

Only targets with an `agents` path definition receive agent syncs. Currently:

| Target | Global agents path | Project agents path |
|--------|-------------------|---------------------|
| `claude` | `~/.claude/agents` | `.claude/agents` |
| `cursor` | `~/.cursor/agents` | `.cursor/agents` |
| `opencode` | `~/.config/opencode/agents` | `.opencode/agents` |
| `augment` | `~/.augment/agents` | `.augment/agents` |
| `copilot` | `~/.copilot/agents` | `.github/agents` |
| `droid` | `~/.factory/droids` | `.factory/droids` |
| `junie` | `~/.junie/agents` | `.junie/agents` |
| `muse` | `~/.config/muse/agents` | `.agents/agents` |
| `pi` | — | `.pi/agents` |

With `XDG_CONFIG_HOME` or a tool's own folder variable such as `OPENCODE_CONFIG_DIR` set, some `~/.config` paths above move, such as OpenCode's; see [Targets under `~/.config`](../reference/targets/supported-targets.md#targets-under-config).

Pi needs an extension such as [pi-subagents](https://github.com/nicobailon/pi-subagents/blob/f8248a7d0851df3dec8313764bd0be89d261003d/docs/agents.md#L19-L34) to load agent files. Skillshare syncs the files without checking whether the extension is installed. The extension skips project agents in untrusted projects.

Targets without an `agents` entry (the majority) only receive skills.

---

## Sync Behavior

Agent sync supports all three modes, same as skills:

| Mode | Behavior |
|------|----------|
| **merge** (default) | Per-file symlinks. Your own agent files in the target, and links to files elsewhere, are preserved. On Windows without Developer Mode, agents are copied instead and kept updated and pruned like links ([details](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)). |
| **symlink** | Entire agents directory symlinked. |
| **copy** | Agent files copied as real files. Copies are tracked in `.skillshare-manifest.json`, so orphan cleanup removes only copies skillshare wrote and you have not edited, and links left from merge mode for agents you removed or disabled; your own agent files in the target, and links to files elsewhere, are preserved. |

When your own file, or a link that leads outside the agents source, already has an agent's name, sync keeps it and reports it as `kept local agents`. `skillshare sync agents --force` replaces it. A folder with that name that holds anything stays even with `--force`: move it out first. In symlink mode, a link to another agents folder is kept the same way and reported as `kept the agents folder as it is`. A link whose file is gone is replaced. If the agents source moves to a new folder, such as through `sources.agents`, and the old one stays in place, links into the old folder count as your own too, so run `sync agents --force` once. An [extension](#extensions) is different: when it converts an agent, it overwrites what has the name of its output.

```bash
# Sync skills, agents, extras, MCP, and hooks
skillshare sync --all

# Sync agents only
skillshare sync agents
```

Orphan cleanup works the same way — broken symlinks or copied files that no longer have a source are pruned automatically, unless their [source folder is empty](/docs/reference/targets/configuration#empty-source-folders).

### Converting agents with an extension {#extensions}

Tools don't agree on agent frontmatter, and some don't read Markdown at all. Set `extension` on a target's `agents` block to run each agent through a transform script during sync:

```yaml
targets:
  opencode:
    agents:
      extension: opencode-agents   # implies mode: copy
  codex:
    skills:
      path: ~/.codex/skills
    agents:
      path: ~/.codex/agents
      extension: codex-agents      # tutor.md → tutor.toml
```

- `extension` implies `copy` mode. Setting `mode: merge` or `mode: symlink` alongside it is an error.
- Extensions are the same ones extras use: a bare name resolves under `~/.config/skillshare/extensions/` (`.skillshare/extensions/` in project mode), a path is used directly. See [Extension transforms](/docs/reference/commands/extras#extension-transforms) for the script contract.
- When an extension changes the file extension, orphan cleanup follows the new name, so a leftover `tutor.md` copy is removed once the target gets `tutor.toml`.
- A failing agent is reported and not written; the other agents still sync. An earlier output recorded in `.skillshare-manifest.json` is removed, and so is a link to the agents source left from merge mode. Any other file stays, such as one you wrote or edited yourself, or an output from a version that kept no record.

The web dashboard sets this from the target's **Agents** tab.

OpenCode can fail to start if an agent uses text or a list for `tools`, such as `tools: Read, Grep`. Without an extension, merge and copy warn and skip that agent for OpenCode. Agents with a `tools` mapping or no `tools` field still sync. Whole-folder symlink mode leaves the folder unchanged, so switch to merge or copy and sync again if a link already exposes the incompatible file.

**`opencode-agents`** converts Claude-style agents for [OpenCode](https://opencode.ai/docs/agents/). It keeps only the fields OpenCode documents (`description`, `mode`, `model`, `temperature`, `top_p`, `steps`, `permission`, `hidden`, `color`, `prompt`) and adds `mode: subagent` when `mode` is missing. It drops a `model` that isn't in `provider/model-id` form, and a `color` that OpenCode doesn't accept, such as Claude's `blue`. Use a quoted six-digit hex color for compatibility with both versions. OpenCode v2 ignores theme names. OpenCode v1 accepts a quoted 6-digit hex value (`"#FF5733"`) or a theme color (`primary`, `secondary`, `accent`, `success`, `warning`, `error`, `info`). It fails when `description` is missing. An agent that sets Claude's `tools:`, `disallowedTools:`, or `permissionMode:` fails instead of being guessed at: write an OpenCode variant with `permission:` and `targets: [opencode]`.

---

## Collect Behavior

Agent collect uses the same CLI contract as skill collect, but operates on `.md` agent files:

```bash
# Global
skillshare collect agents claude
skillshare collect agents --all
skillshare collect agents claude --dry-run
skillshare collect agents claude --json

# Project
skillshare collect -p agents claude
skillshare collect -p agents --all
skillshare collect -p agents --json
```

Rules:

- Existing source agents are skipped by default
- Use `--force` to overwrite existing source agents
- `--json` skips the confirmation prompt; existing source agents still require `--force` to overwrite
- Agents [disabled](#agentignore) in `.agentignore` or `.agentignore.local` are not collected, even with `--force`
- Targets with an agent [extension](#extensions) hold converted files, so they are never collected: `--all` skips them and naming one is an error

---

## `.agentignore`

Works identically to `.skillignore` — gitignore-style patterns to exclude agents from sync. `list` and the dashboard still show ignored agents as disabled, including every agent inside an ignored folder such as `archive/`.

| Scope | Path |
|-------|------|
| Global | `~/.config/skillshare/agents/.agentignore` |
| Project | `.skillshare/agents/.agentignore` |

Example:

```gitignore
# Disable draft agents
draft-*
# Disable a specific agent
experimental-reviewer.md
```

Use `enable`/`disable` with `--kind agent` to manage entries:

```bash
skillshare disable --kind agent draft-reviewer
skillshare enable --kind agent draft-reviewer
```

---

## Installing Agents from Repos

When installing a repository, skillshare auto-detects agents:

1. Finds an `agents/` convention directory in the repo — `.md` files inside (excluding conventional excludes) are agent candidates
2. If the repo has both `skills/` and `agents/`, both are installed
3. If the repo has only `agents/` (no `SKILL.md` markers), agents are installed
4. If the repo has no `skills/`, no `agents/` dir, but has loose `.md` files at root — treated as agents (pure agent repo)

### Explicit flags

```bash
# Install only agents from a repo
skillshare install github.com/user/repo --kind agent

# Install specific agents by name (-a shorthand)
skillshare install github.com/user/repo -a tutor,reviewer

# The same flags pick from a local folder
skillshare install ./my-pack -a tutor

# Install specific skills by name (unchanged)
skillshare install github.com/user/repo -s my-skill
```

---

## CLI Commands

To scope to agents, most commands accept an `agents` positional argument; `install`, `enable`, and `disable` use `--kind agent`:

| Command | Example | What it does |
|---------|---------|--------------|
| `list agents` | `skillshare list agents` | List agents in source |
| `check agents` | `skillshare check agents` | Check agent integrity and update status |
| `audit agents` | `skillshare audit agents` | Security scan agents |
| `sync agents` | `skillshare sync agents` | Sync only agents to targets |
| `collect agents` | `skillshare collect agents claude` | Collect local target agents back to source |
| `update agents` | `skillshare update agents --all` | Update tracked agent repos and metadata-backed agents |
| `enable --kind agent` | `skillshare enable --kind agent tutor` | Re-enable a disabled agent |
| `disable --kind agent` | `skillshare disable --kind agent tutor` | Disable an agent via `.agentignore` |
| `install --kind agent` | `skillshare install repo --kind agent` | Install only agents from a repo |
| `install -a` | `skillshare install repo -a tutor` | Install specific agent(s) by name |

Without a kind filter, positional-kind commands (`list`, `check`, `audit`, `sync`, `collect`, `update`) default to **skills** only — pass `--all` to `list`, `check`, `trash`, or `backup` for both skills and agents, or `sync --all` for skills, agents, extras, MCP, and hooks (plugins also require `--plugins`). By contrast, `install` auto-detects both skills and agents, and `enable`/`disable` match both when `--kind` is omitted.

---

## Data Flow

```mermaid
flowchart TD
    SRC["Agent Source<br/>~/.config/skillshare/agents/"]
    DISC["AgentKind.Discover()<br/>Scan .md files, apply .agentignore"]
    SYNC["SyncAgents()<br/>merge / symlink / copy"]
    TGT_CLAUDE["~/.claude/agents/"]
    TGT_CURSOR["~/.cursor/agents/"]
    TGT_OC["~/.config/opencode/agents/"]
    PRUNE["PruneOrphanAgentLinks()<br/>Remove stale symlinks"]

    SRC --> DISC
    DISC --> SYNC
    SYNC --> TGT_CLAUDE
    SYNC --> TGT_CURSOR
    SYNC --> TGT_OC
    SYNC --> PRUNE
```

---

## Project Mode

Agents work in project mode the same way skills do:

```bash
# Initialize project (.skillshare/agents/ is created with the first agent)
skillshare init -p

# Install agents into project
skillshare install github.com/user/repo --kind agent -p

# Update project agents in place
skillshare update agents --all -p

# Sync project agents
skillshare sync agents -p
```

Project agent source: `.skillshare/agents/`

### Share project agents with your team {#share-project-agents}

Commit `.skillshare/`. Two files in it describe the installed agents; skillshare writes both:

- `.skillshare/config.yaml` lists each installed agent under `agents:`, with its source.
- `.skillshare/agents.lock.json` records the version of each one. It is separate from `skills.lock.json`, which holds only skills.

```yaml
agents:
  - name: reviewer
    source: github.com/user/repo/agents/reviewer.md
  - name: _team-agents
    source: github.com/team/agents
    tracked: true
```

What a teammate gets after cloning the project:

| Agent | Comes with Git | `skillshare install -p` |
|-------|----------------|-------------------------|
| Your own `.md` file | Yes | Nothing to do; it is not listed |
| Installed agent | Yes | Installs it only if its file is missing. `check agents -p` and `update agents --all -p` work |
| Tracked agent repo | No, it has a `.gitignore` line | Clones it at the locked commit, or moves an installed clone there |

`update agents --all -p` moves the locked version, and `uninstall agents -p` removes the entry and the version. An edit your team made to an installed agent is kept: `update` leaves the file alone, and `--merge` merges the upstream changes into it. In the dashboard, Force replaces the edit.

An agent installed from an absolute path on your machine is not listed, because teammates do not have that folder.

When a teammate removed an agent repo, your copy stays until you uninstall it. `install -p` names it and does not list it again.

:::note Projects also used with v0.38.10 or earlier
Those versions do not know `agents:` and drop the list whenever they save `config.yaml`. When the whole list is missing, `skillshare install -p` and `skillshare update agents --all -p` write it again from `agents.lock.json`, `.skillshare/agents/.gitignore` and the agent files, and say so. A repo whose source nobody recorded is named instead: install it again from its source, or remove it with `skillshare uninstall agents <name> -p`.
:::

In global mode, `skillshare install -g` installs the recorded agents and tracked agent repos that are missing: see [Install from Config](/docs/reference/commands/install#install-from-config-no-arguments).
