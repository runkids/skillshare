# CLI E2E Runbook: Start an Agent on an account

Validate `skillshare run`: the account's variables, unchanged arguments, the list, and `--dry-run`.

**Origin**: Issue #1301 — start an account target's Agent without remembering its variables.

## Scope

- `run` replaces itself with the Agent: arguments, folder and exit code are the Agent's own.
- An account gets its folder; a plain target does not, even from inside an account's shell.
- `unset_env` removes a key; `--dry-run` never prints a value.
- `run` and `target list --json` describe the same account.
- `run` leaves the config unchanged.

## Environment

Run inside the devcontainer with mdproof, which gives the runbook its own `HOME`. The Agents are shell scripts in
`~/fakebin`, so no login or network is needed.

## Steps

### 1. Setup: fake Agents and two accounts

```bash
mkdir -p ~/fakebin
cat > ~/fakebin/claude <<'SH'
#!/bin/sh
echo "dir=[$CLAUDE_CONFIG_DIR] key=[$ANTHROPIC_API_KEY] in=[$PWD]"
for a in "$@"; do echo "arg=[$a]"; done
exit 7
SH
cat > ~/fakebin/opencode <<'SH'
#!/bin/sh
[ "$1" = --version ] && { echo "opencode v2.7.0"; exit 0; }
echo "dir=[$OPENCODE_CONFIG_DIR] args=[$*]"
SH
chmod +x ~/fakebin/*
cat > ~/.config/skillshare/config.yaml <<YAML
source: ~/.config/skillshare/skills
targets:
  claude: {}
  opencode: {}
  windsurf: {}
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
    unset_env: [ANTHROPIC_API_KEY]
  opencode-work:
    agent: opencode
    config_dir: ~/.oc-work
YAML
md5sum ~/.config/skillshare/config.yaml > ~/before.md5
```

**Expected:**

- exit_code: 0

### 2. List what can be started

```bash
PATH=~/fakebin:$PATH ss run --json
```

**Expected:**

- exit_code: 0
- jq: [.targets[].name] == ["claude", "claude-work", "opencode", "opencode-work"]

### 3. Start an account

```bash
cd /tmp
PATH=~/fakebin:$PATH ANTHROPIC_API_KEY=sk-secret ss run claude-work -p "two words" --dry-run -- -g; echo "exit=$?"
```

**Expected:**

- regex: dir=\[/.+/\.claude-work\] key=\[\] in=\[/tmp\]
- regex: arg=\[-p\]\narg=\[two words\]\narg=\[--dry-run\]\narg=\[--\]\narg=\[-g\]
- exit=7

### 4. Plain target from inside the account's shell

```bash
PATH=~/fakebin:$PATH CLAUDE_CONFIG_DIR=~/.claude-work ANTHROPIC_API_KEY=sk-secret ss run claude; echo "exit=$?"
PATH=~/fakebin:$PATH CLAUDE_CONFIG_DIR=~/dotfiles ss run claude; echo "exit=$?"
```

**Expected:**

- dir=[] key=[sk-secret]
- regex: dir=\[/.+/dotfiles\]

### 5. OpenCode 2 gets a server of its own

```bash
PATH=~/fakebin:$PATH ss run opencode-work hello
PATH=~/fakebin:$PATH ss run opencode hello
```

**Expected:**

- regex: dir=\[/.+/\.oc-work\] args=\[--standalone hello\]
- dir=[] args=[hello]

### 6. Dry run

```bash
PATH=~/fakebin:$PATH ANTHROPIC_API_KEY=sk-secret ss run --dry-run claude-work -p "two words"
```

**Expected:**

- exit_code: 0
- -p 'two words'
- CLAUDE_CONFIG_DIR
- ANTHROPIC_API_KEY
- Not sk-secret

### 7. Target list and config

```bash
md5sum -c ~/before.md5 >&2 && ss target list --json -g
```

**Expected:**

- exit_code: 0
- jq: .targets[] | select(.name == "claude-work") | .agent == "claude" and (.configDir | endswith("/.claude-work")) and (.env | has("CLAUDE_CONFIG_DIR")) and .unsetEnv == ["ANTHROPIC_API_KEY"]
- jq: .targets[] | select(.name == "opencode-work") | .agent == "opencode" and (has("env") | not)

## Pass Criteria

- All steps marked PASS.
- No value of a variable appears in the output of step 6.
