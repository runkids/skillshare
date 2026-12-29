---
sidebar_position: 5
description: Reference for skillshare enable and disable, which turn skills or agents off and on by name or pattern through .skillignore without removing them, including whole folders.
---

# enable / disable

Temporarily enable or disable skills without removing them.

```bash
skillshare disable draft-*          # Disable by pattern
skillshare enable draft-*           # Re-enable
skillshare disable "frontend/**"    # Disable every skill in a folder
skillshare disable my-skill -p      # Project mode
```

## When to Use

- Temporarily hide a skill from sync without uninstalling it
- Mute a draft or experimental skill across all targets
- Toggle skills on/off from the list TUI with the `t` key

## How It Works

`disable` adds a pattern to `.skillignore`; `enable` removes it. Disabled skills stay in the source directory but are excluded from `sync` and `collect`.

A skill name refers to every skill in a folder of that name, so `enable inner` affects both `group/inner` and `other/inner`. An exact path such as `group/inner`, or a flat name such as `group__inner`, refers to that skill alone. For each skill a name refers to, `enable` also removes the line for its path (the line the list TUI and dashboard write), so `enable inner` removes `group/inner` too; each `✓` row shows the line that was written or removed. `disable` writes the name as typed when that line matches the skill; a flat name, which no line can match, writes the skill's path instead.

A name that is also a top-level skill's path refers to that skill alone. A line without `/` matches its name at any depth, so when another skill sits in a folder of that name, such as `tdd` beside `matt-pocock/tdd`, `disable tdd` writes `/tdd`, which matches only the top level. `enable tdd` removes either line.

If a skill or agent name or path contains no glob characters and matches nothing, `disable` exits with status 1 before writing any rules. This also applies to names and paths prefixed with `!`. `enable` does the same unless the ignore file has a line for that name, so a line left by a removed skill can still be removed. `enable` also ignores a trailing `/` in a name, unless the ignore file has a line written that way.

Globs for skills and agents (`--kind agent`) are saved even when they match nothing, so they can apply to future installs. Only plain globs show a match count, with a `!` marker for zero matches. `disable --dry-run` lists the paths those globs match without writing the rules. A rule that starts with `!` re-includes matching resources.

```mermaid
flowchart LR
    DIS["skillshare disable my-skill"]
    IGN[".skillignore += my-skill"]
    SYNC["sync skips my-skill"]
    DIS --> IGN --> SYNC
```

```mermaid
flowchart LR
    EN["skillshare enable my-skill"]
    IGN[".skillignore -= my-skill"]
    SYNC["sync includes my-skill"]
    EN --> IGN --> SYNC
```

:::tip
After enabling or disabling, run `skillshare sync` to apply the change to targets.
:::

## Options

| Flag | Description |
|------|-------------|
| `<name\|pattern>` | One or more skill names or glob patterns (e.g., `draft-*`, `frontend/**`) |
| `--project, -p` | Use project `.skillignore` (`.skillshare/skills/.skillignore`) |
| `--global, -g` | Use global `.skillignore` (`~/.config/skillshare/.skillignore`) |
| `--dry-run, -n` | Preview without writing |
| `--json` | Output JSON |
| `--help, -h` | Show help |

Mode is auto-detected when neither `-p` nor `-g` is specified (same as other commands).

## JSON Output

`--json` prints exactly one JSON document, with no rows, sync hint or dry-run
banner, in global and project mode.

```bash
skillshare disable my-draft --json
```

