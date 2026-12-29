---
sidebar_position: 1
description: Điểm bắt đầu để khắc phục sự cố skillshare, gồm skillshare doctor, cách sửa nhanh khi thiếu skill, symlinks bị hỏng và sự cố cấu hình, cùng những thông tin cần đưa vào issue trên GitHub.
---

# Khắc phục sự cố

Gặp vấn đề? Hãy bắt đầu tại đây.

## Chẩn đoán nhanh

Chạy lệnh doctor:

```bash
skillshare doctor
```

Lệnh này kiểm tra:
- Thư mục source
- File cấu hình
- Khả năng truy cập các target
- Tình trạng symlink
- Trạng thái Git

---

## Bạn đang gặp chuyện gì?

| Vấn đề | Xem tại |
|---------|-------|
| Tôi thấy một thông báo lỗi | [Lỗi thường gặp](./common-errors.md) |
| Có gì đó không hoạt động trên Windows | [Windows](./windows.md) |
| Tôi cần quy trình gỡ lỗi từng bước | [Quy trình khắc phục sự cố](./troubleshooting-workflow.md) |
| Tôi có câu hỏi chung | [Câu hỏi thường gặp](./faq.md) |

---

## Cách sửa nhanh

### Skill không xuất hiện

```bash
skillshare sync
```

### Symlinks bị hỏng

```bash
skillshare sync --force
```

### Sự cố cấu hình

```bash
skillshare doctor
```

### Bắt đầu lại từ đầu

```bash
# Backup của các target không bao gồm config.yaml. Hãy giữ bản gốc và restore MCP, hook, extras và bộ lọc của bạn trước khi sync.
config_file="${SKILLSHARE_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml}"
[ -f "$config_file" ] &&
saved=$(mktemp -d "$HOME/.skillshare-recovery.XXXXXX") &&
  mv "$config_file" "$saved/config.yaml" &&
  printf '%s\n' "$saved/config.yaml" &&
  skillshare init -g
```

---

## Nhận trợ giúp

Nếu bạn không thể tự giải quyết vấn đề:

1. **Thu thập thông tin:**
   ```bash
   skillshare doctor
   skillshare status
   ```

2. **Tìm các issue hiện có:** [GitHub Issues](https://github.com/runkids/skillshare/issues)

3. **Mở issue mới** kèm theo:
   - Kết quả đầu ra của doctor
   - Thông báo lỗi
   - Điều bạn đang cố thực hiện
   - Hệ điều hành

---

## Liên quan

- [Quy trình khắc phục sự cố](./troubleshooting-workflow.md) — Gỡ lỗi từng bước
- [Lệnh: doctor](/docs/reference/commands/doctor) — Chi tiết về lệnh doctor
