---
sidebar_position: 4
description: Sync skills, plugins, MCP servers and hooks across computers through a Git remote, covering first and second machine setup, daily push and pull, and conflict handling.
---

# Cross-Machine Sync

Sync your skills across multiple computers using git.

## Overview

```mermaid
flowchart LR
    subgraph A["Machine A (Work)"]
        A_TARGETS["`Claude
Cursor`"]
        A_SRC["Source (git)"]
        A_TARGETS --- A_SRC
    end

    REMOTE["GitHub Remote"]

    subgraph B["Machine B (Home)"]
        B_SRC["Source (git)"]
        B_TARGETS["`Claude
Codex`"]
        B_SRC --- B_TARGETS
    end

    A_SRC -->|push| REMOTE
    REMOTE -->|pull| B_SRC
```

---

## What Moves Between Machines {#what-moves}

`push` and `pull` version the files in the git root directory. `config.yaml` is never part of that repository: the default `skills` scope keeps it outside the repo, and the `root` scope ignores it. Each machine keeps its own `config.yaml`, so a new machine starts with the tools `init` detects there, their default paths, and no target filters.

| Resource | Stored in | Moves with `push` / `pull` |
|---|---|---|
| Skills | Skills source | With `git_root: skills` (the default) or `root` |
| Agents | Agents source | With `git_root: agents` or `root` |
| Extras | Extras source | With `git_root: extras` or `root` |
| `.skillignore` and each skill's `targets` field | Skills source | With the skills |
| Targets, their paths, the sync mode, `include` / `exclude` filters, and the `extras:` definitions | `config.yaml` | No |
| MCP servers | `config.yaml`, or the file named by `sources.mcp` | Only when that file is inside the repository |
| Plugins | `plugins:` in `config.yaml` | No |
| Hooks | `hooks:` in `config.yaml` | No |

### Filters {#filters}

The rules that decide which skills reach which tool live in two places, and only the first moves:

- **In the repository:** `.skillignore`, and the `targets` field in a skill's `SKILL.md`. Every machine that pulls the repo follows them.
- **On each machine:** each target's `include` / `exclude` patterns in `config.yaml`, and `.skillignore.local`. They apply only on the machine where you set them, so set them again on each machine that needs them. See [Targets and filters on the new machine](#second-machine-filters).

The [Filtering Reference](/docs/reference/filtering) has the syntax and the order the rules apply in.

---

## First Machine Setup

### Interactive (guided prompts)

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

### Non-interactive (no prompts)

```bash
# Remote already has your skills (or start fresh source)
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill

# First machine with existing Claude skills: import during init
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

This:
1. Creates source directory
2. Initializes git with initial commit
3. Adds remote
4. Auto-detects and configures targets

Optional later (only if you install additional AI CLIs after setup):

```bash
skillshare init --discover
```

Then push your skills:
```bash
skillshare push
```

:::tip Already initialized?
Add a remote to an existing setup:
```bash
skillshare init --remote git@github.com:you/my-skills.git
```
This works even after initial setup. It adds the remote, and pulls the repo's skills when this machine has none yet.
:::

---

## Second Machine Setup

Run `skillshare init`, choose **Connect my existing skillshare repo**, and paste the repo URL:

<p>
  <img src="/img/init-connect-demo.png" alt="skillshare init connecting to an existing repo" width="720" />
</p>

Or pass the URL directly:

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

Init checks the repo before writing anything, then pulls it down. No manual `git clone` needed.

:::info What happens behind the scenes
1. Clones the repo into a temporary folder to count its skills and detect its layout: a whole-folder repo pushed with `--git-root root`, or skills in a `skills/` folder
2. Skills on this machine with the same name as one in the repo use the repo version; skills only on this machine are kept and added on the next `skillshare push`
3. After you confirm: creates the source, initializes git, adds the remote, resets to the remote branch, and sets up tracking
4. Configures the tools detected on this machine and offers a first sync. Without a terminal, it runs that sync without asking
:::

If you prefer manual control:

```bash
# Clone directly, then init with existing source
git clone git@github.com:you/my-skills.git ~/.config/skillshare/skills
skillshare init --source ~/.config/skillshare/skills
skillshare sync
```

### Targets and filters on the new machine {#second-machine-filters}

The repo does not include `config.yaml`, so `init` sets up the tools it detects on this machine with no `include` / `exclude` filters. The first sync then sends every skill to each of those tools, except where `.skillignore` or a skill's `targets` field says otherwise. On a machine with no config yet, `init --remote` says so before it pulls:

```text
Remote   git@github.com:you/my-skills.git (12 skills → this machine)
         config.yaml is not pulled: targets, paths, include/exclude filters
