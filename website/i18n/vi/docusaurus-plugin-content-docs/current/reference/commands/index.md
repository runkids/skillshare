---
sidebar_position: 1
description: Ánh xạ các mục tiêu thường gặp tới lệnh skillshare thực hiện chúng và nhóm mọi lệnh CLI theo danh mục, từ init và sync tới mcp, hooks, plugin và extras.
---

# Lệnh

Tài liệu tham khảo đầy đủ cho mọi lệnh của skillshare.

## Bạn muốn làm gì?

| Tôi muốn... | Lệnh |
|--------------|---------|
| Thiết lập skillshare lần đầu | [`init`](./init.md) |
| Quản lý các thư mục dự án từ cấu hình toàn cục | [`project`](/docs/reference/commands/project) |
| Cài đặt một skill từ GitHub | [`install`](./install.md) |
| Tạo skill của riêng tôi | [`new`](./new.md) |
| Sync skill tới mọi AI CLI | [`sync`](./sync.md) |
| Khởi động một Agent trên một trong các tài khoản của nó | [`run`](/docs/reference/commands/run) |
| Kiểm tra những gì chưa sync | [`status`](./status.md) / [`diff`](./diff.md) |
| Tìm kiếm skill của cộng đồng | [`search`](./search.md) |
| Cập nhật các skill đã cài đặt | [`check`](./check.md) rồi [`update`](./update.md) |
| Tạm ẩn một skill mà không gỡ bỏ | [`enable` / `disable`](./enable.md) |
| Di chuyển các skill đã cài đặt vào thư mục | [`move`](./move.md) |
| Lưu hoặc sync thay đổi bằng git | [`commit`](./commit.md) / [`push`](./push.md) / [`pull`](./pull.md) |
| Thiết lập một máy chủ MCP một lần cho mọi công cụ | [`mcp`](./mcp.md) |
| Quản lý hook gốc trên các công cụ | [`hooks`](./hooks.md) |
| Quản lý plugin hoàn chỉnh trên các công cụ được hỗ trợ | [`plugin`](./plugin.md) |
| Quản lý tài nguyên không phải skill (rules, lệnh) | [`extras`](./extras.md) |
| Quản lý agent `.md` một file | Hầu hết lệnh chấp nhận `agents`; `install`, `enable` và `disable` dùng `--kind agent` — xem [Agents](/docs/understand/agents) |
| Xem skill nào dùng nhiều token ngữ cảnh nhất | [`analyze`](./analyze.md) |
| Sửa thứ gì đó bị hỏng | [`doctor`](./doctor.md) |
| Bật tự động hoàn thành bằng phím Tab trong shell | [`completion`](./completion.md) |
| Mở dashboard web | [`ui`](./ui.md) |

---

## Tổng quan

| Danh mục | Lệnh |
|----------|----------|
| **Cốt lõi** | `init`, `install`, `uninstall`, `link`, `unlink`, `list`, `search`, `sync`, `status` |
| **Quản lý skill** | `new`, `check`, `update`, `upgrade`, `enable`, `disable`, `move` |
| **MCP Connections** | `mcp` (`add`, `edit`, `import`, `list`, `remove`, `restore`), `sync mcp` |
| **Hook** | `hooks` (`list`, `add`, `edit`, `import`, `enable`, `disable`, `remove`, `sync`, `restore`, `external`, `blocked`) |
| **Quản lý plugin** | `plugin` (`list`, `discover`, `add`, `import`, `unimport`, `inspect`, `sync`, `check`, `update`, `enable`, `disable`, `remove`, `prune`) |
| **Quản lý target** | `target`, `run`, `project`, `diff` |
| **Quản lý extras** | `extras` (`init`, `list`, `remove`, `collect`) |
| **Thao tác sync** | `collect`, `backup`, `restore`, `trash`, `commit`, `push`, `pull` |
| **Bảo mật & Tiện ích** | `analyze`, `audit`, `hub`, `log`, `doctor`, `tui`, `ui`, `completion`, `version` |

---

## Lệnh cốt lõi

| Lệnh | Mô tả |
|---------|-------------|
| [init](./init.md) | Thiết lập lần đầu |
| [install](./install.md) | Thêm một skill từ repo hoặc đường dẫn |
| [uninstall](./uninstall.md) | Gỡ bỏ một skill |
| [link](./link.md) | Liên kết một thư mục skill của riêng bạn vào source |
| [unlink](./unlink.md) | Gỡ một liên kết khỏi source |
| [list](./list.md) | Liệt kê mọi skill |
| [search](./search.md) | Tìm kiếm skill |
| [sync](./sync.md) | Đẩy skill tới mọi target |
| [status](./status.md) | Hiển thị trạng thái sync |

## Quản lý skill

