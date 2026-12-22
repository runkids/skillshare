# Feature Proposal: Sync selected agent settings

Tracking issue [#1336](https://github.com/runkids/skillshare/issues/1336)

## Problem

A pinned default model hid a new Codex model from me for weeks. I removed
`model` and `model_catalog_json` from one machine. I still had to check every
other copy of `config.toml` by hand.

Each agent keeps local state alongside my preferences. Codex records which
projects I trust. Claude Code saves permissions and plugin state. The hooks
and MCP commands manage their own entries and leave the model pin alone.

## Proposed Solution

Add `settings` alongside extras, MCP servers, hooks and plugins in the
[shared file proposed in #823](https://github.com/runkids/skillshare/issues/823#issuecomment-7558632841).
That file, `.skillshare.json` at the root of the git repo, isn't on main yet, and
this proposal needs it first. This fragment omits the version and other fields.

```json
{
  "settings": {
    "codex": { "features": { "hooks": true } },
    "claude": { "env": { "DISABLE_TELEMETRY": "1" } },
    "pi": { "theme": "dark" }
  }
}
```

Like MCP servers and hooks, settings would sync only with `sync --all` or their
own command, never with plain `sync`. Sync reads the file even when I copy it by
hand or use plain Git, and skips absent agents. Each machine finds
`config.toml` in `CODEX_HOME`, and `settings.json` in `CLAUDE_CONFIG_DIR` and
`PI_CODING_AGENT_DIR`, as the hooks writer does. The defaults are `~/.codex`,
`~/.claude` and `~/.pi/agent`. Changing `env.DISABLE_TELEMETRY` would leave
every other environment variable alone. TOML edits would preserve comments.

These proposed commands follow `hooks` and `mcp` where those have a match:

| Action | Command |
|---|---|
| Set, import or remove a key in the source | `settings set <key> <value>`, `settings import <key>`, `settings remove <key>` |
| Review and approve pending changes | `settings sync`, or `settings sync --revision <id>` in a script |
| Adopt, replace or reapply a local value | `settings sync <key> --replace` |
| Restore from a backup | `settings restore <id>` |

### Removing a model pin on two machines

1. On A, I import `codex.model` into the shared file and adopt the existing
   pin with `settings sync codex.model --replace`. Skillshare keeps a local record of the path, key and value.
2. B has no pin or ownership record. Once I approve, sync adds and tracks the pin.
   A matching pin requires explicit adoption. A different pin is a conflict and
   stays untouched until I replace it with the source value, or import B's value
   over the source with `settings import codex.model --replace`.
3. If I delete the managed pin on B, sync reports drift and leaves it absent
   until I explicitly reapply it or remove it from the source.
4. Removing `codex.model` from the source clears the pin on A. Sync updates or
   removes only unchanged, owned keys and flags local edits as conflicts. A copy
   Skillshare never owned stays on that machine and is no longer reported once
   the key leaves the source, so I delete it there by hand.
5. On A, `restore` previews and recovers just the pin and its ownership from
   a local backup. It refuses to overwrite later edits to that key. The source
   stays unchanged, so the next sync proposes removal again.

When `settings` is present, a missing or empty agent object requests removal of
that agent's unchanged, owned keys, so `"settings": {}` does so for every agent.
A missing file or `settings` section leaves local settings alone. Invalid input,
or a file version or settings key this Skillshare doesn't know, stops settings
sync before any writes.

### Safeguards

- Allow only supported, non-secret keys and types on set, import and sync. Reserve
  agent state and keys managed by hooks, MCP, plugins and skill listing limits.
  Only listed `env` names are allowed, none of them secret. Plugin options and
  secrets stay in [#1249](https://github.com/runkids/skillshare/issues/1249);
  the general settings it mentions, such as `env`, are covered here.
- Review each incoming change in `.skillshare.json`, including changes to
  `approval_policy`. Sync requires local approval for the exact change reviewed.
  New or revised changes stay pending during unattended sync.
- Use one comparison for `sync --all --dry-run`, `diff` and `doctor`. Report the
  agent, key and action or conflict without printing values.
- Reuse the ownership checks, comment-preserving edits and write journal from
  `internal/listing`, the Pi settings lock and the hooks restore checks. The
  listing editor writes only numbers, to top-level JSON keys and `table.key` TOML
  keys. Other types, top-level TOML keys such as `model` and nested JSON keys such
  as `env.DISABLE_TELEMETRY` are new work.
- Record settings ownership apart from listing limits, so syncing one never
  removes the other's keys. Lock and recheck each file before writing, and back up
  the affected keys and ownership locally.

## Alternatives Considered

- A whole-file extra would also copy machine-specific trust and permissions.
- A separate settings file would give users a second file to share and keep
  in step with the agent bindings in `.skillshare.json`.

## Scope

This proposal changes no commands. The implementation would cover global
CLI settings only, with no project settings, dashboard changes or new dependencies.

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

## Open Questions

Should the first supported keys include `approval_policy` and `sandbox_mode`,
or should we start with model selection, telemetry and theme preferences?
