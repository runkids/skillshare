---
sidebar_position: 1
description: Giải thích target của skillshare, các thư mục skill của AI CLI mà skillshare sync tới, kèm lệnh liệt kê, xem chi tiết, thêm, xóa và đổi chế độ sync của một target, cùng cách init tự động phát hiện chúng.
---

# Targets

Targets là các thư mục skill của AI CLI mà skillshare sync tới.

## Tổng quan

```mermaid
flowchart LR
    SRC["Source"]
    TGT_CLAUDE["claude &nbsp; ~/.claude/skills"]
    TGT_CURSOR["cursor &nbsp; ~/.cursor/skills"]
    TGT_CODEX["codex &nbsp; ~/.agents/skills"]
    TGT_GEMINI["gemini &nbsp; ~/.gemini/skills"]
    TGT_MORE["... &nbsp; 86 target được hỗ trợ"]

    SRC -->|sync| TGT_CLAUDE
    SRC -->|sync| TGT_CURSOR
    SRC -->|sync| TGT_CODEX
    SRC -->|sync| TGT_GEMINI
    SRC -->|sync| TGT_MORE
```

## Bạn muốn làm gì?

| Tôi muốn... | Đọc |
|--------------|------|
| Xem những AI CLI nào được hỗ trợ | [Các target được hỗ trợ](./supported-targets.md) |
| Thêm một target không có trong danh sách tích hợp sẵn | [Thêm custom targets](./adding-custom-targets.md) |
| Cấu hình chế độ sync, bộ lọc hoặc đường dẫn | [Cấu hình](./configuration.md) |

## Liên kết nhanh

| Chủ đề | Mô tả |
|-------|-------------|
| [Các target được hỗ trợ](./supported-targets.md) | Danh sách đầy đủ 86 AI CLI được hỗ trợ |
| [Thêm custom targets](./adding-custom-targets.md) | Thêm bất kỳ công cụ nào có thư mục skills |
| [Cấu hình](./configuration.md) | Tài liệu tham chiếu file cấu hình |

---

## Thao tác thường dùng

### Liệt kê các target

```bash
skillshare target list
```

Trang **Targets** của dashboard hiển thị cùng danh sách đó kèm trạng thái của từng target:

![Trang Targets liệt kê từng Agent kèm trạng thái và số lượng máy chủ MCP](/img/targets-list.png)

### Xem chi tiết một target

```bash
skillshare target claude
```

### Đổi chế độ sync

```bash
skillshare target claude --mode symlink
skillshare sync
```

### Thêm custom target

```bash
skillshare target add myapp ~/.myapp/skills
skillshare sync
```

### Xóa target

```bash
skillshare target remove claude
```

---

## Tự động phát hiện

Khi chạy `skillshare init`, các AI CLI đã cài đặt sẽ được tự động phát hiện và thêm thành target.

Chỉ những đường dẫn tồn tại mới được thêm. Xem [Các target được hỗ trợ](./supported-targets.md) để biết danh sách đầy đủ các đường dẫn được kiểm tra.

---

## Liên quan

- [Source & Targets](/docs/understand/source-and-targets) — Các khái niệm cốt lõi
- [Chế độ sync](/docs/understand/sync-modes) — Merge, copy, symlink
- [Lệnh: target](/docs/reference/commands/target) — Chi tiết lệnh target
