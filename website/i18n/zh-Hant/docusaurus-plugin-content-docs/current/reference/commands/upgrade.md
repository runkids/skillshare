---
sidebar_position: 3
type: Reference
title: upgrade
description: skillshare upgrade 的參考文件，此指令升級 skillshare CLI 執行檔、內建的 skillshare skill，或兩者。
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:49:04Z" }
---

# upgrade

升級 skillshare CLI 執行檔與/或內建的 skillshare skill。

```bash
skillshare upgrade              # 升級 CLI 與 skill
skillshare upgrade --cli        # 僅 CLI
skillshare upgrade --skill      # 僅 skill
```

## 使用時機

- skillshare CLI 有新版本可用
- 內建的 skillshare skill 需要更新
- `doctor` 回報有可用更新之後

```text
skillshare upgrade --skill --dry-run
  Skill     v0.21.12 → v0.21.13 · would download

Dry run — nothing was written
```

## 執行內容

```mermaid
flowchart TD
    TITLE["skillshare upgrade"]
    CLI["1. 升級 CLI 執行檔"]
    SKILL["2. 升級內建 skill"]
    TITLE --> CLI --> SKILL
```

## 選項

| Flag | 說明 |
|------|-------------|
| `--cli` | 僅升級 CLI |
| `--skill` | 僅升級 skill（若尚未安裝則會提示） |
| `--force, -f` | 略過確認提示 |
| `--dry-run, -n` | 預覽而不做任何變更 |
| `--help, -h` | 顯示說明 |

## Homebrew 使用者

若你是透過 Homebrew 安裝的，`skillshare upgrade` 會自動委派給 `brew upgrade`：

```bash
skillshare upgrade
# → brew update && brew upgrade skillshare
```

你也可以直接使用 Homebrew：

```bash
brew upgrade skillshare
```

## Nix 使用者 {#nix-users}

如果透過 Nix 安裝，`skillshare upgrade` 不會更動 CLI，因為替換 Nix store 中的檔案會損壞 store。有新版本時，它會改為提示更新方式。透過 `nix profile add` 安裝時為：

```bash
nix profile upgrade skillshare
```

如果 skillshare 由 NixOS、Home Manager 或 overlay 設定提供，請在該設定中更新 skillshare（flake input 可用 `nix flake update skillshare`）並重新建置。儀表板的更新按鈕也會顯示相同的提示。

內建 skill 仍可透過 `skillshare upgrade --skill` 更新。

## PyPI 使用者 {#pypi-users}

如果透過 uv、pipx、pip 或 pixi 安裝 `skillshare-cli` 套件，`skillshare upgrade` 不會更動 CLI，因為安裝工具記錄了已安裝的版本，替換執行檔會讓該記錄失準。PyPI 上有新版本時，它會改為提示對應安裝工具的更新指令：

```bash
uv tool upgrade skillshare-cli                # uv tool install
pipx upgrade skillshare-cli                   # pipx
pip install --upgrade skillshare-cli          # pip
uv pip install --upgrade skillshare-cli       # uv pip, in a uv venv without pip
uvx --from skillshare-cli@latest skillshare   # uvx
pixi upgrade skillshare-cli                   # pixi add --pypi, in a pixi project
```

它是與 PyPI 而非 GitHub 比較，因此不會提示安裝工具尚無法取得的版本。

儀表板的更新按鈕也會顯示相同的提示，`skillshare upgrade --skill` 仍會更新內建 skill。

在 Windows 上，uv 和 pipx 會把 `skillshare.exe` 的副本放到 PATH 中，skillshare 無法將其與手動安裝區分，因此 `skillshare upgrade` 會直接更新該副本。請改為執行安裝工具的更新指令，以保持其記錄正確。

## pixi 使用者 {#pixi-users}

