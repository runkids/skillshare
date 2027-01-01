---
sidebar_position: 2
---

# 環境變數

會改變 skillshare 行為的環境變數。屬於其他工具、由 skillshare 用來尋找這些工具檔案的變數，列在[其他工具的變數](#other-tools)中。

## 設定

### SKILLSHARE_AUTO_UPDATE_CHECK {#skillshare_auto_update_check}

覆蓋全域 config.yaml 的 `updates.auto_check`。設為 `false` 時，CLI、Web UI 和支援此設定的桌面 App 停止自動版本檢查，不顯示更新通知或版本徽章；仍可手動檢查與升級。環境變數優先於設定檔，不會回寫。未設定時採用設定檔，預設為 `true`。接受 `true/false`、`1/0`、`t/f` 及 Go 布林值大小寫變體；空值或無效值忽略。GUI App 必須在啟動時繼承此環境變數。

```bash
SKILLSHARE_AUTO_UPDATE_CHECK=false skillshare status
```

桌面支援需要包含 [skillshare-app#126](https://github.com/runkids/skillshare-app/pull/126) 的 App 版本；只升級 CLI 不會關閉舊版桌面 App 的自動檢查。

[updates](/docs/reference/commands/updates)

### SKILLSHARE_CONFIG

覆寫設定檔路徑。

```bash
SKILLSHARE_CONFIG=~/custom-config.yaml skillshare status
```

**預設值：** `~/.config/skillshare/config.yaml`

---

### XDG_CONFIG_HOME

依照 [XDG Base Directory Specification](https://specifications.freedesktop.org/basedir/latest/) 覆寫基礎設定目錄。

```bash
export XDG_CONFIG_HOME=~/my-config
# skillshare 將會使用 ~/my-config/skillshare/
```

**預設行為：**

| Platform | Default |
|----------|---------|
| Linux | `~/.config/skillshare/` |
| macOS | `~/.config/skillshare/` |
| Windows | `%AppData%\skillshare\` |

**優先順序：** `SKILLSHARE_CONFIG` > `XDG_CONFIG_HOME` > 平台預設值。

有些 targets（例如 OpenCode 與 Crush）也會把它們的 skills 放在它底下；參見 [`~/.config` 底下的 Targets](../targets/supported-targets.md#targets-under-config)。

:::note
如果你是在初次設定完成後才設定 `XDG_CONFIG_HOME`，請手動將現有的 `~/.config/skillshare/` 目錄搬移到新位置。
在 `config.yaml` 的 `sources:` 下，只修改指向舊目錄的路徑。執行 `skillshare sync -g` 更新全域連結。
:::

---

### XDG_DATA_HOME

覆寫資料目錄（backups、trash）。

```bash
export XDG_DATA_HOME=~/my-data
# skillshare 將會使用 ~/my-data/skillshare/backups/ 與 ~/my-data/skillshare/trash/
```

**預設值：** `~/.local/share/skillshare/`

---

### XDG_STATE_HOME

覆寫 state 目錄（操作記錄、本機專案註冊及其修改鎖定）。

```bash
export XDG_STATE_HOME=~/my-state
# skillshare 將會使用 ~/my-state/skillshare/logs/, ~/my-state/skillshare/projects/
```

**預設值：** `~/.local/state/skillshare/`

未設定時，Windows 上的專案註冊及鎖定預設存放在 `%LOCALAPPDATA%\skillshare\state`。請將此覆寫路徑保留在本機。參閱[本機與共用註冊](../commands/project.md#local-registrations)。

---

### XDG_CACHE_HOME

覆寫快取目錄（版本檢查快取、UI dist 快取）。

```bash
export XDG_CACHE_HOME=~/my-cache
# skillshare 將會使用 ~/my-cache/skillshare/
```

**預設值：** `~/.cache/skillshare/`

:::tip 自動遷移
從 v0.13.0 開始，skillshare 針對 backups、trash 與 logs 遵循 XDG Base Directory Specification。如果你是從舊版本升級，這些目錄會在第一次執行時自動從 `~/.config/skillshare/` 遷移到正確的 XDG 位置。
:::

---

### SKILLSHARE_GITLAB_HOSTS

以逗號分隔的自管 GitLab 主機名稱清單，這些主機會以支援巢狀 subgroup 的方式處理。適合用在沒有設定檔的 CI/CD 環境。

```bash
SKILLSHARE_GITLAB_HOSTS=git.company.com,code.internal.io skillshare install git.company.com/team/frontend/ui
```

當環境變數與設定檔中的 [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts) 同時設定時，兩者的值會被**合併**（並去除重複）。無效的項目（包含 scheme、路徑、port，或空白）會被靜默略過。

**預設值：** 無（只會使用設定檔中的值）

---

### SKILLSHARE_AZURE_HOSTS

以逗號分隔的自架 Azure DevOps Server 主機名稱清單。

```bash
SKILLSHARE_AZURE_HOSTS=azuredevops.mycompany.com,tfs.internal.io
```

當環境變數與設定檔中的 [`azure_hosts`](/docs/reference/targets/configuration#azure_hosts) 同時設定時，兩者的值會被**合併**（並去除重複）。環境變數中的無效項目會被靜默略過。

**預設值：** _（無）_

### SKILLSHARE_GITEA_HOSTS

以逗號分隔的自架 Gitea 主機名稱清單。名稱中含有 `gitea` 的主機不需要額外設定即可被偵測到。

```bash
SKILLSHARE_GITEA_HOSTS=git.company.com,code.internal.io
```

會與設定檔中的 [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) 合併。

**預設值：** _（無）_

### SKILLSHARE_CNB_HOSTS

以逗號分隔的自架 CNB 主機名稱清單。`cnb.cool` 不需要額外設定即可被偵測到。

```bash
SKILLSHARE_CNB_HOSTS=cnb.company.com
```

會與設定檔中的 [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts) 合併。

**預設值：** _（無）_

---

## Web UI

### SKILLSHARE_UI_BASE_PATH

設定在 reverse proxy 後方提供 web dashboard 服務時所使用的 URL 子路徑。

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare skillshare ui --host 0.0.0.0 --no-open
```

等同於 `--base-path /skillshare`。若兩者同時設定，以 flag 為準。

**預設值：** 無（dashboard 會在根路徑 `/` 提供服務）

參見 [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy)，取得 Nginx 與 Caddy 的範例。

### SKILLSHARE_UI_TRUSTED_ORIGINS

以逗號分隔的位址清單，除了 `localhost` 和 IP 位址外，web dashboard 也會在這些位址回應，例如 reverse proxy 的網域名稱。

```bash
SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

等同於 `--trusted-origin https://tools.example.com`。指定該 flag 時，這個變數會被忽略。

**預設值：** 無

參見 [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy)。

### SKILLSHARE_UI_HOST

`skillshare ui start` 綁定的位址，也是 `skillshare ui stop` 要停止的位址。

```bash
SKILLSHARE_UI_HOST=0.0.0.0 skillshare ui start --no-open
```

`--host` 優先。單獨執行 `skillshare ui` 不會讀取這個變數，請在那裡傳入 `--host`。設定了這個變數、`SKILLSHARE_UI_PORT` 或 `SKILLSHARE_UI_BASE_PATH` 其中之一時，`start` 與 `stop` 會使用這些變數，而不是上一次背景伺服器記錄的位址。

**預設值：**`127.0.0.1`

### SKILLSHARE_UI_PORT

`skillshare ui start` 監聽的連接埠，也是 `skillshare ui stop` 要停止的連接埠。

```bash
SKILLSHARE_UI_PORT=8080 skillshare ui start
```

`--port` 優先。單獨執行 `skillshare ui` 不會讀取這個變數，請在那裡傳入 `--port`。

**預設值：**`19420`

### SKILLSHARE_HEADLESS

在沒有人坐在伺服器螢幕前的環境（例如遠端主機或容器）中設為 `1`。此後，dashboard 上用來在伺服器所在機器開啟檔案管理員或編輯器的按鈕會回傳錯誤，而不是在那台機器上跳出視窗。其他值沒有效果。

```bash
SKILLSHARE_HEADLESS=1 skillshare ui --host 0.0.0.0 --no-open
```

**預設值：**無

### VISUAL / EDITOR

dashboard 用編輯器開啟檔案且尚未選定編輯器時，會依序嘗試 `$VISUAL`、`$EDITOR`。值可以帶參數，例如 `code --wait`。終端機編輯器（`vi`、`vim`、`nvim`、`nano`、`pico`、`micro`、`hx`、`helix`）會被略過，因為 dashboard 沒有終端機可以執行它們。

```bash
export VISUAL="code --wait"
```

**預設值：**沒有可用的值時，使用 `PATH` 上最先找到的 `code`、`cursor`、`zed`、`subl`、`windsurf`、`idea`，再不行則使用作業系統對該檔案的預設應用程式

---

## MCP 伺服器 {#mcp-server}

### SKILLSHARE_MCP_TOKEN

HTTP 用戶端必須送給 [`skillshare mcp serve --http`](/docs/reference/commands/mcp#serve-skills-over-mcp) 的 bearer token。當位址不是 loopback 位址時為必要。設定後，每個請求都必須帶有它。

```bash
SKILLSHARE_MCP_TOKEN=change-me skillshare mcp serve --http 0.0.0.0:8765 \
  --tls-cert cert.pem --tls-key key.pem
```

**預設值：**無

---

## 終端機色彩 {#terminal-colors}

### SKILLSHARE_THEME

CLI 與 TUI 輸出的配色：`light`、`dark` 或 `auto`。值為 `auto`、未知值或未設定時，skillshare 會向終端機查詢背景色，最多等待 300 毫秒。沒有回應時，若有設定 `COLORFGBG` 就從中讀取背景色，否則使用 `dark`。設為 `light` 或 `dark` 時不會查詢。[`doctor`](/docs/reference/commands/doctor) 會回報目前使用的主題。

```bash
export SKILLSHARE_THEME=light
```

**預設值：**`auto`

### NO_COLOR

任何非空的值都會關閉顏色，定義見 [no-color.org](https://no-color.org/)。它優先於 `SKILLSHARE_THEME`。

```bash
NO_COLOR=1 skillshare status
```

### CI / TERM

在 Windows 以外，只有 stdin 和 stdout 都是終端機、未設定 `CI`，且 `TERM` 既不為空也不是 `dumb` 時，skillshare 才會向終端機查詢背景色。其他情況下，未設定 `SKILLSHARE_THEME` 時，使用 `dark` 配色。在 screen 或 tmux 中（`TERM` 以 `screen` 或 `tmux` 開頭）不會查詢，只讀取 `COLORFGBG`。

---

## GitHub API

### GITHUB_TOKEN

平台權杖僅傳送至使用 HTTPS 預設連接埠（或 443）的 `github.com`、`gitlab.com`、`bitbucket.org`、`dev.azure.com`、`*.visualstudio.com`、`gitea.com` 和 `cnb.cool`。自架 Gitea/CNB 即使名稱包含平台名，也必須在 `gitea_hosts`/`cnb_hosts` 中設定完整相符的主機名稱。自架 GitHub/GitLab 等主機應使用依主機設定的 Git credential helper，或僅為目標呼叫設定 `SKILLSHARE_GIT_TOKEN`。此通用 fallback 可傳送給**任何 HTTPS 來源**；類似平台的名稱不會授權傳送平台權杖。

GitHub 個人存取權杖（personal access token）。

**用途：**
- GitHub API 請求（`skillshare search`、`skillshare install`）
- **Git clone 驗證** — 透過 HTTPS 安裝私有 repo 時會自動注入

**建立權杖：**
1. 前往 https://github.com/settings/tokens
2. 產生新的 token（classic）
3. 範圍：私有 repo 選 `repo`，公開 repo 不需要
4. 複製該 token

官方文件：[Managing your personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)

**用法：**
```bash
export GITHUB_TOKEN=ghp_your_token_here
skillshare install https://github.com/org/private-skills.git --track
```

**Windows：**
```powershell
# 目前的 session
$env:GITHUB_TOKEN = "ghp_your_token"

# 永久設定
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

### GH_TOKEN

另一個 GitHub token 變數。由 [GitHub CLI（`gh`）](https://cli.github.com/) 使用，skillshare 也會將它視為備援來源辨識。

**Token 解析順序：** `GITHUB_TOKEN` → `GH_TOKEN` → `gh auth token`

如果你已經在使用 `gh`，並透過 `gh auth login` 完成驗證，skillshare 會自動取得該 token — 不需要額外設定環境變數。

```bash
export GH_TOKEN=ghp_your_token_here
skillshare search "react patterns"
```

---

## Git 驗證 {#git-authentication}

這些變數可讓私有 repo 啟用 HTTPS 驗證。設定後，skillshare 會在 `install` 與 `update` 期間自動注入 token — 不需要修改 URL。

參見 [Private Repositories](/docs/reference/commands/install#private-repositories)，取得細節與 CI/CD 範例。


### GITLAB_TOKEN

GitLab 個人存取權杖或 CI job token。用於以 HTTPS 方式 clone GitLab 上的私有 repo。

**建立權杖：**
1. 前往 https://gitlab.com/-/user_settings/personal_access_tokens
2. 新增權杖
3. 範圍：`read_repository`（僅 pull）或 `read_repository` + `write_repository`（push 與 pull）
4. 複製該 token（前綴 `glpat-`）

官方文件：[Token overview](https://docs.gitlab.com/security/tokens/)

:::warning Token 類型
只有 **Personal Access Token**（`glpat-`）與 Project/Group Access Token 能用於 git 操作。Feed Token（`glft-`）**沒有** git 存取權限。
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

Bitbucket repository access token，或 app password。用於以 HTTPS 方式 clone Bitbucket 上的私有 repo。

**建立權杖（repository access token）：**
1. 前往 Repository → Settings → Access tokens
2. 建立權杖，權限選 Read（僅 pull）或 Read + Write（push 與 pull）
3. 複製該 token — 會自動使用 `x-token-auth`（不需要使用者名稱）

**建立權杖（app password）：**
1. 前往 https://bitbucket.org/account/settings/app-passwords/
2. 建立 app password，權限選 Repositories: Read（僅 pull）或 Repositories: Read + Write（push 與 pull）
3. 同時設定 `BITBUCKET_USERNAME`（或將它包含在 URL 中，例如 `https://<username>@bitbucket.org/...`）

官方文件：[Access tokens](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)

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

當 `BITBUCKET_TOKEN` 是 app password 時，搭配使用的 Bitbucket 使用者名稱。

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### AZURE_DEVOPS_TOKEN

Azure DevOps Personal Access Token（PAT）。用於以 HTTPS 方式 clone Azure DevOps 上的私有 repo。

**建立權杖：**
1. 前往 `https://dev.azure.com/{org}/_usersSettings/tokens`
2. 選擇「+ New Token」
3. 範圍：Code → Read（僅 pull）或 Code → Read & Write（push 與 pull）
4. 複製該 token（84 字元、帶有 `AZDO` 簽章的字串）

官方文件：[Use Personal Access Tokens](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

```bash
export AZURE_DEVOPS_TOKEN=your_pat_here
skillshare install https://dev.azure.com/org/project/_git/repo --track
```

**Windows：**
```powershell
$env:AZURE_DEVOPS_TOKEN = "your_pat_here"
```

### GITEA_TOKEN

Gitea 存取權杖。用於以 HTTPS 方式 clone `gitea.com` 與自架 Gitea 上的私有 repo，以及在安裝子目錄而不進行完整 clone 時使用 Gitea Contents API。

**建立權杖：**
1. 在 Gitea 中，前往 Settings → Applications
2. 產生新的 token
3. 權限：`repository: Read`（僅 pull）或 `repository: Read and Write`（push 與 pull）

```bash
export GITEA_TOKEN=your_token
skillshare install https://gitea.com/org/skills.git --track
```

**Windows：**
```powershell
$env:GITEA_TOKEN = "your_token"
```

自架 Gitea 即使名稱包含 `gitea`，也必須在 [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) 中設定完整相符的主機名稱才能傳送 `GITEA_TOKEN`。平台認證僅支援 HTTPS 預設連接埠或 443。

### CNB_TOKEN

對 repository 具有讀取權限的 [CNB](https://cnb.cool) 存取權杖。用於以 HTTPS 方式 clone `cnb.cool` 與自架 CNB 上的私有 repo。

```bash
export CNB_TOKEN=your_token
skillshare install https://cnb.cool/org/skills --track
```

**Windows：**
```powershell
$env:CNB_TOKEN = "your_token"
```

部署在其他網域的私有實例需要設定 [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts)。

### SKILLSHARE_GIT_TOKEN

適用於任何 HTTPS git 主機的通用備援 token。當沒有設定特定平台的 token 時使用。

```bash
export SKILLSHARE_GIT_TOKEN=your_token
skillshare install https://git.example.com/org/skills.git --track
```

**Windows：**
```powershell
$env:SKILLSHARE_GIT_TOKEN = "your_token"
```

**Token 優先順序：** 特定平台的 token（`GITHUB_TOKEN`、`GITLAB_TOKEN`、`BITBUCKET_TOKEN`、`AZURE_DEVOPS_TOKEN`、`GITEA_TOKEN`、`CNB_TOKEN`）> `SKILLSHARE_GIT_TOKEN`。

---

## Plugin 與 hook {#plugins}

### SKILLSHARE_CODEX_CLI

[Plugin 指令](/docs/reference/commands/plugin)和 [`skillshare run`](/docs/reference/commands/run) 使用的 Codex CLI，只對這台機器有效。Skillshare 自己找不到 Codex 時再設定。它從環境變數讀取，所以 macOS 和 Windows 共用同一份 `config.yaml` 時，不需要寫一個在另一台機器上錯誤的路徑。

沒有設定時，Skillshare 先從 `PATH` 執行 `codex`，再依序嘗試這些位置：

| 作業系統 | 位置 |
|---|---|
| macOS | `/opt/homebrew/bin/codex`、`/usr/local/bin/codex`，以及 Codex app 內附的 CLI（`/Applications` 或 `~/Applications` 裡的 `ChatGPT.app` 或 `Codex.app`） |
| Windows | 官方 PowerShell 安裝程式的 `%LOCALAPPDATA%\Programs\OpenAI\Codex\bin\codex.exe`，再來是 Codex app 安裝的 CLI：`%LOCALAPPDATA%\OpenAI\Codex\bin\<version>\codex.exe`（取最新的一份） |

```bash
export SKILLSHARE_CODEX_CLI=/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin/codex
```

**Windows:**
```powershell
$env:SKILLSHARE_CODEX_CLI = "C:\Tools\codex.exe"
```

自己設了 `cli` 的 [account target](/docs/reference/commands/plugin#accounts) 仍使用那個 `cli`。

### SKILLSHARE_OPENCODE_CLI

[Plugin 指令](/docs/reference/commands/plugin)、[hooks](/docs/reference/commands/hooks) 和 [`skillshare run`](/docs/reference/commands/run) 使用的 OpenCode CLI，只對這台機器有效。它們都會向它查詢版本，以在 OpenCode v1 和 v2 之間選擇。Skillshare 自己找不到 OpenCode 時再設定，例如使用 AppImage 的情況。它從環境變數讀取，所以多台機器共用的 `config.yaml` 不需要寫某台機器專用的路徑。

沒有設定時，Skillshare 先從 `PATH` 執行 `opencode`，再嘗試 OpenCode Desktop 內附的 CLI，順序是：先穩定版應用程式，再 Beta 和 Dev，最後是更早版本安裝到的資料夾。

| 作業系統 | 位置 |
|---|---|
| macOS | `/Applications` 或 `~/Applications` 裡的 `OpenCode.app`、`OpenCode Beta.app` 或 `OpenCode Dev.app`，位於 `Contents/Resources/opencode-cli`（更早版本：`Contents/MacOS/opencode-cli`） |
| Windows | `%LOCALAPPDATA%\Programs\ai.opencode.desktop\resources\opencode-cli.exe`，其他頻道在應用程式 ID 後加 `.beta` 或 `.dev`（更早版本：`%LOCALAPPDATA%\Programs\@opencodedesktop\resources\opencode-cli.exe`，或 `%LOCALAPPDATA%\OpenCode`、`OpenCode Beta`、`OpenCode Dev` 中的 `opencode-cli.exe`） |
| Linux | deb 或 rpm 套件安裝的 `/opt/OpenCode/resources/opencode-cli`，其他頻道是 `/opt/OpenCode Beta/…` 或 `/opt/OpenCode Dev/…`（更早版本：`/usr/bin/opencode-cli`） |

```bash
export SKILLSHARE_OPENCODE_CLI=/path/to/opencode-cli
```

**Windows:**
```powershell
$env:SKILLSHARE_OPENCODE_CLI = "C:\Tools\opencode.exe"
```

自己設了 `cli` 的 account target，無論用於 [plugins](/docs/reference/commands/plugin#accounts) 還是 [hooks](/docs/reference/commands/hooks#accounts)，仍使用那個 `cli`。

---

## HTTPS 封存檔 {#archive-limits}

[從 HTTPS 封存檔 URL 安裝的技能](/docs/reference/commands/install#https-zip-archives)的上限。每個變數都接受正整數；其他值會沿用預設值，大於 `1099511627776`（1 TiB）的值視為該值。預設值與 Vercel 的 `skills` CLI 相同。

### SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES

封存檔下載的最大大小，以位元組為單位。預設 `10485760`（10 MiB）。

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES

解壓縮後檔案的總大小上限，以位元組為單位。預設 `26214400`（25 MiB）。

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES

一個封存檔最多可包含的項目數。預設 `1000`。

```bash
SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES=52428800 skillshare install https://host/large-pack.zip
```

---

## Git SSL / TLS {#git-ssl--tls}

這些標準 Git 環境變數會被傳遞給所有 git 操作。對於使用自簽憑證或內部 CA 的自架 Git 伺服器（GitLab、Gitea 等）非常實用。

### GIT_SSL_CAINFO

自訂 CA 憑證組合檔的路徑。當你的自架 Git 伺服器使用由內部 CA 簽署的憑證時使用此變數。

```bash
export GIT_SSL_CAINFO=/path/to/ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

### GIT_SSL_NO_VERIFY

完全停用 SSL 憑證驗證。僅在無法設定 CA 憑證時作為最後手段使用。

:::warning 安全風險
停用 SSL 驗證會讓連線容易受到中間人攻擊（man-in-the-middle）。建議改用搭配正確 CA 憑證組合檔的 `GIT_SSL_CAINFO`，或改用 SSH。
:::

```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**替代方案：改用 SSH 以完全避開 SSL：**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

### GIT_SSH_COMMAND

Git 使用的 SSH 指令，與上面的變數一樣原樣傳給 git，用於自訂金鑰或 proxy。

```bash
GIT_SSH_COMMAND="ssh -i ~/.ssh/skills_key" skillshare install git@github.com:org/skills.git --track
```

未設定時，[`init --remote`](/docs/reference/commands/init) 的遠端檢查會執行 `ssh -o BatchMode=yes -o ConnectTimeout=8`，因此缺少金鑰時幾秒內就會失敗，而不是等待輸入密碼短語。

---

## 測試

### SKILLSHARE_TEST_BINARY

覆寫 integration tests 使用的 CLI 執行檔路徑。

```bash
SKILLSHARE_TEST_BINARY=/path/to/skillshare go test ./tests/integration
```

**預設值：** 專案根目錄下的 `bin/skillshare`

---

## 其他工具的變數 {#other-tools}

這些變數屬於 skillshare 同步的目標工具。請依各工具的文件設定；skillshare 會讀取它們來尋找該工具使用的檔案。

| 變數 | 工具 | skillshare 的行為 |
|----------|------|----------------------|
| `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `OPENCODE_CONFIG_DIR`, `PI_CODING_AGENT_DIR`, `GROK_HOME`, `COPILOT_HOME` 及其他 Agent home | Claude Code、Codex、OpenCode、Pi、Oh My Pi、Grok、Copilot 等 | 在變數所指的 home 中寫入該 Agent 的全域 MCP 與 hook 檔案；[原生目的地](/docs/reference/commands/mcp#native-destinations)列出了這些檔案。對於 Claude Code、Codex、OpenCode、Pi 和 Oh My Pi，當變數值與已宣告的 [account 的 `config_dir`](/docs/reference/targets/configuration#agent-config-dir) 相符時，一般 target 仍維持使用其預設 home。對於[這張表](/docs/reference/targets/supported-targets#tool-folder-variables)中的工具，skills、agents 與指示檔也會跟隨該變數 |
| `OPENCODE_CONFIG`, `OPENCODE_CONFIG_CONTENT` | OpenCode | 全域 [plugin](/docs/reference/commands/plugin) 同步會遵循絕對路徑的 `OPENCODE_CONFIG`。設定了 `OPENCODE_CONFIG` 或 `OPENCODE_CONFIG_DIR` 時，專案 plugin 同步會拒絕執行；設定了 `OPENCODE_CONFIG_CONTENT` 時，任何 plugin 同步都會拒絕執行。設定了 `OPENCODE_CONFIG` 或 `OPENCODE_CONFIG_CONTENT` 時，[Hooks](/docs/reference/commands/hooks) 會拒絕管理 OpenCode 註冊 |
| `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS`, `OPENCODE_DISABLE_CLAUDE_CODE`, `OPENCODE_DISABLE_EXTERNAL_SKILLS` | OpenCode | skillshare 不再把 OpenCode 此時會跳過的資料夾（如 `~/.claude/skills` 和 `.claude/skills`）算作 OpenCode 會讀取的資料夾；[`doctor`](/docs/reference/commands/doctor) 會回報它們 |
| `PI_CODING_AGENT_SESSION_DIR` | Pi | [`analyze`](/docs/reference/commands/analyze#skill-usage) 也會計算這個絕對路徑資料夾中 Pi session 記錄裡的 skill 載入 |
| `PI_CONFIG_DIR`, `PI_CODING_AGENT_DIR` | Oh My Pi | 會擋下 OMP [plugin 管理](/docs/reference/commands/plugin)；命名 profile 會忽略 `PI_CODING_AGENT_DIR` |
| `OMP_PROFILE`, `PI_PROFILE` | Oh My Pi | 選擇 OMP [plugin 管理](/docs/reference/commands/plugin) 使用的命名 profile 及其 plugin store（定義 `OMP_PROFILE` 時優先） |
| `PI_CONFIG_FILES` | Oh My Pi | 由於設定疊加層可能改變它，會把已啟用的 OMP 擴充功能回報為未知 |
| `XDG_DATA_HOME` | Muse Code | Muse 把已安裝的 plugin 存放在 `$XDG_DATA_HOME/muse` 底下。Skillshare 會把它安裝到那裡的 [plugin](/docs/reference/commands/plugin) 綁定到該資料夾，因此變數改變後，在你改回之前會阻止它們。Muse 帳號的 [`data_dir`](/docs/reference/targets/configuration#agent-config-dir) 只會為該帳號設為 `XDG_DATA_HOME`；當該變數指向某個帳號的 store 時，一般的 `muse` target 會被阻止 |
| 選擇帳號的變數 | Claude Code、Codex、OpenCode、Pi、Oh My Pi、Muse Code | [`skillshare run`](/docs/reference/commands/run#accounts) 為它啟動的 Agent 設定該變數 |
| `HERDR_APP_HOME` | Herdr | [`herdr-app`](/docs/reference/commands/plugin) target 的 home，取代 `~/.config/herdr-app` |
| `OPENCODE_CONFIG_DIR`, `KILO_CONFIG_DIR`, `GOOSE_PATH_ROOT`, `CRUSH_SKILLS_DIR` | OpenCode、Kilo Code、Goose、Crush | 全域 skills、agents、指令檔以及 Goose 的 MCP `config.yaml` 放入工具讀取它們的位置；參見[各工具自己的資料夾變數](/docs/reference/targets/supported-targets#tool-folder-variables) |
| `CLAW_CONFIG_HOME` | Claw Code | 全域 skills 放入 `<CLAW_CONFIG_HOME>/skills`；參見[支援的 target](/docs/reference/targets/supported-targets) |
| `DSH_HOME` | DeepSeek Harness | 全域 skills 放入 `<DSH_HOME>/skills`，dashboard 也從這裡讀取[它的 MCP servers](/docs/reference/commands/mcp#deepseek-harness)；參見[支援的 target](/docs/reference/targets/supported-targets) |
| `GLAB_CONFIG_DIR` | GitLab Duo | 全域 skills 放入 `<GLAB_CONFIG_DIR>/skills`；參見[支援的 target](/docs/reference/targets/supported-targets) |
| `GIT_CONFIG_GLOBAL` | Git | [Git hooks](/docs/reference/commands/hooks#git-hooks) 把 include 加到這個檔案，而不是平常的全域 Git 設定 |

---

## 使用範例

### 暫時覆寫

```bash
# 單一指令
SKILLSHARE_CONFIG=/tmp/test-config.yaml skillshare status

# 多個指令
export SKILLSHARE_CONFIG=/tmp/test-config.yaml
skillshare status
skillshare list
unset SKILLSHARE_CONFIG
```

### 永久設定（macOS/Linux）

加入 `~/.bashrc` 或 `~/.zshrc`：
```bash
export GITHUB_TOKEN="ghp_your_token_here"
```

### 永久設定（Windows）

```powershell
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

## 摘要

| Variable | Purpose | Default |
|----------|---------|---------|
| `SKILLSHARE_AUTO_UPDATE_CHECK` | 自動檢查發行版本 | `updates.auto_check`，否則為 `true` |
| `SKILLSHARE_CONFIG` | 設定檔路徑 | `~/.config/skillshare/config.yaml` |
| `SKILLSHARE_UI_BASE_PATH` | Reverse proxy 用的 Web UI 子路徑 | 無 |
| `SKILLSHARE_UI_TRUSTED_ORIGINS` | Web UI 在 localhost 和 IP 之外回應的位址（逗號分隔） | 無 |
| `SKILLSHARE_UI_HOST` | `ui start` 與 `ui stop` 使用的位址 | `127.0.0.1` |
| `SKILLSHARE_UI_PORT` | `ui start` 與 `ui stop` 使用的連接埠 | `19420` |
| `SKILLSHARE_HEADLESS` | 設為 `1` 時，dashboard 不再開啟檔案管理員或編輯器 | 無 |
| `VISUAL`, `EDITOR` | dashboard 開啟檔案所用的編輯器 | `PATH` 上已知的編輯器，再到系統預設 |
| `SKILLSHARE_MCP_TOKEN` | `mcp serve --http` 的 bearer token | 無 |
| `SKILLSHARE_THEME` | CLI 與 TUI 配色（`light`、`dark`、`auto`） | `auto` |
| `NO_COLOR` | 關閉顏色 | 無 |
| `SKILLSHARE_GITLAB_HOSTS` | 自訂 GitLab 主機名稱（逗號分隔） | 無 |
| `SKILLSHARE_AZURE_HOSTS` | 自訂 Azure DevOps Server 主機名稱（逗號分隔） | 無 |
| `SKILLSHARE_GITEA_HOSTS` | 自訂 Gitea 主機名稱（逗號分隔） | 無 |
| `SKILLSHARE_CNB_HOSTS` | 自訂 CNB 主機名稱（逗號分隔） | 無 |
| `XDG_CONFIG_HOME` | 基礎設定目錄 | `~/.config`（Linux/macOS）、`%AppData%`（Windows） |
| `XDG_DATA_HOME` | 資料目錄（backups、trash） | `~/.local/share` |
| `XDG_STATE_HOME` | State 目錄（記錄、本機專案註冊及鎖定） | `~/.local/state` |
| `XDG_CACHE_HOME` | 快取目錄（版本檢查、UI） | `~/.cache` |
| `GITHUB_TOKEN` | GitHub API + git clone 驗證 | 無 |
| `GH_TOKEN` | GitHub API（`GITHUB_TOKEN` 的備援） | 無 |
| `GITLAB_TOKEN` | GitLab git clone 驗證 | 無 |
| `BITBUCKET_TOKEN` | Bitbucket git clone 驗證 | 無 |
| `BITBUCKET_USERNAME` | app password 驗證用的 Bitbucket 使用者名稱 | 無 |
| `AZURE_DEVOPS_TOKEN` | Azure DevOps git clone 驗證 | 無 |
| `GITEA_TOKEN` | Gitea git clone + Contents API 驗證 | 無 |
| `CNB_TOKEN` | CNB git clone + contents API 驗證 | 無 |
| `SKILLSHARE_GIT_TOKEN` | 通用 git clone 驗證（備援） | 無 |
| `SKILLSHARE_CODEX_CLI` | 這台機器上 plugin 指令和 `skillshare run` 使用的 Codex CLI | `PATH` 上的 `codex`，再找已知的安裝位置 |
| `SKILLSHARE_OPENCODE_CLI` | 這台機器上 plugin 指令、hooks 和 `skillshare run` 使用的 OpenCode CLI | `PATH` 上的 `opencode`，再找 OpenCode Desktop |
| `SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES` | HTTPS 封存檔下載的最大大小（位元組） | `10485760`（10 MiB） |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES` | HTTPS 封存檔解壓縮後的大小上限（位元組） | `26214400`（25 MiB） |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES` | HTTPS 封存檔最多可包含的項目數 | `1000` |
| `GIT_SSL_CAINFO` | 自訂 CA 憑證組合檔路徑 | 系統預設值 |
| `GIT_SSL_NO_VERIFY` | 停用 SSL 憑證驗證 | `false` |
| `GIT_SSH_COMMAND` | git 使用的 SSH 指令 | Git 的預設值；`init --remote` 檢查使用 batch 模式 |
| `SKILLSHARE_TEST_BINARY` | 測試執行檔路徑 | `bin/skillshare` |

---

## 相關文件

- [Configuration](/docs/reference/targets/configuration) — 設定檔參考
- [Windows Issues](/docs/troubleshooting/windows) — Windows 環境設定
