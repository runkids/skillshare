---
sidebar_position: 1
description: Tài liệu tham chiếu cho skillshare ui, lệnh chạy dashboard web ở tiền cảnh hoặc dưới dạng máy chủ nền, cùng các flag và kiểm tra bảo mật yêu cầu của nó.
---

# ui

Mở dashboard web để quản lý skill trực quan.

Tìm kiếm từ xa (`GET /api/search`) và xem trước cài đặt (`GET /api/preview`) dùng cùng kiểm tra origin như các thao tác thay đổi: yêu cầu trình duyệt cross-site bị từ chối trước khi tải dữ liệu. Client trực tiếp không có header origin/fetch của trình duyệt vẫn được hỗ trợ. Thông tin xác thực GitHub API bị giới hạn ở HTTPS `api.github.com` và `raw.githubusercontent.com` trên cổng mặc định hoặc 443; authorization bị loại bỏ khi redirect cross-origin.

```bash
skillshare ui                  # Chạy ở tiền cảnh
skillshare ui start            # Khởi động (hoặc dùng lại) máy chủ nền
skillshare ui stop             # Dừng máy chủ nền
```

Mở `http://127.0.0.1:19420` trong trình duyệt mặc định của bạn.

## Các chế độ

| Chế độ | Hành vi |
|------|----------|
| `skillshare ui` (mặc định) | Chạy máy chủ UI ở tiền cảnh; `Ctrl+C` sẽ dừng nó |
| `skillshare ui start` | Khởi động UI nền. Chỉ dùng lại máy chủ đang khỏe cho cùng cấu hình dự án hoặc toàn cục và các trusted origin. Nếu không, hãy dùng `--port` khác hoặc dừng máy chủ hiện có trước. |
| `skillshare ui stop` | Dừng máy chủ UI nền do `skillshare ui start` khởi động |

## Khi nào nên dùng

- Quản lý skills, targets và sync qua giao diện web trực quan
- Duyệt và cài đặt skill mà không cần nhớ flag CLI
- Chạy audit bảo mật với báo cáo phát hiện trực quan
- Chia sẻ chế độ xem dashboard với thành viên nhóm ít quen CLI

## Flag

