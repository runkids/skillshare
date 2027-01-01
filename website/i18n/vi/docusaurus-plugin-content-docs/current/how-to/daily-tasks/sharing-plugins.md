---
sidebar_position: 9
description: Cách thêm một plugin đóng gói skill, MCP connections và hook trong dashboard, tiếp nhận một plugin đã cài sẵn, chọn công cụ nào nhận plugin, và xử lý cập nhật cùng khôi phục.
---

# Quản lý plugin trên nhiều công cụ

Một plugin có thể gồm skill, MCP connections, hook, script và các file khác hoạt
động cùng nhau. Skillshare giữ nguyên gói đó và cho bạn chọn công cụ nào nhận
plugin. Bạn không cần viết YAML để bắt đầu.

## Thêm plugin đầu tiên

Trong dashboard, mở **Plugins → Thêm plugin**:

1. Dán một repository GitHub (`owner/repo`), URL Git HTTPS, hoặc thư mục cục bộ.
2. Chọn một plugin nếu source chứa nhiều plugin, rồi chọn các công cụ tương thích.
3. Xem lại các thay đổi và áp dụng.

![Hộp thoại thêm plugin: plugin được phát hiện cùng các target tương thích và không hỗ trợ](/img/plugins-add-dialog.png)

Hầu hết người dùng chỉ cần một repository và các ô chọn target. Trường tùy chọn
**Nhánh, thẻ hoặc commit Git** chọn một bản phát hành. Quá trình phát hiện hiển
thị thành phần và khả năng tương thích của từng target riêng biệt. Khi OpenCode
được liệt kê là không hỗ trợ vì không phát hiện được điểm vào của nó, **Đặt
đường dẫn điểm vào** trên hàng đó nhận file đã build và tìm lại trong source,
giữ nguyên những gì bạn đã chọn. Các symlink tương đối
an toàn trong repository được giữ nguyên.

Quy trình có hướng dẫn tương tự cũng có trong terminal:

```bash
skillshare plugin add
```

Claude Code, Codex, Copilot, Antigravity CLI, Grok, Muse Code, Pi hoặc OpenCode CLI phải được cài **tại nơi backend Skillshare chạy**.
Một plugin Oh My Pi mà `package.json` của nó liệt kê các dependency cũng cần bun ở đó.
Với Codex, CLI bên trong ứng dụng desktop Codex được tính; trên máy mà Codex nằm ở nơi khác, hãy đặt [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli).
Thay vào đó, Cursor và Antigravity desktop nhận các file hoàn chỉnh trong thư mục plugin cục bộ của chúng.
Một dashboard chạy bên trong container không thể quản lý các plugin chỉ được cài trên
máy host. Hãy dùng CLI cục bộ, hoặc chạy Skillshare bên cạnh các client gốc.

Các target cài đặt là **Claude Code, Codex, Cursor, Antigravity Desktop, Antigravity CLI,
GitHub Copilot CLI, Muse Code, Pi và OpenCode**. Grok yêu cầu cài đặt gốc và tin cậy
trước khi nhập. Muse Code chỉ chạy hook và máy chủ MCP của một plugin sau khi bạn phê duyệt
chúng bằng `muse plugins approve`; Skillshare không bao giờ phê duyệt chúng. Các định dạng Kimi, Hermes và Devin có thể phát hiện được; việc cài đặt tự động của chúng
không khả dụng và giao diện giải thích lý do.
Hãy chọn định dạng được phát hành cho target của bạn; Skillshare không dịch plugin
giữa các công cụ. Chế độ dự án hỗ trợ Claude, Antigravity Desktop, Pi và OpenCode.
Antigravity Desktop (`antigravity` hoặc `agy`) và CLI (`antigravity-cli`) dùng các kho
riêng biệt. Hãy chọn bản bạn chạy.

## Đã cài thứ gì đó rồi?

Chọn **Nhập bản đã cài** và chọn một bản cài gốc. Việc nhập ghi nhận
nó mà không cài lại, không sao chép thông tin xác thực của nó, và không thay đổi việc nó có
được bật trong Agent của nó hay không. Nhập khả dụng cho Claude, Codex, Copilot, Antigravity CLI, Grok, Muse Code, Pi và OpenCode;
hãy dùng **Thêm plugin** cho các gói cục bộ của Cursor và Antigravity.
Để nhập nhiều bản cùng lúc, hãy đánh dấu chúng (hoặc tiêu đề của một Agent) và chọn
**Nhập các mục đã chọn**; mỗi bản được nhập lần lượt và hộp thoại vẫn mở.
Một bản cài có bộ lọc tài nguyên được nhập riêng, sau một bước xem lại.

