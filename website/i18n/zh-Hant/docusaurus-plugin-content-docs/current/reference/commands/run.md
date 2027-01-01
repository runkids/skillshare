---
sidebar_position: 3
description: skillshare run 參考。它用某個 target 的帳號啟動其 Agent，原樣傳遞你的參數，並可列出能啟動的 target。
---

# run

在目前資料夾中，用某個 target 的帳號啟動它的 Agent。

```bash
skillshare run claude-work            # 用 claude-work 帳號啟動 Claude Code
skillshare run claude-work -p "hi"    # target 之後的所有內容都交給 Claude Code
skillshare run codex                  # 用預設資料夾啟動 Codex
skillshare run                        # 列出這裡可以啟動的 target
```

`run` 適合同一個 Agent 使用多個帳號的人。它從你已經在同步的[帳號 target](/docs/reference/targets/configuration#agent-config-dir) 讀取資料夾，因此你不必記住每個 Agent 需要哪個變數，也不必替每個帳號寫 shell alias。Agent 會取代 `skillshare` 行程，所以終端機、Ctrl+C 和結束碼都是 Agent 自己的。

:::note Windows
在 Windows 上，skillshare 會一直開著，直到 Agent 結束，再以 Agent 的結束代碼結束。如果 Agent 是由 npm 以外的工具（例如 pnpm）以批次檔安裝的，參數會經過 `cmd.exe`。當 `cmd.exe` 會改動某個參數時，例如參數裡有 `%`，`run` 會停止並說明原因。OpenCode 帳號需要用 npm 安裝的 OpenCode，或在 `cli` 填入 `opencode.exe` 的路徑。
:::

## 選項 {#options}

`run` 自己的選項要放在 target **之前**。target 之後的所有內容都交給 Agent，即使是 `--dry-run`、`-p` 或 `--`。

| 選項 | 說明 |
|--------|-------------|
| `--dry-run`, `-n` | 顯示程式、它的參數，以及將要設定或移除的變數名稱。變數值絕不會印出 |
| `--json` | 不指定 target 時：以 JSON 列出可以啟動的 target |
| `--help`, `-h` | 顯示說明 |

`run` 一律使用全域設定。它不會修改設定，也不會寫入[操作日誌](/docs/reference/commands/log)，因為參數裡可能包含 prompt。

## 可以啟動什麼 {#targets}

`skillshare run` 會列出這樣的 target：它的 Agent 有終端機指令，並且已安裝在這台電腦上。加上 `--json` 時：

```json
{
  "targets": [
    { "name": "claude", "agent": "claude" },
    { "name": "claude-work", "agent": "claude" }
  ]
}
```

- 設定了 [`cli`](/docs/reference/targets/configuration#agent-config-dir) 的帳號會啟動該程式，而不是 Agent 本身的程式。
- 有些工具需要子指令才能開啟 session。Skillshare 會把它加在你的參數之前：`skillshare run goose -r` 會執行 `goose session -r`。
- Skillshare 不知道其終端機指令的工具（例如 Windsurf 編輯器）無法啟動。[受管理專案](/docs/reference/commands/project)的 target（例如 `app@claude`）也無法啟動；請進入專案資料夾，使用 `skillshare run claude`。

## 如何選擇帳號 {#accounts}

| Agent | 為帳號設定 | 移除 |
|-------|--------------------|---------|
| Claude Code | `CLAUDE_CONFIG_DIR` | |
| Codex | `CODEX_HOME` | |
| OpenCode | `OPENCODE_CONFIG_DIR`，OpenCode 2 還會加上 `--standalone` | |
| Pi | `PI_CODING_AGENT_DIR`，以及供 Pi 分支版本 senpi 和 omo 使用的 `SENPI_CODING_AGENT_DIR`、`OMO_CODING_AGENT_DIR` | |
| Oh My Pi，命名 profile | `OMP_PROFILE` | `PI_CONFIG_DIR` |
| Oh My Pi，其他資料夾 | `PI_CODING_AGENT_DIR` | `OMP_PROFILE`, `PI_PROFILE` |
| Muse Code | `XDG_CONFIG_HOME`，以及 `XDG_DATA_HOME`（設定了 `data_dir` 時） | `SKILLSHARE_CONFIG` |

`claude` 這類一般的 target 不會設定上述任何變數。無論啟動哪個 target，如果有變數仍指向你的另一個帳號（例如在 `claude-work` 的 session 裡執行），`run` 也會移除它。指向其他任何資料夾的變數保持原樣。

- **OpenCode** 帳號有各自的設定，但共用一個登入，OpenCode 把它存放在 config 資料夾之外。OpenCode 2 通常在多個終端機之間共用一個背景 server，而該 server 會沿用啟動它時的資料夾。`--standalone` 讓帳號擁有自己的 server。如果你傳入 `--server`，或使用不接受它的子指令，例如 `serve`、`mcp add` 和 `plugin add`，`run` 就不會加上它。帳號不能執行 `service`、`pair`、`machine` 和 `debug heap-dump`，因為它們操作的是共用的 server；請直接用 `opencode` 執行。`acp --login` 也會用到它，請改用 `auth login` 登入。
- **Muse Code** 透過 `XDG_CONFIG_HOME` 找到它的資料夾，它執行的其他工具（例如 `git`、`gh` 和 `skillshare`）也會讀取這個變數。因此在 Muse 帳號的 session 裡，`skillshare`（包括 `skillshare run`）會停在 "config not found"。不要在那裡執行 `skillshare init`，請改用另一個終端機。

## API key 與其他登入方式 {#unset-env}

已 export 的 key 可能優先於帳號自己的登入。例如 Claude Code 可能使用 `ANTHROPIC_API_KEY`，而不是帳號資料夾裡的登入。除非你在 `unset_env` 中列出這些變數，否則 Skillshare 不會動它們：

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
    unset_env: [ANTHROPIC_API_KEY]
```

`unset_env` 只填變數名稱，一般的 target 也可以使用。它只對 `skillshare run` 生效，對你自己啟動的 Agent 無效。用 `--dry-run` 檢查結果：

```console
$ skillshare run --dry-run claude-work -p "hi there"
  Program    /usr/local/bin/claude
  Arguments  -p 'hi there'
  Sets       CLAUDE_CONFIG_DIR
  Removes    ANTHROPIC_API_KEY
```

## 另請參閱

- [某個 Agent 的另一個帳號](/docs/reference/targets/configuration#agent-config-dir)
- [target](/docs/reference/commands/target)
