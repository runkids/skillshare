---
sidebar_position: 1
description: Reference for skillshare init, the first-time setup that detects installed AI CLIs, imports their existing skills and syncs them, with project mode, discover mode and source subdirectory options.
---

# init

First-time setup. Detects installed AI CLIs, brings in the skills they already have, and syncs them.

```bash
skillshare init              # Interactive setup
skillshare init --dry-run    # Preview without changes
```

## When to Use

- First time setting up skillshare on a machine
- Migrating to a new computer (with `--remote` to connect to existing repo)
- Adding skillshare to a project (with `--project`)
- Discovering newly installed AI CLIs (with `--discover`)

## What Happens

`init` asks first and writes last. Nothing is created until you confirm the summary, and pressing <kbd>Esc</kbd> at any question cancels without writing anything.

```mermaid
flowchart TD
    TITLE["skillshare init"]
    START{"How do you want to start?"}
    NEW["New setup: tools → import → git → remote (optional)"]
    CONNECT["Connect my existing repo: URL → keep local skills → tools"]
    SUMMARY["Summary: Yes / Change settings / Cancel"]
    APPLY["Write config, copy skills, install built-in skill, commit"]
    SYNC["Sync now?"]
    TITLE --> START
    START --> NEW --> SUMMARY
    START --> CONNECT --> SUMMARY
    SUMMARY --> APPLY --> SYNC
```

Each answer has a default, so pressing <kbd>Enter</kbd> through every question gives a working setup:

| Question | Default |
|----------|---------|
| Targets | Every detected AI CLI |
| Import | Every skill those tools already have |
| Git | On. Versions only the skills, or skills, agents and extras when a remote is linked. Plugins, MCP servers and hooks stay in each machine's `config.yaml` |
| Built-in skill | Installed |
| Sync | Yes |

**Change settings** in the summary edits the source path, the sync mode, and what git versions.

**Connect my existing repo** is for a second machine. It checks the repo first, without writing anything, and works out its layout: a repo pushed with `--git-root root` becomes the whole skillshare folder, and a repo whose skills sit in a `skills/` folder uses it as the source. Skills that exist both on this machine and in the repo use the repo version; one already in the source folder is copied to the [trash](./trash.md) first. Skills only on this machine are offered to keep, and are added to the repo on your next `skillshare push`. The repo does not include `config.yaml`, so the summary notes that the other machine's targets, paths and `include` / `exclude` filters are not pulled. See [Targets and filters on the new machine](/docs/how-to/sharing/cross-machine-sync#second-machine-filters).

During the first sync, a tool's skill folder is replaced with a link if the tool receives that skill and the folder is byte-for-byte identical to the source copy. The folder is moved to the trash first, and `skillshare trash list` shows it under `replaced-by-init/<tool>/` until trash cleanup removes it (7 days). A skill imported from a subfolder is linked under its flattened name, such as `mlops__axolotl`. An identical original left at `mlops/axolotl` is moved to the trash the same way. `trash restore` refuses these entries, because it restores into the source, which already holds the same skill; copy the folder back from the trash by hand if you need it. Folders that differ or contain `.git` at any depth, and links another tool put on a skill's name, are kept and listed; run `skillshare sync --force` to replace them. An agent file a tool already has under an agent's name is kept and listed the same way; `skillshare sync agents --force` replaces it.

### Without a terminal

When stdin or stdout is not a terminal (CI, scripts, an AI agent), `init` asks nothing and uses the defaults above. It prints one line per decision with the flag that changes it:

```text
✓ Source   ~/.config/skillshare/skills (--source, --subdir)
✓ Targets  claude, cursor, universal (--targets, --no-targets)
✓ Import   all 2 (--copy-from, --no-copy)
✓ Git      skills only (--no-git, --git-root)
✓ Remote   none (--remote <url>)
✓ Skill    install skillshare (--skill, --no-skill)
✓ Sync     merge (--mode)
```

