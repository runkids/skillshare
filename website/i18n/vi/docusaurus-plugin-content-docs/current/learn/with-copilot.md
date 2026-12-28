---
sidebar_position: 2
description: Hướng dẫn từng bước dành cho người dùng GitHub Copilot, gồm cài đặt skillshare, chuyển target Copilot sang copy mode, rồi cài đặt, sync và kiểm chứng skill đầu tiên.
---

# Sử dụng skillshare với GitHub Copilot

> Từ cài đặt đến lần sync đầu tiên — 5 phút.

## Điều kiện tiên quyết

- Đã bật coding agent [GitHub Copilot](https://github.com/features/copilot) trong VS Code hoặc JetBrains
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

Lệnh này nhận diện thư mục skill của Copilot (`~/.copilot/skills/`) và tự động thêm thư mục đó làm target.

## Bước 3: Chuyển sang copy mode (khuyến nghị)

Chúng tôi đã nhận được báo cáo rằng Copilot đôi khi không theo symlink đúng cách. Để tránh sự cố, hãy chuyển target Copilot sang **copy mode**:

```bash
skillshare target copilot --mode copy
```

Copy mode sao chép vật lý các file skill vào `~/.copilot/skills/` thay vì tạo symlink. Đánh đổi là các chỉnh sửa ở source không được phản ánh ngay lập tức — bạn cần chạy `skillshare sync` để lan truyền thay đổi. Nhưng cách này đáng tin cậy hơn trên mọi nền tảng.

:::tip Khi nào dùng chế độ merge (symlink)
Nếu bạn dùng macOS hoặc Linux và Copilot đọc symlink đúng trên máy của bạn, chế độ merge mặc định vẫn hoạt động tốt. Bạn luôn có thể chuyển lại:

```bash
skillshare target copilot --mode merge
```
:::

## Bước 4: Cài đặt skill đầu tiên

```bash
skillshare install runkids/my-skills
```

## Bước 5: Sync

```bash
skillshare sync
```

Skill được sao chép tới `~/.copilot/skills/`. Copilot nhận chúng dưới dạng chỉ dẫn tùy chỉnh.

## Bước 6: Kiểm chứng

```bash
ls ~/.copilot/skills/
```

Bạn sẽ thấy các skill đã cài đặt dưới dạng thư mục thật (ở copy mode) hoặc symlink (ở chế độ merge).

## Lưu ý riêng cho Copilot

- **Đường dẫn skill**: `~/.copilot/skills/` (toàn cục) hoặc `.github/skills/` (dự án)
- **Đường dẫn agent**: `~/.copilot/agents/` (toàn cục) hoặc `.github/agents/` (dự án) — Copilot CLI đọc các agent tùy chỉnh theo cùng định dạng `.agent.md` mà skillshare quản lý, vì vậy `skillshare sync agents` phân phối chúng mà không cần chuyển đổi. Xem [Agent](/docs/understand/agents).
- **Chế độ dự án**: Chạy `skillshare init -p` để quản lý skill Copilot ở cấp dự án — chúng nằm trong `.github/skills/` cùng với codebase của bạn
- **Sự cố symlink**: Nếu Copilot không nhận skill của bạn, hãy kiểm tra xem target có đang ở chế độ merge không (`skillshare status`) và chuyển sang copy mode như mô tả ở trên
- **`.github/copilot-instructions.md`**: Nếu bạn đã có file chỉ dẫn, skill của skillshare bổ sung cho file đó — không thay thế nó

## Tiếp theo là gì?

- [Quản lý nhiều skill →](/docs/how-to/daily-tasks/organizing-skills)
- [Chia sẻ với nhóm →](/docs/how-to/sharing/organization-sharing)
- [Khám phá thêm skill →](/docs/reference/commands/search)
