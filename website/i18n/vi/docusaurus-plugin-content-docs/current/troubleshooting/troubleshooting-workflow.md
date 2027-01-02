---
sidebar_position: 2
description: Quy trình từng bước để chẩn đoán sự cố skillshare bằng doctor và status, xác định nguyên nhân, áp dụng cách sửa, kiểm chứng kết quả và khôi phục từ backup.
---

# Quy trình khắc phục sự cố

Cách tiếp cận có hệ thống để chẩn đoán và khắc phục sự cố.

## Tổng quan

```mermaid
flowchart LR
    DIAGNOSE["CHẨN ĐOÁN"] --> IDENTIFY["XÁC ĐỊNH"] --> FIX["SỬA"] --> VERIFY["KIỂM CHỨNG"]
```

---

## Bước 1: Chẩn đoán

Chạy lệnh doctor:

```bash
skillshare doctor
```

**Lệnh này kiểm tra:**
- Thư mục source tồn tại và hợp lệ
- File cấu hình được định dạng đúng
- Tất cả các target đều truy cập được
- Symlinks không bị hỏng
- Trạng thái repo Git (nếu đã khởi tạo)
- Tính hợp lệ của định dạng skill

---

## Bước 2: Xác định vấn đề

### Triệu chứng và nguyên nhân thường gặp

| Triệu chứng | Nguyên nhân có thể | Cách sửa nhanh |
|---------|--------------|-----------|
| Skill không hiển thị trong AI CLI | Chưa sync | `skillshare sync` |
| Symlink bị hỏng | Source đã bị xóa | Restore hoặc cài đặt lại |
| Lỗi cấu hình | YAML không hợp lệ | `skillshare doctor` hiển thị chi tiết |
| Không push/pull được | Sự cố Git | Kiểm tra trạng thái git thủ công |
| Bị từ chối quyền (permission denied) | Sai quyền sở hữu | Kiểm tra quyền của file |

---

## Bước 3: Sửa

### Sự cố sync

```bash
# Sync lại tất cả các target
skillshare sync

# Sync cưỡng bức (tạo lại các symlink)
skillshare sync --force
```

### Symlinks bị hỏng

```bash
# Kiểm tra trạng thái
skillshare status

# Sync để tạo lại
skillshare sync
```

### Sự cố cấu hình

```bash
# Xem cấu hình hiện tại
cat "${SKILLSHARE_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml}"

# Backup của các target không bao gồm config.yaml. Hãy giữ bản gốc và restore MCP, hook, extras và bộ lọc của bạn trước khi sync.
config_file="${SKILLSHARE_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml}"
[ -f "$config_file" ] &&
saved=$(mktemp -d "$HOME/.skillshare-recovery.XXXXXX") &&
  mv "$config_file" "$saved/config.yaml" &&
  printf '%s\n' "$saved/config.yaml" &&
  skillshare init -g
```

### Sự cố Git

```bash
cd ~/.config/skillshare/skills

# Kiểm tra trạng thái
git status

# Pull thất bại (có thay đổi cục bộ)
git stash
git pull
git stash pop

# Push thất bại (remote đi trước)
git pull
git push
```

### Sự cố target

```bash
# Gỡ bỏ và thêm lại
skillshare target remove claude
skillshare target add claude ~/.claude/skills
skillshare sync
```

---

## Bước 4: Kiểm chứng

```bash
# Kiểm tra trạng thái
skillshare status

# Chạy lại doctor
skillshare doctor

# Kiểm tra trong AI CLI
# (gọi một skill)
```

---

## Các lựa chọn khôi phục

### Khôi phục nhẹ

```bash
# Chỉ cần sync lại
skillshare sync
```

### Khôi phục trung bình

```bash
# Restore từ một backup được tạo trước khi có sự cố
skillshare backup --list
skillshare restore claude --from <timestamp> --force
skillshare sync
```

`--force` thay thế toàn bộ thư mục, nên các tệp được thêm sau khi backup sẽ bị xóa. Hãy chạy lệnh với `--dry-run` trước để kiểm tra.

### Khôi phục nặng (bắt đầu lại từ đầu)

```bash
# Backup trạng thái hiện tại
skillshare backup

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
   skillshare doctor > doctor-output.txt
   skillshare status >> doctor-output.txt
   ```

2. **Xem Câu hỏi thường gặp:** [Lỗi thường gặp](/docs/troubleshooting/common-errors)

3. **Báo cáo vấn đề:** [GitHub Issues](https://github.com/runkids/skillshare/issues)
   - Đính kèm kết quả đầu ra của doctor
   - Đính kèm thông báo lỗi
   - Mô tả điều bạn đang cố thực hiện

---

## Liên quan

- [Lỗi thường gặp](/docs/troubleshooting/common-errors) — Thông báo lỗi và giải pháp
- [Sự cố Windows](/docs/troubleshooting/windows) — Các vấn đề riêng của Windows
- [Câu hỏi thường gặp](/docs/troubleshooting/faq) — Các câu hỏi thường gặp
- [Lệnh: doctor](/docs/reference/commands/doctor) — Lệnh doctor
