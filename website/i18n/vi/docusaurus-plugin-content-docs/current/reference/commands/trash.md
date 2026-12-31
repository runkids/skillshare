---
sidebar_position: 4
description: Tài liệu tham chiếu cho skillshare trash, lệnh liệt kê, restore, xóa và làm trống skill và agent đã gỡ cài đặt được giữ trong trash trong 7 ngày.
---

# trash

Quản lý skill và agent đã gỡ cài đặt trong thư mục trash.

```bash
skillshare trash list                    # TUI tương tác (trong TTY)
skillshare trash list --no-tui           # Đầu ra văn bản thuần
skillshare trash restore my-skill        # Restore từ trash
skillshare trash restore my-skill -p     # Restore ở chế độ dự án
skillshare trash restore -p -- -local    # Kết thúc các tùy chọn nếu tên bắt đầu bằng -
skillshare trash delete my-skill         # Xóa vĩnh viễn khỏi trash
skillshare trash empty                   # Làm trống trash
skillshare trash agents list             # Liệt kê agent trong trash
skillshare trash agents restore tutor    # Restore một agent từ trash
skillshare trash --all list              # Liệt kê skill + agent trong trash
```

## Khi nào nên dùng {#when-to-use}

- Restore một skill hoặc agent bạn vừa gỡ cài đặt (trong vòng 7 ngày)
- Xóa vĩnh viễn các mục trong trash để giải phóng dung lượng
- Kiểm tra những gì trong trash trước khi nó tự hết hạn

## TUI tương tác {#interactive-tui}

Trong một TTY, `trash list` mở một danh sách tương tác các mục trong trash, mới nhất trước. Chọn một hoặc nhiều mục để restore chúng hoặc xóa chúng vĩnh viễn, hoặc làm trống toàn bộ trash; mỗi thao tác đều hỏi trước. Mở một mục hiển thị các file của nó, để bạn kiểm tra trước khi restore. Các phím được liệt kê ở cuối màn hình. Với `--all`, skill và agent được liệt kê cùng nhau. Nếu không, danh sách hiển thị một loại: skill theo mặc định, agent với từ khóa `agents`.

Nếu một số mục thất bại, ví dụ restore một skill mà tên của nó đã tồn tại trong source, các mục còn lại vẫn được xử lý và kết quả liệt kê những gì đã thất bại.

Dùng `--no-tui` để bỏ qua TUI và in văn bản thuần thay vào đó:

```bash
skillshare trash list --no-tui           # Đầu ra văn bản thuần
skillshare trash list --no-tui | less    # Tự đưa qua pager
```

## Bộ lọc loại {#kind-filter}

Theo mặc định, trash hoạt động trên **skill**. Dùng từ khóa vị trí `agents` để nhắm tới agent, hoặc `--all` để bao gồm cả hai:

```bash
skillshare trash list                    # Chỉ skill (mặc định)
skillshare trash agents list             # Chỉ agent
skillshare trash --all list              # Cả skill và agent
skillshare trash agents restore tutor    # Restore một agent trong trash
skillshare trash agents empty            # Chỉ làm trống trash agent
skillshare trash --all empty             # Làm trống cả hai
```

Chỉ `list` và `ls` cho phép đặt loại sau lệnh, ví dụ `skillshare trash list agents`. Chỉ định loại một lần.

Với `--all`, `restore` và `delete` tìm tên trong số skill và agent. Khi một skill và một agent trong trash trùng tên, chúng không thay đổi gì và thoát với mã 1: hãy chọn một bằng `trash skills` hoặc `trash agents` thay vì `--all`, ví dụ `skillshare trash agents restore tutor`. `restore`, `delete` và `empty` cũng từ chối `--all` cùng với `skills` hoặc `agents`.

## Lệnh con {#subcommands}

### list (alias: `ls`)

Hiển thị mọi mục hiện trong trash. Mở TUI tương tác trong một terminal, hoặc in văn bản thuần với `--no-tui` hoặc trong môi trường không phải TTY:

```bash
skillshare trash list
skillshare trash agents list
skillshare trash --all list --no-tui
```

Đầu ra văn bản thuần:

```
Trash
  my-skill      1.2 KB · 2d ago
  old-helper    800 B · 5d ago

2 items, 2.0 KB
  Each item is removed for good 7 days after it was trashed
```

### restore

CLI restore hoặc xóa mục mới nhất với tên đó. Dashboard hoạt động trên phiên bản bạn đã chọn. Nếu nó đã biến mất, hãy làm mới danh sách.

Restore phiên bản trong trash gần nhất trở lại thư mục source:

```bash
skillshare trash restore my-skill
skillshare trash agents restore tutor
```

```
✓ Restore   my-skill → ~/.config/skillshare/skills · trashed 2d ago

Next
  skillshare sync  link it into your targets again
```

Đối với agent, gợi ý restore sẽ đề xuất `skillshare sync agents` thay vào đó.

