---
sidebar_position: 4
---

# 設定

skillshare 的設定檔參考文件。

## 總覽

```text
~/.config/skillshare/
├── config.yaml          ← 設定檔
├── skills/              ← Source 目錄（你的 Skill）
│   ├── .metadata.json   ← Skill 中繼資料（自動管理）
│   ├── my-skill/
│   ├── another/
│   └── _team-repo/      ← Tracked 儲存庫
├── extras/              ← Extras Source 根目錄
│   └── rules/           ← 額外資源（例如規則）

~/.local/share/skillshare/
└── backups/             ← 自動備份
    └── 2026-01-20.../
```

---

## IDE 支援（JSON Schema） {#ide-support}

設定檔包含 YAML Language Server 指示詞，可在支援的編輯器中啟用**自動完成**、**驗證**與**懸停說明文件**。

由 `skillshare init` 建立的新設定檔會自動包含這個功能：

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json
source: ~/.config/skillshare/skills
targets:
  claude:
    path: ~/.claude/skills
```

### 新增到既有設定檔

如果你的設定檔是在這個功能推出之前建立的，把這個註解加到**第一行**：

**Global 設定**（`~/.config/skillshare/config.yaml`）：
```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json
```

**Project 設定**（`.skillshare/config.yaml`）：
```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/project-config.schema.json
```

或者直接重新執行 `skillshare init --force`（Global）或 `skillshare init -p --force`（Project），重新產生帶有 schema 註解的設定檔。

### 支援的編輯器

| 編輯器 | 需要的擴充套件 |
|--------|-------------------|
| VS Code | Red Hat 出品的 [YAML](https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml) |
| JetBrains IDE | 內建 YAML 支援 |
| Neovim | 透過 LSP 使用 [yaml-language-server](https://github.com/redhat-developer/yaml-language-server) |

---

## 設定檔

**位置：** `~/.config/skillshare/config.yaml`

### 完整範例

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json

# 跟進 skills source 第一層的目錄連結（需自行啟用）
# follow_source_links: true

# 新 Target 的預設 Sync 模式
mode: merge

# 預設 Target 命名方式（flat、standard 或 prefixed）
# target_naming: flat

# Targets（AI CLI Skill 目錄）
targets:
  claude:
    path: ~/.claude/skills
    # mode: merge（繼承自預設值）

  codex:
    path: ~/.codex/skills
    mode: symlink  # 覆寫預設模式
    include: [codex-*] # 僅適用於 merge/copy 模式

  cursor:
    path: ~/.cursor/skills
    mode: copy  # Cursor 使用真實檔案
    exclude: [experimental-*] # 僅適用於 merge/copy 模式

  # 自訂 Target
  myapp:
    path: ~/apps/myapp/skills

# 遠端 Skill — 由 install/uninstall 自動管理
skills:
  - name: pdf
    source: anthropics/skills/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true

# 儲存時把 $HOME 摺疊回 ~（適合 dotfiles）
# preserve_tilde_on_save: true

# commit/push/pull 使用的目錄（預設 skills，還有 agents、extras、root）
# git_root: skills

sources:
  skills: ~/.config/skillshare/skills
  agents: ~/my-agents
  extras: ~/my-extras

# 要同步的非 Skill 資源
extras:
  - name: rules
    source: ~/company-shared/rules   # 選用的個別 Extra 覆寫
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
        mode: copy

# Sync 時要忽略的檔案
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
  - "**/*.log"
```

---

## 欄位

### `source`

你的 Skill 目錄路徑（單一真實來源）。

```yaml
source: ~/.config/skillshare/skills
```

**預設值：** `~/.config/skillshare/skills`

### `follow_source_links` {#follow_source_links}

自行啟用後，可透過直接放在 skills source 底下的 symlink（Unix）或 junction（Windows）來探索 Skill。

| 欄位 | 型別 | 預設值 | 範圍 |
|-------|------|---------|-------|
| `follow_source_links` | boolean | `false` | Global 與 Project 設定 |

```yaml title="~/.config/skillshare/config.yaml"
follow_source_links: true
```

預設為 `false` 時，discovery 會忽略第一層的連結，`skillshare doctor` 會把它們回報為未跟進。設為 `true` 時，第一層指向目錄的連結會以連結名稱視為該目錄。樹狀結構更深處的連結在 discovery 時不會被跟進。這個設定與把 source 根目錄本身做成連結是兩回事，後者原本就支援，不需另外啟用。

舉例來說，用 [`skillshare link`](../commands/link.md) 把既有的 checkout 連結進 source：

```bash
skillshare link ~/code/dev-skills --enable
skillshare sync
```

這會建立 `~/.config/skillshare/skills/_dev-skills`，加上 `--enable` 還會設定 `follow_source_links: true`。此指令會拒絕下方安全防護會略過的目標；[`skillshare unlink _dev-skills`](../commands/unlink.md) 可再把連結移除。

:::note 手動建立的連結
自己建立的連結（`ln -s ~/code/dev-skills ~/.config/skillshare/skills/_dev-skills`）也會以同樣方式跟進；此時安全防護只會在建立之後由 `skillshare doctor` 回報。
:::

如果 `~/code/dev-skills` 內含 `.git` 項目，`_dev-skills` 就會成為一個 tracked-repo 群組，其子目錄會被探索為 Skill。Sync 會像其他 Skill 一樣連結或複製它們。在 symlink 模式下，在真實 checkout 中編輯檔案會立即反映在 Target 上；copy 模式則需要再 sync 一次。

使用 `.git` 檔案的 Git worktree 與 submodule 也是 checkout：`update --all` 會略過它們，dashboard 會拒絕更新它們。

:::warning Update 會改動真實的 checkout
`skillshare update _dev-skills` 會準備並稽核隔離的候選副本，再將核准的 revision 發布至 `~/code/dev-skills`。拒絕時實際 checkout 保持不變。`skillshare update _dev-skills --force` 只會在發布候選副本時丟棄其未提交的變更。`skillshare update --all`（即使加上 `--force`）會略過已跟進的連結並顯示警告；請以名稱逐一更新。`skillshare install <url> --track --update` 仍會拒絕有未提交變更的連結 checkout；請先 commit 或 stash。dashboard 永遠不會更新連結指向的 Git checkout，包含強制重試；這些 checkout 由你管理。
:::

#### 安全防護 {#safety-guards}

- 指向 source 根目錄或其任一上層目錄的連結會被略過。
- 與 sync target 重疊的連結會被略過。這是依連結文字判斷的，所以即使 target 目錄尚不存在也適用。
- 連結目標不存在或無法讀取時，會略過並顯示警告。走訪目標或其子目錄時讀取失敗，也會將該連結標記為 unavailable，即使已經找到部分 Skill。該次執行**不會進行 prune、不會刪除孤立複本，也不會刪除中繼資料**。與連結裡的 skill 同名的 skill 在這次執行中看起來沒有撞名，所以會改用自己的名稱，等連結恢復後再改回完整路徑名稱；copy 模式下每次都會重新複製。未掛載的外接硬碟是安全的：重新掛載後再執行一次 sync 即可。`skillshare doctor` 會把該 source 連結背後的懸空 target 連結列為「等待它」，而非列為需要 prune 的壞連結。 這個分類依據連結儲存的目標路徑，因此也適用於 `target_naming: standard`。
- 指向檔案的連結（例如共用的 `.skillignore`）不是目錄連結。它仍是一般項目，絕不影響 prune。

#### Discovery 如何判斷 {#how-discovery-decides}

每個會讀取 source 的指令（`list`、`sync`、`update`、`status`、dashboard）都透過同一個共用的 walker 來走訪。對每個第一層項目，它的判斷流程如下：

```mermaid
flowchart TD
    A[skills source 底下的第一層項目] --> B{是 symlink 或 junction？}
    B -- 否 --> C[一般目錄或檔案]
    B -- 是 --> D{follow_source_links 已啟用？}
    D -- 否 --> E[忽略；doctor 回報為未跟進]
    D -- 是 --> H{連結指向 source 根目錄或其上層？}
    H -- 是 --> I[略過並警告：循環]
    H -- 否 --> J{連結指向 sync target 內部或包含它？}
    J -- 是 --> K[略過並警告：與 target 重疊]
    J -- 否 --> F{目標存在？}
    F -- 否 --> G[略過並警告；該次執行不刪除任何東西]
    F -- 是 --> N{目標是目錄？}
    N -- 否 --> O[一般項目，例如指向共用檔案的連結]
    N -- 是 --> R{目標可讀取？}
    R -- 否 --> G
    R -- 是 --> L[以連結名稱視為目錄，僅限一層]
    L --> M[Skill 保有邏輯路徑，例如 source/_dev-skills/foo]
```

#### 外接硬碟上的 Skills {#skills-on-an-external-drive}

把 checkout 放在外接硬碟上，再把它連結進 source：

```bash
skillshare link /Volumes/Work/dev-skills --enable
skillshare sync
```

硬碟掛載時，`_dev-skills` 的行為與其他 tracked-repo 群組無異。未掛載時：

