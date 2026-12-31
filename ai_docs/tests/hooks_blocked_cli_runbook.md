# CLI E2E Runbook: Keep hooks out with `hooks blocked`

Validates that `skillshare hooks blocked` lists, adds and removes `hooks.blocked` rules, and that a sync takes out the hooks a rule names, with a backup.

**Origin**: `hooks.blocked`, for programs that add their hooks back whenever they start.

## Scope

- `add` lists what the next sync removes and writes only the config; `--dry-run` writes nothing.
- A sync removes the matching hooks of a settings file and a matching hook file, keeps the user's own hooks, and backs each file up.
- A hook that a Skillshare config manages is never removed by a rule.
- `remove` takes the rule out and does not bring the hooks back; `hooks restore` does.

## Environment

Run inside the devcontainer in a fresh `ssenv` (`ssenv create <name> --init`, then `ssenv enter <name> --`). `ss` = `skillshare`. Never run against a real home.

## Steps

### Step 1: A tool's hooks next to the user's own and a managed one

```bash
set -eu
mkdir -p ~/.claude ~/.copilot/hooks
cat > ~/.claude/settings.json <<'EOF'
{"model":"opus","hooks":{
  "Stop":[{"hooks":[{"type":"command","command":"/opt/pane/pane-status.sh stop"}]}],
  "PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"~/bin/guard.sh"}]}]}}
EOF
echo '{"version":1,"hooks":{"agentStop":[{"type":"command","bash":"/opt/pane/pane-status.sh stop"}]}}' > ~/.copilot/hooks/pane-status.json
echo '{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"make fmt"}]}]}}}}' > /tmp/fmt.json
ss hooks add fmt --file /tmp/fmt.json --sync -g
ss hooks blocked -g
```

**Expected**: exit 0; no rules yet.

### Step 2: Preview, then add

```bash
set -eu
cp ~/.config/skillshare/config.yaml /tmp/before.yaml; cp ~/.claude/settings.json /tmp/settings.json
ss hooks blocked add --command '*/pane-status.sh *' --dry-run -g
cmp ~/.config/skillshare/config.yaml /tmp/before.yaml
ss hooks blocked add --command '*/pane-status.sh *' -g
ss hooks blocked add --command 'make fmt' -g
cmp ~/.claude/settings.json /tmp/settings.json
test -f ~/.copilot/hooks/pane-status.json
```

**Expected**: the preview names the Claude `Stop` hook and `pane-status.json`; adding writes the config only. The `make fmt` rule "Matches no hook here", since Skillshare manages that hook.

### Step 3: The sync removes them

```bash
set -eu
ss hooks sync --dry-run -g
ss hooks sync --json -g > /tmp/sync.json
python3 -c 'import json; assert len(json.load(open("/tmp/sync.json"))["backupIds"]) >= 2'
if grep -q pane-status ~/.claude/settings.json; then exit 1; fi
grep -q guard.sh ~/.claude/settings.json && grep -q 'make fmt' ~/.claude/settings.json && grep -q opus ~/.claude/settings.json
test ! -e ~/.copilot/hooks/pane-status.json
```

**Expected**: both hooks are gone, each marked "blocked by hooks.blocked" in the preview; `guard.sh`, `make fmt` and `model` stay.

### Step 4: The program writes it back

```bash
set -eu
python3 - <<'EOF'
import json, os
p = os.path.expanduser("~/.claude/settings.json"); d = json.load(open(p))
d["hooks"].setdefault("Stop", []).append({"hooks": [{"type": "command", "command": "/opt/pane/pane-status.sh stop"}]})
json.dump(d, open(p, "w"))
EOF
ss hooks sync -g
if grep -q pane-status ~/.claude/settings.json; then exit 1; fi
```

**Expected**: the next sync removes it again.

### Step 5: Remove the rule, then restore

```bash
set -eu
ss hooks blocked remove --command '*/pane-status.sh *' -g
if ss hooks blocked remove --command '*/pane-status.sh *' -g; then exit 1; fi
ss hooks sync -g
if grep -q pane-status ~/.claude/settings.json; then exit 1; fi
id=$(ss hooks list --json -g | python3 -c 'import json,sys; print(next(b["id"] for b in json.load(sys.stdin)["backups"] if b["target"]=="copilot"))')
ss hooks restore "$id" -g
test -f ~/.copilot/hooks/pane-status.json
ss hooks sync -g
test -f ~/.copilot/hooks/pane-status.json
```

**Expected**: removing a rule that is not there fails. Without the rule the hooks stay out until a restore brings the file back, and a later sync leaves it alone.

## Pass Criteria

- All steps marked PASS.
- No file changes on a dry run or while only a rule is added.
