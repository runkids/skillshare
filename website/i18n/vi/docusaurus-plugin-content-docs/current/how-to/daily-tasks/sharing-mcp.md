---
sidebar_position: 10
description: Cách lưu các kết nối máy chủ MCP một lần trong skillshare và ghi cấu hình gốc của từng agent, bao gồm thiết lập có hướng dẫn, giới hạn công cụ, thông tin xác thực, nhập, ghi đè theo từng dự án và loại bỏ.
---

# Thiết lập MCP một lần cho các Agent của bạn {#set-up-mcp-once-for-your-agents}

MCP cho phép một Agent dùng các công cụ do một chương trình hoặc dịch vụ khác cung cấp. Skillshare
lưu các cài đặt kết nối một lần và ghi cấu hình gốc của từng Agent được hỗ trợ.
Nó không chạy một gateway hay giữ một máy chủ nền luôn hoạt động.

Các client MCP được hỗ trợ bao gồm Claude Code, Codex (CLI, tiện ích mở rộng IDE và
ứng dụng máy tính ChatGPT dùng chung một cấu hình), Cursor, VS Code, OpenCode,
Kilo Code, Grok CLI, Antigravity (AGY), Amp, Claude Desktop, Cline, Copilot CLI, Factory,
Gemini CLI, Goose, Hermes Agent, Junie, Kiro, LM Studio, Muse Code, OpenClaw, Warp và Windsurf, cùng Pi ≥ 0.99.0 qua
[MCP tích hợp sẵn](/docs/reference/commands/mcp#pi) của nó. Xem
[giới hạn đích và xác thực](/docs/reference/commands/mcp#native-destinations)
cho từng client. Dashboard hiển thị các client khả dụng trong phạm vi hiện tại của bạn.

Ví dụ, dùng chung Playwright với Amp, Gemini CLI và Kiro:

```yaml
mcp:
  servers:
    playwright:
      command: npx
      args: ["-y", "@playwright/mcp@0.0.83"]
      targets: [amp, gemini, kiro]
```

Bạn không cần học định dạng JSON hay YAML của từng client. Skillshare chuyển đổi
định nghĩa khi bạn chạy `skillshare sync mcp`. Client nhận sẽ khởi động
lệnh, vì vậy Node.js/npx phải khả dụng trong môi trường của client đó.

Phiên bản chính xác sau `@` là tùy chọn. Không có phiên bản, hoặc với `latest`, một thẻ hay một
khoảng, `npx` có thể khởi động một bản phát hành mới hơn mỗi lần, vì vậy `skillshare mcp check` cảnh báo
về điều đó; máy chủ vẫn sync và khởi động. Xem
[Kiểm tra máy chủ trước khi một Agent khởi động chúng](/docs/reference/commands/mcp#check-servers-before-an-agent-starts-them).

## Bắt đầu với thiết lập có hướng dẫn {#start-with-the-guided-setup}

Chạy `skillshare mcp` để duyệt và quản lý các kết nối từ terminal. Dùng `/`
để lọc, `e` để chỉnh sửa, `d` để loại bỏ, hoặc `r` để restore từ một backup. Mọi thay đổi tương tác đều được xem trước trước khi lưu. Dùng
`skillshare mcp --no-tui` để xem đầu ra trạng thái thuần.

Khởi tạo Skillshare trước nếu đây là một lần cài đặt mới, rồi chạy:

```bash
skillshare mcp add
```

Dán URL hoặc JSON do nhà cung cấp MCP của bạn cung cấp, đặt tên cho nó, chọn các
Agent của bạn và xem lại các thay đổi. **Lưu và sync** áp dụng các cài đặt ngay lập tức;
**Chỉ lưu** giữ định nghĩa cho một lần `skillshare sync mcp` sau.

Trong dashboard, **Thêm MCP** nhận một trong hai hình thức: điền các trường, hoặc dán
một cấu hình. Biểu mẫu liệt kê các mục của nó ở bên trái, mỗi mục kèm những gì nó chứa hiện tại;
chỉ **Kết nối** là bắt buộc. Trường **Lệnh hoặc URL** của nó nhận một lệnh hoặc một
URL `https://` và chọn phương thức truyền tải từ những gì bạn nhập. Phía dán cũng nạp một file, vốn là
tương đương trong trình duyệt của `mcp import --file`. JSON đã dán được nhận diện tự động; để giữ
các trường chỉ Agent của nó đọc, chẳng hạn `alwaysLoad` của Claude Code, hãy chọn Agent đó dưới
**Từ**. Với TOML, chọn nó đến từ Codex hay Grok. Khi nội dung dán chứa một máy chủ
và Pi được đánh dấu, hộp thoại cũng hiển thị các cài đặt Pi của biểu mẫu: mô tả, cách
Pi dùng các công cụ và các cài đặt Pi khác. Mỗi Agent được đánh dấu, và mỗi Agent không được đánh dấu mà vẫn có các trường đã đặt, có mục riêng của nó trong biểu mẫu cho các trường gốc của nó dưới dạng
JSON, chẳng hạn một chế độ phê duyệt của Codex; xem [`options`](../../reference/commands/mcp.md#agent-options). Tab **Skillshare** thêm `skillshare mcp serve`, lệnh này
[phục vụ các skill của bạn qua MCP](/docs/reference/commands/mcp#serve-skills-over-mcp) cho một
Agent không nhận chúng qua sync: chọn những skill nào, đánh dấu các Agent, và nó đánh dấu
các Agent đã sync skill và sẽ thấy chúng hai lần. Trong tab **MCP** của một dự án,
**Từ một dự án khác** điền biểu mẫu bằng một máy chủ một dự án khác đã có; bản sao
dùng các Agent của dự án này, không phải của dự án kia. Danh sách của nó có thể được tìm kiếm theo tên máy chủ
hoặc thư mục dự án, và một máy chủ mà nhiều dự án có dưới cùng tên với
cùng cài đặt được liệt kê một lần, kèm các thư mục có nó. **Nhập từ một target** là
riêng biệt và đọc các máy chủ một Agent đã cài đặt đã có. Dù bằng cách nào, dashboard
dùng cùng source, kiểm tra hợp lệ, xem trước và rules xung đột như
CLI. **Sync MCP**, trong hộp Sync của trang MCP, chỉ ghi các file cấu hình MCP. Trang
Sync cũng có **Sync mọi tài nguyên** cho skill, agent, extras và MCP.

Với Pi, menu chọn source để nhập liệt kê `mcp.json` của Pi và, với các máy chủ được thiết lập bằng
`pi-mcp-adapter` trước 0.23.0, `mcp-adapter.json` của nó; mỗi mục chỉ đọc file đó.
File adapter chỉ được đọc: việc sync ghi các máy chủ đã nhập vào `mcp.json` của Pi.
Các đường dẫn hiển thị tuân theo phạm vi hiện tại, `PI_CODING_AGENT_DIR` và bất kỳ thư mục
tài khoản nào.
Việc nhập dự án đọc `.pi/` bên trong dự án đó. Hãy giữ các máy chủ cá nhân và
thông tin xác thực trong file toàn cục; chỉ dùng file dự án trong các dự án đáng tin cậy.

![Trang MCP: một hàng cho mỗi máy chủ kèm các Agent của nó, và hộp Sync](/img/mcp-servers.png)

Trình chỉnh sửa Cấu hình định dạng YAML khi bạn lưu, dùng thụt lề hai khoảng trắng và
giữ nguyên các bình luận. Nhấp vào một trường để xem giải thích của nó trong bảng bên phải,
bao gồm `mcp`, `sources.mcp`, các trường kết nối và các tham chiếu môi trường.

Sau khi sync, hãy nạp lại Agent của bạn. Hoàn tất mọi đăng nhập hoặc phê duyệt trong Agent đó.
Skillshare không kiểm tra kết nối, cài đặt chương trình máy chủ, hay sao chép các phiên
đăng nhập. Một lần sync thành công có nghĩa là cấu hình đã được ghi, không phải là một lệnh gọi công cụ
đã thành công.

## Hiểu hai loại kết nối {#understand-the-two-connection-types}

| Nhà cung cấp đưa cho bạn | Kết nối | Ví dụ |
|---|---|---|
| Một lệnh và các đối số | `stdio`: Agent khởi động một tiến trình cục bộ | `command: npx` cùng `args` |
| Một URL điểm cuối MCP | Streamable HTTP: Agent kết nối tới một dịch vụ đang chạy | `url: https://example.com/mcp` |

Dù bằng cách nào, định nghĩa được lưu một lần và ghi vào file riêng của từng Agent:

```mermaid
flowchart LR
    CFG["config.yaml<br/>mcp.servers"]
    SYNC["skillshare sync mcp"]
    A["Claude Code<br/>~/.claude.json"]
    B["Codex<br/>~/.codex/config.toml"]
    C["Cursor<br/>~/.cursor/mcp.json"]
    CFG --> SYNC
    SYNC --> A
    SYNC --> B
    SYNC --> C
```

Bạn thường không cần đặt `transport`; Skillshare suy ra nó từ `command`
hoặc `url`. Một URL có thể trỏ tới một dịch vụ trên máy tính của chính bạn hoặc một dịch vụ từ xa.
Hãy dùng điểm cuối MCP thực tế của nhà cung cấp, không phải một URL trang web thông thường. Cấu hình SSE
cũ bị từ chối thay vì được chuyển đổi âm thầm.

## Giới hạn những công cụ nào tới được mô hình {#limit-which-tools-reach-the-model}

Một máy chủ có thể đề xuất nhiều công cụ. Đặt `tools` một lần để chỉ giữ một số trong chúng, hoặc để ẩn
một số, và Skillshare ghi nó theo định dạng riêng của từng Agent:

```bash
skillshare mcp edit github --tools-allow 'get_*,search_code' --tools-deny get_secret
skillshare sync mcp --dry-run
```

Trong dashboard, mở máy chủ và dùng mục **Công cụ** của nó; **Nạp công cụ từ
máy chủ** liệt kê các công cụ của máy chủ; bỏ đánh dấu những công cụ mô hình không nên nhận. Pi áp dụng toàn bộ chính sách; Codex và
Copilot CLI áp dụng các tên chính xác; các Agent khác không áp dụng nó. Bản xem trước và
`skillshare mcp check` nêu tên từng Agent bỏ sót một phần của nó. Xem
[Chính sách công cụ](/docs/reference/commands/mcp#tool-policy).

## Giữ mọi thứ trong một file {#keep-everything-in-one-file}

Đây là mặc định. Các skill và agent hiện có của bạn vẫn là các source dạng thư mục;
các MCP connection là các cài đặt có cấu trúc dưới `mcp.servers`:

```yaml
sources:
  skills: ~/.config/skillshare/skills
  agents: ~/.config/skillshare/agents

mcp:
  targets: [claude, codex, cursor, vscode]
  servers:
    company-docs:
      url: https://docs.example.com/mcp
```

`company-docs` là một tên bạn chọn. Nó không cài đặt hay tra cứu một máy chủ.
Thay URL ví dụ bằng điểm cuối của nhà cung cấp của bạn. `mcp.targets` chọn
các client nhận độc lập với các target skill của bạn. Danh sách `targets` tùy chọn của một máy chủ
ghi đè mặc định đó.

## Tách MCP thành file riêng của nó {#split-mcp-into-its-own-file}

Dùng một source bên ngoài khi bạn muốn dùng chung hoặc quản lý phiên bản nó riêng:

```yaml title="config.yaml"
sources:
  skills: ~/.config/skillshare/skills
  agents: ~/.config/skillshare/agents
  mcp: ./mcp.yaml

mcp:
  targets: [claude, codex, cursor]
```

```yaml title="mcp.yaml"
servers:
  company-docs:
    url: https://docs.example.com/mcp
```

Các đường dẫn tương đối được phân giải từ thư mục chứa `config.yaml`.
Với `.skillshare/config.yaml`, `./mcp.yaml` có nghĩa là `.skillshare/mcp.yaml`.
Đường dẫn tuyệt đối và `~/` cũng được hỗ trợ.
Để dùng chung file giữa các máy bằng `push` / `pull`, hãy giữ nó bên trong một
repo phạm vi `root`; xem
[Sync giữa các máy — Máy chủ MCP](/docs/how-to/sharing/cross-machine-sync#mcp-servers).

Dùng **một source tại một thời điểm**: `sources.mcp` và `mcp.servers` không thể cùng tồn tại,
bao gồm cả `mcp.servers: {}`. Để chuyển đổi, di chuyển ánh xạ `servers` vào file bên ngoài,
thêm `sources.mcp`, và loại bỏ `mcp.servers` nội tuyến. Giữ `mcp.targets` trong
`config.yaml`. Xem trước trước khi sync:

```bash
skillshare sync mcp --dry-run
```

Cả việc chỉnh sửa qua CLI và dashboard đều tuân theo source đang hoạt động. Một file bên ngoài bị thiếu hoặc không hợp lệ
dừng việc sync; nó không bao giờ có nghĩa là “xóa mọi máy chủ”. Dùng một
`servers: {}` tường minh để loại bỏ các định nghĩa một cách có chủ ý, rồi xem trước các
lần loại bỏ được quản lý.

## Chương trình cục bộ và thông tin xác thực {#local-programs-and-credentials}

```yaml
mcp:
  targets: [claude, codex]
  servers:
    internal-tools:
      command: company-mcp
      args: [--workspace, /path/to/workspace]
      env:
        COMPANY_TOKEN:
          fromEnv: COMPANY_TOKEN
    company-docs:
      url: https://docs.example.com/mcp
      bearerToken:
        fromEnv: DOCS_TOKEN
```

Tự cài đặt chương trình cục bộ cần thiết. Agent phải có thể tìm thấy nó
và đọc mọi biến môi trường được tham chiếu trong môi trường riêng của nó. Một biến
chỉ được đặt trong một terminal có thể không tới được một Agent khởi chạy từ máy tính để bàn.

Skillshare ghi các tham chiếu biến và không bao giờ phân giải chúng. Hãy giữ các token thực tế
ngoài các file source, URL và đối số lệnh. Các khóa môi trường hoặc
header nhạy cảm đã biết yêu cầu `fromEnv`. Việc nhập chuyển đổi các bí mật nguyên văn có thể nhận diện,
bao gồm một mật khẩu bên trong một giá trị URL như `DATABASE_URL`, thành các tham chiếu và
báo biến bạn cần đặt. Đối số lệnh không có cú pháp tham chiếu khả chuyển:
việc nhập cảnh báo khi một đối số trông giống thông tin xác thực nhưng giữ nó dưới dạng văn bản
thuần. Việc nhập không thể nhận diện mọi định dạng thông tin xác thực, chẳng hạn một token trong đường dẫn URL.

Codex chuyển tiếp các biến cục bộ theo tên, vì vậy `env.KEY.fromEnv` cũng phải là `KEY`
khi Codex được chọn. Một target không thể biểu diễn một cài đặt sẽ chặn bản
xem trước thay vì bỏ nó. Các placeholder và lời nhắc nhập dành riêng cho client phải
được phân giải tường minh trước khi nhập. Các trường dành riêng cho Agent như `startup_timeout_sec` hoặc `cwd` của Codex
được nhập dưới [`options`](../../reference/commands/mcp.md#agent-options) của máy chủ
cho Agent đó, vì vậy việc sync ghi chúng trở lại cho nó và không cho Agent nào khác. Một trường `options` không thể chứa, chẳng hạn một thông tin xác thực
văn bản thuần, được liệt kê dưới dạng cảnh báo và bị bỏ qua.

## Nhập các kết nối hiện có {#import-existing-connections}

```bash
skillshare mcp import                         # Chọn một Agent và một máy chủ
skillshare mcp import docs --from claude --target claude --target codex --sync
```

Nhập từng máy chủ một. Khi mục của một Agent đã khớp với định nghĩa đã nhập,
nó trở thành được quản lý mà không thay đổi file của Agent đó. Khi nó
khác, thường là vì một token nguyên văn đã trở thành một tham chiếu môi trường,
CLI dừng lại thay vì viết lại một mục đang hoạt động. Đặt các biến đã báo, rồi
chạy lại với `--replace`, hoặc bỏ Agent đó khỏi `--target`. Bản xem trước của dashboard
hiển thị cùng mục đó dưới dạng xung đột.

Nếu source đã chứa tên, hãy dùng hành động **Chỉnh sửa** của dashboard hoặc
`--replace` của CLI. Khi nhập, `--replace` cũng viết lại mục riêng của Agent đã nhập;
**Chỉ lưu** sau đó ghi lại mục đó làm đường cơ sở mà không thay đổi
file, vì vậy lần sync tiếp theo viết lại nó và vẫn phát hiện các chỉnh sửa được thực hiện trong thời gian chờ.
Nó không bao giờ ghi đè các mục gốc xung đột khác. Trong dashboard MCP, một xung đột
bạn có thể giải quyết đề xuất một hành động nhập mang tên Agent, chẳng hạn **Nhập từ
cursor**, để chấp nhận phiên bản đó, hoặc **Thay thế bằng source** để ghi đè nó. Thay thế
ghi đè mọi Agent mà mục của máy chủ đó xung đột, vì việc sync chờ cho tới khi
tất cả chúng được giải quyết. Khi các Agent chứa các phiên bản khác nhau của một máy chủ, hãy nhập
phiên bản bạn muốn, rồi thay thế phần còn lại: việc nhập chấp nhận mục của Agent đó ngay cả
khi các Agent khác vẫn xung đột, và dashboard nêu tên các Agent còn lại.
Một xung đột do một cấu hình Skillshare khác vẫn tồn tại giữ không đề xuất cả hai,
vì chỉ cấu hình đó mới có thể giải phóng mục.

Đây cũng là cách bạn tiếp quản một máy chủ một Agent đã có dưới cùng tên:
thêm nó vào source. Nếu mục của Agent đã khớp, bản xem trước tiếp theo liệt kê nó
dưới dạng **Tiếp quản**, và việc sync ghi lại nó là được quản lý mà không thay đổi file. Đây là
điều xảy ra khi bạn đánh dấu Agent bạn đã nhập từ đó sau khi nhập. Nếu nó
khác, bản xem trước hiển thị một xung đột thay vì ghi đè nó. Hãy nhập nó để chấp nhận
phiên bản của Agent, hoặc thay thế nó bằng định nghĩa source.

Dashboard MCP cũng tìm các máy chủ đã có trong các file cấu hình của các Agent của bạn mà
Skillshare không quản lý. Khi nó tìm thấy một số, một ghi chú phía trên danh sách máy chủ cho biết số lượng
bao nhiêu và trong những Agent nào, và **Nhập** mở việc nhập cho máy chủ đầu tiên trong số chúng. Tab **MCP** của một dự án
làm điều tương tự cho các file của dự án đó và nhập vào dự án đó. Xem [Các máy chủ Skillshare không quản lý](/docs/reference/commands/mcp#unmanaged-servers).

## Tắt một máy chủ toàn cục trong một dự án {#turn-off-a-global-server-in-one-project}

Một máy chủ trong cấu hình toàn cục của một Agent nạp trong mọi dự án. Để tắt nó trong
một dự án, chạy lệnh này bên trong dự án đó, dùng tên máy chủ có trong
cấu hình toàn cục của Agent:

```bash
skillshare mcp add company-docs --disabled --target opencode
skillshare sync mcp
```

Trong dashboard, mở nó từ thư mục dự án bằng `skillshare ui` và chọn
**Tắt theo tên**, nút bên cạnh **Thêm MCP**.

Điều này hoạt động với Claude Code, OpenCode, Kilo Code và Pi 1.0.1 hoặc mới hơn. Các Agent khác
bị từ chối.
[Tham chiếu lệnh](/docs/reference/commands/mcp#turn-off-a-global-server-in-one-project)
hiển thị những gì được ghi cho từng Agent và lý do các Agent còn lại không được hỗ trợ.

![Tab MCP của dự án: các máy chủ toàn cục được bật/tắt theo từng dự án, cùng các máy chủ chỉ của dự án](/img/projects-mcp-tab.png)

## Loại bỏ và restore {#remove-and-restore}

```bash
skillshare mcp remove company-docs
skillshare sync mcp --dry-run
skillshare sync mcp
```

Chỉ các mục không thay đổi trước đó được cấu hình này quản lý mới bị loại bỏ.
Các mục không được quản lý và các mục được chỉnh sửa bởi một chương trình khác được bảo vệ. Một mục Agent
đã khớp với source trước khi Skillshare quản lý nó, ví dụ
trong một dự án đã di chuyển, cũng vẫn ở lại; hãy nhập nó trước nếu Skillshare nên loại bỏ nó.

Trong dashboard, dùng hành động xóa trên một hàng máy chủ. Hộp thoại liệt kê từng
file Agent sẽ thay đổi. **Chỉ loại bỏ khỏi source** khớp với `mcp remove`
mà không sync; **Loại bỏ và sync** cũng dọn dẹp các file Agent và bị vô hiệu hóa
trong khi một xung đột hiện diện.

Để ngừng quản lý một máy chủ nhưng giữ nó trong các Agent của bạn, hãy loại bỏ nó với `--keep-files`,
hoặc chọn **Ngừng quản lý** trong hộp thoại loại bỏ của dashboard:

```bash
skillshare mcp remove company-docs --keep-files
```

Không file Agent nào thay đổi, và các lần sync sau để các mục đó yên. Xem
[Ngừng quản lý một máy chủ](/docs/reference/commands/mcp#stop-managing-a-server).

Mọi thay đổi file gốc tạo một backup riêng tư của các mục MCP bị ảnh hưởng.
Skillshare giữ 20 backup mới nhất cho từng file Agent. Đầu ra bao gồm
ID của nó:

```bash
skillshare mcp restore BACKUP_ID --dry-run
skillshare mcp restore BACKUP_ID
```

Trong dashboard, **Backups & restore** liệt kê các backup theo ngày. Xem trước một backup
để thấy các mục nó sẽ restore, rồi chọn **Restore file này**.

Restore giữ nguyên các cài đặt không liên quan và từ chối ghi đè các thay đổi mới hơn đối với
các mục bị ảnh hưởng. Nó không hoàn nguyên file source của bạn; hãy chỉnh sửa source tiếp
nếu bạn muốn việc restore tồn tại qua lần sync tiếp theo. Backups có thể chứa thông tin xác thực
gốc cũ, vì vậy hãy giữ thư mục trạng thái cục bộ riêng tư.

Việc ghi là nguyên tử theo từng file. Một thất bại giữa chừng qua nhiều file để lại
các file đã hoàn thành được áp dụng và báo các ID backup của chúng. Sửa nguyên nhân đã báo và
thử lại. Lần ghi MCP tiếp theo, chẳng hạn `sync mcp` hoặc một lần sync qua dashboard, hoàn tất việc
restore một lần ghi bị gián đoạn, và các bản xem trước đã hiển thị kết quả đó. Nếu
file Agent đã được chỉnh sửa lại trong thời gian chờ, các mục không còn khớp được
báo dưới dạng xung đột.
Đừng xóa trạng thái quyền sở hữu để “sửa” các xung đột: các mục hiện có sẽ trở thành
không được quản lý và cần nhập tường minh lại. Một mục mà cấu hình sở hữu của nó đã
bị xóa không cần điều đó: xung đột báo nó là còn sót lại, và một lần nhập hoặc
thay thế từ chính xung đột sẽ tiếp quản nó.

Xem [tham chiếu lệnh MCP](/docs/reference/commands/mcp) để biết các đường dẫn được hỗ trợ,
các flag và các giới hạn hiện tại.