- `list`、`sync`、`status`、`update --all`、`audit` 與 dashboard 會略過該連結，並印出一則點名它的警告。`sync --json` 會把它列在 `warnings` 下；`audit --format json` 會把它列在 `warnings` 下並設定 `incomplete: true`，讓自動化流程能分辨部分執行與完整執行。
- 該次執行**不會刪除任何東西**：來自硬碟的 target 連結與複本會留在原處，孤立複本不會被清理，其 Skill 的安裝中繼資料也會保留，因為連結無法使用代表清單不完整，而不是 Skill 已被移除。
- 在 symlink 模式下，target 連結指向尚未掛載的路徑，所以在硬碟接回來之前，AI 工具無法讀取那些 Skill。在 copy 模式下，複本仍可正常使用。
- `skillshare doctor` 會把那些 target 連結顯示為「等待 source 連結」，以警告呈現，且不會建議 prune 它們。
- 不需要重新註冊任何東西：掛載硬碟後再執行一次 `skillshare sync` 即可。

掛載路徑在不同工作階段之間必須保持一致。macOS 上是 `/Volumes/<name>`，所以請固定磁碟區名稱。Windows 上，若磁碟機代號每次插拔都不同，junction 就會指向錯誤的位置；請在「磁碟管理」中指派固定的代號，或改用掛載資料夾路徑。

#### 空的 source 資料夾 {#empty-source-folders}

硬碟也可以掛載在 source 資料夾本身，或其中的某個資料夾上，例如 `skills/nas/`。沒有掛載時，該資料夾仍然存在，但是空的。`sync` 無法分辨這種情況和你手動刪除了 Skill、agent 或 extras 檔案，所以會保留指向空 source 資料夾的 target 連結與複本，並印出一則帶有該資料夾名稱的警告：

```text
! claude: kept 2 skills from /Users/me/skills/nas, which is empty: if its drive is not connected, connect it and sync again; if you deleted the skills on purpose, delete that folder too, or sync with --force
```

- 其他內容照常同步，其他孤立項目仍會被 prune。對於 Skill 和 agent，`diff` 和 dashboard 的 Sync 頁面也會列出該資料夾。`doctor` 會把這些連結列為警告（不包括複本；extras 只包括直接位於 target 資料夾裡的連結）。
- 原本在 source 內某個空資料夾裡的 Skill，其安裝中繼資料和專案的 `skills:` 項目也會保留。
- `skillshare uninstall`、`skillshare move` 和 `skillshare update --prune` 會移除因此清空的資料夾，所以下一次 `sync` 會照常 prune。連結的資料夾或真正的掛載點清空後無法移除，這時請依 `uninstall` 輸出的提示使用 `sync --force`。`skillshare uninstall agents`，以及刪除或移動 memory 筆記，也會移除因此清空的資料夾。刪除最後一則 memory 筆記後，請執行 `sync extras --force`。如果你手動刪除了某個資料夾裡的最後一個檔案，請把那個資料夾也刪除。
- `sync --force` 只處理 Skill。agents 請用 `sync agents --force`，extras 請用 `sync extras --force`，全部一起處理則用 `sync --all --force`。它們也都會取代在 target 中修改過的檔案，以及在 target 中新增、與 source 中項目同名的檔案。
- symlink 模式連結整個 source 資料夾，因此只要 source 第一層有任何空資料夾，`target remove` 就會拒絕執行。請刪除不再使用的資料夾，或加上 `--force`，它會把其餘 Skill 複製回去。
- 只要資料夾裡有任何檔案，即使是隱藏檔，就不算空的。
- 無法讀取的資料夾（例如因為權限）同樣會保留它的 target 連結、複本和安裝中繼資料。對於 Skill 和以複本同步的 agent，警告中會顯示 `which cannot be read`。因為無法得知資料夾裡有什麼，加上 `--force` 也不會移除它們。請讓該資料夾可以讀取後再同步一次；如果不再使用，請刪除該資料夾。
- `copy` 模式的 extra 本來就不會被 prune，所以沒有變化。因為無法使用檔案連結而改為複製的 flatten extra，只有在整個 source 資料夾是空的時才會保留檔案。

#### 透過連結寫入 {#writes-through-the-link}

對連結背後 Skill 的寫入都會落在真實的 checkout：在 dashboard 編輯內容、`skillshare install --into _dev-skills`，以及替換連結目錄內的一般 Skill，都會改動 `~/code/dev-skills`。`skillshare uninstall _dev-skills/<child>` 會把該子目錄從真實 checkout 移到垃圾桶。`skillshare unlink _dev-skills` 只移除連結項目本身，絕不會動到真實 checkout；垃圾桶會列出該連結，`restore` 會重新建立它。`skillshare trash restore _dev-skills/<child>` 會依同樣的原則把子目錄放回真實 checkout；若 checkout 底下有通往其他地方的巢狀連結，還原會失敗並保留垃圾桶項目。會逃出 checkout 的路徑（`..`，或通往外部的巢狀連結）仍會被拒絕。

連結資料夾的根目錄包含 `SKILL.md` 時也適用；`uninstall` 會拒絕移除該根層 skill。請使用 dashboard 的 **Unlink** 或 `skillshare unlink _dev-skills`，只移除連結而不改動目標資料夾。

dashboard 的 **Remove the targets limit** 寫入 frontmatter 時，也遵守這個寫入邊界：巢狀的 `SKILL.md` 連結會被拒絕，不會修改連結目標，其他 Skill 仍會照常更新。

替換被跟隨連結內的 Skill 時，會保留舊 Skill 直到替換成功；複製失敗會還原舊內容。傳入內容中的連結會複製為實際檔案或目錄，目標不存在的連結會跳過。

跨檔案系統將 Skill 移入 trash 時，內部檔案與目錄連結會保留為連結，並保持原始目標文字；不會複製或刪除連結目標。在 Windows 上，junction 會維持為 junction，因此不需要 Developer Mode。

`update` 與 `check` 的 `--group` 接受連結名稱（`skillshare update --group _dev-skills`）。位於連結底下的巢狀群組（例如 `_dev-skills/sub`）不被 `--group` 接受；請改為指定其 Skill 名稱。`skillshare uninstall --group _dev-skills` 會被拒絕，因為它會清空真實 checkout：要移除連結請用 `skillshare unlink _dev-skills`，或指定要丟進垃圾桶的 Skill 名稱。

在 Unix 上，對 source repo 執行 commit 時，暫存的是連結項目本身，也就是它的目標文字（通常是本機專屬的絕對路徑），而不是 checkout 的檔案。請把 `/_dev-skills` 加進 skills 目錄的 `.gitignore`。`skillshare commit`、`push` 與 `init` 在連結即將被暫存時會印出警告。

#### Windows

目錄 junction 是預期的機制。`skillshare link D:\code\dev-skills` 會建立 junction，不需要開發人員模式或系統管理員權限；只有無法建立 junction 時才改用目錄 symlink。若要手動建立 junction：

```powershell
cmd /c mklink /J "%APPDATA%\skillshare\skills\_dev-skills" "D:\code\dev-skills"
```

磁碟機代號必須保持穩定。已在 Windows 11 ARM64 上以 `ai_docs/tests/windows_follow_source_links_runbook.md` 驗證。

### `mode`

所有 Target 的預設 Sync 模式。

```yaml
mode: merge
```

| 值 | 行為 |
|-------|----------|
| `merge` | 每個 Skill 各自 symlink。本地 Skill 會被保留。**（預設）** |
| `copy` | 每個 Skill 複製為真實檔案。適用於無法遵循 symlink 的 AI CLI。 |
| `symlink` | 整個 Target 目錄是一個 symlink。 |

### `target_naming`

merge/copy 同步的預設 Target 命名策略。

```yaml
target_naming: flat
```

