---
sidebar_position: 1
---

# push

提交 source 并推送到 git remote。

如果你只想要一个不推送的本地检查点，请改用 [`commit`](./commit.md)。

```bash
skillshare push                  # 自动生成消息
skillshare push -m "Add pdf"     # 自定义消息
skillshare push --pull           # 合并 remote 的更改并推送，然后 sync
skillshare push --dry-run        # 预览
```

## 何时使用

- 通过 git 与你的其他机器共享 skill 更改
- 将你的 skills 备份到远程仓库
- 编辑 skills 后，一条命令完成提交并推送

如果你想先保存一个本地检查点而暂不共享，请使用 [`skillshare commit`](./commit.md)。

## 会发生什么

```mermaid
flowchart TD
    CMD["skillshare push"]
    CHECK["1. Check repository status"]
    STAGE["2. Stage eligible changes"]
    COMMIT["3. Commit"]
    PUSH["4. Push to remote"]
    CMD --> CHECK --> STAGE --> COMMIT --> PUSH
```

未跟踪的 `.skillignore.local` 和 `.agentignore.local` 只保留在本机。Git 已跟踪的文件仍会提交更改。即使是预演，也请先解决合并冲突。

Skillshare 会跳过 Python 缓存（`__pycache__/` 和 `*.pyc`），不会显示忽略警告。下次提交会停止跟踪符合这些规则的普通文件，并保留本地副本。其他机器拉取时可能会删除这些副本。

如果 Git 忽略了技能文件夹内未跟踪的文件，警告会列出最多五个路径，预演时也会显示。这些文件只保留在本机。如果其他机器需要这些文件，请检查技能的 `.gitignore` 和 Git 全局忽略规则。

## 选项

