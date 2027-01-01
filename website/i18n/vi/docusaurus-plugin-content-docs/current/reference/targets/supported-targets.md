---
sidebar_position: 2
description: 88 target AI CLI tích hợp sẵn mà skillshare phát hiện khi chạy init, kèm đường dẫn skill, alias và cách kiểm tra đường dẫn của một target.
---

# Các target được hỗ trợ

Danh sách đầy đủ các AI CLI mà skillshare hỗ trợ sẵn.

## Tổng quan

skillshare cung cấp **88 target tích hợp sẵn**, bao gồm target Universal dùng chung. Khi bạn chạy `skillshare init`, công cụ sẽ tự động phát hiện và cấu hình mọi công cụ đã cài đặt.

---

## Các target tích hợp sẵn

Các target này được tự động phát hiện khi chạy `skillshare init`:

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

## Đường dẫn của các target

<table>
<thead>
<tr><th>Target</th><th>Đường dẫn toàn cục</th><th>Đường dẫn dự án</th></tr>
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

:::info Target Universal
Target **universal** (`&#126;/.agents/skills`) là thư mục agent dùng chung mà nhiều AI CLI có thể đọc. Target này được tự động phát hiện khi chạy `skillshare init` nếu tìm thấy bất kỳ agent nào khác. Ở chế độ dự án, `amp`, `codex`, `cursor`, `dexto`, `freebuff`, `kimi`, `purecode`, `replit`, `warp`, `witsy`, `zed` và `zencoder` dùng chung đường dẫn `.agents/skills` và được tự động nhóm dưới `universal`.

