---
sidebar_position: 2
description: Chu trình hằng ngày chỉnh sửa, sync, commit, push và pull cho skill toàn cục, gồm điểm kiểm tra Git và giữ skill sync giữa các máy.
---

# Quy trình hằng ngày

Chu trình chỉnh sửa → sync → commit/push/pull cho quản lý skill hằng ngày.

## Tổng quan

```mermaid
flowchart LR
    EDIT["CHỈNH SỬA"] --> SYNC["SYNC"] --> COMMIT["COMMIT"] --> PUSH["PUSH"] --> REMOTE["Remote"]
    EDIT --- SRC["Source"]
    SYNC --- TGT["Targets"]
    REMOTE --> PULL["Pull"]
    PULL -.-> EDIT
```

---

## Chỉnh sửa skill

### Lựa chọn 1: Chỉnh sửa ở source (khuyến nghị)

```bash
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md
```

Thay đổi hiện ngay ở mọi target (qua symlinks).

### Lựa chọn 2: Chỉnh sửa ở target

```bash
$EDITOR ~/.claude/skills/my-skill/SKILL.md
```

Vì targets được symlink, việc này chỉnh sửa trực tiếp file source.

---

## Sync

Sau khi chỉnh sửa, sync **thường không cần thiết** vì symlink. Tuy nhiên, hãy chạy sync khi:

- Bạn đã cài đặt hoặc xóa skill
- Bạn đã đổi chế độ sync
- Bạn đã thêm hoặc xóa targets
- Bạn thấy "out of sync" trong trạng thái

```bash
skillshare sync
```

:::tip Vì sao sync là bước riêng?
Sync cố ý tách khỏi install/update/uninstall. Điều này cho phép bạn gộp nhiều thay đổi (ví dụ: cài 3 skill → sync một lần), xem trước bằng `--dry-run` trước khi lan truyền, và rà soát thay đổi liên kết và sao chép ở target. Symlinks hiện có vẫn phơi bày thay đổi nội dung source ngay lập tức. Xem [Source & Targets: Vì sao sync là bước riêng](/docs/understand/source-and-targets#why-sync-is-a-separate-step) để biết chi tiết.
:::

### Xem trước trước

```bash
skillshare sync --dry-run
```

Trang **Sync** của dashboard hiển thị cùng bản xem trước cho từng target trước khi bất cứ thứ gì được ghi:

![Trang Sync xem trước thay đổi theo từng target trước khi ghi](/img/web-sync-demo.png)

### Chỉ sync agent

Nếu bạn chỉ thay đổi agent (hoặc chỉ muốn đẩy agent tới các target hỗ trợ agent), hãy giới hạn phạm vi sync:

```bash
skillshare sync agents
```

Lệnh `skillshare sync` thông thường chỉ sync skill; dùng `skillshare sync --all` để sync đồng thời skill, agent, extras, MCP và hooks (thêm `--plugins` để bao gồm plugin). Xem [Agent](/docs/understand/agents) để biết định dạng file agent và targets được hỗ trợ.

---

## Điểm kiểm tra Git và sync giữa các máy

### Commit cục bộ

Dùng `commit` khi bạn muốn một điểm restore cục bộ mà không push tới remote:

```bash
skillshare commit -m "Update draft skill"
```

Lệnh này chạy:
1. `git add .`
2. `git commit -m "Update draft skill"`

`commit` hoạt động ngay cả khi source repo không có remote được cấu hình.

### Push thay đổi (từ máy này)

Nếu bạn dùng remote git, `push` commit và chia sẻ thay đổi trong một lệnh:

```bash
skillshare push -m "Add new skill"
```

Lệnh này chạy:
1. `git add .`
2. `git commit -m "Add new skill"`
3. `git push`

Nếu các máy khác cũng push, hãy dùng `skillshare push --pull -m "Add new skill"` thay vào đó: nó gộp thay đổi của chúng trước khi push và sync targets sau đó. Xem [Push và Pull cùng nhau](/docs/reference/commands/push#push-and-pull-together).

### Pull thay đổi (về máy này)

```bash
skillshare pull
```

Lệnh này chạy:
1. `git pull`
2. `skillshare sync`

---

## Công việc hằng ngày phổ biến

### Tạo skill mới

```bash
skillshare new code-review
$EDITOR ~/.config/skillshare/skills/code-review/SKILL.md
skillshare sync
```

### Chỉnh sửa hoặc thêm agent

Agent là các file `.md` đơn lẻ trong `~/.config/skillshare/agents/`. Hãy tạo hoặc chỉnh sửa chúng trực tiếp bằng trình chỉnh sửa của bạn:

```bash
mkdir -p ~/.config/skillshare/agents   # chỉ agent đầu tiên
$EDITOR ~/.config/skillshare/agents/reviewer.md
skillshare sync agents
```

`disable` / `enable` bật tắt từng agent qua `.agentignore` mà không xóa chúng:

```bash
skillshare disable reviewer --kind agent     # Loại khỏi sync
skillshare enable reviewer --kind agent      # Bật lại
```

### Cập nhật tracked repos

```bash
skillshare update _team-skills
skillshare sync
```

### Cập nhật mọi tracked repo

```bash
skillshare update --all
skillshare sync
```

### Kiểm tra trạng thái

```bash
skillshare status
```

Hiển thị:
- Trạng thái thư mục source
- Trạng thái Git (commit ahead/behind)
- Trạng thái sync của target

---

## Mẹo

### Làm cho tự động

Thêm vào khởi động shell của bạn:
```bash
# ~/.bashrc hoặc ~/.zshrc
alias ss="skillshare"
alias sss="skillshare sync"
alias ssc="skillshare commit"
alias ssp="skillshare push"
alias ssl="skillshare pull"
```

### Kiểm tra trước công việc quan trọng

```bash
# Đầu ngày
skillshare pull
skillshare status

# Trước khi commit
skillshare diff
```

### Giữ mọi thứ sạch sẽ

```bash
# Bảo trì hằng tuần
skillshare audit             # Quét mối đe dọa bảo mật
skillshare backup --cleanup  # Xóa ảnh chụp cũ và thư mục chưa hoàn thành bị bỏ dở
skillshare doctor            # Kiểm tra vấn đề
```

---

## Xem thêm

- [sync](/docs/reference/commands/sync) — Lệnh sync cốt lõi
- [status](/docs/reference/commands/status) — Kiểm tra trạng thái sync
- [commit](/docs/reference/commands/commit) — Điểm kiểm tra git cục bộ mà không push
- [push](/docs/reference/commands/push) / [pull](/docs/reference/commands/pull) — Sync giữa các máy
- [Khám phá skill](/docs/how-to/daily-tasks/skill-discovery) — Tìm skill mới
