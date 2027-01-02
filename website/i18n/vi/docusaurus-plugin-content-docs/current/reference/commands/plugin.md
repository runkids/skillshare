---
sidebar_position: 4
description: Tham chiếu cho skillshare plugin và các lệnh con của nó, dùng để thêm, nhập, bật, tắt, cập nhật và gỡ các plugin gốc trên các công cụ AI được hỗ trợ.
---

# plugin

Quản lý các plugin gốc hoàn chỉnh trên các công cụ được hỗ trợ. Việc kiểm tra khả năng
phân biệt hỗ trợ cài đặt với khám phá định dạng. Hãy bắt đầu với
[Quản lý plugin trên nhiều công cụ](/docs/how-to/daily-tasks/sharing-plugins).

```bash
skillshare plugin                         # Trình quản lý tương tác
skillshare plugin add                     # Source → plugin → targets → xem lại
skillshare plugin discover ./my-plugin --json
skillshare plugin add ./my-plugin --target claude --target codex --no-tui
skillshare plugin add ./my-plugin --no-tui   # Giữ trong Skillshare; chọn target sau
skillshare plugin import review@team --from claude --no-tui
skillshare plugin list --json
skillshare plugin inspect review --json
skillshare plugin disable review --target codex --no-tui
skillshare sync plugins --dry-run --json
skillshare sync plugins --no-tui
skillshare plugin enable review --target codex --no-tui
skillshare plugin check review --json
skillshare plugin update review --target claude --no-tui
skillshare plugin update --all --no-tui
skillshare plugin remove review --no-tui
skillshare plugin prune --dry-run
skillshare plugin prune --target omp --dry-run
skillshare plugin unpack owner/repo --skills review,lint --mcp docs   # Chỉ một số skill và server
```

`enable` và `disable` thay đổi **lựa chọn sync của Skillshare**, không phải trạng thái
bật gốc của Agent. Bỏ chọn một target sẽ lưu lựa chọn đó. Lần `sync plugins` tiếp theo
gỡ bản cài đặt được quản lý của nó trong khi vẫn giữ định nghĩa. Chọn lại
cho phép lần sync tiếp theo cài đặt lại. Các plugin không được quản lý không bị ảnh hưởng.
`enable` và `disable` không bao giờ thêm một target: target mà gói chưa có binding sẽ
thất bại kèm lệnh `plugin add` để thêm nó.

`add` không có `--target` (hoặc không chọn gì trong bộ chọn tương tác) giữ
plugin trong Skillshare mà không cài đặt ở đâu cả. Thêm target sau bằng
cùng source và `--name`, hoặc từ hàng của plugin trong dashboard; lần cài đặt đó
dùng source như tại thời điểm ấy. Một plugin như vậy vẫn được quản lý khi target cuối cùng của nó bị
gỡ. `remove NAME` không có `--target` gỡ nó khỏi Skillshare.

### Chỉ máy này {#machine-local}

```bash
skillshare plugin disable review --target codex --machine-local --no-tui
```

`--machine-local` lưu lựa chọn trong trạng thái plugin của máy này thay vì
cấu hình dùng chung, nên các máy khác giữ lựa chọn dùng chung. Ở đây, `sync plugins`,
`update --all` và `check` tuân theo nó, còn `list` và `inspect` đánh dấu target là
`enabled on this machine only` hoặc `disabled on this machine only`. Chọn đúng điều mà
cấu hình dùng chung đã chọn, chẳng hạn `enable --machine-local` cho một target mà nó
đang bật, sẽ bỏ ghi đè, và một lệnh `enable` hoặc `disable` thông thường cũng vậy, đồng thời nó còn
thay đổi cấu hình dùng chung. Gỡ target hoặc gói cũng bỏ ghi đè; khi
một máy khác gỡ nó khỏi cấu hình dùng chung, máy này bỏ ghi đè ở
lần sync hoặc thay đổi tiếp theo.

## Pi Roam {#pi-roam}

Trong chế độ toàn cục, nhập kho Git hoặc thư mục cục bộ vào **Plugin → Thêm plugin**. Skillshare nhận diện schema của manifest Pi Roam hoặc phụ thuộc ngang hàng `@earendil-works/pi-roam` và tự động hiển thị bản xem trước cài đặt nếu nguồn chỉ hỗ trợ Pi Roam. Với `npm:`, chọn Pi Roam trong danh sách đích hoặc dán `pi-roam plugin install npm:@scope/package`.

Chỉ chủ sở hữu phiên bản default của Pi Roam 1.12.x đang chạy cục bộ mới quản lý được nguồn. Trên macOS và Linux, xem cảnh báo, chọn plugin cần bật rồi cài đặt. Pi Roam cài cả nguồn nên plugin bật mặc định có thể chạy trước khi Skillshare tắt các mục không được chọn. Mục Pi Roam riêng liệt kê các nguồn đã cài. Nguồn cài từ bảng điều khiển được quản lý tự động. Với nguồn khác, chọn “Quản lý bằng Skillshare” rồi xác nhận để lưu trạng thái mà không cài lại hay thay đổi trạng thái bật tắt. Trang cũng kiểm tra cập nhật cho nguồn từ xa. Trước khi cập nhật, xem phiên bản hoặc commit và mọi plugin bị ảnh hưởng. Trên Windows, dùng CLI để cài đặt. Nếu tài khoản Pi cũ có tên `pi-roam`, hãy đổi tên và cập nhật các tham chiếu trước.

```bash
skillshare plugin list --target pi-roam -g --json
skillshare plugin add /absolute/path/to/plugins --target pi-roam -g
skillshare plugin import dir:/absolute/path/to/plugins --target pi-roam -g
skillshare plugin disable demo.one --target pi-roam -g --dry-run
skillshare plugin remove dir:/absolute/path/to/plugins --target pi-roam -g --dry-run
```

Dùng tên plugin cho `enable`, `disable` và khóa nguồn cho `inspect`, `update`, `retry` (khi lỗi), `unimport` (bỏ liên kết), `remove`. Gỡ nguồn ảnh hưởng cả plugin đã tắt. Kiểm tra phụ thuộc và khóa trong Roam. `check` kết nối mạng để tìm bản cập nhật.

## Các lệnh

