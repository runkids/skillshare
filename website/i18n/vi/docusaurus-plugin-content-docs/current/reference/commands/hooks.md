---
sidebar_position: 4
description: Tài liệu tham khảo cho skillshare hooks, lệnh quản lý các hook có tên và sync chúng vào cấu hình hook gốc của từng Agent hoặc Git, bao gồm các trường source, tài khoản, hook Git và khôi phục.
---

# hooks

Quản lý các hook có tên và sync cấu hình gốc của từng Agent hoặc Git nhận chúng.
Dùng trang **Hooks** của dashboard để thêm, chỉnh sửa, nhập, bật hoặc tắt các mục,
rồi xem trước trước khi sync. Trang này vẽ mọi hook tìm thấy, dù có được quản lý hay không,
thành các đường đi từ thời điểm khởi động hook, qua chương trình hoặc hook của Skillshare,
tới Agent chạy nó:

- Đường liền là đang chạy, đường nét đứt là đang chờ sync, còn đường kết thúc bằng dấu chéo
  là chạy một file script không có trên máy này.
- Chọn một chương trình hoặc hook để xem nó chạy ở đâu, đọc lệnh và script, hoặc chỉnh sửa
  hay gỡ nó. Chọn một thời điểm hoặc một Agent để chỉ xem các hook của nó.
