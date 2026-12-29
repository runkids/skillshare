---
sidebar_position: 6
description: Tài liệu tham chiếu cho skillshare move, lệnh di chuyển các skill đã cài đặt hoặc toàn bộ thư mục trong source và mang theo bản ghi cài đặt, xác nhận audit cùng khóa ghim (lock pin) của chúng.
---

# move

Di chuyển các skill đã cài đặt, hoặc toàn bộ thư mục skill, sang một thư mục khác của source. Bản ghi cài đặt di chuyển cùng chúng, vì vậy không có gì bị tải lại.

```bash
skillshare move react-best-practices frontend        # Skill vào frontend/
skillshare move pdf docx office                      # Nhiều skill vào office/
skillshare move frontend archive                     # Toàn bộ thư mục -> archive/frontend/
skillshare move archive/old-skill .                  # Trở về thư mục gốc của source
skillshare move react-best-practices frontend -n     # Xem trước
skillshare move react-best-practices frontend -p     # Chế độ dự án
```

## Khi nào nên dùng

- Sắp xếp một bộ sưu tập phẳng thành các thư mục sau khi bạn đã cài đặt các skill
- Đổi tên một nhóm bằng cách di chuyển thư mục của nó
- Giữ source link, xác nhận audit và khóa ghim (lock pin) của dự án đối với một skill mà bạn sắp xếp lại

