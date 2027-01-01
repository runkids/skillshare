---
sidebar_position: 1
---

# ui

啟動用於視覺化 skill 管理的 Web dashboard。

遠端搜尋（`GET /api/search`）和安裝預覽（`GET /api/preview`）使用與修改操作相同的來源檢查，在擷取前拒絕跨站瀏覽器要求。仍支援不帶瀏覽器 origin/fetch 標頭的直接用戶端。GitHub API 憑證僅用於 HTTPS `api.github.com` 和 `raw.githubusercontent.com` 的預設連接埠或 443；跨來源重新導向會移除認證資訊。

```bash
skillshare ui                  # 在前景執行
skillshare ui start            # 啟動（或重用）背景伺服器
skillshare ui stop             # 停止背景伺服器
```

在你的預設瀏覽器中開啟 `http://127.0.0.1:19420`。

## 模式

| 模式 | 行為 |
|------|----------|
| `skillshare ui`（預設） | 在前景執行 UI 伺服器；`Ctrl+C` 可停止它 |
| `skillshare ui start` | 在背景啟動 UI。只有專案或全域設定及信任來源都相符時，才會重用正常運作的伺服器。否則請指定其他 `--port` 或先停止現有伺服器。 |
| `skillshare ui stop` | 停止由 `skillshare ui start` 啟動的背景 UI 伺服器 |

## 何時使用

- 透過視覺化 Web 介面管理 skills、targets 與 sync
- 瀏覽並安裝 skills，不必死記 CLI flags
- 執行安全稽核並取得視覺化的發現報告
- 與較不熟悉 CLI 的團隊成員分享 dashboard 檢視畫面

## Flags

