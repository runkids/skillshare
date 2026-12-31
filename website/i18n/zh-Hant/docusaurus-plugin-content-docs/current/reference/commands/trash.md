---
sidebar_position: 4
---

# trash

管理 trash 目錄中已解除安裝的 skills 與 agents。

```bash
skillshare trash list                    # Interactive TUI (in TTY)
skillshare trash list --no-tui           # Plain text output
skillshare trash restore my-skill        # Restore from trash
skillshare trash restore my-skill -p     # Restore in project mode
skillshare trash restore -p -- -local    # 結束選項解析，允許名稱以 - 開頭
skillshare trash delete my-skill         # Permanently delete from trash
skillshare trash empty                   # Empty the trash
skillshare trash agents list             # List trashed agents
skillshare trash agents restore tutor    # Restore an agent from trash
skillshare trash --all list              # List trashed skills + agents
```

## 何時使用

- 復原最近解除安裝的 skill 或 agent（7 天內）
- 永久刪除 trash 中的項目以釋放空間
- 在項目自動到期前查看 trash 內有什麼

## 互動式 TUI

在 TTY 中，`trash list` 會開啟互動式的垃圾桶清單，最新的在前面。可以選取一個或多個項目來還原或永久刪除，也可以清空整個垃圾桶；每個動作都會先確認。打開項目會顯示它的檔案，還原前可以先確認內容。按鍵列在畫面底部。使用 `--all` 時，skills 與 agents 會列在一起。否則清單只顯示一種：預設是 skills，加上 `agents` 關鍵字則是 agents。

如果部分項目失敗（例如要還原的 skill 名稱已存在於 source），其餘項目仍會繼續處理，結果會列出失敗的項目。

使用 `--no-tui` 可跳過 TUI，改印出純文字：

```bash
skillshare trash list --no-tui           # Plain text output
skillshare trash list --no-tui | less    # Pipe to pager manually
```

## 種類篩選

預設情況下，trash 操作的對象是 **skills**。使用位置關鍵字 `agents` 可指定操作 agents，或用 `--all` 同時包含兩者：

```bash
skillshare trash list                    # Skills only (default)
skillshare trash agents list             # Agents only
skillshare trash --all list              # Both skills and agents
skillshare trash agents restore tutor    # Restore a trashed agent
skillshare trash agents empty            # Empty agent trash only
skillshare trash --all empty             # Empty both
```

只有 `list` 和 `ls` 可以把類型放在子命令後面，例如 `skillshare trash list agents`。類型只能指定一次。

使用 `--all` 時，`restore` 和 `delete` 會同時在 skills 和 agents 中尋找名稱。如果 trash 裡的 skill 和 agent 同名，指令不會做任何變更，並以 exit code 1 結束；這時請用 `trash skills` 或 `trash agents` 取代 `--all` 來指定其中一個，例如 `skillshare trash agents restore tutor`。`restore`、`delete` 和 `empty` 也不接受 `--all` 與 `skills` 或 `agents` 同時使用。

## 子指令

### list（別名：`ls`）

顯示目前 trash 中的所有項目。在終端機中會啟動互動式 TUI，或用 `--no-tui` 或非 TTY 環境印出純文字：

```bash
skillshare trash list
skillshare trash agents list
skillshare trash --all list --no-tui
```

純文字輸出：

```
Trash
  my-skill      1.2 KB · 2d ago
  old-helper    800 B · 5d ago

2 items, 2.0 KB
  Each item is removed for good 7 days after it was trashed
```

### restore

CLI 會還原或刪除同名項目中最新的版本。儀表板只處理選取的版本。如果該版本已不存在，請重新整理清單。

把最近一次 trash 中的版本還原回 source 目錄：

```bash
skillshare trash restore my-skill
skillshare trash agents restore tutor
```

```
✓ Restore   my-skill → ~/.config/skillshare/skills · trashed 2d ago

Next
  skillshare sync  link it into your targets again
```

對於 agents，還原提示會建議改用 `skillshare sync agents`。

