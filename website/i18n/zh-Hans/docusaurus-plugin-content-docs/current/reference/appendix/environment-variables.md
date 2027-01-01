---
sidebar_position: 2
---

# Environment Variables

会改变 skillshare 行为的环境变量。属于其他工具、由 skillshare 用来查找这些工具文件的变量，列在[其他工具的变量](#other-tools)中。

## Configuration

### SKILLSHARE_AUTO_UPDATE_CHECK {#skillshare_auto_update_check}

覆盖全局 config.yaml 的 `updates.auto_check`。设为 `false` 时，CLI、Web UI 和支持此设置的桌面 App 停止自动版本检查，不显示更新通知或版本徽章；仍可手动检查与升级。环境变量优先于配置文件，不会回写。未设置时使用配置文件，默认为 `true`。接受 `true/false`、`1/0`、`t/f` 及 Go 布尔值大小写变体；空值或无效值忽略。GUI App 必须在启动时继承此环境变量。

```bash
SKILLSHARE_AUTO_UPDATE_CHECK=false skillshare status
```

桌面支持需要包含 [skillshare-app#126](https://github.com/runkids/skillshare-app/pull/126) 的 App 版本；只升级 CLI 不会关闭旧版桌面 App 的自动检查。

[updates](/docs/reference/commands/updates)

### SKILLSHARE_CONFIG

覆盖配置文件路径。

```bash
SKILLSHARE_CONFIG=~/custom-config.yaml skillshare status
```

**默认值：** `~/.config/skillshare/config.yaml`

---

### XDG_CONFIG_HOME

按照 [XDG Base Directory Specification](https://specifications.freedesktop.org/basedir/latest/) 覆盖基础配置目录。

```bash
export XDG_CONFIG_HOME=~/my-config
# skillshare 将使用 ~/my-config/skillshare/
```

**默认行为：**

| Platform | Default |
|----------|---------|
| Linux | `~/.config/skillshare/` |
| macOS | `~/.config/skillshare/` |
| Windows | `%AppData%\skillshare\` |

**优先级：** `SKILLSHARE_CONFIG` > `XDG_CONFIG_HOME` > 平台默认值。

某些 target（例如 OpenCode 和 Crush）也会把它们的 skills 放在该目录下；参见[位于 `~/.config` 下的 Target](../targets/supported-targets.md#targets-under-config)。

:::note
如果你在初始设置之后才设置 `XDG_CONFIG_HOME`，需要手动将现有的 `~/.config/skillshare/` 目录移动到新位置。
在 `config.yaml` 的 `sources:` 下，只修改指向旧目录的路径。运行 `skillshare sync -g` 更新全局链接。
:::

---

### XDG_DATA_HOME

覆盖数据目录（backups、trash）。

```bash
export XDG_DATA_HOME=~/my-data
# skillshare 将使用 ~/my-data/skillshare/backups/ 和 ~/my-data/skillshare/trash/
```

**默认值：** `~/.local/share/skillshare/`

---

### XDG_STATE_HOME

覆盖状态目录（操作日志、本机项目注册及其修改锁）。

```bash
export XDG_STATE_HOME=~/my-state
# skillshare 将使用 ~/my-state/skillshare/logs/, ~/my-state/skillshare/projects/
```

**默认值：** `~/.local/state/skillshare/`

未设置时，Windows 上的项目注册及锁默认存放在 `%LOCALAPPDATA%\skillshare\state`。请将此覆盖路径保留在本机。参见[本机与共享注册](../commands/project.md#local-registrations)。

---

### XDG_CACHE_HOME

覆盖缓存目录（版本检查缓存、UI dist 缓存）。

```bash
export XDG_CACHE_HOME=~/my-cache
# skillshare 将使用 ~/my-cache/skillshare/
```

**默认值：** `~/.cache/skillshare/`

:::tip Automatic migration
从 v0.13.0 开始，skillshare 遵循 XDG Base Directory Specification 存放 backups、trash 和 logs。如果你从旧版本升级，这些目录会在首次运行时自动从 `~/.config/skillshare/` 迁移到正确的 XDG 位置。
:::

---

### SKILLSHARE_GITLAB_HOSTS

以逗号分隔的自建 GitLab 主机名列表，用于启用嵌套子群组（nested subgroup）支持。适用于没有配置文件的 CI/CD 环境。

```bash
SKILLSHARE_GITLAB_HOSTS=git.company.com,code.internal.io skillshare install git.company.com/team/frontend/ui
```

当环境变量与配置文件中的 [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts) 同时设置时，两者的值会被**合并**（并去重）。无效条目（包含 scheme、path、port 或为空）会被静默跳过。

**默认值：** 无（仅使用配置文件中的值）

---

### SKILLSHARE_AZURE_HOSTS

以逗号分隔的自建 Azure DevOps Server 主机名列表。

```bash
SKILLSHARE_AZURE_HOSTS=azuredevops.mycompany.com,tfs.internal.io
```

当环境变量与配置文件中的 [`azure_hosts`](/docs/reference/targets/configuration#azure_hosts) 同时设置时，两者的值会被**合并**（并去重）。环境变量中的无效条目会被静默跳过。

**默认值：** _(无)_

### SKILLSHARE_GITEA_HOSTS

以逗号分隔的自建 Gitea 主机名列表。名称中包含 `gitea` 的主机无需在此列出即可被识别。

```bash
SKILLSHARE_GITEA_HOSTS=git.company.com,code.internal.io
```

会与配置文件中的 [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) 合并。

**默认值：** _(无)_

### SKILLSHARE_CNB_HOSTS

以逗号分隔的自建 CNB 主机名列表。`cnb.cool` 无需在此列出即可被识别。

```bash
SKILLSHARE_CNB_HOSTS=cnb.company.com
```

会与配置文件中的 [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts) 合并。

**默认值：** _(无)_

---

## Web UI

### SKILLSHARE_UI_BASE_PATH

设置在反向代理后面提供 Web dashboard 时使用的 URL 子路径。

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare skillshare ui --host 0.0.0.0 --no-open
```

等同于 `--base-path /skillshare`。若两者都设置，flag 优先。

**默认值：** 无（dashboard 在根路径 `/` 提供）

参见 [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy) 获取 Nginx 与 Caddy 的示例。

### SKILLSHARE_UI_TRUSTED_ORIGINS

以逗号分隔的地址列表，除 `localhost` 和 IP 地址外，Web dashboard 还会在这些地址上响应，例如反向代理的域名。

```bash
SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

等同于 `--trusted-origin https://tools.example.com`。指定该 flag 时，此变量会被忽略。

**默认值：** 无

参见 [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy)。

### SKILLSHARE_UI_HOST

`skillshare ui start` 绑定的地址，也是 `skillshare ui stop` 要停止的地址。

```bash
SKILLSHARE_UI_HOST=0.0.0.0 skillshare ui start --no-open
```

`--host` 优先。单独运行 `skillshare ui` 不会读取该变量，需在那里传入 `--host`。设置了该变量、`SKILLSHARE_UI_PORT` 或 `SKILLSHARE_UI_BASE_PATH` 之一时，`start` 和 `stop` 使用这些变量，而不是上一次后台服务器记录的地址。

**默认值：**`127.0.0.1`

### SKILLSHARE_UI_PORT

`skillshare ui start` 监听的端口，也是 `skillshare ui stop` 要停止的端口。

```bash
SKILLSHARE_UI_PORT=8080 skillshare ui start
```

`--port` 优先。单独运行 `skillshare ui` 不会读取该变量，需在那里传入 `--port`。

**默认值：**`19420`

### SKILLSHARE_HEADLESS

在没人守在服务器屏幕前的环境（如远程主机或容器）中设为 `1`。此后，dashboard 中用于在服务器所在机器上打开文件管理器或编辑器的按钮会返回错误，而不是在那台机器上弹出窗口。其他值无效。

```bash
SKILLSHARE_HEADLESS=1 skillshare ui --host 0.0.0.0 --no-open
```

**默认值：**无

### VISUAL / EDITOR

dashboard 用编辑器打开文件且未选定编辑器时，会依次尝试 `$VISUAL`、`$EDITOR`。值可以带参数，例如 `code --wait`。终端编辑器（`vi`、`vim`、`nvim`、`nano`、`pico`、`micro`、`hx`、`helix`）会被跳过，因为 dashboard 没有终端来运行它们。

```bash
export VISUAL="code --wait"
```

**默认值：**没有可用值时，使用 `PATH` 中最先找到的 `code`、`cursor`、`zed`、`subl`、`windsurf`、`idea`，再不行则使用操作系统对该文件的默认应用

---

## MCP Server {#mcp-server}

### SKILLSHARE_MCP_TOKEN

HTTP 客户端必须发送给 [`skillshare mcp serve --http`](/docs/reference/commands/mcp#serve-skills-over-mcp) 的 bearer token。当地址不是 loopback 地址时必须设置。设置后，每个请求都必须携带它。

```bash
SKILLSHARE_MCP_TOKEN=change-me skillshare mcp serve --http 0.0.0.0:8765 \
  --tls-cert cert.pem --tls-key key.pem
```

**默认值：**无

---

## Terminal Colors {#terminal-colors}

### SKILLSHARE_THEME

CLI 和 TUI 输出的配色：`light`、`dark` 或 `auto`。取值为 `auto`、未知值或未设置时，skillshare 会向终端查询背景色，最多等待 300 毫秒。没有应答时，若设置了 `COLORFGBG` 则从中读取背景色，否则使用 `dark`。设为 `light` 或 `dark` 时不会查询。[`doctor`](/docs/reference/commands/doctor) 会报告当前使用的主题。

```bash
export SKILLSHARE_THEME=light
```

**默认值：**`auto`

### NO_COLOR

任何非空值都会关闭颜色，定义见 [no-color.org](https://no-color.org/)。它优先于 `SKILLSHARE_THEME`。

```bash
NO_COLOR=1 skillshare status
```

### CI / TERM

在 Windows 以外，只有 stdin 和 stdout 都是终端、未设置 `CI`，且 `TERM` 既不为空也不是 `dumb` 时，skillshare 才会向终端查询背景色。其他情况下，未设置 `SKILLSHARE_THEME` 时，使用 `dark` 配色。在 screen 或 tmux 中（`TERM` 以 `screen` 或 `tmux` 开头）不会查询，只读取 `COLORFGBG`。

---

## GitHub API

### GITHUB_TOKEN

平台令牌仅发送到使用 HTTPS 默认端口（或 443）的 `github.com`、`gitlab.com`、`bitbucket.org`、`dev.azure.com`、`*.visualstudio.com`、`gitea.com` 和 `cnb.cool`。自建 Gitea/CNB 即使名称包含平台名，也必须在 `gitea_hosts`/`cnb_hosts` 中配置准确主机名。自建 GitHub/GitLab 等主机应使用按主机配置的 Git credential helper，或仅为目标调用设置 `SKILLSHARE_GIT_TOKEN`。此通用回退可发送给**任何 HTTPS 来源**；类似平台的名称不会授权发送平台令牌。

GitHub 个人访问令牌（personal access token）。

**用途：**
- GitHub API 请求（`skillshare search`、`skillshare install`）
- **Git clone 认证** — 通过 HTTPS 安装私有仓库时会自动注入

**创建令牌：**
1. 前往 https://github.com/settings/tokens
2. 生成新令牌（classic）
3. 权限范围：私有仓库选 `repo`，公开仓库无需权限
4. 复制令牌

官方文档：[Managing your personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)

**用法：**
```bash
export GITHUB_TOKEN=ghp_your_token_here
skillshare install https://github.com/org/private-skills.git --track
```

**Windows：**
```powershell
# 当前会话
$env:GITHUB_TOKEN = "ghp_your_token"

# 永久设置
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

### GH_TOKEN

备选的 GitHub 令牌变量。被 [GitHub CLI（`gh`）](https://cli.github.com/) 使用，skillshare 也将其识别为回退方案。

**令牌解析顺序：** `GITHUB_TOKEN` → `GH_TOKEN` → `gh auth token`

如果你已经在使用 `gh` 并通过 `gh auth login` 完成认证，skillshare 会自动获取该令牌 — 无需额外设置环境变量。

```bash
export GH_TOKEN=ghp_your_token_here
skillshare search "react patterns"
```

---

## Git Authentication {#git-authentication}

这些变量用于启用私有仓库的 HTTPS 认证。设置后，skillshare 会在 `install` 与 `update` 时自动注入令牌 — 无需修改 URL。

详情与 CI/CD 示例参见 [Private Repositories](/docs/reference/commands/install#private-repositories)。


### GITLAB_TOKEN

GitLab 个人访问令牌或 CI job token。用于通过 HTTPS clone GitLab 托管的私有仓库。

**创建令牌：**
1. 前往 https://gitlab.com/-/user_settings/personal_access_tokens
2. 添加新令牌
3. 权限范围：`read_repository`（仅拉取）或 `read_repository` + `write_repository`（拉取与推送）
4. 复制令牌（前缀为 `glpat-`）

官方文档：[Token overview](https://docs.gitlab.com/security/tokens/)

:::warning Token types
只有 **Personal Access Token**（`glpat-`）和 **Project/Group Access Token** 可用于 git 操作。Feed Token（`glft-`）**不**具备 git 访问权限。
:::

```bash
export GITLAB_TOKEN=glpat-xxxxxxxxxxxxxxxxxxxx
skillshare install https://gitlab.com/org/skills.git --track
```

**Windows：**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxxxxxxxxxxxxxxxxxx"
```

### BITBUCKET_TOKEN

Bitbucket 仓库访问令牌或 app password。用于通过 HTTPS clone Bitbucket 托管的私有仓库。

**创建令牌（repository access token）：**
1. 前往 Repository → Settings → Access tokens
2. 创建具有 **Read** 权限（仅拉取）或 **Read + Write**（拉取与推送）的令牌
3. 复制令牌 — 会自动使用 `x-token-auth`（无需用户名）

**创建令牌（app password）：**
1. 前往 https://bitbucket.org/account/settings/app-passwords/
2. 创建具有 **Repositories: Read**（仅拉取）或 **Repositories: Read + Write**（拉取与推送）权限的 app password
3. 同时设置 `BITBUCKET_USERNAME`（或将用户名写入 URL，如 `https://<username>@bitbucket.org/...`）

官方文档：[Access tokens](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

**Windows：**
```powershell
$env:BITBUCKET_USERNAME = "your_bitbucket_username"
$env:BITBUCKET_TOKEN = "your_app_password"
```

### BITBUCKET_USERNAME

与 `BITBUCKET_TOKEN` 配合使用的 Bitbucket 用户名，当该令牌为 app password 时需要。

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### AZURE_DEVOPS_TOKEN

Azure DevOps 个人访问令牌（PAT）。用于通过 HTTPS clone Azure DevOps 托管的私有仓库。

**创建令牌：**
1. 前往 `https://dev.azure.com/{org}/_usersSettings/tokens`
2. 选择 **+ New Token**
3. 权限范围：**Code → Read**（仅拉取）或 **Code → Read & Write**（拉取与推送）
4. 复制令牌（84 字符字符串，带有 `AZDO` 签名）

官方文档：[Use Personal Access Tokens](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

```bash
export AZURE_DEVOPS_TOKEN=your_pat_here
skillshare install https://dev.azure.com/org/project/_git/repo --track
```

**Windows：**
```powershell
$env:AZURE_DEVOPS_TOKEN = "your_pat_here"
```

### GITEA_TOKEN

Gitea 访问令牌。用于通过 HTTPS clone `gitea.com` 及自建 Gitea 上的私有仓库，也用于在不做完整 clone 而只安装子目录时调用 Gitea Contents API。

**创建令牌：**
1. 在 Gitea 中前往 **Settings → Applications**
2. 生成新令牌
3. 权限：`repository: Read`（仅拉取）或 `repository: Read and Write`（拉取与推送）

```bash
export GITEA_TOKEN=your_token
skillshare install https://gitea.com/org/skills.git --track
```

**Windows：**
```powershell
$env:GITEA_TOKEN = "your_token"
```

自建 Gitea 即使名称包含 `gitea`，也必须在 [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) 中配置准确主机名才能发送 `GITEA_TOKEN`。平台认证仅支持 HTTPS 默认端口或 443。

### CNB_TOKEN

拥有仓库读取权限的 [CNB](https://cnb.cool) 访问令牌。用于通过 HTTPS clone `cnb.cool` 及自建 CNB 上的私有仓库。

```bash
export CNB_TOKEN=your_token
skillshare install https://cnb.cool/org/skills --track
```

**Windows：**
```powershell
$env:CNB_TOKEN = "your_token"
```

部署在其他域名上的私有实例需要配置 [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts)。

### SKILLSHARE_GIT_TOKEN

适用于任意 HTTPS git 主机的通用回退令牌。在没有设置特定平台令牌时使用。

```bash
export SKILLSHARE_GIT_TOKEN=your_token
skillshare install https://git.example.com/org/skills.git --track
```

**Windows：**
```powershell
$env:SKILLSHARE_GIT_TOKEN = "your_token"
```

**令牌优先级：** 特定平台令牌（`GITHUB_TOKEN`、`GITLAB_TOKEN`、`BITBUCKET_TOKEN`、`AZURE_DEVOPS_TOKEN`、`GITEA_TOKEN`、`CNB_TOKEN`）> `SKILLSHARE_GIT_TOKEN`。

---

## Plugin 和 hook {#plugins}

### SKILLSHARE_CODEX_CLI

[Plugin 命令](/docs/reference/commands/plugin)和 [`skillshare run`](/docs/reference/commands/run) 使用的 Codex CLI，只对这台机器有效。Skillshare 自己找不到 Codex 时再设置。它从环境变量读取，所以 macOS 和 Windows 共用同一份 `config.yaml` 时，不需要写一个在另一台机器上错误的路径。

没有设置时，Skillshare 先从 `PATH` 运行 `codex`，再依次尝试这些位置：

| 操作系统 | 位置 |
|---|---|
| macOS | `/opt/homebrew/bin/codex`、`/usr/local/bin/codex`，以及 Codex app 内置的 CLI（`/Applications` 或 `~/Applications` 里的 `ChatGPT.app` 或 `Codex.app`） |
| Windows | 官方 PowerShell 安装程序的 `%LOCALAPPDATA%\Programs\OpenAI\Codex\bin\codex.exe`，再来是 Codex app 安装的 CLI：`%LOCALAPPDATA%\OpenAI\Codex\bin\<version>\codex.exe`（取最新的一份） |

```bash
export SKILLSHARE_CODEX_CLI=/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin/codex
```

**Windows:**
```powershell
$env:SKILLSHARE_CODEX_CLI = "C:\Tools\codex.exe"
```

自己设置了 `cli` 的 [account target](/docs/reference/commands/plugin#accounts) 仍使用那个 `cli`。

### SKILLSHARE_OPENCODE_CLI

[Plugin 命令](/docs/reference/commands/plugin)、[hooks](/docs/reference/commands/hooks) 和 [`skillshare run`](/docs/reference/commands/run) 使用的 OpenCode CLI，只对这台机器有效。它们都会向它查询版本，以在 OpenCode v1 和 v2 之间选择。Skillshare 自己找不到 OpenCode 时再设置，例如使用 AppImage 的情况。它从环境变量读取，所以多台机器共用的 `config.yaml` 不需要写某台机器专用的路径。

没有设置时，Skillshare 先从 `PATH` 运行 `opencode`，再尝试 OpenCode Desktop 内置的 CLI，顺序是：先稳定版应用，再 Beta 和 Dev，最后是更早版本安装到的文件夹。

| 操作系统 | 位置 |
|---|---|
| macOS | `/Applications` 或 `~/Applications` 里的 `OpenCode.app`、`OpenCode Beta.app` 或 `OpenCode Dev.app`，位于 `Contents/Resources/opencode-cli`（更早版本：`Contents/MacOS/opencode-cli`） |
| Windows | `%LOCALAPPDATA%\Programs\ai.opencode.desktop\resources\opencode-cli.exe`，其他渠道在应用 ID 后加 `.beta` 或 `.dev`（更早版本：`%LOCALAPPDATA%\Programs\@opencodedesktop\resources\opencode-cli.exe`，或 `%LOCALAPPDATA%\OpenCode`、`OpenCode Beta`、`OpenCode Dev` 中的 `opencode-cli.exe`） |
| Linux | deb 或 rpm 包安装的 `/opt/OpenCode/resources/opencode-cli`，其他渠道是 `/opt/OpenCode Beta/…` 或 `/opt/OpenCode Dev/…`（更早版本：`/usr/bin/opencode-cli`） |

```bash
export SKILLSHARE_OPENCODE_CLI=/path/to/opencode-cli
```

**Windows:**
```powershell
$env:SKILLSHARE_OPENCODE_CLI = "C:\Tools\opencode.exe"
```

自己设置了 `cli` 的 account target，无论用于 [plugins](/docs/reference/commands/plugin#accounts) 还是 [hooks](/docs/reference/commands/hooks#accounts)，仍使用那个 `cli`。

---

## HTTPS 归档 {#archive-limits}

[从 HTTPS 归档 URL 安装 skill](/docs/reference/commands/install#https-zip-archives) 时的上限。每个变量都接受正整数；其他值会保留默认值，大于 `1099511627776`（1 TiB）的值按该值处理。默认值与 Vercel `skills` CLI 相同。

### SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES

归档下载的最大大小，单位为字节。默认 `10485760`（10 MiB）。

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES

解压后文件的最大总大小，单位为字节。默认 `26214400`（25 MiB）。

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES

归档可包含的最大条目数。默认 `1000`。

```bash
SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES=52428800 skillshare install https://host/large-pack.zip
```

---

## Git SSL / TLS {#git-ssl--tls}

这些标准 Git 环境变量会被传递给所有 git 操作。对于使用自签名证书或内部 CA 的自建 Git 服务器（GitLab、Gitea 等）非常有用。

### GIT_SSL_CAINFO

自定义 CA 证书包的路径。当你的自建 Git 服务器使用内部 CA 签发的证书时使用。

```bash
export GIT_SSL_CAINFO=/path/to/ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

### GIT_SSL_NO_VERIFY

完全禁用 SSL 证书验证。仅在无法配置 CA 证书时作为最后手段使用。

:::warning Security risk
禁用 SSL 验证会使连接容易受到中间人攻击。请优先使用带正确 CA 证书包的 `GIT_SSL_CAINFO`，或改用 SSH。
:::

```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**替代方案：使用 SSH 完全避开 SSL：**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

### GIT_SSH_COMMAND

Git 使用的 SSH 命令，与上面的变量一样原样传给 git，用于自定义密钥或代理。

```bash
GIT_SSH_COMMAND="ssh -i ~/.ssh/skills_key" skillshare install git@github.com:org/skills.git --track
```

未设置时，[`init --remote`](/docs/reference/commands/init) 的远程检查会运行 `ssh -o BatchMode=yes -o ConnectTimeout=8`，因此缺少密钥时几秒内就会失败，而不是等待输入密码短语。

---

## Testing

### SKILLSHARE_TEST_BINARY

覆盖集成测试所用的 CLI 二进制文件路径。

```bash
SKILLSHARE_TEST_BINARY=/path/to/skillshare go test ./tests/integration
```

**默认值：** 项目根目录下的 `bin/skillshare`

---

## Other Tools' Variables {#other-tools}

这些变量属于 skillshare 同步到的各个工具。请按各工具的文档设置；skillshare 会读取它们来查找该工具使用的文件。

| 变量 | 工具 | skillshare 的行为 |
|----------|------|----------------------|
| `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `OPENCODE_CONFIG_DIR`, `PI_CODING_AGENT_DIR`, `GROK_HOME`, `COPILOT_HOME` 及其他 Agent home | Claude Code、Codex、OpenCode、Pi、Oh My Pi、Grok、Copilot 等 | 在变量所指的 home 中写入该 Agent 的全局 MCP 和 hook 文件；[原生目标位置](/docs/reference/commands/mcp#native-destinations)列出了这些文件。对于 Claude Code、Codex、OpenCode、Pi 和 Oh My Pi，当变量值与已声明的 [account 的 `config_dir`](/docs/reference/targets/configuration#agent-config-dir) 一致时，普通 target 仍保持使用其默认 home。对于[此表](/docs/reference/targets/supported-targets#tool-folder-variables)中的工具，skills、agents 和指令文件也会跟随该变量 |
| `OPENCODE_CONFIG`, `OPENCODE_CONFIG_CONTENT` | OpenCode | 全局 [plugin](/docs/reference/commands/plugin) 同步会遵循绝对路径的 `OPENCODE_CONFIG`。设置了 `OPENCODE_CONFIG` 或 `OPENCODE_CONFIG_DIR` 时，项目 plugin 同步会拒绝执行；设置了 `OPENCODE_CONFIG_CONTENT` 时，任何 plugin 同步都会拒绝执行。设置了 `OPENCODE_CONFIG` 或 `OPENCODE_CONFIG_CONTENT` 时，[Hooks](/docs/reference/commands/hooks) 会拒绝管理 OpenCode 注册 |
| `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS`, `OPENCODE_DISABLE_CLAUDE_CODE`, `OPENCODE_DISABLE_EXTERNAL_SKILLS` | OpenCode | skillshare 不再把 OpenCode 此时会跳过的文件夹（如 `~/.claude/skills` 和 `.claude/skills`）算作 OpenCode 会读取的文件夹；[`doctor`](/docs/reference/commands/doctor) 会报告它们 |
| `PI_CODING_AGENT_SESSION_DIR` | Pi | [`analyze`](/docs/reference/commands/analyze#skill-usage) 也会统计这个绝对路径文件夹中 Pi 会话日志里的 skill 加载 |
| `PI_CONFIG_DIR`, `PI_CODING_AGENT_DIR` | Oh My Pi | 会阻止 OMP [plugin 管理](/docs/reference/commands/plugin)；命名 profile 会忽略 `PI_CODING_AGENT_DIR` |
| `OMP_PROFILE`, `PI_PROFILE` | Oh My Pi | 选择 OMP [plugin 管理](/docs/reference/commands/plugin) 使用的命名 profile 及其 plugin store（定义 `OMP_PROFILE` 时优先） |
| `PI_CONFIG_FILES` | Oh My Pi | 由于配置叠加层可能改变它，会把已启用的 OMP 扩展报告为未知 |
| `XDG_DATA_HOME` | Muse Code | Muse 把已安装的 plugin 保存在 `$XDG_DATA_HOME/muse` 下。Skillshare 会把它安装到那里的 [plugin](/docs/reference/commands/plugin) 绑定到该文件夹，因此变量改变后，在你改回之前会阻止它们。Muse 账号的 [`data_dir`](/docs/reference/targets/configuration#agent-config-dir) 只会为该账号设为 `XDG_DATA_HOME`；当该变量指向某个账号的 store 时，普通的 `muse` target 会被阻止 |
| 选择账号的变量 | Claude Code、Codex、OpenCode、Pi、Oh My Pi、Muse Code | [`skillshare run`](/docs/reference/commands/run#accounts) 为它启动的 Agent 设置该变量 |
| `HERDR_APP_HOME` | Herdr | [`herdr-app`](/docs/reference/commands/plugin) target 的 home，代替 `~/.config/herdr-app` |
| `OPENCODE_CONFIG_DIR`, `KILO_CONFIG_DIR`, `GOOSE_PATH_ROOT`, `CRUSH_SKILLS_DIR` | OpenCode、Kilo Code、Goose、Crush | 全局 skills、agents、指示文件以及 Goose 的 MCP `config.yaml` 放入该工具读取它们的位置；参见[各工具自己的文件夹变量](/docs/reference/targets/supported-targets#tool-folder-variables) |
| `CLAW_CONFIG_HOME` | Claw Code | 全局 skills 放入 `<CLAW_CONFIG_HOME>/skills`；参见[支持的 target](/docs/reference/targets/supported-targets) |
| `DSH_HOME` | DeepSeek Harness | 全局 skills 放入 `<DSH_HOME>/skills`，仪表盘也从这里读取[它的 MCP server](/docs/reference/commands/mcp#deepseek-harness)；参见[支持的 target](/docs/reference/targets/supported-targets) |
| `GLAB_CONFIG_DIR` | GitLab Duo | 全局 skills 放入 `<GLAB_CONFIG_DIR>/skills`；参见[支持的 target](/docs/reference/targets/supported-targets) |
| `GIT_CONFIG_GLOBAL` | Git | [Git hooks](/docs/reference/commands/hooks#git-hooks) 把 include 添加到该文件，而不是通常的全局 Git 配置 |

---

## Usage Examples

### Temporary override

```bash
# 单次命令
SKILLSHARE_CONFIG=/tmp/test-config.yaml skillshare status

# 多个命令
export SKILLSHARE_CONFIG=/tmp/test-config.yaml
skillshare status
skillshare list
unset SKILLSHARE_CONFIG
```

### Permanent setup (macOS/Linux)

添加到 `~/.bashrc` 或 `~/.zshrc`：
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
| `SKILLSHARE_AUTO_UPDATE_CHECK` | 自动检查发布版本 | `updates.auto_check`，否则为 `true` |
| `SKILLSHARE_CONFIG` | 配置文件路径 | `~/.config/skillshare/config.yaml` |
| `SKILLSHARE_UI_BASE_PATH` | 反向代理下 Web UI 的子路径 | 无 |
| `SKILLSHARE_UI_TRUSTED_ORIGINS` | Web UI 在 localhost 和 IP 之外响应的地址（逗号分隔） | 无 |
| `SKILLSHARE_UI_HOST` | `ui start` 和 `ui stop` 使用的地址 | `127.0.0.1` |
| `SKILLSHARE_UI_PORT` | `ui start` 和 `ui stop` 使用的端口 | `19420` |
| `SKILLSHARE_HEADLESS` | 设为 `1` 时，dashboard 不再打开文件管理器或编辑器 | 无 |
| `VISUAL`, `EDITOR` | dashboard 打开文件所用的编辑器 | `PATH` 中已知的编辑器，再到系统默认 |
| `SKILLSHARE_MCP_TOKEN` | `mcp serve --http` 的 bearer token | 无 |
| `SKILLSHARE_THEME` | CLI 和 TUI 配色（`light`、`dark`、`auto`） | `auto` |
| `NO_COLOR` | 关闭颜色 | 无 |
| `SKILLSHARE_GITLAB_HOSTS` | 自定义 GitLab 主机名（逗号分隔） | 无 |
| `SKILLSHARE_AZURE_HOSTS` | 自定义 Azure DevOps Server 主机名（逗号分隔） | 无 |
| `SKILLSHARE_GITEA_HOSTS` | 自定义 Gitea 主机名（逗号分隔） | 无 |
| `SKILLSHARE_CNB_HOSTS` | 自定义 CNB 主机名（逗号分隔） | 无 |
| `XDG_CONFIG_HOME` | 基础配置目录 | `~/.config`（Linux/macOS）、`%AppData%`（Windows） |
| `XDG_DATA_HOME` | 数据目录（backups、trash） | `~/.local/share` |
| `XDG_STATE_HOME` | 状态目录（日志、本机项目注册及锁） | `~/.local/state` |
| `XDG_CACHE_HOME` | 缓存目录（版本检查、UI） | `~/.cache` |
| `GITHUB_TOKEN` | GitHub API + git clone 认证 | 无 |
| `GH_TOKEN` | GitHub API（`GITHUB_TOKEN` 的回退） | 无 |
| `GITLAB_TOKEN` | GitLab git clone 认证 | 无 |
| `BITBUCKET_TOKEN` | Bitbucket git clone 认证 | 无 |
| `BITBUCKET_USERNAME` | 用于 app password 认证的 Bitbucket 用户名 | 无 |
| `AZURE_DEVOPS_TOKEN` | Azure DevOps git clone 认证 | 无 |
| `GITEA_TOKEN` | Gitea git clone + Contents API 认证 | 无 |
| `CNB_TOKEN` | CNB git clone + contents API 认证 | 无 |
| `SKILLSHARE_GIT_TOKEN` | 通用 git clone 认证（回退） | 无 |
| `SKILLSHARE_CODEX_CLI` | 这台机器上 plugin 命令和 `skillshare run` 使用的 Codex CLI | `PATH` 上的 `codex`，再找已知的安装位置 |
| `SKILLSHARE_OPENCODE_CLI` | 这台机器上 plugin 命令、hooks 和 `skillshare run` 使用的 OpenCode CLI | `PATH` 上的 `opencode`，再找 OpenCode Desktop |
| `SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES` | HTTPS 归档下载的最大大小，单位为字节 | `10485760`（10 MiB） |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES` | HTTPS 归档解压后的最大大小，单位为字节 | `26214400`（25 MiB） |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES` | HTTPS 归档的最大条目数 | `1000` |
| `GIT_SSL_CAINFO` | 自定义 CA 证书包路径 | 系统默认 |
| `GIT_SSL_NO_VERIFY` | 禁用 SSL 证书验证 | `false` |
| `GIT_SSH_COMMAND` | git 使用的 SSH 命令 | Git 的默认值；`init --remote` 检查使用 batch 模式 |
| `SKILLSHARE_TEST_BINARY` | 测试二进制文件路径 | `bin/skillshare` |

---

## Related

- [Configuration](/docs/reference/targets/configuration) — 配置文件参考
- [Windows Issues](/docs/troubleshooting/windows) — Windows 环境设置
