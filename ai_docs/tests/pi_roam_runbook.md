# Pi Roam file delivery

## Scope

Verify the two project readers, a separate global target and a project-only MCP connection without a running Pi.

## Environment

Use a fresh mdproof home in the devcontainer. No network or account is needed.

## Steps

### 1. Register both readers and deliver one skill

```bash
set -eu
mkdir -p ~/shop ~/.config/skillshare/skills/roam-example
printf '%s\n' '---' 'name: roam-example' 'description: Example' '---' '# Example' > ~/.config/skillshare/skills/roam-example/SKILL.md
ss project add ~/shop --target pi,pi-roam
ss project sync shop
test -f ~/shop/.pi/skills/roam-example/SKILL.md
test ! -f ~/shop/.skillshare/config.yaml
ss project show shop --json
```

Expected:
- exit_code: 0
- pi-roam

### 2. Deliver a repository-local server without changing the global file

```bash
set -eu
mkdir ~/team
cd ~/team
ss init -p --targets pi-roam
ss mcp add docs -p --target pi-roam --url https://example.org/mcp --sync
test ! -e ~/.config/pi/mcp.json
cat .pi/mcp.json
```

Expected:
- exit_code: 0
- mcpServers
- https://example.org/mcp

### 3. Keep instance operations outside project mode

```bash
cd ~/team
ss plugin list -p --target pi-roam --json
```

Expected:
- exit_code: 1
- global mode

## Pass Criteria

Both tools remain registered, one project folder receives the skill, and the project can configure MCP without access to the default plugin instance.
