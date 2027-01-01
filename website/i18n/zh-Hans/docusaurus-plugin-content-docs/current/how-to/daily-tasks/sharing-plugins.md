---
sidebar_position: 9
---

# 跨工具管理 plugin

一个 plugin 可以包含 Skill、MCP 连接、hook、脚本以及其他
协同工作的文件。Skillshare 会保持该套件的完整性，并让你选择
哪些工具能接收它。你不需要编写 YAML 就能开始使用。

## 添加你的第一个 plugin

在控制台中，打开 **Plugins → Add plugin**：

1. 粘贴一个 GitHub 仓库（`owner/repo`）、HTTPS Git URL，或本地目录。
2. 如果该 Source 中包含多个 plugin，请先选择一个，然后再选择兼容的工具。
3. 检查变更内容并应用它们。

![Add plugin 对话框：发现的 plugin，以及兼容与不支持的 targets](/img/plugins-add-dialog.png)

大多数用户只需要一个仓库与目标复选框即可。选填的 **Git 分支、标签或 commit**
栏位可以选择某个 release。Discovery 会分别显示每个 Target 的组件与
兼容性。当 OpenCode 因为其入口无法被检测而被列为不受支持时，该行上的
**Set entry path** 会取用已构建好的文件，并重新在 Source 中搜索，
同时保留你已选择的内容。安全的相对仓库符号链接会被保留。

同样的引导式流程也可以在终端中使用：

```bash
skillshare plugin add
```

Claude Code、Codex、Copilot、Antigravity CLI、Grok、Muse Code、Pi 或 OpenCode CLI 必须安装在**运行 Skillshare 后端的机器上**。
`package.json` 列有依赖的 Oh My Pi 插件，那里还需要 bun。
Codex 的话，Codex 桌面 app 内置的 CLI 也算；Codex 装在其他位置的机器，请设置 [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)。
Cursor 与 Antigravity 桌面版则会在其本地 plugin 目录中直接接收完整的文件。
运行在容器内的控制台，无法管理只安装在主机上的 plugin。
请改用本地 CLI，或让 Skillshare 与这些原生客户端运行在同一台机器上。

安装目标为 **Claude Code、Codex、Cursor、Antigravity Desktop、Antigravity CLI、
GitHub Copilot CLI、Muse Code、Pi 与 OpenCode**。Grok 在导入前需要先完成原生安装
与信任设置。Muse Code 只有在你用 `muse plugins approve` 批准后，才会运行 plugin 的
hooks 和 MCP server；Skillshare 从不批准它们。Kimi、Hermes 与 Devin 的格式是可被发现的；但其自动
安装功能目前不可用，界面会说明原因。
请选择针对你的 Target 所发布的格式；Skillshare 不会在工具之间转换 plugin。
Project mode 支持 Claude、Antigravity Desktop、Pi 与 OpenCode。
Antigravity Desktop（`antigravity` 或 `agy`）与 CLI（`antigravity-cli`）使用各自独立的
存储。请选择你实际使用的那一个。

## 已经安装过了吗？

选择 **Import installed**，然后选取一个原生安装。Import 只会记录
该安装，而不会重新安装、复制其身份验证信息，或更改它在该 Agent 中是否
启用。Import 适用于 Claude、Codex、Copilot、Antigravity CLI、Grok、Muse Code、Pi 与 OpenCode；
Cursor 与 Antigravity 本地套件请改用 **Add plugin**。
要一次导入多个，勾选它们（或勾选 Agent 标题）后选择 **Import selected**；
会逐一导入，对话框保持打开。有资源过滤器的安装会在预览后单独导入。

```bash
skillshare plugin import review@team --from claude --no-tui
```

如果同一个逻辑套件在不同工具中使用不同的原生发行版，请针对每种
发行版使用相同的 `--name` 与对应的 Target，分别执行 add/import。
Skillshare 不会依据显示名称来推断等价关系。

导入记录本机安装。在另一台机器，sync 会跳过 native-only 声明并提示需要本机导入。请先在原生客户端安装，再以相同的 `--name` 导入本机 ID。也可使用 dashboard 的软件包选择或 TUI 的具名选项。导入已有来源声明不会改变共享来源或其他机器的安装。

