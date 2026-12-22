---
sidebar_position: 4
---

# analyze

分析每个 target 中 skills 的上下文窗口用量和 skill 质量。

```bash
skillshare analyze                    # 交互式 TUI（默认）
skillshare analyze claude             # 单个 target 的详情
skillshare analyze --verbose          # 描述最长的 10 个 skill
skillshare analyze --json             # 机器可读输出
skillshare analyze -p                 # Project mode
```

## 何时使用

### 优化上下文预算

找出哪些 skills 消耗了最多的上下文窗口 token：

```bash
skillshare analyze           # 交互式浏览所有 target
```

### 跨 Target 比较

查看不同 target（例如 Claude 与 Cursor）之间上下文用量的差异：

```bash
skillshare analyze           # 在 TUI 中按 Tab 切换 target
```

### 检查 Skill 质量

找出缺少字段、描述过短，或没有触发短语的 skills：

```bash
skillshare analyze           # TUI 中会出现 lint 图标（✗/⚠）
```

### 找出从未使用的 Skills

查看最近 30 天内加载过哪些 skills，以及哪些只是占用上下文：

```bash
skillshare analyze claude --no-tui    # 有多少 skills 没人加载过
```

### CI/脚本化

获取机器可读的上下文指标和 lint 结果：

```bash
skillshare analyze --json | jq '.targets[].always_loaded.estimated_tokens'
skillshare analyze --json | jq '.targets[].skills[] | select(.lint_issues | length > 0)'
skillshare analyze --fail-on error      # exit 1 when a skill has a lint error
```

## 它做了什么

`analyze` 为每个 skill 计算两层上下文开销：

1. **Always loaded** —— 来自 SKILL.md frontmatter 的 `name + description`（每次请求都会为 skill 匹配加载到上下文中）
2. **On-demand** —— frontmatter 之后的 skill 正文（仅在该 skill 被触发时加载）

token 估算使用 `chars / 4` 作为近似值。

每个 target 都按照工具实际看到的内容计算：

- **merge / copy 模式**：通过 target 的 include/exclude 和 `targets:` 筛选的 source skills，去掉 `.skillignore` 停用的项目，再加上原本就在 target 文件夹中、并非来自 source 的 skills（JSON 中标为 `local`）。target 中的隐藏文件夹不计入，因为 agent 加载 skills 时也会跳过它们，例如 Claude Code 放在 `.trash` 的旧副本。skillshare 管理的副本，以及 Codex 在 `~/.codex/skills` 安装内建 skills 的 `.system` 文件夹，仍然计入。在 Claude target 上，Claude Code 从 claude.ai 同步到 `synced/<id>/skill-creator` 的 skill，在文本输出和 dashboard 中显示为 `skill-creator (claude.ai)`。JSON 保留完整的 `name`。
- **symlink 模式**：整个 source 文件夹，包括被 `.skillignore` 排除的 skills（JSON 中标为 `disabled`），因为 symlink 本来就会让工具看到它们。

### Skill 质量 Lint

除了 token 分析之外，`analyze` 还会对每个 skill 运行一个内置的 lint 引擎。lint 规则检查 SKILL.md 的结构和描述质量，并在 TUI 和 JSON 输出中直接展示问题。

| 规则 | 严重程度 | 检查内容 |
|------|----------|----------------|
| `missing-name` | error | `name` 字段为空或缺失 |
| `missing-description` | error | `description` 字段为空或缺失 |
| `empty-body` | error | skill 正文（frontmatter 之后）为空 |
| `description-too-short` | warning | 描述不足 50 个字符 |
| `description-too-long` | warning | 描述超过 1024 字符的目标上限 |
| `description-near-limit` | warning | 描述介于 900–1024 字符之间 |
| `body-too-long` | warning | Skill 正文（front matter 之后）超过 500 行；请把细节移到参考文件中 |
| `no-trigger-phrase` | warning | 描述缺少触发短语（例如 "Use when…"） |
| `unreadable-skill-file` | error | 无法读取 SKILL.md（例如链接失效） |
| `description-over-token-budget` | warning | name 和描述超过约 300 个估算 token |
| `body-over-token-budget` | warning | Skill 正文超过约 5000 个估算 token（Agent Skills 规范建议的上限） |
| `hidden-files` | warning | Skill 文件夹顶层有以点开头的文件或文件夹（git 的文件、`.skillignore`、`.DS_Store` 等系统元数据文件，以及配置中 `ignore:` 规则排除在同步之外的文件除外） |
| `symlinks` | warning | Skill 文件夹顶层有链接；复制或安装到别处后可能无法解析 |

