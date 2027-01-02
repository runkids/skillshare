---
sidebar_position: 4
description: Tài liệu tham khảo cho skillshare log, lệnh duyệt và lọc nhật ký thao tác cùng nhật ký audit trong TUI hoặc dưới dạng văn bản thuần hay JSONL, theo lệnh, trạng thái hoặc khoảng thời gian.
---

# log

Xem nhật ký thao tác và nhật ký audit được lưu bền vững để gỡ lỗi và phục vụ tuân thủ.

```bash
skillshare log                    # TUI tương tác (mặc định trên TTY)
skillshare log --audit            # Chỉ hiển thị nhật ký audit
skillshare log --tail 50          # Hiển thị 50 mục cuối
skillshare log --cmd sync         # Chỉ hiển thị các mục sync
skillshare log --status error     # Chỉ hiển thị lỗi
skillshare log --since 2d         # Các mục trong 2 ngày qua
skillshare log --stats            # Hiển thị thống kê tóm tắt
skillshare log --json             # Xuất dưới dạng JSONL
skillshare log --no-tui           # Xuất văn bản thuần
skillshare log --clear            # Xóa nhật ký thao tác
skillshare log -p                 # Nhật ký thao tác + audit của dự án
```

## Khi nào nên dùng

- Duyệt và lọc các mục nhật ký theo cách tương tác
- Gỡ lỗi để biết điều gì đã xảy ra trong một thao tác thất bại
- Xem lại dấu vết audit để phục vụ tuân thủ hoặc xử lý sự cố
- Lọc nhật ký theo lệnh, trạng thái hoặc khoảng thời gian để điều tra

## TUI tương tác

Trên TTY, `skillshare log` mở một danh sách thao tác tương tác, với chi tiết của mục đang chọn ở bên cạnh, một bộ lọc và chế độ xem thống kê được chia theo lệnh. Các mục thao tác và audit được gộp lại rồi sắp xếp theo thời gian. Các phím được liệt kê ở cuối màn hình.

Dùng `--no-tui` để bỏ qua TUI và in văn bản thuần thay vào đó:

```bash
skillshare log --no-tui           # Xuất văn bản thuần
skillshare log --no-tui | less    # Chuyển qua pager theo cách thủ công
```

## Những gì được ghi nhật ký

Mọi thao tác CLI và Web UI có thay đổi dữ liệu đều được ghi thành một mục JSONL kèm dấu thời gian, lệnh, trạng thái, thời lượng và các đối số theo ngữ cảnh.

| Lệnh | File nhật ký |
|---------|----------|
| `install`, `uninstall`, `sync`, `push`, `pull`, `collect`, `backup`, `restore`, `update`, `enable`, `disable`, `target`, `project`, `trash`, `config`, `check`, `diff`, `init`, `new`, `upgrade`, `audit-rules`, `audit-accept`, `audit-revoke` | `operations.log` |
| `audit` | `audit.log` |

Các hành động trên Web UI gọi những API này được ghi nhật ký giống như các thao tác CLI.

Nhấn `t` trong TUI `skillshare list` sẽ được ghi nhật ký dưới dạng `enable` hoặc `disable` kèm `via: tui`, cùng `name` và `kind` của mục đó.

Các mục `project` ghi lại `action` (`add`, `update`, `remove`, `localize`, `share`, hoặc `convert` của dashboard) và `root` của dự án, để bạn biết dự án nào đã thay đổi; `remove` còn ghi lại `shared`, giá trị này là true khi bản sao trong `config.yaml` cũng bị xóa. `skillshare project sync` được ghi nhật ký dưới dạng một mục `sync` với cùng hai trường đó.

## Các loại nhật ký

### Chế độ xem mặc định
Hiển thị **cả hai phần** trong cùng một đầu ra:
- Nhật ký thao tác
- Nhật ký audit

```bash
skillshare log
```

### Chế độ xem chỉ audit

Ghi lại các lần quét audit bảo mật tách riêng khỏi các thao tác thông thường.

```bash
skillshare log --audit
```

### Lọc

Thu hẹp kết quả theo lệnh, trạng thái hoặc khoảng thời gian. Khi `--cmd` nhắm tới một nhật ký cụ thể (ví dụ: `--cmd audit` chỉ xuất hiện trong audit.log), phần không liên quan sẽ tự động bị bỏ qua.

```bash
skillshare log --cmd install              # Chỉ các mục install
skillshare log --status error             # Chỉ các lỗi
skillshare log --since 1h                 # Giờ qua (cũng có: 30m, 2d, 1w)
skillshare log --since 2026-01-15         # Từ 0 giờ ngày 15 tháng 1 theo giờ địa phương
skillshare log --cmd sync --status error  # Kết hợp các bộ lọc
```

### Đầu ra JSON

Xuất JSONL thô để viết script và tự động hóa:

```bash
skillshare log --json                     # Tất cả các mục dưới dạng JSONL
skillshare log --json --cmd sync          # JSONL đã lọc
```

## Ví dụ đầu ra (văn bản thuần)

Với `--no-tui` trong terminal (khi chuyển qua pipe, chi tiết của mỗi mục được nối trên một dòng):

