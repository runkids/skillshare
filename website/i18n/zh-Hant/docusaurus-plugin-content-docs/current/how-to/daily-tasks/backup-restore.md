---
sidebar_position: 4
---

# 備份與還原

保護你的 Skills，並在出錯時能夠復原。

## 總覽

skillshare 會自動維護備份，並提供手動的備份／還原指令。

```mermaid
flowchart LR
    T1["TARGETS"] -- 備份 --> B["~/.local/share/skillshare/backups/"]
    B -- 還原 --> T2["TARGETS"]
```

---

## 自動備份

備份會在以下情況前自動建立：

- `skillshare sync`（skill targets 與 agent targets）
- `skillshare sync agents`（僅 agent targets）
- `skillshare target remove`

**位置：** `~/.local/share/skillshare/backups/<timestamp>/`（agent 備份會顯示為 `<target>-agents/`，與一般的 `<target>/` 目錄並列）。

**範圍：** 只會擷取本機 target 的內容。merge-mode 的 symlink 會被略過，因為它們指向你的 Source — `sync` 會重新建立它們。詳見 [What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up)。

---

## 手動備份

### 所有 Targets

```bash
skillshare backup
```

### 特定 Target

```bash
skillshare backup claude
```

### 預覽

```bash
skillshare backup --dry-run
```

---

## 列出備份

```bash
skillshare backup --list
```

**輸出範例：**
```text
All backups in ~/.local/share/skillshare/backups (56.3 KB total)
─────────────────────────────────────────
  2026-09-28_12-52-50  claude, claude-work, cursor, gemini, opencode, universal   11.3 KB  ~/.local/share/skillshare/backups/2026-09-28_12-52-50
  2026-09-28_12-41-50  claude, claude-work, cursor, gemini, opencode, universal   11.2 KB  ~/.local/share/skillshare/backups/2026-09-28_12-41-50
  2026-09-28_12-39-56  claude, claude-work, cursor, gemini, opencode, universal   11.2 KB  ~/.local/share/skillshare/backups/2026-09-28_12-39-56
```

在 dashboard 中，**Settings → Backup → Target folders** 會列出同樣的快照：

![Settings › Backup › Target folders：快照清單與還原操作](/img/backup-target-folders.png)

---

## 還原

### 從最新的備份還原

```bash
skillshare restore claude --force
```

### 從特定的備份還原

```bash
skillshare restore claude --from 2026-01-19_10-00-00 --force
```

### 預覽

```bash
skillshare restore claude --dry-run
```

如果 target 資料夾裡已經有檔案，不加 `--force` 時 `restore` 會停止。`--force` 會取代整個資料夾，因此備份之後新增的檔案會被刪除。請先加上 `--dry-run` 執行，看看會使用哪個備份。`symlink` 模式的 target 不需要 `--force`。

---

## 還原做了什麼

```mermaid
flowchart TD
    TITLE["skillshare restore claude --force"]
    S1["1. 尋找最新的備份"]
    S2["2. 在 target 旁邊準備副本"]
    S3["3. 移開 target 並換上副本"]
    TITLE --> S1 --> S2 --> S3
```

**注意：** 還原會帶回你的本機檔案和你自己建立的連結。指向已同步 skills 的連結不在備份裡，請執行 `skillshare sync` 重新建立。

如果 target 現在指向的資料夾和建立備份時不同，restore 會顯示兩者並先詢問。見[其他資料夾的備份](/docs/reference/commands/restore#other-folder)。

---

## 清理舊備份

```bash
skillshare backup --cleanup
```

移除超出設定保留限制的完整快照，以及備份中斷後遺留且無人使用的 `.snapshot-*` 目錄。不完整目錄的清理不受保留限制影響，即使沒有完整快照也會執行。備份正在執行時，清理會跳過該備份目錄；請在備份結束後重試。`sync` 建立備份後也會自動清理，因此這個指令用於按需清理。

若要檢查快照占用了多少空間：

```bash
du -sh ~/.local/share/skillshare/backups
skillshare backup --cleanup --dry-run   # 預覽將會被移除的內容
```

備份範圍與 `.gitignore`、`ignore:` 有何不同，請參閱 [Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space)。

---

## 復原情境

### 不小心透過 symlink 刪除了一個 Skill

```bash
cd ~/.config/skillshare/skills
git checkout -- deleted-skill/
```

`skillshare restore` 無法把它找回來：它寫入的是 target 資料夾而不是 source，而且備份不包含指向已同步 Skill 的連結。只有 Git 能保護 source 免於這種刪除；[trash](/docs/reference/commands/trash) 保留的是 skillshare 自己移除的內容（例如 `uninstall` 或 `update --prune`），不包括手動或透過連結刪除的內容。

### sync mode 設定錯誤

```bash
skillshare restore claude --force
skillshare target claude --mode merge
skillshare sync
```

### 想要復原最近的變更

```bash
skillshare backup --list
skillshare restore claude --from <earlier-timestamp> --force
```

### 復原一個 agent

Agents 有自己的備份項目（`<target>-agents`），流程與 Skills 相同：

```bash
# 手動備份 agent
skillshare backup agents claude

# 從最新的備份還原
skillshare restore agents claude --force

# 從特定時間戳記還原
skillshare restore agents claude --from 2026-01-19_10-00-00 --force
```

在 Project mode 中，只有 agents 可以備份或還原 — `skillshare backup -p agents` 可以正常執行，但單純的 `skillshare backup -p` 會回傳錯誤。Project mode 的規則請參閱 [backup](/docs/reference/commands/backup#agent-backup)。

### 取回檔案的較早版本

在 dashboard 編輯技能、代理、指令檔或工具設定檔時，如果磁碟上的內容已變更，系統會停止儲存。請先複製草稿，再重新整理頁面，把修改合併到最新檔案後重新儲存。

skillshare 也會保留它改寫的單一檔案的較早版本，例如 `AGENTS.md`、`CLAUDE.md`、共用檔案的各個位置、在 dashboard 編輯器中儲存的 `config.yaml`，以及你從 dashboard 或透過 MCP `apply_skill_edit` 修改的 skill 或 agent 檔案：

```bash
skillshare backup files                               # 有保存版本的檔案
skillshare backup files show ~/.claude/CLAUDE.md      # 選一個版本 ID
skillshare backup files restore ~/.claude/CLAUDE.md <id>
```

Dashboard 的 **設定 › 備份 › 檔案** 也提供相同功能，並會在還原前顯示差異。參見[檔案歷史](/docs/reference/commands/backup#file-history)。

---

## 最佳實務

### 進行有風險的操作之前

```bash
skillshare backup
```

### 進行重大變更之後

```bash
skillshare push -m "Major update"  # Git 備份
```

### 每週維護

```bash
skillshare backup --cleanup
```

---

## 以 Git 作為備份

Git 提供了額外的備份層：

```bash
# 復原被刪除的 Skill
cd ~/.config/skillshare/skills
git checkout -- deleted-skill/

# 查看歷史紀錄
git log --oneline

# 還原到先前的 commit
git checkout <commit-hash> -- specific-skill/
```

---

## 另請參閱

- [backup](/docs/reference/commands/backup) — backup 指令參考
- [restore](/docs/reference/commands/restore) — restore 指令參考
- [trash](/docs/reference/commands/trash) — 軟刪除管理
- [Troubleshooting](/docs/troubleshooting) — 遇到問題時