- **Phát cuộc trò chuyện** đi lần lượt qua các thời điểm và cho thấy hook nào chạy ở mỗi thời điểm.
- **Ai ghi hook** liệt kê các chương trình tự ghi hook của mình, và thời điểm Skillshare
  thấy từng chương trình lần đầu. Ở đó, hoặc trong panel của chương trình, bạn có thể ẩn nó khỏi trang
  hoặc [chặn nó](#blocked).

Số lần chạy tính trong 7 ngày gần nhất và lấy từ bản ghi phiên của chính Claude, bản ghi duy nhất
có lưu các lần chạy hook, và chỉ cho một số thời điểm. Cửa sổ hẹp thay vào đó liệt kê các hook
theo thời điểm. Hook cũng xuất hiện trong **Targets** đích và
**Projects**, **Sync**, và **Settings → Backups**. Trang **Hooks** chỉ hoạt động
khi trình duyệt mở dashboard bằng `localhost`, một địa chỉ IP hoặc một origin
đáng tin cậy; xem [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy).

**Thêm hook** bắt đầu từ một ví dụ hoặc một form trống, rồi hỏi khi nào chạy, chạy gì
và ở những Agent nào, kèm bản xem trước cuộc trò chuyện và nội dung mà sync sẽ ghi.
**Nhờ AI viết** đưa cho bạn một prompt để dán vào bất kỳ AI nào, rồi đọc câu trả lời của nó vào
form; không có gì chạy cho tới khi bạn lưu và sync. **Dán cấu hình có sẵn** đọc các hook
sao chép từ nơi khác, dù là cấu hình hay code.

**Trình sửa đầy đủ** có mọi trường. Chọn các target ở bên phải; bên trái cho thấy mỗi target
chạy gì, và mỗi target có một tab khi bạn chọn nhiều hơn một. Khi một target dạng lệnh đang trống và một target đã chọn khác có lệnh,
nó đề nghị sao chép chúng. Nếu một bộ lọc `matcher` không thể chuyển sang target
nhận, hộp thoại nêu tên các sự kiện bị ảnh hưởng và đề nghị sao chép mà không có các bộ lọc đó.
Bộ lọc `Interrupt` của Claude Code khớp với source (`user`, `session`, hoặc
`system`), không phải tên công cụ. Codex không dùng bộ lọc cho `Interrupt`.

Dùng menu của một hàng hook để xem cấu hình gốc hoặc mã cho từng target,
bao gồm các file script và đường dẫn đích. Bản xem trước chỉ đọc này hiển thị
phần đóng góp của hook đó; các file dùng chung giữ nguyên các cài đặt khác của chúng. Hook đã tắt có thể
được kiểm tra nhưng không xuất bản gì cả.

## Lệnh

```bash
skillshare hooks
skillshare hooks list --json
skillshare hooks add check --file ./check.yaml
skillshare hooks edit check --file ./updated-check.yaml --sync
skillshare hooks import --from claude --json
skillshare hooks import imported --from claude --file ./settings.json --dry-run
skillshare hooks disable check --sync
skillshare hooks enable check --sync
skillshare hooks sync --dry-run --json
skillshare hooks sync
skillshare hooks sync check --replace --dry-run
skillshare hooks sync check lint --replace --dry-run
skillshare hooks sync --trust -g
skillshare hooks sync --trust --yes -g
skillshare hooks sync --trust --yes --json -g
skillshare sync hooks --dry-run --json
skillshare sync hooks
skillshare hooks remove check --sync
skillshare hooks remove check --keep-files
skillshare hooks restore BACKUP_ID --dry-run
skillshare hooks restore BACKUP_ID
skillshare hooks external
skillshare hooks external add --command '*/moshi-hook *' --dry-run
skillshare hooks external remove --file 'moshi-hooks*'
skillshare hooks blocked
skillshare hooks blocked add --command '*/pane-status.sh *' --dry-run
skillshare hooks blocked remove --command '*/pane-status.sh *'
```

Không có lệnh con, `hooks` liệt kê các mục. `add` và `edit` đọc một tài liệu Entry JSON
hoặc YAML từ `--file`. Nhập mà không có tên sẽ liệt kê các ứng viên, mỗi ứng viên cho một
sự kiện Agent hoặc file; chọn một tên để lưu. Lưu một lần nhập sẽ tiếp quản các
đăng ký mà nó đã đọc tại chỗ: lần sync tiếp theo áp dụng chúng mà không cần `--replace`,
và các sự kiện bạn không nhập vẫn không được quản lý. Khi nhập trực tiếp từ
thư mục gốc của một target (không có `--file`), các file mã phẳng (Pi, Oh My Pi, Amp,
OpenCode) và file hook Copilot ghi `skillshare-NAME` khi sync và loại bỏ
file gốc đã nhập sau khi backup (một file `skillshare-NAME`
hiện có cùng tên được áp dụng tại chỗ, ngoại trừ trên OpenCode v2, mà
đầu ra của nó là một thư mục gói); `hooks restore` có thể đưa một
file gốc đã loại bỏ trở lại, trong khi nhập bằng `--file` đọc file được cung cấp mà không
loại bỏ nó. Nhập chỉ đọc cấu hình hoặc mã và không bao giờ chạy nó.

`hooks list` cũng hiển thị các source mà một Agent tải nhưng nhập không bao giờ đọc: các bảng
`[hooks]` nội tuyến của Codex trong `config.toml`, `hooks/pre` và `hooks/post` của OMP,
`hooks/hooks.json` cũ của Droid, `settings.local.json` của Claude trong một dự án,
file được quản lý mà `managed_hooks_path` của Muse nêu tên, các thư mục plugin Pi Roam có hook trong
`worker.ts` hoặc `src/worker.ts` (cả `.tsx`), và hook cấu hình Git. Chúng hiển thị là `left as is` thay vì `not managed`, mang
`"importable": false` trong `--json`, và xuất hiện trong dashboard mà không có nút Review.

Hộp thoại **Hooks trong các target** của dashboard, nằm dưới **Ai ghi hook** khi có hook hoặc rule bỏ qua để liệt kê, mở mà không có hook nào được chọn; chọn những hook
cần nhập. Nó cũng có thể chỉnh sửa hoặc gỡ bỏ một hook trong file cài đặt của Agent của nó
mà không nhập nó. Điều này hoạt động với mọi Agent mà hook của chúng là
cấu hình: các sự kiện trong một file cài đặt (Claude, Codex, Gemini, Cursor, Qwen,
Muse, và `hooks.json` của Droid), một khối có tên của Antigravity, hoặc một file hook Copilot,
nơi việc gỡ bỏ hook sẽ xóa file đó. Hook là mã (Pi, Oh My Pi,
Amp, OpenCode) phải được nhập trước; thư mục plugin Pi Roam chỉ được hiển thị. Hộp thoại hiển thị diff của file trước khi
bất cứ thứ gì được ghi và backup file; hook vẫn không được quản lý.

Thêm, chỉnh sửa, nhập, bật, tắt và gỡ bỏ chỉ lưu source trừ khi `--sync`
được cung cấp. Sync và restore luôn xem trước lại trước khi áp dụng.
`sync hooks` là bí danh chỉ dành cho tài nguyên; `sync --all` bao gồm hook và kiểm tra
xung đột gốc trước khi các tài nguyên khác thay đổi. Đầu ra JSON của nó có một kết quả `hooks`
bên cạnh các kết quả tài nguyên khác. Đây là các thao tác riêng biệt,
không phải một giao dịch.

| Tùy chọn | Ý nghĩa |
|---|---|
| `--file PATH` | Entry JSON/YAML cho add/edit; cấu hình gốc hoặc mã cho import. Với `external` hoặc `blocked`: tên file hoặc thư mục hook, không phải đường dẫn |
| `--command PATTERN` | Với `external` hoặc `blocked`: lệnh của một hook. Xem [bên dưới](#external) |
| `--from AGENT` | Định dạng Agent gốc hoặc cấu hình Agent/tài khoản hiện có cần nhập |
| `--sync` | Lưu và sync thay đổi |
| `--keep-files` | Với `remove`: ngừng quản lý hook và giữ nguyên các mục gốc của nó. Không dùng với `--sync`. Xem [bên dưới](#stop-managing-a-hook) |
| `--replace` | Thay thế rõ ràng một mục source hiện có hoặc đầu ra gốc xung đột cho mục đó. `hooks sync` chấp nhận nhiều tên để tiếp quản chúng cùng nhau |
| `--trust` | Với `hooks sync`: cũng ghi nhận sự tin cậy của Codex cho các hook Skillshare sở hữu. Xem [Sự tin cậy của Codex](#codex-trust) |
| `--yes`, `-y` | Với `--trust`: bỏ qua câu hỏi và tin cậy các hook được liệt kê. Xem [Sự tin cậy của Codex](#codex-trust) |
| `--dry-run`, `-n` | Xem trước mà không lưu hoặc ghi cấu hình gốc |
| `--json` | Đầu ra có cấu trúc |
| `--revision ID` | Yêu cầu bản sửa đổi xem trước khớp |
| `--global`, `-g` | Cấu hình Skillshare toàn cục |
| `--project`, `-p` | Cấu hình Skillshare cục bộ của dự án |

Dùng `hooks list --json` để xem ID backup và đường dẫn đích chính xác. Mỗi
hàng `plan.changes` cho một file cài đặt hoặc hook dùng chung liệt kê, trong `commands` theo
sự kiện, các lệnh nó ghi (hoặc, với một mục rời khỏi file, lấy ra), để một
lệnh tìm thấy trong file đó có thể được truy về mục của nó. Một cấu hình đã thay đổi
làm mất hiệu lực bản xem trước; hãy làm mới nó trước khi lưu hoặc sync. Một mục không hợp lệ
không làm danh sách thất bại: `source.problems` nêu tên nó kèm lỗi của nó
(và, với một nhóm hook Antigravity, một `fix` với các sự kiện đã viết lại), và
`plan` bị bỏ qua cho tới khi mọi vấn đề được sửa hoặc gỡ bỏ.

## Ngừng quản lý một hook {#stop-managing-a-hook}

```bash
skillshare hooks remove check --keep-files
```

Điều này gỡ `check` khỏi source và quên những đăng ký gốc và
file nào Skillshare đã ghi cho nó. Không có file Agent nào thay đổi. Từ đó trở đi những mục đó
là của bạn: sync không gỡ bỏ cũng không cập nhật chúng, và `hooks import` đề nghị chúng
lại, trừ thư mục plugin Pi Roam. `--keep-files` không thể kết hợp với `--sync`. Hộp thoại gỡ bỏ của dashboard
đề nghị nó dưới dạng **Stop managing**, trên trang Hooks và trong tab **Hooks** của một dự án.
**Remove from source only** thì khác: lần sync tiếp theo xóa
các mục của hook khỏi các file Agent.

`--keep-files` không khả dụng cho binding Git; xem [Hook Git](#git-hooks).

Chỉ phạm vi bạn gỡ nó khỏi mới thay đổi. Ngừng một hook toàn cục giữ nguyên
hook cùng tên của một dự án vẫn được quản lý, và ngược lại. Để quản lý
các mục lại, hãy nhập chúng.

## Hook do công cụ khác cài đặt {#external}

Một số công cụ ghi hook riêng của chúng vào file của một Agent và viết lại chúng mỗi lần
nâng cấp. Nêu tên chúng trong `hooks.external` để Skillshare ngừng đề nghị quản lý chúng:

```yaml
hooks:
  external:
    - command: '*/moshi-hook *'   # hook trong file cài đặt, khớp theo lệnh
    - file: moshi-hooks*          # file hoặc thư mục hook, khớp theo tên
```

Hoặc thêm và gỡ rules từ dòng lệnh. Đặt mẫu trong dấu nháy, để shell
truyền `*` như đã viết:

```bash
skillshare hooks external add --command '*/moshi-hook *'   # liệt kê các hook nó bỏ qua, rồi thêm nó
skillshare hooks external                                  # mỗi rule kèm các hook nó bỏ qua
skillshare hooks external remove --command '*/moshi-hook *'
```

`add` và `remove` nhận `--dry-run` để xem trước và `--json`. `add` ghi một rule
ngay cả khi nó không khớp hook nào trên máy này, vì công cụ có thể được cài đặt
ở nơi khác; một rule đã có trong danh sách không bị thêm hai lần. `remove` từ chối một
rule không có trong danh sách. `-p` ghi cấu hình của dự án.

`*` khớp với bất kỳ chuỗi ký tự nào, bao gồm `/` và khoảng trắng. Một rule `command`
khớp với một hook trong file cài đặt khi mọi handler của hook đó chạy một lệnh
mà rule khớp; một hook còn có handler prompt hoặc HTTP vẫn không được quản lý.
Với Copilot, cả `bash` và `powershell` phải khớp, và một file hook chỉ được tính
khi mọi hook trong đó khớp, vì nó được nhập toàn bộ. Một rule `file` khớp với
tên của một file mã (Pi, Oh My Pi, Amp, OpenCode), một thư mục gói OpenCode v2,
một thư mục plugin Pi Roam hoặc một file hook Copilot, không phải đường dẫn. `moshi-hooks*.ts` chỉ khớp file `.ts`;
`moshi-hooks*` còn khớp một thư mục như `moshi-hooks-tui`.

Hook khớp hiển thị là `external` trong `hooks list`, không có `!`. `--json` liệt kê
chúng dưới `external` thay vì `unmanaged`; một mục file cài đặt ở đó cũng
liệt kê, dưới `commands`, các lệnh một rule đã khớp trong mỗi sự kiện. Trang Hooks của dashboard
không vẽ chúng. `hooks import` không đề nghị chúng. Để nhập một file như vậy dù sao đi nữa,
hãy nêu tên nó: `hooks import moshi-hooks --from omp`. Với một file cài đặt, nêu tên
ứng viên của sự kiện, như `claude-stop`. Điều này chỉ hoạt động khi mọi
hook không được quản lý của sự kiện đó khớp một rule; nếu không, tên đó là ứng viên
của hook riêng của bạn và bỏ qua hook của công cụ. Rules chỉ sắp xếp các hook Skillshare không
quản lý; một hook được quản lý vẫn được quản lý.

Danh sách nằm trong cấu hình, nên nó áp dụng trên mọi máy sử dụng nó. Một
cấu hình dự án có thể có danh sách riêng. Danh sách toàn cục cũng áp dụng cho các
thư mục gốc `hooks.projects`.

Trong hộp thoại **Hooks trong các target** của dashboard, **Bỏ qua hook này** (nút
eye-off trên một hook) mở một hộp thoại với Agent, file và
lệnh của hook, cùng một rule được đề xuất: tên file của công cụ, hoặc chương trình của nó trong bất kỳ
thư mục nào với bất kỳ đối số nào. Khi một sự kiện chạy nhiều lệnh, bạn chọn
lệnh cần bỏ qua. Hộp thoại liệt kê mọi hook rule sẽ bỏ qua trước khi bạn thêm
nó, và việc thêm lưu nó vào cấu hình ngay lập tức. Trên trang Hooks, **Ẩn ở đây**
thêm cùng loại rule cho cả một chương trình. **Hook bị bỏ qua** liệt kê các
rule kèm các hook mỗi rule bỏ qua; gỡ một rule sẽ hỏi trước.

## Chặn hook của một công cụ {#blocked}

Một số công cụ thêm lại hook của chúng mỗi lần khởi động hoặc cập nhật. Một rule trong
`hooks.blocked` khiến mỗi lần sync gỡ chúng ra lại:

```yaml
hooks:
  blocked:
    - command: '*/pane-status.sh *'   # hook trong file cài đặt, khớp theo lệnh
    - file: pane-status*              # file hoặc thư mục hook, khớp theo tên
```

```bash
skillshare hooks blocked add --command '*/pane-status.sh *'   # liệt kê những gì sẽ bị gỡ, rồi thêm rule
skillshare hooks sync --dry-run                               # bản xem trước đầy đủ
skillshare hooks sync                                         # gỡ chúng, kèm backup từng file
skillshare hooks blocked                                      # mỗi rule kèm các hook đang khớp
skillshare hooks blocked remove --command '*/pane-status.sh *'
```

Rule khớp theo cùng cách như [`hooks.external`](#external), và `add` cùng `remove`
nhận cùng các cờ `--dry-run`, `--json`, `-g` và `-p`. Thêm một rule chỉ thay đổi
cấu hình; lần sync tiếp theo mới gỡ hook. Hook mà bất kỳ cấu hình Skillshare nào quản lý
không bao giờ bị rule gỡ. Hook khớp cả hai danh sách thì bị gỡ.

Trong một nhóm chạy nhiều lệnh, chỉ những lệnh khớp bị gỡ. Sync không ghi qua liên kết, không
xóa thư mục, và không sửa các file mà nó chỉ đọc, chẳng hạn hook viết trong `config.toml` của
Codex. Hook khớp ở những nơi đó vẫn được giữ lại: `hooks blocked` liệt kê nó kèm lý do, và bản
xem trước khi sync hiển thị nó là `inactive`.

Gỡ một rule không đưa hook trở lại. Khôi phục file từ backup
bằng `hooks restore`, hoặc để công cụ ghi lại chúng.

v0.38.10 trở về trước không biết `hooks.blocked`. Chúng báo cấu hình hooks không hợp lệ,
vì vậy hãy cập nhật Skillshare trên mọi máy dùng chung cấu hình trước khi thêm rule.

Trong dashboard, **Chặn** trong panel của một chương trình, hoặc **Chặn** bên cạnh chương trình đó
dưới **Ai ghi hook**, hiển thị các file sẽ thay đổi, rồi lưu rule và gỡ hook. **Bỏ chặn**, hoặc
**Cho phép** ở đó, xóa rule.
Để gỡ hook mà không tạo rule, dùng **Gỡ**: nó backup từng file, và **Hoàn tác** mở
bản backup đó.

## Các trường source

Khai báo nằm trong `hooks.entries` trong cấu hình Skillshare đã chọn. Một tên
xác định một mục; `bindings` của nó chọn các Agent nhận và chứa các
định nghĩa gốc của chúng. Một map bindings trống giữ mục chỉ trong Skillshare.

```yaml
hooks:
  entries:
    check:
      description: Run the project's check after Claude finishes
      enabled: true
      bindings:
        claude:
          events:
            Stop:
              - hooks:
                  - type: command
                    command: "make check"
                    timeout: 120
```

File được truyền tới `hooks add check --file check.yaml` chỉ chứa Entry:
`description`, `enabled` và `bindings`, không có vỏ bọc `hooks.entries`.

Skillshare ghi phần `hooks` theo kiểu khối thụt lề, và mỗi lần lưu
mở ra các mục mà một lần chỉnh sửa trước để trên một dòng. Nút **Chỉnh sửa config.yaml** trên
trang Hooks mở **Settings → Files** tại phần `hooks:`. Ở đó,
nhấp vào một khóa `hooks` giải thích nó trong panel bên phải, và **Beautify** mở ra
các phần một dòng lồng nhau trong khi các danh sách ngắn như `targets: [claude, codex]`
vẫn ở trên một dòng.

| Trường | Ý nghĩa |
|---|---|
| `description` | Mô tả tùy chọn |
| `enabled` | Mặc định là true; false giữ lại source và gỡ bỏ các đầu ra thuộc sở hữu không thay đổi ở lần sync tiếp theo |
| `bindings` | Map từ ID Agent gốc tới binding |
| `bindings.AGENT.events` | Map sự kiện gốc cho Agent dạng lệnh/cấu hình |
| `bindings.AGENT.code` | Source extension/plugin gốc được cung cấp cho Pi, Pi Roam, OMP, Amp hoặc OpenCode |
| `bindings.AGENT.codeFile` | Thay cho `code`: một đường dẫn, tương đối với thư mục của cấu hình, mà nội dung của nó được dùng làm `code` |
| `bindings.git.commands` | Hook cấu hình Git có tên: `events`, `command`, `parallel` tùy chọn |
| `bindings.AGENT.files` | File script UTF-8 tùy chọn cho binding lệnh, khóa theo tên file tương đối; một giá trị là nội dung hoặc `{from: path}`, được đọc như `codeFile` |

ID Agent là `claude`, `codex`, `gemini`, `copilot`, `cursor`, `droid`, `qwen`,
`antigravity`, `muse`, `pi`, `pi-roam`, `omp`, `amp`, `opencode` và `git`. `factory` được chấp nhận làm bí danh cho
`droid`, và `antigravity-cli` cùng `agy` cho `antigravity`. Một binding cũng có thể
nêu tên một target tài khoản được khai báo dưới `targets` trong chế độ toàn cục.
Giữ tên sự kiện, matcher, loại handler, lệnh, đơn vị thời gian chờ và payload
theo định dạng gốc của từng Agent. Skillshare không dịch hành vi thời gian chạy của một Agent
sang của Agent khác. Tên sự kiện được kiểm tra đối chiếu với các sự kiện được tài liệu hóa của từng Agent dạng lệnh:
một tên không xác định, như `Stopp` viết sai, là một
cảnh báo trong bản xem trước và trong `warnings` của kế hoạch, không bao giờ là yếu tố chặn sync, vì
Agent bổ sung sự kiện theo thời gian. Mã Pi, Pi Roam, OMP, Amp và OpenCode không được kiểm tra.

Pi, Pi Roam, OMP, Amp và OpenCode dùng API extension/plugin riêng của chúng. Cung cấp mã khớp với
phiên bản Agent đã cài đặt, bao gồm các import của nó. Skillshare ghi nó vào một
file `skillshare-NAME.ts` chuyên dụng (OpenCode v1), một gói thư mục OpenCode v2 hoặc một [thư mục plugin Pi Roam](#pi-roam), mà không sinh ra một môi trường chạy hook phổ quát.

Mã và script dài hơn có thể nằm trong file riêng, mà tsconfig, shellcheck hoặc
một trình chỉnh sửa có thể kiểm tra. Dùng `codeFile` thay cho `code`, và `{from: path}` thay cho một
giá trị `files`; giá trị nội tuyến vẫn hoạt động. Cả hai được đọc mỗi lần cấu hình được
đọc, nên hãy chỉnh sửa file và chạy `hooks sync`; một thay đổi thực hiện sau bản xem trước làm
việc áp dụng thất bại vì lỗi thời. Một đường dẫn phân giải theo thư mục của cấu hình chứa
mục (`.skillshare/` trong một dự án, thư mục cấu hình toàn cục cho `hooks.projects`;
với `hooks add|edit --file`, thư mục của cấu hình đã chọn, không phải của file mục),
phải ở bên trong nó, và không được đi qua một symlink. Một file bị thiếu làm
mục không hợp lệ: `hooks list` và dashboard vẫn hiển thị nó, và việc ghi hook cùng
`sync --all` dừng lại cho tới khi nó được sửa hoặc gỡ bỏ, như với mọi mục không hợp lệ khác. Lưu một mục giữ nguyên các
tham chiếu. Chỉnh sửa mã hoặc một script trong dashboard lưu nó nội tuyến. JSON
(`hooks list --json`, Web API) mang nội dung trong `code` và `files`, với các
tham chiếu trong `codeFile` và `filesFrom`; một mục gửi lại với cả hai phải gửi
nội dung hiện tại của file. Một file Entry JSON cũng có thể viết một giá trị `files` dưới dạng
`{"from": path}`.

```yaml
hooks:
  entries:
    lint:
      bindings:
        pi:
          codeFile: hooks/lint.pi.ts
        cursor:
          events:
            afterFileEdit:
              - command: .cursor/hooks/skillshare/lint/lint.sh
          files:
            lint.sh: { from: hooks/lint.sh }
```

### Script lưu cùng hook {#files}

`files` của một Agent dạng lệnh được ghi vào thư mục `hooks/skillshare/<entry>/` của nó.
Viết `{files}` trong lệnh ở chỗ cần đặt thư mục đó, và sync điền vào cho từng
Agent và từng máy:

```yaml
hooks:
  entries:
    lint:
      bindings:
        claude:
          events:
            PostToolUse:
              - matcher: Edit|Write
                hooks:
                  - type: command
                    command: sh {files}/lint.sh
          files:
            lint.sh: |
              #!/bin/sh
              npm run lint >&2 || exit 2
```

Trong một dự án, đường dẫn không bao giờ chứa tên máy của bạn: nó bắt đầu từ biến dự án
riêng của Agent như `$CLAUDE_PROJECT_DIR`, từ thư mục gốc repository với Codex, hoặc từ
thư mục dự án. File bạn commit chạy được trên mọi máy. `{files}` chỉ được thay thế trong binding có `files`; một lệnh
tự nêu tên thư mục vẫn hoạt động. Với Git, xem [Git hooks](#git-hooks).

v0.38.10 trở về trước chỉ thay `{files}` cho Git. Các máy dùng chung một cấu hình nhưng chạy
phiên bản khác nhau sẽ lần lượt ghi đè lệnh như vậy, vì vậy hãy cập nhật tất cả trước.

### Binding mã Pi Roam {#pi-roam}

Pi Roam (1.12 trở lên) chạy hook từ plugin: một thư mục có `plugin.json` và một
`worker.ts` thêm một harness extension. Cung cấp `worker.ts` dưới dạng `bindings.pi-roam.code`
và Skillshare ghi toàn bộ thư mục `~/.config/pi/plugins/skillshare-NAME/`
(`$XDG_CONFIG_HOME/pi/plugins/` trên Linux khi biến đó được đặt):

| File | Nội dung |
|---|---|
| `worker.ts` | Mã của bạn, giữ nguyên |
| `plugin.json` | name, title và description của plugin |
| `plugin.ts` | Export `hookPlugin`, tên riêng của plugin, để `worker.ts` import |

```yaml
hooks:
  entries:
    no-rm-rf:
      bindings:
        pi-roam:
          code: |
            import { contribute, defineFacet } from "@earendil-works/pi-roam/v1";
            import { defineExtension, hook, ToolTask } from "@earendil-works/pi-roam/v1/worker";
            import { HarnessPlugins } from "@earendil-works/pi-roam/v1/worker/harness";
            import { hookPlugin } from "./plugin.ts";

            const id = hookPlugin.id("hooks");

            export default defineFacet((host) => {
              contribute(host, id, (self) => {
                self.contribute(HarnessPlugins, [
                  defineExtension({
                    name: id,
                    hooks: [
                      hook(ToolTask, {
                        beforeTool: (call) =>
                          call.name === "bash" && String(call.arguments.command).includes("rm -rf")
                            ? { block: "rm -rf is not allowed" }
                            : undefined,
                      }),
                    ],
                  }),
                ]);
              });
            });
```

Lấy id từ `hookPlugin`, như ở trên: Pi Roam bỏ qua plugin có id mà plugin khác đã dùng.
Xem [hướng dẫn harness](https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md)
để biết các hook khác.

Pi Roam đang chạy giữ các plugin đã tải. Sau khi sync, nhấn **Apply** trong Pi Roam hoặc chạy
`pi-roam apply`; Skillshare không khởi động lại nó và cũng không kiểm tra mã có biên dịch được không. Pi Roam tải các
plugin này cho toàn bộ máy và không có plugin riêng cho từng dự án, nên binding bị từ chối trong chế độ dự án,
dưới `hooks.projects` và trên một tài khoản.

Mọi máy dùng chung cấu hình này cần một bản phát hành Skillshare biết `pi-roam`: bản cũ hơn
báo Agent không được hỗ trợ và không sync hook nào. Để đưa lại một hook đã gỡ, hãy thêm nó lần nữa;
mỗi bản sao lưu khôi phục một file của thư mục, không phải toàn bộ plugin.

Skillshare chỉ ghi `worker.ts` của một hook. Plugin còn có trang, dữ liệu lưu trữ hoặc
lời nhắc phê duyệt là một plugin hoàn chỉnh: cài đặt nó bằng
[`plugin add`](./plugin.md#pi-roam). Thư mục plugin bạn tự tạo xuất hiện trong `hooks list` khi
file worker của chúng thêm một hook, và không bao giờ bị nhập hay gỡ bỏ.

### Binding mã Oh My Pi {#omp}

Dùng `bindings.omp.code` với API extension của phiên bản OMP đã cài đặt của bạn.
Skillshare sao chép source nguyên văn; nó không dịch các sự kiện shell hoặc
thực thi extension để xác thực nó. OMP không có câu hỏi tin cậy dự án, nên một
extension dự án đã sync có thể thực thi ở lần khởi động OMP tiếp theo.

Các factory `hooks/pre` và `hooks/post` của OMP vẫn là source không được quản lý bổ sung.
Chúng được liệt kê nhưng không nhập vào `extensions`, điều đó có nguy cơ tải
cùng một factory hai lần. Nhập một extension độc lập hiện có từ target
(không có `--file`) áp dụng nó: lần sync tiếp theo ghi `skillshare-NAME.ts` và
xóa file gốc sau khi backup (một `skillshare-NAME.ts` hiện có
cùng tên được áp dụng tại chỗ), và `hooks restore` có thể đưa
file gốc trở lại.

Cả Pi và OMP đều tuân theo `PI_CODING_AGENT_DIR`. Nếu các binding phân giải tới cùng một
file đầu ra, Skillshare chặn kế hoạch trước khi ghi. Dùng các thư mục tài khoản
tường minh riêng biệt khi quản lý cả hai.
File script được lưu dưới thư mục cấu hình Agent
`hooks/skillshare/NAME/`; lệnh giữ nguyên các macro gốc hoặc đường dẫn tường minh
bạn cung cấp. Kiểm tra các đường dẫn chính xác trong bản xem trước.

## Đích gốc {#native-destinations}

| Agent | Mặc định toàn cục | Mặc định dự án | Dạng gốc |
|---|---|---|---|
| Git | `$XDG_CONFIG_HOME/git/skillshare/hooks.gitconfig` (mặc định `~/.config/git/…`) | `<git-common-dir>/skillshare/hooks.gitconfig` | Các phần `hook.<name>` của Git 2.54+ |
| [Claude Code](https://code.claude.com/docs/en/hooks) | `~/.claude/settings.json` | `.claude/settings.json` | Map sự kiện `hooks` với các nhóm matcher |
| [Codex](https://learn.chatgpt.com/docs/hooks) | `~/.codex/hooks.json` | `.codex/hooks.json` | Map sự kiện `hooks` được bọc |
| [Gemini CLI](https://geminicli.com/docs/hooks/reference/) | `~/.gemini/settings.json` | `.gemini/settings.json` | Map sự kiện `hooks` |
| [Copilot CLI](https://docs.github.com/en/copilot/reference/hooks-reference) | `~/.copilot/hooks/skillshare-NAME.json` | `.github/hooks/skillshare-NAME.json` | Phiên bản 1, map sự kiện `hooks` |
| [Cursor](https://cursor.com/docs/hooks) | `~/.cursor/hooks.json` | `.cursor/hooks.json` | Phiên bản 1, sự kiện lowerCamelCase gốc |
| [Factory Droid](https://docs.factory.com/harness/hooks) | `~/.factory/hooks.json` | `.factory/hooks.json` | Map sự kiện không bọc |
| [Qwen Code](https://qwenlm.github.io/qwen-code-docs/en/users/features/hooks/) | `~/.qwen/settings.json` | `.qwen/settings.json` | Map sự kiện `hooks` |
| [Antigravity](https://antigravity.google/docs/hooks) | `~/.gemini/config/hooks.json` | `.agents/hooks.json` | Khối hook có tên, mỗi hook một khối |
| [Muse Code](https://meta-models.github.io/muse-code-sdk/1.4/guides/extend/hooks/) | `$XDG_CONFIG_HOME/muse/settings.json` (mặc định `~/.config/muse/…`) | `.muse/hooks.json` | Map sự kiện `hooks` với các nhóm matcher |
| [Pi](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/extensions.md) | `~/.pi/agent/extensions/skillshare-NAME.ts` | `.pi/extensions/skillshare-NAME.ts` | Mã extension gốc |
| [Pi Roam](https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md) | `~/.config/pi/plugins/skillshare-NAME/` (Linux: `$XDG_CONFIG_HOME/pi/plugins/…` khi được đặt) | không có | Thư mục plugin có `worker.ts` (xem ở trên) |
| [Oh My Pi](https://github.com/can1357/oh-my-pi/blob/v18.6.1/docs/extensions.md) | `~/.omp/agent/extensions/skillshare-NAME.ts` | `.omp/extensions/skillshare-NAME.ts` | Mã extension OMP gốc |
| [Amp](https://ampcode.com/docs/plugin-api) | `~/.config/amp/plugins/skillshare-NAME.ts` | `.amp/plugins/skillshare-NAME.ts` | Mã plugin gốc |
| [OpenCode](https://opencode.ai/docs/plugins/) | `~/.config/opencode/plugins/skillshare-NAME[.ts]` | `.opencode/plugins/skillshare-NAME[.ts]` | File v1; gói thư mục v2 (xem bên dưới) |

Các ghi đè biến môi trường thư mục cấu hình gốc áp dụng trong phạm vi toàn cục, trừ khi
chúng trỏ tới `config_dir` của một tài khoản. Sync dự án ghi các file hook gốc bên trong bản checkout. Xác nhận `--trust` ghi riêng sự tin cậy vào home Codex của từng người dùng đã xác minh.
Các source gốc khác, như khai báo TOML nội tuyến của Codex, vẫn tách biệt.
Antigravity và CLI của nó (`agy`) đọc cùng một `hooks.json`; mỗi hook là một
khối được đặt tên theo nó, nên nhập một khối giữ nguyên tên của nó. Chỉ `PreToolUse`
và `PostToolUse` nhận nhóm matcher (`matcher` với danh sách `hooks`); các
sự kiện khác liệt kê handler trực tiếp. Antigravity bỏ qua toàn bộ file khi một
sự kiện khác chứa một nhóm `hooks`, nên một mục như vậy là một lỗi. `hooks list` và
dashboard vẫn hiển thị nó, được đánh dấu cần sửa, với sự kiện được viết lại với
các handler của nó được liệt kê trực tiếp; dashboard áp dụng bản sửa đó sau khi bạn xác nhận.
Cho tới khi mục được sửa hoặc gỡ bỏ, mọi lần ghi hook và `sync --all` đều dừng,
giữ nguyên các file target không đổi. Hook trong
`~/.gemini/antigravity-cli/settings.json` của CLI vẫn tách biệt.
Muse Code giữ hook người dùng trong `settings.json` bên cạnh các máy chủ MCP của nó và
`hooks.state` riêng, những thứ này giữ nguyên như cũ. Muse từ chối một file cài đặt không có
`schema_version`, nên sync thêm `"schema_version": 1` vào file thiếu nó. Muse
bỏ qua một handler có trường nó không liệt kê và bỏ qua mọi hook trong một file
khi một trường có kiểu sai, nên một binding như vậy là một lỗi: một handler nhận
`type: command`, `command` hoặc `commandWindows` (cũng là `command_windows`), một
`timeout` số nguyên tính bằng giây, `statusMessage`, `async`, `onFailure`,
`outputCapabilities`, `silent`, và `if` trên `PreToolUse`, `PermissionRequest`
và `PostToolUse`. `UserPromptSubmit` và `Stop` không nhận matcher. Muse tải
hook khi một phiên bắt đầu, và hook dự án chỉ trong một thư mục đáng tin cậy.
Copilot tải hook dự án từ `.github/hooks` chỉ trong một thư mục đáng tin cậy.
Sync từ chối tạo một file độc lập Droid trong khi hook nội tuyến đang hoạt động tồn tại.
Nhập chúng trước, rà soát và gỡ bỏ các hook nội tuyến gốc, rồi sync; điều này
tránh thay đổi âm thầm source gốc nào Droid tải.

## Một tài khoản khác của một Agent {#accounts}

Một target được khai báo với `agent` và `config_dir` có thể nhận hook dưới tên
riêng của nó. Tài khoản Claude, Codex, Pi, OMP và Muse dùng định dạng binding gốc của Agent của chúng.
Khóa `git` luôn có nghĩa là [hook cấu hình Git](#git-hooks), nên một tài khoản tên `git`
không nhận hook nào, và kế hoạch cảnh báo một lần khi một mục dùng binding `git`; hãy đặt cho nó
một tên khác:

```yaml
targets:
  codex-2:
    agent: codex
    config_dir: ~/.codex-2
    skills: {enabled: false}
hooks:
  entries:
    check:
      bindings:
        codex-2:
          events:
            Stop:
              - hooks:
                  - type: command
                    command: "echo checked"
```

| Agent của tài khoản | Đích gốc |
|---|---|
| `claude` | `<config_dir>/settings.json` |
| `codex` | `<config_dir>/hooks.json` |
| `pi` | `<config_dir>/extensions/skillshare-NAME.ts` |
| `omp` | `<config_dir>/extensions/skillshare-NAME.ts` |
| `muse` | `<config_dir>/settings.json` |

Script lệnh đi tới `<config_dir>/hooks/skillshare/NAME/`. Tài khoản chỉ dành cho toàn cục: cấu hình dự án và `hooks.projects` liên kết chính Agent, vì
mọi tài khoản đọc cùng các file dự án. Một `config_dir` bị thiếu bị bỏ qua
kèm cảnh báo; sync không bao giờ tạo home tài khoản.

Nếu `CODEX_HOME`, `CLAUDE_CONFIG_DIR` hoặc `PI_CODING_AGENT_DIR` trỏ tới thư mục của một tài khoản đã khai báo,
binding Agent thuần dùng home mặc định tích hợp sẵn của nó.
Kế hoạch cảnh báo và mỗi tài khoản vẫn dùng `config_dir` riêng. Các ghi đè thư mục gốc khác giữ hành vi hiện có. Muse không có biến
riêng: khi `XDG_CONFIG_HOME` làm `$XDG_CONFIG_HOME/muse` thành `config_dir` của một tài khoản,
binding `muse` thuần ghi vào `settings.json` của tài khoản đó, nên hãy chạy skillshare từ một shell mà nó không làm vậy. Các thư mục
phân giải tới cùng một vị trí, bao gồm symlink, không thể nhận hai
khóa binding trong một lần sync.

Đầu ra thuộc sở hữu mà target của nó đã bị gỡ, home của nó đã di chuyển, hoặc home tài khoản của nó
bị thiếu được giữ nguyên tại chỗ cùng bản ghi sở hữu của chúng và một cảnh báo. Restore
target hoặc thư mục để tiếp tục quản lý chúng. Để giải phóng bản ghi đang chờ của một mục
mà không thay đổi các file đó, xem trước và chạy
`skillshare hooks sync NAME --replace -g`. Gỡ một target cảnh báo nếu binding hook
vẫn nêu tên nó; cũng gỡ các binding đó trước lần sync hook tiếp theo.

Nhập từ một tài khoản bằng `skillshare hooks import --from codex-2 -g --json`.
Dashboard ghi nhãn nó là **codex-2 (Codex)** và dùng các sự kiện và trình chỉnh sửa của Codex.
Mỗi home Codex cần rà soát và tin cậy riêng đối với hook đã thay đổi trong `/hooks`;
sync không bao giờ thay đổi sự tin cậy hoặc thực thi một hook trừ khi bạn truyền `--trust`.

### Sự tin cậy của Codex {#codex-trust}

Codex chỉ chạy một hook cấp người dùng sau khi nó được tin cậy, và giữ sự tin cậy đó trong
`config.toml` của cùng home dưới dạng `hooks.state."<hooks.json>:<event>:<group>:<handler>".trusted_hash`.
Khóa là vị trí của hook, nên một hook Skillshare thêm hoặc di chuyển bắt đầu ở trạng thái
chưa được tin cậy, và `codex exec` bỏ qua nó. Khi một thay đổi di chuyển các hook khác, ví dụ
vì bạn gỡ hoặc sắp xếp lại một hook trước chúng, Skillshare cảnh báo rằng
chúng cần được tin cậy lại.

```bash
skillshare hooks sync --trust -g
skillshare hooks sync --trust --yes -g
skillshare hooks sync --trust --yes --json -g
```

`--trust` trước tiên ghi các file hook như một lần sync thông thường. Sau đó nó hỏi Codex hook nào trong số các hook Skillshare sở hữu cần tin cậy, trong mọi home Codex nó quản lý, bao gồm home tài khoản. Nó lấy hash của mỗi hook từ `codex app-server`, cùng các lời gọi mà bản rà soát `/hooks` sử dụng, nên `codex` phải có trên `PATH`. Skillshare không bao giờ tự tính hash.

Hook đã được tin cậy được báo cáo là `unchanged` và không cần câu trả lời. Nếu một hook là mới, hoặc lệnh của nó đã thay đổi kể từ khi được tin cậy, lệnh liệt kê các hook đó kèm lệnh của chúng và hỏi một lần. Nếu không có gì cần tin cậy, nó không hỏi.

```
Codex trust
  stop  needs trust  codex  /home/me/.codex/hooks.json:stop:1:0
  /usr/local/bin/notify-done

? Trust 1 hook in Codex?  Yes  No
```

Sau khi bạn xác nhận:

```
Codex trust
✓ stop  trusted  codex  /home/me/.codex/hooks.json:stop:1:0
```

`--yes` (`-y`) bỏ qua câu hỏi. Bản rà soát của Codex tồn tại để một người thấy lệnh trước khi nó chạy. Không có terminal và không có `--yes`, không gì được tin cậy: lệnh liệt kê các hook và thoát với một lỗi nêu tên `--yes`. `--json` cũng không bao giờ hỏi: không có `--yes` nó báo cáo các hook là `needed` và thoát với mã khác không. JSON dự án bao gồm lý do trong `codexTrustError` và home target `home` trên mỗi hook đã xác minh. `--yes` chỉ hợp lệ với `--trust`. Đầu ra `--json` có một danh sách `codexTrust`. Mỗi mục có `target`, `entry`, `key`, `command`, `action` (`needed`, `trusted` hoặc `unchanged`), và `disabled` khi là true.

Chỉ `trusted_hash` được ghi, và chỉ bao giờ được thêm. Một hook bạn đã tắt trong Codex vẫn tắt và được báo cáo. `enabled`, phần còn lại của `config.toml` và hook Skillshare không sở hữu được giữ nguyên. Khi một hook di chuyển hoặc bị gỡ, mục cũ của nó vẫn ở trong `config.toml`. Nó chỉ khớp một hook có cùng sự kiện, matcher và handler tại vị trí đó, nên nó không thể tin cậy một hook khác.

Nếu `codex` không có trên `PATH` hoặc Codex thất bại, các file hook vẫn được ghi và lệnh thất bại với "hook files were written, but Codex trust was not recorded". Với nhiều home Codex, một home mà Codex không thể liệt kê, hoặc việc ghi của nó thất bại, không dừng các home khác: lỗi nêu tên các home đã được ghi nhận và các home chưa. `hooks sync` thuần không bao giờ khởi động Codex và không bao giờ thay đổi sự tin cậy. Dùng `skillshare hooks sync -p --trust` để rà soát các hook thuộc sở hữu của bản checkout này. Sự tin cậy được ghi nhận trong các home người dùng được liệt kê, không phải trong bản checkout. Mỗi home phải đã tin cậy thư mục trong Codex. Một home không thể xác minh mọi lệnh thuộc sở hữu bị bỏ qua; dùng `/hooks` gốc của nó để rà soát. Nếu các home khác đã được cập nhật, kết quả báo cáo hoàn thành một phần (thoát khác không; `codexTrustError` trong đầu ra JSON dự án). `sync hooks` và `hooks list` từ chối `--trust`. Hook mà `hooks.projects` ghi vào một dự án không được bao gồm; hãy tin cậy chúng trong `/hooks` của Codex. Trang Hooks của dashboard (chế độ toàn cục hoặc dự án) có cùng hành động: nó liệt kê các hook cần tin cậy kèm lệnh của chúng và chỉ ghi nhận sự tin cậy sau khi bạn xác nhận trong hộp thoại.

## Hook Git {#git-hooks}

Binding Git dùng `commands`, với tên thân thiện khác với tên sự kiện Git:

```yaml
bindings:
  git:
    commands:
      project.check:
        events: [pre-commit]
        command: "{files}/check.sh"
        parallel: false
    files:
      check.sh: |
        #!/bin/sh
        exec make check
```

Dashboard chỉnh sửa toàn bộ binding Git dưới dạng YAML. Mỗi lệnh cần một
danh sách không trống các tên sự kiện duy nhất, viết thường và một lệnh một dòng.
Sự kiện không xác định cảnh báo. Tên thân thiện dùng chữ cái, chữ số, `_`, `-` và `.`, bắt đầu
bằng một chữ cái hoặc chữ số, có tối đa 128 ký tự, và không thể chứa `..`, kết thúc
bằng `.`, hoặc bằng một tên sự kiện Git. Tên phải duy nhất trên các mục đang bật
dùng chung một đích. Dùng tên thân thiện riêng biệt cho lệnh toàn cục và dự án
nữa: Git hợp nhất cả hai phạm vi. `parallel` cần Git 2.55+; Git cũ hơn
sinh cảnh báo.

Git nối các đối số của sự kiện vào mỗi lệnh và đưa cho mỗi hook toàn bộ
stdin. Đặt logic shell phức hợp trong `files`: lệnh kết thúc bằng `fi`, `done`,
`esac`, `}`, hoặc `)` bị từ chối vì việc nối đối số làm hỏng chúng.
`{files}` mở rộng thành một thư mục trợ giúp tuyệt đối được đặt trong dấu nháy, yêu cầu `files`, và
được sinh lại cho mỗi máy. File trợ giúp là UTF-8, được chuẩn hóa thành LF và ghi
dưới dạng thực thi được. Lệnh giữ ngữ nghĩa Git gốc và không có thời gian chờ của Agent.
Thứ tự có tính xác định: tên mục trước, rồi tên thân thiện; Git kiểm soát việc
thực thi và song song. Skillshare giữ nguyên các cài đặt `hook.jobs`.

### Include và kích hoạt

Đầu ra toàn cục dùng `$XDG_CONFIG_HOME/git/skillshare/` (mặc định
`~/.config/git/skillshare/`). Include được thêm vào `GIT_CONFIG_GLOBAL` khi
được đặt, nếu không thì một `~/.gitconfig` hiện có, nếu không thì một
`$XDG_CONFIG_HOME/git/config` hiện có, nếu không thì một `~/.gitconfig` mới.
`GIT_CONFIG_GLOBAL` phải là tuyệt đối. Include bên trong HOME dùng đường dẫn `~/`.

Đầu ra và file trợ giúp của dự án nằm dưới thư mục chung của Git. Include là
`skillshare/hooks.gitconfig` trong file `config` của nó. Các worktree liên kết dùng chung
đích này; khai báo một thư mục gốc cho mỗi thư mục chung. Thư mục gốc phải là cấp trên cùng của repo
không phải bare. Thư mục gốc không khả dụng hoặc thiếu file thực thi Git sẽ bỏ qua đầu ra Git
và giữ lại bản ghi sở hữu của chúng để thử lại sau.

Skillshare chỉnh sửa các target include thông thường, ghi được bằng khóa gốc của Git.
Nó không bao giờ ghi qua một symlink. Một include vắng mặt trong một target dạng symlink hoặc
không ghi được cho kết quả **inactive** kèm các dòng chính xác cần thêm thủ công:

```gitconfig
[include]
    path = ~/.config/git/skillshare/hooks.gitconfig
```

File được sinh vẫn có thể được ghi trong khi không hoạt động. Git dưới 2.54 cũng báo cáo
không hoạt động: không có bộ điều phối dự phòng. Kế hoạch giữ hành động thực tế `add`, `update`,
`remove` hoặc `unchanged` và báo cáo cảnh báo kích hoạt riêng trong
`inactiveReason`. Sau sync, đầu ra không hoạt động không còn là lần ghi đang chờ.
Include thủ công vẫn thuộc sở hữu của người dùng,
bao gồm các dòng `includeIf` có điều kiện; Skillshare không bao giờ thêm một include vô điều kiện
để mở rộng phạm vi của chúng, bao gồm include lồng nhau bên dưới các điều kiện không hoạt động. Khai báo include không đọc được hoặc lồng quá mức sẽ thất bại theo hướng đóng.
Kích hoạt có điều kiện toàn cục không xác định cho tới khi Git đánh giá nó trong một repo. Kích hoạt dự án được kiểm tra từ các nguồn gốc cấu hình hiệu quả. Một include `present` một mình không chứng minh kích hoạt.
`hooks list -g --json` phơi bày đối tượng khả năng/include `git` và
`projectGit` cho các thư mục gốc đã khai báo, bao gồm các dòng thủ công và `core.hooksPath`.

### Xung đột, gỡ bỏ và di chuyển

`hooks.gitconfig` được sinh thuộc sở hữu dưới dạng toàn bộ file. Nội dung không được quản lý hoặc bị chỉnh sửa từ bên ngoài
xung đột ngay cả khi giống hệt. `--replace` áp dụng rõ ràng
nội dung giống hệt hoặc sinh lại toàn bộ file, loại bỏ các chỉnh sửa bên ngoài sau khi
backup. Quyền sở hữu đang hoạt động của một cấu hình khác vẫn chặn việc thay thế. Va chạm tên thân thiện
kiểm tra định nghĩa lệnh/sự kiện trên các phạm vi và
include hiệu quả. Việc thay thế chỉ có thể gỡ phần của tên đó trong cấu hình target thông thường
ghi được; va chạm ở hệ thống hoặc file include vẫn là xung đột.
Ghi đè `enabled=false` cảnh báo thay vì bị ghi đè. Bản xem trước và
backup theo phần chỉ phơi bày các giá trị hook/include bị ảnh hưởng, bảo toàn
cấu hình riêng tư không liên quan.

Tắt hoặc gỡ bỏ với `--sync` gỡ bỏ các lệnh, file trợ giúp và include thuộc sở hữu,
rồi cắt tỉa chỉ các thư mục Skillshare đã tạo. Include thủ công vẫn còn.
Backups có thể restore toàn bộ file được sinh, file trợ giúp hoặc một thao tác cấu hình hẹp
trong khi bảo toàn các chỉnh sửa sau này không liên quan. Định nghĩa source không
thay đổi trong quá trình restore. `remove --keep-files` bị từ chối cho mọi binding Git:
lệnh dùng chung một file được sinh, nên tách một mục là mơ hồ.

Nếu bạn gỡ bỏ một linked worktree đã thiết lập hook Git, các hook đó có thể vẫn
chạy trong những checkout khác của kho lưu trữ, vì vậy `hooks list -p` và
`hooks sync -p` ở đó cảnh báo kèm file được sinh và cấu hình bị thiếu.
Kiểm tra file đó, rồi xóa nó để dừng các hook, hoặc giữ chúng bằng cách khai báo
mọi hook bạn muốn trong một file mục và chạy
`skillshare hooks add <name> -p --file <entry.yaml> --sync --replace`.
Cảnh báo này cũng xuất hiện khi cấu hình vẫn tồn tại nhưng không thấy được từ nơi
bạn đang chạy, chẳng hạn một worktree không được mount vào container. Khi đó hãy
giữ nguyên file: xóa nó sẽ dừng các hook trong mọi checkout. Nếu bạn đã di chuyển
worktree hoặc kho lưu trữ, thay vào đó hãy chạy `skillshare hooks sync <name> -p --replace`
tại vị trí mới.

Hook cấu hình Git cùng tồn tại với script thư mục hook. Kiểm tra `core.hooksPath` hiện có
và đăng ký thư mục hook trước khi di chuyển một công cụ;
hook cấu hình chạy trước hook thư mục hook và bản trùng lặp có thể chạy hai lần.
Gỡ bỏ các bản sao cũ là một hành động riêng của người dùng. Nhập Git, bộ nhận diện thư mục hook,
binding chế độ script, trình chỉnh sửa Git có cấu trúc và kiểm tra doctor được
dành cho các giai đoạn sau. Triển khai này hỗ trợ lệnh cấu hình
với file trợ giúp nội tuyến mà thôi. Việc đặt dấu nháy shell POSIX và đường dẫn dấu gạch chéo kiểu Windows
được kết xuất; việc thực thi hook Windows gốc chưa được xác minh.

Xem [công thức Roborev](../../how-to/recipes/git-hooks.md) để biết các vỏ bọc di động.

## Dự án, xung đột và khôi phục

Nếu một thư mục được liệt kê trong `hooks.projects` bị thiếu, sync cảnh báo kèm đường dẫn của nó và bỏ qua nó mà không tạo nó. Các dự án khác và mục toàn cục vẫn sync. Khi thư mục trở lại, sync tiếp tục quản lý các mục của nó.

Trong một cấu hình toàn cục, `hooks.projects` ánh xạ các thư mục gốc dự án tuyệt đối tới một
ánh xạ `entries` dùng cùng định dạng Entry. Quản lý những thứ này trong **Projects → Hooks**; **Stop managing hooks here**
ở đó đưa thư mục gốc ra khỏi `hooks.projects`, và lần sync tiếp theo gỡ bỏ các hook
Skillshare đã ghi bên dưới nó.
Một dự án có `.skillshare/config.yaml` riêng phải được quản lý trong phạm vi dự án. Sync chỉ dự án áp dụng các thay đổi hook của dự án đó. Xem
[công thức lệnh bắt đầu phiên](../../how-to/recipes/session-start-command.md) để biết một
Entry dự án với một binding cho mỗi Agent.

Sync bảo toàn các cài đặt không liên quan và hook không thuộc sở hữu. Chỉ nội dung khớp
không thiết lập quyền sở hữu. Đầu ra thuộc sở hữu đã bị sửa đổi là xung đột, bao gồm
khi tắt, gỡ bỏ và restore. Một nhóm còn chứa một lệnh bạn đã thêm là một
xung đột ngay cả với `--replace`, vì thay thế nhóm sẽ xóa lệnh đó: hãy di chuyển nó vào một nhóm riêng. `--replace` nhận diện một hook đã thay đổi
theo lệnh của nó, với cùng matcher hoặc ở vị trí cũ của nó. Khi không lệnh nào
khớp, nó thêm hook lại và giữ nguyên các hook khác, vì một trong số chúng có thể là
của bạn: tự gỡ một bản sao đã chỉnh sửa. Dùng bản xem trước để kiểm tra các hành động chính xác; một
việc thay thế rõ ràng chỉ áp dụng cho các mục được nêu tên, và sync vẫn
bị chặn trong khi bất kỳ mục nào khác xung đột. Khi nhiều hook xung đột, hãy nêu tên
tất cả: `skillshare hooks sync NAME1 NAME2 --replace`. Trong bản xem trước sync của dashboard,
**Take over native hooks** trên một hàng xung đột thêm hook đó và
**Take over the conflicting native hooks** thêm mọi xung đột có thể tiếp quản, để một lần sync tiếp quản chúng cùng nhau. Với một file dùng chung, mỗi
dòng kế hoạch liệt kê các sự kiện mục thêm (`+`), cập nhật (`~`) và gỡ bỏ (`−`),
cũng khả dụng dưới dạng `events` trong kế hoạch JSON. `commands` của chúng cho các lệnh
đằng sau mỗi sự kiện: những lệnh mục ghi, hoặc, với một mục rời khỏi file,
những lệnh nó lấy ra. `update` có nghĩa là mục giữ
đăng ký trong file đó; `remove` có nghĩa là nó rời khỏi file hoàn toàn. Chỉnh sửa giữ
kiểu của file, gọn hoặc thụt lề, và một khóa `hooks` Skillshare đã thêm bị
gỡ lại khi hook cuối cùng của nó rời đi. Một file Skillshare đã tạo bị xóa
khi không còn gì khác trong đó, cùng với các thư mục nó đã tạo mà
giờ trống; bản xem trước hiển thị điều này dưới dạng xóa file. File và thư mục
đã tồn tại trước, và bất cứ thứ gì bạn đã thêm, vẫn ở lại. Một đầu ra bị chỉnh sửa từ bên ngoài
không còn có thể được xác định an toàn sẽ được giải phóng khỏi quyền sở hữu và
giữ nguyên không chạm tới; kiểm tra bản xem trước trước khi xuất bản một đăng ký khác.

Backups restore đầu ra gốc trong khi bảo toàn các chỉnh sửa sau này không liên quan; chúng
không thay thế định nghĩa source của bạn. Dùng **Settings → Backups → Hooks** hoặc
`hooks restore` để xem trước và restore một backup.

**Đã sync** mô tả cấu hình được Skillshare ghi. Khởi động lại hoặc tải lại
Agent như quy trình gốc của nó yêu cầu; sự tin cậy gốc, việc bật hook và tính tương thích mã
vẫn do Agent đó kiểm soát. Skillshare không bao giờ thực thi lệnh hook
trong quá trình quản lý hoặc thay đổi sự tin cậy gốc tự động; chỉ
[`--trust`](#codex-trust) ghi nhận sự tin cậy của Codex, khi bạn yêu cầu.

### Gói thư mục OpenCode v2

Trên Windows, đầu dò phiên bản hook phân giải các shim `.cmd` gốc tiêu chuẩn của npm cho `opencode-ai` (v1 sau này) và `@opencode/cli` (v2) trực tiếp tới `bin/opencode.exe` đã cài đặt của chúng, mà không có shell. Các trình khởi chạy v1 cũ dựa trên Node và vỏ bọc batch tùy chỉnh không được suy ra hoặc thực thi. Với các bản cài đặt đó, đặt `cli` của tài khoản OpenCode thành đường dẫn tuyệt đối của `opencode.exe` gốc đã cài đặt của nó (ví dụ, `bin/opencode.exe` của gói `opencode-windows-x64-baseline` khớp), hoặc đặt thư mục của file thực thi gốc đó lên đầu `PATH`. Skillshare không chạy script postinstall hoặc sửa chữa các binary bị thiếu.

Skillshare chỉ dò `opencode --version` (hoặc `cli` của tài khoản). [`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli) có thể nêu tên một CLI khác trên máy này, và khi `opencode` không có trên `PATH`, Skillshare hỏi CLI mà OpenCode Desktop đóng gói. Khi phiên bản không thể được phát hiện, vì binary bị thiếu hoặc thất bại hoặc báo cáo một phiên bản chính khác 1 hoặc 2, chỉ các binding OpenCode bị bỏ qua: bản xem trước hiển thị một cảnh báo, đầu ra OpenCode hiện có được giữ nguyên, và mọi Agent khác sync bình thường. v1 giữ file `.ts` phẳng. v2 ghi `plugins/skillshare-NAME/index.ts` cộng `package.json`, khai báo `@opencode/plugin: ^2.0.0`, và thêm URL `file://` của thư mục vào `plugins` trong `opencode.json(c)`. Hook dự án dùng `.opencode/opencode.json(c)`. Bình luận và đăng ký không liên quan vẫn không đổi. File JSON/JSONC xung đột hoặc ghi đè `OPENCODE_CONFIG`/`OPENCODE_CONFIG_CONTENT` bị từ chối cho hook. Một binding `code` được ghi như đã cho trên cả hai phiên bản; Skillshare không kiểm tra nó có khớp API plugin v1 hay v2 không.

Để có một gói v2 hoàn chỉnh, dùng `bindings.opencode.package` thay cho `code`/`codeFile`: một map từ tên file tương đối tới nội dung UTF-8, bao gồm `package.json`. Manifest và các yêu cầu phụ thuộc của nó được bảo toàn nguyên văn. File lồng nhau được phép; duyệt thư mục, symlink, va chạm file/thư mục, `.git`, và `node_modules` không phải payload gói. Trình chỉnh sửa gốc hiển thị map file này dưới dạng JSON. Mục máy chủ phải là một export gốc dạng chuỗi hoặc `./server` với một tên gói, hoặc một file `server`/`index` gốc thông thường (`.ts`, `.tsx`, `.js`). Export máy chủ có điều kiện và dự phòng bị từ chối thay vì đoán. Một binding `package` cần OpenCode v2; trên v1 nó bị bỏ qua kèm cảnh báo.

`hooks import --from opencode` cũng đọc các thư mục gói ngay dưới thư mục `plugins` gốc. Khác với nhập mã phẳng từ thư mục target (tự động loại bỏ file đã nhập sau khi backup), nhập một thư mục gói sao chép các file nguồn của nó tới đầu ra có tên của Skillshare và cảnh báo bạn gỡ bỏ thư mục gốc và đăng ký sau khi sync để tránh tải trùng lặp. `node_modules` và `.git` đã cài đặt không được nhập. Một gói chứa một file không thể đọc, như một symlink, được liệt kê kèm vấn đề đó; các gói và file phẳng khác vẫn nhập được. Trên OpenCode v1, thư mục dưới `plugins` không được liệt kê là hook. Sync, chỉnh sửa và gỡ bỏ dùng cùng kiểm tra sở hữu và backup như các hook khác; một file gói bị chỉnh sửa từ bên ngoài xung đột thay vì bị ghi đè.

Tự cung cấp các phụ thuộc đã khai báo trước khi tải; bản xem trước nói vậy bất cứ khi nào nó ghi file gói. Skillshare không bao giờ chạy mã plugin, cài đặt phụ thuộc, hoặc chuyển đổi mã v1 sang v2. Đăng ký không phải bằng chứng plugin đã tải. Dashboard cố ý không cung cấp mã khởi đầu OpenCode vì hai API khác nhau.
