---
sidebar_position: 4
description: Tham chiếu cho skillshare analyze, lệnh báo cáo mức dùng cửa sổ ngữ cảnh theo từng target, các vấn đề lint của skill và skill không dùng tới qua TUI hoặc đầu ra JSON.
---

# analyze

Phân tích mức dùng cửa sổ ngữ cảnh và chất lượng skill cho các skill của mỗi target.

```bash
skillshare analyze                    # TUI tương tác (mặc định)
skillshare analyze claude             # Chi tiết cho một target duy nhất
skillshare analyze --verbose          # 10 mô tả lớn nhất
skillshare analyze --json             # Đầu ra máy đọc được
skillshare analyze -p                 # Chế độ dự án
```

## Khi nào nên dùng {#when-to-use}

### Tối ưu ngân sách ngữ cảnh {#optimize-context-budget}

Xác định skill nào tiêu tốn nhiều token cửa sổ ngữ cảnh nhất:

```bash
skillshare analyze           # Duyệt mọi target một cách tương tác
```

### So sánh giữa các target {#compare-across-targets}

Xem mức dùng ngữ cảnh khác nhau thế nào giữa các target (ví dụ: Claude so với Cursor):

```bash
skillshare analyze           # Nhấn Tab để chuyển target trong TUI
```

### Kiểm tra chất lượng skill {#check-skill-quality}

Tìm các skill thiếu trường, mô tả ngắn, hoặc không có cụm từ kích hoạt:

```bash
skillshare analyze           # Biểu tượng lint (✗/⚠) xuất hiện trong TUI
```

### Tìm skill bạn không bao giờ dùng {#find-skills-you-never-use}

Xem skill nào đã được nạp trong 30 ngày qua, và skill nào chỉ chiếm ngữ cảnh:

```bash
skillshare analyze claude --no-tui    # có bao nhiêu skill không ai nạp
```

### CI/lập kịch bản {#ciscripting}

Lấy các chỉ số ngữ cảnh và kết quả lint mà máy đọc được:

```bash
skillshare analyze --json | jq '.targets[].always_loaded.estimated_tokens'
skillshare analyze --json | jq '.targets[].skills[] | select(.lint_issues | length > 0)'
skillshare analyze --fail-on error      # thoát với mã 1 khi một skill có lỗi lint
```

## Lệnh làm gì {#what-it-does}

`analyze` tính hai lớp chi phí ngữ cảnh cho mỗi skill:

1. **Luôn được nạp** — `name + description` từ frontmatter của SKILL.md (được nạp vào ngữ cảnh ở mọi yêu cầu để khớp skill)
2. **Theo nhu cầu** — Thân skill sau frontmatter (chỉ được nạp khi skill được kích hoạt)

Ước tính token tính khoảng 4 ký tự cho mỗi token với văn bản ASCII và 1 token cho mỗi ký tự với CJK và các hệ chữ rộng khác.

Mỗi target được đo theo cách công cụ nhìn thấy nó:

- **merge / copy mode** — các skill source vượt qua bộ lọc include/exclude và `targets:` cùng quy tắc đặt tên của target, trừ mọi thứ bị vô hiệu hóa trong `.skillignore` hoặc có chỗ đã bị chiếm bởi thứ bạn hay công cụ khác đặt vào (skill vẫn còn trong target dưới tên cũ vẫn được tính), cộng các skill trong thư mục target không đến từ source và các bản sao mà bạn đã sửa (cả hai được đánh dấu `local` trong JSON). Các thư mục ẩn trong target bị bỏ qua, vì agent bỏ qua chúng khi nạp skill: ví dụ các bản sao cũ Claude Code giữ trong `.trash`. Các bản sao mà skillshare quản lý ở đó, và thư mục `.system` chứa skill tích hợp sẵn mà Codex cài đặt trong `~/.codex/skills`, vẫn được tính. Trên target Claude, một skill mà Claude Code sync từ claude.ai vào `synced/<id>/skill-creator` hiển thị là `skill-creator (claude.ai)` trong đầu ra văn bản và dashboard. JSON giữ nguyên `name` đầy đủ.
- **symlink mode** — toàn bộ thư mục source, gồm cả các skill bị `.skillignore` (được đánh dấu `disabled` trong JSON), vì symlink dù sao cũng phơi bày chúng.

