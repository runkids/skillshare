---
sidebar_position: 1
---

# init

首次设置。检测已安装的 AI CLI，导入它们已有的 skills，并完成同步。

```bash
skillshare init              # 交互式设置
skillshare init --dry-run    # 预览而不做任何更改
```

## 何时使用

- 在一台机器上首次设置 skillshare
- 迁移到新电脑（配合 `--remote` 连接到现有仓库）
- 为某个 project 添加 skillshare（配合 `--project`）
- 发现新安装的 AI CLI（配合 `--discover`）

## 会发生什么

`init` 先提问，最后才写入。确认摘要之前不会创建任何东西；在任意一题按 <kbd>Esc</kbd> 都会取消，不写入任何东西。

```mermaid
flowchart TD
    TITLE["skillshare init"]
    START{"How do you want to start?"}
    NEW["New setup: tools → import → git → remote (optional)"]
    CONNECT["Connect my existing repo: URL → keep local skills → tools"]
    SUMMARY["Summary: Yes / Change settings / Cancel"]
    APPLY["Write config, copy skills, install built-in skill, commit"]
    SYNC["Sync now?"]
    TITLE --> START
    START --> NEW --> SUMMARY
    START --> CONNECT --> SUMMARY
    SUMMARY --> APPLY --> SYNC
```

每一题都有默认值，一路按 <kbd>Enter</kbd> 就能得到可用的设置：

| 问题 | 默认值 |
|------|--------|
| Targets | 检测到的所有 AI CLI |
| Import | 这些工具里已有的所有 skills |
| Git | 开启。只对 skills 做版本控制；绑定 remote 时对 skills、agents、extras 做版本控制。Plugins、MCP servers 和 hooks 留在各台机器的 `config.yaml` |
| 内置 skill | 安装 |
| Sync | 是 |

摘要中的 **Change settings** 可以修改 source 路径、sync mode，以及 git 要对哪些内容做版本控制。

