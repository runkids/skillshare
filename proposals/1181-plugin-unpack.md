# Feature Proposal: Unpack an Agent Plugin into selected skills and MCP servers

## Problem

Issue [#1181](https://github.com/runkids/skillshare/issues/1181) has the full comparison. A plugin such as `aws-core` (29 skills and the `aws-mcp` server) is installed separately by each agent, and each agent filters it differently or not at all: Claude Code, Antigravity and Kiro can't filter a plugin's skills, Codex and OMP only take exclude lists, and OpenCode needs the skills and server copied by hand. A skill added upstream then appears everywhere until someone excludes it again.

Skillshare can already install the skills on their own, but `mcp import --file` copies a server once and keeps no source, so `check` and `update` never see the plugin bump its pinned version (`mcp-proxy-for-aws-cli==2.0.0` today).

## Proposed Solution

Add `skillshare plugin unpack <source>`: read one plugin that follows the [Agent Plugins](https://agent-plugins.org/specification) spec, keep the skills and MCP servers the user picks, and hand them to the existing skills and MCP sync. Nothing is translated or generated.

### What is read

- Only the root `plugin.json`, `skills/<name>/SKILL.md` and the root `mcp.json`. Vendor manifests (`.claude-plugin/plugin.json`, `.mcp.json` and others) are ignored: in `aws-core` they already disagree, and the Claude `.mcp.json` pins an older server than `mcp.json`.
- The source is a Git repository and a plugin name, as `plugin add` takes today, including a repository whose marketplace file lists several plugins. Git runs through `gitenv` with hooks disabled.

### Selection

A new top-level `bundles:` list in global and project `config.yaml`, covered by both JSON schemas:

```yaml
bundles:
  - source: aws/agent-toolkit-for-aws
    plugin: aws-core
    skills:
      include: [aws-billing-and-cost-management, aws-cdk, aws-investigation, aws-well-architected-review]
    mcp:
      include: [aws-mcp]
      targets: [claude, codex, antigravity, kiro, opencode]
```

- `include` keeps only what is named; anything added upstream stays out and is reported as new by `check`.
- `exclude` keeps everything else, so new skills and servers arrive on their own. `exclude: []` means everything.
- `include` and `exclude` are mutually exclusive. A missing `skills` or `mcp` section selects nothing from it. Skills and servers are picked independently.
- Flags: `--skills`, `--exclude-skills`, `--all-skills`, `--no-skills` and the same four for `--mcp`, plus `--into <dir>`, `--target`, `--force`, `--dry-run` and `--json`. Without them, a terminal gets a checklist.

### Where things land

- Skills are copied into the skills source as ordinary skills. Their `.metadata.json` entry records the bundle, so the per-skill update path skips them and the bundle updates them together with its servers.
- Servers become `mcp.servers` entries written through `mcp.Service`, so validation, locking, `sources.mcp` and formatting stay in one place.
- Machine-local state (commit, plugin version, the skills and servers seen last time, hashes of what was written) lives under the state directory, keyed by the config path, as `internal/plugin` does.
- `skillshare sync --all` then delivers both to every target, including agents with no plugin support.

### Updates

`check` and `update --all` (and `update <bundle>`) compare the remote head, then re-read the plugin. Changed skills go through the usual staged audit before anything is published; a changed server definition, such as a new pin, is rewritten in `mcp.servers`. A skill or server edited locally since the last write is kept as it is, with a warning, unless `--force` is given. `plugin remove` deletes only what the bundle wrote, again keeping anything edited locally unless `--force` is given.

### What is not converted

- Hooks, commands, agents, rules and vendor extensions are listed as skipped, with a reason.
- An MCP server that needs the plugin's files (`${PLUGIN_ROOT}`, `${PLUGIN_DATA}`, a relative command) or uses `sse` is skipped with a reason rather than keeping a checkout on disk, since `mcp.servers` holds only portable definitions.

## Alternatives Considered

- **Convert whole plugins between agents** (#1042): larger, and it has to translate parts that carry code. Unpacking handles the common case without generating anything.
- **`install` for the skills plus `mcp import --file` for the server**: works once, but the server keeps no source, so updates are missed.
- **Teach each agent adapter in `internal/plugin` to filter skills**: three of the six agents have no setting for it, and the others would still each need their own list.
- **Keep a checkout so `${PLUGIN_ROOT}` servers work**: breaks the rule that `mcp.servers` is portable, and is only needed by servers that ship code.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

A new `internal/bundle` package, CLI wiring in `plugin`, `check` and `update`, two schema entries and small hooks in `internal/install` and `internal/config`. A working prototype (CLI only, no dashboard) is on [garysassano/skillshare@c216ad4](https://github.com/garysassano/skillshare/commit/c216ad4bc0f544fb99bc19bb89dd42273f24f917). It unpacked `aws-core` into four skills and `aws-mcp` across six agents, and ran `check`, `update --all` and `plugin remove` against the real repository.

## Open Questions

1. **Naming.** Skills keep their plain names (`aws-cdk`), and a collision with a skill the bundle doesn't own is an error unless `--into <dir>` nests them or `--force` takes the skill over. Is that right, or should unpacked skills be namespaced by default, as native installs are (`aws-core:aws-cdk`)?
2. **Command and config names.** `plugin unpack` and `bundles:` are placeholders. Would a separate top-level command, or an entry under `plugins:` with a mode, fit the rest of the CLI better?
3. **Coexisting with `plugin add`.** The prototype warns, without blocking, when the same plugin is also installed natively. Should it refuse, or offer to remove the native install?
4. **Skills that need a server.** 22 of the 29 `aws-core` skills mention `aws-mcp`, but the spec has no field for that dependency. Is a warning based on the skill's text worth having, or should this wait for the spec?
5. **Dashboard.** The prototype is CLI only. The Plugins page could list a bundle's skills and servers with the same checklist; is that needed in the first version?
