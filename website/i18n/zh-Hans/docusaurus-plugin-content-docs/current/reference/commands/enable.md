---
sidebar_position: 5
---

# enable / disable

临时启用或禁用 skills，而不将其删除。

```bash
skillshare disable draft-*          # 按模式禁用
skillshare enable draft-*           # 重新启用
skillshare disable "frontend/**"    # 禁用某个文件夹中的所有 skill
skillshare disable my-skill -p      # Project mode
```

## 何时使用

- 临时将某个 skill 从同步中隐藏，而不卸载它
- 在所有 targets 中静音某个草稿或实验性的 skill
- 从 list TUI 中用 `t` 键切换 skills 的启用/禁用状态

## 工作原理

`disable` 会向 `.skillignore` 添加一个模式；`enable` 则将其移除。被禁用的 skills 仍保留在 source 目录中，但会被排除在 `sync` 和 `collect` 之外。

skill 名称指向所有位于同名文件夹中的 skill，因此 `enable inner` 会同时作用于 `group/inner` 和 `other/inner`。像 `group/inner` 这样的确切路径，或像 `group__inner` 这样的 flat name，只指向该 skill。对于名称指向的每个 skill，`enable` 也会移除其路径那一行（list TUI 和 dashboard 写入的行），因此 `enable inner` 也会移除 `group/inner`；每个 `✓` 行显示实际写入或移除的那一行。如果输入的名称作为一行能匹配该 skill，`disable` 会按输入写入；flat name 无法被任何一行匹配，因此会改为写入该 skill 的路径。

若某个名称同时是顶层 skill 的路径，则只指向该 skill。不含 `/` 的一行会在任意深度匹配该名称，因此当同名文件夹中还有另一个 skill 时（例如 `tdd` 与 `matt-pocock/tdd` 并存），`disable tdd` 会写入 `/tdd`，它只匹配顶层。`enable tdd` 会移除这两行。

如果不含通配符的 skill 或 agent 名称或路径没有匹配项，`disable` 会在写入任何规则前以状态码 1 退出。以 `!` 开头的名称或路径也会做同样的检查。`enable` 也是如此，除非 ignore 文件中有该名称对应的行，因此仍可移除已删除的 skill 留下的行。`enable` 还会忽略名称末尾的 `/`，除非 ignore 文件中有这样写的行。

skill 和 agent（`--kind agent`）的 glob 即使当前没有匹配项也会保存，方便应用到以后安装的资源。只有不以 `!` 开头的 glob 才会显示匹配数量，零匹配时用 `!` 提醒。`disable --dry-run` 会列出这些 glob 匹配的路径，不写入规则。以 `!` 开头的规则会重新纳入匹配的资源。

```mermaid
flowchart LR
    DIS["skillshare disable my-skill"]
    IGN[".skillignore += my-skill"]
    SYNC["sync skips my-skill"]
    DIS --> IGN --> SYNC
```

```mermaid
flowchart LR
    EN["skillshare enable my-skill"]
    IGN[".skillignore -= my-skill"]
    SYNC["sync includes my-skill"]
    EN --> IGN --> SYNC
```

:::tip
启用或禁用之后，运行 `skillshare sync` 将更改应用到 targets。
:::

## 选项

| 标志 | 描述 |
|------|-------------|
| `<name\|pattern>` | 一个或多个 skill 名称或 glob 模式（例如 `draft-*`、`frontend/**`） |
| `--project, -p` | 使用 project 的 `.skillignore`（`.skillshare/skills/.skillignore`） |
| `--global, -g` | 使用 global 的 `.skillignore`（`~/.config/skillshare/.skillignore`） |
| `--dry-run, -n` | 预览而不写入 |
| `--json` | 以 JSON 输出 |
| `--help, -h` | 显示帮助 |

当既未指定 `-p` 也未指定 `-g` 时会自动检测模式（与其他命令相同）。

## JSON 输出

`--json` 只输出一个 JSON 文档，不输出行、sync 提示或 dry-run 横幅；在 global 和 project 模式下都是如此。

```bash
skillshare disable my-draft --json
```

