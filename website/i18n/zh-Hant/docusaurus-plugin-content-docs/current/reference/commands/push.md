---
sidebar_position: 1
---

# push

Commit 並將 source 推送到 git remote。

如果你只想建立本機檢查點而不推送，請改用 [`commit`](./commit.md)。

```bash
skillshare push                  # Auto-generated message
skillshare push -m "Add pdf"     # Custom message
skillshare push --pull           # Merge remote changes, push, then sync
skillshare push --dry-run        # Preview
```

## 何時使用

- 透過 git 把 skill 變更分享到你的其他機器
- 把 skills 備份到 remote repository
- 編輯 skills 後，一次完成 commit 與 push

如果只想先建立本機檢查點而尚未要分享，請使用 [`skillshare commit`](./commit.md)。

## 執行流程

```mermaid
flowchart TD
    CMD["skillshare push"]
    CHECK["1. Check repository status"]
    STAGE["2. Stage eligible changes"]
    COMMIT["3. Commit"]
    PUSH["4. Push to remote"]
    CMD --> CHECK --> STAGE --> COMMIT --> PUSH
```

未追蹤的 `.skillignore.local` 和 `.agentignore.local` 只保留在本機。Git 已追蹤的檔案仍會提交變更。即使是預演，也請先解決合併衝突。

Skillshare 會略過 Python 快取（`__pycache__/` 和 `*.pyc`），不會顯示忽略警告。下次提交會停止追蹤符合這些規則的一般檔案，並保留本機副本。其他機器拉取時可能會刪除這些副本。

如果 Git 忽略了技能資料夾內未追蹤的檔案，警告會列出最多五個路徑，預演時也會顯示。這些檔案只留在本機。若其他機器需要這些檔案，請檢查技能的 `.gitignore` 和 Git 全域忽略規則。

## 選項

