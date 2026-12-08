# CLI E2E Runbook: Claude Code plugin options

Validate that `options:` on a Claude plugin binding reaches Claude Code's user
settings, where Claude Code reads it, and that sync removes only what it wrote.

**Origin**: #1249 — a plugin option had to be set by hand on every machine, and its
settings key contains the marketplace name Skillshare generates.

## Scope

- `plugin check`, `plugin list` and `sync --dry-run` report an options-only difference
  and write nothing.
- `sync` writes a `false` boolean, a number, a choice and a list into
  `pluginConfigs[ID].options`, and Claude Code reports them as configured.
- A second sync changes nothing; `inspect --json` shows the declared options.
- Removing options from config.yaml removes them from `settings.json`; an option set
  in Claude Code itself stays.
- A `sensitive` option is refused without printing its value, and `doctor` warns.
- `plugin remove` leaves no options behind.

## Environment

Run with mdproof in the devcontainer (`ai_docs/tests/mdproof.json` gives the runbook its
own `HOME` and runs `skillshare init`). The devcontainer's Claude Code may be older than
2.1.285, which `plugin configure --json` needs, so step 1 installs a pinned one under
`/tmp`. Run the steps in order; each builds on the one before.

## Steps

### 1. Set up Claude Code and a plugin with options

```bash
npm install --prefix /tmp/claude-2.1.337 @anthropic-ai/claude-code@2.1.337 --silent
export PATH=/workspace/bin:/tmp/claude-2.1.337/node_modules/.bin:$PATH
claude --version
export C=${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml S=$HOME/.claude/settings.json P=$HOME/src/demo
rm -rf $P && mkdir -p $P/.claude-plugin $P/skills/hello
cat > $P/.claude-plugin/plugin.json <<'EOF'
{"name":"demo","version":"1.0.0","userConfig":{
 "endpoint":{"type":"string","title":"E","description":"d","default":"https://default.example"},
 "refGuard":{"type":"boolean","title":"R","description":"d","default":true},
 "limit":{"type":"number","title":"L","description":"d","max":10},
 "mode":{"type":"string","title":"M","description":"d","options":["a","b"],"default":"a"},
 "tags":{"type":"string","title":"T","description":"d","multiple":true},
 "token":{"type":"string","title":"Tok","description":"d","sensitive":true}}}
EOF
printf -- '---\nname: hello\ndescription: hi\n---\nhi\n' > $P/skills/hello/SKILL.md
# edit OLD NEW replaces the first OLD in config.yaml and fails when it is missing.
cat > $HOME/edit <<'EOF'
#!/usr/bin/env python3
import os, sys
p = os.environ["C"]; s = open(p).read()
assert sys.argv[1] in s, "not in config: " + sys.argv[1]
open(p, "w").write(s.replace(sys.argv[1], sys.argv[2], 1))
EOF
chmod +x $HOME/edit
```

**Expected**:
- exit_code: 0
- `2.1.337 (Claude Code)`

### 2. Add the plugin without options

```bash
echo y | skillshare plugin add $P --target claude -g
jq -c '.pluginConfigs' $S
```

**Expected**:
- exit_code: 0
- `demo      claude · installed`
- `null`

### 3. Declare options; check, list and dry run write nothing

```bash
$HOME/edit "          plugin: demo
" "          plugin: demo
          options:
            refGuard: false
            limit: 5
            mode: b
            tags: [x, y]
"
skillshare plugin list -g
skillshare sync plugins --dry-run -g
jq -c '.pluginConfigs' $S
skillshare plugin check demo --json -g
```

**Expected**:
- exit_code: 0
- `options differ from config; sync to set them`
- `Set plugin options in Claude Code's user settings: limit, mode, refGuard, tags.`
- `null`
- `"action":"configure"`
- `"options":{"set":["limit","mode","refGuard","tags"]}`

### 4. Sync writes them where Claude Code reads them

```bash
skillshare sync plugins --json -g > /dev/null
ID=$(jq -r '.pluginConfigs | keys[0]' $S)
jq -c --arg id "$ID" '.pluginConfigs[$id].options' $S
claude plugin configure "$ID" --json | jq -c '.configured | sort'
head -2 $S
skillshare sync plugins --json -g
```

**Expected**:
- exit_code: 0
- `{"limit":5,"mode":"b","refGuard":false,"tags":["x","y"]}`
- `["limit","mode","refGuard","tags"]`
- `  "`
- `"status":"unchanged"`

### 5. Inspect reports no difference without exposing option values

```bash
skillshare plugin inspect demo --json -g
```

**Expected**:
- exit_code: 0
- jq: .packages.demo.bindings.claude | (has("options") | not) and (.optionsChanged // false) == false

### 6. Removing options leaves the user's own

```bash
echo '{"endpoint":"https://mine.example"}' | claude plugin configure "$ID" --values-stdin
$HOME/edit "            mode: b
" ""
$HOME/edit "            tags: [x, y]
" ""
skillshare sync plugins -g
jq -c --arg id "$ID" '.pluginConfigs[$id].options' $S
```

**Expected**:
- exit_code: 0
- `Remove plugin options Skillshare set from Claude Code's user settings: mode, tags.`
- `{"endpoint":"https://mine.example","limit":5,"refGuard":false}`

### 7. A sensitive option is refused

```bash
$HOME/edit "            limit: 5
" "            limit: 5
            token: s3cret
"
skillshare sync plugins -g > $HOME/sync.out 2>&1; echo "sync=$?"
skillshare doctor -g 2>&1 | grep 'demo → claude'
skillshare plugin check demo --json -g > $HOME/check.json
skillshare plugin inspect demo --json -g > $HOME/inspect.json
grep -c s3cret $HOME/sync.out $HOME/check.json $HOME/inspect.json $S
$HOME/edit "            token: s3cret
" ""
```

**Expected**:
- `sync=1`
- `demo → claude: not synced (skip): Option token of demo@`
- `is sensitive; set it in Claude Code with /plugin configure`
- `sync.out:0`
- `check.json:0`
- `inspect.json:0`
- `settings.json:0`

### 8. Remove the plugin

```bash
echo y | skillshare plugin remove demo -g
jq -c '.pluginConfigs' $S
```

**Expected**:
- exit_code: 0
- `demo      claude · removed`
- `{}`

## Pass Criteria

- All steps pass under mdproof.
