---
sidebar_position: 4
description: Tài liệu tham chiếu cho skillshare list, lệnh liệt kê skill đã cài đặt trong source qua TUI, văn bản chi tiết hoặc JSON, với tìm kiếm, lọc, nhóm thư mục và chế độ xem toàn cục so với dự án.
---

# list

Liệt kê mọi skill đã cài đặt trong thư mục source.

```bash
skillshare list              # TUI tương tác (mặc định trên TTY)
skillshare list --verbose    # Chế độ xem văn bản thuần chi tiết
skillshare list --json       # Đầu ra JSON cho CI/script
```

Với `follow_source_links: true`, các liên kết source cấp một không khả dụng tạo cảnh báo nêu tên liên kết trong khi skill khỏe mạnh vẫn được liệt kê. Với `--json`, các cảnh báo này đi tới stderr và stdout vẫn là JSON hợp lệ.

## Khi nào nên dùng {#when-to-use}

- Xem skill nào đã cài đặt và chúng đến từ đâu
- Tìm kiếm và lọc skill một cách tương tác
- Kiểm tra skill nào là tracked repo so với cục bộ
- Audit bộ sưu tập skill của bạn trước khi dọn dẹp

```text
skillshare list --no-tui

Skills
  _superpowers/skills/
    brainstorming                tracked: _superpowers
    dispatching-parallel-agents  tracked: _superpowers
    systematic-debugging         tracked: _superpowers
    …
  frontend/
    react-components             local
  web/
    accessibility                github.com/addyosmani/web-quality-skills/skills...
    core-web-vitals              github.com/addyosmani/web-quality-skills/skills...
    …
  docx                           github.com/anthropics/skills/skills/docx
  frontend-design                github.com/anthropics/skills/skills/frontend-de...
  pdf                            github.com/anthropics/skills/skills/pdf
  skill-creator                  github.com/anthropics/skills/skills/skill-creator
  skillshare                     github.com/runkids/skillshare/skills/skillshare
  …

Tracked repos
✓ _superpowers  clean · 15 skills

28 skills · 15 tracked, 9 remote, 4 local
  Add -v for sources and install dates
```

`Tracked repos` so sánh từng repo với lần lấy dữ liệu cuối, vì vậy `list` hoạt động ngoại tuyến: `clean` nghĩa là không có thay đổi chưa commit, và `N commits behind` đếm các commit đã lấy về. Chạy [`skillshare check`](./check.md) để hỏi remote.

## TUI tương tác {#interactive-tui}

Trên TTY, `skillshare list` mở chế độ xem tương tác với skill và agent trong hai tab: danh sách ở bên trái, và chi tiết cho mục đã chọn ở bên phải. Từ đó bạn có thể cập nhật, gỡ cài đặt hoặc audit skill, bật hoặc tắt nó (ghi vào `.skillignore` ngay lập tức), và đọc các file của nó. Các phím phổ biến ở cuối màn hình; nhấn `?` để xem tất cả.

- **Lọc thông minh** — nhấn `/` để lọc theo tên, đường dẫn hoặc source. Hỗ trợ cú pháp thẻ để lọc chính xác:

  | Thẻ | Dạng ngắn | Giá trị | Ví dụ |
  |-----|-------|--------|---------|
  | `type:` | `t:` | `tracked`, `remote`, `local`, `github` | `t:tracked` |
  | `group:` | `g:` | bất kỳ tên thư mục nào | `g:security` |
  | `repo:` | `r:` | bất kỳ tên repo nào | `r:team` |
  | `kind:` | `k:` | `skill`, `agent` | `k:agent` |
  | `status:` | `s:` | `enabled`, `disabled` | `s:disabled` |

  Thẻ có thể kết hợp với văn bản tự do (logic AND):
  ```
  t:tracked g:security audit
  ```
  Điều này chỉ hiển thị skill tracked trong nhóm "security" mà tên chứa "audit".

- **Công tắc chỉ thủ công** — nhấn `m` để bật/tắt `disable-model-invocation` trong `SKILL.md` của skill đã chọn. Skill vẫn được cài đặt và bạn vẫn có thể gọi nó theo tên, nhưng mô hình ngừng tự tải nó; bảng chi tiết hiển thị **manual only**. Không giống `t`, điều này chỉnh sửa chính file skill: đối với skill tracked hoặc đã cài đặt, TUI hỏi trước, vì `skillshare update` bỏ qua tracked repo và skill đã cài đặt có thay đổi cục bộ cho đến khi bạn nhấn `m` lần nữa hoặc cập nhật bằng `--force`, lệnh sẽ bỏ chỉnh sửa. Nhấn `m` lần nữa trước khi đóng danh sách sẽ khôi phục file chính xác; nếu bạn đã đóng danh sách, nó chỉ gỡ dòng. `SKILL.md` mà các dòng frontmatter `---` bị thụt lề, không đóng hoặc nằm dưới văn bản khác sẽ không thay đổi, và TUI cho biết lý do. Agent không bị ảnh hưởng. [Dashboard](/docs/reference/commands/ui) hiển thị cùng thẻ **manual only** và có công tắc trong trình chỉnh sửa skill của nó.