```json
{
  "results": [
    {"name": "my-draft", "success": true, "disabled": true}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

| 字段 | 含义 |
|-------|---------|
| `results[].name` | 与输入完全一致的参数 |
| `results[].success` | 该参数已应用，或已处于请求的状态 |
| `results[].disabled` | 该参数让 skill 处于的状态：`disable` 后为 `true`，`enable` 后为 `false`。对于模式，它描述的是写入的规则，与文本输出一致，而不是每个匹配的 skill：`disable "!draft-*"` 写入一条重新纳入规则并报告 `false`。失败的参数报告原状态，即使它指向的部分 skill 已被更改 |
| `results[].error` | 参数失败的原因（例如另一条规则使其保持原状态）。当一个名称指向多个 skill 且只有部分被阻挡时，其余 skill 仍会被更改，消息以 `applied to N of M;` 开头，后接每个被阻挡的路径及原因 |
| `results[].matched` | 对于不以 `!` 开头的 `disable` glob，为文本输出 `(N skills matched)`（使用 `--kind agent` 时为 `(N agents matched)`）中的数量。零匹配的 glob 仍会写入其行，并报告 `"matched": 0` |
| `summary.updated` | 写入了行且未失败的参数 |
| `summary.unchanged` | 已处于请求状态的参数 |
| `summary.failed` | 失败的参数，包括其他 skill 已被更改的名称 |
| `ignore_file` | 写入的 ignore 文件。使用 `--kind agent` 时以 `.agentignore` 结尾 |
| `dry_run` | 使用 `--dry-run` 时为 `true` |

每个参数对应一个结果，按输入顺序排列。glob 会报告匹配数量。

```bash
skillshare disable "draft-*" --json
```

```json
{
  "results": [
    {"name": "draft-*", "success": true, "disabled": true, "matched": 2}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

`--dry-run` 不写入任何内容，报告与实际运行相同的结果和 summary，包括会被其他规则阻挡的参数，但退出状态仍为 0。glob 会在 `matches` 中列出会匹配的路径（与文本预览相同）。

```bash
skillshare disable "draft-*" --dry-run --json
```

```json
{
  "results": [
    {"name": "draft-*", "success": true, "disabled": true, "matched": 2, "matches": ["draft-one", "draft-two"]}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": true
}
```

当所有参数都成功或无需更改时，命令以退出码 0 结束；任一参数失败时以退出码 1 结束。即使有参数失败，仍会输出文档，该结果带有 `error`，并计入 summary 的 `failed`。

```json
{
  "results": [
    {"name": "draft-one", "success": false, "disabled": true, "error": "still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it"}
  ],
  "summary": {"updated": 0, "unchanged": 0, "failed": 1},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

在写入任何内容之前发生的错误（未知标志、未提供名称、名称没有匹配项、config 加载错误等）只输出错误对象，并以退出码 1 结束。

```bash
$ skillshare disable missing --json
{"error": "no skill matches \"missing\""}
```

## 示例

```bash
# 禁用单个 skill
$ skillshare disable my-draft
✓ my-draft  added to .skillignore

Next
  skillshare sync  apply the change

# 按 glob 模式禁用
$ skillshare disable "experimental-*"
! experimental-*  added to .skillignore (0 skills matched)

Next
  skillshare sync  apply the change

# 重新启用
$ skillshare enable my-draft
✓ my-draft  removed from .skillignore

Next
  skillshare sync  apply the change

# 预览而不写入
$ skillshare disable my-skill --dry-run
  my-skill  would be added to ~/.config/skillshare/skills/.skillignore

Dry run — nothing was written

# 预览显示实际运行的结果：将移除的每一行（包括路径行），
# 或 skill 保持不变的原因
$ skillshare enable inner --dry-run
  inner        would be removed from ~/.config/skillshare/skills/.skillignore
  group/inner  would be removed from ~/.config/skillshare/skills/.skillignore

Dry run — nothing was written

# 已经被禁用
$ skillshare disable my-draft
! my-draft  already disabled
```

## 由其他规则决定时

`disable` 和 `enable` 只写入或删除一行，但其他规则仍可能决定 skill 的状态：像 `draft-*` 这样的 glob、像 `frontend/` 这样的文件夹规则、`.skillignore.local` 中的 `!` 规则，或 tracked repo 自己的 `.skillignore`。写入后，skillshare 会按 `skillshare list` 显示的状态检查你指定的每个 skill 或 agent。如果仍处于原来的状态，会输出一行 `✗` 并指出要编辑的文件，然后以状态码 1 退出：

```bash
$ skillshare enable draft-one

✗ could not enable draft-one: still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it
```

若有多个被阻挡，每个都会有自己的 `✗` 行。已生效的更改会保留并以 `✓` 显示，操作日志会将这次运行记为 `partial`。如果 `disable` 写入的行对它指定的每个 skill 都被 `!` 规则覆盖，这一行会被移除，ignore 文件保持原样。

glob 会作为一行写入或移除。匹配数量只计算这条规则的匹配项，其他规则仍会影响匹配到的 skill 最终是否被禁用。

## 禁用整个文件夹

`disable`/`enable` 使用与 `.skillignore` 相同的 glob 语法，因此没有单独的“group”标志——将模式指向文件夹，其中的所有 skill 就会一并被切换。

```bash
# 禁用 frontend/ 下的所有 skill（任意深度）
$ skillshare disable "frontend/**"
✓ frontend/**  added to .skillignore (3 skills matched)

Next
  skillshare sync  apply the change

# 重新启用整个文件夹
$ skillshare enable "frontend/**"
✓ frontend/**  removed from .skillignore

Next
  skillshare sync  apply the change
```

:::tip 给模式加上引号
始终用引号包裹文件夹模式（`"frontend/**"`），这样你的 shell 就不会在 skillshare 看到之前展开 `*`。
:::

`frontend/**` 会向 `.skillignore` 写入一行，并持续覆盖你之后添加到该文件夹中的任何内容。使用**相同**的模式执行 `enable` 会移除那一行。如果想改为禁用单个 skill，请按名称列出它们（`skillshare disable a b c`）。完整的 glob 参考（`*`、`**`、`?`、`[abc]`、`!negation`、锚定的 `/`、仅目录的 `pattern/`）参见 [.skillignore pattern syntax](/docs/reference/filtering#skillignore)。

## TUI 切换

你也可以在 `skillshare list` TUI 中启用或禁用 skills。更改会立即写入 `.skillignore`。如果其他规则让 skill 保持原状态，该行不会改变，按键行会显示与 CLI 相同的 `✗` 信息。在 TUI 或 dashboard 启用 skill 时，也会移除 `skillshare disable <name>` 写入的文件夹名称行，除非这一行也匹配这次没有要启用的 skill。

## .skillignore 在哪里？

| 模式 | 路径 |
|------|------|
| Global | `~/.config/skillshare/skills/.skillignore` |
| Project | `.skillshare/skills/.skillignore` |

该文件会在首次执行 `disable` 时自动创建。

## Agent 支持

使用 `--kind agent` 来启用或禁用 agents。这会写入 `.agentignore` 而不是 `.skillignore`：

```bash
skillshare disable --kind agent draft-reviewer     # 禁用一个 agent
skillshare enable --kind agent draft-reviewer      # 重新启用
skillshare disable --kind agent "experimental-*"   # 按模式禁用
```

`.agentignore` 的每一行匹配的是文件名（包含 `.md`）。不带 `.md` 的名称如果对应到同名文件的 agent，写入时会自动补上 `.md`，因此 `draft-reviewer` 会写入 `draft-reviewer.md`。使用 agent 的 frontmatter `name` 时则写入其路径，因此对 `rev.md` 执行 `disable --kind agent critic` 会写入 `rev.md`。如果顶层存在 `critic.md`，`critic` 就指该 agent；否则，如果另一个 agent 也声明了 `critic`，或者是子文件夹中的 `critic.md`，`enable` 和 `disable` 会以状态码 1 退出，不做任何更改，并列出这些路径；请改用其中一个路径，或用 `critic.md` 指定所有使用该文件名的 agent。

| 模式 | `.agentignore` 路径 |
|------|---------------------|
| Global | `~/.config/skillshare/agents/.agentignore` |
| Project | `.skillshare/agents/.agentignore` |

关于 agent 管理的背景信息，参见 [Agents](/docs/understand/agents)。

## 另请参阅

- [list](./list.md) — 查看被禁用的 skills，并用 `t` 键切换
- [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) — 所有过滤层
- [.skillignore](/docs/reference/filtering#skillignore) — 模式语法
- [sync](./sync.md) — 在 enable/disable 之后应用更改
- [Agents](/docs/understand/agents) — Agent 概念
