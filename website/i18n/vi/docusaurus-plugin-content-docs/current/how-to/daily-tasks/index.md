---
sidebar_position: 1
description: Chọn đúng hướng dẫn quy trình skillshare cho dùng hằng ngày, chia sẻ bộ nhớ, khám phá, backup, hoặc skill dự án, kèm chuỗi lệnh nhanh cho chu trình hằng ngày, khám phá và an toàn.
---

# Quy trình

Các mẫu sử dụng phổ biến cho skillshare.

## Chọn quy trình của bạn

| Tôi muốn... | Quy trình |
|-------------|----------|
| Dùng skill hằng ngày | [Quy trình hằng ngày](./daily-workflow.md) |
| Chia sẻ bộ nhớ giữa các công cụ AI | [Chia sẻ bộ nhớ](./sharing-memory.md) |
| Tìm và cài đặt skill mới | [Khám phá skill](./skill-discovery.md) |
| Bảo vệ skill của tôi | [Backup & Restore](./backup-restore.md) |
| Quản lý skill theo phạm vi dự án | [Quy trình dự án](./project-workflow.md) |
| Sửa thứ gì đó bị hỏng | [Khắc phục sự cố](/docs/troubleshooting) |

---

## Tham chiếu nhanh

### Chu trình hằng ngày
```bash
# Chỉnh sửa skill (ở source hoặc bất kỳ target nào)
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md

# Sync tới mọi target (nếu cần)
skillshare sync

# Push tới remote (nếu dùng sync giữa các máy)
skillshare push -m "Update my-skill"
```

### Chu trình khám phá
```bash
# Tìm skill
skillshare search pdf

# Duyệt một repo
skillshare install anthropics/skills

# Cài đặt và sync
skillshare install anthropics/skills/skills/pdf
skillshare sync
```

### Chu trình an toàn
```bash
# Trước thay đổi rủi ro
skillshare backup

# Nếu thứ gì đó hỏng
skillshare restore claude --force

# Kiểm tra sức khỏe
skillshare doctor
```