在 TUI 中，存在 lint 问题的 skills 会在名称旁显示 ✗（error）或 ⚠（warning）图标。详情面板包含一个 **Quality** 区块，列出所有 findings。

### Skill 使用情况 {#skill-usage}

对于 Claude Code、Codex、Pi 和 Oh My Pi（OMP）target，`analyze` 还会显示每个 skill 在最近 30 天内被加载的次数。如果某个 skill 的描述每次对话都会加载、却从未被使用，那么当 target 超出上下文预算时，它就是最先该停用的候选。

这些次数来自这些工具本来就保存在这台电脑上的会话日志：

| 工具 | 读取的日志 | 什么算作一次使用 |
|------|-----------|----------------------|
| Claude Code | `~/.claude/projects/` | Claude 加载该 skill，或者你输入 `/skill-name`。两者分开统计 |
| Codex | `~/.codex/sessions/` | Codex 读取该 skill 的 `SKILL.md` |
| Pi | `~/.pi/agent/sessions/`，以及 `PI_CODING_AGENT_SESSION_DIR` 指向的文件夹（未设置时为 Pi 全局 `settings.json` 中绝对路径或以 `~` 开头的 `sessionDir`） | Pi 读取该 skill 的 `SKILL.md` |
| Oh My Pi | `~/.omp/agent/sessions/`，或 `PI_CODING_AGENT_DIR` 指向的文件夹 | OMP 读取 `skill://<name>`，或该 skill 的 `SKILL.md`。子代理会话也会计入 |

`analyze` 只读取这些日志。它不安装任何 hook，不修改工具的任何文件，也不向任何地方发送数据：它把日志文件名以及在其中找到的 skill 文件夹和时间保存在 skillshare 的缓存文件夹（`usage/`）中，因此下次运行只读取有变化的日志。这个文件夹可以放心删除。第二个账号的 target 会读取它自己 config 目录中的日志。

阅读这些数字时需要了解：

- 一次使用会算在加载该 skill 的文件夹所属的 target 上，因此 project target 统计的是从该项目 skill 文件夹加载的次数，global target 统计其余的。一次加载可能同时算在不止一个 target 上。Codex 记录的是 skill 实际所在的文件夹，而不是 target 的文件夹，因此链接到同一个 source 的两个 Codex target 都会计入它；共用同一个文件夹的 target，例如 `codex` 和 `universal`（两者都是 `~/.agents/skills`），也都会计入从该文件夹加载的次数。每个这样的 target 会在 **Also counted for** 下列出其他的 target，终端 UI 中该 skill 的详情和仪表板表格下方的说明也一样；把它们的次数相加，这些加载就会被重复计算。
- 对于工具本身没有可读日志的 target，例如 `universal`（`~/.agents/skills`），会显示上述工具中读取其文件夹的那些加载：Codex、Pi 和 OMP 会读取 `~/.agents/skills`，Claude Code 不会。这些工具的第二个账号若配置成自己的 target，其日志也会计入。同样读取该文件夹的其他工具（例如 Cursor）没有 `analyze` 能读取的日志，所以它们的加载不会被统计，只有它们使用的 skill 会显示为未使用。这样的 target 不区分 `by_user` 和 `by_agent`，其未使用那一行会列出读取了哪些工具的日志（`from omp, pi logs`）。在仪表板的 **Context** 页面，表格下方的说明会显示这些工具的图标。
- 日志能回溯多久，取决于工具保留多久。Claude Code 默认会在 30 天后删除对话记录。
- 用 `--session-dir`，或用相对路径、项目级 `sessionDir` 保存的 Pi 会话，Skillshare 无从得知这些文件夹，因此不会读取。
- 最近 30 天内没有任何会话的 target 完全不显示使用情况，因为“没有数据”不等于“未使用”。上述工具都不读取的 target（例如 Cursor 的 `~/.cursor/skills`）显示与以前相同。
- `analyze` 无法读取的日志会被视为没有数据，绝不会让命令失败。

