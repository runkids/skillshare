---
sidebar_position: 4
description: Reference for skillshare analyze, which reports per-target context window usage, skill lint issues and unused skills through a TUI or JSON output.
---

# analyze

Analyze context window usage and skill quality for each target's skills.

```bash
skillshare analyze                    # Interactive TUI (default)
skillshare analyze claude             # Details for a single target
skillshare analyze --verbose          # Top 10 largest descriptions
skillshare analyze --json             # Machine-readable output
skillshare analyze -p                 # Project mode
```

## When to Use

### Optimize Context Budget

Identify which skills consume the most context window tokens:

```bash
skillshare analyze           # Browse all targets interactively
```

### Compare Across Targets

See how context usage differs between targets (e.g., Claude vs Cursor):

```bash
skillshare analyze           # Tab to switch targets in TUI
```

### Check Skill Quality

Find skills with missing fields, short descriptions, or no trigger phrases:

```bash
skillshare analyze           # Lint icons (✗/⚠) appear in TUI
```

### Find Skills You Never Use

See which skills were loaded in the last 30 days, and which only take up context:

```bash
skillshare analyze claude --no-tui    # how many skills nobody loaded
```

### CI/Scripting

Get machine-readable context metrics and lint results:

```bash
skillshare analyze --json | jq '.targets[].always_loaded.estimated_tokens'
skillshare analyze --json | jq '.targets[].skills[] | select(.lint_issues | length > 0)'
skillshare analyze --fail-on error      # exit 1 when a skill has a lint error
```

## What It Does

`analyze` calculates two layers of context cost for each skill:

1. **Always loaded** — `name + description` from SKILL.md frontmatter (loaded into context on every request for skill matching)
2. **On-demand** — Skill body after frontmatter (loaded only when the skill is triggered)

Token estimates count about 4 characters per token for ASCII text and 1 token per character for CJK and other wide scripts.

Each target is measured as the tool sees it:

- **merge / copy mode** — source skills that pass the target's include/exclude and `targets:` filters, minus anything disabled in `.skillignore`, plus skills that already live in the target folder without coming from the source (flagged `local` in JSON). Hidden folders in the target are skipped, as agents skip them when they load skills: for example the old copies Claude Code keeps in `.trash`. Copies skillshare manages there, and the `.system` folder of built-in skills Codex installs in `~/.codex/skills`, still count. On a Claude target, a skill Claude Code syncs from claude.ai into `synced/<id>/skill-creator` reads `skill-creator (claude.ai)` in text output and the dashboard. JSON keeps the full `name`.
- **symlink mode** — the whole source folder, including `.skillignore`'d skills (flagged `disabled` in JSON), because the symlink exposes them anyway.

### Skill Quality Lint

In addition to token analysis, `analyze` runs a built-in lint engine against every skill. Lint rules check SKILL.md structure and description quality, surfacing issues directly in the TUI and JSON output.

| Rule | Severity | What it checks |
|------|----------|----------------|
| `missing-name` | error | `name` field is empty or missing |
| `missing-description` | error | `description` field is empty or missing |
| `empty-body` | error | Skill body (after frontmatter) is empty |
| `description-too-short` | warning | Description under 50 characters |
| `description-too-long` | warning | Description exceeds 1024-character target limit |
| `description-near-limit` | warning | Description between 900–1024 characters |
| `body-too-long` | warning | Skill body (after frontmatter) is more than 500 lines; move detail into reference files |
| `no-trigger-phrase` | warning | Description lacks trigger phrases (e.g. "Use when…") |
| `unreadable-skill-file` | error | SKILL.md could not be read (for example a broken link) |
| `description-over-token-budget` | warning | Name and description are over about 300 estimated tokens |
| `body-over-token-budget` | warning | Skill body is over about 5000 estimated tokens, the limit the Agent Skills specification recommends |
| `hidden-files` | warning | Dot-prefixed files or folders directly in the skill folder, other than git's, `.skillignore`, OS metadata such as `.DS_Store`, and files the config's `ignore:` patterns keep out of sync |
| `symlinks` | warning | Links directly in the skill folder, which may not resolve where the skill is copied or installed |

In the TUI, skills with lint issues show ✗ (error) or ⚠ (warning) icons next to their name. The detail panel includes a **Quality** section listing all findings.

### Skill Usage {#skill-usage}

