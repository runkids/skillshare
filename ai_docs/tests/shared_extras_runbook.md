# CLI E2E Runbook: shared extras across machines

Validates that extras declared in a shared settings file (`shared.path`) reach a second machine through `pull`, stay read-only there, are detached there when they stop applying, and that a broken shared file is reported without its value and repaired by the next `pull`.

**Origin**: #823 slice 2 — a shared extra applies on another machine, and one that stops applying is detached. Slice 3 — `skillshare shared` creates or adopts the file and publishes, localizes and skips extras.

## Scope

- `pull` at `git_root: root` places a shared extra with no further command.
- `status --json` reports applied and skipped counts; `shared.skip.extras` hides an extra.
- Removing a shared extra stops with `shared_owned` and leaves `config.yaml` unchanged.
- A shared file holding a token-shaped value: `pull` fetches and exits non-zero, `status` and `sync extras` name the reason, and no output prints the value.
- A repaired file pushed from the other machine is applied by the next `pull`.
- `push` refuses a token-shaped value in the working-tree shared file without committing, and again once it is committed and removed by a later commit, listing the commit; the remote is unchanged and no output prints the value.
- `shared init --move extras` at `git_root: extras`: `--dry-run` writes nothing and logs nothing; the real run moves every extra into `config.shared.yaml` in the Git root and sets `shared.path`, without a travel warning; a second `init` refuses.
- `shared add` with the two files in different folders copies a relative `source` beside the shared file, one `Copy:` line per file: a linked file as its content, `.metadata.json` skipped, an empty folder created; it keeps the originals, copies a contained relative path-valued `extension`, writes a `../` source as a `~/` path with no copy, and warns that the `../` source does not travel; `sync extras` works before and after; `shared localize` copies the source back beside `config.yaml`, writes it as `~/...` and the extension as a `~/...` path under home.
- `shared add` refuses a destination file that differs, naming both files, before any write; once the file is identical it is reused.
- `shared skip` / `unskip` change only `config.yaml`, match case-insensitively, accept a name the shared file lacks with a warning if it matches no current local or shared extra, and refuse a duplicate, an invalid glob or an unlisted pattern; a skipped extra that is localized is `overrides-shared`, and `shared add` refuses a skipped name.
- Each `shared` change writes one operation log entry, failures included; a dry run writes none.
- `init --move` and `add` warn `files do not travel` for an extra in the extras folder outside the Git root and for an uncopied `source` outside it; `init` also warns when its shared file is outside the Git root.
- A second machine adopts a pulled shared file byte for byte; `init --move` rerun after a stop before `config.yaml` was written finishes; a different declaration of the same name is refused with nothing written; `--move extras,hooks` and `-p` are refused.
- `shared add` of a synced single-file extra whose file is copied takes back its prepended block before writing `config.yaml`, keeps the target's own content, and places the block once from the new source before returning. `add` and `init --move` also sync published directory and uncopied single-file extras using normal shared placement tracking.
- Detach: skipping an extra already placed (`sync extras --json` reports `detached.removed`), moving its target in the shared file, and removing it from the shared file take out the old placement at the next `sync extras` or `pull`, even when the same pull deletes the extra's source; an edited copy stays and is listed as `Kept`.

## Environment

