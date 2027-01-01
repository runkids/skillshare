---
sidebar_position: 6
---

# Agents

與 skills 並行管理的單一檔案 `.md` 資源 — 相同的 sync、audit 與生命週期，但形式不同。

:::tip 這什麼時候重要？
部分 AI CLI（Claude Code、Cursor、OpenCode、Augment、Copilot CLI、Droid、Junie、Muse Code，以及透過擴充功能支援的 Pi）會區分**skills**（含 `SKILL.md` 的目錄）與**agents**（獨立的 `.md` 檔案）。如果你的 targets 支援 agents，skillshare 就能從單一 source of truth 同時管理兩者。
:::

## Skills vs Agents

| | Skill | Agent |
|---|---|---|
| **形式** | 包含 `SKILL.md` 及選用檔案的目錄 | 單一 `.md` 檔案 |
| **名稱解析** | `SKILL.md` frontmatter 的 `name` 欄位 | 檔名（例如 `tutor.md` = "tutor"），可用 frontmatter 的 `name` 覆寫 |
| **Source 目錄** | `~/.config/skillshare/skills/` | `~/.config/skillshare/agents/`（可透過 `sources.agents` 自訂） |
| **Project source** | `.skillshare/skills/` | `.skillshare/agents/` |
| **Ignore 檔案** | `.skillignore` | `.agentignore` |
| **Sync 單位** | 目錄 symlink（merge）、整個目錄 symlink（symlink）、目錄複製（copy） | 檔案 symlink（merge）、整個目錄 symlink（symlink）、檔案複製（copy） |
| **巢狀支援** | `path/to/skill` 攤平為 `path__to__skill` | `dir/file.md` 攤平為 `dir__file.md` |
| **追蹤** | 支援 | 支援 |
| **稽核** | 支援 | 支援 |
| **收集** | 支援 | 支援 |

---

## 目錄結構

### Global

```
~/.config/skillshare/
├── skills/              # Skill source (directories)
│   ├── my-skill/
│   │   └── SKILL.md
│   └── .skillignore
├── agents/              # Agent source (files)
│   ├── tutor.md
│   ├── reviewer.md
│   └── .agentignore
└── config.yaml
```

### Project

```
.skillshare/
├── skills/
│   └── api-conventions/
│       └── SKILL.md
├── agents/
│   ├── onboarding.md
│   └── .agentignore
└── config.yaml
```

### 自訂 Source 目錄

在 global mode 中，agent source 預設為 `~/.config/skillshare/agents/`。若要使用自訂位置，在 `config.yaml` 中設定 `sources.agents`：

```yaml
sources:
  agents: ~/my-agents
```

在全域模式下，如果 `sources` 覆蓋舊欄位，`skillshare doctor` 會發出警告。請更新巢狀設定值並移除多餘的舊欄位。 (`sources.agents` → `agents_source`)

專案預設使用 `.skillshare/agents/`，可在 `.skillshare/config.yaml` 中修改 `sources.agents`。

