---
sidebar_position: 3
---

# 檔案結構

skillshare 的目錄配置與檔案位置。

## 總覽

```
~/.config/skillshare/        # XDG_CONFIG_HOME
├── config.yaml              # 設定檔
├── audit-rules.yaml         # 自訂 audit 規則（選用）
├── mcp.yaml                 # MCP 伺服器，若 sources.mcp 指向此處（選用）
├── skills/                  # Skills source（skills + metadata）
│   ├── .metadata.json       # 已安裝 skill 的 metadata（自動管理）
│   ├── .skillignore         # 選用：將 skills 排除在 sync 之外
│   ├── my-skill/            # 一般 skill
│   │   ├── SKILL.md         # Skill 定義（必要）
│   ├── code-review/         # 另一個 skill
│   │   └── SKILL.md
│   └── _team-skills/        # Tracked repository
│       ├── .git/            # Git 歷史紀錄保留
│       ├── frontend/
│       │   └── ui/
│       │       └── SKILL.md
│       └── backend/
│           └── api/
│               └── SKILL.md
├── agents/                  # Agents source（單一 .md 檔案）
│   ├── .agentignore         # 選用：將 agents 排除在 sync 之外
│   ├── reviewer.md          # Agent 檔案
│   └── auditor.md           # 另一個 agent
├── rules/                   # Extras source（若已設定）
│   ├── coding.md
│   └── testing.md
└── commands/                # Extras source（若已設定）
    └── deploy.md

~/.local/share/skillshare/   # XDG_DATA_HOME
├── backups/                 # 備份目錄
│   ├── 2026-01-20_15-30-00/
│   │   ├── claude/          # claude 的 skills 備份
│   │   ├── claude-agents/   # claude 的 agents 備份
│   │   ├── .claude.origin.json # claude/ 的來源（每個備份一個）
│   │   └── cursor/
│   └── 2026-01-19_10-00-00/
│       └── claude/
└── trash/                   # 已解除安裝的 skills/agents（保留 7 天）
    ├── my-skill_2026-01-20_15-30-00/
    │   └── SKILL.md
    └── old-skill_2026-01-19_10-00-00/
        └── SKILL.md

~/.local/state/skillshare/   # XDG_STATE_HOME
├── approved-commands.json   # 在這台電腦同意過的指令
├── handoffs/                # 依範圍分開的本機交接
│   ├── global/<id>.md
│   └── <checkout-hash>/<id>.md
├── extras/backups/          # 原始檔與還原點
├── hooks/                   # Hook 狀態與鎖定
├── bundles/                 # 依設定分開的套件組狀態
├── projects/                # 本機專案註冊及鎖定
│   ├── <config-identity>.yaml # 本機專案註冊表
│   └── <config-identity>.lock # 序列化專案修改
├── plugins/<config-path-hash>/
│   ├── skillshare-…/        # 已安裝 plugin 的副本；`plugin prune` 會把沒人使用的移到垃圾桶
│   ├── pi-projects/         # Skillshare 改過 Pi 設定的 project；`plugin prune` 會檢查它們
│   ├── state.json           # 本機 plugin 回執、遷移提示與選擇
│   └── .operation.lock
├── logs/                    # 操作記錄（JSONL）
│   ├── operations.log       # install、sync、update 等
│   └── audit.log            # 安全性 audit 掃描
├── log-locks/               # 變更記錄時使用的鎖定
├── listing/
│   ├── state.json           # sync 寫入的 Agent skill 清單鍵（skills.listing_budget）
│   ├── operation.lock       # 確保同一時間只有一個 sync 寫入這些鍵
│   ├── pending.json         # 尚未記錄的寫入日誌（由下一次 sync 完成）
│   └── backups/             # 每次寫入取代的值（每個檔案保留最新 20 個）
├── mcp/                     # MCP sync 狀態（自動管理）
│   ├── state.json           # Skillshare 擁有哪些原生項目
│   ├── tool-pins.json       # mcp check --live 記錄的工具定義雜湊
│   ├── tool-costs.json      # mcp check --live 記錄的工具 token 數（快取）
│   └── backups/             # 每次寫入前的 agent 檔案（每個檔案保留最新 20 份）
└── plugins/                 # Plugin 來源經審查後的本機副本

~/.cache/skillshare/         # XDG_CACHE_HOME      
├── version-check.json       # 版本檢查快取（24 小時 TTL）
├── usage/                   # analyze 統計的 skill 使用次數（快取）
└── ui/                      # Web UI dist 快取
    └── 0.13.0/              # 每個版本各自快取的資源
        ├── index.html
        └── assets/
```

