# Plugin secret references

## Problem

I install a plugin on a second machine and still have to enter its API token by hand.
I want to share where to find the token and see whether the plugin has one, without
putting the token in Git. This is the secrets part of [#1249](https://github.com/runkids/skillshare/issues/1249).

## Proposed Solution

Add `secrets` to a plugin’s global Claude Code binding. In this proposed
`config.yaml`, each machine supplies its own `DEPLOY_TOKEN` for the same plugin.

```yaml
plugins:
  version: 2
  packages:
    deploy:
      source: https://example.com/team/deploy.git
      plugin: deploy
      bindings:
        claude:
          options:
            region: west
          secrets:
            api_token: {fromEnv: DEPLOY_TOKEN}
```

Draft [#1256](https://github.com/runkids/skillshare/pull/1256) handles ordinary `options` and rejects sensitive ones.
For `secrets`, reuse the option key checks and MCP's `fromEnv` variable name rules.
Reject literals in `secrets`, keys in both maps, project declarations and unsupported agents.
Changing a reference would never reinstall the plugin.

For the [shared file proposed in #823](https://github.com/runkids/skillshare/issues/823#issuecomment-7558632841),
map `plugins.packages.<name>.bindings.claude.secrets` to
`plugins.<name>.bindings.claude.secrets` in the generated `.skillshare.json` at the Git root.
Each secret entry carries only the option key and variable name. Each machine keeps
its own target selection, account and approval.

### On the second machine

1. After installation, `plugin sync` runs [`claude plugin configure ID --json`](https://code.claude.com/docs/en/plugins/cli-reference#plugin-configure)
   with the full `name@marketplace` ID. Only a single string marked
   [sensitive](https://code.claude.com/docs/en/plugins/manifest-reference#user-configuration) in the installed schema qualifies.
2. If Claude says `api_token` is missing, ask for local approval to send `DEPLOY_TOKEN` to that key.
   Show the installed source and revision, full ID and account for each write.
   Warn the user to avoid editing settings or updating the plugin until sync finishes.
   A pull, install approval, dry run or unattended sync grants no access to the variable.
3. On apply, recheck the recipient, reference, schema and missing status. Leave the write
   pending if anything changed or cannot be verified. If all checks pass, read the local
   variable. Leave the key untouched if the variable is absent, empty or multiline.
4. Pipe the approved key-value pairs as in-memory JSON to `claude plugin configure ID --values-stdin`.
   The final check and write are separate calls. If another process fills the key
   between them, Claude can overwrite that value. A plugin update could also remove
   `sensitive` from the same key and send the token to `settings.json` in plain text.
   Enable automatic delivery only if the native command guarantees protected storage
   through the write or refuses to save. A separate schema read cannot prove this.
   Also require isolated tests on each client and OS for protected storage, preservation
   of other keys and presence reporting without values. Until these conditions hold,
   leave the write pending and direct the user to Claude's `/plugin configure`.

The [native runner](../internal/plugin/native.go) inherits ambient variables through `gitenv.Environ`.
Exclude referenced variables from child environments throughout the operation, including
installation and inspection. Reject names that would change account selection or command execution.
Keep values out of arguments, temporary files, settings, state, backups, logs, errors and the dashboard.
Discard raw command output on failure, since it could echo the input.

### What the user sees

`plugin inspect`, its JSON output, `plugin check` and the dashboard would report each key as
`set` (Claude lists it as configured), `missing` (explicitly unconfigured) or `unknown`
(no reliable answer). These checks never resolve the variable. Only `missing` prompts for approval.

A second sync skips a configured key even if `DEPLOY_TOKEN` changed. Claude cannot tell us
if the values match or who last set the key. Removing a reference stops management.
Rotation and deletion stay in Claude Code.

## Alternatives Considered

- **Support Pi and Oh My Pi immediately.** [Pi's package filters](https://github.com/earendil-works/pi/blob/ad007046b043a3c4cc6ed8916c61266e14589ff8/packages/coding-agent/docs/packages.md#L118-L151) select resources. They provide no protected write or presence check.
  Oh My Pi [marks secrets for masking](https://github.com/can1357/oh-my-pi/blob/0bc4fde72f813bbefc64acde1da22ae4cbc36b25/packages/coding-agent/src/extensibility/plugins/types.ts#L47-L65), but its [CLI](https://github.com/can1357/oh-my-pi/blob/0bc4fde72f813bbefc64acde1da22ae4cbc36b25/packages/coding-agent/src/cli/plugin-cli.ts#L927-L1001) accepts values in arguments and returns them in JSON. Its [owner-only lockfile](https://github.com/can1357/oh-my-pi/blob/0bc4fde72f813bbefc64acde1da22ae4cbc36b25/packages/coding-agent/src/extensibility/plugins/runtime-config.ts#L14-L32) stores settings as plain JSON.
- **Compare tokens across machines.** That would require access to both secrets. Native presence is enough to decide whether to offer setup.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

This PR adds only the proposal. The estimate covers future binding validation, sync, native
delivery, CLI and dashboard status, documentation and tests. Use a fake native client to test
denied approval, a changed schema, missing input and errors that echo a dummy token.
Have the fake client fill the key during review and verify the recheck stops the write.
In an isolated native test, remove `sensitive` after the final check and verify the
dummy token stays out of `settings.json`.
Verify repeat sync and reference removal leave existing credentials alone.

No new dependency, secret store, shared file implementation or MCP change.
Agent settings such as `env` belong to [#1336](https://github.com/runkids/skillshare/issues/1336).

## Open Questions

Should rotation stay in Claude Code, or should a later sync offer a separately approved
replacement even when it cannot tell whether the user changed the token?
