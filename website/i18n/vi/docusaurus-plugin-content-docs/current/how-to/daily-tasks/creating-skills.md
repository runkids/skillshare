---
sidebar_position: 2
description: Cách tạo một skill từ đầu, viết SKILL.md của nó, triển khai và kiểm thử trên các target, tùy chọn xuất bản nó, và bắt đầu từ các mẫu skill được cung cấp.
---

# Tạo skill

Từ ý tưởng tới skill đã xuất bản.

:::tip
Muốn kiểm soát target nào nhận skill của bạn? Xem [Lọc skill](/docs/how-to/daily-tasks/filtering-skills).
:::

## Tổng quan

```mermaid
flowchart LR
    IDEA["Ý TƯỞNG"] --> CREATE["TẠO"] --> WRITE["VIẾT"] --> TEST["KIỂM THỬ"] --> PUBLISH["XUẤT BẢN"]
```

---

## Bước 1: Tạo skill

```bash
skillshare new my-skill
```

Lệnh này tạo:
```
~/.config/skillshare/skills/my-skill/
└── SKILL.md  (với mẫu)
```

---

## Bước 2: Viết skill

Chỉnh sửa `SKILL.md` đã tạo:

```bash
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md
```

### Cấu trúc cơ bản

```markdown
---
name: my-skill
description: Brief description (shown in skill lists)
---

# My Skill

What this skill does and when to use it.

## Instructions

1. Step one
2. Step two
3. Step three
```

### Mẹo viết skill tốt

**Cụ thể:**
```markdown
# Good
When the user asks to review code, analyze for:
- Bugs and potential issues
- Style consistency
- Performance concerns

# Bad
Review the code and make it better.
```

**Kèm ví dụ:**
````markdown
## Example

User: "Review this function"
```python
def add(a, b):
    return a + b
```

Response: Suggest adding type hints...
````

**Nêu rõ khi nào KHÔNG dùng:**
```markdown
## When NOT to Use

- Don't use for simple syntax questions
- Don't use for explaining code (use explain-code skill instead)
```

---

## Bước 3: Triển khai và kiểm thử

### Triển khai tới mọi target

```bash
skillshare sync
```

### Kiểm thử trong AI CLI của bạn

Thử dùng skill:
- Gọi tường minh: `/my-skill` trong Claude Code hoặc `/skill:my-skill` trong Pi
- Hoặc mô tả công việc và xem AI có nhặt nó lên không

### Lặp lại

Chỉnh sửa → sync → kiểm thử cho đến khi hoạt động tốt.

---

## Bước 4: Xuất bản (Tùy chọn)

### Chia sẻ với đội nhóm của bạn

Push tới remote git của bạn:
```bash
skillshare push -m "Add my-skill"
```

Thành viên đội nhóm có thể pull:
```bash
skillshare pull
```

### Chia sẻ công khai

1. Tạo một repo GitHub cho skill của bạn
2. Push thư mục skill của bạn
3. Người khác có thể cài đặt:
   ```bash
   skillshare install github.com/you/my-skills/my-skill
   ```

---

## Mẫu skill

### Skill đơn giản

```markdown
---
name: simple-skill
description: Does one thing well
---

# Simple Skill

When the user asks to do X, follow these steps:

1. First, do Y
2. Then, do Z
3. Finally, confirm completion
```

### Skill hướng nhiệm vụ

```markdown
---
name: code-review
description: Reviews code for quality and issues
---

# Code Review

You are a code reviewer. Analyze code for quality issues.

## What to Check

- Bugs and edge cases
- Performance issues
- Security vulnerabilities
- Code style and readability

## Output Format

For each issue found:
1. **Location**: File and line
2. **Severity**: High/Medium/Low
3. **Issue**: What's wrong
4. **Fix**: Suggested solution

## Example

[Include an example input and expected output]
```

### Skill riêng cho target

```markdown
---
name: claude-prompts
description: Prompt patterns specific to Claude Code
targets: [claude]
---

# Claude Prompts

Patterns that work best with Claude Code's capabilities.

## When to Use

Use when crafting prompts for Claude Code specifically.
```

Khi `targets` được đặt, skill chỉ sync tới các target khớp — các target khác sẽ không nhận nó. Bỏ qua `targets` để sync khắp nơi.

### Skill quy trình

```markdown
---
name: git-workflow
description: Guides through git commit workflow
---

# Git Workflow

Guide the user through proper git commit practices.

## Steps

1. **Check status**: Run `git status`
2. **Review changes**: Run `git diff`
3. **Stage files**: Add specific files, not `git add .`
4. **Write message**: Follow conventional commits
5. **Commit**: Create the commit
6. **Verify**: Run `git log -1`

## Commit Message Format

```text
type(scope): description

[optional body]
```

Types: feat, fix, docs, style, refactor, test, chore

---

## Chủ đề nâng cao

### Nhiều file trong một skill

Một skill có thể chứa các file bổ sung:

```
my-skill/
├── SKILL.md
├── examples/
│   └── sample.py
└── templates/
    └── component.tsx
