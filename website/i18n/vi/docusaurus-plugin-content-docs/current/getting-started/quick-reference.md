---
sidebar_position: 4
description: Bảng tra cứu lệnh skillshare bao gồm quản lý skill, target, extras, agent và plugin, thao tác sync, quy trình thường gặp, đường dẫn chính và flag dùng chung.
---

# Tra cứu nhanh

Bảng tra cứu lệnh cho skillshare.

## Lệnh cốt lõi

| Lệnh | Mô tả |
|---------|-------------|
| `init` | Thiết lập lần đầu |
| `install <source>` | Thêm một skill |
| `uninstall <name>...` | Gỡ một hoặc nhiều skill |
| `link <path>` | Liên kết một thư mục skill của riêng bạn vào source |
| `unlink <name>` | Gỡ một liên kết khỏi source |
| `list` | Liệt kê mọi skill |
| `search <query>` | Tìm kiếm skill |
| `sync` | Đẩy tới mọi target |
| `status` | Hiển thị trạng thái sync |

## Quản lý skill

| Lệnh | Mô tả |
|---------|-------------|
| `new <name>` | Tạo skill mới |
| `update <name>` | Cập nhật một skill (git pull) |
| `update --all` | Cập nhật mọi repo tracked |
| `check` | Kiểm tra bản cập nhật skill |
| `check --json` | Kiểm tra bản cập nhật (đầu ra JSON) |
| `upgrade` | Nâng cấp CLI và skill tích hợp sẵn |
| `move <name>... <folder>` | Di chuyển skill hoặc thư mục đã cài đặt vào thư mục khác, giữ nguyên bản ghi cài đặt |
| `hub list` | Liệt kê các hub skill đã cấu hình |
| `hub add <url>` | Thêm một hub skill |

## Quản lý target

| Lệnh | Mô tả |
|---------|-------------|
| `target list` | Liệt kê mọi target |
| `target <name>` | Hiển thị chi tiết target |
| `target <name> --mode <mode>` | Thay đổi chế độ sync |
| `target add <name> <path>` | Thêm target tùy chỉnh |
| `target remove <name>` | Gỡ target một cách an toàn |
| `diff [target]` | Hiển thị khác biệt |

## Quản lý extras

| Lệnh | Mô tả |
|---------|-------------|
| `extras init <name> --target <path>` | Thêm một mục extras vào cấu hình |
| `extras init <name> --file <file> --target <path>` | Thêm một extra sync một file (`--as` đổi tên nó tại targets) |
| `extras list` | Liệt kê extras đã cấu hình cùng trạng thái sync |
| `extras remove <name>` | Gỡ một mục extras khỏi cấu hình |
| `extras <name> --add-target <path>` | Thêm một target vào mục extras hiện có |
| `extras <name> --remove-target <path>` | Gỡ một target (thêm `--prune` để xóa file đã sync) |
| `extras collect <name>` | Collect file cục bộ từ target extras vào source |

## Quản lý agent

| Lệnh | Mô tả |
|---------|-------------|
| `list agents` | Liệt kê agent đã cài đặt |
| `install <source> --kind agent` | Chỉ cài đặt agent từ một repo |
| `install <source> -a <name>` | Cài đặt (các) agent cụ thể theo tên |
| `uninstall agents <name>` | Gỡ một agent |
| `sync agents` | Chỉ sync agent tới targets |
| `check agents` | Kiểm tra bản cập nhật agent |
| `audit agents` | Quét bảo mật agent |
| `enable --kind agent <name>` | Bật lại một agent đã tắt |
| `disable --kind agent <name>` | Tắt một agent qua `.agentignore` |

## Quản lý plugin

