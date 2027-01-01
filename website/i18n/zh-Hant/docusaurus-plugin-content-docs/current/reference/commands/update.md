---
sidebar_position: 2
---

# update

將一個或多個 skills 或 tracked 儲存庫更新到最新版本。

```bash
skillshare update my-skill           # 更新單一 skill
skillshare update ./my-skill         # 僅更新 source 頂層的那個
skillshare update a b c              # 一次更新多個
skillshare update --group frontend   # 更新群組中所有 skills
skillshare update team-skills        # 更新 tracked 儲存庫
skillshare update --all              # 更新全部
skillshare update my-skill --merge   # 保留你的編輯，並把 upstream 變更合併進去
skillshare update agents --all       # 更新所有 tracked/可更新的 agents
```

使用 `./name` 時，source 頂層的資料夾 `name` 會優先於 tracked 儲存庫 `_name`。

### HTTPS 封存檔更新

`update` 下載記錄的 URL，僅在其檔案與安裝時的不同時才重新安裝選取的成員。下載、解壓縮或稽核失敗時，已安裝的內容維持不變。本機修改照常受保護；封存檔技能無法用 `--merge` 合併修改，`--force` 會還原上游內容。從含查詢參數的 URL 安裝的技能沒有記錄的 URL，因此 `update` 會略過它；請改用 `--force` 並帶上相同的 `--name` 和 `--into` 重新安裝該 URL。

## 使用時機

- 某個 tracked 儲存庫有新的 commits（透過 `check` 發現）
- 某個已安裝的 skill 有新版本可用
- 你想從原始來源重新下載某個 skill

```text
$ skillshare update pdf
✓ Update    pdf · from github.com/anthropics/skills/skills/pdf · 1.9s
✓ Audit     no findings

Next
  skillshare sync  link the changes into your targets
```

## 執行內容

### 對於 Tracked 儲存庫

```mermaid
flowchart TD
    TITLE["skillshare update _team-skills"]
    S1["1. 檢查分支與未提交的變更"]
    S2["2. Pull into isolated candidate"]
    S3["3. 安全性 Audit 關卡"]
    S4["4. Publish audited commit"]
    TITLE --> S1 -- "clean, or already upstream files" --> S2 --> S3
    S3 -- pass --> S4
    S3 -- "At/above threshold" --> RB["Reject; checkout unchanged"]

    style RB fill:#ef4444,color:#fff
```

如果只追蹤儲存庫中的部分資料夾，而上游把它們全部重新命名或刪除，那麼無論是否使用 `--force`，更新都會被拒絕，並保留已安裝的版本。如果資料夾已移動，請用 `skillshare install <repo>//<folder> --track --force` 把已安裝的版本替換為新的資料夾。`update --all` 會列出這樣的儲存庫，更新其餘儲存庫，並以錯誤狀態結束。

### 對於一般 Skills

