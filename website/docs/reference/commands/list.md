---
sidebar_position: 4
description: Reference for skillshare list, which lists installed skills in the source through a TUI, verbose text or JSON, with search, filtering, directory grouping and global versus project views.
---

# list

List all installed skills in the source directory.

```bash
skillshare list              # Interactive TUI (default on TTY)
skillshare list --verbose    # Detailed plain text view
skillshare list --json       # JSON output for CI/scripts
```

With `follow_source_links: true`, unavailable first-level source links produce a warning naming the link while healthy skills remain listed. With `--json`, these warnings go to stderr and stdout remains valid JSON.

## When to Use

- See what skills are installed and where they came from
- Search and filter skills interactively
- Check which skills are tracked repos vs local
- Audit your skill collection before a cleanup

```text
skillshare list --no-tui

Skills
  _superpowers/skills/
    brainstorming                tracked: _superpowers
    dispatching-parallel-agents  tracked: _superpowers
    systematic-debugging         tracked: _superpowers
    …
  frontend/
    react-components             local
  web/
    accessibility                github.com/addyosmani/web-quality-skills/skills...
    core-web-vitals              github.com/addyosmani/web-quality-skills/skills...
    …
  docx                           github.com/anthropics/skills/skills/docx
  frontend-design                github.com/anthropics/skills/skills/frontend-de...
  pdf                            github.com/anthropics/skills/skills/pdf
  skill-creator                  github.com/anthropics/skills/skills/skill-creator
  skillshare                     github.com/runkids/skillshare/skills/skillshare
  …

Tracked repos
✓ _superpowers  clean · 15 skills

28 skills · 15 tracked, 9 remote, 4 local
  Add -v for sources and install dates
```

`Tracked repos` compares each repository with the last fetch, so `list` works offline: `clean` means no uncommitted changes, and `N commits behind` counts the commits already fetched. Run [`skillshare check`](./check.md) to ask the remote.

## Interactive TUI

On a TTY, `skillshare list` opens an interactive view with skills and agents in two tabs: the list on the left, and details for the selected item on the right. From there you can update, uninstall or audit a skill, turn it on or off (written to `.skillignore` right away), and read its files. The common keys are at the bottom of the screen; press `?` for all of them.

- **Smart filtering** — press `/` to filter by name, path, or source. Supports tag syntax for precise filtering:

  | Tag | Short | Values | Example |
  |-----|-------|--------|---------|
  | `type:` | `t:` | `tracked`, `remote`, `local`, `github` | `t:tracked` |
  | `group:` | `g:` | any directory name | `g:security` |
  | `repo:` | `r:` | any repo name | `r:team` |
  | `kind:` | `k:` | `skill`, `agent` | `k:agent` |
  | `status:` | `s:` | `enabled`, `disabled` | `s:disabled` |

  Tags can be combined with free text (AND logic):
  ```
  t:tracked g:security audit
  ```
  This shows only tracked skills in the "security" group whose name contains "audit".

- **Manual only toggle** — press `m` to toggle `disable-model-invocation` in the selected skill's `SKILL.md`. The skill stays installed and you can still invoke it by name, but the model stops loading it on its own; the detail panel shows **manual only**. Unlike `t`, this edits the skill file itself: for a tracked or installed skill the TUI asks first, because `skillshare update` skips tracked repos and installed skills with local changes until you press `m` again or update with `--force`, which drops the edit. Pressing `m` again before you close the list restores the file exactly; later, it removes the line. A `SKILL.md` whose frontmatter `---` lines are indented, not closed or below other text is left unchanged, and the TUI says why. Agents are not affected. The [dashboard](/docs/reference/commands/ui) shows the same **manual only** tag and has the switch in its skill editor.

Use `--no-tui` to skip the TUI and print plain text instead:

```bash
skillshare list --no-tui          # Plain text output
skillshare list --no-tui | less   # Pipe to pager manually
```

## Search and Filter

Filter skills without entering the TUI:

```bash
skillshare list react                     # Filter by name/path/source
skillshare list --type local              # Only local skills
skillshare list --type github             # Only GitHub-sourced skills
skillshare list --status disabled         # Only skills disabled via .skillignore
skillshare list --status enabled --json   # Enabled skills, as JSON
skillshare list react --sort newest       # Sort by install date
skillshare list --json | jq '.[].name'   # JSON for scripting
```

The default view (`--status all`) includes entries marked disabled. `--status`
combines with the pattern and `--type` using AND semantics, works in project
mode and for `list agents` / `list --all`, and narrows the TUI the same way; its
top line then says, for example, `disabled only`. Inside the TUI, type
`s:disabled` in the filter instead.

:::tip AI Usage
Use `--json` mode when inspecting skills programmatically:
```bash
skillshare list --json | jq '.[] | {name, source, type}'
```
:::

## Example Output

### Compact View

Skills are automatically grouped by directory when you use folders to organize them:

```
Skills
  frontend/
    react-helper   github.com/user/skills
    vue-helper     github.com/user/skills
  my-skill         local
  commit-commands  github.com/user/skills
  old-draft        local · disabled

Tracked repos
✓ _team-skills  clean · 3 skills, 5 variants

8 skills · 3 tracked, 3 remote, 2 local
  Add -v for sources and install dates
```

If all skills are at the top level (no folders), the output is a flat list — identical to previous versions.

### Verbose View

```bash
skillshare list --verbose
```