| 标志 | 描述 |
|------|-------------|
| `-m, --message <msg>` | Commit 消息（默认："Update skills"） |
| `--pull` | 推送前先合并 remote 的更改，然后 sync targets（参见 [同时 Push 与 Pull](#push-and-pull-together)） |
| `--dry-run, -n` | 预览而不做任何更改 |

## Git Root 作用域

`push` 作用于 `git_root` 配置字段所选定的目录（默认：`skills` source）。作用域表参见 [commit — Git Root Scope](./commit.md#git-root-scope)。如果 `git_root` 被更改了，但 git 仓库仍然位于另一个作用域的目录中，`push` 会打印一条 "Git root mismatch" 错误，并说明解决方式：把 `git_root` 改回仓库所在的作用域，或在可行时，在配置的作用域建立全新仓库。参见 [Changing the scope after init](/docs/reference/targets/configuration#git-root)。

如果你把某个 Source（skills、agents、extras，或 `sources.mcp` 指向的 `mcp.yaml`）移到了这个 Git 仓库之外，而提交会从仓库中删除它的文件，`push` 会在暂存任何内容之前中止。`--dry-run` 同样适用。如果没有文件会被删除，`push` 会继续执行，并警告它不会备份该 Source（`mcp.yaml` 除外）。参见[如何继续](/docs/troubleshooting/common-errors#source-moved-out-of-git)。

`git_root` 设为 `extras` 或 `root` 时，如果记忆笔记或指令文件看起来含有凭据，`push` 也会停止，加上 `--dry-run` 也一样。它会列出文件，但不显示那个值。请去掉那个值并撤销它。`push` 也会检查还没推送到远端的 commit，所以已经 commit 的值也要从那些 commit 里去掉，例如使用 `git rebase -i`。只在后来的 commit 删除文件没有用。你自己运行的 Git 命令不会经过这道检查。参见[敏感信息](./extras.md#sensitive-information)。

在 `git_root: root` 下，如果任何尚未推送的 commit 添加或修改了 `config.yaml` 或 `config.yaml/` 下的文件，即使后续 commit 已将其删除，`push` 仍会拒绝推送。此检查也适用于 `--pull` 和 `--dry-run`，并在 staging 或 pull 之前执行；dry-run 不会修改任何内容。错误会列出相关 commit hash。只有 `push` 推送目标 remote（upstream 所在的 remote，首次推送前为 `origin`）的任何 ref 都不包含的 commit 才视为尚未推送，因此该 remote 已有的 history 不会被拒绝。无论 `push.default` 或 `remote.pushDefault` 如何设置，`push` 都只会把当前分支推送到该 remote。

重试前，请从列出的 commit 中移除文件：执行错误信息中显示的 `git rebase -i <commit>`（从最旧的相关 commit 之前开始），将相关 commit 标记为编辑，并在每次编辑时执行 `git rm -r --cached -- config.yaml`、`git commit --amend` 和 `git rebase --continue`。Skillshare 不会自动改写 history。仅停止跟踪已发布的 `config.yaml` 的 commit 仍可推送；在尚未推送的添加 commit 后新增删除 commit，不会清除 history 中的旧内容。

## 前提条件

你的 source 目录必须是一个带有 remote 的 git 仓库：

```bash
# 在 init 期间设置（推荐）：
skillshare init --remote git@github.com:you/my-skills.git

# 或为现有设置添加 remote：
skillshare init --remote git@github.com:you/my-skills.git
```

Init 会自动创建初始 commit，因此设置完成后 `push` 可立即使用。

## 首次 Push 的 Upstream 映射

在首次 push 时（尚未有 upstream tracking），`skillshare push` 会自动配置 upstream：

- 如果 remote 已经有默认分支（例如 `main` 或 `trunk`），本地更改会被推送到该 remote 默认分支。
- 如果 remote 为空，则会推送到你当前的本地分支。

这样可以避免意外创建错误的 remote 分支（例如本地是 `master` 而 remote 使用 `main`）。

## 示例

```bash
# 使用自动生成消息快速推送
skillshare push

# 自定义 commit 消息
skillshare push -m "Add commit-commands skill"

# 预览将要推送的内容
skillshare push --dry-run
```

## 冲突处理

Git 报告 `fetch first` 或 `non-fast-forward` 时，请先拉取远程的新提交。如果看到 `[remote rejected]`，请查看错误消息上方的服务器说明。拉取无法解除分支保护或文件大小限制。

如果 remote 有更新的 commit：

```bash
$ skillshare push
✗ Push failed
  Remote may have newer changes

Next
  skillshare pull  get them first
  skillshare push  then push again
```

解决方法：
```bash
skillshare pull    # 把 remote 的更改与你的合并
skillshare push    # 推送你的更改
```

`pull` 会把 remote 的 commit 与你尚未推送的 commit 合并，所以第二次 `push` 就能成功。如果两边改了同一个文件，请参阅 [两台机器都有新 commit 时](/docs/reference/commands/pull#when-both-machines-committed)。

## 同时 Push 与 Pull {#push-and-pull-together}

`skillshare push --pull` 用一条命令完成整个往返：

1. Commit 你的本地更改（如果有）
2. 合并 remote 的新 commit，方式与 [`pull`](/docs/reference/commands/pull) 相同
3. 推送结果
4. 像 `pull` 一样，按 git root 作用域包含的内容 sync targets

如果合并遇到冲突，合并会被撤销，不会推送任何内容，也不会 sync targets。你的更改仍以 commit 形式保留在本地；请按 [`pull`](/docs/reference/commands/pull) 的说明手动合并 remote，然后再次运行 `skillshare push --pull`。只要手动开始的合并还有未解决的冲突，`push` 和 `commit`（包括 dry run）都会停止并列出相关文件。如果推送成功但 sync targets 失败，remote 已经更新，请运行输出中给出的 `skillshare sync ... --global` 命令重试（按 `git_root` 对应的资源，每项一行）。

在 `git_root: root` 下，如果合并带入了 remote 跟踪的 `config.yaml`，`push --pull` 会保留本机的副本，并在同一次推送中把 `config.yaml` 从 remote 移除。

`--pull` 从不 rebase，也从不 force-push。

## 工作流

共享 skills 的典型工作流：

```bash
# 1. 对 skills 进行更改
# 2. 推送到 remote
skillshare push -m "Update my-skill"

# 在另一台机器上：
skillshare pull    # 获取更改并同步
```

## 另请参阅

- [commit](/docs/reference/commands/commit) — 仅提交，不推送
- [pull](/docs/reference/commands/pull) — 从 remote 拉取
- [sync](/docs/reference/commands/sync) — 同步到本地 targets
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) — 完整设置