Windows 上的專案註冊及鎖定預設存放在 `%LOCALAPPDATA%\skillshare\state\projects\`。明確設定 `XDG_STATE_HOME` 後，所有平台均使用 `$XDG_STATE_HOME/skillshare/projects/`。請將此目錄保留在本機；參閱[本機與共用註冊](../commands/project.md#local-registrations)。

未設定 `XDG_STATE_HOME` 時，Windows 預設將交接存放在 `%LOCALAPPDATA%\skillshare\state\handoffs\`。

---

## 設定檔

### 位置

```
~/.config/skillshare/config.yaml
```

**以 XDG 覆寫：**
```
XDG_CONFIG_HOME=/custom/path → /custom/path/skillshare/config.yaml
```

**Windows 預設值：**
```
%AppData%\skillshare\config.yaml
```

### 內容

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json
sources:
  skills: ~/.config/skillshare/skills
  agents: ~/.config/skillshare/agents
mode: merge
targets:
  claude:
    path: ~/.claude/skills
    agents:                                 # 選用；為此 target 啟用 agent sync
      path: ~/.claude/agents
  cursor:
    path: ~/.cursor/skills
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
```

完整參考請見 [Configuration](/docs/reference/targets/configuration)。

---

## Metadata 檔案

### 位置

```
~/.config/skillshare/skills/.metadata.json
```

儲存已安裝與 tracked skills 的 metadata。存放在 source 目錄內，方便透過 git 同步以支援多機器設定。Agents source 也有一份同格式的 `.metadata.json`。在 project 模式下，`.skillshare/skills/.metadata.json` 與 `.skillshare/agents/.metadata.json` 會被加入 `.gitignore`：它們記錄的是本機的安裝狀態，團隊成員之間改以 `config.yaml`、`skills.lock.json` 與 `agents.lock.json` 共享。由 `install`、`uninstall` 與 `update` **自動管理** — 請勿手動編輯。

### 內容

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

`entries` 底下的每個 key 是 skill 相對於 source 目錄的路徑。

