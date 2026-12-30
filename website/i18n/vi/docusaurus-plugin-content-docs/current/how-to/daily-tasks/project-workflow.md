---
sidebar_position: 6
description: Chu trình chỉnh sửa, sync và commit cho skill cấp dự án trong .skillshare/skills/, gồm cộng tác đội nhóm, quản lý các target dự án, kiểm tra trạng thái và dashboard web.
---

# Quy trình dự án

Chu trình chỉnh sửa → sync → commit cho quản lý skill cấp dự án.

## Tổng quan

```mermaid
flowchart LR
    EDIT["CHỈNH SỬA"] --> SYNC["SYNC"] --> COMMIT["COMMIT"] --> PUSH["PUSH"]
    EDIT --- SRC[".skillshare/skills/"]
    SYNC --- TGT[".claude/ .cursor/ etc."]
    PUSH --> REMOTE["Remote"]
    REMOTE --> TEAM["Đội nhóm"]
    TEAM -.-> EDIT
```

---

## Kịch bản cộng tác đội nhóm

Một quy trình đội nhóm điển hình cho thấy skill dự án giữ sync ra sao:

```
Alice (adds a skill)                    Bob (gets the update)
──────────────────────                  ──────────────────────
skillshare new api-guide -p
$EDITOR .skillshare/skills/api-guide/
skillshare sync
git add . && git commit && git push
                                        git pull
                                        skillshare install -p
                                        skillshare sync
                                        → api-guide now in .claude/skills/
```

Bob không cần biết skill nào đã được thêm — `skillshare install -p` đọc cấu hình và cài đặt mọi thứ đã liệt kê.

---

## Thao tác phổ biến

### Thêm skill mới

```bash
# Tạo skill
skillshare new my-skill -p
$EDITOR .skillshare/skills/my-skill/SKILL.md

# Sync tới targets
skillshare sync

# Commit
git add .skillshare/
git commit -m "Add my-skill"
```

### Thêm agent mới

Agent là các file `.md` đơn lẻ; hãy tạo chúng trực tiếp dưới `.skillshare/agents/`:

```bash
# Tạo file agent
mkdir -p .skillshare/agents   # chỉ agent đầu tiên
$EDITOR .skillshare/agents/my-agent.md

# Sync tới các target nhận agent
skillshare sync agents

# Commit
git add .skillshare/agents/
git commit -m "Add my-agent"
```

Lệnh `skillshare sync` thông thường chỉ sync skill; dùng `skillshare sync --all` để sync đồng thời skill, agent, extras, MCP và hooks (thêm `--plugins` để bao gồm plugin). Dùng `skillshare disable my-agent --kind agent -p` để thêm một mục vào `.skillshare/agents/.agentignore` mà không xóa file.

### Cài đặt skill từ xa

```bash
# Cài đặt từ GitHub
skillshare install anthropics/skills/skills/pdf -p

# Sync tới targets
skillshare sync

# Commit thay đổi cấu hình
git add .skillshare/
git commit -m "Add pdf skill from anthropic"
```

### Cập nhật skill từ xa

```bash
# Cập nhật một skill cụ thể
skillshare update pdf -p

# Hoặc cập nhật mọi skill từ xa
skillshare update --all -p

# Sync skill đã cập nhật
skillshare sync

# Commit nếu cấu hình đã thay đổi
git add .skillshare/
git commit -m "Update remote skills"
```

### Xóa một skill

```bash
# Gỡ cài đặt
skillshare uninstall my-skill -p

# Sync để dọn symlinks
skillshare sync

# Commit
git add .skillshare/
git commit -m "Remove my-skill"
```

### Bất kỳ ai tham gia dự án

Dù là thành viên đội nhóm mới, người đóng góp mã nguồn mở, hay ai đó thử một mẫu cộng đồng — thiết lập đều như nhau:

```bash
# Clone dự án
git clone github.com/team/project
cd project

# Cài đặt skill từ xa đã liệt kê trong cấu hình
skillshare install -p

# Sync tới targets
skillshare sync
```

`config.yaml` đóng vai trò bản kê khai skill di động — không cần săn skill thủ công.

---

## Quản lý Targets

### Thêm một target

```bash
# Thêm target đã biết
skillshare target add windsurf -p

# Thêm target tùy chỉnh với đường dẫn
skillshare target add custom-tool ./tools/ai/skills -p

# Sync tới target mới
skillshare sync
```

### Xóa một target

```bash
skillshare target remove windsurf -p
```

### Liệt kê targets

```bash
skillshare target list -p
```

```
claude
  Skills    .claude/skills  merge · flat · merged · 3 shared

cursor
  Skills    .cursor/skills  merge · flat · merged · 3 shared

2 targets
```

---

## Kiểm tra trạng thái

```bash
skillshare status
```

```
Source
  skills    .skillshare/skills  3 skills
  agents    .skillshare/agents  4 agents
  .skillignore: 3 patterns, 0 skills ignored

Targets                   skills      agents
  claude  .claude/skills  ✓ 3 linked  ✓ 4
  cursor  .cursor/skills  ✓ 3 linked  ✓ 4
  all use merge
```

---

## Liệt kê skill

```bash
skillshare list
```

```
Skills · project
  my-skill  local
  pdf       anthropic/skills/pdf
  review    github.com/team/tools

3 skills · 2 remote, 1 local
  Add -v for sources and install dates
```

---

## Dashboard web

Dùng giao diện web để quản lý skill dự án trực quan:

```bash
skillshare ui -p
```

Hoặc chỉ `skillshare ui` nếu `.skillshare/config.yaml` tồn tại (tự động phát hiện). Dashboard ẩn Git Sync (dùng git của chính dự án bạn) và chỉnh sửa `.skillshare/config.yaml` trực tiếp.

---

## Mẹo

### Tự động phát hiện

Khi `.skillshare/config.yaml` tồn tại, hầu hết lệnh tự động phát hiện chế độ dự án:

```bash
cd my-project/
skillshare sync          # Chế độ dự án tự động
skillshare status        # Chế độ dự án tự động
skillshare list          # Chế độ dự án tự động
```

:::tip Không cấu hình
Chỉ cần `cd` vào một thư mục dự án — skillshare phát hiện `.skillshare/config.yaml` và tự động chuyển sang chế độ dự án. Không cần cờ.
:::

### Chỉnh sửa và thấy thay đổi ngay lập tức

Skills được symlink — chỉnh sửa trong `.skillshare/skills/` hiện ngay ở targets:

```bash
$EDITOR .skillshare/skills/my-skill/SKILL.md
# Thay đổi đã ở trong .claude/skills/my-skill/ (symlink)
```

Chỉ chạy `sync` khi thêm/xóa skill hoặc targets.

### Xem trước trước khi sync

```bash
skillshare sync --dry-run
```

---

## Xem thêm

- [Skill dự án](/docs/understand/project-skills) — Giải thích khái niệm
- [Thiết lập dự án](/docs/how-to/sharing/project-setup) — Hướng dẫn thiết lập ban đầu
- [Quy trình hằng ngày](./daily-workflow.md) — Sử dụng hằng ngày ở chế độ toàn cục
