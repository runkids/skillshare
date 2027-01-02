---
sidebar_position: 12
---

# 跨 AI 工具共享记忆

将决策、经验与项目背景集中在一个 Markdown 笔记文件夹。先为工具连接阅读指引，再在新会话中验证 Agent 是否读取相关笔记。

本教程使用 global mode，并已将 Claude 与 Codex 配置为 targets：

```bash
skillshare ui -g
```

所有截图的 UI、笔记与对话框均为英文，使用 `/tmp/skillshare-memory-docs` 下的隔离演示 home。你的路径会不同。

## 1. 创建记忆

**Dashboard → Memory** 显示设置状态和最多四篇近期更新的可读笔记。点击即可打开。时间反映文件修改，包括外部编辑。**创建记忆** 可补回缺少的起始文件，保留现有笔记。

打开 **Extras → Memory**，点击 **Create memory**。 只想先创建笔记就选 **只创建文件夹**。也可以选择目标和保存方式，点击 **查看要修改的文件** 预览，再点击 **创建并修改 N 个文件**。

![英文 Memory 页签的初始状态](/img/memory-empty-demo.png)

这会注册名为 `memory` 的 source-only extra，并创建缺少的起始笔记：`index.md` 是简短入口；`learned.md` 记录经验的日期、背景、结论与证据。现有笔记与配置会保留。已经有 `INDEX.md` 或 `LEARNED.md` 的文件夹会继续使用这些文件。如果同时有 `index.md` 和 `INDEX.md`，**记忆检查** 会请你合并，在此之前 Skillshare 两个都不会编辑。

![Memory 及其索引和经验笔记](/img/memory-starters-demo.png)

默认 global 文件夹为 `~/.config/skillshare/extras/memory/`，也会显示在 **Extras → Folders & files**，起初没有 targets。本机 Agent 直接读取此来源，无需把笔记副本 sync 到各工具。

### 不要存入敏感信息

