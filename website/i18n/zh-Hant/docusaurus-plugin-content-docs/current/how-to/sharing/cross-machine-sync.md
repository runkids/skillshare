---
sidebar_position: 4
---

# 跨機器 Sync

使用 git 在多台電腦之間 Sync 你的 skills。

## 概覽

```mermaid
flowchart LR
    subgraph A["機器 A（公司）"]
        A_TARGETS["`Claude
Cursor`"]
        A_SRC["Source（git）"]
        A_TARGETS --- A_SRC
    end

    REMOTE["GitHub 遠端"]

    subgraph B["機器 B（家裡）"]
        B_SRC["Source（git）"]
        B_TARGETS["`Claude
Codex`"]
        B_SRC --- B_TARGETS
    end

    A_SRC -->|push| REMOTE
    REMOTE -->|pull| B_SRC
```

---

## 第一台機器的設定

### 互動模式（引導式提示）

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

### 非互動模式（無提示）

```bash
# Remote 已經有你的 skills（或從全新的 source 開始）
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill

# 第一台機器已有 Claude skills：在 init 時匯入
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

這麼做會：
1. 建立 source 目錄
2. 以初始 commit 初始化 git
3. 新增 remote
4. 自動偵測並設定 targets

之後可選擇性執行（僅在設定完成後又安裝了其他 AI CLI 時需要）：

```bash
skillshare init --discover
```

接著 push 你的 skills：
```bash
skillshare push
```

:::tip 已經初始化過了？
為既有的設定新增 remote：
```bash
skillshare init --remote git@github.com:you/my-skills.git
```
即使在初始設定之後執行也沒問題 — 它只會新增 remote。
:::

---

## 第二台機器的設定 {#second-machine-setup}

執行 `skillshare init`，選擇 **Connect my existing skillshare repo**，再貼上 repo URL：

<p>
  <img src="/img/init-connect-demo.png" alt="skillshare init 接上既有的 repo" width="720" />
</p>

也可以直接傳入 URL：

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

Init 會先檢查 repo（不寫入任何東西），再把它拉下來。不需要手動 `git clone`。

:::info 幕後發生了什麼
1. 把 repo clone 到暫存資料夾，計算 skills 數量並判斷結構：用 `--git-root root` 推上去的整個資料夾，或放在 `skills/` 資料夾裡的 skills
2. 這台機器上與 repo 同名的 skills 使用 repo 版本；只存在於這台機器的 skills 會保留，並在下次 `skillshare push` 時加入 repo
3. 確認後：建立 source、初始化 git、新增 remote、重設為 remote 分支並設定追蹤
4. 設定偵測到的本機 targets，並詢問要不要第一次同步
:::

如果你偏好手動控制：

```bash
# 直接 clone，再用既有的 source 初始化
git clone git@github.com:you/my-skills.git ~/.config/skillshare/skills
skillshare init --source ~/.config/skillshare/skills
skillshare sync
```

---

## 日常工作流程

### 機器 A：進行變更並 push

```bash
# 編輯 skills（透過 symlink 立即可見變更）
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md

# 選用：建立本機檢查點但不 push
skillshare commit -m "Update my-skill"

# 準備好分享時再 push 到 remote
skillshare push -m "Update my-skill"
```

### 機器 B：Pull 並 sync

```bash
skillshare pull
```

就這樣。`pull` 在拉取後會自動執行 `sync`。它會依照 [git root scope](/docs/reference/targets/configuration#git-root) 涵蓋的內容執行 sync：預設是 skills，agents / extras scope 同步對應資源，`git_root: root` 則三者都同步。Plugins、MCP server 和 hooks 需要下面的額外步驟。

### 一個指令雙向同步

如果你在多台機器上編輯 skills，請改用這個指令，不必分別執行 `push` 和 `pull`：

```bash
skillshare push --pull -m "Update my-skill"
```

它會 commit 你的變更、合併其他機器 push 的內容，接著 push 並 sync targets。遇到衝突時，它會在 push 任何內容之前停止。參見[同時 Push 與 Pull](/docs/reference/commands/push#push-and-pull-together)。

---

## 共享 Extras 定義 {#shared-extras}

[extra](/docs/reference/commands/extras) 的檔案會隨 `git_root: extras` 或 `root` 同步，但有哪些 extra、放到哪裡，寫在每台機器自己的 `config.yaml` 中。要讓所有機器只宣告一次，請把它們放在儲存庫內的共享設定檔中。在第一台機器上用 [`shared init`](/docs/reference/commands/shared#init) 建立它並 push：

```bash
skillshare shared init --move extras --dry-run   # 預覽
skillshare shared init --move extras
skillshare push
```

`init` 會在 Git root 中建立 `config.shared.yaml`，把 `config.yaml` 中的所有 extra 移進去，並讓 `config.yaml` 指向它。要逐一發布 extra，先執行不帶 `--move` 的 `skillshare shared init`，再對每個 extra 執行 [`skillshare shared add extras <name>`](/docs/reference/commands/shared#add)。相對的 `source` 保持原樣，其檔案會複製到共享檔案旁邊；其他路徑會依共享檔案所在的資料夾改寫，不複製任何檔案。相對路徑與 `sync` 一樣從目前資料夾讀取，所以請在執行 sync 的資料夾中執行；參見[路徑與複製](/docs/reference/commands/shared#paths-and-copies)。結果如下：

```yaml title="config.shared.yaml"
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/shared.schema.json
version: 1
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
```

```yaml title="config.yaml"
git_root: root
shared:
  path: ./config.shared.yaml