```

The manual `git clone` route above starts the same way, without that line.

If the other machine limits which skills a tool gets, set the same filters here. The simplest way is after the first sync: add each filter and run `skillshare sync` again.

```bash
skillshare target claude --add-exclude "work-*"
skillshare sync
```

In merge and copy mode, `sync` then removes what it put in that tool for the skills the filter leaves out. A copy you edited inside the tool is kept and listed. Symlink mode links the whole folder, so target filters have no effect there.

To keep those skills out of the tool from the start, set the filters before the first sync:

- **With prompts:** answer **No** to "Sync to N tools now?", add the filters, then run `skillshare sync`.
- **Without a terminal:** nothing asks before the first sync. Start with no targets, then add them and their filters yourself:

```bash
skillshare init --remote git@github.com:you/my-skills.git --no-targets
skillshare init --discover --select claude,cursor
skillshare target claude --add-exclude "work-*"
skillshare sync
skillshare sync agents   # when the repo has agents
```

A first sync you run yourself does less than the one `init` runs. It leaves agents to `skillshare sync agents`, and it keeps a skill folder a tool already has, even one identical to the repo's copy. `sync` lists those folders, and `skillshare sync --force` replaces them with the repo's version after backing up the tool's folder.

---

## Daily Workflow

### Machine A: Make changes and push

```bash
# Edit skills (changes visible immediately via symlinks)
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md

# Optional: create a local checkpoint without pushing
skillshare commit -m "Update my-skill"

# Push to remote when ready to share
skillshare push -m "Update my-skill"
```

### Machine B: Pull and sync

```bash
skillshare pull
```

That's it. `pull` automatically runs `sync` after pulling. It syncs what the [git root scope](/docs/reference/targets/configuration#git-root) holds: skills by default, agents or extras with those scopes, and all three with `git_root: root`. Plugins, MCP servers and hooks need the extra steps below.

### Both ways in one command

When you edit skills on more than one machine, run this instead of `push` and `pull`:

```bash
skillshare push --pull -m "Update my-skill"
```

It commits your changes, merges what the other machines pushed, pushes, and syncs targets. A conflict stops it before anything is pushed. See [Push and Pull Together](/docs/reference/commands/push#push-and-pull-together).

---

## Plugins, MCP and Hooks {#plugins-mcp-hooks}

Plugins, hooks and MCP servers are settings in `config.yaml`, which `push` and `pull` never carry. See [What moves between machines](#what-moves).

After pulling on another machine, apply the rest yourself:

```bash
skillshare pull
skillshare sync --all              # adds agents, extras, MCP and hooks
skillshare sync plugins --no-tui   # plugins join --all only with --plugins
```

### MCP servers {#mcp-servers}

Keep the server definitions in a separate file inside the repository. With `git_root: root`, the repository is the directory that holds `config.yaml` (`~/.config/skillshare`, or `%AppData%\skillshare` on Windows), so a relative `sources.mcp` path is committed while `config.yaml` stays local:

```yaml title="config.yaml (on each machine)"
sources:
  mcp: ./mcp.yaml

mcp:
  targets: [claude, codex]
