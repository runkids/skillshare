---
sidebar_position: 2
description: skillshare error messages with their causes and fixes, grouped by config, target, sync, extras, Git, install, update, audit, upgrade, skill, agent and plugin errors.
---

# Common Errors

Error messages and their solutions.

## Config Errors

### `config not found: run 'skillshare init' first`

**Cause:** No configuration file exists.

**Solution:**
```bash
skillshare init
```

Add `--source` if you want a custom path:
```bash
skillshare init --source ~/my-skills
```

---

### `relative source folder in <config.yaml> (...)` {#relative-source-folder}

**Cause:** A source folder in the global `config.yaml` is a relative path, so it would be a different folder wherever you run `skillshare`, including another repository's `skills/`. `init --source ./skills` saved such paths up to v0.38.9, for the agents folder too. Commands that use the source folders, such as `sync` and `install`, stop until you change it, and the dashboard does not start.

**Solution:** Open the file the message names and change each path it lists to an absolute path, or one that starts with `~/`. The saved paths start from the folder you ran `init` in. Then run `skillshare sync`.

In `symlink` mode, `sync` can still fail with `too many levels of symbolic links`. Delete the link it names, such as `~/.claude/skills`, and sync again.

```yaml
# WRONG: depends on the current folder
sources:
  skills: ./skills
  agents: agents

# RIGHT
sources:
  skills: ~/dotfiles/skills
  agents: ~/dotfiles/agents
```

---

### `failed to load project config: ...`

**Cause:** `.skillshare/config.yaml` exists but cannot be parsed (malformed YAML, wrong types, etc.). Mutating commands (`uninstall`, `new`, `enable`/`disable`, `check`) refuse to proceed in this state so they don't accidentally touch the default `.skillshare/skills/` directory when you have a custom `sources` configuration.

**Solution:** Fix the YAML and re-run the command. Common issues:

```yaml
# WRONG — targets must be a list
targets: {}

# RIGHT
targets: []
```

```yaml
# WRONG — skills must be a list
skills: my-skill

# RIGHT
skills:
  - name: my-skill
    source: github.com/org/my-skill
```

Validate the file with any YAML linter, or temporarily restore from `.skillshare/backups/` if you have one.

---

### `target "<name>": skills target path X overlaps skills source Y`

**Cause:** Your `sources.skills` resolves to the same directory as a target's skills path (or one contains the other). For example, configuring `sources.skills: .claude/skills` together with a `claude` target — both point to `.claude/skills/`. Without this guard, `sync --force` would treat the source as a target directory and delete its contents.

**Solution:** Choose a source path that does not alias any target. Common safe choices:

```yaml
# Co-locate with project docs
sources:
  skills: ./docs/skills

# Keep under .skillshare/ (default — remove the sources key entirely)
```

The same check applies to `sources.agents` against agent target paths.

---

### `target folder X is the same folder as the source Y`

**Cause:** The target folder and the source are one folder on disk, usually because the source is a symlink to it. `sync` stops before changing that target, also with `--force` and `--dry-run`, because replacing an entry would delete the only copy. In symlink mode it also stops when one folder is inside the other (`target folder X overlaps the source Y`). This check covers skills, agents and extras, in global and project mode.

**Solution:** Give the source its own folder: replace the source link with a real folder and move the files there. If the tool should keep reading its folder as it is, remove the target instead with `skillshare target remove <name>`, or `skillshare extras remove <name>` for an extra.

`target entry X holds the source of that skill` and `target file X is the same file as the source Y` report the same problem for one skill or one file.

---

### `source entry X links into the target folder Y`

**Cause:** In symlink mode, `sync` replaces the whole target folder with a link to the source. An entry in the source is a link to something in that folder, so its files would be deleted with it.

**Solution:** Replace the link in the source with the files it points to, or use `merge` or `copy` mode for the target.

With an extension, `X is the source file itself, which the converted file would overwrite` has the same fix: replace the link with a real file. If the target folder itself is the link, delete that link.

---

## Target Errors

### `invalid path: path does not exist`

**Cause:** The skills directory doesn't exist yet.

**Solution:**
```bash
mkdir -p ~/.myapp/skills
skillshare target add myapp ~/.myapp/skills
```

### `path doesn't end with 'skills' or 'skill'`

**Cause:** Warning that path doesn't follow convention.

