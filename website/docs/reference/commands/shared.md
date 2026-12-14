---
sidebar_position: 3
description: Share extras, MCP servers, hooks and plugins across machines and review incoming definitions before applying them.
---

# shared

Use `shared` to choose which global definitions travel between machines and which ones this machine uses. Skillshare keeps `.skillshare.json` at the root selected by [`git_root`](/docs/reference/targets/configuration#git-root). Each machine keeps its own `config.yaml`. You can use a folder synchronizer such as Syncthing instead of Git.

## Share a rules folder

With `git_root: extras` or `root`, create a global extra on the first machine.

```bash
skillshare extras init rules -g --target ~/.claude/rules --target ~/.cursor/rules
# Add a Markdown file to the rules source folder.
skillshare push -m "Share rules"
```

A new portable extra is shared by default. An existing definition stays local until you run `skillshare shared publish extras rules -g`. To keep a new definition local, use `extras init --machine-local`. Files inside the repository still travel with it.

On the second machine, run `skillshare pull`. If another program copied the folder, run `skillshare sync extras -g`. A machine configured for Claude alone delivers the rules to Claude and skips Cursor. A later sync picks up Cursor once you add that target.

The source path is relative to the repository. With `git_root: root` it can point inside `agents/` too. Destinations use a tool name and relative path, or a path relative to the receiving user's home. Each destination keeps its mode, filename (`--as`), flatten setting and file filters. Home-relative destinations need review. When a shared target disappears, sync uses this machine's records to clean up files it placed there.

## Manage one definition

```bash
skillshare shared list -g --json
skillshare shared publish mcp docs -g
skillshare shared review mcp docs -g
skillshare sync mcp -g
```

Publish each MCP server, hook or plugin explicitly. After publication, edits to that definition through its normal global commands update the repository. A local definition with the same name on another machine takes precedence there.

Use `extras`, `mcp`, `hooks` or `plugins` for `KIND`. Pass `-g` when working inside a project.

| Command | Effect |
|---|---|
| `shared list [--json]` | Show each definition and its selection or review status on this machine. |
| `shared publish KIND NAME` | Write one existing, portable definition into the repository. |
| `shared review KIND NAME` | Show the exact definition and ask for approval in a terminal. A changed definition needs fresh approval. |
| `shared disable KIND NAME` | Stop using a shared definition here on the next sync. Other machines keep it. |
| `shared enable KIND NAME` | Resume using the definition here, subject to review. |

## Review before applying

Treat an incoming definition like code. Read the command, arguments, destinations and environment references before accepting it. A pending change leaves the previous approved definition in place. Approval stays on this machine. Run the corresponding sync after review.

- **MCP** — Use `fromEnv` references for environment variables, headers and bearer tokens. For example, `Authorization: {fromEnv: DOCS_AUTH}` names a variable available to the receiving client. Keep the value out of the repository. If a server inherits its targets, set `mcp.targets` on the receiving machine. A separate `sources.mcp` file continues to own its servers.
- **Hooks** — Share inline code and scripts. References to local files stay local. Review the actual hook code. Use `skillshare sync hooks -g` after approval. Native trust prompts still apply.
- **Plugins** — Share version 2 declarations with portable sources. Use `skillshare sync plugins -g` to install them. Installation records, sign-ins and native confirmations stay local.

`skillshare sync --all -g` includes extras, MCP and hooks. Add `--plugins` to include plugins. See [cross-machine sync](/docs/how-to/sharing/cross-machine-sync#plugins-mcp-hooks) for the Git workflow.
