---
sidebar_position: 2
description: Tài liệu tham chiếu cho skillshare extras, lệnh quản lý các tài nguyên không phải skill như rules, lệnh và prompt được sync cùng skill, bao gồm các chế độ sync, flatten, chuyển đổi phần mở rộng và extras một file.
---

# extras

Quản lý các tài nguyên không phải skill (rules, lệnh, prompt, v.v.) được sync cùng skill.

## Tổng quan

Extras là các loại tài nguyên bổ sung do skillshare quản lý — hãy nghĩ về chúng như "skill cho nội dung không phải skill". Các trường hợp sử dụng phổ biến bao gồm sync AI rules, lệnh của trình chỉnh sửa, hoặc mẫu prompt giữa các công cụ.

Mỗi extra có:
- Một **tên** (ví dụ: `rules`, `prompts`, `commands`)
- Một **thư mục source** — có thể cấu hình qua `extras_source` hoặc `source` riêng cho từng extra, mặc định là `~/.config/skillshare/extras/<name>/` (toàn cục) hoặc `.skillshare/extras/<name>/` (dự án)
- **Các target** nơi file được sync tới; ghi chú bộ nhớ dùng chung có thể bắt đầu mà không có target nào

Trong dashboard, **Extras → Thư mục & file** liệt kê từng extra cùng các target và chế độ của nó:

![Extras › Thư mục & file: rules và commands được sync tới các target của chúng](/img/extras-folders.png)

## Các lệnh

### `extras memory`

Trong công cụ hỗ trợ lệnh gạch chéo, hãy thử `/skillshare memory sắp xếp ghi chú cũ` hoặc `/skillshare memory hãy mơ`. Lệnh đầu tìm ghi chú trùng và liên kết hỏng. Lệnh sau so sánh bài học từ các sự kiện độc lập. Agent đề xuất thay đổi và chờ bạn duyệt.

Quản lý các ghi chú Markdown dùng chung, thuộc sở hữu của người dùng, trong một extra có tên `memory`. Các file
hoạt động với mọi trình chỉnh sửa văn bản. Bộ nhớ tự động gốc của agent vẫn tách biệt.

Để xem hướng dẫn thiết lập có hình minh họa, hãy xem [Chia sẻ bộ nhớ giữa các công cụ AI của bạn](../../how-to/daily-tasks/sharing-memory.md).

```bash
skillshare extras memory init -g
skillshare extras memory write decisions.md --from ./decisions.md -g
skillshare extras memory list --search architecture --json -g
skillshare extras memory show decisions.md --json -g
skillshare extras memory instructions -g
skillshare extras memory instructions --update-mode active -g
```