| Lệnh | Mô tả |
|---------|-------------|
| `plugin` | Mở trình quản lý plugin tương tác |
| `plugin list` | Hiển thị plugin được quản lý và trạng thái cài đặt gốc |
| `plugin discover <source>` | Kiểm tra một thư mục hoặc repo Git |
| `plugin add [source]` | Cài đặt một plugin gốc hoàn chỉnh |
| `plugin import [plugin@market] --from claude` | Tiếp nhận một bản cài đặt gốc hiện có |
| `plugin inspect <name>` | Kiểm tra một gói được quản lý |
| `plugin check [name]` | Kiểm tra thay đổi source mà không áp dụng |
| `plugin update [name \| --all] --target claude` | Cập nhật một target được hỗ trợ từ source đã xem xét |
| `plugin enable [name] --target codex` | Chọn một target cho lần sync tiếp theo |
| `plugin disable [name] --target codex` | Bỏ chọn một target cho lần sync tiếp theo |
| `plugin remove [name]` | Gỡ cài đặt các liên kết được quản lý và gỡ định nghĩa |
| `plugin prune` | Di chuyển các bản sao plugin mà cập nhật và gỡ bỏ để lại vào trash |
| `plugin prune --target omp` | Gỡ marketplace và bộ nhớ đệm OMP mà các lần cập nhật trước để lại và không gì dùng tới (dùng tên tài khoản cho kho của một tài khoản OMP) |
| `sync plugins [name]` | Áp dụng lựa chọn sync plugin; bí danh của `plugin sync` |

Targets: Claude Code, Codex, Cursor, Antigravity (`agy`), Pi và OpenCode.
Chế độ dự án hỗ trợ Claude, Antigravity, Pi và OpenCode.

Bật/tắt chỉ lưu lựa chọn. Lần sync plugin tiếp theo sẽ cài đặt các liên kết đã chọn
hoặc gỡ cài đặt các liên kết đã bỏ chọn trong khi vẫn giữ định nghĩa của chúng.
Plugin bị loại khỏi `sync --all` trừ khi bạn thêm `--plugins`. Dùng `--dry-run --json` để xem trước các sửa đổi;
dùng `--no-tui` với đầu vào tường minh cho tự động hóa. Xem [plugin](../reference/commands/plugin.md)
để biết yêu cầu của client gốc và các target được hỗ trợ.

## Thao tác sync

| Lệnh | Mô tả |
|---------|-------------|
| `sync extras` | Sync tài nguyên không phải skill (rules, lệnh, v.v.) |
| `sync mcp` | Sync cài đặt MCP connection |
| `hooks list` | Liệt kê hook gốc được quản lý |
| `sync hooks` | Sync hook gốc mà không thực thi chúng |
| `sync --all` | Sync skill + agent + extras + MCP + hook (plugin chỉ với `--plugins`) |
| `collect <target>` | Collect skill từ target về source |
| `collect --all` | Collect từ mọi target |
| `backup [target]` | Tạo backup |
| `backup --list` | Liệt kê backups |
| `restore <target>` | Restore từ backup |
| `commit [-m "msg"]` | Tạo commit git cục bộ mà không push |
| `push [-m "msg"] [--pull]` | Commit và push lên remote git; `--pull` hợp nhất thay đổi từ remote trước, rồi sync |
| `pull` | Pull từ git và sync |
| `trash list` | Liệt kê skill đã xóa mềm |
| `trash restore <name>` | Restore một skill đã xóa mềm |

## Tiện ích

| Lệnh | Mô tả |
|---------|-------------|
| `analyze` | Phân tích mức dùng cửa sổ ngữ cảnh (TUI tương tác) |
| `analyze --filter <text>` | Lọc skill theo chuỗi con tên/đường dẫn |
| `analyze --json` | Mức dùng ngữ cảnh dạng JSON |
| `analyze --fail-on <severity>` | Thoát 1 khi có vấn đề lint ở mức độ đó (`error` hoặc `warning`) hoặc nặng hơn |
| `doctor` | Chẩn đoán vấn đề |
| `doctor --json` | Chẩn đoán vấn đề (đầu ra JSON cho CI) |
| `log` | Xem nhật ký thao tác và audit |
| `ui` | Khởi chạy dashboard web trên `localhost:19420` |
| `ui -p` | Khởi chạy dashboard web ở chế độ dự án |
| `completion <shell> --install` | Cài đặt hoàn thành bằng phím Tab cho shell (bash/zsh/fish/powershell/nushell) |
| `version` | Hiển thị phiên bản CLI |
| `make test-docker` | Chạy kiểm thử sandbox Docker ngoại tuyến |
| `make playground` | Khởi động playground + vào shell (một bước) |
| `make playground-down` | Dừng và gỡ playground |
| `./scripts/sandbox.sh <cmd>` | Quản lý sandbox nâng cao (up/down/shell/reset/status/logs/bare) |
| `make ui-build` | Build frontend |
| `make build-all` | Binary đầy đủ kèm frontend |

