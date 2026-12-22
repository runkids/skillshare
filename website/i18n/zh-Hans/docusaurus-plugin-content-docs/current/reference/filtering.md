---
sidebar_position: 3
---

# 过滤参考

三层过滤机制的完整规范，用于控制哪些 Skill 到达哪些 Target。

:::tip 需要快速指南？
参见 [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) 获取场景驱动的指南。
:::

## 概览

| 层级 | 范围 | 设置位置 | 语法 | 评估时机 |
|-------|-------|-------------|--------|-------------|
| `.skillignore` | 对所有 Target 隐藏 | Source 目录或已 track 的仓库根目录 | [gitignore](https://git-scm.com/docs/gitignore) | Discovery |
| SKILL.md `metadata.targets` | 将 Skill 限制到列出的 Target | 各 Skill frontmatter | YAML 列表 | Sync（在 discovery 时解析） |
| Agent `targets` | 将 Agent 限制到列出的 Target | 各 Agent frontmatter | YAML 列表 | Sync（在 discovery 时解析） |
| Target include/exclude | 按 Target、按资源 | `config.yaml` 或 CLI flag | Go [`filepath.Match`](https://pkg.go.dev/path/filepath#Match) glob | Sync |

:::note Sync mode 注意事项
以上三层过滤只适用于 **merge** 和 **copy** Sync 模式。
在 **symlink** 模式下，整个 Source 目录作为一个整体被链接——逐个 Skill 的过滤不会生效。
:::

## 评估顺序与优先级

一个 Skill 必须通过**所有**层级才能到达某个 Target：

1. **`.skillignore`** — 在 discovery 时评估。匹配的 Skill 永远不会进入 sync 流程。
2. **Target include/exclude** — 在 sync 时评估（`FilterSkills`）。Skill 会被发现，但对不匹配的 Target 会被跳过。
3. **SKILL.md `metadata.targets`** — 在 sync 时评估（`FilterSkillsByTarget`）。Skill 被限制到其声明的 Target。

## .skillignore

**位置：**
- Source 根目录：`~/.config/skillshare/skills/.skillignore` — 适用于所有 Skill
- 已 track 的仓库根目录：`_team-repo/.skillignore` — 仅适用于该仓库内部

**语法：** 完整的 [gitignore](https://git-scm.com/docs/gitignore) 语法 —— `*`（单段）、`**`（任意深度）、`?`、`[abc]`、`!pattern`（取反）、`/pattern`（锚定）、`pattern/`（仅目录）。

**`.skillignore.local`：** 放在 `.skillignore` 旁边。规则会追加在基础文件之后——以最后匹配的规则为准。使用 `!pattern` 来取消忽略。不要提交此文件。不含 `/` 的规则会匹配任意深度的同名路径，所以 `!feature-radar` 也会重新启用 `feature-radar/feature-radar`；只想匹配顶层文件夹时写 `!/feature-radar`。Dashboard 会在 **Settings → Files** 显示此文件的规则，被它覆盖的开关会报告为失败。

**CLI 可见性：**

| 命令 | 输出 |
|---------|--------|
| `skillshare sync` | 数量 + Skill 名称 |
| `skillshare status --json` | `source.skillignore` 对象，包含 pattern 和被忽略的列表 |
| `skillshare doctor` | Pattern 数量与被忽略数量 |

📖 [File structure 参考](/docs/reference/appendix/file-structure#skillignore-optional)

## SKILL.md targets 字段 {#skillmd-targets-field}

**格式：** 顶层或嵌套于 `metadata` 之下：

```yaml
# 推荐
metadata:
  targets: [claude, cursor]

# 旧版兼容写法
targets: [claude, cursor]
```

**行为：** 白名单——该 Skill 只会 sync 到列出的 Target。省略此字段表示 sync 到所有 Target。如果 `metadata.targets` 与顶层 `targets` 同时存在，`metadata.targets` 优先。

**Tracked repos：** tracked repo 内的 skill 也可以把 targets 放在 source 的 `.metadata.json`（`target_overrides`，早期的 dashboard 会写入）中，而不是它的 SKILL.md，因此 clone 保持干净，`update` 也能照常运行。该设置优先于 skill 的 `metadata.targets`；其中的空列表表示所有 target。

**Dashboard 编辑：** Skills 页面 [target 开关](/docs/reference/commands/ui)中的 **Remove the targets limit** 只会删除文件 frontmatter 里的 `targets` 那几行（对于 tracked repo 内的 skill，则改为把覆盖设置为空列表）；其他字段、换行格式和正文都保持原样。frontmatter 的写法无法这样安全编辑时，dashboard 会拒绝并保持文件不变，例如 frontmatter 前面有其他文字、`---` 行有缩进或缺少结尾的 `---` 行、`metadata` 是 YAML alias 或含有非字符串的 key、最外层 mapping 整体缩进，或 flow 写法的 `metadata: {...}` 中 target 列表不是 `[a, b]` 这种形式。遇到这种情况，请直接在文件中编辑 `targets`。

### Tracked repo 中的 Agent 专用变体 {#agent-specific-variants-in-tracked-repositories}

```text
# skills/<agent>/<技能路径>：仓库内任意位置
_team/internal/skills/claude/review/SKILL.md
_team/internal/skills/codex/review/SKILL.md

# <agent>/skills/<技能路径>：仅限仓库根目录
_team/claude/skills/review/SKILL.md
_team/codex/skills/review/SKILL.md
```

Tracked repo 可以用上面任一种布局为各个 Agent 提供不同的说明。只有至少两个 Agent 在同一位置提供相同的技能路径时，这些副本才算同一 Skill 的变体；只有一个 Agent 提供的副本是普通 Skill。Agent 文件夹可以使用 `claude-code` 等别名，但同一 Agent 的多个别名只算一个 Agent。如果 `<agent>/skills/` 下一层存放 Skill 的文件夹本身以 Agent 名称或别名命名（如 `agents`、`pi`、`warp`、`continue`），则按 `skills/<agent>/` 布局处理；因此 `claude/skills/agents/planner` 和 `codex/skills/agents/planner` 仍是普通 Skill，会同步到所有 Target。逻辑 Skill 由仓库、Agent 前的完整路径和 Agent 后的完整路径共同确定。忽略其中一个 Agent 的副本，不会让另一个变成普通 Skill。

**merge/copy：** 每个 Target 只获得自己 Agent 的副本；没有对应副本的 Target 一份也不会得到。设置了 `agent: codex` 的 Target（例如第二个 Codex 账户）会获得 Codex 副本。同一组中有多个匹配同一 Agent 的别名变体时会跳过并提示，需用过滤器或覆盖设置明确选择。`universal` 的行为取决于布局：

- `<agent>/skills/`：`universal` 会获得仓库自身 `agents/skills/` 或 `universal/skills/` 文件夹中的副本。只有在没有这种副本时，它才会获得全局 skills 文件夹为 `~/.agents/skills` 的 Agent（如 Codex、Warp、Zed）的副本；如果有多份这样的副本，`universal` 一份也不会得到，sync 会发出警告。
- `skills/<agent>/`：仅有 `universal` 时不会获得 Codex 副本。

**`--into`：** 安装到某个 Agent 文件夹下的仓库（例如使用 `--into claude/skills`）只归该 Agent 使用：其中的普通 Skill 会同步到 `claude`，不会同步到 `codex`。这里按 Target 名称判断，因此第二个账户的 Target 不会获得它们，而与该 Agent 共用内置 skills 文件夹的 Target 会获得。如果仓库自身带有变体，则由仓库内的 Agent 文件夹决定这些变体的去向。`agy` 现在是 `antigravity-cli` 的别名，因此 Source 中 `agy/skills/` 下的 Skill（包括用 `--into agy/skills` 安装的仓库）现在只同步到 Antigravity CLI 以及与它共用内置 skills 文件夹的 Target，不再同步到所有 Target。

路由优先级为：Source 的 `.metadata.json` Target 覆盖 > 非空 frontmatter targets > 变体 Agent 推断 > 原有主机路径推断。空的 Source 覆盖表示所有 Target；显式 Target 声明保留原有匹配规则。`.skillignore` 和 include/exclude 仍按物理路径生效。未知 Agent、`shared`/`default` 及 tracked repo 外的布局保留普通发现行为，不推断回退。

`status` 和 dashboard 的 Source/仓库总数按逻辑 Skill 计数：两个 Skill 的四份文件显示为 `2 skills, 4 variants`。JSON 的 `skill_count`/`skillCount` 是逻辑数量；`variant_count`/`variantCount` 及 Target API 的 `sourceVariantCount` 是启用的物理文件总数，也包含普通 Skill。资源列表、操作 ID、Sync 结果和上下文成本仍按物理文件计算。

**symlink：** 整个目录暴露给 Target，无法按变体路由；需要选择 Agent 时请使用 merge/copy。共用目标目录的 Target 也无法隔离不同选择，原有路径冲突提示仍适用。Source 文件保持不变；现有 prefixed copy 命名仍可能改写副本的 `name:`。此功能不执行 sparse checkout。

升级后的首次 merge/copy sync 会从各 Target 中移除以前放入、但自动路由不再为其选中的副本。如果 Target 的 Agent 没有对应副本，所有副本都会被移除。CLI/服务器会发出警告，dry-run 时也一样。Source 文件保持完整。

要恢复某份副本，请把它相对于 Source 的路径加入 Source 的 [`.metadata.json`](/docs/reference/appendix/file-structure) 中的 `target_overrides`，然后再次 sync：

```json
"target_overrides": { "_team/claude/skills/review": ["claude", "kiro"] }
```

该列表会取代这份副本的自动路由，因此请列出所有应获得它的 Target；空列表表示所有 Target。Target 栏显示有效路由（包括推断），不代表生产者声明了该字段。

**别名：** Target 名称支持别名。`claude` 会匹配配置为 `claude-code` 的 Target。参见 [Supported Targets](/docs/reference/targets/supported-targets)。

📖 [Skill format — targets 字段](/docs/understand/skill-format#targets)

**Agent** 也通过 Agent frontmatter 中顶层的 `targets` 列表支持相同的白名单机制。没有该字段的 Agent 会 sync 到所有支持 Agent 的 Target。参见 [Agents — Agent File Format](/docs/understand/agents#agent-file-format)。

## Target include/exclude 过滤器 {#target-includeexclude-filters}

**通过 CLI 设置：**

```bash
# Skill
skillshare target claude --add-include "team-*"
skillshare target cursor --add-exclude "legacy-*"
skillshare target claude --remove-include "team-*"

# Agent
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare target claude --remove-agent-include "team-*"
```

**存储位置：** `config.yaml` 中，Skill 对应 `targets.<name>.include` / `targets.<name>.exclude`，Agent 对应 `targets.<name>.agents.include` / `targets.<name>.agents.exclude`。

**语法：** Go [`filepath.Match`](https://pkg.go.dev/path/filepath#Match) glob 模式，匹配扁平化的资源名称。Skill 使用扁平化的 Skill 名称（例如 `_team__frontend__ui`）；Agent 使用扁平化的 `.md` 文件名。

| 支持 | 不支持 |
|-----------|--------------|
| `*`（任意字符） | `**`（递归） |
| `?`（单个字符） | `{a,b}`（花括号展开） |
| `[abc]`（字符类） | |

**优先级：** 当 `include` 和 `exclude` 同时设置时，先应用 `include`，再应用 `exclude`。同时命中两者的资源会被排除。

**可视化编辑器：** `skillshare ui` → Target 页面 → **编辑筛选**（还没有筛选时是 **设置筛选**）。

📖 [Target 命令](/docs/reference/commands/target#target-filters-includeexclude) · [过滤行为示例](/docs/reference/commands/sync#filter-behavior-examples) · [Configuration](/docs/reference/targets/configuration#include--exclude-target-filters)

## 另请参阅

- [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) — 场景驱动的操作指南
