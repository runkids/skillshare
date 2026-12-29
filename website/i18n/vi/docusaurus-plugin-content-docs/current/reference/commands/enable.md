---
sidebar_position: 5
description: Tài liệu tham chiếu cho skillshare enable và disable, hai lệnh bật hoặc tắt skill hay agent theo tên hoặc mẫu thông qua .skillignore mà không xóa chúng, bao gồm cả thư mục nguyên vẹn.
---

# enable / disable

Bật hoặc tắt skill tạm thời mà không xóa chúng.

```bash
skillshare disable draft-*          # Tắt theo mẫu
skillshare enable draft-*           # Bật lại
skillshare disable "frontend/**"    # Tắt mọi skill trong một thư mục
skillshare disable my-skill -p      # Chế độ dự án
```

## Khi nào nên dùng

- Tạm ẩn một skill khỏi sync mà không gỡ cài đặt
- Tắt một skill bản nháp hoặc thử nghiệm trên mọi target
- Bật/tắt skill từ TUI danh sách bằng phím `t`

## Cách hoạt động

`disable` thêm một mẫu vào `.skillignore`; `enable` xóa mẫu đó. Skill đã tắt vẫn ở trong thư mục source nhưng bị loại khỏi `sync` và `collect`.

Một tên skill ám chỉ mọi skill nằm trong thư mục mang tên đó, nên `enable inner` tác động cả `group/inner` lẫn `other/inner`. Một đường dẫn chính xác như `group/inner`, hoặc một tên phẳng như `group__inner`, chỉ ám chỉ riêng skill đó. Với mỗi skill mà tên ám chỉ, `enable` cũng xóa dòng đường dẫn của nó (dòng mà TUI danh sách và dashboard ghi), nên `enable inner` cũng xóa cả `group/inner`; mỗi dòng `✓` hiển thị dòng đã được ghi hoặc đã bị xóa. `disable` ghi tên đúng như đã gõ khi dòng đó khớp với skill; một tên phẳng, mà không dòng nào khớp được, sẽ ghi đường dẫn của skill thay vào đó.

Một tên đồng thời là đường dẫn của một skill ở cấp cao nhất chỉ ám chỉ riêng skill đó. Một dòng không có `/` khớp với tên của nó ở mọi độ sâu, nên khi một skill khác nằm trong thư mục mang tên đó, chẳng hạn `tdd` bên cạnh `matt-pocock/tdd`, `disable tdd` ghi `/tdd`, chỉ khớp cấp cao nhất. `enable tdd` xóa một trong hai dòng đó.

Nếu một tên hoặc đường dẫn skill hay agent không chứa ký tự glob và không khớp với gì cả, `disable` thoát với mã trạng thái 1 trước khi ghi bất kỳ rule nào. Điều này cũng áp dụng cho tên và đường dẫn có tiền tố `!`. `enable` cũng làm như vậy, trừ khi file ignore có một dòng cho tên đó, nên vẫn có thể xóa dòng còn sót lại của một skill đã bị gỡ. `enable` cũng bỏ qua dấu `/` ở cuối tên, trừ khi file ignore có một dòng được viết như vậy.

Glob cho skill và agent (`--kind agent`) vẫn được lưu ngay cả khi không khớp với gì cả, để chúng có thể áp dụng cho các lần cài đặt sau này. Chỉ glob thuần túy mới hiển thị số lượng khớp, với dấu `!` cho trường hợp không khớp nào. `disable --dry-run` liệt kê các đường dẫn mà các glob đó khớp mà không ghi rules. Một rule bắt đầu bằng `!` đưa các tài nguyên khớp trở lại.

```mermaid
flowchart LR
    DIS["skillshare disable my-skill"]
    IGN[".skillignore += my-skill"]
    SYNC["sync bỏ qua my-skill"]
    DIS --> IGN --> SYNC
```

```mermaid
flowchart LR
    EN["skillshare enable my-skill"]
    IGN[".skillignore -= my-skill"]
    SYNC["sync bao gồm my-skill"]
    EN --> IGN --> SYNC
```