Run inside the devcontainer with mdproof (per-runbook `HOME`). "Machine A" is a plain clone under `~/sx/a`; "machine B" is this HOME's config folder, a `git_root: root` repository. The token-shaped value is assembled at run time from synthetic pieces. Steps 10–17 use their own configs through `SKILLSHARE_CONFIG` under `~/sx`, so they do not depend on steps 1–9 (step 13 uses step 10's config, step 16 step 10's shared file). `git_root: root` always means the default config folder, so these steps use `git_root: extras` or `skills`, or pass `--path`.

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
ss sync extras -g --json | jq -c '.detached.removed | length > 0'
test ! -e ~/.claude/rules/coding.md && echo DETACHED
python3 - "$CFG/config.yaml" <<'PY'
import sys
p = sys.argv[1]
s = open(p).read().replace("  skip:\n    extras: [\"*\"]\n", "")
open(p, "w").write(s)
PY
ss status --json | jq -c '.shared_file | {applied, skipped}'
ss sync extras -g --json >/dev/null
```

**Expected**:
- exit_code: 0
- {"applied":0,"skipped":1}
- true
- DETACHED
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

### 7. Push refuses a secret in the working tree and in outgoing history

```bash
CFG="$HOME/.config/skillshare"
TOKEN="gh""p_$(printf 'x%.0s' $(seq 36))"
HEAD_BEFORE=$(git -C "$CFG" rev-parse HEAD)
REMOTE_BEFORE=$(git -C ~/sx/remote.git rev-parse main)
printf 'version: 1\n# %s\nextras: []\n' "$TOKEN" > "$CFG/config.shared.yaml"
OUT=$(ss push 2>&1) && echo UNEXPECTED_SUCCESS || echo WORKTREE_REFUSED
[ "$(git -C "$CFG" rev-parse HEAD)" = "$HEAD_BEFORE" ] && [ -z "$(git -C "$CFG" diff --cached --name-only)" ] && echo NOTHING_STAGED
git -C "$CFG" commit -qm "add token" -- config.shared.yaml
git -C "$CFG" checkout -q HEAD~1 -- config.shared.yaml
git -C "$CFG" commit -qm "remove token" -- config.shared.yaml
OUT="$OUT$(ss push 2>&1)" && echo UNEXPECTED_SUCCESS || echo HISTORY_REFUSED
[ "$(git -C ~/sx/remote.git rev-parse main)" = "$REMOTE_BEFORE" ] && echo REMOTE_UNCHANGED
printf '%s' "$OUT" | grep -q "$TOKEN" && echo VALUE_LEAKED || echo VALUE_HIDDEN
printf '%s' "$OUT" | grep -Eo 'commit [0-9a-f]{7} [^ ]*config\.shared\.yaml: privacy' | head -1
git -C "$CFG" reset -q origin/main
```

**Expected**:
- exit_code: 0
- WORKTREE_REFUSED
- NOTHING_STAGED
- HISTORY_REFUSED
- REMOTE_UNCHANGED
- VALUE_HIDDEN
- regex: commit [0-9a-f]{7} \S*config\.shared\.yaml: privacy

### 8. A moved target detaches the old placement

```bash
printf 'version: 1\nextras:\n  - name: rules\n    targets:\n      - path: ~/.claude/moved-rules\n        mode: copy\n' > ~/sx/a/config.shared.yaml
git -C ~/sx/a add config.shared.yaml && git -C ~/sx/a commit -qm "move target" && git -C ~/sx/a push -q origin main
ss pull
test ! -e ~/.claude/rules/repaired.md && echo OLD_DETACHED
test -f ~/.claude/moved-rules/repaired.md && echo NEW_APPLIED
```

**Expected**:
- exit_code: 0
- OLD_DETACHED
- NEW_APPLIED

### 9. Removal keeps an edited copy when the source also disappears

```bash
printf '# Local edit\n' > ~/.claude/moved-rules/repaired.md
printf 'version: 1\nextras: []\n' > ~/sx/a/config.shared.yaml
git -C ~/sx/a rm -q extras/rules/coding.md extras/rules/repaired.md
git -C ~/sx/a add config.shared.yaml && git -C ~/sx/a commit -qm "remove extra" && git -C ~/sx/a push -q origin main
OUT=$(ss pull 2>&1) && echo PULL_OK
test ! -e ~/.claude/moved-rules/coding.md && echo COPY_DETACHED
grep -q '# Local edit' ~/.claude/moved-rules/repaired.md && echo EDIT_KEPT
echo "$OUT" | grep -q 'Kept.*moved-rules/repaired.md' && echo KEPT_LISTED
```

**Expected**:
- exit_code: 0
- PULL_OK
- COPY_DETACHED
- EDIT_KEPT
- KEPT_LISTED

### 10. shared init moves every extra; the dry run writes nothing

```bash
export SKILLSHARE_CONFIG=~/sx/c/config.yaml
rm -rf ~/sx/c && mkdir -p ~/sx/c/skills ~/sx/c/extras/rules
printf '# C rule\n' > ~/sx/c/extras/rules/c.md
printf 'source: %s\nextras_source: %s\ngit_root: extras\ntargets: {}\nextras:\n  - name: rules\n    targets:\n      - path: ~/.claude/c-rules\n' ~/sx/c/skills ~/sx/c/extras > ~/sx/c/config.yaml
BEFORE=$(sha256sum ~/sx/c/config.yaml)
LOGS=$(ss log --json --tail 100000 --cmd shared-init | wc -l)
OUT=$(ss shared init --move extras --dry-run 2>&1); echo "$OUT"
echo "$OUT" | grep -q 'files do not travel' || echo NO_TRAVEL_WARNING
[ "$(sha256sum ~/sx/c/config.yaml)" = "$BEFORE" ] && test ! -e ~/sx/c/extras/config.shared.yaml && echo PREVIEW_WROTE_NOTHING
[ "$(ss log --json --tail 100000 --cmd shared-init | wc -l)" = "$LOGS" ] && echo PREVIEW_NOT_LOGGED
ss shared init --move extras
grep -Eq "^  path: ['\"]?~/sx/c/extras/config.shared.yaml" ~/sx/c/config.yaml && echo POINTER_SET
grep -q '^extras:' ~/sx/c/config.yaml || echo LOCAL_EXTRAS_GONE
grep -q 'name: rules' ~/sx/c/extras/config.shared.yaml && echo SHARED_HAS_RULES
ss shared status --json | jq -c '.entries'
ss shared init && echo UNEXPECTED_SUCCESS || echo INIT_REFUSED
unset SKILLSHARE_CONFIG
```

**Expected**:
- exit_code: 0
- regex: Shared file: \S+/sx/c/extras/config.shared.yaml
- Dry run — nothing was written
- NO_TRAVEL_WARNING
- PREVIEW_WROTE_NOTHING
- PREVIEW_NOT_LOGGED
- POINTER_SET
- LOCAL_EXTRAS_GONE
- SHARED_HAS_RULES
- [{"name":"rules","origin":"shared"}]
- shared.path is already set
- INIT_REFUSED

### 11. add copies what sync reads across folders; localize copies it back

```bash
export SKILLSHARE_CONFIG=~/sx/d/config.yaml
rm -rf ~/sx/d ~/sx/d-repo ~/sx/d-up ~/sx/d-outside ~/.claude/d-rules ~/.claude/d-up ~/.claude/d-empty
mkdir -p ~/sx/d/skills ~/sx/d/rules ~/sx/d/ext ~/sx/d/empty ~/sx/d-repo ~/sx/d-up ~/sx/d-outside
printf '# D rule\n' > ~/sx/d/rules/d.md
printf '# Linked rule\n' > ~/sx/d-outside/l.md
ln -s ~/sx/d-outside/l.md ~/sx/d/rules/linked.md
printf '{}\n' > ~/sx/d/rules/.metadata.json
printf 'run: [cat]\n' > ~/sx/d/ext/extension.yaml
printf '# Up rule\n' > ~/sx/d-up/u.md
cd ~/sx/d
printf 'source: %s\ngit_root: skills\ntargets: {}\nextras:\n  - name: rules\n    source: ./rules\n    targets:\n      - path: ~/.claude/d-rules\n        extension: ./ext\n  - name: up\n    source: ../d-up\n    targets:\n      - path: ~/.claude/d-up\n  - name: empty\n    source: ./empty\n    targets:\n      - path: ~/.claude/d-empty\n' ~/sx/d/skills > ~/sx/d/config.yaml
ss sync extras -g >/dev/null && grep -q 'D rule' ~/.claude/d-rules/d.md && echo SYNC_BEFORE
ss shared init --path ~/sx/d-repo/config.shared.yaml >/dev/null
ss shared add extras rules --dry-run
test ! -e ~/sx/d-repo/rules && echo PREVIEW_COPIED_NOTHING
ss shared add extras rules >/dev/null
cmp ~/sx/d/rules/d.md ~/sx/d-repo/rules/d.md && echo COPIED
test -f ~/sx/d-repo/rules/linked.md && test ! -L ~/sx/d-repo/rules/linked.md && grep -q 'Linked rule' ~/sx/d-repo/rules/linked.md && echo LINK_COPIED_AS_FILE
test ! -e ~/sx/d-repo/rules/.metadata.json && echo METADATA_SKIPPED
cmp ~/sx/d/ext/extension.yaml ~/sx/d-repo/ext/extension.yaml && echo EXTENSION_COPIED
test -f ~/sx/d/rules/d.md && echo ORIGINAL_KEPT
ss shared add extras up 2>&1
test ! -e ~/sx/d-repo/d-up && echo UP_NOT_COPIED
ss shared add extras empty >/dev/null
test -d ~/sx/d-repo/empty && echo EMPTY_CREATED
grep -c -E "^    source: rules$|^        extension: ['\"]?\./ext['\"]?$|^    source: ['\"]?~/sx/d-up['\"]?$" ~/sx/d-repo/config.shared.yaml
cd ~
ss sync extras -g >/dev/null && grep -q 'D rule' ~/.claude/d-rules/d.md && grep -q 'Up rule' ~/.claude/d-up/u.md && echo SYNC_SHARED
rm -rf ~/sx/d/rules
ss shared localize extras rules
grep -Eq "^    source: ['\"]?~/sx/d/rules['\"]?$" ~/sx/d/config.yaml && grep -Eq "extension: ['\"]?~/sx/d/ext['\"]?$" ~/sx/d/config.yaml && echo LOCALIZED_PATHS
cmp ~/sx/d-repo/rules/d.md ~/sx/d/rules/d.md && echo COPIED_BACK
ss shared status --json | jq -c '.entries'
ss sync extras -g >/dev/null && grep -q 'D rule' ~/.claude/d-rules/d.md && echo SYNC_LOCAL
unset SKILLSHARE_CONFIG
```

**Expected**:
- exit_code: 0
- SYNC_BEFORE
- regex: Copy: \S+/sx/d/rules/d.md -> \S+/sx/d-repo/rules/d.md
- regex: Copy: \S+/sx/d/rules/linked.md -> \S+/sx/d-repo/rules/linked.md
- regex: Copy: \S+/sx/d/ext/extension.yaml -> \S+/sx/d-repo/ext/extension.yaml
- PREVIEW_COPIED_NOTHING
- COPIED
- LINK_COPIED_AS_FILE
- METADATA_SKIPPED
- EXTENSION_COPIED
- ORIGINAL_KEPT
- regex: files do not travel: \S+/sx/d-up
- UP_NOT_COPIED
- EMPTY_CREATED
- regex: ^3$
- SYNC_SHARED
- regex: Copy: \S+/sx/d-repo/rules/d.md -> \S+/sx/d/rules/d.md
- LOCALIZED_PATHS
- COPIED_BACK
- [{"name":"empty","origin":"shared"},{"name":"rules","origin":"overrides-shared"},{"name":"up","origin":"shared"}]
- SYNC_LOCAL

### 12. A different destination file refuses before any write; an identical one is reused

```bash
export SKILLSHARE_CONFIG=~/sx/h/config.yaml
rm -rf ~/sx/h ~/sx/h-repo && mkdir -p ~/sx/h/skills ~/sx/h/other ~/sx/h-repo/other
printf 'mine\n' > ~/sx/h/other/a.md
printf 'theirs\n' > ~/sx/h-repo/other/a.md
printf 'source: %s\ngit_root: skills\ntargets: {}\nextras:\n  - name: other\n    source: ./other\n    targets:\n      - path: ~/.claude/other\n' ~/sx/h/skills > ~/sx/h/config.yaml
cd ~/sx/h
ss shared init --path ~/sx/h-repo/config.shared.yaml >/dev/null
LB=$(sha256sum ~/sx/h/config.yaml)
SB=$(sha256sum ~/sx/h-repo/config.shared.yaml)
ss shared add extras other && echo UNEXPECTED_SUCCESS || echo ADD_REFUSED
[ "$(sha256sum ~/sx/h/config.yaml)" = "$LB" ] && [ "$(sha256sum ~/sx/h-repo/config.shared.yaml)" = "$SB" ] && echo FILES_UNCHANGED
grep -q theirs ~/sx/h-repo/other/a.md && echo DESTINATION_KEPT
printf 'mine\n' > ~/sx/h-repo/other/a.md
OUT=$(ss shared add extras other 2>&1); echo "$OUT"
echo "$OUT" | grep -q 'Copy:' || echo IDENTICAL_REUSED
grep -q 'name: other' ~/sx/h-repo/config.shared.yaml && echo PUBLISHED
cd ~
unset SKILLSHARE_CONFIG
```

**Expected**:
- exit_code: 0
- regex: destination collision: \S+/sx/h/other/a.md and \S+/sx/h-repo/other/a.md differ
- ADD_REFUSED
- FILES_UNCHANGED
- DESTINATION_KEPT
- IDENTICAL_REUSED
- PUBLISHED

### 13. skip and unskip change only config.yaml

```bash
export SKILLSHARE_CONFIG=~/sx/c/config.yaml
SB=$(sha256sum ~/sx/c/extras/config.shared.yaml)
ss shared skip extras RULES >/dev/null
ss shared status --json | jq -c '{skip, entries}'
ss shared skip extras rules && echo UNEXPECTED_SUCCESS || echo DUPLICATE_REFUSED
ss shared skip extras 'not-yet-*' >/dev/null && echo UNKNOWN_ACCEPTED
ss shared skip extras '[' && echo UNEXPECTED_SUCCESS || echo BAD_PATTERN_REFUSED
ss shared unskip extras 'not-yet-*' >/dev/null
ss shared localize extras rules >/dev/null
ss shared status --json | jq -c '.entries'
ss shared add extras rules && echo UNEXPECTED_SUCCESS || echo SKIPPED_ADD_REFUSED
ss shared unskip extras rules >/dev/null
ss shared status --json | jq -c '{skip, entries}'
ss shared unskip extras rules && echo UNEXPECTED_SUCCESS || echo UNLISTED_REFUSED
[ "$(sha256sum ~/sx/c/extras/config.shared.yaml)" = "$SB" ] && echo SHARED_FILE_UNCHANGED
unset SKILLSHARE_CONFIG
```

**Expected**:
- exit_code: 0
- {"skip":["RULES"],"entries":[{"name":"rules","origin":"skipped"}]}
- skip pattern "rules" is already listed
- DUPLICATE_REFUSED
- UNKNOWN_ACCEPTED
- invalid skip pattern "["
- BAD_PATTERN_REFUSED
- [{"name":"rules","origin":"overrides-shared"}]
- shared extra "rules" is skipped; unskip it first
- SKIPPED_ADD_REFUSED
- {"skip":[],"entries":[{"name":"rules","origin":"overrides-shared"}]}
- skip pattern "rules" is not listed
- UNLISTED_REFUSED
- SHARED_FILE_UNCHANGED

### 14. Each shared change writes the operation log

```bash
export SKILLSHARE_CONFIG=~/sx/k/config.yaml
rm -rf ~/sx/k ~/sx/k-repo && mkdir -p ~/sx/k/skills ~/sx/k/r ~/sx/k-repo
printf 'x\n' > ~/sx/k/r/x.md
printf 'source: %s\ngit_root: skills\ntargets: {}\nextras:\n  - name: rules\n    source: ./r\n    targets:\n      - path: ~/.claude/k-rules\n' ~/sx/k/skills > ~/sx/k/config.yaml
cd ~/sx/k
n() { ss log --json --tail 100000 --cmd "$1" --status "$2" | wc -l; }
snap() { for c in shared-init shared-add shared-localize shared-skip shared-unskip; do echo "$c $(n $c ok) $(n $c error)"; done; }
A=$(snap)
ss shared init --path ~/sx/k-repo/config.shared.yaml --dry-run >/dev/null
ss shared init --path ~/sx/k-repo/config.shared.yaml >/dev/null
ss shared init >/dev/null 2>&1
ss shared add extras rules >/dev/null
ss shared add extras nosuch >/dev/null 2>&1
ss shared localize extras rules >/dev/null
ss shared skip extras rules --dry-run >/dev/null
ss shared skip extras rules >/dev/null
ss shared unskip extras rules >/dev/null
ss shared unskip extras rules >/dev/null 2>&1
B=$(snap)
paste -d' ' <(echo "$A") <(echo "$B") | awk '{print $1, "ok+" $5-$2, "error+" $6-$3}'
ss log --json --tail 1 --cmd shared-add --status ok | jq -r '"copies=" + (.args.copies | length | tostring)'
ss log --json --tail 1 --cmd shared-init --status ok | jq -r '"init-args=" + (.args | keys | join(","))'
cd ~
unset SKILLSHARE_CONFIG
```

**Expected**:
- exit_code: 0
- shared-init ok+1 error+1
- shared-add ok+1 error+1
- shared-localize ok+1 error+0
- shared-skip ok+1 error+0
- shared-unskip ok+1 error+1
- copies=1
- init-args=copies,kind,move,name,path

### 15. Files outside the Git root warn that they do not travel

```bash
export SKILLSHARE_CONFIG=~/sx/e/config.yaml
rm -rf ~/sx/e ~/sx/e-notes && mkdir -p ~/sx/e/skills ~/sx/e/extras/rules ~/sx/e-notes
printf 'source: %s\nextras_source: %s\ngit_root: skills\ntargets: {}\nextras:\n  - name: rules\n    targets:\n      - path: ~/.claude/e-rules\n  - name: notes\n    source: ~/sx/e-notes\n    targets:\n      - path: ~/.claude/e-notes\n' ~/sx/e/skills ~/sx/e/extras > ~/sx/e/config.yaml
ss shared init --move extras --dry-run
OUT=$(ss shared init 2>&1); echo "$OUT" | grep -q 'files do not travel' || echo INIT_QUIET
ss shared add extras notes --dry-run 2>&1 | grep -q 'files do not travel: .*/sx/e-notes' && echo ADD_WARNED
unset SKILLSHARE_CONFIG
```

**Expected**:
- exit_code: 0
- regex: files do not travel: \S+/sx/e/extras/rules
- regex: files do not travel: \S+/sx/e-notes
- regex: Shared file: \S+/sx/e/skills/config.shared.yaml
- INIT_QUIET
- ADD_WARNED

### 16. A second machine adopts the file; reruns, conflicts and refusals

```bash
rm -rf ~/sx/f ~/sx/g ~/sx/m && mkdir -p ~/sx/f/skills ~/sx/f/extras ~/sx/g/skills ~/sx/g/extras/notes ~/sx/m/skills
{ printf '# Team extras\n'; cat ~/sx/c/extras/config.shared.yaml; } > ~/sx/f/extras/config.shared.yaml
printf 'source: %s\nextras_source: %s\ngit_root: extras\ntargets: {}\n' ~/sx/f/skills ~/sx/f/extras > ~/sx/f/config.yaml
FB=$(sha256sum ~/sx/f/extras/config.shared.yaml)
SKILLSHARE_CONFIG=~/sx/f/config.yaml ss shared init >/dev/null && echo ADOPTED
[ "$(sha256sum ~/sx/f/extras/config.shared.yaml)" = "$FB" ] && echo FILE_UNTOUCHED
SKILLSHARE_CONFIG=~/sx/f/config.yaml ss shared status --json | jq -c '{origin: .entries[0].origin}'

