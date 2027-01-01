---
sidebar_position: 6
description: Cách skillshare quản lý agent, các tài nguyên .md một file tách biệt với thư mục skill, gồm thư mục source, định dạng file, các target được hỗ trợ, hành vi sync và collect cùng .agentignore.
---

# Agent

Tài nguyên `.md` một file được quản lý cùng với skill — cùng sync, audit và vòng đời, khác hình dạng.

:::tip Khi nào điều này quan trọng?
Một số AI CLI (Claude Code, Cursor, OpenCode, Augment, Copilot CLI, Droid, Junie, Muse Code và Pi qua một extension) phân biệt giữa **skill** (thư mục có `SKILL.md`) và **agent** (file `.md` độc lập). Nếu các target của bạn hỗ trợ agent, skillshare có thể quản lý cả hai từ một nguồn sự thật duy nhất.
:::

## Skill so với Agent

| | Skill | Agent |
|---|---|---|
| **Hình dạng** | Thư mục chứa `SKILL.md` + file tùy chọn | Một file `.md` duy nhất |
| **Phân giải tên** | Trường `name` trong frontmatter của `SKILL.md` | Tên file (ví dụ `tutor.md` = "tutor"), trường `name` trong frontmatter tùy chọn ghi đè |
| **Thư mục source** | `~/.config/skillshare/skills/` | `~/.config/skillshare/agents/` (tùy chỉnh qua `sources.agents`) |
| **Source dự án** | `.skillshare/skills/` | `.skillshare/agents/` |
| **File bỏ qua** | `.skillignore` | `.agentignore` |
| **Đơn vị sync** | Symlink thư mục (merge), symlink toàn bộ thư mục (symlink), sao chép thư mục (copy) | Symlink file (merge), symlink toàn bộ thư mục (symlink), sao chép file (copy) |
| **Hỗ trợ lồng nhau** | `path/to/skill` làm phẳng thành `path__to__skill` | `dir/file.md` làm phẳng thành `dir__file.md` |
| **Theo dõi** | Được hỗ trợ | Được hỗ trợ |
| **Audit** | Được hỗ trợ | Được hỗ trợ |
| **Collect** | Được hỗ trợ | Được hỗ trợ |

---

## Cấu trúc thư mục

### Toàn cục

```
~/.config/skillshare/
├── skills/              # Source skill (thư mục)
│   ├── my-skill/
│   │   └── SKILL.md
│   └── .skillignore
├── agents/              # Source agent (file)
│   ├── tutor.md
│   ├── reviewer.md
│   └── .agentignore
└── config.yaml
```

### Dự án

```
.skillshare/
├── skills/
│   └── api-conventions/
│       └── SKILL.md
├── agents/
│   ├── onboarding.md
│   └── .agentignore
└── config.yaml
```

### Thư mục source tùy chỉnh

Ở chế độ toàn cục, source agent mặc định là `~/.config/skillshare/agents/`. Để dùng vị trí tùy chỉnh, đặt `sources.agents` trong `config.yaml`:

```yaml
sources:
  agents: ~/my-agents
```

Ở chế độ toàn cục, `skillshare doctor` cảnh báo khi `sources` ghi đè khóa cũ. Hãy cập nhật giá trị trong `sources` rồi xóa khóa thừa. (`sources.agents` → `agents_source`)

Dự án mặc định dùng `.skillshare/agents/`. Bạn có thể đổi bằng `sources.agents` trong `.skillshare/config.yaml`.

