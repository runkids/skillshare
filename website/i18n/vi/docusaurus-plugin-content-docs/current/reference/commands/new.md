---
sidebar_position: 4
description: Tài liệu tham chiếu cho skillshare new, lệnh tạo một thư mục skill với mẫu SKILL.md, tùy chọn từ một mẫu thiết kế (design pattern) hoặc ở chế độ dự án.
---

# new

Tạo một skill mới với mẫu SKILL.md.

```bash
skillshare new <name>            # Tạo một skill mới
skillshare new <name> -p         # Tạo trong dự án (.skillshare/skills/)
skillshare new <name> --dry-run  # Xem trước mà không tạo
```

## Khi nào nên dùng

- Tạo một skill mới từ đầu với cấu trúc mẫu được khuyến nghị
- Bắt đầu với định dạng SKILL.md đúng (name, description, frontmatter)

**Điều gì xảy ra:**
```mermaid
flowchart TD
    CMD["skillshare new my-skill"]
    VALIDATE["1. Xác thực tên skill"]
    CREATE["2. Tạo thư mục skill"]
    GENERATE["3. Tạo mẫu SKILL.md"]
    CMD --> VALIDATE --> CREATE --> GENERATE
```

---

## Tùy chọn

| Cờ | Mô tả |
|----|-------|
| `--project`, `-p` | Tạo trong dự án (`.skillshare/skills/`) |
| `--global`, `-g` | Tạo ở phạm vi toàn cục (`~/.config/skillshare/skills/`) |
| `--pattern`, `-P` | Dùng một mẫu thiết kế (`tool-wrapper`, `generator`, `reviewer`, `inversion`, `pipeline`, `none`) |
| `--dry-run`, `-n` | Xem trước mà không tạo file |
| `--help`, `-h` | Hiển thị trợ giúp |

Tự động phát hiện: nếu `.skillshare/config.yaml` tồn tại trong thư mục hiện tại, mặc định là chế độ dự án.

---

## Rules tên skill

- Chữ cái thường, số, dấu gạch ngang, dấu gạch dưới
- Phải bắt đầu bằng một chữ cái hoặc dấu gạch dưới
- Ví dụ: `my-skill`, `code_review`, `pdf-tools`

---

## Cấu trúc mẫu