**Solution:** This is a warning, not an error. Proceed if your path is intentional, or fix it:
```bash
skillshare target add myapp ~/.myapp/skills  # Preferred
```

### Existing files in the target directory

**Cause:** Target has existing files that might be overwritten.

**Solution:**
```bash
skillshare backup
skillshare sync
```

---

## Sync Errors

### `deleting a symlinked target removed source files`

**Cause:** You ran `rm -rf` on a target in symlink mode.

**Solution:**
```bash
# If git is initialized
cd ~/.config/skillshare/skills
git checkout -- .
```

`skillshare restore` does not bring the files back: it writes to target folders, not to the source, and a target in symlink mode is only a link, so `backup` saves nothing for it. Only Git protects the source from this; the trash keeps what skillshare itself removes (for example `uninstall` or `update --prune`), not what you delete by hand or through a link.

**Prevention:** Use `skillshare target remove` instead of manual deletion.

### `sync` keeps showing the same changes {#sync-keeps-showing-the-same-changes}

**Cause:** Two targets sync skills into the same folder with different `include` or `exclude` filters, `mode`, or `target_naming` (filters and naming don't matter when both targets use `symlink` mode, which links the whole folder). Each sync redoes the folder the way one target wants and undoes the other's work (adding or removing filtered skills, renaming entries, or switching links and copies), so the folder never settles. `sync` names them:

```
! codex and universal sync skills to ~/.agents/skills with different settings, so each sync undoes the other
  keep one: skillshare target codex --skills=false
```

**Solution:** Let one target write the folder and turn skills off for the other. Its agents, MCP servers and instructions stay managed, and the tool still reads the skills in the shared folder:

```bash
skillshare target codex --skills=false --dry-run
skillshare target codex --skills=false
```

In the dashboard, the **Sync** page shows the same warning with a button that stops syncing skills for that target. Giving both targets the same filters, mode and target naming also works.

When one of them belongs to a registered project that declares no skills, it writes nothing but still prunes the folder on every sync, so `sync` says that instead and the fix is to stop the other targets:

```
! app@claude syncs no skills to ~/work/app/.claude/skills, so each sync prunes what mine links there
  keep one: skillshare target mine --skills=false
```

A target from a registered project (`<project>@<tool>`) has no skills switch of its own, because a project's skills setting covers all its targets. For one, the command drops only that tool from the project, `skillshare project edit <root> --target <other tools>`, or turns skills off with `skillshare project edit <root> --no-skills` when it is the project's only target.

### `sync seems stuck or slow`

**Cause:** Large files in skills directory.

**Solution:** Add ignore patterns:
```yaml
# ~/.config/skillshare/config.yaml
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
```

### `no space left on device` / `ENOSPC` during sync

**Cause:** Something is filling the volume. Check the backup directory first, then your source.

**Solution:**
```bash
df -h ~                                     # Confirm the volume is full
du -sh ~/.local/share/skillshare/backups    # Backup usage
du -sh ~/.config/skillshare/skills          # Source usage
```

If backups are large, prune them — retention runs automatically after each `sync`, but a directory grown before that can be cleared on demand:

```bash
skillshare backup --cleanup --dry-run   # Preview
skillshare backup --cleanup
```

If a volume is pinned at 100%, `rm` can fail with "Permission denied" until a little space is freed. Free one large file first, then prune.

If the **source** is large, the artifacts are inside your skills. Backups do not copy them (symlinked skills are skipped), but every target in copy mode does. Move runtime caches, model weights, and browser profiles outside the skill tree, or exclude them with `ignore:`.

See [Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space) for how backup scope differs from `.gitignore` and `ignore:`.

---

## Extras Errors

These come from single-file extras in `prepend` or `append` mode, which keep the source's content in a managed block of the target file. See [single-file extras](/docs/reference/commands/extras#single-file-extras).

### `the managed block of <source> in <target> was edited by hand`

**Cause:** The text between the block's markers no longer matches what skillshare wrote. In `prepend` and `append` modes, sync stops instead of overwriting the edit. If the target is a symlink, sync also stops after a switch to another mode, because a backup would save only the link.

**Solution:** Copy the edit into the source file to keep it. Then remove the block, including both markers, from the target and sync again. This works in every mode.

For a shared `AGENTS.md` whose target is in `prepend` or `append` mode, the dashboard's **AGENTS.md** tab can do this for you: **Keep the edit** puts it in the shared file, and **Undo the edit** drops it (in a project, **Collect block into** and **Rewrite block from**). If you already switched the mode with the CLI or in the config, switch it back the same way first:

```bash
skillshare extras <name> --mode append --target <path>   # or prepend
```

### `<target> has a damaged managed block`

**Cause:** A block marker was removed or changed by hand, for example the `<!-- /skillshare:extra -->` end marker was deleted. skillshare cannot tell the block from your own lines, so sync, mode changes and restore all stop for that target.

**Solution:** Put the missing marker back, or delete the whole block including its begin marker, then sync again.

### `<target> ends inside an open code fence`

**Cause:** The target file ends inside a Markdown code block that was never closed (a ```` ``` ```` line without its closing pair). A block appended after it would read as code.

**Solution:** Close the code block in the target file, or use `prepend` for that target.

### `<source> has lines that read as skillshare block markers`

**Cause:** The source file has a line that looks like a block marker, such as `<!-- /skillshare:extra -->` outside a code block. Written into a block, it would end the block early.

**Solution:** Put the example inside a fenced code block, or change the line.

---

## Git Errors

### `Could not read from remote repository`

**Cause:** SSH key not set up, or the remote URL is wrong.

**Solution:**
```bash
# Check SSH access
ssh -T git@github.com

# If SSH isn't set up, use HTTPS instead
git -C ~/.config/skillshare/skills remote set-url origin https://github.com/you/my-skills.git

# Or set up SSH keys
ssh-keygen -t ed25519 -C "you@example.com"
# Then add the public key to GitHub → Settings → SSH keys
```

### `Remote may have newer changes`

**Cause:** Remote repository is ahead of local.

**Solution:**
```bash
skillshare pull   # Get remote changes first
skillshare push   # Now push works
```

### `local changes must be pushed or stashed before pulling`

The source repository has uncommitted changes. Review them before running `skillshare push`, then retry `skillshare pull`. To keep the changes local, run `git stash -u` in the repository shown by the CLI, pull, then run `git stash pop` there.

### `pull stopped: this machine and the remote both changed ...`

**Cause:** The same file was edited on two machines. `pull` undid the merge, so the repository is unchanged. Conflicts in `.metadata.json` alone never cause this; they are resolved automatically.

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

### `Git had no identity`

**Cause:** Git had no `user.name` / `user.email` when `skillshare init` created the source repo. skillshare wrote a fallback (`skillshare@local`) into that repo's own config so its commits work. The repo setting outranks `git config --global`, so setting a global identity later does not replace it.

A repo you created yourself is left alone: skillshare uses the fallback only for its one initial commit.

**Solution:** set your identity in the repo (the path the message prints; this is the default):
```bash
git -C ~/.config/skillshare/skills config user.name "Your Name"
git -C ~/.config/skillshare/skills config user.email "you@example.com"
```

Or remove the repo setting so your global identity applies: `git -C ~/.config/skillshare/skills config --unset user.name` (and `user.email`).

### `Git root mismatch`

**Cause:** `git_root` in `config.yaml` points to a scope directory that has no git repo, but another scope directory does. This happens when you edit `git_root` in `config.yaml`, or when you run `skillshare init --git-root <scope>` for a directory that is already inside another repo, such as `skills` when the existing repo is at `root`: the command creates no new repo there. Switching scope means "start versioning a different directory", not "move the existing history". See [`git_root`](/docs/reference/targets/configuration#git-root).

**Solution:** Set `git_root` back to keep your history, or start a fresh repo:
```bash
# Keep using the existing repo, with its history: set git_root back in config.yaml
#   git_root: <scope-that-has-the-repo>

# Or start a fresh repo at the configured scope (no history)
skillshare init --git-root <scope>
```

The error leaves out the `skillshare init` option when the scope directory is inside another repo. To start fresh there, run `git init "<scope-dir>"` before the init command; see [Changing the scope after init](/docs/reference/targets/configuration#changing-the-scope-after-init), which also covers the Git identity it needs.

### `tracked repository clone is missing`

**Cause:** A tracked repo is declared in `.metadata.json`, but the clone directory (for example `skills/_team-skills/`) is missing locally. This often happens after cloning your skillshare source repo on a new machine because tracked repo directories are intentionally listed in the managed `.gitignore` block.

**Solution:** Rehydrate the missing tracked repo clones from metadata:
```bash
skillshare install
skillshare sync
```

For project mode:
```bash
skillshare install -p
skillshare sync -p
```

`status --json`, `check`, `update`, and `doctor --json` report this state and suggest `skillshare install`.

Deleting a global checkout by hand leaves its declaration and audit acceptances. Restore it only if you want it back and its source is reachable and its destination is free or holds [the repo's files without `.git`](#tracked-files-without-git). To drop the declaration instead, even when the source is unreachable:

```bash
skillshare uninstall _team-skills -g
```

Use the full canonical recorded name with `_` (for example `devops/_team-skills`) when a plain folder or link to a non-checkout occupies the path. While the tracked declaration remains, this removes only metadata; the occupant and `.gitignore` stay untouched, and there is no trash entry to restore. After `install` or another reconcile walks that followed non-checkout link, it becomes an ordinary record and ordinary uninstall moves the occupant to trash. See [uninstall](../reference/commands/uninstall.md#tracked-repositories).

### `files are here, Git data (.git) is missing` {#tracked-files-without-git}

**Cause:** A tracked repo's files are on this machine but its `.git` is not, usually because a file sync such as Syncthing copied one without the other.

**Solution:** Run `skillshare install -g`, or `skillshare install -p` in a project. If the files match upstream, it adds `.git` and rewrites none of them.

If it stops with `files differ from upstream: ...`, nothing was changed. Make the listed files match upstream, then run it again. If the repo was installed from a subdirectory, do not make its files match the whole repo; reinstall it with `skillshare install <url>//<subdir> --track --name <name> --force`. See [Files synced without `.git`](../understand/tracked-repositories.md#files-without-git).

### `nested git repositories must be disabled first`

**Cause:** In the folder that [`git_root`](../reference/targets/configuration.md#git-root) selects, a subdirectory that Git does not ignore (e.g. a skill you cloned by hand) has its own `.git`. Git would upload it as an **empty submodule**, silently dropping its files, so `commit`/`push` abort until each nested repo is disabled. Tracked repositories installed with `--track` are listed in the managed `.gitignore` block, so they are skipped unless they were already committed. Submodules declared in `.gitmodules` are skipped too.

**Solution:**
```bash
# Disable each reported nested repo (reversible — just rename back to re-enable)
mv <git root>/<dir>/.git <git root>/<dir>/.git.disabled
```
Or use the one-click disable on the web UI Git Sync page. skillshare also keeps `config.yaml` out of a root-scope repo automatically (it holds machine-specific paths).

### `refusing to commit: this would delete N file(s)` {#source-moved-out-of-git}

**Cause:** You moved a source (skills, agents, extras, or the `mcp.yaml` that `sources.mcp` names) from its place in the Git repository to a folder outside it. Git sees the old files as deleted, so committing would remove them from the repository, and your other machines would lose them on their next `pull`. `commit` and `push` stop before staging anything, and `init --remote` on an existing setup skips its commit.

**Solution:** To keep backing it up here, move it back, replacing any link at its old location, and restore its path in `config.yaml` if you changed it. To stop backing it up here, run the last two commands shown in the error. If a link remains at the old location, `push` would upload it, so first add the path the error names to `.gitignore`, without a trailing slash, and run the `git rm -r --cached` command it shows. The `git commit -a` command also commits every other pending change to tracked files. What you moved stays as it is, but other machines lose the old files on their next `pull`. From then on, `push` succeeds and warns that it does not back up that source; a moved `mcp.yaml` gets no such warning.

### `Invalid git_root`

**Cause:** `git_root` in `config.yaml` is set to an unrecognized value (e.g. a typo).

**Solution:** Use one of `skills`, `agents`, `extras`, or `root` — or leave it empty (defaults to `skills`).

---

## Install Errors

### `already exists. To overwrite, run the same install again with --force`

**Cause:** A skill with the same name is already installed.

**Solution:**
```bash
# Update the existing skill
skillshare install <source> --update

# Or force overwrite
skillshare install <source> --force
```

`--update` works only when the installed skill came from the same source. To keep a skill you wrote yourself, install the new one under another name with `--name`.

### `git failed (exit 128): repository not found or authentication required`

**Cause:** The repository URL is wrong, the repo doesn't exist, or authentication is missing.

skillshare now provides actionable error messages for common git failures instead of raw exit codes. The error message includes suggestions:

```
Error: git failed (exit 128): repository not found or authentication required
```

If a token was used but rejected:

```
Error: git failed (exit 128): authentication token was rejected — check permissions and expiry
```

**Solution:** See the authentication options below.

### `Authentication failed` / `Access denied`

**Cause:** HTTPS credentials are missing, expired, or wrong token type.

**Solution — Option 1: Set a token env var:**

```bash
# GitHub
export GITHUB_TOKEN=ghp_xxxx

# GitLab (must be a Personal Access Token, prefix glpat-)
export GITLAB_TOKEN=glpat-xxxx

# Bitbucket
export BITBUCKET_TOKEN=your_app_password
```

**Windows (PowerShell):**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxx"

# Permanent (survives restarts)
[Environment]::SetEnvironmentVariable("GITLAB_TOKEN", "glpat-xxxx", "User")
```

**Solution — Option 2: Use SSH URL:**
```bash
skillshare install git@github.com:team/private-skills.git
skillshare install git@gitlab.com:team/skills.git
skillshare install git@bitbucket.org:team/skills.git
```

**Solution — Option 3: Git credential helper:**
```bash
gh auth login          # GitHub CLI
git credential approve # or platform-specific credential manager
```

**Required token permissions:**

| Platform | Token type | Scopes / Permissions |
|----------|-----------|---------------------|
| GitHub | Personal Access Token (`ghp_`) | `repo` (private repos), none (public) |
| GitLab | Personal Access Token (`glpat-`) | `read_repository` + `write_repository` |
| Bitbucket | Repository Access Token | Read + Write |
| Bitbucket | App Password + `BITBUCKET_USERNAME` | Repositories: Read + Write |

:::warning GitLab token types
Only **Personal Access Token** (`glpat-`) works for git operations. Feed Tokens (`glft-`) do **not** have git access.
:::

See [Environment Variables](/docs/reference/appendix/environment-variables#git-authentication) and [Private Repositories](/docs/reference/commands/install#private-repositories).

### `SSL certificate problem` / `certificate verification failed`

**Cause:** The Git server uses a self-signed certificate or an internal CA that your system doesn't trust. Common with self-hosted GitLab, Gitea, or Gogs instances.

**Solution — Option 1: Custom CA bundle (recommended):**
```bash
export GIT_SSL_CAINFO=/path/to/company-ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**Solution — Option 2: Use SSH instead (avoids SSL entirely):**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

**Solution — Option 3: Disable SSL verification (not recommended):**
```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

:::warning
Disabling SSL verification is a security risk. Prefer Option 1 or 2.
:::

See [Environment Variables — Git SSL / TLS](/docs/reference/appendix/environment-variables#git-ssl--tls).

### `this repository keeps large files in Git LFS, which is not installed on this computer`

**Cause:** The repository stores large files, such as videos, with [Git LFS](https://git-lfs.com). Your Git setup asks Git LFS to download them, but the `git-lfs` program is not installed, so the download stops.

**Solution:** Install Git LFS, then install again:

```bash
brew install git-lfs        # macOS
sudo apt install git-lfs    # Debian / Ubuntu
```

Git for Windows includes Git LFS.

If the message says the files *could not be downloaded* instead, Git LFS is installed but the repository's storage refused the download, for example because the owner's Git LFS quota is used up. Try again later, or ask the repository owner.

### `no skill found in <path>, so nothing was installed`

**Cause:** The source doesn't have a valid SKILL.md file.

**Solution:** Check the source path is correct and points to a skill directory.

### `"<path>" is in git submodule "<submodule>" ..., and skillshare does not fetch submodules`

**Cause:** The path you asked for is a git submodule in the repository, or sits inside one. skillshare does not fetch submodules, so the directory would be empty.

**Solution:** Install from the upstream repository named in the error. If you maintain the hub, copy the skill files into it instead of mounting them as a submodule.

---

## Update Errors

### `your commits conflict with upstream in ...` (tracked repository)

**Cause:** You committed changes in a tracked repository, and upstream changed the same lines. `update` changes nothing and exits with an error. `--force` keeps your commits, so it stops at the same conflict.

**Solution:** Merge with git in the folder the message names:
```bash
cd ~/.config/skillshare/skills/_repo-name
git pull --no-rebase
# Edit the conflicted files, then
git add . && git commit --no-edit
```

### `the installed commit is not on the upstream branch ...` (tracked repository)

**Cause:** Upstream rewrote its history, or `skills.lock.json` pins a commit of another branch, and the two versions conflict. You have no commits of your own in the repository. The merge was undone.

**Solution:** Move the repository to the new upstream version. This also discards uncommitted changes in it and installs it despite audit findings:
```bash
skillshare update _repo-name --force
```

### `checked out <branch>, tracking <branch>` (tracked repository)

**Cause:** The tracked repository's checkout is on another branch, or on a detached HEAD, than the branch it records. Pulling would merge upstream into the checked-out branch, so `update` skips the repository and exits with an error, also with `--force`. `check` reports the same reason.

**Solution:**
```bash
cd ~/.config/skillshare/skills/_repo-name
git switch main   # the branch after "tracking"
skillshare update _repo-name
```

:::tip
`skillshare update` and `skillshare install` now show actionable error messages for git failures (authentication, SSL, divergent branches) instead of raw exit codes.
:::

---

## Audit Errors

### `blocked by security audit (use --force to override)`

A finding reached the active blocking threshold (default `CRITICAL`). Review the reported file and line in the source before retrying. For a local folder, run `skillshare audit /path/to/skill`.

### `HIGH: Hidden zero-width Unicode characters detected`

**Cause:** The skill contains invisible Unicode characters, which may be a copy-paste artifact or intentional obfuscation. A zero-width joiner between two emoji, which builds emoji such as a family, is not reported (see [audit engine](/docs/understand/audit-engine)).

**Solution:** Open the file in an editor that shows hidden characters and remove them, or force install if you trust the source.

### `audit scan failed`

**Cause:** The audit could not run, for example because `audit-rules.yaml` does not parse or one of its patterns does not compile. The error names the file. `install` refuses the skill, agent or tracked repository and removes what it installed. `update` and `upgrade --skill` keep the installed copy. `--force` does not help: it accepts findings, and a scan that did not run has none.

**Solution:** Fix the file the error names (see [audit rules](/docs/reference/commands/audit-rules)). If you trust the source, you can install without scanning:

```bash
skillshare install <source> --skip-audit
```

---

## Upgrade Errors

### `couldn't check for a newer version`

**Cause:** skillshare could not read the latest version from github.com, or from PyPI for a PyPI install. When the `CLI` row says this, the CLI stays on its version and the command fails. When only the `Skill` row says it, the built-in skill stays as it is and the command still succeeds.

**Solution:** Check your connection, then run `skillshare upgrade` again.

Versions up to v0.39.0 add `(rate limited)` and exit without an error. They ask GitHub's API, which answers a network only 60 times an hour without a token. Use a token for this one upgrade, or run the install script again, which has no such limit:

```bash
# Option 1: use a GitHub token (no scopes needed)
GITHUB_TOKEN=ghp_your_token_here skillshare upgrade

# Option 2: run the install script; it installs to ~/.local/bin unless INSTALL_DIR names another folder
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

```powershell
# Option 2 on Windows (PowerShell)
irm https://raw.githubusercontent.com/runkids/skillshare/main/install.ps1 | iex
```

---

## Skill Errors

### `skill not appearing in AI CLI`

**Causes:**
1. Skill not synced
2. Invalid SKILL.md format
3. AI CLI caching

**Solutions:**
```bash
# 1. Sync
skillshare sync

# 2. Check format
skillshare doctor

# 3. Restart AI CLI
```

### Antigravity does not load synced skills {#antigravity-does-not-load-synced-skills}

**Cause:** The Antigravity app's skill scanner only discovers **real directories** — it skips symlinks. skillshare's default `merge` mode creates one symlink per skill (an NTFS junction on Windows), so none of them are picked up. On Windows this surfaces as an `Incorrect function` error; on macOS and Linux the skills are silently absent.

This is an Antigravity-side limitation, not a skillshare bug. It applies to the `antigravity` target (the app, `~/.gemini/config/skills`); the standalone `agy` CLI is a separate `antigravity-cli` target reading `~/.gemini/antigravity-cli/skills`. Two workarounds:

**Option 1 — switch the target to `copy` mode**

```bash
skillshare target antigravity --mode copy
skillshare sync --force
```

Real directories are written instead of symlinks. Trade-off: re-run `skillshare sync` after editing a source skill.

**Option 2 — point Antigravity at your source directory**

In Antigravity: **Settings → Customizations → Skill Custom Paths → "+ Add"**, then enter the **absolute** path to your skillshare source (e.g. `/Users/you/.config/skillshare/skills`). The `~` shorthand is not expanded, so a full path is required.

Either way, restart Antigravity to reload skills.

### Forge lost its settings, provider and skills after a sync {#forge-lost-settings}

**Cause:** An earlier skillshare version created `~/forge`. Forge uses that folder instead of `~/.forge` whenever it exists. Nothing was deleted: your files are still in `~/.forge`.

This applies only if skillshare created `~/forge`. If Forge has always used `~/forge`, leave it as it is. If you later move it to `~/.forge` with `forge config migrate`, do steps 2–4 before your next sync, or that sync may create `~/forge` again.

**Solution:**

1. Rename `~/forge`. Don't delete it: Forge may have saved newer conversations or logins there.
2. In `~/.config/skillshare/config.yaml`, change the forgecode skills path from `~/forge/skills` to `~/.forge/skills`. It may be written with your full home path. If you skip this, the next sync creates `~/forge` again.
3. If you share an `AGENTS.md` with Forge, also change its `path` under `extras` from `~/forge` to `~/.forge`.
4. Sync again:

```bash
skillshare sync -g
```

If you changed a path under `extras`, also run `skillshare sync extras -g`.

### `duplicate skill names`

Two skills resolve to the same name on one target. This can happen even with different source names when the target uses `prefixed` naming. Rename a local skill or use `include` and `exclude` filters. For tracked skills, use filters. Only in `prefixed` mode can you also change the prefix by tracking the repository again with `--name`.

```yaml
# Option 1: Rename the folder and the name in its SKILL.md
name: team-a-skill-name

# Option 2: Route with filters (global config)
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]

# Option 2: Route with filters (project config)
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

:::tip
If filters already isolate the duplicates, sync prints nothing about them — no action needed.
See [Target Filters](/docs/reference/targets/configuration#include--exclude-target-filters) for full syntax.
:::

---

## Agent Errors

### Warning: `No agents folder: <targets>`

**Cause:** You ran `skillshare sync --all`, `skillshare sync agents`, or `skillshare project add`, `edit` or `sync`, and one or more targets don't define an agents directory. Only the targets in [Agents — Supported Targets](/docs/understand/agents#supported-targets) have built-in agent paths; the others are skipped.

**Solutions:**

1. Ignore the warning if those targets don't need agents.
2. Add an `agents:` sub-key to the target in `config.yaml` to enable agent sync for it:

```yaml
targets:
  myapp:
    path: ~/myapp/skills
    agents:
      path: ~/myapp/agents
```

Then re-run `skillshare sync agents`.

3. For a project registered with [`skillshare project`](/docs/reference/commands/project), the warning means none of its tools has a project agents folder, so its agents go nowhere. Their folders are built in, so `config.yaml` cannot add one: leave the warning, drop the tools with `skillshare project edit <name> --target ...`, or turn agents off with `--no-agents`.

### `backup is not supported in project mode (except for agents)`

**Cause:** You ran `skillshare backup -p` (or `skillshare backup -p <target>`) without the `agents` filter. In project mode, only agent backups are supported — skill backups are global-only.

**Solution:** Add the `agents` positional argument or use `--all`:

```bash
skillshare backup -p agents          # Project agent targets
skillshare backup -p agents claude   # Specific target
skillshare backup -p --all           # Same as above (narrows to agents)
```

The same rule applies to `restore`: `restore is not supported in project mode (except for agents)`.

### `invalid agent name`

Check the agent entry in the project’s `config.yaml`. For an individual agent, use a nonempty name without a leading dot, slash or backslash. Put its folder in `group`.

### `source was lost by an earlier update; reinstall this agent` {#agent-source-lost}

**Cause:** Older versions of `update agents` rewrote an agent's recorded source to `/agents/<name>.md` and dropped its repository URL ([#777](https://github.com/runkids/skillshare/issues/777)). Without the repository, the agent cannot be checked or updated.

**Solution:** Install the agent again from its repository, which records the source correctly:

```bash
skillshare install <repo> --kind agent --all --force
```

### `.agentignore` patterns not taking effect

**Causes:**

1. The file is in the wrong location. It must live at the agents source root: `~/.config/skillshare/agents/.agentignore` (global) or `.skillshare/agents/.agentignore` (project).
2. Your pattern matches a different segment than you expect — the file uses [gitignore syntax](https://git-scm.com/docs/gitignore).

**Solution:** Confirm the file path with `skillshare doctor` and re-check the pattern. Patterns match the agent's file path, `.md` included: `draft-*` matches `draft-experiment.md`, but a hand-written `draft-experiment` line matches nothing. Use `skillshare disable <agent> --kind agent` to let the CLI write the entry for you; it adds the `.md`.

---

## Plugin Errors {#plugin-errors}

### `<agent> CLI is not installed or not on PATH` {#plugin-cli-not-on-path}

**Cause:** Plugin commands run the Agent's native CLI (`claude`, `codex`, and so on) on the machine running Skillshare, and that CLI was not found. A scheduled job or a dashboard started from a service often has a shorter `PATH` than your terminal.

**Solutions:**

1. Install the Agent's CLI on that machine.
2. If it is installed, add its directory to the `PATH` of whatever starts Skillshare, such as the scheduled job's environment.
3. For an [account target](/docs/reference/commands/plugin#accounts), you can set `cli` to the executable's absolute path instead.

### `Codex CLI not found on the machine running Skillshare` {#plugin-codex-not-found}

**Cause:** Skillshare looked for the Codex CLI on `PATH`, in the Homebrew folders, and inside the Codex desktop app, and found none. The message lists every place it looked.

**Solutions:**

1. Install the Codex app or the Codex CLI on that machine.
2. If Codex is somewhere else, set [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli) to its path in the environment that starts Skillshare, such as the scheduled job. It stays on that machine, so a config shared with another OS is not affected.

### `<agent> timed out or was cancelled` {#plugin-agent-timeout}

**Cause:** Skillshare stops an Agent CLI call after 3 minutes. For Codex, the reason can be its plugin catalog: `codex plugin list` downloads all of it again when the cached copy is more than three hours old, and a stopped download saves nothing.

Adding, syncing, checking, updating and removing plugins do not read that catalog, unless one of the plugins involved comes from Codex's own `openai-curated-remote` marketplace or Codex cannot list its marketplaces one at a time. `plugin list`, `plugin inspect`, the plugin TUI's list and import screens, and the dashboard's Plugins page still read it, because they show what is installed outside Skillshare too.

**Solutions:**

1. For Codex, run `codex plugin list --json` in a terminal and let it finish; it has no time limit there. For a Codex account, set `CODEX_HOME` to its folder first, because each account keeps its own copy of the catalog. Then try again within three hours. If the terminal has no `codex` command, use the full path of the CLI in the Codex desktop app; [the places Skillshare searches](/docs/reference/appendix/environment-variables#skillshare_codex_cli) list it.
2. For another Agent, run its CLI in a terminal to see what it is waiting for.

### `The native marketplace X is gone` {#plugin-marketplace-gone}

**Cause:** This machine has a local import receipt, but its native marketplace is no longer registered. Skillshare skips the operation; a receipt is not a reviewed reinstall source.

**Solutions:**

1. Restore the marketplace and install or update the plugin in the native client. Import its local ID into the declared package if it needs rebinding.
2. Or remove that Agent from the plugin and add the plugin again from its source. See [Cross-Machine Sync — Plugins](/docs/how-to/sharing/cross-machine-sync#plugins).

A second machine without a receipt instead shows **Import required on this machine** and skips that target. Install natively there, then import its local ID with the declared package name. For a Claude or Codex plugin, you can instead [share its native ID](/docs/reference/commands/plugin#native-ids) so sync installs it on each machine.

---

## Command Errors

### `unknown option: ...` / `unexpected argument: ...` {#unknown-option}

**Cause:** The command does not take that option or argument. Before 0.38.9, some commands skipped it and ran anyway, so a script that worked before can stop here. For example, `skillshare sync --dryrun` synced for real, and `skillshare sync claude` synced every target.

**Solution:** Remove or correct it. Run the command with `--help` to see the options it takes.

---

## Binary Errors

### `integration tests cannot find the binary`

**Cause:** Binary not built or wrong path.

**Solution:**
```bash
go build -o bin/skillshare ./cmd/skillshare
# Or set
export SKILLSHARE_TEST_BINARY=/path/to/skillshare
```

---

## Still Having Issues?

See [Troubleshooting Workflow](./troubleshooting-workflow.md) for a systematic debugging approach.
