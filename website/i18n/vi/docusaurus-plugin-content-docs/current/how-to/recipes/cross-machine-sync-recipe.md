---
sidebar_position: 5
description: Giữ cùng một thư viện skill trên nhiều máy bằng cách push source skillshare lên một remote Git bằng skillshare push và pull nó ở nơi khác.
---

# Công thức: Sync giữa các máy

> Giữ skill ở trạng thái sync trên nhiều máy bằng git push/pull.

## Tình huống

Bạn làm việc trên một máy tính để bàn và một máy tính xách tay (hoặc máy ở nhà và văn phòng). Bạn muốn cùng một thư viện skill có sẵn ở mọi nơi mà không phải chạy lại các lệnh cài đặt trên từng máy.

## Giải pháp

### Thiết lập ban đầu (Máy A)

```bash
# Khởi tạo skillshare
skillshare init

# Cài đặt các skill của bạn
skillshare install your-org/team-skills
skillshare install another/repo --into tools

# Push source lên một remote git
skillshare push
```

`skillshare push` commit thư mục source của bạn vào một nhánh được git theo dõi và push lên remote đã cấu hình.

### Thiết lập trên máy mới (Máy B)

```bash
# Cài đặt skillshare
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

Nếu trình cài đặt in hướng dẫn thiết lập PATH, hãy làm theo chúng trước khi chạy các lệnh bên dưới. Nếu nó không in cảnh báo PATH nào, không cần thiết lập thêm.

```bash
# Chọn "Connect my existing skillshare repo" và dán URL repo.
# init pull các skill của bạn và đề nghị một lần sync đầu tiên.
skillshare init
```

### Quy trình sync hằng ngày

Trên bất kỳ máy nào:

```bash
# Pull các thay đổi mới nhất từ các máy khác
skillshare pull

# Sync tới các công cụ AI cục bộ
skillshare sync

# Sau khi thực hiện thay đổi cục bộ
skillshare push

# Hoặc làm cả hai chiều trong một bước: merge, push, rồi sync
skillshare push --pull
```

## Xác minh

- `skillshare push` thoát với mã 0 và báo cáo các thay đổi đã commit
- `skillshare pull` trên một máy khác hiển thị các thay đổi đã nhận
- `skillshare list` hiển thị các skill giống hệt trên cả hai máy
- `skillshare sync` tạo các symlink trên máy target

## Biến thể

- **Tự động sync khi đăng nhập**: Thêm `skillshare pull && skillshare sync` vào hồ sơ shell của bạn (`.bashrc` / `.zshrc`)
- **Giải quyết xung đột**: `pull` merge các commit từ cả hai máy và tự giải quyết các xung đột `.metadata.json`. Nếu cả hai máy sửa cùng một file skill, `pull` dừng lại, hoàn tác merge, và nêu tên file — hãy giải quyết bằng git trong thư mục source
- **Không có Git lưu trữ**: Giữ repository trên một trong các máy của bạn và tiếp cận nó qua SSH, và cập nhật một máy khác bằng `ssh <host> skillshare pull`. Xem [Máy trên mạng riêng](/docs/how-to/sharing/private-network)
- **Sync chọn lọc**: Dùng các bộ lọc `include` / `exclude` theo từng target trong `config.yaml` để kiểm soát skill nào mỗi công cụ nhận được. `config.yaml` không được push, nên hãy đặt chúng trên mỗi máy cần đến. Xem [Target và bộ lọc trên máy mới](/docs/how-to/sharing/cross-machine-sync#second-machine-filters)
- **Plugin, MCP và hook**: Chúng nằm trong `config.yaml`, mà `push` / `pull` không bao giờ mang theo. Xem [Plugin, MCP và hook](/docs/how-to/sharing/cross-machine-sync#plugins-mcp-hooks)

## Liên quan

- [Hướng dẫn sync giữa các máy](/docs/how-to/sharing/cross-machine-sync)
- [Tài liệu tham khảo lệnh `push`](/docs/reference/commands/push)
- [Tài liệu tham khảo lệnh `pull`](/docs/reference/commands/pull)
