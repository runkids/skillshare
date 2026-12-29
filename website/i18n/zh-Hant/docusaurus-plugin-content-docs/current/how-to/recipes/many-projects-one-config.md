---
sidebar_position: 8
---

# Recipe：多個 Projects，一份 Config

> 從 global config 把 skills 與 MCP servers 送進多個 project 資料夾，只需同步一次。


## 情境 {#scenario}

像 `~/.claude/skills` 這樣的 global targets 會被每個 project 讀取，所以每個 project 看到的都是同一組 skills。如果這就是你要的效果，你不需要這份 recipe。

這份 recipe 適用於 projects 之間應該拿到**不同**內容的情況：

- 你安裝了很多 skills，而某個 frontend project 只需要 `frontend-*`。一個 session 中的 skills 越少，花在描述上的 context 就越少，選錯的機率也越低。
- 某個 project 不該載入在其他地方都沒問題的 MCP server，例如客戶的 repo。
- 某個 project 應該保留 skills 的實體副本以便 commit，但不 commit 任何 Skillshare config。
- 你使用的某個工具只會讀取 project 內的某個資料夾。

global config 中的 `projects` 能用一次同步為各個資料夾提供獨立設定。

| | Global targets | Registered projects | Project mode |
|---|---|---|---|
| **誰拿到 skills** | 每個 project，同一組 | 你列出的資料夾，各自一組 | 那一個 project |
| **設定放在哪裡** | global config | global config，或僅限本機 | project 的 repo |
| **隊友拿得到嗎** | 否 | 否 | 是，clone 就有 |
| **加進 project 的檔案** | 無 | 只有同步的 skills 與 agents | `.skillshare/` 加上同步的檔案 |
| **Sync** | 在任何地方執行一次 `sync` | 在任何地方執行一次 `sync` | 在每個 project 內執行 `sync` |

當設定應該跟著 repo 走時，選擇 project mode。當這些是你自己的 projects、是無法加入 `.skillshare/` 的客戶或開源 repo、或你想用一次 `sync` 更新全部時，選擇 `projects`。

## 解決方案

### Skills 與 agents：`projects`

