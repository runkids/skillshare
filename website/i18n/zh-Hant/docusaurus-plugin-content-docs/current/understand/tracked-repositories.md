---
sidebar_position: 4
---

# Tracked Repositories

用 `--track` 安裝的 Git repos，方便團隊共享與輕鬆更新。

:::tip 這在什麼時候重要？
Tracked repos 是組織分發共享 skills 的方式。用 `--track` 安裝一次，之後只要一個指令就能更新。變更會從維護者的 repo 流向每一位團隊成員。
:::

## 總覽

Tracked repositories 是被 clone 進你 source 中的 git repos，並保留其 `.git` 目錄。這讓你能：

- **團隊共享**：每個人都安裝同一個 repo
- **輕鬆更新**：`skillshare update <name>` 會執行 git pull
- **版本控制**：追蹤你目前所在的 commit

```mermaid
flowchart TD
    GH["GitHub: team/shared-skills"]
    SRC["Source: _team-skills/"]
    GH -->|"install --track"| SRC
```

---

## 一般 Skills 與 Tracked Repos 的差異

| 面向 | 一般 Skill | Tracked Repo |
|--------|---------------|--------------|
| Source | 複製到 source | 以 `.git` 一併 clone |
| 更新 | `install --update` | `update <name>`（git pull） |
| 前綴 | 無 | `_` 前綴 |
| 巢狀 skills | 扁平化 | 以 `__` 扁平化 |

---

## 安裝 Tracked Repo {#installing-a-tracked-repo}

```bash
skillshare install github.com/team/shared-skills --track
skillshare sync
```

**會發生什麼事：**
1. Repo 會被 clone 到 `~/.config/skillshare/skills/_team-shared-skills/`
2. `.git` 目錄會被保留
3. Clone 目錄會被加入受管理的 `.gitignore` 區塊，讓它保持機器本機、不會被當成巢狀 git repository 被 commit 進去
4. 整個 repo 會用當前生效的安裝門檻（`--threshold`，未指定時取 `audit.block_threshold`，再未設定時取 `audit.profile` 的等級）進行安全稽核
5. 巢狀 skills 會被扁平化，供 AI CLI 使用

若發現項目達到門檻，安裝會被封鎖，除非使用 `--force`。掃描無法執行時同樣會被封鎖，即使使用 `--force`。被封鎖時，skillshare 會自動移除已 clone 的 repo；若清理失敗，指令會回報確切路徑供手動清理。

帶子目錄的來源（例如 `github.com/team/shared-skills/skills/pdf`）只會 clone 該子目錄（sparse checkout），仍然放在 `_team-shared-skills` 中。一個 repository 只有一個被追蹤的資料夾，因此再追蹤同一 repository 的第二個子目錄會被拒絕：錯誤訊息會說明如何不使用 `--track` 安裝該 skill。`--track --force` 會用新的子目錄取代現有 checkout，並警告被捨棄的是哪個子目錄。若要從同一 repository 保留多個 skill，請不使用 `--track` 安裝，例如 `skillshare install team/shared-skills --skill pdf,docx`。

---

## 底線前綴

Tracked repos 會以 `_` 為前綴，以便與一般 skills 區分：

```
~/.config/skillshare/skills/
├── my-skill/           # Regular skill (no prefix)
├── code-review/        # Regular skill
└── _team-skills/       # Tracked repo (underscore prefix)
```

資料夾名稱取自擁有者與 repo（`_<owner>-<repo>`），所以 `alice/skills` 和 `bob/skills` 會分別安裝成 `_alice-skills` 與 `_bob-skills`，不會互相衝突。要換名稱可以用 `--name`。先前安裝的 repo 維持原本的名稱。

用 `--into` 安裝的 tracked repo 會放在資料夾裡，例如 `devops/_team-skills/`。它仍然視為一個 repo：裡面的 skills 會歸在它底下，`status` 會計入這些 skills，更新或解除安裝時使用 `devops/_team-skills` 這個名稱。`_` 資料夾只有在是 git clone 出來的，或者位於第一層、缺少 Git 資料但仍被記錄為 tracked 時，才算 tracked repo，所以像 `_drafts/` 或 `devops/_drafts/` 這樣的一般資料夾仍是普通資料夾。

---

## 巢狀 Skills 與自動扁平化 {#nested-skills--auto-flattening}

