---
sidebar_position: 3
description: Tài liệu tham chiếu cho skillshare check, lệnh báo cáo các bản cập nhật khả dụng cho tracked repos và skill đã cài đặt mà không áp dụng chúng, kèm trạng thái thoát, đầu ra JSON và diff chỉnh sửa cục bộ.
---

# check

Kiểm tra các bản cập nhật khả dụng cho tracked repos và skill đã cài đặt mà không áp dụng thay đổi.

```bash
skillshare check                      # Kiểm tra mọi repo và skill
skillshare check my-skill             # Kiểm tra một skill
skillshare check ./my-skill           # Chỉ kiểm tra skill ở cấp cao nhất của source
skillshare check a b c                # Kiểm tra nhiều skill
skillshare check --group frontend     # Kiểm tra mọi skill trong frontend/
skillshare check x -G backend         # Kết hợp tên và nhóm
skillshare check --json               # Đầu ra đọc được bằng máy
skillshare check my-skill --diff      # Xem bạn đã sửa gì trong một skill kể từ khi cài đặt
```

## Khi nào nên dùng {#when-to-use}

### Trước khi cập nhật {#before-updating}

Xem trước những gì sẽ thay đổi trước khi chạy `update`:

```bash
skillshare check         # Xem mục nào có bản cập nhật
skillshare update --all  # Áp dụng các bản cập nhật
skillshare sync          # Phân phối thay đổi
```

### Pipeline CI/CD {#cicd-pipeline}

Kiểm tra skill đã cũ trong CI:

```bash
result=$(skillshare check --json)
# Phân tích JSON để phát hiện skill lỗi thời
```

## Trạng thái thoát {#exit-status}

`check` thoát với mã `1` nếu bất kỳ mục nào được kiểm tra có trạng thái `error` (ví dụ: remote không truy cập được hoặc source cục bộ bị thiếu). Chỉ riêng các bản cập nhật khả dụng, mục đã cũ và sửa đổi cục bộ không gây thất bại. Với `--json`, stdout vẫn chứa đầy đủ kết quả; hãy kiểm tra `status` và `message` của từng mục để biết chi tiết. Khi các tên hoặc nhóm bạn truyền vào không khớp với mục nào để kiểm tra, `check` thoát với mã `1`; với `--json`, nó in `{"error": "..."}` thay cho kết quả. Với `--json`, một tên bị bỏ qua trong khi các tên khác được kiểm tra sẽ được liệt kê trong mảng `warnings` của kết quả. Mọi thất bại khác với `--json`, chẳng hạn tổ hợp flag không hợp lệ hoặc thiếu config, đều được báo cáo dưới dạng cùng đối tượng `error`. Trong chế độ dự án, việc kiểm tra skill cũng thoát với mã `1`, trước khi kiểm tra bất cứ thứ gì, khi không đọc được `.skillshare/skills.lock.json`.

Truyền `--exit-code` để cũng thoát với mã `1` khi mọi mục đều kiểm tra được nhưng có thứ chưa cập nhật: một bản cập nhật khả dụng, một skill đã cũ hoặc đã sửa cục bộ, hoặc một tracked repo đang tụt lại, có thay đổi chưa commit, hoặc bị thiếu. Chỉ các mục có trạng thái `local` (không có gì để so sánh) bị loại trừ; một skill cài đặt từ đường dẫn cục bộ mà source của nó đã thay đổi là một bản cập nhật khả dụng và được tính. Điều tương tự áp dụng cho `check agents` và `check --all`, trong đó một agent có file đã thay đổi kể từ khi cài đặt cũng được tính. Nó hoạt động với `--json` và không thể kết hợp với `--diff`.

## Lệnh làm gì {#what-it-does}

`check` kiểm tra thư mục source của bạn và báo cáo trạng thái cập nhật cho:

