---
sidebar_position: 8
type: Tutorial
title: 在 Herdr 中使用 skillshare
description: 如何透過 skillshare plugin add 或 Herdr dashboard 將 skillshare 面板加入 Herdr 版面、保持其更新，並用它查看與處理需要更新或 sync 的 skills。
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:49:00Z" }
---

# 在 Herdr 中使用 skillshare

> 在 agents 旁邊放一個 skillshare 面板：不必離開 [Herdr](https://herdr.dev)，就能看到哪些需要更新或 sync，並直接處理。

![Herdr 中的 skillshare 面板](/img/herdr-panel-demo.png)

## 先決條件

- Herdr 0.1.12 以上
- Herdr 連線的每台機器都已安裝 skillshare，位置在 `~/.local/bin`、`~/go/bin`、`/opt/homebrew/bin` 或 `/usr/local/bin`

## 設定

下面每種方式都是把面板加到你正在使用的 layout，不會改動 layout 的其他部分。Herdr 每次啟動都會替換自己內建的 layout（Herdr、Terminals 和 Herdr 98），所以在這些 layout 上，面板會加進一份只複製一次的副本，Herdr 會切換到該副本。

### 使用 skillshare 的 plugin manager（建議）

在同一台電腦開啟 Herdr，到 Dashboard 的 **Plugins → 新增 plugin**，貼上 [Mod 分享包](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod) 的連結，保持選取 **在 Herdr 顯示 Skillshare 面板**，檢視預覽後套用。也可以在終端機預覽並套用；Herdr 開啟時，`add` 不需任何旗標就會放置面板：

```bash
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g --dry-run
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g
```

skillshare 之後會為你更新和移除這個面板。請見[其他 Herdr mod 與啟動器](#other-herdr-mods-and-launchers)。

### 使用 Herdr 裡的 agent

把下面這段 prompt 貼給 Herdr 裡的 agent。若你的 skillshare 有 plugin manager，它會用 plugin manager 安裝；否則就照 Mod 分享包的 recipe 操作：

```text
Read ~/.config/herdr-app/AGENTS.md and the recipe at https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod. If `skillshare plugin --help` lists --place, install it with Skillshare: run `skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app --place -g --dry-run`, show me the preview, and run it again without --dry-run once I agree. Otherwise follow the manual recipe and add the panel to my current layout.
```

Recipe 只加入或沿用 skillshare 開關和面板，保留你的狀態列、CLI 額度、主題及其他自訂設定。

### 從 Herdr layouts 安裝

這個面板也已上架到 [Herdr layouts](https://herdr.dev/layouts/runkids/skillshare--herdr--skillshare/)。把下面這段 prompt 貼給 Herdr 裡的 agent：

```text
Read ~/.config/herdr-app/AGENTS.md, then add this layout: herdr.dev/layouts/runkids/skillshare--herdr--skillshare. Follow its RECIPE.md: put the panel in my current window and do not switch layouts.
```

agent 會先讀過所有檔案。這個 layout 的 recipe 會讓它把面板加到你目前的視窗，做法同上；若想要獨立的視窗，請它套用完整的 layout。

### 手動安裝

面板放在 skillshare repository 的 [`herdr/skillshare`](https://github.com/runkids/skillshare/tree/main/herdr/skillshare)。

1. 把 `mods/skillshare/` 複製到 `~/.config/herdr-app/mods/skillshare/`。
2. 把 `README.md` 裡列出的兩個 block 加進你的 layout；請先複製一份 Herdr 內建的 layout 再改。若想改用完整 layout 作為獨立視窗，就把 `layouts/herdr-skillshare.json` 和 `layouts/herdr-skillshare.png` 複製到 `~/.config/herdr-app/layouts/`，再到 Herdr 設定切換到 `herdr-skillshare`。
3. 執行 `herdr-app check ~/.config/herdr-app/mods/skillshare`。

tab bar 會出現 **skillshare** 按鈕，用來顯示或隱藏面板。切換 space 時，面板會維持原本的開關狀態。

## 更新面板

若面板是由 skillshare 的 plugin manager 安裝的，請用 `skillshare plugin update skillshare -g` 更新。否則請 agent 更新時，只備份並替換已安裝的 skillshare mod。維持目前選用的 layout，保留所有 layout、自訂狀態列、額度顯示、設定、快捷鍵及其他 mod。若必須調整 layout，只合併 skillshare 自己的節點，不重新套用完整 layout。

面板顯示時，每小時向 GitHub 查詢一次最新的 skillshare release。有新的 release 發布時，面板標題列會出現 **Update panel**。它會先詢問。由 skillshare 的 plugin manager 安裝的面板，接著會用 `skillshare plugin update skillshare -g --source-ref <tag>` 更新；否則會用該 release 附帶的檔案取代 `~/.config/herdr-app/mods/skillshare/` 裡的檔案，被取代的檔案保留在該資料夾的 `.bak-update-<version>`；你對這些檔案做的修改不會保留。兩種情況下 Herdr 都會重新載入面板，你的 layout 不會被更動。

在這個按鈕出現之前安裝的面板不會檢查更新。請手動把最新 release 的 `mods/skillshare/` 複製到 `~/.config/herdr-app/mods/skillshare/` 一次；之後的更新就能用按鈕完成。

## 面板功能

面板跟著 Herdr 顯示的 space 走，在該 space 的機器上、聚焦中 terminal 的資料夾裡執行 skillshare。

- **Overview** 先給出答案：「Everything is in sync」，或是有多少個 target 需要同步，並提供一個 Sync 按鈕。下面列出 source 中每種資源的數量，以及通往每個 target 的一列，可以看出哪些 target 在等待同步。分頁其餘部分只列出需要你處理的內容：等待同步的、有更新的、hooks 通知，以及來源遺失的 extras。在有 `.skillshare/config.yaml` 的專案裡，分頁旁邊的 All · Project · Global 可以切換 scope。
- **Library** 列出 skills、agents、MCP servers、plugins、hooks 和 extras（檔案和資料夾 extras），分成「Needs sync」、「Update available」、「In sync」三組，已停用的項目歸入「Off」。memory 筆記沒有同步狀態，另外列在 extras 下方。對於 skills 和 agents，「In sync」會把同一個 repo 的項目收進可收合的分組；切換到 List 則顯示為平鋪清單。
- **列**會開啟預覽。skill 顯示其 `SKILL.md` 和檔案，MCP server 顯示隱藏了機密值的設定，extra 顯示其檔案或資料夾中的檔案，預覽的 Targets 分頁顯示各 target 的狀態。skills 和 agents 提供 Update、Diff、Disable（已停用的則是 Enable；下次 sync 時套用）、Uninstall，以及「Ask &lt;agent&gt; to audit…」：確認後把該項目交給 Herdr 中聚焦的 agent。頂層宣告的 hooks 提供 Enable、Disable 和 Remove，每項都先確認；Sync 會套用儲存的變更。
- hooks 計數包含具名項目和待清理項目；診斷通知有獨立的列。hooks 衝突會阻止所有資源同步，需先在 CLI 或儀表板中解決。無法讀取計畫時，項目會在分組外顯示同步狀態未知。
- **Install** 接受 repository URL。含多個 skills 的 repository 會列出清單讓你挑選。面板會先 clone，對 clone 執行 [`skillshare audit`](/docs/reference/commands/audit)，通過才安裝。audit 擋下時會顯示 findings，並提供「Install anyway」（`--force`）和「Ask &lt;agent&gt; to review…」。
- **Source** 顯示 source repository 的狀態，對話框提供 Pull、Commit and push 和 Sync both ways。pull 遇到兩台機器都改過的檔案時，可以從左右對照預覽逐檔挑選要保留的版本。`.metadata.json` 會逐筆合併，與 [`skillshare pull`](/docs/reference/commands/pull) 的做法相同。
- **Machines** 顯示每台 Herdr 機器的 skillshare 版本、remote、source 和 target 狀態，以及 doctor 警告，提供 Pull and sync；有新版時也提供 Update。有未提交或未推送變更的機器會改為提供 Sync both ways，因為一般的 pull 會被拒絕。

面板顯示時每 20 秒重新整理一次，每 10 分鐘執行 `skillshare check`，隱藏時不做任何事。

## 其他 Herdr mod 與啟動器 {#other-herdr-mods-and-launchers}

[`skillshare plugin`](/docs/reference/commands/plugin#herdr-app) 的 `herdr-app` target 可以安裝其他 Herdr mod，以及 Lantern 這類啟動器應用程式，並像其他 plugin 一樣用 `check` 與 `update` 保持最新：

```bash
skillshare plugin add owner/herdr-mods --target herdr-app -g
```

如果 mod 位於大型儲存庫的子目錄，把套件資料夾或 `mods/<id>/main.js` 的 GitHub 連結貼到 Dashboard 的新增 plugin 視窗。[這個面板的 Mod 套件](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod)和安裝同一個面板的 [Layout 套件](https://github.com/runkids/skillshare/tree/main/herdr/skillshare)也能這樣安裝。在同一台電腦開啟 Herdr，並保持勾選 **在 Herdr 顯示 Skillshare 面板**（CLI 預設會放置，`--no-place` 則略過）。預覽會列出將加入開關和面板的 layout：你正在使用的那個，或由 Herdr 內建 layout 複製出的副本。有自己 dock 的 mod 也以同樣方式放置，各自使用專屬的節點，所以多個 mod 可以共用同一個 layout。暫停或移除 mod 時，只會取出它自己的節點。

## 相關

- [Sync](/docs/reference/commands/sync)
- [Push](/docs/reference/commands/push) 和 [Pull](/docs/reference/commands/pull)
- [Audit](/docs/reference/commands/audit)