:::tip
Sau khi bật hoặc tắt, hãy chạy `skillshare sync` để áp dụng thay đổi lên các target.
:::

## Tùy chọn

| Cờ | Mô tả |
|------|-------------|
| `<name\|pattern>` | Một hoặc nhiều tên skill hoặc mẫu glob (ví dụ: `draft-*`, `frontend/**`) |
| `--project, -p` | Dùng `.skillignore` của dự án (`.skillshare/skills/.skillignore`) |
| `--global, -g` | Dùng `.skillignore` toàn cục (`~/.config/skillshare/.skillignore`) |
| `--dry-run, -n` | Xem trước mà không ghi |
| `--json` | Xuất JSON |
| `--help, -h` | Hiển thị trợ giúp |

Chế độ được tự động phát hiện khi không chỉ định `-p` lẫn `-g` (giống các lệnh khác).

## Đầu ra JSON

`--json` in ra đúng một tài liệu JSON, không có dòng kết quả, gợi ý sync hay
biểu ngữ chạy thử, ở cả chế độ toàn cục và chế độ dự án.

```bash
skillshare disable my-draft --json
```

```json
{
  "results": [
    {"name": "my-draft", "success": true, "disabled": true}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

| Trường | Ý nghĩa |
|-------|---------|
| `results[].name` | Đối số đúng như đã gõ |
| `results[].success` | Đối số đã được áp dụng hoặc đã ở trạng thái được yêu cầu |
| `results[].disabled` | Trạng thái mà đối số để skill lại: `true` sau `disable`, `false` sau `enable`. Với một mẫu, nó mô tả rule đã được ghi, như đầu ra văn bản, chứ không phải từng skill khớp: `disable "!draft-*"` ghi một rule đưa trở lại và báo cáo `false`. Một đối số thất bại báo cáo trạng thái trước đó của nó, ngay cả khi một số skill nó nêu tên đã thay đổi |
| `results[].error` | Lý do đối số thất bại, ví dụ một rule khác giữ nó ở trạng thái trước đó. Khi một tên bao phủ nhiều skill và chỉ một số bị chặn, các skill còn lại vẫn thay đổi, và thông báo bắt đầu bằng `applied to N of M;` tiếp theo là từng đường dẫn bị chặn và lý do của nó |
| `results[].matched` | Với một glob `disable` không có tiền tố `!`, số lượng mà đầu ra văn bản in dưới dạng `(N skills matched)`, hoặc `(N agents matched)` với `--kind agent`. Một glob không khớp với gì cả vẫn giữ dòng của nó và báo cáo `"matched": 0` |
| `summary.updated` | Các đối số có dòng đã được ghi và không thất bại |
| `summary.unchanged` | Các đối số đã ở trạng thái được yêu cầu |
| `summary.failed` | Các đối số thất bại, bao gồm một tên mà các skill khác của nó đã thay đổi |
| `ignore_file` | File ignore đã được ghi. Nó kết thúc bằng `.agentignore` với `--kind agent` |
| `dry_run` | `true` khi dùng `--dry-run` |

Có một kết quả cho mỗi đối số, theo thứ tự đã gõ. Một glob báo cáo số lượng
khớp của nó:

```bash
skillshare disable "draft-*" --json
```

```json
{
  "results": [
    {"name": "draft-*", "success": true, "disabled": true, "matched": 2}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

`--dry-run` không ghi gì và báo cáo những gì lần chạy sẽ làm: cùng các kết quả và
tóm tắt, bao gồm một đối số mà rule khác sẽ chặn. Nó vẫn thoát với mã trạng thái 0
ngay cả khi đó. Một glob cũng liệt kê các đường dẫn nó sẽ chạm tới trong `matches`, cùng danh sách
mà bản xem trước dạng văn bản in ra:

```bash
skillshare disable "draft-*" --dry-run --json
```

```json
{
  "results": [
    {"name": "draft-*", "success": true, "disabled": true, "matched": 2, "matches": ["draft-one", "draft-two"]}
  ],
  "summary": {"updated": 1, "unchanged": 0, "failed": 0},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": true
}
```

Lệnh thoát với mã trạng thái 0 khi mọi đối số thành công hoặc không thay đổi,
và mã trạng thái 1 khi bất kỳ đối số nào thất bại. Một đối số thất bại vẫn in ra
tài liệu, với `error` trên kết quả đó và `failed` được đếm trong tóm tắt:

```json
{
  "results": [
    {"name": "draft-one", "success": false, "disabled": true, "error": "still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it"}
  ],
  "summary": {"updated": 0, "unchanged": 0, "failed": 1},
  "ignore_file": "/home/me/.config/skillshare/skills/.skillignore",
  "dry_run": false
}
```

Một lỗi trước khi bất cứ thứ gì được ghi, chẳng hạn cờ không xác định, không có tên, một
tên không khớp với gì cả, hoặc lỗi tải cấu hình, chỉ in ra
đối tượng lỗi và thoát với mã trạng thái 1:

```bash
$ skillshare disable missing --json
{"error": "no skill matches \"missing\""}
```

## Ví dụ

```bash
# Tắt một skill duy nhất
$ skillshare disable my-draft
✓ my-draft  added to .skillignore

Next
  skillshare sync  apply the change

# Tắt theo mẫu glob
$ skillshare disable "experimental-*"
! experimental-*  added to .skillignore (0 skills matched)

Next
  skillshare sync  apply the change

# Bật lại
$ skillshare enable my-draft
✓ my-draft  removed from .skillignore

Next
  skillshare sync  apply the change

# Xem trước mà không ghi
$ skillshare disable my-skill --dry-run
  my-skill  would be added to ~/.config/skillshare/skills/.skillignore

Dry run — nothing was written

# Bản xem trước cho thấy lần chạy sẽ làm gì: từng dòng nó sẽ xóa,
# bao gồm các dòng đường dẫn, hoặc lý do một skill giữ nguyên trạng thái
$ skillshare enable inner --dry-run
  inner        would be removed from ~/.config/skillshare/skills/.skillignore
  group/inner  would be removed from ~/.config/skillshare/skills/.skillignore

Dry run — nothing was written

# Đã tắt rồi
$ skillshare disable my-draft
! my-draft  already disabled
```

## Khi một rule khác quyết định

`disable` và `enable` ghi hoặc xóa một dòng, nhưng các rule khác vẫn có thể quyết định trạng thái của một skill: một glob như `draft-*`, một rule thư mục như `frontend/`, một rule `!` trong `.skillignore.local`, hoặc `.skillignore` riêng của một tracked repo. Sau khi ghi, skillshare kiểm tra từng skill hoặc agent bạn đã nêu tên theo cách `skillshare list` báo cáo. Nếu một skill vẫn ở trạng thái cũ, một dòng `✗` nêu tên file cần chỉnh sửa và lệnh thoát với mã trạng thái 1:

```bash
$ skillshare enable draft-one

✗ could not enable draft-one: still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it
```

Khi nhiều skill bị chặn, mỗi skill có dòng `✗` riêng. Các thay đổi đã có hiệu lực được giữ lại và hiển thị bằng `✓`, và nhật ký thao tác ghi lại lần chạy là `partial`. Một dòng `disable` đã ghi mà rule `!` ghi đè đối với mọi skill nó nêu tên sẽ bị xóa lại, để file ignore giữ nguyên như cũ.

Một glob được ghi hoặc xóa dưới dạng một dòng duy nhất. Số lượng khớp chỉ dành cho riêng rule đó. Các rule khác có thể ảnh hưởng việc một skill khớp có kết thúc ở trạng thái tắt hay không.

## Tắt cả một thư mục

`disable`/`enable` chấp nhận cùng cú pháp glob như `.skillignore`, nên không có cờ "group" riêng — hãy trỏ một mẫu vào thư mục và mọi skill bên trong sẽ được bật/tắt cùng lúc.

```bash
# Tắt mọi skill dưới frontend/ (mọi độ sâu)
$ skillshare disable "frontend/**"
✓ frontend/**  added to .skillignore (3 skills matched)

Next
  skillshare sync  apply the change

# Bật lại cả thư mục
$ skillshare enable "frontend/**"
✓ frontend/**  removed from .skillignore

Next
  skillshare sync  apply the change
```

:::tip Đặt mẫu trong dấu ngoặc kép
Luôn đặt các mẫu thư mục trong dấu ngoặc kép (`"frontend/**"`) để shell của bạn không mở rộng `*` trước khi skillshare nhìn thấy nó.
:::

`frontend/**` ghi một dòng duy nhất vào `.skillignore` và tiếp tục bao phủ bất cứ thứ gì bạn thêm vào thư mục sau này. `enable` với **cùng** mẫu đó sẽ xóa dòng đó. Để tắt từng skill riêng lẻ thay vào đó, hãy liệt kê chúng theo tên (`skillshare disable a b c`). Xem [cú pháp mẫu .skillignore](/docs/reference/filtering#skillignore) để biết tài liệu tham chiếu glob đầy đủ (`*`, `**`, `?`, `[abc]`, `!negation`, neo `/`, chỉ thư mục `pattern/`).

## Bật/tắt trong TUI

Bạn cũng có thể bật và tắt skill trong TUI `skillshare list`. Thay đổi được ghi vào `.skillignore` ngay lập tức. Nếu một rule khác giữ skill ở trạng thái cũ, dòng đó giữ nguyên như cũ và dòng phím hiển thị cùng thông báo `✗` như CLI. Bật một skill trong TUI hoặc dashboard cũng xóa dòng tên thư mục của nó, dòng mà `skillshare disable <name>` ghi, trừ khi dòng đó cũng khớp với một skill bạn không đang bật.

## .skillignore nằm ở đâu?

| Chế độ | Đường dẫn |
|------|------|
| Toàn cục | `~/.config/skillshare/skills/.skillignore` |
| Dự án | `.skillshare/skills/.skillignore` |

File được tạo tự động ở lần `disable` đầu tiên.

## Hỗ trợ agent

Dùng `--kind agent` để bật hoặc tắt agent. Việc này ghi vào `.agentignore` thay vì `.skillignore`:

```bash
skillshare disable --kind agent draft-reviewer     # Tắt một agent
skillshare enable --kind agent draft-reviewer      # Bật lại một agent
skillshare disable --kind agent "experimental-*"   # Tắt theo mẫu
```

Các dòng `.agentignore` khớp với tên file, bao gồm cả `.md`. Một tên không có `.md` mà phân giải thành một agent có tên file đó sẽ được ghi với `.md` được thêm vào, nên `draft-reviewer` ghi `draft-reviewer.md`. `name` trong frontmatter của một agent ghi đường dẫn của nó thay vào đó, nên `disable --kind agent critic` đối với `rev.md` ghi `rev.md`. Nếu tồn tại một `critic.md` ở cấp cao nhất, `critic` có nghĩa là agent đó; nếu không, nếu một agent khác cũng khai báo `critic` hoặc là một `critic.md` trong thư mục con, `enable` và `disable` thoát với mã trạng thái 1, không thay đổi gì và liệt kê các đường dẫn; hãy dùng một trong các đường dẫn đó, hoặc `critic.md` cho mọi agent có tên file đó.

| Chế độ | Đường dẫn `.agentignore` |
|------|---------------------|
| Toàn cục | `~/.config/skillshare/agents/.agentignore` |
| Dự án | `.skillshare/agents/.agentignore` |

Xem [Agents](/docs/understand/agents) để biết bối cảnh về quản lý agent.

## Xem thêm

- [list](./list.md) — Xem các skill đã tắt và bật/tắt bằng phím `t`
- [Lọc skill](/docs/how-to/daily-tasks/filtering-skills) — Mọi lớp lọc
- [.skillignore](/docs/reference/filtering#skillignore) — Cú pháp mẫu
- [sync](./sync.md) — Áp dụng thay đổi sau khi bật/tắt
- [Agents](/docs/understand/agents) — Khái niệm về agent
