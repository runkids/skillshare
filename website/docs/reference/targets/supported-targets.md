---
sidebar_position: 2
description: The 88 built-in AI CLI targets skillshare detects during init, with their skill paths, aliases and how to check a target path.
---

# Supported Targets

Complete list of AI CLIs that skillshare supports out of the box.

## Overview

skillshare provides **88 built-in targets**, including the shared Universal target. When you run `skillshare init`, it automatically detects and configures any installed tools.

---

## Built-in Targets

These are auto-detected during `skillshare init`:

<div className="target-grid">
  <a className="target-badge" href="#target-adal">AdaL</a>
  <a className="target-badge" href="#target-universal">Universal</a>
  <a className="target-badge" href="#target-amp">Amp</a>
  <a className="target-badge" href="#target-antigravity">Antigravity</a>
  <a className="target-badge" href="#target-antigravity-cli">Antigravity CLI</a>
  <a className="target-badge" href="#target-aiderdesk">AiderDesk</a>
  <a className="target-badge" href="#target-astrbot">AstrBot</a>
  <a className="target-badge" href="#target-augment">Augment</a>
  <a className="target-badge" href="#target-autohand-code">Autohand Code</a>
  <a className="target-badge" href="#target-bob">Bob</a>
  <a className="target-badge" href="#target-claude">Claude</a>
  <a className="target-badge" href="#target-claw">Claw Code</a>
  <a className="target-badge" href="#target-codearts">CodeArts</a>
  <a className="target-badge" href="#target-cline">Cline</a>
  <a className="target-badge" href="#target-codebuddy">CodeBuddy</a>
  <a className="target-badge" href="#target-codestudio">Code Studio</a>
  <a className="target-badge" href="#target-comate">COMATE</a>
  <a className="target-badge" href="#target-codex">Codex</a>
  <a className="target-badge" href="#target-commandcode">Cmd Code</a>
  <a className="target-badge" href="#target-continue">Continue</a>
  <a className="target-badge" href="#target-copilot">Copilot</a>
  <a className="target-badge" href="#target-cortex">Cortex</a>
  <a className="target-badge" href="#target-crow">Crow</a>
  <a className="target-badge" href="#target-crush">Crush</a>
  <a className="target-badge" href="#target-cuga">CUGA</a>
  <a className="target-badge" href="#target-cursor">Cursor</a>
  <a className="target-badge" href="#target-deepagents">Deep Agents</a>
  <a className="target-badge" href="#target-deepseek-harness">DeepSeek Harness</a>
  <a className="target-badge" href="#target-devin">Devin</a>
  <a className="target-badge" href="#target-dexto">Dexto</a>
  <a className="target-badge" href="#target-droid">Droid</a>
  <a className="target-badge" href="#target-firebender">Firebender</a>
  <a className="target-badge" href="#target-forgecode">ForgeCode</a>
  <a className="target-badge" href="#target-freebuff">Freebuff</a>
  <a className="target-badge" href="#target-fx">fx</a>
  <a className="target-badge" href="#target-gemini">Gemini CLI</a>
  <a className="target-badge" href="#target-gitlab-duo">GitLab Duo</a>
  <a className="target-badge" href="#target-goose">Goose</a>
  <a className="target-badge" href="#target-grok">Grok</a>
  <a className="target-badge" href="#target-hermes">Hermes</a>
  <a className="target-badge" href="#target-iflow">iFlow</a>
  <a className="target-badge" href="#target-jazz">Jazz</a>
  <a className="target-badge" href="#target-jcode">JCode</a>
  <a className="target-badge" href="#target-junie">Junie</a>
  <a className="target-badge" href="#target-kilocode">Kilocode</a>
  <a className="target-badge" href="#target-kimchi">Kimchi</a>
  <a className="target-badge" href="#target-kimi">Kimi</a>
  <a className="target-badge" href="#target-kimi-code">Kimi Code</a>
  <a className="target-badge" href="#target-kiro">Kiro</a>
  <a className="target-badge" href="#target-kode">Kode</a>
  <a className="target-badge" href="#target-letta">Letta</a>
  <a className="target-badge" href="#target-lingma">Lingma</a>
  <a className="target-badge" href="#target-mcpjam">MCPJam</a>
  <a className="target-badge" href="#target-minimax-code">MiniMax Code</a>
  <a className="target-badge" href="#target-muse">Muse Code</a>
  <a className="target-badge" href="#target-neovate">Neovate</a>
  <a className="target-badge" href="#target-omp">oh-my-pi</a>
  <a className="target-badge" href="#target-ona">Ona</a>
  <a className="target-badge" href="#target-openclaw">OpenClaw</a>
  <a className="target-badge" href="#target-opencode">OpenCode</a>
  <a className="target-badge" href="#target-openhands">OpenHands</a>
  <a className="target-badge" href="#target-pi">Pi</a>
  <a className="target-badge" href="#target-pi-roam">Pi Roam</a>
  <a className="target-badge" href="#target-pochi">Pochi</a>
  <a className="target-badge" href="#target-posit-assistant">Posit Assistant</a>
  <a className="target-badge" href="#target-purecode">Purecode AI</a>
  <a className="target-badge" href="#target-qoder">Qoder</a>
  <a className="target-badge" href="#target-qoder-cn">Qoder CN</a>
  <a className="target-badge" href="#target-qwen">Qwen</a>
  <a className="target-badge" href="#target-replit">Replit</a>
  <a className="target-badge" href="#target-reasonix">Reasonix</a>
  <a className="target-badge" href="#target-roo">Roo</a>
  <a className="target-badge" href="#target-rovodev">Rovo Dev</a>
  <a className="target-badge" href="#target-tabnine">Tabnine</a>
  <a className="target-badge" href="#target-trae">Trae</a>
  <a className="target-badge" href="#target-trae-cn">Trae CN</a>
  <a className="target-badge" href="#target-vibe">Vibe</a>
  <a className="target-badge" href="#target-verdent">Verdent</a>
  <a className="target-badge" href="#target-warp">Warp</a>
  <a className="target-badge" href="#target-windsurf">Windsurf</a>
  <a className="target-badge" href="#target-witsy">Witsy</a>
  <a className="target-badge" href="#target-workbuddy">WorkBuddy</a>
  <a className="target-badge" href="#target-xcode-claude">Xcode Claude</a>
  <a className="target-badge" href="#target-xcode-codex">Xcode Codex</a>
  <a className="target-badge" href="#target-xum">Xum</a>
  <a className="target-badge" href="#target-zcode">ZCode</a>
  <a className="target-badge" href="#target-zed">Zed</a>
  <a className="target-badge" href="#target-zencoder">Zencoder</a>