For Claude Code, Codex, Pi and Oh My Pi (OMP) targets, `analyze` also shows how often each skill was loaded in the last 30 days. A skill whose description is loaded into every conversation but is never used is the first candidate to disable when a target is over its context budget.

The counts come from the session logs these tools already keep on this computer:

| Tool | Logs read | What counts as a use |
|------|-----------|----------------------|
| Claude Code | `~/.claude/projects/` | Claude loads the skill, or you type `/skill-name`. The two are counted separately |
| Codex | `~/.codex/sessions/` | Codex reads the skill's `SKILL.md` |
| Pi | `~/.pi/agent/sessions/`, plus the folder `PI_CODING_AGENT_SESSION_DIR` names, or else an absolute or `~` `sessionDir` in Pi's global `settings.json` | Pi reads the skill's `SKILL.md` |
| Oh My Pi | `~/.omp/agent/sessions/`, or the folder `PI_CODING_AGENT_DIR` names | OMP reads `skill://<name>`, or the skill's `SKILL.md`. Subagent sessions count too |

`analyze` only reads these logs. It installs no hook, changes no file of the tool, and sends nothing anywhere: it keeps the log file names and the skill folders and times it found in them in skillshare's cache folder (`usage/`), so the next run reads only the logs that changed. That folder is safe to delete. A target for a second account reads the logs in its own config directory.

Things to know when reading the numbers:

- A use counts for the target whose folder the skill was loaded from, so a project target counts the loads from that project's skill folder and the global target counts the rest. One load can count for more than one target. Codex names the skill's real folder instead of the target's, so two Codex targets linked to the same source both count it, and targets that share a folder, such as `codex` and `universal` (both `~/.agents/skills`), both count a load from it. Each such target names the others under **Also counted for**, as do the skill's details in the terminal UI and the note under the dashboard's table; adding their counts counts those loads twice.
- A target whose tool keeps no readable log, such as `universal` (`~/.agents/skills`), shows the loads of the tools above that read its folder: Codex, Pi and OMP read `~/.agents/skills`, Claude Code does not. A second account of one of them, configured as its own target, counts too. Another tool that reads the folder, such as Cursor, keeps no log `analyze` can read, so its loads are not counted and a skill only it uses shows as not used. Such a target does not tell `by_user` from `by_agent`, and its unused line names the tools whose logs were read (`from omp, pi logs`). On the dashboard's **Context** page the note under the table shows their logos.
- The logs go back only as far as the tool keeps them. Claude Code deletes transcripts after 30 days by default.
- Pi sessions saved with `--session-dir`, or with a relative or project-level `sessionDir`, are not read: skillshare cannot know those folders.
- A target with no session in the last 30 days shows no usage at all, because "no data" is not "not used". A target none of these tools read, such as Cursor's `~/.cursor/skills`, looks as before.
- A log `analyze` cannot read counts as no data. It never makes the command fail.

In text output a target with unused skills gets one more line, and `--verbose` adds the count to each skill it lists:

```
claude · 16 skills
  Always loaded        ~1,132 tokens
  On-demand max        ~163,826 tokens
  Not used in 30 days  9 skills, ~669 tokens

  Largest descriptions
    browser-agent  ~243 tokens · not used
    code-review    ~37 tokens · 14 uses
```

In the TUI, the selected skill's details gain a **Used** line. In the dashboard, the Context page gains a "Last 30 days" column, a count of unused skills and a "Not used" filter. Select **Last 30 days** to sort by usage count, or **On demand** to sort by body tokens. Select the same header again to switch the sort direction. Skills with no usage data stay last when sorting by usage count.

## Interactive TUI

