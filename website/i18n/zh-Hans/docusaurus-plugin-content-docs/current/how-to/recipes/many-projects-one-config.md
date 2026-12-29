---
sidebar_position: 8
---

# Recipe: Many Projects, One Config

> 通过 global 配置，一次 sync 就把 Skill 和 MCP server 发送到多个项目文件夹。


## Scenario

全局 Target 例如 `~/.claude/skills` 会被每个项目读取，因此所有项目看到的都是同一套 Skill。如果这正是你想要的效果，就不需要这份 recipe。

这份 recipe 适用于项目需要拿到**不同**内容的情况：

- 你安装了很多 Skill，而某个前端项目只需要 `frontend-*`。会话中 Skill 越少，花在描述上的上下文就越少，选错的概率也越低。
- 某个项目不能加载在其他地方都没问题的 MCP server，比如客户的仓库。
- 某个项目需要保留 Skill 的真实副本以便提交，但不想提交任何 Skillshare 配置。
- 你使用的某个工具只读取项目内部的某个文件夹。

global 配置中的 `projects` 能用一次同步为各个文件夹提供独立设置。

| | Global targets | Registered projects | Project mode |
|---|---|---|---|
| **谁会拿到 Skill** | 每个项目，相同的一套 | 你列出的文件夹，各自一套 | 仅这一个项目 |
| **配置保存在哪里** | global 配置 | global 配置，或仅本机 | 项目的仓库 |
| **队友能不能拿到** | 否 | 否 | 是，通过 clone 获得 |
| **会给项目添加哪些文件** | 无 | 只有被 sync 的 Skill 和 Agent | `.skillshare/` 加上被 sync 的文件 |
| **Sync** | 在任意位置运行一次 `sync` | 在任意位置运行一次 `sync` | 在每个项目内部运行 `sync` |

当配置需要随仓库一起流转时，选择 project mode。当项目只属于你自己、面对无法添加 `.skillshare/` 的客户仓库或开源仓库，或者你想用一次 `sync` 更新所有项目时，选择 `projects`。

## Solution

### Skill 与 Agent：`projects`

以下命令会把项目保存到 global `config.yaml` 的 `projects` 下，因此使用该文件的每台机器都会获得它。对于只存在于本机的文件夹，请加上 `--machine-local`；若想把它设为默认，请设置 [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage)。用 `skillshare project localize` 或 `skillshare project share` 移动已保存的项目。可用 `project list --json` 查看 `origin` 与 `originPath`。参见[项目的保存位置](/docs/reference/commands/project#local-registrations)。

```bash
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents --dry-run
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents
```

```bash
skillshare sync --dry-run   # 预览
skillshare sync
```

- `targets` 指定该项目使用的工具。Skillshare 会写入每个工具的 project 路径，这里是 `.claude/skills` 和 `.agents/skills`，因此不需要输入路径。
- `skills` 和 `agents` 用来开启对应部分的 sync。留空时会同步全部内容；用 `include` 和 `exclude` 缩小范围。参见 [Filtering skills](/docs/how-to/daily-tasks/filtering-skills)。
- `copy` 会写入真实文件，因此项目可以将它们提交。如果 symlink 就够用，保留默认的 `merge` 即可。

```bash
skillshare project list --json
skillshare project edit project01 --skills-include= --skills-include 'core-*'
skillshare project sync project01 --dry-run --json
skillshare project sync project01
```

使用 [`skillshare project`](/docs/reference/commands/project) 添加、编辑、同步或移除项目，也可以使用仪表盘的 **Projects** 页面。完整字段参见 [`projects`](/docs/reference/targets/configuration#projects)。

### MCP server：`mcp.projects`

MCP server 会被写入每个 Agent 自己的配置文件，因此它们按项目文件夹列出，而不是按路径列出：

```yaml
# ~/.config/skillshare/config.yaml
mcp:
  servers:
    context7:
      command: npx
      args: ["-y", "@upstash/context7-mcp@4.4.1"]
      targets: [opencode]
  projects:
    ~/work/project01:
      servers:
        context7:            # 其他地方都会加载，在这里关闭
          disabled: true
          targets: [opencode]
```

```bash
skillshare sync mcp --dry-run   # 预览每个文件
skillshare sync mcp
```

要只定义一次 server，并仅在选定的项目中加载，请把它标记为 `global: false`，并在 `use` 下列出：

```yaml
mcp:
  targets: [claude]
  servers:
    internal-docs:
      global: false          # loads in no project unless a root uses it
      url: https://docs.example.com/mcp
  projects:
    ~/work/project01:
      use: [internal-docs]
    ~/work/project02:
      use: [internal-docs]
```

只需编辑一次 `internal-docs`，下次执行 `skillshare sync mcp` 时两个项目都会更新。在仪表盘中，可在项目的 **MCP** 标签页的 **Opt-in MCPs** 下打开它。

字段和限制参见 [`mcp`：管理多个项目](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config)。

## Verification

- `skillshare sync` 会报告该项目的 Target，例如 `project01@claude  1 copied`
- `~/work/project01/.claude/skills/` 中只包含 `include` 匹配到的 Skill
- `skillshare sync mcp --dry-run` 为每个项目文件列出一行
- 再次运行 `skillshare sync mcp` 会将每个条目报告为 `unchanged`

## Variations

- **未被工具路径覆盖的文件夹**：Target 只是一个名称加一个路径，所以对于没有任何工具的 project 路径覆盖到的文件夹，`skillshare target add project01 ~/work/project01/some/folder` 仍然有效。当这样的 Target 恰好指向某个工具的 project 路径时，仪表盘的 **Projects** 页面会提示将它转换。
- **同时提交副本和清单**：在 `copy` 模式下，请将每个目标的 `.skillshare-manifest.json` 和副本一起提交，让新克隆的仓库也能更新和清理受管理的副本。仅签出时间不同不会改变 Git 已跟踪的清单。缺少清单时，sync 会将已有文件夹视为本地内容。仅当副本也只在本地使用时，才忽略清单。 若只想在你自己的机器上让 sync 放入的所有内容不出现在 `git status` 中，请开启 [`git_exclude`](/docs/reference/commands/project#git-exclude)。
- **路径重叠警告**：如果某个项目文件夹与另一个 Target 已在使用的文件夹相同，`sync` 会打印路径重叠警告。运行 `skillshare doctor` 查看哪些 Target 共用了该路径。
- **多个项目使用同一个 server**：如上所述使用 `global: false` 和 `use`，而不是每个项目一份副本。参见[与选定的项目共享 server](/docs/reference/commands/mcp#share-a-server-with-chosen-projects)。已有的副本不会被转换；请手动迁移。
- **某个项目需要不同设置**：在该根目录的 `overrides` 下写上共享 server（例如 Pi 的 `exposure: direct`），而不是放一份副本。连接设置仍然共享。参见[只在一个项目中修改共享 server](/docs/reference/commands/mcp#override-a-shared-server)。在每个项目中都加载的 server 只能 override Pi 的 exposure；参见[只在一个项目中修改 global server 的 Pi exposure](/docs/reference/commands/mcp#override-a-global-server)。
- **共享的项目**：clone 该项目的队友不会得到你的 global 配置。当设置必须随仓库一起传递时，请使用 [project mode](/docs/how-to/recipes/skill-per-project-workflow)。

## Related

- [`target` command reference](/docs/reference/commands/target)
- [`mcp` command reference](/docs/reference/commands/mcp)
- [Sharing MCP servers](/docs/how-to/daily-tasks/sharing-mcp)