以下指令會把專案儲存到 global `config.yaml` 的 `projects` 下，因此使用該檔案的每台機器都會取得它。對於只存在於本機的資料夾，請加上 `--machine-local`；若想把它設為預設，請設定 [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage)。用 `skillshare project localize` 或 `skillshare project share` 移動已儲存的專案。可用 `project list --json` 檢視 `origin` 與 `originPath`。請參閱[專案的儲存位置](/docs/reference/commands/project#local-registrations)。

```bash
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents --dry-run
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents
```

```bash
skillshare sync --dry-run   # 預覽
skillshare sync
```

- `targets` 指定你在這個 project 中使用的工具。Skillshare 會寫入每個工具的 project 路徑，這裡是 `.claude/skills` 與 `.agents/skills`，所以不需要輸入路徑。
- `skills` 與 `agents` 用來開啟該部分的同步。留空代表同步全部；用 `include` 與 `exclude` 縮小範圍。參見[篩選 skills](/docs/how-to/daily-tasks/filtering-skills)。
- `copy` 會寫入實際檔案，所以 project 可以 commit 它們。若 symlinks 就夠用，保留預設的 `merge` 即可。

```bash
skillshare project list --json
skillshare project edit project01 --skills-include= --skills-include 'core-*'
skillshare project sync project01 --dry-run --json
skillshare project sync project01
```

使用 [`skillshare project`](/docs/reference/commands/project) 新增、編輯、同步或移除專案，也可以使用 dashboard 的 **Projects** 頁面。完整欄位請參見 [`projects`](/docs/reference/targets/configuration#projects)。

### MCP servers：`mcp.projects`

MCP servers 會寫入各個 Agent 自己的設定檔，所以它們是依 project 資料夾列出，而不是依路徑：

```yaml
# ~/.config/skillshare/config.yaml
mcp:
  servers:
    context7:
      command: npx
      args: ["-y", "@upstash/context7-mcp@4.4.1"]
      targets: [opencode]
  projects:
    ~/work/project01:
      servers:
        context7:            # 其他地方都會載入，在這裡關閉
          disabled: true
          targets: [opencode]
```

```bash
skillshare sync mcp --dry-run   # 預覽每個檔案
skillshare sync mcp
```

若要只定義一次 server，並只在指定的 projects 載入，請將它標為 `global: false`，並列在 `use` 中：

```yaml
mcp:
  targets: [claude]
  servers:
    internal-docs:
      global: false          # loads in no project unless a root uses it
      url: https://docs.example.com/mcp
  projects:
    ~/work/project01:
      use: [internal-docs]
    ~/work/project02:
      use: [internal-docs]
```

編輯 `internal-docs` 一次，下次 `skillshare sync mcp` 時兩個 projects 都會更新。在 dashboard 中，請從 project 的 **MCP** 分頁，在 **Opt-in MCPs** 下開啟它。

欄位與限制請參閱 [`mcp`：管理多個 projects](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config)。

## 驗證

- `skillshare sync` 會回報該 project 的 targets，例如 `project01@claude  1 copied`
- `~/work/project01/.claude/skills/` 只包含符合 `include` 的 skills
- `skillshare sync mcp --dry-run` 會為每個 project 檔案列出一行
- 再執行一次 `skillshare sync mcp` 會把每個項目回報為 `unchanged`

## 變化

- **工具路徑之外的資料夾**：一個 target 就只是一個名稱加一個路徑，所以對於任何工具的 project 路徑都涵蓋不到的資料夾，`skillshare target add project01 ~/work/project01/some/folder` 仍然可用。當這樣的 target 剛好指向某個工具的 project 路徑時，dashboard 的 **Projects** 頁面會提供轉換選項。
- **副本和 manifest 一起提交**：在 `copy` 模式下，請將每個目標的 `.skillshare-manifest.json` 和副本一起提交，讓新 clone 也能更新和清理受管理的副本。只要內容相同，簽出時間不同不會讓 Git 已追蹤的 manifest 改變。缺少 manifest 時，sync 會把既有資料夾視為本機資料。只有副本也僅供本機使用時，才忽略 manifest。 若只想在你自己的機器上讓 sync 放入的所有內容不出現在 `git status` 中，請開啟 [`git_exclude`](/docs/reference/commands/project#git-exclude)。
- **路徑重疊警告**：若 project 資料夾是另一個 target 已在使用的資料夾，`sync` 會印出路徑重疊警告。執行 `skillshare doctor` 可查看哪些 targets 共用該路徑。
- **多個 projects 使用同一個 server**：如上所示使用 `global: false` 與 `use`，而不是每個 project 各放一份副本。請參閱[與指定的 projects 共用 server](/docs/reference/commands/mcp#share-a-server-with-chosen-projects)。既有的副本不會被轉換；請手動搬移。
- **某個 project 需要不同設定**：在該 root 的 `overrides` 下寫上共用 server（例如 Pi 的 `exposure: direct`），而不是放一份副本。連線設定仍然共用。請參閱[只在一個 project 修改共用 server](/docs/reference/commands/mcp#override-a-shared-server)。在每個 project 都會載入的 server 只能 override Pi 的 exposure；請參閱[只在一個 project 修改 global server 的 Pi exposure](/docs/reference/commands/mcp#override-a-global-server)。
- **共用的 projects**：clone 該 project 的隊友不會拿到你的 global config。當設定必須跟著 repo 走時，請使用 [project mode](/docs/how-to/recipes/skill-per-project-workflow)。

## 相關

- [`target` 指令參考](/docs/reference/commands/target)
- [`mcp` 指令參考](/docs/reference/commands/mcp)
- [共用 MCP servers](/docs/how-to/daily-tasks/sharing-mcp)
