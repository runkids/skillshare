---
sidebar_position: 3
---

# check

检查已跟踪仓库和已安装 skills 是否有可用更新，但不应用任何更改。

```bash
skillshare check                      # 检查所有仓库和 skills
skillshare check my-skill             # 检查单个 skill
skillshare check ./my-skill           # 仅检查 source 顶层的那个
skillshare check a b c                # 检查多个 skills
skillshare check --group frontend     # 检查 frontend/ 中的所有 skill
skillshare check x -G backend         # 混合使用名称和 group
skillshare check --json               # 机器可读输出
skillshare check my-skill --diff      # 显示安装后你对 skill 所做的修改
```

## 何时使用

### 更新之前

在运行 `update` 之前预览会有哪些变化：

```bash
skillshare check         # 查看有哪些更新
skillshare update --all  # 应用更新
skillshare sync          # 分发更改
```

### CI/CD 流水线

在 CI 中检查过时的 skills：

```bash
result=$(skillshare check --json)
# 解析 JSON 以检测过时的 skills
```

## 退出状态

只要任一检查项的状态为 `error`（例如无法连接远程仓库或本地来源不存在），`check` 就会以代码 `1` 退出。仅有可用更新、过时项目或本地修改不会导致失败。使用 `--json` 时，stdout 仍包含完整结果；请查看各项的 `status` 和 `message`。指定的名称或 group 没有任何可检查的对象时，`check` 以代码 `1` 退出；使用 `--json` 时输出 `{"error": "..."}` 而不是结果。使用 `--json` 且只有部分名称被跳过时，这些名称会列在结果的 `warnings` 数组中。使用 `--json` 时的其他失败（例如无效的参数组合或缺少配置）也以同样的 `error` 对象报告。在 project 模式下检查 skills 时，如果无法读取 `.skillshare/skills.lock.json`，`check` 不会检查任何项目，直接以代码 `1` 退出。

传入 `--exit-code` 后，即使所有项目都能完成检查，只要有项目不是最新，也会以退出码 `1` 结束：有可用更新、stale 或本地被修改的 skill，或者落后、有未提交更改、缺失的追踪仓库。只有状态为 `local`（没有可比较的对象）的项目不计入；从本地路径安装的 skill 若来源已变更，属于可用更新，会计入。`check agents` 与 `check --all` 同样适用，安装后文件被修改的 agent 也计入。可与 `--json` 一起使用，不能与 `--diff` 同时使用。

## 它做了什么

`check` 会检查你的 source 目录，并报告以下内容的更新状态：