| Lệnh | Mô tả |
|---------|-------------|
| [new](./new.md) | Tạo một skill mới |
| [check](./check.md) | Kiểm tra các bản cập nhật khả dụng |
| [update](./update.md) | Cập nhật một skill hoặc tracked repo |
| [updates](/docs/reference/commands/updates) | Kiểm soát việc kiểm tra phiên bản tự động và thông báo |
| [upgrade](./upgrade.md) | Nâng cấp CLI hoặc skill tích hợp sẵn |
| [enable / disable](./enable.md) | Tạm thời bật hoặc tắt skill |
| [move](./move.md) | Di chuyển skill hoặc thư mục đã cài đặt mà không mất bản ghi cài đặt |

## Quản lý target

| Lệnh | Mô tả |
|---------|-------------|
| [target](./target.md) | Quản lý targets |
| [run](/docs/reference/commands/run) | Khởi động Agent của một target trên tài khoản của nó |
| [project](/docs/reference/commands/project) | Quản lý các thư mục dự án và sync skill, agent và extras của chúng |
| [diff](./diff.md) | Hiển thị khác biệt giữa source và các target |

## Quản lý extras

| Lệnh | Mô tả |
|---------|-------------|
| [extras](./extras.md) | Quản lý tài nguyên không phải skill (rules, lệnh, prompt) |

## MCP, Hook và Plugin

| Lệnh | Mô tả |
|---------|-------------|
| [mcp](./mcp.md) | Định nghĩa máy chủ MCP một lần và sync chúng vào cấu hình gốc của từng công cụ |
| [hooks](./hooks.md) | Quản lý định nghĩa hook gốc, sync và khôi phục |
| [plugin](./plugin.md) | Cài đặt plugin hoàn chỉnh và chọn công cụ nào nhận chúng |

## Thao tác sync

| Lệnh | Mô tả |
|---------|-------------|
| [collect](./collect.md) | Collect skills từ target về source |
| [backup](./backup.md) | Tạo backup của các target |
| [restore](./restore.md) | Restore các target từ backup |
| [trash](./trash.md) | Quản lý các skill đã gỡ cài đặt trong trash |
| [commit](./commit.md) | Tạo một commit git cục bộ mà không đẩy |
| [push](./push.md) | Commit và đẩy lên remote git |
| [pull](./pull.md) | Kéo từ remote git và sync |

## Bảo mật & Tiện ích

| Lệnh | Mô tả |
|---------|-------------|
| [analyze](./analyze.md) | Phân tích mức sử dụng cửa sổ ngữ cảnh |
| [audit](./audit.md) | Quét skill để tìm mối đe dọa bảo mật |
| [log](./log.md) | Xem nhật ký thao tác và audit |
| [doctor](./doctor.md) | Chẩn đoán sự cố |
| [tui](./tui.md) | Bật/tắt chế độ TUI tương tác |
| [ui](./ui.md) | Khởi chạy dashboard web |
| [hub](./hub.md) | Quản lý skill hub sources |
| [completion](./completion.md) | Sinh script tự động hoàn thành cho shell |
| [version](./version.md) | Hiển thị phiên bản CLI |

---

## Flag thường dùng

Hầu hết lệnh hỗ trợ:

| Flag | Mô tả |
|------|-------------|
| `--dry-run`, `-n` | Xem trước mà không thực hiện thay đổi |
| `--help`, `-h` | Hiển thị trợ giúp |

---

## Tham khảo nhanh

```bash
# Thiết lập
skillshare init
skillshare init --remote git@github.com:you/skills.git

# Cài đặt skill
skillshare install anthropics/skills/skills/pdf
skillshare install github.com/team/skills --track

# Tạo skill
skillshare new my-skill

# Sync
skillshare sync
skillshare sync --dry-run

# Điểm kiểm tra git / đa máy
skillshare commit -m "Update skill"
skillshare push -m "Add skill"
skillshare pull

# Trạng thái
skillshare status
skillshare list
skillshare diff

# Bật/tắt skill
skillshare disable draft-*
skillshare enable draft-*

# Bảo trì
skillshare update --all
skillshare analyze
skillshare audit
skillshare log
skillshare doctor
skillshare backup

# Tùy chọn TUI
skillshare tui            # Hiển thị trạng thái hiện tại
skillshare tui off        # Tắt TUI tương tác
skillshare tui on         # Bật lại TUI

# Web UI
skillshare ui
skillshare ui -p          # Chế độ dự án

# Hub
skillshare hub list
skillshare hub add https://hub.example.com/index.json

# Kiểm tra cập nhật
skillshare check

# Quản lý trash
skillshare trash list
skillshare trash restore my-skill

# Tự động hoàn thành shell
skillshare completion bash --install
skillshare completion zsh --install

# Phiên bản
skillshare version
```

---

## Liên quan

- [Tham khảo nhanh](/docs/getting-started/quick-reference) — Bảng tra cứu lệnh
- [Quy trình làm việc](/docs/how-to/daily-tasks) — Các mẫu sử dụng thường gặp
