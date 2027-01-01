---
sidebar_position: 2
---

# 支援的 Targets

skillshare 開箱即用支援的 AI CLI 完整清單。

## 總覽

skillshare 提供 **88 個內建 targets**，包含共用的 Universal target。當你執行 `skillshare init` 時，它會自動偵測並設定任何已安裝的工具。

---

## 內建 Targets

以下這些會在 `skillshare init` 時自動偵測：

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

## Target 路徑

<table>
<thead>
<tr><th>Target</th><th>Global 路徑</th><th>Project 路徑</th></tr>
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
**universal** target（`&#126;/.agents/skills`）是一個共用的 Agent 目錄，多個 AI CLI 都能從中讀取。當偵測到任何其他 Agent 時，`skillshare init` 會自動偵測它。在 Project mode 中，`amp`、`codex`、`cursor`、`dexto`、`freebuff`、`kimi`、`purecode`、`replit`、`warp`、`witsy`、`zed` 和 `zencoder` 共用同一個 `.agents/skills` 路徑，並會自動歸類在 `universal` 之下。

這與 [npx skills CLI](https://github.com/vercel-labs/skills) 使用的是同一個路徑。共存細節請參閱 [FAQ：搭配 npx skills 使用 universal](/docs/troubleshooting/faq#using-universal-alongside-npx-skills)。
:::

## Pi Roam

[Pi Roam MCP](../commands/mcp.md#pi-roam) · [Pi Roam plugins](../commands/plugin.md#pi-roam) · [Pi Roam hooks](../commands/hooks.md#pi-roam)

在「目標」或「專案」選擇 `pi-roam`。macOS 也會偵測 ~/Applications 或 /Applications 中的 Pi Roam.app。Pi CLI 與 Roam 共用專案的 `.pi/skills`，兩者都能讀取其中的技能。設定 `PI_CODING_AGENT_DIR` 後，Roam 全域技能仍位於 `~/.config/pi/skills`。請另外管理 Roam 外掛和 MCP。以下用 Extras 分享現有的 Markdown 提示詞。

```bash
skillshare project add ~/work/shop --target pi-roam --dry-run
skillshare extras init roam-review --file review.md --source ~/dotfiles/prompts --target ~/.config/pi/prompts
```

## Oh My Pi (OMP)

使用 `omp` 管理原生 skills、[MCP 設定](../commands/mcp.md#omp)與
[程式碼 hooks](../commands/hooks.md#omp)。
Skills 預設在全域會放到 `~/.omp/agent/skills`，在 project 中放到 `.omp/skills`。
OMP 也會讀取全域的 `~/.agents/skills` 與 project 中的 `.agents/skills`（`universal` 同步的資料夾），以及 project 中的 `.claude/skills`，所以重疊檢查與 `analyze` 的使用次數都依此處理。只有在 `skills.enableClaudeUser` 設定開啟時它才會讀取 `~/.claude/skills`，預設是關閉的。
全域 skills、`AGENTS.md` 與 `APPEND_SYSTEM.md` 遵循 `PI_CODING_AGENT_DIR`。
會去除前後空白；空值、相對路徑或以 `~` 開頭的值使用標準預設路徑。
儲存在 `config.yaml` 中的 skill 路徑會維持原位，`~/.omp/agent/skills` 也一樣。
若變數指向已宣告的 OMP 或 Pi 帳號的
`config_dir`（包含符號連結），一般 `omp` 仍使用 `~/.omp/agent`，讓帳號篩選條件保持獨立。
因為 Pi 也使用相同變數，自動偵測 OMP 需要 `~/.omp` 存在。

設定了 `PI_CODING_AGENT_DIR` 且 `pi` 和 `omp` 都開啟時，這兩個 target 會同步到同一份
`AGENTS.md`；除非其中一個儲存了 skill 路徑，也會同步到同一個 skills 資料夾，因為兩個工具都從那裡讀取。如果它們的篩選條件、模式或命名不同，每次同步都會復原另一方的結果，
並顯示提示。請關閉其中一個的 skills，例如 `skillshare target pi --skills=false`；之後兩個工具都會讀取
另一個 target 同步的 skills。Pi 不會讀取 `@import` 行，因此在 `pi` 開啟時，
無法把該 `AGENTS.md` 中的共享指令切換為 import 模式。先前已儲存的會繼續同步，但 Pi 只會看到那一行本身。

明確的 skill 路徑和帳號 `config_dir` 優先。OMP 只掃描
一層 `<skill>/SKILL.md`，且要求必須有 description；Skillshare 預設的 flat target 命名
符合這種結構。`oh-my-pi` 是 skill target 的別名；MCP client ID 為 `omp`。

MCP 使用 `~/.omp/agent/mcp.json` 或 `.omp/mcp.json`，而不是 Pi 的檔案。同步會保留
OMP 的啟用／停用清單與原生 server 設定。若要使用具名 profile，請以 `agent: omp`
與明確的 `config_dir` [宣告帳號 target](./configuration.md#agent-config-dir)；
自動的 profile 路徑選擇則是另一回事。

Dashboard 的 **Extensions** 分頁會列出原生、已設定、hook 與 plugin 的 extension
檔案、它們的 scope，以及從檢查到的設定得出的選取狀態。已選取不代表已載入或正在執行。
支援的獨立 module 可以透過會檢查版本的預覽與套用來切換；不支援或不確定的列維持唯讀。
這份清單絕不會匯入 extension 程式碼，也不會遷移設定。只有在 Skillshare 的所有權紀錄與
檔案雜湊相符時，由 Hooks 擁有的檔案才會連回 Hooks。

[OMP plugin 管理](../commands/plugin.md#omp)支援在原生 user/project scope 中，以
marketplace 為基礎的本機/Git source。以 `OMP_PROFILE` 或 `PI_PROFILE` 選擇的命名 profile，
以及 `config_dir` 是 profile 的 agent 目錄的 OMP 帳號，會使用各自的 plugin store、marketplace
註冊表與 cache。extension 編輯對已驗證版本、所有權與原生鎖的要求，請參閱同一份參考文件。

OMP 沒有 project 信任提示。同步 hooks 前請先審閱程式碼：寫入的 extension 可能會在下次
OMP 啟動時執行。

## Claw Code、DeepSeek Harness 與 GitLab Duo

上方列出的是預設路徑。對於內建的全域路徑，skillshare 也會遵循：

- **Claw Code：** `CLAW_CONFIG_HOME` 選擇 `<CLAW_CONFIG_HOME>/skills`；空值或只有空白的值會使用預設的 `~/.claw/skills`。其 project target 為 `.claw/skills`。Claw Code 也會讀取專案的 `.agents/skills`，以及共用的 `.omc/skills`、`.codex/skills`、`.claude/skills` 路徑與 `~/.claude/skills/omc-learned`。設定 `CLAW_CONFIG_HOME` 時，仍會掃描預設的 `~/.claw/skills`；`CODEX_HOME` 會加上 `$CODEX_HOME/skills`，`CLAUDE_CONFIG_DIR` 會加上 `$CLAUDE_CONFIG_DIR/skills` 與 `$CLAUDE_CONFIG_DIR/skills/omc-learned`。
- **DeepSeek Harness：** `DSH_HOME` 會選擇 `<DSH_HOME>/skills`。空值或只有空白的值會使用預設路徑。該工具也會讀取 `~/.agents/skills` 與 project 的 `.agents/skills`；它的 project target 仍為 `.dsh/skills`。參見[原生 skill 探索文件](https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/skill/skill-filesystem/README.md)。
- **GitLab Duo：** `GLAB_CONFIG_DIR` 會選擇 `<GLAB_CONFIG_DIR>/skills`；否則由 `XDG_CONFIG_HOME` 選擇 `<XDG_CONFIG_HOME>/gitlab/duo/skills`。兩者都未設定時，Windows 使用 `%APPDATA%\GitLab\duo\skills`，macOS/Linux 則使用 `~/.gitlab/duo/skills`。它的 project target 是 `skills`，不是 `.gitlab/duo/skills`。

GitLab Duo 的使用者層級 skills 仍屬實驗性功能，需要 `glab duo cli --enable-global-skills true` 或 `GITLAB_ENABLE_GLOBAL_SKILLS=true`。啟用全域 skills 時，它也會讀取共用的 `~/.agents/skills` 目錄。光是同步檔案並不會啟用探索。參見 [GitLab 的 Agent Skills 文件](https://docs.gitlab.com/user/duo_agent_platform/customize/agent_skills/)。

請以與該工具相同的原生 home 覆寫設定來執行 skillshare。skillshare 設定中明確指定的 skills 路徑維持不變；工具專屬的設定以及其他共用根目錄（例如 `DSH_AGENTS_HOME`）需要明確指定 target 路徑。

## Crow

Crow 讀取 `universal` 的目錄 `~/.agents/skills`。在專案中，它讀取 `.agents/skills`，以及直到 Git 根目錄的其他隱藏目錄下的 `skills/`。如果有 `~/.agents/crow`，`skillshare init` 會將 Crow 列在 `universal` 下，共用目錄只同步一次。在專案中使用 `skillshare target add crow -p`。

## CUGA

只有在 `settings.toml` 中設定 `[skills] enabled = true`，且 `[skills] root` 維持預設值 `cuga` 時，CUGA 才會讀取 `.cuga/skills`。光是同步檔案並不會啟用探索。參見 [CUGA 的設定指南](https://github.com/cuga-project/cuga-agent/blob/main/docs/readme/configuration-guide.md#agent-skills)。

## ForgeCode

ForgeCode 把檔案放在 `~/.forge`，但如果 `~/forge` 資料夾已經存在，就會改用它。skillshare 對 skills 與 `AGENTS.md` 採用同樣的規則。skillshare 不會跟隨 `FORGE_CONFIG`，而 ForgeCode 會最先檢查它，並將其用作自己的資料夾；如果你設定了它，請為 `forgecode` target 指定明確的 skills 路徑；如果你使用共用的 `AGENTS.md` extra，也請為它指定明確的路徑。

## Freebuff

Freebuff CLI 也會掃描家目錄與專案下的 `.claude/skills`。偵測時使用 `~/.config/manicode` 或 `FREEBUFF_CONFIG_DIR` 指定的絕對路徑。資料夾名稱必須和 skill 的 `name` 相同，且只能使用小寫英文字母、數字和單一連字號分隔，否則 Freebuff 會直接略過。若有巢狀 skill，可在同步共用目錄的 target 設定 `--target-naming standard`。

全域初始化與專案設定請使用正式名稱 `freebuff`。

```bash
skillshare init --targets freebuff -g
skillshare target add freebuff -p
```

## Hermes

Hermes Agent 0.20.3 及更新版本會從含有 `.git` 的資料夾中的 `.hermes/skills` 與 `.agents/skills` 載入 project 的 skills，而且只有在你信任該儲存庫之後才會載入：請在其中執行一次 `hermes skills trust`。更早的版本不會讀取任何 project 資料夾。只同步檔案並不會啟用探索功能，`hermes skills list` 也不會提示它略過了哪些 skill。當 project 不是 Git 根目錄，或它讀取的 Hermes home（`HERMES_HOME` 或 `~/.hermes`）未信任該 project 或關閉了 project 探索功能時，`skillshare doctor -p` 會提出警告。參見 [Hermes 的 project 本機 skills 文件](https://hermesagent.com/docs/user-guide/features/skills)。

由於 Hermes 會讀取這兩個資料夾，同時設定了 `hermes` 與 `universal` target 的 project 會把每個 skill 交給它兩次，這時 Hermes 1.1.2 兩份副本都不會列出。`skillshare doctor -p` 會回報這種重疊。請只保留這兩個 target 的其中一個：對另一個執行 `skillshare target remove <name> -p`，然後刪除它留在該 target 資料夾中的 skills，因為移除 target 會保留其檔案。如果只有 `hermes` target，`sync -p` 也會清除 skillshare 留在 `.agents/skills` 中的 skills。

## JCode

JCode 也會讀取全域的 `~/.agents/skills`，以及 project 中的 `.agents/skills` 與 `.claude/skills`，所以重疊檢查依此處理。這些資料夾中有同名 skill 時，JCode 只會載入其中一個。skillshare 不會跟隨 JCode 用於沙盒執行的 `JCODE_HOME`。它會把 JCode 自己的資料夾移到 `$JCODE_HOME/skills`，把上面的全域資料夾移到 `$JCODE_HOME/external/.agents/skills`；如果你設定了它，請為 `jcode` target 指定明確的 skills 路徑，此時 JCode 的重疊檢查結果並不準確。

## Muse Code

Muse Code 沒有自己的 project skills 資料夾，所以它的 project target 是共用的 `.agents/skills`。Muse 也會讀取全域的 `~/.agents/skills`、`~/.claude/skills` 與 `~/.codex/skills`，以及 project 中的 `.claude/skills` 與 `.codex/skills`，所以重疊檢查依此處理；Muse 的偏好設定可以關閉 `~/.claude` 與 `~/.codex` 資料夾。它的 skills 與 agents 會跟著 `XDG_CONFIG_HOME` 移動，MCP servers 也是如此（參見 [`~/.config` 底下的 Targets](#targets-under-config) 與 [`skillshare mcp`](../commands/mcp.md)）；skillshare 掃描 Codex 資料夾時不會跟隨 `CODEX_HOME`。若要使用第二個 Muse home，請新增一個 target，設定 `agent: muse`，並讓 `config_dir` 指向該 Muse 讀取為 `$XDG_CONFIG_HOME/muse` 的目錄（參見[某個 Agent 的另一個帳號](configuration.md#agent-config-dir)）；它支援 skills、agents、MCP servers 與 hooks，若把 `data_dir` 設為該 Muse 讀取為 `$XDG_DATA_HOME/muse` 的資料夾，也支援 plugin。請在 `XDG_CONFIG_HOME` 不是該 home 的 shell 中執行 skillshare，否則一般的 `muse` target 也會跟著移到那裡。Muse 的 hooks 參見 [`skillshare hooks`](../commands/hooks.md#native-destinations)；Muse 的 plugins 僅限 global 模式，參見 [`skillshare plugin`](../commands/plugin.md)。參見 [Muse Code 的擴充指南](https://dev.meta.ai/docs/muse-code/extending)。

## Xum

Xum 在 0.28.3 之前叫 Mux。它第一次啟動時會把 `~/.mux` 移到 `~/.xum`，但只有在 `~/.xum` 還不存在時才會這麼做。因此，當你有 `~/.mux` 而沒有 `~/.xum` 時，`xum` target 會使用 `~/.mux/skills`。既有的 `mux` target 可以繼續使用；列出 `mux` 的專案也會保留 `.mux/skills` 資料夾，Xum 仍會讀取它。儲存在 `config.yaml` 中的路徑不會移動。Xum 把你的設定移到 `~/.xum` 之後，請將 `mux` target 的 skills 路徑改為 `~/.xum/skills`，然後執行 `skillshare sync`。

## `~/.config` 底下的 Targets {#targets-under-config}

有些工具在 `XDG_CONFIG_HOME` 設為絕對路徑時，會把它們的 `~/.config` 資料夾移到 `$XDG_CONFIG_HOME`。對這些 targets，skillshare 會讓 skills、agents、指令檔與掃描的資料夾跟著移動：

| Target | 會移動的資料夾 | 平台 |
|--------|----------------|------|
| `crush` | `crush`、`agents` | 全部 |
| `goose` | `goose` | Linux、macOS |
| `kilocode` | `kilo` | 全部 |
| `muse` | `muse` | 全部 |
| `opencode` | `opencode` | 全部 |
| `zed` | `zed` | Linux |

請用與工具相同的 `XDG_CONFIG_HOME`，以及與工具相同的下列資料夾變數，執行 skillshare。skillshare 會保留以下 `~/.config` 路徑：尚未確認會移動 skills 資料夾的 Amp 與 Devin、不會移動的 Kimi 與 Kimchi，以及 Goose 的 `~/.config/agents/skills`。如果 `config.yaml` 中的 skills 或 agents 路徑是該 target 的預設路徑（位於 `~/.config` 底下，或是下表中的資料夾，例如 `~/.claude/skills`），它也會一起移動；其他路徑維持你設定的位置。已儲存的 OMP skills 路徑一律維持不變。在設定了這些變數中的任何一個時透過 `skillshare init`、`target add` 或 dashboard 新增 target，儲存的會是預設路徑，而不是變數所指的資料夾，所以 target 會持續跟隨該變數。下一次 sync 會在新資料夾建立 skills 連結，舊資料夾保持原樣。在 symlink 模式下，sync 會先備份新資料夾中已有的 skills，再把它們移進 source，所以每個 target 都會得到這些 skills。已寫進舊資料夾的指示與記憶說明也會保留；要移除它們，請在沒有設定該變數的情況下開啟 dashboard。

### 各工具自己的資料夾變數 {#tool-folder-variables}

許多工具會讀取自己的變數，用來指定自己的資料夾。對上面的工具來說，它優先於 `XDG_CONFIG_HOME`。當它是絕對路徑時，skillshare 會跟隨它。Goose 會忽略相對路徑的值，Freebuff 和 Letta Code 會拒絕，其他工具則會依各自啟動的位置解析相對路徑，而 skillshare 無從得知那個位置，所以請給絕對路徑：

| 變數 | Target | 會移動的內容 |
|------|--------|--------------|
| `CLAUDE_CONFIG_DIR` | `claude` | Skills、agents、`CLAUDE.md` 與 rules 放入變數所指的資料夾，而不是 `~/.claude` |
| `CODEX_HOME` | `codex` | `AGENTS.md` 和它掃描的 `~/.codex/skills` 放入變數所指的資料夾。Skills 留在 `~/.agents/skills`，Codex 仍會讀取該資料夾 |
| `COPILOT_HOME` | `copilot` | Skills、agents 與 `copilot-instructions.md` 放入變數所指的資料夾，而不是 `~/.copilot` |
| `GROK_HOME` | `grok` | Skills、`AGENTS.md` 與 rules 放入變數所指的資料夾，而不是 `~/.grok` |
| `HERMES_HOME` | `hermes` | Skills 放入變數所指的資料夾，而不是 `~/.hermes` |
| `KIMI_CODE_HOME` | `kimi-code` | Skills 與 `AGENTS.md` 放入變數所指的資料夾，而不是 `~/.kimi-code` |
| `CONTINUE_GLOBAL_DIR` | `continue` | Skills 放入變數所指的資料夾，而不是 `~/.continue` |
| `LETTA_CONFIG_DIR` | `letta` | Skills 放入變數所指的資料夾，而不是 `~/.letta` |
| `VIBE_HOME` | `vibe` | Skills 與 `AGENTS.md` 放入變數所指的資料夾，而不是 `~/.vibe` |
| `OPENCODE_CONFIG_DIR` | `opencode` | Skills、agents 與 `AGENTS.md` 放入變數所指的資料夾，而不是 `~/.config/opencode` |
| `PI_CODING_AGENT_DIR` | `pi`、`omp` | Skills、`AGENTS.md` 與 `APPEND_SYSTEM.md` 放入變數所指的資料夾，而不是 `~/.pi/agent` 與 `~/.omp/agent`。兩個工具都會讀取這個變數，因此兩個 target 都開啟時，它們會[共用該資料夾](#oh-my-pi-omp) |
| `KILO_CONFIG_DIR` | `kilocode` | `AGENTS.md` 放入變數所指的資料夾。Skills 留在 `~/.kilo/skills`，Kilo 仍會讀取該資料夾 |
| `FREEBUFF_CONFIG_DIR` | `freebuff` | 只變更偵測目錄，skills 仍在 `~/.agents/skills` |
| `GOOSE_PATH_ROOT` | `goose` | `.goosehints` 和它掃描的 `~/.config/goose/skills` 放入 `<GOOSE_PATH_ROOT>/config`，所有平台皆然。Skills 留在 `~/.agents/skills` |
| `CRUSH_SKILLS_DIR` | `crush` | Skills 放入變數所指的資料夾，路徑可以用 `~` 或 `$HOME` 這類變數開頭。Crush 不會讀取其他全域 skills 資料夾 |

沒有設定 `CRUSH_SKILLS_DIR` 時，Crush 的 `options.global_skills_paths` 設定也會取代它預設的 skills 資料夾。skillshare 會從 Crush 無論在哪裡啟動都會讀取的設定中讀取這個設定：非 Windows 系統上的 `/etc/crush/crush.json`、全域的 `crush.json` 與 `crushrc`（有設定 `CRUSH_GLOBAL_CONFIG` 時位於該資料夾）、Crush 的 data 資料夾（`CRUSH_GLOBAL_DATA`，沒有的話是 `XDG_DATA_HOME/crush`，再沒有則是 `~/.local/share/crush`，Windows 上則是 `%LOCALAPPDATA%\crush`）中的 `crush.json`，以及全域 `plugins` 資料夾中的腳本。清單包含 Crush 自己的 skills 資料夾（`~/.config/crush/skills`，或在 `XDG_CONFIG_HOME` 底下）時，skills 會放入該資料夾，否則放入清單中的第一個資料夾。skillshare 不會執行 `crushrc` 或 plugins。它只讀取它們最外層、位於任何可能 `exit` 或 `return` 的行之前的單純 `option global-skill-path` 行。其他行一律略過，例如寫在條件、迴圈或函式裡的行，或資料夾需要執行指令、或用到腳本自己設定的變數的行；無法解析的腳本也會略過。當這類行設定了資料夾時，請在 target 上設定明確的 `skills` 路徑。project 自己的 `crush.json`、`crushrc` 與 plugins 只在 Crush 從該 project 啟動時生效，所以不會移動 target。如果其中之一設定了這個清單，請把 target 的資料夾也加進去，否則 Crush 在該 project 裡讀不到你的 skills。

當 `CLAUDE_CONFIG_DIR`、`CODEX_HOME` 或 `OPENCODE_CONFIG_DIR` 指向該工具某個[帳號](configuration.md#agent-config-dir)的 `config_dir` 時，這個 shell 屬於該帳號，所以一般的 `claude`、`codex` 或 `opencode` target 會維持使用該工具自己的資料夾。`PI_CODING_AGENT_DIR` 也是如此：當它指向 Pi 或 OMP 的某個帳號時，`pi` 和 `omp` 都會維持使用各自的資料夾。

## 別名

有些 Target 為了向後相容或方便使用，提供了替代名稱：

| 別名 | 對應到 | 備註 |
|-------|-------------|-------|
| `agents` | `universal` | 舊名稱 |
| `claude-code` | `claude` | 舊名稱 |
| `claw-code` | `claw` | 完整產品名稱 |
| `crow-cli` | `crow` | 完整產品名稱 |
| `aider-desk` | `aiderdesk` | 帶連字號的變體 |
| `codearts-agent` | `codearts` | 帶 agent 後綴 |
| `code-studio` | `codestudio` | 帶連字號的變體 |
| `command-code` | `commandcode` | 帶連字號的變體 |
| `devin-terminal` | `devin` | 帶 terminal 後綴 |
| `deep-agents` | `deepagents` | 帶連字號的變體 |
| `factory` | `droid` | 品牌／設定目錄名稱 |
| `forge-code` | `forgecode` | 帶連字號的變體 |
| `codebuff` | `freebuff` | Codebuff |
| `gemini-cli` | `gemini` | 帶 CLI 後綴 |
| `github-copilot` | `copilot` | 完整產品名稱 |
| `iflow-cli` | `iflow` | 帶 CLI 後綴 |
| `kilo` | `kilocode` | 簡短名稱 |
| `kimi-cli` | `kimi` | 帶 CLI 後綴 |
| `kiro-cli` | `kiro` | 帶 CLI 後綴 |
| `mistral-vibe` | `vibe` | 完整產品名稱 |
| `mux` | `xum` | 舊名稱 |
| `oh-my-pi` | `omp` | 完整產品名稱 |
| `purecode-ai` | `purecode` | 帶連字號的變體 |
| `qwen-code` | `qwen` | 帶 code 後綴 |
| `rovo-dev` | `rovodev` | 帶連字號的變體 |
| `tabnine-cli` | `tabnine` | 帶 CLI 後綴 |
| `zenflow` | `zencoder` | 完整產品名稱 |

選擇技能目標時可使用別名或正式名稱。以下兩個專案指令效果相同。

```bash
skillshare target add -p claude           # 正式名稱
skillshare target add -p claude-code      # 別名 — 結果相同
```

新增目標會儲存正式名稱。既有設定檔中完全相符的名稱優先。MCP 也會優先使用自己的用戶端 ID，因此 `factory` 在 MCP 中代表 Factory，在技能目標中則代表 `droid`。

---

## 檢查 Target 路徑

對任何 Target，執行：

```bash
skillshare target <name>
```

---

## 自訂 Targets

沒看到你的 AI CLI？手動新增它：

```bash
skillshare target add myapp ~/.myapp/skills
```

詳情請參閱[新增自訂 Targets](./adding-custom-targets.md)。

---

## 相關文件

- [新增自訂 Targets](./adding-custom-targets.md) — 新增不支援的工具
- [設定](./configuration.md) — 設定檔參考
- [指令：target](/docs/reference/commands/target) — Target 指令