在文本输出中，有未使用 skills 的 target 会多出一行，`--verbose` 还会在列出的每个 skill 后加上次数：

```
claude · 16 skills
  Always loaded        ~1,132 tokens
  On-demand max        ~163,826 tokens
  Not used in 30 days  9 skills, ~669 tokens

  Largest descriptions
    browser-agent  ~243 tokens · not used
    code-review    ~37 tokens · 14 uses
```

在 TUI 中，所选 skill 的详情会多出一行 **Used**。在 dashboard 中，Context 页面会多出 "最近 30 天" 列、未使用 skills 的数量，以及 "没用到" 过滤器。点击“最近 30 天”可按使用次数排序，点击“按需”可按正文 token 数排序。再次点击同一列可切换升序或降序。按使用次数排序时，没有使用数据的 skill 始终排在最后。

## 交互式 TUI

在 TTY 上，`analyze` 会打开交互式界面，一次查看一个 target：左侧是按 token 用量排序的 skills，右侧是所选 skill 的 token 明细、lint 问题和描述。打开 skill 会显示文件原文（含 front matter），可以直接对照 lint 问题。按键列在界面底部。使用 `--no-tui` 改为输出纯文本。[共享指令文件](#shared-instruction-files)会在关闭 TUI 后输出。TUI 不显示 MCP 工具定义；请用 `--no-tui` 或 `--json` 查看。

### 颜色编码

token 消耗等级使用每个 target 各自动态计算的百分位阈值：

| 颜色 | 含义 |
|-------|---------|
| 🔴 红色 | P75+（消耗最高的前 25%） |
| 🟡 黄色 | P25–P75（中间的 50%） |
| 🟢 绿色 | 低于 P25（最低的 25%） |

## 示例输出

### 默认（--no-tui）

```
claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Add -v for the 10 largest descriptions
```

### 共享指令文件 {#shared-instruction-files}

不带 `--filter` 运行时，还会列出[共享 `AGENTS.md`](/docs/how-to/daily-tasks/sharing-instructions) 文件的估算 token 数：先列出所有共享文件，无论是否已连接到 target，再列出每个 target 所连接的文件：

```
All shared instruction files
  house     ~412 tokens
  go        ~380 tokens
  notes     ~95 tokens

Shared instruction files
  claude    ~412 tokens
    house   ~412 tokens
    go      ~380 tokens (drift, not in total)
```

target 的合计只计入已同步的文件，其他文件会标出状态。在项目中，通过 import 行、链接或回退读取 `./AGENTS.md` 的 target 也会包含放在那里的文件，两处都放的文件只计一次。源文件无法读取时，只显示状态，不显示数字。target 自己的指令内容、共享文件所导入的文件，以及 rules 文件夹都不计入。带 target 参数时，只列出该 target 的文件，即使它没有 skill。在 global 模式下，没有自己的 target、而是通过 `universal` 读取 skills 的工具（例如 Codex），只要连接了共享文件也会列出，但不能用作 target 参数。

### MCP 工具定义 {#mcp-tool-definitions}

对整个 source 运行（不带 target 参数，也不带 `--filter`）时，还会加上 MCP server 的工具定义，按 MCP target 分别统计（即 `mcp.targets` 中的 Agent，例如 `claude`、`codex` 或 `cursor`，它们与 skill target 是两个独立的列表）：

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K

! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
  1 MCP server not counted yet; run skillshare mcp check --live
```

数值来自 [`mcp check --live`](/docs/reference/commands/mcp#probe-servers-live)，它会估算每个 server 的工具名称、描述和输入 schema；`analyze` 不会启动任何 server。没有被任何 live 检查统计过的 server 会列为未统计，绝不会算作 0。一次都没有统计过时，`analyze` 会输出 `MCP tool definitions have not been counted yet; run skillshare mcp check --live`。每个位置各自成组：全局列表，以及每个 `mcp.projects` 根目录，该根目录的分组还包含该项目没有关闭的全局 server，因为 Agent 在那里也会载入它们。工具策略不会被套用，因此总数是上限值。警告使用 [`context_budget.warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget)。

