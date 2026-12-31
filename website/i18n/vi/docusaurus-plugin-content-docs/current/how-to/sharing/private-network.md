---
sidebar_position: 5
description: Dùng skillshare giữa các máy kết nối được qua SSH bằng cách sync qua một bare repository trên một máy, mở dashboard từ xa và phục vụ skill qua MCP.
---

# Máy trong mạng riêng

Dùng skillshare giữa các máy của chính bạn khi chúng đã kết nối được với nhau qua SSH, ví dụ qua Tailscale, WireGuard hoặc mạng gia đình. Bạn không cần GitHub hay bất kỳ dịch vụ host nào.

Trang này trình bày ba nội dung:

- [Sync qua một repository trên một trong các máy của bạn](#ssh-remote) thay vì dịch vụ Git được host
- [Mở dashboard của máy khác](#remote-dashboard) từ máy bạn đang ngồi
- [Phục vụ skill của bạn cho agent trên máy khác](#remote-skills) qua MCP

Các ví dụ gọi các máy là `mac-mini` và `laptop`. Hãy dùng tên mạng của bạn cấp cho chúng, chẳng hạn tên MagicDNS của Tailscale.

## Trước khi bắt đầu {#before-you-start}

Kiểm tra SSH hoạt động mà không hỏi mật khẩu và máy kia tìm thấy skillshare:

```bash
ssh you@laptop skillshare version
```

Một lệnh chạy qua SSH không nạp profile shell tương tác của bạn, nên có thể không thấy thư mục skillshare được cài. Nếu không tìm thấy lệnh, hãy dùng đường dẫn đầy đủ mà `which skillshare` in ra trên máy đó (ví dụ `/opt/homebrew/bin/skillshare` với Homebrew trên Apple silicon), hoặc thêm thư mục đó vào `PATH` trong một file mà shell không tương tác đọc, chẳng hạn `~/.zshenv`.

## Sync qua repository trên một trong các máy của bạn {#ssh-remote}

`push` và `pull` hoạt động với mọi Git remote, nên một bare repository trên một trong các máy của bạn có thể thay thế GitHub.

Trên máy giữ repository (nó cũng có thể là một trong các máy bạn sync):

```bash
git init --bare ~/skillshare.git
```

Trên máy đầu tiên, kết nối skillshare tới đó qua SSH và push:

```bash
skillshare init --remote you@mac-mini:skillshare.git
skillshare push
```

`you@mac-mini:skillshare.git` là đường dẫn tương đối so với thư mục home của người dùng đó; `ssh://you@mac-mini/home/you/skillshare.git` với đường dẫn đầy đủ cũng dùng được. Trên máy giữ repository, bạn có thể đưa đường dẫn cục bộ (`~/skillshare.git`) thay thế. Nếu skillshare đã được thiết lập với một remote khác, chẳng hạn GitHub, `init` sẽ để nguyên; hãy chuyển bằng lệnh `init` in ra, chẳng hạn `git -C ~/.config/skillshare/skills remote set-url origin you@mac-mini:skillshare.git`, rồi `skillshare push`.

Một bare repository mới đặt tên `master` (hoặc `init.defaultBranch` của bạn) làm nhánh mặc định, nhánh này có thể không phải nhánh máy đầu tiên đã push. Các máy khác bắt đầu từ nhánh mặc định, nên hãy trỏ nó tới nhánh đã push:

```bash
git --git-dir ~/skillshare.git branch                            # nhánh đã push, chẳng hạn main
git --git-dir ~/skillshare.git symbolic-ref HEAD refs/heads/main
```

Không có bước này, `init` trên máy tiếp theo sẽ không tìm thấy gì để pull.

Sau đó chạy cùng lệnh `init --remote` trên mỗi máy còn lại. Từ đó trở đi, các lệnh thông thường được áp dụng:

```bash
skillshare push    # trên máy bạn đã thay đổi skill
skillshare pull    # trên máy khác; pull cũng chạy sync
```

Để cập nhật một máy khác mà không đăng nhập vào đó, hãy chạy `pull` của nó qua SSH:

```bash
skillshare push && ssh you@laptop skillshare pull
```

Mọi nội dung còn lại trong [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync) đều áp dụng nguyên vẹn: hành vi pull lần đầu, xung đột, và nội dung `push` cùng `pull` mang theo.

:::tip
Bare repository giờ là bản sao duy nhất của skill của bạn không nằm trên máy bạn chỉnh sửa. Hãy backup nó như mọi dữ liệu khác, hoặc thêm một remote thứ hai chẳng hạn một repository riêng được host.
:::

## Mở dashboard của máy khác {#remote-dashboard}

Mỗi máy có dashboard riêng, và nó chỉ quản lý máy đó. Có hai cách mở nó từ nơi khác.

### Qua SSH tunnel

Không có gì trên máy kia lắng nghe ngoài chính nó. Khởi động dashboard của nó ở chế độ nền, rồi chuyển tiếp một cổng cục bộ tới đó:

```bash
ssh you@laptop skillshare ui start
ssh -N -L 19421:127.0.0.1:19420 you@laptop
```

Nếu dashboard đó đã chạy trên một địa chỉ riêng (xem bên dưới), `ui start` sẽ báo nó đang chạy ở đó; hãy chuyển tiếp tới địa chỉ đó thay thế, chẳng hạn `-L 19421:100.101.102.103:19420`.

Mở `http://localhost:19421`. Cổng cục bộ `19421` tránh xung đột với dashboard đã chạy trên máy này tại `19420`.

### Trên địa chỉ mạng riêng

Khởi động dashboard trên địa chỉ mạng riêng cấp cho máy đó, chẳng hạn IP Tailscale của nó (`tailscale ip -4`):

```bash
skillshare ui start --host 100.101.102.103
```

Mở `http://100.101.102.103:19420` từ bất kỳ máy nào trên mạng. Dashboard trả lời tại một địa chỉ IP như nguyên trạng. Để mở bằng tên thay thế, hãy khởi động nó với tên đó, hoặc tin cậy địa chỉ chính xác bạn nhập:

```bash
skillshare ui start --host laptop.example.ts.net
skillshare ui start --host 100.101.102.103 --trusted-origin http://laptop:19420
```

Mọi tên khác đều nhận 403, điều này bảo vệ dashboard khỏi DNS rebinding. Xem [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy) để biết đầy đủ quy tắc.

:::warning
Dashboard không có đăng nhập. Bất kỳ ai truy cập được địa chỉ của nó đều dùng được toàn bộ, kể cả các trang MCP, Hooks và Plugins ghi các lệnh agent sẽ chạy. Chỉ bind nó vào một địa chỉ trên mạng bạn kiểm soát, giới hạn người truy cập được (ví dụ bằng quy tắc truy cập Tailscale), và không dùng `--host 0.0.0.0` trên máy tham gia các mạng bạn không tin cậy.
:::

Một trình chỉnh sửa mở từ dashboard sẽ khởi động trên máy của dashboard, không phải máy bạn duyệt từ đó.

## Phục vụ skill của bạn cho agent trên máy khác {#remote-skills}

Khi một agent chạy trên máy không có thiết lập skillshare riêng, nó có thể đọc skill của bạn từ `skillshare mcp serve` qua mạng thay vì một thư mục đã sync:

```bash
SKILLSHARE_MCP_TOKEN=change-me skillshare mcp serve --http 100.101.102.103:8765 --http-allow-insecure
```

Chỉ dùng `--http-allow-insecure` trên mạng tự mã hóa lưu lượng, chẳng hạn Tailscale hoặc WireGuard; ở nơi khác hãy phục vụ HTTPS. Trỏ MCP client của agent tới `http://100.101.102.103:8765/` với token làm bearer token. Xem [Phục vụ skill qua MCP](/docs/reference/commands/mcp#serve-skills-over-mcp) để biết quy tắc transport, tùy chọn TLS và nội dung được phục vụ.

## Giới hạn {#limits}

- `push` và `pull` mang theo skill, agent và extras, không mang `config.yaml` của từng máy. Plugin, máy chủ MCP và hook cần thiết lập riêng trên mỗi máy; xem [Plugin, MCP và hook](/docs/how-to/sharing/cross-machine-sync#plugins-mcp-hooks).
- Các máy có tên người dùng khác nhau lưu đường dẫn home khác nhau. Nếu bạn chia sẻ `config.yaml` bằng cách khác, hãy bật `preserve_tilde_on_save` (xem [Cấu hình](/docs/reference/targets/configuration)).
- Trên macOS, một lệnh khởi động qua SSH có thể không truy cập được login keychain. Nếu `ssh you@laptop skillshare pull` thất bại vì thông tin xác thực cho một remote HTTPS, hãy dùng remote SSH hoặc một biến môi trường token cho máy đó.

## Xem thêm

- [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync) — sync qua dịch vụ Git được host
- [ui](/docs/reference/commands/ui) — flag của dashboard và máy chủ chạy nền
- [mcp](/docs/reference/commands/mcp#serve-skills-over-mcp) — phục vụ skill qua MCP
- [init](/docs/reference/commands/init) — khởi tạo với `--remote`