| 欄位 | 用途 |
|---|---|
| `source`、`type`、`repo_url`、`subdir`、`branch` | Skill 的來源，讓 `update` 與 `check` 知道要從哪裡取得 |
| `kind`、`tracked`、`group` | `kind` 在 agent 項目中為 `agent`，skill 項目則省略；`tracked` 標示 tracked repo（以 `_` 為前綴）；`group` 是項目安裝到的資料夾 |
| `version`、`commit`、`tree_hash` | 已安裝的版本；`commit` 是完整 SHA，project 模式會把它鎖定在 `skills.lock.json` |
| `file_hashes` | 各檔案的 hash，`audit` 用來偵測檔案是否被修改 |
| `content_hash` | HTTPS 封存檔 skills，以及 [CLI 指令](/docs/reference/commands/install#cli-skills)產生的 skills：已安裝檔案整體的 hash，`update`（封存檔還包括 `check`）用它與現在的檔案比對 |
| `not_installed` | `skillshare install` 無法安裝該 skill 時會設定此欄位，讓沒有資料夾的項目保留下來，直到安裝成功，或你將它解除安裝或拒絕安裝 |
| `installed_at`、`layout` | 安裝時間，以及本機或 Git 安裝時複製的範圍（僅 `SKILL.md`、整個目錄，或排除巢狀技能的目錄） |
| `audit_accepted` | 透過 `--force` 或在儀表板的 Audit 頁面接受的 audit findings，項目被改寫時仍會保留 |
| `installed_targets` | 已安裝技能的 dashboard target 設定，包含整包安裝的子技能。空清單代表允許所有 target。 |
| `target_overrides` | tracked repo 內 skill 的 targets，存放在這裡以讓該 repo 的 `SKILL.md` 保持不變；空清單表示所有 target。早期的 dashboard 會設定它們，Skills 頁面的 **Remove the targets limit** 會把覆寫設為空清單 |
| `source_baselines` | 每個來源儲存庫在你上次安裝或更新時有哪些 skills，讓 `check` 判斷之後新增了哪些（[上游新增的 Skills](/docs/reference/commands/check#new-skills-upstream)） |

---

## Source 目錄

### 位置

```
~/.config/skillshare/skills/
```

**Windows：**
```
%AppData%\skillshare\skills\
```

### 結構

```
skills/
├── .metadata.json                # 集中管理的 skill metadata（自動管理）
├── skill-name/                   # Skill 目錄
│   ├── SKILL.md                  # 必要：skill 定義
│   ├── examples/                 # 選用：範例檔案
│   └── templates/                # 選用：程式碼範本
├── frontend/                     # 類別資料夾（透過 --into 或手動建立）
│   └── react-skill/              # 子目錄中的 skill
│       └── SKILL.md              # 以 frontend__react-skill 同步
└── _tracked-repo/                # Tracked repository
    ├── .git/                     # Git 歷史紀錄
    └── ...                       # Skill 子目錄
```

---

## Skill 檔案

### SKILL.md（必要）

Skill 定義檔案：

```markdown
---
name: skill-name
description: Brief description
---

# Skill Name

Instructions for the AI...
```

詳見 [Skill Format](/docs/understand/skill-format)。

### .skillignore（選用） {#skillignore-optional}

將 skills 排除在探索之外。支援兩種位置：

**Repo 層級** — 位於 tracked skill repository 的根目錄。會影響安裝時的探索以及所有安裝後的指令（`doctor`、`status`、`list`、`sync` 等）：

```text title="_team-skills/.skillignore"
# 隱藏 vendored 套件，不讓它們被探索到
.venv
node_modules

# 排除內部工具
validation-scripts
prompt-eval-*
```

**Source 根目錄層級** — 位於你的 source 目錄根目錄（`~/.config/skillshare/skills/.skillignore`）。全域套用於所有 skills（tracked 與非 tracked 皆適用）：

```text title="~/.config/skillshare/skills/.skillignore"
# 暫時停用某個 skill
my-experimental-skill

# 排除所有草稿
draft-*
```

採用 [gitignore 語法](https://git-scm.com/docs/gitignore) — 每行一個規則。支援 `*`（單一段落）、`**`（任意深度）、`?`、`[abc]`（字元類別）、`!pattern`（否定）、`/pattern`（錨定）、`pattern/`（僅限目錄），以及 `\#`/`\!`（跳脫字元）。以 `#` 開頭的行視為註解。像 `internal-tools` 這樣的群組名稱會排除該目錄下的所有 skills；`internal-tools/helper` 則只排除特定的 skill。兩個層級都會生效 — 只要其中一個符合，該 skill 就會被排除。

:::tip
`.skillignore` 是三層篩選機制之一。參見 [篩選 Skills](/docs/how-to/daily-tasks/filtering-skills)，了解所有情境，包括 per-target 篩選器與 SKILL.md 的 `targets`。
:::

### .skillignore.local（選用） {#skillignorelocal-optional}

一個與 `.skillignore` 搭配使用的本機專用覆寫檔案。放在與 `.skillignore` 相同的目錄下（source 根目錄或 tracked repo 根目錄）。`.skillignore.local` 中的規則會附加在 `.skillignore` 之後，因此否定規則（`!pattern`）可以覆寫基礎檔案：

```text title="_team-skills/.skillignore.local"
# repo 的 .skillignore 封鎖了 private-*，但我需要自己的例外
!private-mine
```

此檔案**不應**被 commit 進版本控制 — 請將它加入 `.gitignore`。它的存在是為了讓 repo 的使用者能在本機覆寫 repo 維護者的 `.skillignore`，而不需要修改該檔案。

啟用時，`sync -v`、`status` 與 `doctor` 會顯示 `.local active` 標示。


---

## Agent 檔案

Agents 是與 skills 不同的另一種資源類型。它們存放在一個相鄰的 source 目錄中，並會同步到[支援 agent 的 targets](/docs/understand/agents#supported-targets)。

### Agent source 目錄

```
~/.config/skillshare/agents/      # Global mode
.skillshare/agents/               # Project mode
```

第一次新增 agent 時會建立目錄。 要變更預設目錄 `~/.config/skillshare/agents/`，請修改全域 `config.yaml` 裡的 `sources.agents`。這個值優先於 `agents_source`。 專案預設使用 `.skillshare/agents/`，可在 `.skillshare/config.yaml` 中修改 `sources.agents`。

### Agent 檔案格式

每個 agent 都是一個帶有 frontmatter 的單一 Markdown 檔案：

```markdown title="~/.config/skillshare/agents/reviewer.md"
---
name: reviewer
description: Reviews pull requests for security and style issues.
---

# Reviewer

Instructions for the AI agent...
```

Agent 檔名只能使用 `a-z`、`0-9`、`_`、`-`、`.`。與 skills 不同，agents 是**單一檔案** — 它們不包含子目錄。

完整的檔案格式與探索規則請見 [Agents](/docs/understand/agents)。

### .agentignore（選用）

將 agents 排除在 sync 之外。位於 agents source 根目錄：

```text title="~/.config/skillshare/agents/.agentignore"
# 隱藏草稿
draft-*

# 停用特定 agent
experimental-reviewer.md
```

採用 [gitignore 語法](https://git-scm.com/docs/gitignore)。與 `.skillignore` 相同的規則語法皆適用（`*`、`**`、`!negation`、`#` 註解等）。被停用的 agents 仍會留在 source 目錄中，但不會出現在 sync 結果裡。

`skillshare disable <agent>` 與 `skillshare enable <agent>` 會自動新增/移除對應項目。

### .agentignore.local（選用）

一個本機專用的覆寫檔案（模式與 `.skillignore.local` 相同）。放在 `.agentignore` 旁邊。規則會附加在 `.agentignore` 之後，因此 `!negation` 規則可以重新啟用基礎檔案停用的 agent。不應被 commit 進版本控制。

---

## 備份目錄

### 位置

```
~/.local/share/skillshare/backups/
```

### 結構

```
backups/
└── <timestamp>/             # YYYY-MM-DD_HH-MM-SS
    ├── claude/              # target 的備份
    │   ├── skill-a/
    │   └── skill-b/
    └── cursor/
        └── ...
```

備份會在以下情況自動建立：
- `sync` 與 `target remove` 執行之前自動建立
- 透過 `skillshare backup` 手動建立

---

## Trash 目錄

### 位置

```
~/.local/share/skillshare/trash/
```

**Project mode：**
```
<project>/.skillshare/trash/
```

### 結構

```
trash/
└── <skill-name>_<timestamp>/    # skill-name_YYYY-MM-DD_HH-MM-SS
    ├── SKILL.md
    └── ...                      # 所有原始檔案皆保留
```

被丟進垃圾桶的 skills 會：
- 由 `skillshare uninstall` 建立
- 保留 7 天，之後自動清除
- 以原本的 skill 名稱加上時間戳記命名
- 若原本屬於某個群組，則保存在以該群組命名的資料夾中；群組名稱本身以同樣格式的時間戳記結尾時，該資料夾名稱結尾會加上 `.skillshare-group`

---

## Log 目錄

### 位置

```
~/.local/state/skillshare/logs/
```

**Project mode：**
```
<project>/.skillshare/logs/
```

---

## Target 目錄

Targets 是 AI CLI 的 skill 目錄。Sync 之後，它們會包含指向 source 的 symlinks（或副本）。

### Merge mode

每個 skill 各自被 symlink。一份 manifest 會追蹤受管理的 skills，供孤兒清理使用：
```
~/.claude/skills/
├── my-skill -> ~/.config/skillshare/skills/my-skill
├── code-review -> ~/.config/skillshare/skills/code-review
├── local-only/              # 未被 symlink（使用者自建，會被保留）
└── .skillshare-manifest.json  # 追蹤受管理的 skills
```

### Copy mode

每個 skill 都以真實檔案的形式複製。Manifest 會追蹤 checksum 以支援增量 sync：
```
~/.cursor/skills/
├── my-skill/                  # 真實檔案（從 source 複製而來）
├── code-review/               # 真實檔案
├── local-only/                # 使用者自建，會被保留
└── .skillshare-manifest.json  # 追蹤受管理的 skills 與 checksum
```

### Symlink mode

整個目錄都被 symlink：
```
~/.claude/skills -> ~/.config/skillshare/skills/
```

### 以副本取代檔案連結（Windows） {#copies-in-place-of-file-links-windows}

在沒有開啟開發人員模式的 Windows 上，agent targets 以及 `merge` 模式的目錄型 extras 會拿到副本，而不是檔案連結。Target 目錄中會有一個 `.skillshare-manifest.json`，記錄每份副本的 checksum，讓之後的 sync 可以更新或清理它們，並保留你自己的檔案：
```
~/.claude/agents/
├── reviewer.md                # source agent 的副本
├── local-agent.md             # 使用者自建，會被保留
└── .skillshare-manifest.json  # 追蹤複製的 agents 與 checksum
```

單一檔案 extra（例如共用 `AGENTS.md`）則會把它的副本記錄在 skillshare 的 [extras 備份資料夾](../commands/extras.md#single-file-extras)，而不是 target 目錄中。

---

## Tracked Repositories

Tracked repos（以 `--track` 安裝）會保留 git 歷史紀錄：

```
_team-skills/
├── .git/                    # Git 保留
├── frontend/
│   └── ui/
│       └── SKILL.md
└── backend/
    └── api/
        └── SKILL.md
```

### 命名慣例

- `_` 前綴：tracked repository 使用（只有前綴不會讓資料夾成為 tracked repository）
- 扁平化名稱中的 `__`：路徑分隔符

**在 source 中：**
```
_team-skills/frontend/ui/SKILL.md
```

**在 target 中（扁平化後）：**
```
_team-skills__frontend__ui/SKILL.md
```

---

## 平台差異

:::tip XDG Base Directory
skillshare 遵循 XDG Base Directory Specification。可用 `XDG_CONFIG_HOME`、`XDG_DATA_HOME`、`XDG_STATE_HOME` 與 `XDG_CACHE_HOME` 覆寫基礎目錄。

詳見 [Environment Variables](./environment-variables.md#xdg_config_home)。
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
| 專案註冊及鎖定 | `~/.local/state/skillshare/projects/` |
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
| 專案註冊及鎖定 | `%LOCALAPPDATA%\skillshare\state\projects\` |
| Version cache | `%AppData%\skillshare\version-check.json` |
| UI cache | `%AppData%\skillshare\ui\{version}\` |
| Link type | 資料夾用 NTFS Junctions；單一檔案用 symlinks（需要開發人員模式，否則改為複製） |

## XDG Base Directory 配置

skillshare 在 Unix 系統上遵循 [XDG Base Directory Specification](https://specifications.freedesktop.org/basedir/latest/)：

| XDG Variable | Default Path | skillshare Uses For |
|-------------|-------------|---------------------|
| `XDG_CONFIG_HOME` | `~/.config` | `skillshare/config.yaml`、`skillshare/skills/`（包含 `.metadata.json`）、`skillshare/agents/` |
| `XDG_DATA_HOME` | `~/.local/share` | `skillshare/backups/`、`skillshare/trash/` |
| `XDG_STATE_HOME` | `~/.local/state` | `skillshare/logs/`, `skillshare/projects/` |
| `XDG_CACHE_HOME` | `~/.cache` | `skillshare/ui/`（已下載的 web dashboard） |

### Windows 路徑

| Purpose | Path |
|---------|------|
| Config + Skills | `%AppData%\skillshare\` |
| Data（backups、trash） | `%AppData%\skillshare\` |
| State（logs） | `%AppData%\skillshare\` |
| 專案註冊及鎖定 | `%LOCALAPPDATA%\skillshare\state\projects\` |
| Cache（UI） | `%AppData%\skillshare\` |

### 遷移說明

如果是從 XDG 拆分之前的版本升級，skillshare 會在第一次執行時自動將資料從舊位置（`~/.config/skillshare/`）遷移到正確的 XDG 目錄。

---

## 相關文件

- [Configuration](/docs/reference/targets/configuration) — 設定檔細節
- [Skill Format](/docs/understand/skill-format) — SKILL.md 格式
- [Agents](/docs/understand/agents) — Agent 檔案格式與探索規則
- [Tracked Repositories](/docs/understand/tracked-repositories) — Tracked repos
