---
sidebar_position: 3
description: skillshare run 参考。它用某个 target 的账号启动其 Agent，原样传递你的参数，并可列出能启动的 target。
---

# run

在当前文件夹中，用某个 target 的账号启动它的 Agent。

```bash
skillshare run claude-work            # 用 claude-work 账号启动 Claude Code
skillshare run claude-work -p "hi"    # target 之后的所有内容都交给 Claude Code
skillshare run codex                  # 用默认文件夹启动 Codex
skillshare run                        # 列出这里可以启动的 target
```

`run` 适合同一个 Agent 使用多个账号的人。它从你已经在同步的[账号 target](/docs/reference/targets/configuration#agent-config-dir) 读取文件夹，因此你不必记住每个 Agent 需要哪个变量，也不必为每个账号写 shell alias。Agent 会取代 `skillshare` 进程，所以终端、Ctrl+C 和退出码都是 Agent 自己的。

:::note Windows
在 Windows 上，skillshare 会一直开着，直到 Agent 结束，再以 Agent 的退出码退出。如果 Agent 是由 npm 以外的工具（例如 pnpm）以批处理文件安装的，参数会经过 `cmd.exe`。当 `cmd.exe` 会改动某个参数时，例如参数里有 `%`，`run` 会停止并说明原因。OpenCode 账号需要用 npm 安装的 OpenCode，或在 `cli` 填入 `opencode.exe` 的路径。
:::

## 选项 {#options}

`run` 自己的选项要放在 target **之前**。target 之后的所有内容都交给 Agent，即使是 `--dry-run`、`-p` 或 `--`。

| 选项 | 说明 |
|--------|-------------|
| `--dry-run`, `-n` | 显示程序、它的参数，以及将要设置或移除的变量名称。变量值绝不会打印出来 |
| `--json` | 不指定 target 时：以 JSON 列出可以启动的 target |
| `--help`, `-h` | 显示帮助 |

`run` 始终使用全局配置。它不会修改配置，也不会写入[操作日志](/docs/reference/commands/log)，因为参数里可能包含 prompt。

## 可以启动什么 {#targets}

`skillshare run` 会列出这样的 target：它的 Agent 有终端命令，并且已安装在这台电脑上。加上 `--json` 时：

```json
{
  "targets": [
    { "name": "claude", "agent": "claude" },
    { "name": "claude-work", "agent": "claude" }
  ]
}
```

- 设置了 [`cli`](/docs/reference/targets/configuration#agent-config-dir) 的账号会启动该程序，而不是 Agent 本身的程序。
- 有些工具需要子命令才能打开会话。Skillshare 会把它加在你的参数之前：`skillshare run goose -r` 会运行 `goose session -r`。
- Skillshare 不知道其终端命令的工具（例如 Windsurf 编辑器）无法启动。[受管理项目](/docs/reference/commands/project)的 target（例如 `app@claude`）也无法启动；请进入项目文件夹，使用 `skillshare run claude`。

## 如何选择账号 {#accounts}

| Agent | 为账号设置 | 移除 |
|-------|--------------------|---------|
| Claude Code | `CLAUDE_CONFIG_DIR` | |
| Codex | `CODEX_HOME` | |
| OpenCode | `OPENCODE_CONFIG_DIR`，OpenCode 2 还会加上 `--standalone` | |
| Pi | `PI_CODING_AGENT_DIR`，以及供 Pi 分支版本 senpi 和 omo 使用的 `SENPI_CODING_AGENT_DIR`、`OMO_CODING_AGENT_DIR` | |
| Oh My Pi，命名 profile | `OMP_PROFILE` | `PI_CONFIG_DIR` |
| Oh My Pi，其他文件夹 | `PI_CODING_AGENT_DIR` | `OMP_PROFILE`, `PI_PROFILE` |
| Muse Code | `XDG_CONFIG_HOME`，以及 `XDG_DATA_HOME`（设置了 `data_dir` 时） | `SKILLSHARE_CONFIG` |

`claude` 这类普通的 target 不会设置上述任何变量。无论启动哪个 target，如果有变量仍指向你的另一个账号（例如在 `claude-work` 的会话里执行），`run` 也会移除它。指向其他任何文件夹的变量保持原样。

- **OpenCode** 账号有各自的设置，但共用一个登录，OpenCode 把它保存在配置文件夹之外。OpenCode 2 通常在多个终端之间共用一个后台 server，而该 server 会沿用启动它时的文件夹。`--standalone` 让账号拥有自己的 server。如果你传入 `--server`，或使用不接受它的子命令，例如 `serve`、`mcp add` 和 `plugin add`，`run` 就不会加上它。账号不能执行 `service`、`pair`、`machine` 和 `debug heap-dump`，因为它们操作的是共用的 server；请直接用 `opencode` 执行。`acp --login` 也会用到它，请改用 `auth login` 登录。
- **Muse Code** 通过 `XDG_CONFIG_HOME` 找到它的文件夹，它运行的其他工具（例如 `git`、`gh` 和 `skillshare`）也会读取这个变量。因此在 Muse 账号的会话里，`skillshare`（包括 `skillshare run`）会停在 "config not found"。不要在那里执行 `skillshare init`，请改用另一个终端。

## API key 和其他登录方式 {#unset-env}

已 export 的 key 可能优先于账号自己的登录。例如 Claude Code 可能使用 `ANTHROPIC_API_KEY`，而不是账号文件夹里的登录。除非你在 `unset_env` 中列出这些变量，否则 Skillshare 不会动它们：

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
    unset_env: [ANTHROPIC_API_KEY]
```

`unset_env` 只填变量名称，普通的 target 也可以使用。它只对 `skillshare run` 生效，对你自己启动的 Agent 无效。用 `--dry-run` 检查结果：

```console
$ skillshare run --dry-run claude-work -p "hi there"
  Program    /usr/local/bin/claude
  Arguments  -p 'hi there'
  Sets       CLAUDE_CONFIG_DIR
  Removes    ANTHROPIC_API_KEY
```

## 另请参阅

- [某个 Agent 的另一个账号](/docs/reference/targets/configuration#agent-config-dir)
- [target](/docs/reference/commands/target)
