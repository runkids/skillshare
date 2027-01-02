---
sidebar_position: 3
---

# restore

從備份還原 target。

```bash
skillshare restore                                            # Interactive TUI (browse + restore)
skillshare restore claude --force                             # Latest backup
skillshare restore claude --from 2026-01-19_10-00-00 --force  # Specific backup
skillshare restore claude --dry-run                           # Preview
```

如果 target 資料夾裡已經有檔案，不加 `--force` 時 `restore` 會停止。`--force` 會取代整個資料夾，因此備份之後新增的檔案會被刪除。請先加上 `--dry-run` 執行，看看會使用哪個備份。`symlink` 模式的 target 不需要 `--force`。

## 何時使用

- sync 出錯，需要把 target 還原到先前的狀態
- 不小心從 target 移除了 skills
- 想互動式瀏覽備份版本並與目前狀態比較

## 互動式 TUI

在 TTY 中，不帶參數執行 `skillshare restore` 會先詢問要從備份還是從垃圾桶還原。選擇備份時，先選 target 再瀏覽它的備份版本：每個版本會顯示日期、大小，以及和目前 target 相比會新增或移除哪些項目，也可以在這裡刪除舊版本。選擇垃圾桶則會開啟 trash TUI。按鍵列在畫面底部。

使用 `--no-tui` 跳過 TUI，改顯示純文字的備份清單。

## 執行流程

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

如果替換失敗，程式會嘗試放回原檔。若仍失敗，錯誤訊息會指出原檔的位置。

## 選項

| Flag | Description |
|------|-------------|
| `--all` | Restore both skills and agents |
| `--project, -p` | Use project mode (`.skillshare/backups/`); **agents only** |
| `--global, -g` | Use global mode (default for skills) |
| `--from, -f <timestamp>` | Restore from specific backup |
| `--force` | 取代 target 資料夾裡的內容。資料夾不是空的時候必須加上 |
| `--yes, -y` | 不詢問，直接還原從其他資料夾建立的備份（見[其他資料夾的備份](#other-folder)） |
| `--dry-run, -n` | 預覽還原內容，不會變更檔案，也無需加上 `--force` |
| `--no-tui` | Skip interactive TUI, show backup list instead |

`restore` 也接受一個位置參數（positional kind argument）：`skillshare restore agents claude` 會還原 `claude` target 的 agent 備份。

## 尋找備份

列出可用的備份：

```bash
skillshare backup --list
```

```
Backups  ~/.local/share/skillshare/backups
  2026-01-20_15-30-00  claude, cursor · 4.2 MB
  2026-01-19_10-00-00  claude · 2.1 MB
  2026-01-18_09-00-00  claude, cursor · 4.0 MB

3 backups, 10.3 MB

Next
  skillshare restore <target> --from <timestamp>  roll a target back
```

## 範例

```bash
# Restore from latest backup
skillshare restore claude --force

# Restore from specific backup
skillshare restore claude --from 2026-01-19_10-00-00 --force

# Preview restore
skillshare restore claude --dry-run
```

## 還原之後

`restore` 會用快照的內容取代整個 target 目錄。備份不包含指向已同步 skills 的連結（參見[備份內容](/docs/reference/commands/backup#what-gets-backed-up)），所以之後請執行 `sync` 把它們帶回來：

```bash
skillshare restore claude --force  # Restore local content from backup
skillshare sync                    # Recreate symlinks for synced skills
```

還原後的本機檔案是一般檔案，你自己建立的連結則會還原成連結。如果 target 一直以來只存放本機的 skills，單獨執行 restore 就已經足夠。

## 其他資料夾的備份 {#other-folder}

每個備份都會記錄它是從哪個資料夾建立的。如果 target 現在指向另一個資料夾，例如路徑改了，或同一個名稱被用在另一個專案，`restore` 會顯示兩個資料夾，並在取代之前詢問。`--force` 不會回答這個問題，`--yes` 才會；沒有終端機的腳本需要加上它。

```bash
skillshare restore claude --dry-run # 顯示兩個資料夾，不詢問
skillshare restore claude --force --yes     # 還原到新資料夾
```

連同 `.skillshare/` 資料夾一起移動或改名的專案，視為同一個資料夾。在 skillshare 開始記錄之前建立的備份，還原時不會詢問。

## 使用情境

### 意外刪除

如果你不小心刪除了某個只存在於 target 資料夾中的 skill：

```bash
skillshare restore claude --from 2026-01-19_10-00-00 --force
```

在 `merge` 模式下，同步的 skill 只是一個連結，所以備份中沒有它：請用 Git 復原；如果執行過 `skillshare uninstall`，則從 [trash](/docs/reference/commands/trash) 還原。在 `copy` 模式下，備份保存了一份副本，`restore` 會把它放回 target，而不是 source。

### 復原變更

如果 sync 出了問題：

```bash
skillshare restore claude --force  # Go back to pre-sync state
```

### 測試

還原以測試舊版本的 skill。請先備份目前的狀態：`--force` 會刪除舊備份之後新增的檔案，只執行 `sync` 救不回來。如果 `backup` 沒有東西可以儲存，就略過第二次還原。

```bash
skillshare backup claude  # 記下它顯示的時間戳記
skillshare restore claude --from 2026-01-15_10-00-00 --force
# Test old skills...
skillshare restore claude --from <new-timestamp> --force
skillshare sync  # Return to current state
```

### Agent 還原

Agent 還原的方式與 skill 還原相同，但操作的是由 `backup agents`（以及 `sync agents` 前的自動備份）建立的並行 `<target>-agents` 備份條目：

```bash
skillshare restore agents claude --force               # Latest agent backup for claude
skillshare restore agents claude --from 2026-01-19_10-00-00 --force
skillshare restore agents claude -p --force            # Project agents
skillshare restore --all claude -p --force             # Project agents only
skillshare restore --all claude --force                # Skills + agents in one shot
```

使用 `--all -g` 時，如果 skills 或 agents 其中一方沒有備份，會顯示該方沒有可還原的內容，另一方仍會照常還原。例如，只包含已同步 skills 連結的 target 沒有 skills 備份。只有兩者都沒有備份時，指令才會失敗。

`claude` 的 agents 和名為 `claude-agents` 的 target 的 skills 會以相同名稱存放。每個備份都會記錄它保存的是哪一種，`restore` 不會把其中一種當成另一種使用。在 skillshare 開始記錄之前建立的備份，只要兩個 target 都已設定就會被拒絕，錯誤訊息會指出可以複製檔案的資料夾。

在 project mode 下，restore 和 backup 一樣，只能操作 agents。請使用 `agents` 或 `--all`。兩者都省略時會報錯：

```
restore is not supported in project mode (except for agents)
```

透過 `skillshare backup --list` 列出備份時，agent 備份會以帶有 `-agents` 後綴的獨立條目顯示（例如 `claude-agents`）。名稱如此的 target，其 skills 會顯示為 `claude-agents (skills)`。

## 另請參閱

- [backup](/docs/reference/commands/backup) — 建立與管理備份
- [sync](/docs/reference/commands/sync) — 還原後重新同步
- [Agents](/docs/understand/agents) — Agent 資源模型
