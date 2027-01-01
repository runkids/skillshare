---
sidebar_position: 5
description: Cấu trúc của một file SKILL.md, gồm các trường frontmatter bắt buộc và tùy chọn, khối metadata, các trường tùy chỉnh, phần thân Markdown và metadata tập trung.
---

# Định dạng Skill

Cấu trúc và metadata của một skill trong skillshare.

:::tip Khi nào điều này quan trọng?
Định dạng SKILL.md quyết định cách các AI CLI khám phá và tải skill của bạn. Trường `description` đặc biệt quan trọng — đó là thứ AI dùng để quyết định khi nào kích hoạt skill của bạn.
:::

## Tổng quan

Một skill là một thư mục chứa ít nhất một file `SKILL.md`:

```
my-skill/
└── SKILL.md
```

File `SKILL.md` gồm hai phần:
1. **YAML frontmatter** — Metadata
2. **Phần thân Markdown** — Hướng dẫn cho AI

---

## Cấu trúc cơ bản

```markdown
---
name: my-skill
description: Mô tả ngắn gọn skill này làm gì
---

# My Skill

Hướng dẫn cho agent khi skill này được kích hoạt.

## Khi nào sử dụng

Mô tả khi nào nên dùng skill này.

## Hướng dẫn

1. Bước đầu tiên
2. Bước thứ hai
3. Các bước bổ sung khi cần
```

---

## Các trường bắt buộc

### `name`

Định danh của skill. Được dùng để:
- Gọi skill (ví dụ: `/my-skill` trong Claude Code hoặc `/skill:my-skill` trong Pi)
- Phát hiện xung đột tên
- Hiển thị trong danh sách skill

```yaml
name: my-skill
```

**Rules:**
- Chữ cái thường, số, dấu gạch ngang, dấu gạch dưới
- Phải bắt đầu bằng một chữ cái hoặc dấu gạch dưới (`skillshare new` từ chối tên bắt đầu bằng số)
- Nên là duy nhất trên tất cả các skill

**Ví dụ:**
```yaml
name: code-review
name: pdf-tools
name: acme-frontend-ui  # Có tiền tố namespace cho đội nhóm
```

---

## Các trường tùy chọn

### `description`

Mô tả ngắn gọn hiển thị trong danh sách skill và kết quả tìm kiếm.

```yaml
description: Rà soát code để tìm lỗi, vấn đề phong cách và điểm cải thiện
```

---

## Các trường tùy chọn

### `tags`

Các thẻ phân loại để lọc và nhóm trong chỉ mục hub. Khi bạn chạy `skillshare hub index`, các thẻ từ frontmatter của SKILL.md được đưa vào file `skillshare-hub.json` được tạo ra.

```yaml
tags: git, workflow
```

Một danh sách YAML như `tags: [git, workflow]` cũng dùng được. Chỉ trường ở cấp cao nhất mới được đọc; `tags` nằm dưới `metadata` là dữ liệu tùy chỉnh.

Thẻ cũng tìm kiếm được — `skillshare search workflow --hub ...` khớp với các skill được gắn thẻ "workflow".

### `targets`

Giới hạn skill này sync tới những target nào. Khi bỏ qua, skill sync tới **tất cả** các target.

Hỗ trợ hai kiểu đặt vị trí — dưới `metadata:` (khuyến nghị) hoặc ở cấp cao nhất:

```yaml
# Khuyến nghị: dưới metadata
metadata:
  targets: [claude, cursor]

# Kiểu cũ: cấp cao nhất (vẫn được hỗ trợ đầy đủ)
targets: [claude, cursor]
```

:::info Rule ưu tiên
Nếu cả hai cùng xuất hiện, `metadata.targets` được ưu tiên hơn `targets` ở cấp cao nhất. Điều này cho phép bạn chuyển đổi dần dần — thêm `metadata:` sẽ không xung đột với trường cấp cao nhất còn sót lại.
:::

| Giá trị | Hành vi |
|-------|----------|
| *(bỏ qua)* | Sync tới tất cả các target (mặc định) |
| `claude`, `[claude]` | Chỉ sync tới các target khớp với "claude" |
| `[claude, cursor]` | Sync tới các target khớp với một trong hai tên |

