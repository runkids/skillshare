---
sidebar_position: 3
description: Tài liệu tham chiếu cho skillshare unlink, lệnh chuyển một source link cấp một vào trash trong khi giữ nguyên thư mục mà liên kết trỏ tới.
---

# unlink

Gỡ một liên kết được tạo bởi [`skillshare link`](./link.md), hoặc bất kỳ liên kết cấp một nào trong skills source. Chỉ liên kết được chuyển vào trash; thư mục mà nó trỏ tới được giữ nguyên.

```bash
skillshare unlink _dev-skills              # Gỡ liên kết
skillshare unlink dev-skills               # Cùng liên kết (dấu _ ở đầu là tùy chọn)
skillshare unlink _team -p                 # Gỡ source link của dự án
skillshare unlink -- -local                # Kết thúc các tùy chọn cho tên bắt đầu bằng -
```

## Khi nào nên dùng {#when-to-use}

- Ngừng dùng một bản checkout đã liên kết mà không chạm vào các file của nó
- Gỡ một liên kết trước khi liên kết lại dưới tên khác

```text
$ skillshare unlink _dev-skills
✓ Unlinked _dev-skills → trash, kept 7 days; its target is untouched

Next
  skillshare sync                                remove its skills from your targets
  skillshare trash restore _dev-skills --global  undo
```

## Lệnh làm gì {#what-happens}

`unlink` chỉ chuyển mục liên kết vào trash, kể cả khi chính thư mục được liên kết chứa `SKILL.md`. Khi `<name>` không có dấu `_` ở đầu và không tồn tại trong source, `unlink` sẽ khớp với một liên kết cấp một có tên `_<name>` thay vào đó (một mục đã tồn tại với tên bạn gõ sẽ được ưu tiên). Chỉ CLI mới chấp nhận dạng viết tắt này. Dashboard chỉ gỡ liên kết đã chọn. Restore liên kết bằng tên đã lưu của nó, ví dụ `skillshare trash restore _dev`. Trash liệt kê nó dưới dạng `link → <target>`, và `skillshare trash restore <name>` tạo lại liên kết (hoặc junction), không bao giờ tạo bản sao của target mà nó trỏ tới. Chạy `skillshare sync` sau đó để gỡ các skill của nó khỏi các target của bạn. `unlink` cũng quên các bản ghi cài đặt, các audit acceptance và các target override được lưu tại hoặc bên dưới tên liên kết đó; target của nó vẫn không bị chạm vào. Trong chế độ dự án, các mục trong `config.yaml` và các pin trong `skills.lock.json` vẫn còn, vì vậy một lần `install -p` sau này có thể cài đặt lại một skill đã khai báo nếu thư mục của nó bị thiếu, kể cả vào một thư mục khác được liên kết dưới cùng tên. Để loại bỏ một mục như vậy cùng pin của nó, hãy chạy `skillshare uninstall <name>/<skill> -p` và xác nhận, hoặc thêm `--force` trong một script, trước khi bạn liên kết một thư mục khác dưới tên đó. Để liên kết lại cùng thư mục kèm các bản ghi của nó, hãy dùng `skillshare trash restore <name>` thay vì `link`.

Nếu việc dọn dẹp siêu dữ liệu thất bại sau khi liên kết đã chuyển vào trash, CLI và dashboard sẽ cảnh báo rằng bản ghi của nó có thể vẫn còn. Việc gỡ liên kết đã hoàn tất: hãy xử lý lỗi siêu dữ liệu trước khi cài đặt lại thay vì thử lại với liên kết đã không còn.

Lệnh từ chối một tên không phải là liên kết cấp một, vì vậy nó không bao giờ gỡ một skill hoặc thư mục thông thường:

```text
$ skillshare unlink my-skill
✗ cannot unlink my-skill: my-skill is not a link
```

| Lý do | Nguyên nhân |
|--------|-------|
| `<name> not found in source` | Không có gì với tên đó nằm trực tiếp dưới source |
| `<name> is not a link` | Mục đó là thư mục hoặc file thông thường; hãy dùng [`uninstall`](./uninstall.md) |
| `"<name>" is not a first-level name` | Tên chứa dấu phân cách đường dẫn hoặc là `.` / `..` |

Trong dự án, khi gỡ liên kết, quy tắc `.gitignore` được quản lý cũng bị xóa trừ khi cấu hình vẫn khai báo skill hoặc kho được theo dõi cùng tên. Khôi phục liên kết sẽ thêm lại quy tắc.

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--project, -p` | Dùng cấu hình cấp dự án trong thư mục hiện tại |
| `--global, -g` | Dùng cấu hình toàn cục (`~/.config/skillshare`) |
| `--` | Kết thúc các tùy chọn; cho phép tên bắt đầu bằng `-` |
| `--help, -h` | Hiển thị trợ giúp |

## Liên quan {#related}

- [link](./link.md) — Tạo một liên kết
- [trash](./trash.md) — Restore một liên kết đã gỡ
- [Cấu hình — `follow_source_links`](../targets/configuration.md#follow_source_links) — Hành vi khám phá và việc ghi qua liên kết
