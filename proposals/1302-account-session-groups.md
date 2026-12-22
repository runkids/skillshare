# Feature Proposal: Share session history and memory between accounts

Tracking issue: [#1302](https://github.com/runkids/skillshare/issues/1302).

## Problem

An *account target* is a second config directory of one Agent, for example `skillshare target add claude-work --agent claude --config-dir ~/.claude-work`. The *plain target* is the Agent's default directory, here `claude` with `~/.claude`.

`sync` gives both accounts the same skills, but the Agent's own session history and memory stay separate. Someone who switches accounts and runs `claude --resume` finds neither the other account's sessions nor its memory of the project.

The workaround is linking the Agent's folders by hand. Which entries are safe to link differs per Agent, and nothing notices a linked login file.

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

- Global config only, and only Claude Code and Codex at first. On any other Agent or in a project config the key is ignored, and `target <name>` shows no group.
- Groups are per Agent, so Claude Code and Codex can both use `work`.
- An empty value means no group, and a group with one member does nothing. A target without the key behaves as today, apart from the `doctor` check below.
- The plain target always means the default directory, even when `CLAUDE_CONFIG_DIR` or `CODEX_HOME` is set while `sync` runs.

### Shared and private entries

The lists would live in `internal/config/targets.yaml`. `sync` links only shared entries, private entries must never be links, and anything on neither list, including settings, is left alone.

| Agent | Shared folders | Private entries |
|---|---|---|
| Claude Code | `projects` (transcripts and per-project memory), `file-history`, `plans`, `tasks`, `agent-memory` | `.credentials.json`, `.claude.json` (at `~/.claude.json` for the plain target) |
| Codex | `sessions`, `archived_sessions`, `thread-writer-locks` | `auth.json`, `.credentials.json` (MCP logins), `secrets` |

Claude Code sources: [directory reference](https://code.claude.com/docs/en/claude-directory), [credential storage](https://code.claude.com/docs/en/authentication#credential-management). Codex sources, at 0.179.0: [`auth.json`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/login/src/auth/storage.rs#L178), [`.credentials.json`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/config/src/types.rs#L176), [`secrets`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/secrets/src/local.rs#L207).

**Codex write locks.** Codex keeps a lock per session in [`thread-writer-locks`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/rollout/src/writer_lock.rs#L40) in each account's directory. Sharing `sessions` without it would let two accounts write one session at once, so `sync` links it first and removes that link last. Other accounts cannot see a lock taken before the link was made, so `sync` never replaces a member's own lock folder that holds a session's lock.

**Codex memory cannot be shared this way**, though the issue asks for it. Codex [refuses a `memories` folder that is a link](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/memories/write/src/lib.rs#L138), and [deletes session summaries](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/memories/write/src/storage.rs#L80) missing from the account's own database, so two accounts would delete each other's. Skillshare never links `memories` or `memories_v2`. They are not credentials, so a link there neither refuses a group nor shows in `doctor`.

**Codex may not list shared sessions.** For an account that already has a database, `codex resume` [scans the shared folder only when the database has no matching session](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/tui/src/resume_picker.rs#L1959), by default for the current folder. `codex resume <id>` still finds them.

Left out besides Codex memory:

- **Claude Code `sessions` and `session-env`.** They track running processes and save hook variables, which can include secrets.
- **Single files.** Linking a file on Windows needs Developer Mode or administrator rights, so Skillshare does not share prompt recall (`history.jsonl`), Codex session names or Codex databases.

### Where the data lives

The group's *home* is one member's own directory, which the others link to, so `sync` moves no history.

- The home is the only member that already has history, meaning a shared folder, other than `thread-writer-locks`, that is real (not a link) and not empty.
- If no member has history, the home is the plain target, or else the first member by name.
- Skillshare records the links it makes or adopts in its state directory. The home is the member they point into; the two rules above apply only when the group has none. A recorded link is removed once its two ends no longer share a group. The record is versioned, and a newer version is refused. Each link is recorded before it is made, so a later `sync` can remove it even if this one is interrupted. On Windows the state directory is the config directory, which `git_root: root` puts under Git, so the record needs an ignore rule.

### What `sync` does

Global `sync` and `sync --all` act on groups. `sync agents`, `sync extras`, the other single-kind commands and `-p` do not. The whole group is checked before anything is written:

| It finds | It does |
|---|---|
| Two members with history, or history outside the home | Refuses the group and names each folder with history. The user picks whose to keep and moves the other named folders out of their config directories. If the group already has a home, the kept folders must be in it |
| Claude Code members whose user `settings.json` files differ in `cleanupPeriodDays` (missing means 30) | Refuses the group and names each value |
| A member's private entry that is a link, a shared folder in the home that is a link, a missing home, recorded links into two members, or a Codex member whose `sessions` or `archived_sessions` links anywhere but the home's | Refuses the group |
| Two members that are the same directory, or a member whose directory is or lies inside another's shared folder (links resolved) | Refuses the group |
| A `thread-writer-locks` outside the home that holds any file but `.coordination.lock` (which Codex never removes), or links anywhere but the home's | Refuses the group and asks the user to quit Codex in that account, then delete the folder (it holds only lock files) or link |
| Another member's directory is missing | Skips that member and names it |
| A shared folder that is missing or empty in a member (`.coordination.lock` does not count) | Creates it in the home if needed, then links to it |
| A hand-made link that already points at the home's folder | Adopts it, so leaving the group removes it |
| Any other Claude Code member link that points elsewhere | Reports it and leaves it, unrecorded. The other folders are still linked |

A refused group is left unchanged and makes `sync` fail, but skills and other groups still sync. `--dry-run` shows the plan, and `--force` does not override a refusal. The dashboard's sync does the same. The existing `createLink` makes the links, as junctions on Windows.

### Showing, leaving and checking a group

- `target <name>` shows the group, the home's path and the linked folders.
- A member leaves when its key is cleared or its target removed. The next `sync` removes its recorded links that still point where recorded. The data stays in the home, and a linked account that left starts empty.
- If the home leaves, it keeps the data and the group dissolves. Skillshare names the accounts that lose access, removes its recorded links and moves nothing. Members that keep the key form a new group at the `sync` after that.
- Renaming the group on every member keeps the links and home.
- `doctor` reports a private entry that is a link in every Claude Code and Codex target, grouped or not.
- Usage counts must count a shared folder once. Sources are compared by config directory, above the links, so `internal/usage` must count each resolved log folder once across sources. The split between accounts is lost.

### What users should know

- Each login can read the other's transcripts.
- Claude Code [deletes transcripts](https://code.claude.com/docs/en/settings-reference#cleanupperioddays) older than `cleanupPeriodDays`, including other accounts'. A value changed after `sync` can still delete shared history.
- Resuming one Claude Code session in two terminals at once [can lose messages](https://code.claude.com/docs/en/sessions#branch-a-session).
- An account that sets [`autoMemoryDirectory`](https://code.claude.com/docs/en/memory#storage-location) keeps its memory outside the group.
- Deleting the home deletes the group's history.

## Alternatives Considered

- **One config directory, a different credential per run.** This needs no Skillshare change, but gives up separate settings and saved logins.
- **A symlink-mode extra per folder.** `extras` can already link `~/.claude/projects` into another account, but it does not check private entries, detect two histories or order the Codex lock link.
- **A neutral folder in Skillshare's data directory.** Deleting an account would keep the history, but users would first move folders by hand.
- **Copying sessions both ways.** Copies can differ, so this needs merging.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines): config and `schemas/config.schema.json`, sync, CLI and `--json` output, dashboard sync and target view, `doctor`, usage counts, documentation and tests.

## Open Questions

1. Should the history live in a member's directory, as proposed, or in a neutral folder?
2. Is sharing sessions enough for Codex without memory, and when `codex resume` may not list them?
3. Should prompt recall follow the group?
4. Should there be a CLI flag as well as the YAML key?

To test with throwaway accounts before implementation:

- A session started under one login resumes under the other, in both Agents.
- Opening one Codex session from both accounts at once is refused through the shared locks, on Windows too, where the link is a junction.
- Claude Code still writes memory and plans through a linked folder (it [refuses some writes into linked directories](https://code.claude.com/docs/en/errors#refusing-after-a-symlink-changed)).