```

在 `git_root: root` 下，儲存庫就是存放 `config.yaml` 的資料夾，因此共享檔案會被提交，而 `config.yaml` 留在本機。在其他每台機器上先 `pull`，再執行一次 `skillshare shared init`：它會採用 `pull` 帶來的檔案，並寫入相同的 `shared.path`（若第一台機器用了 `--path`，請傳入相同的 `--path`）。之後 `skillshare pull` 就會放置共享 extra，不需其他指令，檔案之後的修改也以同樣方式送達。

**檔案能包含什麼。** 只有 `version: 1` 與 `extras`。extra 可用 `name`、`source`、`file`、`targets`；target 可用 `path`、`mode`、`flatten`、`extension`、`as`、`include`、`exclude`，意義與 [`extras`](/docs/reference/targets/configuration#extras) 相同。

**路徑。** `shared.path` 相對於存放 `config.yaml` 的資料夾，或以 `~` 開頭，或為絕對路徑。共享檔案中相對的 `source`、`targets[].path`，以及路徑形式的 `extension`（包含 `/` 或以 `.` 開頭）相對於共享檔案所在資料夾解析。家目錄路徑請寫成 `~/...`。家目錄以外的絕對路徑仍會生效，但 `status` 與 `doctor` 會回報為 `not portable`。沒有 `source` 的 extra 使用每台機器自己的 extras 資料夾。

**每台機器的差異。** 兩者都寫在該機器的 `config.yaml` 中：

- `config.yaml` 中同名的 extra 會在該機器上整個取代共享的那個。[`skillshare shared localize extras <name>`](/docs/reference/commands/shared#localize) 會替你寫入這份副本。
- `shared.skip.extras` 列出在此不套用的共享 extra，可用 glob 模式（`*`、`?`、`[...]`）；`"*"` 會略過全部。[`skillshare shared skip extras <name>`](/docs/reference/commands/shared#skip) 與 `unskip` 用來編輯該清單。

```yaml title="config.yaml"
shared:
  path: ./config.shared.yaml
  skip:
    extras: [rules]
