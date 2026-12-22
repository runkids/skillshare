---
sidebar_position: 3
description: Specification of .skillignore, SKILL.md and agent targets fields, and per-target include/exclude filters that decide which skills reach which targets, with their evaluation order.
---

# Filtering Reference

Complete specification of the three filtering layers that control which skills reach which targets.

:::tip Looking for quick guidance?
See [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) for a scenario-driven guide.
:::

## Overview

| Layer | Scope | Where to set | Syntax | Evaluated at |
|-------|-------|-------------|--------|-------------|
| `.skillignore` | Hides from all targets | Source dir or tracked repo root | [gitignore](https://git-scm.com/docs/gitignore) | Discovery |
| SKILL.md `metadata.targets` | Restricts skills to listed targets | Per skill frontmatter | YAML list | Sync (parsed at discovery) |
| Agent `targets` | Restricts an agent to listed targets | Per agent frontmatter | YAML list | Sync (parsed at discovery) |
| Target include/exclude | Per target, per resource | `config.yaml` or CLI flags | Go [`filepath.Match`](https://pkg.go.dev/path/filepath#Match) glob | Sync |

:::note Sync mode caveat
All three layers only apply to **merge** and **copy** sync modes.
In **symlink** mode the entire source directory is linked as one unit — per-skill filtering has no effect.
:::

## Evaluation order and precedence

A skill must pass **all** layers to reach a target:

1. **`.skillignore`** — evaluated at discovery. Matching skills never enter the sync pipeline.
2. **Target include/exclude** — evaluated at sync (`FilterSkills`). Skills are discovered but skipped for non-matching targets.
3. **SKILL.md `metadata.targets`** — evaluated at sync (`FilterSkillsByTarget`). Skills are restricted to their declared targets.

## .skillignore

**Locations:**
- Source root: `~/.config/skillshare/skills/.skillignore` — applies to all skills
- Tracked repo root: `_team-repo/.skillignore` — applies only within that repo

**Syntax:** Full [gitignore](https://git-scm.com/docs/gitignore) — `*` (single segment), `**` (any depth), `?`, `[abc]`, `!pattern` (negation), `/pattern` (anchored), `pattern/` (directory-only).

**`.skillignore.local`:** Place alongside `.skillignore`. Patterns are appended after the base file — last matching rule wins. Use `!pattern` to un-ignore. Don't commit this file. A pattern without `/` matches that name at any depth, so `!feature-radar` also re-enables `feature-radar/feature-radar`; write `!/feature-radar` to match only the top-level folder. The dashboard shows this file's rules in **Settings → Files** and reports a toggle that it overrides as failed.

**CLI visibility:**

| Command | Output |
|---------|--------|
| `skillshare sync` | Count + skill names |
| `skillshare status --json` | `source.skillignore` object with patterns and ignored list |
| `skillshare doctor` | Pattern count and ignored count |

📖 [File structure reference](/docs/reference/appendix/file-structure#skillignore-optional)

## SKILL.md targets field {#skillmd-targets-field}

**Format:** Top-level or nested under `metadata`:

```yaml
# Preferred
metadata:
  targets: [claude, cursor]

# Legacy fallback
targets: [claude, cursor]
```

**Behavior:** Whitelist — the skill only syncs to the listed targets. Omitting the field means sync to all targets. If both `metadata.targets` and top-level `targets` are present, `metadata.targets` wins.

**Tracked repos:** a skill inside a tracked repo can also have its targets in the source's `.metadata.json` (`target_overrides`, which earlier dashboards wrote) instead of its SKILL.md, so the clone stays clean and `update` keeps working. That setting takes precedence over the skill's `metadata.targets`; an empty list there means every target.

**Dashboard edits:** **Remove the targets limit**, in the Skills page's [target switches](/docs/reference/commands/ui), removes only the `targets` lines of the file's frontmatter (for a skill inside a tracked repo, it sets the override to an empty list instead); the other fields, the line endings, and the body stay as written. A file whose frontmatter cannot be edited that way is refused and left unchanged, for example when other text comes before the frontmatter, when one of its `---` lines is indented or the closing one is missing, when `metadata` is a YAML alias or has non-string keys, when the whole top-level mapping is indented, or when a flow-style `metadata: {...}` writes its target list in a form other than `[a, b]`. Edit `targets` in the file directly in that case.

### Agent-specific variants in tracked repositories

A tracked repository can ship separate instructions for each agent, in either of
two layouts:

```text
# skills/<agent>/<skill-path>, anywhere in the repository
_team/internal/skills/claude/review/SKILL.md
_team/internal/skills/codex/review/SKILL.md

# <agent>/skills/<skill-path>, only at the repository root
_team/claude/skills/review/SKILL.md
_team/codex/skills/review/SKILL.md
```

Skillshare treats the copies as variants of one skill only when at least two
agents ship the same skill path in the same place. A copy that only one agent has
is an ordinary skill. Agent folders can use aliases such as `claude-code`, but two
aliases of one agent count as one agent.

A folder of skills directly below `<agent>/skills/` that is itself named after an agent
or alias, such as `agents`, `pi`, `warp` or `continue`, is read as the `skills/<agent>/` layout.
So `claude/skills/agents/planner` and `codex/skills/agents/planner` stay ordinary
skills that reach every target.

Merge and copy sync give each target its own agent's copy. A target whose agent has
no copy gets none of them. A target with `agent: codex`, such as a second Codex
account, gets the Codex copy. `universal` depends on the layout:

- `<agent>/skills/`: `universal` gets the copy in the repository's own `agents/skills/`
  or `universal/skills/` folder. Only when there is none does it get the copy of an
  agent whose global skills folder is `~/.agents/skills`, such as Codex, Warp or Zed.
  If several of those qualify, it gets none of them and sync warns.
- `skills/<agent>/`: `universal` does not get the Codex copy on its own.

A repository installed under an agent's folder, for example with
`--into claude/skills`, stays with that agent: its ordinary skills sync to `claude`
but not to `codex`. This goes by target name, so a second account's target does not
get them, while targets that share a built-in skills folder with the agent do. If the
repository itself ships variants, its own agent folders decide where those go.
`agy` is now an alias of `antigravity-cli`, so skills in `agy/skills/` in the source,
including repositories installed with `--into agy/skills`, now sync only to Antigravity
CLI and targets that share its built-in skills folder, not to every target.

The repository, complete path before the agent component, and complete path after
it identify one logical skill. Different repositories, prefixes, or suffixes
stay separate. Ignoring one agent's copy does not turn the other into an ordinary
skill. Unknown agent directories and layouts outside tracked repositories keep
ordinary behavior; `shared` and `default` have no inferred fallback meaning.

Source-local target overrides take precedence over nonempty frontmatter targets,
then recognized variant inference, then existing host-style path inference.
An empty source-local override means all targets. Explicit target declarations
keep their existing matching behavior. Ignores and include/exclude filters apply
to physical paths as before. Missing matches select nothing; duplicate canonical
aliases in one group are skipped with a sync warning until filters or overrides
select one.

`status` and dashboard source/repository totals count logical skills. Four files
for two skills appear as `2 skills, 4 variants` in text status. Status JSON adds
`variant_count` beside logical `skill_count`; overview JSON uses `variantCount`,
and the targets API exposes `sourceVariantCount`. Variant counts are physical
enabled file totals, including ordinary skills. Resource lists, operation IDs,
sync totals, and context-cost reports retain physical entries. Source files are
unchanged; existing prefixed copy naming can still rewrite the copy's `name:`.

Full-directory symlink mode exposes every source variant and cannot enforce
this routing. Use merge or copy for agent selection. Targets sharing a destination
directory also cannot keep different selections isolated; existing overlap
diagnostics apply. Sparse checkout is not supported by this recognition.

The first merge or copy sync after upgrading removes the copies it placed in a target
earlier that automatic routing no longer selects for it. A target whose agent has no
copy loses all of them. The CLI and server warn when this happens, including during
dry-run. The source files remain intact.

To restore a copy, add its path in the source to `target_overrides` in the source's
[`.metadata.json`](/docs/reference/appendix/file-structure), then sync again:

```json
"target_overrides": { "_team/claude/skills/review": ["claude", "kiro"] }
```

The list replaces automatic routing for that copy, so name every target that should
get it. An empty list sends it to every target. The targets column shows effective
routing, including inference; it does not imply that the producer declared that field.

**Aliases:** Target names support aliases. `claude` matches a target configured as `claude-code`. See [Supported Targets](/docs/reference/targets/supported-targets).

📖 [Skill format — targets field](/docs/understand/skill-format#targets)

**Agents** support the same whitelist via a top-level `targets` list in the agent's frontmatter. Agents without the field sync to every agent-capable target. See [Agents — Agent File Format](/docs/understand/agents#agent-file-format).

## Target include/exclude filters {#target-includeexclude-filters}

**Set via CLI:**

```bash
# Skills
skillshare target claude --add-include "team-*"
skillshare target cursor --add-exclude "legacy-*"
skillshare target claude --remove-include "team-*"

# Agents
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare target claude --remove-agent-include "team-*"
```

**Stored in:** `config.yaml` under `targets.<name>.include` / `targets.<name>.exclude` for skills, and `targets.<name>.agents.include` / `targets.<name>.agents.exclude` for agents.

**Syntax:** Go [`filepath.Match`](https://pkg.go.dev/path/filepath#Match) glob patterns matched against the flat resource name. Skills use flat skill names (e.g., `_team__frontend__ui`); agents use flat `.md` filenames.

| Supported | Not supported |
|-----------|--------------|
| `*` (any chars) | `**` (recursive) |
| `?` (single char) | `{a,b}` (brace expansion) |
| `[abc]` (char class) | |

**Precedence:** When both `include` and `exclude` are set, `include` is applied first, then `exclude`. A matching resource that hits both is excluded.

**Visual editor:** `skillshare ui` → a target's page → **Edit filters** (**Set filters** when it has none).

📖 [Target command](/docs/reference/commands/target#target-filters-includeexclude) · [Filter behavior examples](/docs/reference/commands/sync#filter-behavior-examples) · [Configuration](/docs/reference/targets/configuration#include--exclude-target-filters)

## See also

- [Filtering Skills](/docs/how-to/daily-tasks/filtering-skills) — scenario-driven how-to guide
