---
sidebar_position: 5
description: Tài liệu tham chiếu cho skillshare search, lệnh tìm skill trong các repo GitHub và chỉ mục hub theo từ khóa hoặc duyệt các skill phổ biến trước khi cài đặt.
---

# search

Khám phá và cài đặt skill từ các repo GitHub.

## Khi nào nên dùng {#when-to-use}

- Khám phá skill của cộng đồng từ các chỉ mục hub
- Tìm skill theo tên, thẻ hoặc mô tả
- Duyệt các skill khả dụng trước khi cài đặt

## Bắt đầu nhanh {#quick-start}

```bash
skillshare search vercel       # Tìm theo từ khóa
skillshare search              # Duyệt các skill phổ biến
```

Lệnh này tìm trên GitHub các repo chứa file `SKILL.md` khớp với truy vấn của bạn.

## Chế độ duyệt {#browse-mode}

Khi không cung cấp truy vấn, `search` duyệt các skill phổ biến trên GitHub:

```bash
skillshare search              # Duyệt các skill phổ biến
skillshare search --list       # Liệt kê các skill phổ biến
```

Lệnh này dùng `filename:SKILL.md` làm truy vấn GitHub và sắp xếp kết quả theo số sao, hiển thị các repo skill phổ biến nhất trước.

## Cách hoạt động {#how-it-works}

```
skillshare search [query]
        │
        ▼
GitHub Code Search API (filename:SKILL.md + query)
        │
        ▼
Lấy số sao cho mỗi repo
        │
        ▼
Sắp xếp theo sao (phổ biến nhất trước)
        │
        ▼
Bộ chọn tương tác → Cài đặt skill đã chọn
```

## Chọn những gì sẽ cài đặt {#choosing-what-to-install}

Trong một terminal, kết quả mở trong một bộ chọn với chi tiết của skill được
làm nổi bật bên cạnh danh sách. Chọn nhiều skill để cài đặt chúng cùng nhau; khi không có gì
được chọn, `Enter` cài đặt skill được làm nổi bật. Các phím được liệt kê ở cuối
màn hình.

Khi một kết quả là cả repository hoặc tệp ZIP có nhiều skill, `search` sẽ hỏi tiếp
bạn muốn cài những skill nào. Sau này chọn lại kết quả đó để thêm các skill khác. Các agent
trong đó không được cài; `search` in ra lệnh để thêm chúng.

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--project`, `-p` | Cài đặt vào cấu hình cấp dự án (`.skillshare/`) |
| `--global`, `-g` | Cài đặt vào cấu hình toàn cục (`~/.config/skillshare`) |
| `--hub [URL]` | Tìm từ một chỉ mục hub (mặc định: [skillshare-hub](https://github.com/runkids/skillshare-hub); hoặc URL/đường dẫn tùy chỉnh) |
| `--list`, `-l` | Chỉ liệt kê kết quả, không hỏi cài đặt |
| `--json` | Đầu ra dạng JSON (để viết script) |
| `--limit N`, `-n N` | GitHub trả về 20 kết quả theo mặc định, tối đa 100. Với `--hub`, mọi kết quả đều được trả về nếu bạn không đặt giới hạn. |
| `--help`, `-h` | Hiển thị trợ giúp |

:::tip Tự động phát hiện
Nếu không chỉ định `--project` lẫn `--global`, skillshare tự động phát hiện: nếu `.skillshare/config.yaml` tồn tại trong thư mục hiện tại, nó mặc định chế độ dự án; nếu không, chế độ toàn cục.
:::

## Ví dụ {#examples}

### Duyệt phổ biến {#browse-popular}

```bash
skillshare search              # Duyệt các skill phổ biến (không truy vấn)
```

### Tìm kiếm cơ bản {#basic-search}

```bash
skillshare search pdf           # Tìm kiếm tương tác và cài đặt
skillshare search "code review" # Tìm kiếm nhiều từ
```

### Chế độ liệt kê {#list-mode}

```bash
skillshare search commit --list
```

Đầu ra:
```
  fix            facebook/react/.claude/skills/fix         ★ 242.7k
                 Use when you have lint errors, formatting issues...
  verify         facebook/react/.claude/skills/verify      ★ 242.7k
                 Use when you want to validate changes before committing...
  commit-helper  ...ockroach/.claude/skills/commit-helper  ★ 31.8k
                 Help create git commits and PRs with properly formatted messages...

