---
sidebar_position: 1
---

# doctor

檢查環境並診斷你的 skillshare 設定問題。

```bash
skillshare doctor
skillshare doctor -p        # Project mode (.skillshare/config.yaml)
skillshare doctor -g        # 強制 global mode
skillshare doctor --json    # 供 CI 使用的結構化 JSON 輸出
```

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 43 skills
✓ Agents       ~/.config/skillshare/agents · 2 agents
  Skillignore  not configured
✓ Links        supported
! Git          not initialized (recommended for backup)
✓ Integrity    27/27 skills verified

Targets
✓ claude    skills  merged · merge · 43 shared
✓           agents  synced · merge · 2/2 linked
✓ cursor    skills  merged · merge · 43 shared, 1 local
✓           agents  synced · merge · 2/2 linked
✓ gemini    skills  merged · merge · 43 shared
…
! gemini will see content from: universal
  ~/.agents/skills ← universal
  suggestion: …
…
✗ claude: 1 broken symlink: frontend__css-review
…

Extras
✓ rules     2 files · 2/2 targets OK
✓ commands  1 file · 1/1 targets OK
✓ team      1 file · 4/4 targets OK

Storage
  Backups      last 2026-09-28_12-41-50 · 10m ago
  Trash        1 item, 247 B · oldest under a day

✗ 6 errors, 4 warnings · 1.2s

Next
  skillshare sync  bring the targets up to date
```

對於包含代理變體的追蹤儲存庫，Source 行顯示 `N skills, M variants`，分別代表邏輯技能數與實體副本數。`variant_routing` 檢查會在 symlink 模式公開所有變體而未依代理選擇時發出警告；選擇性路由請使用 merge 或 copy 模式。

套件參照在兩種模式下使用 audit 結構檢查：遺失或未完成列為警告，逸出根目錄列為錯誤。沿用全域／專案 `audit-rules.yaml` 的停用設定。JSON 的 `bundled_references` 包含規則 ID、來源檔案、行號與片段。請參閱[參照檢查](../../understand/audit-engine.md)。

## 何時使用

- 有東西無法運作但你不知道原因
- 升級 skillshare 或作業系統之後
- 驗證所有 targets、git 與 symlinks 是否健康
- 提交 bug 回報前的第一個診斷步驟

## 檢查內容

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Skillignore  2 patterns, 1 skill ignored
✓ Links        supported
✓ Git          initialized with remote
✓ Integrity    12/12 skills verified

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
✓ codex     skills  merged · merge · 8 shared
✓ cursor    skills  copied · copy · 8 managed
✓           agents  synced · merge · 8/8 linked

Extras
✓ commands  3 files · 1/1 targets OK
✓ rules     4 files · 1/1 targets OK

MCP, hooks and plugins
✓ MCP          all 2 servers OK
✓ Hooks        all 1 hook in sync
  Plugins      none configured

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        empty

Version
✓ CLI          0.23.5
✓ Skill        0.23.5

✓ All checks passed · 0.4s
```

## 執行的檢查

### Environment

