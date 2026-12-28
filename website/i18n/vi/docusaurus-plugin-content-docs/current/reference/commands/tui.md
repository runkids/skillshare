---
sidebar_position: 5
description: Tài liệu tham chiếu cho skillshare tui, lệnh bật hoặc tắt chế độ TUI tương tác cho mọi lệnh thông qua khóa tui trong config.yaml.
---

# tui

Bật/tắt chế độ TUI tương tác trên toàn cục.

## Khi nào nên dùng

- Bạn thích đầu ra văn bản thuần hơn TUI tương tác đối với mọi lệnh
- Bạn đang chạy skillshare trong pipeline CI/CD hoặc môi trường không tương tác
- Bạn muốn bật lại TUI sau khi đã tắt

## Cú pháp

```bash
skillshare tui          # Hiển thị trạng thái hiện tại
skillshare tui on       # Bật TUI cho mọi lệnh
skillshare tui off      # Tắt TUI cho mọi lệnh (đầu ra văn bản thuần)
```

## Hành vi

Khi TUI bị tắt, các lệnh thường mở giao diện tương tác (`list`, `log`, `search`, `audit rules`, `trash`, `restore`, `diff`, `target list`, `mcp`) sẽ chuyển sang đầu ra văn bản thuần — tương đương với việc truyền `--no-tui` cho mọi lệnh.

| Trạng thái | Ý nghĩa |
|-------|---------|
| `on (default)` | Khóa TUI không có trong cấu hình — TUI được bật |
| `on` | Được bật rõ ràng |
| `off` | Được tắt rõ ràng |

Cài đặt được lưu dưới dạng `tui: false` trong `config.yaml`. Xóa khóa này sẽ khôi phục mặc định (bật).

## Thứ tự ưu tiên

Flag `--no-tui` trên từng lệnh luôn được ưu tiên hơn cài đặt toàn cục. Ví dụ: `skillshare list --no-tui` tắt TUI ngay cả khi đã đặt `tui on`.

## Ví dụ

```
$ skillshare tui
  TUI       on · default

$ skillshare tui off
✓ TUI disabled

$ skillshare tui
  TUI       off

$ skillshare tui on
✓ TUI enabled
```

## Xem thêm

- [list](./list.md) — Liệt kê skill (dùng TUI khi được bật)
- [log](./log.md) — Xem nhật ký thao tác (dùng TUI khi được bật)
- [target](./target.md) — Danh sách target (dùng TUI khi được bật)
- [audit rules](./audit-rules.md) — Trình duyệt audit rules (dùng TUI khi được bật)
