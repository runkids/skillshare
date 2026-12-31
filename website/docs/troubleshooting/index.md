---
sidebar_position: 1
description: Starting point for fixing skillshare problems, covering skillshare doctor, quick fixes for missing skills, broken symlinks, and config issues, and what to include in a GitHub issue.
---

# Troubleshooting

Having issues? Start here.

## Quick Diagnosis

Run the doctor command:

```bash
skillshare doctor
```

This checks:
- Source directory
- Config file
- Target accessibility
- Symlink health
- Git status

---

## What's happening?

| Problem | Go To |
|---------|-------|
| I see an error message | [Common Errors](./common-errors.md) |
| Something isn't working on Windows | [Windows](./windows.md) |
| I need a step-by-step debugging process | [Troubleshooting Workflow](./troubleshooting-workflow.md) |
| I have a general question | [FAQ](./faq.md) |

---

## Quick Fixes

### Skills not appearing

```bash
skillshare sync
```

### Broken symlinks

```bash
skillshare sync --force
```

### Config issues

```bash
skillshare doctor
```

### Start fresh

```bash
# Backups of targets do not include config.yaml. Keep the original and restore your MCP, hooks, extras and filters before syncing.
config_file="${SKILLSHARE_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml}"
[ -f "$config_file" ] &&
saved=$(mktemp -d "$HOME/.skillshare-recovery.XXXXXX") &&
  mv "$config_file" "$saved/config.yaml" &&
  printf '%s\n' "$saved/config.yaml" &&
  skillshare init -g
```

---

## Getting Help

If you can't resolve the issue:

1. **Gather information:**
   ```bash
   skillshare doctor
   skillshare status
   ```

2. **Search existing issues:** [GitHub Issues](https://github.com/runkids/skillshare/issues)

3. **Open a new issue** with:
   - Doctor output
   - Error messages
   - What you were trying to do
   - Operating system

---

## Related

- [Troubleshooting Workflow](./troubleshooting-workflow.md) — Step-by-step debugging
- [Commands: doctor](/docs/reference/commands/doctor) — Doctor command details
