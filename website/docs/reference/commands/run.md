---
sidebar_position: 3
description: Reference for skillshare run, which starts a target's Agent on that target's account, passes your arguments through unchanged, and lists the targets you can start.
---

# run

Start a target's Agent in the current folder, on that target's account.

```bash
skillshare run claude-work            # Claude Code on the claude-work account
skillshare run claude-work -p "hi"    # everything after the target goes to Claude Code
skillshare run codex                  # Codex on its default folder
skillshare run                        # list the targets that can be started here
```

`run` is for people who use more than one account of an Agent. It reads the folder from the [account target](/docs/reference/targets/configuration#agent-config-dir) you already sync to, so you do not have to remember which variable each Agent needs or write a shell alias for each account. The Agent takes the place of the `skillshare` process, so the terminal, Ctrl+C and the exit code are the Agent's own.

:::note Windows
On Windows, skillshare stays open until the Agent ends, then exits with the Agent's exit code. An Agent that was installed as a batch file by something other than npm, such as pnpm, gets its arguments through `cmd.exe`. When `cmd.exe` would change an argument, for example one with a `%`, `run` stops and says so. An OpenCode account needs the OpenCode that npm installs, or the path of its `opencode.exe` in `cli`.
:::

## Options {#options}

Options for `run` go **before** the target. Everything after the target goes to the Agent, even `--dry-run`, `-p` or `--`.

| Option | Description |
|--------|-------------|
| `--dry-run`, `-n` | Show the program, its arguments, and the names of the variables it would set or remove. Values are never printed |
| `--json` | Without a target: list the targets that can be started, as JSON |
| `--help`, `-h` | Show help |

`run` always uses the global config. It does not change the config or write to the [operation log](/docs/reference/commands/log), because arguments can hold a prompt.

## What can be started {#targets}

`skillshare run` lists the targets whose Agent has a terminal command and is installed on this computer. With `--json`:

```json
{
  "targets": [
    { "name": "claude", "agent": "claude" },
    { "name": "claude-work", "agent": "claude" }
  ]
}
```

- An account with [`cli`](/docs/reference/targets/configuration#agent-config-dir) starts that program instead of the Agent's own.
- Some tools need a subcommand to open a session. Skillshare adds it before your arguments: `skillshare run goose -r` runs `goose session -r`.
- A tool whose terminal command Skillshare does not know, such as the Windsurf editor, cannot be started. Neither can the targets of a [managed project](/docs/reference/commands/project), such as `app@claude`; go to the project folder and use `skillshare run claude`.

## How the account is selected {#accounts}

| Agent | Set for an account | Removed |
|-------|--------------------|---------|
| Claude Code | `CLAUDE_CONFIG_DIR` | |
| Codex | `CODEX_HOME` | |
| OpenCode | `OPENCODE_CONFIG_DIR`, and `--standalone` with OpenCode 2 | |
| Pi | `PI_CODING_AGENT_DIR`, and `SENPI_CODING_AGENT_DIR` and `OMO_CODING_AGENT_DIR` for the Pi forks senpi and omo | |
| Oh My Pi, a named profile | `OMP_PROFILE` | `PI_CONFIG_DIR` |
| Oh My Pi, another folder | `PI_CODING_AGENT_DIR` | `OMP_PROFILE`, `PI_PROFILE` |
| Muse Code | `XDG_CONFIG_HOME`, and `XDG_DATA_HOME` with `data_dir` | `SKILLSHARE_CONFIG` |

A plain target such as `claude` gets none of these. For every target, `run` also removes a variable that still points at another of your accounts, for example when you run it inside a session of `claude-work`. A variable that points at any other folder stays as it is.

- **OpenCode** accounts have their own settings but share one login, which OpenCode keeps outside the config folder. OpenCode 2 normally shares one background server between terminals, and that server keeps the folder it was started with. `--standalone` gives the account a server of its own. `run` leaves it out when you pass `--server`, and for subcommands that do not take it, such as `serve`, `mcp add` and `plugin add`. An account cannot run `service`, `pair`, `machine` or `debug heap-dump`, because they work on the shared server; use `opencode` itself for those. `acp --login` uses it too, so log in with `auth login` instead.
- **Muse Code** finds its folder through `XDG_CONFIG_HOME`, which other tools it runs, such as `git`, `gh` and `skillshare`, read too. In a session of a Muse account, `skillshare`, including `skillshare run`, therefore stops with "config not found". Do not run `skillshare init` there; use another terminal.

## API keys and other logins {#unset-env}

An exported key can win over the account's own login. Claude Code, for example, can use `ANTHROPIC_API_KEY` instead of the login in the account's folder. Skillshare leaves such variables alone unless you name them in `unset_env`:

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
    unset_env: [ANTHROPIC_API_KEY]
```

`unset_env` holds variable names only and works on a plain target as well. It applies to `skillshare run`, not to an Agent you start yourself. Check the result with `--dry-run`:

```console
$ skillshare run --dry-run claude-work -p "hi there"
  Program    /usr/local/bin/claude
  Arguments  -p 'hi there'
  Sets       CLAUDE_CONFIG_DIR
  Removes    ANTHROPIC_API_KEY
```

## See also

- [Another account of an Agent](/docs/reference/targets/configuration#agent-config-dir)
- [target](/docs/reference/commands/target)