Skill repos 經常把 skills 組織在資料夾中。skillshare 會自動為 AI CLI 將它們扁平化：

```
SOURCE                              TARGET
(your organization)                 (what AI CLI sees)
────────────────────────────────────────────────────────────
_team-skills/
├── frontend/
│   ├── react/          ───►   _team-skills__frontend__react/
│   └── vue/            ───►   _team-skills__frontend__vue/
├── backend/
│   └── api/            ───►   _team-skills__backend__api/
└── devops/
    └── deploy/         ───►   _team-skills__devops__deploy/

• Tracked repository names start with _ (local names can too)
• __ (double underscore) = path separator
```

### 為什麼要自動扁平化？

| 好處 | 說明 |
|---------|-------------|
| **AI CLI 相容性** | 多數 AI CLI 預期 skills 位於扁平目錄，而非巢狀資料夾 |
| **保留組織結構** | 在 source 中保留邏輯性的資料夾結構，同時滿足 CLI 的要求 |
| **可追溯性** | 扁平化後的名稱能顯示來源路徑（例如 `_team__frontend__react` → 來自 `_team/frontend/react/`） |
| **無需手動處理** | skillshare 在 sync 期間自動完成轉換 |

**你負責組織，skillshare 負責適配。** 用任何資料夾結構撰寫 skills，它們都能到處運作。

