---
type: Runbook
title: Install refusal of dash-leading git sources
description: Verifies that skillshare install refuses project config sources and ssh URLs that git would read as options because they start with a dash, while still installing the valid skills.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:32:57Z" }
---

# Git Argument Hardening E2E Runbook

## Scope

A project `.skillshare/config.yaml` from a cloned repository is untrusted input. Verify that `skillshare install -p` refuses a skill source that git would read as an option (one starting with `-`), names the problem, and still installs the other skills.

The values below are inert: they would only change a harmless SSH setting or git template path, and they are refused before any git command runs.

## Environment

- Devcontainer with `ssenv` isolation
- Binary: `ss` (skillshare)
- No network required

## Steps

### Step 1: Create a project whose config lists a dash-leading source and a valid local one

```bash
P=$(mktemp -d)
mkdir -p "$P/.skillshare" "$P/local-skill"
printf -- '---\nname: local-skill\ndescription: A local skill\n---\n# Local\n' > "$P/local-skill/SKILL.md"
cat > "$P/.skillshare/config.yaml" <<YAML
targets:
  - claude
skills:
  - name: dash-ssh
    source: "-oSetting=x@host.com:owner/repo"
  - name: dash-shorthand
    source: "--template=x/repo"
  - name: local-skill
    source: "$P/local-skill"
YAML
echo "$P" > /tmp/git_arg_hardening_project
```

**Expected:**
- exit_code: 0

### Step 2: Install the project

```bash
cd "$(cat /tmp/git_arg_hardening_project)"
ss install -p 2>&1
```

**Expected:**
- source cannot start with '-'
- dash-ssh
- dash-shorthand
- local-skill
- Not panic

### Step 3: The valid skill is installed and no clone happened for the refused ones

```bash
cd "$(cat /tmp/git_arg_hardening_project)"
ls .skillshare/skills
```

**Expected:**
- exit_code: 0
- local-skill
- Not dash-ssh
- Not dash-shorthand

### Step 4: An ssh:// URL with a dash-leading host is refused too

```bash
ss install -g "ssh://-host.com/owner/repo" 2>&1
```

**Expected:**
- SSH user or host cannot start with '-'

### Step 5: Unit coverage

```bash
cd /workspace
go test ./internal/install/ -run TestParseSource_Errors -count=1
```

**Expected:**
- exit_code: 0
- regex: ok\s+skillshare/internal/install

## Pass Criteria

- Every refused source names the reason, and none of them reaches git.
- The valid local skill in the same config still installs.
