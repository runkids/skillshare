---
sidebar_position: 1
---

# collect

從 target 收集本機的 skill 或 agent 回 source。

```bash
skillshare collect claude           # From specific target
skillshare collect --all            # From all targets
skillshare collect claude --dry-run # Preview
skillshare collect agents claude    # Collect agents instead of skills
```

## 何時使用

當你直接在 target 目錄中建立或編輯了資源，想把它們拉回 source of truth 時，就使用 `collect`：

1. 加入 source 以便分享
2. 同步到其他 AI CLI
3. 用 git 備份

範例：

- Skills: `~/.claude/skills/my-skill/`
- Agents: `~/.claude/agents/tutor.md`

技能資料夾必須包含 `SKILL.md`；目標中的其他資料夾（例如暫存目錄）不會被 collect。指向 source 之外、並非 skillshare 建立的技能的連結（例如其他工具安裝的）會留給該工具，同樣不會被 collect。`diff` 與儀表板會將其列為 **From another tool**。將目標從 copy mode 切換到 merge mode 後，即使尚未執行下一次 `sync`，或對應的技能已不在 source 中，skillshare 建立的未編輯副本也不會被 collect。因 `target_naming: prefixed` 而被改寫 `name:` 的副本視為已編輯：先執行 `sync` 會移除它及其修改，除非 source 有同名技能或連結失效。資料夾名稱在 source 根目錄的 `.skillignore` 或 `.skillignore.local` 中[已停用](/docs/reference/commands/enable)的技能不會被 collect，即使使用 `--force`。[Target Naming](/docs/understand/sync-modes#target-naming) 為 `standard` 或 `prefixed` 時，無法從目標資料夾的名稱辨識出依路徑停用的巢狀技能（例如 `frontend/foo`），因此本機的 `foo` 仍會作為獨立的技能被 collect。在 agents source 的 `.agentignore` 或 `.agentignore.local` 中停用的 agent 同樣不會被 collect。

Collect 會逐層搜尋子資料夾，找到技能就停止往下搜尋。例如，`mlops/axolotl` 會以 `mlops__axolotl` 複製到來源。若同一目標的兩個路徑產生相同名稱，該目標的掃描會失敗。請將其中一個資料夾重新命名後再試。

## 執行流程

```mermaid
flowchart TD
    CMD["skillshare collect claude"]
    FIND["1. Find local items in target"]
    CONFIRM["2. Confirm collection"]
    COPY["3. Copy to source"]
    CMD --> FIND --> CONFIRM --> COPY
```

:::tip
收集過程會自動排除 `.git/` 目錄。如果你直接把 skill repo git-clone 到 target 目錄中，只有 skill 內容會被複製，repository metadata 不會跟著移動。
:::

## 選項

| Flag | Description |
|------|-------------|
| `--all, -a` | Collect from all targets |
| `--force, -f` | Overwrite existing items in source and skip confirmation |
| `--dry-run, -n` | Preview without making changes |
| `--json` | Output JSON and skip confirmation; existing items in source still require `--force` to overwrite |

## JSON 輸出

```bash
skillshare collect claude --json
```

```json
{
  "pulled": ["new-skill", "another-skill"],
  "skipped": [],
  "failed": {},
  "dry_run": false,
  "duration": "0.123s"
}
```

無法讀取的 target（例如 skill 資料夾的位置是一個檔案）會依 target 名稱列在 `scan_errors`；所有 target 都能讀取時不會輸出這個欄位。其他 target 仍會繼續收集。

搭配 `--dry-run` 可預覽而不做任何變更：

```bash
skillshare collect claude --json --dry-run
skillshare collect -p --json
skillshare collect -p agents --json
```

## 輸出範例

```bash
$ skillshare collect claude
Local skills in targets
  another-skill  claude · ~/.claude/skills/another-skill
  new-skill      claude · ~/.claude/skills/new-skill
? Collect these skills to source? [y/N] y

✓ another-skill  copied to source
✓ new-skill      copied to source

✓ Collected 2 skills · 0.1s

Next
  skillshare sync    link them into every target
  skillshare commit  save them in git
```

## 失敗時的行為

只要有 target 無法讀取，或有項目複製失敗，不論是否使用 `--json`，`collect` 都會以狀態碼 1 結束。被略過的項目不算失敗。

複製失敗時，source 會維持原樣：新項目不會留下任何內容，使用 `--force` 時也會保留現有項目。排除問題後重新執行 `collect` 即可。

## 處理衝突 {#handling-conflicts}

如果 source 中已存在同名項目，collection 預設會跳過它：

```bash
$ skillshare collect claude
Local skills in targets
  my-skill  claude · ~/.claude/skills/my-skill
? Collect these skills to source? [y/N] y

! my-skill  already exists in source · use --force to overwrite

! Collected 0 skills, 1 skipped · 0.0s

# To overwrite:
$ skillshare collect claude --force

$ skillshare collect agents claude
Local agents in targets
  tutor.md  claude · ~/.claude/agents/tutor.md
? Collect these agents to source? [y/N] y

! tutor.md  already exists in source · use --force to overwrite

! Collected 0 agents, 1 skipped · 0.0s
```

如果 source 中的資料夾是群組（本身沒有 `SKILL.md`、用來存放 skills 的資料夾），或是內含 target 副本所沒有的 skills 的 skill，取代該資料夾可能會刪除其中的 skills，因此即使使用 `--force`，`collect` 也會跳過。如仍要收集，請在 target 中重新命名該 skill 的資料夾，並把其 `SKILL.md` 中的 `name:` 改成相同的名稱。

如果多個 target 中有同名項目，`collect --all` 會收集依名稱排序的第一個 target 中的版本，並跳過其餘版本，無論是否使用 `--force`。

若要使用其他 target 中的版本，請指定該 target 進行收集，例如 `skillshare collect cursor`（agents 使用 `skillshare collect agents cursor`）。如果 source 中已有同名項目，請加上 `--force`。

## 工作流程

在 target 中建立 skill 之後的典型工作流程：

```bash
# 1. Create skill in Claude
# (edit ~/.claude/skills/my-new-skill/SKILL.md)

# 2. Collect to source
skillshare collect claude

# 3. Sync to all other targets
skillshare sync

# 4. Commit to git (optional)
skillshare push -m "Add my-new-skill"
```

對於 agents，使用專屬的 collect/sync 組合：

```bash
skillshare collect agents claude
skillshare sync agents
```

## 另請參閱

- [sync](/docs/reference/commands/sync) — 從 source 同步到 targets
- [diff](/docs/reference/commands/diff) — 查看僅存在於本機的 skills
- [push](/docs/reference/commands/push) — 推送到 git remote
