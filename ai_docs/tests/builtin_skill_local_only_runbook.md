---
type: Runbook
title: "CLI E2E Runbook: Built-in Skill Kept Local to Each Machine"
description: End-to-end checks that the built-in skillshare skill, once untracked in a Git-shared source, upgrades without changing git status under both git_root layouts and drops its metadata entry once.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:32:55Z" }
---

# CLI E2E Runbook: Built-in Skill Kept Local to Each Machine

Verifies that the built-in `skillshare` skill updates without changing a Git-shared source once the repository ignores it and stops tracking it (#1041), on both `git_root: root` and `git_root: skills`. The first upgrade after that removes its `.metadata.json` entry once.

## Scope

- The first `upgrade --skill --force` after the migration removes the skill's `.metadata.json` entry
- Later, `upgrade --skill` installs a newer skill, reports `local to this machine`, and leaves `git status` empty
- `update --all` leaves the skill alone; `sync` delivers the new copy to a target
- A machine without the folder gets its own copy from `upgrade --skill --force`, and `init --remote` installs it without recording it
- A machine that joins while the entry is still recorded adds no commit of its own
- A skill that is still tracked keeps the old behavior

## Environment

Run inside the devcontainer with network access to GitHub (the skill is downloaded). Each layout uses its own `HOME` under `/tmp/m1041`, so the mdproof setup's config is not used. The helper lives at a fixed path because steps share one shell, where an exported `HOME` carries over.

## Steps

### 1. Write the shared helper

```bash
cat > /tmp/m1041-helper.sh <<'EOF'
set -e
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
BASE=/tmp/m1041
ss() { /workspace/bin/skillshare "$@"; }
# use L: sets HOME, SRC (skills source), R (repository root) and P (skill path in R)
use() {
  L=$1; export HOME=$BASE/$L; SRC=$HOME/.config/skillshare/skills
  if [ "$L" = root ]; then R=$HOME/.config/skillshare; P=skills/skillshare; else R=$SRC; P=skillshare; fi
}
EOF
rm -rf /tmp/m1041 && echo helper-ok
```

Expected:
- exit_code: 0
- helper-ok

### 2. Set up each layout, take the skill out of the repository, and let upgrade remove its entry

```bash
source /tmp/m1041-helper.sh
for L in root skills; do
  use $L; mkdir -p $HOME/.claude/skills; cd $HOME
  ss init -g --no-copy --git --git-root $L --skill --targets claude >/dev/null
  git -C $R add -A; git -C $R commit -qm init || true
  echo "[$L] tracked=$(git -C $R ls-files $P | wc -l | tr -d ' ')"
  echo "$P/" >> $R/.gitignore
  git -C $R rm -r -q --cached $P
  ss upgrade --skill --force
  jq -e '.entries | has("skillshare") | not' $SRC/.metadata.json >/dev/null && echo "[$L] entry removed"
  git -C $R add -A; git -C $R commit -qm migrate
  [ -z "$(git -C $R status --porcelain)" ] && echo "[$L] migrated clean"
done
```

Expected:
- exit_code: 0
- regex: \[root\] tracked=[1-9]
- Removed its entry from .metadata.json
- [root] entry removed
- [root] migrated clean
- [skills] entry removed
- [skills] migrated clean

### 3. Upgrade an older skill

```bash
source /tmp/m1041-helper.sh
for L in root skills; do
  use $L; cd $HOME
  sed -i 's/^  version: .*/  version: 0.0.1/' $SRC/skillshare/SKILL.md
  ss upgrade --skill
  [ -z "$(git -C $R status --porcelain)" ] && echo "[$L] upgrade clean"
  grep -q '^  version: v0.0.1' $SRC/skillshare/SKILL.md || echo "[$L] version replaced"
done
```

Expected:
- exit_code: 0
- regex: v0\.0\.1 → v[0-9.]+ · local to this machine
- [root] upgrade clean
- [root] version replaced
- [skills] upgrade clean
- [skills] version replaced

### 4. update leaves it alone and sync delivers it

```bash
source /tmp/m1041-helper.sh
for L in root skills; do
  use $L; cd $HOME
  ss update --all >/dev/null
  ss sync >/dev/null
  [ -z "$(git -C $R status --porcelain)" ] && echo "[$L] update clean"
  cmp -s $SRC/skillshare/SKILL.md $HOME/.claude/skills/skillshare/SKILL.md && echo "[$L] target current"
done
```

Expected:
- exit_code: 0
- [root] update clean
- [root] target current
- [skills] update clean
- [skills] target current

### 5. A machine without the folder installs its own copy

```bash
source /tmp/m1041-helper.sh
for L in root skills; do
  use $L; cd $HOME
  rm -rf $SRC/skillshare
  ss upgrade --skill --force
  [ -z "$(git -C $R status --porcelain)" ] && [ -f $SRC/skillshare/SKILL.md ] && echo "[$L] fresh install clean"
done
```

Expected:
- exit_code: 0
- regex: installed v[0-9.]+ · local to this machine
- [root] fresh install clean
- [skills] fresh install clean

### 6. A second machine joins with init --remote

```bash
source /tmp/m1041-helper.sh
for L in root skills; do
  use $L
  mkdir -p $SRC/demo && printf -- '---\nname: demo\ndescription: d\n---\n# demo\n' > $SRC/demo/SKILL.md
  git -C $R add -A; git -C $R commit -qm demo
  rm -rf $BASE/$L.git && git init -q --bare $BASE/$L.git
  git -C $R push -q $BASE/$L.git HEAD:refs/heads/main
  git --git-dir=$BASE/$L.git symbolic-ref HEAD refs/heads/main
  REPO=$BASE/$L.git
  use $L-b; L=${L%-b}; rm -rf $HOME; mkdir -p $HOME/.claude/skills; cd $HOME
  if [ $L = root ]; then R=$HOME/.config/skillshare; fi
  ss init -g --no-copy --remote $REPO --git-root $L --skill --targets claude >/dev/null
  [ -z "$(git -C $R status --porcelain)" ] && [ -f $SRC/demo/SKILL.md ] && [ -f $SRC/skillshare/SKILL.md ] && echo "[$L] second machine clean"
  jq -e '.entries | has("skillshare") | not' $SRC/.metadata.json >/dev/null && echo "[$L] not recorded"
done
```

Expected:
- exit_code: 0
- [root] second machine clean
- [root] not recorded
- [skills] second machine clean
- [skills] not recorded

### 7. A machine joining before the entry is removed adds no commit

The remote ignores the skill but still records it with stale file hashes, as when someone took the skill out of Git without running upgrade.

```bash
source /tmp/m1041-helper.sh
use half; rm -rf $HOME; mkdir -p $HOME/.claude/skills; cd $HOME
ss init -g --no-copy --git --git-root skills --skill --targets claude >/dev/null
mkdir -p $SRC/demo && printf -- '---\nname: demo\ndescription: d\n---\n# demo\n' > $SRC/demo/SKILL.md
jq '.entries.skillshare.file_hashes |= map_values("stale")' $SRC/.metadata.json > /tmp/m1041-meta && mv /tmp/m1041-meta $SRC/.metadata.json
echo "skillshare/" >> $SRC/.gitignore
git -C $SRC rm -r -q --cached skillshare
git -C $SRC add -A; git -C $SRC commit -qm half
rm -rf $BASE/half.git && git init -q --bare $BASE/half.git
git -C $SRC push -q $BASE/half.git HEAD:refs/heads/main
git --git-dir=$BASE/half.git symbolic-ref HEAD refs/heads/main
use half-b; rm -rf $HOME; mkdir -p $HOME/.claude/skills; cd $HOME
ss init -g --no-copy --remote $BASE/half.git --git-root skills --skill --targets claude >/dev/null
[ -f $SRC/skillshare/SKILL.md ] && echo "[half] installed"
[ -z "$(git -C $SRC status --porcelain)" ] && echo "[half] clean"
echo "[half] ahead=$(git -C $SRC rev-list --count origin/main..HEAD)"
```

Expected:
- exit_code: 0
- [half] installed
- [half] clean
- [half] ahead=0

### 8. A tracked skill keeps the old behavior

```bash
source /tmp/m1041-helper.sh
use tracked; rm -rf $HOME; mkdir -p $HOME/.claude/skills; cd $HOME
ss init -g --no-copy --git --git-root skills --skill --targets claude >/dev/null
git -C $R add -A; git -C $R commit -qm init || true
sed -i 's/^  version: .*/  version: 0.0.1/' $SRC/skillshare/SKILL.md
git -C $R commit -qam old
ss upgrade --skill
git -C $R status --porcelain
```

Expected:
- exit_code: 0
- regex: v0\.0\.1 → v[0-9.]+
- Not · local to this machine
- skillshare/SKILL.md

### 9. Cleanup

```bash
rm -rf /tmp/m1041 /tmp/m1041-helper.sh /tmp/m1041-meta && echo cleaned
```

Expected:
- exit_code: 0
- cleaned

## Pass Criteria

Pass when all are true:

- After the migration, upgrades, `update --all`, `sync`, a fresh install and `init --remote` leave `git status --porcelain` empty on both layouts
- The first upgrade after the migration removes the `skillshare` entry, and later ones report `local to this machine` without writing `.metadata.json`
- A machine joining before the entry is removed is neither dirty nor ahead of the remote
- A still-tracked skill is updated and recorded as before