### Verbose

```
skillshare analyze --verbose

claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Largest descriptions
    my-big-skill   ~180 tokens
    another-skill  ~120 tokens
    …
```

### 单个 Target

传入一个 target 名称会自动启用 verbose 输出：

```bash
skillshare analyze claude
```

### 按 Group 过滤

```bash
# 查看所有 frontend skills 的总 token 开销
skillshare analyze claude --json --filter frontend

# 预先填充 TUI 中的搜索框
skillshare analyze --filter marketing
```

## Options

| Flag | 说明 |
|------|------|
| `[target]` | 显示单个 target 的详情（自动启用 verbose） |
| `--verbose`, `-v` | 显示每个 target 描述最长的 10 个 skill |
| `--no-tui` | 关闭交互式 TUI，改为打印纯文本 |
| `--project`, `-p` | 分析 project 级 skills（`.skillshare/`） |
| `--global`, `-g` | 分析 global 级 skills（`~/.config/skillshare`） |
| `--filter <text>` | 按名称/路径子串过滤 skills |
| `--fail-on <severity>` | 有 skill 存在 `error` 或 `warning` 及以上级别的 lint 问题时以退出码 1 结束；不启动 TUI |
| `--json` | 以 JSON 格式输出（用于脚本/CI） |
| `--help`, `-h` | 显示帮助信息 |

`--fail-on` 会检查 source 中所有未被 `.skillignore` 禁用的 skill，包括不会同步到任何 target 的 skill。指定 target 参数时检查该 target 的 skill，`--filter` 可进一步缩小两者的范围。纯文本输出会列出导致失败的问题；使用 `--json` 时输出不变，只有退出码不同。

:::tip 自动检测
如果既没有指定 `--project` 也没有指定 `--global`，skillshare 会自动检测：如果当前目录存在 `.skillshare/config.yaml`，默认使用 project mode；否则使用 global mode。
:::

## JSON 输出

```bash
skillshare analyze --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "skill_count": 7,
      "always_loaded": {
        "chars": 1448,
        "estimated_tokens": 362
      },
      "on_demand_max": {
        "chars": 88,
        "estimated_tokens": 22
      },
      "skills": [
        {
          "name": "my-skill",
          "description_chars": 180,
          "description_tokens": 45,
          "body_chars": 400,
          "body_tokens": 100,
          "usage": {
            "count": 14,
            "by_user": 2,
            "by_agent": 12,
            "last_used": "2026-11-27T08:13:20Z"
          },
          "lint_issues": [
            {
              "rule": "no-trigger-phrase",
              "severity": "warning",
              "category": "format",
              "message": "Description lacks trigger phrases (e.g. 'Use when...'); agents may not know when to invoke this skill"
            }
          ]
        }
      ],
      "usage": {
        "days": 30,
        "who": true,
        "unused_skills": 3,
        "unused_tokens": 410
      }
    }
  ]
}
```

没有 lint 问题的 skills 会省略 `lint_issues` 字段。