</div>

---

## Target Paths

<table>
<thead>
<tr><th>Target</th><th>Global Path</th><th>Project Path</th></tr>
</thead>
<tbody>
<tr id="target-adal"><td>adal</td><td><code>&#126;/.adal/skills</code></td><td><code>.adal/skills</code></td></tr>
<tr id="target-universal"><td>universal</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-amp"><td>amp</td><td><code>&#126;/.config/agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-antigravity"><td>antigravity</td><td><code>&#126;/.gemini/config/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-antigravity-cli"><td>antigravity-cli</td><td><code>&#126;/.gemini/antigravity-cli/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-aiderdesk"><td>aiderdesk</td><td><code>&#126;/.aider-desk/skills</code></td><td><code>.aider-desk/skills</code></td></tr>
<tr id="target-astrbot"><td>astrbot</td><td><code>&#126;/.astrbot/data/skills</code></td><td><code>data/skills</code></td></tr>
<tr id="target-augment"><td>augment</td><td><code>&#126;/.augment/skills</code></td><td><code>.augment/skills</code></td></tr>
<tr id="target-autohand-code"><td>autohand-code</td><td><code>&#126;/.autohand/skills</code></td><td><code>.autohand/skills</code></td></tr>
<tr id="target-bob"><td>bob</td><td><code>&#126;/.bob/skills</code></td><td><code>.bob/skills</code></td></tr>
<tr id="target-claude"><td>claude</td><td><code>&#126;/.claude/skills</code></td><td><code>.claude/skills</code></td></tr>
<tr id="target-claw"><td>claw</td><td><code>&#126;/.claw/skills</code></td><td><code>.claw/skills</code></td></tr>
<tr id="target-codearts"><td>codearts</td><td><code>&#126;/.codeartsdoer/skills</code></td><td><code>.codeartsdoer/skills</code></td></tr>
<tr id="target-cline"><td>cline</td><td><code>&#126;/.cline/skills</code></td><td><code>.cline/skills</code></td></tr>
<tr id="target-codebuddy"><td>codebuddy</td><td><code>&#126;/.codebuddy/skills</code></td><td><code>.codebuddy/skills</code></td></tr>
<tr id="target-codestudio"><td>codestudio</td><td><code>&#126;/.codestudio/skills</code></td><td><code>.codestudio/skills</code></td></tr>
<tr id="target-comate"><td>comate</td><td><code>&#126;/.comate/skills</code></td><td><code>.comate/skills</code></td></tr>
<tr id="target-codex"><td>codex</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-commandcode"><td>commandcode</td><td><code>&#126;/.commandcode/skills</code></td><td><code>.commandcode/skills</code></td></tr>
<tr id="target-continue"><td>continue</td><td><code>&#126;/.continue/skills</code></td><td><code>.continue/skills</code></td></tr>
<tr id="target-cortex"><td>cortex</td><td><code>&#126;/.snowflake/cortex/skills</code></td><td><code>.cortex/skills</code></td></tr>
<tr id="target-copilot"><td>copilot</td><td><code>&#126;/.copilot/skills</code></td><td><code>.github/skills</code></td></tr>
<tr id="target-crow"><td>crow</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-crush"><td>crush</td><td><code>&#126;/.config/crush/skills</code></td><td><code>.crush/skills</code></td></tr>
<tr id="target-cuga"><td>cuga</td><td>—</td><td><code>.cuga/skills</code></td></tr>
<tr id="target-cursor"><td>cursor</td><td><code>&#126;/.cursor/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-deepagents"><td>deepagents</td><td><code>&#126;/.deepagents/agent/skills</code></td><td><code>.deepagents/skills</code></td></tr>
<tr id="target-deepseek-harness"><td>deepseek-harness</td><td><code>&#126;/.dsh/skills</code></td><td><code>.dsh/skills</code></td></tr>
<tr id="target-devin"><td>devin</td><td><code>&#126;/.config/devin/skills</code></td><td><code>.devin/skills</code></td></tr>
<tr id="target-dexto"><td>dexto</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-droid"><td>droid</td><td><code>&#126;/.factory/skills</code></td><td><code>.factory/skills</code></td></tr>
<tr id="target-firebender"><td>firebender</td><td><code>&#126;/.firebender/skills</code></td><td><code>.firebender/skills</code></td></tr>
<tr id="target-forgecode"><td>forgecode</td><td><code>&#126;/.forge/skills</code></td><td><code>.forge/skills</code></td></tr>
<tr id="target-freebuff"><td>freebuff</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-fx"><td>fx</td><td><code>&#126;/.fx/skills</code></td><td><code>.fx/skills</code></td></tr>

