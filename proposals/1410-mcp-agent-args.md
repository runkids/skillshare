# Feature Proposal: Agent-specific MCP arguments

## Problem

[runkids/skillshare#1410](https://github.com/runkids/skillshare/issues/1410) describes a stdio MCP server that needs different arguments for different agents. Syncing one `context-mode` server to Codex and Kiro currently gives both the shared `--agent codex` arguments. Defining separate servers changes the server name, while `options.kiro.args` is rejected because `args` is managed by Skillshare.

## Proposed Solution

Add an optional `argsByAgent` mapping to a stdio server. Each entry replaces the complete shared `args` list for that agent. Agents without an entry use the shared list. An empty list explicitly replaces the shared list with no arguments. Accounts inherit the override for their agent.

For example, a server with shared arguments ending in `--agent codex` could set `argsByAgent: {kiro: [server.mjs, --agent, kiro]}`. Sync would retain the same server name and give Kiro its replacement list while leaving Codex's shared list unchanged. A second sync should make no changes. Removing the Kiro override should restore its shared arguments without changing Codex.

Validate every override using the existing literal argument rules. Reject unknown agent keys, null or non-list values, and overrides on HTTP or disabled servers. Apply the selected list before rendering each agent's native format. Existing configurations need no migration, but MCP sync in older releases refuses the new key, so upgrade every machine sharing the config first.

A rejected override should fail with an error naming the server, the field and the reason, such as `MCP context-mode: argsByAgent.kiroo is not an Agent; use an Agent name such as codex or claude`.

An override is a full copy. A later change to the shared `args`, such as a new executable path, does not reach it, and no list or dialog shows overrides under this proposal. Overrides of a shared server under `mcp.projects` do not accept `argsByAgent`, because the connection stays the shared server's.

Update the configuration schema and MCP documentation. Pin checks should cover effective per-agent argument lists. `mcp check --live` has no agent selector, so it would run only the shared arguments and never start an override list.

CLI and dashboard edits should preserve overrides on unrelated stdio edits and clear them when switching to HTTP, alongside shared arguments. An import or add that replaces a server still removes its `argsByAgent`. Importing one agent's entry this way makes that agent's list the shared one. No new dashboard editor or dependency is proposed.

## Alternatives Considered

- Define a separate server per agent, which changes the server name in the destination.
- Put `args` in per-agent native `options`, although Skillshare manages that field and native formats differ. A portable field keeps replacement behavior consistent across agents.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

The change spans MCP validation and rendering, CLI and dashboard edit preservation, schema, documentation and tests. The size is an estimate.

## Open Questions

- Is `argsByAgent` the preferred name for the portable field?
- Should overrides be rejected on disabled servers, as proposed?
