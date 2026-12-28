---
sidebar_position: 3
description: Cách dùng ba lớp lọc của skillshare, chẳng hạn metadata.targets trong SKILL.md và rules include và exclude theo từng target, để kiểm soát skill nào tới target nào và xác minh kết quả.
---

# Lọc skill

Skillshare cung cấp ba lớp lọc kiểm soát skill nào tới target nào.
Hãy chọn kịch bản khớp với mục tiêu của bạn.

## Chỉ sync một skill tới các target cụ thể

Thêm `metadata.targets` (ưu tiên) vào frontmatter SKILL.md của skill.
Skill sẽ chỉ sync tới các target đã liệt kê.

```yaml
---
name: my-cursor-only-skill
metadata:
  targets: [cursor]
---
```

Bí danh target được hỗ trợ — `claude` khớp cả `claude` và `claude-code`.

📖 [Trường targets của SKILL.md](/docs/understand/skill-format#targets) · [Tham chiếu lọc](/docs/reference/filtering#skillmd-targets-field)

## Loại trừ skill cụ thể khỏi một target

Dùng `--add-exclude` trên target để chặn skill khớp mẫu glob:

```bash
skillshare target cursor --add-exclude "legacy-*"
skillshare sync
```

📖 [Cờ lọc target](/docs/reference/commands/target#target-filters-includeexclude) · [Tham chiếu lọc](/docs/reference/filtering#target-includeexclude-filters)

## Chỉ cho phép skill cụ thể trên một target

Dùng `--add-include` để tạo danh sách cho phép — chỉ skill khớp mới sync:

```bash
skillshare target claude --add-include "team-*"
skillshare sync
```

📖 [Cờ lọc target](/docs/reference/commands/target#target-filters-includeexclude) · [Tham chiếu lọc](/docs/reference/filtering#target-includeexclude-filters)

## Ẩn skill khỏi mọi target

Đặt file `.skillignore` trong thư mục source của bạn. Skill khớp các mẫu này bị loại khỏi **mọi** target tại thời điểm khám phá:

```text title="~/.config/skillshare/skills/.skillignore"
drafts/
experimental-*
```

Cách nhanh nhất để thêm hoặc xóa một mẫu là lệnh `enable` / `disable`:

```bash
skillshare disable experimental-*   # thêm vào .skillignore
skillshare enable experimental-*    # xóa khỏi .skillignore
```

Bạn cũng có thể nhấn **t** trong TUI `skillshare list` để bật hoặc tắt một skill.

📖 [enable / disable](/docs/reference/commands/enable) · [Cú pháp .skillignore](/docs/reference/appendix/file-structure#skillignore-optional) · [Tham chiếu lọc](/docs/reference/filtering#skillignore)

## Loại trừ skill bên trong tracked repo

Đặt `.skillignore` bên trong thư mục của tracked repo. Nó chỉ ảnh hưởng skill trong repo đó:

```text title="_team-repo/.skillignore"
internal-only/*
validation-scripts
```

📖 [.skillignore cấp repo](/docs/reference/appendix/file-structure#skillignore-optional)

## Ghi đè chỉ cục bộ

`.skillignore.local` được nối sau `.skillignore` — rule khớp cuối cùng thắng. Dùng mẫu phủ định để bỏ bỏ qua skill cục bộ mà không chỉnh sửa file dùng chung:

```text title="_team-repo/.skillignore.local"
# Repo bỏ qua private-*, nhưng tôi cần của mình
!private-mine
```

Đừng commit file này — hãy thêm nó vào `.gitignore`.

📖 [.skillignore.local](/docs/reference/appendix/file-structure#skillignorelocal-optional)

## Tôi nên dùng lớp nào?

```mermaid
flowchart TD
    Q1["Skill có nên<br/>sync đi đâu không?"]
    Q1 -->|"Không — ẩn hoàn toàn"| SI[".skillignore"]
    Q1 -->|"Có"| Q2["Giới hạn theo target?"]
    Q2 -->|"Danh sách cho phép trong chính skill"| TG["Trường targets của SKILL.md"]
    Q2 -->|"Loại trừ khỏi target cụ thể"| TF["Target --add-exclude"]
    Q2 -->|"Chỉ cho phép trên target cụ thể"| TI["Target --add-include"]
    Q3["Ghi đè chỉ cục bộ?"] --> SL[".skillignore.local"]
```

## Cách xác minh những gì đang bị lọc

| Lệnh | Hiển thị điều gì |
|---------|--------------|
| `skillshare sync` | Số lượng và tên skill bị bỏ qua ở cuối |
| `skillshare status --json` | Thống kê `.skillignore` đầy đủ (mẫu, skill bị bỏ qua, file đang hoạt động) |
| `skillshare doctor` | Kiểm tra sức khỏe gồm số mẫu `.skillignore` và số bị bỏ qua |
| `skillshare ui` → Trang Sync | Bao nhiêu skill `.skillignore` bỏ qua; **Xem rules** mở file `.skillignore` trong Cấu hình, bên cạnh danh sách skill bị bỏ qua |

## Xem thêm

- [Tham chiếu lọc](/docs/reference/filtering) — đặc tả đầy đủ của cả ba lớp
- [Lệnh sync](/docs/reference/commands/sync#per-target-includeexclude-filters) — ví dụ hành vi lọc
- [Lệnh target](/docs/reference/commands/target#target-filters-includeexclude) — cờ CLI cho include/exclude
