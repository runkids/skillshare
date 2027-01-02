---
sidebar_position: 3
description: Tài liệu tham chiếu cho skillshare restore, lệnh restore một target từ backup mới nhất hoặc một backup cụ thể, với TUI tương tác để duyệt các backup và trash.
---

# restore

Restore một target từ một backup.

```bash
skillshare restore                                            # TUI tương tác (duyệt + restore)
skillshare restore claude --force                             # Backup mới nhất
skillshare restore claude --from 2026-01-19_10-00-00 --force  # Backup cụ thể
skillshare restore claude --dry-run                           # Xem trước
```

Nếu thư mục target đã có tệp, `restore` sẽ dừng trừ khi bạn thêm `--force`. Tùy chọn này thay thế toàn bộ thư mục, nên các tệp được thêm sau khi backup sẽ bị xóa. Hãy chạy lệnh với `--dry-run` trước để xem backup nào sẽ được dùng. Target ở chế độ `symlink` không cần `--force`.

## Khi nào nên dùng {#when-to-use}

- Một lần sync gặp trục trặc và bạn cần đưa một target về trạng thái trước đó
- Bạn vô tình xóa skill khỏi một target
- Duyệt các phiên bản backup một cách tương tác và so sánh với trạng thái hiện tại

## TUI tương tác {#interactive-tui}

Trên một TTY, `skillshare restore` không có đối số trước tiên hỏi restore từ một backup hay từ trash. Đối với backup, hãy chọn một target và duyệt các phiên bản backup của nó: mỗi phiên bản hiển thị ngày, kích thước, và những gì nó sẽ thêm hoặc xóa so với target hiện tại, và các phiên bản cũ có thể bị xóa từ đó. Trash mở TUI trash. Các phím được liệt kê ở cuối màn hình.

Dùng `--no-tui` để bỏ qua TUI và hiển thị một danh sách backup đơn giản thay vào đó.

## Điều gì xảy ra {#what-happens}

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Tìm backup mới nhất"]
    STAGE["2. Chuẩn bị một bản sao bên cạnh target"]
    SWAP["3. Di chuyển target sang một bên và cài đặt bản sao"]
    CMD --> FIND --> STAGE --> SWAP
