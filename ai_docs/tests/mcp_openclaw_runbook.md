---
type: Runbook
title: MCP sync into OpenClaw openclaw.json
description: End-to-end steps that verify MCP sync into the mcp.servers section of openclaw.json, covering path variables, Streamable HTTP, tool filters, SSE and $include refusal, preview, conflicts, backups and removal.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:33:00Z" }
---

# CLI E2E Runbook: OpenClaw MCP

## Scope

Verify OpenClaw `mcp.servers` destinations in `openclaw.json`: path variables,
Streamable HTTP transport, tool filters, OpenClaw options, SSE and `$include`
refusal, preview, conflict protection, backups and managed removal. No server is
launched and no real credentials or OAuth login are used.

## Environment

Run inside the devcontainer with mdproof's per-runbook HOME isolation. Each step
creates its own temporary config and OpenClaw state folder. Use the freshly built
`ss`. When an `openclaw` binary is installed, step 1 also runs
`openclaw config validate` on the written file.

## Steps

### Step 1: Sync into a state folder OpenClaw accepts

```bash
set -eu
MCP_CASE=$(mktemp -d "$HOME/openclaw-sync.XXXXXX")
export SKILLSHARE_CONFIG="$MCP_CASE/config.yaml"
export OPENCLAW_STATE_DIR="$MCP_CASE/openclaw"
export CLAUDE_CONFIG_DIR="$MCP_CASE/claude"
mkdir -p "$OPENCLAW_STATE_DIR"
printf '{\n  // personal settings\n  "gateway": {"port": 18789},\n  "mcp": {"servers": {"personal": {"command": "mine"}}}\n}\n' > "$OPENCLAW_STATE_DIR/openclaw.json"
cat > "$SKILLSHARE_CONFIG" <<'YAML'
targets: {}
mcp:
  servers:
    docs:
      url: https://example.com/mcp
      bearerToken: {fromEnv: DOCS_TOKEN}
      tools: {allow: ["read_*"], deny: [read_secret]}
      targets: [claude, openclaw]
      options:
        openclaw:
          requestTimeoutMs: 120000
YAML
cp "$OPENCLAW_STATE_DIR/openclaw.json" "$MCP_CASE/before"
ss sync mcp --dry-run --json -g | jq -e '.blocked == false and (.changes | length) == 2' >/dev/null
cmp "$OPENCLAW_STATE_DIR/openclaw.json" "$MCP_CASE/before"
ss sync mcp -g >/dev/null
F="$OPENCLAW_STATE_DIR/openclaw.json"
grep -q '"transport": "streamable-http"' "$F"
grep -q 'Bearer ${DOCS_TOKEN}' "$F"
grep -q '"include"' "$F"
grep -q '"requestTimeoutMs": 120000' "$F"
grep -q '// personal settings' "$F"
grep -q '"personal": {"command": "mine"}' "$F"
test ! -e "$HOME/.openclaw/openclaw.json"
if command -v openclaw >/dev/null; then DOCS_TOKEN=x OPENCLAW_CONFIG_PATH="$F" openclaw config validate >/dev/null; fi
ss sync mcp --dry-run --json -g
```

Expected:
- exit_code: 0
- jq: .blocked == false
- jq: [.changes[].action] | all(. == "unchanged")

### Step 2: Import filters and options, and reject SSE

```bash
set -eu
MCP_CASE=$(mktemp -d "$HOME/openclaw-import.XXXXXX")
export SKILLSHARE_CONFIG="$MCP_CASE/config.yaml"
export OPENCLAW_CONFIG_PATH="$MCP_CASE/custom/openclaw.json"
mkdir -p "$MCP_CASE/custom"
printf 'targets: {}\n' > "$SKILLSHARE_CONFIG"
cat > "$OPENCLAW_CONFIG_PATH" <<'JSON'
{"mcp": {"servers": {
  "docs": {"url": "https://example.com/mcp", "transport": "streamable-http", "toolFilter": {"exclude": ["delete_*"]}, "requestTimeoutMs": 120000},
  "legacy": {"url": "https://example.com/sse"},
  "events": {"url": "https://example.com/events", "transport": "sse"}
}}}
JSON
ss mcp import docs --from openclaw --target openclaw -g >/dev/null
grep -q 'delete_\*' "$SKILLSHARE_CONFIG"
grep -q 'requestTimeoutMs: 120000' "$SKILLSHARE_CONFIG"
ss mcp import --from openclaw --json -g
```

