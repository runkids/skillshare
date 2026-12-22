# Feature Proposal: Share session history and memory between accounts

Tracking issue: [#1302](https://github.com/runkids/skillshare/issues/1302).

## Problem

An *account target* is a second config directory of one Agent, for example `skillshare target add claude-work --agent claude --config-dir ~/.claude-work`. The *plain target* is the Agent's default directory, here `claude` with `~/.claude`.

`sync` gives both accounts the same skills and other managed resources, but the Agent's own session history and memory stay separate. Someone with two saved logins, each in its own config directory, who switches between them in one project and runs `claude --resume` finds neither the other account's sessions nor its memory of the project.

`extras memory` shares only Markdown notes that Skillshare owns. The workaround is linking the Agent's folders by hand. Which entries are safe to link differs per Agent, and nothing notices a linked login file.

## Proposed Solution

### Config

A *session group* is a set of targets of one Agent that share that Agent's history folders:

```yaml
targets:
  claude:
    session_group: work
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
    session_group: work
```

- Global config only, and only Claude Code and Codex at first.
- Groups are per Agent: Claude Code and Codex targets that both say `work` are in two groups.
- A group with one member does nothing. A target without the key behaves as today, apart from the `doctor` check below.
- No new dependency.

### Shared and private entries

The lists would live beside each Agent's definition in `internal/config/targets.yaml`, with their sources. `sync` links only shared entries, private entries must never be links, and anything on neither list, including settings, is left alone. A test keeps the lists from overlapping.

| Agent | Shared folders | Private entries |
|---|---|---|
| Claude Code | `projects` (session transcripts and the memory Claude keeps per project), `file-history` (snapshots for undoing edits), `plans`, `tasks`, `agent-memory` (subagent memory) | `.credentials.json`, `.claude.json` (at `~/.claude.json` for the plain target) |
| Codex | `sessions`, `archived_sessions` | `auth.json`, `.credentials.json` (MCP logins), `secrets`, `memories`, `memories_v2` |

Claude Code sources: [directory reference](https://code.claude.com/docs/en/claude-directory), [credential storage](https://code.claude.com/docs/en/authentication#credential-management). Codex sources, at 0.179.0: [`auth.json`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/login/src/auth/storage.rs#L178), [`.credentials.json`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/config/src/types.rs#L176), [`secrets`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/secrets/src/local.rs#L207).

[livery](https://github.com/bowd/livery/blob/ef50edcbb3879bac8e423083c8ce2f70d53a4038/internal/launcher/drivers.go#L288), a launcher with session groups, shares more. This proposal leaves out:

- **Claude Code `sessions`, `session-env`, `todos`, `teams`.** `sessions` tracks running processes. `session-env` holds variables saved by hooks, which can include secrets. `todos` is no longer written. A [team's config](https://code.claude.com/docs/en/agent-teams) is removed when its session ends normally.
- **Codex databases.** They sit directly in the account's directory unless [`sqlite_home` or `CODEX_SQLITE_HOME`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/core/src/config/mod.rs#L4702) moves them.
- **Single files.** Linking a file on Windows needs Developer Mode or administrator rights, and Codex [replaces `session_index.jsonl`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/rollout/src/session_index.rs#L112) when it removes a session name, which would break a link. Prompt recall (`history.jsonl`) and Codex session names stay per account.

**Codex memory cannot be shared this way**, a gap against the issue. Codex [refuses a `memories` folder that is a link](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/memories/write/src/lib.rs#L138). It also [deletes session summaries](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/memories/write/src/storage.rs#L80) that are missing from the account's own database, so two accounts would delete each other's. Codex also [will not clear `memories_v2`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/memories/write/src/control.rs#L17) when it is a link.

### Where the data lives

The group's *home* is one member's own directory. The others link their shared folders to it, so no history moves.

- The home is the only member that already has history, meaning a shared folder that is real (not a link) and not empty.
- If no member has history, the home is the plain target, or else the first member by name.
- Skillshare records the home and the links in its state directory. A recorded home does not change on its own. The record is versioned, and a newer version is refused. Each link is recorded before it is made, so a later `sync` can remove it even if this one is interrupted.

For example, `~/.claude` has months of sessions and `~/.claude-work` is new. `sync` links `~/.claude-work/projects` to `~/.claude/projects`, so the work login sees the old sessions.

### What `sync` does

`sync` checks the whole group before it writes anything:

| It finds | It does |
|---|---|
| Two members with history | Refuses the group and names each folder with history. The user picks which account's to keep (the home's, if one is recorded), moves the other's named folders out of its config directory and runs `sync` again |
| Claude Code members whose user `settings.json` files differ in `cleanupPeriodDays` (missing means 30) | Refuses the group and names each value |
| A private entry that is a link, two members that are the same directory, or a missing home | Refuses the group |
| A shared folder in the home that is itself a link | Refuses the group. The config directory itself may be a link |
| Another member's directory is missing | Skips that member and names it |
| A shared folder that is missing or empty in a member | Creates it in the home if needed, then links to it |
| A link that already points at the home's folder, made by hand | Records it, so leaving the group removes it like any other |
| A link in another member that points somewhere else | Reports it and leaves it |

A refused group is left unchanged and makes `sync` fail, but skills and other groups still sync. `--dry-run` shows the plan, and `--force` does not override a refusal. The dashboard's sync uses the same code. Links use the existing `createLink`, which makes junctions on Windows.

### Showing, leaving and checking a group

- `target <name>` shows the group, the home's path and the linked folders.
- A member leaves when its key is cleared (at the next `sync`) or its target removed. Skillshare removes only recorded links that still point where it recorded. The data stays in the home, and the account that left starts empty.
- If the home leaves, it keeps the data and the group dissolves: Skillshare names the accounts that lose access, removes its recorded links, moves nothing and forgets the home. Members that keep the key form a new group at the next `sync`.
- Renaming a group is leaving it and joining another. If every member is renamed, the old group dissolves, and the next `sync` picks the same home again if only it has history.
- `doctor` reports a private entry that is a link in every Claude Code and Codex target, grouped or not.
- Usage counts, which read session logs, must count a shared folder once; `sourcesFor` compares paths as written today. The split between the group's accounts is lost.

### What users should know

- Each login can read the other's transcripts.
- Claude Code [deletes transcripts](https://code.claude.com/docs/en/settings-reference#cleanupperioddays) older than `cleanupPeriodDays`, including other accounts'. The values are compared only when `sync` runs, so a later change can still delete shared history.
- Resuming one session in two terminals at once [can lose messages](https://code.claude.com/docs/en/sessions#branch-a-session).
- `claude purge` [exits with status 1](https://code.claude.com/docs/en/changelog) when `projects` is a link and lists what to delete by hand.
- An account that sets [`autoMemoryDirectory`](https://code.claude.com/docs/en/memory#storage-location) keeps its memory outside the group.
- Skillshare does not look for a token in a linked `settings.json`.
- Deleting the home directory deletes the group's history.

## Alternatives Considered

- **One config directory, a different credential per run.** This shares history and memory with no Skillshare change. A gateway needs only its URL and `ANTHROPIC_AUTH_TOKEN`, in the environment or a [`claude --settings`](https://code.claude.com/docs/en/cli-reference#cli-flags) file. A second Claude subscription can use `CLAUDE_CODE_OAUTH_TOKEN`, a [one-year token](https://code.claude.com/docs/en/authentication#generate-a-long-lived-token) without Remote Control or claude.ai connectors, ignored under `--bare`. But it does not serve people who want separate account targets with their own settings and saved logins.
- **A neutral folder in Skillshare's data directory.** Deleting any account would keep the history, but the user would first move existing folders by hand. On Windows it sits inside Skillshare's config directory, which `git_root: root` puts under Git, so transcripts would need an ignore rule.
- **One `CODEX_SQLITE_HOME` for all accounts.** It would also share [Codex's logs, goals, queue and memory databases](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/state/src/sqlite.rs#L50).
- **Copying sessions both ways.** Two copies of one session can differ, so this needs merging.
- **Documenting manual links.** Nothing would check for a linked login.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines): config, sync, CLI, dashboard sync, usage counts, documentation and tests.

## Open Questions

1. Should the history live in a member's directory, as proposed, or in a neutral folder?
2. Is sharing sessions without memory enough for Codex?
3. Should prompt recall follow the group, although it is a single file?
4. Should there be a CLI flag as well as the YAML key?

Three things need a test with throwaway accounts before implementation:

- A session started under one login resumes under the other, in both Agents. `claude -p` can stop first and ask for [`--allow-account-switch`](https://code.claude.com/docs/en/cli-reference#cli-flags).
- Codex lists sessions another account wrote. Its local picker reads the account's own database first and [scans the folder only when that returns nothing](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/tui/src/resume_picker.rs#L1959), so an account with its own sessions may not list the others'. It can also filter by model provider.
- Claude Code still writes memory and plans through a linked folder, since it [refuses some writes into linked directories](https://code.claude.com/docs/en/errors#refusing-after-a-symlink-changed).