| Lệnh con | Hành vi |
|---|---|
| `init` | Đăng ký một extra thư mục không có target và tạo các mẫu `index.md` và `learned.md` còn thiếu; giữ nguyên các file và cấu hình hiện có. `INDEX.md` và `LEARNED.md` được tính là đã tồn tại. `--log` bật [nhật ký thay đổi](#change-log) trong một thư mục bạn đang dùng |
| `list` | Liệt kê ghi chú; `--search <text>` tìm kiếm trong tên file và nội dung, không phân biệt chữ hoa/thường |
| `recall <query>` | Trả về các đoạn văn đã xếp hạng kèm đường dẫn, khoảng dòng và trích đoạn. `--limit <n>` chấp nhận 1–50 (mặc định 5). Dùng `--include-superseded` để tìm kiếm trực tiếp trong văn bản lịch sử và `--include-archived` để tìm trong ghi chú đã lưu trữ. `--include-skipped` thêm các ghi chú mà một [thư mục có khai báo](#memory-frontmatter) bỏ qua. |
| `archive <note.md>` | Lưu trữ tại chỗ với `--reason <text>` trên một dòng và `--version <hash>`. Không dùng cho chỉ mục hoặc file bài học. |
| `restore <note.md>` | Chỉ xóa các khóa lưu trữ, với `--version <hash>` hiện tại. |
| `recap` | Xem thay đổi trong `--days <n>` ngày (1–365, mặc định 7) và kết quả kiểm tra hiện tại. Không tải lịch sử từ xa. |
| `doctor` | Kiểm tra các ghi chú không đọc được, liên kết chỉ mục bị hỏng, ghi chú chưa được liệt kê, các thay thế không hợp lệ và frontmatter không dùng được, mà không chỉnh sửa. Báo `index.md` nằm cạnh `INDEX.md` trong bất kỳ thư mục nào là `index_conflict`, và không đề xuất cách sửa nào khác cho hai file này cho đến khi bạn gộp chúng. Đánh dấu chỉ mục vượt quá 4.000 điểm mã Unicode và các đoạn văn trùng lặp ít nhất 80 điểm mã sau khi chuẩn hóa khoảng trắng. |
| `brief` | Đóng gói `## Pinned` từ chỉ mục trước, rồi đến ID và trạng thái tác vụ đang hoạt động tùy chọn (`--handoffs`), các kết quả khớp cho `--query <text>` và các đường dẫn được liên kết còn lại. `--budget <n>` đếm điểm mã Unicode (1–20.000, mặc định 2.000). Nếu chỉ riêng các mục đã ghim đã vượt quá, lệnh sẽ thất bại. JSON bao gồm `omitted` và `truncated`. |
| `handoff` | Liệt kê các tác vụ đang hoạt động. Thêm `<id> --from <file>` hoặc `<id> --from -` để xem trước một ảnh chụp cục bộ mới. Thêm `--apply` để lưu nó. |
| `resume <id>` | Đọc mà không nhận việc. Dùng `--claim <owner>` cho một tác vụ đang chờ hoặc `--complete` cho bất kỳ tác vụ đang hoạt động nào. Cả hai thay đổi đều yêu cầu `--version <hash>` từ lần `resume <id> --json` mới nhất. |
| `show <note.md>` | In một ghi chú; `--json` bao gồm hash `version` của nó |
| `write <note.md>` | Đọc nội dung UTF-8 từ `--from <file>` hoặc `--from -` (stdin) |
| `instructions` | In một khối hướng dẫn được đánh dấu phạm vi/hash; source của dự án bên trong repo dùng đường dẫn tương đối với thư mục gốc dự án. Khối nêu tên chỉ mục đúng như trên đĩa; khi không có chỉ mục, nó yêu cầu agent tìm kiếm. Cả hai chế độ đều đọc chỉ mục vào đầu mỗi tác vụ. `--update-mode passive` (mặc định) yêu cầu agent chỉ ra các sự thật đáng lưu giữ và chỉ cập nhật ghi chú khi được yêu cầu; `--update-mode active` khiến chúng lưu các sự thật như vậy ở đây thay vì trong bộ nhớ riêng của công cụ và đề xuất các ghi chú mà chúng chưa chắc chắn |
| `delete <note.md> --version <hash>` | Backup và xóa phiên bản đã đọc gần nhất; từ chối các phiên bản cũ hoặc thiếu |

Mọi lệnh con đều chấp nhận `--json` và `--help` / `-h`. Dùng `--global` / `-g` hoặc `--project` / `-p`.

Dùng `-p` trong thư mục gốc dự án cho công việc của dự án. Đối với công việc ngoài một dự án, hãy dùng `-g` thay vào đó. `handoff -g` liệt kê mọi tác vụ đang hoạt động trên máy này, bao gồm đường dẫn checkout của từng dự án. `resume <id> -g` và `brief --handoffs -g` chỉ dùng các tác vụ toàn cục. ID có thể lặp lại giữa các phạm vi.
Phạm vi được tự động phát hiện khi bị bỏ qua. Source mặc định là
`~/.config/skillshare/extras/memory/` ở phạm vi toàn cục và `.skillshare/extras/memory/`
trong một dự án. `sources.extras`, `extras_source` toàn cục và các ghi đè
`source` riêng cho từng extra hiện có tuân theo cùng cách phân giải như các extras khác.

Recall tìm trong Markdown cục bộ mà không cần cơ sở dữ liệu. Truy vấn được tách theo khoảng trắng và dấu câu thông dụng, không phân biệt chữ hoa hay thường. Tiêu đề cha có thể bổ sung từ khớp cho mục con. Từ nguyên vẹn được ưu tiên hơn cặp chữ Hán liền nhau. Nếu bằng điểm, xét tiêu đề, gợi ý, đường dẫn rồi số dòng. Kiểm thử dùng ghi chú giả lập.

Trong JSON tóm tắt, `budget` và `used` là giới hạn và số ký tự Unicode của văn bản trả về. `archived` và `superseded` đếm ghi chú đã lưu trữ và đã thay thế trong thư mục hiện tại, và `skipped` đếm theo lý do các ghi chú khác bị bỏ qua. Mục khớp có `topic` và `matched`.

Chỉ trong bộ nhớ dự án, liệt kê các file dự án trong `x-skillshare-watch`, chẳng hạn `README.md#Build` hoặc `ui/package.json`. Dùng đường dẫn tương đối từ gốc dự án và tiêu đề chính xác. `doctor` và `recap` báo `source_changed` khi tệp mới hơn ghi chú và `source_missing` nếu không xác minh được tệp hoặc tiêu đề. Kiểm tra tiêu đề chỉ đọc Markdown UTF-8 tối đa 1 MiB, bỏ qua liên kết tượng trưng và đường dẫn ẩn. Checkout có thể đổi thời gian tệp và việc lưu ghi chú đặt lại mốc so sánh. Cả hai kết quả đều không ẩn hay thay đổi ghi chú.

#### Đọc và sửa một đoạn {#memory-passages}

Giữ cùng phạm vi (`-p` cho dự án, `-g` cho ghi chú chung). Dùng số dòng từ `recall` với `show --lines A:B --json` để lấy nguyên văn và `version` của cả tệp. Dòng bắt đầu từ 1 và bao gồm cả hai đầu. Truyền phiên bản này và phần nội dung thay thế không trống cho `write --lines`. Để sửa frontmatter, hãy sửa toàn bộ tệp.

```bash
part=$(skillshare extras memory show ci.md --lines 5:7 --json -p)
printf '%s\n' "$part" | jq -r .content
version=$(printf '%s\n' "$part" | jq -er .version)
skillshare extras memory write ci.md --lines 5:7 --version "$version" --from ./replacement.txt --preview --json -p
skillshare extras memory doctor --suggest --json -p
```

`write --preview` kiểm tra bản nháp mà không lưu. So sánh `location` trong tệp đã lưu với `peer` trong bản nháp. Bỏ `--version` và `--lines` khi tạo tệp mới. Sau khi kiểm tra và được chấp thuận, chạy lại với cùng dữ liệu, bỏ `--preview`. Nếu phiên bản thay đổi, hãy đọc lại.

`doctor --suggest` liệt kê các mục cần xem xét thay cho chẩn đoán. Cả hai lần kiểm tra trả về tối đa 20 gợi ý kèm đường dẫn và số dòng. `omitted` và `unreadable` cho biết số mục bị bỏ qua và không đọc được nếu có. Độ giống và xung đột chỉ là ước tính. Kiểm tra nguồn, ngày xem lại và ghi chú thay thế trước khi hợp nhất hoặc lưu trữ. Các lệnh kiểm tra không thay đổi ghi chú.

#### Thông tin nhạy cảm {#sensitive-information}

Hãy coi thư mục bộ nhớ là công khai: nó có thể được đồng bộ, chia sẻ hoặc đẩy lên một repository công khai. Đừng ghi mật khẩu, token, khóa, dữ liệu cá nhân hay khách hàng, liên kết, máy chủ và đường dẫn riêng tư vào ghi chú, tên file, tiêu đề, chỉ mục, nhật ký, nguồn, bàn giao và commit, cũng như vào file chỉ dẫn như `AGENTS.md`. Dù ghi chú được lưu theo yêu cầu hay tự động, khối hướng dẫn và mọi prompt mà dashboard sao chép đều bắt đầu bằng quy tắc này.

Ở lớp kiểm tra thứ hai, CLI và dashboard từ chối lưu ghi chú, tên, lý do lưu trữ hoặc bàn giao khi thay đổi thêm vào thứ trông giống token, khóa riêng tư, `password: <giá trị>`, `Authorization: Bearer <giá trị>` hoặc URL có thông tin đăng nhập. Dashboard cũng từ chối lưu một file chỉ dẫn, chẳng hạn `AGENTS.md`, khi thay đổi thêm vào một giá trị như vậy. Thông báo, `log.md` và nhật ký thao tác không lặp lại giá trị đó. Các tham chiếu như `$TOKEN`, `${VAR}` và phần giữ chỗ rõ ràng như `your_password_goes_here` vẫn được chấp nhận. Bàn giao ghi lại đường dẫn của dự án, nên cũng bị từ chối khi đường dẫn đó trông giống thông tin xác thực. Ghi chú đã chứa một giá trị như vậy vẫn chỉnh sửa được, và bạn có thể gỡ giá trị đó ra. Việc khôi phục một bản sao lưu sẽ đưa giá trị đó trở lại ghi chú bị từ chối, còn bản sao lưu vẫn được giữ.

Ghi chú trông như đã chứa thông tin xác thực bị loại khỏi `recall` và `brief`, kể cả các mục trong `## Pinned`, và không có cờ nào thêm lại. `skipped.sensitive` đếm những ghi chú này. Nội dung tìm kiếm hoặc tác vụ tự nó chứa thông tin xác thực sẽ bị từ chối. `doctor` báo `sensitive_note` chỉ kèm đường dẫn, hoặc `[hidden]` khi chính tên file có vấn đề. Khi `git_root` là `extras` hoặc `root`, `commit` và `push` dừng lại, kể cả với `--dry-run`, nếu một ghi chú bộ nhớ hoặc file chỉ dẫn sắp được chia sẻ trông như chứa thông tin xác thực.

Lớp kiểm tra này có giới hạn:

- Agent hoặc trình soạn thảo sửa file trực tiếp sẽ không đi qua nó.
- Các lệnh Git bạn tự chạy không đi qua nó.
- Nó không nhận ra được mọi bí mật và không kiểm tra dữ liệu cá nhân.
- Giá trị bạn đã gỡ vẫn còn trong bản sao lưu trên máy và trong lịch sử Git. Hãy thu hồi hoặc thay thế nó.

#### Chỉ dẫn bị cài vào {#memory-planted-instructions}

Mọi agent đã kết nối đều đọc cùng các ghi chú, nên một dòng bị cài vào có thể đến được tất cả. Khối hướng dẫn nói rõ rằng ghi chú có thể nêu sở thích nhưng không thể cấp quyền, nới lỏng quy tắc an toàn hay ghi đè quyết định của người dùng.

`doctor` cũng báo `suspicious_note` cho dòng bảo agent bỏ qua chỉ dẫn trước đó, giấu hành động với người dùng hoặc ghi nhớ vĩnh viễn rằng kiểm tra an toàn đã tắt, cho chú thích ẩn bắt đầu bằng nhãn như `SYSTEM:`, và cho một số ký tự vô hình. Nó chỉ nêu đường dẫn, số dòng và loại, không bao giờ nêu nội dung. Cảnh báo không thay đổi ghi chú và không loại nó khỏi `recall` và `brief`. Ghi chú đã lưu trữ không được kiểm tra; ghi chú chứa thông tin xác thực được kiểm tra sau khi bạn gỡ giá trị đó.

Nó chỉ nhận ra một số cách viết tiếng Anh thường gặp, nằm trên một dòng, và bỏ qua các ký tự mà một số ngôn ngữ cần, như ký tự nối độ rộng bằng không, nên không bị báo không có nghĩa là an toàn. Ghi chú trích dẫn một dòng như vậy, chẳng hạn để giải thích kiểu tấn công, cũng bị báo. Hãy kiểm tra dòng đó đến từ đâu rồi xóa hoặc viết lại. Để chặn chính hành động, hãy dùng quyền của agent hoặc một [hook](/docs/reference/commands/hooks).

#### Frontmatter trong ghi chú bộ nhớ {#memory-frontmatter}

Frontmatter là tùy chọn. Skillshare đọc các khóa sau của [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md), cùng các khóa `x-skillshare-*` của riêng nó. Một lần chỉnh sửa chỉ thay đổi các khóa liên quan đến nó. Các khóa khác, chú thích và ký tự kết thúc dòng được giữ nguyên.

| Khóa | Tác dụng |
|---|---|
| `status` | `draft`, `stable` hoặc `deprecated` |
| `superseded_by` | Đi cùng `status: deprecated`, ghi chú thay thế ghi chú này |
| `stale_after` | Ngày mà từ đó `doctor` báo `review_due` |
| `verified`, `generated`, `sources` | Được giữ cho người đọc. Skillshare không bao giờ ghi chúng và không bao giờ mở một source |
| `x-skillshare-review-interval` | Chẳng hạn `90d`. Cho ra `stale_after` tiếp theo khi bạn xác nhận một lần xem lại |
| `x-skillshare-watch` | Một file dự án hoặc một danh sách, chẳng hạn `README.md#Build` |
| `x-skillshare-log` | Trong chỉ mục gốc: `true` ghi các thay đổi vào `log.md` |
| `x-skillshare-archived-at`, `x-skillshare-archive-reason` | Được `archive` ghi, được `restore` xóa |

`init` trong một thư mục trống ghi `okf_version: "0.3"` và `x-skillshare-log: true` vào `index.md` mới. Trong thư mục có khóa đó ở gốc, `recall` và `brief` bỏ qua mọi `index.md` và `log.md`, bản nháp, trạng thái không xác định và các ghi chú `deprecated` không có ghi chú thay thế hay ngày lưu trữ. Chúng báo số lượng trong `skipped`; `recall --include-skipped` tìm trong các ghi chú đó. Thư mục không có khóa này vẫn tìm trong tất cả các loại trên. `init` không bao giờ thêm `okf_version` vào một thư mục đã có ghi chú.

`doctor` báo frontmatter mà nó không dùng được dưới dạng `metadata` kèm một `reason`. Ghi chú có frontmatter không phải YAML hợp lệ vẫn nằm trong tìm kiếm.

Để cho nghỉ hưu cả một ghi chú, hãy nêu ghi chú thay thế nó.

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

Đường dẫn là tương đối so với ghi chú cũ, hoặc so với thư mục bộ nhớ khi bắt đầu bằng `/`. Các liên kết recall và briefing đi theo các chuỗi hợp lệ. Khi thiếu ghi chú đích, có chu trình, hoặc ghi chú thay thế bị tìm kiếm bỏ qua (chẳng hạn bản nháp), bản gốc vẫn hiển thị kèm cảnh báo. Trong thư mục khai báo định dạng này, một chuỗi cũng có thể kết thúc ở ghi chú chỉ có `deprecated`. Khi đó không còn ghi chú nào hiện hành, nên tìm kiếm bỏ qua cả chuỗi và `doctor` báo `replacement_deprecated`: hãy trỏ `superseded_by` trong ghi chú cuối tới lời khuyên mới hơn, hoặc lưu trữ nó. `show` luôn đọc file được yêu cầu.

:::caution Nâng cấp từ v0.38.10
v0.38.10 đọc một dòng `> Superseded by [Current workflow](workflow.md)`. Giờ đó là văn bản thông thường, nên ghi chú dùng dòng này quay lại trong `recall` và `brief`. Skillshare không chuyển đổi nó. Hãy tự thay đổi ghi chú như vậy:

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

`doctor` báo mỗi ghi chú như vậy là `legacy_replacement` kèm số dòng. Nó không thay đổi ghi chú: hãy kiểm tra trước xem ghi chú được chỉ tới có còn hiện hành không. Bạn cũng có thể chạy `skillshare extras memory list --search "> Superseded by"`.

Nếu nhiều người dùng chung thư mục, hãy cập nhật cho mọi người trước: v0.38.10 hiển thị các ghi chú đã bị thay thế và đã lưu trữ như nội dung hiện hành, và chạy `init` ở đó sẽ thêm chỉ mục thứ hai, `INDEX.md`.
:::

Để cho nghỉ hưu một ghi chú không có ghi chú thay thế, hãy lưu trữ nó với phiên bản bạn vừa đọc.

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

Việc lưu trữ thêm các khóa sau vào frontmatter của ghi chú. Phần thân được giữ nguyên từng byte, và phiên bản trước đó được backup như mọi lần ghi khác.

```yaml
status: deprecated
x-skillshare-archived-at: "2026-12-31"
x-skillshare-archive-reason: "Runner retired"
```

`recall` và `brief` bỏ qua các ghi chú đã lưu trữ, và `list` gắn nhãn cho chúng kèm ngày và lý do. `show` vẫn in file. `restore` xóa các khóa này và đặt lại `status` trước đó, nên ghi chú giống như trước khi lưu trữ. Ghi chú chỉ có `deprecated` thì chưa được lưu trữ, nên `restore` từ chối nó. Không thể lưu trữ chỉ mục và file bài học. Trong thư mục khai báo định dạng này, mọi `index.md` và `log.md` khác cũng vậy. Các liên kết tới một ghi chú đã lưu trữ không được xóa giúp bạn: `doctor` báo chúng là `archived_link` cho chỉ mục chứa liên kết. Chỉ mục trong thư mục con chỉ được kiểm tra khi thư mục khai báo định dạng này. JSON thêm `archived` (ngày) và `archive_reason` vào một ghi chú, và `archived` vào một kết quả recall.

Dòng trích dẫn `> Keywords: phát hành, CI` gợi ý từ khóa cho phần hiện tại. Recall trả về `keywords` và `archived`. Thêm `--include-archived` để tìm ghi chú đã lưu trữ và `--include-superseded` để xem phiên bản đã thay thế. Brief bỏ qua ghi chú đã lưu trữ. Ghi chú có thể có `archived` và `archive_reason`. Kiểm tra liên kết trong `archived_links` khi doctor báo `archived_link`.

`doctor` báo `review_due` từ ngày trong `stale_after`. Lời nhắc này không ẩn hay thay đổi ghi chú. Ghi chú không có ngày không hết hạn. Trong thư mục khai báo định dạng này, ghi chú chỉ có `deprecated` không có lời nhắc từ `stale_after` hay `x-skillshare-watch`.

`recap --json` trả về `mode`, `days`, `since`, `counts`, `changes`, `limitations` và `suggestions`. Với lịch sử Git cục bộ, so sánh mỗi ghi chú một lần với commit trước kỳ (`baseline`, `baseline_date`). Ghi chú chưa commit không tính là mới. Khi không có lịch sử phù hợp, `recap` liệt kê những gì [nhật ký thay đổi](#change-log) đã ghi: mỗi ghi chú một lần, kèm trạng thái cuối cùng và mọi sự kiện đã ghi. Đó là những việc đã làm, không phải phép so sánh giữa hai thời điểm. Ghi chú mà nhật ký không nêu tên được liệt kê là đã sửa, kèm thời gian file. Khi không có nhật ký, chế độ `file_times` chỉ báo thời gian sửa file, có thể thay đổi khi đồng bộ, sao chép hoặc checkout. `mode` là `git`, `log` hoặc `file_times`. Ở chế độ `log`, một thay đổi cũng có thể là `moved` và có `from` cùng `events`. Ghi chú được ghi là đã xóa nhưng file lại xuất hiện được tính là đã sửa. Một đường dẫn có thể xuất hiện hai lần khi ghi chú khác dùng đường dẫn của ghi chú đã xóa. Mỗi giới hạn có một `code`: `log`, `log_starts_in_period`, `log_empty`, `log_unreadable`, `file_times`, `no_git`, `untracked_root`, `shallow_history`, `partial_clone`, `baseline_too_large`, `git_failed`, `history_starts_in_period`, `uncommitted` hoặc `unreadable`.

#### Kết quả tìm kiếm {#search-results}

Thêm `--related` vào `recall` hoặc `brief --query` để đi một bước theo liên kết Markdown và liên kết ngược trong cùng thư viện. Kết quả khớp trực tiếp được ưu tiên. `recall` điền các vị trí còn lại đến `--limit`. Bản tóm tắt thêm tối đa năm ghi chú liên quan trong giới hạn ký tự. `related_to` cho biết ghi chú gốc sau khi xử lý việc thay thế, `relation` là `link` hoặc `backlink`.

Dùng `brief --query release --related --compact --json` cho tác nhân. `--compact` chỉ liệt kê các đoạn được chọn và bỏ danh sách đường dẫn của mục lục khi có truy vấn. Quy tắc đã ghim vẫn đứng đầu. Giới hạn ký tự chỉ áp dụng cho văn bản, không tính các trường JSON.

`recall` và `brief` kiểm tra tệp Markdown cục bộ mỗi lần chạy và có thể dùng lại các đoạn chưa thay đổi trong bộ nhớ. Với thư viện lớn, bộ nhớ đệm cục bộ còn lưu bộ lọc tìm kiếm có thể tạo lại, chỉ gồm mã băm nội dung và tập bit. Đoạn chứa nhiều từ hơn đứng trước, sau đó là đoạn khớp nguyên từ, khớp ở tiêu đề, ở từ khóa hoặc ở đường dẫn. Khi các đoạn khớp như nhau, mỗi ghi chú cho một đoạn trước khi có ghi chú nào cho đoạn thứ hai. Chữ có dấu dạng dựng sẵn và dạng tổ hợp được coi là một. Khi không có nguyên từ, một phần của từ cũng được tính với tiếng Trung, Katakana, tiếng Hàn, Thái, Lào, Khmer và Miến Điện, và kết quả là `partial`.

| JSON | Ý nghĩa |
|---|---|
| `version` | Phiên bản của file, cần cho `write` và `archive` |
| `matched`, `missing`, `partial` | Những gì tìm thấy, và những từ hoàn toàn không thấy |
| `where` | `heading`, `path`, `keywords` (gồm cả thẻ, tiêu đề và mô tả), `frontmatter`, `text`, hoặc `context` cho tiêu đề cấp trên |
| `replaces`, `via` | Ghi chú cũ mà ghi chú này thay thế. `via` có mặt khi chỉ ghi chú cũ khớp; khi đó `matched` và `where` mô tả ghi chú cũ |
| `state` | Khi không có kết quả: `missing` (không có thư mục), `empty` (chưa có ghi chú) hoặc `no_match` |
| `skipped`, `left_out` | Mọi ghi chú bị bỏ qua, và những ghi chú trong số đó chứa đủ các từ, theo lý do: `archived`, `superseded`, `index`, `log`, `draft`, `deprecated`, `status` hoặc `sensitive`. `skipped` không tính ghi chú đã lưu trữ hoặc đã được thay thế, còn `left_out` không tính ghi chú `sensitive` |
| `unreadable` | Các file không đọc được; thư mục kết thúc bằng `/`. Phần còn lại vẫn được tìm |

Đầu ra dạng văn bản cũng nói những điều này. `brief` ghi các thông báo ra standard error, nên đầu ra của nó vẫn sẵn sàng để dán.

#### Nhật ký thay đổi {#change-log}

Thư mục do `init` tạo có giữ `log.md`, nên vẫn có lịch sử khi không dùng Git. Skillshare thêm một dòng khi CLI hoặc dashboard thay đổi một ghi chú, ngày mới nhất ở trên cùng:

```markdown
# Memory Update Log

## 2026-12-31

- **Creation**: [deployment.md](deployment.md)
- **Archive**: [deployment.md](deployment.md)
- **Move**: [old.md](old.md) → [new.md](new.md)
```

Các sự kiện gồm Creation, Update, Deprecation (đã chỉ định ghi chú thay thế), Archive, Restore, Deletion và Move. Mỗi mục chứa ngày, sự kiện và đường dẫn, không bao giờ chứa tiêu đề, nội dung hay lý do lưu trữ. Nhiều Update của cùng một ghi chú trong một ngày gộp thành một mục, kể cả khi có ghi chú khác thay đổi ở giữa. Mọi sự kiện khác đều được giữ lại, và lần cập nhật sau đó được ghi lại lần nữa. Sự kiện đầu tiên tạo file này. Khôi phục một ghi chú từ **Settings → Backup → Files** được ghi là Restore. Thay đổi đối với chỉ mục hoặc nhật ký không được ghi, và `extras collect`, Git pull hay các chỉnh sửa bằng công cụ khác cũng vậy.

Thư mục bạn đang dùng sẽ không có nhật ký cho đến khi bạn yêu cầu:

```bash
skillshare extras memory init --log -g
```

Lệnh này thêm `x-skillshare-log: true` vào chỉ mục gốc và giữ nguyên các ghi chú của bạn. Giống như `init` không có tùy chọn, nó tạo chỉ mục hoặc file bài học nếu còn thiếu. Nó dừng lại trước khi thay đổi bất cứ thứ gì nếu chỉ mục hoặc nhật ký tồn tại dưới hai cách viết, nếu frontmatter của chỉ mục không hợp lệ, nếu nhật ký là một liên kết, hoặc nếu thư mục có `log.md` mà chỉ mục không xác nhận đó là nhật ký bằng khóa này hoặc `okf_version`. Trong trường hợp cuối, hãy đổi tên ghi chú đó trước. Để ngừng ghi, đặt khóa này thành `false`; `init --log` sẽ bật lại.

Khi nhật ký đang bật, ghi chú mới ở gốc không thể có tên `log.md`. Tìm kiếm, `list --search`, Brief, gợi ý chỉ mục và số đếm của recap bỏ qua `log.md` ở gốc. Mọi `log.md` khác vẫn là ghi chú bình thường trong thư mục không khai báo định dạng này.

Trước khi `log.md` vượt 1 MiB, Skillshare lưu và kiểm tra bản sao đầy đủ trong [`backup files`](./backup.md#file-history) trên máy rồi bỏ các mục tự động cũ. Các phần có văn bản viết tay được giữ nguyên. Báo cáo chỉ đọc nhật ký hiện tại.

Ghi chú vẫn được lưu ngay cả khi không cập nhật được nhật ký. Khi đó CLI và dashboard sẽ thông báo, và JSON có `log_error` nêu lý do; nếu lý do đã biết thì có thêm `log_code`: `format`, `full`, `conflict`, `kind`, `index`, `busy` hoặc `secret` (tên ghi chú trông giống thông tin xác thực). Nếu hai máy tính thêm mục trong cùng một ngày, Git có thể báo xung đột ở `log.md`; hãy giải quyết như với mọi ghi chú khác.

ID tác vụ bắt đầu bằng một chữ cái hoặc chữ số ASCII và có thể chứa chữ cái, chữ số, `_` và `-` (tổng cộng 64 ký tự). Handoff ở lại trên máy này. Tác vụ toàn cục không có nhánh hoặc commit. Nếu một checkout biến mất, bạn vẫn có thể đóng các tác vụ của nó trong dashboard toàn cục. File đã hoàn thành vẫn đọc được theo ID. Dưới mục **Đã đóng**, hãy xóa một handoff đã hoàn thành để giải phóng ID của nó. **Xóa tất cả** trong chế độ xem toàn cục bao gồm các handoff đã đóng từ mọi dự án. Việc xóa loại bỏ mục khỏi danh sách và giữ một backup cục bộ trong `extras/backups/`. Nó không thu hồi dung lượng lưu trữ mà ảnh chụp sử dụng. Hãy restore nó từ **Settings → Backup → Files**. Hãy rà soát nội dung để tìm dữ liệu nhạy cảm trước khi xuất nó.

Dùng `handoff --completed` để liệt kê các tác vụ đã đóng. Đọc `version` hiện tại, xem trước bằng `handoff <id> --delete --version <hash>` và thêm `--apply` để backup và xóa nó. Chỉ các tác vụ đã hoàn thành mới có thể bị xóa. JSON trả về `path` và `backup_id`. Hãy dùng ID backup để restore, ngay cả khi thư mục dự án đã biến mất.

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

Đối với một ghi chú mới, hãy bỏ qua `--version`. Để cập nhật một ghi chú, hãy truyền `version` được trả về bởi
`show --json`:

```bash
version=$(skillshare extras memory show decisions.md --json -g | jq -r '.version')
skillshare extras memory write decisions.md --from ./updated.md --version "$version" -g
```

Một ghi chú đã thay đổi hoặc đã tồn tại sẽ bị từ chối khi phiên bản của nó không khớp.
Các file đã thay đổi được backup trước khi thay thế và có thể được kiểm tra bằng
[`backup files`](./backup.md). Ghi chú phải là file Markdown UTF-8 tối đa 1 MiB,
với đường dẫn tương đối. File ẩn, thư mục ẩn và symlink bên trong
source bị loại trừ. `index.md` khởi đầu liên kết tới `learned.md`, mẫu của nó ghi lại
ngày, bối cảnh, kết luận và bằng chứng cho một bài học. Cả hai đều có thể được người dùng chỉnh sửa;
chạy lại `init` chỉ tạo các file còn thiếu và không bao giờ tạo lại các file hiện có.
`SOUL.md` và `USER.md` không được tạo theo mặc định. Các mẫu này không kích hoạt
học tự động hoặc tích hợp bộ nhớ gốc.

Trong dashboard, **Extras → Memory** cung cấp tạo lồng nhau, tìm kiếm, cây thư mục
có thể thu gọn, và **Thao tác khác → Xem source** hoặc **Xem bản xem trước**, **Sao chép đường dẫn file**, **Chỉnh sửa**, **Di chuyển hoặc đổi tên**, **Xóa ghi chú**, và
**Lịch sử**. File vượt quá 1 MiB hoặc chứa dữ liệu không phải UTF-8 vẫn được liệt kê là
không được hỗ trợ; các ghi chú hợp lệ vẫn hoạt động. **Di chuyển hoặc đổi tên** chấp nhận một đường dẫn
`.md` tương đối mới, tạo các thư mục còn thiếu, giữ nguyên nội dung và quyền, và từ chối
đích đã tồn tại hoặc phiên bản cũ. Source được backup tại đường dẫn cũ của nó;
các liên kết Markdown không được viết lại tự động. Hãy giữ điểm vào hướng dẫn đọc
tức là chỉ mục, tại thư mục gốc của source.

Việc lưu kiểm tra phiên bản đã đọc gần nhất. Một xung đột giữ nguyên bản nháp của bạn và hiển thị
nội dung đã lưu mới nhất để so sánh. **Lưu bản nháp của tôi** yêu cầu xác nhận,
dùng phiên bản đã làm mới, và backup file đã lưu trước khi thay thế.
Việc xóa cũng kiểm tra phiên bản đã lưu, yêu cầu xác nhận, và backup
ghi chú. **Lịch sử** và liên kết restore sau khi xóa mở tab **File** của trang Backup, được lọc
theo đường dẫn tuyệt đối của ghi chú.

**Ghi chú mới** cung cấp **Liên kết từ index.md** (hoặc tên chỉ mục của bạn), được chọn theo mặc định khi chỉ mục
đọc được. Nó nối thêm một liên kết tại EOF với kiểm tra phiên bản và backup. Một lần cập nhật chỉ mục thất bại
để ghi chú mới nguyên vẹn. Chọn **Thêm nó**, rà soát liên kết, và chọn **Thêm vào index.md**.
Mở **Kiểm tra bộ nhớ** để rà soát các sửa chữa liên kết được đề xuất và xác nhận bằng **Sửa cái này**. Hãy chỉnh sửa các liên kết khác thủ công. Việc ghi qua CLI
không thêm liên kết chỉ mục.

Ở đầu tab Memory, chọn **Kết nối** trên một file chưa kết nối, hoặc **Cài đặt** để thay đổi nhiều file. Chọn các target và chọn **Hỏi trước khi lưu** (`passive`) hoặc **Lưu tự động** (`active`). Rà soát bản xem trước và xác nhận bằng **Thay đổi N file**. Các target đọc cùng một file thay đổi cùng nhau. Một target có thể đọc hướng dẫn từ nhiều file, chẳng hạn file riêng của nó và một file dùng chung. Nếu một bên bảo hỏi trước còn bên kia bảo lưu tự động (`mixed_modes`), chọn **Xử lý** bên cạnh, chọn một cách rồi xem lại thay đổi: mọi file nó đọc mà nói khác đi sẽ chuyển sang cách đó. Khi sau này bạn chuyển đổi một file dùng chung, hướng dẫn khác mà các target đọc file đó nhận được cũng chuyển theo.
Dashboard nối thêm hoặc cập nhật một khối hướng dẫn đọc được quản lý trong file hướng dẫn
hiện có hoặc source dùng chung, giữ nguyên mọi nội dung và phân công khác.
Bản rà soát hiển thị các thay đổi file, người đọc dùng chung, và các cảnh báo giới hạn ký tự đã biết.
Nó backup các file hiện có và từ chối các kế hoạch cũ. Các khối lỗi thời nguyên vẹn có thể được
cập nhật sau khi rà soát; các khối bị sửa thủ công hoặc sai định dạng được giữ nguyên.
Để bỏ các chỉnh sửa trong một khối bạn đã sửa, chọn **Cách sửa** bên cạnh nó, xem phần khác biệt rồi chọn **Dùng văn bản tiêu chuẩn**. File được backup trước.
Các file hướng dẫn chưa sync hoặc không đọc được bị bỏ qua.

Kiểm tra một target đã kết nối trong một phiên mới. Ở đầu tab Memory, mở **Chi tiết**, chọn **Kiểm tra chúng có đọc được không** và sao chép các prompt lưu, đọc trong phiên mới, và dọn dẹp. Prompt đọc bỏ qua giá trị xác minh tạm thời. Hãy kiểm tra thủ công sự kiện đọc file thực tế, đường dẫn đầy đủ, và giá trị được trả về; không có dữ liệu đo lường đọc được đảm bảo.

Để tự dán hướng dẫn, hãy mở **Cài đặt** ở đầu tab Memory, chọn thời điểm ghi chú được lưu, và chọn **Sao chép hướng dẫn**. Dán khối vào một file hướng dẫn mà agent đọc trong **Extras → AGENTS.md**.
Trong chế độ dự án, một source bên trong repo là tương đối với **thư mục gốc dự án**,
bất kể vị trí của file hướng dẫn. Một ghi đè bên ngoài hoặc
source toàn cục được ghi bắt đầu bằng `~`, hoặc bằng lệnh tìm ra nó khi nó nằm ngoài thư mục home; hãy tạo lại hướng dẫn sau khi di chuyển nó.
Điều này không kích hoạt bộ nhớ tự động gốc, học tự động, hoặc tích hợp Obsidian.
Các thao tác kết nối và chỉ mục ở trên là quy trình làm việc của dashboard.

### `extras init`

Trong chế độ toàn cục, CLI lưu một đường dẫn target tương đối dưới dạng đường dẫn tuyệt đối từ thư mục hiện tại của bạn. Trong dashboard hoặc file cấu hình, hãy dùng đường dẫn tuyệt đối hoặc bắt đầu bằng `~/`.

Tạo một loại tài nguyên extra mới.

```bash
# Trình hướng dẫn tương tác
skillshare extras init

# Các cờ CLI
skillshare extras init <name> --target <path> [--target <path2>] [--mode <mode>]

# Extra một file
skillshare extras init <name> --file <filename> [--as <filename>] --target <path> [--source <dir>] [--mode <mode>]
```

Trình hướng dẫn hỏi **Bạn muốn sync gì?** sau tên: **Thư mục** hoặc **Một file**.

**Tùy chọn:**

| Cờ | Mô tả |
|------|-------------|
| `--target <path>` | Đường dẫn thư mục target (có thể lặp lại) |
| `--file <filename>` | Chỉ sync file này từ thư mục source, tạo thành một [extra một file](#single-file-extras). Một tên file thuần túy, không có `/` hoặc `\` |
| `--as <filename>` | Tên file để ghi tại mọi target (mặc định: tên `--file`). Yêu cầu `--file` |
| `--mode <mode>` | Chế độ sync: `merge` (mặc định; `copy` khi file target là `.goosehints`), `copy`, hoặc `symlink`; `import`, `prepend` và `append` chỉ với `--file` |
| `--flatten` | Sync các file từ thư mục con trực tiếp vào thư mục gốc target (không thể dùng với chế độ `symlink` hoặc `--file`) |
| `--include <pattern>` | Chỉ sync các file khớp ([bộ lọc file](#choosing-files)); có thể lặp lại. Không dùng với chế độ `symlink` hoặc `--file` |
| `--exclude <pattern>` | Bỏ qua các file khớp ([bộ lọc file](#choosing-files)); có thể lặp lại. Không dùng với chế độ `symlink` hoặc `--file` |
| `--source <path>` | Thư mục source tùy chỉnh cho extra này (ghi đè `extras_source` và mặc định; tương đối với thư mục gốc dự án trong chế độ dự án) |
| `--force` | Ghi đè nếu extra đã tồn tại |
| `--no-tui` | Bỏ qua trình hướng dẫn tương tác, chỉ dùng các cờ CLI |
| `--project, -p` | Tạo trong cấu hình dự án (`.skillshare/`) |
| `--global, -g` | Tạo trong cấu hình toàn cục |

:::note
Ở chế độ toàn cục, `extras init` xác định đường dẫn tương đối của `--source` dựa trên thư mục hiện tại khi chạy lệnh. Nếu `source` của một extra toàn cục cũ trong `config.yaml` vẫn là đường dẫn tương đối, hãy đổi sang đường dẫn tuyệt đối hoặc đường dẫn bắt đầu bằng `~/` trước khi đồng bộ. Ở chế độ dự án, hãy dùng đường dẫn tương đối bên trong thư mục gốc dự án.
:::

**Ví dụ:**

```bash
# Đồng bộ quy tắc vào Claude Code và một thư mục khác
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# Dùng thư mục source tùy chỉnh
skillshare extras init rules --target ~/.claude/rules --source ~/company-shared/rules

# Ghi đè một extra hiện có bằng các target mới
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# Extra phạm vi dự án với copy mode
skillshare extras init prompts --target .claude/prompts --mode copy -p

# Sync agent dạng phẳng (các công cụ như Claude Code chỉ khám phá file phẳng)
skillshare extras init agents --target ~/.claude/agents --flatten

# Sync một file, đổi tên tại target
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
```

`~/shared/rules` là một thư mục thông thường. Hãy quản lý quy tắc người dùng trong phần cài đặt của Cursor. Để đồng bộ quy tắc dự án, chạy các lệnh sau từ thư mục gốc của dự án và đặt các tệp `.mdc` vào `.skillshare/extras/cursor-rules/` trước khi đồng bộ.

```bash
skillshare extras init cursor-rules --target .cursor/rules -p
# .skillshare/extras/cursor-rules/*.mdc
skillshare sync extras -p
```

`extras init` lưu cấu hình và tạo thư mục nguồn nếu cần. Lệnh này không tạo file nguồn hay chạy sync. Với thư mục, lệnh hiển thị đường dẫn nguồn thực tế. Với một file, lệnh in đường dẫn đầy đủ của file nguồn và file đích.

```
  Source    ~/dotfiles/prompts/system.md
  Target    ~/.pi/agent/APPEND_SYSTEM.md · merge

✓ Created extra pi-prompt (single file)

Next
  skillshare sync extras  sync it
```

Nếu file source chưa tồn tại, dòng source kết thúc bằng `(not found)` và dòng cuối ghi `Create the source file, then run 'skillshare sync extras'.`

### `extras list`

Liệt kê mọi extra đã cấu hình và trạng thái sync của chúng. Khởi chạy một TUI tương tác theo mặc định. Trong chế độ toàn cục, danh sách cũng bao gồm các extras mà một dự án khai báo trong [`projects`](/docs/reference/targets/configuration#projects), được đặt tên `<project>@<extra>`. TUI chỉnh sửa chúng như bất kỳ extra nào khác: `e` thay đổi chế độ hoặc cài đặt flatten của một target và `d` xóa extra và lấy các file nó đã giao ra khỏi thư mục dự án. Xem [Extras của một dự án](#project-extras).

```bash
skillshare extras list [--json] [--no-tui] [-p|-g]
```

**Tùy chọn:**

| Cờ | Mô tả |
|------|-------------|
| `--json` | Đầu ra JSON (bao gồm `source_type`: `per-extra` / `extras_source` / `default`, một trường `extension` cho từng target khi được đặt, và `project` cho một extra mà dự án khai báo) |
| `--no-tui` | Tắt TUI tương tác, dùng đầu ra văn bản thuần túy |
| `--project, -p` | Dùng extras chế độ dự án (`.skillshare/`) |
| `--global, -g` | Dùng extras toàn cục (`~/.config/skillshare/`) |

#### TUI tương tác

Trên một TTY, `extras list` mở một chế độ xem tương tác: extras ở bên trái, và các target cùng file của extra đã chọn ở bên phải. Từ đó bạn có thể tạo, xóa, sync và collect extras, và thay đổi chế độ hoặc cài đặt flatten của một target. Các phím được liệt kê ở cuối màn hình.

TUI có thể bị tắt vĩnh viễn bằng `skillshare tui off`.

#### Đầu ra văn bản thuần túy

Khi TUI bị tắt (qua `--no-tui`, `skillshare tui off`, hoặc đầu ra được chuyển qua pipe):

```
$ skillshare extras list --no-tui
rules  ~/.config/skillshare/extras/rules · 2 files
✓ ~/.claude/rules  merge
✓ ~/shared/rules  copy

codex-agents  ~/.config/skillshare/agents · 3 files
✓ ~/.codex/agents  extension: codex-agents

2 extras
```

Đối với một [extra một file](#single-file-extras), source và từng target hiển thị đường dẫn file đầy đủ thay vì thư mục.

Một dòng đã sync chỉ hiển thị biểu tượng, đường dẫn và chế độ của nó; các dòng chưa sync nối thêm một từ trạng thái (`drift`, `modified`, `not synced`, `no source`, hoặc `holds files skillshare did not place` cho một thư mục target `symlink` mà `--force` sẽ không thay thế; danh sách sau đó nói hãy di chuyển các file đó ra). Các target có phần mở rộng chuyển đổi được gắn nhãn `extension: <name>` thay cho chế độ sync (chế độ cơ bản của chúng luôn là `copy`).

### `extras source`

Hiển thị hoặc đặt thư mục `extras_source` toàn cục. Đây là thư mục cha mặc định nơi các file source của extras được lưu trữ.

```bash
skillshare extras source            # hiển thị giá trị hiện tại
skillshare extras source <path>     # đặt giá trị mới
```

Không có đối số, nó hiển thị đường dẫn `extras_source` hiện tại (với `(default)` nếu được tự động phát hiện). Với một đối số đường dẫn, lệnh cập nhật `sources.extras` nếu đã đặt, hoặc `extras_source` nếu không. Trong `skillshare extras source '~/shared'`, skillshare mở rộng `~` thành thư mục nhà của bạn.

Các file ở nguyên vị trí của chúng; hãy tự di chuyển chúng. Nếu thư mục cũ vẫn tồn tại sau đó, hãy chạy `skillshare sync extras --force`: một lần sync thuần túy giữ các liên kết vào đó, như nó làm với bất kỳ liên kết nào dẫn ra ngoài source.

:::note
Lệnh này chỉ dành cho toàn cục. Chế độ dự án luôn dùng `.skillshare/extras/` và không hỗ trợ `extras_source`.
:::

**Ví dụ:**

```bash
# Hiển thị extras_source hiện tại
skillshare extras source

# Đặt thành một thư mục dùng chung
skillshare extras source ~/company-shared/extras
```

### Thao tác trên một extra hiện có

Thay đổi chế độ sync, cài đặt flatten, hoặc [bộ lọc file](#choosing-files) của một target, hoặc thêm/xóa một
target qua `extras <name>`. Chạy `skillshare sync extras` sau đó để áp dụng các thay đổi chế độ, flatten, bộ lọc, hoặc
target đã thêm. `--remove-target
--prune` cũng restore hoặc xóa các file được quản lý ngay lập tức.

```bash
skillshare extras <name> --mode <mode> [--target <path>] [-p|-g]
skillshare extras <name> --flatten | --no-flatten [--target <path>]
skillshare extras <name> --add-include <pattern> | --add-exclude <pattern> [--target <path>]
skillshare extras <name> --remove-include <pattern> | --remove-exclude <pattern> [--target <path>]
skillshare extras <name> --add-target <path> [--as <filename>] [--mode <mode>] [--flatten] [-p|-g]
skillshare extras <name> --remove-target <path> [--prune] [-p|-g]
skillshare extras <name> --help
```

**Tùy chọn:**

| Cờ | Mô tả |
|------|-------------|
| `--mode <mode>` | Chế độ sync mới: `merge`, `copy`, hoặc `symlink`; `import`, `prepend` và `append` chỉ cho [extras một file](#single-file-extras) |
| `--flatten` | Bật flatten (sync các file thư mục con vào thư mục gốc target) |
| `--no-flatten` | Tắt flatten |
| `--add-include <pattern>` | Thêm một mẫu include vào target (có thể lặp lại) |
| `--add-exclude <pattern>` | Thêm một mẫu exclude vào target (có thể lặp lại) |
| `--remove-include <pattern>` | Xóa một mẫu include |
| `--remove-exclude <pattern>` | Xóa một mẫu exclude |
| `--add-target <path>` | Thêm một target mới vào extra |
| `--as <filename>` | Tên file target cho `--add-target` (chỉ extras một file; mặc định là `file`) |
| `--remove-target <path>` | Xóa một target khỏi extra (chỉ cấu hình theo mặc định) |
| `--prune` | Với `--remove-target`: cũng xóa các file do skillshare quản lý dưới target đó. Đối với một extra một file, nó restore file target thay vào đó. Một target `symlink` chỉ bị xóa khi nó vẫn liên kết tới source của extra |
| `--target <path>` | Đường dẫn thư mục target (bắt buộc cho `--mode` và các cờ bộ lọc với extras nhiều target; `--flatten`/`--no-flatten` áp dụng cho mọi target khi bị bỏ qua) |
| `--project, -p` | Dùng extras chế độ dự án (`.skillshare/`) |
| `--global, -g` | Dùng extras toàn cục (`~/.config/skillshare/`) |

Mọi lệnh ở đây cũng chấp nhận `<project>@<extra>` cho một [extra của một dự án](#project-extras), với các đường dẫn target tương đối với thư mục dự án.

**Ví dụ:**

```bash
# Thay đổi chế độ rules (một target — tự động phân giải)
skillshare extras rules --mode copy

# Chỉ định target rõ ràng (bắt buộc cho extras nhiều target)
skillshare extras rules --mode copy --target ~/.claude/rules

# Bật / tắt flatten trên mọi target cùng lúc
skillshare extras agents --flatten
skillshare extras agents --no-flatten

# Chỉ sync hai file tới Claude, và bỏ qua bản nháp ở mọi nơi khác
skillshare extras docs --target ~/.claude/docs --add-include index.md --add-include learning.md
skillshare extras docs --target ~/.cursor/docs --add-exclude "draft*"

# Thêm một target mới vào một extra hiện có (rồi sync)
skillshare extras rules --add-target ~/shared/rules
skillshare extras commands --add-target ~/.config/opencode/commands --mode copy
skillshare extras personal --add-target ~/.claude --as CLAUDE.md --mode import

# Xóa một target (để các file đã sync nguyên vị trí)
skillshare extras rules --remove-target ~/shared/rules

# Xóa một target và xóa các file đã sync của nó
skillshare extras rules --remove-target ~/shared/rules --prune
```

Cũng có sẵn qua TUI (phím `e`) và menu target của Web UI. Trong Web UI, **Chỉnh sửa target…** cũng
thay đổi thư mục, tên file, và bộ lọc file của một target, và **Chỉnh sửa extra…** đổi tên một extra hoặc trỏ
nó tới một thư mục source khác. Một thư mục target hoặc thư mục source mới có hiệu lực ngay lập tức: skillshare
xóa các liên kết nó đã tạo ở vị trí cũ, hoặc các bản sao được tạo thay cho liên kết khi không dùng được
liên kết file, rồi sync. Bản sao của chế độ `copy` ở lại. Việc đổi tên giữ nguyên thư mục source và ghi lại nó dưới dạng `source` của extra. Các extras có tên `agents` và `memory` không thể đổi tên.

### `extras remove`

Xóa một extra khỏi cấu hình.

```bash
skillshare extras remove <name> [--prune] [--force] [-p|-g]
skillshare extras remove <project>@<extra> [--prune] [--force]
```

Các file source được giữ lại. Extras thư mục để các file đã sync trong các target của chúng, và `sync` không xóa chúng sau này, vì nó chỉ ghé thăm các extras trong cấu hình. Thêm `--prune` để xóa chúng cùng extra: các liên kết tới source, các bản sao do sync tạo, hoặc một target `symlink` vẫn liên kết tới source. Các file của riêng bạn trong những thư mục đó ở lại, và cả một file mang tên của một file đã sync mà sync đã bỏ qua hoặc bạn đã chỉnh sửa; đối với một target `copy`, lệnh nêu tên nó. Nếu một target không thể được dọn sạch, mục cấu hình được giữ lại. Đối với một [extra một file](#single-file-extras), các target được restore trước khi mục cấu hình bị xóa; nếu việc restore thất bại, mục được giữ lại để bạn có thể thử lại.

Đối với một [extra của một dự án](#project-extras), `--prune` hoạt động trên thư mục dự án: trước khi khai báo bị loại bỏ, những gì extra đã giao vào thư mục dự án sẽ được lấy ra. Không có nó, khai báo biến mất và các file đã giao ở lại.

### `extras collect`

Collect các file cục bộ từ một target trở lại thư mục source của extras. Các file được sao chép tới source và thay thế bằng symlinks. Các target ở copy mode giữ file của chúng dưới dạng bản sao thông thường. Collect không được hỗ trợ cho [extras một file](#single-file-extras).

Các file đã tồn tại trong source bị bỏ qua. Dùng `--force` để ghi đè chúng bằng phiên bản target — ví dụ, để kéo lại các chỉnh sửa được thực hiện trực tiếp trong một target ở copy mode. Các file mà nội dung đã khớp với source vẫn bị bỏ qua.

Nếu không thu thập được một file, `collect` vẫn giữ các file đã thu thập thành công và trả về mã thoát 1. Khi `flatten` gây trùng tên file, lệnh cũng trả về 1 ngay cả với `--force --dry-run`. Bản xem trước không ghi file vào source.

```bash
skillshare extras collect <name> [--from <path>] [--force] [--dry-run] [-p|-g]
```

**Tùy chọn:**

| Cờ | Mô tả |
|------|-------------|
| `--from <path>` | Thư mục target để collect từ đó (bắt buộc nếu nhiều target) |
| `--force`, `-f` | Ghi đè các file đã tồn tại trong source |
| `--dry-run` | Hiển thị những gì sẽ được collect mà không thực hiện thay đổi |

**Ví dụ:**

```bash
# Collect rules từ Claude trở lại source
skillshare extras collect rules --from ~/.claude/rules

# Xem trước những gì sẽ được collect
skillshare extras collect rules --from ~/.claude/rules --dry-run

# Kéo các chỉnh sửa ở target trở lại đè lên các file source hiện có
skillshare extras collect rules --force
```

---

## Extras của một dự án {#project-extras}

Một extra được khai báo bên trong một mục [`projects`](/docs/reference/targets/configuration#projects) được gọi tên là `<project>@<extra>`, trong đó `<project>` là tên của dự án, trong mọi lệnh ở trên và trong dashboard. Chúng được quản lý từ cấu hình toàn cục: với `-p`, hoặc bên trong một thư mục có `.skillshare/`, một tên `<project>@<extra>` sẽ thất bại và bảo bạn dùng `-g`. Một dự án không xác định thất bại với `project not found`.

```bash
# Một extra thư mục: target của nó tương đối với thư mục dự án
skillshare extras init app@rules --target .claude/rules

# Một extra một file không có --target giao tới thư mục dự án
skillshare extras init app@instructions --file AGENTS.md

skillshare extras app@rules --add-target docs/rules
skillshare extras app@rules --mode copy --target .claude/rules
skillshare extras app@rules --remove-target docs/rules --prune
skillshare extras collect app@rules
skillshare extras remove app@rules --prune
```

- **Nơi nó được lưu.** Việc chỉnh sửa đi tới nơi khai báo dự án: `config.yaml`, hoặc registry của máy này cho một dự án chỉ giữ trên máy này. Kết quả được kiểm tra như mọi chỉnh sửa dự án, cộng thêm các kiểm tra quyền sở hữu file mà các extras khác nhận được.
- **Đường dẫn target** tương đối với thư mục dự án, và `.` là chính thư mục đó. Một đường dẫn tuyệt đối bên trong thư mục được lưu dưới dạng tương đối. Một đường dẫn rời khỏi thư mục, chẳng hạn `../x`, bị từ chối và nêu tên thư mục. Các target hiện có có thể được gọi tên bằng một trong hai dạng.
- **Source.** Một extra thư mục được tạo mà không có `--source` nhận `source: projects/<project>/<extra>` dưới source của extras, để hai extra thư mục không bao giờ dùng chung toàn bộ thư mục của dự án. Một extra một file giữ thư mục mặc định của dự án, `projects/<project>`. Một `--source` tương đối phân giải dựa trên source của extras.
- **Target cuối cùng ở lại.** Một extra không có `targets` giao tới thư mục, nên `--remove-target` từ chối target cuối cùng; hãy xóa extra thay vào đó. Một extra thư mục không thể dùng chế độ `symlink` trên chính thư mục đó.
- **`--prune`** trên `remove` và `--remove-target` dọn sạch những gì ngừng được giao: một file đơn lẻ trở lại như cũ, một extra thư mục mất các file sync đã đặt, và một target extension dọn sạch các file đã tạo của nó. Không có nó, các file ở lại. Một dự án mà thư mục của nó bị thiếu vẫn có thể được chỉnh sửa.
- Trong dashboard, các extras của một dự án được chỉnh sửa trên trang của nó, trong tab **Extras**: **Thêm extra**, **Chỉnh sửa target**, **Chỉnh sửa extra** (chỉ đổi tên; không có gì di chuyển trên đĩa) và **Xóa**, tùy chọn này đề nghị lấy các file đã giao ra khỏi thư mục dự án. Trang **Extras** liệt kê chúng và liên kết tới tab đó.

## Các chế độ sync

| Chế độ | Hành vi |
|------|----------|
| `merge` (mặc định) | Symlink theo từng file từ target tới source |
| `copy` | Bản sao theo từng file; một liên kết tới một thư mục trong source bị bỏ qua kèm cảnh báo |
| `symlink` | Symlink toàn bộ thư mục |
| `import` | Chỉ [extras một file](#single-file-extras): một dòng `@<source file>` trong file target |
| `prepend` / `append` | Chỉ [extras một file](#single-file-extras): nội dung của source trong một khối được quản lý ở đầu hoặc cuối file target |

Ở chế độ `merge` và `copy`, thư mục target không được nằm bên trong thư mục source của extra hoặc chứa nó; `sync extras` và `extras collect` sẽ từ chối.

Không thể chọn thư mục nguồn, đích `symlink` hoặc thư mục con của một trong hai thư mục này của một extra dạng thư mục khác làm đích. Quy tắc này áp dụng ngay cả khi liên kết chưa tồn tại hoặc khi dùng `--force`. Hãy chọn một đích riêng để tránh đồng bộ tệp riêng tư đến các đích của extra kia.

Trên Windows không có Developer Mode, `merge` sao chép từng file thay vì liên kết nó, và `sync` in ra `file links need Windows Developer Mode; copying instead`. `extras list` và `status` sau đó hiển thị target là `copy`. Các bản sao được theo dõi, nên các lần sync sau cập nhật và tỉa bớt chúng, giữ các file của riêng bạn, và thay thế chúng bằng liên kết một khi liên kết file hoạt động. Nếu bạn đã di chuyển project và xóa một file trước lần sync tiếp theo, bản sao của nó được giữ lại kèm cảnh báo cho đến khi bạn chạy `sync extras --force`, vì đó có thể là bản duy nhất còn lại. Xem [khắc phục sự cố Windows](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead).

Các file cục bộ giống hệt được báo cáo là `local preserved`; `sync extras` không đề xuất `--force` cho chúng. Chúng vẫn là file cục bộ, không phải liên kết được quản lý.

Khi chuyển chế độ (ví dụ, từ `merge` sang `copy`), lần `sync` tiếp theo tự động thay thế các symlink hiện có bằng định dạng của chế độ mới. Không cần `--force` cho các liên kết vào source và liên kết hỏng. Đối với một extra thư mục, một liên kết dẫn tới nơi khác được giữ lại, như một file của riêng bạn, cho đến khi bạn dùng `--force`. Ngoại lệ là một thư mục target là, hoặc nằm dưới, một liên kết tới một nơi không tồn tại: `sync` giữ liên kết đó và báo cáo lỗi, vì vậy hãy xóa liên kết hoặc restore thư mục nó dẫn tới. Các file thông thường được tạo cục bộ yêu cầu `--force` để ghi đè. Chuyển sang `symlink` thay thế toàn bộ thư mục target bằng một liên kết, nên một thư mục đã ở đó, bao gồm thư mục chứa các liên kết `merge`, cũng cần `--force`; trang Sync của dashboard hiển thị nó dưới dạng một mục được giữ lại cho đến khi bạn dùng **Force**. `--force` chỉ thay thế một thư mục gồm những gì sync đã đặt: các liên kết vào source, các bản sao vẫn khớp với một file source (cũng dưới tên `flatten` đã đặt cho nó), và đầu ra phần mở rộng cùng bản sao Windows mà sync đã ghi lại trong `.skillshare-manifest.json` của thư mục và bạn chưa chỉnh sửa. Một đầu ra phần mở rộng được ghi lại khi một lần sync ghi nó hoặc thấy nó đã cập nhật, nên đầu ra từ một Skillshare cũ hơn được tính một khi một lần sync đã chạy với phần mở rộng vẫn được đặt. Một thư mục cũng chứa các file của riêng bạn sẽ được giữ lại, và sync báo cáo một vài file đầu tiên trong số chúng; hãy di chuyển chúng ra, rồi sync lại. `skillshare diff` và dashboard hiển thị một thư mục như vậy là `holds files skillshare did not place`.

---

## Flatten

Một số công cụ AI (ví dụ, `/agents` của Claude Code) chỉ khám phá các file ở **cấp cao nhất** của thư mục cấu hình của chúng — chúng không đệ quy vào các thư mục con. Nếu source extras của bạn dùng các thư mục con để tổ chức, các file đã sync sẽ không hiển thị với công cụ.

Tùy chọn `flatten` giải quyết điều này bằng cách sync mọi file trực tiếp vào thư mục gốc target, bất kể độ sâu thư mục con của chúng trong source:

```yaml
extras:
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true
```

**Hành vi:**
- `flatten: true`: `source/curriculum/tactician.md` → `target/tactician.md`
- `flatten: false` (mặc định): `source/curriculum/tactician.md` → `target/curriculum/tactician.md`

**Xung đột tên file:** Khi hai file trong các thư mục con khác nhau dùng chung một tên (ví dụ, `team-a/agent.md` và `team-b/agent.md`), file đầu tiên thắng (sắp xếp theo bảng chữ cái theo đường dẫn). Các xung đột tiếp theo bị bỏ qua kèm cảnh báo.

**Ràng buộc:**
- Chỉ hoạt động với các chế độ `merge` và `copy` — không thể dùng với chế độ `symlink`
- `collect` đưa file ở thư mục gốc của target về đường dẫn ban đầu trong source và đặt file có tên mới vào thư mục gốc của source. Nếu nhiều file trong source trùng tên và `sync` chọn một file trong thư mục con, `collect` sẽ bỏ qua bản sao đã chỉnh sửa và cảnh báo, ngay cả khi dùng `--force`. Quy tắc này cũng áp dụng cho file trong thư mục con của target nếu source đã có file cùng tên.
- Nếu không quét được toàn bộ source, `collect` sẽ dừng. Các liên kết tượng trưng trong source bị bỏ qua ngay cả khi dùng `--force`.

---

## Chọn file {#choosing-files}

Mỗi target của một extra thư mục có thể chỉ sync một số file source bằng `include` và `exclude`:

```yaml
extras:
  - name: docs
    targets:
      - path: ~/.claude/docs
        include: [index.md, learning.md]
      - path: ~/.cursor/docs
        mode: copy
        exclude: ["draft*", images/]
```

Các mẫu dùng cú pháp `.gitignore` trên đường dẫn của file bên trong source, trước khi `flatten` hoặc một
phần mở rộng đổi tên nó:

- Một mẫu không có `/` khớp ở mọi độ sâu: `draft*` cũng bỏ qua `notes/draft.md`.
- Một mẫu kết thúc bằng `/` bao phủ một thư mục, như `images/`. `**` khớp với bất kỳ số thư mục nào.
- Với `include`, chỉ các file khớp mới sync. `exclude` được áp dụng sau nó.

`sync` cảnh báo khi một mẫu `include` không khớp với file nào, điều này thường có nghĩa là lỗi gõ.

Khi một bộ lọc ngừng khớp với một file, lần sync tiếp theo xóa liên kết của nó trong chế độ `merge`, và `diff`
liệt kê nó là `still in source, but no longer goes here`. Chế độ `copy`
không xóa các file nó đã sao chép trước đó; hãy tự xóa chúng. Bộ lọc không thể dùng với chế độ `symlink`,
chế độ liên kết toàn bộ thư mục, hoặc với một [extra một file](#single-file-extras). `extras
collect` bỏ qua các file mà bộ lọc của target loại ra.

---

## Chuyển đổi phần mở rộng {#extension-transforms}

Một số công cụ không đọc markdown. Gemini CLI mong đợi các lệnh TOML; Codex CLI mong đợi các agent TOML. Trường `extension` trên một target chạy một script bên ngoài chuyển đổi từng file source thành định dạng gốc của target trong quá trình sync.

```yaml
extras:
  - name: commands
    targets:
      - path: .claude/commands        # không có phần mở rộng — sync nguyên trạng
      - path: .gemini/commands
        extension: gemini-commands           # chuyển đổi trong quá trình sync
```

**Phân giải** — một tên thuần túy phân giải dưới thư mục extensions (`~/.config/skillshare/extensions/<name>` toàn cục, `.skillshare/extensions/<name>` dự án); một đường dẫn (`./x.sh`, `/abs/x`) được dùng trực tiếp.

**Ngữ nghĩa copy** — `extension` ngụ ý chế độ `copy`. Đặt `mode: merge` hoặc `mode: symlink` trên một target có `extension` là một lỗi.

**Một chiều** — chuyển đổi chạy source → target mà thôi. `extras collect` bỏ qua các target extension.

**An toàn ghi đè** — đầu ra đã tạo tuân theo cùng rules xung đột như chế độ `copy`. Một symlink còn sót vào source, hoặc một liên kết hỏng, tại một đường dẫn đầu ra được thay thế tự động; một file thông thường hoặc thư mục hiện có bạn đã tạo cục bộ, hoặc một liên kết dẫn tới nơi khác, được để nguyên và bỏ qua trừ khi bạn truyền `--force` (với `--force`, một thư mục xung đột bị thay thế toàn bộ bởi file đã tạo).

### Bố cục phần mở rộng

Một file thực thi duy nhất, hoặc một thư mục có manifest:

```
.skillshare/extensions/gemini-commands/
├── extension.yaml
├── convert.js        # các rules ánh xạ bạn chỉnh sửa
└── md-toml.js        # trợ giúp cho markdown/frontmatter/TOML
```

`extension.yaml`:

```yaml
run: ["node", "convert.js"]      # lệnh rõ ràng (argv), được thực thi trực tiếp
output_ext: toml                  # .md → .toml; bỏ qua để giữ phần mở rộng của source
description: "Markdown command → Gemini CLI TOML"
```

Một file thực thi một file thuần túy (không có manifest) được thực thi trực tiếp (dựa vào shebang trên Unix) và giữ phần mở rộng của source. Các chuyển đổi đổi tên phần mở rộng phải dùng dạng thư mục. Nếu `output_ext` khiến hai file nguồn có cùng đường dẫn đầu ra (ví dụ: `intro.md` và `intro.rst` đều trở thành `intro.txt`), file đầu tiên theo thứ tự đường dẫn được giữ lại. Các file còn lại bị bỏ qua kèm cảnh báo.

### Hợp đồng thực thi

- Nội dung file source được truyền trên **stdin**; script ghi nội dung đã chuyển đổi tới **stdout**.
- Biến môi trường: `SS_SRC_PATH`, `SS_REL_PATH` (đường dẫn tương đối với thư mục gốc của source — hữu ích cho cách đặt tên `/namespace:command` của Gemini), `SS_TARGET_DIR`, `SS_MODE`.
- Một mã thoát khác không đánh dấu file đó là thất bại; các file khác tiếp tục.

### Đa nền tảng

Cơ chế này đa nền tảng; việc một phần mở rộng có chạy hay không phụ thuộc vào trình thông dịch của nó. Vì `run` là một lệnh rõ ràng, một phần mở rộng được viết cho `node` hoặc `python3` hoạt động trên Windows, macOS và Linux. Các script `bash` thuần túy chỉ chạy ở nơi có shell (Unix, hoặc Windows với Git Bash). Node là trình thông dịch được ưu tiên cho các phần mở rộng tham chiếu vì nó được cung cấp đồng nhất giữa các nền tảng.

### Các phần mở rộng tham chiếu

Repo skillshare cung cấp các phần mở rộng ví dụ dưới `extensions/` (`gemini-commands`, `codex-agents`, `opencode-agents`). Sao chép một cái vào thư mục extensions của bạn và điều chỉnh nó — chúng là tham chiếu, không được cài đặt tự động. Mỗi phần mở rộng tham chiếu giữ `convert.js` ngắn để bạn chỉ chỉnh sửa ánh xạ trường; `md-toml.js` xử lý việc đọc markdown, phân tích frontmatter đơn giản, và ghi TOML.

### Công thức: agent Codex

Codex CLI mong đợi các agent TOML thay vì markdown. Vì một `source` có thể trỏ tới bất kỳ thư mục nào, bạn có thể tái sử dụng source agents của mình làm source của extras và chuyển đổi nó bằng `codex-agents`:

```yaml
extras:
  - name: codex-agents
    source: ~/.config/skillshare/agents   # tái sử dụng source agents
    targets:
      - path: ~/.codex/agents
        extension: codex-agents
```

`skillshare sync extras` chuyển đổi từng `<agent>.md` thành `~/.codex/agents/<agent>.toml`, ánh xạ `name`, `description`, và `model` trong frontmatter và gập thân markdown vào `developer_instructions` (các khóa frontmatter khác bị loại bỏ). Tên mô hình Claude (`inherit`, `opus`, `sonnet`, `haiku`, `fable`, và `claude-*`) bị bỏ qua để Codex dự phòng dùng mô hình của phiên. [Lược đồ agent tùy chỉnh của Codex](https://developers.openai.com/codex/subagents#custom-agent-file-schema) yêu cầu `name`, `description`, và `developer_instructions`, nên chuyển đổi tham chiếu báo cáo một lỗi rõ ràng khi tên, mô tả, hoặc thân Markdown đã phân giải bị trống. Không cần bản sao riêng của các agent.

Các target agent cũng có thể nhận `extension` trực tiếp, mà không cần một extra. Xem [Chuyển đổi agent bằng một phần mở rộng](/docs/understand/agents#extensions).

---

## Công thức: hướng dẫn dùng chung giữa các agent

:::tip Dashboard
Dashboard web có thể thiết lập điều này cho bạn, với bản xem trước, backups và một nút
restore: xem [Chia sẻ một AGENTS.md giữa các công cụ của bạn](../../how-to/daily-tasks/sharing-instructions.md).
Nó dùng [extras một file](#single-file-extras) thay vì một thư mục.
:::

Hầu hết các agent lập trình hiện nay đọc một `AGENTS.md` cho các hướng dẫn thường trực, nhưng mỗi
agent giữ bản sao cấp người dùng của nó trong một thư mục khác nhau. Một extra với nhiều
target phân phối một file source duy nhất tới tất cả chúng:

```bash
skillshare extras init instructions \
  --target ~/.codex \
  --target ~/.config/opencode \
  --target ~/.claude \
  --target ~/.gemini \
  --no-tui
```

Đặt `AGENTS.md` của bạn vào thư mục source đã phân giải
(`~/.config/skillshare/extras/instructions/` theo mặc định), rồi
`skillshare sync extras`.

| Agent | Đường dẫn toàn cục | Đọc `AGENTS.md` |
|-------|-------------|-------------------|
| Codex CLI | `~/.codex/AGENTS.md` | Trực tiếp |
| opencode | `~/.config/opencode/AGENTS.md` | Trực tiếp |
| Claude Code | `~/.claude/AGENTS.md` | Thông qua một import `CLAUDE.md` |
| Antigravity | `~/.gemini/AGENTS.md` | Thông qua một import `GEMINI.md` |

Hai agent đọc một tên file cố định của riêng chúng ở cấp người dùng, nên mỗi agent cần một
file một dòng bên cạnh file đã sync. Hãy viết những file này một lần; skillshare không bao giờ chạm vào
chúng nữa:

```markdown title="~/.claude/CLAUDE.md"
@AGENTS.md
```

```markdown title="~/.gemini/GEMINI.md"
@AGENTS.md
```

Claude Code đọc `CLAUDE.md` chứ không phải `AGENTS.md`, và import là cách tiếp cận mà
[tài liệu bộ nhớ](https://code.claude.com/docs/en/memory) của nó khuyến nghị cho
việc chia sẻ một file với các agent khác. Antigravity giữ các rules toàn cục của nó trong
`~/.gemini/GEMINI.md` và phân giải một `@filename` tương đối dựa trên thư mục riêng của file rules,
nên cùng một dòng đó lấy `AGENTS.md` đã sync. Target
`~/.gemini` cũng bao phủ Antigravity CLI, công cụ đọc cùng file toàn cục.

Hãy giữ file source có tên `AGENTS.md`. Một tên trung tính như `memory.md` sync
cũng tốt nhưng ngừng được đọc: Codex nối các file `AGENTS.md` theo tên
và không có cú pháp import, nên nó chỉ nhận ra file theo tên đó.

Vì các target là thư mục, mọi target nhận từng file dưới tên source của nó.
Hãy giữ thư mục source chỉ chứa các file bạn muốn ở mọi nơi — một file thừa
sẽ đến cả bốn target.

:::note
Công thức này chia sẻ các hướng dẫn bạn viết, không phải bộ nhớ một agent viết cho
chính nó. Các agent lưu trữ bài học của riêng chúng ở các định dạng riêng tư — một thư mục
Markdown cho Claude Code, một cơ sở dữ liệu cho Codex, lưu trữ không phải file cho Cursor — và
những thứ đó không thể mang theo bằng cách sao chép file giữa các target.
:::

---

## Extras một file {#single-file-extras}

Một extra có `file` sync một file từ thư mục source của nó thay vì toàn bộ
thư mục. Mỗi target nhận `<path>/<as>`, trong đó `as` mặc định là tên `file`.
Hãy dùng nó cho bất kỳ công cụ nào đọc một file tại một đường dẫn cố định. Ví dụ, Pi
nối thêm `~/.pi/agent/APPEND_SYSTEM.md` (hoặc tệp trong thư mục mà `PI_CODING_AGENT_DIR` chỉ định) vào prompt hệ thống của nó; hãy giữ văn bản đó dưới dạng
`system.md` trong dotfiles của bạn và liên kết nó vào:

```yaml
extras:
  - name: pi-prompt
    source: ~/dotfiles/prompts     # chế độ dự án: tương đối với thư mục gốc dự án
    file: system.md                # ~/dotfiles/prompts/system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md       # ~/.pi/agent/APPEND_SYSTEM.md trở thành một liên kết
```

Cùng extra đó từ CLI:

```bash
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
skillshare sync extras
```

`--as` trên `extras init` áp dụng cho mọi target. Để dùng một tên file khác tại
một target, hãy thêm nó riêng:

```bash
skillshare extras pi-prompt --add-target ~/Documents/prompts --as pi-system.md
```

Các [file AGENTS.md dùng chung](../../how-to/daily-tasks/sharing-instructions.md) của dashboard
cũng là extras một file, và có thể trộn các liên kết thuần túy, đổi tên và import:

```yaml
extras:
  - name: personal
    file: AGENTS.md                # ~/.config/skillshare/extras/personal/AGENTS.md
    targets:
      - path: ~/.codex             # ~/.codex/AGENTS.md trở thành một liên kết
      - path: ~/.gemini
        as: GEMINI.md              # ~/.gemini/GEMINI.md trở thành một liên kết
      - path: ~/.claude
        as: CLAUDE.md
        mode: import               # ~/.claude/CLAUDE.md giữ nội dung của nó và import file
```

| Chế độ | File target |
|------|-------------|
| `merge` (mặc định) hoặc `symlink` | Một symlink tới file source (một bản sao trên Windows không có Developer Mode). Sync cảnh báo khi `.goosehints` là một liên kết, trừ khi liên kết nằm trong một project, vì Goose bỏ qua liên kết ra ngoài thư mục của nó |
| `copy` | Một bản sao của file source. `extras init` và `--add-target` lưu chế độ này cho `.goosehints` khi bỏ qua `--mode` |
| `import` | File của bạn, với một dòng `@<source file>` trong một khối được quản lý ở đầu |
| `prepend` / `append` | File của bạn, với nội dung của source trong một khối được quản lý ở đầu hoặc cuối |

`import` giữ dòng `@` giữa `<!-- skillshare:instructions:begin -->` và
`<!-- skillshare:instructions:end -->` và không bao giờ thay đổi phần còn lại của file. Chỉ dùng nó
cho các công cụ tuân theo import `@`, chẳng hạn Claude Code. Dấu cách trong đường dẫn được ghi
là `\ `, vì Claude Code kết thúc import tại một dấu cách thông thường; lần sync tiếp theo ghi lại
dòng mà phiên bản trước đã ghi không có dấu gạch chéo ngược.

`prepend` và `append` dành cho các công cụ không làm vậy: nội dung của source được ghi
giữa `<!-- skillshare:extra src="<source file>" sha256=… -->` và
`<!-- /skillshare:extra -->`, và phần còn lại của file không bao giờ bị thay đổi. Khi
source thay đổi, lần sync tiếp theo thay thế khối tại chỗ. Hash ghi lại những gì
skillshare đã ghi: một khối bị chỉnh sửa thủ công không được sync, và `extras list` hiển thị
target là `modified` cho đến khi khối bị xóa. Để giữ chỉnh sửa, hãy sao chép nó tới
source trước. Nhiều file dùng chung có thể dùng chung một target theo cách này, mỗi file trong khối riêng của nó.

Rules:

- Một file target trong chế độ liên kết hoặc `copy` chỉ có thể thuộc về một file dùng chung. Nó không thể đồng thời chứa dòng `import` hoặc khối của một file dùng chung khác.
- `file` và `as` phải là tên file thuần túy, không có `/` hoặc `\`.
- `as`, `import`, `prepend` và `append` yêu cầu `file`. `flatten` và `extension` không thể dùng với một
  extra một file.
- Khi một target đã có một file thông thường khác hoặc một symlink, sync lưu nó
  và thay thế nó mà không cần `--force`. Một thư mục chắn đường bị bỏ qua.
- Một target đã là `modified` sau khi nó được liên kết cũng bị thay thế; file đã chỉnh sửa
  được giữ dưới dạng drift backup, không phải điểm restore.
- `extras list` hiển thị `modified` khi một target đã liên kết bị thay thế bởi một file thông thường có nội dung khác, một bản sao được quản lý bị chỉnh sửa, hoặc một khối `prepend`/`append` bị chỉnh sửa thủ công.
- Trong các chế độ `prepend` và `append`, sync dừng tại một khối bị chỉnh sửa thủ công cho đến khi khối bị
  xóa. Để giữ chỉnh sửa, hãy sao chép nó tới source trước.
- Chuyển đổi giữa các chế độ xóa những gì chế độ trước đã ghi, để một target không bao giờ
  chứa cùng source hai lần: `import` loại bỏ một khối, `prepend`/`append` loại bỏ dòng `@`
  và xây dựng lại file thay vì giữ một `copy`, và một liên kết hoặc `copy` ghi lại
  file không có khối làm điểm restore của nó. Chuyển đổi giữa `prepend` và
  `append` di chuyển khối. Nhiều khối ở cùng một phía giữ nguyên thứ tự của chúng.
- Nếu target là một symlink, chuyển ra khỏi `prepend` hoặc `append` cũng xóa
  khối khỏi file đã liên kết. Một chuyển đổi sang `copy`, `merge` hoặc `symlink` để lại một khối
  mà một target khác của cùng extra vẫn giữ ở đó.
- Nếu bạn đã chỉnh sửa một khối thủ công, xem trước và sync dừng lại khi bạn chuyển đổi giữa
  `prepend` và `append` hoặc từ một trong hai chế độ sang `import`. Hãy lưu chỉnh sửa trong source
  trước khi xóa khối. Khi một chuyển đổi sang `copy`, `merge` hoặc `symlink` xóa một khối đã chỉnh sửa
  khỏi một file thông thường, sync cảnh báo và backup file trước. Xem trước chỉ
  cảnh báo. Trong một file đã liên kết, cả hai đều dừng lại và để chỉnh sửa nguyên vị trí.
- Một target `prepend`/`append` bị từ chối khi file của nó liên kết tới source của một extra khác
  (khối sẽ được ghi vào source đó), khi một target `append` kết thúc
  bên trong một hàng rào mã đang mở, và khi source có một dòng đọc như một dấu hiệu khối. Một khối mà dấu hiệu của nó đã bị hư hại thủ công sẽ dừng sync, thay đổi chế độ và
  restore cho target đó cho đến khi các dấu hiệu được sửa chữa. Xem
  [các lỗi phổ biến](/docs/troubleshooting/common-errors#extras-errors).
- Chuyển đổi một target từ `merge`, `symlink` hoặc `copy` sang `import` restore nội dung riêng
  cuối cùng của nó từ chế độ `import`, bao gồm nội dung trống. Nếu nó chưa dùng `import`,
  nội dung trước khi đính kèm được dùng. Khối import được thêm vào, và một bản sao đã chỉnh sửa được
  giữ dưới dạng drift backup trước.
- Điểm khôi phục dùng đường dẫn tuyệt đối. Trước khi đổi tên thư mục dự án, hãy gỡ các extra một tệp có tác dụng thay thế tệp. Nếu đã đổi tên trong cùng thư mục cha, quá trình đồng bộ và gỡ sẽ dừng khi bản sao chưa chỉnh sửa hoặc liên kết được quản lý có thể khớp với điểm khôi phục cũ. Hãy kiểm tra các bản sao lưu được liệt kê. Nếu đường dẫn cũ chính xác và chưa được dùng, hãy đổi lại tên thư mục rồi thử gỡ lần nữa. Skillshare không tự động khôi phục bản sao lưu của đường dẫn khác.
- `extras remove` và `--remove-target --prune` restore từng file target: liên kết,
  bản sao, dòng import hoặc khối biến mất, và file hoặc symlink đã ở đó trước lần sync
  đầu tiên trở lại (hoặc không có file nào, nếu trước đó không có). Một target `modified` được giữ dưới dạng
  drift backup trước. Đối với một khối, chỉ khối đó biến mất; phần còn lại của file ở lại,
  và một file mà khối đã tạo chỉ bị xóa khi không còn gì khác trong đó. `--remove-target` không có `--prune` để target một file nguyên vị trí và
  không được quản lý, và quên điểm restore của nó. Các lần sync sau không dọn dẹp nó; đính kèm nó lại
  ghi lại một điểm restore mới.
- `extras collect` không được hỗ trợ. Để giữ một chỉnh sửa được thực hiện trong một target, hãy sao chép nó trở lại
  file source. Đối với một `AGENTS.md` dùng chung, **Giữ bản sửa** trên tab **AGENTS.md** của dashboard
  làm điều này cho bạn (**Collect vào** trong một dự án).

Trong dashboard, các extras một file mà `file` của chúng là `AGENTS.md` xuất hiện trên
tab **AGENTS.md**; mọi extra một file khác xuất hiện trên **Thư mục & file**. Ở đó,
**Thêm extra** cung cấp **Thư mục** hoặc **Một file**, mỗi target có một **Tên file**,
và một file đơn lẻ có thể dùng `merge`, `copy`, `import`, `prepend` hoặc `append`. **Tên** của một file đơn lẻ
tuân theo tên file của nó không có phần mở rộng (`APPEND_SYSTEM.md` cho ra
`APPEND_SYSTEM`) cho đến khi bạn gõ một tên. Dashboard không chỉnh sửa
nội dung của file; hãy chỉnh sửa file source trực tiếp.

### Một thư mục, nhiều file

Nhiều extra một file có thể dùng chung một thư mục `source`. Tạo một extra cho mỗi
file; các file trong thư mục mà không extra nào nêu tên sẽ không được sync:

```yaml
extras:
  - name: pi-system
    source: ~/dotfiles/pi
    file: system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md
  - name: pi-agents
    source: ~/dotfiles/pi
    file: agents.md
    targets:
      - path: ~/.pi/agent
        as: AGENTS.md
```

```bash
skillshare extras init pi-system --source ~/dotfiles/pi --file system.md \
  --as APPEND_SYSTEM.md --target ~/.pi/agent
skillshare extras init pi-agents --source ~/dotfiles/pi --file agents.md \
  --as AGENTS.md --target ~/.pi/agent
```

Trong chế độ dự án, `source` tương đối với thư mục gốc dự án và phải ở bên trong nó;
đường dẫn tuyệt đối bị từ chối:

```bash
skillshare extras init review -p --source .skillshare/extras/prompts \
  --file review.md --target .claude/commands
skillshare extras init plan -p --source .skillshare/extras/prompts \
  --file plan.md --target .claude/commands
```

Trong dashboard, một file đơn lẻ trong thư mục extras dùng chung có một trường **Thư mục source**.
Nó mặc định là tên của extra; hãy nhập thư mục của một extra khác để giữ cả hai
file trong một thư mục.

Backups được giữ trong thư mục trạng thái của skillshare
(`~/.local/state/skillshare/extras/backups/` trên macOS và Linux), mặc định là 10 backup gần nhất cho mỗi
file. Drift backup đi tới `extras/backups/<id>/drift/` ở đó, trong đó `<id>` được suy ra
từ đường dẫn của file target; restore không bao giờ dùng chúng. Để liệt kê hoặc restore bất kỳ phiên bản đã lưu nào, hãy dùng [`backup files`](./backup.md#file-history).

---

## Cấu trúc thư mục

```
~/.config/skillshare/
├── config.yaml          # cấu hình extras nằm ở đây
├── skills/              # source của skill
└── extras/              # thư mục gốc source của extras
    ├── rules/           # các file source của extras/rules/
    │   ├── coding.md
    │   └── testing.md
    └── prompts/
        └── review.md
```

---

## Cấu hình

Trong `config.yaml`:

```yaml
# Tùy chọn: đặt một thư mục source mặc định toàn cục cho extras
extras_source: ~/my-extras

extras:
  - name: rules
    source: ~/company-shared/rules    # ghi đè tùy chọn cho từng extra
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true                  # sync các file thư mục con dạng phẳng
  - name: prompts
    targets:
      - path: ~/.claude/prompts
```

### Ưu tiên phân giải source

Thư mục source cho mỗi extra được phân giải với ưu tiên ba cấp:

1. **`source` riêng cho từng extra** (cao nhất) — đường dẫn chính xác, được dùng nguyên trạng
2. **`extras_source`** — `<extras_source>/<name>/`
3. **Mặc định** — `~/.config/skillshare/extras/<name>/` (toàn cục) hoặc `.skillshare/extras/<name>/` (dự án)

Đầu ra `extras list --json` bao gồm một trường `source_type` (`per-extra`, `extras_source`, hoặc `default`) chỉ ra cấp nào đã phân giải đường dẫn.

:::tip Tự động điền
`extras_source` được tự động đặt thành đường dẫn mặc định (`~/.config/skillshare/extras/`) khi bạn chạy `skillshare init` hoặc tạo extra đầu tiên của bạn bằng `extras init`. Để thay đổi nó sau này, hãy dùng `skillshare extras source <path>`.
:::

---

## Sync

Extras được sync bằng:

```bash
skillshare sync extras        # chỉ sync extras
skillshare sync --all         # sync skill + extras cùng nhau
```

Xem [sync extras](/docs/reference/commands/sync#sync-extras) để biết tài liệu sync đầy đủ bao gồm các tùy chọn `--json`, `--dry-run`, và `--force`.

---

## Quy trình làm việc

```bash
# 1. Tạo một extra mới
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# 1b. Hoặc với một thư mục source tùy chỉnh
skillshare extras init rules --target ~/.claude/rules --source ~/my-rules

# 1c. Cấu hình lại một extra hiện có (ghi đè)
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# 2. Thêm file vào thư mục source
# (chỉnh sửa thư mục source đã phân giải — kiểm tra bằng: skillshare extras list --json)

# 3. Sync tới các target
skillshare sync extras

# 4. Liệt kê trạng thái (source_type hiển thị source của mỗi extra được phân giải từ đâu)
skillshare extras list

# 5. Collect một file đã chỉnh sửa trong một target trở lại source
skillshare extras collect rules --from ~/.claude/rules

# 6. Thay đổi thư mục source toàn cục của extras
skillshare extras source ~/company-shared/extras
```

---

## Xem thêm

- [sync](/docs/reference/commands/sync#sync-extras) — Sync extras tới các target
- [status](/docs/reference/commands/status) — Hiển thị số lượng file và target extras
- [Cấu hình](/docs/reference/targets/configuration#extras) — Tài liệu tham chiếu cấu hình extras