```

`mcp.targets` stays in `config.yaml`, so each machine chooses its own receiving clients. Set `sources.mcp` on every machine. To move existing servers out of `config.yaml`, see [Split MCP into its own file](/docs/how-to/daily-tasks/sharing-mcp#split-mcp-into-its-own-file). To switch an existing setup to the `root` scope, see [`git_root`](/docs/reference/targets/configuration#git-root).

Skillshare stores credentials as `fromEnv` references, never as values. Set those environment variables on each machine where the Agent can read them.

### Plugins {#plugins}

Share the `plugins:` section of the config to share version 2 declarations: sources,
refs and selected targets. Keep `StateDir` local on every machine. Alternatively,
use **Plugins → Share** to copy an add command into a separately managed config.
To keep a plugin off one machine, or install it on only one, choose its targets on
that machine with [`--machine-local`](/docs/reference/commands/plugin#machine-local)
or the plugin's **Set for this machine only…** menu; the shared selection stays as it is.

On a new machine, run `skillshare plugin sync` to review and install source-managed
plugins using local snapshot paths. Review and commit pinning are **per machine**:
a shared branch ref is resolved when that machine installs or updates it. A
non-interactive sync may install a newer commit than another machine reviewed.
Use a commit SHA as `source_ref` when every machine must use the same revision.
Local source paths must exist on each machine.

Native-only declarations show **Import required on this machine** and sync skips
them. Install in the native client, then run
`skillshare plugin import LOCAL-ID --from TARGET --name NAME` on each machine.
Importing into an existing source declaration only records a local receipt;
other machines keep their source recipe and installation.

A Claude or Codex plugin from the Agent's own marketplace can be shared by its
native ID instead: import it once with `--share`, and every other machine installs
it from that marketplace on its next sync. Skillshare does not review that content,
so sync without a terminal waits for `skillshare plugin sync --accept-native`. See
[native IDs shared across machines](/docs/reference/commands/plugin#native-ids).

Before the first v2 edit, upgrade every writer and run `skillshare plugin list`
on **each machine while the shared YAML is still legacy** to save its local
migration hints. See [plugin state and migration](/docs/reference/commands/plugin#host-state).

`sync` installs missing plugins, reconciles changed refs and retries local cleanup.
Use `skillshare plugin check` and `skillshare plugin update` for new releases on an
unchanged ref.

### Hooks {#hooks}

Hooks have no separate file. Copy the `hooks:` section of `config.yaml` to the other machine, then run `skillshare sync hooks`.

### What stays on each machine {#per-machine}

- Targets, their paths, the sync mode and `include` / `exclude` filters, all in `config.yaml`. See [Targets and filters on the new machine](#second-machine-filters).
- The native CLIs that install plugins (`claude`, `codex`, and so on) must be installed and on `PATH` where Skillshare runs. A scheduled job often has a shorter `PATH` than your terminal. Codex is also found inside the Codex desktop app and in Homebrew's folders; set [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli) on a machine where it is elsewhere.
- Sign-ins, OAuth tokens, native trust prompts and enabled/disabled state stay in each Agent.
- The values of environment variables that MCP servers reference.
- The built-in `skillshare` skill, if you take it out of the repository. See [Keep it local to each machine](/docs/reference/commands/upgrade#local-only).

---

## Commands

### Commit

Create a local checkpoint without pushing:

```bash
skillshare commit                  # Default message
skillshare commit -m "Add pdf"     # Custom message
skillshare commit --dry-run        # Preview
```

**What happens:**
```
git add -A
git commit -m "Add pdf"
```

`commit` does not require a remote and never pushes.

### Push

Commit and push local changes:

```bash
skillshare push                  # Auto-generated message
skillshare push -m "Add pdf"     # Custom message
```

**What happens:**
```
git add -A
git commit -m "Add pdf"
git push          # auto-sets upstream on first push
```

### Pull

Pull remote changes and sync:

```bash
skillshare pull
```

**What happens:**
```
git pull           # merges when both machines committed; fetch + merge or reset on first pull
skillshare sync
```

---

## Conflict Handling

### Pull fails (local uncommitted changes)

If you want to keep the local changes but are not ready to push them yet, commit them locally first:

```bash
skillshare commit -m "Save local changes"
skillshare pull
```

### Push fails (remote ahead)

Git reports `fetch first` or `non-fast-forward` when the remote has commits you need to pull. If you see `[remote rejected]`, check the server’s reason above the error. Pulling cannot fix a branch protection rule or a file size limit.

```
$ skillshare push
✗ Push failed
  Remote may have newer changes

Next
  skillshare pull  get them first
  skillshare push  then push again
