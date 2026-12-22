---
sidebar_position: 4
---

# analyze

分析每個 target 的 skill 在 context window 用量與 skill 品質。

```bash
skillshare analyze                    # 互動式 TUI（預設）
skillshare analyze claude             # 單一 target 的詳細資訊
skillshare analyze --verbose          # 最大的前 10 個 description
skillshare analyze --json             # 機器可讀輸出
skillshare analyze -p                 # Project mode
```

## When to Use

### Optimize Context Budget

找出哪些 skill 消耗最多 context window token：

```bash
skillshare analyze           # 互動式瀏覽所有 target
```

### Compare Across Targets

查看不同 target 之間 context 用量的差異（例如 Claude vs Cursor）：

```bash
skillshare analyze           # 在 TUI 中按 Tab 切換 target
```

### Check Skill Quality

找出欄位缺漏、description 過短，或沒有觸發詞句的 skill：

```bash
skillshare analyze           # Lint 圖示（✗/⚠）會顯示在 TUI 中
```

### Find Skills You Never Use

查看過去 30 天內哪些 skill 被載入過，哪些只是佔用 context：

```bash
skillshare analyze claude --no-tui    # 有多少 skill 沒有人載入過
```

### CI/Scripting

取得機器可讀的 context 指標與 lint 結果：

```bash
skillshare analyze --json | jq '.targets[].always_loaded.estimated_tokens'
skillshare analyze --json | jq '.targets[].skills[] | select(.lint_issues | length > 0)'
skillshare analyze --fail-on error      # exit 1 when a skill has a lint error
```

## What It Does

`analyze` 會為每個 skill 計算兩層 context 成本：

1. **一律載入（Always loaded）** — 來自 SKILL.md frontmatter 的 `name + description`（每次請求都會載入 context，用於 skill 比對）
2. **依需求載入（On-demand）** — frontmatter 之後的 skill 內文（只有在該 skill 被觸發時才會載入）

token 估算採用 `chars / 4` 作為近似值。

每個 target 都依照工具實際看到的內容計算：

- **merge / copy 模式**：通過 target 的 include/exclude 與 `targets:` 篩選的 source skills，扣掉 `.skillignore` 停用的項目，再加上原本就放在 target 資料夾、並非來自 source 的 skills（JSON 中標為 `local`）。target 裡的隱藏資料夾不列入，因為 agent 載入 skills 時也會略過它們，例如 Claude Code 放在 `.trash` 的舊副本。skillshare 管理的副本，以及 Codex 在 `~/.codex/skills` 安裝內建 skills 的 `.system` 資料夾，仍然列入。在 Claude target 上，Claude Code 從 claude.ai 同步到 `synced/<id>/skill-creator` 的 skill，在文字輸出與 dashboard 中顯示為 `skill-creator (claude.ai)`。JSON 保留完整的 `name`。
- **symlink 模式**：整個 source 資料夾，包含被 `.skillignore` 排除的 skills（JSON 中標為 `disabled`），因為 symlink 本來就會讓工具看到它們。

### Skill Quality Lint

除了 token 分析之外，`analyze` 還會對每個 skill 執行內建的 lint 引擎。Lint 規則會檢查 SKILL.md 的結構與 description 品質，並直接在 TUI 與 JSON 輸出中呈現問題。

| Rule | Severity | What it checks |
|------|----------|----------------|
| `missing-name` | error | `name` 欄位為空或缺漏 |
| `missing-description` | error | `description` 欄位為空或缺漏 |
| `empty-body` | error | Skill 內文（frontmatter 之後）為空 |
| `description-too-short` | warning | Description 少於 50 個字元 |
| `description-too-long` | warning | Description 超過 1024 個字元的目標上限 |
| `description-near-limit` | warning | Description 介於 900–1024 個字元之間 |
| `body-too-long` | warning | Skill 內文（front matter 之後）超過 500 行；請把細節移到 reference 檔案 |
| `no-trigger-phrase` | warning | Description 缺少觸發詞句（例如「Use when…」） |
| `unreadable-skill-file` | error | 無法讀取 SKILL.md（例如連結失效） |
| `description-over-token-budget` | warning | name 與 description 超過約 300 個估算 token |
| `body-over-token-budget` | warning | Skill 內文超過約 5000 個估算 token（Agent Skills 規範建議的上限） |
| `hidden-files` | warning | Skill 資料夾頂層有以點開頭的檔案或資料夾（git 的檔案、`.skillignore`、`.DS_Store` 等系統中繼資料檔案，以及設定中 `ignore:` 規則排除在同步之外的檔案除外） |
| `symlinks` | warning | Skill 資料夾頂層有連結；複製或安裝到別處後可能無法解析 |