```

[`skillshare shared status`](/docs/reference/commands/shared#status) 會把每個 extra 列為 `shared`、`local`、`overrides-shared` 或 `skipped`。

**解除。** extras sync 會在本機（且僅在本機）記錄它從共享 extra 放置的內容：target、mode、它建立或發現已就位的每個連結，以及它複製的每個檔案及其雜湊。之後該 extra 被略過、從共享檔案中移除、移到另一個 target，或被 `config.yaml` 中投放到別處的 extra 取代時，下一次完整的 extras sync 會解除舊的放置。只檢查記錄過的項目：仍指向來源（或已失效）的連結和雜湊仍相符的副本會被移除，前置、附加或複製的單一檔案會恢復原狀。即使同一次 `pull` 刪除了該 extra 的來源資料夾也一樣。完整的 extras sync 指 `sync extras`、`sync --all`、`pull`（Git root 包含 extras 時，CLI 與儀表板皆然）以及儀表板的 **Sync**。`sync --all` 在同步 agents 之前解除。在儀表板或 `extras list` TUI 中同步一個 extra 時，只解除該 extra 自己的舊放置（例如之前的 target）；其他 extra 留給下一次完整同步。在儀表板中只同步一個專案時，會記錄放置的內容但不解除。其他記錄過的項目，例如你編輯過的副本、原為副本處的連結或資料夾、原為連結處的檔案，或你取代的資料夾中的項目，會留在原處並列為 `Kept`。你編輯過的單一檔案會保存為 drift 備份，`Kept` 列出的是該備份。sync 從未放置的檔案（例如未加 `--force` 時略過的內容不同的檔案）不會被改動；該 extra 首次同步前就已與來源完全相同的檔案也不會被改動。縮小仍投放到同一 target 的 extra 的 `include` 或 `exclude` 不算離開：解除針對的是整個停止或移動的投放，而不是被過濾掉的單一檔案。`--dry-run` 可以預覽這一切；參見 [`sync extras`](/docs/reference/commands/sync#sync-extras)。

**編輯。** 共享 extra 與其他 extra 一樣會 sync、出現在清單與 `status` 中。只有 [`shared`](/docs/reference/commands/shared) 會寫入共享檔案，或把共享 extra 複製到 `config.yaml`。修改在本機生效的共享 extra 會以 `shared_owned` 停止且不做任何變更，包括 `extras init`、`remove`、`add-target`、`remove-target`、`mode`、`extras list` TUI，以及在儀表板中編輯其項目。對共用 AGENTS.md 來說，這指接上或還原 target、新增或移除其他位置、變更模式，以及 **Convert…** 到它。儀表板仍可儲存共用 AGENTS.md 的內容，並處理 `modified` 的 target 或位置（收回或覆蓋，含區塊版本），因為兩者都不改動項目。請編輯共享檔案並 push，或用 `shared localize` 在單台機器上覆寫。

### 共享檔案無法使用時 {#shared-file-unusable}

當檔案不存在或無法讀取、不是有效的 YAML（錨點、別名與重複鍵都算）、`version` 不是 `1`、含有只有較新版 skillshare 才會讀取的區段、含有只應放在 `config.yaml` 的鍵（`targets`、`sources`、`projects`、`shared`、`git_root` 等）、含有未知鍵或無效的 extra，或看起來含有機密時，整個檔案都不會套用。此時：

- 不合併任何共享 extra，也不 sync 任何 extra：`sync extras` 會在放置任何內容之前說明原因並停止（包括 `config.yaml` 中的 extra）。`sync --all` 會 sync 其餘內容、回報原因並以非零狀態結束。在 dashboard 中修改 `config.yaml` 裡某個 extra 的目標或來源，仍會儲存並 sync 該 extra。
- `status`、`doctor` 以及儀表板的 **Git Sync** 與 **Config** 頁面會說明原因與位置（行、鍵、extra 或 audit 規則），絕不顯示值。
- 在 `git_root: root` 或 `extras` 下（`pull` 會執行 `sync extras`），`pull` 仍會 fetch 並合併，然後以非零狀態結束。在發布該檔案的機器上修正並 push，下一次 `pull` 就會套用。

**機密。** 共享檔案會隨儲存庫一起發布。套用前，skillshare 會用 [`audit`](/docs/reference/commands/audit) 的內建 `hardcoded-secret` 規則檢查其位元組（包括註解；自訂 audit 規則不影響此檢查），把每個 `key: value` 再以指派的形式檢查一次，並拒絕含有 `user:password@` 的 URL。這是模式比對：檢查通過並不能證明檔案中沒有機密，請不要放入憑證。

**發布之前。** `commit` 和 `push`（CLI 與儀表板皆然）會對該檔案執行同樣的檢查；檔案無法使用或看起來含有機密時，不暫存任何內容。`push` 還會在暫存和任何 `--pull` 之前、並在上傳前一刻再次，檢查該檔案以及即將上傳的提交中該檔案的每個版本，因為在後續提交中刪除的機密仍留在歷史裡；早先名稱下的版本和以符號連結儲存的版本只做機密檢查。拒絕訊息會列出提交和原因（機密會附規則和行號），絕不顯示值，並給出改寫這些提交的 `git rebase -i` 指令，參見 [`push`](/docs/reference/commands/push)。此檢查有以下限制：

- 只在 `config.yaml` 含有 `shared.path` 的機器上執行。沒有它的機器會不經檢查地推送該檔案。
- 在歷史中，它尋找 `config.shared.yaml` 以及 skillshare 在本機每次讀取 `config.yaml` 時 `shared.path` 或其連結目標指向的、位於 Git 根目錄內的每個名稱。以本機指標從未用過的名稱提交的檔案不會被找到。
- 這些早先的名稱以絕對路徑保存在 skillshare 的狀態目錄中，因此移動儲存庫後，`push` 不再尋找它們。只有在 skillshare 讀取 `config.yaml` 時該狀態目錄可寫入，名稱才會被保存。
- 位於 Git 根目錄之外的共享檔案不由 skillshare 發布，因此 `push` 不檢查它；什麼離開本機由傳遞它的工具決定。
- `push --dry-run` 檢查該檔案和已有的提交，不檢查將要提交的變更。
- `push` 自己的提交和任何 `--pull` 合併只在上傳前一刻檢查，因此若在這時被拒絕，該提交會留在本機歷史中，不會送出。

**信任。** 這些檢查只尋找機密，並不限制共享 extra 能做什麼。目標路徑可以指向任何資料夾，包括 `~/.ssh`；`extension` 路徑指向的腳本會在下一次 `sync` 時執行。請像對待要執行的程式碼一樣對待共享檔案：只接受來自你自己控制的儲存庫的檔案，並審查傳入的變更。

**其他傳輸方式。** skillshare 只執行 Git，但 `shared.path` 可以指向任何檔案，因此也能用 Syncthing、dotfiles 管理工具或共享資料夾傳遞。skillshare 不負責傳遞該檔案，`shared` 只在執行它的機器上寫入；它無法為兩台機器透過其他工具所做的編輯排序，解決衝突副本是那個工具的工作。

:::caution 先升級所有機器
早於共享設定支援的 skillshare 版本會忽略 `shared:`，並在下次儲存時把它從 `config.yaml` 中移除。加入指標之前，請先升級所有機器。
:::

---

## Plugins、MCP 與 Hooks {#plugins-mcp-hooks}

`push` 和 `pull` 只會版本控制 git root 目錄裡的檔案。Plugins、hooks 和 MCP server 是 `config.yaml` 裡的設定，而 `config.yaml` 永遠不在這個 repository 裡：預設的 `skills` scope 把它放在 repo 之外，`root` scope 則會 ignore 它。每台機器都保有自己的 `config.yaml`，以及自己的 targets 和路徑。

| 資源 | 存放位置 | 是否隨 `push` / `pull` 移動 |
|---|---|---|
| Skills | Skills source | 是 |
| Agents | Agents source | `git_root: agents` 或 `root` 時 |
| Extras | Extras source | `git_root: extras` 或 `root` 時 |
| Extras 定義 | `config.yaml` 中的 `extras:`，或[共享檔案](#shared-extras) | 僅當共享檔案位於儲存庫內時 |
| MCP servers | `config.yaml`，或 `sources.mcp` 指定的檔案 | 只有該檔案位於 repository 內時 |
| Plugins | `config.yaml` 的 `plugins:` | 否 |
| Hooks | `config.yaml` 的 `hooks:` | 否 |

在另一台機器 pull 之後，其餘部分要自己套用：

```bash
skillshare pull
skillshare sync --all              # 加上 agents、extras、MCP 和 hooks
skillshare sync plugins --no-tui   # plugins 僅在加 --plugins 時才包含在 --all 裡
```

### MCP servers {#mcp-servers}

把 server 定義放在 repository 內的獨立檔案。使用 `git_root: root` 時，repository 就是存放 `config.yaml` 的目錄（`~/.config/skillshare`，Windows 上是 `%AppData%\skillshare`），所以相對路徑的 `sources.mcp` 會被 commit，而 `config.yaml` 留在本機：

```yaml title="config.yaml（每台機器各自設定）"
sources:
  mcp: ./mcp.yaml

