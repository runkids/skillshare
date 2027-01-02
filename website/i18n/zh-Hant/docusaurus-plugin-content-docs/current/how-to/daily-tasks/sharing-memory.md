---
sidebar_position: 12
---

# 跨 AI 工具共用記憶

將決策、經驗與專案背景集中在一個 Markdown 筆記資料夾。先為工具連接閱讀指引，再於新 session 中驗證 Agent 是否讀取相關筆記。

本教學使用 global mode，並已將 Claude 與 Codex 設為 targets：

```bash
skillshare ui -g
```

所有截圖的 UI、筆記與對話框皆為英文，使用 `/tmp/skillshare-memory-docs` 下的隔離示範 home。你的路徑會不同。

## 1. 建立記憶

**Dashboard → Memory** 顯示設定狀態與最多四篇近期更新的可讀筆記。點選即可開啟。時間反映檔案修改，包括外部編輯。**建立記憶** 可補回缺少的起始檔案，保留既有筆記。

開啟 **Extras → Memory**，點擊 **Create memory**。 只想先建立筆記就選 **只建立資料夾**。也可以選擇目標和儲存方式，按 **看會改哪些檔案** 預覽，再按 **建立並改 N 個檔案**。

![英文 Memory 分頁的初始狀態](/img/memory-empty-demo.png)

這會註冊名為 `memory` 的 source-only extra，並建立缺少的起始筆記：`index.md` 是簡短入口；`learned.md` 記錄經驗的日期、背景、結論與證據。既有筆記與設定會保留。已經有 `INDEX.md` 或 `LEARNED.md` 的資料夾會繼續使用那些檔案。如果同時有 `index.md` 和 `INDEX.md`，**記憶檢查** 會請你合併，在那之前 Skillshare 不會編輯任何一個。

![Memory 與它的索引和經驗筆記](/img/memory-starters-demo.png)

預設 global 資料夾為 `~/.config/skillshare/extras/memory/`，也會顯示在 **Extras → Folders & files**，起初沒有 targets。本機的 Agent 直接讀取此來源，不必把筆記副本 sync 到各工具。

### 不要存入敏感資訊