Dùng `--no-tui` để bỏ qua TUI và in văn bản thuần thay vào đó:

```bash
skillshare list --no-tui          # Đầu ra văn bản thuần
skillshare list --no-tui | less   # Chuyển tới trình phân trang thủ công
```

## Tìm kiếm và lọc {#search-and-filter}

Lọc skill mà không vào TUI:

```bash
skillshare list react                     # Lọc theo tên/đường dẫn/source
skillshare list --type local              # Chỉ skill cục bộ
skillshare list --type github             # Chỉ skill có source GitHub
skillshare list --status disabled         # Chỉ skill bị tắt qua .skillignore
skillshare list --status enabled --json   # Skill đã bật, dưới dạng JSON
skillshare list react --sort newest       # Sắp xếp theo ngày cài đặt
skillshare list --json | jq '.[].name'   # JSON cho viết script
```

Chế độ xem mặc định (`--status all`) bao gồm các mục được đánh dấu đã tắt. `--status`
kết hợp với mẫu và `--type` bằng ngữ nghĩa AND, hoạt động ở chế độ dự án
và cho `list agents` / `list --all`, và thu hẹp TUI theo cùng cách; dòng trên cùng của nó
khi đó nói, ví dụ, `disabled only`. Bên trong TUI, hãy nhập
`s:disabled` vào bộ lọc thay vào đó.

:::tip Dùng cho AI
Dùng chế độ `--json` khi kiểm tra skill bằng chương trình:
```bash
skillshare list --json | jq '.[] | {name, source, type}'
```
:::

## Đầu ra ví dụ {#example-output}

### Chế độ xem gọn {#compact-view}

Skill tự động được nhóm theo thư mục khi bạn dùng thư mục để sắp xếp chúng:

```
Skills
  frontend/
    react-helper   github.com/user/skills
    vue-helper     github.com/user/skills
  my-skill         local
  commit-commands  github.com/user/skills
  old-draft        local · disabled

Tracked repos
✓ _team-skills  clean · 3 skills, 5 variants

8 skills · 3 tracked, 3 remote, 2 local
  Add -v for sources and install dates
```

Nếu mọi skill đều ở cấp trên cùng (không có thư mục), đầu ra là danh sách phẳng — giống hệt các phiên bản trước.

### Chế độ xem chi tiết {#verbose-view}

```bash
skillshare list --verbose
```

```
Skills
  frontend/
    react-helper
      Source     github.com/user/skills
      Type       github
      Installed  2026-01-15
    vue-helper
      Source     github.com/user/skills
      Type       github
      Installed  2026-01-15
  my-skill
    Source     local
  commit-commands
    Source     github.com/user/skills
    Type       github
    Installed  2026-01-15

Tracked repos
✓ _team-skills  clean · 3 skills, 5 variants
! _other-repo   has changes · 5 skills

12 skills · 8 tracked, 3 remote, 1 local
```

## Toàn cục so với dự án {#global-vs-project}

skillshare hoạt động ở hai cấp. Lệnh `list` hiển thị skill từ cấp đang hoạt động:

```mermaid
flowchart TD
    subgraph GLOBAL["TOÀN CỤC"]
        G_SRC["~/.config/skillshare/skills/"]
        G_CMD["list / list -g"]
        G_CMD --> G_SRC
    end
    subgraph PROJECT["DỰ ÁN"]
        P_SRC[".skillshare/skills/"]
        P_CMD["list -p"]
        P_CMD --> P_SRC
    end
```

| | Toàn cục | Dự án |
|---|---|---|
| **Source** | `~/.config/skillshare/skills/` | `.skillshare/skills/` |
| **Cờ** | `-g` hoặc mặc định | `-p` hoặc tự động phát hiện |
| **Phạm vi** | Mọi dự án trên máy | Một repo duy nhất |
| **Chia sẻ qua** | `push` / `pull` | commit git |

### Tự động phát hiện {#auto-detection}

Khi bạn chạy `skillshare list` không có cờ, skillshare tự động phát hiện chế độ:

```mermaid
flowchart LR
    CMD["skillshare list"] --> CHECK{".skillshare/config.yaml exists?"}
    CHECK -- YES --> PROJ["Chế độ dự án"]
    CHECK -- NO --> GLOB["Chế độ toàn cục"]
```

```bash
cd my-project/            # Có .skillshare/config.yaml
skillshare list           # → Skills · project

cd ~
skillshare list           # → Skills
```

Dùng `-p` hoặc `-g` để ghi đè tự động phát hiện:

```bash
skillshare list -g        # Buộc toàn cục, ngay cả bên trong dự án
skillshare list -p        # Buộc dự án, ngay cả khi không tự động phát hiện
```

## Chế độ dự án {#project-mode}

```bash
skillshare list          # Tự động phát hiện nếu .skillshare/ tồn tại
skillshare list -p       # Chế độ dự án rõ ràng
```

### Đầu ra ví dụ {#example-output-1}