`skillshare` conda 套件來自 prefix.dev 實驗性的 [`github-releases`](https://prefix.dev/channels/github-releases/packages/skillshare) 頻道，該頻道會重新封裝 GitHub release 的執行檔，但不一定收錄每個版本。如果由 pixi 安裝，`skillshare upgrade` 不會更動 CLI，因為 pixi 記錄了已安裝的版本，它會改為提示 pixi 的指令：

```bash
pixi global update skillshare   # pixi global install; use your environment's name if you chose one
pixi upgrade skillshare         # pixi add, in a pixi project
```

它是與 GitHub releases 比較，而頻道會在發布一段時間後才收錄，因此 pixi 可能不會立刻看到最新版本。儀表板的更新按鈕也會顯示相同的提示，`skillshare upgrade --skill` 仍會更新內建 skill。

## 範例

```bash
# 標準升級（CLI 與 skill 皆升級）
skillshare upgrade

# 預覽會升級的內容
skillshare upgrade --dry-run

# 強制升級，不提示
skillshare upgrade --force

# 僅升級 CLI 執行檔
skillshare upgrade --cli

# 僅升級 skillshare skill
skillshare upgrade --skill
```

## 升級後

若你升級了 skill，執行 `skillshare sync` 以分發它：

```bash
skillshare upgrade --skill
skillshare sync  # 分發到所有 targets
```

## 升級的內容

### CLI 執行檔

`skillshare` 執行檔本身。從 GitHub releases 下載。

取代你正在執行的二進位檔之前，會先依 release 的 `checksums.txt` 驗證下載的壓縮檔，所以損毀或比對不一致的下載只會中止升級，不會把自己安裝上去。現行二進位檔維持原樣，錯誤訊息會指出不一致的地方。

在終端機中，下載時會顯示已下載的大小，因此連線較慢時不會看起來像是卡住。下方的 Web UI 資源也會顯示相同的進度。

```
Downloading v0.21.4...  3.2 MB / 9.1 MB
```

安裝腳本現在預設使用 `~/.local/bin`，正常更新不需要 `sudo`。既有安裝仍保留原本的位置。

若執行檔位於受保護的目錄（例如 `/usr/local/bin`），skillshare 只會用 `sudo` 替換執行檔 — 不需要手動加上前綴。內建 skill、UI 資源與紀錄仍以你的身分寫入，所以不要用 `sudo` 執行整個升級：這會在 skill 來源目錄留下 root 擁有的檔案，之後 `git pull` 會出現 `Permission denied`。

如果先前的升級已經留下這類檔案，更新內建 skill 會以 `permission denied` 失敗，錯誤訊息會附上把 skill 來源目錄還給你的指令，例如：

```bash
sudo chown -R "$(id -un)" ~/.config/skillshare/skills
```

沒有終端機可以輸入密碼時（Dashboard 的 **立即更新** 按鈕、CI），升級會立刻停止，並提示你改在終端機執行 `skillshare upgrade`，不會一直等待輸入。已快取的 `sudo` 憑證與 `NOPASSWD` 設定仍會直接升級，不會出現提示。

### Web UI 資源

升級後，skillshare 會預先下載新版本的 Web UI 前端資源。這些會快取於 `~/.cache/skillshare/ui/<version>/`，並在你執行 `skillshare ui` 時提供服務。

預先下載會保留新版本與升級前 CLI 版本的資源，讓已執行的 UI server 仍能載入檔案。其他快取版本會被刪除。請在兩次升級之間重啟 app 或 UI server：連續升級兩次而不重啟，仍可能刪除最舊 server 使用的資源。

若預先下載失敗（例如網路問題），這些資源會在下一次啟動 `skillshare ui` 時下載。

### skillshare Skill

內建的 `skillshare` skill 會在 AI CLIs 中加入 `/skillshare` 指令。位置在：
```
~/.config/skillshare/skills/skillshare/SKILL.md
```

如果把它移到資料夾裡（例如在 dashboard 中移動），`upgrade --skill`、`status`、`doctor` 與 dashboard 仍會在那裡找到它，`upgrade --skill` 也會就地更新。

#### 只留在每台機器本機 {#local-only}

多台機器透過 Git 共用 skills 來源時，更新內建 skill 會改到已被追蹤的檔案：skill 資料夾，以及 `.metadata.json` 裡它的項目。這樣一來，只做 pull 的機器，或只接受 pull request 的分支，就會多出本機變更。如果想讓每台機器各用自己的副本，只要在其中一台機器上把這個 skill 從儲存庫移出一次：

1. 把 skill 資料夾加進 `.gitignore`：儲存庫是整個設定資料夾時（`git_root: root`）寫 `skills/skillshare/`，儲存庫是 skills 資料夾時寫 `skillshare/`。
2. 停止追蹤它，例如 `git rm -r --cached skills/skillshare`。檔案會保留在磁碟上。
3. 執行 `skillshare upgrade --skill --force`。由於 Git 現在會忽略這個 skill，此指令會從 `.metadata.json` 刪除它的項目。

提交這些變更，並合併到共用分支。拉取這些變更後，在其他每台機器上執行一次 `skillshare upgrade --skill` 並確認安裝；沒有終端機時預設回答為否，所以腳本裡要加上 `--force`。之後，`skillshare upgrade` 以及 dashboard 或 app 裡的更新按鈕，會把新版本安裝在本機，而且不會動到 `.metadata.json`，所以工作目錄保持乾淨，結果中會顯示 `local to this machine`。`skillshare update` 不會更新這個 skill，`skillshare init` 在新機器上也用同樣的方式安裝它。

只要 Git 仍在追蹤這個 skill，更新時就會像以前一樣寫入它及其項目。

## 另請參閱

- [update](/docs/reference/commands/update) — 更新其他 skills 與儲存庫
- [status](/docs/reference/commands/status) — 檢查目前版本
- [doctor](/docs/reference/commands/doctor) — 診斷問題
