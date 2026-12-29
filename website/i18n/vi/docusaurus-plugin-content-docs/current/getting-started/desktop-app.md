---
sidebar_position: 2
description: Cách cài đặt Skillshare App trên macOS, Windows hoặc Linux và dùng thiết lập lần đầu của ứng dụng để quản lý skill, agent, MCP và hook trong cửa sổ desktop.
---

# Ứng dụng Desktop

Quản lý skill, agent, MCP và hook trong cửa sổ desktop với **[Skillshare App](https://github.com/runkids/skillshare-app)**. Ứng dụng đưa dashboard skillshare lên macOS, Windows và Linux, kèm hướng dẫn thiết lập lần đầu.

**[Tải Skillshare App →](https://github.com/runkids/skillshare-app/releases/latest)**

## Cài đặt trên macOS

Với máy Mac dùng Apple Silicon, Homebrew là cách cài đặt được khuyến nghị:

```bash
brew tap runkids/tap
brew install --cask skillshare-app
```

Mở **skillshare** từ Applications sau khi cài đặt. Bản `.dmg` cũng có sẵn trong [bản phát hành mới nhất](https://github.com/runkids/skillshare-app/releases/latest).

## Cài đặt trên Windows hoặc Linux

Chọn trình cài đặt phù hợp từ [bản phát hành ứng dụng mới nhất](https://github.com/runkids/skillshare-app/releases/latest):

| Nền tảng | Trình cài đặt |
|---|---|
| Windows (x64) | `.exe` hoặc `.msi` |
| Linux (x64) | `.deb`, `.AppImage` hoặc `.rpm` |

Cài đặt gói dành cho hệ thống của bạn, rồi mở Skillshare App.

## Lần khởi chạy đầu tiên

Ứng dụng chạy trên CLI skillshare. Phần thiết lập sẽ hướng dẫn bạn qua các bước:

1. Cài đặt CLI, hoặc chọn binary bạn đã có sẵn.
2. Chọn các công cụ AI bạn muốn sync tới.
3. Chạy lần sync đầu tiên, rồi mở dashboard.

Từ dashboard, bạn có thể duyệt và cài đặt skill, xem trước thay đổi trước khi sync, và quản lý agent, MCP và hook. Ứng dụng desktop và [`skillshare ui`](../reference/commands/ui.md) dùng chung một dashboard.

## Thích dùng terminal hơn?

CLI vẫn sẵn sàng cho quy trình làm việc trên terminal và tự động hóa. Hãy bắt đầu với [hướng dẫn sync lần đầu bằng CLI](./first-sync.md), hoặc tra cứu một lệnh trong [tra cứu nhanh](./quick-reference.md).
