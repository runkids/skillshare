---
sidebar_position: 1
description: Tài liệu tham chiếu cho skillshare target, lệnh thêm, loại bỏ, liệt kê và cấu hình target sync, bao gồm chế độ sync, cách đặt tên và bộ lọc include hoặc exclude.
---

# target

Quản lý target sync (thư mục skill của AI CLI).

```bash
skillshare target add <name> <path>    # Thêm một target
skillshare target remove <name>        # Loại bỏ một target
skillshare target list                 # Liệt kê mọi target
skillshare target <name>               # Hiển thị thông tin target
skillshare target <name> --mode merge  # Đổi chế độ sync
skillshare target <name> --target-naming standard  # Đổi cách đặt tên
skillshare target <name> --skills=false    # Ngừng sync skill
```

## Khi nào nên dùng {#when-to-use}

- Thêm một target AI CLI mới sau khi cài đặt một công cụ mới
- Loại bỏ một target bạn không còn dùng
- Đổi chế độ sync (`merge`, `copy`, hoặc `symlink`) cho một target
- Đổi cách đặt tên target (`flat`, `standard`, hoặc `prefixed`) cho một target
- Tinh chỉnh tương thích theo từng target thay vì ép một chế độ toàn cục
- Thiết lập bộ lọc include/exclude để sync skill chọn lọc
- Ngừng sync skill tới một công cụ đã đọc thư mục của target khác, trong khi vẫn giữ agent, server MCP và chỉ dẫn (instructions) của nó được quản lý

## Lệnh con {#subcommands}

### target add

Ở chế độ toàn cục, CLI lưu đường dẫn target tương đối thành đường dẫn tuyệt đối từ thư mục hiện tại của bạn. Trong dashboard hoặc file cấu hình, hãy dùng đường dẫn tuyệt đối hoặc bắt đầu bằng `~/`.

Thêm một target mới cho việc sync skill.

```bash
skillshare target add windsurf ~/.codeium/windsurf/skills
```

Lệnh kiểm chứng:
- Đường dẫn tồn tại hoặc thư mục cha tồn tại
- Đường dẫn trông giống một thư mục skill
- Tên target là duy nhất

Thêm `--no-skills` để thêm một target mà không sync skill tới nó. Agent, server MCP và chỉ dẫn của nó vẫn được quản lý, và thư mục skill không cần tồn tại:

```bash
skillshare target add gemini ~/.gemini/skills --no-skills
# Added target: gemini -> ~/.gemini/skills (skills off)
```

