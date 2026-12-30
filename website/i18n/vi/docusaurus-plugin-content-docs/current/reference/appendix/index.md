---
sidebar_position: 1
description: Dẫn tới các trang tham chiếu của skillshare về biến môi trường, cấu trúc file và định dạng URL, kèm bảng tóm tắt các đường dẫn Unix quan trọng cho cấu hình, backup, trash, nhật ký và bộ nhớ đệm.
---

# Phụ lục

Phụ lục tham chiếu kỹ thuật cho skillshare.

## Bạn đang tìm gì? {#what-are-you-looking-for}

| Chủ đề | Đọc |
|-------|------|
| Các biến môi trường ảnh hưởng tới skillshare | [Biến môi trường](/docs/reference/appendix/environment-variables) |
| Nơi skillshare lưu cấu hình, skill, nhật ký, bộ nhớ đệm | [Cấu trúc file](/docs/reference/appendix/file-structure) |
| Các định dạng URL git được hỗ trợ | [Định dạng URL](/docs/reference/appendix/url-formats) |
| Định dạng và tùy chọn của file cấu hình | [Cấu hình](/docs/reference/targets/configuration) |
| Tất cả lệnh CLI | [Lệnh](/docs/reference/commands) |

## Tham chiếu nhanh {#quick-reference}

### Đường dẫn quan trọng (Unix) {#key-paths-unix}

| Đường dẫn | Mục đích |
|------|---------|
| `~/.config/skillshare/config.yaml` | File cấu hình |
| `~/.config/skillshare/skills/` | Thư mục source (các skill của bạn) |
| `~/.config/skillshare/skills/.metadata.json` | Metadata của skill đã cài đặt (tự động quản lý) |
| `~/.local/share/skillshare/backups/` | Thư mục backup |
| `~/.local/share/skillshare/trash/` | Skill đã xóa mềm |
| `~/.local/state/skillshare/logs/` | Nhật ký thao tác và audit |
| `~/.local/state/skillshare/projects/` | Đăng ký dự án và khóa chỉ có trên máy này |
| `~/.cache/skillshare/ui/` | Dashboard web đã tải xuống |

### Biến môi trường {#environment-variables}

| Biến | Mục đích |
|----------|---------|
| `SKILLSHARE_CONFIG` | Ghi đè đường dẫn cấu hình |
| `GITHUB_TOKEN` | Xác thực API GitHub |

## Xem thêm {#see-also}

- [Cấu hình](/docs/reference/targets/configuration) — Chi tiết file cấu hình
- [Lệnh](/docs/reference/commands) — Tất cả lệnh