```
Operations · last 2
✓ sync      2026-02-10 14:35 · 0.3s
            targets: 3
            scope: global

✗ sync      2026-02-10 14:31 · 0.8s · error
            targets: 3
            failed: 1
            scope: global
  ~/.local/state/skillshare/logs/operations.log

Audit · last 1
✗ audit     2026-02-10 14:36 · 1.1s · blocked
            scope: all-skills
            scanned: 12
            passed: 11
            failed: 1
            failed skills:
              - prompt-injection-skill
              - data-exfil-skill
  ~/.local/state/skillshare/logs/audit.log
```

## Định dạng nhật ký

Các mục được lưu ở định dạng JSONL (mỗi dòng một đối tượng JSON):

```json
{"ts":"2026-02-10T14:30:00Z","cmd":"install","args":{"source":"anthropics/skills/pdf"},"status":"ok","ms":1200}
```

| Trường | Mô tả |
|-------|-------------|
| `ts` | Dấu thời gian ISO 8601 |
| `cmd` | Tên lệnh |
| `args` | Ngữ cảnh riêng của lệnh (source, tên, target, v.v.) |
| `status` | `ok`, `error`, `partial`, hoặc `blocked` |
| `msg` | Thông báo lỗi (khi trạng thái không phải ok) |
| `ms` | Thời lượng tính bằng mili giây |

## Vị trí nhật ký

```
~/.local/state/skillshare/logs/operations.log    # Thao tác toàn cục
~/.local/state/skillshare/logs/audit.log         # Audit toàn cục
<project>/.skillshare/logs/operations.log   # Thao tác của dự án
<project>/.skillshare/logs/audit.log        # Audit của dự án
```

## Theo dõi nhật ký trong Git (chế độ dự án)

Chế độ dự án bỏ qua `.skillshare/logs/` theo mặc định để tránh các commit gây nhiễu.

Nếu nhóm của bạn muốn quản lý phiên bản các file nhật ký, hãy thêm các rules **ghi đè của người dùng** này vào `.skillshare/.gitignore` sau khối được quản lý:

```gitignore
# Ghi đè của người dùng: theo dõi nhật ký
!logs/
!logs/*.log
```

Nếu `.gitignore` ở thư mục gốc của repo cũng bỏ qua `.skillshare/`, hãy thêm các rules hủy bỏ qua (unignore) tương ứng ở đó nữa.

## Tùy chọn

| Flag | Mô tả |
|------|-------------|
| `-a`, `--audit` | Chỉ hiển thị nhật ký audit |
| `-t`, `--tail <N>` | Hiển thị N mục cuối (mặc định: 20; tất cả khi dùng `--json`) |
| `--cmd <name>` | Lọc theo tên lệnh (ví dụ: `sync`, `install`, `audit`) |
| `--status <status>` | Lọc theo trạng thái (`ok`, `error`, `partial`, `blocked`) |
| `--since <dur\|date>` | Lọc theo thời gian (`30m`, `2h`, `2d`, `1w`, hoặc `2006-01-02`) |
| `--stats` | Hiển thị thống kê tóm tắt (tổng số, tỷ lệ thành công, phân tích theo từng lệnh); không dùng cùng `--json` |
| `--json` | Xuất JSONL thô (mỗi dòng một đối tượng JSON) |
| `--no-tui` | Tắt TUI tương tác, dùng đầu ra văn bản thuần |
| `-c`, `--clear` | Xóa file nhật ký đã chọn (thao tác theo mặc định, audit khi dùng `--audit`). Không kết hợp với `--cmd`, `--status` hoặc `--since` |
| `-p`, `--project` | Dùng nhật ký cấp dự án |
| `-g`, `--global` | Dùng nhật ký toàn cục |
| `-h`, `--help` | Hiển thị trợ giúp |

## Web UI

Nhật ký cũng có sẵn trong dashboard web tại `/log`:

```bash
skillshare ui
# Điều hướng tới trang Log
```

Trang Log cung cấp:
- **Các tab** cho `All`, `Operations` và `Audit`
- **Bộ lọc** theo lệnh, trạng thái và khoảng thời gian (1h, 24h, 7d, 30d)
- **Chế độ xem bảng** với thời gian, lệnh, chi tiết, trạng thái và thời lượng
- **Các hàng chi tiết audit** hiển thị tên skill thất bại/cảnh báo khi có
- Các nút điều khiển **Xóa** và **Làm mới**

## Chế độ xem thống kê

### CLI

```bash
skillshare log --stats                # Tóm tắt tất cả các thao tác
skillshare log --stats --cmd sync     # Chỉ thống kê cho sync
skillshare log --stats --since 7d     # Thống kê trong 7 ngày qua
```

## Lưu giữ nhật ký

Nhật ký tự động bị cắt ngắn để ngăn tăng trưởng không giới hạn. Giới hạn mặc định là **1000 mục cho mỗi file nhật ký** (mỗi thao tác CLI hoặc Web UI = 1 mục). `operations.log` và `audit.log` được theo dõi riêng.

Để ghi đè giá trị mặc định, hãy thêm vào `config.yaml`:

```yaml
log:
  max_entries: 500  # số mục cho mỗi file; 0 = không giới hạn (mặc định: 1000)
```

## Xem thêm

- [audit](/docs/reference/commands/audit) — Quét bảo mật (được ghi vào audit.log)
- [status](/docs/reference/commands/status) — Hiển thị trạng thái sync hiện tại
- [doctor](/docs/reference/commands/doctor) — Chẩn đoán các vấn đề thiết lập
