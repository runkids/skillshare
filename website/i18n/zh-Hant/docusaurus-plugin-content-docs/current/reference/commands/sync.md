---
sidebar_position: 2
---

# sync

把 skills 從 source 推送到所有 targets。

MCP 連線設定請用 `skillshare sync mcp`，或用 `skillshare sync --all`
一併包含 skills、agents、extras 與 MCP + hooks。MCP + hooks 同步使用的是條目
所有權與衝突檢查，而非 skill symlinks。見 [mcp](/docs/reference/commands/mcp)。

:::info 為什麼 sync 是獨立指令？
`install` 與 `uninstall` 之類的操作只會修改 source — sync 才會傳播到 targets。這讓你可以批次處理變更、用 `--dry-run` 預覽，並控制 targets 何時更新。見 [Why Sync is a Separate Step](/docs/understand/source-and-targets#why-sync-is-a-separate-step)。
:::

## 代理專用 skill 變體

在 tracked 儲存庫中，只有當相同完整 skill 路徑出現在同一個 `skills/` 上層下至少兩個不同的標準代理目錄時，才會將 `skills/<known-agent>/<skill-path>/SKILL.md` 辨識為代理專用變體。同一代理的多個別名不符合條件；單獨的 `skills/agents/planner` 分類仍是一般 skill。

在 merge/copy mode 中，變體會路由到對應代理，包含別名與帳號 target。共用 skills 資料夾且設定相容的 targets 會選取其代理身分的聯集：Codex 與 `universal` 共用 `~/.agents/skills` 時，會保留 Codex 變體。每個讀取端都看得到這個聯集；不相容的設定仍會產生重疊或衝突診斷。明確的來源本機 target 覆寫與 frontmatter 路由維持優先，忽略規則與 include/exclude 篩選仍會套用。

Source 與儲存庫摘要將每個邏輯 skill 計算一次，另列實體變體，例如 `2 skills, 4 variants`。每個 target 的同步操作仍以實體項目計數。整個資料夾的 symlink mode 會暴露所有變體；`status` 與 `doctor` 會說明限制，並建議使用 merge 或 copy 以自動路由。

## 何時使用

- 在安裝、解除安裝或編輯 skills 後 — 把變更傳播到所有 targets
- 在變更某個 target 的 sync mode 後 — 套用新的 mode
- 定期執行以確保所有 targets 保持同步

## 指令總覽

| 類型 | 指令 | 方向 |
|------|---------|-----------|
| **本地同步** | `sync` / `collect` | Source ↔ Targets |
| **遠端同步** | `push` / `pull` | Source ↔ Git Remote |

- `sync` = 從 Source 分發到 Targets
- `collect` = 從 Targets 收集回 Source
- `push` = 推送到 git remote
- `pull` = 從 git remote 拉取並同步

## 總覽

```mermaid
flowchart TD
    REMOTE["`Remote
(git)`"]
    SOURCE["`SOURCE
~/.config/skillshare/skills/`"]
    CLAUDE["Claude"]
    CURSOR["Cursor"]
    CODEX["Codex"]

    SOURCE -- push --> REMOTE
    REMOTE -- pull --> SOURCE
    SOURCE -- sync --> CLAUDE
    SOURCE -- sync --> CURSOR
    SOURCE -- sync --> CODEX
    CLAUDE -- collect --> SOURCE
    CURSOR -- collect --> SOURCE
    CODEX -- collect --> SOURCE
```

| 指令 | 方向 | 說明 |
|---------|-----------|-------------|
| `sync` | Source → Targets | 把 skills 推送到所有 targets |
| `collect <target>` | Target → Source | 把 skills 從 target 收集回 source |
| `push` | Source → Remote | 提交並推送到 git |
| `pull` | Remote → Source → Targets | 從 git 拉取，然後同步 |

---

## Project Mode

當目前目錄存在 `.skillshare/config.yaml` 時，sync 會自動偵測 project mode：

```bash
cd my-project/
skillshare sync          # 自動偵測為 project mode
skillshare sync -p       # 明確指定 project mode
```

**Project sync** 預設使用 merge mode（逐 skill symlink），但每個 target 都可以透過 `skillshare target <name> --mode copy -p` 設為 copy 或 symlink mode。專案的 skill target 可從 source 重新產生，所以不會備份；agent target 會備份到 `.skillshare/backups/`。

當 sync 接手手動搬移的已宣告 skill 時，只會更新該 skill 的 project 宣告、ignore rule 與既有 lock pin。只有過期的安裝紀錄而沒有搬移時，`config.yaml`、`.gitignore` 和 `skills.lock.json` 不會改變；source 裡其他 remote installs 也不會加入 project 的 `skills:` 清單。

```
.skillshare/skills/                 .claude/skills/
├── my-skill/          ────────►    ├── my-skill/ → (symlink)
├── pdf/               ────────►    ├── pdf/      → (symlink)
└── ...                             └── local/    (preserved)
```

### 預設路徑變更後的清理 {#project-path-cleanup}

Project config 儲存的是 target 名稱而不是路徑，因此每個 target 都會沿用它的內建預設路徑。當某個工具改變了這個預設路徑——例如 goose 與 openhands 改用 `.agents/skills`——skillshare 先前寫進舊目錄的 skills 會留在原地，該工具就會同時讀取兩個位置，把每個 skill 都列出兩次。

Project sync 會把它們清掉。對於每個沒有明確指定 `path:` 的 target，它會檢查該 target 的 runtime 同樣會掃描的目錄，並在其中沒有任何已設定 target 會寫入的目錄裡，移除由 skillshare 建立的條目。你自己建立的資料夾，以及指向專案外部的 symlinks，都不會被動到。從 `.skillshare/config.yaml` 刪掉某個 target，而另一個 target 也會讀它的資料夾時，同樣會執行這項清理：拿掉 `claude`、保留 `goose`，goose 的 sync 就會移除 skillshare 留在 `.claude/skills` 裡的連結。`target remove` 則會把這些連結換成副本，這項清理不會動副本；它會警告哪些 target 仍會讀取它們。

```
  Cleaned 1 leftover skill from .goose/skills: 'goose' also reads that folder; its skills are in .agents/skills
```

為某個 target 明確設定 `path:` 就能讓它排除在這項清理之外；`--dry-run` 只會預覽將被移除的內容，不會實際變更任何東西。

---

## Sync

把 skills 從 source 推送到所有 targets。

```bash
skillshare sync              # 同步 skills 到所有 targets
skillshare sync agents       # 只同步 agents
skillshare sync --all        # 同步 skills + agents + extras + MCP + hooks
skillshare sync --dry-run    # 預覽變更
skillshare sync -n           # 簡寫
skillshare sync --force      # 覆蓋所有受管理的 skills
skillshare sync -f           # 簡寫
```

| 旗標 | 縮寫 | 說明 |
|------|-------|-------------|
| `--all` | | 在 skills 之後也同步 agents、extras 與 MCP + hooks（plugins 僅在加 `--plugins` 時包含） |
| `--dry-run` | `-n` | 預覽變更而不實際寫入 |
| `--force` | `-f` | 不論 checksum 一律覆蓋所有受管理的條目（copy mode），或以 symlink 取代既有目錄（merge mode），並移除[空的 source 資料夾](../targets/configuration.md#empty-source-folders)留在 target 中的內容。agents 和 extras 需要使用 `sync agents --force`、`sync extras --force` 或 `--all` |
| `--json` | | 以 JSON 輸出 |
| `--quiet` | `-q` | 隱藏 token 摘要、預算警告與 agent 待同步提示 |

### JSON 輸出

全域模式會警告 `config.yaml` 中無法辨識的鍵。例如，請將 `targets.claude.skills.excludes` 改成 `targets.claude.skills.exclude`。拼錯的鍵不會生效，同步時仍可能複製或連結原本要排除的技能。頂層的 `warnings` 陣列會列出這些鍵，使用 `--dry-run` 時也一樣。

若找不到已註冊的專案資料夾，全域模式下的 `sync` 和 `sync --all` 會在頂層 `warnings` 陣列中列出略過的專案數量，使用 `--dry-run` 時也一樣。

```bash
skillshare sync --json
```

```json
{
  "targets": 3,
  "linked": 12,
  "local": 2,
  "updated": 0,
  "pruned": 1,
  "ignored_count": 2,
  "ignored_skills": ["_team/vendor/lib", "test-draft"],
  "dry_run": false,
  "duration": "0.234s",
  "warnings": ["source link _dev-skills not followed: target is missing; kept existing target entries, nothing pruned this run"],
  "details": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 8,
      "local": 2,
      "updated": 0,
      "pruned": 1
    },
    {
      "name": "cursor",
      "mode": "merge",
      "linked": 4,
      "local": 0,
      "updated": 0,
      "pruned": 0
    }
  ],
  "context_cost": {
    "groups": [
      {
        "targets": ["claude", "cursor"],
        "always_loaded_tokens": 12400,
        "on_demand_tokens": 58200
      }
    ]
  }
}
```

`ignored_count` 與 `ignored_skills` 欄位顯示被 `.skillignore`（若存在 `.skillignore.local` 也包含在內）排除的 skills。這些是在 discovery 階段就被篩掉的，只會到達 symlink mode 的 target，且仍計入其 `context_cost`。當 `.skillignore.local` 生效時，文字輸出會包含 `.local` 來源提示。pattern 語法見 [.skillignore](/docs/reference/appendix/file-structure#skillignore-optional)。

`warnings` 會在第一層的 source 連結未被跟進時出現（見 [`follow_source_links`](../targets/configuration.md#follow_source_links)），或在 `standard` 或 `prefixed` target 同步的兩個 skill 同名時出現：它們都會改用完整路徑名稱同步，警告會列出它們。若某次執行因連結目標無法使用而保留了 target 項目，會在這裡說明；這種情況下 `pruned` 刻意保持為 `0`。同步前無法備份的 target 也會以 `backup failed for <target>` 列在這裡，清理舊備份失敗時也會列出 `backup cleanup failed`。一般 sync 仍會繼續；使用 `--force` 時，無法備份的 target 不會被改動，並回報為失敗。`sync agents --json` 也會在最上層的 `warnings` 中回報這些情況。

若執行在將 skills 同步到任何 target 之前就停止（例如 skills source 資料夾不存在），最上層的 `error` 會說明原因。在專案中，即使該資料夾不存在，`sync --all --json` 仍會同步 agents，並列在 `agents` 下。

每個 `details` 項目都可以帶有自己的 `warnings`：也就是文字輸出在該 target 下方印出的行，例如不符合任何 skill 的 include 篩選、把 include 篩選選中的 skill 全部排除的 exclude 篩選、無法 prune 的項目，因其中的連結無法跟隨而被 copy mode 略過的 skill，因略過這類 skill 而保留的舊副本，或因為 [source 資料夾是空的或無法讀取](../targets/configuration.md#empty-source-folders)而保留的 skill。

`sync agents --json` 會為每個代理 target 輸出一列，形狀與 `details` 項目相同；該 target 失敗時會填入 `error`。若執行在同步任何 target 之前就停止（例如無法讀取 agents source），會填入最上層的 `error`。`sync --all --json` 會把同樣的列加為 `agents`：

```json
{
  "agents": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 0,
      "local": 0,
      "updated": 0,
      "pruned": 0,
      "warnings": ["claude: agents include filter \"tutr\" matches no agent in the source, so it adds nothing to this target"]
    }
  ],
  "duration": "1ms"
}
```

### 發生了什麼

```mermaid
flowchart TD
    TITLE["skillshare sync"]
    S1["1. Backup targets (in a project, agents only)"]
    S2["2. For each target"]
    MERGE["merge mode"]
    SYMLINK["symlink mode"]
    S3["3. Report results"]
    TITLE --> S1 --> S2
    COPY["copy mode"]
    S2 --> MERGE --> S3
    S2 --> COPY --> S3
    S2 --> SYMLINK --> S3
```

開啟了 [`git_exclude`](./project.md#git-exclude) 的[專案](./project.md)，sync 放入其中的內容還會列入它所在 checkout 的 `.git/info/exclude`。dry run 不會更動該檔案。

### target 失敗時 {#when-a-target-fails}

sync 會執行每個 target，一個 target 失敗不會中斷其他 target。target 在同步出錯時失敗，或在自身設定無效時失敗，例如 skills path 是檔案而不是資料夾，或 `mode` 無法辨識。設定無效的 target 在該次執行中會略過 skills 與 agents。每個失敗的 target 都會被回報（文字輸出為 `✗ <target>  invalid config: …`，`--json` 中為對應 `details` 項目的 `error`），並在其他 target 同步完成後以非零狀態結束。

影響整份設定的問題仍會在任何 target 執行前中止 sync：source 資料夾不存在或無效、全域 `mode` 或 `target_naming` 無效、`git_root` 無效，或 extras 無效。

### 輸出範例

```text
$ skillshare sync
✓ Backup       claude, claude-work, cursor, gemini, opencode, universal → ~/.local/share/skillshare/backups/2026-09-28_12-52-50
✓ claude       43 linked · 1 pruned
✓ claude-work  43 linked · 1 pruned
✓ cursor       43 linked · 1 local · 1 pruned
✓ gemini       43 linked · 1 pruned
✓ opencode     43 linked · 1 pruned
✓ universal    43 linked · 1 pruned

✓ Synced 43 skills to 6 targets · 0.0s
  Context  ~1.2K tokens always loaded · ~18.5K on demand
```

若你自己建立的資料夾已佔用某個 skill 要同步的名稱，sync 會保留你的資料夾，不安裝該 skill。其他工具放在那裡的連結（指向 source 之外，且 manifest 沒有記錄）也一樣。每個有這類資料夾的 target 會多一行，列出前幾個名稱（`kept local: a, b (sync --force replaces them)`），並計為 `local` 而不是 `up to date`。`skillshare diff` 會把它們列為 `Local override`。

---

## Collect

把 skills 從 target 收集回 source。

```bash
skillshare collect claude           # 從 Claude 收集
skillshare collect claude --dry-run # 預覽
skillshare collect --all            # 從所有 targets 收集
```

**何時使用**：你直接在 target 中（例如 `~/.claude/skills/`）建立/編輯了一個 skill，想把它帶回 source。

```mermaid
flowchart TD
    TITLE["skillshare collect claude"]
    S1["1. Find local skills in target"]
    S2["2. Copy to source"]
    S3["3. Replace with symlink"]
    TITLE --> S1 --> S2 --> S3
```

**收集之後：**
```bash
skillshare collect claude
skillshare sync  # ← 分發到其他 targets
```

---

## Pull

從 git remote 拉取並同步到所有 targets。

```bash
skillshare pull              # 從 git remote 拉取
skillshare pull --dry-run    # 預覽
```

**何時使用**：你從另一台機器推送了變更，想在這裡同步它們。

```mermaid
flowchart TD
    TITLE["skillshare pull"]
    S1["1. git pull"]
    S2["2. skillshare sync"]
    TITLE --> S1 --> S2
```

---

## Push

提交並把 source 推送到 git remote。

```bash
skillshare push                  # 自動產生訊息
skillshare push -m "Add pdf"     # 自訂訊息
```

```mermaid
flowchart TD
    TITLE["skillshare push -m 'Add pdf skill'"]
    S1["`cd source
git add → commit → push`"]
    TITLE --> S1
```

**衝突處理：**
- 如果 remote 領先，`push` 會失敗 → 請先執行 `pull`

---

## Dotfiles Manager 相容性 {#dotfiles-manager-compatibility}

如果你使用會把 source 或 target 目錄 symlink 的 dotfiles manager（GNU Stow、chezmoi、yadm、bare-git），skillshare 會透明地處理它：

```
# Dotfiles manager creates:
~/.config/skillshare/skills/ → ~/dotfiles/ss-skills/     # symlinked source
~/.claude/skills/            → ~/dotfiles/claude-skills/  # symlinked target
```

- **Symlinked source** — 所有指令（`sync`、`update`、`uninstall`、`list`、`diff`、`install`）在走訪前都會先解析 symlink，因此 skills 能被正確發現。連鎖 symlinks（link → link → 實際目錄）也能運作。
- **Symlinked target** — `sync` 會偵測到該 target symlink**不是**由 skillshare 建立的，並予以保留。Skills 會同步進解析後的目錄。
- **Status/diff/collect** — `status`、`diff` 與 `collect` 會跟隨外部 target symlinks，而不是回報衝突。
- **Backup/restore** — `backup` 與 `restore` 會使用外部 target symlink 指向的目錄，並保留該連結。`target remove` 會保留該連結，並清理它指向的目錄。

:::info sync 如何判斷
當 target 目錄是 symlink 時，sync 會檢查它是否指向 skillshare 的 source 目錄。只有由 skillshare 自身 symlink mode 建立的 symlinks，才會在 mode 轉換時被移除 — 外部的 symlinks（來自 dotfiles managers）一律會被保留。
:::

---

## Sync Modes

| Mode | 行為 | 使用情境 |
|------|----------|----------|
| `merge` | 每個 skill 個別建立 symlink | **預設。** 保留本地 skills。 |
| `copy` | 每個 skill 以真實檔案複製 | 以相容性優先的設定、把 skills vendoring 進專案 repo，或 symlink 行為不穩定的環境。 |
| `symlink` | 整個目錄是單一個 symlink | 各處都是完全相同的副本。 |

Per-target 覆寫仍是主要的調整手段：

```bash
skillshare target <name> --mode copy
skillshare sync
```

相容性提示是由 [`doctor`](./doctor.md) 印出的，而不是由 `sync` 印出。其範例 target 依以下優先順序選出：
`cursor` → `antigravity` → `copilot` → `opencode`。
如果這些 targets 都不存在（或它們已經是 `copy` mode），就不會顯示相容性提示。

中立的決策矩陣見 [Sync Modes](/docs/understand/sync-modes)。

### 逐 Target 的 include/exclude filters {#per-target-includeexclude-filters}

在 merge 與 copy modes 中，每個 target 都可以在設定檔中定義 `include` / `exclude` patterns：

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*]
  claude:
    path: ~/.claude/skills
    exclude: [codex-*]
```

- 比對的對象是扁平化的 target 名稱（例如 `team__frontend__ui`）
- 比對不到任何 skill 的 `include` 模式會被回報，因為這樣的 target 不會同步任何東西，還會移除先前由正確模式連結的條目。即使 `target_naming: standard` 或 `prefixed` 讓 target 目錄依 SKILL.md 的名稱命名，filters 用的仍是扁平化名稱
- 把 `include` 選中的 skill 全部排除的 `exclude`（例如 `include: [tdd]` 搭配 `exclude: ["t*"]`）也會被回報，因為該 target 得不到任何 skill。agent filters 會同時得到這兩種警告
- `include` 清單搭配只由 `*` 組成的 `exclude` 模式（例如 `exclude: ["*"]`）是無效設定，因為永遠不會同步任何內容：`sync` 會跳過該 target 並回報錯誤，`status` 與 `doctor` 也會顯示它，`target` 與 `project` 指令、target list TUI 和儀表板都會拒絕儲存。沒有 `include` 的 `exclude: ["*"]` 仍然可以使用
- `include` 先套用，然後才套用 `exclude`
- `diff`、`status`、`doctor` 與 UI drift 都使用篩選後的預期集合
- 在 symlink mode 中，filters 會被忽略
- 在 copy mode 中，filters 的運作方式與 merge mode 相同
- `sync` 會移除現在已被排除、但先前是 source-linked 或受管理的條目
- 共用同一個資料夾的 targets 需要相同的 filters、mode 與 target naming（兩者都用 `symlink` 模式時，篩選與命名都不影響）；否則每次同步都會抵銷另一個 target 的結果，`sync` 會發出警告（見 [`sync` 一直顯示相同的變更](/docs/troubleshooting/common-errors#sync-keeps-showing-the-same-changes)）

完整細節見 [Configuration](/docs/reference/targets/configuration#include--exclude-target-filters)。

:::tip
這只是三層篩選機制之一。完整指南（涵蓋 `.skillignore`、SKILL.md 的 `targets`，以及 target filters）見 [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills)。
:::

### Filter 行為範例 {#filter-behavior-examples}

假設 source 包含：
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`
- `team__frontend__ui`

#### 只有 `include`

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*, core-*]
```

`sync` 之後，codex 會收到：
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`

當某個 target 應該只收到精選子集時使用此方式。

#### 只有 `exclude`

```yaml
targets:
  claude:
    path: ~/.claude/skills
    exclude: ["codex-*", "*-experimental"]
```

`sync` 之後，claude 會收到：
- `core-auth`
- `core-docs`
- `team__frontend__ui`

當某個 target 應該收到「幾乎所有東西」、只排除特定群組時使用此方式。

#### `include` + `exclude`

```yaml
targets:
  cursor:
    path: ~/.cursor/skills
    include: [core-*, codex-*]
    exclude: ["*-experimental"]
```

`sync` 之後，cursor 會收到：
- `core-auth`
- `core-docs`
- `codex-agent`

`codex-experimental` 先被 `include` 納入，再被 `exclude` 移除。

#### 當 filters 變更時會移除什麼

當 filter 被更新且執行 `sync` 時：
- 現在被篩掉的 source-linked 條目（symlink/junction）會被清除
- target 中既有的本地非 symlink 資料夾會被保留

### Merge Mode（預設）

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/                         ~/.claude/skills/
├── my-skill/        ────────►  ├── my-skill/ → (symlink)
├── another/         ────────►  ├── another/  → (symlink)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

### Copy Mode

```
Source                          Target (cursor)
─────────────────────────────────────────────────────────────
skills/                         ~/.cursor/skills/
├── my-skill/        ────copy►  ├── my-skill/    (real files)
├── another/         ────copy►  ├── another/     (real files)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

Merge 與 copy modes 都會寫入 `.skillshare-manifest.json` 以追蹤受管理的 skills。在 copy mode 中，checksum 讓增量同步成為可能（未變更的 skills 會被跳過）；`--force` 會覆蓋全部。

當來源中的技能消失時，在 copy 和 merge 模式下，除非使用 `--force`，否則會保留已編輯或無法驗證的技能副本。

### Symlink Mode

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/              ────────►  ~/.claude/skills → (symlink to source)
├── my-skill/
├── another/
└── ...
```

### 變更 Mode

```bash
skillshare target claude --mode merge
skillshare target claude --mode copy
skillshare target claude --mode symlink
skillshare sync  # 套用變更
```

### 安全警告

> **在 symlink mode 中，透過 target 刪除會連 source 一起刪除！**
> ```bash
> rm -rf ~/.claude/skills/my-skill  # ❌ Deletes from SOURCE
> skillshare target remove claude   # ✅ Safe way to unlink
> ```

---

## Backup

備份會在 `sync` 與 `target remove` 之前**自動**建立。

位置：`~/.local/share/skillshare/backups/<timestamp>/`

快照只擷取 **local** 的 target 內容。Merge-mode symlinks 會被跳過 — 它們指向你的 source，`sync` 會重新建立它們 — 因此不論你的 skills 有多大，快照都能保持精簡。每次 sync 後都會自動套用保留期限。見 [What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up) 與 [Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space)。

如果備份失敗，一般的 `sync` 會保留本機檔案，因此只顯示警告並繼續。`sync --force` 會取代本機檔案，因此不會更動無法備份的 target，而是將它回報為失敗，並繼續同步其他 target。

### 手動備份

```bash
skillshare backup              # 備份所有 targets
skillshare backup claude       # 備份特定 target
skillshare backup --list       # 列出所有備份
skillshare backup --cleanup    # 移除舊快照和遺留的不完整目錄
skillshare backup --dry-run    # 預覽
```

### 輸出範例

```
$ skillshare backup --list

Backups
─────────────────────────────────────────
  2026-01-20_15-30-00/
    claude/    5 skills, 2.1 MB
    cursor/    5 skills, 2.1 MB
  2026-01-19_10-00-00/
    claude/    4 skills, 1.8 MB
```

---

## Restore

從備份還原 targets。

```bash
skillshare restore claude --force                             # 最新備份
skillshare restore claude --from 2026-01-19_10-00-00 --force  # 特定備份
skillshare restore claude --dry-run                           # 預覽
```

`--force` 會取代整個資料夾，因此備份之後新增的檔案會被刪除。請先加上 `--dry-run` 執行確認。

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

---

## Agent 同步 {#agent-sync}

Agents 與 skills 是分開同步的。用 `sync agents` 只同步 agents，或用 `sync --all` 一併包含 skills、agents、extras 與 MCP + hooks：

```bash
skillshare sync              # 只同步 skills（預設）
skillshare sync agents       # 只同步 agents
skillshare sync --all        # 同步 skills + agents + extras + MCP + hooks
```

`skillshare sync` 成功後，若仍有待新增或更新的 agent，會提示執行 `skillshare sync agents`。多個目標缺少同一個 agent 時只計算一次。使用 `--quiet`、`--json`、`--dry-run` 或明確指定 `sync skills` 時不顯示提示。

Agent sync 支援全部三種 modes（merge、copy、symlink），會依照 target 已設定的 mode 進行。在沒有開啟開發人員模式的 Windows 上，merge mode 會複製 agent 檔案而不是連結它們，並印出 `! <target>: agents file links need Windows Developer Mode; copying instead`；請參閱 [Windows 疑難排解](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)。只有定義了 `agents` 路徑的 targets 才會收到 agent 同步。完整清單見 [Agents — Supported Targets](/docs/understand/agents#supported-targets)。

孤兒清理、`.agentignore` 篩選，以及 per-target include/exclude filters，運作方式都與 skills 相同。

如果你自己的檔案，或指向其他位置檔案的有效連結，已經用了某個 agent 的名稱，sync 在 merge 和 copy mode 下會保留它，並印出 `! <target>: kept local agents: reviewer.md (sync agents --force replaces them)`。`diff agents` 會把它列為 `Local override`。如果占用名稱的是有內容的資料夾，即使加上 `--force` 也會保留，請先把它移走。設定了 [extension](/docs/understand/agents#extensions) 的 target 會覆寫與輸出同名的內容。

---

## Sync Plugins

`sync plugins [name]` 是 [`plugin sync`](./plugin.md) 的別名。Plugins
**不包含在 `sync --all` 中**（除非加上 `--plugins`），而是使用原生安裝操作，而非 skill sync modes。

```bash
skillshare sync plugins --dry-run --json
skillshare sync plugins demo --target claude --no-tui
```

`plugin enable` 與 `plugin disable` 只會儲存 target 選擇。下一次 plugin
sync 會安裝已選取的綁定並解除安裝已取消選取的，同時保留它們的
定義。未受管理的 plugins 不受影響。Plugin sync 接受 `--target`、
`--dry-run`、`--json`、`--no-tui`、`--revision` 以及 mode 旗標；`--force` 與 `--quiet` 不適用，`sync plugins` 本身也不接受 `--all`
（請使用 `sync --all --plugins`）。原生客戶端需求、專案範圍與
部分失敗的復原方式，見 [plugin](./plugin.md)。

`plugin sync` 會略過 CLI 未安裝在本機的 Agent，每個 Agent 輸出一行 `skipped: <agent> (not installed here)`，`--json` 會把它們列在 `skippedTargets`；以 `--target` 指定時仍會失敗。CLI 已安裝但執行失敗時，仍會擋下 sync。

要讓 plugins 加入 `--all`，請加上 `--plugins`（`skillshare sync --all --plugins`）。Skills、agents、extras、MCP 和 hooks 只寫檔案，而 plugin sync 會執行各 Agent 的原生安裝器：要用網路、準備 source 快照，較慢，也更容易失敗，所以是 opt-in。plugin sync 作為最後一步在其他所有步驟之後執行，行為與不帶 `--target` 的 `sync plugins` 相同，不會開啟 plugin TUI。`--force` 與 `--quiet` 不適用於這一步。plugin 失敗時指令以非零狀態結束；前面任何一個步驟（包括 extras）失敗時，不會執行 plugin 步驟；使用 `--json` 時結果會加入 `plugins`。不帶 `--all` 單獨使用 `--plugins` 會報錯。

## 同步 Extras {#sync-extras}

把非 skill 資源（rules、commands、prompts 等）同步到任意目錄。Extras 與 skills 分開設定，並有自己的 source 目錄。

```bash
skillshare sync extras            # 同步所有已設定的 extras
skillshare sync extras --dry-run  # 預覽變更
skillshare sync extras --force    # 覆蓋衝突的檔案
skillshare sync --all             # 同步 skills + agents + extras + MCP + hooks
```

| 旗標 | 縮寫 | 說明 |
|------|-------|-------------|
| `--dry-run` | `-n` | 預覽變更而不實際寫入 |
| `--force` | `-f` | 覆蓋 target 上衝突的檔案。被取代的檔案會保留在[檔案歷史](/docs/reference/commands/backup#file-history)中 |

extras sync 發生錯誤時，`--json` 會以非零狀態結束。無論是否使用 `--json`，只要有 extras target 失敗，`sync --all` 也會以非零狀態結束。source 目錄不存在的 extra 會被略過並顯示提示，而不會被建立。對單一檔案 extra，`--dry-run` 也會指出哪些修改將在取代前備份。

:::info 兩種 mode 都支援
`sync extras` 在 global 與 project mode 中都能運作。用 `sync --all` 一起同步 skills、agents、extras 與 MCP + hooks，或用 `sync extras` 只同步 extras。在 project mode 中，extras source 為 `.skillshare/extras/<name>/`。在 global mode 中，[`projects:`](/docs/reference/targets/configuration#projects) 項目內宣告的 extras 也會同步，名稱為 `<project>@<extra>`。
:::

### 設定

在你的設定檔中加入 `extras` 區段（global 用 `~/.config/skillshare/config.yaml`，project 用 `.skillshare/config.yaml`）：

```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: commands
    targets:
      - path: ~/.claude/commands
```

每個 extra 都有：
- **`name`** — 設定目錄下 `extras/` 中的目錄名稱
- **`targets`** — 目標路徑清單，可選填 `mode`

Source 檔案位於 `extras/` 子目錄下：

```
~/.config/skillshare/
├── config.yaml
├── skills/              ← skill source
└── extras/              ← extras source root
    ├── rules/           ← extras: rules
    │   ├── coding.md
    │   └── testing.md
    └── commands/        ← extras: commands
        └── deploy.md
```

### Sync modes

| Mode | 行為 |
|------|----------|
| `merge` | 從 target 到 source 逐檔案 symlink**（預設）** |
| `copy` | 逐檔案複製 |
| `symlink` | 整個 source 目錄 symlink 到 target 路徑 |

在 merge mode 中，只有失效的 symlink 和指向該 extra 之 source 的 symlink 會被清除 — 使用者自建的本地檔案，以及指向其他位置的有效連結會被保留。在 sync 移除這些連結之前，`--dry-run` 會顯示數量，`skillshare diff` 和 dashboard 的 Sync 頁面會列出名稱。

對於資料夾形式的 extra，在 merge 和 copy mode 中，如果要同步的名稱上已有你自己的檔案，或指向其他位置的連結，也會保留：sync 會將其計為略過，使用 `--force` 才會取代。失效的連結和指向該 extra 之 source 的連結不需要 `--force` 就會被取代。如果 source 檔案本身是連結，而你的連結指向同一個檔案，merge mode 會保留你的連結，copy mode 會把它換成副本。當同一個資料夾裡的兩個 extra 有同名檔案時，已存在的那個會保留，另一個會被略過；要同時同步兩者，請為其中一個指定另一個資料夾。

在沒有開啟開發人員模式的 Windows 上，merge mode（以及 symlink mode 的[單一檔案 extra](./extras.md#single-file-extras)）會改為複製檔案，將 target 回報為 `(copy)`，並在其下方印出 `file links need Windows Developer Mode; copying instead`。這些副本會像連結一樣被更新與清理，並在檔案連結可用後換成連結。

內容相同的本機檔案會顯示為 `local preserved`；`sync extras` 不會為它們建議使用 `--force`。它們仍是本機檔案，不是受管理的連結。

### 發生了什麼

```mermaid
flowchart TD
    CMD["skillshare sync extras"]
    WALK["1. Discover files in source"]
    EACH["2. For each target"]
    SYNC["Sync files (symlink/copy)"]
    PRUNE["3. Prune orphans"]
    CMD --> WALK --> EACH --> SYNC --> PRUNE
```

1. 走訪 source 目錄（`~/.config/skillshare/extras/<name>/`）
2. 為每個 target 依設定的 mode 建立 symlinks 或複製
3. 移除 target 中已不存在於 source 的孤兒檔案，除非其 [source 資料夾是空的](../targets/configuration.md#empty-source-folders)

### 輸出範例

```
$ skillshare sync extras

Extras
✓ rules     ~/.claude/rules  2 files linked
✓ rules     ~/shared/rules  2 files copied
✓ commands  ~/.claude/commands  1 files linked

✓ Synced 2 extras to 3 folders · 0.0s
```

---

## Context 成本 {#context-cost}

同步後，skillshare 會顯示 token 成本摘要：

```
✓ Synced 47 skills to 4 targets · 0.3s
  Context  ~12.4K tokens always loaded · ~58.2K on demand
```

- **Always-loaded**：frontmatter 的 name + description（每次請求都會載入）
- **On-demand**：skill 主體內容（觸發時才載入）

Token 數量相同的 targets 會合併顯示在同一行。

### 預算警告

在你的設定檔中設定警告門檻：

```yaml
context_budget:
  warn_always_loaded_tokens: 10000   # 預設值；0 = 停用
  warn_on_demand_tokens: 100000      # 預設值；0 = 停用
  warn_mcp_tool_tokens: 30000        # 預設值；0 = 停用
```

超過門檻時，每種預算只顯示一則警告：列出超過的 target，數字相同的 target 合併成一行，最後列出這些 target 中最大的 3 個 skill：

```
! Always-loaded context is over budget (10,000 tokens) on 3 targets
   claude                              ~50,123 tokens
   cursor, windsurf                    ~12,400 tokens
   Largest: my-big-skill ~8,200, another-verbose-skill ~6,400, chatgpt-system-prompt ~5,100
   Not used in 30 days: 96 skills, ~6,104 tokens
   Run `skillshare analyze` for details.
```

對 Claude Code、Codex、Pi 與 OMP 的 target，以及它們讀取的 `universal` 等 target，在 [`skillshare analyze`](/docs/reference/commands/analyze#skill-usage) 計算過每個 skill 被載入的次數之後，就會出現 `Not used in 30 days` 這一行。`sync` 直接沿用那份計數，自己不讀取任何 session 記錄，所以這一行的新舊程度取決於上一次執行 `analyze` 或開啟 Context 頁面的時間；超過 7 天就不顯示。

### Skill 清單上限 {#skill-listing-limits}

Claude Code、Codex、Copilot、Qwen Code 與 Antigravity 只會把各自上限以內的 skill 名稱與描述呈現給模型，其餘的會被隱藏，而且不會告訴你。`sync` 會把每個這類 target 與其 Agent 實際採用的上限比較，單位用該 Agent 自己的單位：Claude Code、Copilot 與 Qwen Code 是字元數，其他則是估算的 token 數。以 context 視窗比例指定的上限，會以該 Agent 目前模型的視窗比較。Claude Code 是 1M，其 1% 為 30,000 個字元。200K 的 session（較舊的模型，或設定了 `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`）只有 6,000 個字元，因此 Claude Code 可能在 `sync` 沒有警告的情況下隱藏描述。Codex 的 2% 以 5,440 個 token 比較，也就是其目前模型中最小的 272K 視窗的比例。Claude Code 內建的 skill 會占用其中約 7,000 個字元，而 skillshare 只計算自己同步的 skill，因此在略低於上限時，Claude Code 就可能已經縮短描述。copilot target 的上限是 VS Code 採用的上限，因為 VS Code 讀取同一資料夾；警告會說明這一點，並指出 Copilot CLI 沒有文件化的上限。universal target 寫入 Codex 當作自己資料夾讀取的 `~/.agents/skills`，因此與 Codex 的上限比較；codex target 寫入同一資料夾時只比較一次。Antigravity 與 MCP 工具、子代理和工作流程共用上限，因此比較時會加上最近一次 [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens) 為該 target 統計的 MCP 工具定義，並列出尚未經即時檢查統計的伺服器。子代理和工作流程不計入。Claude Code 與 VS Code 不會把 `disable-model-invocation: true` 的 skill 列入清單，因此這類 skill 在 claude 與 copilot target 中不計入。Claude Code 單一 skill 的 1,536 個字元上限針對 `description` 與 `when_to_use` 的合計，可用 `skillListingMaxDescChars` 修改；skillshare 只以預設上限計算 `description`。超過 Agent 單一 skill 上限的描述只計到該上限為止：

```
! Skill listing is over the Agent's limit on 1 target
   claude       40,000 characters, limit 30,000 characters (1% of a 1M window)
                lists every skill by name, but shortens or drops descriptions to fit
   Skills from other sources, such as plugins, count toward the same limit.
   Raise it with skills.listing_budget on the global target claude; a global sync writes it to the Agent.
```

這則警告是在 `warn_always_loaded_tokens` 之外額外顯示的，`warn_always_loaded_tokens` 對所有 Agent 維持不變。上限在 target 的 [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget) 生效時取該值，否則取 Agent 自己設定中已有的值，再否則取文件記載的預設值；警告會點名前兩種來源。全域 target 的 `listing_budget` 在 `sync` 能寫入時才生效：值無效、鍵中已有在 skillshare 之外設定的值，或 codex 與 universal 等兩個 target 為同一個鍵設定了不同的值時，Agent 保留自己的值，比較也使用該值。全域 target 的上限是 Agent 設定中已有的值時，由於 `sync` 不會更動該值，警告會提示在該設定中調高，而不是透過 `listing_budget`。全域 `sync` 會在 Agent 有自己的設定時，把 `listing_budget` 寫入該設定：

```
✓ Set skillListingBudgetFraction in /home/me/.claude/settings.json = 0.02 (claude)
```

`sync` 在寫入之後才比較，因此警告使用 Agent 此後讀取的值。`--dry-run` 會印出 `Would set`，不寫入任何內容，並與寫入後會留下的值比較。在 skillshare 之外設定或變更過的值絕不會被覆寫：`sync` 會警告 `Skill listing limit not written`，說明該在哪裡修改，並與 Agent 繼續採用的該值比較。無法讀取或寫入的鍵會讓這次執行失敗，每次寫入都會以 `sync listing` 記錄在 operations 記錄檔中。每次寫入前，`sync` 會把被取代的值保存在 state 目錄下的 `listing/backups/`，並在寫入記錄完成前保留 `listing/pending.json` 日誌，因此中斷的寫入會由下一次 `sync` 完成。在一個 `sync` 寫入這些鍵時啟動的另一個 `sync` 會報錯停止；`sync` 執行期間被變更的鍵會維持原樣，並使這次執行失敗，之後可再次執行 `sync`。`--quiet` 會隱藏比較結果，但不會隱藏寫入及其警告。專案 sync 只做比較。dashboard 的 Sync 會寫入相同的鍵，並以 `listing_settings` 回傳；寫入失敗時，其 500 回應中仍會帶有該次執行已同步的內容，以及 `listing_error`。

### MCP 工具定義

`skillshare sync mcp` 與 `skillshare sync --all` 在 MCP 步驟之後（即使沒有檔案改變），也會印出每個 MCP target 的工具定義成本，並在某個 target（或某個 `mcp.projects` 根目錄）超過 `warn_mcp_tool_tokens` 時發出警告。數字來自 [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens)，所以在即時檢查計算過某個 server 之前不會印出任何內容；尚未計算的 server 會被點名，絕不當成 0：

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K
! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
```

### 安靜模式

用 `--quiet` 或 `-q` 隱藏 token 摘要與預算警告：

```bash
skillshare sync --quiet
```

JSON 輸出（`--json`）不論是否加 `--quiet`，都一律包含 `context_cost`。上次 `analyze` 統計過該 target 的 skill 使用次數時，其中的 always-loaded 警告還會帶有 `unused`（`days`、`unused_skills`、`unused_tokens`）。`context_cost.skill_listing` 列出超過其 Agent 清單上限的 target（`target`、`agent`、`unit`、`listing`、`limit`、`limit_source`（`default`、`listing_budget` 或 `agent setting`）、上限為視窗比例時的 `fraction` 與 `window`、`shared` 以及 `pool_tokens`（`listing` 中包含的 MCP 工具定義）與 `pool_uncounted`（尚未統計的 MCP 伺服器）、`reader` 與 `others`（採用該上限的程式，以及讀取同一資料夾的其他程式如何列出 skill）、`overflow`、`setting`、`group`（多個 Agent 共用資料夾時，`target` 所屬的被分析 target）、`also`（以同一 Agent 設定寫入同一資料夾、由這一次比較代表的其他 target）與 `budget_target`（其 `skills.listing_budget` 決定上限的全域 target：通常是該 target 本身，包括有自己 `config_dir` 的帳號 target；專案 target 則是該 Agent 的全域 target；當 Agent 沒有 skillshare 寫入的設定、上限來自專案 target 自己的 `skills.listing_budget`（它只影響比較）、該 target 的 budget 因 `sync` 拒絕或無法寫入而不生效，或全域 target 的上限是 Agent 設定中已有的值時，則不提供）），`context_cost.listing_settings` 列出 `sync` 對各 Agent 原生鍵做了什麼（`changes`，其中包含 `targets`、`file`、`key`、`action`（`add`、`update`、`remove`、`unchanged` 或 `conflict`）、`value`、`current` 與 `message`），`context_cost.listing_settings_error` 則說明某個鍵為何無法讀取或寫入。

---

## 另見

- [status](/docs/reference/commands/status) — 顯示同步狀態
- [diff](/docs/reference/commands/diff) — 顯示差異
- [Targets](/docs/reference/targets) — 管理 targets
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) — 跨電腦同步
- [install](/docs/reference/commands/install) — 安裝 skills
- [Configuration](/docs/reference/targets/configuration#extras) — Extras 設定參考

`skillshare sync hooks` 只同步 hooks。請見 [hooks](./hooks.md)。
