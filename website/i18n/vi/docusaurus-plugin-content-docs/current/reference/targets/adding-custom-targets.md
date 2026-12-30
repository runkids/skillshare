---
sidebar_position: 3
description: Thêm một công cụ AI không được tích hợp sẵn bằng skillshare target add, cùng yêu cầu về đường dẫn, xác minh, thay đổi chế độ sync, xóa bỏ và khắc phục sự cố.
---

# Thêm target tùy chỉnh {#adding-custom-targets}

Thêm bất kỳ công cụ nào có thư mục skills vào skillshare.

## Tổng quan {#overview}

Nếu CLI AI của bạn không nằm trong [danh sách được hỗ trợ](./supported-targets.md), bạn có thể thêm nó thủ công.

---

## Thêm một target {#add-a-target}

```bash
skillshare target add <name> <path>
```

### Ví dụ {#example}

```bash
skillshare target add aider ~/.aider/skills
skillshare sync
```

---

## Yêu cầu {#requirements}

### Đường dẫn phải tồn tại {#path-must-exist}

Hãy tạo thư mục trước nếu cần:

```bash
mkdir -p ~/.myapp/skills
skillshare target add myapp ~/.myapp/skills
```

### Đường dẫn nên kết thúc bằng `/skills` {#path-should-end-with-skills}

Điều này được khuyến nghị nhưng không bắt buộc:

```bash
# Khuyến nghị
skillshare target add myapp ~/.myapp/skills

# Cách này cũng hoạt động
skillshare target add myapp ~/.myapp/prompts
```

---

## Xác minh {#verify}

Sau khi thêm:

```bash
# Kiểm tra target
skillshare target myapp

# Sync tới target mới
skillshare sync

# Xác minh
skillshare status
```

---

## Các tình huống thường gặp {#common-scenarios}

### Thêm công cụ CLI AI mới {#add-new-ai-cli-tool}

```bash
# 1. Tìm nơi công cụ lưu skill
# (Xem tài liệu của công cụ)

# 2. Tạo thư mục nếu cần
mkdir -p ~/.newtool/skills

# 3. Thêm làm target
skillshare target add newtool ~/.newtool/skills

# 4. Sync
skillshare sync
```

### Thêm target riêng cho dự án {#add-project-specific-target}

```bash
# Sync skill tới một dự án cụ thể
skillshare target add myproject ~/projects/myapp/.ai/skills
skillshare sync
```

### Thêm nhiều công cụ {#add-multiple-tools}

```bash
skillshare target add tool1 ~/.tool1/skills
skillshare target add tool2 ~/.tool2/skills
skillshare target add tool3 ~/.tool3/skills
skillshare sync
```

---

## Thay đổi chế độ sync {#change-sync-mode}

Sau khi thêm, bạn có thể thay đổi chế độ sync:

```bash
# Mặc định là chế độ merge
skillshare target myapp --mode symlink
skillshare sync
```

Xem [Các chế độ sync](/docs/understand/sync-modes) để biết chi tiết.

---

## Xóa target {#remove-target}

Nếu bạn không còn cần một target nữa:

```bash
skillshare target remove myapp
```

Việc này:
1. Tạo một backup
2. Thay thế các symlink bằng file thật (trong chế độ merge, chỉ các symlink do source quản lý bị xóa; skill cục bộ được giữ nguyên)
3. Xóa khỏi cấu hình

---

## Khắc phục sự cố {#troubleshooting}

### "path does not exist"

Hãy tạo thư mục trước:

```bash
mkdir -p ~/.myapp/skills
skillshare target add myapp ~/.myapp/skills
```

### Target không sync {#target-not-syncing}

Kiểm tra xem target có đang được bật không:

```bash
skillshare target list
skillshare target myapp
```

### Sai đường dẫn {#wrong-path}

Xóa rồi thêm lại:

```bash
skillshare target remove myapp
skillshare target add myapp /correct/path/skills
```

---

## Liên quan {#related}

- [Các target được hỗ trợ](./supported-targets.md) — Các target tích hợp sẵn
- [Cấu hình](./configuration.md) — Chỉnh sửa cấu hình trực tiếp
- [Các chế độ sync](/docs/understand/sync-modes) — Merge, copy, symlink