Xem [Cấu hình — sources.agents](/docs/reference/targets/configuration#agents-source) để biết chi tiết.

---

## Định dạng file agent {#agent-file-format}

Agent là một file `.md` thuần túy. Frontmatter là tùy chọn:

```markdown
---
name: math-tutor
description: Helps with math problems step by step
targets: [claude, cursor]   # tùy chọn — chỉ sync tới các target này
---

# Math Tutor

You are a patient math tutor. Walk through problems step by step.
```

**Target riêng cho từng agent:** tên hoặc danh sách `targets` tùy chọn giới hạn một agent trong các target được liệt kê (bí danh như `claude-code` khớp với `claude`). Tên công cụ cũng khớp với các tài khoản được thêm cho nó bằng `--agent`, chẳng hạn `claude-work`; hãy nêu tên target của tài khoản để giới hạn một agent trong tài khoản đó. Một target khác chỉ khớp khi thư mục agent mặc định của nó giống với thư mục của một target được liệt kê trong chế độ đang sync (dự án hoặc toàn cục); việc dùng chung thư mục skill không được tính. Bỏ qua trường này để sync tới mọi nơi. Các trường frontmatter khác được truyền qua nguyên văn — skillshare không dịch chúng giữa các công cụ trừ khi target dùng một [extension](#extensions), nên agent viết cho một harness có thể không được harness khác hiểu. Dùng `targets` để giữ các biến thể riêng cho từng harness của cùng một agent cạnh nhau (ví dụ `reviewer.md` với `targets: claude` và `reviewer-opencode.md` với `targets: [opencode]`).

**Quy tắc đặt tên:**
- Tên file xác định tên agent: `tutor.md` = "tutor"
- Trường `name` tùy chọn trong frontmatter YAML ghi đè tên file
- Tên file phải bắt đầu bằng chữ cái hoặc số, chỉ chứa `a-z`, `A-Z`, `0-9`, `_`, `-`, `.`
- Độ dài tên tối đa: 128 ký tự

**Loại trừ theo quy ước** — các tên file này luôn bị bỏ qua trong quá trình khám phá:
`README.md`, `CHANGELOG.md`, `LICENSE.md`, `HISTORY.md`, `SECURITY.md`, `SKILL.md`

---

## Targets được hỗ trợ {#supported-targets}

Chỉ các target có định nghĩa đường dẫn `agents` mới nhận sync agent. Hiện tại:

| Target | Đường dẫn agent toàn cục | Đường dẫn agent dự án |
|--------|-------------------|---------------------|
| `claude` | `~/.claude/agents` | `.claude/agents` |
| `cursor` | `~/.cursor/agents` | `.cursor/agents` |
| `opencode` | `~/.config/opencode/agents` | `.opencode/agents` |
| `augment` | `~/.augment/agents` | `.augment/agents` |
| `copilot` | `~/.copilot/agents` | `.github/agents` |
| `droid` | `~/.factory/droids` | `.factory/droids` |
| `junie` | `~/.junie/agents` | `.junie/agents` |
| `muse` | `~/.config/muse/agents` | `.agents/agents` |
| `pi` | — | `.pi/agents` |

Khi `XDG_CONFIG_HOME` hoặc biến thư mục riêng của công cụ như `OPENCODE_CONFIG_DIR` được đặt, một số đường dẫn `~/.config` ở trên sẽ thay đổi, như của OpenCode; xem [Targets dưới `~/.config`](../reference/targets/supported-targets.md#targets-under-config).

Pi cần một extension như [pi-subagents](https://github.com/nicobailon/pi-subagents/blob/f8248a7d0851df3dec8313764bd0be89d261003d/docs/agents.md#L19-L34) để tải file agent. Skillshare sync các file mà không kiểm tra extension đã được cài đặt hay chưa. Extension bỏ qua agent dự án trong các dự án không đáng tin cậy.

Các target không có mục `agents` (đa số) chỉ nhận skill.

---

## Hành vi sync

Việc sync agent hỗ trợ cả ba chế độ, giống như skill:

| Chế độ | Hành vi |
|------|----------|
| **merge** (mặc định) | Symlink cho từng file. File agent của riêng bạn trong target, và liên kết tới file ở nơi khác, được giữ lại. Trên Windows không có Developer Mode, agent được sao chép thay vì liên kết và được giữ cập nhật, dọn dẹp như liên kết ([chi tiết](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)). |
| **symlink** | Toàn bộ thư mục agent được symlink. |
| **copy** | File agent được sao chép thành file thật. Các bản sao được theo dõi trong `.skillshare-manifest.json`, nên việc dọn dẹp mục mồ côi chỉ gỡ bỏ các bản sao skillshare đã ghi và bạn chưa sửa, cùng các liên kết còn lại từ merge mode của những agent bạn đã gỡ hoặc tắt; file agent của riêng bạn trong target, và liên kết tới file ở nơi khác, được giữ lại. |

Khi file của riêng bạn, hoặc một liên kết dẫn ra ngoài source agent, đã có tên của một agent, sync giữ lại nó và báo cáo là `kept local agents`. `skillshare sync agents --force` thay thế nó. Một thư mục mang tên đó mà có nội dung vẫn được giữ lại kể cả khi dùng `--force`: hãy chuyển nó đi trước. Ở chế độ symlink, liên kết tới một thư mục agent khác được giữ nguyên theo cách tương tự và báo cáo là `kept the agents folder as it is`. Liên kết mà file của nó đã mất sẽ bị thay thế. Nếu source agent chuyển sang thư mục mới, chẳng hạn qua `sources.agents`, và thư mục cũ vẫn còn, các liên kết vào thư mục cũ cũng được tính là của riêng bạn, nên hãy chạy `sync agents --force` một lần. [Extension](#extensions) thì khác: khi nó chuyển đổi một agent, nó ghi đè bất cứ thứ gì có tên đầu ra của nó.

```bash
# Sync skill, agent, extras, MCP và hooks
skillshare sync --all

# Chỉ sync agent
skillshare sync agents
```

Dọn dẹp mục mồ côi hoạt động tương tự — các symlink bị hỏng hoặc file đã sao chép không còn source sẽ tự động bị dọn dẹp, trừ khi [thư mục source của chúng trống](/docs/reference/targets/configuration#empty-source-folders).

### Chuyển đổi agent bằng extension {#extensions}

Các công cụ không thống nhất về frontmatter của agent, và một số không đọc Markdown chút nào. Đặt `extension` trên khối `agents` của một target để chạy mỗi agent qua một script biến đổi trong quá trình sync:

```yaml
targets:
  opencode:
    agents:
      extension: opencode-agents   # ngụ ý mode: copy
  codex:
    skills:
      path: ~/.codex/skills
    agents:
      path: ~/.codex/agents
      extension: codex-agents      # tutor.md → tutor.toml
```

- `extension` ngụ ý chế độ `copy`. Đặt `mode: merge` hoặc `mode: symlink` cùng với nó là một lỗi.
- Extension là cùng loại extras sử dụng: tên thuần túy phân giải dưới `~/.config/skillshare/extensions/` (`.skillshare/extensions/` ở chế độ dự án), một đường dẫn được dùng trực tiếp. Xem [Biến đổi extension](/docs/reference/commands/extras#extension-transforms) để biết hợp đồng script.
- Khi extension thay đổi phần mở rộng file, việc dọn dẹp mục mồ côi theo tên mới, nên bản sao `tutor.md` còn sót sẽ bị gỡ bỏ khi target nhận `tutor.toml`.
- Agent thất bại được báo cáo và không được ghi; các agent khác vẫn sync. Đầu ra trước đó được ghi trong `.skillshare-manifest.json` bị gỡ bỏ, và liên kết tới source agent còn lại từ chế độ merge cũng vậy. Mọi file khác vẫn ở lại, như file bạn tự viết hoặc đã sửa, hoặc đầu ra từ một phiên bản không giữ bản ghi nào.

Dashboard web đặt điều này từ tab **Agents** của target.

OpenCode có thể không khởi động được nếu một agent dùng văn bản hoặc danh sách cho `tools`, như `tools: Read, Grep`. Không có extension, merge và copy cảnh báo và bỏ qua agent đó đối với OpenCode. Agent có ánh xạ `tools` hoặc không có trường `tools` vẫn sync. Chế độ symlink toàn bộ thư mục giữ thư mục không thay đổi, nên hãy chuyển sang merge hoặc copy và sync lại nếu một liên kết đã để lộ file không tương thích.

**`opencode-agents`** chuyển đổi agent kiểu Claude cho [OpenCode](https://opencode.ai/docs/agents/). Nó chỉ giữ các trường OpenCode ghi lại (`description`, `mode`, `model`, `temperature`, `top_p`, `steps`, `permission`, `hidden`, `color`, `prompt`) và thêm `mode: subagent` khi `mode` bị thiếu. Nó loại bỏ `model` không ở dạng `provider/model-id`, và `color` mà OpenCode không chấp nhận, chẳng hạn `blue` của Claude. OpenCode v2 bỏ qua tên màu của theme nên hãy dùng mã hex 6 chữ số trong dấu ngoặc kép. OpenCode v1 chấp nhận giá trị hex 6 chữ số đặt trong dấu ngoặc kép (`"#FF5733"`) hoặc một màu của theme (`primary`, `secondary`, `accent`, `success`, `warning`, `error`, `info`). Nó thất bại khi `description` bị thiếu. Agent đặt `tools:`, `disallowedTools:` hoặc `permissionMode:` của Claude sẽ thất bại thay vì bị đoán: hãy viết một biến thể OpenCode với `permission:` và `targets: [opencode]`.

---

## Hành vi collect

Collect agent dùng cùng hợp đồng CLI như collect skill, nhưng hoạt động trên file agent `.md`:

```bash
# Toàn cục
skillshare collect agents claude
skillshare collect agents --all
skillshare collect agents claude --dry-run
skillshare collect agents claude --json

# Dự án
skillshare collect -p agents claude
skillshare collect -p agents --all
skillshare collect -p agents --json
```

Quy tắc:

- Agent source hiện có bị bỏ qua mặc định
- Dùng `--force` để ghi đè agent source hiện có
- `--json` bỏ qua lời nhắc xác nhận; agent source hiện có vẫn cần `--force` để ghi đè
- Agent [bị tắt](#agentignore) trong `.agentignore` hoặc `.agentignore.local` không được collect, ngay cả với `--force`
- Các target có [extension](#extensions) cho agent chứa file đã chuyển đổi, nên chúng không bao giờ được collect: `--all` bỏ qua chúng và việc nêu tên một target như vậy là một lỗi

---

## `.agentignore`

Hoạt động giống hệt `.skillignore` — mẫu kiểu gitignore để loại trừ agent khỏi sync. `list` và dashboard vẫn hiển thị agent bị bỏ qua là bị tắt, bao gồm mọi agent bên trong một thư mục bị bỏ qua như `archive/`.

| Phạm vi | Đường dẫn |
|-------|------|
| Toàn cục | `~/.config/skillshare/agents/.agentignore` |
| Dự án | `.skillshare/agents/.agentignore` |

Ví dụ:

```gitignore
# Tắt các agent bản nháp
draft-*
# Tắt một agent cụ thể
experimental-reviewer.md
```

Dùng `enable`/`disable` với `--kind agent` để quản lý các mục:

```bash
skillshare disable --kind agent draft-reviewer
skillshare enable --kind agent draft-reviewer
```

---

## Cài đặt agent từ repo

Khi cài đặt một repo, skillshare tự động phát hiện agent:

1. Tìm thư mục quy ước `agents/` trong repo — các file `.md` bên trong (loại trừ các mục loại trừ theo quy ước) là ứng viên agent
2. Nếu repo có cả `skills/` và `agents/`, cả hai đều được cài đặt
3. Nếu repo chỉ có `agents/` (không có dấu hiệu `SKILL.md`), agent được cài đặt
4. Nếu repo không có `skills/`, không có thư mục `agents/`, nhưng có các file `.md` rời ở gốc — được coi là agent (repo agent thuần túy)

### Cờ rõ ràng

```bash
# Chỉ cài đặt agent từ một repo
skillshare install github.com/user/repo --kind agent

# Cài đặt agent cụ thể theo tên (viết tắt -a)
skillshare install github.com/user/repo -a tutor,reviewer

# Cùng các cờ đó chọn từ một thư mục cục bộ
skillshare install ./my-pack -a tutor

# Cài đặt skill cụ thể theo tên (không thay đổi)
skillshare install github.com/user/repo -s my-skill
```

---

## Lệnh CLI

Để giới hạn phạm vi ở agent, hầu hết các lệnh chấp nhận đối số vị trí `agents`; `install`, `enable` và `disable` dùng `--kind agent`:

| Lệnh | Ví dụ | Chức năng |
|---------|---------|--------------|
| `list agents` | `skillshare list agents` | Liệt kê agent trong source |
| `check agents` | `skillshare check agents` | Kiểm tra tính toàn vẹn và trạng thái cập nhật của agent |
| `audit agents` | `skillshare audit agents` | Quét bảo mật agent |
| `sync agents` | `skillshare sync agents` | Chỉ sync agent tới các target |
| `collect agents` | `skillshare collect agents claude` | Collect agent target cục bộ trở lại source |
| `update agents` | `skillshare update agents --all` | Cập nhật tracked repo agent và agent có siêu dữ liệu |
| `enable --kind agent` | `skillshare enable --kind agent tutor` | Bật lại một agent đã tắt |
| `disable --kind agent` | `skillshare disable --kind agent tutor` | Tắt một agent qua `.agentignore` |
| `install --kind agent` | `skillshare install repo --kind agent` | Chỉ cài đặt agent từ một repo |
| `install -a` | `skillshare install repo -a tutor` | Cài đặt (các) agent cụ thể theo tên |

Khi không có bộ lọc loại, các lệnh nhận loại theo vị trí (`list`, `check`, `audit`, `sync`, `collect`, `update`) mặc định chỉ áp dụng cho **skill** — hãy truyền `--all` cho `list`, `check`, `trash` hoặc `backup` để áp dụng cho cả skill và agent, hoặc dùng `sync --all` để sync skill, agent, extras, MCP và hooks (plugin cần thêm `--plugins`). Ngược lại, `install` tự động phát hiện cả skill lẫn agent, còn `enable`/`disable` khớp cả hai khi bỏ qua `--kind`.

---

## Luồng dữ liệu

```mermaid
flowchart TD
    SRC["Source agent<br/>~/.config/skillshare/agents/"]
    DISC["AgentKind.Discover()<br/>Quét file .md, áp dụng .agentignore"]
    SYNC["SyncAgents()<br/>merge / symlink / copy"]
    TGT_CLAUDE["~/.claude/agents/"]
    TGT_CURSOR["~/.cursor/agents/"]
    TGT_OC["~/.config/opencode/agents/"]
    PRUNE["PruneOrphanAgentLinks()<br/>Gỡ bỏ các symlink cũ"]

    SRC --> DISC
    DISC --> SYNC
    SYNC --> TGT_CLAUDE
    SYNC --> TGT_CURSOR
    SYNC --> TGT_OC
    SYNC --> PRUNE
```

---

## Chế độ dự án

Agent hoạt động ở chế độ dự án giống như skill:

```bash
# Khởi tạo dự án (.skillshare/agents/ được tạo cùng agent đầu tiên)
skillshare init -p

# Cài đặt agent vào dự án
skillshare install github.com/user/repo --kind agent -p

# Cập nhật agent dự án tại chỗ
skillshare update agents --all -p

# Sync agent dự án
skillshare sync agents -p
```

Source agent dự án: `.skillshare/agents/`

### Chia sẻ agent của dự án với đội nhóm {#share-project-agents}

Commit `.skillshare/`. Hai file trong đó mô tả các agent đã cài; skillshare ghi cả hai:

- `.skillshare/config.yaml` liệt kê từng agent đã cài dưới `agents:`, kèm source của nó.
- `.skillshare/agents.lock.json` ghi phiên bản của từng agent. File này tách riêng khỏi `skills.lock.json`, vốn chỉ chứa skill.

```yaml
agents:
  - name: reviewer
    source: github.com/user/repo/agents/reviewer.md
  - name: _team-agents
    source: github.com/team/agents
    tracked: true
```

Đồng đội nhận được gì sau khi clone dự án:

| Agent | Đi cùng Git | `skillshare install -p` |
|-------|----------------|-------------------------|
| File `.md` của riêng bạn | Có | Không cần làm gì; nó không nằm trong danh sách |
| Agent đã cài | Có | Chỉ cài khi thiếu file. `check agents -p` và `update agents --all -p` hoạt động |
| Tracked agent repo | Không, nó có một dòng `.gitignore` | Clone tại commit đã khóa, hoặc chuyển bản clone đã cài đến đó |

`update agents --all -p` di chuyển phiên bản đã khóa, còn `uninstall agents -p` gỡ mục và phiên bản. Chỉnh sửa mà đội bạn thực hiện trên agent đã cài được giữ lại: `update` không đụng đến file, còn `--merge` gộp các thay đổi từ upstream vào đó. Trong dashboard, Force sẽ thay thế chỉnh sửa.

Agent được cài từ đường dẫn tuyệt đối trên máy bạn không được liệt kê, vì đồng đội không có thư mục đó.

Khi đồng đội gỡ một agent repo, bản của bạn vẫn còn cho đến khi bạn gỡ cài đặt. `install -p` nêu tên nó và không liệt kê lại.

:::note Dự án cũng được dùng với v0.38.10 trở về trước
Các phiên bản đó không biết `agents:` và bỏ danh sách này mỗi khi lưu `config.yaml`. Khi cả danh sách bị mất, `skillshare install -p` và `skillshare update agents --all -p` ghi lại nó từ `agents.lock.json`, `.skillshare/agents/.gitignore` và các file agent, đồng thời thông báo điều đó. Repo không được ghi source ở đâu thì chỉ được nêu tên: hãy cài lại từ source của nó, hoặc gỡ bằng `skillshare uninstall agents <name> -p`.
:::

Ở chế độ toàn cục, `skillshare install -g` có cài các agent và tracked agent repo đã ghi nhưng đang thiếu: xem [Install from Config](/docs/reference/commands/install#install-from-config-no-arguments).
