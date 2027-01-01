---
sidebar_position: 2
---

# 対応する Target

skillshare が標準で対応している AI CLI の完全なリストです。

## 概要

skillshare は、共有の Universal target を含む **88 の組み込み target** を提供しています。`skillshare init` を実行すると、
インストール済みのツールを自動的に検出し設定します。

---

## 組み込みの Target

これらは `skillshare init` 実行時に自動検出されます。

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

## Target のパス

<table>
<thead>
<tr><th>Target</th><th>グローバルパス</th><th>プロジェクトパス</th></tr>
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
**universal** target（`&#126;/.agents/skills`）は、複数の AI CLI が読み取れる共有 Agent
ディレクトリです。他の Agent が見つかった場合、`skillshare init` 実行時に自動検出されます。
プロジェクトモードでは、`amp`、`codex`、`cursor`、`dexto`、`freebuff`、`kimi`、`purecode`、`replit`、`warp`、
`witsy`、`zed`、`zencoder` は同じ `.agents/skills` パスを共有し、自動的に `universal` としてグループ化されます。

これは [npx skills CLI](https://github.com/vercel-labs/skills) が使用するのと同じパスです。
共存の詳細は [FAQ: npx skills と universal を併用する](/docs/troubleshooting/faq#using-universal-alongside-npx-skills)
を参照してください。
:::

## Pi Roam

[Pi Roam MCP](../commands/mcp.md#pi-roam) · [Pi Roam plugins](../commands/plugin.md#pi-roam) · [Pi Roam hooks](../commands/hooks.md#pi-roam)

ターゲットまたはプロジェクトで `pi-roam` を選択します。macOS では ~/Applications と /Applications の Pi Roam.app も検出します。Pi CLI と Roam はプロジェクトの `.pi/skills` を共有し、両方がそのスキルを読み取れます。`PI_CODING_AGENT_DIR` を設定しても、Roam のグローバルスキルは `~/.config/pi/skills` にあります。Roam のプラグインと MCP は別途管理します。既存の Markdown プロンプトは Extras で共有できます。

```bash
skillshare project add ~/work/shop --target pi-roam --dry-run
skillshare extras init roam-review --file review.md --source ~/dotfiles/prompts --target ~/.config/pi/prompts
```

## Oh My Pi (OMP)

ネイティブの Skill、[MCP 設定](../commands/mcp.md#omp)、
[コード hooks](../commands/hooks.md#omp) には `omp` を使います。
Skill の既定の保存先は global では `~/.omp/agent/skills`、project では `.omp/skills` です。
OMP は global の `~/.agents/skills` と project の `.agents/skills`（`universal` が同期するフォルダ）、さらに project の `.claude/skills` も読むため、重複チェックと `analyze` の使用回数はそれを前提に扱います。`~/.claude/skills` を読むのは `skills.enableClaudeUser` 設定がオンのときだけで、デフォルトはオフです。
global の Skill、`AGENTS.md`、`APPEND_SYSTEM.md` は `PI_CODING_AGENT_DIR` に従います。
前後の空白を除去し、空の値、相対パス、`~` で始まる値では標準の既定パスを使います。
`config.yaml` に保存された Skill パスは、`~/.omp/agent/skills` も含めてそのまま変わりません。
変数の値が宣言済みの OMP または Pi アカウントの
`config_dir` と一致する場合（シンボリックリンクを含む）、通常の `omp` は `~/.omp/agent` を使い、
アカウントのフィルターを独立させます。Pi も同じ変数を使うため、OMP の自動検出には `~/.omp` が必要です。

`PI_CODING_AGENT_DIR` を設定し、`pi` と `omp` の両方をオンにしている場合、どちらのツールもそこから読み込むため、
2 つの target は 1 つの `AGENTS.md` に同期し、保存済みの Skill パスがない限り 1 つの Skill フォルダに同期します。フィルター、モード、命名が異なると、
同期するたびに互いの結果を元に戻し、そのことが表示されます。`skillshare target pi --skills=false` のように
片方の target の Skill をオフにすると、両方のツールはもう片方が同期する Skill を読み込みます。Pi は `@import` 行を読み込まないため、
`pi` がオンの間、その `AGENTS.md` の共有指示を import モードに切り替えることはできません。すでに保存されているものは同期され続けますが、
Pi にはその行そのものしか見えません。

明示的な Skill パスとアカウントの
`config_dir` が優先されます。OMP は
`<skill>/SKILL.md` を 1 階層だけスキャンし、description を必須とします。Skillshare のデフォルトの
flat な target 命名はこのレイアウトに合っています。`oh-my-pi` は Skill の target のエイリアスで、MCP の
クライアント ID は `omp` です。

MCP は Pi のファイルではなく、`~/.omp/agent/mcp.json` または `.omp/mcp.json` を使います。sync は
OMP の有効化/無効化リストとネイティブのサーバー設定を保持します。名前付きプロファイルには、
`agent: omp` と明示的な `config_dir` を指定して[アカウント target を宣言](./configuration.md#agent-config-dir)してください。プロファイルパスの自動選択は別の仕組みです。

ダッシュボードの **Extensions** タブは、ネイティブ、設定、hook、plugin の
extension ファイルと、そのスコープ、検査した設定からの選択状態を一覧表示します。選択済みであっても、
読み込まれている、または実行中であることを意味しません。対応するスタンドアロンのモジュールは、
リビジョンを確認するプレビューと適用で切り替えられます。非対応または不確かな行は
読み取り専用のままです。インベントリが extension のコードをインポートしたり設定を移行したりすることはありません。
Hooks が所有するファイルは、Skillshare の所有権の記録とファイルのハッシュが一致する場合にのみ Hooks にリンクされます。

[OMP の plugin 管理](../commands/plugin.md#omp)は、ネイティブのユーザー/project スコープで、マーケットプレイス経由の
ローカル/Git source に対応します。`OMP_PROFILE` または `PI_PROFILE` で選択した名前付きプロファイル、
および `config_dir` がプロファイルの agent ディレクトリである OMP アカウントは、それぞれの plugin ストア、
marketplace レジストリ、cache を使います。extension 編集の検証済みバージョン、所有権、ネイティブロックの要件も同じリファレンスを参照してください。

OMP には project の信頼確認がありません。hooks を同期する前にコードを確認してください。書き込まれた
extension は次回の OMP 起動時に実行される可能性があります。

## Claw Code、DeepSeek Harness と GitLab Duo

上記のパスはデフォルトです。組み込みの global パスについて、skillshare は次の設定にも従います。

- **Claw Code:** `CLAW_CONFIG_HOME` で `<CLAW_CONFIG_HOME>/skills` を選択します。空または空白だけの値の場合はデフォルトの `~/.claw/skills` を使います。project target は `.claw/skills` です。Claw Code はプロジェクトの `.agents/skills` と、共有の `.omc/skills`、`.codex/skills`、`.claude/skills`、`~/.claude/skills/omc-learned` も読み込みます。`CLAW_CONFIG_HOME` を設定してもデフォルトの `~/.claw/skills` はスキャンされます。`CODEX_HOME` は `$CODEX_HOME/skills` を、`CLAUDE_CONFIG_DIR` は `$CLAUDE_CONFIG_DIR/skills` と `$CLAUDE_CONFIG_DIR/skills/omc-learned` を追加します。
- **DeepSeek Harness:** `DSH_HOME` で `<DSH_HOME>/skills` を選択します。空または空白だけの値の場合はデフォルトを使います。このツールは `~/.agents/skills` と project の `.agents/skills` も読み込みますが、project の target は `.dsh/skills` のままです。[ネイティブの Skill 検出のドキュメント](https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/skill/skill-filesystem/README.md)を参照してください。
- **GitLab Duo:** `GLAB_CONFIG_DIR` で `<GLAB_CONFIG_DIR>/skills` を選択します。それ以外の場合、`XDG_CONFIG_HOME` で `<XDG_CONFIG_HOME>/gitlab/duo/skills` を選択します。どちらの上書きもない場合、Windows は `%APPDATA%\GitLab\duo\skills`、macOS/Linux は `~/.gitlab/duo/skills` を使います。project の target は `.gitlab/duo/skills` ではなく `skills` です。

GitLab Duo のユーザーレベルの Skill は実験的機能で、`glab duo cli --enable-global-skills true` または `GITLAB_ENABLE_GLOBAL_SKILLS=true` が必要です。global の Skill が有効な場合は、共有の `~/.agents/skills` ディレクトリも読み込みます。ファイルを同期するだけでは検出は有効になりません。[GitLab の Agent Skills のドキュメント](https://docs.gitlab.com/user/duo_agent_platform/customize/agent_skills/)を参照してください。

skillshare は、ツールと同じネイティブのホームの上書きを付けて実行してください。skillshare の設定に明示的に書いた Skill のパスは変わりません。ツール固有の設定や、`DSH_AGENTS_HOME` などの別の共有ルートには、明示的な target パスが必要です。

## Crow

Crow は `universal` のフォルダ `~/.agents/skills` を読み込みます。プロジェクトでは `.agents/skills` に加え、Git ルートまでのほかの隠しフォルダにある `skills/` も読み込みます。`~/.agents/crow` がある場合、`skillshare init` は Crow を `universal` にまとめ、共有フォルダを一度だけ同期します。プロジェクトでは `skillshare target add crow -p` を使います。

## CUGA

CUGA が `.cuga/skills` を読み込むのは、`settings.toml` で `[skills] enabled = true` を設定し、`[skills] root` が既定値の `cuga` のままの場合だけです。ファイルを同期するだけでは検出は有効になりません。[CUGA の設定ガイド](https://github.com/cuga-project/cuga-agent/blob/main/docs/readme/configuration-guide.md#agent-skills)を参照してください。

## ForgeCode

ForgeCode はファイルを `~/.forge` に置きますが、`~/forge` フォルダがすでにある場合はそちらを使います。skillshare も skills と `AGENTS.md` について同じルールに従います。skillshare は、ForgeCode が最初に確認して自身のフォルダとして使う `FORGE_CONFIG` には従いません。設定している場合は `forgecode` target に skills パスを明示し、共有の `AGENTS.md` extra を使っているならそのパスも明示してください。

## Freebuff

Freebuff CLI はホームとプロジェクトの `.claude/skills` も検索します。検出には `~/.config/manicode` または `FREEBUFF_CONFIG_DIR` の絶対パスを使います。フォルダ名が skill の `name` と一致しない場合や、小文字の英数字と区切りの単一ハイフン以外を含む場合は警告なしでスキップされます。入れ子の skill には共有フォルダを同期する target で `--target-naming standard` を指定してください。

グローバルの初期化とプロジェクトの設定には正式名 `freebuff` を使います。

```bash
skillshare init --targets freebuff -g
skillshare target add freebuff -p
```

## Hermes

Hermes Agent 0.20.3 以降は、project の skills を `.git` があるフォルダの `.hermes/skills` と `.agents/skills` から読み込みます。ただし、そのリポジトリを信頼した後に限られるため、そのリポジトリで `hermes skills trust` を一度実行してください。それより前のバージョンは project のフォルダを読みません。ファイルを同期しただけでは検出は有効にならず、`hermes skills list` はスキップした skill について何も表示しません。`skillshare doctor -p` は、project が Git のルートでない場合や、読み取る Hermes のホーム（`HERMES_HOME` または `~/.hermes`）で project が信頼されていないか project の検出がオフになっている場合に警告します。[Hermes の project-local skills のドキュメント](https://hermesagent.com/docs/user-guide/features/skills)を参照してください。

Hermes は両方のフォルダを読むため、`hermes` と `universal` の target を持つ project では、すべての skill が 2 回渡されます。この場合、Hermes 1.1.2 はどちらのコピーも一覧に表示しません。この重複は `skillshare doctor -p` が報告します。2 つの target のうち一方だけを残してください。もう一方には `skillshare target remove <name> -p` を実行し、そのあと、その target のフォルダに残った skills を削除します。target を削除してもファイルは残るためです。`hermes` target だけがある場合は、`sync -p` が `.agents/skills` に skillshare が残した skills も削除します。

## JCode

JCode は global の `~/.agents/skills`、project の `.agents/skills` と `.claude/skills` も読むため、重複チェックはそれを前提に扱います。これらのフォルダに同名の skill がある場合、JCode が読み込むのはそのうち 1 つだけです。skillshare は JCode がサンドボックス実行に使う `JCODE_HOME` には従いません。この変数は JCode 自身のフォルダを `$JCODE_HOME/skills` に、上記の global フォルダを `$JCODE_HOME/external/.agents/skills` に移します。設定している場合は `jcode` target に skills パスを明示してください。その場合、JCode の重複チェックは正しくなりません。

## Muse Code

Muse Code には独自の project の skills フォルダがないため、project target は共有の `.agents/skills` です。Muse は global の `~/.agents/skills`、`~/.claude/skills`、`~/.codex/skills`、project の `.claude/skills` と `.codex/skills` も読むため、重複チェックはそれを前提に扱います。Muse の設定で `~/.claude` と `~/.codex` のフォルダを無効にできます。Muse の skills と agents は、MCP サーバーと同様に `XDG_CONFIG_HOME` に合わせて移動します（[`~/.config` 配下の Target](#targets-under-config) と [`skillshare mcp`](../commands/mcp.md) を参照）。skillshare は、スキャンする Codex のフォルダについては `CODEX_HOME` に従いません。2 つ目の Muse ホームを使うには、`agent: muse` と、その Muse が `$XDG_CONFIG_HOME/muse` として読むディレクトリを指す `config_dir` を持つ target を追加してください（[Agent の別のアカウント](configuration.md#agent-config-dir)を参照）。このアカウントでは Skill、agents、MCP サーバー、hooks を利用でき、`data_dir` をその Muse が `$XDG_DATA_HOME/muse` として読むフォルダに設定すると plugin も利用できます。通常の `muse` target もそのホームに移動してしまうため、`XDG_CONFIG_HOME` がそのホームのものではないシェルから skillshare を実行してください。Muse の hooks については [`skillshare hooks`](../commands/hooks.md#native-destinations) を参照してください。Muse の plugins は、global mode に限り [`skillshare plugin`](../commands/plugin.md) で扱います。[Muse Code の拡張ガイド](https://dev.meta.ai/docs/muse-code/extending)を参照してください。

## Xum

Xum は 0.28.3 より前は Mux という名前でした。初回起動時に `~/.mux` を `~/.xum` へ移しますが、それは `~/.xum` がまだない場合だけです。そのため、`~/.mux` があって `~/.xum` がない間、`xum` target は `~/.mux/skills` を使います。既存の `mux` target はそのまま使えます。`mux` を指定しているプロジェクトも、Xum が引き続き読み込む `.mux/skills` を使い続けます。`config.yaml` に保存されたパスは移動しません。Xum が設定を `~/.xum` に移したら、`mux` target の skills パスを `~/.xum/skills` に変更して `skillshare sync` を実行してください。

## `~/.config` 配下の Target {#targets-under-config}

一部のツールは、`XDG_CONFIG_HOME` が絶対パスに設定されていると、`~/.config` のフォルダを `$XDG_CONFIG_HOME` に移します。これらの Target では、skillshare も skills、agents、指示ファイル、スキャン対象のフォルダを一緒に移動します。

| Target | 移動するフォルダ | プラットフォーム |
|--------|-------------------|-----------|
| `crush` | `crush`、`agents` | すべて |
| `goose` | `goose` | Linux、macOS |
| `kilocode` | `kilo` | すべて |
| `muse` | `muse` | すべて |
| `opencode` | `opencode` | すべて |
| `zed` | `zed` | Linux |

skillshare はツールと同じ `XDG_CONFIG_HOME`、および下記の同じフォルダ変数で実行してください。skillshare は、skills フォルダが移動することを確認できていない Amp と Devin、移動しない Kimi と Kimchi、そして Goose の `~/.config/agents/skills` については `~/.config` のパスのままにします。`config.yaml` の skills または agents のパスが Target の既定パス（`~/.config` 配下、または下の表にある `~/.claude/skills` などのフォルダ）であれば、それも移動します。それ以外のパスは設定したとおりのままです。保存された OMP の skills パスは常にそのままです。これらの変数のいずれかが設定された状態で `skillshare init`、`target add`、ダッシュボードが Target を追加すると、変数が示すフォルダではなく既定パスを保存するため、Target はその後も変数に従います。次の sync で新しいフォルダに skills をリンクし、古いフォルダはそのまま残します。symlink モードでは、新しいフォルダに既にある skills をバックアップしたうえで先に source へ移すため、すべての Target に入ります。古いフォルダに書き込み済みの指示やメモリの案内も残ります。削除するには、変数を設定せずにダッシュボードを開いてください。

### 各ツール独自のフォルダ変数 {#tool-folder-variables}

多くのツールは、自分のフォルダを指定する独自の変数を読み込みます。上記のツールでは、その変数が `XDG_CONFIG_HOME` よりも優先されます。skillshare は、その変数が絶対パスの場合に従います。Goose は相対パスの値を無視し、Freebuff と Letta Code は受け付けず、ほかのツールは起動した場所を基準に相対パスを読み込みますが、その場所は skillshare にはわからないため、絶対パスを指定してください。

| 変数 | Target | 移動するもの |
|----------|--------|------------|
| `CLAUDE_CONFIG_DIR` | `claude` | skills、agents、`CLAUDE.md`、rules は `~/.claude` ではなく変数のフォルダに置かれます |
| `CODEX_HOME` | `codex` | `AGENTS.md` とスキャン対象の `~/.codex/skills` は変数のフォルダに置かれます。skills は Codex が引き続き読み込む `~/.agents/skills` のままです |
| `COPILOT_HOME` | `copilot` | skills、agents、`copilot-instructions.md` は `~/.copilot` ではなく変数のフォルダに置かれます |
| `GROK_HOME` | `grok` | skills、`AGENTS.md`、rules は `~/.grok` ではなく変数のフォルダに置かれます |
| `HERMES_HOME` | `hermes` | skills は `~/.hermes` ではなく変数のフォルダに置かれます |
| `KIMI_CODE_HOME` | `kimi-code` | skills、`AGENTS.md` は `~/.kimi-code` ではなく変数のフォルダに置かれます |
| `CONTINUE_GLOBAL_DIR` | `continue` | skills は `~/.continue` ではなく変数のフォルダに置かれます |
| `LETTA_CONFIG_DIR` | `letta` | skills は `~/.letta` ではなく変数のフォルダに置かれます |
| `VIBE_HOME` | `vibe` | skills、`AGENTS.md` は `~/.vibe` ではなく変数のフォルダに置かれます |
| `OPENCODE_CONFIG_DIR` | `opencode` | skills、agents、`AGENTS.md` は `~/.config/opencode` ではなく変数のフォルダに置かれます |
| `PI_CODING_AGENT_DIR` | `pi`、`omp` | skills、`AGENTS.md`、`APPEND_SYSTEM.md` は `~/.pi/agent` と `~/.omp/agent` ではなく変数のフォルダに置かれます。どちらのツールもこの変数を読むため、両方の target をオンにすると[そのフォルダを共有します](#oh-my-pi-omp) |
| `KILO_CONFIG_DIR` | `kilocode` | `AGENTS.md` は変数のフォルダに置かれます。skills は Kilo が引き続き読み込む `~/.kilo/skills` のままです |
| `FREEBUFF_CONFIG_DIR` | `freebuff` | 検出先のみが変わります。skills は `~/.agents/skills` のままです |
| `GOOSE_PATH_ROOT` | `goose` | `.goosehints` とスキャン対象の `~/.config/goose/skills` は、すべてのプラットフォームで `<GOOSE_PATH_ROOT>/config` に置かれます。skills は `~/.agents/skills` のままです |
| `CRUSH_SKILLS_DIR` | `crush` | skills は変数のフォルダに置かれます。このフォルダは `~` や `$HOME` などの変数で始まってもかまいません。Crush はほかの global の skills フォルダを読み込みません |

`CRUSH_SKILLS_DIR` がない場合、Crush の `options.global_skills_paths` 設定もデフォルトの skills フォルダを置き換えます。skillshare はこの設定を、Crush がどこで起動しても読み込む設定から読みます。対象は、Windows 以外での `/etc/crush/crush.json`、global の `crush.json` と `crushrc`（`CRUSH_GLOBAL_CONFIG` が設定されている場合はそのフォルダ内のもの）、Crush のデータフォルダ（`CRUSH_GLOBAL_DATA`、なければ `XDG_DATA_HOME/crush`、それもなければ `~/.local/share/crush`、Windows では `%LOCALAPPDATA%\crush`）内の `crush.json`、global の `plugins` フォルダ内のスクリプトです。リストに Crush 自身の skills フォルダ（`~/.config/crush/skills`、または `XDG_CONFIG_HOME` 配下）が含まれていれば skills はそこに置かれ、含まれていなければリストの最初のフォルダに置かれます。skillshare は `crushrc` や plugin を実行しません。読み込むのは、`exit` または `return` する可能性のある行より前にある、最上位の単純な `option global-skill-path` 行だけです。それ以外の行はすべてスキップします。たとえば条件、ループ、関数の中にある行や、フォルダにコマンドやスクリプト自身が設定する変数が必要な行です。解析できないスクリプトもスキップします。そのような行がフォルダを設定する場合は、target に明示的な `skills` パスを設定してください。project 独自の `crush.json`、`crushrc`、plugin は Crush がその project で起動したときだけ適用されるため、target は移動しません。そのいずれかがリストを設定する場合は、target のフォルダもリストに加えてください。加えないと、その project では Crush が skills を読み込みません。

`CLAUDE_CONFIG_DIR`、`CODEX_HOME`、`OPENCODE_CONFIG_DIR` がそのツールの[アカウント](configuration.md#agent-config-dir)の `config_dir` を指している場合、そのシェルはそのアカウントのものなので、通常の `claude`、`codex`、`opencode` target はツール自身のフォルダのままになります。`PI_CODING_AGENT_DIR` も同様です。Pi または OMP のアカウントを指している場合、`pi` と `omp` はどちらも自身のフォルダのままになります。

## エイリアス

一部の Target には、後方互換性や利便性のための別名があります。

| エイリアス | 解決先 | 備考 |
|-------|-------------|-------|
| `agents` | `universal` | レガシー名 |
| `claude-code` | `claude` | レガシー名 |
| `claw-code` | `claw` | 正式な製品名 |
| `crow-cli` | `crow` | 正式な製品名 |
| `aider-desk` | `aiderdesk` | ハイフン区切りのバリエーション |
| `codearts-agent` | `codearts` | agent サフィックス付き |
| `code-studio` | `codestudio` | ハイフン区切りのバリエーション |
| `command-code` | `commandcode` | ハイフン区切りのバリエーション |
| `devin-terminal` | `devin` | terminal サフィックス付き |
| `deep-agents` | `deepagents` | ハイフン区切りのバリエーション |
| `factory` | `droid` | ブランド名 / Config ディレクトリ名 |
| `forge-code` | `forgecode` | ハイフン区切りのバリエーション |
| `codebuff` | `freebuff` | Codebuff |
| `gemini-cli` | `gemini` | CLI サフィックス付き |
| `github-copilot` | `copilot` | 正式な製品名 |
| `iflow-cli` | `iflow` | CLI サフィックス付き |
| `kilo` | `kilocode` | 短縮名 |
| `kimi-cli` | `kimi` | CLI サフィックス付き |
| `kiro-cli` | `kiro` | CLI サフィックス付き |
| `mistral-vibe` | `vibe` | 正式な製品名 |
| `mux` | `xum` | 旧名 |
| `oh-my-pi` | `omp` | 正式な製品名 |
| `purecode-ai` | `purecode` | ハイフン区切りのバリエーション |
| `qwen-code` | `qwen` | code サフィックス付き |
| `rovo-dev` | `rovodev` | ハイフン区切りのバリエーション |
| `tabnine-cli` | `tabnine` | CLI サフィックス付き |
| `zenflow` | `zencoder` | 正式な製品名 |

スキルのターゲットにはエイリアスと正式名称のどちらも使えます。次の 2 つのプロジェクトコマンドは同じ動作をします。

```bash
skillshare target add -p claude           # 正式名称
skillshare target add -p claude-code      # エイリアス — 結果は同じ
```

新しいターゲットは正式名称で保存されます。既存の設定に完全に一致する名前があれば、その名前が優先されます。MCP ではクライアント ID が優先されるため、`factory` は MCP では Factory、スキルでは `droid` を指します。

---

## Target のパスを確認する

任意の Target について、次を実行してください。

```bash
skillshare target <name>
```

---

## カスタム Target

あなたの AI CLI が見当たりませんか？手動で追加してください。

```bash
skillshare target add myapp ~/.myapp/skills
```

詳細は [カスタム Target の追加](./adding-custom-targets.md) を参照してください。

---

## 関連項目

- [カスタム Target の追加](./adding-custom-targets.md) — 対応していないツールを追加する
- [Configuration](./configuration.md) — Config ファイルリファレンス
- [Commands: target](/docs/reference/commands/target) — target コマンド
