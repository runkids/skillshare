---
type: Runbook
title: Oh My Pi plugin npm dependencies with bun
description: End-to-end steps that verify Skillshare installs an OMP plugin's npm dependencies with bun from its lockfile, skips peers and install scripts, and rolls back the plugin when the bun install fails.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:33:00Z" }
---

# OMP Plugin Dependencies E2E

## Scope

Issue #1152: after `omp plugin install`, Skillshare installs a plugin's npm
dependencies with bun in OMP's cache folder. Verify that dependencies are installed
from the plugin's own lockfile, that peer dependencies and every install script are
skipped, that sync installs dependencies missing from an existing install, that project
scope installs into its own cache entry, and that a failed bun
install removes the plugin from the scope again while keeping the cache.

## Environment

Run in the devcontainer with a fresh `ssenv`, network access to the npm registry,
and native OMP 18.6.1 or later plus bun on PATH (for example
`bun add -g @oh-my-pi/pi-coding-agent`). Each step builds the CLI and creates its own
plugin source. No Agent session starts and no extension code runs.

## Steps

### 1. Install dependencies for a user-scope plugin

```bash
set -eu
cd /workspace
go build -o "$HOME/omp-deps-skillshare" ./cmd/skillshare
ss="$HOME/omp-deps-skillshare"
source="$HOME/deps-source"
mkdir -p "$source/.claude-plugin" "$source/skills/deps"
cat > "$source/.claude-plugin/plugin.json" <<'EOF'
{"name":"deps-probe","version":"1.0.0"}
EOF
cat > "$source/package.json" <<EOF
{"name":"deps-runtime","version":"1.0.0",
 "scripts":{"postinstall":"touch $HOME/postinstall-ran"},
 "dependencies":{"is-number":"^7.0.0"},
 "peerDependencies":{"left-pad":"1.3.0"}}
EOF
cat > "$source/skills/deps/SKILL.md" <<'EOF'
---
name: deps
description: Inert dependency fixture
---
No executable resources.
EOF
(cd "$source" && bun install --lockfile-only --ignore-scripts > /dev/null)
test -f "$source/bun.lock" && test ! -e "$source/node_modules"
cd "$HOME"
"$ss" plugin add "$source" --target omp --dry-run --json -g > "$HOME/deps-plan.json"
jq -e '.blocked == false and .changes[0].messageKey == "plugins.note.ompDependencies"' "$HOME/deps-plan.json" > /dev/null
"$ss" plugin add "$source" --target omp --no-tui -g > "$HOME/deps-add.log"
cache=$(omp plugin list --json | jq -r '.marketplace[] | select(.scope == "user") | .entries[0].installPath')
test -f "$cache/bun.lock"
jq -e '.version == "7.0.0"' "$cache/node_modules/is-number/package.json" > /dev/null
test ! -e "$cache/node_modules/left-pad"
test ! -e "$HOME/postinstall-ran"
test "$(readlink "$HOME/.omp/plugins/node_modules/deps-runtime")" = "$cache"
printf '{"installed":true,"lockfile":true,"peerSkipped":true,"scriptsRan":false}\n'
```

**Expected:**
- exit_code: 0
- jq: .installed and .lockfile and .peerSkipped and (.scriptsRan == false)

### 2. Sync installs dependencies missing from an earlier install

```bash
set -eu
ss="$HOME/omp-deps-skillshare"
cache=$(omp plugin list --json | jq -r '.marketplace[] | select(.scope == "user") | .entries[0].installPath')
rm -rf "$cache/node_modules"
cd "$HOME"
"$ss" sync plugins --dry-run --json -g > "$HOME/deps-repair-plan.json"
jq -e '.blocked == false and any(.changes[]; .action == "noop" and .guidance and .messageKey == "plugins.note.ompDependenciesMissing")' "$HOME/deps-repair-plan.json" > /dev/null
"$ss" sync plugins --json -g > "$HOME/deps-repair.json"
jq -e 'all(.results[]; .status == "unchanged")' "$HOME/deps-repair.json" > /dev/null
jq -e '.version == "7.0.0"' "$cache/node_modules/is-number/package.json" > /dev/null
test ! -e "$HOME/postinstall-ran"
"$ss" sync plugins --dry-run --json -g | jq -e 'all(.changes[]; (.guidance // false) | not)' > /dev/null
printf '{"repaired":true,"scriptsRan":false}\n'
```