### Lint chất lượng skill {#skill-quality-lint}

Ngoài phân tích token, `analyze` chạy một bộ máy lint tích hợp sẵn trên mọi skill. Các lint rules kiểm tra cấu trúc SKILL.md và chất lượng mô tả, đưa các vấn đề ra trực tiếp trong TUI và đầu ra JSON.

| Rule | Mức độ nghiêm trọng | Nội dung kiểm tra |
|------|----------|----------------|
| `missing-name` | error | Trường `name` trống hoặc bị thiếu |
| `missing-description` | error | Trường `description` trống hoặc bị thiếu |
| `empty-body` | error | Thân skill (sau frontmatter) trống |
| `description-too-short` | warning | Mô tả dưới 50 ký tự |
| `description-too-long` | warning | Mô tả vượt quá giới hạn đích 1024 ký tự |
| `description-near-limit` | warning | Mô tả trong khoảng 900–1024 ký tự |
| `body-too-long` | warning | Thân skill (sau frontmatter) dài hơn 500 dòng; hãy chuyển chi tiết vào file tham chiếu |
| `no-trigger-phrase` | warning | Mô tả thiếu cụm từ kích hoạt (ví dụ: "Use when…") |
| `unreadable-skill-file` | error | Không đọc được SKILL.md (ví dụ: liên kết bị hỏng) |
| `description-over-token-budget` | warning | Tên và mô tả vượt quá khoảng 300 token ước tính |
| `body-over-token-budget` | warning | Thân skill vượt quá khoảng 5000 token ước tính, giới hạn mà đặc tả Agent Skills khuyến nghị |
| `hidden-files` | warning | File hoặc thư mục có tiền tố dấu chấm nằm trực tiếp trong thư mục skill, ngoài của git, `.skillignore`, metadata của hệ điều hành như `.DS_Store`, và các file mà mẫu `ignore:` trong cấu hình giữ ngoài sync |
| `symlinks` | warning | Liên kết nằm trực tiếp trong thư mục skill, có thể không phân giải được ở nơi skill được sao chép hoặc cài đặt tới |

Trong TUI, các skill có vấn đề lint hiển thị biểu tượng ✗ (lỗi) hoặc ⚠ (cảnh báo) cạnh tên của chúng. Bảng chi tiết gồm mục **Quality** liệt kê mọi phát hiện.

### Mức dùng skill {#skill-usage}

Với các target Claude Code, Codex, Pi và Oh My Pi (OMP), `analyze` còn hiển thị mỗi skill đã được nạp bao nhiêu lần trong 30 ngày qua. Một skill mà mô tả của nó được nạp vào mọi cuộc trò chuyện nhưng không bao giờ được dùng là ứng viên đầu tiên để vô hiệu hóa khi một target vượt ngân sách ngữ cảnh của nó.

Số đếm đến từ nhật ký phiên mà các công cụ này đã giữ trên máy tính này:

| Công cụ | Nhật ký được đọc | Điều gì tính là một lần dùng |
|------|-----------|----------------------|
| Claude Code | `~/.claude/projects/` | Claude nạp skill, hoặc bạn gõ `/skill-name`. Hai loại được đếm riêng |
| Codex | `~/.codex/sessions/` | Codex đọc `SKILL.md` của skill |
| Pi | `~/.pi/agent/sessions/`, hoặc `sessions/` trong thư mục mà `PI_CODING_AGENT_DIR` chỉ định, cộng thư mục mà `PI_CODING_AGENT_SESSION_DIR` chỉ định, hoặc nếu không thì `sessionDir` tuyệt đối hoặc dạng `~` trong `settings.json` toàn cục của Pi | Pi đọc `SKILL.md` của skill |
| Oh My Pi | `~/.omp/agent/sessions/`, hoặc `sessions/` trong thư mục mà `PI_CODING_AGENT_DIR` chỉ định, trừ khi target đã lưu `~/.omp/agent/skills` làm đường dẫn | OMP đọc `skill://<name>`, hoặc `SKILL.md` của skill. Phiên subagent cũng được tính |

