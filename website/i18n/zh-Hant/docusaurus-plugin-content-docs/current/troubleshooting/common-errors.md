---
sidebar_position: 2
---

# 常見錯誤

錯誤訊息與其解決方法。

## 設定錯誤

### `config not found: run 'skillshare init' first`

**原因：** 沒有設定檔存在。

**解決方法：**
```bash
skillshare init
```

如果想要自訂路徑，加上 `--source`：
```bash
skillshare init --source ~/my-skills
```

---

### `relative source folder in <config.yaml> (...)` {#relative-source-folder}

**原因：** 全域 `config.yaml` 裡有來源資料夾是相對路徑。在不同資料夾執行 `skillshare` 時，它會指向不同的位置，甚至是另一個 repository 的 `skills/`。v0.38.9 以前的 `init --source ./skills` 會存下這種路徑，agents 資料夾也是。在你改好之前，`sync`、`install` 等會用到來源資料夾的指令都會停止，dashboard 也無法啟動。

**解決方法：** 打開訊息指出的檔案，把列出的每個路徑改成絕對路徑，或以 `~/` 開頭的路徑。原本的相對路徑，是從當初執行 `init` 的資料夾算起。改好後執行 `skillshare sync`。

使用 `symlink` 模式時，`sync` 可能仍會失敗並顯示 `too many levels of symbolic links`。請刪除訊息指出的連結（例如 `~/.claude/skills`），再同步一次。

```yaml
# 錯誤：取決於目前所在的資料夾
sources:
  skills: ./skills
  agents: agents

# 正確
sources:
  skills: ~/dotfiles/skills
  agents: ~/dotfiles/agents
```

---

### `failed to load project config: ...`

**原因：** `.skillshare/config.yaml` 存在，但無法解析（YAML 格式錯誤、型別錯誤等）。有變更行為的指令（`uninstall`、`new`、`enable`/`disable`、`check`）在此狀態下會拒絕執行，以避免在你設定了自訂 `sources` 時，意外動到預設的 `.skillshare/skills/` 目錄。

**解決方法：** 修正 YAML 後重新執行指令。常見問題：

```yaml
# 錯誤 — targets 必須是清單
targets: {}

# 正確
targets: []
```

```yaml
# 錯誤 — skills 必須是清單
skills: my-skill

# 正確
skills:
  - name: my-skill
    source: github.com/org/my-skill
```

用任何 YAML linter 驗證檔案，或如果有備份，可暫時從 `.skillshare/backups/` 還原。

---

### `target "<name>": skills target path X overlaps skills source Y`

**原因：** 你的 `sources.skills` 解析出的目錄，與某個 Target 的 Skill 路徑相同（或其中一個包含另一個）。例如，將 `sources.skills: .claude/skills` 與 `claude` Target 一起設定 — 兩者都指向 `.claude/skills/`。若沒有這個防護機制，`sync --force` 會把 Source 當成 Target 目錄，進而刪除其內容。

**解決方法：** 選擇一個不會與任何 Target 重疊的 Source 路徑。常見的安全選擇：

```yaml
# 與專案文件放在一起
sources:
  skills: ./docs/skills

# 保持在 .skillshare/ 下（預設 — 完全移除 sources 這個 key）
```

同樣的檢查也適用於 `sources.agents` 與 Agent Target 路徑之間。

---

### `target folder X is the same folder as the source Y`

**原因：** Target 資料夾和 Source 在磁碟上是同一個資料夾，通常是因為 Source 是指向它的 symlink。取代其中的項目會刪掉唯一的一份，所以 `sync` 會在更動該 Target 之前停下，加上 `--force` 或 `--dry-run` 也一樣。在 symlink 模式下，其中一個資料夾位於另一個裡面時也會停下（`target folder X overlaps the source Y`）。這項檢查涵蓋 Skill、Agent 和 Extras，全域與專案模式都適用。

**解決方法：** 讓 Source 有自己的資料夾：把 Source 的連結換成真正的資料夾，再把檔案移進去。如果想讓工具照原樣讀取它的資料夾，請改用 `skillshare target remove <name>` 移除該 Target；Extras 則用 `skillshare extras remove <name>`。

`target entry X holds the source of that skill` 和 `target file X is the same file as the source Y` 是同一個問題，只是發生在單一 Skill 或單一檔案。

---

### `source entry X links into the target folder Y`

**原因：** 在 symlink 模式下，`sync` 會把整個 Target 資料夾換成指向 Source 的連結。Source 裡有個項目是連結，指向該資料夾裡的內容，那些檔案會跟著被刪除。

**解決方法：** 把 Source 裡的連結換成它指向的檔案，或讓該 Target 改用 `merge` 或 `copy` 模式。

使用 extension 時出現的 `X is the source file itself, which the converted file would overwrite` 解法相同：把連結換成真正的檔案。如果 Target 資料夾本身就是連結，請刪除那個連結。

---

## Target 錯誤

### `invalid path: path does not exist`

**原因：** Skill 目錄尚不存在。

**解決方法：**
```bash
mkdir -p ~/.myapp/skills
skillshare target add myapp ~/.myapp/skills
```

### `path doesn't end with 'skills' or 'skill'`

**原因：** 提醒路徑不符合慣例。

