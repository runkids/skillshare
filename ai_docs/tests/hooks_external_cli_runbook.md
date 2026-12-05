# CLI E2E Runbook: Ignore hooks with `hooks external`

Validates that `skillshare hooks external` lists, adds and removes `hooks.external` rules, and that the hooks a rule names are left out of `hooks list` and `hooks import`.

**Origin**: CLI for the `hooks.external` rules the dashboard writes since #1207. The rules otherwise had to be edited by hand in `config.yaml`.

## Scope

- `add` previews the hooks a rule ignores, with their commands, and writes the rule once.
- `--dry-run` writes nothing; `--json` reports the rule, the hooks and whether the config changed.
- `list` shows each rule with the hooks it ignores; `hooks list` and `hooks import` leave them out.
- `remove` takes the rule out (and the key with the last rule), refuses a rule not in the list, and logs to `operations.log`.
- `-p` writes the project's config only.
- An unquoted pattern, split by the shell, is refused with a hint.

## Environment

Run inside the devcontainer in a fresh `ssenv` (`ssenv create <name> --init`, then `ssenv enter <name> --`). `ss` = `skillshare`. Never run against a real home.

## Steps

### Step 1: Setup a Claude settings file with a tool's hook next to the user's own

```bash
set -eu
mkdir -p ~/.claude
cat > ~/.claude/settings.json <<'EOF'
{"hooks":{
  "Stop":[{"hooks":[{"type":"command","command":"/opt/moshi/bin/moshi-hook stop"}]}],
  "PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"~/bin/guard.sh"}]},
                {"matcher":"Bash","hooks":[{"type":"command","command":"/opt/moshi/bin/moshi-hook pre"}]}]}}
EOF
ss hooks external -g
```

**Expected**: exit 0, "No ignored hooks" and a next step naming `hooks external add`.

### Step 2: Preview, then add a command rule

```bash
set -eu
cp ~/.config/skillshare/config.yaml /tmp/before.yaml
ss hooks external add --command '*/moshi-hook *' --dry-run -g
cmp ~/.config/skillshare/config.yaml /tmp/before.yaml
ss hooks external add --command '*/moshi-hook *' -g
grep -q "command: '\*/moshi-hook \*'" ~/.config/skillshare/config.yaml
ss hooks external add --command '*/moshi-hook *' --json -g | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["changed"] is False and {h["target"] for h in d["hooks"]}=={"claude"}'
test "$(grep -c "moshi-hook" ~/.config/skillshare/config.yaml)" = 1
```

**Expected**: the dry run lists `claude ~/.claude/settings.json: PreToolUse, Stop` with each event's moshi command and ends with "Dry run — nothing was written"; the config is unchanged until the second command, which ends with "Added command '*/moshi-hook *' to hooks.external". Adding it again changes nothing.

### Step 3: Listed apart, not offered for import

```bash
set -eu
ss hooks external -g
ss hooks list -g
ss hooks import --from claude --json -g > import.json
python3 -c 'import json; d=json.load(open("import.json")); s=json.dumps(d); assert "moshi-hook" not in s and "guard.sh" in s'
```

**Expected**: `hooks external` shows the rule with the Claude events and their moshi commands. `hooks list` shows a `claude` row with `external` and a `not managed` row for the user's `guard.sh`. Import offers only `guard.sh`.

### Step 4: Refusals

```bash
set -eu
mkdir -p /tmp/glob && cd /tmp/glob && touch a.txt b.txt
# Unquoted, the trailing * becomes a.txt b.txt.
if ss hooks external add --command */moshi-hook * -g 2> err.txt; then exit 1; fi
grep -q "quote the pattern" err.txt
if ss hooks external remove --command '*/other *' --json -g > err.json; then exit 1; fi
python3 -c 'import json; assert "not in hooks.external" in json.load(open("err.json"))["error"]'
if ss hooks external add --file 'a/b.ts' -g; then exit 1; fi
```

**Expected**: all three commands fail without writing; the unquoted pattern names quoting, the JSON error is machine-readable. (A pattern the shell leaves unchanged because nothing matches it reaches skillshare as written.)

### Step 5: Remove, and the hooks are listed again

```bash
set -eu
ss hooks external remove --command '*/moshi-hook *' -g
if grep -q external ~/.config/skillshare/config.yaml; then exit 1; fi
ss hooks list -g
grep '"hooks external"' ~/.local/state/skillshare/logs/operations.log | tail -2
```

**Expected**: remove lists the Claude events "Listed again as not managed" and ends with "Removed command '*/moshi-hook *' from hooks.external". `hooks list` shows the moshi events as `not managed` again. The log has one `add` and one `remove` entry with the command pattern (the dry run and the no-op add are not logged). If the log is elsewhere, find it with `ss log --json`.

### Step 6: Project mode writes the project config only

```bash
set -eu
mkdir -p ~/proj/.skillshare && cd ~/proj && printf 'targets: []\n' > .skillshare/config.yaml
cp ~/.config/skillshare/config.yaml /tmp/global.yaml
ss hooks external add --file 'moshi-hooks*' -p
grep -q "file: moshi-hooks\*" .skillshare/config.yaml
cmp ~/.config/skillshare/config.yaml /tmp/global.yaml
ss hooks external -p --json | python3 -c 'import json,sys; assert json.load(sys.stdin)["rules"][0]["file"]=="moshi-hooks*"'
```

**Expected**: the rule lands in `.skillshare/config.yaml`, the global config is untouched, and the project list shows it ("Matches no hook here." in text output).

## Pass Criteria

- All steps marked PASS.
- No step writes the config on a dry run or a refused command.