:::tip
自動扁平化適用於**所有 skills**，不只是 tracked repos。你也可以用資料夾整理自己的個人 skills。詳見 [Organize with Folders](/docs/understand/source-and-targets#organize-with-folders-auto-flattening)。
:::

Tracked repo 中的 `.claude/skills/`、`.agents/skills/` 等 target 目錄通常放的是 repo 中 skills 的副本，所以 sync 會跳過它們。例外是 skills 只放在根目錄 `.agents/skills/` 的 repo：這些 skills 會被發現，例如 `_psychopomp/.agents/skills/explainer-motion/` 會同步為 `_psychopomp__.agents__skills__explainer-motion`。

---

## 全新 Clone 之後的復原 {#rehydrating-after-a-fresh-clone}

Tracked repo 的 clone 目錄被刻意排除在 git 之外，因為它們自己含有 `.git` 目錄。如果你在新機器上 clone 或 pull 你的 skillshare source repo，`.metadata.json` 可能已經宣告了 tracked repos，但 `_team-skills/` 這個 clone 目錄卻還不存在。

執行不帶參數的 install，可以從 metadata 重新建立缺少的 tracked repo clone：

```bash
skillshare install
skillshare sync
```

Project mode 則執行：

```bash
skillshare install -p
skillshare sync -p
```

`status --json`、`check`、`update` 與 `doctor --json` 會回報缺少 clone 或 `.git` 的 tracked repo，並建議使用 `skillshare install`，而非靜默忽略。

### 同步後缺少 `.git` 的檔案 {#files-without-git}

Syncthing 之類的檔案同步工具可能只把 tracked repo 的檔案帶到另一台機器，而沒有帶上 `.git`。此時同一個 `install` 指令會補上 Git 資料。它會將資料夾與 upstream（使用 `-p` 時為鎖定檔中的 commit）比對並進行稽核；除被忽略的檔案、`.DS_Store` 等未追蹤的作業系統檔案以及 repo 根目錄下未追蹤的 `.skillignore.local`（皆原樣保留）外，如果所有檔案都一致，就會加入 `.git`，不重寫 repo 的任何檔案。否則資料夾維持原狀，並列出最多 20 個不一致的路徑。`--force` 只能略過稽核的阻擋，不能略過這項比對。

如果檔案不一致是因為它們同步自較舊的 commit，請在有 `.git` 的機器上執行 `skillshare update`，等同步完成後再次執行 `install`。如果 repo 是從子目錄安裝的，不要讓其檔案與整個 repo 一致，而應使用 `skillshare install <url>//<subdir> --track --name <name> --force` 重新安裝。

---

## 更新 Tracked Repos

### 單一 repo

```bash
skillshare update _team-skills
skillshare sync
```

### 所有 tracked repos

```bash
skillshare update --all
skillshare sync
```

**會發生什麼事：**
```text
檢查分支 → 隔離候選 → git pull → 稽核 → 發布核准的 commit
```

檢出分支與所記錄分支不同、或處於 detached HEAD 的儲存庫會被略過：pull 會把 upstream 合併進該分支。參見 [update — 處理衝突](/docs/reference/commands/update#處理衝突)。

**更新期間的安全行為：**
- 在隔離候選中拉取與稽核；既有 target 連結繼續讀取正式 checkout。
- 保留 sparse-checkout 的選取範圍與既有 integrity hashes。目標在候選內但不存在的 symlink 會被接受，例如根目錄檔案指向被 sparse checkout 排除的目錄。指向候選之外，或因其他原因（例如循環）無法解析的 symlink，會視為掃描錯誤拒絕更新。指向候選之外或其 `.git` 資料夾的連結，即使指定 `--skip-audit` 也會拒絕更新，與首次安裝相同。
- 封鎖與否依生效門檻決定（預設為 `audit.block_threshold`，未設定時取 `audit.profile` 的等級，或依指令覆寫的 `--threshold`/`-T`）。
- 在 TTY 模式下，`skillshare update` 會在發現達到門檻時提示確認；非 TTY 模式下預設拒絕候選。
- 拒絕候選或掃描出錯時，正式 checkout 與 metadata 保持不變。`--force` 不能覆寫掃描錯誤；`--skip-audit` 停用掃描。
- 核准後發布已稽核的確切 commit，不再從上游拉取。發布並非多檔案原子切換。

---

## 解除安裝

```bash
skillshare uninstall _team-skills
```

對於既有 checkout（包含指向 Git checkout 的連結）：

**會發生什麼事：**
1. 檢查是否有未 commit 的變更；若有變更或無法讀取 git status，就會停止（可用 `--force` 覆寫）
2. 將該目錄移到垃圾桶（保留 7 天）
3. 下次 `sync` 時，會從 targets 移除對應的 symlink

在 global mode 中，可以明確指定名稱來移除沒有 checkout 的追蹤宣告（路徑不存在、一般資料夾或非 checkout 連結）。不會連線至來源，因此來源無法存取時也適用。只移除紀錄及其稽核接受紀錄，佔用路徑的內容和 `.gitignore` 不變，不檢查 Git，也不移到垃圾桶，無法透過 `trash restore` 復原。請使用含 `_` 的標準名稱或記錄的完整路徑，如 `skillshare uninstall devops/_team-skills -g`；簡寫可能選中既有 skill 或資料夾。glob、`--all` 和 `--group` 不會選中沒有 checkout 的宣告。project mode 請參閱[沒有資料夾的 skill](../reference/commands/uninstall.md#skills-without-a-folder)。

手動刪除 checkout 會保留 global 宣告。若想還原而非移除宣告，請在來源可存取，且目的路徑空閒或存有[缺少 `.git` 的 repo 檔案](/docs/understand/tracked-repositories#files-without-git)時執行 `skillshare install -g`。後續 `install` 或 reconcile 若走訪宣告路徑上有跟隨的非 checkout 連結，會將它正規化為一般紀錄（`Tracked=false`），此後一般解除安裝會把佔用路徑的內容移到垃圾桶。一般資料夾、不存在的路徑、未跟隨或無法使用的連結不會被這樣正規化。

`unlink` 也會移除該連結名稱及其下的安裝紀錄、稽核接受紀錄和 target 覆寫設定；連結目標不受影響。在 project mode 中，`config.yaml` 項目和 `skills.lock.json` 中的固定紀錄會保留，因此如果已宣告 skill 的資料夾不存在，之後執行 `install -p` 可能會重新安裝它，包括裝進以同一名稱連結的另一個資料夾。

---

## Project Mode

Tracked repos 在 project mode 下同樣適用。Repo 會被 clone 到 `.skillshare/skills/`，並加入 `.skillshare/.gitignore`（避免 tracked repo 自己的 git 歷史與你的專案 git 衝突）。Project 的日誌（`.skillshare/logs/`）、垃圾桶（`.skillshare/trash/`）、備份（`.skillshare/backups/`）與安裝 metadata（`.skillshare/skills/.metadata.json`）預設也會被忽略。

安裝 tracked repo 會自動在 `.skillshare/config.yaml` 中記錄 `tracked: true`，讓新加入的團隊成員透過 `skillshare install -p` 就能取得正確的 clone 行為：

```yaml
skills:
  - name: _team-shared-skills
    source: github.com/team/shared-skills
    tracked: true
```

```bash
# Install tracked repo into project
skillshare install github.com/team/shared-skills --track -p
skillshare sync

# Update via git pull
skillshare update team-skills -p
skillshare sync

# Force update (discard uncommitted changes)
skillshare update team-skills -p --force

# Uninstall
skillshare uninstall team-skills -p
```

**目錄結構：**

```
<project-root>/
└── .skillshare/
    ├── .gitignore           # Contains: /logs/, /trash/, skills/.metadata.json, and skills/_team-skills
    └── skills/
        └── _team-skills/    # Tracked repo with .git/ preserved
            ├── .git/
            ├── frontend/ui/
            └── backend/api/
```

如果你刻意想要 commit project 的日誌，可以在 `.skillshare/.gitignore` 受管理區塊之後加上 `!logs/` 與 `!logs/*.log`。

巢狀 skills 的自動扁平化方式與 global mode 相同 — `_team-skills/frontend/ui` 在 targets 中會變成 `_team-skills__frontend__ui`。

---

## 自訂名稱

```bash
skillshare install github.com/team/skills --track --name acme-skills
# Installed as: _acme-skills/
```

`--track --name` 的名稱限制：
- 必須能對應成以 `_` 開頭的 tracked repo 目錄名稱。
- 不能包含路徑分隔符（`/`、`\`）或上層目錄跳脫（`..`）。
- 不合法的名稱會在 clone 前就被拒絕。

---

## 追蹤特定 Branch

你可以追蹤某個 repository 的特定 branch：

```bash
skillshare install github.com/team/skills --track --branch frontend
```

Tracked repo 會 clone 並跟隨指定的 branch。透過 `skillshare update` 更新時，只要該 branch 處於檢出狀態，就會從該 branch 拉取；如果你把檢出切換到其他 branch，`update` 會略過該 repo，直到你切換回來。不帶 `--branch` 時，repo 會記錄 remote 的預設 branch。

若要在多個 branch 上安裝同一個 repo，用 `--name` 避免名稱衝突：

```bash
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

Branch 同樣適用於一般（非 tracked）安裝：

```bash
skillshare install github.com/team/skills --branch develop --all
```

Branch 會被記錄在 skill metadata 中，因此 `skillshare update` 與 `skillshare check` 會自動使用正確的 branch。

若需要可重現的安裝，`--branch` 也接受 tag 或 commit SHA：

```bash
skillshare install github.com/team/skills --branch v1.2.0 --all
skillshare install github.com/team/skills --branch 8f14e45 --all
```

Tag 與 commit SHA 不能搭配 `--track`：tracked repo 是從 branch pull，detached 的 checkout 沒有東西可以 pull。請改用一般安裝來釘選 tag 或 SHA。

---

## 名稱衝突偵測

當多個 skills 共用相同的 `name` 欄位時，sync 會檢查它們在套用 `include`/`exclude` 過濾之後，是否真的落到同一個 target 上。

**過濾已隔離衝突** — 不會輸出任何內容，這些 skills 不會落到同一個 target。

**衝突延伸到同一個 target** — 可採取行動的警告：

```
! 1 duplicate skill names detected; those skills sync under their full path name
  ui                              _team-a/ vs _team-b/
  Rename one of them (its folder and the name in its SKILL.md) or adjust include/exclude filters
```

兩個 skill 仍會送達 target，分別是 `_team-a__ui` 與 `_team-b__ui`。

使用 `target_naming: prefixed` 時，tracked skill 也可能與已使用該前綴名稱的 skill 衝突（`_alpha/prototype` 會變成 `alpha-prototype`）。tracked skill 無法在 `SKILL.md` 中改名，因此 sync 會建議重新命名另一個 skill，或以 `--name` 重新 track 該 repo。

**最佳做法** — 為 skills 加上命名空間，或使用過濾：

```yaml
# 選項 1：資料夾和 SKILL.md 中的名稱一起改
name: team-a-ui

# Option 2: Route with filters (global config)
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]
```

```yaml
# Option 2: Route with filters (project config)
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

完整語法與範例請見 [Target Filters](/docs/reference/targets/configuration#include--exclude-target-filters)。

---

## 另請參閱

- [install](/docs/reference/commands/install) — 用 `--track` 安裝
- [update](/docs/reference/commands/update) — 拉取最新變更
- [check](/docs/reference/commands/check) — 查看可用的更新
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) — 團隊共享指南