| Lệnh | Hành vi |
|---|---|
| `list` | Các binding đã cấu hình và trạng thái cài đặt gốc; trình quản lý tương tác trong terminal |
| `discover SOURCE` | Kiểm tra một thư mục cục bộ, `owner/repo`, một kho Git HTTPS, hoặc một thư mục gói GitHub hay liên kết mod Herdr |
| `add [SOURCE]` | Chọn và cài đặt một plugin nguyên vẹn bằng target adapter của nó, hoặc một gói `npm:` qua Pi hay Oh My Pi |
| `import [NATIVE-ID]` | Tiếp nhận một bản cài đặt hiện có mà không cài đặt lại hay bật nó |
| `unimport NAME` | Gỡ cài đặt các binding đã nhập của máy này cho các target được chỉ định rõ; giữ các khai báo source dùng chung |
| `inspect NAME` | Kiểm tra một gói được quản lý |
| `sync [NAME]` | Đối chiếu các target đã chọn và thử lại các thao tác gốc chưa hoàn tất |
| `check [NAME]` | So sánh nội dung source với digest đã ghi, hoặc phiên bản của một gói npm với bản mới nhất của npm; không bao giờ cập nhật |
| `update [NAME \| --all]` | Xem lại các thay đổi của source và dùng một thao tác cập nhật gốc được hỗ trợ |
| `enable / disable [NAME]` | Bao gồm/loại trừ một target trong lần sync tiếp theo |
| `remove [NAME]` | Gỡ cài đặt các binding được quản lý và gỡ định nghĩa của chúng |
| `unpack SOURCE` | [Giải nén một Agent Plugin](#unpack) thành các skill và MCP server độc lập mà bạn chọn, thay vì cài đặt nó như một plugin |
| `prune` | Chuyển [các bản sao plugin mà việc cập nhật và gỡ bỏ để lại](#prune-copies) và không gì dùng nữa vào trash |
| `prune --target omp` | Gỡ [các marketplace và bộ nhớ đệm OMP mà các lần cập nhật trước để lại](#omp-prune) và không gì dùng nữa (dùng tên tài khoản cho kho của một tài khoản OMP) |

Các lệnh trơ (không kèm đối số) sẽ hỏi các đầu vào còn thiếu trong terminal. Các lệnh
thay đổi không tương tác yêu cầu đầu vào rõ ràng. `sync` và `check` có thể hoạt động trên mọi gói;
`update` cập nhật mọi gói được quản lý khi được truyền `--all` (`-a`).
Cập nhật một gói cho nhiều Agent (không có `--target`, hoặc hơn một) hoạt động
theo cùng cách cho từng Agent: một Agent thất bại được báo kèm lý do của nó,
các Agent còn lại vẫn cập nhật, và lệnh thoát với mã khác 0. Khi không Agent nào khác có
gì để cập nhật, hoặc việc cập nhật nêu một `--target` duy nhất, nó bị chặn thay vào đó.
`sync` bỏ qua một Agent mà CLI của nó không được cài đặt trên máy này, nên một cấu hình
dùng chung có thể bind các gói tới các Agent mà chỉ một số máy có. Nó in một
dòng cho mỗi Agent bị bỏ qua, chẳng hạn `skipped: omp (not installed here)`, áp dụng
phần còn lại, và vẫn thoát với mã 0; `--json` liệt kê chúng trong `skippedTargets`. Một binding
bị bỏ qua giữ khai báo, biên nhận và mọi việc gỡ bỏ đang chờ của nó, nên lần sync tiếp theo
khi CLI đã được cài đặt sẽ hoàn tất chúng. Source của nó không được tải về, nên nó không cần
tồn tại trên máy này. `sync --target omp` trên một máy như vậy, một
CLI đã cài đặt nhưng đang lỗi, và mọi hành động khác vẫn bị chặn.
`sync --all` **không** bao gồm plugin; hãy dùng `sync plugins` một cách rõ ràng, hoặc thêm
`--plugins` (`sync --all --plugins`) để chạy sync plugin như bước cuối của nó.

Khi một source của plugin không khả dụng, `plugin check` và `plugin sync` không kèm tên gói sẽ báo plugin thất bại, tiếp tục với các plugin còn lại và thoát với mã khác 0. Nếu source thay thế không tải về được, bản cài đặt trước đó vẫn giữ nguyên.

`check` và bản xem trước cập nhật liệt kê những gì mỗi plugin bao gồm. Khi một phiên bản mang đến
thứ mà phiên bản đã cài không có, chẳng hạn hooks, chúng và bản cập nhật đã hoàn tất nêu tên thứ đó
sau `new since the installed version` (`addedComponents` trong `--json` của `check` và `update --dry-run`).

Các mục `git-subdir` của marketplace Claude có thể trỏ tới một thư mục trong cùng kho GitHub. `discover` hiển thị kho, thư mục và ref. `add` đọc manifest ở đó và lưu thư mục cùng ref đó cho `check` và `update`. Nếu nhánh biến mất, bản sao đã cài đặt vẫn giữ nguyên. Nếu ID Claude sẽ thay đổi, bản xem trước hiển thị cả hai ID và chặn một lần cài đặt thứ hai. Cài đặt không tự chuyển sang.

Sau một lần cài đặt hoặc cập nhật thành công một plugin Codex có khai báo hook, Skillshare nhắc bạn xem lại chúng trong `/hooks`. Nếu một phiên đang mở vẫn báo lỗi cũ, hãy tiếp tục (resume) nó.

## Các tùy chọn

| Tùy chọn | Ý nghĩa |
|---|---|
| `--target TARGET` | Lựa chọn có thể lặp lại: `claude`, `codex`, `cursor`, `antigravity` (bí danh `agy`), `antigravity-cli`, `copilot`, `grok`, `muse`, `pi`, `omp`, `opencode`, `herdr-app`, hoặc tên của [một tài khoản khác của một Agent](#accounts); xem bảng khả năng bên dưới |
| `--plugin NAME` | Chọn một plugin từ một source marketplace |
| `--name NAME` | Tên gói logic khi thêm hoặc nhập |
| `--from TARGET` | Nhập từ các marketplace Claude, Codex, Antigravity CLI, Copilot, Grok, Muse, Pi, OMP, OpenCode, hoặc [một tài khoản khác của một Agent](#accounts) |
| `--share` | Ghi [ID gốc và marketplace](#native-ids) của plugin đã nhập vào cấu hình dùng chung, để các máy khác cài đặt nó từ marketplace của Agent (`import` từ Claude hoặc Codex) |
| `--accept-native` | Cho phép `sync` hoặc `update` cài đặt các [ID gốc](#native-ids) mà cấu hình dùng chung khai báo, từ marketplace của chính Agent; cần thiết khi không có việc xem lại qua terminal hay dashboard phê duyệt chúng |
| `--machine-local` | Lưu `enable` hoặc `disable` cho [chỉ máy này](#machine-local), trong trạng thái plugin của nó thay vì cấu hình dùng chung |
| `--all`, `-a` | Cập nhật mọi plugin được quản lý (chỉ `update`; không thể kết hợp với tên gói hoặc `--source-ref`) |
| `--dry-run`, `-n` | Xem trước mà không thay đổi cấu hình Skillshare hay Agent |
| `--source-ref REF` | Nhánh, thẻ (tag) hoặc commit Git cho `discover`, `add` và `update`; chỉ source từ xa |
| `--entry PATH` | Entry JS/TS OpenCode đã build được chỉ định rõ, hoặc một tệp thực thi [trình khởi chạy Herdr](#herdr-app), tương đối với thư mục gốc của gói (`discover` và `add`) |
| `--place` | Yêu cầu thêm panel của mod vào bố cục Herdr đang dùng, thất bại nếu không thể (`add` một mod với `--target herdr-app`; xem [Ứng dụng Herdr](#herdr-app)) |
| `--no-place` | Thêm các tệp của một mod Herdr mà không thêm panel của nó vào bố cục (chỉ `add`) |
| `--revision ID` | Từ chối áp dụng nếu source, cấu hình hoặc danh mục gốc đã thay đổi kể từ bản xem trước |
| `--skills`, `--exclude-skills`, `--all-skills`, `--no-skills` | Chọn những skill nào `unpack` giữ lại (`--include-skills` là bí danh của `--skills`); xem [chọn nội dung để giải nén](#unpack-selection) |
| `--mcp`, `--exclude-mcp`, `--all-mcp`, `--no-mcp` | Tương tự cho các MCP server (`--include-mcp` là bí danh của `--mcp`) |
| `--into DIR` | Thư mục con của source skill nhận các skill đã giải nén (`unpack`) |
| `--force`, `-f` | `unpack`: thay thế các skill và server mà plugin không sở hữu, và ghi đè các chỉnh sửa cục bộ. `update` và `remove` một plugin đã giải nén: cũng ghi đè hoặc gỡ các chỉnh sửa cục bộ. Một skill bị thay thế hoặc bị gỡ sẽ vào trash. Xem [quyền sở hữu](#unpack-ownership) |
| `--accept-audit`, `--skip-audit`, `--audit-threshold LEVEL` (`--threshold`, `-T`) | Các tùy chọn audit cho các skill đã giải nén (`unpack`; `update` một plugin đã giải nén). Xem [audit](#unpack-audit) |
| `--yes`, `-y` | Thêm hoặc thay đổi MCP server mà không hỏi (`unpack`; `update` một plugin đã giải nén) |
| `--json` | Đầu ra máy đọc được; tắt TUI. Một thất bại thoát với mã khác 0: một kế hoạch hoặc kết quả đã in sẽ báo nó, và mọi thất bại khác, chẳng hạn một cấu hình không hợp lệ, in `{"error": "..."}` |
| `--no-tui` | Tắt các menu tương tác; cũng tuân theo `tui: false` |
| `--global`, `-g` | Cấu hình Skillshare toàn cục và phạm vi người dùng gốc |
| `--project`, `-p` | Cấu hình dự án; Claude, Antigravity, Pi, OMP hoặc OpenCode (không bao giờ dự phòng toàn cục) |

Đầu ra JSON bao gồm các đường dẫn source và định danh gốc. Đừng đặt thông tin xác thực
trong các URL source. Một thay đổi thất bại vẫn có thể trả về các kết quả thành công theo từng target;
CLI thoát với mã khác 0 khi bất kỳ target nào thất bại. Hãy kiểm tra kết quả trước khi thử lại.

## Giải nén một Agent Plugin {#unpack}

`unpack` lấy các skill và MCP server khả chuyển ra khỏi một [Agent Plugin](https://agent-plugins.org/specification) (một source có `plugin.json` ở thư mục gốc) và giữ chúng như các tài nguyên độc lập. Các skill nằm trong source skill của bạn và các MCP server trong `mcp.servers`, nên `skillshare sync` thông thường ghi chúng tới mọi Agent đã cấu hình. Không gì được cài đặt như một plugin gốc, và hook, lệnh, agent cùng các server không khả chuyển không được giải nén; kết quả liệt kê chúng là bị bỏ qua.

```bash
skillshare plugin unpack owner/repo --dry-run --json              # Liệt kê nội dung plugin chứa
skillshare plugin unpack owner/repo --skills review,lint --mcp docs
skillshare plugin unpack owner/repo --exclude-skills draft --all-mcp --target claude --target cursor
skillshare plugin unpack ./my-plugin --no-mcp --into my-plugin --name my-plugin -p
skillshare sync --all                                            # Chuyển chúng tới các Agent
```

`SOURCE` là một thư mục hiện có, `owner/repo`, một URL Git HTTPS, hoặc một liên kết `tree` của GitHub; `--source-ref REF` ghim một nhánh, thẻ hoặc commit. Khi source chứa nhiều plugin, hãy chọn một bằng `--plugin NAME`. `--name NAME` đặt tên Skillshare ghi lại (mặc định: tên của plugin); giải nén lại cùng plugin dưới cùng tên sẽ thay đổi lựa chọn của nó, nhưng một plugin khác dưới tên đó bị từ chối.

Không có cờ lựa chọn, `unpack` hỏi trong terminal. Với `--no-tui`, `--json` hoặc không có terminal, nó thất bại và in các skill cùng server của plugin; với `--dry-run` nó in phần khám phá đó và thoát. `--dry-run` kèm một lựa chọn xem trước các mục mà không ghi cấu hình, skill hay server. `--json` in kết quả (`bundle`, `items`, `skipped`, `warnings`).

### Chọn nội dung để giải nén {#unpack-selection}

Skill và MCP server được chọn riêng. Đối với mỗi loại, hãy cho tối đa một trong số:

| Cờ | Ý nghĩa | Các mục plugin thêm sau này |
|---|---|---|
| `--skills a,b` / `--mcp a,b` | Chỉ các mục được nêu tên (danh sách bao gồm) | Được báo là `new upstream ... (not selected)`; không được thêm |
| `--exclude-skills a,b` / `--exclude-mcp a,b` | Mọi thứ trừ các mục được nêu tên | Được thêm bởi lần `update` tiếp theo; một server chờ [xác nhận](#unpack-ownership) |
| `--all-skills` / `--all-mcp` | Mọi thứ (một danh sách loại trừ rỗng) | Được thêm bởi lần `update` tiếp theo; một server chờ [xác nhận](#unpack-ownership) |
| `--no-skills` / `--no-mcp` | Không mục nào thuộc loại này | Không được thêm |

Ít nhất một trong hai loại phải được chọn, và một tên được bao gồm mà plugin không có là một lỗi. Chạy lại `unpack` với một lựa chọn khác sẽ thêm các mục mới và gỡ những mục không còn được chọn.

`--target AGENT` (có thể lặp lại hoặc phân tách bằng dấu phẩy) đặt những Agent nào các MCP server đã giải nén được ghi tới; `--target none` ghi chúng tới không Agent nào. Không có nó, các server tuân theo mặc định MCP. Skill luôn đi tới mọi target, như bất kỳ skill nào trong source của bạn. `--into DIR` đặt các skill trong `DIR/<skill>` dưới source skill, nên chúng không thể xung đột với các skill bạn đã có. Một `DIR` là, hoặc nằm trong, một skill hay một tracked repo sẽ bị từ chối, kể cả với `--force` và `--dry-run`.

### Quyền sở hữu và chỉnh sửa cục bộ {#unpack-ownership}

Một plugin đã giải nén sở hữu các skill và server nó đã ghi. Skill được đánh dấu trong siêu dữ liệu của skill, server trong trạng thái plugin của máy này (một server dự án giống hệt của plugin được nhận diện là thuộc sở hữu trên một bản clone mới).

- Một skill hoặc server cùng tên mà plugin không sở hữu sẽ dừng `unpack`. `--force` thay thế nó; một skill bị thay thế vào trash trước, nên có thể được restore.
- Một skill hoặc server đã chỉnh sửa kể từ khi plugin ghi nó bị `update` bỏ qua và được báo là `modified`. `update --force` ghi đè nó; một skill đã chỉnh sửa vào trash trước.
- Một bản cập nhật thêm server, hoặc thay đổi điều một server chạy hay nhận (lệnh, đối số, URL, `env`, headers hoặc bearer token của nó), dừng lại cho đến khi bạn xác nhận. `unpack` thêm các server bạn chọn mà không hỏi, trừ server mà plugin thêm vào kể từ lần giải nén trước, trừ khi bạn nêu tên nó bằng `--mcp`. Trong terminal Skillshare hỏi; nếu không hãy chạy lại với `--yes`. Việc xác nhận áp dụng cho commit được hiển thị, nên một source đã di chuyển bị từ chối.
- Khi không có terminal, như trong CI hoặc script chạy theo lịch, hoặc với `--json`, Skillshare không thể hỏi. Khi đó `update` hoặc `unpack` cần xác nhận sẽ thoát với mã khác 0 và không ghi gì cho plugin đó; `update --all` vẫn cập nhật các plugin khác. `skillshare plugin update --all --yes` chấp nhận các thay đổi mà không ai xem chúng, nên hãy liệt kê chúng trước bằng `skillshare plugin update --all --dry-run`.
- `skillshare uninstall`, `move`, `update` theo từng skill và trình chỉnh sửa SKILL.md của dashboard từ chối một skill đã giải nén và chỉ ngược về đây. Để loại bỏ một skill, hãy thay đổi lựa chọn bằng `unpack`.
- `skillshare mcp remove` và hộp thoại gỡ MCP của dashboard từ chối một máy chủ mà bundle sở hữu và chỉ ngược về đây. Để loại bỏ một máy chủ, hãy thay đổi lựa chọn bằng `unpack`; `plugin remove` gỡ cả skill lẫn máy chủ của bundle.

### Audit {#unpack-audit}

Mỗi skill được audit trước khi nó được ghi. Một phát hiện ở hoặc trên ngưỡng chặn sẽ dừng toàn bộ việc giải nén (hoặc cập nhật) trước khi bất cứ thứ gì được ghi. Ngưỡng là `--audit-threshold` (`critical`, `high`, `medium`, `low`, `info`, hoặc `c|h|m|l|i`), nếu không là ngưỡng mà `install` dùng: `audit.block_threshold`, nếu không là mức của `audit.profile`, nếu không là mặc định. Dự án lấy những gì nó không đặt từ cấu hình toàn cục. `--accept-audit` tiếp tục và ghi các phát hiện là đã chấp nhận cho commit đã xem lại, nên các lần cập nhật sau không dừng vì chúng nữa. `--skip-audit` bỏ qua việc quét. Chúng là các cờ riêng: chấp nhận giữ một bản ghi, bỏ qua thì không.

### Phạm vi và bản ghi `bundles` {#unpack-bundles}

`unpack` tuân theo `-g` và `-p`; không có cả hai, nó dùng chế độ dự án khi thư mục hiện tại có một cấu hình dự án, nếu không là toàn cục. Mỗi plugin đã giải nén được ghi dưới `bundles:` trong `config.yaml` của phạm vi đó (xem [`bundles`](../targets/configuration.md#bundles)), và điều nó đã ghi được theo dõi trong thư mục trạng thái của máy này.

Khi thư mục nguồn của skill nằm trong dự án, `.gitignore` bỏ qua các skill đã giải nén và `.metadata.json`. Đường dẫn đến plugin cục bộ trong dự án được lưu tương đối so với thư mục gốc của dự án. Khi dùng `--config local` hoặc khi plugin cục bộ nằm ngoài dự án, Git chỉ bỏ qua siêu dữ liệu để bạn có thể commit các skill. Skill đã giải nén mà bạn đã commit cũng vẫn hiện trong Git. Sau khi clone, chạy `skillshare plugin update --all -p` để khôi phục các skill nếu vẫn truy cập được nguồn của plugin. Nếu `plugin remove` hoặc việc thay đổi lựa chọn giữ lại một skill đã chỉnh sửa, skill đó trở thành skill cục bộ và Git có thể thấy nó.

### Các lệnh hằng ngày {#unpack-commands}

| Lệnh | Trên một plugin đã giải nén |
|---|---|
| `plugin list`, `plugin inspect NAME` | Được liệt kê dưới **Unpacked plugins (bundles)** kèm các skill và server nó đã thêm; `--json` có một khóa `bundles`. Một plugin cũng được cài đặt gốc dưới `plugins:` bị gắn cờ, vì các Agent có thể tải bản trùng lặp |
| `plugin check [NAME]` | Báo `up_to_date`, `update_available`, `conflict` hoặc `modified`, cộng các mục thượng nguồn mới; không thay đổi gì. `NAME --target` kiểm tra plugin gốc nếu một plugin dùng chung tên |
| `plugin update NAME` hoặc `--all` | Đọc lại source, audit, và ghi các thay đổi; nhận `--dry-run`, `--source-ref`, `--force`, `--accept-audit`, `--skip-audit`, `--yes`, `--audit-threshold`. `--all` cập nhật các plugin đã giải nén cùng các plugin gốc; `NAME --target` cập nhật plugin gốc nếu một plugin dùng chung tên |
| `plugin remove NAME` | Chuyển các skill của plugin vào trash, gỡ các server của nó và mục `bundles:` của nó. Một skill hoặc server bạn đã chỉnh sửa được giữ lại (nó trở thành của bạn. Ở chế độ toàn cục, một skill từ source git hoặc lưu trữ vẫn có thể được cập nhật từ đó); `--force` cũng gỡ nó. `--dry-run` xem trước. Với `--target`, việc gỡ chỉ áp dụng cho một binding plugin gốc, kể cả khi một plugin đã giải nén dùng chung tên. |
| `sync`, `sync plugins` | `sync plugins` chỉ xử lý các plugin gốc. Chạy `skillshare sync` (hoặc `sync --all`) để chuyển các skill và server đã giải nén |

`skillshare update` và `skillshare check` để yên các skill đã giải nén; nêu tên plugin ở đó thất bại kèm gợi ý dùng `plugin update` hoặc `plugin check`. Dashboard quản lý chúng trên [trang Plugins](./ui.md).

## Hỗ trợ target

| Target | Định dạng | Toàn cục | Dự án | Cập nhật |
|---|---|:---:|:---:|---|
| Claude Code | `.claude-plugin/plugin.json` | Có | Có | Cập nhật gốc. Nếu nội dung plugin được quản lý thay đổi nhưng phiên bản giữ nguyên hoặc để trống, cài lại với `--keep-data`. Bỏ qua plugin đã tắt và chặn nếu CLI không hỗ trợ cờ này. |
| Codex | `.codex-plugin/plugin.json`, manifest gốc Agent Plugins, hoặc manifest Claude | Có | Không | Làm mới source đã xem lại và thêm lại, chỉ khi được bật trong Codex |
| Cursor | `.cursor-plugin/plugin.json` hoặc manifest gốc Agent Plugins | Có | Không | Thay thế bản sao cục bộ đã xem lại |
| Antigravity Desktop | `.antigravity-plugin/plugin.json`, `.gemini-plugin/plugin.json`, hoặc `plugin.json` gốc với một tên rõ ràng | Có | Có | Thay thế bản sao cục bộ đã xem lại |
| Pi | `package.json` với các tài nguyên `pi`, hoặc từ khóa `pi-package` và các thư mục tài nguyên theo quy ước | Có | Có, với sự tin cậy dự án gốc | Làm mới ảnh chụp source được quản lý |
| Oh My Pi | Các plugin cục bộ/Git dựa trên marketplace với siêu dữ liệu tương thích gốc, và các gói `npm:` | Cài đặt/cài đặt lại vào bộ nhớ đệm mới, nhập và gỡ theo phạm vi | Tại điểm neo dự án của OMP | Cập nhật cài đặt lại vào bộ nhớ đệm mới; gỡ giữ bộ nhớ đệm dùng chung; [`prune`](#omp-prune) gỡ những gì không gì dùng |
| OpenCode | `package.json` với một phụ thuộc SDK, entry `.opencode/plugins/`, hoặc `--entry` rõ ràng | Có | Có | Làm mới ảnh chụp source được quản lý |
| Herdr app | `mods/<id>/main.js` gốc trong một source không có manifest plugin, hoặc một trình khởi chạy được nêu bởi `--entry` | Có | Không | Thay thế các tệp Skillshare đã cài đặt |

| Antigravity CLI | `.antigravity-plugin/plugin.json`, `.gemini-plugin/plugin.json`, `plugin.json` gốc, hoặc manifest Claude được `agy` chấp nhận | Có | Không | Làm mới source đã xem lại, chỉ khi trạng thái bật gốc đã biết và đang bật |
| GitHub Copilot CLI | `.plugin/plugin.json`, `.github/plugin/plugin.json`, manifest Claude, hoặc manifest gốc Agent Plugins | Có | Không | Làm mới source đã xem lại, chỉ khi trạng thái bật gốc đã biết và đang bật |
| Grok Build | `.grok-plugin/plugin.json` hoặc manifest Claude | Chỉ nhập/gỡ; cần sự tin cậy gốc để cài đặt | Không | Cập nhật gốc |
| Muse Code | `.muse-plugin/plugin.json`, manifest Claude hoặc Codex, hoặc manifest gốc Agent Plugins | Có | Không | Cài đặt lại ảnh chụp đã làm mới; một plugin bị tắt trong Muse vẫn tắt |
| Kimi Code | `kimi.plugin.json` hoặc `.kimi-plugin/plugin.json` | Chỉ khám phá | Không | Không tự động hóa |
| Hermes | `.hermes-plugin/plugin.yaml` | Chỉ khám phá | Không | Không tự động hóa |
| Devin | `.devin-plugin/plugin.json` | Chỉ khám phá | Không | Không tự động hóa |

Vòng đời không tương tác của Kimi, danh mục hồ sơ/sự đồng ý của Hermes, và sự phân biệt danh mục cục bộ/sự tin cậy/đám mây của Devin chưa được các bộ chuyển đổi này xác minh.
Các định dạng của chúng được hiển thị trong khi khám phá, nhưng việc cài đặt bị tắt kèm một
lý do. Một source khai báo một target không ngụ ý Skillshare có thể quản lý nó.
`list --json` và `discover --json` bao gồm `targetDefinitions` với các thao tác
được phép; việc khám phá cũng phơi bày `targetInfo` cho phiên bản,
thành phần, entry và vấn đề xác thực của mỗi định dạng. Một manifest hỏng được cô lập với
target của nó; một catalog sai định dạng được báo như một cảnh báo mà không ẩn các định dạng hợp lệ.

Một [mod](https://code.claude.com/docs/en/plugins/mods/overview) Claude Code chỉ chạy bên trong Claude Code. Khi `hooks/hooks.json` của một gói Claude liệt kê `modules` và không có sự kiện hook nào, các Agent khác đọc manifest Claude được đề nghị phần còn lại của gói mà không có hook của nó, và không được đề nghị một gói chỉ là mod.

### Một tài khoản khác của một Agent {#accounts}

Một target được khai báo là [một tài khoản khác của một Agent](/docs/reference/targets/configuration#agent-config-dir) cũng là một target plugin, cho `claude`, `codex`, `opencode` và `pi`, cho `muse` với `data_dir` (xem bên dưới), và cho một tài khoản OMP tại thư mục agent của một hồ sơ có tên (xem bên dưới). Skillshare chạy CLI của chính Agent đó đối với thư mục cấu hình của tài khoản, qua `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `OPENCODE_CONFIG_DIR` hoặc `PI_CODING_AGENT_DIR` (`OMP_PROFILE` cho một tài khoản OMP):

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
```

```bash
skillshare plugin add owner/repo --target claude-work
skillshare plugin import demo@market --from claude-work
```

Một tài khoản với [`cli`](/docs/reference/targets/configuration#agent-config-dir) chạy CLI tương thích đó thay vào đó, chẳng hạn `omo` cho một tài khoản Pi, đối với cùng thư mục cấu hình. Một tài khoản Pi cũng đặt `SENPI_CODING_AGENT_DIR` và `OMO_CODING_AGENT_DIR`, những biến mà các bản fork của Pi đọc trước `PI_CODING_AGENT_DIR`. Nếu không tìm thấy CLI, thao tác thất bại; Skillshare không dự phòng sang CLI của chính Agent.

Một tài khoản Muse là một target plugin khi nó có [`data_dir`](/docs/reference/targets/configuration#agent-config-dir). Muse giữ các plugin đã cài đặt dưới `$XDG_DATA_HOME/muse`, điều `config_dir` không bao phủ, nên Skillshare chạy `muse` với `XDG_CONFIG_HOME` và `XDG_DATA_HOME` được đặt thành các thư mục phía trên `config_dir` và `data_dir`. Một tài khoản Muse không có `data_dir` không nhận plugin nào, vì Muse của nó sẽ dùng chung kho plugin của chính bạn.

```yaml
targets:
  muse-work:
    agent: muse
    config_dir: ~/.muse-work/muse
    data_dir: ~/.local/share/muse-work/muse
```

Nếu bạn khởi động Muse đó với `XDG_CONFIG_HOME=~/muse-config` và `XDG_DATA_HOME=~/muse-data`, hãy đặt `config_dir: ~/muse-config/muse` và `data_dir: ~/muse-data/muse`.

Khi `XDG_DATA_HOME` trong shell chạy Skillshare trỏ tới kho của một tài khoản, target `muse` bị chặn, vì nó sẽ quản lý các plugin của tài khoản như của bạn. Hãy chạy Skillshare từ một shell không có nó để quản lý các plugin Muse của chính bạn.

Một tài khoản OMP là một target plugin khi `config_dir` của nó là thư mục agent của một hồ sơ có tên, `~/.omp/profiles/<name>/agent`. Skillshare chạy `omp` (hoặc `cli` của tài khoản) với `OMP_PROFILE=<name>` và chỉ quản lý kho plugin, danh sách đăng ký marketplace và bộ nhớ đệm của hồ sơ đó. Một `config_dir` OMP khác không chuyển hướng kho plugin của OMP và không phải là một target plugin. Khi `OMP_PROFILE` hoặc `PI_PROFILE` trong shell chọn cùng hồ sơ đó, target `omp` thông thường bị chặn đối với nó.

Tài khoản nhận các thao tác của Agent mà nó thuộc về và giữ các binding riêng dưới tên riêng của nó, nên một plugin có thể được cài đặt trong một tài khoản mà không trong tài khoản kia. Tài khoản chỉ tồn tại trong phạm vi toàn cục: các plugin của một dự án thuộc về dự án, không thuộc về một tài khoản. `--target` và `--from` chấp nhận tên tài khoản, và bộ chọn terminal cùng trang Plugins của dashboard liệt kê nó bên cạnh các Agent.

### Cursor và Antigravity

Các bộ chuyển đổi này sao chép toàn bộ plugin vào các thư mục khám phá cục bộ đã được tài liệu hóa.
Chúng không yêu cầu một tệp thực thi CLI hay sửa đổi các registry marketplace:

- Cursor: `~/.cursor/plugins/local/<name>`; các lần nhập cục bộ phải được phép. Tải lại
  Cursor và kiểm tra Customize. Một plugin marketplace đã cài đặt cùng tên
  được ưu tiên hơn một bản sao cục bộ.
- Antigravity desktop: `~/.gemini/config/plugins/<name>` toàn cục; `.agents/plugins/<name>`
  trong một workspace (hoặc một thư mục `_agents/plugins/` hiện có). Nếu cả hai thư mục workspace
  tồn tại, hãy hợp nhất chúng trước. Các manifest gốc được khám phá theo
  thứ tự ưu tiên `.antigravity-plugin/plugin.json`, `.gemini-plugin/plugin.json`,
  rồi `plugin.json` gốc. Các kho nhiều plugin có thể kèm
  `.antigravity-plugin/marketplace.json`; khi có, `antigravity` và
  `antigravity-cli` phân giải độc quyền từ nó và không bao giờ dự phòng sang
  `.claude-plugin/marketplace.json`.
- **agy CLI** độc lập có một kho plugin riêng. Target `antigravity`
  quản lý các đường dẫn khám phá desktop/workspace, không phải kho CLI đó. `agy` chỉ là
  một bí danh target của Skillshare. Hãy dùng `--target antigravity-cli` cho CLI độc lập;
  `--target agy` giữ ý nghĩa desktop hiện có của nó.

Hãy dùng `plugin add` cho các gói cục bộ này. Nhập các thư mục cục bộ có từ trước hoặc
các bản cài đặt marketplace không được hỗ trợ. Skillshare từ chối ghi đè các thư mục
không thuộc sở hữu, symlink, hoặc nội dung được quản lý đã chỉnh sửa cục bộ. Các thư mục Python `__pycache__`
mà hook của một plugin để lại khi chúng chạy không được tính là chỉnh sửa.
Một tên manifest Antigravity
rõ ràng giữ danh tính ổn định qua các lần checkout Git và ảnh chụp.

### Ứng dụng Herdr {#herdr-app}

Target `herdr-app` cài đặt các mod và ứng dụng trình khởi chạy Herdr bằng cách sao chép tệp. Nó
chỉ toàn cục. Việc cài đặt không chạy mã gói. Thư mục nhà của Herdr là
`$HERDR_APP_HOME`, hoặc `~/.config/herdr-app` khi biến đó không được đặt.

Đối với một kho hoặc thư mục cục bộ không có manifest plugin hay catalog marketplace,
Skillshare tìm `mods/<id>/main.js` tại thư mục gốc của source. Đối với một gói bên trong một
kho lớn hơn, hãy dán liên kết thư mục GitHub của nó (thư mục chứa `mods/`),
hoặc dán liên kết `mods/<id>/main.js` của một mod để chỉ chọn mod đó. Skillshare tuân theo
ref của liên kết đó khi cập nhật trừ khi bạn chọn một ref khác bằng `--source-ref`.
Các mod được cài đặt vào `<herdr home>/mods/<id>`.

Trong Dashboard, dán liên kết vào **Repository or folder** và chọn **Find
plugins**. Đối với một trình khởi chạy, cũng nhập đường dẫn của nó trong **Herdr launcher executable**;
để trống cho các mod. Một trình khởi chạy cũng có thể dùng một `package.json` thông thường.
Khi source liệt kê nhiều mod Herdr, hãy chọn bất kỳ tổ hợp nào hoặc dùng **Select all**,
rồi xem lại chúng cùng nhau trước khi áp dụng. Skillshare theo dõi mỗi mod riêng;
nó không nhập các tệp bố cục hay chủ đề.

Khi thêm một mod với một dock `left`, `right`, `top` hoặc `bottom` rõ ràng trong
`mod.json`, **Show the mod panel in Herdr** được chọn theo mặc định, và CLI đặt nó
mà không cần cờ. Với cửa sổ đang mở trên cùng máy tính, bản xem trước bao gồm cài đặt các
tệp và thêm panel của nó vào bố cục đang dùng, kể cả khi cài đặt lại. Cửa sổ
ở lại trên bố cục đó. Mod Skillshare chính hãng thêm nút và panel của nó theo
cùng cách, từ gói Mod hoặc gói Layout của nó. Các vị trí đặt hiện có không bị
trùng lặp. Khi Herdr đóng, Dashboard và CLI chỉ cài đặt các tệp và nói
hãy thêm lại mod khi Herdr mở; `--place` biến điều đó thành một lỗi thay vào đó. Trong
Dashboard, menu của một mod như vậy sau đó đề nghị **Show panel in Herdr**, thao tác chỉ thêm panel
và giữ các tệp đã cài đặt. Để chỉ cài đặt tệp,
hãy bỏ chọn tùy chọn (trên CLI, truyền `--no-place`) trước khi xem trước.

Herdr thay thế các bố cục của chính nó (`main`, `terminals`, `win98`) mỗi lần khởi động, nên trên một
trong số chúng Skillshare trước tiên sao chép nó một lần thành `<name>-skillshare` và chuyển sang bản sao.
Mod tiếp theo được đặt đi vào bản sao đó, chuyển sang nó lần nữa nếu cửa sổ quay lại
bản gốc. Các nút của mỗi mod có ID riêng
(`skillshare-dock-<mod>`, hoặc `skillshare-toggle` và `skillshare-panel` cho
mod Skillshare), nên nhiều mod dùng chung một bố cục mà không thay thế lẫn nhau.

Bỏ chọn Herdr và sync gỡ cài đặt mod và lấy các nút của nó ra khỏi bố cục,
giữ khai báo; cửa sổ không di chuyển. Chọn Herdr và sync
cài đặt lại mod và đặt các nút của nó trở lại. Nếu bố cục đã thay đổi khiến chúng không
còn vừa, mod được cài đặt và kết quả nói như vậy. **Remove** chỉ lấy ra các nút
của chính mod, để lại các chỉnh sửa của bạn và các mod khác. Một bản sao Skillshare đã tạo của một bố cục Herdr
bị xóa, sau khi chuyển cửa sổ trở lại bản gốc, khi không mod nào khác
được đặt trong nó và cả bố cục lẫn kích thước và chủ đề của nó đều không bị thay đổi; nếu không
nó được giữ lại. Các bản sao bố cục được ghi bởi các phiên bản trước vẫn bị tắt
và xóa khi không thay đổi; một bản đã chỉnh sửa được giữ lại mà không có các nút của mod đã gỡ. Hãy mở
Herdr cho bất kỳ việc chuyển bố cục yêu cầu nào.

Các liên kết rời khỏi thư mục của mod không được sao chép.

```bash
skillshare plugin add owner/herdr-mods --plugin my-mod --target herdr-app --no-tui -g
skillshare plugin add owner/lantern --entry bin/lantern-app --target herdr-app --no-tui -g
```

Một ứng dụng trình khởi chạy như Lantern cần `--entry`, đường dẫn tới tệp thực thi của nó bên trong
source. Lệnh lấy tên tệp entry: `bin/lantern-app` trở thành
`lantern-app`. Skillshare sao chép source vào thư mục trạng thái của nó và in đường dẫn entry được quản lý.
Hãy trỏ lệnh của bạn tới đường dẫn đó; nó giữ nguyên qua các lần cập nhật. Trình khởi chạy chỉ hoạt động trên macOS và Linux.

Skillshare sở hữu toàn bộ thư mục đã cài đặt và thay thế nó khi cập nhật. Một chỉnh sửa cục bộ
chặn cập nhật và gỡ bỏ cho đến khi bạn bảo toàn nó. Các tệp ẩn, `node_modules` và `__pycache__` trong một thư mục đã cài đặt bị bỏ qua khi kiểm tra chỉnh sửa, cũng như `jsconfig.json` gốc và các tệp `.d.ts` gốc trong một mod; một
bản cập nhật không giữ chúng. Các tệp source với những tên đó vẫn được sao chép.
Việc gỡ bỏ xóa toàn bộ thư mục,
bao gồm các tệp được tạo ra. Nếu một lần thay thế bị gián đoạn, hãy kiểm tra đường dẫn backup
được Skillshare báo trước khi thử lại.

Skillshare không tiếp nhận một mod hay trình khởi chạy mà nó không cài đặt, và `import` không
được đề nghị. Nếu một mod hay trình khởi chạy cùng danh tính đã tồn tại, `add` từ chối. Hãy di chuyển nó sang một bên trước, rồi thêm lại:

```bash
mv ~/.config/herdr-app/mods/my-mod ~/my-mod.bak
```

`update` báo đường dẫn đã cài đặt, mà không khẳng định mod đang chạy. Herdr tải lại một mod
khi các tệp của nó thay đổi; hãy kiểm tra nó bằng `herdr-app status`. Một mod với `place: none`
không được đặt cho bạn; hãy thêm nó vào một bố cục bằng tay. Herdr có thể đặt các mod khác trong
bố cục khi khám phá lần đầu dựa trên cài đặt `place` của chúng. Gỡ cài đặt không xóa
các mục bố cục do Herdr ghi bên ngoài một bản sao do Skillshare quản lý. Trước một lần cập nhật trình khởi chạy, hãy đóng cuộc trò chuyện
và các màn hình đọc của ứng dụng, rồi mở lại nó sau cập nhật.

Trên một máy không có ứng dụng Herdr (thư mục nhà của nó vắng mặt), `sync`, `check` và
`update` bỏ qua các binding `herdr-app`, bao gồm trình khởi chạy, mà không tải về bất cứ thứ gì,
và các target khác của plugin vẫn chạy. Binding vẫn được khai báo. `add` tới
`herdr-app` trên một máy như vậy bị từ chối. `remove` vẫn gỡ binding mà không tạo thư mục nhà. Các hành động khác bỏ qua binding. Một thư mục nhà tồn tại nhưng không phải thư mục sẽ chặn target.

### Oh My Pi (OMP) {#omp}

OMP dùng vòng đời marketplace của chính nó, không phải các lệnh gói của Pi. Skillshare
quản lý các source plugin cục bộ/Git đã xem lại và nhập các mục marketplace gốc
được xác định là `name@marketplace`:

```bash
skillshare plugin add ./my-omp-plugin --target omp --dry-run --json -g
skillshare plugin add ./my-omp-plugin --target omp --no-tui -g
skillshare plugin import demo@my-market --from omp --dry-run --json -g
```

Việc cài đặt yêu cầu OMP **18.6.1+**, một source cục bộ/Git đã xem lại và một đích bộ nhớ đệm
đã xác minh, chưa từng dùng trước đây cùng một đích runtime cục bộ theo phạm vi vắng mặt.
Tên gói runtime đến từ source đã xem lại, không chỉ tên marketplace.
Các thư mục module hoặc liên kết hiện có chặn việc cài đặt thay vì bị
thay thế; đích được ràng buộc với bản xem trước và được kiểm tra lại trước khi cài đặt.
Bộ chuyển đổi giữ cây plugin cùng nhau,
dùng việc cài đặt marketplace gốc, và xác minh đăng ký kết quả. Catalog có thể dùng
`.omp-plugin/marketplace.json`, với `.claude-plugin/marketplace.json` làm dự phòng
chỉ khi không tồn tại catalog OMP nào. Một mục catalog OMP có thể trỏ tới một gói với
`omp.extensions` hoặc `pi.extensions` trong `package.json`; tên marketplace của nó xác định plugin ngay cả
khi tên npm khác hoặc vắng mặt. Nếu hai catalog đặt cùng plugin trong
các thư mục khác nhau, OMP giữ đường dẫn, phiên bản và thành phần riêng của nó. Việc khám phá dạng văn bản
hiển thị các bản dựng này trên các hàng riêng; JSON giữ một ứng viên logic với
các đường dẫn và siêu dữ liệu theo từng target trong `targetInfo`. `version` dùng chung trống khi
các phiên bản theo target khác nhau hoặc một phiên bản không biết; thêm mà không có Agent không ghi
một phiên bản bản dựng tùy tiện. Một mục OMP thiếu hoặc không hợp lệ không bao giờ
dự phòng sang bản dựng Claude trong khi một catalog OMP tồn tại.
Bản xem trước không gọi `--dry-run` gốc của OMP, thao tác có thể ghi tệp. Hãy xem lại
source trước khi áp dụng: OMP có thể thực thi các extension và công cụ plugin
trong cùng tiến trình ở lần khởi động tiếp theo, mà không có lời nhắc tin cậy dự án. Việc cài đặt không phải bằng chứng rằng các tài nguyên đó đã tải thành công.

**Phụ thuộc npm:** `omp plugin install` sao chép một plugin mà không cài đặt các
gói nó nhập. Khi `package.json` của plugin liệt kê `dependencies` hoặc
`optionalDependencies`, Skillshare sau đó chạy
`bun install --production --omit=peer --ignore-scripts` trong thư mục bộ nhớ đệm OMP
đã cài đặt nó vào, nên một source không cần kèm `node_modules`. bun dùng một
lockfile trong thư mục riêng của plugin; một lockfile ở thư mục gốc của một kho lớn hơn
không được sao chép. Không script cài đặt nào chạy, bao gồm `postinstall` của chính plugin, nên một
phụ thuộc với mã gốc phải kèm một bản build sẵn. Các phụ thuộc peer bị bỏ qua
vì OMP tự cung cấp runtime Pi. Các phụ thuộc không phải một phần của
ảnh chụp đã xem lại. bun phải có trên `PATH` trên máy chạy Skillshare;
không có nó việc cài đặt bị chặn. Nếu bun thất bại, Skillshare gỡ plugin
khỏi phạm vi đó lần nữa bằng bộ chuyển đổi theo phạm vi được mô tả bên dưới và giữ
bộ nhớ đệm: hãy chạy lệnh `bun install` được hiển thị trong thông báo trong thư mục đó để xem
tại sao, rồi sync lại. Một bản cập nhật gỡ phiên bản trước trước khi cài đặt
phiên bản mới, nên một bản cập nhật thất bại để lại không phiên bản nào trong phạm vi đó cho đến lần sync đó.
Các bản cập nhật cài đặt lại vào một bộ nhớ đệm mới, nên chúng cài đặt lại các phụ thuộc.
Khi `sync` hoặc `update` tìm thấy một plugin mà thư mục bộ nhớ đệm của nó thiếu các phụ thuộc
`package.json` của nó liệt kê, như một bản cài đặt bởi một phiên bản Skillshare trước hoặc một lần cài đặt bun
bị gián đoạn để lại, kế hoạch nói như vậy và việc áp dụng nó chạy cùng
`bun install` ở đó. Nếu điều đó thất bại, plugin vẫn được cài đặt như trước; không có
bun, kế hoạch chỉ nói điều còn thiếu và phần còn lại của lần sync tiếp tục.
`doctor` cũng báo một plugin như vậy.

**Giới hạn bộ nhớ đệm dùng chung trong OMP 18.6.1+:** việc gỡ cài đặt và nâng cấp gốc của nó có thể
xóa hoặc thay thế các tệp bộ nhớ đệm plugin vẫn được tham chiếu bởi một dự án khác.
Trước 18.13.0 chúng chỉ kiểm tra registry người dùng và registry của dự án hiện tại.
Từ 18.13.0 chúng cũng kiểm tra các dự án trong
chỉ mục `project_registries.json` của OMP, chỉ mục chỉ liệt kê các dự án được cài đặt vào kể từ
phiên bản đó. Cả hai đều không thiết lập tính an toàn của các thao tác đó trên mọi dự án.
Skillshare không gọi các lệnh phá hủy đó. **Remove** và
tắt-rồi-sync thay vào đó dùng một bộ chuyển đổi theo phạm vi xóa mục registry của bản cài đặt,
lựa chọn runtime và liên kết `node_modules` đã xác minh. Plugin
bị gỡ cài đặt khỏi phạm vi đó, không chỉ bị tắt. Bộ nhớ đệm dùng chung, marketplace
và cài đặt plugin được giữ lại; [`plugin prune`](#omp-prune) gỡ những thứ không gì dùng.
Cài đặt lại tự động chọn một danh tính marketplace/bộ nhớ đệm mới khi bộ nhớ đệm cũ
vẫn tồn tại, mà không thay thế các tệp một dự án khác có thể dùng. Các đích bộ nhớ đệm không đọc được,
được liên kết hoặc không phải thư mục vẫn bị chặn. Khi một marketplace thuộc sở hữu
đã được đăng ký, catalog của nó được làm mới trước khi cài đặt.

Việc gỡ bỏ yêu cầu hợp đồng siêu dữ liệu 18.6.1+ đã xác minh, JSON không mơ hồ và
quyền sở hữu liên kết runtime đã được chứng minh. Một mục registry gốc hiện có phải khớp
phạm vi và có một phiên bản cùng đường dẫn bộ nhớ đệm đã xác minh, kể cả khi phiên bản binding
khác. Một thư mục module thật,
liên kết ngoại lai, xung đột phụ thuộc npm hoặc chủ sở hữu runtime mơ hồ bị từ chối.
Nếu manifest bộ nhớ đệm thiếu, bộ chuyển đổi yêu cầu một khóa runtime-lock duy nhất
mà liên kết cục bộ theo phạm vi của nó trỏ tới bộ nhớ đệm của bản cài đặt đó; nó không bao giờ đoán
tên marketplace và báo thành công trong khi liên kết runtime thực tế vẫn được cài đặt.
Các bản cài đặt đang hoạt động không xác minh được vẫn bị chặn. Nếu việc gỡ cài đặt gốc đã
gỡ bộ nhớ đệm, đăng ký và liên kết/lựa chọn runtime, Forget chỉ loại bỏ
binding Skillshare cũ; thư mục `node_modules` của một plugin khác không chặn nó.
Các thay đổi tệp gốc làm mất hiệu lực bản xem trước. Việc gỡ bỏ hoàn tất một phần có thể được
thử lại từ bộ nhớ đệm và danh tính binding được giữ lại mà không lưu các backup cài đặt gốc
đầy đủ. Các lần ghi trên Windows còn yêu cầu ACL riêng tư xác minh được;
Skillshare không thay đổi quyền để khiến chúng đạt. Không mã extension nào chạy.

Bộ chuyển đổi tuần tự hóa các lần gỡ bỏ của Skillshare và kiểm tra các bản sửa đổi tệp gốc, nhưng
các lệnh plugin của OMP không tham gia khóa của nó; đừng chạy các thay đổi plugin gốc
đồng thời. Đây không phải một giao dịch gốc nhiều tệp nguyên tử.
Một bản cập nhật không bao giờ chạy nâng cấp gốc của OMP. Nó gỡ đăng ký của phạm vi này bằng
cùng bộ chuyển đổi, rồi cài đặt commit đã xem lại dưới một danh tính bộ nhớ đệm mới, nên
bộ nhớ đệm được giữ lại vẫn còn cho các dự án khác. Nó tải xuống và kiểm tra commit đó
trước khi gỡ bỏ: khi không đọc được source, bản cài đặt cũ vẫn như trước
và bản cập nhật được báo là thất bại. Nếu việc cài đặt thất bại sau khi gỡ bỏ,
binding bị để ở `pending: install` và lần `update` tiếp theo hoàn tất nó. Khi việc gỡ bỏ không thể xác minh,
bản cập nhật bị chặn; `update --all` báo nó là thất bại kèm lý do và
tiếp tục các target khác. Mã đã nhập
không bao giờ được nâng cấp mà không có một source đã xem lại.

Các thao tác dự án yêu cầu thư mục gốc đã chọn khớp điểm neo dự án gốc của OMP;
chúng không bao giờ âm thầm cài đặt toàn cục hoặc trong một dự án tổ tiên. Các hồ sơ có tên
được chọn bằng `OMP_PROFILE` hoặc `PI_PROFILE` (`OMP_PROFILE` thắng bất cứ khi nào nó được
định nghĩa; `default` hoặc giá trị rỗng chọn hồ sơ mặc định). Mỗi hồ sơ có tên có kho plugin,
danh sách đăng ký marketplace và bộ nhớ đệm riêng dưới `~/.omp/profiles/<name>/`, hoặc dưới
thư mục gốc dữ liệu XDG của nó khi thư mục hồ sơ đó tồn tại ở đó, và Skillshare chỉ đụng tới
hồ sơ được chọn. Một tài khoản OMP được khai báo với `agent: omp` và
`config_dir: ~/.omp/profiles/<name>/agent` được cung cấp như một target plugin gắn với hồ sơ
đó; một thư mục cấu hình khác không chuyển hướng kho plugin của OMP và không phải là một target
plugin. Khi hồ sơ được chọn đã được một target tài khoản OMP quản lý, target `omp` thông thường
bị chặn đối với hồ sơ đó để hai target không bao giờ quản lý cùng một kho; hãy dùng target
tài khoản hoặc chọn một hồ sơ khác. Các plugin mà target thông thường đã cài đặt ở đó trước khi
bạn khai báo tài khoản vẫn thuộc về nó: khi hồ sơ đó đang được chọn, hãy gỡ chúng bằng `--target omp`,
rồi thêm chúng vào tài khoản. Tài khoản chỉ có ở phạm vi toàn cục, nên chế độ dự án luôn đi theo hồ sơ
được chọn. Vì target `omp` thông thường giữ một biên nhận cục bộ cho
mỗi plugin, việc chuyển `OMP_PROFILE`/`PI_PROFILE` sang một hồ sơ khác sẽ chặn sync, import và
remove của plugin đó với `Native account or scope changed`; để quản lý cùng một plugin trong
nhiều hồ sơ, hãy khai báo một target tài khoản OMP cho mỗi hồ sơ. Việc quản lý plugin đi theo
hồ sơ được chọn, trong khi skill và MCP của target `omp` thông thường vẫn dùng
`~/.omp/agent` mặc định trừ khi `PI_CODING_AGENT_DIR` được đặt. `PI_CONFIG_DIR`, và
`PI_CODING_AGENT_DIR` trong hồ sơ mặc định, vẫn chặn việc quản lý plugin. Một bộ nhớ đệm gốc
đã di dời làm mất hiệu lực một bản xem trước hiện có.

Các gói npm/Git/link gốc hiển thị trong danh mục nhưng không được nhập như
các plugin marketplace. Hãy quản lý các gói đó trong OMP, hoặc thêm gói npm bằng
Skillshare như mô tả bên dưới. Đừng sao chép riêng các extension, hook,
skill hoặc mục MCP của một plugin vào các tài nguyên khác của Skillshare.

#### Dọn dẹp các marketplace OMP cũ {#omp-prune}

Mỗi bản cập nhật OMP cài đặt vào một danh tính marketplace và bộ nhớ đệm mới và giữ
danh tính cũ, vì một dự án khác vẫn có thể dùng nó. `plugin prune` gỡ những thứ
không gì dùng:

```bash
skillshare plugin prune --target omp --dry-run -g   # Liệt kê điều sẽ bị gỡ
skillshare plugin prune --target omp -g             # Gỡ nó
```

Mỗi lần chạy chỉ xử lý một kho plugin. Với một [tài khoản OMP](#accounts), hãy truyền tên của nó,
chẳng hạn `--target omp-work`.

Chỉ các marketplace cấu hình này đã tạo mới là ứng viên: một marketplace `skillshare-*`
được đăng ký từ thư mục ảnh chụp của cấu hình này, hoặc một thư mục bộ nhớ đệm
mà ảnh chụp của nó vẫn còn ở đó. Một marketplace ở lại khi trạng thái plugin của cấu hình này
vẫn nêu tên nó, OMP liệt kê nó là đã cài đặt, hoặc một trong những thứ này tham chiếu tới bộ nhớ đệm của nó bằng một
mục registry hoặc một liên kết `node_modules`:

- registry plugin người dùng;
- registry của dự án hiện tại, trong chế độ dự án;
- mỗi dự án trong chỉ mục `project_registries.json` của OMP;
- mỗi dự án bất kỳ cấu hình Skillshare nào trên máy này đã cài đặt các plugin OMP vào.

Đối với mỗi marketplace nó gỡ, Skillshare chạy `omp plugin marketplace remove`, thao tác chỉ loại bỏ
đăng ký và bản sao catalog của OMP, rồi xóa các thư mục bộ nhớ đệm plugin của nó
và ảnh chụp của nó. Nếu một trong các registry đó, chỉ mục hoặc một trạng thái plugin không thể
đọc, không gì bị gỡ. Một dự án không nguồn nào biết tới không được kiểm tra: một dự án nơi
bạn đã tự cài đặt plugin của một marketplace Skillshare bằng `omp plugin install`,
dùng một phiên bản OMP trước 18.13.0. Các marketplace một cấu hình khác đã tạo, chẳng hạn
của chính một dự án, được để cho `prune` của cấu hình đó.

Trong terminal, prune liệt kê điều nó sẽ gỡ và hỏi trước; với `--no-tui` hoặc
`--json` nó gỡ mà không hỏi. `--json` báo các mục `removed` và `kept`
kèm các thư mục bộ nhớ đệm, ảnh chụp và kích thước của chúng. `update` không bao giờ prune.

#### Các gói npm cho Oh My Pi

`plugin add npm:<package>` cũng cài đặt một gói đã xuất bản lên npm vào OMP, ở phạm vi người dùng
hoặc dự án:

```bash
skillshare plugin add npm:@scope/package --target omp --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target omp --no-tui -p
```

`omp plugin install --scope project` của chính OMP không chấp nhận các source npm, và
Skillshare không chạy nó với một source như vậy. Thay vào đó Skillshare hỏi registry npm công khai
(`registry.npmjs.org`) về gói, tải xuống tarball của nó, kiểm tra nó đối chiếu
tính toàn vẹn sha512 registry xuất bản, và giải nén nó. Bản xem trước liệt kê bản sao đó,
và OMP cài đặt nó qua đường marketplace ở trên, tiếp theo là bước bun cho
các phụ thuộc npm của nó. Không script cài đặt nào chạy. `package.json` của gói phải khai báo
`omp.extensions` hoặc `pi.extensions`; nếu không hàng OMP bị chặn và một target Pi trong
cùng lần thêm vẫn được cài đặt. Khi gói chứa nhiều plugin, hãy chọn một bằng
`--plugin`. Các liên kết và mục đặc biệt khác trong tarball bị bỏ qua, và một mục mà
đường dẫn của nó rời khỏi gói sẽ từ chối toàn bộ gói.

OMP nhận tên gói đơn thuần, cho phiên bản mới nhất của npm, hoặc một phiên bản chính xác chẳng hạn
`npm:<package>@1.2.0`. Một khoảng hoặc thẻ bị từ chối, vì nó có thể thay đổi sau khi xem lại.
Nếu npm xuất bản một phiên bản mới giữa bản xem trước và lần áp dụng, lần áp dụng yêu cầu bạn
xem trước lại. `check` so sánh phiên bản đã ghi với bản mới nhất của npm mà không tải xuống
gói, và `update` cài đặt phiên bản mới qua cùng lần làm mới như bất kỳ source OMP
nào; một gói được thêm với một phiên bản chính xác ở lại trên nó. Skillshare luôn hỏi
registry công khai, kể cả khi một `.npmrc` nêu một registry khác cho gói, nên một
gói chỉ xuất bản lên một registry riêng tư không thể được thêm vào OMP.

Thêm với cả target Pi và OMP ghi một gói. Pi tải xuống bản sao riêng của nó và
chạy các script cài đặt của nó, như mô tả dưới các gói npm từ pi.dev; OMP cài đặt
bản sao Skillshare đã tải xuống. `import --from omp` vẫn không nhập một gói npm OMP
đã cài đặt bằng bun.

#### Chọn các extension OMP độc lập

Mở tab **Extensions** của một target OMP để xem lại lựa chọn dựa trên tệp. Các thẻ nhóm
tệp theo source và phạm vi, với plugin được nhóm theo thư mục gốc gói đã kiểm tra của chúng
và các tệp khác theo thư mục. Danh sách tệp vẫn hiển thị. Các thẻ plugin dùng một biểu tượng
gói và tiêu đề `Plugins · <name>` từ danh tính gói gốc, không phải
tên thư mục extension. Các phiên bản manifest đã biết và phạm vi vẫn hiển thị, với một
biểu tượng điều hướng **Open Plugins** thay vì các thẻ nguồn lặp lại. Các thư mục dùng chung
tương đối với plugin, và các đường dẫn tệp đầy đủ vẫn ở trong tooltip. **Details** dùng
cùng bố cục hai cột có nhãn như Pi cho source đầy đủ, tên gốc, các định danh
lựa chọn và ghi chú. Siêu dữ liệu danh tính thiếu dự phòng sang thư mục đã kiểm tra;
không danh tính hay phiên bản gói nào bị đoán. Các lý do chỉ đọc
và liên kết tới Hooks hoặc Plugins vẫn hiển thị cùng các mục của chúng.
Các module độc lập được hỗ trợ có công tắc; **Preview** hiển thị thay đổi và **Apply**
chỉ ghi `disabledExtensions` trong tệp cài đặt YAML gốc đã chọn.
Các thư mục toàn cục, dự án và tài khoản được cấu hình rõ ràng vẫn riêng biệt.
Trình chỉnh sửa bảo toàn YAML và chú thích không liên quan, kiểm tra bản sửa đổi đã xem lại
lần nữa dưới khóa gốc của OMP, và từ chối các lần ghi cũ hoặc bận.

Việc chỉnh sửa lựa chọn yêu cầu một gói OMP **18.6.1+** xác minh được phía sau trình khởi chạy đã chọn.
Các phiên bản không xác định, tệp nhị phân độc lập và trình khởi chạy bao bọc vẫn
chỉ đọc. Việc kiểm tra này đọc siêu dữ liệu gói mà không chạy OMP. Các nhóm module cùng tên,
các tệp rõ ràng bỏ qua bộ lọc tên bị tắt, các factory `hooks/pre|post` xung quanh,
lựa chọn không chắc chắn và các đường dẫn được liên kết là chỉ đọc.
Các mục thuộc sở hữu hook và thuộc sở hữu plugin ở lại với các trình quản lý tương ứng của chúng.

Backup ghi lựa chọn trước/sau và các hash cài đặt dưới
`omp-extensions/backups` trong thư mục trạng thái của Skillshare, không phải các giá trị YAML
không liên quan hay thông tin xác thực. Nó là một bản ghi khôi phục lựa chọn, không phải một
restore toàn bộ cài đặt. Một lần áp dụng thành công mô tả cấu hình trên đĩa, không phải một extension
đang chạy; khởi động lại/tải lại vẫn là một hành động của OMP.

### Pi và OpenCode

Pi giữ đăng ký toàn cục đầu tiên và đăng ký dự án cuối cùng của một
gói. Nếu một source toàn cục trước đó hoặc dự án sau đó có danh tính chưa giải quyết,
Skillshare không thể chứng minh mục nào sở hữu một gói và giữ các mục có khả năng bị che khuất
ở trạng thái Unknown/chỉ đọc, bao gồm các delta dự án được thừa hưởng. Nó không đoán
danh tính bằng cách loại bỏ các truy vấn URL. Các mục đã được chứng minh ngoài sự mơ hồ đó vẫn chỉnh sửa được.

Pi dùng `pi install` / `pi remove`; danh mục đọc các cài đặt gói đã được tài liệu hóa
mà không tải mã extension. `PI_CODING_AGENT_DIR` được tuân theo. Sự tin cậy dự án Pi
phải được thiết lập trong Pi; Skillshare không truyền `--approve` cho bạn.

#### Các gói npm từ pi.dev {#npm-packages-from-pidev}

`plugin add npm:<package>` cài đặt một gói đã xuất bản lên npm, chẳng hạn một gói được liệt kê trên
[pi.dev](https://pi.dev/packages), qua chính Pi:

```bash
skillshare plugin add npm:@scope/package --target pi --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target pi --no-tui -g
```

Pi tải xuống gói và chạy các script cài đặt của nó, nên Skillshare không thể xem lại
nội dung của nó trước; hãy kiểm tra gói trên pi.dev hoặc npm trước khi thêm nó. `discover` không
chấp nhận các source npm, và một source npm không nhận `--source-ref` hay `--entry`, cũng không `--plugin`
trừ khi một target OMP được chọn.
Chỉ các target Pi, bao gồm một tài khoản Pi chạy `pi`, và Oh My Pi nhận các source npm;
Oh My Pi cài đặt chúng khác đi, như mô tả dưới các gói npm cho Oh My Pi. Đối với một tài khoản Pi
chạy một tệp thực thi khác, hãy cài đặt gói bằng tệp thực thi đó, rồi nhập nó.
Với `--project`, Pi cài đặt gói vào cài đặt của dự án; khi dự án
có một thư mục `.pi`, Pi chỉ thay đổi các gói của nó sau khi bạn tin cậy dự án trong Pi.

Pi giữ một mục cho mỗi tên gói. Nếu Pi đã có cùng source, `add` nhập
nó; một phiên bản khác của gói được cài đặt, và Pi thay thế source của mục đó.
`update` chạy `pi update`, trừ một gói được ghim ở một phiên bản chính xác, gói Pi
giữ lại: hãy thêm lại gói với phiên bản mới thay vào đó. Đối với một gói được thêm mà không có
phiên bản, `check` so sánh phiên bản trong `package.json` của gói đã cài đặt với
phiên bản thẻ `latest` của npm nêu trên registry công khai, và `update` để yên một gói đã
ở phiên bản đó. Một gói được thêm với một khoảng phiên bản hoặc thẻ, một gói mà
môi trường hoặc một `.npmrc` gửi tới một registry khác, hoặc một gói mà phiên bản của nó không phải một
`X.Y.Z` thông thường, được báo là điều cần kiểm tra trong Pi. Dashboard hiển thị phiên bản đã cài đặt của mọi gói Pi, trên
trang Plugins và trong tab Extensions của một target Pi. Khi bạn đã tắt một số
extension của gói, Pi giữ các rule đó trên phiên bản mới, và Skillshare ghi chúng
lại để một lần cài đặt lại sau restore chúng. Một gói Pi mà một gói Skillshare khác
đã quản lý bị từ chối; hãy cập nhật hoặc gỡ gói đó thay vào đó.

Trong hộp thoại thêm của dashboard, bạn có thể dán lệnh `pi install npm:<package>` hoặc
địa chỉ pi.dev của gói; cả hai trở thành source `npm:` của nó.

#### Chọn các extension của một gói

Trong dashboard, trang target của `pi` và của một tài khoản Pi có một tab **Extensions**.
Nó liệt kê mỗi mục gói trong `settings.json` của target đó kèm các
extension bộ lọc của nó chọn. Các gói do Skillshare quản lý dùng một biểu tượng gói
và tiêu đề `Plugins · <name>`, khớp với các thẻ plugin OMP. Chúng giữ phiên bản đã cài đặt,
phạm vi và hình dạng ghi đè dự án liên quan; biểu tượng điều hướng mở
Plugins. Các gói Pi không được quản lý giữ danh tính gốc và biểu tượng Pi của chúng. Cách trình bày
này không thay đổi quyền sở hữu hay các rule chọn extension. Các hàng extension
vẫn hiển thị; **Details** hiển thị độc lập source và các rule bộ lọc.
Một công tắc ghi một rule `+path` hoặc `-path` chính xác
vào danh sách `extensions` của mục đó. Khi việc gỡ rule chính xác của chính tệp đã
cho trạng thái công tắc yêu cầu, công tắc gỡ rule đó thay vào đó, nên việc bật một
tệp trở lại điều các rule còn lại chọn không để lại rule nào. **Remove rule**,
được hiển thị khi công tắc sẽ không tự gỡ rule, xóa rule chính xác cho
tệp đó, được ghi như một đường dẫn tương đối hoặc tuyệt đối, và tệp sau đó tuân theo các
rule còn lại; bản xem trước hiển thị kết quả. Apply hiển thị một bản xem trước trước và
chỉ chỉnh sửa các danh sách đó: các khóa khác của mục, các bộ lọc `skills`, `prompts` và
`themes` của nó, các rule glob và `!`, và phần còn lại của tệp giữ nguyên đúng như
đã ghi. Một mục chuỗi trở thành `{"source": ...}` để nó có thể chứa một rule. Đối với một
mục chuỗi, Pi chỉ lấy skill, prompt và theme của một gói từ manifest `pi`
của nó, trong khi một mục đối tượng cũng tải chúng từ các thư mục `skills`,
`prompts` và `themes` của gói khi manifest bỏ qua chúng. Một mục chuỗi
của một gói với một thư mục như vậy là chỉ đọc, vì Skillshare không thể hiển thị rằng việc
chuyển đổi nó để lại các tài nguyên đó như cũ. Một source là một tệp cũng
chỉ đọc, vì Pi tải nó như cũ và bỏ qua các bộ lọc. Một đăng ký npm phạm vi người dùng không có bộ nhớ đệm được quản lý là Unknown/chỉ đọc, không
nhất thiết chưa cài đặt: Pi có thể dùng một thư mục gốc npm/pnpm toàn cục cũ mà Skillshare
không thăm dò. Nếu tệp đã thay đổi sau bản xem trước, hoặc Pi giữ khóa cài đặt của nó, không gì được ghi.
Một thư mục khóa trống cũ hơn ngưỡng cũ 10 giây của Pi chỉ có thể được thu hồi
nếu inode và mtime của nó không thay đổi. Các khóa mới, đã gia hạn, đã thay thế, không trống,
tệp và symlink bị từ chối. Việc thu hồi tuân theo giao thức khóa cũ của Pi;
tuổi không chứng minh một chủ sở hữu đã chết, và việc kiểm tra/gỡ cuối cùng không phải một CAS nguyên tử.
Trong khi ghi, Skillshare giữ khóa đó theo cách Pi làm và không ghi gì nếu nó
mất khóa. Trước mỗi lần áp dụng, Skillshare lưu một bản ghi bền vững của các danh sách extension đã thay đổi
và các hash tệp trước/sau. Các bản ghi thành công được giữ
mà không tự cắt tỉa; nếu Apply thất bại, chỉ bản ghi mới cho lần thử đó
bị gỡ. Đây không phải một bản sao của `settings.json` và không thể restore toàn bộ tệp. Tab liệt kê mọi gói trong cài đặt, bao gồm những gói được cài đặt bằng chính Pi, chẳng hạn các gói `npm:` từ [pi.dev](https://pi.dev/packages). Skillshare chỉ cài đặt và gỡ các gói qua `plugin`: `plugin add` nhận một thư mục cục bộ, một source Git hoặc một [gói npm](#npm-packages-from-pidev), và `plugin import --from pi` tiếp nhận một gói được cài đặt bằng Pi.

Skillshare đọc các gói mà không chạy chúng, nên tab hiển thị điều cài đặt
chọn (công tắc và ghi chú lựa chọn), không phải Pi đã tải chúng hay chưa; hãy tải lại Pi
sau khi áp dụng. Một tệp cài đặt nêu tên nhưng gói thiếu được đánh dấu là
thiếu. Một lựa chọn Skillshare không thể suy ra hiển thị **Can't tell** kèm lý do
và nơi thay đổi nó, không bao giờ một trạng thái bật hay tắt bị đoán. Việc chỉnh sửa cần Pi của chính target
là 0.99.2 trở lên (phiên bản cũ nhất được kiểm tra đối chiếu chính Pi) và
cài đặt JSON nghiêm ngặt; một phiên bản cũ hơn là chỉ đọc và tab nói phiên bản nào nó tìm thấy. Một tài khoản Pi chạy một
tệp thực thi khác là chỉ đọc, và Skillshare không chạy nó. Một mục mà
danh sách của nó là `[]` (không gì tải) là chỉ đọc, cũng như bất kỳ extension nào được quyết định bởi một
mẫu Skillshare không thể đánh giá, chẳng hạn `?` đối chiếu một emoji. Một mục với một
source trống, hoặc mà source hay rule của nó chứa một escape surrogate UTF-16 không cặp
hoặc UTF-8 không hợp lệ, được để như đã ghi và chỉ đọc, vì Skillshare không thể đọc nó
chính xác như Pi làm. Pi chỉ dùng mục toàn cục đầu tiên của một gói, nên khi
Skillshare không thể đọc mục đó, các mục sau của gói cũng chỉ đọc.

Một dự án sync tới Pi có cùng tab trên trang dự án của nó. Nó hiển thị mỗi
gói như cài đặt của dự án chọn nó trên các cài đặt toàn cục, được đánh dấu là
thừa hưởng từ `pi (global)` hoặc là một ghi đè dự án. Một công tắc lưu một rule chỉ vào
`.pi/settings.json` của dự án, theo cách `pi config` làm: một gói toàn cục
nhận một mục dự án `{"source": ..., "autoload": false, "extensions": [...]}`
chỉ thay đổi các tệp nó nêu tên và để mục toàn cục như cũ. Một source cục bộ
được ghi tương đối với `.pi`, một source npm hoặc git như cài đặt toàn cục
có nó. Khi rule dự án cuối cùng của một mục như vậy bị gỡ, mục bị
gỡ chỉ khi điều đó không thể phơi bày các bộ lọc của một đăng ký trước đó; nếu không
ghi đè thắng trống được giữ lại. Chỉ JSON `false` rõ ràng mới nghĩa là một delta;
`autoload: null` không phải `false`. Một mục dự án với `autoload: false` và không có mục toàn cục chỉ tải các
tệp nó nêu tên bằng `+`. Tệp, và thư mục `.pi` của nó, chỉ được tạo khi bạn
áp dụng. Cài đặt toàn cục và `trust.json` của Pi không bao giờ được ghi, và
Skillshare không bao giờ tin cậy một dự án cho bạn: Pi chỉ dùng cài đặt của dự án nếu
nó tin cậy dự án. Một source toàn cục mang thông tin xác thực hoặc một truy vấn không bao giờ
được sao chép vào một dự án, nên gói đó chỉ đọc ở đó, và mọi
gói cũng vậy khi cài đặt của dự án có một mục Skillshare không thể đọc. Apply
giữ khóa của Pi trên tệp dự án và kiểm tra cả hai tệp cài đặt cùng
gói lần nữa ngay trước khi nó ghi. Các extension trong các thư mục `extensions` của chính Pi,
bao gồm các tệp được liên kết ở đó bởi [extras](./extras.md), được liệt kê
chỉ đọc kèm nơi thay đổi chúng; một dự án liệt kê thư mục riêng của nó, thư mục Pi
chỉ đọc nếu nó tin cậy dự án, và thư mục toàn cục.

OpenCode v1 đăng ký tệp entry được quản lý; v2 đăng ký thư mục gói như một URL tệp trong `opencode.json` hoặc
`opencode.jsonc` hiện có, bảo toàn chú thích và các mục không liên quan. Phiên bản 1
dùng `plugin`; phiên bản 2 dùng `plugins`. `XDG_CONFIG_HOME` và một `OPENCODE_CONFIG` toàn cục
tuyệt đối được tuân theo; các ghi đè mơ hồ hoặc không được hỗ trợ bị từ chối.
Skillshare hỏi CLI OpenCode phiên bản của nó để chọn lược đồ: CLI mà
[`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli)
nêu tên, nếu không `opencode` trên PATH, nếu không CLI OpenCode Desktop đóng gói.
Một gói thư mục v2 mà [`hooks`](./hooks.md) đăng ký trong cùng mảng `plugins`
(`plugins/skillshare-NAME`) thuộc về hook; `plugin list` và
`plugin import` không hiển thị nó.

Một source OpenCode v1 cục bộ cần entry đã build của nó (`main`, một export gốc chuỗi, hoặc `index.js`). v2 dùng trình tải thư mục: `name` cộng một export gốc chuỗi hoặc `./server`, hoặc một tệp `server`/`index` gốc (`.ts`, `.tsx`, `.js`). `--entry` không ghi đè việc tải thư mục v2; các export server có điều kiện và dự phòng bị từ chối. Cả `@opencode-ai/plugin` và `@opencode/plugin` đều xác định các gói OpenCode. Manifest và các yêu cầu phụ thuộc vẫn không thay đổi. Skillshare không
chạy các script build hay cài đặt phụ thuộc vào source. Đăng ký không phải
bằng chứng module đã tải thành công; hãy kiểm tra OpenCode sau khi tải lại.

Import chấp nhận các source gói Pi thông thường và, trên Pi 0.99.2 trở lên,
các mục đối tượng đã lọc với các source và hình dạng tùy chọn được hỗ trợ. Bản xem trước liệt kê
tên các trường được giữ lại, không bao giờ các giá trị mờ. Import không thay đổi cài đặt gốc
hay các tệp đã cài đặt. Mục gốc được giữ trong trạng thái Skillshare riêng tư;
biên nhận cục bộ chỉ lưu digest của nó. Sync/update giữ mục trực tiếp. Khi
gỡ cài đặt, Skillshare thu thập các rule và tùy chọn mới nhất của nó; cài đặt lại restore
đối tượng đó trước việc cài đặt gốc, tránh một cửa sổ bật theo mặc định.
Nhiều lần restore trong một Apply chỉ nhận diện các lần ghi chính xác của chính Apply đó;
các thay đổi cài đặt không liên quan vẫn dừng các lần restore sau.
Hãy giữ trạng thái riêng tư cùng các binding này: một bản ghi thiếu, đã sửa đổi, hoặc chéo target
chặn việc restore. Trên Windows, các thư mục đăng ký mới dùng ACL chủ sở hữu/SYSTEM được bảo vệ. Các thư mục và bản ghi hiện có phải chỉ cấp quyền truy cập cho người dùng hiện tại và
các chủ thể SYSTEM/Administrators đặc quyền; các ACL không an toàn hoặc không xác minh được từ chối import
hoặc restore. Skillshare không ghi lại các ACL hiện có: hãy giữ các bản ghi và sửa
bảo vệ quyền truy cập của chúng với tư cách chủ sở hữu trước khi thử lại. Các source chưa giải quyết, thứ tự ưu tiên mơ hồ, mã hóa không được hỗ trợ,
và các tham chiếu cục bộ Pi sẽ chuẩn hóa vẫn chỉ đọc. Các mục OpenCode thông thường
có thể được nhập; các mục OpenCode đã lọc vẫn bị từ chối.
Các gói Pi đã nhập được cập nhật bằng `pi update SOURCE` trong chế độ toàn cục, thao tác
giữ mục cài đặt của chúng; các gói của một dự án được cập nhật trong Pi, vì `pi update`
cũng chạm tới các gói toàn cục. Các gói OpenCode v1 đã nhập được cập nhật trong công cụ gốc
của chúng. Các lần nhập gói toàn cục OpenCode v2 có thể dùng lệnh cập nhật gốc của nó; các thư mục cục bộ đã nhập được để cho bạn cập nhật mà không chạy các trình cài đặt phụ thuộc; các lần nhập dự án phải được
cập nhật gốc vì lệnh cập nhật v2 là toàn cục.
OpenCode trả lời một bản cập nhật trong một thư mục mà các plugin của nó chưa tải bằng
`Plugin is not configured` ([anomalyco/opencode#54654](https://github.com/anomalyco/opencode/issues/54654)),
nên Skillshare chạy lại bản cập nhật tối đa ba lần, cách nhau ba giây, trước khi
nó báo lỗi đó. Một gói mà cài đặt của OpenCode không còn liệt kê bị bỏ qua.

```bash
skillshare plugin add ./cursor-plugin --target cursor --no-tui
skillshare plugin add ./agy-plugin --target agy --no-tui -p
skillshare plugin add ./pi-package --target pi --no-tui
skillshare plugin add ./opencode-package --target opencode --no-tui
skillshare plugin import npm:my-pi-package --from pi --name my-package --no-tui
```

## Ref và entry rõ ràng

**Add plugin** chấp nhận một ref Git tùy chọn bên cạnh source, và một entry OpenCode trên
hàng OpenCode khi nó không thể phát hiện một entry. Để trống chúng cho luồng hướng dẫn thông thường. Trình hướng dẫn terminal chấp nhận cùng
các cờ; tự động hóa có thể dùng:

```bash
skillshare plugin discover obra/superpowers --source-ref v6.3.0 --json
skillshare plugin add owner/repo --source-ref v1.0.0 --target copilot --no-tui
skillshare plugin add ./package --entry dist/plugin.js --target opencode --no-tui
skillshare plugin add ./lantern --entry bin/lantern-app --target herdr-app --no-tui -g
skillshare plugin update review --source-ref v1.1.0 --target claude --dry-run --json
```

Các binding dùng chung ghi `source_ref`; `commit` đã phân giải ở lại trong biên nhận cục bộ. Việc cài đặt dùng
commit đã xem lại cục bộ; `check` và `update` phân giải lại ref đã cấu hình, nên một nhánh
có thể tiến lên trong khi một commit vẫn được ghim. Không có ref đã cấu hình, `check` trước tiên hỏi
máy từ xa commit nào nhánh mặc định của nó trỏ tới, và chỉ tải xuống source khi
commit đó khác commit đã cài đặt. `--revision` là một token xem trước, không phải
một ref Git. `--entry` tương đối với thư mục gốc gói của mỗi ứng viên và phải đã
tồn tại; nó không kích hoạt một bản build hay cài đặt trình quản lý gói.

Các bản cài đặt Copilot và Antigravity CLI dùng các ảnh chụp cục bộ đã xem lại. Các lần nhập không có
source đã xem lại để cài đặt lại: sau khi gỡ bỏ, hãy cài đặt trong ứng dụng gốc và
sync lại. Grok cũng yêu cầu sự tin cậy gốc trước khi cài đặt/cài đặt lại. Skillshare
không bao giờ cung cấp các cờ phê duyệt tin cậy gốc.

Muse Code cài đặt ảnh chụp đã xem lại bằng `muse plugins install` và gỡ nó
bằng `muse plugins remove`, thao tác giữ thư mục dữ liệu của plugin. Muse đọc một
manifest, theo thứ tự này: một `plugin.json` gốc Agent Plugins, `.muse-plugin/plugin.json`,
`.claude-plugin/plugin.json`, rồi `.codex-plugin/plugin.json`. Từ một gói Claude hoặc Codex
nó chạy skill, lệnh, hook và MCP server, nên một gói không có thứ nào trong số
chúng không được đề nghị cho Muse. Skill và lệnh hoạt động khi plugin đã được cài đặt.
Hook, MCP server và định nghĩa agent vẫn tắt cho đến khi bạn chạy
`muse plugins approve`, điều Skillshare không bao giờ chạy, và bất kỳ thay đổi nào đối với gói
gửi những thứ đã phê duyệt trở lại xem xét. Muse từ chối một plugin mà MCP server của nó không phải
stdio hoặc đặt `env`; lỗi nêu tên lệnh `muse plugins validate` hiển thị
tại sao. Tên plugin Muse là chữ thường, nên một gói được đặt tên khác bị chặn. Khi
Muse đã có một plugin tên đó được cài đặt từ một thư mục của chính bạn, Skillshare
để yên nó: nó không cài đặt đè lên nó cũng không gỡ nó. Một plugin bạn đã tắt trong Muse vẫn tắt sau một bản cập nhật,
hoặc sau khi `manage` hay một thay đổi source thay thế nó. Các plugin Muse chỉ toàn cục, vì phạm vi dự án của Muse vẫn cài đặt vào
kho plugin của chính bạn.

## Tương thích và ranh giới

- Claude yêu cầu gói `.claude-plugin/plugin.json` gốc của nó.
- Codex chấp nhận `.codex-plugin/plugin.json` và các gói `plugin.json` gốc
  khả chuyển được nhận diện. Khi một gói có cả hai, Codex cài đặt từ `plugin.json` gốc khả chuyển,
  nên Skillshare kỳ vọng phiên bản của manifest đó, hoặc `1.0.0`
  khi nó không có.
  Một gói không có cả hai được đề nghị cho Codex khi nó có `.claude-plugin/plugin.json`:
  Codex tự đọc manifest đó và chỉ dùng các phần nó hỗ trợ, chẳng hạn
  skill và MCP server, nên các agent Claude không được đề nghị cho Codex. Một gói
  không có phần nào trong số đó, chẳng hạn một gói chỉ có agent, không được đề nghị cho Codex.
  Skillshare không chuyển đổi hay ghi lại gói. Một `plugin.json` gốc sai định dạng hoặc không liên quan
  bị bỏ qua, như trong Codex. Một `.codex-plugin/plugin.json` rõ ràng hoặc
  manifest gốc Agent Plugins được nhận diện không bao giờ bị thay thế bởi manifest Claude,
  kể cả khi không hợp lệ, không được hỗ trợ, hoặc được liên kết.
- Các source có thể chứa một marketplace với các mục plugin cục bộ. Các catalog
  gốc được hợp nhất theo tên plugin, giữ đường dẫn gói của mỗi target; các mục bên ngoài
  được báo kèm hướng dẫn thêm kho của chúng trực tiếp hoặc
  cài đặt gốc và nhập. Các source dựa trên lệnh không được tự động phê duyệt.
- Các ảnh chụp source hoàn chỉnh giữ các script, tài sản plugin, và các symlink
  tương đối an toàn (bao gồm `AGENTS.md → CLAUDE.md`). Các symlink tuyệt đối, thoát ra ngoài, treo,
  vòng lặp và tham chiếu `.git` cùng các tệp đặc biệt bị từ chối; các source bị giới hạn ở 20.000 tệp và 100 MiB. Với marketplace lớn hơn, chỉ sao chép danh mục, thư mục plugin đã chọn và các tệp cần cho liên kết. Giới hạn áp dụng cho từng gói và cả tập hợp đã chọn.
- Việc cài đặt gốc không phải bằng chứng kích hoạt runtime. Hãy khởi động lại/tải lại
  Agent và hoàn tất xác thực hoặc tin cậy hook trong Agent đó.
- Codex chạy `codex` từ `PATH`. Khi nó không ở đó, Skillshare thử `/opt/homebrew/bin` và `/usr/local/bin` của Homebrew,
  rồi CLI bên trong ứng dụng desktop Codex
  (`ChatGPT.app` hoặc `Codex.app` trên macOS, `%LOCALAPPDATA%\OpenAI\Codex\bin` trên Windows). Hãy đặt
  [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)
  trên một máy nơi Codex ở nơi khác. Một tài khoản với `cli` riêng không được tìm kiếm.
- Việc cài đặt dự án gốc của Codex không được bộ chuyển đổi này cung cấp. Lựa chọn sync
  vẫn hoạt động cho các bản cài đặt Codex toàn cục.
- Codex không có lệnh cập nhật, nên một bản cập nhật thêm lại plugin từ
  ảnh chụp đã làm mới. Việc thêm luôn bật nó, nên một plugin bị tắt trong Codex bị
  bỏ qua. Một plugin Codex đã nhập được cập nhật bằng
  `codex plugin marketplace upgrade NAME`, thao tác cài đặt lại mọi plugin Codex
  đã cài đặt từ marketplace đó, như Codex cũng làm khi nó khởi động.
- Một bản cập nhật báo một target thất bại và lý do của nó trong khi tiếp tục các target lành mạnh;
  các lần bỏ qua có chủ đích vẫn chờ một lần sync sau. Một lần chạy thử in kế hoạch hoàn chỉnh
  và thoát với mã khác 0 khi thất bại; các thất bại cô lập bao gồm `failed: true` trong JSON.
- Khi cập nhật plugin Claude đã nhập, Skillshare làm mới marketplace trước. Nếu phiên bản đã cài không đổi, kết quả là `unchanged`.
- Các plugin đã nhập giữ danh tính marketplace gốc của chúng. `check` không thể
  suy ra tính khả dụng của bản phát hành cho một plugin đã nhập không có source, trừ một gói npm
  trong Pi, gói nó kiểm tra đối chiếu npm. Nếu
  marketplace gốc của một plugin Claude hoặc Codex đã nhập biến mất, sync và update
  bỏ qua target đó và nói như vậy. Một máy mới yêu cầu một lần nhập cục bộ rõ ràng,
  kể cả khi một marketplace cùng tên tồn tại, trừ khi binding khai báo một
  [ID gốc](#native-ids). Hãy restore marketplace trong Agent, hoặc gỡ
  target và thêm lại plugin từ source của nó; Skillshare không bao giờ tự di chuyển một
  plugin đã nhập sang một source khác.
- Skillshare đăng ký một marketplace cho mỗi plugin Claude/Codex được quản lý, được đặt tên
  `skillshare-<plugin>-<hash>` (các bản cài đặt cũ giữ `skillshare-<hash>`).
  Gỡ hoặc loại trừ plugin cũng gỡ marketplace đó, kể cả khi
  plugin đã biến mất; một lần dọn dẹp thất bại được thử lại ở lần sync tiếp theo. Một bản cập nhật
  đăng ký lại nó nếu nó biến mất. Các đăng ký cùng tên tại một đường dẫn khác
  và các marketplace của plugin đã nhập được để yên; ảnh chụp và bộ nhớ đệm gốc
  được giữ lại.
- Các đăng ký này trỏ tới thư mục trạng thái Skillshare của máy này, trong
  cài đặt người dùng và dự án như nhau. Chia sẻ cài đặt Agent qua Git hoặc một
  trình quản lý dotfile mang các đường dẫn không tồn tại ở nơi khác; hãy thêm plugin từ
  source của nó trên mỗi máy thay vào đó.
- Claude cũng đọc một thư mục skill trong thư mục skill của nó có một manifest
  plugin như một plugin được đặt tên `<name>@skills-dir`, và chỉ tải một plugin cho mỗi
  tên. Thêm một plugin Claude cùng tên nói như vậy trong bản xem trước: Claude
  tải plugin và bỏ qua thư mục skill cho đến khi một trong hai được đổi tên hoặc
  gỡ.

Vòng đời gốc được thực thi với Claude Code `2.1.276`, Codex CLI
`0.154.0`, Pi `0.85.1`, và Copilot CLI `1.0.86`. Antigravity CLI
`1.2.6` đã được kiểm tra với các thao tác cài đặt/liệt kê/gỡ gốc cô lập. OpenCode `1.18.31` được dùng để xác minh đăng ký
nhận biết phiên bản; lược đồ v2 được bao phủ bởi các kiểm thử fixture. Các vòng đời hệ thống tệp Cursor, Antigravity và
Herdr app được kiểm thử trong các thư mục cô lập, mà không khẳng định kích hoạt runtime GUI. Các khả năng lệnh đã cài đặt và lược đồ danh mục được kiểm tra tại
runtime; các thao tác không được hỗ trợ bị chặn kèm một giải thích.

## Tham chiếu định dạng chính thức

- [Plugin cục bộ Cursor](https://prod.cursor.com/docs/plugins)
- [Plugin Antigravity desktop](https://www.antigravity.google/docs/plugins)
- [Plugin CLI độc lập Antigravity](https://www.antigravity.google/docs/cli/plugins)
- [Gói Pi](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/packages.md)
- [Plugin OpenCode v1](https://opencode.ai/docs/plugins/)
- [Plugin OpenCode v2](https://opencode.ai/v2/docs/plugins)

## Dọn dẹp các bản sao plugin cũ {#prune-copies}

Skillshare giữ một bản sao của mỗi plugin nó cài đặt trong `<StateDir>/plugins/<config-path-hash>/`,
và Agent tải plugin từ đó. Cập nhật hoặc gỡ một plugin có thể để lại bản sao cũ
phía sau. `plugin prune` không có target chuyển các bản sao không gì dùng vào [trash](./trash.md):

```bash
skillshare plugin prune --dry-run -g   # Liệt kê điều sẽ bị chuyển
skillshare plugin prune -g             # Chuyển nó vào trash
```

Trong dashboard, mở **Settings → Storage** và chọn **Check**.

Một bản sao ở lại, kèm lý do được hiển thị, khi:

- trạng thái plugin của cấu hình này nêu tên nó;
- cài đặt của Claude Code, Codex, Pi, OpenCode hoặc OMP nêu tên nó, trong bất kỳ thư mục cấu hình nào của chúng trong thư mục nhà của bạn, trong một [tài khoản](#accounts) đã cấu hình, hoặc trong một dự án. Chế độ dự án xem xét dự án này; chế độ toàn cục xem xét những dự án dưới [`projects`](../targets/configuration.md#projects), những dự án được liệt kê trong `trust.json` của Pi, và những dự án mà các extension Pi của chúng bạn đã thay đổi trong dashboard;
- Copilot, Grok, Muse hoặc Antigravity CLI liệt kê plugin là đã cài đặt;
- một trong các tệp hoặc công cụ đó không thể đọc hoặc không trả lời;
- một bản cập nhật của nó chưa hoàn tất, hoặc các tệp của nó đã bị thay đổi.

OMP giữ bản ghi riêng về các bản sao cũ. [`plugin prune --target omp`](#omp-prune) gỡ những bản sao
không còn được dùng ở đó, bao gồm cả bản sao; nó cần CLI `omp`.

Chỉ các bản sao của cấu hình này được kiểm tra. Trong chế độ toàn cục, bất kỳ
dự án nào khác, hoặc một dự án mà thư mục của nó vắng mặt, không được xem xét; hãy restore bản sao nếu dự án đó cần nó.

Trong terminal, prune liệt kê các bản sao và hỏi trước; với `--no-tui` hoặc `--json` nó chuyển chúng
mà không hỏi. Chúng ở trong trash ít nhất 7 ngày; lần `sync` tiếp theo
trong terminal sau đó xóa chúng và giải phóng không gian. Một lần sync từ dashboard hoặc với `--json` thì không;
[`trash empty`](./trash.md) giải phóng không gian ngay lập tức.
[`trash restore`](./trash.md#restore) đặt một bản sao trở lại nơi nó đã ở. Không gì tự prune.

## Khai báo dùng chung và bản cài đặt cục bộ {#host-state}

`plugins.version: 2` lưu ý định trong cấu hình toàn cục hoặc dự án: source/ref/plugin/entry
của gói, các ghi đè source theo từng target, lựa chọn `sync`, hoặc
`imported: true` cho các target chỉ gốc. Source hiệu dụng của một target được ghi
rõ ràng để việc thay đổi mặc định của gói không thể thay đổi phân phối của một target khác.

```yaml
plugins:
  version: 2
  packages:
    router:
      source: https://github.com/acme/router.git
      plugin: router
      bindings:
        pi: {source: https://github.com/acme/router.git, plugin: router}
        omp: {imported: true}
```

Mỗi máy giữ các ID gốc, commit/digest/phiên bản đã xem lại, các tham chiếu đăng ký Pi
riêng tư, các thao tác đang chờ và [lựa chọn riêng](#machine-local) của nó dưới
`<StateDir>/plugins/<config-path-hash>/state.json` (phiên bản định dạng cục bộ 1).
Trạng thái được khóa theo **đường dẫn tuyệt đối** của cấu hình. Di chuyển hoặc đổi tên một thư mục
dự án hoặc cấu hình bắt đầu một không gian tên trạng thái mới. Các bản cài đặt trước đó không được
theo dõi hay dọn dẹp ngầm; hãy gỡ chúng qua vị trí cấu hình cũ
trước khi di chuyển, hoặc quản lý/nhập chúng rõ ràng tại vị trí mới.
Hãy giữ StateDir cục bộ theo máy. Sync, update, xác minh, thất bại và thử lại không bao giờ
ghi các khai báo dùng chung; `update --source-ref` chỉ ghi một ref mong muốn đã thay đổi.
Các lần đọc thu thập bằng chứng cũ dưới khóa thao tác cục bộ mà không thay đổi YAML dùng chung. Nếu một thao tác khác giữ khóa, lần đọc để việc lưu bền cho thao tác đó hoặc lần đọc không khóa tiếp theo. Việc thêm, nhập, lựa chọn
và gỡ bỏ rõ ràng chỉnh sửa các khai báo với kiểm tra byte đã thay đổi. Điều này không hợp nhất các chỉnh sửa ý định Syncthing
đồng thời: các chỉnh sửa khai báo đồng thời vẫn có thể xung đột.

Trên một máy mới, sync xem lại nội dung source và suy ra các đường dẫn ảnh chụp gốc
của máy đó. Việc xem lại và ghim commit là theo từng máy: một ref nhánh phân giải
khi máy đó cài đặt hoặc cập nhật nó, nên sync không tương tác trên một máy khác
có thể cài đặt một commit mới hơn. Một thay đổi ref cũng phân giải cục bộ. Hãy đặt
`source_ref` thành một SHA commit để ghim mọi máy ở cùng một bản sửa đổi.
Các đường dẫn source cục bộ vẫn là đầu vào người dùng và phải tồn tại trên mỗi máy.
Các target chỉ gốc hiển thị **Import required on this machine**: hãy cài đặt gốc,
rồi chạy `plugin import LOCAL-ID --from TARGET --name NAME` trên máy đó, hoặc
khai báo một [ID gốc](#native-ids) để sync cài đặt nó.
Lặp lại lần nhập đó ghi ID cục bộ mà không ghi lại ý định giống hệt.
Nhập vào một target được quản lý bằng source hiện có chỉ ghi một biên nhận cục bộ;
các máy khác giữ công thức source và bản cài đặt đang hoạt động của chúng. Nhập lại
cùng ID gốc với một binding source đã xác minh hiện có bảo toàn công thức source
của nó.
Một `add npm:PACKAGE` Pi rõ ràng chia sẻ một công thức cài đặt npm và Pi chạy các
script cài đặt của nó; một lần nhập npm chỉ chia sẻ ý định chỉ gốc.

Import không bao giờ tải về một source từ xa. Đối với một công thức từ xa được viết tay không có
`plugin:`, hãy đặt `plugin:` thành tên gói gốc trước khi nhập để Skillshare
có thể xác minh danh tính của nó ngoại tuyến. Các công thức được tạo bằng `plugin add` đã ghi
danh tính này. Các công thức thư mục cục bộ có thể được khám phá cục bộ.

Các cấu hình cũ vẫn đọc được. Các ID gốc chỉ được tiếp nhận với danh mục cục bộ
và, đối với các bản cài đặt source, bằng chứng ảnh chụp thuộc sở hữu. Các thao tác đang chờ ngoại lai
bị bỏ qua. Các lần đọc và sync để YAML cũ không thay đổi; lần chỉnh sửa khai báo thực tế tiếp theo
ghi phiên bản 2. Các binding cũ chưa giải quyết vẫn là các gợi ý riêng tư,
thụ động qua lần chỉnh sửa đó. Chúng được thử lại trong ngữ cảnh gốc ban đầu của chúng
và chỉ trở thành biên nhận sau các kiểm tra quyền sở hữu, giữ ý định cũ cho
việc dọn dẹp kể cả khi target dùng chung của nó đã bị gỡ. Các mục npm cũ không thể chứng minh chúng
đến từ add hay import, nên chúng vẫn chỉ gốc; hãy thêm rõ ràng đặc tả npm
lại để thiết lập một công thức dùng chung. Hãy nâng cấp **mọi trình ghi** của một cấu hình dùng chung
trước khi chỉnh sửa phiên bản 2; các tệp nhị phân cũ hơn không thể ghi định dạng này an toàn. Trên **mỗi
máy**, hãy chạy `skillshare plugin list` đối với cấu hình dùng chung trong khi nó vẫn là
YAML cũ, trước khi bất kỳ máy nào thực hiện lần chỉnh sửa khai báo v2 đầu tiên. Điều này thu thập
các gợi ý cũ của máy đó cục bộ, kể cả khi ứng dụng gốc của nó tạm thời không khả dụng.

Một máy quay lại sau khi một target hoặc source đã thay đổi giữ biên nhận cục bộ trước đó
của nó cho đến khi việc dọn dẹp thành công. Việc dọn dẹp hoặc thay thế thất bại vẫn cục bộ và
thử lại được. Việc trỏ lại/gỡ một tài khoản bảo toàn biên nhận cũ của nó và yêu cầu
giải quyết ngữ cảnh gốc trước đó trước khi dọn dẹp. Xác thực, cài đặt
gốc và sự tin cậy vẫn ở trong mỗi công cụ; đừng sao chép chúng như trạng thái plugin.

Khi một target được quản lý bằng source dùng chung thay đổi source, `plugin sync NAME` (hoặc
`plugin update NAME`) xem lại việc dọn dẹp và thay thế cùng nhau. Đối với OMP, một liên kết
runtime được coi là sắp được giải phóng chỉ khi cùng kế hoạch xác minh bản cài đặt cũ
của nó sở hữu đúng liên kết đó. Việc dọn dẹp chạy trước khi bản thay thế cài đặt;
đối với OMP, source mới được tải xuống và kiểm tra trước, nên khi không đọc được nó
bản cài đặt cũ vẫn như trước. Bộ nhớ đệm dùng chung và cài đặt plugin được giữ lại. Các liên kết ngoại lai, thư mục thật,
và các chủ sở hữu cạnh tranh vẫn chặn việc thay thế. Nếu việc dọn dẹp hoặc cài đặt thất bại,
hãy chạy lại sync để thử lại công việc cục bộ còn lại.

### Các ID gốc dùng chung giữa các máy {#native-ids}

Một plugin Claude hoặc Codex được cài đặt từ marketplace của chính Agent có cùng
ID trên mọi máy, chẳng hạn `name@claude-plugins-official`. Một binding có thể khai báo
ID đó thay vì một source, để một máy mới cài đặt nó gốc:

```yaml
plugins:
  version: 2
  packages:
    review:
      bindings:
        claude:
          native: review@claude-plugins-official
          marketplace: anthropics/claude-plugins-official
```

`native` là ID plugin của Agent, `NAME@MARKETPLACE`. `marketplace` là tùy chọn:
một `owner/repo` GitHub hoặc một URL Git mà sync thêm marketplace từ đó khi máy này
chưa có nó. Không có nó, một máy thiếu marketplace
bị chặn kèm một thông báo nêu tên nó. Một binding `native` không có trường source. Một
binding Claude hoạt động trong cấu hình toàn cục và dự án; một binding Codex chỉ
toàn cục, vì Codex không có cài đặt dự án.

Skillshare không xem lại một plugin được cài đặt từ marketplace của Agent. Sync
do đó chỉ cài đặt một ID gốc đã khai báo khi nó được phê duyệt: trình hướng dẫn terminal
và trang Plugins của dashboard phê duyệt nó khi bạn áp dụng kế hoạch chúng
đã hiển thị, và `--no-tui`, `--json` cùng `sync --all --plugins` bỏ qua nó kèm một ghi chú
cho đến khi bạn chạy `skillshare plugin sync --accept-native`. Một máy nơi
plugin đã được cài đặt ghi nó mà không chạy bất cứ thứ gì.

Để ghi khai báo này, hãy cài đặt plugin trong Agent và nhập nó với
`--share`:

```bash
skillshare plugin import review@claude-plugins-official --from claude --name review --share --no-tui
```

Lần nhập đọc nơi marketplace đã được thêm từ trong danh sách của chính Agent và
thay thế source của binding bằng `native` và `marketplace`. Một marketplace
được thêm từ một thư mục cục bộ hoặc ghim ở một ref bị từ chối, vì các máy khác
không thể thêm nó theo cùng cách. Một máy đã cài đặt plugin từ source cũ
chuyển sang bản cài đặt gốc ở lần sync đã phê duyệt tiếp theo của nó: bản cài đặt source
bị gỡ, rồi ID gốc được cài đặt. Cho đến lúc đó nó giữ
bản cài đặt source. Một máy đã nhập một ID khác dưới cùng tên gói
chuyển theo cùng cách, và bản xem lại liệt kê việc gỡ bản cài đặt cục bộ đó
trước bản cài đặt gốc. Khi marketplace phải được thêm trước,
bản xem lại nêu tên source nó được thêm từ. Hộp thoại nhập của dashboard có
cùng lựa chọn như một hộp kiểm.

Một lần nhập cục bộ vẫn được cài đặt khi công thức source dùng chung của nó thay đổi. Để chuyển
sang công thức source dùng chung trên máy này, hãy chạy:

```bash
skillshare plugin unimport NAME --target TARGET --no-tui
skillshare plugin sync NAME --no-tui
```

`unimport` yêu cầu một hoặc nhiều cờ `--target` rõ ràng, một biên nhận nhập cục bộ hiện có,
và một công thức source dùng chung cho mỗi target đã chọn. Nó gỡ cài đặt
binding đã nhập trên máy này bằng bộ chuyển đổi gỡ bỏ của target, rồi loại bỏ
biên nhận cục bộ của nó. Các khai báo dùng chung và bản cài đặt của các máy khác vẫn
không thay đổi. Lần sync tiếp theo cài đặt công thức source dùng chung.

Gỡ cài đặt cũng gỡ cấu hình ứng dụng gốc hoặc đăng nhập liên quan tới bản cài đặt đó.

Một đăng ký tệp phẳng do một bộ chuyển đổi OpenCode v2 Skillshare cũ để lại bị từ chối cho add/import/sync/update. Hãy gỡ binding được quản lý cũ và thêm lại gói thư mục của nó. Việc gỡ bỏ vẫn khả dụng và để yên các đăng ký gốc không liên quan. Một thay đổi phiên bản runtime sau bản xem trước yêu cầu một bản xem trước mới.