**解決方法：** 這只是警告，不是錯誤。如果路徑是故意這樣設定，可以繼續，或修正它：
```bash
skillshare target add myapp ~/.myapp/skills  # 建議做法
```

### 目標目錄中已有檔案

**原因：** Target 已有可能被覆寫的既有檔案。

**解決方法：**
```bash
skillshare backup
skillshare sync
```

---

## Sync 錯誤

### `deleting a symlinked target removed source files`

**原因：** 你在 symlink 模式下對某個 Target 執行了 `rm -rf`。

**解決方法：**
```bash
# 如果已初始化 git
cd ~/.config/skillshare/skills
git checkout -- .
```

`skillshare restore` 無法找回這些檔案：它寫入的是 target 資料夾而不是 source，而 symlink 模式的 Target 只是一個連結，所以 `backup` 不會為它儲存任何內容。只有 Git 能保護 source 免於這種刪除；trash 保留的是 skillshare 自己移除的內容（例如 `uninstall` 或 `update --prune`），不包括手動或透過連結刪除的內容。

**預防方法：** 使用 `skillshare target remove` 而非手動刪除。

### `sync` 一直顯示相同的變更 {#sync-keeps-showing-the-same-changes}

**原因：** 兩個 Target 把 Skill 同步到同一個資料夾，但 `include` 或 `exclude` filters、`mode` 或 `target_naming` 不同（兩個 target 都用 `symlink` 模式時，會直接連結整個資料夾，篩選與命名都不影響）。每次同步都會照其中一個 Target 的設定重寫資料夾，抵銷另一個 Target 的結果（加入或移除被過濾的 Skill、改名，或在連結與複本之間切換），所以資料夾永遠不會穩定下來。`sync` 會指出是哪兩個 Target：

```
! codex and universal sync skills to ~/.agents/skills with different settings, so each sync undoes the other
  keep one: skillshare target codex --skills=false
```

**解決方法：** 讓其中一個 Target 負責寫入這個資料夾，並關閉另一個 Target 的 Skill 同步。它的 agents、MCP servers 與 instructions 仍由 skillshare 管理，而且該工具仍會讀取共用資料夾中的 Skill：

```bash
skillshare target codex --skills=false --dry-run
skillshare target codex --skills=false
```

在 dashboard 中，**Sync** 頁面會顯示相同的警告，並附上一個按鈕，可停止該 Target 的 Skill 同步。讓兩個 Target 使用相同的 filters、mode 與 target naming 也可以解決。

如果其中一個是未宣告 skills 的已登錄專案的 target，它不寫入任何內容，但每次 sync 仍會 prune 該資料夾，因此 `sync` 會改為說明這點，解決方法是停止其他 target：

```
! app@claude syncs no skills to ~/work/app/.claude/skills, so each sync prunes what mine links there
  keep one: skillshare target mine --skills=false
```

已登錄專案的 target（`<project>@<tool>`）沒有單獨的 skills 開關，因為專案的 skills 設定作用於它的所有 target。此時指令只會把該工具從專案中移除：`skillshare project edit <root> --target <其餘工具>`；若它是專案唯一的 target，則為 `skillshare project edit <root> --no-skills`。

### `sync seems stuck or slow`

**原因：** Skill 目錄中有大型檔案。

**解決方法：** 新增忽略樣式：
```yaml
# ~/.config/skillshare/config.yaml
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
```

### `no space left on device` / `ENOSPC`（同步期間）

**原因：** 有東西正在佔滿磁碟空間。先檢查備份目錄，再檢查你的 Source。

**解決方法：**
```bash
df -h ~                                     # 確認磁碟已滿
du -sh ~/.local/share/skillshare/backups    # 備份用量
du -sh ~/.config/skillshare/skills          # Source 用量
```

如果備份很大，把它們清掉 — 保留策略會在每次 `sync` 之後自動執行，但在那之前累積出來的目錄可以按需求清除：

```bash
skillshare backup --cleanup --dry-run   # 預覽
skillshare backup --cleanup
```

如果磁碟被固定在 100% 使用率，`rm` 可能會因「Permission denied」而失敗，直到釋放出一點空間為止。先刪除一個大檔案，再進行清理。

如果是 **Source** 很大，代表這些產出物就在你的 Skill 裡面。備份不會複製它們（symlink 的 Skill 會被跳過），但每個以 copy 模式運作的 Target 都會複製。把 runtime 快取、模型權重、瀏覽器 profile 移到 Skill 樹狀結構之外，或用 `ignore:` 排除它們。