```

Nếu việc hoán đổi thất bại, restore cố gắng đặt bản gốc trở lại. Nếu việc đó cũng thất bại, lỗi cho bạn biết tìm bản gốc ở đâu.

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--all` | Restore cả skill và agent |
| `--project, -p` | Dùng chế độ dự án (`.skillshare/backups/`); **chỉ agent** |
| `--global, -g` | Dùng chế độ toàn cục (mặc định cho skill) |
| `--from, -f <timestamp>` | Restore từ backup cụ thể |
| `--force` | Thay thế nội dung trong thư mục target. Bắt buộc khi thư mục không trống |
| `--yes, -y` | Restore backup được tạo từ thư mục khác mà không hỏi (xem [Backup từ thư mục khác](#other-folder)) |
| `--dry-run, -n` | Xem trước mà không thay đổi; không cần `--force` |
| `--no-tui` | Bỏ qua TUI tương tác, hiển thị danh sách backup thay vào đó |

`restore` cũng chấp nhận một đối số loại ở vị trí: `skillshare restore agents claude` restore backup agent cho target `claude`.

## Tìm các backup {#finding-backups}

Liệt kê các backup khả dụng:

```bash
skillshare backup --list
```

```
Backups  ~/.local/share/skillshare/backups
  2026-01-20_15-30-00  claude, cursor · 4.2 MB
  2026-01-19_10-00-00  claude · 2.1 MB
  2026-01-18_09-00-00  claude, cursor · 4.0 MB

3 backups, 10.3 MB

Next
  skillshare restore <target> --from <timestamp>  roll a target back
```

## Ví dụ {#examples}

```bash
# Restore từ backup mới nhất
skillshare restore claude --force

# Restore từ backup cụ thể
skillshare restore claude --from 2026-01-19_10-00-00 --force

# Xem trước restore
skillshare restore claude --dry-run
```

## Sau khi restore {#after-restoring}

`restore` thay thế thư mục target bằng nội dung của ảnh chụp. Các backup bỏ qua các liên kết tới skill đã sync (xem [Những gì được backup](/docs/reference/commands/backup#what-gets-backed-up)), nên hãy chạy `sync` sau đó để mang chúng trở lại:

```bash
skillshare restore claude --force  # Restore nội dung cục bộ từ backup
skillshare sync                    # Tạo lại symlink cho các skill đã sync
```

Các file cục bộ đã restore là file thông thường, và các liên kết bạn tự tạo trở lại dưới dạng liên kết. Nếu target chỉ từng chứa skill cục bộ, chỉ restore là đủ.

## Backup từ thư mục khác {#other-folder}

Mỗi backup ghi lại thư mục nó được tạo từ. Khi target giờ trỏ tới một thư mục khác, ví dụ vì đường dẫn của nó đã đổi hoặc tên của nó được dùng lại cho dự án khác, `restore` hiển thị cả hai thư mục và hỏi trước khi thay thế bất cứ thứ gì. `--force` không trả lời câu hỏi này; `--yes` thì có, và các script không có terminal cần nó.

```bash
skillshare restore claude --dry-run # Hiển thị cả hai thư mục mà không hỏi
skillshare restore claude --force --yes     # Restore vào thư mục mới
```

Một dự án được di chuyển hoặc đổi tên cùng với thư mục `.skillshare/` của nó được tính là cùng một thư mục. Các backup được tạo trước khi skillshare ghi lại điều này được restore mà không hỏi.

## Trường hợp sử dụng {#use-cases}

### Xóa vô tình {#accidental-deletion}

Nếu bạn vô tình xóa một skill chỉ có trong thư mục target:

```bash
skillshare restore claude --from 2026-01-19_10-00-00 --force
```

Ở chế độ `merge`, skill đã sync chỉ là một liên kết nên backup không chứa nó: hãy khôi phục bằng Git, hoặc từ [trash](/docs/reference/commands/trash) nếu bạn đã chạy `skillshare uninstall`. Ở chế độ `copy`, backup giữ một bản sao, và `restore` đặt nó lại vào target, không phải vào source.

### Hoàn lại thay đổi {#reverting-changes}

Nếu một lần sync gặp trục trặc:

```bash
skillshare restore claude --force  # Quay lại trạng thái trước sync
```

### Kiểm thử {#testing}

Restore để kiểm thử các phiên bản skill cũ. Hãy backup trạng thái hiện tại trước: `--force` xóa các tệp được thêm sau backup cũ, và chỉ chạy `sync` thì không lấy lại được chúng. Nếu `backup` không có gì để lưu, hãy bỏ qua lần restore thứ hai.

```bash
skillshare backup claude  # Ghi lại timestamp được in ra
skillshare restore claude --from 2026-01-15_10-00-00 --force
# Kiểm thử các skill cũ...
skillshare restore claude --from <new-timestamp> --force
skillshare sync  # Quay lại trạng thái hiện tại
```

### Restore agent {#agent-restore}

Restore agent phản chiếu restore skill nhưng hoạt động trên các mục backup `<target>-agents` song song do `backup agents` tạo (và backup tự động chạy trước `sync agents`):

```bash
skillshare restore agents claude --force               # Backup agent mới nhất cho claude
skillshare restore agents claude --from 2026-01-19_10-00-00 --force
skillshare restore agents claude -p --force            # Agent của dự án
skillshare restore --all claude -p --force             # Chỉ agent của dự án
skillshare restore --all claude --force                # Skill + agent trong một lần
```

Với `--all -g`, skill hoặc agent không có backup được báo là không có gì để restore, và cái còn lại vẫn chạy. Ví dụ, một target chỉ chứa các liên kết tới skill đã sync không có backup skill. Lệnh chỉ thất bại khi cả hai đều không có.

Agent của `claude` và skill của một target tên `claude-agents` được lưu dưới cùng một tên. Mỗi backup ghi lại nó chứa loại nào trong hai loại, và `restore` không bao giờ dùng cái này cho cái kia. Các backup được tạo trước khi skillshare ghi lại điều này bị từ chối khi cả hai target đều được cấu hình; lỗi nêu tên thư mục để sao chép file từ đó.

Trong chế độ dự án, restore — giống backup — chỉ hoạt động trên agent. Hãy dùng `agents` hoặc `--all`. Bỏ qua cả hai cho lỗi này:

```
restore is not supported in project mode (except for agents)
```

Khi liệt kê các backup qua `skillshare backup --list`, các backup agent hiển thị dưới dạng mục riêng với hậu tố `-agents` (ví dụ `claude-agents`). Skill của một target có tên như vậy hiển thị dưới dạng `claude-agents (skills)`.

## Xem thêm {#see-also}

- [backup](/docs/reference/commands/backup) — Tạo và quản lý các backup
- [sync](/docs/reference/commands/sync) — Sync lại sau khi restore
- [Agent](/docs/understand/agents) — Mô hình tài nguyên agent