只有当 target 有[使用数据](#skill-usage)时才会出现 `usage`：在 target 上，它汇总最近 `days` 天内未使用的 skills，以及这些 skills 每次都会加载的 token；在每个 skill 上，它给出加载次数，未使用的 skill 为 `count: 0`。`who` 表示这些次数是否区分 `by_user`（你输入了 skill 名称）和 `by_agent`（工具加载了它）；只有 Claude Code 的日志能区分。对于工具本身不保留日志的 target（例如 `universal`），`from` 列出读取了哪些工具的日志。target 和每个 skill 上的 `shared` 列出也计入了其中部分相同加载的其他 target。没有 `usage` 的 target 或 skill 表示没有数据，这与未使用不是一回事。

不带 `--filter` 运行时还会加上 `instructions`，即每个 target 所连接的[共享指令文件](#shared-instruction-files)及其 `status`；如果也不带 target 参数，还会加上列出所有共享文件的 `instruction_files`。两者为空时都会省略；源文件无法读取的文件没有 `estimated_tokens`：

```json
"instructions": [
  {
    "name": "claude",
    "estimated_tokens": 412,
    "files": [
      { "name": "house", "estimated_tokens": 412, "status": "synced" },
      { "name": "go", "estimated_tokens": 380, "status": "drift" }
    ]
  }
],
"instruction_files": [
  { "name": "house", "estimated_tokens": 412 },
  { "name": "go", "estimated_tokens": 380 },
  { "name": "notes", "estimated_tokens": 95 }
]
```

对整个 source 运行时还会加上一个 `mcp` 对象；没有任何 MCP target 接收 server 时省略：

```json
"mcp": {
  "budget": 30000,
  "groups": [
    {
      "target": "claude", "agent": "claude", "tokens": 6750, "measured": 4,
      "servers": [
        { "name": "github", "tools": 26, "tokens": 3276, "checked": "2026-11-25T08:30:00Z" }
      ]
    }
  ]
}
```

`root`（`mcp.projects` 文件夹）会设在项目分组上。来自项目的 server 带有 `project`；只有 live 检查统计过它时才有 `checked`，没有 `checked` 时 `tokens` 不是统计值。分组的 `tokens` 是已统计 server 的总和，`measured` 是这类 server 的数量。

## Project Mode

```bash
skillshare analyze -p                  # project skills 的交互式 TUI
skillshare analyze -p --verbose        # verbose 文本输出
skillshare analyze -p claude           # 单个 target 的详情
skillshare analyze -p --json           # JSON 输出
```

## 过滤

使用 `--filter` 把结果缩小到某个子集的 skills。该过滤器对 skill 的相对路径（包含 group 目录）执行不区分大小写的子串匹配。

例如，如果你用 `--into frontend` 安装了 skills：
- `--filter frontend` 匹配 `frontend/` group 下的所有 skills
- `--filter react` 匹配路径中包含 "react" 的任意 skill

在 TUI 模式下，`--filter` 会预先填充过滤输入框。你也可以用 `/` 键交互式地开始过滤。

在 JSON 模式下，输出会包含一个带汇总 token 计数的 `filtered_summary`：

```json
{
  "filter": "frontend",
  "matched_count": 5,
  "total_count": 50,
  "filtered_summary": {
    "always_loaded": { "chars": 2400, "tokens": 600 },
    "on_demand": { "chars": 8000, "tokens": 2000 },
    "total": { "chars": 10400, "tokens": 2600 }
  },
  "skills": [...]
}
```

对有[使用数据](#skill-usage)的 target，输出还会有 `usage`，只统计匹配筛选的 skill。

当搜索或过滤生效时，Web UI 也会显示一个动态的 token 汇总栏。

## Budget Warnings

当配置了 `context_budget` 阈值时，如果任何 target 超出预算（MCP 工具定义看 `warn_mcp_tool_tokens`），`analyze` 会显示一条警告。配置细节参见 [sync — Context Cost](/docs/reference/commands/sync#context-cost)。

不带 `--filter` 时，文本输出（`--no-tui`，或没有终端时）也会像 [`sync` 一样](/docs/reference/commands/sync#skill-listing-limits)，在某个 target 的 skill 列表超过其 Agent 自身上限时发出警告，`--json` 则在 `skill_listing` 中列出这些 target。`analyze` 只做比较，绝不写入 Agent 的设置。TUI 会在按键列表上方的提示行中，为当前打开的 target 显示这条警告，仪表盘的 **Context** 页面则把它显示在该 target 的合计上方。

## 另请参阅

- [list](/docs/reference/commands/list) —— 查看已安装的 skills
- [audit](/docs/reference/commands/audit) —— 扫描 skills 的安全威胁
- [tui](/docs/reference/commands/tui) —— 开关交互式 TUI
