# Pi Roam file delivery

## Scope

Verify the two project readers, a separate global target, a project-only MCP connection and a global hook without a running Pi.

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

### 4. Write a hook as a plugin folder and take it away again

```bash
set -eu
mkdir -p ~/.config/pi/plugins/mine
printf '%s\n' 'export default defineExtension({ hooks: [] });' > ~/.config/pi/plugins/mine/worker.ts
printf '%s\n' 'bindings:' '  pi-roam:' '    code: "// worker"' > ~/guard.yaml
ss hooks add guard --file ~/guard.yaml --sync -g
ls ~/.config/pi/plugins/skillshare-guard
grep skillshare.guard ~/.config/pi/plugins/skillshare-guard/plugin.json
ss hooks list -g
ss hooks remove guard --sync -g
ls ~/.config/pi/plugins
```

Expected:
- exit_code: 0
- plugin.json
- plugin.ts
- worker.ts
- mine

### 5. Refuse a hook for one project

```bash
cd ~/team
ss hooks add guard --file ~/guard.yaml -p
```

Expected:
- exit_code: 1
- none per project

## Pass Criteria

Both tools remain registered, one project folder receives the skill, the project can configure MCP without access to the default plugin instance, and a hook gets a plugin folder of its own beside the user's, only in global mode.
