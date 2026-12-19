# CLI E2E Runbook: Share definitions across two machines

## Scope

Check that a new extra travels with its repository, that a pending MCP server
stays out of local config, and that removing a definition cleans up only the
files delivered by Skillshare. The two machines exchange files without Git.

## Environment

Run with mdproof inside the devcontainer. Each fixture has its own home,
config and state. Neither fixture needs credentials or an installed Agent.

## Steps

### 1. Prepare two homes and publish one server

```bash
pair="$HOME/pair"
mkdir -p "$pair"
cat > "$pair/machine" <<'SCRIPT'
  pair="$HOME/pair"
  export HOME="$pair/$1"
  shift
  unset CLAUDE_CONFIG_DIR CODEX_HOME PI_CODING_AGENT_DIR
  export XDG_CONFIG_HOME="$HOME/.config" XDG_STATE_HOME="$HOME/.local/state"
  export XDG_DATA_HOME="$HOME/.local/share" XDG_CACHE_HOME="$HOME/.cache"
  export SKILLSHARE_CONFIG="$HOME/.config/skillshare/config.yaml"
  /workspace/bin/skillshare "$@" -g
SCRIPT
for host in a b; do
  base="$pair/$host/.config/skillshare"
  mkdir -p "$base/extras" "$base/skills" "$pair/$host/.claude/skills"
  printf 'git_root: extras\ntargets:\n  claude:\n    skills:\n      path: ~/.claude/skills\n' > "$base/config.yaml"
done
a="$pair/a/.config/skillshare/extras"
b="$pair/b/.config/skillshare/extras"
printf 'git_root: extras\ntargets:\n  claude:\n    skills:\n      path: ~/.claude/skills\nmcp:\n  targets: [claude]\n  servers:\n    docs:\n      command: docs-server\n      env:\n        DOCS_TOKEN: {fromEnv: DOCS_TOKEN}\n' > "$a/../config.yaml"
bash "$pair/machine" a extras init team --target "$pair/a/.claude/rules" --no-tui >/dev/null
bash "$pair/machine" a extras init private --target "$pair/a/.claude/private" --machine-local >/dev/null
printf 'Team rule\n' > "$a/team/team.md"
bash "$pair/machine" a shared publish mcp docs >/dev/null
cat "$a/.skillshare.json"
```

Expected:
- jq: .extras.team.targets[0].tool == "claude" and .extras.team.targets[0].path == "rules"
- jq: (.extras | has("private") | not) and .mcp.docs.env.DOCS_TOKEN.fromEnv == "DOCS_TOKEN"

### 2. Deliver the rules on the second machine without accepting the server

```bash
pair="$HOME/pair"
a="$pair/a/.config/skillshare/extras"
b="$pair/b/.config/skillshare/extras"
cp -R "$a/." "$b/"
bash "$pair/machine" b sync --json >/dev/null &&
grep -qx "Team rule" "$pair/b/.claude/rules/team.md" &&
! grep -q docs-server "$b/../config.yaml" &&
bash "$pair/machine" b shared list --json
```

Expected:
- jq: any(.[]; .kind == "mcp" and .name == "docs" and .status == "pending")
- jq: any(.[]; .kind == "extras" and .name == "team" and .status == "enabled")

### 3. Disable and re-enable the definition locally

```bash
pair="$HOME/pair"
a="$pair/a/.config/skillshare/extras"
b="$pair/b/.config/skillshare/extras"
bash "$pair/machine" b shared disable extras team &&
bash "$pair/machine" b sync extras &&
test ! -L "$pair/b/.claude/rules/team.md" &&
cmp "$a/.skillshare.json" "$b/.skillshare.json" &&
bash "$pair/machine" b shared enable extras team &&
bash "$pair/machine" b sync extras &&
grep -x "Team rule" "$pair/b/.claude/rules/team.md"
```

Expected:
- exit_code: 0
- Team rule

### 4. Withdraw the last extra and preserve an unrelated file

```bash
pair="$HOME/pair"
a="$pair/a/.config/skillshare/extras"
b="$pair/b/.config/skillshare/extras"
printf 'Local note\n' > "$pair/b/.claude/rules/local.md"
bash "$pair/machine" a extras remove team --force &&
cp "$a/.skillshare.json" "$b/.skillshare.json" &&
bash "$pair/machine" b sync extras &&
test ! -e "$pair/b/.claude/rules/team.md" &&
test ! -L "$pair/b/.claude/rules/team.md" &&
grep -x 'Local note' "$pair/b/.claude/rules/local.md"
```

Expected:
- exit_code: 0
- Local note

## Pass Criteria

The shared file contains the tool-relative path and an environment reference.
Machine B can opt out without changing that file. It loses only the managed
rule on withdrawal. The server remains pending until local review.
