---
sidebar_position: 6
description: Quy ước đặt tên, tổ chức, quản lý phiên bản, viết và duy trì skill, cùng với cộng tác đội nhóm và thói quen bảo mật, kèm checklist kết thúc.
---

# Thực hành tốt nhất

Quy ước đặt tên, tổ chức và quản lý phiên bản cho skill.

## Đặt tên

### Tên skill

**Nên:**
- Dùng chữ thường với dấu gạch nối: `code-review`, `pdf-tools`
- Mang tính mô tả: `react-component-generator` chứ không phải `rcg`
- Thêm không gian tên cho đội nhóm: `acme-code-review`

**Không nên:**
- Dùng khoảng trắng hoặc ký tự đặc biệt
- Dùng tên chung chung: `helper`, `utils`, `tools`
- Trùng với tên skill phổ biến

### Tên repo

**Cho cá nhân:**
```
my-skills
ai-skills
```

**Cho đội nhóm:**
```
<team>-skills
<org>-skills
```

---

## Tổ chức

### Skill cá nhân

```
~/.config/skillshare/skills/
├── code-review/
├── pdf-tools/
├── git-workflow/
└── _team-skills/      # Tracked repo
```

### Repo đội nhóm

```
team-skills/
├── frontend/
│   ├── react/
│   ├── vue/
│   └── testing/
├── backend/
│   ├── api/
│   └── database/
├── devops/
│   ├── deploy/
│   └── monitoring/
└── README.md
```

### Thư mục skill

```
my-skill/
├── SKILL.md           # Bắt buộc
├── README.md          # Tùy chọn: cho con người
├── examples/          # Tùy chọn: file ví dụ
└── templates/         # Tùy chọn: mẫu mã
```

---

## Quản lý phiên bản

### Thông điệp commit

Tuân theo conventional commits:
```
feat(code-review): add security check
fix(pdf-tools): handle empty files
docs(readme): update installation
```

### Phân nhánh

**Cho cá nhân:**
- Một nhánh `main` duy nhất là đủ
- Dùng nhánh cho thử nghiệm

**Cho đội nhóm:**
- `main` cho skill ổn định
- Nhánh tính năng cho phát triển
- Rà soát PR trước khi gộp

### Thẻ (tag)

Gắn thẻ cho bản phát hành ổn định:
```bash
git tag v1.0.0
git push --tags
```

---

## Viết skill

### Cấu trúc

```markdown
---
name: skill-name
description: One-line description
---

# Skill Name

Brief overview.

## When to Use

Clear trigger conditions.

## Instructions

1. Step one
2. Step two

## Examples

Concrete input/output examples.

## When NOT to Use

Explicit exclusions.
```

### Giấy phép

Thêm trường `license` cho skill đã xuất bản — đặc biệt quan trọng với môi trường doanh nghiệp:

```yaml
---
name: code-review
description: Reviews code for quality
license: MIT
---
```

Thông tin này được hiển thị trong lúc `skillshare install` để người dùng đưa ra quyết định tuân thủ có hiểu biết.

### Nội dung

**Nên:**
- Viết chỉ dẫn rõ ràng, có thể hành động
- Kèm ví dụ
- Nêu rõ trường hợp biên
- Giữ tập trung (một skill = một mục đích)

**Không nên:**
- Viết chỉ dẫn mơ hồ
- Gồm quá nhiều trách nhiệm
- Quên xử lý lỗi
- Bỏ qua kiểm thử

---

## Cộng tác đội nhóm

### Dùng chế độ dự án (`-p`) cho skill riêng của repo

Khi skill gắn chặt với một codebase (kiến trúc, quy tắc miền, luồng triển khai), hãy ưu tiên chế độ dự án:

```bash
skillshare init -p
skillshare install <source> -p
skillshare sync
```

**Vì sao điều này hữu ích:**
- **Onboarding có thể tái tạo**: `.skillshare/config.yaml` đóng vai trò bản kê khai skill di động cho bất kỳ ai clone repo.
- **Phạm vi rõ ràng**: skill dự án ở trong `.skillshare/skills/` thay vì rò rỉ vào quy trình cá nhân toàn cục.
- **Cộng tác an toàn hơn**: thay đổi được rà soát qua luồng PR git thông thường cùng mã dự án.
- **Ít nhiễu hơn trong commit**: `.skillshare/logs/` bị bỏ qua mặc định ở chế độ dự án.

Dùng chế độ toàn cục cho skill cá nhân xuyên dự án; dùng `-p` cho ngữ cảnh đội nhóm riêng của repo.

### Dùng .skillignore cho công cụ nội bộ