1. **Tracked repos** — Lấy dữ liệu (fetch) từ origin, cho biết bạn đang tụt lại bao nhiêu commit. Một repo đang checkout ở nhánh khác với nhánh nó ghi nhận sẽ báo cáo `"status": "error"` kèm thông điệp như `checked out feature, tracking main`, vì [`update`](./update.md#handling-conflicts) bỏ qua nó. Ngược lại, một [checkout được liên kết](./link.md) báo cáo `"status": "local"` khi nó không ở nhánh đã ghi nhận, hoặc khi nó sạch và origin không có nhánh cùng tên. Thông điệp của nó khi đó cho biết lý do, chẳng hạn `not checked: checked out feature, tracking main`, và đây không phải thất bại
2. **Skill đã cài đặt (có metadata)** — So sánh phiên bản đã cài đặt với HEAD của remote. Khi chúng khác nhau, một skill cài đặt từ thư mục con của repo vẫn được coi là cập nhật nếu thư mục con đó không thay đổi
3. **Skill đã cũ (stale)** — Phát hiện skill mà thư mục con của chúng, hoặc `SKILL.md` trong đó, đã bị xóa khỏi repo thượng nguồn
4. **Skill đã sửa cục bộ** — So sánh các file của một skill cài đặt từ repo với các file đã ghi nhận lúc cài đặt, và báo cáo `"status": "modified"` khi bạn đã sửa, thêm hoặc xóa bất kỳ file nào trong số đó
5. **Cài đặt từ đường dẫn cục bộ** — So sánh các file tại đường dẫn bạn đã cài đặt từ đó với các file đã ghi nhận lúc cài đặt (xem [Cài đặt từ đường dẫn cục bộ](#local-path-installs))
6. **Skill cục bộ** — Đánh dấu skill không có metadata cài đặt là "local source" (không có gì để so sánh)
7. **Kiểm tra `targets` ở cấp skill** — Cảnh báo về tên target không xác định trong trường frontmatter `targets` của SKILL.md
8. **Skill mới ở thượng nguồn** — Liệt kê skill được thêm vào một source repo kể từ lần gần nhất bạn cài đặt hoặc cập nhật từ đó (xem [Skill mới ở thượng nguồn](#new-skills-upstream))
9. **Skill từ kho lưu trữ HTTPS** — Tải xuống mỗi URL đã ghi nhận một lần và so sánh các file mỗi skill đã được cài đặt cùng với các file của thành viên của nó hiện tại, để một kho lưu trữ được đóng gói lại hoặc thay đổi ở thành viên khác không bị báo cáo; một thành viên bị thiếu khỏi kho lưu trữ là lỗi; `check <name> --diff` liệt kê các file đã thay đổi mà không có diff từng dòng. Một skill cài đặt từ URL có query không có URL đã ghi nhận và không được kiểm tra
10. **Skill đi kèm một CLI** — Không được kiểm tra, vì chỉ [`update`](./update.md#cli-skills) mới chạy lệnh; hàng đó cho biết là lệnh nào

Khác với `update`, `check` không bao giờ sửa đổi bất kỳ file nào.

## Cài đặt từ đường dẫn cục bộ {#local-path-installs}

Với từng skill cài từ đường dẫn cục bộ (kể cả khi chọn bằng `-s`), `check` báo **modified** nếu bản đã cài khác với hash đã ghi. Dùng `check <name> --diff` để xem danh sách file thay đổi. Vì không có commit đã ghi, lệnh cập nhật bỏ qua skill này ngay cả khi có `--merge`. Hãy lưu các chỉnh sửa ở nơi khác trước khi dùng `update <name> --force` để ghi đè bản đã cài.

Một skill cài đặt từ một thư mục trên đĩa (`skillshare install /path/to/skill`) ghi nhận đường dẫn đó và hash của mọi file nó đã sao chép. `check` tính lại hash các file tại đường dẫn đó và báo cáo:

- **up to date** — các file khớp với những gì đã cài đặt
- **update available** — một file đã bị thay đổi, thêm hoặc loại bỏ tại đường dẫn source
- **error** — đường dẫn source không còn tồn tại (`local source not found: <path>`)

Điều này hữu ích cho các skill mà một ứng dụng khác phân phối và cập nhật, chẳng hạn một skill bên trong gói ứng dụng:

```bash
skillshare install /Applications/Surge.app/Contents/Resources/Skills/surge

# Sau khi ứng dụng cập nhật:
skillshare check surge     # → Update available
skillshare update surge    # Sao chép lại từ đường dẫn và chạy audit bảo mật
skillshare sync
```

Các skill cài đặt trước khi hash file được ghi nhận vẫn giữ trạng thái "local source" cho đến khi chúng được cập nhật hoặc cài đặt lại. Trong chế độ dự án, một đường dẫn tương đối (chẳng hạn `./vendor/my-skill`) được phân giải theo gốc dự án.

Khi dashboard hoặc `install -s` chọn gốc của một thư mục cũng chứa skill con, nó chỉ sao chép `SKILL.md` của gốc đó. `check` khi đó chỉ so sánh `SKILL.md`, và `update` chỉ sao chép lại `SKILL.md`.

Skill và agent được chọn từ một thư mục cục bộ (`skillshare install ./pack -s pdf -a tutor`, hoặc được chọn trong dashboard) được so sánh với chính các file của chúng trong thư mục đó. Skill lồng bên trong một skill đã chọn không phải một phần của nó: `check` bỏ qua chúng và `update` không đưa chúng vào.

## Skill mới ở thượng nguồn {#new-skills-upstream}

Một skill được tính là mới khi nó hiện có trong source repo, chưa được cài đặt, và không có trong repo đó lần gần nhất bạn cài đặt hoặc cập nhật từ đó. `check` liệt kê các skill này trong mục **New upstream** và tính chúng vào dòng cuối; `skillshare update --all --discover` cài đặt chúng (xem [Cài đặt skill mới](/docs/reference/commands/update#discover)).

Mỗi lần cài đặt và cập nhật một skill đều ghi nhận các skill repo của nó chứa tại thời điểm đó. `check` so sánh danh sách hiện tại của repo với bản ghi đó, vì vậy:

- Một skill bạn đã bỏ qua khi cài đặt từ một repo có nhiều skill thì không phải mới: repo đã có nó.
- Một source được cài đặt trước khi bản ghi này tồn tại sẽ không báo cáo gì cho đến lần tiếp theo bạn cài đặt hoặc cập nhật từ đó.
- Cập nhật mà không có `--discover` sẽ dịch chuyển bản ghi, nên các skill đó không được liệt kê lại.
- Tracked repos (`_repo`) và agent không thuộc phạm vi này: một tracked repo checkout mọi skill trong đó.
- Một skill chỉ truy cập được qua symlink không được báo cáo bởi cả `check` lẫn `--discover`.

`check` tìm thấy chúng từ danh sách repo mà nó đã lấy cho việc kiểm tra cập nhật, nên nó không tạo thêm yêu cầu nào, và nó không bao giờ cài đặt bất cứ thứ gì. Skill mới không được tính cho `--exit-code`.

## Đầu ra mẫu {#example-output}

```
$ skillshare check
! _shared-rules   3 commits behind
! _design-system  uncommitted changes · 2 commits behind
! commit          update available · github.com/anthropics/skills
! old-helper      stale — no longer in the upstream repository

New upstream
  pptx  anthropics/skills · skills/pptx
  xlsx  anthropics/skills · skills/xlsx

! Updates available for 1 repo, 1 skill, 2 up to date, 1 local skipped, 1 stale, 1 repo with uncommitted changes, 2 new upstream · 3.4s

Next
  skillshare update --all            pull the updates
  skillshare update --all --prune    remove stale skills
  skillshare update --all --discover also install the 2 new skills
```

## Kiểm tra skill cụ thể {#check-specific-skills}

Bạn có thể kiểm tra một hoặc nhiều skill theo tên thay vì quét mọi thứ:

```bash
skillshare check my-skill                # Một skill
skillshare check skill-a skill-b         # Nhiều skill
```

Với `follow_source_links: true`, bạn cũng có thể kiểm tra một followed Git checkout theo tên liên kết của nó, ví dụ `skillshare check _dev-skills`.

Dùng `--group` / `-G` để kiểm tra mọi skill có thể cập nhật trong một thư mục nhóm:

```bash
skillshare check --group frontend        # Mọi skill dưới frontend/
skillshare check -G frontend -G backend  # Nhiều nhóm
skillshare check my-skill -G frontend    # Kết hợp tên và nhóm
```

Nếu một tên vị trí khớp với một thư mục nhóm (không phải chính repo hay skill), nó sẽ tự động được mở rộng:

```bash
skillshare check frontend               # Tự động phát hiện là nhóm
```

Skill không có metadata (chỉ cục bộ) bị bỏ qua khi mở rộng nhóm.

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--all` | Kiểm tra cả agent lẫn skill. Không thể kết hợp với tên hoặc `--group` |
| `--group`, `-G` `<name>` | Kiểm tra mọi skill có thể cập nhật trong một nhóm (có thể lặp lại) |
| `--project`, `-p` | Kiểm tra skill cấp dự án (`.skillshare/`) |
| `--global`, `-g` | Kiểm tra skill toàn cục (`~/.config/skillshare`) |
| `--json` | Đầu ra dạng JSON (cho script/CI) |
| `--diff` | Đối với các skill được nêu tên, hiển thị mỗi file đã thay đổi kể từ khi cài đặt dưới dạng diff từng dòng so với phiên bản đã cài đặt. Cần một tên hoặc `--group`; không thể kết hợp với `--json` |
| `--exit-code` | Thoát với mã `1` khi có bất cứ thứ gì chưa cập nhật (cho CI). Không thể kết hợp với `--diff` |
| `--help`, `-h` | Hiển thị trợ giúp |

:::tip Tự động phát hiện
Nếu cả `--project` lẫn `--global` đều không được chỉ định, skillshare tự động phát hiện: nếu `.skillshare/config.yaml` tồn tại trong thư mục hiện tại, nó mặc định dùng chế độ dự án; nếu không thì chế độ toàn cục.
:::

## Đầu ra JSON {#json-output}

```bash
skillshare check --json
```

```json
{
  "tracked_repos": [
    {"name": "_team-skills", "status": "up_to_date", "behind": 0, "branch": "main"},
    {"name": "_shared-rules", "status": "behind", "behind": 3, "branch": "develop"}
  ],
  "skills": [
    {"name": "pdf", "source": "anthropics/skills", "version": "a1b2c3d",
     "status": "up_to_date", "installed_at": "2024-06-01T10:00:00Z"},
    {"name": "commit", "source": "anthropics/skills", "version": "x9y8z7w",
     "status": "update_available", "installed_at": "2024-05-15T08:30:00Z"},
    {"name": "old-helper", "source": "anthropics/skills", "version": "d4e5f6g",
     "status": "stale", "installed_at": "2024-03-10T09:00:00Z"},
    {"name": "my-review", "source": "anthropics/skills", "version": "a1b2c3d",
     "status": "modified", "installed_at": "2024-06-01T10:00:00Z",
     "message": "local changes since install"},
    {"name": "local-skill", "source": "", "version": "",
     "status": "local", "installed_at": "2024-04-20T12:00:00Z"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

`new_skills` liệt kê các [skill được thêm ở thượng nguồn](#new-skills-upstream) và là `[]` khi không có skill nào. Mỗi mục có `name` của skill, URL clone của repo dưới dạng `source`, và thư mục của nó trong repo dưới dạng `path` (`.` đối với skill ở gốc repo); `branch` được thêm khi source không ở nhánh mặc định của nó.

Skill có `"status": "error"` bao gồm trường `message` khi lý do đã biết, ví dụ `"message": "local source not found: /path/to/skill"`.

## Chỉ báo trạng thái {#status-indicators}

| Biểu tượng | Ý nghĩa |
|------|---------|
| `✓` | Đã cập nhật |
| `⬇` | Có bản cập nhật (tracked repo: tụt lại số commit; skill: phiên bản mới hơn) |
| `⚠` | Đã cũ — thư mục con hoặc `SKILL.md` trong đó bị xóa hoặc đổi tên ở thượng nguồn |
| `!` | Có thay đổi chưa commit (tracked repo) hoặc thay đổi cục bộ kể từ khi cài đặt (skill) |
| `•` | Source cục bộ (không có metadata cài đặt để so sánh) |

:::info Skill đã cũ
Khi thư mục con của một skill bị đổi tên hoặc xóa ở thượng nguồn, hoặc không còn `SKILL.md` vì skill đã được tách thành các skill nhỏ hơn, `check` báo cáo nó là **stale**. Dùng `update --prune` để dọn dẹp các skill đã cũ.
:::

:::info Skill cài từ Git đã sửa cục bộ
Một skill bạn đã sửa sau khi cài đặt được báo cáo là **modified**, ngay cả khi thượng nguồn có phiên bản mới hơn; `message` của nó khi đó kết thúc bằng `update available upstream` và `--json` đặt `"upstream_changed": true`. `update` để yên nó cho đến khi bạn chạy `skillshare update <name> --merge`, lệnh giữ thay đổi của bạn và hợp nhất thay đổi của thượng nguồn vào chúng, hoặc `skillshare update <name> --force`, lệnh loại bỏ thay đổi của bạn và cài đặt lại nó. File metadata của hệ điều hành (`.DS_Store`, `Thumbs.db`, `desktop.ini`) không tính là thay đổi cục bộ.

Để xem thay đổi trước, chạy `skillshare check <name> --diff`. Nó lấy commit mà skill đã được cài đặt tại đó, nên diff chỉ cho thấy các sửa đổi của bạn ngay cả khi thượng nguồn đã đi tiếp:

```
! my-skill  2 files changed since install
            modified SKILL.md
                # My Skill
              - Run the tests.
              + Run the tests with -race.
            added NOTES.md
              + my notes
```
:::

:::tip Nhận biết monorepo
Đối với skill cài đặt từ một thư mục con, `check` chỉ báo cáo "update available" khi thư mục cụ thể đó thay đổi — không phải khi các phần không liên quan của repo có commit mới. Đối với một skill cài đặt qua liên kết tới một thư mục, chẳng hạn `.agents/skills/<name>`, đó là thư mục mà liên kết dẫn tới.
:::

## Chế độ dự án {#project-mode}

```bash
skillshare check -p                    # Kiểm tra mọi skill của dự án
skillshare check -p my-skill           # Kiểm tra skill dự án cụ thể
skillshare check -p --group frontend   # Kiểm tra nhóm của dự án
skillshare check -p --json             # Đầu ra JSON cho dự án
```

## Hỗ trợ agent {#agent-support}

`skillshare check agents` giới hạn việc kiểm tra chỉ ở agent, báo cáo độ lệch và trạng thái cập nhật cho các file `.md` trong thư mục source agent:

```bash
skillshare check agents              # Kiểm tra mọi agent
skillshare check agents reviewer -G team  # Kiểm tra một agent cộng mọi agent trong team/
skillshare check agents --json       # Đầu ra JSON cho agent
skillshare check agents -p           # Kiểm tra agent của dự án
skillshare check --all               # Kiểm tra skill và agent cùng nhau
```

Tên và `--group` chọn agent như trong [`update agents`](/docs/reference/commands/update): mỗi agent khớp bởi một trong hai được kiểm tra một lần, và một tên hoặc nhóm không khớp với agent nào khiến lệnh thoát với mã `1` trước khi bất cứ thứ gì được kiểm tra.

Mỗi agent được so sánh với nhánh hoặc thư mục cục bộ mà nó đã được cài đặt từ đó. Khi nhánh đó đã đi tiếp nhưng file của agent không thay đổi, agent vẫn được coi là cập nhật. Một agent bạn đã sửa kể từ khi cài đặt được báo cáo là đã lệch (drifted); khi thượng nguồn cũng có phiên bản mới hơn, `message` của nó kết thúc bằng `update available upstream`, `--json` đặt `"upstreamChanged": true`, và `skillshare update agents <name> --merge` hợp nhất nó. Một agent mà source đã ghi nhận bị mất bởi một lần `update agents` trước đó báo cáo `error` và yêu cầu bạn cài đặt lại nó; xem [Khắc phục sự cố](/docs/troubleshooting/common-errors#agent-source-lost).

Không có đối số `agents` hoặc `--all`, `check` chỉ hoạt động trên skill (hành vi mặc định). Xem [Agent](/docs/understand/agents) để biết bối cảnh.

Truyền `--all` để kiểm tra skill và agent trong một lần chạy. Đầu ra văn bản có mục Skills và mục Agents, `--json` thêm mảng `agents` bên cạnh `tracked_repos` và `skills`, và `--exit-code` tính cả hai. `--all` không thể kết hợp với tên hoặc `--group`.

## Xem thêm {#see-also}

- [update](/docs/reference/commands/update) — Áp dụng các bản cập nhật
- [list](/docs/reference/commands/list) — Xem skill đã cài đặt
- [status](/docs/reference/commands/status) — Hiển thị trạng thái sync
- [Agent](/docs/understand/agents) — Khái niệm về agent
