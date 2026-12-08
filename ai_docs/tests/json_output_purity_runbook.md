# JSON Output Purity E2E Runbook

Validates that `--json` mode outputs pure JSON to stdout (no UI noise) and that non-JSON mode remains unaffected by the `--json` refactoring.

## Scope

- `ss status --json` / `ss status --project --json`
- `ss sync --json` / `ss sync --all --json`
- `ss install --json` (local path)
- `ss uninstall --json` (success + error paths), `ss uninstall -p --json`, `ss uninstall agents --json`
- First run in a fresh folder with `-p --json`: `status`, `list`, `diff`, `diff agents`, `target list` print the init hint and write nothing; `sync` initializes, as does a read-only command in a shared repo that ignores `config.yaml`
- `ss diff --json`
- `ss collect --json`
- `ss update --json --dry-run`
- Non-JSON regression: `ss status`, `ss sync`, `ss list` still produce human-readable output

## Environment

Run inside devcontainer. Setup hook in `mdproof.json` handles `ss init -g`.
Requires: `jq`

## Steps

### Step 1: Create skills and sync

```bash
mkdir -p ~/.config/skillshare/skills/alpha
echo "# Alpha skill" > ~/.config/skillshare/skills/alpha/SKILL.md
mkdir -p ~/.config/skillshare/skills/beta
echo "# Beta skill" > ~/.config/skillshare/skills/beta/SKILL.md
ss sync
```

Expected:
- exit_code: 0
- Synced

### Step 2: status --json outputs pure JSON

```bash
OUTPUT=$(ss status --json)
echo "$OUTPUT" | jq -e ".skill_count >= 2" && echo "FIELD_CHECK=OK" || echo "FIELD_CHECK=FAIL"
echo "$OUTPUT" | jq -e ".targets | length >= 1" && echo "TARGETS=OK" || echo "TARGETS=FAIL"
echo "$OUTPUT" | jq -e ".audit" && echo "AUDIT=OK" || echo "AUDIT=FAIL"
echo "$OUTPUT" | jq -e ".version" && echo "VERSION=OK" || echo "VERSION=FAIL"
# Verify first char is { (pure JSON, no banner/spinner)
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- FIELD_CHECK=OK
- TARGETS=OK
- AUDIT=OK
- VERSION=OK
- PURE_JSON=OK

### Step 3: sync --json outputs pure JSON

```bash
OUTPUT=$(ss sync --json)
echo "$OUTPUT" | jq -e ".targets >= 1" && echo "TARGETS=OK" || echo "TARGETS=FAIL"
echo "$OUTPUT" | jq -e ".linked >= 0" && echo "LINKED=OK" || echo "LINKED=FAIL"
echo "$OUTPUT" | jq -e ".details | length >= 1" && echo "DETAILS=OK" || echo "DETAILS=FAIL"
echo "$OUTPUT" | jq -e ".duration" && echo "DURATION=OK" || echo "DURATION=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- TARGETS=OK
- LINKED=OK
- DETAILS=OK
- DURATION=OK
- PURE_JSON=OK

### Step 4: sync --all --json outputs pure JSON

