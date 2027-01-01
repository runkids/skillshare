---
sidebar_position: 9
---

# 跨工具管理 plugin

一個 plugin 可以包含 Skills、MCP 連線、hooks、腳本，以及其他共同運作的檔案。
Skillshare 會保持這個套件完整，並讓你選擇哪些工具要接收它。你不需要撰寫 YAML 就能開始使用。

## 新增你的第一個 plugin

在 dashboard 中，開啟 **Plugins → Add plugin**：

1. 貼上一個 GitHub repository（`owner/repo`）、HTTPS Git URL，或本機目錄。
2. 若來源包含多個 plugin，選擇其中一個，然後選取相容的工具。
3. 檢視變更並套用。

![Add plugin 對話框：找到的 plugin，以及相容與不支援的 targets](/img/plugins-add-dialog.png)

大多數使用者只需要一個 repository 與 target 勾選框。選填的 **Git 分支、標籤或 commit** 欄位可選擇特定 release。探索結果會分別顯示每個 target 的元件與相容性。當 OpenCode 因為偵測不到其進入點而被列為不支援時，該列的 **Set entry path** 會使用已建置的檔案並重新搜尋來源，同時保留你先前的選擇。安全的相對 repository symlinks 會被保留。

同樣的引導式流程也能在終端機中使用：

```bash
skillshare plugin add
```

Claude Code、Codex、Copilot、Antigravity CLI、Grok、Muse Code、Pi 或 OpenCode CLI 必須安裝在 **Skillshare 後端執行的所在位置**。
`package.json` 列有 dependencies 的 Oh My Pi plugin，那裡還需要 bun。
Codex 的話，Codex 桌面 app 內附的 CLI 也算；Codex 裝在其他位置的機器，請設定 [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)。
Cursor 與 Antigravity desktop 則是直接在其本機 plugin 目錄中接收完整的檔案。
在容器中執行的 dashboard 無法管理僅安裝在主機上的 plugin。請改用本機 CLI，或將 Skillshare 與原生 client 並行執行。

安裝 target 包含 **Claude Code、Codex、Cursor、Antigravity Desktop、Antigravity CLI、
GitHub Copilot CLI、Muse Code、Pi 與 OpenCode**。Grok 需要先在原生環境安裝並信任後才能匯入。
Muse Code 只有在你用 `muse plugins approve` 核准後，才會執行 plugin 的 hooks 與 MCP server；
Skillshare 絕不會核准它們。
Kimi、Hermes 與 Devin 格式可被探索到，但無法自動安裝，介面會說明原因。
請選擇為你的 target 發布的格式；Skillshare 不會在工具之間轉換 plugin 格式。
Project mode 支援 Claude、Antigravity Desktop、Pi 與 OpenCode。
Antigravity Desktop（`antigravity` 或 `agy`）與 CLI（`antigravity-cli`）使用各自獨立的儲存區。請選擇你實際使用的那一個。

## 已經安裝過了嗎？

選擇 **Import installed** 並選取一個原生安裝。匯入只會記錄它，
不會重新安裝、複製其驗證資訊，也不會改變它在該 Agent 中是否啟用。
匯入功能適用於 Claude、Codex、Copilot、Antigravity CLI、Grok、Muse Code、Pi 與 OpenCode；
Cursor 與 Antigravity 本機套件則請使用 **Add plugin**。
要一次匯入多個，勾選它們（或勾選 Agent 標題）後選擇 **Import selected**；
會逐一匯入，對話框保持開啟。有資源過濾器的安裝會在預覽後單獨匯入。

```bash
skillshare plugin import review@team --from claude --no-tui
```

如果同一個邏輯套件對不同工具使用不同的原生發佈形式，請對每種發佈形式使用相同的
`--name` 搭配對應的 target 分別新增／匯入。Skillshare 不會從顯示名稱推斷等價關係。

匯入記錄本機安裝。在另一台機器，sync 會略過 native-only 宣告並提示需要本機匯入。請先在原生用戶端安裝，再以相同的 `--name` 匯入本機 ID。也可使用 dashboard 的套件選擇或 TUI 的具名選項。匯入既有來源宣告不會改變共用來源或其他機器的安裝。