export SKILLSHARE_CONFIG=~/sx/g/config.yaml
printf '# G note\n' > ~/sx/g/extras/notes/n.md
printf 'source: %s\nextras_source: %s\ngit_root: extras\ntargets: {}\nextras:\n  - name: notes\n    targets:\n      - path: ~/.claude/g-notes\n' ~/sx/g/skills ~/sx/g/extras > ~/sx/g/config.yaml
cp ~/sx/g/config.yaml ~/sx/g/before.yaml
ss shared init --move extras >/dev/null
cp ~/sx/g/before.yaml ~/sx/g/config.yaml   # as if init stopped before writing config.yaml
ss shared status --json | jq -c '.entries'
ss shared init --move extras >/dev/null && echo RETRY_FINISHED
grep -q '^extras:' ~/sx/g/config.yaml || echo LOCAL_EXTRAS_GONE
ss shared status --json | jq -c '.entries'

export SKILLSHARE_CONFIG=~/sx/m/config.yaml
printf 'source: %s\ngit_root: skills\ntargets: {}\nextras:\n  - name: notes\n    targets:\n      - path: ~/.claude/m-notes\n' ~/sx/m/skills > ~/sx/m/config.yaml
GB=$(sha256sum ~/sx/g/extras/config.shared.yaml)
MB=$(sha256sum ~/sx/m/config.yaml)
ss shared init --path ~/sx/g/extras/config.shared.yaml --move extras && echo UNEXPECTED_SUCCESS || echo DIFFERENT_REFUSED
[ "$(sha256sum ~/sx/g/extras/config.shared.yaml)" = "$GB" ] && [ "$(sha256sum ~/sx/m/config.yaml)" = "$MB" ] && echo NOTHING_WRITTEN
ss shared init --move extras,hooks && echo UNEXPECTED_SUCCESS || echo LIST_REFUSED
ss shared status -p && echo UNEXPECTED_SUCCESS || echo PROJECT_REFUSED
unset SKILLSHARE_CONFIG
```

**Expected**:
- exit_code: 0
- ADOPTED
- FILE_UNTOUCHED
- {"origin":"shared"}
- [{"name":"notes","origin":"local"}]
- RETRY_FINISHED
- LOCAL_EXTRAS_GONE
- [{"name":"notes","origin":"shared"}]
- shared extra "notes" already exists; remove the local override or skip the shared extra
- DIFFERENT_REFUSED
- NOTHING_WRITTEN
- kind "hooks" is added by a later version
- LIST_REFUSED
- shared is global mode only
- PROJECT_REFUSED

### 17. add replaces a copied single-file extra's old placement

```bash
export SKILLSHARE_CONFIG=~/sx/s/config.yaml
rm -rf ~/sx/s ~/sx/s-repo ~/sx/s-target && mkdir -p ~/sx/s/skills ~/sx/s/guide ~/sx/s-repo ~/sx/s-target
printf 'unique-guide\n' > ~/sx/s/guide/AGENTS.md
printf '# Own content\n' > ~/sx/s-target/TARGET.md
printf 'source: %s\ngit_root: skills\ntargets: {}\nextras:\n  - name: guide\n    source: ./guide\n    file: AGENTS.md\n    targets:\n      - path: ~/sx/s-target\n        as: TARGET.md\n        mode: prepend\n' ~/sx/s/skills > ~/sx/s/config.yaml
cd ~/sx/s
ss sync extras -g >/dev/null
echo "before=$(grep -c unique-guide ~/sx/s-target/TARGET.md)"
ss shared init --path ~/sx/s-repo/config.shared.yaml >/dev/null
ss shared add extras guide >/dev/null
test -f ~/sx/s-repo/guide/AGENTS.md && echo FILE_COPIED
echo "after_add=$(grep -c unique-guide ~/sx/s-target/TARGET.md)"
grep -q '# Own content' ~/sx/s-target/TARGET.md && echo OWN_CONTENT_KEPT
cd ~
ss sync extras -g >/dev/null
echo "after_sync=$(grep -c unique-guide ~/sx/s-target/TARGET.md)"
unset SKILLSHARE_CONFIG
```

**Expected**:
- exit_code: 0
- before=1
- FILE_COPIED
- after_add=1
- OWN_CONTENT_KEPT
- after_sync=1

## Pass Criteria

- Steps 1–17 pass.
- No step's output contains the token-shaped value.