**Connect my existing repo** 用于第二台机器。它会先检查 repo（不写入任何东西）并判断结构：用 `--git-root root` 推送的 repo 会成为整个 skillshare 文件夹；skills 放在 `skills/` 文件夹的 repo 会以该文件夹作为 source。这台机器和 repo 都有的同名 skill 使用 repo 版本；已在 source 文件夹中的 skill 会先复制到 [trash](./trash.md)。只存在于这台机器的 skills 会询问是否保留，并在下次 `skillshare push` 时加入 repo。repo 不包含 `config.yaml`，所以摘要会说明另一台机器的 targets、路径和 `include` / `exclude` 过滤器不会被 pull。参见 [Targets and filters on the new machine](/docs/how-to/sharing/cross-machine-sync#second-machine-filters)。

第一次 sync 时，如果工具会接收某个 skill，且工具中的该 skill 文件夹与 source 逐字节相同，就会替换为链接。文件夹会先移到 trash，在 trash 清理将其删除之前（7 天），`skillshare trash list` 会把它列在 `replaced-by-init/<tool>/` 之下。从子文件夹导入的 skill 会以扁平化后的名称链接，例如 `mlops__axolotl`。留在 `mlops/axolotl` 的相同原始文件夹也会以同样方式移到 trash。`trash restore` 会恢复到 source，而 source 中已有相同的 skill，所以它拒绝恢复这些条目；需要时请从 trash 文件夹手动复制回去。内容不同或任意层级含有 `.git` 的文件夹，以及其他工具以同名放置的链接，会保留并列出；运行 `skillshare sync --force` 可以替换它们。工具里已有与 agent 同名的文件时，也会同样保留并列出；运行 `skillshare sync agents --force` 可以替换它。

### 没有终端时

stdin 或 stdout 不是终端时（CI、脚本、AI agent），`init` 不会提问，直接使用上面的默认值。每个决定打印一行，并附上可以改变它的 flag：

```text
✓ Source   ~/.config/skillshare/skills (--source, --subdir)
✓ Targets  claude, cursor, universal (--targets, --no-targets)
✓ Import   all 2 (--copy-from, --no-copy)
✓ Git      skills only (--no-git, --git-root)
✓ Remote   none (--remote <url>)
✓ Skill    install skillshare (--skill, --no-skill)
✓ Sync     merge (--mode)
```

使用 `--remote` 时，已有 skills 的 repo 会被 pull 下来，同名 skill 使用 repo 版本，并列出名称。已在 source 文件夹中的 skill 会在被 repo 版本替换之前复制到 trash，其他被替换的文件（例如 agent）会保存到[文件历史](./backup.md#file-history)。计划中也会说明 `config.yaml` 不会被 pull。这里在首次 sync 之前不会有任何询问，所以请传入 `--no-targets`，先设置好 targets 及其过滤器。没有终端时的输出不含颜色或控制码。

首次设置 `root` 时，即使默认分支只有 agents、extras 或 README，也会拉取。两边的 `.gitignore` 规则都会保留，本地规则放在最后。`config.yaml` 只保留在本机，如果远程仓库已跟踪此文件，请先在远程仓库取消跟踪再拉取。已有的本地 root 仓库会保留历史，请先运行 `skillshare pull` 再推送。

`init` 只创建 skills source 目录。与之并列的 `agents/` 目录由第一个添加 agent 的命令（例如 `skillshare install`）创建；如需手动编写 agent，请先创建该文件夹。使用 `--git-root agents` 时，init 会创建它以便 git 管理。agent 文件格式参见 [Agents](/docs/understand/agents)。

:::info Universal target
当检测到任意 AI CLI 时，`init` 会自动推荐 **universal** target（`~/.agents/skills`）。这是 [vercel-labs/skills](https://github.com/vercel-labs/skills)（`npx skills list -g`）所使用的共享目录，可一次性为所有兼容的 agent 提供 skills。
:::

:::tip Agents source path
要更改默认目录 `~/.config/skillshare/agents/`，请修改全局 `config.yaml` 中的 `sources.agents`。该值优先于 `agents_source`。 项目默认使用 `.skillshare/agents/`，可在 `.skillshare/config.yaml` 中修改 `sources.agents`。 [支持 agent 的 targets](/docs/understand/agents#supported-targets)会在你运行 `skillshare sync agents`（或 `skillshare sync --all`）后自动获取 agents。
:::

## Project 模式

使用 `-p` 初始化 project 级别的 skills：

```bash
skillshare init -p                              # 交互式（没有终端时：所有检测到的工具）
skillshare init -p --targets claude,cursor  # 指定工具
skillshare init -p --visible                    # 使用可见的 skillshare/ 目录
```

交互式列表会显示所有工具：最前面是在 project 中找到的工具（默认已勾选），然后是 `universal`（`.agents/skills`，由多个工具共享），最后是其余工具。按 `/` 可筛选。

项目中有 `.codex/` 时，`init -p` 会选择 `universal`，因为 Codex 会读取 `.agents/skills/`。即使已有 `.codex/skills/` 或 `.claude/skills/`，仍需手动选择 Xcode 助手。

以下任一路径可让工具检测到 Copilot：`.github/skills/`、`.github/copilot-instructions.md`、`.github/instructions/`、`.github/agents/`、`.github/hooks/`、`.github/mcp.json`。只有 `.github/workflows/` 时不会选择 Copilot。

### 会发生什么

```mermaid
flowchart TD
    TITLE["skillshare init -p"]
    S1["1. Create .skillshare/skills"]
    S2["2. Detect AI CLI directories"]
    S3["3. Create target skill directories"]
    S4["4. Write config.yaml"]
    TITLE --> S1 --> S2 --> S3 --> S4
```

init 完成后，将 project 目录（`skills/`，以及添加 agent 后的 `agents/`）提交到 git。使用 `--visible` 可创建 `skillshare/` 而非 `.skillshare/`。完整指南参见 [Project Setup](/docs/how-to/sharing/project-setup)。

## Discover 模式

在已有的设置上重新运行 init，可检测并添加新的 AI CLI targets：

### Global

```bash
skillshare init --discover              # 交互式选择
skillshare init --discover --select cursor,opencode  # 非交互式
```

扫描尚未加入配置的新安装 AI CLI，并询问要添加哪些；默认全部勾选。没有终端时会添加所有新工具。只要检测到任何 CLI，就会自动推荐 `universal` target（`~/.agents/skills`）。Codex 读取该文件夹，因此在这台机器上找到 Codex 时，`--select codex` 会添加 `universal`。

### Project

```bash
skillshare init -p --discover           # 交互式选择
skillshare init -p --discover --select antigravity  # 非交互式
```

扫描 project 目录中新的 AI CLI 目录（例如 `.agents/`），并将其添加为 targets。 没有终端时会添加找到的所有新工具。

### Discover + Mode 行为

当你将 `--discover` 与 `--mode` 结合使用时，该 mode **仅**作用于本次 discover 运行中新增的 targets。
配置中已有的 targets 保持不变。

```bash
# Adds cursor with mode=copy, does not change existing targets
skillshare init --discover --select cursor --mode copy

# Project mode variant (same rule)
skillshare init -p --discover --select cursor --mode copy
```

:::tip
如果你在一个已初始化的设置上运行 `skillshare init` 而不带 `--discover`，错误消息会提示你使用它。
:::

## 选项

| 标志 | 说明 |
|------|-------------|
| `--source, -s <path>` | 自定义 source 目录（也可在摘要的 **Change settings** 中修改） |
| `--remote <url>` | 设置 git remote（隐含 `--git`）。已有 skills 的 repo 会被 pull 下来；同名 skill 使用 repo 版本。首次设置 `root` 时，默认分支没有技能也会拉取。 |
| `--project, -p` | 在当前目录初始化 project 级别的 skills |
| `--copy-from, -c <name\|path>` | 从指定 CLI 或路径复制 skills |
| `--no-copy` | 跳过从工具复制技能的步骤，保留源目录中已有的技能。 |
| `--targets, -t <list>` | 以逗号分隔的 target 名称列表 |
| `--all-targets` | 添加所有检测到的 targets |
| `--no-targets` | 跳过 target 选择。没有任何 target 时，`init` 不会执行首次同步 |
| `--mode, -m <mode>` | 为新配置的 targets 设置默认 mode（`merge`、`copy`、`symlink`）。配合 `--discover` 时，仅影响新添加的 targets。 |
| `--git` | 初始化 git，不做提示（默认） |
| `--no-git` | 跳过 git 初始化 |
| `--skill` | 安装内置 skillshare skill（默认；为 AI CLI 添加 `/skillshare`） |
| `--no-skill` | 跳过内置 skill 安装 |
| `--discover, -d` | 检测并将新的 AI CLI targets 添加到现有配置中 |
| `--select <list>` | 以逗号分隔的待添加 target 列表（需配合 `--discover` 使用） |
| `--config local` | 将 `config.yaml` 加入 gitignore，让每位开发者自行管理各自的 targets（仅限 project 模式）。参见 [Centralized Skills Repo](/docs/how-to/recipes/centralized-skills-repo) recipe。 请 commit 所安装 Skill 的文件。 |
| `--visible` | 创建可见的 `skillshare/` project 目录而非 `.skillshare/`（仅限 project 模式）。参见 [Project Skills](/docs/understand/project-skills#visible-project-directory)。 |
| `--git-root <scope>` | `commit`/`push`/`pull` 操作所使用的目录（默认 `skills`，另有 `agents`、`extras`、`root`）。`root` 会将 skills + agents + extras 一并纳入同一个仓库进行版本控制，并自动忽略 `config.yaml`。绑定 remote 时默认为 `root`，否则为 `skills`；也可在摘要的 **Change settings** 中修改。之后可重新运行 `skillshare init --git-root <scope>` 无提示地切换作用域——它会保存该设置，并在新作用域下创建一个仓库（除非该目录已位于某个仓库之内），但不会迁移已有历史记录。参见 [init 之后更改 scope](/docs/reference/targets/configuration#git-root)。 |
| `--subdir <name>` | 使用某个子目录作为 source 路径（例如 `skills`）；连接 repo 时会自动检测 |
| `--dry-run, -n` | 预览而不做任何更改 |

新建的 `skills` 和 `root` 仓库会在 `.gitattributes` 中加入 `* -text`，让 Git 在不同 `core.autocrlf` 设置下保留文件原始字节，避免安装与审计哈希不匹配。已有仓库、从远程拉取的仓库和现有属性文件保留原规则。对于旧仓库，请在保留原始文件的机器上检查本地更改，确认规则兼容后再添加，并将属性文件和原始文件一起提交并推送。仅添加规则无法还原 Git 已转换的内容。连接远程仓库时，只有全新初始化且确认远程没有属性文件、无需首次拉取时，才会添加此默认规则。

`init` 会设置你的初始 mode 策略。之后你随时可以对单个 target 进行微调：

```bash
skillshare target cursor --mode copy
skillshare sync
```

## Source 子目录

默认情况下，`init --remote` 会将整个 git 仓库根目录作为 skills source。如果你的仓库还包含非 skill 文件（README、CI 配置、dotfile 等），可以改为将 skills 存放在子目录中：

```
# Without --subdir: repo root = source (all files are skills)
~/.config/skillshare/skills/          ← git repo root = source
  ├── my-skill/
  └── another-skill/

# With --subdir skills: source points to a subdirectory
~/.config/skillshare/skills/          ← git repo root
  ├── README.md
  ├── .github/
  └── skills/                         ← source points here
      ├── my-skill/
      └── another-skill/
```

典型使用场景：将 skills 内嵌到现有的 dotfiles 或 monorepo 中，而不是使用专门的 skills 仓库。

连接的 repo 顶层没有 skills、但 `skills/` 文件夹里有时，`init` 会自动使用该文件夹。要使用其他名称请传入 `--subdir`：

```bash
skillshare init --remote git@github.com:you/dotfiles.git --subdir skills
```

## 常见场景

### Remote 设置（任选其一）

交互式：运行 `skillshare init` 并选择 **Connect my existing skillshare repo**。

非交互式（无提示，自动检测已安装的 targets）：

```bash
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill
```

非交互式（无提示，并立即导入现有的 Claude skills）：

```bash
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

### 集中式 skills 仓库

```bash
# Creator: set up shared repo with local config
skillshare init -p --config local --targets claude

# Teammate: clone and auto-detect shared repo
git clone <repo> && cd <repo>
skillshare init -p
skillshare target add myproject ~/DEV/myproject/.claude/skills -p
```

### 其他场景

```bash
# Standard setup (auto-detect everything)
skillshare init

# Use existing skills directory
skillshare init --source ~/.config/skillshare/skills

# Project-level setup
skillshare init -p
skillshare init -p --targets claude,cursor

# 不提问，直接使用默认值（没有终端时也是如此）
skillshare init --no-copy --all-targets --git --skill

# Start with copy mode defaults for newly added targets
skillshare init --mode copy

# Add newly installed CLIs to existing config
skillshare init --discover
skillshare init -p --discover

# Add a newly discovered target and force copy mode only for that new target
skillshare init --discover --select cursor --mode copy
```
