---
type: Runbook
title: "CLI E2E Runbook: Herdr Mod Placement"
description: Verifies that skillshare plugin add places a Herdr mod panel in the active layout without switching or copying a personal layout, clones Herdr's main layout once, and restores layouts on removal.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:32:57Z" }
---

# CLI E2E Runbook: Herdr Mod Placement

Verifies that `skillshare plugin add` adds a Herdr mod's panel to the layout in use without being asked, without copying or switching a person's own layout, that it installs the files only while Herdr is closed, and that Herdr's own layouts are cloned once and shared.

**Origin**: [herdrdev/herdr-app#1460](https://github.com/herdrdev/herdr-app/issues/1460): installing the panel should not switch layouts.

## Scope

- With Herdr closed, `add` plans no placement and says why; `--no-place` plans none and says nothing.
- A mod installed while Herdr is closed reports `herdrPanelMissing` until `add` places its panel.
- `add` with no placement flag names the layout in use and plans no clone for a personal layout.
- Applying edits that layout in place; the window stays on it.
- Removing the mod restores the layout exactly, apart from formatting.
- On Herdr's `main`, the first mod clones it once as `main-skillshare`, and a second mod placed after the window went back to `main` joins that clone instead of making another.
- Removing both mods deletes the unchanged clone and returns the window to `main`.

## Environment

Run inside the devcontainer with mdproof's per-runbook HOME isolation. Requires Python 3 and jq.
A stub `herdr-app` on `PATH` stands in for a running Herdr window: it reports the active layout, switches it, and clones a layout the way Herdr does. No network access is required.

## Steps

### 1. Place mods in a personal layout and in Herdr's own layout, then remove them

```bash
set -euo pipefail
export HERDR_APP_HOME="$HOME/herdr"
rm -rf "$HERDR_APP_HOME" "$HOME/place-src" "$HOME/place-bin"
mkdir -p "$HERDR_APP_HOME/layouts" "$HOME/place-bin"
layout='{"id":"root","type":"row","children":[{"id":"sidebar","type":"block","content":{"mod":"spaces"}},{"id":"work","type":"column","children":[{"id":"tabs","type":"block","content":{"mod":"tabs"}},{"id":"work-body","type":"row","children":[{"id":"main","type":"block","content":{"tab":"active"}}]},{"id":"status","type":"block","content":{"mod":"status-usage"}}]}]}'
printf '%s\n' "$layout" > "$HERDR_APP_HOME/layouts/mine.json"
printf '%s\n' "$layout" > "$HERDR_APP_HOME/layouts/main.json"
for mod in demo other; do
  mkdir -p "$HOME/place-src/mods/$mod"
  printf 'export default {}\n' > "$HOME/place-src/mods/$mod/main.js"
done
printf '{"place":"right","size":300}\n' > "$HOME/place-src/mods/demo/mod.json"
printf '{"place":"left","size":260}\n' > "$HOME/place-src/mods/other/mod.json"
printf 'mine\n' > "$HOME/place-active"
cat > "$HOME/place-bin/herdr-app" <<'SH'
#!/bin/sh
active="$HOME/place-active"
case "$1" in
status) printf '{"layout":"%s"}\n' "$(cat "$active")" ;;
do)
  name=$(printf '%s' "$3" | jq -r .name)
  case "$2" in
  layout.switch) printf '%s\n' "$name" > "$active" ;;
  layout.clone)
    as=$(printf '%s' "$3" | jq -r .as)
    jq -c --arg from "$name" '{cloned_from:{name:$from}} + .' "$HERDR_APP_HOME/layouts/$name.json" > "$HERDR_APP_HOME/layouts/$as.json"
    printf '%s\n' "$as" > "$active" ;;
  *) exit 2 ;;
  esac ;;
*) exit 2 ;;
esac
SH
chmod +x "$HOME/place-bin/herdr-app"
export PATH="$HOME/place-bin:$PATH"
ss() { /workspace/bin/skillshare "$@"; }
ids() { jq -c '[.. | objects | .id? // empty | select(startswith("skillshare-dock"))]' "$HERDR_APP_HOME/layouts/$1.json"; }

# With Herdr closed, add installs the files only and says why; --no-place never places.
printf '\n' > "$HOME/place-active"
ss plugin add "$HOME/place-src" --plugin demo --target herdr-app --dry-run --json -g | jq -e '.herdrPanel == null and (.herdrNote | test("not open"))' >/dev/null
printf 'mine\n' > "$HOME/place-active"
ss plugin add "$HOME/place-src" --plugin demo --target herdr-app --no-place --dry-run --json -g | jq -e '.herdrPanel == null and .herdrNote == null' >/dev/null

# A mod installed while Herdr is closed is marked until its panel is added.
missing() { ss plugin list --json -g | jq -r '.packages.demo.bindings["herdr-app"].herdrPanelMissing // false'; }
printf '\n' > "$HOME/place-active"
ss plugin add "$HOME/place-src" --plugin demo --target herdr-app --no-tui -g >/dev/null
test "$(missing)" = true
printf 'mine\n' > "$HOME/place-active"
ss plugin add "$HOME/place-src" --plugin demo --target herdr-app --no-tui -g >/dev/null
test "$(ids mine)" = '["skillshare-dock-demo"]'
test "$(missing)" = false
ss plugin remove demo --no-tui -g >/dev/null

# A personal layout is edited in place, without a flag.
ss plugin add "$HOME/place-src" --plugin demo --target herdr-app --dry-run --json -g > "$HOME/place-plan.json"
jq -e '.herdrPanel.name == "mine" and .herdrPanel.from == "mine" and (.herdrPanel.clone // false) == false' "$HOME/place-plan.json" >/dev/null
ss plugin add "$HOME/place-src" --plugin demo --target herdr-app --no-tui -g >/dev/null
test "$(ids mine)" = '["skillshare-dock-demo"]'
test "$(cat "$HOME/place-active")" = mine
test ! -e "$HERDR_APP_HOME/layouts/mine-skillshare.json"
ss plugin remove demo --no-tui -g >/dev/null
python3 -c 'import json,sys; a,b=(json.load(open(p)) for p in sys.argv[1:]); sys.exit(a!=b)' "$HERDR_APP_HOME/layouts/mine.json" "$HERDR_APP_HOME/layouts/main.json"

# Herdr's own layout is cloned once; the second mod joins the clone.
printf 'main\n' > "$HOME/place-active"
ss plugin add "$HOME/place-src" --plugin demo --target herdr-app --place --dry-run --json -g | jq -e '.herdrPanel.clone == true and .herdrPanel.name == "main-skillshare"' >/dev/null
ss plugin add "$HOME/place-src" --plugin demo --target herdr-app --place --no-tui -g >/dev/null
test "$(cat "$HOME/place-active")" = main-skillshare
printf 'main\n' > "$HOME/place-active"
ss plugin add "$HOME/place-src" --plugin other --target herdr-app --place --dry-run --json -g | jq -e '.herdrPanel.switch == true and .herdrPanel.name == "main-skillshare"' >/dev/null
ss plugin add "$HOME/place-src" --plugin other --target herdr-app --place --no-tui -g >/dev/null
test "$(cat "$HOME/place-active")" = main-skillshare
test "$(ids main-skillshare)" = '["skillshare-dock-other","skillshare-dock-demo"]'
test ! -e "$HERDR_APP_HOME/layouts/main-skillshare-2.json"
ss plugin remove demo --no-tui -g >/dev/null
test "$(ids main-skillshare)" = '["skillshare-dock-other"]'
ss plugin remove other --no-tui -g >/dev/null
test ! -e "$HERDR_APP_HOME/layouts/main-skillshare.json"
test "$(cat "$HOME/place-active")" = main
printf 'HERDR_PLACE_OK\n'
```

Expected:
- exit_code: 0
- HERDR_PLACE_OK

## Pass Criteria

- All steps pass.
- `add` places without a flag when Herdr is open, and installs the files only, with a note, when it is closed.
- A personal layout is never copied or switched away from, and removal leaves it as it was.
- Two mods placed from Herdr's `main` share one clone, which is deleted, with the window back on `main`, once both are removed.