Xem [Bật hoặc tắt skill](#skills-off).

#### Một tài khoản khác của một Agent {#another-account}

Nếu bạn chạy tài khoản thứ hai của một Agent từ thư mục cấu hình riêng của nó, chẳng hạn Claude Code với `CLAUDE_CONFIG_DIR=~/.claude-work`, Codex với `CODEX_HOME`, OpenCode với `OPENCODE_CONFIG_DIR` hoặc Pi với `PI_CODING_AGENT_DIR`, hãy thêm thư mục đó làm một target. Skillshare suy ra đường dẫn skill và agent từ đó:

```bash
skillshare target add claude-work --agent claude --config-dir ~/.claude-work
# Added target: claude-work -> ~/.claude-work/skills
```

Thêm bao nhiêu tài khoản bạn có, mỗi tài khoản dưới tên riêng. Tên đó cũng hoạt động như một [target MCP](./mcp.md#accounts), nên một lần sync chạm tới skill, agent và server MCP của mọi tài khoản.

Nếu tài khoản chạy một CLI tương thích, chẳng hạn omo cho Pi, `--cli` khiến các [lệnh plugin](./plugin.md#accounts) của nó và [`skillshare run`](./run.md) dùng CLI đó:

```bash
skillshare target add omo --agent pi --config-dir ~/.omo/agent --cli omo
```

Một tài khoản Muse chỉ giữ plugin của nó tách khỏi của bạn với `--data-dir`, thư mục mà Muse của tài khoản đó đọc dưới dạng `$XDG_DATA_HOME/muse`. Với nó, tài khoản cũng là một [target plugin](./plugin.md#accounts):

```bash
skillshare target add muse-work --agent muse --config-dir ~/.muse-work/muse --data-dir ~/.local/share/muse-work/muse
```

`--agent` chấp nhận `claude` (`CLAUDE_CONFIG_DIR`), `codex` (`CODEX_HOME`), `opencode` (`OPENCODE_CONFIG_DIR`), `pi` và `omp` (cả hai dùng `PI_CODING_AGENT_DIR`), và `muse` (thư mục Muse đọc dưới dạng `$XDG_CONFIG_HOME/muse`). Một tài khoản Codex, OpenCode, Pi, OMP hoặc Muse sync skill của nó tới `<config_dir>/skills`; Claude, OpenCode và Muse cũng có thư mục agent. Tài khoản Muse hỗ trợ skill, agent, MCP và hook, và plugin khi chúng có `--data-dir`. Tài khoản OMP hỗ trợ skill, chỉ dẫn, file, MCP và hook mã gốc, và plugin khi `config_dir` là thư mục agent của một hồ sơ có tên, `~/.omp/profiles/<name>/agent`. Thư mục phải là tuyệt đối hoặc bắt đầu bằng `~`, không được là thư mục mặc định của Agent, và không thể được hai target dùng chung.

Loại bỏ một target như vậy không bao giờ thất bại vì MCP: nếu `mcp.targets` hoặc `targets` của một server vẫn nêu tên nó, `skillshare target remove` loại bỏ target và cảnh báo bạn cũng hãy bỏ tên đó ở đó.

Nếu bạn loại bỏ tài khoản `work`, hãy kiểm tra cảnh báo về binding plugin và target MCP. Chạy `skillshare plugin remove review --target work -g` để chỉ bỏ binding đó. Điều này để yên bản cài đặt gốc của tài khoản trước đây. Với mỗi server MCP bị ảnh hưởng, chạy `skillshare mcp edit docs --target cursor -g` để gán lại nó hoặc `skillshare mcp remove docs -g` để loại bỏ nó. Thay tên ví dụ bằng tên của bạn. Nếu `mcp.targets` bao gồm `work`, hãy loại bỏ nó ở đó trước. Hoàn tất mọi sửa chữa trước khi sync.

### target remove

Loại bỏ một target và khôi phục skill và agent của nó thành file thông thường.

```bash
skillshare target remove cursor           # Loại bỏ một target
skillshare target remove --all            # Loại bỏ mọi target
skillshare target remove cursor --dry-run # Xem trước
skillshare target remove cursor --force   # Thư mục source đã mất hẳn
```

**Điều gì xảy ra:**
1. Tạo backup của target
2. Phát hiện chế độ sync:
   - **Chế độ symlink:** Loại bỏ symlink thư mục, sao chép nội dung source trở lại thành một thư mục thật.
   - **Chế độ merge:** Chỉ loại bỏ symlink trỏ tới source (theo tiền tố đường dẫn), sao chép mỗi skill trở lại thành file thật. Skill cục bộ (không phải symlink) được giữ nguyên.
   - **Chế độ copy:** Loại bỏ `.skillshare-manifest.json`. Bản sao được quản lý và skill cục bộ được giữ nguyên thành thư mục thông thường.
3. Loại bỏ target khỏi cấu hình

Nếu một skill không sao chép được ở bước 2, các liên kết và target ở lại, và lệnh thoát với lỗi. `--all` vẫn loại bỏ các target không thất bại.

Nếu thư mục source, hoặc một thư mục trong đó như thư mục bạn đã thêm bằng [`link`](/docs/reference/commands/link), không khả dụng hoặc trống, ví dụ vì ổ đĩa của nó chưa kết nối, skill của nó không sao chép trở lại được. Một target liên kết tới nó giữ các liên kết và cài đặt của nó, và lệnh thoát với lỗi. Hãy làm source khả dụng trở lại, hoặc thêm `--force` để loại bỏ các liên kết và target mà không sao chép những skill đó. Ở chế độ `symlink`, thư mục source trống của một dự án mới, mà `config.yaml` của nó không liệt kê skill nào, chỉ có nghĩa là nó chưa có skill, nên target được loại bỏ.

Nếu một target khác ghi vào cùng thư mục skill, chẳng hạn `codex` và `universal` trong `~/.agents/skills`, bước 2 bị bỏ qua: skill vẫn được liên kết cho target đó, và chỉ target bị loại bỏ rời khỏi cấu hình.

Nếu thư mục skill là liên kết của một công cụ khác (trình quản lý dotfiles), liên kết ở lại và bước 2 chạy trong thư mục nó dẫn tới. Một target mà thư mục của nó dẫn tới cùng thư mục như của một target khác được tính là dùng chung nó.

Khi [tắt skill](#skills-off), bước 2 bỏ qua thư mục skill của target.

Các liên kết agent được thay bằng bản sao riêng, trừ khi target khác dùng chung thư mục agent hoặc thư mục đó là nguồn agent. Việc tắt skill hoặc dùng chung thư mục skill không ảnh hưởng đến agent.

Nếu không thể tách skill hoặc sao chép agent, lệnh báo lỗi và giữ target trong cấu hình. Nếu không thể thay liên kết agent sau khi lưu, lệnh báo lỗi nhưng target đã bị xóa. Nếu nguồn agent không truy cập được hoặc trống, hãy kết nối lại hoặc dùng `--force` để xóa liên kết mà không sao chép.

Nếu công cụ của một target khác cũng đọc thư mục, chẳng hạn goose đọc `.claude/skills` của một dự án, nó vẫn tiếp tục tải các skill bước 2 để lại ở đó, vốn không còn đi theo source của bạn nữa. `target remove` cảnh báo những target nào đọc chúng, và `--dry-run` hiển thị cùng cảnh báo trước; hãy xóa chúng nếu những công cụ đó không nên tải chúng.

### target list

Liệt kê mọi target đã cấu hình.

```bash
skillshare target list                 # TUI tương tác (mặc định trên TTY)
skillshare target list --no-tui        # Đầu ra văn bản thuần
skillshare target list --json          # Đầu ra JSON cho CI/script
```

#### TUI tương tác {#interactive-tui}

Trên một TTY, `target list` mở một khung nhìn tương tác: các target ở bên trái, và đường dẫn, chế độ cùng bộ lọc của target được chọn ở bên phải. Từ đó bạn có thể đổi chế độ sync, cách đặt tên, và bộ lọc include/exclude của một target, hoặc loại bỏ nó (được backup và hủy liên kết, giống `target remove`). Các phím được liệt kê ở cuối màn hình.

Thay đổi được lưu vào cấu hình ngay lập tức. Chạy `skillshare sync` để áp dụng chúng.

Dùng `--no-tui` để bỏ qua TUI và in văn bản thuần thay vào đó:

```
claude
  Skills    ~/.claude/skills  merge · flat · merged · 43 shared
  Agents    ~/.claude/agents  merge · 2/2 linked

cursor
  Skills    ~/.cursor/skills  merge · flat · merged · 43 shared, 1 local
  Agents    ~/.cursor/agents  merge · 2/2 linked

codex
  Skills    ~/.agents/skills  symlink · flat · linked

3 targets
```

#### Đầu ra JSON {#json-output}

```bash
skillshare target list --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "path": "~/.claude/skills",
      "mode": "merge",
      "targetNaming": "flat",
      "include": [],
      "exclude": [],
      "skillsEnabled": true
    },
    {
      "name": "cursor",
      "path": "~/.cursor/skills",
      "mode": "merge",
      "targetNaming": "standard",
      "include": [],
      "exclude": [],
      "skillsEnabled": true
    }
  ]
}
```

`warning` chỉ được thêm khi cấu hình của target có lỗi: sync sẽ từ chối target, ví dụ cách đặt tên `prefixed` ngoài chế độ `copy`, hoặc `skillshare run` không thể khởi động target vì một mục `unset_env` không phải là tên biến.

Một target là [một tài khoản khác của một Agent](/docs/reference/targets/configuration#agent-config-dir) còn có những gì một script cần để tự khởi động Agent đó:

```json
{
  "name": "claude-work",
  "agent": "claude",
  "configDir": "/home/me/.claude-work",
  "env": { "CLAUDE_CONFIG_DIR": "/home/me/.claude-work" },
  "unsetEnv": ["ANTHROPIC_API_KEY"]
}
```

| Trường | Mô tả |
|-------|-------------|
| `agent`, `configDir` | Agent và thư mục của tài khoản, dưới dạng đường dẫn tuyệt đối |
| `cli`, `dataDir` | `cli` và `data_dir` của target, khi được đặt |
| `env` | Các biến cần đặt. Tài khoản OpenCode không có trường này, vì chỉ riêng biến đó có thể mở nhầm tài khoản; hãy khởi động nó bằng [`skillshare run`](/docs/reference/commands/run) |
| `unsetEnv` | Các biến cần gỡ trước khi đặt `env`, gồm cả [`unset_env`](/docs/reference/commands/run#unset-env) của target. Target thông thường có `unset_env` cũng có trường này |

Để khởi động Agent từ terminal, hãy dùng [`skillshare run`](/docs/reference/commands/run).

### target info / cài đặt {#target-info--settings}

Hiển thị chi tiết target hoặc đổi cài đặt.

```bash
# Hiển thị thông tin
skillshare target claude

# Đổi chế độ
skillshare target claude --mode symlink
skillshare target claude --mode merge

# Đổi cách đặt tên target
skillshare target claude --target-naming standard
skillshare target claude --target-naming flat

skillshare sync  # Áp dụng thay đổi
```

## Các chế độ sync {#sync-modes}

| Chế độ | Hành vi |
|------|----------|
| `merge` | Mỗi skill được tạo symlink riêng. Giữ nguyên skill cục bộ. **Mặc định.** |
| `copy` | Mỗi skill được sao chép thành file thật. Cho AI CLI không đi theo symlink được. |
| `symlink` | Toàn bộ thư mục là một symlink. Bản sao chính xác ở mọi nơi. |

`target --mode` là bề mặt kiểm soát tương thích chính. Hãy giữ mặc định toàn cục của bạn đơn giản, rồi chỉ ghi đè ở nơi cần.

## Cách đặt tên target {#target-naming}

| Cách đặt tên | Hành vi |
|--------|----------|
| `flat` | Skill lồng nhau được làm phẳng bằng dấu phân cách `__` (ví dụ `frontend__dev`). **Mặc định.** |
| `standard` | Dùng trực tiếp trường `name` trong SKILL.md (ví dụ `dev`). Tuân theo [đặc tả Agent Skills](https://agentskills.io/specification). |
| `prefixed` | Chỉ chế độ `copy`. Giống `standard`, nhưng `name:` không cần khớp thư mục, và một skill bên trong tracked repo được đặt tên `<repo>-<name>`, trong thư mục và trong `name:` của bản sao (ví dụ `mattpocock-skills-prototype`). |

`target --target-naming` kiểm soát cách thư mục skill được đặt tên trong target. Ở chế độ `standard` và `prefixed`, skill có tên không hợp lệ bị cảnh báo và bỏ qua, và skill trùng tên sync dưới tên đường dẫn đầy đủ của chúng. `flat` và `standard` bị bỏ qua ở chế độ `symlink`. `--target-naming prefixed` bị từ chối trừ khi target sync skill ở chế độ `copy`, và `--mode` từ chối rời chế độ `copy` trong khi target dùng `prefixed`. Để chuyển cả hai cùng lúc, hãy truyền chúng cùng nhau: `skillshare target cursor --mode copy --target-naming prefixed`. `--mode`, `--agent-mode` và `--target-naming` có thể kết hợp theo cách này: chúng được kiểm tra cùng nhau và lưu một lần, và một giá trị target đã có được báo là không đổi. Chúng không thể kết hợp với `--skills` hoặc các flag include/exclude; hãy chạy những thứ đó thành lệnh riêng. Xem [Cách đặt tên target](/docs/understand/sync-modes#target-naming).

```bash
# Đặt target sang chế độ copy (cho Cursor, Copilot CLI, v.v.)
skillshare target cursor --mode copy
skillshare sync  # Áp dụng thay đổi
```

### Ví dụ chiến lược hỗn hợp {#mixed-strategy-example}

```bash
# Giữ hành vi merge mặc định cho hầu hết target
skillshare target claude --mode merge

# Ưu tiên tương thích cho một target
skillshare target cursor --mode copy

# Gương chính xác cho một target khác
skillshare target codex --mode symlink

skillshare sync
```

## Bộ lọc target (include/exclude) {#target-filters-includeexclude}

Quản lý bộ lọc include/exclude theo từng target cho cả skill và agent từ CLI:

```bash
# Skill
skillshare target claude --add-include "team-*"
skillshare target claude --add-exclude "_legacy*"
skillshare target claude --remove-include "team-*"
skillshare target claude --remove-exclude "_legacy*"

# Agent
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare target claude --remove-agent-include "team-*"
skillshare target claude --remove-agent-exclude "draft-*"
```

Sau khi đổi bộ lọc, chạy `skillshare sync` để áp dụng.

Bộ lọc hoạt động ở **chế độ `merge` và `copy`**. Pattern dùng cú pháp Go `filepath.Match` (`*`, `?`, `[...]`). Ở chế độ `symlink`, bộ lọc bị bỏ qua.

Bộ lọc agent chỉ khả dụng cho target có đường dẫn agent, từ định nghĩa target tích hợp sẵn hoặc ghi đè `agents.path` tường minh trong cấu hình.

Xem [Cấu hình](/docs/reference/targets/configuration#include--exclude-target-filters) để có bảng tra cứu pattern và kịch bản.

:::tip
Bộ lọc target là một trong ba lớp lọc. Xem [Tham chiếu lọc](/docs/reference/filtering) để biết cách chúng tương tác với `.skillignore` và `targets` trong SKILL.md.
:::

## Bật hoặc tắt skill {#skills-off}

Một số công cụ đọc skill từ thư mục của target khác cũng như của chính chúng. Pi, ví dụ, đọc `~/.pi/agent/skills` và cả `~/.agents/skills`, thư mục của target `universal`. Sync skill vào cả hai khiến Pi tìm thấy mỗi skill hai lần: Pi giữ cái đầu tiên và cảnh báo về cái còn lại, và một số công cụ liệt kê cả hai. Tắt skill cho target đó, và skillshare vẫn tiếp tục quản lý agent, server MCP và chỉ dẫn của nó nhưng để yên thư mục skill của nó:

```bash
skillshare target pi --skills=false --dry-run   # Xem trước
skillshare target pi --skills=false
```

```
✓ Removed   2 links  alpha, beta
  Kept      1 local skill  my-notes

✓ Skills off for pi
  Agents, MCP servers and instructions are still managed
```

Tắt skill lưu `skills.enabled: false` trong cấu hình, rồi dọn thư mục:

- **Chế độ merge:** loại bỏ các liên kết trỏ vào source. Skill của riêng bạn ở lại.
- **Chế độ symlink:** loại bỏ liên kết của thư mục tới source, không bao giờ loại bỏ thứ nó trỏ tới.
- **Chế độ copy:** giữ các bản sao, vì chúng là thư mục thật bạn có thể đã sửa, và liệt kê chúng riêng. Công cụ vẫn tải chúng, nên nếu nó đọc cùng skill từ thư mục khác, hãy tự xóa các bản sao:

  ```
  ! Kept      2 copied skills  alpha, beta

  ✓ Skills off for pi
    The tool still loads these copies; delete them if it reads the same skills elsewhere
    Agents, MCP servers and instructions are still managed
  ```

- **Thư mục liên kết:** nếu thư mục skill là symlink của riêng bạn tới một thư mục khác, symlink ở lại và các liên kết trỏ vào source bị loại bỏ khỏi thư mục đó.
- **Thư mục dùng chung:** nếu một target đang bật ghi vào cùng thư mục, trực tiếp hoặc qua symlink, không gì bị loại bỏ.

Từ đó trở đi, `sync`, `diff`, `status` và `doctor` bỏ qua skill của target; `status` và `sync` hiển thị nó là `skills off`. Bật skill trở lại bằng `--skills=true`; lần `skillshare sync` tiếp theo sync chúng lại.

`--skills` không thể kết hợp với flag include/exclude trong một lệnh; hãy chạy chúng riêng. Nó hoạt động giống vậy ở chế độ dự án (`-p`).

Trong dashboard web, tắt công tắc **Sync skills to** ở đầu tab Skills của target. Trước khi bất cứ thứ gì bị loại bỏ, nó liệt kê những gì đi và những gì ở lại, và cảnh báo khi công cụ khác đọc cùng thư mục.

## Tùy chọn {#options}

### target add

| Flag | Mô tả |
|------|-------------|
| `--agent <agent>` | Thêm [một tài khoản khác](#another-account) của Agent này thay vì một đường dẫn. Đi cùng `--config-dir` |
| `--config-dir <dir>` | Thư mục cấu hình tài khoản đó dùng |
| `--cli <executable>` | Chạy lệnh plugin của tài khoản đó, và khởi động nó bằng `skillshare run`, qua CLI tương thích này thay vì của Agent. Một tên trên `PATH` hoặc một đường dẫn tuyệt đối |
| `--data-dir <dir>` | Cho một tài khoản Muse: thư mục Muse của nó đọc dưới dạng `$XDG_DATA_HOME/muse`, đặt tên `muse`. Khiến tài khoản thành một target plugin |
| `--no-skills` | Thêm target với [skill tắt](#skills-off) |

### target remove

| Flag | Mô tả |
|------|-------------|
| `--all, -a` | Xóa tất cả target. Không thể dùng cùng với tên target. |
| `--dry-run, -n` | Xem trước mà không thực hiện thay đổi |
| `--force, -f` | Loại bỏ target ngay cả khi một thư mục source không khả dụng hoặc trống; skill của nó không được sao chép trở lại và các liên kết agent của nó bị gỡ mà không có bản sao |

### target list

| Flag | Mô tả |
|------|-------------|
| `--json` | Đầu ra dạng JSON |
| `--no-tui` | Tắt TUI tương tác, dùng đầu ra văn bản thuần |

### target info / cài đặt {#target-info--settings-1}

| Flag | Mô tả |
|------|-------------|
| `--mode, -m <mode>` | Đặt chế độ sync (`merge`, `copy`, hoặc `symlink`) |
| `--agent-mode <mode>` | Đặt chế độ sync agent (`merge`, `copy`, hoặc `symlink`) |
| `--target-naming <naming>` | Đặt cách đặt tên target (`flat`, `standard`, hoặc `prefixed`; `prefixed` cần chế độ `copy`) |
| `--skills <true\|false>` | Bật hoặc tắt sync skill ([bật hoặc tắt](#skills-off)); cũng `--skills=false` |
| `--dry-run, -n` | Với `--skills=false`, xem trước những gì sẽ bị loại bỏ |
| `--add-include <pattern>` | Thêm một pattern bộ lọc include |
| `--add-exclude <pattern>` | Thêm một pattern bộ lọc exclude |
| `--remove-include <pattern>` | Loại bỏ một pattern bộ lọc include |
| `--remove-exclude <pattern>` | Loại bỏ một pattern bộ lọc exclude |
| `--add-agent-include <pattern>` | Thêm một pattern bộ lọc include agent |
| `--add-agent-exclude <pattern>` | Thêm một pattern bộ lọc exclude agent |
| `--remove-agent-include <pattern>` | Loại bỏ một pattern bộ lọc include agent |
| `--remove-agent-exclude <pattern>` | Loại bỏ một pattern bộ lọc exclude agent |

## AI CLI được hỗ trợ {#supported-ai-clis}

skillshare tự động phát hiện những CLI này trong `init`:

| CLI | Đường dẫn mặc định |
|-----|-------------|
| Claude Code | `~/.claude/skills` |
| Cursor | `~/.cursor/skills` |
| OpenCode | `~/.config/opencode/skills` |
| Windsurf | `~/.codeium/windsurf/skills` |
| Codex | `~/.agents/skills` |
| Antigravity (app) | `~/.gemini/config/skills` |
| Antigravity CLI | `~/.gemini/antigravity-cli/skills` |
| Gemini CLI | `~/.gemini/skills` |
| Amp | `~/.config/agents/skills` |
| ... và hơn 45 nữa | Xem [target được hỗ trợ](/docs/reference/targets/supported-targets) |

## Ví dụ {#examples}

```bash
# Thêm target tùy chỉnh
skillshare target add my-tool ~/my-tool/skills

# Kiểm tra trạng thái target
skillshare target claude

# Chuyển sang chế độ copy (cho AI CLI không đọc được symlink)
skillshare target cursor --mode copy
skillshare sync

# Chuyển sang chế độ symlink
skillshare target claude --mode symlink
skillshare sync

# Cấu hình chế độ sync agent
skillshare target claude --agent-mode copy
skillshare sync

# Thêm/loại bỏ bộ lọc skill
skillshare target claude --add-include "team-*"
skillshare target claude --add-exclude "_legacy*"
skillshare target claude --remove-include "team-*"
skillshare sync

# Thêm/loại bỏ bộ lọc agent
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare sync

# Loại bỏ target (restore skill)
skillshare target remove cursor
```

## Chế độ dự án {#project-mode}

Quản lý target cho dự án hiện tại:

```bash
skillshare target add windsurf -p                                # Thêm target đã biết
skillshare target add custom ./tools/ai/skills -p                # Thêm đường dẫn tùy chỉnh
skillshare target remove cursor -p                                # Loại bỏ target
skillshare target list -p                                         # Liệt kê target dự án
skillshare target claude -p                                  # Hiển thị thông tin target
skillshare target claude --add-include "team-*" -p          # Thêm bộ lọc
skillshare target claude --add-agent-include "team-*" -p    # Thêm bộ lọc agent
```

### Khác biệt thế nào {#how-it-differs}

| | Toàn cục | Dự án (`-p`) |
|---|---|---|
| Cấu hình | `~/.config/skillshare/config.yaml` | `.skillshare/config.yaml` |
| Đường dẫn | Tuyệt đối (ví dụ `~/.claude/skills`) | Tương đối hoặc tuyệt đối (ví dụ `.claude/skills`) |
| Chế độ sync | `merge`, `copy`, hoặc `symlink` | `merge`, `copy`, hoặc `symlink` (mặc định `merge`) |
| Đổi chế độ | Flag `--mode` | Flag `--mode` |

### Ví dụ danh sách target dự án {#project-target-list-example}

```
claude
  Skills    .claude/skills  merge · flat · merged · 3 shared

cursor
  Skills    .cursor/skills  merge · flat · merged · 3 shared

custom-tool
  Skills    ./tools/ai/skills  merge · flat · merged · 3 shared

3 targets
```

Các target ở chế độ dự án hỗ trợ:
- **Tên target đã biết** (ví dụ `claude`, `cursor`) — được phân giải thành đường dẫn cục bộ của dự án
- **Đường dẫn tùy chỉnh** — tương đối với gốc dự án hoặc tuyệt đối với mở rộng `~`

## Xem thêm {#see-also}

- [sync](/docs/reference/commands/sync) — Sync skill tới các target
- [status](/docs/reference/commands/status) — Hiển thị trạng thái target
- [Targets](/docs/reference/targets) — Hướng dẫn quản lý target
- [Skill dự án](/docs/understand/project-skills) — Khái niệm chế độ dự án