1. **已跟踪仓库**——从 origin 拉取，显示落后多少个 commit。检出的分支与所记录的分支不同的仓库，会报告 `"status": "error"`，并附带类似 `checked out feature, tracking main` 的消息，因为 [`update`](./update.md#处理冲突) 会跳过它。[链接的 checkout](./link.md) 如果不在所记录的分支上，或者没有未提交的更改且 origin 上没有同名分支，则改为报告 `"status": "local"`。此时会附带说明原因的消息，例如 `not checked: checked out feature, tracking main`，这不算失败
2. **已安装 skills（带 metadata）**——将已安装版本与 remote HEAD 进行比较。两者不同时，从仓库子文件夹安装的 skill 只要该子文件夹没有变化，仍算 up to date
3. **过时的 skills**——检测哪些 skill 的子目录或其中的 `SKILL.md` 已在 upstream 仓库中被删除
4. **本地修改过的 skills**——将从仓库安装的 skill 的文件与安装时记录的文件进行比较，如果你编辑、添加或删除了其中任何文件，则报告 `"status": "modified"`
5. **从本地路径安装的 skills**——将安装来源路径中的文件与安装时记录的文件进行比较（参见[从本地路径安装](#local-path-installs)）
6. **本地 skills**——将没有安装 metadata 的 skill 标记为 "local source"（没有可比较的对象）
7. **Skill 级别的 `targets` 校验**——对 SKILL.md `targets` frontmatter 字段中的未知 target 名称发出警告
8. **上游新增的 skills** —— 列出自你上次安装或更新后才加入来源仓库的 skills（参见[上游新增的 Skills](#new-skills-upstream)）
9. **HTTPS 归档 skills**——每个记录的 URL 只下载一次，并将每个 skill 安装时的文件与其成员现在的文件比较；重新打包的归档或其他成员的变更不会报告，归档中已不存在的成员视为错误；`check <name> --diff` 列出变更的文件，不含逐行差异。从含查询参数的 URL 安装的 skill 没有记录的 URL，不会被检查
10. **CLI 附带的 skill**——不检查，因为只有 [`update`](./update.md#cli-skills) 会运行命令；该行会显示是哪条命令

与 `update` 不同，`check` 绝不会修改任何文件。

## 从本地路径安装 {#local-path-installs}

从本地路径单独安装的技能（含用 `-s` 选取的技能），若已安装副本与记录的文件哈希不同，`check` 会显示 **modified**。用 `check <name> --diff` 可列出变动的文件。由于没有记录来源的 commit，即使加上 `--merge` 也会跳过更新。请先另存修改，再用 `update <name> --force` 覆盖副本。

从磁盘目录安装的 skill（`skillshare install /path/to/skill`）会记录该路径以及所复制每个文件的哈希值。`check` 会重新计算该路径下文件的哈希值，并报告：

- **up to date**——文件与安装时一致
- **update available**——来源路径中有文件被修改、新增或删除
- **error**——来源路径已不存在（`local source not found: <path>`）

这适用于由其他应用程序分发和更新的 skill，例如 App bundle 中的 skill：

```bash
skillshare install /Applications/Surge.app/Contents/Resources/Skills/surge

# App 更新后：
skillshare check surge     # → Update available
skillshare update surge    # 从该路径重新复制，并执行安全审计
skillshare sync
```

在记录文件哈希值之前安装的 skill，会保持 "local source" 状态，直到执行 update 或重新安装。在 project mode 中，相对路径（如 `./vendor/my-skill`）以 project root 为基准解析。

在仪表板中或用 `install -s` 选择一个还包含子 skill 的目录的根时，只会复制该根目录的 `SKILL.md`。此时 `check` 只比较 `SKILL.md`，`update` 也只重新复制 `SKILL.md`。

从本地文件夹中选取的 skill 和 agent（`skillshare install ./pack -s pdf -a tutor`，或在仪表板中选取）会与该文件夹中各自的文件比较。所选 skill 内部的其他 skill 不算在内：`check` 会忽略它们，`update` 也不会复制它们。

## 上游新增的 Skills {#new-skills-upstream}

当一个 skill 现在存在于来源仓库、尚未安装，并且在你上次安装或更新该来源时还不在仓库里，它就算“新增”。`check` 会把这些 skill 列在 **New upstream** 部分并计入最后一行；`skillshare update --all --discover` 会安装它们（参见[安装新增的 Skills](/docs/reference/commands/update#discover)）。

每次安装或更新 skill 时，都会记录当时仓库里有哪些 skills。`check` 把仓库当前的清单与这份记录比对，因此：

- 从包含多个 skill 的仓库安装时，你没选的 skill 不算新增：仓库当时就有它。
- 在这份记录出现之前安装的来源，要等你下次安装或更新后才会开始报告。
- 不带 `--discover` 的更新会移动这份记录，所以那些 skills 不会再被列出。
- Tracked 仓库（`_repo`）和 agents 不在此范围：tracked 仓库会检出其中所有 skills。
- 只能通过 symlink 到达的 skill，`check` 与 `--discover` 都不会报告。

`check` 利用更新检查本来就会获取的仓库清单找出它们，不会多发出请求，也绝不会安装任何东西。新增的 skills 不计入 `--exit-code`。

## 示例输出

```
$ skillshare check
! _shared-rules   3 commits behind
! _design-system  uncommitted changes · 2 commits behind
! commit          update available · github.com/anthropics/skills
! old-helper      stale — no longer in the upstream repository

New upstream
  pptx  anthropics/skills · skills/pptx
  xlsx  anthropics/skills · skills/xlsx

! Updates available for 1 repo, 1 skill, 2 up to date, 1 local skipped, 1 stale, 1 repo with uncommitted changes, 2 new upstream · 3.4s

Next
  skillshare update --all            pull the updates
  skillshare update --all --prune    remove stale skills
  skillshare update --all --discover also install the 2 new skills
```

## 检查指定的 Skills

你可以按名称检查一个或多个 skill，而不是扫描所有内容：

```bash
skillshare check my-skill                # 单个 skill
skillshare check skill-a skill-b         # 多个 skills
```

设置 `follow_source_links: true` 后，也可以按链接名称检查被跟随的 Git checkout，例如 `skillshare check _dev-skills`。

使用 `--group` / `-G` 检查某个 group 目录中所有可更新的 skills：

```bash
skillshare check --group frontend        # frontend/ 下的所有 skill
skillshare check -G frontend -G backend  # 多个 groups
skillshare check my-skill -G frontend    # 混合使用名称和 group
```

如果某个位置参数匹配的是 group 目录（而非仓库或 skill 本身），会自动展开：

```bash
skillshare check frontend               # 自动识别为 group
```

在展开 group 时，没有 metadata 的 skills（仅本地）会被跳过。

## 选项

| 标志 | 描述 |
|------|-------------|
| `--all` | 同时检查 skills 和 agents。不能与名称或 `--group` 同时使用 |
| `--group`, `-G` `<name>` | 检查某个 group 中所有可更新的 skills（可重复使用） |
| `--project`, `-p` | 检查 project 级别的 skills（`.skillshare/`） |
| `--global`, `-g` | 检查 global skills（`~/.config/skillshare`） |
| `--json` | 以 JSON 输出（用于脚本/CI） |
| `--diff` | 针对指定的 skills，以行 diff 的形式显示自安装以来每个被修改的文件（与已安装版本比较）。需要指定名称或 `--group`；不能与 `--json` 同时使用 |
| `--exit-code` | 只要有任何项目不是最新，就以退出码 `1` 结束（用于 CI）。不能与 `--diff` 同时使用 |
| `--help`, `-h` | 显示帮助 |

:::tip 自动检测
如果既未指定 `--project` 也未指定 `--global`，skillshare 会自动检测：如果当前目录存在 `.skillshare/config.yaml`，则默认使用 project mode；否则使用 global mode。
:::

## JSON 输出

```bash
skillshare check --json
```

```json
{
  "tracked_repos": [
    {"name": "_team-skills", "status": "up_to_date", "behind": 0, "branch": "main"},
    {"name": "_shared-rules", "status": "behind", "behind": 3, "branch": "develop"}
  ],
  "skills": [
    {"name": "pdf", "source": "anthropics/skills", "version": "a1b2c3d",
     "status": "up_to_date", "installed_at": "2024-06-01T10:00:00Z"},
    {"name": "commit", "source": "anthropics/skills", "version": "x9y8z7w",
     "status": "update_available", "installed_at": "2024-05-15T08:30:00Z"},
    {"name": "old-helper", "source": "anthropics/skills", "version": "d4e5f6g",
     "status": "stale", "installed_at": "2024-03-10T09:00:00Z"},
    {"name": "my-review", "source": "anthropics/skills", "version": "a1b2c3d",
     "status": "modified", "installed_at": "2024-06-01T10:00:00Z",
     "message": "local changes since install"},
    {"name": "local-skill", "source": "", "version": "",
     "status": "local", "installed_at": "2024-04-20T12:00:00Z"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

`new_skills` 列出[上游新增的 skills](#new-skills-upstream)，没有时为 `[]`。每一项有 skill 的 `name`、仓库的 clone URL（`source`），以及它在仓库中的文件夹（`path`，位于仓库根目录时为 `.`）；来源不在默认 branch 时另有 `branch`。

`"status": "error"` 的 skill 在已知原因时会包含 `message` 字段，例如 `"message": "local source not found: /path/to/skill"`。

## 状态图标

| 图标 | 含义 |
|------|---------|
| `✓` | 已是最新 |
| `⬇` | 有可用更新（已跟踪仓库：落后的 commit 数；skill：有更新版本） |
| `⚠` | 过时——子目录或其中的 `SKILL.md` 已在 upstream 被删除或重命名 |
| `!` | 有未提交的更改（tracked repo）或安装后有本地更改（skill） |
| `•` | 本地 source（没有安装 metadata 可比较） |

:::info 过时的 skills
当某个 skill 的子目录在 upstream 被重命名或删除，或因 skill 被拆分成更小的 skills 而不再有 `SKILL.md` 时，`check` 会将其报告为**过时（stale）**。使用 `update --prune` 清理过时的 skills。
:::

:::info 从 Git 安装后在本地修改的技能
安装后被你编辑过的 skill 会被报告为 **modified**，即使 upstream 已有更新版本；此时其 `message` 以 `update available upstream` 结尾，`--json` 会设置 `"upstream_changed": true`。在你运行 `skillshare update <name> --merge`（保留你的更改并把 upstream 的更改合并进去）或 `skillshare update <name> --force`（丢弃你的更改并重新安装）之前，`update` 不会处理它。操作系统的元数据文件（`.DS_Store`、`Thumbs.db`、`desktop.ini`）不算作本地修改。

如需先查看更改内容，请运行 `skillshare check <name> --diff`。它会获取该 skill 安装时所在的 commit，因此即使 upstream 已经前进，diff 也只显示你自己的修改：

```
! my-skill  2 files changed since install
            modified SKILL.md
                # My Skill
              - Run the tests.
              + Run the tests with -race.
            added NOTES.md
              + my notes
```
:::

:::tip Monorepo 感知
对于从子目录安装的 skills，`check` 只有在该特定目录发生变化时才会报告 "update available"——而不是仓库中其他不相关部分有新 commit 时。对于通过指向文件夹的 link 安装的 skill（例如 `.agents/skills/<name>`），比较的是 link 指向的文件夹。
:::

## Project Mode

```bash
skillshare check -p                    # 检查所有 project skills
skillshare check -p my-skill           # 检查指定的 project skill
skillshare check -p --group frontend   # 检查 project group
skillshare check -p --json             # project 的 JSON 输出
```

## Agent 支持

`skillshare check agents` 将检查范围限定为仅 agents，报告 agents source 目录中 `.md` 文件的漂移和更新状态：

```bash
skillshare check agents              # 检查所有 agents
skillshare check agents reviewer -G team  # 检查一个 agent 以及 team/ 中的所有 agents
skillshare check agents --json       # agents 的 JSON 输出
skillshare check agents -p           # 检查 project agents
skillshare check --all               # 同时检查 skills 和 agents
```

名称和 `--group` 选择 agents 的方式与 [`update agents`](/docs/reference/commands/update) 相同：匹配任意一项的 agent 都会检查一次；只要有一个名称或 group 没有匹配到 agent，命令就会在检查开始前以代码 `1` 退出。

每个 agent 都会与安装时的分支或本地文件夹比较。该分支有新的 commit、但 agent 文件没有变化时，仍算 up to date。安装后被你编辑过的 agent 会被报告为 drifted；当 upstream 也有更新版本时，其 `message` 以 `update available upstream` 结尾，`--json` 会设置 `"upstreamChanged": true`，并且可用 `skillshare update agents <name> --merge` 合并。记录的 source 被之前的 `update agents` 弄丢的 agent 会报告 `error` 并提示重新安装，参见[故障排除](/docs/troubleshooting/common-errors#agent-source-lost)。

不带 `agents` 参数或 `--all` 时，`check` 仅对 skills 起作用（默认行为）。关于背景信息，参见 [Agents](/docs/understand/agents)。

传入 `--all` 可一次检查 skills 和 agents。文本输出分为 Skills 和 Agents 两个区块，`--json` 会在 `tracked_repos` 和 `skills` 之外加上 `agents` 数组，`--exit-code` 两者都计入。`--all` 不能与名称或 `--group` 同时使用。

## 另请参阅

- [update](/docs/reference/commands/update) — 应用更新
- [list](/docs/reference/commands/list) — 查看已安装的 skills
- [status](/docs/reference/commands/status) — 显示同步状态
- [Agents](/docs/understand/agents) — Agent 概念