`analyze` chỉ đọc các nhật ký này. Nó không cài đặt hook nào, không thay đổi file nào của công cụ, và không gửi gì đi đâu: nó giữ tên file nhật ký cùng các thư mục skill và thời gian tìm thấy trong đó ở thư mục bộ nhớ đệm của skillshare (`usage/`), để lần chạy tiếp theo chỉ đọc các nhật ký đã thay đổi. Thư mục đó xóa đi cũng an toàn. Một target cho tài khoản thứ hai đọc nhật ký trong thư mục cấu hình riêng của nó.

Những điều cần biết khi đọc các con số:

- Một lần dùng tính cho target mà thư mục của nó là nơi skill được nạp từ đó, nên target dự án đếm các lần nạp từ thư mục skill của dự án đó và target toàn cục đếm phần còn lại. Một lần nạp có thể tính cho nhiều hơn một target. Codex nêu tên thư mục thật của skill thay vì của target, nên hai target Codex liên kết tới cùng một source đều đếm nó, và các target dùng chung một thư mục, như `codex` và `universal` (cả hai đều là `~/.agents/skills`), đều đếm một lần nạp từ đó. Mỗi target như vậy nêu tên các target còn lại dưới **Also counted for**, cũng như chi tiết của skill trong giao diện người dùng trên terminal và ghi chú dưới bảng của dashboard; cộng số đếm của chúng lại sẽ đếm các lần nạp đó hai lần.
- Một target mà công cụ của nó không giữ nhật ký đọc được, như `universal` (`~/.agents/skills`), hiển thị các lần nạp của các công cụ trên có đọc thư mục của nó: Codex, Pi và OMP đọc `~/.agents/skills`, Claude Code thì không. Một tài khoản thứ hai của một trong số chúng, được cấu hình thành target riêng, cũng được tính. Một công cụ khác đọc thư mục đó, như Cursor, không giữ nhật ký nào mà `analyze` đọc được, nên các lần nạp của nó không được đếm và một skill chỉ nó dùng sẽ hiển thị là không được dùng. Target như vậy không phân biệt `by_user` với `by_agent`, và dòng không-dùng của nó nêu tên các công cụ mà nhật ký của chúng đã được đọc (`from omp, pi logs`). Trên trang **Context** của dashboard, ghi chú dưới bảng hiển thị logo của chúng.
- Nhật ký chỉ lùi lại tới mức công cụ giữ chúng. Claude Code xóa bản ghi (transcript) sau 30 ngày theo mặc định.
- Các phiên Pi được lưu bằng `--session-dir`, hoặc bằng `sessionDir` tương đối hay cấp dự án, không được đọc: skillshare không thể biết các thư mục đó.
- Một target không có phiên nào trong 30 ngày qua không hiển thị mức dùng nào cả, vì "không có dữ liệu" không phải là "không được dùng". Một target mà không công cụ nào trong số này đọc, như `~/.cursor/skills` của Cursor, trông như trước đây.
- Một nhật ký mà `analyze` không đọc được tính là không có dữ liệu. Nó không bao giờ làm lệnh thất bại.

Trong đầu ra văn bản, một target có skill không dùng tới có thêm một dòng, và `--verbose` thêm số đếm vào mỗi skill nó liệt kê:

```
claude · 16 skills
  Always loaded        ~1,132 tokens
  On-demand max        ~163,826 tokens
  Not used in 30 days  9 skills, ~669 tokens

  Largest descriptions
    browser-agent  ~243 tokens · not used
    code-review    ~37 tokens · 14 uses
```