| Flag | Mặc định | Mô tả |
|------|---------|-------------|
| `-p`, `--project` | | Chạy ở chế độ dự án (dùng `.skillshare/`) |
| `-g`, `--global` | | Chạy ở chế độ toàn cục (dùng `~/.config/skillshare/`) |
| `--port <port>` | `19420` | Cổng máy chủ HTTP |
| `--host <host>` | `127.0.0.1` | Địa chỉ bind (dùng `0.0.0.0` cho Docker) |
| `-b`, `--base-path <path>` | | Đường dẫn con cho reverse proxy (ví dụ: `/skillshare`) |
| `--trusted-origin <url>` | | Một địa chỉ khác mà dashboard trả lời tại đó, chẳng hạn `https://tools.example.com` phía sau [reverse proxy](#reverse-proxy). Lặp lại để thêm nhiều địa chỉ |
| `--no-open` | `false` | Không tự động mở trình duyệt |
| `--app` | `false` | Mở dashboard dưới dạng cửa sổ ứng dụng Chromium kiểu desktop khi có thể (chỉ chế độ `start`) |
| `--clear-cache` | | Ở dạng tiền cảnh: xóa tài sản UI đã lưu trong bộ nhớ đệm rồi thoát. Kết hợp với `start`: xóa bộ nhớ đệm, rồi khởi động ở nền |

:::tip Tự động phát hiện
Nếu `.skillshare/config.yaml` tồn tại trong thư mục hiện tại, dashboard tự động khởi động ở chế độ dự án. Dùng `-g` để buộc chế độ toàn cục.
:::

## Ví dụ

```bash
# Mặc định: mở trình duyệt tại localhost:19420 (tiền cảnh)
skillshare ui

# Chế độ dự án (quản lý skill trong .skillshare/)
skillshare ui -p

# Cổng tùy chỉnh
skillshare ui --port 8080

# Docker / truy cập từ xa
skillshare ui --host 0.0.0.0 --no-open

# Khởi động ở nền và quay lại shell
skillshare ui start

# Khởi động dưới dạng cửa sổ ứng dụng kiểu desktop không có khung Chrome
skillshare ui start --app

# Dừng máy chủ nền (dùng host/cổng đã ghi nhớ)
skillshare ui stop

# Xóa tài sản UI đã lưu trong bộ nhớ đệm, rồi khởi động mới ở nền
skillshare ui start --clear-cache
```

## Các trang của dashboard

Thanh bên nhóm các trang theo tác vụ: sync, những gì bạn quản lý, nơi chúng đi tới, và bảo trì. Dòng dưới tên hiển thị chế độ và thư mục của nó, chẳng hạn `Global · ~/.config/skillshare`.

Một số trang hiển thị số đếm trong thanh bên khi cần chú ý. Số đếm được làm mới mỗi 15 giây khi tab dashboard đang mở:

- **Sync**: các thay đổi mà một lần sync sẽ áp dụng
- **Git Sync**: file chưa commit, hoặc commit chưa push khi cây làm việc sạch
- **Audit**: skill và agent bị lần quét gần nhất chặn (hiển thị sau khi bạn chạy một lần quét)

| Trang | Mô tả |
|------|-------------|
| **Dashboard** | Số lượng skills, agents, extras, MCP servers, hooks, plugins và targets, cùng các mục cần chú ý. Gỡ cài đặt một tracked repo có thay đổi chưa commit, hoặc không đọc được trạng thái git của nó, sẽ giải thích lý do và hỏi lại trước khi chuyển nó nguyên trạng vào trash, giống `uninstall --force`. Một tracked repo được ghi trong metadata nhưng chưa clone trên máy này hiển thị **No checkout on this machine**; gỡ cài đặt nó chỉ xóa bản ghi và các chấp nhận audit của nó, và không có gì chuyển vào trash. Nếu checkout xuất hiện trước khi bạn xác nhận, dashboard sẽ nói rõ và bạn chọn lại **Gỡ cài đặt**. **Phiên bản** hiển thị phiên bản CLI và skill tích hợp; skill hiển thị **Disabled** khi `.skillignore` tắt nó, vì sync khi đó loại nó khỏi mọi target không ở chế độ symlink. Tab **Bản đồ quan hệ** vẽ những gì đi từ source tới từng target: skills, agents, extras, MCP servers, hooks và plugins. Nhấp vào một thẻ để làm sáng các quan hệ của nó, hoặc dùng kính lúp trên một loại để xem một mục đi tới đâu. Với **Skills**, kính lúp còn có thể chỉ liệt kê những skill mà **Không phải target nào cũng có**, kèm các target có hoặc không có skill đó; skill mà một target đọc từ thư mục của target khác cũng được tính là có. Một target cũng đọc thư mục skill của target khác sẽ cho biết nó tìm thấy thêm bao nhiêu skill ở đó, chẳng hạn **Skill đã tắt · vẫn đọc 19**, kèm logo của target sở hữu thư mục, và khi chọn nó sẽ vẽ một mũi tên từ thẻ của target đó. Các nhãn trên đường nối bật hoặc tắt skill của một target, đổi chế độ sync, thêm hoặc bớt một skill hay agent khỏi bộ lọc, và kết nối MCP server; thẻ dự án chỉ để xem và liên kết tới trang của dự án. Thay đổi vẫn là bản nháp cho đến khi bạn chọn **Lưu**, thao tác này ghi `config.yaml`; tắt **Skills** cũng gỡ ngay các liên kết của target đó. **Sync** sau đó liệt kê những gì sẽ thay đổi và sync mọi phần. Khi có hơn bảy đích, các target được thiết lập giống nhau dùng chung một thẻ. Kéo hoặc cuộn bằng hai ngón để di chuyển bản đồ, chụm ngón hoặc lăn con lăn chuột để thu phóng |
| **Sync** | Xem trước mọi thay đổi theo từng target trước khi ghi. Mỗi phần (Skills, Agents, Extras, MCP, Hooks) có mục riêng, kèm hộp kiểm khi có thứ cần sync; phần bị bỏ ra chỉ hiển thị số thay đổi của nó và không được sync. File đã sửa bên trong một target được giữ lại trừ khi **Force** bật; **Force** nằm trong menu cạnh **Sync**, menu này xuất hiện khi một target chứa file đã sửa hoặc một lần sync thất bại theo cách **Force** vượt qua được. Các mục chỉ tồn tại trong một target có thể collect ngược về source từ đây; skill do công cụ khác liên kết vào một target được liệt kê với thẻ **another tool**, và sync cùng collect để nguyên nó. Mỗi lần sync backup thư mục target trước. Khi một target thất bại, các target còn lại vẫn sync: trang liệt kê từng target thất bại cùng phần của nó (Skills, Agents, Extras hoặc Config), lời giải thích dễ hiểu khi nguyên nhân là nguyên nhân phổ biến (symlink trỏ đi nơi khác, bị từ chối quyền, hệ thống file chỉ đọc, thiếu file hoặc thư mục, cài đặt target không hợp lệ) và lỗi, phía trên các cảnh báo khác, đề nghị **Turn on Force** cho symlink skill trỏ đi nơi khác và cho việc chuyển sang chế độ symlink đã dừng để giữ sửa đổi cục bộ, và đánh dấu target trong danh sách thay đổi. Ngay cả khi mọi target đều thất bại, trang vẫn liệt kê chúng theo cùng cách. Dòng dưới tiêu đề đếm các thay đổi đang chờ, cho biết skill và agent sync lần gần nhất khi nào và lần sync đó có thành công không, đồng thời liên kết tới nhật ký và backups; khi nó thất bại, một thẻ nêu tên các target đã thất bại. Mỗi thay đổi được liệt kê một lần, kèm logo của mọi target mà nó đi tới, và skill được nhóm theo thư mục. Các target của một dự án nằm sau các target toàn cục, trong một pill phía sau biểu tượng thư mục hiển thị mỗi công cụ một lần và, khi nhiều dự án nhận thay đổi, số lượng của chúng; di chuột qua mỗi phía sẽ nêu tên các target của nó, theo từng dự án. Bộ lọc target thu hẹp danh sách về một target, hoặc về Toàn cục hay một dự án, mà không thay đổi những gì **Sync** ghi. Đối với target chứa bản sao (copy mode, hoặc chế độ merge khi không có liên kết file), tên của skill hoặc agent mà file source đã thay đổi sẽ mở ra những gì sync sẽ thay đổi: diff của từng file giữa bản sao của target và những gì sync ghi, kèm bộ chọn để chuyển giữa chúng khi các target chứa bản sao khác nhau. File extras khác với source của nó mở cùng chế độ xem, ngay cả khi **Force** tắt. Mở một hàng MCP hoặc hooks hiển thị từng mục máy chủ hoặc sự kiện hooks mà sync ghi vào đó, không có gì khác từ file, với bí mật như giá trị env và header bị ẩn; giá trị bị ẩn đã thay đổi kết thúc bằng `*`. **Discard all** chuyển skill chưa target nào nhận vào trash, sau khi xác nhận. Khi bộ lọc `include` của một target không khớp skill nào, một thông báo cho biết target không nhận skill nào, và **Edit filter** mở nơi đặt bộ lọc đó; Git Sync hiển thị cùng thông báo sau khi pull. Kết quả liệt kê các khóa liệt kê skill mà sync đã đặt, thay đổi hoặc xóa trong cài đặt của Agent; khóa không đọc hoặc ghi được làm sync thất bại, và trang hiển thị thất bại bên cạnh những gì đã sync |
| **Git Sync** | Commit và push repo source, push các commit chưa có trên remote, và pull. Mở trang sẽ fetch từ remote, vì vậy **Pull** hiển thị remote có bao nhiêu commit. Khi cả hai máy đều có commit mới, **Pull and merge** giữ lại cả hai lịch sử trước khi bạn push. Với thay đổi chưa commit và bản cập nhật từ remote, **Commit and pull** lưu thay đổi của bạn trước. Pull sync những gì phạm vi repo chứa (`skills`, `agents`, `extras`, hoặc `root`), giống [`pull`](/docs/reference/commands/pull). **Sync both ways** commit thay đổi cục bộ, pull và merge, sync target, rồi push, giống [`push --pull`](/docs/reference/commands/push#push-and-pull-together); xung đột sẽ dừng nó trước khi push. File xung đột mở bản so sánh phiên bản; chọn phiên bản cục bộ hoặc remote của từng file nguyên vẹn (hoặc giữ tất cả cục bộ hay tất cả remote cùng lúc), rồi **Apply choices and pull**. Hủy bỏ giữ nguyên file của bạn. Khi lần pull đầu tiên không merge được với remote, nó đề nghị force pull thay thế file cục bộ bằng nhánh remote. Khóa liệt kê skill mà lần sync sau pull không đọc hoặc ghi được được báo cáo dưới dạng cảnh báo bên cạnh những gì lần sync đó đã làm |
| **Hubs** | Truy cập từ trang Skills. Liệt kê hub tích hợp, các hub đã lưu, và Hub của riêng bạn (**Mine**); chọn một hub để lọc skill của nó và cài đặt chúng. **Add or create a Hub** thêm hub hiện có, tạo Hub mới, hoặc nhập `skillshare-hub.json`. Hub của riêng bạn được thay đổi bằng **Edit**; **Share** tải xuống chỉ mục và tạo lệnh `hub add`. **Refresh** tải lại danh sách của hub đã lưu hoặc tích hợp ngay thay vì chờ bộ nhớ đệm hai phút. Xem [`hub`](/docs/reference/commands/hub) |
| **Skills** / **Agents** | Các mục đã cài đặt, tab **Cập nhật**, và tab **Trash**. **Cài đặt** tìm kiếm GitHub hoặc cài đặt từ URL hay đường dẫn. Nhấp vào trường source trống, hoặc nhấn ↓ trong đó, sẽ liệt kê các source mà mục đã cài đặt đến từ đó, mỗi repo và nhánh một hàng, với thư mục cục bộ được liệt kê riêng; gõ sẽ thu hẹp danh sách. Chọn một hàng điền source và nhánh nó được cài đặt từ đó, và cả hai vẫn sửa được. Source dán vào không điền gì cả. Menu của nó cũng chứa **New skill**, mở trình hướng dẫn tạo, và **Link folder**. Khi cấu hình liệt kê các mục chưa được cài đặt, tab **Cập nhật** và hộp thoại cài đặt đề nghị **Install all**. Mỗi trang chỉ cài loại của mình; [`install`](/docs/reference/commands/install) không tham số cài cả hai. Sau khi kiểm tra, skill đã bị xóa khỏi repo source được liệt kê với **Prune** và **Prune all**, các nút này chuyển chúng vào trash. Thư mục được cài đặt với nhiều skill có một hàng ở đó; **Update all** [để nguyên nó](/docs/reference/commands/update#folders-skipped-by---all) khi cập nhật nó sẽ xóa một trong các skill của nó hoặc đưa một skill trở lại, và hàng cho biết lý do. **Link folder** liên kết một thư mục vào source skill giống [`link`](/docs/reference/commands/link): nó nhận một đường dẫn (trường liệt kê các thư mục đã liên kết, để điền và sửa, rồi các thư mục cục bộ mà skill được cài đặt từ đó), tên liên kết tùy chọn và, khi `follow_source_links` tắt, hộp kiểm bật nó, và thư mục bị từ chối hiển thị cùng lý do như lệnh. Thư mục đã liên kết được liệt kê thành nhóm riêng với biểu tượng liên kết và thư mục nó trỏ tới; nút biểu tượng trên hàng của nó (biểu tượng liên kết chuyển thành biểu tượng hủy liên kết khi di chuột) yêu cầu xác nhận rồi hủy liên kết giống [`unlink`](/docs/reference/commands/unlink): thư mục không bị chạm vào và liên kết có thể restore từ tab **Trash**. Skill bên trong thư mục đã liên kết vẫn có thể gỡ cài đặt riêng, việc này chuyển nó ra khỏi thư mục đó vào trash; thư mục đã liên kết không có **Update repo** hay **Uninstall repo**. Chế độ xem danh sách và thẻ có thể lọc theo **Folder** (tracked repo, thư mục như `frontend/react`, hoặc **Root**) và nhóm theo **Folder**, với root trước và thư mục A→Z. Nhóm theo source, skill cài đặt từ cùng repository GitHub dùng chung một nhóm đặt tên theo nó (`owner/repo`), và tiêu đề của mỗi nhóm cho biết nó chứa bao nhiêu skill và bao nhiêu trong số đó bị tắt. **Set targets** mở một công tắc cho mỗi target, kèm số skill mỗi target nhận: trên tiêu đề nhóm (nút **N/M targets**, trong chế độ xem danh sách và thẻ), trong menu chuột phải của skill, trong thanh lựa chọn và trong chi tiết chế độ xem cây. Tắt một target yêu cầu xác nhận, rồi thêm skill vào danh sách `exclude` của target đó, vì vậy lần sync tiếp theo xóa chúng ở đó, và target ghi cùng thư mục skill chuyển đổi cùng nó, vì vậy bộ lọc của chúng giữ nguyên; bật nó gỡ các mục đó ra lại và thêm chúng vào danh sách `include` đang thiếu chúng. Nó chỉ xóa các mục chỉ khớp với riêng một skill trong số đó, vì vậy mẫu khác bạn đã viết vẫn còn, và thông báo cho biết một trong chúng vẫn loại ra bao nhiêu skill. Target chế độ symlink nhận mọi skill, và target mà trường `targets` của chính skill loại ra không thể bật; cả hai đều hiển thị bị khóa. Khi trường loại một target ra chỉ đối với một số skill, số đếm của target đó vẫn bao gồm chúng, như logo trên hàng, và công tắc của nó thay đổi các skill còn lại. Bên dưới các target, mỗi [dự án](/docs/reference/commands/project) của bạn cũng có một công tắc, với **All projects** ở phía trên. Nó thay đổi bộ lọc skill của chính dự án đó theo cùng quy tắc, cho mọi công cụ của dự án cùng lúc, trong tệp khai báo dự án. Dự án ở chế độ symlink, đã tắt skill hoặc không tìm thấy thư mục sẽ bị khóa. Trỏ vào biểu tượng trên hàng bị khóa để xem lý do. **Remove the targets limit**, ở cuối các công tắc, loại trường đó khỏi skill có nó (đối với skill đã cài đặt hoặc thành viên tracked repo, nó lưu danh sách rỗng trong `.metadata.json`), vì vậy chúng đi tới mọi target mà bộ lọc của chúng cho phép. Skill bị tắt không sync đi đâu cả, vì vậy chúng không có target để chuyển đổi, và các công tắc để nguyên bộ lọc của chúng. Hộp kiểm trên tiêu đề nhóm, theo source hoặc theo thư mục, chọn mọi skill trong nhóm đó khớp tìm kiếm và bộ lọc, kể cả skill ở trang sau hoặc trong hàng đã thu gọn, và giữ những gì đã chọn ở nơi khác. Trong chế độ xem danh sách, skill bên trong thư mục của skill khác được liệt kê dưới skill đó: nút số đếm sau tên gói mở các skill của nó bên dưới, nối với gói bằng đường cây mờ (gói bắt đầu thu gọn), và gói sâu hơn thụt vào xa hơn. Tìm kiếm mở các gói chứa kết quả khớp, hiển thị số đếm như `1 / 3`, và đánh dấu văn bản khớp trong tên; gói bạn đóng trong lúc tìm kiếm mở lại khi tìm kiếm thay đổi, và gói bạn đã mở trước đó giữ nguyên. Phân trang chỉ đếm hàng cấp cao nhất. Mỗi hàng hiển thị `description` từ frontmatter của skill trên một dòng, đầy đủ khi hàng có tiêu điểm bàn phím; **Group and sort** → **Show** → **Descriptions** ẩn chúng. **Expand all** / **Collapse all** cũng mở và đóng gói, và thanh lựa chọn cho biết bao nhiêu mục đã chọn không được hiển thị. Chỉ tên mới mở trang chi tiết. Gỡ cài đặt một gói cũng chuyển skill bên trong thư mục của nó vào trash, và xác nhận cho biết số lượng. Chế độ xem **tree** hiển thị thư mục source ở bên trái và chi tiết ở bên phải: nhấp vào thư mục hoặc skill để chọn, Cmd/Ctrl-click để thêm vào lựa chọn, Shift-click cho một khoảng, và nhấp đúp vào skill để mở nó. Phía bên phải bật hoặc tắt mọi thứ đã chọn bằng một công tắc (mục mà rule `!` trong `.skillignore.local` giữ bật được báo cáo là thất bại, kèm lý do), mở cùng các công tắc target, và liệt kê từng skill với công tắc riêng; tracked repo cũng đề nghị **Update repo** và **Uninstall repo**. Skill có `disable-model-invocation: true` mang thẻ **manual only** trong danh sách, trên ô của nó và trên trang chi tiết, cùng trạng thái [`list`](/docs/reference/commands/list) chuyển đổi bằng `m`. Skill hoặc agent cài đặt từ nhánh khác nhánh mặc định của remote (`install --branch`) hiển thị nhánh đó dưới dạng thẻ trong danh sách, trên ô của nó và trên tab **Cập nhật**. Skill hoặc agent mà frontmatter đặt `metadata.version` hiển thị nó dưới dạng thẻ, như `v1.2.0`, trong danh sách, trên ô của nó, trong chi tiết chế độ xem cây và trên tab **Cập nhật**; hàng của tracked repo trên **Cập nhật** chứa nhiều skill và không hiển thị thẻ nào. Trang chi tiết liệt kê nó là **Version**, phía trên **Commit**, commit mà skill được cài đặt từ đó. Trên trang chi tiết của skill cài đặt từ source từ xa (không phải tracked repo, repo này đổi nhánh trên **Git Sync**), **Branch** liệt kê các nhánh của source, cho mọi remote Git (HTTPS hoặc SSH, trên mọi host). Chọn một nhánh yêu cầu xác nhận, rồi cài đặt lại skill từ nhánh đó với cùng audit bảo mật và kiểm tra thay đổi cục bộ như một lần cập nhật. Nếu nhánh đó không có skill như vậy, bản cài đặt giữ nguyên như cũ. Trong dự án, chuyển đổi thành công cũng ghi nhánh vào `.skillshare/config.yaml`, vì vậy đồng đội cài đặt từ đó. Trong trình chỉnh sửa skill, **Add field** mô tả mỗi trường frontmatter làm gì. **Sync skills** / **Sync agents** xem trước, rồi chỉ sync loại đó tới mọi target; cùng hộp thoại mở từ **Sync Now** sau khi cập nhật, gỡ cài đặt hoặc collect. Trình duyệt file liệt kê `SKILL.md` và tệp đính kèm qua liên kết source được theo dõi, kể cả khi chính liên kết là gốc skill. Skill cài đặt nhiều hơn một lần từ cùng repo và đường dẫn hiển thị thẻ **Duplicate**, và thông báo phía trên danh sách mở **Choose which to keep…**: nó giữ một bản sao của mỗi skill như vậy (bản trong thư mục, ở cấp cao nhất, mới nhất, hoặc bản bạn chọn), **Compare** hiển thị hai bản sao cạnh nhau, theo từng file, và các bản sao còn lại bị tắt như [`doctor`](/docs/reference/commands/doctor#duplicate-installs) gợi ý. **Needs attention** trên Dashboard và trang Doctor mở cùng hộp thoại. Các nhóm source từ GitHub hiển thị ảnh đại diện của chủ sở hữu, do trình duyệt tải từ `avatars.githubusercontent.com`. |
| **Extras** | **Folders & files**: rules, lệnh, và file khác sync cùng skill. **Edit target** thay đổi thư mục, tên file, chế độ, cài đặt flatten và [bộ lọc file](./extras.md#choosing-files) của target kèm xem trước; **Edit extra** đổi tên extra hoặc trỏ nó tới thư mục source khác. Ở chế độ toàn cục danh sách cũng hiển thị extras mà dự án khai báo trong [`projects`](/docs/reference/targets/configuration#projects), dưới dạng `<project>@<extra>` kèm thẻ mở dự án; chúng sync ở đây và trong **Sync**, và menu của chúng mở tab **Extras** của dự án, nơi chúng được sửa. **Add extra** trên trang này thêm extra cấp cao nhất. **Relation map** vẽ mỗi extra sync tới target nào và đánh dấu những extra cần sync; chọn extra hoặc target để xem nó gắn với gì. Nó bao phủ extras cấp cao nhất; extras của dự án có bản đồ riêng trên tab **Extras** của dự án. Xem [Extras của dự án](./extras.md#project-extras). **AGENTS.md**: ở chế độ toàn cục, file `AGENTS.md` dùng chung và target nào dùng chúng; trong dự án, `./AGENTS.md` của dự án và liệu mỗi target có đọc nó không. Xem [Chia sẻ một AGENTS.md giữa các công cụ của bạn](../../how-to/daily-tasks/sharing-instructions.md). **Memory**: duyệt, tìm kiếm, xem trước, sửa, và xóa ghi chú Markdown dùng chung; thêm liên kết INDEX, xem trên **Bản đồ quan hệ** các ghi chú liên kết với nhau thế nào và ghi chú nào chỉ mục không dẫn tới, giữ bản nháp khi xung đột, mở lịch sử backup của file ghi chú, và kết nối agent qua thay đổi file hướng dẫn đã được xem xét. Trạng thái đã cấu hình không chứng minh đã đọc. Xem [Hướng dẫn Memory](../../how-to/daily-tasks/sharing-memory.md) |
| **MCP** | Mỗi máy chủ một hàng; nút số đếm trên hàng hiển thị logo của Agent mà nó sync tới và mở công tắc của chúng, và dòng dưới tên cho biết khi nào nó theo **Default targets**, không sync tới Agent nào, hoặc Pi dùng công cụ của nó theo cách khác mặc định; trong các công tắc, **Use default targets** loại bỏ danh sách riêng của máy chủ; hộp thoại máy chủ hiển thị **Uses default targets** hoặc **Custom** cạnh **Targets**, với cùng liên kết. **Add MCP** nhận URL, lệnh, đoạn dán hoặc file; **Import from a target** đọc những gì Agent đã cài đặt có sẵn. Hộp thoại máy chủ liệt kê các mục của nó ở bên trái, mỗi mục kèm những gì nó chứa hiện tại: **Connection** (mục bắt buộc duy nhất, nơi **Command or URL** chọn transport từ những gì bạn nhập), **Loads in**, **Tools**, **Targets**, rồi một mục cho mỗi Agent đã tick, hoặc Agent chưa tick vẫn có trường đã đặt, cho các trường gốc của nó. Dự án bỏ qua **Loads in**, `skillshare mcp serve` không có **Tools**, và công tắc tắt là một biểu mẫu ngắn với tên và **Targets** của nó. Menu của mỗi máy chủ có **View what each Agent gets**, liệt kê source và file của mọi Agent và hiển thị file bạn chọn, kể cả sửa đổi chưa lưu. Xung đột đề nghị **Import from** Agent hoặc **Replace with source**. Mục **Tools** của hộp thoại máy chủ đặt [chính sách công cụ](./mcp.md#tool-policy): **Load tools**, khởi động máy chủ một lần với cài đặt của hộp thoại, đã lưu hay chưa, và liệt kê công cụ của nó để tick; hàng **Exclude rules** cho mẫu `*`; nó liệt kê từng Agent đã chọn không áp dụng một phần chính sách, và hàng hiển thị thẻ khi chính sách được đặt. Đối với máy chủ Pi, hộp thoại cũng có cài đặt [MCP tích hợp của Pi](./mcp.md#pi): mô tả, cách Pi dùng công cụ và cài đặt Pi khác, nhận [`piOptions`](./mcp.md#pi-options) dưới dạng JSON, với trợ giúp trong tooltip thông tin. **Default targets** sửa `mcp.targets`. **Sync MCP**, trong hộp Sync, liệt kê các thay đổi đang chờ và chỉ ghi file cấu hình MCP, giữ backup của từng file; bên dưới, [**Check**](./mcp.md#check-servers-before-an-agent-starts-them) kiểm tra máy chủ và **Backups and restore** xem trước và restore các backup đó. **Loads in** của hộp thoại máy chủ chọn **Every project** hoặc **Chosen projects**, biến nó thành [máy chủ dùng chung](./mcp.md#share-a-server-with-chosen-projects); khi một máy chủ như vậy tồn tại, danh sách máy chủ chia thành **Global** và **Only in chosen projects**, và hàng của máy chủ dùng chung hiển thị **N projects**. Mở rộng hàng đó, hoặc chọn **Chosen projects** trong hộp thoại, liệt kê các dự án để tick; **Add folder…** thêm dự án chưa được liệt kê. Mỗi dự án dùng nó hiển thị [override](./mcp.md#override-a-shared-server) của nó, hoặc cách Pi dùng công cụ của nó khi kế thừa điều đó; trong hàng, nút mở hộp thoại **Override** cho dự án đó. Dự án có máy chủ riêng cùng tên được đánh dấu **Has its own**. Mũi tên trên mỗi dự án mở tab **MCP** của nó khi các tick và trường của hộp thoại đã lưu hoặc bị loại bỏ. Máy chủ toàn cục mà dự án [override cho Pi](./mcp.md#override-a-global-server) hiển thị **N overrides**, và hàng của nó liệt kê các dự án đó kèm những gì mỗi dự án thay đổi; liên kết của dự án mở tab **MCP** của nó, khi tick đã lưu hoặc bị loại bỏ. Xóa máy chủ như vậy liệt kê file của các dự án đó trong thay đổi của nó, và chọn **Chosen projects** cho nó cảnh báo rằng lưu sẽ loại bỏ các override, kể cả dự án đã tick. |
| **Plugins** | Mỗi plugin một hàng, với Agent của nó dưới dạng công tắc. Mở rộng hàng cũng liệt kê các Agent khác mà source hỗ trợ; tick một Agent xem trước cài đặt. Menu hàng sync, cập nhật, xóa, hoặc mở **View files**, trình duyệt chỉ đọc của bản sao cục bộ Skillshare đã xem xét. Các plugin thêm từ cùng source dùng chung một hàng, menu của nó tác động lên tất cả. Hộp ở đầu hàng chọn nó, **Select all in** chọn một mục, và thanh ở dưới bật sync, tạm dừng, cập nhật hoặc xóa lựa chọn. **Share** sao chép một lệnh thêm các plugin đã tick từ source HTTPS của chúng và để Pi cài đặt các gói Pi npm đã tick. Nút **config.yaml** mở **Cài đặt → Files** tại mục `plugins:`. **Add plugin**, rồi tab **Skills and MCP servers** (sau khi khám phá), [giải nén](./plugin.md#unpack) Agent Plugin: chọn skill và máy chủ MCP của nó, Agent nào máy chủ đi tới, tên nó được lưu và thư mục cho skill của nó, rồi **Review changes** và **Apply changes**. Bản xem xét nêu tên các chặn audit, với **Add anyway** để chấp nhận phát hiện cho phiên bản đó, và máy chủ sẽ chạy hoặc nhận thứ khác. Tab **A plugin** cài đặt nó gốc thay vào đó. Các plugin đã giải nén được liệt kê bên cạnh các plugin khác với thẻ **Unpacked**, phiên bản và trạng thái cập nhật của chúng. Mở rộng hàng hiển thị skill và máy chủ nó đã thêm; menu của nó có **Check for updates**, **Update**, **Choose skills and MCP servers…** và **Remove**, chuyển skill của nó vào trash và giữ những skill bạn đã sửa. Cập nhật thêm máy chủ, hoặc thay đổi những gì máy chủ chạy hay nhận, yêu cầu xác nhận trước. Dashboard không có tùy chọn `--force`, `--skip-audit` hay ngưỡng; dùng CLI cho những tùy chọn đó. Skill và máy chủ của chúng vẫn ở trên trang Skillss và MCP, chỉ đọc, kèm tên plugin. Xem [Quản lý plugin giữa các công cụ](/docs/how-to/daily-tasks/sharing-plugins) |
| **Targets** | Danh sách target kèm trạng thái. **Add target** cũng nhận **Another account**: thư mục cấu hình thứ hai của Agent bạn đã dùng, và **Target tùy chỉnh**: công cụ không có trong danh sách. Cả hai đều cho thấy công cụ đọc những gì skillshare sync từ đâu. Trang của mỗi target sửa bộ lọc include/exclude và collect skill chỉ có ở cục bộ ngược về source. Target tài khoản có một nút terminal, trong danh sách và trên trang của nó, để sao chép lệnh [`skillshare run`](/docs/reference/commands/run). Cột bên phải tóm tắt bộ lọc; **Edit filters** (**Set filters** khi chưa có) mở hộp thoại với rules bên cạnh hàng chúng cho qua. Ở đó mẫu hiển thị nó khớp bao nhiêu hàng, rule không khớp gì cho biết điều đó, gõ gợi ý tên và mẫu, ba rule trở lên dùng chung phần đầu có thể merge thành một mẫu, và công tắc trên mỗi hàng loại trừ nó hoặc thêm lại. Thay đổi hiển thị trên trang ngay: **Cancel** đưa lại rules hộp thoại đã mở, và **Save** của trang ghi chúng. Di chuột qua rule đánh dấu hàng nó khớp; di chuột qua hàng đề nghị **Exclude**, **Include** hoặc **Unexclude**, và hàng mà thay đổi lật trạng thái được tô màu trong chốc lát. Hộp tìm kiếm phía trên bản xem trước bộ lọc thu hẹp hàng theo tên và đánh dấu văn bản khớp; nó chỉ thay đổi những gì hiển thị, không phải bộ lọc. Trang dự án và hộp thoại **Edit target** của Extras dùng chung bản xem trước này và tìm kiếm của nó. Cột **Syncing** hiển thị mỗi target nhận gì, dưới dạng liên kết: **Skills**, **Agents**, **MCP** và **Hooks** kèm số đếm, **Extensions** cho Pi, và file hướng dẫn của target khi `AGENTS.md` dùng chung được kết nối với nó; mỗi liên kết mở tab đó của trang target. Target có file cấu hình MCP có tab **MCP** với mỗi máy chủ một hàng; nhấp sẽ lưu ngay, và **Sync all targets** ghi file MCP của mọi target. Mỗi target cũng có tab đặt tên theo file hướng dẫn của nó (**CLAUDE.md**, **GEMINI.md**, **AGENTS.md**, ...) hiển thị thứ tự đọc, sửa file và chuyển đổi nó thành `AGENTS.md`. Target mà Agent của nó có [giới hạn liệt kê skill](/docs/reference/commands/sync#skill-listing-limits) hiển thị trên trang của nó danh sách skill dùng bao nhiêu giới hạn, và liệu nó có vượt không, và đặt hoặc xóa [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget) theo đơn vị riêng của Agent; nó cho biết khi lần sync tiếp theo chưa ghi ngân sách và khi giá trị đặt ngoài skillshare ngăn nó áp dụng. Trình chỉnh sửa chỉ có ở chế độ toàn cục, cho Agent mà cài đặt của nó được sync ghi (Claude Code và Codex); đối với Agent khác, và ở chế độ dự án, trang chỉ xóa ngân sách đã đặt. Target của dự án được quản lý hiển thị giới hạn mà không có trình chỉnh sửa |
| **Dự án** | Chỉ chế độ toàn cục. Thư mục dự án mà cấu hình toàn cục sync vào, từ [`projects`](/docs/reference/targets/configuration#projects) trong `config.yaml`, dự án chỉ giữ trên máy này (đánh dấu **This machine**), và [`mcp.projects`](./mcp.md#projects-in-the-dashboard). Cùng các dự án có thể quản lý từ terminal bằng [`skillshare project`](./project.md). **Add project** nhận thư mục, target của nó và những gì cần sync, và lưu nó trong `config.yaml` trừ khi bạn chọn **This machine only** dưới **Saved to** ở cuối hộp thoại (mặc định khi [`projects_storage`](/docs/reference/targets/configuration#projects-storage) là `machine-local`). **Biến mọi Git repo bên trong thành dự án** làm những gì [`project add --scan`](./project.md#scan) làm: liệt kê thư mục như `.worktrees` dưới **Tìm ở đâu**, rồi **Review** hiển thị mỗi thư mục là Added, Kept hoặc Skipped, kèm lý do, trước khi bất cứ thứ gì được lưu. MCP và Hooks, khi được chọn, được thiết lập cho mỗi dự án đã thêm. Sửa đổi được lưu tại nơi dự án ở. Để di chuyển dự án đã lưu, dùng `skillshare project localize` hoặc `share`. Xóa dự án mà máy này override hỏi liệu chỉ xóa bản sao của máy này hay cả của `config.yaml`. Mục `mcp.projects` và `hooks.projects` của dự án đã xóa vẫn còn, vì vậy thư mục vẫn được liệt kê; xóa nó lần nữa sẽ xóa chúng. Mỗi dự án có tab **Skills** và **Agents** với bộ lọc, xem trước và thư mục được ghi, và tab **MCP** tắt máy chủ toàn cục trong thư mục đó hoặc cấp cho nó máy chủ riêng, với **Check** cho các máy chủ đó. **Sync project** xem trước, rồi chỉ sync skill, agent, extras và MCP của dự án đó. Các target đã trỏ vào thư mục dự án có thể chuyển đổi. Tab **MCP** cũng bật [máy chủ dùng chung](./mcp.md#share-a-server-with-chosen-projects) dưới **Opt-in MCPs**, nơi nút bút chì thay đổi những gì dự án này [override](./mcp.md#override-a-shared-server) và máy chủ đã override được gắn thẻ **Overridden**; hàng của máy chủ toàn cục có cùng nút bút chì cho [mức độ hiển thị của Pi trong dự án đó](./mcp.md#override-a-global-server) nơi Pi tải nó. **How MCPs load** vẽ máy chủ của nó đến từ đâu và Agent nào tải chúng, kể cả máy chủ toàn cục; di chuột hoặc tập trung vào hộp để xem máy chủ của nó. Tab **Skills** và **Agents** hiển thị target, **Keep synced files out of git status** ([`git_exclude`](./project.md#git-exclude) của dự án, áp dụng khi bạn lưu), công tắc, bộ lọc kèm xem trước chia những gì sync khỏi những gì bị bỏ qua, thư mục được ghi và chế độ sync. Tab **Extras** liệt kê extras dự án khai báo và thêm, sửa và xóa chúng, với đường dẫn target tương đối với thư mục dự án; **Edit extra** chỉ đổi tên, và **Remove** cũng có thể lấy file extra đã giao ra khỏi thư mục. Tab **Hooks** liệt kê hooks của dự án, và **Stop managing hooks here** lấy thư mục ra khỏi `hooks.projects`; lần sync tiếp theo xóa hooks Skillshare đã ghi ở đó |
| **Ngữ cảnh** | Dưới **Maintain**, phía trên **Audit**. Tab **Skills** ước tính mỗi skill thêm bao nhiêu token vào ngữ cảnh của target, cho target skill bạn chọn (`?target=`), giống [`analyze`](./analyze.md), và cảnh báo khi danh sách skill của target đó vượt giới hạn riêng của Agent ([Giới hạn liệt kê skill](./sync.md#skill-listing-limits)). Skill hiển thị ngay với số lần dùng gần nhất, nếu có, trong khi nhật ký phiên được đọc để lấy số mới. Tab **MCP** (`?tab=mcp&agent=<target>`, hoặc `<root>@<target>` cho dự án) có bộ chọn Agent và hiển thị token đã đếm so với [`warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget), số công cụ, bao nhiêu máy chủ được đếm, cảnh báo vượt ngân sách và thanh cho mỗi máy chủ; máy chủ chưa kiểm tra trực tiếp nào đếm được gắn thẻ **not counted**. Chọn **Server**, **Tools**, hoặc **Tokens** để sắp xếp; chọn lại cùng tiêu đề để đổi hướng sắp xếp. Máy chủ chưa đếm vẫn ở cuối khi sắp xếp theo Tools hoặc Tokens. **Check live** chạy [`mcp check --live`](./mcp.md#count-tool-tokens), khởi động mọi máy chủ, và làm mới số đếm. Trang **Sync** cảnh báo về mỗi target MCP vượt ngân sách sau khi sync, với **Open Context**, và thanh phải của trang **MCP** có thẻ **Context cost** cho target toàn cục có nhiều token nhất, hoặc target dự án nặng nhất khi chỉ dự án tải máy chủ |
| **Audit** | Quét bảo mật skill và agent, với phát hiện theo mức độ nghiêm trọng. Khi [liên kết source được theo dõi](/docs/reference/targets/configuration#follow_source_links) không đọc được, số đếm được đánh dấu **Scan incomplete** bên cạnh tab Skillss và Agents, vì vậy lần quét một phần không bị nhầm thành lần quét đầy đủ; lần quét khi đó cảnh báo thay vì báo cáo mọi thứ ổn, và Dashboard liệt kê nó dưới **Needs attention**. Tab **Rules** duyệt mọi rule theo danh mục: tắt một rule, thay đổi mức độ nghiêm trọng của nó, áp dụng mức độ nghiêm trọng cho toàn bộ danh mục, chọn hồ sơ quét (`default`, `strict`, `permissive`; chọn `strict` cũng nâng ngưỡng chặn lỏng hơn lên `HIGH`), hoặc mở trình chỉnh sửa cho `audit-rules.yaml` tùy chỉnh |
| **Cài đặt** | Theo tab: **General** (đường dẫn source, chế độ sync, kiểm tra cập nhật, [audit rules tích hợp](./audit-rules.md#builtin-rules), ngưỡng audit, kích thước nhật ký, và [bản sao plugin cũ](./plugin.md#prune-copies) cần dọn), **Appearance** (phong cách, chế độ, ngôn ngữ, và trình chỉnh sửa chủ đề tùy chỉnh), **Backup** (ảnh chụp thư mục target, phiên bản trước của file như `AGENTS.md`, và backup cấu hình MCP; xem [`backup`](./backup.md#dashboard)), **Log** (lịch sử thao tác), **Health** (cùng kiểm tra như [`doctor`](/docs/reference/commands/doctor)), **Extensions** (biến đổi file lúc sync; **View files** hiển thị thư mục extensions trong trang, chỉ đọc, và **Open directory** mở nó trong trình quản lý file), **Files** (trình chỉnh sửa trực tiếp cho `config.yaml`, `.skillignore`, và `.agentignore`; khi `.skillignore.local` hoặc `.agentignore.local` tồn tại, trình chỉnh sửa hiển thị rules của nó phía trên file, vì chúng áp dụng sau nó và có thể override nó) |

Nút la bàn ở cuối thanh bên mở **Xem cách hoạt động**: các đoạn phim ngắn cho người mới. Sáu đoạn trên cùng cho thấy Skillshare giúp bạn điều gì, chẳng hạn một thiết lập cho mọi công cụ hoặc cùng những skill đó trên máy tính mới. Các đoạn hướng dẫn bên dưới được xếp theo từng trang. Chọn một đoạn để phát. Thanh bên dưới dùng để tạm dừng hoặc chuyển đến đoạn khác trong phim, và mũi tên đưa bạn về danh sách. Khi bật giảm chuyển động, phim chuyển từng bước mà không di chuyển.

Trang chưa có nội dung, và lựa chọn khó hình dung như theo dõi repo hoặc thêm dự án, sẽ phát một ví dụ ngắn một lần. **Phát lại** phát lại ví dụ đó. Ở trang cài đặt, ví dụ chỉ phát khi bạn chọn chế độ sync khác. Khi bật giảm chuyển động, chỉ phần cuối được hiển thị.

**Discard changes** bên cạnh danh sách thay đổi khôi phục mọi file được theo dõi và chỉ mục trong phạm vi Git đã chọn về commit gần nhất và xóa file cùng thư mục chưa được theo dõi, sau khi xác nhận. File bị bỏ qua, repository Git lồng nhau, [thư mục còn sót](./doctor.md#environment), và `config.yaml` phạm vi root được giữ lại. Nó không thay đổi commit hay push; hành động không thể hoàn tác. **Dry run** xem trước mà không thay đổi file. Cần commit đầu tiên.

Bản so sánh xung đột Git dùng phiên bản file hoàn chỉnh. Chọn phiên bản đã xóa sẽ xóa file đó trong merge; file không xung đột merge bình thường. Cả hai lịch sử commit vẫn khả dụng. Xung đột metadata tự động giải quyết. File nhị phân và file lớn hơn 16 KiB có thể chọn nhưng không có xem trước văn bản. Nếu một trong hai bản sửa đổi đã xem xét thay đổi trước khi bạn áp dụng lựa chọn, hộp thoại làm mới và yêu cầu lựa chọn mới. Sau merge, push để chia sẻ kết quả với máy tính khác của bạn.

Trên tab **Cập nhật**, thanh tiến trình theo dõi lần chạy cập nhật và mỗi hàng được đánh dấu khi nó cập nhật. Cập nhật bị chặn hoặc thất bại xuất hiện trong mục riêng dưới hộp tìm kiếm, và tìm kiếm cùng bộ lọc thu hẹp nó cũng như danh sách; khi chúng ẩn một số hàng của nó, một dòng cho biết số lượng, với **Clear filters**. Skill từ cùng repository dùng chung một lần fetch, vì vậy hàng của chúng được đánh dấu cùng nhau và kết thúc cùng nhau, và skill không thay đổi ở upstream được để nguyên và hiển thị là đã cập nhật. Sau khi cập nhật thành công, tab kiểm tra thay đổi sync đang chờ của loại đó. **Sync Now** chỉ xuất hiện khi có thay đổi cần áp dụng; nếu không nó báo cáo không cần sync. Symlink hiện có đã đọc nội dung source đã cập nhật. Nếu kiểm tra sync thất bại, tab hiển thị lỗi và đề nghị **Retry** thay vì báo cáo mọi thứ đã cập nhật. Checkout Git được theo dõi được liệt kê dưới dạng hàng thông tin với tên liên kết và đường dẫn target của chúng. Giống `skillshare update --all`, tab này không kiểm tra, cập nhật, hoặc thử lại bắt buộc chúng; tự quản lý các checkout đó hoặc dùng cập nhật CLI rõ ràng theo tên. **Check for updates** kiểm tra skill, agent và tracked repositories đã cài đặt. Trên tab Skills, tick hàng thêm **Check N selected**, chỉ kiểm tra các skill và tracked repositories đó; mọi hàng khác giữ kết quả gần nhất. Hộp tìm kiếm phía trên danh sách nhận văn bản hoặc glob như `pr-*`, khớp với tên và thư mục (văn bản thuần cũng khớp source), và bộ lọc **Source**, **Status** và **Folder** thu hẹp danh sách; mỗi tùy chọn hiển thị nó sẽ để lại bao nhiêu hàng. Hàng đã cập nhật được gấp vào **Show N up to date** khi không đặt tìm kiếm hoặc bộ lọc trạng thái. **Update all** bỏ qua hàng lần kiểm tra gần nhất thấy đã cập nhật hoặc đã bị xóa ở upstream (những hàng đó chờ **Prune**); hàng chưa kiểm tra, hàng kiểm tra thất bại và mục có sửa đổi cục bộ vẫn được bao gồm. Kiểm tra thất bại cho biết lý do dưới tên hàng, và số thất bại dưới tiêu đề tab lọc danh sách về các hàng đó. Trên tab Skills, hàng có cập nhật từ source Git có **Preview**, hiển thị cập nhật mang lại gì trước khi bạn chạy nó: đối với skill, mỗi file đã thay đổi kèm diff giữa commit đã cài đặt và commit mới nhất; đối với tracked repository, commit mới và file chúng chạm tới. Skill có sửa đổi cục bộ có **View changes**, hiển thị các sửa đổi đó và đề nghị **Merge** hoặc **Force overwrite local edits**. Menu `⋯` của mỗi hàng chứa các hành động áp dụng cho nó: **Check for updates** (chỉ skill), **Update** và, đối với source trên GitHub, GitLab hoặc Bitbucket, **Open on GitHub** (hoặc GitLab, Bitbucket). Liên kết mở nhánh source theo dõi. Đối với source cài đặt không có nhánh, kiểm tra tìm nhánh mặc định của remote và liên kết mở nó theo tên; trước bất kỳ kiểm tra nào, nó mở `HEAD`. **Check for updates** đầy đủ cũng liệt kê skill được thêm vào repository source kể từ lần gần nhất bạn cài đặt hoặc cập nhật từ đó trong mục **New upstream**. **Install** và **Install all** chạy cùng audit bảo mật như `skillshare install` và hiển thị kết quả theo cùng cách: skill bị audit chặn mở **Security threats detected** với phát hiện của nó và **Force install**, và phát hiện dưới ngưỡng mở **Installed with warnings**. Hàng bị chặn giữ phát hiện đầu tiên và đề nghị **Retry**.

Trên tab Skills, **Chưa được cập nhật** liệt kê các skill đi kèm một [CLI mà Skillshare nhận biết](/docs/reference/commands/update#cli-skills) và chưa có source được ghi nhận, hoặc có lệnh chưa được chấp thuận trên máy này. **Thiết lập cập nhật** hiển thị lệnh sẽ chạy, hoặc thư mục GitHub, trước khi bạn chọn **Đồng ý và cập nhật**. Skill được cập nhật bằng lệnh hiển thị **Kiểm tra khi cập nhật** thay cho kết quả kiểm tra. Khi lệnh thất bại, hàng đó mở thông báo của chính CLI và ô nhập lệnh mới. Hộp thoại cài đặt chấp nhận lệnh cài đặt trong ô source, và hộp thoại thu thập cho phép thiết lập cập nhật cho những skill này. Dashboard chỉ chạy lệnh mới khi bạn mở nó trên chính máy đang chạy dashboard, không qua reverse proxy. Khi dự án liệt kê một skill như vậy mà máy này chưa cài, **Cài phần thiếu** hiển thị lệnh của nó trước.

Liên kết cũ như `/collect`, `/install`, `/search`, `/trash`, `/backup`, `/log`, và `/doctor` chuyển hướng tới vị trí mới, và `/analyze` cùng `/skills?tab=analyze` chuyển hướng tới trang **Ngữ cảnh** tại `/context`, giữ `target`.

Tab **Files** đặt bảng bên cạnh trình chỉnh sửa, hoặc bên dưới nó trong cửa sổ hẹp. Đối với `config.yaml` nó hiển thị trường dưới con trỏ làm gì, cấu trúc file, và thay đổi chưa lưu; đối với file ignore nó liệt kê mẫu hiện đang ẩn gì. `Cmd+S` / `Ctrl+S` lưu. Nếu `config.yaml` thay đổi sau khi bạn mở nó, ví dụ vì terminal thêm target, việc lưu không ghi gì cả, giữ văn bản của bạn và đề nghị tải lại file hiện tại. Lần lưu thành công giữ phiên bản đã thay thế trong [lịch sử file](./backup.md#file-history). Trình chỉnh sửa rules dưới **Audit -> Rules -> Edit YAML** có cùng bảng cộng thêm tab **Test** chạy regex của rule trên các dòng bạn dán.

### Hệ thống chủ đề

Dashboard có ba phong cách và ba chế độ màu, chuyển đổi qua nút **Theme** trong thanh bên hoặc **Cài đặt -> Appearance**:

| Cài đặt | Tùy chọn | Mặc định |
|---------|---------|---------|
| **Style** | `Clean` (yên tĩnh, dày đặc; trang nằm trên bảng lồng vào ở chiều rộng desktop), `Playful` (viền mực, bóng lệch, tiêu đề viết tay), `Custom` (màu riêng của bạn trên nền Clean hoặc Playful) | Clean |
| **Mode** | `Light`, `Dark`, `System` (theo tùy chọn hệ điều hành) | Light |

**Custom** mở trình chỉnh sửa chủ đề dưới **Cài đặt -> Appearance**. Bắt đầu từ một trong 14 preset (mười trên Clean, bốn trên Playful) hoặc tự chọn phong cách nền, màu nhấn, sắc thái nền, góc và phông chữ; trên nền Clean bạn cũng có thể thêm họa tiết chấm cho trang và đặt thẻ cùng danh sách nổi khỏi nó bao xa. **Advanced** thêm màu liên kết riêng, và trên nền Clean bố cục, phong cách tiêu đề và nút, độ đậm viền và biểu tượng, và kính: **Floating** (menu và thanh công cụ dính), **Everywhere** (thẻ, danh sách và thanh bên nữa, trên ánh sáng mềm phía sau trang), hoặc **Solid**. Màu chế độ tối được suy ra từ màu nhấn trừ khi bạn đặt màu nhấn tối riêng. Mọi màu văn bản được điều chỉnh cho đến khi đọc được ở 4.5:1 hoặc tốt hơn trên bề mặt nó nằm, và trình chỉnh sửa cho biết khi nó thay đổi màu bạn chọn. Phông chữ chỉ thay đổi chữ cái Latinh và số; văn bản tiếng Trung, Nhật và Hàn giữ phông hệ thống trừ khi bạn bật công tắc xuất hiện khi giao diện ở một trong các ngôn ngữ đó, công tắc này cũng tải Noto Sans tương ứng. Phông chữ khác System tải từ Google Fonts. Bản xem trước ở đầu trình chỉnh sửa vẫn trong tầm nhìn khi bạn thay đổi tùy chọn và làm nổi bật ngắn phần mỗi thay đổi ảnh hưởng; preset đã sửa được đánh dấu là đã sửa đổi, và chọn lại nó khôi phục nó. Mỗi trường hex cũng mở bộ chọn màu hệ thống.

**Share** xuất chủ đề dưới dạng file JSON nhỏ, nhập một file, hoặc sao chép liên kết mở **Cài đặt -> Appearance** với chủ đề được đề nghị áp dụng. Liên kết mở trên cùng địa chỉ dashboard nó được sao chép từ đó.

Tùy chọn chủ đề, kể cả chủ đề tùy chỉnh, lưu trong localStorage của trình duyệt này. `?style=clean|playful|custom` và `?mode=light|dark` trong URL dashboard chọn phong cách hoặc chế độ cho trình duyệt đó.

### Khác biệt ở chế độ dự án

Khi chạy ở chế độ dự án (`-p`), dashboard thích ứng:

- **Thanh bên** hiển thị `Project · <project path>` dưới tên
- **Trang Git Sync** bị ẩn (skill dự án dùng git riêng của dự án)
- **Sync** chỉ backup thư mục target của agent, giống `skillshare sync -p`
- **Tab Backup** bị ẩn trong Cài đặt (dùng kiểm soát phiên bản thay vào đó)
- **Mục Tracked Repos** bị ẩn khỏi Dashboard (không áp dụng)
- **Cài đặt -> Files** hiển thị `.skillshare/config.yaml` và `.skillignore` cấp dự án thay vì phiên bản toàn cục
- **Phiên bản** trên Dashboard hiển thị skill tích hợp từ source toàn cục của bạn, đánh dấu **Global**, vì đó là nơi nó được cài đặt
- **Available targets** liệt kê các target cấp dự án (ví dụ: `.claude/skills/` tương đối với gốc dự án)
- **Targets** đếm và chuyển đổi máy chủ MCP của dự án, ghi vào file riêng của dự án (như `.mcp.json`). Đối với Claude Code, OpenCode, Kilo Code và Pi, tab **MCP** cũng liệt kê công tắc tắt máy chủ toàn cục trong dự án này
- **Cài đặt** tự động đối chiếu mục `skills:` trong cấu hình dự án
- **Extras -> AGENTS.md** sửa `./AGENTS.md` của dự án thay vì file dùng chung, và đề nghị sửa nhỏ cho target chỉ đọc file riêng của chúng

## Xem trước UI

<div style={{display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: '1rem'}}>
  <img src="/img/web-install-demo.png" alt="Luồng cài đặt" />
  <img src="/img/web-dashboard-demo.png" alt="Tổng quan dashboard" />
  <img src="/img/web-skills-demo.png" alt="Trình duyệt skill" />
  <img src="/img/web-skill-detail-demo.png" alt="Chế độ xem chi tiết skill" />
  <img src="/img/web-sync-demo.png" alt="Điều khiển sync" />
  <img src="/img/web-search-skills-demo.png" alt="Chế độ xem tìm kiếm GitHub" />
  <img src="/img/web-projects-demo.png" alt="Trang Dự án liệt kê thư mục dự án" />
</div>

## REST API

Dashboard web cung cấp REST API tại `/api/`. Mọi endpoint trả về JSON.

| Phương thức | Đường dẫn | Mô tả |
|--------|------|-------------|
| GET | `/api/overview` | Số skill/target, chế độ, phiên bản, thư mục cấu hình (`configDir`) |
| GET | `/api/resources?kind=skill` | Liệt kê mọi skill kèm metadata |
| GET | `/api/resources/{name}` | Chi tiết skill + nội dung SKILL.md |
| GET | `/api/resources/templates` | Lấy mẫu và danh mục khả dụng cho việc tạo skill |
| POST | `/api/resources` | Tạo skill mới (name, pattern, category, scaffoldDirs) |
| DELETE | `/api/resources/{name}` | Gỡ cài đặt skill |
| GET | `/api/targets` | Liệt kê target kèm trạng thái, bộ lọc include/exclude, số đếm kỳ vọng theo từng target, và `skillListing`: giới hạn liệt kê skill mà Agent của mỗi target áp dụng, nó đến từ đâu và `listing_budget` của target ở trạng thái nào |
| POST | `/api/targets` | Thêm target |
| PATCH | `/api/targets/{name}` | Cập nhật cài đặt và bộ lọc của target; `listing_budget` đặt `skills.listing_budget` và `0` xóa nó |
| DELETE | `/api/targets/{name}` | Xóa target. `warnings` nêu tên cài đặt MCP và hook vẫn nêu tên nó, và các target mà công cụ của chúng vẫn đọc thư mục của nó khi bản sao skill đã sync vẫn ở đó |
| POST | `/api/targets/exclude` | Thêm skill vào, hoặc gỡ chúng khỏi, danh sách `exclude` của một hoặc nhiều target (`targets`, `names`, `exclude`). Mỗi tên được ghi dưới dạng mẫu nguyên văn và chỉ các mục đó bị xóa; bật cũng thêm tên mà danh sách `include` thiếu. Các target ghi cùng thư mục skill được ghi cùng nhau. `kept` đếm, theo từng target, skill đã nêu tên mà mẫu vẫn loại ra. Các target chế độ symlink, target tắt skill và target dự án bị từ chối; với dự án, dùng `/api/projects/exclude` |
| POST | `/api/projects/exclude` | Thao tác tương tự cho bộ lọc skill của một hoặc nhiều dự án (`projects` theo root, `names`, `exclude`), ghi vào tệp khai báo từng dự án. `kept` đếm theo root của dự án. Dự án ở chế độ symlink hoặc đã tắt skill bị từ chối, và khi đó không có gì được ghi. Chỉ ở global mode |
| POST | `/api/sync` | Chạy sync (hỗ trợ `dryRun`, `force`, `kind`, và `project`, gốc dự án đã khai báo giới hạn sync về target của dự án đó). Backup các target trước trừ khi `dryRun` được đặt. Khóa liệt kê skill không đọc hoặc ghi được trả lời 500, với kết quả sync và `listing_error` trong body |
| POST | `/api/git/commit` | Tạo commit git cục bộ từ repo source mà không push |
| POST | `/api/git/discard` | Loại bỏ thay đổi chưa commit trong phạm vi Git đã cấu hình (chỉ chế độ toàn cục; yêu cầu commit đầu tiên). Hỗ trợ `dryRun`. Giữ file bị bỏ qua, repository Git lồng nhau, thư mục còn sót, và `config.yaml` phạm vi root |
| GET | `/api/git/status` | Trạng thái repo source, kể cả commit chưa push (`ahead`) và commit upstream chưa pull tính đến lần fetch gần nhất (`behind`). Không bao giờ fetch |
| POST | `/api/push` | Commit mọi thay đổi, rồi push. Đặt upstream ở lần push đầu tiên. Khi remote có commit repo này thiếu, nó thất bại với `409` và mã lỗi `push_rejected`; pull, rồi push lại |
| POST | `/api/pull` | Pull, rồi sync những gì phạm vi repo chứa. Lịch sử phân kỳ được merge; xung đột khối được quản lý trong `.gitignore` và `.metadata.json` tự động giải quyết. Xung đột khác trả về `409 pull_conflict` với merge đã hoàn tác và `error_params` chứa `localHash`, `remoteHash`, và `files` kèm xem trước cục bộ/remote. Thử lại với `resolution: { localHash, remoteHash, choices }`, trong đó `choices` ánh xạ mọi đường dẫn xung đột tới `local` hoặc `remote`. Lựa chọn cũ hoặc không đầy đủ trả về bản xem xét xung đột mới. Hỗ trợ `dryRun`. Khi lần pull đầu tiên không merge được, nó thất bại với mã lỗi `merge_failed`; thử lại với `force: true` để thay thế file cục bộ bằng nhánh remote. `alwaysSync: true` sync target ngay cả khi không có gì mới được pull. Remote không có nhánh trả về `400 remote_empty` |
| GET | `/api/diff` | Diff giữa source và target |
| GET | `/api/diff/changes?kind=&name=&target=&file=` | Diff theo từng file của skill, agent hoặc file extras đã sao chép (`kind`; `target` của extras là đường dẫn của nó và `file` là một trong các file của nó) giữa bản sao của mỗi target và những gì sync ghi; target có cùng khác biệt được nhóm lại |
| GET | `/api/mcp/changes?path=&project=` | Mỗi mục máy chủ MCP sync ghi vào file Agent tại `path`, dưới dạng diff với bí mật bị ẩn; `project` chọn danh sách tắt theo từng dự án của Claude Code |
| GET | `/api/hooks/changes?path=` | Mỗi sự kiện hooks sync ghi vào file Agent tại `path`, dưới dạng diff với bí mật bị ẩn |
| GET | `/api/search?q=` | Tìm kiếm GitHub để tìm skill |
| POST | `/api/install` | Cài đặt skill từ source |
| GET | `/api/audit` | Quét mọi skill để tìm mối đe dọa bảo mật; thêm `warnings` và `incomplete: true` khi liên kết source được theo dõi không đọc được, như `audit --format json` làm. Phát hiện đã chấp nhận trước đó mang `acknowledged: true` và được đếm trong `summary.accepted` thay vì mức độ nghiêm trọng của chúng |
| POST | `/api/audit/accept` | Chấp nhận một phát hiện của một skill hoặc agent, hoặc thu hồi điều đó (`{"kind": "skill", "path": "…", "key": "…", "accepted": true}`, với `path` và `key` từ `scanTarget` và `acceptKey` của lần quét). `409` với `finding_changed` khi phát hiện không còn ở đó |
| GET | `/api/audit/rules` | Lấy YAML audit rules tùy chỉnh |
| PUT | `/api/audit/rules` | Lưu audit rules tùy chỉnh (xác thực regex) |
| POST | `/api/audit/rules` | Tạo audit-rules.yaml khởi đầu |
| GET | `/api/audit/rules/compiled` | Mọi rule sau khi merge rules tích hợp với rules tùy chỉnh, cộng thêm hồ sơ đang hoạt động, ngưỡng chặn đang áp dụng và liệu rules tích hợp có chạy không |
| POST | `/api/audit/rules/builtin` | Tắt mọi rule tích hợp hoặc bật lại (`{"enabled": false}`) |
| POST | `/api/audit/rules/toggle` | Bật, tắt, hoặc đánh giá lại rule hoặc toàn bộ mẫu |
| POST | `/api/audit/rules/reset` | Xóa rules tùy chỉnh và khôi phục mặc định tích hợp |
| PATCH | `/api/audit/policy` | Đặt `blockThreshold`, `profile`, hoặc cả hai. Nếu chỉ gửi `profile`, ngưỡng của hồ sơ đó cũng được lưu khi nó chặt hơn. Trả về chính sách đang áp dụng |
| GET | `/api/log` | Liệt kê mục nhật ký với bộ lọc tùy chọn |
| GET | `/api/config` | Lấy cấu hình dưới dạng YAML, với `revision` của nội dung chính xác của nó |
| PUT | `/api/config` | Cập nhật YAML cấu hình. Gửi `revision` từ `GET` để từ chối lưu với `409` và mã lỗi `config_changed` nếu file đã thay đổi kể từ đó; không có nó, việc lưu thay thế bất cứ thứ gì ở đó |
| GET | `/api/skillignore` | Lấy nội dung `.skillignore`, nội dung `.skillignore.local` khi có, và thống kê ignore |
| PUT | `/api/skillignore` | Cập nhật nội dung `.skillignore`. Nhận `revision` từ `GET` giống `/api/config` |
| GET | `/api/doctor` | Chạy mọi kiểm tra sức khỏe (JSON) |
| GET | `/api/doctor/stream` | Chạy mọi kiểm tra sức khỏe dưới dạng Server-Sent Events: sự kiện `check` cho mỗi kiểm tra khi nó được tìm thấy, rồi `done` với cùng JSON như `/api/doctor`. Kiểm tra chậm đầu tiên đến với trạng thái `pending`; sự kiện `check` sau với cùng tên thay thế nó. Kiểm tra không cần kết quả của nó stream trong lúc đó |
| GET | `/api/health` | Đầu dò liveness; trả về `200` khi máy chủ sẵn sàng |
| GET | `/api/version` | Phiên bản hiện tại/mới nhất, liệu có bản nâng cấp không (`cliCheckFailed` là true khi lần kiểm tra tự động gần nhất không nhận được kết quả), và, đối với bản cài đặt Nix, PyPI hoặc pixi, lệnh cập nhật CLI (`nixUpgradeCommand`, `pypiUpgradeCommand` hoặc `pixiUpgradeCommand`); `skillDisabled` là true khi `.skillignore` tắt skill tích hợp |
| POST | `/api/upgrade` | Chạy `skillshare upgrade` tại chỗ (trả về `devMode: true` khi binary là bản dựng dev, và `409` với mã `upgrade.nix`, `upgrade.pypi` hoặc `upgrade.pixi` khi bản cài đặt Nix, PyPI hoặc pixi có CLI mới hơn đang chờ) |
| POST | `/api/restart` | Khởi động lại máy chủ UI cục bộ; body `{ "clearCache": true }` tùy chọn xóa tài sản UI đã lưu trong bộ nhớ đệm trước |

## Nâng cấp tại chỗ

Khi dashboard phát hiện bản phát hành CLI mới hơn khả dụng, cả hộp thoại **Update** và mục **Updates** của **Cài đặt → General** đều hiển thị nút **Update now**:

1. UI gọi `POST /api/upgrade`, chạy `skillshare upgrade` trên host.
2. Khi binary mới đã sẵn sàng, UI gọi `POST /api/restart` để khởi động lại máy chủ cục bộ.
3. Trình duyệt thăm dò `GET /api/health` và tự động tải lại khi máy chủ mới sẵn sàng.

Nếu skillshare được cài đặt bằng Nix, endpoint vẫn cập nhật skill skillshare tích hợp nhưng để CLI cho Nix. Khi CLI mới hơn khả dụng, nó trả lời `409` (`upgrade.nix`) và hộp thoại khi đó hiển thị cách cập nhật qua Nix. Trước khi bạn nhấp, hộp thoại đã ghi chú cách Nix cập nhật CLI: `nix profile upgrade skillshare` cho bản cài đặt `nix profile`, hoặc dựng lại cấu hình Nix của bạn. Xem [upgrade](./upgrade.md#nix-users).

Bản cài đặt uv, pipx, pip hoặc pixi của `skillshare-cli` được xử lý theo cùng cách. Endpoint cập nhật skill tích hợp và trả lời `409` (`upgrade.pypi`) khi CLI mới hơn khả dụng, và hộp thoại hiển thị lệnh của trình cài đặt của bạn, như `uv tool upgrade skillshare-cli`, trước và sau khi bạn nhấp. Xem [upgrade](./upgrade.md#pypi-users).

Gói conda `skillshare` mà pixi cài đặt trả lời `409` (`upgrade.pixi`) theo cùng cách, với `pixi global update skillshare` hoặc `pixi upgrade skillshare`. Xem [upgrade](./upgrade.md#pixi-users).

Nếu binary đang chạy là bản dựng phát triển (`version == "dev"`), endpoint nâng cấp trả về `devMode: true` và UI mô phỏng khởi động lại mà không sửa đổi gì trên đĩa.

Nếu tự động tải lại không hoàn tất, hộp thoại bảo bạn chạy `skillshare ui start` để đưa máy chủ nền trở lại.

## Reverse Proxy {#reverse-proxy}

Để mở dashboard của máy khác của bạn qua SSH hoặc mạng riêng như Tailscale, không cần proxy, xem [Máy trên mạng riêng](/docs/how-to/sharing/private-network).

Nếu bạn chạy dashboard trên máy chủ dùng chung phía sau reverse proxy (ví dụ: homelab, nền tảng công cụ nội bộ), truyền địa chỉ bạn mở trong trình duyệt bằng `--trusted-origin`, và dùng `--base-path` để phục vụ nó dưới đường dẫn con cùng các dịch vụ khác:

```bash
skillshare ui --base-path /skillshare --host 0.0.0.0 --trusted-origin https://tools.example.com --no-open
```

Hoặc qua biến môi trường:

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

Dashboard chỉ trả lời tại `localhost`, địa chỉ IP như `http://192.168.1.20:19420`, tên được cấp bằng `--host`, và mỗi trusted origin. Mọi tên miền khác nhận 403, vì tấn công DNS rebinding trỏ tên miền nó kiểm soát tới máy của bạn. Cấp mỗi origin dưới dạng scheme và host, cộng thêm cổng khi nó không phải mặc định, như `https://tools.example.com` hoặc `http://nas.local:8080`. Lặp lại `--trusted-origin`, hoặc phân tách origin bằng dấu phẩy trong `SKILLSHARE_UI_TRUSTED_ORIGINS`. Bất kỳ ai truy cập được địa chỉ tin cậy đều có thể dùng toàn bộ dashboard, kể cả trang MCP, Hooks và Plugins ghi lệnh Agent chạy, vì vậy chỉ liệt kê địa chỉ bạn kiểm soát và hạn chế ai truy cập được chúng tại proxy.

### Nginx

```nginx
location /skillshare/ {
    proxy_pass http://127.0.0.1:19420;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_read_timeout 600s;
}
```

### Caddy

```
handle /skillshare/* {
    reverse_proxy 127.0.0.1:19420
}

redir /skillshare /skillshare/
```

Giữ header `Host` của trình duyệt, kể cả cổng của nó, như cả hai ví dụ làm. Dashboard khớp `Host` với trusted origin, và từ chối thay đổi khi `Origin` của yêu cầu không khớp `Host` của nó, vì vậy website khác không thể thực hiện thay đổi qua trình duyệt của bạn. Caddy giữ `Host` theo mặc định; không viết lại nó bằng `header_up Host`.

Cài đặt hoặc cập nhật từ repository lớn trên mạng chậm, hoặc sync nhiều tài nguyên, có thể mất vài phút. Nginx kết thúc yêu cầu sau 60 giây theo mặc định, vì vậy ví dụ nâng `proxy_read_timeout` lên 600 giây. Caddy chờ theo mặc định.

:::tip
Không có `--base-path`, dashboard hoạt động giống hệt trước đây — không cần cấu hình cho truy cập trực tiếp tại `localhost:19420`.
:::

## Sử dụng Docker

Để dùng web UI bên trong Docker (yêu cầu truy cập mạng cho lần tải UI đầu tiên):

```bash
make playground

# Bên trong container:
skillshare ui --host 0.0.0.0 --no-open
```

Sau đó mở `http://localhost:19420` trên máy host của bạn (cổng 19420 được ánh xạ tự động).

## Chế độ dự án

Dashboard web hỗ trợ đầy đủ skill cấp dự án:

```bash
cd my-project
skillshare ui -p
```

Hoặc chỉ cần `skillshare ui` nếu `.skillshare/config.yaml` tồn tại (tự động phát hiện).

Dashboard đọc và ghi `.skillshare/config.yaml`, sync tới các target cục bộ của dự án, và đối chiếu mục skill từ xa sau khi cài đặt — giống CLI.

## Tải UI lúc chạy

`skillshare ui` tự động tải tài sản UI dựng sẵn từ GitHub Release tương ứng ở lần mở đầu tiên. Tài sản được lưu trong bộ nhớ đệm tại `~/.cache/skillshare/ui/<version>/` (tôn trọng `XDG_CACHE_HOME`) vì vậy các lần mở sau tức thì và ngoại tuyến.

- **Lần chạy đầu tiên** yêu cầu kết nối internet để tải tài sản UI (khoảng 2 MB)
- **Các lần chạy sau** dùng tài sản đã lưu trong bộ nhớ đệm — không cần mạng
- **Khi nâng cấp**, `skillshare upgrade` tải trước UI mới và giữ cả phiên bản mới và phiên bản trước nâng cấp trong bộ nhớ đệm; phiên bản đã lưu khác được dọn dẹp
- **Để xóa bộ nhớ đệm thủ công**, chạy `skillshare ui --clear-cache`

## Lưu ý về Homebrew

Mọi phương thức cài đặt (Homebrew, Nix, PyPI, script cài đặt, binary thủ công) đều dùng tải UI lúc chạy. Khi bạn chạy `skillshare ui`, nó tự động tải tài sản UI từ GitHub ở lần mở đầu tiên. Sau đó, tài sản đã lưu trong bộ nhớ đệm được dùng ngoại tuyến.

Để xóa bộ nhớ đệm UI đã tải:

```bash
skillshare ui --clear-cache
```

## Kiến trúc

Web UI là ứng dụng React một trang được tải lúc chạy từ GitHub Release tương ứng và phục vụ từ bộ nhớ đệm đĩa (`~/.cache/skillshare/ui/<version>/`).

```
skillshare ui
  ├── Go HTTP server (net/http)
  │   ├── /api/*    → REST API handlers
  │   └── /*        → Cached React SPA (runtime download)
  └── Browser opens http://127.0.0.1:19420
```

## Xem thêm

- [status](/docs/reference/commands/status) — Kiểm tra trạng thái CLI
- [sync](/docs/reference/commands/sync) — Lệnh sync CLI
- [Thiết lập dự án](/docs/how-to/sharing/project-setup) — Hướng dẫn thiết lập chế độ dự án
- [Docker Sandbox](/docs/how-to/advanced/docker-sandbox) — Chạy UI trong Docker