```bash
OUTPUT=$(ss sync --all --json)
echo "$OUTPUT" | jq -e "." > /dev/null 2>&1 && echo "VALID_JSON=OK" || echo "VALID_JSON=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- VALID_JSON=OK
- PURE_JSON=OK

### Step 5: list --json outputs pure JSON

```bash
OUTPUT=$(ss list --json)
echo "$OUTPUT" | jq -e "length >= 2" && echo "COUNT=OK" || echo "COUNT=FAIL"
echo "$OUTPUT" | jq -e ".[0].name" && echo "HAS_NAME=OK" || echo "HAS_NAME=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "[" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- COUNT=OK
- HAS_NAME=OK
- PURE_JSON=OK

### Step 6: diff --json outputs pure JSON

```bash
OUTPUT=$(ss diff --json)
echo "$OUTPUT" | jq -e ".targets" && echo "TARGETS=OK" || echo "TARGETS=FAIL"
echo "$OUTPUT" | jq -e ".duration" && echo "DURATION=OK" || echo "DURATION=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- TARGETS=OK
- DURATION=OK
- PURE_JSON=OK

### Step 7: install --json (local path) outputs pure JSON

Note: `ss install <path>` uses the **directory name** as the skill name, not the `name` field in SKILL.md.

```bash
mkdir -p /tmp/ext-skill
echo -e "---\nname: ext-test\n---\n# External" > /tmp/ext-skill/SKILL.md
OUTPUT=$(ss install /tmp/ext-skill --json --force)
echo "$OUTPUT" | jq -e ".skills | length >= 1" && echo "SKILLS=OK" || echo "SKILLS=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- SKILLS=OK
- PURE_JSON=OK

### Step 8: uninstall --json outputs pure JSON

```bash
OUTPUT=$(ss uninstall ext-skill --json)
echo "$OUTPUT" | jq -e ".removed | length >= 1" && echo "REMOVED=OK" || echo "REMOVED=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- REMOVED=OK
- PURE_JSON=OK

### Step 9: uninstall --json error path returns JSON error envelope

```bash
OUTPUT=$(ss uninstall nonexistent-skill --json 2>&1) || true
echo "$OUTPUT" | jq -e ".error" && echo "ERROR_FIELD=OK" || echo "ERROR_FIELD=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- ERROR_FIELD=OK
- PURE_JSON=OK

### Step 10: collect --json outputs pure JSON (no local skills)

```bash
OUTPUT=$(ss collect --json --all)
echo "$OUTPUT" | jq -e "." > /dev/null 2>&1 && echo "VALID_JSON=OK" || echo "VALID_JSON=FAIL"
echo "$OUTPUT" | jq -e ".pulled" && echo "PULLED=OK" || echo "PULLED=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- VALID_JSON=OK
- PULLED=OK
- PURE_JSON=OK

### Step 11: update --json --dry-run outputs pure JSON

```bash
OUTPUT=$(ss update --all --json --dry-run)
echo "$OUTPUT" | jq -e ".dry_run == true" && echo "DRY_RUN=OK" || echo "DRY_RUN=FAIL"
echo "$OUTPUT" | jq -e ".skipped >= 0" && echo "SKIPPED=OK" || echo "SKIPPED=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- DRY_RUN=OK
- SKIPPED=OK
- PURE_JSON=OK

### Step 12: Non-JSON regression — status still shows human-readable output

```bash
OUTPUT=$(ss status 2>&1)
echo "$OUTPUT" | grep -q "skillshare" && echo "BANNER=OK" || echo "BANNER=FAIL"
echo "$OUTPUT" | grep -qi "source" && echo "SOURCE=OK" || echo "SOURCE=FAIL"
echo "$OUTPUT" | grep -qi "target" && echo "TARGET=OK" || echo "TARGET=FAIL"
# Must NOT start with { (not JSON)
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" != "{" ] && echo "NOT_JSON=OK" || echo "NOT_JSON=FAIL"
```

Expected:
- exit_code: 0
- BANNER=OK
- SOURCE=OK
- TARGET=OK
- NOT_JSON=OK

### Step 13: Non-JSON regression — sync still shows human-readable output

```bash
OUTPUT=$(ss sync 2>&1)
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" != "{" ] && echo "NOT_JSON=OK" || echo "NOT_JSON=FAIL"
echo "$OUTPUT" | grep -qi "sync\|linked\|target\|skill" && echo "READABLE=OK" || echo "READABLE=FAIL"
```

Expected:
- exit_code: 0
- NOT_JSON=OK
- READABLE=OK

### Step 14: Non-JSON regression — list still shows human-readable output

```bash
OUTPUT=$(ss list 2>&1)
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" != "[" ] && echo "NOT_JSON=OK" || echo "NOT_JSON=FAIL"
echo "$OUTPUT" | grep -q "alpha\|beta" && echo "SKILLS_SHOWN=OK" || echo "SKILLS_SHOWN=FAIL"
```

Expected:
- exit_code: 0
- NOT_JSON=OK
- SKILLS_SHOWN=OK

### Step 15: status --project --json in project mode

```bash
SKILLSHARE_DEV_ALLOW_WORKSPACE_PROJECT=1
mkdir -p /tmp/test-proj/.skillshare/skills/proj-skill
echo "# Proj Skill" > /tmp/test-proj/.skillshare/skills/proj-skill/SKILL.md
mkdir -p /tmp/test-proj/.claude/commands
cat > /tmp/test-proj/.skillshare/config.yaml << EOF
targets:
  - name: claude
    path: /tmp/test-proj/.claude/commands
EOF
cd /tmp/test-proj
OUTPUT=$(ss status --project --json)
echo "$OUTPUT" | jq -e ".skill_count >= 1" && echo "SKILL_COUNT=OK" || echo "SKILL_COUNT=FAIL"
echo "$OUTPUT" | jq -e ".version" && echo "VERSION=OK" || echo "VERSION=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- SKILL_COUNT=OK
- VERSION=OK
- PURE_JSON=OK

### Step 16: target list --json outputs pure JSON

```bash
OUTPUT=$(ss target list --json)
echo "$OUTPUT" | jq -e ".targets | length >= 1" && echo "HAS_TARGETS=OK" || echo "HAS_TARGETS=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- HAS_TARGETS=OK
- PURE_JSON=OK

### Step 17: uninstall -p --json outputs pure JSON on a fresh project

`uninstall` writes, so its first `-p` run initializes the project; the banner must stay off stdout.

```bash
rm -rf /tmp/json-proj && mkdir -p /tmp/json-proj && cd /tmp/json-proj
OUTPUT=$(ss uninstall nosuch -p --json 2>/dev/null) || true
echo "$OUTPUT" | jq -e ".error" && echo "ERROR_FIELD=OK" || echo "ERROR_FIELD=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- ERROR_FIELD=OK
- PURE_JSON=OK

### Step 18: uninstall agents --json reports a missing agent

```bash
OUTPUT=$(ss uninstall agents nosuch --json -g 2>/dev/null) || true
echo "$OUTPUT" | jq -e ".error" && echo "ERROR_FIELD=OK" || echo "ERROR_FIELD=FAIL"
FIRST=$(echo "$OUTPUT" | head -c1)
[ "$FIRST" = "{" ] && echo "PURE_JSON=OK" || echo "PURE_JSON=FAIL"
```

Expected:
- exit_code: 0
- ERROR_FIELD=OK
- PURE_JSON=OK

### Step 19: other -p --json commands on a fresh folder

A read-only command does not initialize a fresh folder: it prints the init hint
as a JSON error and leaves the folder empty. `sync` writes, so it initializes the
project, and so does a read-only command in a shared repo whose
`.skillshare/.gitignore` ignores `config.yaml`. Their init banners must stay off
stdout, and `sync agents` must print pure JSON too.

```bash
for cmd in "status -p --json" "list -p --json" "diff -p --json" "diff agents -p --json" "target list -p --json" "sync -p --dry-run --json" "hooks sync -p --dry-run --json"; do
  rm -rf /tmp/json-proj && mkdir -p /tmp/json-proj && cd /tmp/json-proj
  OUTPUT=$(ss $cmd 2>/dev/null) || true
  ERR=$(echo "$OUTPUT" | jq -r .error)
  [ "$ERR" = "project not initialized: run 'skillshare init -p' first" ] && [ -z "$(ls -A)" ] && echo "INIT_HINT=OK $cmd" || echo "INIT_HINT=FAIL $cmd"
done
rm -rf /tmp/json-proj && mkdir -p /tmp/json-proj && cd /tmp/json-proj
OUTPUT=$(ss sync -p --json 2>/dev/null) || true
echo "$OUTPUT" | jq -e . >/dev/null && [ -f .skillshare/config.yaml ] && echo "INIT_JSON=OK sync -p --json" || echo "INIT_JSON=FAIL sync -p --json"
rm -rf /tmp/json-proj && mkdir -p /tmp/json-proj && cd /tmp/json-proj
OUTPUT=$(ss sync agents -p --json 2>/dev/null) || true
echo "$OUTPUT" | jq -e . >/dev/null && echo "PURE_JSON=OK sync agents -p --json" || echo "PURE_JSON=FAIL sync agents -p --json"
for cmd in "status -p --json" "list -p --json"; do
  rm -rf /tmp/json-proj && mkdir -p /tmp/json-proj/.skillshare && cd /tmp/json-proj
  printf '/config.yaml\n' > .skillshare/.gitignore
  OUTPUT=$(ss $cmd 2>/dev/null) || true
  echo "$OUTPUT" | jq -e . >/dev/null && [ -f .skillshare/config.yaml ] && echo "SHARED_JSON=OK $cmd" || echo "SHARED_JSON=FAIL $cmd"
done
```

Expected:
- exit_code: 0
- INIT_HINT=OK status -p --json
- INIT_HINT=OK list -p --json
- INIT_HINT=OK diff -p --json
- INIT_HINT=OK diff agents -p --json
- INIT_HINT=OK target list -p --json
- INIT_HINT=OK sync -p --dry-run --json
- INIT_HINT=OK hooks sync -p --dry-run --json
- INIT_JSON=OK sync -p --json
- PURE_JSON=OK sync agents -p --json
- SHARED_JSON=OK status -p --json
- SHARED_JSON=OK list -p --json

## Pass Criteria

- All 19 steps PASS
- All `--json` outputs start with `{` or `[` (pure JSON)
- Error paths return JSON error envelope with non-zero exit code
- Non-JSON commands still produce human-readable output