```
Skills · project
  tools/
    pdf     anthropic/skills/pdf
    review  github.com/team/tools
  my-skill  local

3 skills · 2 remote, 1 local
  Add -v for sources and install dates
```

Danh sách dự án dùng cùng định dạng hình ảnh như danh sách toàn cục, với nhãn `· project` trong tiêu đề. Skill được nhóm theo thư mục và phân loại là `local` (tạo cục bộ hoặc cài đặt từ đường dẫn cục bộ) hoặc theo URL source (từ xa).

## Tùy chọn {#options}

| Cờ | Mô tả |
|------|-------------|
| `[pattern]` | Lọc skill theo tên, đường dẫn hoặc source (không phân biệt chữ hoa/thường) |
| `--verbose, -v` | Hiển thị thông tin chi tiết (source, loại, ngày cài đặt) |
| `--json, -j` | Xuất dưới dạng JSON (hữu ích cho CI/script) |
| `--no-tui` | Tắt TUI tương tác, dùng đầu ra văn bản thuần |
| `--type, -t <type>` | Lọc theo loại: `tracked`, `local`, `github` |
| `--status <status>` | Lọc theo trạng thái: `all` (mặc định), `enabled`, `disabled` |
| `--sort, -s <order>` | Thứ tự sắp xếp: `name` (mặc định), `newest`, `oldest` |
| `--project, -p` | Liệt kê skill dự án |
| `--global, -g` | Liệt kê skill toàn cục |
| `--help, -h` | Hiển thị trợ giúp |

## Nhóm thư mục {#directory-grouping}

Khi skill được sắp xếp vào thư mục (qua [`--into`](/docs/reference/commands/install) trong quá trình cài đặt hoặc [`move`](/docs/reference/commands/move) + `sync`), `list` tự động nhóm chúng theo thư mục:

```
  frontend/
    react-helper  github.com/user/skills
    vue-helper    github.com/user/skills
  my-skill        local
```

- Skill dưới cùng thư mục chia sẻ tiêu đề nhóm (ví dụ `frontend/`)
- Trong mỗi nhóm, chỉ tên cơ sở được hiển thị (không phải đường dẫn đầy đủ)
- Skill cấp trên cùng (không có thư mục cha) xuất hiện không nhóm ở cuối
- Nếu **mọi** skill đều ở cấp trên cùng, đầu ra là danh sách phẳng — không có tiêu đề nhóm

Nhóm dựa trên cấu trúc thư mục bên trong thư mục source của bạn, không phải cờ. Để bắt đầu dùng nó, hãy sắp xếp skill bằng `--into`:

```bash
skillshare install owner/repo -s react-patterns --into frontend
skillshare install owner/repo -s vue-patterns --into frontend
```

Để biết thêm chi tiết, xem [Sắp xếp skill bằng thư mục](/docs/how-to/daily-tasks/organizing-skills).

## Hiểu đầu ra {#understanding-the-output}

### Source của skill {#skill-sources}

| Nhãn | Ý nghĩa |
|-------|---------|
| `local` | Tạo cục bộ, không có siêu dữ liệu |
| `./my-skill` | Cài đặt từ đường dẫn cục bộ; tính là `local` |
| `github.com/...` | Cài đặt từ GitHub |
| `tracked: <repo>` | Một phần của tracked repo |
| `[disabled]` | Skill bị loại trừ qua `.skillignore` (xem [enable/disable](./enable.md)) |

### Trạng thái repo {#repository-status}

| Biểu tượng | Ý nghĩa |
|------|---------|
| `✓` | Đã cập nhật, không có thay đổi cục bộ |
| `!` | Có thay đổi chưa commit |
| `!` + cảnh báo | Trạng thái Git không xác định (không thể đọc); dòng cảnh báo nêu tên repo và lỗi |

## Hỗ trợ agent {#agent-support}

`skillshare list agents` lọc chỉ agent, hiển thị file `.md` từ thư mục source của agent (`~/.config/skillshare/agents/` hoặc `.skillshare/agents/`). Agent bên trong thư mục bị `.agentignore` bỏ qua được liệt kê là đã tắt.

```bash
skillshare list agents              # Chỉ liệt kê agent
skillshare list agents --json       # Đầu ra JSON cho agent
skillshare list agents --verbose    # Danh sách agent chi tiết
```

Trong TUI tương tác, agent hiển thị huy hiệu **[A]** để phân biệt chúng với skill. Mọi tính năng TUI (lọc, bảng chi tiết, công tắc bật/tắt) hoạt động theo cùng cách.

Không có đối số `agents`, `list` chỉ hiển thị skill (hành vi mặc định). Xem [Agent](/docs/understand/agents) để biết nền tảng.

## Xem thêm {#see-also}

- [enable / disable](/docs/reference/commands/enable) — Bật/tắt skill mà không gỡ
- [install](/docs/reference/commands/install) — Cài đặt skill
- [uninstall](/docs/reference/commands/uninstall) — Gỡ skill
- [status](/docs/reference/commands/status) — Hiển thị trạng thái sync
- [Agent](/docs/understand/agents) — Khái niệm agent
