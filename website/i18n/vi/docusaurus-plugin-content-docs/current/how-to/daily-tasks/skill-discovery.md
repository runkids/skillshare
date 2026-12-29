---
sidebar_position: 3
description: Cách tìm skill cộng đồng bằng skillshare search, duyệt và đánh giá các repository, rồi cài đặt và sync chúng, cùng các source skill phổ biến và tùy chọn cài đặt.
---

# Khám phá skill

Tìm, đánh giá và cài đặt skill từ cộng đồng.

## Tổng quan

```mermaid
flowchart LR
    SEARCH["TÌM KIẾM"] --> BROWSE["DUYỆT"] --> EVALUATE["ĐÁNH GIÁ"] --> INSTALL["CÀI ĐẶT"] --> SYNC["SYNC"]
```

---

## Bước 1: Tìm kiếm

Tìm skill theo từ khóa, hoặc duyệt các skill phổ biến:

```bash
skillshare search              # Duyệt các skill phổ biến
skillshare search pdf
skillshare search "code review"
skillshare search react
```

---

## Bước 2: Duyệt các repository

Khám phá skill trong một repository:

```bash
# Skill chính thức của Anthropic
skillshare install anthropics/skills

# Skill cộng đồng
skillshare install ComposioHQ/awesome-claude-skills
```

Thao tác này vào **chế độ khám phá** — hiển thị mọi skill có sẵn trong repo.

---

## Bước 3: Đánh giá

Trước khi cài đặt, hãy cân nhắc:

- **Nó có giải quyết vấn đề của tôi không?** Đọc mô tả
- **Nó có được bảo trì tốt không?** Kiểm tra hoạt động của repo
- **Nó có xung đột không?** Kiểm tra trùng tên với các skill hiện có

Xem trước những gì sẽ được cài đặt:
```bash
skillshare install anthropics/skills/skills/pdf --dry-run
```

---

## Bước 4: Cài đặt

### Một skill

```bash
skillshare install anthropics/skills/skills/pdf
```

### Nhiều skill từ một repo

```bash
# Duyệt tương tác
skillshare install anthropics/skills

# Chọn các skill cụ thể (không tương tác)
skillshare install anthropics/skills -s pdf,commit

# Cài đặt mọi skill
skillshare install anthropics/skills --all
```

### Toàn bộ repo (cho đội nhóm)

```bash
skillshare install github.com/team/skills --track
```

---

## Bước 5: Sync

Đừng quên sync sau khi cài đặt:

```bash
skillshare sync
```

---

## Các source skill phổ biến

| Source | URL |
|--------|-----|
| Anthropic chính thức | `anthropics/skills` |
| Vercel Agent Skills | `vercel-labs/agent-skills` |
| Cộng đồng | [skillsmp.com](https://skillsmp.com/) |

---

## Lệnh khám phá

| Lệnh | Mục đích |
|---------|---------|
| `search` | Duyệt các skill phổ biến |
| `search <query>` | Tìm kiếm skill |
| `check` | Kiểm tra các bản cập nhật có sẵn |
| `install <repo>` | Duyệt repo (chế độ khám phá) |
| `install <repo/path>` | Cài đặt skill cụ thể |
| `list` | Hiển thị các skill đã cài đặt |

---

## Tùy chọn cài đặt

```bash
# Tên tùy chỉnh
skillshare install anthropics/skills/skills/pdf --name my-pdf

# Ép ghi đè
skillshare install anthropics/skills/skills/pdf --force

# Cập nhật bản hiện có
skillshare install anthropics/skills/skills/pdf --update

# Theo dõi để chia sẻ trong đội
skillshare install github.com/team/skills --track
```

`--name` chỉ hợp lệ khi target cài đặt là một skill duy nhất.  
Dùng `--name` với khám phá repo trả về nhiều skill sẽ trả về một lỗi.

---

## Sau khi cài đặt

### Xác minh

```bash
skillshare list
skillshare status
```

### Kiểm tra

Dùng skill trong AI CLI của bạn để đảm bảo nó hoạt động như mong đợi.

### Kiểm tra bản cập nhật

```bash
skillshare check              # Xem những gì có bản cập nhật
```

### Cập nhật sau

```bash
# Một skill (có siêu dữ liệu source)
skillshare install pdf --update

# Tracked repo
skillshare update _team-skills
```

---

## Xem thêm

- [search](/docs/reference/commands/search) — Tài liệu tham khảo lệnh search
- [install](/docs/reference/commands/install) — Tài liệu tham khảo lệnh install
- [Chỉ mục hub](/docs/how-to/sharing/hub-index) — Quản lý các hub skill
- [Quy trình hằng ngày](./daily-workflow.md) — Sau khi cài đặt, dùng hằng ngày
