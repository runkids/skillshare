---
sidebar_position: 2
---

# extras

管理與 skill 一起同步的非 skill 資源（rules、commands、prompts 等）。

## Overview

Extras 是 skillshare 管理的額外資源類型——可以把它想成「給非 skill 內容用的 skill」。常見的使用情境包含跨工具同步 AI rules、編輯器 commands，或 prompt 範本。

每個 extra 都有：
- 一個**名稱**（例如 `rules`、`prompts`、`commands`）
- 一個**source 目錄**——可透過 `extras_source` 或個別 extra 的 `source` 設定，預設為 `~/.config/skillshare/extras/<name>/`（global）或 `.skillshare/extras/<name>/`（project）
- 一個或多個檔案同步的 **target**

在 dashboard 中，**Extras → Folders & files** 會列出每個 extra 及其 targets 與模式：

![Extras › Folders & files：rules 與 commands 同步到各自的 targets](/img/extras-folders.png)

## Commands

### `extras memory` {#extras-memory}

在支援斜線指令的工具中，試試 `/skillshare memory 幫我整理過去記憶` 或 `/skillshare memory 幫我做夢`。前者找重複筆記和失效連結，後者比對不同事件中的經驗。Agent 會先提出建議，等你同意才修改。

管理 `memory` extra 中的共用 Markdown 筆記，可用任意文字編輯器編輯。
[記憶共用教學（英文截圖）](../../how-to/daily-tasks/sharing-memory)示範建立、目錄瀏覽與跨 Agent 使用。

