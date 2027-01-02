---
sidebar_position: 3
description: Tài liệu tham chiếu cho skillshare mcp, lệnh quản lý các định nghĩa máy chủ MCP di động và sync chúng vào cài đặt gốc của Agent, bao gồm ghi đè theo từng dự án, kiểm tra máy chủ, chính sách công cụ và phục vụ skill qua MCP.
---

# mcp

Quản lý các định nghĩa MCP connection di động và sync cài đặt gốc của Agent.
Hãy bắt đầu với [Thiết lập MCP một lần](/docs/how-to/daily-tasks/sharing-mcp).

## Pi Roam {#pi-roam}

`~/.config/pi/mcp.json` · `.pi/mcp.json`

Chỉ chọn một công cụ ghi tệp dự án dùng chung với Pi CLI. Roam hỗ trợ stdio và HTTP. Dự án có thể tắt máy chủ toàn cục nhưng không được định nghĩa lại kết nối. Quản lý thông tin xác thực trong Roam. Không hỗ trợ tiêu đề HTTP, xác thực nội tuyến, tùy chọn gốc hoặc mở rộng biến. Biến môi trường có thể kế thừa biến cùng tên.

```bash
skillshare mcp add docs --target pi-roam --url https://example.org/mcp -g
skillshare sync mcp -g --dry-run
```

## Lệnh {#commands}

```bash
skillshare mcp
skillshare mcp add
skillshare mcp edit
skillshare mcp edit docs --url https://updated.example/mcp --no-tui
skillshare mcp add docs --url https://example.com/mcp --target claude --sync
skillshare mcp add local --target codex -- company-mcp --workspace /path/to/workspace
skillshare mcp import docs --from claude --target claude --target cursor --sync
skillshare mcp import docs --file ./provider.json --target claude
skillshare mcp list --json
skillshare mcp check
skillshare mcp check docs --json --no-dns
skillshare mcp check --live --timeout 30s
skillshare mcp check docs --live --accept-tools
skillshare mcp remove docs --sync
skillshare mcp remove docs --keep-files
skillshare mcp restore BACKUP_ID --dry-run
skillshare mcp serve
skillshare mcp serve --target claude --http 127.0.0.1:8765
skillshare mcp serve --check
skillshare sync mcp --dry-run --json
skillshare sync mcp
skillshare sync --all
```

