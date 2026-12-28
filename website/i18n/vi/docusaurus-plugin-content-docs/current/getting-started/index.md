---
sidebar_position: 1
description: Cách skillshare sync một thư mục source dùng Git tới mọi AI CLI, ba loại skill trong đó (tự viết, vendored, tracked), và nên bắt đầu từ trang thiết lập nào.
---

# Bắt đầu

skillshare giữ một thư mục source sync với thư mục skill của mọi AI CLI trên máy của bạn. Bạn viết hoặc cài đặt một skill một lần; symlink khiến skill đó xuất hiện trong Claude, Pi, Codex và bất kỳ target nào khác đã cấu hình.

```mermaid
flowchart LR
    SRC["~/.config/skillshare/skills/<br/>(repo Git của bạn)"]
    SRC --> CLAUDE["~/.claude/skills/"]
    SRC --> CURSOR["~/.cursor/skills/"]
    SRC --> CODEX["~/.agents/skills/"]
```

Source là một repo Git thông thường do bạn sở hữu. Push từ một máy, pull trên máy khác, chia sẻ với đồng đội — skillshare lo lớp symlink bên dưới.

## Những gì nằm trong source

Ba loại skill cùng tồn tại trong thư mục source của bạn. Chúng chỉ khác nhau ở cách được Git theo dõi và cách bạn cập nhật chúng.

**Skill bạn tự viết.** Tạo bằng `skillshare new <name>` hoặc chỉ cần thả một thư mục vào. Được commit vào repo của bạn. Cập nhật bằng cách chỉnh sửa.

**Skill vendored.** Cài đặt bằng `skillshare install <url>`. Bản clone nằm trực tiếp trong repo của bạn và được commit cùng với công việc của chính bạn. `.metadata.json` ghi lại URL upstream để `skillshare update` có thể kéo phiên bản mới sau này. Dùng cách này khi bạn muốn tùy chỉnh, đóng băng một phiên bản, hoặc giữ khả năng tái tạo khi ngoại tuyến.

**Skill tracked.** Cài đặt bằng `skillshare install <url> --track`. Bản clone nằm trong thư mục có tiền tố `_` được tự động thêm vào `.gitignore`, nên không bao giờ đi vào repo của bạn. `skillshare update` kéo lại từ upstream. Dùng cách này cho repo của công ty hoặc cộng đồng mà bạn không định sửa đổi.

Một thư mục source điển hình sau vài tháng trông như sau:

```
~/.config/skillshare/skills/
├── my-review/                 # tự viết
├── my-deploy-checklist/       # tự viết
├── agent-browser/             # vendored
├── skill-creator/             # vendored
├── _company-skills/           # tracked  (đã gitignore)
└── _team-rules/               # tracked  (đã gitignore)
```

## Chọn điểm bắt đầu

| Bạn là… | Bắt đầu tại đây |
|---|---|
| Thiết lập skillshare lần đầu | [Sync lần đầu](./first-sync.md) |
| Đã có skill trong Claude / Pi / Codex | [Từ skill hiện có](./from-existing-skills.md) |
| Cần cú pháp lệnh nhanh | [Tra cứu nhanh](./quick-reference.md) |
| Muốn nghịch thử mà không cần cài đặt | [Docker Playground](/docs/how-to/advanced/docker-sandbox#playground) |

## Tiếp theo là gì

- [Khái niệm cốt lõi](/docs/understand) — source, targets, chế độ sync chuyên sâu
- [Quy trình hằng ngày](/docs/how-to/daily-tasks/daily-workflow) — sử dụng hằng ngày
- [Tài liệu tham khảo lệnh](/docs/reference/commands) — tài liệu đầy đủ về các lệnh