Found 3 skills

Next
  skillshare install <source>  install one
```

### Đầu ra JSON {#json-output}

```bash
skillshare search react --json --limit 5
```

```json
[
  {
    "Name": "react-patterns",
    "Description": "React and Next.js performance optimization...",
    "Source": "facebook/react/.claude/skills/react-patterns",
    "Stars": 242700,
    "Owner": "facebook",
    "Repo": "react",
    "Path": ".claude/skills/react-patterns"
  }
]
```

### Chế độ dự án {#project-mode}

```bash
skillshare search pdf -p           # Tìm và cài đặt vào dự án
skillshare search react --project  # Tương tự, flag dài
```

Các skill đã cài đặt đi tới `.skillshare/skills/` và cấu hình dự án được cập nhật tự động. Nếu dự án chưa được khởi tạo, skillshare sẽ chạy `init -p` trước.

### Giới hạn kết quả {#limit-results}

```bash
skillshare search frontend -n 5   # Chỉ hiển thị 5 kết quả đầu
```

## Xác thực {#authentication}

GitHub Code Search API yêu cầu xác thực. skillshare tự động phát hiện thông tin xác thực của bạn:

1. **GitHub CLI** (khuyến nghị) — Nếu bạn đã đăng nhập bằng `gh`:
   ```bash
   gh auth login
   ```

2. **Biến môi trường** — Đặt `GITHUB_TOKEN` hoặc `GH_TOKEN`:
   ```bash
   export GITHUB_TOKEN=ghp_your_token_here
   ```

### Tạo một token {#creating-a-token}

Nếu bạn không dùng `gh` CLI:

1. Đi tới [GitHub Settings → Tokens](https://github.com/settings/tokens)
2. Tạo token mới (classic)
3. Không cần scope nào cho repo công khai
4. Đặt token:
   ```bash
   export GITHUB_TOKEN=ghp_your_token_here
   ```

## Cách kết quả được xếp hạng {#how-results-are-ranked}

1. **Tìm kiếm** — GitHub Code Search tìm các file `SKILL.md` khớp với truy vấn của bạn
2. **Lọc** — Loại bỏ các repo fork (trùng lặp)
3. **Lấy sao** — Lấy số sao cho mỗi repo duy nhất
4. **Sắp xếp** — Xếp theo sao (phổ biến nhất trước)
5. **Giới hạn** — Trả về N kết quả đầu

Điều này đảm bảo các skill chất lượng cao, phổ biến xuất hiện trước.

## Hub cộng đồng {#community-hub}

Duyệt và cài đặt các skill do cộng đồng tuyển chọn từ [skillshare-hub](https://github.com/runkids/skillshare-hub):

```bash
skillshare search --hub                # Duyệt mọi skill trong skillshare-hub
skillshare search react --hub          # Tìm "react" trong skillshare-hub
```

Khi `--hub` được dùng mà không có URL, nó mặc định chỉ mục [skillshare-hub](https://github.com/runkids/skillshare-hub) của cộng đồng.

Muốn chia sẻ skill của bạn với cộng đồng? [Mở một PR](https://github.com/runkids/skillshare-hub) để thêm skill của bạn — CI chạy `skillshare audit` trên mọi bài nộp.

## Nhãn hub đã lưu {#saved-hub-labels}

Lưu các hub bằng [`hub add`](./hub.md#hub-add) và tìm theo nhãn thay vì gõ URL đầy đủ:

```bash
# Lưu một hub một lần
skillshare hub add https://internal.corp/hub.json --label team

# Tìm theo nhãn
skillshare search react --hub team

# Đặt làm mặc định cho --hub trần
skillshare hub default team
skillshare search --hub              # Dùng hub "team"
```

Thứ tự phân giải cho `--hub <value>`:
1. URL hoặc đường dẫn (bắt đầu bằng `http`, `/`, `.`, `~`, `file://`, hoặc một URL SSH như `git@…`/`ssh://…`) → dùng trực tiếp
2. Nếu không → tra cứu nhãn từ các hub đã lưu
3. `--hub` trần (không giá trị) → mặc định của cấu hình → dự phòng hub cộng đồng

