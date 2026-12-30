---
sidebar_position: 7
---

# Project Skills

在项目级别运行 skillshare —— 通过 git 共享的、限定于单个仓库的 Skills。

:::tip 什么时候需要用到这个？
当团队需要仓库专属的 AI 指令(编码规范、部署指南、API 约定),而这些内容不应该放在你的个人全局 Skill 集合中时,使用 Project Skills。
:::

## 使用场景

| 场景 | 示例 |
|----------|---------|
| **Monorepo 上手** | 新开发者克隆仓库,运行 `skillshare install -p && skillshare sync` —— 立即获得项目上下文 |
| **API 约定** | 将 API 风格指南嵌入为 Skill,让每个 AI 助手都遵循团队约定 |
| **领域专属上下文** | 带有监管规则的金融应用,带有合规指南的医疗应用 |
| **项目工具** | 特定于该仓库的 CI/CD 部署知识、测试模式、迁移脚本 |
| **加速上手** | "这里的 auth 是怎么工作的?" —— AI 已经从已提交的 project skills 中知道答案 |
| **开源项目** | 维护者提交 `.skillshare/`,让贡献者在克隆时获得项目专属的 AI 上下文 |
| **社区 Skill 策展** | 仓库 `config.yaml` 的 `skills:` 部分作为一份策展过的 Skill 清单——任何人都可以 `install -p` 来获得相同的配置 |

---

## 概览

```mermaid
flowchart TD
    SRC["`.skillshare/skills/
(project source — committed to git)

my-skill/ &nbsp; remote-skill/`"]
    CLAUDE[".claude/skills"]
    CURSOR[".cursor/skills"]
    CUSTOM["custom/skills"]

    SRC -->|sync| CLAUDE
    SRC -->|sync| CURSOR
    SRC -->|sync| CUSTOM
```

---

## 自动检测

当当前目录存在 `.skillshare/config.yaml` 时,skillshare 会自动进入 Project mode:

```bash
cd my-project/           # Has .skillshare/config.yaml
skillshare sync          # → Project mode (auto-detected)
skillshare status        # → Project mode (auto-detected)
```

:::tip 零配置
只需 `cd` 进入任何带有 `.skillshare/` 的项目——skillshare 会自动检测到它。无需 flag、无需环境变量、无需配置。
:::

要强制指定某种模式:

```bash
skillshare sync -p       # Force project mode
skillshare sync -g       # Force global mode
```

---

## Global vs Project

| | Global Mode | Project Mode |
|---|---|---|
| **Source** | `~/.config/skillshare/skills/` | `.skillshare/skills/`(项目根目录) |
| **Config** | `~/.config/skillshare/config.yaml` | `.skillshare/config.yaml` |
| **Targets** | 系统级的 AI CLI 目录 | 逐项目的目录 |
| **Sync mode** | Merge、copy 或 symlink(按 Target) | Merge、copy 或 symlink(按 Target,默认为 merge) |
| **Tracked repos** | 支持(`--track`) | 支持(`--track -p`) |
| **Git integration** | 可选(`push`/`pull`) | Skills 直接提交到项目仓库 |
| **Scope** | 机器上的所有项目 | 单一仓库 |

