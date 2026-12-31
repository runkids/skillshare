---
sidebar_position: 6
description: Cung cấp cho một đồng đội mới các skill tổ chức và dự án trên Claude Code, Codex và Pi bằng một script giới thiệu cùng một cấu hình dự án và lockfile đã commit.
---

# Công thức: Giới thiệu thành viên đội

> Cung cấp cho các đồng đội mới các skill dùng chung và ngữ cảnh dự án của đội.

## Tình huống

Một nhà phát triển mới gia nhập đội của bạn. Họ cần:
- Skill toàn tổ chức (tiêu chuẩn mã, hướng dẫn review)
- Skill riêng của dự án (kiến thức miền, rules kiến trúc)
- Mọi thứ hoạt động trên các công cụ AI của họ (Claude Code, Pi, v.v.)

Một đồng đội dùng Claude Code, một người khác dùng Codex, và nhân viên mới dùng Pi. Cả ba cần một danh sách kiểm tra review nêu rõ API cũ nào cần tránh. Sao chép danh sách kiểm tra đó vào từng công cụ tạo ra các phiên bản riêng lệch nhau khi dự án thay đổi.

Giữ các skill cục bộ của dự án, `.skillshare/config.yaml` và `.skillshare/skills.lock.json` trong repository dự án. Cấu hình khai báo các skill từ xa và các target; lockfile ghi lại các commit skill từ xa. Mỗi đồng đội áp dụng các file đó cục bộ. Các chỉ dẫn dùng chung cho đội ngữ cảnh chung, trong khi mỗi công cụ giữ quyền và hành vi riêng của nó.

## Giải pháp

### Bước 1: Tạo một script giới thiệu

Lưu thành `scripts/setup-skills.sh` trong wiki hoặc repo của đội bạn:

```bash
#!/bin/bash
set -e

echo "Installing skillshare..."
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"

echo "Initializing..."
config="${SKILLSHARE_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml}"
if [ ! -f "$config" ]; then
  skillshare init -g
fi

echo "Installing organization skills..."
skillshare install github.com/your-org/org-skills --track -g

echo "Running security audit..."
skillshare audit -g --threshold high

echo "Syncing to all AI tools..."
skillshare sync -g

echo "Done! Run 'skillshare list -g' to see installed skills."
```

### Bước 2: Nhân viên mới chạy script

```bash
curl -fsSL https://your-org.github.io/setup-skills.sh | sh
```

Hoặc nếu script nằm trong repo của đội:

```bash
git clone your-org/team-tools
./team-tools/scripts/setup-skills.sh
```

### Bước 3: Thiết lập riêng của dự án

Người bảo trì trước tiên làm theo [Thiết lập dự án](/docs/how-to/sharing/project-setup) và commit cấu hình dự án, các skill cục bộ và lockfile. Khi nhân viên mới clone dự án đó:

```bash
cd your-project
skillshare install -p
skillshare audit -p --threshold high
skillshare sync -p
```

`install -p` cài đặt các skill từ xa được khai báo trong `.skillshare/config.yaml`, dùng các commit đã khóa khi có. `audit -p` xem lại các skill dự án, bao gồm các skill cục bộ đã commit. `sync -p` phân phối chúng tới các target đã cấu hình. Chạy các lệnh này theo thứ tự và dừng lại nếu một bước thất bại; một lần audit bị chặn cần được xem lại trước khi sync.

Sau khi pull các bản cập nhật dự án, lặp lại chuỗi này. Git chuyển cấu hình và lockfile; nó không tự cài đặt các skill từ xa còn thiếu hoặc làm mới các bản sao target. Hãy xem lại các bản cập nhật skill có chủ đích trong một PR và commit các thay đổi lockfile kết quả.

### Bước 4: Xác minh mọi thứ hoạt động

```bash
# Kiểm tra các skill toàn cục
skillshare list -g

# Kiểm tra các skill dự án
skillshare list -p

# Kiểm tra trạng thái sync
skillshare status -p
```

## Xác minh

- `skillshare list -g` hiển thị các skill tổ chức
- `skillshare list -p` hiển thị các skill cục bộ và từ xa đã cài đặt của dự án
- `skillshare status -p` hiển thị các target dự án đã cấu hình đã được sync
- Mở một công cụ AI đã cấu hình hiển thị các skill mong đợi; hãy thử danh sách kiểm tra review với một ví dụ API cũ đã biết

## Biến thể

- **Giới thiệu bằng dev container**: Nếu đội của bạn dùng dev container, thêm skillshare vào `.devcontainer/Dockerfile` và `postCreateCommand` — các skill sẵn sàng khi container khởi động
- **Cài đặt dựa trên Homebrew**: Thay `curl | sh` bằng `brew install skillshare` cho các đội macOS/Linux
- **Khám phá hub**: Chỉ nhân viên mới tới hub của bạn: `skillshare search --hub https://your-org.github.io/skillshare-hub.json`

## Liên quan

- [Hướng dẫn bắt đầu](/docs/getting-started)
- [Chia sẻ trong tổ chức](/docs/how-to/sharing/organization-sharing)
- [Thiết lập dự án](/docs/how-to/sharing/project-setup)
- [Hướng dẫn dev container](/docs/learn/with-devcontainer)
