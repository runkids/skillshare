---
sidebar_position: 4
description: Cách backup tự động của skillshare hoạt động và cách dùng skillshare backup và restore để liệt kê, restore và dọn dẹp các backup của target, cũng như phục hồi sau các lỗi thường gặp.
---

# Backup & Restore

Bảo vệ skill của bạn và phục hồi sau sai sót.

## Tổng quan

skillshare duy trì các backup tự động và cung cấp lệnh backup/restore thủ công.

```mermaid
flowchart LR
    T1["TARGETS"] -- backup --> B["~/.local/share/skillshare/backups/"]
    B -- restore --> T2["TARGETS"]
```

---

## Backup tự động

Backup được tạo tự động trước:

- `skillshare sync` (skill targets và agent targets)
- `skillshare sync agents` (chỉ agent targets)
- `skillshare target remove`

**Vị trí:** `~/.local/share/skillshare/backups/<timestamp>/` (backup của agent xuất hiện dưới dạng `<target>-agents/` bên cạnh các thư mục `<target>/` thông thường).

**Phạm vi:** Chỉ nội dung target cục bộ được ghi lại. Symlinks ở chế độ merge bị bỏ qua vì chúng trỏ vào source của bạn — `sync` tạo lại chúng. Xem [Những gì được backup](/docs/reference/commands/backup#what-gets-backed-up).

---

## Backup thủ công

### Mọi target

```bash
skillshare backup
```

### Target cụ thể

```bash
skillshare backup claude
```

### Xem trước

```bash
skillshare backup --dry-run
```

---

## Liệt kê backup

```bash
skillshare backup --list
```

**Ví dụ đầu ra:**
```text
All backups in ~/.local/share/skillshare/backups (56.3 KB total)
─────────────────────────────────────────
  2026-09-28_12-52-50  claude, claude-work, cursor, gemini, opencode, universal   11.3 KB  ~/.local/share/skillshare/backups/2026-09-28_12-52-50
  2026-09-28_12-41-50  claude, claude-work, cursor, gemini, opencode, universal   11.2 KB  ~/.local/share/skillshare/backups/2026-09-28_12-41-50
  2026-09-28_12-39-56  claude, claude-work, cursor, gemini, opencode, universal   11.2 KB  ~/.local/share/skillshare/backups/2026-09-28_12-39-56
```

Trong dashboard, **Cài đặt → Backup → Thư mục target** liệt kê cùng các ảnh chụp đó:

![Cài đặt › Backup › Thư mục target với các ảnh chụp và thao tác restore](/img/backup-target-folders.png)

---

## Restore

### Từ backup mới nhất

```bash
skillshare restore claude --force
```

### Từ backup cụ thể

```bash
skillshare restore claude --from 2026-01-19_10-00-00 --force
```

### Xem trước

```bash
skillshare restore claude --dry-run
```

Nếu thư mục target đã có tệp, `restore` sẽ dừng trừ khi bạn thêm `--force`. Tùy chọn này thay thế toàn bộ thư mục, nên các tệp được thêm sau khi backup sẽ bị xóa. Hãy chạy lệnh với `--dry-run` trước để xem backup nào sẽ được dùng. Target ở chế độ `symlink` không cần `--force`.

---

## Restore làm gì

```mermaid
flowchart TD
    TITLE["skillshare restore claude --force"]
    S1["1. Tìm backup mới nhất"]
    S2["2. Chuẩn bị một bản sao bên cạnh target"]
    S3["3. Di chuyển target sang một bên và cài đặt bản sao"]
    TITLE --> S1 --> S2 --> S3
```

**Lưu ý:** Một lần restore đưa lại các file cục bộ và các liên kết bạn tự tạo. Liên kết tới skills đã sync không nằm trong backup; hãy chạy `skillshare sync` để tạo lại chúng.

Nếu target giờ trỏ tới thư mục khác với thư mục backup được tạo từ, restore hiển thị cả hai và hỏi trước. Xem [Backup từ thư mục khác](/docs/reference/commands/restore#other-folder).

---

## Dọn dẹp backup cũ

```bash
skillshare backup --cleanup
```

Xóa các ảnh chụp đã hoàn thành vượt quá giới hạn lưu giữ đã cấu hình và các thư mục `.snapshot-*` bị bỏ dở do backup bị gián đoạn để lại. Các thư mục chưa hoàn thành bị bỏ dở được xóa bất kể giới hạn lưu giữ, ngay cả khi không có ảnh chụp hoàn thành nào. Dọn dẹp bỏ qua thư mục backup trong lúc một backup đang chạy; hãy thử lại sau khi nó kết thúc. Dọn dẹp cũng chạy tự động sau các backup do `sync` tạo, nên lệnh này dùng cho dọn dẹp theo yêu cầu.

Để kiểm tra ảnh chụp dùng bao nhiêu dung lượng:

```bash
du -sh ~/.local/share/skillshare/backups
skillshare backup --cleanup --dry-run   # Xem trước những gì sẽ bị xóa
```

Xem [Backups & Dung lượng đĩa](/docs/reference/commands/backup#backups--disk-space) để biết phạm vi backup khác `.gitignore` và `ignore:` ra sao.

---

## Kịch bản phục hồi

### Vô tình xóa một skill qua symlink

```bash
cd ~/.config/skillshare/skills
git checkout -- deleted-skill/
```

`skillshare restore` không khôi phục được skill này: lệnh này ghi vào thư mục target chứ không phải source, và backup không chứa các liên kết tới skill đã sync. Chỉ Git bảo vệ được source trong trường hợp này; [trash](/docs/reference/commands/trash) giữ những gì chính skillshare gỡ đi (ví dụ `uninstall` hoặc `update --prune`), không giữ những gì bạn xóa bằng tay hoặc qua một liên kết.

### Làm rối chế độ sync

```bash
skillshare restore claude --force
skillshare target claude --mode merge
skillshare sync
```

### Muốn hoàn tác thay đổi gần đây

```bash
skillshare backup --list
skillshare restore claude --from <earlier-timestamp> --force
```

### Phục hồi một agent

Agent có mục backup riêng (`<target>-agents`) và theo cùng luồng như skill:

```bash
# Backup agent thủ công
skillshare backup agents claude

# Restore từ bản mới nhất
skillshare restore agents claude --force

# Restore từ dấu thời gian cụ thể
skillshare restore agents claude --from 2026-01-19_10-00-00 --force
```

Ở chế độ dự án, chỉ agent mới có thể được backup hoặc restore — `skillshare backup -p agents` hoạt động, nhưng `skillshare backup -p` đơn thuần thì báo lỗi. Xem [backup](/docs/reference/commands/backup#agent-backup) để biết rule chế độ dự án.

### Lấy lại phiên bản trước của một file

Nếu một file skill, agent, file chỉ dẫn hoặc file cài đặt công cụ thay đổi trên đĩa trong lúc bạn chỉnh sửa nó trong dashboard, việc lưu sẽ dừng. Hãy sao chép bản nháp của bạn trước khi tải lại trang, rồi gộp chỉnh sửa của bạn vào file mới nhất và lưu lại.

skillshare cũng giữ các phiên bản trước của từng file nó ghi lại, chẳng hạn `AGENTS.md`, `CLAUDE.md`, vị trí của các file dùng chung, `config.yaml` đã lưu trong trình chỉnh sửa của dashboard, và file skill hoặc agent bạn thay đổi từ dashboard hoặc qua MCP `apply_skill_edit`:

```bash
skillshare backup files                               # File có phiên bản đã lưu
skillshare backup files show ~/.claude/CLAUDE.md      # Chọn một ID phiên bản
skillshare backup files restore ~/.claude/CLAUDE.md <id>
```

Dashboard có tính năng tương tự dưới **Cài đặt › Backup › File**, kèm diff trước khi restore. Xem [Lịch sử file](/docs/reference/commands/backup#file-history).

---

## Thực hành tốt nhất

### Trước thao tác rủi ro

```bash
skillshare backup
```

### Sau thay đổi lớn

```bash
skillshare push -m "Major update"  # Backup bằng Git
```

### Bảo trì hằng tuần

```bash
skillshare backup --cleanup
```

---

## Git như một backup

Git cung cấp thêm một lớp backup:

```bash
# Phục hồi skill đã xóa
cd ~/.config/skillshare/skills
git checkout -- deleted-skill/

# Xem lịch sử
git log --oneline

# Restore về commit trước
git checkout <commit-hash> -- specific-skill/
```

---

## Xem thêm

- [backup](/docs/reference/commands/backup) — Tham chiếu lệnh backup
- [restore](/docs/reference/commands/restore) — Tham chiếu lệnh restore
- [trash](/docs/reference/commands/trash) — Quản lý xóa mềm
- [Khắc phục sự cố](/docs/troubleshooting) — Khi mọi thứ trục trặc
