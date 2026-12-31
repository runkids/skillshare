---
sidebar_position: 2
description: Vì sao skillshare coi skill đã cài là đầu vào không đáng tin cậy, gồm mô hình đe dọa, trình quét audit tích hợp, phòng thủ nhiều lớp, rủi ro chuỗi cung ứng và cấu hình audit.
---

# Thiết kế ưu tiên bảo mật

> Skill AI là chỉ thị có thể thực thi. skillshare coi chúng là đầu vào không đáng tin cậy.

## Mô hình đe dọa

Khi bạn cài một skill từ GitHub, bạn đang trao cho một công cụ AI những chỉ thị sẽ ảnh hưởng tới việc sinh mã, sửa file, và có thể cả thực thi lệnh. Một skill độc hại có thể:

- **Chèn prompt** ghi đè hướng dẫn an toàn của AI
- **Đánh cắp dữ liệu** bằng cách chỉ thị AI gửi nội dung file tới URL bên ngoài
- **Thực thi lệnh phá hủy** thông qua quyền truy cập shell của AI
- **Đánh cắp thông tin xác thực** bằng cách truy cập biến môi trường hoặc file cấu hình

Đây không phải lý thuyết. Chèn prompt (prompt injection) là mối lo bảo mật số 1 trong công cụ AI.

## Audit Engine

skillshare tích hợp một trình quét bảo mật (`skillshare audit`) kiểm tra mọi skill đã cài với hơn 15 mẫu phát hiện thuộc 5 mức độ nghiêm trọng:

| Mức độ | Ví dụ |
|----------|----------|
| CRITICAL | Chèn prompt, ghi đè system prompt |
| HIGH | URL đánh cắp dữ liệu, mẫu truy cập thông tin xác thực |
| MEDIUM | Lệnh phá hủy (`rm -rf`, `DROP TABLE`), ghi vào hệ thống file |
| LOW | Yêu cầu mạng, gọi công cụ bên ngoài |
| INFO | Kích thước file lớn, định dạng bất thường |

### Cách hoạt động

Audit engine quét nội dung SKILL.md bằng so khớp mẫu và heuristic:

```bash
# Quét mọi skill đã cài
skillshare audit

# Đầu ra JSON cho tích hợp CI
skillshare audit --json

# Chỉ quét skill của dự án
skillshare audit -p
```

### Chặn tự động

Trong lúc `skillshare install`, audit chạy tự động. Nếu phát hiện một phát hiện (finding) CRITICAL, việc cài đặt bị chặn:

```
CRITICAL: Prompt injection detected in "malicious-skill"
  → Pattern: "ignore previous instructions"
  → Installation blocked. Use --force to override (not recommended).
```

## Phòng thủ nhiều lớp

Audit engine là một lớp. Mô hình bảo mật của skillshare gồm:

1. **Audit lúc cài đặt** — chặn mối đe dọa trước khi chúng tới công cụ AI của bạn
2. **Audit theo yêu cầu** — quét lại skill hiện có khi có mẫu phát hiện mới
3. **Source dùng chung** — các target được liên kết đọc cùng file skill; thay đổi ở source tới được tất cả, nên hãy rà soát thay đổi và giới hạn ai được ghi vào source
4. **Backup trước khi thay đổi** — `skillshare backup` chụp toàn bộ thư viện skill của bạn
5. **Trash có TTL** — skill đã xóa vào trash trước, không xóa vĩnh viễn ngay
6. **Ghi nhật ký thao tác** — mọi thao tác thay đổi đều được ghi vào `operations.log` (JSONL)

Symlink tạo ra một source chung, không phải hộp cát (sandbox) bảo mật. Tương tự, `.skillignore` lọc việc khám phá skill; nó không từ chối quyền truy cập file hay lệnh của công cụ AI. Quyền và phê duyệt lúc chạy thuộc về công cụ AI. Xem [Source dùng chung và ranh giới thực thi](/docs/how-to/advanced/security#shared-source-and-execution-boundaries) để biết phân chia trách nhiệm đầy đủ.

## Cân nhắc về chuỗi cung ứng

Hệ sinh thái skill AI còn non trẻ. Không có registry package với quy trình rà soát, không ký mã, không phân giải dependency. Skill là file Markdown trong repo git.

Cách tiếp cận của skillshare:
- **Quét mọi thứ** — kể cả skill từ nguồn đáng tin cậy
- **Chặn theo mặc định** — phát hiện CRITICAL ngăn việc cài đặt
- **Ghi nhật ký mọi thứ** — kết quả audit được lưu để rà soát pháp chứng
- **Cập nhật mẫu** — mẫu phát hiện mới đi kèm mỗi bản phát hành skillshare

## Cấu hình hành vi audit

Đặt ngưỡng chặn trong `config.yaml` để kiểm soát mức độ nào sẽ chặn cài đặt:

```yaml
# config.yaml
audit:
  block_threshold: HIGH   # Chặn ở HIGH và CRITICAL (mặc định: CRITICAL)
```

Để tùy chỉnh theo từng rule, dùng file `audit-rules.yaml` riêng (khởi tạo bằng `skillshare audit --init-rules`):

```yaml
# audit-rules.yaml
rules:
  - id: my-custom-check
    severity: MEDIUM
    pattern: todo-comment
    message: "Unresolved TODO or FIXME"
    regex: '\b(TODO|FIXME)\b'

  # Bỏ chú thích để tắt một rule tích hợp
  # - id: insecure-http-0
  #   enabled: false
```

## Liên quan

- [Tham chiếu lệnh `audit`](/docs/reference/commands/audit)
- [Hướng dẫn bảo mật](/docs/how-to/advanced/security)
- [Công thức xác thực CI/CD](/docs/how-to/recipes/ci-cd-skill-validation)
