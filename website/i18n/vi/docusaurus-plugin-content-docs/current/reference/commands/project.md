---
sidebar_position: 21
description: Tài liệu tham chiếu cho skillshare project, lệnh đăng ký các thư mục dự án vào cấu hình toàn cục để skill, agent và extras sync vào đó mà không cần thiết lập .skillshare/ riêng cho từng repo.
---

# project

Quản lý các thư mục dự án mà cấu hình toàn cục sync skill, agent và extras vào, mà không tạo cấu hình `.skillshare/` trong từng thư mục. Một dự án được lưu trong `config.yaml`, trừ khi bạn chỉ giữ nó trên máy này.

`project` luôn dùng cấu hình toàn cục, ngay cả khi chạy bên trong một dự án. Điều này khác với `-p` / `--project`, vốn chọn cấu hình riêng của một repo và bị lệnh này từ chối. Hãy dùng [chế độ dự án](/docs/understand/project-skills) khi đồng đội cần nhận thiết lập kèm theo repo.

## Cách dùng {#usage}

```bash
skillshare project                          # Giống project list
skillshare project list --json
skillshare project show <project> --json
skillshare project add <root> --target T [options]
skillshare project add <root> --scan DIR --target T [options]
skillshare project edit <project> [options]
skillshare project sync <project> [--dry-run] [--json]
skillshare project localize <project> [--dry-run] [--json]
skillshare project share <project> [--yes] [--dry-run] [--json]
skillshare project remove <project> [--shared] [--force] [--yes] [--dry-run] [--json]
```

`add` yêu cầu một thư mục đã tồn tại và ít nhất một target. Các lệnh khác chấp nhận tên dự án hiệu lực (tên tùy chỉnh hoặc tên thư mục gốc) hoặc đường dẫn gốc của nó. Thêm tiền tố `./` hoặc `../` cho đường dẫn tương đối để chọn rõ một thư mục gốc. Nếu một token trần khớp với tên của một dự án và thư mục gốc của một dự án khác, lệnh sẽ báo cả hai ứng viên thay vì tự chọn một. Các bí danh symlink vẫn là các đăng ký riêng biệt.

## Flag {#flags}