On a TTY, `analyze` opens an interactive view of one target at a time: skills sorted by token cost on the left, and the token breakdown, lint issues and description of the selected skill on the right. Opening a skill shows its files as written, front matter included, so a lint issue can be checked against the text. The keys are listed at the bottom of the screen. Use `--no-tui` for plain text. [Shared instruction files](#shared-instruction-files) are printed after you close the TUI. It does not show MCP tool definitions; use `--no-tui` or `--json` for those.

### Color Coding

Token consumption levels use dynamic percentile thresholds per target:

| Color | Meaning |
|-------|---------|
| 🔴 Red | P75+ (top 25% consumers) |
| 🟡 Yellow | P25–P75 (middle 50%) |
| 🟢 Green | Below P25 (lowest 25%) |

## Example Output

### Default (--no-tui)

```
claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Add -v for the 10 largest descriptions
```

### Shared instruction files {#shared-instruction-files}

A run without `--filter` also lists the estimated tokens of your [shared `AGENTS.md`](/docs/how-to/daily-tasks/sharing-instructions) files: first every shared file, attached to a target or not, then the ones attached to each target:

```
All shared instruction files
  house     ~412 tokens
  go        ~380 tokens
  notes     ~95 tokens

Shared instruction files
  claude    ~412 tokens
    house   ~412 tokens
    go      ~380 tokens (drift, not in total)
```

A target's total counts only its synced files; the others show their status. In a project, a target that reads `./AGENTS.md` through an import line, a link or its fallback also gets the files put there, and a file put in both counts once. A file whose source cannot be read shows its status and no number. The target's own instruction text, files a shared file imports and rules folders are never counted. With a target argument, only that target's files are listed, even if it has no skills. In global mode, a tool that has no target of its own but reads skills through `universal`, such as Codex, is listed when a shared file is attached to it, but cannot be the target argument.

### MCP tool definitions {#mcp-tool-definitions}

A run over the whole source (no target argument and no `--filter`) also adds the MCP servers' tool definitions, counted per MCP target (the `mcp.targets` Agents such as `claude`, `codex` or `cursor`, which are a separate list from the skill targets):

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K

! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
  1 MCP server not counted yet; run skillshare mcp check --live
```

The counts come from [`mcp check --live`](/docs/reference/commands/mcp#probe-servers-live), which estimates each server's tool names, descriptions and input schemas; `analyze` starts no server. A server no live check has counted is listed as not counted, never as 0. When none has been counted, `analyze` prints `MCP tool definitions have not been counted yet; run skillshare mcp check --live`. Each place is its own group: the global list, and each `mcp.projects` root, whose group also holds the global servers that project does not turn off, since the Agent loads them there too. Tool policies are not applied, so a total is an upper bound. The warning uses [`context_budget.warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget).

### Verbose

```
skillshare analyze --verbose

claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Largest descriptions
    my-big-skill   ~180 tokens
    another-skill  ~120 tokens
    …
```

### Single Target

Passing a target name automatically enables verbose output:

```bash
skillshare analyze claude
```

### Filter by Group

```bash
# See total token cost of all frontend skills
skillshare analyze claude --json --filter frontend

# Pre-populate the search box in TUI
skillshare analyze --filter marketing
```

## Options

| Flag | Description |
|------|-------------|
| `[target]` | Show details for a single target (auto-enables verbose) |
| `--verbose`, `-v` | Show top 10 largest descriptions per target |
| `--no-tui` | Disable interactive TUI, print plain text |
| `--project`, `-p` | Analyze project-level skills (`.skillshare/`) |
| `--global`, `-g` | Analyze global skills (`~/.config/skillshare`) |
| `--filter <text>` | Filter skills by name/path substring |
| `--fail-on <severity>` | Exit 1 when a skill has lint issues at or above `error` or `warning`; skips the TUI |
| `--json` | Output as JSON (for scripting/CI) |
| `--help`, `-h` | Show help |

`--fail-on` checks every skill in the source that `.skillignore` does not disable, including skills that reach no target. With a target argument it checks that target's skills, and `--filter` narrows either set. The plain text output lists the failing issues; with `--json` the output is unchanged and only the exit code differs.

:::tip Auto-detection
If neither `--project` nor `--global` is specified, skillshare auto-detects: if `.skillshare/config.yaml` exists in the current directory, it defaults to project mode; otherwise global mode.
:::

## JSON Output

```bash
skillshare analyze --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "skill_count": 7,
      "always_loaded": {
        "chars": 1448,
        "estimated_tokens": 362
      },
      "on_demand_max": {
        "chars": 88,
        "estimated_tokens": 22
      },
      "skills": [
        {
          "name": "my-skill",
          "description_chars": 180,
          "description_tokens": 45,
          "body_chars": 400,
          "body_tokens": 100,
          "usage": {
            "count": 14,
            "by_user": 2,
            "by_agent": 12,
            "last_used": "2026-11-27T08:13:20Z"
          },
          "lint_issues": [
            {
              "rule": "no-trigger-phrase",
              "severity": "warning",
              "category": "format",
              "message": "Description lacks trigger phrases (e.g. 'Use when...'); agents may not know when to invoke this skill"
            }
          ]
        }
      ],
      "usage": {
        "days": 30,
        "who": true,
        "unused_skills": 3,
        "unused_tokens": 410
      }
    }
  ]
}
```

