---
sidebar_position: 5
description: Cách cài đặt và sync skillshare từ postCreateCommand trong devcontainer.json của VS Code, thêm skill dự án, chạy trong GitHub Codespaces và kiểm thử cách ly bằng ssenv.
---

# Sử dụng skillshare trong Dev Containers

> Mở trong VS Code, skill đã sẵn sàng — không cần cài đặt tại máy.

## Điều kiện tiên quyết

- [VS Code](https://code.visualstudio.com/) kèm [tiện ích mở rộng Dev Containers](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)

## Cách hoạt động

VS Code Dev Containers cho phép bạn phát triển bên trong một container Docker. Bạn định nghĩa môi trường trong `.devcontainer/`, và VS Code lo phần còn lại — mở dự án, nhấp "Reopen in Container", và mọi thứ đã sẵn sàng.

skillshare phù hợp tự nhiên với quy trình này. Thêm nó vào `postCreateCommand` và skill sẽ được cài đặt và sync khi container khởi động.

## Thiết lập

Thêm hai thứ vào `.devcontainer/devcontainer.json` của bạn:

```json
{
  "postCreateCommand": "curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh && export PATH=\"$HOME/.local/bin:$PATH\" && skillshare init --no-copy --all-targets --no-git --no-skill && skillshare sync"
}
```

Lệnh export PATH áp dụng cho lệnh thiết lập này. Đối với các terminal sau đó, hãy thêm `export PATH="$HOME/.local/bin:$PATH"` vào cấu hình shell bên trong container (chẳng hạn `~/.bashrc`).

Vậy là xong. Khi một thành viên trong nhóm mở dự án trong VS Code và nhấp "Reopen in Container":

1. skillshare được cài đặt tự động
2. `init` chạy không cần nhắc hỏi — thêm mọi target AI CLI được nhận diện và bỏ qua việc nhập skill sẵn có, git và skill tích hợp sẵn
3. `sync` đưa skill tới mọi target

## Thêm skill dự án

Đối với skill chia sẻ trong nhóm, hãy commit một cấu hình `.skillshare/` vào repo:

```bash
# Bên trong container
skillshare init -p
skillshare install your-org/team-skills -p
```

Sau đó commit và cập nhật `postCreateCommand` để sync thêm skill dự án:

```json
{
  "postCreateCommand": "curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh && export PATH=\"$HOME/.local/bin:$PATH\" && skillshare init --no-copy --all-targets --no-git --no-skill && skillshare sync && skillshare sync -p"
}
```

Giờ đây mọi thành viên trong nhóm đều nhận được cùng các skill khi mở container.

## GitHub Codespaces

Cùng cấu hình `.devcontainer/` hoạt động trong Codespaces mà không cần thay đổi. Codespaces chạy `postCreateCommand` giống cách VS Code chạy.

## Kiểm thử cách ly bằng ssenv

Bên trong devcontainer, `ssenv` cho phép bạn tạo các môi trường skillshare cách ly để kiểm thử song song. Mỗi môi trường có thư mục `HOME` riêng với cấu hình, skill và target riêng.

| Lệnh | Chức năng |
|---------|-------------|
| `ssnew <name>` | Tạo môi trường cách ly mới |
| `ssuse <name>` | Chuyển sang một môi trường |
| `ssback` | Quay lại môi trường gốc |
| `ssls` | Liệt kê mọi môi trường |
| `ssrm <name>` | Xóa một môi trường |

```bash
ssnew demo && ssuse demo    # Tạo và chuyển sang
ss init && ss sync          # Các lệnh chạy trong môi trường cách ly
ssback                      # Quay lại môi trường gốc
```

Điều này hữu ích để kiểm thử thay đổi cấu hình hoặc việc cài đặt skill mà không ảnh hưởng tới thiết lập chính của bạn.

## Tiếp theo là gì?

- [Thiết lập skill dự án →](/docs/how-to/sharing/project-setup)
- [Chia sẻ trong nhóm →](/docs/how-to/sharing/organization-sharing)
- [Giải thích các chế độ sync →](/docs/understand/philosophy/sync-modes-explained)