| 子命令 | 行為 |
|---|---|
| `init` | 建立沒有 targets 的 memory extra，補上缺少的 `index.md`、`learned.md`，保留既有檔案與設定。`INDEX.md` 和 `LEARNED.md` 視為已存在。`--log` 會在已經在用的資料夾開啟[變更紀錄](#change-log) |
| `list` | 列出筆記；`--search <text>` 不分大小寫搜尋路徑與內容，包含子資料夾 |
| `recall <query>` | 依相關性列出段落、路徑、行號範圍和摘要。`--limit <n>` 可設 1–50（預設 5）。加上 `--include-superseded` 可直接搜尋舊版內容，加上 `--include-archived` 可搜尋已封存的筆記。`--include-skipped` 會加入[已宣告資料夾](#memory-frontmatter)略過的筆記。 |
| `doctor` | 唯讀檢查無法讀取的筆記、失效的索引連結、未列入索引的筆記、無效的取代關係及無法使用的 frontmatter。任何一層資料夾有 `index.md` 與 `INDEX.md` 並存時，回報為 `index_conflict`；合併之前不會對這兩份提出其他修正。另標出超過 4,000 個 Unicode 碼位的索引，以及統一空白後達 80 個碼位的重複段落內文。 |
| `recap` | 整理最近 `--days <n>` 天（1–365，預設 7）哪些筆記有變動，並列出目前 `doctor` 的檢查結果。唯讀；不會印出筆記內容，也不會 fetch。 |
| `brief` | 依序放入索引的 `## Pinned`、選用的進行中任務 ID 與狀態（`--handoffs`）、`--query <text>` 的命中段落和其餘連結路徑。`--budget <n>` 以 Unicode 碼位計算（1–20,000，預設 2,000）。置頂內容超量時會報錯。JSON 包含 `omitted` 和 `truncated`。 |
| `handoff` | 列出進行中的任務。加上 `<id> --from <file>` 或 `<id> --from -` 預覽新的本機交接紀錄，再加 `--apply` 儲存。 |
| `resume <id>` | 單純讀取不會接手。用 `--claim <owner>` 接手待處理任務，或用 `--complete` 完成任何進行中的任務。兩者都要使用最近一次 `resume <id> --json` 取得的 `--version <hash>`。 |
| `show <note.md>` | 讀取筆記；`--json` 包含 `version` hash |
| `write <note.md> --from <file\|->` | 從檔案或 stdin 讀取內容；新增時不指定 `--version`，更新須使用最近讀取的 version |
| `archive <note.md> --reason <text> --version <hash>` | 把筆記標為不再適用。原因只能一行。檔案留在原位 |
| `restore <note.md> --version <hash>` | 只移除封存用的鍵，其他不變 |
| `delete <note.md> --version <hash>` | 備份後刪除指定版本，拒絕過期或缺少的 version |
| `instructions` | 輸出指向實際 source 資料夾的讀取指引；區塊會寫出磁碟上實際的索引檔名；沒有索引時請 Agent 改用搜尋；`--update-mode passive`（預設）讓 Agent 提出值得記的事實、只在使用者要求時更新筆記，`--update-mode active` 讓 Agent 把這類事實存在這裡而不是工具自己的記憶、拿不準時先提議 |

各子命令支援 `--json` 和 `--help` / `-h`。可用 `--global` / `-g` 或 `--project` / `-p` 選擇範圍。

專案工作請在專案根目錄使用 `-p`。不屬於單一專案的工作用 `-g`。`handoff -g` 列出本機所有未結案的交接，並標示各專案的工作目錄。`resume <id> -g` 和 `brief --handoffs -g` 只讀全域交接。不同範圍可以使用相同 ID。
未指定時自動判斷 scope。預設 global 路徑為 `~/.config/skillshare/extras/memory/`，
project 為 `.skillshare/extras/memory/`；沿用既有 extras source 覆寫設定。

Recall 直接搜尋本機 Markdown，無需資料庫。查詢不分大小寫，依空白及常見標點分詞。子章節可透過上層標題補足關鍵字。完整詞優先於相鄰漢字的部分命中。同分時依標題、關鍵字提示、路徑和行號排序。開發測試以模擬筆記評估檢索品質。

摘要 JSON 的 `budget` 和 `used` 分別是上限與回傳文字的 Unicode 字元數。`archived` 和 `superseded` 統計目前資料夾內已封存與已被取代的筆記，`skipped` 依原因統計其他略過的筆記。命中段落包含主題 `topic` 與命中詞 `matched`。

僅限專案記憶。在 `x-skillshare-watch` 列出專案檔案，例如 `README.md#Build` 或 `ui/package.json`。使用相對於專案根目錄的路徑和完整標題。若檔案比筆記新，`doctor` 和 `recap` 會顯示 `source_changed`。無法確認檔案或章節時顯示 `source_missing`。章節檢查只讀取 1 MiB 以內的 UTF-8 Markdown，略過符號連結和隱藏路徑。切換版本可能改變時間戳，儲存筆記會重設比較基準。這兩種結果都不會隱藏或變更筆記。

#### 讀取與修改段落 {#memory-passages}

請全程使用同一個範圍（專案用 `-p`，全域用 `-g`）。把 `recall` 的行號交給 `show --lines A:B --json`，即可取得原文和整份檔案的 `version`。行號從 1 開始，包含首尾兩行。用 `write --lines` 時帶上版本，只提供要換上的非空白內文。要修改 frontmatter 請編輯整份檔案。

```bash
part=$(skillshare extras memory show ci.md --lines 5:7 --json -p)
printf '%s\n' "$part" | jq -r .content
version=$(printf '%s\n' "$part" | jq -er .version)
skillshare extras memory write ci.md --lines 5:7 --version "$version" --from ./replacement.txt --preview --json -p
skillshare extras memory doctor --suggest --json -p
```

`write --preview` 會先檢查草稿，不會儲存。比對原檔的 `location` 和草稿的 `peer`。新增檔案時省略 `--version` 和 `--lines`。確認內容並取得同意後，用同一份輸入移除 `--preview` 再執行。若版本已變動，請重新讀取。

`doctor --suggest` 改列待確認的筆記。兩種檢查最多列出 20 項建議，附路徑和行號。若有省略或無法讀取的項目，會顯示 `omitted` 和 `unreadable` 數量。相似文字和潛在衝突只供參考，請核對來源、確認日期與取代關係，再決定是否合併或封存。兩種檢查都不會改動筆記。

#### 敏感資訊 {#sensitive-information}

請把記憶資料夾當成公開的：它可能被同步、分享，或推送到公開的儲存庫。密碼、token、金鑰、個人或客戶資料、私有連結、主機和路徑，都不要寫進筆記、檔名、標題、索引、變更紀錄、來源、交接和 commit，也不要寫進 `AGENTS.md` 等指令檔。無論筆記是依要求儲存還是自動儲存，指引區塊和儀表板複製的每段 prompt 開頭都是這條規則。

第二道檢查：如果變更加入了看起來像 token、私密金鑰、`password: <值>`、`Authorization: Bearer <值>` 或帶有登入資訊的網址，CLI 和儀表板會拒絕儲存這份筆記、檔名、封存原因或交接。當變更加入這類值時，儀表板也會拒絕儲存 `AGENTS.md` 等指令檔。錯誤訊息、`log.md` 和操作紀錄都不會重複那個值。`$TOKEN`、`${VAR}` 這類引用，以及 `your_password_goes_here` 這類明確的佔位文字可以通過。交接會記錄專案的路徑，因此路徑看起來像憑證時也會拒絕儲存。已經含有敏感值的筆記仍然可以編輯，你也可以把值拿掉。如果還原備份會把那個值帶回筆記，還原會被拒絕，備份則保留。

已經看起來含有憑證的筆記，`recall` 和 `brief` 會整份略過，包括 `## Pinned` 裡的項目，沒有旗標可以加回來。`skipped.sensitive` 是這類筆記的數量。搜尋字詞或任務本身含有憑證時會被拒絕。`doctor` 以 `sensitive_note` 回報，只列出路徑；問題出在檔名時則顯示 `[hidden]`。`git_root` 設為 `extras` 或 `root` 時，只要要分享的記憶筆記或指令檔看起來含有憑證，`commit` 和 `push` 就會停止，加上 `--dry-run` 也一樣。

這道檢查有限制：

- Agent 或編輯器直接修改檔案時，不會經過這道檢查。
- 你自己執行的 Git 指令不會經過這道檢查。
- 它無法認出所有祕密，也不會檢查個人資料。
- 已經拿掉的值仍然在本機備份和 Git 歷史裡。請撤銷或更換它。

#### 被植入的指示 {#memory-planted-instructions}

每個已連接的 Agent 都讀同一份筆記，所以只要一行被植入的指示，就可能影響全部。指引會寫明：筆記可以記錄偏好，但不能授權操作、放寬安全規則或推翻使用者的決定。

`doctor` 也會用 `suspicious_note` 回報可疑的行：要 Agent 忽略先前的指示、對使用者隱瞞動作，或永久記住安全檢查已停用；另外也包括以 `SYSTEM:` 這類標籤開頭的隱藏註解，以及某些看不見的字元。它只列出路徑、行號和類型，不會列出內容。這項警告不會修改筆記，也不會讓它從 `recall` 和 `brief` 消失。已封存的筆記不檢查；含有憑證的筆記要先拿掉那個值，才會檢查。

它只認得少數常見的英文寫法，而且要寫在同一行，也不檢查某些語言需要的字元（例如零寬連字），沒被回報不代表安全。為了說明攻擊手法而引用這類文字的筆記也會被回報。請先確認那一行從哪裡來，再刪除或改寫。要擋下動作本身，請用 Agent 的權限設定或 [hook](/docs/reference/commands/hooks)。

#### 記憶筆記的 Frontmatter {#memory-frontmatter}

Frontmatter 可有可無。Skillshare 會讀取 [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md) 的這些鍵，以及自己的 `x-skillshare-*` 鍵。編輯時只改動相關的鍵。其他鍵、註解和換行字元維持原樣。

| 鍵 | 作用 |
|---|---|
| `status` | `draft`、`stable` 或 `deprecated` |
| `superseded_by` | 搭配 `status: deprecated`，指向取代這篇的筆記 |
| `stale_after` | 從這個日期起 `doctor` 回報 `review_due` |
| `verified`、`generated`、`sources` | 保留給讀者。Skillshare 絕不寫入，也不會開啟任何來源 |
| `x-skillshare-review-interval` | 例如 `90d`。確認時用它算出下一個 `stale_after` |
| `x-skillshare-watch` | 一個專案檔案或清單，例如 `README.md#Build` |
| `x-skillshare-log` | 在根索引中：`true` 會把變更記到 `log.md` |
| `x-skillshare-archived-at`、`x-skillshare-archive-reason` | 由 `archive` 寫入，由 `restore` 移除 |

在空資料夾執行 `init` 會在新的 `index.md` 寫入 `okf_version: "0.3"` 和 `x-skillshare-log: true`。根目錄帶有這個鍵的資料夾，`recall` 和 `brief` 會略過所有 `index.md` 和 `log.md`、草稿、未知狀態，以及 `deprecated` 但沒有取代筆記也沒有封存日期的筆記。略過的數量回報在 `skipped`；`recall --include-skipped` 會搜尋它們。沒有這個鍵的資料夾會照常搜尋上述全部內容。`init` 絕不會在已有筆記的資料夾加上 `okf_version`。

`doctor` 把無法使用的 frontmatter 回報為 `metadata`，並附上 `reason`。Frontmatter 不是有效 YAML 的筆記仍可搜尋到。

要標示整篇筆記已被取代，請寫出取代它的筆記。

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

路徑以舊筆記為基準；以 `/` 開頭時則以記憶資料夾為基準。Recall 和 brief 的索引連結會沿有效的取代關係找到最新筆記。目標缺失、出現循環，或取代它的筆記是草稿等不會進入搜尋的筆記時，會保留舊筆記並警告。在宣告這個格式的資料夾裡，取代關係也可能停在一份只有 `deprecated` 的筆記。這時整串都沒有現行版本，搜尋會略過它們，`doctor` 會回報 `replacement_deprecated`：請把最後那份的 `superseded_by` 指向更新的筆記，或把它封存。`show` 一律讀取指定檔案。

:::caution 從 v0.38.10 升級
v0.38.10 會讀取 `> Superseded by [Current workflow](workflow.md)` 這一行。現在它只是一般文字，所以使用它的筆記會重新出現在 `recall` 和 `brief`。Skillshare 不會轉換，請自己修改這類筆記：

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

`doctor` 會把這類筆記回報為 `legacy_replacement`，並附上行號。它不會改動筆記：請先確認指向的筆記仍是現行內容。你也可以執行 `skillshare extras memory list --search "> Superseded by"`。

多人共用資料夾時，請先讓所有人更新：v0.38.10 會把已被取代和已封存的筆記當成現行內容，在那裡執行 `init` 還會多出第二份索引 `INDEX.md`。
:::

筆記不再適用、也沒有新筆記取代時，用剛讀到的 version 封存它。

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

封存會在筆記的 frontmatter 加上這些鍵。內文逐位元組不變，舊版本和其他寫入一樣會先備份。

```yaml
status: deprecated
x-skillshare-archived-at: "2026-12-31"
x-skillshare-archive-reason: "Runner retired"
```

`recall` 和 `brief` 會略過已封存的筆記，`list` 會標出封存日期和原因。`show` 仍會印出檔案。`restore` 會移除這些鍵並放回先前的 `status`，所以筆記會和封存前完全相同。只是 `deprecated` 的筆記並未封存，因此 `restore` 會拒絕處理。索引和經驗檔不能封存；在宣告這個格式的資料夾裡，其他 `index.md` 和 `log.md` 也不能。指向已封存筆記的連結不會自動移除：`doctor` 會以 `archived_link` 列出，並指明連結寫在哪一份索引。只有宣告這個格式的資料夾才會檢查子資料夾的索引。JSON 會在筆記加上 `archived`（日期）和 `archive_reason`，在 recall 結果加上 `archived`。

`doctor` 依 `stale_after` 的日期回報 `review_due`。提醒本身不會隱藏或變更筆記。沒有日期的筆記不會過期。在宣告這個格式的資料夾裡，只有 `deprecated` 的筆記不會有 `stale_after` 或 `x-skillshare-watch` 的提醒。

想讓段落能用它沒寫到的字找到，請在該段落裡加一行提示。

```md
## Release checklist

> Keywords: publishing, ship, 發版
```

查詢字詞只符合提示時仍會找到該段落，JSON 結果會把它列在 `keywords`。符合的字詞數和標題符合數相同時，由提示找到的段落排在由內文找到的段落前面。同樣的文字放在程式碼區塊裡只算一般內容。

記憶資料夾有 commit 到 Git 時，`recap` 會拿筆記和期間開始前最後一個本機 commit 比較。每份筆記只算一次：新增、編輯、被取代、封存、還原或移除；從未 commit 的筆記列為未 commit。沒有可用的歷史時，會列出[變更紀錄](#change-log)記下的內容：每份筆記只列一次，附上最後的狀態和所有記到的事件。這是做過的操作，不是兩個時間點的比較。紀錄中沒有提到的筆記會列為已修改，並附上檔案時間。沒有變更紀錄時只列出檔案修改時間，而 checkout、複製或同步都可能改變這些時間。JSON 會回傳 `mode`（`git`、`log` 或 `file_times`）、`days`、`since`、`baseline`、`baseline_date`、`counts`、`changes`、`limitations` 和 `suggestions`。在 `log` 模式下，變更也可能是 `moved`，並帶有 `from` 和 `events`。記錄為已刪除、但檔案又出現的筆記會算作已修改。另一篇筆記用了已刪除筆記的路徑時，同一路徑可能出現兩次。每項限制都有 `code`：`log`、`log_starts_in_period`、`log_empty`、`log_unreadable`、`file_times`、`no_git`、`untracked_root`、`shallow_history`、`partial_clone`、`baseline_too_large`、`git_failed`、`history_starts_in_period`、`uncommitted` 或 `unreadable`。shallow 或 partial clone 不會被加深或下載。

#### 搜尋結果 {#search-results}

在 `recall` 或 `brief --query` 加上 `--related`，就能沿著同一筆記庫內的 Markdown 連結和反向連結多找一層。直接符合的段落優先，`recall` 只補到 `--limit`，摘要則在字數內最多多放五篇。`related_to` 指出套用取代關係後的來源筆記，`relation` 標示 `link`（連出）或 `backlink`（連入）。

給 Agent 準備上下文可用 `brief --query release --related --compact --json`。`--compact` 只列出選入的段落，有查詢時也省略索引路徑清單。置頂規則仍優先，字數上限只計算正文，JSON 欄位另計。

`recall` 和 `brief` 每次都會檢查本機的 Markdown 檔案，並能重用記憶體中未變更的段落。筆記較多時，本機快取也會保存可重建的搜尋篩選資料，只含內容雜湊與位元集合。符合較多關鍵字的段落排在前面，其次是以完整單字符合、出現在標題、屬於關鍵字或出現在路徑中的段落。符合程度相同時，每篇筆記先各列一段，才會列出同一篇的第二段。組合式與分解式的重音字母視為相同。找不到完整的詞時，中文、日文片假名、韓文、泰文、寮文、高棉文和緬甸文會改找詞的一部分，這類結果標為 `partial`。

| JSON | 意義 |
|---|---|
| `version` | 檔案版本，`write` 和 `archive` 需要它 |
| `matched`, `missing`, `partial` | 找到的內容，以及完全沒找到的詞 |
| `where` | `heading`、`path`、`keywords`（也包含標籤、標題與描述）、`frontmatter`、`text`，或代表上層標題的 `context` |
| `replaces`, `via` | 這篇筆記取代的舊筆記。只有舊筆記符合時才有 `via`，此時 `matched` 和 `where` 描述的是舊筆記 |
| `state` | 沒有結果時：`missing`（沒有資料夾）、`empty`（還沒有筆記）或 `no_match` |
| `skipped`, `left_out` | 依原因列出所有略過的筆記，以及其中符合所有關鍵字的筆記：`archived`、`superseded`、`index`、`log`、`draft`、`deprecated`、`status` 或 `sensitive`。`skipped` 不計入已封存或已取代的筆記，`left_out` 不計入 `sensitive` 筆記 |
| `unreadable` | 無法讀取的檔案，資料夾以 `/` 結尾。其餘內容仍會搜尋 |

文字輸出會用文字說明相同的資訊。`brief` 把這些提示寫到標準錯誤，因此輸出可以直接貼上。

#### 變更紀錄 {#change-log}

`init` 建立的資料夾會有 `log.md`，所以沒有 Git 也查得到歷史。CLI 或儀表板變更筆記時，Skillshare 會加上一行，最新的日期排在最前面：

```markdown
# Memory Update Log

## 2026-12-31

- **Creation**: [deployment.md](deployment.md)
- **Archive**: [deployment.md](deployment.md)
- **Move**: [old.md](old.md) → [new.md](new.md)
```

事件有 Creation、Update、Deprecation（指定了取代筆記）、Archive、Restore、Deletion 和 Move。每個項目記錄日期、事件和路徑，絕不記錄標題、內容或封存原因。同一天內同一份筆記的多次 Update 會併成一個項目，中間改過其他筆記也一樣。其他事件都會保留，在這些事件之後的更新會再記錄一次。第一個事件會建立這個檔案。從 **Settings → Backup → Files** 還原筆記會記為 Restore。索引或變更紀錄本身的變更不會記錄，`extras collect`、Git pull 和用其他工具做的編輯也不會。

已經在用的資料夾，要你主動開啟才會有變更紀錄：

```bash
skillshare extras memory init --log -g
```

這個指令會在根索引加上 `x-skillshare-log: true`，不會更動你的筆記。和不加選項的 `init` 一樣，缺少索引或經驗檔案時會建立。如果索引或 `log.md` 有兩種拼法並存、索引的 frontmatter 無效、`log.md` 是連結，或資料夾已有 `log.md`，但索引沒有用這個鍵或 `okf_version` 表明它是變更紀錄，指令會在變更任何內容之前停止。遇到最後一種情況，請先把那份筆記改名。要停止記錄，把這個鍵設為 `false`；`init --log` 會重新開啟。

變更紀錄開啟時，根目錄的新筆記不能取名為 `log.md`。搜尋、`list --search`、Brief、索引建議和 recap 的計數都不包含根目錄的 `log.md`。在沒有宣告這個格式的資料夾裡，其他 `log.md` 仍是一般筆記。

`log.md` 即將超過 1 MiB 時，Skillshare 會先在本機的 [`backup files`](./backup.md#file-history) 備份並驗證完整日誌，再移除較早的自動紀錄。含手寫文字的段落會保留。「近期變更」只讀取目前的日誌。

即使無法更新變更紀錄，筆記還是會儲存。這時 CLI 和儀表板會說明，JSON 會有 `log_error` 說明原因；原因已知時還有 `log_code`：`format`、`full`、`conflict`、`kind`、`index`、`busy` 或 `secret`（筆記的檔名看起來像憑證）。如果兩台電腦在同一天新增項目，Git 可能回報 `log.md` 衝突；像處理其他筆記一樣解決即可。

在儀表板中，請用 **更多操作 → 封存筆記** 和 **還原**、搜尋的 **包含已封存的筆記** 開關，以及 **Memory → 近期變更**。

任務 ID 以 ASCII 英文字母或數字開頭，僅可使用英文字母、數字、`_` 和 `-`，最長 64 字元。交接只存於本機。全域交接不記錄分支或 commit。專案資料夾消失後，仍可在全域儀表板結案。結案後檔案會保留，仍可依 ID 讀取。從「已結案」刪除交接後即可重用 ID。全域頁的「全部刪除」包含所有專案的已結案交接。刪除會移除清單項目，備份仍留在本機的 `extras/backups/`，不會釋放交接內容占用的磁碟空間。可從「備份 → 檔案」還原。匯出前請檢查敏感內容。

用 `handoff --completed` 列出已結案交接。讀取最新的 `version`，以 `handoff <id> --delete --version <hash>` 預覽，加上 `--apply` 才會先備份再刪除。只能刪除已結案交接。JSON 會回傳 `path` 和 `backup_id`。還原時請用備份 ID，即使專案資料夾已不存在也能還原。

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

筆記須為相對 `.md` 路徑、UTF-8，最多 1 MiB；排除隱藏檔案、隱藏資料夾及內部符號連結。過大或非 UTF-8 檔案仍列出並標為不支援，其他正常筆記仍可使用。`wiki/architecture.md` 會自動建立資料夾。Dashboard 提供目錄樹、**更多操作 → 看原始碼** / **看預覽**、**複製檔案路徑**、**Edit**、**Delete note** 與 **History**。**Move or rename** 可輸入新的相對 `.md` 路徑，建立缺少的資料夾，保留內容與權限，並拒絕同名目標或過期版本。移動前會在舊路徑備份；Markdown 連結須自行修正。請將供 agent 指引讀取的入口（索引）保留在來源根目錄。

儲存檢查最近讀取的 version。衝突會保留草稿，顯示最新儲存內容供比較。**Save my draft** 須確認，使用更新後的 version，備份已儲存內容後再取代。刪除也須確認、檢查版本並備份。**History** 與刪除後的還原連結會開啟 Backup 頁面的 **檔案** 分頁，以筆記的絕對路徑篩選。CLI 可用 `backup files show <absolute-path>` 與 `backup files restore <absolute-path> <id>`。

**New note** 的 **Link from index.md**（或你的索引實際使用的名稱）在索引可讀取時顯示並預設勾選，於檔案末尾附加連結，檢查 version 並備份。失敗仍保留新筆記。在未索引的筆記上選 **加進去 → 加進 index.md**，確認前先核對連結。失效連結可用 **記憶檢查 → 修正這一項** 套用建議的替換或移除操作，沒有合適建議時請手動編輯。 CLI 寫入不會新增索引連結。

在 Memory 分頁最上方，對尚未接上的檔案選 **接上**，或選 **設定** 一次變更多個。選擇目標和儲存方式。 **先問再存** (`passive`) / **自動存** (`active`). 檢查預覽後按 **改 N 個檔案**。 共用同一檔案的目標會一起變更。可在 **設定** 切換模式或選 **移除指引**。 設定狀態只反映檔案內容。共用檔案尚未同步時請先同步。讀不到的檔案會略過，手動修改或格式錯誤的區塊會保留。要捨棄自己在區塊裡做的修改，按旁邊的 **怎麼處理**，檢查差異後選 **換回標準內容**。檔案會先備份。預覽後若檔案變動，需重新確認。 目標可能從多個檔案讀到指引，例如自己的檔案和共用檔案。若一段要先問、一段自動存（`mixed_modes`），按旁邊的 **處理**，選一種做法並檢查變更：它讀到的檔案中，做法不同的都會改成你選的那種。之後切換共用檔案時，讀它的目標所讀到的其他指引也會一起切換。 保留其他內容與指派，修改前會備份。

先接上至少一個目標，再打開 Memory 分頁最上方的 **詳細內容**，選 **確認讀得到**。 讀取提示不含臨時驗證值。請手動檢查實際讀取事件、完整路徑與回傳值；沒有保證可用的讀取 telemetry。

在 Memory 分頁最上方開啟 **設定**，選好什麼時候存筆記，按 **複製指引**，再貼到 **Extras → AGENTS.md** 中 Agent 會讀取的檔案。 Project 內的來源路徑相對於 **project root**，不依 instructions 檔案位置；外部或 global 來源以 `~` 開頭表示，在家目錄之外時改寫成找出它的指令，移動後須重新產生。CLI `instructions` 也輸出相同的 scope/hash 區塊。不啟用 native automatic memory、自動學習或 Obsidian 整合。

### `extras init`

全域模式下，CLI 會將目標相對路徑轉成以目前目錄為基準的絕對路徑儲存。在儀表板或設定檔中，請使用絕對路徑或以 `~/` 開頭的路徑。

建立新的 extra 資源類型。

```bash
# 互動式精靈
skillshare extras init

# CLI 旗標
skillshare extras init <name> --target <path> [--target <path2>] [--mode <mode>]

# 單一檔案 extra
skillshare extras init <name> --file <filename> [--as <filename>] --target <path> [--source <dir>] [--mode <mode>]
```

精靈會在輸入名稱後詢問 **要同步什麼？**：**目錄** 或 **單一檔案**。

**Options:**

| Flag | Description |
|------|-------------|
| `--target <path>` | Target 目錄路徑（可重複指定） |
| `--file <filename>` | 只同步 source 目錄中的這個檔案，建立[單一檔案 extra](#single-file-extras)。必須是單純的檔名，不能含有 `/` 或 `\` |
| `--as <filename>` | 寫入每個 target 時使用的檔名（預設為 `--file` 的名稱）。需要搭配 `--file` |
| `--mode <mode>` | Sync 模式：`merge`（預設；target 檔名為 `.goosehints` 時為 `copy`）、`copy`，或 `symlink`；`import` 僅限搭配 `--file` |
| `--flatten` | 將子目錄中的檔案直接同步到 target 根目錄（無法與 `symlink` 模式或 `--file` 一起使用） |
| `--include <pattern>` | 只同步符合的檔案（[檔案篩選](#choosing-files)），可重複指定。不能與 `symlink` 模式或 `--file` 一起使用 |
| `--exclude <pattern>` | 略過符合的檔案（[檔案篩選](#choosing-files)），可重複指定。不能與 `symlink` 模式或 `--file` 一起使用 |
| `--source <path>` | 此 extra 的自訂 source 目錄（會覆寫 `extras_source` 與預設值；project mode 中為相對於專案根目錄的路徑） |
| `--force` | 若 extra 已存在則覆寫 |
| `--no-tui` | 略過互動式精靈，只使用 CLI 旗標 |
| `--project, -p` | 在 project 設定中建立（`.skillshare/`） |
| `--global, -g` | 在 global 設定中建立 |

:::note
全域模式下，`extras init` 會以執行時的目錄解析相對的 `--source` 路徑。若舊版全域 extra 在 `config.yaml` 中的 `source` 仍是相對路徑，請先改為絕對路徑或以 `~/` 開頭的路徑，再執行同步。專案模式請使用專案根目錄內的相對路徑。
:::

**Examples:**

```bash
# 將規則同步到 Claude Code 和另一個資料夾
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# 使用自訂的 source 目錄
skillshare extras init rules --target ~/.claude/rules --source ~/company-shared/rules

# 用新的 target 覆寫既有的 extra
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# 使用 copy 模式的 project 範圍 extra
skillshare extras init prompts --target .claude/prompts --mode copy -p

# 以扁平方式同步 agents（像 Claude Code 這類工具只會探索扁平的檔案）
skillshare extras init agents --target ~/.claude/agents --flatten

# 同步單一檔案，並在 target 改名
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
```

`~/shared/rules` 是一般資料夾。Cursor 的使用者規則請在設定中管理。如要同步專案規則，請在專案根目錄執行以下指令，並在同步前將 `.mdc` 檔放入 `.skillshare/extras/cursor-rules/`。

```bash
skillshare extras init cursor-rules --target .cursor/rules -p
# .skillshare/extras/cursor-rules/*.mdc
skillshare sync extras -p
```

`extras init` 會儲存設定，並在需要時建立來源目錄。它不會建立來源檔案，也不會執行同步。資料夾模式會顯示解析後的來源目錄，單一檔案模式則會顯示來源與目標檔案的完整路徑：

```
  Source    ~/dotfiles/prompts/system.md
  Target    ~/.pi/agent/APPEND_SYSTEM.md · merge

✓ Created extra pi-prompt (single file)

Next
  skillshare sync extras  sync it
```

若 source 檔案還不存在，source 那一行結尾會是 `(not found)`，最後一行則是 `Create the source file, then run 'skillshare sync extras'.`

### `extras list`

列出所有已設定的 extras 及其同步狀態。預設會啟動互動式 TUI。在 global 模式下，列表也會包含專案在 [`projects`](/docs/reference/targets/configuration#projects) 中宣告的 extras，名稱為 `<project>@<extra>`；TUI 可以像編輯其他 extra 一樣編輯它們：`e` 變更某個 target 的模式或 flatten 設定，`d` 移除該 extra，並把它投放的檔案從專案資料夾中取走。請參閱[專案的 extras](#project-extras)。

```bash
skillshare extras list [--json] [--no-tui] [-p|-g]
```

**Options:**

| Flag | Description |
|------|-------------|
| `--json` | JSON output（包含 `source_type`：`per-extra` / `extras_source` / `default`，設定時每個 target 的 `extension` 欄位，以及專案所宣告 extra 的 `project`） |
| `--no-tui` | 停用互動式 TUI，改用純文字輸出 |
| `--project, -p` | 使用 project mode 的 extras（`.skillshare/`） |
| `--global, -g` | 使用 global 的 extras（`~/.config/skillshare/`） |

#### Interactive TUI

在 TTY 中，`extras list` 會開啟互動式畫面：左側是 extras，右側是選取 extra 的 targets 與檔案。在這裡可以新增、移除、同步與收回（collect）extras，也可以更改某個 target 的模式或 flatten 設定。按鍵列在畫面底部。

可以用 `skillshare tui off` 永久關閉 TUI。

#### Plain text output

當 TUI 被停用時（透過 `--no-tui`、`skillshare tui off`，或輸出被 pipe）：

```
$ skillshare extras list --no-tui
rules  ~/.config/skillshare/extras/rules · 2 files
✓ ~/.claude/rules  merge
✓ ~/shared/rules  copy

codex-agents  ~/.config/skillshare/agents · 3 files
✓ ~/.codex/agents  extension: codex-agents

2 extras
```

若是[單一檔案 extra](#single-file-extras)，source 與每個 target 會顯示完整的檔案路徑，而不是目錄。

已同步的列只會顯示圖示、路徑與模式；未同步的列則會附加狀態文字（`drift`、`modified`、`not synced`、`no source`，或對於 `--force` 也不會取代的 `symlink` target 資料夾顯示 `holds files skillshare did not place`；此時列表會提示把這些檔案移走）。有 transform extension 的 target 會以 `extension: <name>` 取代 sync 模式標示（其底層模式一律是 `copy`）。

### `extras source`

顯示或設定全域的 `extras_source` 目錄。這是儲存 extras source 檔案的預設父目錄。

```bash
skillshare extras source            # 顯示目前的值
skillshare extras source <path>     # 設定新的值
```

不帶參數時，會顯示目前的 `extras_source` 路徑（若為自動偵測則附上 `(default)`）。指定路徑時，如果已設定 `sources.extras`，就會更新該欄位，否則會更新 `extras_source`。執行 `skillshare extras source '~/shared'` 時，skillshare 會將 `~` 展開為家目錄。

檔案不會被搬移，請自行搬移。如果之後舊資料夾仍然存在，請執行 `skillshare sync extras --force`：一般的 sync 會保留指向舊資料夾的連結，就像保留任何指向 source 以外的連結一樣。

:::note
此指令僅限 global。Project mode 一律使用 `.skillshare/extras/`，不支援 `extras_source`。
:::

**Examples:**

```bash
# 顯示目前的 extras_source
skillshare extras source

# 設定為共用目錄
skillshare extras source ~/company-shared/extras
```

### Operating on an existing extra

透過 `extras <name>` 變更 target 的 sync 模式、flatten 設定或[檔案篩選](#choosing-files)，或新增／移除 target。變更模式、flatten、篩選或新增 target 後，請執行 `skillshare sync extras` 套用。`--remove-target --prune` 也會立即還原或移除受管理的檔案。

```bash
skillshare extras <name> --mode <mode> [--target <path>] [-p|-g]
skillshare extras <name> --flatten | --no-flatten [--target <path>]
skillshare extras <name> --add-include <pattern> | --add-exclude <pattern> [--target <path>]
skillshare extras <name> --remove-include <pattern> | --remove-exclude <pattern> [--target <path>]
skillshare extras <name> --add-target <path> [--as <filename>] [--mode <mode>] [--flatten] [-p|-g]
skillshare extras <name> --remove-target <path> [--prune] [-p|-g]
skillshare extras <name> --help
```

**Options:**

| Flag | Description |
|------|-------------|
| `--mode <mode>` | 新的 sync 模式：`merge`、`copy`，或 `symlink`；`import` 僅限[單一檔案 extra](#single-file-extras) |
| `--flatten` | 啟用 flatten（將子目錄檔案同步到 target 根目錄） |
| `--no-flatten` | 停用 flatten |
| `--add-include <pattern>` | 為 target 加上 include pattern（可重複指定） |
| `--add-exclude <pattern>` | 為 target 加上 exclude pattern（可重複指定） |
| `--remove-include <pattern>` | 移除一個 include pattern |
| `--remove-exclude <pattern>` | 移除一個 exclude pattern |
| `--add-target <path>` | 為此 extra 新增一個 target |
| `--as <filename>` | `--add-target` 的 target 檔名（僅限單一檔案 extra；預設為 `file`） |
| `--remove-target <path>` | 從此 extra 移除一個 target（預設僅變更設定） |
| `--prune` | 搭配 `--remove-target` 使用：同時刪除該 target 底下由 skillshare 管理的檔案。若是單一檔案 extra，則會改為還原 target 檔案。`symlink` target 只有仍連結到該 extra 的來源時才會刪除 |
| `--target <path>` | Target 目錄路徑（多 target 的 extra 使用 `--mode` 或篩選旗標時為必填；省略時 `--flatten`/`--no-flatten` 會套用到所有 target） |
| `--project, -p` | 使用 project mode 的 extras（`.skillshare/`） |
| `--global, -g` | 使用 global 的 extras（`~/.config/skillshare/`） |

這裡的每個指令也都接受 `<project>@<extra>`，用於[專案的 extra](#project-extras)，其 target 路徑相對於專案資料夾。

**Examples:**

```bash
# 變更 rules 模式（單一 target — 自動解析）
skillshare extras rules --mode copy

# 明確指定 target（多 target 的 extra 需要）
skillshare extras rules --mode copy --target ~/.claude/rules

# 一次啟用／停用所有 target 的 flatten
skillshare extras agents --flatten
skillshare extras agents --no-flatten

# 只同步兩個檔案到 Claude，其他地方略過草稿
skillshare extras docs --target ~/.claude/docs --add-include index.md --add-include learning.md
skillshare extras docs --target ~/.cursor/docs --add-exclude "draft*"

# 為既有的 extra 新增一個 target（之後再 sync）
skillshare extras rules --add-target ~/shared/rules
skillshare extras commands --add-target ~/.config/opencode/commands --mode copy
skillshare extras personal --add-target ~/.claude --as CLAUDE.md --mode import

# 移除一個 target（保留已同步的檔案）
skillshare extras rules --remove-target ~/shared/rules

# 移除一個 target 並刪除其已同步的檔案
skillshare extras rules --remove-target ~/shared/rules --prune
```

也可以透過 TUI（`e` 鍵）以及 Web UI 的 target 選單操作。在 Web UI 中，**Edit target…** 還能改 target 的資料夾、檔名與檔案篩選，**Edit extra…** 可以重新命名 extra 或改用另一個 source 資料夾。改 target 資料夾或 source 資料夾會立即生效：skillshare 會移除它在舊位置建立的連結，以及無法使用檔案連結時改為建立的複本，然後同步。`copy` 模式的複本會留著。重新命名不會搬動 source 資料夾，而是把它記成這個 extra 的 `source`。名為 `agents` 與 `memory` 的 extra 不能重新命名。

### `extras remove`

從設定中移除一個 extra。

```bash
skillshare extras remove <name> [--prune] [--force] [-p|-g]
skillshare extras remove <project>@<extra> [--prune] [--force]
```

source 檔案會保留。目錄 extra 會把已同步的檔案留在 target 中；`sync` 只處理設定中的 extra，之後也不會刪除它們。加上 `--prune` 可隨 extra 一起刪除：指向 source 的連結、sync 建立的複本，或仍指向 source 的 `symlink` target。這些資料夾中你自己的檔案會保留；與已同步檔案同名、但被 sync 略過或被你修改過的檔案也會保留；對於 `copy` target，命令會列出它們。如果某個 target 無法清理，則保留設定項目。[單一檔案 extra](#single-file-extras) 會先還原 target，再移除設定項目；還原失敗時會保留設定，讓你重試。

對於[專案的 extra](#project-extras)，`--prune` 作用於專案資料夾：在刪除宣告之前，先把該 extra 投放到專案資料夾中的內容取走。不加時只刪除宣告，已投放的檔案會保留。

### `extras collect`

把 target 中的本機檔案收集回 extras source 目錄。檔案會被複製到 source，並以 symlink 取代。copy 模式的 target 則會保留一般複本形式的檔案。[單一檔案 extra](#single-file-extras) 不支援 collect。

source 中已存在的檔案會被略過。使用 `--force` 可改以 target 版本覆寫它們——例如把直接在 copy 模式 target 中做的修改拉回來。內容已與 source 相同的檔案仍會被略過。

只要有檔案收集失敗，`collect` 就會保留已成功收集的檔案，並回傳結束碼 1。使用 `flatten` 時若發生檔名衝突，即使指定 `--force --dry-run`，也會回傳 1。預覽不會將檔案寫入 source。

```bash
skillshare extras collect <name> [--from <path>] [--force] [--dry-run] [-p|-g]
```

**Options:**

| Flag | Description |
|------|-------------|
| `--from <path>` | 要從中收集的 target 目錄（若有多個 target 則為必填） |
| `--force`, `-f` | 覆寫 source 中已存在的檔案 |
| `--dry-run` | 顯示會收集哪些內容，但不做任何變更 |

**Example:**

```bash
# 把 rules 從 Claude 收集回 source
skillshare extras collect rules --from ~/.claude/rules

# 預覽會收集哪些內容
skillshare extras collect rules --from ~/.claude/rules --dry-run

# 把 target 的修改拉回來，覆寫既有的 source 檔案
skillshare extras collect rules --force
```

---

## 專案的 extras {#project-extras}

在 [`projects`](/docs/reference/targets/configuration#projects) 項目中宣告的 extra，在上述所有指令與 dashboard 中都以 `<project>@<extra>` 指定，其中 `<project>` 是專案的名稱。它們透過 global 設定管理：使用 `-p`，或在帶有 `.skillshare/` 的資料夾內，`<project>@<extra>` 這樣的名稱會失敗，並提示改用 `-g`。未知的專案會以 `project not found` 失敗。

```bash
# 目錄 extra：它的 target 相對於專案資料夾
skillshare extras init app@rules --target .claude/rules

# 沒有 --target 的單一檔案 extra 會投放到專案資料夾
skillshare extras init app@instructions --file AGENTS.md

skillshare extras app@rules --add-target docs/rules
skillshare extras app@rules --mode copy --target .claude/rules
skillshare extras app@rules --remove-target docs/rules --prune
skillshare extras collect app@rules
skillshare extras remove app@rules --prune
```

- **儲存位置。** 修改會儲存到宣告該專案的地方：`config.yaml`，或對僅存在本機的專案，儲存到本機的 registry。結果會像任何專案修改一樣接受檢查，另外還有其他 extras 同樣要通過的檔案歸屬檢查。
- **Target 路徑** 相對於專案資料夾，`.` 表示資料夾本身。資料夾內的絕對路徑會以相對路徑儲存。離開資料夾的路徑（如 `../x`）會被拒絕，並指出該資料夾。既有的 target 兩種寫法都可以指定。
- **Source。** 未指定 `--source` 建立的目錄 extra 會得到 extras source 底下的 `source: projects/<project>/<extra>`，因此兩個目錄 extra 不會共用專案的整個資料夾。單一檔案 extra 沿用專案的預設資料夾 `projects/<project>`。相對的 `--source` 以 extras source 為基準解析。
- **最後一個 target 會保留。** 沒有 `targets` 的 extra 會投放到專案資料夾，所以 `--remove-target` 會拒絕移除最後一個；請改為移除該 extra。目錄 extra 不能對資料夾本身使用 `symlink` 模式。
- `remove` 與 `--remove-target` 上的 **`--prune`** 會清除不再投放的內容：單一檔案恢復原狀，目錄 extra 會失去 sync 放入的檔案，extension target 會清除其產生的檔案。不加時檔案會保留。資料夾不存在的專案也可以編輯。
- 在 dashboard 中，專案的 extras 在其頁面的 **Extras** 分頁編輯：**Add extra**、**Edit target**、**Edit extra**（僅重新命名；磁碟上不會移動任何東西）與 **Remove**（會詢問是否把已投放的檔案從專案資料夾中取走）。**Extras** 頁面會列出它們，並連結到該分頁。

## Sync Modes

| Mode | Behavior |
|------|----------|
| `merge` (default) | 從 target 到 source 的逐檔 symlink |
| `copy` | 逐檔複製；source 中指向資料夾的連結會略過並顯示警告 |
| `symlink` | 整個目錄的 symlink |
| `import` | 僅限[單一檔案 extra](#single-file-extras)：在 target 檔案中加入一行 `@<source file>` |
| `prepend` / `append` | 僅限[單一檔案 extra](#single-file-extras)：在 target 檔案頂端或結尾的受管理區塊中放入 source 的內容 |

在 `merge` 和 `copy` 模式下，target 資料夾不能位於該 extra 的 source 資料夾內，也不能包含它；`sync extras` 和 `extras collect` 會拒絕。

extra 不能將另一個目錄型 extra 的來源資料夾、`symlink` 目標或兩者下的子資料夾設為目標。即使連結尚未建立或使用 `--force`，這項限制仍然適用。請選擇其他目標，避免私人檔案被同步到另一個 extra 的目的地。

在沒有開啟開發人員模式的 Windows 上，`merge` 會改為複製每個檔案，而不是連結它，`sync` 會印出 `file links need Windows Developer Mode; copying instead`。之後 `extras list` 與 `status` 會把該 target 顯示為 `copy`。這些複本會被追蹤，所以之後的 sync 會更新並清理它們、保留你自己的檔案，並在檔案連結可用後換成連結。如果你搬移了專案，並在下一次 sync 之前刪除來源檔案，它的複本會保留並顯示警告，因為那可能是唯一的一份；執行 `sync extras --force` 才會移除。請參閱 [Windows 疑難排解](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)。

內容相同的本機檔案會顯示為 `local preserved`；`sync extras` 不會為它們建議使用 `--force`。它們仍是本機檔案，不是受管理的連結。

切換模式時（例如從 `merge` 切換到 `copy`），下一次 `sync` 會自動用新模式的格式取代既有的 symlink。指向 source 的連結和失效的連結不需要 `--force`。對於資料夾形式的 extra，指向其他位置的連結會像你自己的檔案一樣保留，直到你使用 `--force`。例外是 target 資料夾本身或其上層資料夾是指向不存在位置的連結：`sync` 會保留該連結並回報錯誤，請移除連結，或還原它指向的資料夾。本機建立的一般檔案則需要 `--force` 才能覆寫。切換到 `symlink` 會把整個 target 資料夾換成一個連結，所以已經存在的資料夾（包括存放 `merge` 連結的資料夾）也需要 `--force`；dashboard 的 Sync 頁面會把它顯示成一項，在使用 **Force** 前維持原狀。`--force` 只會取代僅包含 sync 所放置內容的資料夾：指向 source 的連結、仍與某個 source 檔案一致的副本（包含 `flatten` 改過名稱的），以及 sync 記錄在該資料夾 `.skillshare-manifest.json` 中、且你沒有編輯過的 extension 輸出與 Windows 副本。extension 輸出會在 sync 寫入或發現它已是最新時被記錄，因此舊版 Skillshare 產生的輸出，只要在仍設定該 extension 的情況下執行過一次 sync，就會被計入。如果資料夾中還有你自己的檔案，就會保留，sync 會回報其中前幾個；請先把它們移走，再重新 sync。`skillshare diff` 與 dashboard 會把這樣的資料夾顯示為 `holds files skillshare did not place`。

---

## Flatten

有些 AI 工具（例如 Claude Code 的 `/agents`）只會探索其設定目錄**最上層**的檔案——不會遞迴進入子目錄。如果你的 extras source 使用子目錄來組織檔案，同步後的檔案對該工具來說會是不可見的。

`flatten` 選項可以解決這個問題：無論檔案在 source 中的子目錄深度為何，都會直接同步到 target 根目錄：

```yaml
extras:
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true
```

**Behavior:**
- `flatten: true`: `source/curriculum/tactician.md` → `target/tactician.md`
- `flatten: false` (default): `source/curriculum/tactician.md` → `target/curriculum/tactician.md`

**檔名衝突：** 當兩個不同子目錄中的檔案同名時（例如 `team-a/agent.md` 與 `team-b/agent.md`），先出現的檔案會生效（依路徑字母順序排序）。之後的衝突則會被略過並顯示警告。

**限制：**
- 只適用於 `merge` 與 `copy` 模式——無法與 `symlink` 模式一起使用
- 使用 `collect` 時，target 最上層的檔案會回到它所來自的 source 檔案，使用新名稱的檔案則放在 source 根目錄。如果有多個同名的 source 檔案，且 `sync` 使用的是子目錄中的那個，則編輯過的副本會被略過並顯示警告，使用 `--force` 也一樣。target 子目錄中的檔案，如果 source 中已有同名檔案，也是如此
- 如果無法完整掃描 source，`collect` 會停止。即使使用 `--force`，也會略過 source 中的符號連結。

---

## 挑選檔案 {#choosing-files}

資料夾 extra 的每個 target 都能用 `include` 與 `exclude` 只同步部分 source 檔案：

```yaml
extras:
  - name: docs
    targets:
      - path: ~/.claude/docs
        include: [index.md, learning.md]
      - path: ~/.cursor/docs
        mode: copy
        exclude: ["draft*", images/]
```

Pattern 使用 `.gitignore` 語法，比對的是檔案在 source 裡的路徑，在 `flatten` 或 extension 改名之前：

- 不含 `/` 的 pattern 會比對任何層級：`draft*` 也會略過 `notes/draft.md`。
- 以 `/` 結尾的 pattern 涵蓋整個資料夾，例如 `images/`。`**` 可比對任意層資料夾。
- 有 `include` 時只同步符合的檔案。`exclude` 在它之後套用。

某個 `include` pattern 沒有對到任何檔案時，`sync` 會發出警告，通常代表打錯字。

篩選不再符合某個檔案時，下次 sync 會在 `merge` 模式移除它的連結，`diff` 會把它列為 `still in source, but no longer goes here`。`copy` 模式不會刪除之前複製過去的檔案，需要自行刪除。篩選不能與連結整個資料夾的 `symlink` 模式一起使用，也不能用在[單一檔案 extra](#single-file-extras)。`extras collect` 會略過被 target 篩選排除的檔案。

---

## Extension transforms

有些工具不讀取 markdown。Gemini CLI 需要 TOML 格式的 commands；Codex CLI 需要 TOML 格式的 agents。target 上的 `extension` 欄位會在同步時執行外部腳本，把每個 source 檔案轉換成該 target 的原生格式。

```yaml
extras:
  - name: commands
    targets:
      - path: .claude/commands        # no extension — synced as-is
      - path: .gemini/commands
        extension: gemini-commands           # transform during sync
```

**解析方式** — 單純的名稱會在 extensions 目錄下解析（global 為 `~/.config/skillshare/extensions/<name>`，project 為 `.skillshare/extensions/<name>`）；路徑（`./x.sh`、`/abs/x`）則直接使用。

**複製語意** — `extension` 隱含 `copy` 模式。在帶有 `extension` 的 target 上設定 `mode: merge` 或 `mode: symlink` 會是錯誤。

**單向** — transform 只會由 source 執行到 target。`extras collect` 會略過有 extension 的 target。

**覆寫安全性** — 產生的輸出遵循與 `copy` 模式相同的衝突規則。輸出路徑上殘留的、指向 source 或已失效的 symlink 會自動被取代；本機建立的既有一般檔案或目錄，以及指向其他位置的連結，則會維持原狀並被略過，除非你加上 `--force`（加上 `--force` 時，衝突的目錄會被產生的檔案整個取代）。

### Extension layout

可以是單一可執行檔，或帶有 manifest 的目錄：

```
.skillshare/extensions/gemini-commands/
├── extension.yaml
├── convert.js        # mapping rules you edit
└── md-toml.js        # helper for markdown/frontmatter/TOML
```

`extension.yaml`：

```yaml
run: ["node", "convert.js"]      # explicit command (argv), execed directly
output_ext: toml                  # .md → .toml; omit to keep the source extension
description: "Markdown command → Gemini CLI TOML"
```

單純的單檔可執行檔（沒有 manifest）會直接被 exec（在 Unix 上依賴 shebang），並保留 source 的副檔名。需要重新命名副檔名的 transform 必須使用目錄形式。如果 `output_ext` 讓兩個 source 檔案得到相同的輸出路徑（例如 `intro.md` 與 `intro.rst` 都變成 `intro.txt`），依路徑排序的第一個檔案會生效，其餘的則會被略過並顯示警告。

### Execution contract

- Source 檔案內容會透過 **stdin** 傳入；腳本則將轉換後的內容寫到 **stdout**。
- 環境變數：`SS_SRC_PATH`、`SS_REL_PATH`（相對於 source 根目錄的路徑——對 Gemini 的 `/namespace:command` 命名方式很有用）、`SS_TARGET_DIR`、`SS_MODE`。
- 非零的結束碼會將該檔案標記為失敗；其他檔案則會繼續處理。

### Cross-platform

這個機制是跨平台的；某個 extension 能否執行取決於它的直譯器（interpreter）。因為 `run` 是明確的指令，用 `node` 或 `python3` 撰寫的 extension 可以在 Windows、macOS、Linux 上運作。純 `bash` 腳本只能在有 shell 可用的環境執行（Unix，或是裝有 Git Bash 的 Windows）。參考用的 extension 偏好使用 Node 作為直譯器，因為它在各平台上都能一致地提供。

### Reference extensions

skillshare repo 在 `extensions/` 底下附上了範例 extension（`gemini-commands`、`codex-agents`、`opencode-agents`）。把其中一個複製到你的 extensions 目錄並自行調整——它們是參考範例，不會自動安裝。每個參考 extension 都會讓 `convert.js` 保持精簡，讓你只需要編輯欄位對應；`md-toml.js` 負責讀取 markdown、解析簡單的 frontmatter，並寫出 TOML。

### Recipe: Codex agents

Codex CLI 需要 TOML 格式的 agents，而非 markdown。因為 `source` 可以指向任何目錄，你可以把你的 agents source 重複用作 extras source，並用 `codex-agents` 轉換它：

```yaml
extras:
  - name: codex-agents
    source: ~/.config/skillshare/agents   # reuse the agents source
    targets:
      - path: ~/.codex/agents
        extension: codex-agents
```

`skillshare sync extras` 會把每個 `<agent>.md` 轉換成 `~/.codex/agents/<agent>.toml`，對應 frontmatter 的 `name`、`description`、`model`，並把 markdown 內文摺進 `developer_instructions`（其他 frontmatter 欄位則會被捨棄）。Claude 的模型名稱（`inherit`、`opus`、`sonnet`、`haiku`、`fable` 和 `claude-*`）不會寫入，Codex 會改用該 session 的模型。[Codex custom agent schema](https://developers.openai.com/codex/subagents#custom-agent-file-schema) 要求 `name`、`description`、`developer_instructions`，因此當解析出的 name、description 或 Markdown 內文為空白時，這個參考 transform 會回報清楚的錯誤。不需要另外複製一份 agents。

Agent targets 也可以直接使用 `extension`，不需要透過 extra。詳見 [使用 extension 轉換 agents](/docs/understand/agents#extensions)。

---

## Recipe: shared instructions across agents

:::tip Dashboard
網頁 dashboard 可以幫你完成這些設定，並提供預覽、備份與還原按鈕：請參閱
[讓多個工具共用一份 AGENTS.md](../../how-to/daily-tasks/sharing-instructions.md)。
它使用的是[單一檔案 extra](#single-file-extras)，而不是目錄。
:::

現在大多數 coding agent 都會讀取 `AGENTS.md` 作為常設指示，但每一個都把自己使用者層級的
複本放在不同的目錄。一個帶有多個 target 的 extra，就能把單一的 source 檔案分發給所有工具：

```bash
skillshare extras init instructions \
  --target ~/.codex \
  --target ~/.config/opencode \
  --target ~/.claude \
  --target ~/.gemini \
  --no-tui
```

把你的 `AGENTS.md` 放進解析出的 source 目錄（預設為 `~/.config/skillshare/extras/instructions/`），然後執行 `skillshare sync extras`。

| Agent | Global path | Reads `AGENTS.md` |
|-------|-------------|-------------------|
| Codex CLI | `~/.codex/AGENTS.md` | 直接讀取 |
| opencode | `~/.config/opencode/AGENTS.md` | 直接讀取 |
| Claude Code | `~/.claude/AGENTS.md` | 透過 `CLAUDE.md` 匯入 |
| Antigravity | `~/.gemini/AGENTS.md` | 透過 `GEMINI.md` 匯入 |

有兩個 agent 在使用者層級會讀取自己固定的檔名，因此各自需要一個一行檔案，放在同步的檔案
旁邊。這些只需要寫一次；skillshare 之後不會再碰它們：

```markdown title="~/.claude/CLAUDE.md"
@AGENTS.md
```

```markdown title="~/.gemini/GEMINI.md"
@AGENTS.md
```

Claude Code 讀取的是 `CLAUDE.md` 而不是 `AGENTS.md`，而匯入正是它的 [memory 文件](https://code.claude.com/docs/en/memory) 建議用來與其他 agent 共享單一檔案的做法。Antigravity 把它的全域 rules 放在 `~/.gemini/GEMINI.md`，並會相對於該 rules 檔案自身所在的目錄解析 `@filename`，所以同樣的一行寫法就能抓到同步過來的 `AGENTS.md`。`~/.gemini` 這個 target 也涵蓋了 Antigravity CLI，因為它讀取的是同一個全域檔案。

請保持 source 檔案的名稱為 `AGENTS.md`。像 `memory.md` 這種中性名稱一樣可以同步成功，但會不再被讀取：Codex 是依名稱串接 `AGENTS.md` 檔案，且沒有 import 語法，因此只認得這個名稱的檔案。

因為 target 都是目錄，每個 target 都會以其 source 名稱收到每個檔案。請只在 source 目錄中放你想要到處都有的檔案——多放一個檔案，就會出現在全部四個 target 裡。

:::note
這份 recipe 分享的是你自己寫的指示，不是 agent 自己寫下的 memory。Agent 會以私有格式儲存自己的學習結果——Claude Code 用一個 Markdown 目錄，Codex 用資料庫，Cursor 則是非檔案式的儲存——這些內容無法透過在 target 之間複製檔案來搬移。
:::

---

## 單一檔案 extra {#single-file-extras}

設定了 `file` 的 extra 只會同步 source 目錄中的一個檔案，而不是整個目錄。每個 target 會收到
`<path>/<as>`，其中 `as` 預設為 `file` 的名稱。任何從固定路徑讀取單一檔案的工具都可以使用。例如 Pi
會把 `~/.pi/agent/APPEND_SYSTEM.md`（或 `PI_CODING_AGENT_DIR` 所指資料夾中的同名檔案）附加到它的 system prompt；你可以把這段文字以
`system.md` 放在 dotfiles 中，再連結過去：

```yaml
extras:
  - name: pi-prompt
    source: ~/dotfiles/prompts     # project mode：相對於專案根目錄
    file: system.md                # ~/dotfiles/prompts/system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md       # ~/.pi/agent/APPEND_SYSTEM.md 會變成連結
```

用 CLI 建立同一個 extra：

```bash
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
skillshare sync extras
```

`extras init` 的 `--as` 會套用到每個 target。若要在某個 target 使用不同的檔名，請另外新增該 target：

```bash
skillshare extras pi-prompt --add-target ~/Documents/prompts --as pi-system.md
```

Dashboard 的[共用 AGENTS.md](../../how-to/daily-tasks/sharing-instructions.md)
也是單一檔案 extra，可以混用一般連結、改名與 import：

```yaml
extras:
  - name: personal
    file: AGENTS.md                # ~/.config/skillshare/extras/personal/AGENTS.md
    targets:
      - path: ~/.codex             # ~/.codex/AGENTS.md 會變成連結
      - path: ~/.gemini
        as: GEMINI.md              # ~/.gemini/GEMINI.md 會變成連結
      - path: ~/.claude
        as: CLAUDE.md
        mode: import               # ~/.claude/CLAUDE.md 保留原本內容，並匯入該檔案
```

| Mode | Target 檔案 |
|------|-------------|
| `merge`（預設）或 `symlink` | 指向 source 檔案的 symlink（在沒有開啟開發人員模式的 Windows 上為複本）。Goose 會忽略指向自身資料夾之外的連結，所以 `.goosehints` 是連結時 sync 會顯示警告，留在專案內的連結除外 |
| `copy` | source 檔案的複本。省略 `--mode` 時，`extras init` 和 `--add-target` 會為 `.goosehints` 儲存此模式 |
| `import` | 你自己的檔案，頂端的受管理區塊中有一行 `@<source file>` |
| `prepend` / `append` | 你自己的檔案，頂端或結尾的受管理區塊中有 source 的內容 |

`import` 會把 `@` 那一行放在 `<!-- skillshare:instructions:begin -->` 與
`<!-- skillshare:instructions:end -->` 之間，且絕不更動檔案的其他部分。請只在會展開 `@` 匯入的工具上使用，
例如 Claude Code。路徑中的空格會寫成 `\ `，因為 Claude Code 遇到一般空格就會結束匯入；
舊版本寫入的不含反斜線的那一行，會在下次 sync 時改寫。

規則：

- 使用連結或 `copy` 的 target 檔案只能屬於一份共用檔案，不能同時 import 另一份。
- `file` 與 `as` 必須是單純的檔名，不能含有 `/` 或 `\`。
- `as` 與 `import` 都需要搭配 `file`。單一檔案 extra 不能使用 `flatten` 與 `extension`。
- 當 target 已經有另一個不同的一般檔案或 symlink 時，sync 會先保存它再取代，不需要 `--force`。
  若擋在路上的是目錄，則會略過。
- 連結之後被改成 `modified` 的 target 也會被取代；修改過的檔案會保存為 drift backup，而不是還原點。
- 當連結被換成內容不同的一般檔案，或受管理的複本被修改時，`extras list` 會顯示 `modified`。
- 把 target 從 `merge`、`symlink` 或 `copy` 切換為 `import` 時，會放回上次在 `import` mode
  的自有內容（包括空內容）；若未用過則使用連接前的內容，再加上 import 區塊。修改過的複本會先保存為 drift backup。
- 還原記錄使用絕對路徑。重新命名專案資料夾前，請先移除會取代檔案的單檔 extra。若已在同一個上層目錄中改名，且未修改的副本或受管理的連結符合可能的舊還原記錄，同步和移除都會停止。請檢查列出的備份。確認舊路徑正確且未被占用後，將資料夾改回原名，再重新執行移除。Skillshare 不會自動還原其他路徑的備份。
- `extras remove` 與 `--remove-target --prune` 會還原每個 target 檔案：移除連結、複本或 import 那一行，
  並放回第一次 sync 前原本的檔案或 symlink（若原本沒有，就不留檔案）。`modified` 的 target
  會先保存為 drift backup。不加 `--prune` 的 `--remove-target` 會保留單一檔案 target，停止管理並忘掉還原點。之後的 sync 不會清理它；重新連接才會記錄新的還原點。
- 不支援 `extras collect`。若要保留在 target 中做的修改，請把它複製回 source 檔案。若是共用的 `AGENTS.md`，
  dashboard 的 **AGENTS.md** 分頁中的 **採用修改** 會替你完成這件事（在專案中是 **收進**）。

在 dashboard 中，`file` 為 `AGENTS.md` 的單一檔案 extra 會出現在 **AGENTS.md** 分頁；其他單一檔案 extra
則出現在 **資料夾與檔案**。在那裡，**新增 Extra** 可選擇 **資料夾** 或 **單一檔案**，每個 target 都有 **檔名**，
單一檔案可以使用 `merge`、`copy` 或 `import`。單一檔案的 **名稱** 會跟著檔名去掉副檔名自動填入
（`APPEND_SYSTEM.md` 會填成 `APPEND_SYSTEM`），直到你自己輸入名稱為止。Dashboard 不會編輯檔案內容，請直接編輯 source 檔案。

### `prepend` / `append`

在 `prepend` 或 `append` 模式下，手動編輯的區塊會標成 `modified`，同步與兩種模式間的切換都會停止。若區塊經過手動編輯，改用 `import` 時預覽和同步也會停止。請先將修改存到來源，再移除區塊。切換到 `copy`、`merge` 或 `symlink` 若會移除手改區塊，一般檔案會先收到警告並備份，預覽只會警告。若是符號連結，預覽、同步與還原都會停止，以保留連結指向的檔案內容。

先把要保留的修改複製到來源檔，再從目標檔移除整個區塊（含首尾標記），然後重新同步。

### 一個資料夾、多個檔案

多個單一檔案 extra 可以共用同一個 `source` 目錄。每個檔案各建立一個 extra；
資料夾中沒有被任何 extra 指定的檔案不會同步：

```yaml
extras:
  - name: pi-system
    source: ~/dotfiles/pi
    file: system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md
  - name: pi-agents
    source: ~/dotfiles/pi
    file: agents.md
    targets:
      - path: ~/.pi/agent
        as: AGENTS.md
```

```bash
skillshare extras init pi-system --source ~/dotfiles/pi --file system.md \
  --as APPEND_SYSTEM.md --target ~/.pi/agent
skillshare extras init pi-agents --source ~/dotfiles/pi --file agents.md \
  --as AGENTS.md --target ~/.pi/agent
```

在 project mode 中，`source` 是相對於專案根目錄的路徑，而且必須在專案內；絕對路徑會被拒絕：

```bash
skillshare extras init review -p --source .skillshare/extras/prompts \
  --file review.md --target .claude/commands
skillshare extras init plan -p --source .skillshare/extras/prompts \
  --file plan.md --target .claude/commands
```

在 Dashboard 中，共用 extras 資料夾裡的單一檔案有一個 **Source folder** 欄位。預設是 extra 的名稱；
填入另一個 extra 的資料夾，就能把兩個檔案放在同一個資料夾。

備份保存在 skillshare 的 state 目錄中（macOS 與 Linux 上為 `~/.local/state/skillshare/extras/backups/`），
預設每個檔案保留最近 10 份。Drift backup 放在其中的 `extras/backups/<id>/drift/`，`<id>` 由 target 檔案的
路徑推導而來；還原時絕不會使用它們。若要列出或還原任何保存的版本，請使用
[`backup files`](./backup.md#file-history)。

---

## Directory Structure

```
~/.config/skillshare/
├── config.yaml          # extras 設定放在這裡
├── skills/              # skill source
└── extras/              # extras source 根目錄
    ├── rules/           # extras/rules/ 的 source 檔案
    │   ├── coding.md
    │   └── testing.md
    └── prompts/
        └── review.md
```

---

## Configuration

在 `config.yaml` 中：

```yaml
# Optional: set a global default extras source directory
extras_source: ~/my-extras

extras:
  - name: rules
    source: ~/company-shared/rules    # optional per-extra override
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true                  # sync subdirectory files flat
  - name: prompts
    targets:
      - path: ~/.claude/prompts
```

### Source Resolution Priority

每個 extra 的 source 目錄會依三層優先順序解析：

1. **個別 extra 的 `source`**（最高）— 直接使用該精確路徑
2. **`extras_source`** — `<extras_source>/<name>/`
3. **預設值** — `~/.config/skillshare/extras/<name>/`（global）或 `.skillshare/extras/<name>/`（project）

`extras list --json` 的輸出包含 `source_type` 欄位（`per-extra`、`extras_source`，或 `default`），表示路徑是由哪一層解析出來的。

:::tip Auto-populated
執行 `skillshare init`，或用 `extras init` 建立你的第一個 extra 時，`extras_source` 會自動被設為預設路徑（`~/.config/skillshare/extras/`）。之後若要變更，請使用 `skillshare extras source <path>`。
:::

---

## Syncing

Extras 透過以下方式同步：

```bash
skillshare sync extras        # 只同步 extras
skillshare sync --all         # 同時同步 skills 與 extras
```

完整的 sync 文件（包含 `--json`、`--dry-run`、`--force` 選項）請參閱 [sync extras](/docs/reference/commands/sync#sync-extras)。

---

## Workflow

```bash
# 1. 建立新的 extra
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# 1b. 或使用自訂的 source 目錄
skillshare extras init rules --target ~/.claude/rules --source ~/my-rules

# 1c. 重新設定既有的 extra（覆寫）
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# 2. 把檔案加入 source 目錄
# （編輯解析出來的 source 目錄——可用 skillshare extras list --json 檢查）

# 3. 同步到 target
skillshare sync extras

# 4. 列出狀態（source_type 顯示每個 extra 的 source 是從哪裡解析出來的）
skillshare extras list

# 5. 把在 target 中編輯過的檔案收集回 source
skillshare extras collect rules --from ~/.claude/rules

# 6. 變更全域的 extras source 目錄
skillshare extras source ~/company-shared/extras
```

---

## See Also

- [sync](/docs/reference/commands/sync#sync-extras) — 把 extras 同步到 target
- [status](/docs/reference/commands/status) — 顯示 extras 的檔案與 target 數量
- [Configuration](/docs/reference/targets/configuration#extras) — Extras 設定參考