在 TUI 中，有 lint 問題的 skill 名稱旁會顯示 ✗（error）或 ⚠（warning）圖示。詳細資訊面板包含一個 **Quality** 區塊，列出所有發現的問題。

### Skill Usage {#skill-usage}

對 Claude Code、Codex、Pi 與 Oh My Pi（OMP）的 target，`analyze` 還會顯示每個 skill 在過去 30 天內被載入的次數。description 每次對話都會載入、卻從來沒被使用的 skill，是 target 超過 context 預算時第一個該停用的對象。

這些次數來自這些工具原本就存在這台電腦上的 session 記錄：

| Tool | Logs read | What counts as a use |
|------|-----------|----------------------|
| Claude Code | `~/.claude/projects/` | Claude 載入該 skill，或你輸入 `/skill-name`。兩者分開計算 |
| Codex | `~/.codex/sessions/` | Codex 讀取該 skill 的 `SKILL.md` |
| Pi | `~/.pi/agent/sessions/`，以及 `PI_CODING_AGENT_SESSION_DIR` 指向的資料夾（未設定時為 Pi 全域 `settings.json` 中絕對路徑或以 `~` 開頭的 `sessionDir`） | Pi 讀取該 skill 的 `SKILL.md` |
| Oh My Pi | `~/.omp/agent/sessions/`，或 `PI_CODING_AGENT_DIR` 指向的資料夾 | OMP 讀取 `skill://<name>`，或該 skill 的 `SKILL.md`。subagent 的 session 也會計入 |

`analyze` 只會讀取這些記錄。它不安裝任何 hook、不更動工具的任何檔案，也不會把任何資料傳到任何地方：它會把記錄檔的檔名，以及在其中找到的 skill 資料夾與時間，存在 skillshare 的快取資料夾（`usage/`），所以下一次執行只讀取有變動的記錄。這個資料夾可以放心刪除。第二個帳號的 target 會讀取它自己設定目錄中的記錄。

解讀數字時要知道的事：

- 一次使用會算在載入該 skill 的資料夾所屬的 target 上，所以 project target 計算的是從該 project 的 skill 資料夾載入的次數，其餘的算在 global target 上。一次載入可能同時算在不只一個 target 上。Codex 記錄的是 skill 實際所在的資料夾，而不是 target 的資料夾，所以連到同一個 source 的兩個 Codex target 都會計入它；共用同一個資料夾的 target，例如 `codex` 與 `universal`（兩者都是 `~/.agents/skills`），也都會計入從該資料夾載入的次數。每個這樣的 target 會在 **Also counted for** 下列出其他的 target，終端機 UI 中該 skill 的詳細資訊與儀表板表格下方的說明也一樣；把它們的次數相加，這些載入就會被重複計算。
- 工具本身沒有可讀記錄的 target，例如 `universal`（`~/.agents/skills`），會顯示上述工具中讀取其資料夾的那些載入：Codex、Pi 與 OMP 會讀取 `~/.agents/skills`，Claude Code 不會。這些工具的第二個帳號若設定成自己的 target，它的記錄也會計入。同樣讀取該資料夾的其他工具（例如 Cursor）沒有 `analyze` 能讀取的記錄，所以它們的載入不會被計入，只有它們在用的 skill 會顯示為未使用。這類 target 不區分 `by_user` 與 `by_agent`，它的未使用那一行會列出讀了哪些工具的記錄（`from omp, pi logs`）。在儀表板的 **Context** 頁面，表格下方的說明會顯示這些工具的圖示。
- 記錄只能回溯到工具保留的範圍。Claude Code 預設會在 30 天後刪除對話記錄。
- 用 `--session-dir`，或用相對路徑、專案層級 `sessionDir` 儲存的 Pi session，Skillshare 無從得知這些資料夾，因此不會讀取。
- 過去 30 天內沒有任何 session 的 target 完全不會顯示用量，因為「沒有資料」不等於「沒有使用」。上述工具都不讀取的 target（例如 Cursor 的 `~/.cursor/skills`），顯示方式與以前相同。
- `analyze` 無法讀取的記錄會視為沒有資料，絕不會讓指令失敗。

