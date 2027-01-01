---
sidebar_position: 2
description: Mô hình một source, nhiều target đằng sau skillshare, bao gồm các thư mục source skill và agent, các target, cách sync hoạt động, lý do sync là một bước riêng và nơi chỉnh sửa skill.
---

# Source & Targets

Mô hình cốt lõi đằng sau skillshare: một source, nhiều target.

:::tip Khi nào điều này quan trọng?
Hiểu source so với target giúp bạn biết nơi chỉnh sửa skill và agent (luôn ở source — thay đổi phản ánh qua symlink), lý do `sync` là một bước riêng, và cách `collect` hoạt động theo chiều ngược lại.
:::

## Vấn đề

Không có skillshare, bạn quản lý skill riêng cho từng AI CLI:

```
~/.claude/skills/         # Chỉnh sửa ở đây
  └── my-skill/

~/.cursor/skills/         # Sao chép tới đây
  └── my-skill/           # Giờ đã mất sync!

~/.codex/skills/          # Và ở đây
  └── my-skill/           # Cũng mất sync!
```

**Các điểm đau:**
- Chỉnh sửa ở một nơi không lan truyền
- Skill dần lệch nhau theo thời gian
- Không có source of truth duy nhất

---

## Giải pháp

skillshare giới thiệu một **thư mục source** sync tới tất cả các **target**:

```mermaid
flowchart TD
    SRC["SOURCE — ~/.config/skillshare/skills/"]
    TGT_CLAUDE["~/.claude/skills/"]
    TGT_CURSOR["~/.cursor/skills/"]
    TGT_CODEX["~/.codex/skills/"]
    SRC -->|"sync"| TGT_CLAUDE
    SRC -->|"sync"| TGT_CURSOR
    SRC -->|"sync"| TGT_CODEX
```

**Lợi ích:**
- Chỉnh sửa ở source → tất cả các target cập nhật ngay lập tức
- Chỉnh sửa ở target → thay đổi đi về source (qua symlink)
- Source of truth duy nhất

---

## Lý do sync là một bước riêng {#why-sync-is-a-separate-step}

Các thao tác như `install`, `update` và `uninstall` chỉ sửa thư mục **source**. Một bước `sync` riêng duy trì các liên kết ở target và làm mới các bản sao được quản lý. Thiết kế hai giai đoạn này là có chủ target:

**Xem trước trước khi lan truyền** — Chạy `sync --dry-run` để rà soát những gì sẽ thay đổi trên tất cả các target trước khi áp dụng. Đặc biệt hữu ích sau các thao tác `uninstall` hoặc `--force`.

**Gộp nhiều thay đổi** — Cài đặt 5 skill, rồi sync một lần. Không có sự tách riêng này, mỗi lần cài đặt sẽ kích hoạt một lượt quét đầy đủ và cập nhật symlink trên tất cả các target.

**Gỡ bỏ có thể khôi phục** — `uninstall` chuyển skill vào một thư mục trash (giữ 7 ngày) thay vì xóa vĩnh viễn, nên các lần gỡ bỏ vô tình có thể khôi phục được.

:::tip Ngoại lệ: pull
`pull` tự động chạy sync sau `git pull`. Vì ý định của nó là "đưa mọi thứ lên trạng thái mới nhất từ remote", việc tự động sync khớp với hành vi mong đợi.
:::

:::info Khi nào KHÔNG cần sync
Chỉnh sửa hoặc cập nhật nội dung skill hiện có không yêu cầu sync đối với các target đã symlink tới nó: chúng đọc source đã cập nhật ngay lập tức. Hãy chạy sync khi các liên kết cần được thêm, gỡ hoặc đổi tên, khi nội dung đã sao chép thay đổi, hoặc khi đường dẫn target, bộ lọc hay chế độ thay đổi.
:::

---

## Thư mục source

**Vị trí mặc định:** `~/.config/skillshare/skills/`

Đây là nơi:
- Bạn tạo và chỉnh sửa skill
- Skill được cài đặt tới
- Git theo dõi thay đổi (để sync xuyên máy)

:::tip Thư mục source là symlink
Thư mục source có thể là một symlink — phổ biến khi dùng trình quản lý dotfiles (GNU Stow, chezmoi, yadm). Ví dụ, `~/.config/skillshare/skills/ → ~/dotfiles/ss-skills/`. Skillshare phân giải gốc source trước khi quét, nên các lệnh hoạt động minh bạch với gốc đó. Symlink gốc source nối chuỗi cũng được hỗ trợ.

