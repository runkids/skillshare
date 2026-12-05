# Feature Proposal: Skill listing limits per Agent

Tracking issue: [#1212](https://github.com/runkids/skillshare/issues/1212).

## Problem

Agents do not show every skill description to the model. Each Agent has its own listing limit and overflow behavior, and the single `context_budget.warn_always_loaded_tokens` threshold (10 000 tokens for every target) matches none of them:

| Agent | Default listing limit | On overflow | Native setting |
|---|---|---|---|
| Claude Code | 1 % of the context window, 8 000 characters when unknown | lists every name, drops the descriptions of the least-used skills, warns only with `--debug` | `skillListingBudgetFraction` in `settings.json` |
| Codex | 2 % of the context window, 8 000 characters when unknown | shortens descriptions, then omits skills with a warning | `skills.max_context_tokens` in `config.toml` (at most 10 000) |
| VS Code Copilot | 15 000 characters of descriptions while the skill tool is on | lists the rest by name only | none |
| Qwen Code | 8 000 characters | cuts descriptions to their first line | none |
| Antigravity | 20 000 tokens shared with MCP tools, subagents and workflows | drops the largest entries, keeps their names | none |
| Copilot CLI | undocumented token limit, skills picked per turn by embedding retrieval | skills over the limit stay invocable by name | `dynamicRetrieval.skills` (on or off only) |
| OpenCode, Gemini CLI | none | not applicable | none |

Sources, checked 2026-12-05: Claude Code [settings reference](https://code.claude.com/docs/en/settings-reference.md) and [skills](https://code.claude.com/docs/en/skills.md); Codex [config reference](https://learn.chatgpt.com/docs/config-file/config-reference) and `codex-rs/ext/skills/src/render.rs`; VS Code `computeAutomaticInstructions.ts`; Qwen Code `environmentContext.ts`; [Antigravity skills](https://antigravity.google/docs/skills); Copilot CLI changelog and [configuration directory reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference); [OpenCode skills](https://opencode.ai/docs/skills/); Gemini CLI `docs/cli/skills.md`.

Measured with 70 skills synced to `claude`, `copilot` and `opencode` (skillshare 0.37.1, Claude Code 2.1.335): `skillshare analyze` reports 25 414 description characters (about 6 330 tokens) per target. That is below the 10 000-token warning, so `sync` and `analyze` stay silent, while Claude Code lists 13 of the 70 skills by name only. The user cannot see which Agent loses which descriptions.

## Proposed Solution

Two parts. Part 1 only reads and is useful alone.

1. **Compare each target with its own Agent's limit.** Keep the documented default listing limit of each built-in Agent (unit, value, overflow behavior, source version) beside the existing Agent definitions. `sync`, `analyze --json` and the Context page compare a target's description total with that limit and name the effect, for example `claude: descriptions exceed Claude Code's listing budget (~2 000 tokens at a 200k window); the least-used skills are listed by name only`. Agents without a documented limit keep the generic `context_budget` threshold. When several programs read one target's folder, the data names whose limit it is: the `copilot` target is compared with VS Code's limit and the warning says so, while Copilot CLI, which picks skills per turn and documents no limit, is named as such instead of being warned. When the limit is shared, as Antigravity's is with MCP tools, subagents and workflows, the comparison adds the MCP tool definitions the last `mcp check --live` counted for the target and names its servers no live check has counted yet. Subagents and workflows have no count and stay out of the comparison. A per-target value records a limit the user already changed in the Agent:

   ```yaml
   targets:
     claude:
       skills:
         listing_budget: 0.02   # in the Agent's own unit: Claude Code's skillListingBudgetFraction
   ```

2. **Optionally write the Agent's native listing setting.** When `listing_budget` is set and the Agent documents a setting for it (today Claude Code and Codex), `sync` writes that single key into the Agent's native configuration, with the ownership record, conflict report and removal that the per-Agent MCP fields of #579 use. Agents without such a setting only get the comparison. Each Agent's entry names its key and unit, so supporting another Agent is one entry.

No new dependency. Likely areas: the Agent definitions, `config.TargetConfig` (`skills.listing_budget`), the sync and analyze budget warnings, the Context page, the native writers already used for hooks and MCP fields, documentation and tests.

## Alternatives Considered

- **Per-target thresholds in `context_budget`** (the per-target percentages #150 deferred): limits differ in unit (share of the window, characters, shared tokens) and overflow behavior, so a token threshold per target still needs the Agent's data to be right.
- **Shorter descriptions only** (#1173 lints long ones): helps, but the listing overflows again as the library grows, and the user cannot tell when.
- **A generic passthrough of native keys**: broader than needed. This proposal enumerates one verified key per Agent, as #579 does for MCP fields.
- **Per-skill hiding** (Claude Code `skillOverrides`, Codex `[[skills.config]]`, Copilot `disabledSkills`, Gemini `skills.disabled`): skillshare already selects skills per target with `include` and `exclude`, so this proposal leaves that layer alone.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [x] Medium (3-10 files, 200-500 lines), part 1 alone. Part 2 adds a similar amount.
- [ ] Large (10+ files, 500+ lines)

## Open Questions

1. Should the per-target value live under `skills` or as a per-target override in `context_budget`?
2. Where should the per-Agent limit data live so a change in an Agent's limit stays one reviewable edit?
3. Is part 2 acceptable after #284, or should skillshare only compare and warn?
4. Claude Code's budget depends on the model's context window. Should the comparison assume the common 200k window, or report the range for known windows?
