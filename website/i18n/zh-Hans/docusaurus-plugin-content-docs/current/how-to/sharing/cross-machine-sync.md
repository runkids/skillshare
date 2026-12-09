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
即使在初次设置之后执行，这个指令依然有效——它只会加入 remote。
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
4. 配置检测到的本地 targets，并询问是否进行首次同步
:::

若你偏好手动控制：

```bash
# 直接 clone，再以既有 Source 执行 init
git clone git@github.com:you/my-skills.git ~/.config/skillshare/skills
skillshare init --source ~/.config/skillshare/skills
skillshare sync
```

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

## 共享 Extras 定义 {#shared-extras}

[extra](/docs/reference/commands/extras) 的文件会随 `git_root: extras` 或 `root` 同步，但有哪些 extra、放到哪里，写在每台机器自己的 `config.yaml` 中。要让所有机器只声明一次，请把它们放在仓库内的共享设置文件里。在第一台机器上用 [`shared init`](/docs/reference/commands/shared#init) 创建它并 push：

```bash
skillshare shared init --move extras --dry-run   # 预览
skillshare shared init --move extras
skillshare push
```

`init` 会在 Git root 中创建 `config.shared.yaml`，把 `config.yaml` 中的所有 extra 移进去，并让 `config.yaml` 指向它。要逐个发布 extra，先运行不带 `--move` 的 `skillshare shared init`，再对每个 extra 运行 [`skillshare shared add extras <name>`](/docs/reference/commands/shared#add)。相对的 `source` 保持原样，其文件会复制到共享文件旁边；其他路径会按共享文件所在的文件夹改写，不复制任何文件。相对路径与 `sync` 一样从当前文件夹读取，所以请在运行 sync 的文件夹中执行；参见[路径与复制](/docs/reference/commands/shared#paths-and-copies)。结果如下：

```yaml title="config.shared.yaml"
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/shared.schema.json
version: 1
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
```

```yaml title="config.yaml"
git_root: root
shared:
  path: ./config.shared.yaml
```

在 `git_root: root` 下，仓库就是存放 `config.yaml` 的文件夹，因此共享文件会被提交，而 `config.yaml` 留在本地。在其他每台机器上先 `pull`，再运行一次 `skillshare shared init`：它会采用 `pull` 带来的文件，并写入相同的 `shared.path`（如果第一台机器用了 `--path`，请传入相同的 `--path`）。之后 `skillshare pull` 就会放置共享 extra，无需其他命令，文件之后的修改也以同样方式到达。

**文件能包含什么。** 只有 `version: 1` 和 `extras`。extra 可用 `name`、`source`、`file`、`targets`；target 可用 `path`、`mode`、`flatten`、`extension`、`as`、`include`、`exclude`，含义与 [`extras`](/docs/reference/targets/configuration#extras) 相同。

**路径。** `shared.path` 相对于存放 `config.yaml` 的文件夹，或以 `~` 开头，或为绝对路径。共享文件中相对的 `source`、`targets[].path`，以及路径形式的 `extension`（包含 `/` 或以 `.` 开头）相对于共享文件所在文件夹解析。家目录路径请写成 `~/...`。家目录以外的绝对路径仍会生效，但 `status` 和 `doctor` 会报告为 `not portable`。没有 `source` 的 extra 使用每台机器自己的 extras 文件夹。

**每台机器的差异。** 两者都写在该机器的 `config.yaml` 中：

- `config.yaml` 中同名的 extra 会在该机器上整体替换共享的那个。[`skillshare shared localize extras <name>`](/docs/reference/commands/shared#localize) 会替你写入这份副本。
- `shared.skip.extras` 列出在此不应用的共享 extra，可用 glob 模式（`*`、`?`、`[...]`）；`"*"` 跳过全部。[`skillshare shared skip extras <name>`](/docs/reference/commands/shared#skip) 和 `unskip` 用于编辑该列表。

```yaml title="config.yaml"
shared:
  path: ./config.shared.yaml
  skip:
    extras: [rules]
```

[`skillshare shared status`](/docs/reference/commands/shared#status) 会把每个 extra 列为 `shared`、`local`、`overrides-shared` 或 `skipped`。

**解除。** extras sync 会在本机（且仅在本机）记录它从共享 extra 放置的内容：target、mode、它创建或发现已就位的每个链接，以及它复制的每个文件及其哈希。之后该 extra 被跳过、从共享文件中删除、移到另一个 target，或被 `config.yaml` 中投放到别处的 extra 取代时，下一次完整的 extras sync 会解除旧的放置。只检查记录过的条目：仍指向源（或已失效）的链接和哈希仍匹配的副本被移除，前置、追加或复制的单文件恢复原状。即使同一次 `pull` 删除了该 extra 的源文件夹也一样。完整的 extras sync 指 `sync extras`、`sync --all`、`pull`（Git root 包含 extras 时，CLI 和仪表盘都是）以及仪表盘的 **Sync**。`sync --all` 在同步 agents 之前解除。在仪表盘或 `extras list` TUI 中同步一个 extra 时，只解除该 extra 自己的旧放置（例如之前的 target）；其他 extra 留给下一次完整同步。在仪表盘中只同步一个项目时，会记录放置的内容但不解除。其他记录过的条目，例如你编辑过的副本、原为副本处的链接或文件夹、原为链接处的文件，或你替换掉的文件夹中的条目，会留在原处并列为 `Kept`。你编辑过的单文件会保存为 drift 备份，`Kept` 列出的是该备份。sync 从未放置的文件（例如未加 `--force` 时跳过的内容不同的文件）不会被改动；该 extra 首次同步前就已与源完全相同的文件也不会被改动。缩小仍投放到同一 target 的 extra 的 `include` 或 `exclude` 不算离开：解除针对的是整个停止或移动的投放，而不是被过滤掉的单个文件。`--dry-run` 可以预览这一切；参见 [`sync extras`](/docs/reference/commands/sync#sync-extras)。

**编辑。** 共享 extra 和其他 extra 一样会 sync、出现在列表和 `status` 中。只有 [`shared`](/docs/reference/commands/shared) 会写共享文件，或把共享 extra 复制到 `config.yaml`。修改在本机生效的共享 extra 会以 `shared_owned` 停止且不做任何更改，包括 `extras init`、`remove`、`add-target`、`remove-target`、`mode`、`extras list` TUI，以及在仪表盘中编辑其条目。对共享 AGENTS.md 来说，这指连接或恢复 target、添加或移除其他位置、更改模式，以及 **Convert…** 到它。仪表盘仍可保存共享 AGENTS.md 的内容，并处理 `modified` 的 target 或位置（收进或覆盖，含区块版本），因为两者都不改动条目。请编辑共享文件并 push，或用 `shared localize` 在单台机器上覆盖。

### 共享文件无法使用时 {#shared-file-unusable}

当文件不存在或不可读、不是有效的 YAML（锚点、别名和重复键都算）、`version` 不是 `1`、含有只有更新版本 skillshare 才读取的部分、含有只应放在 `config.yaml` 的键（`targets`、`sources`、`projects`、`shared`、`git_root` 等）、含有未知键或无效 extra，或看起来含有密钥时，整个文件都不会应用。此时：

- 不合并任何共享 extra，也不 sync 任何 extra：`sync extras` 会在放置任何内容之前给出原因并停止（包括 `config.yaml` 中的 extra）。`sync --all` 会 sync 其余内容、报告原因并以非零状态退出。在 dashboard 中修改 `config.yaml` 里某个 extra 的目标或来源，仍会保存并 sync 该 extra。
- `status`、`doctor` 以及仪表盘的 **Git Sync** 和 **Config** 页面会给出原因和位置（行、键、extra 或 audit 规则），绝不显示值。
- 在 `git_root: root` 或 `extras` 下（`pull` 会运行 `sync extras`），`pull` 仍会 fetch 并合并，然后以非零状态退出。在发布该文件的机器上修好并 push，下一次 `pull` 就会应用。

**密钥。** 共享文件随仓库一起发布。应用前，skillshare 会用 [`audit`](/docs/reference/commands/audit) 的内置 `hardcoded-secret` 规则检查其字节（包括注释；自定义 audit 规则不影响此检查），把每个 `key: value` 再按赋值检查一次，并拒绝带有 `user:password@` 的 URL。这是模式匹配：检查通过并不能证明文件中没有密钥，请不要放入凭据。

**发布之前。** `commit` 和 `push`（CLI 与仪表盘均如此）会对该文件执行同样的检查；文件不可用或看起来含有密钥时，不暂存任何内容。`push` 还会在暂存和任何 `--pull` 之前、并在上传前一刻再次，检查该文件以及即将上传的提交中该文件的每个版本，因为在后续提交中删除的密钥仍留在历史里；早先名称下的版本和以符号链接保存的版本只做密钥检查。拒绝信息会列出提交和原因（密钥会附规则和行号），绝不显示值，并给出改写这些提交的 `git rebase -i` 命令，参见 [`push`](/docs/reference/commands/push)。此检查有以下局限：

- 只在 `config.yaml` 含有 `shared.path` 的机器上运行。没有它的机器会不经检查地推送该文件。
- 在历史中，它查找 `config.shared.yaml` 以及 skillshare 在本机每次读取 `config.yaml` 时 `shared.path` 或其链接目标指向的、位于 Git 根目录内的每个名称。以本机指针从未用过的名称提交的文件不会被发现。
- 这些早先的名称以绝对路径保存在 skillshare 的状态目录中，因此移动仓库后，`push` 不再查找它们。只有在 skillshare 读取 `config.yaml` 时该状态目录可写，名称才会被保存。
- 位于 Git 根目录之外的共享文件不由 skillshare 发布，因此 `push` 不检查它；什么离开本机由传递它的工具决定。
- `push --dry-run` 检查该文件和已有的提交，不检查将要提交的更改。
- `push` 自己的提交和任何 `--pull` 合并只在上传前一刻检查，因此若在这时被拒绝，该提交会留在本地历史中，不会发送。

**信任。** 这些检查只查找密钥，并不限制共享 extra 能做什么。目标路径可以指向任何文件夹，包括 `~/.ssh`；`extension` 路径指向的脚本会在下一次 `sync` 时运行。请像对待要运行的代码一样对待共享文件：只接受来自你自己控制的仓库的文件，并审查传入的修改。

**其他传输方式。** skillshare 只运行 Git，但 `shared.path` 可以指向任何文件，因此也可以用 Syncthing、dotfiles 管理器或共享文件夹来传递。skillshare 不负责传递该文件，`shared` 只在运行它的机器上写入；它无法为两台机器通过其他工具所做的编辑排序，解决冲突副本是那个工具的事。

:::caution 先升级所有机器
早于共享设置支持的 skillshare 版本会忽略 `shared:`，并在下次保存时把它从 `config.yaml` 中删除。添加指针之前，请先升级所有机器。
:::

---

## Plugins, MCP and Hooks {#plugins-mcp-hooks}

`push` 和 `pull` 只对 git root 目录中的文件做版本控制。Plugins、hooks 和 MCP server 是 `config.yaml` 中的设置，而 `config.yaml` 永远不在这个 repository 中：默认的 `skills` scope 把它放在 repo 之外，`root` scope 则会 ignore 它。每台机器都保留自己的 `config.yaml`，以及自己的 targets 和路径。

| 资源 | 存储位置 | 是否随 `push` / `pull` 移动 |
|---|---|---|
| Skills | Skills source | 是 |
| Agents | Agents source | `git_root: agents` 或 `root` 时 |
| Extras | Extras source | `git_root: extras` 或 `root` 时 |
| Extras 定义 | `config.yaml` 中的 `extras:`，或[共享文件](#shared-extras) | 仅当共享文件位于仓库内时 |
| MCP servers | `config.yaml`，或 `sources.mcp` 指定的文件 | 仅当该文件位于 repository 内时 |
| Plugins | `config.yaml` 中的 `plugins:` | 否 |
| Hooks | `config.yaml` 中的 `hooks:` | 否 |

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

```
$ skillshare push
Push failed
  Remote may have newer changes
  Run: skillshare pull
  Then: skillshare push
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

两台机器都有新 commit 时，`pull` 会把它们合并。`.metadata.json` 的冲突会自动解决。其他文件发生冲突时，`pull` 会停止、撤销合并，并列出冲突的文件：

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

## Alternative: Install from Config {#alternative-install-from-config}

若不想设置 git remote，`config.yaml` 也能当作可移植的 Skill 清单。每次 `install` / `uninstall` 都会自动更新 `skills:` 区块，而 `skillshare install`（不带参数）会重新安装清单中的所有项目：

```bash
# Machine A —— config.yaml 记录你安装过的内容
skillshare install anthropics/skills -s pdf
# config.yaml 现在会有：skills: [{name: pdf, source: "..."}]

# Machine B —— 复制 config.yaml，然后：
skillshare install      # 安装清单中的所有 Skill
skillshare sync
```

### 该用哪一种

| | `push` / `pull` | `install`（不带参数） |
|---|---|---|
| 同步的内容 | 实际 Skill 文件（完整内容） | 仅同步来源 URL——安装时重新下载 |
| 本地/手写 Skill | 包含在内 | 不包含（没有来源 URL） |
| 所需设置 | Source 目录需有 Git remote | 只需 `config.yaml` |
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
