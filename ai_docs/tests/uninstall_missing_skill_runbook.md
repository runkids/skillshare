# CLI E2E Runbook: Skills That Could Not Be Installed

Validates that a skill whose source fails stays listed, and that `uninstall`
removes one that has no folder.

**Origin**: #2106. One failed source took a skill off the list for good, and an
entry without a folder could not be uninstalled.

## Scope

- A failed skill keeps its record after `install`, `install <source>` and `move`
- It is installed once its source is back
- `uninstall` removes only the record of a skill without a folder
- In project mode it also removes the `config.yaml` entry of a skill never installed here
- A skill moved by hand does not come back after `uninstall`

## Environment

Run inside devcontainer with `ssenv` isolation. No network is needed.

## Steps

### 1. Setup: record two local skills

```bash
rm -rf /tmp/rb-missing && mkdir -p /tmp/rb-missing/a /tmp/rb-missing/b /tmp/rb-missing/other
for s in a b other; do printf -- "---\nname: rb-$s\ndescription: test\n---\n# $s\n" > /tmp/rb-missing/$s/SKILL.md; done
ss install /tmp/rb-missing/a --name rb-a -g --force
ss install /tmp/rb-missing/b --name rb-b -g --force
rm -rf ~/.config/skillshare/skills/rb-a ~/.config/skillshare/skills/rb-b
mv /tmp/rb-missing/b /tmp/rb-missing/b-away
```

Expected:
- exit_code: 0

### 2. A failed skill stays recorded through later commands

```bash
ss install -g || true
ss install /tmp/rb-missing/other --name rb-other -g --force
ss move rb-other rb-moved -g
grep -c '"rb-b"' ~/.config/skillshare/skills/.metadata.json
grep -c '"not_installed": true' ~/.config/skillshare/skills/.metadata.json
```

Expected:
- exit_code: 0

### 3. It is installed once its source is back

```bash
mv /tmp/rb-missing/b-away /tmp/rb-missing/b
ss install -g
test -f ~/.config/skillshare/skills/rb-b/SKILL.md && echo "INSTALLED"
grep -q '"not_installed"' ~/.config/skillshare/skills/.metadata.json || echo "MARK GONE"
```

Expected:
- exit_code: 0
- INSTALLED
- MARK GONE

### 4. uninstall removes the record of a skill without a folder

```bash
rm -rf ~/.config/skillshare/skills/rb-b
ss uninstall rb-b -g --force
grep -q '"rb-b"' ~/.config/skillshare/skills/.metadata.json || echo "RECORD GONE"
```

Expected:
- exit_code: 0
- Removed record rb-b
- RECORD GONE

### 5. A skill moved by hand stays uninstalled

```bash
mkdir -p ~/.config/skillshare/skills/rb-group
mv ~/.config/skillshare/skills/rb-a ~/.config/skillshare/skills/rb-group/rb-a
ss uninstall rb-a -g --force
ss install -g || true
test -z "$(find ~/.config/skillshare/skills -name rb-a)" && echo "STAYS GONE"
```

Expected:
- exit_code: 0
- STAYS GONE

### 6. Project mode: remove an entry that was never installed here

```bash
rm -rf /tmp/rb-missing/project && mkdir -p /tmp/rb-missing/project && cd /tmp/rb-missing/project
ss init -p --targets claude
printf 'targets:\n  - claude\nskills:\n  - name: rb-never\n    source: https://example.invalid/never\n  - name: rb-stay\n    source: https://example.invalid/stay\n' > .skillshare/config.yaml
ss uninstall rb-never -p --force
grep -q rb-never .skillshare/config.yaml || echo "ENTRY GONE"
grep -q rb-stay .skillshare/config.yaml && echo "OTHER KEPT"
```

Expected:
- exit_code: 0
- from the project config
- ENTRY GONE
- OTHER KEPT

### 7. Cleanup

```bash
ss uninstall rb-moved -g --force
rm -rf /tmp/rb-missing
```

Expected:
- exit_code: 0

## Pass Criteria

- All steps pass
- No step reinstalls a skill that was uninstalled