| 檢查項目 | 驗證內容 |
|-------|-----------------|
| Config | 檢查設定檔是否存在且有效。同步模式無效或缺少目標路徑等阻止同步的設定問題會列在 JSON 的 `config_sync`。若全域目標指向 skills 來源資料夾本身，請查看 `targets`。 |
| Source | Source 目錄存在且可讀取 |
| Agents | Agents source 目錄存在（若有設定）且可讀取 |
| Skillignore | `.skillignore`（及 `.skillignore.local`）目前生效的 patterns 與被忽略的 skill 數量 |
| Source link | skills source 第一層的每個 symlink 或 Windows junction 各一行。[`follow_source_links`](../targets/configuration.md#follow_source_links) 關閉時（預設）：info，`not followed by discovery; its contents are invisible to skillshare. Set follow_source_links: true to follow it`。開啟時：info `followed as a directory (follow_source_links)`，或警告 `not followed: <reason>`（目標不存在、指向 source 根目錄或其上層，或與 sync target 重疊） |
| Agents link | agents source 第一層中，指向資料夾或不存在位置的每個 symlink 或 Windows junction 各一行：info，`not followed by agent discovery; its contents are invisible to skillshare`。[`follow_source_links`](../targets/configuration.md#follow_source_links) 不適用於 agents。名稱為 `*.md` 的連結會算成 agent，不會顯示這一行。在 `--json` 中，檢查名稱為 `agents_source_links` |
| Leftovers | 只在有殘留時顯示：安裝、更新或 `collect` 中斷後，留在 skills source 的隱藏 `.skillshare-*` 資料夾。它們不會被列為 skill，`commit`、`push` 和 `pull` 也會略過。Doctor 不會刪除它們，而是建議執行 `skillshare uninstall <folder>` 移到垃圾桶；如果那是該 skill 僅存的一份，則建議把資料夾改回原名。在 `--json` 中，這項檢查是 `leftover_folders` |
| Lockfile | 僅限 project 模式：只在無法讀取 `.skillshare/skills.lock.json` 時顯示，例如合併衝突之後，並視為錯誤。在 `--json` 中，這項檢查是 `lockfile` |
| Source logins | 僅限 project 模式：只在 `config.yaml` 或 `.skillshare/skills.lock.json` 的來源 URL 含有登入資料時顯示，v0.38.10 及更早的版本會這樣寫入。這是警告，會列出相關項目：請從各檔案的 URL 中移除登入資料；若密碼或 token 已經 commit，請一併撤銷。在 `--json` 中，這項檢查是 `source_logins` |
| Agents | 僅限 project 模式，只在有問題時顯示：無法讀取 `.skillshare/agents.lock.json` 時為錯誤；`.skillshare/agents/.gitignore` 中有列出但 `config.yaml` 中沒有的 tracked agent repo，如果本機未安裝則為警告。在 `--json` 中，這項檢查是 `project_agents` |
| Hermes | 僅限設定了位於 `.hermes/skills` 的 `hermes` target 的 project 模式，只在有問題時顯示：project 資料夾不含 `.git`、Hermes 關閉了 `skills.project_discovery`，或 project 不在 Hermes 的 `skills.trusted_project_dirs` 中時為警告。在上述任一情況下，Hermes 都不會從該資料夾載入 project 的 skills。在 `--json` 中，這項檢查是 `hermes_project_skills` |
| Links | 系統可以建立 symlinks |
| Git | [`git_root`](./commit.md#git-root-scope) 所選資料夾的 repository 狀態與 remote 設定。遇到 `commit` 與 `push` 會拒絕的情況時會警告：`git_root` 的值無效、repository 在其他資料夾，或有自己的 `.git` 的子資料夾既未被 ignore 也不是 submodule |

Source link 檢查在 global 與 project mode 都會執行。source 根目錄依 discovery 的方式解析，只檢查第一層項目。沒有這類連結時不會增加輸出。每個連結在 `doctor --json` 中也會以 `undeclared_source_links` 檢查出現，status 為 `info`；被原則略過的連結則為 `warning`。

### Targets

每個 target 會顯示 **skills** 與 **agents**（若有設定 agents）的子項目：
- Skills：路徑、同步模式、同步狀態、共用/本機數量
  - 「N skills not synced」只統計 `sync` 會放置的 skill；`sync` 刻意略過的（`standard` 或 `prefixed` 命名下名稱無效）不計入
- Agents：同步模式、已連結數量、飄移偵測。在沒有開啟 Developer Mode 的 Windows 上，`merge` 會顯示為 `copy`；最新的受管理副本會算作已連結。skillshare 不擁有、但內容相同的本機檔案會被保留。在 copy fallback 中，agent 計數會以 `local preserved` 分開顯示，例如 `0/1 linked, 1 local preserved`。無法載入的 agent extension 是錯誤，因為該 target 的 `sync` 會失敗。
- 沒有損壞的 symlinks
- 壞掉的 target 連結：skills、agents 或 extras 資料夾本身或其上層資料夾是指向不存在位置的連結時，`sync` 無法使用它，因此會是錯誤，並列出該連結與位置。symlink 模式下只檢查資料夾上層的連結
- 針對非預期本機衝突的重複 skill 檢查：
  - `merge` 模式：跳過（本機 skills 屬於預期情況）
  - `copy` 模式：由 manifest 管理的副本會被忽略；只有本機衝突的副本會被警告
- 重名 skill：在 `standard` 或 `prefixed` 命名下，target 同步的兩個 skill 有相同的 `name:`。sync 會讓它們改用完整路徑名稱，但依名稱載入 skill 的工具可能只載入其中一個，所以 doctor 會警告並列出它們
- Skills 與 agents 的 include/exclude filters：無效的 glob pattern 會回報錯誤。在 source 中比對不到任何內容的 `include` 模式，以及把 `include` 選中的內容全部排除的 `exclude`（例如 `include: [tdd]` 搭配 `exclude: ["t*"]`）都會給出警告並標明 target，因為該 target 什麼都得不到。`--json` 會把它們回報為 `skills_filter_<target>` 與 `agents_filter_<target>` 檢查
- `include` 清單搭配只由 `*` 組成的 `exclude` 模式（例如 `exclude: ["*"]`）是錯誤，因為 sync 會拒絕該 target
- Naming 與 mode：在 copy 以外的 mode 下解析為 `prefixed` 的 target 會被標為錯誤，因為 sync 會略過它
- 適用時提供資訊層級的每個 target 相容性提示（範例 target 優先順序：`cursor` → `antigravity` → `copilot` → `opencode`；若這些 targets 都不存在則不會顯示提示）

### Path Overlap

Doctor 會在三類重複 skill 風險到達 runtime picker 之前先標示出來：

**`shared_target_paths`**——當兩個或以上已啟用的 targets 解析到同一個主要路徑時觸發。常見原因：同時啟用 `universal` 以及一個會寫入 `~/.agents/skills` 的工具（例如 `warp`、`witsy`）。

```text
! Shared path ~/.agents/skills ← universal, warp
```

解決方式：用 `skillshare target <name> --skills=false` 關閉其中一個重疊 target 的 skills，或在 `config.yaml` 的該 target 底下設定 `skills.path`，讓它使用自己的資料夾。

若共用路徑的 targets 其 `include` 或 `exclude` 篩選、`mode` 或 `target_naming` 不同（兩個 target 都用 `symlink` 模式時，會直接連結整個資料夾，篩選與命名都不影響），每次同步都會照其中一個 target 的設定重寫資料夾、抵銷另一個 target 的結果，資料夾永遠不會穩定，`sync` 也會一直顯示同樣的待同步變更。Doctor 會標出這種情況，並建議只保留一個 target（若其中有 `universal` 就保留它）、其他的關閉 skills 同步，而不是移除 target：

```text
! Shared path ~/.agents/skills ← codex, universal (different settings, so they undo each other on every sync)
  suggestion: Keep universal syncing skills to ~/.agents/skills and stop the rest with `skillshare target codex --skills=false`.
```

`sync` 也會列出相同的 targets 與要執行的指令，dashboard 的同步頁面則提供按鈕，可直接停止同步該 target 的 skills；project target 則改為連到所屬 project 的編輯頁面。設定完全相同的共用路徑 targets 仍適用上方的解決方式。

已登錄專案的 target（`<project>@<tool>`）沒有單獨的 skills 開關，因為專案的 skills 設定作用於它的所有 target。此時指令只會把該工具從專案中移除：`skillshare project edit <root> --target <其餘工具>`；若它是專案唯一的 target，則為 `skillshare project edit <root> --no-skills`。

未宣告 skills 的專案仍為每個工具保留一個 target，每次 sync 都會 prune 其他 target 連結到該資料夾的 skills。這類 target 共用資料夾時，doctor 會改為說明這點（而不是「different settings」），保留專案的 target，並建議停止其他 target；若共用路徑只有這一類，訊息不再警告重複的 skills。

**`cross_target_discovery`**——當某個已啟用 target 的 runtime 文件說明它也會掃描另一個已啟用 target 寫入的目錄時觸發。例如，從舊設定沿用下來的 config 仍將 `codex` 指向舊的 `~/.codex/skills`，而 `universal` 則寫入 `~/.agents/skills`——這個目錄 Codex 同樣會讀取。兩者都啟用時，Codex 就會在自己的內容之外，額外看到 universal 的內容。

```text
! codex will see content from: universal
  ~/.agents/skills ← universal
```

解決方式：先移除負責掃描的 target（上例中的 `codex`）。它的 runtime 本來就會讀取共用目錄，而且不會影響其他工具。可用 `skillshare target remove codex --dry-run` 預覽。若改為移除寫入者（`universal`），其他讀取 `~/.agents/skills` 的工具也會看不到這些 skill。只有在掃描端 target 帶有被寫入者過濾掉的 skill 時才同時保留兩者，並接受 runtime picker 出現重複列表。

OpenCode 在 `~/.claude/skills`、`~/.agents/skills` 和自己的資料夾之間，同名的 skill 只保留一個，所以從 source 同步到兩邊的 skill 只會載入一次。對 `opencode`，這項檢查只在它從其他 target 的資料夾載入了 OpenCode 自己資料夾沒有的 skill 時才警告，並列出這些 skill。skill 不在 OpenCode 資料夾裡，可能是 sync 沒放進去（`targets:`、include/exclude，或 `target_naming: standard` 略過了它），也可能是你自己放在另一個資料夾裡的：

```text
! opencode loads 1 skill missing from its own folder, from: claude
  ~/.claude/skills ← claude: claude-only
```

如果寫入方（例如 `claude`）使用 symlink mode 而 `opencode` 沒有，那個資料夾就是 source 本身，檢查無法判斷 OpenCode 會從中載入哪些 skill，因此顯示一般的警告。

解決方式：如果 `opencode` 收到的 skill 都也會同步到它會讀的資料夾，就關掉它的 Skills 同步（`skillshare target opencode --skills=false`，或儀表板目標頁的 **同步 Skills 到 opencode** 開關），讓它改用那個資料夾的 skill；suggestion 也會這樣提示。否則把這些 skill 也同步給 `opencode`。兩種情況都可以改為在執行 OpenCode 的環境設定 `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS=1`（或 `OPENCODE_DISABLE_EXTERNAL_SKILLS=1`，連 `.agents/skills` 也略過）。skillshare 只看得到自己的環境：執行 skillshare 的環境也設定了這個變數時，`doctor`、`sync` 和 dashboard 會把該資料夾當成已略過，`doctor` 也會註明：

```text
opencode skips ~/.claude/skills: OPENCODE_DISABLE_CLAUDE_CODE_SKILLS is set in this environment
```

如果 OpenCode 是從其他環境啟動（例如桌面捷徑），那邊也要設定這個變數。

OMP（`omp`）在 `~/.agents/skills`、project 的 `.claude/skills` 和自己的資料夾之間同樣只保留一個同名 skill，所以這項檢查也適用於它：只在它從 `universal` 的資料夾（在 project 中還有 `claude` 的資料夾）載入了自己資料夾沒有的 skill 時才警告。OMP 只在 `skills.enableClaudeUser` 設定開啟時才讀 `~/.claude/skills`，預設是關閉的，所以 skillshare 不計入這個資料夾。

JCode（`jcode`）在 `~/.agents/skills`、project 的 `.agents/skills` 與 `.claude/skills` 和自己的資料夾之間同樣只保留一個同名 skill，所以這項檢查也適用於它：只在它從 `universal` 的資料夾（在 project 中還有 `claude` 的資料夾）載入了自己資料夾沒有的 skill 時才警告。

`shared_target_paths` 比較已設定的路徑。它也會跟隨連結，設定不同的 target 透過連結使用同一個資料夾時同樣會回報。`cross_target_discovery` 也會讀內建的 `also_scans` 表，對 `opencode`、`omp`、`claw` 和 `jcode` 還會看每個 target 拿到哪些 skill。

在全域模式下，`cross_target_discovery` 也會拿[已登錄專案](./project.md)的每個 target，對照其工具在該專案裡讀取的資料夾來檢查：`app@goose` 會讀取 `app@claude` 寫入的 `.claude/skills`。全域 `sync` 與 dashboard 也會計入這些重疊。共用同一資料夾的工具合為一個 target，它會讀取每個工具讀取的內容；只有所有工具都按名稱只保留一個 skill 時，才視為如此。專案的 target 無法單獨移除，所以建議會如上所述，把該工具從專案中移除。

**`cross_scope_skill_names`**——當某個專案資料夾為某個工具提供的 skill，與該工具同樣會讀取的全域資料夾中另一個 skill 同名（資料夾名稱或 `name:`）時觸發，例如 `~/.claude/skills` 與專案的 `.claude/skills`。skillshare 會同時寫入兩者。工具載入哪一個由工具自己的規則決定，所以編輯其中一份，實際執行的不一定是它。在 global 模式下，此檢查會將[已註冊的專案](./project.md)與 global targets 比較；`doctor -p` 則將專案與 global config 比較，沒有 global config 時會略過此檢查。同步到兩個範圍的同一個 skill、或內容相同的副本不會被回報。symlink 模式的 targets 會被略過。[其他帳號的 target](../targets/configuration.md#agent-config-dir) 以自己的名稱檢查：它讀取 Agent 讀取的資料夾，但用自己 config 目錄下的 skills 資料夾取代預設帳號的，專案資料夾則與 Agent 相同。

```text
! app@claude: project skill team/review and global skill review (claude) share the name review; claude reads both folders and may load only one of them
```

解決方式：為每一對中的其中一個重新命名（其資料夾名稱與 SKILL.md 中的 `name:`），或用 include/exclude 篩選器讓其中一個不進入該資料夾。

**`project_git_exclude`**——在 global 模式下，當某個[已註冊的專案](./project.md)開啟了 [`git_exclude`](./project.md#git-exclude) 時執行。它會對不在 Git 工作樹內的專案資料夾提出警告，也會對儲存庫已經追蹤、`info/exclude` 無法隱藏的放入路徑提出警告。沒有這樣的專案時，此檢查不會執行。

```text
! Git exclude: ~/work/shop-web: the repository tracks AGENTS.md, so git status still shows changes to it
```

解決方式：如果該檔案不應 commit，就停止追蹤它（`git rm --cached`）；如果要保留，就接受它的變更會顯示在 `git status` 中。

**`hermes_project_skills`**——當 project 有開啟 skills 的 `hermes` target 時，在 project 模式下執行。[Hermes](../targets/supported-targets.md#hermes) 只會從含有 `.git` 的資料夾載入 project 的 skills，而且要在該資料夾受信任之後，因此即使同步回報 `linked`，Hermes 仍可能什麼都拿不到。此檢查會讀取 Hermes home 資料夾（`HERMES_HOME` 或 `~/.hermes`）中的 `config.yaml`。不含 `.git` 的 project 資料夾一律會提出警告。另外兩種警告在 skillshare 無法判斷 Hermes 讀取什麼的情況下不輸出任何內容：該資料夾不存在或檔案無法讀取時、啟用中的 Hermes profile 不是 `default` 或設定了 `HERMES_DATA_DIR_SUFFIX` 時、在未設定 `HERMES_HOME` 的 Windows 上，以及信任清單中含有相對路徑時。當 target 有自己的 skills 路徑，或 project 就是你的 home 資料夾時，會略過整項檢查。

```text
! hermes: this project is not in skills.trusted_project_dirs of ~/.hermes/config.yaml, so Hermes does not load its skills
  suggestion: Run `hermes skills trust` in this project (Hermes 0.20.3 or later; earlier releases read no project skills).
```

### Version

- CLI 版本
- skillshare skill 版本；有較新的 skill 發布時會提出警告（`skillshare upgrade --skill`），被 `.skillignore` 停用時也會提出警告（`skillshare enable skillshare`）
- 檢查是否有可用更新

### 重複安裝 {#duplicate-installs}

當同一個 skill 從相同的儲存庫與路徑被安裝多次（不論分支）時提出警告，例如一次安裝在頂層，一次安裝到群組資料夾中。每個副本都有自己的資料夾與名稱，因此所有副本都會同步到每個 target，而針對某個副本名稱寫下的 target exclude 對其他副本不會生效。

```text
! Duplicates   3 skills are installed twice from the same repo and path
               skills/grill-me     matt-pocock/grill-me, grill-me
               skills/tdd          matt-pocock/tdd, tdd
               skills/write-a-prd  matt-pocock/write-a-prd, write-a-prd
               from github.com/mattpocock/skills; every copy syncs to every target
```

建議執行的 `skillshare disable` 會保留每個 skill 的第一個副本；若有位於資料夾內的副本，則保留該副本。已停用的副本、tracked 儲存庫與本機 skill 不計入，因此每個 skill 只剩一個已啟用的副本後警告就會消失。dashboard 的 Skills 頁面也能依 skill 做同樣的選擇，並可先比較各副本的檔案。

### Skill Integrity

對於具有檔案雜湊 metadata 的已安裝 skills，doctor 會驗證自安裝以來沒有檔案被竄改：

- 比對目前的 SHA-256 雜湊值與已儲存的雜湊值
- 回報每個 skill 中被修改、遺失與新增的檔案
- 本機 skills（不在 `.metadata.json` 中）會被靜默略過——這是預期行為
- 有 metadata 但缺少 `file_hashes` 的已安裝 skills 會標示其名稱

```text
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified, 1 missing
!              1 skill missing file hashes: _old-repo__legacy-skill
```

### Extras

當有設定 extras 時，會驗證：
- 每個 extra 的設定有效（mode、`flatten`、`as`），且沒有兩個 extras 搶同一個檔案
- 每個 extra 的 source 目錄存在
- Target 目錄可以連通
- 目錄型 target 裡的失效符號連結（error）
- 與 source 不一致的檔案，判斷方式同 `skillshare diff`。設定了 `flatten` 或 `extension` 的 target 只顯示整體狀態，與 `skillshare extras list` 相同。

```text
✗ rules     → ~/.claude/rules: broken symlink gone.md
!           → ~/.claude/rules: 1 file out of sync: a.md missing in target
```

### MCP

執行 [`mcp check`](./mcp.md) 的靜態檢查：引用的環境變數有設定、`command` 能在 `PATH` 找到、`npx`、`uvx`、`pipx run`、`docker run`、`podman run` 啟動的套件或映像檔已鎖定版本、client 規則接受這個 server，以及每個項目都已同步。Doctor 不解析 host，也不啟動 server；需要時請執行 `skillshare mcp check` 或 `skillshare mcp check --live`。已移除的 server 如果還留在 Agent 的檔案裡，會顯示為警告，直到 `skillshare sync mcp` 把它移除；如果該項目在 Agent 裡被改過，sync 拒絕移除，則顯示為錯誤。沒有設定任何 server，也沒有待移除的 server 時顯示 `info`。

```text
✗ MCP          docs: command no-such-mcp-binary was not found on PATH
!              docs → claude: not synced yet; run skillshare sync mcp
!              old → claude: not synced yet; the next sync removes it from this Agent
```

### Hooks

預覽 `skillshare sync hooks`，不寫入任何檔案。預覽失敗是 error。Sync 還會新增、更新或移除的項目、與原生 hooks 的衝突，以及提示性警告（例如 Agent 未記載的事件名稱）是 warning。沒有設定 hook 時顯示 `info`。

```text
! Hooks        bash-log → claude: not synced (add)
```

### Plugins

預覽 plugin sync。缺少本機安裝或共用 ref 改變時，可能需要取得來源。受阻、略過（包括需要本機匯入）、未完成安裝與清理都會顯示警告。舊格式讀取會保存本機移轉證據，但不修改共用 YAML。新版本檢查請使用 `skillshare plugin check`。沒有套件時顯示 `info`。

若無法取得某個 plugin 的來源，doctor 會回報該 plugin 的錯誤，並列出其他檢查結果。

### 其他

- 沒有 `SKILL.md` 檔案的 skills
- Skill 層級的 `targets:` 欄位驗證（對未知的 target 名稱發出警告）
- 上次備份時間戳（global mode）
- Trash 狀態（項目數量、總大小、最舊項目的存放時間）
- Skill 清單上限（global mode）：state 目錄下的 `listing/pending.json` 日誌或 `listing/state.json` 記錄無法讀取時會回報錯誤，在修復之前，每次 global `sync` 都無法寫入 Agent 的[清單鍵](./sync.md#skill-listing-limits)；否則在 skillshare 寫入過鍵時，顯示寫入了多少個鍵
- Targets 中損壞的 symlinks。若 source 連結的目標無法使用（例如未掛載的硬碟），其背後的 target 連結會另外以警告回報：`N links behind an unavailable source link, kept until it is back`，且不會建議 prune：`sync` 是刻意保留它們的，而 `doctor --json` 中的 `broken_symlinks` 檢查會是 `warning` 而非 `error`。指向[空的 source 資料夾](../targets/configuration.md#empty-source-folders)的連結也是警告，因為 `sync` 會保留它們。

:::note Project Mode
當一個 project 有 `.skillshare/config.yaml` 時，`skillshare doctor` 會自動以 project mode 執行。

在 project mode 中：
- Config/source 檢查使用 `.skillshare/config.yaml` 與 `.skillshare/skills`
- Trash 狀態使用 `.skillshare/trash`
- Backups 會顯示 `not used in project mode`
:::

## 常見問題

### "Needs sync"

Target 模式已變更但尚未套用：

```bash
skillshare sync
```

### "Not synced"

Target 應有的 skill 尚未就位（例如安裝新 skills 之後）：

```bash
skillshare sync
```

### "Has uncommitted changes"

已追蹤的 repo 有本機變更：

```bash
cd ~/.config/skillshare/skills/_team-repo
git status
# Commit or discard changes
```

### "Broken symlink"

某個 skill 已從 source 中移除，但 symlink 仍然存在：

```bash
skillshare sync  # Will prune orphaned symlinks
```

如果該行顯示的是 `behind an unavailable source link, kept until it is back`，代表這個 skill 位於某個[已跟進的 source 連結](../targets/configuration.md#follow_source_links)背後，而其目標目前不在。沒有東西需要 prune：掛載硬碟或還原 checkout 後，執行 `skillshare sync` 即可。

已跟進的 source 連結無法存取時，`sync` 不會 prune 任何東西，所以原本會被 prune 的損壞連結會顯示為 `broken symlink kept while a source link is unavailable`，回報為警告而非錯誤。連結恢復後，`sync` 就會移除它。

如果該行顯示的是 `kept N skills from <folder>, which is empty`，代表這些 skill 的 source 資料夾裡什麼都沒有。請連接它所在的硬碟，再執行 `skillshare sync`。如果你是刻意刪除這些 skill，請把空資料夾也刪除，或執行 `skillshare sync --force`。若是 agent 或 extras 檔案，則改為執行 `skillshare sync agents --force` 或 `skillshare sync extras --force`。如果顯示的是 `which cannot be read`，請檢查該資料夾的權限和所在硬碟，再執行 `skillshare sync`；加上 `--force` 也會保留這些連結。

如果該行顯示的是 `broken link skillshare did not create, kept`，代表這個連結指向 source 之外，且 manifest 沒有記錄，是其他工具或你自己建立的。`sync` 會保留它，`doctor --json` 中的 `broken_symlinks` 檢查會是 `warning` 而不是 `error`。如果這個連結已經沒用，請自行刪除。如果損壞的連結所用的名稱在 manifest 中有記錄，而 source 中已沒有 skill 使用這個名稱，`sync` 會清除它，所以會回報為 broken symlink。

### "Skills without SKILL.md"

Skill 資料夾缺少必要的檔案：

```bash
# Add SKILL.md to each skill, or remove the folder
skillshare new my-skill  # Creates proper structure
```

### "Link not supported"

`doctor` 會在系統暫存目錄（Windows 上是 `%TEMP%`，其他系統是 `$TMPDIR` 或 `/tmp`）裡連結一個測試資料夾。在 Windows 上這個連結是 NTFS junction，不需要系統管理員權限，也不需要開發人員模式，所以開啟開發人員模式無法解決這個錯誤。訊息中的 `junction error:` 那一行會顯示 Windows 拒絕的原因。請確認暫存目錄：

1. 位於本機的 NTFS 磁碟，而不是 FAT32、exFAT 或網路共用資料夾（junction 只能在 NTFS 上使用）
2. 你的帳號有寫入權限，且沒有被防毒或安全軟體封鎖

這項檢查不會測試檔案連結。沒有開發人員模式時，會連結單一檔案的 agents 與 extras 會改為複製；請參閱 [Windows 疑難排解](../../troubleshooting/windows.md#file-links-need-windows-developer-mode-copying-instead)。

## 有問題時的範例輸出

```
Environment
✓ Config       ~/.config/skillshare/config.yaml
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Links        supported
! Git          3 uncommitted changes
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified
! Skills without SKILL.md: test-dir, temp

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
! codex     skills  linked · merge · needs sync
✓ cursor    skills  merged · merge · 6 shared
! claude    1 skill not synced · 2/3 linked
✗ cursor: 2 broken symlinks: old-skill, removed-skill

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        2 items, 45.2 KB · oldest 3 days

Version
✓ CLI          1.2.0
✓ Skill        0.16.0
  Update       v1.2.0 → v1.3.0 available

✗ 1 error, 5 warnings · 0.6s

Next
  skillshare sync          bring the targets up to date
  brew upgrade skillshare  update to v1.3.0
```

透過 `nix profile` 安裝時，Next 行顯示 `nix profile upgrade skillshare`。由 NixOS 或 Home Manager 提供 skillshare 時，Update 行會提示更新 Nix 設定並重新建置，不顯示對應的 Next 行。

透過 uv、pipx 或 pip 安裝時，Next 行顯示對應安裝工具的指令，例如 `uv tool upgrade skillshare-cli`。

## 結束代碼

| 條件 | 結束代碼 |
|-----------|-----------|
| 所有檢查通過（或只有警告） | `0` |
| 任一檢查為 `error` 狀態 | `1` |

## JSON 輸出

全域模式會警告 `config.yaml` 中無法辨識的鍵。例如，請將 `targets.claude.skills.excludes` 改成 `targets.claude.skills.exclude`。拼錯的鍵不會生效，同步時仍可能複製或連結原本要排除的技能。JSON 檢查項目為 `config_unknown_keys`。

在全域模式下，如果 `sources` 覆蓋舊欄位，`skillshare doctor` 會發出警告。請更新巢狀設定值並移除多餘的舊欄位。 `sources.skills` → `source`, `sources.agents` → `agents_source`, `sources.extras` → `extras_source`. (`--json` → `shadowed_source_settings`)

在 CI pipelines 與自動化中使用 `--json` 取得機器可讀輸出：

```bash
skillshare doctor --json
```

```json
{
  "checks": [
    { "name": "source", "status": "pass", "message": "Source: ~/.config/skillshare/skills (12 skills)" },
    { "name": "skillignore", "status": "pass", "message": ".skillignore: 3 patterns, 2 skills ignored", "details": ["test-*", "vendor/", "!important", "---", "test-draft", "vendor/lib"] },
    { "name": "sync_drift", "status": "warning", "message": "claude: 1 skill(s) not synced (7/8 linked)", "details": ["new-skill"] },
    { "name": "shared_target_paths", "status": "warning", "message": "1 shared target path(s) — enabled targets writing to the same directory may produce duplicate skills in runtime pickers", "details": ["~/.agents/skills ← universal, warp"], "suggestions": ["Choose one authoritative target for ~/.agents/skills; preview removing duplicate targets with `skillshare target remove <name> --global --dry-run` (currently: universal, warp)."] },
    { "name": "broken_symlinks", "status": "error", "message": "cursor: 1 broken symlink(s)", "details": ["old-skill"] }
  ],
  "summary": { "total": 14, "pass": 12, "warnings": 1, "errors": 1, "info": 0 },
  "version": { "current": "0.17.4", "latest": "0.18.0", "update_available": true }
}
```

檢查狀態：`pass`、`warning`、`error`、`info`。`info` 狀態用於既非通過也非失敗的資訊性檢查（例如找不到 `.skillignore`）。Info 檢查會計入 `total`，但不會計入 `pass`、`warnings` 或 `errors`。

部分警告類檢查（例如 `shared_target_paths`、`cross_target_discovery`）還會包含一個可選的 `suggestions` 陣列，提供可執行的補救步驟。若無建議可提供，此欄位會省略。

`cross_target_discovery` 還會在可選的 `overlaps` 陣列列出重疊，每個目標額外讀取的資料夾一項：`scanner`、寫入方 `targets`、`path`、從那裡載入的 `skills`、無法判斷時的 `unknown`、關掉 scanner 的 Skills 同步也不會少 skill 時的 `turn_off_skills`，以及能用環境變數讓工具略過該資料夾時的 `skip_var`。`details` 的最後幾行逐項描述同樣的重疊。

### CI 範例

```bash
# Fail pipeline if doctor finds errors
skillshare doctor --json | jq -e '.summary.errors == 0'

# Extract warnings for notification
skillshare doctor --json | jq '[.checks[] | select(.status == "warning")]'
```

:::tip Web Dashboard
Web dashboard（`skillshare ui`）中 **Settings** 底下的 **Health** 分頁顯示與 `doctor --json` 相同的檢查，依類別列出並具備篩選開關。被回報多次的檢查（例如每個失效連結各回報一次 bundled reference）只顯示為一項；選取後可看到依檔案分組的所有結果。此頁面以檢查而非結果計數，因此合計可能少於 `doctor` 的摘要。
:::

## 另請參閱

- [status](/docs/reference/commands/status) — 快速狀態檢查
- [sync](/docs/reference/commands/sync) — 修復同步問題
- [upgrade](/docs/reference/commands/upgrade) — 更新 CLI 與 skill
