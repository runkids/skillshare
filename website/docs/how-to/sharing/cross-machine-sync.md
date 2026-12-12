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
This works even after initial setup — it just adds the remote.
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
4. Configures the detected local targets and offers a first sync
:::

If you prefer manual control:

```bash
# Clone directly, then init with existing source
git clone git@github.com:you/my-skills.git ~/.config/skillshare/skills
skillshare init --source ~/.config/skillshare/skills
skillshare sync
```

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

## Share Extras Definitions {#shared-extras}

The files of an [extra](/docs/reference/commands/extras) travel with `git_root: extras` or `root`, but which extras exist and where they go is set in each machine's `config.yaml`. To declare them once for every machine, keep them in a shared settings file inside the repository. On the first machine, create it with [`shared init`](/docs/reference/commands/shared#init) and push:

```bash
skillshare shared init --move extras --dry-run   # preview
skillshare shared init --move extras
skillshare push
```

`init` creates `config.shared.yaml` in the Git root, moves every extra from `config.yaml` into it, and points `config.yaml` at it. To publish extras one at a time, run `skillshare shared init` without `--move`, then [`skillshare shared add extras <name>`](/docs/reference/commands/shared#add) for each. A relative `source` keeps its text and its files are copied beside the shared file; other paths are rewritten for the shared file's folder, with nothing copied. A relative path is read from the current folder, as `sync` reads it, so run these from the folder you sync from; see [Paths and copies](/docs/reference/commands/shared#paths-and-copies). The result looks like this:

```yaml title="config.shared.yaml (in the repository)"
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/shared.schema.json
version: 1
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
```

```yaml title="config.yaml (on each machine)"
git_root: root
shared:
  path: ./config.shared.yaml
```

With `git_root: root`, the repository is the folder that holds `config.yaml`, so the shared file is committed while `config.yaml` stays local. On each other machine, `pull`, then run `skillshare shared init` once: it adopts the file `pull` brought and writes the same `shared.path` (pass the same `--path` if the first machine used one). From then on `skillshare pull` places the shared extras with no further command, and later changes to the file arrive the same way.

**What the file holds.** `version: 1` and `extras`, nothing else. An extra takes `name`, `source`, `file` and `targets`; a target takes `path`, `mode`, `flatten`, `extension`, `as`, `include` and `exclude`, with the meanings they have in [`extras`](/docs/reference/targets/configuration#extras).

**Paths.** `shared.path` is relative to the folder holding `config.yaml`, starts with `~`, or is absolute. Inside the shared file, a relative `source`, `targets[].path`, or `extension` path (one containing `/` or starting with `.`) resolves against the shared file's folder. Write home paths as `~/...`. An absolute path outside the home directory still applies, and `status` and `doctor` report it as `not portable`. An extra without `source` uses each machine's own extras folder and needs no path at all.

**Differences per machine.** Both go in that machine's `config.yaml`:

- An extra of the same name in `config.yaml` replaces the shared one whole on that machine. [`skillshare shared localize extras <name>`](/docs/reference/commands/shared#localize) writes that copy for you.
- `shared.skip.extras` lists shared extras not to apply here. Entries are glob patterns (`*`, `?`, `[...]`); `"*"` skips them all. [`skillshare shared skip extras <name>`](/docs/reference/commands/shared#skip) and `unskip` edit the list.

```yaml title="config.yaml (on a machine without Cursor)"
shared:
  path: ./config.shared.yaml
  skip:
    extras: [rules]
```

[`skillshare shared status`](/docs/reference/commands/shared#status) lists every extra as `shared`, `local`, `overrides-shared` or `skipped`.

**Detach.** An extras sync records, on this machine only, what it places from a shared extra: the target, the mode, each link it makes or finds already in place, and each file it copies, with that file's hash. When that extra is later skipped, removed from the shared file, moved to another target, or replaced by an extra in `config.yaml` that delivers somewhere else, the next full extras sync detaches the old placement. Only recorded entries are checked: a link that still points into the source (or is broken) and a copy whose hash still matches are removed, and a prepended, appended or copied single file goes back to how it was. This works even when the same `pull` deleted the extra's source folder. A full extras sync is `sync extras`, `sync --all`, `pull` (when the Git root includes extras, from the CLI or the dashboard), or **Sync** on the dashboard. `sync --all` detaches before it syncs agents. Syncing one extra from the dashboard or the `extras list` TUI detaches only that extra's own old placement, such as its previous target; other extras wait for the next full sync. Syncing one project from the dashboard records what it places but detaches nothing. Any other recorded entry, such as a copy you edited, a link or folder where a copy was, a file where a link was, or an entry inside a folder you replaced, stays in place and is listed as `Kept`. A single file you edited is saved as a drift backup, and the backup is what `Kept` lists. A file sync never placed, such as a different file it skipped without `--force`, is never touched, and neither is a file that was already identical to the source before the extra first synced. Narrowing the `include` or `exclude` of an extra that still delivers to the same target is not a departure: detach acts on a whole delivery that stopped or moved, not on single files a filter leaves out. `--dry-run` previews all of this; see [`sync extras`](/docs/reference/commands/sync#sync-extras).

**Editing.** Shared extras sync, list and show in `status` like any other. Only [`shared`](/docs/reference/commands/shared) writes the shared file or copies a shared extra into `config.yaml`. Changing one that applies on this machine stops with `shared_owned` and changes nothing: `extras init`, `remove`, `add-target`, `remove-target`, `mode`, the `extras list` TUI, and dashboard edits of its entry. For a shared AGENTS.md, those are connecting or restoring targets, adding or removing other locations, changing a mode, and **Convert…** into it. The dashboard can still save a shared AGENTS.md's content and resolve a `modified` target or location (**Collect into**, **Overwrite with**, or their block versions), because neither changes the entry. Edit the shared file and push it, or run `shared localize` to override it on one machine.

### When the shared file cannot be used {#shared-file-unusable}

The file is not applied at all when it is missing or unreadable, is not valid YAML (anchors, aliases and duplicate keys count), has a `version` other than `1`, has a section only a newer skillshare reads, has a key that belongs only in `config.yaml` (`targets`, `sources`, `projects`, `shared`, `git_root`, …), has an unknown key or an invalid extra, or looks like it contains a secret. Then:

- No shared extra is merged, and no extra syncs: `sync extras` stops with the cause before placing anything, the extras in `config.yaml` included. `sync --all` syncs everything else, reports the cause and exits non-zero. A dashboard edit of the target or source of an extra in `config.yaml` still saves and syncs that extra.
- `status`, `doctor`, and the dashboard's **Git Sync** and **Config** pages name the cause and where it is (line, key, extra, or audit rule), never the value.
- With `git_root: root` or `extras`, where `pull` runs `sync extras`, `pull` still fetches and merges, then exits non-zero. Fix the file on the machine that published it and push; the next `pull` applies it.

**Secrets.** The shared file is published with the repository. Before applying it, skillshare checks its bytes, comments included, with the built-in `hardcoded-secret` rules of [`audit`](/docs/reference/commands/audit) (custom audit rules do not change this check), checks each `key: value` pair again as an assignment, and rejects URLs that carry `user:password@`. This is pattern matching: a clean result does not prove the file is free of secrets, so keep credentials out of it.

**Before publishing.** `commit` and `push`, in the CLI and the dashboard, run the same check on the file and stage nothing if it is unusable or looks like it holds a secret. Before staging and any `--pull`, and again right before uploading, `push` checks the file and every version of it in the commits it is about to send, because a secret removed by a later commit stays in history; versions under an earlier name, and versions stored as a symlink, get only the secret check. The refusal names the commits and reasons, with a secret's rule and line but never the value, and gives the `git rebase -i` command that rewrites them; see [`push`](/docs/reference/commands/push). The check has limits:

- It runs only on a machine whose `config.yaml` has `shared.path`. A machine without one pushes the file unchecked.
- In history it looks for `config.shared.yaml` and each name inside the Git root that `shared.path`, or the file it linked to, had whenever skillshare read `config.yaml` on this machine. A file committed under a name no pointer on this machine ever used is not found.
- Those earlier names are kept as absolute paths in skillshare's state directory, so after you move the repository, `push` no longer looks for them. A name is kept only if that state directory was writable when skillshare read `config.yaml`.
- A shared file outside the Git root is not published by skillshare, so `push` does not check it; whatever carries it decides what leaves the machine.
- `push --dry-run` checks the file and the commits already made, not the changes it would commit.
- `push`'s own commit and any `--pull` merge are checked only right before uploading, so if that check refuses them, the commit stays in local history, unsent.

**Trust.** These checks look only for secrets; they do not limit what a shared extra does. A target path can name any folder, `~/.ssh` included, and an `extension` path names a script that runs on the next `sync`. Treat the shared file like code you run: accept it only from a repository you control, and review incoming changes to it.

**Other carriers.** Git is the only transport skillshare runs, but `shared.path` can name any file, so Syncthing, a dotfiles manager or a shared folder can carry it instead. Skillshare does not carry the file; `shared` writes it only on the machine where you run it. It cannot order edits made on two machines through another tool; resolving conflicting copies is that tool's job.

:::caution Upgrade every machine first
A skillshare release that predates shared settings ignores `shared:` and drops it from `config.yaml` the next time it saves. Upgrade every machine before adding the pointer.
:::

---

## Plugins, MCP and Hooks {#plugins-mcp-hooks}

`push` and `pull` version the files in the git root directory. Plugins, hooks and MCP servers are settings in `config.yaml`, and `config.yaml` is never part of that repository: the default `skills` scope keeps it outside the repo, and the `root` scope ignores it. Each machine keeps its own `config.yaml`, with its own targets and paths.

| Resource | Stored in | Moves with `push` / `pull` |
|---|---|---|
| Skills | Skills source | Yes |
| Agents | Agents source | With `git_root: agents` or `root` |
| Extras | Extras source | With `git_root: extras` or `root` |
| Extras definitions | `extras:` in `config.yaml`, or a [shared file](#shared-extras) | Only the shared file, when it is inside the repository |
| MCP servers | `config.yaml`, or the file named by `sources.mcp` | Only when that file is inside the repository |
| Plugins | `plugins:` in `config.yaml` | No |
| Hooks | `hooks:` in `config.yaml` | No |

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

```
$ skillshare push
Push failed
  Remote may have newer changes
  Run: skillshare pull
  Then: skillshare push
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

When both machines committed, `pull` merges them. Conflicts in `.metadata.json` resolve automatically. A conflict in any other file stops the pull, undoes the merge, and names the files:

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

## Alternative: Install from Config {#alternative-install-from-config}

If you don't want to set up a git remote, `config.yaml` doubles as a portable skill manifest. Every `install` / `uninstall` auto-updates the `skills:` section, and `skillshare install` (no args) reinstalls everything listed:

```bash
# Machine A — config.yaml records what you installed
skillshare install anthropics/skills -s pdf
# config.yaml now has: skills: [{name: pdf, source: "..."}]

# Machine B — copy config.yaml, then:
skillshare install      # Installs all listed skills
skillshare sync
```

### When to use which

| | `push` / `pull` | `install` (no args) |
|---|---|---|
| What's synced | Actual skill files (full content) | Source URLs only — re-downloads on install |
| Local/hand-written skills | Included | Not included (no source URL) |
| Setup required | Git remote on source dir | Just `config.yaml` |
| Project mode | Global only | Works with `-p` (`.skillshare/config.yaml`) |
| Maintenance | Manual `push` after changes | Auto-reconciled on install/uninstall |

**Recommendation**: Use `push`/`pull` for personal cross-machine sync. Use `install` from config for team onboarding and project setup.

---

## See Also

- [push](/docs/reference/commands/push) — Push to remote
- [pull](/docs/reference/commands/pull) — Pull from remote
- [install](/docs/reference/commands/install#install-from-config-no-arguments) — Install from config
- [Organization-Wide Skills](./organization-sharing.md) — Team sharing
- [Machines on a Private Network](/docs/how-to/sharing/private-network) — No hosted Git, remote dashboard, skills over MCP
- [init](/docs/reference/commands/init) — Init with `--remote`