| Flag | 預設值 | 說明 |
|------|---------|-------------|
| `-p`, `--project` | | 以 project mode 執行（使用 `.skillshare/`） |
| `-g`, `--global` | | 以 global mode 執行（使用 `~/.config/skillshare/`） |
| `--port <port>` | `19420` | HTTP 伺服器連接埠 |
| `--host <host>` | `127.0.0.1` | 綁定位址（Docker 請使用 `0.0.0.0`） |
| `-b`, `--base-path <path>` | | 供 reverse proxy 使用的子路徑（例如 `/skillshare`） |
| `--trusted-origin <url>` | | dashboard 回應的另一個位址，例如 [reverse proxy](#reverse-proxy) 後方的 `https://tools.example.com`。可重複指定多個 |
| `--no-open` | `false` | 不自動開啟瀏覽器 |
| `--app` | `false` | 在可用時以桌面應用程式風格的 Chromium app 視窗開啟 dashboard（僅 `start` 模式） |
| `--clear-cache` | | 在前景模式中：清除快取的 UI 資源後結束。搭配 `start`：先清除快取，再於背景啟動 |

:::tip 自動偵測
若目前目錄存在 `.skillshare/config.yaml`，dashboard 會自動以 project mode 啟動。使用 `-g` 可強制以 global mode 啟動。
:::

## 範例

```bash
# 預設：在前景以 localhost:19420 開啟瀏覽器
skillshare ui

# Project mode（管理 .skillshare/ 中的 skills）
skillshare ui -p

# 自訂連接埠
skillshare ui --port 8080

# Docker / 遠端存取
skillshare ui --host 0.0.0.0 --no-open

# 在背景啟動並返回 shell
skillshare ui start

# 以無瀏覽器外框的桌面應用程式風格視窗啟動
skillshare ui start --app

# 停止背景伺服器（使用記住的 host/port）
skillshare ui stop

# 清除快取的 UI 資源，然後在背景重新啟動
skillshare ui start --clear-cache
```

## Dashboard 頁面

側邊欄依任務分組頁面：同步、你管理的內容、內容去向，以及維護作業。名稱下方的一行會顯示模式與其資料夾，例如 `Global · ~/.config/skillshare`。

部分頁面在需要注意時會在側邊欄顯示數字提示。這些數字在 dashboard 分頁開啟時每 15 秒重新整理一次：

- **Sync**：一次同步會套用的變更
- **Git Sync**：未 commit 的檔案，或在工作目錄乾淨時尚未 push 的 commits
- **Audit**：上次掃描時被阻擋的 skills 與 agents（執行過一次掃描後才會顯示）

| 頁面 | 說明 |
|------|------|
| **Dashboard** | Skills、agents、extras、MCP servers、hooks、plugins 與 targets 的數量，以及需要注意的項目。解除安裝有未提交變更、或讀不到 git 狀態的 tracked repo 時，會說明原因並再次確認，然後把 repo 原樣移到垃圾桶，等同 `uninstall --force`。metadata 中有記錄、但這台機器沒有 clone 的 tracked repo 會顯示 **這台機器上沒有簽出副本**，解除安裝只移除它的記錄與稽核接受記錄，不會移到垃圾桶。若確認前簽出副本已出現，dashboard 會提示，需再次選擇 **解除安裝**。**版本狀態** 顯示 CLI 與內建 Skill 的版本；`.skillignore` 停用該 skill 時顯示 **已停用**，因為 sync 不會把它放進任何非 symlink mode 的 target。**關聯圖** 分頁畫出 source 會把什麼送到每個 target：skills、agents、extras、MCP servers、hooks 與 plugins。點一張卡片會亮出它的關聯，按某一類的放大鏡可看其中一個會到哪裡。**Skills** 的放大鏡還能只列出 **不是每個目標都有** 的 skills，並標出哪些 target 有或沒有；target 從別的 target 資料夾讀到的 skill 也算有。如果 target 也會讀取別的 target 的 skills 資料夾，卡片會寫出它在那裡另外讀到幾個，例如 **Skills 關閉 · 仍讀到 19 個**，後面是該資料夾所屬 target 的圖示；點選後，會從那張卡片畫出箭頭。線上的標籤可以開關 target 的 skills、改 sync mode、把某個 skill 或 agent 加入或移出它的篩選，以及接上 MCP servers；專案卡片只能檢視，並連到該專案的頁面。變更在按 **儲存** 寫入 `config.yaml` 前都只是草稿；關閉 **Skills** 時，儲存也會立刻移除該 target 的連結。接著 **同步** 會列出將有的變更，並同步每個部分。目的地超過七個時，設定相同的 targets 會共用一張卡片。拖曳或雙指捲動可移動，雙指縮放或滑鼠滾輪可縮放 |
| **Sync** | 在寫入前預覽每個 target 的每項變更。每個部分（Skills、Agents、Extras、MCP、Hooks）各有一個區塊，有東西要同步時才有勾選框；取消勾選的部分只顯示變更數量，不會同步。在 target 內編輯過的檔案，除非開啟 **Force**，否則會保留。**Force** 位於 **Sync** 旁的選單中，在有 target 含編輯過的檔案，或同步因 **Force** 能解決的原因失敗時出現。只存在於 target 中的項目可以從這裡收集回 source；其他工具連結到 target 的 skill 會帶有 **another tool** 標籤列出，sync 與 collect 不會處理它。每次同步都會先備份 target 資料夾。某個 target 失敗時，其他 target 仍會同步：頁面會在其他警告上方列出每個失敗的 target，以及它的部分（Skills、Agents、Extras 或 Config）和錯誤，常見原因（symlink 指向別處、權限不足、唯讀檔案系統、檔案或資料夾不存在、target 設定無效）還會附上一句易懂的說明；若 Skills 的 symlink 指向別處，或切換到 symlink mode 時為保留本機編輯而停止，會提供 **開啟 Force**；變更清單中也會標出該 target。即使所有 target 都失敗，也會以同樣方式列出。標題下方那一行會列出待同步的變更數、說明 skills 與 agents 上次同步的時間以及是否成功，並連到日誌與備份；失敗時會有一張卡片列出失敗的 target。每項變更只列一次，並附上會收到它的每個 target 的 logo，skills 依資料夾分組。專案的 target 排在全域的後面，收在一個帶資料夾圖示的膠囊裡，每個工具只顯示一次；有多個專案收到這項變更時，會顯示專案數。滑到全域或膠囊上，會逐一列出各專案的 target。目標篩選可以只看一個 target，或只看全域或某個專案，但不會改變 **同步** 寫入的內容。在放副本的目標裡（copy 模式，或無法建立檔案連結時的 merge 模式），來源檔案有變更的 skill 或 agent 名稱可以點開，檢視同步會改什麼：每個檔案在目標副本與同步寫入內容之間的差異；各目標的副本不同時可以切換查看。與來源不同的 extra 檔案也能用同樣的畫面開啟，即使 **Force** 沒開。點開 MCP 或 hooks 的列，只會顯示同步會寫進該檔案的伺服器項目或 hooks 事件，env、header 的值等密鑰會隱藏；隱藏的值有變更時，結尾會加上 `*`。**Discard all** 會在確認後，把還沒有任何 target 收到的 skills 移到垃圾桶。當某個 target 的 `include` 篩選條件沒有符合任何 skill 時，會顯示提示說明這個 target 收不到任何 skill，**Edit filter** 會開啟設定該篩選條件的地方；Git Sync 在 pull 之後也會顯示同樣的提示。結果會列出這次同步在 Agent 設定中設定、變更或移除的 skill 清單鍵；無法讀取或寫入的鍵會使同步失敗，頁面會在已同步的內容旁顯示該失敗 |
| **Git Sync** | Commit 並 push source repo、push 尚未在 remote 上的 commits，以及 pull。開啟頁面時會先從 remote fetch，所以 **Pull** 按鈕會顯示 remote 有幾個新的 commits。當兩台電腦都有新的 commits 時，**Pull and merge** 會保留雙方的歷史，之後再 push。有未提交的變更且 remote 有更新時，**Commit and pull** 會先儲存你的變更。Pull 會同步 repo scope 所涵蓋的內容（`skills`、`agents`、`extras` 或 `root`），如同 [`pull`](/docs/reference/commands/pull)。**Sync both ways** 會 commit 本機變更、pull 並合併、sync targets，然後 push，如同 [`push --pull`](/docs/reference/commands/push#push-and-pull-together)；遇到衝突時會在 push 前停止。衝突的檔案會開啟版本比較；為每個檔案選擇完整的本機版本或遠端版本（也可以一次全部保留本機或全部採用遠端），然後按 **Apply choices and pull**。取消則檔案維持不變。當第一次 pull 無法與 remote 合併時，會提供強制 pull，以 remote 分支取代本機檔案。pull 之後的 sync 無法讀取或寫入 skill 清單上限的鍵時，會在該次 sync 的結果旁以警告顯示 |
| **Hubs** | 從 Skills 頁面進入。列出內建 hub、已儲存的 hubs 與你自己的 Hub（**我的**）；選擇一個即可篩選並安裝其中的 skills。**加入或建立 Hub** 可加入現有的 hub、建立新的 Hub，或匯入 `skillshare-hub.json`。自己的 Hub 以 **編輯** 修改；**分享** 會下載索引並產生 `hub add` 指令。已儲存與內建的 hub 可按 **重新整理**，不必等兩分鐘快取過期就重新讀取清單。參見 [`hub`](/docs/reference/commands/hub) |
| **Skills** / **Agents** | 已安裝的項目、**Updates** 分頁與 **Trash** 分頁。**Install** 可搜尋 GitHub，或從 URL 或路徑安裝。點擊空的來源欄位，或在其中按 ↓，會列出已安裝項目的來源，每個 repo 與分支一列，本機資料夾另外列出；輸入文字可縮小清單。選擇某一列會填入來源與安裝時所用的分支，兩者都可以再編輯。貼上的來源不會填入任何內容。選單裡也有開啟建立精靈的 **New skill** 和 **Link folder**。config 裡有尚未安裝的項目時，**Updates** 分頁和安裝對話框會提供 **Install all**，每個頁面只安裝自己的類型；不帶參數的 [`install`](/docs/reference/commands/install) 會兩種都安裝。執行檢查後，已從來源 repo 刪除的 skills 會列出並提供 **Prune** 與 **Prune all**，把它們移到垃圾桶。含有多個 skill 的資料夾安裝在這裡顯示為一列；如果更新會刪除其中的 skill 或把它加回來，**全部更新** 會[保持該資料夾原樣](/docs/reference/commands/update#folders-skipped-by---all)，並在該列說明原因。**Link folder** 與 [`link`](/docs/reference/commands/link) 一樣把資料夾連結進 skills source：填入路徑（該欄位會先列出已連結的資料夾，方便帶入後修改，再列出安裝過 skills 的本機資料夾）、選填的連結名稱，`follow_source_links` 關閉時另有一個開啟它的核取方塊；被拒絕的資料夾會顯示與指令相同的原因。連結的資料夾會以獨立群組列出，帶有連結圖示與它指向的資料夾；該列的圖示按鈕（hover 時連結圖示會變成取消連結圖示）會先確認，再像 [`unlink`](/docs/reference/commands/unlink) 一樣取消連結：資料夾本身不受影響，連結可從 **Trash** 分頁還原。連結資料夾裡的 skill 仍可單獨解除安裝，它會從該資料夾移到 trash；連結的資料夾沒有 **Update repo** 與 **Uninstall repo**。列表與卡片檢視可依 **Folder**（tracked repo、`frontend/react` 這類資料夾，或 **Root**）篩選，也能依 **Folder** 分組，Root 排最前，其餘資料夾依名稱 A→Z 排序。依來源分組時，從同一個 GitHub 儲存庫安裝的 skill 會歸入以該儲存庫命名（`owner/repo`）的同一個群組，每個群組標題會顯示其中有多少個 skill，以及其中有多少個已停用。**Set targets** 會為每個 target 開啟一個開關，並顯示每個 target 能拿到其中多少個 skill。入口有：群組標題上的 **N/M targets** 按鈕（列表與卡片檢視）、skill 的右鍵選單、選取列，以及 tree 檢視的詳細資訊。關閉某個 target 時會先確認，然後把這些 skill 加入該 target 的 `exclude` 清單，下次 sync 就會從那裡移除，寫入同一個 skills 資料夾的 target 也會一起切換，所以它們的篩選條件維持不變；開啟時則把這些項目移除，並把 `include` 清單中沒有的 skill 加入其中。開關只會移除單獨對應其中一個 skill 的項目，所以你寫的其他 pattern 會保留，通知會說明仍有多少個 skill 被 pattern 排除。symlink 模式的 target 會取得所有 skill，被 skill 自己的 `targets` 欄位排除的 target 無法開啟，兩者都顯示為鎖定。只有部分 skill 的該欄位排除某個 target 時，那個 target 的數量仍會像各列的圖示一樣把它們算進去，開關則切換其餘的 skill。target 下方，你的每個[專案](/docs/reference/commands/project)也各有一個開關，上面有 **All projects**。它依同樣的規則修改該專案自己的 skills 篩選條件，一次套用到該專案的所有工具，並寫在宣告該專案的檔案裡。使用 symlink 模式、已關閉 skill 或找不到資料夾的專案會鎖定。指到鎖定列上的圖示，會顯示鎖定的原因。開關底部的 **Remove the targets limit** 會從有該欄位的 skill 中移除它（對於已安裝或位於 tracked repo 內的 skill，則在 `.metadata.json` 寫入空清單），這樣它們會送到篩選條件允許的所有 target。已停用的 skill 不會同步到任何地方，所以沒有可切換的 target，開關也不會動到它們的篩選條件。群組標題（依來源或依資料夾）上的 checkbox 會選取該群組中符合搜尋與篩選的所有 skill，包含後面頁面或收合列裡的，其他地方已選的項目不受影響。列表檢視中，位在另一個 skill 資料夾裡的 skill 會列在那個 skill 底下：點 package 名稱後面的數量按鈕，會在下方展開它的 skill，並用淡淡的樹狀線連到 package（package 預設收合），更深的 package 再往內縮排。搜尋時會展開含有符合項目的 package，顯示 `1 / 3` 這樣的數量，並標出名稱裡符合的文字；搜尋中收合的 package 在搜尋改變後會重新展開，搜尋前展開的 package 維持不變。分頁只計算最上層的列。每一列以一行顯示 frontmatter 裡的 `description`，該列取得鍵盤焦點時顯示全文；可在 **分組與排序** → **顯示** → **描述** 隱藏。**全部展開** / **全部收合**也會展開和收合 package，選取列會顯示已選取但沒有顯示的項目數。只有點名稱才會開啟詳細頁面。解除安裝 package 時，它資料夾裡的 skill 也會一起移到 trash，確認對話框會顯示數量。**tree** 檢視左邊顯示 source 資料夾，右邊顯示詳細資訊：點資料夾或 skill 來選取，Cmd/Ctrl 點擊加入選取，Shift 點擊選取範圍，雙擊 skill 開啟它。右邊可用一個開關啟用或停用所有選取的項目（被 `.skillignore.local` 的 `!` 規則保持啟用的項目會回報為失敗並附上原因）、開啟同樣的 target 開關，並列出每個 skill 各自的開關；tracked repo 另外提供 **Update repo** 與 **Uninstall repo**。帶有 `disable-model-invocation: true` 的 skill 會在列表、其磚塊（tile）與詳細頁面上帶有 **manual only** 標籤，這與 [`list`](/docs/reference/commands/list) 中用 `m` 切換的狀態相同。從遠端預設分支以外的分支安裝的 skill 或 agent（`install --branch`）會在列表、卡片和 **Updates** 分頁上以標籤顯示該分支。frontmatter 設定了 `metadata.version` 的 skill 和 agent 會在列表、卡片、樹狀檢視的詳細資訊和 **Updates** 分頁上以 `v1.2.0` 這樣的標籤顯示它；**Updates** 上 tracked repo 的列包含多個 skill，不顯示版本。詳細頁面以 **Version** 列出它，下方的 **Commit** 是安裝時的 commit。從遠端來源安裝的 skill（tracked repo 除外，它在 **Git Sync** 切換分支）在詳細頁面的 **Branch** 中列出來源的分支，適用於任何主機上的 Git 遠端（HTTPS 或 SSH）。選擇分支後會先確認，再經過與 update 相同的安全稽核和本機修改檢查，從該分支重新安裝。如果該分支沒有這個 skill，會保留目前的安裝。在專案中，切換成功後也會把分支記錄到 `.skillshare/config.yaml`，讓團隊成員從該分支安裝。在 skill 編輯器中，**Add field** 說明每個 frontmatter 欄位的作用。**Sync skills** / **Sync agents** 會先預覽，再只把該類型同步到所有 targets；更新、解除安裝或 collect 之後，從 **Sync Now** 也會開啟同一個對話框。檔案瀏覽器會透過被跟隨的 source 連結列出 `SKILL.md` 與附件，包含連結本身就是 skill 根目錄的情況。 從同一個 repo、同一個路徑裝了不只一份的 skill 會顯示 **Duplicate** 標籤，清單上方的提示可開啟 **Choose which to keep…**：每個這樣的 skill 留一份（group 目錄裡的、最上層的、最近安裝的，或你挑的那份），**Compare** 以左右並排逐檔比較兩份，其餘副本依 [`doctor`](/docs/reference/commands/doctor#duplicate-installs) 的建議停用。Dashboard 的 **Needs attention** 與 Doctor 頁也會開啟同一個對話框。來自 GitHub 的來源群組會顯示擁有者的頭像，由瀏覽器從 `avatars.githubusercontent.com` 載入。 |
| **Extras** | **目錄**：與 skills 一同同步的 rules、commands 及其他資料夾。**Edit target** 可修改 target 的資料夾、檔名、模式、flatten 設定與[檔案篩選](./extras.md#choosing-files)，並即時預覽；**Edit extra** 可重新命名 extra，或改指向另一個來源資料夾。在 global mode 中，清單也會顯示專案在 [`projects`](/docs/reference/targets/configuration#projects) 中宣告的 extras，以 `<project>@<extra>` 呈現，並附上可開啟該專案的標籤；它們會在這裡與 **Sync** 中同步，其選單會開啟該專案的 **Extras** 分頁，在那裡編輯。此頁面的 **Add extra** 用於新增頂層 extra。**關聯圖** 畫出每個 extra 同步到哪些 target，並標出需要同步的項目；點選 extra 或 target 就能看它和誰有關。圖上只有頂層的 extras，專案的 extras 在該專案的 **Extras** 分頁有自己的關聯圖。請參閱[專案的 extras](./extras.md#project-extras)。**AGENTS.md**：在 global mode 中是共用 `AGENTS.md` 與使用它們的 targets；在專案中則是專案的 `./AGENTS.md`，以及每個 target 是否讀得到它。詳見[讓多個工具共用一份 AGENTS.md](../../how-to/daily-tasks/sharing-instructions.md)  **Memory**: [記憶共用教學](../../how-to/daily-tasks/sharing-memory.md)（英文截圖）。搜尋、預覽、編輯、刪除筆記、INDEX 連結、用 **關聯圖** 看筆記之間的連結和索引走不到的筆記、衝突時保留草稿、檔案備份歷史與還原，以及 **接上 → 改 N 個檔案**；設定狀態不代表已讀取 |
| **MCP** | 每個 server 一列，列上的計數按鈕會顯示它同步到的 Agents 的 logo，並開啟它們的切換開關；使用 **預設目標**、沒有同步到任何 Agent，或 Pi 使用工具的方式不是預設時，名稱下面會有一行說明。切換開關中的 **改用預設目標** 會移除該 server 自己的清單；server 對話框會在 **目標** 旁顯示 **使用預設目標** 或 **自訂**，並提供同一個連結。**新增 MCP** 接受 URL、指令、貼上的片段或檔案；**從目標匯入** 讀取已安裝 Agent 目前的設定。server 對話框在左側列出各個區塊，每個區塊會顯示它目前的內容：**連線**（唯一必填的區塊，其中 **指令或網址** 會依輸入內容決定傳輸方式）、**載入範圍**、**工具**、**目標**，之後每個已勾選的 Agent，或未勾選但仍設定了欄位的 Agent，各有一個區塊，用於它的原生欄位。專案不顯示 **載入範圍**，`skillshare mcp serve` 沒有 **工具**，關閉開關則是一個只有名稱與 **目標** 的簡短表單。每個 server 的選單都有 **檢視各 Agent 會寫入的設定**，會列出來源與每個 Agent 的檔案，並顯示你選取的那一個（含尚未儲存的編輯內容）。衝突時提供 **從該 Agent 匯入** 或 **以來源覆寫**。server 對話框的 **工具** 區塊用來設定[工具政策](./mcp.md#tool-policy)：**載入工具**，它會用對話框目前的設定（不論是否已儲存）啟動 server 一次並列出工具供勾選；用於 `*` 萬用字元的 **排除規則** 列；區塊會列出每個不套用部分政策的已選 Agent，設定政策後該列也會顯示標籤。對於 Pi server，對話框另有 [Pi 內建 MCP](./mcp.md#pi) 的設定：描述、Pi 使用工具的方式與其他 Pi 設定，後者以 JSON 填入 [`piOptions`](./mcp.md#pi-options)，說明則放在資訊提示中。**預設目標** 用來編輯 `mcp.targets`。Sync 框中的 **Sync MCP** 會列出待寫入的變更，只寫入 MCP 設定檔，並為每個檔案保留備份；它下方的 [**檢查**](./mcp.md#check-servers-before-an-agent-starts-them) 會檢查 servers，**備份與還原** 則可預覽並還原這些備份。 server 對話框的 **載入範圍** 可選 **所有專案** 或 **指定專案**，後者即[共用 server](./mcp.md#share-a-server-with-chosen-projects)，只要有這類 server，清單就會分成 **全域** 與 **只在指定專案** 兩區，其列會顯示 **N 個專案**。展開該列，或在對話框選擇 **指定專案**，即可勾選要載入它的專案，**新增資料夾…** 可加入尚未列出的專案。每個使用它的專案會顯示它的[覆寫](./mcp.md#override-a-shared-server)（繼承時顯示 Pi 使用工具的方式）；在該列中還附一個按鈕，可為該專案開啟 **覆寫** 對話框。自己定義了同名 server 的專案會標上 **有自己的 …**。每個專案上的箭頭會開啟它的 **MCP** 分頁，但要等勾選與對話框的欄位已儲存或放棄後才可用。被專案[為 Pi 覆寫](./mcp.md#override-a-global-server)的全域 server 會顯示 **N 個覆寫**，其列下列出這些專案及各自改了什麼；點專案連結會開啟它的 **MCP** 分頁，同樣要等勾選已儲存或放棄。移除這類 server 時，這些專案的檔案也會列在它的變更中；為它選擇 **指定專案** 時會警告儲存後這些覆寫會被移除，已勾選的專案也一樣。 |
| **Plugins** | 每個 plugin 一列，並以其 Agents 作為切換開關。展開一列還會列出來源支援的其他 Agents；勾選其中之一即可預覽安裝內容。列選單可以同步、更新、移除，或開啟 **View files**，也就是唯讀瀏覽 Skillshare 已檢視過的本機副本。從同一個來源新增的 plugin 會合併成一列，它的選單一次作用於全部。列最前面的方塊可選取該列，**全選** 可選取整個區塊，底部的操作列可對選取項目開始同步、暫停同步、更新或移除。**Share** 會複製一行指令，從 HTTPS 來源加入勾選的 plugin，並讓 Pi 安裝勾選的 npm Pi 套件。 **config.yaml** 按鈕會開啟「設定 → 檔案」並定位到 `plugins:` 區段。 **Add plugin** 後進入 **Skills and MCP servers** 分頁（探索之後），可以[解開](./plugin.md#unpack) Agent Plugin：選擇它的 skills 與 MCP 伺服器、伺服器寫入哪些 Agents、儲存的名稱，以及放置 skills 的資料夾，然後依序按 **Review changes** 與 **Apply changes**。檢視畫面會指出被 audit 封鎖的項目，**Add anyway** 可對該版本接受這些 finding，也會列出將執行或接收不同內容的伺服器。**A plugin** 分頁則改為以原生方式安裝。已解開的 plugin 與其他 plugin 並列顯示，帶有 **Unpacked** 標籤、版本與更新狀態。展開一列會顯示它加入的 skills 與伺服器；選單有 **Check for updates**、**Update**、**Choose skills and MCP servers…** 與 **Remove**，其中 **Remove** 會把它的 skills 移入 trash，並保留你編輯過的。會新增伺服器，或改變伺服器執行或接收內容的更新，會先要求確認。dashboard 沒有 `--force`、`--skip-audit` 或門檻選項，這些請使用 CLI。它們的 skills 與伺服器仍在 Skills 與 MCP 頁面中以唯讀方式顯示，並標明所屬 plugin。 參見 [跨工具管理 plugins](/docs/how-to/daily-tasks/sharing-plugins) |
| **Targets** | 附帶狀態的 target 列表。**新增目標** 也接受 **另一個帳號**：你已在使用的某個 Agent 的第二個 config 資料夾；以及 **自訂目標**：不在清單裡的工具。兩者都會顯示工具從哪裡讀取 skillshare 同步的內容。每個 target 的頁面可編輯 include/exclude 篩選條件，並將僅存於本機的 skills 收集回 source。帳號 target 在列表和它的頁面上都有一顆終端機按鈕，可以複製它的 [`skillshare run`](/docs/reference/commands/run) 指令。右欄是篩選摘要；按 **編輯篩選**（還沒有篩選時是 **設定篩選**）會打開對話框，規則和它放行的列並排。對話框裡 pattern 會顯示它符合的列數，什麼都不符合的規則會標出來，輸入時會建議名稱和 pattern，三條以上開頭相同的規則可以合併成一個 pattern，每一列的開關可以排除它或加回來。改動會立刻反映在頁面上：**取消** 會還原打開對話框時的規則，按頁面的 **儲存** 才會寫入。滑過規則會標出它符合的列；滑過一列會出現 **排除**、**加入包含** 或 **取消排除**，結果因改動而變化的列會短暫上色。篩選預覽上方的搜尋框可依名稱縮小列表，並標出符合的文字；它只改變顯示的列，不會改變篩選條件。專案頁面與 Extras 的 **Edit target** 對話框也使用同一個預覽與搜尋。**同步內容** 欄以連結列出每個 target 拿到的東西：**Skills**、**Agents**、**MCP**、**Hooks** 與數量、Pi 的 **Extensions**，以及接上共用 `AGENTS.md` 的 target 指示檔；點哪個就開 target 頁的那個分頁。有 MCP 設定檔的 target 會多一個 **MCP** 分頁，每個 server 一列；點一下就會儲存，**Sync all targets** 會寫入所有 target 的 MCP 設定檔。每個 target 還有一個以它所讀檔案命名的分頁（**CLAUDE.md**、**GEMINI.md**、**AGENTS.md**……），會顯示讀取順序、編輯該檔案，並能將它轉換成 `AGENTS.md`。所屬 Agent 有 [skill 清單上限](/docs/reference/commands/sync#skill-listing-limits)的 target，其頁面會顯示 skill 清單用掉多少上限、是否超出上限，並可用 Agent 自己的單位設定或清除 [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget)；下一次 sync 尚未寫入該上限，以及在 skillshare 之外設定的值使其無法生效時，頁面都會說明。只有在 global 模式下、sync 會寫入其設定的 Agent（Claude Code 和 Codex）才有編輯器；其他 Agent 以及 project 模式下，只能清除已設定的上限。受管理 project 的 target 只顯示上限，不提供編輯器 |
| **Projects** | 僅限 global mode。global config 會同步進去的 project 資料夾，來自 `config.yaml` 中的 [`projects`](/docs/reference/targets/configuration#projects)、只儲存在本機的專案（標示為 **此機器**）與 [`mcp.projects`](./mcp.md#projects-in-the-dashboard)。同樣的專案也可以在終端機中透過 [`skillshare project`](./project.md) 管理。**新增專案** 會要求填入資料夾、它的 targets 與要同步的內容，除非在對話框底部的 **儲存到** 選擇 **只存在這台機器**，否則會儲存到 `config.yaml`（當 [`projects_storage`](/docs/reference/targets/configuration#projects-storage) 為 `machine-local` 時預設選擇只存在這台機器）。**底下每個 Git repo 都變成專案** 的效果和 [`project add --scan`](./project.md#scan) 相同：在**要在哪裡找**列出 `.worktrees` 這類資料夾，按**檢查**後會先列出每個資料夾是 Added、Kept 還是 Skipped 以及原因，確認後才寫入。有勾選 MCP 與 Hooks 時，會為每個新增的專案設定。編輯會儲存在專案所在的位置。要移動已儲存的專案，請使用 `skillshare project localize` 或 `share`。移除一個被本機覆寫的專案時，會詢問是只移除本機的副本，還是連 `config.yaml` 中的一併移除。移除專案後，它在 `mcp.projects` 和 `hooks.projects` 的設定會保留，所以資料夾仍會列出；再移除一次就會刪掉這些設定。每個 project 都有 **Skills** 與 **Agents** 分頁，附帶篩選條件、預覽畫面與會被寫入的資料夾，還有一個 **MCP** 分頁可在該資料夾中關閉 global servers 或給它專屬的 servers，並有 **檢查** 可檢查這些 servers。**Sync project** 會先預覽，再只同步該 project 的 skills、agents、extras 與 MCP。已經指向某個 project 資料夾的 target 可以被轉換。project 的 **MCP** 分頁還能在 **選用** 中打開[共用 server](./mcp.md#share-a-server-with-chosen-projects)，其中的鉛筆按鈕可修改該專案[覆寫](./mcp.md#override-a-shared-server)的內容，被覆寫的 server 會帶 **已覆寫** 標籤；Pi 會載入的 global server 列也有同樣的鉛筆按鈕，可修改[該專案中 Pi 的 exposure](./mcp.md#override-a-global-server)。**載入流程** 會畫出 server 從哪來、哪些 Agents 會載入它們（包含全域 server）；游標移到方塊上，或用鍵盤聚焦，就能看到裡面有哪些 server。**Skills** 與 **Agents** 分頁會顯示目標、**同步的檔案不顯示在 git status**（專案的 [`git_exclude`](./project.md#git-exclude)，儲存時生效）、開關、可分開看同步與略過項目的預覽和篩選、會寫入的資料夾以及同步模式。**Extras** 分頁列出該專案宣告的 extras，並可新增、編輯與移除它們，target 路徑相對於專案資料夾；**Edit extra** 只負責重新命名，**Remove** 還可以把 extra 投放的檔案從資料夾中取走。**Hooks** 分頁列出該 project 的 hook，**停止管理這裡的 hook** 會把資料夾從 `hooks.projects` 移除，下次同步時會刪掉 Skillshare 寫在那裡的 hook |
| **Context** | 位於 **Maintain** 之下、**Audit** 之上。**Skills** 分頁會針對你選的 skill target（`?target=`）估算每個 skill 為該 target 的 context 增加多少 tokens，與 [`analyze`](./analyze.md) 相同，並在該 target 的 skill 清單超過其 Agent 自身上限時發出警告（[Skill 清單上限](./sync.md#skill-listing-limits)）。Skills 會先顯示，並帶上次的使用次數（如果有），同時讀取 session 記錄來更新次數。**MCP** 分頁（`?tab=mcp&agent=<target>`，project 則為 `<root>@<target>`）有 Agent 選擇器，並顯示已計算的 tokens 與 [`warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget) 的對照、工具數量、已計算的 server 數、超出預算的警告，以及每個 server 一條長條；尚未被即時檢查計算過的 server 會標上 **not counted**。點選 **Server**、**Tool** 或 **Tokens** 欄位標題即可排序；再次點選同一欄可切換升冪或降冪。依 Tool 或 Tokens 排序時，尚未計算的 server 固定排在最後。**Check live** 會執行 [`mcp check --live`](./mcp.md#count-tool-tokens)（它會啟動每個 server）並更新數字。**Sync** 頁面在同步後會針對每個超出預算的 MCP target 顯示警告，並附 **Open Context**，**MCP** 頁面右側欄則有 **Context cost** 卡片，顯示 tokens 最多的全域 target（只有專案載入 server 時，顯示最重的專案 target） |
| **Audit** | 對 skills 與 agents 進行安全掃描，依嚴重程度列出發現項目。[跟進的 source 連結](/docs/reference/targets/configuration#follow_source_links)無法讀取時，Skills / Agents 分頁旁會標出 **掃描不完整**，以免把部分掃描誤認為完整掃描；此時掃描完成後會顯示警告而不是一切正常，dashboard 的 **Needs attention** 中也會列出。**Rules** 分頁可依分類瀏覽每一項規則：關閉某項、變更其嚴重程度、對整個分類套用嚴重程度、選擇掃描設定檔（`default`、`strict`、`permissive`；選擇 `strict` 會把較寬鬆的阻擋門檻一併提高到 `HIGH`），或開啟編輯器自訂 `audit-rules.yaml` |
| **Settings** | 分頁式：**General**（source 路徑、同步模式、更新檢查、[內建稽核規則](./audit-rules.md#builtin-rules)、稽核門檻、日誌保留筆數，以及清理 [plugin 舊副本](./plugin.md#prune-copies)）、**Appearance**（風格、模式、語言與自訂主題編輯器）、**Backup**（target 資料夾快照、`AGENTS.md` 這類檔案的較早版本，以及 MCP 設定備份；參見 [`backup`](./backup.md#dashboard)）、**Log**（操作歷史）、**Health**（與 [`doctor`](/docs/reference/commands/doctor) 相同的檢查）、**Extensions**（同步時的檔案轉換；**View files** 在頁面中以唯讀方式顯示 extensions 資料夾，**Open directory** 在檔案管理員中開啟它）、**Files**（直接編輯 `config.yaml`、`.skillignore` 與 `.agentignore`；有 `.skillignore.local` 或 `.agentignore.local` 時，因為它在該檔案之後套用、可以覆蓋它，編輯器會在上方顯示它的規則） |

按側邊欄底部的指南針按鈕，會打開 **功能導覽**：給新手看的短片。最上面六支介紹 Skillshare 能幫你做什麼，例如一份設定給每個工具用、換電腦時把 skill 一起帶走；下面的操作說明依頁面分組。選一部就會播放；下方的進度列可以暫停或跳到其他時間點，箭頭回到清單。開啟減少動態效果時，短片只切換畫面，不會移動。

還沒有內容的頁面，以及不容易想像的選項（例如追蹤 repo 或新增專案），會播放一次簡短的示範，按 **重播** 可以再看一次。設定頁的示範要等你換了同步模式才播放。開啟減少動態效果時，只顯示示範的最後畫面。

變更清單旁的 **捨棄變更** 會在確認後，將所選 Git 範圍內所有已追蹤的檔案與暫存區還原至最後一次提交，並刪除未追蹤的檔案與資料夾。被 Git 忽略的檔案、巢狀 Git 儲存庫、殘留資料夾，以及 `root` 範圍的 `config.yaml` 都會保留。此操作不會更動提交紀錄，也不會推送至遠端，且無法復原。**試跑** 只會預覽，不會變更檔案。儲存庫必須已有第一次提交，才能捨棄變更。

Git 衝突比較使用完整檔案版本。可以逐個檔案選擇本機或遠端，也能用 **全部保留本機**／**全部保留遠端** 一次選擇，再於套用前調整個別檔案。選擇已刪除的一方會在合併中刪除該檔案。雙方的提交紀錄都會保留；取消不會修改檔案。

在 **Updates** 分頁中，進度列會顯示更新進度，正在更新的列也會標示出來。被阻擋或失敗的更新會顯示在搜尋框下方的獨立區塊，搜尋和篩選器也會縮小這個區塊，與清單相同；隱藏了其中部分列時，會顯示隱藏的數量和 **Clear filters**。同一個儲存庫的 skill 只取得一次，這些列會一起標示為更新中並一起完成；在 upstream 沒有變更的 skill 維持不動，並顯示為已是最新版本。更新成功後，分頁會檢查該類型是否有待同步變更。只有有變更可套用時才會顯示 **Sync Now**；沒有差異時會提示無需同步。既有的 symlink 已能讀取更新後的 source 內容。同步檢查失敗時會顯示錯誤與 **Retry**，不會誤報全部為最新狀態。 連結指向的 Git checkout 會以資訊列顯示連結名稱和目標路徑。與 `skillshare update --all` 一樣，此分頁不會檢查、更新或強制重試這些 checkout；請自行管理，或在 CLI 中按名稱明確更新。 **Check for updates** 會檢查已安裝的 skill、agent 和追蹤的儲存庫。在 Skills 分頁勾選列後會出現 **Check N selected**，只檢查選取的 skill 和追蹤儲存庫；其他列保留上次的結果。 搜尋框可輸入文字或 `pr-*` 這類 glob，與名稱和目錄比對（不含 glob 的文字也會與 source 比對）；**Source**、**Status** 和 **Folder** 篩選器可進一步縮小清單，每個選項都會顯示選取後剩下的列數。在未設定搜尋或狀態篩選時，已是最新的列會摺疊到 **Show N up to date** 中。**Update all** 會略過上次檢查為已是最新或已在上游刪除的列（後者交給 **Prune**）；尚未檢查、檢查失敗以及有本機修改的項目仍會納入。檢查失敗的列會在名稱下方說明原因，點選分頁標題下的失敗數量，即可只篩選出這些列。在 Skills 分頁，來自 Git source 且有更新的列帶有 **Preview**，可在執行前查看更新會帶來什麼：對 skill 顯示每個變更檔案在已安裝 commit 與最新 commit 之間的 diff；對追蹤的儲存庫顯示新的 commit 及其涉及的檔案。有本機修改的 skill 帶有 **View changes**，可查看這些修改，並可選擇 **Merge** 或 **Force overwrite local edits**。每一列的 `⋯` 選單包含適用於該列的操作：**Check for updates**（僅限 skill）、**Update**，以及對於位於 GitHub、GitLab 或 Bitbucket 的 source 的 **Open on GitHub**（或 GitLab、Bitbucket）。連結會開啟 source 所跟隨的分支。未指定分支安裝的 source，檢查得知遠端的預設分支後，連結會以該分支名稱開啟；檢查之前則開啟 `HEAD`。 完整的 **Check for updates** 也會在 **New upstream** 區塊列出自你上次安裝或更新後才加進來源儲存庫的 skills。**Install** 與 **Install all** 會跑和 `skillshare install` 相同的安全審計，並以相同方式顯示結果：被審計擋下的 skill 會開啟 **Security threats detected**，附上其發現和 **Force install**；低於門檻的發現會開啟 **Installed with warnings**。被擋下的列會保留第一筆發現，並提供 **Retry**。

在 Skills 分頁，**還不會更新**會列出 [Skillshare 認得的 CLI](/docs/reference/commands/update#cli-skills) 所附、但沒有來源記錄的 skill，以及指令還沒在這台電腦同意的 skill。**設定更新**會先顯示要執行的指令或 GitHub 資料夾，再讓你按**同意並更新**。由指令更新的 skill 會顯示**更新時會檢查**，而不是檢查結果。指令失敗時，該列會開啟 CLI 自己的訊息和輸入新指令的欄位。安裝對話框的來源欄位可以貼安裝指令，收集對話框也能替這類 skill 設定更新。只有在執行 dashboard 的那台電腦上開啟，而且沒有經過反向代理時，dashboard 才會執行新的指令。 專案列出了這類 skill 而這台電腦還沒安裝時，**安裝缺少的項目**會先顯示它的指令。

舊連結如 `/collect`、`/install`、`/search`、`/trash`、`/backup`、`/log` 與 `/doctor` 會重新導向至新的位置，`/analyze` 與 `/skills?tab=analyze` 會重新導向至 `/context` 的 **Context** 頁面，並保留 `target`。

**Files** 分頁會在編輯器旁顯示一個面板，視窗較窄時則顯示在編輯器下方。對於 `config.yaml`，它會顯示游標所在欄位的作用、檔案結構與尚未儲存的變更；對於 ignore 檔案，它會列出目前 patterns 隱藏了哪些內容。`Cmd+S` / `Ctrl+S` 可儲存。如果 `config.yaml` 在你開啟之後有變更（例如終端機新增了一個 target），儲存時不會寫入任何內容，會保留你的文字，並讓你選擇重新載入目前的檔案。儲存成功後，被取代的版本會保留在[檔案歷史](./backup.md#file-history)中。**Audit -> Rules -> Edit YAML** 下的 rules 編輯器有相同的面板，外加一個 **Test** 分頁，可用你貼上的行來測試規則的正規表示式。

### 主題系統

Dashboard 有三種視覺風格與三種色彩模式，可透過側邊欄的 **Theme** 按鈕或 **Settings -> Appearance** 切換：

| 設定 | 選項 | 預設值 |
|---------|---------|---------|
| **Style** | `Clean`（安靜、緊湊；桌面寬度下頁面會置於內嵌面板之上）、`Playful`（墨色外框、偏移陰影、手寫標題）、`Custom`（在 Clean 或 Playful 之上使用你自己的顏色） | Clean |
| **Mode** | `Light`、`Dark`、`System`（跟隨作業系統偏好設定） | Light |

**Custom** 會在 **Settings -> Appearance** 下開啟主題編輯器。你可以從 14 個預設（Clean 10 個、Playful 4 個）中選一個開始，也可以自行選擇基礎風格、強調色、背景色調、圓角與字型；基礎風格為 Clean 時，還能為頁面加上點點紋理，並設定卡片與列表浮起的程度。**Advanced** 另外提供獨立的連結顏色；基礎風格為 Clean 時，還有版面配置、標題與按鈕樣式、邊線與圖示粗細，以及玻璃效果的範圍：**Floating**（選單和固定的工具列）、**Everywhere**（卡片、清單和側欄也是玻璃，頁面後方有柔和的光暈）或 **Solid**（實色）。除非你自行設定深色強調色，否則深色模式的顏色會由強調色推導而來。所有文字顏色都會調整到在其所在表面上達到 4.5:1 以上的對比，若編輯器更動了你選擇的顏色，會提示你。字型只會改變英文字母和數字，中日韓文字仍使用系統字型；介面是這三種語言時會多一個開關，打開後會載入對應的 Noto Sans。System 以外的字型會從 Google Fonts 載入。編輯器頂端的預覽會在你調整選項時一直保持可見，並短暫標亮每次變更影響的部分；修改過的預設會標示為已修改，再選一次即可還原。每個色碼欄位也能開啟系統的取色器。

**Share** 可以將主題匯出為小型 JSON 檔案、匯入 JSON 檔案，或複製一個連結；開啟該連結會進入 **Settings -> Appearance**，並詢問是否套用該主題。連結會在複製它時所用的同一個 dashboard 位址上開啟。

主題偏好設定（包括自訂主題）會持久保存在此瀏覽器的 localStorage 中。在 dashboard URL 加上 `?style=clean|playful|custom` 與 `?mode=light|dark`，即可為該瀏覽器指定風格或模式。

### Project Mode 的差異

在 project mode（`-p`）中執行時，dashboard 會做以下調整：

- **側邊欄**會在名稱下方顯示 `Project · <project path>`
- **Git Sync 頁面**被隱藏（project skills 使用該 project 自己的 git）
- **Sync** 只會備份 agent target 資料夾，如同 `skillshare sync -p`
- Settings 中的 **Backup 分頁**被隱藏（請改用版本控制）
- Dashboard 中的 **Tracked Repos 區塊**被隱藏（不適用）
- **Settings -> Files** 會顯示 `.skillshare/config.yaml` 與 project 層級的 `.skillignore`，而非 global 版本
- Dashboard 的 **版本狀態** 顯示 global source 中的內建 Skill（它安裝在那裡），並標示 **全域**
- **Available targets** 會列出 project 層級的 targets（例如相對於 project 根目錄的 `.claude/skills/`）
- **Targets** 會統計並切換 project 的 MCP servers，寫入 project 自己的檔案（例如 `.mcp.json`）。Claude Code、OpenCode、Kilo Code 與 Pi 的 **MCP** 分頁也會列出在這個 project 關閉 global server 的開關
- **Install** 會自動調和 project config 中的 `skills:` 項目
- **Extras -> AGENTS.md** 會編輯專案的 `./AGENTS.md`，而不是共用檔案，並為只讀自己檔案的 targets 提供一個小修正

## UI 預覽

<div style={{display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: '1rem'}}>
  <img src="/img/web-install-demo.png" alt="安裝流程" />
  <img src="/img/web-dashboard-demo.png" alt="儀表板關聯圖" />
  <img src="/img/web-skills-demo.png" alt="技能瀏覽頁面" />
  <img src="/img/web-skill-detail-demo.png" alt="技能詳細資訊頁面" />
  <img src="/img/web-sync-demo.png" alt="同步控制項" />
  <img src="/img/web-search-skills-demo.png" alt="GitHub 搜尋畫面" />
  <img src="/img/web-projects-demo.png" alt="列出專案資料夾的 Projects 頁面" />
</div>

## REST API

Web dashboard 在 `/api/` 上提供 REST API。所有端點皆回傳 JSON。

| Method | Path | 說明 |
|--------|------|------|
| GET | `/api/overview` | Skill/target 數量、模式、版本、config 資料夾（`configDir`） |
| GET | `/api/resources?kind=skill` | 列出所有 skills 及其 metadata |
| GET | `/api/resources/{name}` | Skill 詳細內容 + SKILL.md 內容 |
| GET | `/api/resources/templates` | 取得可用於建立 skill 的 patterns 與分類 |
| POST | `/api/resources` | 建立新 skill（name、pattern、category、scaffoldDirs） |
| DELETE | `/api/resources/{name}` | 解除安裝一個 skill |
| GET | `/api/targets` | 列出 targets 及其狀態、include/exclude 篩選條件，每個 target 的預期數量，以及 `skillListing`：每個 target 的 Agent 所採用的 skill 清單上限、它的來源，以及該 target 的 `listing_budget` 的狀態 |
| POST | `/api/targets` | 新增一個 target |
| DELETE | `/api/targets/{name}` | 移除一個 target。`warnings` 會列出仍指名它的 MCP 與 hooks 設定；同步過的 skill 副本留在其資料夾時，也會列出仍讀取該資料夾的 target |
| PATCH | `/api/targets/{name}` | 更新 target 的設定與篩選條件；`listing_budget` 會設定 `skills.listing_budget`，`0` 表示清除 |
| POST | `/api/targets/exclude` | 把 skill 加入一個或多個 target 的 `exclude` 清單，或從中移除（`targets`、`names`、`exclude`）。每個名稱會以字面 pattern 寫入，也只會移除這些項目；開啟時還會加入 `include` 清單中沒有的名稱。寫入同一個 skills 資料夾的 target 會一起寫入。`kept` 依 target 統計指定的 skill 中仍被 pattern 排除的數量。symlink 模式的 target、skill 已關閉的 target 與 project target 會被拒絕；專案請用 `/api/projects/exclude` |
| POST | `/api/projects/exclude` | 對一個或多個專案的 skills 篩選條件做同樣的事（`projects` 為 root，另有 `names`、`exclude`），各自寫入宣告該專案的檔案。`kept` 依專案 root 統計。symlink 模式或 skill 已關閉的專案會被拒絕，此時不會寫入任何內容。僅限 global mode |
| POST | `/api/sync` | 執行同步（支援 `dryRun`、`force`、`kind`，以及 `project`：一個已宣告的 project 根目錄，會把同步範圍限定在該 project 的 targets）。除非設定 `dryRun`，否則會先備份 targets。無法讀取或寫入的 skill 清單鍵會回應 500，內文包含同步的結果與 `listing_error` |
| POST | `/api/git/commit` | 從 source repo 建立本機 git commit，但不 push |
| POST | `/api/git/discard` | 捨棄設定的 Git 範圍內尚未提交的變更（僅限全域模式，儲存庫必須已有第一次提交）。支援 `dryRun`；保留被 Git 忽略的檔案、巢狀 Git 儲存庫、殘留資料夾，以及 `root` 範圍的 `config.yaml` |
| GET | `/api/git/status` | Source repo 狀態，包含尚未 push 的 commits（`ahead`），以及截至上次 fetch 尚未 pull 的 upstream commits（`behind`）。不會執行 fetch |
| POST | `/api/push` | Commit 所有變更後再 push。首次 push 時會設定 upstream。當 remote 有這個 repo 沒有的 commits 時，會以 `409` 與錯誤代碼 `push_rejected` 失敗；先 pull 再 push 即可 |
| POST | `/api/pull` | Pull 之後同步 repo scope 所涵蓋的內容。已分歧的歷史會被合併；`.gitignore` 受管區塊和 `.metadata.json` 的衝突會自動解決。其他衝突會復原合併，回傳 `409 pull_conflict` 和 `error_params`，包含 `localHash`、`remoteHash` 和 `files` 的雙方預覽。重試時傳入 `resolution: { localHash, remoteHash, choices }`，在 `choices` 為每個衝突路徑選擇 `local` 或 `remote`。版本過期或選擇不全時會回傳新的預覽。支援 `dryRun`。當第一次 pull 無法合併時，會以錯誤代碼 `merge_failed` 失敗；帶 `force: true` 重試會以遠端分支取代本機檔案。帶 `alwaysSync: true` 時，即使沒有拉到新內容也會同步 targets。remote 沒有任何分支時回傳 `400 remote_empty` |
| GET | `/api/diff` | Source 與 targets 之間的差異 |
| GET | `/api/diff/changes?kind=&name=&target=&file=` | 複製的 skill、agent 或 extra 檔案（`kind`；extra 的 `target` 是它的路徑，`file` 是它的其中一個檔案）的逐檔差異：各目標副本與同步寫入內容之間；差異相同的目標合為一組 |
| GET | `/api/mcp/changes?path=&project=` | 同步寫進 `path` 這個 Agent 檔案的每個 MCP 伺服器項目的差異，密鑰隱藏；`project` 選 Claude Code 依專案的關閉清單 |
| GET | `/api/hooks/changes?path=` | 同步寫進 `path` 這個 Agent 檔案的每個 hooks 事件的差異，密鑰隱藏 |
| GET | `/api/search?q=` | 在 GitHub 上搜尋 skills |
| POST | `/api/install` | 從來源安裝一個 skill |
| GET | `/api/audit` | 掃描所有 skills 是否存在安全威脅；跟進的 source 連結無法讀取時，會像 `audit --format json` 一樣加上 `warnings` 與 `incomplete: true`。先前已接受的發現帶有 `acknowledged: true`，計入 `summary.accepted` 而非原本的嚴重程度 |
| POST | `/api/audit/accept` | 接受一個 skill 或 agent 的一個發現，或撤銷接受（`{"kind": "skill", "path": "…", "key": "…", "accepted": true}`，`path` 與 `key` 取自掃描結果的 `scanTarget` 與 `acceptKey`）。發現已不存在時回傳 `409` 與 `finding_changed` |
| GET | `/api/audit/rules` | 取得自訂稽核規則 YAML |
| PUT | `/api/audit/rules` | 儲存自訂稽核規則（驗證正規表示式） |
| POST | `/api/audit/rules` | 建立起始 audit-rules.yaml |
| GET | `/api/audit/rules/compiled` | 合併內建規則與自訂規則後的每一條規則、目前生效的 profile、目前生效的阻擋門檻，以及內建規則是否執行 |
| POST | `/api/audit/rules/builtin` | 關閉或重新開啟所有內建規則（`{"enabled": false}`） |
| POST | `/api/audit/rules/toggle` | 啟用、停用或重新調整某個規則或整個 pattern 的等級 |
| POST | `/api/audit/rules/reset` | 刪除自訂規則並還原內建預設值 |
| PATCH | `/api/audit/policy` | 設定 `blockThreshold`、`profile`，或兩者皆設。只送出 `profile` 時，如果該設定檔的門檻更嚴格，也會一併儲存。回傳目前生效的政策 |
| GET | `/api/log` | 列出帶有可選篩選條件的日誌項目 |
| GET | `/api/config` | 取得 YAML 格式的 config，並附上對應其確切內容的 `revision` |
| PUT | `/api/config` | 更新 config YAML。送出 `GET` 回傳的 `revision` 後，如果檔案在此之後有變更，會以 `409` 和錯誤碼 `config_changed` 拒絕儲存；不送出時，儲存會直接取代現有內容 |
| GET | `/api/skillignore` | 取得 `.skillignore` 內容、存在時的 `.skillignore.local` 內容，以及忽略統計 |
| PUT | `/api/skillignore` | 更新 `.skillignore` 內容。與 `/api/config` 一樣可送出 `GET` 回傳的 `revision` |
| GET | `/api/doctor` | 執行所有健康檢查（JSON） |
| GET | `/api/doctor/stream` | 以 Server-Sent Events 執行所有健康檢查：每完成一項送出一個 `check` 事件。較慢的檢查會先以狀態 `pending` 送出，之後同名的 `check` 事件會取代它，不需要它結果的檢查會先送出；最後以 `done` 送出與 `/api/doctor` 相同的 JSON |
| GET | `/api/health` | 存活探測；伺服器就緒後回傳 `200` |
| GET | `/api/version` | 目前/最新版本 + 是否有可用升級（上次自動檢查沒有得到結果時 `cliCheckFailed` 為 true）+ Nix、PyPI 或 pixi 安裝時更新 CLI 的指令（`nixUpgradeCommand`、`pypiUpgradeCommand` 或 `pixiUpgradeCommand`）+ `.skillignore` 停用內建 Skill 時 `skillDisabled` 為 true |
| POST | `/api/upgrade` | 就地執行 `skillshare upgrade`（若執行檔為開發版本則回傳 `devMode: true`；透過 Nix、PyPI 或 pixi 安裝且有較新的 CLI 待安裝時回傳 `409`，錯誤碼為 `upgrade.nix`、`upgrade.pypi` 或 `upgrade.pixi`） |
| POST | `/api/restart` | 重啟本機 UI 伺服器；可選的 `{ "clearCache": true }` body 會先清除快取的 UI 資源 |

## 就地升級

當 dashboard 偵測到有更新的 CLI 版本可用時，**Update** 對話框與 **Settings → General** 的 **Updates** 區塊都會顯示 **Update now** 按鈕：

1. UI 呼叫 `POST /api/upgrade`，在主機上執行 `skillshare upgrade`。
2. 新執行檔就緒後，UI 呼叫 `POST /api/restart` 重啟本機伺服器。
3. 瀏覽器輪詢 `GET /api/health`，並在新伺服器就緒後自動重新載入。

如果 skillshare 透過 Nix 安裝，該端點仍會更新內建的 skillshare skill，但 CLI 交由 Nix 更新。有較新的 CLI 時，它會回傳 `409`（`upgrade.nix`），對話框接著說明如何透過 Nix 更新。點擊之前，對話框就會說明如何透過 Nix 更新 CLI：`nix profile` 安裝為 `nix profile upgrade skillshare`，否則為重新建置 Nix 設定。參見 [upgrade](./upgrade.md#nix-users)。

透過 uv、pipx、pip 或 pixi 安裝 `skillshare-cli` 時處理方式相同：該端點會更新內建 skill，有較新的 CLI 時回傳 `409`（`upgrade.pypi`），對話框在點擊前後都會顯示對應安裝工具的指令，例如 `uv tool upgrade skillshare-cli`。參見 [upgrade](./upgrade.md#pypi-users)。

由 pixi 安裝的 `skillshare` conda 套件同樣回傳 `409`（`upgrade.pixi`），並提示 `pixi global update skillshare` 或 `pixi upgrade skillshare`。參見 [upgrade](./upgrade.md#pixi-users)。

如果正在執行的是開發版本（`version == "dev"`），upgrade 端點會回傳 `devMode: true`，UI 會模擬重啟而不修改磁碟上的任何內容。

如果自動重新載入沒有完成，對話框會提示你執行 `skillshare ui start` 以重新啟動背景伺服器。

## Reverse Proxy {#reverse-proxy}

若要在不使用 proxy 的情況下，透過 SSH 或 Tailscale 等私有網路開啟你另一台機器的 dashboard，請參考 [私有網路上的機器](/docs/how-to/sharing/private-network)。

如果你在共用伺服器上、透過 reverse proxy 執行 dashboard（例如 homelab、內部工具平台），可用 `--trusted-origin` 傳入你在瀏覽器中開啟的位址，並使用 `--base-path` 讓它在子路徑下與其他服務並存：

```bash
skillshare ui --base-path /skillshare --host 0.0.0.0 --trusted-origin https://tools.example.com --no-open
```

或透過環境變數：

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

dashboard 只會在 `localhost`、類似 `http://192.168.1.20:19420` 的 IP 位址、`--host` 指定的名稱，以及每個 trusted origin 上回應。其他網域名稱一律回傳 403，因為 DNS rebinding 攻擊會把它所控制的網域名稱指向你的機器。每個 origin 以協定加主機表示，連接埠不是預設值時再加上連接埠，例如 `https://tools.example.com` 或 `http://nas.local:8080`。可重複使用 `--trusted-origin`，或在 `SKILLSHARE_UI_TRUSTED_ORIGINS` 中以逗號分隔。能連到某個 trusted 位址的人都可以使用整個 dashboard，包括會寫入 Agent 所執行指令的 MCP、Hooks 與 Plugins 頁面，因此只列出你自己控制的位址，並在 proxy 端限制誰能連到它們。

### Nginx

```nginx
location /skillshare/ {
    proxy_pass http://127.0.0.1:19420;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_read_timeout 600s;
}
```

### Caddy

```
handle /skillshare/* {
    reverse_proxy 127.0.0.1:19420
}

redir /skillshare /skillshare/
```

如兩個範例所示，請保留瀏覽器的 `Host` 標頭，包括連接埠。dashboard 會將 `Host` 與 trusted origin 比對，而且請求的 `Origin` 與 `Host` 不一致時，dashboard 會拒絕變更，這樣其他網站就無法透過你的瀏覽器進行變更。Caddy 預設會保留 `Host`，不要用 `header_up Host` 改寫它。

在慢速網路上從大型儲存庫安裝或更新，或同步大量資源，都可能需要幾分鐘。Nginx 預設在 60 秒後中斷請求，所以範例把 `proxy_read_timeout` 調高到 600 秒。Caddy 預設會等到完成。

:::tip
不使用 `--base-path` 時，dashboard 的行為與以往完全相同——直接在 `localhost:19420` 存取不需要任何額外設定。
:::

## Docker 使用方式

若要在 Docker 中使用 Web UI（首次下載 UI 需要網路連線）：

```bash
make playground

# 在容器內：
skillshare ui --host 0.0.0.0 --no-open
```

然後在主機上開啟 `http://localhost:19420`（連接埠 19420 會自動對應）。

## Project Mode

Web dashboard 完整支援 project 層級的 skills：

```bash
cd my-project
skillshare ui -p
```

或者，如果 `.skillshare/config.yaml` 存在（自動偵測），直接執行 `skillshare ui` 即可。

Dashboard 會讀寫 `.skillshare/config.yaml`、同步至 project 本機的 targets，並在安裝後調和遠端 skill 項目——就跟 CLI 一樣。

## 執行時 UI 下載

`skillshare ui` 會在首次啟動時，自動從對應的 GitHub Release 下載預先建置的 UI 資源。這些資源會快取於 `~/.cache/skillshare/ui/<version>/`（遵循 `XDG_CACHE_HOME`），因此後續啟動會是即時且離線的。

- **首次執行**需要網際網路連線來下載 UI 資源（約 2 MB）
- **後續執行**使用快取的資源——不需要網路
- **升級時**，`skillshare upgrade` 會預先下載新 UI，並保留新版與升級前版本的快取；其他快取版本會被清除
- **手動清除快取**，執行 `skillshare ui --clear-cache`

## Homebrew 說明

所有安裝方式（Homebrew、Nix、PyPI、安裝腳本、手動下載執行檔）都使用執行時 UI 下載。當你執行 `skillshare ui` 時，它會在首次啟動時自動從 GitHub 下載 UI 資源。之後，會使用快取的資源離線運作。

若要清除已下載的 UI 快取：

```bash
skillshare ui --clear-cache
```

## 架構

Web UI 是一個單頁 React 應用程式，於執行時從對應的 GitHub Release 下載，並從磁碟快取（`~/.cache/skillshare/ui/<version>/`）提供服務。

```
skillshare ui
  ├── Go HTTP server (net/http)
  │   ├── /api/*    → REST API handlers
  │   └── /*        → Cached React SPA (runtime download)
  └── Browser opens http://127.0.0.1:19420
```

## 另請參閱

- [status](/docs/reference/commands/status) — CLI 狀態檢查
- [sync](/docs/reference/commands/sync) — CLI 同步指令
- [Project Setup](/docs/how-to/sharing/project-setup) — Project mode 設定指南
- [Docker Sandbox](/docs/how-to/advanced/docker-sandbox) — 在 Docker 中執行 UI