Trong TUI, chi tiết của skill được chọn có thêm dòng **Used**. Trong dashboard, trang Context có thêm cột "Last 30 days", số lượng skill không dùng tới và bộ lọc "Not used". Chọn **Last 30 days** để sắp xếp theo số lần dùng, hoặc **On demand** để sắp xếp theo token của thân skill. Chọn lại cùng tiêu đề để đổi chiều sắp xếp. Các skill không có dữ liệu mức dùng vẫn ở cuối khi sắp xếp theo số lần dùng.

## TUI tương tác {#interactive-tui}

Trên TTY, `analyze` mở chế độ xem tương tác của một target tại một thời điểm: các skill được sắp xếp theo chi phí token ở bên trái, và phân tích token, vấn đề lint cùng mô tả của skill được chọn ở bên phải. Mở một skill hiển thị các file của nó đúng như đã viết, gồm cả front matter, để có thể đối chiếu vấn đề lint với văn bản. Các phím được liệt kê ở cuối màn hình. Dùng `--no-tui` cho văn bản thuần. TUI không hiển thị định nghĩa công cụ MCP; hãy dùng `--no-tui` hoặc `--json` cho những thứ đó.

### Mã màu {#color-coding}

Mức tiêu thụ token dùng ngưỡng phần trăm vị (percentile) động cho mỗi target:

| Màu | Ý nghĩa |
|-------|---------|
| 🔴 Đỏ | P75+ (25% tiêu thụ nhiều nhất) |
| 🟡 Vàng | P25–P75 (50% ở giữa) |
| 🟢 Xanh lá | Dưới P25 (25% thấp nhất) |

## Đầu ra ví dụ {#example-output}

### Mặc định (--no-tui) {#default---no-tui}

```
claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Add -v for the 10 largest descriptions
```

### Định nghĩa công cụ MCP {#mcp-tool-definitions}

Một lần chạy trên toàn bộ source (không có đối số target và không có `--filter`) còn thêm định nghĩa công cụ của các máy chủ MCP, được đếm theo từng target MCP (các Agent trong `mcp.targets` như `claude`, `codex` hoặc `cursor`, là một danh sách riêng khác với các target skill):

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K

! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
  1 MCP server not counted yet; run skillshare mcp check --live
```

Số đếm đến từ [`mcp check --live`](/docs/reference/commands/mcp#probe-servers-live), lệnh ước tính tên, mô tả và lược đồ đầu vào của công cụ của mỗi máy chủ; `analyze` không khởi động máy chủ nào. Một máy chủ chưa lần kiểm tra trực tiếp nào đếm được liệt kê là chưa được đếm, không bao giờ là 0. Khi chưa máy chủ nào được đếm, `analyze` in `MCP tool definitions have not been counted yet; run skillshare mcp check --live`. Mỗi vị trí là một nhóm riêng: danh sách toàn cục, và mỗi thư mục gốc `mcp.projects`, mà nhóm của nó còn chứa các máy chủ toàn cục mà dự án đó không tắt, vì Agent cũng nạp chúng ở đó. Chính sách công cụ không được áp dụng, nên tổng là một cận trên. Cảnh báo dùng [`context_budget.warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget).

### Chi tiết (verbose) {#verbose}

```
skillshare analyze --verbose

claude · 7 skills
  Always loaded  ~362 tokens
  On-demand max  ~22 tokens

  Largest descriptions
    my-big-skill   ~180 tokens
    another-skill  ~120 tokens
    …
```

### Một target duy nhất {#single-target}

Truyền tên một target tự động bật đầu ra chi tiết:

```bash
skillshare analyze claude
```

### Lọc theo nhóm {#filter-by-group}

```bash
# Xem tổng chi phí token của mọi skill frontend
skillshare analyze claude --json --filter frontend

# Điền sẵn hộp tìm kiếm trong TUI
skillshare analyze --filter marketing
```

## Tùy chọn {#options}