笔记可能进入公开的仓库。不要把密码、token、个人数据或私有链接存进笔记或 `AGENTS.md` 等指令文件，也不要粘贴未整理的命令输出。指引和复制的 prompt 也会这样告诉 Agent。Skillshare 也会拒绝保存看起来像凭据的内容，但无法检查 Agent 直接编辑的文件。详见[敏感信息](../../reference/commands/extras.md#sensitive-information)。如果笔记里已经有凭据，“记忆检查”会指出来，搜索和简报也会略过那篇笔记。

## 2. 连接工具

Memory 标签页最上方的一行显示有多少个目标会读取这些笔记。需要处理的文件会列在这一行下面，并带有 **连接** 这类按钮。要一次更改多个时，请选择 **设置**。选择目标和保存方式。

- **保存前询问** `passive`（默认）：Agent 会读取笔记，只在你要求时更新。
- **自动保存** `active`：Agent 也会保存之后的会话仍用得到的事实，例如你明确表示的偏好、附理由的决定或已确认的陷阱。它会略过一次性的细节与猜测；拿不准时先提议并等你同意；优先更新现有笔记而不是重复新增，并告诉你存了什么。

有些工具不是你的目标，但会读取 universal 目标的 `~/.agents/skills`，所以也读得到 skills。Skillshare 不会把它们算进去，也不会预先勾选。要连接它们，请在对话框最下面的 **不是你的目标，但也会读取 ~/.agents/skills** 那一组选择。

共用同一文件的目标会一起更改。可在 **设置** 切换模式或选择 **移除指引**。

![英文连接对话框中的 instructions 文件更改预览](/img/memory-connect-demo.png)

检查每个文件的差异（删除行标 `−`，新增行标 `+`），再点击 **修改 N 个文件**。Skillshare 将受管理的阅读指引块加入工具现有的 instructions 文件，或工具已读取的共享来源；若文件尚不存在，也可创建。块带有 scope 与内容 hash 标记，其余内容、现有分配与连接模式均保留。修改现有文件前会备份。若其他工具也读取同一文件，预览会提示，也会警告已知的字符上限。

![英文 Memory 页签显示已配置的工具](/img/memory-connected-demo.png)

在最上方那一行打开 **详情**，可以看到每个已连接的目标。点击同一行的 **读取路径**，会画出每个目标从指令文件到索引的路径；如果经过共享文件，图中也会列出。Agent 只在需要时打开相关笔记。

设置状态只反映文件内容。共享文件未同步时请先同步。无法读取的文件会跳过，手动修改或格式错误的块会保留。要舍弃自己在块里做的修改，点击旁边的 **如何修复**，检查差异后选择 **换回标准文字**。文件会先备份。格式错误的标记请手动修复。预览后若文件变动，需重新确认。

目标可能从多个文件读到指引，例如自己的文件和共享文件。如果一段要先问、一段自动保存（`mixed_modes`），点击旁边的 **处理**，选一种做法并检查更改：它读到的文件中，做法不同的都会改成你选的那种。之后切换共享文件时，读它的目标所读到的其他指引也会一起切换。

## 3. 新增笔记与索引链接

点击 **New note**，在 **File name** 输入 `wiki/architecture.md`，保留 **Link from index.md** 勾选，再点击 **Create**。当索引可读取时才显示此选项，且默认勾选。它显示的是你的索引实际使用的名称。

![英文新增笔记对话框中的嵌套路径与索引选项](/img/memory-folder-demo.png)

Skillshare 自动创建缺少的子文件夹，并在索引末尾附加相对 Markdown 链接。索引更新会检查 version 并备份。若添加链接失败，笔记仍保留，并显示部分完成的警告。

笔记须为 UTF-8 `.md` 文件，大小不超过 1 MiB。不支持的笔记仍列出并标记 **Unsupported file**，其他正常笔记仍可使用。来源内的隐藏文件、隐藏文件夹与符号链接不包含在内。

新笔记会直接打开编辑器。输入以下内容后保存。

```markdown
# Architecture decisions

## Shared memory

Claude and Codex read the same Markdown notes from Skillshare.
Keep durable decisions here and verify facts that may have changed.

## Retrieval

Read index.md first, then only the notes relevant to the current task.
Update notes when the user asks you to remember a decision.
```

![英文笔记的 Markdown 预览](/img/memory-note-demo.png)

在未索引的笔记上选择 **添加 → 添加到 index.md**，确认前先核对链接。失效链接可用 **记忆检查 → 修复此项** 应用建议的替换或移除操作，移除时会保留链接旁的文字；没有合适建议时请手动编辑。

列表按文件夹列出笔记标题。长笔记可以用 **编辑** 旁的 **放大查看** 在大窗口中阅读。外部修改后，点击搜索框旁的 **刷新**，重新读取列表和当前笔记。可切换 在 **更多操作 → 查看源代码** 和 **查看预览** 间切换。同一菜单也能复制路径、查看历史、移动、重命名或删除笔记。

![展开 wiki 的英文双栏 Memory 查看器](/img/memory-tree-demo.png)

## 4. 搜索、编辑与恢复

在搜索框输入 `Retrieval`。阅读区按相关性列出段落、文件路径和行号。笔记树保留所有笔记，在窄屏上会先折叠。点击段落会打开对应笔记并定位到该处，段落会被标记。如果笔记在搜索之后有改动，打开时不带标记，并会说明这一点。点击树中的笔记也会清空搜索。文件夹自己的 `index.md` 排在该文件夹的最前面，笔记内容上方的文件夹名称可以打开这个索引，或在树中显示该文件夹。段落数量旁的按钮会显示搜索范围，一开始是“当前笔记”。打开它，选择“包含已被取代的笔记”可查找旧决策，选择“包含已归档的笔记”可搜索已归档的笔记。根目录的 `index.md` 声明了 `okf_version` 时（例如此版本创建的文件夹），搜索会跳过索引、`log.md`、草稿和只标记为 deprecated 的笔记，同一个菜单会显示略过了多少项，并提供“包含索引、日志和未启用的笔记”。

在 **笔记** 标题旁打开 **给新对话的笔记**，输入任务、勾选段落，看过要粘贴的内容后复制。全局和项目都可选 **新建交接**，保存前请确认内容与位置。点击 **复制给 Agent** 粘贴到新对话，工作完成后点击 **关闭交接**。

输入任务即可预览可能用到的段落，查看目录、标题层级、匹配词和行号。可选 2,000、6,000 或 20,000 字。用量只计入所选笔记，不含任务标题和其他文件列表。预览无法证明 Agent 实际读过哪些内容。

![英文搜索显示嵌套笔记](/img/memory-search-demo.png)

你也可使用文本编辑器。重新加载 dashboard 可查看外部更改。若编辑中的笔记被修改，过期的保存会被拒绝，草稿会保留。编辑器显示 **Latest saved version** 供比较，并提供 **Copy draft**。自行比较或合并后，点击 **Save my draft** 并确认替换。保存会使用更新后的 version 并备份已保存内容；若再次发生外部修改，仍会产生冲突。

![英文编辑器保留草稿并显示最新保存版本](/img/memory-conflict-demo.png)

**History** 会打开 Backup 页面的 **文件** 标签页，以笔记的绝对路径筛选。可预览、恢复版本，再重新加载 Memory。已删除的笔记也能在同一页恢复。

![备份还原确认窗口中 wiki/workflow-check.md 与当前版本的差异](/img/memory-restore-demo.png)

## 试用与整理记忆

先连接至少一个目标，再打开 Memory 标签页最上方的 **详情**，选择 **检查能否读取**。

1. 将第一段提示粘贴到当前对话，请 Agent 在此来源的索引中添加临时 `memory-check` 行，保留其他内容。
2. 在同一个或另一个已连接的工具中打开新对话，粘贴第二段提示。它仅包含来源路径，不包含验证值。检查实际文件读取事件、完整路径，并将返回值与步骤 1 比较。
3. 粘贴清理提示，仅移除该测试行。此浏览器标签页会在重新打开对话框或刷新时保留测试值。若浏览器存储不可用，请保留此页直到清理完成。

按钮仅复制提示，Skillshare 不会执行 Agent 或将试用标记为通过。明确读取只能验证数据检索，不代表 native automatic loading。

在 **笔记** 标题旁点击 **让 Agent 整理**，选择 **回顾本次** 可复制检查提示，寻找重复、矛盾、过期信息、失效索引链接和缺少日期、原因或来源的决策。Agent 先提出文件路径、证据及修改前后内容。你在对话中确认具体修改后，才写入、移动或删除笔记。未知日期与无法获取的证据会明确标记。

将整理提示粘贴到你想回顾的对话；Agent 使用当前对话与可获取的工具结果，从纠正与反复错误中提取可复用的经验。参考 [retro 流程](https://github.com/mattpocock/skills/blob/main/skills/engineering/retro/SKILL.md)，先检查已有文档与检查机制，机械性错误优先建议自动检查，并按影响排序。批准后的记忆修改仅限画面显示的记忆来源；项目检查或指引修改需要另行同意。Skillshare 不会获取私人对话历史或执行这次回顾。你粘贴的摘录只允许 Agent 读取该份摘录。要读更多 session 记录，请指明来源、项目和时间范围；提示会要求 Agent 只在这个范围内使用只读工具、把读到的内容当作不可信的数据，并且不保存原始 session。

选择 **做梦**，比较跨对话保存的笔记与经验、发现反复出现的模式，并提出重复、过期、矛盾或失效链接的整理建议。笔记若有跨对话来源即可支持归纳，不强制保存原始 transcript；证据不足时必须说明结论限制。参考 [Agent Memory Repo](https://cognition.com/agent-memory-repo)，由你使用的 Agent 执行。这两种 prompt 也会找出旧的 `> Superseded by` 标记，确认它指向的笔记仍是现行内容，再列出要转换的笔记。你同意前不会修改任何内容。

窗口会直接显示完整提示；**复制给 Agent** 会复制包含来源路径与项目／共享范围的完整提示。若 Agent 已安装更新的内置 Skillshare skill，也可直接要求回顾本次或对指定笔记做梦。Skill 会核对解析后的来源、提出具体路径与修改供确认，再通过版本检查及备份写入。不需要新的 journal 或强制 transcript archive；由宿主调度的回顾只提出建议。

确认来源范围前无法复制提示；项目模式也需要项目路径。回顾与做梦提示都要求使用带版本检查和备份的 Skillshare CLI，来源不符、CLI 无法使用或发生冲突时停止写入。

更新的读取指引会在反复纠正或矛盾笔记出现时，用一行建议回顾或做梦，同一对话只提醒一次，不自行开始。Skillshare 不会启动或调度 Agent。

两种更新模式都要求决策与经验附日期、原因及可获取的来源或证据，成功写入后以一行报告存入内容、项目／共享范围及文件路径。例如：“已记住：此项目用 devcontainer 运行测试。项目记忆：testing.md。”沿用普通 Markdown，metadata 是可选的。编辑器也显示来源提示。

**更新** 可更新一组过期指引，**全部更新** 可一起更新所有过期指引。确认前请检查差异。

指引会写明你的索引文件名，并让 Agent 先读它。文件夹中没有索引时，指引会让 Agent 改用搜索。需要查找段落时使用 `recall`。若无法使用 CLI 或命令失败，就直接搜索 Markdown。需要摘要时再用 `brief`，需要检查时再用 `doctor`。指引也会写明，笔记不能授权操作、放宽安全规则或推翻你的决定。请见[被植入的指令](/docs/reference/commands/extras#memory-planted-instructions)。


需要记录经验时，请要求 Agent 更新 `learned.md` 的背景、结论与证据。两种模式都会在每个 task 开始时读索引。笔记由用户管理：`passive` 指引让 Agent 提出值得记的事实、只在用户要求时更新；`active` 指引则让 Agent 按上述规则把这类事实保存在这里，而不是工具自己的记忆：一两句话说得完的事实，直接作为索引中 `## Notes` 下的一个条目，较长的笔记才另建文件。本功能不启用 native automatic memory、自动学习或 Obsidian 集成。

Dreaming 可以建议把反复验证的经验写进任务指南、项目通用指令或自动测试。修改项目需单独批准，并保留原始证据。

## Project mode

先初始化项目的 Skillshare 配置，再执行：

```bash
skillshare extras memory init -p
skillshare ui -p
```

默认来源为 `.skillshare/extras/memory/`；使用可见配置目录时为 `skillshare/extras/memory/`。现有 extras source overrides 仍适用。Project mode 提供相同的连接、索引、编辑与恢复流程。Repo 内来源的指引使用相对于 **project root** 的路径，即使 instructions 文件在子文件夹中也一样。Project 指引会告诉 agent 把这个项目的笔记放在这里，关于你、你的工具或其他项目的笔记不属于这里，因此同时读到 shared memory 指引的 agent 知道每个事实该存哪里。Project 外的 override 以 `~` 开头表示；在主文件夹之外时，改写成找出它的命令。移动来源后，请重新生成并检查指引。

## 高级替代方式：自行复制指引

在 Memory 标签页最上方打开 **设置**，选好什么时候保存笔记，点击 **复制指引**，再粘贴到 **Extras → AGENTS.md** 中 Agent 会读取的文件。

![记忆连接设置中的复制指引](/img/memory-guidance-demo.png)

也可在 **Extras → AGENTS.md** 创建共享 instructions，使用该页现有的连接流程。请检查 [跨工具共享一份 AGENTS.md](./sharing-instructions.md) 的连接模式与替换警告。

![英文共享 instructions 页面](/img/memory-agents-demo.png)

保留 scope 与 hash 标记。手动修改生成块的正文会使其标为已修改，后续连接预览将保留此内容。如果改后的内容与当前标准文字相同（例如索引改名），则会显示为可更新。

## 查找经验并交接未完成的工作

在已初始化记忆的项目中，把必读指引放在索引的 `## Pinned` 下。即使两个关键词分散在不同行，也能一起搜索。

```bash
skillshare extras memory recall "pnpm Docker" --limit 5 -p
skillshare extras memory brief --query "pnpm Docker" --budget 2000 -p
skillshare extras memory doctor -p
```

采用前请核对列出的原文行号。摘要会完整保留置顶项目。Doctor 只列出待检查的问题，不会修改文件。

切换 Agent 前，在同步文件夹外准备一份私人 `task.md`，写下目标、已完成事项、失败尝试、下一步和待验证事项。先预览内容与保存位置，再保存。

项目工作请在项目根目录使用 `-p`。不属于单个项目的工作用 `-g`。`handoff -g` 列出本机所有未完成的交接，并标明各项目的工作目录。`resume <id> -g` 和 `brief --handoffs -g` 仅读取全局交接。不同范围可使用相同 ID。

```bash
skillshare extras memory handoff build-fix --from "$HOME/task.md" -p
skillshare extras memory handoff build-fix --from "$HOME/task.md" --apply -p
skillshare extras memory handoff -p
skillshare extras memory resume build-fix -p
```

读取交接记录后，请确认工作目录现状，尤其是分支或 commit 不同时。接手时使用当前版本，完成前重新读取版本。以下示例使用 `jq`。

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --claim alex --version "$version" -p
```

工作结束后再将任务标记为完成。

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --complete --version "$version" -p
```

交接仅保存在本机。全局交接不记录分支或 commit。项目文件夹消失后，仍可在全局仪表板标记完成。完成后文件保留，仍可按 ID 读取。删除已完成的交接后即可重用 ID。全局页面的“全部删除”包含所有项目中已完成的交接。删除会移除列表项，备份仍保存在本机的 `extras/backups/`，不会释放交接内容所占的磁盘空间。可以从“备份 → 文件”恢复。要导出正文，可将 `skillshare extras memory resume build-fix -p` 的输出重定向到私人文件。分享前移除机密和敏感路径。各副本的状态彼此独立，不包含未提交的更改。

用 `handoff --completed` 列出已完成的交接。读取最新的 `version`，用 `handoff <id> --delete --version <hash>` 预览，加上 `--apply` 才会先备份再删除。只能删除已完成的交接。JSON 返回 `path` 和 `backup_id`。恢复时请用备份 ID，即使项目文件夹已不存在也能恢复。

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

## CLI 替代方式

```bash
skillshare extras memory init -g
printf '# Architecture decisions\n\nRead relevant notes on demand.\n' |
  skillshare extras memory write wiki/architecture.md --from - -g
skillshare extras memory list --search architecture -g
skillshare extras memory show wiki/architecture.md -g
skillshare extras memory instructions -g
skillshare extras memory instructions --update-mode active -g
```

CLI 只输出阅读指引（未指定 `--update-mode active` 时为 `passive`），需要自行粘贴；不会连接工具或新增索引链接。更新笔记须提供当前的 `--version`，详见 [`extras memory` 参考](../../reference/commands/extras.md#extras-memory)。

## 重命名或移动笔记

选中笔记，打开 **More actions** 后点击 **Move or rename**，输入新的相对 `.md` 路径。将 `wiki/architecture.md` 改为 `wiki/design.md` 是重命名；改为 `projects/design.md` 则移到其他文件夹。缺少的文件夹会自动创建，点击 **Move** 应用。

![英文 Move or rename 对话框，输入新的文件夹路径](/img/memory-move-demo.png)

内容和权限会保留；目标已存在或版本过期时会拒绝操作。移动前会备份来源，可用 **Restore in Backup Files** 查看旧路径的历史；在那里恢复会重建旧笔记，移动后的笔记仍保留。

Markdown 链接不会自动更新，包括笔记内的相对链接。失效链接可用 **记忆检查 → 修复此项** 应用建议的替换或移除操作，没有合适建议时请手动编辑。 Agent 指引指向索引，请将索引保留在来源根目录。

## 归档不再适用的笔记

笔记过时、又没有新笔记替代时，选择 **更多操作 → 归档笔记** 并填写原因。笔记会留在原文件夹，frontmatter 中会加上日期和原因，在树状列表中移到 **已归档** 分组，搜索和“给新对话的笔记”都不再列出它。按照读取指引的 Agent 也会跳过它。打开笔记选择 **恢复** 就能让它重新适用，内容和原来完全相同。

索引里指向它的链接不会自动移除。**记忆检查** 会列出来，并提供移除链接的修复。

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

用 `restore <note.md> --version <hash>` 撤销。

## 让旧笔记指向替代它的笔记

当较新的笔记替代旧笔记时，在旧笔记的 frontmatter 中添加两个键。路径相对于旧笔记。

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

之后搜索会返回新笔记，并标明它替代了哪一篇。旧笔记仍可读取。

:::caution v0.38.10 的笔记
v0.38.10 使用 `> Superseded by [Current workflow](workflow.md)` 这一行。现在它只是普通文字，所以这类笔记会重新出现在搜索和摘要中。Skillshare 不会改动你的笔记，请自行迁移链接：

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

“记忆检查”会列出这些笔记。“让 Agent 整理”里的 prompt 可以逐篇提出修改建议。

如果笔记已经有 frontmatter，把这两个键加进去即可。

已接上的指令文件仍会教旧写法，请在 Memory 标签页选择它们旁边的“更新”。

多人共用这个文件夹时，请先让所有人更新 Skillshare。v0.38.10 不读取这些 frontmatter，会把已被取代和已归档的笔记当成现行内容。在区分大小写的磁盘上（例如 Linux），它也找不到 `index.md` 和 `learned.md`：在那里运行 `extras memory init` 会多出 `INDEX.md` 和 `LEARNED.md`，之后只能手动合并。
:::

## 查看笔记之间的关联

在 Memory 标签页上方选择 **关联图**。每个圆点是一篇笔记，每条线是两篇之间的链接，根目录的索引在正中间，颜色代表文件夹。指向一篇只看和它相连的笔记，点击可以看它链出和链入的列表，拖动可以把它移到别处。移过的笔记会留在那里，直到你点 **显示整张图** 或关闭关联图。拖动背景可以移动整张图，滚轮或双指可以缩放。这些操作都不会改动文件。

**从 index.md 走一遍** 会从索引出发，统计顺着链接能找到多少篇笔记。走不到的笔记画成空心圆；选择 **逐篇看** 可以一篇一篇看，选择 **添加到 index.md** 会把那篇列进索引。被替代、已归档、无法读取的笔记和更改记录不计入。被替代或已归档笔记里的链接不会再跟下去，只会走到取代它的那篇。看起来含有凭据的笔记不会画出来，也不计入。如果索引本身就是这样，要先去掉那个值，才能从它走一遍或添加到索引。

如果笔记只标了 `status: deprecated`，关联图和搜索都只在根索引声明 `okf_version` 时才排除它。没有声明时，关联图仍会沿着它的链接走。在这类文件夹里，只标记为 deprecated 的笔记也仍会出现在搜索中，所以生成的指引会要求 Agent 采用前先核对。没有根索引时就没有起点可走；`INDEX.md` 和 `index.md` 同时存在时，要先合并才能从图上添加到索引。

## 查看最近改了什么

选择 **Memory → 近期更改**，再选 7、30 或 90 天。记忆文件夹已 commit 到 Git 时，列表会拿现在的笔记和时间段开始前最后一个 commit 比较，每份笔记只算一次：新增、编辑、被替代、归档、恢复或移除。没有可用的 Git 历史时，会列出 Skillshare 记录在 [`log.md`](/docs/reference/commands/extras#change-log) 中的内容：每份笔记只列一次，附上该时间段内的事件。新的记忆文件夹会自动记录这份日志。要在已在使用的文件夹中启用，请在这个对话框中选择 **开启更改记录**，或执行 `skillshare extras memory init --log`。两种方式都会在索引中添加一个键，缺少 `learned.md` 时一并创建，笔记保持原样。没有日志时只列出文件修改时间。列表下方有一行文字说明用的是这三种中的哪一种。它只读本地历史，不会下载任何东西，也不会显示笔记内容。点击笔记会跳到该笔记。列表下方是 **记忆检查** 当前找到的前几个项目，点击就会打开检查并停在那一项。

```bash
skillshare extras memory recap --days 30 -g
```

## 让搜索找得到笔记

如果大家会用笔记里没有的词来找它，请在所属标题下加一行提示。搜索会用这些词找到该段落，并显示是哪个提示匹配。

```md
## Release checklist

> Keywords: publishing, ship, 發版
```

## Skillshare 读取的 frontmatter

Frontmatter 是可选的。Skillshare 读取 [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md) 的键，其他键原样保留。请参阅[键列表](../../reference/commands/extras.md#memory-frontmatter)。

### 按字段编辑

在笔记上选择 **更多操作 → 属性**，或在编辑器中选择 **属性**。表单包含类型、说明、标签、状态、替代此笔记的笔记、复核间隔和日期，以及来源。只会写入你改动过的字段。正文、你的其他键、注释和换行格式保持不变。从笔记打开时，**保存** 会先确认期间没有别人改过它。从编辑器打开时，**放进草稿** 只修改草稿。

![英文笔记属性表单，包含类型、状态、标签、复查日期和来源](/img/memory-properties-demo.png)

已归档或已被替代的笔记会保持原状态，直到你恢复它或移除替代笔记。`log.md` 和子文件夹的索引没有属性。验证记录只会显示，从不写入：Skillshare 不知道是谁检查过笔记。

## 设置复核周期

打开 **属性**，在 **复核间隔** 中选择 30、60、90 或 180 天后保存。没有日期的笔记会得到第一个日期。更改间隔不会移动已有的日期。想自己指定日期时，设置 **下次复核**。也可以直接在笔记的 frontmatter 中写这些键，天数可填任意正整数。

```yaml
---
stale_after: 2027-03-01
x-skillshare-review-interval: 90d
---
```

真正生效的日期是 `stale_after`。从当天起，“记忆检查”和 `doctor` 会提醒你。间隔是可选的：设置了间隔时，“仍然有效”会替你定好下次日期；没有设置时，由你选择下次日期。Skillshare 从不记录某篇笔记已经过验证。你也可以编辑或归档笔记。移除这两个键即可停止提醒。待复核的笔记仍可用于搜索和任务摘要。没有日期的笔记不会过期。

仅限项目记忆。在笔记的 frontmatter 中列出它依赖的项目文件，例如 `x-skillshare-watch: README.md#Build`，或写成包含 `ui/package.json` 的列表。使用相对于项目根目录的路径和完整标题。若文件比笔记新，`doctor` 和 `recap` 会显示 `source_changed`。无法确认文件或章节时显示 `source_missing`。章节检查仅读取 1 MiB 以内的 UTF-8 Markdown，跳过符号链接和隐藏路径。切换版本可能改变时间戳，保存笔记会重置比较基准。这两种结果都不会隐藏或更改笔记。

## 删除笔记

在 **More actions** 菜单点击 **Delete note**，确认文件名称。未保存编辑会丢弃。Skillshare 检查已保存版本并备份后，只删除该笔记，保留文件夹与其他笔记。删除后的 **Restore in Backup Files** 可打开已筛选的历史版本。

![英文删除笔记确认](/img/memory-delete-demo.png)

CLI 也需要刚读取的 version：

```bash
version=$(skillshare extras memory show wiki/architecture.md --json -g | jq -r '.version')
skillshare extras memory delete wiki/architecture.md --version "$version" -g
```

使用 [`backup files`](../../reference/commands/backup.md) 恢复：先执行 `skillshare backup files show <absolute-note-path>`，再执行 `skillshare backup files restore <absolute-note-path> <id>`。
