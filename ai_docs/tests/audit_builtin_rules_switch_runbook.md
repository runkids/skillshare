# CLI E2E Runbook: Built-in Rules Switch

Verify that `audit rules builtin` turns every built-in rule off and back on,
keeps custom rules and overrides, and lets a project override the global choice.

**Origin**: the built-in rules switch proposal — verifies the `builtin` key of `audit-rules.yaml`.

## Scope

- Declining the warning writes nothing; confirming writes `builtin: false`.
- While off, only custom rules report, and the JSON state names the deciding file.
- Turning back on keeps custom rules and per-rule overrides.
- A project file turns the rules back on for that project only, and records the
  choice also when the global file agrees.
- A scan says that the built-in rules are off.

## Environment

Run in the devcontainer with the skillshare-cli-e2e-test workflow and an isolated
ssenv HOME/TMPDIR. Build `bin/skillshare` first. Fixtures are generated text and
are never executed. No network or existing skills are needed.

Use mdproof with `--build true --setup true --step-setup true
--step-teardown true --teardown true --isolation per-runbook --workdir '$HOME'`
to avoid the directory-wide legacy cleanup hooks. Each step creates its own
fixtures and configuration under TMPDIR.

## Steps

### 1. Turn built-in rules off and back on

```bash
set -eu
fixture="$TMPDIR/builtin-switch"
mkdir -p "$fixture/skills"
export SKILLSHARE_CONFIG="$fixture/config.yaml"
printf 'source: %s\ntargets: {}\n' "$fixture/skills" > "$SKILLSHARE_CONFIG"
printf '# Install\nsudo apt install jq\nTODO: document flags\n' > "$fixture/notes.md"
cat > "$fixture/audit-rules.yaml" <<'YAML'
rules:
  - id: custom-todo
    severity: MEDIUM
    pattern: custom-todo
    message: "TODO found"
    regex: 'TODO'
  - id: shell-chain-0
    enabled: false
YAML
printf 'n\n' | ss audit rules builtin off -g > "$fixture/declined.txt"
grep -q Cancelled "$fixture/declined.txt"
if grep -q 'builtin:' "$fixture/audit-rules.yaml"; then echo 'unexpected builtin key'; exit 1; fi
printf 'y\n' | ss audit rules builtin off -g > /dev/null
grep -q 'builtin: false' "$fixture/audit-rules.yaml"
ss audit rules builtin -g --format json > "$fixture/state-off.json"
ss audit -g "$fixture/notes.md" --format json > "$fixture/off.json" || true
ss audit rules builtin on -g > /dev/null
ss audit -g "$fixture/notes.md" --format json > "$fixture/on.json" || true
grep -q 'shell-chain-0' "$fixture/audit-rules.yaml"
if grep -q 'builtin:' "$fixture/audit-rules.yaml"; then echo 'unexpected builtin key'; exit 1; fi
jq -n --slurpfile s "$fixture/state-off.json" --slurpfile f "$fixture/off.json" \
  --slurpfile n "$fixture/on.json" '{state:$s[0], off:$f[0], on:$n[0]}'
```

Expected:
- exit_code: 0
- jq: .state.enabled == false and .state.source == "global"
- jq: .off.summary.builtinRulesOff == true and .on.summary.builtinRulesOff == null
- jq: [.off.results[].findings[]?.ruleId] == ["custom-todo"]
- jq: [.on.results[].findings[]?.ruleId] | index("destructive-commands-2") != null
- jq: [.on.results[].findings[]?.ruleId] | index("custom-todo") != null

### 2. Turn built-in rules back on in one project

```bash
set -eu
fixture="$TMPDIR/builtin-project"
mkdir -p "$fixture/skills" "$fixture/project/.skillshare/skills"
export SKILLSHARE_CONFIG="$fixture/config.yaml"
printf 'source: %s\ntargets: {}\n' "$fixture/skills" > "$SKILLSHARE_CONFIG"
printf 'targets: []\n' > "$fixture/project/.skillshare/config.yaml"
ss audit rules builtin off --yes -g > /dev/null
cd "$fixture/project"
ss audit rules builtin -p --format json > "$fixture/inherited.json"
ss audit rules builtin on -p > /dev/null
grep -q 'builtin: true' .skillshare/audit-rules.yaml
ss audit rules builtin -p --format json > "$fixture/project.json"
ss audit rules builtin -g --format json > "$fixture/global.json"
ss audit rules builtin off --yes -p > /dev/null
grep -q 'builtin: false' .skillshare/audit-rules.yaml
jq -n --slurpfile i "$fixture/inherited.json" --slurpfile p "$fixture/project.json" \
  --slurpfile g "$fixture/global.json" '{inherited:$i[0], project:$p[0], global:$g[0]}'
```

Expected:
- exit_code: 0
- jq: .inherited.enabled == false and .inherited.source == "global"
- jq: .project.enabled == true and .project.source == "project"
- jq: .global.enabled == false

## Pass Criteria

Both steps pass every assertion. All fixtures and configuration stay in the
runner's temporary environment; the run does not access user data.
