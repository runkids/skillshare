---
sidebar_position: 2
---

# pull

從 git remote 拉取，安裝這台機器缺少的 tracked repo，然後同步到所有 targets。

```bash
skillshare pull              # Pull, install missing tracked repos, and sync
skillshare pull --dry-run    # Preview
skillshare pull --force      # Replace local with remote on first pull
skillshare pull --no-install # Pull and sync without installing missing tracked repos
```

## 何時使用

- 從已推送變更的另一台機器同步 skills
- 取得其他人推送更新後的最新 skills
- 在 `init --remote` 之後於新機器上開始工作

## 執行流程

```mermaid
flowchart TD
    CMD["skillshare pull"]
    CHECK["1. Check repository status"]
    PULL["2. Pull from remote"]
    INSTALL["3. Install missing<br/>tracked repos"]
    SYNC["4. Sync to all targets"]
    CMD --> CHECK --> PULL --> INSTALL --> SYNC
```

## 安裝缺少的 Tracked Repo {#installing-tracked-repos}

一般 skills 已 commit 到 skills repo，所以 pull 本身就會帶來它們。[tracked repo](/docs/understand/tracked-repositories) 是 skills repo 忽略的巢狀 Git checkout，pull 只會帶來它在 `.metadata.json` 裡的記錄。合併之後，`pull` 會用與不帶參數的 [`skillshare install`](/docs/reference/commands/install) 相同的方式，clone 這台機器缺少 checkout 的每個 tracked repo，然後再同步。在新機器上，只要 `pull` 就能拿到另一台機器安裝的 tracked repo。

結果會在拉取的 commits 之後以一行 `Install` 顯示：

```bash
✓ Install   Installed 1 tracked repo (3 skills)
```

- 沒有缺少的 tracked repo 時，不會印出 `Install` 行。
- 資料夾不見的一般 skill 會維持原樣：`pull` 不會重新安裝你刪除的 skill。
- [稽核門檻](/docs/reference/commands/audit)與不帶參數的 `install` 一樣適用。被稽核擋下的 tracked repo 會以 `blocked by security audit` 失敗，不會被安裝：`pull` 無法略過稽核，它的 `--force` 是強制 pull。`Next` 區塊會印出仍要安裝它的指令 `skillshare install <source> --track --kind skill --name <name> [--into <group>] [--branch <branch>] --force -g`，提示為 `install <name> despite the audit, then push`。
- 部分 tracked repo 失敗時（例如來源無法連線），會逐一列出，其餘照常安裝，targets 照常同步，`pull` 以 0 結束。依 `Next` 區塊的提示再執行一次 `skillshare pull` 即可重試；它只會安裝缺少的 tracked repo，不會移除任何東西。缺少的 tracked repo 全部失敗時，`pull` 會以非 0 結束。
- 永遠無法安裝的 tracked repo（例如來源已被刪除）每次 pull 都會重試並回報。`--no-install` 會略過這一步。
- `--dry-run` 會列出這台機器 `.metadata.json` 中已有的缺少 tracked repo（`would install 2 missing tracked repos: _a, _b`），且不寫入任何東西。pull 才會帶進來的 tracked repo 在執行前不會列出。
- 安裝後 skills repo 的 `git status` 仍保持乾淨，所以下一次 `pull` 照常執行。如果 tracked repo 在記錄之後於 upstream 有了變化，還原的副本會與記錄不同，[`skillshare audit`](/docs/reference/commands/audit) 會把它回報為已變更，直到你執行 `skillshare update <repo> -g` 並 push。`pull` 會在提示中列出這類 repo：`_team changed upstream since it was recorded; audit reports the difference until skillshare update _team -g records it and you push`。
- `pull` 絕不會遷移舊版 `registry.yaml`。只要 skills repo 仍有 `registry.yaml` 而沒有 `.metadata.json`，`pull` 與 `push --pull`（以及它們的 `--dry-run`）就不會安裝任何東西，並印出 `registry.yaml is legacy: run skillshare install -g to migrate it and restore tracked repos, then push`。`skillshare install -g` 會把它遷移到 `.metadata.json` 並安裝缺少的 tracked repo，之後再用 `skillshare push` 分享這次遷移。
- 這一步在 `git_root` 為 `skills` 或 `root` 時執行。在 `agents` 或 `extras` 下，`pull` 不會讀取 skills store，也不會安裝 tracked agent repo 與 extras。

[`skillshare log`](/docs/reference/commands/log) 會在 `pull` 或 `push` 條目上顯示已安裝與失敗的名稱（`installed=_team, failed=_broken`）；部分失敗時該條目會標記為 `partial`。

## 選項

