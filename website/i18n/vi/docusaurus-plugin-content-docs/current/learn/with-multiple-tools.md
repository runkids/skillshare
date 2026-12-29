---
sidebar_position: 4
description: Cách giữ một source skill luôn sync trên Claude Code, Cursor, Codex và các AI CLI khác bằng cách kiểm tra các target, sync tất cả bằng một lệnh và đặt chế độ sync cho từng target.
---

# Sử dụng skillshare với nhiều công cụ AI

> Một source of truth duy nhất, sync tới mọi AI CLI bạn dùng.

## Vấn đề

Bạn dùng Claude Code ở nơi làm việc, Cursor cho dự án phụ, và Codex để thử nghiệm. Mỗi công cụ có thư mục skill riêng. Giữ chúng sync thủ công thì tốn công và dễ sai.

## Giải pháp

skillshare duy trì một thư mục source duy nhất và sync tới mọi target của bạn bằng một lệnh.

## Bước 1: Cài đặt và khởi tạo

```bash
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

Nếu trình cài đặt in ra hướng dẫn thiết lập PATH, hãy làm theo trước khi chạy các lệnh bên dưới. Nếu không có cảnh báo nào về PATH, bạn không cần thiết lập thêm.

```bash
skillshare init
```

`init` tự động nhận diện mọi công cụ AI đã cài đặt và thêm chúng làm target.

## Bước 2: Kiểm tra các target

```bash
skillshare target list
```

Kết quả mẫu:

```
  claude       ~/.claude/skills (merge)
  cursor       ~/.cursor/skills (merge)
  opencode     ~/.config/opencode/skills (merge)
  universal    ~/.agents/skills (merge)
```

Codex không có hàng riêng: nó đọc thư mục dùng chung `~/.agents/skills`, vì vậy target `universal` bao phủ nó.

## Bước 3: Cài đặt skill

```bash
skillshare install runkids/my-skills
skillshare install anthropics/courses/prompt-eng
```

## Bước 4: Sync mọi thứ

```bash
skillshare sync
```

Một lệnh đẩy mọi skill tới mọi target. Mỗi target nhận symlink trỏ ngược về source duy nhất của bạn.

## Bước 5: Kiểm chứng

```bash
skillshare status
```

Hiển thị trạng thái sync trên mọi target — skill nào đã sync, còn thiếu hoặc đã cũ.

## Điều khiển chế độ theo từng target

Các công cụ khác nhau có nhu cầu khác nhau. Bạn có thể đặt chế độ sync cho từng target:

```bash
# Cursor theo symlink tốt (mặc định)
skillshare target cursor --mode merge

# Một số công cụ cần file thật
skillshare target opencode --mode copy
```

## Tiếp theo là gì?

- [Hiểu các chế độ sync →](/docs/understand/sync-modes)
- [Sync giữa các máy →](/docs/how-to/sharing/cross-machine-sync)
- [Chia sẻ trong nhóm →](/docs/how-to/sharing/organization-sharing)
