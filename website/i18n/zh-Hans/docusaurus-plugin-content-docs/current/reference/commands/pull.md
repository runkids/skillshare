---
sidebar_position: 2
---

# pull

从 git remote 拉取，安装本机缺少的 tracked repo，然后同步到所有 targets。

```bash
skillshare pull              # 拉取、安装缺失的 tracked repo 并同步
skillshare pull --dry-run    # 预览
skillshare pull --force      # 首次拉取时用 remote 替换本地
skillshare pull --no-install # 拉取并同步，不安装缺失的 tracked repo
```

## 何时使用

- 从推送了更改的另一台机器同步 skills
- 在别人推送更新后获取最新的 skills
- 在新机器上执行 `init --remote` 后开始工作

## 会发生什么

```mermaid
flowchart TD
    CMD["skillshare pull"]
    CHECK["1. Check repository status"]
    PULL["2. Pull from remote"]
    INSTALL["3. Install missing<br/>tracked repos"]
    SYNC["4. Sync to all targets"]
    CMD --> CHECK --> PULL --> INSTALL --> SYNC
```

## 安装缺失的 Tracked Repo {#installing-tracked-repos}

普通 skills 已提交到 skills 仓库，所以拉取本身就会带来它们。[tracked repo](/docs/understand/tracked-repositories) 是被 skills 仓库忽略的嵌套 Git checkout，拉取只带来它在 `.metadata.json` 中的记录。合并后，`pull` 会以不带参数的 [`skillshare install`](/docs/reference/commands/install) 相同的方式，克隆本机缺少 checkout 的每个 tracked repo，然后再同步。在新机器上，只需 `pull` 就能拿到另一台机器安装的 tracked repo。

结果会在拉取的 commit 之后以一行 `Install` 显示：

```bash
✓ Install   Installed 1 tracked repo (3 skills)
```

- 没有缺失的 tracked repo 时，不会打印 `Install` 行。
- 文件夹缺失的普通 skill 保持原样：`pull` 不会重新安装你删除的 skill。
- [审计阈值](/docs/reference/commands/audit)与不带参数的 `install` 一样适用。被审计阻止的 tracked repo 会以 `blocked by security audit` 失败，不会被安装：`pull` 无法绕过审计，它的 `--force` 是强制拉取。`Next` 区块会打印仍要安装它的命令 `skillshare install <source> --track --kind skill --name <name> [--into <group>] [--branch <branch>] --force -g`，提示为 `install <name> despite the audit, then push`。
- 部分 tracked repo 失败时（例如源无法访问），会逐个列出，其余照常安装，targets 照常同步，`pull` 以 0 退出。按 `Next` 区块的提示再次运行 `skillshare pull` 即可重试；它只安装缺失的 tracked repo，不会删除任何内容。缺失的 tracked repo 全部失败时，`pull` 以非 0 退出。
- 永远无法安装的 tracked repo（例如其源已被删除）每次 pull 都会重试并报告。`--no-install` 跳过这一步。
- `--dry-run` 列出本机 `.metadata.json` 中已有的缺失 tracked repo（`would install 2 missing tracked repos: _a, _b`），不写入任何内容。拉取才会带来的 tracked repo 在运行前不会列出。
- 安装后 skills 仓库的 `git status` 保持干净，所以下一次 `pull` 照常运行。如果 tracked repo 在记录之后于 upstream 有了变化，恢复的副本会与记录不同，[`skillshare audit`](/docs/reference/commands/audit) 会把它报告为已更改，直到你运行 `skillshare update <repo> -g` 并推送。`pull` 会在提示中列出这类 repo：`_team changed upstream since it was recorded; audit reports the difference until skillshare update _team -g records it and you push`。
- `pull` 从不迁移旧版 `registry.yaml`。只要 skills 仓库仍有 `registry.yaml` 而没有 `.metadata.json`，`pull` 和 `push --pull`（及其 `--dry-run`）就不安装任何内容，并输出 `registry.yaml is legacy: run skillshare install -g to migrate it and restore tracked repos, then push`。`skillshare install -g` 会把它迁移到 `.metadata.json` 并安装缺失的 tracked repo，之后用 `skillshare push` 分享这次迁移。
- 这一步在 `git_root` 为 `skills` 或 `root` 时运行。在 `agents` 或 `extras` 下，`pull` 不读取 skills 存储，也不会安装 tracked agent 仓库和 extras。

[`skillshare log`](/docs/reference/commands/log) 会在 `pull` 或 `push` 条目上显示已安装和失败的名称（`installed=_team, failed=_broken`）；部分失败时该条目标记为 `partial`。

## 选项

