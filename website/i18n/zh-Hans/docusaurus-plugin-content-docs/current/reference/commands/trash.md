---
sidebar_position: 4
---

# trash

管理已卸载的 skills 和 agents 的 trash 目录。

```bash
skillshare trash list                    # 交互式 TUI（TTY 下）
skillshare trash list --no-tui           # 纯文本输出
skillshare trash restore my-skill        # 从 trash 中恢复
skillshare trash restore my-skill -p     # 以 project 模式恢复
skillshare trash restore -p -- -local    # 结束选项解析，允许名称以 - 开头
skillshare trash delete my-skill         # 从 trash 中永久删除
skillshare trash empty                   # 清空 trash
skillshare trash agents list             # 列出已放入 trash 的 agents
skillshare trash agents restore tutor    # 从 trash 中恢复某个 agent
skillshare trash --all list              # 列出 trash 中的 skills + agents
```

## 何时使用

- 恢复最近卸载的 skill 或 agent（7 天内）
- 永久删除 trash 中的项目以释放空间
- 在 trash 自动过期前检查其中的内容

## 交互式 TUI

在 TTY 上，`trash list` 会打开交互式的回收站列表，最新的在前面。可以选择一个或多个条目来恢复或永久删除，也可以清空整个回收站；每个操作都会先确认。打开条目会显示它的文件，恢复前可以先确认内容。按键列在界面底部。使用 `--all` 时，skills 和 agents 会列在一起。否则列表只显示一种：默认是 skills，加上 `agents` 关键字则是 agents。

如果部分条目失败（例如要恢复的 skill 名称已存在于 source），其余条目仍会继续处理，结果会列出失败的条目。

使用 `--no-tui` 可跳过 TUI，改为打印纯文本：

```bash
skillshare trash list --no-tui           # 纯文本输出
skillshare trash list --no-tui | less    # 手动通过 pager 分页
```

## 类型过滤

默认情况下，trash 作用于**skills**。使用 `agents` 位置关键字可作用于 agents，使用 `--all` 可同时包含两者：

```bash
skillshare trash list                    # 仅 skills（默认）
skillshare trash agents list             # 仅 agents
skillshare trash --all list              # skills 和 agents 都包含
skillshare trash agents restore tutor    # 恢复某个已放入 trash 的 agent
skillshare trash agents empty            # 仅清空 agent trash
skillshare trash --all empty             # 两者都清空
```

只有 `list` 和 `ls` 允许把类型放在子命令后面，例如 `skillshare trash list agents`。类型只能指定一次。

使用 `--all` 时，`restore` 和 `delete` 会同时在 skills 和 agents 中查找名称。如果 trash 中的 skill 和 agent 同名，命令不会做任何更改，并以退出码 1 结束；这时请用 `trash skills` 或 `trash agents` 代替 `--all` 来指定其中一个，例如 `skillshare trash agents restore tutor`。`restore`、`delete` 和 `empty` 也不接受 `--all` 与 `skills` 或 `agents` 同时使用。

## 子命令

### list（别名：`ls`）

显示 trash 中当前的所有项目。在终端中会启动交互式 TUI，使用 `--no-tui` 或在非 TTY 环境下则打印纯文本：

```bash
skillshare trash list
skillshare trash agents list
skillshare trash --all list --no-tui
```

纯文本输出：

```
Trash
  my-skill      1.2 KB · 2d ago
  old-helper    800 B · 5d ago

2 items, 2.0 KB
  Each item is removed for good 7 days after it was trashed
```

### restore

CLI 恢复或删除同名条目中最新的版本。仪表板只操作选中的版本。如果该版本已不存在，请刷新列表。

将最近一次放入 trash 的版本恢复回 source 目录：

```bash
skillshare trash restore my-skill
skillshare trash agents restore tutor
```

```
✓ Restore   my-skill → ~/.config/skillshare/skills · trashed 2d ago

Next
  skillshare sync  link it into your targets again
```

对于 agents，恢复提示会改为建议运行 `skillshare sync agents`。