```

**Solution:**
```bash
skillshare pull
skillshare push
```

### Pull still fails with local uncommitted changes

```
$ skillshare pull
Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash
```

**Solution:**
```bash
# Option 1: Commit locally first
skillshare commit -m "Local changes"
skillshare pull

# Option 2: Push your changes first
skillshare push -m "Local changes"
skillshare pull

# Option 3: Stash changes temporarily
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

### Merge conflicts

Even on the first pull, skillshare merges `.metadata.json` by entry and combines additions to the managed block in `.gitignore`. A rule removed on either machine stays removed. Conflicting edits outside the block still require manual resolution. Other conflicts stop the pull, undo the merge and list the affected files.

```
$ skillshare pull
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

**Solution:**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # Redo the merge and keep the conflicts
# Edit the conflicted files
git add .
git commit --no-edit
skillshare push
skillshare sync
```

---

## Check Status

```bash
skillshare status
```

Shows:
- Git status (clean, ahead, behind)
- Remote configuration
- Sync status

---

## Private Repository

Use SSH URL for private repos:

```bash
skillshare init --remote git@github.com:you/private-skills.git
```

To skip hosted Git entirely, keep the repository on one of your own machines and reach it over SSH. See [Machines on a Private Network](/docs/how-to/sharing/private-network).

---

## Tips

### Use SSH keys

Set up SSH keys to avoid password prompts:
```bash
ssh-keygen -t ed25519 -C "your@email.com"
# Add public key to GitHub
```

### Portable paths for dotfiles

If you share `config.yaml` via dotfiles, enable `preserve_tilde_on_save` to keep paths as `~/...` instead of `/home/alice/...`:

```yaml
preserve_tilde_on_save: true
```

This prevents noisy diffs when the same config is used across machines with different usernames or OS-specific home prefixes. See [Configuration — preserve_tilde_on_save](/docs/reference/targets/configuration#preserve_tilde_on_save).

### Multiple remotes

Add backup remotes:
```bash
cd ~/.config/skillshare/skills
git remote add backup git@gitlab.com:you/skills-backup.git
git push backup main
```

### Sync on shell startup

Add to `~/.bashrc` or `~/.zshrc`:
```bash
# Sync skillshare on terminal open (if remote configured)
skillshare pull 2>/dev/null
```

---

## Alternative: Install from the skill list {#alternative-install-from-config}

If you don't want to set up a git remote, the skill list is enough to reinstall. `skillshare install` with no arguments reinstalls everything it names:

```bash
# Machine A
skillshare install anthropics/skills -s pdf

# Machine B — copy the file that holds the list, then:
skillshare install      # Installs all listed skills
skillshare sync
```

Which file that is depends on the mode:

| Mode | Copy this | Then |
|------|-----------|------|
| Global | `skills/.metadata.json` (usually `~/.config/skillshare/skills/.metadata.json`) | `skillshare install && skillshare sync` |
| Project | `.skillshare/config.yaml` | `skillshare install -p && skillshare sync` |

The global `config.yaml` does not hold the installed skills. Copying only that file, or adding a `skills:` list to it, does not install them. The next command removes such a list.

### When to use which

| | `push` / `pull` | `install` (no args) |
|---|---|---|
| What's synced | Actual skill files (full content) | Source URLs only — re-downloads on install |
| Local/hand-written skills | Included | Not included (no source URL) |
| Setup required | Git remote on source dir | The skill list: `skills/.metadata.json` globally, or `.skillshare/config.yaml` in a project |
| Project mode | Global only | Works with `-p` (`.skillshare/config.yaml`) |
| Maintenance | Manual `push` after changes | Auto-reconciled on install/uninstall |

**Recommendation**: Use `push`/`pull` for personal cross-machine sync. Use `install` from the skill list for team onboarding and project setup.

---

## See Also

- [push](/docs/reference/commands/push) — Push to remote
- [pull](/docs/reference/commands/pull) — Pull from remote
- [install](/docs/reference/commands/install#install-from-config-no-arguments) — Install from config
- [Organization-Wide Skills](./organization-sharing.md) — Team sharing
- [Machines on a Private Network](/docs/how-to/sharing/private-network) — No hosted Git, remote dashboard, skills over MCP
- [init](/docs/reference/commands/init) — Init with `--remote`
