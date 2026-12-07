# CLI E2E Runbook: Keep synced project files out of git status

With `git_exclude` on, sync lists what it delivers into a project checkout in that checkout's `info/exclude`, inside one marked block per project, and leaves tracked paths and the user's own files alone.

**Origin**: #1193 — skills, agents and extras that sync writes into a project checkout showed up in `git status`; this adds `git_exclude`, `projects_git_exclude`, `project add/edit --git-exclude/--no-git-exclude`, and a doctor check.

## Scope

- `sync` writes a `# BEGIN/END SKILLSHARE PROJECT <root>` block, and `git status` shows only the user's own new file.
- Lines the user wrote in `info/exclude` stay untouched.
- A linked worktree's project writes the main checkout's `info/exclude`, as a separate block.
- A delivered path the repository tracks is not listed, and `doctor` warns about it.
- `--dry-run` writes nothing; `--json` stdout stays valid JSON.
- `project show` reports the setting in effect, inherited from `projects_git_exclude` or not.
- `project edit --no-git-exclude` and `project remove` drop the block.

## Environment

Run inside the devcontainer with a fresh ssenv HOME and XDG directories. `ss` is the current worktree binary. Needs `git` and `jq`; no network. Run each step from `$HOME`, not from a folder with its own `.skillshare/`, or `sync` runs in project mode.

## Steps

### 1. Set up a repository with a project, a worktree, and a user exclude line

```bash
set -eu
mkdir -p "$HOME/source/team-lint" "$HOME/agents" "$HOME/extras/rules" "$HOME/repo/app" "$(dirname "$SKILLSHARE_CONFIG")"
printf '%s\n' '---' 'name: team-lint' 'description: Fixture' '---' '# Lint' > "$HOME/source/team-lint/SKILL.md"
printf '# Reviewer\n' > "$HOME/agents/reviewer.md"
printf '# Rules\n' > "$HOME/extras/rules/AGENTS.md"
cd "$HOME/repo"
git init -q && git config user.email t@example.com && git config user.name t
printf 'keep\n' > app/README.md && git add . && git commit -qm init
git worktree add -q "$HOME/repo-wt"
printf '*.log\n' >> .git/info/exclude
cat > "$SKILLSHARE_CONFIG" <<EOF
source: $HOME/source
agents_source: $HOME/agents
extras_source: $HOME/extras
targets: {}
projects:
  $HOME/repo/app: {targets: [claude], skills: {}, agents: {}, git_exclude: true}
  $HOME/repo-wt: {targets: [claude], skills: {}, git_exclude: true}
extras:
  - name: rules
    file: AGENTS.md
    targets:
      - path: $HOME/repo/app
EOF
cp .git/info/exclude "$HOME/exclude-before"
```

**Expected:**
- exit_code: 0

### 2. A dry run writes nothing

```bash
set -eu
cd "$HOME"
ss sync --all --dry-run >/dev/null
cmp "$HOME/repo/.git/info/exclude" "$HOME/exclude-before"
```

**Expected:**
- exit_code: 0

### 3. Sync hides only what it delivered

```bash
set -eu
cd "$HOME"
mkdir -p "$HOME/repo/app/.claude/skills/my-new"
printf -- '---\nname: my-new\n---\n' > "$HOME/repo/app/.claude/skills/my-new/SKILL.md"
ss sync --all --json | jq -e . >/dev/null
cat "$HOME/repo/.git/info/exclude"
git -C "$HOME/repo" status --porcelain --untracked-files=all
git -C "$HOME/repo-wt" status --porcelain --untracked-files=all
```

**Expected:**
- exit_code: 0
- The file still starts with the user's `*.log` line.
- It has two blocks: `# BEGIN SKILLSHARE PROJECT <HOME>/repo/app` with `/app/.claude/skills/team-lint`, `/app/.claude/agents/reviewer.md` and `/app/AGENTS.md`, and `# BEGIN SKILLSHARE PROJECT <HOME>/repo-wt` with `/.claude/skills/team-lint`.
- `git status` in `repo` prints only `?? app/.claude/skills/my-new/SKILL.md`.
- `git status` in `repo-wt` prints nothing.

### 4. A tracked delivered file is left out and doctor warns

```bash
set -eu
cd "$HOME/repo"
rm app/AGENTS.md && printf '# Team\n' > app/AGENTS.md && git add -f app/AGENTS.md && git commit -qm agents
ss sync --all >/dev/null || true
grep -c '/app/AGENTS.md' .git/info/exclude || true
ss doctor --json | jq -r '.checks[] | select(.name == "project_git_exclude") | .status, .details[]?'
```

**Expected:**
- The `grep -c` count is `0`.
- doctor prints `warning` and a detail naming `AGENTS.md` as tracked by the repository.

### 5. project show reports the setting in effect

```bash
set -eu
cd "$HOME"
ss project show app | grep 'Git exclude'
ss project show app --json | jq -r '.project.gitExclude, .project.gitExcludeOn'
```

**Expected:**
- The row reads `on` with no `(projects_git_exclude)` suffix, since `app` sets `git_exclude: true` itself.
- The JSON prints `true` and `true`.

### 6. Turning it off and removing the project drop the blocks

```bash
set -eu
cd "$HOME"
ss project edit app --no-git-exclude >/dev/null
grep -c "SKILLSHARE PROJECT $HOME/repo/app" "$HOME/repo/.git/info/exclude" || true
ss project remove repo-wt --yes >/dev/null
grep -c 'SKILLSHARE PROJECT' "$HOME/repo/.git/info/exclude" || true
grep -qx '\*.log' "$HOME/repo/.git/info/exclude"
```

**Expected:**
- Both `grep -c` counts are `0`.
- exit_code: 0 (the user's `*.log` line is still there).

## Pass Criteria

- All steps marked PASS.
- `info/exclude` never loses a line outside skillshare's blocks.
