---
sidebar_position: 2
description: Tài liệu tham chiếu cho skillshare diff, lệnh hiển thị khác biệt giữa source và các target skill hoặc agent trong một TUI, với chế độ xem stat và patch ở cấp file cùng đầu ra JSON.
---

# diff

Hiển thị khác biệt giữa source và các target.

```bash
skillshare diff              # Mọi target (TUI tương tác)
skillshare diff claude       # Một target cụ thể
skillshare diff agents       # Chỉ target agent
skillshare diff --stat       # Thay đổi ở cấp file
skillshare diff --patch      # Diff hợp nhất đầy đủ
```

```text
skillshare diff --no-tui

claude, claude-work, gemini, opencode, universal
  New       remotion-captions

cursor
  Local only  cursor-shortcuts
  New         remotion-captions

Extras
✓ commands  ~/.claude/commands · in sync
✓ rules     ~/.claude/rules · in sync
✓ rules     ~/shared/rules · in sync
✓ team      ~/.codex · in sync
✓ team      ~/.claude · in sync
✓ team      ~/.gemini · in sync
✓ team      ~/notes · in sync

! 6 targets: 6 to sync

Next
  skillshare sync     apply the changes
  skillshare collect  copy local-only skills into source
```

Các biến thể agent mơ hồ xuất hiện dưới dạng hàng bỏ qua `(skill selection)` kèm một chẩn đoán. Dùng `include`/`exclude` hoặc ghi đè target cục bộ trong source để chọn biến thể mong muốn. Các hàng này giải thích việc lựa chọn bị bỏ qua; chúng không phải thay đổi mà sync có thể áp dụng.

