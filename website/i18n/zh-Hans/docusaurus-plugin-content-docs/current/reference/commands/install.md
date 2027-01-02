---
sidebar_position: 3
---

# install

从 GitHub 仓库、git URL 或本地路径添加 Skill。

Tracked repo 的代理专属副本代表较少的逻辑 Skill 时，安装会显示 `Found N skills, M variants`。所有实体变体都会保留在 Source；merge/copy Sync 会选择符合代理的指令。

### HTTPS 归档 {#https-zip-archives}

```bash
skillshare install https://host/pack.zip -s brief --into legal
```

URL 路径必须以 `.zip`、`.tar`、`.tar.gz` 或 `.tgz` 结尾；格式由下载的内容决定，因此 URL 可以用任一扩展名对应任一格式。归档沿用常规的技能发现、选择（`-s`、`--name`、`--into`）和安全审计。下载上限为 10 MiB，解压上限为 25 MiB 和 1,000 个条目；可用[环境变量](../appendix/environment-variables.md#archive-limits)提高这些上限。包含不安全路径、链接或 `.git` 条目的归档会被拒绝。取自 URL 或归档成员的默认名称会转换为有效的技能名称（`brief-1.0.0` 变为 `brief-1-0-0`）。

元数据记录 URL、以 `#skill=<path>` 表示的所选成员，以及所安装文件的整体哈希。[`check`](./check.md) 和 [`update`](./update.md) 会对重新下载的成员文件计算同样的哈希并比较，因此重新打包的归档或其他成员的变更不算更新。归档源仅安装技能，不支持 Git 跟踪或引用；以新文件名发布的版本需从其新 URL 安装。

含查询参数（`?…`）的 URL，例如签名下载链接，可能带有令牌，因此绝不会写入元数据或项目配置。技能仍会安装并显示警告，成为不受管理的副本：该路径原有的记录或项目配置条目会被移除，`check` 和 `update` 会跳过它，dashboard 也不会把这类 URL 保存为技能的来源。要更新时，请用 `--force` 并带上相同的 `--name` 和 `--into` 重新安装该 URL。

## 概述

```mermaid
flowchart TD
    INSTALL["install"] --> SOURCE["source"]
    SOURCE --> SYNC1["sync"] --> TARGETS["targets"]
    SOURCE --> UPDATE["update"]
    SOURCE --> UNINSTALL["uninstall"] --> SYNC2["sync"] --> REMOVED["removed from targets"]
```

## 使用场景

- 从 GitHub、GitLab、Bitbucket、Azure DevOps 或本地路径添加一个新的 Skill
- 安装组织共享的 Skill 仓库（配合 `--track`）
- 重新安装或更新一个已存在的 Skill（配合 `--update` 或 `--force`）

---

## 快速示例

```bash
# 来自 GitHub（简写形式）
skillshare install anthropics/skills/skills/pdf

# 浏览某个仓库中可用的 Skill
skillshare install anthropics/skills

# 来自本地路径
skillshare install ~/Downloads/my-skill

# 作为 tracked repo（用于团队共享）
skillshare install github.com/team/skills --track

# 安装到子目录（按类别组织）
skillshare install ~/my-skill --into frontend

# 从配置安装所有 Skill（不带参数）
skillshare install
```

## Source 格式

### CLI 附带的 skill {#cli-skills}

有些 CLI 和 app 会附带自己的 skill，并提供安装命令。把该命令交给 Skillshare：

```bash
skillshare install --from-command "yaak agent install"
```

Skillshare 会用临时的主目录运行命令，然后审计它写出的 skill，并复制到你的 source。[`update`](./update.md#cli-skills) 会再次运行同一命令，所以你不用记住它。`-s`、`--name` 和 `--into` 的用法与其他 source 相同；`--track`、`--branch` 和 agent 不适用。

- **同意只在这台电脑有效。** 输入命令就等于在这台电脑同意。换到另一台电脑时，Skillshare 会先显示命令并询问；没有终端或使用 `--json` 时会拒绝运行。命令改变后需要重新同意。 同意记录保存在 `~/.local/state/skillshare/approved-commands.json`，没有任何 skill 再使用该命令时就会清除，例如卸载了最后一个 skill，或改用新命令。想提前撤回，从列表中删除该项；删除整个文件会撤回全部同意。
- **只能是一条命令，不经过 shell。** 不接受管道、变量和重定向，运行时间上限为两分钟。命令会获得 `PATH` 和语言设置，但拿不到你的其他环境变量。
- **只用于你信任的程序。** 临时主目录不是沙箱：不理会 `HOME` 的程序仍可能写入你自己的文件。
- **不要把密码或 token 放进命令。** 命令会以纯文本保存在 `.metadata.json`，在项目中还会保存在 `.skillshare/config.yaml`。

CLI 更改安装命令时，运行 `skillshare install --from-command "<新命令>"`。它不需要 `--force` 就会替换旧命令安装的 skill，原来的副本会移到[回收站](./trash.md)。 如果 skill 在文件夹里或用了别的名称，也要加上相同的 `--into`、`-s` 和 `--name`；`update` 失败时会显示完整的命令。

`install -p --frozen` 无法安装这类 skill，因为命令没有可以固定的 commit。

### GitHub 简写形式

使用 `owner/repo` 格式 —— 会自动展开为 `github.com/owner/repo`：

```bash
skillshare install anthropics/skills                    # 浏览模式
skillshare install anthropics/skills/skills/pdf         # 直接安装
skillshare install ComposioHQ/awesome-claude-skills     # 另一个仓库
```

### GitLab / Bitbucket / 其他托管平台

对于非 GitHub 的托管平台，使用 `domain/owner/repo` 格式：

```bash
skillshare install gitlab.com/user/repo                 # GitLab
skillshare install bitbucket.org/team/skills            # Bitbucket
skillshare install git.company.com/team/skills          # 自建托管
```

完整 URL 和 SSH 形式同样可用：

```bash
skillshare install https://gitlab.com/user/repo.git
skillshare install git@gitlab.com:user/repo.git
```

:::tip 自定义域名下的自建 GitLab
名称中包含 `gitlab` 或 `jihulab` 的主机会被自动识别，并支持嵌套 subgroup。对于其他部署在自定义域名上的自建 GitLab 实例（例如 `git.company.com`），请将该主机名添加到你配置中的 [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts)，这样 skillshare 就会把完整的 URL 路径当作仓库路径处理。如果没有配置，你也可以通过追加 `.git` 作为变通方案：`git.company.com/team/frontend/ui.git`。
:::

### Azure DevOps

使用 `ado:` 简写形式或完整的 Azure DevOps URL：

```bash
# 简写形式（ado:org/project/repo）
skillshare install ado:myorg/myproject/myrepo
skillshare install ado:myorg/myproject/myrepo/skills/react    # 带子目录

# 完整 HTTPS URL
skillshare install https://dev.azure.com/myorg/myproject/_git/myrepo

# 旧版格式（自动标准化）
skillshare install https://myorg.visualstudio.com/myproject/_git/myrepo

# SSH
skillshare install git@ssh.dev.azure.com:v3/myorg/myproject/myrepo
```

## Discovery Mode（浏览 Skill）

当你不指定路径时，skillshare 会克隆该仓库、扫描其中的 Skill，并展示一个交互式选择器：

```bash
skillshare install anthropics/skills
```

```text
$ skillshare install anthropics/skills
✓ Source    github.com/anthropics/skills
  Found     20 skills

? Install which skills?
› ○ academy-guide        Complete terms in LICENSE.txt
  ○ algorithmic-art      Complete terms in LICENSE.txt
  ○ brand-guidelines     Complete terms in LICENSE.txt
  ○ canvas-design        Complete terms in LICENSE.txt
  ○ claude-api           Complete terms in LICENSE.txt
  ○ discernment-nudge
  ○ doc-coauthoring
  ○ docx                 Proprietary. LICENSE.txt has complete terms
  …

  ↑↓ move · space toggle · ctrl+a all · enter confirm · / filter · esc cancel
```

Discovery 会扫描所有目录以查找 `SKILL.md` 文件，但会跳过 `.git` 以及 `.claude/`、`.agents/` 等目标目录，这些目录通常存放仓库中 Skill 的副本。其他隐藏目录（如 `.curated/` 或 `.system/`）会被扫描，其中的 Skill 也会被自动发现。如果仓库没有其他 Skill，则改为扫描根目录的 `.agents/skills/`。Discovery 还会跟随指向仓库内文件夹的 link，但不会进入 `.git`，也不会跟随 Skill 文件夹内的 link（那是该 Skill 的一部分）。同一个 Skill 既能直接到达、又能经由 link 到达时，只会以直接路径列出一次。`--track` 安装不跟随这些 link，与 `sync` 看到的一致。当发现多个 Skill 时，选择提示会把同一文件夹中的 Skill 排在一起，并显示每个 Skill 的描述和所在文件夹；列表较长时按 `/` 筛选。

`.agents/skills/` 回退要求 `.agents` 和 `skills` 均为真实目录，即使启用 `follow_source_links: true` 也不接受符号链接或 junction。仍支持有意跟随的仓库根目录。发现的 agent 在安装和更新时会拒绝目标路径中间或末尾的链接，并在发布前审核；审核阻止操作时，现有 agent 内容保持不变。从 Git 来源安装的 skill、agent 或跟踪仓库中，符号链接指向仓库之外或其 `.git` 文件夹时，安装和更新会报错停止，不会装入该仓库或该 commit 的任何内容，因此仓库无法把你机器上其他位置的文件复制进 skill 或 copy 模式的 Target。指向同一仓库内其他文件或文件夹的链接，会以该文件或文件夹的形式复制；只安装仓库中的单个文件夹时也一样。若同一个文件夹经由第二个链接再次到达，或有链接指回正在复制的文件夹，安装会报错停止。

如果仓库根目录下存在 `.skillignore` 文件，匹配的 Skill 会被自动从 discovery 中排除。参见下方的 [.skillignore](#skillignore)。

如果某个 Skill 的 `SKILL.md` 包含 `license:` frontmatter 字段，该 license 会显示在选择提示中（例如 `my-skill (MIT)`），以及单 Skill 安装的确认界面中。

**提示**：使用 `--dry-run` 可以在不安装的情况下预览：
```bash
skillshare install anthropics/skills --dry-run
```

## Selective Install（非交互式）

无需提示，从多 Skill 仓库中挑选特定 Skill。`--skill` flag 支持**模糊匹配**和 **glob 模式** —— 如果找不到精确名称，会先尝试 glob 匹配（`*`、`?`、`[...]`），然后回退到最接近的子串匹配，最后才匹配 Skill 相对于来源的路径：

```bash
# 按名称安装特定 Skill（精确或模糊匹配）
skillshare install anthropics/skills -s pdf,commit

# 安装匹配 glob 模式的 Skill
skillshare install anthropics/skills -s "core-*"

# 用相对于来源的路径安装，例如有两个同名的 Skill 时
skillshare install anthropics/skills -s skills/pdf

# 安装所有发现的 Skill
skillshare install anthropics/skills --all

# 自动接受（对多 Skill 仓库等效于 --all）
skillshare install anthropics/skills -y

# 与其他 flag 组合使用
skillshare install anthropics/skills -s pdf --dry-run
skillshare install anthropics/skills --all -p
```

Glob 匹配不区分大小写：`"Core-*"` 会匹配 `core-auth`、`CORE-DB` 等。

来源中有多个同名的 Skill 时，`-s` 会列出它们的路径，不会安装任何一个；请改为指定你要的路径，位于来源根目录的 Skill 用 `.`。如果名称刚好也是其中一个路径，例如顶层 `pdf/` 文件夹的 `pdf`，就会安装那一个。从 Git 来源安装时，`--all` 和 glob 模式会安装其中一个，并显示添加其他 Skill 的命令；使用 `--update` 或从 ZIP 安装时则会停止，不会安装。

:::tip Shell glob 保护
请始终为 glob 模式加上引号（`"core-*"`），以防止 shell 将 `*` 展开为当前目录下的文件名。
:::

适用于 CI/CD 流水线和脚本化工作流。

## Direct Install（指定路径）

提供完整路径即可立即安装：

```bash
# 带子目录的 GitHub 仓库
skillshare install anthropics/skills/skills/pdf
skillshare install google-gemini/gemini-cli/packages/core/src/skills/builtin/skill-creator

# 模糊子目录匹配 —— 如果精确路径不存在，会按 Skill 名称匹配
skillshare install runkids/my-skills/vue-best-practices

# 完整 URL
skillshare install github.com/user/repo/path/to/skill

# SSH URL
skillshare install git@github.com:user/repo.git

# 带子目录的 SSH URL（使用 // 分隔符）
skillshare install git@github.com:user/repo.git//path/to/skill

# 本地路径
skillshare install ~/Downloads/my-skill
skillshare install /absolute/path/to/skill
```

本地路径会复制到 source 目录。在 global mode 中，`./my-skill` 这类相对路径会记录为绝对路径，因此 `update` 和 [`check`](./check.md#local-path-installs) 在任何目录下都能找到它。在 project mode 中，由于 `.skillshare/config.yaml` 会在多台机器之间共享，路径会按输入原样记录。没有 Skill 的文件夹（例如路径输错时）会被拒绝，不会复制任何内容。`.claude` 等工具文件夹中的 Skill 不算在内。从绝对路径复制到 project 的 Skill 不会记录在 `config.yaml` 中，因为队友没有那个文件夹：请改为 commit 该 Skill 的文件。使用 `--track`，或 skills 文件夹在 project 之外时，仍会记录，安装时会警告队友无法获取。

:::tip 模糊子目录解析
当指定像 `owner/repo/skill-name` 这样的子目录路径时，如果该精确路径在仓库中不存在，skillshare 会扫描所有 `SKILL.md` 文件并按目录 basename 进行匹配。如果多个 Skill 共享同一个名称，会显示带完整路径的歧义错误，方便你指定具体的那一个。
:::

## Install from Config（不带参数）{#install-from-config-no-arguments}

不带 source 参数运行时，`skillshare install` 会读取已记录的远程 Skill 元数据（global mode）或 project 的 `skills:` manifest（project mode），并安装所有本地尚不存在的远程 Skill。它也会安装缺少的 agents：global mode 中安装[已记录的 agents](#recorded-agents)，project 中安装 [`agents:` 列表](/docs/understand/agents#share-project-agents)：

```bash
# Global — 读取 ~/.config/skillshare/skills/.metadata.json, ~/.config/skillshare/agents/.metadata.json
skillshare install

# Project — 读取 .skillshare/config.yaml
skillshare install -p
```

这使得记录下来的元数据/manifest 成为一份**可移植的 Skill 配置** —— 分享它即可在任何机器上复现相同的 Skill 集合：

```bash
# 新机器设置
skillshare install       # 从元数据重新拉取远程 Skill 和 tracked repo
skillshare sync          # 同步到 target

# 新团队成员入职
git clone github.com/team/project && cd project
skillshare install -p    # 安装 project 配置中的远程 Skill 和 agents
skillshare sync
```

标记为 `tracked: true` 的 Skill 会以完整 git 历史克隆（与 `--track` 相同），因此 `skillshare update` 能正常工作。磁盘上已存在的 Skill 会被跳过，除非项目的固定版本已更改，或 tracked repo 的文件夹[没有 `.git`](/docs/understand/tracked-repositories#files-without-git)。即使如此，你编辑过的 Skill、含有你自己 commit 的仓库，以及没有安装记录的文件夹（例如你自己编写的 Skill）也只有加上 `--force` 才会被替换，参见[锁定文件](/docs/understand/project-skills#lockfile)。在项目中，队友在 config 里移动过的 Skill 不会重新安装，[你本机的副本会跟着移动](/docs/understand/project-skills#teammate-moves)。当 tracked repo 目录被 gitignore 掉、克隆后本地缺失时，这就是恢复用的命令。 使用 `--json` 时，即使项目锁定文件指向不同的 commit，也会跳过现有副本；加上 `--force` 才会更新到该固定版本。移动过的 Skill 列在 `moved` 中，同时也会出现在 `skills`、`skipped` 或 `failed` 之一；如果移动改变了 Skill 的启用状态，会在 `warnings` 中说明。

### 已记录的 agents {#recorded-agents}

在 global mode 中，你安装的 agents 和 tracked agent repo 会记录在 agents source（默认为 `~/.config/skillshare/agents/`）的 `.metadata.json` 中，`skillshare install -g` 会从记录的来源和分支安装其中缺少的项目。它不会替换已有的文件或文件夹。手动删除的 agent 会被装回来；要彻底移除，请执行 `skillshare uninstall agents <name> -g`，文件已经不在时也可以使用。

用旧版本安装的 tracked agent repo 还没有记录。下次执行 `skillshare update agents --all -g` 或 `skillshare install -g` 时会补上，但从子文件夹安装的 repo 除外：重新安装一次即可记录。

无法安装的 agent 会列出来，使用 `--json` 时在 `failed` 中。没有记录任何 Skill 且记录的 agents 一个都不在时，或所有 Skill 都失败时，命令以非零状态退出。

这个文件到了另一台机器，记录才能在那里使用。`skillshare push` 和 `pull` 默认只携带 skills source；要一并携带，请把 [`git_root`](/docs/reference/targets/configuration#git-root) 设为 `agents` 或 `root`。Project 则在 `config.yaml` 中列出它的 agents：参见[与团队共享 project agents](/docs/understand/agents#share-project-agents)。单个 agent 的来源会按你输入的内容原样记录，和 skill 一样，因为更新时要用到：私有仓库请使用 SSH 或[环境变量](#private-repositories)，不要把 token 写在 URL 里。

无法安装的 Skill（例如来源无法连接）会保留在项目配置或全局记录中，因此再次运行 `skillshare install` 会重试。之后安装或移动其他 Skill 时，不会将它移除。在全局模式下，在审计提示中拒绝的 Skill 会失去记录；按 Esc 或 Ctrl-C 离开提示则会保留。如果来源已不存在，不想再安装该 Skill，请运行 [`skillshare uninstall <name>`](./uninstall.md#skills-without-a-folder)。

:::tip push/pull 与 install from config 的区别
`push`/`pull` 通过 git 同步实际的 Skill **文件**。`install` from config 则从 **source URL** 重新下载。两者是互补的 —— 具体该用哪个，参见 [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync#alternative-install-from-config)。
:::

使用不带参数的 install 时，`--name`、`--into`、`--track`、`--skill`、`--exclude`、`--all`、`--yes` 和 `--update` 不受支持（它们需要 source 参数）。`--dry-run`、`--force`、`--skip-audit` 以及阈值覆盖项（`--audit-threshold` / `--threshold` / `-T`）可以正常使用。在项目中，`--dry-run` 不会 fetch：tracked 仓库或有自己的 `.git` 的 skill 有本地 commit 时，只会警告移动到锁定的 commit 可能被拒绝。

### CI 中的 frozen 安装 {#frozen-install}

与 `-p` 一起使用时，`--frozen` 会把不带参数的 install 变成对 `.skillshare/skills.lock.json` 的校验，并且不会写入锁定文件或 `config.yaml`。当 `config.yaml` 中的远程 Skill 出现以下任一情况时，命令以退出码 1 失败：

- 没有锁定条目，或条目是针对其他 source 创建的；
- 条目没有完整的 commit SHA，因此无法校验；
- 安装在其他 commit 上。`--frozen` 不会移动已安装的副本，请运行 `skillshare install -p` 使其回到锁定的 commit；
- 与一个没有安装记录的文件夹同名，例如你自己编写的 Skill。请给文件夹改名，或运行 `skillshare install -p --force` 替换它。如果跟踪的仓库缺少 `.git`，即使没有 `.metadata.json`，`install -p` 也会将文件与锁定的提交进行比对。一致时只恢复 `.git`，不一致时即使使用 `--force` 也会保留原文件夹。
- 有本地改动：文件与锁定的 `tree_hash` 或安装时的内容不同，或 tracked 仓库的 checkout 中有未提交的改动。

不可信的锁定文件会在安装任何内容之前失败。只有缺失的 Skill 会按锁定的 commit 安装（照常执行 audit），因此全新的 CI checkout 也能通过。使用本地路径 source 的 Skill 不会被锁定，输出中会如实标明；如果无法安装，命令同样以退出码 1 失败，并与锁定不一致分开报告。

如果 `config.yaml` 没有 `skills:` 列表，但本地安装记录中有尚未安装的远程 skill，`install -p` 会把列表写回（请提交），而 `--frozen` 会失败。

Tracked agent repo 以同样的方式对照 `.skillshare/agents.lock.json` 检查：每个都必须位于锁定的 commit，且没有未提交的改动。已经存在的 agent 文件不做检查，因为 project 自己的 commit 已经说明了它是哪个版本。缺少的 agents 会按锁定的 commit 安装。

```bash
skillshare install -p --frozen
skillshare check -p --exit-code
```

第一条命令在锁定文件与 config 不一致时让任务失败；第二条命令在 upstream 已有锁定文件中尚未包含的 commit 时让任务失败。`--frozen` 不能与 source 参数、`--dry-run` 或 `--force` 同时使用；项目没有 `.skillshare/config.yaml` 时它会失败，而不会创建。它仅适用于 project 模式（使用 `-p`，或在项目内运行；global 模式没有锁定文件）。它不会自动开启。

使用 `--json` 时，不一致或安装失败的 Skill 也会列在 `failed` 中，且 `frozen` 数组会为每个 Skill 列出 `{name, status, commit}`，也会为每个 agent 列出（带 `"kind": "agent"`）。`status` 取值为 `match`、`local`、`not_locked`、`source_differs`、`no_commit`、`commit_differs`、`tree_differs` 或 `install_failed`。

## Project Mode

将 Skill 安装到 project 的 `.skillshare/skills/` 目录中：

```bash
# 将一个 Skill 安装到 project 中
skillshare install anthropics/skills/skills/pdf -p

# 安装到 project 内的子目录中
skillshare install anthropics/skills -s pdf --into tools -p
# → .skillshare/skills/tools/pdf/

# 从配置安装所有远程 Skill（用于新团队成员）
skillshare install -p
```

:::caution 不要把 project 根目录安装进它自身
在 project mode 下，如果安装的本地路径解析后指向 project 根目录（例如 `skillshare install ./ -p`），该操作会被拒绝 —— 把根目录复制进它自己的 `.skillshare/skills/` 子树会导致递归进入目标目录。请改为指向具体的 Skill 子目录：

```bash
skillshare install ./my-skill -p
```

这个防护同时适用于 CLI 和 Web UI（[`skillshare ui`](./ui.md)）。
:::

### 两者的区别

| | Global | Project (`-p`) |
|---|---|---|
| Destination | `~/.config/skillshare/skills/` | `.skillshare/skills/` |
| `--track` | 支持 | 支持 |
| Config update | 自动协调 `config.yaml` 中的 `skills:` | 自动协调 `.skillshare/config.yaml` 中的 `skills:` |
| No-arg install | 安装配置中列出的所有 Skill | 安装配置中列出的所有 Skill |

从另一个 source 或分支重新安装同一个 Skill 时（卸载之后，或用 `--force` 覆盖现有副本），它在 `.skillshare/config.yaml` 中的条目和 `skills.lock.json` 中的 pin 会被替换，队友因此会从新的 source 安装。其他条目不会被这台机器的安装记录改写。

会更改 project 中已安装 skill 或 agent 的命令会轮流执行：`install -p`、`update`、`uninstall`、`move`、`link`、`unlink`、`trash restore`、从 `search` 安装、plugin bundle，以及 dashboard 中的相同操作。前提是每次运行都使用同一个状态目录（`XDG_STATE_HOME`），并且在 macOS 上 project 路径的大小写写法一致。其中一个正在运行时，另一个最多等待一分钟（dashboard 为 10 秒）；若对方仍未完成，它会停止，不做任何更改，并显示 `another skillshare process is still changing this project; retry when it finishes`。（`plugin update --all` 会先更新原生 plugin，只有 bundle 需要等待。）停在提示处的命令也会占用该 project，因此请回答或取消提示，让另一个继续。只有当 `.skillshare/config.yaml` 不存在且被 Git 忽略（`init -p --config local`）时，`--dry-run` 才会等待，因为此时它会写入新的文件。如果无法使用状态目录（无法写入，例如没有主目录的 CI 用户；或不是绝对路径），命令会直接进行、不会等待，并显示警告（使用 `--json` 时，`install` 放在 `warnings` 中，其他命令输出到 stderr；dashboard 写入自己的日志，回收站界面则不显示）：在这种环境中请一次只运行一个命令。

**Project mode 下的 tracked repo** 与 global 模式工作方式相同 —— 仓库会保留 `.git` 克隆下来，并添加到 `.skillshare/.gitignore` 中（该文件默认还会忽略 `.skillshare/logs/`、`.skillshare/trash/`、`.skillshare/backups/` 和 `.metadata.json` 文件）。`tracked: true` 标记会自动记录到 `.skillshare/config.yaml` 中：

```bash
skillshare install github.com/team/skills --track -p
skillshare sync
```

完整指南参见 [Project Setup](/docs/how-to/sharing/project-setup)。

## 选项

| Flag | Short | Description |
|------|-------|-------------|
| `--name <name>` | | 当只安装了恰好一个 Skill 时，覆盖安装后的名称 |
| `--into <dir>` | | 安装到子目录中（例如 `--into frontend` 或 `--into frontend/react`） |
| `--force` | `-f` | 覆盖已存在的 Skill；跳过 audit 发现项拦截（扫描失败除外）和跨路径重复检测。新版本安装失败或被拦截时，已安装的 Skill 保持不变。如果 Skill 的文件夹中包含另一个单独安装的 Skill，则不会替换它 |
| `--update` | `-u` | 如果已存在则更新（git pull 或重新安装） |
| `--branch <ref>` | `-b` | 要安装的 git branch、tag 或 commit SHA（默认：远程默认分支） |
| `--track` | `-t` | 为 tracked repo 保留 `.git`。不能与 `--all`、`--yes`、`--skill` 或 `--agent` 同时使用。 |
| `--kind <skill\|agent>` | | 限制只安装某一种资源类型 |
| `--agent <names>` | `-a` | 从仓库或本地文件夹中选择指定的 agent（逗号分隔） |
| `--skill` | `-s` | 从多 Skill 仓库或本地文件夹中选择指定的 Skill（逗号分隔；支持像 `core-*` 这样的 glob 模式，以及像 `skills/pdf` 这样相对于来源的路径）。不能与 `--all` 或 `--yes` 同时使用。 |
| `--exclude` | | 安装时跳过特定的 Skill（逗号分隔；支持像 `test-*` 这样的 glob 模式） |
| `--all` | | 不经选择提示安装所有发现的 Skill |
| `--yes` | `-y` | 自动接受所有提示（对 CI/CD 友好）。在终端中仍会询问 audit findings |
| `--skip-audit` | | 为本次安装跳过安全扫描 |
| `--audit-threshold <t>`, `--threshold <t>` | `-T` | 覆盖本次命令的 audit 拦截阈值（`critical\|high\|medium\|low\|info`；简写：`c\|h\|m\|l\|i`，另有 `crit`、`med`） |
| `--audit-verbose` | | 显示每个 Skill 的完整 audit 发现（默认：精简摘要） |
| `--project` | `-p` | 安装到 project 的 `.skillshare/skills/` |
| `--global` | `-g` | 安装到 global 的 `~/.config/skillshare/skills/` |
| `--dry-run` | `-n` | 仅预览 |
| `--frozen` | | 与 `-p` 一起使用，且不带 source 参数。任一远程 Skill 与 `.skillshare/skills.lock.json` 不一致，或任一 tracked agent repo 与 `.skillshare/agents.lock.json` 不一致时失败，且不会写入这两个锁定文件（见[CI 中的 frozen 安装](#frozen-install)） |
| `--from-command <command>` | | 运行 CLI 的安装命令来安装它附带的 skill，更新时会再运行一次（[CLI 附带的 skill](#cli-skills)）。用来代替 source 参数 |
| `--json` | | 以非交互式 JSON 输出；未指定 `--skill`/`--agent` 过滤条件时全选。覆盖已有 skill 或 agent 需要 `--force`；安全审计拦截仍然生效 |

## JSON 输出

```bash
skillshare install anthropics/skills --json
```

仅使用 JSON 输出会保留已有的 skill 和 agent。覆盖时请显式添加 `--force`。`skipped` 数组报告因重复检查而跳过的名称；其他冲突会返回 `error` 或列在 `failed` 中。`skills` 数组仅包含已安装的名称。找不到也无法创建项目时（例如在没有项目的文件夹中运行 `install -p --dry-run`），只输出 `{"error": "..."}`。

对明确指定、非跟踪的 skill 来源，加上 `--dry-run --json` 可取得 `planned` 数组，包含 `{name, path}`，不会安装。对于 Git 来源，dry-run 输出还会包含 `clone_url`（解析后的 Git 克隆 URL），以及在解析到分支或 ref 时包含 `branch`。名称是 CLI 的安装名称；Git 路径相对于仓库根目录（包含选取的子目录），本地 skill 使用 `.`，用 `--skill` 选取时则是它在文件夹中的路径。会安装的 agent 也会列出，并带有 `"kind": "agent"`。列表遵循发现、`.skillignore` 和选择规则；JSON 模式未指定筛选条件时会全选。`skills` 仍只报告已安装名称，在 dry-run 中保持空数组。发现后没有选中的 skill 时返回 `planned: []`；跟踪与配置文件安装不提供此字段。 现有目标和跨路径的重复安装不会阻止此只读预览。

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "skills": ["pdf", "commit", "review"],
  "skipped": [],
  "failed": [],
  "duration": "2.345s"
}
```

使用 `--into` 时，输出中会包含 `into` 字段：

```bash
skillshare install anthropics/skills --json --into frontend
```

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "into": "frontend",
  "skills": ["pdf", "commit"],
  "skipped": [],
  "failed": [],
  "duration": "1.890s"
}
```

对于仅安装 agent 的情况，JSON 输出仍然使用 `skills` 数组来报告已安装的名称：

```bash
skillshare install github.com/user/agents --kind agent --json
```

```json
{
  "source": "github.com/user/agents",
  "tracked": false,
  "dry_run": false,
  "skills": ["reviewer", "tutor"],
  "skipped": [],
  "failed": [],
  "duration": "1.234s"
}
```

整个安装失败时，例如 tracked 仓库、单个 skill，或来源或 config 中的所有 skill 都被安全审计拦截，命令以非零状态退出，`error` 字段列出每个失败的 skill 及原因。只有部分 skill 失败时，它们会列在 `failed` 中，命令以 0 退出。但如果某个 skill 的 `group` 无法容纳它（group 是一个 skill、位于某个 skill 内、是一个文件，或位于 tracked 仓库内），从 config 安装会以非零状态退出，使用 `--dry-run` 时或其他 skill 已安装成功时也一样。从来源安装时若执行被中断或无法保存记录，`failed` 也会列出还没处理到的 skill，命令以非零状态退出。只要有任何所选 agent 安装失败，命令就以非零状态退出，`error` 字段列出每个失败的 agent，即使 skill 已安装成功。要在有审计发现的情况下仍然安装，请加上 `--force`。 使用 `--frozen` 时，只要有一个不一致或安装失败就以退出码 1 结束，且即使其他 Skill 一致，该 Skill 也会列在 `failed` 中。

```json
{
  "source": "github.com/user/evil-skills",
  "tracked": true,
  "dry_run": false,
  "skills": [],
  "skipped": [],
  "failed": [],
  "duration": "0.412s",
  "error": "blocked by security audit (use --force to override)"
}
```

## 重复检测

skillshare 会自动检测你是否正在安装某个已经存在的内容：

### 同仓库重装

如果某个 Skill 已存在，且是从**同一个仓库**安装的，skillshare 会跳过它并给出警告，而不是直接失败：

```bash
skillshare install anthropics/skills/skills/pdf
# ✓ Installed pdf

skillshare install anthropics/skills/skills/pdf
# ⊘ pdf — already installed from same repo
```

使用 `--update` 刷新，或使用 `--force` 覆盖。

对于从 Git 或本地路径单独安装且已记录文件哈希值的技能，`install --update` 会检查本地修改、新增和删除的文件，`--dry-run` 也会检查。使用 `--force` 丢弃更改前，请先另存文件。

对于 skill，`--update` 只会刷新从该 source 安装的内容。如果要写入的文件夹（例如通过 `--name` 指定）里是你自己编写的 skill，或来自其他 source 的 skill，安装会失败；加上 `--force` 才会覆盖。如果含有多个 skill 的文件夹里添加过其他内容，只有不带 `--update` 的 `--force` 才会替换整个文件夹。

只有同一个仓库中的同一个 Skill 会被跳过。如果同一个仓库的另一个 Skill（例如通过 `--name`）要使用同一个文件夹，安装会像[下文](#conflict-with-different-repo)所述那样以冲突失败。

对检出分支与所记录分支不同的 tracked repo 使用 `--update` 时，会像 [`update`](./update.md#处理冲突) 一样拒绝拉取。

对位于[被跟随的 source link](../targets/configuration.md#follow_source_links)背后的 tracked repo 使用 `--update` 时，如果该 checkout 存在未提交的修改，会拒绝拉取。请先 commit 或 stash。

### 跨路径重复

如果某个仓库已经安装在某个位置，而你尝试将它安装到**另一个不同**的位置，skillshare 会阻止该操作：

```bash
# 首次安装（安装到子目录）
skillshare install runkids/feature-radar --into feature-radar

# 之后，忘记了第一次安装
skillshare install runkids/feature-radar
# ✗ this repo is already installed at skills/feature-radar/scan (and 2 more)
#   Use 'skillshare update' to refresh, or reinstall with --force to allow duplicates
```

这可以防止跨不同路径出现意外的重复安装。如果确实需要，可使用 `--force` 主动允许。

### 与不同仓库冲突 {#conflict-with-different-repo}

如果目标目录已存在，但它是从**不同**的仓库安装的，错误信息会包含原始 source：

```bash
skillshare install owner/repo-b --name my-skill
# ✗ my-skill already exists (installed from https://github.com/owner/repo-a.git). To overwrite, run the same install again with --force ("Force overwrite" in the dashboard). --force replaces everything the install selects and accepts its audit findings; to replace only one, select it with -s <name> instead of --all or --yes.
```

保留 `--name`、`--into` 等其他选项，加上 `--force` 重新运行同一条命令。`--force` 会应用于该命令选中的所有内容，并接受它们的 audit 发现项。如果只想替换部分 skill，请用 `--skill` 代替 `--all` 或 `--yes`。`--json` 在未指定名称时也会选中全部内容。使用 `--track` 时，始终替换整个仓库。

如果该名称是一个存放其他 skill 的文件夹，`--force` 会删除整个文件夹和其中所有 skill。请改用其他名称（`--name`）或其他文件夹（`--into`）安装。

### 没有安装记录的文件夹 {#folder-without-an-install-record}

文件夹可能缺少安装记录，例如保存记录时磁盘已满。再运行一次同样的安装即可：如果文件夹的内容和要安装的 skill 完全相同，就只补上记录，文件夹保持原样。只要有任何不同（系统自动加入的文件除外，例如 `.DS_Store`），文件夹会保留，安装则报告它已存在。

## 常见场景

**默认安装名称：** 通常使用 Skill 的目录名。如果目录名是通用的 `skill` 或 `skills`，则改用 `SKILL.md` frontmatter 中有效的 `name`，转换为小写并将空白转换为连字符（例如 `MinerU Document Extractor` → `mineru-document-extractor`）。名称缺失、无效或与其他 Skill 名称冲突时保留目录名。`--name` 可覆盖此默认值。更新保留现有安装名称，`--track` 的仓库命名方式不变。

**使用自定义名称安装：**
```bash
skillshare install google-gemini/gemini-cli/.../skill-creator --name my-creator
# Installed as: ~/.config/skillshare/skills/my-creator/
```

`--name` 仅在安装解析为单个 Skill 时有效。
在 `--track` 模式下，自定义名称会作为 tracked repo 目录存储（自动加上 `_` 前缀），且不能包含路径分隔符或 `..`。
`--track` 也接受本地路径，前提是该路径是 git 仓库的根目录（会像 `file:///path` 一样被 clone）；其他本地文件夹请不要加 `--track` 安装。使用 `--track --force` 时，只有在新的 clone 成功后才会替换现有的 tracked repo，因此重新安装失败时旧的 repo 会保留；若本地来源（路径或 `file://` URL）就是该 tracked repo 或位于其中，会被拒绝。从子目录安装的 tracked repo 只包含该子目录；跟踪同一仓库的另一个子目录会被拒绝，而不是当作已安装而跳过（参见 [Tracked Repositories](../../understand/tracked-repositories.md#installing-a-tracked-repo)）。

```bash
# ✅ 单个 Skill（可行）
skillshare install comeonzhj/Auto-Redbook-Skills --name haha

# ❌ 发现多个 Skill（报错）
skillshare install anthropics/skills --name my-skill
```

**强制覆盖已存在的：**
```bash
skillshare install ~/my-skill --force
```

**更新已存在的 Skill：**
```bash
# 按 Skill 名称（使用存储的 source）
skillshare install pdf --update

# 按路径（位于文件夹中的 skill）
skillshare install tools/docx --update

# 按 source URL
skillshare install anthropics/skills/skills/pdf --update
```

在项目模式下，若相对路径和绝对路径指向同一本地来源，`--update` 会保留安装时的别名。请保持 `--into` 目录不变。

使用 `--update` 时，已安装 skill 的路径优先于形式相同的 GitHub 简写 `owner/repo`。要从该仓库安装，请使用完整 URL，或加上 `--skill` 或 `--track`。

**安装到子目录：**
```bash
# 按类别组织
skillshare install ~/my-skill --into frontend
# → ~/.config/skillshare/skills/frontend/my-skill/

# 多级嵌套
skillshare install anthropics/skills -s pdf --into frontend/react
# → ~/.config/skillshare/skills/frontend/react/pdf/

# sync 之后，target 中会显示扁平名称：frontend__my-skill、frontend__react__pdf
```

文件夹组织策略参见 [Organizing Skills](/docs/how-to/daily-tasks/organizing-skills)。

**从指定分支安装：**
```bash
# 从某个分支进行常规安装
skillshare install github.com/team/skills --branch develop --all

# 跟踪某个特定分支
skillshare install github.com/team/skills --track --branch frontend

# 同一个仓库、不同分支（用 --name 避免冲突）
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

**固定到 tag 或 commit SHA（可复现的安装）：**
```bash
# 固定到某个 release tag
skillshare install github.com/team/skills --branch v1.2.0 --all

# 固定到确切的 commit（完整或缩写 SHA）
skillshare install github.com/team/skills --branch 8f14e45fceea167a5a36dedd4bea2543ce848564 --all
```

网页 URL 也能以同样方式固定：`skillshare install github.com/team/skills/tree/v1.2.0/skills/foo` 会从 tag `v1.2.0` 安装。GitLab（`-/tree/<ref>/`）与 Bitbucket（`src/<ref>/`）的 URL 同样适用。包含 `/` 的分支名称（例如 `tree/feature/x/skills/foo`）会与远程的分支和 tag 进行比对。远程已不存在的 ref（例如分支改名为 `main` 后的 `tree/master/`）会让安装失败，而不会回退到默认分支。GitHub 用来表示默认分支的 `tree/HEAD/` 链接会从远程的默认分支安装。明确指定的 `--branch` 会覆盖 URL 中的 ref。

在项目中你通常不需要这样做：`.skillshare/skills.lock.json` 已经把每个远程 Skill 固定到了其安装时所在的 commit，`skillshare update` 会移动这个固定点。参见[锁定文件](/docs/understand/project-skills#lockfile)。

固定的 ref 会保存在 Skill 元数据中，因此 `skillshare update` 会重新安装同一版本，`skillshare check` 对 SHA 固定会直接报告为最新，不会连接远程。`--track` 必须是分支：tag 或 commit SHA 会让克隆处于 detached 状态，`skillshare update` 没有可以 pull 的内容，因此安装会被拒绝。

**安装团队仓库（tracked）：**
```bash
skillshare install addyosmani/web-quality-skills --track --name team-skills
```

```text
$ skillshare install addyosmani/web-quality-skills --track --name team-skills
✓ Source    github.com/addyosmani/web-quality-skills
  Found     6 skills
  Skills    accessibility, best-practices, core-web-vitals, performance, seo, web-quality-audit
! Audit     63 findings: HIGH=1, MEDIUM=1, LOW=60, INFO=1 — findings detected, but none at/above block threshold (CRITICAL) · risk CRITICAL (100/100)
✓ Install   _team-skills → ~/.config/skillshare/skills/_team-skills · 1.9s

Next
  skillshare sync                 link them into your targets
  skillshare update _team-skills  update this repo later
```

## 私有仓库 {#private-repositories}

### SSH（推荐）

SSH 是最简单的方式 —— 如果你的 SSH key 已经配置好，直接就能用：

```bash
skillshare install git@github.com:org/private-skills.git --track
skillshare install git@gitlab.com:org/skills.git --track
skillshare install git@bitbucket.org:team/skills.git --track
skillshare install git@ssh.dev.azure.com:v3/org/project/skills --track

# 带子目录
skillshare install git@github.com:org/skills.git//frontend-react
```

### 使用 Token 的 HTTPS

设置相应的环境变量并使用普通的 HTTPS URL。skillshare 会自动检测该 token 并在克隆时注入：

```bash
export GITHUB_TOKEN=ghp_your_token
skillshare install https://github.com/org/private-skills.git --track
```

| Platform | Env Var | Token Type |
|----------|---------|------------|
| `github.com` | `GITHUB_TOKEN` | Personal access token（`repo` scope） |
| `gitlab.com` | `GITLAB_TOKEN` | Personal access 或 CI job token |
| Bitbucket | `BITBUCKET_TOKEN` | Repository token，或 app password（配合 `BITBUCKET_USERNAME`） |
| Azure DevOps | `AZURE_DEVOPS_TOKEN` | Personal Access Token（Code: Read scope） |
| Any host | `SKILLSHARE_GIT_TOKEN` | 通用兜底方案 |

平台令牌仅发送到使用 HTTPS 默认端口（或 443）的 `github.com`、`gitlab.com`、`bitbucket.org`、`dev.azure.com`、`*.visualstudio.com`、`gitea.com` 和 `cnb.cool`。自建 Gitea/CNB 即使名称包含平台名，也必须在 `gitea_hosts`/`cnb_hosts` 中配置准确主机名。自建 GitHub/GitLab 等主机应使用按主机配置的 Git credential helper，或仅为目标调用设置 `SKILLSHARE_GIT_TOKEN`。此通用回退可发送给**任何 HTTPS 来源**；类似平台的名称不会授权发送平台令牌。

平台专属变量的优先级高于 `SKILLSHARE_GIT_TOKEN`。

token 通过限定于 URL 主机和端口的 credential helper 传给 git，因此不会出现在 `ps` 输出等进程参数中。token 作用于某个主机和端口期间，git 不会向你自己的 credential helper 或钥匙串查询该地址，也不会在其中存储任何内容。

不要把 token 写在 URL 里。项目的 `config.yaml` 和 `skills.lock.json`，以及 [`hub index`](./hub.md) 生成的索引，都不会写入来源 URL 的登录信息，因此队友需要自己有该仓库的访问权限。用登录信息安装的那台机器会保留它供更新使用：存在安装记录（`.metadata.json`），以及 tracked repo 的 clone 里；`skillshare push` 会携带 global 的记录。v0.38.10 及更早的版本也会把登录信息写进项目文件和索引。重新运行 `hub index` 即可得到干净的索引。更新和 `install -p` 不会改动项目中已含有登录信息的条目，因为队友可能靠它安装：[`skillshare doctor -p`](./doctor.md) 会列出这些条目。请从两个文件的 URL 中移除；已经提交的 token 请一并吊销。用它安装过的机器会继续使用它，直到你用不含登录信息的 URL，加上与原来相同的选项（例如 `--track`、`--into`）和 `--force`，重新安装一次；`--force` 会丢弃本地修改。

官方 token 文档：
- GitHub: [Managing your personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)
- GitLab: [Token overview](https://docs.gitlab.com/security/tokens/)
- Bitbucket: [Access tokens](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)
- Azure DevOps: [Use Personal Access Tokens](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

对于 Bitbucket app password，还需要设置你的用户名：

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### CI/CD 示例

**GitHub Actions:**

```yaml
- name: Install shared skills
  env:
    GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
  run: skillshare install https://github.com/org/skills.git --track
```

**GitLab CI:**

```yaml
install-skills:
  script:
    - skillshare install https://gitlab.com/org/skills.git --track
  variables:
    GITLAB_TOKEN: $CI_JOB_TOKEN
```

**Bitbucket Pipelines:**

```yaml
- step:
    name: Install shared skills
    script:
      - skillshare install https://bitbucket.org/team/skills.git --track
    env:
      BITBUCKET_USERNAME: $BITBUCKET_USERNAME   # for app passwords
      BITBUCKET_TOKEN: $BITBUCKET_TOKEN
```

**Azure Pipelines:**

```yaml
- script: skillshare install https://dev.azure.com/org/project/_git/skills --track
  env:
    AZURE_DEVOPS_TOKEN: $(System.AccessToken)
```

## 安全扫描

每个 Skill 在安装期间都会自动扫描安全威胁：

- 达到或超过拦截阈值的发现项会**阻止安装**。阈值取 `audit.block_threshold`，未设置时取 `audit.profile` 的级别，两者都没有则为 `CRITICAL`；项目中未设置的项沿用全局 config。在终端中会先询问你：参见 [交互式确认](#interactive-confirmation)
- 如果扫描无法运行（例如 `audit-rules.yaml` 含有无效的正则表达式），安装会被拦截并移除。`--force` 无法覆盖；请修正原因或使用 `--skip-audit`
- 较低级别的发现项会以警告形式显示，并附带风险评分上下文
- `audit.block_threshold` 只控制拦截级别；它**不会**禁用扫描本身
- 没有可以永久跳过 audit 的配置开关；需要时请对单条命令使用 `--skip-audit`
- 你可以通过 `--audit-threshold`、`--threshold` 或 `-T` 为单条命令覆盖阈值

阈值配置示例：

```yaml
audit:
  block_threshold: HIGH
```

```bash
# 被阻止 —— 检测到 critical 级别威胁
skillshare install evil-skill
# → Installation blocked at active threshold. Use --force to override.

# 尽管有警告，仍强制安装
skillshare install suspicious-skill --force

# 完全跳过扫描（请谨慎使用）
skillshare install suspicious-skill --skip-audit

# 按命令覆盖阈值（含义相同）
skillshare install suspicious-skill --audit-threshold high
skillshare install suspicious-skill --threshold high
skillshare install suspicious-skill -T h
```

使用 `--force` 覆盖由发现项造成的拦截判定，或使用 `--skip-audit` 完全绕过扫描。扫描细节参见 [audit](/docs/reference/commands/audit)。

### 交互式确认 {#interactive-confirmation}

在终端中，发现项达到阈值的 skill 或 agent 不会被直接拦截。`install` 会列出发现项并询问，默认是 **No**。这适用于 `--all` 或多 skill 安装中的每个 skill，也适用于根据配置进行的安装：

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Destructive command in a shell snippet (SKILL.md:12)
? Install anyway?   Yes   No
```

- **Yes** 会安装该 skill，并像 `--force` 一样把已接受的发现项记录在 `.metadata.json` 中，因此之后的 `skillshare update` 不会再因这些发现项而拦截
- **No** 会输出 `Cancelled. Nothing was installed.`，且不写入任何内容。已安装的 skill 保持不变。命令会将其报告为被安全 audit 拦截，并以非零代码退出

没有终端时，以及使用 `--json` 时，不会询问任何内容：安装会被拦截，命令像以前一样以非零代码退出。`--force` 和 `--skip-audit` 的含义不变。无法运行的扫描不会提供确认选项。`--yes` 只会选中所有 skill，不会回答这个询问。使用 `--track` 安装的 tracked repository 不会询问；除非使用 `--force`，否则仍会被拦截。移到锁定文件所固定提交的 checkout 也会以同样方式询问，但使用 `--frozen` 时永远不会询问。

安装判定使用的是**发现项严重级别 vs 阈值**。风险评分/标签仅作为上下文提供参考，本身并不会阻止安装。默认情况下，audit 发现项会以精简摘要形式显示（按严重级别和消息分组）。使用 `--audit-verbose` 可查看完整列表。

### Tracked Repo 的 Audit Gate（`--track`）

Tracked repo 使用相同的阈值模型，但扫描范围和失败处理更加严格：

- 首次 `--track` 安装会扫描**整个克隆下来的仓库**（而不仅仅是某一个 Skill 文件夹）
- 达到/超过阈值的发现项会阻止安装，除非使用了 `--force`
- 扫描无法运行时同样会阻止安装，即使使用了 `--force`
- 首次安装被阻止时，skillshare 会自动从 source 中移除已克隆的仓库
- 如果自动清理失败，install 会返回明确的错误，并提示你手动移除该路径

通过 install 更新 tracked repo（`skillshare install <repo> --track --update`）时，使用相同的隔离候选审计流程：

- 在临时 checkout 中拉取并审计，不修改正式 source 目录
- 拒绝候选或扫描出错时，正式 checkout 和 metadata 保持不变
- 通过审核后发布已审计的确切 commit，不再从上游拉取
- `--force` 可覆盖发现项，但不能覆盖扫描错误

### `--force` 与 `--skip-audit` 的区别

两者都能解除安装拦截，但作用方式不同：

| Flag | Audit execution | What happens |
|------|------------------|--------------|
| `--force` | audit 仍会运行 | 发现项仍会被生成/记录；即使达到阈值，安装也会继续 |
| `--skip-audit` | audit 会被跳过 | 本次安装不执行任何扫描 |

推荐用法：

- 当你仍然想看到发现项时，优先使用 `--force`。
- 只有在你确实有意要绕过扫描时，才使用 `--skip-audit`。
- 如果两者同时设置，实际上 `--skip-audit` 优先生效（会跳过扫描）。

## 排除 Skill {#excluding-skills}

### `--exclude` flag

从多 Skill 仓库安装时跳过特定的 Skill。同时支持精确名称和 **glob 模式**：

```bash
# 安装除特定 Skill 外的全部内容
skillshare install anthropics/skills --all --exclude cli-sentry,delayed-command

# 按 glob 模式排除
skillshare install anthropics/skills --all --exclude "test-*"

# 同样适用于 -y
skillshare install org/skills -y --exclude internal-tool

# 与 --skill 结合以实现精细控制
skillshare install org/skills -s pdf,commit,docs --exclude docs
```

当有 Skill 被排除时，会显示一条消息说明跳过了哪些内容：`Excluded 2 skills: cli-sentry, delayed-command`。

`--exclude` 只接受名称，不接受路径。如果有名为 `b[2]` 和 `b2` 的 skill，`--exclude "b[2]"` 只会跳过 `b[2]`：完全相同的名称优先于模式。

:::note 需要多 Skill Discovery
`--exclude` 仅在从包含多个 Skill 的**git 仓库**，或加了 `--skill` 的本地文件夹安装时生效。它可以与 `--all`、`--yes`、`--skill` 以及交互式选择模式配合使用。对于直接安装（整个安装的本地文件夹，或单 Skill 的 git URL），`--exclude` 不适用 —— 如果指定了它，会显示一条警告。
:::

### .skillignore {#skillignore}

仓库维护者可以在仓库根目录创建一个 `.skillignore` 文件，以在 discovery 中隐藏某些 Skill。从该仓库安装的用户将永远不会在选择提示中看到这些 Skill。

```text title=".skillignore"
# Internal tooling — not for public use
validation-scripts
scaffold-template

# Exclude all test/eval skills
prompt-eval-*

# Exclude an entire group directory
internal-tools
```

**真实案例** —— [`runkids/my-skills`](https://github.com/runkids/my-skills) 使用 `.skillignore` 来排除非 Skill 目录和内部工具：

```text title=".skillignore"
skillshare
feature-radar
```

结合 `--exclude`，用户可以进一步缩小选择范围：

```bash
skillshare install runkids/my-skills --exclude seo
```

**格式** —— 使用 [gitignore 语法](https://git-scm.com/docs/gitignore)：

| Pattern | Example | Behavior |
|---------|---------|----------|
| 精确名称 | `validation-scripts` | 匹配该路径下的一个 Skill |
| 分组匹配 | `feature-radar` | 匹配 `feature-radar/` 下的**所有** Skill |
| 精确路径 | `feature-radar/feature-radar` | 仅匹配该具体的 Skill |
| `*` 通配符 | `prompt-eval-*` | 匹配单个路径段（不跨越 `/`） |
| `**` | `**/temp` | 匹配任意目录深度 |
| `?` | `?.md` | 匹配单个字符 |
| `[abc]` | `[Tt]est` | 字符类 |
| `!pattern` | `!important` | 取反 —— 取消忽略之前已匹配的 Skill |
| `/pattern` | `/root-only` | 锚定到 `.skillignore` 所在位置 |
| `pattern/` | `build/` | 仅匹配目录 |
| `\#`、`\!` | `\#file` | 转义字面字符 |

以 `#` 开头的行是注释。空行会被忽略。

**推荐使用场景：**
- 发布一个多 Skill 仓库，同时隐藏内部工具或开发中的 Skill
- 使用带有分组 Skill 目录的 monorepo，排除整个分组（例如 `internal-tools`）
- 在维护者层面强制执行可见性规则，使所有安装者都无法发现某些 Skill

**不适合的场景：**
- 直接的本地路径安装（这类安装会跳过 discovery）
- 单 Skill 的直接安装（与 `--exclude` 类似，对直接安装路径无效）

`.skillignore` 是在 git 仓库 discovery 期间生效的，因此它会影响所有基于 discovery 的安装路径：`--all`、`--skill`、`--yes` 以及交互式选择。它**不会**应用于直接的本地路径安装（这类安装完全跳过 discovery）。

:::tip .skillignore 的作用范围
**仓库级** `.skillignore`（位于仓库根目录）控制用户从你的仓库安装时能发现哪些 Skill。安装完成后，tracked repo 会保留其 `.skillignore` —— `doctor`、`status`、`list`、`sync`、`audit`、`diff` 和 `check` 也都会遵循它。

**Source 根级** `.skillignore`（`~/.config/skillshare/skills/.skillignore`）全局适用于所有 Skill —— 无论是否 tracked。可用它来临时屏蔽某些 Skill 或排除某些模式（例如 `draft-*`），而无需卸载它们。
:::

### `.skillignore` 与 `--exclude` 的区别

| | `.skillignore` | `--exclude` |
|---|---|---|
| **由谁控制** | 仓库维护者 | 安装用户 |
| **存放位置** | 仓库根目录下的 `.skillignore` | CLI flag |
| **生效时机** | Discovery 期间（选择之前） | Discovery 之后（提示之前） |
| **作用范围** | 所有从该仓库安装的用户 | 仅本次安装 |
| **要求** | 包含多个 Skill 的 git 仓库，或使用 `-s` 的本地文件夹 | 包含多个 Skill 的 git 仓库，或使用 `-s` 的本地文件夹 |

## Agent 支持

安装某个仓库时，skillshare 会自动检测与 Skill 并存的 agent（独立的 `.md` 文件）：

- 如果仓库包含 `agents/` 目录，其中的 `.md` 文件会被作为 agent 候选项发现
- 如果仓库同时包含 `skills/` 和 `agents/`，两者都会被安装
- 如果仓库根目录只有散落的 `.md` 文件（没有 `SKILL.md`），它们会被当作 agent 处理

### 显式 agent flag

```bash
# 仅安装某个仓库中的 agent
skillshare install github.com/user/repo --kind agent

# 按名称安装特定 agent（-a 简写）
skillshare install github.com/user/repo -a tutor,reviewer

# 通过文件路径安装单个 agent
skillshare install github.com/user/repo/agents/tutor.md

# 与 project mode 结合使用
skillshare install github.com/user/repo --kind agent -p
```

`-a <name>` flag 是 agent 版本的 `-s <name>`（用于 Skill）。Agent 会被安装到 `~/.config/skillshare/agents/`（global）或 `.skillshare/agents/`（project）。完整概念参见 [Agents](/docs/understand/agents)。

指向单个 agent 文件的路径只会安装该 agent，记录的 source 与 `-a` 相同，之后的更新会读取文件所在的目录。这种写法不能与 `--track` 一起使用。

对本地文件夹，只要说明要取什么，也会用同样的方式搜索：加上 `-s <names>`、`-a <names>` 或 `--kind agent`，就只安装这些内容。都不加时，整个文件夹会作为一个 Skill 安装，加 `--all` 也一样。若要跟踪本地 git 仓库中的 agent，请先 commit，再对仓库的根目录使用 `--track --kind agent`；没有 agent 的仓库会被拒绝。

### 在混合仓库中区分 Skill 与 Agent 的范围

当一个仓库同时包含 Skill 和 Agent 时，过滤条件会精确控制安装哪些内容：

| Flags | What gets installed |
|-------|---------------------|
| _（无）_ | 所有 Skill 和所有 Agent |
| `--all` / `--yes` | 所有 Skill 和所有 Agent |
| `-s <names>` | 仅指定的 Skill —— **不含 Agent** |
| `-s <names> -a <names>` | 指定的 Skill 和指定的 Agent |
| `-a <names>` | 仅指定的 Agent |
| `--kind agent` | 仅 Agent —— **不含 Skill** |

```bash
# 从混合仓库中只安装一个 Skill —— 不会带入 Agent
skillshare install github.com/user/repo -s pdf

# 同时安装一个 Skill 和一个 Agent
skillshare install github.com/user/repo -s pdf -a tutor
```

未知的 `-a` 名称会在任何 Skill 被安装之前，让整个命令直接失败 —— 因此自动化流程永远不会看到一次半完成的安装。

## 安装之后

务必执行 sync 以分发到各个 target：

```bash
skillshare install anthropics/skills/skills/pdf
skillshare sync  # ← 别忘了这一步！
```

## 另请参阅

- [list](/docs/reference/commands/list) — 查看已安装的 Skill
- [update](/docs/reference/commands/update) — 更新 Skill 或 tracked repo
- [upgrade](/docs/reference/commands/upgrade) — 升级 CLI 和内置 Skill
- [uninstall](/docs/reference/commands/uninstall) — 移除 Skill
- [sync](/docs/reference/commands/sync) — 将 Skill 同步到 target
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) — 使用 tracked repo 进行组织级共享
