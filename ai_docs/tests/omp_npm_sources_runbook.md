---
type: Runbook
title: Oh My Pi plugins from npm sources
description: End-to-end steps that verify plugin add npm with an OMP target downloads and integrity-checks the tarball, installs at user and project scope without install scripts, and refuses version ranges.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:33:00Z" }
---

# OMP npm Sources E2E

## Scope

Issue #1152 part 2: `plugin add npm:<package> --target omp` downloads the package's tarball
from the public npm registry, verifies its sha512 integrity, and has OMP install that copy
through the marketplace path, followed by the bun dependency step. Verify user and project
scope installs, that no install script runs, that `check` compares the recorded version
with npm without changing anything, that a range is refused for OMP, and that Pi and OMP
targets in one add record one package. Version updates are covered by the unit tests in
`internal/plugin/omp_npm_test.go`, because a published package cannot be made to release a
new version on demand.

The steps use two real packages listed on pi.dev, pinned to versions that exist:
`pi-sleep-agent@0.8.23` (`pi.extensions`, no runtime dependencies) and
`pi-deltabox@0.1.6` (`pi.extensions`, depends on `typebox`).

## Environment

Run in the devcontainer with a fresh `ssenv`, network access to `registry.npmjs.org`,
and native OMP 18.6.1 or later plus bun on PATH (for example
`bun add -g @oh-my-pi/pi-coding-agent`). Pi is not needed except in step 4, which only
previews. No Agent session starts and no extension code runs.

## Steps

### 1. Install a pinned npm package at user scope

```bash
set -eu
cd /workspace
go build -o "$HOME/omp-npm-skillshare" ./cmd/skillshare
ss="$HOME/omp-npm-skillshare"
cd "$HOME"
"$ss" plugin add npm:pi-sleep-agent@0.8.23 --target omp --dry-run --json -g > "$HOME/npm-plan.json"
jq -e '.blocked == false and .changes[0].action == "install" and .changes[0].binding.source == "npm:pi-sleep-agent@0.8.23" and .changes[0].binding.commit == "0.8.23"' "$HOME/npm-plan.json" > /dev/null
"$ss" plugin add npm:pi-sleep-agent@0.8.23 --target omp --no-tui -g > "$HOME/npm-add.log"
cache=$(omp plugin list --json | jq -r '.marketplace[] | select(.scope == "user") | .entries[] | select(.installPath | contains("pi-sleep-agent")) | .installPath')
jq -e '.name == "pi-sleep-agent" and .version == "0.8.23"' "$cache/package.json" > /dev/null
test -f "$cache/extension/index.ts"
test ! -e "$cache/node_modules"
grep -q 'source: npm:pi-sleep-agent@0.8.23' "$HOME/.config/skillshare/config.yaml"
printf '{"installed":true,"version":"0.8.23","bunSkipped":true}\n'
```

**Expected:**
- exit_code: 0
- jq: .installed and .version == "0.8.23" and .bunSkipped

### 2. Check and sync change nothing for a pinned package

```bash
set -eu
ss="$HOME/omp-npm-skillshare"
cd "$HOME"
"$ss" plugin check pi-sleep-agent --json -g > "$HOME/npm-check.json"
jq -e 'all(.changes[]; .action == "noop")' "$HOME/npm-check.json" > /dev/null
"$ss" sync plugins --dry-run --json -g | jq -e 'all(.changes[]; .action == "noop")' > /dev/null
printf '{"checked":true,"unchanged":true}\n'
```

**Expected:**
- exit_code: 0
- jq: .checked and .unchanged

### 3. Install a package with dependencies at project scope

```bash
set -eu
ss="$HOME/omp-npm-skillshare"
project="$HOME/npm-project"
mkdir -p "$project/.skillshare/skills" "$project/.omp"
cat > "$project/.skillshare/config.yaml" <<'EOF'
source: ./skills
targets:
  omp:
    path: .omp/skills
EOF
cd "$project"
"$ss" plugin add npm:pi-deltabox@0.1.6 --target omp --dry-run --json -p > "$HOME/npm-project-plan.json"
jq -e '.blocked == false and .changes[0].messageKey == "plugins.note.ompDependencies"' "$HOME/npm-project-plan.json" > /dev/null
"$ss" plugin add npm:pi-deltabox@0.1.6 --target omp --no-tui -p > "$HOME/npm-project-add.log"
cache=$(omp plugin list --json | jq -r '.marketplace[] | select(.scope == "project") | .entries[] | select(.installPath | contains("pi-deltabox")) | .installPath')
test -f "$cache/node_modules/typebox/package.json"
test "$(readlink "$project/.omp/plugins/node_modules/pi-deltabox")" = "$cache"
printf '{"projectInstalled":true,"dependencies":true}\n'
```

**Expected:**
- exit_code: 0
- jq: .projectInstalled and .dependencies

### 4. A range is refused for OMP; Pi and OMP share one package

```bash
set -eu
ss="$HOME/omp-npm-skillshare"
cd "$HOME"
status=0
"$ss" plugin add 'npm:pi-sleep-agent@^0.8.0' --target omp --dry-run --json -g > "$HOME/npm-range.json" || status=$?
test "$status" -ne 0
jq -e '.error | contains("exact version")' "$HOME/npm-range.json" > /dev/null
"$ss" plugin add npm:pi-deltabox@0.1.6 --target pi --target omp --dry-run --json -g > "$HOME/npm-both.json" || true
jq -e '[.changes[] | .name] | unique == ["pi-deltabox"]' "$HOME/npm-both.json" > /dev/null
jq -e 'any(.changes[]; .target == "omp" and .binding.source == "npm:pi-deltabox@0.1.6")' "$HOME/npm-both.json" > /dev/null
jq -e 'any(.changes[]; .target == "pi" and .id == "npm:pi-deltabox@0.1.6")' "$HOME/npm-both.json" > /dev/null
printf '{"rangeRefused":true,"onePackage":true}\n'
```

**Expected:**
- exit_code: 0
- jq: .rangeRefused and .onePackage

## Pass Criteria

- All steps marked PASS.
- No install script ran, and OMP's cache holds the version the preview named.
- `check` and `sync` left the pinned package unchanged.
