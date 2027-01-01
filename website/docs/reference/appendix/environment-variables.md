---
sidebar_position: 2
description: Environment variables skillshare reads for configuration, web UI, MCP server, terminal colors, Git tokens, plugins, Git SSL/TLS, testing and other tools' homes.
---

# Environment Variables

The environment variables that change how skillshare behaves. Variables that belong to other tools, which skillshare follows to find their files, are listed under [Other tools' variables](#other-tools).

## Configuration

### SKILLSHARE_AUTO_UPDATE_CHECK {#skillshare_auto_update_check}

Override global `updates.auto_check` for automatic release-version checks and notifications.

```bash
SKILLSHARE_AUTO_UPDATE_CHECK=false skillshare status
```

**Default:** `updates.auto_check` in config.yaml, or `true` when unset.
Accepts `true`/`false`, `1`/`0`, `t`/`f` and Go boolean case variants; empty or
invalid values are ignored. The environment takes precedence without rewriting config.
CLI, web UI and compatible desktop app version notifications are suppressed when false;
explicit checks and upgrades remain available. GUI apps must inherit this variable
when launched. Desktop support requires an app release that includes
[skillshare-app#126](https://github.com/runkids/skillshare-app/pull/126); upgrading
the CLI alone does not disable checks in older desktop builds. See [updates](/docs/reference/commands/updates).

### SKILLSHARE_CONFIG

Override the config file path.

```bash
SKILLSHARE_CONFIG=~/custom-config.yaml skillshare status
```

**Default:** `~/.config/skillshare/config.yaml`

---

### XDG_CONFIG_HOME

Override the base configuration directory per the [XDG Base Directory Specification](https://specifications.freedesktop.org/basedir/latest/).

```bash
export XDG_CONFIG_HOME=~/my-config
# skillshare will use ~/my-config/skillshare/
```

**Default behavior:**

| Platform | Default |
|----------|---------|
| Linux | `~/.config/skillshare/` |
| macOS | `~/.config/skillshare/` |
| Windows | `%AppData%\skillshare\` |

**Priority:** `SKILLSHARE_CONFIG` > `XDG_CONFIG_HOME` > platform default.

Some targets, such as OpenCode and Crush, keep their skills under it too; see [Targets under `~/.config`](../targets/supported-targets.md#targets-under-config).

:::note
If you set `XDG_CONFIG_HOME` after initial setup, move your existing `~/.config/skillshare/` directory to the new location manually.
Update only the paths under `sources:` in `config.yaml` that pointed into the old directory. Run `skillshare sync -g` to refresh the global links.
:::

---

### XDG_DATA_HOME

Override the data directory (backups, trash).

```bash
export XDG_DATA_HOME=~/my-data
# skillshare will use ~/my-data/skillshare/backups/ and ~/my-data/skillshare/trash/
```

**Default:** `~/.local/share/skillshare/`

---

### XDG_STATE_HOME

Override the state directory (operation logs, machine-local project registrations and their mutation locks).

```bash
export XDG_STATE_HOME=~/my-state
# skillshare will use ~/my-state/skillshare/logs/, ~/my-state/skillshare/projects/
```

**Default:** `~/.local/state/skillshare/`

When unset, project registrations and their locks default to `%LOCALAPPDATA%\skillshare\state` on Windows. Keep this override local to the machine. See [shared and local registrations](../commands/project.md#local-registrations).

---

### XDG_CACHE_HOME

Override the cache directory (version check cache, UI dist cache).

```bash
export XDG_CACHE_HOME=~/my-cache
# skillshare will use ~/my-cache/skillshare/
```

**Default:** `~/.cache/skillshare/`

:::tip Automatic migration
Starting from v0.13.0, skillshare follows the XDG Base Directory Specification for backups, trash, and logs. If you're upgrading from an older version, these directories are automatically migrated from `~/.config/skillshare/` to their proper XDG locations on first run.
:::

---

### SKILLSHARE_GITLAB_HOSTS

Comma-separated list of self-managed GitLab hostnames to treat with nested subgroup support. Useful in CI/CD where you may not have a config file.

```bash
SKILLSHARE_GITLAB_HOSTS=git.company.com,code.internal.io skillshare install git.company.com/team/frontend/ui
```

When both the env var and config file [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts) are set, their values are **merged** (deduplicated). Invalid entries (containing scheme, path, port, or empty) are silently skipped.

**Default:** None (only config file values are used)

---

### SKILLSHARE_AZURE_HOSTS

Comma-separated list of self-hosted Azure DevOps Server hostnames.

```bash
SKILLSHARE_AZURE_HOSTS=azuredevops.mycompany.com,tfs.internal.io
```

When both the env var and config file [`azure_hosts`](/docs/reference/targets/configuration#azure_hosts) are set, their values are **merged** (deduplicated). Invalid entries in the env var are silently skipped.

**Default:** _(none)_

### SKILLSHARE_GITEA_HOSTS

Comma-separated list of self-hosted Gitea hostnames. Hosts containing `gitea` in the name are detected without it.

```bash
SKILLSHARE_GITEA_HOSTS=git.company.com,code.internal.io
```

Merged with the config file's [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts).

**Default:** _(none)_

### SKILLSHARE_CNB_HOSTS

Comma-separated list of self-hosted CNB hostnames. `cnb.cool` is detected without it.

```bash
SKILLSHARE_CNB_HOSTS=cnb.company.com
```

Merged with the config file's [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts).

**Default:** _(none)_

---

## Web UI

### SKILLSHARE_UI_BASE_PATH

Set the URL sub-path for serving the web dashboard behind a reverse proxy.

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare skillshare ui --host 0.0.0.0 --no-open
```

Equivalent to `--base-path /skillshare`. The flag takes precedence if both are set.

**Default:** None (dashboard served at root `/`)

See [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy) for Nginx and Caddy examples.

### SKILLSHARE_UI_TRUSTED_ORIGINS

Comma-separated addresses the web dashboard answers at besides `localhost` and IP addresses, such as the domain of a reverse proxy.

```bash
SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

Equivalent to `--trusted-origin https://tools.example.com`. When the flag is given, the variable is ignored.

**Default:** None

See [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy).

### SKILLSHARE_UI_HOST

The address `skillshare ui start` binds, and the one `skillshare ui stop` stops.

```bash
SKILLSHARE_UI_HOST=0.0.0.0 skillshare ui start --no-open
```

`--host` takes precedence. Plain `skillshare ui` does not read it; pass `--host` there. When this, `SKILLSHARE_UI_PORT` or `SKILLSHARE_UI_BASE_PATH` is set, `start` and `stop` use the variables instead of the address the last background server recorded.

**Default:** `127.0.0.1`

### SKILLSHARE_UI_PORT

The port `skillshare ui start` listens on, and the one `skillshare ui stop` stops.

```bash
SKILLSHARE_UI_PORT=8080 skillshare ui start
```

`--port` takes precedence. Plain `skillshare ui` does not read it; pass `--port` there.

**Default:** `19420`

### SKILLSHARE_HEADLESS

Set it to `1` where nobody sits at the server's screen, such as a remote host or a container. The dashboard then answers its buttons that open a file manager or an editor on the server's machine with an error, instead of opening a window there. Any other value has no effect.

```bash
SKILLSHARE_HEADLESS=1 skillshare ui --host 0.0.0.0 --no-open
```

**Default:** None

### VISUAL / EDITOR

When the dashboard opens a file in an editor and no editor was picked, it tries `$VISUAL`, then `$EDITOR`. A value may include arguments, such as `code --wait`. Terminal editors (`vi`, `vim`, `nvim`, `nano`, `pico`, `micro`, `hx`, `helix`) are skipped, because the dashboard has no terminal to run them in.

```bash
export VISUAL="code --wait"
```

**Default:** Without a usable value, the first of `code`, `cursor`, `zed`, `subl`, `windsurf` and `idea` found on `PATH`, then the operating system's default app for the file.

---

## MCP Server {#mcp-server}

### SKILLSHARE_MCP_TOKEN

The bearer token HTTP clients must send to [`skillshare mcp serve --http`](/docs/reference/commands/mcp#serve-skills-over-mcp). It is required when the address is not a loopback address. When it is set, every request must carry it.

```bash
SKILLSHARE_MCP_TOKEN=change-me skillshare mcp serve --http 0.0.0.0:8765 \
  --tls-cert cert.pem --tls-key key.pem
```

**Default:** None

---

## Terminal Colors {#terminal-colors}

### SKILLSHARE_THEME

The palette of CLI and TUI output: `light`, `dark` or `auto`. With `auto`, an unknown value, or nothing set, skillshare asks the terminal for its background color and waits up to 300 milliseconds for the answer. Without an answer it reads the background from `COLORFGBG` when that is set, and otherwise uses `dark`. With `light` or `dark` set, it does not ask. [`doctor`](/docs/reference/commands/doctor) reports the theme in use.

```bash
export SKILLSHARE_THEME=light
```

**Default:** `auto`

### NO_COLOR

Any non-empty value turns colors off, as [no-color.org](https://no-color.org/) defines. It takes precedence over `SKILLSHARE_THEME`.

```bash
NO_COLOR=1 skillshare status
```

### CI / TERM

Outside Windows, skillshare asks the terminal for its background color only when stdin and stdout are terminals, `CI` is not set, and `TERM` is neither empty nor `dumb`. Otherwise, without `SKILLSHARE_THEME`, it uses the `dark` palette. Under screen or tmux (`TERM` starting with `screen` or `tmux`) it does not ask, and reads only `COLORFGBG`.

---

## GitHub API

### GITHUB_TOKEN

GitHub personal access token.

Provider tokens are sent only over HTTPS on the default port (or 443): `github.com`, `gitlab.com`, `bitbucket.org`, `dev.azure.com`, `*.visualstudio.com`, `gitea.com`, and `cnb.cool`. Self-hosted Gitea/CNB requires an exact hostname in `gitea_hosts`/`cnb_hosts`, even if its name contains the provider name. For self-hosted GitHub/GitLab or other hosts, use a host-scoped Git credential helper, or set `SKILLSHARE_GIT_TOKEN` only for the intended invocation. That generic fallback can be sent to **any HTTPS source**; provider-looking names do not authorize provider tokens.

**Used for:**
- GitHub API requests (`skillshare search`, `skillshare install`)
- **Git clone authentication** — automatically injected when installing private repos via HTTPS

**Creating a token:**
1. Go to https://github.com/settings/tokens
2. Generate new token (classic)
3. Scope: `repo` for private repos, none for public repos
4. Copy the token

Official docs: [Managing your personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)

**Usage:**
```bash
export GITHUB_TOKEN=ghp_your_token_here
skillshare install https://github.com/org/private-skills.git --track
```

**Windows:**
```powershell
# Current session
$env:GITHUB_TOKEN = "ghp_your_token"

# Permanent
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

### GH_TOKEN

Alternative GitHub token variable. Used by the [GitHub CLI (`gh`)](https://cli.github.com/) and recognized by skillshare as a fallback.

**Token resolution order:** `GITHUB_TOKEN` → `GH_TOKEN` → `gh auth token`

If you already use `gh` and have authenticated via `gh auth login`, skillshare picks up the token automatically — no extra env vars needed.

```bash
export GH_TOKEN=ghp_your_token_here
skillshare search "react patterns"
```

---

## Git Authentication {#git-authentication}

These variables enable HTTPS authentication for private repositories. When set, skillshare automatically injects the token during `install` and `update` — no URL modification needed.

See [Private Repositories](/docs/reference/commands/install#private-repositories) for details and CI/CD examples.


### GITLAB_TOKEN

GitLab personal access or CI job token. Used for HTTPS clone of GitLab-hosted private repos.

**Creating a token:**
1. Go to https://gitlab.com/-/user_settings/personal_access_tokens
2. Add new token
3. Scopes: `read_repository` (pull only) or `read_repository` + `write_repository` (push & pull)
4. Copy the token (prefix `glpat-`)

Official docs: [Token overview](https://docs.gitlab.com/security/tokens/)

:::warning Token types
Only **Personal Access Token** (`glpat-`) and **Project/Group Access Token** work for git operations. Feed Tokens (`glft-`) do **not** have git access.
:::

```bash
export GITLAB_TOKEN=glpat-xxxxxxxxxxxxxxxxxxxx
skillshare install https://gitlab.com/org/skills.git --track
```

**Windows:**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxxxxxxxxxxxxxxxxxx"
```

### BITBUCKET_TOKEN

Bitbucket repository access token, or app password. Used for HTTPS clone of Bitbucket-hosted private repos.

**Creating a token (repository access token):**
1. Go to Repository → Settings → Access tokens
2. Create token with **Read** permission (pull only) or **Read + Write** (push & pull)
3. Copy the token — uses `x-token-auth` automatically (no username needed)

**Creating a token (app password):**
1. Go to https://bitbucket.org/account/settings/app-passwords/
2. Create app password with **Repositories: Read** (pull only) or **Repositories: Read + Write** (push & pull)
3. Also set `BITBUCKET_USERNAME` (or include it in the URL as `https://<username>@bitbucket.org/...`)

Official docs: [Access tokens](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

**Windows:**
```powershell
$env:BITBUCKET_USERNAME = "your_bitbucket_username"
$env:BITBUCKET_TOKEN = "your_app_password"
```

### BITBUCKET_USERNAME

Bitbucket username used with `BITBUCKET_TOKEN` when that token is an app password.

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### AZURE_DEVOPS_TOKEN

Azure DevOps Personal Access Token (PAT). Used for HTTPS clone of Azure DevOps-hosted private repos.

**Creating a token:**
1. Go to `https://dev.azure.com/{org}/_usersSettings/tokens`
2. Select **+ New Token**
3. Scopes: **Code → Read** (pull only) or **Code → Read & Write** (push & pull)
4. Copy the token (84-character string with `AZDO` signature)

Official docs: [Use Personal Access Tokens](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

```bash
export AZURE_DEVOPS_TOKEN=your_pat_here
skillshare install https://dev.azure.com/org/project/_git/repo --track
```

**Windows:**
```powershell
$env:AZURE_DEVOPS_TOKEN = "your_pat_here"
```

### GITEA_TOKEN

Gitea access token. Used for HTTPS clone of private repos on `gitea.com` and self-hosted Gitea, and for the Gitea Contents API when a subdirectory is installed without a full clone.

**Creating a token:**
1. In Gitea, go to **Settings → Applications**
2. Generate a new token
3. Permissions: `repository: Read` (pull only) or `repository: Read and Write` (push & pull)

```bash
export GITEA_TOKEN=your_token
skillshare install https://gitea.com/org/skills.git --track
```

**Windows:**
```powershell
$env:GITEA_TOKEN = "your_token"
```

Self-hosted Gitea requires an exact hostname in [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) to authorize `GITEA_TOKEN`, even when the name contains `gitea`. Provider authentication requires HTTPS on the default port or 443.

### CNB_TOKEN

[CNB](https://cnb.cool) access token with read permission on the repository. Used for HTTPS clone of private repos on `cnb.cool` and self-hosted CNB.

```bash
export CNB_TOKEN=your_token
skillshare install https://cnb.cool/org/skills --track
```

**Windows:**
```powershell
$env:CNB_TOKEN = "your_token"
```

A private deployment on another domain needs [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts).

### SKILLSHARE_GIT_TOKEN

Generic fallback token for any HTTPS git host. Used when no platform-specific token is set.

```bash
export SKILLSHARE_GIT_TOKEN=your_token
skillshare install https://git.example.com/org/skills.git --track
```

**Windows:**
```powershell
$env:SKILLSHARE_GIT_TOKEN = "your_token"
```

**Token priority:** Platform-specific (`GITHUB_TOKEN`, `GITLAB_TOKEN`, `BITBUCKET_TOKEN`, `AZURE_DEVOPS_TOKEN`, `GITEA_TOKEN`, `CNB_TOKEN`) > `SKILLSHARE_GIT_TOKEN`.

---

## Plugins and hooks {#plugins}

### SKILLSHARE_CODEX_CLI

The Codex CLI that [plugin commands](/docs/reference/commands/plugin) and [`skillshare run`](/docs/reference/commands/run) use, on this machine only. Set it when Skillshare cannot find Codex by itself. It is read from the environment, so a `config.yaml` shared between macOS and Windows does not need a path that is wrong on the other one.

Without it, Skillshare runs `codex` from `PATH`, then tries these places:

| OS | Places |
|---|---|
| macOS | `/opt/homebrew/bin/codex`, `/usr/local/bin/codex`, and the CLI inside the Codex app (`ChatGPT.app` or `Codex.app` in `/Applications` or `~/Applications`) |
| Windows | `%LOCALAPPDATA%\Programs\OpenAI\Codex\bin\codex.exe` from the official PowerShell installer, then the CLI the Codex app installs, `%LOCALAPPDATA%\OpenAI\Codex\bin\<version>\codex.exe` (the newest one) |

```bash
export SKILLSHARE_CODEX_CLI=/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin/codex
```

**Windows:**
```powershell
$env:SKILLSHARE_CODEX_CLI = "C:\Tools\codex.exe"
```

An [account target](/docs/reference/commands/plugin#accounts) with its own `cli` keeps that `cli`.

### SKILLSHARE_OPENCODE_CLI

The OpenCode CLI that [plugin commands](/docs/reference/commands/plugin), [hooks](/docs/reference/commands/hooks) and [`skillshare run`](/docs/reference/commands/run) use, on this machine only. They ask it for its version to choose between OpenCode v1 and v2. Set it when Skillshare cannot find OpenCode by itself, for example for an AppImage. It is read from the environment, so a `config.yaml` shared between machines does not need a machine-specific path.

Without it, Skillshare runs `opencode` from `PATH`, then tries the CLI that OpenCode Desktop bundles, in this order: the stable app first, then Beta and Dev, then the folders earlier releases installed into:

| OS | Places |
|---|---|
| macOS | `OpenCode.app`, `OpenCode Beta.app` or `OpenCode Dev.app` in `/Applications` or `~/Applications`, at `Contents/Resources/opencode-cli` (earlier releases: `Contents/MacOS/opencode-cli`) |
| Windows | `%LOCALAPPDATA%\Programs\ai.opencode.desktop\resources\opencode-cli.exe`, with `.beta` or `.dev` after the app ID for the other channels (earlier releases: `%LOCALAPPDATA%\Programs\@opencodedesktop\resources\opencode-cli.exe`, or `opencode-cli.exe` in `%LOCALAPPDATA%\OpenCode`, `OpenCode Beta` or `OpenCode Dev`) |
| Linux | `/opt/OpenCode/resources/opencode-cli` from the deb or rpm package, `/opt/OpenCode Beta/…` or `/opt/OpenCode Dev/…` for the other channels (earlier releases: `/usr/bin/opencode-cli`) |

```bash
export SKILLSHARE_OPENCODE_CLI=/path/to/opencode-cli
```

**Windows:**
```powershell
$env:SKILLSHARE_OPENCODE_CLI = "C:\Tools\opencode.exe"
```

An account target with its own `cli`, for [plugins](/docs/reference/commands/plugin#accounts) or [hooks](/docs/reference/commands/hooks#accounts), keeps that `cli`.

---

## HTTPS Archives {#archive-limits}

Limits for [skills installed from HTTPS archive URLs](/docs/reference/commands/install#https-zip-archives). Each takes a positive whole number; any other value keeps the default, and a value above `1099511627776` (1 TiB) counts as that. The defaults match those of Vercel's `skills` CLI.

### SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES

Largest archive download, in bytes. Default `10485760` (10 MiB).

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES

Largest total size of the extracted files, in bytes. Default `26214400` (25 MiB).

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES

Most entries an archive may hold. Default `1000`.

```bash
SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES=52428800 skillshare install https://host/large-pack.zip
```

---

## Git SSL / TLS {#git-ssl--tls}

These standard Git environment variables are passed through to all git operations. They are useful for self-hosted Git servers (GitLab, Gitea, etc.) with self-signed certificates or internal CAs.

### GIT_SSL_CAINFO

Path to a custom CA certificate bundle. Use this when your self-hosted Git server uses a certificate signed by an internal CA.

```bash
export GIT_SSL_CAINFO=/path/to/ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

### GIT_SSL_NO_VERIFY

Disable SSL certificate verification entirely. Use as a last resort when CA certificate setup is not feasible.

:::warning Security risk
Disabling SSL verification makes connections vulnerable to man-in-the-middle attacks. Prefer `GIT_SSL_CAINFO` with a proper CA bundle, or use SSH instead.
:::

```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**Alternative: use SSH to avoid SSL entirely:**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

### GIT_SSH_COMMAND

Git's SSH command, passed through to git like the variables above, for a custom key or proxy.

```bash
GIT_SSH_COMMAND="ssh -i ~/.ssh/skills_key" skillshare install git@github.com:org/skills.git --track
```

When it is not set, the remote check of [`init --remote`](/docs/reference/commands/init) runs `ssh -o BatchMode=yes -o ConnectTimeout=8`, so a missing key fails within seconds instead of waiting for a passphrase.

---

## Testing

### SKILLSHARE_TEST_BINARY

Override the CLI binary path for integration tests.

```bash
SKILLSHARE_TEST_BINARY=/path/to/skillshare go test ./tests/integration
```

**Default:** `bin/skillshare` in project root

---

## Other Tools' Variables {#other-tools}

These belong to the tools skillshare syncs to. Set them as each tool documents; skillshare reads them to find the files that tool uses.

| Variable | Tool | What skillshare does |
|----------|------|----------------------|
| `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `OPENCODE_CONFIG_DIR`, `PI_CODING_AGENT_DIR`, `GROK_HOME`, `COPILOT_HOME` and other Agent homes | Claude Code, Codex, OpenCode, Pi, Oh My Pi, Grok, Copilot and others | Writes that Agent's global MCP and hook files in the home the variable names; [native destinations](/docs/reference/commands/mcp#native-destinations) lists them. For Claude Code, Codex, OpenCode, Pi and Oh My Pi, a value that matches a declared [account's `config_dir`](/docs/reference/targets/configuration#agent-config-dir) leaves the plain target at its default home. For the tools in [this table](/docs/reference/targets/supported-targets#tool-folder-variables), skills, agents and instruction files follow the variable too |
| `OPENCODE_CONFIG`, `OPENCODE_CONFIG_CONTENT` | OpenCode | Global [plugin](/docs/reference/commands/plugin) sync follows an absolute `OPENCODE_CONFIG`. Project plugin sync refuses while `OPENCODE_CONFIG` or `OPENCODE_CONFIG_DIR` is set, and plugin sync refuses while `OPENCODE_CONFIG_CONTENT` is set. [Hooks](/docs/reference/commands/hooks) refuse to manage OpenCode registrations while `OPENCODE_CONFIG` or `OPENCODE_CONFIG_CONTENT` is set |
| `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS`, `OPENCODE_DISABLE_CLAUDE_CODE`, `OPENCODE_DISABLE_EXTERNAL_SKILLS` | OpenCode | Stops counting the folders OpenCode then skips, such as `~/.claude/skills` and `.claude/skills`, as ones OpenCode reads; [`doctor`](/docs/reference/commands/doctor) reports them |
| `PI_CODING_AGENT_SESSION_DIR` | Pi | [`analyze`](/docs/reference/commands/analyze#skill-usage) also counts skill loads in the Pi session logs this absolute folder holds |
| `PI_CONFIG_DIR`, `PI_CODING_AGENT_DIR` | Oh My Pi | Block OMP [plugin management](/docs/reference/commands/plugin); a named profile ignores `PI_CODING_AGENT_DIR` |
| `OMP_PROFILE`, `PI_PROFILE` | Oh My Pi | Select the named profile whose plugin store OMP [plugin management](/docs/reference/commands/plugin) uses (`OMP_PROFILE` wins when defined) |
| `PI_CONFIG_FILES` | Oh My Pi | Reports which OMP extensions are enabled as unknown, since config overlays can change it |
| `XDG_DATA_HOME` | Muse Code | Muse keeps installed plugins under `$XDG_DATA_HOME/muse`. Skillshare ties the [plugins](/docs/reference/commands/plugin) it installed there to that folder, so after the variable changes it blocks them until you set it back. A Muse account's [`data_dir`](/docs/reference/targets/configuration#agent-config-dir) is set as `XDG_DATA_HOME` for that account only; while the variable points at an account's store, the plain `muse` target is blocked |
| The variable that selects an account | Claude Code, Codex, OpenCode, Pi, Oh My Pi, Muse Code | [`skillshare run`](/docs/reference/commands/run#accounts) sets it for the Agent it starts |
| `HERDR_APP_HOME` | Herdr | The home of the [`herdr-app`](/docs/reference/commands/plugin) target, instead of `~/.config/herdr-app` |
| `OPENCODE_CONFIG_DIR`, `KILO_CONFIG_DIR`, `GOOSE_PATH_ROOT`, `CRUSH_SKILLS_DIR` | OpenCode, Kilo Code, Goose, Crush | Global skills, agents and instruction files, and Goose's MCP `config.yaml`, go where the tool reads them; see [each tool's own folder variable](/docs/reference/targets/supported-targets#tool-folder-variables) |
| `CLAW_CONFIG_HOME` | Claw Code | Global skills go to `<CLAW_CONFIG_HOME>/skills`; see [supported targets](/docs/reference/targets/supported-targets) |
| `DSH_HOME` | DeepSeek Harness | Global skills go to `<DSH_HOME>/skills`, and the dashboard reads [its MCP servers](/docs/reference/commands/mcp#deepseek-harness) there; see [supported targets](/docs/reference/targets/supported-targets) |
| `GLAB_CONFIG_DIR` | GitLab Duo | Global skills go to `<GLAB_CONFIG_DIR>/skills`; see [supported targets](/docs/reference/targets/supported-targets) |
| `GIT_CONFIG_GLOBAL` | Git | [Git hooks](/docs/reference/commands/hooks#git-hooks) add their include to this file instead of the usual global Git config |

---

## Usage Examples

### Temporary override

```bash
# Single command
SKILLSHARE_CONFIG=/tmp/test-config.yaml skillshare status

# Multiple commands
export SKILLSHARE_CONFIG=/tmp/test-config.yaml
skillshare status
skillshare list
unset SKILLSHARE_CONFIG
```

### Permanent setup (macOS/Linux)

Add to `~/.bashrc` or `~/.zshrc`:
```bash
export GITHUB_TOKEN="ghp_your_token_here"
```

### Permanent setup (Windows)

```powershell
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

## Summary

| Variable | Purpose | Default |
|----------|---------|---------|
| `SKILLSHARE_AUTO_UPDATE_CHECK` | Automatic release-version checks | `updates.auto_check`, or `true` |
| `SKILLSHARE_CONFIG` | Config file path | `~/.config/skillshare/config.yaml` |
| `SKILLSHARE_UI_BASE_PATH` | Web UI sub-path for reverse proxy | None |
| `SKILLSHARE_UI_TRUSTED_ORIGINS` | Web UI addresses besides localhost and IPs (comma-separated) | None |
| `SKILLSHARE_UI_HOST` | Address for `ui start` and `ui stop` | `127.0.0.1` |
| `SKILLSHARE_UI_PORT` | Port for `ui start` and `ui stop` | `19420` |
| `SKILLSHARE_HEADLESS` | `1` stops the dashboard opening a file manager or editor | None |
| `VISUAL`, `EDITOR` | Editor the dashboard opens files in | Known editors on `PATH`, then the system default |
| `SKILLSHARE_MCP_TOKEN` | Bearer token for `mcp serve --http` | None |
| `SKILLSHARE_THEME` | CLI and TUI palette (`light`, `dark`, `auto`) | `auto` |
| `NO_COLOR` | Turn colors off | None |
| `SKILLSHARE_GITLAB_HOSTS` | Custom GitLab hostnames (comma-separated) | None |
| `SKILLSHARE_AZURE_HOSTS` | Custom Azure DevOps Server hostnames (comma-separated) | None |
| `SKILLSHARE_GITEA_HOSTS` | Custom Gitea hostnames (comma-separated) | None |
| `SKILLSHARE_CNB_HOSTS` | Custom CNB hostnames (comma-separated) | None |
| `XDG_CONFIG_HOME` | Base config directory | `~/.config` (Linux/macOS), `%AppData%` (Windows) |
| `XDG_DATA_HOME` | Data directory (backups, trash) | `~/.local/share` |
| `XDG_STATE_HOME` | State directory (logs, local project registrations and locks) | `~/.local/state` |
| `XDG_CACHE_HOME` | Cache directory (version check, UI) | `~/.cache` |
| `GITHUB_TOKEN` | GitHub API + git clone auth | None |
| `GH_TOKEN` | GitHub API (fallback for `GITHUB_TOKEN`) | None |
| `GITLAB_TOKEN` | GitLab git clone auth | None |
| `BITBUCKET_TOKEN` | Bitbucket git clone auth | None |
| `BITBUCKET_USERNAME` | Bitbucket username for app password auth | None |
| `AZURE_DEVOPS_TOKEN` | Azure DevOps git clone auth | None |
| `GITEA_TOKEN` | Gitea git clone + Contents API auth | None |
| `CNB_TOKEN` | CNB git clone + contents API auth | None |
| `SKILLSHARE_GIT_TOKEN` | Generic git clone auth (fallback) | None |
| `SKILLSHARE_CODEX_CLI` | Codex CLI for plugin commands and `skillshare run` on this machine | `codex` on `PATH`, then known install places |
| `SKILLSHARE_OPENCODE_CLI` | OpenCode CLI for plugin commands, hooks and `skillshare run` on this machine | `opencode` on `PATH`, then OpenCode Desktop |
| `SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES` | Largest HTTPS archive download, in bytes | `10485760` (10 MiB) |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES` | Largest extracted size of an HTTPS archive, in bytes | `26214400` (25 MiB) |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES` | Most entries in an HTTPS archive | `1000` |
| `GIT_SSL_CAINFO` | Custom CA certificate bundle path | System default |
| `GIT_SSL_NO_VERIFY` | Disable SSL certificate verification | `false` |
| `GIT_SSH_COMMAND` | SSH command for git | Git's default; batch mode for the `init --remote` check |
| `SKILLSHARE_TEST_BINARY` | Test binary path | `bin/skillshare` |

---

## Related

- [Configuration](/docs/reference/targets/configuration) — Config file reference
- [Windows Issues](/docs/troubleshooting/windows) — Windows environment setup