| Flag | Description |
|------|-------------|
| `--dry-run, -n` | Preview without making changes; lists only the missing tracked repos already recorded on this machine |
| `--force, -f` | On first pull conflict, replace local skills with remote |
| `--no-install` | Do not install tracked repos that are missing on this machine, for example to get past one that can never install (see [Installing Missing Tracked Repos](#installing-tracked-repos)) |

## Git Root 範圍

`pull` 會操作 `git_root` 設定欄位所選定的目錄（預設為 `skills` source）。範圍對照表參見 [commit — Git Root Scope](./commit.md#git-root-scope)。如果 `git_root` 已變更，但 git repo 仍存在於另一個 scope 的目錄下，`pull` 會印出「Git root mismatch」錯誤，並附上確切的 `git init` / `mv` 修正指令。參見 [init 之後變更 scope](/docs/reference/targets/configuration#git-root)。

拉取完成後（`skills` 與 `root` 會先安裝缺少的 tracked repo），`pull` 會同步該 scope 所涵蓋的內容：`skills` 執行 `sync`，`agents` 執行 `sync agents`，`extras` 執行 `sync extras`，`root` 三者都執行。

Plugins、MCP server 和 hooks 是 `config.yaml` 裡的設定，任何 scope 都不會追蹤它，所以 `pull` 不會帶來也不會套用它們。請參考 [跨機器 Sync — Plugins、MCP 與 Hooks](/docs/how-to/sharing/cross-machine-sync#plugins-mcp-hooks)。

## 先決條件

你的 source 目錄必須是一個帶有 remote 的 git repository：

```bash
# Check if ready:
skillshare status
# Shows: Git: initialized with remote
```

## 本機變更警告

如果你有尚未 commit 的變更，`pull` 會失敗：

```bash
$ skillshare pull
✗ Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash -u
```

解決方法：
```bash
# Option 1: Commit locally first, without pushing
skillshare commit -m "Local changes"
skillshare pull

# Option 2: Push your changes first
skillshare push
skillshare pull

# Option 3: Stash your changes
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

## 兩台機器都有 Commit 時 {#when-both-machines-committed}

如果這台機器有 remote 沒有的 commits，而 remote 也有這台機器沒有的 commits，`pull` 會把兩邊的歷史合併成一個 merge commit，然後再同步。之後 push 就能把合併結果分享出去。

兩台機器每次安裝或更新 skill 時都會改寫 `.metadata.json`，所以這個檔案經常發生衝突。`pull` 會自動解決這些衝突：每個 skill 的條目分開合併，如果兩台機器改了同一個條目，以 `installed_at` 較新的一方為準。

其他檔案的衝突則會讓 pull 停止、復原 merge，並列出衝突的檔案：

```bash
$ skillshare pull
✗ git pull failed
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

Repository 會維持 pull 之前的狀態。要自行解決衝突：

```bash
cd ~/.config/skillshare/skills
git pull --no-rebase             # redo the merge and keep the conflicts
# edit the conflicted files, then
git add . && git commit --no-edit
skillshare push
skillshare sync
```

## 首次 Pull 且已有現存 Skills

在第一次 pull（尚未設定 upstream）時，如果本機 repository 已經有內容（任何目錄，或 `.gitignore` 以外任何已追蹤或未被忽略的檔案），
`pull` 會嘗試進行 **merge** 以合併雙方內容。如果 merge 成功，本機與 remote 的內容都會被保留。只有除此之外沒有任何內容的 repository 才會直接 reset 成 remote branch。

在 `git_root: root` 下，`config.yaml` 屬於機器專屬的設定檔。若 remote repository 追蹤了 `config.yaml`，第一次 `pull` 會拒絕執行以避免本機設定被覆寫。請先在追蹤該檔案的機器上透過 `skillshare push` 解除追蹤，然後再 pull。之後的 pull 則會保留這台機器的 `config.yaml` 並顯示警告；執行 `skillshare push` 就能把它從 remote 移除。

如果發生 **merge 衝突**，`pull` 會失敗並回傳非零的 exit code：

```bash
$ skillshare pull
✗ Pull failed
  Resolve manually: cd ~/.config/skillshare/skills && git merge --allow-unrelated-histories <remote branch>
  Or force-pull: skillshare pull --force  (replaces local with remote)
```

解決方式：

```bash
# Resolve conflicts manually, then push
cd ~/.config/skillshare/skills
git add . && git commit
skillshare push

# Or discard local and take remote
skillshare pull --force
```

## 範例

```bash
# Standard pull (most common)
skillshare pull

# Preview what would happen
skillshare pull --dry-run

# Replace local with remote on first-pull conflict
skillshare pull --force
```

## 工作流程

在次要機器上的典型工作流程：

```bash
# Start of day: get latest skills
skillshare pull

# ... work with AI tools ...

# End of day: share any new skills
skillshare collect claude    # If you created new skills
skillshare push -m "Add new skill"
```

## 另請參閱

- [commit](/docs/reference/commands/commit) — 在不推送的情況下本機 commit
- [push](/docs/reference/commands/push) — 推送到 remote
- [sync](/docs/reference/commands/sync) — 不透過 pull 手動同步
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) — 完整設定說明
