---
sidebar_position: 3
description: Hướng dẫn từng bước dành cho người dùng OpenAI Codex CLI, gồm cài đặt skillshare, cài đặt và sync skill đầu tiên vào Codex, kiểm chứng và các lưu ý riêng cho Codex.
---

# Sử dụng skillshare với Codex

> Từ cài đặt đến lần sync đầu tiên — 5 phút.

## Điều kiện tiên quyết

- Đã cài đặt và dùng được [OpenAI Codex CLI](https://github.com/openai/codex)
- macOS, Linux hoặc Windows

## Bước 1: Cài đặt skillshare

```bash
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

Nếu trình cài đặt in ra hướng dẫn thiết lập PATH, hãy làm theo trước khi chạy các lệnh bên dưới. Nếu không có cảnh báo nào về PATH, bạn không cần thiết lập thêm.

## Bước 2: Khởi tạo

```bash
skillshare init
```

Codex đọc `~/.agents/skills/`, thư mục dùng chung mà Codex ghi nhận là đường dẫn skill ở cấp người dùng. `init` nhận diện Codex qua thư mục cấu hình của nó (`~/.codex/`) và tự động thiết lập target `universal` dùng chung cho Codex.

## Bước 3: Cài đặt skill đầu tiên

```bash
skillshare install runkids/my-skills
```

## Bước 4: Sync

```bash
skillshare sync
```

Skill được symlink tới `~/.agents/skills/`.

## Bước 5: Kiểm chứng

```bash
ls ~/.agents/skills/
```

Bạn sẽ thấy skill đã cài đặt xuất hiện dưới dạng symlink.

## Lưu ý riêng cho Codex

- **Đường dẫn skill**: `~/.agents/skills/` (toàn cục) hoặc `.agents/skills/` (dự án)
- **Thiết lập sẵn có**: nếu cấu hình của bạn vẫn trỏ `codex` tới `~/.codex/skills`, Codex vẫn tiếp tục đọc thư mục đó. Nhưng khi bật thêm `universal`, mọi skill sẽ xuất hiện hai lần — hãy gỡ target `codex` (xem trước bằng `skillshare target remove codex --dry-run`)
- **Giới hạn mô tả**: Codex giới hạn mô tả skill ở 1024 ký tự. Hãy giữ trường `description` trong frontmatter của `SKILL.md` ngắn gọn
- **Chế độ dự án**: Chạy `skillshare init -p` để quản lý skill Codex ở cấp dự án

## Tiếp theo là gì?

- [Quản lý nhiều skill →](/docs/how-to/daily-tasks/organizing-skills)
- [Chia sẻ với nhóm →](/docs/how-to/sharing/organization-sharing)
- [Khám phá thêm skill →](/docs/reference/commands/search)
