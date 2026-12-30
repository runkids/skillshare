---
sidebar_position: 6
description: Cách khởi động sandbox Docker bằng make playground, khám phá các skill demo, audit rules và dự án mẫu của nó, dùng chế độ bare, và dừng nó lại.
---

# Thử skillshare trong Playground

> Một sandbox Docker đã cấu hình sẵn với skill demo, audit rules và một dự án — sẵn sàng khám phá trong vài giây.

## Điều kiện tiên quyết

- Đã cài đặt Docker và Docker Compose
- Clone repo skillshare: `git clone https://github.com/runkids/skillshare.git`

## Khởi động Playground

```bash
cd skillshare
make playground
```

Lệnh duy nhất này:

1. Dựng image Docker sandbox (kèm bộ công cụ Go)
2. Biên dịch binary `skillshare` bên trong container
3. Khởi tạo chế độ toàn cục với mọi target được tự động nhận diện
4. Tạo các skill demo (clean, warning, critical) trên nhiều danh mục
5. Thiết lập một dự án demo với skill cấp dự án và audit rules tùy chỉnh
6. Đưa bạn vào shell tương tác — sẵn sàng khám phá

## Bên trong có gì

### Skill demo (toàn cục)

| Skill | Danh mục | Phát hiện audit |
|-------|----------|----------------|
| `audit-demo-clean` | root | Không có (mốc sạch) |
| `deploy-checklist` | `devops/` | Không có |
| `audit-demo-ci-release` | `security/` | HIGH + MEDIUM (sudo, URL bên ngoài) |
| `audit-demo-debug-exfil` | `security/` | CRITICAL (đánh cắp thông tin xác thực) |
| `audit-demo-external-link` | `security/` | LOW (URL bên ngoài) |
| `audit-demo-dangling-link` | `security/` | LOW (liên kết bị thiếu) + HIGH (thoát khỏi root) |

### Dự án demo (`~/demo-project`)

Một dự án `.skillshare/` đã cấu hình sẵn với:
- `hello-world` — skill dự án sạch
- `demos/audit-demo-release` — công cụ hỗ trợ phát hành có cảnh báo audit
- `guides/code-review` — hướng dẫn rà soát code lồng nhau
- `audit-rules.yaml` tùy chỉnh với rule chính sách TODO/FIXME

### Audit rules tùy chỉnh

Cả `audit-rules.yaml` ở cấp toàn cục và cấp dự án đều được cấu hình sẵn để bạn thấy cách tùy chỉnh rules hoạt động — bật/tắt rules, thêm mẫu tùy chỉnh, đặt danh sách cho phép.

## Những thứ nên thử

```bash
# Kiểm tra những gì đã cài đặt
skillshare status
skillshare list

# Chạy audit bảo mật — xem phát hiện ở các mức độ nghiêm trọng
skillshare audit

# Thử chế độ dự án
cd ~/demo-project
skillshare status          # tự động nhận diện chế độ dự án
skillshare audit           # quét cấp dự án với rules tùy chỉnh

# Khởi chạy dashboard web (cổng 19420)
skillshare-ui              # chế độ toàn cục
skillshare-ui-p            # chế độ dự án

# Khám phá skill lồng nhau
ls ~/.config/skillshare/skills/security/
ls ~/.config/skillshare/skills/devops/
```

## Chế độ bare

Bắt đầu với trạng thái sạch — không tự khởi tạo, không nội dung demo:

```bash
./scripts/sandbox_playground_up.sh --bare
./scripts/sandbox_playground_shell.sh
```

Hữu ích để kiểm thử `skillshare init` từ đầu.

## Dừng Playground

```bash
make playground-down
```

Dữ liệu được lưu trong một volume Docker (`playground-home`). Lần `make playground` tiếp theo sẽ tiếp tục từ chỗ bạn đã dừng.

## Kiến trúc

Playground chạy trong container Docker **chỉ đọc** với các biện pháp tăng cường bảo mật:

- `read_only: true` — hệ thống file không thay đổi được ngoại trừ các volume được chỉ định
- `cap_drop: ALL` — không có capability Linux nào
- `no-new-privileges` — ngăn leo thang đặc quyền
- Volume ghi được: `/sandbox-home` (lâu dài), `/tmp` (tmpfs, 256 MB)
- Cổng `19420` được chuyển tiếp cho dashboard web

Workspace được gắn chỉ đọc từ repo trên máy chủ — bạn có thể sửa code trên máy của mình và dựng lại bên trong container.

## Tiếp theo là gì?

- [Bắt đầu →](/docs/getting-started)
- [Hướng dẫn audit bảo mật →](/docs/how-to/advanced/security)
- [Hướng dẫn sandbox Docker →](/docs/how-to/advanced/docker-sandbox)
