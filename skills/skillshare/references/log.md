# Operation Log

JSONL-based persistent audit trail. Instrumented operations (including sync, install, uninstall, and audit) record results.

## Usage

Default launches interactive TUI on TTY. Use `--json` (structured) or `--no-tui` (plain text) for programmatic access.

```bash
skillshare log --json             # JSONL output (recommended for scripts/AI)
skillshare log --no-tui           # Plain text output
skillshare log --audit            # Audit log only
skillshare log --tail 50          # Last 50 entries per section
skillshare log --cmd sync         # Show only sync entries
skillshare log --status error     # Show only errors
skillshare log --since 2d         # Entries from last 2 days
skillshare log --clear            # Clear operations log
skillshare log --clear --audit    # Clear audit log
skillshare log -p                 # Project logs
```

## Flags

| Flag | Description |
|------|-------------|
| `--audit, -a` | Show audit log only |
| `--tail, -t <N>` | Last N entries (default: 20) |
| `--cmd <name>` | Filter by command name (e.g. sync, install, audit) |
| `--status <status>` | Filter by status (ok, error, partial, blocked) |
| `--since <dur\|date>` | Filter by time (30m, 2h, 2d, 1w, or 2006-01-02 at local midnight) |
| `--json` | Output raw JSONL (recommended for scripts/AI) |
| `--no-tui` | Plain text output (skip interactive TUI) |
| `--clear, -c` | Clear selected log file; not with `--cmd`, `--status` or `--since` |
| `-p, --project` | Project-level logs |
| `-g, --global` | Global logs |

When `--cmd` targets a command that only exists in one log file (e.g. `--cmd audit`), the other section is automatically skipped.

## Log Files

| File | Contents |
|------|----------|
| `operations.log` | Recorded operations (sync, install, update, etc.) |
| `audit.log` | Security scan results |

Location: `~/.local/state/skillshare/logs/` (global) or `.skillshare/logs/` (project).

## Output Format

```
  TIME             | CMD       | STATUS  | DUR
  -----------------+-----------+---------+--------
  2026-02-10 14:30 | SYNC      | ok      | 120ms
  targets: 3
  scope: global
```

Fields: timestamp, command, status, duration, then key-value detail lines.

## Status Colors (TTY)

- **Green**: ok
- **Red**: error, blocked
- **Yellow**: partial
