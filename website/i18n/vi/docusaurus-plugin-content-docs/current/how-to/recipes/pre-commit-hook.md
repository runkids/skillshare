---
sidebar_position: 3
description: Chạy audit skillshare trên mọi commit qua framework pre-commit, bao gồm thiết lập, cấu hình, bỏ qua hook và kết hợp với CI.
---

# Công thức: Hook pre-commit

> Chạy `skillshare audit` tự động trên mọi commit bằng framework [pre-commit](https://pre-commit.com/).

## Khi nào dùng

Hook pre-commit có giá trị nhất khi:

- **Nhiều người đóng góp chỉnh sửa skill** — các thành viên đội có thể vô tình đưa vào các lệnh nguy hiểm (`curl | bash`, `sudo rm -rf`). Hook bắt chúng trước khi chúng vào kiểm soát phiên bản.
- **Skill đến từ các source bên ngoài** — sao chép skill từ GitHub, repo cộng đồng, hoặc nội dung do AI tạo khiến việc xem lại thủ công khó khăn. Quét tự động cung cấp một lưới an toàn.
- **Bạn muốn phản hồi tức thì** — CI cũng bắt các vấn đề, nhưng chỉ sau khi push. Hook cho nhà phát triển phản hồi cục bộ, ngay lập tức trong vài giây.

Bạn có thể bỏ qua nó khi:

- Bạn là tác giả duy nhất và tin tưởng mọi skill của mình
- Skill hiếm khi thay đổi (hook chỉ chạy khi các file `.skillshare/` hoặc `skills/` bị sửa)

## Thiết lập

Thêm vào `.pre-commit-config.yaml` của dự án của bạn:

```yaml
repos:
  - repo: https://github.com/runkids/skillshare
    rev: v0.16.8  # dùng thẻ bản phát hành mới nhất
    hooks:
      - id: skillshare-audit
```

Sau đó cài đặt hook:

```bash
pre-commit install
```

## Cách hoạt động

Hook chạy `skillshare audit -p` mỗi khi bạn commit các thay đổi vào các file khớp với các thư mục `.skillshare/` hoặc `skills/`. Nếu bất kỳ phát hiện nào vượt ngưỡng đã cấu hình, commit bị chặn.

## Cấu hình

Hook tôn trọng các cài đặt `.skillshare/config.yaml` của dự án của bạn:

```yaml
audit:
  block_threshold: high  # chặn khi có phát hiện HIGH+
```

## Bỏ qua hook

Để bỏ qua một lần:

```bash
SKIP=skillshare-audit git commit -m "your message"
```

## Yêu cầu

- CLI `skillshare` phải được cài đặt và có sẵn trong `PATH`
- Dự án phải được khởi tạo bằng `skillshare init -p`

## Kết hợp với CI

Hook pre-commit bắt các vấn đề cục bộ, trong khi [xác thực CI/CD](ci-cd-skill-validation.md) cung cấp một lưới an toàn cho toàn đội. Dùng cả hai để phòng thủ nhiều lớp.