mcp:
  targets: [claude, codex]
```

`mcp.targets` 留在 `config.yaml` 裡，所以每台機器可以各自選擇接收的 client。每台機器都要設定 `sources.mcp`。要把現有的 server 移出 `config.yaml`，請參考 [將 MCP 拆分成獨立檔案](/docs/how-to/daily-tasks/sharing-mcp#split-mcp-into-its-own-file)。要把現有設定切換到 `root` scope，請參考 [`git_root`](/docs/reference/targets/configuration#git-root)。

Skillshare 把憑證存成 `fromEnv` 參照，從不儲存實際的值。請在每台機器上設定這些環境變數，並確保 Agent 讀得到。

### Plugins {#plugins}

共用設定的 `plugins:` 區段可保存 version 2 的來源、ref 與目標選擇。StateDir 應留在每台機器上。如果個別管理各機器的設定，也可從 **Plugins → Share** 複製 add 指令。
若要讓某個 plugin 不在某台機器上安裝，或只安裝在一台機器上，請在那台機器上用 [`--machine-local`](/docs/reference/commands/plugin#machine-local) 或該 plugin 的 **只設定這台機器…** 選單選擇目標；共用的選擇保持不變。

在新機器上執行 `skillshare plugin sync`，檢視來源並使用本機 snapshot 路徑安裝。檢視與 commit 固定是各機器獨立的；分支 ref 在安裝或更新時解析，非互動 sync 可能安裝比另一台機器檢視時更新的 commit。若需要相同版本，請將 `source_ref` 設為 commit SHA。本機來源路徑必須在每台機器上存在。

native-only 宣告顯示**此機器需要匯入**，sync 會略過。請在每台機器的原生用戶端中安裝後，再執行 `skillshare plugin import LOCAL-ID --from TARGET --name NAME`。匯入既有來源宣告只保存本機安裝紀錄，其他機器的來源設定與安裝保持不變。

來自 Agent 自己 marketplace 的 Claude 或 Codex plugin，也可以改用原生 ID 共用：用 `--share` 匯入一次，其他每台機器會在下次 sync 時從該 marketplace 安裝。Skillshare 不會審查該內容，因此沒有終端機的 sync 會等待 `skillshare plugin sync --accept-native`。參見[跨機器共用的原生 ID](/docs/reference/commands/plugin#native-ids)。

**首次 v2 編輯前，請升級所有寫入端，並在共用 YAML 仍為舊格式時，於每台機器執行 `skillshare plugin list`。** 這會保存該機器的本機移轉資訊。請參閱 [plugin 狀態與移轉](/docs/reference/commands/plugin#host-state)。

`sync` 會安裝缺少的 plugin、調整已變更的 ref，並重試本機清理。對未變更的 ref，使用 `skillshare plugin check` 與 `skillshare plugin update` 檢查及更新新版本。

### Hooks {#hooks}

Hooks 沒有獨立的檔案。把 `config.yaml` 的 `hooks:` 區段複製到另一台機器，然後執行 `skillshare sync hooks`。

### 留在各台機器上的部分 {#per-machine}

- 安裝 plugin 用的 native CLI（`claude`、`codex` 等）必須安裝在 Skillshare 執行的環境中，並且在 `PATH` 上。排程工作的 `PATH` 通常比你的終端機短。Codex 也會從 Codex 桌面 app 和 Homebrew 的資料夾裡找；裝在其他位置的機器，請設定 [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)。
- 登入狀態、OAuth token、native 信任確認，以及啟用/停用狀態，都留在各個 Agent 裡。
- MCP server 參照的環境變數的值。
- 內建的 `skillshare` skill（如果你把它移出了儲存庫）。請見[只留在每台機器本機](/docs/reference/commands/upgrade#local-only)。

---

## 指令

### Commit

建立本機檢查點但不 push：

```bash
skillshare commit                  # Default message
skillshare commit -m "Add pdf"     # Custom message
skillshare commit --dry-run        # Preview
```

**會發生什麼：**
```
git add -A
git commit -m "Add pdf"
```

`commit` 不需要 remote，也絕不會 push。

### Push

Commit 並 push 本機變更：

```bash
skillshare push                  # Auto-generated message
skillshare push -m "Add pdf"     # Custom message
```

**會發生什麼：**
```
git add -A
git commit -m "Add pdf"
git push          # auto-sets upstream on first push
```

### Pull

Pull 遠端變更並 sync：

```bash
skillshare pull
```

**會發生什麼：**
```
git pull           # merges when both machines committed; fetch + merge or reset on first pull
skillshare sync
```

---

## 衝突處理

### Pull 失敗（本機有未提交的變更）

如果你想保留本機變更，但還沒準備好 push，請先在本機 commit：

```bash
skillshare commit -m "Save local changes"
skillshare pull
```

### Push 失敗（remote 領先）

```
$ skillshare push
Push failed
  Remote may have newer changes
  Run: skillshare pull
  Then: skillshare push
