---
sidebar_position: 5
---

# enable / disable

暫時啟用或停用 skill，而不需要移除它們。

```bash
skillshare disable draft-*          # 依 pattern 停用
skillshare enable draft-*           # 重新啟用
skillshare disable "frontend/**"    # 停用某個資料夾中的所有 skill
skillshare disable my-skill -p      # Project mode
```

## When to Use

- 暫時讓某個 skill 不參與 sync，而不需要解除安裝
- 在所有 target 上靜音某個草稿或實驗性的 skill
- 在 list TUI 中用 `t` 鍵切換 skill 的啟用/停用狀態

## How It Works

`disable` 會把 pattern 加進 `.skillignore`；`enable` 則會移除它。被停用的 skill 仍留在 source 目錄中，但會被排除在 `sync` 與 `collect` 之外。

skill 名稱指向所有位於同名資料夾中的 skill，因此 `enable inner` 會同時作用於 `group/inner` 和 `other/inner`。像 `group/inner` 這樣的完整路徑，或像 `group__inner` 這樣的 flat name，只指向該 skill。對名稱指向的每個 skill，`enable` 也會移除其路徑那一行（list TUI 和 dashboard 寫入的行），因此 `enable inner` 也會移除 `group/inner`；每個 `✓` 列會顯示實際寫入或移除的那一行。若輸入的名稱作為一行能比對到該 skill，`disable` 會照輸入寫入；flat name 無法被任何一行比對到，因此會改為寫入該 skill 的路徑。

若某個名稱同時是頂層 skill 的路徑，則只指向該 skill。不含 `/` 的一行會在任意深度比對該名稱，因此當同名資料夾中還有另一個 skill 時（例如 `tdd` 與 `matt-pocock/tdd` 並存），`disable tdd` 會寫入 `/tdd`，它只會比對到頂層。`enable tdd` 會移除這兩行。

如果不含萬用字元的 skill 或 agent 名稱或路徑沒有符合的項目，`disable` 會在寫入任何規則前以狀態碼 1 結束。以 `!` 開頭的名稱或路徑也會做同樣的檢查。`enable` 也是如此，除非 ignore 檔案中有該名稱對應的行，因此仍可移除已刪除的 skill 留下的行。`enable` 也會忽略名稱結尾的 `/`，除非 ignore 檔案中有這樣寫的行。

skill 和 agent（`--kind agent`）的 glob 即使目前沒有符合的項目也會儲存，可套用到日後安裝的資源。只有不以 `!` 開頭的 glob 才會顯示符合的數量，零筆時以 `!` 提醒。`disable --dry-run` 會列出這些 glob 符合的路徑，不寫入規則。以 `!` 開頭的規則會重新納入符合的資源。

```mermaid
flowchart LR
    DIS["skillshare disable my-skill"]
    IGN[".skillignore += my-skill"]
    SYNC["sync skips my-skill"]
    DIS --> IGN --> SYNC
```

```mermaid
flowchart LR
    EN["skillshare enable my-skill"]
    IGN[".skillignore -= my-skill"]
    SYNC["sync includes my-skill"]
    EN --> IGN --> SYNC
```

:::tip
啟用或停用之後，請執行 `skillshare sync` 才能把變更套用到 target。
:::

## Options

| Flag | Description |
|------|-------------|
| `<name\|pattern>` | 一個或多個 skill 名稱或 glob pattern（例如 `draft-*`、`frontend/**`） |
| `--project, -p` | 使用 project 的 `.skillignore`（`.skillshare/skills/.skillignore`） |
| `--global, -g` | 使用 global 的 `.skillignore`（`~/.config/skillshare/.skillignore`） |
| `--dry-run, -n` | 預覽而不寫入 |
| `--json` | 以 JSON 輸出 |
| `--help, -h` | 顯示說明 |

當未指定 `-p` 或 `-g` 時，模式會自動偵測（與其他指令相同）。

## JSON 輸出

`--json` 只輸出一個 JSON 文件，不輸出行、sync 提示或 dry-run 橫幅；在 global 與 project 模式下都是如此。

```bash
skillshare disable my-draft --json
```

