# Feature Proposal: Start a target's Agent with `skillshare run`

Tracking issue: [#1301](https://github.com/runkids/skillshare/issues/1301).

## Problem

A **target** is a place Skillshare syncs to. An **Agent** is the tool that reads it, such as
Claude Code or Codex. An **account target** is a second config directory of an Agent, with an
optional `cli` naming another executable to use for it:

```yaml
targets:
  claude: {}
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
```

1. The user runs `skillshare sync`, and Skillshare fills `~/.claude-work`.
2. To start Claude Code there, they type `CLAUDE_CONFIG_DIR=~/.claude-work claude` or keep an
   alias on every machine, repeating what the config already says.
3. If the shell exports `ANTHROPIC_API_KEY`, the issue reports that Claude Code can use the key
   instead of that account's login. Each alias has to clear it.
4. A tool such as the Herdr panel in [#1304](https://github.com/runkids/skillshare/issues/1304) must
   rebuild the command: `target list --json` gives it no Agent, config directory or `cli`.

## Proposed Solution

Add one command that reads the global config, where account targets live:

```bash
skillshare run claude-work                      # Claude Code on the work account
skillshare run claude-work --continue "fix it"  # everything after the target is Claude's
skillshare run claude                           # the plain target
skillshare run                                  # list what can be started; --json for tools
```

**Arguments.** `run` reads its own options only before the target. Everything after it, even `--`,
`-p` or `--dry-run`, reaches the Agent unchanged. `--dry-run` (`-n`) needs a target and `--json`
only applies to the list; using them otherwise is a usage error that starts nothing. The Agent
starts in the caller's current folder.

**Program.** An account target uses its `cli` if set, and fails if that is missing. Otherwise the
Agent's own command runs. Only Agents on a fixed list can be started: claude, codex, opencode, pi,
omp, muse, copilot, grok and antigravity-cli (`agy`), found as plugin commands find them. Aliases
such as `claude-code` and `oh-my-pi` count as the built-in name, both as a target and as an
account's `agent` (`config.CanonicalTargetName`, `config.ScanAgent`). Any other target gets an
error saying it cannot be started.

**Environment.** The Agent gets the caller's environment with these changes, in order:

1. Remove the names in a new optional target key, `unset_env`. Plain targets can use it too. An
   entry that is not a valid variable name, such as `ANTHROPIC_API_KEY=`, stops `run` before
   launch with an error naming the target and the entry.
2. Remove what is left from another account's shell. For each variable step 3 would set to a folder
   for any configured account, remove that same variable if it still names that folder. Folders are
   compared as sync does (`utils.SameDir`), so symlinks and trailing slashes do not matter. Any
   other value stays, and no other variable, such as `HOME`, is touched.
3. Set the account's own variables, such as `CLAUDE_CONFIG_DIR` or `CODEX_HOME`. A plain target
   sets none. An OMP account also blanks `OMP_PROFILE` and `PI_PROFILE`, because an active OMP
   profile overrides `PI_CODING_AGENT_DIR`. A Muse account without `data_dir` leaves
   `XDG_DATA_HOME` as inherited.

To clear the API key from step 3 of the problem, the user adds `unset_env`:

```yaml
  claude-work:  # agent and config_dir as above
    unset_env: [ANTHROPIC_API_KEY]
```

**List and dry run.** The list holds only targets whose program is found on this machine; a tool
starts one with `skillshare run <name>`. The dry run, here with the `unset_env` above, starts
nothing and prints variable names, never their values.

```text
$ skillshare run --json
{"targets":[{"name":"claude","agent":"claude"},{"name":"claude-work","agent":"claude"}]}
$ skillshare run --dry-run claude-work --continue "fix it"
Executable:  /usr/local/bin/claude
Arguments:   "--continue" "fix it"
Sets:        CLAUDE_CONFIG_DIR
Removes:     ANTHROPIC_API_KEY
```

**Process.** The Agent replaces the `skillshare` process (`syscall.Exec`), so the terminal, signals
and exit code are its own. The first version supports macOS and Linux. On Windows, `run` exits with
an error. `run` skips the startup migrations and update notice, and writes no operation log entry,
because arguments can hold prompts.

**What it builds on.** `run` would share `Account.env` and `Service.run` in `internal/plugin`, which
work out variables and programs for plugin commands, and add OMP accounts and Muse accounts without
`data_dir`. For those Muse accounts `Account.env` must stop setting `XDG_DATA_HOME`, which would
become the current folder. `accountEnv` there decides which accounts get plugins, so OMP stays out
of it; `mcp.AccountEnv` already has OMP's variable.

**Limits.**

- An OpenCode account has its own settings but shares the default login. OpenCode keeps logins under
  `XDG_DATA_HOME`, which `OPENCODE_CONFIG_DIR` does not move.
- A Muse account is selected with `XDG_CONFIG_HOME`, which also moves Skillshare's own config and
  targets such as plain `muse` and OpenCode. Do not run `skillshare` in that session, even with
  `SKILLSHARE_CONFIG` set.
- An older Skillshare that saves the config drops `unset_env`.

## Alternatives Considered

- Launcher files, as [livery](https://github.com/bowd/livery) has: the target holds the same facts.
- Always removing API keys: some users log in with one, so `unset_env` is opt-in.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines), mostly completions, docs and tests.

Out of scope: storing credentials, login flows, secret references
([#1249](https://github.com/runkids/skillshare/issues/1249)) and the Herdr panel.

## Open Questions

1. Should Skillshare start Agents at all, or stop at syncing them?
2. What should `run claude` do if `CLAUDE_CONFIG_DIR` is already set to a non-account folder?
   - **Keep a folder the user moved (recommended).** With `CLAUDE_CONFIG_DIR=~/dotfiles/claude`,
     Claude Code starts there, on the user's usual login. Skillshare's MCP, hook and plugin sync
     already follow that folder; skills and agents for `claude` still sync to `~/.claude`, as when
     typing `claude`. `unset_env: [CLAUDE_CONFIG_DIR]` selects the built-in folder.
   - **Always use the built-in folder.** The same user gets `~/.claude`, perhaps logged out, but the
     same folder in every shell, as the issue's "on its default directory" literally says. Clearing
     every such variable needs no account matching, but leaves synced files behind, and for Muse
     means removing `XDG_CONFIG_HOME`.
3. Which other Agents should be on the list, for example Gemini CLI or Cursor's CLI?
4. Is macOS and Linux enough at first? Windows needs a child process, rules for what outlives it,
   and verified argument passing through npm's `.cmd` files.