從遠端來源安裝的 skill 會從該來源重新安裝。從本機路徑安裝的 skill（`skillshare install /path/to/skill`）會從該路徑重新複製，因此 `update` 會取得那裡的變更；[`check`](./check.md#local-path-installs) 會在該路徑有變更時提示。用 `-s` 或 `-a` 從本機資料夾中選取的 skill 或 agent 也一樣。

```mermaid
flowchart TD
    TITLE["skillshare update my-skill"]
    S1["1. 讀取 metadata"]
    S2["2. 從來源重新安裝"]
    S3["3. 安全性 Audit 關卡"]
    TITLE --> S1 --> S2 --> S3
```

### CLI 附帶的 skill {#cli-skills}

用 [`install --from-command`](./install.md#cli-skills) 安裝的 skill，更新時會再執行那個指令。如果找不到 CLI、指令失敗或結果被稽核擋下，已安裝的副本會保持原樣，並顯示 CLI 自己的訊息。這台電腦還沒同意的指令會先顯示出來；沒有終端機或使用 `--json` 時會跳過該 skill。

有些 CLI 的 skill 你可能是手動複製，或用 [`collect`](./collect.md) 收進來源的，Skillshare 認得這幾個：

| CLI | 更新來源 |
|-----|----------|
| Orca | `github.com/stablyai/orca/skills` |
| Herdr | `github.com/herdrdev/herdr/skills` |
| Herdr Core (`hc`) | `github.com/herdrdev/herdr-core/skills` |
| Rex | `rex skill setup --agent claude --autostart=false` |
| Yaak | `yaak agent install` |
| msgvault | `msgvault skills install` |
| roborev | `roborev agent skills install` |

這類 skill 沒有安裝記錄，而且這台電腦裝有它的 CLI 時，`update <name>` 和 `update --all` 會顯示更新來源並詢問一次。同意後，你的副本會移到垃圾桶，換成 CLI 的版本，之後就會一起更新。`--dry-run`、`--json` 和沒有終端機時只會列出 skill 名稱。從 GitHub 取得的 skill 可能比你安裝的 CLI 版本稍新。

## 選項

| Flag | 說明 |
|------|-------------|
| `--all, -a` | 更新所有 tracked 儲存庫/skills，或在 `update agents --all` 中更新所有 agents。位於[已跟進的 source 連結](../targets/configuration.md#follow_source_links)背後的 tracked repo 會被略過並顯示警告，因為那是你自己的 checkout；請以名稱更新它 |
| `--group, -G <name>` | 更新群組中所有可更新的 skills，或某個 agent 子目錄中所有 agents |
| `--force, -f` | 捨棄未 commit 的變更與 skill 或 agent 的編輯內容並強制執行，即使有 audit 發現的問題，並重新安裝已在 upstream commit 的遠端 skill。不會更新檢出分支與所記錄分支不同的 tracked 儲存庫；見[處理衝突](#處理衝突) |
| `--merge` | 保留從儲存庫安裝的 skill 或 agent 的本機變更，並把 upstream 變更合併進去；見[合併 upstream 變更](#merging-upstream-changes)。不能與 `--force` 併用 |
| `--dry-run, -n` | 預覽，不做任何變更，也不檢查上游。本機來源不存在或已沒有 skill 時，會回報錯誤並以非零狀態碼結束 |
| `--skip-audit` | 跳過安全性 audit 關卡 |
| `--audit-threshold <t>`, `--threshold <t>`, `-T <t>` | 覆寫更新 audit 的封鎖門檻（`critical|high|medium|low|info`；簡寫：`c|h|m|l|i`，以及 `crit`、`med`） |
| `--diff` | 在 skill/儲存庫更新後顯示檔案層級的變更摘要 |
| `--audit-verbose` | 在批次模式下顯示每個 skill 的詳細 audit 發現 |
| `--prune` | 移除過期的 skills（上游已刪除），而非僅發出警告 |
| `--discover` | 同時安裝自你上次安裝或更新後才加進來源儲存庫的 skills；參見[安裝新增的 Skills](#discover)。不能與 `--dry-run` 同時使用 |
| `--project, -p` | 使用目前目錄的 project 層級設定 |
| `--global, -g` | 使用 global 設定（`~/.config/skillshare`） |
| `--json` | 以 JSON 輸出 |
| `--help, -h` | 顯示說明 |

`update agents` 支援：`--all`、`--group`、`--force`、`--merge`、`--dry-run`、`--skip-audit`、`--audit-threshold` / `--threshold` / `-T`、`--json`，以及 `--project` / `--global`。它**不**支援 `--diff`、`--audit-verbose` 、`--prune` 或 `--discover`。

## JSON 輸出

```bash
skillshare update --all --json
```

```json
{
  "updated": 3,
  "skipped": 1,
  "security_failed": 0,
  "pruned": 0,
  "dry_run": false,
  "duration": "4.567s",
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "updated"},
    {"name": "my-skill", "type": "skill", "status": "updated"},
    {"name": "another-skill", "type": "skill", "status": "updated"},
    {"name": "local-only", "type": "skill", "status": "skipped"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

可能的 `status` 值：`updated`、`merged`、`conflict`、`skipped`、`failed`、`security_blocked`，以及由 `--discover` 安裝的新 skill 會是 `installed`。當某個項目失敗時，會包含 `error` 欄位。因本機變更而被略過的遠端 skill，是一個帶有 `"error": "local changes since install"` 的 `skipped` 項目。使用 `--merge` 時，upstream 變更已合併進其編輯內容的 skill 是一個 `merged` 項目，並計入已更新；無法合併的是一個 `conflict` 項目，其 `error` 會列出衝突的檔案，並計入已略過。自己的 commit 與 upstream 衝突的 tracked 儲存庫也是一個 `conflict` 項目，無論是否使用 `--force`。

批次更新時，若遠端 skill 或 tracked 儲存庫已在 upstream commit，會保持不變並計入 `up_to_date` 欄位。數量為 0 時省略此欄位。

計入 `up_to_date` 或 `pruned` 的 skill 不會出現在 `items` 中。

選用的 `warnings` 陣列列出選取技能時發現的問題，例如找不到指定的技能或來源連結失效。其中也會說明 `--all` 略過已安裝資料夾的原因；這類資料夾會計入 `skipped`，並有自己的項目。其他警告不會增加 `skipped` 計數，而且所有警告都不會讓原本成功的更新失敗。若指定的名稱或群組全都遭拒，則只輸出 `error`，並附上原因。

`new_skills` 列出 update 已記為看過但沒有安裝的[上游新增 skills](/docs/reference/commands/check#new-skills-upstream)，格式與 `check --json` 相同：不加 `--discover` 時是找到的所有新 skill，加 `--discover` 時是被稽核阻擋、安裝失敗，或執行中斷而沒裝到的那些。沒有時以及 `--dry-run` 時為 `[]`。之後的 `update` 與 `check` 不會再回報它們，所以執行 `update --json` 的 script 應依這份清單處理。

當 tracked 儲存庫已在 metadata 中宣告但實際磁碟上缺失時，每個項目會被回報為已跳過的 `repo` 項目，附上簡短的 `error`（`clone directory absent` 或 `files are here, Git data (.git) is missing`），並在彙總的 `missing_tracked_repos` 中列出名稱及一次性的復原提示：

```json
{
  "updated": 0,
  "skipped": 1,
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "skipped", "error": "clone directory absent"}
  ],
  "missing_tracked_repos": {
    "names": ["_team-skills"],
    "hint": "Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration"
  }
}
```

若沒有任何 tracked 儲存庫缺失，則不會出現 `missing_tracked_repos` 欄位。

整個 update 失敗時，會以非零狀態結束，最上層的 `error` 欄位帶有錯誤訊息。沒能開始的 update（例如在沒有專案的資料夾執行 `update -p --dry-run`）只會輸出 `{"error": "..."}`。

### Agent JSON 輸出

```bash
skillshare update agents --all --json
```

```json
{
  "agents": [
    {"name": "reviewer", "status": "updated", "source": "github.com/user/agents/reviewer.md"},
    {"name": "team/tutor", "status": "up_to_date", "source": "github.com/user/agents/team/tutor.md"}
  ],
  "dry_run": false,
  "duration": "1.234s"
}
```

可能的 agent `status` 值包括 `updated`、`merged`、`conflict`、`failed`、`skipped`、`up_to_date`、`update_available`、`dirty`、`drifted`、`local` 與 `error`。`error` 表示該 agent 無法檢查，例如連不上 remote 或讀不到 metadata。此時指令不會把 agents 回報為最新，而是以非零結束碼結束。與 skill 相同，失敗的 agent update 會在最上層的 `error` 欄位帶出錯誤訊息。

## 更新 Agents

當你只想更新獨立的 `.md` agents 時，使用 `agents` 類型選擇器：

```bash
skillshare update agents reviewer
skillshare update agents --group team
skillshare update agents reviewer -G team  # 更新一個 agent 以及 team/ 中的所有 agents
skillshare update agents --all -T high
skillshare update agents --all --json
```

名稱與 group 可以同時使用：符合任一項的 agent 都會更新一次。只要有一個 agent 名稱或 group 沒有符合項目，整個指令就會失敗；沒有符合項目的 skill 名稱在有其他符合項目時只會觸發警告。

Agent 更新遵循與 skills 相同的 audit 關卡：

- tracked agent 儲存庫執行 `git pull`，然後對更新後的儲存庫做 audit
- 由 metadata 支援的單檔 agents 會從來源重新安裝，對暫存的 `.md` 做 audit，只有成功時才會取代本機檔案

## 更新多個

一次更新多個 skills：

```bash
skillshare update skill-a skill-b skill-c
```

只有可更新的 skills（tracked 儲存庫或有 metadata 的 skills）會被處理。找不到的 skills 會有警告但不會導致失敗。不過，若任何 skill 被**安全性 audit 關卡封鎖**，批次指令會以非零狀態碼結束。

如果某個 skill 或 tracked 儲存庫更新失敗，命令會列出原因，繼續更新其餘項目，最後以結束碼 1 結束。`--group` 與 `--all` 也是如此。

### Glob 模式

Skill 名稱支援 glob 模式（`*`、`?`、`[...]`）用於批次操作：

```bash
skillshare update "core-*" -p           # 更新專案中符合的 skill
skillshare update "core-*"              # 更新所有符合 core-* 的 skills
skillshare update "_team-?"             # 單字元萬用字元
skillshare update "core-*" "util-*"     # 多個模式
```

Glob 模式比對的是每個 skill 或 tracked 儲存庫的**基底名稱**（路徑最後一段）。例如，`"react-*"` 會比對到 `frontend/react-hooks`，因為其基底名稱是 `react-hooks`。

Glob 比對不分大小寫：`"Core-*"` 會比對到 `core-auth`、`CORE-DB` 等。

完全相同的名稱優先於模式。如果有名為 `b[2]` 和 `b2` 的 skill，`update "b[2]"` 只會更新 `b[2]`。

:::tip Shell Glob 保護
務必以引號包住 glob 模式（`"core-*"`），以避免你的 shell 將 `*` 展開成目前目錄中的檔案名稱。
:::

## 更新群組

更新群組目錄中所有可更新的 skills：

```bash
skillshare update --group frontend        # 更新 frontend/ 中所有 skills
skillshare update -G frontend -G backend  # 多個群組
skillshare update x -G backend            # 混用名稱與群組
```

群組中沒有 metadata 或 `.git` 的本機 skills 會被靜默跳過。

若位置參數對應到一個群組目錄（而非儲存庫或 skill），會自動展開：

```bash
skillshare update frontend   # 等同於 --group frontend
#   'frontend' is a group — expanding to 3 updatable skills
```

:::note
`--all` 不能與 skill 名稱或 `--group` 合併使用。
:::

## 更新全部

一次更新所有內容：

```bash
skillshare update --all
```

這會更新：
1. 所有 tracked 儲存庫（git pull）
2. 所有帶有來源 metadata 的 skills（upstream 有變更時重新安裝）。含有多個 skill 的資料夾，不論來自本機路徑或儲存庫，都視為一個項目更新。請參閱[`--all` 會略過的資料夾](#folders-skipped-by---all)。

`update --all` 與 `update --group` 會依儲存庫將遠端 skill 分組，每個儲存庫只擷取一次，並且只下載需要重新安裝的 skill 資料夾，因此大型儲存庫的更新時間只取決於這些 skill。只有在這樣不夠時才會 clone 整個儲存庫：skill 位於儲存庫根目錄、skill 透過 link 安裝或含有指向資料夾外檔案的 link，或是 Git 版本或伺服器不支援只下載個別資料夾。資料夾在 upstream 沒有變更的 skill 維持不動，並計為 up to date。資料夾中含有 symlink 的 skill 例外：資料夾不變時檔案也可能改變，因此只要 upstream commit 有變動就會重新安裝。透過指向資料夾的 link 安裝的 skill（例如 `.agents/skills/<name>`）會依 link 指向的資料夾比對。在同一個指令中依名稱指定多個 skill 時也相同。使用 `--force` 可重新安裝所有 skill。只更新一個 skill 時一律重新安裝。從儲存庫子資料夾重新安裝的檔案沒有變化時，`.metadata.json` 維持不變，因此用 Git 管理的 skills source 不會出現變更。安裝後你修改過檔案的 skill，在任何情況下都會被略過，直到你加上 `--merge` 或 `--force`（參見[處理衝突](#處理衝突)）。無法取得某個儲存庫時，其 skill 計為 skipped，`update` 會顯示一則警告，寫明該儲存庫與錯誤，並移除 URL 中的憑證。

同一個 git checkout 一次只由一個 skillshare 程序更新。若另一個 `update` 或 dashboard 正在更新同一個 tracked repo 或透過 git 安裝的 skill，這次更新會等它完成。等待一分鐘後仍未完成，就以 `another skillshare process is still updating <path>` 放棄。

`pull`、`push --pull` 和 dashboard 的 pull 對 skills 儲存庫使用同一把鎖，因此多個在啟動時執行 pull 的終端機會依序進行。

### 輸出範例

```
$ skillshare update --all

✓ Audit     3 skills, no findings

✓ Updated 4, 12 up to date, 1 skipped · 6.2s

Next
  skillshare sync  link the changes into your targets
```

更新時若發現來源儲存庫有新增、但尚未安裝的 skills，會在摘要上方告知，並且不去動它們。更新會把它們記為已看過，所以 `check` 和之後的 `update --discover` 不會再列出；Next 會給出安裝它們的 `install` 指令：

```
  2 new skills upstream were not installed

✓ Updated 4, 12 up to date · 6.2s

Next
  skillshare sync                                          link the changes into your targets
  skillshare install github.com/acme/skills/skills/review  install review
  skillshare install github.com/acme/skills/skills/deploy  install deploy
```

### 缺失的 Tracked 儲存庫

若 `.metadata.json` 宣告了某個 tracked 儲存庫（`tracked: true`），但其 clone 目錄在磁碟上不存在 — 這在全新的機器上很常見，因為 clone 目錄位於受管理的 `.gitignore` 區塊中 — `update --all` 不會再靜默跳過它。它會回報每個缺失的儲存庫，並提示你進行復原：

```
! 1 tracked repo with Git data missing on disk
! _team-skills  clone directory absent
  Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration
```

這適用於 global 與 project（`-p`）模式。若要從 metadata 重新建立 clones，執行不帶參數的 [install](/docs/reference/commands/install)（詳見 [Rehydrating After a Fresh Clone](/docs/understand/tracked-repositories#rehydrating-after-a-fresh-clone)）。

資料夾存在但沒有 `.git` 的儲存庫也會以同樣方式回報，原因為 `files are here, Git data (.git) is missing`；不帶參數的 `install` 會[補上 Git 資料](/docs/understand/tracked-repositories#files-without-git)。

在 global 模式下，也可以執行 `skillshare uninstall <name> -g` 移除沒有 checkout 的多餘宣告；不會移入 trash，因此無法透過 trash 復原。在 project 模式下，`skillshare uninstall <name> -p` 也會將它從共用的 `config.yaml` 移除。

### `--all` 會略過的資料夾 {#folders-skipped-by---all}

更新含有多個 skill 的資料夾時，不論來自本機路徑或儲存庫，都會取代整個資料夾。因此在下列情況，`update --all` 會保持資料夾原樣並說明原因，加上 `--force` 也一樣：

- 資料夾中含有安裝時沒有的 skill、Git 儲存庫，或指向資料夾的連結
- 安裝時就有的 skill 已被解除安裝、移走或刪除，但來源仍有這個 skill
- 來源已經沒有其中某個或全部 skill，例如磁碟沒有掛載
- 安裝紀錄沒有列出檔案，例如很舊的安裝
- 安裝時就沒有 skill（舊版本只會警告，仍會安裝）；可以用 `skillshare uninstall <name>` 移除

如果 skill 資料夾中含有另一個個別安裝的 skill，也會被略過。請先把後來加入的內容移到別處；skill 可以用 `skillshare move` 移動。若要讓整個資料夾與來源一致，請指定名稱：`skillshare update team/pack`。這會還原你移除的 skill，並刪除來源已經沒有的 skill。來自儲存庫的資料夾如果被你改過，還需要加上 `--force`；取出其中的 skill 也算修改。如果資料夾中含有上面第一項所列的內容或個別安裝的 skill，或來源完全沒有 skill，則會拒絕更新，加上 `--force` 也一樣；`--group` 也是如此。很舊的安裝記錄沒有列出檔案，因此來源已經沒有的 skill 也會被視為後來加入的內容，同樣請先移走。若要連同手動加入的 skill 和 Git 儲存庫一起取代整個資料夾（加入的內容會被刪除），請用相同的 `--into` 重新安裝：`skillshare install <source> --force`。若本機集合的根目錄沒有 `SKILL.md`，更新整個集合仍會覆寫修改並刪除新增的檔案。

從本機路徑單獨安裝的技能（含用 `-s` 選取的技能），若已安裝副本與記錄的檔案雜湊不同，`check` 會顯示 **modified**。用 `check <name> --diff` 可列出變動的檔案。由於沒有記錄來源的 commit，即使加上 `--merge` 也會跳過更新。請先另存修改，再用 `update <name> --force` 覆寫副本。

dashboard 的 **全部更新** 與 **更新已選取** 依照同樣的規則。資料夾那一列選單中的 **更新** 會取代整個資料夾，和指定名稱一樣。

`--dry-run` 不會下載任何內容。因此，即使儲存庫已經沒有其中某個 skill、實際更新時會略過該資料夾，預覽仍會把它列為將會更新。

## 解包 plugin 的 Skills

解包 plugin（列在 `bundles:` 底下）加入的 Skill 跟著 plugin 一起更新，使用 `skillshare plugin update <name>`。`skillshare update` 與 `skillshare check` 不會處理它：`--all` 與 `--group` 會略過它，指定它或 plugin 的名稱會失敗，並提示改用 `plugin update`（或 `plugin check`）指令。與 plugin 同名的 Skill、群組或追蹤 repo 會優先解析。dashboard 也不能儲存它的 SKILL.md：編輯過的 Skill 不會再跟著 plugin 更新。

## 安裝新增的 Skills（`--discover`） {#discover}

`update` 只會更新你已有的 skills。加上 `--discover` 後，它也會安裝自你上次安裝或更新後才加進來源儲存庫的 skills：

```bash
skillshare check                      # See what is new upstream
skillshare update --all --discover    # Update everything and install the new skills
skillshare update my-skill --discover # Scan only the source of my-skill
```

```text
$ skillshare update --all --discover
...

New upstream
✓ pptx  anthropics/skills · skills/pptx
✓ xlsx  anthropics/skills · skills/xlsx
! docx  anthropics/skills · skills/docx · name already in use
```

- **哪些 skills。** 和 [`check`](/docs/reference/commands/check#new-skills-upstream) 列出的相同。使用 `--all` 或 `--group` 時，會掃描所有被更新 skills 的來源；指定名稱時，只掃描這些 skills 的來源。
- **安裝到哪裡。** 每個 skill 會裝在同一來源既有 skills 旁邊：它們共用一個資料夾時就放在那裡，否則放在 skills source 的最上層。
- **安全性。** 每個 skill 都走和 `skillshare install` 相同的安裝與 audit。在終端機中，達到或超過門檻的發現會詢問是否仍要安裝；沒有終端機或使用 `--json` 時則會擋下該 skill，列為 `✗` 並附上第一筆發現（加上 `--audit-verbose` 則列出全部發現），並讓指令以非零結束代碼結束。低於門檻的發現會以 skill 名稱列在各列下方。`--skip-audit` 與 `-T` 的用法和更新相同。 `--force` 不會讓這些 skills 略過 audit；Next 會為每個被擋下的 skill 給出一條 `skillshare install`，它會顯示發現，並在終端機中再次詢問，或在你讀完發現後用 `--force` 安裝。
- **名稱已被使用。** 名稱與你現有 skill 相同的 skill 會被略過並列出，不會覆蓋任何東西。
- **只提示一次。** 更新會移動儲存庫的紀錄，所以已安裝、被略過或被擋下的 skill，下次 `check` 或 `update --discover` 不會再提供。Next 會給出被擋下、安裝失敗或因執行中斷而沒裝到的 skill 的安裝指令；被略過的可以用 `skillshare install` 手動安裝。

`--discover` 不能與 `--dry-run` 同時使用。它只適用於 skills；agents 與 tracked 儲存庫不會被掃描。

## 清理過期 Skills（`--prune`）

當上游儲存庫重新命名或移除某個 skill，或移除其資料夾中的 `SKILL.md`（例如拆分成更小的 skills）時，`update` 會偵測為 **stale（過期）** 並發出警告：

```
Deleted upstream
! frontend/old-skill  stale — no longer in the upstream repository
  Run with --prune to remove them
```

加上 `--prune` 可自動移除過期的 skills（移到垃圾桶，而非永久刪除）：

```bash
skillshare update --all --prune
```

`check` 也會回報過期的 skills：

```bash
skillshare check --all
# ! old-skill  stale — no longer in the upstream repository
```

含有多個 skill 的資料夾，只有在整個資料夾從儲存庫消失時才算 stale。這時 `--prune` 會把整個資料夾移到垃圾桶。被你改過的資料夾會保留，直到你加上 `--force`；裡面有你加入的 skill、Git 儲存庫或指向資料夾的連結時，則一律保留。

:::note
Tracked 儲存庫（`_repo`）不受 `--prune` 影響。當 tracked 儲存庫內部移除某個 skill 時，`sync` 會透過 `PruneOrphanLinks` 自動清理孤立的 symlinks。
:::

## 安全性 Audit 關卡 {#security-audit-gate}

發布 tracked 更新前，`update` 會稽核隔離的候選 checkout。核准前，正式 checkout 與既有 target 連結仍提供舊內容：

- **Tracked 儲存庫（`git pull`）** 在私有 checkout 中拉取並依生效門檻（`audit.block_threshold`，未設定時取 `audit.profile` 的等級，預設為 `CRITICAL`）掃描，再發布已稽核的確切 commit，不再從上游拉取
- **一般 skills（重新安裝路徑）** 使用相同的門檻政策
- 對於所有更新類型，都會顯示風險標籤/分數以供檢視參考

```
→ risk: LOW (12/100)
```

### 互動模式（TTY） {#interactive-mode}

當偵測到達到或超過目前生效門檻的發現時，你會被提示做出決定。這適用於 tracked 儲存庫、一般 skill 與 agent，包括 `update --all` 與 `update --group` 中的每個 skill：

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Source repository link detected — may be used for supply-chain redirects (SKILL.md:5)
? Apply anyway?   Yes   No
```

- **Yes** — 接受更新，即使有發現的問題。這些發現會記錄為已接受（見[已接受的發現](#accepted-findings)），因此該 skill 下次更新時不會再詢問
- **No**（預設）— 捨棄候選並輸出 `Cancelled. Nothing was applied.`。已安裝的 skill 或 checkout 保持不變。指令仍以非零狀態碼結束。`update --all` 與 `update --group` 的結尾摘要會將該 skill 計為 declined，不會再列入被阻擋的 skill

`--force` 仍會不經詢問直接覆寫，`--skip-audit` 仍會略過掃描。

### 非互動模式（CI/CD）

沒有終端機時，以及使用 `--json` 時，不會詢問任何事：阻擋性發現會拒絕候選，指令以非零狀態碼結束。掃描錯誤也會保留正式 checkout 與 metadata，即使使用 `--force`。發布並非多檔案原子切換。

```bash
# 當你信任來源時，可繞過 audit 關卡
skillshare update --all --skip-audit
```

:::caution
`--skip-audit` 會完全停用安全性掃描。僅在你信任來源，或有外部 audit 流程時才使用。但它不會讓 tracked repository 或整個儲存庫作為 skill 的安裝，接收含有指向儲存庫之外或其 `.git` 資料夾之 symlink 的新 commit：這樣的 update 會以錯誤停止，`--force` 也無法覆寫。
:::

### 已接受的發現 {#accepted-findings}

當你以 `--force`（或在提示中回答 `y`）覆寫關卡時，你所接受的發現會記錄在 `.metadata.json` 的 `audit_accepted` 下。同一個 skill 之後的更新不會再對這些完全相同的發現封鎖，因此你不需要在每次 `update --all` 都重複 `--force`。dashboard **Updates** 分頁的 Force Retry 也會以相同方式記錄，兩者都會沿用在任一處接受的發現。`skillshare audit --respect-accepted` 和 dashboard 的 **Audit** 頁面也會沿用它們，Audit 頁面還可以單獨接受一個發現或撤銷接受；見 [audit — 已接受的發現](/docs/reference/commands/audit#accepted-findings)。

```
  1 previously accepted finding skipped
```

接受金鑰會忽略行號，並包含規則、檔案、比對文字及偵測器專屬證據。對 `whitespace-padding` 而言，填充隱藏的內容改變時會產生新金鑰；密度 finding 會以檔案中所有符合條件的內容作為證據。新的 finding 或證據改變時會再次封鎖。這既適用於合理引用攻擊字串作為範例的 skills（例如安全掃描工具、紅隊文件），也能持續攔截後續版本中的新 payload。

你可以用 `--audit-threshold`、`--threshold` 或 `-T` 針對單一指令覆寫門檻：

```bash
skillshare update _team-skills --threshold high
skillshare update --all -T h
```

## 檔案變更摘要（`--diff`）

使用 `--diff` 在每次更新後查看檔案層級的變更摘要：

```bash
skillshare update team-skills --diff
skillshare update --all --diff
```

對於 **tracked 儲存庫**，diff 使用 `git diff`，並包含行層級的統計數字：

```
Files changed
  ~ SKILL.md (+12 -3)
  + scripts/deploy.sh (+45 -0)
  - old-helper.sh (+0 -22)
  ~ utils/format.md (+5 -2)
```

對於**一般 skills**（從遠端來源安裝），diff 會比較重新安裝前後的檔案雜湊值：

```
Files changed
  ~ SKILL.md
  + new-helper.sh
```

標記：`+` 新增、`-` 刪除、`~` 修改。最多顯示 20 個檔案；超過的檔案會彙總為「... and N more file(s)」。

## 處理衝突

若 tracked 儲存庫有未提交的變更：

```bash
# 選項 1：先提交你的變更
cd ~/.config/skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update _team-skills

# 選項 2：捨棄並強制更新
skillshare update _team-skills --force
```

`--merge` 在這裡不適用：有自己變更的儲存庫會維持原樣，`update` 會說明原因，使用 `--all` 時也一樣。`--force` 會捨棄該儲存庫所有未 commit 的變更，而且即使稽核有發現也會繼續更新。它會保留你在該儲存庫中建立且尚未推送的 commit，並像不加 `--force` 的 `update` 一樣合併 upstream。如果雙方修改了相同的行，`update` 不會做任何變更，會列出這些檔案並以錯誤結束，使用 `--all` 時也一樣；請在 checkout 中用 git 合併。如果沒有這樣的 commit，即使 upstream 改寫了歷史，`--force` 也會讓儲存庫與 upstream 一致。

如果未 commit 的變更已經與 upstream 的檔案相同，就不會擋下更新。當 Syncthing 之類的檔案同步工具把儲存庫的檔案帶到另一台機器，卻沒有帶上 `.git` 時，就會出現這種情況。`update` 會先 fetch，再將整個 checkout 與 upstream 比對。如果所有檔案都一致、沒有已 stage 的變更，且 checkout 沒有自己的 commit，就會稽核新的 commit，在不寫入任何檔案的情況下將 branch 移到該 commit，並回報為已更新。否則會拒絕更新，先列出你自己的變更，其餘標示為 `(already matches upstream)`。`--dry-run` 不會 fetch，因此仍會回報這類儲存庫有未 commit 的變更。如果稽核擋下更新，檔案仍會留在 checkout 中，因為它們是由其他工具放入的。

如果 skillshare 無法讀取該儲存庫的 git status，該儲存庫的更新會以 `failed to check git status` 失敗；`--force` 會略過此檢查。

tracked 儲存庫會記錄它 clone 時所在的分支：用 `--branch` 指定的分支，未指定時則是 remote 的預設分支。當它的檢出處於其他分支或 detached HEAD 時，`update` 不會 pull，因為 pull 會把 upstream 合併進你目前檢出的分支。它會略過該儲存庫並給出原因，例如 `checked out feature, tracking main`，然後以錯誤結束。使用 `--all` 或 `--force` 時同樣如此，`--dry-run` 也會以同樣方式回報該儲存庫。切換回原分支後再更新：

```bash
cd ~/.config/skillshare/skills/_team-skills
git switch main
skillshare update _team-skills
```

`install --track --update` 會以同樣方式拒絕該儲存庫，dashboard 的 **Updates** 分頁會以相同原因略過它，[`check`](./check.md) 則將其回報為錯誤。dashboard 的追蹤儲存庫清單會顯示每個儲存庫記錄的分支，並把這類儲存庫標為 **在其他分支**。metadata 中沒有記錄分支的儲存庫會繼續跟隨它目前檢出的分支。

從儲存庫安裝的 skill 同樣受到保護。當它的檔案與安裝時記錄的檔案不再一致時，`update` 會略過它並回報 `local changes since install`；`skillshare check` 會將其列為 modified，`skillshare check <name> --diff` 會顯示你改了什麼。如果想保留你的修改，請先複製到別處，再捨棄它們：

```bash
skillshare update my-skill --force
```

明確指定 `-g` 或 `-p` 時，`update` 和 `check` 建議的指令會保留該範圍。在專案中若只想捨棄全域修改，請使用 `skillshare update my-skill --force -g`。省略 `-g` 會改為捨棄專案中的修改。

若想保留你的編輯並同時採用 upstream 的變更，請改用 `--merge`；見[合併 upstream 變更](#merging-upstream-changes)。

在 dashboard 的 **Updates** 分頁中，該 skill 顯示為 **Modified locally**，並有 **View changes** 按鈕，可查看這些變更，並可選擇 **Merge** 或 **Force overwrite local edits**；也可在更新前勾選 **Force overwrite local edits**，或對被略過的列使用 **Merge** 或 **Force Retry**。從該 skill 自己的頁面更新時，會顯示這些變更，並在捨棄選項旁提供 **Merge**。無論指定名稱還是使用 `--all`，`update --dry-run` 都會將該 skill 回報為將被略過。它不會檢查 upstream，因此預覽無法得知其他 skill 是否已在 upstream 變更或刪除。若一個 modified 的 skill 同時已在 upstream 被刪除，即使使用 `--prune`，在你加上 `--force` 之前也會保留它。

如果某個 skill 的資料夾內還有另一個單獨安裝的 skill，`update` 和 `install --force` 會拒絕取代它，因為取代資料夾會刪除裡面的 skill。若內層 skill 來自解開的 plugin，請用不同的 `--into` 重新解開該 plugin，再用 `skillshare move` 移走留下的已編輯副本。若內層資料夾是 tracked repo，請先 push 或複製其中的變更，將它解除安裝，再安裝到該 skill 之外。其他情況直接用 `skillshare move` 將內層 skill 移出。

安裝後編輯過的 agent 也受到同樣的保護。當新版本會覆寫這些編輯時，更新會被略過：`skillshare check agents` 會將該 agent 回報為 `update available upstream`，`update agents` 會將其列在 **Modified locally** 下。可用 `skillshare update agents <name> --merge` 合併；在 dashboard 上則對被略過的列使用 **Merge** 或 **Force Retry**，或從該 agent 自己的頁面更新。從本機資料夾安裝的 agent 沒有可供合併的版本紀錄：要取代你的編輯，請執行 `skillshare update agents <name> --force`，或在 dashboard 上使用 **Force Retry**。`update agents --force` 會還原為 upstream 的版本，即使 upstream 沒有變更。

使用 `skillshare update agents <name> --force --dry-run` 預覽會捨棄哪些修改。Git 會重設整個追蹤中的儲存庫，因此選取範圍外的已追蹤檔案若有未提交的修改，指令就會停止。請先提交或暫存（stash）那些修改。更新若會覆寫未追蹤的檔案（包括 Git 忽略的檔案），也會停止。

### 合併 upstream 變更 {#merging-upstream-changes}

`--merge` 會把你的編輯與 upstream 的變更合併，而不是二選一。它會取得該 skill 或 agent 安裝時所在的 commit，將其作為 3-way merge 的 base，並像 `git merge` 一樣逐個檔案合併：

```text
$ skillshare update my-skill --merge
✓ Update    my-skill · merged local changes · from github.com/team/skills/my-skill
```

- 只有你修改過的檔案保留你的版本，只有 upstream 修改過的檔案採用 upstream 的版本，雙方都修改過的檔案則逐行合併。
- 當雙方修改了相同的行、刪除了對方修改過的檔案，或修改了同一個二進位檔時，不會寫入任何內容。skill 維持原樣，`update` 會列出衝突的檔案並以錯誤結束，你可以手動解決，或用 `--force` 捨棄你的編輯。
- 乾淨合併之後，該 skill 仍與 upstream 發布的內容不同，因此仍為 **modified**：一般的 `update` 會繼續略過它，下一次 `update --merge` 會以新版本為基礎合併。
- 當 upstream 沒有修改該 skill 的任何內容時，檔案維持不變，該 skill 會被回報為已是最新。
- 只有檔案會參與合併。你加入 skill 的目錄 symlink 或空目錄不會被保留，與一般更新相同。
- 沒有本機變更的 skill 會正常更新。`--merge` 不適用於 tracked 儲存庫（`_repo`）：請在其中 commit 你的變更，讓 `git pull` 去合併。

`update --all --merge` 和 `update --group <name> --merge` 會合併每個 modified 的 skill 並更新其餘的；發生衝突的會列在 **Not merged** 下。`--merge` 需要安裝時的 commit 來重建 base：記錄的檔案無法由它重現的 skill 會以 `cannot rebuild the installed version to merge against` 失敗。位於[已跟進的 source 連結](../targets/configuration.md#follow_source_links)背後的 skill 是你自己的 checkout，請在那裡用 git 合併。

## 更新後

執行 `skillshare sync` 將變更分發到所有 targets：

```bash
skillshare update --all --diff   # 帶檔案層級變更摘要的更新
skillshare sync
```

## Project 模式

更新 project 中的 skills 與 tracked 儲存庫：

```bash
skillshare update pdf -p              # 更新單一 skill（重新安裝）
skillshare update a b c -p            # 更新多個 skills
skillshare update --group frontend -p # 更新群組中所有 skills
skillshare update team-skills -p      # 更新 tracked 儲存庫（git pull）
skillshare update --all -p            # 更新全部
skillshare update --all -p --dry-run  # 預覽
skillshare update --all -p --diff     # 帶檔案變更摘要的更新
skillshare update --all -p --skip-audit  # 跳過安全性 audit 關卡
```

### 運作方式

| 類型 | 方法 | 判斷依據 |
|------|--------|-------------|
| **Tracked 儲存庫**（`_repo`） | `git pull` | 以 `_` 開頭且有 `.git/` 目錄的資料夾 |
| **遠端 skill**（有 metadata） | upstream 有變更時從來源重新安裝 | 列於 `.metadata.json` |
| **從本機路徑安裝** | 從記錄的路徑重新複製 | 列於 `.metadata.json`，且 `type: local` |
| **本機 skill** | 跳過 | 未列於 `.metadata.json` |

`_` 前綴是選填的，路徑最後一段也一樣 — `skillshare update team-skills -p` 會自動偵測為 `_team-skills`，`skillshare update devops/team-skills -p` 會找到以 `--into devops` 安裝的 `devops/_team-skills`。

### Lockfile

`update -p` 是讓釘選的 commit 往前推進的方式。每個移動到新 commit 的 skill 或 tracked 儲存庫，它在 `.skillshare/skills.lock.json` 中的項目都會被重寫；沒有變更的 skills 則保留原本的釘選。把 lockfile commit 進 git，隊友下次執行 `skillshare install -p` 時就會得到相同的 commit。詳見 [Lockfile](/docs/understand/project-skills#lockfile)。

`update agents --all -p` 對 `.skillshare/agents.lock.json` 中的 agents 做同樣的事：請見[與團隊共享專案 agents](/docs/understand/agents#share-project-agents)。

### 處理衝突

有未提交變更的 tracked 儲存庫預設會被封鎖；但與全域模式一樣，如果所有檔案都已與 upstream 一致，就會更新：

```bash
# 選項 1：先提交變更
cd .skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update team-skills -p

# 選項 2：捨棄並強制更新
skillshare update team-skills -p --force
```

如果 skillshare 無法讀取該儲存庫的 git status，該儲存庫的更新會以 `failed to check git status` 失敗；`--force` 會略過此檢查。

檢出的分支與所記錄分支不同的 tracked 儲存庫會被略過，與[全域模式](#處理衝突)相同。

### 典型工作流程

```bash
skillshare update --all -p
skillshare sync
git add .skillshare/ && git commit -m "Update remote skills"
```

## 另請參閱

- [install](/docs/reference/commands/install) — 安裝 skills
- [upgrade](/docs/reference/commands/upgrade) — 升級 CLI 與內建 skill
- [sync](/docs/reference/commands/sync) — 同步到 targets
- [Project Skills](/docs/understand/project-skills) — Project 模式概念