```

Tham chiếu chúng trong SKILL.md của bạn:
```markdown
See the example in `examples/sample.py` for reference.
```

### Không gian tên cho đội nhóm

Tránh va chạm bằng tên có không gian tên:

```yaml
name: acme-code-review
```

### Theo dõi phiên bản

Thêm metadata phiên bản:

```yaml
---
name: my-skill
description: My skill
metadata:
  version: 1.0.0
  author: Your Name
---
```

### Metadata giấy phép

Thêm trường `license` để người dùng thấy thông tin giấy phép trước khi cài đặt:

```yaml
---
name: my-skill
description: My reusable skill
license: MIT
---
```

Khi có, `skillshare install` hiển thị giấy phép trong lời nhắc chọn và màn hình xác nhận. Điều này giúp người dùng doanh nghiệp với quyết định tuân thủ. Xem [Định dạng skill](/docs/understand/skill-format#license) để biết chi tiết.

### Kiểm soát khám phá bằng .skillignore

Khi xuất bản một repo nhiều skill, bạn có thể có công cụ nội bộ hoặc skill đang dở dang mà bạn không muốn người dùng khám phá. Hãy tạo file `.skillignore` ở gốc repo:

```text title=".skillignore"
# Công cụ nội bộ
validation-scripts
scaffold-template

# Loại trừ toàn bộ thư mục nhóm
internal-tools/

# Đang dở dang
prompt-eval-*

# Bỏ qua temp ở bất kỳ độ sâu nào
**/temp

# Loại trừ tests nhưng giữ test-critical
test-*
!test-critical
```

`.skillignore` dùng [cú pháp gitignore](https://git-scm.com/docs/gitignore) — hỗ trợ `*`, `**`, `?`, `[abc]`, `!negation`, `/anchored`, `pattern/` (chỉ thư mục), và thoát `\#`/`\!`. Một tên nhóm như `internal-tools` loại trừ **mọi** skill dưới thư mục đó. Dùng đường dẫn chính xác như `internal-tools/helper` để chỉ loại trừ một skill cụ thể trong một nhóm.

Skill khớp các mẫu này sẽ không xuất hiện trong khám phá `skillshare install <repo>`. Điều này được áp dụng phía máy chủ (trong repo), nên mọi người dùng đều hưởng lợi tự động. Xem [`runkids/my-skills`](https://github.com/runkids/my-skills) để có ví dụ thực tế, và [install --exclude](/docs/reference/commands/install#excluding-skills) cho loại trừ phía người dùng.

### .skillignore ở gốc source (cục bộ)

Bạn cũng có thể đặt `.skillignore` ở **gốc source** (`~/.config/skillshare/skills/.skillignore`) để ẩn skill toàn cục khỏi mọi lệnh — `doctor`, `status`, `list`, `sync`, `audit`, `diff`, và `check`:

```text title="~/.config/skillshare/skills/.skillignore"
# Tạm tắt một skill mà không gỡ cài đặt
my-experimental-skill

# Loại trừ mọi skill bản nháp
[Dd]raft*

# Ẩn toàn bộ tracked repo
_archived-team-skills

# Bỏ qua phụ thuộc vendored ở bất kỳ độ sâu nào
**/node_modules
*.venv
```

Cả hai lớp đều áp dụng: mẫu ở gốc source ảnh hưởng mọi skill (tracked và non-tracked), trong khi mẫu cấp repo chỉ ảnh hưởng skill của repo đó. Nếu một trong hai lớp khớp, skill bị loại trừ.

### .skillignore.local (ghi đè cá nhân)

Nếu `.skillignore` của repo dùng chung chặn một skill bạn cần cục bộ, hãy tạo `.skillignore.local` trong cùng thư mục. Các mẫu của nó được nối sau `.skillignore`, nên phủ định `!pattern` ghi đè file cơ sở:

```text title="_team-skills/.skillignore.local"
# Repo bỏ qua private-*, nhưng tôi cần của mình
!private-mine
```

File này **không nên** được commit — hãy thêm nó vào `.gitignore`. Nó hoạt động ở cả gốc source và cấp repo.

---

## Checklist

Trước khi xuất bản:

- [ ] Tên rõ ràng, cụ thể
- [ ] Mô tả giải thích mục đích
- [ ] Chỉ dẫn có thể hành động
- [ ] Kèm ví dụ
- [ ] Đã kiểm thử trong AI CLI
- [ ] Không xung đột với skill hiện có

---

## Xem thêm

- [new](/docs/reference/commands/new) — Tạo skill với mẫu
- [Định dạng skill](/docs/understand/skill-format) — Cấu trúc SKILL.md
- [Thiết kế skill](/docs/understand/philosophy/skill-design) — Mức độ phức tạp, tính xác định, mẫu bọc CLI
- [Thực hành tốt nhất](./best-practices.md) — Đặt tên và tổ chức
- [Tổ chức skill](./organizing-skills.md) — Cấu trúc thư mục