在文字輸出中，有未使用 skill 的 target 會多一行，`--verbose` 則會在列出的每個 skill 後加上次數：

```
claude · 16 skills
  Always loaded        ~1,132 tokens
  On-demand max        ~163,826 tokens
  Not used in 30 days  9 skills, ~669 tokens

  Largest descriptions
    browser-agent  ~243 tokens · not used
    code-review    ~37 tokens · 14 uses
```

在 TUI 中，選取 skill 的詳細資訊會多一行 **Used**。在 dashboard 中，Context 頁面會多一個「最近 30 天」欄、未使用 skill 的數量，以及「沒用到」篩選。點選「最近 30 天」可依使用次數排序；點選「按需」可依內文 token 數排序。再次點選同一欄可切換升冪或降冪。依使用次數排序時，沒有使用資料的 skill 固定排在最後。

## Interactive TUI

在 TTY 中，`analyze` 會開啟互動式畫面，一次看一個 target：左側是依 token 用量排序的 skills，右側是選取 skill 的 token 明細、lint 問題與描述。打開 skill 會顯示檔案原文（含 front matter），可以直接對照 lint 問題。按鍵列在畫面底部。使用 `--no-tui` 改印純文字。[共用指令檔](#shared-instruction-files)會在關閉 TUI 後印出。TUI 不會顯示 MCP 工具定義；要看請用 `--no-tui` 或 `--json`。

### Color Coding

token 消耗程度依每個 target 動態計算的百分位門檻分類：

| Color | Meaning |
|-------|---------|
| 🔴 Red | P75 以上（消耗量前 25%） |
| 🟡 Yellow | P25–P75（中間 50%） |
| 🟢 Green | P25 以下（最低 25%） |

## Example Output

### Default (--no-tui)

```
claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Add -v for the 10 largest descriptions
```

### Verbose

```
skillshare analyze --verbose

claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Largest descriptions
    my-big-skill   ~180 tokens
    another-skill  ~120 tokens
    …
```

### 共用指令檔 {#shared-instruction-files}

不加 `--filter` 執行時，還會列出[共用 `AGENTS.md`](/docs/how-to/daily-tasks/sharing-instructions) 檔案的估計 token 數：先列出所有共用檔案，無論是否已接上 target，再列出每個 target 接上的檔案：

```
All shared instruction files
  house     ~412 tokens
  go        ~380 tokens
  notes     ~95 tokens

Shared instruction files
  claude    ~412 tokens
    house   ~412 tokens
    go      ~380 tokens (drift, not in total)
```

target 的合計只計入已同步的檔案，其他檔案會標出狀態。在專案中，透過 import 行、連結或回退讀取 `./AGENTS.md` 的 target 也會包含放在那裡的檔案，兩處都放的檔案只計一次。來源檔無法讀取時，只顯示狀態，不顯示數字。target 自己的指令內容、共用檔案匯入的檔案，以及 rules 資料夾都不計入。加上 target 參數時，只列出該 target 的檔案，即使它沒有 skill。在 global mode 中，沒有自己的 target、而是透過 `universal` 讀取 skills 的工具（例如 Codex），只要接上了共用檔案也會列出，但不能當作 target 參數。

### MCP 工具定義 {#mcp-tool-definitions}

整個 source 的執行（沒有 target 參數，也沒有 `--filter`）還會加入 MCP servers 的工具定義，並依 MCP target 分別計算（即 `mcp.targets` 中的 Agent，例如 `claude`、`codex` 或 `cursor`，與 skill targets 是各自獨立的清單）：

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K

! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
  1 MCP server not counted yet; run skillshare mcp check --live
```

數字來自 [`mcp check --live`](/docs/reference/commands/mcp#probe-servers-live)，它會估算每個 server 的工具名稱、描述與輸入 schema；`analyze` 不會啟動任何 server。尚未被即時檢查計算過的 server 會列為未計算，絕不當成 0。完全沒有計算過時，`analyze` 會印出 `MCP tool definitions have not been counted yet; run skillshare mcp check --live`。每個地方各自成組：全域清單，以及每個 `mcp.projects` 根目錄，該根目錄的群組還包含該 project 沒有關閉的全域 server，因為 Agent 在那裡也會載入它們。工具政策不會套用，所以總數是上限。警告使用 [`context_budget.warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget)。

