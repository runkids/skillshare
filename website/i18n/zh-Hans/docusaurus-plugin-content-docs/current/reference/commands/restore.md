---
sidebar_position: 3
---

# restore

从备份恢复某个 target。

```bash
skillshare restore                                            # 交互式 TUI（浏览 + 恢复）
skillshare restore claude --force                             # 最新备份
skillshare restore claude --from 2026-01-19_10-00-00 --force  # 指定备份
skillshare restore claude --dry-run                           # 预览
```

如果 target 文件夹里已经有文件，不加 `--force` 时 `restore` 会停止。`--force` 会替换整个文件夹，因此备份之后新增的文件会被删除。请先用 `--dry-run` 运行，查看会使用哪个备份。`symlink` 模式的 target 不需要 `--force`。

## 何时使用

- 一次同步出了问题，需要将某个 target 恢复到之前的状态
- 你不小心从某个 target 中移除了 skills
- 交互式浏览备份版本，并与当前状态进行对比

## 交互式 TUI

在 TTY 上，不带参数运行 `skillshare restore` 会先询问要从备份还是从回收站恢复。选择备份时，先选 target 再浏览它的备份版本：每个版本会显示日期、大小，以及与当前 target 相比会新增或移除哪些项目，也可以在这里删除旧版本。选择回收站则会打开 trash TUI。按键列在界面底部。

使用 `--no-tui` 跳过 TUI，改为显示纯文本的备份列表。

## 会发生什么

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

如果替换失败，程序会尝试放回原文件。若仍然失败，错误信息会指出原文件的位置。

## 选项

| 标志 | 描述 |
|------|-------------|
| `--all` | 同时恢复 skills 和 agents |
| `--project, -p` | 使用 project mode（`.skillshare/backups/`）；**仅限 agents** |
| `--global, -g` | 使用 global mode（skills 的默认值） |
| `--from, -f <timestamp>` | 从指定备份恢复 |
| `--force` | 替换 target 文件夹中的内容。文件夹不为空时必须加上 |
| `--yes, -y` | 不询问，直接恢复从其他文件夹创建的备份（见[其他文件夹的备份](#other-folder)） |
| `--dry-run, -n` | 预览而不做任何更改；无需 `--force` |
| `--no-tui` | 跳过交互式 TUI，改为显示备份列表 |

`restore` 也接受一个位置 kind 参数：`skillshare restore agents claude` 会恢复 `claude` target 的 agent 备份。

## 查找备份

列出可用的备份：

```bash
skillshare backup --list
```

```
Backups  ~/.local/share/skillshare/backups
  2026-01-20_15-30-00  claude, cursor · 4.2 MB
  2026-01-19_10-00-00  claude · 2.1 MB
  2026-01-18_09-00-00  claude, cursor · 4.0 MB

3 backups, 10.3 MB

Next
  skillshare restore <target> --from <timestamp>  roll a target back
```

## 示例

```bash
# 从最新备份恢复
skillshare restore claude --force

# 从指定备份恢复
skillshare restore claude --from 2026-01-19_10-00-00 --force

# 预览恢复
skillshare restore claude --dry-run
```

## 恢复之后

`restore` 会用快照内容替换 target 目录。备份不包含指向已同步 skills 的链接（参见 [What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up)），所以之后请运行 `sync` 把它们找回来：

```bash
skillshare restore claude --force  # 从备份恢复本地内容
skillshare sync                    # 为被同步的 skills 重新创建 symlink
```

恢复出的本地文件是普通文件，你自己创建的链接则会恢复为链接。如果该 target 一直只持有本地 skills，那么仅恢复就已足够。

## 其他文件夹的备份 {#other-folder}

每个备份都会记录它是从哪个文件夹创建的。如果 target 现在指向另一个文件夹，例如路径改了，或同一名称被用于另一个项目，`restore` 会显示两个文件夹，并在替换之前询问。`--force` 不会回答这个问题，`--yes` 才会；没有终端的脚本需要加上它。

```bash
skillshare restore claude --dry-run # 显示两个文件夹，不询问
skillshare restore claude --force --yes     # 恢复到新文件夹
```

连同 `.skillshare/` 文件夹一起移动或重命名的项目，视为同一个文件夹。在 skillshare 开始记录之前创建的备份，恢复时不会询问。

## 使用场景

### 意外删除

如果你不小心删除了某个只存在于 target 文件夹中的 skill：

```bash
skillshare restore claude --from 2026-01-19_10-00-00 --force
```

在 `merge` 模式下，同步的 skill 只是一个链接，所以备份中没有它：请用 Git 恢复；如果执行过 `skillshare uninstall`，则从 [trash](/docs/reference/commands/trash) 恢复。在 `copy` 模式下，备份保存了一份副本，`restore` 会把它放回 target，而不是 source。

### 撤销更改

如果一次同步出了问题：

```bash
skillshare restore claude --force  # 回到同步前的状态
```

### 测试

恢复以测试旧版本的 skill。请先备份当前状态：`--force` 会删除旧备份之后新增的文件，只运行 `sync` 无法找回它们。如果 `backup` 没有可保存的内容，就跳过第二次恢复。

```bash
skillshare backup claude  # 记下它显示的时间戳
skillshare restore claude --from 2026-01-15_10-00-00 --force
# 测试旧的 skills……
skillshare restore claude --from <new-timestamp> --force
skillshare sync  # 返回当前状态
```

### Agent 恢复

Agent 恢复与 skill 恢复类似，但作用于由 `backup agents`（以及在 `sync agents` 之前运行的自动备份）创建的并行 `<target>-agents` 备份条目：

```bash
skillshare restore agents claude --force               # claude 的最新 agent 备份
skillshare restore agents claude --from 2026-01-19_10-00-00 --force
skillshare restore agents claude -p --force            # Project agents
skillshare restore --all claude -p --force             # 仅 project agents
skillshare restore --all claude --force                # 一次性恢复 skills + agents
```

使用 `--all -g` 时，如果 skills 或 agents 其中一方没有备份，会显示该方没有可恢复的内容，另一方仍会照常恢复。例如，只包含已同步 skills 链接的 target 没有 skills 备份。只有两者都没有备份时，命令才会失败。

`claude` 的 agents 和名为 `claude-agents` 的 target 的 skills 会以相同名称存储。每个备份都会记录它保存的是哪一种，`restore` 不会把其中一种当作另一种使用。在 skillshare 开始记录之前创建的备份，只要两个 target 都已配置就会被拒绝，错误信息会给出可以复制文件的文件夹。

在 project mode 下，restore——与 backup 一样——只对 agents 起作用。请使用 `agents` 或 `--all`。两者都省略时会报错：

```
restore is not supported in project mode (except for agents)
```

通过 `skillshare backup --list` 列出备份时，agent 备份会以带 `-agents` 后缀的独立条目显示（例如 `claude-agents`）。名称如此的 target，其 skills 会显示为 `claude-agents (skills)`。

## 另请参阅

- [backup](/docs/reference/commands/backup) — 创建和管理备份
- [sync](/docs/reference/commands/sync) — 恢复后重新同步
- [Agents](/docs/understand/agents) — Agent 资源模型