| 值 | 行為 |
|-------|----------|
| `flat` | 巢狀 Skill 用 `__` 分隔攤平（例如 `frontend__dev`）。**（預設）** |
| `standard` | 直接使用 SKILL.md 的 `name` 欄位（例如 `dev`）。遵循 [Agent Skills 規範](https://agentskills.io/specification)。 |
| `prefixed` | 僅限 copy mode。與 `standard` 類似，但 `name:` 不必與資料夾名稱相同，且 tracked repo 內的 Skill 會命名為 `<repo>-<name>`，複本的資料夾名稱與 `name:` 都是如此（例如 `_mattpocock-skills` 中的 `prototype` → `mattpocock-skills-prototype`）。其他 Skill 維持原名。見 [Target Naming](/docs/understand/sync-modes#target-naming)。 |

在 merge 或 symlink mode 下解析為 `prefixed` 的 target 會驗證失敗，並被 sync 略過，因為連結指向 source，而 source 中的 `name:` 不能被修改。

無論哪種命名方式，`include` / `exclude` 都一律比對扁平化的名稱（`frontend__dev`），所以在 `standard` 下 filter 用的名稱與 `sync` 建立的資料夾名稱不同——見 [include / exclude](#include--exclude-target-filters)。

### `targets`

要同步的 AI CLI Skill 目錄。

```yaml
targets:
  <name>:
    path: <path>
    mode: <mode>  # 選用，覆寫預設值
    include: [<glob>, ...]  # 選用，僅適用於 merge/copy 模式
    exclude: [<glob>, ...]  # 選用，僅適用於 merge/copy 模式
```

**範例：**
```yaml
targets:
  claude:
    path: ~/.claude/skills

  codex:
    path: ~/.codex/skills
    mode: symlink

  custom:
    path: ~/my-app/skills
```

#### 某個 Agent 的另一個帳號 {#agent-config-dir}

Target 可以是某個內建 Agent 的第二個 config 目錄：以 `CLAUDE_CONFIG_DIR` 啟動的 Claude Code、以 `CODEX_HOME` 啟動的 Codex、以 `OPENCODE_CONFIG_DIR` 啟動的 OpenCode，或以 `PI_CODING_AGENT_DIR` 啟動的 Pi。指定 Agent 與該目錄即可；Skill 與 agents 的路徑會跟著它決定。

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work   # Skill 會放到 ~/.claude-work/skills，agents 放到 ~/.claude-work/agents
  codex-work:
    agent: codex
    config_dir: ~/.codex-work    # Skill 會放到 ~/.codex-work/skills
```

Codex 也會讀取共用的 `~/.agents/skills`，但一個帳號只擁有自己的目錄，因此它的 Skill 會放到 `<config_dir>/skills`。Pi 與 OMP 的運作方式相同。Claude、OpenCode 和 Muse 另外有 agents 目錄。

| 欄位 | 說明 |
|-------|-------------|
| `agent` | 內建的 Agent：`claude`（`CLAUDE_CONFIG_DIR`）、`codex`（`CODEX_HOME`）、`opencode`（`OPENCODE_CONFIG_DIR`）、`pi` 或 `omp`（兩者都使用 `PI_CODING_AGENT_DIR`）、`muse`（Muse 讀取為 `$XDG_CONFIG_HOME/muse` 的目錄，因此是名為 `muse` 的資料夾，例如 `~/.muse-work/muse`） |
| `config_dir` | 該帳號的 config 目錄。必須是絕對路徑或以 `~` 開頭，不能是該 Agent 的預設目錄，且只能由一個 Target 使用 |
| `cli` | 選填。用相容的 CLI 取代 Agent 本身來執行這個帳號的 [plugin 指令](/docs/reference/commands/plugin#accounts)，例如 Pi 用 `omo`。填 `PATH` 上的名稱，或絕對路徑（可以用 `~` 開頭）。只能是一個執行檔、不帶參數；shell alias 不會生效 |
| `data_dir` | 僅限 Muse 帳號，選填。該帳號的 Muse 讀取為 `$XDG_DATA_HOME/muse` 的資料夾，也是它安裝 [plugin](/docs/reference/commands/plugin#accounts) 的位置：名為 `muse` 的資料夾，例如 `~/.local/share/muse-work/muse`，而不是 `~/.local/share/muse`，且只能由一個 target 使用。沒有它，該帳號就沒有 plugin |

沿用 Agent 指令的相容 CLI 可以執行這個帳號的 plugin。例如 omo 是以 Pi 為基礎：

```yaml
targets:
  omo:
    agent: pi
    config_dir: ~/.omo/agent
    cli: omo
```

`cli` 只改變由哪個程式安裝與移除 plugin。Skills、agents 與 MCP servers 仍照舊寫入 `config_dir`。

`mode`、`include`、`exclude` 與其他 Target 設定的運作方式與任何 Target 相同。你自己寫的 `skills.path` 或 `agents.path` 會優先於推導出來的路徑。Target 名稱也可以當作 [MCP target](/docs/reference/commands/mcp#accounts) 使用。對於支援這些資源的 Agent，它也可以是 [plugin target](/docs/reference/commands/plugin#accounts) 或 [hooks target](/docs/reference/commands/hooks#accounts)。OMP 帳號支援 skills、instructions、files、MCP 與原生程式碼 hooks，並且當 `config_dir` 是命名 profile 的 agent 目錄 `~/.omp/profiles/<name>/agent` 時也是 plugin target。它們的 Extensions 分頁會列出原生 module，並只在原生版本、檔案身分與設定 scope 都經過驗證時，才提供[選取編輯](/docs/reference/commands/plugin#omp)；它不是 runtime 狀態監控工具。

#### 指示檔案 {#target-instructions}

skillshare 知道許多內建 Target 的指示檔案（`CLAUDE.md`、`AGENTS.md`、`GEMINI.md`……）。
對於其他工具，`instructions` 會告訴 skillshare 該工具讀哪個檔案，讓 dashboard 能顯示並編輯它，
也能接上[共用 AGENTS.md](../../how-to/daily-tasks/sharing-instructions.md)。在這裡設定的值會取代內建的檔案。

```yaml
targets:
  myagent:
    path: ~/.myagent/skills
    instructions:
      path: ~/.myagent/AGENTS.md
      import: true        # 這個工具會展開 @path 行
```

| 欄位 | 說明 |
|-------|-------------|
| `instructions.path` | 該工具讀取的檔案。在 global config 中，須為絕對路徑或以 `~/` 開頭。在 project config 中，須為相對於專案根目錄的路徑，例如 `.myagent/AGENTS.md`。必須指向檔案，而不是目錄 |
| `instructions.import` | 工具會展開 `@path` 行時設為 `true`。這樣它就能同時使用多份共用檔案，每份各加一行 import。預設為 `false`：工具只使用一份共用檔案，以連結取代它自己的檔案 |

Dashboard 會在新增 Target 時從 **自訂目標** 對話框寫入這個欄位，之後也可以在 Target 的檔案分頁修改。當 Target 正在使用共用檔案時，
它會拒絕變更或移除此欄位。移除它不會刪除該檔案。

#### 其他檔案 {#target-files}

除了指示檔案，工具也可能讀取其他一般檔案，例如 Pi 的 `APPEND_SYSTEM.md`。Dashboard 會在 Target 頁面上把每個檔案顯示成一個分頁。
skillshare 會為 `pi` 與 `omp` 加上 `APPEND_SYSTEM.md`；`files` 列出的是你自己加入的檔案。

```yaml
targets:
  pi:
    files:
      - SYSTEM.md
      - prompts/review.md
```

每個項目都是相對於工具資料夾的路徑：在 global config 中，pi 是 `~/.pi/agent`（或 `PI_CODING_AGENT_DIR` 指向的資料夾）；在專案中是 `.pi`。項目可以指向子資料夾，
但不能離開該資料夾：絕對路徑、`..`，以及連結到資料夾外的資料夾都會被拒絕。這個資料夾是工具自己的設定資料夾，
例如 codex 的 `~/.codex`，或某個帳號的 [`config_dir`](#agent-config-dir)；skillshare 不知道時，則是 skills 資料夾的上一層。
如果 Target 的資料夾會是你的家目錄或專案根目錄，就不會有 **+** 按鈕。

Dashboard 會在你新增或移除分頁時寫入這個欄位。移除分頁不會刪除檔案。

#### 關閉 Skills {#skills-enabled}

`skills.enabled: false` 會停止同步 Skill 到某個 Target，同時 skillshare 仍繼續管理它的 agents、MCP servers 與指示檔案。適用於已經會讀取另一個 Target 之 Skill 資料夾的工具，避免它找到每個 Skill 兩次。

```yaml
targets:
  pi:
    skills:
      path: ~/.pi/agent/skills
      enabled: false
```

路徑、模式與篩選條件都會保留在設定中，供你之後重新開啟 Skills 時使用。可以用 `skillshare target <name> --skills=false` 設定（同時會移除資料夾中指向 source 的連結），或以 `--no-skills` 新增 Target。詳見 [Skills 開啟或關閉](/docs/reference/commands/target#skills-off)。

#### Skill 清單上限 {#skills-listing-budget}

有些 Agent 只會把自身上限以內的 Skill 名稱與描述呈現給模型，其餘的會被隱藏，而且不會告訴你。`sync` 與 `analyze` 會把每個 Target 的清單與該上限比較（參見 [sync — Skill 清單上限](/docs/reference/commands/sync#skill-listing-limits)）。在 Agent 有對應設定時，`skills.listing_budget` 可以提高這個上限，`sync` 會把該值寫入 Agent 自己的設定：

```yaml
targets:
  claude:
    skills:
      listing_budget: 0.02   # 2% of the context window
  codex:
    skills:
      listing_budget: 8000   # tokens
```

| Agent | 預設上限 | `listing_budget` 的單位 | 寫入位置 |
|-------|---------------|--------------------------|------------|
| `claude` | context 視窗的 1%（1M 時為 30,000 個字元，200K 時為 6,000 個字元），每個 skill 的 `description` 與 `when_to_use` 合計在 1,536 個字元處截斷（`skillListingMaxDescChars`），`disable-model-invocation: true` 的 skill 不列出 | 視窗比例，最大 `1` | `settings.json` 中的 `skillListingBudgetFraction` |
| `codex` | context 視窗的 2%（272K 時為 5,440 token，500K 時為 10,000 token） | token 數，不超過 `10000` 的整數 | `config.toml` 中的 `skills.max_context_tokens` |
| `universal` | Codex 的上限（Codex 把 `~/.agents/skills` 當作自己的資料夾讀取） | 與 `codex` 相同的 token 數 | Codex 的 `skills.max_context_tokens` |
| `copilot` | 讀取同一資料夾的 VS Code 中為 15,000 個字元（Copilot CLI 沒有文件化的上限），`disable-model-invocation: true` 的 skill 不列出 | 字元數，僅比較 | 不寫入 |
| `qwen` | 8,000 個字元 | 字元數，僅比較 | 不寫入 |
| `antigravity` | 20,000 token，與 MCP 工具、子代理和工作流程共用（加上已統計的 MCP 工具） | token 數，僅比較 | 不寫入 |

- 該檔案位於 Agent 的 config 目錄中：`~/.claude` 與 `~/.codex`，或 `CLAUDE_CONFIG_DIR`、`CODEX_HOME` 指向的目錄。[另一個帳號](#agent-config-dir)的 Target 會寫入它自己的 `config_dir`；當環境變數指向某個帳號的目錄時，一般 Target 仍使用預設目錄。如果 `sync` 有時在設定了該變數的環境中執行、有時沒有（例如設定了它的 shell 和 dashboard），鍵會寫入兩個目錄，而且兩處都跟著 `listing_budget` 的值，直到將它移除；鍵已被刪除的目錄不會再寫入。
- 比較使用 Agent 實際採用的值：設定了 `listing_budget` 時取該值，否則取 Agent 檔案中已有的值，再否則取預設值。全域 Target 的 `listing_budget` 遇到在 skillshare 之外設定的值時以該值為準，因為 `sync` 不會覆寫它。`listing_budget` 無效，或 codex 與 universal 等兩個 target 為同一個鍵設定了不同的值時，Agent 也保留自己的值。全域 `sync` 在寫入鍵之後比較，`--dry-run` 則與將要寫入的值比較。專案內的設定檔（如 `.claude/settings.json`）不會被讀取。視窗比例對 Claude Code 以 1M 比較，對 Codex 以 272K 比較。對於 Claude Code，skillshare 只以預設上限計算 `description`。
- 全域 `sync`（無論來自 CLI 或 dashboard）會寫入該鍵。專案 Target 只做比較，絕不變更 Agent 的使用者層級設定。
- `sync` 只寫入它自己設定的鍵。它會保留檔案的其餘部分（包括註解），並把寫入的內容記錄在 state 目錄下的 `listing/state.json`。別人設定或變更過的值會被回報並維持原樣。
- 每次寫入前，`sync` 會把被取代的值保存在 `listing/backups/`（每個檔案保留最新 20 個），並在寫入記錄完成前保留 `listing/pending.json` 日誌，因此中斷的寫入會由下一次 `sync` 完成。在一個 `sync` 寫入這些鍵時啟動的另一個 `sync` 會報錯停止；`sync` 執行期間被變更的鍵會維持原樣，並使這次執行失敗，之後可再次執行 `sync`。
- 移除 `listing_budget` 後，下一次 `sync` 會從寫入過該鍵的每個目錄中再次移除它，除非該鍵在這段期間被變更過。`sync` 加到 `config.toml` 的 `[skills]` 表格在變空後會一併移除。
- `sync --dry-run` 會顯示變更但不寫入。無法讀取或寫入的鍵會讓 sync 失敗。
- 對於 Agent 沒有已知上限的 Target，`listing_budget` 會被忽略並發出警告，該 Target 照常同步。

### `include` / `exclude`（Target 篩選條件） {#include--exclude-target-filters}

使用每個 Target 各自的篩選條件，控制在 **merge 與 copy 模式**下要同步哪些 Skill。

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*]
  claude:
    path: ~/.claude/skills
    exclude: [codex-*]
```

規則：
- 比對的對象是 Target 的 flat 名稱（例如 `team__frontend__ui`）
- 比對不到任何 skill 的 `include` 模式會被回報，因為這樣的 target 不會同步任何東西，還會移除先前由正確模式連結的條目。即使 `target_naming: standard` 讓 target 目錄顯示 SKILL.md 的裸名稱，filters 用的仍是 flat 名稱
- 把 `include` 選中的 skill 全部排除的 `exclude`（例如 `include: [tdd]` 搭配 `exclude: ["t*"]`）也會被回報，因為該 target 得不到任何 skill。agent filters 會同時得到這兩種警告，`doctor` 會把它們全部回報出來
- `include` 清單搭配只由 `*` 組成的 `exclude` 模式（例如 `exclude: ["*"]`）是無效設定，因為永遠不會同步任何內容：`sync` 會跳過該 target 並回報錯誤，`status` 與 `doctor` 也會顯示它，`target` 與 `project` 指令、target list TUI 和儀表板都會拒絕儲存。沒有 `include` 的 `exclude: ["*"]` 仍然可以使用
- `include` 會先套用
- `exclude` 會在 include 之後套用
- 樣式語法使用 Go 的 `filepath.Match`（`*`、`?`、`[...]`）
- 在 `symlink` 模式下，include/exclude 會被忽略
- 如果先前已同步的 Source 連結被排除了，`sync` 會移除該 Target 項目
- Target 中既有的本地非 symlink 資料夾會被保留

#### 樣式速查表

| 樣式 | 比對對象 | 典型用途 |
|---------|---------|-------------|
| `codex-*` | `codex-agent`、`codex-rag` | 以前綴分組 |
| `team__*` | `team__frontend__ui` | 儲存庫／群組命名空間 |
| `*-experimental` | `rag-experimental` | 以後綴清理 |
| `core-?` | `core-a`、`core-1` | 單一字元變體 |
| `[ab]-tool` | `a-tool`、`b-tool` | 小型的明確集合 |

#### 情境 A：只有 include

當某個 Target 只該接收一個聚焦的子集時，使用 `include`。

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*, shared-*]
```

使用案例：
- 讓 Codex 只專注在程式碼相關的工作流程
- 避免把只用於寫作／研究的 Skill 送到這個 Target

#### 情境 B：只有 exclude

當某個 Target 該接收幾乎所有東西，只排除一個已知的子集時，使用 `exclude`。

```yaml
targets:
  claude:
    path: ~/.claude/skills
    exclude: [*-experimental, codex-*]
```

使用案例：
- 讓一個主要 Target 保持廣泛涵蓋
- 隱藏不穩定或特定 Target 專用的 Skill

#### 情境 C：include + exclude

當你想先設定一個廣泛的 include，再從中排除少數例外時，兩者並用。

```yaml
targets:
  cursor:
    path: ~/.cursor/skills
    include: [core-*, team__*]
    exclude: [*-deprecated, team__legacy__*]
```

評估順序：
1. 只保留符合 `include` 的名稱
2. 從中移除符合 `exclude` 的項目

假設 Source 中有以下 Skill：
- `core-auth`
- `core-deprecated`
- `team__frontend__ui`
- `team__legacy__docs`
- `misc-tool`

`cursor` 的結果：
- 會同步：`core-auth`、`team__frontend__ui`
- 不會同步：`core-deprecated`、`team__legacy__docs`、`misc-tool`

#### 透過 CLI 管理篩選條件

除了手動編輯 YAML，也可以使用 `target` 指令：

```bash
# Skills
skillshare target claude --add-include "team-*"
skillshare target claude --add-exclude "_legacy*"
skillshare target claude --remove-include "team-*"

# Agents（僅適用於有 Agent 路徑的 Target）
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare target claude --remove-agent-include "team-*"

skillshare sync  # 套用變更
```

重複的樣式會被靜默忽略。無效的 glob 樣式會回傳錯誤。Agent 篩選條件使用與 Skill 篩選條件相同的 glob 語法，但只在 `merge` 與 `copy` 模式下運作。在 `symlink` 模式下，Agent 篩選條件會被忽略，因為整個 Agent 目錄是以單一單位連結的。

完整參考請參閱 [target 指令](/docs/reference/commands/target#target-filters-includeexclude)。

#### Skill 層級的 targets {#skill-level-targets}

Skill 可以在 SKILL.md 中使用 `metadata.targets` 宣告它們相容的 Target。頂層的 `targets` 欄位仍受支援，做為舊版 Skill 的備援方式，但當兩者都存在時，`metadata.targets` 優先：

```yaml
---
name: claude-prompts
metadata:
  targets: [claude]
---
```

這是**第二層**篩選機制，與設定層級的 include/exclude 一起運作：

```
Source Skills
  │
  ├─ 設定的 include/exclude    ← 每個 Target 各自設定，由使用端決定
  │
  └─ Skill 的 targets 欄位     ← 每個 Skill 各自設定，由作者決定
      │
      ▼
  同步到 Target 的 Skill
```

**評估順序：**
1. `include` — 只保留符合的名稱
2. `exclude` — 移除符合的名稱
3. `targets` 欄位 — 移除 targets 清單中不包含此 Target 的 Skill

兩層都必須通過（AND 關係）。設定層級的篩選條件永遠優先 — 即使某個 Skill 宣告了 `targets: [claude]`，設定中的 `exclude: [claude-*]` 仍然會排除它。

**跨模式比對：**`targets: [claude]` 會同時比對 Global Target `claude` 與 Project Target `claude`，因為它們指的是同一個 AI CLI。其他工具只有在目前同步的模式下預設 skills 資料夾相同時才會符合：例如 `targets: [cursor]` 在專案中也會比對到 `codex`（兩者都使用 `.agents/skills`），在全域模式下則不會。詳見[支援的 Targets](/docs/reference/targets/supported-targets)。

:::tip
當**使用端**想要控制哪些東西送去哪裡時，使用設定端的篩選條件（`include`/`exclude`）。當**作者**知道某個 Skill 只適用於特定 AI CLI 時，使用 Skill 層級的 `targets`。
:::

#### 篩選條件變更時，既有的 Target 項目會怎樣

當你新增或變更篩選條件，然後執行 `skillshare sync` 時：

| Target 中的既有項目 | 會發生什麼事 |
|-------------------------|--------------|
| 現在被篩選掉的 Source 連結 symlink/junction | 移除（解除連結） |
| 現在被篩選掉的受管理副本（copy 模式） | 移除 |
| Target 中建立的本地非 symlink 目錄 | 保留 |
| 無關的本地內容 | 保留 |

### `skills`

追蹤遠端安裝的 Skill。由 `skillshare install` 與 `skillshare uninstall` 自動管理。

```yaml
skills:
  - name: pdf
    source: anthropics/skills/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true
```

| 欄位 | 必要 | 說明 |
|-------|----------|--------------|
| `name` | 是 | Skill 目錄名稱 |
| `source` | 是 | GitHub URL 或本地路徑 |
| `tracked` | 否 | 若以 `--track` 安裝則為 `true`（預設：`false`） |

當你在沒有任何參數的情況下執行 `skillshare install`，所有已列出但尚未存在的 Skill 都會被安裝。這讓 `config.yaml` 成為一個可攜的 Skill 清單 — 把它複製到另一台機器，執行 `skillshare install && skillshare sync` 即可。

`skills:` 清單會在每次 `install` 與 `uninstall` 操作後自動更新。你不需要手動編輯它。

:::note 已遷移至 .metadata.json
從 v0.16.2 開始，已安裝 Skill 的項目從 `config.yaml` 遷移到一個獨立的檔案。在目前版本中，所有安裝中繼資料都集中儲存在 `skills/` 目錄下的 `.metadata.json` 中。從舊格式（`registry.yaml`、各 Skill 各自的 `.skillshare-meta.json`）遷移會在第一次執行時自動進行。
:::

### `sources.agents` {#agents-source}

要變更預設目錄 `~/.config/skillshare/agents/`，請修改全域 `config.yaml` 裡的 `sources.agents`。這個值優先於 `agents_source`。 專案預設使用 `.skillshare/agents/`，可在 `.skillshare/config.yaml` 中修改 `sources.agents`。

從 v0.19.16 起，全域設定會依來源分別判斷。左欄的值非空時優先使用，未設定或為空時仍會讀取右欄的舊欄位。既有設定不必遷移。

| 優先欄位 | 舊欄位 |
|---|---|
| `sources.skills` | `source` |
| `sources.agents` | `agents_source` |
| `sources.extras` | `extras_source` |

例如，要遷移 `agents_source: ~/my-agents`，請直接編輯 `skillshare init` 建立的 `sources` 區塊，保留其他設定，依下例修改 `agents`，再移除最外層的 `agents_source`。兩者都有值時，`skillshare doctor` 會提醒你舊欄位已被忽略。

```yaml
sources:
  skills: ~/.config/skillshare/skills
  agents: ~/my-agents
```

Agent 檔案格式、同步行為與支援的 Target 詳情，請參閱 [Agents](/docs/understand/agents)。

### `projects` {#projects}

從這份 global config 取得 skills 與 agents 的 project 資料夾。這些資料夾不需要各自擁有 `.skillshare/`，在任何地方執行一次 `skillshare sync` 就會全部寫入。

`skillshare project add` 與儀表板的 **新增專案** 會把新專案儲存在這裡，因此使用該設定的每台機器都會取得它。專案也可以只儲存在本機、不寫入此檔案：傳入 `project add --machine-local`、在儀表板的 **新增專案** 底部的 **儲存到** 選擇 **只存在這台機器**，或設定 [`projects_storage`](#projects-storage)。編輯與移除都在專案所儲存的位置進行。本機專案會完整取代這裡相同正規化根目錄的項目，不同根目錄的名稱必須唯一。`project list/show` 包含 `origin` 與 `originPath`。請參閱[專案的儲存位置](/docs/reference/commands/project#local-registrations)。

當 projects 應該拿到不同的 skills 時使用它。Global targets 已經會用同一組觸及每個 project，而 [project mode](/docs/understand/project-skills) 則會把設定保留在 project 的 repo 中給隊友使用。[多個 Projects，一份 Config](/docs/how-to/recipes/many-projects-one-config#scenario) 比較了這三種方式。

```yaml
projects:
  <folder>:                  # 絕對路徑，或以 ~ 開頭
    name: <name>             # 選用，預設為資料夾名稱
    targets: [<target>, ...] # 這個 project 使用的工具
    skills:                  # 存在則同步 skills；留空代表全部同步
      mode: <mode>
      target_naming: <flat|standard|prefixed>
      include: [<glob>, ...]
      exclude: [<glob>, ...]
    agents:                  # 存在則同步 agents；留空代表全部同步
      mode: <mode>
      include: [<glob>, ...]
      exclude: [<glob>, ...]
    git_exclude: <bool>      # 選用，預設為 projects_git_exclude
    extras:                  # 選用，屬於這個專案的 extras
      - name: <name>
        file: <file>         # 選用，與頂層 extra 相同
        source: <dir>        # 選用，預設為 extras Source 底下的 projects/<name>
        targets:             # 選用，預設為該資料夾
          - path: <dir>      # 相對於該資料夾，或絕對路徑
```

**範例：**
```yaml
projects:
  ~/work/shop-web:
    targets: [claude, cursor, codex]
    skills:
      mode: copy
      include: ["frontend-*"]
    agents: {}
  ~/work/api-server:
    targets: [claude]
    skills: {}
    extras:
      - name: instructions
        file: AGENTS.md      # 來自 extras/projects/api-server/AGENTS.md
```

`targets` 中的每一項都是一個[支援的 Target](./supported-targets.md)名稱。Skillshare 會寫入該工具在此資料夾內的 project 路徑，例如 `claude` 的 `.claude/skills` 與 `.claude/agents`。不需要設定 `path`。

- **共用的資料夾只會寫入一次。** 若多個工具讀取同一個 project 資料夾（`cursor` 與 `codex` 都讀取 `.agents/skills`），它們會被合併成同一個同步目標。
- **輸出中的名稱。** `sync`、`status`、`diff`、`doctor` 與 `backup` 會以 `<name>@<target>` 的形式顯示一個 project 的 targets，例如 `shop-web@claude`。`name` 不能包含 `@`、`/` 或 `\`，且兩個 project 不能共用同一個名稱。
- **Agents** 只會寫入擁有 project agents 目錄的工具。同時列出 `cursor` 與 `muse` 時，只會寫入排在前面的工具的 agents 目錄。只設定 `agents` 而不設定 `skills` 的 project，只會同步 agents。
- **找不到的資料夾會被跳過。** 全域 Skill 同步只用一則警告彙總缺失的 project 資料夾數量，不會重新建立你已經搬移或刪除的 project。執行 `skillshare project list` 查看完整清單，或用 `skillshare project list --json` 讀取各項的 `missing` 欄位。
- **`target` 與 `collect` 不會動到 projects。** `skillshare target` 只會列出並編輯 `targets` 區塊，`collect` 也不會把 project 自己的 skills 拉回 source。使用 [`skillshare project`](/docs/reference/commands/project) 新增、編輯、同步或移除專案，也可以使用 dashboard 的 **Projects** 頁面。
- 帶有 `targets` frontmatter 欄位的 skill 會依工具比對，因此 `targets: [claude]` 會涵蓋 `shop-web@claude`。
- **`git_exclude: true`** 會把 sync 放進該資料夾的內容列入 checkout 的 `.git/info/exclude`，使其在本機的 `git status` 中不出現。當 [`projects_git_exclude`](#projects-git-exclude) 開啟時，`false` 可只為某一個專案關閉。請參閱[讓同步的檔案不出現在 git status 中](/docs/reference/commands/project#git-exclude)。
- **`extras`** 是屬於該專案的 [extras](#extras)，欄位與頂層 extra 相同。`source` 預設為 extras Source 底下的 `projects/<name>`，相對的 `source` 以 extras Source 為基準解析。`targets` 預設為該資料夾，相對的 `path` 以該資料夾為基準解析，且不能超出該資料夾。目錄 extra 不能在該資料夾本身使用 `symlink` 模式，因為那會把資料夾換成連結。它們會與其他 extras 一起同步（`sync --all`、`sync extras`），也會隨專案一起同步（`project sync`、`--sync`），以 `<name>@<extra>` 的形式呈現，例如 `api-server@instructions`；只宣告了 extras 的專案同樣適用。資料夾不存在時不會寫入任何內容。重新命名專案時，會為每個未設定 `source` 的 extra 寫入 `source: projects/<old name>`，因此它會繼續使用原本的資料夾。之後使用舊名稱的專案會預設指向同一個資料夾，因此若要將兩者分開，請為其中一個設定 `source`。它們會隨專案一起移到本機的 registry，也可以移回（`project localize`、`project share`），`project show` 會列出它們，`project remove` 會把它們從資料夾中移除。如果頂層目錄 extra 的 source 資料夾包含某個專案 extra 的 source，它會把該專案的檔案一併同步，因此 sync 會拒絕它；名為 `projects` 的頂層 extra 就屬於這種情況，除非其中一個設定了 `source`。`skillshare extras` 用名稱 `<project>@<extra>` 編輯它們，dashboard 則在專案的 **Extras** 分頁中編輯，target 路徑相對於專案資料夾；請參閱[專案的 extras](/docs/reference/commands/extras#project-extras)。

同樣這些資料夾的 MCP servers 列在 [`mcp.projects`](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config) 底下，以相同的資料夾為 key。設為 `global: false` 的 server 只會在以 `use` 列出它的資料夾中載入；請參閱[與指定的 projects 共用 server](/docs/reference/commands/mcp#share-a-server-with-chosen-projects)。逐步設定教學請參見[多個 Projects，一份 Config](/docs/how-to/recipes/many-projects-one-config)。

### `projects_storage` {#projects-storage}

新專案的儲存位置。

| 值 | 效果 |
|-------|--------|
| `shared`（預設） | 儲存在此檔案的 `projects` 下。使用該設定的每台機器都會取得該專案。 |
| `machine-local` | 儲存在本機的專案 registry 中，位於設定目錄之外。其他機器看不到。 |

```yaml
projects_storage: machine-local
```

當你新增的資料夾很少存在於其他機器上時，請使用 `machine-local`。`skillshare project add --shared` 或 `--machine-local` 可為單一專案覆寫該設定，儀表板的 **新增專案** 對話框也以該設定作為初始值。既有的專案維持原位；用 `skillshare project share` 或 `skillshare project localize` 移動。請參閱[專案的儲存位置](/docs/reference/commands/project#local-registrations)。

### `projects_git_exclude` {#projects-git-exclude}

每個專案 `git_exclude` 的預設值。為 `true` 時，sync 會在每個專案 checkout 中，把放進該 checkout 的內容列入其 `.git/info/exclude`。預設為 `false`。

```yaml
projects_git_exclude: true
```

專案自己的 `git_exclude`，或 `skillshare project edit --git-exclude` / `--no-git-exclude`，會覆寫該設定。請參閱[讓同步的檔案不出現在 git status 中](/docs/reference/commands/project#git-exclude)。

### `extras` {#extras}

非 Skill 資源（規則、指令、Prompt 等），要同步到任意目錄。

```yaml
extras_source: ~/my-extras            # 選用的 Global 預設 Source
extras:
  - name: rules
    source: ~/company-shared/rules    # 選用的個別 Extra 覆寫
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
        mode: copy
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true                 # 把子目錄檔案同步成攤平結構
  - name: commands
    targets:
      - path: ~/.claude/commands
```

| 欄位 | 必要 | 說明 |
|-------|----------|--------------|
| `name` | 是 | Extra 識別碼 |
| `source` | 否 | 此 Extra 的自訂 Source 目錄（覆寫 `extras_source` 與預設值） |
| `file` | 否 | 只同步 Source 目錄中的這個檔案：單純的檔名，例如 `system.md` 或 `AGENTS.md`。詳見[單一檔案 Extra](../commands/extras.md#single-file-extras) |
| `targets` | 是 | Target 路徑清單 |
| `targets[].path` | 是 | 目的地目錄 |
| `targets[].mode` | 否 | `merge`（預設）、`copy` 或 `symlink`；`import` 僅限單一檔案 Extra |
| `targets[].as` | 否 | 單一檔案 Extra 在 Target 中的檔名（預設：`file` 的名稱） |
| `targets[].flatten` | 否 | 為 `true` 時，把子目錄檔案直接同步到 Target 根目錄（不能與 `symlink` 或 `file` 併用） |
| `targets[].include` | 否 | 只同步符合這些 `.gitignore` 風格 pattern 的 source 檔案（不能與 `symlink` 或 `file` 併用）。請見[挑選檔案](../commands/extras.md#choosing-files) |
| `targets[].exclude` | 否 | 略過符合這些 pattern 的 source 檔案，在 `include` 之後套用（不能與 `symlink` 或 `file` 併用） |

`extras_source` 會在執行 `skillshare init` 或第一次 `extras init` 時，自動填入預設路徑（`~/.config/skillshare/extras/`）。可覆寫它，讓所有 Extras 使用自訂位置。

**Source 解析順序**（三層優先序）：
1. 個別 Extra 的 `source` → 確切路徑（例如 `~/company-shared/rules`）
2. `extras_source` → `<extras_source>/<name>/`（例如 `~/my-extras/rules/`）
3. 預設值 → `~/.config/skillshare/extras/<name>/`

**Sync 模式：**
- `merge`（預設）— 逐檔 symlink
- `copy` — 逐檔複製
- `symlink` — 整個目錄 symlink

執行 `skillshare sync extras` 進行同步，或執行 `skillshare sync --all` 同時同步 Skill + Extras。

:::info 兩種模式都支援
Extras 在 Global 與 Project mode 下都能運作。在 Project mode 下，Source 是 `.skillshare/extras/<name>/`。
:::

使用細節請參閱 [sync extras](/docs/reference/commands/sync#sync-extras)。

### `bundles` {#bundles}

被解開為獨立 skills 與 MCP 伺服器的 Agent Plugin。由 [`plugin unpack`](../commands/plugin.md#unpack) 與 dashboard 的 Plugins 頁面寫入；`plugin update` 與 `plugin check` 讀取。專案設定有相同的鍵，其中 skills 放進專案的 skills source。

```yaml
bundles:
  - name: review-kit
    source: https://github.com/owner/review-kit.git
    source_ref: v2
    plugin: review-kit
    into: review-kit
    skills:
      include: [review, lint]
    mcp:
      exclude: []
      targets: [claude, cursor]
```

| 欄位 | 必填 | 說明 |
|-------|----------|-------------|
| `source` | 是 | 讀取 plugin 的目錄、`owner/repo` 或 HTTPS Git URL |
| `name` | 否 | 解開後 plugin 的名稱（預設：`plugin`）；以字母或數字開頭，之後可用字母、數字、`.`、`_` 或 `-`；在檔案內唯一 |
| `source_ref` | 否 | 要跟隨的 Git branch、tag 或 commit |
| `plugin` | 否 | source 含有多個 plugin 時，要解開哪一個 |
| `into` | 否 | skills source 下接收 skills 的相對子目錄 |
| `skills` | 否 | skill 名稱的 `include` 或 `exclude` 清單（不可同時使用）。`exclude: []` 表示選取所有 skills，包括之後新增的。省略 `skills` 則不解開任何 skill |
| `mcp` | 否 | 伺服器名稱的 `include` 或 `exclude` 清單（不可同時使用），加上 `targets`，即伺服器寫入的 Agents。沒有 `targets` 時，伺服器遵循 MCP 預設值；`targets: []` 表示不寫入任何 Agent。省略 `mcp` 則不解開任何伺服器 |

每個 bundle 寫入的內容（擁有權、commit、雜湊）保存在本機的 state 中，而不在這個檔案裡。請用 `plugin unpack` 修改，不要手動編輯檔案；無效的項目會使 `plugin check` 與 `plugin update` 失敗、`plugin list` 發出警告，並指出該項目。

### `ignore`

探索技能時，即使未設定 `ignore`，也會跳過技能內的 `node_modules`，避免將相依套件的 `SKILL.md` 當成獨立技能。若要避免複製套件檔案，請在 `ignore` 保留 `**/node_modules/**`。透過連結仍可讀取原始檔案，因此 `audit` 會繼續檢查它們。 當 symlink 目標連結整個來源時，`analyze` 和同步摘要會計入這些巢狀技能，但不會單獨安裝它們。

同步期間要跳過的檔案 glob 樣式。`diff` 比對 copy 模式的 target 時，也會排除相同的檔案。

```yaml
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
```

**預設樣式：**
- `.DS_Store`
- `.git/`
- `__pycache__/`

後面的 `!` 樣式會重新納入路徑，即使是被忽略資料夾中的檔案：設定 `docs/` 與 `!docs/keep.md` 時，`docs/` 中只會複製 `docs/keep.md`。像 `!*.md` 這樣未錨定的否定樣式會重新納入每個被忽略資料夾中符合的檔案，因此 sync 也會走訪這些資料夾。

### `gitlab_hosts`

使用巢狀子群組的自架 GitLab 實例主機名稱。名稱中包含 `gitlab` 或 `jihulab` 的主機會自動偵測 — 此欄位只在其他自訂網域時才需要。

```yaml
gitlab_hosts:
  - git.company.com
  - code.internal.io
```

當某個主機名稱列在這裡時，`skillshare install` 會把完整的 URL 路徑當成儲存庫處理（支援最多 20 層的巢狀子群組），而非假設標準的 `owner/repo` 兩段式結構。

**沒有 `gitlab_hosts` 時：**
```bash
# git.company.com/team/frontend/ui → clone「team/frontend」，子目錄「ui」
skillshare install git.company.com/team/frontend/ui
```

**有 `gitlab_hosts: [git.company.com]` 時：**
```bash
# git.company.com/team/frontend/ui → clone「team/frontend/ui」（完整路徑）
skillshare install git.company.com/team/frontend/ui
```

**不用設定的變通做法：** 在路徑結尾加上 `.git`，標示儲存庫路徑的結束位置：
```bash
skillshare install git.company.com/team/frontend/ui.git
```

項目必須是不含 scheme、路徑或連接埠的裸主機名稱。它們會被正規化為小寫。

#### 環境變數

對於沒有設定檔的 CI/CD pipeline，使用 `SKILLSHARE_GITLAB_HOSTS`（以逗號分隔）：

```bash
SKILLSHARE_GITLAB_HOSTS=git.company.com,code.internal.io skillshare install git.company.com/team/frontend/ui
```

當設定檔與環境變數都有設定時，它們的值會被**合併**（去除重複）。環境變數中的無效項目會被靜默略過。

### `azure_hosts`

自架的 Azure DevOps Server 實例主機名稱。針對 `dev.azure.com` 與 `*.visualstudio.com` 的內建樣式一律有效 — 此欄位只在使用自訂網域的地端部署 Azure DevOps Server 時才需要。

```yaml
azure_hosts:
  - azuredevops.mycompany.com
```

當某個主機名稱列在這裡時，包含 `/_git/` 的 URL 會透過 Azure DevOps 的解析邏輯處理，正確擷取出 org、project 和 repo，且不會在 clone URL 後面附加 `.git`。

**沒有 `azure_hosts` 時：**

```bash
# 會落到通用的 HTTPS 解析邏輯 — clone URL 會變成
# https://azuredevops.mycompany.com/Org/Project.git（錯誤）
skillshare install https://azuredevops.mycompany.com/Org/Project/_git/Repo
```

**有 `azure_hosts: [azuredevops.mycompany.com]` 時：**

```bash
# 正確解析 — clone URL 為
# https://azuredevops.mycompany.com/Org/Project/_git/Repo
skillshare install https://azuredevops.mycompany.com/Org/Project/_git/Repo
```

項目必須是不含 scheme、路徑或連接埠的裸主機名稱。它們會被正規化為小寫。

#### 環境變數

對於 CI/CD pipeline，使用 `SKILLSHARE_AZURE_HOSTS`（以逗號分隔）：

```bash
SKILLSHARE_AZURE_HOSTS=azuredevops.mycompany.com skillshare install \
  https://azuredevops.mycompany.com/Org/Project/_git/Repo
```

### `gitea_hosts`

自架 Gitea 即使名稱包含 `gitea`，也必須在 [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) 中設定完整相符的主機名稱才能傳送 `GITEA_TOKEN`。平台認證僅支援 HTTPS 預設連接埠或 443。

```yaml
gitea_hosts:
  - git.company.com
```

當某個主機名稱列在這裡時：

- `install` 與 `update` 會針對該主機使用 [`GITEA_TOKEN`](/docs/reference/appendix/environment-variables#gitea_token) 進行 HTTPS 身分驗證
- 當無法使用 sparse checkout 或失敗時，`install` 會透過 Gitea Contents API 下載子目錄，而不是 clone 整個儲存庫。如果該 API 呼叫也失敗，則會回退為完整 clone。

項目必須是不含 scheme、路徑或連接埠的裸主機名稱。它們會被正規化為小寫。

#### 環境變數

對於 CI/CD pipeline，使用 `SKILLSHARE_GITEA_HOSTS`（以逗號分隔）：

```bash
SKILLSHARE_GITEA_HOSTS=git.company.com skillshare install https://git.company.com/team/skills/review
```

當設定檔與環境變數都有設定時，它們的值會被**合併**（去除重複）。

### `cnb_hosts`

自架的 [CNB](https://cnb.cool) 實例主機名稱。`cnb.cool` 會自動被偵測。此欄位只在私有部署使用其他網域時才需要。

```yaml
cnb_hosts:
  - cnb.company.com
```

列出的主機會使用 [`CNB_TOKEN`](/docs/reference/appendix/environment-variables#cnb_token) 進行 HTTPS 身分驗證，子目錄安裝也可以透過 CNB contents API 處理，並有相同的完整 clone 回退機制。

項目必須是不含 scheme、路徑或連接埠的裸主機名稱。它們會被正規化為小寫。

#### 環境變數

```bash
SKILLSHARE_CNB_HOSTS=cnb.company.com skillshare install https://cnb.company.com/team/skills/review
```

### `audit`

安全稽核設定。

```yaml
audit:
  block_threshold: CRITICAL
  profile: default
  dedupe_mode: global
  enabled_analyzers: [static, dataflow, tier, integrity]
```

| 欄位 | 值 | 預設值 | 說明 |
|-------|--------|---------|--------------|
| `block_threshold` | `CRITICAL`、`HIGH`、`MEDIUM`、`LOW`、`INFO` | `CRITICAL` | 阻擋 `skillshare install` 的最低嚴重程度 |
| `profile` | `default`、`strict`、`permissive` | `default` | 稽核設定檔預設值（設定 threshold 與 dedupe 的預設值） |
| `dedupe_mode` | `legacy`、`global` | `global` | 發現項目的去重複模式 |
| `enabled_analyzers` | Analyzer ID 陣列 | *（全部）* | 要執行的 Analyzer 允許清單（省略代表全部） |

**Profile** 會設定合理的預設值，可被明確的欄位值覆寫：

| Profile | Threshold | Dedupe | 說明 |
|---------|-----------|--------|--------------|
| `default` | `CRITICAL` | `global` | 與目前行為相同 |
| `strict` | `HIGH` | `global` | 對重視安全的團隊更嚴格的阻擋 |
| `permissive` | `CRITICAL` | `legacy` | 僅供參考，最小程度的阻擋 |

**Analyzer ID：** `static`、`dataflow`、`tier`、`integrity`、`metadata`、`structure`、`cross-skill`

**優先順序：** CLI 旗標 → Project 設定 → Global 設定 → Profile 預設值。

- `block_threshold` 只控制安裝**何時被阻擋** — 掃描一律都會執行
- 使用 `--skip-audit` 可讓單次安裝略過掃描
- 使用 `--force` 可覆寫阻擋（發現項目仍會顯示）

### `context_budget`

Token 預算警告門檻。當 Token 數超過預算時，`sync` 與 `analyze` 之後會出現警告。

```yaml
context_budget:
  warn_always_loaded_tokens: 10000
  warn_on_demand_tokens: 100000
  warn_mcp_tool_tokens: 30000
```

| 欄位 | 型別 | 預設值 | 說明 |
|-------|------|---------|--------------|
| `warn_always_loaded_tokens` | 整數 | `10000` | 當一律載入的 Token 數超過此值時發出警告。`0` 代表停用 |
| `warn_on_demand_tokens` | 整數 | `100000` | 當按需載入的 Token 數超過此值時發出警告。`0` 代表停用 |
| `warn_mcp_tool_tokens` | 整數 | `30000` | 當單一 MCP target（`mcp.targets` 中的 Agent，例如 `claude`，不是 skill target）的 MCP 工具定義在同一處超過此值時發出警告：全域清單，或每個 `mcp.projects` 根目錄。數字來自 `mcp check --live`；尚未計算的 server 不納入。`0` 代表停用 |

省略時套用預設值（10K / 100K / 30K）。使用 `skillshare sync --quiet` 可抑制警告。輸出格式請參閱 [sync — Context 成本](/docs/reference/commands/sync#context-cost)。

### `preserve_tilde_on_save`

為 `true` 時，會在寫入 `config.yaml` 前，把 `$HOME` 前綴摺疊回 `~`。這能讓磁碟上的設定檔跨機器保持可攜性 — 適用於透過 dotfiles（stow、chezmoi、yadm、bare git repo）共享設定的情境。

```yaml
preserve_tilde_on_save: true
```

**預設值：** `false`（既有行為不變 — 路徑會以絕對路徑儲存）。

若沒有這個旗標，每次儲存都會把 `~/...` 路徑重寫成 `/home/alice/...`（展開後的形式）。當設定檔受版本控制並跨機器共享時，這會造成雜亂的 diff 並破壞可攜性。

啟用此旗標後，序列化的 YAML 會為任何位於 `$HOME` 之下的路徑使用 `~`：

```yaml
# 之前（預設）：絕對路徑，機器特定
source: /home/alice/.config/skillshare/skills
targets:
  claude:
    skills:
      path: /home/alice/.claude/skills

# 之後（preserve_tilde_on_save: true）：可攜
source: ~/.config/skillshare/skills
targets:
  claude:
    skills:
      path: ~/.claude/skills
```

記憶體中的設定不受影響 — `Load()` 仍然會照常展開 `~`。非 home 目錄下的絕對路徑（例如 `/opt/shared/skills`）則會原封不動地傳遞。

:::note 僅限 Global mode
此選項只適用於 Global 的 `config.yaml`。Project 設定（`.skillshare/config.yaml`）通常使用相對路徑，不需要摺疊 tilde。
:::

### `git_root` {#git-root}

選擇 `skillshare commit`、`push` 和 `pull` 操作的目錄。

```yaml
git_root: skills
```

| 值 | 受版本控制的目錄 |
|-------|---------------------|
| `skills`（預設） | Skill Source（`~/.config/skillshare/skills/`） |
| `agents` | Agent Source（`~/.config/skillshare/agents/`） |
| `extras` | Extras Source（`~/.config/skillshare/extras/`） |
| `root` | 設定根目錄（`~/.config/skillshare/`）— Skill + Agent + Extras 合併在同一個儲存庫中；`config.yaml` 會自動被忽略 |

**預設值：** `skills`

可在 init 時透過 `skillshare init --git-root <scope>` 設定，或在 init 摘要中選 **Change settings** 修改。

#### init 之後變更 scope

在已經初始化完成的環境上，以非互動方式切換 scope：

```bash
skillshare init --git-root <scope>   # Global mode；如果你的 cwd 是一個專案，加上 -g
```

這個指令會在新的 scope 目錄上建立 git 儲存庫（如果那裡已有儲存庫則重複使用），把 `git_root` 寫入設定，且不會提示或要求 `--remote`。它不會搬移既有的儲存庫 — 切換 scope 的意思是「開始為另一個目錄建立版本控制」，而不是「搬移歷史紀錄」：

- **全新歷史紀錄** — 執行上面的指令。如果該 scope 目錄已經位於另一個儲存庫之內（例如既有儲存庫在 `root` 時的 `skills`），這個指令不會在其中建立儲存庫。請先執行 `git init`：

  ```bash
  git init "<scope-dir>"
  # 只有在 Git 沒有 user.name 和 user.email 時才需要；缺少它們，commit 會失敗
  git -C "<scope-dir>" config user.name "Your Name"
  git -C "<scope-dir>" config user.email "you@example.com"
  skillshare init --git-root <scope>
  ```

- **保留歷史紀錄** — 讓 `git_root` 維持為（或改回）儲存庫所在的 scope。不要把 `.git` 搬到另一個 scope 的目錄：儲存庫中的檔案路徑是相對於 scope 目錄的，搬移後下一次 `push` 會在 remote 上刪除或移動檔案。

你也可以直接編輯 `config.yaml` 中的 `git_root`。無論以何種方式變更，如果 `git_root` 指向一個沒有儲存庫的目錄，而另一個 scope 目錄卻有，`commit`/`push`/`pull` 會印出「Git root mismatch」錯誤。它一律會提供可繼續使用既有儲存庫的 `git_root` 值，並在 `skillshare init --git-root <scope>` 能夠建立新儲存庫時提供該指令。

:::note 僅限 Global mode
`git_root` 只適用於 Global mode。Project mode 使用 `.skillshare/` 目錄，不支援此欄位。
:::

---

## Project 設定

**位置：** `.skillshare/config.yaml`（在專案根目錄下）

Project 設定使用與 Global 設定不同的格式。

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/project-config.schema.json
# 跟進 Project skills source 第一層的目錄連結（需自行啟用）
# follow_source_links: true

# Targets — 字串或物件形式
targets:
  - claude                    # 字串：已知的 Target，使用預設值
  - cursor
  - name: custom-ide               # 物件：自訂路徑與模式
    path: ./tools/ide/skills
    mode: symlink
  - name: codex                    # 帶有篩選條件的物件
    include: [codex-*]
    exclude: [codex-experimental-*]

# 遠端 Skill — 由 install/uninstall 自動管理
skills:
  - name: pdf
    source: anthropic/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true                  # 連同 git 歷史紀錄一起 clone

# 已安裝的 agents — 由 install/uninstall 自動管理
agents:
  - name: reviewer
    source: github.com/user/repo/agents/reviewer.md
  - name: _team-agents
    source: github.com/team/agents
    tracked: true

# Audit — 欄位與 Global 相同
audit:
  block_threshold: HIGH
  profile: strict
```

### `follow_source_links`（Project）

| 欄位 | 型別 | 預設值 | 範圍 |
|-------|------|---------|-------|
| `follow_source_links` | boolean | `false` | Project 設定（`.skillshare/config.yaml`） |

```yaml title=".skillshare/config.yaml"
follow_source_links: true
```

跟進 Project skills source（通常是 `.skillshare/skills/`）第一層的目錄連結，僅限一層。[Discovery 行為、安全防護與目前的限制](#follow_source_links)與 Global mode 相同。

### `targets`（Project）

支援兩種 YAML 形式：

| 形式 | 範例 | 使用時機 |
|------|---------|--------------|
| **字串** | `- claude` | 已知的 Target，使用預設路徑與 merge 模式 |
| **物件** | `- name: x, path: ..., mode: ..., include: [...], exclude: [...]` | 自訂路徑、覆寫模式，或個別 Target 的篩選條件 |

物件項目也可以設定 [`instructions`](#target-instructions)，路徑要相對於專案根目錄。

### `skills`（Project）

與 [Global 的 `skills` 欄位](#skills) 使用相同的結構。由 `skillshare install -p` 與 `skillshare uninstall -p` 自動管理。

:::tip 可攜清單
`config.yaml` 在 Global 與 Project mode 下都是可攜的 Skill 清單 — 在新機器上執行 `skillshare install && skillshare sync`（或在專案中執行 `skillshare install -p`），即可重現相同的設定。
:::

---

## 管理設定

### 檢視目前的設定

```bash
skillshare status
# 顯示 source、targets、模式
```

### 直接編輯設定

```bash
# 在編輯器中開啟
$EDITOR ~/.config/skillshare/config.yaml

# 然後同步以套用變更
skillshare sync
```

### 重設設定

```bash
# 目標備份不含 config.yaml。請保留原檔，同步前先還原 MCP、hooks、extras 與篩選設定。
config_file="${SKILLSHARE_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml}"
[ -f "$config_file" ] &&
saved=$(mktemp -d "$HOME/.skillshare-recovery.XXXXXX") &&
  mv "$config_file" "$saved/config.yaml" &&
  printf '%s\n' "$saved/config.yaml" &&
  skillshare init -g
```

---

## 自訂稽核規則

**位置：**

| 模式 | 路徑 |
|------|------|
| Global | `~/.config/skillshare/audit-rules.yaml` |
| Project | `.skillshare/audit-rules.yaml` |

規則會依序合併：**內建 → Global → Project**。你可以新增規則、停用內建規則，或覆寫嚴重程度。

```yaml
rules:
  # 新增自訂規則
  - id: flag-todo
    severity: MEDIUM
    pattern: todo-comment
    message: "TODO comment found"
    regex: '(?i)\bTODO\b'

  # 停用內建規則
  - id: insecure-http-0
    enabled: false
```

| 欄位 | 必要 | 說明 |
|-------|----------|--------------|
| `id` | 是 | 唯一的規則識別碼 |
| `severity` | 是 | `CRITICAL`、`HIGH`、`MEDIUM`、`LOW`、`INFO` |
| `pattern` | 是 | 樣式分類名稱 |
| `message` | 是 | 給人閱讀的發現說明 |
| `regex` | 是 | 用於比對的正規表示式 |
| `exclude` | 否 | 當該行也符合此正規表示式時，抑制此比對結果 |
| `enabled` | 否 | 設為 `false` 可停用一個內建規則 |

要建立起始範本檔案：

```bash
skillshare audit --init-rules       # Global
skillshare audit --init-rules -p    # Project
```

完整細節請參閱 [audit 指令](/docs/reference/commands/audit)。

---

## 環境變數

| 變數 | 說明 |
|----------|-------------|
| `SKILLSHARE_CONFIG` | 覆寫設定檔路徑 |
| `GITHUB_TOKEN` | 用於解決 API 速率限制問題 |

**範例：**
```bash
SKILLSHARE_CONFIG=~/custom-config.yaml skillshare status
```

---

## Skill 中繼資料

當你安裝一個 Skill 時，skillshare 會把它的中繼資料記錄在集中式的 `.metadata.json` 檔案中：

```json
{
  "version": 1,
  "entries": {
    "pdf": {
      "source": "anthropics/skills/skills/pdf",
      "type": "github-subdir",
      "installed_at": "2026-01-20T15:30:00Z",
      "repo_url": "https://github.com/anthropics/skills.git",
      "subdir": "skills/pdf",
      "version": "abc1234"
    }
  }
}
```

每個 Skill 項目包含：

| 欄位 | 說明 |
|-------|-------------|
| 項目 key | Skill 相對於 source 目錄的路徑（例如 `pdf`、`frontend/react-skill`） |
| `source` | 原始的安裝來源輸入值 |
| `type` | Source 類型（`github`、`local` 等） |
| `installed_at` | 安裝時間戳記 |
| `repo_url` | Git clone URL（僅限 git Source） |
| `subdir` | 子目錄路徑（僅限單一儲存庫內含多個套件的 Source） |
| `version` | 安裝時的 git commit hash |

`skillshare update` 與 `skillshare check` 會用它來得知該從哪裡取得更新。

**請勿手動編輯這個檔案。**

---

## 平台差異

### macOS / Linux

```yaml
source: ~/.config/skillshare/skills
targets:
  claude:
    path: ~/.claude/skills
```

使用 symlink。

### Windows

```yaml
source: %AppData%\skillshare\skills
targets:
  claude:
    path: %USERPROFILE%\.claude\skills
```

資料夾以 NTFS junction 連結（不需要系統管理員權限）。單一檔案（`merge` 模式的 agents 與目錄型 extras，以及單一檔案 extras）需要檔案 symlink，而這需要開發人員模式；沒有開啟時會改為複製。請參閱 [Windows 疑難排解](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)。

---

## 相關文件

- [Source 與 Targets](/docs/understand/source-and-targets) — 核心概念
- [Sync 模式](/docs/understand/sync-modes) — Merge vs copy vs symlink