可以通过 [`skillshare project add`](/docs/reference/commands/project) 或仪表板 **Projects** 页面添加个人项目文件夹。它们保存在 global 配置的 [`projects`](/docs/reference/targets/configuration#projects) 下，需要时也可以只保存在本机。无需添加仓库配置，一次同步就能把各自的 skills 与 agents 分发到所有文件夹。MCP 与 hooks 在 global 配置中保留各自的声明。参见[项目的保存位置](/docs/reference/commands/project#local-registrations)与[多个项目，一份配置](/docs/how-to/recipes/many-projects-one-config#scenario)。

---

## `.skillshare/` 目录结构

```
<project-root>/
├── .skillshare/
│   ├── config.yaml              # Targets + settings (incl. extras)
│   ├── skills.lock.json         # Commit each remote skill is pinned to (auto-managed, commit it)
│   ├── skills/.metadata.json     # Runtime metadata (hashes, timestamps — auto-managed, gitignored)
│   ├── .gitignore               # Ignores logs/, trash/, backups/, .metadata.json, and the skills that install -p fetches
│   ├── extras/                  # Extras source directories
│   │   └── rules/               # e.g. extras init rules --target .claude/rules -p
│   │       └── coding.md
│   └── skills/
│       ├── my-local-skill/      # Created manually or via `skillshare new`
│       │   └── SKILL.md
│       ├── remote-skill/        # Installed via `skillshare install -p`
│       │   └── SKILL.md
│       ├── tools/               # Category folder (via --into tools)
│       │   └── pdf/             # Installed via `skillshare install ... --into tools -p`
│       │       └── SKILL.md
│       └── _team-skills/        # Installed via `skillshare install --track -p`
│           ├── .git/            # Git history preserved
│           ├── frontend/ui/
│           └── backend/api/
├── .claude/
│   └── skills/
│       ├── my-local-skill → ../../.skillshare/skills/my-local-skill
│       ├── remote-skill → ../../.skillshare/skills/remote-skill
│       ├── tools__pdf → ../../.skillshare/skills/tools/pdf
│       ├── _team-skills__frontend__ui → ../../.skillshare/skills/_team-skills/frontend/ui
│       └── _team-skills__backend__api → ../../.skillshare/skills/_team-skills/backend/api
└── .cursor/
    └── skills/
        └── (same symlink structure as .claude/skills/)
```

Project mode 中的符号链接使用**相对路径**(例如 `../../.skillshare/skills/...`)。这使得项目目录具有可移植性——重命名它、移动它,或在另一台机器上克隆它,所有符号链接都能继续正常工作。Global mode 使用绝对路径,因为 Source 和 Targets 位于不同的文件系统位置。

---

## 可见的 Project 目录 {#visible-project-directory}

将 Skills 视为可审阅内容而非工具状态的仓库,可以使用可见的 `skillshare/` 目录来代替隐藏的 `.skillshare/`:

```bash
skillshare init -p --visible
```

```
<project-root>/
├── skillshare/
│   ├── config.yaml
│   └── skills/
└── src/
```

其余部分完全相同——`config.yaml`、`skills/`、`agents/`、`extras/`,以及操作性的 `trash/`、`backups/` 和 `logs/` 目录都位于当前使用的那个项目目录内。

检测会先检查 `.skillshare/config.yaml`,再检查 `skillshare/config.yaml`,因此:

- 现有项目不受影响。
- 如果两个目录都存在,`.skillshare/` 优先。
- 要迁移现有项目,运行 `mv .skillshare skillshare`,然后运行 `skillshare sync -p --all` 来修复仍指向旧目录的 Target。如果你的 `sources` 设置显式引用了 `.skillshare/`,请在同步前先更新 `config.yaml` 中的这些路径。

不带 `--visible` 的 `init -p` 仍会创建 `.skillshare/`。

:::note
全局配置目录也叫 `skillshare`(`~/.config/skillshare/`)。只有位于项目根目录内的 `skillshare/` 目录才会被视为一个 project。
:::

### 缺失的 config

如果当前目录还没有 skillshare 项目，在项目模式下运行 `status`、`list`、`diff`、`diff agents`、`target list`、`target <name>`（查看 Target 详情）或 `sync --dry-run`（包括 `sync mcp --dry-run`、`hooks sync --dry-run` 等单一类型），会提示运行 `skillshare init -p`，且不会修改目录。使用 `--json` 时，会返回带有 `error` 字段的 JSON 对象。项目目录没有 `config.yaml`、也没有 skill 或 agent，只剩日志或空文件夹时，同样如此。

`install`、`sync`、`update`、`uninstall`、`target add` 和 `target remove` 等写入命令仍会自动初始化项目。它们的 `--dry-run` 只是预览，所以会改为提示运行 `skillshare init -p`。用 `--config local` 创建的[共享 skills 仓库](/docs/how-to/recipes/centralized-skills-repo)的 `.skillshare/.gitignore` 列出了 `config.yaml`，所以任何命令（包括只读命令）都会重新生成 `config.yaml`。

如果项目目录中已有 skills 或 agents，而缺失的 `config.yaml` 未被 gitignore，请从版本控制中恢复该文件，或主动运行 `skillshare init -p` 生成新配置。

---

## Config 格式

`.skillshare/config.yaml`:

```yaml
targets:
  - claude                    # Known target (uses default path)
  - cursor                         # Known target
  - name: custom-ide               # Custom target with explicit path
    path: ./tools/ide/skills
    mode: symlink                  # Optional: "merge" (default), "copy", or "symlink"
  - name: codex                    # Optional filters (merge mode)
    include: [codex-*]
    exclude: [codex-experimental-*]
```

**Targets** 支持两种格式:
- **简短形式**:仅目标名称(例如 `claude`)。使用已知的默认路径、merge 模式。
- **完整形式**:包含 `name`、可选的 `path`、可选的 `mode`(`merge`、`copy` 或 `symlink`),以及可选的 `include`/`exclude` 过滤器的对象。支持相对路径(从项目根目录解析)和 `~` 展开。

远程 Skill 依赖在 `config.yaml` 的 `skills:` 下声明:

```yaml
targets:
  - claude
  - cursor

skills:
  - name: pdf
    source: anthropic/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true
  - name: review
    source: github.com/team/skills/code-review
    group: frontend
```

**Skills** 列表声明 `install -p` 能够获取的内容：来自仓库的 Skill，以及以相对路径（例如 `./vendor/review`）指定的本地文件夹。其他 Skill 不需要条目，因为队友会从 Git 获得它们的文件：你在 `.skillshare/skills/` 中自己编写的 Skill，以及从绝对路径安装的 Skill（shell 也会把 `~/Downloads/review` 展开为绝对路径）。保持 `~/review` 形式的路径（例如在 dashboard 中输入）会照原样声明，只有拥有同一文件夹的队友才能使用。安装后，skillshare 会列出需要 commit 的文件夹。

已经写着本机路径的条目会保留。要共享该 Skill，请卸载后重新安装，并 commit 它的文件。

- `tracked: true`:使用 `--track` 安装(保留 `.git/` 的 git 仓库)。当有人运行 `skillshare install -p` 时,tracked skills 会连同完整的 git 历史一起被克隆,以便 `skillshare update` 能正常工作。
- `group`:子目录路径(对应安装时的 `--into`)。

运行时元数据(安装时间戳、文件哈希、commit SHA)单独存储在 `.skillshare/skills/.metadata.json` 中——此文件是自动管理的,并被 gitignore。如果项目在这条规则出现前已经 commit 了它,请执行一次 `git rm --cached .skillshare/skills/.metadata.json` 停止追踪。队友 pull 这个变更后会失去自己的那份文件,需删除已安装 Skill 的文件夹,再执行 `skillshare install -p` 重新安装并建立记录。

:::tip 可移植的 Skill 清单
`config.yaml` 是声明式的 skill manifest。在项目中,将其提交到 git,任何人都可以运行 `skillshare install -p && skillshare sync`。对于 Global mode,由于全局配置不需要通过 git 共享,`.metadata.json` 就充当了这个 manifest。
:::

### 锁定文件 {#lockfile}

`config.yaml` 声明一个 Skill 所跟随的目标,例如某个仓库的默认分支。`.skillshare/skills.lock.json` 记录的则是上次安装或更新时,那实际对应的是哪个 commit。把两者都提交到 git,任何运行 `skillshare install -p` 的人都会得到相同的内容,即使上游仓库已经继续往前推进。

```json
{
  "version": 1,
  "skills": {
    "pdf": {
      "source": "github.com/anthropics/skills/skills/pdf",
      "commit": "8f14e45fceea167a5a36dedd4bea2543ce848564",
      "tree_hash": "f88c87101780018cfabdd229d5d92abedd6f640e"
    }
  }
}
```

Skillshare 不会把来源 URL 的登录信息写进这两个文件，因此队友需要[自己有权限](/docs/reference/commands/install#private-repositories)访问私有仓库。

该文件由系统自动写入,你无需手动编辑:

| 命令 | 对锁定文件的影响 |
|---------|------------------------|
| `skillshare install <source> -p` | 将新 Skill 固定到其安装时所在的 commit |
| `skillshare install -p` | 按固定的 commit 安装每个 Skill。已安装在其他 commit 上的 Skill 会被移动到固定的 commit |
| `skillshare install -p --json` | 使用 `--json` 时，即使项目锁定文件指向不同的 commit，也会跳过现有副本；加上 `--force` 才会更新到该固定版本。 |
| `skillshare install -p --frozen` | 校验每个 Skill 都与锁定文件一致，且不写入锁定文件。见 [CI 中的 frozen 安装](/docs/reference/commands/install#frozen-install) |
| `skillshare update <name> -p` | 将 Skill 移动到最新 commit 并重写其固定点,使该变更能在代码审查中体现出来 |
| `skillshare uninstall <name> -p` | 移除固定 |

Tracked 仓库同样会被固定。它们会被重置到固定的 commit,但仍留在原本的分支上,因此 `skillshare update` 依旧可以 pull。一旦 Skill 在 `config.yaml` 中的 `source` 与固定点不再匹配,该固定就会被忽略。本地路径来源没有 commit,因此不会被固定。

固定只会在你移动 Skill 时跟着移动,也就是执行 `update` 或强制重新安装的时候。如果队友的固定比你本机的版本新,其他命令不会改动它,直到你执行 `skillshare install -p` 把本机更新到该版本。`install -p` 不会移动你编辑过的 Skill,也不会移动含有你自己 commit 的 Tracked 仓库,并会说明原因。`install -p --dry-run` 不会 fetch,因此对含有你自己 commit 的仓库,它只会警告移动可能被拒绝。执行 `skillshare install -p --force` 会用固定的 commit 替换你的变更。Git checkout(Tracked 仓库,或文件夹里有自己的 `.git` 的 Skill)若有未 commit 的变更,即使加上 `--force` 也不会移动,请先 commit 或丢弃变更。同名但没有安装记录的文件夹(例如你自己编写的 Skill)也会保持原样,并报告为失败。如果它的文件已 commit 到 project,则会跳过而不报错,`--frozen` 除外;你改过或被 pull 更新过的已 commit 副本也一样。想两个都保留就给它改名,或执行 `skillshare install -p --force` 替换它。`--force` 也会安装 audit 原本会拦截的 Skill;删除文件夹后执行 `skillshare install -p` 则不会。

如果跟踪的仓库缺少 `.git`，即使没有 `.metadata.json`，`install -p` 也会将文件与锁定的提交进行比对。一致时只恢复 `.git`，不一致时即使使用 `--force` 也会保留原文件夹。

用较旧版本 skillshare 安装的 Skill 没有记录 commit,会在下次更新或重新安装时被固定。

Agents 有自己的锁定文件 `.skillshare/agents.lock.json`：参见[与团队共享 project agents](./agents.md#share-project-agents)。

锁定文件不同于 `--branch <sha>`:该 flag 会永久固定一个 Skill,`update` 只会重新安装同一版本。使用锁定文件时,Skill 会继续跟随其分支,只有显式的 `update` 才会移动它。

### 队友移动 Skill 时 {#teammate-moves}

如果队友把某个 Skill 移动到其他文件夹,`skillshare install -p` 也会把你本机已安装的副本移动过去,保留你的编辑和已接受的 audit 结果;除非固定的 commit 比你本机的新,否则不会下载任何内容。被移动的是来自相同来源、且 `config.yaml` 已不在该路径列出的副本;有多份时,移动文件夹名称相同的那一份。以下情况副本会留在原处,Skill 则安装到新路径:从名称无法判断移动的是哪一份;它是 Tracked 仓库、链接或已解包插件的一部分;文件夹里有团队提交的文件,或仍声明在那里的 Skill。`--frozen` 不会移动副本。`install -p` 会列出 `config.yaml` 中已没有的已安装 Skill 和移除它们的命令,不会把它们加回去。

---

## 自定义 Source 目录 {#custom-source-directories}

默认情况下,Project mode 从 `.skillshare/skills/`、`.skillshare/agents/` 和 `.skillshare/extras/` 读取 skills、agents 和 extras。当你想把 skill 内容与其他项目文档放在一起时,可以通过可选的 `sources` map 来覆盖这些路径:

```yaml
sources:
  skills: ./docs/skills
  agents: ./docs/agents
  extras: ./docs/extras
targets:
  - claude
```

每个 key 都是可选的——省略某个 key 会回退到默认的 `.skillshare/<type>/` 路径。路径相对于项目根目录解析,绝对路径(包括 `~`)也可以使用。

**常见布局:**

```yaml
# Co-locate skill content with existing project docs
sources:
  skills: ./docs/skills

# Keep agents in an AI-focused subdirectory
sources:
  agents: ./ai/agents
```

**限制条件:**

- **不能与 Target 路径别名重叠。** 如果某个 source 解析后与某个 Target 是同一目录(或彼此包含),`skillshare sync -p` 会拒绝这样的配置。这可以防止 `sync --force` 清空已配置的 source。例如,`sources.skills: .claude/skills` 与 `claude` target 组合会因 `overlaps` 错误而被拒绝。
- **外部路径不受 gitignore 管理。** 当某个 source 解析到项目根目录之外(磁盘上其他位置的绝对路径)时,skillshare 不会向项目的 `.gitignore` 添加条目。如有需要,请自行在该 source 目录中管理忽略规则。
- **操作性目录始终留在项目目录内。** Trash、backups 和操作日志始终位于当前使用的项目目录下(`.skillshare/`,或 `skillshare/`——见上文),与 `sources` 设置无关。
- **`init -p` 始终会在项目目录中初始化 `{skills,agents}/`。** 自定义 source 只有在你编辑 `config.yaml` 之后才会生效。

---

## 模式限制

Project mode 存在一些有意为之的限制:

| 功能 | 是否支持? | 说明 |
|---------|-----------|-------|
| Merge sync 模式 | ✓ | 默认,逐个 Skill 的符号链接 |
| Copy sync 模式 | ✓ | 通过 `skillshare target <name> --mode copy -p` 按 Target 设置 |
| Symlink sync 模式 | ✓ | 通过 `skillshare target <name> --mode symlink -p` 按 Target 设置 |
| `--track` 仓库 | ✓ | 克隆到 `.skillshare/skills/_repo/`,并加入 `.gitignore`(默认也会忽略 `logs/`、`trash/`、`backups/` 和 `.metadata.json` 文件) |
| `--discover` | ✓ | 检测并将新 Target 添加到现有项目配置中 |
| `push` / `pull` | ✗ | 直接对项目仓库使用 git |
| `collect` | ✓ | 将本地 Skill 从 project targets 收集回 `.skillshare/skills/` |
| `extras` | ✓ | Extras 的 sync、init、list、remove、collect——都支持 `-p` |
| `backup` / `restore` | ✗ | 不需要(project targets 是可复现的) |

---

## 何时使用:Project vs Organization

| 需求 | 使用 |
|------|-----|
| 特定于**单一仓库**的 Skills(API 风格、部署、领域规则) | **Project skills**——提交到该仓库 |
| **所有项目**共享的 Skills(编码规范、安全审计) | **Organization skills**——通过 `--track` 的 tracked repos |
| 让新成员**上手**某个特定项目 | **Project skills**——clone + install + sync |
| 让新成员**上手**整个组织 | **Organization skills**——一条安装命令 |
| 既需要仓库上下文**又**需要组织标准 | **两者都用**——它们可以独立共存 |

---

## 另见

- [Project Setup](/docs/how-to/sharing/project-setup) —— 分步设置指南
- [Project Workflow](/docs/how-to/daily-tasks/project-workflow) —— Project mode 的日常使用
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) —— 团队范围内的共享
