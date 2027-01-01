---
sidebar_position: 1
---

# ui

启动 web dashboard 以可视化管理 skills。

远程搜索（`GET /api/search`）和安装预览（`GET /api/preview`）使用与修改操作相同的来源检查，在获取前拒绝跨站浏览器请求。仍支持不带浏览器 origin/fetch 请求头的直接客户端。GitHub API 凭据仅用于 HTTPS `api.github.com` 和 `raw.githubusercontent.com` 的默认端口或 443；跨来源重定向会移除认证信息。

```bash
skillshare ui                  # 在前台运行
skillshare ui start            # 启动（或复用）一个后台 server
skillshare ui stop             # 停止后台 server
```

在默认浏览器中打开 `http://127.0.0.1:19420`。

## 模式

| 模式 | 行为 |
|------|------|
| `skillshare ui`（默认） | 在前台运行 UI server；`Ctrl+C` 停止它 |
| `skillshare ui start` | 在后台启动 UI。仅当项目或全局配置及受信任来源均匹配时，才会复用正常运行的服务器。否则请指定其他 `--port` 或先停止现有服务器。 |
| `skillshare ui stop` | 停止由 `skillshare ui start` 启动的后台 UI server |

## 何时使用

- 通过可视化 web 界面管理 skills、targets 和 sync
- 无需记忆 CLI flag 即可浏览和安装 skills
- 用可视化的 findings 报告运行安全审计
- 与不熟悉 CLI 的团队成员分享 dashboard 视图

## Flags

