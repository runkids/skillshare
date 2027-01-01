---
sidebar_position: 3
---

# uninstall

從 source 目錄移除一個或多個 skills 或 tracked repositories。Skills 會先移到 trash，保留 7 天後才會自動清除。

在這台機器上沒有資料夾的 skill 或 tracked repo 只會移除中繼資料；請參閱[沒有資料夾的 skill](#skills-without-a-folder)與[追蹤儲存庫](#tracked-repositories)。

```bash
skillshare uninstall my-skill              # 移除單一 skill
skillshare uninstall ./my-skill            # 僅移除 source 頂層的那個
skillshare uninstall a b c --force         # 一次移除多個 skills
skillshare uninstall --all                 # 移除所有已啟用的 skills
skillshare uninstall --group frontend      # 移除某個群組中的所有 skills
skillshare uninstall team-repo             # 移除 tracked repository（_ 前綴為選填）
```

使用 `./name` 時，source 頂層的資料夾 `name` 會優先於 tracked 儲存庫 `_name`。

## 何時使用

- 移除不再需要的 skills（會移到 trash 保留 7 天）
- 清理已停止使用的 tracked repository
- 一次批次移除整個群組的 skills
- 用 `--all` 一次移除**所有**已啟用的 skills

```text
$ skillshare uninstall css-review
  frontend/css-review  ~/.config/skillshare/skills/frontend/css-review · 1 file
✓ Uninstall frontend/css-review → trash, kept 7 days

Next
  skillshare sync --global                      remove it from claude, cursor
  skillshare trash restore frontend/css-review  undo
```

## 發生了什麼

```mermaid
flowchart TD
    TITLE["skillshare uninstall"]
    S1["1. Resolve targets"]
    S2["2. Pre-flight checks"]
    S3["3. Confirm and move to trash"]
    TITLE --> S1 --> S2 --> S3
```

source 中因此清空的資料夾也會一併移除，但 source 資料夾本身會保留。

移除最後一個使用某個 [CLI 安裝指令](./install.md#cli-skills)的 skill 時，這台電腦對該指令的同意也會一起撤回。還原該 skill 後，`update` 會先詢問，再執行指令。

## 選項

| 旗標 | 說明 |
|------|-------------|
| `--all` | 從 source 移除**所有**已啟用的 skills（需要確認） |
| `--group, -G <name>` | 移除某個群組下的所有 skills（前綴比對，可重複使用） |
| `--force, -f` | 跳過確認並忽略未提交的變更 |
| `--dry-run, -n` | 預覽而不實際變更 |
| `--project, -p` | 使用目前目錄的專案層級設定 |
| `--global, -g` | 使用全域設定（`~/.config/skillshare`） |
| `--json` | 以 JSON 輸出並跳過確認；有未提交變更的 tracked repositories 仍需要 `--force` |
| `--help, -h` | 顯示說明 |

## JSON 輸出

```bash
skillshare uninstall my-skill another-skill --json
```

```json
{
  "removed": ["my-skill", "another-skill"],
  "failed": [],
  "skipped": 0,
  "dry_run": false,
  "duration": "0.089s"
}
```

選填的 `record_only` 陣列是 `removed` 中沒有 checkout、skill 資料夾或 agent 檔案、僅移除紀錄的名稱子集。這些名稱沒有 trash 項目，無法透過 trash 復原；其他成功移除的項目會移入 trash。`dry_run: true` 時，兩個陣列皆表示預計操作，尚未移除任何內容。子集為空時會省略 `record_only`。 CLI uninstall 日誌也使用選填的 `record_only` 子集；JSON 預覽會在日誌中加入 `dry_run: true`。

搭配 `--dry-run` 可預覽：

```bash
skillshare uninstall --all --json --dry-run
```

無法解析的輸入及其原因也會列入 `failed`，包括 dry-run 和沒有任何輸入可解析的請求。

所有 skill 都解除安裝失敗時，指令會以非零狀態結束，`error` 欄位列出每個 skill 及其原因；只有部分失敗時，它們會連同原因列在 `failed`，指令以 0 結束。`uninstall agents --json` 只要有 agent 失敗就會以非零狀態結束，把失敗的名稱列在 `failed`，並在 `error` 中說明每一個的原因。JSON 輸出在 project mode（`-p`）也能使用。

## 多個 Skills

用一個指令移除多個 skills：

```bash
skillshare uninstall alpha beta gamma --force
```

當部分 skills 找不到時，指令會**跳過並顯示警告**，繼續移除其餘的。只有當**所有**指定的 skills 都無效時，指令才會失敗。

### Glob Patterns

Skill 名稱支援 glob patterns（`*`、`?`、`[...]`）以進行批次移除：

```bash
skillshare uninstall "core-*"              # 移除所有符合 core-* 的 skills
skillshare uninstall "test-?" --force      # 單一字元萬用字元
skillshare uninstall "core-*" "util-*"     # 多個 patterns
```

Glob 比對不分大小寫：`"Core-*"` 會比對到 `core-auth`、`CORE-DB` 等。

完全相同的名稱優先於模式。如果有名為 `b[2]` 和 `b2` 的 skill，`uninstall "b[2]"` 只會移除 `b[2]`。

:::note 僅比對頂層
Glob patterns 只會比對 source 資料夾中的**頂層目錄名稱**。巢狀 skills（例如 `frontend/react-hooks`）不會被 `"react-*"` 比對到 — 請用 `--group frontend` 來鎖定子目錄中的 skills。
:::

`--group` 會拒絕像 `_dev-skills` 這樣[已跟進的 source 連結](../targets/configuration.md#follow_source_links)，因為它會把每個 skill 都從真實的 checkout 移出。要移除連結項目請用 `skillshare unlink _dev-skills`，或指定 skill 名稱（`skillshare uninstall _dev-skills/foo`）把它們從 checkout 丟進垃圾桶。

如果連結資料夾的根目錄包含 `SKILL.md`，uninstall 會拒絕移除該根層 skill，因為移動它會移除連結，讓所有巢狀 skills 也從列表消失。請用 [`unlink`](./unlink.md) 只移除連結，checkout 保持不變。用多個名稱、glob、`--group` 或 `--all` 同時選到其他 skill 時，這個根層 skill 會帶警告被跳過（使用 `--json` 時列入 `failed`），其餘照常 uninstall。

## 移除全部

用 `--all` 一次移除 source 目錄中每個已啟用的 skill：

```bash
skillshare uninstall --all                 # 互動式確認
skillshare uninstall --all --force         # 跳過確認
skillshare uninstall --all -n              # 預覽將被移除的內容
```

`--all` 會保留在 source 自己的 `.skillignore` 或 `.skillignore.local` 中停用的 skills，以及內部巢狀包含這類 skill 的 skill；包含這類 skill 的 tracked repository 或已跟進的 source 連結則會整個保留。僅被 tracked repository 自己的 `.skillignore` 隱藏的 skill，在該 repository 中還有其他已啟用的 skill 時，會隨 repository 一起移除。要移除保留下來的 tracked repository，請指定該 repository 的名稱，而不是其中 skill 的名稱。

`--all` 不能與 skill 名稱或 `--group` 一起使用。

:::tip Shell glob 保護
不加引號執行 `skillshare uninstall *` 會讓 shell 把 `*` 展開成目前目錄中的檔名。skillshare 會偵測到這個情況並建議改用 `--all`。請務必為萬用字元加上引號（`"*"`）或改用 `--all`。
:::

## 群組移除

當你解除安裝一個包含子 skills 的目錄時，skillshare 會自動偵測它是一個**群組**，並在要求確認前顯示其路徑和包含的 skill 數量：

```
  feature-radar  ~/.config/skillshare/skills/feature-radar · group, 5 skills
? Uninstall group feature-radar? moved to trash for 7 days   Yes   No
```

`--group` 旗標會使用**前綴比對**移除某目錄下的所有 skills：

```bash
# 移除 frontend/ 下的所有 skills
skillshare uninstall --group frontend

# 也會移除巢狀 skills：frontend/react/hooks、frontend/vue/composables
skillshare uninstall --group frontend --force

# 預覽將被移除的內容
skillshare uninstall --group frontend --dry-run
```

以一個整體安裝的資料夾，例如包含多個 skills 的本機資料夾（`skillshare install ./pack --into team`），除非其中包含 tracked repo，否則會算作一個項目。`--group team` 會將 `team/pack` 列為一項，並連同其中所有內容一起移除；`skillshare trash restore team/pack` 可將其全部還原。

執行群組移除時（包括自動偵測到的目錄群組），每個被移除的成員在 `.metadata.json` 中的安裝紀錄也會被移除；在 project mode 下，還會從 `.skillshare/config.yaml` 的 `skills:` 清單移除。

你可以把定位參數的名稱與 `--group` 混用，甚至可以多次使用 `-G`：

```bash
# 混合名稱與群組
skillshare uninstall standalone-skill -G frontend -G backend --force

# 重複項目會自動去除
skillshare uninstall frontend/hooks -G frontend --force  # hooks 只會被移除一次
skillshare uninstall frontend frontend/hooks --force  # 只移除一次 frontend，包含其中的 hooks
```

## 外掛 bundle 的 skill

由已 unpack 的外掛 bundle 擁有的 skill，在該 bundle 仍列於 `bundles:` 時不能 uninstall，否則下一次 `skillshare plugin update` 會再次安裝它。`--force` 無法繞過。指令會這樣失敗：

```text
skill "alpha" comes from unpacked plugin bundle "own-probe" and cannot be uninstalled; deselect it from the bundle with: skillshare plugin unpack <source> --name own-probe --skills <the skills to keep>
```

在 dashboard 中，這些 skill 不顯示 Uninstall；請改用 Plugins 頁面上外掛選單裡的 "Choose skills and MCP servers…"。API 以 `bundle_skill` 代碼拒絕。

給出多個名稱、glob、`--group` 或 `--all` 時，bundle 的 skill 會帶警告被跳過（使用 `--json` 時列入 `failed`），其餘照常 uninstall。已用 `plugin remove` 移除 bundle 的 skill 是一般 skill，可以 uninstall。

## 沒有資料夾的 skill {#skills-without-a-folder}

skill 可能有紀錄卻沒有資料夾，例如 `skillshare install` 連不上其來源時。以完整的紀錄路徑（例如 `frontend/hooks`）執行 `skillshare uninstall <name>`，只會移除紀錄與其稽核接受項目。skill 檔案不會刪除，也不會移到 trash，因此無法用 `trash restore` 復原。該路徑底下另有紀錄的 skill（例如 `frontend/hooks/extra`）會保留。Glob、`--all` 和 `--group` 不會選取這些紀錄。

在 project mode 下，同一個指令會移除 `.skillshare/config.yaml` 中的項目，以及 `.skillshare/skills.lock.json` 中的釘選；即使該 skill 或 tracked repo 從未在這台機器上安裝過也一樣。這兩個檔案是共用的，因此隊友之後也不會再安裝它。

如果你手動把 skill 移到其他資料夾且沒有改過內容，`uninstall` 可以用舊名稱找到移動後的資料夾，並連同紀錄一起移到 trash。如果改過內容，則只移除紀錄，資料夾會保留。

## Tracked Repositories

對於既有 checkout（包含指向 Git checkout 的連結）：

- 會檢查未提交的變更（用 `--force` 可覆蓋）；選擇儲存庫所在的資料夾或使用 `--all` 時也會檢查，有變更時整個資料夾都會保留
- 當 skillshare 無法讀取該儲存庫的 git status 時，會以 `failed to check git status` 失敗；批次中的其他項目仍會被移除，`--force` 會略過此檢查
- 自動從 `.gitignore` 移除該項目
- 解除安裝時 `_` 前綴為選填
- 用 `--into` 安裝的 repo 以路徑命名，例如 `devops/_team-skills`
- `--into` repo 最後一段的 `_` 也可以省略：`devops/team-skills` 會解析為 `devops/_team-skills`。輸入路徑上既有的 skill 或資料夾優先；要移除 repo，請使用含 `_` 的完整路徑。短名稱匹配多個項目時會失敗，必須指定完整路徑。
- tracked repo 裡的 skill 或資料夾不能單獨移除，加上 `--force` 也一樣；指令會以 `inside a tracked repo; uninstall the repo instead` 失敗。位於 followed source link 底下的 skill 仍可逐一移除

```bash
skillshare uninstall _team-skills        # 含前綴
skillshare uninstall team-skills         # 不含前綴（自動偵測）
skillshare uninstall _team-skills --force # 強制移除，即使有未提交的變更
skillshare uninstall devops/_team-skills # 用 --into devops 安裝的 repo
skillshare uninstall devops/team-skills  # 同一個 repo（除非此路徑已存在）
```

- 在 global mode 中，可以明確指定名稱來移除沒有 checkout 的追蹤宣告（路徑不存在、一般資料夾或非 checkout 連結）。不會連線至來源，因此來源無法存取時也適用。只移除紀錄及其稽核接受紀錄，佔用路徑的內容和 `.gitignore` 不變，不檢查 Git，也不移到垃圾桶，無法透過 `trash restore` 復原。請使用含 `_` 的標準名稱或記錄的完整路徑，如 `skillshare uninstall devops/_team-skills -g`；簡寫可能選中既有 skill 或資料夾。glob、`--all` 和 `--group` 不會選中沒有 checkout 的宣告。project mode 請參閱[沒有資料夾的 skill](#skills-without-a-folder)。

手動刪除 checkout 會保留 global 宣告。若想還原而非移除宣告，請在來源可存取，且目的路徑空閒或存有[缺少 `.git` 的 repo 檔案](/docs/understand/tracked-repositories#files-without-git)時執行 `skillshare install -g`。後續 `install` 或 reconcile 若走訪宣告路徑上有跟隨的非 checkout 連結，會將它正規化為一般紀錄（`Tracked=false`），此後一般解除安裝會把佔用路徑的內容移到垃圾桶。一般資料夾、不存在的路徑、未跟隨或無法使用的連結不會被這樣正規化。

手動刪除檔案的 agent 或 tracked agent repo 也會保留紀錄，`install -g` 會把它裝回來。`skillshare uninstall agents <name>`、`--group` 與 `--all` 也會移除這種紀錄，不會有任何內容移到垃圾桶。只是同名的其他 agent 會保留。`--all` 會保留被 `.agentignore` 停用的 agents 的紀錄。

## 範例

```bash
# 移除單一 skill
skillshare uninstall my-skill

# 移除多個 skills
skillshare uninstall skill-a skill-b skill-c --force

# 移除所有已啟用的 skills
skillshare uninstall --all
skillshare uninstall --all --force
skillshare uninstall --all -n              # 預覽

# 依群組移除
skillshare uninstall --group frontend --force

# 預覽移除
skillshare uninstall my-skill --dry-run
skillshare uninstall --group frontend -n

# 移除 tracked repository
skillshare uninstall team-repo

# 混合名稱與群組
skillshare uninstall my-skill -G frontend --force
```

## 安全性

解除安裝的 skills 會被**移到 trash**，而非永久刪除：

- **位置：** `~/.local/share/skillshare/trash/`（global）或 `.skillshare/trash/`（project）
- **保留期：** 7 天，之後自動清除
- **重新安裝提示：** 如果該 skill 是從遠端來源安裝的，會顯示重新安裝的指令
- **還原：** 用 `skillshare trash restore <name>` 從 trash 中復原

單一 skill（詳細）：

```
  my-skill  ~/.config/skillshare/skills/my-skill · 2 files
✓ Uninstall my-skill → trash, kept 7 days

Next
  skillshare sync --global                          remove it from claude, cursor
  skillshare trash restore my-skill                 undo
  skillshare install github.com/user/repo/my-skill  reinstall it later
```

多個 skills（批次）：

```
Failed
✗ bad-skill  failed to move to trash: ...

Removed
✓ pdf       skill
✓ tdd       skill
✓ security  group, 2 skills

! Uninstalled 3, 1 failed · 0.1s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

大批次會使用精簡格式：

```
Failed
✗ bad-a     failed to move to trash: permission denied
✗ bad-b     failed to move to trash: permission denied

Removed
✓ 920 uninstalled

! Uninstalled 920, 2 failed · 1.2s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

若要還原不小心解除安裝的 skill：

```bash
skillshare trash list                  # 查看 trash 中的內容
skillshare trash restore my-skill      # 還原到 source
skillshare sync                        # 同步回 targets
```

## 解除安裝之後

執行 `skillshare sync` 以從所有 targets 移除該 skill：

```bash
skillshare uninstall old-skill
skillshare sync  # 從 Claude、Pi 等移除
```

## Project Mode

從專案的 `.skillshare/skills/` 解除安裝 skills 或 tracked repos：

```bash
skillshare uninstall my-skill -p                  # 移除一個 skill
skillshare uninstall a b c -p -f                  # 移除多個 skills
skillshare uninstall --all -p -f                   # 移除所有已啟用的專案 skills
skillshare uninstall --group frontend -p -f        # 移除一個群組
skillshare uninstall team-skills -p                # Tracked repo（_ 前綴為選填）
```

在 project mode 中，uninstall 會：
- 把 skill 目錄移到 `.skillshare/trash/`（保留 7 天）
- 從 `.skillshare/config.yaml` 的 `skills:` 清單移除該 skill 項目（適用於 remote skills）
- 從 `.skillshare/.gitignore` 移除該項目（適用於 remote/tracked skills）
- 從 `.skillshare/skills.lock.json` 移除該 skill 的釘選（若是群組，則移除其下的每個釘選）
- 對於 tracked repos：檢查未提交的變更，並在無法讀取 git status 時失敗（用 `--force` 可同時覆蓋兩者）
- `_` 前綴為選填 — 會自動偵測
- 用 `--into` 安裝的 repo 與 global mode 相同：`devops/team-skills -p` 會解析為 `devops/_team-skills`，tracked repo 裡的 skill 或資料夾不能單獨移除

```bash
skillshare uninstall pdf -p
skillshare sync
git add .skillshare/ && git commit -m "Remove pdf skill"
```

## Agent 支援

使用 `uninstall agents` 來解除安裝 agents 而非 skills：

```bash
skillshare uninstall agents tutor              # 移除一個 agent
skillshare uninstall agents tutor reviewer -f  # 移除多個 agents
skillshare uninstall agents _team-agents       # Remove a tracked agent repo
skillshare uninstall agents --all              # 移除所有 agents
```

Agent 解除安裝遵循與 skills 相同的 trash 保留行為（移到 trash，保留 7 天）。`--all` 會保留被 `.agentignore` 停用的 agents；要移除它們，請指定名稱或使用 `--group`。指定 agent 的路徑（`archive/reviewer`）或 flat name 時，會選中該 agent，即使它已停用；兩者都符合時，路徑優先；多個 agents 共用同一個 agent 名稱時，只寫名稱會優先選中已啟用的那個。背景說明見 [Agents](/docs/understand/agents)。

在專案中，這也會把該 agent 從 `config.yaml` 的 `agents:` 與 `agents.lock.json` 中移除，即使它的檔案不在你的機器上。提交這兩個檔案，隊友就不會再取得它。

tracked agent repo 會整個移除，因此請指定 repo 名稱（`_team-agents`，`_` 可省略）。不能單獨移除 repo 裡的某個 agent，也不能用 `--group` 指定 repo 內的子資料夾。與 skills 相同，有未提交變更的 repo 需要 `--force`；只用 `--json` 不會略過這項檢查。只要 tracked repo 裡有一個已啟用的 agent，`--all` 就會移除整個 repo，包括其中停用的 agents；沒有已啟用 agent 的 repo 會保留。

## 另見

- [install](/docs/reference/commands/install) — 安裝 skills
- [list](/docs/reference/commands/list) — 列出已安裝的 skills
- [trash](/docs/reference/commands/trash) — 管理 trash 中的 skills
- [Project Skills](/docs/understand/project-skills) — Project mode 概念
- [Agents](/docs/understand/agents) — Agent 概念