備份範圍與 `.gitignore` 及 `ignore:` 的差異，請參閱[備份與磁碟空間](/docs/reference/commands/backup#backups--disk-space)。

---

### `the managed block of <source> in <target> was edited by hand`

先把要保留的修改複製到來源檔，再從目標檔移除整個區塊（含首尾標記），然後重新同步。

## Extras 錯誤 {#extras-errors}

這些錯誤來自 `prepend` 或 `append` 模式的單一檔案 extra，這兩種模式把 source 的內容放在 target 檔案的受管理區塊中。參見[單一檔案 extra](/docs/reference/commands/extras#single-file-extras)。

### `the managed block of <source> in <target> was edited by hand`

**原因：** 區塊標記之間的文字與 skillshare 寫入的內容不再一致。在 `prepend` 和 `append` 模式下，sync 會停止，而不是覆寫你的修改。如果 target 是 symlink，切換到其他模式後 sync 也會停止，因為備份只能儲存連結本身。

**解決方法：** 要保留修改，請把它複製到 source 檔案。然後從 target 中移除整個區塊（包含兩個標記），再 sync 一次。這個做法在所有模式下都適用。

對於 target 處於 `prepend` 或 `append` 模式的共用 `AGENTS.md`，儀表板的 **AGENTS.md** 分頁可以代你處理：**採用修改** 會把修改寫入共用檔案，**還原** 則捨棄它（在專案中為 **把區塊收進 …** 和 **用 … 重寫區塊**）。如果你已經用 CLI 或在 config 中切換了模式，請先用同樣的方式切換回來：

```bash
skillshare extras <name> --mode append --target <path>   # 或 prepend
```

### `<target> has a damaged managed block`

**原因：** 某個區塊標記被手動刪除或改過，例如結束標記 `<!-- /skillshare:extra -->` 被刪掉了。skillshare 無法分辨區塊和你自己的內容，因此該 target 的 sync、模式切換和還原都會停止。

**解決方法：** 把缺少的標記補回去，或刪除整個區塊（包含開始標記），然後再 sync 一次。

### `<target> ends inside an open code fence`

**原因：** target 檔案結束在一個未關閉的 Markdown 程式碼區塊裡（有一行 ```` ``` ```` 沒有配對）。接在後面的區塊會被當成程式碼。

**解決方法：** 關閉 target 檔案中的程式碼區塊，或對該 target 使用 `prepend`。

### `<source> has lines that read as skillshare block markers`

**原因：** source 檔案中有一行看起來像區塊標記，例如程式碼區塊外的 `<!-- /skillshare:extra -->`。寫進區塊後，它會讓區塊提早結束。

**解決方法：** 把範例放進圍欄程式碼區塊，或修改那一行。

---

## Git 錯誤

### `Could not read from remote repository`

**原因：** SSH 金鑰未設定，或 remote URL 錯誤。

**解決方法：**
```bash
# 檢查 SSH 存取
ssh -T git@github.com

# 如果沒有設定 SSH，改用 HTTPS
git -C ~/.config/skillshare/skills remote set-url origin https://github.com/you/my-skills.git

# 或設定 SSH 金鑰
ssh-keygen -t ed25519 -C "you@example.com"
# 然後把公開金鑰加到 GitHub → Settings → SSH keys
```

### `Remote may have newer changes`

**原因：** Remote 儲存庫領先於本地。

**解決方法：**
```bash
skillshare pull   # 先取得 remote 的變更
skillshare push   # 現在可以 push 了
```

### `local changes must be pushed or stashed before pulling`

來源儲存庫有尚未提交的變更。確認內容後執行 `skillshare push`，再重試 `skillshare pull`。若只想保留在本機，請在 CLI 顯示的儲存庫執行 `git stash -u`，拉取後在同一儲存庫執行 `git stash pop`。

### `pull stopped: this machine and the remote both changed ...`

**原因：** 同一個檔案在兩台機器上被編輯過。`pull` 已復原 merge，所以 repository 沒有變動。只有 `.metadata.json` 衝突時不會出現這個錯誤，那類衝突會自動解決。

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

### `Git had no identity`

**原因：** `skillshare init` 建立 source repo 時，git 沒有 `user.name` / `user.email`。skillshare 把備援值（`skillshare@local`）寫進該 repo 自己的設定，讓 commit 能正常進行。repo 的設定優先於 `git config --global`，所以之後設定 global 身分並不會取代它。

你自己建立的 repo 不會被改動：skillshare 只在那一次初始 commit 使用備援值。

**解決方法：** 在該 repo 設定你的身分（路徑以訊息印出的為準，以下是預設值）：
```bash
git -C ~/.config/skillshare/skills config user.name "Your Name"
git -C ~/.config/skillshare/skills config user.email "you@example.com"
```

或移除 repo 內的設定，改用 global 身分：`git -C ~/.config/skillshare/skills config --unset user.name`（`user.email` 同理）。

### `Git root mismatch`

**原因：** `config.yaml` 中的 `git_root` 指向一個沒有 git 儲存庫的 scope 目錄，但另一個 scope 目錄卻有。這會發生在你編輯 `config.yaml` 中的 `git_root` 時，或是你對一個已經位於另一個儲存庫之內的目錄（例如既有儲存庫在 `root` 時的 `skills`）執行 `skillshare init --git-root <scope>` 時：該指令不會在其中建立新的儲存庫。切換 scope 的意思是「開始為另一個目錄建立版本控制」，而不是「搬移既有的歷史紀錄」。詳見 [`git_root`](/docs/reference/targets/configuration#git-root)。

**解決方法：** 把 `git_root` 改回去以保留歷史紀錄，或開始一個全新的儲存庫：
```bash
# 繼續使用既有的儲存庫，保留歷史紀錄：把 config.yaml 的 git_root 改回去
#   git_root: <scope-that-has-the-repo>

# 或在設定的 scope 上開始一個全新的儲存庫（沒有歷史紀錄）
skillshare init --git-root <scope>
```

當該 scope 目錄位於另一個儲存庫之內時，錯誤訊息不會提供 `skillshare init` 選項。要在那裡開始全新的儲存庫，請在 init 指令之前先執行 `git init "<scope-dir>"`；參見 [init 之後變更 scope](/docs/reference/targets/configuration#git-root)，其中也說明了所需的 Git 身分。

### `tracked repository clone is missing`

**原因：** `.metadata.json` 中宣告了一個 Tracked repo，但本地的 clone 目錄（例如 `skills/_team-skills/`）不存在。這通常發生在你於新機器上 clone 你的 skillshare Source 儲存庫之後，因為 Tracked repo 目錄有意被列在受管理的 `.gitignore` 區塊中。

**解決方法：** 從中繼資料重新產生遺失的 Tracked repo clone：
```bash
skillshare install
skillshare sync
```

在 Project mode 下：
```bash
skillshare install -p
skillshare sync -p
```

`status --json`、`check`、`update` 和 `doctor --json` 都會回報這個狀態，並建議執行 `skillshare install`。

手動刪除 global checkout 會保留宣告和稽核接受紀錄。只有需要還原且來源可存取，目的路徑空閒或存有[缺少 `.git` 的 repo 檔案](#tracked-files-without-git)時才進行還原。若要直接移除宣告，即使來源無法存取也可以執行：

```bash
skillshare uninstall _team-skills -g
```

當一般資料夾或非 checkout 連結佔用路徑時，請使用含 `_` 的完整標準紀錄名稱（如 `devops/_team-skills`）。只要追蹤宣告仍存在，就只移除中繼資料，佔用路徑的內容和 `.gitignore` 不變，也沒有可還原的垃圾桶項目。`install` 或其他 reconcile 走訪該有跟隨的非 checkout 連結後，它會成為一般紀錄，一般解除安裝會把佔用路徑的內容移到垃圾桶。請參閱 [uninstall](../reference/commands/uninstall.md#tracked-repositories)。

### `files are here, Git data (.git) is missing` {#tracked-files-without-git}

**原因：** 某個 Tracked repo 的檔案在這台機器上，但沒有 `.git`，通常是因為 Syncthing 之類的檔案同步工具只複製了檔案。

**解決方法：** 執行 `skillshare install -g`，在專案中執行 `skillshare install -p`。如果檔案與 upstream 一致，就會加入 `.git`，不重寫任何檔案。

如果因 `files differ from upstream: ...` 而停止，則沒有任何內容被變更。讓列出的檔案與 upstream 一致後再次執行。如果 repo 是從子目錄安裝的，不要讓其檔案與整個 repo 一致，而應使用 `skillshare install <url>//<subdir> --track --name <name> --force` 重新安裝。請參閱[同步後缺少 `.git` 的檔案](../understand/tracked-repositories.md#files-without-git)。

### `nested git repositories must be disabled first`

**原因：** 在 `git_root` 所選的資料夾中，某個沒有被 Git 忽略的子目錄（例如手動 clone 的 Skill）有自己的 `.git`。Git 會把它當成一個**空的 submodule** 上傳，並默默丟棄其中的檔案，因此 `commit`/`push` 會中止，直到每個巢狀儲存庫都被停用為止。用 `--track` 安裝的 Tracked 儲存庫會列在受管理的 `.gitignore` 區塊中，所以除非已經 commit 過，否則會被略過。在 `.gitmodules` 中宣告的 submodule 也會被略過。

**解決方法：**
```bash
# 停用每個被回報的巢狀儲存庫（可還原 — 改回原名即可重新啟用）
mv <git root>/<dir>/.git <git root>/<dir>/.git.disabled
```
或使用 Web UI 的 Git Sync 頁面上的一鍵停用功能。skillshare 也會自動讓 `config.yaml` 不進入 root-scope 儲存庫（因為它包含機器特有的路徑）。

### `refusing to commit: this would delete N file(s)` {#source-moved-out-of-git}

**原因：** 你把某個 Source（skills、agents、extras，或 `sources.mcp` 指向的 `mcp.yaml`）移到了 Git 儲存庫之外。Git 會認為原本的檔案已被刪除，因此 commit 會把它們從儲存庫中移除，其他機器下次 `pull` 時也會失去這些檔案。`commit` 和 `push` 會在 stage 任何內容之前中止，在既有設定上執行的 `init --remote` 會略過 commit。

**解決方法：** 如果要繼續在這裡備份，請把它移回原處（如果原處留有連結，請取代它）；如果改過它在 `config.yaml` 中的路徑，也請還原。如果不再在這裡備份，請執行錯誤訊息最後顯示的兩個指令。如果原處留有連結，`push` 會上傳它，因此請先把錯誤訊息指出的路徑加入 `.gitignore`（結尾不加斜線），並執行其中顯示的 `git rm -r --cached` 指令。`git commit -a` 也會 commit 已追蹤檔案的所有其他未提交變更。移走的檔案保持不變，但其他機器下次 `pull` 時會失去原本的檔案。此後 `push` 會成功，並警告它不會備份該 Source（移走的 `mcp.yaml` 不會有此警告）。

### `Invalid git_root`

**原因：** `config.yaml` 中的 `git_root` 被設為無法辨識的值（例如拼字錯誤）。

**解決方法：** 使用 `skills`、`agents`、`extras` 或 `root` 其中之一 — 或留空（預設為 `skills`）。

---

## 安裝錯誤

### `already exists. To overwrite, run the same install again with --force`

**原因：** 已安裝同名的 Skill。

**解決方法：**
```bash
# 更新既有的 Skill
skillshare install <source> --update

# 或強制覆寫
skillshare install <source> --force
```

只有當已安裝的 Skill 來自同一個 source 時，`--update` 才有效。如果要保留自己寫的 Skill，請用 `--name` 以其他名稱安裝新的 Skill。

### `git failed (exit 128): repository not found or authentication required`

**原因：** 儲存庫 URL 錯誤、儲存庫不存在，或缺少身分驗證。

skillshare 現在會針對常見的 git 失敗提供可行動的錯誤訊息，而非原始的結束碼。錯誤訊息中會包含建議：

```
Error: git failed (exit 128): repository not found or authentication required
```

如果使用了 token 但被拒絕：

```
Error: git failed (exit 128): authentication token was rejected — check permissions and expiry
```

**解決方法：** 請參閱下方的驗證選項。

### `Authentication failed` / `Access denied`

**原因：** HTTPS 憑證遺失、過期，或 token 類型錯誤。

**解決方法 — 選項 1：設定 token 環境變數：**

```bash
# GitHub
export GITHUB_TOKEN=ghp_xxxx

# GitLab（必須是 Personal Access Token，前綴為 glpat-）
export GITLAB_TOKEN=glpat-xxxx

# Bitbucket
export BITBUCKET_TOKEN=your_app_password
```

**Windows（PowerShell）：**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxx"

# 永久設定（重新啟動後仍有效）
[Environment]::SetEnvironmentVariable("GITLAB_TOKEN", "glpat-xxxx", "User")
```

**解決方法 — 選項 2：使用 SSH URL：**
```bash
skillshare install git@github.com:team/private-skills.git
skillshare install git@gitlab.com:team/skills.git
skillshare install git@bitbucket.org:team/skills.git
```

**解決方法 — 選項 3：Git credential helper：**
```bash
gh auth login          # GitHub CLI
git credential approve # 或平台專屬的憑證管理工具
```

**所需的 token 權限：**

| 平台 | Token 類型 | 範圍／權限 |
|----------|-----------|---------------------|
| GitHub | Personal Access Token（`ghp_`） | `repo`（私人儲存庫），無需權限（公開儲存庫） |
| GitLab | Personal Access Token（`glpat-`） | `read_repository` + `write_repository` |
| Bitbucket | Repository Access Token | Read + Write |
| Bitbucket | App Password + `BITBUCKET_USERNAME` | Repositories: Read + Write |

:::warning GitLab token types
只有 **Personal Access Token**（`glpat-`）能用於 git 操作。Feed Tokens（`glft-`）**沒有** git 存取權限。
:::

請參閱[環境變數](/docs/reference/appendix/environment-variables#git-authentication)與[私人儲存庫](/docs/reference/commands/install#private-repositories)。

### `SSL certificate problem` / `certificate verification failed`

**原因：** Git 伺服器使用自簽憑證，或你的系統不信任的內部 CA。常見於自架的 GitLab、Gitea 或 Gogs 實例。

**解決方法 — 選項 1：自訂 CA bundle（建議）：**
```bash
export GIT_SSL_CAINFO=/path/to/company-ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**解決方法 — 選項 2：改用 SSH（完全避開 SSL）：**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

**解決方法 — 選項 3：停用 SSL 驗證（不建議）：**
```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

:::warning
停用 SSL 驗證是一項安全風險。請優先選擇選項 1 或 2。
:::

請參閱[環境變數 — Git SSL / TLS](/docs/reference/appendix/environment-variables#git-ssl--tls)。

### `this repository keeps large files in Git LFS, which is not installed on this computer`

**原因：** 這個 repository 用 [Git LFS](https://git-lfs.com) 存放影片等大型檔案。你的 Git 設定要求由 Git LFS 下載這些檔案，但電腦上沒有安裝 `git-lfs`，所以下載中斷。

**解決方法：** 安裝 Git LFS 後再安裝一次：

```bash
brew install git-lfs        # macOS
sudo apt install git-lfs    # Debian / Ubuntu
```

Git for Windows 已內含 Git LFS。

如果訊息說的是檔案 *could not be downloaded*，代表 Git LFS 已經安裝，但 repository 的儲存空間拒絕下載，例如擁有者的 Git LFS 額度已用完。請稍後再試，或聯絡 repository 擁有者。

### `no skill found in <path>, so nothing was installed`

**原因：** Source 沒有有效的 SKILL.md 檔案。

**解決方法：** 確認 Source 路徑正確，並指向一個 Skill 目錄。

---

## 更新錯誤

### `your commits conflict with upstream in ...`（Tracked repository）

**原因：** 你在 tracked repository 裡有自己的 commit，而 upstream 改了同樣的行。`update` 不會改動任何內容，並以錯誤結束。`--force` 會保留你的 commit，所以也會停在同一個衝突。

**解決方法：** 到訊息指出的資料夾用 git 合併：
```bash
cd ~/.config/skillshare/skills/_repo-name
git pull --no-rebase
# 編輯衝突的檔案，然後
git add . && git commit --no-edit
```

### `the installed commit is not on the upstream branch ...`（Tracked repository）

**原因：** Upstream 重寫了歷史，或 `skills.lock.json` 釘選了其他分支的 commit，兩個版本互相衝突，而你在這個 repository 裡沒有自己的 commit。Merge 已復原。

**解決方法：** 把 repository 移到新的 upstream 版本。這也會捨棄其中未提交的變更，且即使有稽核發現也會安裝：
```bash
skillshare update _repo-name --force
```

### `checked out <branch>, tracking <branch>`（Tracked repository）

**原因：** Tracked repository 的檢出處於所記錄分支以外的其他分支，或處於 detached HEAD。pull 會把 upstream 合併進目前檢出的分支，因此 `update` 會略過該 repository 並以錯誤結束，加上 `--force` 也一樣。`check` 會回報同樣的原因。

**解決方法：**
```bash
cd ~/.config/skillshare/skills/_repo-name
git switch main   # "tracking" 後面的分支
skillshare update _repo-name
```

:::tip
`skillshare update` 與 `skillshare install` 現在會針對 git 失敗（身分驗證、SSL、分歧分支）提供可行動的錯誤訊息，而非原始的結束碼。
:::

---

## 稽核錯誤

### `blocked by security audit (use --force to override)`

掃描結果達到目前的封鎖門檻（預設為 `CRITICAL`）。重試前請檢查來源檔案中標示的行。若是本機資料夾，可執行 `skillshare audit /path/to/skill`。

### `HIGH: Hidden zero-width Unicode characters detected`

**原因：** 該 Skill 包含隱藏的 Unicode 字元，可能是複製貼上留下的痕跡，也可能是刻意的混淆手法。兩個表情符號之間的零寬度連接字元（用於組合家庭等表情符號）不會被回報（參見[Audit Engine](/docs/understand/audit-engine)）。

**解決方法：** 用能顯示隱藏字元的編輯器開啟檔案並移除它們，或如果信任此 Source，強制安裝。

### `audit scan failed`

**原因：** audit 無法執行，例如 `audit-rules.yaml` 無法解析，或其中某個模式無法編譯。錯誤訊息會指出是哪個檔案。`install` 會拒絕安裝該 skill、agent 或 tracked repository，並移除已安裝的內容。`update` 和 `upgrade --skill` 會保留已安裝的副本。`--force` 無法解決：它用來接受發現，而沒有執行的掃描沒有可接受的發現。

**解決方法：** 修正錯誤訊息指出的檔案（見 [audit rules](/docs/reference/commands/audit-rules)）。如果信任此 Source，也可以跳過掃描安裝：

```bash
skillshare install <source> --skip-audit
```

---

## 升級錯誤

### `couldn't check for a newer version`

**原因：** skillshare 無法從 github.com 讀取最新版本（從 PyPI 安裝時則是 PyPI）。`CLI` 這一列顯示此訊息時，CLI 會維持原本的版本，指令以失敗結束。只有 `Skill` 這一列顯示時，內建 skill 維持不變，指令仍算成功。

**解決方法：** 檢查網路連線，然後重新執行 `skillshare upgrade`。

v0.39.0 以前（含）的版本會多顯示 `(rate limited)`，而且不報錯就結束。它們使用 GitHub 的 API，沒有 token 時每個網路每小時只能查詢 60 次。可以為這次升級提供 token，或重新執行沒有這個限制的安裝腳本：

```bash
# 選項 1：使用 GitHub token（不需要任何 scope）
GITHUB_TOKEN=ghp_your_token_here skillshare upgrade

# 選項 2：執行安裝腳本；預設安裝到 ~/.local/bin，可用 INSTALL_DIR 指定其他資料夾
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

```powershell
# Windows 上的選項 2（PowerShell）
irm https://raw.githubusercontent.com/runkids/skillshare/main/install.ps1 | iex
```

---

## Skill 錯誤

### `skill not appearing in AI CLI`

**原因：**
1. Skill 尚未同步
2. SKILL.md 格式無效
3. AI CLI 快取

**解決方法：**
```bash
# 1. 同步
skillshare sync

# 2. 檢查格式
skillshare doctor

# 3. 重新啟動 AI CLI
```

### Antigravity 無法載入已同步的 Skill {#antigravity-does-not-load-synced-skills}

**原因：** Antigravity app 的 Skill 掃描器只會偵測**真實目錄** — 它會跳過 symlink。skillshare 預設的 `merge` 模式會為每個 Skill 建立一個 symlink（在 Windows 上是 NTFS junction），因此沒有任何一個會被偵測到。在 Windows 上，這會出現 `Incorrect function` 錯誤；在 macOS 與 Linux 上，Skill 則會靜默地消失不見。

這是 Antigravity 端的限制，而非 skillshare 的臭蟲。此限制只影響 `antigravity` target（app，`~/.gemini/config/skills`）；獨立的 `agy` CLI 是另一個 `antigravity-cli` target，讀取 `~/.gemini/antigravity-cli/skills`。有兩種解決方法：

**選項 1 — 將 Target 切換為 `copy` 模式**

```bash
skillshare target antigravity --mode copy
skillshare sync --force
```

會寫入真實目錄取代 symlink。取捨：編輯 Source Skill 後需要重新執行 `skillshare sync`。

**選項 2 — 讓 Antigravity 指向你的 Source 目錄**

在 Antigravity 中：**Settings → Customizations → Skill Custom Paths → 「+ Add」**，然後輸入你的 skillshare Source **絕對路徑**（例如 `/Users/you/.config/skillshare/skills`）。`~` 這種簡寫不會被展開，因此需要完整路徑。

無論用哪種方法，都要重新啟動 Antigravity 以重新載入 Skill。

### 同步後 Forge 的設定、provider 和 Skill 不見了 {#forge-lost-settings}

**原因：** 較早版本的 skillshare 建立了 `~/forge`。只要這個資料夾存在，Forge 就會使用它，而不是 `~/.forge`。沒有任何內容被刪除，你的檔案仍在 `~/.forge` 中。

這只適用於 `~/forge` 由 skillshare 建立的情況。如果你的 Forge 一直使用 `~/forge`，請維持原樣。如果你之後用 `forge config migrate` 把它遷移到 `~/.forge`，請在下次同步前完成第 2 至 4 步，否則那次同步可能會再次建立 `~/forge`。

**解決方法：**

1. 重新命名 `~/forge`。不要刪除它：Forge 可能已在其中儲存了較新的對話或登入資訊。
2. 在 `~/.config/skillshare/config.yaml` 中，把 forgecode 的 skills 路徑從 `~/forge/skills` 改為 `~/.forge/skills`。它可能寫成包含家目錄的完整路徑。如果不改，下次同步會再次建立 `~/forge`。
3. 如果你與 Forge 共用 `AGENTS.md`，也要把 `extras` 底下對應的 `path` 從 `~/forge` 改為 `~/.forge`。
4. 重新同步：

```bash
skillshare sync -g
```

如果改了 `extras` 底下的路徑，也要執行 `skillshare sync extras -g`。

### `duplicate skill names`

兩個技能在同一目標上的名稱衝突。使用 `prefixed` 時，即使原名不同，加上前綴後也可能重名。可以重新命名本機技能，或使用 `include` 和 `exclude` 篩選。對於追蹤中儲存庫的技能，請使用篩選條件。只有在 `prefixed` 模式下，才能用 `--name` 重新追蹤儲存庫來變更前綴。

```yaml
# 選項 1：資料夾和 SKILL.md 中的名稱一起改
name: team-a-skill-name

# 選項 2：透過篩選條件路由（Global 設定）
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]

# 選項 2：透過篩選條件路由（Project 設定）
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

:::tip
如果篩選條件已經隔離了重複項目，sync 不會輸出任何相關內容 — 無需採取行動。
完整語法請參閱 [Target 篩選條件](/docs/reference/targets/configuration#include--exclude-target-filters)。
:::

---

## Agent 錯誤

### 警告：`No agents folder: <targets>`

**原因：** 你執行了 `skillshare sync --all`、`skillshare sync agents`，或 `skillshare project add`、`edit`、`sync`，而一個或多個 Target 沒有定義 Agent 目錄。只有 [Agents — Supported Targets](/docs/understand/agents#supported-targets) 中列出的 Target 有內建的 Agent 路徑；其他 Target 會被跳過。

**解決方法：**

1. 如果這些 Target 不需要 Agent，可以忽略此警告。
2. 在 `config.yaml` 中為該 Target 新增 `agents:` 子欄位，為它啟用 Agent 同步：

```yaml
targets:
  myapp:
    path: ~/myapp/skills
    agents:
      path: ~/myapp/agents
```

然後重新執行 `skillshare sync agents`。

3. 對於以 [`skillshare project`](/docs/reference/commands/project) 註冊的專案，警告表示它的所有工具都沒有 project agents 資料夾，因此它的 agents 無處可去。這些工具的資料夾是內建的，因此 `config.yaml` 無法為它們新增：可以保留該警告，用 `skillshare project edit <name> --target ...` 移除這些工具，或用 `--no-agents` 關閉 agents。

### `backup is not supported in project mode (except for agents)`

**原因：** 你在沒有加上 `agents` 篩選條件的情況下，執行了 `skillshare backup -p`（或 `skillshare backup -p <target>`）。在 Project mode 下，只支援 Agent 備份 — Skill 備份僅限於 Global mode。

**解決方法：** 加上 `agents` 位置參數，或使用 `--all`：

```bash
skillshare backup -p agents          # Project Agent Targets
skillshare backup -p agents claude   # 指定 Target
skillshare backup -p --all           # 效果相同（會縮小範圍到 Agent）
```

`restore` 也套用相同規則：`restore is not supported in project mode (except for agents)`。

### `invalid agent name`

檢查專案 `config.yaml` 中的 agent 設定。個別 agent 的名稱不可留空、以句點開頭或包含斜線或反斜線。請用 `group` 指定資料夾。

### `source was lost by an earlier update; reinstall this agent` {#agent-source-lost}

**原因：** 舊版的 `update agents` 會把 agent 記錄的 source 改寫成 `/agents/<name>.md`，並遺失 repository URL（[#777](https://github.com/runkids/skillshare/issues/777)）。沒有 repository，就無法檢查或更新這個 agent。

**解決方法：** 從 repository 重新安裝 agent，source 會被正確記錄：

```bash
skillshare install <repo> --kind agent --all --force
```

### `.agentignore` 樣式沒有生效

**原因：**

1. 檔案位置錯誤。它必須放在 Agent Source 根目錄下：`~/.config/skillshare/agents/.agentignore`（Global）或 `.skillshare/agents/.agentignore`（Project）。
2. 你的樣式比對到了非預期的部分 — 此檔案使用 [gitignore 語法](https://git-scm.com/docs/gitignore)。

**解決方法：** 用 `skillshare doctor` 確認檔案路徑，並重新檢查樣式。樣式比對的是 agent 的檔案路徑（包含 `.md`）：`draft-*` 會比對到 `draft-experiment.md`，但手寫的 `draft-experiment` 這一行什麼都比對不到。使用 `skillshare disable <agent> --kind agent` 讓 CLI 幫你寫入該項目，它會補上 `.md`。

---

## Plugin 錯誤 {#plugin-errors}

### `<agent> CLI is not installed or not on PATH` {#plugin-cli-not-on-path}

**原因：** Plugin 指令會在執行 Skillshare 的機器上呼叫 Agent 的原生 CLI（`claude`、`codex` 等），但找不到這個 CLI。排程工作或由服務啟動的 dashboard，`PATH` 通常比你的終端機短。

**解決方法：**

1. 在那台機器上安裝 Agent 的 CLI。
2. 如果已經安裝，把它所在的目錄加到啟動 Skillshare 的程式的 `PATH`，例如排程工作的環境變數。
3. 若是 [account target](/docs/reference/commands/plugin#accounts)，也可以把 `cli` 設成執行檔的絕對路徑。

### `Codex CLI not found on the machine running Skillshare` {#plugin-codex-not-found}

**原因：** Skillshare 在 `PATH`、Homebrew 的資料夾和 Codex 桌面 app 裡找 Codex CLI，都沒有找到。訊息會列出找過的每個位置。

**解決方法：**

1. 在那台機器上安裝 Codex app 或 Codex CLI。
2. 如果 Codex 裝在其他地方，在啟動 Skillshare 的環境（例如排程工作）把 [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli) 設成它的路徑。這個設定只留在那台機器，不會影響和其他作業系統共用的 config。

### `<agent> timed out or was cancelled` {#plugin-agent-timeout}

**原因：** Agent CLI 的單次呼叫超過 3 分鐘，Skillshare 就會停止它。如果是 Codex，可能是在下載 plugin 目錄：快取超過三小時後，`codex plugin list` 會重新下載整份目錄，而中途停止的下載不會留下任何快取。

新增、同步、檢查、更新和移除 plugin 都不會讀取這份目錄，除非這次涉及的 plugin 來自 Codex 自己的 `openai-curated-remote` marketplace，或是 Codex 無法逐一列出 marketplace。`plugin list`、`plugin inspect`、plugin TUI 的清單與匯入畫面，以及 dashboard 的 Plugins 頁面也會顯示在 Skillshare 之外安裝的 plugin，所以仍會讀取。

**解決方法：**

1. 如果是 Codex，在終端機執行 `codex plugin list --json` 並等它跑完，在那裡沒有時間限制。如果是 Codex 帳號，請先把 `CODEX_HOME` 設為該帳號的資料夾，因為每個帳號各有一份目錄快取。接著在三小時內重試。如果終端機裡沒有 `codex` 指令，請用完整路徑執行 Codex 桌面應用程式內附的 CLI，位置請見 [Skillshare 搜尋的位置](/docs/reference/appendix/environment-variables#skillshare_codex_cli)。
2. 如果是其他 Agent，在終端機執行它的 CLI，看它在等什麼。

### `The native marketplace X is gone` {#plugin-marketplace-gone}

本機已有匯入記錄，但原生 marketplace 已取消註冊。Skillshare 會略過操作；匯入記錄本身不是經過審查的重裝來源。請在原生客戶端中還原 marketplace，並安裝或更新套件。如果需要重新綁定，請使用宣告的套件名稱匯入本機 ID。也可以移除該 Agent 的綁定，再從原始碼新增。另一台機器若沒有本機記錄，會顯示需要匯入，sync 會略過；請先原生安裝，再使用宣告的套件名稱匯入本機 ID。若是 Claude 或 Codex plugin，也可以改為[共用其原生 ID](/docs/reference/commands/plugin#native-ids)，讓 sync 在每台機器上安裝。

---

## 指令錯誤

### `unknown option: ...` / `unexpected argument: ...` {#unknown-option}

**原因：** 指令沒有這個選項或參數。0.38.9 之前，有些指令會忽略它並照常執行，所以原本能跑的腳本可能會停在這裡。例如 `skillshare sync --dryrun` 會真的同步，`skillshare sync claude` 會同步所有 target。

**解決方法：** 移除或改正它。執行該指令並加上 `--help`，可查看支援的選項。

---

## 二進位檔錯誤

### `integration tests cannot find the binary`

**原因：** 二進位檔未建置，或路徑錯誤。

**解決方法：**
```bash
go build -o bin/skillshare ./cmd/skillshare
# 或設定
export SKILLSHARE_TEST_BINARY=/path/to/skillshare
```

---

## 還有問題嗎？

請參閱[疑難排解流程](./troubleshooting-workflow.md)，了解系統性的除錯方法。