```json
{
  "results": [
    {"name": "my-draft", "success": true, "disabled": true}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

| 欄位 | 含義 |
|-------|---------|
| `results[].name` | 與輸入完全一致的參數 |
| `results[].success` | 該參數已套用，或已處於要求的狀態 |
| `results[].disabled` | 該參數讓 skill 處於的狀態：`disable` 後為 `true`，`enable` 後為 `false`。對於 pattern，它描述的是寫入的規則，與文字輸出一致，而不是每個符合的 skill：`disable "!draft-*"` 寫入一條重新納入規則並回報 `false`。失敗的參數回報原狀態，即使它指向的部分 skill 已被變更 |
| `results[].error` | 參數失敗的原因（例如另一條規則使其保持原狀態）。當一個名稱指向多個 skill 且只有部分被擋下時，其餘 skill 仍會被變更，訊息以 `applied to N of M;` 開頭，後接每個被擋下的路徑及原因 |
| `results[].matched` | 對於不以 `!` 開頭的 `disable` glob，為文字輸出 `(N skills matched)`（使用 `--kind agent` 時為 `(N agents matched)`）中的數量。零筆符合的 glob 仍會寫入其行，並回報 `"matched": 0` |
| `summary.updated` | 寫入了行且未失敗的參數 |
| `summary.unchanged` | 已處於要求狀態的參數 |
| `summary.failed` | 失敗的參數，包括其他 skill 已被變更的名稱 |
| `ignore_file` | 寫入的 ignore 文件。使用 `--kind agent` 時以 `.agentignore` 結尾 |
| `dry_run` | 使用 `--dry-run` 時為 `true` |

每個參數對應一個結果，依輸入順序排列。glob 會回報符合數量。

```bash
skillshare disable "draft-*" --json
```

```json
{
  "results": [
    {"name": "draft-*", "success": true, "disabled": true, "matched": 2}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

`--dry-run` 不寫入任何內容，回報與實際執行相同的結果和 summary，包括會被其他規則擋住的參數，但結束狀態仍為 0。glob 會在 `matches` 中列出會符合的路徑（與文字預覽相同）。

```bash
skillshare disable "draft-*" --dry-run --json
```

```json
{
  "results": [
    {"name": "draft-*", "success": true, "disabled": true, "matched": 2, "matches": ["draft-one", "draft-two"]}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": true
}
```

當所有參數都成功或無需變更時，指令以結束代碼 0 結束；任一參數失敗時以結束代碼 1 結束。即使有參數失敗，仍會輸出文件，該結果帶有 `error`，並計入 summary 的 `failed`。

```json
{
  "results": [
    {"name": "draft-one", "success": false, "disabled": true, "error": "still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it"}
  ],
  "summary": {"updated": 0, "unchanged": 0, "failed": 1},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

在寫入任何內容之前發生的錯誤（未知旗標、未提供名稱、名稱沒有符合的項目、config 載入錯誤等）只輸出錯誤物件，並以結束代碼 1 結束。

```bash
$ skillshare disable missing --json
{"error": "no skill matches \"missing\""}
```

## Examples

```bash
# 停用單一 skill
$ skillshare disable my-draft
✓ my-draft  added to .skillignore

Next
  skillshare sync  apply the change

# 依 glob pattern 停用
$ skillshare disable "experimental-*"
! experimental-*  added to .skillignore (0 skills matched)

Next
  skillshare sync  apply the change

# 重新啟用
$ skillshare enable my-draft
✓ my-draft  removed from .skillignore

Next
  skillshare sync  apply the change

# 預覽而不寫入
$ skillshare disable my-skill --dry-run
  my-skill  would be added to ~/.config/skillshare/skills/.skillignore

Dry run — nothing was written

# 預覽顯示實際執行的結果：將移除的每一行（包括路徑行），
# 或 skill 維持不變的原因
$ skillshare enable inner --dry-run
  inner        would be removed from ~/.config/skillshare/skills/.skillignore
  group/inner  would be removed from ~/.config/skillshare/skills/.skillignore

Dry run — nothing was written

# 已經被停用
$ skillshare disable my-draft
! my-draft  already disabled
```

## When Another Rule Decides

`disable` 和 `enable` 只寫入或移除一行，但其他規則仍可能決定 skill 的狀態：像 `draft-*` 這樣的 glob、像 `frontend/` 這樣的資料夾規則、`.skillignore.local` 中的 `!` 規則，或 tracked repo 自己的 `.skillignore`。寫入後，skillshare 會依 `skillshare list` 顯示的狀態檢查你指定的每個 skill 或 agent。如果仍維持原本的狀態，會輸出一行 `✗` 並指出要編輯的檔案，然後以狀態碼 1 結束：

```bash
$ skillshare enable draft-one

✗ could not enable draft-one: still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it
```

若有多個被擋下，每個都會有自己的 `✗` 列。已生效的變更會保留並以 `✓` 顯示，操作紀錄會把這次執行記為 `partial`。如果 `disable` 寫入的那一行，對它指定的每個 skill 都被 `!` 規則推翻，這一行會被移除，ignore 檔維持原樣。

glob 會以單獨一行寫入或移除。顯示的數量只計算這條規則符合的項目，其他規則仍會影響符合的 skill 最後是否停用。

## Disable a Whole Folder

`disable`/`enable` 接受與 `.skillignore` 相同的 glob 語法，因此沒有另外的「group」旗標——只要把 pattern 指向該資料夾，裡面的所有 skill 就會一起被切換。

```bash
# 停用 frontend/ 底下所有深度的 skill
$ skillshare disable "frontend/**"
✓ frontend/**  added to .skillignore (3 skills matched)

Next
  skillshare sync  apply the change

# 重新啟用整個資料夾
$ skillshare enable "frontend/**"
✓ frontend/**  removed from .skillignore

Next
  skillshare sync  apply the change
```

:::tip Quote the pattern
請務必用引號包住資料夾 pattern（`"frontend/**"`），這樣你的 shell 才不會在 skillshare 看到之前就展開 `*`。
:::

`frontend/**` 只會在 `.skillignore` 中寫入一行，並持續涵蓋你之後加進該資料夾的任何內容。用**相同**的 pattern 執行 `enable` 會移除那一行。若要改成停用個別的 skill，請依名稱逐一列出（`skillshare disable a b c`）。完整的 glob 參考（`*`、`**`、`?`、`[abc]`、`!negation`、錨定的 `/`、僅限目錄的 `pattern/`）請參閱 [.skillignore pattern syntax](/docs/reference/filtering#skillignore)。

## TUI Toggle

你也可以在 `skillshare list` TUI 中開關 skills。變更會立即寫入 `.skillignore`。如果其他規則讓 skill 維持原狀態，該列不會改變，按鍵列會顯示與 CLI 相同的 `✗` 訊息。在 TUI 或 dashboard 啟用 skill 時，也會移除 `skillshare disable <name>` 寫入的資料夾名稱那一行，除非這一行也符合這次沒有要啟用的 skill。

## Where is the .skillignore?

| 模式 | 路徑 |
|------|------|
| Global | `~/.config/skillshare/skills/.skillignore` |
| Project | `.skillshare/skills/.skillignore` |

此檔案會在第一次執行 `disable` 時自動建立。

## Agent Support

使用 `--kind agent` 可以啟用或停用 agent。這會寫入 `.agentignore`，而不是 `.skillignore`：

```bash
skillshare disable --kind agent draft-reviewer     # 停用一個 agent
skillshare enable --kind agent draft-reviewer      # 重新啟用一個 agent
skillshare disable --kind agent "experimental-*"   # 依 pattern 停用
```

`.agentignore` 的每一行比對的是檔名（包含 `.md`）。不帶 `.md` 的名稱若對應到同名檔案的 agent，寫入時會自動補上 `.md`，因此 `draft-reviewer` 會寫入 `draft-reviewer.md`。使用 agent 的 frontmatter `name` 時則改寫入其路徑，因此對 `rev.md` 執行 `disable --kind agent critic` 會寫入 `rev.md`。如果頂層有 `critic.md`，`critic` 就指該 agent；否則，如果另一個 agent 也宣告了 `critic`，或是子資料夾中的 `critic.md`，`enable` 和 `disable` 會以狀態碼 1 結束，不做任何變更，並列出這些路徑；請改用其中一個路徑，或用 `critic.md` 指定所有使用該檔名的 agent。

| 模式 | `.agentignore` 路徑 |
|------|---------------------|
| Global | `~/.config/skillshare/agents/.agentignore` |
| Project | `.skillshare/agents/.agentignore` |

關於 agent 管理的背景說明，請參閱 [Agents](/docs/understand/agents)。

## See Also

- [list](./list.md) — 查看被停用的 skill，並用 `t` 鍵切換
- [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) — 所有的篩選層級
- [.skillignore](/docs/reference/filtering#skillignore) — Pattern 語法
- [sync](./sync.md) — 在 enable/disable 之後套用變更
- [Agents](/docs/understand/agents) — Agent 概念
