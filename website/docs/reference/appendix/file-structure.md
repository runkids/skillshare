---
sidebar_position: 3
description: Directory layout and file locations skillshare uses, including config.yaml, the skills source, metadata, backups, trash, logs, targets and per-platform paths.
---

# File Structure

Directory layout and file locations for skillshare.

## Overview

```
~/.config/skillshare/        # XDG_CONFIG_HOME
├── config.yaml              # Configuration file
├── audit-rules.yaml         # Custom audit rules (optional)
├── mcp.yaml                 # MCP servers, if sources.mcp points here (optional)
├── skills/                  # Skills source (skills + metadata)
│   ├── .metadata.json       # Installed skill metadata (auto-managed)
│   ├── .skillignore         # Optional: exclude skills from sync
│   ├── my-skill/            # Regular skill
│   │   ├── SKILL.md         # Skill definition (required)
│   ├── code-review/         # Another skill
│   │   └── SKILL.md
│   └── _team-skills/        # Tracked repository
│       ├── .git/            # Git history preserved
│       ├── frontend/
│       │   └── ui/
│       │       └── SKILL.md
│       └── backend/
│           └── api/
│               └── SKILL.md
├── agents/                  # Agents source (single .md files)
│   ├── .agentignore         # Optional: exclude agents from sync
│   ├── reviewer.md          # Agent file
│   └── auditor.md           # Another agent
├── rules/                   # Extras source (if configured)
│   ├── coding.md
│   └── testing.md
└── commands/                # Extras source (if configured)
    └── deploy.md

~/.local/share/skillshare/   # XDG_DATA_HOME
├── backups/                 # Backup directory
│   ├── 2026-01-20_15-30-00/
│   │   ├── claude/          # Skills backup for claude
│   │   ├── claude-agents/   # Agents backup for claude
│   │   ├── .claude.origin.json # What claude/ was made from (one per backup)
│   │   └── cursor/
│   └── 2026-01-19_10-00-00/
│       └── claude/
└── trash/                   # Uninstalled skills/agents (7-day retention)
    ├── my-skill_2026-01-20_15-30-00/
    │   └── SKILL.md
    └── old-skill_2026-01-19_10-00-00/
        └── SKILL.md

~/.local/state/skillshare/   # XDG_STATE_HOME
├── approved-commands.json   # Commands approved on this computer
├── handoffs/                # Local handoffs by scope
│   ├── global/<id>.md
│   └── <checkout-hash>/<id>.md
├── extras/backups/          # Original files and restore points
├── hooks/                   # Hook state and lock
├── bundles/                 # Bundle state by configuration
├── projects/                # Machine-local project registrations and locks
│   ├── <config-identity>.yaml # Local project registry
│   └── <config-identity>.lock # Serializes project mutations
├── plugins/<config-path-hash>/
│   ├── skillshare-…/        # Copy of an installed plugin; `plugin prune` moves unused ones to the trash
│   ├── pi-projects/         # Projects whose Pi settings Skillshare changed; `plugin prune` checks them
│   ├── state.json           # Machine-local plugin receipts, migration hints and selections
│   └── .operation.lock      # Serializes plugin mutations for this config
├── logs/                    # Operation logs (JSONL)
│   ├── operations.log       # install, sync, update, etc.
│   └── audit.log            # Security audit scans
├── log-locks/               # Locks for changes to the logs
├── listing/
│   ├── state.json           # Agent skill listing keys that sync wrote (skills.listing_budget)
│   ├── operation.lock       # Lets one sync write these keys at a time
│   ├── pending.json         # Journal of a write not recorded yet (finished by the next sync)
│   └── backups/             # Values each write replaced (newest 20 per file)
├── mcp/                     # MCP sync state (auto-managed)
│   ├── state.json           # Which native entries Skillshare owns
│   ├── tool-pins.json       # Tool definition hashes recorded by mcp check --live
│   ├── tool-costs.json      # Tool token counts from mcp check --live (cache)
│   └── backups/             # Agent files before each write (newest 20 per file)
└── plugins/                 # Reviewed local copies of plugin sources

~/.cache/skillshare/         # XDG_CACHE_HOME      
├── version-check.json       # Version check cache (24h TTL)
├── usage/                   # Skill usage counts from analyze (cache)
└── ui/                      # Web UI dist cache
    └── 0.13.0/              # Per-version cached assets
        ├── index.html
        └── assets/
```