| Flag | Áp dụng cho | Mô tả |
|------|------------|-------------|
| `--target T` | add, edit | Các công cụ target; lặp lại hoặc dùng danh sách ngăn cách bằng dấu phẩy. Bắt buộc với add; thay thế toàn bộ danh sách khi edit |
| `--name N` | add, edit | Tên tùy chỉnh; `--name=` restore tên thư mục gốc |
| `--skills`, `--no-skills` | add, edit | Bật hoặc tắt skill; mặc định bật khi add |
| `--agents`, `--no-agents` | add, edit | Bật hoặc tắt agent; mặc định tắt khi add |
| `--skills-mode MODE`, `--agents-mode MODE` | add, edit | `merge`, `symlink` hoặc `copy`; giá trị rỗng xóa ghi đè |
| `--skills-naming NAMING` | add, edit | `flat`, `standard` hoặc `prefixed`; giá trị rỗng kế thừa |
| `--skills-include P`, `--skills-exclude P` | add, edit | Lặp lại cho nhiều mẫu glob; thay thế danh sách tương ứng; giá trị rỗng xóa danh sách |
| `--agents-include P`, `--agents-exclude P` | add, edit | Cùng ngữ nghĩa thay thế cho agent; bộ lọc yêu cầu merge mode hoặc copy mode |
| `--add-include P`, `--add-exclude P`, `--remove-include P`, `--remove-exclude P` | edit | Thêm hoặc xóa một mẫu skill và giữ nguyên các mẫu khác; lặp lại cho nhiều mẫu hơn. Thêm một mẫu đã có sẽ không thay đổi gì; xóa một mẫu không có chỉ hiện cảnh báo. Khi xóa mẫu include cuối cùng, mọi skill sẽ được sync trở lại. Skill phải đang bật và ở merge mode hoặc copy mode |
| `--add-agent-include P`, `--add-agent-exclude P`, `--remove-agent-include P`, `--remove-agent-exclude P` | edit | Tương tự cho agent |
| `--git-exclude`, `--no-git-exclude` | add, edit | Liệt kê những gì sync đưa vào thư mục trong `info/exclude` của Git của nó, hoặc dừng việc đó; nếu không có flag nào, [`projects_git_exclude`](/docs/reference/targets/configuration#projects-git-exclude) quyết định. Xem [giữ file đã sync khỏi git status](#git-exclude) |
| `--scan DIR` | add | Thêm cả mỗi checkout Git bên dưới thư mục này của thư mục gốc, với cùng cài đặt; lặp lại cho nhiều thư mục hơn. Xem [các checkout trong một workspace](#scan) |
| `--machine-local` | add | Chỉ lưu trên máy này, không lưu trong `config.yaml` |
| `--shared` | add, remove | add: lưu trong `config.yaml` ngay cả khi [`projects_storage`](#local-registrations) là `machine-local`. remove: xóa cả bản sao trong `config.yaml` của một dự án mà máy này ghi đè |
| `--sync` | add, edit | Lưu, rồi sync skill, agent và extras của dự án này; force tắt |
| `--dry-run`, `-n` | add, edit, sync, remove, localize, share | Xem trước mà không ghi hay hỏi |
| `--force`, `-f` | edit, remove | Xóa cả các liên kết skill ở chế độ merge khi một thư mục source không khả dụng hoặc rỗng; skill của nó không được sao chép ngược lại |
| `--yes` | remove, share | Bỏ qua xác nhận; bắt buộc khi xóa kèm JSON trừ khi đang xem trước. share chỉ hỏi khi `config.yaml` có cài đặt khác cho dự án |
| `--json` | tất cả | Đầu ra có cấu trúc; hãy kiểm tra cả mã thoát của tiến trình |
| `--global`, `-g` | tất cả | Phạm vi toàn cục rõ ràng (cũng là mặc định của lệnh này) |
| `--help`, `-h` | tất cả | Hiển thị trợ giúp |

Nếu việc đổi tên làm thay đổi các skill hoặc agent mà dự án nhận được, CLI và API sẽ liệt kê các thay đổi và dừng trước khi lưu. Khi đổi tên `app` thành `shop`, để giữ skill chỉ dành cho `app@claude`, hãy thêm `shop@claude` vào `targets` của skill trước, rồi xóa tên cũ sau khi đổi tên.

Cài đặt tài nguyên sẽ bật tài nguyên đó, kể cả việc xóa một `enabled: false` hiện có. Cài đặt bị bỏ qua sẽ giữ nguyên trạng thái tắt của nó. Việc chỉnh sửa chỉ thay đổi các cài đặt được cung cấp; bật một tài nguyên hiện có sẽ giữ nguyên cài đặt của nó. Các công tắc đối nghịch và tổ hợp tắt kèm cài đặt như `--no-skills --skills-mode copy` bị từ chối. Không có flag đặt tên cho agent. `--skills-include`, `--skills-exclude` và các flag tương ứng cho agent thay thế toàn bộ danh sách. Để thay đổi từng mẫu, hãy dùng các flag thêm và xóa, có tên giống như trong [`target`](/docs/reference/commands/target); không thể kết hợp cả hai loại cho cùng một danh sách. Các flag thêm và xóa không bao giờ bật một tài nguyên, nên một lệnh chạy trên nhiều dự án không khiến dự án đang tắt skill hoặc agent bắt đầu đồng bộ.

## Ví dụ {#examples}

### Đăng ký, xem trước và sync {#register-and-sync}

```bash
skillshare project add ~/work/shop-web --target claude,codex \
  --skills-mode copy --skills-include 'frontend-*' --agents --dry-run
skillshare project add ~/work/shop-web --target claude,codex \
  --skills-mode copy --skills-include 'frontend-*' --agents --sync
skillshare project show shop-web --json
```

Dự án được lưu dưới [`projects`](/docs/reference/targets/configuration#projects) trong `config.yaml`, nên mọi máy dùng file đó đều nhận được nó. Thêm `--machine-local` cho một thư mục chỉ tồn tại trên máy này; xem [nơi các dự án được lưu](#local-registrations). Các thư mục công cụ dùng chung được gom thành một sync target. Một lệnh `skillshare sync` thông thường cũng sync mọi dự án.

Các dự án tắt skill không bao giờ chạy lượt skill, kể cả ở chế độ symlink toàn cục. Một lựa chọn tài nguyên được yêu cầu/bật nhưng rỗng sẽ thành công mà không khám phá, backups hay ghi vào target.

### Đăng ký mọi checkout trong một workspace {#scan}

Một số công cụ, chẳng hạn Codex, chỉ tìm skill của dự án lên tới gốc Git của thư mục bạn mở. Khi một thư mục workspace chứa nhiều checkout, skill đã sync tới workspace sẽ không được nhìn thấy bên trong chúng. `--scan` đăng ký mỗi checkout thành dự án riêng của nó, với cùng cài đặt:

```bash
skillshare project add ~/work/suite --scan . --scan .worktrees \
  --target codex --skills-include 'team-*' --dry-run
skillshare project add ~/work/suite --scan . --scan .worktrees \
  --target codex --skills-include 'team-*' --sync
```

`--scan` nhận một thư mục bên trong thư mục gốc (`.` là chính thư mục gốc) và tìm checkout trong đó: các thư mục có thư mục `.git`, hoặc có file `.git` của một worktree liên kết. Một checkout không bị tìm sâu hơn nữa. Các thư mục ẩn bên dưới một thư mục quét, `node_modules`, submodule và liên kết bị bỏ qua, vì vậy hãy nêu rõ tên các thư mục ẩn như `.worktrees`. Một thư mục quét chưa tồn tại, hoặc một thư mục không đọc được, sẽ bị bỏ qua kèm cảnh báo.

Mỗi checkout trở thành một mục dự án thông thường. Không có cài đặt quét nào được lưu, và `project edit`, `project remove` cùng `--machine-local` hoạt động như thường lệ. Việc quét chỉ chạy khi bạn chạy lệnh, vì vậy hãy chạy lại sau một lần clone hoặc worktree mới. Nó chỉ thêm dự án:

- Một thư mục đã đăng ký với cùng cài đặt được giữ nguyên.
- Một thư mục đã đăng ký với cài đặt khác, kể cả thư mục gốc, bị bỏ qua và giữ nguyên như cũ; hãy thay đổi nó bằng `project edit`.
- Một checkout có cấu hình dự án `.skillshare/` riêng bị bỏ qua. Nếu nó đã được đăng ký, nó bị bỏ qua thay vì được giữ nhưng vẫn còn đăng ký, và `skillshare sync` vẫn ghi vào nó.
- Các checkout mới được đăng ký trong cùng một lần chạy, trong một lần ghi, nên lệnh an toàn để chạy lại từ script.

Một checkout được đặt tên theo thư mục của nó. Khi một dự án khác, hoặc một checkout khác tìm thấy trong cùng lần chạy, có tên đó, checkout được đặt tên theo đường dẫn của nó bên dưới thư mục gốc thay vào đó: `.worktrees/app-a` trở thành `worktrees-app-a`, được lưu thành `name` để các lần quét sau giữ nguyên. Một lần quét được lưu vào `config.yaml` cũng tránh các tên mà những dự án đã được đổi tên trên máy này đang dùng trong file đó. Một checkout ngay bên dưới thư mục gốc giữ tên thư mục của nó. Nếu tên suy ra cũng đã bị chiếm, checkout đó bị bỏ qua kèm lý do; hãy thêm riêng nó bằng `--name`. `--sync` sync thư mục gốc và mọi checkout được thêm hoặc giữ lại.

### Thay thế bộ lọc hoặc đặt lại ghi đè {#edit-settings}

```bash
skillshare project edit shop-web --skills-include 'frontend-*' --skills-include 'core-*'
skillshare project edit shop-web --skills-exclude= --skills-mode= --name=
skillshare project sync shop-web --dry-run --json
skillshare project sync shop-web --json
```

Giữ một skill ngoài nhiều dự án mà không đụng đến các bộ lọc khác của chúng:

```bash
for project in shop-web shop-api; do
  skillshare project edit "$project" --add-exclude legacy-review
done
skillshare project edit shop-web --remove-exclude legacy-review
```

Add và edit kiểm tra toàn bộ cấu hình hiệu lực trước khi ghi. Mọi thay đổi dự án có ghi vào `config.yaml` còn kiểm tra file đó khi không có các dự án cục bộ của máy này, vì các máy khác đọc file theo cách đó. Khi bước kiểm tra này thất bại, không có gì được lưu. Hãy thay đổi dự án bạn đang lưu, hoặc dự án còn lại ngay trong `config.yaml`: với dự án lưu trên máy này, `project edit` chỉ thay đổi bản sao cục bộ. Một chỉnh sửa được lưu tại nơi dự án nằm: trong `config.yaml`, hoặc trên máy này đối với dự án chỉ thuộc máy này. Trong `config.yaml`, việc chỉnh sửa một dự án khai báo qua một anchor YAML cũng thay đổi các bí danh của anchor đó. Kết quả thay đổi liệt kê mọi thư mục gốc bị ảnh hưởng. Một add hoặc edit không làm gì trả về `applied: false` và `unchanged: true`, và vẫn tôn trọng `--sync`. Lặp lại add với cài đặt khác sẽ thất bại và chỉ tới `project edit`; với `--scan`, thư mục đó bị bỏ qua thay vào đó. Tên tùy chỉnh không được trông giống thư mục gốc (ví dụ `~name`, `./name` hoặc `C:name`).

### Xóa một dự án {#remove}

```bash
skillshare project remove shop-web --dry-run --json
skillshare project remove shop-web --yes --json
```

Việc xóa sẽ xóa dự án tại nơi nó được lưu. Xóa một dự án khỏi `config.yaml` sẽ xóa nó khỏi mọi máy dùng file đó, và xác nhận sẽ nói rõ điều này. Khi máy này ghi đè một dự án trong `config.yaml`, việc xóa chỉ xóa bản sao của máy này: phiên bản trong `config.yaml` lại áp dụng và kết quả JSON báo nó dưới `remaining`. Thêm `--shared` để xóa cả hai.

Việc xóa tách skill trước khi xóa dự án. Một liên kết toàn thư mục bị xóa; các liên kết ở chế độ merge trở thành bản sao cục bộ khi nội dung source của chúng còn tồn tại; file ở copy mode vẫn còn và manifest của chúng bị xóa. Một đường dẫn vẫn thuộc sở hữu của một target đã bật còn tồn tại sẽ được giữ lại.

Ở chế độ merge, nếu thư mục source, hoặc một thư mục trong đó như thư mục bạn đã thêm bằng [`link`](/docs/reference/commands/link), không khả dụng hoặc rỗng, ví dụ vì ổ đĩa của nó chưa kết nối, skill của nó không thể sao chép ngược lại. Việc xóa khi đó không thay đổi gì và thoát với lỗi. Hãy làm cho source khả dụng trở lại, hoặc thêm `--force` để xóa các liên kết và dự án mà không sao chép ngược những skill đó.

Việc xóa cũng lấy [extras](/docs/reference/targets/configuration#projects) của dự án ra khỏi thư mục, như `extras <project>@<extra> --remove-target <path> --prune` làm: target của một extra một file trở lại như trước khi Skillshare thay thế nó, và một extra thư mục mất các file mà sync đã đặt vào. Các extra mà một khai báo còn lại trong `config.yaml` vẫn có sẽ ở lại.

Với extras, `removed` chỉ liệt kê các target bị gỡ. Ví dụ, nếu cấu hình chung đưa `rules` vào `.claude/rules` và cấu hình cục bộ thêm `.cursor/rules`, khi gỡ cấu hình cục bộ, chỉ `.cursor/rules` được dọn dẹp. Target chung được giữ lại và không xuất hiện trong `removed`. Chạy thử không thay đổi gì và liệt kê mọi target hiện có sẽ bị gỡ, ngay cả khi Skillshare chưa đặt file nào ở đó.

Việc xóa để nguyên các mục của thư mục dưới `mcp.projects` và `hooks.projects` và cảnh báo về từng mục. Trang **Projects** của dashboard vẫn liệt kê thư mục; hãy xóa lại ở đó để xóa các mục đó, hoặc chỉnh sửa `config.yaml`.

Các chỉnh sửa qua CLI tách các đường dẫn skill bị loại bỏ theo cùng rules. Trong khi skill của một dự án vẫn tắt, bất kỳ chỉnh sửa CLI nào, kể cả đổi tên hoặc chỉnh sửa chỉ agent, cũng tách các đường dẫn skill còn lại của nó, ngay cả khi skill đã bị tắt trước đó trong dashboard. Các rule sao chép ngược và quyền sở hữu của target đã bật còn tồn tại vẫn áp dụng. Việc lưu trong dashboard không bao giờ tách skill. File agent vẫn ở nguyên vị trí. Bản xem trước và kết quả liệt kê các đường dẫn đã xóa, đã sao chép ngược và được giữ lại. Khi các bản sao ở lại trong một thư mục mà công cụ của một target còn lại cũng đọc, chẳng hạn `.claude/skills` sau khi loại bỏ `claude` trong khi `goose` vẫn còn, chỉnh sửa và bản xem trước của nó cảnh báo những target nào đọc nó: chúng vẫn tải các bản sao đó, vốn không còn theo source của bạn nữa.

## JSON và thất bại {#json-and-failures}

| Lệnh | Trường chính |
|---------|-------------|
| list | mảng `projects` (rỗng khi chưa đăng ký dự án nào) |
| show | đối tượng `project` |
| add, edit, remove, localize, share | `action`, `project`, `applied`, `affected`, `warnings`; tùy chọn `sync`, `detach` hoặc `remaining` (remove) |
| sync | `action`, `project`, `sync`; bản xem trước còn có `applied: false` |

Với `--scan`, `project` là thư mục gốc và add còn trả về một mảng `scan` với một mục cho mỗi thư mục: `root`, `path` (tương đối so với thư mục gốc; `.` cho chính thư mục gốc), `name`, `result` (`added`, `kept` hoặc `skipped`), và đối với thư mục bị bỏ qua là `skip` (`different`, `storage`, `removed`, `own-config`, `still-registered`, `name-taken` hoặc `bad-name`) cùng `reason`. Với `--sync`, mỗi mục còn có `sync` của dự án đó và bất kỳ `error` nào.

Các đối tượng dự án bao gồm `root` (cách viết đã lưu), `path` (đường dẫn đã mở rộng), `name`, `targets`, `skills`, `agents`, `groups`, `missing`, và `hasOwnConfig`, `origin` (`shared` hoặc `local`), `originPath` (file sở hữu), `sharedCopy` (một dự án cục bộ mà `config.yaml` cũng khai báo), `gitExclude` ([`git_exclude`](#git-exclude) riêng của dự án, `null` khi nó theo `projects_git_exclude`), `gitExcludeOn` (giá trị đang hiệu lực), và `extras` ([extras](/docs/reference/targets/configuration#projects) của dự án, mỗi extra có `name`, `file`, `source` và `targets` dưới dạng đường dẫn tuyệt đối). Một tài nguyên bị bỏ qua hoặc bị tắt là `null`. Các tài nguyên đã bật phơi bày cài đặt của chúng. `project list` và `project show` dạng văn bản báo trạng thái bật/tắt và nguồn gốc, và `project show` báo cài đặt loại trừ Git, được đánh dấu `(projects_git_exclude)` khi dự án theo mặc định, và một hàng `Extra` cho mỗi extra của dự án kèm nơi nó ghi vào. Kết quả sync bao gồm `results`, `failed`, `warnings`, `extras` (một mục cho mỗi extra của dự án, theo dạng [`sync extras --json`](/docs/reference/commands/sync#sync-extras)), và chẩn đoán khám phá/bộ lọc. Một extra của dự án mà thư mục source bị thiếu sẽ thêm một cảnh báo. Khi một dự án bật agent nhưng không công cụ nào của nó có [thư mục agent của dự án](/docs/understand/agents#supported-targets), `add`, `edit` và `sync` cảnh báo `No agents folder: <tools>`, vì agent của nó không đi đâu cả. Khi chỉ một số công cụ của nó thiếu thư mục đó, đầu ra sync dạng văn bản nêu tên chúng trong một ghi chú thay vào đó.

Một target thất bại khiến sync thoát với mã 1 trong khi vẫn báo các target đã hoàn thành. Bản xem trước sync báo xung đột trong `failed` và thoát với mã 0; đầu vào không hợp lệ vẫn thất bại. Nếu add/edit lưu thành công nhưng sync của nó thất bại, đăng ký vẫn được lưu; hãy sửa target và thử lại bằng `project sync`. Một thư mục dự án bị thiếu vẫn có thể chỉnh sửa, nhưng không thể sync.

Chỉnh sửa và xóa không có tính giao dịch: một thất bại tách hoặc lưu về sau có thể để lại các thay đổi hệ thống file trước đó. Kết quả JSON báo `detach` đã hoàn thành, `registration` (`kept`, `updated` hoặc `removed`), và `error`. Một lần lưu chỉnh sửa thất bại có `applied: false` và mô tả dự án đã lưu bền; một lần lưu thành công theo sau bởi sync thất bại giữ `applied: true`; hãy kiểm tra các trường đó trước khi thử lại. Các thất bại trước bất kỳ thay đổi nào dùng một payload lỗi. Mọi lệnh project đều bỏ qua migration khởi động, dọn dẹp và kiểm tra phiên bản, kể cả các thay đổi dạng văn bản.

Lệnh này quản lý skill, agent và [extras](/docs/reference/targets/configuration#projects) của một dự án dưới dạng khai báo; để chỉnh sửa một extra, hãy dùng [`skillshare extras <project>@<extra>`](./extras.md#project-extras). Cài đặt MCP của dự án và hook dùng lệnh riêng của chúng; nó không chuyển đổi targets hay chỉnh sửa cấu hình riêng của một dự án.

## Nơi các dự án được lưu {#local-registrations}

Một dự án được lưu ở một trong hai nơi:

- **`config.yaml`** (`origin: shared`, mặc định). Các máy dùng chung tệp cấu hình này, chẳng hạn qua dotfiles, đều nhận được dự án. `skillshare push` không gửi `config.yaml`.
- **Chỉ máy này** (`origin: local`). Một registry ngoài thư mục cấu hình, cho một thư mục tồn tại trên một máy.

`project add` dùng `config.yaml` trừ khi bạn truyền `--machine-local`. Để biến chỉ-máy-này thành mặc định, hãy đặt [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage) trong `config.yaml`; `--shared` khi đó lưu một dự án vào `config.yaml`. Hộp thoại **Add project** của dashboard đưa ra cùng lựa chọn và bắt đầu từ cài đặt này. Chỉnh sửa và xóa ở lại nơi dự án được lưu.

Di chuyển một dự án đã lưu giữa hai nơi:

```bash
skillshare project localize shop-web --dry-run --json   # giữ một bản sao chỉ trên máy này
skillshare project share shop-web --dry-run --json      # chuyển nó vào config.yaml
```

`localize` sao chép một dự án trong `config.yaml` sang máy này mà không thay đổi `config.yaml`, tách file hay sync. Các máy khác giữ phiên bản trong `config.yaml`; máy này dùng bản sao của nó. `share` ghi một dự án chỉ thuộc máy này vào `config.yaml` và xóa bản sao cục bộ. Khi `config.yaml` đã có dự án với cài đặt khác, `share` hỏi trước khi thay thế chúng; `--yes` thay thế chúng mà không hỏi. Cả hai đều không làm gì khi dự án đã ở nơi đó, và không lệnh nào sync.

Một dự án cục bộ thay thế toàn bộ mục trong `config.yaml` tại cùng thư mục gốc đã chuẩn hóa (`~` được mở rộng, đường dẫn được làm sạch; các thư mục gốc symlink của dự án vẫn riêng biệt). Các lần xóa được lưu bởi v0.29.0 đã ẩn một dự án trong `config.yaml` trên máy đó; chúng vẫn ẩn cho tới khi dự án được thêm lại. Tên trùng tại các thư mục gốc khác nhau và thư mục gốc đã chuẩn hóa trùng trong một lớp bị từ chối. MCP server và hook của một dự án luôn nằm dưới `mcp.projects` và `hooks.projects` trong `config.yaml`, bất kể dự án tự nó được lưu ở đâu.

Registry có phiên bản là `projects/<config-identity>.yaml` dưới `$XDG_STATE_HOME/skillshare` khi được đặt, nếu không là `~/.local/state/skillshare` trên macOS/Linux hoặc `%LOCALAPPDATA%\skillshare\state` trên Windows. Hãy giữ các ghi đè trạng thái rõ ràng ở cục bộ. Danh tính theo đích cấu hình tuyệt đối đã phân giải: các bí danh symlink cấu hình chia sẻ trạng thái, các file cấu hình khác nhau thì không, và việc di chuyển đích bắt đầu một registry mới. Việc đọc không tạo file trạng thái nào. Các phiên bản registry sai định dạng hoặc không được hỗ trợ sẽ đóng kín khi thất bại (fail closed).

Hành động **Convert** của dashboard thay thế các target thông thường bằng một khai báo `projects` trong `config.yaml` trong một lần ghi. Các thư mục gốc đã khai báo, bị ghi đè cục bộ, hoặc bị ẩn trên máy này không thể chuyển đổi. Các target cũng vậy khi lần sync tiếp theo khi đó sẽ thay đổi skill hoặc agent nào một thư mục nhận được, ví dụ vì tên mới, `<project>@<tool>`; thông báo nêu tên chúng. Trình chỉnh sửa cấu hình thô kiểm tra YAML đã gửi cả khi có và khi không có các dự án của máy này trước khi ghi nó.

## Giữ file đã sync khỏi git status {#git-exclude}

Skill, agent và extras mà sync ghi vào một checkout dự án xuất hiện trong `git status` dưới dạng file mới. Để ẩn chúng chỉ trên máy của bạn, hãy bật `git_exclude` cho dự án, hoặc [`projects_git_exclude`](/docs/reference/targets/configuration#projects-git-exclude) cho mọi dự án:

```bash
skillshare project edit shop-web --git-exclude --sync
```

Mỗi lần sync sau đó liệt kê các đường dẫn nó đã đưa vào thư mục trong `.git/info/exclude` của checkout, một file Git đọc giống `.gitignore` nhưng không bao giờ commit. Không có gì trong repo thay đổi, nên đồng đội không bị ảnh hưởng.

- **Chỉ những gì sync đã đưa vào.** Danh sách chứa các mục skill và agent mà sync đã đặt vào các thư mục công cụ của dự án, manifest sao chép, và các file mà extras riêng của dự án hoặc extras cấp cao nhất ghi bên trong thư mục, kể cả các file mà một tiện ích mở rộng biến đổi tạo ra (bất kỳ file nào mang tên của một file đã tạo đều tính, ngay cả file đã chỉnh sửa kể từ đó). Mỗi dòng được neo vào một đường dẫn, nên một skill bạn tạo trong cùng thư mục vẫn xuất hiện trong `git status`.
- **Một khối cho mỗi dự án.** Các dòng nằm giữa `# BEGIN SKILLSHARE PROJECT <folder>` và `# END SKILLSHARE PROJECT <folder>`. Mỗi lần sync viết lại khối, nên một target hoặc skill bị loại bỏ không để lại dòng nào. Các dòng ngoài khối là của bạn và giữ nguyên như cũ.
- **Thay đổi áp dụng khi lưu.** `project add`, `project edit` và việc lưu của dashboard viết lại khối ngay lập tức, nên tắt cài đặt sẽ xóa nó. Một thay đổi trong dashboard ghi vào thư mục và lưu cấu hình, chẳng hạn một vị trí instructions được thêm ở đó, cũng vậy. `project remove` xóa nó.
- **File đã theo dõi bị bỏ ra.** Một đường dẫn đã đưa vào mà repo đã theo dõi không được liệt kê, vì `info/exclude` không thể ẩn nó. `skillshare doctor` cảnh báo về từng file như vậy, và về một thư mục dự án không nằm trong một cây làm việc Git.
- **Worktree và thư mục con.** Một worktree liên kết chia sẻ `info/exclude` của checkout chính, và một dự án trong thư mục con của một repo nhận các dòng neo từ đỉnh của repo.
- **Không chạm vào:** các file mà một extra chỉnh sửa tại chỗ (chế độ `import`, `prepend`, `append`), file MCP và hook được ghi vào thư mục, extras được đưa vào một thư mục không phải dự án đã đăng ký, và bất cứ thứ gì trong một lần chạy thử.

## Các trình ghi dự án đồng thời {#concurrency}

Các thay đổi dự án qua CLI và dashboard chia sẻ một khóa `gofrs/flock` bên cạnh registry cục bộ trong thư mục trạng thái của nó, được khóa theo đích cấu hình toàn cục đã phân giải, chờ tối đa 10 giây, và tải lại sau khi giành được nó. Các symlink cấu hình chia sẻ cùng một khóa. Việc đọc và chạy thử không tạo hay giành nó. Các ứng viên từ chối các snapshot cục bộ hoặc dùng chung đã thay đổi kể từ khi tải trước khi tách hoặc ghi. Một thay đổi tới cả hai nơi, chẳng hạn `share`, ghi `config.yaml` trước và registry cục bộ sau, nên một lần ghi bị gián đoạn không bao giờ làm mất dự án. Các trình ghi cấu hình dùng chung khác, kể cả `target`, MCP, hook và các bên gọi `Config.Save()` thông thường, vẫn nằm ngoài sự bảo vệ này; các lần ghi đồng thời qua những đường đó vẫn có thể ghi đè thay đổi.

## Liên quan {#related}

- [Nhiều dự án, một cấu hình](/docs/how-to/recipes/many-projects-one-config)
- [Các trường cấu hình dự án](/docs/reference/targets/configuration#projects)
- [Cài đặt MCP của dự án](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config)
