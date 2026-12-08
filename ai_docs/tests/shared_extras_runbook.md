# CLI E2E Runbook: shared extras across machines

Validates that extras declared in a shared settings file (`shared.path`) reach a second machine through `pull`, stay read-only there, and that a broken shared file is reported without its value and repaired by the next `pull`.

**Origin**: #823 slice 2 — a shared extra applies on another machine.

## Scope

- `pull` at `git_root: root` places a shared extra with no further command.
- `status --json` reports applied and skipped counts; `shared.skip.extras` hides an extra.
- Removing a shared extra stops with `shared_owned` and leaves `config.yaml` unchanged.
- A shared file holding a token-shaped value: `pull` fetches and exits non-zero, `status` and `sync extras` name the reason, and no output prints the value.
- A repaired file pushed from the other machine is applied by the next `pull`.
- `push` refuses a working-tree shared file holding a token-shaped value, stages nothing, and names the reason without the value.
- `push` refuses a token-shaped value committed and then removed by a later commit, lists the commit without the value, and leaves the remote unchanged.
- Not covered: detaching an extra already placed and then skipped, removed from the shared file, or overridden in `config.yaml`. Its old links, copies and blocks stay in the tool folders until removed by hand; detach lands in the next part of the series (#823 slice 2, part 3).

## Environment

Run inside the devcontainer with mdproof (per-runbook `HOME`). "Machine A" is a plain clone under `~/sx/a`; "machine B" is this HOME's config folder, a `git_root: root` repository. The token-shaped value is assembled at run time from synthetic pieces.

## Steps

### 1. Setup: machine A publishes a shared extra

```bash
CFG="$HOME/.config/skillshare"
test -f "$CFG/config.yaml"
rm -rf ~/sx ~/.claude/rules && mkdir -p ~/sx
git init -q --bare ~/sx/remote.git
git init -q -b main ~/sx/a
git -C ~/sx/a config user.email a@example.test && git -C ~/sx/a config user.name a
mkdir -p ~/sx/a/extras/rules
printf '# Shared rule\n' > ~/sx/a/extras/rules/coding.md
printf 'config.yaml\n' > ~/sx/a/.gitignore
printf 'version: 1\nextras:\n  - name: rules\n    targets:\n      - path: ~/.claude/rules\n        mode: copy\n' > ~/sx/a/config.shared.yaml
git -C ~/sx/a add -A && git -C ~/sx/a commit -qm "share rules"
git -C ~/sx/a remote add origin ~/sx/remote.git && git -C ~/sx/a push -qu origin main
git -C ~/sx/remote.git symbolic-ref HEAD refs/heads/main
git -C ~/sx/remote.git ls-tree -r --name-only HEAD
```

**Expected**:
- exit_code: 0
- config.shared.yaml
- extras/rules/coding.md

### 2. Machine B points at the shared file and pulls

```bash
CFG="$HOME/.config/skillshare"
cd "$CFG"
rm -rf .git
git init -q -b main && git config user.email b@example.test && git config user.name b
git remote add origin ~/sx/remote.git && git fetch -q origin
git checkout -q -f -B main --track origin/main
python3 - "$CFG/config.yaml" <<'PY'
import sys
p = sys.argv[1]
s = open(p).read()
if "\nshared:" not in s:
    s += "\ngit_root: root\nshared:\n  path: ./config.shared.yaml\n"
open(p, "w").write(s)
PY
printf '# Updated shared rule\n' > ~/sx/a/extras/rules/coding.md
git -C ~/sx/a commit -qam "update rules" && git -C ~/sx/a push -q origin main
ss pull
cat ~/.claude/rules/coding.md
ss status --json | jq -c '.shared_file | {applied, skipped, overridden}'
```

**Expected**:
- exit_code: 0
- # Updated shared rule
- {"applied":1,"skipped":0,"overridden":0}

### 3. A shared extra is read-only here

```bash
CFG="$HOME/.config/skillshare"
BEFORE=$(sha256sum "$CFG/config.yaml")
ss extras remove rules --force -g && echo UNEXPECTED_SUCCESS || echo REFUSED
[ "$(sha256sum "$CFG/config.yaml")" = "$BEFORE" ] && echo CONFIG_UNCHANGED
test -f ~/.claude/rules/coding.md && echo TARGET_KEPT
```

**Expected**:
- exit_code: 0
- shared_owned
- REFUSED
- CONFIG_UNCHANGED
- TARGET_KEPT

### 4. shared.skip hides the extra on this machine

```bash
CFG="$HOME/.config/skillshare"
python3 - "$CFG/config.yaml" <<'PY'
import sys
p = sys.argv[1]
s = open(p).read()
s = s.replace("  path: ./config.shared.yaml\n", "  path: ./config.shared.yaml\n  skip:\n    extras: [\"*\"]\n", 1) if "skip:" not in s else s
open(p, "w").write(s)
PY
ss status --json | jq -c '.shared_file | {applied, skipped}'
python3 - "$CFG/config.yaml" <<'PY'
import sys
p = sys.argv[1]
s = open(p).read().replace("  skip:\n    extras: [\"*\"]\n", "")
open(p, "w").write(s)
PY
ss status --json | jq -c '.shared_file | {applied, skipped}'
```

**Expected**:
- exit_code: 0
- {"applied":0,"skipped":1}
- {"applied":1,"skipped":0}

### 5. A token in the shared file: pull fetches, nothing applies, the value never prints

```bash
CFG="$HOME/.config/skillshare"
TOKEN="gh""p_$(printf 'x%.0s' $(seq 36))"
printf 'version: 1\n# deploy key %s\nextras: []\n' "$TOKEN" > ~/sx/a/config.shared.yaml
git -C ~/sx/a commit -qam "broken" && git -C ~/sx/a push -q origin main
BROKEN=$(git -C ~/sx/a rev-parse HEAD)
OUT=$(ss pull 2>&1) && echo UNEXPECTED_SUCCESS || echo PULL_FAILED
[ "$(git -C "$CFG" rev-parse HEAD)" = "$BROKEN" ] && echo FETCHED
OUT="$OUT$(ss status -g 2>&1)$(ss sync extras -g 2>&1; echo "sync_exit=$?")"
echo "$OUT" | grep -o 'privacy (rule hardcoded-secret-[0-9]*)' | head -1
echo "$OUT" | grep -o 'sync_exit=[0-9]*'
echo "$OUT" | grep -q "$TOKEN" && echo VALUE_LEAKED || echo VALUE_HIDDEN
ss status --json | jq -r '.shared_file.unavailable.reason'
```

**Expected**:
- exit_code: 0
- PULL_FAILED
- FETCHED
- regex: privacy \(rule hardcoded-secret-\d+\)
- sync_exit=1
- VALUE_HIDDEN
- privacy

### 6. The repair from machine A applies on the next pull

```bash
printf 'version: 1\nextras:\n  - name: rules\n    targets:\n      - path: ~/.claude/rules\n        mode: copy\n' > ~/sx/a/config.shared.yaml
printf '# Repaired rule\n' > ~/sx/a/extras/rules/repaired.md
git -C ~/sx/a add -A && git -C ~/sx/a commit -qm "repair" && git -C ~/sx/a push -q origin main
ss pull
cat ~/.claude/rules/repaired.md
ss status --json | jq -c '.shared_file | {applied, unavailable}'
```

**Expected**:
- exit_code: 0
- # Repaired rule
- {"applied":1,"unavailable":null}

### 7. Publication refuses unsafe working-tree bytes

```bash
CFG="$HOME/.config/skillshare"
TOKEN="gh""p_$(printf 'x%.0s' $(seq 36))"
HEAD_BEFORE=$(git -C "$CFG" rev-parse HEAD)
printf 'version: 1\n# %s\nextras: []\n' "$TOKEN" > "$CFG/config.shared.yaml"
OUT=$(ss push 2>&1) && echo UNEXPECTED_SUCCESS || echo PUSH_REFUSED
[ "$(git -C "$CFG" rev-parse HEAD)" = "$HEAD_BEFORE" ] && echo HEAD_UNCHANGED
[ -z "$(git -C "$CFG" diff --cached --name-only)" ] && echo INDEX_UNCHANGED
printf '%s' "$OUT" | grep -q "$TOKEN" && echo VALUE_LEAKED || echo VALUE_HIDDEN
printf '%s' "$OUT" | grep -q "shared settings at .* unavailable: privacy" && echo REASON_SHOWN
git -C "$CFG" checkout -- config.shared.yaml
```

**Expected**:
- exit_code: 0
- PUSH_REFUSED
- HEAD_UNCHANGED
- INDEX_UNCHANGED
- VALUE_HIDDEN
- REASON_SHOWN

### 8. Push refuses a secret a later commit removed

```bash
CFG="$HOME/.config/skillshare"
TOKEN="gh""p_$(printf 'x%.0s' $(seq 36))"
REMOTE_BEFORE=$(git -C ~/sx/remote.git rev-parse main)
printf 'version: 1\n# %s\nextras: []\n' "$TOKEN" > "$CFG/config.shared.yaml"
git -C "$CFG" commit -qm "add token" -- config.shared.yaml
git -C "$CFG" checkout -q HEAD~1 -- config.shared.yaml
git -C "$CFG" commit -qm "remove token" -- config.shared.yaml
OUT=$(ss push 2>&1) && echo UNEXPECTED_SUCCESS || echo PUSH_REFUSED
[ "$(git -C ~/sx/remote.git rev-parse main)" = "$REMOTE_BEFORE" ] && echo REMOTE_UNCHANGED
printf '%s' "$OUT" | grep -q "$TOKEN" && echo VALUE_LEAKED || echo VALUE_HIDDEN
printf '%s' "$OUT" | grep -Eo 'commit [0-9a-f]{7} [^ ]*config\.shared\.yaml: privacy' | head -1
printf '%s' "$OUT" | grep -q 'git rebase -i' && echo REWRITE_SHOWN
git -C "$CFG" reset -q origin/main
```

**Expected**:
- exit_code: 0
- PUSH_REFUSED
- REMOTE_UNCHANGED
- VALUE_HIDDEN
- regex: commit [0-9a-f]{7} \S*config\.shared\.yaml: privacy
- REWRITE_SHOWN

## Pass Criteria

- Steps 1–8 pass.
- No step's output contains the token-shaped value.