| Cờ | Mô tả |
|------|-------------|
| `[target]` | Hiển thị chi tiết cho một target duy nhất (tự động bật chế độ chi tiết) |
| `--verbose`, `-v` | Hiển thị 10 mô tả lớn nhất cho mỗi target |
| `--no-tui` | Vô hiệu hóa TUI tương tác, in văn bản thuần |
| `--project`, `-p` | Phân tích skill cấp dự án (`.skillshare/`) |
| `--global`, `-g` | Phân tích skill toàn cục (`~/.config/skillshare`) |
| `--filter <text>` | Lọc skill theo chuỗi con trong tên/đường dẫn |
| `--fail-on <severity>` | Thoát với mã 1 khi một skill có vấn đề lint ở mức `error` hoặc `warning` trở lên; bỏ qua TUI |
| `--json` | Đầu ra dạng JSON (cho lập kịch bản/CI) |
| `--help`, `-h` | Hiển thị trợ giúp |

`--fail-on` kiểm tra mọi skill trong source mà `.skillignore` không vô hiệu hóa, gồm cả các skill không tới được target nào. Với đối số target, nó kiểm tra các skill của target đó, và `--filter` thu hẹp một trong hai tập. Đầu ra văn bản thuần liệt kê các vấn đề gây thất bại; với `--json`, đầu ra không đổi và chỉ mã thoát khác đi.

:::tip Tự động phát hiện
Nếu cả `--project` lẫn `--global` đều không được chỉ định, skillshare tự động phát hiện: nếu `.skillshare/config.yaml` tồn tại trong thư mục hiện tại, nó mặc định ở chế độ dự án; nếu không thì chế độ toàn cục.
:::

## Đầu ra JSON {#json-output}

```bash
skillshare analyze --json
```

```json
{
  "targets": [
    {
      "name": "claude",
      "skill_count": 7,
      "always_loaded": {
        "chars": 1448,
        "estimated_tokens": 362
      },
      "on_demand_max": {
        "chars": 88,
        "estimated_tokens": 22
      },
      "skills": [
        {
          "name": "my-skill",
          "description_chars": 180,
          "description_tokens": 45,
          "body_chars": 400,
          "body_tokens": 100,
          "usage": {
            "count": 14,
            "by_user": 2,
            "by_agent": 12,
            "last_used": "2026-11-27T08:13:20Z"
          },
          "lint_issues": [
            {
              "rule": "no-trigger-phrase",
              "severity": "warning",
              "category": "format",
              "message": "Description lacks trigger phrases (e.g. 'Use when...'); agents may not know when to invoke this skill"
            }
          ]
        }
      ],
      "usage": {
        "days": 30,
        "who": true,
        "unused_skills": 3,
        "unused_tokens": 410
      }
    }
  ]
}
```

Các skill không có vấn đề lint bỏ qua trường `lint_issues`.