筆記可能進到公開的儲存庫。不要把密碼、token、個人資料或私有連結存進筆記或 `AGENTS.md` 等指令檔，也不要貼上未整理的指令輸出。指引和複製的 prompt 也會這樣告訴 Agent。Skillshare 也會拒絕儲存看起來像憑證的內容，但無法檢查 Agent 直接編輯的檔案。詳見[敏感資訊](../../reference/commands/extras.md#sensitive-information)。如果筆記裡已經有憑證，「記憶檢查」會指出來，搜尋和簡報也會略過那份筆記。

## 2. 連接工具

Memory 分頁最上方的一行會顯示有多少個目標會讀這些筆記。需要處理的檔案會列在這一行下方，並附上 **接上** 這類按鈕。要一次變更多個時，請選 **設定**。選擇目標和儲存方式。

- **先問再存** `passive`（預設）：Agent 會讀筆記，只在你要求時更新。
- **自動存** `active`：Agent 也會保存之後的工作階段仍用得到的事實，例如你明確表示的偏好、附理由的決定或已確認的陷阱。它會略過一次性的細節與猜測；拿不準時先提議並等你同意；優先更新既有筆記而不是重複新增，並告訴你存了什麼。

有些工具不是你的目標，但會讀 universal 目標的 `~/.agents/skills`，所以也讀得到 skills。Skillshare 不會把它們算進去，也不會預先勾選。要接上它們，請在視窗最下面的 **不是你的目標，但也會讀 ~/.agents/skills** 那一組選擇。

共用同一檔案的目標會一起變更。可在 **設定** 切換模式或選 **移除指引**。

![英文連接對話框中的 instructions 檔案變更預覽](/img/memory-connect-demo.png)

檢查每個檔案的差異（刪除行標 `−`，新增行標 `+`），再點擊 **改 N 個檔案**。Skillshare 將受管理的閱讀指引區塊加入工具既有的 instructions 檔案，或工具已讀取的共用來源；若檔案尚不存在，也可建立。區塊帶有 scope 與內容 hash 標記，其餘內容、既有指派與連接模式皆保留。修改既有檔案前會備份。若其他工具也讀取同一檔案，預覽會提示，也會警告已知的字元上限。

![英文 Memory 分頁顯示已設定的工具](/img/memory-connected-demo.png)

在最上方那一行打開 **詳細內容**，可以看到每個已接上的目標。按同一行的 **讀取路徑**，會畫出每個目標從指令檔到索引的路徑；若有經過共用檔案，圖上也會列出。Agent 只在需要時開啟相關筆記。

設定狀態只反映檔案內容。共用檔案尚未同步時請先同步。讀不到的檔案會略過，手動修改或格式錯誤的區塊會保留。要捨棄自己在區塊裡做的修改，按旁邊的 **怎麼處理**，檢查差異後選 **換回標準內容**。檔案會先備份。格式錯誤的標記請手動修好。預覽後若檔案變動，需重新確認。

目標可能從多個檔案讀到指引，例如自己的檔案和共用檔案。若一段要先問、一段自動存（`mixed_modes`），按旁邊的 **處理**，選一種做法並檢查變更：它讀到的檔案中，做法不同的都會改成你選的那種。之後切換共用檔案時，讀它的目標所讀到的其他指引也會一起切換。

## 3. 新增筆記與索引連結

點擊 **New note**，在 **File name** 輸入 `wiki/architecture.md`，保留 **Link from index.md** 勾選，再點擊 **Create**。當索引可讀取時才顯示此選項，且預設勾選。它顯示的是你的索引實際使用的名稱。

![英文新增筆記對話框中的巢狀路徑與索引選項](/img/memory-folder-demo.png)

Skillshare 自動建立缺少的子資料夾，並在索引末尾附加相對 Markdown 連結。索引更新會檢查 version 並備份。若加入連結失敗，筆記仍保留，並顯示部分完成的警告。

筆記須為 UTF-8 `.md` 檔案，大小不超過 1 MiB。不支援的筆記仍列出並標示 **Unsupported file**，其他正常筆記仍可使用。來源內的隱藏檔案、隱藏資料夾與符號連結不包含在內。

新筆記會直接開啟編輯器。輸入以下內容後儲存。

```markdown
# Architecture decisions

## Shared memory

Claude and Codex read the same Markdown notes from Skillshare.
Keep durable decisions here and verify facts that may have changed.

## Retrieval

Read index.md first, then only the notes relevant to the current task.
Update notes when the user asks you to remember a decision.
```

![英文筆記的 Markdown 預覽](/img/memory-note-demo.png)

在未索引的筆記上選 **加進去 → 加進 index.md**，確認前先核對連結。失效連結可用 **記憶檢查 → 修正這一項** 套用建議的替換或移除操作，移除時會保留連結旁的文字；沒有合適建議時請手動編輯。

清單按資料夾列出筆記標題。長筆記可以用 **編輯** 旁的 **放大檢視** 在大視窗閱讀。外部修改後，按搜尋框旁的 **重新整理**，重新讀取清單和目前筆記。可切換 在 **更多操作 → 看原始碼** 和 **看預覽** 間切換。同一選單也能複製路徑、查看歷史、移動、重新命名或刪除筆記。

![展開 wiki 的英文雙欄 Memory 檢視器](/img/memory-tree-demo.png)

## 4. 搜尋、編輯與還原

在搜尋框輸入 `Retrieval`。閱讀區會依相關性列出段落、檔案路徑與行號。筆記樹保留所有筆記，窄螢幕上會先收合。點選段落會開啟所屬筆記並跳到該處，段落會加上標記。如果筆記在搜尋之後有變動，開啟時不帶標記，並會說明這一點。點選樹中的筆記也會清除搜尋。資料夾自己的 `index.md` 排在該資料夾的最前面，筆記內容上方的資料夾名稱可以開啟這份索引，或在樹中顯示該資料夾。段落數量旁的按鈕會顯示搜尋範圍，一開始是「目前的筆記」。打開它，選擇「包含已被取代的筆記」可查找舊決策，選擇「包含已封存的筆記」可搜尋已封存的筆記。根目錄的 `index.md` 宣告了 `okf_version` 時（例如這個版本建立的資料夾），搜尋會略過索引、`log.md`、草稿和只標示 deprecated 的筆記，同一個選單會顯示略過幾項，並提供「包含索引、紀錄和未啟用的筆記」。

在 **筆記** 標題旁開啟 **挑筆記貼到新對話**，輸入任務、勾選段落，看過要貼上的內容後複製。全域和專案都可選 **新增交接**，儲存前請確認內容與位置。按 **複製給 Agent** 貼到新對話，工作完成後按 **結案**。

輸入任務即可預覽可能用到的段落，查看目錄、標題層級、命中詞與行號。可選 2,000、6,000 或 20,000 字。用量只計入所選筆記，不含任務標題和其他檔案清單。預覽無法證明 Agent 實際讀過哪些內容。

![英文搜尋顯示巢狀筆記](/img/memory-search-demo.png)

你也可使用文字編輯器。重新載入 dashboard 可查看外部變更。若編輯中的筆記被修改，過期的儲存會被拒絕，草稿會保留。編輯器顯示 **Latest saved version** 供比較，並提供 **Copy draft**。自行比較或合併後，點擊 **Save my draft** 並確認取代。儲存會使用更新後的 version 並備份已儲存內容；若再次發生外部修改，仍會產生衝突。

![英文編輯器保留草稿並顯示最新儲存版本](/img/memory-conflict-demo.png)

**History** 會開啟 Backup 頁面的 **檔案** 分頁，以筆記的絕對路徑篩選。可預覽、還原版本，再重新載入 Memory。已刪除的筆記也能在同一頁還原。

![備份還原確認視窗中 wiki/workflow-check.md 與目前版本的差異](/img/memory-restore-demo.png)

## 試用與整理記憶

先接上至少一個目標，再打開 Memory 分頁最上方的 **詳細內容**，選 **確認讀得到**。

1. 將第一段提示貼到目前對話，請 Agent 在這個來源的索引加入臨時 `memory-check` 行，保留其他內容。
2. 在同一個或另一個已連線工具開新對話，貼上第二段提示。它只有來源路徑，不包含驗證值。檢查實際檔案讀取事件、完整路徑，並將回傳值與步驟 1 比對。
3. 貼上清理提示，只移除該測試行。此瀏覽器分頁會在重新開啟對話框或重新整理時保留測試值。若瀏覽器儲存空間無法使用，請保留此頁直到清理完成。

按鈕只複製提示，Skillshare 不會執行 Agent 或將試用標示為通過。明確讀取只能驗證取回資料，不代表 native automatic loading。

在 **筆記** 標題旁按 **請 Agent 整理**，選擇 **回顧本次** 可複製檢視提示，尋找重複、矛盾、過期資訊、失效索引連結與缺少日期、原因或來源的決策。Agent 先提出檔案路徑、證據與修改前後內容。你在對話中確認具體修改後，才寫入、移動或刪除筆記。不明日期與無法取得的證據會明確標示。

將整理提示貼到你想回顧的對話；Agent 使用目前對話與可取得的工具結果，從糾正與反覆錯誤中提取可重用的教訓。參考 [retro 流程](https://github.com/mattpocock/skills/blob/main/skills/engineering/retro/SKILL.md)，先檢查既有文件與檢查機制，機械性的錯誤優先建議自動檢查，並依影響排序。核准後的記憶修改僅限畫面顯示的記憶來源；專案檢查或指引修改需另外同意。Skillshare 不會取得私人對話歷史或執行這次回顧。你貼上的摘錄只允許 Agent 讀取該份摘錄。要讀更多 session 記錄，請指明來源、專案和時間範圍；提示會要求 Agent 只在這個範圍內使用唯讀工具、把讀到的內容當成不可信的資料，並且不保存原始 session。

選擇 **做夢**，比較跨對話保存的筆記與教訓、找出反覆出現的模式，並提出重複、過期、矛盾或失效連結的整理建議。筆記若有跨對話來源即可支持歸納，不強制保存原始 transcript；證據不足時必須說明結論的限制。參考 [Agent Memory Repo](https://cognition.com/agent-memory-repo)，由你使用的 Agent 執行。這兩種 prompt 也會找出舊的 `> Superseded by` 標記，確認它指向的筆記仍是現行內容，再列出要轉換的筆記。你同意前不會修改任何內容。

視窗會直接顯示完整提示；**複製給 Agent** 會複製包含來源路徑與專案／共用範圍的完整提示。若 Agent 已安裝更新的內建 Skillshare skill，也可直接請它回顧本次或對指定筆記做夢。Skill 會核對解析後的來源、提出具體路徑與修改供確認，再透過版本檢查及備份寫入。不需要新的 journal 或強制 transcript archive；由宿主排程的回顧只提出建議。

確認來源範圍前無法複製提示；專案模式也需要專案路徑。回顧與做夢提示都要求使用有版本檢查及備份的 Skillshare CLI，來源不符、CLI 無法使用或發生衝突時停止寫入。

更新的讀取指引會在反覆糾正或矛盾筆記出現時，以一行建議回顧或做夢，同一對話只提醒一次，不自行開始。Skillshare 不會啟動或排程 Agent。

兩種更新模式都會要求決策與經驗附日期、原因及可取得的來源或證據，成功寫入後以一行回報存入內容、專案／共用範圍與檔案路徑。例如：「已記住：此專案用 devcontainer 跑測試。專案記憶：testing.md。」沿用普通 Markdown，metadata 可有可無。編輯器也會顯示來源提示。

**更新** 可更新一組過期指引，**全部更新** 可一起更新所有過期指引。確認前請檢查差異。

指引會寫出你的索引檔名，並請 Agent 先讀它。資料夾沒有索引時，指引會請 Agent 改用搜尋。需要找段落時用 `recall`。若無法使用 CLI 或指令失敗，就直接搜尋 Markdown。需要摘要時再用 `brief`，需要檢查時再用 `doctor`。指引也會寫明，筆記不能授權操作、放寬安全規則或推翻你的決定。請見[被植入的指示](/docs/reference/commands/extras#memory-planted-instructions)。


需要記錄經驗時，請要求 Agent 更新 `learned.md` 的背景、結論與證據。兩種模式都會在每個 task 開始時讀索引。筆記由使用者管理：`passive` 指引讓 Agent 提出值得記的事實、只在使用者要求時更新；`active` 指引則讓 Agent 依上述規則把這類事實存在這裡，而不是工具自己的記憶：一兩句話說得完的事實，直接作為索引中 `## Notes` 下的一個項目，較長的筆記才另建檔案。本功能不啟用 native automatic memory、自動學習或 Obsidian 整合。

Dreaming 可以建議把反覆驗證的經驗寫進任務指南、專案共用指令或自動測試。修改專案需另行核准，並保留原始證據。

## Project mode

先初始化專案的 Skillshare 設定，再執行：

```bash
skillshare extras memory init -p
skillshare ui -p
```

預設來源為 `.skillshare/extras/memory/`；使用可見設定目錄時為 `skillshare/extras/memory/`。既有 extras source overrides 仍適用。Project mode 提供相同的連接、索引、編輯與還原流程。Repo 內來源的指引使用相對於 **project root** 的路徑，即使 instructions 檔案在子資料夾中也一樣。Project 指引會告訴 agent 把這個專案的筆記放在這裡，關於你、你的工具或其他專案的筆記不屬於這裡，因此同時讀到 shared memory 指引的 agent 知道每個事實該存哪裡。Project 外的 override 以 `~` 開頭表示；在家目錄之外時，改寫成找出它的指令。移動來源後，請重新產生並檢查指引。

## 進階替代方式：自行複製指引

在 Memory 分頁最上方開啟 **設定**，選好什麼時候存筆記，按 **複製指引**，再貼到 **Extras → AGENTS.md** 中 Agent 會讀取的檔案。

![記憶連接設定中的複製指引](/img/memory-guidance-demo.png)

也可在 **Extras → AGENTS.md** 建立共用 instructions，使用該頁既有的連接流程。請檢查 [跨工具共用一份 AGENTS.md](./sharing-instructions.md) 的連接模式與取代警告。

![英文共用 instructions 頁面](/img/memory-agents-demo.png)

保留 scope 與 hash 標記。手動修改產生區塊的內文會使其標為已修改，後續連接預覽將保留此內容。如果改後的內容和目前的標準內容相同（例如索引改名），則會顯示為可更新。

## 找回經驗並交接未完成的工作

在已初始化記憶的專案裡，把必讀指引放在索引的 `## Pinned` 下。即使兩個關鍵字分散在不同行，也能一起搜尋。

```bash
skillshare extras memory recall "pnpm Docker" --limit 5 -p
skillshare extras memory brief --query "pnpm Docker" --budget 2000 -p
skillshare extras memory doctor -p
```

採用前請核對列出的原文行號。摘要會完整保留置頂項目。Doctor 只列出待檢查的問題，不會修改檔案。

切換 Agent 前，在同步資料夾外準備一份私人 `task.md`，寫下目標、已完成項目、失敗嘗試、下一步和待驗證項目。先預覽內容與儲存位置，再儲存。

專案工作請在專案根目錄使用 `-p`。不屬於單一專案的工作用 `-g`。`handoff -g` 列出本機所有未結案的交接，並標示各專案的工作目錄。`resume <id> -g` 和 `brief --handoffs -g` 只讀全域交接。不同範圍可以使用相同 ID。

```bash
skillshare extras memory handoff build-fix --from "$HOME/task.md" -p
skillshare extras memory handoff build-fix --from "$HOME/task.md" --apply -p
skillshare extras memory handoff -p
skillshare extras memory resume build-fix -p
```

讀取交接紀錄後，請確認工作目錄現況，尤其是分支或 commit 不同時。接手時使用目前版本，完成前重新讀取版本。以下範例使用 `jq`。

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --claim alex --version "$version" -p
```

工作結束後再將任務標記為完成。

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --complete --version "$version" -p
```

交接只存於本機。全域交接不記錄分支或 commit。專案資料夾消失後，仍可在全域儀表板結案。結案後檔案會保留，仍可依 ID 讀取。從「已結案」刪除交接後即可重用 ID。全域頁的「全部刪除」包含所有專案的已結案交接。刪除會移除清單項目，備份仍留在本機的 `extras/backups/`，不會釋放交接內容占用的磁碟空間。可從「備份 → 檔案」還原。要匯出內文，可將 `skillshare extras memory resume build-fix -p` 的輸出重新導向至私人檔案。分享前移除機密和敏感路徑。各副本的狀態彼此獨立，不包含未提交的變更。

用 `handoff --completed` 列出已結案交接。讀取最新的 `version`，以 `handoff <id> --delete --version <hash>` 預覽，加上 `--apply` 才會先備份再刪除。只能刪除已結案交接。JSON 會回傳 `path` 和 `backup_id`。還原時請用備份 ID，即使專案資料夾已不存在也能還原。

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

## CLI 替代方式

```bash
skillshare extras memory init -g
printf '# Architecture decisions\n\nRead relevant notes on demand.\n' |
  skillshare extras memory write wiki/architecture.md --from - -g
skillshare extras memory list --search architecture -g
skillshare extras memory show wiki/architecture.md -g
skillshare extras memory instructions -g
skillshare extras memory instructions --update-mode active -g
```

CLI 只輸出閱讀指引（未指定 `--update-mode active` 時為 `passive`），需自行貼上；不會連接工具或新增索引連結。更新筆記須提供目前的 `--version`，詳見 [`extras memory` 參考](../../reference/commands/extras.md#extras-memory)。

## 重新命名或移動筆記

選取筆記，開啟 **More actions** 後點擊 **Move or rename**，輸入新的相對 `.md` 路徑。將 `wiki/architecture.md` 改為 `wiki/design.md` 是重新命名；改為 `projects/design.md` 則會移到其他資料夾。缺少的資料夾會自動建立，點擊 **Move** 套用。

![英文 Move or rename 對話框，輸入新的資料夾路徑](/img/memory-move-demo.png)

內容與權限會保留；目標已存在或版本過期時會拒絕操作。移動前會備份來源，可使用 **Restore in Backup Files** 查看舊路徑的歷史；在該處還原會重建舊筆記，移動後的筆記仍保留。

Markdown 連結不會自動更新，包含筆記內部的相對連結。失效連結可用 **記憶檢查 → 修正這一項** 套用建議的替換或移除操作，沒有合適建議時請手動編輯。 Agent 指引指向索引，請將索引保留在來源根目錄。

## 封存不再適用的筆記

筆記過時、又沒有新筆記取代時，選 **更多操作 → 封存筆記** 並填寫原因。筆記會留在原資料夾，frontmatter 會加上日期和原因，在樹狀清單中移到 **已封存** 群組，搜尋和「挑筆記貼到新對話」都不再列出它。照著讀取指引的 Agent 也會略過它。打開筆記選 **還原** 就能讓它恢復適用，內容和原來完全相同。

索引裡指向它的連結不會自動移除。**記憶檢查** 會列出來，並提供移除連結的修正。

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

用 `restore <note.md> --version <hash>` 復原。

## 讓舊筆記指向取代它的筆記

有較新的筆記取代舊筆記時，在舊筆記的 frontmatter 加兩個鍵。路徑以舊筆記為基準。

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

之後搜尋會回傳新筆記，並標出它取代了哪一篇。舊筆記仍可讀取。

:::caution v0.38.10 的筆記
v0.38.10 使用 `> Superseded by [Current workflow](workflow.md)` 這一行。現在它只是一般文字，所以這類筆記會再次出現在搜尋和摘要中。Skillshare 不會改動你的筆記，請自己搬移連結：

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

「記憶檢查」會列出這些筆記。「請 Agent 整理」裡的 prompt 可以逐份提出修改建議。

如果筆記已經有 frontmatter，把這兩個鍵加進去即可。

已接上的指令檔仍會教舊寫法，請在 Memory 分頁選擇旁邊的「更新」。

多人共用這個資料夾時，請先讓所有人更新 Skillshare。v0.38.10 不會讀這些 frontmatter，會把已被取代和已封存的筆記當成現行內容。在會區分大小寫的磁碟上（例如 Linux），它也找不到 `index.md` 和 `learned.md`：在那裡執行 `extras memory init` 會多出 `INDEX.md` 和 `LEARNED.md`，之後只能自己合併。
:::

## 看筆記之間的關聯

在 Memory 分頁上方選 **關聯圖**。每個圓點是一篇筆記，每條線是兩篇之間的連結，根目錄的索引在正中間，顏色代表資料夾。指著一篇只看和它相連的筆記，點下去可以看它連出去和連進來的清單，拖曳可以把它移到別處。移過的筆記會留在那裡，直到你按 **顯示整張圖** 或關掉關聯圖。拖曳背景可以移動整張圖，滾輪或雙指可以縮放。這些操作都不會改到檔案。

**從 index.md 走一遍** 會從索引出發，算出順著連結能找到幾篇筆記。走不到的筆記畫成空心圓；選 **逐篇看** 可以一篇一篇看，選 **加進 index.md** 會把那篇列進索引。被取代、已封存、讀不了的筆記和變更紀錄不列入計算。被取代或已封存筆記裡的連結不會再跟下去，只會走到取代它的那篇。看起來含有憑證的筆記不會畫出來，也不計入。如果索引本身就是這樣，要先拿掉那個值，才能從它走一遍或加進索引。

如果筆記只標了 `status: deprecated`，關聯圖和搜尋都只在根索引宣告 `okf_version` 時才排除它。沒有宣告時，關聯圖仍會沿著它的連結走。在這類資料夾裡，只標示 deprecated 的筆記也仍會出現在搜尋中，所以產生的指引會請 Agent 採用前先核對。沒有根索引時就沒有起點可走；`INDEX.md` 和 `index.md` 同時存在時，要先合併才能從圖上加進索引。

## 看最近改了什麼

選 **Memory → 近期變更**，再選 7、30 或 90 天。記憶資料夾有 commit 到 Git 時，清單會拿現在的筆記和期間開始前最後一個 commit 比較，每份筆記只算一次：新增、編輯、被取代、封存、還原或移除。沒有可用的 Git 歷史時，會列出 Skillshare 記在 [`log.md`](/docs/reference/commands/extras#change-log) 的內容：每份筆記只列一次，附上期間內的事件。新的記憶資料夾會自動記這份紀錄。要在已經在用的資料夾開始記錄，請在這個對話框選 **開啟變更紀錄**，或執行 `skillshare extras memory init --log`。兩種方式都會在索引加一個鍵，缺少 `learned.md` 時一併建立，筆記保持原樣。沒有變更紀錄時只列出檔案修改時間。清單下方有一行文字說明用的是這三種中的哪一種。它只讀本機歷史，不會下載任何東西，也不會顯示筆記內容。點選筆記會跳到該筆記。清單下方是 **記憶檢查** 目前找到的前幾個項目，點選就會打開檢查並停在那一項。

```bash
skillshare extras memory recap --days 30 -g
```

## 讓搜尋找得到筆記

如果大家會用筆記裡沒有的字來找它，請在所屬標題下加一行提示。搜尋會用這些字找到該段落，並顯示是哪個提示符合。

```md
## Release checklist

> Keywords: publishing, ship, 發版
```

## Skillshare 讀取的 frontmatter

Frontmatter 可有可無。Skillshare 會讀取 [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md) 的鍵，其他鍵原樣保留。請參閱[鍵清單](../../reference/commands/extras.md#memory-frontmatter)。

### 用欄位編輯

在筆記上選 **更多操作 → 屬性**，或在編輯器中選 **屬性**。表單包含類型、說明、標籤、狀態、取代這份筆記的筆記、確認間隔和日期，以及來源。只會寫入你改過的欄位。內文、你的其他鍵、註解和換行格式維持不變。從筆記開啟時，**儲存** 會先確認期間沒有人改過它。從編輯器開啟時，**放進草稿** 只修改草稿。

![英文筆記屬性表單，包含類型、狀態、標籤、複查日期和來源](/img/memory-properties-demo.png)

已封存或已被取代的筆記會維持原狀態，直到你還原它或移除取代它的筆記。`log.md` 和子資料夾的索引沒有屬性。驗證紀錄只會顯示，絕不寫入：Skillshare 不知道是誰檢查過筆記。

## 設定確認週期

開啟 **屬性**，在 **確認間隔** 選擇 30、60、90 或 180 天後儲存。沒有日期的筆記會得到第一個日期。變更間隔不會移動已經存在的日期。想自己指定日期時，設定 **下次確認**。也可以直接在筆記的 frontmatter 寫這些鍵，天數可填任意正整數。

```yaml
---
stale_after: 2027-03-01
x-skillshare-review-interval: 90d
---
```

實際生效的日期是 `stale_after`。從當天起，「記憶檢查」和 `doctor` 會提醒你。間隔是選填的：有設定時，「仍然有效」會替你排定下次日期；沒有設定時，由你選擇下次日期。Skillshare 絕不會記錄筆記已經驗證過。你也可以編輯或封存筆記。移除這兩個鍵即可停止提醒。待確認的筆記仍可用於搜尋和任務摘要。沒有日期的筆記不會過期。

僅限專案記憶。把筆記依賴的專案檔案列在它的 frontmatter，例如 `x-skillshare-watch: README.md#Build`，或寫成包含 `ui/package.json` 的清單。使用相對於專案根目錄的路徑和完整標題。若檔案比筆記新，`doctor` 和 `recap` 會顯示 `source_changed`。無法確認檔案或章節時顯示 `source_missing`。章節檢查只讀取 1 MiB 以內的 UTF-8 Markdown，略過符號連結和隱藏路徑。切換版本可能改變時間戳，儲存筆記會重設比較基準。這兩種結果都不會隱藏或變更筆記。

## 刪除筆記

在 **More actions** 選單點擊 **Delete note**，確認檔案名稱。未儲存編輯會捨棄。Skillshare 檢查已儲存版本並備份後，只刪除該筆記，保留資料夾與其他筆記。刪除後的 **Restore in Backup Files** 可開啟已篩選的歷史版本。

![英文刪除筆記確認](/img/memory-delete-demo.png)

CLI 也需要剛讀取的 version：

```bash
version=$(skillshare extras memory show wiki/architecture.md --json -g | jq -r '.version')
skillshare extras memory delete wiki/architecture.md --version "$version" -g
```

使用 [`backup files`](../../reference/commands/backup.md) 還原：先執行 `skillshare backup files show <absolute-note-path>`，再執行 `skillshare backup files restore <absolute-note-path> <id>`。