Một hàng bỏ qua `(empty source folder)` nêu tên một thư mục source không có gì trong đó và số skill, agent hoặc file extras của nó mà `sync` giữ lại trong target, ví dụ vì ổ đĩa của thư mục không được kết nối. Xem [Thư mục source trống](../targets/configuration.md#empty-source-folders). Hàng `(unreadable source folder)` cho biết điều tương tự với một thư mục không đọc được, chẳng hạn do quyền truy cập. Hàng `(missing source folder)` nêu tên thư mục mà các bản sao extras đến từ đó khi nó không còn tồn tại, ví dụ sau khi project được di chuyển: `sync extras --force` sẽ xóa chúng.

Hàng bỏ qua `(agent extension)` nghĩa là không tải được [extension](./extras.md#extension-transforms) cho agent của target, ví dụ vì thư mục của nó đã bị xóa. `sync` sẽ thất bại với các agent này cho đến khi tải được, nên không có thay đổi nào được liệt kê cho chúng. Agent được extension chuyển đổi được liệt kê theo tên file đã chuyển đổi. Với `--json`, `source` chứa tên file gốc đối với agent được chuyển đổi, hoặc đường dẫn tương đối trong source đối với các skill lồng nhau khi đường dẫn đó khác với tên target.

## TUI tương tác {#interactive-tui}

Trên một TTY, `diff` mở một chế độ xem tương tác: các target ở bên trái, và những gì khác biệt đối với target đã chọn ở bên phải, xuống tới diff ở cấp file. Các phím được liệt kê ở cuối màn hình. Dùng `--no-tui`, hoặc chuyển đầu ra qua pipe, để có văn bản thuần.

## Khi nào nên dùng {#when-to-use}

- Xem chính xác những gì khác biệt giữa source và một target trước khi sync
- Tìm skill chỉ tồn tại trong một target (chỉ cục bộ, chưa được collect)
- Xác định các bản sao cục bộ có thể được thay thế bằng symlink
- Kiểm tra thay đổi ở cấp file bằng `--stat` hoặc diff văn bản đầy đủ bằng `--patch`

## Đầu ra mẫu {#example-output}

```
claude
  Local override  local-copy
  Local only      my-local-skill
  New             another-skill, missing-skill

✓ cursor    in sync

! 2 targets: 1 to sync, 1 in sync

Next
  skillshare sync          apply the changes
  skillshare sync --force  also replace local copies
  skillshare collect       copy local-only skills into source
```

Các lệnh được gợi ý giữ `-g` hoặc `-p` tường minh. Ví dụ, bên trong một dự án, chỉ chạy `skillshare sync --force -g` sau `skillshare diff -g` nếu bạn định thay thế các bản sao cục bộ trong target toàn cục. Bỏ qua `-g` sẽ sync dự án thay vào đó.

### Đầu ra nhiều target được nhóm {#grouped-multi-target-output}

Khi nhiều target có kết quả diff giống hệt nhau, chúng được nhóm thành một khối duy nhất để giảm nhiễu:

```
agents, claude
  New       skill-1, skill-2

cursor
  New       skill-1

✓ codex, copilot  in sync
```

Các target có kết quả khác nhau (ví dụ do bộ lọc `include`/`exclude`) vẫn được hiển thị riêng.

## Nhãn {#labels}

| Nhãn | Ý nghĩa | Hành động |
|-------|---------|--------|
| New | Trong source, thiếu trong target | `sync` sẽ thêm nó |
| Restore | Đã có trong target, bị xóa | `sync` sẽ restore nó |
| Modified | Nội dung hoặc đặt tên target đã thay đổi (copy mode), hoặc một bản sao ở copy mode chưa sửa mà merge sync thay thế bằng một liên kết | `sync` sẽ cập nhật nó |
| Executable bit changed | Cùng nội dung, nhưng một tệp trong source được thêm hoặc bị bỏ quyền thực thi (copy mode). Không được liệt kê với skill có chứa symlink hoặc target có manifest được Git theo dõi | `sync` sẽ cập nhật nó |
| Renamed | Mục được quản lý vẫn dưới tên mà một `target_naming` trước đó đã đặt cho nó | `sync` sẽ đổi tên nó |
| Local only, skill kept under old name | Một thư mục cục bộ giữ tên mà `target_naming` hiện tại đặt cho một skill, nên skill vẫn ở dưới mục được quản lý cũ của nó, hiển thị dưới dạng `name (stays at old-name)` | Đổi tên hoặc loại bỏ thư mục, sau đó `sync` |
| Local override | Bản sao cục bộ thay vì symlink (bao gồm bản sao ở copy mode bạn đã sửa) | `sync --force` để thay thế |
| Orphan | Trong manifest nhưng không trong source. Một liên kết của riêng bạn đã thay thế mục đó thì không phải. Không được liệt kê trong khi một followed source link không khả dụng, vì khi đó sync không dọn dẹp gì | `sync` sẽ dọn dẹp nó. Ở copy mode, sync chờ đến khi mọi skill bị bỏ qua vì một liên kết không thể đi theo được sửa xong |
| Local only | Một thư mục skill (có `SKILL.md`) chỉ trong target, không trong source | `collect` để nhập |
| From another tool | Một liên kết tới một skill bên ngoài source mà skillshare không tạo, chẳng hạn liên kết do một công cụ khác cài đặt | Không có: sync và `collect` để yên nó |

Ở chế độ copy, nếu bạn đã bỏ quyền thực thi của tập lệnh ở đích, việc đổi dấu thời gian hoặc nâng cấp sẽ không tự cấp lại quyền đó. Hãy giải quyết xung đột về quyền trước khi sync. Khi liên kết ở nguồn bị hỏng, bản xem trước đánh dấu kỹ năng bị ảnh hưởng và các bản sao tạm giữ lại là đã bỏ qua.

## Chi tiết ở cấp file {#file-level-details}

### `--stat`

Hiển thị file nào khác biệt trong mỗi skill:

```bash
skillshare diff --stat
```

```
claude
  Modified  my-skill
            + new-file.md (120 bytes)
            ~ SKILL.md (840 → 912 bytes)
            - old-file.md (64 bytes)
```

### `--patch`

Hiển thị diff văn bản hợp nhất đầy đủ cho các file đã sửa:

```bash
skillshare diff --patch
```

```
claude
  Modified  my-skill
            ~ SKILL.md (840 → 912 bytes)
            --- SKILL.md
            - old line
            + new line
```

Cả `--stat` và `--patch` đều ngụ ý `--no-tui` (đầu ra văn bản thuần).

Đối với một target ở copy mode, chi tiết ở cấp file bỏ qua các file mà sync không sao chép: những file khớp với [`ignore`](/docs/reference/targets/configuration#ignore) hoặc các mẫu mặc định của nó.

## Diff hiển thị gì {#what-diff-shows}

### Target ở merge mode {#merge-mode-targets}

Đối với các target dùng merge mode (mặc định):
- Liệt kê skill trong source chưa được symlink tới target
- Hiển thị skill tồn tại dưới dạng bản sao cục bộ thay vì symlink
- Xác định skill chỉ cục bộ trong target (không trong source — được sync giữ lại)
- Liệt kê liên kết tới skill của công cụ khác, mà sync và `collect` để yên
- Hiển thị liên kết tới skill không còn trong source (sẽ bị dọn dẹp khi sync)

### Target ở copy mode {#copy-mode-targets}

Đối với các target dùng copy mode:
- Liệt kê skill trong source chưa được quản lý (thiếu khỏi manifest)
- Hiển thị thay đổi nội dung qua so sánh checksum
- Hiển thị bản sao được quản lý mồ côi không còn trong source (sẽ bị dọn dẹp khi sync)
- Xác định skill chỉ cục bộ (không trong source và không được quản lý)
- Liệt kê liên kết tới skill của công cụ khác, mà sync và `collect` để yên

### Target ở symlink mode {#symlink-mode-targets}

Đối với các target dùng symlink mode:
- Chỉ đơn giản kiểm tra symlink có trỏ tới source đúng hay không
- Hiển thị "in sync" hoặc cảnh báo về symlink sai
- Báo cáo một thay đổi đang chờ trong khi target vẫn là một thư mục thật. Lần sync tiếp theo di chuyển các file của riêng bạn trong đó vào source, sau đó thay thế thư mục bằng liên kết. Nếu một file sẽ bị mất, sync dừng lại, và `diff` cho biết điều đó

Một target merge hoặc copy mà thư mục của nó vẫn là một liên kết tới source sẽ liệt kê mọi skill đã chọn là mới, vì lần sync tiếp theo thay thế liên kết bằng một thư mục thật và lấp đầy nó. Một thư mục là liên kết của một công cụ khác (trình quản lý dotfiles) được so sánh như thư mục mà nó dẫn tới; nếu liên kết đó dẫn tới hư không, `diff` báo cáo nó thay vì liệt kê mọi skill.

## Trường hợp sử dụng {#use-cases}

### Trước khi sync {#before-sync}

Kiểm tra những gì sẽ thay đổi:

```bash
skillshare diff
# Xem sync sẽ làm gì, sau đó:
skillshare sync
```

### Tìm skill cục bộ {#finding-local-skills}

Khám phá skill bạn đã tạo trực tiếp trong một target:

```bash
skillshare diff claude
# Hiển thị: Local only  my-local-skill

skillshare collect claude  # Nhập vào source
```

### Kiểm tra thay đổi {#inspecting-changes}

Xem chính xác những gì đã thay đổi trong một skill trước khi sync:

```bash
skillshare diff --patch claude   # Diff văn bản đầy đủ
skillshare diff --stat claude    # Tóm tắt ở cấp file
```

### Khắc phục sự cố {#troubleshooting}

Khi trạng thái sync cho thấy sự cố:

```bash
skillshare status          # Hiển thị "needs sync"
skillshare diff claude     # Xem chính xác những gì khác biệt
skillshare sync            # Khắc phục nó
```

## Diff agent {#agent-diff}

Dùng từ khóa `agents` để chỉ diff các target agent:

```bash
skillshare diff agents             # Mọi target có khả năng agent
skillshare diff agents claude      # Một target cụ thể
skillshare diff agents --json      # Đầu ra JSON
```

Diff agent hiển thị agent bị thiếu (cần sync), liên kết mồ côi và bản sao agent mà sync sẽ dọn dẹp, cùng các file agent chỉ cục bộ. Chỉ các target có cấu hình đường dẫn `agents` được bao gồm. Xem [Agent — Target được hỗ trợ](/docs/understand/agents#supported-targets) để biết danh sách đầy đủ.

---

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--project, -p` | Dùng chế độ dự án |
| `--global, -g` | Dùng chế độ toàn cục |
| `--stat` | Hiển thị thay đổi ở cấp file (ngụ ý `--no-tui`) |
| `--patch` | Hiển thị diff hợp nhất đầy đủ (ngụ ý `--no-tui`) |
| `--no-tui` | Đầu ra văn bản thuần (bỏ qua TUI tương tác) |
| `--json` | Đầu ra dạng JSON (ngụ ý `--no-tui`) |

## Đầu ra JSON {#json-output}

```bash
skillshare diff --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "mode": "merge",
      "synced": false,
      "items": [
        {"action": "add", "name": "missing-skill", "kind": "skill", "reason": "source only", "is_sync": true},
        {"action": "modify", "name": "local-copy", "kind": "skill", "reason": "local copy (sync --force to replace)", "is_sync": true},
        {"action": "remove", "name": "my-own-skill", "kind": "skill", "reason": "local only", "is_sync": false},
        {"action": "kept", "name": "prototype", "kind": "skill", "reason": "local folder; the skill stays at _emil-design__skills__prototype", "is_sync": false}
      ],
      "include": [],
      "exclude": []
    }
  ],
  "duration": "0.045s"
}
```

`synced` là `true` khi `sync` không có gì để làm cho target. Các mục có `"is_sync": false`, chẳng hạn thư mục chỉ tồn tại trong target, vẫn được liệt kê nhưng không khiến nó thành `false`. Đầu ra văn bản cũng vậy, tính một target chỉ có thư mục chỉ cục bộ là đã sync.

`action` là `add`, `modify`, `remove`, hoặc `kept`. `kept` có nghĩa là một thư mục cục bộ giữ tên mà `target_naming` hiện tại đặt cho skill, nên skill vẫn ở dưới tên cũ của nó và sync để yên thư mục đó.

## Xem thêm {#see-also}

- [sync](/docs/reference/commands/sync) — Sync tới các target
- [collect](/docs/reference/commands/collect) — Nhập skill cục bộ
- [status](/docs/reference/commands/status) — Tổng quan nhanh
