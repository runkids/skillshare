# Plugin secret references

## Problem

I install a plugin on a second machine and still have to enter its API token by hand.
I want to share where to find the token and see whether the plugin has one, without
putting the token in Git. This is the secrets part of [#1249](https://github.com/runkids/skillshare/issues/1249).

## Proposed Solution

Add `secrets` to a plugin’s global Claude Code binding. This proposed `config.yaml`
entry says that each machine keeps the token in its own `DEPLOY_TOKEN` variable.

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

On today's Claude Code, this gives a shared reference, a status and setup instructions.
Automatic delivery, where sync hands over the token, stays off until Claude Code guarantees
safe storage, unless the maintainer accepts the risk in [question 1](#open-questions).

Draft [#1256](https://github.com/runkids/skillshare/pull/1256) handles ordinary `options` and rejects sensitive ones.
For `secrets`, reuse its option key checks and MCP's `fromEnv` variable name rules.
Reject literals in `secrets`, keys in both maps, project declarations and unsupported agents.
Leave `secrets` out of the declaration's fingerprint, as #1256 does for `options`, so
changing a reference never reinstalls the plugin.

For the [shared file proposed in #823](https://github.com/runkids/skillshare/issues/823#issuecomment-7558632841),
map `plugins.packages.<name>.bindings.claude.secrets` to
`plugins.<name>.bindings.claude.secrets` in the generated `.skillshare.json` at the Git root.
Each entry carries only the option key and variable name. Until that file exists, `push` and `pull`
[don't carry `config.yaml`](../website/docs/how-to/sharing/cross-machine-sync.md#plugins-mcp-hooks), so the user copies its `plugins:` section to the second machine.

### First: status and guided setup

After installation, `plugin sync` runs [`claude plugin configure ID --json`](https://code.claude.com/docs/en/plugins/cli-reference#plugin-configure)
with the full `name@marketplace` ID. #1256 already reads it to show in the dashboard whether a
sensitive option is set. Reuse that, and add the status to `plugin check` and `plugin inspect` (also in JSON):

- `set`: Claude Code lists the key as configured.
- `missing`: Claude Code lists it as unconfigured. Name `DEPLOY_TOKEN` and point to `/plugin configure ID`.
- `unknown`: no reliable answer. Claude Code before 2.1.285 lacks the command, so ask for an update.

Only a single string marked [sensitive](https://code.claude.com/docs/en/plugins/manifest-reference#user-configuration) in the installed schema qualifies. Once that schema
is readable, `plugin sync` and `plugin check` refuse any other key by name and say why, as #1256 does for `options`.
While delivery is off, sync asks for no approval and never reads the variable.

### Later: automatic delivery

Unless the maintainer accepts the risk, enable this only if `claude plugin configure ID --values-stdin`
guarantees to save the token in [Claude Code's credential store](https://code.claude.com/docs/en/settings-reference#pluginconfigs) or refuse. The docs promise no refusal.
That store is the macOS Keychain, or `.credentials.json` where no keychain works. Either counts as safe.

1. For a `missing` key, ask for local approval to send `DEPLOY_TOKEN`. Show the installed source,
   revision, full ID and account. Warn against editing settings or updating the plugin during sync.
   A pull, install approval, dry run or unattended sync is not approval.
2. Recheck all of these, the reference, the schema and the status. Then read the variable. Stop if
   anything changed or cannot be verified, or if the variable is absent, empty or multiline. Sync then
   sends nothing for that plugin and names the key, the variable and the reason, never the value.
3. Pipe the approved values as in-memory JSON to `--values-stdin`, a separate call from the recheck.
   If a plugin update removes `sensitive` in between, the token can land in `settings.json` as plain
   text. If another process fills the key, Claude Code can overwrite that value.

Keep values out of arguments, temporary files, settings, state, backups, logs, errors and the dashboard.
Discard raw command output on failure, since it could echo the input.
Sync skips a key that is already set, even if `DEPLOY_TOKEN` changed, because Claude Code cannot say
if the values match. Removing a reference leaves the token alone. Rotation and deletion stay in Claude Code.

## Alternatives Considered

- **Support Pi and Oh My Pi immediately.** [Pi's package filters](https://github.com/earendil-works/pi/blob/ad007046b043a3c4cc6ed8916c61266e14589ff8/packages/coding-agent/docs/packages.md#L118-L151) select resources. They provide no protected write or presence check.
  Oh My Pi [marks secrets for masking](https://github.com/can1357/oh-my-pi/blob/0bc4fde72f813bbefc64acde1da22ae4cbc36b25/packages/coding-agent/src/extensibility/plugins/types.ts#L47-L65), but its [CLI](https://github.com/can1357/oh-my-pi/blob/0bc4fde72f813bbefc64acde1da22ae4cbc36b25/packages/coding-agent/src/cli/plugin-cli.ts#L927-L1001) accepts values in arguments and returns them in JSON. Its [owner-only lockfile](https://github.com/can1357/oh-my-pi/blob/0bc4fde72f813bbefc64acde1da22ae4cbc36b25/packages/coding-agent/src/extensibility/plugins/runtime-config.ts#L14-L32) stores settings as plain JSON.
- **Compare tokens across machines.** That needs both secrets. Presence is enough to decide whether to offer setup.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

This PR adds only the proposal. The estimate covers status, delivery, documentation and tests.
With a fake Claude Code, test each status, an old version, and that sync never asks for approval or
reads the variable while delivery is off. Changing or removing a reference must leave the plugin
and token alone. Before enabling delivery, test denied approval, a changed schema, missing input,
a key filled before the recheck and errors that echo a dummy token. On each OS, verify that real
Claude Code uses its credential store, keeps other keys and, if it guarantees safe storage, keeps the
token out of `settings.json` when `sensitive` is removed after the recheck.
No new dependency, secret store, shared file implementation or MCP change. Agent settings such as `env` belong to [#1336](https://github.com/runkids/skillshare/issues/1336).

## Open Questions

1. Should delivery wait for that guarantee, so users enter the token by hand? Or should it ship with
   approval, accepting that a badly timed change could expose the token or overwrite a value?
2. Once delivery is on, should sync offer a separately approved replacement for rotation, even when
   it cannot tell whether the user changed the token?