<tr id="target-gemini"><td>gemini</td><td><code>&#126;/.gemini/skills</code></td><td><code>.gemini/skills</code></td></tr>
<tr id="target-gitlab-duo"><td>gitlab-duo</td><td><code>&#126;/.gitlab/duo/skills</code></td><td><code>skills</code></td></tr>
<tr id="target-goose"><td>goose</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-grok"><td>grok</td><td><code>&#126;/.grok/skills</code></td><td><code>.grok/skills</code></td></tr>
<tr id="target-hermes"><td>hermes</td><td><code>&#126;/.hermes/skills</code></td><td><code>.hermes/skills</code></td></tr>
<tr id="target-iflow"><td>iflow</td><td><code>&#126;/.iflow/skills</code></td><td><code>.iflow/skills</code></td></tr>
<tr id="target-jazz"><td>jazz</td><td><code>&#126;/.jazz/skills</code></td><td><code>skills</code></td></tr>
<tr id="target-jcode"><td>jcode</td><td><code>&#126;/.jcode/skills</code></td><td><code>.jcode/skills</code></td></tr>
<tr id="target-junie"><td>junie</td><td><code>&#126;/.junie/skills</code></td><td><code>.junie/skills</code></td></tr>
<tr id="target-kilocode"><td>kilocode</td><td><code>&#126;/.kilo/skills</code></td><td><code>.kilo/skills</code></td></tr>
<tr id="target-kimchi"><td>kimchi</td><td><code>&#126;/.config/kimchi/harness/skills</code></td><td><code>.kimchi/skills</code></td></tr>
<tr id="target-kimi"><td>kimi</td><td><code>&#126;/.config/agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-kimi-code"><td>kimi-code</td><td><code>&#126;/.kimi-code/skills</code></td><td><code>.kimi-code/skills</code></td></tr>
<tr id="target-kiro"><td>kiro</td><td><code>&#126;/.kiro/skills</code></td><td><code>.kiro/skills</code></td></tr>
<tr id="target-kode"><td>kode</td><td><code>&#126;/.kode/skills</code></td><td><code>.kode/skills</code></td></tr>
<tr id="target-letta"><td>letta</td><td><code>&#126;/.letta/skills</code></td><td><code>.skills</code></td></tr>
<tr id="target-lingma"><td>lingma</td><td><code>&#126;/.lingma/skills</code></td><td><code>.lingma/skills</code></td></tr>
<tr id="target-mcpjam"><td>mcpjam</td><td><code>&#126;/.mcpjam/skills</code></td><td><code>.mcpjam/skills</code></td></tr>
<tr id="target-minimax-code"><td>minimax-code</td><td><code>&#126;/.minimax/skills</code></td><td><code>.minimax/skills</code></td></tr>
<tr id="target-muse"><td>muse</td><td><code>&#126;/.config/muse/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-neovate"><td>neovate</td><td><code>&#126;/.neovate/skills</code></td><td><code>.neovate/skills</code></td></tr>
<tr id="target-omp"><td>omp</td><td><code>&#126;/.omp/agent/skills</code></td><td><code>.omp/skills</code></td></tr>
<tr id="target-ona"><td>ona</td><td>—</td><td><code>.ona/skills</code></td></tr>
<tr id="target-openclaw"><td>openclaw</td><td><code>&#126;/.openclaw/skills</code></td><td><code>skills</code></td></tr>
<tr id="target-opencode"><td>opencode</td><td><code>&#126;/.config/opencode/skills</code></td><td><code>.opencode/skills</code></td></tr>
<tr id="target-openhands"><td>openhands</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-pi"><td>pi</td><td><code>&#126;/.pi/agent/skills</code></td><td><code>.pi/skills</code></td></tr>
<tr id="target-pi-roam"><td>pi-roam</td><td><code>&#126;/.config/pi/skills</code></td><td><code>.pi/skills</code></td></tr>
<tr id="target-pochi"><td>pochi</td><td><code>&#126;/.pochi/skills</code></td><td><code>.pochi/skills</code></td></tr>
<tr id="target-posit-assistant"><td>posit-assistant</td><td><code>&#126;/.posit/assistant/skills</code></td><td><code>.posit/assistant/skills</code></td></tr>
<tr id="target-purecode"><td>purecode</td><td><code>&#126;/.purecode/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-qoder"><td>qoder</td><td><code>&#126;/.qoder/skills</code></td><td><code>.qoder/skills</code></td></tr>
<tr id="target-qoder-cn"><td>qoder-cn</td><td><code>&#126;/.qoder-cn/skills</code></td><td><code>.qoder/skills</code></td></tr>
<tr id="target-qwen"><td>qwen</td><td><code>&#126;/.qwen/skills</code></td><td><code>.qwen/skills</code></td></tr>
<tr id="target-replit"><td>replit</td><td>—</td><td><code>.agents/skills</code></td></tr>
<tr id="target-reasonix"><td>reasonix</td><td><code>&#126;/.reasonix/skills</code></td><td><code>.reasonix/skills</code></td></tr>
<tr id="target-roo"><td>roo</td><td><code>&#126;/.roo/skills</code></td><td><code>.roo/skills</code></td></tr>
<tr id="target-rovodev"><td>rovodev</td><td><code>&#126;/.rovodev/skills</code></td><td><code>.rovodev/skills</code></td></tr>
<tr id="target-tabnine"><td>tabnine</td><td><code>&#126;/.tabnine/agent/skills</code></td><td><code>.tabnine/agent/skills</code></td></tr>
<tr id="target-trae"><td>trae</td><td><code>&#126;/.trae/skills</code></td><td><code>.trae/skills</code></td></tr>
<tr id="target-trae-cn"><td>trae-cn</td><td><code>&#126;/.trae-cn/skills</code></td><td><code>.trae/skills</code></td></tr>
<tr id="target-vibe"><td>vibe</td><td><code>&#126;/.vibe/skills</code></td><td><code>.vibe/skills</code></td></tr>
<tr id="target-verdent"><td>verdent</td><td><code>&#126;/.verdent/skills</code></td><td><code>.verdent/skills</code></td></tr>
<tr id="target-warp"><td>warp</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-windsurf"><td>windsurf</td><td><code>&#126;/.codeium/windsurf/skills</code></td><td><code>.windsurf/skills</code></td></tr>
<tr id="target-witsy"><td>witsy</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-workbuddy"><td>workbuddy</td><td><code>&#126;/.workbuddy/skills</code></td><td><code>.workbuddy/skills</code></td></tr>
<tr id="target-xcode-claude"><td>xcode-claude</td><td><code>&#126;/Library/Developer/Xcode/CodingAssistant/ClaudeAgentConfig/skills</code></td><td><code>.claude/skills</code></td></tr>
<tr id="target-xcode-codex"><td>xcode-codex</td><td><code>&#126;/Library/Developer/Xcode/CodingAssistant/codex/skills</code></td><td><code>.codex/skills</code></td></tr>
<tr id="target-xum"><td>xum</td><td><code>&#126;/.xum/skills</code></td><td><code>.xum/skills</code></td></tr>
<tr id="target-zcode"><td>zcode</td><td><code>&#126;/.zcode/skills</code></td><td><code>.zcode/skills</code></td></tr>
<tr id="target-zed"><td>zed</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
<tr id="target-zencoder"><td>zencoder</td><td><code>&#126;/.agents/skills</code></td><td><code>.agents/skills</code></td></tr>
</tbody>
</table>