**Expected:**
- exit_code: 0
- jq: .repaired and (.scriptsRan == false)

### 3. Install dependencies for a project-scope plugin

```bash
set -eu
cd /workspace
go build -o "$HOME/omp-deps-project-skillshare" ./cmd/skillshare
ss="$HOME/omp-deps-project-skillshare"
project="$HOME/deps-project"
source="$HOME/deps-project-source"
mkdir -p "$source/.claude-plugin" "$source/skills/deps" "$project/.skillshare/skills" "$project/.omp"
cat > "$source/.claude-plugin/plugin.json" <<'EOF'
{"name":"deps-project-probe","version":"1.0.0"}
EOF
cat > "$source/package.json" <<'EOF'
{"name":"deps-project-runtime","version":"1.0.0","dependencies":{"is-number":"7.0.0"}}
EOF
cat > "$source/skills/deps/SKILL.md" <<'EOF'
---
name: deps
description: Inert project dependency fixture
---
No executable resources.
EOF
cat > "$project/.skillshare/config.yaml" <<'EOF'
source: ./skills
targets:
  omp:
    path: .omp/skills
EOF
cd "$project"
"$ss" plugin add "$source" --target omp --no-tui -p > "$HOME/deps-project-add.log"
cache=$(omp plugin list --json | jq -r '.marketplace[] | select(.scope == "project") | .entries[0].installPath')
test -f "$cache/node_modules/is-number/package.json"
test "$(readlink "$project/.omp/plugins/node_modules/deps-project-runtime")" = "$cache"
printf '{"projectInstalled":true}\n'
```

**Expected:**
- exit_code: 0
- jq: .projectInstalled

### 4. A failed bun install removes the plugin from the scope and keeps the cache

```bash
set -eu
cd /workspace
go build -o "$HOME/omp-deps-fail-skillshare" ./cmd/skillshare
ss="$HOME/omp-deps-fail-skillshare"
source="$HOME/deps-fail-source"
mkdir -p "$source/.claude-plugin" "$source/skills/deps"
cat > "$source/.claude-plugin/plugin.json" <<'EOF'
{"name":"deps-fail-probe","version":"1.0.0"}
EOF
cat > "$source/package.json" <<'EOF'
{"name":"deps-fail-runtime","version":"1.0.0","dependencies":{"@skillshare-e2e/no-such-package":"1.0.0"}}
EOF
cat > "$source/skills/deps/SKILL.md" <<'EOF'
---
name: deps
description: Inert failing dependency fixture
---
No executable resources.
EOF
cd "$HOME"
status=0
"$ss" plugin add "$source" --target omp --json -g > "$HOME/deps-fail.json" || status=$?
test "$status" -ne 0
jq -e '.results[0].status == "failed" and .results[0].messageKey == "plugins.error.ompDependencies"' "$HOME/deps-fail.json" > /dev/null
omp plugin list --json | jq -e '.marketplace | all(.id | startswith("deps-fail-probe@") | not)' > /dev/null
test ! -e "$HOME/.omp/plugins/node_modules/deps-fail-runtime"
ls -d "$HOME"/.omp/plugins/cache/plugins/*___deps-fail-probe___1.0.0 > /dev/null
printf '{"failed":true,"removedFromScope":true,"cacheKept":true}\n'
```

**Expected:**
- exit_code: 0
- jq: .failed and .removedFromScope and .cacheKept