```bash
skillshare plugin import review@team --from claude --no-tui
```

Nếu một gói logic dùng các bản phân phối gốc khác nhau cho các công cụ khác nhau,
hãy thêm/nhập từng bản phân phối bằng cùng một `--name` và target phù hợp.
Skillshare không suy ra sự tương đương từ tên hiển thị.

Một lần nhập ghi nhận bản cài gốc trên máy này. Một máy mới sẽ bỏ qua một
khai báo chỉ-gốc cho đến khi bạn cài nó theo cách gốc và nhập ID cục bộ của nó
với cùng `--name`. Bộ chọn gói trong dashboard và các lựa chọn nhập theo tên trong TUI
có thể gắn nó vào khai báo đó. Nhập vào một target hiện có do source quản lý
sẽ giữ nguyên công thức dùng chung của nó và các bản cài trên máy khác không đổi. Về yêu cầu xem lại source
và di chuyển, xem
[Sync giữa các máy — Plugin](/docs/how-to/sharing/cross-machine-sync#plugins).

Khi bản sao plugin của một Agent là một bản nhập nhưng plugin có source Git hoặc cục bộ,
hãy chọn **Để Skillshare quản lý** trong menu hàng của nó, hoặc trên hàng của nó trong
hộp thoại cập nhật. Bước xem lại gỡ bản sao riêng của Agent và cài source trong
một bước; nếu việc cài đặt sẽ bị chặn, không có gì thay đổi. Sau đó Skillshare kiểm tra
và cập nhật nó cùng các Agent khác. Các gói npm và Agent đã tắt sync
không cung cấp tùy chọn này.

## Chọn nơi sync

Mỗi liên kết được quản lý có một ô chọn. Ô chọn nghĩa là **đưa target này vào
sync**, không phải “bật bên trong Agent.”

- Đánh dấu nó, rồi sync để cài một plugin còn thiếu.
- Mở hàng của một plugin cũng liệt kê, chưa đánh dấu, các Agent khác mà source của nó có gói
  dành cho. Đánh dấu một Agent sẽ mở bản xem trước cài đặt. Các Agent mà source không thể phục vụ được đếm
  ở cuối hàng, và con số đó mở ra các lý do.
- Một plugin có thể được thêm mà không đánh dấu Agent nào. Nó được giữ trong Skillshare, hiển thị là
  **Chưa có Agent nào**, và không có gì được cài cho đến khi bạn đánh dấu một Agent trong hàng của nó.
- Bỏ đánh dấu nó, rồi sync để gỡ bản cài được quản lý đó.
- Định nghĩa gói vẫn còn, nên bạn có thể chọn lại target sau này.
- Một plugin bị tắt bên trong Claude hoặc Codex vẫn tắt; hãy quản lý cài đặt gốc
  trong công cụ đó.
- Các plugin được thêm từ cùng một source dùng chung một hàng, hàng này đếm có bao nhiêu plugin trong số đó
  sync. Mở nó để xem hàng riêng của từng plugin. Menu của nó cập nhật, tạm dừng hoặc tiếp tục sync
  cho, hoặc gỡ tất cả chúng cùng lúc.
- Đánh dấu ô ở đầu các hàng, trong bất kỳ mục nào, để thao tác trên chúng cùng nhau. Thanh
  ở dưới cùng bật sync hoặc tạm dừng nó, cập nhật những gì lần kiểm tra gần nhất tìm thấy, hoặc
  gỡ chúng. Mỗi hành động bỏ qua các plugin mà nó không áp dụng.
- Để cài một plugin trên một số máy mà không phải các máy khác, mở menu của nó trên máy
  khác biệt và chọn **Đặt chỉ cho máy này…**. Mỗi Agent có một công tắc cho
  máy này, với những gì các máy khác nhận ở bên dưới; **Restore** đặt nó trở lại như
  vậy. Lựa chọn nằm trong trạng thái của máy này, không phải cấu hình dùng chung, và hàng
  cùng các Agent của nó hiển thị **Chỉ máy này**. Đánh dấu một Agent trong hàng thay đổi mọi
  máy và bỏ lựa chọn riêng của máy này. Tương đương CLI là
  [`--machine-local`](/docs/reference/commands/plugin#machine-local).

Trong dashboard, hộp **Sync** ở góc trên bên phải của trang Plugins liệt kê những gì
lần sync tiếp theo sẽ cài hoặc gỡ cho từng Agent. Nút của nó mở một bản xem trước;
không có gì thay đổi trong một Agent cho đến khi bạn xác nhận. Danh sách plugin xuất hiện ngay,
trong khi cột **Agent** bên dưới hộp được điền khi CLI của từng Agent trả lời.
Sau một lần chạy, hộp liệt kê những gì đã xảy ra: các lỗi trước, rồi các thay đổi khác, với
các Agent kết thúc giống nhau trên một hàng. Những gì giữ nguyên được gấp vào một
dòng **Không đổi**, dòng này mở ra một hàng cho mỗi plugin, các gói Pi riêng. Bản xem trước
gấp những gì nó để yên theo cùng cách, bên dưới các thay đổi nó sẽ thực hiện. Danh sách hiển thị
phiên bản đã cài của mọi gói Pi, đọc từ gói Pi đã cài.

```bash
skillshare plugin disable review --target codex --no-tui
skillshare sync plugins --dry-run
skillshare sync plugins --no-tui
```

Menu của một plugin có **Xem file**: bản sao cục bộ đã xem lại của source của nó, chỉ đọc,
với Markdown đã kết xuất. Một plugin đã nhập không có bản sao cục bộ, nên nó không có mục như vậy.

**Chia sẻ** trong tiêu đề trang, hoặc trong menu của một plugin, liệt kê các plugin được thêm từ một
source Git HTTPS. Đánh dấu nhiều plugin và sao chép một lệnh thêm tất cả chúng theo thứ tự, mỗi plugin
với cùng source, plugin, tên, ref và điểm vào. Mọi lần thêm đều truyền `-g`, nên các
plugin đi vào cấu hình toàn cục ngay cả khi lệnh chạy bên trong một dự án.
Theo mặc định lệnh cũng truyền `--no-tui`, nên nó thêm mọi plugin vào Skillshare
mà không hỏi; người chạy nó sau đó đánh dấu các Agent trên trang Plugins để cài. Đánh dấu **Hỏi nơi cài từng
plugin** để bỏ `--no-tui`, để mỗi lần thêm mở bộ chọn Agent của nó thay vào đó. Các plugin từ một thư mục cục bộ không được liệt kê, vì đường dẫn
chỉ tồn tại trên máy của bạn.

Cùng hộp thoại đó liệt kê các gói npm, sau các plugin. Một gói npm được tải xuống
khi nó được thêm, nên lần thêm của nó nêu một target: `skillshare plugin add npm:<package>
--target pi -g --no-tui` cài nó vào Pi ngay lập tức, và một gói chỉ Oh My Pi có
nêu `--target omp`. Khi **Hỏi nơi cài từng plugin** được đánh dấu, lệnh bỏ
target và hỏi dùng target nào. Các gói Pi từ Git hoặc một đường dẫn cục bộ
không được liệt kê.

Plugin tách biệt khỏi việc sync skill và MCP thông thường. Các thành phần đóng gói của chúng
không đồng thời được sao chép vào các source Skillshare độc lập.

## Cập nhật và khôi phục {#updates-and-recovery}

Trong khi dashboard vẫn mở, một lần quay lại Plugins trong vòng một ngày hiển thị
lần kiểm tra gần nhất mà không hỏi lại. Tải lại trang, một plugin không thể
kiểm tra, thêm, sync, cập nhật hoặc gỡ plugin tại đây, hoặc **Kiểm tra bản cập nhật**
sẽ kiểm tra lại sớm hơn. Các kết quả cũ vẫn hiển thị trong lúc kiểm tra mới.
Dùng nút làm mới trong **Tools** để hỏi lại các Agent, và **Kiểm tra bản cập nhật**
trong tiêu đề để kiểm tra bản cập nhật ngay lập tức.
Các plugin được kiểm tra cùng lúc: mỗi hàng hiển thị kết quả của nó ngay khi lần kiểm tra riêng của nó
hoàn tất, và tiêu đề hiển thị các Agent mà lần kiểm tra hỏi, xám cho đến khi từng Agent
trả lời, và đếm số plugin đã kiểm tra đến nay. Khi lần kiểm tra và cột **Tools**
chạy cùng nhau, như khi trang mở, chúng dùng chung mỗi lần hỏi CLI của Agent; Codex có thể được
hỏi riêng, để lần kiểm tra không chờ danh mục plugin của nó. Một plugin không thể kiểm tra hiển thị **Kiểm tra thất bại**, bao gồm
một plugin mà CLI của Agent của nó không trả lời trong 3 phút; di chuột lên nó để xem lý do. Một hàng mà source của nó có phiên bản mới hơn hiển thị `old → new`, và
nút tiêu đề ghi **Cập nhật N**. Nó mở một hộp thoại liệt kê mọi plugin
có bản cập nhật, được đánh dấu theo mặc định, cùng các Agent nó được cài trên đó; bỏ đánh dấu một
plugin hoặc một Agent để loại nó ra. **Mới trong phiên bản này** nêu những gì bản cập nhật thêm
vào plugin, chẳng hạn hooks. **Cập nhật N plugin** chạy các lựa chọn lần lượt
và hiển thị mỗi hàng là đang chờ, đang cập nhật, đã cập nhật, thất bại hoặc đã bỏ qua.
**Dừng sau plugin này** hoàn tất plugin đang chạy và để lại phần còn lại. Một hàng thất bại
nêu các Agent đã cập nhật và các Agent thất bại, cùng lỗi, và
**Thử lại** chỉ gửi các Agent thất bại. Các kết quả cập nhật trang, nên
không cần kiểm tra lại. Một source đã thay đổi kể từ lần kiểm tra sẽ không cài gì cả;
hãy kiểm tra lại để xem lại phiên bản mới. Một gói npm trong Pi là ngoại lệ: Pi
cài phiên bản npm gọi là mới nhất. Khi một lần kiểm tra bạn bắt đầu thấy
mọi thứ đã mới nhất, nút tiêu đề ghi **Tất cả đã mới nhất** trong chốc lát
thay vì mở hộp thoại. Khi các plugin duy nhất còn lại là các bản nhập, mà Agent của chính chúng
kiểm tra, nó ghi **Không có bản cập nhật; các bản nhập không được kiểm tra** thay vào đó; di chuột lên để biết lý do.

Các source Pi Roam cũng nằm trong cùng số đếm và hộp thoại đó. Mỗi source được cập nhật trọn vẹn, cùng
mọi plugin bên trong, sau các lựa chọn khác. Một source mà Skillshare chưa quản lý, hoặc cần xử lý
trong Pi Roam trước, được liệt kê dưới **Cập nhật bên trong Agent**.

Claude có thể cập nhật qua CLI gốc của nó. Codex thêm lại plugin từ
bản chụp đã xem lại, trừ khi nó bị tắt trong Codex, điều mà việc thêm sẽ bật lại
; một plugin Codex đã nhập được cập nhật bằng cách nâng cấp marketplace của nó. Cursor và
Antigravity thay thế các bản sao cục bộ được quản lý sau khi kiểm tra các sửa đổi cục bộ. Pi và
OpenCode cập nhật bản chụp đã xem lại. Oh My Pi gỡ bản cài riêng của nó và
cài lại commit đã xem lại, mà không chạy nâng cấp gốc của OMP. Copilot và Antigravity CLI có thể làm mới một
source đã xem lại trong khi giữ trạng thái bật đã biết. Muse Code cài lại
bản chụp đã làm mới và giữ một plugin bạn đã tắt trong Muse ở trạng thái tắt; hãy phê duyệt lại
hook và máy chủ MCP của nó sau đó. Các bản cập nhật Grok ở lại trong
công cụ gốc, và hộp thoại liệt kê các bản cài như vậy riêng dưới **Cập nhật bên trong
Agent**; xem tài liệu tham khảo lệnh về giới hạn gói đã nhập. Một source
không còn cung cấp plugin tương thích được liệt kê dưới **Không thể cập nhật**. Một target không thể tiếp cận được báo là thất bại kèm lý do, và các Agent khác của plugin vẫn cập nhật.

Một gói npm trong Pi không có source để so sánh, nên lần kiểm tra so sánh phiên bản
đã cài của nó với phiên bản mới nhất trên npm. Một gói npm trong Oh My Pi được
kiểm tra theo cùng cách, so với phiên bản Skillshare đã cài; bản cập nhật của nó cài
phiên bản mới như bất kỳ source nào khác.

Nếu một target thất bại, kết quả giữ các kết quả thành công. Hãy giải quyết vấn đề xác thực hoặc cấu hình của client gốc,
rồi sync lại target đó:

```bash
skillshare sync plugins review --target claude --no-tui
```

Các bản chụp thuộc sở hữu của Skillshare. Nếu nội dung của chúng đã bị sửa từ bên ngoài,
Skillshare chặn việc thay thế để bạn có thể giữ các sửa đổi đó trước. Các thư mục Python
`__pycache__` mà script của một plugin để lại khi chúng chạy, trong một
bản chụp hoặc trong bản sao cục bộ Cursor và Antigravity dùng, không được tính là sửa đổi (trong một bản chụp, trừ khi source của plugin tự bao gồm `__pycache__`), và một bản cập nhật không giữ chúng. Các bản tóm tắt source
phát hiện thay đổi; chúng không đảm bảo mọi bản cài gốc
hoặc marketplace đã nhập đều có thể tái tạo trên các máy.

Về tự động hóa, chi tiết phạm vi và mọi flag, xem [plugin](/docs/reference/commands/plugin).