`usage` chỉ hiện diện khi target có [dữ liệu mức dùng](#skill-usage): trên target, nó tổng hợp các skill không được dùng trong `days` ngày qua và số token chúng luôn nạp, còn trên mỗi skill, nó cho số lần nạp, với `count: 0` cho skill không được dùng. `who` cho biết số đếm có phân biệt `by_user` (bạn đã gõ tên skill) với `by_agent` (công cụ đã nạp nó) hay không; chỉ nhật ký của Claude Code mới làm vậy. `from` liệt kê các công cụ mà nhật ký của chúng đã được đọc cho một target mà công cụ riêng của nó không giữ nhật ký nào, như `universal`. `shared`, trên target và trên mỗi skill, nêu tên các target khác đã đếm một số lần nạp giống nhau. Một target hoặc skill không có `usage` là không có dữ liệu, điều này không giống với không được dùng.

Một lần chạy toàn bộ source còn thêm một đối tượng `mcp`, bị bỏ qua khi không target MCP nào nhận máy chủ:

```json
"mcp": {
  "budget": 30000,
  "groups": [
    {
      "target": "claude", "agent": "claude", "tokens": 6750, "measured": 4,
      "servers": [
        { "name": "github", "tools": 26, "tokens": 3276, "checked": "2026-11-25T08:30:00Z" }
      ]
    }
  ]
}
```

`root` (thư mục `mcp.projects`) được đặt trên một nhóm dự án. Một máy chủ có `project` khi nó đến từ một dự án, và `checked` chỉ khi một lần kiểm tra trực tiếp đã đếm nó; không có nó, `tokens` không phải là số đếm. `tokens` của một nhóm cộng dồn các máy chủ đã đếm, và `measured` là số lượng đó.

## Chế độ dự án {#project-mode}

```bash
skillshare analyze -p                  # TUI tương tác cho skill dự án
skillshare analyze -p --verbose        # Đầu ra văn bản chi tiết
skillshare analyze -p claude           # Chi tiết một target duy nhất
skillshare analyze -p --json           # Đầu ra JSON
```

## Lọc {#filtering}

Dùng `--filter` để thu hẹp kết quả thành một tập con các skill. Bộ lọc thực hiện khớp chuỗi con không phân biệt chữ hoa/thường
trên tên skill hiển thị (ví dụ `frontend__react`) hoặc đường dẫn tương đối của skill (bao gồm thư mục nhóm).

Ví dụ, nếu bạn đã cài đặt skill bằng `--into frontend`:
- `--filter frontend` khớp mọi skill trong nhóm `frontend/`
- `--filter react` khớp bất kỳ skill nào có "react" trong đường dẫn của nó

Ở chế độ TUI, `--filter` điền sẵn đầu vào bộ lọc. Bạn cũng có thể dùng phím `/` để bắt đầu lọc một cách tương tác.

Ở chế độ JSON, đầu ra gồm một `filtered_summary` với số token tổng hợp:

```json
{
  "filter": "frontend",
  "matched_count": 5,
  "total_count": 50,
  "filtered_summary": {
    "always_loaded": { "chars": 2400, "tokens": 600 },
    "on_demand": { "chars": 8000, "tokens": 2000 },
    "total": { "chars": 10400, "tokens": 2600 }
  },
  "skills": [...]
}
```

Nếu không chỉ định target, `skills` liệt kê mỗi thư mục skill được các target tải đúng một lần, cùng với các skill đang bật ở nguồn mà không target nào tải. Bản sao được giữ lại bằng [`target <name> --skills=false`](/docs/reference/commands/target#skills-off) có một dòng riêng, tách biệt với skill ở nguồn. `filtered_summary` chỉ tính các skill mà target tải, còn `--fail-on` chỉ kiểm tra các skill ở nguồn.

Khi kết quả chỉ bao gồm một target có [dữ liệu mức dùng](#skill-usage), đầu ra còn có `usage`, chỉ được đếm trên các skill khớp.

Web UI cũng hiển thị thanh tóm tắt token động khi tìm kiếm hoặc bộ lọc đang hoạt động.

## Cảnh báo ngân sách {#budget-warnings}

Khi các ngưỡng `context_budget` được cấu hình, `analyze` hiển thị cảnh báo nếu bất kỳ target nào vượt ngân sách (`warn_mcp_tool_tokens` cho định nghĩa công cụ MCP). Xem [sync — Chi phí ngữ cảnh](/docs/reference/commands/sync#context-cost) để biết chi tiết cấu hình.

Không có `--filter`, đầu ra văn bản (`--no-tui`, hoặc không có terminal) còn cảnh báo khi danh sách skill của một target vượt quá giới hạn riêng của Agent của nó, như [`sync` làm](/docs/reference/commands/sync#skill-listing-limits), và `--json` liệt kê các target đó trong `skill_listing`. `analyze` chỉ so sánh và không bao giờ ghi cài đặt của Agent. TUI hiển thị nó trong dòng ghi chú phía trên các phím cho target bạn đang mở, và trang **Context** của dashboard hiển thị phía trên tổng số của target đó.

## Xem thêm {#see-also}

- [list](/docs/reference/commands/list) — Xem các skill đã cài đặt
- [audit](/docs/reference/commands/audit) — Quét skill để tìm mối đe dọa bảo mật
- [tui](/docs/reference/commands/tui) — Bật/tắt TUI tương tác