With `--remote`, a repo that already has skills is pulled, and same-name skills use the repo version; their names are listed. A skill already in the source folder is copied to the trash before the repo version replaces it, and any other replaced file, such as an agent, is saved to the [file history](./backup.md#file-history). The plan also notes that `config.yaml` is not pulled. Nothing asks before the first sync here, so pass `--no-targets` to set up targets and their filters first. Output without a terminal has no colors or escape codes.

A fresh `root` setup pulls the default branch even if it contains only agents, extras or a README. It keeps both sets of `.gitignore` rules, with local rules last, and keeps `config.yaml` local. If the remote tracks `config.yaml`, remove it from tracking there before pulling. An existing local root repository keeps its history. Run `skillshare pull` before pushing.

`init` creates the skills source directory only. The `agents/` directory beside it is created by the first command that adds an agent, such as `skillshare install`; to write an agent by hand, create the folder first. With `--git-root agents`, init creates it so git can version it. See [Agents](/docs/understand/agents) for the agent file format.

:::info Universal target
When any AI CLI is detected, `init` automatically recommends the **universal** target (`~/.agents/skills`). This is the shared directory used by [vercel-labs/skills](https://github.com/vercel-labs/skills) (`npx skills list -g`) to provide skills to all compatible agents at once.
:::

:::tip Agents source path
Global setup writes `sources.agents` in `config.yaml`. Change that value to move the source from its usual location, `~/.config/skillshare/agents/`. It takes precedence over `agents_source`. Projects default to `.skillshare/agents/`. Set `sources.agents` in `.skillshare/config.yaml` to change it. [targets that take agents](/docs/understand/agents#supported-targets) pick agents up automatically once you run `skillshare sync agents` (or `skillshare sync --all`).
:::

## Project Mode

Initialize project-level skills with `-p`:

```bash
skillshare init -p                              # Interactive (no terminal: every detected tool)
skillshare init -p --targets claude,cursor  # Choose the tools
skillshare init -p --visible                    # Use a visible skillshare/ directory
```

The interactive list shows every tool: the tools found in the project, which start checked, then `universal` (`.agents/skills`, shared by many tools), then the rest. Press `/` to filter.

If a project contains `.codex/`, `init -p` selects `universal` because Codex reads `.agents/skills/`. The Xcode assistants are available for manual selection only, even when `.codex/skills/` or `.claude/skills/` already exists.

Copilot is detected through `.github/skills/`, `.github/copilot-instructions.md`, `.github/instructions/`, `.github/agents/`, `.github/hooks/`, or `.github/mcp.json`. A repository with only `.github/workflows/` does not select Copilot.

### What Happens

```mermaid
flowchart TD
    TITLE["skillshare init -p"]
    S1["1. Create .skillshare/skills"]
    S2["2. Detect AI CLI directories"]
    S3["3. Create target skill directories"]
    S4["4. Write config.yaml"]
    TITLE --> S1 --> S2 --> S3 --> S4
```

After init, commit the project directory to git (`skills/`, and `agents/` once you add agents). Use `--visible` to create `skillshare/` instead of `.skillshare/`. See [Project Setup](/docs/how-to/sharing/project-setup) for the full guide.

## Discover Mode

Re-run init on an existing setup to detect and add new AI CLI targets:

### Global

```bash
skillshare init --discover              # Interactive selection
skillshare init --discover --select cursor,opencode  # Non-interactive
```

Scans for newly installed AI CLIs not yet in your config and asks which to add; all start checked. Without a terminal, every new tool is added. The `universal` target (`~/.agents/skills`) is automatically recommended whenever any CLI is detected. Codex reads that folder, so `--select codex` adds `universal` when Codex is found on the machine.

### Project

```bash
skillshare init -p --discover           # Interactive selection
skillshare init -p --discover --select antigravity  # Non-interactive
```

Scans the project directory for new AI CLI directories (e.g., `.agents/`) and adds them as targets. Without a terminal, every new tool found is added.

### Discover + Mode behavior

When you combine `--discover` with `--mode`, the mode is applied **only** to targets added in this discover run.
Existing targets in config are left unchanged.

```bash
# Adds cursor with mode=copy, does not change existing targets
skillshare init --discover --select cursor --mode copy

# Project mode variant (same rule)
skillshare init -p --discover --select cursor --mode copy
```

:::tip
If you run `skillshare init` on an already-initialized setup without `--discover`, the error message will hint you to use it.
:::

## Options

| Flag | Description |
|------|-------------|
| `--source, -s <path>` | Custom source directory (also under **Change settings** in the summary) |
| `--remote <url>` | Set git remote (implies `--git`). A repo that already has skills is pulled; same-name skills use the repo version. A fresh `root` setup also pulls a default branch with no skills. |
| `--project, -p` | Initialize project-level skills in current directory |
| `--copy-from, -c <name\|path>` | Copy skills from a specific CLI or path |
| `--no-copy` | Skip copying skills from tools. Existing skills stay in the source. |
| `--targets, -t <list>` | Comma-separated target names |
| `--all-targets` | Add all detected targets |
| `--no-targets` | Skip target selection. With no targets, `init` runs no first sync |
| `--mode, -m <mode>` | Set default mode for newly configured targets (`merge`, `copy`, `symlink`). With `--discover`, affects only newly added targets. |
| `--git` | Initialize git without prompting (the default) |
| `--no-git` | Skip git initialization |
| `--skill` | Install built-in skillshare skill (the default; adds `/skillshare` to AI CLIs) |
| `--no-skill` | Skip built-in skill installation |
| `--discover, -d` | Detect and add new AI CLI targets to existing config |
| `--select <list>` | Comma-separated targets to add (requires `--discover`) |
| `--config local` | Gitignore `config.yaml` so each developer manages own targets (project mode only). See [Centralized Skills Repo](/docs/how-to/recipes/centralized-skills-repo) recipe. Commit the files of the skills you install. |
| `--visible` | Create a visible `skillshare/` project directory instead of `.skillshare/` (project mode only). See [Project Skills](/docs/understand/project-skills#visible-project-directory). |
| `--git-root <scope>` | Directory for `commit`/`push`/`pull` operations (`skills` default, `agents`, `extras`, `root`). `root` versions skills + agents + extras together in one repo with `config.yaml` auto-ignored. Defaults to `root` when a remote is linked, otherwise `skills`; also under **Change settings** in the summary. Re-run `skillshare init --git-root <scope>` later to switch scope headlessly — it persists the setting and creates a repo at the new scope unless that directory is already in one, but does not move existing history. See [Changing the scope after init](/docs/reference/targets/configuration#changing-the-scope-after-init). |
| `--subdir <name>` | Use a subdirectory as the source path (e.g. `skills`); detected automatically when connecting a repo |
| `--dry-run, -n` | Preview without changes |

New `skills` and `root` repositories get `* -text` in `.gitattributes` so Git preserves file bytes across different `core.autocrlf` settings. This keeps installation and audit hashes valid. Existing repositories, remote checkouts and existing attributes keep their own rules. For an older repository, review local changes on the machine with the original files, add the rule if compatible, then commit and push the attributes and original files together. The rule alone cannot restore bytes Git already converted. When connecting a remote, only a fresh setup that confirmed the remote has no attributes and needs no initial pull adds this default.

`init` sets your starting mode policy. You can always fine-tune per target later:

```bash
skillshare target cursor --mode copy
skillshare sync
```

## Source Subdirectory

By default, `init --remote` treats the entire git repo root as the skills source. If your repo also contains non-skill files (README, CI config, dotfiles, etc.), you can store skills in a subdirectory instead:

```
# Without --subdir: repo root = source (all files are skills)
~/.config/skillshare/skills/          ← git repo root = source
  ├── my-skill/
  └── another-skill/

# With --subdir skills: source points to a subdirectory
~/.config/skillshare/skills/          ← git repo root
  ├── README.md
  ├── .github/
  └── skills/                         ← source points here
      ├── my-skill/
      └── another-skill/
```

Typical use case: embedding skills inside an existing dotfiles or monorepo instead of a dedicated skills-only repo.

When you connect a repo whose top level has no skills but a `skills/` folder does, `init` uses that folder automatically. Pass `--subdir` to choose another name:

```bash
skillshare init --remote git@github.com:you/dotfiles.git --subdir skills
```

## Common Scenarios

### Remote setup (pick one)

Interactive: run `skillshare init` and choose **Connect my existing skillshare repo**.

Non-interactive (no prompts, auto-detect installed targets):

```bash
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill
```

Non-interactive (no prompts, and import existing Claude skills now):

```bash
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

### Centralized skills repo

```bash
# Creator: set up shared repo with local config
skillshare init -p --config local --targets claude

# Teammate: clone and auto-detect shared repo
git clone <repo> && cd <repo>
skillshare init -p
skillshare target add myproject ~/DEV/myproject/.claude/skills -p
```

### Other scenarios

```bash
# Standard setup (auto-detect everything)
skillshare init

# Use existing skills directory
skillshare init --source ~/.config/skillshare/skills

# Project-level setup
skillshare init -p
skillshare init -p --targets claude,cursor

# Defaults without prompts (also what runs without a terminal)
skillshare init --no-copy --all-targets --git --skill

# Start with copy mode defaults for newly added targets
skillshare init --mode copy

# Add newly installed CLIs to existing config
skillshare init --discover
skillshare init -p --discover

# Add a newly discovered target and force copy mode only for that new target
skillshare init --discover --select cursor --mode copy
```