:::info Universal target
The **universal** target (`&#126;/.agents/skills`) is a shared agent directory that multiple AI CLIs can read from. It is auto-detected during `skillshare init` when any other agent is found. In project mode, `amp`, `codex`, `cursor`, `dexto`, `freebuff`, `kimi`, `purecode`, `replit`, `warp`, `witsy`, `zed`, and `zencoder` share the same `.agents/skills` path and are grouped under `universal` automatically.

This is the same path used by the [npx skills CLI](https://github.com/vercel-labs/skills). See [FAQ: Using universal alongside npx skills](/docs/troubleshooting/faq#using-universal-alongside-npx-skills) for coexistence details.
:::

## Pi Roam

[Pi Roam MCP](../commands/mcp.md#pi-roam) · [Pi Roam plugins](../commands/plugin.md#pi-roam) · [Pi Roam hooks](../commands/hooks.md#pi-roam)

Choose `pi-roam` in Targets or Projects. On macOS, Skillshare also detects Pi Roam.app in ~/Applications or /Applications. Pi CLI and Roam share `.pi/skills` in a project. Both can read skills placed there. Global Roam skills stay in `~/.config/pi/skills` even when `PI_CODING_AGENT_DIR` is set. Manage Roam plugins and MCP separately. To share a prompt with Extras, use an existing Markdown file.

```bash
skillshare project add ~/work/shop --target pi-roam --dry-run
skillshare extras init roam-review --file review.md --source ~/dotfiles/prompts --target ~/.config/pi/prompts
```

## Oh My Pi (OMP)

Use `omp` for native skills, [MCP configuration](../commands/mcp.md#omp) and
[code hooks](../commands/hooks.md#omp).
Skills default to `~/.omp/agent/skills` globally or `.omp/skills` in a project.
OMP also reads `~/.agents/skills` globally and `.agents/skills` in a project, the folders `universal` syncs to, and a project's `.claude/skills`, so overlap checks and the usage counts in `analyze` treat it that way. It reads `~/.claude/skills` only when its `skills.enableClaudeUser` setting is on, which it is not by default.
Global skills, `AGENTS.md` and `APPEND_SYSTEM.md` follow `PI_CODING_AGENT_DIR`.
Surrounding whitespace is trimmed; empty or relative values, and ones that start
with `~`, use the canonical default.
A skills path saved in `config.yaml` stays where it is, `~/.omp/agent/skills` included.
If the override matches the `config_dir` of a declared OMP or Pi account (including a
symlink), plain `omp` keeps `~/.omp/agent`, so the account's filters stay independent.
Automatic detection requires `~/.omp` to exist, because Pi shares the same environment
variable.

With `PI_CODING_AGENT_DIR` set and both `pi` and `omp` on, the two targets sync to one
`AGENTS.md` and, unless one has a saved skills path, one skills folder, since both tools
read them there. If their filters,
mode or naming differ, each sync undoes the other and says so. Turn skills off for one
of them, such as `skillshare target pi --skills=false`; both tools then read the skills
the other one syncs. Pi does not read `@import` lines, so shared instructions cannot be
switched to import mode in that `AGENTS.md` while `pi` is on. One already saved keeps
syncing, but Pi sees only the line itself.

Explicit skills paths and account `config_dir` take precedence. OMP scans
one level of `<skill>/SKILL.md` and requires a description; Skillshare's default
flat target naming fits that layout. `oh-my-pi` is a skill-target alias; the MCP
client ID is `omp`.

MCP uses `~/.omp/agent/mcp.json` or `.omp/mcp.json`, not Pi's files. Sync preserves
OMP's enable/disable lists and native server settings. For a named profile,
[declare an account target](./configuration.md#agent-config-dir) with `agent: omp`
and its explicit `config_dir`; automatic profile path selection is separate.

The dashboard's **Extensions** tab lists native, configured, hook and plugin
extension files, their scope, and selection from inspected settings. Selected
does not mean loaded or running. Supported standalone modules can be toggled
through a revision-checked preview and apply; unsupported or uncertain rows
remain read-only. The inventory never imports extension code or migrates
settings. Hooks-owned files link back to Hooks only when Skillshare's ownership
record and file hash match.

[OMP plugin management](../commands/plugin.md#omp) supports marketplace-backed
local/Git sources in native user/project scopes. Named profiles selected by
`OMP_PROFILE` or `PI_PROFILE`, and OMP accounts whose `config_dir` is a profile's
agent directory, use their own plugin store, marketplace registry and cache. See the
same reference for extension editing's verified-version, ownership and native-lock
requirements.

OMP has no project trust prompt. Review code before syncing hooks: a written
extension may execute at the next OMP startup.

## Claw Code, DeepSeek Harness and GitLab Duo

The paths above show defaults. For built-in global paths, skillshare also honors:

- **Claw Code:** `CLAW_CONFIG_HOME` selects `<CLAW_CONFIG_HOME>/skills`; empty or whitespace-only values use the default `~/.claw/skills`. Its project target is `.claw/skills`. Claw Code also scans the project `.agents/skills` root, the shared `.omc/skills`, `.codex/skills`, and `.claude/skills` roots, and `~/.claude/skills/omc-learned`. With `CLAW_CONFIG_HOME` set it still scans the default `~/.claw/skills`; `CODEX_HOME` adds `$CODEX_HOME/skills`, and `CLAUDE_CONFIG_DIR` adds `$CLAUDE_CONFIG_DIR/skills` and `$CLAUDE_CONFIG_DIR/skills/omc-learned`.
- **DeepSeek Harness:** `DSH_HOME` selects `<DSH_HOME>/skills`. Empty or whitespace-only values use the default. The tool also reads `~/.agents/skills` and project `.agents/skills`; its project target stays at `.dsh/skills`. See the [native skill discovery documentation](https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/skill/skill-filesystem/README.md).
- **GitLab Duo:** `GLAB_CONFIG_DIR` selects `<GLAB_CONFIG_DIR>/skills`; otherwise `XDG_CONFIG_HOME` selects `<XDG_CONFIG_HOME>/gitlab/duo/skills`. With neither override, Windows uses `%APPDATA%\GitLab\duo\skills`, while macOS/Linux use `~/.gitlab/duo/skills`. Its project target is `skills`, not `.gitlab/duo/skills`.

GitLab Duo's user-level skills are experimental and require `glab duo cli --enable-global-skills true` or `GITLAB_ENABLE_GLOBAL_SKILLS=true`. It also reads the shared `~/.agents/skills` directory when global skills are enabled. Syncing files alone does not enable discovery. See [GitLab's Agent Skills documentation](https://docs.gitlab.com/user/duo_agent_platform/customize/agent_skills/).

Run skillshare with the same native home overrides as the tool. An explicit skills path in your skillshare configuration remains unchanged; tool-specific configuration and alternative shared roots such as `DSH_AGENTS_HOME` require an explicit target path.

## Crow

Crow reads `~/.agents/skills`, the `universal` folder. In a project it reads `.agents/skills` and the `skills/` folder of every other hidden folder up to the Git root. When `~/.agents/crow` exists, `skillshare init` lists Crow under `universal` so the shared folder syncs once. In a project, use `skillshare target add crow -p`.

## CUGA

CUGA reads `.cuga/skills` only when `[skills] enabled = true` in its `settings.toml`, and only while `[skills] root` keeps its default `cuga`. Syncing files alone does not enable discovery. See [CUGA's configuration guide](https://github.com/cuga-project/cuga-agent/blob/main/docs/readme/configuration-guide.md#agent-skills).

## ForgeCode

ForgeCode keeps its files in `~/.forge`, but uses `~/forge` instead when that folder already exists. skillshare follows the same rule for skills and `AGENTS.md`. skillshare does not follow `FORGE_CONFIG`, which ForgeCode checks first and uses as its folder; if you set it, give the `forgecode` target an explicit skills path, and give a shared `AGENTS.md` extra an explicit path too if you use one.

## Freebuff

The Freebuff CLI also scans `.claude/skills` in your home and project directories. Detection uses `~/.config/manicode` or the absolute path in `FREEBUFF_CONFIG_DIR`. Freebuff silently skips folders whose names differ from the skill’s `name` or contain characters other than lowercase letters, digits and single separating hyphens. For nested skills, use `--target-naming standard` on the target that syncs the shared folder.

Use the canonical name `freebuff` for global initialization and project setup.

```bash
skillshare init --targets freebuff -g
skillshare target add freebuff -p
```

## Hermes

Hermes Agent 0.20.3 and later loads a project's skills from `.hermes/skills` and `.agents/skills` in the folder that holds `.git`, and only after you trust that repository: run `hermes skills trust` in it once. Earlier releases read no project folder. Syncing files alone does not enable discovery, and `hermes skills list` says nothing about skills it skipped. `skillshare doctor -p` warns when the project is not a Git root, or when the Hermes home it reads (`HERMES_HOME`, or `~/.hermes`) does not trust it or has project discovery off. See [Hermes's project-local skills documentation](https://hermesagent.com/docs/user-guide/features/skills).

Because Hermes reads both folders, a project with the `hermes` and `universal` targets hands it every skill twice, and Hermes 1.1.2 then lists neither copy. `skillshare doctor -p` reports the overlap. Keep one of the two: run `skillshare target remove <name> -p` for the other, then delete the skills it left in that target's folder, because removing a target keeps its files. With only the `hermes` target, `sync -p` also clears skills that skillshare left in `.agents/skills`.

## JCode

JCode also reads `~/.agents/skills` globally, and `.agents/skills` and `.claude/skills` in a project, so overlap checks treat it that way. When these folders hold skills with the same name, JCode loads only one of them. skillshare does not follow `JCODE_HOME`, which JCode uses for sandboxed runs. It moves JCode's own folder to `$JCODE_HOME/skills` and the global folder above to `$JCODE_HOME/external/.agents/skills`; if you set it, give the `jcode` target an explicit skills path, and expect overlap checks for JCode to be wrong.

## Muse Code

Muse Code has no project skills folder of its own, so its project target is the shared `.agents/skills`. Muse also reads `~/.agents/skills`, `~/.claude/skills` and `~/.codex/skills` globally, and `.claude/skills` and `.codex/skills` in a project, so overlap checks treat it that way; a Muse preference can turn off the `~/.claude` and `~/.codex` folders. Its skills and agents move with `XDG_CONFIG_HOME`, as its MCP servers do (see [Targets under `~/.config`](#targets-under-config) and [`skillshare mcp`](../commands/mcp.md)); skillshare does not follow `CODEX_HOME` for the Codex folder it scans. For a second Muse home, add a target with `agent: muse` and `config_dir` set to what that Muse reads as `$XDG_CONFIG_HOME/muse` (see [Another account of an Agent](configuration.md#agent-config-dir)); it gets skills, agents, MCP servers and hooks, and plugins when `data_dir` is set to what it reads as `$XDG_DATA_HOME/muse`. Run skillshare from a shell where `XDG_CONFIG_HOME` is not that home's, since the plain `muse` target would move there too. Its hooks are covered in [`skillshare hooks`](../commands/hooks.md#native-destinations); its plugins, in global mode only, are covered in [`skillshare plugin`](../commands/plugin.md). See [Muse Code's extending guide](https://dev.meta.ai/docs/muse-code/extending).

## Xum

Xum was called Mux before 0.28.3. On its first start it moves `~/.mux` to `~/.xum`, and only when `~/.xum` does not exist yet. So while you have `~/.mux` and no `~/.xum`, the `xum` target uses `~/.mux/skills`. A `mux` target you already have keeps working, and a project that lists `mux` keeps its `.mux/skills` folder, which Xum still reads. A path saved in `config.yaml` does not move. After Xum has moved your settings to `~/.xum`, change the `mux` target's skills path to `~/.xum/skills` and run `skillshare sync`.

## Targets under `~/.config` {#targets-under-config}

Some tools move their `~/.config` folder to `$XDG_CONFIG_HOME` when that is set to an absolute path. For these targets skillshare moves the skills, agents, instruction file and scanned folders with it:

| Target | Folder that moves | Platforms |
|--------|-------------------|-----------|
| `crush` | `crush`, `agents` | All |
| `goose` | `goose` | Linux, macOS |
| `kilocode` | `kilo` | All |
| `muse` | `muse` | All |
| `opencode` | `opencode` | All |
| `zed` | `zed` | Linux |

Run skillshare with the same `XDG_CONFIG_HOME` as the tool, and the same folder variables below. skillshare keeps the `~/.config` paths of Amp and Devin, which are not confirmed to move their skills folders, of Kimi and Kimchi, which do not move them, and of Goose's `~/.config/agents/skills`. A skills or agents path in `config.yaml` that is the target's default (under `~/.config`, or a folder in the table below such as `~/.claude/skills`) moves too; any other path stays where you set it. A saved OMP skills path always stays. When `skillshare init`, `target add` or the dashboard adds a target while one of these variables is set, it saves the default rather than the folder the variable gives, so the target keeps following the variable. The next sync links skills in the new folder and leaves the old folder as it is. In symlink mode it first moves skills already in the new folder into the source, with a backup, so every target gets them. Instructions and memory guidance already written in the old folder stay there too; to remove them, open the dashboard without the variable set.

### Each tool's own folder variable {#tool-folder-variables}

Many tools read a variable of their own that names their folder. For a tool above, it goes ahead of `XDG_CONFIG_HOME`. skillshare follows it when it is an absolute path. Goose ignores a relative value, Freebuff and Letta Code refuse one, and the other tools read one from wherever they start, which skillshare cannot know, so give an absolute path:

| Variable | Target | What moves |
|----------|--------|------------|
| `CLAUDE_CONFIG_DIR` | `claude` | Skills, agents, `CLAUDE.md` and rules go to the variable's folder instead of `~/.claude` |
| `CODEX_HOME` | `codex` | `AGENTS.md` and the scanned `~/.codex/skills` go to the variable's folder. Skills stay in `~/.agents/skills`, which Codex still reads |
| `COPILOT_HOME` | `copilot` | Skills, agents and `copilot-instructions.md` go to the variable's folder instead of `~/.copilot` |
| `GROK_HOME` | `grok` | Skills, `AGENTS.md` and rules go to the variable's folder instead of `~/.grok` |
| `HERMES_HOME` | `hermes` | Skills go to the variable's folder instead of `~/.hermes` |
| `KIMI_CODE_HOME` | `kimi-code` | Skills and `AGENTS.md` go to the variable's folder instead of `~/.kimi-code` |
| `CONTINUE_GLOBAL_DIR` | `continue` | Skills go to the variable's folder instead of `~/.continue` |
| `LETTA_CONFIG_DIR` | `letta` | Skills go to the variable's folder instead of `~/.letta` |
| `VIBE_HOME` | `vibe` | Skills and `AGENTS.md` go to the variable's folder instead of `~/.vibe` |
| `OPENCODE_CONFIG_DIR` | `opencode` | Skills, agents and `AGENTS.md` go to the variable's folder instead of `~/.config/opencode` |
| `PI_CODING_AGENT_DIR` | `pi`, `omp` | Skills, `AGENTS.md` and `APPEND_SYSTEM.md` go to the variable's folder instead of `~/.pi/agent` and `~/.omp/agent`. Both tools read this variable, so with both targets on they [share that folder](#oh-my-pi-omp) |
| `KILO_CONFIG_DIR` | `kilocode` | `AGENTS.md` goes to the variable's folder. Skills stay in `~/.kilo/skills`, which Kilo still reads |
| `FREEBUFF_CONFIG_DIR` | `freebuff` | Only the detection directory moves. Skills stay in `~/.agents/skills` |
| `GOOSE_PATH_ROOT` | `goose` | `.goosehints` and the scanned `~/.config/goose/skills` go to `<GOOSE_PATH_ROOT>/config`, on every platform. Skills stay in `~/.agents/skills` |
| `CRUSH_SKILLS_DIR` | `crush` | Skills go to the variable's folder, which may start with `~` or a variable such as `$HOME`. Crush reads no other global skills folder |

Without `CRUSH_SKILLS_DIR`, Crush's `options.global_skills_paths` setting also replaces its default skills folders. skillshare reads it from the config Crush reads wherever it starts: `/etc/crush/crush.json` outside Windows, the global `crush.json` and `crushrc` (in `CRUSH_GLOBAL_CONFIG` when it is set), the `crush.json` in Crush's data folder (`CRUSH_GLOBAL_DATA`, else `XDG_DATA_HOME/crush`, else `~/.local/share/crush`, or `%LOCALAPPDATA%\crush` on Windows), and the scripts in its global `plugins` folder. Skills go to Crush's own skills folder (`~/.config/crush/skills`, or under `XDG_CONFIG_HOME`) when the list includes it, and otherwise to the first folder listed. skillshare does not run `crushrc` or plugins. It reads only their plain top-level `option global-skill-path` lines that come before any line that may `exit` or `return`. It skips every other line, such as one in a condition, loop or function, or one whose folder needs a command or a variable the script sets, and a script it cannot parse; set an explicit `skills` path on the target when such a line sets the folder. A project's own `crush.json`, `crushrc` and plugins apply only where Crush starts, so they do not move the target. When one of them sets the list, add the target's folder to it, or Crush does not read your skills in that project.

When `CLAUDE_CONFIG_DIR`, `CODEX_HOME` or `OPENCODE_CONFIG_DIR` points at the `config_dir` of an [account](configuration.md#agent-config-dir) of that tool, the shell belongs to that account, so the plain `claude`, `codex` or `opencode` target keeps the tool's own folder. `PI_CODING_AGENT_DIR` works the same way: when it points at an account of Pi or OMP, both `pi` and `omp` keep their own folders.

## Aliases

Some targets have alternative names for backward compatibility or convenience:

| Alias | Resolves To | Notes |
|-------|-------------|-------|
| `agents` | `universal` | Legacy name |
| `claude-code` | `claude` | Legacy name |
| `claw-code` | `claw` | Full product name |
| `crow-cli` | `crow` | Full product name |
| `aider-desk` | `aiderdesk` | Hyphenated variant |
| `codearts-agent` | `codearts` | With agent suffix |
| `code-studio` | `codestudio` | Hyphenated variant |
| `command-code` | `commandcode` | Hyphenated variant |
| `devin-terminal` | `devin` | With terminal suffix |
| `deep-agents` | `deepagents` | Hyphenated variant |
| `factory` | `droid` | Brand / config dir name |
| `forge-code` | `forgecode` | Hyphenated variant |
| `codebuff` | `freebuff` | Codebuff |
| `gemini-cli` | `gemini` | With CLI suffix |
| `github-copilot` | `copilot` | Full product name |
| `iflow-cli` | `iflow` | With CLI suffix |
| `kilo` | `kilocode` | Short name |
| `kimi-cli` | `kimi` | With CLI suffix |
| `kiro-cli` | `kiro` | With CLI suffix |
| `mistral-vibe` | `vibe` | Full product name |
| `mux` | `xum` | Former name |
| `oh-my-pi` | `omp` | Full product name |
| `purecode-ai` | `purecode` | Hyphenated variant |
| `qwen-code` | `qwen` | With code suffix |
| `rovo-dev` | `rovodev` | Hyphenated variant |
| `tabnine-cli` | `tabnine` | With CLI suffix |
| `zenflow` | `zencoder` | Full product name |

Use either name when selecting a skill target. These project commands are equivalent.

```bash
skillshare target add -p claude           # canonical
skillshare target add -p claude-code      # alias — same result
```

New targets use the canonical name. An exact name in an existing config takes precedence. MCP client IDs also take precedence, so `factory` selects Factory for MCP and `droid` for skills.

---

## Check Target Path

For any target, run:

```bash
skillshare target <name>
```

---

## Custom Targets

Don't see your AI CLI? Add it manually:

```bash
skillshare target add myapp ~/.myapp/skills
```

See [Adding Custom Targets](./adding-custom-targets.md) for details.

---

## Related

- [Adding Custom Targets](./adding-custom-targets.md) — Add unsupported tools
- [Configuration](./configuration.md) — Config file reference
- [Commands: target](/docs/reference/commands/target) — Target command
