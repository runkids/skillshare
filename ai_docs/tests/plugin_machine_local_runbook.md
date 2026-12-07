# CLI E2E Runbook: Machine-local plugin selection

Validate that `plugin enable/disable --machine-local` changes one machine's sync
selection while the shared config, and every other machine, stay as they are.

**Origin**: #1169 — a machine that shares config.yaml could not opt out of a plugin
target without changing it for every machine.

## Scope

- `disable --machine-local` leaves config.yaml byte-identical, and sync removes the
  target only on this machine.
- `list` marks the target `disabled on this machine only`; a second sync is a no-op.
- The other machine, with the same config, keeps the plugin installed.
- `enable --machine-local` for what the shared config selects drops the override.
- A plain `enable` or `disable` changes config.yaml and drops the override.
- `enable --machine-local` installs a target the shared config disables, and the
  install receipt does not record the selection markers.
- Removing the target drops this machine's selection.
- `--machine-local` with any other action is refused.

## Environment

Run in the devcontainer. Cursor installs by copying files, so no Agent CLI is needed:

```bash
cd /workspace && go build -o bin/skillshare ./cmd/skillshare
export PATH=/workspace/bin:$PATH
```

Each "machine" is its own HOME under `/tmp/m1169`. `machine` empties and sets up one;
`use` switches to an existing one without resetting it. Both machines read the same
plugin source at `/tmp/m1169/src/demo`, and `share` copies machine A's config to B, as
a synced dotfiles folder would:

```bash
use() {
  export HOME=/tmp/m1169/$1 XDG_CONFIG_HOME=/tmp/m1169/$1/.config XDG_STATE_HOME=/tmp/m1169/$1/.local/state XDG_DATA_HOME=/tmp/m1169/$1/.local/share
  cd $HOME
}
machine() {
  rm -rf /tmp/m1169/$1 && mkdir -p /tmp/m1169/$1 && use $1
  skillshare init --no-copy --all-targets --no-git --no-skill >/dev/null
}
share() { cp /tmp/m1169/a/.config/skillshare/config.yaml /tmp/m1169/b/.config/skillshare/config.yaml; }
cfg() { echo $XDG_CONFIG_HOME/skillshare/config.yaml; }
rm -rf /tmp/m1169/src && mkdir -p /tmp/m1169/src/demo/.cursor-plugin /tmp/m1169/src/demo/skills/hi
echo '{"name":"demo","version":"1.0.0","skills":"./skills"}' > /tmp/m1169/src/demo/.cursor-plugin/plugin.json
printf -- '---\nname: hi\ndescription: hi\n---\nhi\n' > /tmp/m1169/src/demo/skills/hi/SKILL.md
```

Run the steps in order; each builds on the one before.

## Steps

### 1. Machine A: add and install

```bash
machine a
skillshare plugin add /tmp/m1169/src/demo --target cursor --no-tui -g
skillshare sync plugins --no-tui -g
ls ~/.cursor/plugins/local
```

**Expected**: the listing contains `demo`.

### 2. Machine B: opt out here only

```bash
machine b
share
cp $(cfg) /tmp/m1169/b-before.yaml
skillshare sync plugins --no-tui -g && ls ~/.cursor/plugins/local
skillshare plugin disable demo --target cursor --machine-local --no-tui -g
cmp $(cfg) /tmp/m1169/b-before.yaml && echo CONFIG-UNCHANGED
skillshare sync plugins --no-tui -g
ls ~/.cursor/plugins/local 2>/dev/null | grep -c demo
skillshare plugin list --no-tui -g
skillshare plugin inspect demo --json -g | jq -c '.packages.demo.bindings.cursor | {sync, machineLocal, sharedSync}'
skillshare sync plugins --json -g | jq '[.results[]? | select(.status != "unchanged")] | length'
```

**Expected**:
- The first `ls` contains `demo`.
- `CONFIG-UNCHANGED` is printed.
- The `grep -c` prints `0`.
- `list` shows `demo` on `cursor` as `not installed · disabled on this machine only`.
- `inspect` prints `{"sync":false,"machineLocal":true,"sharedSync":true}`.
- The last command prints `0`.

### 3. Machine A: still installed

```bash
use a
skillshare sync plugins --no-tui -g
ls ~/.cursor/plugins/local
```

**Expected**: the listing still contains `demo`; the sync reports no removal.

### 4. Machine B: choosing the shared selection drops the override

```bash
use b
skillshare plugin enable demo --target cursor --machine-local --no-tui -g
jq '.bindings.demo.cursor.sync' $XDG_STATE_HOME/skillshare/plugins/*/state.json
cmp $(cfg) /tmp/m1169/b-before.yaml && echo CONFIG-UNCHANGED
skillshare plugin list --no-tui -g
```

**Expected**:
- `jq` prints `null`: the state file no longer holds this machine's selection.
- `CONFIG-UNCHANGED` is printed.
- `list` shows `cursor` without `on this machine only`.

### 5. Machine B: a plain selection writes config and drops the override

```bash
use b
skillshare plugin disable demo --target cursor --machine-local --no-tui -g
skillshare plugin enable demo --target cursor --no-tui -g
jq '.bindings.demo.cursor.sync' $XDG_STATE_HOME/skillshare/plugins/*/state.json
grep -A8 'demo:' $(cfg)
```

**Expected**:
- `jq` prints `null`.
- The config's `cursor` binding of `demo` has `sync: true`.

### 6. Machine B: install here what the shared config disables

```bash
use a
skillshare plugin disable demo --target cursor --no-tui -g
skillshare sync plugins --no-tui -g
share
use b
skillshare sync plugins --no-tui -g
ls ~/.cursor/plugins/local 2>/dev/null | grep -c demo
skillshare plugin enable demo --target cursor --machine-local --no-tui -g
skillshare sync plugins --no-tui -g
ls ~/.cursor/plugins/local
skillshare plugin list --no-tui -g
jq '[.. | objects | select(has("machineLocal") or has("sharedSync"))] | length' $XDG_STATE_HOME/skillshare/plugins/*/state.json
```

**Expected**:
- The first `grep -c` prints `0`: B followed the shared disable.
- After the local enable and sync, the listing contains `demo`.
- `list` shows `enabled on this machine only`.
- The last `jq` prints `0`: the receipt records the install, not the selection.

### 7. Machine B: removing the target drops the selection

```bash
use b
skillshare plugin remove demo --target cursor --no-tui -g
jq '.bindings.demo.cursor.sync' $XDG_STATE_HOME/skillshare/plugins/*/state.json
```

**Expected**: `jq` prints `null`.

### 8. Refused with other actions

```bash
skillshare sync plugins --machine-local --no-tui -g; echo "exit=$?"
skillshare plugin remove demo --machine-local --no-tui -g; echo "exit=$?"
```

**Expected**: both fail with `--machine-local is only supported for enable or disable` and a nonzero exit code, before anything changes.

## Pass Criteria

- All steps marked PASS.
- Machine A's config.yaml changes only in step 6, from its own `disable`.
