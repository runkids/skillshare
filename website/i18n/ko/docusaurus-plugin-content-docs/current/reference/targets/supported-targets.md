---
sidebar_position: 2
---

# Supported Targets

skillshare가 기본적으로 지원하는 AI CLI 전체 목록입니다.

## Overview

skillshare는 공유 Universal target을 포함해 **88개의 내장 target**을 제공합니다. `skillshare init`을 실행하면 설치된 도구를 자동으로 감지하고 설정합니다.

---

## Built-in Targets

`skillshare init` 중에 자동 감지되는 도구들입니다.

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
**universal** target (`&#126;/.agents/skills`)은 여러 AI CLI가 함께 읽을 수 있는 공유 agent 디렉터리입니다. 다른 agent가 하나라도 발견되면 `skillshare init` 중에 자동 감지됩니다. Project mode에서는 `amp`, `codex`, `cursor`, `dexto`, `freebuff`, `kimi`, `purecode`, `replit`, `warp`, `witsy`, `zed`, `zencoder`가 동일한 `.agents/skills` 경로를 공유하며 자동으로 `universal` 아래에 그룹화됩니다.

이는 [npx skills CLI](https://github.com/vercel-labs/skills)가 사용하는 것과 동일한 경로입니다. 공존 방법에 대한 자세한 내용은 [FAQ: Using universal alongside npx skills](/docs/troubleshooting/faq#using-universal-alongside-npx-skills)를 참고하세요.
:::

## Pi Roam

[Pi Roam MCP](../commands/mcp.md#pi-roam) · [Pi Roam plugins](../commands/plugin.md#pi-roam) · [Pi Roam hooks](../commands/hooks.md#pi-roam)

대상 또는 프로젝트에서 `pi-roam`을 선택하세요. macOS에서는 ~/Applications 및 /Applications의 Pi Roam.app도 감지합니다. Pi CLI와 Roam은 프로젝트의 `.pi/skills`를 공유하며 둘 다 그 안의 스킬을 읽을 수 있습니다. `PI_CODING_AGENT_DIR`을 설정해도 Roam 전역 스킬은 `~/.config/pi/skills`에 유지됩니다. Roam 플러그인과 MCP는 별도로 관리하세요. 다음은 Extras로 기존 Markdown 프롬프트를 공유하는 예입니다.

```bash
skillshare project add ~/work/shop --target pi-roam --dry-run
skillshare extras init roam-review --file review.md --source ~/dotfiles/prompts --target ~/.config/pi/prompts
```

## Oh My Pi (OMP)

네이티브 skills, [MCP 구성](../commands/mcp.md#omp), [code hooks](../commands/hooks.md#omp)에는 `omp`를 사용하세요.
Skill의 기본 경로는 global에서는 `~/.omp/agent/skills`, project에서는 `.omp/skills`입니다.
OMP는 global의 `~/.agents/skills`와 project의 `.agents/skills`(`universal`이 동기화하는 폴더), 그리고 project의 `.claude/skills`도 읽으므로, 중복 검사와 `analyze`의 사용 횟수는 이를 전제로 처리합니다. `~/.claude/skills`는 `skills.enableClaudeUser` 설정이 켜져 있을 때만 읽으며, 기본값은 꺼져 있습니다.
global skills, `AGENTS.md`, `APPEND_SYSTEM.md`는 `PI_CODING_AGENT_DIR`을 따릅니다.
앞뒤 공백을 제거하며, 빈 값, 상대 경로, `~`로 시작하는 값은 표준 기본 경로를 사용합니다.
`config.yaml`에 저장된 skill 경로는 `~/.omp/agent/skills`를 포함해 그대로 유지됩니다.
변수 값이 선언된 OMP 또는 Pi 계정의
`config_dir`과 일치하면(심볼릭 링크 포함) 일반 `omp`는 `~/.omp/agent`를 유지하여
계정 필터가 독립적으로 적용됩니다. Pi도 같은 변수를 사용하므로 OMP 자동 감지에는 `~/.omp`가 필요합니다.

`PI_CODING_AGENT_DIR`이 설정되어 있고 `pi`와 `omp`가 모두 켜져 있으면, 두 도구 모두 그곳에서 읽으므로
두 target은 하나의 `AGENTS.md`로, 그리고 저장된 skill 경로가 없는 한 하나의 skills 폴더로 sync합니다. 필터, 모드, naming이 서로 다르면
sync할 때마다 상대의 결과를 되돌리며, 이를 알려 줍니다. `skillshare target pi --skills=false`처럼
둘 중 하나의 skills를 끄면, 두 도구 모두 다른 쪽이 sync하는 skills를 읽습니다. Pi는 `@import` 줄을 읽지 않으므로, `pi`가 켜져 있는 동안에는
그 `AGENTS.md`의 공유 지침을 import 모드로 바꿀 수 없습니다. 이미 저장된 것은 계속 sync되지만,
Pi에는 그 줄 자체만 보입니다.

명시적 skill 경로와 계정의
`config_dir`이 우선합니다. OMP는
`<skill>/SKILL.md`를 한 수준만 스캔하며 description을 요구합니다. Skillshare의 기본
flat target naming은 이 구조에 맞습니다. `oh-my-pi`는 skill target alias이고, MCP
client ID는 `omp`입니다.

MCP는 Pi의 파일이 아니라 `~/.omp/agent/mcp.json` 또는 `.omp/mcp.json`을 사용합니다. sync는
OMP의 enable/disable 목록과 네이티브 서버 설정을 보존합니다. named profile에는
`agent: omp`와 명시적인 `config_dir`로 [계정 target을 선언](./configuration.md#agent-config-dir)하세요.
자동 profile 경로 선택은 별개입니다.

대시보드의 **Extensions** 탭은 네이티브, 구성된, hook, plugin extension 파일과 그 scope,
검사한 설정에서 읽은 선택 상태를 나열합니다. 선택되었다고 해서 로드되었거나 실행 중이라는 뜻은 아닙니다.
지원되는 독립형 모듈은 revision을 확인하는 미리보기와 적용으로 켜고 끌 수 있으며, 지원되지 않거나
불확실한 행은 읽기 전용으로 남습니다. inventory는 extension 코드를 import하거나 설정을 migrate하지 않습니다.
Hooks 소유 파일은 Skillshare의 소유권 기록과 파일 해시가 일치할 때만 Hooks로 다시 연결됩니다.

[OMP plugin 관리](../commands/plugin.md#omp)는 네이티브 user/project scope에서 marketplace 기반
로컬/Git source를 지원합니다. `OMP_PROFILE` 또는 `PI_PROFILE`로 선택한 이름 있는 profile과,
`config_dir`이 profile의 agent 디렉터리인 OMP 계정은 각자의 plugin store, marketplace registry,
cache를 사용합니다. extension 편집에 필요한 검증된 버전, 소유권, 네이티브 lock 요구 사항은 같은 레퍼런스를 참고하세요.

OMP에는 project trust 확인이 없습니다. hooks를 sync하기 전에 코드를 검토하세요. 작성된
extension은 다음 OMP 시작 시 실행될 수 있습니다.

## Claw Code, DeepSeek Harness 및 GitLab Duo

위 경로는 기본값입니다. 내장 global 경로에 대해 skillshare는 다음도 따릅니다:

- **Claw Code:** `CLAW_CONFIG_HOME`은 `<CLAW_CONFIG_HOME>/skills`를 선택합니다. 비어 있거나 공백만 있는 값은 기본값인 `~/.claw/skills`를 사용합니다. project target은 `.claw/skills`입니다. Claw Code는 프로젝트의 `.agents/skills`와 공유 `.omc/skills`, `.codex/skills`, `.claude/skills` 경로와 `~/.claude/skills/omc-learned`도 읽습니다. `CLAW_CONFIG_HOME`을 설정해도 기본 `~/.claw/skills`는 계속 검색합니다. `CODEX_HOME`은 `$CODEX_HOME/skills`를, `CLAUDE_CONFIG_DIR`은 `$CLAUDE_CONFIG_DIR/skills`와 `$CLAUDE_CONFIG_DIR/skills/omc-learned`를 추가합니다.
- **DeepSeek Harness:** `DSH_HOME`은 `<DSH_HOME>/skills`를 선택합니다. 비어 있거나 공백만 있는 값은 기본값을 사용합니다. 이 도구는 `~/.agents/skills`와 project의 `.agents/skills`도 읽으며, project target은 `.dsh/skills`로 유지됩니다. [네이티브 skill discovery 문서](https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/skill/skill-filesystem/README.md)를 참고하세요.
- **GitLab Duo:** `GLAB_CONFIG_DIR`은 `<GLAB_CONFIG_DIR>/skills`를 선택하고, 없으면 `XDG_CONFIG_HOME`이 `<XDG_CONFIG_HOME>/gitlab/duo/skills`를 선택합니다. 둘 다 없으면 Windows는 `%APPDATA%\GitLab\duo\skills`, macOS/Linux는 `~/.gitlab/duo/skills`를 사용합니다. project target은 `.gitlab/duo/skills`가 아니라 `skills`입니다.

GitLab Duo의 사용자 수준 skill은 실험적 기능이며 `glab duo cli --enable-global-skills true` 또는 `GITLAB_ENABLE_GLOBAL_SKILLS=true`가 필요합니다. global skill이 활성화되면 공유 `~/.agents/skills` 디렉터리도 읽습니다. 파일을 sync하는 것만으로는 discovery가 활성화되지 않습니다. [GitLab의 Agent Skills 문서](https://docs.gitlab.com/user/duo_agent_platform/customize/agent_skills/)를 참고하세요.

도구와 같은 네이티브 home override로 skillshare를 실행하세요. skillshare 구성에 명시한 skills 경로는 그대로 유지됩니다. 도구별 구성과 `DSH_AGENTS_HOME` 같은 대체 공유 루트에는 명시적인 target 경로가 필요합니다.

## Crow

Crow는 `universal` 폴더인 `~/.agents/skills`를 읽습니다. 프로젝트에서는 `.agents/skills`와 함께 Git 루트까지 있는 다른 숨김 폴더의 `skills/`도 읽습니다. `~/.agents/crow`가 있으면 `skillshare init`은 Crow를 `universal` 아래에 표시해 공유 폴더를 한 번만 동기화합니다. 프로젝트에서는 `skillshare target add crow -p`를 사용하세요.

## CUGA

CUGA는 `settings.toml`에서 `[skills] enabled = true`이고 `[skills] root`가 기본값 `cuga`일 때만 `.cuga/skills`를 읽습니다. 파일을 sync하는 것만으로는 discovery가 활성화되지 않습니다. [CUGA 설정 가이드](https://github.com/cuga-project/cuga-agent/blob/main/docs/readme/configuration-guide.md#agent-skills)를 참고하세요.

## ForgeCode

ForgeCode는 파일을 `~/.forge`에 두지만, `~/forge` 폴더가 이미 있으면 그 폴더를 대신 사용합니다. skillshare도 skills와 `AGENTS.md`에 같은 규칙을 따릅니다. skillshare는 ForgeCode가 가장 먼저 확인해 자신의 폴더로 사용하는 `FORGE_CONFIG`를 따르지 않습니다. 이 값을 설정했다면 `forgecode` target에 skills 경로를 직접 지정하고, 공유 `AGENTS.md` extra를 사용한다면 그 경로도 직접 지정하세요.

## Freebuff

Freebuff CLI는 홈과 프로젝트의 `.claude/skills`도 검색합니다. 감지에는 `~/.config/manicode` 또는 `FREEBUFF_CONFIG_DIR`의 절대 경로를 사용합니다. 폴더 이름이 skill의 `name`과 다르거나 영문 소문자, 숫자, 구분용 단일 하이픈 이외의 문자가 있으면 경고 없이 건너뜁니다. 중첩된 skill은 공유 폴더를 동기화하는 target에 `--target-naming standard`를 설정하세요.

전역 초기화와 프로젝트 설정에는 정식 이름 `freebuff`를 사용하세요.

```bash
skillshare init --targets freebuff -g
skillshare target add freebuff -p
```

## Hermes

Hermes Agent 0.20.3 이상은 `.git`이 있는 폴더의 `.hermes/skills`와 `.agents/skills`에서 project의 skills를 불러오며, 해당 저장소를 신뢰한 뒤에만 불러옵니다. 그 저장소에서 `hermes skills trust`를 한 번 실행하세요. 이전 버전은 project 폴더를 읽지 않습니다. 파일을 동기화하는 것만으로는 검색이 켜지지 않으며, `hermes skills list`는 건너뛴 skill에 대해 아무것도 알려 주지 않습니다. `skillshare doctor -p`는 project가 Git 루트가 아니거나, 읽어 들이는 Hermes 홈(`HERMES_HOME` 또는 `~/.hermes`)에서 project를 신뢰하지 않거나 project 검색이 꺼져 있으면 경고합니다. [Hermes의 project-local skills 문서](https://hermesagent.com/docs/user-guide/features/skills)를 참고하세요.

Hermes는 두 폴더를 모두 읽으므로, `hermes`와 `universal` target이 있는 project는 모든 skill을 두 번 전달하며, 이때 Hermes 1.1.2는 두 사본 중 어느 것도 목록에 표시하지 않습니다. 이 중복은 `skillshare doctor -p`가 알려 줍니다. 두 target 중 하나만 유지하세요. 다른 하나에는 `skillshare target remove <name> -p`를 실행한 다음, 그 target의 폴더에 남은 skills를 삭제하세요. target을 제거해도 파일은 남기 때문입니다. `hermes` target만 있으면 `sync -p`가 skillshare가 `.agents/skills`에 남긴 skills도 정리합니다.

## JCode

JCode는 global의 `~/.agents/skills`, project의 `.agents/skills`와 `.claude/skills`도 읽으므로, 중복 검사는 이를 전제로 처리합니다. 이 폴더들에 같은 이름의 skill이 있으면 JCode는 그중 하나만 불러옵니다. skillshare는 JCode가 샌드박스 실행에 쓰는 `JCODE_HOME`을 따르지 않습니다. 이 변수는 JCode 자신의 폴더를 `$JCODE_HOME/skills`로, 위의 global 폴더를 `$JCODE_HOME/external/.agents/skills`로 옮깁니다. 이 값을 설정했다면 `jcode` target에 skills 경로를 직접 지정하세요. 이 경우 JCode의 중복 검사는 정확하지 않습니다.

## Muse Code

Muse Code에는 자체 project skills 폴더가 없으므로, project target은 공유 `.agents/skills`입니다. Muse는 global의 `~/.agents/skills`, `~/.claude/skills`, `~/.codex/skills`와 project의 `.claude/skills`, `.codex/skills`도 읽으므로, 중복 검사는 이를 전제로 처리합니다. Muse 설정으로 `~/.claude`와 `~/.codex` 폴더를 끌 수 있습니다. Muse의 skills와 agents는 MCP 서버와 마찬가지로 `XDG_CONFIG_HOME`을 따라 이동합니다([`~/.config` 아래의 Target](#targets-under-config)과 [`skillshare mcp`](../commands/mcp.md) 참고). skillshare는 Muse가 검색하는 Codex 폴더에 대해서는 `CODEX_HOME`을 따르지 않습니다. 두 번째 Muse 홈을 쓰려면 `agent: muse`와, 그 Muse가 `$XDG_CONFIG_HOME/muse`로 읽는 디렉터리를 가리키는 `config_dir`로 target을 추가하세요([Agent의 다른 계정](configuration.md#agent-config-dir) 참고). 이 계정에서는 skills, agents, MCP 서버, hooks를 사용할 수 있고, `data_dir`를 그 Muse가 `$XDG_DATA_HOME/muse`로 읽는 폴더로 설정하면 plugin도 사용할 수 있습니다. 일반 `muse` target도 그 홈으로 옮겨 가므로, `XDG_CONFIG_HOME`이 그 홈의 것이 아닌 shell에서 skillshare를 실행하세요. Muse hooks는 [`skillshare hooks`](../commands/hooks.md#native-destinations)에서 다룹니다. Muse plugins는 global mode에 한해 [`skillshare plugin`](../commands/plugin.md)에서 다룹니다. [Muse Code 확장 가이드](https://dev.meta.ai/docs/muse-code/extending)를 참고하세요.

## Xum

Xum은 0.28.3 이전에는 Mux라는 이름이었습니다. 처음 시작할 때 `~/.mux`를 `~/.xum`으로 옮기지만, `~/.xum`이 아직 없을 때만 옮깁니다. 그래서 `~/.mux`만 있고 `~/.xum`이 없는 동안 `xum` target은 `~/.mux/skills`를 사용합니다. 이미 있는 `mux` target은 그대로 작동하며, `mux`를 지정한 프로젝트도 Xum이 계속 읽는 `.mux/skills` 폴더를 그대로 사용합니다. `config.yaml`에 저장된 경로는 이동하지 않습니다. Xum이 설정을 `~/.xum`으로 옮긴 뒤에는 `mux` target의 skills 경로를 `~/.xum/skills`로 바꾸고 `skillshare sync`를 실행하세요.

## `~/.config` 아래의 Target {#targets-under-config}

일부 도구는 `$XDG_CONFIG_HOME`이 절대 경로로 설정되어 있으면 `~/.config` 폴더를 그 위치로 옮깁니다. 이러한 target의 경우 skillshare도 skills, agents, 지침 파일, 검색 대상 폴더를 함께 옮깁니다.

| Target | 이동하는 폴더 | 플랫폼 |
|--------|-------------------|-----------|
| `crush` | `crush`, `agents` | 전체 |
| `goose` | `goose` | Linux, macOS |
| `kilocode` | `kilo` | 전체 |
| `muse` | `muse` | 전체 |
| `opencode` | `opencode` | 전체 |
| `zed` | `zed` | Linux |

skillshare를 도구와 같은 `XDG_CONFIG_HOME`, 그리고 아래의 같은 폴더 변수로 실행하세요. skillshare는 skills 폴더가 이동하는지 확인되지 않은 Amp와 Devin, 이동하지 않는 Kimi와 Kimchi, 그리고 Goose의 `~/.config/agents/skills`는 `~/.config` 경로를 그대로 둡니다. `config.yaml`의 skills 또는 agents 경로가 target의 기본 경로(`~/.config` 아래, 또는 `~/.claude/skills`처럼 아래 표에 있는 폴더)라면 그것도 함께 이동합니다. 그 밖의 경로는 설정한 그대로 유지됩니다. 저장된 OMP skills 경로는 항상 그대로 유지됩니다. 이 변수 중 하나가 설정된 상태에서 `skillshare init`, `target add` 또는 대시보드가 target을 추가하면, 변수가 가리키는 폴더 대신 기본 경로를 저장하므로 target은 계속 그 변수를 따릅니다. 다음 sync에서 새 폴더에 skills를 연결하고, 이전 폴더는 그대로 둡니다. symlink 모드에서는 새 폴더에 이미 있는 skills를 백업한 뒤 먼저 source로 옮기므로, 모든 target이 그 skills를 받습니다. 이전 폴더에 이미 작성된 지침과 메모리 안내도 그대로 남습니다. 제거하려면 변수를 설정하지 않은 상태로 대시보드를 여세요.

### 각 도구 자체의 폴더 변수 {#tool-folder-variables}

많은 도구가 자신의 폴더를 지정하는 자체 변수를 읽습니다. 위의 도구에서는 이 변수가 `XDG_CONFIG_HOME`보다 우선합니다. skillshare는 그 값이 절대 경로일 때 이를 따릅니다. Goose는 상대 경로 값을 무시하고, Freebuff와 Letta Code는 거부하며, 다른 도구는 시작된 위치를 기준으로 상대 경로를 읽는데 skillshare는 그 위치를 알 수 없으므로, 절대 경로를 지정하세요:

| 변수 | Target | 이동하는 것 |
|----------|--------|------------|
| `CLAUDE_CONFIG_DIR` | `claude` | Skills, agents, `CLAUDE.md`, rules: `~/.claude` 대신 변수의 폴더로 갑니다 |
| `CODEX_HOME` | `codex` | `AGENTS.md`와 스캔 대상인 `~/.codex/skills`가 변수의 폴더로 갑니다. Skills는 Codex가 계속 읽는 `~/.agents/skills`에 그대로 남습니다 |
| `COPILOT_HOME` | `copilot` | Skills, agents, `copilot-instructions.md`: `~/.copilot` 대신 변수의 폴더로 갑니다 |
| `GROK_HOME` | `grok` | Skills, `AGENTS.md`, rules: `~/.grok` 대신 변수의 폴더로 갑니다 |
| `HERMES_HOME` | `hermes` | Skills: `~/.hermes` 대신 변수의 폴더로 갑니다 |
| `KIMI_CODE_HOME` | `kimi-code` | Skills, `AGENTS.md`: `~/.kimi-code` 대신 변수의 폴더로 갑니다 |
| `CONTINUE_GLOBAL_DIR` | `continue` | Skills: `~/.continue` 대신 변수의 폴더로 갑니다 |
| `LETTA_CONFIG_DIR` | `letta` | Skills: `~/.letta` 대신 변수의 폴더로 갑니다 |
| `VIBE_HOME` | `vibe` | Skills, `AGENTS.md`: `~/.vibe` 대신 변수의 폴더로 갑니다 |
| `OPENCODE_CONFIG_DIR` | `opencode` | Skills, agents, `AGENTS.md`가 `~/.config/opencode` 대신 변수의 폴더로 갑니다 |
| `PI_CODING_AGENT_DIR` | `pi`, `omp` | Skills, `AGENTS.md`, `APPEND_SYSTEM.md`가 `~/.pi/agent`와 `~/.omp/agent` 대신 변수의 폴더로 갑니다. 두 도구 모두 이 변수를 읽으므로, 두 target을 모두 켜면 [해당 폴더를 공유합니다](#oh-my-pi-omp) |
| `KILO_CONFIG_DIR` | `kilocode` | `AGENTS.md`가 변수의 폴더로 갑니다. Skills는 Kilo가 계속 읽는 `~/.kilo/skills`에 그대로 남습니다 |
| `FREEBUFF_CONFIG_DIR` | `freebuff` | 감지 경로만 바뀝니다. Skills는 `~/.agents/skills`에 유지됩니다 |
| `GOOSE_PATH_ROOT` | `goose` | `.goosehints`와 스캔 대상인 `~/.config/goose/skills`는 모든 플랫폼에서 `<GOOSE_PATH_ROOT>/config`로 갑니다. Skills는 `~/.agents/skills`에 그대로 남습니다 |
| `CRUSH_SKILLS_DIR` | `crush` | Skills가 변수의 폴더로 가며, 이 폴더는 `~`나 `$HOME` 같은 변수로 시작할 수 있습니다. Crush는 다른 global skills 폴더를 읽지 않습니다 |

`CRUSH_SKILLS_DIR`이 없으면 Crush의 `options.global_skills_paths` 설정도 기본 skills 폴더를 대체합니다. skillshare는 Crush가 어디서 시작하든 읽는 설정, 즉 Windows 외 환경의 `/etc/crush/crush.json`, global `crush.json`과 `crushrc`(`CRUSH_GLOBAL_CONFIG`가 설정되어 있으면 그 폴더 안의 것), Crush의 data 폴더(`CRUSH_GLOBAL_DATA`, 없으면 `XDG_DATA_HOME/crush`, 그것도 없으면 `~/.local/share/crush`, Windows에서는 `%LOCALAPPDATA%\crush`)에 있는 `crush.json`, 그리고 global `plugins` 폴더의 스크립트에서 이 설정을 읽습니다. 목록에 Crush 자체의 skills 폴더(`~/.config/crush/skills` 또는 `XDG_CONFIG_HOME` 아래)가 포함되어 있으면 skills는 그곳으로 가고, 그렇지 않으면 목록의 첫 번째 폴더로 갑니다. skillshare는 `crushrc`나 plugin을 실행하지 않습니다. `exit`나 `return`할 수 있는 줄보다 앞에 있는 최상위의 단순한 `option global-skill-path` 줄만 읽습니다. 조건문, 반복문, 함수 안의 줄이나 폴더에 명령 또는 스크립트가 직접 설정하는 변수가 필요한 줄 등 그 밖의 모든 줄은 건너뛰며, 파싱할 수 없는 스크립트도 건너뜁니다. 이런 줄이 폴더를 설정한다면 target에 명시적인 `skills` 경로를 지정하세요. project 자체의 `crush.json`, `crushrc`, plugin은 Crush가 그 project에서 시작할 때만 적용되므로 target을 옮기지 않습니다. 이 중 하나가 목록을 설정한다면 target의 폴더도 목록에 추가하세요. 그렇지 않으면 그 project에서 Crush가 skills를 읽지 못합니다.

`CLAUDE_CONFIG_DIR`, `CODEX_HOME` 또는 `OPENCODE_CONFIG_DIR`이 해당 도구의 [계정](configuration.md#agent-config-dir)의 `config_dir`을 가리키면 그 shell은 해당 계정에 속하므로, 일반 `claude`, `codex` 또는 `opencode` target은 도구 자체 폴더를 유지합니다. `PI_CODING_AGENT_DIR`도 같은 방식으로 동작합니다. 이 변수가 Pi 또는 OMP의 계정을 가리키면 `pi`와 `omp` 모두 자체 폴더를 유지합니다.

## Aliases

일부 Target은 하위 호환성이나 편의를 위한 대체 이름을 가지고 있습니다.

| Alias | Resolves To | Notes |
|-------|-------------|-------|
| `agents` | `universal` | 레거시 이름 |
| `claude-code` | `claude` | 레거시 이름 |
| `claw-code` | `claw` | 전체 제품명 |
| `crow-cli` | `crow` | 전체 제품명 |
| `aider-desk` | `aiderdesk` | 하이픈 변형 |
| `codearts-agent` | `codearts` | agent 접미사가 붙은 형태 |
| `code-studio` | `codestudio` | 하이픈 변형 |
| `command-code` | `commandcode` | 하이픈 변형 |
| `devin-terminal` | `devin` | terminal 접미사가 붙은 형태 |
| `deep-agents` | `deepagents` | 하이픈 변형 |
| `factory` | `droid` | 브랜드 / config 디렉터리 이름 |
| `forge-code` | `forgecode` | 하이픈 변형 |
| `codebuff` | `freebuff` | Codebuff |
| `gemini-cli` | `gemini` | CLI 접미사가 붙은 형태 |
| `github-copilot` | `copilot` | 전체 제품명 |
| `iflow-cli` | `iflow` | CLI 접미사가 붙은 형태 |
| `kilo` | `kilocode` | 짧은 이름 |
| `kimi-cli` | `kimi` | CLI 접미사가 붙은 형태 |
| `kiro-cli` | `kiro` | CLI 접미사가 붙은 형태 |
| `mistral-vibe` | `vibe` | 전체 제품명 |
| `mux` | `xum` | 이전 이름 |
| `oh-my-pi` | `omp` | 전체 제품명 |
| `purecode-ai` | `purecode` | 하이픈 변형 |
| `qwen-code` | `qwen` | code 접미사가 붙은 형태 |
| `rovo-dev` | `rovodev` | 하이픈 변형 |
| `tabnine-cli` | `tabnine` | CLI 접미사가 붙은 형태 |
| `zenflow` | `zencoder` | 전체 제품명 |

스킬 대상을 선택할 때 별칭과 정식 이름을 모두 사용할 수 있습니다. 다음 두 프로젝트 명령은 같은 결과를 냅니다.

```bash
skillshare target add -p claude           # 정식 이름
skillshare target add -p claude-code      # alias — 결과는 동일
```

새 대상은 정식 이름으로 저장됩니다. 기존 설정에 정확히 일치하는 이름이 있으면 해당 이름이 우선합니다. MCP에서는 클라이언트 ID가 우선하므로 `factory`는 MCP에서 Factory를, 스킬에서는 `droid`를 가리킵니다.

---

## Check Target Path

어떤 Target이든 다음을 실행하세요.

```bash
skillshare target <name>
```

---

## Custom Targets

사용 중인 AI CLI가 보이지 않나요? 수동으로 추가하세요.

```bash
skillshare target add myapp ~/.myapp/skills
```

자세한 내용은 [Adding Custom Targets](./adding-custom-targets.md)를 참고하세요.

---

## Related

- [Adding Custom Targets](./adding-custom-targets.md) — 지원되지 않는 도구 추가
- [Configuration](./configuration.md) — Config 파일 참조
- [Commands: target](/docs/reference/commands/target) — target 명령어
