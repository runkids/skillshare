---
sidebar_position: 3
description: Tài liệu tham chiếu cho skillshare uninstall, lệnh chuyển skill, nhóm hoặc tracked repo từ source vào trash trong 7 ngày.
---

# uninstall

Gỡ một hoặc nhiều skill hoặc tracked repo khỏi thư mục source. Skill được chuyển vào trash và giữ trong 7 ngày trước khi tự động dọn dẹp.

Một skill hoặc tracked repo không có thư mục tại đây sẽ chỉ bị gỡ dưới dạng siêu dữ liệu; xem [Skill không có thư mục](#skills-without-a-folder) và [Tracked repos](#tracked-repositories).

```bash
skillshare uninstall my-skill              # Gỡ một skill
skillshare uninstall ./my-skill            # Chỉ gỡ skill ở cấp cao nhất của source
skillshare uninstall a b c --force         # Gỡ nhiều skill cùng lúc
skillshare uninstall --all                 # Gỡ mọi skill đang bật
skillshare uninstall --group frontend      # Gỡ mọi skill trong một nhóm
skillshare uninstall team-repo             # Gỡ tracked repo (tiền tố _ là tùy chọn)
```

Với `./name`, thư mục `name` ở cấp cao nhất của source được ưu tiên hơn tracked repo `_name`.

## Khi nào nên dùng {#when-to-use}

- Gỡ các skill bạn không còn cần (chúng chuyển vào trash trong 7 ngày)
- Dọn dẹp một tracked repo bạn đã ngừng dùng
- Gỡ hàng loạt toàn bộ một nhóm skill cùng lúc
- Gỡ **mọi** skill đang bật cùng lúc bằng `--all`

```text
$ skillshare uninstall css-review
  frontend/css-review  ~/.config/skillshare/skills/frontend/css-review · 1 file
✓ Uninstall frontend/css-review → trash, kept 7 days

Next
  skillshare sync --global                      remove it from claude, cursor
  skillshare trash restore frontend/css-review  undo
```

## Lệnh làm gì {#what-happens}

```mermaid
flowchart TD
    TITLE["skillshare uninstall"]
    S1["1. Phân giải các target"]
    S2["2. Kiểm tra trước"]
    S3["3. Xác nhận và chuyển vào trash"]
    TITLE --> S1 --> S2 --> S3
```

Các thư mục bên trong source trở nên trống do việc này cũng bị gỡ. Chính thư mục source luôn ở lại.

Khi gỡ skill cuối cùng dùng [lệnh cài đặt của một CLI](./install.md#cli-skills), sự chấp thuận lệnh đó trên máy này cũng bị hủy. Nếu bạn khôi phục skill, `update` sẽ hỏi trước khi chạy lại lệnh.

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--all` | Gỡ **mọi** skill đang bật khỏi source (yêu cầu xác nhận) |
| `--group, -G <name>` | Gỡ mọi skill trong một nhóm (khớp tiền tố, lặp lại được) |
| `--force, -f` | Bỏ qua xác nhận và bỏ qua các thay đổi chưa commit |
| `--dry-run, -n` | Xem trước mà không thực hiện thay đổi |
| `--project, -p` | Dùng cấu hình cấp dự án trong thư mục hiện tại |
| `--global, -g` | Dùng cấu hình toàn cục (`~/.config/skillshare`) |
| `--json` | Xuất JSON và bỏ qua xác nhận; các tracked repo đang bẩn vẫn yêu cầu `--force` |
| `--help, -h` | Hiển thị trợ giúp |

## Đầu ra JSON {#json-output}

```bash
skillshare uninstall my-skill another-skill --json
```

```json
{
  "removed": ["my-skill", "another-skill"],
  "failed": [],
  "skipped": 0,
  "dry_run": false,
  "duration": "0.089s"
}
```

Mảng tùy chọn `record_only` là tập con của các tên trong `removed` mà bản ghi của chúng bị gỡ mà không có bản checkout, thư mục skill hoặc file agent. Các tên này không có trash entry hay trash undo; các tên khác được gỡ thành công sẽ chuyển vào trash. Với `dry_run: true`, cả hai mảng mô tả các hành động dự kiến, và chưa có gì bị gỡ. `record_only` bị bỏ qua khi tập con trống. Các mục nhật ký gỡ cài đặt của CLI cũng dùng tập con tùy chọn `record_only`; bản xem trước JSON thêm `dry_run: true` vào nhật ký.

Kết hợp với `--dry-run` để xem trước:

```bash
skillshare uninstall --all --json --dry-run
```

Các đầu vào không phân giải được được đưa vào `failed` kèm lý do của chúng, kể cả trong các lần chạy thử và các yêu cầu mà không đầu vào nào phân giải được.

Khi mọi skill đều gỡ thất bại, lệnh thoát với mã khác 0 và trường `error` nêu tên từng skill kèm lý do của nó; khi chỉ một số thất bại, chúng được liệt kê trong `failed` kèm lý do và lệnh thoát với mã 0. `uninstall agents --json` thoát với mã khác 0 khi bất kỳ agent nào thất bại, liệt kê các tên thất bại trong `failed`, và đưa ra từng lý do trong `error`. Đầu ra JSON cũng hoạt động trong chế độ dự án (`-p`).

## Nhiều skill {#multiple-skills}

Gỡ nhiều skill trong một lệnh:

```bash
skillshare uninstall alpha beta gamma --force
```

Khi một số skill không được tìm thấy, lệnh **bỏ qua chúng kèm cảnh báo** và tiếp tục gỡ phần còn lại. Lệnh chỉ thất bại nếu **mọi** skill được chỉ định đều không hợp lệ.

### Mẫu glob {#glob-patterns}

Tên skill hỗ trợ các mẫu glob (`*`, `?`, `[...]`) để gỡ hàng loạt:

```bash
skillshare uninstall "core-*"              # Gỡ mọi skill khớp core-*
skillshare uninstall "test-?" --force      # Ký tự đại diện một ký tự
skillshare uninstall "core-*" "util-*"     # Nhiều mẫu
```

Việc khớp glob không phân biệt chữ hoa/thường: `"Core-*"` khớp `core-auth`, `CORE-DB`, v.v.

Tên khớp chính xác được ưu tiên hơn mẫu. Khi có hai skill tên `b[2]` và `b2`, `uninstall "b[2]"` chỉ gỡ `b[2]`.

:::note Chỉ khớp cấp cao nhất
Các mẫu glob khớp với **tên thư mục cấp cao nhất** trong thư mục source. Các skill lồng nhau (ví dụ `frontend/react-hooks`) không được khớp bởi `"react-*"` — hãy dùng `--group frontend` để nhắm tới các skill trong một thư mục con.
:::

`--group` từ chối một [followed source link](../targets/configuration.md#follow_source_links) như `_dev-skills`, vì nó sẽ chuyển mọi skill ra khỏi bản checkout thật. Hãy dùng `skillshare unlink _dev-skills` để gỡ mục liên kết, hoặc nêu tên các skill (`skillshare uninstall _dev-skills/foo`) để đưa chúng vào trash từ bản checkout.

Nếu chính thư mục được liên kết chứa `SKILL.md`, uninstall từ chối skill gốc đó: việc chuyển nó sẽ gỡ liên kết và ẩn mọi skill lồng nhau. Hãy dùng [`unlink`](./unlink.md) để chỉ gỡ liên kết; bản checkout vẫn không bị chạm vào. Khi nhiều tên, một mẫu glob, `--group`, hoặc `--all` cũng chọn các skill khác, skill gốc đã liên kết sẽ bị bỏ qua kèm cảnh báo (và được liệt kê trong `failed` với `--json`) và phần còn lại được gỡ cài đặt.

## Gỡ tất cả {#remove-all}

Dùng `--all` để gỡ mọi skill đang bật khỏi thư mục source cùng lúc:

```bash
skillshare uninstall --all                 # Xác nhận tương tác
skillshare uninstall --all --force         # Bỏ qua xác nhận
skillshare uninstall --all -n              # Xem trước những gì sẽ bị gỡ
```

`--all` giữ lại các skill bị tắt trong `.skillignore` hoặc `.skillignore.local` của chính source, mọi skill chứa một skill bị tắt và toàn bộ tracked repo hoặc thư mục liên kết mà Skillshare đi theo nếu có chứa skill bị tắt. Nếu một skill chỉ bị ẩn bởi `.skillignore` của tracked repo, nó sẽ bị gỡ cùng repo khi có skill khác đang bật trong repo đó. Để gỡ một tracked repo được giữ lại, hãy chỉ định tên repo thay vì tên skill bên trong.

`--all` không thể kết hợp với tên skill hoặc `--group`.

:::tip Bảo vệ khỏi glob của shell
Chạy `skillshare uninstall *` mà không có dấu ngoặc kép khiến shell của bạn mở rộng `*` thành các tên file trong thư mục hiện tại. skillshare phát hiện điều này và gợi ý dùng `--all` thay vào đó. Luôn đặt ký tự đại diện trong dấu ngoặc kép (`"*"`) hoặc dùng `--all`.
:::

## Gỡ theo nhóm {#group-removal}

Khi bạn gỡ cài đặt một thư mục chứa các skill con, skillshare tự động phát hiện nó là một **nhóm** và hiển thị đường dẫn của nó cùng số skill nó chứa trước khi yêu cầu xác nhận:

```
  feature-radar  ~/.config/skillshare/skills/feature-radar · group, 5 skills
? Uninstall group feature-radar? moved to trash for 7 days   Yes   No
```

Flag `--group` gỡ mọi skill dưới một thư mục bằng **khớp tiền tố**:

```bash
# Gỡ mọi skill dưới frontend/
skillshare uninstall --group frontend

# Cũng gỡ các skill lồng nhau: frontend/react/hooks, frontend/vue/composables
skillshare uninstall --group frontend --force

# Xem trước những gì sẽ bị gỡ
skillshare uninstall --group frontend --dry-run
```

Một thư mục được cài đặt như một đơn vị, chẳng hạn thư mục cục bộ gồm nhiều skill (`skillshare install ./pack --into team`), được tính là một mục trừ khi nó chứa một tracked repo. `--group team` liệt kê và gỡ `team/pack` cùng mọi thứ trong đó, và `skillshare trash restore team/pack` đưa tất cả trở lại.

Khi việc gỡ theo nhóm được áp dụng (kể cả các nhóm thư mục được tự động phát hiện), mỗi thành viên bị gỡ cũng mất bản ghi cài đặt của nó trong `.metadata.json` và, trong chế độ dự án, mục của nó trong danh sách `skills:` của `.skillshare/config.yaml`.

Bạn có thể kết hợp các tên vị trí với `--group`, và thậm chí dùng `-G` nhiều lần:

```bash
# Trộn tên và nhóm
skillshare uninstall standalone-skill -G frontend -G backend --force

# Các mục trùng lặp tự động được loại bỏ
skillshare uninstall frontend/hooks -G frontend --force  # hooks chỉ bị gỡ một lần
skillshare uninstall frontend frontend/hooks --force  # frontend bị gỡ một lần, hooks đi cùng
```

## Skill thuộc plugin bundle {#plugin-bundle-skills}

Một skill thuộc sở hữu của một plugin bundle đã giải nén không thể bị gỡ cài đặt trong khi bundle vẫn được liệt kê dưới `bundles:`, vì lần `skillshare plugin update` tiếp theo sẽ cài đặt lại nó. `--force` không ghi đè điều này. Lệnh thất bại với:

```text
skill "alpha" comes from unpacked plugin bundle "own-probe" and cannot be uninstalled; deselect it from the bundle with: skillshare plugin unpack <source> --name own-probe --skills <the skills to keep>
```

Trong dashboard, Gỡ cài đặt bị ẩn đối với các skill này; thay vào đó hãy chọn "Chọn skill và máy chủ MCP…" từ menu của plugin trên trang Plugins. API từ chối với mã `bundle_skill`.

Khi nhiều tên, một mẫu glob, `--group` hoặc `--all` được đưa ra, các skill của bundle sẽ bị bỏ qua kèm cảnh báo (và được liệt kê trong `failed` với `--json`) và phần còn lại được gỡ cài đặt. Một skill mà bundle của nó đã bị gỡ bằng `plugin remove` là một skill thông thường và có thể bị gỡ cài đặt.

## Skill không có thư mục {#skills-without-a-folder}

Một skill có thể được ghi lại nhưng không có thư mục, ví dụ khi `skillshare install` không thể tiếp cận source của nó. `skillshare uninstall <name>` với đường dẫn đã ghi đầy đủ, chẳng hạn `frontend/hooks`, chỉ gỡ bản ghi và các audit acceptance của nó. Không file skill nào bị xóa và không có gì vào trash, vì vậy `trash restore` không thể hoàn tác. Một skill được ghi bên dưới đường dẫn đó, chẳng hạn `frontend/hooks/extra`, vẫn ở lại. Các mẫu glob, `--all`, và `--group` không chọn các bản ghi này.

Trong chế độ dự án, cùng lệnh đó gỡ mục khỏi `.skillshare/config.yaml` và pin của nó khỏi `.skillshare/skills.lock.json`, kể cả khi skill hoặc tracked repo chưa từng được cài đặt trên máy này. Cả hai file đều được chia sẻ, vì vậy đồng đội của bạn cũng ngừng nhận nó.

Nếu bạn đã chuyển skill sang thư mục khác bằng tay và không sửa nó, `uninstall` tìm thấy thư mục đã chuyển theo tên cũ và chuyển nó vào trash cùng với bản ghi của nó. Nếu bạn đã sửa nó, chỉ bản ghi bị gỡ và thư mục ở lại.

## Tracked repos {#tracked-repositories}

Đối với các bản checkout hiện có (kể cả liên kết tới các bản checkout Git):

- Kiểm tra các thay đổi chưa commit (dùng `--force` để ghi đè), kể cả khi bạn chọn một thư mục phía trên repo hoặc dùng `--all`. Toàn bộ thư mục sau đó ở lại
- Thất bại với `failed to check git status` khi skillshare không thể đọc trạng thái git của repo; các mục khác trong đợt vẫn bị gỡ, và `--force` bỏ qua việc kiểm tra
- Tự động gỡ mục khỏi `.gitignore`
- Tiền tố `_` là tùy chọn khi gỡ cài đặt
- Một repo được cài đặt với `--into` được gọi tên theo đường dẫn của nó, chẳng hạn `devops/_team-skills`
- Đối với các repo `--into`, dấu `_` cuối cùng cũng là tùy chọn: `devops/team-skills` phân giải thành `devops/_team-skills`. Một skill hoặc thư mục đã tồn tại tại đường dẫn bạn gõ sẽ được ưu tiên; hãy dùng đường dẫn `_` tường minh để gỡ repo. Các tên ngắn mơ hồ sẽ thất bại và yêu cầu đường dẫn đầy đủ.
- Một skill hoặc thư mục bên trong một tracked repo không thể bị gỡ riêng, kể cả với `--force`; lệnh thất bại với `inside a tracked repo; uninstall the repo instead`. Các skill bên dưới một followed source link vẫn có thể bị gỡ từng cái một

```bash
skillshare uninstall _team-skills        # Có tiền tố
skillshare uninstall team-skills         # Không có tiền tố (tự động phát hiện)
skillshare uninstall _team-skills --force # Buộc gỡ với các thay đổi chưa commit
skillshare uninstall devops/_team-skills # Repo được cài đặt với --into devops
skillshare uninstall devops/team-skills  # Cùng repo, trừ khi đường dẫn này đã tồn tại
```

- Trong chế độ toàn cục, một tracked declaration được nêu tên tường minh mà không có bản checkout tại đây (vắng mặt, một thư mục thuần, hoặc một liên kết tới một nơi không phải bản checkout) có thể bị gỡ mà không cần liên hệ source của nó, kể cả khi source không thể tiếp cận. Chỉ bản ghi và các audit acceptance của nó bị gỡ: vật chiếm chỗ và `.gitignore` vẫn không bị chạm vào, không lần kiểm tra Git nào chạy, và không có gì vào trash. `trash restore` không thể hoàn tác việc gỡ này. Hãy dùng tên `_` chuẩn hoặc đường dẫn đã ghi đầy đủ, chẳng hạn `skillshare uninstall devops/_team-skills -g`; dạng viết tắt có thể chọn một skill hoặc thư mục đã tồn tại. Các mẫu glob, `--all`, và `--group` không chọn các khai báo không có bản checkout. Đối với chế độ dự án, xem [Skill không có thư mục](#skills-without-a-folder).

Việc xóa một bản checkout bằng tay để lại khai báo toàn cục của nó. Để restore các bản checkout bị thiếu thay vì loại bỏ các khai báo của chúng, hãy chạy `skillshare install -g` với các source có thể tiếp cận. Mỗi đích phải trống hoặc chứa [các file của repo mà không có `.git`](/docs/understand/tracked-repositories#files-without-git). Nếu một lần `install` hoặc đối chiếu sau này đi qua một liên kết được đi theo tới một nơi không phải bản checkout tại một đường dẫn đã khai báo, nó chuẩn hóa mục đó thành một bản ghi thông thường (`Tracked=false`); việc gỡ cài đặt thông thường sau đó chuyển vật chiếm chỗ vào trash. Thư mục thuần, các đường dẫn vắng mặt và các liên kết không được đi theo hoặc không khả dụng không được chuẩn hóa theo cách này.

Agent hoặc tracked agent repo mà bạn đã xóa file bằng tay cũng giữ bản ghi, và `install -g` sẽ cài lại nó. `skillshare uninstall agents <name>`, `--group` và `--all` cũng xóa bản ghi đó; không có gì được chuyển vào trash. Agent khác chỉ trùng tên thì được giữ nguyên. `--all` giữ lại bản ghi của các agent bị `.agentignore` vô hiệu hóa.

## Ví dụ {#examples}

```bash
# Gỡ một skill
skillshare uninstall my-skill

# Gỡ nhiều skill
skillshare uninstall skill-a skill-b skill-c --force

# Gỡ mọi skill đang bật
skillshare uninstall --all
skillshare uninstall --all --force
skillshare uninstall --all -n              # Xem trước

# Gỡ theo nhóm
skillshare uninstall --group frontend --force

# Xem trước việc gỡ
skillshare uninstall my-skill --dry-run
skillshare uninstall --group frontend -n

# Gỡ tracked repo
skillshare uninstall team-repo

# Trộn tên và nhóm
skillshare uninstall my-skill -G frontend --force
```

## An toàn {#safety}

Các skill đã gỡ cài đặt được **chuyển vào trash**, không bị xóa vĩnh viễn:

- **Vị trí:** `~/.local/share/skillshare/trash/` (toàn cục) hoặc `.skillshare/trash/` (dự án)
- **Lưu giữ:** 7 ngày, sau đó tự động được dọn dẹp
- **Gợi ý cài đặt lại:** Nếu skill được cài đặt từ một source từ xa, lệnh cài đặt lại được hiển thị
- **Restore:** Dùng `skillshare trash restore <name>` để restore từ trash

Một skill (chi tiết):

```
  my-skill  ~/.config/skillshare/skills/my-skill · 2 files
✓ Uninstall my-skill → trash, kept 7 days

Next
  skillshare sync --global                          remove it from claude, cursor
  skillshare trash restore my-skill                 undo
  skillshare install github.com/user/repo/my-skill  reinstall it later
```

Nhiều skill (theo đợt):

```
Failed
✗ bad-skill  failed to move to trash: ...

Removed
✓ pdf       skill
✓ tdd       skill
✓ security  group, 2 skills

! Uninstalled 3, 1 failed · 0.1s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

Các đợt lớn dùng định dạng rút gọn:

```
Failed
✗ bad-a     failed to move to trash: permission denied
✗ bad-b     failed to move to trash: permission denied

Removed
✓ 920 uninstalled

! Uninstalled 920, 2 failed · 1.2s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

Để restore một skill bị gỡ cài đặt nhầm:

```bash
skillshare trash list                  # Xem những gì trong trash
skillshare trash restore my-skill      # Restore về source
skillshare sync                        # Sync trở lại các target
```

## Sau khi gỡ cài đặt {#after-uninstalling}

Chạy `skillshare sync` để gỡ skill khỏi mọi target:

```bash
skillshare uninstall old-skill
skillshare sync  # Gỡ khỏi Claude, Pi, v.v.
```

## Chế độ dự án {#project-mode}

Gỡ cài đặt skill hoặc tracked repo khỏi `.skillshare/skills/` của dự án:

```bash
skillshare uninstall my-skill -p                  # Gỡ một skill
skillshare uninstall a b c -p -f                  # Gỡ nhiều skill
skillshare uninstall --all -p -f                   # Gỡ mọi skill đang bật của dự án
skillshare uninstall --group frontend -p -f        # Gỡ một nhóm
skillshare uninstall team-skills -p                # Tracked repo (tiền tố _ là tùy chọn)
```

Trong chế độ dự án, uninstall:
- Chuyển thư mục skill vào `.skillshare/trash/` (giữ 7 ngày)
- Gỡ mục của skill khỏi danh sách `skills:` trong `.skillshare/config.yaml` (đối với skill từ xa)
- Gỡ mục khỏi `.skillshare/.gitignore` (đối với skill từ xa/tracked)
- Gỡ pin của skill khỏi `.skillshare/skills.lock.json` (đối với một nhóm, mọi pin bên dưới nó)
- Đối với tracked repo: kiểm tra các thay đổi chưa commit, và thất bại khi không thể đọc trạng thái git (dùng `--force` để ghi đè cả hai)
- Tiền tố `_` là tùy chọn — được tự động phát hiện
- Các repo được cài đặt với `--into` hoạt động như trong chế độ toàn cục: `devops/team-skills -p` phân giải thành `devops/_team-skills`, và một skill hoặc thư mục bên trong một tracked repo không thể bị gỡ riêng

```bash
skillshare uninstall pdf -p
skillshare sync
git add .skillshare/ && git commit -m "Remove pdf skill"
```

## Hỗ trợ agent {#agent-support}

Dùng `uninstall agents` để gỡ cài đặt agent thay vì skill:

```bash
skillshare uninstall agents tutor              # Gỡ một agent
skillshare uninstall agents tutor reviewer -f  # Gỡ nhiều agent
skillshare uninstall agents _team-agents       # Remove a tracked agent repo
skillshare uninstall agents --all              # Gỡ mọi agent
```

Việc gỡ cài đặt agent tuân theo cùng hành vi trash-and-retain như skill (chuyển vào trash, giữ 7 ngày). `--all` để nguyên các agent bị vô hiệu hóa bởi `.agentignore`; hãy nêu tên một agent hoặc dùng `--group` để gỡ nó. Một tên là đường dẫn của agent (`archive/reviewer`) hoặc tên phẳng sẽ chọn agent đó, kể cả agent đã vô hiệu hóa, và đường dẫn thắng nếu cả hai cùng khớp; một tên agent thuần được nhiều agent dùng chung sẽ chọn agent đã bật trước. Xem [Agent](/docs/understand/agents) để biết bối cảnh.

Trong dự án, lệnh này cũng gỡ agent khỏi `agents:` trong `config.yaml` và khỏi `agents.lock.json`, kể cả khi file của nó không có trên máy bạn. Commit cả hai để đồng đội không còn nhận agent đó.

Một tracked agent repo được gỡ nguyên cả repo, vì vậy hãy nêu tên repo (`_team-agents`; có thể bỏ `_`). Không thể gỡ riêng một agent bên trong repo, cũng không thể dùng `--group` với một thư mục con của nó. Giống như skill, repo có thay đổi chưa commit cần `--force`; chỉ `--json` thì không bỏ qua bước kiểm tra đó. `--all` gỡ mọi tracked repo có ít nhất một agent đang bật, kể cả các agent bị vô hiệu hóa trong đó. Repo không có agent nào đang bật được giữ lại.

## Xem thêm {#see-also}

- [install](/docs/reference/commands/install) — Cài đặt skill
- [list](/docs/reference/commands/list) — Liệt kê các skill đã cài đặt
- [trash](/docs/reference/commands/trash) — Quản lý các skill trong trash
- [Skill của dự án](/docs/understand/project-skills) — Khái niệm chế độ dự án
- [Agent](/docs/understand/agents) — Khái niệm về agent
