---
sidebar_position: 4
---

# plugin

在支援的工具間管理完整的原生 plugin。Capability 檢查會區分安裝支援與格式探索(format discovery)。從
[跨工具管理 plugin](/docs/how-to/daily-tasks/sharing-plugins) 開始。

```bash
skillshare plugin                         # Interactive manager
skillshare plugin add                     # Source → plugin → targets → review
skillshare plugin discover ./my-plugin --json
skillshare plugin add ./my-plugin --target claude --target codex --no-tui
skillshare plugin add ./my-plugin --no-tui   # 先交給 Skillshare 管理，之後再選 target
skillshare plugin import review@team --from claude --no-tui
skillshare plugin list --json
skillshare plugin inspect review --json
skillshare plugin disable review --target codex --no-tui
skillshare sync plugins --dry-run --json
skillshare sync plugins --no-tui
skillshare plugin enable review --target codex --no-tui
skillshare plugin check review --json
skillshare plugin update review --target claude --no-tui
skillshare plugin update --all --no-tui
skillshare plugin remove review --no-tui
skillshare plugin prune --dry-run
skillshare plugin prune --target omp --dry-run
skillshare plugin unpack owner/repo --skills review,lint --mcp docs   # 只取部分 skills 與伺服器
```

`enable` 和 `disable` 改變的是 **Skillshare 的同步選擇**，而非 Agent 原生的啟用狀態。取消選取某個
target 會儲存這個選擇。下一次 `sync plugins` 會移除其受管理的安裝，但保留定義。重新選取後，
下一次 sync 就會重新安裝。未受管理的 plugin 不受影響。`enable` 和 `disable` 不會新增
target：指定套件沒有綁定的 target 會失敗，並提示新增它的 `plugin add` 指令。

`add` 不帶 `--target`（或在互動選單中什麼都不選）會把 plugin 交給 Skillshare 管理，但不安裝到任何地方。之後可以用相同的 source 與 `--name` 加上 target，或在 dashboard 中從該 plugin 的列勾選；安裝的是當下的 source 內容。這類 plugin 在最後一個 target 被移除後仍會保留。不帶 `--target` 的 `remove NAME` 會把它從 Skillshare 移除。

### 僅限這台機器 {#machine-local}

```bash
skillshare plugin disable review --target codex --machine-local --no-tui
```

`--machine-local` 會把選擇儲存到這台機器的 plugin 狀態，而不是共用設定，因此其他機器仍沿用共用設定的選擇。在這台機器上，`sync plugins`、`update --all` 和 `check` 都會遵循它，`list` 與 `inspect` 會把該 target 標為 `enabled on this machine only` 或 `disabled on this machine only`。選擇共用設定已經選定的狀態（例如對已啟用的 target 執行 `enable --machine-local`）會清除這項覆寫；不帶該選項的 `enable` 或 `disable` 也會清除，同時還會更改共用設定。移除該 target 或套件同樣會清除它；其他機器從共用設定中移除時，這台機器會在下次 sync 或其他變更時清除。

## Pi Roam {#pi-roam}

在全域模式的 **Plugins → 新增 plugin** 貼上 Git 儲存庫或本機資料夾。Skillshare 會辨識 Pi Roam 的 manifest schema 或 `@earendil-works/pi-roam` 同儕相依套件。若來源只支援 Pi Roam，會自動顯示原生安裝預覽。若使用 `npm:`，請從目標清單選擇 Pi Roam，或直接貼上 `pi-roam plugin install npm:@scope/package`。

只有本機 Pi Roam 1.12.x 執行中 default 實例的擁有者能管理來源。在 macOS 和 Linux 上，確認警告、勾選要啟用的外掛，再按「安裝並交由 Skillshare 管理」。Pi Roam 會安裝整個來源，預設啟用的外掛可能在 Skillshare 關閉未勾選項目前就已執行。獨立的 Pi Roam 區塊會列出已安裝的來源。透過網頁安裝成功後會自動納管。其他來源可展開後選擇「交由 Skillshare 管理」並確認。這只會在本機記錄目前的啟用狀態，不會重新安裝或更改開關。頁面會一併檢查遠端來源的更新。更新前請確認版本或 commit 和受影響的所有外掛。Windows 請用 CLI 安裝。若舊 Pi 帳號名為 `pi-roam`，請先重新命名並更新引用。

```bash
skillshare plugin list --target pi-roam -g --json
skillshare plugin add /absolute/path/to/plugins --target pi-roam -g
skillshare plugin import dir:/absolute/path/to/plugins --target pi-roam -g
skillshare plugin disable demo.one --target pi-roam -g --dry-run
skillshare plugin remove dir:/absolute/path/to/plugins --target pi-roam -g --dry-run
```

`enable` 和 `disable` 使用外掛名稱。`inspect`、`update`、`retry`（失敗時重試）、`unimport`（解除綁定）與 `remove` 使用來源鍵。移除會影響所有外掛，包括已停用的項目。請在 Roam 確認相依和鎖定狀態。`check` 會連線檢查更新。

## Commands