詳見 [Configuration — sources.agents](/docs/reference/targets/configuration#agents-source)。

---

## Agent 檔案格式 {#agent-file-format}

一個 agent 就是一個純 `.md` 檔案。Frontmatter 是選用的：

```markdown
---
name: math-tutor
description: Helps with math problems step by step
targets: [claude, cursor]   # optional — only sync to these targets
---

# Math Tutor

You are a patient math tutor. Walk through problems step by step.
```

**每個 agent 各自的 targets：** 選用的 `targets` 名稱或清單可將某個 agent 限制在列出的 targets 中（例如 `claude-code` 這類別名也會比對到 `claude`）。工具名稱也會比對到用 `--agent` 為該工具新增的帳號，例如 `claude-work`；要把某個 agent 限定在特定帳號，請寫該帳號 target 的名稱。其他 target 只有在目前同步的模式（project 或 global）下，預設 agents 資料夾與列出的 target 相同時才會符合；僅 skills 資料夾相同不算。省略此欄位則會同步到所有地方。其他 frontmatter 欄位會原樣傳遞 — skillshare 不會在工具之間轉譯這些欄位，除非該 target 使用了 [extension](#extensions)，因此為某個 harness 撰寫的 agent，另一個工具未必能理解。可利用 `targets` 讓同一個 agent 針對不同 harness 各自保留一份變體並存（例如 `reviewer.md` 搭配 `targets: claude`，以及 `reviewer-opencode.md` 搭配 `targets: [opencode]`）。

**命名規則：**
- 檔名決定 agent 名稱：`tutor.md` = "tutor"
- YAML frontmatter 中選用的 `name` 欄位會覆寫檔名
- 檔名必須以字母或數字開頭，只能包含 `a-z`、`A-Z`、`0-9`、`_`、`-`、`.`
- 名稱長度上限：128 字元

**慣例排除項目** — 這些檔名在探索時一律會被略過：
`README.md`、`CHANGELOG.md`、`LICENSE.md`、`HISTORY.md`、`SECURITY.md`、`SKILL.md`

---

## 支援的 Targets {#supported-targets}

只有定義了 `agents` 路徑的 targets 才會收到 agent sync。目前支援：

| Target | Global agents 路徑 | Project agents 路徑 |
|--------|-------------------|---------------------|
| `claude` | `~/.claude/agents` | `.claude/agents` |
| `cursor` | `~/.cursor/agents` | `.cursor/agents` |
| `opencode` | `~/.config/opencode/agents` | `.opencode/agents` |
| `augment` | `~/.augment/agents` | `.augment/agents` |
| `copilot` | `~/.copilot/agents` | `.github/agents` |
| `droid` | `~/.factory/droids` | `.factory/droids` |
| `junie` | `~/.junie/agents` | `.junie/agents` |
| `muse` | `~/.config/muse/agents` | `.agents/agents` |
| `pi` | — | `.pi/agents` |

設定 `XDG_CONFIG_HOME` 或 `OPENCODE_CONFIG_DIR` 這類工具自己的資料夾變數後，上面部分 `~/.config` 路徑（例如 OpenCode 的）會移動；參見 [`~/.config` 底下的 Targets](../reference/targets/supported-targets.md#targets-under-config)。

Pi 需要 [pi-subagents](https://github.com/nicobailon/pi-subagents/blob/f8248a7d0851df3dec8313764bd0be89d261003d/docs/agents.md#L19-L34) 等擴充套件才能載入 agent 檔案。無論是否安裝擴充套件，Skillshare 都會同步檔案。此擴充套件不會載入未受信任專案中的 agent。

沒有 `agents` 項目的 targets（佔多數）只會收到 skills。

---

## Sync 行為

Agent sync 支援全部三種模式，與 skills 相同：

| 模式 | 行為 |
|------|------|
| **merge**（預設） | 逐檔 symlink。Target 中你自己的 agent 檔案，以及指向其他位置檔案的連結，都會被保留。在沒有開啟開發人員模式的 Windows 上，agents 會改為複製，並像連結一樣持續更新與清理（[詳情](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)）。 |
| **symlink** | 整個 agents 目錄整包 symlink。 |
| **copy** | Agent 檔案以真實檔案複製。Target 中你自己的 agent 檔案，以及指向其他位置檔案的連結，都會被保留。 |

如果你自己的檔案，或指向 agents source 以外的連結，已經用了某個 agent 的名稱，sync 會保留它，並以 `kept local agents` 回報。執行 `skillshare sync agents --force` 可以取代它。如果占用名稱的是有內容的資料夾，即使加上 `--force` 也會保留，請先把它移走。在 symlink mode 下，指向另一個 agents 資料夾的連結同樣會保留，並以 `kept the agents folder as it is` 回報。所指檔案已不存在的連結會被取代。如果 agents source 移到新資料夾（例如改了 `sources.agents`），而舊資料夾還留著，指向舊資料夾的連結也會視為你自己的，這時請執行一次 `sync agents --force`。[Extension](/docs/understand/agents#extensions) 則不同：轉換 agent 時，它會覆寫與輸出同名的內容。

```bash
# Sync skills, agents, extras, MCP, and hooks
skillshare sync --all

# Sync agents only
skillshare sync agents
```

孤兒清理的運作方式相同 — 找不到對應 source 的失效 symlink 或已複製檔案，會被自動清除，除非其 [source 資料夾是空的](/docs/reference/targets/configuration#empty-source-folders)。

### 使用 extension 轉換 agents {#extensions}

工具之間對 agent frontmatter 的認知並不一致，有些甚至完全不讀取 Markdown。在 target 的 `agents` 區塊設定 `extension`，就能在同步時讓每個 agent 都跑過一個 transform 腳本：

```yaml
targets:
  opencode:
    agents:
      extension: opencode-agents   # implies mode: copy
  codex:
    skills:
      path: ~/.codex/skills
    agents:
      path: ~/.codex/agents
      extension: codex-agents      # tutor.md → tutor.toml
```

- `extension` 隱含 `copy` 模式。在帶有 `extension` 的 target 上同時設定 `mode: merge` 或 `mode: symlink` 會是錯誤。
- Extension 與 extras 使用的是同一套：單純的名稱會在 `~/.config/skillshare/extensions/` 底下解析（project mode 為 `.skillshare/extensions/`），路徑則直接使用。腳本規格請參閱 [Extension transforms](/docs/reference/commands/extras#extension-transforms)。
- 當 extension 變更了副檔名，孤兒清理會跟著新名稱走，因此一旦 target 拿到 `tutor.toml`，殘留的 `tutor.md` 複本就會被移除。
- 失敗的 agent 會被回報且不會寫入；其他 agents 仍會照常同步。記錄在 `.skillshare-manifest.json` 中的先前轉換結果，以及 merge 模式留下的指向 agents source 的連結會被移除。其他檔案會保留，例如你自己撰寫或修改過的檔案，或由不做記錄的舊版本產生的轉換結果。

網頁儀表板可從該 target 的 **Agents** 分頁設定此項。

若 Agent 的 `tools` 是文字或清單（例如 `tools: Read, Grep`），OpenCode 可能無法啟動。未設定擴充時，merge 和 copy 會顯示警告，並略過該 Agent 對 OpenCode 的同步。`tools` 是對應表或未設定的 Agent 仍會同步。symlink 模式會保持整個資料夾不變。若現有連結已包含不相容的檔案，請改用 merge 或 copy 後再次同步。

**`opencode-agents`** 會把 Claude 風格的 agents 轉成 [OpenCode](https://opencode.ai/docs/agents/) 格式。它只保留 OpenCode 文件列出的欄位（`description`、`mode`、`model`、`temperature`、`top_p`、`steps`、`permission`、`hidden`、`color`、`prompt`），缺少 `mode` 時補上 `mode: subagent`。不是 `provider/model-id` 格式的 `model`，以及 OpenCode 不接受的 `color`（例如 Claude 的 `blue`）會被丟掉。OpenCode v2 會忽略主題色名稱，請使用加上引號的 6 位十六進位色碼。OpenCode v1 接受加上引號的 6 位十六進位值（`"#FF5733"`）或主題顏色（`primary`、`secondary`、`accent`、`success`、`warning`、`error`、`info`）。缺少 `description` 則會失敗。設定了 Claude `tools:`、`disallowedTools:` 或 `permissionMode:` 的 agent 會直接失敗而不是用猜的：請另寫一份使用 `permission:` 並加上 `targets: [opencode]` 的 OpenCode 版本。

---

## Collect 行為

Agent collect 使用與 skill collect 相同的 CLI 介面，但作用於 `.md` agent 檔案：

```bash
# Global
skillshare collect agents claude
skillshare collect agents --all
skillshare collect agents claude --dry-run
skillshare collect agents claude --json

# Project
skillshare collect -p agents claude
skillshare collect -p agents --all
skillshare collect -p agents --json
```

規則：

- 預設會略過已存在的 source agents
- 使用 `--force` 覆寫已存在的 source agents
- `--json` 會跳過確認提示；source 中已存在的 agent 仍需要 `--force` 才會覆寫
- 在 `.agentignore` 或 `.agentignore.local` 中[已停用](#agentignore)的 agents 不會被 collect，即使使用 `--force`
- 具有 agent [extension](#extensions) 的 targets 存放的是轉換後的檔案，因此永遠不會被 collect：`--all` 會略過它們，而指名其中一個則會是錯誤

---

## `.agentignore`

運作方式與 `.skillignore` 完全相同 — 以 gitignore 風格的模式，將 agents 排除在 sync 之外。`list` 和儀表板仍會把被忽略的 agents 顯示為已停用，包括 `archive/` 這類被忽略資料夾中的所有 agents。

| 範圍 | 路徑 |
|-------|------|
| Global | `~/.config/skillshare/agents/.agentignore` |
| Project | `.skillshare/agents/.agentignore` |

範例：

```gitignore
# Disable draft agents
draft-*
# Disable a specific agent
experimental-reviewer.md
```

使用 `enable`/`disable` 搭配 `--kind agent` 來管理項目：

```bash
skillshare disable --kind agent draft-reviewer
skillshare enable --kind agent draft-reviewer
```

---

## 從 Repo 安裝 Agents

安裝一個 repository 時，skillshare 會自動偵測 agents：

1. 尋找 repo 中的 `agents/` 慣例目錄 — 其中的 `.md` 檔案（排除慣例排除項目）會被視為 agent 候選項目
2. 若 repo 同時有 `skills/` 和 `agents/`，兩者都會被安裝
3. 若 repo 只有 `agents/`（沒有 `SKILL.md` 標記），會安裝 agents
4. 若 repo 沒有 `skills/`、沒有 `agents/` 目錄，但根目錄有零散的 `.md` 檔案 — 會被視為 agents（純 agent repo）

### 明確的旗標

```bash
# Install only agents from a repo
skillshare install github.com/user/repo --kind agent

# Install specific agents by name (-a shorthand)
skillshare install github.com/user/repo -a tutor,reviewer

# 同樣的旗標也能從本機資料夾中選取
skillshare install ./my-pack -a tutor

# Install specific skills by name (unchanged)
skillshare install github.com/user/repo -s my-skill
```

---

## CLI 指令

要將範圍限定在 agents，大多數指令接受 `agents` 位置參數；`install`、`enable` 和 `disable` 使用 `--kind agent`：

| 指令 | 範例 | 作用 |
|---------|---------|--------------|
| `list agents` | `skillshare list agents` | 列出 source 中的 agents |
| `check agents` | `skillshare check agents` | 檢查 agent 完整性與更新狀態 |
| `audit agents` | `skillshare audit agents` | 對 agents 進行安全掃描 |
| `sync agents` | `skillshare sync agents` | 只同步 agents 到 targets |
| `collect agents` | `skillshare collect agents claude` | 把本機 target agents 收集回 source |
| `update agents` | `skillshare update agents --all` | 更新 tracked agent repos 與 metadata-backed agents |
| `enable --kind agent` | `skillshare enable --kind agent tutor` | 重新啟用已停用的 agent |
| `disable --kind agent` | `skillshare disable --kind agent tutor` | 透過 `.agentignore` 停用一個 agent |
| `install --kind agent` | `skillshare install repo --kind agent` | 只從 repo 安裝 agents |
| `install -a` | `skillshare install repo -a tutor` | 依名稱安裝特定的 agent |

若不加 kind 篩選，接受位置 kind 參數的指令（`list`、`check`、`audit`、`sync`、`collect`、`update`）預設僅針對 **skills** —— 對 `list`、`check`、`trash` 或 `backup` 傳入 `--all` 可同時涵蓋 skills 與 agents，而 `sync --all` 會同步 skills、agents、extras、MCP 與 hooks（plugins 還需加上 `--plugins`）。相較之下，`install` 會自動偵測 skills 與 agents，而 `enable`/`disable` 在省略 `--kind` 時會同時比對兩者。

---

## 資料流

```mermaid
flowchart TD
    SRC["Agent Source<br/>~/.config/skillshare/agents/"]
    DISC["AgentKind.Discover()<br/>Scan .md files, apply .agentignore"]
    SYNC["SyncAgents()<br/>merge / symlink / copy"]
    TGT_CLAUDE["~/.claude/agents/"]
    TGT_CURSOR["~/.cursor/agents/"]
    TGT_OC["~/.config/opencode/agents/"]
    PRUNE["PruneOrphanAgentLinks()<br/>Remove stale symlinks"]

    SRC --> DISC
    DISC --> SYNC
    SYNC --> TGT_CLAUDE
    SYNC --> TGT_CURSOR
    SYNC --> TGT_OC
    SYNC --> PRUNE
```

---

## Project Mode

Agents 在 project mode 中的運作方式與 skills 相同：

```bash
# Initialize project (.skillshare/agents/ is created with the first agent)
skillshare init -p

# Install agents into project
skillshare install github.com/user/repo --kind agent -p

# Update project agents in place
skillshare update agents --all -p

# Sync project agents
skillshare sync agents -p
```

Project agent source：`.skillshare/agents/`

### 與團隊共享專案 agents {#share-project-agents}

提交 `.skillshare/`。其中有兩個檔案描述已安裝的 agents，兩者都由 skillshare 寫入：

- `.skillshare/config.yaml` 在 `agents:` 下列出每個已安裝的 agent 及其來源。
- `.skillshare/agents.lock.json` 記錄每個 agent 的版本。它與只存放 skills 的 `skills.lock.json` 分開。

```yaml
agents:
  - name: reviewer
    source: github.com/user/repo/agents/reviewer.md
  - name: _team-agents
    source: github.com/team/agents
    tracked: true
```

隊友 clone 專案之後會取得的內容：

| Agent | 隨 Git 取得 | `skillshare install -p` |
|-------|----------------|-------------------------|
| 你自己的 `.md` 檔案 | 是 | 沒有事情要做；它不在清單中 |
| 已安裝的 agent | 是 | 只有檔案缺少時才安裝。`check agents -p` 與 `update agents --all -p` 可用 |
| Tracked agent repo | 否，它有一行 `.gitignore` | 依鎖定的 commit clone，或把已安裝的 clone 移到該 commit |

`update agents --all -p` 會移動鎖定的版本，`uninstall agents -p` 會移除項目與版本。團隊對已安裝 agent 所做的編輯會保留：`update` 不會動該檔案，加上 `--merge` 會把 upstream 的變更合併進去。儀表板的 Force 則會覆蓋編輯。

從你機器上的絕對路徑安裝的 agent 不會列出，因為隊友沒有那個資料夾。

隊友移除某個 agent repo 後，你的副本會一直保留到你解除安裝為止。`install -p` 會指出它的名稱，且不會再把它列回去。

:::note 同時與 v0.38.10 或更早版本一起使用的專案
那些版本不認得 `agents:`，每次儲存 `config.yaml` 時都會丟掉這份清單。當整份清單不見時，`skillshare install -p` 與 `skillshare update agents --all -p` 會根據 `agents.lock.json`、`.skillshare/agents/.gitignore` 與 agent 檔案重新寫入，並告知你。沒有任何地方記錄來源的 repo 則只會指出名稱：請從它的來源重新安裝，或用 `skillshare uninstall agents <name> -p` 移除。
:::

在 global mode 中，`skillshare install -g` 會安裝已記錄但缺少的 agents 與 tracked agent repo：請見 [Install from Config](/docs/reference/commands/install#install-from-config-no-arguments)。