| 标志 | 描述 |
|------|-------------|
| `--dry-run, -n` | 预览而不做任何更改；只列出本机已记录的缺失 tracked repo |
| `--force, -f` | 首次拉取冲突时，用 remote 替换本地 skills |
| `--no-install` | 不安装本机缺少的 tracked repo，也可用来跳过无法安装的 repo（参见 [安装缺失的 Tracked Repo](#installing-tracked-repos)） |

## Git Root 作用域

`pull` 作用于 `git_root` 配置字段所选定的目录（默认：`skills` source）。作用域表参见 [commit — Git Root Scope](./commit.md#git-root-scope)。如果 `git_root` 被更改了，但 git 仓库仍然位于另一个作用域的目录中，`pull` 会打印一条 "Git root mismatch" 错误，并给出精确的 `git init` / `mv` 命令来修复。参见 [Changing the scope after init](/docs/reference/targets/configuration#git-root)。

拉取完成后（对于 `skills` 和 `root`，还会先安装缺失的 tracked repo），`pull` 会根据该作用域所包含的内容进行同步：`skills` 运行 `sync`，`agents` 运行 `sync agents`，`extras` 运行 `sync extras`，`root` 三者都运行。

Plugins、MCP server 和 hooks 是 `config.yaml` 中的设置，任何作用域都不会跟踪它，因此 `pull` 既不会带来也不会应用它们。请参阅 [Cross-Machine Sync — Plugins, MCP and Hooks](/docs/how-to/sharing/cross-machine-sync#plugins-mcp-hooks)。

## 前提条件

你的 source 目录必须是一个带有 remote 的 git 仓库：

```bash
# 检查是否就绪：
skillshare status
# 显示：Git: initialized with remote
```

## 本地更改警告

如果你有未提交的更改，`pull` 会失败：

```bash
$ skillshare pull
✗ Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash -u
```

解决方案：
```bash
# 方案 1：先在本地提交，暂不推送
skillshare commit -m "Local changes"
skillshare pull

# 方案 2：先推送你的更改
skillshare push
skillshare pull

# 方案 3：暂存（stash）你的更改
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

## 两台机器都有新 commit 时 {#when-both-machines-committed}

如果本机有 remote 没有的 commit，而 remote 也有本机没有的 commit，`pull` 会把两边的历史合并成一个 merge commit，然后执行 sync。之后再 push，把合并结果分享出去。

两台机器在安装或更新 skill 时都会改写 `.metadata.json`，所以它经常发生冲突。`pull` 会自动解决这类冲突：每个 skill 的条目分别合并；如果两台机器都改了同一个条目，以 `installed_at` 较新的一方为准。

其他文件发生冲突时，`pull` 会停止、撤销合并，并列出冲突的文件：

```bash
$ skillshare pull
✗ git pull failed
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

仓库会保持在 pull 之前的状态。要自己解决冲突：

```bash
cd ~/.config/skillshare/skills
git pull --no-rebase             # 重新合并并保留冲突
# 编辑冲突文件，然后
git add . && git commit --no-edit
skillshare push
skillshare sync
```

## 首次拉取且已有 Skills

在首次拉取时（尚未有 upstream），如果本地 repository 已经有内容（任何目录，或 `.gitignore` 以外任何已跟踪或未被忽略的文件），
`pull` 会尝试进行**合并（merge）**以整合双方内容。如果合并成功，本地和 remote 的内容都会被保留。只有除此之外没有任何内容的 repository 才会直接 reset 到 remote branch。

在 `git_root: root` 下，`config.yaml` 属于机器特定的配置文件。若 remote repository 跟踪了 `config.yaml`，首次 `pull` 会拒绝执行以避免本地配置被覆盖。请先在跟踪该文件的机器上通过 `skillshare push` 解除跟踪，然后再拉取。之后的 pull 则会保留本机的 `config.yaml` 并发出警告；运行 `skillshare push` 即可把它从 remote 移除。

如果出现**合并冲突**，`pull` 会以非零退出码失败：

```bash
$ skillshare pull
✗ Pull failed
  Resolve manually: cd ~/.config/skillshare/skills && git merge --allow-unrelated-histories <remote branch>
  Or force-pull: skillshare pull --force  (replaces local with remote)
```

解决选项：

```bash
# 手动解决冲突，然后推送
cd ~/.config/skillshare/skills
git add . && git commit
skillshare push

# 或放弃本地内容，采用 remote
skillshare pull --force
```

## 示例

```bash
# 标准拉取（最常见）
skillshare pull

# 预览将要发生的事情
skillshare pull --dry-run

# 首次拉取冲突时，用 remote 替换本地
skillshare pull --force
```

## 工作流

在第二台机器上的典型工作流：

```bash
# 一天开始时：获取最新 skills
skillshare pull

# ... 使用 AI 工具工作 ...

# 一天结束时：分享任何新的 skills
skillshare collect claude    # 如果你创建了新的 skills
skillshare push -m "Add new skill"
```

## 另请参阅

- [commit](/docs/reference/commands/commit) — 仅提交，不推送
- [push](/docs/reference/commands/push) — 推送到 remote
- [sync](/docs/reference/commands/sync) — 不拉取的手动同步
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) — 完整设置