```json
{
  "results": [
    {"name": "my-draft", "success": true, "disabled": true}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

| Field | Meaning |
|-------|---------|
| `results[].name` | The argument exactly as typed |
| `results[].success` | The argument was applied or was already in the requested state |
| `results[].disabled` | The state the argument leaves the skill in: `true` after `disable`, `false` after `enable`. For a pattern, it describes the rule that was written, as the text output does, not each matching skill: `disable "!draft-*"` writes a re-inclusion rule and reports `false`. A failed argument reports its previous state, even when some of the skills it names were changed |
| `results[].error` | Why the argument failed, for example another rule keeps it in its previous state. When a name covers several skills and only some are blocked, the others are still changed, and the message starts with `applied to N of M;` followed by each blocked path and its reason |
| `results[].matched` | For a `disable` glob that is not `!`-prefixed, the count the text output prints as `(N skills matched)`, or `(N agents matched)` with `--kind agent`. A glob that matches nothing keeps its line and reports `"matched": 0` |
| `summary.updated` | Arguments whose lines were written and that did not fail |
| `summary.unchanged` | Arguments already in the requested state |
| `summary.failed` | Arguments that failed, including a name whose other skills were changed |
| `ignore_file` | The ignore file that was written. It ends with `.agentignore` with `--kind agent` |
| `dry_run` | `true` under `--dry-run` |

There is one result per argument, in the order typed. A glob reports its number
of matches:

```bash
skillshare disable "draft-*" --json
```

```json
{
  "results": [
    {"name": "draft-*", "success": true, "disabled": true, "matched": 2}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

`--dry-run` writes nothing and reports what the run would: the same results and
summary, including an argument another rule would block. It exits with status 0
even then. A glob also lists the paths it would hit in `matches`, the same list
the text preview prints:

```bash
skillshare disable "draft-*" --dry-run --json
```

```json
{
  "results": [
    {"name": "draft-*", "success": true, "disabled": true, "matched": 2, "matches": ["draft-one", "draft-two"]}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": true
}
```

The command exits with status 0 when every argument succeeds or is unchanged,
and status 1 when any argument fails. A failed argument still prints the
document, with `error` on that result and `failed` counted in the summary:

```json
{
  "results": [
    {"name": "draft-one", "success": false, "disabled": true, "error": "still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it"}
  ],
  "summary": {"updated": 0, "unchanged": 0, "failed": 1},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

An error before anything is written, such as an unknown flag, no name, a
name that matches nothing, or a config load error, prints only the
error object and exits with status 1:

```bash
$ skillshare disable missing --json
{"error": "no skill matches \"missing\""}
```

## Examples

```bash
# Disable a single skill
$ skillshare disable my-draft
✓ my-draft  added to .skillignore

Next
  skillshare sync  apply the change

# Disable by glob pattern
$ skillshare disable "experimental-*"
! experimental-*  added to .skillignore (0 skills matched)

Next
  skillshare sync  apply the change

# Re-enable
$ skillshare enable my-draft
✓ my-draft  removed from .skillignore

Next
  skillshare sync  apply the change

# Preview without writing
$ skillshare disable my-skill --dry-run
  my-skill  would be added to ~/.config/skillshare/skills/.skillignore

Dry run — nothing was written

# The preview shows what the run would do: each line it would remove,
# path lines included, or why a skill stays as it is
$ skillshare enable inner --dry-run
  inner        would be removed from ~/.config/skillshare/skills/.skillignore
  group/inner  would be removed from ~/.config/skillshare/skills/.skillignore

Dry run — nothing was written

# Already disabled
$ skillshare disable my-draft
! my-draft  already disabled
```

## When Another Rule Decides

`disable` and `enable` write or remove one line, but other rules can still decide a skill's state: a glob such as `draft-*`, a folder rule such as `frontend/`, a `!` rule in `.skillignore.local`, or a tracked repo's own `.skillignore`. After writing, skillshare checks each skill or agent you named as `skillshare list` reports it. If one is still in its old state, a `✗` line names the file to edit and the command exits with status 1:

```bash
$ skillshare enable draft-one

✗ could not enable draft-one: still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it
```

When several are blocked, each gets its own `✗` row. Changes that did take effect are kept and shown with `✓`, and the operation log records the run as `partial`. A line `disable` wrote that a `!` rule overrides for every skill it names is removed again, so the ignore file is left as it was.

A glob is written or removed as a single line. The match count is for that rule alone. Other rules can affect whether a matching skill ends up disabled.

## Disable a Whole Folder

`disable`/`enable` accept the same glob syntax as `.skillignore`, so there is no separate "group" flag — point a pattern at the folder and every skill inside is toggled at once.

```bash
# Disable every skill under frontend/ (any depth)
$ skillshare disable "frontend/**"
✓ frontend/**  added to .skillignore (3 skills matched)

Next
  skillshare sync  apply the change

# Re-enable the whole folder
$ skillshare enable "frontend/**"
✓ frontend/**  removed from .skillignore

Next
  skillshare sync  apply the change
```

:::tip Quote the pattern
Always wrap folder patterns in quotes (`"frontend/**"`) so your shell doesn't expand `*` before skillshare sees it.
:::

`frontend/**` writes a single line to `.skillignore` and keeps covering anything you add to the folder later. `enable` with the **same** pattern removes that line. To disable individual skills instead, list them by name (`skillshare disable a b c`). See [.skillignore pattern syntax](/docs/reference/filtering#skillignore) for the full glob reference (`*`, `**`, `?`, `[abc]`, `!negation`, anchored `/`, directory-only `pattern/`).

## TUI Toggle

You can also turn skills on and off in the `skillshare list` TUI. The change is written to `.skillignore` immediately. If another rule keeps the skill in its old state, the row stays as it was and the key line shows the same `✗` message as the CLI. Enabling a skill in the TUI or the dashboard also removes its folder-name line, the one `skillshare disable <name>` writes, unless that line also matches a skill you are not enabling.

## Where is the .skillignore?

| Mode | Path |
|------|------|
| Global | `~/.config/skillshare/skills/.skillignore` |
| Project | `.skillshare/skills/.skillignore` |

The file is created automatically on first `disable`.

## Agent Support

Use `--kind agent` to enable or disable agents. This writes to `.agentignore` instead of `.skillignore`:

```bash
skillshare disable --kind agent draft-reviewer     # Disable an agent
skillshare enable --kind agent draft-reviewer      # Re-enable an agent
skillshare disable --kind agent "experimental-*"   # Disable by pattern
```

`.agentignore` lines match the file name, `.md` included. A name without `.md` that resolves to an agent with that file name is written with `.md` added, so `draft-reviewer` writes `draft-reviewer.md`. An agent's frontmatter `name` writes its path instead, so `disable --kind agent critic` for `rev.md` writes `rev.md`. If a top-level `critic.md` exists, `critic` means that agent; otherwise, if another agent also declares `critic` or is a `critic.md` in a subfolder, `enable` and `disable` exit with status 1, change nothing and list the paths; use one of those paths, or `critic.md` for every agent with that file name.

| Mode | `.agentignore` path |
|------|---------------------|
| Global | `~/.config/skillshare/agents/.agentignore` |
| Project | `.skillshare/agents/.agentignore` |

See [Agents](/docs/understand/agents) for background on agent management.

## See Also

- [list](./list.md) — View disabled skills and toggle with `t` key
- [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) — All filtering layers
- [.skillignore](/docs/reference/filtering#skillignore) — Pattern syntax
- [sync](./sync.md) — Apply changes after enable/disable
- [Agents](/docs/understand/agents) — Agent concepts