```

**解決方式：**
```bash
skillshare pull
skillshare push
```

### Pull 仍因本機未提交的變更而失敗

```
$ skillshare pull
Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash
```

**解決方式：**
```bash
# 選項 1：先在本機 commit
skillshare commit -m "Local changes"
skillshare pull

# 選項 2：先 push 你的變更
skillshare push -m "Local changes"
skillshare pull

# 選項 3：暫時 stash 變更
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

### Merge 衝突

兩台機器都有 commit 時，`pull` 會把它們合併。`.metadata.json` 的衝突會自動解決。其他檔案的衝突則會讓 pull 停止、復原 merge，並列出衝突的檔案：

```
$ skillshare pull
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

**解決方法：**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # 重新 merge 並保留衝突
# 編輯衝突的檔案
git add .
git commit --no-edit
skillshare push
skillshare sync
```

---

## 檢查狀態

```bash
skillshare status
```

顯示：
- Git 狀態（clean、ahead、behind）
- Remote 設定
- Sync 狀態

---

## 私有 Repository

私有 repo 請使用 SSH URL：

```bash
skillshare init --remote git@github.com:you/private-skills.git
```

若要完全不用代管的 Git，可以把 repository 放在你自己的某台機器上並透過 SSH 連線。請參考[私有網路上的機器](/docs/how-to/sharing/private-network)。

