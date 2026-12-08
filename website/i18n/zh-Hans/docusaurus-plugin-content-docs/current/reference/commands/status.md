---
sidebar_position: 7
---

# status

显示 skillshare 的当前状态：source、tracked 仓库、targets 和版本。

```bash
skillshare status
```

启用 `follow_source_links: true` 时，不可用的第一层来源链接会显示包含链接名称的警告，正常技能仍会列出。使用 `--json` 时，警告写入 stderr，stdout 保持有效的 JSON。

## 何时使用

- 在做出变更后检查所有 Target 是否已同步
- 查看哪些 Target 需要运行 `sync`
- 验证 tracked 仓库是否为最新
- 验证当前生效的 audit 策略（profile、threshold、dedupe mode）
- 检查 CLI 或 skill 更新

## 示例输出

```
Source
  skills    ~/.config/skillshare/skills  43 skills
  agents    ~/.config/skillshare/agents  2 agents

Tracked repositories
✓ _superpowers  15 skills

Targets                        skills                 agents
  claude     ~/.claude/skills  ✓ 43 linked            ✓ 2
  cursor     ~/.cursor/skills  ✓ 43 linked · 1 local  ✓ 2
  gemini     ~/.gemini/skills  ✓ 43 linked            —
  universal  ~/.agents/skills  ✓ 43 linked            —
  all use merge

Extras
  rules     ~/.claude/rules     2 files · merge
  rules     ~/.cursor/rules     2 files · merge
  commands  ~/.claude/commands  1 file · merge
  team      ~/.codex            1 file · symlink
  team      ~/.claude           1 file · import

Audit    default · blocks critical
Version  CLI 0.24.0 · skill 0.21.12
! Skill 0.21.13 is available — run skillshare upgrade --skill && skillshare sync
```

## 各区块说明

### Source

显示 skills 文件夹及其中的 skill 数量。若存在 agents 文件夹，会在第二行显示它和 agent 数量。`.skillignore` 生效时，会多一行显示规则数和被忽略的 skill 数。

Source 与 tracked 仓库按逻辑 skill 计数：对应的代理专用副本算作一个 skill。实体数量不同时，文本输出会同时显示两者，例如 `2 skills, 4 variants`。Target 的 linked/copied 数量仍是该 target 选取的实体条目数。