| Flag | Description |
|------|-------------|
| `-m, --message <msg>` | Commit message (default: "Update skills") |
| `--pull` | Merge remote changes before pushing, then sync targets (see [Push and Pull Together](#push-and-pull-together)) |
| `--dry-run, -n` | Preview without making changes |

## Git Root 範圍

`push` 會操作 `git_root` 設定欄位所選定的目錄（預設為 `skills` source）。範圍對照表參見 [commit — Git Root Scope](./commit.md#git-root-scope)。如果 `git_root` 已變更，但 git repo 仍存在於另一個 scope 的目錄下，`push` 會印出「Git root mismatch」錯誤，並說明解決方式：把 `git_root` 改回儲存庫所在的 scope，或在可行時，在設定的 scope 上開始一個全新的儲存庫。參見 [init 之後變更 scope](/docs/reference/targets/configuration#git-root)。

如果你把某個 Source（skills、agents、extras，或 `sources.mcp` 指向的 `mcp.yaml`）移到這個 Git 儲存庫之外，而 commit 會從儲存庫中刪除它的檔案，`push` 會在 stage 任何內容之前中止。`--dry-run` 同樣適用。如果沒有檔案會被刪除，`push` 會繼續執行，並警告它不會備份該 Source（`mcp.yaml` 除外）。請參閱[如何繼續](/docs/troubleshooting/common-errors#source-moved-out-of-git)。

`git_root` 設為 `extras` 或 `root` 時，如果記憶筆記或指令檔看起來含有憑證，`push` 也會停止，加上 `--dry-run` 也一樣。它會列出檔案，但不顯示那個值。請拿掉那個值並撤銷它。`push` 也會檢查還沒推送到遠端的 commit，所以已經 commit 的值也要從那些 commit 裡拿掉，例如使用 `git rebase -i`。只在後來的 commit 刪除檔案沒有用。你自己執行的 Git 指令不會經過這道檢查。請參閱[敏感資訊](./extras.md#sensitive-information)。

在 `git_root: root` 下，如果任何尚未推送的 commit 新增或修改了 `config.yaml` 或 `config.yaml/` 下的檔案，即使後續 commit 已將其刪除，`push` 仍會拒絕推送。此檢查也適用於 `--pull` 與 `--dry-run`，並在 staging 或 pull 之前執行；dry-run 不會修改任何內容。錯誤會列出相關 commit hash。只有 `push` 推送目標 remote（upstream 所在的 remote，首次推送前為 `origin`）的任何 ref 都不包含的 commit 才視為尚未推送，因此該 remote 已有的 history 不會被拒絕。無論 `push.default` 或 `remote.pushDefault` 如何設定，`push` 都只會把目前分支推送到該 remote。

重試前，請從列出的 commit 中移除檔案：執行錯誤訊息中顯示的 `git rebase -i <commit>`（從最舊的相關 commit 之前開始），將相關 commit 標記為編輯，並在每次編輯時執行 `git rm -r --cached -- config.yaml`、`git commit --amend` 與 `git rebase --continue`。Skillshare 不會自動改寫 history。僅停止追蹤已發布的 `config.yaml` 的 commit 仍可推送；在尚未推送的新增 commit 後增加刪除 commit，不會清除 history 中的舊內容。

## 先決條件

你的 source 目錄必須是一個帶有 remote 的 git repository：

```bash
# Set up during init (recommended):
skillshare init --remote git@github.com:you/my-skills.git

# Or add remote to existing setup:
skillshare init --remote git@github.com:you/my-skills.git
```

Init 會自動建立初始 commit，所以設定完成後 `push` 可以立即使用。

## 首次 Push 的 Upstream 對應

在第一次 push（尚未設定 upstream tracking）時，`skillshare push` 會自動設定 upstream：

- 如果 remote 已經有預設分支（例如 `main` 或 `trunk`），本機變更會被推送到該 remote 預設分支。
- 如果 remote 是空的，則推送到你目前的本機分支。

這可以避免意外建立錯誤的 remote 分支（例如本機是 `master` 但 remote 使用 `main`）。

## 範例

```bash
# Quick push with auto message
skillshare push

# Custom commit message
skillshare push -m "Add commit-commands skill"

# Preview what would be pushed
skillshare push --dry-run
```

## 衝突處理

Git 回報 `fetch first` 或 `non-fast-forward` 時，請先拉取遠端的新提交。若看到 `[remote rejected]`，請查看錯誤訊息上方的伺服器說明。拉取無法解除分支保護或檔案大小限制。

如果 remote 有較新的 commits：

```bash
$ skillshare push
✗ Push failed
  Remote may have newer changes

Next
  skillshare pull  get them first
  skillshare push  then push again
```

解決方法：
```bash
skillshare pull    # Merge remote changes with yours
skillshare push    # Push your changes
```

`pull` 會把 remote 的 commits 和你尚未 push 的 commits 合併，所以第二次 `push` 就會成功。如果兩邊改了同一個檔案，請參閱[兩台機器都有 Commit 時](/docs/reference/commands/pull#when-both-machines-committed)。

## 同時 Push 與 Pull {#push-and-pull-together}

`skillshare push --pull` 用一個指令完成整趟來回：

1. Commit 你的本機變更（如果有的話）
2. 合併 remote 的新 commits，方式和 [`pull`](/docs/reference/commands/pull) 相同
3. Push 合併結果
4. 和 `pull` 一樣，依照 git root 範圍涵蓋的內容 sync targets

如果合併時發生衝突，合併會復原，不會 push 任何東西，也不會 sync targets。你的變更仍以 commit 的形式保留在本機；請依 [`pull`](/docs/reference/commands/pull) 的說明手動合併 remote，然後再執行一次 `skillshare push --pull`。只要手動開始的合併還有未解決的衝突，`push` 和 `commit`（包括 dry run）都會停止並列出相關檔案。如果 push 成功但 sync targets 失敗，remote 已經更新了，請執行畫面上印出的 `skillshare sync ... --global` 指令重試（依 `git_root` 對應的資源，每項一行）。

在 `git_root: root` 下，如果合併帶進了 remote 追蹤的 `config.yaml`，`push --pull` 會保留這台機器的副本，並在同一次 push 中把 `config.yaml` 從 remote 移除。

`--pull` 絕不會 rebase，也絕不會 force-push。

## 工作流程

分享 skills 的典型工作流程：

```bash
# 1. Make changes to skills
# 2. Push to remote
skillshare push -m "Update my-skill"

# On another machine:
skillshare pull    # Gets changes and syncs
```

## 另請參閱

- [commit](/docs/reference/commands/commit) — 在不推送的情況下本機 commit
- [pull](/docs/reference/commands/pull) — 從 remote 拉取
- [sync](/docs/reference/commands/sync) — 同步到本機 targets
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) — 完整設定說明