| Command | Behavior |
|---|---|
| `list` | 已設定的綁定與原生安裝狀態；在終端機中提供互動式管理介面 |
| `discover SOURCE` | 檢查本機資料夾、`owner/repo`、HTTPS Git 儲存庫、GitHub 套件資料夾或 Herdr mod 連結 |
| `add [SOURCE]` | 選擇並安裝整個 plugin 及其 target adapter，或透過 Pi 或 Oh My Pi 安裝 `npm:` 套件 |
| `import [NATIVE-ID]` | 採用既有安裝，不重新安裝也不啟用 |
| `unimport NAME` | 解除明確指定目標的本機匯入安裝，保留共用來源宣告 |
| `inspect NAME` | 檢查單一受管理的套件 |
| `sync [NAME]` | 協調已選的 target 並重試未完成的原生操作 |
| `check [NAME]` | 比對 source 內容與記錄的 digest，或 npm 套件版本與 npm 最新版；絕不更新 |
| `update [NAME \| --all]` | 檢視 source 變更並使用支援的原生更新操作 |
| `enable / disable [NAME]` | 在下一次 sync 中納入/排除某個 target |
| `remove [NAME]` | 解除安裝受管理的綁定並移除其定義 |
| `unpack SOURCE` | [解開 Agent Plugin](#unpack)，把你選的 skills 與 MCP 伺服器當作獨立資源取出，而不是把它安裝為 plugin |
| `prune` | 把更新與移除後留下、已沒有人使用的 [plugin 舊副本](#prune-copies)移到垃圾桶 |
| `prune --target omp` | 移除先前更新留下、且沒有任何地方使用的 [OMP marketplace 與 cache](#omp-prune)（OMP 帳號的 store 請改用帳號名稱） |

在終端機中執行不帶參數的指令會提示輸入缺少的內容。非互動式的異動指令則需要明確的輸入。
`sync` 和 `check` 可以對所有套件操作；`update` 傳入 `--all`（`-a`）時會更新所有受管理的套件。為多個 Agent 更新單一套件時（不帶 `--target`，或指定多個），各個 Agent 也以同樣方式處理：失敗的 Agent 會連同原因回報，其他 Agent 照常更新，指令以非零狀態結束。沒有其他 Agent 需要更新，或只指定一個 `--target` 時，更新會被擋下。`sync --all` **不會**包含 plugin；請明確使用 `sync plugins`，或加上 `--plugins`（`sync --all --plugins`），讓 plugin sync 作為最後一步執行。

若某個外掛來源無法存取，未指定套件名稱的 `plugin check` 和 `plugin sync` 會列出失敗的外掛，繼續處理其他外掛，最後回傳非零結束碼。無法取得替換來源時，原本安裝的版本會保留。

`check` 和更新預覽會列出每個 plugin 包含的內容。新版本若帶來已安裝版本沒有的內容（例如 hooks），它們和完成後的更新結果都會列在 `new since the installed version` 之後（在 `check` 和 `update --dry-run` 的 `--json` 中為 `addedComponents`）。

`sync` 會略過 CLI 未安裝在本機的 Agent，因此共用設定可以把套件綁定到只有部分機器才有的 Agent。每個被略過的 Agent 輸出一行，例如 `skipped: omp (not installed here)`，其餘照常套用，結束碼仍為 0；`--json` 會把它們列在 `skippedTargets`。被略過的綁定保留其宣告、回執與待處理的移除，安裝 CLI 後下一次 sync 會完成。它的 source 不會被抓取，所以本機上不需要有。在這樣的機器上以 `sync --target omp` 指定它、CLI 已安裝但執行失敗，以及其他所有動作，仍會被擋下。

Claude marketplace 的 `git-subdir` 可指向同一個 GitHub 儲存庫內的資料夾。`discover` 會顯示儲存庫、資料夾和 ref。`add` 從該位置讀取 manifest，並儲存資料夾和 ref 供 `check` 與 `update` 使用。分支消失時，已安裝的副本保持不變。如果 Claude ID 會改變，預覽會列出新舊 ID 並阻止重複安裝。設定不會自動轉移。

成功安裝或更新宣告 hooks 的 Codex 外掛後，Skillshare 會提醒你到 `/hooks` 檢查。若已開啟的工作階段仍顯示舊錯誤，請重新接續該工作階段。

## Options

| Option | Meaning |
|---|---|
| `--target TARGET` | 可重複指定：`claude`、`codex`、`cursor`、`antigravity`（別名 `agy`）、`antigravity-cli`、`copilot`、`grok`、`muse`、`pi`、`omp`、`opencode`、`herdr-app`，或[某個 Agent 的另一個帳號](#accounts)的名稱；請參閱下方的 capability 表 |
| `--plugin NAME` | 從 source marketplace 選擇一個 plugin |
| `--name NAME` | 新增或匯入時使用的邏輯套件名稱 |
| `--from TARGET` | 從 Claude、Codex、Antigravity CLI、Copilot、Grok、Muse、Pi、OMP marketplaces、OpenCode 或[某個 Agent 的另一個帳號](#accounts)匯入 |
| `--share` | 把匯入 plugin 的[原生 ID 與 marketplace](#native-ids) 記錄到共用設定，讓其他機器從 Agent 的 marketplace 安裝（從 Claude 或 Codex `import`） |
| `--accept-native` | 允許 `sync` 或 `update` 從 Agent 自己的 marketplace 安裝共用設定宣告的[原生 ID](#native-ids)；當沒有終端機或 dashboard 審核核准時需要 |
| `--machine-local` | 把 `enable` 或 `disable` 儲存到[僅限這台機器](#machine-local)的 plugin 狀態，而不是共用設定 |
| `--all`, `-a` | 更新所有受管理的 plugins（僅限 `update`；不可與套件名稱或 `--source-ref` 同時使用） |
| `--dry-run`, `-n` | 預覽而不變更 Skillshare 或 Agent 設定 |
| `--source-ref REF` | 用於 `discover`、`add`、`update` 的 Git branch、tag 或 commit；僅限遠端 source |
| `--entry PATH` | 明確指定已建置的 OpenCode JS/TS 進入點，或 [Herdr 啟動器](#herdr-app)的執行檔，相對於套件根目錄（`discover` 與 `add`） |
| `--place` | 要求把 mod 的面板加到正在使用的 Herdr 版面，無法加入時就失敗（對 `--target herdr-app` 新增單一 mod 的 `add`；參見 [Herdr app](#herdr-app)） |
| `--no-place` | 只新增 Herdr mod 的檔案，不把它的面板加到版面（僅限 `add`） |
| `--revision ID` | 若自預覽以來 source、設定或原生清單已變更，則拒絕套用 |
| `--skills`, `--exclude-skills`, `--all-skills`, `--no-skills` | 選擇 `unpack` 保留哪些 skills（`--include-skills` 是 `--skills` 的別名）；參見[選擇要解開的內容](#unpack-selection) |
| `--mcp`, `--exclude-mcp`, `--all-mcp`, `--no-mcp` | 對 MCP 伺服器做相同的選擇（`--include-mcp` 是 `--mcp` 的別名） |
| `--into DIR` | skills source 中接收解開後 skills 的子目錄（`unpack`） |
| `--force`, `-f` | `unpack`：取代該 plugin 並不擁有的 skills 與伺服器，並覆寫本機編輯。對已解開 plugin 的 `update` 與 `remove`：同樣覆寫或移除本機編輯。被取代或移除的 skill 會進入 trash。參見[擁有權](#unpack-ownership) |
| `--accept-audit`, `--skip-audit`, `--audit-threshold LEVEL`（`--threshold`, `-T`） | 解開後 skills 的 audit 選項（`unpack`；對已解開 plugin 的 `update`）。參見 [audit](#unpack-audit) |
| `--yes`, `-y` | 不再詢問，直接新增或變更 MCP 伺服器（`unpack`；對已解開 plugin 的 `update`） |
| `--json` | 機器可讀輸出；停用 TUI。失敗時以非零狀態結束：已輸出的計畫或結果會說明失敗，其他失敗（例如設定無效）輸出 `{"error": "..."}` |
| `--no-tui` | 停用互動式選單；同時遵循 `tui: false` |
| `--global`, `-g` | 全域 Skillshare 設定與原生使用者範圍 |
| `--project`, `-p` | 專案設定；Claude、Antigravity、Pi、OMP 或 OpenCode（絕不會回退到全域） |

JSON 輸出包含 source 路徑與原生識別碼。請勿在 source URL 中放入憑證。即使某次異動失敗，
仍可能回傳部分 target 的成功結果；只要有任一 target 失敗，CLI 就會以非零狀態碼結束。
重試前請先檢查結果。

## 解開 Agent Plugin {#unpack}

`unpack` 會從 [Agent Plugin](https://agent-plugins.org/specification)（根目錄有 `plugin.json` 的 source）中取出 skills 與可移植的 MCP 伺服器，把它們當作獨立資源保留。Skills 放進你的 skills source，MCP 伺服器放進 `mcp.servers`，因此一般的 `skillshare sync` 會把它們寫入每個已設定的 Agent。它不會安裝為原生 plugin；hooks、commands、agents 與不可移植的伺服器不會被解開，結果會把它們列為已略過。

```bash
skillshare plugin unpack owner/repo --dry-run --json              # 列出 plugin 包含的內容
skillshare plugin unpack owner/repo --skills review,lint --mcp docs
skillshare plugin unpack owner/repo --exclude-skills draft --all-mcp --target claude --target cursor
skillshare plugin unpack ./my-plugin --no-mcp --into my-plugin --name my-plugin -p
skillshare sync --all                                            # 交付給各個 Agent
```

`SOURCE` 可以是既有目錄、`owner/repo`、HTTPS Git URL 或 GitHub `tree` 連結；`--source-ref REF` 可固定 branch、tag 或 commit。當 source 含有多個 plugin 時，用 `--plugin NAME` 選擇其中一個。`--name NAME` 設定 Skillshare 記錄的名稱（預設：plugin 的名稱）；用同一名稱再次解開同一個 plugin 會改變它的選擇，但用該名稱解開另一個 plugin 會被拒絕。

沒有選擇類旗標時，`unpack` 在終端機中會詢問。使用 `--no-tui`、`--json` 或沒有終端機時，它會失敗並輸出該 plugin 的 skills 與伺服器；加上 `--dry-run` 則輸出這份探索結果並結束。`--dry-run` 搭配選擇時，會預覽這些項目，而不寫入設定、skills 或伺服器。`--json` 輸出結果（`bundle`、`items`、`skipped`、`warnings`）。

### 選擇要解開的內容 {#unpack-selection}

Skills 與 MCP 伺服器分別選擇。每一類最多指定下列其中之一：

| 旗標 | 意義 | plugin 之後新增的項目 |
|---|---|---|
| `--skills a,b` / `--mcp a,b` | 只取指定的項目（include 清單） | 回報為 `new upstream ... (not selected)`；不會加入 |
| `--exclude-skills a,b` / `--exclude-mcp a,b` | 除指定項目之外的全部 | 下一次 `update` 時加入；伺服器需要先[確認](#unpack-ownership) |
| `--all-skills` / `--all-mcp` | 全部（空的 exclude 清單） | 下一次 `update` 時加入；伺服器需要先[確認](#unpack-ownership) |
| `--no-skills` / `--no-mcp` | 這一類一個都不要 | 不會加入 |

兩類中至少要選擇一類，且 include 中的名稱若不在 plugin 裡會出錯。用不同的選擇再次執行 `unpack`，會加入新項目，並移除不再選取的項目。

`--target AGENT`（可重複或以逗號分隔）設定解開後的 MCP 伺服器寫入哪些 Agent；`--target none` 表示不寫入任何 Agent。未指定時，伺服器遵循 MCP 預設值。Skills 與 source 中的其他 skill 一樣，一律交付給所有目標。`--into DIR` 會把 skills 放在 skills source 的 `DIR/<skill>` 下，因此不會與你既有的 skills 衝突。如果 `DIR` 本身就是 skill 或 tracked repo，或位於其中，則會被拒絕，使用 `--force` 或 `--dry-run` 時也一樣。

### 擁有權與本機編輯 {#unpack-ownership}

解開後的 plugin 擁有它所寫入的 skills 與伺服器。Skills 標記在 skill 中繼資料裡，伺服器標記在本機的 plugin 狀態中（與 plugin 內容相同的專案伺服器，在全新 clone 中也會被辨識為已擁有）。

- 與 plugin 並不擁有的 skill 或伺服器同名時，`unpack` 會停止。`--force` 會取代它；被取代的 skill 會先進入 trash，因此可以還原。
- 自 plugin 寫入後被編輯過的 skill 或伺服器，會被 `update` 略過並回報為 `modified`。`update --force` 會覆寫它；被編輯過的 skill 會先進入 trash。
- 會新增伺服器，或改變伺服器執行或接收的內容（command、args、URL、`env`、headers 或 bearer token）的更新會停下來，直到你確認。`unpack` 會直接加入你選的伺服器，不會詢問；但上次解開之後 plugin 才新增的伺服器除外，除非你用 `--mcp` 指名。在終端機中 Skillshare 會詢問；否則請加上 `--yes` 重新執行。確認只對所顯示的 commit 有效，因此 source 若已前進，會被拒絕。
- 沒有終端機時（例如 CI 或排程腳本），或使用 `--json` 時，Skillshare 無法詢問。此時需要確認的 `update` 或 `unpack` 會以非零狀態結束，且不會為該 plugin 寫入任何內容；`update --all` 仍會更新其他 plugin。`skillshare plugin update --all --yes` 會在沒有人看過的情況下接受變更，因此請先用 `skillshare plugin update --all --dry-run` 列出它們。
- `skillshare uninstall`、`move`、單一 skill 的 `update` 與 dashboard 的 SKILL.md 編輯器會拒絕處理已解開的 skill，並指回這裡。要移除其中之一，請用 `unpack` 變更選擇。
- `skillshare mcp remove` 與 dashboard 的 MCP 移除對話框會拒絕處理 bundle 擁有的 server，並指回這裡。要移除其中之一，請用 `unpack` 變更選擇；`plugin remove` 會一併移除 bundle 的 skill 與 server。

### Audit {#unpack-audit}

每個 skill 在寫入前都會經過 audit。只要有 finding 達到或超過封鎖門檻，整個 unpack（或 update）會在寫入任何內容之前停止。門檻取自 `--audit-threshold`（`critical`、`high`、`medium`、`low`、`info`，或 `c|h|m|l|i`），否則與 `install` 相同：先取 `audit.block_threshold`，再取 `audit.profile` 對應的等級，最後取預設值。專案中未設定的項目取自全域設定。`--accept-audit` 會繼續執行，並把這些 finding 記錄為對所檢視的 commit 已接受，之後的 update 不會再因它們停下。`--skip-audit` 會略過掃描。兩者是不同的旗標：接受會留下紀錄，略過不會。

### 範圍與 `bundles` 紀錄 {#unpack-bundles}

`unpack` 遵循 `-g` 與 `-p`；兩者都不給時，若目前目錄有專案設定就用 project mode，否則用 global。每個解開後的 plugin 記錄在該範圍 `config.yaml` 的 `bundles:` 下（參見 [`bundles`](../targets/configuration.md#bundles)），它寫入的內容則記錄在本機的 state 目錄中。

若 skill 存放在專案內，解開後的 skills 與 `.metadata.json` 會加入 `.gitignore`，因此 Git 看不到它們。專案內的本機 plugin 來源會以專案相對路徑記錄。使用 `--config local` 或本機 plugin 來源位於專案外時，只忽略中繼資料，方便提交 skill 檔案。已經提交過的解開 skill 也會繼續讓 Git 看到。全新 clone 之後，執行 `skillshare plugin update --all -p` 即可還原這些 skills，前提是能存取 plugin 的 source。`plugin remove` 或變更選擇時保留下來的已編輯 skill 會變成本機 skill，Git 可以看到它。

### 日常指令 {#unpack-commands}

| 指令 | 對已解開 plugin 的作用 |
|---|---|
| `plugin list`、`plugin inspect NAME` | 列在 **Unpacked plugins (bundles)** 下，並附上它加入的 skills 與伺服器；`--json` 有 `bundles` 鍵。若 plugin 同時以原生方式安裝在 `plugins:` 下，會加上標記，因為 Agent 可能載入重複內容 |
| `plugin check [NAME]` | 回報 `up_to_date`、`update_available`、`conflict` 或 `modified`，以及 upstream 的新增項目；不做任何變更。若有同名的原生 plugin，`NAME --target` 會檢查原生 plugin |
| `plugin update NAME` 或 `--all` | 重新讀取 source、audit 並寫入變更；接受 `--dry-run`、`--source-ref`、`--force`、`--accept-audit`、`--skip-audit`、`--yes`、`--audit-threshold`。`--all` 會連同原生 plugin 一起更新已解開的 plugin。若有同名的原生 plugin，`NAME --target` 會更新原生 plugin |
| `plugin remove NAME` | 把 plugin 的 skills 移入 trash，移除它的伺服器與 `bundles:` 項目。你編輯過的 skill 或伺服器會保留（變成你的。在全域模式下，來自 git 或封存檔 source 的 skill 仍可從那裡更新）；`--force` 會連它們一起移除。`--dry-run` 可預覽。加上 `--target` 時只會移除原生 plugin 的綁定，保留同名的解包 plugin。 |
| `sync`、`sync plugins` | `sync plugins` 只處理原生 plugin。要交付已解開的 skills 與伺服器，請執行 `skillshare sync`（或 `sync --all`） |

`skillshare update` 與 `skillshare check` 不會動已解開的 skills；在其中指定該 plugin 的名稱會失敗，並提示改用 `plugin update` 或 `plugin check`。dashboard 在 [Plugins 頁面](./ui.md)管理它們。

## Target support

| Target | Format | Global | Project | Update |
|---|---|:---:|:---:|---|
| Claude Code | `.claude-plugin/plugin.json` | Yes | Yes | 原生更新。受管理的外掛內容有變、版本相同或留空時，以 `--keep-data` 重裝。已停用的外掛會略過，CLI 不支援此旗標時會阻止重裝。 |
| Codex | `.codex-plugin/plugin.json`、Agent Plugins 根目錄 manifest 或 Claude manifest | Yes | No | 重新整理已審閱的來源後再次 add，僅限在 Codex 中為啟用狀態 |
| Cursor | `.cursor-plugin/plugin.json` 或 Agent Plugins 根目錄 manifest | Yes | No | 取代已檢視的本機複本 |
| Antigravity Desktop | `.antigravity-plugin/plugin.json`、`.gemini-plugin/plugin.json` 或根目錄的 `plugin.json`（須明確指定名稱） | Yes | Yes | 取代已檢視的本機複本 |
| Pi | 含 `pi` resources 的 `package.json`，或帶有 `pi-package` 關鍵字與慣用 resource 資料夾 | Yes | Yes，需原生專案信任 | 重新整理受管理的 source 快照 |
| Oh My Pi | 以 marketplace 為基礎、具有原生相容 metadata 的本機/Git plugins，以及 `npm:` 套件 | 全新 cache 的安裝/重新安裝、匯入與限定 scope 的移除 | 在 OMP 的 project anchor | 更新會重新安裝到全新 cache；移除時保留共用 cache；沒有人使用的部分由 [`prune`](#omp-prune) 移除 |
| OpenCode | 含 SDK 依賴的 `package.json`、`.opencode/plugins/` 項目，或明確的 `--entry` | Yes | Yes | 重新整理受管理的 source 快照 |
| Herdr app | 無 plugin manifest 的 source 根目錄下的 `mods/<id>/main.js`，或以 `--entry` 指定的啟動器 | Yes | No | 取代 Skillshare 安裝的檔案 |

| Antigravity CLI | `.antigravity-plugin/plugin.json`、`.gemini-plugin/plugin.json`、根目錄的 `plugin.json`，或 `agy` 接受的 Claude manifest | Yes | No | 重新整理已檢視的 source，僅在原生啟用狀態已知且為啟用時 |
| GitHub Copilot CLI | `.plugin/plugin.json`、`.github/plugin/plugin.json`、Claude manifest，或 Agent Plugins 根目錄 manifest | Yes | No | 重新整理已檢視的 source，僅在原生啟用狀態已知且為啟用時 |
| Grok Build | `.grok-plugin/plugin.json` 或 Claude manifest | 僅限匯入/移除；安裝需要原生信任 | No | 以原生方式更新 |
| Muse Code | `.muse-plugin/plugin.json`、Claude 或 Codex manifest，或 Agent Plugins 根目錄 manifest | Yes | No | 重新安裝重新整理後的快照；在 Muse 中停用的 plugin 維持停用 |
| Kimi Code | `kimi.plugin.json` 或 `.kimi-plugin/plugin.json` | 僅限探索 | No | 未自動化 |
| Hermes | `.hermes-plugin/plugin.yaml` | 僅限探索 | No | 未自動化 |
| Devin | `.devin-plugin/plugin.json` | 僅限探索 | No | 未自動化 |

Kimi 的非互動式生命週期、Hermes 的 profile 清單/同意流程，以及 Devin 的本機清單/信任/雲端
區分，這些 adapter 尚未驗證。它們的格式會在探索階段顯示，但安裝功能會附上原因被停用。
source 宣告某個 target 不代表 Skillshare 就能管理它。`list --json` 與 `discover --json` 會包含
`targetDefinitions`，列出允許的操作；探索階段也會針對每種格式揭露 `targetInfo`，內容包含
版本、元件、進入點與驗證問題。損壞的 manifest 只會影響該 target；損壞的 catalog 則以警告方式
回報，不會隱藏有效的格式。

Claude Code 的 [mod](https://code.claude.com/docs/en/plugins/mods/overview) 只在 Claude Code 裡執行。Claude package 的 `hooks/hooks.json` 只列 `modules`、沒有 hook 事件時，其他讀取 Claude manifest 的 Agent 只會看到 package 裡 hooks 以外的部分；整個 package 只有 mod 時，就不會列給它們。

### 某個 Agent 的另一個帳號 {#accounts}

宣告為[某個 Agent 的另一個帳號](/docs/reference/targets/configuration#agent-config-dir)的 target 同時也是 plugin target，適用於 `claude`、`codex`、`opencode` 與 `pi`、設定了 `data_dir` 的 `muse`（見下文），以及 `config_dir` 為命名 profile 的 agent 目錄 `~/.omp/profiles/<name>/agent` 的 OMP 帳號（見下文）。Skillshare 會透過 `CLAUDE_CONFIG_DIR`、`CODEX_HOME`、`OPENCODE_CONFIG_DIR` 或 `PI_CODING_AGENT_DIR`（OMP profile 帳號使用 `OMP_PROFILE=<name>`），對該帳號的 config 目錄執行該 Agent 自己的 CLI：

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
```

```bash
skillshare plugin add owner/repo --target claude-work
skillshare plugin import demo@market --from claude-work
```

設定了 [`cli`](/docs/reference/targets/configuration#agent-config-dir) 的帳號會改用那個相容的 CLI，例如 Pi 帳號用 `omo`，並針對同一個 config 目錄執行。Pi 帳號還會設定 `SENPI_CODING_AGENT_DIR` 與 `OMO_CODING_AGENT_DIR`，因為 Pi 的 fork 會先讀這兩個變數，再讀 `PI_CODING_AGENT_DIR`。找不到 CLI 時操作會失敗；Skillshare 不會改用 Agent 本身的 CLI。

Muse 帳號在設定了 [`data_dir`](/docs/reference/targets/configuration#agent-config-dir) 時是 plugin target。Muse 把已安裝的 plugin 存放在 `$XDG_DATA_HOME/muse` 底下，而 `config_dir` 並未涵蓋這個位置，因此 Skillshare 執行 `muse` 時，會把 `XDG_CONFIG_HOME` 與 `XDG_DATA_HOME` 設為 `config_dir` 與 `data_dir` 上一層的資料夾。沒有 `data_dir` 的 Muse 帳號沒有 plugin，因為它的 Muse 會共用你自己的 plugin store。

```yaml
targets:
  muse-work:
    agent: muse
    config_dir: ~/.muse-work/muse
    data_dir: ~/.local/share/muse-work/muse
```

如果你用 `XDG_CONFIG_HOME=~/muse-config` 與 `XDG_DATA_HOME=~/muse-data` 啟動那個 Muse，就設定 `config_dir: ~/muse-config/muse` 與 `data_dir: ~/muse-data/muse`。

當執行 Skillshare 的 shell 中的 `XDG_DATA_HOME` 指向某個帳號的 store 時，`muse` target 會被阻止，因為它會把該帳號的 plugin 當作你自己的來管理。要管理你自己的 Muse plugin，請在沒有該變數的 shell 中執行 Skillshare。

當 OMP 帳號的 `config_dir` 是命名 profile 的 agent 目錄 `~/.omp/profiles/<name>/agent` 時，它也是 plugin target。Skillshare 會以 `OMP_PROFILE=<name>`（或帳號的 `cli`）執行 `omp`，並且只管理該 profile 的 plugin store、marketplace 註冊表與 cache。其他 OMP `config_dir` 不會改變 OMP 的 plugin 儲存位置，也不會成為 plugin target。如果 shell 中的 `OMP_PROFILE` 或 `PI_PROFILE` 選中了同一 profile，一般 `omp` target 會在該 profile 上被擋下。

該帳號沿用它所屬 Agent 的操作方式，並以自己的名稱保存自己的綁定，因此同一個 plugin 可以只裝在其中一個帳號。帳號只存在於 global 範圍：專案的 plugin 屬於該專案，而不屬於某個帳號。`--target` 與 `--from` 都接受帳號名稱，終端機選單與 dashboard 的 Plugins 頁面也會把它列在 Agents 旁邊。

### Cursor and Antigravity

這些 adapter 會將整個 plugin 複製到文件記載的本機探索目錄中，不需要 CLI 執行檔，也不會修改
marketplace registry：

- Cursor：`~/.cursor/plugins/local/<name>`；必須允許本機匯入。重新載入 Cursor 並檢查 Customize。
  已從 marketplace 安裝、名稱相同的 plugin 優先於本機複本。
- Antigravity desktop：全域為 `~/.gemini/config/plugins/<name>`；workspace 中為
  `.agents/plugins/<name>`（或既有的 `_agents/plugins/` 目錄）。若兩個 workspace 目錄都存在，
  請先整合它們。
  原生 manifest 的查找順序是 `.antigravity-plugin/plugin.json`、`.gemini-plugin/plugin.json`、根目錄的 `plugin.json`。若提供多個 plugin 的儲存庫含有 `.antigravity-plugin/marketplace.json`，`antigravity` 與 `antigravity-cli` 就只使用這份 catalog，不會改用 `.claude-plugin/marketplace.json`。
- 獨立的 **agy CLI** 有自己獨立的 plugin 儲存庫。`antigravity` target 管理的是 desktop/workspace
  的探索路徑，不是那個 CLI 的儲存庫。`agy` 只是 Skillshare target 的別名。使用
  `--target antigravity-cli` 代表獨立的 CLI；`--target agy` 則維持其既有的 desktop 意涵。

對這類本機套件請使用 `plugin add`。不支援匯入既有的本機資料夾或 marketplace 安裝。Skillshare
拒絕覆寫非自身擁有的資料夾、symlink，或本機已編輯過的受管理內容。plugin 的 hook 執行時留下的 Python `__pycache__` 資料夾不算編輯。明確的 Antigravity manifest
名稱能讓身分識別在 Git checkout 與快照之間保持穩定。

### Herdr app {#herdr-app}

`herdr-app` target 透過複製檔案來安裝 Herdr mod 與啟動器應用程式。它只支援 global，Skillshare 不會直接執行套件裡的程式碼。Herdr 的主目錄是 `$HERDR_APP_HOME`，未設定時為 `~/.config/herdr-app`。

在沒有 plugin manifest 或 marketplace catalog 的來源中，Skillshare 會找根目錄下的 `mods/<id>/main.js`，將 mod 安裝到 `<herdr home>/mods/<id>`。如果套件在大型儲存庫的子目錄，貼上包含 `mods/` 的 GitHub 資料夾連結；若只想選一個 mod，貼上它的 `mods/<id>/main.js` 連結。更新會沿用連結中的 ref，也可以用 `--source-ref` 指定其他 ref。

在 Dashboard 的**儲存庫或資料夾**欄位貼上連結並搜尋。安裝啟動器時，另外在 **Herdr 啟動器執行檔**填入路徑；安裝 mod 時留空。啟動器也可使用一般的 `package.json`。

找到多個 Herdr mod 時，可以多選或全選後一起預覽。每個 mod 獨立管理，不會匯入版面或主題。Herdr 根據 `place` 自動寫入的版面項目不會隨 mod 一起刪除。

單獨新增一個在 `mod.json` 中宣告 `left`、`right`、`top` 或 `bottom` 的 mod 時，預設勾選**在 Herdr 顯示 mod 面板**，CLI 不需旗標就會放置。保持 Herdr 開啟，預覽會包含安裝檔案，以及把面板加到正在使用的版面，重裝也一樣。視窗會停留在該版面上。官方 Skillshare mod 無論來自 Mod 套件或 Layout 套件，都以同樣方式加入按鈕和面板。已有的位置不會重複加入。Herdr 關閉時，Dashboard 和 CLI 都只會安裝檔案，並提示在 Herdr 開啟後再加一次該 mod；加上 `--place` 則會把這種情況視為錯誤。在 Dashboard 中，該 mod 的選單隨後會提供**在 Herdr 顯示面板**，只加入面板，並保留已安裝的檔案。若只想安裝檔案，請在預覽前取消勾選該選項（在 CLI 中加上 `--no-place`）。

Herdr 每次啟動都會替換自己內建的版面（`main`、`terminals`、`win98`），所以正在使用其中之一時，Skillshare 會先把它複製一次，命名為 `<name>-skillshare`，並切換到該副本。之後放置的 mod 都會加進這個副本；如果視窗已回到原版面，會再次切換到該副本。每個 mod 的節點都有自己的 ID（`skillshare-dock-<mod>`；官方 Skillshare mod 則是 `skillshare-toggle` 和 `skillshare-panel`），因此多個 mod 可以共用同一個版面而不會互相取代。

取消勾選 Herdr 後同步會卸載 mod，並從版面中取出它的節點，但保留套件紀錄；視窗不會移動。重新勾選並同步會重新安裝 mod 並把節點放回去。如果版面已變動、節點不再適用，mod 仍會安裝，結果中會說明這一點。**移除**只取出該 mod 自己的節點，保留你的修改和其他 mod。Skillshare 由 Herdr 內建版面複製出的副本，在沒有其他 mod 放在其中、且版面及其尺寸和主題都未被修改時，會先把視窗切回原版面再刪除；否則會保留。舊版本記錄的版面副本，若未修改，仍會照舊切換回去並刪除；已修改的會保留，只是去掉被移除 mod 的節點。需要切換版面時請保持 Herdr 開啟。

指向 mod 資料夾外部的連結不會被複製。

```bash
skillshare plugin add owner/herdr-mods --plugin my-mod --target herdr-app --no-tui -g
skillshare plugin add owner/lantern --entry bin/lantern-app --target herdr-app --no-tui -g
```

Lantern 這類啟動器應用程式需要 `--entry`，也就是 source 中執行檔的路徑。指令名稱取自 entry 檔名：`bin/lantern-app` 對應 `lantern-app`。Skillshare 會把 source 複製到自己的 state 目錄並顯示受管理的入口路徑。將指令指向該路徑；更新後路徑不會改變。啟動器只支援 macOS 與 Linux。

Skillshare 管理整個安裝資料夾，並在更新時替換。本機修改會封鎖更新與移除，直到你保存這些修改。安裝資料夾中的隱藏檔、`node_modules`、`__pycache__`不列入修改檢查；mod 根目錄的 `jsconfig.json` 和 `.d.ts` 檔案也不列入；更新不會保留它們。source 包含這些檔案時仍會複製。移除會刪除整個資料夾，包括產生的檔案。替換中斷時，請在重試前檢查提示的備份。

Skillshare 不會接管不是它安裝的 mod 或啟動器，也不提供 `import`。如果同名 mod 或啟動器已存在，`add` 會拒絕。先把它移開，再重新 add：

```bash
mv ~/.config/herdr-app/mods/my-mod ~/my-mod.bak
```

`update` 顯示安裝路徑，不代表 mod 已在執行。Herdr 會在檔案變更時重新載入 mod；請用 `herdr-app status` 確認。`place: none` 的 mod 不會自動放置，需要手動加到 layout 中。更新啟動器前，先關閉該應用程式的聊天與 readout，更新後再重新開啟。

在沒有 Herdr app 的機器上（主目錄不存在），`sync`、`check` 與 `update` 會略過 `herdr-app` 綁定（包括啟動器），不擷取任何內容，plugin 的其他 target 照常執行。綁定宣告會保留。在這樣的機器上 `add` 到 `herdr-app` 會被拒絕。`remove` 會刪除綁定而不建立主目錄，其他操作會略過該綁定。主目錄存在但不是資料夾時，這個 target 會被封鎖。

### Oh My Pi (OMP) {#omp}

OMP 使用自己的 marketplace 生命週期，而不是 Pi 的套件指令。Skillshare
管理已審閱的本機/Git plugin source，並匯入以 `name@marketplace` 識別的原生 marketplace 項目：

```bash
skillshare plugin add ./my-omp-plugin --target omp --dry-run --json -g
skillshare plugin add ./my-omp-plugin --target omp --no-tui -g
skillshare plugin import demo@my-market --from omp --dry-run --json -g
```

安裝需要 OMP **18.6.1+**、已審閱的本機/Git source、一個經過驗證且先前未使用過的 cache
目的地，以及尚不存在的 scope 本機 runtime 目的地。Runtime 套件名稱來自已審閱的 source，
而不只是 marketplace 名稱。既有的 module 目錄或連結會擋下安裝，而不會被取代；目的地會綁定
到預覽，並在安裝前再次檢查。Adapter 會讓 plugin 樹保持完整，使用原生 marketplace 安裝，並驗證產生的註冊結果。Catalog 優先使用 `.omp-plugin/marketplace.json`，只有在 OMP catalog 不存在時才退回
`.claude-plugin/marketplace.json`。OMP entry 可以指向在 `package.json` 宣告 `omp.extensions` 或 `pi.extensions`
的套件；即使 npm 名稱不同或未提供，也會使用 marketplace 的 plugin 名稱。
不同 catalog 將同名 plugin 放在不同目錄時，OMP 會保留自己的路徑、版本與 components。
文字 discovery 會分列不同 build；JSON 則保留一個邏輯 candidate，透過 `targetInfo` 提供各 target
的路徑與 metadata。target 版本不同或其中一個未知時，共用 `version` 為空；
不選 Agent 加入管理時不會記錄任意一個 build 的版本。只要 OMP catalog 存在，缺少或無效的 OMP entry 都不會退回 Claude build。預覽不會呼叫 OMP 原生的 `--dry-run`，因為它可能會寫入檔案。
套用前請先審閱 source：OMP 可能在下次啟動時於同一個 process 中執行 plugin 的 extensions
與 tools，且沒有 project 信任提示。安裝完成不代表這些資源已成功載入。

**npm dependencies：** `omp plugin install` 只複製 plugin，不會安裝 plugin import 的套件。
當 plugin 的 `package.json` 列有 `dependencies` 或 `optionalDependencies` 時，Skillshare 接著會在 OMP 安裝它的 cache 資料夾執行
`bun install --production --omit=peer --ignore-scripts`，所以 source 不需要附上 `node_modules`。bun 使用 plugin 自己資料夾裡的 lockfile；較大 repository 根目錄的 lockfile 不會被複製。
不執行任何 install script，包括 plugin 自己的 `postinstall`，因此含原生程式碼的 dependency 必須附上 prebuild。
OMP 自己提供 Pi runtime，所以略過 peer dependencies。這些 dependencies 不屬於已審閱的 snapshot。
執行 Skillshare 的電腦 `PATH` 上必須有 bun，否則安裝會被擋下。
bun 失敗時，Skillshare 會用下文的 scope 層級 adapter 把 plugin 從該 scope 再次移除，並保留 cache：
在該資料夾執行訊息中顯示的 `bun install` 指令查看原因，再重新同步。
更新會先移除舊版本再安裝新版本，所以更新失敗後，在那次同步之前該 scope 裡兩個版本都沒有。
更新會重新安裝到新的 cache，所以 dependencies 也會重新安裝。
cache 資料夾缺少 `package.json` 所列 dependencies 的 plugin（例如由較早版本的 Skillshare 安裝的，或 bun 安裝中斷的），`sync` 或 `update` 發現時會在計畫中說明，套用後在那裡執行同樣的 `bun install`。失敗時 plugin 維持原狀；沒有 bun 時，計畫只說明缺了什麼，其餘同步照常進行。`doctor` 也會回報這類 plugin。

**OMP 18.6.1+ 的共用 cache 限制：** 它的原生解除安裝與升級可能會刪除或取代仍被其他 project
參照的 plugin cache 檔案。18.13.0 之前，它們只檢查 user registry 與目前 project 的 registry。
從 18.13.0 起，它們也會檢查 OMP 的 `project_registries.json` 索引中的 project，
該索引只列出自該版本起安裝過的 project。兩者都無法確認這些操作對所有 project 是否安全。Skillshare 不會呼叫這些具破壞性的指令。
**Remove** 以及停用後同步，改用一個限定 scope 的 adapter，刪除該安裝的 registry 項目、
runtime 選取以及經過驗證的 `node_modules` 連結。Plugin 會從該 scope 解除安裝，而不只是停用。
共用 cache、marketplaces 與 plugin 設定會保留；沒有人使用的部分由 [`plugin prune`](#omp-prune) 移除。舊 cache 仍存在時，
重新安裝會自動選擇新的 marketplace/cache 身分，不會取代其他 project 可能使用的檔案。
無法讀取、被連結或不是目錄的 cache 目的地仍會被擋下。安裝至已註冊且歸屬已驗證的 marketplace 前會重新整理目錄。

移除需要經過驗證的 18.6.1+ metadata 契約、明確的 JSON，以及可證明的 runtime 連結所有權。
若存在原生註冊，即使綁定版本不同，它也必須 scope 相符，且版本與 cache 路徑經過驗證。真實的 module 資料夾、外部連結、npm 依賴衝突或不明確的 runtime 擁有者
都會被拒絕。若缺少 cache manifest，adapter 需要一個唯一的 runtime-lock 鍵，且其 scope 本機
連結指向該安裝的 cache；它絕不猜測 marketplace 名稱，也不會在實際 runtime 連結仍在時回報成功。
無法驗證的作用中安裝仍會被擋下。若原生解除安裝已經移除 cache、註冊以及 runtime 連結/選取，
Forget 只會移除過時的 Skillshare 綁定；其他 plugin 的 `node_modules` 目錄不會擋下它。
原生檔案變更會使預覽失效。部分完成的移除可以從保留的 cache 與綁定身分重試，不需要保存完整的
原生設定備份。Windows 上的寫入另外需要可驗證的私有 ACL；Skillshare 不會為了通過檢查而
變更權限。不會執行任何 extension 程式碼。

Adapter 會將 Skillshare 的移除操作序列化並檢查原生檔案的版本，但 OMP 的 plugin 指令
不參與它的鎖；請勿同時執行原生 plugin 變更。這不是原子性的多檔案原生交易。
更新絕不會執行 OMP 原生的 upgrade：它用同一個 adapter 移除這個 scope 的註冊，再把已審閱的 commit
安裝到全新的 cache identity，因此保留的 cache 會繼續留給其他專案。移除前會先下載並檢查該 commit：
讀不到 source 時，舊的安裝維持原樣，更新回報為失敗。移除後安裝失敗時，綁定會停在 `pending: install`，
下一次 `update` 會完成它。無法驗證移除時，更新會被擋下；
`update --all` 會回報失敗與原因，並繼續處理其他目標。匯入的程式碼絕不會在沒有已審閱 source 的情況下升級。

Project 操作要求所選的根目錄與 OMP 原生的 project anchor 相符；絕不會默默改為全域安裝或
安裝到上層 project。命名 profile 以 `OMP_PROFILE` 或 `PI_PROFILE` 選擇（只要定義了
`OMP_PROFILE` 就以它為準；`default` 或空值選擇預設 profile）。每個命名 profile 都有自己的
plugin store、marketplace 註冊表與 cache，位於 `~/.omp/profiles/<name>/`（若該 profile 目錄存在於
XDG 資料根目錄下，則位於該處），Skillshare 只操作選中的 profile。以 `agent: omp` 與
`config_dir: ~/.omp/profiles/<name>/agent` 宣告的 OMP 帳號會作為固定到該 profile 的 plugin target
提供；其他 config 目錄不會改變 OMP 的 plugin 儲存位置，也不會成為 plugin target。當選中的 profile
已由某個 OMP 帳號 target 管理時，一般的 `omp` target 在該 profile 上會被擋下，避免兩者管理同一個
store；請改用該帳號 target 或選擇其他 profile。宣告帳號之前由一般 target 安裝在那裡的
plugin 仍歸一般 target 管理：請在選中該 profile 時用 `--target omp` 移除，再加到帳號。帳號只存在於
global，因此 project 模式一律跟著選中的 profile。由於一般 `omp` target 每個 plugin 只保留一份本機
receipt，把 `OMP_PROFILE`/`PI_PROFILE` 切換到另一個 profile 後，該 plugin 的 sync、import 與 remove
會被擋下並提示 `Native account or scope changed`；若要在多個 profile 中管理同一個 plugin，請為每個
profile 宣告一個 OMP 帳號 target。plugin 管理跟隨選中的 profile，而一般 `omp` target 的 skills 與 MCP
仍使用預設的 `~/.omp/agent`（除非設定了 `PI_CODING_AGENT_DIR`）。`PI_CONFIG_DIR`，
以及預設 profile 中的 `PI_CODING_AGENT_DIR`，仍會擋下 plugin 管理。原生 cache 位置變動會使既有預覽失效。

原生的 npm/Git/link 套件會出現在清單中，但不會作為 marketplace plugin 匯入。請在 OMP 中
管理這些套件，或依下方說明用 Skillshare 加入 npm 套件。請勿另外把 plugin 的 extensions、
hooks、skills 或 MCP 項目複製到 Skillshare 的其他資源中。

#### 清理舊的 OMP marketplace {#omp-prune}

OMP 每次更新都會安裝到新的 marketplace 與 cache 身分，並保留舊的，因為其他 project 可能仍在使用。`plugin prune` 會移除沒有人使用的部分：

```bash
skillshare plugin prune --target omp --dry-run -g   # 列出將被移除的內容
skillshare plugin prune --target omp -g             # 移除
```

每次執行只處理一個 plugin store。若是 [OMP 帳號](#accounts)，請傳入它的名稱，例如 `--target omp-work`。

只有此設定建立的 marketplace 才是候選：從此設定的快照資料夾註冊的 `skillshare-*` marketplace，或快照仍在的 cache 資料夾。若此設定的 plugin 狀態仍指向它、OMP 將它列為已安裝，或下列任一來源以 registry 項目或 `node_modules` 連結參照其 cache，就會保留：

- user plugin registry；
- project 模式下目前 project 的 registry；
- OMP 的 `project_registries.json` 索引中的每個 project；
- 此機器上任何 Skillshare 設定安裝過 OMP plugin 的每個 project。

對每個要移除的項目，Skillshare 會執行 `omp plugin marketplace remove`，它只會刪除註冊與 OMP 的 catalog 副本，接著刪除其 plugin cache 資料夾與快照。若其中任一 registry、索引或 plugin 狀態無法讀取，就不會移除任何東西。兩個來源都不知道的 project 不會被檢查：例如在 18.13.0 之前的 OMP 版本中，你自己用 `omp plugin install` 安裝了 Skillshare marketplace 的 plugin 的 project。其他設定建立的 marketplace（例如某個 project 自己的）留給該設定的 `prune` 處理。

在終端機中，prune 會列出將移除的內容並先詢問；使用 `--no-tui` 或 `--json` 時不詢問直接移除。`--json` 會回報 `removed` 與 `kept` 項目，包含其 cache 資料夾、快照與大小。`update` 不會執行 prune。

#### Oh My Pi 的 npm 套件

`plugin add npm:<套件>` 也能把發布在 npm 上的套件安裝到 OMP，scope 可為使用者或專案：

```bash
skillshare plugin add npm:@scope/package --target omp --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target omp --no-tui -p
```

OMP 自己的 `omp plugin install --scope project` 不接受 npm 來源，Skillshare 也不會用 npm 來源執行它。
Skillshare 改為向公開的 npm registry（`registry.npmjs.org`）查詢套件、下載它的 tarball，
用 registry 發布的 sha512 integrity 驗證，再解開。預覽會列出這份副本，OMP 透過上方的 marketplace 流程安裝它，
接著執行 bun 步驟安裝它的 npm 依賴。不會執行任何 install script。套件的 `package.json` 必須宣告
`omp.extensions` 或 `pi.extensions`；否則 OMP 那一列會被擋下，同一次 add 中的 Pi target 仍會安裝。套件包含多個 plugin 時，請用
`--plugin` 選擇其中一個。tarball 中的連結與其他特殊項目會被略過；項目路徑跳出套件範圍時，整個套件都會被拒絕。

OMP 只接受單獨的套件名稱（使用 npm 的最新版本），或精確版本，例如 `npm:<套件>@1.2.0`。版本範圍或標籤會被拒絕，
因為它們在預覽之後可能改變。如果 npm 在預覽與套用之間發布了新版本，套用時會要求你重新預覽。
`check` 會拿記錄的版本和 npm 最新版比較，不會下載套件；`update` 會用和其他 OMP 來源相同的重新整理流程安裝新版本；
以精確版本加入的套件會維持在該版本。即使 `.npmrc` 為這個套件指定了其他 registry，Skillshare 仍一律向公開 registry 查詢，
因此只發布在私有 registry 的套件無法加入 OMP。

同時用 Pi 與 OMP target 加入時只會記錄一個套件。Pi 會下載自己的副本並執行它的 install script，
如 pi.dev 的 npm 套件所述；OMP 則安裝 Skillshare 下載的那份副本。`import --from omp` 仍不會匯入 OMP 用 bun 安裝的 npm 套件。

#### 選擇獨立的 OMP extension

開啟 OMP target 的 **Extensions** 分頁，即可檢視以檔案為單位的選取。卡片依來源與 scope
分組檔案：plugin 依檢查到的套件根目錄分組，其他檔案則依目錄分組。檔案清單一律顯示。
Plugin 卡片使用套件圖示，標題為取自原生套件身分的 `Plugins · <name>`，而不是 extension
資料夾名稱。已知的 manifest 版本與 scope 會保持顯示，並以 **Open Plugins** 導覽圖示取代
重複的來源標籤。共用資料夾以相對於 plugin 的路徑顯示，完整檔案路徑放在提示中。**Details**
使用與 Pi 相同的兩欄標籤版面，顯示完整 source、原生名稱、選取識別碼與附註。缺少身分
metadata 時會退回顯示檢查到的資料夾；不會猜測套件身分或版本。唯讀的原因，以及前往 Hooks
或 Plugins 的連結，會與各項目一起顯示。支援的獨立 module 有開關；**Preview** 會顯示變更，
**Apply** 只會在所選的原生 YAML 設定檔中寫入 `disabledExtensions`。Global、project 與明確
設定的帳號目錄彼此獨立。編輯器會保留無關的 YAML 與註解，在 OMP 原生的鎖下再次檢查已審閱的
版本，並拒絕過時或忙碌中的寫入。

編輯選取需要所選 launcher 背後有可驗證的 OMP **18.6.1+** 套件。無法識別的版本、獨立執行檔
與包裝 launcher 維持唯讀。這項檢查只讀取套件 metadata，不會執行 OMP。同名的 module 群組、
繞過停用名稱篩選的明確檔案、環境中的 `hooks/pre|post` factory、不確定的選取以及連結路徑
都是唯讀。由 Hooks 擁有與由 plugin 擁有的項目，交由各自的管理功能處理。

備份會在 Skillshare state 目錄的 `omp-extensions/backups` 下記錄變更前後的選取與設定雜湊，
不包含無關的 YAML 值或憑證。它是選取的復原紀錄，不是整份設定的還原。套用成功描述的是磁碟上
的設定，而不是正在執行的 extension；重新啟動或重新載入仍需在 OMP 中進行。

### Pi and OpenCode

Pi 保留同一套件的第一筆全域登錄與最後一筆 project 登錄。若較早的全域來源或較晚的 project 來源無法確認 identity，Skillshare 無法證明哪筆登錄有優先權，因此可能被覆蓋的項目（包括繼承的 project delta）會保持 Unknown／唯讀，不會藉由刪除 URL query 來猜測 identity。不受這項不確定性影響、已確認的項目仍可編輯。

Pi 使用 `pi install` / `pi remove`；清單讀取的是文件記載的套件設定，不會載入 extension 程式碼。
會遵循 `PI_CODING_AGENT_DIR`。Pi 的專案信任必須在 Pi 中自行建立；Skillshare 不會替你傳遞
`--approve`。

#### pi.dev 的 npm 套件

`plugin add npm:<套件>` 會透過 Pi 本身安裝發布在 npm 上的套件，例如 [pi.dev](https://pi.dev/packages) 列出的套件：

```bash
skillshare plugin add npm:@scope/package --target pi --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target pi --no-tui -g
```

Pi 會下載套件並執行它的 install script，Skillshare 無法事先檢查內容；加入前請先在 pi.dev 或 npm 確認套件。`discover` 不接受 npm 來源，npm 來源也不接受 `--source-ref` 或 `--entry`；除非選了 OMP target，否則也不接受 `--plugin`。只有 Pi target（包括執行 `pi` 的 Pi 帳號）與 Oh My Pi 能接受 npm 來源；Oh My Pi 的安裝方式不同，請見 Oh My Pi 的 npm 套件。執行其他執行檔的 Pi 帳號，請用那個執行檔安裝後再匯入。搭配 `--project` 時，Pi 會把套件裝進專案的設定；專案一旦有 `.pi` 資料夾，要先在 Pi 信任這個專案，Pi 才會修改它的套件。

Pi 每個套件名稱只保留一筆。Pi 已經有相同來源時，`add` 會匯入它；同一套件的其他版本則會安裝，由 Pi 替換那一筆的來源。`update` 會執行 `pi update`，但釘在精確版本的套件 Pi 會維持原版本，請改用新版本重新加入。對於沒有指定版本就加入的套件，`check` 會拿已安裝套件 `package.json` 裡的版本，和公開 registry 上 npm `latest` 標籤指向的版本比較；`update` 遇到已經是該版本的套件時不做任何事。帶版本範圍或標籤加入的套件、被環境變數或 `.npmrc` 指向其他 registry 的套件，或版本不是單純 `X.Y.Z` 的套件，會顯示為需要在 Pi 裡檢查。dashboard 會在 Plugins 頁面和 Pi target 的 Extensions 分頁顯示每個 Pi 套件的已安裝版本。如果你關掉了套件裡的某些 extension，Pi 會把這些規則保留到新版本，Skillshare 也會重新記錄，之後重裝時會還原。已經由另一個 Skillshare 套件管理的 Pi 套件會被拒絕，請改為更新或移除那一個。

在 dashboard 的新增對話框，可以直接貼上 `pi install npm:<套件>` 指令或套件的 pi.dev 網址，兩者都會轉成對應的 `npm:` 來源。

#### 選擇套件的 extension

在 dashboard 中，`pi` 與 Pi 帳號的 target 頁面有一個 **Extensions** 分頁。它列出該 target 的 `settings.json` 中每個套件項目，以及其篩選規則選取的 extension。由 Skillshare 管理的套件使用套件圖示與 `Plugins · <name>` 標題，與 OMP plugin 卡片一致。它們保留已安裝版本、scope 以及相關的專案覆寫形式；導覽圖示會開啟 Plugins。未受管理的 Pi 套件保留其原生身分與 Pi 圖示。這種呈現方式不改變所有權或 extension 選取規則。Extension 列一律顯示；**Details** 會另外顯示 source 與篩選規則。開關會在該項目的 `extensions` 清單寫入一條精確的 `+path` 或 `-path` 規則；但如果刪除該檔案自己的精確規則就能得到開關要的狀態，開關會改為刪除那條規則，所以把檔案切回其餘規則選取的狀態時不會留下規則。**Remove rule** 只在開關不會刪除規則時顯示，它會刪除該檔案的精確規則（無論寫成相對或絕對路徑），之後該檔案依其餘規則決定；結果會顯示在預覽中。套用前一定會先顯示預覽，而且只修改這些清單：項目的其他鍵、`skills`、`prompts` 與 `themes` 篩選規則、glob 與 `!` 規則，以及檔案的其餘部分都維持原樣。字串項目會變成 `{"source": ...}`，以便放入規則。對字串項目，Pi 只從套件的 `pi` manifest 讀取 skills、prompts 與 themes；物件項目則會在 manifest 沒列出時，從套件的 `skills`、`prompts`、`themes` 資料夾載入它們。有這類資料夾的套件，其字串項目是唯讀的，因為 Skillshare 無法確認轉換後這些資源維持原狀。指向單一檔案的來源也是唯讀的，因為 Pi 會直接載入它並忽略篩選規則。如果預覽後檔案已被修改，或 Pi 正持有設定鎖，就不會寫入任何內容。寫入期間 Skillshare 會以和 Pi 相同的方式持有這個鎖，一旦失去就不寫入。每次套用前都會保存一份變更的 extension 清單及檔案變更前後雜湊的紀錄。成功套用的紀錄會保留，不會自動清理；套用失敗時只移除該次新建的紀錄。這不是 `settings.json` 的副本，無法用來還原整份設定檔。這個分頁會列出設定裡的所有套件，包括直接用 Pi 安裝的，例如 [pi.dev](https://pi.dev/packages) 上的 `npm:` 套件。Skillshare 只透過 `plugin` 安裝與移除套件：`plugin add` 接受本機目錄、Git 來源或 [npm 套件](#pidev-的-npm-套件)，`plugin import --from pi` 則可接管用 Pi 安裝的套件。

Skillshare 讀取套件時不會執行它們，因此這個分頁顯示的是設定選取了哪些檔案（開關與選取附註），而不是 Pi 是否已載入它們；套用後請重新載入 Pi。設定指名但套件中不存在的檔案會標示為不存在。Skillshare 無法判斷的選擇會顯示**無法判斷**，並附上原因與修改方式，絕不猜測開或關。編輯需要該 target 自己的 Pi 是 0.99.2 以上（以 Pi 本身驗證過的最舊版本），且設定是嚴格的 JSON；較舊的版本為唯讀，分頁會顯示偵測到的版本。執行其他程式的 Pi 帳號為唯讀，Skillshare 也不會執行它。清單為 `[]`（不載入任何檔案）的項目是唯讀，由 Skillshare 無法評估的模式（例如 `?` 對上 emoji）決定的 extension 也是唯讀。來源為空的項目，或來源、規則中含有未配對的 UTF-16 surrogate 跳脫或無效 UTF-8 的項目，因為 Skillshare 無法和 Pi 一樣準確讀取，會維持原樣並設為唯讀。Pi 只採用套件的第一個全域項目，所以當 Skillshare 無法讀取那個項目時，同一套件後面的項目也是唯讀。

同步到 Pi 的專案在專案頁面上也有這個分頁。它顯示專案設定疊加在全域設定之上後，每個套件選取的內容，並標示是繼承自 `pi (global)` 還是專案覆寫。開關只會把規則存到專案的 `.pi/settings.json`，做法和 `pi config` 相同：全域套件會得到一個專案項目 `{"source": ..., "autoload": false, "extensions": [...]}`，只改變它指名的檔案，全域項目維持原樣。本機來源會寫成相對於 `.pi` 的路徑，npm 或 git 來源則照全域設定的寫法。移除這類項目的最後一條專案規則時，只有不會讓較早登錄的 filters 生效才移除該項目；否則保留空的 winning override。只有明確的 JSON `false` 才表示 delta，`autoload: null` 不是 `false`。沒有對應全域項目、且 `autoload: false` 的專案項目只會載入它用 `+` 指名的檔案。檔案與其 `.pi` 資料夾只會在套用時建立。全域設定與 Pi 的 `trust.json` 永遠不會被寫入，Skillshare 也不會替你信任專案：Pi 只有在信任專案時才會使用專案設定。含有憑證或查詢字串的全域來源不會被複製到專案，所以該套件在專案中是唯讀；專案設定中有 Skillshare 無法讀取的項目時，所有套件都是唯讀。套用時會持有 Pi 對專案檔案的鎖，並在寫入前再次檢查兩個設定檔與套件。Pi 自己的 `extensions` 資料夾中的 extension（包括 [extras](./extras.md) 連結到那裡的檔案）以唯讀方式列出，並說明在哪裡修改；專案會列出自己的資料夾（Pi 只有在信任專案時才會讀取）和全域資料夾。

OpenCode v1 將受管理的進入點檔案、v2 將 package 目錄作為 file URL 註冊到 `opencode.json` 或既有的 `opencode.jsonc` 中，
並保留註解與無關的項目。Version 1 使用 `plugin`；version 2 使用 `plugins`。會遵循
`XDG_CONFIG_HOME` 與絕對路徑的全域 `OPENCODE_CONFIG`；模糊或不支援的覆寫會被拒絕。Skillshare 向 OpenCode CLI 查詢版本來選擇 schema：優先用 [`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli) 指定的 CLI，否則用 PATH 上的 `opencode`，再否則用 OpenCode Desktop 內附的 CLI。
[`hooks`](./hooks.md) 在同一個 `plugins` 陣列中註冊的 v2 目錄套件（`plugins/skillshare-NAME`）歸 hooks 所有；`plugin list` 與 `plugin import` 不會顯示它。

本機 OpenCode v1 source 需要建置好的進入點（`main`、字串形式的 root export，或 `index.js`）。v2 使用目錄載入器：需要 `name` 加字串形式的 root 或 `./server` export，或根目錄的 `server`/`index` 檔案（`.ts`、`.tsx`、`.js`）。`--entry` 不會覆寫 v2 的目錄載入；條件式或後備形式的 server export 會被拒絕。`@opencode-ai/plugin` 與 `@opencode/plugin` 都能識別 OpenCode package。manifest 與依賴要求保持不變。Skillshare 不會執行建置腳本，也不會將依賴安裝進 source。
註冊成功不代表模組已成功載入；請在重新載入後檢查 OpenCode。

全域 npm 登錄沒有 managed cache 時顯示 Unknown／唯讀，不代表尚未安裝；Pi 可能使用 Skillshare 不探查的 legacy global npm/pnpm 路徑。

匯入接受一般 Pi source，以及Pi 0.99.2 以上來源與選項格式受支援的 filtered object。預覽只顯示保留的欄位名稱，不顯示 opaque 值。匯入不修改原生設定或已安裝檔案；原始項目保存在 Skillshare 私有狀態，本機安裝紀錄僅存 digest。sync/update 保留現有項目；解除安裝前保存最新選項，重新安裝時先恢復 object，避免暫時以預設規則啟用其他資源。同一次 Apply 批次恢復時，只接受此次操作自己寫出的精確內容；其他設定變動仍會阻止後續恢復。這些 bindings 必須保留私有狀態：紀錄遺失、被修改或屬於其他 target 時拒絕恢復。Windows 的新登錄目錄以受保護的 owner/SYSTEM ACL 建立。現有目錄與紀錄若允許目前使用者及特權 SYSTEM/Administrators 以外的主體存取，或無法驗證 ACL，便拒絕匯入或恢復。不會修改現有 ACL；請保留紀錄，由擁有者修復存取保護後再重試。不確定的來源或優先序、不支援的編碼，以及 Pi 會正規化的本機參照仍為唯讀。一般 OpenCode 項目可匯入，filtered OpenCode 項目仍拒絕。超過 Pi 10 秒過期門檻的空鎖目錄，只有 inode 與 mtime 未變動時才能回收；新鎖、更新或被替換的鎖、非空目錄、檔案與 symlink 一律保留。過期不代表擁有者已終止，最後檢查與移除不是原子 CAS。已匯入的 Pi 套件在全域模式下以 `pi update SOURCE` 更新，並保留其設定項目；專案中的則要在 Pi 裡更新，因為 `pi update` 也會動到全域套件。已匯入的 OpenCode v1 套件會在其原生工具中更新。OpenCode
v2 的全域 package 匯入可以使用其原生更新指令；匯入的本機目錄由你在來源位置更新，不執行依賴安裝器；專案匯入則必須以原生方式更新，因為 v2 的更新指令是
全域性的。
OpenCode 在還沒載入 plugin 的資料夾中執行更新時，會回覆 `Plugin is not configured`（[anomalyco/opencode#54654](https://github.com/anomalyco/opencode/issues/54654)），
因此 Skillshare 會每隔三秒重新執行更新，最多三次，之後才回報這個錯誤。OpenCode 設定裡已經沒有的 package 會被略過。

```bash
skillshare plugin add ./cursor-plugin --target cursor --no-tui
skillshare plugin add ./agy-plugin --target agy --no-tui -p
skillshare plugin add ./pi-package --target pi --no-tui
skillshare plugin add ./opencode-package --target opencode --no-tui
skillshare plugin import npm:my-pi-package --from pi --name my-package --no-tui
```

## Refs and explicit entries

**Add plugin** 在來源旁可填選填的 Git ref；偵測不到 OpenCode entry 時，可在 OpenCode 那一列填寫。一般的引導流程可以留空。
終端機精靈接受相同的旗標；自動化流程則可以使用：

```bash
skillshare plugin discover obra/superpowers --source-ref v6.3.0 --json
skillshare plugin add owner/repo --source-ref v1.0.0 --target copilot --no-tui
skillshare plugin add ./package --entry dist/plugin.js --target opencode --no-tui
skillshare plugin add ./lantern --entry bin/lantern-app --target herdr-app --no-tui -g
skillshare plugin update review --source-ref v1.1.0 --target claude --dry-run --json
```

共用綁定會記錄 `source_ref`；解析後的 `commit` 保存在本機記錄。安裝使用的是已檢視過的 commit；`check` 與
`update` 會重新解析設定的 ref，因此某個 branch 可以持續前進，而 commit 仍維持固定。沒有設定 ref 時，`check` 會先問遠端預設 branch 指向哪個 commit，只有和已安裝的 commit 不同時才下載來源。`--revision`
是預覽用的 token，不是 Git ref。`--entry` 是相對於各候選項套件根目錄的路徑，且必須已經存在；
它不會觸發 build 或 package manager 安裝。

Copilot 與 Antigravity CLI 的安裝使用已檢視過的本機快照。匯入沒有可供重新安裝的已檢視 source：
移除後，請在原生用戶端中安裝並再次 sync。Grok 也需要原生信任才能安裝/重新安裝。Skillshare
絕不會提供原生信任核准旗標。

Muse Code 以 `muse plugins install` 安裝已檢視的快照，並以 `muse plugins remove` 移除，移除時會保留 plugin 的資料目錄。Muse 只讀取一份 manifest，順序為：Agent Plugins 根目錄的 `plugin.json`、`.muse-plugin/plugin.json`、`.claude-plugin/plugin.json`，最後是 `.codex-plugin/plugin.json`。對於 Claude 或 Codex 套件，它會執行 skills、commands、hooks 與 MCP server，因此一個都沒有的套件不會提供給 Muse。skills 與 commands 在 plugin 安裝後即可使用。hooks、MCP server 與 agent 定義在你執行 `muse plugins approve` 之前維持關閉，Skillshare 絕不會執行這個指令；套件的任何變更都會讓已核准的項目回到待檢視狀態。Muse 會拒絕 MCP server 不是 stdio 或設定了 `env` 的 plugin；錯誤訊息會指出可查看原因的 `muse plugins validate` 指令。Muse 的 plugin 名稱為小寫，因此名稱不符的套件會被阻止。當 Muse 中已有同名、且從你自己的資料夾安裝的 plugin 時，Skillshare 不會覆蓋安裝或移除它，會保持其不動。你在 Muse 中停用的 plugin，在更新後，或在 `manage` 或來源變更取代它之後，仍保持停用。Muse 的 plugin 僅限 global，因為 Muse 的 project 範圍仍會安裝到你自己的 plugin store。

## Compatibility and boundaries

- Claude 需要其原生的 `.claude-plugin/plugin.json` 套件。
- Codex 接受 `.codex-plugin/plugin.json` 以及可辨識的可攜式根目錄 `plugin.json` 套件。兩者都有的套件，Codex 會從可攜式根目錄 `plugin.json`
  安裝，所以 Skillshare 預期該 manifest 的版本，沒有版本時預期 `1.0.0`。兩者都沒有、
  但有 `.claude-plugin/plugin.json` 的套件也會提供給 Codex：Codex 會自行讀取該 manifest，
  只使用它支援的部分，例如 skills 與 MCP 伺服器，所以 Claude 的 agent 不會提供給 Codex。
  沒有這些部分的套件（例如只有 agent）不會提供給 Codex。
  Skillshare 不會轉換或改寫套件。和 Codex 一樣，格式錯誤或無關的根目錄 `plugin.json` 會被忽略。
  明確的 `.codex-plugin/plugin.json` 或可辨識的 Agent Plugins 根目錄 manifest，即使無效、
  不支援或是連結，也不會被 Claude manifest 取代。
- Source 可能包含帶有本機 plugin 項目的 marketplace。原生 catalog 會依 plugin 名稱合併，
  並保留各 target 的套件路徑；外部項目會附上說明，指引你直接加入其 repository，或以原生方式安裝後
  再匯入。以指令為基礎的 source 不會自動核准。
- 完整的 source 快照會保留 plugin 腳本、資產，以及安全的相對 symlink（包含
  `AGENTS.md → CLAUDE.md`）。絕對路徑、逃逸路徑、懸空、循環，以及參照 `.git` 的連結與特殊檔案
  都會被拒絕；source 上限為 20,000 個檔案與 100 MiB。 若市集超過上限，只複製目錄清單、選取的外掛資料夾與連結所需的檔案。單一套件與所有選取項目的總和都必須符合上限。
- 原生安裝不代表已在執行期啟用。請重新啟動/重新載入該 Agent，並在該 Agent 中完成驗證或
  hook 信任。
- Codex 會從 `PATH` 執行 `codex`。不在 `PATH` 上時，Skillshare 會依序嘗試 Homebrew 的
  `/opt/homebrew/bin` 和 `/usr/local/bin`，再來是 Codex 桌面 app 內附的 CLI
  （macOS 的 `ChatGPT.app` 或 `Codex.app`、Windows 的 `%LOCALAPPDATA%\OpenAI\Codex\bin`）。Codex 裝在其他位置的機器，
  請設定 [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)。自己設了 `cli` 的帳號不會進行搜尋。
- 此 adapter 不提供 Codex 原生的專案安裝。全域 Codex 安裝的 sync 選擇仍然可用。
- Codex 沒有 update 指令，因此更新會以重新整理後的快照再次 add 該 plugin。add 一定會啟用它，所以在 Codex 中被停用的 plugin 會被略過。匯入的 Codex plugin 會以 `codex plugin marketplace upgrade NAME` 更新，這會重新安裝 Codex 從該 marketplace 安裝的所有 plugin，Codex 啟動時也會這麼做。
- 更新會回報失敗的 target 及其原因，同時繼續處理正常的 target；有意略過的目標仍待後續 sync 處理。預演會輸出完整計畫，失敗時以非零狀態結束；隔離的失敗在 JSON 中包含 `failed: true`。
- 更新匯入的 Claude plugin 時，Skillshare 會先重新整理 marketplace。如果安裝的版本沒變，結果會顯示 `unchanged`。
- 匯入的 plugin 會保留其原始的 marketplace 身分。對於沒有 source 的匯入 plugin，`check` 無法
  推斷是否有新版本可用，但 Pi 的 npm 套件會向 npm 檢查。若匯入的 Claude 或 Codex plugin 的原生 marketplace 已經不在，
  sync 和 update 會略過該 target 並說明原因。新機器即使有同名 marketplace，仍需要明確在本機匯入，除非 binding 宣告了 [native ID](#native-ids)。請在 Agent 中恢復該 marketplace，或移除該
  target 後從 source 重新加入 plugin；Skillshare 不會自行把匯入的 plugin 改到其他 source。
- Skillshare 會替每個受管理的 Claude/Codex plugin 註冊一個 marketplace，命名為
  `skillshare-<plugin>-<hash>`（較早的安裝維持 `skillshare-<hash>`）。移除或排除該 plugin 時，
  即使 plugin 已經不在，也會一併移除這個 marketplace；清理失敗會在下次 sync 重試。若
  marketplace 不見了，update 會重新註冊。位於其他路徑的同名註冊與匯入 plugin 的
  marketplace 不會被動到；快照與原生快取會保留。
- 這些註冊指向本機的 Skillshare 狀態目錄，user 與 project 設定都一樣。透過 Git 或 dotfile
  管理工具共享 Agent 設定，會把其他機器上不存在的路徑帶過去；請在每台機器上從 source
  加入 plugin。
- Claude 也會把 skills 目錄裡帶有 plugin manifest 的 skill 資料夾讀成名為
  `<name>@skills-dir` 的 plugin，而且同名的 plugin 只載入一個。新增同名的 Claude plugin 時，
  預覽會說明這點：Claude 會載入該 plugin 並略過那個 skill 資料夾，直到其中一個改名或移除。

原生生命週期已在 Claude Code `2.1.276`、Codex CLI `0.154.0`、Pi `0.85.1`，以及 Copilot CLI
`1.0.86` 上驗證過。Antigravity CLI `1.2.6` 則以獨立的原生安裝/清單/移除操作進行檢查。OpenCode
`1.18.31` 用於驗證版本感知的註冊；v2 schema 則由 fixture 測試涵蓋。Cursor、Antigravity 與 Herdr app 的
檔案系統生命週期已在獨立目錄中測試，但不宣稱涵蓋 GUI 執行期的啟用。已安裝的指令 capability
與清單 schema 會在執行期檢查；不支援的操作會附上說明並被封鎖。

## Official format references

- [Cursor local plugins](https://prod.cursor.com/docs/plugins)
- [Antigravity desktop plugins](https://www.antigravity.google/docs/plugins)
- [Antigravity standalone CLI plugins](https://www.antigravity.google/docs/cli/plugins)
- [Pi packages](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/packages.md)
- [OpenCode v1 plugins](https://opencode.ai/docs/plugins/)
- [OpenCode v2 plugins](https://opencode.ai/v2/docs/plugins)

## 清理 plugin 舊副本 {#prune-copies}

Skillshare 會把它安裝的每個 plugin 存一份副本在 `<StateDir>/plugins/<config-path-hash>/`，Agent 就從那裡載入 plugin。更新或移除 plugin 後，舊副本可能會留下來。不指定 target 的 `plugin prune` 會把沒有人使用的副本移到[垃圾桶](./trash.md)：

```bash
skillshare plugin prune --dry-run -g   # 列出將被移走的副本
skillshare plugin prune -g             # 移到垃圾桶
```

在儀表板中，打開**設定 → 儲存空間**，按**檢查**。

下列情況的副本會保留，並顯示原因：

- 此設定的 plugin 狀態仍指向它；
- Claude Code、Codex、Pi、OpenCode 或 OMP 的設定提到它，包含家目錄中它們的任何設定資料夾、已設定的[帳號](#accounts)，以及 project：project 模式是目前這個，global 模式是 [`projects`](../targets/configuration.md#projects) 列出的、Pi 的 `trust.json` 列出的，以及你在 dashboard 改過 Pi 擴充的；
- Copilot、Grok、Muse 或 Antigravity CLI 將該 plugin 列為已安裝；
- 上述任一檔案無法讀取，或任一工具沒有回應；
- 它的更新沒有完成，或檔案被改過。

OMP 自己也會記錄舊副本。[`plugin prune --target omp`](#omp-prune) 會移除在那裡已沒人使用的紀錄，連同副本一起移除；它需要 `omp` CLI。

只會檢查此設定自己的副本。在 global 模式下，其他 project，或資料夾目前不在的 project 不會被檢查；該 project 需要時把副本還原即可。

在終端機中，prune 會列出副本並先詢問；使用 `--no-tui` 或 `--json` 時不詢問直接移動。副本會在垃圾桶至少保留 7 天，之後下一次在終端機執行的 `sync` 會刪除它們並釋放空間；從 dashboard 或用 `--json` 同步則不會。要立刻釋放空間，執行 [`trash empty`](./trash.md)。[`trash restore`](./trash.md#restore) 會把副本放回原位。Skillshare 不會自動執行 prune。

## 共用宣告與本機安裝 {#host-state}

`plugins.version: 2` 在全域／專案設定中儲存 source、ref、plugin、entry、各目標的來源與 `sync` 選擇，或 `imported: true`。目標來源會明確記錄，因此修改套件預設值不會切換其他目標的發行內容。

```yaml
plugins:
  version: 2
  packages:
    router:
      source: https://github.com/acme/router.git
      plugin: router
      bindings:
        pi: {source: https://github.com/acme/router.git, plugin: router}
        omp: {imported: true}
```

原生 ID、已檢視的 commit/digest/version、Pi 註冊參照、待處理操作與[自己的選擇](#machine-local)儲存在 `<StateDir>/plugins/<config-path-hash>/state.json`（本機格式 version 1）。StateDir 必須留在各機器本機。狀態以設定檔的**絕對路徑**區分：移動或重新命名專案／設定檔會建立新的狀態空間，不會自動追蹤或清理原有安裝。請先透過原設定位置移除安裝，或在新位置明確管理／匯入。

sync、一般 update、驗證、失敗與重試不會改寫共用宣告。`update --source-ref` 僅在 ref 改變時更新宣告。讀取會在本機操作鎖下保存舊格式證據，不修改共用 YAML。鎖被其他操作持有時，會將保存延後至該操作或下次讀取。add、import、選擇與 remove 會儲存必要的宣告變更並檢查外部修改；這不會合併同時發生的 Syncthing 編輯。

來源檢視與 commit 固定是**各機器獨立**的。分支 ref 在該機器安裝或更新時解析，因此非互動 sync 可能安裝比另一台機器檢視時更新的 commit。ref 變更也會在本機解析。若所有機器必須使用相同版本，請將 `source_ref` 設為 commit SHA。本機來源路徑也必須在各機器存在。

native-only 目標顯示「此機器需要匯入」，sync 會略過。請先在原生用戶端安裝，再執行 `plugin import LOCAL-ID --from TARGET --name NAME`，或宣告 [native ID](#native-ids) 讓 sync 安裝。匯入既有來源宣告只記錄本機安裝，不改變其他機器的來源或安裝。重新匯入已驗證來源的同一 ID 也會保留來源。明確的 Pi `add npm:PACKAGE` 會共用安裝方式，並由 Pi 執行安裝指令碼；npm import 則建立 native-only 宣告。

匯入不會擷取遠端來源。手動編寫的遠端來源設定若缺少 `plugin:`，請在匯入前將 `plugin:` 設為原生套件名稱，以便離線驗證其身分。`plugin add` 建立的設定已經記錄該名稱。本機目錄來源可以在本機探索。

舊格式讀取與 sync 不改寫 YAML，下次宣告編輯才寫入 version 2。**首次 v2 編輯前，請升級所有寫入端，並在共用 YAML 仍為舊格式時，於每台機器執行 `skillshare plugin list`。** 即使原生用戶端暫時無法使用，也能保存移轉線索。採用舊 ID 需要原生環境清單；來源安裝還需本機擁有的 snapshot 證據。不會執行其他主機的待處理操作。未驗證線索與移除證據會保留到所有權確認及清理完成。舊 npm 無法區分 add/import，若需要共用安裝方式，請明確重新 add。

帳戶變更時，請先處理原本的原生環境，再進行清理。認證、原生設定與信任仍留在各工具中。

重複匯入不會改寫共用意圖。清理失敗會保留可重試的本機記錄，供下次 sync 使用。舊版執行檔無法寫入 v2，因為它們不認識版本化的宣告欄位。

共用的來源管理目標更換來源後，`plugin sync NAME`（或 `plugin update NAME`）會一起檢視舊安裝清理和替換。對於 OMP，只有同一計畫驗證舊安裝擁有該確切執行階段連結後，才會將連結視為即將釋放。先完成清理再安裝替換版本；對於 OMP，會先下載並檢查新來源，讀不到時舊安裝維持原樣。保留共用快取和外掛設定。其他安裝的連結、實體目錄和所有權衝突仍會阻擋替換。清理或安裝失敗時，請重新執行 sync，重試剩餘的本機操作。

### 跨機器共用的 native ID {#native-ids}

從 Agent 自己的 marketplace 安裝的 Claude 或 Codex plugin，在每台機器上都有相同的
ID，例如 `name@claude-plugins-official`。binding 可以宣告這個 ID 來取代來源，
這樣新機器就會以原生方式安裝：

```yaml
plugins:
  version: 2
  packages:
    review:
      bindings:
        claude:
          native: review@claude-plugins-official
          marketplace: anthropics/claude-plugins-official
```

`native` 是 Agent 的 plugin ID，格式為 `NAME@MARKETPLACE`。`marketplace` 可省略：
可以是 GitHub `owner/repo` 或 Git URL，當本機還沒有該 marketplace 時，sync 會從這裡新增。
省略時，缺少該 marketplace 的機器會被阻擋，並顯示點名該 marketplace 的訊息。`native` binding
沒有來源欄位。Claude binding 同時適用於 global 與 project 設定；Codex 沒有專案層級的安裝，
所以 Codex binding 僅限 global。

Skillshare 不會審查從 Agent 的 marketplace 安裝的 plugin。因此 sync 只會在獲得核准時才安裝
宣告的 native ID：終端機精靈與 dashboard 的 Plugins 頁面會在你套用它們顯示的計畫時視為核准；
`--no-tui`、`--json` 與 `sync --all --plugins` 會略過並附上說明，直到你執行
`skillshare plugin sync --accept-native`。已經安裝該 plugin 的機器只會記錄，不會執行任何動作。

要寫入這項宣告，請先在 Agent 中安裝 plugin，再用 `--share` 匯入：

```bash
skillshare plugin import review@claude-plugins-official --from claude --name review --share --no-tui
```

匯入會從 Agent 自己的清單讀取 marketplace 的新增來源，並把 binding 的來源
取代為 `native` 與 `marketplace`。從本機資料夾新增或固定到某個 ref 的 marketplace 會被拒絕，
因為其他機器無法用同樣的方式新增。從舊來源安裝了該 plugin 的機器，會在下一次獲得核准的 sync
切換為原生安裝：先移除來源安裝，再安裝 native ID。在此之前仍保留來源安裝。以同一 package 名稱匯入了不同 ID 的機器也會以同樣方式切換，計畫會在安裝 native ID 之前列出移除該本機安裝的步驟。需要先新增 marketplace 時，計畫會寫明新增所用的來源。
dashboard 的匯入對話框以核取方塊提供同樣的選擇。

共用來源設定變更時，本機匯入仍會保留。若要在本機切換至共用來源安裝，請執行：

```bash
skillshare plugin unimport NAME --target TARGET --no-tui
skillshare plugin sync NAME --no-tui
```

`unimport` 要求明確指定一個或多個 `--target`，且各目標必須已有本機匯入紀錄及共用來源設定。它透過目標的移除配接器解除本機匯入的安裝，然後清除本機紀錄。共用宣告和其他機器的安裝保持不變。下一次 sync 會從共用來源安裝。

解除安裝也會移除原生用戶端中與該安裝相關的設定或登入資料。

舊版 Skillshare OpenCode v2 配接器留下的單一檔案註冊，在 add/import/sync/update 時會被拒絕。請移除舊的受管理 binding，再重新加入其目錄套件。移除操作仍然可用，且不會更動無關的原生註冊。預覽之後執行階段版本若有變更，需要重新預覽。
