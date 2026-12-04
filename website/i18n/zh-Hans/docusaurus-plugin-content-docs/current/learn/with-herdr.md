---
sidebar_position: 8
type: Tutorial
title: 在 Herdr 中使用 skillshare
description: 介绍如何通过 skillshare plugin add 或 Herdr Dashboard 将 skillshare 面板添加到 Herdr 布局、保持其更新，并用它查看和处理需要更新或 sync 的 Skill。
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:48:48Z" }
---

# 在 Herdr 中使用 skillshare

> 在 agents 旁边放一个 skillshare 面板：不必离开 [Herdr](https://herdr.dev)，就能看到哪些需要更新或 sync，并直接处理。

![Herdr 中的 skillshare 面板](/img/herdr-panel-demo.png)

## 前提条件

- Herdr 0.1.12 及以上
- Herdr 连接的每台机器都已安装 skillshare，位置在 `~/.local/bin`、`~/go/bin`、`/opt/homebrew/bin` 或 `/usr/local/bin`

## 设置

下面每种方式都是把面板添加到你正在使用的 layout，不会改动 layout 的其他部分。Herdr 每次启动都会替换自带的 layout（Herdr、Terminals 和 Herdr 98），所以在这些 layout 上，面板会加入一份只复制一次的副本，Herdr 会切换到该副本。

### 使用 skillshare 的 plugin manager（推荐）

在同一台电脑上打开 Herdr，到 Dashboard 的 **Plugins → 添加 plugin**，粘贴 [Mod 分享包](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod) 的链接，保持选中 **在 Herdr 显示 Skillshare 面板**，查看预览后应用。也可以在终端中预览并应用；Herdr 打开时，`add` 无需任何标志即可放置面板：

```bash
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g --dry-run
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g
```

skillshare 之后会为你更新和移除这个面板。参见[其他 Herdr mod 与启动器](#other-herdr-mods-and-launchers)。

### 使用 Herdr 里的 agent

把下面这段 prompt 贴给 Herdr 里的 agent。如果你的 skillshare 带有 plugin manager，它会用 plugin manager 安装；否则就按 Mod 分享包的 recipe 操作：

```text
Read ~/.config/herdr-app/AGENTS.md and the recipe at https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod. If `skillshare plugin --help` lists --place, install it with Skillshare: run `skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app --place -g --dry-run`, show me the preview, and run it again without --dry-run once I agree. Otherwise follow the manual recipe and add the panel to my current layout.
```

Recipe 只添加或复用 skillshare 开关和面板，保留你的状态栏、CLI 额度、主题及其他自定义设置。

### 从 Herdr layouts 安装

这个面板也已上架到 [Herdr layouts](https://herdr.dev/layouts/runkids/skillshare--herdr--skillshare/)。把下面这段 prompt 贴给 Herdr 里的 agent：

```text
Read ~/.config/herdr-app/AGENTS.md, then add this layout: herdr.dev/layouts/runkids/skillshare--herdr--skillshare. Follow its RECIPE.md: put the panel in my current window and do not switch layouts.
```

agent 会先读完所有文件。这个 layout 的 recipe 会让它把面板添加到你当前的窗口，做法同上；如果想要独立的窗口，请让它应用完整的 layout。

### 手动安装

面板位于 skillshare 仓库的 [`herdr/skillshare`](https://github.com/runkids/skillshare/tree/main/herdr/skillshare)。

1. 把 `mods/skillshare/` 复制到 `~/.config/herdr-app/mods/skillshare/`。
2. 把 `README.md` 里列出的两个 block 加到你的 layout 中；请先复制一份 Herdr 自带的 layout 再改。如果想改用完整 layout 作为独立窗口，就把 `layouts/herdr-skillshare.json` 和 `layouts/herdr-skillshare.png` 复制到 `~/.config/herdr-app/layouts/`，再在 Herdr 设置中切换到 `herdr-skillshare`。
3. 运行 `herdr-app check ~/.config/herdr-app/mods/skillshare`。

tab bar 会出现 **skillshare** 按钮，用来显示或隐藏面板。切换 space 时，面板会保持原来的开关状态。

## 更新面板

如果面板是由 skillshare 的 plugin manager 安装的，请用 `skillshare plugin update skillshare -g` 更新。否则请 agent 更新时，只备份并替换已安装的 skillshare mod。保持当前选中的 layout，保留所有 layout、自定义状态栏、额度显示、设置、快捷键及其他 mod。如需调整 layout，只合并 skillshare 自己的节点，不重新应用完整 layout。

面板显示时，每小时向 GitHub 查询一次最新的 skillshare release。有新的 release 发布时，面板标题栏会出现 **Update panel**。它会先询问。由 skillshare 的 plugin manager 安装的面板，随后会用 `skillshare plugin update skillshare -g --source-ref <tag>` 更新；否则会用该 release 附带的文件替换 `~/.config/herdr-app/mods/skillshare/` 里的文件，被替换的文件保留在该文件夹的 `.bak-update-<version>`；你对这些文件做的修改不会保留。两种情况下 Herdr 都会重新加载面板，你的 layout 不会被改动。

在这个按钮出现之前安装的面板不会检查更新。请手动把最新 release 的 `mods/skillshare/` 复制到 `~/.config/herdr-app/mods/skillshare/` 一次；之后的更新就能用按钮完成。

## 面板功能

面板跟随 Herdr 显示的 space，在该 space 的机器上、聚焦中 terminal 的文件夹里运行 skillshare。

- **Overview** 先给出答案：“Everything is in sync”，或者有多少个 target 需要同步，并提供一个 Sync 按钮。下面列出 source 中每种资源的数量，以及通向每个 target 的一行，可以看出哪些 target 在等待同步。标签页其余部分只列出需要你处理的内容：等待同步的、有更新的、hooks 通知，以及来源缺失的 extras。在有 `.skillshare/config.yaml` 的项目中，标签页旁边的 All · Project · Global 可以切换 scope。
- **Library** 列出 skills、agents、MCP servers、plugins、hooks 和 extras（文件和文件夹 extras），分为“Needs sync”“Update available”“In sync”三组，已禁用的项目归入“Off”。memory 笔记没有同步状态，单独列在 extras 下方。对于 skills 和 agents，“In sync”会把同一个仓库的项目收进可折叠的分组；切换到 List 则显示为平铺列表。
- **行**会打开预览。skill 显示其 `SKILL.md` 和文件，MCP server 显示隐藏了密钥值的设置，extra 显示其文件或文件夹中的文件，预览的 Targets 标签页显示各 target 的状态。skills 和 agents 提供 Update、Diff、Disable（已禁用的则是 Enable；下次 sync 时应用）、Uninstall，以及“Ask &lt;agent&gt; to audit…”：确认后把该项交给 Herdr 中聚焦的 agent。顶层声明的 hooks 提供 Enable、Disable 和 Remove，每项都先确认；Sync 会应用保存的更改。
- hooks 计数包含具名条目和待清理条目；诊断通知有单独的行。hooks 冲突会阻止所有资源同步，需先在 CLI 或仪表板中解决。无法读取计划时，条目会在分组外显示同步状态未知。
- **Install** 接受仓库 URL。包含多个 skills 的仓库会列出清单供你挑选。面板会先 clone，对 clone 运行 [`skillshare audit`](/docs/reference/commands/audit)，通过才安装。audit 拦下时会显示 findings，并提供“Install anyway”（`--force`）和“Ask &lt;agent&gt; to review…”。
- **Source** 显示 source 仓库的状态，对话框提供 Pull、Commit and push 和 Sync both ways。pull 遇到两台机器都改过的文件时，可以从左右对照预览逐个文件选择要保留的版本。`.metadata.json` 会逐条合并，与 [`skillshare pull`](/docs/reference/commands/pull) 的做法相同。
- **Machines** 显示每台 Herdr 机器的 skillshare 版本、remote、source 和 target 状态以及 doctor 警告，提供 Pull and sync；有新版本时也提供 Update。有未提交或未推送更改的机器会改为提供 Sync both ways，因为普通的 pull 会被拒绝。

面板显示时每 20 秒刷新一次，每 10 分钟运行 `skillshare check`，隐藏时不做任何事。

## 其他 Herdr mod 与启动器 {#other-herdr-mods-and-launchers}

[`skillshare plugin`](/docs/reference/commands/plugin#herdr-app) 的 `herdr-app` target 可以安装其他 Herdr mod，以及 Lantern 这类启动器应用，并像其他 plugin 一样用 `check` 和 `update` 保持最新：

```bash
skillshare plugin add owner/herdr-mods --target herdr-app -g
```

如果 mod 位于大型仓库的子目录中，请把软件包文件夹或 `mods/<id>/main.js` 的 GitHub 链接粘贴到 Dashboard 的添加插件窗口。[这个面板的 Mod 包](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod)和安装同一个面板的 [Layout 包](https://github.com/runkids/skillshare/tree/main/herdr/skillshare)也可以这样安装。在同一台电脑上打开 Herdr，并保持勾选 **在 Herdr 显示 Skillshare 面板**（CLI 默认放置，`--no-place` 则跳过）。预览会显示将加入开关和面板的 layout：你正在使用的那个，或由 Herdr 自带 layout 复制出的副本。有自己 dock 的 mod 也以同样方式放置，各自使用专属的节点，所以多个 mod 可以共用同一个 layout。暂停或移除 mod 时，只会取出它自己的节点。

## 相关

- [Sync](/docs/reference/commands/sync)
- [Push](/docs/reference/commands/push) 和 [Pull](/docs/reference/commands/pull)
- [Audit](/docs/reference/commands/audit)