---

## 小技巧

### 使用 SSH 金鑰

設定 SSH 金鑰以避免密碼提示：
```bash
ssh-keygen -t ed25519 -C "your@email.com"
# 將公開金鑰新增到 GitHub
```

### 適用於 dotfiles 的可攜路徑

如果你透過 dotfiles 分享 `config.yaml`，啟用 `preserve_tilde_on_save` 可以讓路徑保持 `~/...` 的形式，而不是 `/home/alice/...`：

```yaml
preserve_tilde_on_save: true
```

這可以避免在不同使用者名稱或作業系統特有家目錄前綴的機器之間共用同一份設定時，產生雜訊般的 diff。詳見 [Configuration — preserve_tilde_on_save](/docs/reference/targets/configuration#preserve_tilde_on_save)。

### 多個 Remote

新增備援 remote：
```bash
cd ~/.config/skillshare/skills
git remote add backup git@gitlab.com:you/skills-backup.git
git push backup main
```

### 在 shell 啟動時 Sync

加入到 `~/.bashrc` 或 `~/.zshrc`：
```bash
# 在終端機開啟時 Sync skillshare（若已設定 remote）
skillshare pull 2>/dev/null
```

---

## 替代方案：從 Config 安裝 {#alternative-install-from-config}

如果你不想設定 git remote，`config.yaml` 也可以當作可攜的 skill 清單。每次 `install` / `uninstall` 都會自動更新 `skills:` 區塊，而 `skillshare install`（不帶參數）會重新安裝清單中列出的所有項目：

```bash
# 機器 A — config.yaml 會記錄你安裝了什麼
skillshare install anthropics/skills -s pdf
# config.yaml now has: skills: [{name: pdf, source: "..."}]

# 機器 B — 複製 config.yaml，然後：
skillshare install      # Installs all listed skills
skillshare sync
```

### 該用哪一種

| | `push` / `pull` | `install`（不帶參數） |
|---|---|---|
| Sync 了什麼 | 實際的 skill 檔案（完整內容） | 僅 source URL — 安裝時重新下載 |
| 本機/手寫的 skills | 包含 | 不包含（沒有 source URL） |
| 需要的設定 | source 目錄要有 Git remote | 只需要 `config.yaml` |
| Project mode | 僅限 Global | 可搭配 `-p`（`.skillshare/config.yaml`） |
| 維護方式 | 變更後需手動 `push` | install/uninstall 時自動同步 |

**建議**：個人跨機器 Sync 請使用 `push`/`pull`。團隊導入與專案設定則使用 config 的 `install`。

---

## 參見

- [push](/docs/reference/commands/push) — Push 到 remote
- [pull](/docs/reference/commands/pull) — 從 remote pull
- [install](/docs/reference/commands/install#install-from-config-no-arguments) — 從 config 安裝
- [Organization-Wide Skills](./organization-sharing.md) — 團隊分享
- [私有網路上的機器](/docs/how-to/sharing/private-network) — 不使用代管 Git、遠端 dashboard、透過 MCP 提供 skills
- [init](/docs/reference/commands/init) — 使用 `--remote` 進行 Init
