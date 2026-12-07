# Feature Proposal: Skill listing limits per Agent

Tracking issue: [#1212](https://github.com/runkids/skillshare/issues/1212).

## Problem

Agents do not show every skill description to the model. Each Agent has its own listing limit and overflow behavior, and the single `context_budget.warn_always_loaded_tokens` threshold (10 000 tokens for every target) matches none of them:

| Agent | Default listing limit | On overflow | Native setting |
|---|---|---|---|
| Claude Code | 1 % of the context window, 8 000 characters when unknown; skills with `disable-model-invocation: true` are not listed | lists every name, drops the descriptions of the least-used skills, warns only with `--debug` | `skillListingBudgetFraction` in `settings.json` |
| Codex, and the `universal` target, whose `~/.agents/skills` Codex reads as its own folder | 2 % of the context window, 8 000 characters when unknown | shortens descriptions, then omits skills with a warning | `skills.max_context_tokens` in `config.toml` (at most 10 000) |
| VS Code Copilot | 15 000 characters of descriptions while the skill tool is on; skills with `disable-model-invocation: true` are not listed | lists the rest by name only | none |
| Qwen Code | 8 000 characters | cuts descriptions to their first line | none |
| Antigravity | 20 000 tokens shared with MCP tools, subagents and workflows | drops the largest entries, keeps their names | none |
| Copilot CLI | undocumented token limit, skills picked per turn by embedding retrieval | skills over the limit stay invocable by name | `dynamicRetrieval.skills` (on or off only) |
| OpenCode, Gemini CLI | none | not applicable | none |

Sources, checked 2026-12-05: Claude Code [settings reference](https://code.claude.com/docs/en/settings-reference.md) and [skills](https://code.claude.com/docs/en/skills.md); Codex [config reference](https://learn.chatgpt.com/docs/config-file/config-reference) and `codex-rs/ext/skills/src/render.rs`; VS Code `computeAutomaticInstructions.ts`; Qwen Code `environmentContext.ts`; [Antigravity skills](https://antigravity.google/docs/skills); Copilot CLI changelog and [configuration directory reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference); [OpenCode skills](https://opencode.ai/docs/skills/); Gemini CLI `docs/cli/skills.md`.

The 8 000-character fallbacks, checked 2026-12-06: Claude Code documents it under `SLASH_COMMAND_TOOL_CHAR_BUDGET` in its [environment variables](https://code.claude.com/docs/en/env-vars) ("The budget scales dynamically at 1% of the context window, with a fallback of 8,000 characters"), and Codex defines `DEFAULT_SKILL_METADATA_CHAR_BUDGET: usize = 8_000` in [`render.rs` at 75ed70f](https://github.com/openai/codex/blob/75ed70fb8c90b118e8c910a5a5561a5d4013dbf0/codex-rs/ext/skills/src/render.rs#L23). Claude Code's [skills page](https://code.claude.com/docs/en/skills#control-who-invokes-a-skill) lists `disable-model-invocation: true` as "Description not in context". The comparison assumes a known window, so the fallbacks only document what the Agents do without one.

Measured with 70 skills synced to `claude`, `copilot` and `opencode` (skillshare 0.37.1, Claude Code 2.1.335): `skillshare analyze` reports 25 414 description characters (about 6 330 tokens) per target. That is below the 10 000-token warning, so `sync` and `analyze` stay silent, while Claude Code lists 13 of the 70 skills by name only. The user cannot see which Agent loses which descriptions.

## Proposed Solution

Two parts. Part 1 only reads and is useful alone.

1. **Compare each target with its own Agent's limit.** Keep the documented default listing limit of each built-in Agent (unit, value, overflow behavior, source version) beside the existing Agent definitions. `sync`, `analyze --json` and the Context page compare a target's description total with that limit and name the effect, for example `claude: descriptions exceed Claude Code's listing budget (~2 000 tokens at a 200k window); the least-used skills are listed by name only`. Agents without a documented limit keep the generic `context_budget` threshold. The `universal` target writes the folder Codex reads as its own, so it gets Codex's limit and setting, and a folder that two targets of one Agent share is compared once. Skills an Agent leaves out of its listing, such as skills with `disable-model-invocation: true` in Claude Code and VS Code, do not count. When several programs read one target's folder, the data names whose limit it is: the `copilot` target is compared with VS Code's limit and the warning says so, while Copilot CLI, which picks skills per turn and documents no limit, is named as such instead of being warned. When the limit is shared, as Antigravity's is with MCP tools, subagents and workflows, the comparison adds the MCP tool definitions the last `mcp check --live` counted for the target and names its servers no live check has counted yet. Subagents and workflows have no count and stay out of the comparison. A per-target value sets the limit to compare with, and part 2 writes it; a value already in the Agent's setting is read and compared as it is:

   ```yaml
   targets:
     claude:
       skills:
         listing_budget: 0.02   # in the Agent's own unit: Claude Code's skillListingBudgetFraction
   ```

2. **Optionally write the Agent's native listing setting.** When `listing_budget` is set and the Agent documents a setting for it (today Claude Code and Codex), a global `sync` writes that single key into the Agent's native configuration, with the ownership record, conflict report and removal that the per-Agent MCP fields of #579 use. As `internal/mcp/write.go` does, each write first keeps a backup of the value it replaces and records a pending journal, so the next `sync` finishes a write that was interrupted, and holds a lock so two syncs never write at once. `sync` compares after it writes, and `--dry-run` with the value it would write. A value set outside skillshare, and two targets that want different values for one key, such as `codex` and `universal`, are reported as a conflict and left in place, and the comparison uses the value the Agent keeps. Agents without such a setting only get the comparison. Each Agent's entry names its key and unit, so supporting another Agent is one entry. Setting `listing_budget` from the dashboard's Targets page is a later step, which the maintainer takes on.

No new dependency. Likely areas: the Agent definitions, `config.TargetConfig` (`skills.listing_budget`), the sync and analyze budget warnings, the Context page, the native writers already used for hooks and MCP fields, documentation and tests.

## Alternatives Considered

- **Per-target thresholds in `context_budget`** (the per-target percentages #150 deferred): limits differ in unit (share of the window, characters, shared tokens) and overflow behavior, so a token threshold per target still needs the Agent's data to be right.
- **Shorter descriptions only** (#1173 lints long ones): helps, but the listing overflows again as the library grows, and the user cannot tell when.
- **A generic passthrough of native keys**: broader than needed. This proposal enumerates one verified key per Agent, as #579 does for MCP fields.
- **Per-skill hiding** (Claude Code `skillOverrides`, Codex `[[skills.config]]`, Copilot `disabledSkills`, Gemini `skills.disabled`): skillshare already selects skills per target with `include` and `exclude`, so this proposal leaves that layer alone.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines): #1214 changes about 80 files and adds about 4 700 lines, most of them tests and documentation in five locales.

## Decisions

In #1212 both parts were accepted, on three conditions: the native write keeps a backup and a pending journal as `internal/mcp/write.go` does, `universal` gets Codex's limit, and the 8 000-character fallback cites its source. All three are in the text above. Setting `skills.listing_budget` from the dashboard's Targets page comes later, from the maintainer. The open questions of the first draft were answered there and in #1214:

1. The per-target value is a key under `skills` (`skills.listing_budget`), since it is per target and `context_budget` stays the generic threshold.
2. The per-Agent limit data lives in `internal/config/targets.yaml`, with the source next to each entry.
3. Writing one verified key per Agent, owned like the MCP fields of #579, is acceptable. Part 2 never overwrites a value someone else set; it reports it.
4. As #1214 implements it, the comparison assumes a 200k window. The warning names Claude Code's 1 %, and Codex's 2 % is compared as the 4 000 tokens it gives there, in the unit of Codex's setting.
5. Claude Code documents its budget in characters. #1214 compares it in estimated tokens of about four characters each, which agree for ASCII text and count other scripts higher.