**Khớp chéo chế độ:** Một skill khai báo `targets: [claude]` cũng khớp với target dự án `claude`, vì cả hai cùng chỉ một AI CLI. Các tài khoản được thêm bằng `--agent claude` cũng khớp. Để chỉ sync với một tài khoản, hãy ghi rõ tên target, ví dụ `targets: [claude-work]`. Một công cụ khác chỉ khớp khi cả hai có cùng thư mục skill mặc định trong chế độ đang được sync: `targets: [cursor]` cũng khớp với `codex` trong một dự án, nơi cả hai cùng dùng `.agents/skills`, nhưng không khớp ở phạm vi toàn cục. Việc khớp sử dụng [target registry](/docs/reference/targets/supported-targets).

**Tương tác với bộ lọc cấu hình:** `targets` ở cấp skill được áp dụng **sau** `include`/`exclude` ở cấp cấu hình. Cả hai đều phải đạt thì skill mới được sync. Xem [Cấu hình](/docs/reference/targets/configuration#skill-level-targets).

**Ví dụ — skill chỉ dành cho Claude:**

```markdown
---
name: claude-prompts
description: Các mẫu prompt cho Claude Code
metadata:
  targets: [claude]
---

# Claude Prompts
...
```

Skill này sẽ chỉ xuất hiện trong thư mục skill của Claude Code, ngay cả khi bạn đã cấu hình Pi, Codex và các target khác.

### `pattern`

Mẫu thiết kế cấu trúc mà skill này sử dụng. Được tạo tự động bởi `skillshare new -P <pattern>`.

```yaml
pattern: reviewer
```

Các mẫu khả dụng: `tool-wrapper`, `generator`, `reviewer`, `inversion`, `pipeline`. Xem [Các mẫu thiết kế skill](/docs/understand/philosophy/skill-design-patterns) để biết chi tiết về từng mẫu.

### `category`

Danh mục trường hợp sử dụng của skill này. Được đặt tương tác trong lúc chạy `skillshare new` hoặc bỏ qua hoàn toàn.

```yaml
category: quality
```

Các danh mục khả dụng: `library`, `verification`, `data`, `automation`, `scaffold`, `quality`, `cicd`, `runbook`, `infra`.

### `license`

Định danh giấy phép của skill. Hiển thị trong lúc cài đặt để hỗ trợ quyết định tuân thủ.

```yaml
license: MIT
```

Khi có mặt, `skillshare install` hiển thị giấy phép trong prompt chọn skill và màn hình xác nhận:

- **Một skill**: Hiển thị dạng `License: MIT` trong hộp thông tin skill
- **Repo nhiều skill**: Được nối vào tên skill trong danh sách chọn (ví dụ: `my-skill (MIT)`)

Điều này thuần túy mang tính thông tin — nó không chặn việc cài đặt. Các giá trị phổ biến: `MIT`, `Apache-2.0`, `GPL-3.0`, `BSD-3-Clause`, `ISC`.

---

## Khối `metadata`

Khối `metadata:` là một đối tượng YAML có cấu trúc dành cho các trường triển khai và hành vi. Điều này phù hợp với [quy ước của hệ sinh thái Agent Skills](https://developers.googleblog.com/en/5-agent-skill-design-patterns-every-adk-developer-should-know/) được dùng trên hơn 30 công cụ AI CLI.

```yaml
---
name: my-skill
description: My custom skill
metadata:
  targets: [claude]
  pattern: reviewer
  domain: python
---
```

Hiện tại, `targets` là trường `metadata` duy nhất mà skillshare xử lý. Các trường khác (như `pattern`, `domain`, `interaction`) được giữ nguyên trong frontmatter nhưng không được skillshare sử dụng — chúng có thể được các công cụ khác trong hệ sinh thái tiêu thụ.

Để tương thích ngược, skillshare cũng đọc trường `targets` ở cấp cao nhất. Nếu cả hai cùng xuất hiện, `metadata.targets` được ưu tiên.

Các ánh xạ và danh sách lồng nhau được giữ nguyên, bao gồm thông tin nguồn gốc và các trường không xác định:

```yaml
metadata:
  type: Skill
  status: stable
  generated:
    by: human:alex
    at: "2026-11-13T00:00:00Z"
  sources:
    - id: agentskills
      resource: https://agentskills.io/specification
```

`name` và `description` ở gốc định danh skill; các trường lồng nhau mang những tên đó không thay thế chúng. `metadata.type` mô tả nội dung tùy chỉnh và không thay đổi loại source cài đặt được ghi trong `.metadata.json`. Sync giữ nguyên nội dung SKILL.md. Các client gốc có thể áp đặt yêu cầu metadata riêng của chúng.

## Các trường tùy chỉnh

Ưu tiên dùng `metadata` cho các trường tùy chỉnh. Các trường tùy chỉnh hiện có ở cấp cao nhất được giữ nguyên, nhưng các client gốc có thể giới hạn những trường chúng chấp nhận:

```yaml
---
name: my-skill
description: My custom skill
metadata:
  author: Your Name
  version: 1.0.0
---
```

Skillshare giữ nguyên các giá trị tùy chỉnh này mà không gán hành vi nào cho chúng.

---

## Phần thân Markdown

Phần thân chứa hướng dẫn cho AI. Hãy viết như thể bạn đang hướng dẫn một trợ lý con người.

**Thực hành tốt:**
- Hướng dẫn rõ ràng, cụ thể
- Ví dụ về đầu vào và đầu ra mong đợi
- Các trường hợp biên và xử lý lỗi
- Khi nào nên dùng (và khi nào KHÔNG nên dùng)

**Ví dụ:**
```markdown
# Code Review

Bạn là người rà soát code. Phân tích code để tìm:
- Lỗi và các vấn đề tiềm ẩn
- Phong cách và tính nhất quán
- Các lo ngại về hiệu năng
- Lỗ hổng bảo mật

## Khi nào sử dụng

Dùng skill này khi người dùng yêu cầu bạn rà soát code, tìm lỗi, hoặc cải thiện chất lượng code.

## Hướng dẫn

1. Đọc kỹ code được cung cấp
2. Xác định các vấn đề theo thứ tự mức độ nghiêm trọng
3. Đề xuất các cải thiện cụ thể kèm ví dụ code
4. Mang tính xây dựng và giải thích lập luận của bạn

## Ví dụ

Người dùng: "Rà soát hàm này"
```python
def add(a, b):
  return a + b
```

Phản hồi: "Hàm trông đúng nhưng có thể hưởng lợi từ gợi ý kiểu..."
```

---

## Metadata tập trung

Khi bạn cài đặt một skill, skillshare ghi lại metadata của nó trong `.metadata.json` (tập trung cho tất cả các skill):

```json
{
  "version": 1,
  "entries": {
    "pdf": {
      "source": "anthropics/skills/skills/pdf",
      "type": "github-subdir",
      "installed_at": "2026-01-20T15:30:00Z",
      "repo_url": "https://github.com/anthropics/skills.git",
      "subdir": "skills/pdf",
      "version": "abc1234"
    }
  }
}
```

Mỗi mục skill bao gồm:

| Trường | Mô tả |
|-------|-------------|
| Khóa mục | Đường dẫn skill tương đối so với thư mục source (ví dụ `pdf` hoặc `frontend/react-skill`) |
| `source` | Đầu vào source cài đặt gốc |
| `type` | Loại source (`github`, `local`, v.v.) |
| `installed_at` | Dấu thời gian cài đặt |
| `repo_url` | URL clone Git (chỉ source git) |
| `subdir` | Đường dẫn thư mục con (chỉ source monorepo) |
| `version` | Mã băm commit Git tại thời điểm cài đặt |

Điều này được `skillshare update` và `skillshare check` dùng để biết nơi lấy bản cập nhật.

**Đừng sửa file này thủ công.**

---

## Tạo một skill

```bash
skillshare new my-skill
```

Lệnh này tạo:
```
~/.config/skillshare/skills/my-skill/
└── SKILL.md  (với mẫu có sẵn)
```

Chỉnh sửa file `SKILL.md` đã tạo và chạy `skillshare sync` để triển khai.

---

## Kiểm tra tính hợp lệ của skill

```bash
skillshare doctor
```

Kiểm tra:
- Định dạng SKILL.md hợp lệ
- Trường `name` bắt buộc
- YAML frontmatter hợp lệ
- Xung đột tên

---

## Xem thêm

- [new](/docs/reference/commands/new) — Tạo một skill với mẫu đúng chuẩn
- [Tạo skill](/docs/how-to/daily-tasks/creating-skills) — Hướng dẫn đầy đủ về viết skill
- [Thực hành tốt nhất](/docs/how-to/daily-tasks/best-practices) — Mẹo đặt tên và tổ chức
