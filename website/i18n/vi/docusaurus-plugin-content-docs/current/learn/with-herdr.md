---
sidebar_position: 8
description: Cách thêm bảng skillshare vào layout Herdr bằng skillshare plugin add hoặc dashboard Herdr, giữ nó cập nhật, và dùng nó để xem và xử lý các skill cần cập nhật hoặc sync.
---

# Sử dụng skillshare trong Herdr

> Một bảng skillshare bên cạnh các agent của bạn: xem những gì cần cập nhật hoặc sync, và xử lý ngay mà không rời [Herdr](https://herdr.dev).

![Bảng skillshare trong Herdr](/img/herdr-panel-demo.png)

## Điều kiện tiên quyết

- Herdr 0.1.12 trở lên
- Đã cài đặt skillshare trên mỗi máy mà Herdr kết nối tới, tại `~/.local/bin`, `~/go/bin`, `/opt/homebrew/bin` hoặc `/usr/local/bin`

## Thiết lập

Mọi lựa chọn bên dưới đều thêm bảng vào layout bạn đang dùng; không có gì khác trong layout thay đổi. Herdr thay thế các layout của chính nó (Herdr, Terminals và Herdr 98) mỗi lần khởi động, vì vậy với một trong các layout đó, bảng sẽ đi vào một bản sao của nó, được tạo một lần, và Herdr chuyển sang bản sao đó.

### Bằng trình quản lý plugin của skillshare (khuyến nghị)

Khi Herdr đang mở trên cùng máy tính, hãy mở **Plugins → Add plugin** trong dashboard, dán liên kết [gói Mod](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod), giữ **Show the Skillshare panel in Herdr** được chọn, xem lại bản xem trước và áp dụng. Hoặc xem trước và áp dụng từ terminal; khi Herdr đang mở, `add` đặt bảng vào mà không cần flag:

```bash
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g --dry-run
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g
```

Sau đó skillshare sẽ cập nhật và gỡ bảng giúp bạn. Xem [Các mod và trình khởi chạy Herdr khác](#other-herdr-mods-and-launchers).

### Bằng một agent trong Herdr

Dán prompt này vào một agent trong Herdr. Nó dùng trình quản lý plugin của skillshare khi bản skillshare của bạn có tính năng đó, nếu không sẽ làm theo công thức của gói Mod:

```text
Read ~/.config/herdr-app/AGENTS.md and the recipe at https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod. If `skillshare plugin --help` lists --place, install it with Skillshare: run `skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app --place -g --dry-run`, show me the preview, and run it again without --dry-run once I agree. Otherwise follow the manual recipe and add the panel to my current layout.
```

Công thức chỉ thêm hoặc dùng lại nút bật/tắt và bảng skillshare, giữ nguyên thanh trạng thái, đồng hồ đo mức dùng CLI, giao diện và các tùy chỉnh khác của bạn.

### Từ Herdr layouts

Bảng này cũng được liệt kê tại [Herdr layouts](https://herdr.dev/layouts/runkids/skillshare--herdr--skillshare/). Dán prompt này vào một agent trong Herdr:

```text
Read ~/.config/herdr-app/AGENTS.md, then add this layout: herdr.dev/layouts/runkids/skillshare--herdr--skillshare. Follow its RECIPE.md: put the panel in my current window and do not switch layouts.
```

Agent đọc mọi file trước. Công thức của layout yêu cầu nó thêm bảng vào cửa sổ hiện tại của bạn, như trên; hãy yêu cầu layout đầy đủ nếu bạn muốn một cửa sổ riêng thay vào đó.

### Thủ công

Bảng được đóng gói trong repo skillshare tại [`herdr/skillshare`](https://github.com/runkids/skillshare/tree/main/herdr/skillshare).

1. Sao chép `mods/skillshare/` tới `~/.config/herdr-app/mods/skillshare/`.
2. Thêm hai khối được liệt kê trong `README.md` của thư mục vào layout của bạn; trước tiên hãy clone một trong các layout của Herdr. Để có layout đầy đủ trong một cửa sổ riêng thay vào đó, hãy sao chép `layouts/herdr-skillshare.json` và `layouts/herdr-skillshare.png` tới `~/.config/herdr-app/layouts/` và chuyển sang `herdr-skillshare` trong cài đặt của Herdr.
3. Chạy `herdr-app check ~/.config/herdr-app/mods/skillshare`.

Một nút **skillshare** xuất hiện trong thanh tab. Nó hiện và ẩn bảng, và bảng giữ nguyên trạng thái mở hoặc đóng khi bạn chuyển không gian.

## Cập nhật bảng

Nếu trình quản lý plugin của skillshare đã cài đặt bảng, hãy cập nhật nó bằng `skillshare plugin update skillshare -g`. Nếu không, việc cập nhật có agent hỗ trợ nên backup và chỉ thay thế mod skillshare đã cài đặt. Giữ layout hiện tại được chọn; giữ nguyên mọi layout, thanh trạng thái tùy chỉnh, đồng hồ đo mức dùng, cài đặt, key binding và mod không liên quan. Nếu cần điều chỉnh layout, chỉ hợp nhất các nút của riêng skillshare thay vì áp dụng lại layout đầy đủ.

Trong khi được hiển thị, bảng hỏi GitHub mỗi giờ một lần về bản phát hành skillshare mới nhất. Khi có bản mới hơn được phát hành, tiêu đề của nó hiện **Update panel**. Nó hỏi trước. Bảng do trình quản lý plugin của skillshare cài đặt sau đó được cập nhật bằng `skillshare plugin update skillshare -g --source-ref <tag>`. Nếu không, nó thay thế các file trong `~/.config/herdr-app/mods/skillshare/` bằng các file mà bản phát hành đó đóng gói, giữ các file bị thay thế trong `.bak-update-<version>` của thư mục đó; các thay đổi bạn đã thực hiện đối với chúng không được mang theo. Dù theo cách nào Herdr cũng tải lại bảng, và layout của bạn không bị chạm tới.

Bảng được cài đặt trước khi nút này tồn tại không có kiểm tra cập nhật. Hãy sao chép thủ công `mods/skillshare/` từ bản phát hành mới nhất đè lên `~/.config/herdr-app/mods/skillshare/` một lần; các bản cập nhật sau sẽ đến từ nút đó.

## Bảng làm gì

Bảng theo không gian mà Herdr hiển thị. Nó chạy skillshare trên máy của không gian đó, trong thư mục của terminal đang được tập trung.

- **Overview** trả lời trước: *Everything is in sync*, có bao nhiêu target cần sync (với một nút Sync duy nhất), hoặc có bao nhiêu lần kiểm tra source thất bại. Bên dưới, số lượng của mỗi loại trong source và một dòng tới mỗi target cho thấy target nào đang chờ. Phần còn lại của tab chỉ liệt kê những gì cần bạn: những gì đang chờ sync, những gì có bản cập nhật, thông báo hook, extras mà source của chúng bị thiếu, và các mục có kiểm tra source thất bại (`check failed`). Trong một dự án có `.skillshare/config.yaml`, một nút chuyển All · Project · Global bên cạnh các tab sẽ chọn phạm vi.
- **Library** liệt kê skill, agent, máy chủ MCP, plugin, hook và extras (extras file và thư mục), được nhóm thành *Need a look* (bao gồm các mục `check failed`), *Needs sync*, *Update available*, *In sync* và *Off* đối với các mục bị tắt. Ghi chú bộ nhớ được liệt kê riêng bên dưới extras, không có trạng thái sync. Đối với skill và agent, *In sync* nhóm các mục từ cùng một repo thành các hàng có thể thu gọn; chuyển sang List để có danh sách phẳng. In sync hiển thị tối đa 150 mục mỗi trang. Lọc sẽ tìm kiếm mọi mục và quay lại trang đầu tiên.
- **Rows** mở bản xem trước. Một skill hiển thị `SKILL.md` và các file của nó, một máy chủ MCP hiển thị cài đặt của nó với các giá trị bí mật bị ẩn, một extra hiển thị file của nó hoặc các file của một thư mục, và tab Targets của bản xem trước hiển thị trạng thái theo từng target. Skill và agent cung cấp Update, Diff, Disable (hoặc Enable đối với mục bị tắt; lần sync tiếp theo sẽ áp dụng), Uninstall, và *Ask &lt;agent&gt; to audit…*, thao tác này gửi mục tới agent Herdr đang được tập trung sau khi bạn xác nhận. Các hook được khai báo ở cấp cao nhất cung cấp Enable, Disable và Remove, mỗi thao tác đều sau khi xác nhận; Sync áp dụng các thay đổi đã lưu.
- Số lượng hook bao gồm các mục có tên và việc dọn dẹp đang chờ; các thông báo chẩn đoán có hàng riêng. Xung đột hook chặn việc sync mọi loại tài nguyên cho tới khi được giải quyết trong CLI hoặc dashboard. Nếu không đọc được kế hoạch, các mục hiển thị trạng thái sync không xác định bên ngoài các nhóm.
- **Install** nhận một URL repo hoặc source dạng viết gọn. Bảng xem trước kế hoạch cài đặt bằng `skillshare install --dry-run --json` và hiển thị danh sách chọn khi repo có nhiều skill. Trong bước audit, bảng tạo một bản clone nông tạm thời, chạy [`skillshare audit`](/docs/reference/commands/audit) trên các skill đã chọn, và chỉ cài đặt khi audit đạt. Một audit bị chặn sẽ hiển thị các phát hiện, kèm *Install anyway* (`--force`) và *Ask &lt;agent&gt; to review…*.
- **Source** hiển thị trạng thái repo source của bạn. Hộp thoại của nó cung cấp Pull, Commit and push, và Sync both ways. Khi một lần pull dừng lại ở các file mà cả hai máy đều đã thay đổi, bạn chọn một phiên bản cho mỗi file từ bản xem trước song song. `.metadata.json` hợp nhất theo từng mục, theo cách [`skillshare pull`](/docs/reference/commands/pull) thực hiện.
- **Machines** hiển thị phiên bản skillshare của mỗi máy Herdr, remote, source và các target của nó, cùng các cảnh báo doctor, kèm Pull and sync và, khi có bản phát hành mới hơn, Update. Một máy có thay đổi chưa commit hoặc chưa push sẽ cung cấp Sync both ways thay vào đó, vì một lần pull thông thường sẽ bị từ chối.

Bảng làm mới mỗi 20 giây trong khi được hiển thị, chạy `skillshare check` mỗi 10 phút, và không làm gì trong khi bị ẩn.

## Các mod và trình khởi chạy Herdr khác {#other-herdr-mods-and-launchers}

[`skillshare plugin`](/docs/reference/commands/plugin#herdr-app) có thể cài đặt các mod Herdr khác, và các ứng dụng trình khởi chạy như Lantern, với target `herdr-app`. Nó giữ chúng cập nhật bằng `check` và `update`, như mọi plugin khác:

```bash
skillshare plugin add owner/herdr-mods --target herdr-app -g
```

Đối với một mod bên trong một repo lớn hơn, hãy dán liên kết GitHub tới thư mục gói của nó
hoặc file `mods/<id>/main.js` của nó vào **Plugins → Add plugin**. Điều này cũng hoạt động với
[gói Mod của bảng này](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod)
và [gói Layout](https://github.com/runkids/skillshare/tree/main/herdr/skillshare) của nó, gói này cài đặt cùng một bảng.
Khi Herdr đang mở trên cùng máy tính, hãy giữ **Show the Skillshare panel in Herdr**
được chọn (CLI đặt nó theo mặc định; `--no-place` bỏ qua). Bản xem trước nêu tên layout sẽ nhận
nút bật/tắt và bảng: layout bạn đang dùng, hoặc bản sao được tạo từ một trong các layout của Herdr.
Các mod có dock riêng được đặt theo cùng cách, mỗi mod có các nút riêng, vì vậy
nhiều mod dùng chung một layout. Tạm dừng hoặc gỡ một mod chỉ lấy ra các nút của nó.

## Liên quan

- [Sync](/docs/reference/commands/sync)
- [Push](/docs/reference/commands/push) và [Pull](/docs/reference/commands/pull)
- [Audit](/docs/reference/commands/audit)