从已解包的插件取消勾选某个技能后，如果从回收站还原该技能，它会成为独立技能。下次更新插件时会保留它。

`plugin-copies/` 之下的条目是 [`plugin prune`](./plugin.md#prune-copies) 移过来的 plugin 旧副本。它们与 skills 列在一起，`restore` 会把副本放回 Skillshare 的 state 文件夹，而不是 source，因此不需要 sync。

`replaced-by-init/<tool>/` 之下的文件夹是例外：它们是 [`init`](./init.md) 把工具中的文件夹替换为链接时移入的，而 source 中已有相同的 skill，所以 `restore` 拒绝恢复。需要时请从 trash 文件夹手动复制回去。

放在 source 中名为 `agents` 的文件夹里的 skill 会进入 agent 的 trash。`restore` 同样会拒绝它，请从 trash 文件夹手动复制回来。

恢复时也会还原安装时记录的信息：从 GitHub 或其他远程来源安装的 skill、tracked repo 和 agent 会保留来源，`update` 和 `check` 照常可用。旧版本移入 trash 的项目会以 local 恢复。来自 [CLI 安装命令](./install.md#cli-skills)的 skill，下次 `update` 时可能需要重新同意该命令。

被移到 trash 的 [source link](../targets/configuration.md#follow_source_links) 会显示为 `link → <target>`，恢复时仍会以链接（或 junction）的形式重建，绝不会变成其目标的副本。从被跟随的链接背后移到 trash 的 skill（`_dev-skills/foo`）在 `follow_source_links` 开启时会被恢复到真实的 checkout 中；如果该设置关闭，或 checkout 之下存在指向别处的嵌套链接，恢复会失败并保留 trash 条目。

如果 source 中已存在同名项目，恢复会失败。请先卸载已存在的项目，或使用不同的名称。

### delete（别名：`rm`）

从 trash 中永久删除单个项目：

```bash
skillshare trash delete my-skill
skillshare trash agents delete tutor
```

```
✓ Permanently deleted my-skill
```

### empty

从 trash 中永久删除所有项目（需确认提示）：

```bash
skillshare trash empty
skillshare trash agents empty
```

```
! This will permanently delete 3 items from trash
? Continue? [y/N] y
✓ Emptied trash: 3 items permanently deleted · 0.1s
```

## Backup 与 Trash 的区别

这两种安全机制保护的对象不同：

| | backup | trash |
|---|---|---|
| **保护对象** | target 目录（同步快照） | source skills 和 agents（卸载） |
| **位置** | `~/.local/share/skillshare/backups/` | `~/.local/share/skillshare/trash/`（skills）、`.../trash/agents/`（agents） |
| **触发方式** | `sync`、`target remove` | `uninstall` |
| **恢复方式** | `skillshare restore <target>` | `skillshare trash restore <name>` |
| **自动清理** | 每次 `sync` 之后（10 个快照、30 天、500 MB） | 7 天 |

## 选项

| 标志 | 说明 |
|------|------------|
| `--` | 结束选项；允许 `restore` 或 `delete` 的名称以 `-` 开头 |
| `agents` | 位置关键字 —— 作用于 agents 而非 skills |
| `--all` | 同时包含 skills 和 agents |
| `--force, -f` | `empty`：跳过确认 |
| `--no-tui` | 禁用交互式 TUI，使用纯文本输出 |
| `--project, -p` | 使用 project 级别的 trash（`.skillshare/trash/`） |
| `--global, -g` | 使用 global trash |
| `--help, -h` | 显示帮助 |

## 自动清理

已过期的 trash 项目（超过 7 天）会在你运行 `uninstall` 或 `sync` 时自动清理。无需 cron 或定时任务。

## 另请参阅

- [uninstall](/docs/reference/commands/uninstall) — 移除 skills（移入 trash）
- [backup](/docs/reference/commands/backup) — 备份 target 目录
- [restore](/docs/reference/commands/restore) — 从 backup 恢复 targets