### Single Target

傳入 target 名稱會自動啟用 verbose 輸出：

```bash
skillshare analyze claude
```

### Filter by Group

```bash
# 查看所有 frontend skill 的總 token 成本
skillshare analyze claude --json --filter frontend

# 預先填入 TUI 中的搜尋框
skillshare analyze --filter marketing
```

## Options

| Flag | Description |
|------|-------------|
| `[target]` | 顯示單一 target 的詳細資訊（會自動啟用 verbose） |
| `--verbose`, `-v` | 顯示每個 target 最大的前 10 個 description |
| `--no-tui` | 停用互動式 TUI，輸出純文字 |
| `--project`, `-p` | 分析 project 層級的 skill（`.skillshare/`） |
| `--global`, `-g` | 分析 global 的 skill（`~/.config/skillshare`） |
| `--filter <text>` | 依名稱／路徑的子字串篩選 skill |
| `--fail-on <severity>` | 有 skill 存在 `error` 或 `warning` 以上等級的 lint 問題時以結束代碼 1 結束；不啟動 TUI |
| `--json` | 以 JSON 輸出（用於腳本／CI） |
| `--help`, `-h` | 顯示說明 |

`--fail-on` 會檢查 source 中所有未被 `.skillignore` 停用的 skill，包含不會同步到任何 target 的 skill。指定 target 參數時檢查該 target 的 skill，`--filter` 可進一步縮小兩者的範圍。純文字輸出會列出導致失敗的問題；使用 `--json` 時輸出不變，只有結束代碼不同。

:::tip Auto-detection
若未指定 `--project` 或 `--global`，skillshare 會自動偵測：如果目前目錄存在 `.skillshare/config.yaml`，就預設為 project mode；否則為 global mode。
:::

## JSON Output

```bash
skillshare analyze --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "skill_count": 7,
      "always_loaded": {
        "chars": 1448,
        "estimated_tokens": 362
      },
      "on_demand_max": {
        "chars": 88,
        "estimated_tokens": 22
      },
      "skills": [
        {
          "name": "my-skill",
          "description_chars": 180,
          "description_tokens": 45,
          "body_chars": 400,
          "body_tokens": 100,
          "usage": {
            "count": 14,
            "by_user": 2,
            "by_agent": 12,
            "last_used": "2026-11-27T08:13:20Z"
          },
          "lint_issues": [
            {
              "rule": "no-trigger-phrase",
              "severity": "warning",
              "category": "format",
              "message": "Description lacks trigger phrases (e.g. 'Use when...'); agents may not know when to invoke this skill"
            }
          ]
        }
      ],
      "usage": {
        "days": 30,
        "who": true,
        "unused_skills": 3,
        "unused_tokens": 410
      }
    }
  ]
}
```

沒有 lint 問題的 skill 會省略 `lint_issues` 欄位。

