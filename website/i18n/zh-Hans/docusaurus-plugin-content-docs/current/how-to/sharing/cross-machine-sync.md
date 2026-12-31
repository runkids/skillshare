---
sidebar_position: 4
---

# Cross-Machine Sync

使用 git 在多台电脑之间同步你的 Skill。

## Overview

```mermaid
flowchart LR
    subgraph A["Machine A (Work)"]
        A_TARGETS["`Claude
Cursor`"]
        A_SRC["Source (git)"]
        A_TARGETS --- A_SRC
    end

    REMOTE["GitHub Remote"]

    subgraph B["Machine B (Home)"]
        B_SRC["Source (git)"]
        B_TARGETS["`Claude
Codex`"]
        B_SRC --- B_TARGETS
    end

    A_SRC -->|push| REMOTE
    REMOTE -->|pull| B_SRC
```

---

## What Moves Between Machines {#what-moves}

`push` 和 `pull` 只对 git root 目录中的文件做版本控制。`config.yaml` 永远不在这个 repository 中：默认的 `skills` scope 把它放在 repo 之外，`root` scope 则会 ignore 它。每台机器都保留自己的 `config.yaml`，所以新机器一开始只有 `init` 在本机检测到的工具、它们的默认路径，并且没有任何 target 过滤器。

| 资源 | 存储位置 | 是否随 `push` / `pull` 移动 |
|---|---|---|
| Skills | Skills source | `git_root: skills`（默认）或 `root` 时 |
| Agents | Agents source | `git_root: agents` 或 `root` 时 |
| Extras | Extras source | `git_root: extras` 或 `root` 时 |
| `.skillignore` 和每个 skill 的 `targets` 字段 | Skills source | 随 skills 一起 |
| Targets、它们的路径、sync mode、`include` / `exclude` 过滤器，以及 `extras:` 定义 | `config.yaml` | 否 |
| MCP servers | `config.yaml`，或 `sources.mcp` 指定的文件 | 仅当该文件位于 repository 内时 |
| Plugins | `config.yaml` 中的 `plugins:` | 否 |
| Hooks | `config.yaml` 中的 `hooks:` | 否 |

### Filters {#filters}

决定哪些 skills 到达哪些工具的规则位于两个地方，只有第一处会随之移动：

