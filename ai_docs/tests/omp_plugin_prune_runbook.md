---
type: Runbook
title: Oh My Pi plugin prune of unused identities
description: End-to-end steps that verify plugin prune with an OMP target removes unused marketplace and cache identities left by updates, keeps installed and natively project-installed ones, and writes nothing on a dry run.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:33:00Z" }
---

# OMP Plugin Prune E2E

## Scope

Issue #1168: every OMP update installs into a fresh marketplace and cache identity and
keeps the old one. `plugin prune --target omp` removes the identities this config
created that nothing uses. Verify that a dry run writes nothing, that the installed
identity and one a project installed natively (known only from OMP's
`project_registries.json` index) are kept, and that prune removes the rest: the
marketplace registration, its plugin cache folder and Skillshare's snapshot.

## Environment

Run in the devcontainer with a fresh `ssenv`, and native OMP 18.13.0 or later plus bun
on PATH (for example `bun add -g @oh-my-pi/pi-coding-agent`). OMP before 18.13.0 does
not write the project index, so step 2's native project install would not be seen.
No Agent session starts and no extension code runs.

## Steps

### 1. Updates leave identities behind; a dry run writes nothing

```bash
set -eu
cd /workspace
go build -o "$HOME/omp-prune-skillshare" ./cmd/skillshare
ss="$HOME/omp-prune-skillshare"
src="$HOME/prune-source"
mkdir -p "$src/.claude-plugin" "$src/skills/probe"
printf '{"name":"prune-probe","version":"1.0.0"}\n' > "$src/.claude-plugin/plugin.json"
printf -- '---\nname: probe\ndescription: Inert prune fixture\n---\nNo executable resources.\n' > "$src/skills/probe/SKILL.md"
cd "$HOME"
"$ss" plugin add "$src" --target omp --no-tui -g > /dev/null
for v in 2.0.0 3.0.0; do
  printf '{"name":"prune-probe","version":"%s"}\n' "$v" > "$src/.claude-plugin/plugin.json"
  "$ss" plugin update prune-probe --target omp --no-tui -g > /dev/null
done
test "$(ls "$HOME/.omp/plugins/cache/plugins" | wc -l)" -eq 3
state="${XDG_STATE_HOME:-$HOME/.local/state}/skillshare"
test -d "$state/plugins"
before=$(find "$HOME/.omp" "$state" -printf '%p %s %T@\n' | sort | md5sum)
"$ss" plugin prune --target omp --dry-run --json -g > "$HOME/prune-plan.json"
after=$(find "$HOME/.omp" "$state" -printf '%p %s %T@\n' | sort | md5sum)
test "$before" = "$after"
jq -c '{dryRun, removed: (.removed | length), kept: [.kept[].reason]}' "$HOME/prune-plan.json"
```

**Expected:**
- exit_code: 0
- jq: .dryRun == true and .removed == 2 and .kept == ["named by this configuration's plugin state"]

### 2. A natively installed project keeps its identity; prune removes the rest

```bash
set -eu
ss="$HOME/omp-prune-skillshare"
cache="$HOME/.omp/plugins/cache/plugins"
current=$(omp plugin list --json | jq -r '.marketplace[] | select(.scope=="user") | .id | split("@")[1]')
used=$(ls "$cache" | grep -v "^${current}___" | head -1 | sed 's/___.*//')
mkdir -p "$HOME/project-b" && cd "$HOME/project-b" && git init -q .
omp plugin install "prune-probe@$used" --scope project > /dev/null
cd "$HOME"
jq -e --arg p "$HOME/project-b/.omp/plugins/installed_plugins.json" '.registries | index($p)' "$HOME/.omp/plugins/project_registries.json" > /dev/null
"$ss" plugin prune --target omp --json -g > "$HOME/prune.json"
gone=$(jq -r '.removed[0].marketplace' "$HOME/prune.json")
omp plugin marketplace list | grep -q "$gone" && exit 1
ls "$cache" | grep -q "^${gone}___" && exit 1
state="${XDG_STATE_HOME:-$HOME/.local/state}/skillshare"
ls -d "$state"/plugins/*/"$gone" 2>/dev/null && exit 1
test -d "$cache/${used}___prune-probe___"* && test -d "$cache/${current}___prune-probe___3.0.0"
jq -c '{removed: (.removed | length), errors: [.removed[] | select(.error)] | length, kept: (.kept | length), projectKept: any(.kept[]; .marketplace == "'"$used"'" and (.reason | contains("project-b")))}' "$HOME/prune.json"
```

**Expected:**
- exit_code: 0
- jq: .removed == 1 and .errors == 0 and .kept == 2 and .projectKept == true

### 3. Project mode prunes the project's own identities

```bash
set -eu
ss="$HOME/omp-prune-skillshare"
src="$HOME/prune-project-source"
project="$HOME/prune-project"
mkdir -p "$src/.claude-plugin" "$src/skills/probe" "$project/.skillshare/skills" "$project/.omp"
printf '{"name":"prune-project-probe","version":"1.0.0"}\n' > "$src/.claude-plugin/plugin.json"
printf -- '---\nname: probe\ndescription: Inert prune fixture\n---\nNo executable resources.\n' > "$src/skills/probe/SKILL.md"
printf 'source: ./skills\ntargets:\n  omp:\n    path: .omp/skills\n' > "$project/.skillshare/config.yaml"
cd "$project"
"$ss" plugin add "$src" --target omp --no-tui -p > /dev/null
printf '{"name":"prune-project-probe","version":"2.0.0"}\n' > "$src/.claude-plugin/plugin.json"
"$ss" plugin update prune-project-probe --target omp --no-tui -p > /dev/null
current=$(omp plugin list --json | jq -r '.marketplace[] | select(.scope=="project" and (.id | startswith("prune-project-probe@"))) | .id | split("@")[1]')
"$ss" plugin prune --target omp --json -p > "$HOME/prune-project.json"
gone=$(jq -r '.removed[0].marketplace' "$HOME/prune-project.json")
test -n "$gone" && test "$gone" != "$current"
ls "$HOME/.omp/plugins/cache/plugins" | grep -q "^${gone}___" && exit 1
test -d "$HOME/.omp/plugins/cache/plugins/${current}___prune-project-probe___2.0.0"
jq -c --arg c "$current" '{removed: (.removed | length), currentKept: any(.kept[]; .marketplace == $c)}' "$HOME/prune-project.json"
```

**Expected:**
- exit_code: 0
- jq: .removed == 1 and .currentKept == true

## Pass Criteria

A dry run changes no file under OMP's folder or Skillshare's state. Prune keeps the
installed identity and one a project installed natively, and removes every other
identity this configuration created: its marketplace registration, plugin cache
folder and snapshot. In project mode it removes only the project configuration's
left-behind identity. No extension code runs.