On Windows, project registrations and their locks default to `%LOCALAPPDATA%\skillshare\state\projects\`. An explicit `XDG_STATE_HOME` places them under `$XDG_STATE_HOME/skillshare/projects/` on every platform. Keep this directory local to the machine; see [shared and local registrations](../commands/project.md#local-registrations).

On Windows, handoffs default to `%LOCALAPPDATA%\skillshare\state\handoffs\` unless `XDG_STATE_HOME` is set.

---

## Configuration File

### Location

```
~/.config/skillshare/config.yaml
```

**Override with XDG:**
```
XDG_CONFIG_HOME=/custom/path → /custom/path/skillshare/config.yaml
```

**Windows default:**
```
%AppData%\skillshare\config.yaml
```

### Contents

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json
sources:
  skills: ~/.config/skillshare/skills
  agents: ~/.config/skillshare/agents
mode: merge
targets:
  claude:
    path: ~/.claude/skills
    agents:                                 # Optional; enables agent sync for this target
      path: ~/.claude/agents
  cursor:
    path: ~/.cursor/skills
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
```

See [Configuration](/docs/reference/targets/configuration) for full reference.

---

## Metadata File

### Location

```
~/.config/skillshare/skills/.metadata.json
```

Stores metadata about installed and tracked skills. Lives inside the source directory so it can be synced via git for multi-machine setups. The agents source keeps its own `.metadata.json` with the same format. In project mode, `.skillshare/skills/.metadata.json` and `.skillshare/agents/.metadata.json` are added to `.gitignore`: they describe this machine's installs, and teammates share `config.yaml`, `skills.lock.json` and `agents.lock.json` instead. **Auto-managed** by `install`, `uninstall`, and `update` — don't edit manually.

### Contents

```json
{
  "version": 1,
  "entries": {
    "pdf": {
      "source": "anthropics/skills/skills/pdf",
      "type": "github-subdir",
      "installed_at": "2026-11-01T10:00:00Z",
      "repo_url": "https://github.com/anthropics/skills.git",
      "subdir": "skills/pdf",
      "version": "a1b2c3d",
      "commit": "a1b2c3d4e5f60718293a4b5c6d7e8f9012345678",
      "file_hashes": { "SKILL.md": "sha256:…" }
    },
    "_team-skills": {
      "source": "github.com/team/skills",
      "tracked": true
    }
  },
  "audit_accepted": { "pdf": ["…"] },
  "target_overrides": { "_team-skills/frontend/ui": ["claude"] },
  "source_baselines": [
    { "repo_url": "https://github.com/team/skills.git", "skills": ["skills/pdf", "skills/pptx"] }
  ]
}
```

Each key under `entries` is the skill's path relative to the source directory.