---

## Quy trình thường gặp

### Cài đặt và sync một skill
```bash
skillshare install anthropics/skills/skills/pdf
skillshare sync
```

### Tạo và triển khai một skill
```bash
skillshare new my-skill
# Sửa ~/.config/skillshare/skills/my-skill/SKILL.md
skillshare sync
```

### Sync giữa các máy
```bash
# Thiết lập (chọn một)
# Tương tác (lời nhắc có hướng dẫn)
skillshare init --remote git@github.com:you/my-skills.git

# Không tương tác (không lời nhắc, tự động phát hiện các target đã cài đặt)
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill

# Điểm kiểm tra cục bộ tùy chọn mà không push
skillshare commit -m "Save local skill edits"

# Máy A: push thay đổi
skillshare push -m "Add new skill"

# Máy B: pull và sync
skillshare pull

# Sửa trên nhiều máy: cả hai chiều trong một lệnh
skillshare push --pull -m "Update skills"
```

Tùy chọn sau này (chỉ khi bạn cài đặt thêm AI CLI sau khi thiết lập):

```bash
skillshare init --discover
```

Với ghi đè chế độ trong lúc discover, chỉ các target mới thêm bị ảnh hưởng:

```bash
skillshare init --discover --select cursor --mode copy
```

### Chia sẻ skill trong nhóm
```bash
# Cài đặt repo của nhóm
skillshare install github.com/team/skills --track

# Cài đặt từ nhánh cụ thể (hoạt động có hoặc không có --track)
skillshare install github.com/team/skills --branch develop --all
skillshare install github.com/team/skills --track --branch develop

# Ghim vào một thẻ hoặc SHA commit (chỉ cài đặt thông thường)
skillshare install github.com/team/skills --branch v1.2.0 --all

# Cập nhật từ nhóm
skillshare update --all
skillshare sync
```

### Phiên playground sandbox
```bash
make playground          # khởi động + vào shell
skillshare --help
ss status
exit                     # rời shell
make playground-down     # dừng container
```

---

## Đường dẫn chính

| Đường dẫn | Mô tả |
|------|-------------|
| `~/.config/skillshare/config.yaml` | File cấu hình |
| `~/.config/skillshare/skills/.metadata.json` | Siêu dữ liệu skill đã cài đặt (tự động quản lý) |
| `~/.config/skillshare/skills/` | Thư mục source của skill |
| `~/.config/skillshare/agents/` | Thư mục source của agent |
| `~/.config/skillshare/extras/<name>/` | Thư mục source của extras |
| `~/.local/state/skillshare/logs/` | Nhật ký thao tác và audit |
| `~/.local/state/skillshare/projects/` | Registry dự án và khóa cục bộ trên máy |
| `~/.local/share/skillshare/backups/` | Thư mục backup |

---

## Flag có trên hầu hết các lệnh

| Flag | Mô tả |
|------|-------------|
| `--dry-run`, `-n` | Xem trước mà không thay đổi gì |
| `--help`, `-h` | Hiển thị trợ giúp |

---

## Xem thêm

- [Tài liệu tham khảo lệnh](/docs/reference/commands) — Tài liệu đầy đủ về các lệnh
- [Khái niệm](/docs/understand) — Giải thích các khái niệm cốt lõi