| Tùy chọn | Ý nghĩa |
|---|---|
| `--target CLIENT` | Client nhận; lặp lại để chọn nhiều client. `--target none` giữ máy chủ trong Skillshare mà không ghi vào bất kỳ client nào. Xem [bên dưới](#keep-a-server-without-syncing-it). Với `serve`, `--target NAME` đặt tên một target skill thay vào đó; xem [bên dưới](#serve-skills-over-mcp) |
| `--url URL` | Endpoint HTTP dạng Streamable cho `add` |
| `-- command args...` | File thực thi cục bộ và các đối số nguyên văn cho `add` |
| `--disabled` | Chế độ dự án, với `add`: tắt một máy chủ mà cấu hình toàn cục của Agent định nghĩa. Xem [bên dưới](#turn-off-a-global-server-in-one-project) |
| `--tools-allow TOOLS` | Chỉ các công cụ này, phân tách bằng dấu phẩy; `*` khớp với mọi ký tự; `""` xóa sạch. Xem [Chính sách công cụ](#tool-policy) |
| `--tools-deny TOOLS` | Không bao giờ các công cụ này, phân tách bằng dấu phẩy; thắng allow; `""` xóa sạch. Xem [Chính sách công cụ](#tool-policy) |
| `--pi-options JSON` | Các trường theo từng máy chủ khác của MCP tích hợp sẵn của Pi, dạng đối tượng JSON. Xem [Pi](#pi-options) |
| `--from CLIENT` | Client hiện có để nhập, hoặc định dạng của `--file` |
| `--file PATH` | JSON/JSONC, TOML gốc hoặc YAML của Goose/Hermes; `.toml` mặc định là Codex, các định dạng khác được nhận diện từ phần MCP của chúng; dùng `--from` để chỉ định rõ phương ngữ |
| `--sync` | Lưu và sync; các lệnh add/import/remove không tương tác nếu không sẽ chỉ lưu |
| `--keep-files` | Với `remove`: ngừng quản lý máy chủ và để nguyên các mục của Agent. Không dùng cùng `--sync`. Xem [bên dưới](#stop-managing-a-server) |
| `--replace` | Thay thế một định nghĩa hiện có khi add/import. Import chỉ ghi lại client gốc nếu được chọn. |
| `--dry-run`, `-n` | Xem trước mà không lưu hoặc ghi cấu hình gốc |
| `--json` | Đầu ra có cấu trúc; báo cáo sync/xem trước chứa tên, đường dẫn và hành động, không chứa giá trị của máy chủ |
| `--no-dns` | Với `check`: bỏ qua tra cứu máy chủ của các máy chủ từ xa. Xem [bên dưới](#check-servers-before-an-agent-starts-them) |
| `--live` | Với `check`: cũng khởi động từng máy chủ cục bộ và gọi từng máy chủ từ xa. Xem [bên dưới](#probe-servers-live) |
| `--timeout DURATION` | Với `check --live`: giới hạn thời gian cho lần thăm dò từng máy chủ, chẳng hạn `30s`; mặc định `10s` |
| `--accept-tools` | Với `check --live`: ghi lại các định nghĩa công cụ mà từng máy chủ được thăm dò liệt kê làm đường cơ sở mới của nó. Xem [bên dưới](#pin-tool-definitions) |
| `--http ADDR` | Với `serve`: lắng nghe HTTP dạng Streamable trên `ADDR` thay vì dùng stdio, và cũng phục vụ [chỉ mục skill của Executor](#executor). Xem [bên dưới](#serve-skills-over-mcp) |
| `--http-allow-insecure` | Với `serve --http`: cho phép bearer token qua HTTP thường ngoài loopback trên mạng riêng đáng tin cậy; ghi một cảnh báo. Mặc định: tắt |
| `--tls-cert FILE`, `--tls-key FILE` | Với `serve --http`: phục vụ HTTPS bằng chứng chỉ và khóa PEM này; bắt buộc ngoài loopback trừ khi chủ động chọn bỏ qua |
| `--check` | Với `serve`: liệt kê các skill nó sẽ bỏ qua và lý do, số skill có thể chỉnh sửa, và chỉ mục Executor sẽ phục vụ gì, rồi thoát mà không phục vụ |
| `--no-tui` | Tắt menu tương tác; cũng bị tắt bởi `tui: false`, `--json`, hoặc đầu vào/đầu ra không phải terminal |
| `--revision ID` | Yêu cầu một bản xem trước khớp cho add/import/remove hoặc `sync mcp` |
| `--replace-entry TARGET:SERVER` | Với `sync mcp`: thay thế mục xung đột của Agent đó cho máy chủ bằng định nghĩa source, sau một backup, trong mọi thư mục gốc `mcp.projects` nơi nó xung đột. Có thể lặp lại. Xem [bên dưới](#take-over-an-entry-an-agent-already-has) |
| `--global`, `-g` | Dùng cấu hình Skillshare toàn cục |
| `--project`, `-p` | Dùng cấu hình Skillshare của dự án |

Đối với `mcp import --replace` có tên, `--target` rõ ràng sẽ thắng. Nếu không, máy chủ giữ các target của nó, kể cả `[]`. Không có danh sách riêng thì nó theo mặc định hoặc các dự án đã chọn. Chỉ khi không có cả hai, nó mới quay về `--from`.

Không có lệnh con, `mcp` mở trình quản lý có thể tìm kiếm trong terminal tương tác,
hoặc in trạng thái ở chế độ không tương tác. Import không tương tác mà không có tên sẽ liệt kê
các ứng viên đã phân tích để lựa chọn và không lưu. Các ứng viên chứa định nghĩa
di động, với các bí mật nhận diện được chuyển thành tham chiếu. Các trường riêng của Agent
đi vào [`options`](#agent-options) của Agent đó; một trường mà `options` không thể
chứa được liệt kê dưới dạng cảnh báo và bị bỏ qua. Máy chủ bị tắt và các phương thức vận chuyển không được hỗ trợ
chặn ứng viên. `restore` luôn xem trước lại trước khi áp dụng;
dùng `--dry-run` để kiểm tra mà không áp dụng.

`--pi-extension`, `--pi-options-prune` và `--direct-tools` đã bị loại bỏ trong 0.23.0 và
giờ sẽ thất bại với một thông báo cho biết nên dùng gì thay thế. Xem
[Nâng cấp Pi từ 0.22](#pi-migration).

`sync mcp` chấp nhận các cờ phạm vi, `--dry-run`, `--json`, `--no-tui`, `--revision` và `--replace-entry`.
`sync --all` bao gồm skill, agent, extras, MCP và hook; `sync` đơn thuần giữ
hành vi tài nguyên hiện có của nó. Xung đột MCP được kiểm tra trước khi `--all` thay đổi
các tài nguyên khác. Các loại tài nguyên và file gốc là các thao tác riêng biệt, không phải
một giao dịch duy nhất.

## Quản lý tương tác {#interactive-management}

Chạy `skillshare mcp` hoặc `skillshare mcp list` để thêm, nhập, chỉnh sửa, loại bỏ, sync
và restore các connection; chi tiết của connection đã chọn hiển thị bên cạnh danh sách.
Danh sách connection ẩn các giá trị đối số, header và môi trường, và bỏ qua các truy vấn
URL. Các phím được liệt kê ở cuối màn hình.

`mcp edit`, `mcp remove` và `mcp restore` đưa ra menu lựa chọn khi tên
hoặc ID backup của chúng bị bỏ qua. Trình chỉnh sửa bao gồm lệnh/URL, đối số, biến
môi trường, header HTTP, tham chiếu môi trường của bearer token, các target
nhận và [chính sách công cụ](#tool-policy) (**Công cụ**). Đối số chấp nhận một đối số nguyên văn mỗi dòng hoặc một mảng JSON. Chuyển đổi
phương thức vận chuyển sẽ xóa các trường không áp dụng cho loại connection mới.

Thêm, chỉnh sửa, loại bỏ và nhập hiển thị bản xem trước trước **Lưu và sync** hoặc **Chỉ
lưu**. Loại bỏ cũng đưa ra **Ngừng quản lý**, tương tự `--keep-files`. Escape
hủy bản nháp đang chờ. Restore xem trước và xác nhận các thay đổi
đối với các mục của Agent; nó không ghi lại định nghĩa source.

Nếu một số máy chủ đặt tên một tài khoản đã xóa, hãy sửa chúng từng cái một bằng `mcp edit` hoặc `mcp remove`. **Lưu và sync** sẽ khả dụng sau khi tham chiếu cuối cùng được sửa.

Import không có tên máy chủ hỗ trợ chọn nhiều mục. Các ứng viên không hợp lệ bị bỏ qua; tên source hiện có bị bỏ qua
trừ khi `--replace` được chỉ định. Chọn một tập hợp các client nhận tương thích
cho lô. Toàn bộ lô được xác thực trước khi source được lưu một lần;
các lỗi I/O file gốc sau đó giữ nguyên hành vi khôi phục hiện có.

Đối với script, hãy cung cấp tên và các cờ. `mcp edit NAME --url URL`,
`mcp edit NAME --target CLIENT` và `mcp edit NAME -- command args...` cập nhật các
trường đã chỉ định trong khi giữ nguyên các cài đặt áp dụng được khác. Chúng chỉ lưu
trừ khi `--sync` được thêm. Với `--no-tui`, remove yêu cầu một tên và restore
yêu cầu một ID backup. `--dry-run` không bao giờ lưu hoặc sync các thay đổi.

## Các trường source {#source-fields}

Chọn `mcp.servers` nội tuyến hoặc một file bên ngoài được đặt tên bởi `sources.mcp`.
Các file bên ngoài có một ánh xạ `servers` ở cấp cao nhất. `mcp.targets` và
[`mcp.projects`](#manage-several-projects-from-the-global-config) ở lại trong
cấu hình Skillshare. Schema là `schemas/mcp.schema.json` trong repo.

| Trường của máy chủ | Ý nghĩa |
|---|---|
| `command` | File thực thi cục bộ; loại trừ lẫn nhau với `url` |
| `args` | Danh sách các đối số nguyên văn cho một file thực thi cục bộ |
| `env` | Các giá trị môi trường cục bộ: chuỗi hoặc `{fromEnv: VARIABLE}` |
| `url` | Endpoint MCP HTTP(S); không có thông tin xác thực nhúng hoặc fragment |
| `headers` | Header HTTP: chuỗi hoặc `{fromEnv: VARIABLE}` |
| `bearerToken` | `{fromEnv: VARIABLE}`; không thể cùng tồn tại với header Authorization |
| `transport` | Tùy chọn `stdio` hoặc `streamable-http`; được suy ra khi bỏ qua |
| `targets` | Các client nhận tùy chọn; ghi đè `mcp.targets`. Danh sách trống giữ máy chủ chỉ trong Skillshare. Xem [bên dưới](#keep-a-server-without-syncing-it) |
| `tools` | Công cụ nào đến được mô hình: `allow`, `deny`. Viết một lần và dịch theo từng Agent. Xem [Chính sách công cụ](#tool-policy) |
| `options` | Các trường gốc theo từng máy chủ khác của các Agent khác, khóa theo ID client, chẳng hạn chế độ phê duyệt của Codex hoặc thời gian chờ của Claude Code. Xem [bên dưới](#agent-options) |
| `piOptions` | Các trường theo từng máy chủ khác của MCP tích hợp sẵn của Pi. Xem [Pi](#pi-options) |
| `disabled` | Chỉ `true`, không có trường connection nào khác, và một dự án phải trong phạm vi: chế độ dự án, hoặc một thư mục gốc dưới `mcp.projects`. Xem [bên dưới](#turn-off-a-global-server-in-one-project) |
| `global` | Chỉ `mcp.servers` của cấu hình toàn cục. `false` tải máy chủ trong không dự án nào theo mặc định; chỉ các thư mục gốc liệt kê nó dưới `use` mới nhận được nó. Mặc định `true`. Xem [Chia sẻ máy chủ với các dự án đã chọn](#share-a-server-with-chosen-projects) |

ID client là `claude`, `codex`, `cursor`, `vscode`, `opencode`, `kilocode`,
`grok`, `antigravity`, `amp`, `claude-desktop`, `cline`, `copilot`, `factory`, `gemini`,
`goose`, `hermes`, `junie`, `kiro`, `lmstudio`, `muse`, `openclaw`, `warp`, `windsurf`, `pi` và `omp`.
`--target` và `--from` cũng nhận `agy` và `antigravity-cli`, các tên mà các lệnh khác
dùng cho Antigravity CLI, dưới dạng `antigravity`; source lưu `antigravity`.
`grok` có nghĩa là Grok CLI chính thức của xAI. Tên máy chủ dùng chữ cái,
chữ số, dấu chấm, dấu gạch dưới và dấu gạch ngang. Một máy chủ phải chọn ít nhất một client
trực tiếp hoặc thông qua `mcp.targets` trước khi sync, trừ khi `targets` của chính nó
là một danh sách trống.

### Cài đặt Agent khác {#agent-options}

`options` ghi các trường gốc không có dạng di động vào mục của một Agent, như
đã cho. Mỗi khóa là một ID client; một target tài khoản nhận các tùy chọn của Agent của nó.

```yaml
servers:
  docs:
    url: https://example.com/mcp
    targets: [codex, claude]
    options:
      codex:
        default_tools_approval_mode: prompt
      claude:
        timeout: 600000
```

`prompt` khiến Codex hỏi trước khi nó chạy một trong các công cụ của máy chủ này. Các phiên bản trước của
trang này dùng `approve`, cái chạy chúng mà không hỏi. Skillshare ghi giá trị bạn
đã lưu như đã cho và không thay đổi nó, vì vậy nếu bạn đã sao chép ví dụ đó và muốn Codex hỏi,
hãy đổi nó thành `prompt` và chạy `skillshare sync mcp`.

- Các giá trị là chuỗi, số, boolean, danh sách của chúng, hoặc ánh xạ của chúng. `null` và
  danh sách các ánh xạ bị từ chối, vì không phải mọi định dạng gốc đều ghi chúng lại.
- Một trường Skillshare ghi từ cài đặt riêng của máy chủ, chẳng hạn `url`, `command`,
  `env`, `headers`, `type`, `enabled` hoặc `enabled_tools` của Codex, bị từ chối.
- Các trường của Pi đi vào [`piOptions`](#pi-options); `options.pi` bị từ chối.
- Một thông tin xác thực, được đánh giá theo tên trường của nó (token, secret, password, API key, authorization,
  credential) hoặc một mật khẩu trong URL, phải là một tham chiếu môi trường trong cú pháp riêng của Agent
  tạo thành toàn bộ giá trị, chẳng hạn `${VAR}` cho Claude Code hoặc `{env:VAR}`
  cho OpenCode. Văn bản thường, hoặc văn bản xung quanh một tham chiếu, bị từ chối, vì file của Agent
  có thể được commit. Codex, Antigravity, Claude Desktop, Goose, Junie, LM Studio và Warp
  không đọc tham chiếu nào ở đó, vì vậy các tùy chọn của chúng không thể chứa thông tin xác thực.
- Các tùy chọn cho một client mà máy chủ không đến được được giữ lại và không được ghi.
- Import đưa các trường gốc của một Agent không có dạng di động vào đây, dưới ID của
  Agent đó, chẳng hạn `alwaysLoad` từ Claude Code dưới `options.claude`. Một trường mà
  tên của nó, hoặc một tên bên trong nó, gợi ý một thông tin xác thực (`auth`, `key`, `token`, `secret`,
  `bearer`, `cookie`…) bị bỏ qua kèm cảnh báo, cũng như bất kỳ trường nào các rules này từ chối. Một file hoặc
  văn bản dán vào được nhập không có `--from`, hoặc JSON dán vào dashboard với **Từ** để ở
  **Bất kỳ Agent nào**, có định dạng được đoán, vì vậy các trường gốc của nó được liệt kê dưới dạng cảnh báo và bị bỏ
  qua thay vào đó.
- Sync ghi lại các trường khi nó tạo lại một mục, ví dụ sau khi đổi tên.
  Khi source bỏ một tùy chọn, lần sync tiếp theo loại bỏ trường nó đã ghi, trừ khi
  Agent đã thay đổi nó kể từ đó; đó là một xung đột cần nhập hoặc thay thế.
- Trong dashboard, hộp thoại máy chủ liệt kê mỗi Agent đã đánh dấu là một phần riêng của nó: chọn một cái, rồi
  nhập các trường của nó dưới dạng đối tượng JSON. Đối với Codex và Claude Code, **Chèn ví dụ** điền một hộp trống bằng một trường ví dụ
  để chỉnh sửa. Xóa văn bản sẽ loại bỏ các tùy chọn của Agent đó.

### Giữ một máy chủ mà không sync nó {#keep-a-server-without-syncing-it}

Một máy chủ với `targets: []` ở lại trong source của Skillshare và không được ghi vào client nào.
Dùng nó để đưa một máy chủ ra khỏi mọi client trong khi giữ định nghĩa của nó cho sau này.
Nếu nó đã được sync trước đó, lần sync tiếp theo loại bỏ các mục của nó khỏi các client đó.

```yaml
mcp:
  targets: [claude, codex]
  servers:
    docs:
      url: https://example.com/mcp
      targets: []
```

```bash
skillshare mcp add docs --url https://example.com/mcp --target none
skillshare mcp edit docs --target none
skillshare mcp edit docs --target claude   # bring it back
```

- **Bỏ qua `targets` thì khác.** Máy chủ khi đó kế thừa `mcp.targets`, và
  nó bị từ chối khi danh sách đó cũng trống. Trong dashboard,
  **Dùng các target mặc định** trong hàng đã mở rộng của một máy chủ loại bỏ danh sách riêng của nó, trống hay không. Nó
  được đưa ra khi có các mặc định để theo, và không trên một máy chủ được chia sẻ với các dự án đã chọn,
  cái theo các target của mỗi dự án. Hộp thoại chỉnh sửa hiển thị **Dùng các target mặc định** hoặc **Tùy chỉnh**
  bên cạnh **Targets**, với cùng liên kết. Trong khi hàng, hộp thoại, hoặc tab **MCP** của một Agent vẫn mở, một máy chủ
  theo các mặc định vẫn tiếp tục theo chúng khi một Agent bị bỏ đánh dấu và đánh dấu lại.
- `none` không thể kết hợp với một client.
- Trong bộ chọn terminal, xác nhận khi không có client nào được chọn. Trong dashboard, bỏ đánh dấu
  mọi client; một dòng dưới tên máy chủ nói **Không sync với Agent nào**.
- Nó hoạt động tương tự đối với các máy chủ của một dự án và đối với các máy chủ dưới `mcp.projects`.
- Một mục `disabled` vẫn cần ít nhất một client, vì nó phải tắt máy chủ
  ở đâu đó.
- `mcp list` hiển thị một máy chủ như vậy là `kept no targets`.

Đối với Grok, tên phải bắt đầu bằng một chữ cái hoặc dấu gạch dưới, chỉ chứa chữ cái,
chữ số, dấu gạch ngang và dấu gạch dưới đơn, và không thể kết thúc bằng dấu gạch dưới.
Các tên như `company-docs` hoạt động trên mọi client được hỗ trợ.

## Đích gốc {#native-destinations}

| Client | Toàn cục | Dự án | Phần |
|---|---|---|---|
| Claude Code | `~/.claude.json` | `.mcp.json` | `mcpServers` |
| Codex | `~/.codex/config.toml` | `.codex/config.toml` | `mcp_servers` |
| Cursor | `~/.cursor/mcp.json` | `.cursor/mcp.json` | `mcpServers` |
| VS Code | `mcp.json` của người dùng (bên dưới) | `.vscode/mcp.json` | `servers` |
| OpenCode | `~/.config/opencode/opencode.json` | `opencode.json` | `mcp`; import cũng đọc `mcp.servers` của OpenCode 2 |
| Kilo Code | `~/.config/kilo/kilo.jsonc` | `kilo.jsonc` | `mcp` |
| Grok CLI | `~/.grok/config.toml` | `.grok/config.toml` | `mcp_servers` |
| Antigravity (AGY) | `~/.gemini/config/mcp_config.json` | `.agents/mcp_config.json` | `mcpServers` |
| [Amp](https://ampcode.com/docs/customize/mcp) | `~/.config/amp/settings.json` | `.amp/settings.json` | `amp.mcpServers` (khóa nguyên văn) |
| [Claude Desktop](https://modelcontextprotocol.io/docs/develop/connect-local-servers) | Thư mục dữ liệu ứng dụng Claude, `claude_desktop_config.json` | Chỉ toàn cục | `mcpServers` |
| [Cline](https://github.com/cline/cline/tree/main/apps/vscode/src/services/mcp) | `~/.cline/data/settings/cline_mcp_settings.json` | Chỉ toàn cục | `mcpServers` |
| [Copilot CLI](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-mcp-servers) | `~/.copilot/mcp-config.json` | `.github/mcp.json` | `mcpServers` |
| [Factory Droid](https://docs.factory.ai/harness/mcp) | `~/.factory/mcp.json` | `.factory/mcp.json` | `mcpServers` |
| [Gemini CLI](https://geminicli.com/docs/tools/mcp-server/) | `~/.gemini/settings.json` | `.gemini/settings.json` | `mcpServers` |
| [Goose](https://block.github.io/goose/docs/guides/config-files/) | `~/.config/goose/config.yaml` | Chỉ toàn cục | `extensions` (YAML) |
| [Hermes Agent](https://hermes-agent.nousresearch.com/docs/reference/mcp-config-reference) | `~/.hermes/config.yaml` | Chỉ toàn cục | `mcp_servers` (YAML) |
| [Junie](https://junie.jetbrains.com/docs/junie-cli-mcp-configuration.html) | `~/.junie/mcp/mcp.json` | `.junie/mcp/mcp.json` | `mcpServers` |
| [Kiro](https://kiro.dev/docs/mcp/configuration/) | `~/.kiro/settings/mcp.json` | `.kiro/settings/mcp.json` | `mcpServers` |
| [LM Studio](https://lmstudio.ai/docs/app/mcp) | `~/.lmstudio/mcp.json` | Chỉ toàn cục | `mcpServers` |
| [Muse Code](https://meta-models.github.io/muse-code-sdk/1.4/guides/extend/mcp-servers/) | `~/.config/muse/settings.json` | Chỉ toàn cục | `mcpServers` |
| [OpenClaw](https://docs.openclaw.ai/tools/mcp) | `~/.openclaw/openclaw.json` | Chỉ toàn cục | `mcp.servers` |
| [Warp](https://docs.warp.dev/agents/capabilities/mcp/) | `~/.warp/.mcp.json` | `.warp/.mcp.json` | `mcpServers` |
| [Windsurf (Cascade)](https://docs.devin.ai/desktop/cascade/mcp) | `~/.codeium/windsurf/mcp_config.json` | Chỉ toàn cục | `mcpServers` |
| [Oh My Pi (OMP)](https://github.com/can1357/oh-my-pi/blob/v18.6.1/docs/mcp-config.md) | `~/.omp/agent/mcp.json` | `.omp/mcp.json` | `mcpServers` |

Biểu mẫu máy chủ của dashboard chỉnh sửa các header HTTP theo cách tương tự như các biến môi trường,
bao gồm các tham chiếu `fromEnv`. **Xem mỗi Agent nhận được gì**, trong menu của một máy chủ và
bên cạnh số lượng file trong biểu mẫu của nó, hiển thị chỉ đọc văn bản gốc mà Sync sẽ ghi cho
client đã chọn; trong biểu mẫu nó phản ánh các chỉnh sửa chưa được lưu. Bí mật ở lại
dưới dạng tham chiếu.

Các mục JSON được ghi một trường mỗi dòng theo mức thụt lề riêng của file. Một mục
Skillshare sở hữu vẫn nằm trên một dòng được báo cáo là một `update` và được ghi lại
đã bố trí. Các mục nó không sở hữu, và các mục ai đó đã định dạng bằng tay, giữ bố cục của chúng.

Dashboard chỉ đưa ra các đích khả dụng trong phạm vi và nền tảng máy chủ hiện tại.
Mỗi máy chủ là một hàng; nút đếm ở bên phải hiển thị logo của các client nó
đến và mở danh sách client đầy đủ cho máy chủ đó. Một máy chủ theo **Target mặc định** nói vậy trong một dòng dưới tên của nó. Các client chỉ toàn cục không thể được chọn trong chế độ dự án.
Hộp **Sync** ở bên phải liệt kê các thay đổi chưa được ghi: đánh dấu một client
chỉ chỉnh sửa source. **Sync MCP** liệt kê các thay đổi đó và, sau khi bạn xác nhận, chỉ ghi
các file cấu hình MCP, giữ một backup của mỗi file. Dưới một dòng trong cùng hộp,
**Kiểm tra** [kiểm tra các máy chủ](#check-servers-before-an-agent-starts-them) một khi có
bất kỳ máy chủ nào, và **Backups và restore** duyệt các backup đó.
Bên dưới nó, **Agent** liệt kê các client được phát hiện trên máy này. Một client được tính là
được phát hiện khi file MCP của nó tồn tại, hoặc khi thư mục client đó giữ cài đặt của nó
tồn tại, vì vậy một bản cài đặt mới chưa có file MCP vẫn xuất hiện. Trong chế độ dự án, một client
được liệt kê khi dự án có file MCP của nó hoặc client được phát hiện toàn cục.
Mỗi client được phát hiện hiển thị tên file MCP của nó, và **Sao chép đường dẫn** sao chép đường dẫn đầy đủ của nó.
Một khi file tồn tại, **Xem file** hiển thị nó trong trang, chỉ đọc. Nó hoạt động ngay cả
khi không gì có thể mở trên máy của dashboard, chẳng hạn WSL bị cắt khỏi Windows; một file
trên 1 MB không được hiển thị. **Mở trong trình chỉnh sửa** mở nó trong cùng trình chỉnh sửa mà **Mở trong trình chỉnh sửa** của một skill
dùng. Nó bỏ qua một trình chỉnh sửa terminal phổ biến như nano hoặc vim trong
`$VISUAL` hoặc `$EDITOR`, vì dashboard không có terminal để hiển thị nó; dưới WSL,
khi không tìm thấy trình chỉnh sửa GUI, Windows mở file bằng chương trình liên kết với nó.
**Mở thư mục** mở thư mục chứa file trong trình quản lý file (Finder, File
Explorer trên Windows và dưới WSL, hoặc trình xử lý mặc định trên Linux), hoặc thư mục gần nhất
tồn tại trước khi client đã ghi nó, để bạn có thể mở file trong bất kỳ
chương trình nào mà không cần đặt `$EDITOR`. Cả hai bắt đầu trên máy chạy dashboard, và
file có thể chứa token, vì vậy các nút này và **Xem file** chỉ xuất hiện khi trình duyệt
cũng chạy ở đó, tại `localhost` hoặc qua chuyển tiếp cổng SSH, không qua địa chỉ LAN
hoặc proxy ngược.

Chi tiết client bổ sung:

- Đích `codex` là một `config.toml` mà Codex CLI, tiện ích mở rộng IDE của Codex
  và ứng dụng máy tính ChatGPT chia sẻ, vì vậy một máy chủ được sync đến `codex` xuất hiện trong
  cả ba. Ứng dụng máy tính ChatGPT liệt kê chúng dưới **Cài đặt → Máy chủ MCP**.
  Codex chỉ đọc `.codex/config.toml` trong một dự án nó tin tưởng; trong một dự án không đáng tin
  cậy, các máy chủ đã sync không tải, mà không có lỗi. `cwd`,
  `http_headers_helper`, các chế độ phê duyệt, thời gian chờ và bảng `oauth`
  không có dạng di động: import đưa chúng dưới [`options.codex`](#agent-options), cái
  sync ghi lại, ngoại trừ một trường có thể chứa thông tin xác thực, chẳng hạn bảng `oauth`, cái bị bỏ qua kèm cảnh báo. `enabled_tools` và `disabled_tools` đến từ
  [chính sách công cụ](#tool-policy) và được nhập vào nó. Các máy chủ MCP mà một plugin Codex đóng gói được cấu hình dưới
  `plugins.<plugin>.mcp_servers` và không được quản lý ở đây.
- Sync file Claude Desktop hỗ trợ **chỉ stdio**, trên macOS và Windows.
  Thư mục của nó là `~/Library/Application Support/Claude` trên macOS và
  `%APPDATA%/Claude` trên Windows. Cấu hình các trình kết nối từ xa trong ứng dụng.
- Khi Skillshare ghi vào tệp cài đặt dùng chung của Cline, các máy chủ được đồng bộ tới `cline` cũng có thể dùng trong Cline CLI. Xem ghi chú về Cline bên dưới để biết thêm về tệp cài đặt cũ của VS Code. Các hồ sơ Cline riêng trong IDE khác không thuộc phạm vi đồng bộ.
- Các mục Copilot CLI nhận `tools`: các tên công cụ chính xác mà
  [chính sách công cụ](#tool-policy) cho phép, nếu không là `["*"]`. Import đọc `tools` lại vào
  chính sách. Nếu một `.mcp.json` của dự án tồn tại, sync dừng vì Copilot đọc file đó
  trước `.github/mcp.json`; hãy hợp nhất các file trước.
  Chọn Claude Code và Copilot CLI cùng nhau trong chế độ dự án cũng bị chặn
  trước khi ghi bất kỳ file nào. Dùng chế độ toàn cục cho một trong các client này.
- Gemini dùng `httpUrl` cho Streamable HTTP. Khi nhập, Skillshare cũng chấp nhận `url` nếu có `type: http`. Các trường hợp `url` khác bị từ chối để tránh nhập SSE cũ.
  Cline dùng `type: streamableHttp`; Goose dùng
  `type: streamable_http` và `uri`. Skillshare chuyển đổi các thứ này tự động.
- Goose trên Windows dùng `%APPDATA%/Block/goose/config/config.yaml`. Các chỉnh sửa YAML
  giữ nguyên các cài đặt không liên quan, nhận xét và các tiện ích mở rộng tích hợp sẵn, nhưng có thể thay đổi
  định dạng. Alias, merge, khóa trùng lặp và nhiều tài liệu chặn các chỉnh sửa.
  Các tiện ích mở rộng tích hợp sẵn và `env_keys` của keychain không thể được nhập làm MCP connection
  di động.
- Hermes hỗ trợ stdio và HTTP dạng Streamable; import SSE bị từ chối. Nó dùng
  các tham chiếu `${VAR}` cho `fromEnv`; import cũng chấp nhận `${env:VAR}` trong env và
  header. Việc giữ nguyên YAML và các hạn chế tương tự Goose ở trên.
  Sync/import toàn cục tôn trọng một `HERMES_HOME` tuyệt đối; nếu không nó dùng
  hồ sơ mặc định (`~/.hermes`, hoặc `%LOCALAPPDATA%/hermes` trên Windows).
  Skillshare không theo file hồ sơ đang hoạt động của Hermes, `--profile`, hoặc
  `HERMES_DATA_DIR_SUFFIX`; đặt `HERMES_HOME` rõ ràng cho một hồ sơ khác.
  Hermes không có đích MCP dự án trong Skillshare.
  Đặt `options.hermes.auth: oauth` cho OAuth gốc. Import giữ `auth` và
  `oauth` dưới `options.hermes`; các thông tin xác thực nguyên văn ở đó chặn import, vì vậy
  thay thế chúng bằng các tham chiếu toàn bộ giá trị `${VAR}` trước. Các trường gốc khác
  đi dưới `options.hermes`, như của bất kỳ Agent nào. Đăng nhập, token, `.env` và trạng thái làm mới ở lại
  được quản lý bởi Hermes; hoàn thành `hermes mcp login NAME` trong cùng hồ sơ Hermes.

  ```yaml
  mcp:
    servers:
      linear:
        url: https://mcp.linear.app/mcp
        targets: [claude, codex, hermes]
        options:
          hermes:
            auth: oauth
  ```

- OpenClaw giữ các máy chủ dưới `mcp.servers` trong `openclaw.json`. Sync theo
  cùng các biến OpenClaw dùng, theo thứ tự của nó: `OPENCLAW_CONFIG_PATH` (file),
  `OPENCLAW_STATE_DIR` (thư mục của nó), `OPENCLAW_PROFILE` (`~/.openclaw-<profile>`)
  và `OPENCLAW_HOME` (thư mục nhà); mỗi đường dẫn phải tuyệt đối. OpenClaw không có
  đích MCP dự án trong Skillshare. Các chỉnh sửa giữ nhận xét, các cài đặt khác và
  các máy chủ không được quản lý. Các lần ghi riêng của OpenClaw biến file thành JSON thường; một file
  viết tay với cú pháp JSON5 như khóa không có dấu ngoặc kép hoặc dấu ngoặc đơn không thể được
  chỉnh sửa, và cũng không thể với một file dùng `$include` cho cài đặt của nó, `mcp` hoặc
  `mcp.servers`.
  Các máy chủ từ xa nhận `transport: streamable-http`, vì nếu không OpenClaw kết nối
  bằng SSE; nhập một máy chủ SSE, hoặc một `url` không có `transport`, bị chặn.
  `fromEnv` ghi `${VAR}`, và OpenClaw chỉ đọc các tên chữ hoa, vì vậy một
  `fromEnv` chữ thường bị từ chối. Chính sách công cụ trở thành `toolFilter`: `allow`
  là `include`, `deny` là `exclude`, với cùng các mẫu `*`. Các trường khác, chẳng
  hạn `requestTimeoutMs`, đi dưới `options.openclaw`; các tên OpenClaw từ chối, chẳng hạn
  `timeout` hoặc `workingDirectory`, cũng bị từ chối ở đó. Import giữ `auth`
  và `oauth` dưới `options.openclaw`; OpenClaw giữ việc đăng nhập chính nó.

- Claude Code bỏ qua một máy chủ tên `workspace`, `claude-in-chrome` hoặc `computer-use`,
  cái nó dành cho các máy chủ tích hợp sẵn. Nó cũng không bao giờ gửi thông tin xác thực riêng của nó đến một
  máy chủ từ xa: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `AWS_BEARER_TOKEN_BEDROCK`,
  `HTTPS_PROXY` và `NPM_TOKEN` đọc là trống trong `url` và `headers`. Skillshare từ chối
  cả hai cho Claude. Sao chép thông tin xác thực vào một biến với tên riêng của bạn.
- Claude Code cũng có một phạm vi cục bộ: các máy chủ được thêm bằng `claude mcp add` và không có
  `--scope`, lưu theo từng dự án trong `~/.claude.json`. Một máy chủ cục bộ thắng, toàn bộ, trên
  một máy chủ cùng tên trong `.mcp.json` hoặc phạm vi người dùng. Trong chế độ dự án, Skillshare
  báo cáo một máy chủ như vậy bên cạnh mục nó ẩn, mà không chặn sync. Loại bỏ
  nó bằng `claude mcp remove NAME -s local` từ thư mục dự án.
- Tiện ích mở rộng VS Code, CLI và SDK của Cline chia sẻ `~/.cline/data/settings/`. Tiện ích
  mở rộng di chuyển file `globalStorage` VS Code cũ hơn của nó đến đó một lần rồi ngừng
  đọc nó, vì vậy Skillshare chỉ ghi vào file cũ trong khi `~/.cline/data` chưa
  tồn tại. `CLINE_MCP_SETTINGS_PATH`, `CLINE_DATA_DIR` và `CLINE_DIR` được
  tôn trọng, theo thứ tự đó.
- Hỗ trợ Windsurf là cho cấu hình Cascade được tài liệu hóa. Agent Devin Local mới hơn của Windsurf
  đọc `~/.config/devin/mcp_config.json` riêng của nó, cái Skillshare
  không quản lý. Các connection dự án Warp vẫn yêu cầu phê duyệt bên trong Warp
  mỗi phiên.
- Amp chỉ chạy một máy chủ từ `.amp/settings.json` của một dự án sau
  `amp mcp approve <name>`. Các máy chủ toàn cục không cần phê duyệt.
- Kiro chỉ mở rộng `${VARIABLE}` cho các tên được liệt kê trong cài đặt "Mcp Approved Env Vars" của nó,
  và chỉ chấp nhận URL `http://` cho localhost.
- VS Code giữ một `mcp.json` riêng cho mỗi hồ sơ không mặc định dưới
  `User/profiles/`. Skillshare quản lý file của hồ sơ mặc định.

Các tham chiếu môi trường được xuất dưới dạng `${VARIABLE}` cho Amp, Copilot CLI,
Factory, Gemini CLI, Hermes Agent, Kiro, Muse Code (chỉ `env`) và OpenClaw (chỉ các tên chữ hoa), và
`${env:VARIABLE}` cho Cline và Windsurf.
Claude Desktop, Goose, Junie, LM Studio và Warp hiện từ chối xuất `fromEnv` và
`bearerToken` vì nội suy gốc của chúng chưa được xác minh.
Dùng các connection không có thông tin xác thực tùy chỉnh hoặc xác thực trong client nhận
nơi được hỗ trợ. Skillshare không bao giờ giải quyết các tham chiếu thành văn bản thường.

Muse Code giữ các máy chủ của nó trong `settings.json` bên cạnh các cài đặt khác của nó, dưới
`$XDG_CONFIG_HOME/muse` khi cái đó được đặt. Skillshare ghi chúng dưới `mcpServers` với
`type: stdio` hoặc `streamable-http`, thêm `schema_version: 1` khi file thiếu nó, và
để nguyên các cài đặt khác. Muse tắt MCP cho một file có cả `mcpServers`
và `mcp_servers` cũ hơn, vì vậy một file giữ các máy chủ của nó dưới `mcp_servers` giữ chúng
ở đó, dưới dạng `transport: stdio` hoặc `streamable_http`. Khi một file đã có cả hai, sync di chuyển
các máy chủ Skillshare đã ghi vào `mcpServers` và, khi nó ghi file, loại bỏ
`mcp_servers` một khi nó trống. Nó đặt tên những gì còn lại ở đó để bạn di chuyển hoặc loại bỏ.
Muse chỉ mở rộng `${VARIABLE}` trong `env` và sẽ gửi nó trong một header dưới dạng văn bản, vì vậy các header
`fromEnv` và `bearerToken` bị từ chối cho Muse. Các máy chủ là tùy chọn theo mặc định; đặt
`options: {muse: {required: true}}` cho một máy chủ Muse không được chạy thiếu. Skillshare không bao giờ
ghi `mode` và `required` trong một mục, vì Muse tắt MCP cho điều đó.

Antigravity dùng [cấu hình MCP chính thức](https://antigravity.google/docs/mcp) hiện tại,
bao gồm `serverUrl` cho các connection từ xa. Skillshare chuyển đổi `url` di động
tự động. Các vị trí cấu hình `.gemini/antigravity/` và `.gemini/antigravity-cli/` cũ hơn
không được quản lý. Xuất `fromEnv` và `bearerToken` của Antigravity bị
chặn vì cấu hình được tài liệu hóa của nó không chỉ định nội suy môi trường.
Dùng các connection không cần header bí mật tùy chỉnh, và hoàn thành đăng nhập OAuth được hỗ trợ
bên trong Antigravity. Skillshare không bao giờ mở rộng các tham chiếu
thành thông tin xác thực văn bản thường.

OpenCode tôn trọng `XDG_CONFIG_HOME` cho thư mục toàn cục của nó. Một `opencode.jsonc` hiện có
được dùng thay vì tạo `opencode.json`. Trong một dự án,
OpenCode cũng đọc cả hai tên từ `.opencode/`, vì vậy một file giữ ở đó là file
Skillshare ghi vào; một file mới được tạo ở thư mục gốc dự án. Nếu nhiều hơn một
tồn tại, hãy hợp nhất chúng trước khi sync. Các đường dẫn cấu hình OpenCode tùy chỉnh,
ghi đè thư mục, cấu hình nội tuyến và các file tổ tiên được kế thừa không được
quản lý. Chúng có thể ghi đè đích đã chọn trong OpenCode.

Kilo Code dùng cùng định dạng như OpenCode. Nó đọc `kilo.jsonc` và `kilo.json`
từ thư mục gốc dự án và từ `.kilo/`, và hợp nhất chúng, vì vậy Skillshare ghi vào
bất kỳ file nào đã tồn tại và chỉ tạo `kilo.jsonc` khi không có file nào. Nếu
nhiều hơn một tồn tại, hãy hợp nhất chúng trước khi sync. `KILO_CONFIG`,
`KILO_CONFIG_DIR` và `mcp_settings.json` của tiện ích mở rộng VS Code cũ hơn
không được quản lý.

Kilo Code coi cấu hình dự án là không đáng tin cậy. Nó không cho phép các tham chiếu `{env:VARIABLE}`
ở đó, và nó bỏ qua toàn bộ file dự án khi nó tìm thấy một cái. Trong chế độ dự án,
Skillshare do đó từ chối một máy chủ Kilo Code dùng `fromEnv` hoặc
`bearerToken`. Định nghĩa máy chủ đó trong chế độ toàn cục, nơi các tham chiếu được cho phép.

OpenCode và Kilo Code dùng các loại `local`/`remote` và các tham chiếu `{env:VARIABLE}`; Grok dùng
các tham chiếu `${VARIABLE}`. Skillshare chuyển đổi các thứ này tự động. `"type": "streamable-http"` của Claude
nhập dưới dạng HTTP. Các connection bị tắt chặn import.
Một `command` chứa các đối số của nó, chẳng hạn `npx -y foo`, nhập dưới dạng `npx` với phần còn lại trong
`args`, kèm cảnh báo: Agent khởi động `command` như một file thực thi, Pi trên Windows cũng vậy từ 1.8.0.
Một lệnh mà từ đầu tiên của nó là một đường dẫn, hoặc có dấu ngoặc kép, ở lại nguyên vẹn.
Các tùy chọn gốc khác không có tương đương di động, chẳng hạn `startup_timeout_sec` của Codex
hoặc `alwaysLoad` của Claude Code, được nhập dưới [`options`](#agent-options) của Agent đó,
vì vậy sync ghi chúng lại cho nó và không cho gì khác. Một trường
`options` không thể chứa, chẳng hạn một thông tin xác thực văn bản thường hoặc một `null`, bị bỏ qua kèm
cảnh báo, và sync giữ nó trong mục hiện có của Agent. Pi dùng MCP tích hợp sẵn của nó; xem
[bên dưới](#pi).

File người dùng mặc định của VS Code Stable là:

- macOS: `~/Library/Application Support/Code/User/mcp.json`
- Linux: `${XDG_CONFIG_HOME:-~/.config}/Code/User/mcp.json`
- Windows: `%APPDATA%/Code/User/mcp.json`

Các đường dẫn toàn cục của Claude, Codex, Grok, Copilot và OpenCode tôn trọng `CLAUDE_CONFIG_DIR`, `CODEX_HOME`,
`GROK_HOME`, `COPILOT_HOME` và `OPENCODE_CONFIG_DIR`. `OPENCODE_CONFIG` không được quản lý. Amp và Goose tôn trọng `XDG_CONFIG_HOME` trên
các nền tảng dùng các đường dẫn `.config` của chúng. Một `GOOSE_PATH_ROOT` tuyệt đối di chuyển file của Goose đến
`<GOOSE_PATH_ROOT>/config/config.yaml` trên mọi nền tảng.
Các đích dự án tương đối với thư mục gốc dự án đã chọn. Tin tưởng dự án,
phê duyệt máy chủ và xác thực vẫn là trách nhiệm của Agent nhận.

### Một tài khoản khác của một Agent {#accounts}

Một target được khai báo là [một tài khoản khác của một Agent](/docs/reference/targets/configuration#agent-config-dir) cũng là một target MCP, cho `claude` (`CLAUDE_CONFIG_DIR`), `codex` (`CODEX_HOME`), `opencode` (`OPENCODE_CONFIG_DIR`), `pi` và `omp` (cả hai dùng `PI_CODING_AGENT_DIR`), và `muse` (thư mục Muse đọc dưới dạng `$XDG_CONFIG_HOME/muse`). Các máy chủ của nó được ghi theo định dạng của Agent đó, vào file riêng của tài khoản: `<config_dir>/.claude.json` cho Claude, `<config_dir>/config.toml` cho Codex, `<config_dir>/opencode.json` cho OpenCode, `<config_dir>/mcp.json` cho Pi và OMP, hoặc `<config_dir>/settings.json` cho Muse.

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work

mcp:
  targets: [claude, claude-work]      # both accounts get every server
  servers:
    docs:
      url: https://example.com/mcp
    jira:
      command: jira-mcp
      targets: [claude-work]          # the work account only
```

Ở đây `docs` đến `~/.claude.json` và `~/.claude-work/.claude.json`, và `jira` chỉ đến file thứ hai. `--target claude-work` hoạt động với `mcp add` và `mcp edit`, và dashboard liệt kê tài khoản bên cạnh các Agent.

Khi `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `OPENCODE_CONFIG_DIR` hoặc `PI_CODING_AGENT_DIR` trỏ đến `config_dir` của một tài khoản đã khai báo cho Agent đó, target Agent đơn thuần dùng nhà mặc định của nó và sync cảnh báo về biến bị che. Các alias thư mục hiện có, bao gồm symlink và các biến thể chữ hoa/thường trên hệ thống file không phân biệt chữ hoa/thường, được tính là cùng nhà. Không có tài khoản khớp, ghi đè được tôn trọng như thường.

Nếu file của một mục MCP được quản lý không còn khớp với đích đã giải quyết của phạm vi của nó, sync để nguyên mục đó và quyền sở hữu của nó và cảnh báo về đường dẫn bị đỗ. Điều này cũng áp dụng sau khi một tài khoản bị loại bỏ hoặc `config_dir` của nó thay đổi. Sync từ một cấu hình và shell nơi nhà đó giải quyết lại để tiếp tục quản lý nó. Các phạm vi dự án đã loại bỏ được ghi trong quyền sở hữu và các file bộ điều hợp cũ của Pi vẫn đủ điều kiện dọn dẹp.

Các bản ghi quyền sở hữu cũ hơn thiếu thông tin phạm vi này. Nếu phạm vi của một dự án đã loại bỏ không thể giải quyết, các mục của nó ở lại bị đỗ. Để dọn dẹp chúng, thêm dự án lại, sync một lần để ghi phạm vi của nó, rồi loại bỏ nó lại và sync.

Mỗi tài khoản đọc cùng các file dự án, vì vậy bên trong `mcp.projects` và trong chế độ dự án hãy dùng tên riêng của Agent. Claude Code giữ danh sách tắt của một dự án trong file của mỗi tài khoản: [tắt một máy chủ trong một dự án](#turn-off-a-global-server-in-one-project) ghi công tắc vào mọi tài khoản có máy chủ. `mcp import --from claude-work`, và Import từ target của dashboard, đọc file riêng của tài khoản. `mcp import --file <path> --from claude-work` đọc một file bạn tự xuất, theo định dạng Agent của tài khoản đó.

## Tắt một máy chủ toàn cục trong một dự án {#turn-off-a-global-server-in-one-project}

Một Agent đọc file MCP toàn cục riêng của nó và file của dự án cùng nhau. Một máy chủ
được định nghĩa trong file toàn cục do đó tải trong mọi dự án. Để ngăn nó tải trong
một dự án, thêm một mục **với cùng tên file toàn cục của Agent dùng** và
đánh dấu nó `disabled`.

Điều này chỉ hoạt động với năm client:

| Client | Được hỗ trợ | Skillshare ghi gì |
|---|---|---|
| Claude Code | Có | `~/.claude.json`: tên, trong danh sách `disabledMcpServers` của dự án này |
| OpenCode | Có | `opencode.json`: `"NAME": {"type": "local", "command": ["EXECUTABLE"], "enabled": false}`, hoặc URL cho một máy chủ từ xa, xem bên dưới |
| Kilo Code | Có | `kilo.jsonc`: `"NAME": {"enabled": false}` |
| Pi | Có, Pi 1.0.1 trở lên | `.pi/mcp.json`: `"NAME": {"enabled": false}`, xem bên dưới |
| Oh My Pi | Có | `.omp/mcp.json`: `"NAME": {"enabled": false}` che mục người dùng cùng tên |
| Codex | Không | Xem bên dưới |
| Mọi client khác | Không | Chọn một cái là một lỗi; không gì được ghi |

Chỉ công tắc được ghi, ngoại trừ OpenCode. Kilo Code và Pi giữ lệnh hoặc URL từ
mục toàn cục; OMP ngăn mục dự án bị tắt trước khi loại bỏ trùng lặp tên,
vì vậy mục người dùng cùng tên không thể kết nối. Các client khác bị từ chối vì chúng thay thế toàn bộ mục toàn cục
bằng mục dự án, hoặc không có file dự án, vì vậy một công tắc đơn độc sẽ làm hỏng
máy chủ thay vì tắt nó.

Codex bị từ chối vì một lý do khác. Nó hợp nhất `.codex/config.toml` lên
file toàn cục theo từng trường, vì vậy chỉ `enabled = false` sẽ hoạt động trên một máy mà
cấu hình toàn cục định nghĩa máy chủ. Trên một máy mà nó không, mục đã hợp nhất không có
`command` hoặc `url`, và Codex khi đó không tải được toàn bộ cấu hình của nó với
`invalid transport`. `.codex/config.toml` thường được commit, vì vậy công tắc của một thành viên nhóm
có thể ngăn Codex khởi động cho người khác. Thay vào đó tắt máy chủ theo từng máy,
với `enabled = false` trong `~/.codex/config.toml`.

Pi thay thế một mục toàn cục bằng mục dự án cùng tên, nhưng từ Pi 1.0.1
một mục không có `command`, `url` hoặc `type` là một ghi đè thay vào đó: nó chỉ thay đổi
`enabled`, `exposure` và `toolExposure` của máy chủ toàn cục, cái giữ các args, env
và thông tin xác thực của nó. `/mcp` của Pi ghi cùng mục. Pi trước 1.0.1 báo cáo nó là không hợp lệ.
Trên một máy mà cấu hình Pi toàn cục thiếu máy chủ, Pi báo cáo khi khởi động rằng không có
máy chủ để ghi đè, và tải phần còn lại. Công tắc không cần gì từ máy chủ toàn cục,
vì vậy nó cũng hoạt động trong chế độ dự án. Một mục các bản phát hành trước đã ghi với `command` hoặc `url` của máy chủ toàn cục
được ghi lại dưới dạng ghi đè trong lần sync tiếp theo. Dưới
`mcp.projects`, một thư mục gốc cũng có thể thay đổi `exposure` của Pi của một máy chủ toàn cục thông qua cùng
loại mục; xem [Thay đổi exposure của Pi của một máy chủ toàn cục trong một dự án](#override-a-global-server).

### OpenCode và Kilo Code {#opencode-and-kilo-code}

```bash
cd my-project
skillshare mcp add company-docs --disabled --target opencode --target kilocode
skillshare sync mcp
```

```yaml
# .skillshare/config.yaml
mcp:
  servers:
    company-docs:
      disabled: true
      targets: [opencode, kilocode]
```

OpenCode 2 thay thế một máy chủ toàn cục bằng mục dự án cùng tên, và bỏ
một mục không có `type` và `command` hoặc `url` của nó, vì vậy một công tắc đơn độc sẽ để
máy chủ bật. Khi cấu hình toàn cục dưới `mcp.projects` định nghĩa máy chủ, Skillshare
ghi loại và tên file thực thi của nó, hoặc chỉ scheme và máy chủ của URL của nó, bên cạnh
`"enabled": false`. OpenCode 1 đọc cùng mục. Args, env, header, thư mục của file thực thi
và đường dẫn và truy vấn của URL ở ngoài file dự án, cái có thể được commit. Một công tắc đã mang
chúng giữ chúng nếu máy chủ sau đó rời cấu hình toàn cục.

- Nếu bạn bật lại máy chủ trong OpenCode, nó khởi động chỉ với tên file thực thi hoặc nguồn gốc URL
  từ file dự án, vì mục đó thay thế mục toàn cục. Thay vào đó loại bỏ mục
  `disabled` khỏi dự án dưới `mcp.projects`, rồi sync.
- Trong chế độ dự án, hoặc khi cấu hình toàn cục không định nghĩa máy chủ, Skillshare chỉ có thể
  ghi `{"enabled": false}`. OpenCode 1 hợp nhất nó; OpenCode 2 bỏ qua nó, và sync
  nói vậy. Tắt máy chủ trong cấu hình toàn cục của OpenCode ở đó.

### Claude Code {#claude-code}

Claude Code lấy toàn bộ một mục máy chủ từ một phạm vi và không bao giờ hợp nhất các trường, vì vậy một
công tắc trong `.mcp.json` sẽ thay thế máy chủ thay vì tắt nó. Nó giữ
danh sách tắt theo từng dự án riêng của nó trong `~/.claude.json`, cái bảng `/mcp` chỉnh sửa.
Skillshare thêm tên vào thư mục gốc của kho chính sau khi phân giải liên kết tượng trưng và không ghi vào `.mcp.json`. Ngay cả khi chạy trong thư mục con hoặc worktree liên kết, lệnh này vẫn tắt máy chủ cho toàn bộ kho và mọi worktree.

```bash
skillshare mcp add company-docs --disabled --target claude
skillshare sync mcp
```

- Danh sách nằm trên máy của bạn, không trong repo. Mỗi thành viên nhóm chạy
  `skillshare sync mcp` một lần trong bản sao của riêng họ.
- Một tên bạn tự tắt trong `/mcp` không bao giờ bị nhận hoặc loại bỏ.
- Nếu bạn bật lại máy chủ trong `/mcp`, lần sync tiếp theo báo cáo một xung đột.
  Loại bỏ mục khỏi `.skillshare/config.yaml`, hoặc thay thế để tắt nó lại.
- Danh sách được khóa theo đường dẫn của dự án, vì vậy di chuyển dự án cần một lần sync mới.

### Rules {#rules}

- **Một dự án phải trong phạm vi.** Chạy nó bên trong một dự án có
  `.skillshare/config.yaml` (được tạo bởi `skillshare init -p`), truyền `-p`, hoặc đặt
  mục dưới một thư mục gốc dự án trong
  [`mcp.projects`](#manage-several-projects-from-the-global-config). Trong
  `mcp.servers` toàn cục, nơi không dự án nào trong phạm vi, nó bị từ chối.
- **`disabled` đứng một mình.** Mục chỉ nhận `targets`. Thêm `command`, `url`,
  `env`, `headers`, `options`, `piOptions` hoặc `tools` là một lỗi.
- **`targets` có thể bỏ qua.** Mục khi đó theo các target của dự án: trong mỗi
  lần sync nó đến các client dự án dùng có một công tắc theo từng dự án. Dưới
  `mcp.projects`, nơi Skillshare cũng biết máy chủ toàn cục cùng tên đó, nó bị
  thu hẹp thêm đến các client máy chủ đó được ghi đến. Thay đổi các target của dự án sau đó không cần chỉnh sửa
  mục. Liệt kê `targets` để tự quyết định; một client không được hỗ trợ trong danh sách đó là
  một lỗi.
- **Tên phải khớp.** Skillshare không đọc file toàn cục của Agent, vì vậy nó
  không thể kiểm tra rằng một máy chủ với tên này tồn tại ở đó. Một tên không khớp
  gì là vô hại: Agent bỏ qua nó.
- **Để bật lại nó**, loại bỏ mục (`skillshare mcp remove company-docs`)
  và sync. Công tắc bị loại bỏ khỏi file nó đã được ghi vào: file riêng của dự án,
  hoặc `~/.claude.json` cho Claude Code.
- **Một máy chủ Skillshare tự định nghĩa không cần điều này.** Thay vào đó bỏ chọn Agent trên
  máy chủ đó, và lần sync tiếp theo loại bỏ mục của nó.

Trong dashboard, đây là nút **Tắt theo tên**. Trong chế độ dự án nó
nằm bên cạnh tiêu đề **MCP**; trên tab MCP của một dự án, bên cạnh **Thêm MCP**.

## Quản lý nhiều dự án từ cấu hình toàn cục {#manage-several-projects-from-the-global-config}

Nếu một thư mục được liệt kê trong `mcp.projects` bị thiếu, sync cảnh báo với đường dẫn của nó và bỏ qua nó mà không tạo nó. Các dự án khác và các mục toàn cục vẫn sync. Khi thư mục trở lại, sync tiếp tục quản lý các mục của nó.

Chế độ dự án giữ cài đặt MCP của mỗi dự án trong `.skillshare/config.yaml` của dự án đó,
và bạn sync từ bên trong thư mục. Nếu bạn muốn
giữ mọi dự án ở một nơi, hãy liệt kê các thư mục dự án dưới `mcp.projects` trong
cấu hình **toàn cục**. Một `skillshare sync mcp`, chạy từ bất cứ đâu, khi đó ghi các file toàn cục
và file của mọi dự án trong một kế hoạch duy nhất.

```yaml
# ~/.config/skillshare/config.yaml
mcp:
  servers:
    context7:
      command: npx
      args: ["-y", "@upstash/context7-mcp@4.4.1"]
      targets: [claude, opencode]
  projects:
    ~/work/project01:
      targets: [claude, opencode]
      servers:
        context7:                  # off in this project only
          disabled: true
    ~/work/project02:
      servers:
        internal-docs:             # exists in this project only
          url: https://example.com/mcp
          targets: [opencode]
```

Một dự án chỉ liệt kê những gì khác cấu hình toàn cục. Một máy chủ toàn cục như
`context7` không cần mục ở đây: Agent đọc file toàn cục của nó và file của dự án
cùng nhau, vì vậy nó đã tải trong mọi dự án. Một mục `disabled`
[tắt nó trong thư mục đó](#turn-off-a-global-server-in-one-project), cho bất kỳ
client nào được liệt kê ở đó.

Mỗi khóa là một thư mục dự án: một đường dẫn tuyệt đối, hoặc một đường dẫn bắt đầu bằng `~`. Dưới nó là
cùng `targets` và `servers` mà `config.yaml` riêng của dự án đó sẽ giữ dưới
`mcp`, và chúng được ghi vào cùng [file dự án](#native-destinations). Một
dự án không có `targets` kế thừa `mcp.targets` toàn cục.

Bản xem trước đặt tên file khi một máy chủ xuất hiện ở nhiều hơn một nơi:

```text
context7     add          opencode (~/.config/opencode/opencode.json)
context7     add          opencode (~/work/project01/opencode.json)
```

Loại bỏ một dự án khỏi danh sách loại bỏ các mục Skillshare đã ghi ở đó trong
lần sync tiếp theo, tương tự loại bỏ một máy chủ.

### Chia sẻ một máy chủ với các dự án đã chọn {#share-a-server-with-chosen-projects}

Để cho nhiều dự án cùng một máy chủ mà không có một bản sao trong mỗi dự án, định nghĩa nó một lần trong
`mcp.servers` với `global: false` và liệt kê nó dưới `use` trong mỗi dự án
nên tải nó:

```yaml
# ~/.config/skillshare/config.yaml
mcp:
  targets: [claude]
  servers:
    context7:                    # global: loads in every folder
      command: npx
      args: ["-y", "@upstash/context7-mcp@4.4.1"]
    internal-docs:
      global: false              # loads in no project unless a root uses it
      url: https://docs.example.com/mcp
  projects:
    ~/work/project01:
      use: [internal-docs]
      servers:
        local-db:                # this project only
          command: ./scripts/db-mcp
    ~/work/project02:
      use: [internal-docs]
```

Một máy chủ `global: false` không bao giờ được ghi vào file toàn cục của một Agent. Sync ghi nó vào
mỗi thư mục gốc dùng nó, đến `targets` của thư mục gốc đó trừ khi máy chủ đặt tên `targets` riêng của nó.
Chỉnh sửa nó một lần cập nhật mọi thư mục gốc dùng nó trong lần sync tiếp theo. Một máy chủ được chia sẻ
mà không thư mục gốc nào dùng không được ghi ở đâu. Tắt `global` trên một máy chủ đã
toàn cục loại bỏ các mục của Skillshare khỏi các file toàn cục trong lần sync tiếp theo.

Rules:

- Mỗi tên `use` phải là một máy chủ `global: false` trong `mcp.servers`, và có thể xuất hiện một lần.
- Một tên không thể vừa trong `use` của một thư mục gốc vừa trong `servers` riêng của thư mục gốc đó, dưới dạng một máy chủ hoặc
  dưới dạng một mục `disabled`.
- `global` bị từ chối dưới `mcp.projects.<root>.servers`, trong cấu hình riêng của một dự án
  (`-p`), và cùng với `disabled`. Bỏ qua nó, hoặc `global: true`, là mặc định và
  bị bỏ khi cấu hình được lưu.
- `targets` của một máy chủ được chia sẻ không thể đặt tên một
  [tài khoản](#accounts) như `claude-work`, vì mỗi tài khoản đọc cùng các file dự án.
  Đặt tên Agent, như `claude`.
- Loại bỏ một máy chủ được chia sẻ, hoặc đặt nó lại thành toàn cục, loại bỏ tên của nó khỏi mọi
  danh sách `use` trong cùng lần lưu.
- Chỉnh sửa một máy chủ được chia sẻ giữ `global: false` của nó trừ khi chỉnh sửa đặt `global`.

#### Thay đổi một máy chủ được chia sẻ trong một dự án {#override-a-shared-server}

Một thư mục gốc có thể thay đổi một số cài đặt của một máy chủ được chia sẻ nó dùng, dưới `overrides` khóa theo
tên máy chủ. Connection (`command`, `args`, `url`, `headers`, `env`) ở lại của
máy chủ được chia sẻ, vì vậy nó được định nghĩa một lần:

```yaml
mcp:
  targets: [pi]
  servers:
    internal-docs:
      global: false
      url: https://docs.example.com/mcp
      piOptions:
        exposure: codemode
  projects:
    ~/work/project01:
      use: [internal-docs]
    ~/work/project02:
      use: [internal-docs]
      overrides:
        internal-docs:
          piOptions:
            exposure: direct     # project02 only; project01 keeps codemode
```

| Trường | Trong thư mục gốc đó |
|---|---|
| `targets` | Thay thế các target của máy chủ; một danh sách trống giữ máy chủ ngoài thư mục gốc đó |
| `tools` | Thay thế chính sách công cụ của máy chủ |
| `piOptions` | Được hợp nhất vào của máy chủ, theo từng khóa |
| `options` | Được hợp nhất vào của máy chủ, theo từng Agent và khóa |

Máy chủ như thư mục gốc tải nó phải đáp ứng mọi rule ở trên, vì vậy một ghi đè không thể đặt tên một
tài khoản trong `targets` hoặc đặt một exposure Pi không có. Một ghi đè đặt tên một máy chủ
thư mục gốc liệt kê dưới `use`, hoặc một máy chủ toàn cục chỉ cho exposure của Pi, như
[bên dưới](#override-a-global-server). Tắt máy chủ cho thư mục gốc đó, loại bỏ nó, hoặc đặt nó
lại thành toàn cục loại bỏ ghi đè trong cùng lần lưu.

#### Thay đổi exposure của Pi của một máy chủ toàn cục trong một dự án {#override-a-global-server}

Một máy chủ tải trong mọi dự án cũng nhận một ghi đè, nhưng chỉ cho `exposure`
và `toolExposure` của Pi:

```yaml
mcp:
  targets: [pi, claude]
  servers:
    internal-docs:
      url: https://docs.example.com/mcp
      piOptions:
        exposure: codemode       # every project
  projects:
    ~/work/project02:
      overrides:
        internal-docs:
          piOptions:
            exposure: direct     # project02 only
```

Sync ghi `"internal-docs": {"exposure": "direct"}` vào `~/work/project02/.pi/mcp.json`.
Từ Pi 1.0.1, một mục không có `command`, `url` hoặc `type` chỉ thay đổi các trường đó của
máy chủ toàn cục, cái giữ connection và thông tin xác thực của nó. Khi máy chủ có một
[chính sách công cụ](#tool-policy), mục cũng mang `toolExposure`, vì vậy các công cụ được phép
theo exposure của dự án. Các Agent khác thay thế một mục toàn cục bằng mục dự án,
vì vậy chúng không nhận gì, và `targets`, `tools`, `options` và các `piOptions` khác bị từ chối.

Không gì được ghi khi Pi không tải máy chủ, hoặc các target của thư mục gốc để Pi ra ngoài;
kế hoạch sync nói vậy. Một thư mục gốc không thể vừa ghi đè một máy chủ toàn cục vừa tắt nó hoặc
định nghĩa máy chủ riêng cùng tên đó. Tắt máy chủ trong thư mục gốc đó, loại bỏ
máy chủ, hoặc biến nó thành một máy chủ được chia sẻ loại bỏ ghi đè trong cùng lần lưu. Tắt máy chủ
cho dự án đó trong `/mcp` của Pi khiến sync báo cáo một xung đột cho đến khi bạn thay thế
mục, và lần sync tiếp theo đưa lại một exposure đã thay đổi ở đó; để tắt máy chủ
ở đó, hãy tắt nó trong Skillshare, cái loại bỏ ghi đè.

`skillshare mcp list` thêm một hàng `shared` cho mỗi máy chủ được chia sẻ, với các dự án dùng
nó hoặc `not used by any project`. `mcp list --json` có một mảng `shared` cấp cao nhất:

```json
{"shared": [{"name": "internal-docs", "projects": ["~/work/project01", "~/work/project02"]}]}
```

Danh sách tương tác hiển thị các target của các dự án dùng một máy chủ được chia sẻ, và chi tiết của nó
đặt tên các dự án đó. `mcp check` nói khi không dự án nào dùng một máy chủ được chia sẻ.

Phiên bản này không chuyển đổi các bản sao theo từng dự án hiện có thành một máy chủ được chia sẻ, và không
lệnh nào chỉnh sửa `use` hoặc `overrides`. Chỉnh sửa `config.yaml`, hoặc dùng các công tắc và hộp thoại
**Ghi đè** trong [dashboard](#projects-in-the-dashboard). Một máy chủ được chia sẻ qua một neo YAML giữ
bên trong `mcp.projects` vẫn hoạt động, nhưng dashboard và `skillshare mcp add` không
coi các bản sao là liên kết.

### Dự án trong dashboard {#projects-in-the-dashboard}

Trong chế độ toàn cục, dashboard có một trang **Dự án**. Nó liệt kê mọi thư mục dưới
[`projects`](/docs/reference/targets/configuration#projects) và `mcp.projects`, và mỗi
dự án có một tab **MCP**.

![Tab MCP của dự án: các máy chủ toàn cục được bật/tắt theo từng dự án, cộng các máy chủ chỉ của dự án](/img/projects-mcp-tab.png)

- **Thêm dự án** nhận thư mục và các target của nó. Đánh dấu **MCP** để cũng liệt kê thư mục dưới
  `mcp.projects`.
- Tab **MCP** có ba phần. **Bật trong mọi dự án** liệt kê các máy chủ toàn cục
  với một công tắc: tắt một cái lưu một mục `disabled` không có `targets`, vì vậy nó
  theo các target của dự án như mô tả
  [ở trên](#turn-off-a-global-server-in-one-project); bật lại nó loại bỏ
  mục. **MCP chọn tham gia** liệt kê các [máy chủ được chia sẻ](#share-a-server-with-chosen-projects),
  tắt theo mặc định; công tắc của nó thêm hoặc loại bỏ tên trong `use` của dự án.
  **Chỉ trong dự án này** liệt kê các máy chủ chỉ tồn tại trong dự án đó.
- Trên trang MCP, hộp thoại của một máy chủ có **Tải trong**: **Mọi dự án** hoặc **Các dự án
  đã chọn**. Một khi một máy chủ được chia sẻ tồn tại, danh sách tách thành **Toàn cục** và **Chỉ trong các dự án
  đã chọn**, và hàng của một máy chủ được chia sẻ hiển thị **N dự án**. Mở rộng hàng đó,
  hoặc chọn **Các dự án đã chọn** trong hộp thoại, liệt kê các thư mục gốc `mcp.projects` với một dấu đánh dấu
  mỗi cái. **Lưu** thêm hoặc loại bỏ tên trong `use` của mọi thư mục gốc được đánh dấu hoặc bỏ đánh dấu, trong
  một lần lưu. **Thêm thư mục…** thêm một thư mục gốc chưa được liệt kê; nó không có `targets` riêng của
  nó, vì vậy nó dùng `mcp.targets`. Một thư mục gốc định nghĩa máy chủ riêng cùng tên được
  đánh dấu **Có riêng** và tên. Một mũi tên trên mỗi thư mục gốc được liệt kê mở tab **MCP** của dự án đó;
  nó chờ cho đến khi các dấu đánh dấu, và trong hộp thoại các trường khác, được lưu hoặc
  hủy bỏ.
- Một dự án dùng một máy chủ được chia sẻ có thể [ghi đè](#override-a-shared-server) một số cài đặt của nó.
  Trong hàng đã mở rộng trên trang MCP, mỗi dự án dùng máy chủ hiển thị
  ghi đè của nó, hoặc cách Pi dùng các công cụ của nó khi nó kế thừa điều đó, với **Ghi đè** hoặc **Chỉnh sửa
  ghi đè**; tiêu đề hàng đếm các ghi đè. Danh sách dự án trong hộp thoại của máy chủ
  hiển thị tương tự, không có các nút. Trên tab **MCP** của một dự án, một
  máy chủ bị ghi đè được gắn thẻ **Đã ghi đè**, một dòng dưới nó đặt tên những gì dự án
  thay đổi, và một nút bút chì mở cùng hộp thoại. Hộp thoại hiển thị connection dưới dạng
  chỉ đọc và đưa ra các Agent, **Cách Pi dùng các công cụ của MCP này** (chỉ Pi đọc nó; biểu tượng thông tin của nó nói
  vậy) và chính sách công cụ, mỗi cái
  theo trang MCP cho đến khi bạn chọn một giá trị; **Đặt lại về mặc định** xóa một cái. Lưu
  thay thế ghi đè của thư mục gốc và giữ các cài đặt hộp thoại không hiển thị, chẳng hạn
  các `piOptions` hoặc `options` khác. Các công cụ bị khóa khi máy chủ được chia sẻ đặt `toolExposure` của Pi,
  vì Pi từ chối một chính sách công cụ bên cạnh nó.
- Một máy chủ toàn cục Pi tải trong dự án nhận cùng nút bút chì trên tab **MCP** của
  dự án, cho một [ghi đè exposure của Pi](#override-a-global-server).
  Hộp thoại của nó chỉ đưa ra **Cách Pi dùng các công cụ của MCP này**. Trên trang MCP, hàng của máy chủ đếm các
  ghi đè này và liệt kê mỗi dự án với những gì nó thay đổi, liên kết đến tab **MCP** của dự án đó.
- Một máy chủ tắt hiển thị logo của các Agent nó tắt trong đó. Một máy chủ bật hiển thị
  các Agent nó tải trong đó, và không cái nào khi một máy chủ dự án cùng tên thay thế nó. Khi một trong
  các Agent của dự án không có công tắc theo từng dự án, hàng nói rằng máy chủ vẫn tải
  ở đó. Một mục liệt kê `targets` riêng của nó, cái khác của dự án, nhận
  **Khớp với dự án**: nó lưu mục lại không có `targets`.
- Danh sách **Agent** của tab, ở bên phải, hiển thị các Agent của dự án, những cái các máy chủ riêng của nó
  đến, và bất kỳ Agent nào khác mà file của nó đã ở trong dự án, với tên file
  và **Sao chép đường dẫn**.
  **Xem file**, **Mở thư mục** và **Mở trong trình chỉnh sửa** hoạt động như trên trang MCP.
- **Sync MCP** trong hộp Sync của tab ghi toàn bộ kế hoạch MCP, và nói bao nhiêu
  thay đổi của nó nằm ngoài dự án này. **Sync dự án**, ở đầu trang dự án,
  chỉ ghi skill, agent, extras và MCP của dự án này.
- **Target mặc định**, ở cuối trang MCP, chỉnh sửa `mcp.targets`.
- Khi các file Agent riêng của dự án chứa các máy chủ Skillshare không quản lý, tab
  nói vậy phía trên các danh sách, với **Nhập**. Xem [bên dưới](#unmanaged-servers).

Lưu chỉ ghi lại dự án bạn đã thay đổi. Các dự án khác giữ YAML của chúng như đã viết,
bao gồm neo và alias, và một thư mục viết dưới dạng `~/work/app` giữ `~` của nó. Như
mọi nơi trên trang này, lưu chỉ thay đổi `config.yaml`; Sync ghi các file.

Giới hạn:

- `mcp.projects` chỉ được đọc từ cấu hình toàn cục. Một cấu hình dự án chứa
  nó bị từ chối.
- Không lệnh nào chỉnh sửa nó: `skillshare mcp add` quản lý `mcp.servers` và để
  `mcp.projects`, bao gồm `use`, như đã viết. Chỉnh sửa nó trong `config.yaml`, hoặc trong
  [dashboard](#projects-in-the-dashboard).
- Một mục `disabled` cho Claude Code được ghi vào `~/.claude.json`, cùng file
  các máy chủ toàn cục đến, vì đó là nơi Claude Code giữ danh sách tắt theo từng dự án của nó.
  Các máy chủ chính chúng được để nguyên.
- Nếu một thư mục cũng có `.skillshare/config.yaml` riêng quản lý cùng mục, kế hoạch
  báo cáo một xung đột thay vì ghi đè nó.

## Kiểm tra máy chủ trước khi một Agent khởi động chúng {#check-servers-before-an-agent-starts-them}

```bash
skillshare mcp check
skillshare mcp check docs github --json
skillshare mcp check --no-dns
```

`mcp check` trả lời "máy chủ này có hoạt động như đã sync không?" cho mọi máy chủ trong
source, hoặc chỉ những máy chủ được đặt tên. Trong cấu hình toàn cục, nó cũng kiểm tra các máy chủ của
mọi thư mục gốc dưới [`mcp.projects`](#manage-several-projects-from-the-global-config),
với các rules và trạng thái sync của mỗi Agent được đọc cho thư mục gốc đó. Nó chỉ đọc: nó không bao giờ khởi động một máy chủ, gửi một
yêu cầu HTTP, chạy một lệnh hoặc ghi một file, trừ khi bạn thêm [`--live`](#probe-servers-live).

| Kiểm tra | Mức |
|---|---|
| Một biến `fromEnv` trong `env`, `headers` hoặc `bearerToken` chưa đặt hoặc trống | error |
| `command` của một máy chủ cục bộ không được tìm thấy trên `PATH` (`~/` ở đầu được mở rộng). Đường dẫn tương đối của máy chủ dự án, như `./scripts/db-mcp`, được tìm trong thư mục dự án của nó; của máy chủ được chia sẻ thì trong từng dự án nó được ghi vào. Thư mục dự án bị thiếu được bỏ qua | error |
| Sync ghi nguyên văn `command` bắt đầu bằng `~/` nên Claude Code không thể chạy lệnh. Hãy dùng đường dẫn tuyệt đối hoặc tên lệnh trong `PATH` | error với Claude Code, warning với các Agent khác |
| Một máy chủ cục bộ chạy `npx`, `uvx`, `pipx run`, `docker run` hoặc `podman run` trên một gói không có phiên bản chính xác (không có, `latest`, một dist-tag như `next`, một khoảng như `^1.2`, hoặc một ký tự đại diện `==1.*`), bao gồm mỗi `--package` của npx và `--with` của uvx, hoặc trên một hình ảnh không có thẻ hoặc `latest` | warning |
| Hình ảnh của một máy chủ cục bộ có một thẻ nhưng không có digest `@sha256:`, vì vậy thẻ có thể di chuyển | info |
| Máy chủ của một máy chủ từ xa không phân giải qua DNS (giới hạn 3 giây; bỏ qua với `--no-dns`) | warning |
| Rule của một Agent từ chối máy chủ, chẳng hạn một tên Claude Code dành riêng | error |
| Mục của một Agent xung đột với source, như trong `sync mcp --dry-run` | error |
| Mục của một Agent chưa được ghi hoặc chưa được cập nhật | warning |
| Máy chủ có `targets: []` và chỉ được giữ trong Skillshare | info |
| Máy chủ được chia sẻ (`global: false`) và không dự án nào liệt kê nó dưới `use` | info |
| Một Agent đã chọn không thể chứa một phần [chính sách công cụ](#tool-policy) của máy chủ | warning |

Các giá trị biến không bao giờ được in. Lệnh thoát với 1 khi bất kỳ lỗi nào được tìm thấy
và 0 nếu không; cảnh báo không bao giờ làm nó thất bại. Một tên máy chủ không xác định là một lỗi
liệt kê các tên đã biết. Một tên chọn mọi máy chủ cùng tên đó, toàn cục và trong
mỗi dự án, và các tên đã biết bao gồm các máy chủ dự án.

Trong terminal, tiêu đề của một máy chủ dự án đặt tên dự án của nó:

```text
✓ docs
  · claude: in sync
✗ docs  (project ~/work/app)
  ✗ command no-such-mcp-binary was not found on PATH
  ! claude: not synced yet; run skillshare sync mcp
```

Với `--json`, báo cáo có hình dạng này:

```json
{
  "servers": [
    {
      "name": "docs",
      "ok": false,
      "findings": [
        { "level": "error", "check": "env", "target": "", "message": "bearerToken reads DOCS_TOKEN, which is not set", "subject": "DOCS_TOKEN" },
        { "level": "warning", "check": "sync", "target": "claude", "message": "not synced yet; run skillshare sync mcp" }
      ]
    },
    {
      "name": "docs",
      "project": "/home/me/work/app",
      "ok": true,
      "findings": [
        { "level": "info", "check": "sync", "target": "claude", "message": "in sync" }
      ]
    }
  ],
  "summary": { "errors": 1, "warnings": 1 }
}
```

`check` là một trong `env`, `command`, `pin`, `url`, `dns`, `client-rule`, `sync`, `targets`,
`tools`, `tool-change` hoặc `live`.
`target` đặt tên Agent hoặc tài khoản, và trống khi phát hiện là về
chính máy chủ.
Phát hiện về lệnh bắt đầu bằng `~/` không có `subject`.
`subject` đặt tên biến, lệnh, gói, hình ảnh hoặc máy chủ cho các phát hiện `env`, `command`,
`pin` và `dns`, tên một máy chủ báo cáo cho một lần thăm dò `live` thành công, và
URL siêu dữ liệu tài nguyên của một cảnh báo đăng nhập `live`; nó bị bỏ qua nếu không.
`project` là thư mục gốc `mcp.projects` của máy chủ dưới dạng một đường dẫn tuyệt đối (`~` ở đầu được
mở rộng), và bị bỏ qua cho một máy chủ toàn cục. `summary` đếm mọi máy chủ trong
báo cáo, bao gồm các máy chủ dự án.

Trong dashboard, nút **Kiểm tra** trong hộp Sync của trang MCP chạy cùng kiểm tra.
Nó xuất hiện một khi có các máy chủ để kiểm tra, chỉ chạy khi được nhấp, hiển thị một tóm tắt
phía trên danh sách máy chủ và mỗi lỗi hoặc cảnh báo dưới máy chủ của nó, và không giữ gì
sau khi trang tải lại. Trang MCP liệt kê các máy chủ toàn cục và được chia sẻ, vì vậy tóm tắt và các hàng của nó
bỏ qua các máy chủ chỉ của dự án, ngay cả một máy chủ chia sẻ tên của một máy chủ toàn cục. Tab MCP của một dự án
có **Kiểm tra** riêng trong hộp Sync của nó, cái báo cáo các máy chủ riêng của dự án đó. Các biến được đọc từ
terminal đã khởi động `skillshare ui`.

### Thăm dò máy chủ trực tiếp {#probe-servers-live}

```bash
skillshare mcp check --live
skillshare mcp check docs --live --timeout 30s --json
```

`--live` chạy các kiểm tra tĩnh trước, rồi liên hệ mỗi máy chủ đã chọn không có
lỗi. Một máy chủ có lỗi, hoặc một mục bị tắt, không được liên hệ; một phát hiện `info`
nói lý do.

- **Máy chủ cục bộ (stdio).** Skillshare khởi động `command` với `args` trong môi trường hiện tại của bạn,
  cộng `env` của máy chủ với mỗi giá trị `fromEnv` được đọc từ shell của bạn.
  Một máy chủ dự án khởi động trong thư mục dự án của nó, một máy chủ toàn cục trong thư mục hiện tại.
  Điều này chạy mã của máy chủ trên máy của bạn như một Agent sẽ, vì vậy chỉ dùng
  `--live` cho các máy chủ bạn tin tưởng. Skillshare gửi `server/discover`. Một máy chủ
  trả lời với một lỗi không phải lỗi giao thức MCP, hoặc không trả lời trong
  một phần ba thời gian chờ, được coi là cũ hơn MCP 2026-07-28 và nhận
  bắt tay `initialize` thay vào đó. Một máy chủ thoát mà không trả lời gì được
  khởi động một lần nữa, lần này với `initialize` là yêu cầu đầu tiên, vì một số máy chủ cũ hơn
  dừng khi một yêu cầu khác đến trước. Nếu lần khởi động thứ hai đó không trả lời kịp
  thời gian hoặc không biết `initialize`, kiểm tra báo cáo lần thoát đầu tiên. Skillshare sau đó gọi `tools/list` để
  đếm các công cụ và dừng máy chủ: nó đóng stdin, rồi gửi SIGTERM rồi
  SIGKILL đến nhóm tiến trình của máy chủ. Trên Windows nó chấm dứt tiến trình.
- **Máy chủ từ xa (HTTP dạng Streamable).** Skillshare POST `server/discover` với
  `headers` và `bearerToken` của máy chủ, và đọc một phản hồi JSON hoặc SSE. Một `400`,
  `404` hoặc `405` không có lỗi MCP quay về `initialize`. Một `401` là một cảnh báo,
  "sign-in required", với URL siêu dữ liệu tài nguyên từ header
  `WWW-Authenticate`. Skillshare không bao giờ đăng nhập hoặc khởi động OAuth.

Mỗi máy chủ có một giới hạn thời gian cho toàn bộ lần thăm dò của nó: 10 giây, hoặc `--timeout` (chẳng hạn
`30s` hoặc `1m`). Tối đa bốn máy chủ được thăm dò cùng lúc. `--timeout` không có `--live` là
một lỗi.

| Kết quả | Mức |
|---|---|
| Máy chủ đã trả lời: tên và phiên bản của nó, phiên bản giao thức, số công cụ và token ước tính của chúng | info |
| Một máy chủ từ xa cần đăng nhập (HTTP 401) | warning |
| Lệnh không thể khởi động, thoát sớm, hoặc không trả lời kịp thời gian | error |
| Một lỗi giao thức, một phiên bản giao thức không được hỗ trợ, một danh sách công cụ lặp lại một con trỏ trang hoặc vẫn đang phân trang khi giới hạn thời gian hết, hoặc bất kỳ trạng thái HTTP nào khác | error |
| Lần thăm dò thành công đầu tiên của một máy chủ: các định nghĩa công cụ của nó được ghim | info |
| Mô tả hoặc schema đầu vào của một công cụ khác với ghim, hoặc máy chủ liệt kê một công cụ chưa được ghim | warning |
| Một công cụ đã ghim không còn được liệt kê | info |

Khi một máy chủ cục bộ thất bại, thông báo kết thúc với tối đa năm dòng stderr của nó. Các
giá trị của `env`, `headers` và `bearerToken` bị loại bỏ khỏi mọi thông báo; các giá trị
ngắn hơn bốn ký tự được để nguyên. Các giá trị được truyền như đã viết:
Skillshare không bao giờ chạy một giá trị `!command` của Pi và không đọc `piOptions`. Mã thoát
theo cùng rule, 1 khi bất kỳ lỗi nào được tìm thấy. `--live` không ghi file cấu hình
và không có mục nhật ký thao tác; nó chỉ giữ các [ghim công cụ](#pin-tool-definitions) và các
[số lượng token công cụ](#count-tool-tokens) trong thư mục trạng thái.

Với `--json`, một máy chủ đã trả lời cũng nhận một đối tượng `live`:

```json
{
  "name": "docs",
  "ok": true,
  "findings": [
    { "level": "info", "check": "live", "target": "", "message": "responds: docs-server 1.4.0, protocol 2026-07-28, 12 tool(s), ~4810 tokens", "subject": "docs-server" }
  ],
  "live": { "protocolVersion": "2026-07-28", "serverInfo": { "name": "docs-server", "version": "1.4.0" }, "tools": 12, "toolTokens": 4810 }
}
```

`serverInfo` là những gì máy chủ nói về chính nó; không gì xác minh nó. `live` bị
bỏ qua khi máy chủ không được thăm dò hoặc lần thăm dò thất bại.

Nút **Kiểm tra** của dashboard chỉ chạy kiểm tra tĩnh. Dashboard thăm dò một
máy chủ ở một nơi: **Tải công cụ** trong [phần Công cụ](#tool-policy-dashboard) của hộp thoại máy chủ, cái khởi động máy chủ một lần, như các trường của hộp thoại
mô tả nó, để liệt kê các công cụ của nó. Với `--json`, `live` cũng chứa `toolNames`, các tên `tools/list` trả về, và `toolTokens`, token ước tính của tên, mô tả và schema đầu vào của mọi công cụ (xem [Đếm token công cụ](#count-tool-tokens)).

### Đếm token công cụ {#count-tool-tokens}

Một Agent tải tên, mô tả và schema đầu vào của mọi công cụ vào ngữ cảnh của mô hình trước khi nó gọi bất kỳ công cụ nào. `--live` ước tính chi phí đó cho mỗi máy chủ với cùng bộ ước tính như [`analyze`](/docs/reference/commands/analyze): khoảng 4 ký tự ASCII, hoặc một ký tự rộng, mỗi token. Dòng thông tin hiển thị nó (`~4810 tokens`), và `--json` có nó dưới dạng `live.toolTokens`. Sau báo cáo, đầu ra văn bản cũng cộng những gì mỗi target MCP tải, với cùng tóm tắt và cảnh báo ngân sách như [`analyze`](/docs/reference/commands/analyze#mcp-tool-definitions).

Mỗi lần thăm dò thành công lưu số lượng công cụ, token và thời gian kiểm tra của nó theo phạm vi và tên máy chủ trong `mcp/tool-costs.json` trong thư mục trạng thái, bên cạnh `tool-pins.json`. Nó là một bộ đệm mà lần kiểm tra trực tiếp tiếp theo ghi lại, và một file không đọc được được coi là trống. [`analyze`](/docs/reference/commands/analyze#mcp-tool-definitions), `sync` và trang **Ngữ cảnh** của dashboard cộng các số lượng này theo từng target MCP và cảnh báo trên [`context_budget.warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget); chúng không khởi động máy chủ nào. Một máy chủ không lần kiểm tra trực tiếp nào đã đếm được hiển thị là chưa đếm. Không có `--live`, các số lượng không được đọc cũng không được ghi bởi `mcp check`. Một máy chủ bạn chỉnh sửa giữ số lượng của nó dưới cùng tên cho đến lần kiểm tra trực tiếp tiếp theo.

### Ghim các định nghĩa công cụ {#pin-tool-definitions}

Một máy chủ có thể thay đổi những gì một công cụ nói hoặc chấp nhận sau khi bạn đã xem xét nó, cái một Agent
sau đó theo mà không hỏi. `--live` do đó ghim mỗi công cụ lần đầu tiên một máy chủ
trả lời, và so sánh mọi lần thăm dò sau với ghim.

- **Những gì được ghim.** Một hàm băm SHA-256 cho mỗi công cụ trên `name`, `description` và
  `inputSchema` của nó, được tính từ JSON chuẩn: thứ tự khóa và khoảng trắng không quan trọng.
  Các hàm băm được lưu theo phạm vi (toàn cục, thư mục gốc `mcp.projects`, hoặc dự án mà
  `-p` chọn) và tên máy chủ trong `mcp/tool-pins.json` trong thư mục trạng thái Skillshare,
  bên cạnh `state.json`. Không văn bản mô tả hoặc schema nào được lưu.
- **Lần thăm dò đầu tiên.** Đường cơ sở được ghi lại và một phát hiện `info` với kiểm tra `tool-change`
  nói vậy. Không cảnh báo.
- **Các lần thăm dò sau.** Một công cụ mà mô tả hoặc schema đầu vào của nó đã thay đổi, và một công cụ
  mới từ ghim, mỗi cái nhận một `warning` tên `tool-change` liệt kê các tên công cụ. Một
  công cụ không còn được liệt kê là một `info`. Đường cơ sở ở lại như cũ, vì vậy cùng
  cảnh báo xuất hiện cho đến khi bạn chấp nhận nó. Cảnh báo không làm mã thoát thành 1.
- **Chấp nhận.** Xem xét các công cụ, rồi chạy `skillshare mcp check docs --live --accept-tools`.
  Mọi máy chủ đã chọn đã được thăm dò ghi lại những gì nó liệt kê bây giờ làm đường cơ sở của nó, và
  một phát hiện `info` liệt kê các công cụ đã thay đổi, được thêm hoặc loại bỏ. `--accept-tools`
  không có `--live` là một lỗi. Mỗi lần chấp nhận được ghi trong nhật ký thao tác
  (`skillshare log`) với các máy chủ nó đã chấp nhận. Một tên chọn máy chủ đó toàn cục và trong mỗi
  thư mục gốc `mcp.projects`, và mỗi cái trong chúng được chấp nhận, vì vậy hãy xem xét mọi cái báo cáo liệt kê.
  Một `tool-pins.json` không đọc được (hoặc một cái một phiên bản mới hơn đã ghi) là một cảnh báo trên mỗi máy chủ được thăm dò
  và không bao giờ được ghi lại, ngay cả bởi `--accept-tools`, vì nó có thể chứa ghim của các máy chủ khác:
  di chuyển nó đi để ghim lại.

Không có `--live`, các ghim không được đọc cũng không được ghi. Một máy chủ bạn chỉnh sửa (một lệnh khác,
một URL khác), hoặc loại bỏ và thêm lại, giữ các ghim của nó dưới cùng tên:
chấp nhận các định nghĩa mới một lần nếu các công cụ của nó khác một cách hợp lệ.
`GET /api/mcp/check?live=1` (endpoint phía sau nút **Kiểm tra** của dashboard, cái
không gửi `live`) cũng ghim, so sánh và lưu các số lượng token công cụ, nhưng không thể chấp nhận. Nút
**Kiểm tra trực tiếp** trên trang **Ngữ cảnh** của dashboard gọi nó.

## Ngừng quản lý một máy chủ {#stop-managing-a-server}

```bash
skillshare mcp remove docs --keep-files
```

Điều này loại bỏ `docs` khỏi source và quên các mục Agent nào Skillshare đã ghi
cho nó. Không file Agent nào thay đổi. Từ đó các mục đó là của bạn: sync không
loại bỏ cũng không cập nhật chúng. `--keep-files` không thể kết hợp với `--sync`. Trình hướng dẫn loại bỏ trong
terminal đưa ra nó dưới dạng **Ngừng quản lý**, và hộp thoại loại bỏ của dashboard cũng vậy, trên trang MCP và trong tab **MCP** của một dự án.

Chỉ phạm vi bạn loại bỏ nó khỏi thay đổi. Ngừng một máy chủ toàn cục để máy chủ của một dự án
cùng tên được quản lý, và ngược lại. Để quản lý một mục lại,
hãy nhập nó.

## Các máy chủ của plugin đã giải nén {#unpacked-plugin-servers}

Một máy chủ được [plugin đã giải nén](../commands/plugin.md#unpack-ownership) sở hữu không thể bị gỡ bằng `mcp remove` khi bundle của nó còn được khai báo trong `bundles:`, vì lần `skillshare plugin update` kế tiếp sẽ ghi nó trở lại. `--force` không ghi đè điều này, và hộp thoại gỡ của dashboard cũng từ chối như vậy. Lệnh sẽ thất bại với:

```text
MCP server "docs" comes from unpacked plugin bundle "demo" and cannot be removed; deselect it from the bundle with: skillshare plugin unpack <source> --name demo --skills <the skills to keep> --mcp <the servers to keep>
```

Để loại bỏ máy chủ, hãy thay đổi lựa chọn của bundle bằng `plugin unpack` (hoặc `plugin remove` để bỏ cả bundle). Một máy chủ không bundle nào sở hữu vẫn được gỡ như trước.

## Các máy chủ Skillshare không quản lý {#unmanaged-servers}

Dashboard đọc các file cấu hình Agent của phạm vi hiện tại, và của mọi thư mục
dưới `mcp.projects`, cho các máy chủ source này không định nghĩa và không cấu hình Skillshare
nào quản lý. Khi nó tìm thấy một số, một ghi chú phía trên danh sách máy chủ nói bao nhiêu
và trong các Agent nào. **Nhập** mở import với Agent đầu tiên trong số đó
được chọn. Tab **MCP** của một dự án hiển thị cùng ghi chú cho các file riêng của dự án đó;
import của nó đọc file của dự án và lưu các máy chủ vào dự án đó. Các mục
không có gì để kết nối, chẳng hạn các tiện ích mở rộng tích hợp sẵn của Goose, không được đếm.

### Tiếp quản một mục một Agent đã có {#take-over-an-entry-an-agent-already-has}

Khi bạn thêm một máy chủ dưới một tên một file Agent đã dùng, sync không
ghi đè mục đó. Kế hoạch báo cáo một xung đột, `existing entry is not managed`,
và không ghi file nào cho đến khi bạn chọn cho mục đó:

- Nhập nó từ Agent đó: `skillshare mcp import NAME --from CLIENT`, hoặc nút
  **Nhập từ** của xung đột trong dashboard, chẳng hạn **Nhập từ Cursor**.
  Một mục khớp với source được nhận như nó là. Đối với một xung đột trong một thư mục dưới
  `mcp.projects`, nút đọc file của thư mục đó và nhập vào dự án đó.
- Thay thế nó bằng định nghĩa source: **Thay thế bằng source** trong dashboard, hoặc
  `--replace` khi import. Nút dashboard thay thế mục xung đột của mọi Agent
  của máy chủ đó cùng lúc. Từ terminal, đặt tên Agent và máy chủ để thay thế:
  `skillshare sync mcp --replace-entry cursor:docs`. Một cờ bao gồm mục của máy chủ đó
  trong file toàn cục của Agent và trong mọi thư mục `mcp.projects` nơi nó
  xung đột. Lặp lại cờ cho nhiều mục hơn; bất kỳ xung đột nào khác vẫn chặn
  sync, và `--dry-run` xem trước kết quả.

Nếu các Agent chứa các phiên bản khác nhau của máy chủ, hãy nhập phiên bản bạn muốn trước. Import
nhận mục của Agent đó ngay cả trong khi những cái khác vẫn xung đột; thay thế những cái đó tiếp theo.

## Xem các máy chủ trong DeepSeek Harness {#deepseek-harness}

Skillshare không ghi máy chủ MCP vào DeepSeek Harness, nhưng dashboard có thể hiển thị những
máy chủ mà các file của chính nó định nghĩa, để bạn kiểm tra một tên trước khi thêm lại. Trên
trang MCP ở chế độ toàn cục, chọn **DeepSeek Harness** trong danh sách **Agents**. Dòng này chỉ
xuất hiện khi có nội dung để hiển thị.

Hộp thoại liệt kê tên và transport của từng máy chủ theo profile. Nó đọc
`~/.dsh/profiles/<name>/cordis.patch.yml` của từng profile, và `~/.dsh/cordis.patch.yml`, file
dùng chung cho mọi profile và được ưu tiên hơn. `DSH_HOME` thay thế `~/.dsh`.

- **Đã tắt** là máy chủ bị file của chính nó tắt. **Bị cài đặt chung tắt** là máy chủ của một
  profile bị file dùng chung tắt hoặc gỡ bỏ.
- **Không rõ có đang bật không** nghĩa là công tắc là một biểu thức chỉ DeepSeek Harness tính được.
- File sai định dạng, hoặc file bạn không có quyền đọc, được nêu tên thay cho các máy chủ của nó.

Danh sách này không bao giờ đầy đủ: các máy chủ do bundle hoặc plugin thêm vào không có trong
những file này. Không thấy một tên không có nghĩa là DeepSeek Harness thiếu máy chủ đó. Skillshare
chỉ đọc các file. Nó không chạy DeepSeek Harness, và không hiển thị lệnh, URL, header hay thông
tin xác thực.

## Phục vụ skill qua MCP {#serve-skills-over-mcp}

```bash
skillshare mcp serve                                  # stdio, every enabled skill
skillshare mcp serve --target claude                  # only the skills the claude target selects
SKILLSHARE_MCP_TOKEN=change-me skillshare mcp serve --http 0.0.0.0:8765 \
  --tls-cert cert.pem --tls-key key.pem               # HTTPS for other machines
```

`mcp serve` là một máy chủ MCP, chỉ đọc trừ khi bạn [bật chỉnh sửa](#edit-skills-over-mcp), cho một Agent không thể đến thư mục
các skill của bạn sync đến, chẳng hạn một Agent trên một VM dùng một lần hoặc phía sau một gateway MCP. Nó
triển khai [tiện ích mở rộng Skills](https://modelcontextprotocol.io/seps/2640-skills-extension)
(`io.modelcontextprotocol/skills`, SEP-2640): `skills/list`, `skills/get`,
`resources/list`, `resources/read` và `resources/directory/read`. Mỗi skill là một mục mà URI của nó theo đường dẫn source của nó, chẳng hạn
`skill://_team/tools/pdf/SKILL.md`, với frontmatter đầy đủ của nó và mọi file với một
digest `sha256` và kích thước. Các Agent trên máy riêng của bạn đã nhận skill thông qua
`sync`; kết nối chúng với `mcp serve` nữa hiển thị mỗi skill hai lần.

Skill ở thư mục gốc của repo được theo dõi là ngoại lệ. Vì tên skill không được bắt đầu bằng `_` như tên thư mục repo, URI có thêm tên skill, ví dụ `skill://_rodboev-pr/pr/SKILL.md`. Các skill con giữ đường dẫn gốc. Nếu `pr/` cũng chứa một skill, skill con giữ URI này và skill ở thư mục gốc bị bỏ qua.

`resources/list` liệt kê các file `SKILL.md` được phục vụ với tên và
mô tả frontmatter của chúng. Với `directoryRead: true`, client có thể duyệt một thư mục gốc skill như
`skill://_team/tools/pdf` hoặc bất kỳ thư mục con nào của nó thông qua
`resources/directory/read` (`uri`, `cursor` tùy chọn). Nó trả về các con trực tiếp trong
`resources`, bao gồm các thư mục trống với loại MIME `inode/directory`.
URI thư mục không có dấu gạch chéo cuối; một file hoặc thư mục không xác định trả về `-32602`.
Cả hai danh sách dùng thứ tự URI và tối đa 100 tài nguyên mỗi trang; truyền `nextCursor`
dưới dạng `cursor` để tiếp tục. Chúng dùng cùng các rules lựa chọn và làm mới như skill.

Hầu hết các Agent chưa hỗ trợ tiện ích mở rộng Skills (xem bên dưới), vì vậy máy chủ cũng đưa ra
hai công cụ: `list_skills` liệt kê tên, mô tả và URI (`query` thu hẹp kết quả, `group` lọc theo nhóm hoặc tiền tố URI `skill://`,
`limit` và `offset` phân trang kèm tổng số kết quả khớp, mặc định tối đa 200 mục mỗi trang), và `read_skill` đọc một `SKILL.md` hoặc một file khác của một skill,
và đối với một `SKILL.md` liệt kê các file khác của skill. Bất kỳ Agent nào dùng công cụ MCP đều có thể đọc
skill theo cách này, bao gồm thông qua một gateway truyền các công cụ đi. Một client khai báo
tiện ích mở rộng Skills tải skill gốc và không được đưa ra hai công cụ này, vì vậy nó không
thấy mỗi skill hai lần. Claude Code (v2.1.332) chỉ khai báo tiện ích mở rộng khi nó hỏi
danh sách skill, vì vậy nó tải skill gốc nhưng vẫn được đưa ra cả hai công cụ. Cả hai công cụ được đánh dấu `readOnlyHint`, vì vậy một client hoặc gateway
hỏi trước các công cụ thay đổi dữ liệu gọi chúng mà không hỏi. Nội dung đọc thông qua một công cụ
là văn bản thông thường đối với Agent: phê duyệt skill riêng của nó không áp dụng.

- **Lựa chọn.** Không có `--target`, mọi skill đã bật được phục vụ. `--target NAME`
  áp dụng các bộ lọc `include`/`exclude` của target đó và `targets` frontmatter, bất kể
  chế độ sync của nó; skill luôn đến từ source. Một target với skill đã tắt là
  một lỗi.
- **Skill bị bỏ qua.** Một skill bị bỏ qua, với một cảnh báo trên stderr, khi `SKILL.md` của nó
  là một liên kết hoặc không bắt đầu với frontmatter của nó, khi `name` của nó vi phạm các rules đặt tên Agent Skills
  hoặc khác tên thư mục của nó (ví dụ sau `install --name`, trừ trường hợp repo được theo dõi nêu trên), khi
  mô tả của nó bị thiếu hoặc trên 1.024 ký tự hoặc `compatibility` của nó trống hoặc trên 500,
  khi nó có hơn 512 file
  hoặc 16 MiB, hoặc khi nó chứa một skill lồng nhau không được phục vụ.
  `skillshare mcp serve --check` liệt kê các skill đó và lý do của chúng, với cùng
  các cờ lựa chọn, và thoát mà không phục vụ.
- **Thay đổi.** Source được đọc lại tối đa mỗi 5 giây, vì vậy `install`,
  `update`, `enable` và `disable` xuất hiện mà không cần khởi động lại. Kết quả mang
  `ttlMs: 5000`.
- **Phạm vi.** Toàn cục theo mặc định, bất kể máy chủ được khởi động ở đâu. `-p` phục vụ dự án
  trong thư mục hiện tại.
- **Vận chuyển.** stdio theo mặc định, cho một gateway hoặc Agent khởi động lệnh.
  `--http ADDR` phục vụ HTTP dạng Streamable. Một địa chỉ không phải loopback yêu cầu
  `SKILLSHARE_MCP_TOKEN` và, theo mặc định, HTTPS thông qua `--tls-cert` và `--tls-key`.
  Đối với một mạng riêng đáng tin cậy, `--http-allow-insecure` rõ ràng cho phép
  HTTP thường và in một cảnh báo khởi động. Token vẫn bắt buộc ngoài loopback.
  Khi token được đặt, mọi yêu cầu phải
  gửi `Authorization: Bearer <token>`. Để dùng một proxy TLS thay vào đó, liên kết một địa chỉ
  loopback như `127.0.0.1:8765` và để proxy chấm dứt TLS. Không có token,
  máy chủ đó chỉ trả lời các yêu cầu mà `Host` của chúng là một địa chỉ loopback, vì vậy hãy đặt token
  hoặc để proxy gửi một `Host` như vậy.
- **An toàn.** Chỉ các file trong manifest của một skill mới có thể được đọc, và các lần đọc ở bên trong
  thư mục skill. Liên kết và `.git` không được liệt kê cũng không được phục vụ. Không gì được thực thi,
  và không gì được ghi trừ khi chỉnh sửa bật. Với `--http`, các yêu cầu trình duyệt cross-origin đến endpoint MCP bị từ chối; chỉ mục Executor chỉ trả lời các lần đọc, cái một trang trên một nguồn khác không thể thấy.

Đối với một máy chủ và gateway MCP trong các container riêng biệt trên một mạng Docker riêng đáng tin cậy,
không có trình chấm dứt TLS giữa chúng:

```bash
# Set SKILLSHARE_MCP_TOKEN in the server environment and the gateway's bearer config.
skillshare mcp serve --http 0.0.0.0:8765 --http-allow-insecure
```

Điều này gửi token dưới dạng văn bản thường. Chỉ dùng nó khi mạng đáng tin cậy;
các mạng công cộng hoặc không đáng tin cậy nên dùng TLS. Mặc định vẫn từ chối HTTP thường
ngoài loopback. Việc chọn tham gia không thay đổi hành vi loopback hoặc HTTPS.

Để kết nối một Agent, thêm máy chủ như bất kỳ máy chủ nào khác và sync nó. Trên máy
chạy Agent:

```bash
skillshare mcp add skillshare --target codex --sync -- skillshare mcp serve --target codex
```

Trong dashboard, **Thêm MCP** → **Skillshare** xây dựng cùng lệnh (với `-p` trong
chế độ dự án) từ một lựa chọn skill; đánh dấu Agent, lưu và sync. Chỉnh sửa máy chủ đó
mở cùng tab.

Đối với một Agent trên một máy khác, chạy `mcp serve --http` với một chứng chỉ nơi
các skill ở và trỏ một máy chủ từ xa đến nó. Giữ token trong một biến môi trường:

```yaml
mcp:
  servers:
    skillshare:
      url: https://skills-host:8765/
      bearerToken: { fromEnv: SKILLSHARE_MCP_TOKEN }
      targets: [codex]
```

Tải skill gốc cần tiện ích mở rộng Skills. Claude Code hỗ trợ nó trong bản beta công khai
từ v2.1.331, trong các phiên tương tác nhưng không phải `claude -p`. Nó bật cho các gói Pro, Max và Ultra
đã đăng nhập bằng `/login`, tắt cho Team và Enterprise cho đến khi tổ chức bật nó,
và vẫn đang triển khai cho khóa API và đăng nhập Console; xem
[các yêu cầu](https://code.claude.com/docs/en/mcp#use-skills-from-mcp-servers) của Claude Code. Đã kiểm tra
với Claude Code v2.1.332 vào tháng 11 năm 2026: các skill từ một `mcp serve` stdio xuất hiện trong `/skills` dưới dạng
`<server>:<skill>`, chẳng hạn `skillshare:pdf`, chạy từ lệnh đó, và các file khác của chúng
được đọc thông qua `resources/read`.

Tính đến tháng 10 năm 2026, các Agent lập trình phổ biến khác chưa có nó, vì vậy chúng dùng các công cụ:
Codex, Cursor, VS Code, Goose và Pi không có hỗ trợ. Bên cạnh Claude Code, chỉ một số client như mcpc, fast-agent và
MCP Inspector có, một số một phần. Danh sách các máy chủ nguyên mẫu của SEP, chẳng hạn một fork Codex,
không có nghĩa là các Agent đã phát hành hỗ trợ nó.
[Ma trận hỗ trợ tiện ích mở rộng](https://modelcontextprotocol.io/extensions/client-matrix) liệt kê
các client hiện tại.

Để kiểm tra chính máy chủ, MCP Inspector 2.6.0 trở lên đọc mọi skill, so sánh
frontmatter của nó và kiểm tra digest của mỗi file:

```bash
npx @modelcontextprotocol/inspector --cli skillshare mcp serve --method skills/list --verify
```

### Chỉnh sửa skill qua MCP {#edit-skills-over-mcp}

Một Agent đọc skill thông qua `mcp serve` cũng có thể thay đổi các file skill hiện có,
cho các skill bạn liệt kê trong cấu hình:

```yaml
mcp:
  serve:
    edit:
      skills: [pdf, frontend__*]   # flat names, matched like a target's include
      preview_ttl: 30m          # how long a preview can be applied; default 30m
```

Máy chủ khi đó đưa ra hai công cụ nữa, cũng cho các client tải skill gốc:

1. `preview_skill_edit` nhận URI của một file, bản sửa đổi của nó, và nội dung mới hoàn chỉnh.
   Với chỉnh sửa bật, `read_skill` kết thúc một file với `Revision: sha256:...`, cùng giá trị
   như `digest` của file trong `skills/list`; chân trang đó không phải một phần của nội dung. Bản
   xem trước không ghi gì. Nó trả về diff đầy đủ, các phát hiện audit, và một id xem trước.
2. `apply_skill_edit` chỉ nhận id xem trước đó và lưu chính xác những gì đã được xem trước,
   sau khi kiểm tra và audit skill lại như nó sẽ được lưu.
   Nó được đánh dấu `destructiveHint`, vì vậy một client hỏi trước các công cụ như vậy hỏi người dùng.

Một chỉnh sửa bị từ chối, và không gì được ghi, khi:

- **`not_writable`**: skill không được liệt kê, nó nằm bên trong một tracked repo, hoặc nó được
  cài đặt từ upstream. `update` sẽ ghi đè các thay đổi đó.
- **`conflict`**: file đã thay đổi sau khi nó được đọc hoặc xem trước. Đọc nó lại.
- **`invalid`**: skill sẽ không qua xác thực với nội dung mới, hoặc file
  không phải văn bản UTF-8.
- **`audit_blocked`**: với nội dung mới, skill có một phát hiện ở hoặc trên
  ngưỡng chặn mà `install` dùng, hoặc audit không thể chạy. Như với `install`, một phát hiện
  được chấp nhận với `install --force` không chặn. Mỗi phát hiện được đánh dấu mới hoặc hiện có,
  khớp theo rule và dòng đã khớp thay vì số dòng, để bạn có thể thấy những gì
  chỉnh sửa thêm.
- **`expired`**: bản xem trước cũ hơn `preview_ttl`, đã được áp dụng, hoặc
  máy chủ đã khởi động lại.

Chỉ các file hiện có mới có thể thay đổi: một chỉnh sửa không thể tạo, xóa, hoặc đổi tên một file. Việc
ghi là nguyên tử, giữ chế độ của file, và đi qua cùng các kiểm tra liên kết như các lần ghi khác
vào source. Mỗi lần lưu được ghi trong nhật ký thao tác dưới dạng `mcp serve`, với
file và bản sửa đổi cũ và mới của nó, và mỗi lần audit trong nhật ký audit (`skillshare log --audit`).
Nội dung cũ được giữ trong [lịch sử file](/docs/reference/commands/backup#file-history),
vì vậy `skillshare backup files restore` có thể đưa nó trở lại.
Trong khi source vẫn có một `registry.yaml` cũ, không skill nào có thể chỉnh sửa; bất kỳ lệnh nào khác
di chuyển nó. Các target nhận thay đổi trong lần `sync` tiếp theo.
`skillshare mcp serve --check` báo cáo bao nhiêu skill được phục vụ có thể chỉnh sửa.

### Tải skill vào Executor {#executor}

Với `--http`, máy chủ cũng xuất bản các skill của nó trong chỉ mục mà
các ứng dụng [Executor](https://github.com/UsefulSoftwareCo/executor) tải với
`wellKnownSkills`, tại `/.well-known/agent-skills/index.json`, với mỗi file tại
`/.well-known/agent-skills/<name>/<path>`. Một chỉnh sửa được lưu thông qua `apply_skill_edit`
đến Executor trong lần kiểm tra tiếp theo của nó, không cần commit hoặc push. Định dạng là định dạng
trình tải của Executor đọc (`{skills: [{name, version, files}]}`), không phải phiên bản 0.2 của
bản nháp khám phá agent-skills.

```ts
const skillshare = defineProvider({
  name: "Skillshare",
  hosts: ["skills-host:8765"],
  auth: { token: secrets({ label: "Token", fields: object({ token: string() }) }) },
});

export default defineApp({ app: { accounts: { skillshare } } }, async (ctx) => ({
  dynamicSkills: dynamicSkills({
    list: () =>
      wellKnownSkills({
        url: "https://skills-host:8765/",
        cache: ctx.cache.forAccount(ctx.app.accounts.skillshare),
        signal: ctx.signal,
        fetch: (input, init) => {
          const headers = new Headers(init?.headers);
          headers.set("Authorization", `Bearer ${ctx.app.accounts.skillshare.fields.token}`);
          return ctx.fetch(input, { ...init, headers });
        },
      }),
  }),
}));
```

- **Các skill nó bỏ qua.** Một skill Executor từ chối làm toàn bộ lần tải của nó thất bại, vì vậy chỉ mục
  bỏ qua một skill mà các giá trị `metadata`, `license` hoặc `allowed-tools` của nó không phải văn bản,
  có một file trên 2 MB, một file không phải văn bản UTF-8 (chẳng hạn một hình ảnh), hoặc một tên file
  Executor không thể giải mã (chẳng hạn một cái với `%` hoặc `\`), hoặc mà tên của nó một
  skill được phục vụ khác cũng dùng (tất cả chúng bị bỏ qua).
- **Giới hạn.** Executor tải tối đa 1.000 file và 20 MB từ một chỉ mục, và đọc tối
  đa 2 MB của `index.json`. Trên mức đó, chỉ mục trả lời với một lỗi; phục vụ ít
  skill hơn với `--target`, một máy chủ mỗi chỉ mục.
- **Phiên bản.** `version` của mỗi mục là một digest của các đường dẫn file và digest của nó, vì vậy
  Executor chỉ tải lại sau một thay đổi. Chỉ mục giống hệt từng byte trong khi
  không gì thay đổi.
- **Token.** Cùng bearer token bảo vệ chỉ mục và các công cụ MCP, bao gồm các
  công cụ chỉnh sửa khi chỉnh sửa bật. Để cho Executor quyền truy cập chỉ đọc, chạy một
  `mcp serve` riêng không có `mcp.serve.edit`. `cache: ctx.cache.forAccount(...)` giữ skill của một
  tài khoản ngoài bộ đệm của tài khoản khác.
- **Đến máy chủ.** Theo mặc định, Executor Cloud và Executor tự lưu trữ từ chối
  các địa chỉ riêng và loopback, vì vậy Cloud cần một địa chỉ công cộng. Một nhà điều hành tự lưu trữ
  cho phép chúng với `EXECUTOR_APPS_ALLOW_PRIVATE_FETCH=true`, và máy chủ Executor
  vẫn cần một tuyến đến máy chủ và phải tin tưởng chứng chỉ của nó. Executor
  từ chối chuyển hướng, vì vậy một proxy phía trước không được chuyển hướng, chẳng hạn để thêm một dấu gạch chéo cuối.

`skillshare mcp serve --check` liệt kê các skill chỉ mục bỏ qua, và bao nhiêu skill,
file và byte nó phục vụ. `--http` in URL chỉ mục và cảnh báo về cùng các skill trên
stderr khi nó khởi động.


## An toàn và giới hạn {#safety-and-limitations}

- Nhận xét JSONC và các cài đặt không liên quan được giữ nguyên. Các mục sở hữu đã thay đổi
  được thay thế như một đơn vị, vì vậy nhận xét bên trong các mục đó có thể thay đổi. Chỉ các
  trường Skillshare ghi mới được so sánh và thay thế; các trường riêng của Agent như
  thời gian chờ được giữ. Các trường đặt thông qua [`options`](#agent-options) được ghi
  và loại bỏ bởi sync.
  Các mặc định một Agent điền vào, chẳng hạn `"type": "stdio"`, một `env` trống hoặc
  chữ hoa/thường của tên header, không phải thay đổi. Tắt một máy chủ được quản lý với
  `enabled: false` hoặc `disabled: true` được báo cáo là một xung đột.
  Pi và OMP là ngoại lệ: chỉ thay đổi `enabled` trên một mục connection không gây xung đột quyền sở hữu. Một `piOptions.enabled` ở source vẫn được ưu tiên khi sync.
- Một bản xem trước vẫn hợp lệ trong khi một Agent ghi lại các cài đặt không liên quan trong cùng
  file, như Claude Code làm với `~/.claude.json`. Chỉ một thay đổi đối với các mục MCP của file đó
  mới yêu cầu một bản xem trước mới.
- Các chỉnh sửa Codex và Grok hỗ trợ các bảng `[mcp_servers.NAME]` thông thường và các bảng con của chúng.
  Các mục đã cập nhật ở lại tại chỗ, và các kết thúc dòng CRLF được giữ.
  Các định nghĩa MCP nội tuyến/dấu chấm phải được chuyển đổi thành bảng trước khi ghi;
  chúng bị từ chối mà không sửa đổi file.
- Symlink file gốc, các file không đúng định dạng và các thuộc tính JSON trùng lặp chặn
  các lần ghi. Một `config.yaml` Skillshare là symlink được ghi xuyên qua đến target của nó. Trong một dự án, một cấu hình dự án hoặc file `sources.mcp` giải quyết ra ngoài dự án bị từ chối thay vào đó. Quyền file được giữ nguyên; các file gốc mới,
  bản ghi quyền sở hữu và backups dùng quyền riêng tư.
- Một mục đã khớp với source được báo cáo là không thay đổi mà không có
  lần ghi, ví dụ sau khi kéo thay đổi của một thành viên nhóm. Nếu cấu hình này
  trước đó không quản lý nó, chẳng hạn khi bạn đánh dấu một Agent sau khi nhập từ
  nó, kế hoạch hiển thị `adopt`: sync ghi mục là được quản lý mà không thay đổi
  file, và từ đó loại bỏ máy chủ hoặc bỏ đánh dấu Agent đó loại bỏ
  nó. Một máy chủ bạn đã tắt trong chính Agent ở lại của bạn. Một mục không được quản lý khác
  yêu cầu import hoặc một thay thế rõ ràng theo từng mục; quyền sở hữu của một cấu hình Skillshare khác
  không thể bị ghi đè trong khi file cấu hình đó vẫn tồn tại. Nếu file đó
  biến mất, nó không bao giờ có thể giải phóng mục, vì vậy xung đột nói mục bị bỏ lại,
  đặt tên file, và tiếp quản nó khi một import hoặc thay thế rõ ràng, trong terminal và từ
  xung đột trong dashboard. Một file chỉ không thể đọc, chẳng hạn một file trên một ổ đĩa
  không được gắn, vẫn được tính là chủ sở hữu ở đó.
- Cài đặt MCP của dashboard chỉ hoạt động khi trình duyệt mở dashboard bằng
  `localhost`, một địa chỉ IP hoặc một nguồn đáng tin cậy. Bất kỳ tên miền nào khác nhận
  403, vì các cuộc tấn công DNS rebinding luôn dùng một tên miền; xem
  [Proxy ngược](/docs/reference/commands/ui#reverse-proxy).
- Thông tin xác thực dùng các tham chiếu môi trường; không có kho bí mật, sync phiên OAuth,
  giám sát sức khỏe liên tục, cài đặt gói, gateway, registry hoặc sync plugin.
  `mcp check --live` là lệnh duy nhất khởi động hoặc gọi một máy chủ đã cấu hình;
  `mcp serve` chạy máy chủ skill riêng của Skillshare, chỉ đọc trừ khi `mcp.serve.edit` được đặt.
- VS Code Insiders, hồ sơ tùy chỉnh, workspace từ xa và SSE cũ không được
  hỗ trợ trong phiên bản này.
- VS Code hiện không thay thế `${env:VARIABLE}` bên trong `headers`
  ([microsoft/vscode#336232](https://github.com/microsoft/vscode/issues/336232)),
  vì vậy các tham chiếu header và `bearerToken` được sync đến VS Code đến máy chủ
  chưa giải quyết cho đến khi điều đó được sửa.
- Các bản ghi thao tác cục bộ nằm dưới `mcp/` của thư mục trạng thái Skillshare:
  `state.json`, `pending.json` trong một lần ghi, `tool-pins.json` (các
  [ghim công cụ](#pin-tool-definitions) của `mcp check --live`), `tool-costs.json` (các
  [số lượng token công cụ](#count-tool-tokens) của nó), và `backups/` (20 cái mới nhất
  cho mỗi file Agent). Đừng chia sẻ thư mục này dưới dạng một manifest di động.


## Chính sách công cụ {#tool-policy}

`tools` nói công cụ nào của một máy chủ đến được mô hình. Viết nó một lần trên máy chủ;
Skillshare dịch nó thành các trường riêng của mỗi Agent khi sync.

```yaml
mcp:
  servers:
    github:
      command: github-mcp
      targets: [pi, codex, copilot, opencode]
      tools:
        allow: [get_*, search_code, list_issues]
        deny: [get_secret]
```

```bash
skillshare mcp add github --target pi --target codex --tools-allow 'get_*,search_code' --tools-deny get_secret -- github-mcp
skillshare mcp edit github --tools-allow ''          # clear the allow list
skillshare mcp import github --from claude --target pi --tools-deny get_secret
```

| Trường | Ý nghĩa |
|---|---|
| `allow` | Khi được đặt, chỉ các công cụ khớp ở lại |
| `deny` | Các công cụ khớp bị loại bỏ, ngay cả khi `allow` khớp chúng |

Các mục trong `allow` và `deny` là tên công cụ, nơi `*` khớp với mọi ký tự. Các ký tự đại diện khác
(`? [ ] { }`), khoảng trắng và dấu phẩy bị từ chối, và một tên được liệt kê hai lần cũng vậy.
Một danh sách `deny` loại bỏ mọi công cụ `allow` giữ là một lỗi. `tools` không thể đặt
trên một mục `disabled`. Hai cờ hoạt động với `mcp add`, `mcp edit` và
`mcp import`; các danh sách được phân tách bằng dấu phẩy, và một giá trị trống xóa phần đó.
Cách Pi đưa ra các công cụ không phải một phần của chính sách: nó là `exposure` của Pi, đặt trong
[`piOptions`](#pi-options). Trong danh sách MCP của dashboard, một máy chủ mà exposure của nó không phải
mặc định nói vậy dưới tên của nó, chẳng hạn **Pi tải các công cụ của nó khi bắt đầu** cho `direct`. Dòng
bị bỏ qua khi máy chủ bị tắt trong Pi, hoặc khi `hidden` đi cùng các công cụ vẫn được phép.

### Mỗi Agent nhận được gì {#tool-policy-agents}

Không phải mọi Agent đều có thể chứa mọi phần của một chính sách. Skillshare ghi những gì định dạng được tài liệu hóa của Agent
hỗ trợ và đặt tên phần còn lại; nó không bao giờ bỏ một phần một cách im lặng.

| Agent | Những gì được ghi | Không áp dụng |
|---|---|---|
| [Pi](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/mcp.md) | `toolExposure` với các công cụ bị từ chối `hidden`, rồi các công cụ được phép, rồi `"*": "hidden"` khi `allow` được đặt | Không gì |
| [Codex](https://developers.openai.com/codex/config-reference) | `enabled_tools` và `disabled_tools`, chỉ các tên chính xác. Codex áp dụng `disabled_tools` sau `enabled_tools` | Các mẫu `*` trong `allow`; các mẫu `*` trong `deny` không thể gấp vào một danh sách `allow` chính xác |
| [Copilot CLI](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-mcp-servers) | `tools`: các tên được phép chính xác trừ các tên bị từ chối, nếu không là `["*"]` | Các mẫu `*` trong `allow`; `deny` khi `allow` không liệt kê các tên chính xác, vì Copilot không có danh sách từ chối |
| [OpenCode](https://opencode.ai/docs/permissions/), [Kilo Code](https://kilo.ai/docs/code-with-ai/platforms/cli#permissions) | Không gì | Tất cả. Cả hai chỉ lọc công cụ trong một ánh xạ `permission` cấp cao nhất khóa theo `<server>_<tool>`, bên ngoài mục của máy chủ |
| [OpenClaw](https://docs.openclaw.ai/tools/mcp) | `toolFilter`: `include` từ `allow` trừ khi nó là `*`, `exclude` từ `deny`, với cùng các mẫu `*` | Không gì |
| Mọi Agent khác | Không gì | Tất cả |

Trong Pi, một tên công cụ chính xác thắng bất kỳ mẫu nào, vì vậy một tên chính xác được phép mà một mẫu bị từ chối
khớp bị bỏ qua khỏi `toolExposure`. Các công cụ được phép nhận `piOptions.exposure` của máy chủ,
hoặc `codemode` mặc định của Pi khi cái đó chưa đặt hoặc `hidden`: `hidden` với
`allow` do đó có nghĩa là chỉ các công cụ được phép mới hiển thị.

Các phần không áp dụng xuất hiện ở ba nơi:

- Kế hoạch sync, dưới dạng một dòng cảnh báo cho mỗi Agent liệt kê các máy chủ:

  ```text
  ! tool policy not applied for opencode: allow, deny (github)
  ```

  Với `--json`, cùng văn bản nằm trong `notices` của kế hoạch.
- [`mcp check`](#check-servers-before-an-agent-starts-them), dưới dạng một cảnh báo `tools` cho
  mỗi Agent.
- Dashboard, trong phần Công cụ của hộp thoại máy chủ và trong **Xem mỗi Agent
  nhận được gì**. Dashboard không hiển thị thông báo cấp trang cho các thứ này, hoặc cho các cài đặt Pi đã nghỉ hưu
  bên dưới.

`enabled_tools` và `disabled_tools` của Codex là các trường được quản lý: xóa chính sách
loại bỏ chúng, và chỉnh sửa chúng bằng tay trong một mục Skillshare sở hữu xuất hiện dưới dạng một
xung đột. Import đọc `enabled_tools`/`disabled_tools` của Codex và `tools` của Copilot
lại vào `tools`. `toolExposure` của Pi chỉ trở thành `tools` khi ghi chính sách đó
bên cạnh `exposure` của máy chủ cho chính xác cùng `toolExposure`; nếu không nó ở lại
trong `piOptions`, kèm cảnh báo. `exposure` luôn ở lại trong `piOptions`.

### Công cụ trong dashboard {#tool-policy-dashboard}

Hộp thoại máy chủ có một phần **Công cụ** cho mọi máy chủ ngoại trừ một
mục `disabled`, và luôn được hiển thị. Bên cạnh tiêu đề, một biểu tượng thông tin
giải thích phần và một tóm tắt hiển thị `All tools`, chính sách (chẳng hạn
`Only 1 allowed, 2 excluded`), hoặc `9 of 14 selected` một khi các công cụ được tải.

- Hộp dưới tiêu đề chứa danh sách công cụ. Trước khi tải, nó đưa ra **Tải công cụ**,
  cái khởi động máy chủ một lần với các cài đặt trong hộp thoại, đã lưu hay chưa, dùng
  cùng lần thăm dò như [`mcp check --live`](#probe-servers-live). Nó chỉ chạy khi được nhấp và
  không lưu gì, vì vậy nó cũng hoạt động cho một máy chủ mới. Một thất bại được mô tả bằng lời thường,
  với lỗi thô trong chú giải công cụ thông tin bên cạnh nó, và nút trở thành **Thử lại**.
  Thay đổi lệnh, URL, hoặc các cài đặt của chúng sau đó xóa danh sách đã tải.
- Một khi đã tải, mỗi công cụ có một hộp kiểm, và một công cụ được đánh dấu đến được mô hình. Bỏ đánh dấu một
  công cụ thêm tên chính xác của nó vào `deny`. Đánh dấu nó loại bỏ tên đó khỏi `deny`, và thêm
  nó vào `allow` khi một `allow` không trống bỏ nó ra. Một công cụ mà một mẫu `deny`
  loại bỏ không thể được đánh dấu; chú giải công cụ của nó đặt tên rule. Hộp tìm kiếm lọc danh sách,
  **Chọn tất cả** và **Không chọn cái nào** tác động trên các hàng nó hiển thị, và nút làm mới tải
  danh sách lại.
- Hàng **Rules loại trừ** ở cuối hộp nhận các mẫu `*` và các tên máy chủ
  không liệt kê; nhập một cái và nhấn Enter. Khi `allow` có các mục, một hàng **Chỉ cho phép**
  phía trên nó làm tương tự cho `allow`. Trước khi các công cụ được tải, mọi mục đã lưu được
  hiển thị ở đó. Một tên xấu, hoặc một danh sách từ chối loại bỏ mọi công cụ được phép, được hiển thị trong
  hộp thoại và chặn **Lưu**.
- Bên dưới đó, hộp thoại nói mỗi Agent đã chọn sẽ nhận được gì: cái nào theo danh sách
  như nó là, một Agent theo một phần của nó sẽ làm gì (ví dụ, Copilot CLI vẫn
  đưa ra các công cụ không được đánh dấu vì nó không có danh sách từ chối), và cái nào không thể lọc công cụ.

Hàng máy chủ hiển thị một thẻ với chính sách bằng lời, chẳng hạn `Tools: 2 tools excluded`,
và **Xem mỗi Agent nhận được gì** cảnh báo theo từng Agent về các phần nó không áp dụng.

## Oh My Pi (OMP) {#omp}

`omp` là một client riêng biệt với Pi. Skillshare ghi ánh xạ `mcpServers` gốc của OMP,
với `type: stdio` hoặc `type: http` rõ ràng và các tham chiếu môi trường `${VARIABLE}`.
Nó không bao giờ ghi vào `.pi/`, cấu hình Claude hoặc Codex thay mặt OMP.
Tên máy chủ phải tối đa 100 ký tự.

```bash
skillshare mcp add docs --url https://example.com/mcp --target omp -g --sync --no-tui
skillshare mcp import docs --from omp --target omp -g --replace --dry-run --json
```

Sync giữ nguyên `$schema`, `disabledServers`, `enabledServers` và các máy chủ không liên quan.
Nó cũng giữ các trường gốc theo từng máy chủ như `enabled`, `timeout`, `instructions`,
`requestIdFormat`, `cwd`, `auth` và `oauth` khi cập nhật một connection hiện có.
Các trường này không phải `piOptions`: các cài đặt chỉ của Pi không bao giờ được gửi đến OMP. Import
đưa các trường gốc mô hình di động không thể biểu diễn dưới `options.omp`, và cảnh báo
về một trường `options` không thể chứa. Mô hình di động hỗ trợ stdio và HTTP dạng Streamable, không phải
phương thức vận chuyển SSE cũ của OMP; các import không được hỗ trợ bị từ chối thay vì chuyển đổi.

`disabledServers` thắng `enabledServers` và giá trị `enabled` của một mục.
Sync không loại bỏ một mục danh sách từ chối của người dùng để kích hoạt một máy chủ. Import từ chối
các máy chủ bị ẩn bởi `disabledServers` hoặc `enabled: false`, trừ khi cái sau được
buộc bật bởi `enabledServers`. JSON với schema của OMP hoặc các danh sách bật/tắt
được nhận diện là OMP khi dán vào trình nhập.

OMP có thể chạy các giá trị env/header bắt đầu bằng `!` dưới dạng lệnh shell. Skillshare
từ chối xuất các nguyên văn như vậy hoặc nhập các thông tin xác thực đó và không bao giờ thực thi
chúng. Ưu tiên `{fromEnv: VARIABLE}` trong source và `${VARIABLE}` trong JSON gốc.
Một tham chiếu env trần cùng tên, chẳng hạn `"TOKEN": "TOKEN"`, nhập dưới dạng `fromEnv`;
đặt biến trước khi kết nối, vì tham chiếu di động không có dự phòng nguyên văn. Nội suy riêng của client khác cần chuyển đổi trước khi import.

MCP toàn cục tôn trọng `PI_CODING_AGENT_DIR`; MCP dự án vẫn là `.omp/mcp.json`.
Vì Pi dùng cùng biến môi trường, sync cả hai vào cùng file bị
từ chối. Dùng các thư mục riêng biệt hoặc các target tài khoản rõ ràng. Lựa chọn đường dẫn tự động theo hồ sơ có tên
và `PI_CONFIG_DIR` không được quản lý: khai báo một target
với `agent: omp` và `config_dir: ~/.omp/profiles/work/agent` cho hồ sơ đó.
Các target tài khoản chỉ toàn cục; các định nghĩa dự án dùng `omp`.

Sau khi chỉnh sửa hoặc sync, chạy `/mcp reload` trong OMP, rồi `/mcp list` để kiểm tra
source và trạng thái connection. Phê duyệt và đăng nhập OAuth vẫn là trách nhiệm của OMP.

## Pi {#pi}

Pi ≥ 0.99.0 bao gồm [MCP tích hợp sẵn](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/mcp.md),
và đó là cách duy nhất Skillshare ghi các máy chủ MCP cho Pi. `pi-mcp-adapter` và `pi-mcp-extension` của bên thứ ba
không còn được hỗ trợ làm đích sync.

| Phạm vi | File |
|---|---|
| Toàn cục | `~/.pi/agent/mcp.json` (`PI_CODING_AGENT_DIR` được tôn trọng) |
| Dự án | `.pi/mcp.json` |

Các máy chủ cá nhân và các máy chủ có thông tin xác thực thuộc về `~/.pi/agent/mcp.json`. Chỉ dùng
`.pi/mcp.json` cho các máy chủ dự án cần, trong các dự án đáng tin cậy. Các mục dự án
thay thế toàn bộ mục toàn cục cùng tên. Skillshare chỉnh sửa file trực tiếp
với xem trước và backup; nó không tin tưởng dự án, khởi động máy chủ, cài đặt
tiện ích mở rộng, hoặc ủy quyền OAuth.

```bash
skillshare mcp add docs --url https://example.com/mcp --target pi --tools-deny 'delete_*' --pi-options '{"exposure":"deferred","timeout":120}' --no-tui
skillshare sync mcp --dry-run
skillshare sync mcp
```

```yaml
mcp:
  servers:
    docs:
      url: https://example.com/mcp
      targets: [pi]
      tools:
        deny: [delete_*]
      piOptions:
        exposure: deferred
        timeout: 120
```

Đầu ra gốc dùng `command`/`args` hoặc `url`, với các tham chiếu môi trường `${NAME}`.
Sau một lần sync, chạy `/reload` hoặc bắt đầu một phiên Pi mới, và dùng `/mcp` để kiểm tra
các connection và ủy quyền OAuth. Đối với thiết lập chỉ Pi đơn giản, `pi mcp add` chỉnh sửa file toàn cục;
thêm `-l` cho một dự án. `pi mcp list` kiểm tra các connection bằng cách khởi động mọi máy chủ đã bật;
`pi mcp login NAME` yêu cầu phê duyệt của người dùng.

Pi 1.0.4 thêm `--no-mcp` để tắt MCP cho một lần chạy; `--tools` lọc các công cụ MCP
chỉ khi một mục bắt đầu bằng `mcp__`. Kiểm tra các cờ khởi động này nếu một máy chủ đã sync
không khả dụng.

Tên máy chủ Pi chỉ cho phép chữ cái, chữ số, `_` và `-`, và Pi đọc các tên chỉ khác
ở `-` và `_` là một máy chủ, vì vậy sync từ chối cái thứ hai. Một mục dự án Pi thay thế
mục toàn cục cùng tên; để tắt một máy chủ toàn cục trong một dự án, xem
[Tắt một máy chủ toàn cục trong một dự án](#turn-off-a-global-server-in-one-project).

Từ Pi 1.0.1, `/mcp` trong Pi có thể thêm một mục dự án chỉ với `enabled`, `exposure` hoặc
`toolExposure`, cái ghi đè máy chủ toàn cục cùng tên đó. Nó không phải một máy chủ, vì vậy
import bỏ qua nó. Một mục `disabled` ghi cùng ghi đè, vì vậy một cái chính xác
`{"enabled": false}` không phải xung đột. Một khi sync đã ghi công tắc, các cài đặt Pi bạn thêm
vào nó trong Pi, chẳng hạn `exposure`, được giữ như trên bất kỳ mục Pi nào sync quản lý; bật lại
máy chủ trong Pi là một xung đột. Nếu dự án định nghĩa một máy chủ cùng tên, hoặc một
ghi đè sync không ghi khác mục `disabled` hoặc một
[ghi đè exposure](#override-a-global-server), sync báo cáo một xung đột
cho đến khi bạn thay thế mục hoặc loại bỏ ghi đè trong Pi.

### Cài đặt Pi khác {#pi-options}

`piOptions` chứa các trường theo từng máy chủ khác của MCP tích hợp sẵn của Pi. Chỉ Pi nhận
chúng.

- `oauth.clientRegistration` chấp nhận `auto` (Pi 1.5.0+, mặc định của nó), `dcr` (mặc định
  trước 1.5.0) hoặc `cimd` (Pi 1.0.1+). Với
  `cimd`, bỏ qua `clientId` và `clientName`; một `callbackUrl` phải dùng HTTP trên
  `localhost` hoặc `127.0.0.1` với đường dẫn `/callback`. Máy chủ ủy quyền phải
  hỗ trợ CIMD cho các client công cộng.
- `exposure` chấp nhận `codemode` (mặc định Pi), `codemode-deferred` (một tên cũ hơn cho
  `codemode`), `deferred`, `direct` hoặc `hidden`. `toolExposure` ánh xạ tên công cụ hoặc các mẫu ký tự đại diện đến một trong các
  giá trị đó: một tên chính xác thắng, rồi mẫu khớp đầu tiên. Skillshare giữ
  thứ tự mẫu qua import và chuyển đổi JSON/YAML. `exposure` cũng quyết định cách
  các công cụ một danh sách cho phép [`tools`](#tool-policy) giữ được đưa ra. Ưu tiên `tools` hơn
  `toolExposure`, vì nó cũng đến các Agent khác; một máy chủ không thể đặt cả `tools`
  và `toolExposure`.
- `description` (Pi 0.99.2+) nói trong một câu những gì máy chủ đưa ra. Pi liệt kê
  máy chủ với nó trong prompt hệ thống và xếp hạng các công cụ của máy chủ theo nó trong tìm kiếm công cụ.
- `timeout` (giây dương), `cwd`, `description`, `enabled`, `oauth` và `auth` được
  xác thực. Các trường không xác định được truyền qua.
- `auth: {provider: NAME}` gửi token `/login` của nhà cung cấp đó dưới dạng bearer token. Nó
  cần một `url` https, hoặc http trên localhost, và chỉ hoạt động trong chế độ toàn cục, vì Pi
  chỉ đọc nó từ file toàn cục của nó.
- `oauth.authServerMetadataUrl` (Pi 1.0+) phải dùng https, hoặc http trên localhost, vì
  Pi tin tưởng tài liệu đó thay vì khám phá. Pi 1.0 giữ các lần đăng nhập OAuth theo tên máy chủ
  và URL, vì vậy đổi tên một máy chủ hoặc thay đổi `url` của nó cần một lần đăng nhập mới trong Pi.
- Các trường connection thuộc về biểu mẫu chính. `directTools`, `includeTools`,
  `excludeTools` và các cài đặt `pi-mcp-adapter` khác bị từ chối, vì MCP tích hợp sẵn của Pi
  không đọc chúng; dùng `tools` thay vào đó.
- `settings` cấp cao nhất và `autoEnableCodemode` không phải tùy chọn máy chủ: chỉnh sửa chúng
  trực tiếp trong Pi; sync giữ nguyên chúng.
- Giữ thông tin xác thực trong các tham chiếu môi trường. Các giá trị `!command` nguyên văn trong env/header di động
  bị từ chối, và các giá trị lệnh ở bất cứ đâu trong `piOptions` cũng vậy,
  bao gồm các trường không bí mật như `oauth.clientId`. `description` là ngoại lệ:
  Pi đọc nó dưới dạng văn bản thường, vì vậy nó có thể bắt đầu bằng `!`.

Xóa JSON, hoặc loại bỏ một trường khỏi nó, loại bỏ trường khỏi file của Pi trong
lần sync tiếp theo khi Skillshare đã ghi nó và nó không thay đổi. Một trường bạn tự thêm trong Pi
ở lại. Một trường Skillshare đã ghi bị thay đổi trong Pi kể từ đó chặn sync cho đến khi bạn
nhập nó.

```bash
skillshare mcp edit docs --pi-options '{"timeout":60}' --no-tui
skillshare mcp edit docs --pi-options '{}' --no-tui
```

Trong dashboard, phần Pi của hộp thoại máy chủ có **Mô tả**, **Cách Pi dùng
các công cụ của MCP này** và **Cài đặt Pi khác**. Trong khi **Cài đặt Pi khác** chỉ chứa những gì các trường phía trên đặt,
**Chèn ví dụ** thêm các trường ví dụ vào nó để chỉnh sửa. Các biểu tượng thông tin bên cạnh **Cài đặt Pi** và **Cách Pi dùng các công cụ của MCP này** giải thích chúng, và
một liên kết bên cạnh **Cài đặt Pi** mở tài liệu MCP của Pi. Hộp thoại gắn cờ các
trường `pi-mcp-adapter` trong **Cài đặt Pi khác** trước khi bạn lưu. **Cách Pi dùng các công cụ của MCP này** vẫn
có thể chỉnh sửa trong khi phần Công cụ có một cài đặt; chỉ `toolExposure` trong **Cài đặt Pi
khác** bị từ chối khi đó, vì `tools` ghi nó. Các lựa chọn của trường mỗi cái nói
chúng làm gì, với giá trị `exposure` ở cuối dòng.

### Nâng cấp Pi từ 0.22 {#pi-migration}

Trước lần sync đầu tiên sau khi nâng cấp, kiểm tra hai điều trong Pi:

- **Pi 0.99.0 trở lên.** Skillshare giờ chỉ ghi các máy chủ của Pi vào `mcp.json`, cái
  Pi đọc thông qua MCP tích hợp sẵn của nó, được thêm trong 0.99.0. Pi cũ hơn không đọc nó, vì vậy
  các máy chủ ngừng tải cho đến khi Pi được cập nhật. Skillshare không kiểm tra phiên bản của Pi.
- **Loại bỏ `pi-mcp-adapter` hoặc `pi-mcp-extension` khỏi Pi** nếu một trong hai vẫn
  được cài đặt. [Tài liệu MCP](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/mcp.md) của Pi
  nói một tiện ích mở rộng đã cài đặt đăng ký `/mcp` thay thế MCP tích hợp sẵn.
  `pi-mcp-extension` cũng tự đọc `mcp.json`, và `pi-mcp-adapter` 3.0.0 trở lên
  không còn đọc nó, vì vậy các máy chủ Skillshare đã di chuyển không tải thông qua bộ điều hợp.

Khi một lần sync di chuyển các máy chủ khỏi một trong hai tiện ích mở rộng, `sync mcp --dry-run`, `sync mcp` và
`--json` nói vậy một lần:

```text
! Pi's built-in MCP needs Pi 0.99.0 or later; on older Pi these servers stop loading until Pi is updated. If pi-mcp-adapter or pi-mcp-extension is still installed in Pi, remove it, because it can take the place of Pi's built-in MCP
```

Nó xuất hiện khi sync loại bỏ một mục Skillshare đã ghi vào `mcp-adapter.json`,
ghi lại một mục nó đã ghi cho `pi-mcp-extension`, hoặc tìm thấy các cài đặt chỉ các tiện ích mở rộng
đọc (`piExtension: pi-mcp-adapter` hoặc `pi-mcp-extension`, `directTools`, và các
trường `piOptions` được liệt kê bên dưới). Sau lần sync đó, nó biến mất.

0.23.0 đã loại bỏ lựa chọn chế độ Pi (`piExtension`: `builtin`, `pi-mcp-adapter`,
`pi-mcp-extension`), công tắc `piOptionsPrune` và `directTools`. Một cấu hình cũ hơn
vẫn tải. `sync mcp --dry-run` và `sync mcp` in một cảnh báo cho mỗi loại cài đặt đã nghỉ hưu chúng tìm thấy, đặt tên các máy chủ, ví dụ:

```text
! Pi now uses its built-in MCP; the next sync updates the config: context7, local (shop)
```

Một máy chủ chỉ được tìm thấy dưới một dự án trong `mcp.projects` hiển thị thư mục dự án trong
ngoặc đơn.

Những gì lần sync tiếp theo làm:

| Trước 0.23.0 | Sau lần sync |
|---|---|
| `piExtension: builtin` | Khóa bị loại bỏ; không gì khác thay đổi |
| `piExtension: pi-mcp-extension` | Khóa bị loại bỏ. Mục đã nằm trong `mcp.json`, vì vậy nó được ghi lại ở đó theo định dạng tích hợp sẵn |
| `piExtension: pi-mcp-adapter` | Khóa bị loại bỏ. Máy chủ được ghi vào `mcp.json`, và mục Skillshare đã ghi trong `mcp-adapter.json` bị loại bỏ. Các mục bạn tự thêm vào `mcp-adapter.json` được để nguyên |
| `piOptionsPrune` | Khóa bị loại bỏ. Sync luôn loại bỏ các trường đã xóa Skillshare đã ghi và không thay đổi ([ở trên](#pi-options)) |
| `directTools` trên một máy chủ | `true` → `piOptions.exposure: direct`; `"search"` → `deferred`; một danh sách tên → `piOptions.toolExposure` với các công cụ đó `direct` |
| `mcp.directTools`, hoặc `directTools` của một dự án dưới `mcp.projects` | Mặc định được ghi vào mỗi máy chủ đến Pi và không có giá trị riêng, như trên. `false` của một dự án ghi đè giá trị toàn cục |
| `piOptions.includeTools` / `excludeTools` | `tools.allow` / `tools.deny`; một `directTools` bên cạnh chúng vẫn trở thành `piOptions.exposure` |
| Các trường `pi-mcp-adapter` khác trong `piOptions`: `approveTools`, `auth` dưới dạng một chuỗi (đối tượng `auth` riêng của Pi được giữ), `bearerToken`, `bearerTokenEnv`, `bearerTokenStore`, `caFile`, `debug`, `exposeResources`, `idleTimeout`, `inheritEnv`, `lifecycle`, `protocolVersion`, `requestHeadersCommand`, `requestTimeoutMs`, `searchKeywords`, `socket`, `tasks`, `toolPrefix`, `trace` | Bị loại bỏ, vì MCP tích hợp sẵn của Pi không đọc chúng |

Một `directTools`, `includeTools` hoặc `excludeTools` sẽ ghi đè một exposure
máy chủ đã đặt, hoặc không phải một danh sách tên công cụ, bị bỏ kèm cảnh báo riêng của nó.

Lần sync đầu tiên áp dụng các thay đổi này cũng lưu cấu hình Skillshare không có
các cài đặt đã nghỉ hưu: `config.yaml`, hoặc file `sources.mcp` đặt tên. Trước khi ghi,
nó giữ file cũ trong [lịch sử file](/docs/reference/commands/backup#file-history)
với lý do `migrate`, và in một dòng cho mỗi file:

```text
→ Updated config.yaml for 0.23.0 (backup: <path of the saved version>)
```

Điều này xảy ra trên `skillshare sync mcp`, `skillshare sync --all` (ngay cả khi không file Agent nào
thay đổi) và sync của dashboard. `--dry-run` và các bản xem trước không ghi gì. Nếu lưu
cấu hình thất bại, các file Agent đã được ghi và cấu hình ở lại như cũ; lỗi
nói vậy, và lần sync tiếp theo thử lại. Sau một lần lưu thành công, các cảnh báo
biến mất.

Các cờ đã loại bỏ giờ thất bại với một thông báo:

| Cờ | Dùng gì |
|---|---|
| `--pi-extension` | Bỏ nó. Pi luôn dùng MCP tích hợp sẵn của nó |
| `--pi-options-prune` | Bỏ nó. Sync luôn loại bỏ các trường không thay đổi Skillshare đã ghi trước đó |
| `--direct-tools` | `--pi-options '{"exposure":"direct"}'` cho mọi công cụ, hoặc `--pi-options '{"toolExposure":{"TOOL":"direct"}}'` cho các công cụ đơn lẻ trong Pi |

`skillshare mcp import --from pi` vẫn đọc `mcp-adapter.json` của `pi-mcp-adapter`,
bên cạnh `mcp.json` của Pi, để bạn có thể đưa các máy chủ qua. Khi cả hai file định nghĩa một
máy chủ, `mcp.json` thắng. Sync ghi máy chủ vào `mcp.json` của Pi; trong
`mcp-adapter.json` nó chỉ loại bỏ các mục nó đã ghi ở đó trước 0.23.0. `directTools`, `includeTools` và
`excludeTools` của nó được chuyển đổi như trên, và các trường chỉ của bộ điều hợp khác bị bỏ qua kèm
cảnh báo. Trong dashboard, **Nhập từ một target** liệt kê hai file Pi dưới dạng
các source riêng biệt.
