---
sidebar_position: 3
---

# install

從 GitHub repos、git URLs 或本地路徑新增 skills。

Tracked repo 的 Agent 專屬副本代表較少的邏輯 Skill 時，安裝會顯示 `Found N skills, M variants`。所有實體變體都會保留在 Source；merge/copy Sync 會選擇符合 Agent 的指令。

### HTTPS 封存檔 {#https-zip-archives}

```bash
skillshare install https://host/pack.zip -s brief --into legal
```

URL 路徑必須以 `.zip`、`.tar`、`.tar.gz` 或 `.tgz` 結尾；格式由下載的內容決定，因此 URL 可用任一副檔名對應任一格式。封存檔沿用一般的技能探索、選取（`-s`、`--name`、`--into`）和安全稽核。下載上限為 10 MiB，解壓縮上限為 25 MiB 和 1,000 個項目；可用[環境變數](../appendix/environment-variables.md#archive-limits)提高這些上限。含有不安全路徑、連結或 `.git` 項目的封存會被拒絕。取自 URL 或封存成員的預設名稱會轉換為有效的技能名稱（`brief-1.0.0` 變為 `brief-1-0-0`）。

中繼資料記錄 URL、以 `#skill=<path>` 表示的選取成員，以及所安裝檔案的整體雜湊。[`check`](./check.md) 和 [`update`](./update.md) 會對重新下載的成員檔案計算同樣的雜湊並比對，因此重新打包的封存檔或其他成員的變更不算更新。封存檔來源僅安裝技能，不支援 Git 追蹤或參照；以新檔名發布的版本需從其新 URL 安裝。

含查詢參數（`?…`）的 URL，例如簽署過的下載連結，可能帶有 token，因此永遠不會寫入中繼資料或專案設定。技能仍會安裝並顯示警告，成為不受管理的副本：該路徑原有的紀錄或專案設定項目會被移除，`check` 和 `update` 會略過它，dashboard 也不會把這類 URL 存成技能的來源。要更新時，請用 `--force` 並帶上相同的 `--name` 和 `--into` 重新安裝該 URL。

## 總覽

```mermaid
flowchart TD
    INSTALL["install"] --> SOURCE["source"]
    SOURCE --> SYNC1["sync"] --> TARGETS["targets"]
    SOURCE --> UPDATE["update"]
    SOURCE --> UNINSTALL["uninstall"] --> SYNC2["sync"] --> REMOVED["removed from targets"]
```

## 何時使用

- 從 GitHub、GitLab、Bitbucket、Azure DevOps 或本地路徑新增一個 skill
- 安裝組織共用的 skill repository（搭配 `--track`）
- 重新安裝或更新既有 skill（搭配 `--update` 或 `--force`）

---

## 快速範例

```bash
# 從 GitHub（簡寫）
skillshare install anthropics/skills/skills/pdf

# 瀏覽 repo 中可用的 skills
skillshare install anthropics/skills

# 從本地路徑
skillshare install ~/Downloads/my-skill

# 作為 tracked repo（用於團隊共享）
skillshare install github.com/team/skills --track

# 安裝到子目錄（依類別組織）
skillshare install ~/my-skill --into frontend

# 從設定檔安裝所有 skills（無參數）
skillshare install
```

## Source 格式

### CLI 附帶的 skill {#cli-skills}

有些 CLI 和 app 會附上自己的 skill，並提供安裝指令。把那個指令交給 Skillshare：

```bash
skillshare install --from-command "yaak agent install"
```

Skillshare 會用暫時的家目錄執行指令，再稽核它寫出的 skill，並複製到你的來源。[`update`](./update.md#cli-skills) 會再執行同一個指令，所以你不用記住它。`-s`、`--name` 和 `--into` 的用法與其他來源相同；`--track`、`--branch` 和 agent 不適用。

- **同意只在這台電腦有效。** 輸入指令就等於在這台電腦同意。換到別台電腦時，Skillshare 會先顯示指令並詢問；沒有終端機或使用 `--json` 時會拒絕執行。指令改變後要重新同意。 同意紀錄存在 `~/.local/state/skillshare/approved-commands.json`，沒有任何 skill 再使用該指令時就會清掉，例如移除了最後一個 skill，或改用新指令。想提早撤回，從清單中刪掉該項；刪掉整個檔案會撤回全部同意。
- **只能是一個指令，不經過 shell。** 不接受管線、變數和重新導向，執行時間上限為兩分鐘。指令會取得 `PATH` 和語言設定，但拿不到你的其他環境變數。
- **只用在你信任的程式。** 暫時的家目錄不是沙箱：不理會 `HOME` 的程式仍可能寫入你自己的檔案。
- **不要把密碼或 token 放進指令。** 指令會以純文字存在 `.metadata.json`，在專案中還會存在 `.skillshare/config.yaml`。

CLI 改了安裝指令時，執行 `skillshare install --from-command "<新指令>"`。它不需要 `--force` 就會取代舊指令安裝的 skill，原本的副本會移到[垃圾桶](./trash.md)。 如果 skill 在資料夾裡或用了別的名稱，也要加上相同的 `--into`、`-s` 和 `--name`；`update` 失敗時會顯示完整的指令。

`install -p --frozen` 無法安裝這類 skill，因為指令沒有可以固定的 commit。

### GitHub 簡寫

使用 `owner/repo` 格式 — 會自動展開為 `github.com/owner/repo`：

```bash
skillshare install anthropics/skills                    # 瀏覽模式
skillshare install anthropics/skills/skills/pdf         # 直接安裝
skillshare install ComposioHQ/awesome-claude-skills     # 另一個 repo
```

### GitLab / Bitbucket / 其他主機

非 GitHub 主機請使用 `domain/owner/repo` 格式：

```bash
skillshare install gitlab.com/user/repo                 # GitLab
skillshare install bitbucket.org/team/skills            # Bitbucket
skillshare install git.company.com/team/skills          # 自架
```

完整 URL 與 SSH 也可以使用：

```bash
skillshare install https://gitlab.com/user/repo.git
skillshare install git@gitlab.com:user/repo.git
```

:::tip 在自訂網域上自架 GitLab
主機名稱包含 `gitlab` 或 `jihulab` 的會自動偵測，並支援巢狀 subgroup。對於在自訂網域上自架的其他 GitLab 實例（例如 `git.company.com`），請在設定檔的 [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts) 中加入該主機名稱，讓 skillshare 把整個 URL 路徑當作 repository 處理。若未設定，可以加上 `.git` 作為權宜解法：`git.company.com/team/frontend/ui.git`。
:::

### Azure DevOps

使用 `ado:` 簡寫或完整的 Azure DevOps URL：

```bash
# 簡寫（ado:org/project/repo）
skillshare install ado:myorg/myproject/myrepo
skillshare install ado:myorg/myproject/myrepo/skills/react    # 含子目錄

# 完整 HTTPS URL
skillshare install https://dev.azure.com/myorg/myproject/_git/myrepo

# 舊版格式（自動正規化）
skillshare install https://myorg.visualstudio.com/myproject/_git/myrepo

# SSH
skillshare install git@ssh.dev.azure.com:v3/myorg/myproject/myrepo
```

## Discovery Mode（瀏覽 Skills）

當你未指定路徑時，skillshare 會 clone 該 repo、掃描其中的 skills，並顯示互動式選擇器：

```bash
skillshare install anthropics/skills
```

```text
$ skillshare install anthropics/skills
✓ Source    github.com/anthropics/skills
  Found     20 skills

? Install which skills?
› ○ academy-guide        Complete terms in LICENSE.txt
  ○ algorithmic-art      Complete terms in LICENSE.txt
  ○ brand-guidelines     Complete terms in LICENSE.txt
  ○ canvas-design        Complete terms in LICENSE.txt
  ○ claude-api           Complete terms in LICENSE.txt
  ○ discernment-nudge
  ○ doc-coauthoring
  ○ docx                 Proprietary. LICENSE.txt has complete terms
  …

  ↑↓ move · space toggle · ctrl+a all · enter confirm · / filter · esc cancel
```

Discovery 會掃描所有目錄尋找 `SKILL.md` 檔案，但會跳過 `.git` 以及 `.claude/`、`.agents/` 等 target 目錄，這些目錄通常放的是 repo 中 skills 的副本。其他隱藏目錄（如 `.curated/` 或 `.system/`）會被掃描，其中的 skills 也會被自動發現。如果 repo 沒有其他 skills，則改為掃描根目錄的 `.agents/skills/`。Discovery 也會跟隨指向 repo 內資料夾的 link，但不會進入 `.git`，也不會跟隨 skill 資料夾內的 link（那是該 skill 的一部分）。同一個 skill 既能直接到達、也能經由 link 到達時，只會以直接路徑列出一次。`--track` 安裝不跟隨這些 link，與 `sync` 看到的一致。當找到多個 skills 時，選擇提示會把同一個資料夾的 skills 排在一起，並顯示每個 skill 的說明與所在資料夾；清單很長時按 `/` 篩選。

`.agents/skills/` fallback 要求 `.agents` 和 `skills` 均為實際目錄，即使啟用 `follow_source_links: true` 也不接受符號連結或 junction。仍支援刻意跟隨的儲存庫根目錄。探索到的 agent 在安裝及更新時會拒絕目標路徑中間或末尾的連結，並在發佈前稽核；稽核阻擋操作時，現有 agent 內容保持不變。從 Git 來源安裝的 skill、agent 或追蹤儲存庫中，符號連結指向儲存庫之外或其 `.git` 資料夾時，安裝與更新會報錯停止，不會裝入該儲存庫或該 commit 的任何內容，因此儲存庫無法把你電腦上其他位置的檔案複製進 skill 或 copy 模式的 target。指向同一儲存庫內其他檔案或資料夾的連結，會以該檔案或資料夾的形式複製；只安裝儲存庫中的單一資料夾時也一樣。若同一個資料夾經由第二個連結再次到達，或有連結指回正在複製的資料夾，安裝會以錯誤停止。

如果 repository 根目錄有 `.skillignore` 檔案，符合的 skills 會自動從 discovery 中排除。見下方 [.skillignore](#skillignore)。

如果某個 skill 的 `SKILL.md` 包含 `license:` frontmatter 欄位，該授權會顯示在選擇提示中（例如 `my-skill (MIT)`），單一 skill 安裝時也會顯示在確認畫面上。

**提示**：使用 `--dry-run` 可預覽而不實際安裝：
```bash
skillshare install anthropics/skills --dry-run
```

## Selective Install（非互動）

從多 skill 的 repo 中挑選特定 skills，不需要提示。`--skill` 旗標支援**模糊比對**與 **glob patterns** — 如果找不到完全相符的名稱，會先嘗試 glob 比對（`*`、`?`、`[...]`），再退回最接近的子字串比對，最後才比對 skill 相對於來源的路徑：

```bash
# 依名稱安裝特定 skills（精確或模糊比對）
skillshare install anthropics/skills -s pdf,commit

# 安裝符合 glob pattern 的 skills
skillshare install anthropics/skills -s "core-*"

# 用相對於來源的路徑安裝，例如有兩個同名的 skill 時
skillshare install anthropics/skills -s skills/pdf

# 安裝所有發現的 skills
skillshare install anthropics/skills --all

# 自動接受（對多 skill repo 等同 --all）
skillshare install anthropics/skills -y

# 與其他旗標組合
skillshare install anthropics/skills -s pdf --dry-run
skillshare install anthropics/skills --all -p
```

Glob 比對不分大小寫：`"Core-*"` 會比對到 `core-auth`、`CORE-DB` 等。

來源中有多個同名的 skill 時，`-s` 會列出它們的路徑，不會安裝任何一個；請改為指定你要的路徑，位於來源根目錄的 skill 用 `.`。如果名稱剛好也是其中一個路徑，例如最上層 `pdf/` 資料夾的 `pdf`，就會安裝那一個。從 Git 來源安裝時，`--all` 和 glob patterns 會安裝其中一個，並顯示加入其他 skill 的指令；使用 `--update` 或從 ZIP 安裝時則會停止，不會安裝。

:::tip Shell glob 保護
請務必為 glob patterns 加上引號（`"core-*"`），避免 shell 把 `*` 展開成目前目錄中的檔名。
:::

適用於 CI/CD pipelines 與腳本化的工作流程。

## Direct Install（指定路徑）

提供完整路徑以立即安裝：

```bash
# 含子目錄的 GitHub
skillshare install anthropics/skills/skills/pdf
skillshare install google-gemini/gemini-cli/packages/core/src/skills/builtin/skill-creator

# 模糊子目錄 — 若精確路徑不存在，依 skill 名稱比對
skillshare install runkids/my-skills/vue-best-practices

# 完整 URL
skillshare install github.com/user/repo/path/to/skill

# SSH URL
skillshare install git@github.com:user/repo.git

# 含子目錄的 SSH URL（使用 // 分隔）
skillshare install git@github.com:user/repo.git//path/to/skill

# 本地路徑
skillshare install ~/Downloads/my-skill
skillshare install /absolute/path/to/skill
```

本機路徑會複製到 source 目錄。在 global mode 中，`./my-skill` 這類相對路徑會記錄為絕對路徑，因此 `update` 和 [`check`](./check.md#local-path-installs) 在任何目錄下都能找到它。在 project mode 中，由於 `.skillshare/config.yaml` 會在多台機器之間共用，路徑會照輸入原樣記錄。沒有 skill 的資料夾（例如路徑打錯時）會被拒絕，不會複製任何內容。`.claude` 等工具資料夾裡的 skill 不算在內。從絕對路徑複製到專案的 skill 不會記錄在 `config.yaml`，因為隊友沒有那個資料夾：請改為 commit 該 skill 的檔案。使用 `--track`，或 skills 資料夾在專案之外時，仍會記錄，安裝時會警告隊友拿不到。

:::tip 模糊子目錄解析
指定像 `owner/repo/skill-name` 這樣的子目錄路徑時，如果該 repo 中沒有完全相符的路徑，skillshare 會掃描所有 `SKILL.md` 檔案，並依目錄基礎名稱比對。如果有多個 skills 共用同一個名稱，會顯示含完整路徑的模糊錯誤，讓你指定確切的那一個。
:::

## Install from Config（無參數）{#install-from-config-no-arguments}

在不帶 source 參數的情況下執行時，`skillshare install` 會讀取記錄的 remote skill metadata（global mode）或專案的 `skills:` manifest（project mode），並安裝所有本地尚不存在的 remote skills。它也會安裝缺少的 agents：global mode 中安裝[已記錄的 agents](#recorded-agents)，專案中安裝 [`agents:` 清單](/docs/understand/agents#share-project-agents)：

```bash
# Global — 讀取 ~/.config/skillshare/skills/.metadata.json, ~/.config/skillshare/agents/.metadata.json
skillshare install

# Project — 讀取 .skillshare/config.yaml
skillshare install -p
```

這讓記錄的 metadata/manifest 成為**可攜的 skill 設定** — 分享它就能在任何機器上重現相同的 skills：

```bash
# 新機器設定
skillshare install       # 從 metadata 復原 remote skills 與 tracked repos
skillshare sync          # 同步到 targets

# 新團隊成員導入
git clone github.com/team/project && cd project
skillshare install -p    # 安裝專案設定中的 remote skills 與 agents
skillshare sync
```

標記 `tracked: true` 的 skills 會以完整 git 歷史 clone（與 `--track` 相同），讓 `skillshare update` 可以正常運作。磁碟上已存在的 skills 會被跳過，除非專案的釘選版本已變更，或 tracked repo 的資料夾[沒有 `.git`](/docs/understand/tracked-repositories#files-without-git)。即使如此，你編輯過的 skill、含有你自己 commit 的 repo，以及沒有安裝紀錄的資料夾（例如你自己寫的 skill）也只有加上 `--force` 才會被取代，詳見 [Lockfile](/docs/understand/project-skills#lockfile)。在專案中，隊友在 config 裡移動過的 skill 不會重新安裝，[你本機的副本會跟著移動](/docs/understand/project-skills#teammate-moves)。當 tracked repo 目錄被 gitignore 而在本地遺失時，這是在全新 clone 後用來復原的指令。 使用 `--json` 時，即使專案鎖定檔指向不同的 commit，也會跳過既有副本；加上 `--force` 才會更新到該釘選版本。移動過的 skill 列在 `moved`，同時也會出現在 `skills`、`skipped` 或 `failed` 其中之一；如果移動改變了 skill 的啟用狀態，會在 `warnings` 中說明。

### 已記錄的 agents {#recorded-agents}

在 global mode 中，你安裝的 agents 與 tracked agent repo 會記錄在 agents source（預設為 `~/.config/skillshare/agents/`）的 `.metadata.json` 中，`skillshare install -g` 會從記錄的來源與分支安裝其中缺少的項目。它不會取代已有的檔案或資料夾。手動刪除的 agent 會被裝回來；要徹底移除，請執行 `skillshare uninstall agents <name> -g`，檔案已經不在時也可以使用。

用舊版本安裝的 tracked agent repo 還沒有記錄。下次執行 `skillshare update agents --all -g` 或 `skillshare install -g` 時會補上，但從子資料夾安裝的 repo 除外：重新安裝一次即可記錄。

無法安裝的 agent 會列出來，使用 `--json` 時在 `failed` 中。沒有記錄任何 skill 且記錄的 agents 一個都不在時，或所有 skills 都失敗時，指令以非零狀態結束。

這個檔案到了另一台機器，記錄才能在那裡使用。`skillshare push` 與 `pull` 預設只攜帶 skills source；要一併攜帶，請把 [`git_root`](/docs/reference/targets/configuration#git-root) 設為 `agents` 或 `root`。專案則是在 `config.yaml` 中列出它的 agents：請見[與團隊共享專案 agents](/docs/understand/agents#share-project-agents)。單一 agent 的來源會照你輸入的內容原樣記錄，和 skill 一樣，因為更新時要用到：私有 repo 請使用 SSH 或[環境變數](#private-repositories)，不要把 token 寫在 URL 裡。

無法安裝的 skill（例如來源連不上）會保留在 project 設定或 global 紀錄中，因此再次執行 `skillshare install` 就會重試。之後安裝或移動其他 skill 時，不會把它移除。在 global 模式下，在稽核提示中拒絕的 skill 會移除紀錄；按 Esc 或 Ctrl-C 離開提示則會保留。如果來源已不存在，不想再安裝該 skill，請執行 [`skillshare uninstall <name>`](./uninstall.md#skills-without-a-folder)。

:::tip push/pull 與 install from config 的差異
`push`/`pull` 會透過 git 同步實際的 skill **檔案**。`install`（從 config）則是從 **source URLs** 重新下載。兩者是互補的 — 何時該用哪個，見 [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync#alternative-install-from-config)。
:::

使用無參數 install 時，不支援 `--name`、`--into`、`--track`、`--skill`、`--exclude`、`--all`、`--yes` 與 `--update`（它們都需要 source 參數）。`--dry-run`、`--force`、`--skip-audit` 以及門檻覆寫（`--audit-threshold` / `--threshold` / `-T`）則能正常運作。在專案中，`--dry-run` 不會 fetch：tracked repo 或有自己的 `.git` 的 skill 有本機 commit 時，只會警告移動到鎖定的 commit 可能被拒絕。

### CI 中的 frozen 安裝 {#frozen-install}

與 `-p` 一起使用時，`--frozen` 會把無參數的 install 變成對 `.skillshare/skills.lock.json` 的檢查，且不會寫入鎖定檔或 `config.yaml`。當 `config.yaml` 中的遠端 skill 出現以下任一情況時，指令以結束碼 1 失敗：

- 沒有鎖定項目，或項目是針對其他 source 建立的；
- 項目沒有完整的 commit SHA，因此無法驗證；
- 安裝在其他 commit 上。`--frozen` 不會移動已安裝的副本，請執行 `skillshare install -p` 讓它回到鎖定的 commit；
- 與一個沒有安裝紀錄的資料夾同名，例如你自己寫的 skill。請將資料夾改名，或執行 `skillshare install -p --force` 取代它。當 tracked repo 缺少 `.git` 時，即使沒有 `.metadata.json`，`install -p` 也會將檔案與釘選的 commit 比對。相符時只還原 `.git`，不相符時即使加上 `--force` 也會保留原資料夾。
- 有本機變更：檔案與鎖定的 `tree_hash` 或安裝時的內容不同，或 tracked repo 的 checkout 中有未提交的變更。

不可信的鎖定檔會在安裝任何東西之前失敗。只有缺少的 skill 會依鎖定的 commit 安裝（照常執行 audit），所以全新的 CI checkout 也能通過。使用本機路徑 source 的 skill 不會被鎖定，輸出中會如實標示；如果無法安裝，指令同樣以結束碼 1 失敗，並與鎖定不一致分開回報。

如果 `config.yaml` 沒有 `skills:` 清單，但本機安裝紀錄中有尚未安裝的遠端 skill，`install -p` 會把清單寫回（請 commit），而 `--frozen` 會失敗。

Tracked agent repo 以同樣的方式對照 `.skillshare/agents.lock.json` 檢查：每個都必須位於鎖定的 commit，且沒有未提交的變更。已經存在的 agent 檔案不會檢查，因為專案自己的 commit 已經說明它是哪個版本。缺少的 agents 會依鎖定的 commit 安裝。

```bash
skillshare install -p --frozen
skillshare check -p --exit-code
```

第一個指令在鎖定檔與 config 不一致時讓工作失敗；第二個指令在 upstream 有鎖定檔尚未包含的 commit 時讓工作失敗。`--frozen` 不能與 source 參數、`--dry-run` 或 `--force` 併用；專案沒有 `.skillshare/config.yaml` 時它會失敗，而不會建立。它只適用於 project 模式（使用 `-p`，或在專案內執行；global 模式沒有鎖定檔）。它不會自動開啟。

使用 `--json` 時，不一致或安裝失敗的 skill 也會列在 `failed` 中，且 `frozen` 陣列會為每個 skill 列出 `{name, status, commit}`，也會為每個 agent 列出（帶有 `"kind": "agent"`）。`status` 的值為 `match`、`local`、`not_locked`、`source_differs`、`no_commit`、`commit_differs`、`tree_differs` 或 `install_failed`。

## Project Mode

把 skills 安裝到專案的 `.skillshare/skills/` 目錄：

```bash
# 把一個 skill 安裝進專案
skillshare install anthropics/skills/skills/pdf -p

# 安裝到專案內的子目錄
skillshare install anthropics/skills -s pdf --into tools -p
# → .skillshare/skills/tools/pdf/

# 從設定檔安裝所有 remote skills（給新團隊成員）
skillshare install -p
```

:::caution 不要把專案根目錄安裝進自己
在 project mode 中，若安裝的本地路徑解析後就是專案根目錄本身（例如 `skillshare install ./ -p`），該操作會被拒絕 — 把根目錄複製進它自己的 `.skillshare/skills/` 子樹會遞迴進入目的地。請改為指向特定的 skill 子目錄：

```bash
skillshare install ./my-skill -p
```

這個防護同時適用於 CLI 與 Web UI（[`skillshare ui`](./ui.md)）。
:::

### 差異之處

| | Global | Project (`-p`) |
|---|---|---|
| 目的地 | `~/.config/skillshare/skills/` | `.skillshare/skills/` |
| `--track` | 支援 | 支援 |
| 設定檔更新 | 自動協調 `config.yaml` 的 `skills:` | 自動協調 `.skillshare/config.yaml` 的 `skills:` |
| 無參數 install | 安裝設定檔中列出的所有 skills | 安裝設定檔中列出的所有 skills |

從另一個 source 或分支重新安裝同一個 skill 時（解除安裝之後，或用 `--force` 覆蓋現有副本），它在 `.skillshare/config.yaml` 的項目和 `skills.lock.json` 的 pin 會被換掉，隊友因此會從新的 source 安裝。其他項目不會被這台機器的安裝紀錄改寫。

會變更專案中已安裝 skill 或 agent 的指令會輪流執行：`install -p`、`update`、`uninstall`、`move`、`link`、`unlink`、`trash restore`、從 `search` 安裝、plugin bundle，以及 dashboard 裡的相同操作。前提是每次執行都使用同一個 state 目錄（`XDG_STATE_HOME`），而且在 macOS 上專案路徑的大小寫寫法一致。其中一個正在執行時，另一個最多等待一分鐘（dashboard 為 10 秒）；若對方仍未完成，它會停止，不做任何變更，並顯示 `another skillshare process is still changing this project; retry when it finishes`。（`plugin update --all` 會先更新原生 plugin，只有 bundle 需要等待。）停在提示的指令也會占用該專案，因此請回答或取消提示，讓另一個繼續。只有當 `.skillshare/config.yaml` 不存在且被 Git 忽略（`init -p --config local`）時，`--dry-run` 才會等待，因為此時它會寫入新的檔案。如果無法使用 state 目錄（無法寫入，例如沒有家目錄的 CI 使用者；或不是絕對路徑），指令會直接進行、不會等待，並顯示警告（使用 `--json` 時，`install` 放在 `warnings`，其他指令輸出到 stderr；dashboard 寫入自己的 log，垃圾桶畫面則不顯示）：在這種環境請一次只執行一個指令。

**Project mode 中的 tracked repos** 運作方式與 global 相同 — repo 會保留 `.git` 進行 clone，並加入 `.skillshare/.gitignore`（預設也會忽略 `.skillshare/logs/`、`.skillshare/trash/`、`.skillshare/backups/` 與 `.metadata.json` 檔案）。`tracked: true` 旗標會自動記錄到 `.skillshare/config.yaml`：

```bash
skillshare install github.com/team/skills --track -p
skillshare sync
```

完整指南見 [Project Setup](/docs/how-to/sharing/project-setup)。

## 選項

| 旗標 | 縮寫 | 說明 |
|------|-------|-------------|
| `--name <name>` | | 只安裝一個 skill 時覆寫其安裝名稱 |
| `--into <dir>` | | 安裝到子目錄中（例如 `--into frontend` 或 `--into frontend/react`） |
| `--force` | `-f` | 覆蓋既有 skill；略過 audit 發現項目的阻擋（掃描失敗除外）與跨路徑重複檢查。新版本安裝失敗或被阻擋時，已安裝的 skill 保持不變。如果 skill 的資料夾中包含另一個單獨安裝的 skill，則不會取代它 |
| `--update` | `-u` | 若已存在則更新（git pull 或重新安裝） |
| `--branch <ref>` | `-b` | 要安裝的 git branch、tag 或 commit SHA（預設：remote 的預設分支） |
| `--track` | `-t` | 保留 tracked repos 的 `.git`。不能與 `--all`、`--yes`、`--skill` 或 `--agent` 同時使用。 |
| `--kind <skill\|agent>` | | 限制只安裝一種資源類型 |
| `--agent <names>` | `-a` | 從 repo 或本機資料夾中選擇特定 agents（以逗號分隔） |
| `--skill` | `-s` | 從多 skill repo 或本機資料夾中選擇特定 skills（以逗號分隔；支援 glob patterns，如 `core-*`，以及相對於來源的路徑，如 `skills/pdf`）。不能與 `--all` 或 `--yes` 同時使用。 |
| `--exclude` | | 安裝時跳過特定 skills（以逗號分隔；支援 glob patterns，如 `test-*`） |
| `--all` | | 安裝所有發現的 skills，不顯示選擇提示 |
| `--yes` | `-y` | 自動接受所有提示（適合 CI/CD）。在終端機上仍會詢問 audit findings |
| `--skip-audit` | | 為此次安裝跳過安全 audit |
| `--audit-threshold <t>`, `--threshold <t>` | `-T` | 為此指令覆寫 audit 阻擋門檻（`critical\|high\|medium\|low\|info`；簡寫：`c\|h\|m\|l\|i`，另有 `crit`、`med`） |
| `--audit-verbose` | | 顯示每個 skill 完整的 audit 結果（預設：精簡摘要） |
| `--project` | `-p` | 安裝到專案的 `.skillshare/skills/` |
| `--global` | `-g` | 安裝到全域的 `~/.config/skillshare/skills/` |
| `--dry-run` | `-n` | 只預覽 |
| `--frozen` | | 與 `-p` 一起使用，且不帶 source 參數。任何遠端 skill 與 `.skillshare/skills.lock.json` 不一致，或任何 tracked agent repo 與 `.skillshare/agents.lock.json` 不一致時失敗，且不會寫入這兩個鎖定檔（見[CI 中的 frozen 安裝](#frozen-install)） |
| `--from-command <command>` | | 執行 CLI 的安裝指令來安裝它附帶的 skill，更新時會再執行一次（[CLI 附帶的 skill](#cli-skills)）。用來取代 source 參數 |
| `--json` | | 以非互動式 JSON 輸出；未指定 `--skill`/`--agent` 篩選時全選。覆寫既有 skill 或 agent 需要 `--force`；安全稽核阻擋仍然有效 |

## JSON 輸出

```bash
skillshare install anthropics/skills --json
```

僅使用 JSON 輸出會保留既有的 skill 與 agent。覆寫時請明確加上 `--force`。`skipped` 陣列回報因重複檢查而略過的名稱；其他衝突會傳回 `error` 或列在 `failed` 中。`skills` 陣列僅包含已安裝的名稱。找不到也無法建立專案時（例如在沒有專案的資料夾執行 `install -p --dry-run`），只會輸出 `{"error": "..."}`。

對明確指定、非追蹤的 skill 來源，加上 `--dry-run --json` 可取得 `planned` 陣列，內含 `{name, path}`，不會安裝。對於 Git 來源，dry-run 輸出還會包含 `clone_url`（解析後的 Git 複製 URL），以及在解析到分支或 ref 時包含 `branch`。名稱是 CLI 的安裝名稱；Git 路徑相對於儲存庫根目錄（包含選取的子目錄），本機 skill 則使用 `.`，用 `--skill` 選取時則是它在資料夾中的路徑。會安裝的 agent 也會列出，並帶有 `"kind": "agent"`。清單遵循探索、`.skillignore` 與選取規則；JSON 模式未指定篩選條件時會全選。`skills` 仍只回報已安裝名稱，在 dry-run 中保持空陣列。探索後沒有選取的 skill 時回傳 `planned: []`；追蹤與設定檔安裝不提供此欄位。 既有目的地與跨路徑的重複安裝不會阻擋此唯讀預覽。

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "skills": ["pdf", "commit", "review"],
  "skipped": [],
  "failed": [],
  "duration": "2.345s"
}
```

使用 `--into` 時，會包含 `into` 欄位：

```bash
skillshare install anthropics/skills --json --into frontend
```

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "into": "frontend",
  "skills": ["pdf", "commit"],
  "skipped": [],
  "failed": [],
  "duration": "1.890s"
}
```

對於僅安裝 agent 的情況，JSON 輸出仍會用 `skills` 陣列來回報已安裝的名稱：

```bash
skillshare install github.com/user/agents --kind agent --json
```

```json
{
  "source": "github.com/user/agents",
  "tracked": false,
  "dry_run": false,
  "skills": ["reviewer", "tutor"],
  "skipped": [],
  "failed": [],
  "duration": "1.234s"
}
```

整個安裝失敗時，例如 tracked repo、單一 skill，或來源或 config 裡的所有 skill 都被安全稽核擋下，指令會以非零狀態結束，`error` 欄位列出每個失敗的 skill 及原因。只有部分 skill 失敗時，它們會列在 `failed`，指令以 0 結束。但如果某個 skill 的 `group` 無法容納它（group 是一個 skill、位於某個 skill 內、是一個檔案，或位於 tracked repo 內），從 config 安裝會以非零狀態結束，使用 `--dry-run` 時或其他 skill 已安裝成功時也一樣。從來源安裝時若執行被中斷或無法儲存紀錄，`failed` 也會列出還沒處理到的 skill，指令以非零狀態結束。只要有任何所選 agent 安裝失敗，指令就會以非零狀態結束，`error` 欄位列出每個失敗的 agent，即使 skill 已安裝成功。若要在有稽核發現時仍然安裝，請加上 `--force`。 使用 `--frozen` 時，只要有一個不一致或安裝失敗就以結束碼 1 結束，且即使其他 skill 一致，該 skill 也會列在 `failed` 中。

```json
{
  "source": "github.com/user/evil-skills",
  "tracked": true,
  "dry_run": false,
  "skills": [],
  "skipped": [],
  "failed": [],
  "duration": "0.412s",
  "error": "blocked by security audit (use --force to override)"
}
```

## 重複偵測

skillshare 會自動偵測你即將安裝的東西是否已經存在：

### 同一 repo 重新安裝

如果某個 skill 已存在，且是從**同一個 repo** 安裝的，skillshare 會以警告跳過它，而不是回報失敗：

```bash
skillshare install anthropics/skills/skills/pdf
# ✓ Installed pdf

skillshare install anthropics/skills/skills/pdf
# ⊘ pdf — already installed from same repo
```

用 `--update` 更新，或用 `--force` 覆蓋。

對從 Git 或本機路徑單獨安裝且已記錄檔案雜湊值的技能，`install --update` 會檢查本機修改、新增及刪除的檔案，`--dry-run` 也會檢查。使用 `--force` 捨棄變更前，請先另存檔案。

對 skill 來說，`--update` 只會更新從該 source 安裝的內容。如果要寫入的資料夾（例如用 `--name` 指定）裡是你自己寫的 skill，或來自其他 source 的 skill，安裝會失敗；加上 `--force` 才會覆蓋。如果含有多個 skill 的資料夾裡加入過其他內容，只有不加 `--update` 的 `--force` 才會取代整個資料夾。

只有同一個 repo 中的同一個 skill 會被跳過。如果同一個 repo 的另一個 skill（例如透過 `--name`）要使用同一個資料夾，安裝會像[下文](#conflict-with-different-repo)所述以衝突失敗。

對檢出分支與所記錄分支不同的 tracked repo 使用 `--update` 時，會像 [`update`](./update.md#處理衝突) 一樣拒絕拉取。

對位於[已跟進的 source 連結](../targets/configuration.md#follow_source_links)背後的 tracked repo 使用 `--update` 時，若該 checkout 有未提交的變更，會拒絕拉取。請先 commit 或 stash。

### 跨路徑重複

如果某個 repo 已安裝在某個位置，而你嘗試把它安裝到**不同**位置，skillshare 會阻擋這個操作：

```bash
# 第一次安裝（安裝到子目錄）
skillshare install runkids/feature-radar --into feature-radar

# 之後，忘記了第一次安裝
skillshare install runkids/feature-radar
# ✗ this repo is already installed at skills/feature-radar/scan (and 2 more)
#   Use 'skillshare update' to refresh, or reinstall with --force to allow duplicates
```

這可以防止在不同路徑間發生意外重複。若要有意允許，請用 `--force`。

### 與不同 repo 衝突 {#conflict-with-different-repo}

如果目的地目錄已存在，但是從**不同**的 repo 安裝的，錯誤訊息會包含原本的來源：

```bash
skillshare install owner/repo-b --name my-skill
# ✗ my-skill already exists (installed from https://github.com/owner/repo-a.git). To overwrite, run the same install again with --force ("Force overwrite" in the dashboard). --force replaces everything the install selects and accepts its audit findings; to replace only one, select it with -s <name> instead of --all or --yes.
```

保留 `--name`、`--into` 等其他選項，加上 `--force` 重新執行同一個指令。`--force` 會套用到該指令選取的所有項目，並接受它們的 audit 發現項目。如果只想取代部分 skill，請用 `--skill` 代替 `--all` 或 `--yes`。`--json` 在未指定名稱時也會選取全部項目。使用 `--track` 時，一律取代整個儲存庫。

如果該名稱是一個存放其他 skill 的資料夾，`--force` 會刪除整個資料夾和其中所有 skill。請改用其他名稱（`--name`）或其他資料夾（`--into`）安裝。

### 沒有安裝紀錄的資料夾 {#folder-without-an-install-record}

資料夾可能缺少安裝紀錄，例如儲存紀錄時磁碟已滿。再執行一次同樣的安裝即可：如果資料夾的內容和要安裝的 skill 完全相同，就只補上紀錄，資料夾保持原樣。只要有任何不同（系統自動加入的檔案除外，例如 `.DS_Store`），資料夾會保留，安裝則回報它已存在。

## 常見情境

**預設安裝名稱：** 通常使用 skill 的目錄名稱。如果目錄名稱是通用的 `skill` 或 `skills`，則改用 `SKILL.md` frontmatter 中有效的 `name`，轉為小寫並將空白轉換為連字號（例如 `MinerU Document Extractor` → `mineru-document-extractor`）。名稱缺漏、無效或與其他 skill 名稱衝突時保留目錄名稱。`--name` 可覆寫此預設值。更新保留既有安裝名稱，`--track` 的 repository 命名方式不變。

**以自訂名稱安裝：**
```bash
skillshare install google-gemini/gemini-cli/.../skill-creator --name my-creator
# 安裝為：~/.config/skillshare/skills/my-creator/
```

`--name` 只在 install 解析出單一 skill 時才有效。
在 `--track` 模式下，自訂名稱會以 tracked repo 目錄儲存（自動加上 `_` 前綴），且不得包含路徑分隔符或 `..`。
`--track` 也接受本機路徑，前提是該路徑是 git repository 的根目錄（會像 `file:///path` 一樣被 clone）；其他本機資料夾請不要加 `--track` 安裝。使用 `--track --force` 時，只有在新的 clone 成功後才會取代現有的 tracked repo，因此重新安裝失敗時舊的 repo 會保留；若本機來源（路徑或 `file://` URL）就是該 tracked repo 或位於其中，會被拒絕。從子目錄安裝的 tracked repo 只包含該子目錄；追蹤同一 repository 的另一個子目錄會被拒絕，而不是當作已安裝而略過（參見 [Tracked Repositories](../../understand/tracked-repositories.md#installing-a-tracked-repo)）。

```bash
# ✅ 單一 skill（可行）
skillshare install comeonzhj/Auto-Redbook-Skills --name haha

# ❌ 多個發現的 skills（會出錯）
skillshare install anthropics/skills --name my-skill
```

**強制覆蓋既有項目：**
```bash
skillshare install ~/my-skill --force
```

**更新既有 skill：**
```bash
# 依 skill 名稱（使用已儲存的來源）
skillshare install pdf --update

# 依路徑（位於資料夾中的 skill）
skillshare install tools/docx --update

# 依 source URL
skillshare install anthropics/skills/skills/pdf --update
```

專案模式下，若相對路徑與絕對路徑指向同一本機來源，`--update` 會保留安裝時的別名。請保持 `--into` 目錄不變。

使用 `--update` 時，已安裝 skill 的路徑優先於形式相同的 GitHub 簡寫 `owner/repo`。要從該儲存庫安裝，請使用完整 URL，或加上 `--skill` 或 `--track`。

**安裝到子目錄：**
```bash
# 依類別組織
skillshare install ~/my-skill --into frontend
# → ~/.config/skillshare/skills/frontend/my-skill/

# 多層巢狀
skillshare install anthropics/skills -s pdf --into frontend/react
# → ~/.config/skillshare/skills/frontend/react/pdf/

# sync 之後，target 會顯示扁平化名稱：frontend__my-skill、frontend__react__pdf
```

資料夾策略見 [Organizing Skills](/docs/how-to/daily-tasks/organizing-skills)。

**從特定分支安裝：**
```bash
# 從分支一般安裝
skillshare install github.com/team/skills --branch develop --all

# Track 特定分支
skillshare install github.com/team/skills --track --branch frontend

# 同一 repo、不同分支（用 --name 避免衝突）
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

**釘選到 tag 或 commit SHA（可重現的安裝）：**
```bash
# 釘選到某個 release tag
skillshare install github.com/team/skills --branch v1.2.0 --all

# 釘選到確切的 commit（完整或縮寫 SHA）
skillshare install github.com/team/skills --branch 8f14e45fceea167a5a36dedd4bea2543ce848564 --all
```

網頁 URL 也能用同樣方式釘選：`skillshare install github.com/team/skills/tree/v1.2.0/skills/foo` 會從 tag `v1.2.0` 安裝。GitLab（`-/tree/<ref>/`）與 Bitbucket（`src/<ref>/`）的 URL 也適用。包含 `/` 的 branch 名稱，例如 `tree/feature/x/skills/foo`，會與 remote 的 branch 和 tag 比對。remote 已經沒有的 ref，例如 branch 改名為 `main` 之後的 `tree/master/`，會讓安裝失敗，而不會退回預設 branch。GitHub 用來表示預設 branch 的 `tree/HEAD/` 連結，會從 remote 的預設 branch 安裝。明確指定的 `--branch` 會覆蓋 URL 中的 ref。

在 project 中，你通常不需要這麼做：`.skillshare/skills.lock.json` 已經把每個遠端 skill 釘選到它安裝時的 commit，而 `skillshare update` 會移動這個釘選。詳見 [Lockfile](/docs/understand/project-skills#lockfile)。

釘選的 ref 會存在 skill metadata 中，因此 `skillshare update` 會重新安裝同一個版本，`skillshare check` 對 SHA 釘選會直接回報已是最新，不會連線 remote。`--track` 必須是 branch：tag 或 commit SHA 會讓 clone 處於 detached 狀態，`skillshare update` 沒有東西可以 pull，因此安裝會被拒絕。

**安裝團隊 repo（tracked）：**
```bash
skillshare install addyosmani/web-quality-skills --track --name team-skills
```

```text
$ skillshare install addyosmani/web-quality-skills --track --name team-skills
✓ Source    github.com/addyosmani/web-quality-skills
  Found     6 skills
  Skills    accessibility, best-practices, core-web-vitals, performance, seo, web-quality-audit
! Audit     63 findings: HIGH=1, MEDIUM=1, LOW=60, INFO=1 — findings detected, but none at/above block threshold (CRITICAL) · risk CRITICAL (100/100)
✓ Install   _team-skills → ~/.config/skillshare/skills/_team-skills · 1.9s

Next
  skillshare sync                 link them into your targets
  skillshare update _team-skills  update this repo later
```

## 私有 Repositories {#private-repositories}

### SSH（建議）

SSH 是最簡單的方式 — 只要你的 SSH key 已設定好，就能直接運作：

```bash
skillshare install git@github.com:org/private-skills.git --track
skillshare install git@gitlab.com:org/skills.git --track
skillshare install git@bitbucket.org:team/skills.git --track
skillshare install git@ssh.dev.azure.com:v3/org/project/skills --track

# 含子目錄
skillshare install git@github.com:org/skills.git//frontend-react
```

### 帶 Token 的 HTTPS

設定對應的環境變數並使用一般的 HTTPS URL。skillshare 會自動偵測 token 並在 clone 時注入：

```bash
export GITHUB_TOKEN=ghp_your_token
skillshare install https://github.com/org/private-skills.git --track
```

| 平台 | 環境變數 | Token 類型 |
|----------|---------|------------|
| `github.com` | `GITHUB_TOKEN` | Personal access token（`repo` scope） |
| `gitlab.com` | `GITLAB_TOKEN` | Personal access 或 CI job token |
| Bitbucket | `BITBUCKET_TOKEN` | Repository token，或 app password（搭配 `BITBUCKET_USERNAME`） |
| Azure DevOps | `AZURE_DEVOPS_TOKEN` | Personal Access Token（Code: Read scope） |
| 任何主機 | `SKILLSHARE_GIT_TOKEN` | 通用後備方案 |

平台權杖僅傳送至使用 HTTPS 預設連接埠（或 443）的 `github.com`、`gitlab.com`、`bitbucket.org`、`dev.azure.com`、`*.visualstudio.com`、`gitea.com` 和 `cnb.cool`。自架 Gitea/CNB 即使名稱包含平台名，也必須在 `gitea_hosts`/`cnb_hosts` 中設定完整相符的主機名稱。自架 GitHub/GitLab 等主機應使用依主機設定的 Git credential helper，或僅為目標呼叫設定 `SKILLSHARE_GIT_TOKEN`。此通用 fallback 可傳送給**任何 HTTPS 來源**；類似平台的名稱不會授權傳送平台權杖。

平台專屬的變數優先於 `SKILLSHARE_GIT_TOKEN`。

token 會透過限定於 URL 主機與連接埠的 credential helper 傳給 git，因此不會出現在 `ps` 輸出等行程參數中。token 套用於某個主機與連接埠期間，git 不會向你自己的 credential helper 或鑰匙圈查詢該位址，也不會在其中儲存任何內容。

不要把 token 寫在 URL 裡。專案的 `config.yaml` 與 `skills.lock.json`，以及 [`hub index`](./hub.md) 產生的索引，都不會寫入來源 URL 的登入資料，因此隊友需要自己有該 repo 的存取權限。用登入資料安裝的那台機器會保留它供更新使用：存在安裝記錄（`.metadata.json`），以及 tracked repo 的 clone 裡；`skillshare push` 會攜帶 global 的記錄。v0.38.10 及更早的版本也會把登入資料寫進專案檔案和索引。重新執行 `hub index` 即可得到乾淨的索引。更新與 `install -p` 不會改動專案中已含有登入資料的項目，因為隊友可能靠它安裝：[`skillshare doctor -p`](./doctor.md) 會列出這些項目。請從兩個檔案的 URL 中移除；已經 commit 的 token 請一併撤銷。用它安裝過的機器會繼續使用它，直到你以不含登入資料的 URL，加上與原本相同的選項（例如 `--track`、`--into`）和 `--force`，重新安裝一次；`--force` 會捨棄本機修改。

官方 token 文件：
- GitHub：[Managing your personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)
- GitLab：[Token overview](https://docs.gitlab.com/security/tokens/)
- Bitbucket：[Access tokens](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)
- Azure DevOps：[Use Personal Access Tokens](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

若使用 Bitbucket app password，也要設定你的使用者名稱：

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### CI/CD 範例

**GitHub Actions：**

```yaml
- name: Install shared skills
  env:
    GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
  run: skillshare install https://github.com/org/skills.git --track
```

**GitLab CI：**

```yaml
install-skills:
  script:
    - skillshare install https://gitlab.com/org/skills.git --track
  variables:
    GITLAB_TOKEN: $CI_JOB_TOKEN
```

**Bitbucket Pipelines：**

```yaml
- step:
    name: Install shared skills
    script:
      - skillshare install https://bitbucket.org/team/skills.git --track
    env:
      BITBUCKET_USERNAME: $BITBUCKET_USERNAME   # for app passwords
      BITBUCKET_TOKEN: $BITBUCKET_TOKEN
```

**Azure Pipelines：**

```yaml
- script: skillshare install https://dev.azure.com/org/project/_git/skills --track
  env:
    AZURE_DEVOPS_TOKEN: $(System.AccessToken)
```

## 安全性掃描

每個 skill 在安裝時都會自動掃描安全威脅：

- 達到或超過阻擋門檻的發現會**阻擋安裝**。門檻取 `audit.block_threshold`，未設定時取 `audit.profile` 的等級，兩者都沒有則為 `CRITICAL`；專案中未設定的項目沿用全域 config。在終端機中會先詢問你：見[互動式確認](#interactive-confirmation)
- 如果掃描無法執行（例如 `audit-rules.yaml` 含有無效的 regex），安裝會被阻擋並移除。`--force` 無法覆寫；請修正原因或使用 `--skip-audit`
- 較低等級的發現會以警告顯示，並包含風險分數的說明
- `audit.block_threshold` 只控制阻擋等級；它**不會**停用掃描
- 沒有設定開關能永久跳過 audit；需要時請針對單次指令使用 `--skip-audit`
- 你可以用 `--audit-threshold`、`--threshold` 或 `-T` 針對單次指令覆寫門檻

門檻設定範例：

```yaml
audit:
  block_threshold: HIGH
```

```bash
# 被阻擋 — 偵測到 critical 威脅
skillshare install evil-skill
# → Installation blocked at active threshold. Use --force to override.

# 儘管有警告仍強制安裝
skillshare install suspicious-skill --force

# 完全跳過掃描（請謹慎使用）
skillshare install suspicious-skill --skip-audit

# 逐指令覆寫門檻（意思相同）
skillshare install suspicious-skill --audit-threshold high
skillshare install suspicious-skill --threshold high
skillshare install suspicious-skill -T h
```

用 `--force` 覆寫由發現項目造成的阻擋決定，或用 `--skip-audit` 完全略過掃描。掃描細節見 [audit](/docs/reference/commands/audit)。

### 互動式確認 {#interactive-confirmation}

在終端機中，發現項目達到門檻的 skill 或 agent 不會被直接阻擋。`install` 會列出發現項目並詢問，預設為 **No**。這適用於 `--all` 或多個 skill 安裝中的每個 skill，也適用於依設定檔進行的安裝：

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Destructive command in a shell snippet (SKILL.md:12)
? Install anyway?   Yes   No
```

- **Yes** 會安裝該 skill，並像 `--force` 一樣把已接受的發現項目記錄在 `.metadata.json` 中，因此之後的 `skillshare update` 不會再因這些發現項目而阻擋
- **No** 會輸出 `Cancelled. Nothing was installed.`，且不寫入任何內容。已安裝的 skill 保持不變。指令會將其回報為被安全 audit 阻擋，並以非零狀態碼結束

沒有終端機時，以及使用 `--json` 時，不會詢問任何事：安裝會被阻擋，指令如以往以非零狀態碼結束。`--force` 與 `--skip-audit` 的意義不變。無法執行的掃描不會提供確認選項。`--yes` 只會選取所有 skill，不會回答這個詢問。以 `--track` 安裝的 tracked 儲存庫不會詢問；除非使用 `--force`，否則仍會被阻擋。移到 lock 檔所固定 commit 的 checkout 也會以同樣方式詢問，但使用 `--frozen` 時一律不會詢問。

Install 的決定使用**發現的嚴重程度 vs 門檻**。風險分數／標籤僅作為情境參考，本身不會阻擋安裝。預設情況下，audit 的發現會以精簡摘要顯示（依嚴重程度與訊息分組）。用 `--audit-verbose` 可查看完整清單。

### Tracked Repo Audit Gate（`--track`）

Tracked repos 使用相同的門檻模型，但掃描範圍與失敗處理更嚴格：

- 全新的 `--track` 安裝會掃描**整個 clone 的 repository**（而不只是一個 skill 資料夾）
- 達到或超過門檻的發現會阻擋安裝，除非使用 `--force`
- 掃描無法執行時同樣會阻擋安裝，即使使用 `--force`
- 若全新安裝被阻擋，skillshare 會自動從 source 中移除已 clone 的 repo
- 若自動清理失敗，install 會回傳明確錯誤，並告知你需要手動移除該路徑

透過 install 更新 tracked repo（`skillshare install <repo> --track --update`）時，使用相同的隔離候選稽核流程：

- 在暫存 checkout 中拉取與稽核，不修改正式 source 目錄
- 拒絕候選或掃描出錯時，正式 checkout 與 metadata 保持不變
- 核准後發布已稽核的確切 commit，不再從上游拉取
- `--force` 可覆寫發現項目，但不能覆寫掃描錯誤

### `--force` vs `--skip-audit`

兩者都能解除安裝阻擋，但作用不同：

| 旗標 | Audit 執行狀況 | 發生什麼事 |
|------|------------------|--------------|
| `--force` | Audit 仍會執行 | 發現仍會產生／記錄；即使達到門檻，安裝仍會繼續 |
| `--skip-audit` | Audit 被跳過 | 這次安裝完全不執行掃描 |

建議用法：

- 若你仍想看到掃描發現，優先使用 `--force`。
- 只有在你確實需要略過掃描時才使用 `--skip-audit`。
- 如果兩者同時設定，實務上 `--skip-audit` 優先（掃描會被跳過）。

## 排除 Skills {#excluding-skills}

### `--exclude` 旗標

從多 skill repo 安裝時跳過特定 skills。同時支援精確名稱與 **glob patterns**：

```bash
# 安裝除了特定 skills 以外的全部
skillshare install anthropics/skills --all --exclude cli-sentry,delayed-command

# 用 glob pattern 排除
skillshare install anthropics/skills --all --exclude "test-*"

# 也適用於 -y
skillshare install org/skills -y --exclude internal-tool

# 與 --skill 組合做精細控制
skillshare install org/skills -s pdf,commit,docs --exclude docs
```

排除 skills 時，會顯示訊息說明跳過了哪些：`Excluded 2 skills: cli-sentry, delayed-command`。

`--exclude` 只接受名稱，不接受路徑。如果有名為 `b[2]` 和 `b2` 的 skill，`--exclude "b[2]"` 只會跳過 `b[2]`：完全相同的名稱優先於模式。

:::note 需要多 skill discovery
`--exclude` 只在從包含多個 skills 的 **git repo**，或加了 `--skill` 的本機資料夾安裝時才有效。它可以搭配 `--all`、`--yes`、`--skill` 以及互動式選擇模式使用。對於直接安裝（整個安裝的本機資料夾，或單一 skill 的 git URL），`--exclude` 不適用 — 若指定了會顯示警告。
:::

### .skillignore {#skillignore}

Repository 維護者可以在 repo 根目錄建立 `.skillignore` 檔案，把 skills 從 discovery 中隱藏。從該 repo 安裝的使用者永遠不會在選擇提示中看到這些 skills。

```text title=".skillignore"
# Internal tooling — not for public use
validation-scripts
scaffold-template

# Exclude all test/eval skills
prompt-eval-*

# Exclude an entire group directory
internal-tools
```

**實際案例** — [`runkids/my-skills`](https://github.com/runkids/my-skills) 使用 `.skillignore` 排除非 skill 目錄與內部工具：

```text title=".skillignore"
skillshare
feature-radar
```

搭配 `--exclude`，使用者可以進一步縮小選擇範圍：

```bash
skillshare install runkids/my-skills --exclude seo
```

**格式** — 使用 [gitignore 語法](https://git-scm.com/docs/gitignore)：

| Pattern | 範例 | 行為 |
|---------|---------|----------|
| 精確名稱 | `validation-scripts` | 比對該路徑的 skill |
| 群組比對 | `feature-radar` | 比對 `feature-radar/` 下的**所有** skills |
| 精確路徑 | `feature-radar/feature-radar` | 只比對該特定 skill |
| `*` 萬用字元 | `prompt-eval-*` | 比對單一片段（不會跨越 `/`） |
| `**` | `**/temp` | 比對任意目錄深度 |
| `?` | `?.md` | 比對單一字元 |
| `[abc]` | `[Tt]est` | 字元類別 |
| `!pattern` | `!important` | 否定 — 取消先前已比對到的 skill |
| `/pattern` | `/root-only` | 錨定於 `.skillignore` 所在位置 |
| `pattern/` | `build/` | 僅比對目錄 |
| `\#`、`\!` | `\#file` | 轉義的字面字元 |

以 `#` 開頭的行是註解。空白行會被忽略。

**建議使用情境：**
- 發布多 skill repository，同時隱藏內部工具或開發中的 skills
- 在 monorepo 中依群組組織 skill 目錄，並排除整個群組（例如 `internal-tools`）
- 強制維護者層級的可見性規則，讓所有安裝者永遠無法發現某些 skills

**不適用情境：**
- 直接安裝本地路徑（這些會跳過 discovery）
- 單一 skill 的直接安裝（與 `--exclude` 類似，直接安裝路徑會忽略它）

`.skillignore` 是在 git repo discovery 過程中套用的，因此會影響所有基於 discovery 的安裝路徑：`--all`、`--skill`、`--yes` 與互動式選擇。它**不會**套用到直接的本地路徑安裝（這些完全跳過 discovery）。

:::tip .skillignore 的作用範圍
**Repo 層級**的 `.skillignore`（位於 repository 根目錄）控制使用者從你的 repo 安裝時，哪些 skills 是可被發現的。安裝後，tracked repos 會保留它們的 `.skillignore` — `doctor`、`status`、`list`、`sync`、`audit`、`diff` 與 `check` 也都會遵循它。

**Source 根層級**的 `.skillignore`（`~/.config/skillshare/skills/.skillignore`）會全域套用到所有 skills — 不論是否為 tracked。可用它暫時靜音某些 skills 或排除特定 pattern（例如 `draft-*`），而不需要解除安裝。
:::

### `.skillignore` vs `--exclude`

| | `.skillignore` | `--exclude` |
|---|---|---|
| **由誰控制** | Repo 維護者 | 安裝的使用者 |
| **存放位置** | repo 根目錄的 `.skillignore` | CLI 旗標 |
| **何時套用** | Discovery 期間（選擇之前） | Discovery 之後（提示之前） |
| **範圍** | 所有從此 repo 安裝的使用者 | 僅此次安裝 |
| **需求** | 有多個 skills 的 git repo，或使用 `-s` 的本機資料夾 | 有多個 skills 的 git repo，或使用 `-s` 的本機資料夾 |

## Agent 支援

安裝 repository 時，skillshare 會自動偵測 agents（獨立的 `.md` 檔案）與 skills 並存：

- 如果 repo 包含 `agents/` 目錄，其中的 `.md` 檔案會被發現為 agent 候選項
- 如果 repo 同時有 `skills/` 與 `agents/`，兩者都會被安裝
- 如果 repo 根目錄只有零散的 `.md` 檔案（沒有 `SKILL.md`），會被視為 agents

### 明確的 agent 旗標

```bash
# 只從 repo 安裝 agents
skillshare install github.com/user/repo --kind agent

# 依名稱安裝特定 agents（-a 簡寫）
skillshare install github.com/user/repo -a tutor,reviewer

# 用檔案路徑安裝單一 agent
skillshare install github.com/user/repo/agents/tutor.md

# 與 project mode 組合
skillshare install github.com/user/repo --kind agent -p
```

`-a <name>` 旗標是 skills 中 `-s <name>` 的 agent 對應版本。Agents 會安裝到 `~/.config/skillshare/agents/`（global）或 `.skillshare/agents/`（project）。完整概念見 [Agents](/docs/understand/agents)。

指向單一 agent 檔案的路徑只會安裝那個 agent，記錄的 source 與 `-a` 相同，之後的更新會讀取檔案所在的目錄。這種寫法不能搭配 `--track`。

對本機資料夾，只要說明要取什麼，也會用同樣的方式搜尋：加上 `-s <names>`、`-a <names>` 或 `--kind agent`，就只安裝這些內容。都不加時，整個資料夾會當成一個 skill 安裝，加 `--all` 也一樣。若要追蹤本機 git repository 中的 agents，請先 commit，再對 repository 的根目錄使用 `--track --kind agent`；沒有 agents 的 repository 會被拒絕。

### 在混合 repo 中界定 skills 與 agents 的範圍

當 repo 同時包含 skills 與 agents 時，篩選旗標會精確控制安裝的內容：

| 旗標 | 安裝的內容 |
|-------|---------------------|
| _(無)_ | 所有 skills 與所有 agents |
| `--all` / `--yes` | 所有 skills 與所有 agents |
| `-s <names>` | 只有指定的 skills — **不含 agents** |
| `-s <names> -a <names>` | 指定的 skills 與指定的 agents |
| `-a <names>` | 只有指定的 agents |
| `--kind agent` | 只有 agents — **不含 skills** |

```bash
# 從混合 repo 只安裝一個 skill — 不會拉入 agents
skillshare install github.com/user/repo -s pdf

# 一起安裝一個 skill 與一個 agent
skillshare install github.com/user/repo -s pdf -a tutor
```

未知的 `-a` 名稱會在一開始就讓整個指令失敗 — 在任何 skill 被安裝之前 — 因此自動化流程永遠不會看到安裝到一半的狀態。

## 安裝之後

務必執行 sync 以分發到 targets：

```bash
skillshare install anthropics/skills/skills/pdf
skillshare sync  # ← 別忘了！
```

## 另見

- [list](/docs/reference/commands/list) — 查看已安裝的 skills
- [update](/docs/reference/commands/update) — 更新 skills 或 tracked repos
- [upgrade](/docs/reference/commands/upgrade) — 升級 CLI 與內建 skill
- [uninstall](/docs/reference/commands/uninstall) — 移除 skills
- [sync](/docs/reference/commands/sync) — 把 skills 同步到 targets
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) — 用 tracked repos 進行組織共享
