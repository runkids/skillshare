# CLI E2E Runbook: Extras declared inside a project

A `projects:` entry can list `extras`. They resolve against the project (source under `extras/projects/<name>`, targets against the folder), sync with the other extras, follow the project to this machine's registry, and `project remove` takes them out of the folder.

**Origin**: #1226 — a project's `AGENTS.md` had to be a separate top-level extra pointing at the project folder, so moving, removing or localizing the project left the extra behind.

## Scope

- An extra with no `source` or `targets` reads `extras/projects/<name>/` and writes into the project folder.
- A relative `source` resolves against the extras source; a relative target path against the folder.
- A project that declares only extras gets them; a missing project folder is not created.
- `sync extras --json` names them `<project>@<extra>`; stdout stays valid JSON.
- `project show` lists them, and `project localize` keeps them.
- `project remove` restores a single-file target and prunes a directory extra's links.
- A relative target that leaves the folder fails the load with the path in the error.
- `project sync` syncs a project's extras, also when the project declares nothing else.
- A top-level extra whose source holds a project extra's source (one named `projects`) is refused, also for a project whose folder is missing.
- `skillshare extras` edits a project's extras by `<project>@<extra>`: init, add and remove a target, and remove with `--prune`; a path leaving the folder and `-p` are refused.

## Environment

Run inside the devcontainer with a fresh ssenv HOME and XDG directories, and `SKILLSHARE_CONFIG=$XDG_CONFIG_HOME/skillshare/config.yaml`. `ss` is the current worktree binary. Needs `jq`; no network. Run each step from `$HOME`.

## Steps

### 1. Set up two projects, one of them extras-only, and a missing one

```bash
set -eu
mkdir -p "$HOME/source" "$HOME/extras/projects/app" "$HOME/extras/projects/notes" "$HOME/extras/team-rules" "$HOME/work/app" "$HOME/work/notes" "$(dirname "$SKILLSHARE_CONFIG")"
printf '# App\n' > "$HOME/extras/projects/app/AGENTS.md"
printf '# Notes\n' > "$HOME/extras/projects/notes/AGENTS.md"
printf '# Style\n' > "$HOME/extras/team-rules/style.md"
printf '# Mine\n' > "$HOME/work/app/AGENTS.md"
cat > "$SKILLSHARE_CONFIG" <<EOF
source: $HOME/source
extras_source: $HOME/extras
targets: {}
projects:
  $HOME/work/app:
    targets: [claude]
    skills: {}
    extras:
      - name: instructions
        file: AGENTS.md
      - name: rules
        source: team-rules
        targets:
          - path: .claude/rules
  $HOME/work/notes:
    extras:
      - name: instructions
        file: AGENTS.md
  $HOME/work/gone:
    extras:
      - name: instructions
        file: AGENTS.md
EOF
```

**Expected:**
- exit_code: 0

### 2. Sync delivers them under their project names

```bash
set -eu
cd "$HOME"
ss sync extras --json | jq -r '.extras[].name' | sort
readlink "$HOME/work/app/AGENTS.md"
readlink "$HOME/work/app/.claude/rules/style.md"
readlink "$HOME/work/notes/AGENTS.md"
test ! -e "$HOME/work/gone" && echo "gone not created"
```

**Expected:**
- exit_code: 0
- app@instructions
- app@rules
- notes@instructions
- extras/projects/app/AGENTS.md
- extras/team-rules/style.md
- extras/projects/notes/AGENTS.md
- gone not created

### 3. project show lists them

```bash
set -eu
cd "$HOME"
ss project show app | grep '^ *Extra '
ss project show app --json | jq -r '.project.extras[] | "\(.name) \(.file // "-") \(.targets[0] | sub(env.HOME; "~"))"'
```

**Expected:**
- exit_code: 0
- Extra        instructions (AGENTS.md)
- Extra        rules →
- instructions AGENTS.md ~/work/app
- rules - ~/work/app/.claude/rules

### 4. project localize keeps them

```bash
set -eu
cd "$HOME"
ss project localize app >/dev/null
ss project show app --json | jq -r '"\(.project.origin) \(.project.extras | length)"'
```

**Expected:**
- exit_code: 0
- local 2

### 5. project remove takes them out of the folder

```bash
set -eu
cd "$HOME"
ss project remove app --shared --yes >/dev/null
cat "$HOME/work/app/AGENTS.md"
test ! -e "$HOME/work/app/.claude/rules/style.md" && echo "rules pruned"
```

**Expected:**
- exit_code: 0
- # Mine
- rules pruned

### 6. A target outside the folder is refused

```bash
cd "$HOME"
cat > "$HOME/bad-config.yaml" <<EOF
source: $HOME/source
extras_source: $HOME/extras
targets: {}
projects:
  $HOME/work/notes:
    extras:
      - name: instructions
        file: AGENTS.md
        targets:
          - path: ../elsewhere
EOF
SKILLSHARE_CONFIG="$HOME/bad-config.yaml" ss sync extras 2>&1; echo "exit=$?"
```

**Expected:**
- ../elsewhere
- must stay inside the project folder
- exit=1

### 7. project sync syncs an extras-only project

```bash
set -eu
cd "$HOME"
rm "$HOME/work/notes/AGENTS.md"
ss project sync notes --json | jq -r '.sync.extras[].name'
readlink "$HOME/work/notes/AGENTS.md"
```

**Expected:**
- exit_code: 0
- notes@instructions
- extras/projects/notes/AGENTS.md

### 8. A top-level extra named projects is refused

```bash
cd "$HOME"
ss extras init projects --target "$HOME/elsewhere" 2>&1; echo "exit=$?"
test ! -e "$HOME/elsewhere" && echo "elsewhere not created"
```

**Expected:**
- the source of gone@instructions
- exit=1
- elsewhere not created

### 9. extras edits a project's extras by name

```bash
cd "$HOME"
ss extras init notes@rules --target .cursor/rules >/dev/null
grep -A3 "name: rules" "$SKILLSHARE_CONFIG" | grep -E "source: projects/notes/rules|path: .cursor/rules"
printf '# Lint\n' > "$HOME/extras/projects/notes/rules/lint.md"
ss extras notes@rules --add-target docs/rules >/dev/null
ss sync extras >/dev/null
readlink "$HOME/work/notes/docs/rules/lint.md"
ss extras notes@rules --remove-target docs/rules --prune >/dev/null
test ! -e "$HOME/work/notes/docs/rules/lint.md" && echo "docs/rules cleared"
ss extras notes@rules --add-target ../outside 2>&1; echo "exit=$?"
mkdir -p "$HOME/proj/.skillshare" && (cd "$HOME/proj" && ss extras remove notes@rules -p 2>&1; echo "exit=$?")
ss extras remove notes@rules --prune --force >/dev/null
test ! -e "$HOME/work/notes/.cursor/rules/lint.md" && echo ".cursor/rules cleared"
test -f "$HOME/extras/projects/notes/rules/lint.md" && echo "source kept"
```

**Expected:**
- source: projects/notes/rules
- path: .cursor/rules
- extras/projects/notes/rules/lint.md
- docs/rules cleared
- leaves the project folder
- exit=1
- managed from the global config
- .cursor/rules cleared
- source kept

## Pass Criteria

- All steps marked PASS
- No file under `$HOME/work/gone` or `$HOME/elsewhere` exists