[Plugins](/docs/reference/commands/plugin#host-state)

如果某個 Agent 上的 plugin 是匯入的，而這個 plugin 有 Git 或本機來源，可以在它那一列的選單，或更新對話框的那一列，選擇 **Let Skillshare manage**。預覽會一次完成兩件事：移除該 Agent 自己裝的那份，並從來源安裝；安裝會被擋下時，什麼都不會改。之後 Skillshare 會和其他 Agent 一起檢查、更新它。npm 套件和關閉同步的 Agent 不會有這個選項。

## 選擇要同步到哪裡

每個受管理的綁定都有一個勾選框。這個勾選框代表**在同步時包含此 target**，
而不是「在該 Agent 內部啟用」。

- 勾選它，然後同步以安裝缺少的 plugin。
- 開啟一個 plugin 的列也會列出其來源有提供套件、但尚未勾選的其他 Agents。勾選其中一個會開啟安裝預覽。來源無法提供的 Agents 會在該列末尾以數字統計，點選該數字可查看原因。
- 新增 plugin 時可以一個 Agent 都不勾。它會留在 Skillshare 中並顯示 **尚未選擇 Agent**，直到你在該列勾選 Agent 之前都不會安裝任何東西。
- 取消勾選它，然後同步以移除該受管理的安裝。
- 套件定義仍會保留，因此之後可以再次選取該 target。
- 在 Claude 或 Codex 內部被停用的 plugin 仍會維持停用；請在該工具中管理原生設定。
- 從同一個來源新增的 plugin 會合併成一列，顯示其中有幾個在同步。展開它可看到每個 plugin 自己的列；這一列的選單可一次全部更新、暫停或恢復同步，或全部移除。
- 勾選列最前面的方塊（可跨區塊）就能一起操作。底部的操作列可開始或暫停同步、更新上次檢查找到新版的項目，或全部移除；不適用的 plugin 會被略過。
- 想讓某個 plugin 只安裝在部分機器上時，在不同的那台機器上開啟它的選單，選擇 **只設定這台機器…**。每個 Agent 會有一個針對這台機器的開關，下方顯示其他機器的狀態；**還原** 會恢復成那個狀態。這項選擇儲存在這台機器的狀態中，而不是共用設定，該列及其 Agent 會顯示 **這台另外設定**。在列裡勾選 Agent 會改變所有機器，並清除這台機器自己的選擇。對應的 CLI 選項是 [`--machine-local`](/docs/reference/commands/plugin#machine-local)。

在 dashboard 中，Plugins 頁面右上角的 **Sync** 方塊會列出下一次同步將為每個 Agent
安裝或移除的內容。點選其按鈕會開啟預覽；在你確認之前，任何 Agent 都不會有變動。
plugin 清單會立即顯示，而方塊下方的 **Agents** 欄位則會隨著各個 Agent 的 CLI 回應而逐步填入。
執行後，方塊會列出結果：失敗排在最前，接著是其他變更，結果相同的 Agent 合併成一列。沒有變化的項目收成一行 **Unchanged**，展開後每個 plugin 一列，Pi 套件分開列出。預覽也用同樣方式，把不會變動的項目收在要執行的變更下方。清單會顯示每個 Pi 套件的已安裝版本，讀取自 Pi 安裝的套件。

```bash
skillshare plugin disable review --target codex --no-tui
skillshare sync plugins --dry-run
skillshare sync plugins --no-tui
```

plugin 的選單中有 **View files**：即已審閱過的來源本機副本，唯讀，並以 Markdown 格式呈現。
匯入的 plugin 沒有本機副本，因此也沒有這個項目。

頁面標題列或 plugin 選單中的 **Share** 會列出從 HTTPS Git Source 加入的 plugin。勾選幾個後，
複製一行指令即可依序把它們全部加入。每個 add 都帶 `-g`，所以即使在專案裡執行，也會加到全域設定。
指令預設還帶 `--no-tui`，加入時不會詢問；執行的人之後再到 Plugins 頁面勾選 Agent 安裝。
勾選「每個項目都詢問要裝到哪裡」會拿掉 `--no-tui`，每次加入都會開啟 Agent 選擇畫面。
來自本機目錄的 plugin 不會列出，因為那個路徑只存在你的機器上。

同一個對話框還會在 plugin 之後列出 npm 套件。npm 套件在加入時下載，所以指令會指定 target：
`skillshare plugin add npm:<package> --target pi -g --no-tui` 會直接裝進 Pi；只有 Oh My Pi 有的套件則指定 `--target omp`。
勾選「每個項目都詢問要裝到哪裡」時，指令不帶 target，改為詢問要用哪些 target。
來自 Git 或本機路徑的 Pi 套件不會列出。

plugin 與一般的 Skill 及 MCP 同步是分開的。它們所包含的元件不會同時複製到獨立的
Skillshare Source 中。

## 更新與復原 {#updates-and-recovery}

儀表板一直開著時，一天內回到 Plugins 頁面會直接顯示上次的檢查結果，不會再詢問。重新載入頁面、有 plugin 沒能檢查、在這裡新增、同步、更新或移除 plugin，或點 **Check updates** 時，會重新檢查。重新檢查期間保留已有結果。點「工具」旁的重新整理按鈕會重新詢問各 Agent；要立即檢查更新，請點標題列的 **Check updates**。所有 plugin 會同時檢查：每一列在自己的檢查完成後就顯示結果，標題列會顯示這次檢查詢問的 Agent（回應前顯示為灰色）和已檢查的數量。像打開頁面時那樣，檢查與「工具」欄同時進行時，會共用對每個 Agent CLI 的同一次詢問；Codex 可能會分開詢問，這樣檢查就不用等它的 plugin 目錄。無法檢查的 plugin（包括 Agent 的 CLI 在 3 分鐘內沒有回應的情況）會顯示 **Check failed**，滑鼠移上去可以看到原因。source 有較新版本的列會顯示 `old → new`，標題列的按鈕會變成 **Update N**。點下去會開啟一個對話框，列出所有有更新的 plugin，預設全部勾選，並顯示各 plugin 安裝在哪些 Agent 上；取消勾選某個 plugin 或某個 Agent 即可排除。**這個版本新增** 會列出更新為 plugin 新增的內容，例如 hooks。**Update N plugins** 會逐一執行所選項目，並把每一列顯示為等待中、更新中、已更新、失敗或已略過。**Stop after this one** 會在正在更新的 plugin 完成後停止，其餘不再更新。失敗的列會列出已更新和失敗的 Agent 以及錯誤訊息，**Retry** 只會重送失敗的 Agent。結果會同步到頁面，不需要再檢查一次。如果 source 在檢查之後有變動，則不會安裝任何內容；請再檢查一次以審閱新版本。Pi 的 npm 套件是例外：Pi 會安裝 npm 標為 latest 的版本。你手動開始的檢查如果全部都是最新版本，標題列按鈕會短暫顯示 **All up to date**，不會開啟對話框。如果剩下的只有匯入的 plugin（由各自的 Agent 檢查），按鈕會改為顯示 **No updates; imports not checked**，滑鼠移上去可以看到原因。

Pi Roam 的 source 也算在同一個數量和對話框裡。每個 source 會連同其中所有 plugin 一起更新，排在其他所選項目之後。Skillshare 還沒有管理的 source，或需要先在 Pi Roam 裡處理的 source，會列在 **Update inside the Agent** 下。

Claude 可透過其原生 CLI 更新。Codex 會以已審閱的快照再次 add 該 plugin；但若它在 Codex 中被停用則不會更新，因為 add 會把它重新啟用；匯入的 Codex plugin 則以升級其 marketplace 的方式更新。Cursor 與 Antigravity 會在檢查過本機是否有編輯後，取代受管理的本機副本。Pi 與 OpenCode 會更新已審閱的快照。Oh My Pi 會先移除自己的安裝，再重新安裝已審閱的 commit，不會執行 OMP 原生的 upgrade。Copilot 與 Antigravity CLI 可以在保留已知啟用狀態的同時重新整理已審閱的來源。Muse Code 會重新安裝重新整理後的快照，並讓你在 Muse 中停用的 plugin 維持停用；之後請再次核准它的 hooks 與 MCP server。Grok 的更新仍留在原生工具中進行，對話框會把這類安裝獨立列在 **Update inside the Agent** 下；匯入套件的限制請參閱指令參考。不再提供相容 plugin 的 source 會列在 **Cannot update** 下。無法連接的 target 會連同原因回報為失敗，該 plugin 的其他 Agent 仍會照常更新。

Pi 的 npm 套件沒有可比對的 source，所以檢查時會拿已安裝版本和 npm 上的最新版本比較。Oh My Pi 的 npm 套件也以同樣方式檢查，拿 Skillshare 安裝的版本來比較；更新時和其他 source 一樣安裝新版本。

如果某個 target 失敗，結果會保留其餘成功的結果。請先解決原生 client 的驗證或設定問題，
再重新同步該 target：

```bash
skillshare sync plugins review --target claude --no-tui
```

快照由 Skillshare 擁有。若其內容已被外部編輯，Skillshare 會阻擋覆寫，讓你能先保留那些編輯。plugin 的腳本執行時在快照或 Cursor、Antigravity 的本機副本中留下的 Python `__pycache__` 資料夾不算編輯（快照的例外是 plugin 的來源本身就附有 `__pycache__`），更新時也不會保留。
來源摘要（digest）用於偵測變更；它並不保證每個原生安裝或匯入的 marketplace 在不同機器間都能重現。

如需自動化、範圍細節與所有旗標，請參閱 [plugin](/docs/reference/commands/plugin)。
