# CLI E2E Runbook: Skills That Come With a CLI

Verifies `install --from-command`, the update that runs the command again, the
approval kept on this machine, and the offer for skills of a CLI on the
built-in list.

**Origin**: [#1500](https://github.com/runkids/skillshare/issues/1500) — use a
CLI's own skill installer as a skill source, so `update` can refresh it.

## Scope

- The command runs with a temporary home and its skill lands in the source
- The record keeps the command; `check` does not run it; `update` does
- A failing command leaves the installed copy unchanged and shows the CLI's error
- A new command replaces the old one without `--force`
- A command from metadata that is not approved here does not run
- A skill of a listed CLI without a record is named by `update --json`, not changed

## Environment

Run inside the devcontainer with mdproof. The CLIs are small shell scripts.

## Steps

### 1. Setup: a CLI that installs its own skill

```bash
rm -rf /tmp/ss-from-command && mkdir -p /tmp/ss-from-command/bin
echo v1 > /tmp/ss-from-command/version
cat > /tmp/ss-from-command/bin/demo-cli <<'SH'
#!/bin/sh
echo "$HOME" >> /tmp/ss-from-command/homes
if [ "$1" != "$(cat /tmp/ss-from-command/verb 2>/dev/null || echo install)" ]; then
  echo "Error: unknown command \"$1\"" >&2
  exit 1
fi
mkdir -p "$HOME/.claude/skills/demo-skill"
printf -- '---\nname: demo-skill\ndescription: Demo skill\n---\n# %s\n' "$(cat /tmp/ss-from-command/version)" > "$HOME/.claude/skills/demo-skill/SKILL.md"
SH
chmod +x /tmp/ss-from-command/bin/demo-cli
ls /tmp/ss-from-command/bin
```

Expected:
- exit_code: 0
- demo-cli

### 2. Install from the command

```bash
export PATH=/tmp/ss-from-command/bin:$PATH
ss install --from-command "demo-cli install" -g --json > /tmp/ss-from-command/install.json
grep '^# ' ~/.config/skillshare/skills/demo-skill/SKILL.md
jq -r '.entries["demo-skill"].source // .skills["demo-skill"].source // (.. | objects | .source? // empty)' ~/.config/skillshare/skills/.metadata.json | head -1
grep -qx "$HOME" /tmp/ss-from-command/homes && echo "used the real home" || echo "used a temporary home"
```

Expected:
- exit_code: 0
- # v1
- command:demo-cli install
- used a temporary home

### 3. Check does not run the command

```bash
export PATH=/tmp/ss-from-command/bin:$PATH
ss check demo-skill -g
wc -l < /tmp/ss-from-command/homes | tr -d ' '
```

Expected:
- exit_code: 0
- update runs demo-cli install
- regex: (?m)^1$

### 4. Update runs it again

```bash
export PATH=/tmp/ss-from-command/bin:$PATH
echo v2 > /tmp/ss-from-command/version
ss update demo-skill -g --json > /dev/null
grep '^# ' ~/.config/skillshare/skills/demo-skill/SKILL.md
```

Expected:
- exit_code: 0
- # v2

### 5. A renamed command keeps the installed copy

```bash
export PATH=/tmp/ss-from-command/bin:$PATH
echo v3 > /tmp/ss-from-command/version; echo add > /tmp/ss-from-command/verb
ss update demo-skill -g 2>&1; echo "status=$?"
grep '^# ' ~/.config/skillshare/skills/demo-skill/SKILL.md
```

Expected:
- status=1
- unknown command "install"
- --from-command
- # v2

### 6. The new command takes over without --force

```bash
export PATH=/tmp/ss-from-command/bin:$PATH
ss install --from-command "demo-cli add" -g --json > /dev/null
grep '^# ' ~/.config/skillshare/skills/demo-skill/SKILL.md
ss trash list -g --no-tui | grep -c demo-skill
```

Expected:
- exit_code: 0
- # v3
- regex: (?m)^[1-9]

### 7. A command not approved on this machine does not run

```bash
export PATH=/tmp/ss-from-command/bin:$PATH
sed -i 's/demo-cli add/demo-cli add --other/' ~/.config/skillshare/skills/.metadata.json
before=$(wc -l < /tmp/ss-from-command/homes)
ss update demo-skill -g --json 2>&1; echo "status=$?"
[ "$before" = "$(wc -l < /tmp/ss-from-command/homes)" ] && echo "did not run"
```

Expected:
- on this machine: demo-cli add --other
- status=0
- did not run

### 8. Shell syntax is refused

```bash
ss install --from-command "demo-cli add; id" -g 2>&1; echo "status=$?"
```

Expected:
- status=1
- without a shell

### 9. A listed CLI's skill without a record is named, not changed

```bash
export PATH=/tmp/ss-from-command/bin:$PATH
printf '#!/bin/sh\necho ran >> /tmp/ss-from-command/yaak-ran\n' > /tmp/ss-from-command/bin/yaak && chmod +x /tmp/ss-from-command/bin/yaak
mkdir -p ~/.config/skillshare/skills/use-yaak
printf -- '---\nname: use-yaak\ndescription: Copied by hand\n---\n# mine\n' > ~/.config/skillshare/skills/use-yaak/SKILL.md
ss update --all -g --json 2>&1 | grep -o "provided by Yaak, but not set up to update"
grep '^# ' ~/.config/skillshare/skills/use-yaak/SKILL.md
test ! -e /tmp/ss-from-command/yaak-ran && echo "yaak did not run"
```

Expected:
- provided by Yaak, but not set up to update
- # mine
- yaak did not run

## Pass Criteria

- All steps pass
- The command never sees the real home folder
- Nothing runs that was not typed or approved on this machine
