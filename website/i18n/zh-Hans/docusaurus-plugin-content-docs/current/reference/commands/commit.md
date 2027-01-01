---
sidebar_position: 1
---

# commit

为 source skills 创建本地 git commit，但不推送。

```bash
skillshare commit                         # 使用默认消息提交
skillshare commit -m "Update skill"       # 自定义消息
skillshare commit --dry-run               # 预览
```

## 何时使用

- 在试验性地修改 skill 之前保存一个本地检查点
- 在没有配置 remote 的机器或 source 仓库上提交更改
- 将本地历史与跨机器共享的更改分开保存

如果你想要提交**并且**推送到 git remote，请使用 [`push`](./push.md)。

## 会发生什么

```mermaid
flowchart TD
    CMD["skillshare commit"]
    CHECK["1. Check repository status"]
    STAGE["2. Stage eligible changes"]
    COMMIT["3. Commit"]
    CMD --> CHECK --> STAGE --> COMMIT
```

未跟踪的 `.skillignore.local` 和 `.agentignore.local` 只保留在本机。Git 已跟踪的文件仍会提交更改。即使是预演，也请先解决合并冲突。

Skillshare 会跳过 Python 缓存（`__pycache__/` 和 `*.pyc`），不会显示忽略警告。下次提交会停止跟踪符合这些规则的普通文件，并保留本地副本。其他机器拉取时可能会删除这些副本。

如果 Git 忽略了技能文件夹内未跟踪的文件，警告会列出最多五个路径，预演时也会显示。这些文件只保留在本机。如果其他机器需要这些文件，请检查技能的 `.gitignore` 和 Git 全局忽略规则。

`commit` 会暂存配置的 Git 仓库中符合条件的更改（写入中断留下的残留文件夹除外）并创建一个 git commit。它不需要 remote，也绝不会执行 `git push`。合并仍有未解决的冲突时，`commit` 会停止并列出相关文件；请先用 `git add` 和 `git commit` 完成合并。

## 选项

| 标志 | 描述 |
|------|-------------|
| `-m, --message <msg>` | Commit 消息（默认："Update skills"） |
| `--dry-run, -n` | 预览而不做任何更改 |

## Git Root 作用域 {#git-root-scope}

`commit` 作用于 `git_root` 配置字段所选定的目录（默认：`skills` source）。使用 `skillshare init --git-root <scope>` 来更改被纳入版本控制的目录。有效的作用域如下：

| 作用域 | 目录 |
|-------|-----------|
| `skills`（默认） | Skills source（`~/.config/skillshare/skills/`） |
| `agents` | Agents source（`~/.config/skillshare/agents/`） |
| `extras` | Extras source（`~/.config/skillshare/extras/`） |
| `root` | 配置根目录（`~/.config/skillshare/`）——在同一个仓库中对 skills + agents + extras 一并进行版本控制 |

如果 `git_root` 被更改了，但 git 仓库仍然位于另一个作用域的目录中，`commit` 会打印一条 "Git root mismatch" 错误，并说明解决方式：把 `git_root` 改回仓库所在的作用域，或在可行时，在配置的作用域建立全新仓库。参见 [Changing the scope after init](/docs/reference/targets/configuration#git-root)。

如果你把某个 Source（skills、agents、extras，或 `sources.mcp` 指向的 `mcp.yaml`）移到了这个 Git 仓库之外，而提交会从仓库中删除它的文件，`commit` 会在暂存任何内容之前中止。`--dry-run` 同样适用。参见[如何继续](/docs/troubleshooting/common-errors#source-moved-out-of-git)。

`git_root` 设为 `extras` 或 `root` 时，如果记忆笔记或指令文件看起来含有凭据，`commit` 也会停止，加上 `--dry-run` 也一样。它会列出文件，但不显示那个值。请去掉那个值并撤销它。你自己运行的 Git 命令不会经过这道检查。参见[敏感信息](./extras.md#sensitive-information)。

## 前提条件

你的 skills source 目录必须是一个 git 仓库：

```bash
skillshare init
```

如果 source 不是 git 仓库，`commit` 会打印一条设置提示并退出，不会更改任何文件。

## 示例

```bash
# 使用默认消息提交
skillshare commit

# 使用自定义消息提交
skillshare commit -m "Update review skill"

# 预览已暂存的文件和消息，但不提交
skillshare commit --dry-run
```

## 另请参阅

- [push](./push.md) — 提交并推送到 git remote
- [pull](./pull.md) — 从 remote 拉取并同步到 targets
- [status](./status.md) — 检查 git 与同步状态
