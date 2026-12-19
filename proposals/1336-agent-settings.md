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
Commands to set, import or remove a key would maintain `.skillshare.json` at
the root selected by `git_root`. This fragment omits the version and other fields.

```json
{
  "settings": {
    "codex": { "features": { "hooks": true } },
    "claude": { "env": { "DISABLE_TELEMETRY": "1" } },
    "pi": { "theme": "dark" }
  }
}
```

Global `sync` would read the file even when I copy it by hand or use plain
Git. Each machine would skip absent agents and resolve paths locally.
The defaults are `~/.codex/config.toml`, `~/.claude/settings.json` and
`~/.pi/agent/settings.json`. Changing `env.DISABLE_TELEMETRY` would leave
every other environment variable alone. TOML edits would preserve comments.

### Removing a model pin on two machines

1. On A, I import `codex.model` into the shared file and explicitly adopt
   the existing pin. Skillshare keeps a local record of the path, key and value.
2. B has no pin or ownership record. Once I approve, sync adds and tracks the pin.
   A matching pin requires explicit adoption. A different pin is a conflict.
3. If I delete the managed pin on B, sync reports drift and leaves it absent
   until I explicitly reapply it or remove it from the source.
4. Removing `codex.model` from the source clears the pin on A. Sync updates or
   removes only unchanged, owned keys and flags local edits as conflicts.
5. On A, `restore` previews and recovers just the pin and its ownership from
   a local backup. It refuses to overwrite later edits to that key. The source
   stays unchanged, so the next sync proposes removal again.

Removing the last setting leaves `"settings": {}` to request removal of all
unchanged, owned keys. A missing file or section leaves local settings alone.
Invalid input stops settings sync before any writes.

### Safeguards

- Allow only supported, non-secret keys and types on set, import and sync. Reserve
  agent state and keys managed by hooks, MCP, plugins and skill listing limits.
  Plugin options and secrets belong to [#1249](https://github.com/runkids/skillshare/issues/1249).
- Review each incoming change in `.skillshare.json`, including changes to
  `approval_policy`. Sync requires local approval for the exact change reviewed.
  New or revised changes stay pending during unattended sync.
- Use one comparison for `sync --dry-run`, `diff` and `doctor`. Report the
  agent, key and action or conflict without printing values. If two targets
  request different values for the same key in one file, leave it untouched.
- Extend the ownership checks and native edits in `internal/listing` to handle
  typed JSON and TOML values. Lock and recheck the file, back up the affected keys
  and ownership locally, and journal each write for recovery after interruption.
  Use the existing Pi settings lock and follow the hooks restore checks.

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
