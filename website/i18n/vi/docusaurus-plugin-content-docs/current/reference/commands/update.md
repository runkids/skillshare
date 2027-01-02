---
sidebar_position: 2
description: Tài liệu tham chiếu cho skillshare update, lệnh cập nhật skill, nhóm, agent hoặc tracked repo đã cài đặt lên phiên bản mới nhất, tùy chọn hợp nhất các chỉnh sửa cục bộ.
---

# update

Cập nhật một hoặc nhiều skill hoặc tracked repo lên phiên bản mới nhất.

```bash
skillshare update my-skill           # Cập nhật một skill
skillshare update ./my-skill         # Chỉ cập nhật skill ở cấp cao nhất của source
skillshare update a b c              # Cập nhật nhiều skill cùng lúc
skillshare update --group frontend   # Cập nhật mọi skill trong một nhóm
skillshare update team-skills        # Cập nhật tracked repo
skillshare update --all              # Cập nhật mọi thứ
skillshare update my-skill --merge   # Giữ các chỉnh sửa của bạn và hợp nhất thay đổi từ upstream vào chúng
skillshare update agents --all       # Cập nhật mọi agent tracked/có thể cập nhật
```

Với `./name`, thư mục `name` ở cấp cao nhất của source được ưu tiên hơn tracked repo `_name`.

## Khi nào nên dùng {#when-to-use}

- Một tracked repo có các commit mới (tìm thấy qua `check`)
- Một skill đã cài đặt có phiên bản mới hơn
- Bạn muốn tải lại một skill từ source gốc của nó

```text
$ skillshare update pdf
✓ Update    pdf · from github.com/anthropics/skills/skills/pdf · 1.9s
✓ Audit     no findings

Next
  skillshare sync  link the changes into your targets
```

## Lệnh làm gì {#what-happens}

### Đối với tracked repos {#for-tracked-repositories}

```mermaid
flowchart TD
    TITLE["skillshare update _team-skills"]
    S1["1. Kiểm tra nhánh và các thay đổi chưa commit"]
    S2["2. Kéo vào ứng viên cách ly"]
    S3["3. Cổng audit bảo mật"]
    S4["4. Công bố commit đã audit"]
    TITLE --> S1 -- "sạch, hoặc đã là file upstream" --> S2 --> S3
    S3 -- đạt --> S4
    S3 -- "Ở/trên ngưỡng" --> RB["Từ chối; bản checkout không đổi"]

    style RB fill:#ef4444,color:#fff
```

Khi chỉ một số thư mục của một tracked repo và upstream đã đổi tên hoặc gỡ tất cả chúng, việc cập nhật bị từ chối, có hoặc không có `--force`, và phiên bản đã cài đặt ở lại. Nếu thư mục đã chuyển đi, hãy thay thế phiên bản đã cài đặt bằng thư mục mới: `skillshare install <repo>//<folder> --track --force`. `update --all` nêu tên một repo như vậy, cập nhật các repo còn lại và thoát với lỗi.

### Đối với skill thông thường {#for-regular-skills}

