---
sidebar_position: 2
description: Tài liệu tham chiếu cho skillshare backup, lệnh tạo, liệt kê, dọn dẹp và xóa các backup của thư mục target skill và agent, đồng thời giải thích nội dung được backup và dung lượng đĩa.
---

# backup

Tạo, liệt kê và quản lý các backup của thư mục target.

```bash
skillshare backup              # Backup mọi target skill
skillshare backup claude       # Backup một target cụ thể
skillshare backup agents       # Backup mọi target agent
skillshare backup --all        # Backup skill + agent
skillshare backup --list       # Liệt kê mọi backup
skillshare backup --cleanup    # Xóa snapshot cũ và thư mục chưa hoàn tất bị bỏ lại
skillshare backup --delete 2026-01-19_10-00-00  # Xóa một backup
skillshare backup files        # Các phiên bản của từng file mà skillshare đã viết lại
```

## Khi nào dùng

- Tạo backup thủ công trước những thay đổi rủi ro
- Liệt kê các backup hiện có để kiểm tra lựa chọn khôi phục
- Dọn dẹp snapshot cũ và thư mục chưa hoàn tất bị bỏ lại, hoặc xóa một backup bạn không còn cần
- Lấy lại phiên bản cũ hơn của một file như `AGENTS.md` hoặc `CLAUDE.md`

## Backup tự động

Backup được tạo **tự động** trước:
- `skillshare sync` (target skill và target agent)
- `skillshare sync agents` (chỉ target agent)
- `skillshare target remove`

Vị trí: `~/.local/share/skillshare/backups/<timestamp>/` (toàn cục), `.skillshare/backups/` (chế độ dự án, chỉ agent)

Nếu sao lưu nhiều lần trong cùng một giây, phiên bản có thay đổi sẽ có dấu thời gian muộn hơn. Khi chỉ sao lưu một target và nội dung không đổi, có thể dùng lại snapshot mới nhất. Các target trong cùng một đợt dùng chung dấu thời gian để được giữ lại cùng nhau khi dọn dẹp.

Chính sách lưu giữ được áp dụng tự động sau mỗi backup tự động, dùng cùng chính sách như `--cleanup`. Bạn không cần tự tỉa bớt snapshot bằng tay.

## Các lệnh

### Tạo backup

```bash
skillshare backup              # Mọi target
skillshare backup claude       # Một target cụ thể
skillshare backup --dry-run    # Xem trước
```

### Liệt kê backup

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

### Dọn dẹp backup cũ {#cleanup-old-backups}

```bash
skillshare backup --cleanup           # Xóa snapshot cũ và thư mục chưa hoàn tất bị bỏ lại
skillshare backup --cleanup --dry-run # Xem trước việc dọn dẹp
```

Chính sách lưu giữ mặc định cho snapshot đã hoàn tất:
- Giữ 10 backup gần nhất
- Xóa backup cũ hơn 30 ngày
- Giới hạn tổng dung lượng ở 500 MB

Thay đổi giới hạn số lượng và dung lượng trong cấu hình toàn cục, hoặc từ phần tóm tắt lưu giữ trên tab **Target folders** của dashboard. `0` nghĩa là không giới hạn. Giới hạn 30 ngày là cố định, và snapshot của dự án giữ nguyên mặc định.

```yaml
backup:
  max_count: 20      # mặc định 10
  max_size_mb: 1000  # mặc định 500
```

Snapshot mới nhất luôn được giữ, ngay cả khi nó cũ hơn 30 ngày hoặc một mình đã vượt giới hạn dung lượng — bạn không bao giờ bị mất điểm restore. Mọi backup target từ một lần `sync` dùng chung một snapshot, nên các giới hạn không bao giờ xóa một phần trong số đó trước khi lần sync thay thế file.

Chính sách này cũng chạy tự động sau mỗi lần `sync`, nên `--cleanup` chỉ cần khi bạn muốn tỉa bớt theo yêu cầu.

Việc dọn dẹp cũng xóa các thư mục `.snapshot-*` chưa hoàn tất do một backup bị gián đoạn để lại, ngay cả khi không có snapshot đã hoàn tất nào. Các thư mục này không được `--list` liệt kê hay tính vào tổng dung lượng của nó. `--cleanup --dry-run` đưa chúng vào bản xem trước mà không xóa. Nếu một backup vẫn đang được ghi, việc dọn dẹp bỏ qua thư mục backup đó; hãy chạy dọn dẹp lại sau khi nó kết thúc.