Xem [`hub`](./hub.md) để quản lý các hub đã lưu.

## Tìm kiếm chỉ mục riêng {#private-index-search}

Tìm từ một chỉ mục hub riêng thay vì GitHub:

```bash
# File cục bộ
skillshare search react --hub ./skillshare-hub.json

# URL HTTP
skillshare search react --hub https://internal.corp/skills/skillshare-hub.json

# URL SSH — clone repo và đọc chỉ mục (hoạt động với host riêng/GHE)
skillshare search react --hub git@github.com:org/skills.git
skillshare search react --hub git@ghe.corp.com:team/skills.git//hubs/team.json

# Duyệt mọi skill (truy vấn rỗng)
skillshare search --hub ./skillshare-hub.json --json

# Cú pháp dấu bằng cũng hoạt động
skillshare search react --hub=./skillshare-hub.json
```

:::note SSH hub sources
Một giá trị `--hub` SSH được phân giải bằng cách clone nông (shallow-clone) repo (dùng SSH agent/khóa của bạn) và đọc file chỉ mục từ đó. Đường dẫn file bên trong repo đến từ hậu tố `//path` — `git@host:org/repo.git//hubs/team.json` — và mặc định là `skillshare-hub.json` tại gốc repo khi bỏ qua. Cả URL dạng scp (`git@host:org/repo.git`) và dạng scheme (`ssh://git@host/org/repo.git`) đều được chấp nhận.

Trong [web dashboard](./ui.md), các source hub SSH phải được [lưu trước](./hub.md#hub-add); máy chủ chỉ clone các hub đã lưu.
:::

Xây dựng một chỉ mục bằng [`hub index`](./hub.md):

```bash
skillshare hub index                           # Tạo skillshare-hub.json
skillshare search --hub ./skillshare-hub.json  # Tìm trong đó
```

:::tip Hub mặc định
`skillshare search --hub` (không có URL) mặc định chỉ mục [skillshare-hub](https://github.com/runkids/skillshare-hub) của cộng đồng, nên bạn không cần gõ URL đầy đủ mỗi lần. Hoặc đặt mặc định riêng của bạn bằng `skillshare hub default <label>`.
:::

Để biết thêm chi tiết, xem [Hướng dẫn chỉ mục Hub](/docs/how-to/sharing/hub-index).

## Mẹo {#tips}

### Tìm skill chính thức {#find-official-skills}

Tìm các tổ chức nổi tiếng:
```bash
skillshare search anthropic    # Skill của Anthropic
skillshare search facebook     # Skill của Meta/Facebook
skillshare search vercel       # Skill của Vercel
```

### Tìm chức năng cụ thể {#find-specific-functionality}

Tìm theo những gì bạn muốn làm:
```bash
skillshare search "pull request"
skillshare search deployment
skillshare search testing
skillshare search database
```

### Tìm kiếm liên tục {#continuous-search}

Khi không tìm thấy gì, hoặc khi bạn nhấn `Esc` trong bộ chọn, bạn được hỏi một từ khóa mới:

```
? Search again (or press Enter to quit): react
```

## Khắc phục sự cố {#troubleshooting}

### "GitHub Code Search API requires authentication"

Chạy `gh auth login` hoặc đặt `GITHUB_TOKEN`. Xem [Xác thực](#authentication).

### "GitHub API rate limit exceeded"

- Người dùng đã xác thực: 30 yêu cầu/phút cho Code Search
- Chờ một phút và thử lại
- Dùng `--limit` để giảm số lần gọi API

### Repo mới không được tìm thấy {#new-repository-not-found}

GitHub lập chỉ mục các repo mới với độ trễ (hàng giờ đến hàng ngày). Nếu repo của bạn không được tìm thấy:
- Cài đặt trực tiếp: `skillshare install owner/repo/path/to/skill`
- Chờ GitHub lập chỉ mục repo

### Kết quả không khớp truy vấn {#results-dont-match-query}

GitHub Code Search khớp nội dung bên trong các file `SKILL.md`. Một skill nhắc đến "vercel" trong mô tả của nó sẽ xuất hiện trong các tìm kiếm vercel, ngay cả khi skill không cụ thể về Vercel.

Dùng `--list` để xem lại kết quả trước khi cài đặt.