- **在 repository 中：** `.skillignore`，以及 skill 的 `SKILL.md` 中的 `targets` 字段。每台 pull 这个 repo 的机器都会遵循它们。
- **在每台机器上：** `config.yaml` 中每个 target 的 `include` / `exclude` 规则，以及 `.skillignore.local`。它们只在设置它们的机器上生效，所以需要的机器都要重新设置一次。参见 [Targets and filters on the new machine](#second-machine-filters)。

语法以及规则的应用顺序见[过滤参考](/docs/reference/filtering)。

---

## First Machine Setup

### Interactive（引导式提示）

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

### Non-interactive（无提示）

```bash
# Remote 已有你的 Skill（或从空白 Source 开始）
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill

# 第一台机器已有既有的 Claude Skill：在 init 时一并导入
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

这会：
1. 建立 Source 目录
2. 以初始 commit 初始化 git
3. 加入 remote
4. 自动侦测并设置 Target

之后可选（仅在设置完成后又安装了其他 AI CLI 时才需要）：

```bash
skillshare init --discover
```

接着 push 你的 Skill：
```bash
skillshare push
```

:::tip 已经初始化过？
为既有设置加入 remote：
```bash
skillshare init --remote git@github.com:you/my-skills.git
```
即使在初次设置之后执行，这个指令依然有效。它会加入 remote，并在这台机器还没有任何 skill 时拉取 repo 中的 skills。
:::

---

## Second Machine Setup

运行 `skillshare init`，选择 **Connect my existing skillshare repo**，再粘贴 repo URL：

<p>
  <img src="/img/init-connect-demo.png" alt="skillshare init 连接已有的 repo" width="720" />
</p>

也可以直接传入 URL：

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

Init 会先检查 repo（不写入任何东西），再把它拉取下来，不需要手动执行 `git clone`。

:::info 背后发生了什么
1. 把 repo clone 到临时文件夹，统计 skills 数量并判断结构：用 `--git-root root` 推送的整个文件夹，或放在 `skills/` 文件夹中的 skills
2. 这台机器上与 repo 同名的 skills 使用 repo 版本；只存在于这台机器的 skills 会保留，并在下次 `skillshare push` 时加入 repo
3. 确认后：创建 source、初始化 git、添加 remote、重置为 remote 分支并设置 tracking
4. 配置在这台机器上检测到的工具，并询问是否进行首次同步。没有终端时，它会直接执行该同步而不询问
:::

若你偏好手动控制：

```bash
# 直接 clone，再以既有 Source 执行 init
git clone git@github.com:you/my-skills.git ~/.config/skillshare/skills
skillshare init --source ~/.config/skillshare/skills
skillshare sync
```

### Targets and filters on the new machine {#second-machine-filters}

repo 不包含 `config.yaml`，所以 `init` 在设置这台机器上检测到的工具时，不带任何 `include` / `exclude` 过滤器。首次 sync 随后会把每个 skill 发送到这些工具中的每一个，除非 `.skillignore` 或某个 skill 的 `targets` 字段另有规定。在还没有配置的机器上，`init --remote` 会在 pull 之前说明这一点：

```text
Remote   git@github.com:you/my-skills.git (12 skills → this machine)
         config.yaml is not pulled: targets, paths, include/exclude filters
```

上面手动 `git clone` 的方式起点相同，只是不会显示这一行。

如果另一台机器限制了某个工具接收哪些 skills，请在这里设置相同的过滤器。最简单的方式是在首次 sync 之后进行：逐个添加过滤器，再运行一次 `skillshare sync`。

```bash
skillshare target claude --add-exclude "work-*"
skillshare sync
```

在 merge 和 copy 模式下，`sync` 随后会移除自己为被过滤器排除的 skills 放进该工具的内容。你在工具里编辑过的副本会保留并列出。symlink 模式链接整个文件夹，所以 target 过滤器在那里不起作用。

若要让这些 skills 从一开始就不进入该工具，请在首次 sync 之前设置过滤器：

- **有提示时：** 对 "Sync to N tools now?" 回答 **No**，添加过滤器，然后运行 `skillshare sync`。
- **没有终端时：** 首次 sync 之前不会有任何询问。先不带任何 target 开始，再自己添加 targets 及其过滤器：

```bash
skillshare init --remote git@github.com:you/my-skills.git --no-targets
skillshare init --discover --select claude,cursor
skillshare target claude --add-exclude "work-*"
skillshare sync
skillshare sync agents   # 当 repo 有 agents 时
```

你自己运行的首次 sync 做的事比 `init` 运行的那次少。它把 agents 留给 `skillshare sync agents`，并保留工具中已有的 skill 文件夹，即使与 repo 的副本完全相同。`sync` 会列出这些文件夹，`skillshare sync --force` 会先备份工具的文件夹，再用 repo 版本替换它们。

---

## Daily Workflow

### Machine A：修改并 push

```bash
# 编辑 Skill（透过 symlink，变更会立即可见）
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md

# 可选：建立本地检查点而不 push
skillshare commit -m "Update my-skill"

# 准备好分享时再 push 到 remote
skillshare push -m "Update my-skill"
```

### Machine B：拉取并 sync

```bash
skillshare pull
```

就这样。`pull` 会在拉取后自动执行 `sync`。它会按照 [git root scope](/docs/reference/targets/configuration#git-root) 包含的内容执行 sync：默认是 skills，agents / extras 作用域同步对应资源，`git_root: root` 则三者都同步。Plugins、MCP server 和 hooks 需要下面的额外步骤。

### 一条命令双向同步

如果你在多台机器上编辑 skills，请改为运行下面这条命令，而不是分别运行 `push` 和 `pull`：

```bash
skillshare push --pull -m "Update my-skill"
```

它会 commit 你的更改，合并其他机器推送的内容，然后 push 并 sync targets。如果遇到冲突，它会在推送任何内容之前停止。参见 [同时 Push 与 Pull](/docs/reference/commands/push#push-and-pull-together)。

---

## Plugins, MCP and Hooks {#plugins-mcp-hooks}

Plugins、hooks 和 MCP server 是 `config.yaml` 中的设置，而 `push` 和 `pull` 永远不会带走 `config.yaml`。参见 [What Moves Between Machines](#what-moves)。

在另一台机器 pull 之后，其余部分需要自己应用：

```bash
skillshare pull
skillshare sync --all              # 加上 agents、extras、MCP 和 hooks
skillshare sync plugins --no-tui   # plugins 仅在加 --plugins 时才包含在 --all 中
```

### MCP servers {#mcp-servers}

把 server 定义放在 repository 内的独立文件中。使用 `git_root: root` 时，repository 就是存放 `config.yaml` 的目录（`~/.config/skillshare`，Windows 上是 `%AppData%\skillshare`），因此相对路径的 `sources.mcp` 会被 commit，而 `config.yaml` 留在本地：

```yaml title="config.yaml（每台机器各自设置）"
sources:
  mcp: ./mcp.yaml

mcp:
  targets: [claude, codex]
```

`mcp.targets` 保留在 `config.yaml` 中，因此每台机器可以各自选择接收的 client。每台机器都要设置 `sources.mcp`。要把现有 server 移出 `config.yaml`，请参阅 [将 MCP 拆分到独立文件中](/docs/how-to/daily-tasks/sharing-mcp#split-mcp-into-its-own-file)。要把现有设置切换到 `root` scope，请参阅 [`git_root`](/docs/reference/targets/configuration#git-root)。

Skillshare 把凭据保存为 `fromEnv` 引用，从不保存实际的值。请在每台机器上设置这些环境变量，并确保 Agent 能读取到。

### Plugins {#plugins}

共享配置的 `plugins:` 区段可保存 version 2 的来源、ref 与目标选择。StateDir 应保留在每台机器上。如果单独管理各机器的配置，也可从 **Plugins → Share** 复制 add 命令。
若要让某个 plugin 不在某台机器上安装，或只安装在一台机器上，请在那台机器上用 [`--machine-local`](/docs/reference/commands/plugin#machine-local) 或该 plugin 的 **只设置这台机器…** 菜单选择目标；共享的选择保持不变。

在新机器上运行 `skillshare plugin sync`，检查来源并使用本机 snapshot 路径安装。检查与 commit 固定是各机器独立的；分支 ref 在安装或更新时解析，非交互 sync 可能安装比另一台机器检查时更新的 commit。若需要相同版本，请将 `source_ref` 设为 commit SHA。本地来源路径必须在每台机器上存在。

native-only 声明显示**此机器需要导入**，sync 会跳过。请在每台机器的原生客户端中安装后，再运行 `skillshare plugin import LOCAL-ID --from TARGET --name NAME`。导入已有来源声明只保存本机安装记录，其他机器的来源配置与安装保持不变。

来自 Agent 自己 marketplace 的 Claude 或 Codex plugin，也可以改用原生 ID 共享：用 `--share` 导入一次，其他每台机器会在下次 sync 时从该 marketplace 安装。Skillshare 不会审查该内容，因此没有终端的 sync 会等待 `skillshare plugin sync --accept-native`。参见[跨机器共享的原生 ID](/docs/reference/commands/plugin#native-ids)。

**首次 v2 编辑前，请升级所有写入端，并在共享 YAML 仍为旧格式时，于每台机器运行 `skillshare plugin list`。** 这会保存该机器的本地迁移信息。参阅 [plugin 状态与迁移](/docs/reference/commands/plugin#host-state)。

`sync` 会安装缺少的 plugin、协调已更改的 ref，并重试本机清理。对未更改的 ref，使用 `skillshare plugin check` 和 `skillshare plugin update` 检查及更新新版本。

### Hooks {#hooks}

Hooks 没有独立的文件。把 `config.yaml` 的 `hooks:` 部分复制到另一台机器，然后运行 `skillshare sync hooks`。

### What Stays on Each Machine {#per-machine}

- Targets、它们的路径、sync mode 以及 `include` / `exclude` 过滤器，全部位于 `config.yaml` 中。参见 [Targets and filters on the new machine](#second-machine-filters)。
- 安装 plugin 用的 native CLI（`claude`、`codex` 等）必须安装在 Skillshare 运行的环境中，并且位于 `PATH` 上。计划任务的 `PATH` 通常比你的终端短。Codex 也会从 Codex 桌面 app 和 Homebrew 的文件夹里找；装在其他位置的机器，请设置 [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)。
- 登录状态、OAuth token、native 信任确认以及启用/禁用状态，都保留在各个 Agent 中。
- MCP server 引用的环境变量的值。
- 内置的 `skillshare` skill（如果你把它移出了仓库）。参见[只保留在每台机器本地](/docs/reference/commands/upgrade#local-only)。

---

## Commands

### Commit

建立本地检查点而不 push：

```bash
skillshare commit                  # 默认讯息
skillshare commit -m "Add pdf"     # 自定义讯息
skillshare commit --dry-run        # 预览
```

**实际执行内容：**
```
git add -A
git commit -m "Add pdf"
```

`commit` 不需要 remote，也绝不会 push。

### Push

Commit 并 push 本地变更：

```bash
skillshare push                  # 自动生成讯息
skillshare push -m "Add pdf"     # 自定义讯息
```

**实际执行内容：**
```
git add -A
git commit -m "Add pdf"
git push          # 首次 push 时自动设置 upstream
```

### Pull

拉取 remote 变更并 sync：

```bash
skillshare pull
```

**实际执行内容：**
```
git pull           # 两台机器都有新 commit 时会合并；首次拉取时改用 fetch + merge 或 reset
skillshare sync
```

---

## Conflict Handling

### Pull 失败（本地有未 commit 的变更）

若想保留本地变更但还不打算 push，先在本地 commit：

```bash
skillshare commit -m "Save local changes"
skillshare pull
```

### Push 失败（remote 领先）

Git 报告 `fetch first` 或 `non-fast-forward` 时，请先拉取远程的新提交。如果看到 `[remote rejected]`，请查看错误消息上方的服务器说明。拉取无法解除分支保护或文件大小限制。

```
$ skillshare push
✗ Push failed
  Remote may have newer changes

Next
  skillshare pull  get them first
  skillshare push  then push again
```

**解法：**
```bash
skillshare pull
skillshare push
```

### Pull 仍因本地未 commit 的变更而失败

```
$ skillshare pull
Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash
```

**解法：**
```bash
# 选项 1：先在本地 commit
skillshare commit -m "Local changes"
skillshare pull

# 选项 2：先 push 你的变更
skillshare push -m "Local changes"
skillshare pull

# 选项 3：暂时 stash 变更
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

### Merge 冲突

首次 pull 时也会逐条合并 `.metadata.json`，并合并两台机器在 `.gitignore` 受管区块中新增的规则。任一端删除的规则不会恢复。区块外的冲突仍需手动处理。 其他冲突会让 pull 停止、撤销合并并列出相关文件。

```
$ skillshare pull
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

**解决方法：**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # 重新合并并保留冲突
# 编辑冲突文件
git add .
git commit --no-edit
skillshare push
skillshare sync
```

---

## Check Status

```bash
skillshare status
```

会显示：
- Git 状态（clean、ahead、behind）
- Remote 设置
- Sync 状态

---

## Private Repository

私有仓库请使用 SSH URL：

```bash
skillshare init --remote git@github.com:you/private-skills.git
```

若要完全不使用托管的 Git，可以把 repository 放在你自己的某台机器上并通过 SSH 访问。请参阅 [Machines on a Private Network](/docs/how-to/sharing/private-network)。

---

## Tips

### 使用 SSH 密钥

设置 SSH 密钥以避免密码提示：
```bash
ssh-keygen -t ed25519 -C "your@email.com"
# 将公钥加入 GitHub
```

### dotfiles 的可移植路径

若你透过 dotfiles 分享 `config.yaml`，启用 `preserve_tilde_on_save` 可将路径保持为 `~/...`，而不是 `/home/alice/...`：

```yaml
preserve_tilde_on_save: true
```

这能避免同一份 config 在不同用户名或不同 OS 家目录前缀的机器间使用时产生杂讯般的 diff。参见 [Configuration — preserve_tilde_on_save](/docs/reference/targets/configuration#preserve_tilde_on_save)。

### 多个 remote

加入备用 remote：
```bash
cd ~/.config/skillshare/skills
git remote add backup git@gitlab.com:you/skills-backup.git
git push backup main
```

### 在 shell 启动时 sync

加入 `~/.bashrc` 或 `~/.zshrc`：
```bash
# 在开启终端时 sync skillshare（若已设置 remote）
skillshare pull 2>/dev/null
```

---

## 从安装清单重新安装 {#alternative-install-from-config}

全局安装会读取 skills 源目录中的 `.metadata.json`，默认路径为 `~/.config/skillshare/skills/.metadata.json`。每台电脑的目标、路径和筛选规则由各自的 `config.yaml` 管理。

记录可能包含登录信息和命令。请勿公开或覆盖已有记录。只有仍可访问来源的缺失项才能重新安装，请单独备份本地文件和修改。

在新电脑的项目目录外运行 `skillshare init`，通过安全渠道将记录传到新的 skills 源目录。同步前检查目标和筛选规则。

```bash
skillshare install -g
skillshare sync -g --dry-run
skillshare sync -g
```

在项目中，`skillshare install -p` 和 `skillshare uninstall -p` 会维护 `.skillshare/config.yaml` 中的 `skills:` 清单。提交此文件后，在新克隆的项目中运行 `skillshare install -p && skillshare sync -p`。

### 该用哪一种

| | `push` / `pull` | `install`（不带参数） |
|---|---|---|
| 同步的内容 | 实际 Skill 文件（完整内容） | 从记录中的来源重新安装 |
| 本地/手写 Skill | 包含在内 | 不包含（没有来源 URL） |
| 所需设置 | Source 目录需有 Git remote | `skills/.metadata.json` (global) · `.skillshare/config.yaml` (-p) |
| Project mode | 仅限 Global | 可搭配 `-p`（`.skillshare/config.yaml`）使用 |
| 维护方式 | 变更后手动 `push` | 于 install/uninstall 时自动调解 |

**建议**：个人跨机器同步请用 `push`/`pull`。团队 onboarding 与专案设置请用 config 中的 `install`。

---

## See Also

- [push](/docs/reference/commands/push) — Push 到 remote
- [pull](/docs/reference/commands/pull) — 从 remote pull
- [install](/docs/reference/commands/install#install-from-config-no-arguments) — 从 config 安装
- [Organization-Wide Skills](./organization-sharing.md) — 团队分享
- [Machines on a Private Network](/docs/how-to/sharing/private-network) — 无需托管 Git、远程 dashboard、通过 MCP 提供 skill
- [init](/docs/reference/commands/init) — 以 `--remote` 执行 init