Skills with no lint issues omit the `lint_issues` field.

`usage` is present only when the target has [usage data](#skill-usage): on the target it sums up the skills not used in the last `days` days and the tokens they always load, and on each skill it gives the number of loads, with `count: 0` for an unused skill. `who` says whether the counts tell `by_user` (you typed the skill's name) from `by_agent` (the tool loaded it); only Claude Code's logs do. `from` lists the tools whose logs were read for a target whose own tool keeps none, such as `universal`. `shared`, on the target and on each skill, names the other targets that counted some of the same loads. A target or skill without `usage` has no data, which is not the same as unused.

A run without `--filter` also adds `instructions`, the [shared instruction files](#shared-instruction-files) attached to each target with their `status`, and, without a target argument, `instruction_files`, every shared file. Either is omitted when empty, and a file whose source cannot be read has no `estimated_tokens`:

```json
"instructions": [
  {
    "name": "claude",
    "estimated_tokens": 412,
    "files": [
      { "name": "house", "estimated_tokens": 412, "status": "synced" },
      { "name": "go", "estimated_tokens": 380, "status": "drift" }
    ]
  }
],
"instruction_files": [
  { "name": "house", "estimated_tokens": 412 },
  { "name": "go", "estimated_tokens": 380 },
  { "name": "notes", "estimated_tokens": 95 }
]
```

A whole-source run also adds an `mcp` object, omitted when no MCP target receives a server:

```json
"mcp": {
  "budget": 30000,
  "groups": [
    {
      "target": "claude", "agent": "claude", "tokens": 6750, "measured": 4,
      "servers": [
        { "name": "github", "tools": 26, "tokens": 3276, "checked": "2026-11-25T08:30:00Z" }
      ]
    }
  ]
}
```

`root` (the `mcp.projects` folder) is set on a project group. A server has `project` when it comes from a project, and `checked` only when a live check counted it; without it, `tokens` is not a count. `tokens` of a group adds up the counted servers, and `measured` is how many that is.

## Project Mode

```bash
skillshare analyze -p                  # Interactive TUI for project skills
skillshare analyze -p --verbose        # Verbose text output
skillshare analyze -p claude           # Single target details
skillshare analyze -p --json           # JSON output
```

## Filtering

Use `--filter` to narrow results to a subset of skills. The filter performs a case-insensitive
substring match on the skill's relative path (which includes the group directory).

For example, if you installed skills with `--into frontend`:
- `--filter frontend` matches all skills in the `frontend/` group
- `--filter react` matches any skill with "react" in its path

In TUI mode, `--filter` pre-populates the filter input. You can also use the `/` key to start filtering interactively.

In JSON mode, the output includes a `filtered_summary` with aggregated token counts:

```json
{
  "filter": "frontend",
  "matched_count": 5,
  "total_count": 50,
  "filtered_summary": {
    "always_loaded": { "chars": 2400, "tokens": 600 },
    "on_demand": { "chars": 8000, "tokens": 2000 },
    "total": { "chars": 10400, "tokens": 2600 }
  },
  "skills": [...]
}
```

For a target with [usage data](#skill-usage), the output also has `usage`, counted over the matched skills only.

The Web UI also shows a dynamic token summary bar when search or filter is active.

## Budget Warnings

When `context_budget` thresholds are configured, `analyze` shows a warning if any target exceeds the budget (`warn_mcp_tool_tokens` for MCP tool definitions). See [sync — Context Cost](/docs/reference/commands/sync#context-cost) for configuration details.

Without `--filter`, the text output (`--no-tui`, or no terminal) also warns when a target's skill listing is over its Agent's own limit, as [`sync` does](/docs/reference/commands/sync#skill-listing-limits), and `--json` lists those targets in `skill_listing`. `analyze` only compares and never writes the Agent's setting. The TUI shows it in the note line above the keys for the target you have open, and the dashboard's **Context** page above that target's totals.

## See Also

- [list](/docs/reference/commands/list) — View installed skills
- [audit](/docs/reference/commands/audit) — Scan skills for security threats
- [tui](/docs/reference/commands/tui) — Toggle interactive TUI on/off