Các liên kết trực tiếp **dưới** source skill là một lựa chọn tham gia riêng: `follow_source_links: true` trong cấu hình toàn cục hoặc dự án sẽ đi theo các symlink thư mục cấp đầu tiên (Unix) hoặc junction (Windows) dưới tên liên kết của chúng. [`skillshare link <path>`](../reference/commands/link.md) tạo một liên kết như vậy. Mặc định là `false`; việc khám phá bỏ qua các liên kết này và `doctor` báo cáo chúng là không được đi theo. Các liên kết sâu hơn không được đi theo để khám phá. Xem [Cấu hình — `follow_source_links`](../reference/targets/configuration.md#follow_source_links) để biết ví dụ, luồng quyết định, các biện pháp bảo vệ an toàn và việc ghi qua liên kết.
:::

**Cấu trúc:**
```
~/.config/skillshare/skills/
├── my-skill/
│   └── SKILL.md
├── code-review/
│   └── SKILL.md
├── _team-skills/          # Tracked repo (tiền tố gạch dưới)
│   ├── frontend/
│   │   └── ui/
│   └── backend/
│       └── api/
└── ...
```

### Tổ chức bằng thư mục (Tự động làm phẳng) {#organize-with-folders-auto-flattening}

Bạn có thể dùng thư mục để tổ chức skill của riêng mình — chúng sẽ được tự động làm phẳng khi sync tới các target:

```mermaid
flowchart LR
    SRC["SOURCE (đã tổ chức)"]
    TGT["TARGET (đã làm phẳng)"]
    SRC -->|"auto-flatten"| TGT
```

**Lợi ích:**
- Tổ chức skill theo dự án, đội nhóm hoặc danh mục
- Không cần làm phẳng thủ công
- AI CLI nhận được cấu trúc phẳng mà chúng mong đợi
- Tên thư mục trở thành tiền tố để truy vết

---

## Source agent

Agent là một loại tài nguyên song song với skill. Chúng nằm trong thư mục source riêng bên cạnh `skills/` và tuân theo cùng mô hình source-và-target:

```
~/.config/skillshare/
├── skills/                    # Source skill (các thư mục)
│   └── my-skill/
│       └── SKILL.md
└── agents/                    # Source agent (các file .md đơn lẻ)
    ├── reviewer.md
    └── auditor.md
```

`skillshare init` tạo `skills/`; `agents/` được tạo khi bạn thêm agent đầu tiên. Agent là các file `.md` đơn lẻ có thể nằm trong thư mục con và được sync qua `skillshare sync agents` (hoặc `skillshare sync --all` để bao gồm skill, agent, extras, MCP và hooks).

**Các target hỗ trợ agent.** Không phải AI CLI nào cũng phơi bày một thư mục agent. [Agent — Các target được hỗ trợ](/docs/understand/agents#supported-targets) liệt kê những target có hỗ trợ. Các target khác bị bỏ qua trong lúc sync agent (kèm cảnh báo `No agents folder: <targets>`). Cùng các merge / copy / symlink mode áp dụng cho skill cũng áp dụng cho agent.

Xem [Agent](/docs/understand/agents) để biết định dạng file agent đầy đủ, các rules `.agentignore` và ngữ nghĩa khám phá.

---

## Thư mục source tùy chỉnh

Mặc định, chế độ toàn cục đọc skill từ `~/.config/skillshare/skills/`, agent từ `~/.config/skillshare/agents/`, và suy ra thư mục cha của extras từ source skill. Kể từ v0.19.16, ánh xạ `sources` tùy chọn ở cấp cao nhất cho phép bạn ghi đè bất kỳ mục nào trong số này:

```yaml
# ~/.config/skillshare/config.yaml
sources:
  skills: ~/work/skills
  agents: ~/work/agents
  extras: ~/work/extras
targets:
  claude:
    skills:
      path: ~/.claude/skills
```

Mỗi khóa là tùy chọn — bỏ qua một khóa để giữ mặc định tích hợp của nó. Đường dẫn hỗ trợ `~` (mở rộng thư mục home) và đường dẫn tuyệt đối. Cấu hình toàn cục không chấp nhận đường dẫn tương đối, vì nó trỏ tới thư mục khác nhau tùy nơi bạn chạy `skillshare`. Xem [Lỗi thường gặp](/docs/troubleshooting/common-errors#relative-source-folder).

**Các bố cục phổ biến:**

```yaml
# Trỏ cả ba tới một thư mục dotfiles dùng chung
sources:
  skills: ~/dotfiles/skillshare/skills
  agents: ~/dotfiles/skillshare/agents
  extras: ~/dotfiles/skillshare/extras

# Chỉ ghi đè skill; agent và extras giữ mặc định của chúng
sources:
  skills: ~/projects/team-skills
```

### Tương thích ngược

Các trường cấp cao nhất trước v0.19.16 vẫn được chấp nhận và tiếp tục hoạt động không thay đổi:

```yaml
# Định dạng cũ — được hỗ trợ đầy đủ, không tự động chuyển đổi khi lưu
source: ~/.config/skillshare/skills
agents_source: ~/.config/skillshare/agents
extras_source: ~/.config/skillshare/extras
```

Khi cả hai định dạng cùng xuất hiện, giá trị `sources.<key>` thắng trường cũ tương ứng. Cấu hình hiện có không bao giờ bị tự động viết lại; chỉ các lần chạy `skillshare init` mới mới phát ra dạng `sources:` mới.

### Khi nào điều này quan trọng

Cùng tính năng này tồn tại trong chế độ dự án (xem [Skill dự án](/docs/understand/project-skills#custom-source-directories) để biết dạng ở chế độ dự án, dạng này cũng hỗ trợ đường dẫn tương đối từ gốc dự án).

---

## Các target

Target là các thư mục skill của AI CLI mà skillshare sync tới.

**Các target phổ biến:**
- `~/.claude/skills/` — Claude Code
- `~/.cursor/skills/` — Cursor
- `~/.agents/skills/` — OpenAI Codex CLI (thư mục `universal` dùng chung)
- `~/.gemini/config/skills/` — Antigravity (ứng dụng)
- `~/.gemini/antigravity-cli/skills/` — Antigravity CLI
- `~/.gemini/skills/` — Gemini CLI
- Và [88 target tất cả](/docs/reference/targets/supported-targets)

**Tự động phát hiện:** Khi bạn chạy `skillshare init`, nó tự động phát hiện các AI CLI đã cài đặt và thêm chúng làm target.

**Thêm thủ công:**
```bash
skillshare target add myapp ~/.myapp/skills
```

---

## Cách sync hoạt động

### Source → Targets (`sync`)

```bash
skillshare sync
```

Tạo các symlink từ mỗi target tới source:
```
~/.claude/skills/my-skill → ~/.config/skillshare/skills/my-skill
```

Sync quyết định skill nào nằm trong thư mục nào. Nó không quyết định bản sao nào một công cụ tải khi hai thư mục nó đọc chứa các skill cùng tên, ví dụ `~/.claude/skills` và `.claude/skills` của một dự án: mỗi công cụ áp dụng rule riêng của nó. [`skillshare doctor`](/docs/reference/commands/doctor#path-overlap) báo cáo các trường hợp skillshare có thể thấy, bao gồm hai target cùng ghi vào một thư mục, một công cụ đọc thư mục của target khác, hai skill dùng chung một tên trong một thư mục, và một skill dự án dùng chung tên với một skill toàn cục khác.

### Target → Source (`collect`)

```bash
skillshare collect claude
```

Collect các skill cục bộ từ một target trở về source:
1. Tìm các skill không phải symlink trong target
2. Sao chép chúng về source (các thư mục `.git/` được loại trừ tự động)
3. Thay thế bằng symlink

---

## Chỉnh sửa skill

Vì các target được symlink tới source, bạn có thể chỉnh sửa từ bất cứ đâu:

**Chỉnh sửa ở source:**
```bash
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md
# Thay đổi hiển thị ở tất cả các target ngay lập tức
```

**Chỉnh sửa ở target:**
```bash
$EDITOR ~/.claude/skills/my-skill/SKILL.md
# Thay đổi đi về source (cùng một file qua symlink)
```

---

## Xem thêm

- [sync](/docs/reference/commands/sync) — Lan truyền thay đổi từ source tới các target
- [collect](/docs/reference/commands/collect) — Kéo skill từ các target trở về source
- [Các sync mode](./sync-modes.md) — Cách các file được liên kết (merge, copy, symlink)
- [Agent](./agents.md) — Mô hình tài nguyên agent và việc khám phá
- [Cấu hình](/docs/reference/targets/configuration) — Tham chiếu cấu hình target