從已解包的外掛取消勾選某個技能後，若從垃圾桶還原該技能，它會成為獨立技能。下次更新外掛時會保留它。

`plugin-copies/` 之下的項目是 [`plugin prune`](./plugin.md#prune-copies) 移過來的 plugin 舊副本。它們與 skills 列在一起，`restore` 會把副本放回 Skillshare 的 state 資料夾，而不是 source，因此不需要 sync。

`replaced-by-init/<tool>/` 之下的資料夾是例外：它們是 [`init`](./init.md) 把工具裡的資料夾換成連結時移入的，而 source 已經有相同的 skill，所以 `restore` 拒絕還原。需要時請從 trash 資料夾手動複製回去。

放在 source 中名為 `agents` 的資料夾裡的 skill 會進到 agent 的 trash。`restore` 同樣會拒絕它，請從 trash 資料夾手動複製回來。

還原時也會一併還原安裝時記錄的資訊：從 GitHub 或其他遠端來源安裝的 skill、tracked repo 和 agent 會保留來源，`update` 和 `check` 照常可用。舊版本移入 trash 的項目會以 local 還原。來自 [CLI 安裝指令](./install.md#cli-skills)的 skill，下次 `update` 時可能要重新同意該指令。

被丟進垃圾桶的 [source 連結](../targets/configuration.md#follow_source_links)會列為 `link → <target>`，還原時會重新建立為連結（或 junction），絕不會變成其目標的複本。從已跟進的連結背後丟進垃圾桶的 skill（`_dev-skills/foo`），在 `follow_source_links` 開啟時會還原到真實的 checkout；若該設定已關閉，或 checkout 底下有通往其他地方的巢狀連結，還原會失敗並保留垃圾桶項目。

如果 source 中已存在同名項目，restore 會失敗。請先解除安裝既有項目，或改用不同名稱。

### delete（別名：`rm`）

永久刪除 trash 中的單一項目：

```bash
skillshare trash delete my-skill
skillshare trash agents delete tutor
```

```
✓ Permanently deleted my-skill
```

### empty

永久刪除 trash 中的所有項目（會有確認提示）：

```bash
skillshare trash empty
skillshare trash agents empty
```

```
! This will permanently delete 3 items from trash
? Continue? [y/N] y
✓ Emptied trash: 3 items permanently deleted · 0.1s
```

## Backup vs Trash

這兩個安全機制保護的對象不同：

| | backup | trash |
|---|---|---|
| **保護對象** | target 目錄（sync 快照） | source 中的 skills 與 agents（解除安裝） |
| **位置** | `~/.local/share/skillshare/backups/` | `~/.local/share/skillshare/trash/`（skills）、`.../trash/agents/`（agents） |
| **觸發時機** | `sync`、`target remove` | `uninstall` |
| **還原方式** | `skillshare restore <target>` | `skillshare trash restore <name>` |
| **自動清理** | 每次 `sync` 之後（10 個快照、30 天、500 MB） | 7 天 |

## 選項

| Flag | Description |
|------|-------------|
| `--` | 結束選項；允許 `restore` 或 `delete` 的名稱以 `-` 開頭 |
| `agents` | Positional keyword — operate on agents instead of skills |
| `--all` | Include both skills and agents |
| `--force, -f` | `empty`：略過確認 |
| `--no-tui` | Disable interactive TUI, use plain text output |
| `--project, -p` | Use project-level trash (`.skillshare/trash/`) |
| `--global, -g` | Use global trash |
| `--help, -h` | Show help |

## 自動清理

過期的 trash 項目（超過 7 天）會在你執行 `uninstall` 或 `sync` 時自動清除。不需要任何 cron 或排程工作。

## 另請參閱

- [uninstall](/docs/reference/commands/uninstall) — 移除 skills（移至 trash）
- [backup](/docs/reference/commands/backup) — 備份 target 目錄
- [restore](/docs/reference/commands/restore) — 從備份還原 targets
