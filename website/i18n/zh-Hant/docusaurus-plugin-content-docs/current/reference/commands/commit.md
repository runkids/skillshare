---
sidebar_position: 1
---

# commit

為 source skill 建立本機的 git commit，不會 push。

```bash
skillshare commit                         # 用預設訊息 commit
skillshare commit -m "Update skill"       # 自訂訊息
skillshare commit --dry-run               # 預覽
```

## When to Use

- 在實驗 skill 編輯之前，先儲存一個本機檢查點
- 在沒有設定 remote 的機器或 source repo 上 commit 變更
- 讓本機歷史紀錄與跨機器分享變更彼此獨立

如果你想 commit **並** push 到 git remote，請使用 [`push`](./push.md)。

## What Happens

```mermaid
flowchart TD
    CMD["skillshare commit"]
    CHECK["1. Check repository status"]
    STAGE["2. Stage eligible changes"]
    COMMIT["3. Commit"]
    CMD --> CHECK --> STAGE --> COMMIT
```

未追蹤的 `.skillignore.local` 和 `.agentignore.local` 只保留在本機。Git 已追蹤的檔案仍會提交變更。即使是預演，也請先解決合併衝突。

Skillshare 會略過 Python 快取（`__pycache__/` 和 `*.pyc`），不會顯示忽略警告。下次提交會停止追蹤符合這些規則的一般檔案，並保留本機副本。其他機器拉取時可能會刪除這些副本。

如果 Git 忽略了技能資料夾內未追蹤的檔案，警告會列出最多五個路徑，預演時也會顯示。這些檔案只留在本機。若其他機器需要這些檔案，請檢查技能的 `.gitignore` 和 Git 全域忽略規則。

`commit` 會 暫存指定 Git 儲存庫中符合條件的變更（寫入中斷留下的殘留資料夾除外），並建立一個 git commit。它不需要 remote，也絕不會執行 `git push`。合併仍有未解決的衝突時，`commit` 會停止並列出相關檔案；請先用 `git add` 和 `git commit` 完成合併。

## Options

| Flag | Description |
|------|-------------|
| `-m, --message <msg>` | Commit 訊息（預設："Update skills"） |
| `--dry-run, -n` | 預覽而不做任何變更 |

## Git Root Scope {#git-root-scope}

`commit` 會對 `git_root` 設定欄位所選擇的目錄進行操作（預設為 `skills` 的 source）。使用 `skillshare init --git-root <scope>` 可以變更要進行版本控制的目錄。有效的 scope 如下：

| Scope | Directory |
|-------|-----------|
| `skills` (default) | Skills source（`~/.config/skillshare/skills/`） |
| `agents` | Agents source（`~/.config/skillshare/agents/`） |
| `extras` | Extras source（`~/.config/skillshare/extras/`） |
| `root` | Config root（`~/.config/skillshare/`）— 在同一個 repo 中對 skills + agents + extras 一併進行版本控制 |

如果 `git_root` 已變更，但 git repo 仍位於另一個 scope 的目錄中，`commit` 會印出「Git root mismatch」錯誤，並說明解決方式：把 `git_root` 改回儲存庫所在的 scope，或在可行時，在設定的 scope 上開始一個全新的儲存庫。請參閱 [Changing the scope after init](/docs/reference/targets/configuration#git-root)。

如果你把某個 Source（skills、agents、extras，或 `sources.mcp` 指向的 `mcp.yaml`）移到這個 Git 儲存庫之外，而 commit 會從儲存庫中刪除它的檔案，`commit` 會在 stage 任何內容之前中止。`--dry-run` 同樣適用。請參閱[如何繼續](/docs/troubleshooting/common-errors#source-moved-out-of-git)。

`git_root` 設為 `extras` 或 `root` 時，如果記憶筆記或指令檔看起來含有憑證，`commit` 也會停止，加上 `--dry-run` 也一樣。它會列出檔案，但不顯示那個值。請拿掉那個值並撤銷它。你自己執行的 Git 指令不會經過這道檢查。請參閱[敏感資訊](./extras.md#sensitive-information)。

## Prerequisites

你的 skills source 目錄必須是一個 git repository：

```bash
skillshare init
```

如果 source 不是 git repository，`commit` 會印出設定提示並結束，不會變更任何檔案。

## Examples

```bash
# 用預設訊息 commit
skillshare commit

# 用自訂訊息 commit
skillshare commit -m "Update review skill"

# 預覽已 staged 的檔案與訊息，但不執行 commit
skillshare commit --dry-run
```

## See Also

- [push](./push.md) — Commit 並 push 到 git remote
- [pull](./pull.md) — 從 remote pull 並同步到 target
- [status](./status.md) — 檢查 git 與同步狀態