SKILL.md được tạo tuân theo [các thực hành tốt nhất về xây dựng skill của Anthropic](https://www.anthropic.com/engineering/building-skills-for-claude):

```markdown
---
name: my-skill
description: >-
  Describe what this skill does. Use when user asks to
  "trigger phrase 1", "trigger phrase 2", or needs help
  with a specific task.
# ── Các trường tùy chọn ─────────────────────────────
# license: MIT
# allowed-tools: "Bash(python:*) WebFetch"
# metadata:
#   author: Your Name
#   version: 1.0.0
---

# My Skill

Brief overview of what this skill does and its value.

## When to Use

Use this skill when the user:
- Asks to "specific trigger phrase"
- Mentions specific keywords or file types
- Needs help with a particular task

Do NOT use this skill for:
- Unrelated tasks (clarify scope boundaries)

## Instructions

### Step 1: Gather Context
### Step 2: Execute
### Step 3: Validate

## Examples

**Example:** Common scenario
User says: "Help me with <my-skill-related task>"

## Troubleshooting

**Error:** Common error message
**Cause:** Why it happens
**Solution:** How to fix it
```

### Các lựa chọn thiết kế chính

Mẫu tuân theo mô hình [tiết lộ lũy tiến ba cấp](https://www.anthropic.com/engineering/building-skills-for-claude) của Anthropic:

| Cấp | Nội dung | Được tải khi |
|-----|----------|--------------|
| **1. Frontmatter** | `name` + `description` | Luôn luôn (system prompt) |
| **2. Phần thân SKILL.md** | Hướng dẫn đầy đủ | Khi skill có liên quan |
| **3. File được liên kết** | `references/`, `scripts/` | Theo nhu cầu |

**Description phải bao gồm WHAT + WHEN** — Đây là trường quan trọng nhất. Claude dùng nó để quyết định có tải skill của bạn hay không. Tệ: `"Helps with projects"`. Tốt: `"Manages sprint planning. Use when user says 'plan sprint' or 'create tickets'."` Xem [hướng dẫn của Anthropic](https://www.anthropic.com/engineering/building-skills-for-claude) để biết thêm ví dụ.

---

## Ví dụ

### Tạo một skill đơn giản

```bash
skillshare new code-review
```

Đầu ra:
```
✓ Created   ~/.config/skillshare/skills/code-review/SKILL.md

Next
  skillshare sync  link it into your targets once you've edited it
```

### Tạo trong một dự án

```bash
skillshare new code-review -p
```

Đầu ra:
```
✓ Created   ~/my-project/.skillshare/skills/code-review/SKILL.md

Next
  skillshare sync  link it into your targets once you've edited it
```

### Xem trước trước khi tạo

```bash
skillshare new my-skill --dry-run
```

Đầu ra:
```
  Would create  ~/.config/skillshare/skills/my-skill/SKILL.md

Preview
---
name: my-skill
description: >-
  Describe what this skill does. Use when user asks to ...
---
...

Dry run — nothing was written
```

---

## Mẫu theo pattern

Dùng `-P` để tạo một mẫu riêng cho pattern với cấu trúc thư mục được khuyến nghị:

```bash
skillshare new my-reviewer -P reviewer     # Pattern Reviewer
skillshare new my-pipeline -P pipeline     # Pipeline với references/, assets/, scripts/
skillshare new my-skill                    # TUI tương tác để chọn
```

Các pattern khả dụng:

| Pattern | Thư mục khung (scaffold) |
|---------|--------------------------|
| `tool-wrapper` | `references/` |
| `generator` | `assets/`, `references/` |
| `reviewer` | `references/` |
| `inversion` | `assets/` |
| `pipeline` | `references/`, `assets/`, `scripts/` |
| `none` | *(mẫu thuần, không có thư mục)* |

Xem [Mẫu Thiết kế Skill](/docs/understand/philosophy/skill-design-patterns) để biết chi tiết về từng pattern.

---

## Trình hướng dẫn Web UI

Bạn cũng có thể tạo skill từ dashboard web — không cần terminal.

1. Chạy `skillshare ui`
2. Điều hướng tới **Skills** → nhấp **"+ New Skill"**
3. Làm theo trình hướng dẫn:

| Bước | Nội dung |
|------|----------|
| **Name** | Nhập tên skill với xác thực theo thời gian thực |
| **Pattern** | Chọn từ 6 mẫu thiết kế (lưới thẻ) |
| **Category** | Chọn một danh mục lĩnh vực — bị bỏ qua nếu pattern là `none` |
| **Scaffold** | Bật/tắt các thư mục được khuyến nghị — bị bỏ qua nếu pattern không có thư mục |
| **Confirm** | Xem lại các lựa chọn và tạo |

Trình hướng dẫn tuân theo chế độ hiện tại — nếu dashboard đang chạy ở chế độ dự án (`-p`), skill được tạo trong `.skillshare/skills/`.

---

## Các bước tiếp theo

Sau khi tạo một skill:

1. **Chỉnh sửa SKILL.md** — Tập trung vào trường `description` trước (WHAT + WHEN)
2. **Thêm hướng dẫn** — Dùng định dạng theo bước với các hành động rõ ràng
3. **Sync tới các target** — `skillshare sync`
4. **Kiểm tra việc kích hoạt** — Hỏi AI CLI của bạn một câu hỏi liên quan và kiểm tra xem skill có được tải hay không
5. **Lặp lại** — Tinh chỉnh các cụm từ kích hoạt dựa trên việc kích hoạt quá mức/thiếu mức

---

## Xem thêm

- [install](/docs/reference/commands/install) — Cài đặt skill từ các repo
- [sync](/docs/reference/commands/sync) — Sync skill tới các target
- [Cấu hình](/docs/reference/targets/configuration) — Tài liệu tham chiếu cấu hình
