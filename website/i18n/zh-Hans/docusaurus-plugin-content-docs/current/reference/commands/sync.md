---
sidebar_position: 2
---

# sync

把 skills 从 Source 推送到所有 Target。

使用 `skillshare sync mcp` 处理 MCP 连接设置，或使用 `skillshare sync --all`
以包含 skills、agents、extras 和 MCP + hooks。MCP + hooks 同步使用条目所有权和冲突检查，
而非 skill symlink。参见 [mcp](/docs/reference/commands/mcp)。

:::info 为什么 sync 是一个独立命令？
`install` 和 `uninstall` 这类操作只修改 Source —— sync 才会把变更传播到 Target。这样你可以批量修改、用 `--dry-run` 预览，并自己控制 Target 何时更新。参见 [Why Sync is a Separate Step](/docs/understand/source-and-targets#why-sync-is-a-separate-step)。
:::

## 代理专用 skill 变体

在 tracked 仓库中，只有当相同完整 skill 路径出现在同一个 `skills/` 上层下至少两个不同的标准代理目录时，才会将 `skills/<known-agent>/<skill-path>/SKILL.md` 识别为代理专用变体。同一代理的多个别名不符合条件；单独的 `skills/agents/planner` 分类仍是普通 skill。

在 merge/copy mode 中，变体会路由到对应代理，包括别名与账号 target。共享 skills 文件夹且配置兼容的 targets 会选取其代理身份的并集：Codex 与 `universal` 共享 `~/.agents/skills` 时，会保留 Codex 变体。每个读取端都能看到这个并集；不兼容的配置仍会产生重叠或冲突诊断。明确的来源本地 target 覆盖与 frontmatter 路由保持优先，忽略规则与 include/exclude 筛选仍会应用。

Source 与仓库摘要将每个逻辑 skill 计算一次，另列实体变体，例如 `2 skills, 4 variants`。每个 target 的同步操作仍按实体条目计数。整个文件夹的 symlink mode 会暴露所有变体；`status` 与 `doctor` 会说明限制，并建议使用 merge 或 copy 以自动路由。

## 何时使用

- 在安装、卸载或编辑 skills 之后 —— 把变更传播到所有 Target
- 在修改某个 Target 的 sync 模式之后 —— 应用新模式
- 定期执行，确保所有 Target 保持同步

## 命令总览

| 类型 | 命令 | 方向 |
|------|---------|-----------|
| **本地同步** | `sync` / `collect` | Source ↔ Targets |
| **远程同步** | `push` / `pull` | Source ↔ Git Remote |

- `sync` = 从 Source 分发到 Targets
- `collect` = 从 Targets 收集回 Source
- `push` = 推送到 git remote
- `pull` = 从 git remote 拉取并同步

## 概览

```mermaid
flowchart TD
    REMOTE["`Remote
(git)`"]
    SOURCE["`SOURCE
~/.config/skillshare/skills/`"]
    CLAUDE["Claude"]
    CURSOR["Cursor"]
    CODEX["Codex"]

    SOURCE -- push --> REMOTE
    REMOTE -- pull --> SOURCE
    SOURCE -- sync --> CLAUDE
    SOURCE -- sync --> CURSOR
    SOURCE -- sync --> CODEX
    CLAUDE -- collect --> SOURCE
    CURSOR -- collect --> SOURCE
    CODEX -- collect --> SOURCE
```

| 命令 | 方向 | 说明 |
|---------|-----------|-------------|
| `sync` | Source → Targets | 把 skills 推送到所有 Target |
| `collect <target>` | Target → Source | 把 skills 从 Target 收集回 Source |
| `push` | Source → Remote | 提交并推送到 git |
| `pull` | Remote → Source → Targets | 从 git 拉取，然后同步 |

---

## Project mode

当当前目录存在 `.skillshare/config.yaml` 时，sync 会自动检测为 project mode：

```bash
cd my-project/
skillshare sync          # 自动检测为 project mode
skillshare sync -p       # 显式指定 project mode
```

**Project sync** 默认使用 merge 模式（逐个 skill symlink），但可以通过
`skillshare target <name> --mode copy -p` 把每个 Target 单独设置为 copy 或
symlink 模式。Project 的 skill Target 可以从 Source 重新生成，所以不会备份；agent Target 会备份到 `.skillshare/backups/`。

当 sync 接手手动移动的已声明 skill 时，只会更新该 skill 的 project 声明、ignore rule 和现有 lock pin。只有过期的安装记录而没有移动时，`config.yaml`、`.gitignore` 和 `skills.lock.json` 不会改变；source 中其他 remote installs 也不会加入 project 的 `skills:` 列表。

```
.skillshare/skills/                 .claude/skills/
├── my-skill/          ────────►    ├── my-skill/ → (symlink)
├── pdf/               ────────►    ├── pdf/      → (symlink)
└── ...                             └── local/    (preserved)
```

### 默认路径变更后的清理 {#project-path-cleanup}

Project 配置保存的是 target 名称而不是路径，因此 Target 会跟随其内置的默认路径。
当某个工具变更了这个默认值 —— 例如 goose 和 openhands 改用 `.agents/skills` ——
skillshare 先前写入旧目录的 skills 会留在原地，而该工具会同时读取两个位置，
把每个 skill 列出两次。

Project sync 会清理它们。对于每个没有显式设置 `path:` 的 Target，sync 会检查
该 Target 的运行时同样会扫描的目录；在其中任何没有已配置 Target 写入的目录里，
移除 skillshare 创建的条目。你自己建立的文件夹，以及指向 project 之外的 symlink，
一律不会改动。
从 `.skillshare/config.yaml` 删掉某个 Target，而它的目录另一个 Target 也会读取时，
同样会执行这项清理：去掉 `claude`、保留 `goose`，goose 的 sync 就会移除
skillshare 留在 `.claude/skills` 里的链接。`target remove` 则会把这些链接换成副本，
这项清理不会动副本；它会警告哪些 Target 仍会读取它们。

```
  Cleaned 1 leftover skill from .goose/skills: 'goose' also reads that folder; its skills are in .agents/skills
```

为某个 Target 设置显式的 `path:` 即可让它跳过这项清理；`--dry-run` 只预览会移除
哪些内容，不做任何改动。

---

## Sync

把 skills 从 Source 推送到所有 Target。

```bash
skillshare sync              # 把 skills 同步到所有 Target
skillshare sync agents       # 只同步 agents
skillshare sync --all        # 同步 skills + agents + extras + MCP + hooks
skillshare sync --dry-run    # 预览变更
skillshare sync -n           # 简写形式
skillshare sync --force      # 覆盖所有受管理的 skills
skillshare sync -f           # 简写形式
```

| Flag | 简写 | 说明 |
|------|-------|-------------|
| `--all` | | 在 skills 之后额外同步 agents、extras 和 MCP + hooks（plugins 仅在加 `--plugins` 时包含） |
| `--dry-run` | `-n` | 预览变更但不写入 |
| `--force` | `-f` | 无视 checksum 覆盖所有受管理条目（copy 模式），或用 symlink 替换现有目录（merge 模式），并移除[空的 Source 文件夹](../targets/configuration.md#empty-source-folders)留在 Target 中的内容。Agent 和 extras 需要使用 `sync agents --force`、`sync extras --force` 或 `--all` |
| `--json` | | 以 JSON 格式输出 |
| `--quiet` | `-q` | 隐藏 token 汇总、预算警告和 agent 待同步提示 |

### JSON 输出

全局模式会警告 `config.yaml` 中无法识别的键。例如，请将 `targets.claude.skills.excludes` 改为 `targets.claude.skills.exclude`。拼错的键不会生效，同步时仍可能复制或链接原本要排除的技能。顶层的 `warnings` 数组会列出这些键，使用 `--dry-run` 时也一样。

如果找不到已注册的项目文件夹，全局模式下的 `sync` 和 `sync --all` 会在顶层 `warnings` 数组中列出跳过的项目数量，使用 `--dry-run` 时也一样。

```bash
skillshare sync --json
```

```json
{
  "targets": 3,
  "linked": 12,
  "local": 2,
  "updated": 0,
  "pruned": 1,
  "ignored_count": 2,
  "ignored_skills": ["_team/vendor/lib", "test-draft"],
  "dry_run": false,
  "duration": "0.234s",
  "warnings": ["source link _dev-skills not followed: target is missing; kept existing target entries, nothing pruned this run"],
  "details": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 8,
      "local": 2,
      "updated": 0,
      "pruned": 1
    },
    {
      "name": "cursor",
      "mode": "merge",
      "linked": 4,
      "local": 0,
      "updated": 0,
      "pruned": 0
    }
  ],
  "context_cost": {
    "groups": [
      {
        "targets": ["claude", "cursor"],
        "always_loaded_tokens": 12400,
        "on_demand_tokens": 58200
      }
    ]
  }
}
```

`ignored_count` 和 `ignored_skills` 字段显示因 `.skillignore`
（若存在 `.skillignore.local` 则一并计入）而被排除的 skills。这些会在发现阶段被过滤掉，
只会到达 symlink 模式的 Target，且仍计入其 `context_cost`。当 `.skillignore.local` 生效时，文本输出会包含 `.local`
来源提示。模式语法参见 [.skillignore](/docs/reference/appendix/file-structure#skillignore-optional)。

`warnings` 会在某个第一层 Source 链接未被跟随时出现（参见 [`follow_source_links`](../targets/configuration.md#follow_source_links)），或在 `standard` 或 `prefixed` Target 同步的两个 skill 同名时出现：它们都会改用完整路径名称同步，警告会列出它们。如果某次运行因为链接的目标不可用而保留了 Target 条目，会在这里说明；这种情况下 `pruned` 按设计为 `0`。同步前无法备份的 Target 也会以 `backup failed for <target>` 列在这里，清理旧备份失败时也会列出 `backup cleanup failed`。普通 sync 仍会继续；使用 `--force` 时，无法备份的 Target 不会被改动，并报告为失败。`sync agents --json` 也会在顶层的 `warnings` 中报告这些情况。

如果运行在向任何 Target 同步 skills 之前就停止（例如 skills Source 文件夹不存在），顶层的 `error` 会说明原因。在项目中，即使该文件夹不存在，`sync --all --json` 仍会同步 agents，并列在 `agents` 下。

每个 `details` 条目可以带有自己的 `warnings`：即文本输出在该 Target 下方打印的行，例如不匹配任何 skill 的 include 过滤器、把 include 过滤器选中的 skill 全部排除的 exclude 过滤器、无法 prune 的条目，因其中的链接无法跟随而被 copy mode 略过的 skill，因略过这类 skill 而保留的旧副本，或因为 [Source 文件夹为空或无法读取](../targets/configuration.md#empty-source-folders)而保留的 skill。

`sync agents --json` 会为每个代理 Target 输出一行，形状与 `details` 条目相同；该 Target 失败时会填入 `error`。如果运行在同步任何 Target 之前就停止（例如无法读取 agents Source），会填入顶层的 `error`。`sync --all --json` 会把同样的行加为 `agents`：

```json
{
  "agents": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 0,
      "local": 0,
      "updated": 0,
      "pruned": 0,
      "warnings": ["claude: agents include filter \"tutr\" matches no agent in the source, so it adds nothing to this target"]
    }
  ],
  "duration": "1ms"
}
```

### 执行流程

```mermaid
flowchart TD
    TITLE["skillshare sync"]
    S1["1. Backup targets (in a project, agents only)"]
    S2["2. For each target"]
    MERGE["merge mode"]
    SYMLINK["symlink mode"]
    S3["3. Report results"]
    TITLE --> S1 --> S2
    COPY["copy mode"]
    S2 --> MERGE --> S3
    S2 --> COPY --> S3
    S2 --> SYMLINK --> S3
```

开启了 [`git_exclude`](./project.md#git-exclude) 的[项目](./project.md)，sync 放入其中的内容还会列入它所在 checkout 的 `.git/info/exclude`。dry run 不会改动该文件。

### target 失败时 {#when-a-target-fails}

sync 会运行每个 target，一个 target 失败不会中断其他 target。target 在同步出错时失败，或在其自身配置无效时失败，例如 skills path 是文件而不是文件夹，或 `mode` 无法识别。配置无效的 target 在本次运行中会跳过 skills 和 agents。每个失败的 target 都会被报告（文本输出为 `✗ <target>  invalid config: …`，`--json` 中为对应 `details` 条目的 `error`），并在其他 target 同步完成后以非零状态退出。

影响整个配置的问题仍会在任何 target 运行前中止 sync：source 文件夹不存在或无效、全局 `mode` 或 `target_naming` 无效、`git_root` 无效，或 extras 无效。

### 示例输出

```text
$ skillshare sync
✓ Backup       claude, claude-work, cursor, gemini, opencode, universal → ~/.local/share/skillshare/backups/2026-09-28_12-52-50
✓ claude       43 linked · 1 pruned
✓ claude-work  43 linked · 1 pruned
✓ cursor       43 linked · 1 local · 1 pruned
✓ gemini       43 linked · 1 pruned
✓ opencode     43 linked · 1 pruned
✓ universal    43 linked · 1 pruned

✓ Synced 43 skills to 6 targets · 0.0s
  Context  ~1.2K tokens always loaded · ~18.5K on demand
```

如果你自己创建的文件夹已占用某个 skill 要同步的名称，sync 会保留你的文件夹，不安装该 skill。其他工具放在那里的链接（指向 source 之外，且 manifest 没有记录）也一样。每个有这类文件夹的 target 会多一行，列出前几个名称（`kept local: a, b (sync --force replaces them)`），并计为 `local` 而不是 `up to date`。`skillshare diff` 会把它们列为 `Local override`。

---

## Collect

把 skills 从某个 Target 收集回 Source。

```bash
skillshare collect claude           # 从 Claude 收集
skillshare collect claude --dry-run # 预览
skillshare collect --all            # 从所有 Target 收集
```

**何时使用**：你直接在某个 Target 中创建/编辑了 skill（例如 `~/.claude/skills/`），
并想把它带回 Source。

```mermaid
flowchart TD
    TITLE["skillshare collect claude"]
    S1["1. Find local skills in target"]
    S2["2. Copy to source"]
    S3["3. Replace with symlink"]
    TITLE --> S1 --> S2 --> S3
```

**收集之后：**
```bash
skillshare collect claude
skillshare sync  # ← 分发到其他 Target
```

---

## Pull

从 git remote 拉取并同步到所有 Target。

```bash
skillshare pull              # 从 git remote 拉取
skillshare pull --dry-run    # 预览
```

**何时使用**：你在另一台机器上推送了变更，现在想在这里同步它们。

```mermaid
flowchart TD
    TITLE["skillshare pull"]
    S1["1. git pull"]
    S2["2. skillshare sync"]
    TITLE --> S1 --> S2
```

---

## Push

把 Source 提交并推送到 git remote。

```bash
skillshare push                  # 自动生成的提交信息
skillshare push -m "Add pdf"     # 自定义提交信息
```

```mermaid
flowchart TD
    TITLE["skillshare push -m 'Add pdf skill'"]
    S1["`cd source
git add → commit → push`"]
    TITLE --> S1
```

**冲突处理：**
- 如果 remote 领先，`push` 会失败 → 先运行 `pull`

---

## Dotfiles Manager Compatibility {#dotfiles-manager-compatibility}

如果你使用会对 Source 或 Target 目录做 symlink 的 dotfiles manager
（GNU Stow、chezmoi、yadm、bare-git），skillshare 会透明地处理：

```
# Dotfiles manager 创建：
~/.config/skillshare/skills/ → ~/dotfiles/ss-skills/     # symlinked source
~/.claude/skills/            → ~/dotfiles/claude-skills/  # symlinked target
```

- **Symlinked source** —— 所有命令（`sync`、`update`、`uninstall`、`list`、`diff`、`install`）
  在遍历之前都会先解析 symlink，因此 skills 能被正确发现。链式 symlink
  （link → link → 真实目录）同样可行。
- **Symlinked target** —— `sync` 会检测到该 target symlink **并非**由 skillshare 创建，
  并保留它。skills 会被同步到解析后的目录中。
- **Status/diff/collect** —— `status`、`diff` 和 `collect` 会跟随外部的 target symlink，
  而不是报告冲突。
- **Backup/restore** —— `backup` 和 `restore` 会使用外部 target symlink 指向的目录，并保留该链接。
  `target remove` 会保留该链接，并清理其指向的目录。

:::info sync 如何判断
当一个 target 目录是 symlink 时，sync 会检查它是否指向 skillshare 的 source 目录。
只有由 skillshare 自身的 symlink 模式创建的 symlink 才会在模式转换时被移除——
来自 dotfiles manager 的外部 symlink 一律会被保留。
:::

---

## Sync Modes

| 模式 | 行为 | 使用场景 |
|------|----------|----------|
| `merge` | 每个 skill 单独 symlink | **默认。** 保留本地 skills。 |
| `copy` | 每个 skill 复制为真实文件 | 兼容性优先的场景、把 skills vendor 进项目仓库，或 symlink 行为不可靠的环境。 |
| `symlink` | 整个目录是一个 symlink | 处处保持完全一致的副本。 |

Per-target override 仍是主要的调节手段：

```bash
skillshare target <name> --mode copy
skillshare sync
```

兼容性提示由 [`doctor`](./doctor.md) 打印，而非由 `sync` 打印。其示例 target
按以下优先级选取：
`cursor` → `antigravity` → `copilot` → `opencode`。
如果这些 target 都不存在（或它们已经是 `copy` 模式），则不会显示兼容性提示。

参见 [Sync Modes](/docs/understand/sync-modes) 获取中立的决策对照表。

### Per-target include/exclude filters {#per-target-includeexclude-filters}

在 merge 和 copy 模式下，每个 target 都可以在 config 中定义
`include` / `exclude` pattern：

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*]
  claude:
    path: ~/.claude/skills
    exclude: [codex-*]
```

- 匹配的是扁平化的 target 名称（例如 `team__frontend__ui`）
- 匹配不到任何 skill 的 `include` 模式会被报告出来，因为这样的 target 什么都不会同步，还会删掉之前由正确模式链接的条目。即使 `target_naming: standard` 或 `prefixed` 让 target 目录按 SKILL.md 的名称命名，filters 用的仍是扁平化名称
- 把 `include` 选中的 skill 全部排除的 `exclude`（例如 `include: [tdd]` 搭配 `exclude: ["t*"]`）也会被报告，因为该 target 得不到任何 skill。agent filters 会同时得到这两种警告
- `include` 列表搭配只由 `*` 组成的 `exclude` 模式（例如 `exclude: ["*"]`）是无效配置，因为永远不会同步任何内容：`sync` 会跳过该 target 并报告错误，`status` 与 `doctor` 也会显示它，`target` 与 `project` 命令、target list TUI 和仪表板都会拒绝保存。没有 `include` 的 `exclude: ["*"]` 仍然可以使用
- `include` 先应用，然后是 `exclude`
- `diff`、`status`、`doctor` 以及 UI drift 检测都使用过滤后的预期集合
- 在 symlink 模式下，filters 会被忽略
- 在 copy 模式下，filters 的行为方式与 merge 模式相同
- `sync` 会移除已被排除、但之前是 source-linked 或受管理的条目
- 共用同一个文件夹的多个 target 需要相同的 filters、mode 和 target naming（两者都用 `symlink` 模式时，筛选与命名都不影响）；否则每次 sync 都会撤销另一个 target 的结果，`sync` 会发出警告（参见 [`sync` keeps showing the same changes](/docs/troubleshooting/common-errors#sync-keeps-showing-the-same-changes)）

完整细节参见 [Configuration](/docs/reference/targets/configuration#include--exclude-target-filters)。

:::tip
这只是三层过滤机制中的一层。完整指南参见 [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills)，
其中涵盖 `.skillignore`、SKILL.md 的 `targets` 以及 target filters。
:::

### Filter behavior examples {#filter-behavior-examples}

假设 source 中包含：
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`
- `team__frontend__ui`

#### 仅 `include`

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*, core-*]
```

`sync` 之后，codex 会收到：
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`

适用于 target 只应收到精选子集的场景。

#### 仅 `exclude`

```yaml
targets:
  claude:
    path: ~/.claude/skills
    exclude: ["codex-*", "*-experimental"]
```

`sync` 之后，claude 会收到：
- `core-auth`
- `core-docs`
- `team__frontend__ui`

适用于 target 应获得“几乎所有内容”、只排除特定分组的场景。

#### `include` + `exclude`

```yaml
targets:
  cursor:
    path: ~/.cursor/skills
    include: [core-*, codex-*]
    exclude: ["*-experimental"]
```

`sync` 之后，cursor 会收到：
- `core-auth`
- `core-docs`
- `codex-agent`

`codex-experimental` 先被 include 纳入，再被 exclude 移除。

#### filter 变更后会移除什么

当 filter 被更新且运行 `sync` 时：
- 现在被过滤掉的 source-linked 条目（symlink/junction）会被清理
- target 中已存在的本地非 symlink 文件夹会被保留

### Merge Mode（默认）

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/                         ~/.claude/skills/
├── my-skill/        ────────►  ├── my-skill/ → (symlink)
├── another/         ────────►  ├── another/  → (symlink)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

### Copy Mode

```
Source                          Target (cursor)
─────────────────────────────────────────────────────────────
skills/                         ~/.cursor/skills/
├── my-skill/        ────copy►  ├── my-skill/    (real files)
├── another/         ────copy►  ├── another/     (real files)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

merge 和 copy 模式都会写入 `.skillshare-manifest.json` 来追踪受管理的 skills。
在 copy 模式下，checksum 支持增量同步（未变更的 skills 会被跳过）；`--force` 会覆盖全部。

当来源中的技能消失时，在 copy 和 merge 模式下，除非使用 `--force`，否则会保留已编辑或无法验证的技能副本。

### Symlink Mode

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/              ────────►  ~/.claude/skills → (symlink to source)
├── my-skill/
├── another/
└── ...
```

### 更改模式

```bash
skillshare target claude --mode merge
skillshare target claude --mode copy
skillshare target claude --mode symlink
skillshare sync  # 应用变更
```

### 安全警告

> **在 symlink 模式下，从 target 删除会连带删除 source！**
> ```bash
> rm -rf ~/.claude/skills/my-skill  # ❌ 从 SOURCE 中删除
> skillshare target remove claude   # ✅ 安全地取消关联
> ```

---

## Backup

Backup 会在 `sync` 和 `target remove` 之前**自动**创建。

位置：`~/.local/share/skillshare/backups/<timestamp>/`

一次快照只捕获**本地**的 target 内容。merge 模式的 symlink 会被跳过——
它们指向你的 source，`sync` 会重新创建它们——因此无论你的 skills 有多大，
快照都能保持很小。每次 sync 之后都会自动应用 Retention 策略。
参见 [What Gets Backed Up](/docs/reference/commands/backup#what-gets-backed-up)
和 [Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space)。

如果 Backup 失败，普通的 `sync` 会保留本地文件，因此只显示警告并继续。`sync --force` 会替换本地文件，因此不会改动无法备份的 target，而是将其报告为失败，并继续同步其他 target。

### 手动 Backup

```bash
skillshare backup              # 备份所有 Target
skillshare backup claude       # 备份指定 Target
skillshare backup --list       # 列出所有 Backup
skillshare backup --cleanup    # 移除旧快照和遗留的不完整目录
skillshare backup --dry-run    # 预览
```

### 示例输出

```
$ skillshare backup --list

Backups
─────────────────────────────────────────
  2026-01-20_15-30-00/
    claude/    5 skills, 2.1 MB
    cursor/    5 skills, 2.1 MB
  2026-01-19_10-00-00/
    claude/    4 skills, 1.8 MB
```

---

## Restore

从 Backup 恢复 Target。

```bash
skillshare restore claude --force                             # 最新的 Backup
skillshare restore claude --from 2026-01-19_10-00-00 --force  # 指定的 Backup
skillshare restore claude --dry-run                           # 预览
```

`--force` 会替换整个文件夹，因此备份之后新增的文件会被删除。请先用 `--dry-run` 运行确认。

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Find latest backup"]
    STAGE["2. Prepare a copy beside the target"]
    SWAP["3. Move the target aside and install the copy"]
    CMD --> FIND --> STAGE --> SWAP
```

---

## Agent Sync {#agent-sync}

Agents 与 skills 分开同步。使用 `sync agents` 只同步 agents，或使用 `sync --all`
以包含 skills、agents、extras 和 MCP + hooks：

```bash
skillshare sync              # 只同步 skills（默认）
skillshare sync agents       # 只同步 agents
skillshare sync --all        # 同步 skills + agents + extras + MCP + hooks
```

`skillshare sync` 成功后，如果仍有待添加或更新的 agent，会提示运行 `skillshare sync agents`。多个目标缺少同一个 agent 时只计算一次。使用 `--quiet`、`--json`、`--dry-run` 或明确指定 `sync skills` 时不显示提示。

Agent sync 支持全部三种模式（merge、copy、symlink），与 target 的配置模式一致。
在未开启 Developer Mode 的 Windows 上，merge 模式会复制 agent 文件而不是链接它们，并打印
`! <target>: agents file links need Windows Developer Mode; copying instead`；参见
[Windows 疑难解答](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)。
只有定义了 `agents` path 的 target 才会收到 agent 同步。完整列表参见
[Agents — Supported Targets](/docs/understand/agents#supported-targets)。

Orphan 清理、`.agentignore` 过滤，以及 per-target include/exclude filters
的工作方式与 skills 完全相同。

如果你自己的文件，或指向其他位置文件的有效链接，已经占用了某个 agent 的名称，sync 在 merge 和 copy 模式下会保留它，并打印
`! <target>: kept local agents: reviewer.md (sync agents --force replaces them)`。`diff agents` 会把它列为 `Local override`。如果占用名称的是有内容的文件夹，即使加上 `--force` 也会保留，请先把它移走。
设置了 [extension](/docs/understand/agents#extensions) 的 target 会覆盖与输出同名的内容。

---

## Sync Plugins

`sync plugins [name]` 是 [`plugin sync`](./plugin.md) 的别名。Plugins 会
**被排除在 `sync --all` 之外**（除非加上 `--plugins`），并使用原生安装操作而非 skill sync 模式。

```bash
skillshare sync plugins --dry-run --json
skillshare sync plugins demo --target claude --no-tui
```

`plugin enable` 和 `plugin disable` 只保存 target 选择。下一次 plugin sync
会安装被选中的绑定，并卸载被取消选中的绑定，同时保留它们的定义。未受管理的
plugins 不受影响。plugin sync 接受 `--target`、`--dry-run`、`--json`、`--no-tui`、
`--revision` 以及模式相关的 flag；`--force` 和 `--quiet` 不适用，`sync plugins` 本身也不接受 `--all`（请使用
`sync --all --plugins`）。原生客户端要求、project scope 以及部分失败恢复参见 [plugin](./plugin.md)。

`plugin sync` 会跳过 CLI 未安装在本机的 Agent，每个 Agent 输出一行 `skipped: <agent> (not installed here)`，`--json` 会把它们列在 `skippedTargets` 中；用 `--target` 指定时仍会失败。CLI 已安装但运行失败时，仍会阻止 sync。

要让 plugins 加入 `--all`，请加上 `--plugins`（`skillshare sync --all --plugins`）。Skills、agents、extras、MCP 和 hooks 只写文件，而 plugin sync 会运行各 Agent 的原生安装器：要用网络、准备 source 快照，更慢，也更容易失败，所以是 opt-in。plugin sync 作为最后一步在其他所有步骤之后运行，行为与不带 `--target` 的 `sync plugins` 相同，不会打开 plugin TUI。`--force` 和 `--quiet` 对这一步不适用。plugin 失败时命令以非零状态退出；前面任何一个步骤（包括 extras）失败时，不会执行 plugin 步骤；使用 `--json` 时结果会加入 `plugins`。不带 `--all` 单独使用 `--plugins` 会报错。

## Sync Extras {#sync-extras}

把非 skill 资源（rules、commands、prompts 等）同步到任意目录。Extras 与
skills 分开配置，拥有自己的 source 目录。

```bash
skillshare sync extras            # 同步所有已配置的 extras
skillshare sync extras --dry-run  # 预览变更
skillshare sync extras --force    # 覆盖冲突的文件
skillshare sync --all             # 同步 skills + agents + extras + MCP + hooks
```

| Flag | 简写 | 说明 |
|------|-------|-------------|
| `--dry-run` | `-n` | 预览变更但不写入 |
| `--force` | `-f` | 覆盖 target 上冲突的文件。被替换的文件会保留在[文件历史](/docs/reference/commands/backup#file-history)中 |

extras sync 发生错误时，`--json` 会以非零状态退出。无论是否使用 `--json`，只要有 extras target 失败，`sync --all` 也会以非零状态退出。source 目录不存在的 extra 会被跳过并显示提示，而不会被创建。对单文件 extra，`--dry-run` 也会指出哪些修改将在替换前备份。

:::info 两种模式都支持
`sync extras` 在 global mode 和 project mode 下都能运行。使用 `sync --all`
一起同步 skills、agents、extras 和 MCP + hooks，或使用 `sync extras` 只同步 extras。
在 project mode 下，extras source 位于 `.skillshare/extras/<name>/`。
在 global mode 下，[`projects:`](/docs/reference/targets/configuration#projects) 条目中声明的 extras 也会同步，名称为 `<project>@<extra>`。
:::

### 配置

在你的 config 中（全局为 `~/.config/skillshare/config.yaml`，
project 为 `.skillshare/config.yaml`）添加一个 `extras` 段：

```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: commands
    targets:
      - path: ~/.claude/commands
```

每个 extra 包含：
- **`name`** —— config 目录下 `extras/` 里的目录名
- **`targets`** —— 带可选 `mode` 的 target path 列表

Source 文件存放在 `extras/` 子目录下：

```
~/.config/skillshare/
├── config.yaml
├── skills/              ← skill source
└── extras/              ← extras source root
    ├── rules/           ← extras: rules
    │   ├── coding.md
    │   └── testing.md
    └── commands/        ← extras: commands
        └── deploy.md
```

### Sync modes

| 模式 | 行为 |
|------|------|
| `merge` | 从 target 到 source 逐文件 symlink **（默认）** |
| `copy` | 逐文件复制 |
| `symlink` | 整个 source 目录 symlink 到 target path |

在 merge 模式下，只有失效的 symlink 和指向该 extra 的 source 的 symlink 会被清理——用户自行创建的本地文件，以及指向其他位置的有效链接会被保留。在 sync 移除这些链接之前，`--dry-run` 会显示数量，`skillshare diff` 和 dashboard 的 Sync 页面会列出名称。

对于文件夹形式的 extra，在 merge 和 copy 模式下，如果要同步的名称上已有你自己的文件，或指向其他位置的链接，也会保留：sync 会将其计为已跳过，使用 `--force` 才会替换。失效的链接和指向该 extra 的 source 的链接无需 `--force` 就会被替换。如果 source 文件本身是链接，而你的链接指向同一个文件，merge 模式会保留你的链接，copy 模式会将其替换为副本。当同一个文件夹中的两个 extra 有同名文件时，已存在的那个会保留，另一个会被跳过；要同时同步两者，请为其中一个指定另一个文件夹。

在未开启 Developer Mode 的 Windows 上，merge 模式（以及 symlink 模式下的[单文件 extra](./extras.md#single-file-extras)）会改为复制文件，把该 target 报告为 `(copy)`，并在其下打印 `file links need Windows Developer Mode; copying instead`。这些副本会像链接一样被更新和清理，并在文件链接可用后替换为链接。

内容相同的本地文件会显示为 `local preserved`；`sync extras` 不会为它们建议使用 `--force`。它们仍是本地文件，不是受管理的链接。

### 执行流程

```mermaid
flowchart TD
    CMD["skillshare sync extras"]
    WALK["1. Discover files in source"]
    EACH["2. For each target"]
    SYNC["Sync files (symlink/copy)"]
    PRUNE["3. Prune orphans"]
    CMD --> WALK --> EACH --> SYNC --> PRUNE
```

1. 遍历 source 目录（`~/.config/skillshare/extras/<name>/`）
2. 对每个 target，按配置的模式创建 symlink 或复制
3. 移除 target 中在 source 内已不存在的 orphan 文件，除非其 [Source 文件夹是空的](../targets/configuration.md#empty-source-folders)

### 示例输出

```
$ skillshare sync extras

Extras
✓ rules     ~/.claude/rules  2 files linked
✓ rules     ~/shared/rules  2 files copied
✓ commands  ~/.claude/commands  1 files linked

✓ Synced 2 extras to 3 folders · 0.0s
```

---

## Context Cost {#context-cost}

同步之后，skillshare 会显示一个 token 开销汇总：

```
✓ Synced 47 skills to 4 targets · 0.3s
  Context  ~12.4K tokens always loaded · ~58.2K on demand
```

- **Always-loaded**：frontmatter 的 name + description（每次请求都会加载）
- **On-demand**：skill 正文（被触发时才加载）

token 数相同的 Target 会被合并显示在同一行。

### Budget Warnings

在你的 config 中配置警告阈值：

```yaml
context_budget:
  warn_always_loaded_tokens: 10000   # 默认值；0 = 停用
  warn_on_demand_tokens: 100000      # 默认值；0 = 停用
  warn_mcp_tool_tokens: 30000        # 默认值；0 = 停用
```

当超过阈值时，每种预算只显示一条警告：列出超出的 target，数字相同的 target 合并为一行，最后列出这些 target 中最大的 3 个 skill：

```
! Always-loaded context is over budget (10,000 tokens) on 3 targets
   claude                              ~50,123 tokens
   cursor, windsurf                    ~12,400 tokens
   Largest: my-big-skill ~8,200, another-verbose-skill ~6,400, chatgpt-system-prompt ~5,100
   Not used in 30 days: 96 skills, ~6,104 tokens
   Run `skillshare analyze` for details.
```

一旦 [`skillshare analyze`](/docs/reference/commands/analyze#skill-usage) 统计过每个 skill 被加载的次数，Claude Code、Codex、Pi 和 OMP target，以及它们读取的 `universal` 等 target 就会出现 `Not used in 30 days` 这一行。`sync` 直接沿用该统计结果，自己不读取任何会话日志，因此这一行的新旧程度取决于上次运行 `analyze` 或打开 Context 页面的时间；超过 7 天就不显示。

### Skill 列表上限 {#skill-listing-limits}

Claude Code、Codex、Copilot、Qwen Code 和 Antigravity 只会把各自上限以内的 skill 名称和描述展示给模型，其余的会被隐藏，且不会告诉你。`sync` 会把每个这类 target 与其 Agent 实际采用的上限进行比较，单位用该 Agent 自己的单位：Claude Code、Copilot 和 Qwen Code 是字符数，其他则是估算的 token 数。以上下文窗口比例给出的上限，按该 Agent 当前模型的窗口比较。Claude Code 是 1M，其 1% 为 30,000 个字符。200K 会话（较旧的模型，或设置了 `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`）只有 6,000 个字符，因此 Claude Code 可能在 `sync` 没有警告的情况下隐藏描述。Codex 的 2% 按 5,440 个 token 比较，即其当前模型中最小的 272K 窗口的比例。Claude Code 自带的 skill 会占用其中约 7,000 个字符，而 skillshare 只计算自己同步的 skill，因此在略低于上限时，Claude Code 就可能已经缩短描述。copilot target 的上限是 VS Code 采用的上限，因为 VS Code 读取同一文件夹；警告会说明这一点，并指出 Copilot CLI 没有文档化的上限。universal target 写入 Codex 当作自己文件夹读取的 `~/.agents/skills`，因此与 Codex 的上限比较；codex target 写入同一文件夹时只比较一次。Antigravity 与 MCP 工具、子代理和工作流共用上限，因此比较时会加上最近一次 [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens) 为该 target 统计的 MCP 工具定义，并列出尚未经实时检查统计的服务器。子代理和工作流不计入。Claude Code 和 VS Code 不会把 `disable-model-invocation: true` 的 skill 列入列表，因此这类 skill 在 claude 和 copilot target 中不计入。Claude Code 单个 skill 的 1,536 个字符上限针对 `description` 和 `when_to_use` 的合计，可用 `skillListingMaxDescChars` 修改；skillshare 只按默认上限计算 `description`。超过 Agent 单个 skill 上限的描述只计到该上限为止：

```
! Skill listing is over the Agent's limit on 1 target
   claude       40,000 characters, limit 30,000 characters (1% of a 1M window)
                lists every skill by name, but shortens or drops descriptions to fit
   Skills from other sources, such as plugins, count toward the same limit.
   Raise it with skills.listing_budget on the global target claude; a global sync writes it to the Agent.
```

这条警告是在 `warn_always_loaded_tokens` 之外额外显示的，`warn_always_loaded_tokens` 对所有 Agent 保持不变。上限在 target 的 [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget) 生效时取该值，否则取 Agent 自己设置中已有的值，再否则取文档记载的默认值；警告会点名前两种来源。全局 target 的 `listing_budget` 在 `sync` 能写入时才生效：值无效、键中已有在 skillshare 之外设置的值，或 codex 和 universal 等两个 target 为同一个键设置了不同的值时，Agent 保留自己的值，比较也使用该值。全局 target 的上限是 Agent 设置中已有的值时，由于 `sync` 不会改动该值，警告会提示在该设置中调高，而不是通过 `listing_budget`。全局 `sync` 会在 Agent 有自己的设置时，把 `listing_budget` 写入该设置：

```
✓ Set skillListingBudgetFraction in /home/me/.claude/settings.json = 0.02 (claude)
```

`sync` 在写入之后才比较，因此警告使用 Agent 此后读取的值。`--dry-run` 会打印 `Would set`，不写入任何内容，并与写入后会留下的值比较。在 skillshare 之外设置或修改过的值绝不会被覆盖：`sync` 会警告 `Skill listing limit not written`，说明应在哪里修改，并与 Agent 继续采用的该值比较。无法读取或写入的键会让本次运行失败，每次写入都会以 `sync listing` 记录到 operations 日志中。每次写入前，`sync` 会把被替换的值保存在 state 目录下的 `listing/backups/` 中，并在写入记录完成前保留 `listing/pending.json` 日志，因此被中断的写入会由下一次 `sync` 完成。在一个 `sync` 写入这些键时启动的另一个 `sync` 会报错停止；`sync` 运行期间被修改的键会保持原样，并使本次运行失败，之后可再次运行 `sync`。`--quiet` 会隐藏比较结果，但不会隐藏写入及其警告。项目 sync 只做比较。仪表盘的 Sync 会写入相同的键，并以 `listing_settings` 返回；写入失败时，其 500 响应中仍会带有该次运行已同步的内容，以及 `listing_error`。

### MCP 工具定义

`skillshare sync mcp` 和 `skillshare sync --all` 在 MCP 步骤之后（即使没有文件改变），还会打印每个 MCP target 的工具定义成本，并在某个 target（或某个 `mcp.projects` 根目录）超过 `warn_mcp_tool_tokens` 时警告。数值来自 [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens)，因此在 live 检查统计过某个 server 之前不会打印任何内容；尚未统计的 server 会被点名，绝不会算作 0：

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K
! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
```

### Quiet Mode

使用 `--quiet` 或 `-q` 来不显示 token 汇总和预算警告：

```bash
skillshare sync --quiet
```

JSON 输出（`--json`）无论是否带 `--quiet` 都始终包含 `context_cost`。上次 `analyze` 统计过该 target 的 skill 使用次数时，其中的 always-loaded 警告还会带有 `unused`（`days`、`unused_skills`、`unused_tokens`）。`context_cost.skill_listing` 列出超过其 Agent 列表上限的 target（`target`、`agent`、`unit`、`listing`、`limit`、`limit_source`（`default`、`listing_budget` 或 `agent setting`）、上限为窗口比例时的 `fraction` 和 `window`、`shared` 以及 `pool_tokens`（`listing` 中包含的 MCP 工具定义）和 `pool_uncounted`（尚未统计的 MCP 服务器）、`reader` 和 `others`（采用该上限的程序，以及读取同一文件夹的其他程序如何列出 skill）、`overflow`、`setting`、`group`（多个 Agent 共用文件夹时，`target` 所属的被分析 target）、`also`（以同一 Agent 设置写入同一文件夹、由这一次比较代表的其他 target）和 `budget_target`（其 `skills.listing_budget` 决定上限的全局 target：通常是该 target 本身，包括有自己 `config_dir` 的账号 target；项目 target 则是该 Agent 的全局 target；当 Agent 没有 skillshare 写入的设置、上限来自项目 target 自己的 `skills.listing_budget`（它只影响比较）、该 target 的 budget 因 `sync` 拒绝或无法写入而不生效，或全局 target 的上限是 Agent 设置中已有的值时，则不提供）），`context_cost.listing_settings` 列出 `sync` 对各 Agent 原生键做了什么（`changes`，其中包含 `targets`、`file`、`key`、`action`（`add`、`update`、`remove`、`unchanged` 或 `conflict`）、`value`、`current` 和 `message`），`context_cost.listing_settings_error` 则说明某个键为何无法读取或写入。

---

## 另请参阅

- [status](/docs/reference/commands/status) —— 显示同步状态
- [diff](/docs/reference/commands/diff) —— 显示差异
- [Targets](/docs/reference/targets) —— 管理 Target
- [Cross-Machine Sync](/docs/how-to/sharing/cross-machine-sync) —— 跨机器同步
- [install](/docs/reference/commands/install) —— 安装 skills
- [Configuration](/docs/reference/targets/configuration#extras) —— Extras 配置参考

`skillshare sync hooks` 只同步 hooks。请见 [hooks](./hooks.md)。
