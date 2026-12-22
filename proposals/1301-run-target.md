# Feature Proposal: Start a target's Agent with `skillshare run`

Tracking issue: [#1301](https://github.com/runkids/skillshare/issues/1301).

## Problem

A **target** is a place Skillshare syncs to. An **Agent** is the tool that reads it, such
as Claude Code or Codex. An **account target** is a second config directory of an Agent,
with an optional `cli` naming another executable to use for it:

```yaml
targets:
  claude: {}
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
```

1. The user runs `skillshare sync`, and Skillshare fills `~/.claude-work`.
2. To start Claude Code there, they type `CLAUDE_CONFIG_DIR=~/.claude-work claude`, or
   keep an alias for it on every machine. It repeats what the config already says.
3. If the shell exports `ANTHROPIC_API_KEY`, the issue reports that Claude Code can use
   the key instead of that account's login. Each alias has to clear it.
4. Another tool, such as the Herdr panel in
   [#1304](https://github.com/runkids/skillshare/issues/1304), must rebuild the command.
   `target list --json` gives it no Agent, config directory or `cli`.

## Proposed Solution

Add one command that reads the global config, where account targets live:

```bash
skillshare run claude-work                      # Claude Code on the work account
skillshare run claude-work --continue "fix it"  # everything after the target is Claude's
skillshare run claude                           # the plain target
skillshare run                                  # list what can be started; --json for tools
skillshare run --dry-run claude-work --continue # show what would run, start nothing
```

**Arguments.** `run` reads its own options (`--dry-run`/`-n`, `--json`, `--help`) only
before the target. Everything after it, even `--`, `-p` or `--dry-run`, reaches the Agent
unchanged. The Agent starts in the caller's current folder.

**Program.** An account target uses its `cli` if set, and fails if that is missing. Otherwise
the Agent's own command runs. A target name is not always a program (`universal`, `cursor`),
so `targets.yaml` gains a `command` field, first for the Agents whose CLI Skillshare already
runs for plugins: claude, codex, opencode, pi, omp, muse, copilot, grok and antigravity-cli
(`agy`). Any other target gets an error saying it cannot be started.

**Environment.** The Agent gets the caller's environment with these changes, in order:

1. Remove the names in a new optional target key, `unset_env`. Plain targets can use it too.
2. Remove any variable that points at a configured account's folder, so a shell opened for
   one account does not leak into another.
3. Set the account's own variables, such as `CLAUDE_CONFIG_DIR` or `CODEX_HOME`. A plain
   target sets none.

For step 3 above, the user adds `unset_env: [ANTHROPIC_API_KEY]` under `claude-work`.

**List and dry run.** The list holds only targets whose program is found on this machine.
Name and Agent are enough for a panel to show `Claude · work`. The dry run prints variable
names, never their values.

```text
$ skillshare run
claude         claude
claude-work    claude
$ skillshare run --json
{"targets":[{"name":"claude","agent":"claude"},{"name":"claude-work","agent":"claude"}]}
$ skillshare run --dry-run claude-work --continue "fix it"
Executable:  /usr/local/bin/claude
Arguments:   "--continue" "fix it"
Sets:        CLAUDE_CONFIG_DIR
Removes:     ANTHROPIC_API_KEY
```

**Process.** On macOS and Linux the Agent replaces the `skillshare` process (`syscall.Exec`),
so the terminal, signals and exit code are the Agent's own. Windows has no equivalent: there
`run` would start a child in the same terminal, leave Ctrl+C to it and return its exit code.

**What it builds on.** `Account.env` and `Service.run` in `internal/plugin` already work out
the variables and the program for plugin commands. They would be shared, not copied, and
extended to OMP accounts and to Muse accounts without `data_dir`, which plugin commands skip.
`config.LoadReadOnly` reads the config without writing. `run` would also skip the startup
migrations and update notice (`skipMaintenance` in `main.go`), and write no operation log
entry, because arguments can hold prompts.

The rest is help, five shell completions, the config schema, docs with translations, and the
built-in skill. No dashboard change, no new dependency, and existing configs stay valid.
One limit: a Muse account is selected with `XDG_CONFIG_HOME`, which also moves Skillshare's
own config, so running `skillshare` inside that session needs `SKILLSHARE_CONFIG` set.

## Alternatives Considered

- Aliases or wrapper scripts: work today, with the repetition in steps 2 and 3.
- Separate launcher files, as [livery](https://github.com/bowd/livery) has: the account
  target already holds the same facts.
- Always removing API keys: some users log in with one, so `unset_env` is opt-in.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines), mostly completions, docs and tests.

This PR adds only the proposal. Out of scope: storing credentials, login flows, secret
references ([#1249](https://github.com/runkids/skillshare/issues/1249)) and the Herdr panel.

## Open Questions

1. Should Skillshare start Agents at all, or stop at syncing them?
2. What should `skillshare run claude` do when the shell already exports `CLAUDE_CONFIG_DIR`?
   Either way, a value that is an account's folder is removed.
   - **Keep a folder the user moved (recommended).** With
     `CLAUDE_CONFIG_DIR=~/dotfiles/claude`, Claude Code starts there, on the user's usual
     login. Skillshare's MCP and hook sync already follow such a folder for the plain target.
     Skills and agents for `claude` still sync to `~/.claude`.
   - **Always use the built-in folder.** The same user gets `~/.claude`, which may be logged
     out. In exchange, `run claude` means the same folder in every shell, the most literal
     reading of the issue's "on its default directory".
3. Which other Agents should get a `command`, for example Gemini CLI or Cursor's CLI?
4. Should the first version include Windows? Agents installed by npm start through `.cmd`
   files there, and passing every argument through those unchanged is not verified.
5. Does OpenCode's login follow `OPENCODE_CONFIG_DIR`? This is not verified. If it does not,
   an OpenCode account target would separate settings but not logins.