Đây cũng là đường dẫn mà [npx skills CLI](https://github.com/vercel-labs/skills) sử dụng. Xem [FAQ: Dùng universal cùng npx skills](/docs/troubleshooting/faq#using-universal-alongside-npx-skills) để biết chi tiết về việc dùng song song.
:::

## Pi Roam

[Pi Roam MCP](../commands/mcp.md#pi-roam) · [Pi Roam plugins](../commands/plugin.md#pi-roam) · [Pi Roam hooks](../commands/hooks.md#pi-roam)

Chọn `pi-roam` trong mục tiêu hoặc dự án. Trên macOS, Skillshare cũng phát hiện Pi Roam.app trong ~/Applications hoặc /Applications. Pi CLI và Roam dùng chung `.pi/skills` của dự án và cả hai đều đọc được các kỹ năng ở đó. Kỹ năng toàn cục của Roam vẫn ở `~/.config/pi/skills` khi đặt `PI_CODING_AGENT_DIR`. Quản lý plugin Roam và MCP riêng. Dùng Extras để chia sẻ một tệp Markdown có sẵn làm lời nhắc.

```bash
skillshare project add ~/work/shop --target pi-roam --dry-run
skillshare extras init roam-review --file review.md --source ~/dotfiles/prompts --target ~/.config/pi/prompts
```

## Oh My Pi (OMP)

Dùng `omp` cho skill gốc, [cấu hình MCP](../commands/mcp.md#omp) và
[hook mã](../commands/hooks.md#omp).
Skill mặc định nằm ở `~/.omp/agent/skills` ở phạm vi toàn cục hoặc `.omp/skills` trong một dự án.
OMP cũng đọc `~/.agents/skills` ở phạm vi toàn cục và `.agents/skills` trong một dự án — các thư mục mà `universal` sync tới — cùng `.claude/skills` của dự án, nên việc kiểm tra chồng lấn và số liệu sử dụng trong `analyze` xử lý theo cách đó. OMP chỉ đọc `~/.claude/skills` khi cài đặt `skills.enableClaudeUser` của nó được bật, mặc định là tắt.
Skill toàn cục, `AGENTS.md` và `APPEND_SYSTEM.md` tuân theo `PI_CODING_AGENT_DIR`.
Khoảng trắng ở hai đầu bị cắt bỏ; giá trị rỗng, tương đối hoặc bắt đầu bằng `~`
dùng mặc định chuẩn.
Đường dẫn skill đã lưu trong `config.yaml` được giữ nguyên vị trí, kể cả `~/.omp/agent/skills`.
Nếu giá trị ghi đè khớp với `config_dir` của một tài khoản OMP hoặc Pi đã khai báo
(bao gồm cả symlink), `omp` thông thường vẫn giữ `~/.omp/agent`, để các bộ lọc của
tài khoản vẫn độc lập. Việc tự động phát hiện yêu cầu `~/.omp` tồn tại,
vì Pi dùng chung biến môi trường đó.

Khi `PI_CODING_AGENT_DIR` được đặt và cả `pi` lẫn `omp` đều bật, hai target sync vào cùng một
`AGENTS.md` và, trừ khi một target có đường dẫn skill đã lưu, cùng một thư mục skill, vì cả hai công cụ đều đọc chúng ở đó. Nếu bộ lọc, chế độ hoặc
cách đặt tên của chúng khác nhau, mỗi lần sync sẽ hoàn tác kết quả của target kia và cho bạn biết. Hãy tắt
skill cho một trong hai, chẳng hạn `skillshare target pi --skills=false`; khi đó cả hai công cụ đọc các skill
mà target còn lại sync. Pi không đọc các dòng `@import`, nên khi `pi` đang bật,
không thể chuyển hướng dẫn dùng chung sang chế độ import trong `AGENTS.md` đó. Mục đã lưu từ trước
vẫn tiếp tục được sync, nhưng Pi chỉ thấy chính dòng đó.

Đường dẫn skill tường minh và `config_dir` của tài khoản được ưu tiên. OMP quét
một cấp `<skill>/SKILL.md` và yêu cầu có mô tả; cách đặt tên phẳng cho target mặc định của Skillshare
phù hợp với bố cục đó. `oh-my-pi` là một skill-target alias; ID máy khách MCP
là `omp`.

MCP dùng `~/.omp/agent/mcp.json` hoặc `.omp/mcp.json`, không dùng file của Pi. Sync giữ nguyên
danh sách bật/tắt và cài đặt máy chủ gốc của OMP. Với một hồ sơ có tên,
[hãy khai báo một target tài khoản](./configuration.md#agent-config-dir) với `agent: omp`
và `config_dir` tường minh của nó; việc tự động chọn đường dẫn hồ sơ là việc riêng.

Tab **Extensions** của dashboard liệt kê các file tiện ích mở rộng gốc, đã cấu hình, hook và plugin,
phạm vi của chúng, và lựa chọn từ các cài đặt đã kiểm tra. Được chọn
không có nghĩa là đã nạp hoặc đang chạy. Các mô-đun độc lập được hỗ trợ có thể bật/tắt
thông qua bước xem trước và áp dụng có kiểm tra phiên bản sửa đổi; các hàng không được hỗ trợ hoặc chưa chắc chắn
vẫn ở chế độ chỉ đọc. Danh mục này không bao giờ nhập mã tiện ích mở rộng hay di chuyển
cài đặt. Các file thuộc Hooks chỉ liên kết ngược về Hooks khi bản ghi quyền sở hữu
và mã băm file của Skillshare khớp nhau.

[Quản lý plugin OMP](../commands/plugin.md#omp) hỗ trợ các source cục bộ/Git
dựa trên marketplace ở phạm vi người dùng/dự án gốc. Các hồ sơ có tên được chọn bằng
`OMP_PROFILE` hoặc `PI_PROFILE`, và các tài khoản OMP có `config_dir` là thư mục agent của một
hồ sơ, dùng kho plugin, danh sách đăng ký marketplace và bộ nhớ đệm riêng. Xem cùng tài liệu tham chiếu đó để biết các yêu cầu về phiên bản đã xác minh,
quyền sở hữu và khóa gốc khi chỉnh sửa tiện ích mở rộng.

OMP không có lời nhắc tin cậy dự án. Hãy xem xét mã trước khi sync hook: một tiện ích mở rộng
đã ghi có thể thực thi ở lần khởi động OMP tiếp theo.

## Claw Code, DeepSeek Harness và GitLab Duo

Các đường dẫn ở trên là mặc định. Với các đường dẫn toàn cục tích hợp sẵn, skillshare cũng tôn trọng:

- **Claw Code:** `CLAW_CONFIG_HOME` chọn `<CLAW_CONFIG_HOME>/skills`; giá trị rỗng hoặc chỉ gồm khoảng trắng dùng mặc định `~/.claw/skills`. Target dự án của nó là `.claw/skills`. Claw Code cũng quét thư mục gốc `.agents/skills` của dự án, các thư mục gốc dùng chung `.omc/skills`, `.codex/skills` và `.claude/skills`, cùng `~/.claude/skills/omc-learned`. Khi `CLAW_CONFIG_HOME` đã được đặt, nó vẫn quét `~/.claw/skills` mặc định; `CODEX_HOME` bổ sung `$CODEX_HOME/skills`, và `CLAUDE_CONFIG_DIR` bổ sung `$CLAUDE_CONFIG_DIR/skills` cùng `$CLAUDE_CONFIG_DIR/skills/omc-learned`.
- **DeepSeek Harness:** `DSH_HOME` chọn `<DSH_HOME>/skills`. Giá trị rỗng hoặc chỉ gồm khoảng trắng dùng mặc định. Công cụ này cũng đọc `~/.agents/skills` và `.agents/skills` của dự án; target dự án của nó vẫn là `.dsh/skills`. Xem [tài liệu khám phá skill gốc](https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/skill/skill-filesystem/README.md).
- **GitLab Duo:** `GLAB_CONFIG_DIR` chọn `<GLAB_CONFIG_DIR>/skills`; nếu không, `XDG_CONFIG_HOME` chọn `<XDG_CONFIG_HOME>/gitlab/duo/skills`. Khi không có ghi đè nào, Windows dùng `%APPDATA%\GitLab\duo\skills`, còn macOS/Linux dùng `~/.gitlab/duo/skills`. Target dự án của nó là `skills`, không phải `.gitlab/duo/skills`.

Skill ở cấp người dùng của GitLab Duo là tính năng thử nghiệm và yêu cầu `glab duo cli --enable-global-skills true` hoặc `GITLAB_ENABLE_GLOBAL_SKILLS=true`. Nó cũng đọc thư mục dùng chung `~/.agents/skills` khi skill toàn cục được bật. Chỉ sync file thôi thì chưa bật được tính năng khám phá. Xem [tài liệu Agent Skills của GitLab](https://docs.gitlab.com/user/duo_agent_platform/customize/agent_skills/).

Hãy chạy skillshare với cùng các ghi đè thư mục home gốc như công cụ đó. Đường dẫn skill tường minh trong cấu hình skillshare của bạn giữ nguyên không đổi; cấu hình riêng của từng công cụ và các thư mục gốc dùng chung thay thế như `DSH_AGENTS_HOME` yêu cầu đường dẫn target tường minh.

## Crow

Crow đọc `~/.agents/skills`, thư mục `universal`. Trong một dự án, nó đọc `.agents/skills` và thư mục `skills/` của mọi thư mục ẩn khác cho tới thư mục gốc Git. Khi `~/.agents/crow` tồn tại, `skillshare init` liệt kê Crow dưới `universal` để thư mục dùng chung chỉ sync một lần. Trong một dự án, hãy dùng `skillshare target add crow -p`.

## CUGA

CUGA chỉ đọc `.cuga/skills` khi `[skills] enabled = true` trong `settings.toml` của nó, và chỉ khi `[skills] root` giữ nguyên mặc định `cuga`. Chỉ sync file thôi thì chưa bật được tính năng khám phá. Xem [hướng dẫn cấu hình của CUGA](https://github.com/cuga-project/cuga-agent/blob/main/docs/readme/configuration-guide.md#agent-skills).

## ForgeCode

ForgeCode giữ file của nó trong `~/.forge`, nhưng dùng `~/forge` thay thế khi thư mục đó đã tồn tại. skillshare tuân theo cùng rule cho skill và `AGENTS.md`. skillshare không tuân theo `FORGE_CONFIG`, biến mà ForgeCode kiểm tra đầu tiên và dùng làm thư mục của nó; nếu bạn đặt biến này, hãy cấp cho target `forgecode` một đường dẫn skill tường minh, và cấp đường dẫn tường minh cho cả extra `AGENTS.md` dùng chung nếu bạn dùng.

## Freebuff

Freebuff CLI cũng quét `.claude/skills` trong thư mục chính của người dùng và thư mục dự án. skillshare phát hiện Freebuff qua `~/.config/manicode` hoặc đường dẫn tuyệt đối trong `FREEBUFF_CONFIG_DIR`. Freebuff bỏ qua mà không cảnh báo nếu tên thư mục không khớp với `name` của skill hoặc chứa ký tự ngoài chữ thường, chữ số và dấu gạch nối đơn giữa các phần. Với skill lồng nhau, hãy dùng `--target-naming standard` cho target đồng bộ thư mục dùng chung.

Dùng tên chính thức `freebuff` khi khởi tạo toàn cục và thiết lập dự án.

```bash
skillshare init --targets freebuff -g
skillshare target add freebuff -p
```

## Hermes

Hermes Agent 0.20.3 trở lên nạp skill của một dự án từ `.hermes/skills` và `.agents/skills` trong thư mục chứa `.git`, và chỉ sau khi bạn tin cậy repo đó: hãy chạy `hermes skills trust` trong repo một lần. Các bản phát hành trước đó không đọc thư mục dự án nào. Chỉ sync tệp thì không bật được việc phát hiện skill, và `hermes skills list` không cho biết gì về những skill mà nó đã bỏ qua. `skillshare doctor -p` cảnh báo khi dự án không phải là gốc Git, hoặc khi thư mục home của Hermes mà nó đọc (`HERMES_HOME`, hoặc `~/.hermes`) không tin cậy dự án hoặc đã tắt việc phát hiện skill của dự án. Xem [tài liệu về skill cục bộ của dự án trong Hermes](https://hermesagent.com/docs/user-guide/features/skills).

Vì Hermes đọc cả hai thư mục, một dự án có target `hermes` và `universal` sẽ đưa mỗi skill cho nó hai lần, và khi đó Hermes 1.1.2 không liệt kê bản nào. `skillshare doctor -p` báo phần chồng lấn này. Hãy chỉ giữ một trong hai target: chạy `skillshare target remove <name> -p` cho target còn lại, rồi xóa các skill mà nó để lại trong thư mục của target đó, vì việc xóa một target vẫn giữ nguyên các tệp của nó. Khi chỉ có target `hermes`, `sync -p` cũng dọn các skill mà skillshare đã để lại trong `.agents/skills`.

## JCode

JCode cũng đọc `~/.agents/skills` ở phạm vi toàn cục, và `.agents/skills` cùng `.claude/skills` trong một dự án, nên việc kiểm tra chồng lấn xử lý theo cách đó. Khi các thư mục này chứa skill trùng tên, JCode chỉ nạp một trong số đó. skillshare không tuân theo `JCODE_HOME`, biến JCode dùng cho các lần chạy trong sandbox. Nó chuyển thư mục riêng của JCode tới `$JCODE_HOME/skills` và thư mục toàn cục ở trên tới `$JCODE_HOME/external/.agents/skills`; nếu bạn đặt biến này, hãy cấp cho target `jcode` một đường dẫn skill tường minh, và hãy dự liệu việc kiểm tra chồng lấn cho JCode sẽ sai.

## Muse Code

Muse Code không có thư mục skill dự án riêng, nên target dự án của nó là `.agents/skills` dùng chung. Muse cũng đọc `~/.agents/skills`, `~/.claude/skills` và `~/.codex/skills` ở phạm vi toàn cục, cùng `.claude/skills` và `.codex/skills` trong một dự án, nên việc kiểm tra chồng lấn xử lý theo cách đó; một tùy chọn của Muse có thể tắt các thư mục `~/.claude` và `~/.codex`. Skill và agent của nó di chuyển theo `XDG_CONFIG_HOME`, giống như các máy chủ MCP của nó (xem [Các target dưới `~/.config`](#targets-under-config) và [`skillshare mcp`](../commands/mcp.md)); skillshare không tuân theo `CODEX_HOME` đối với thư mục Codex mà nó quét. Với một thư mục home Muse thứ hai, hãy thêm một target với `agent: muse` và `config_dir` đặt thành giá trị mà Muse đó đọc là `$XDG_CONFIG_HOME/muse` (xem [Một tài khoản khác của một Agent](configuration.md#agent-config-dir)); target đó nhận skill, agent, máy chủ MCP và hook, cùng plugin khi `data_dir` được đặt thành giá trị nó đọc là `$XDG_DATA_HOME/muse`. Hãy chạy skillshare từ một shell mà `XDG_CONFIG_HOME` không phải của thư mục home đó, vì target `muse` thông thường cũng sẽ chuyển tới đó. Hook của nó được trình bày trong [`skillshare hooks`](../commands/hooks.md#native-destinations); plugin của nó, chỉ ở chế độ toàn cục, được trình bày trong [`skillshare plugin`](../commands/plugin.md). Xem [hướng dẫn mở rộng Muse Code](https://dev.meta.ai/docs/muse-code/extending).

## Xum

Trước bản 0.28.3, Xum có tên là Mux. Ở lần khởi động đầu tiên, nó chuyển `~/.mux` sang `~/.xum`, và chỉ làm vậy khi `~/.xum` chưa tồn tại. Vì thế, khi bạn có `~/.mux` mà chưa có `~/.xum`, target `xum` dùng `~/.mux/skills`. Target `mux` bạn đã có vẫn hoạt động, và dự án liệt kê `mux` vẫn giữ thư mục `.mux/skills`, thư mục mà Xum vẫn đọc. Đường dẫn đã lưu trong `config.yaml` không di chuyển. Sau khi Xum đã chuyển cài đặt của bạn sang `~/.xum`, hãy đổi đường dẫn skill của target `mux` thành `~/.xum/skills` rồi chạy `skillshare sync`.

## Các target dưới `~/.config` {#targets-under-config}

Một số công cụ chuyển thư mục `~/.config` của chúng tới `$XDG_CONFIG_HOME` khi biến đó được đặt thành một đường dẫn tuyệt đối. Với các target này, skillshare chuyển skill, agent, file chỉ dẫn và các thư mục được quét theo cùng:

| Target | Thư mục di chuyển | Nền tảng |
|--------|-------------------|-----------|
| `crush` | `crush`, `agents` | Tất cả |
| `goose` | `goose` | Linux, macOS |
| `kilocode` | `kilo` | Tất cả |
| `muse` | `muse` | Tất cả |
| `opencode` | `opencode` | Tất cả |
| `zed` | `zed` | Linux |

Hãy chạy skillshare với cùng `XDG_CONFIG_HOME` như công cụ đó, và cùng các biến thư mục bên dưới. skillshare giữ nguyên đường dẫn `~/.config` của Amp và Devin, những công cụ chưa được xác nhận là có chuyển thư mục skill của chúng hay không, của Kimi và Kimchi, những công cụ không chuyển chúng, và của `~/.config/agents/skills` của Goose. Đường dẫn skill hoặc agent trong `config.yaml` trùng với mặc định của target (dưới `~/.config`, hoặc một thư mục trong bảng bên dưới như `~/.claude/skills`) cũng di chuyển theo; mọi đường dẫn khác giữ nguyên vị trí bạn đã đặt. Đường dẫn skill OMP đã lưu luôn giữ nguyên. Khi `skillshare init`, `target add` hoặc dashboard thêm một target trong lúc một trong các biến này đang được đặt, nó lưu mặc định thay vì thư mục mà biến chỉ tới, để target tiếp tục tuân theo biến đó. Lần sync tiếp theo sẽ liên kết skill trong thư mục mới và giữ nguyên thư mục cũ như cũ. Ở chế độ symlink, lần sync đó trước hết sao lưu rồi chuyển các skill đã có trong thư mục mới vào source, nên mọi target đều nhận được chúng. Các chỉ dẫn và hướng dẫn bộ nhớ đã ghi trong thư mục cũ cũng được giữ lại; để xóa chúng, hãy mở dashboard khi không đặt biến.

### Biến thư mục riêng của từng công cụ {#tool-folder-variables}

Nhiều công cụ đọc một biến riêng chỉ định thư mục của chúng. Với các công cụ ở trên, biến này được ưu tiên hơn `XDG_CONFIG_HOME`. skillshare tuân theo biến đó khi nó là đường dẫn tuyệt đối. Goose bỏ qua giá trị tương đối, Freebuff và Letta Code từ chối giá trị đó, còn các công cụ khác đọc giá trị tương đối từ nơi chúng khởi động, điều skillshare không thể biết, nên hãy cấp đường dẫn tuyệt đối:

| Biến | Target | Thứ di chuyển |
|----------|--------|------------|
| `CLAUDE_CONFIG_DIR` | `claude` | Skill, agent, `CLAUDE.md` và rules đi tới thư mục của biến thay vì `~/.claude` |
| `CODEX_HOME` | `codex` | `AGENTS.md` và `~/.codex/skills` được quét đi tới thư mục của biến. Skill vẫn ở `~/.agents/skills`, nơi Codex vẫn đọc |
| `COPILOT_HOME` | `copilot` | Skill, agent và `copilot-instructions.md` đi tới thư mục của biến thay vì `~/.copilot` |
| `GROK_HOME` | `grok` | Skill, `AGENTS.md` và rules đi tới thư mục của biến thay vì `~/.grok` |
| `HERMES_HOME` | `hermes` | Skill đi tới thư mục của biến thay vì `~/.hermes` |
| `KIMI_CODE_HOME` | `kimi-code` | Skill và `AGENTS.md` đi tới thư mục của biến thay vì `~/.kimi-code` |
| `CONTINUE_GLOBAL_DIR` | `continue` | Skill đi tới thư mục của biến thay vì `~/.continue` |
| `LETTA_CONFIG_DIR` | `letta` | Skill đi tới thư mục của biến thay vì `~/.letta` |
| `VIBE_HOME` | `vibe` | Skill và `AGENTS.md` đi tới thư mục của biến thay vì `~/.vibe` |
| `OPENCODE_CONFIG_DIR` | `opencode` | Skill, agent và `AGENTS.md` đi tới thư mục của biến thay vì `~/.config/opencode` |
| `PI_CODING_AGENT_DIR` | `pi`, `omp` | Skill, `AGENTS.md` và `APPEND_SYSTEM.md` đi tới thư mục của biến thay vì `~/.pi/agent` và `~/.omp/agent`. Cả hai công cụ đều đọc biến này, nên khi bật cả hai target, chúng [dùng chung thư mục đó](#oh-my-pi-omp) |
| `KILO_CONFIG_DIR` | `kilocode` | `AGENTS.md` đi tới thư mục của biến. Skill vẫn ở `~/.kilo/skills`, nơi Kilo vẫn đọc |
| `FREEBUFF_CONFIG_DIR` | `freebuff` | Chỉ thay đổi thư mục dùng để phát hiện công cụ. Skill vẫn ở `~/.agents/skills` |
| `GOOSE_PATH_ROOT` | `goose` | `.goosehints` và `~/.config/goose/skills` được quét đi tới `<GOOSE_PATH_ROOT>/config`, trên mọi nền tảng. Skill vẫn ở `~/.agents/skills` |
| `CRUSH_SKILLS_DIR` | `crush` | Skill đi tới thư mục của biến, thư mục này có thể bắt đầu bằng `~` hoặc một biến như `$HOME`. Crush không đọc thư mục skill toàn cục nào khác |

Khi không có `CRUSH_SKILLS_DIR`, cài đặt `options.global_skills_paths` của Crush cũng thay thế các thư mục skill mặc định của nó. skillshare đọc cài đặt đó từ cấu hình mà Crush đọc ở bất cứ nơi nào nó khởi động: `/etc/crush/crush.json` ngoài Windows, `crush.json` và `crushrc` toàn cục (trong `CRUSH_GLOBAL_CONFIG` khi biến đó được đặt), `crush.json` trong thư mục dữ liệu của Crush (`CRUSH_GLOBAL_DATA`, nếu không thì `XDG_DATA_HOME/crush`, nếu không nữa thì `~/.local/share/crush`, hoặc `%LOCALAPPDATA%\crush` trên Windows), và các script trong thư mục `plugins` toàn cục của nó. Skill đi tới thư mục skill riêng của Crush (`~/.config/crush/skills`, hoặc dưới `XDG_CONFIG_HOME`) khi danh sách bao gồm thư mục đó, ngược lại đi tới thư mục đầu tiên trong danh sách. skillshare không chạy `crushrc` hay plugin. Nó chỉ đọc các dòng `option global-skill-path` thuần ở cấp cao nhất của chúng xuất hiện trước bất kỳ dòng nào có thể `exit` hoặc `return`. Nó bỏ qua mọi dòng khác, chẳng hạn dòng trong một điều kiện, vòng lặp hay hàm, hoặc dòng mà thư mục của nó cần một lệnh hay một biến do script đặt, và một script mà nó không phân tích được; hãy đặt đường dẫn `skills` tường minh trên target khi một dòng như vậy đặt thư mục. `crush.json`, `crushrc` và plugin riêng của một dự án chỉ áp dụng ở nơi Crush khởi động, nên chúng không làm target di chuyển. Khi một trong số đó đặt danh sách, hãy thêm thư mục của target vào danh sách, nếu không Crush sẽ không đọc skill của bạn trong dự án đó.

Khi `CLAUDE_CONFIG_DIR`, `CODEX_HOME` hoặc `OPENCODE_CONFIG_DIR` trỏ tới `config_dir` của một [tài khoản](configuration.md#agent-config-dir) của công cụ đó, shell thuộc về tài khoản đó, nên target `claude`, `codex` hoặc `opencode` thông thường giữ thư mục riêng của công cụ. `PI_CODING_AGENT_DIR` cũng hoạt động như vậy: khi nó trỏ tới một tài khoản của Pi hoặc OMP, cả `pi` và `omp` đều giữ thư mục riêng của mình.

## Alias

Một số target có tên thay thế để tương thích ngược hoặc cho tiện lợi:

| Alias | Phân giải thành | Ghi chú |
|-------|-------------|-------|
| `agents` | `universal` | Tên cũ |
| `claude-code` | `claude` | Tên cũ |
| `claw-code` | `claw` | Tên sản phẩm đầy đủ |
| `crow-cli` | `crow` | Tên sản phẩm đầy đủ |
| `aider-desk` | `aiderdesk` | Biến thể có dấu gạch nối |
| `codearts-agent` | `codearts` | Có hậu tố agent |
| `code-studio` | `codestudio` | Biến thể có dấu gạch nối |
| `command-code` | `commandcode` | Biến thể có dấu gạch nối |
| `devin-terminal` | `devin` | Có hậu tố terminal |
| `deep-agents` | `deepagents` | Biến thể có dấu gạch nối |
| `factory` | `droid` | Thương hiệu / tên thư mục cấu hình |
| `forge-code` | `forgecode` | Biến thể có dấu gạch nối |
| `codebuff` | `freebuff` | Codebuff |
| `gemini-cli` | `gemini` | Có hậu tố CLI |
| `github-copilot` | `copilot` | Tên sản phẩm đầy đủ |
| `iflow-cli` | `iflow` | Có hậu tố CLI |
| `kilo` | `kilocode` | Tên ngắn |
| `kimi-cli` | `kimi` | Có hậu tố CLI |
| `kiro-cli` | `kiro` | Có hậu tố CLI |
| `mistral-vibe` | `vibe` | Tên sản phẩm đầy đủ |
| `mux` | `xum` | Tên cũ |
| `oh-my-pi` | `omp` | Tên sản phẩm đầy đủ |
| `purecode-ai` | `purecode` | Biến thể có dấu gạch nối |
| `qwen-code` | `qwen` | Có hậu tố code |
| `rovo-dev` | `rovodev` | Biến thể có dấu gạch nối |
| `tabnine-cli` | `tabnine` | Có hậu tố CLI |
| `zenflow` | `zencoder` | Tên sản phẩm đầy đủ |

Dùng tên nào cũng được khi chọn một target cho skill. Hai lệnh dự án sau tương đương nhau.

```bash
skillshare target add -p claude           # tên chuẩn
skillshare target add -p claude-code      # alias — cùng kết quả
```

Target mới dùng tên chuẩn. Tên khớp chính xác trong cấu hình hiện có được ưu tiên. ID client MCP cũng được ưu tiên, nên `factory` chọn Factory cho MCP và `droid` cho skill.

---

## Kiểm tra đường dẫn của target

Với bất kỳ target nào, hãy chạy:

```bash
skillshare target <name>
```

---

## Target tùy chỉnh

Không thấy AI CLI của bạn? Hãy thêm thủ công:

```bash
skillshare target add myapp ~/.myapp/skills
```

Xem [Thêm target tùy chỉnh](./adding-custom-targets.md) để biết chi tiết.

---

## Liên quan

- [Thêm target tùy chỉnh](./adding-custom-targets.md) — Thêm các công cụ chưa được hỗ trợ
- [Cấu hình](./configuration.md) — Tham chiếu file cấu hình
- [Lệnh: target](/docs/reference/commands/target) — Lệnh target