只有在 target 有[用量資料](#skill-usage)時才會出現 `usage`：在 target 上，它加總過去 `days` 天內沒有使用的 skill，以及這些 skill 一律載入的 token；在每個 skill 上，它提供載入次數，未使用的 skill 為 `count: 0`。`who` 表示這些次數是否區分 `by_user`（你輸入了 skill 的名稱）與 `by_agent`（工具載入了它）；只有 Claude Code 的記錄能區分。對於工具本身不保留記錄的 target（例如 `universal`），`from` 會列出讀了哪些工具的記錄。target 與每個 skill 上的 `shared` 會列出也計入了其中部分相同載入的其他 target。沒有 `usage` 的 target 或 skill 代表沒有資料，這和未使用不同。

不加 `--filter` 執行時還會加入 `instructions`，也就是每個 target 接上的[共用指令檔](#shared-instruction-files)及其 `status`；如果也沒有 target 參數，還會加入列出所有共用檔案的 `instruction_files`。兩者為空時都會省略；來源檔無法讀取的檔案沒有 `estimated_tokens`：

```json
"instructions": [
  {
    "name": "claude",
    "estimated_tokens": 412,
    "files": [
      { "name": "house", "estimated_tokens": 412, "status": "synced" },
      { "name": "go", "estimated_tokens": 380, "status": "drift" }
    ]
  }
],
"instruction_files": [
  { "name": "house", "estimated_tokens": 412 },
  { "name": "go", "estimated_tokens": 380 },
  { "name": "notes", "estimated_tokens": 95 }
]
```

整個 source 的執行還會加入一個 `mcp` 物件；沒有任何 MCP target 收到 server 時會省略：

```json
"mcp": {
  "budget": 30000,
  "groups": [
    {
      "target": "claude", "agent": "claude", "tokens": 6750, "measured": 4,
      "servers": [
        { "name": "github", "tools": 26, "tokens": 3276, "checked": "2026-11-25T08:30:00Z" }
      ]
    }
  ]
}
```

`root`（`mcp.projects` 資料夾）會設在 project 群組上。來自 project 的 server 有 `project`；只有被即時檢查計算過的 server 才有 `checked`，沒有它時 `tokens` 不是實際計數。群組的 `tokens` 是已計算 server 的加總，`measured` 則是這類 server 的數量。

## Project Mode

```bash
skillshare analyze -p                  # project skill 的互動式 TUI
skillshare analyze -p --verbose        # Verbose 文字輸出
skillshare analyze -p claude           # 單一 target 的詳細資訊
skillshare analyze -p --json           # JSON 輸出
```

## Filtering

使用 `--filter` 可以把結果縮小到一部分的 skill。篩選會對 skill 的相對路徑（包含群組目錄）執行不區分大小寫的子字串比對。

舉例來說，如果你用 `--into frontend` 安裝了 skill：
- `--filter frontend` 會比對到 `frontend/` 群組中的所有 skill
- `--filter react` 會比對到路徑中含有「react」的任何 skill

在 TUI 模式中，`--filter` 會預先填入篩選輸入框。你也可以使用 `/` 鍵開始互動式篩選。

在 JSON 模式中，輸出會包含帶有匯總 token 計數的 `filtered_summary`：

```json
{
  "filter": "frontend",
  "matched_count": 5,
  "total_count": 50,
  "filtered_summary": {
    "always_loaded": { "chars": 2400, "tokens": 600 },
    "on_demand": { "chars": 8000, "tokens": 2000 },
    "total": { "chars": 10400, "tokens": 2600 }
  },
  "skills": [...]
}
```

對有[使用資料](#skill-usage)的 target，輸出還會有 `usage`，只統計符合篩選的 skill。

當搜尋或篩選啟用時，Web UI 也會顯示動態的 token 摘要列。

## Budget Warnings

當設定了 `context_budget` 門檻時，只要任何 target 超過該預算，`analyze` 就會顯示警告（MCP 工具定義則看 `warn_mcp_tool_tokens`）。設定細節請參閱 [sync — Context Cost](/docs/reference/commands/sync#context-cost)。

不加 `--filter` 時，文字輸出（`--no-tui`，或沒有終端機時）也會像 [`sync` 一樣](/docs/reference/commands/sync#skill-listing-limits)，在某個 target 的 skill 清單超過其 Agent 自身上限時發出警告，`--json` 則在 `skill_listing` 中列出這些 target。`analyze` 只做比較，絕不寫入 Agent 的設定。TUI 會在按鍵列表上方的提示列中，為目前開啟的 target 顯示這則警告，儀表板的 **Context** 頁面則把它顯示在該 target 的合計上方。

## See Also

- [list](/docs/reference/commands/list) — 查看已安裝的 skill
- [audit](/docs/reference/commands/audit) — 掃描 skill 的安全威脅
- [tui](/docs/reference/commands/tui) — 開關互動式 TUI