Đối với các skill bạn tự tạo bằng `skillshare new`, một lệnh `mv` đơn giản + `sync` cũng dùng được; nếu thư mục cũ trống sau đó, hãy xóa nó trước khi bạn sync, vì `sync` [giữ lại các skill của một thư mục trống](/docs/reference/targets/configuration#empty-source-folders). Các skill đã cài đặt luôn nên đi qua `move`: bản ghi cài đặt của chúng được khóa theo đường dẫn, và `mv` sẽ để nó lại phía sau. Xem [Sắp xếp Skill](/docs/how-to/daily-tasks/organizing-skills#migrating-from-flat-to-folders).

## So với `mv`

Một lệnh `mv` thủ công đổi tên thư mục và không làm gì khác. Lần `sync`, `install`, `uninstall` hoặc **Install missing** tiếp theo sẽ tiếp nhận bản sao đã di chuyển của một skill đã cài đặt và di chuyển bản ghi của nó, các phát hiện audit đã xác nhận và khóa ghim của dự án, miễn là bản sao có cùng tên, các file của nó không thay đổi kể từ khi cài đặt và chỉ có một bản sao như vậy. Cho đến lúc đó `update` không tìm thấy skill. `sync --dry-run` không tiếp nhận bất cứ thứ gì.

Điều `mv` không bao giờ làm, còn `move` thì làm:

- Mang theo khóa ghim của dự án, nhóm trong `config.yaml` và dòng trong `.gitignore`, đồng thời viết lại một dòng `.skillignore` theo nghĩa đen.
- Kiểm tra trước: một tracked repo hoặc một source link được follow, một đích đã tồn tại hoặc nằm bên trong một skill, một xung đột tên target, và một rule lọc target sẽ quyết định khác đi đối với tên phẳng mới.
- Di chuyển một thư mục trọn vẹn hoặc không di chuyển chút nào, và không để lại gì cho một lần `install` sau này phải sửa.

## Cách hoạt động

```mermaid
flowchart TD
    TITLE["skillshare move"]
    S1["1. Phân giải tên thành skill và thư mục"]
    S2["2. Kiểm tra mọi source và đích"]
    S3["3. Đổi tên các thư mục"]
    S4["4. Mang theo các bản ghi"]
    TITLE --> S1 --> S2 --> S3 --> S4
```

Bước 2 kiểm tra mọi thứ trước khi bất cứ thứ gì được đổi tên. Một lần từ chối sẽ dừng skill hoặc thư mục đó một cách trọn vẹn, vì vậy một thư mục không bao giờ bị bỏ lại trong tình trạng di chuyển dở dang. Bước 3 cũng loại bỏ các thư mục mà nó để trống.

Những gì di chuyển cùng một skill hoặc thư mục:

| Mục | Nơi nó nằm |
|------|------------|
| Bản ghi cài đặt | `.metadata.json` |
| Xác nhận audit | `.metadata.json` |
| Dòng `.skillignore` theo nghĩa đen của một skill hoặc thư mục di chuyển (các skill bị vô hiệu hóa) | `.skillignore` |
| Ghim commit (chế độ dự án) | `.skillshare/skills.lock.json` |
| Nhóm skill (chế độ dự án) | `.skillshare/config.yaml` |
| Mục bỏ qua (ignore) (chế độ dự án) | `.skillshare/.gitignore` |

## Đối số

```
skillshare move <skill|folder>... <dest-folder> [options]
```

- Đối số **cuối cùng** là thư mục đích, tương đối so với source skill. `.` là thư mục gốc của source. Cần ít nhất hai đối số.
- Một thư mục giữ tên cơ sở của nó dưới đích: `move frontend archive` tạo ra `archive/frontend/...`. Dấu `/` ở cuối được chấp nhận.
- Một tên được phân giải theo thứ tự này: đường dẫn skill chính xác, đường dẫn thư mục chính xác, tên phẳng (`grp__demo`), rồi đến một tên cơ sở skill duy nhất. Một tên cơ sở khớp với nhiều skill sẽ bị từ chối với `ambiguous_name`; hãy dùng đường dẫn đầy đủ.
- Một skill có các skill lồng nhau bên dưới nó sẽ di chuyển cùng chúng. Một thư mục di chuyển cùng mọi skill bên dưới nó; các thư mục con trống và file không phải skill cũng di chuyển theo.

## Tùy chọn

| Cờ | Mô tả |
|----|-------|
| `--dry-run, -n` | Xem trước mà không thay đổi bất cứ thứ gì |
| `--force, -f` | Chấp nhận xung đột tên target (`name_collision`). Không bao giờ ghi đè một đích, không bao giờ di chuyển nội dung tracked hoặc linked |
| `--json` | Xuất JSON |
| `--project, -p` | Dùng cấu hình cấp dự án trong thư mục hiện tại |
| `--global, -g` | Dùng cấu hình toàn cục (`~/.config/skillshare`) |
| `--help, -h` | Hiển thị trợ giúp |

Không có cờ `--kind`: agent không được hỗ trợ.

## Ví dụ

```text
$ skillshare move react-best-practices pdf frontend
✓ react-best-practices  → frontend/react-best-practices
✓ pdf                   → frontend/pdf

✓ Moved 2 skills

Next
  skillshare sync  rename the links in your targets
```

```text
$ skillshare move frontend archive -n
  frontend  would move to archive/frontend (3 skills)

Dry run — nothing was written
```

## Chạy sync sau đó

`move` không sync. Cho đến khi bạn chạy `skillshare sync`, liên kết cũ trong mỗi target bị treo (dangling), giống như sau `uninstall`. `sync` loại bỏ tên phẳng cũ và tạo tên mới (`react-best-practices` trở thành `frontend__react-best-practices`).

:::tip
`move` chỉ chạm vào source. Hãy chạy `skillshare sync` (hoặc `sync -p`) khi bạn hài lòng với kết quả.
:::

## Các trường hợp từ chối

Mỗi lần từ chối có một mã ổn định. Nó xuất hiện trong đầu ra `--json` (`failed[].code`) và dưới dạng `error_code` trong Web API.

| Mã | Trường hợp |
|----|------------|
| `skill_not_found` | Tên không khớp với skill nào, và không có thư mục nào có skill bên dưới nó |
| `ambiguous_name` | Tên cơ sở khớp với nhiều skill. Hãy dùng đường dẫn đầy đủ |
| `dest_declared` | Chỉ ở chế độ dự án. `config.yaml` của dự án đã khai báo một skill, dù đã cài đặt hay chưa, tại đường dẫn mới, tại một thư mục cha bị thiếu, tại một đường dẫn mà thư mục đã di chuyển sẽ lấp đầy, hoặc bên dưới một skill hay thư mục đã di chuyển được cài đặt. Bạn vẫn có thể di chuyển một skill cục bộ vào một thư mục đã cài đặt có bản ghi khớp. Các bản cập nhật bỏ qua thư mục để bảo toàn phần bổ sung. Hãy chọn thư mục khác, hoặc loại bỏ mục đó nếu dự án không còn cần nó. `--force` không thay đổi điều này. Một mục được chấp nhận khi source và nhánh của nó khớp với bản ghi cài đặt của skill di chuyển tới đường dẫn đó |
| `dest_exists` | `<dest>/<base>` đã tồn tại, dưới dạng một skill hoặc một thư mục. Không bao giờ bị ghi đè hoặc hợp nhất; `--force` không thay đổi điều này |
| `inside_tracked_repo` | Skill nằm dưới một bản checkout tracked repo có tiền tố `_`, nơi `update` kéo dữ liệu vào. Một thư mục là hoặc chứa một bản checkout tracked, ngay cả một bản không có skill riêng, sẽ bị từ chối một cách trọn vẹn |
| `dest_inside_tracked_repo` | Đích nằm bên trong một tracked repo |
| `linked_folder` | Skill hoặc thư mục là, hoặc nằm dưới, một source link được follow ([`follow_source_links`](/docs/reference/targets/configuration#follow_source_links)), hoặc đích nằm dưới một link như vậy. Các symlink khác bên trong một thư mục là các mục thông thường và di chuyển cùng nó |
| `dest_is_skill` | Đích, hoặc một trong các thư mục tổ tiên của nó, tự nó là một skill |
| `invalid_dest` | Không phải đường dẫn thư mục hợp lệ: hãy dùng chữ cái, số, `_` và `-`, và không có đoạn nào bắt đầu bằng `_` |
| `dest_inside_source_folder` | Một thư mục được di chuyển vào chính nó hoặc một trong các thư mục con cháu của nó |
| `duplicate_dest` | Hai tên trở lên trong một lệnh phân giải thành cùng một đích. Không tên nào trong số chúng di chuyển, và `--force` không thay đổi điều này |
| `overlapping_sources` | Một tên bằng hoặc nằm dưới một tên khác, chẳng hạn như `move foo foo/sub archive`. Không tên nào trong số chúng di chuyển |
| `same_folder` | Đã ở trong thư mục đó. Một thao tác không làm gì (no-op), mã thoát 0 |
| `name_collision` | Kiểm tra tên target sau khi áp dụng các rule `.skillignore` mới. Ngay cả hai skill ở yên tại chỗ cũng có thể xung đột nếu một rule ngừng ẩn một skill. `--force` chấp nhận xung đột. Với `flat`, chỉ một skill tới được target. Với `standard` hoặc `prefixed`, sync thử các tên đường dẫn đầy đủ và bỏ qua một skill nếu phương án dự phòng của nó cũng xung đột |
| `ambiguous_record` | Hai bản ghi cài đặt trong `.metadata.json` tuyên bố cùng một đường dẫn bên dưới tên đã di chuyển (một khóa tên cơ sở cũ và một khóa đường dẫn đầy đủ), vì vậy việc di chuyển sẽ làm rơi một bản ghi cùng các xác nhận audit của nó. Hãy loại bỏ bản ghi cũ khỏi `.metadata.json` bằng tay, rồi thử lại |
| `bundle_skill` | Skill, hoặc một skill bên trong thư mục đã di chuyển, thuộc về một plugin bundle đã giải nén. Thay vào đó hãy giải nén plugin lại bằng `skillshare plugin unpack <source> --into <folder>` |

## Bộ lọc target

Các bộ lọc `include` và `exclude` của target không được viết lại. Chúng khớp với tên phẳng (`grp__demo`), không phải tên `demo` cũ. `move` in một cảnh báo khi kết quả lọc của một target khác nhau giữa tên phẳng cũ và mới, theo cả hai chiều. Hãy tự chỉnh sửa `config.yaml` nếu một bộ lọc nên đi theo skill. Xem [Lọc Skill](/docs/how-to/daily-tasks/filtering-skills).

## Đầu ra JSON

```bash
skillshare move demo grp --json
```

```json
{
  "moved": [
    {"name": "demo", "from": "demo", "to": "grp/demo", "record": true, "skills": 1}
  ],
  "failed": [
    {"name": "x", "code": "dest_exists", "error": "..."}
  ],
  "skipped": 0,
  "warnings": [],
  "dry_run": false,
  "duration": "1.2s"
}
```

| Trường | Ý nghĩa |
|--------|---------|
| `moved[].record` | Liệu một bản ghi cài đặt có di chuyển theo hay không |
| `moved[].skills` | `1` đối với một skill, hoặc số skill bên dưới một thư mục |
| `failed[].code` | Một trong các mã từ chối ở trên |

Mã thoát khác không khi `failed` không trống. `--json` hoạt động ở chế độ toàn cục và chế độ dự án.

## Chế độ dự án

```bash
skillshare move react-best-practices frontend -p
skillshare sync -p
```

Ở chế độ dự án, `move` cũng cập nhật các file mô tả skill:

- `.skillshare/skills.lock.json`: ghim commit đi theo skill tới đường dẫn mới của nó
- `.skillshare/config.yaml`: `group` của skill được viết lại thành thư mục mới
- `.skillshare/.gitignore`: mục bỏ qua đi theo skill

Hãy commit các file này cùng nhau, để đồng đội chạy `skillshare install -p` nhận được bố cục mới. Bản sao đã cài đặt của họ di chuyển cùng các chỉnh sửa của họ, và không có gì bị tải xuống trừ khi bạn cũng đã cập nhật skill. Những gì ở lại đường dẫn cũ của nó được liệt kê trong [Skill của Dự án](/docs/understand/project-skills#teammate-moves).

## Dashboard / API

Web API cung cấp cùng thao tác. Nó không sync.

```http
POST /api/resources/batch/move
```

```json
{"names": ["demo"], "dest": "grp", "force": false, "dryRun": false}
```

Phản hồi là `200` với một kết quả cho mỗi tên, ngay cả khi một số tên thất bại. Một kết quả thư mục mang `skills: n`. `same_folder` được báo cáo là một mục thành công với `from` bằng `to` và `error_code` đó, vì không có gì sai. Một yêu cầu sai định dạng là `400` với `error_code` là `invalid_body`, `invalid_dest` hoặc `unsupported_kind` (một `kind` là `agent`).

```json
{
  "results": [
    {"name": "demo", "success": true, "from": "demo", "to": "grp/demo",
     "flatName": "grp__demo", "record": true},
    {"name": "x", "success": false, "error": "grp/x already exists",
     "error_code": "dest_exists"}
  ],
  "summary": {"succeeded": 1, "failed": 1},
  "warnings": [],
  "dryRun": false
}
```

## Xem thêm

- [Sắp xếp Skill](/docs/how-to/daily-tasks/organizing-skills) — Bố cục thư mục và di chuyển từ một source phẳng
- [install](/docs/reference/commands/install) — `--into` cài đặt thẳng vào một thư mục
- [uninstall](/docs/reference/commands/uninstall) — Loại bỏ một skill hoặc nhóm
- [sync](/docs/reference/commands/sync) — Đổi tên các liên kết trong các target của bạn sau một lần di chuyển
- [Skill của Dự án](/docs/understand/project-skills) — Lockfile và cấu hình dự án