```
Skills
  frontend/
    react-helper
      Source     github.com/user/skills
      Type       github
      Installed  2026-01-15
    vue-helper
      Source     github.com/user/skills
      Type       github
      Installed  2026-01-15
  my-skill
    Source     local
  commit-commands
    Source     github.com/user/skills
    Type       github
    Installed  2026-01-15

Tracked repos
✓ _team-skills  clean · 3 skills, 5 variants
! _other-repo   has changes · 5 skills

12 skills · 8 tracked, 3 remote, 1 local
```

## Global vs Project

skillshare operates at two levels. The `list` command shows skills from the active level:

```mermaid
flowchart TD
    subgraph GLOBAL["GLOBAL"]
        G_SRC["~/.config/skillshare/skills/"]
        G_CMD["list / list -g"]
        G_CMD --> G_SRC
    end
    subgraph PROJECT["PROJECT"]
        P_SRC[".skillshare/skills/"]
        P_CMD["list -p"]
        P_CMD --> P_SRC
    end
```

| | Global | Project |
|---|---|---|
| **Source** | `~/.config/skillshare/skills/` | `.skillshare/skills/` |
| **Flag** | `-g` or default | `-p` or auto-detected |
| **Scope** | All projects on machine | Single repository |
| **Shared via** | `push` / `pull` | git commit |

### Auto-Detection

When you run `skillshare list` without flags, skillshare automatically detects the mode:

```mermaid
flowchart LR
    CMD["skillshare list"] --> CHECK{".skillshare/config.yaml exists?"}
    CHECK -- YES --> PROJ["Project mode"]
    CHECK -- NO --> GLOB["Global mode"]
```

```bash
cd my-project/            # Has .skillshare/config.yaml
skillshare list           # → Skills · project

cd ~
skillshare list           # → Skills
```

Use `-p` or `-g` to override auto-detection:

```bash
skillshare list -g        # Force global, even inside a project
skillshare list -p        # Force project, even without auto-detection
```

## Project Mode

```bash
skillshare list          # Auto-detected if .skillshare/ exists
skillshare list -p       # Explicit project mode
```

### Example Output

```
Skills · project
  tools/
    pdf     anthropic/skills/pdf
    review  github.com/team/tools
  my-skill  local

3 skills · 2 remote, 1 local
  Add -v for sources and install dates
```

Project list uses the same visual format as global list, with `· project` label in the header. Skills are grouped by directory and categorized as `local` (created locally or installed from a local path) or by source URL (remote).

## Options

| Flag | Description |
|------|-------------|
| `[pattern]` | Filter skills by name, path, or source (case-insensitive) |
| `--verbose, -v` | Show detailed information (source, type, install date) |
| `--json, -j` | Output as JSON (useful for CI/scripts) |
| `--no-tui` | Disable interactive TUI, use plain text output |
| `--type, -t <type>` | Filter by type: `tracked`, `local`, `github` |
| `--status <status>` | Filter by status: `all` (default), `enabled`, `disabled` |
| `--sort, -s <order>` | Sort order: `name` (default), `newest`, `oldest` |
| `--project, -p` | List project skills |
| `--global, -g` | List global skills |
| `--help, -h` | Show help |

## Directory Grouping

When skills are organized into folders (via [`--into`](/docs/reference/commands/install) during install or [`move`](/docs/reference/commands/move) + `sync`), `list` automatically groups them by directory:

```
  frontend/
    react-helper  github.com/user/skills
    vue-helper    github.com/user/skills
  my-skill        local
```

- Skills under the same folder share a group header (e.g., `frontend/`)
- Within each group, only the base name is shown (not the full path)
- Top-level skills (no parent folder) appear ungrouped at the bottom
- If **all** skills are top-level, the output is a flat list — no group headers

Grouping is based on the directory structure inside your source directory, not a flag. To start using it, organize skills with `--into`:

```bash
skillshare install owner/repo -s react-patterns --into frontend
skillshare install owner/repo -s vue-patterns --into frontend
```

For more details, see [Organizing Skills with Folders](/docs/how-to/daily-tasks/organizing-skills).

## Understanding the Output

### Skill Sources

| Label | Meaning |
|-------|---------|
| `local` | Created locally, no metadata |
| `./my-skill` | Installed from a local path; counts as `local` |
| `github.com/...` | Installed from GitHub |
| `tracked: <repo>` | Part of a tracked repository |
| `[disabled]` | Skill is excluded via `.skillignore` (see [enable/disable](./enable.md)) |

### Repository Status

| Icon | Meaning |
|------|---------|
| `✓` | Up-to-date, no local changes |
| `!` | Has uncommitted changes |
| `!` + warning | Git status unknown (could not be read); a warning line names the repo and error |

## Agent Support

`skillshare list agents` filters to agents only, showing `.md` files from the agents source directory (`~/.config/skillshare/agents/` or `.skillshare/agents/`). Agents inside a folder ignored by `.agentignore` are listed as disabled.

```bash
skillshare list agents              # List agents only
skillshare list agents --json       # JSON output for agents
skillshare list agents --verbose    # Detailed agent list
```

In the interactive TUI, agents display an **[A]** badge to distinguish them from skills. All TUI features (filtering, detail panel, enable/disable toggle) work the same way.

Without the `agents` argument, `list` shows skills only (default behavior). See [Agents](/docs/understand/agents) for background.

## See Also

- [enable / disable](/docs/reference/commands/enable) — Toggle skills without removing
- [install](/docs/reference/commands/install) — Install skills
- [uninstall](/docs/reference/commands/uninstall) — Remove skills
- [status](/docs/reference/commands/status) — Show sync status
- [Agents](/docs/understand/agents) — Agent concepts