Khi bạn khôi phục từ thùng rác một kỹ năng đã bỏ chọn trong plugin đã giải nén, kỹ năng đó trở thành kỹ năng độc lập. Lần cập nhật plugin tiếp theo sẽ giữ lại kỹ năng này.

Các mục dưới `plugin-copies/` là bản sao plugin cũ mà [`plugin prune`](./plugin.md#prune-copies) đã chuyển tới đây. Chúng được liệt kê cùng skill, và `restore` đặt một mục trở lại thư mục trạng thái của Skillshare thay vì source, nên không cần sync.

Thư mục dưới `replaced-by-init/<tool>/` là ngoại lệ: [`init`](./init.md) đã đặt chúng ở đó khi nó thay thư mục của một công cụ bằng một liên kết, và source đã chứa cùng skill, nên `restore` từ chối chúng. Hãy tự sao chép một mục trở lại từ thư mục trash bằng tay nếu bạn cần.

Một skill bạn giữ trong một thư mục source tên `agents` bị đưa vào trash cùng các agent. `restore` cũng từ chối nó; hãy tự sao chép nó trở lại từ thư mục trash bằng tay.

Restore cũng đưa trở lại những gì bản cài đặt đã ghi: một skill, tracked repo hoặc agent cài đặt từ GitHub hoặc một remote khác giữ source của nó, nên `update` và `check` vẫn hoạt động. Các mục bị đưa vào trash bởi phiên bản cũ hơn trở lại dưới dạng cục bộ. Skill đến từ [lệnh cài đặt của một CLI](./install.md#cli-skills) có thể cần được chấp thuận lại lệnh ở lần `update` tiếp theo.

Một [source link](../targets/configuration.md#follow_source_links) trong trash được liệt kê là `link → <target>` và được restore thành một liên kết (hoặc junction) trở lại, không bao giờ thành một bản sao của target của nó. Một skill bị đưa vào trash từ phía sau một liên kết được đi theo (`_dev-skills/foo`) được restore vào checkout thật khi `follow_source_links` bật; việc restore thất bại và giữ mục trong trash khi cài đặt tắt hoặc một liên kết lồng nhau bên dưới checkout dẫn tới nơi khác.

Nếu một mục cùng tên đã tồn tại trong source, việc restore sẽ thất bại. Hãy gỡ cài đặt mục hiện có trước hoặc dùng một tên khác.

### delete (alias: `rm`)

Xóa vĩnh viễn một mục khỏi trash:

```bash
skillshare trash delete my-skill
skillshare trash agents delete tutor
```

```
✓ Permanently deleted my-skill
```

### empty

Xóa vĩnh viễn mọi mục khỏi trash (kèm nhắc xác nhận):

```bash
skillshare trash empty
skillshare trash agents empty
```

```
! This will permanently delete 3 items from trash
? Continue? [y/N] y
✓ Emptied trash: 3 items permanently deleted · 0.1s
```

## Backup so với Trash {#backup-vs-trash}

Hai cơ chế an toàn này bảo vệ những thứ khác nhau:

| | backup | trash |
|---|---|---|
| **Bảo vệ** | thư mục target (ảnh chụp sync) | skill và agent trong source (gỡ cài đặt) |
| **Vị trí** | `~/.local/share/skillshare/backups/` | `~/.local/share/skillshare/trash/` (skill), `.../trash/agents/` (agent) |
| **Kích hoạt bởi** | `sync`, `target remove` | `uninstall` |
| **Restore bằng** | `skillshare restore <target>` | `skillshare trash restore <name>` |
| **Tự động dọn dẹp** | sau mỗi `sync` (10 ảnh chụp, 30 ngày, 500 MB) | 7 ngày |

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--` | Kết thúc các tùy chọn để `restore` hoặc `delete` nhận tên bắt đầu bằng `-` |
| `agents` | Từ khóa vị trí — hoạt động trên agent thay vì skill |
| `--all` | Bao gồm cả skill và agent |
| `--force, -f` | `empty`: bỏ qua xác nhận |
| `--no-tui` | Tắt TUI tương tác, dùng đầu ra văn bản thuần |
| `--project, -p` | Dùng trash cấp dự án (`.skillshare/trash/`) |
| `--global, -g` | Dùng trash toàn cục |
| `--help, -h` | Hiển thị trợ giúp |

## Tự động dọn dẹp {#auto-cleanup}

Các mục trong trash đã hết hạn (cũ hơn 7 ngày) được tự động dọn dẹp khi bạn chạy `uninstall` hoặc `sync`. Không cần cron hay tác vụ đã lên lịch.

## Xem thêm {#see-also}

- [uninstall](/docs/reference/commands/uninstall) — Loại bỏ skill (chuyển vào trash)
- [backup](/docs/reference/commands/backup) — Backup thư mục target
- [restore](/docs/reference/commands/restore) — Restore target từ backup
