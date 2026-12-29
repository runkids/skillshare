---
sidebar_position: 1
description: Hướng dẫn từng bước cho người dùng Claude Code, từ cài skillshare, chạy init, cài skill đầu tiên, sync vào Claude Code và xác minh kết quả.
---

# Dùng skillshare với Claude Code

> Từ cài đặt đến lần sync đầu tiên — 5 phút.

## Điều kiện tiên quyết

- [Claude Code](https://docs.anthropic.com/en/docs/claude-code/overview) đã cài và hoạt động
- macOS, Linux hoặc Windows (WSL)

## Bước 1: Cài skillshare

```bash
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

Nếu trình cài đặt in hướng dẫn thiết lập PATH, hãy làm theo trước khi chạy các lệnh bên dưới. Nếu không có cảnh báo PATH nào, bạn không cần thiết lập thêm.

## Bước 2: Khởi tạo

```bash
skillshare init
```

Lệnh này phát hiện thư mục skill của Claude Code (`~/.claude/skills/`) và tự động thêm làm target.

## Bước 3: Cài skill đầu tiên

```bash
skillshare install anthropics/skills/skills/pdf
```

Skill được tải xuống, audit bảo mật và thêm vào thư mục source của bạn.

## Bước 4: Sync

```bash
skillshare sync
```

Lệnh này tạo symlink từ source của bạn tới `~/.claude/skills/`. Claude Code nhận skill ngay — không cần khởi động lại.

## Bước 5: Xác minh

```bash
ls ~/.claude/skills/
```

Bạn sẽ thấy skill đã cài được liên kết bằng symlink.

## Chi tiết tích hợp Claude Code

- **Đường dẫn skill**: `~/.claude/skills/` (toàn cục) hoặc `.claude/skills/` (dự án)
- **CLAUDE.md**: skill của skillshare dùng định dạng `SKILL.md`, định dạng Claude Code đọc trực tiếp
- **Chế độ dự án**: chạy `skillshare init -p` trong một repo để quản lý `.claude/skills/` theo từng dự án

## Tiếp theo là gì?

- [Quản lý nhiều skill →](/docs/how-to/daily-tasks/organizing-skills)
- [Chia sẻ với nhóm →](/docs/how-to/sharing/organization-sharing)
- [Khám phá thêm skill →](/docs/reference/commands/search)
