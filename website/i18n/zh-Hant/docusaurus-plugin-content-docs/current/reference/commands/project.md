---
sidebar_position: 21
---

# project

管理 global config 會同步 skills、agents 與 extras 的專案資料夾，不必在每個資料夾建立 `.skillshare/`。除非選擇只保存在本機，專案都儲存在 `config.yaml` 中。

`project` 一律使用 global config，即使在 project 內執行也一樣。這和 `-p` / `--project` 不同：後者會選擇 repo 自己的設定，而且會被這個指令拒絕。如果隊友應該隨著 repo 一起拿到這套設定，請使用 [project mode](/docs/understand/project-skills)。

## 用法 {#usage}

```bash
skillshare project                          # Same as project list
skillshare project list --json
skillshare project show <project> --json
skillshare project add <root> --target T [options]
skillshare project add <root> --scan DIR --target T [options]
skillshare project edit <project> [options]
skillshare project sync <project> [--dry-run] [--json]
skillshare project localize <project> [--dry-run] [--json]
skillshare project share <project> [--yes] [--dry-run] [--json]
skillshare project remove <project> [--shared] [--force] [--yes] [--dry-run] [--json]
```

`add` 需要一個已存在的資料夾，以及至少一個 target。其他指令接受 project 的有效名稱（自訂名稱或資料夾 basename）或它的根路徑。要明確指定根路徑，請在相對路徑前加上 `./` 或 `../`。如果一個沒有前綴的參數同時符合某個 project 的名稱和另一個 project 的根路徑，指令會回報這兩個候選，而不會替你挑一個。Symlink 別名會維持為各自獨立的註冊。

## 旗標 {#flags}