| Field | Purpose |
|---|---|
| `source`, `type`, `repo_url`, `subdir`, `branch` | Where the skill came from, so `update` and `check` know what to fetch |
| `kind`, `tracked`, `group` | `kind` is `agent` for agent entries and omitted for skills; `tracked` marks a tracked repo (prefixed with `_`); `group` is the folder an entry was installed into |
| `version`, `commit`, `tree_hash` | The installed revision; `commit` is the full SHA, which project mode pins in `skills.lock.json` |
| `file_hashes` | Per-file hashes that `audit` uses to detect changed files |
| `content_hash` | HTTPS archive skills, and skills [a CLI's command](/docs/reference/commands/install#cli-skills) wrote: a hash of the installed files, which `update` (and `check`, for an archive) compares with the current ones |
| `not_installed` | Set when `skillshare install` could not install the skill, so its entry stays without a folder until an install succeeds or you uninstall or decline it |
| `installed_at`, `layout` | Install time and what a local or Git install copied (only `SKILL.md`, the full directory, or the directory without nested skills) |
| `audit_accepted` | Audit findings you accepted with `--force` or on the dashboard's Audit page, kept when an entry is rewritten |
| `installed_targets` | Dashboard target choices for installed skills, including folder members. An empty list allows all targets. |
| `target_overrides` | Targets for skills inside a tracked repo, kept here so the repo's `SKILL.md` stays untouched; an empty list means every target. Earlier dashboards set them, and the Skills page's **Remove the targets limit** sets one to an empty list |
| `source_baselines` | The skills each source repository held at your last install or update from it, so `check` can tell which ones were added since ([New Skills Upstream](/docs/reference/commands/check#new-skills-upstream)) |

---

## Source Directory

### Location

```
~/.config/skillshare/skills/
```

**Windows:**
```
%AppData%\skillshare\skills\
```

### Structure

```
skills/
├── .metadata.json                # Centralized skill metadata (auto-managed)
├── skill-name/                   # Skill directory
│   ├── SKILL.md                  # Required: skill definition
│   ├── examples/                 # Optional: example files
│   └── templates/                # Optional: code templates
├── frontend/                     # Category folder (via --into or manual)
│   └── react-skill/              # Skill in subdirectory
│       └── SKILL.md              # Synced as frontend__react-skill
└── _tracked-repo/                # Tracked repository
    ├── .git/                     # Git history
    └── ...                       # Skill subdirectories
```

---

## Skill Files

### SKILL.md (Required)

The skill definition file:

```markdown
---
name: skill-name
description: Brief description
---

# Skill Name

Instructions for the AI...
```

See [Skill Format](/docs/understand/skill-format) for details.

### .skillignore (Optional) {#skillignore-optional}

Excludes skills from discovery. Supports two locations:

**Repo-level** — at the root of a tracked skill repository. Affects install discovery and all post-install commands (`doctor`, `status`, `list`, `sync`, etc.):

```text title="_team-skills/.skillignore"
# Hide vendored packages from discovery
.venv
node_modules

# Exclude internal tooling
validation-scripts
prompt-eval-*
```

**Source-root** — at your source directory root (`~/.config/skillshare/skills/.skillignore`). Applies globally to all skills (tracked and non-tracked):

```text title="~/.config/skillshare/skills/.skillignore"
# Temporarily mute a skill
my-experimental-skill

# Exclude all drafts
draft-*
```

Uses [gitignore syntax](https://git-scm.com/docs/gitignore) — one pattern per line. Supports `*` (single segment), `**` (any depth), `?`, `[abc]` (character class), `!pattern` (negation), `/pattern` (anchored), `pattern/` (directory-only), and `\#`/`\!` (escaped literals). Lines starting with `#` are comments. A group name like `internal-tools` excludes all skills under that directory; `internal-tools/helper` excludes only a specific skill. Both layers apply — if either matches, the skill is excluded.

:::tip
`.skillignore` is one of three filtering layers. See [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) for all scenarios including per-target filters and SKILL.md `targets`.
:::

### .skillignore.local (Optional) {#skillignorelocal-optional}

A local-only override file that works alongside `.skillignore`. Place it in the same directory as a `.skillignore` (source root or tracked repo root). Patterns from `.skillignore.local` are appended after `.skillignore`, so negation patterns (`!pattern`) can override the base file:

```text title="_team-skills/.skillignore.local"
# The repo's .skillignore blocks private-*, but I need my own
!private-mine
```

This file should **not** be committed to version control — add it to `.gitignore`. It exists so that a repo consumer can locally override the repo maintainer's `.skillignore` without modifying it.

When active, `sync -v`, `status`, and `doctor` display a `.local active` indicator.


---

## Agent Files

Agents are a separate resource kind from skills. They live in a sibling source directory and are synced to the [targets that take agents](/docs/understand/agents#supported-targets).

### Agent source directory

```
~/.config/skillshare/agents/      # Global mode
.skillshare/agents/               # Project mode
```

The first command that adds an agent creates the directory. Global setup writes `sources.agents` in `config.yaml`. Change that value to move the source from its usual location, `~/.config/skillshare/agents/`. It takes precedence over `agents_source`. Projects default to `.skillshare/agents/`. Set `sources.agents` in `.skillshare/config.yaml` to change it.

### Agent file format

Each agent is a single Markdown file with frontmatter:

```markdown title="~/.config/skillshare/agents/reviewer.md"
---
name: reviewer
description: Reviews pull requests for security and style issues.
---

# Reviewer

Instructions for the AI agent...
```

Agent filenames must use only `a-z`, `0-9`, `_`, `-`, `.`. Unlike skills, agents are **single files** — they do not contain subdirectories.

See [Agents](/docs/understand/agents) for the full file format and discovery rules.

### .agentignore (Optional)

Excludes agents from sync. Lives at the agents source root:

```text title="~/.config/skillshare/agents/.agentignore"
# Hide drafts
draft-*

# Disable a specific agent
experimental-reviewer.md
```

Uses [gitignore syntax](https://git-scm.com/docs/gitignore). The same pattern rules as `.skillignore` apply (`*`, `**`, `!negation`, `#` comments, etc.). Disabled agents remain in the source directory but are excluded from sync.

`skillshare disable <agent>` and `skillshare enable <agent>` add/remove entries automatically.

### .agentignore.local (Optional)

A local-only override file (same pattern as `.skillignore.local`). Place it next to `.agentignore`. Patterns are appended after `.agentignore`, so `!negation` patterns can re-enable agents the base file disables. Should not be committed to version control.

---

## Backup Directory

### Location

```
~/.local/share/skillshare/backups/
```

### Structure

```
backups/
└── <timestamp>/             # YYYY-MM-DD_HH-MM-SS
    ├── claude/              # Backup of target
    │   ├── skill-a/
    │   └── skill-b/
    └── cursor/
        └── ...
```

Backups are created:
- Automatically before `sync` and `target remove`
- Manually via `skillshare backup`

---

## Trash Directory

### Location

```
~/.local/share/skillshare/trash/
```

**Project mode:**
```
<project>/.skillshare/trash/
```

### Structure

```
trash/
└── <skill-name>_<timestamp>/    # skill-name_YYYY-MM-DD_HH-MM-SS
    ├── SKILL.md
    └── ...                      # All original files preserved
```

Trashed skills are:
- Created by `skillshare uninstall`
- Retained for 7 days, then automatically cleaned up
- Named with the original skill name and a timestamp
- Kept in a folder named after their group, if they had one. A group name that itself ends in such a timestamp gets a trailing `.skillshare-group` there

---

## Log Directory

### Location

```
~/.local/state/skillshare/logs/
```

**Project mode:**
```
<project>/.skillshare/logs/
```

---

## Target Directories

Targets are AI CLI skill directories. After sync, they contain symlinks (or copies) to source.

### Merge mode

Each skill is symlinked individually. A manifest tracks managed skills for orphan cleanup:
```
~/.claude/skills/
├── my-skill -> ~/.config/skillshare/skills/my-skill
├── code-review -> ~/.config/skillshare/skills/code-review
├── local-only/              # Not symlinked (user-created, preserved)
└── .skillshare-manifest.json  # Tracks managed skills
```

### Copy mode

Each skill is copied as real files. The manifest tracks checksums for incremental sync:
```
~/.cursor/skills/
├── my-skill/                  # Real files (copied from source)
├── code-review/               # Real files
├── local-only/                # User-created, preserved
└── .skillshare-manifest.json  # Tracks managed skills + checksums
```

### Symlink mode

Entire directory is symlinked:
```
~/.claude/skills -> ~/.config/skillshare/skills/
```

### Copies in place of file links (Windows)

On Windows without Developer Mode, agent targets and directory extras in `merge` mode get copies instead of file links. The target directory then has a `.skillshare-manifest.json` that records a checksum for each copy, so later syncs can update or prune them and leave your own files alone:
```
~/.claude/agents/
├── reviewer.md                # Copy of the source agent
├── local-agent.md             # User-created, preserved
└── .skillshare-manifest.json  # Tracks copied agents + checksums
```

A single-file extra (such as a shared `AGENTS.md`) records its copy in skillshare's [extras backup folder](../commands/extras.md#single-file-extras) instead of the target directory.

---

## Tracked Repositories

Tracked repos (installed with `--track`) preserve git history:

```
_team-skills/
├── .git/                    # Git preserved
├── frontend/
│   └── ui/
│       └── SKILL.md
└── backend/
    └── api/
        └── SKILL.md
```

### Naming conventions

- `_` prefix: used by tracked repositories (the prefix alone does not make a folder one)
- `__` in flattened name: path separator

**In source:**
```
_team-skills/frontend/ui/SKILL.md
```

**In target (flattened):**
```
_team-skills__frontend__ui/SKILL.md
```

---

## Platform Differences

:::tip XDG Base Directory
skillshare respects the XDG Base Directory Specification. Override base directories with `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, and `XDG_CACHE_HOME`.

See [Environment Variables](./environment-variables.md#xdg_config_home) for details.
:::

### macOS / Linux

| Item | Path |
|------|------|
| Config | `~/.config/skillshare/config.yaml` |
| Metadata | `~/.config/skillshare/skills/.metadata.json` |
| Skills source | `~/.config/skillshare/skills/` |
| Agents source | `~/.config/skillshare/agents/` |
| Backups | `~/.local/share/skillshare/backups/` |
| Trash | `~/.local/share/skillshare/trash/` |
| Logs | `~/.local/state/skillshare/logs/` |
| Project registrations and locks | `~/.local/state/skillshare/projects/` |
| Version cache | `~/.cache/skillshare/version-check.json` |
| UI cache | `~/.cache/skillshare/ui/{version}/` |
| Link type | Symlinks |

### Windows

| Item | Path |
|------|------|
| Config | `%AppData%\skillshare\config.yaml` |
| Metadata | `%AppData%\skillshare\skills\.metadata.json` |
| Skills source | `%AppData%\skillshare\skills\` |
| Agents source | `%AppData%\skillshare\agents\` |
| Backups | `%AppData%\skillshare\backups\` |
| Trash | `%AppData%\skillshare\trash\` |
| Logs | `%AppData%\skillshare\logs\` |
| Project registrations and locks | `%LOCALAPPDATA%\skillshare\state\projects\` |
| Version cache | `%AppData%\skillshare\version-check.json` |
| UI cache | `%AppData%\skillshare\ui\{version}\` |
| Link type | NTFS Junctions for folders; symlinks for single files (need Developer Mode, otherwise copied) |

## XDG Base Directory Layout

skillshare follows the [XDG Base Directory Specification](https://specifications.freedesktop.org/basedir/latest/) on Unix systems:

| XDG Variable | Default Path | skillshare Uses For |
|-------------|-------------|---------------------|
| `XDG_CONFIG_HOME` | `~/.config` | `skillshare/config.yaml`, `skillshare/skills/` (includes `.metadata.json`), `skillshare/agents/` |
| `XDG_DATA_HOME` | `~/.local/share` | `skillshare/backups/`, `skillshare/trash/` |
| `XDG_STATE_HOME` | `~/.local/state` | `skillshare/logs/`, `skillshare/projects/` |
| `XDG_CACHE_HOME` | `~/.cache` | `skillshare/ui/` (downloaded web dashboard) |

### Windows Paths

| Purpose | Path |
|---------|------|
| Config + Skills | `%AppData%\skillshare\` |
| Data (backups, trash) | `%AppData%\skillshare\` |
| State (logs) | `%AppData%\skillshare\` |
| Project registrations and locks | `%LOCALAPPDATA%\skillshare\state\projects\` |
| Cache (UI) | `%AppData%\skillshare\` |

### Migration Note

If upgrading from a version before the XDG split, skillshare automatically migrates data from the old location (`~/.config/skillshare/`) to the correct XDG directories on first run.

---

## Related

- [Configuration](/docs/reference/targets/configuration) — Config file details
- [Skill Format](/docs/understand/skill-format) — SKILL.md format
- [Agents](/docs/understand/agents) — Agent file format and discovery
- [Tracked Repositories](/docs/understand/tracked-repositories) — Tracked repos