[Plugins](/docs/reference/commands/plugin#host-state)

如果某个 Agent 上的 plugin 是导入的，而这个 plugin 有 Git 或本地来源，可以在它那一行的菜单，或更新对话框的那一行，选择 **Let Skillshare manage**。预览会一次完成两件事：移除该 Agent 自己安装的那份，并从来源安装；安装会被阻止时，什么都不会改。之后 Skillshare 会和其他 Agent 一起检查、更新它。npm 包和关闭同步的 Agent 不会有这个选项。

## 选择同步到哪里

每个受管理的绑定都有一个复选框。该复选框的含义是**在同步中包含此
Target**，而不是“在该 Agent 内部启用”。

- 勾选它，然后同步以安装缺失的 plugin。
- 打开某个 plugin 的行，也会列出（未勾选）该 Source 拥有对应套件的其他
  Agent。勾选其中一个会打开安装预览。Source 无法提供服务的 Agent，会在该行
  末尾计数显示，点击该数字即可查看原因。
- 添加 plugin 时可以一个 Agent 都不勾。它会留在 Skillshare 中并显示 **尚未选择 Agent**，在你于该行勾选 Agent 之前不会安装任何东西。
- 取消勾选，然后同步以移除该受管理的安装。
- 该套件定义仍会保留，你之后可以再次选取该 Target。
- 在 Claude 或 Codex 内部被停用的 plugin 会保持停用状态；请在该工具中
  管理其原生设置。
- 从同一个 Source 添加的 plugin 会合并成一行，显示其中有几个在同步。展开它可看到每个 plugin 自己的行；这一行的菜单可一次全部更新、暂停或恢复同步，或全部移除。
- 勾选行最前面的方框（可跨区块）就能一起操作。底部的操作栏可开始或暂停同步、更新上次检查找到新版本的项目，或全部移除；不适用的 plugin 会被跳过。
- 想让某个 plugin 只安装在部分机器上时，在不同的那台机器上打开它的菜单，选择 **只设置这台机器…**。每个 Agent 会有一个针对这台机器的开关，下方显示其他机器的状态；**还原** 会恢复为那个状态。这项选择保存在这台机器的状态中，而不是共享配置，该行及其 Agent 会显示 **这台单独设置**。在行里勾选 Agent 会改变所有机器，并清除这台机器自己的选择。对应的 CLI 选项是 [`--machine-local`](/docs/reference/commands/plugin#machine-local)。

在控制台中，Plugins 页面右上角的 **Sync** 方框，会列出下一次同步将为
每个 Agent 安装或移除的内容。其按钮会打开预览；在你确认之前，任何
Agent 都不会发生变更。plugin 列表会立即显示，而方框下方的 **Agents**
栏位则会在各 Agent 的 CLI 逐一响应后陆续填入。
运行后，方框会列出结果：失败排在最前，接着是其他变更，结果相同的 Agent 合并成一行。没有变化的项目收成一行 **Unchanged**，展开后每个 plugin 一行，Pi 包单独列出。预览也用同样方式，把不会变动的项目收在要执行的变更下方。列表会显示每个 Pi 包的已安装版本，读取自 Pi 安装的包。

```bash
skillshare plugin disable review --target codex --no-tui
skillshare sync plugins --dry-run
skillshare sync plugins --no-tui
```

某个 plugin 的菜单中有 **View files**：这是其 Source 的经审核本地副本，
为只读，并以渲染后的 Markdown 呈现。被 import 的 plugin 没有本地副本，因此
也没有此选项。

页面标题栏或 plugin 菜单中的 **Share** 会列出从 HTTPS Git Source 添加的 plugin。勾选几个后，
复制一条命令即可按顺序把它们全部加入。每个 add 都带 `-g`，所以即使在项目里运行，也会加入全局配置。
命令默认还带 `--no-tui`，加入时不会询问；运行的人之后再到 Plugins 页面勾选 Agent 安装。
勾选「每个项目都询问要安装到哪里」会去掉 `--no-tui`，每次加入都会打开 Agent 选择界面。
来自本地目录的 plugin 不会列出，因为那个路径只存在于你的机器上。

同一个对话框还会在 plugin 之后列出 npm 包。npm 包在添加时下载，所以命令会指定 target：
`skillshare plugin add npm:<package> --target pi -g --no-tui` 会直接装进 Pi，只有 Oh My Pi 有的包则指定 `--target omp`。
勾选「每个项目都询问要安装到哪里」时，命令不带 target，改为询问要用哪些 target。
来自 Git 或本地路径的 Pi 包不会列出。

Plugin 与一般的 Skill 及 MCP 同步是彼此独立的。它们所打包的
组件不会同时被复制进独立的 Skillshare Source 中。

## 更新与恢复 {#updates-and-recovery}

仪表板一直开着时，一天内回到 Plugins 页面会直接显示上次的检查结果，不会再询问。重新加载页面、有 plugin 没能检查、在这里新增、同步、更新或移除 plugin，或点 **Check updates** 时，会重新检查。重新检查期间保留已有结果。点击「工具」旁的刷新按钮会重新询问各 Agent；要立即检查更新，请点标题栏的 **Check updates**。所有 plugin 会同时检查：每一行在自己的检查完成后就显示结果，标题栏会显示这次检查询问的 Agent（回应前显示为灰色）和已检查的数量。像打开页面时那样，检查与「工具」栏同时进行时，会共用对每个 Agent CLI 的同一次询问；Codex 可能会分开询问，这样检查就不用等它的 plugin 目录。无法检查的 plugin（包括 Agent 的 CLI 在 3 分钟内没有响应的情况）会显示 **Check failed**，鼠标悬停可以看到原因。source 有较新版本的行会显示 `old → new`，标题栏的按钮变为 **Update N**。点击后会打开一个对话框，列出所有有更新的 plugin，默认全部勾选，并显示各 plugin 安装在哪些 Agent 上；取消勾选某个 plugin 或某个 Agent 即可排除。**此版本新增** 会列出更新为 plugin 新增的内容，例如 hooks。**Update N plugins** 会逐个执行所选项目，并把每一行显示为等待中、更新中、已更新、失败或已跳过。**Stop after this one** 会在正在更新的 plugin 完成后停止，其余不再更新。失败的行会列出已更新和失败的 Agent 以及错误信息，**Retry** 只会重新处理失败的 Agent。结果会同步到页面，无需再次检查。如果 source 在检查之后发生了变化，则不会安装任何内容；请再次检查以审核新版本。Pi 的 npm 包是例外：Pi 会安装 npm 标为 latest 的版本。你手动开始的检查如果全部都是最新版本，标题栏按钮会短暂显示 **All up to date**，不会打开对话框。如果剩下的只有导入的 plugin（由各自的 Agent 检查），按钮会改为显示 **No updates; imports not checked**，鼠标悬停可以看到原因。

Pi Roam 的 source 也算在同一个数量和对话框里。每个 source 会连同其中所有 plugin 一起更新，排在其他所选项目之后。Skillshare 还没有管理的 source，或需要先在 Pi Roam 中处理的 source，会列在 **Update inside the Agent** 下。

Claude 可以通过其原生 CLI 进行更新。Codex 会用经审核的快照再次 add 该 plugin；但若它在 Codex 中被停用则不会更新，因为 add 会把它重新启用；导入的 Codex plugin 则通过升级其 marketplace 来更新。Cursor 与 Antigravity 会在检查本地编辑后替换受管理的本地副本。Pi 与 OpenCode 会更新经审核的快照。Oh My Pi 会先移除自己的安装，再重新安装经审核的 commit，不会运行 OMP 原生的 upgrade。Copilot 与 Antigravity CLI 可以在保留已知启用状态的同时刷新一份经审核的 Source。Muse Code 会重新安装刷新后的快照，并让你在 Muse 中停用的 plugin 保持停用；之后请再次批准它的 hooks 和 MCP server。Grok 的更新仍留在原生工具中处理，对话框会把这类安装单独列在 **Update inside the Agent** 下；被 import 套件的限制请参见命令参考文档。不再提供兼容 plugin 的 source 会列在 **Cannot update** 下。无法连接的 Target 会连同原因报告为失败，该 plugin 的其他 Agent 仍会照常更新。

Pi 的 npm 包没有可比对的 source，所以检查时会拿已安装版本和 npm 上的最新版本比较。Oh My Pi 的 npm 包以同样方式检查，比对的是 Skillshare 安装的版本；更新时会像其他来源一样安装新版本。

如果某个 Target 失败，结果仍会保留那些成功的部分。请先解决该原生
客户端的身份验证或配置问题，然后再次同步该 Target：

```bash
skillshare sync plugins review --target claude --no-tui
```

快照由 Skillshare 拥有。如果其内容已在外部被编辑过，Skillshare 会阻止
替换操作，以便你先保留那些编辑内容。plugin 的脚本运行时在快照或 Cursor、Antigravity 的本地副本中留下的 Python
`__pycache__` 文件夹不算编辑（快照的例外是 plugin 的来源本身就带有 `__pycache__`），更新时也不会保留。Source 摘要（digest）用于侦测
变更；它们并不保证每一次原生安装或被 import 的 marketplace 都能在
不同机器间可重现。

如需自动化、范围细节与所有参数，请参见 [plugin](/docs/reference/commands/plugin)。