| 旗標 | 適用於 | 說明 |
|------|------------|-------------|
| `--target T` | add, edit | Target 工具；可重複指定或使用逗號清單。add 時為必填；edit 時會取代整個清單 |
| `--name N` | add, edit | 自訂名稱；`--name=` 會還原為資料夾 basename |
| `--skills`, `--no-skills` | add, edit | 啟用或停用 skills；add 時預設啟用 |
| `--agents`, `--no-agents` | add, edit | 啟用或停用 agents；add 時預設停用 |
| `--skills-mode MODE`, `--agents-mode MODE` | add, edit | `merge`、`symlink` 或 `copy`；空值會清除覆寫設定 |
| `--skills-naming NAMING` | add, edit | `flat`、`standard` 或 `prefixed`；空值代表沿用繼承值 |
| `--skills-include P`, `--skills-exclude P` | add, edit | 重複指定以提供多個 glob pattern；會取代對應的清單；空值會清空清單 |
| `--agents-include P`, `--agents-exclude P` | add, edit | Agents 套用相同的取代規則；filters 需要 merge 或 copy 模式 |
| `--add-include P`, `--add-exclude P`, `--remove-include P`, `--remove-exclude P` | edit | 新增或移除一個 skills pattern，其餘保持不變；可重複指定。新增已存在的 pattern 不會有任何變更，移除不存在的 pattern 只會顯示警告。移除最後一個 include pattern 後，會重新同步所有 skills。Skills 必須已啟用，且為 merge 或 copy 模式 |
| `--add-agent-include P`, `--add-agent-exclude P`, `--remove-agent-include P`, `--remove-agent-exclude P` | edit | Agents 套用相同的規則 |
| `--git-exclude`, `--no-git-exclude` | add, edit | 把 sync 放進資料夾的內容列入 Git 的 `info/exclude`，或停止列入；兩者都不指定時，由 [`projects_git_exclude`](/docs/reference/targets/configuration#projects-git-exclude) 決定。請參閱[讓同步的檔案不出現在 git status 中](#git-exclude) |
| `--scan DIR` | add | 一併新增根路徑中此資料夾底下的每個 Git checkout，設定相同；可重複指定多個資料夾。請參閱[工作區裡的 checkout](#scan) |
| `--machine-local` | add | 只儲存在本機，不寫入 `config.yaml` |
| `--shared` | add, remove | add：即使 [`projects_storage`](#local-registrations) 為 `machine-local`，也儲存到 `config.yaml`。remove：同時移除本機所覆寫專案在 `config.yaml` 中的副本 |
| `--sync` | add, edit | 儲存後同步這個 project 的 skills、agents 與 extras；不啟用 force |
| `--dry-run`, `-n` | add, edit, sync, remove, localize, share | 預覽，不寫入也不提示確認 |
| `--force`, `-f` | edit, remove | 即使 source 資料夾無法使用或是空的，也移除 merge 模式的 skill 連結；不會複製回其中的 skill |
| `--yes` | remove, share | 略過確認；非預覽情況下以 JSON 輸出移除時必須提供。share 只在 `config.yaml` 中已有該專案的不同設定時才會詢問 |
| `--json` | all | 結構化輸出；也請一併檢查程序的結束碼 |
| `--global`, `-g` | all | 明確指定 global 範圍（也是這個指令的預設值） |
| `--help`, `-h` | all | 顯示說明 |

如果改名會改變專案收到的技能或代理，CLI 和 API 會列出差異並停止儲存。例如，要把 `app` 改名為 `shop`，並保留只提供給 `app@claude` 的技能，請先在該技能的 `targets` 加入 `shop@claude`，改名後再移除舊名稱。

指定資源設定會啟用該資源，包括清除既有的 `enabled: false`。省略設定時會保留其停用狀態。Edit 只會變更你提供的設定；啟用既有資源時會保留它的設定。互相衝突的開關，以及停用與設定的組合（例如 `--no-skills --skills-mode copy`）都會被拒絕。沒有 agents 命名方式的旗標。`--skills-include`、`--skills-exclude` 和對應的 agents 旗標會取代整個清單。要變更個別 pattern，請使用新增與移除旗標，名稱與 [`target`](/docs/reference/commands/target) 相同；同一個清單不能同時使用這兩類旗標。新增與移除旗標不會啟用資源，因此對許多專案執行同一個指令時，不會讓已關閉 skills 或 agents 的專案開始同步。

## 範例 {#examples}

### 註冊、預覽與同步 {#register-and-sync}

```bash
skillshare project add ~/work/shop-web --target claude,codex \
  --skills-mode copy --skills-include 'frontend-*' --agents --dry-run
skillshare project add ~/work/shop-web --target claude,codex \
  --skills-mode copy --skills-include 'frontend-*' --agents --sync
skillshare project show shop-web --json
```

專案儲存在 `config.yaml` 的 [`projects`](/docs/reference/targets/configuration#projects) 下，因此使用該檔案的每台機器都會取得它。對於只存在於本機的資料夾，請加上 `--machine-local`；請參閱[專案的儲存位置](#local-registrations)。共用的工具資料夾會合併為一個 sync target。一般的 `skillshare sync` 也會同步所有專案。

停用 skills 的 project 永遠不會執行 skills 同步流程，在 global symlink 模式下也一樣。請求或啟用的資源選擇為空時，會直接成功，不進行探索、備份或 target 寫入。

### 註冊工作區裡的每個 checkout {#scan}

有些工具（例如 Codex）只會往上找到所開啟資料夾的 Git 根路徑為止來尋找專案 skills。當一個工作區資料夾裡有多個 checkout 時，同步到工作區的 skills 在這些 checkout 裡看不到。`--scan` 會把每個 checkout 註冊成各自的專案，設定相同：

```bash
skillshare project add ~/work/suite --scan . --scan .worktrees \
  --target codex --skills-include 'team-*' --dry-run
skillshare project add ~/work/suite --scan . --scan .worktrees \
  --target codex --skills-include 'team-*' --sync
```

`--scan` 接受根路徑內的資料夾（`.` 代表根路徑本身），並在其中尋找 checkout：含有 `.git` 資料夾，或含有連結 worktree 的 `.git` 檔案的資料夾。找到 checkout 後不再往下搜尋。掃描資料夾底下的隱藏資料夾、`node_modules`、submodule 與連結都會略過，所以 `.worktrees` 這類隱藏資料夾請明確指定。尚不存在的掃描資料夾，或無法讀取的資料夾，會略過並產生警告。

每個 checkout 都會成為一般的專案項目。不會儲存任何掃描設定，`project edit`、`project remove` 與 `--machine-local` 照常運作。只有執行指令時才會掃描，所以新增 clone 或 worktree 後請再執行一次。它只會新增專案：

- 已用相同設定註冊的資料夾會保留。
- 已用不同設定註冊的資料夾（包含根路徑）會略過並維持原狀；請用 `project edit` 修改。
- 有自己 `.skillshare/` 專案設定的 checkout 會略過。如果它已經註冊，也會略過而不是按保留處理，但註冊仍然存在，`skillshare sync` 仍會寫入它。
- 新的 checkout 會在同一次執行中一次寫入註冊，因此可以放心從 script 重複執行。

checkout 以資料夾名稱命名。若其他專案或同一次找到的另一個 checkout 已使用該名稱，就改用它在根路徑下的路徑命名：`.worktrees/app-a` 會變成 `worktrees-app-a`，並存為 `name`，之後的掃描會沿用。儲存到 `config.yaml` 的掃描，也會避開被本機改名的專案在該檔案中使用的名稱。直接位於根路徑下的 checkout 保留資料夾名稱。若推導出的名稱也已被使用，該 checkout 會略過並說明原因；請用 `--name` 單獨新增。`--sync` 會同步根路徑以及每個新增或保留的 checkout。

### 取代 filters 或重設覆寫設定 {#edit-settings}

```bash
skillshare project edit shop-web --skills-include 'frontend-*' --skills-include 'core-*'
skillshare project edit shop-web --skills-exclude= --skills-mode= --name=
skillshare project sync shop-web --dry-run --json
skillshare project sync shop-web --json
```

讓一個 skill 不進入多個專案，且不動到它們的其他 filters：

```bash
for project in shop-web shop-api; do
  skillshare project edit "$project" --add-exclude legacy-review
done
skillshare project edit shop-web --remove-exclude legacy-review
```

Add 與 edit 會在寫入前驗證完整的有效設定。任何會寫入 `config.yaml` 的專案變更，還會驗證該檔案不含僅限本機專案時的內容，因為其他機器讀到的就是這樣。驗證失敗時不會儲存任何內容。請修改正要儲存的專案，或直接在 `config.yaml` 裡修改另一個專案：對儲存在本機的專案，`project edit` 只會改到本機副本。編輯會儲存在專案所在的位置：`config.yaml`，或僅限本機專案所在的本機。在 `config.yaml` 中，編輯透過 YAML anchor 宣告的專案，也會改變該 anchor 的別名。變更結果會列出受影響的根路徑。沒有任何變化的 add 或 edit 會回傳 `applied: false` 與 `unchanged: true`，但仍會執行 `--sync`。以不同設定重複執行 add 會失敗，並提示改用 `project edit`；加上 `--scan` 時則會略過該資料夾。自訂名稱不能看起來像根路徑（例如 `~name`、`./name` 或 `C:name`）。

### 移除專案 {#remove}

```bash
skillshare project remove shop-web --dry-run --json
skillshare project remove shop-web --yes --json
```

移除會從專案所在的位置刪除它。從 `config.yaml` 移除專案，會讓所有使用該檔案的機器都失去該專案，確認提示中也會說明這一點。如果本機覆寫了 `config.yaml` 中的專案，移除只會刪除本機的副本：`config.yaml` 中的版本會重新生效，JSON 結果會在 `remaining` 中回報。加上 `--shared` 則兩者都移除。

移除時會先分離 skills，再移除專案。整個資料夾的連結會被移除；merge 模式的連結在 source 內容仍存在時會變成本機副本；copy 模式的檔案會保留，只移除其 manifest。仍被某個存續且啟用的 target 擁有的路徑會被保留。

在 merge 模式下，如果 source 資料夾或其中的某個資料夾（例如用 [`link`](/docs/reference/commands/link) 加入的資料夾）無法使用或是空的（例如所在的磁碟沒有連接），就無法複製回其中的 skill。這時移除不會做任何更改，並以錯誤結束。請讓 source 恢復可用，或加上 `--force`，在不複製這些 skill 的情況下移除連結和該專案。

移除時也會把該專案的 [extras](/docs/reference/targets/configuration#projects) 從資料夾中取走，效果與 `extras <project>@<extra> --remove-target <path> --prune` 相同：單一檔案 extra 的 target 會恢復成 Skillshare 取代之前的樣子，目錄 extra 會失去 sync 放入的檔案。`config.yaml` 中仍有宣告的 extras 會保留。dry run 會把它們列在 `removed` 中，但不會改動。

對於 extras，`removed` 只列出將解除連結的 target。例如，共用設定將 `rules` 部署到 `.claude/rules`，本機覆寫設定又新增了 `.cursor/rules`。移除本機覆寫設定時只會清理 `.cursor/rules`。共用 target 會保留，不會列入 `removed`。試跑不會變更任何內容，會列出所有已存在且將解除連結的 target，即使其中沒有 Skillshare 放置的檔案。

移除不會動到該資料夾在 `mcp.projects` 和 `hooks.projects` 底下的設定，並會逐一提出警告。Dashboard 的 **Projects** 頁會繼續列出該資料夾；在那裡再移除一次即可刪除這些設定，或直接編輯 `config.yaml`。

CLI edit 會依相同規則分離被移出的 skill 路徑。只要專案的 skills 仍停用，任何 CLI 編輯（包括改名或僅修改 Agent 設定）也會分離其殘留的 skill 路徑，即使先前是在 Dashboard 中停用也一樣。複製回本機及保留存續且啟用的 target 所擁有路徑的規則仍然適用。Dashboard 儲存不會分離 skills。Agent 檔案會原地保留。預覽與結果會列出被移除、複製回來以及被保留的路徑。如果副本留在另一個存續 target 的工具也會讀取的資料夾裡（例如保留 `goose`、移出 `claude` 後的 `.claude/skills`），編輯及其預覽會警告哪些 target 讀取它：這些工具會繼續載入那些不再跟隨你的 source 的副本。

## JSON 與失敗處理 {#json-and-failures}

| 指令 | 主要欄位 |
|---------|-------------|
| list | `projects` 陣列（沒有註冊時為空） |
| show | `project` 物件 |
| add, edit, remove, localize, share | `action`、`project`、`applied`、`affected`、`warnings`；可選的 `sync`、`detach` 或 `remaining`（remove） |
| sync | `action`、`project`、`sync`；預覽另外包含 `applied: false` |

使用 `--scan` 時，`project` 是根路徑，add 另外回傳 `scan` 陣列，每個資料夾一筆：`root`、`path`（相對於根路徑；根路徑本身為 `.`）、`name`、`result`（`added`、`kept` 或 `skipped`），略過的資料夾另有 `skip`（`different`、`storage`、`removed`、`own-config`、`still-registered`、`name-taken` 或 `bad-name`）與 `reason`。加上 `--sync` 時，每筆還會包含該專案的 `sync` 與 `error`（若有）。

Project 物件包含 `root`（儲存時的寫法）、`path`（展開後的路徑）、`name`、`targets`、`skills`、`agents`、`groups`、`missing`、`hasOwnConfig`、`origin`（`shared` 或 `local`）、`originPath`（所屬檔案）、`sharedCopy`（`config.yaml` 中也宣告了的本機專案）、`gitExclude`（專案自身的 [`git_exclude`](#git-exclude)，跟隨 `projects_git_exclude` 時為 `null`）、`gitExcludeOn`（實際生效的值）與 `extras`（專案的 [extras](/docs/reference/targets/configuration#projects)，各含絕對路徑形式的 `name`、`file`、`source` 與 `targets`）。省略或停用的資源為 `null`。啟用的資源會列出其設定。文字格式的 `project list` 與 `project show` 會回報開/關狀態與 origin，`project show` 還會回報 Git exclude 設定，專案跟隨預設值時標示為 `(projects_git_exclude)`，並為每個專案 extra 回報一列 `Extra`，說明它寫入的位置。Sync 結果包含 `results`、`failed`、`warnings`、`extras`（每個專案 extra 一筆，格式與 [`sync extras --json`](/docs/reference/commands/sync#sync-extras) 相同），以及探索與 filter 的診斷資訊。source 資料夾不存在的專案 extra 會增加一則 warning。當專案啟用了 agents，但其所有 tool 都沒有[專案 agents 資料夾](/docs/understand/agents#supported-targets)時，由於它的 agents 無處可去，`add`、`edit` 與 `sync` 會發出 `No agents folder: <tools>` 警告。如果只有部分 tool 沒有，文字格式的 sync 輸出會改用一則 note 列出它們。

某個 target 失敗時，sync 會回報已完成的 targets，並以結束碼 1 結束。Sync 預覽會在 `failed` 中回報衝突並以結束碼 0 結束；無效的輸入仍然會失敗。如果 add/edit 儲存成功但 sync 失敗，註冊會維持已儲存的狀態；修正 target 後再用 `project sync` 重試。找不到的 project 資料夾仍可以 edit，但無法 sync。

Edit 與移除並非交易式操作：後續的分離或儲存失敗，可能會留下先前已完成的檔案系統變更。JSON 結果會回報已完成的 `detach`、`registration`（`kept`、`updated` 或 `removed`）以及 `error`。Edit 儲存失敗時為 `applied: false`，並描述已持久化的 project；儲存成功但之後 sync 失敗時仍為 `applied: true`。重試前請先檢查這些欄位。在任何變更發生前的失敗會使用錯誤 payload。所有 project 命令都略過啟動遷移、清理與版本檢查。

這個指令管理專案的 skills、agents 與 [extras](/docs/reference/targets/configuration#projects) 的宣告；要編輯某個 extra，請使用 [`skillshare extras <project>@<extra>`](./extras.md#project-extras)。MCP 的 project 設定與 hooks 使用各自的指令；它不會轉換 targets，也不會編輯 project 自己的設定。

## 專案的儲存位置 {#local-registrations}

專案儲存在以下兩處之一：

- **`config.yaml`**（`origin: shared`，預設）。透過 dotfiles 等方式共用這份設定檔的機器都能讀取該專案。`skillshare push` 不會推送 `config.yaml`。
- **僅限本機**（`origin: local`）。位於設定目錄之外的 registry，適用於只存在於一台機器上的資料夾。

`project add` 預設儲存到 `config.yaml`，除非傳入 `--machine-local`。若要將僅限本機設為預設，請在 `config.yaml` 中設定 [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage)；此時 `--shared` 可把單一專案儲存到 `config.yaml`。儀表板的 **新增專案** 對話框提供同樣的選擇，並以該設定作為初始值。編輯與移除都在專案所儲存的位置進行。

在兩處之間移動已儲存的專案：

```bash
skillshare project localize shop-web --dry-run --json   # keep a copy on this machine only
skillshare project share shop-web --dry-run --json      # move it into config.yaml
```

`localize` 會把 `config.yaml` 中的專案複製到本機，不會變更 `config.yaml`、解除連結或同步。其他機器仍使用 `config.yaml` 的版本；本機則使用自己的副本。`share` 會把僅限本機的專案寫入 `config.yaml`，並刪除本機副本。當 `config.yaml` 中已有同一專案但設定不同時，`share` 會先詢問再取代；`--yes` 則不詢問直接取代。如果專案已經在目標位置，兩者都不會做任何事，也都不會同步。

本機專案會完整取代相同正規化根目錄（展開 `~`、清理路徑；專案符號連結根目錄各自獨立）的 `config.yaml` 項目。v0.29.0 儲存的移除操作會在該機器上隱藏 `config.yaml` 中的專案，在重新新增該專案之前會一直保持隱藏。不同根目錄的名稱必須唯一，同一層的重複正規化根目錄會被拒絕。無論專案本身儲存在哪裡，專案的 MCP servers 與 hooks 一律位於 `config.yaml` 的 `mcp.projects` 與 `hooks.projects` 下。

儲存位置為 `$XDG_STATE_HOME/skillshare/projects/<identity>.yaml`；未指定時，Unix 使用 `~/.local/state/skillshare/projects`，Windows 使用 `%LOCALAPPDATA%\skillshare\state\projects`。請保持狀態目錄為本機位置。識別碼依解析後的設定檔目的地決定；設定檔符號連結別名共用狀態，搬移目的地會使用新註冊。讀取不建立檔案，無效版本或內容會拒絕載入。

儀表板的 **Convert** 動作會在一次寫入中，把一般 targets 取代為 `config.yaml` 中的 `projects` 宣告。已經宣告、被本機覆寫或在本機被隱藏的根目錄無法轉換。如果轉換後（例如因為新名稱 `<project>@<tool>`）下次 sync 會改變某個資料夾收到的 skill 或 agent，也無法轉換；訊息會列出這些項目。原始設定編輯器會在寫入前，分別驗證提交的 YAML 與本機專案合併後的結果，以及不含本機專案時的內容。

## 讓同步的檔案不出現在 git status 中 {#git-exclude}

sync 寫入專案 checkout 的 skills、agents 與 extras 會在 `git status` 中顯示為新檔案。若只想在本機隱藏它們，請為該專案開啟 `git_exclude`；要對所有專案生效，則開啟 [`projects_git_exclude`](/docs/reference/targets/configuration#projects-git-exclude)：

```bash
skillshare project edit shop-web --git-exclude --sync
```

之後每次 sync 都會把它放進該資料夾的路徑列入 checkout 的 `.git/info/exclude`。Git 會像讀取 `.gitignore` 一樣讀取這個檔案，但它不會被 commit。儲存庫中的內容不會改變，因此不影響團隊成員。

- **只包含 sync 放入的內容。** 清單中有 sync 放在專案工具資料夾裡的 skill 與 agent 項目、copy manifest，以及專案自身或頂層 extras 寫在該資料夾內的檔案，包括 transform extension 產生的檔案（位於產生檔案名稱處的檔案即計入，之後編輯過的也算）。每一行都固定指向一個路徑，所以你在同一資料夾中自己建立的 skill 仍會顯示在 `git status` 中。
- **每個專案一個區塊。** 這些行位於 `# BEGIN SKILLSHARE PROJECT <folder>` 與 `# END SKILLSHARE PROJECT <folder>` 之間。每次 sync 都會重寫該區塊，所以移除的 target 或 skill 不會留下行。區塊之外的行屬於你，保持不變。
- **變更在儲存時生效。** `project add`、`project edit` 和儀表板的儲存會立即重寫該區塊，所以關閉該設定會移除它。向該資料夾寫入並儲存設定的儀表板變更也一樣，例如在其中新增的 instructions location。`project remove` 會刪除它。
- **已追蹤的檔案不列入。** 儲存庫已經追蹤的放入路徑不會列出，因為 `info/exclude` 無法隱藏它們。`skillshare doctor` 會對每一個這樣的路徑發出警告，也會對不在 Git 工作樹內的專案資料夾發出警告。
- **worktree 與子資料夾。** 連結的 worktree 共用主 checkout 的 `info/exclude`；位於儲存庫子資料夾中的專案，其各行以儲存庫最上層為基準固定。
- **不會處理：** extra 就地編輯的檔案（`import`、`prepend`、`append` mode）、寫入該資料夾的 MCP 和 hook 檔案、放入非已註冊專案資料夾的 extras，以及 dry run 期間的一切。

## 並行寫入 projects {#concurrency}

CLI 與儀表板共用本機狀態鎖，最多等候 10 秒並在取得後重新載入。候選資料會在解除連結與寫入前檢查共用與本機快照；其他共用設定寫入者不受此保護。儀表板 Convert 是明確的共用設定變更，會拒絕已宣告、隱藏或本機覆蓋的根目錄。原始設定編輯器會先驗證提交內容與本機項目的合併結果。 像 `share` 這樣同時變更兩處的操作會先寫入 `config.yaml`，再寫入本機 registry，因此寫入被中斷時也不會遺失專案。

## 相關 {#related}

- [多個 Projects，一份 Config](/docs/how-to/recipes/many-projects-one-config)
- [Project 設定欄位](/docs/reference/targets/configuration#projects)
- [MCP project 設定](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config)