当同一个 skill 从相同的仓库和路径被安装多次时，source 行会加上数量，例如 `9 skills · 3 installed twice`，JSON 输出中的 `duplicate_count` 即为该数量。运行 [`doctor`](./doctor.md#duplicate-installs) 可查看这些副本。

### Tracked Repositories

列出通过 `--track` 安装的 git 仓库及各自的 skill 数量。`✓` 表示仓库没有未提交的更改；`!` 会附上 `uncommitted changes`，或在无法读取 git status 时附上错误信息。

### Targets

每个 Target 一行：名称、skills 文件夹，以及 skills 和 agents 的状态。表格下方的一行列出正在使用的 sync 模式。

```
Targets                     skills                agents
  claude  ~/.claude/skills  ✓ 8 linked · 2 local  ✓ 8
  cursor  ~/.cursor/skills  ! 6/8 copied          ! 7/8
  copy: cursor · merge: claude
! 2 skills not synced — run skillshare sync
```

**skills 列：**

| 显示 | 含义 |
|------|------|
| `✓ 8 linked` / `✓ 8 copied` | 预期的 skill 都已就位。merge 和 copy 模式按经过 `include`/`exclude` 过滤后的集合计算 |
| `· 2 local` | 该文件夹中你自己的 skill，sync 不会改动它们 |
| `! 6/8 linked` | 部分 skill 尚未同步；status 最后会列出数量和 `sync` 命令。`sync` 有意跳过的 skill（`standard` 或 `prefixed` 命名下名称无效）不计入，因为再次运行 `sync` 也补不上；`sync` 会列出它们 |
| `✓ symlinked` | symlink 模式：整个文件夹链接到 source |
| `! needs sync` | 模式已变更，运行 `sync` 应用 |
| `! has files` / `! not synced yet` | 这个 Target 还没有同步过 |
| `✗ links to …` / `✗ broken link` | 文件夹链接到别处，或链接到不存在的位置 |
| `skills off` | 这个 Target 的 skills 已关闭 |

**agents 列：** `✓ 8` 是已链接的 agent 数量（最新的副本也算作已链接）。`! 7/8` 表示部分缺失，请运行 `skillshare sync agents`。只计算该 Target 会同步的 agent，也就是经过 `.agentignore`、Target 的 agents include/exclude 以及各 agent 的 `targets` frontmatter 之后剩下的。在 copy fallback 中，skillshare 不拥有但内容相同的本地文件会被保留，并计为 `· 1 local`。`—` 表示该 Target 没有 agents 文件夹。没有 agents source 时，此列会省略。

在全局与项目模式中，如果来源有代理变体且 skills target 使用 symlink mode，`status` 与 `doctor` 会发出警告：整个文件夹的链接会暴露所有变体。请使用 merge 或 copy mode，才能自动按代理路由。

### Extras

配置了 extras 时，每个 extra target 各占一行：

```
Extras
  rules     .cursor/rules     4 files · merge
  commands  .claude/commands  3 files · merge
```

每行显示 extra 名称、target 文件夹、文件数量，以及文件实际使用的同步模式：在未开启开发者模式的 Windows 上，链接文件的 target 会显示 `copy`。

### Shared settings

当 `config.yaml` 设置了 [`shared.path`](/docs/reference/targets/configuration#shared) 时，会有一行显示共享设置文件，以及其中 extra 被应用、被 `shared.skip` 跳过、被 `config.yaml` 中同名 extra 覆盖的数量：

```
✓ Shared settings  /home/me/.config/skillshare/config.shared.yaml: 2 applied, 1 skipped, 0 overridden
```

家目录以外的路径会附加 `not portable` 警告。文件无法使用时，该行变为警告，给出原因和位置（extra、键、audit 规则、行），但不显示值；修好之前 `sync extras` 会拒绝执行：

```
! Shared settings  shared settings at /home/me/.config/skillshare/config.shared.yaml unavailable: privacy (rule hardcoded-secret-2) at line 4; repair the shared file
```

原因包括 `missing`、`unreadable`、`parse`、`version`、`newer-section`、`machine-key`、`unknown-key`、`privacy` 和 `entry`。参见[共享文件无法使用时](/docs/how-to/sharing/cross-machine-sync#shared-file-unusable)。

### Audit

一行显示当前生效的 audit 策略（由 CLI flags、项目配置或全局配置解析而来）：profile（`default`、`strict` 或 `permissive`），以及会阻止安装的最低严重级别（默认为 `critical`）。dedupe 模式和分析器只有在不同于默认值（`global` 和全部分析器）时才会列出。

### Version

显示 CLI 和 skill 的版本。有更新的 skill 发布时，会多一行说明如何更新。`.skillignore` 禁用了该 skill、sync 不会把它放进任何 target 时，会多一行说明如何启用。（仅限 global 模式）

## Options

| Flag | 说明 |
|------|------|
| `--json` | 以 JSON 格式输出（用于脚本/CI） |
| `--project, -p` | 使用 project mode |
| `--global, -g` | 使用 global mode |
| `--help, -h` | 显示帮助信息 |

## JSON 输出

```bash
skillshare status --json
```

```json
{
  "source": {
    "path": "~/.config/skillshare/skills",
    "exists": true,
    "skillignore": {
      "active": true,
      "files": [".skillignore", "_team-skills/.skillignore"],
      "patterns": ["test-*", "vendor/"],
      "ignored_count": 2,
      "ignored_skills": ["test-draft", "vendor/lib"]
    }
  },
  "skill_count": 12,
  "variant_count": 17,
  "duplicate_count": 0,
  "tracked_repos": [
    {"name": "_team-skills", "skill_count": 5, "variant_count": 10, "dirty": false},
    {"name": "_personal-repo", "skill_count": 3, "variant_count": 3, "dirty": true}
  ],
  "targets": [
    {
      "name": "claude",
      "path": "~/.claude/skills",
      "mode": "merge",
      "status": "merged",
      "synced_count": 8,
      "include": [],
      "exclude": []
    }
  ],
  "agents": {
    "source": "~/.config/skillshare/agents",
    "exists": true,
    "count": 8,
    "targets": [
      {"name": "claude", "path": "~/.claude/agents", "expected": 8, "linked": 8, "drift": false}
    ]
  },
  "audit": {
    "profile": "DEFAULT",
    "threshold": "CRITICAL",
    "dedupe": "GLOBAL",
    "analyzers": []
  },
  "version": "0.17.0"
}
```

`skill_count` 是逻辑 skill 数；`variant_count` 是实体来源条目数。顶层与每个 tracked 仓库都包含这两个字段。Target 的 `synced_count` 仍是实体数量。

Target 的 `warning` 字符串可指出配置错误（例如在 copy 以外的 mode 使用 `prefixed` naming），或 symlink mode 的代理路由限制；文本会说明如何处理。

`targets` 或 `agents.targets` 中的 Target 可以带有 `filter_warnings`，即 `sync` 为它报告的 include/exclude 问题：不匹配 Source 中任何内容的 include 过滤器，或把 include 过滤器选中的内容全部排除的 exclude 过滤器。文本输出会把它们打印在 targets 表格下方。symlink mode 会忽略过滤器，因此不会出现；Source 无法完整读取时也不会出现。`include` 搭配只由 `*` 组成的 `exclude` 是 sync 会跳过的无效配置，无论哪种 mode 都会以 `invalid config, sync skips this target: ...` 显示在这里。

`config.yaml` 设置了 `shared.path` 时会出现 `shared_file`：`path`（解析后的路径）、`applied`、`skipped`、`overridden` 计数，以及 `warnings`。文件无法使用时，计数为 0，`unavailable` 包含 `path`、`reason` 和 `findings`（每项按已知情况包含 `line`、`column`、`entry`、`key` 或 `rule`，从不包含值）。

无法读取 git status 的 tracked repo 会显示 `"status": "unknown"`，`message` 中包含错误信息；此时 `dirty` 为 false，且没有意义。

`source.skillignore` 字段仅在至少存在一个 `.skillignore` 或 `.skillignore.local` 文件时出现。不存在时：`"skillignore": { "active": false }`。`files` 数组在 `.skillignore.local` 存在时会包含其路径。在文本模式下，当任何 `.skillignore.local` 生效时，`.skillignore` 那一行会显示 `(.local active)`。

JSON 输出在 global mode 和 project mode 下都支持。

## Project Mode

在项目目录中，status 会显示项目的 source、targets 和 extras，路径以项目根目录为基准：

```bash
skillshare status        # 如果存在 .skillshare/ 则自动检测
skillshare status -p     # 显式指定 project mode
```

### 示例输出

```
Source
  skills    .skillshare/skills  3 skills
  agents    .skillshare/agents  4 agents
  .skillignore: 3 patterns, 0 skills ignored

Targets                   skills      agents
  claude  .claude/skills  ✓ 3 linked  ✓ 4
  cursor  .cursor/skills  ✓ 3 linked  ✓ 4
  all use merge

Extras
  rules     .cursor/rules     4 files · merge
  commands  .claude/commands  3 files · merge

Audit    default · blocks critical
```

Project status 不显示 Tracked Repositories 和 Version 区块（这些是仅限 global 的功能）。

## 另请参阅

- [sync](/docs/reference/commands/sync) —— 把 skills 同步到 Target
- [diff](/docs/reference/commands/diff) —— 显示详细差异
- [doctor](/docs/reference/commands/doctor) —— 诊断问题
- [Project Skills](/docs/understand/project-skills) —— Project mode 概念