### Xóa một backup

```bash
skillshare backup --delete 2026-01-19_10-00-00            # Xóa một snapshot
skillshare backup --delete 2026-01-19_10-00-00 --dry-run  # Hiển thị những gì sẽ bị xóa
skillshare backup --delete 2026-01-19_10-00-00 -p         # Từ .skillshare/backups/ của dự án
```

Dấu thời gian là tên thư mục mà `--list` hiển thị. Toàn bộ snapshot bị xóa, bao gồm mọi target trong đó.

### Lịch sử file {#file-history}

Trước khi skillshare viết lại hoặc thay thế một file đơn lẻ — một file chỉ dẫn như `AGENTS.md` hoặc `CLAUDE.md`, một vị trí của [file dùng chung](/docs/how-to/daily-tasks/sharing-instructions#backups), `config.yaml` khi bạn lưu nó trong trình chỉnh sửa của dashboard, hoặc một file skill hay agent trong source của bạn mà trình chỉnh sửa của dashboard, cài đặt target của dashboard, hay MCP [`apply_skill_edit`](/docs/reference/commands/mcp#edit-skills-over-mcp) thay đổi — nó lưu lại nội dung cũ. `backup files` liệt kê và restore các phiên bản đó. Một file cục bộ mà `sync extras --force` thay thế cũng được lưu theo cùng cách.

```bash
skillshare backup files                                   # Các file có phiên bản đã lưu
skillshare backup files show ~/.claude/CLAUDE.md          # Các phiên bản của một file, mới nhất trước
skillshare backup files restore ~/.claude/CLAUDE.md origin
skillshare backup files restore ./CLAUDE.md 1769000000000000000.shim --dry-run
```

```
Versions  ~/.claude/CLAUDE.md
  1769000000000000000.edit        2026-01-21 12:53:20  history/edit          2.1 KB  # Team rules
  drift:1768900000000000000.mode  2026-01-20 09:06:40  drift/mode            1.9 KB  # Team rules
  origin                          2026-01-10 08:00:00  origin                1.2 KB  # My notes
```

Mỗi phiên bản có một ID:

| ID | Loại | Ý nghĩa |
|----|------|---------|
| `<time>[.<reason>]` | `history` | Được lưu trước khi skillshare ghi file |
| `drift:<time>[.<reason>]` | `drift` | Một chỉnh sửa của bạn mà skillshare đã thay thế |
| `origin` | `origin` | File như khi một file dùng chung lần đầu được gắn vào; gỡ vị trí đó sẽ tự động restore nó. Nếu không có file nào, restore nó sẽ xóa file hiện tại |

Lý do cho biết skillshare sắp làm gì:

| Loại | Lý do | Được lưu trước khi |
|------|-------|-------------------|
| `history` | `convert` | Chuyển đổi file thành, hoặc đổi tên nó thành, `AGENTS.md` |
| `history` | `shim` | Thêm `@AGENTS.md` vào một file của dự án |
| `history` | `edit` | Một chỉnh sửa được lưu từ dashboard hoặc qua MCP |
| `history` | `collect` | Collect thay đổi của một target vào file dùng chung |
| `history` | `attach` | File dùng chung thay thế nó khi lần đầu được gắn vào |
| `history` | `delete` | Xóa một ghi chú hoặc bàn giao đã hoàn thành |
| `history` | `restore` | Restore một phiên bản cũ hơn |
| `history` | `pull` | `init` thay thế file bằng file từ repo mà nó kết nối tới |
| `history` | `migrate` | Một lần sync lưu cấu hình mà không có các cài đặt MCP mà 0.23.0 đã loại bỏ. Xem [Nâng cấp Pi từ 0.22](/docs/reference/commands/mcp#pi-migration) |
| `drift` | `overwrite` | Bạn chỉnh sửa file trực tiếp và chọn **Ghi đè** |
| `drift` | `mode` | Chuyển chế độ của vị trí |
| `drift` | `restore` | Restore vị trí |

Các phiên bản do bản phát hành cũ hơn lưu không có lý do. Theo mặc định, mỗi file giữ 10 phiên bản mới nhất của mỗi loại.

`restore` lưu nội dung hiện tại trước dưới dạng một phiên bản mới với lý do `restore`, rồi ghi phiên bản đã chọn. Nếu đường dẫn là một symlink, nó từ chối trừ khi bạn thêm `--unlink`, tùy chọn này thay thế liên kết và giữ nguyên file mà nó dẫn tới.

`backup files` tuân theo chế độ: bên trong một dự án (hoặc với `-p`) nó liệt kê các file của dự án, source skill, agent và memory đã cấu hình của nó cùng các backup bàn giao của chính nó, và `show` / `restore` từ chối các đường dẫn khác; `-g` bao quát mọi file. Vì `files` là một lệnh con, hãy backup một target có tên đúng là `files` bằng `skillshare backup -t files`.

Dùng `retention` để xem giới hạn trên máy này. Chỉ chế độ toàn cục `-g` mới được thay đổi. `--keep` là số bản của từng loại cho mỗi file, `--days` là số ngày và `--max-mb` là tổng dung lượng (MiB). Giá trị 0 bỏ giới hạn. Lưu cấu hình không xóa dữ liệu ngay. Lần backup tiếp theo sẽ dọn file đó hoặc toàn máy nếu có giới hạn dung lượng. Bản mới nhất của mỗi loại luôn được giữ dù vượt hạn mức.

```bash
skillshare backup files retention -g
skillshare backup files retention --keep 10 --days 30 --max-mb 500 -g
skillshare backup files cleanup -p
skillshare backup files cleanup --missing -p
skillshare backup files delete ./AGENTS.md 1769000000000000000.shim -p
skillshare backup files purge ./AGENTS.md -p
```

Dùng `cleanup` để xem trước trong phạm vi đã chọn. Thêm `--missing` để chọn mọi phiên bản của file đã mất nếu thư mục cha còn tồn tại, trừ bản bàn giao và liên kết. `delete` chọn một phiên bản, `purge` chọn mọi phiên bản của một file. Ba thao tác này có thể xóa cả bản cuối. Kiểm tra đường dẫn, ID và dung lượng rồi chạy lại với `--confirm <token>` từ bản xem trước. Nếu xung đột hoặc chỉ xóa được một phần, hãy xem trước lại. File gốc, `origin` và lịch sử Git được giữ nguyên.

## Dashboard {#dashboard}

**Cài đặt › Backup** trong [`skillshare ui`](/docs/reference/commands/ui) có ba tab:

- **Target folders** — các snapshot ở trên, nhóm theo ngày. Lọc theo target hoặc **Chỉ agent**. Mở một snapshot để xem số file và dung lượng của từng thư mục, **Restore** bất kỳ thư mục nào trong số đó (cả mục skill lẫn agent), **Sao chép đường dẫn**, hoặc **Xóa backup này**. **Backup ngay** và **Dọn dẹp backup cũ** tương ứng với `backup` và `--cleanup`. Phần tóm tắt lưu giữ bên cạnh chúng mở một panel để thay đổi giới hạn số lượng và dung lượng, và **Xóa tất cả** xóa mọi snapshot sau khi bạn xác nhận. Backup Files, MCP và Hooks không bị ảnh hưởng.
- **Files** — lịch sử file ở trên. Chọn một file để xem các phiên bản của nó kèm lý do, rồi **Xem trước và restore** hiển thị diff với file hiện tại hoặc toàn bộ phiên bản. Một liên kết chỉ bị thay thế sau khi bạn xác nhận **Restore và cắt liên kết**. Ở chế độ toàn cục, chọn phần tóm tắt phía trên danh sách để thay đổi giới hạn lưu giữ. Ở chế độ dự án, bạn chỉ có thể xem các giới hạn này. **Dọn backups cũ** liệt kê những bản vượt giới hạn. **Xóa backup còn sót** chỉ liệt kê backup của file đã mất khi vẫn truy cập được thư mục cha, bỏ qua các file bàn giao và liên kết. Nút thùng rác xóa một phiên bản, **Xóa tất cả** xóa mọi phiên bản của một file. Mỗi thao tác đều liệt kê trước những gì sẽ bị xóa. Mở một file để xem ID, thời gian và kích thước của từng phiên bản. Bản `origin` lúc kết nối vẫn được giữ lại.
- **MCP** — các backup được tạo trước mỗi lần ghi cấu hình MCP, nhóm theo cấu hình Agent, kèm các máy chủ mà mỗi bản đã thêm, thay đổi hoặc xóa. **Xem trước và restore** mở cùng hộp thoại restore như trang **MCP** (hoặc [`mcp restore`](/docs/reference/commands/mcp) trên dòng lệnh).

![Cài đặt › Backup › Files: xem trước một phiên bản CLAUDE.md cũ hơn trước khi restore](/img/backup-files-preview.png)

Ở chế độ dự án, trang chỉ bao quát dự án: các snapshot agent của nó trong `.skillshare/backups/`, các file bên trong dự án, các bàn giao của nó, và backup cấu hình MCP của nó. Skill và agent đã xóa không ở đây; chúng đi vào tab **Trash** của **Skills** và **Agents**.

## Tùy chọn

| Flag | Mô tả |
|------|-------|
| `--all` | Backup cả skill lẫn agent |
| `--project, -p` | Dùng chế độ dự án (`.skillshare/backups/`); **chỉ agent** |
| `--global, -g` | Dùng chế độ toàn cục (mặc định cho skill) |
| `--list, -l` | Liệt kê mọi backup; với `-p`, của dự án |
| `--cleanup, -c` | Xóa snapshot cũ và thư mục chưa hoàn tất bị bỏ lại; với `-p`, của dự án |
| `--delete <timestamp>` | Xóa một backup; với `-p`, hoặc `backup agents` bên trong một dự án, từ `.skillshare/backups/` |
| `--target, -t <name>` | Backup một target cụ thể (thay thế cho đối số vị trí) |
| `--dry-run, -n` | Xem trước mà không thực hiện thay đổi |

[Lịch sử file](#file-history)

```text
backup files [-p | -g]
backup files restore <path> <id> [--unlink] [--dry-run | -n]
backup files retention [--keep N] [--days N] [--max-mb N]
backup files cleanup [--missing] [--dry-run | -n | --confirm <token>]
backup files delete <path> <id> [--dry-run | -n | --confirm <token>]
backup files purge <path> [--dry-run | -n | --confirm <token>]
```

`backup` cũng chấp nhận một đối số loại ở vị trí: `skillshare backup agents` giới hạn backup chỉ ở các target agent.

## Cấu trúc backup

```
~/.local/share/skillshare/backups/
├── 2026-01-20_15-30-00/
│   ├── claude/
│   │   ├── skill-a/
│   │   └── skill-b/
│   └── cursor/
│       ├── skill-a/
│       └── skill-b/
└── 2026-01-19_10-00-00/
    └── claude/
        └── ...
```

Các thư mục skill hiện diện phụ thuộc vào chế độ của target — xem [Nội dung được backup](#what-gets-backed-up).

## Nội dung được backup {#what-gets-backed-up}

Một backup chỉ bảo vệ những gì `sync` có thể phá hủy: **nội dung cục bộ tồn tại trong target nhưng không có trong source của bạn.**

- File và thư mục thông thường trong target được backup
- Symlink theo từng skill trong target ở chế độ merge bị **bỏ qua** — chúng trỏ vào source của bạn, nguồn sự thật duy nhất và vốn đã an toàn. `skillshare sync` tạo lại chúng
- Các liên kết khác, như liên kết bạn tạo tới một skill trong thư mục công việc của mình hoặc một liên kết bên trong một skill cục bộ, được giữ **dưới dạng liên kết**. Các file mà chúng dẫn tới không bị sao chép, và `restore` tạo lại các liên kết

Điều này nghĩa là:
- Ở chế độ merge: Chỉ các skill cục bộ (không phải symlink) được backup. Skill đã sync nằm trong source
- Ở copy mode: Mọi thư mục skill được quản lý đều được backup (chúng là file thật)
- Ở symlink mode: Không có gì được backup (toàn bộ thư mục là một symlink duy nhất)
- Một thư mục target là liên kết của công cụ khác (trình quản lý dotfiles) được backup từ thư mục mà nó dẫn tới; `restore` thay thế nội dung của thư mục đó và giữ liên kết

Nếu một target không chứa gì ngoài symlink, `.skillshare-manifest.json` của chính skillshare, và các file hệ điều hành như `.DS_Store`, sẽ không có backup nào được tạo và `backup` báo không có gì để làm — một điểm restore trống không hữu ích.

## Backup & dung lượng đĩa {#backups--disk-space}

Snapshot không bao giờ sao chép source của bạn, nên chúng vẫn nhỏ; [lịch sử file](#file-history) chỉ giữ các file source đơn lẻ mà chính skillshare đã viết lại. Ba cơ chế riêng biệt rất dễ nhầm lẫn:

| Cơ chế | Phạm vi | Nó kiểm soát điều gì |
|--------|---------|----------------------|
| `.gitignore` trong source của bạn | Chỉ Git | Những gì Git theo dõi. File bị bỏ qua vẫn tồn tại trên đĩa |
| `ignore:` trong `config.yaml` | `sync` | Những file nào `sync` sao chép vào target (chủ yếu ở copy mode). Xem [sync](/docs/reference/commands/sync) |
| Backup | Snapshot | Chỉ nội dung target cục bộ — symlink không được đi theo, nên artifact của source bị loại trừ |

Vì skill dạng symlink không được đi theo, các artifact nặng nằm bên trong một skill source (trọng số mô hình, `.venv`, hồ sơ trình duyệt, phương tiện) **không bao giờ** bị sao chép vào snapshot, bất kể `.gitignore` hay `ignore:` có nhắc tới chúng hay không.

Việc lưu giữ chạy tự động sau mỗi lần `sync`, dùng chính sách mặc định bên dưới. Để kiểm tra dung lượng sử dụng thủ công:

```bash
du -sh ~/.local/share/skillshare/backups   # Tổng dung lượng trên đĩa
skillshare backup --list                   # Dung lượng theo từng snapshot
skillshare backup --cleanup --dry-run      # Xem trước việc dọn dẹp, bao gồm thư mục chưa hoàn tất bị bỏ lại
```

Target ở copy mode là trường hợp duy nhất snapshot vẫn có thể phình to: đó là file thật, nên bất cứ thứ gì dưới một thư mục skill đều bị sao chép. Hãy giữ bộ nhớ đệm lúc chạy và artifact lớn ngoài cây skill, hoặc loại trừ chúng bằng `ignore:` để chúng không bao giờ tới target ngay từ đầu.

## Backup agent {#agent-backup}

Agent có luồng backup riêng chạy song song với backup skill, với hai điểm khác biệt đáng biết:

**Đặt tên mục.** Backup agent được lưu dưới `<target>-agents/` bên trong mỗi thư mục dấu thời gian, song song với backup skill. Ví dụ, sau `skillshare backup --all`, bố cục trông như sau:

```
~/.local/share/skillshare/backups/2026-01-20_15-30-00/
├── claude/          # Backup skill cho claude
├── claude-agents/   # Backup agent cho claude
└── cursor/
```

Một file ẩn nhỏ bên cạnh mỗi thư mục, ví dụ `.claude-agents.origin.json`, ghi lại nó chứa skill hay agent và nó được tạo từ thư mục nào. `restore` dùng nó để [hỏi trước khi restore vào thư mục khác](/docs/reference/commands/restore#other-folder).

**Chế độ dự án ngược với skill.** Ở chế độ dự án (`-p`), `backup` từ chối backup target skill nhưng **có** backup target agent. Lỗi bạn sẽ thấy nếu quên bộ lọc `agents`:

```
backup is not supported in project mode (except for agents)
```

Vì vậy ở chế độ dự án, bạn phải nói `skillshare backup -p agents` hoặc `skillshare backup -p --all`. `--list -p` và `--cleanup -p` không cần bộ lọc; chúng hoạt động trên `.skillshare/backups/`.

```bash
skillshare backup agents                  # Mọi target agent (toàn cục)
skillshare backup agents claude           # Chỉ agent của claude
skillshare backup agents -p               # Target agent của dự án
skillshare backup --all                   # Skill + agent trong một lần
```

Xem [Agents](/docs/understand/agents) để biết mô hình tài nguyên agent và [restore](/docs/reference/commands/restore) để khôi phục.

## Xem thêm

- [restore](/docs/reference/commands/restore) — Restore từ backup
- [sync](/docs/reference/commands/sync) — Tự động tạo backup
- [target remove](/docs/reference/commands/target) — Tự động tạo backup
