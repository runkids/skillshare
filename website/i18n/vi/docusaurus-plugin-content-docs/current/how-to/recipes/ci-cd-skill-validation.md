---
sidebar_position: 2
description: Chạy audit bảo mật skillshare, xác thực SKILL.md và kiểm tra sync trên mọi pull request bằng GitHub Action setup-skillshare và các pipeline CI khác.
---

# Công thức: Xác thực skill CI/CD

> Audit và sync skill tự động trong pipeline CI của bạn.

## Tình huống

Bạn có một repository skill của đội và muốn đảm bảo mọi PR:
- Vượt qua audit bảo mật (không có prompt injection, đánh cắp thông tin xác thực, v.v.)
- Xác thực định dạng SKILL.md
- Sync không lỗi

## Giải pháp

### GitHub Actions (với setup-skillshare)

Action [`setup-skillshare`](https://github.com/marketplace/actions/setup-skillshare) xử lý việc cài đặt, khởi tạo và audit bảo mật tùy chọn trong một bước.

```yaml
name: Skill Validation
on:
  pull_request:
    paths:
      - 'skills/**'

jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: runkids/setup-skillshare@v1
        with:
          source: ./skills
          audit: true
          audit-threshold: high
      - run: skillshare sync -g --dry-run
```

### GitHub Actions với tải lên SARIF

Để nhận chú thích PR nội tuyến qua [GitHub Code Scanning](https://docs.github.com/en/code-security/code-scanning), hãy dùng đầu ra SARIF. Khi `audit-output` được đặt, action lưu kết quả và ghi lại mã thoát thay vì thất bại, để file SARIF vẫn có thể được tải lên. Thêm một bước cuối làm job thất bại khi có phát hiện:

```yaml
name: Skill Security Scan
on:
  pull_request:
    paths: ['skills/**']
  push:
    branches: [main]

jobs:
  validate:
    runs-on: ubuntu-latest
    permissions:
      security-events: write
    steps:
      - uses: actions/checkout@v4
      - uses: runkids/setup-skillshare@v1
        id: skillshare
        with:
          source: ./skills
          audit: true
          audit-threshold: high
          audit-format: sarif
          audit-output: results.sarif

      - name: Upload SARIF to Code Scanning
        if: always()
        uses: github/codeql-action/upload-sarif@v3
        with:
          sarif_file: results.sarif
          category: skillshare-audit

      - run: skillshare sync -g --dry-run

      - name: Fail on audit findings
        if: steps.skillshare.outputs.audit-exit-code != '0'
        run: exit 1
```

### Không dùng action (thiết lập thủ công)

Nếu bạn không muốn dùng action, bạn có thể cài đặt skillshare trực tiếp:

```yaml
jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: |
          curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
          echo "$HOME/.local/bin" >> "$GITHUB_PATH"
      - run: skillshare init -g --no-copy --all-targets --no-git --no-skill --source ./skills
      - run: skillshare audit -g --threshold high --format json
      - run: skillshare sync -g --dry-run
```

### GitLab CI

Tạo `.gitlab-ci.yml`:

```yaml
skill-validation:
  image:
    name: ghcr.io/runkids/skillshare-ci:latest
    entrypoint: [""]
  stage: test
  script:
    - skillshare init -g --no-copy --all-targets --no-git --no-skill --source "$CI_PROJECT_DIR/skills"
    - skillshare audit -g --threshold high --format json
    - skillshare sync -g --dry-run
  rules:
    - changes:
        - skills/**/*
```

### Dùng image Docker CI

Để pipeline khởi động nhanh hơn, hãy dùng image CI dựng sẵn:

```yaml
# GitHub Actions
jobs:
  validate:
    runs-on: ubuntu-latest
    container:
      image: ghcr.io/runkids/skillshare-ci:latest
    steps:
      - uses: actions/checkout@v4
      - run: skillshare init -g --no-copy --all-targets --no-git --no-skill --source "$PWD/skills" && skillshare audit -g --format json
```

## Định dạng đầu ra

Lệnh `audit` hỗ trợ nhiều định dạng đầu ra cho các nhu cầu tích hợp CI/CD khác nhau.

### Mã thoát

```bash
# Chặn triển khai nếu bất kỳ skill nào có phát hiện ở mức ngưỡng trở lên
skillshare audit --threshold high
echo $?  # 0 = dưới ngưỡng, 1 = có phát hiện, 2 = lỗi
```

### Đầu ra SARIF

[SARIF (Static Analysis Results Interchange Format)](https://docs.oasis-open.org/sarif/sarif/v2.1.0/sarif-v2.1.0.html) là một tiêu chuẩn OASIS được GitHub Code Scanning, VS Code SARIF Viewer, Azure DevOps, SonarQube và các công cụ phân tích tĩnh khác sử dụng.

```bash
skillshare audit --format sarif              # Xuất ra stdout
skillshare audit --format sarif > results.sarif  # Lưu vào file
```

Đầu ra SARIF bao gồm:
- **Siêu dữ liệu công cụ** — tên công cụ (`skillshare`), phiên bản và URI thông tin
- **Rules** — các mô tả rule đã khử trùng lặp với điểm `security-severity`
- **Kết quả** — mỗi phát hiện được ánh xạ tới một kết quả SARIF với vị trí file và mức độ nghiêm trọng

Ánh xạ mức độ nghiêm trọng tới các mức SARIF:

| Mức độ nghiêm trọng skillshare | Mức SARIF | security-severity |
|---------------------|-------------|-------------------|
| CRITICAL | `error` | 9.0 |
| HIGH | `error` | 7.0 |
| MEDIUM | `warning` | 4.0 |
| LOW | `note` | 2.0 |
| INFO | `note` | 0.5 |

### Báo cáo Markdown

Tạo một báo cáo Markdown độc lập phù hợp để dán vào GitHub Issues, Pull Requests hoặc tài liệu:

```bash
skillshare audit --format markdown               # In ra stdout
skillshare audit --format markdown > report.md   # Lưu vào file
skillshare audit -p --format markdown > report.md  # Chế độ dự án
```

Báo cáo bao gồm:
- **Tiêu đề** — số lượng đã quét, chế độ và ngưỡng
- **Bảng tóm tắt** — số lượng đạt/cảnh báo/thất bại, phân tích mức độ nghiêm trọng, điểm rủi ro, khả năng phân tích
- **Phát hiện** — các bảng theo từng skill với mức độ nghiêm trọng, mẫu, thông điệp và vị trí; các đoạn trích có thể gấp
- **Skill sạch** — danh sách các skill không có phát hiện, phân tách bằng dấu phẩy

### Đầu ra JSON với jq

```bash
# Liệt kê mọi skill có phát hiện CRITICAL
skillshare audit --json | jq '[.results[]? | select(any(.findings[]?; .severity == "CRITICAL"))]'

# Trích xuất điểm rủi ro cho mọi skill
skillshare audit --json | jq '.results[]? | {name: .skillName, score: .riskScore, label: .riskLabel}'

# Đếm phát hiện theo mức độ nghiêm trọng
skillshare audit --json | jq '[.results[]?.findings[]?.severity] | group_by(.) | map({(.[0]): length}) | add // {}'
```

## Xác minh

- Kiểm tra PR đạt: audit thoát với mã 0 (không có phát hiện ở mức ngưỡng trở lên)
- Đầu ra JSON của audit có thể được các công cụ hạ nguồn phân tích
- Tải lên SARIF hiển thị các phát hiện dưới dạng chú thích nội tuyến trên diff PR
- Chạy thử (dry-run) sync hiển thị các thao tác symlink mong đợi

## Biến thể

- **Chặn ở mức nghiêm trọng HIGH**: Thêm `--threshold HIGH` (hoặc `-T HIGH`) vào `audit` — bất kỳ phát hiện HIGH+ nào cũng thoát với mã khác 0
- **Xác minh lockfile của dự án**: Chạy `skillshare install -p --frozen` để làm job thất bại khi các skill của dự án và `.skillshare/skills.lock.json` không khớp; xem [Cài đặt đóng băng cho CI](/docs/reference/commands/install#frozen-install)
- **SARIF cho Code Scanning**: Dùng `--format sarif` với `github/codeql-action/upload-sarif@v3` cho các chú thích PR nội tuyến
- **Xác thực song song**: Chạy audit và sync trong các job CI riêng để phản hồi nhanh hơn
- **Audits theo lịch**: Chạy hằng đêm để bắt các mẫu mới được phát hiện trong các skill hiện có

## Liên quan

- [Hướng dẫn audit bảo mật](/docs/how-to/advanced/security)
- [Tài liệu tham khảo lệnh `audit`](/docs/reference/commands/audit)
- [Tài liệu tham khảo `audit rules`](/docs/reference/commands/audit-rules)
- [Audit Engine](/docs/understand/audit-engine) — Cách công cụ hoạt động
- [Hướng dẫn hộp cát Docker](/docs/how-to/advanced/docker-sandbox)