Các skill được cài đặt từ một source từ xa được cài đặt lại từ source đó. Các skill được cài đặt từ một đường dẫn cục bộ (`skillshare install /path/to/skill`) được sao chép lại từ đường dẫn đó, vì vậy `update` lấy các thay đổi được thực hiện ở đó; [`check`](./check.md#local-path-installs) báo cáo khi đường dẫn đó đã thay đổi. Điều tương tự áp dụng cho một skill hoặc agent được chọn từ một thư mục cục bộ với `-s` hoặc `-a`.

```mermaid
flowchart TD
    TITLE["skillshare update my-skill"]
    S1["1. Đọc siêu dữ liệu"]
    S2["2. Cài đặt lại từ source"]
    S3["3. Cổng audit bảo mật"]
    TITLE --> S1 --> S2 --> S3
```

### Đối với skill lưu trữ HTTPS {#for-https-archive-skills}

`update` tải URL đã ghi và cài đặt lại thành viên đã chọn chỉ khi các file của nó khác với các file nó được cài đặt cùng. Một lần tải xuống, giải nén hoặc audit thất bại để nguyên bản sao đã cài đặt. Các chỉnh sửa cục bộ được bảo vệ như thường lệ; `--merge` không thể hợp nhất chúng vào một skill lưu trữ, và `--force` restore bản sao upstream. Một skill được cài đặt từ một URL có truy vấn không có URL đã ghi, vì vậy `update` bỏ qua nó; thay vào đó hãy cài đặt URL lại với `--force` và cùng `--name` và `--into`.

### Với skill đi kèm một CLI {#cli-skills}

Skill được cài đặt bằng [`install --from-command`](./install.md#cli-skills) được cập nhật bằng cách chạy lại lệnh đó. Nếu thiếu CLI, lệnh thất bại hoặc audit chặn kết quả, bản đã cài đặt được giữ nguyên và thông báo của chính CLI được hiển thị. Lệnh chưa được chấp thuận trên máy này sẽ được hiển thị trước; khi không có terminal hoặc dùng `--json`, skill đó bị bỏ qua.

Skillshare cũng nhận biết một số CLI có skill mà bạn có thể đã sao chép vào source bằng tay hoặc bằng [`collect`](./collect.md):

| CLI | Cập nhật từ |
|-----|-------------|
| Orca | `github.com/stablyai/orca/skills` |
| Herdr | `github.com/herdrdev/herdr/skills` |
| Herdr Core (`hc`) | `github.com/herdrdev/herdr-core/skills` |
| Rex | `rex skill setup --agent claude --autostart=false` |
| Yaak | `yaak agent install` |
| msgvault | `msgvault skills install` |
| roborev | `roborev agent skills install` |

Khi một skill như vậy không có bản ghi cài đặt và CLI của nó có trên máy này, `update <name>` và `update --all` hiển thị nơi cập nhật và hỏi một lần. Nếu bạn đồng ý, bản sao của bạn được chuyển vào thùng rác, phiên bản của CLI thay thế nó và các lần cập nhật sau sẽ bao gồm skill này. `--dry-run`, `--json` và khi chạy không có terminal chỉ nêu tên skill. Skill lấy từ GitHub có thể mới hơn một chút so với phiên bản CLI bạn đã cài đặt.

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--all, -a` | Cập nhật mọi tracked repo/skill, hoặc mọi agent khi dùng dưới dạng `update agents --all`. Một tracked repo phía sau một [followed source link](../targets/configuration.md#follow_source_links) bị bỏ qua kèm cảnh báo, vì nó là bản checkout của chính bạn; hãy cập nhật nó theo tên |
| `--group, -G <name>` | Cập nhật mọi skill có thể cập nhật trong một nhóm, hoặc mọi agent trong một thư mục con agent |
| `--force, -f` | Loại bỏ các thay đổi chưa commit và các chỉnh sửa skill hoặc agent, tiếp tục bất chấp các phát hiện audit, và cài đặt lại các skill từ xa hoặc tracked repo đã ở commit upstream. Nó không cập nhật một tracked repo đang checkout ngoài nhánh đã ghi của nó; xem [Xử lý xung đột](#handling-conflicts) |
| `--merge` | Giữ các thay đổi cục bộ đối với một skill hoặc agent được cài đặt từ một repo và hợp nhất các thay đổi upstream vào chúng; xem [Hợp nhất thay đổi từ upstream](#merging-upstream-changes). Không thể kết hợp với `--force` |
| `--dry-run, -n` | Xem trước mà không thực hiện thay đổi hoặc kiểm tra upstream. Một skill mà source cục bộ của nó bị thiếu hoặc không còn chứa skill nữa được báo cáo là lỗi, và mã thoát khác 0 |
| `--skip-audit` | Bỏ qua cổng audit bảo mật |
| `--audit-threshold <t>`, `--threshold <t>`, `-T <t>` | Ghi đè ngưỡng chặn audit khi cập nhật (`critical|high|medium|low|info`; dạng viết tắt: `c|h|m|l|i`, cộng thêm `crit`, `med`) |
| `--diff` | Hiển thị tóm tắt thay đổi cấp file sau khi cập nhật skill/repo |
| `--audit-verbose` | Hiển thị các phát hiện audit chi tiết theo từng skill trong chế độ theo đợt |
| `--prune` | Gỡ các skill cũ (đã bị xóa ở upstream) thay vì cảnh báo |
| `--discover` | Cũng cài đặt các skill được thêm vào một source repo kể từ lần cuối bạn cài đặt hoặc cập nhật từ đó; xem [Cài đặt skill mới](#discover). Không thể kết hợp với `--dry-run` |
| `--project, -p` | Dùng cấu hình cấp dự án trong thư mục hiện tại |
| `--global, -g` | Dùng cấu hình toàn cục (`~/.config/skillshare`) |
| `--json` | Xuất dưới dạng JSON |
| `--help, -h` | Hiển thị trợ giúp |

`update agents` hỗ trợ: `--all`, `--group`, `--force`, `--merge`, `--dry-run`, `--skip-audit`, `--audit-threshold` / `--threshold` / `-T`, `--json`, cộng thêm `--project` / `--global`. Nó **không** hỗ trợ `--diff`, `--audit-verbose`, `--prune`, hoặc `--discover`.

## Đầu ra JSON {#json-output}

```bash
skillshare update --all --json
```

```json
{
  "updated": 3,
  "skipped": 1,
  "security_failed": 0,
  "pruned": 0,
  "dry_run": false,
  "duration": "4.567s",
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "updated"},
    {"name": "my-skill", "type": "skill", "status": "updated"},
    {"name": "another-skill", "type": "skill", "status": "updated"},
    {"name": "local-only", "type": "skill", "status": "skipped"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

Các giá trị `status` có thể: `updated`, `merged`, `conflict`, `skipped`, `failed`, `security_blocked`, và `installed` cho một skill mới mà `--discover` đã cài đặt. Khi một mục thất bại, trường `error` được đưa vào. Một skill từ xa bị bỏ qua vì các thay đổi cục bộ của nó là một mục `skipped` với `"error": "local changes since install"`. Với `--merge`, một skill mà các thay đổi upstream của nó đã được hợp nhất vào các chỉnh sửa của nó là một mục `merged` và được tính là đã cập nhật; một skill không thể hợp nhất là một mục `conflict` mà `error` của nó nêu tên các file xung đột, và được tính là bị bỏ qua. Một tracked repo mà các commit của chính nó xung đột với upstream cũng là một mục `conflict`, có hoặc không có `--force`.

Khi một lần cập nhật theo đợt tìm thấy các skill từ xa hoặc tracked repo đã ở commit upstream, nó để nguyên chúng và đếm chúng trong một trường `up_to_date`. Trường này bị bỏ qua khi số đếm bằng 0.

Các skill được đếm trong `up_to_date` hoặc `pruned` không có mục trong `items`.

Mảng tùy chọn `warnings` liệt kê các vấn đề tìm thấy khi chọn skill, chẳng hạn tên bị thiếu hoặc source link bị hỏng. Nó cũng cho biết lý do `--all` bỏ qua một thư mục đã cài đặt, thư mục này được tính trong `skipped` và có mục riêng của nó. Các cảnh báo còn lại không làm tăng `skipped`, và không cảnh báo nào khiến một lần cập nhật vốn thành công bị thất bại. Nếu mọi tên hoặc nhóm được yêu cầu đều bị từ chối, đầu ra chỉ là `error`, kèm các lý do.

`new_skills` liệt kê các [skill được thêm ở upstream](/docs/reference/commands/check#new-skills-upstream) mà lần cập nhật đã ghi là đã thấy mà không cài đặt, dưới cùng dạng như `check --json`: mọi skill mới nó tìm thấy mà không có `--discover`, và với `--discover` là những skill mà audit đã chặn, việc cài đặt của chúng thất bại, hoặc lần chạy bị gián đoạn chưa cài tới. Nó là `[]` khi không có skill nào và với `--dry-run`. Một lần `update` hoặc `check` sau này không còn báo cáo chúng nữa, vì vậy một script chạy `update --json` nên hành động dựa trên danh sách này.

Khi các tracked repo được khai báo trong siêu dữ liệu nhưng bị thiếu trên đĩa, mỗi repo được báo cáo là một mục `repo` bị bỏ qua với một `error` ngắn gọn (`clone directory absent` hoặc `files are here, Git data (.git) is missing`), và một tóm tắt tổng hợp `missing_tracked_repos` chứa các tên cộng với một gợi ý tái tạo một lần:

```json
{
  "updated": 0,
  "skipped": 1,
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "skipped", "error": "clone directory absent"}
  ],
  "missing_tracked_repos": {
    "names": ["_team-skills"],
    "hint": "Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration"
  }
}
```

Trường `missing_tracked_repos` bị bỏ qua khi không có tracked repo nào bị thiếu.

Khi lần cập nhật thất bại toàn bộ, nó thoát với mã khác 0 và trường `error` cấp cao nhất chứa thông điệp. Một lần cập nhật chưa bao giờ bắt đầu, chẳng hạn `update -p --dry-run` trong một thư mục không có dự án, chỉ in `{"error": "..."}`.

### Đầu ra JSON cho agent {#agent-json-output}

```bash
skillshare update agents --all --json
```

```json
{
  "agents": [
    {"name": "reviewer", "status": "updated", "source": "github.com/user/agents/reviewer.md"},
    {"name": "team/tutor", "status": "up_to_date", "source": "github.com/user/agents/team/tutor.md"}
  ],
  "dry_run": false,
  "duration": "1.234s"
}
```

Các giá trị `status` có thể của agent bao gồm `updated`, `merged`, `conflict`, `failed`, `skipped`, `up_to_date`, `update_available`, `dirty`, `drifted`, `local`, và `error`. Một agent `error` không thể được kiểm tra, ví dụ vì remote của nó không thể tiếp cận hoặc siêu dữ liệu của nó không đọc được. Lệnh sau đó thoát với mã khác 0 thay vì báo cáo các agent là mới nhất. Như với skill, một lần cập nhật agent thất bại thêm một trường `error` cấp cao nhất kèm thông điệp.

## Cập nhật agent {#updating-agents}

Dùng bộ chọn loại `agents` khi bạn chỉ muốn cập nhật các agent `.md` độc lập:

```bash
skillshare update agents reviewer
skillshare update agents --group team
skillshare update agents reviewer -G team  # Cập nhật một agent cộng với mọi agent trong team/
skillshare update agents --all -T high
skillshare update agents --all --json
```

Tên và nhóm có thể kết hợp: mọi agent được khớp bởi một trong hai đều được cập nhật một lần. Một tên hoặc nhóm agent không khớp khiến toàn bộ lệnh thất bại; một tên skill không khớp chỉ cảnh báo khi các tên khác khớp.

Việc cập nhật agent tuân theo cùng cổng audit như skill:

- các tracked agent repo chạy `git pull`, sau đó audit repo đã cập nhật
- các agent một file dựa trên siêu dữ liệu cài đặt lại từ source, audit file `.md` đã dàn dựng, và chỉ thay thế file cục bộ khi thành công

## Cập nhật nhiều mục {#update-multiple}

Cập nhật nhiều skill cùng lúc:

```bash
skillshare update skill-a skill-b skill-c
```

Chỉ các skill có thể cập nhật (tracked repo hoặc skill có siêu dữ liệu) được xử lý. Các skill không tìm thấy được cảnh báo nhưng không gây thất bại. Tuy nhiên, nếu bất kỳ skill nào bị **chặn bởi cổng audit bảo mật**, lệnh theo đợt thoát với mã khác 0.

Nếu một skill hoặc tracked repo cập nhật thất bại, lệnh báo cáo lý do, tiếp tục với phần còn lại, sau đó thoát với mã 1. `--group` và `--all` cũng làm như vậy.

### Mẫu glob {#glob-patterns}

Tên skill hỗ trợ các mẫu glob (`*`, `?`, `[...]`) cho các thao tác theo đợt:

```bash
skillshare update "core-*" -p           # Cập nhật các skill khớp trong dự án
skillshare update "core-*"              # Cập nhật mọi skill khớp core-*
skillshare update "_team-?"             # Ký tự đại diện một ký tự
skillshare update "core-*" "util-*"     # Nhiều mẫu
```

Các mẫu glob khớp với **tên cơ sở** (thành phần đường dẫn cuối cùng) của mỗi skill hoặc tracked repo. Ví dụ, `"react-*"` khớp `frontend/react-hooks` vì tên cơ sở là `react-hooks`.

Việc khớp glob không phân biệt chữ hoa/thường: `"Core-*"` khớp `core-auth`, `CORE-DB`, v.v.

Tên khớp chính xác được ưu tiên hơn mẫu. Khi có hai skill tên `b[2]` và `b2`, `update "b[2]"` chỉ cập nhật `b[2]`.

:::tip Bảo vệ khỏi glob của shell
Luôn đặt các mẫu glob trong dấu ngoặc kép (`"core-*"`) để ngăn shell của bạn mở rộng `*` thành các tên file trong thư mục hiện tại.
:::

## Cập nhật theo nhóm {#update-group}

Cập nhật mọi skill có thể cập nhật trong một thư mục nhóm:

```bash
skillshare update --group frontend        # Cập nhật mọi thứ trong frontend/
skillshare update -G frontend -G backend  # Nhiều nhóm
skillshare update x -G backend            # Trộn tên và nhóm
```

Các skill cục bộ (không có siêu dữ liệu hoặc `.git`) bên trong nhóm bị bỏ qua lặng lẽ.

Một đối số vị trí khớp với một thư mục nhóm (không phải repo hoặc skill) được tự động mở rộng:

```bash
skillshare update frontend   # Giống như --group frontend
#   'frontend' is a group — expanding to 3 updatable skills
```

:::note Lưu ý
`--all` không thể kết hợp với tên skill hoặc `--group`.
:::

## Cập nhật tất cả {#update-all}

Cập nhật mọi thứ cùng lúc:

```bash
skillshare update --all
```

Việc này cập nhật:
1. Mọi tracked repo (git pull)
2. Mọi skill có siêu dữ liệu source (cài đặt lại khi upstream thay đổi). Một thư mục được cài đặt với nhiều skill, từ một đường dẫn cục bộ hoặc một repo, được cập nhật như một mục. Xem [Các thư mục bị `--all` bỏ qua](#folders-skipped-by---all).

`update --all` và `update --group` nhóm các skill từ xa theo repo và tải từ mỗi repo một lần. Chúng chỉ tải xuống các thư mục của các skill cần cài đặt lại, vì vậy một repo lớn không tốn thời gian hơn mức các skill của nó cần. Toàn bộ repo chỉ được sao chép khi điều đó không đủ: một skill ở gốc repo, một skill được cài đặt qua một liên kết hoặc với các liên kết tới file bên ngoài thư mục của nó, hoặc một phiên bản Git hay máy chủ không thể tải xuống các thư mục riêng lẻ. Chúng để nguyên bất kỳ skill nào mà thư mục của nó không thay đổi ở upstream và đếm nó là mới nhất. Một skill mà thư mục của nó chứa một symlink là ngoại lệ: các file của nó có thể thay đổi mà thư mục không thay đổi, vì vậy nó được cài đặt lại mỗi khi commit upstream di chuyển. Một skill được cài đặt qua một liên kết tới một thư mục, chẳng hạn `.agents/skills/<name>`, được so sánh theo thư mục mà liên kết dẫn tới. Nhiều skill được nêu tên trong một lệnh hoạt động theo cùng cách. Dùng `--force` để cài đặt lại mọi skill bất kể thế nào. Một skill đơn lẻ luôn được cài đặt lại. Một lần cài đặt lại từ một thư mục con của repo mang lại cùng các file sẽ để nguyên `.metadata.json` như cũ, vì vậy một skills source dưới Git vẫn sạch. Một skill mà các file của nó bạn đã thay đổi kể từ khi cài đặt bị bỏ qua trong mọi trường hợp cho đến khi bạn thêm `--merge` hoặc `--force` (xem [Xử lý xung đột](#handling-conflicts)). Khi một repo không thể được tải, các skill của nó được tính là bị bỏ qua và `update` in một cảnh báo nêu tên repo và lỗi, với mọi thông tin xác thực trong URL bị loại bỏ.

Chỉ một tiến trình skillshare cập nhật một bản checkout git tại một thời điểm. Khi một lần `update` hoặc dashboard khác đã đang cập nhật cùng tracked repo hoặc skill được cài đặt bằng git, lần cập nhật chờ nó hoàn tất. Sau một phút, nó bỏ cuộc với `another skillshare process is still updating <path>`.

`pull`, `push --pull` và thao tác kéo của dashboard dùng cùng khóa trên repo skill, vì vậy nhiều terminal kéo khi khởi động sẽ lần lượt thực hiện.

### Đầu ra ví dụ {#example-output}

```
$ skillshare update --all

✓ Audit     3 skills, no findings

✓ Updated 4, 12 up to date, 1 skipped · 6.2s

Next
  skillshare sync  link the changes into your targets
```

Khi một lần cập nhật tìm thấy các skill đã được thêm vào một source repo và chưa được cài đặt, nó nói như vậy phía trên bản tóm tắt và để nguyên chúng. Lần cập nhật ghi chúng là đã thấy, vì vậy `check` và một lần `update --discover` sau này không còn liệt kê chúng; Next nêu tên một lệnh `install` cho mỗi skill, theo đường dẫn của nó trong repo:

```
  2 new skills upstream were not installed

✓ Updated 4, 12 up to date · 6.2s

Next
  skillshare sync                                          link the changes into your targets
  skillshare install github.com/acme/skills/skills/review  install review
  skillshare install github.com/acme/skills/skills/deploy  install deploy
```

### Tracked repos bị thiếu {#missing-tracked-repositories}

Nếu `.metadata.json` khai báo một tracked repo (`tracked: true`) nhưng thư mục sao chép của nó vắng mặt trên đĩa — thường gặp trên một máy mới, vì các thư mục sao chép nằm trong khối `.gitignore` được quản lý — `update --all` không còn bỏ qua nó lặng lẽ. Nó báo cáo mỗi repo bị thiếu và chỉ bạn tới việc tái tạo:

```
! 1 tracked repo with Git data missing on disk
! _team-skills  clone directory absent
  Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration
```

Điều này áp dụng cho cả chế độ toàn cục và dự án (`-p`). Để tạo lại các bản sao chép từ siêu dữ liệu, hãy chạy [install](/docs/reference/commands/install) không đối số (xem [Tái tạo sau một lần sao chép mới](/docs/understand/tracked-repositories#rehydrating-after-a-fresh-clone)).

Nếu thư mục vẫn còn nhưng thiếu `.git`, `update` báo `files are here, Git data (.git) is missing`. Chạy `install` không có đối số để [khôi phục dữ liệu Git](/docs/understand/tracked-repositories#files-without-git).

Trong chế độ toàn cục, thay vào đó bạn có thể chạy `skillshare uninstall <name> -g` để gỡ một khai báo không mong muốn mà không có bản checkout; không có gì chuyển vào trash và không có trash undo. Trong chế độ dự án, `skillshare uninstall <name> -p` cũng gỡ nó khỏi `config.yaml` được chia sẻ.

### Các thư mục bị `--all` bỏ qua {#folders-skipped-by---all}

Việc cập nhật một thư mục chứa nhiều skill thay thế toàn bộ thư mục, dù nó đến từ một đường dẫn cục bộ hay một repo. Do đó `update --all` để nguyên nó, kể cả với `--force`, và cho biết lý do khi:

- nó chứa một skill mà nó không được cài đặt cùng, một repo Git, hoặc một liên kết tới một thư mục
- một skill mà nó được cài đặt cùng đã bị gỡ cài đặt, chuyển ra ngoài hoặc bị xóa, và vẫn còn trong source của nó
- source của nó không còn một trong các skill, hoặc không còn skill nào cả, ví dụ vì một ổ đĩa chưa được gắn
- bản ghi cài đặt của nó không liệt kê các file của nó, như trong các lần cài đặt rất cũ
- nó được cài đặt mà không có skill nào, điều mà các phiên bản cũ hơn cho phép kèm cảnh báo; `skillshare uninstall <name>` gỡ nó

Một thư mục skill chứa một skill khác được cài đặt riêng cũng bị bỏ qua. Hãy chuyển những gì đã được thêm ra ngoài trước, bằng `skillshare move` đối với một skill. Để nhận toàn bộ thư mục như nó vốn có trong source của nó, hãy nêu tên nó: `skillshare update team/pack`. Việc đó đưa trở lại các skill bạn đã gỡ và xóa những skill mà source của nó không còn. Một thư mục từ một repo cũng cần `--force` khi bạn đã thay đổi nó, và việc lấy một skill ra được tính là một thay đổi. Nó bị từ chối, kể cả với `--force`, trong khi thư mục chứa bất cứ thứ gì nó không được cài đặt cùng từ mục đầu tiên ở trên hoặc một skill được cài đặt riêng, hoặc khi source của nó không có skill nào cả. Điều tương tự áp dụng cho `--group`. Một bản ghi cài đặt rất cũ không liệt kê các file của nó, vì vậy một skill mà source của nó không còn sẽ được tính là đã thêm ở đó: hãy chuyển nó ra ngoài nữa. Để thay thế thư mục cùng với các skill và repo Git bạn đã thêm bằng tay, việc này sẽ xóa chúng, hãy cài đặt lại nó bằng `skillshare install <source> --force` và cùng `--into`. Khi cập nhật cả bộ skill cục bộ không có `SKILL.md` ở thư mục gốc, các chỉnh sửa vẫn bị ghi đè và các file thêm vào vẫn bị xóa.

Với từng skill cài từ đường dẫn cục bộ (kể cả khi chọn bằng `-s`), `check` báo **modified** nếu bản đã cài khác với hash đã ghi. Dùng `check <name> --diff` để xem danh sách file thay đổi. Vì không có commit đã ghi, lệnh cập nhật bỏ qua skill này ngay cả khi có `--merge`. Hãy lưu các chỉnh sửa ở nơi khác trước khi dùng `update <name> --force` để ghi đè bản đã cài.

Dashboard tuân theo cùng rules đối với **Cập nhật tất cả** và **Cập nhật N mục đã chọn**. **Cập nhật** trong menu của hàng thư mục thay thế thư mục, như việc nêu tên nó.

`--dry-run` không tải xuống gì. Do đó bản xem trước của nó liệt kê thư mục của một repo là một thư mục sẽ được cập nhật ngay cả khi lần cập nhật sẽ bỏ qua nó vì repo không còn một trong các skill của nó.

## Skill plugin đã giải nén {#unpacked-plugin-skills}

Một skill mà một plugin đã giải nén thêm vào (được liệt kê dưới `bundles:`) được cập nhật cùng với plugin của nó, bằng `skillshare plugin update <name>`. `skillshare update` và `skillshare check` để nguyên nó: `--all` và `--group` bỏ qua nó, và việc nêu tên nó, hoặc nêu tên plugin, thất bại với một gợi ý đưa ra lệnh `plugin update` (hoặc `plugin check`). Một skill, nhóm hoặc tracked repo cùng tên với một plugin được phân giải trước. SKILL.md của nó cũng không thể được lưu từ dashboard: một skill đã chỉnh sửa không còn cập nhật cùng plugin của nó nữa.

## Cài đặt skill mới (`--discover`) {#discover}

`update` chỉ di chuyển các skill bạn đã có. Với `--discover`, nó cũng cài đặt các skill đã được thêm vào source repo của chúng kể từ lần cuối bạn cài đặt hoặc cập nhật từ đó:

```bash
skillshare check                      # Xem những gì mới ở upstream
skillshare update --all --discover    # Cập nhật mọi thứ và cài đặt các skill mới
skillshare update my-skill --discover # Chỉ quét source của my-skill
```

```text
$ skillshare update --all --discover
...

New upstream
✓ pptx  anthropics/skills · skills/pptx
✓ xlsx  anthropics/skills · skills/xlsx
! docx  anthropics/skills · skills/docx · name already in use
```

- **Những skill nào.** Cùng những skill mà [`check`](/docs/reference/commands/check#new-skills-upstream) liệt kê. Với `--all` hoặc `--group`, mọi source của các skill đang được cập nhật đều được quét; với các tên, chỉ các source của những skill đó.
- **Chúng đi đâu.** Mỗi skill cài đặt bên cạnh các skill đã được cài đặt từ source của nó, trong thư mục của chúng khi chúng dùng chung một thư mục, nếu không thì ở cấp cao nhất của skills source.
- **Bảo mật.** Mỗi skill đi qua cùng quá trình cài đặt và audit như `skillshare install`. Trong một terminal, các phát hiện ở hoặc trên ngưỡng sẽ hỏi có cài đặt bất kể thế nào hay không; không có terminal, hoặc với `--json`, chúng chặn skill, skill này được liệt kê là `✗` kèm phát hiện đầu tiên của nó (mọi phát hiện với `--audit-verbose`) và khiến lệnh thoát với mã khác 0. Các phát hiện dưới ngưỡng được liệt kê dưới các hàng, được nêu tên theo skill. `--skip-audit` và `-T` áp dụng như đối với một lần cập nhật. `--force` không ghi đè việc audit đối với các skill này; Next nêu tên một `skillshare install` cho mỗi skill bị chặn, lệnh này hiển thị các phát hiện và hỏi lại trong một terminal, hoặc cài đặt với `--force` một khi bạn đã đọc chúng.
- **Tên đã được dùng.** Một skill mà tên của nó đã bị một skill bạn đã có chiếm sẽ bị bỏ qua và được liệt kê; không có gì bị ghi đè.
- **Một lần.** Lần cập nhật di chuyển bản ghi của repo, vì vậy một skill đã được cài đặt, bị bỏ qua hoặc bị chặn không được đề xuất lại bởi lần `check` hoặc `update --discover` tiếp theo. Next nêu tên lệnh cài đặt cho một skill bị chặn, một skill mà việc cài đặt của nó thất bại, hoặc một skill mà lần chạy bị gián đoạn chưa cài tới; hãy cài đặt một skill bị bỏ qua bằng tay với `skillshare install`.

`--discover` không thể kết hợp với `--dry-run`. Nó áp dụng cho skill; agent và tracked repo không được quét.

## Dọn dẹp skill cũ (`--prune`) {#stale-skill-cleanup---prune}

Khi một repo upstream đổi tên hoặc gỡ một skill, hoặc gỡ `SKILL.md` khỏi thư mục của skill đó (ví dụ khi skill được tách thành các skill nhỏ hơn), `update` phát hiện nó là **cũ** và cảnh báo bạn:

```
Deleted upstream
! frontend/old-skill  stale — no longer in the upstream repository
  Run with --prune to remove them
```

Thêm `--prune` để tự động gỡ các skill cũ (chuyển vào trash, không bị xóa vĩnh viễn):

```bash
skillshare update --all --prune
```

`check` cũng báo cáo các skill cũ:

```bash
skillshare check --all
# ! old-skill  stale — no longer in the upstream repository
```

Một thư mục được cài đặt với nhiều skill chỉ cũ khi toàn bộ thư mục biến mất khỏi repo của nó. `--prune` sau đó chuyển tất cả vào trash. Nó để nguyên một thư mục bạn đã thay đổi cho đến khi bạn thêm `--force`, và một thư mục chứa một skill, một repo Git hoặc một liên kết tới một thư mục mà bạn đã thêm trong mọi trường hợp.

:::note Lưu ý
Các tracked repo (`_repo`) không bị ảnh hưởng bởi `--prune`. Khi một tracked repo gỡ một skill bên trong, `sync` tự động dọn dẹp các symlink mồ côi qua `PruneOrphanLinks`.
:::

## Cổng audit bảo mật {#security-audit-gate}

Trước khi công bố các bản cập nhật tracked, `update` audit một ứng viên cách ly. Bản checkout đang hoạt động và các target link hiện có tiếp tục phục vụ nội dung cũ cho đến khi được phê duyệt:

- **Tracked repo (`git pull`)** kéo và quét trong một bản checkout riêng tư ở ngưỡng đang hoạt động (`audit.block_threshold`, nếu không đặt thì mức của `audit.profile`, mặc định `CRITICAL`), sau đó công bố đúng commit đã audit mà không kéo upstream lần nữa
- **Skill thông thường (đường cài đặt lại)** dùng cùng chính sách ngưỡng
- Đối với mọi loại cập nhật, nhãn/điểm rủi ro được hiển thị cho ngữ cảnh xem xét

```
→ risk: LOW (12/100)
```

### Chế độ tương tác (TTY) {#interactive-mode}

Khi các phát hiện được phát hiện ở hoặc trên ngưỡng đang hoạt động, bạn được nhắc quyết định. Điều này áp dụng cho tracked repo, cho skill thông thường và cho agent, bao gồm mỗi skill của `update --all` và `update --group`:

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Source repository link detected — may be used for supply-chain redirects (SKILL.md:5)
? Apply anyway?   Yes   No
```

- **Yes** — Chấp nhận bản cập nhật bất chấp các phát hiện. Các phát hiện được ghi là đã chấp nhận (xem [Phát hiện đã chấp nhận](#accepted-findings)), vì vậy lần cập nhật tiếp theo của skill đó không hỏi về chúng nữa
- **No** (mặc định) — Loại bỏ ứng viên và in `Cancelled. Nothing was applied.`. Skill đã cài đặt hoặc bản checkout ở nguyên như cũ. Lệnh vẫn thoát với mã khác 0. Bản tóm tắt kết thúc của `update --all` và `update --group` đếm skill là đã từ chối thay vì liệt kê lại nó dưới các skill bị chặn

`--force` vẫn ghi đè mà không hỏi, và `--skip-audit` vẫn bỏ qua việc quét.

### Chế độ không tương tác (CI/CD) {#non-interactive-mode-cicd}

Không có terminal, và với `--json`, không có gì được hỏi: các phát hiện chặn sẽ từ chối ứng viên và lệnh thoát với mã khác 0. Các lỗi quét cũng để nguyên bản checkout đang hoạt động và siêu dữ liệu, kể cả với `--force`. Việc công bố không phải là một chuyển đổi nhiều file nguyên tử.

```bash
# Bỏ qua cổng audit khi bạn tin tưởng source
skillshare update --all --skip-audit
```

:::caution Thận trọng
`--skip-audit` tắt hoàn toàn việc quét bảo mật. Chỉ dùng nó khi bạn tin tưởng source hoặc có một quy trình audit bên ngoài. Nó không cho phép một tracked repo hoặc một skill toàn repo nhận một commit mới với một symlink dẫn ra ngoài repo hoặc vào thư mục `.git` của nó: lần cập nhật đó dừng với lỗi, và `--force` không ghi đè nó.
:::

### Phát hiện đã chấp nhận {#accepted-findings}

Khi bạn ghi đè cổng bằng `--force` (hoặc trả lời `y` tại lời nhắc), các phát hiện bạn đã chấp nhận được ghi trong `.metadata.json` dưới `audit_accepted`. Các lần cập nhật sau của cùng skill không còn chặn vì những phát hiện chính xác đó nữa, vì vậy bạn không phải lặp lại `--force` trong mỗi lần `update --all`. Thử lại cưỡng bức trên tab **Cập nhật** của dashboard ghi chúng theo cùng cách, và cả hai đều tôn trọng các phát hiện được chấp nhận từ bất kỳ phía nào. `skillshare audit --respect-accepted` và trang **Audit** của dashboard cũng tôn trọng chúng, và trang Audit có thể chấp nhận một phát hiện đơn lẻ hoặc rút lại một chấp nhận; xem [audit — Phát hiện đã chấp nhận](/docs/reference/commands/audit#accepted-findings).

```
  1 previously accepted finding skipped
```

Các khóa chấp nhận bỏ qua số dòng và bao gồm rule, file, văn bản khớp, và mọi bằng chứng riêng cho bộ phát hiện. Đối với `whitespace-padding`, nội dung đệm đã thay đổi tạo ra một khóa mới; các phát hiện mật độ dùng mọi nội dung file đủ điều kiện làm bằng chứng. Các phát hiện mới hoặc bằng chứng đã thay đổi sẽ chặn lại. Điều này phù hợp với các skill trích dẫn hợp lệ các chuỗi tấn công làm ví dụ (trình quét bảo mật, tài liệu red-team) trong khi vẫn bắt được các payload mới trong các phiên bản sau.

Bạn có thể ghi đè ngưỡng cho mỗi lệnh bằng `--audit-threshold`, `--threshold`, hoặc `-T`:

```bash
skillshare update _team-skills --threshold high
skillshare update --all -T h
```

## Tóm tắt thay đổi file (`--diff`) {#file-change-summary---diff}

Dùng `--diff` để xem tóm tắt thay đổi cấp file sau mỗi lần cập nhật:

```bash
skillshare update team-skills --diff
skillshare update --all --diff
```

Đối với **tracked repo**, diff dùng `git diff` và bao gồm thống kê cấp dòng:

```
Files changed
  ~ SKILL.md (+12 -3)
  + scripts/deploy.sh (+45 -0)
  - old-helper.sh (+0 -22)
  ~ utils/format.md (+5 -2)
```

Đối với **skill thông thường** (được cài đặt từ một source từ xa), diff so sánh hàm băm file trước và sau khi cài đặt lại:

```
Files changed
  ~ SKILL.md
  + new-helper.sh
```

Các dấu: `+` đã thêm, `-` đã xóa, `~` đã sửa. Hiển thị tối đa 20 file; các file bổ sung được tóm tắt là "... and N more file(s)".

## Xử lý xung đột {#handling-conflicts}

Nếu một tracked repo có các thay đổi chưa commit:

```bash
# Tùy chọn 1: Commit các thay đổi của bạn trước
cd ~/.config/skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update _team-skills

# Tùy chọn 2: Loại bỏ và buộc cập nhật
skillshare update _team-skills --force
```

`--merge` không áp dụng ở đây: một repo với các thay đổi của chính nó được để nguyên và `update` nói như vậy, kể cả với `--all`. `--force` loại bỏ mọi thay đổi chưa commit trong repo và cũng cho các phát hiện audit đi qua. Nó giữ các commit bạn đã thực hiện trong repo và chưa đẩy, và hợp nhất upstream vào chúng, như `update` làm mà không có nó. Nếu cả hai cùng thay đổi cùng các dòng, `update` không thay đổi gì, nêu tên các file, và thoát với lỗi, kể cả với `--all`; hãy hợp nhất chúng bằng git trong bản checkout. Không có các commit như vậy, `--force` chuyển repo tới upstream ngay cả khi upstream đã viết lại lịch sử của nó.

Các thay đổi chưa commit vốn đã là các file upstream không ngăn việc cập nhật. Điều này xảy ra khi một công cụ sync file như Syncthing mang các file của repo tới một máy khác nhưng không mang `.git` của nó. `update` tải và so sánh toàn bộ bản checkout với upstream. Nếu mọi file đều khớp, không có gì được dàn dựng, và bản checkout không có commit của riêng nó, nó audit commit mới, chuyển nhánh tới đó mà không ghi file nào, và báo cáo repo là đã cập nhật. Nếu không, việc từ chối liệt kê các thay đổi của chính bạn trước và đánh dấu phần còn lại là `(already matches upstream)`. `--dry-run` không tải, vì vậy nó báo cáo một repo như vậy là có các thay đổi chưa commit. Nếu audit chặn, các file ở lại trong bản checkout, vì công cụ khác đã đặt chúng ở đó.

Nếu skillshare không thể đọc trạng thái git của repo, việc cập nhật thất bại đối với repo đó với `failed to check git status`; `--force` bỏ qua việc kiểm tra.

Một tracked repo ghi lại nhánh nó được sao chép trên đó: nhánh được nêu tên với `--branch`, hoặc nhánh mặc định của remote. Khi bản checkout của nó ở trên một nhánh khác hoặc một HEAD rời, `update` không kéo, vì việc kéo sẽ hợp nhất upstream vào nhánh bạn đã checkout. Nó bỏ qua repo kèm lý do, chẳng hạn `checked out feature, tracking main`, và thoát với lỗi. Điều này đúng với `--all` và với `--force`, và `--dry-run` báo cáo repo theo cùng cách. Hãy chuyển lại và cập nhật lại:

```bash
cd ~/.config/skillshare/skills/_team-skills
git switch main
skillshare update _team-skills
```

`install --track --update` từ chối repo theo cùng cách, tab **Cập nhật** của dashboard bỏ qua nó với cùng lý do, và [`check`](./check.md) báo cáo nó là lỗi. Danh sách tracked repo của dashboard hiển thị nhánh mỗi repo ghi lại và đánh dấu một repo như vậy là **Ở nhánh khác**. Một repo mà siêu dữ liệu của nó không ghi nhánh nào tiếp tục đi theo nhánh nó đã checkout.

Một skill được cài đặt từ một repo được bảo vệ theo cùng cách. Khi các file của nó không còn khớp với các file được ghi tại thời điểm cài đặt, `update` bỏ qua nó và báo cáo `local changes since install`; `skillshare check` liệt kê nó là đã sửa, và `skillshare check <name> --diff` hiển thị những gì bạn đã thay đổi. Hãy sao chép các chỉnh sửa của bạn đi nơi khác nếu bạn muốn giữ chúng, sau đó loại bỏ chúng:

```bash
skillshare update my-skill --force
```

Khi bạn chỉ định `-g` hoặc `-p`, các lệnh do `update` và `check` gợi ý giữ nguyên phạm vi đó. Trong một dự án, dùng `skillshare update my-skill --force -g` để chỉ bỏ các chỉnh sửa toàn cục. Nếu bỏ `-g`, các chỉnh sửa của dự án sẽ bị bỏ thay vào đó.

Để giữ các chỉnh sửa của bạn và cũng nhận các thay đổi upstream, hãy dùng `--merge` thay vào đó; xem [Hợp nhất thay đổi từ upstream](#merging-upstream-changes).

Trên tab **Cập nhật** của dashboard, skill hiển thị **Đã sửa cục bộ** và một nút **Xem thay đổi** hiển thị các thay đổi của nó và cung cấp **Hợp nhất** hoặc **Buộc ghi đè chỉnh sửa cục bộ**; bạn cũng có thể đánh dấu **Buộc ghi đè chỉnh sửa cục bộ** trước khi cập nhật nó, hoặc dùng **Hợp nhất** hoặc **Thử lại cưỡng bức** trên hàng bị bỏ qua. Việc cập nhật nó từ trang riêng của skill hiển thị các thay đổi và cung cấp **Hợp nhất** bên cạnh việc loại bỏ chúng. `update --dry-run` báo cáo skill là một skill nó sẽ bỏ qua, dù bạn nêu tên nó hay dùng `--all`. Nó không kiểm tra upstream, vì vậy bản xem trước không thể cho biết skill nào trong các skill còn lại đã thay đổi hoặc bị xóa ở đó. Một skill đã sửa cũng đã bị xóa ở upstream được giữ lại cho đến khi bạn thêm `--force`, kể cả với `--prune`.

`update` và `install --force` từ chối thay thế một skill mà thư mục của nó chứa một skill khác được cài đặt riêng, vì việc thay thế thư mục sẽ xóa nó. Nếu một plugin đã giải nén skill bên trong, hãy giải nén plugin lại với một `--into` khác, sau đó dùng `skillshare move` trên mọi bản sao đã chỉnh sửa còn sót lại. Nếu thư mục bên trong là một tracked repo, hãy đẩy hoặc sao chép các thay đổi của bạn trong đó, gỡ cài đặt nó, và cài đặt lại nó bên ngoài skill. Nếu không, hãy chuyển skill bên trong ra ngoài bằng `skillshare move`.

Một agent đã chỉnh sửa kể từ khi cài đặt cũng được bảo vệ. Khi một phiên bản mới hơn sẽ ghi đè các chỉnh sửa, việc cập nhật bị bỏ qua: `skillshare check agents` báo cáo agent với `update available upstream`, và `update agents` liệt kê nó dưới **Đã sửa cục bộ**. Hợp nhất bằng `skillshare update agents <name> --merge`, hoặc trên dashboard dùng **Hợp nhất** hoặc **Thử lại cưỡng bức** trên hàng bị bỏ qua, hoặc cập nhật từ trang riêng của agent. Một agent được cài đặt từ một thư mục cục bộ không có phiên bản đã ghi để hợp nhất từ đó: để thay thế các chỉnh sửa của bạn, hãy chạy `skillshare update agents <name> --force`, hoặc dùng **Thử lại cưỡng bức** trên dashboard. `update agents --force` khôi phục phiên bản từ upstream ngay cả khi upstream không thay đổi.

Dùng `skillshare update agents <name> --force --dry-run` để xem trước các chỉnh sửa sẽ bị loại bỏ. Git đặt lại toàn bộ kho lưu trữ đang theo dõi, nên lệnh sẽ dừng nếu các file được theo dõi ngoài phạm vi đã chọn có thay đổi chưa commit. Hãy commit hoặc stash các thay đổi đó trước. Quá trình cập nhật cũng dừng nếu thao tác này sẽ ghi đè một file chưa được theo dõi, kể cả file mà Git bỏ qua.

### Hợp nhất thay đổi từ upstream {#merging-upstream-changes}

`--merge` kết hợp các chỉnh sửa của bạn với của upstream thay vì chọn một. Nó tải commit mà skill hoặc agent được cài đặt tại đó và dùng nó làm cơ sở của một lần hợp nhất 3 chiều, từng file một, như `git merge`:

```text
$ skillshare update my-skill --merge
✓ Update    my-skill · merged local changes · from github.com/team/skills/my-skill
```

- Một file chỉ bạn thay đổi giữ phiên bản của bạn, một file chỉ upstream thay đổi nhận phiên bản của upstream, và một file cả hai cùng thay đổi được hợp nhất từng dòng.
- Khi cả hai phía cùng thay đổi cùng các dòng, xóa một file phía kia đã thay đổi, hoặc thay đổi cùng một file nhị phân, không có gì được ghi. Skill ở nguyên như cũ, `update` liệt kê các file xung đột và thoát với lỗi, và bạn có thể giải quyết bằng tay hoặc loại bỏ các chỉnh sửa của bạn bằng `--force`.
- Sau một lần hợp nhất sạch, skill vẫn khác với những gì upstream đã công bố, vì vậy nó vẫn **đã sửa**: một lần `update` thuần tiếp tục bỏ qua nó, và lần `update --merge` tiếp theo hợp nhất từ phiên bản mới.
- Khi upstream không thay đổi gì trong skill, các file được để nguyên và skill được báo cáo là mới nhất.
- Chỉ các file tham gia. Một symlink tới một thư mục hoặc một thư mục trống bạn đã thêm vào skill không được giữ, như với mọi lần cập nhật.
- Một skill không có thay đổi cục bộ được cập nhật bình thường. `--merge` không áp dụng cho tracked repo (`_repo`): hãy commit các thay đổi của bạn ở đó và để `git pull` hợp nhất chúng.

`update --all --merge` và `update --group <name> --merge` hợp nhất mọi skill đã sửa và cập nhật phần còn lại; những skill xung đột được liệt kê dưới **Chưa hợp nhất**. `--merge` cần commit đã cài đặt để tái tạo cơ sở: một skill mà các file đã ghi của nó không thể được tái tạo từ đó thất bại với `cannot rebuild the installed version to merge against`. Một skill phía sau một [followed source link](../targets/configuration.md#follow_source_links) là bản checkout của chính bạn; hãy hợp nhất ở đó bằng git.

## Sau khi cập nhật {#after-updating}

Chạy `skillshare sync` để phân phối các thay đổi tới mọi target:

```bash
skillshare update --all --diff   # Cập nhật với tóm tắt thay đổi cấp file
skillshare sync
```

## Chế độ dự án {#project-mode}

Cập nhật skill và tracked repo trong dự án:

```bash
skillshare update pdf -p              # Cập nhật một skill (cài đặt lại)
skillshare update a b c -p            # Cập nhật nhiều skill
skillshare update --group frontend -p # Cập nhật mọi thứ trong một nhóm
skillshare update team-skills -p      # Cập nhật tracked repo (git pull)
skillshare update --all -p            # Cập nhật mọi thứ
skillshare update --all -p --dry-run  # Xem trước
skillshare update --all -p --diff     # Cập nhật với tóm tắt thay đổi file
skillshare update --all -p --skip-audit  # Bỏ qua cổng audit bảo mật
```

### Cách hoạt động {#how-it-works}

| Loại | Phương pháp | Được phát hiện bởi |
|------|--------|-------------|
| **Tracked repo** (`_repo`) | `git pull` | Thư mục có tiền tố `_` với một thư mục `.git/` |
| **Skill từ xa** (có siêu dữ liệu) | Cài đặt lại từ source khi upstream thay đổi | Được liệt kê trong `.metadata.json` |
| **Cài đặt đường dẫn cục bộ** | Sao chép lại từ đường dẫn đã ghi | Được liệt kê trong `.metadata.json` với `type: local` |
| **Skill cục bộ** | Bị bỏ qua | Không được liệt kê trong `.metadata.json` |

Tiền tố `_` là tùy chọn, kể cả trên đoạn đường dẫn cuối cùng — `skillshare update team-skills -p` tự động phát hiện `_team-skills`, và `skillshare update devops/team-skills -p` tìm thấy một repo được cài đặt với `--into devops` tại `devops/_team-skills`.

### Lockfile {#lockfile}

`update -p` là cách một commit đã pin tiến lên phía trước. Mỗi skill hoặc tracked repo đáp xuống một commit mới có mục của nó trong `.skillshare/skills.lock.json` được viết lại; các skill không thay đổi giữ pin của chúng. Hãy commit lockfile để đồng đội nhận cùng commit trong lần `skillshare install -p` tiếp theo của họ. Xem [Lockfile](/docs/understand/project-skills#lockfile).

`update agents --all -p` làm điều tương tự cho agent trong `.skillshare/agents.lock.json`: xem [Chia sẻ agent của dự án với đội nhóm](/docs/understand/agents#share-project-agents).

### Xử lý xung đột {#handling-conflicts-1}

Các tracked repo với các thay đổi chưa commit bị chặn theo mặc định, trừ khi mọi file đã khớp với upstream, như trong chế độ toàn cục:

```bash
# Tùy chọn 1: Commit các thay đổi trước
cd .skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update team-skills -p

# Tùy chọn 2: Loại bỏ và buộc cập nhật
skillshare update team-skills -p --force
```

Nếu skillshare không thể đọc trạng thái git của repo, việc cập nhật thất bại đối với repo đó với `failed to check git status`; `--force` bỏ qua việc kiểm tra.

Một tracked repo đang checkout trên một nhánh khác với nhánh nó ghi lại bị bỏ qua, như trong [chế độ toàn cục](#handling-conflicts).

### Quy trình điển hình {#typical-workflow}

```bash
skillshare update --all -p
skillshare sync
git add .skillshare/ && git commit -m "Update remote skills"
```

## Xem thêm {#see-also}

- [install](/docs/reference/commands/install) — Cài đặt skill
- [upgrade](/docs/reference/commands/upgrade) — Nâng cấp CLI và skill tích hợp sẵn
- [sync](/docs/reference/commands/sync) — Sync tới các target
- [Skill của dự án](/docs/understand/project-skills) — Khái niệm chế độ dự án