Nếu repo đội nhóm của bạn chứa công cụ nội bộ hoặc skill đang dở dang, hãy thêm `.skillignore` để ngăn việc khám phá vô tình:

```text title=".skillignore"
# Ẩn khỏi khám phá công khai
_internal-scripts
test-*
wip-feature
```

Điều này đảm bảo người đóng góp bên ngoài hoặc tự động hóa chạy `skillshare install <repo> --all` sẽ không nhặt phải skill nội bộ.

**Ghi đè cục bộ bằng `.skillignore.local`**: Nếu `.skillignore` của repo dùng chung chặn một skill bạn cần cục bộ, hãy tạo `.skillignore.local` trong cùng thư mục để ghi đè mà không sửa file dùng chung:

```text title="_team-skills/.skillignore.local"
# Bỏ bỏ qua skill riêng của tôi
!private-mine
```

`.skillignore.local` dành để ở cục bộ. `push` và `commit` loại một file mới như vậy khỏi source của chính bạn; trong một repo dùng chung như thế này, hãy thêm nó vào `.gitignore` mà repo đó commit. Nếu bạn đã commit nó trước đó, hãy chạy `git rm --cached .skillignore.local`, commit và push. Lần pull tiếp theo trên các máy khác của bạn sau đó sẽ xóa bản sao của chúng, nên hãy lưu nó trước nếu bạn cần.

### Quyền sở hữu

- Gán người phụ trách cho các danh mục skill
- Ghi trong README ai duy trì cái gì
- Rà soát PR trước khi gộp

### Tài liệu

```
team-skills/
├── README.md           # Chỉ dẫn thiết lập
├── CONTRIBUTING.md     # Cách thêm skill
├── CHANGELOG.md        # Những gì đã thay đổi
└── skills/
    └── ...
```

### Giao tiếp

- Thông báo skill mới trong chat đội nhóm
- Ghi lại thay đổi phá vỡ tương thích
- Thu thập phản hồi từ người dùng

---

## Bảo trì

### Công việc định kỳ

```bash
# Hằng tuần
skillshare update --all     # Cập nhật tracked repos
skillshare doctor           # Kiểm tra vấn đề
skillshare backup --cleanup # Xóa ảnh chụp cũ và thư mục chưa hoàn thành bị bỏ dở

# Hằng tháng
skillshare list             # Rà soát skill đã cài đặt
# Xóa cái không dùng: skillshare uninstall <name>...
```

### Dọn skill không dùng

```bash
# Liệt kê mọi skill
skillshare list

# Xóa những cái bạn không dùng
skillshare uninstall unused-skill
skillshare sync
```

### Cập nhật phụ thuộc

```bash
# Cập nhật CLI
skillshare upgrade --cli

# Cập nhật skill tích hợp
skillshare upgrade --skill

# Cập nhật tracked repos
skillshare update --all
```

---

## Bảo mật

### Thông tin nhạy cảm

**Không bao giờ đưa vào skill:**
- Khóa API
- Mật khẩu
- Thông tin cá nhân
- URL nội bộ

**Thay vào đó:**
- Dùng biến môi trường
- Tham chiếu cấu hình bên ngoài
- Giữ skill ở mức chung chung

### Rà soát trước khi cài đặt

Trước khi cài đặt skill của bên thứ ba:
- Kiểm tra source
- Đọc SKILL.md
- Dùng `--dry-run` trước

Để xem quy trình bảo mật toàn diện, xem hướng dẫn [Bảo mật skill của bạn](/docs/how-to/advanced/security).

---

## Checklist

### Skill mới

- [ ] Tên mang tính mô tả
- [ ] Mô tả rõ ràng
- [ ] Chỉ dẫn có thể hành động
- [ ] Có kèm ví dụ
- [ ] Đã kiểm thử trong AI CLI
- [ ] Không trùng tên

### Repo đội nhóm

- [ ] Cấu trúc thư mục rõ ràng
- [ ] README với chỉ dẫn thiết lập
- [ ] Tên skill có không gian tên
- [ ] `.skillignore` cho công cụ nội bộ
- [ ] Quy trình rà soát PR
- [ ] CHANGELOG được duy trì

---

## Xem thêm

- [Tạo skill](./creating-skills.md) — Hướng dẫn tạo skill
- [Thiết kế skill](/docs/understand/philosophy/skill-design) — Mức độ phức tạp, tính xác định, mẫu bọc CLI
- [Định dạng skill](/docs/understand/skill-format) — Tham chiếu SKILL.md
- [Skill toàn tổ chức](/docs/how-to/sharing/organization-sharing) — Mẫu chia sẻ đội nhóm
