# CLI E2E Runbook: Uninstall and Restore a Tracked Agent Repo

A tracked agent repo is removed and restored as a whole. One agent of it is
refused, because taking it out would leave the checkout with a deletion.

## Scope

- `uninstall agents` by repo name, by agent name and with `--all`
- The check for uncommitted changes, also with `--json`
- `trash agents restore`, including the `.gitignore` line

## Environment

Run inside devcontainer via mdproof (no ssenv wrapper needed).
All commands use `-g` because `/workspace/.skillshare/` triggers project mode.

## Steps

### 1. Setup: track a local agent repo beside a local agent

```bash
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=user.name GIT_CONFIG_VALUE_0=t GIT_CONFIG_KEY_1=user.email GIT_CONFIG_VALUE_1=t@example.com
ss init -g --force --no-copy --all-targets --no-git --no-skill
rm -rf /tmp/agent-org && mkdir -p /tmp/agent-org ~/.config/skillshare/agents
printf -- '---\nname: reviewer\ndescription: Reviews code\n---\n# Reviewer\n' > /tmp/agent-org/reviewer.md
printf -- '---\nname: solo\ndescription: Works alone\n---\n# Solo\n' > ~/.config/skillshare/agents/solo.md
git -C /tmp/agent-org init -q && git -C /tmp/agent-org add . && git -C /tmp/agent-org commit -qm init
ss install file:///tmp/agent-org --track --kind agent --name org -g
ls -A ~/.config/skillshare/agents
```

Expected:
- exit_code: 0
- _org

### 2. One agent of the repo is refused, with the command to use

```bash
ss uninstall agents reviewer --force -g 2>&1 || echo "refused"
test -f ~/.config/skillshare/agents/_org/reviewer.md && echo "still there"
```

Expected:
- exit_code: 0
- skillshare uninstall agents _org -g
- refused
- still there

### 3. Uncommitted changes need --force, also with --json

```bash
echo edit >> ~/.config/skillshare/agents/_org/reviewer.md
ss uninstall agents _org --json -g 2>&1 || echo "refused"
```

Expected:
- exit_code: 0
- uncommitted changes
- refused

### 4. The repo goes to the trash as a whole

```bash
ss uninstall agents _org --force -g
ls -A ~/.config/skillshare/agents
grep -c '_org' ~/.config/skillshare/agents/.gitignore || echo "ignore line gone"
```

Expected:
- exit_code: 0
- tracked repo
- solo.md
- ignore line gone

### 5. Restore brings back the checkout, the edit and the ignore line

```bash
ss trash agents restore _org -g
git -C ~/.config/skillshare/agents/_org status --short
grep '_org' ~/.config/skillshare/agents/.gitignore
```

Expected:
- exit_code: 0
- M reviewer.md
- _org/

### 6. --all removes the repo and the local agent

```bash
ss uninstall agents --all --force -g
find ~/.config/skillshare/agents -name '*.md' | wc -l
rm -rf /tmp/agent-org
```

Expected:
- exit_code: 0
- regex: (?m)^\s*0$

## Pass Criteria

- [ ] No step leaves the checkout with a deleted file
- [ ] A refusal prints a command that works as written
- [ ] Restore gives back uncommitted changes