Expected:
- exit_code: 0
- jq: .[] | select(.name == "docs") | .problems == [] and .server.tools.deny == ["delete_*"]
- jq: .[] | select(.name == "legacy") | (.problems | length) > 0
- jq: .[] | select(.name == "events") | (.problems | length) > 0

### Step 3: Preserve unmanaged settings through conflict, backup and removal

```bash
set -eu
MCP_CASE=$(mktemp -d "$HOME/openclaw-lifecycle.XXXXXX")
unset OPENCLAW_CONFIG_PATH  # step 2 sets it, and it beats OPENCLAW_STATE_DIR
export SKILLSHARE_CONFIG="$MCP_CASE/config.yaml"
export OPENCLAW_STATE_DIR="$MCP_CASE/openclaw"
mkdir -p "$OPENCLAW_STATE_DIR"
F="$OPENCLAW_STATE_DIR/openclaw.json"
printf 'targets: {}\n' > "$SKILLSHARE_CONFIG"
printf '{\n  // personal settings\n  "gateway": {"port": 18789},\n  "mcp": {"servers": {"personal": {"command": "mine"}}}\n}\n' > "$F"
ss mcp add docs --url https://example.com/mcp --target openclaw -g >/dev/null
ss sync mcp --json -g > "$MCP_CASE/applied.json"
cp "$F" "$MCP_CASE/synced"
ss sync mcp -g >/dev/null
cmp "$F" "$MCP_CASE/synced"
sed -i 's,https://example.com/mcp,https://changed.example/mcp,' "$F"
if ss sync mcp -g > "$MCP_CASE/conflict" 2>&1; then exit 1; fi
grep -q 'https://changed.example/mcp' "$F"
cp "$MCP_CASE/synced" "$F"
BACKUP_ID=$(jq -er '.backupIds[0]' "$MCP_CASE/applied.json")
ss mcp restore "$BACKUP_ID" --dry-run --json -g | jq -e '.blocked == false' >/dev/null
ss mcp remove docs --sync -g >/dev/null
grep -q '// personal settings' "$F"
grep -q '"port": 18789' "$F"
grep -q '"personal": {"command": "mine"}' "$F"
! grep -q 'https://example.com/mcp' "$F"
ss mcp list --json -g
```

Expected:
- exit_code: 0
- jq: .blocked == false and .changes == []

### Step 4: Refuse a file that uses $include

```bash
set -eu
MCP_CASE=$(mktemp -d "$HOME/openclaw-include.XXXXXX")
unset OPENCLAW_CONFIG_PATH  # step 2 sets it, and it beats OPENCLAW_STATE_DIR
export SKILLSHARE_CONFIG="$MCP_CASE/config.yaml"
export OPENCLAW_STATE_DIR="$MCP_CASE/openclaw"
mkdir -p "$OPENCLAW_STATE_DIR"
F="$OPENCLAW_STATE_DIR/openclaw.json"
printf 'targets: {}\n' > "$SKILLSHARE_CONFIG"
printf '{"mcp": {"$include": "./mcp.json5"}}\n' > "$F"
cp "$F" "$MCP_CASE/before"
ss mcp add docs --url https://example.com/mcp --target openclaw -g >/dev/null
if ss sync mcp -g > "$MCP_CASE/out" 2>&1; then exit 1; fi
grep -q 'include' "$MCP_CASE/out"
cmp "$F" "$MCP_CASE/before"
```

Expected:
- exit_code: 0

## Pass Criteria

- All four steps pass.
- Only named managed entries change; comments, other settings and unmanaged servers survive.
- Remote servers carry `transport: streamable-http`; SSE and a `url` without `transport` cannot import.
- `$include` blocks editing and leaves the file unchanged.