| Flag | 默认值 | 说明 |
|------|---------|-------------|
| `-p`, `--project` | | 以 project mode 运行（使用 `.skillshare/`） |
| `-g`, `--global` | | 以 global mode 运行（使用 `~/.config/skillshare/`） |
| `--port <port>` | `19420` | HTTP server 端口 |
| `--host <host>` | `127.0.0.1` | 绑定地址（Docker 请使用 `0.0.0.0`） |
| `-b`, `--base-path <path>` | | 反向代理用的子路径（例如 `/skillshare`） |
| `--trusted-origin <url>` | | dashboard 响应的另一个地址，例如 [反向代理](#reverse-proxy) 后面的 `https://tools.example.com`。可重复指定多个 |
| `--no-open` | `false` | 不自动打开浏览器 |
| `--app` | `false` | 在可用时以桌面风格的 Chromium app 窗口打开 dashboard（仅 `start` 模式） |
| `--clear-cache` | | 前台形式下：清除缓存的 UI 资源并退出。与 `start` 结合：先清除缓存，再在后台启动 |

:::tip 自动检测
如果当前目录存在 `.skillshare/config.yaml`，dashboard 会自动以 project mode 启动。使用 `-g` 强制 global mode。
:::

## 示例

```bash
# 默认：在 localhost:19420 打开浏览器（前台）
skillshare ui

# Project mode（管理 .skillshare/ 中的 skills）
skillshare ui -p

# 自定义端口
skillshare ui --port 8080

# Docker / 远程访问
skillshare ui --host 0.0.0.0 --no-open

# 在后台启动并返回 shell
skillshare ui start

# 以无边框的桌面风格 app 窗口启动
skillshare ui start --app

# 停止后台 server（使用记住的 host/port）
skillshare ui stop

# 清除缓存的 UI 资源，然后在后台重新启动
skillshare ui start --clear-cache
```

## Dashboard 页面

侧边栏按任务分组页面：同步、你管理的内容、内容去向何处，以及日常维护。名称下方的一行显示模式和其目录，例如 `Global · ~/.config/skillshare`。

部分页面在需要关注时会在侧边栏显示计数。这些计数在 dashboard 标签页打开时每 15 秒刷新一次：

- **Sync**：一次 sync 会应用的变更
- **Git Sync**：未提交的文件；如果工作树干净，则显示尚未推送的提交数
- **Audit**：最近一次扫描中被阻止的 skills 和 agents（运行一次扫描后才会显示）

| 页面 | 说明 |
|------|------|
| **Dashboard** | skills、agents、extras、MCP servers、hooks、plugins 和 targets 的计数，以及需要关注的项目。卸载有未提交更改、或读不到 git 状态的 tracked repo 时，会说明原因并再次确认，然后把 repo 原样移入回收站，等同 `uninstall --force`。metadata 中有记录、但本机没有 clone 的 tracked repo 会显示 **此设备上没有检出副本**，卸载它只移除其记录和审计接受记录，不会移入回收站。若确认前检出副本已出现，dashboard 会提示，需再次选择 **卸载**。**版本状态** 显示 CLI 与内置技能的版本；`.skillignore` 禁用该技能时显示 **已禁用**，因为 sync 不会把它放进任何非 symlink 模式的 target。**关系图** 标签页画出 source 会把什么送到每个 target：skills、agents、extras、MCP servers、hooks 和 plugins。点一张卡片会亮出它的关系，按某一类的放大镜可看其中一个会到哪里。**Skills** 的放大镜还能只列出 **不是每个目标都有** 的 skills，并标出哪些 target 有或没有；target 从别的 target 文件夹读到的 skill 也算有。如果 target 也会读取别的 target 的 skills 文件夹，卡片会写出它在那里另外读到几个，例如 **Skills 关闭 · 仍读到 19 个**，后面是该文件夹所属 target 的图标；点选后，会从那张卡片画出箭头。线上的标签可以开关 target 的 skills、更改 sync mode、把某个 skill 或 agent 加入或移出它的筛选，以及接上 MCP servers；项目卡片只能查看，并链接到该项目的页面。更改在点 **保存** 写入 `config.yaml` 之前都只是草稿；关闭 **Skills** 时，保存也会立刻移除该 target 的链接。随后 **同步** 会列出将有的变更，并同步每个部分。目的地超过七个时，设置相同的 targets 会共用一张卡片。拖动或双指滚动可移动，双指缩放或鼠标滚轮可缩放 |
| **Sync** | 在写入之前，按 Target 预览每一处变更。每个部分（Skills、Agents、Extras、MCP、Hooks）各有一个区块，有东西要同步时才有勾选框；取消勾选的部分只显示变更数量，不会 sync。在 Target 内部编辑过的文件会被保留，除非开启了 **Force**。**Force** 位于 **Sync** 旁的菜单中，在有 Target 含被编辑过的文件，或同步因 **Force** 能解决的原因失败时出现。只存在于某个 Target 中的项目可以从这里收集回 Source；其他工具链接到 Target 的 Skill 会带有 **another tool** 标签列出，sync 和 collect 不会处理它。每次 sync 会先备份 Target 目录。某个 Target 失败时，其他 Target 仍会 sync：页面会在其他警告上方列出每个失败的 Target 及其部分（Skills、Agents、Extras 或 Config）和错误，常见原因（symlink 指向别处、权限不足、只读文件系统、文件或文件夹不存在、Target 设置无效）还会附上一句易懂的说明；若 Skills 的 symlink 指向别处，或切换到 symlink 模式时为保留本地编辑而停止，会提供 **开启 Force**；变更列表中也会标出该 Target。即使所有 Target 都失败，也会以同样方式列出。标题下方那一行会列出待同步的变更数、说明 skills 与 agents 上次同步的时间以及是否成功，并链接到日志与备份；失败时会有一张卡片列出失败的 Target。每项变更只列一次，并附上会收到它的每个 Target 的 logo，skills 按文件夹分组。项目的 Target 排在全局的后面，收在一个带文件夹图标的胶囊里，每个工具只显示一次；有多个项目收到这项变更时，会显示项目数。悬停在全局或胶囊上，会逐一列出各项目的 Target。目标筛选可以只看一个 Target，或只看全局或某个项目，但不会改变 **同步** 写入的内容。在放副本的目标里（copy 模式，或无法建立文件链接时的 merge 模式），源文件有变更的 skill 或 agent 名称可以点开，查看同步会改什么：每个文件在目标副本与同步写入内容之间的差异；各目标的副本不同时可以切换查看。与源不同的 extra 文件也能用同样的画面打开，即使 **Force** 没开。点开 MCP 或 hooks 的行，只会显示同步会写进该文件的服务器条目或 hooks 事件，env、header 的值等密钥会隐藏；隐藏的值有变更时，末尾会加上 `*`。**Discard all** 会在确认后，把还没有任何 Target 收到的 skills 移到回收站。当某个 Target 的 `include` 过滤条件没有匹配任何 skill 时，会显示提示说明该 Target 收不到任何 skill，**Edit filter** 会打开设置该过滤条件的地方；Git Sync 在 pull 之后也会显示同样的提示。结果会列出本次同步在 Agent 设置中设置、修改或移除的 skill 列表键；无法读取或写入的键会使同步失败，页面会在已同步内容旁显示该失败 |
| **Git Sync** | 提交并推送 source 仓库，推送尚未上 remote 的提交，并拉取。打开页面时会先从 remote fetch，所以 **Pull** 会显示 remote 有多少个新提交。当两台电脑都有新提交时，**Pull and merge** 会保留双方的历史，之后再推送。有未提交的更改且 remote 有更新时，**Commit and pull** 会先保存你的更改。Pull 会同步该仓库 scope 所涵盖的内容（`skills`、`agents`、`extras` 或 `root`），与 [`pull`](/docs/reference/commands/pull) 相同。**Sync both ways** 会提交本地更改、拉取并合并、同步 targets，然后推送，与 [`push --pull`](/docs/reference/commands/push#push-and-pull-together) 相同；遇到冲突时会在推送前停止。冲突的文件会打开版本比较；为每个文件选择完整的本地版本或远程版本（也可以一次全部保留本地或全部采用远程），然后点 **Apply choices and pull**。取消则文件保持不变。当首次 pull 无法与 remote 合并时，它会提供一个强制 pull 选项，用 remote 分支替换本地文件。pull 之后的 sync 无法读取或写入 skill 列表上限的键时，会在该次 sync 的结果旁以警告显示 |
| **Hubs** | 从 Skill 页面进入。列出内置 hub、已保存的 hubs 与你自己的 Hub（**我的**）；选择一个即可过滤并安装其中的 skills。**添加或创建 Hub** 可添加已有的 hub、创建新的 Hub，或导入 `skillshare-hub.json`。自己的 Hub 通过 **编辑** 修改；**分享** 会下载索引并生成 `hub add` 命令。已保存与内置的 hub 可点 **刷新**，不必等两分钟缓存过期就重新读取列表。参见 [`hub`](/docs/reference/commands/hub) |
| **Skills** / **Agents** | 已安装的项目、**Updates** 标签页，以及 **Trash** 标签页。**Install** 可从 GitHub 搜索，或从 URL 或路径安装。点击空的来源字段，或在其中按 ↓，会列出已安装项目的来源，每个 repo 和分支一行，本地文件夹单独列出；输入文字可缩小列表。选择某一行会填入来源和安装时所用的分支，两者都可以再编辑。粘贴的来源不会填入任何内容。菜单里还有打开创建向导的 **New skill** 和 **Link folder**。config 中有尚未安装的条目时，**Updates** 标签页和安装对话框会提供 **Install all**，每个页面只安装自己的类型；不带参数的 [`install`](/docs/reference/commands/install) 会两种都安装。执行检查后，已从来源 repo 删除的 skills 会列出并提供 **Prune** 和 **Prune all**，把它们移到回收站。含有多个 skill 的文件夹安装在这里显示为一行；如果更新会删除其中的 skill 或把它加回来，**全部更新** 会[保持该文件夹原样](/docs/reference/commands/update#folders-skipped-by---all)，并在该行说明原因。**Link folder** 与 [`link`](/docs/reference/commands/link) 一样把文件夹链接到 skills Source：填写路径（该字段会先列出已链接的文件夹，方便填入后修改，再列出安装过 skills 的本地文件夹）、可选的链接名，`follow_source_links` 关闭时还有一个开启它的复选框；被拒绝的文件夹会显示与命令相同的原因。链接的文件夹会以独立分组列出，带有链接图标和它指向的文件夹；该行的图标按钮（悬停时链接图标变为取消链接图标）会先确认，再像 [`unlink`](/docs/reference/commands/unlink) 一样取消链接：文件夹本身不受影响，链接可以从 **Trash** 标签页恢复。链接文件夹里的 skill 仍可单独卸载，它会从该文件夹移到 trash；链接的文件夹没有 **Update repo** 和 **Uninstall repo**。列表和卡片视图可以按 **Folder**（tracked repo、`frontend/react` 这类文件夹，或 **Root**）过滤，也可以按 **Folder** 分组，Root 排在最前，其余文件夹按名称 A→Z 排序。按来源分组时，从同一个 GitHub 仓库安装的 skill 会归入以该仓库命名（`owner/repo`）的同一个分组，每个分组标题会显示其中有多少个 skill，以及其中有多少个已停用。**Set targets** 会为每个 target 打开一个开关，并显示每个 target 能拿到其中多少个 skill。入口有：分组标题上的 **N/M targets** 按钮（列表和卡片视图）、skill 的右键菜单、选择栏，以及 tree 视图的详情。关闭某个 target 时会先确认，然后把这些 skill 加入该 target 的 `exclude` 列表，下次 sync 就会从那里移除，写入同一个 skills 文件夹的 target 也会一起切换，所以它们的过滤条件保持不变；打开时则把这些条目移除，并把 `include` 列表中没有的 skill 加入其中。开关只会移除单独对应其中一个 skill 的条目，所以你写的其他 pattern 会保留，通知会说明仍有多少个 skill 被 pattern 排除。symlink 模式的 target 会获得所有 skill，被 skill 自己的 `targets` 字段排除的 target 无法打开，两者都显示为锁定。只有部分 skill 的该字段排除某个 target 时，那个 target 的数量仍会像各行的图标一样把它们算进去，开关则切换其余的 skill。target 下方，你的每个[项目](/docs/reference/commands/project)也各有一个开关，上面有 **All projects**。它按同样的规则修改该项目自己的 skills 过滤条件，一次应用到该项目的所有工具，并写在声明该项目的文件里。使用 symlink 模式、已关闭 skill 或找不到文件夹的项目会锁定。指向锁定行上的图标，会显示锁定的原因。开关底部的 **Remove the targets limit** 会从有该字段的 skill 中删除它（对于已安装或位于 tracked repo 内的 skill，则在 `.metadata.json` 写入空列表），这样它们会发送到过滤条件允许的所有 target。已停用的 skill 不会同步到任何地方，所以没有可切换的 target，开关也不会改动它们的过滤条件。分组标题（按来源或按文件夹）上的 checkbox 会选中该分组中符合搜索和过滤条件的所有 skill，包括后面页面或收起行里的，其他地方已选的项目不受影响。列表视图中，位于另一个 skill 文件夹里的 skill 会列在那个 skill 下方：点 package 名称后面的数量按钮，会在下方展开它的 skill，并用淡淡的树状线连到 package（package 默认折叠），更深的 package 再往内缩进。搜索时会展开含有匹配项的 package，显示 `1 / 3` 这样的数量，并标出名称里匹配的文字；搜索中收起的 package 在搜索改变后会重新展开，搜索前展开的 package 保持不变。分页只计算顶层的行。每一行以一行显示 frontmatter 里的 `description`，该行获得键盘焦点时显示全文；可在 **分组与排序** → **显示** → **描述** 隐藏。**全部展开** / **全部折叠**也会展开和折叠 package，选择栏会显示已选但未显示的项目数。只有点名称才会打开详情页。卸载 package 时，它文件夹里的 skill 也会一起移到 trash，确认对话框会显示数量。**tree** 视图左侧显示 source 文件夹，右侧显示详情：点击文件夹或 skill 进行选择，Cmd/Ctrl 点击加入选择，Shift 点击选择范围，双击 skill 打开它。右侧可以用一个开关启用或停用所有选中的项目（被 `.skillignore.local` 的 `!` 规则保持启用的项目会报告为失败并附上原因）、打开同样的 target 开关，并列出每个 skill 各自的开关；tracked repo 还提供 **Update repo** 和 **Uninstall repo**。带有 `disable-model-invocation: true` 的 skill 会在列表、卡片和详情页上带有 **manual only** 标签，这与 [`list`](/docs/reference/commands/list) 用 `m` 切换的状态相同。从远程默认分支以外的分支安装的 skill 或 agent（`install --branch`）会在列表、卡片和 **Updates** 标签页上以标签显示该分支。frontmatter 设置了 `metadata.version` 的 skill 和 agent 会在列表、卡片、树状视图的详情和 **Updates** 标签页上以 `v1.2.0` 这样的标签显示它；**Updates** 上 tracked repo 的行包含多个 skill，不显示版本。详情页以 **Version** 列出它，下方的 **Commit** 是安装时的 commit。从远程来源安装的 skill（tracked repo 除外，它在 **Git Sync** 切换分支）在详情页的 **Branch** 中列出来源的分支，适用于任何主机上的 Git 远程（HTTPS 或 SSH）。选择分支后会先确认，再经过与 update 相同的安全审计和本地修改检查，从该分支重新安装。如果该分支没有这个 skill，会保留当前的安装。在项目中，切换成功后也会把分支记录到 `.skillshare/config.yaml`，让团队成员从该分支安装。在 skill 编辑器中，**Add field** 会描述每个 frontmatter 字段的作用。**Sync skills** / **Sync agents** 会先预览，然后只将该类型 sync 到每个 target；在更新、卸载或 collect 之后，点击 **Sync Now** 也会打开同一个对话框。文件浏览器会通过被跟随的 source 链接列出 `SKILL.md` 和附件，包括链接本身就是 skill 根目录的情况。 从同一个 repo、同一个路径装了不止一份的 skill 会显示 **Duplicate** 标签，列表上方的提示可打开 **Choose which to keep…**：每个这样的 skill 留一份（group 目录里的、最上层的、最近安装的，或你选的那份），**Compare** 以左右并排逐个文件比较两份，其余副本按 [`doctor`](/docs/reference/commands/doctor#duplicate-installs) 的建议禁用。Dashboard 的 **Needs attention** 与 Doctor 页面也会打开同一个对话框。来自 GitHub 的来源分组会显示所有者的头像，由浏览器从 `avatars.githubusercontent.com` 加载。 |
| **Extras** | **文件夹**：与 skills 一起同步的 rules、commands 和其他目录。**Edit target** 可修改 Target 的文件夹、文件名、模式、flatten 设置和[文件过滤](./extras.md#choosing-files)，并实时预览；**Edit extra** 可重命名 extra，或改为指向另一个来源文件夹。在 global mode 下，列表还会显示项目在 [`projects`](/docs/reference/targets/configuration#projects) 中声明的 extras，以 `<project>@<extra>` 表示，并带有可打开该项目的标签；它们会在这里和 **Sync** 中同步，其菜单会打开该项目的 **Extras** 标签页，在那里编辑。此页面的 **Add extra** 用于添加顶层 extra。**关联图** 画出每个 extra 同步到哪些 target，并标出需要同步的项目；点选 extra 或 target 就能看它和谁有关。图上只有顶层的 extras，项目的 extras 在该项目的 **Extras** 标签页有自己的关联图。参见[项目的 extras](./extras.md#project-extras)。**AGENTS.md**：在 global mode 下是共享 `AGENTS.md` 以及哪些 target 在使用它们；在项目中是项目的 `./AGENTS.md` 以及每个 target 是否会读取它。参见[让多个工具共用一份 AGENTS.md](../../how-to/daily-tasks/sharing-instructions.md)  **Memory**: [记忆共享教程](../../how-to/daily-tasks/sharing-memory.md)（英文截图）。搜索、预览、编辑、删除笔记、INDEX 链接、用 **关联图** 查看笔记之间的链接和索引走不到的笔记、冲突时保留草稿、文件备份历史与恢复，以及 **连接 → 修改 N 个文件**；配置状态不代表已读取 |
| **MCP** | 每个 server 一行，行上的计数按钮显示它同步到的 Agents 的 logo，并会打开它们的开关；使用 **默认目标**、没有同步到任何 Agent，或 Pi 使用工具的方式不是默认时，名称下面会有一行说明。开关中的 **改用默认目标** 会移除该 server 自己的列表；server 对话框会在 **目标** 旁显示 **使用默认目标** 或 **自定义**，并提供同一个链接。**添加 MCP** 接受 URL、命令、粘贴的片段或文件；**从目标导入** 会读取某个已安装 Agent 现有的配置。server 对话框在左侧列出各个区块，每个区块会显示它目前的内容：**连接**（唯一必填的区块，其中 **命令或网址** 会根据输入内容决定传输方式）、**加载范围**、**工具**、**目标**，之后每个已勾选的 Agent，或未勾选但仍设置了字段的 Agent，各有一个区块，用于它的原生字段。项目不显示 **加载范围**，`skillshare mcp serve` 没有 **工具**，关闭开关则是一个只有名称和 **目标** 的简短表单。每个 server 的菜单都有 **查看各 Agent 会写入的配置**，会列出来源和每个 Agent 的文件，并显示你选中的那一个，包括尚未保存的编辑。冲突会提供 **从该 Agent 导入** 或 **使用来源覆盖**。server 对话框的 **工具** 区块用于设置[工具策略](./mcp.md#tool-policy)：**加载工具**，它会用对话框当前的设置（无论是否已保存）启动 server 一次并列出工具供勾选；用于 `*` 通配符的 **排除规则** 行；该区块会列出每个未应用部分策略的所选 Agent，设置了策略时该行会显示一个标签。对于 Pi server，对话框还提供 [Pi 内置 MCP](./mcp.md#pi) 的设置：描述、Pi 使用工具的方式和其他 Pi 设置，后者以 JSON 形式填写 [`piOptions`](./mcp.md#pi-options)，说明位于信息提示中。**默认目标** 用于编辑 `mcp.targets`。Sync 框中的 **Sync MCP** 会列出待写入的更改，并只写入 MCP 配置文件，同时为每个文件保留一份备份；其下方的 [**检查**](./mcp.md#check-servers-before-an-agent-starts-them) 用于检查 server，**备份与还原** 用于预览并恢复这些备份。 server 对话框的 **加载范围** 可选 **所有项目** 或 **指定项目**，后者即[共享 server](./mcp.md#share-a-server-with-chosen-projects)，只要有这类 server，列表就会分成 **全局** 和 **只在指定项目** 两区，其行会显示 **N 个项目**。展开该行，或在对话框选择 **指定项目**，即可勾选要加载它的项目，**添加文件夹…** 可加入尚未列出的项目。每个使用它的项目会显示它的[覆盖](./mcp.md#override-a-shared-server)（继承时显示 Pi 使用工具的方式）；在该行中还带一个按钮，可为该项目打开 **覆盖** 对话框。自己定义了同名 server 的项目会标上 **有自己的 …**。每个项目上的箭头会打开它的 **MCP** 标签页，但要等勾选和对话框的字段已保存或放弃后才可用。被项目[为 Pi 覆盖](./mcp.md#override-a-global-server)的全局 server 会显示 **N 个覆盖**，其行下列出这些项目及各自改了什么；点项目链接会打开它的 **MCP** 标签页，同样要等勾选已保存或放弃。移除这类 server 时，这些项目的文件也会列在它的变更中；为它选择 **指定项目** 时会警告保存后这些覆盖会被移除，已勾选的项目也一样。 |
| **Plugins** | 每个 plugin 一行，以及它的 Agents 开关。展开一行还会列出该来源支持的其他 Agents；勾选一个会预览安装效果。行菜单可以同步、更新、移除，或打开 **View files**，即 Skillshare 审阅过的本地副本的只读浏览器。从同一个来源添加的 plugin 会合并成一行，它的菜单一次作用于全部。行最前面的方框可选取该行，**全选** 可选取整个区块，底部的操作栏可对选取项目开始同步、暂停同步、更新或移除。**Share** 会复制一条命令，从 HTTPS 来源添加勾选的 plugin，并让 Pi 安装勾选的 npm Pi 包。 **config.yaml** 按钮会打开“设置 → 文件”并定位到 `plugins:` 区段。 **Add plugin** 后进入 **Skills and MCP servers** 标签页（发现之后），可以[解包](./plugin.md#unpack) Agent Plugin：选择它的 skills 和 MCP 服务器、服务器写入哪些 Agents、保存的名称，以及放置 skills 的文件夹，然后依次点 **Review changes** 和 **Apply changes**。审阅画面会指出被 audit 阻止的项目，**Add anyway** 可对该版本接受这些 finding，也会列出将运行或接收不同内容的服务器。**A plugin** 标签页则改为以原生方式安装。已解包的 plugin 与其他 plugin 并列显示，带有 **Unpacked** 标签、版本和更新状态。展开一行会显示它添加的 skills 和服务器；菜单有 **Check for updates**、**Update**、**Choose skills and MCP servers…** 和 **Remove**，其中 **Remove** 会把它的 skills 移入 trash，并保留你编辑过的。会新增服务器，或改变服务器运行或接收内容的更新，会先要求确认。dashboard 没有 `--force`、`--skip-audit` 或阈值选项，这些请使用 CLI。它们的 skills 和服务器仍在 Skills 和 MCP 页面中以只读方式显示，并标明所属 plugin。 参见 [Manage plugins across tools](/docs/how-to/daily-tasks/sharing-plugins) |
| **Targets** | 带状态的 Target 列表。**添加目标** 还提供 **另一个账号**：你已在使用的某个 Agent 的第二个配置文件夹；以及 **自定义目标**：不在列表里的工具。两者都会显示工具从哪里读取 skillshare 同步的内容。每个 Target 的页面可编辑 include/exclude filter，并把本地专属的 skills 收集回 Source。账号 Target 在列表和它的页面上都有一个终端按钮，可以复制它的 [`skillshare run`](/docs/reference/commands/run) 命令。右栏是筛选摘要；点 **编辑筛选**（还没有筛选时是 **设置筛选**）会打开对话框，规则和它放行的行并排。对话框里 pattern 会显示它匹配的行数，什么都不匹配的规则会标出来，输入时会建议名称和 pattern，三条以上开头相同的规则可以合并为一个 pattern，每一行的开关可以排除它或加回来。改动会立即反映在页面上：**取消** 会还原打开对话框时的规则，点页面的 **保存** 才会写入。悬停规则会标出它匹配的行；悬停一行会出现 **排除**、**加入包含** 或 **取消排除**，结果因改动而变化的行会短暂着色。filter 预览上方的搜索框可按名称筛选行，并标出匹配的文字；它只改变显示的行，不改变 filter。项目页面和 Extras 的 **Edit target** 对话框也使用同一个预览和搜索。**同步内容** 列以链接列出每个 target 拿到的内容：**Skills**、**Agents**、**MCP**、**Hooks** 及数量、Pi 的 **Extensions**，以及连接了共享 `AGENTS.md` 的 target 指令文件；点击即打开 target 页面的对应标签页。有 MCP 配置文件的 Target 会多一个 **MCP** 标签页，每个 server 一行；点一下就会保存，**Sync all targets** 会写入所有 Target 的 MCP 配置文件。每个 Target 还有一个以其指示文件命名的标签页（**CLAUDE.md**、**GEMINI.md**、**AGENTS.md** 等），显示读取顺序、编辑该文件，并可将其转换为 `AGENTS.md`。所属 Agent 有 [skill 列表上限](/docs/reference/commands/sync#skill-listing-limits)的 target，其页面会显示 skill 列表用掉了多少上限、是否超出上限，并可按 Agent 自己的单位设置或清除 [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget)；下一次 sync 尚未写入该上限，以及在 skillshare 之外设置的值使其无法生效时，页面都会说明。只有在 global 模式下、sync 会写入其设置的 Agent（Claude Code 和 Codex）才有编辑器；其他 Agent 以及 project 模式下，只能清除已设置的上限。受管理项目的 target 只显示上限，不提供编辑器 |
| **Projects** | 仅限 global mode。global 配置会 sync 进的项目文件夹，来自 `config.yaml` 中的 [`projects`](/docs/reference/targets/configuration#projects)、只保存在本机的项目（标记为 **此机器**）和 [`mcp.projects`](./mcp.md#projects-in-the-dashboard)。同样的项目也可以在终端中通过 [`skillshare project`](./project.md) 管理。**添加项目** 需要填写文件夹、它的 Target 和要 sync 的内容，除非在对话框底部的 **保存到** 选择 **只存在这台机器**，否则会保存到 `config.yaml`（当 [`projects_storage`](/docs/reference/targets/configuration#projects-storage) 为 `machine-local` 时默认选择只存在这台机器）。**把里面的每个 Git repo 都设为项目** 的效果和 [`project add --scan`](./project.md#scan) 相同：在**在哪里查找**列出 `.worktrees` 这类文件夹，点**检查**后会先列出每个文件夹是 Added、Kept 还是 Skipped 以及原因，确认后才写入。勾选了 MCP 和 Hooks 时，会为每个新增的项目设置。编辑会保存在项目所在的位置。要移动已保存的项目，请使用 `skillshare project localize` 或 `share`。移除一个被本机覆盖的项目时，会询问是只移除本机的副本，还是连 `config.yaml` 中的一并移除。移除项目后，它在 `mcp.projects` 和 `hooks.projects` 的设置会保留，所以文件夹仍会列出；再移除一次就会删除这些设置。每个项目都有带 filter 的 **Skills** 和 **Agents** 标签页，可以预览并查看会写入的文件夹，还有一个 **MCP** 标签页，用于在该文件夹中关闭 global server 或为它添加自己的 server，并提供 **检查** 来检查这些 server。**Sync project** 会先预览，然后只 sync 该项目的 skills、agents、extras 和 MCP。已经指向某个项目文件夹的 Target 可以被转换。项目的 **MCP** 标签页还可以在 **选用** 中打开[共享 server](./mcp.md#share-a-server-with-chosen-projects)，其中的铅笔按钮可修改该项目[覆盖](./mcp.md#override-a-shared-server)的内容，被覆盖的 server 会带 **已覆盖** 标签；Pi 会加载的 global server 行也有同样的铅笔按钮，可修改[该项目中 Pi 的 exposure](./mcp.md#override-a-global-server)。**加载流程** 会画出 server 从哪来、哪些 Agents 会加载它们（包含全局 server）；指针移到方块上，或用键盘聚焦，就能看到里面有哪些 server。**Skills** 和 **Agents** 标签页会显示目标、**同步的文件不显示在 git status 中**（项目的 [`git_exclude`](./project.md#git-exclude)，保存时生效）、开关、可区分同步与跳过项目的预览和筛选、会写入的文件夹以及同步模式。**Extras** 标签页列出该项目声明的 extras，并可添加、编辑和移除它们，target 路径相对于项目文件夹；**Edit extra** 只负责重命名，**Remove** 还可以把 extra 投放的文件从文件夹中取走。**Hooks** 标签页列出该项目的 hook，**停止管理这里的 hook** 会把文件夹从 `hooks.projects` 移除，下次 sync 时会删除 Skillshare 写在那里的 hook |
| **Context** | 位于 **Maintain** 下，在 **Audit** 之上。**Skills** 标签页像 [`analyze`](./analyze.md) 一样，针对你选的 skill target（`?target=`）估算每个 skill 为其上下文增加了多少 token，并在该 target 的 skill 列表超过其 Agent 自身上限时发出警告（[Skill 列表上限](./sync.md#skill-listing-limits)）。Skills 会先显示，并带上次的使用次数（如果有），同时读取会话日志来更新次数。**MCP** 标签页（`?tab=mcp&agent=<target>`，项目则为 `<root>@<target>`）有 Agent 选择器，并显示已统计的 token 数与 [`warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget) 的对比、工具数量、已统计的 server 数、超出预算的警告，以及每个 server 一条的条形图；没有被任何 live 检查统计过的 server 会标上 **not counted**。点击 **Server**、**Tool** 或 **Tokens** 列标题即可排序；再次点击同一列可切换升序或降序。按 Tool 或 Tokens 排序时，尚未统计的 server 始终排在最后。**Check live** 运行 [`mcp check --live`](./mcp.md#count-tool-tokens)，它会启动每个 server，并刷新这些数值。同步之后，**Sync** 页面会对每个超出预算的 MCP target 给出警告，并附 **Open Context**；**MCP** 页面的右侧栏有一张 **Context cost** 卡片，显示 token 最多的全局 target（只有项目加载 server 时，显示最重的项目 target） |
| **Audit** | 对 skills 和 agents 的安全扫描，按严重程度列出 findings。[跟随的 source 链接](/docs/reference/targets/configuration#follow_source_links)无法读取时，Skills / Agents 标签页旁会标出 **扫描不完整**，以免把部分扫描误认为完整扫描；此时扫描完成后会显示警告而不是全部正常，dashboard 的 **Needs attention** 中也会列出。**Rules** 标签页按类别浏览每一条规则：可以关闭某一条、更改其严重程度、把某个严重程度应用到整个类别、选择扫描 profile（`default`、`strict`、`permissive`；选择 `strict` 会把较宽松的阻止阈值一并提高到 `HIGH`），或打开自定义 `audit-rules.yaml` 的编辑器 |
| **Settings** | 带标签页：**General**（source 路径、sync 模式、更新检查、[内置审计规则](./audit-rules.md#builtin-rules)、审计阈值、日志保留条数，以及清理 [plugin 旧副本](./plugin.md#prune-copies)）、**Appearance**（风格、模式、语言和自定义主题编辑器）、**Backup**（target 文件夹快照、`AGENTS.md` 等文件的早期版本，以及 MCP 配置备份；参见 [`backup`](./backup.md#dashboard)）、**Log**（操作历史）、**Health**（与 [`doctor`](/docs/reference/commands/doctor) 相同的检查）、**Extensions**（同步时的文件转换；**View files** 在页面中以只读方式显示 extensions 文件夹，**Open directory** 在文件管理器中打开它）、**Files**（`config.yaml`、`.skillignore` 和 `.agentignore` 的直接编辑器；存在 `.skillignore.local` 或 `.agentignore.local` 时，因为它在该文件之后套用、可以覆盖它，编辑器会在上方显示它的规则） |

点侧边栏底部的指南针按钮，会打开 **功能导览**：给新手看的短片。最上面六支介绍 Skillshare 能帮你做什么，例如一份配置给每个工具用、换电脑时把 skill 一起带走；下面的操作说明按页面分组。选一部就会播放；下方的进度条可以暂停或跳到其他时间点，箭头回到列表。开启减少动态效果时，短片只切换画面，不会移动。

还没有内容的页面，以及不容易想象的选项（例如跟踪 repo 或添加项目），会播放一次简短的示范，点 **重播** 可以再看一次。设置页的示范要等你换了同步模式才播放。开启减少动态效果时，只显示示范的最后画面。

更改列表旁的 **放弃更改** 会在确认后，将所选 Git 范围内所有已跟踪的文件和暂存区恢复至最后一次提交，并删除未跟踪的文件和文件夹。被 Git 忽略的文件、嵌套 Git 仓库、残留文件夹，以及 `root` 范围的 `config.yaml` 都会保留。此操作不会更改提交记录，也不会推送到远程仓库，且无法撤销。**试运行** 只会预览，不会更改文件。仓库必须已有第一次提交，才能放弃更改。

Git 冲突比较使用完整文件版本。可以逐个文件选择本机或远端，也能用 **全部保留本机**／**全部保留远端** 一次选择，再在应用前调整个别文件。选择已删除的一方会在合并中删除该文件。双方的提交历史都会保留；取消不会修改文件。

在 **Updates** 标签页中，进度条会显示更新进度，正在更新的行也会标记出来。被阻止或失败的更新会显示在搜索框下方的单独区域，搜索和筛选器也会缩小这个区域，与列表相同；隐藏了其中部分行时，会显示隐藏的数量和 **Clear filters**。同一仓库的 skill 只获取一次，这些行会一起标记为更新中并一起完成；在 upstream 中没有变化的 skill 保持不变，并显示为已是最新。更新成功后，标签页会检查该类型是否有待同步变更。只有有变更可应用时才会显示 **Sync Now**；没有差异时会提示无需同步。现有 symlink 已能读取更新后的 source 内容。同步检查失败时会显示错误与 **Retry**，不会误报全部为最新状态。 链接指向的 Git checkout 会以信息行显示链接名称和目标路径。与 `skillshare update --all` 一样，此标签页不会检查、更新或强制重试这些 checkout；请自行管理，或在 CLI 中按名称明确更新。 **Check for updates** 会检查已安装的 skill、agent 和追踪的仓库。在 Skills 标签页勾选行后会出现 **Check N selected**，只检查选中的 skill 和追踪仓库；其他行保留上次的结果。 搜索框可输入文本或 `pr-*` 这样的 glob，与名称和目录匹配（不含 glob 的文字也会与 source 匹配）；**Source**、**Status** 和 **Folder** 筛选器可进一步缩小列表，每个选项都会显示选中后剩下的行数。在未设置搜索或状态筛选时，已是最新的行会折叠到 **Show N up to date** 中。**Update all** 会跳过上次检查为已是最新或已在上游删除的行（后者交给 **Prune**）；尚未检查、检查失败以及有本地修改的项目仍会纳入。检查失败的行会在名称下方说明原因，点击标签页标题下的失败数量，即可只筛选出这些行。在 Skills 标签页，来自 Git source 且有更新的行带有 **Preview**，可在运行前查看更新会带来什么：对 skill 显示每个变更文件在已安装 commit 与最新 commit 之间的 diff；对追踪的仓库显示新的 commit 及其涉及的文件。有本地修改的 skill 带有 **View changes**，可查看这些修改，并可选择 **Merge** 或 **Force overwrite local edits**。每一行的 `⋯` 菜单包含适用于该行的操作：**Check for updates**（仅限 skill）、**Update**，以及对于位于 GitHub、GitLab 或 Bitbucket 的 source 的 **Open on GitHub**（或 GitLab、Bitbucket）。链接会打开 source 所跟随的分支。未指定分支安装的 source，检查得知远端的默认分支后，链接会以该分支名称打开；检查之前则打开 `HEAD`。 完整的 **Check for updates** 也会在 **New upstream** 部分列出自你上次安装或更新后才加入来源仓库的 skills。**Install** 与 **Install all** 会运行和 `skillshare install` 相同的安全审计，并以相同方式显示结果：被审计拦下的 skill 会打开 **Security threats detected**，附上其发现和 **Force install**；低于阈值的发现会打开 **Installed with warnings**。被拦下的行会保留第一条发现，并提供 **Retry**。

在 Skills 标签页，**还不会更新**会列出 [Skillshare 认识的 CLI](/docs/reference/commands/update#cli-skills) 所附带、但没有来源记录的 skill，以及命令还没有在这台电脑同意的 skill。**设置更新**会先显示要运行的命令或 GitHub 文件夹，再让你点击**同意并更新**。由命令更新的 skill 会显示**更新时会检查**，而不是检查结果。命令失败时，该行会打开 CLI 自己的消息和输入新命令的字段。安装对话框的来源字段可以粘贴安装命令，收集对话框也能为这类 skill 设置更新。只有在运行 dashboard 的那台电脑上打开，并且没有经过反向代理时，dashboard 才会运行新的命令。 项目列出了这类 skill 而这台电脑还没安装时，**安装缺失项**会先显示它的命令。

旧链接如 `/collect`、`/install`、`/search`、`/trash`、`/backup`、`/log` 和 `/doctor` 会重定向到新位置，`/analyze` 和 `/skills?tab=analyze` 会重定向到位于 `/context` 的 **Context** 页面，并保留 `target`。

**Files** 标签页在编辑器旁边放了一个面板，窗口较窄时则放在编辑器下方。对于 `config.yaml`，它会显示光标所在字段的作用、文件结构以及尚未保存的变更；对于 ignore 文件，它会列出当前这些 pattern 隐藏了什么。`Cmd+S` / `Ctrl+S` 保存。如果 `config.yaml` 在你打开之后发生了变更（例如终端添加了一个 target），保存时不会写入任何内容，会保留你的文本，并让你选择重新加载当前文件。保存成功后，被替换的版本会保留在[文件历史](./backup.md#file-history)中。**Audit -> Rules -> Edit YAML** 下的规则编辑器有同样的面板，外加一个 **Test** 标签页，可以用你粘贴的行来测试某条规则的正则表达式。

### 主题系统

Dashboard 有三种风格和三种颜色模式，可通过侧边栏的 **Theme** 按钮或 **Settings -> Appearance** 切换：

| 设置 | 选项 | 默认值 |
|---------|---------|---------|
| **Style** | `Clean`（安静、紧凑；桌面宽度下页面位于内嵌面板之上）、`Playful`（墨色描边、偏移阴影、手写标题）、`Custom`（在 Clean 或 Playful 之上使用你自己的颜色） | Clean |
| **Mode** | `Light`、`Dark`、`System`（跟随操作系统偏好） | Light |

**Custom** 会在 **Settings -> Appearance** 下打开主题编辑器。你可以从 14 个预设（Clean 10 个、Playful 4 个）中选一个开始，也可以自行选择基础风格、强调色、背景色调、圆角和字体；基础风格为 Clean 时，还能为页面加上点点纹理，并设置卡片和列表浮起的程度。**Advanced** 还提供单独的链接颜色；基础风格为 Clean 时，还有布局、标题和按钮样式、边线和图标粗细，以及玻璃效果的范围：**Floating**（菜单和固定的工具栏）、**Everywhere**（卡片、列表和侧栏也是玻璃，页面后方有柔和的光晕）或 **Solid**（实色）。除非你自行设置深色强调色，否则深色模式的颜色由强调色推导而来。所有文字颜色都会被调整到在其所处表面上达到 4.5:1 或更高的对比度，若编辑器改动了你选择的颜色，会给出提示。字体只会改变英文字母和数字，中日韩文字仍使用系统字体；界面是这三种语言时会多一个开关，打开后会加载对应的 Noto Sans。System 以外的字体会从 Google Fonts 加载。编辑器顶部的预览会在你调整选项时始终保持可见，并短暂高亮每次更改影响的部分；修改过的预设会标示为已修改，再选一次即可还原。每个色码字段也能打开系统的取色器。

**Share** 可以将主题导出为小型 JSON 文件、导入 JSON 文件，或复制一个链接；打开该链接会进入 **Settings -> Appearance**，并提示是否应用该主题。链接会在复制它时所用的同一个 dashboard 地址上打开。

主题偏好（包括自定义主题）会持久化在此浏览器的 localStorage 中。在 dashboard URL 中加入 `?style=clean|playful|custom` 和 `?mode=light|dark`，即可为该浏览器指定风格或模式。

### Project Mode 差异

在 project mode（`-p`）下运行时，dashboard 会有以下调整：

- **Sidebar** 在名称下方显示 `Project · <project path>`
- **Git Sync 页面** 被隐藏（project skills 使用项目自己的 git）
- **Sync** 只备份 agent target 目录，与 `skillshare sync -p` 相同
- **Backup 标签页** 在 Settings 中被隐藏（改用版本控制）
- **Tracked Repos 区块** 从 Dashboard 中隐藏（不适用）
- **Settings -> Files** 显示的是 `.skillshare/config.yaml` 和项目级的 `.skillignore`，而非全局版本
- Dashboard 的 **版本状态** 显示全局 source 中的内置技能（它安装在那里），并标注 **全局**
- **Available targets** 列出的是 project 级 target（例如相对于项目根目录的 `.claude/skills/`）
- **Targets** 统计并切换 project 的 MCP server，写入 project 自己的文件（例如 `.mcp.json`）。Claude Code、OpenCode、Kilo Code 和 Pi 的 **MCP** 标签页还会列出在这个 project 关闭全局 server 的开关
- **Install** 会自动协调 project config 中的 `skills:` 条目
- **Extras -> AGENTS.md** 编辑的是项目的 `./AGENTS.md` 而不是共享文件，并为只读取自己文件的 target 提供一个小修正

## UI 预览

<div style={{display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: '1rem'}}>
  <img src="/img/web-install-demo.png" alt="安装流程" />
  <img src="/img/web-dashboard-demo.png" alt="仪表板关系图" />
  <img src="/img/web-skills-demo.png" alt="技能浏览页面" />
  <img src="/img/web-skill-detail-demo.png" alt="技能详细信息页面" />
  <img src="/img/web-sync-demo.png" alt="同步控件" />
  <img src="/img/web-search-skills-demo.png" alt="GitHub 搜索界面" />
  <img src="/img/web-projects-demo.png" alt="列出项目文件夹的 Projects 页面" />
</div>

## REST API

web dashboard 在 `/api/` 下暴露一个 REST API。所有端点都返回 JSON。

| Method | Path | 说明 |
|--------|------|-------------|
| GET | `/api/overview` | skill/target 计数、模式、版本、config 目录（`configDir`） |
| GET | `/api/resources?kind=skill` | 列出所有 skills 及其元数据 |
| GET | `/api/resources/{name}` | skill 详情 + SKILL.md 内容 |
| GET | `/api/resources/templates` | 获取用于创建 skill 的可用 pattern 和分类 |
| POST | `/api/resources` | 创建一个新 skill（name、pattern、category、scaffoldDirs） |
| DELETE | `/api/resources/{name}` | 卸载一个 skill |
| GET | `/api/targets` | 列出 targets 及其状态、include/exclude filter，每个 target 的预期计数，以及 `skillListing`：每个 target 的 Agent 所采用的 skill 列表上限、它的来源，以及该 target 的 `listing_budget` 的状态 |
| POST | `/api/targets` | 添加一个 target |
| DELETE | `/api/targets/{name}` | 移除一个 target。`warnings` 会列出仍指名它的 MCP 与 hooks 设置；同步过的 skill 副本留在其文件夹时，也会列出仍读取该文件夹的 target |
| PATCH | `/api/targets/{name}` | 更新 target 的设置和 filter；`listing_budget` 设置 `skills.listing_budget`，`0` 表示清除 |
| POST | `/api/targets/exclude` | 把 skill 加入一个或多个 target 的 `exclude` 列表，或从中移除（`targets`、`names`、`exclude`）。每个名称会以字面 pattern 写入，也只会移除这些条目；打开时还会加入 `include` 列表中没有的名称。写入同一个 skills 文件夹的 target 会一起写入。`kept` 按 target 统计指定的 skill 中仍被 pattern 排除的数量。symlink 模式的 target、skill 已关闭的 target 和 project target 会被拒绝；项目请用 `/api/projects/exclude` |
| POST | `/api/projects/exclude` | 对一个或多个项目的 skills 过滤条件做同样的事（`projects` 为 root，另有 `names`、`exclude`），各自写入声明该项目的文件。`kept` 按项目 root 统计。symlink 模式或 skill 已关闭的项目会被拒绝，此时不会写入任何内容。仅限 global mode |
| POST | `/api/sync` | 运行 sync（支持 `dryRun`、`force`、`kind`，以及 `project`：一个已声明的项目根目录，用于将 sync 限定在该项目的 targets）。除非设置了 `dryRun`，否则会先备份 targets。无法读取或写入的 skill 列表键会返回 500，响应体中包含 sync 的结果和 `listing_error` |
| POST | `/api/git/commit` | 从 source 仓库创建一个本地 git commit，但不推送 |
| POST | `/api/git/discard` | 放弃配置的 Git 范围内尚未提交的更改（仅限全局模式，仓库必须已有第一次提交）。支持 `dryRun`；保留被 Git 忽略的文件、嵌套 Git 仓库、残留文件夹，以及 `root` 范围的 `config.yaml` |
| GET | `/api/git/status` | source 仓库状态，包括尚未推送的提交（`ahead`），以及截至上次 fetch 尚未拉取的 upstream 提交（`behind`）。不会执行 fetch |
| POST | `/api/push` | 提交任何变更，然后推送。首次推送时会设置 upstream。当 remote 有本仓库没有的提交时，会以 `409` 和错误码 `push_rejected` 失败；先 pull，再重新 push |
| POST | `/api/pull` | 拉取，然后同步该仓库 scope 所涵盖的内容。分歧的历史会被合并；`.gitignore` 受管区块和 `.metadata.json` 的冲突会自动解决。其他冲突会撤销合并，返回 `409 pull_conflict` 和 `error_params`，包含 `localHash`、`remoteHash` 和 `files` 的双方预览。重试时传入 `resolution: { localHash, remoteHash, choices }`，在 `choices` 中为每个冲突路径选择 `local` 或 `remote`。版本过期或选择不全时会返回新的预览。支持 `dryRun`。当首次 pull 无法合并时，会以错误码 `merge_failed` 失败；用 `force: true` 重试可用 remote 分支替换本地文件。`alwaysSync: true` 时即使没有拉取到新内容也会同步 targets。remote 没有任何分支时返回 `400 remote_empty` |
| GET | `/api/diff` | source 与 targets 之间的差异 |
| GET | `/api/diff/changes?kind=&name=&target=&file=` | 复制的 skill、agent 或 extra 文件（`kind`；extra 的 `target` 是它的路径，`file` 是它的其中一个文件）的逐文件差异：各目标副本与同步写入内容之间；差异相同的目标合为一组 |
| GET | `/api/mcp/changes?path=&project=` | 同步写进 `path` 这个 Agent 文件的每个 MCP 服务器条目的差异，密钥隐藏；`project` 选 Claude Code 按项目的关闭列表 |
| GET | `/api/hooks/changes?path=` | 同步写进 `path` 这个 Agent 文件的每个 hooks 事件的差异，密钥隐藏 |
| GET | `/api/search?q=` | 在 GitHub 上搜索 skills |
| POST | `/api/install` | 从来源安装一个 skill |
| GET | `/api/audit` | 扫描所有 skills 的安全威胁；跟随的 source 链接无法读取时，会像 `audit --format json` 一样加上 `warnings` 和 `incomplete: true`。之前已接受的 findings 带有 `acknowledged: true`，计入 `summary.accepted` 而非原本的严重程度 |
| POST | `/api/audit/accept` | 接受一个 skill 或 agent 的一个 finding，或撤销接受（`{"kind": "skill", "path": "…", "key": "…", "accepted": true}`，`path` 和 `key` 取自扫描结果的 `scanTarget` 与 `acceptKey`）。finding 已不存在时返回 `409` 与 `finding_changed` |
| GET | `/api/audit/rules` | 获取自定义 audit rules YAML |
| PUT | `/api/audit/rules` | 保存自定义 audit rules（会校验正则表达式） |
| POST | `/api/audit/rules` | 创建初始的 audit-rules.yaml |
| GET | `/api/audit/rules/compiled` | 合并内置规则和自定义规则后的每一条规则、当前激活的 profile、当前生效的阻止阈值，以及内置规则是否运行 |
| POST | `/api/audit/rules/builtin` | 关闭或重新开启所有内置规则（`{"enabled": false}`） |
| POST | `/api/audit/rules/toggle` | 启用、禁用或重新评级某条规则或整个 pattern |
| POST | `/api/audit/rules/reset` | 删除自定义规则并恢复内置默认值 |
| PATCH | `/api/audit/policy` | 设置 `blockThreshold`、`profile`，或两者一起。只发送 `profile` 时，如果该 profile 的阈值更严格，也会一并保存。返回当前生效的策略 |
| GET | `/api/log` | 列出日志条目，支持可选的过滤条件 |
| GET | `/api/config` | 以 YAML 形式获取 config，并附带对应其确切内容的 `revision` |
| PUT | `/api/config` | 更新 config YAML。发送 `GET` 返回的 `revision` 后，如果文件在此之后发生了变更，会以 `409` 和错误码 `config_changed` 拒绝保存；不发送时，保存会直接替换现有内容 |
| GET | `/api/skillignore` | 获取 `.skillignore` 内容、存在时的 `.skillignore.local` 内容，以及忽略统计 |
| PUT | `/api/skillignore` | 更新 `.skillignore` 内容。与 `/api/config` 一样可发送 `GET` 返回的 `revision` |
| GET | `/api/doctor` | 运行所有健康检查（JSON） |
| GET | `/api/doctor/stream` | 以 Server-Sent Events 运行所有健康检查：每完成一项发送一个 `check` 事件。较慢的检查会先以状态 `pending` 发送，之后同名的 `check` 事件会取代它，不需要它结果的检查会先发送；最后以 `done` 发送与 `/api/doctor` 相同的 JSON |
| GET | `/api/health` | 存活探针；server 就绪后返回 `200` |
| GET | `/api/version` | 当前/最新版本、是否有可用升级（上次自动检查没有得到结果时 `cliCheckFailed` 为 true），以及 Nix、PyPI 或 pixi 安装时更新 CLI 的命令（`nixUpgradeCommand`、`pypiUpgradeCommand` 或 `pixiUpgradeCommand`）；`.skillignore` 禁用内置技能时 `skillDisabled` 为 true |
| POST | `/api/upgrade` | 就地运行 `skillshare upgrade`（当二进制文件为开发构建时返回 `devMode: true`；通过 Nix、PyPI 或 pixi 安装且有更新的 CLI 待安装时返回 `409`，错误码为 `upgrade.nix`、`upgrade.pypi` 或 `upgrade.pixi`） |
| POST | `/api/restart` | 重启本地 UI server；可选的 `{ "clearCache": true }` body 会先清除缓存的 UI 资源 |

## 就地升级

当 dashboard 检测到有新的 CLI 发布版本可用时，**Update** 对话框和 **Settings → General** 的 **Updates** 区块都会出现 **Update now** 按钮：

1. UI 调用 `POST /api/upgrade`，在宿主机上运行 `skillshare upgrade`。
2. 新二进制文件就位后，UI 调用 `POST /api/restart` 重启本地 server。
3. 浏览器轮询 `GET /api/health`，并在新 server 就绪后自动重新加载。

如果 skillshare 通过 Nix 安装，该端点仍会更新内置的 skillshare skill，但 CLI 交给 Nix 更新。有更新的 CLI 时，它会返回 `409`（`upgrade.nix`），对话框随后说明如何通过 Nix 更新。点击之前，对话框就会说明如何通过 Nix 更新 CLI：`nix profile` 安装为 `nix profile upgrade skillshare`，否则为重新构建 Nix 配置。参见 [upgrade](./upgrade.md#nix-users)。

通过 uv、pipx、pip 或 pixi 安装 `skillshare-cli` 时处理方式相同：该端点会更新内置 skill，有更新的 CLI 时返回 `409`（`upgrade.pypi`），对话框在点击前后都会显示对应安装工具的命令，例如 `uv tool upgrade skillshare-cli`。参见 [upgrade](./upgrade.md#pypi-users)。

由 pixi 安装的 `skillshare` conda 包同样返回 `409`（`upgrade.pixi`），并提示 `pixi global update skillshare` 或 `pixi upgrade skillshare`。参见 [upgrade](./upgrade.md#pixi-users)。

如果运行中的二进制文件是开发构建（`version == "dev"`），upgrade 端点会返回
`devMode: true`，UI 会模拟一次重启而不修改磁盘上的任何内容。

如果自动重新加载没有完成，对话框会提示你运行 `skillshare ui start` 来重新拉起后台 server。

## 反向代理 {#reverse-proxy}

如果想不经过代理，通过 SSH 或 Tailscale 等私有网络打开你另一台机器的 dashboard，请参阅 [Machines on a Private Network](/docs/how-to/sharing/private-network)。

如果你在共享服务器（例如家庭实验室、内部工具平台）上运行 dashboard，并处于反向代理之后，可以用 `--trusted-origin` 传入你在浏览器中打开的地址，并用 `--base-path` 把它挂载在子路径下，与其他服务共存：

```bash
skillshare ui --base-path /skillshare --host 0.0.0.0 --trusted-origin https://tools.example.com --no-open
```

或者通过环境变量：

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

dashboard 只在 `localhost`、形如 `http://192.168.1.20:19420` 的 IP 地址、`--host` 指定的名称以及每个 trusted origin 上响应。其他域名会得到 403，因为 DNS rebinding 攻击会把它控制的域名指向你的机器。每个 origin 写成协议加主机，端口不是默认值时再加端口，例如 `https://tools.example.com` 或 `http://nas.local:8080`。可重复使用 `--trusted-origin`，或在 `SKILLSHARE_UI_TRUSTED_ORIGINS` 中用逗号分隔。能访问某个 trusted 地址的人可以使用整个 dashboard，包括会写入 Agent 所执行命令的 MCP、Hooks 与 Plugins 页面，因此只列出你自己控制的地址，并在代理处限制谁能访问它们。

### Nginx

```nginx
location /skillshare/ {
    proxy_pass http://127.0.0.1:19420;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_read_timeout 600s;
}
```

### Caddy

```
handle /skillshare/* {
    reverse_proxy 127.0.0.1:19420
}

redir /skillshare /skillshare/
```

如两个示例所示，请保留浏览器的 `Host` 头，包括端口。dashboard 会把 `Host` 与 trusted origin 比对，并且请求的 `Origin` 与 `Host` 不一致时，dashboard 会拒绝变更，这样其他网站就无法通过你的浏览器进行变更。Caddy 默认保留 `Host`，不要用 `header_up Host` 改写它。

在慢速网络上从大型仓库安装或更新，或同步大量资源，都可能需要几分钟。Nginx 默认在 60 秒后中断请求，所以示例把 `proxy_read_timeout` 调高到 600 秒。Caddy 默认会等到完成。

:::tip
不使用 `--base-path` 时，dashboard 的行为与以前完全一致——直接访问 `localhost:19420` 不需要任何配置。
:::

## Docker 使用方式

要在 Docker 内使用 web UI（首次下载 UI 需要网络访问）：

```bash
make playground

# 在容器内：
skillshare ui --host 0.0.0.0 --no-open
```

然后在宿主机上打开 `http://localhost:19420`（19420 端口已自动映射）。

## Project Mode

web dashboard 完整支持 project 级 skills：

```bash
cd my-project
skillshare ui -p
```

或者，如果 `.skillshare/config.yaml` 存在（自动检测），直接运行 `skillshare ui` 即可。

dashboard 会读写 `.skillshare/config.yaml`，同步到 project 本地的 targets，并在安装后协调 remote skill 条目——就像 CLI 一样。

## 运行时 UI 下载

`skillshare ui` 会在首次启动时自动从匹配的 GitHub Release 下载预构建的 UI 资源。这些资源会缓存在 `~/.cache/skillshare/ui/<version>/`（遵循 `XDG_CACHE_HOME`），因此后续启动是即时且离线的。

- **首次运行** 需要网络连接来下载 UI 资源（约 2 MB）
- **后续运行** 使用缓存的资源——无需网络
- **升级时**，`skillshare upgrade` 会预先下载新 UI，并保留新版与升级前版本的缓存；其他缓存版本会被清理
- **手动清除缓存**，运行 `skillshare ui --clear-cache`

## Homebrew 说明

所有安装方式（Homebrew、Nix、PyPI、安装脚本、手动二进制文件）都使用运行时 UI 下载。当你运行 `skillshare ui` 时，它会在首次启动时自动从 GitHub 下载 UI 资源。之后会使用缓存的资源离线运行。

清除已下载的 UI 缓存：

```bash
skillshare ui --clear-cache
```

## 架构

web UI 是一个单页 React 应用，在运行时从匹配的 GitHub Release 下载，并从磁盘缓存中提供服务（`~/.cache/skillshare/ui/<version>/`）。

```
skillshare ui
  ├── Go HTTP server (net/http)
  │   ├── /api/*    → REST API handlers
  │   └── /*        → Cached React SPA (runtime download)
  └── Browser opens http://127.0.0.1:19420
```

## 另请参阅

- [status](/docs/reference/commands/status) —— CLI 状态检查
- [sync](/docs/reference/commands/sync) —— CLI 同步命令
- [Project Setup](/docs/how-to/sharing/project-setup) —— Project mode 设置指南
- [Docker Sandbox](/docs/how-to/advanced/docker-sandbox) —— 在 Docker 中运行 UI
