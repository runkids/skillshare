---
sidebar_position: 4
description: Commit các skill theo phạm vi dự án vào một repository bằng skillshare init -p và install -p, để mọi người đóng góp nhận cùng các skill có phiên bản sau khi clone.
---

# Công thức: Quy trình chế độ dự án

> Quản lý các skill theo phạm vi dự án đi cùng codebase của bạn.

## Tình huống

Bạn muốn các skill cụ thể được commit vào repository dự án của mình để:
- Mọi người đóng góp nhận cùng các chỉ dẫn AI
- Skill được quản lý phiên bản cùng mã
- Không cần thiết lập thủ công ngoài việc clone repo

## Giải pháp

### Bước 1: Khởi tạo chế độ dự án

```bash
cd your-project
skillshare init -p
```

Thao tác này tạo `.skillshare/config.yaml` trong thư mục gốc dự án của bạn.

### Bước 2: Cài đặt các skill theo phạm vi dự án

```bash
skillshare install anthropics/courses/prompt-eng -p
skillshare install your-org/team-skills --skill code-review -p
```

Các skill được đặt trong `.skillshare/skills/`.

### Bước 3: Sync tới các target dự án

```bash
skillshare sync -p
```

Thao tác này tạo các symlink từ `.skillshare/skills/` vào các thư mục target cấp dự án (ví dụ `.claude/skills/`, `.cursor/skills/`).

### Bước 4: Commit vào kiểm soát phiên bản

```bash
git add .skillshare/
git commit -m "Add project skills"
```

### Bước 5: Thiết lập cho đồng đội

Khi một đồng đội clone repo:

```bash
git clone your-org/your-project
cd your-project
skillshare sync -p
```

Một lệnh sync mọi skill dự án tới các công cụ AI cục bộ của họ.

## Xác minh

- `.skillshare/config.yaml` tồn tại trong thư mục gốc dự án
- `.skillshare/skills/` chứa các skill đã cài đặt
- `skillshare list -p` hiển thị các skill dự án
- Sau `sync -p`, các thư mục target chứa các symlink

## Biến thể

- **Tự động sync trong dev container**: Thêm `skillshare sync -p` vào `postCreateCommand` của `.devcontainer/devcontainer.json`
- **Chế độ hỗn hợp**: Dùng skill toàn cục cho sở thích cá nhân + skill dự án cho tiêu chuẩn đội
- **Xác thực CI**: Thêm `skillshare audit -p` vào pipeline CI để xác thực các skill dự án

## Liên quan

- [Hướng dẫn thiết lập dự án](/docs/how-to/sharing/project-setup)
- [Hiểu về skill dự án](/docs/understand/project-skills)
- [Hướng dẫn dev container](/docs/learn/with-devcontainer)
