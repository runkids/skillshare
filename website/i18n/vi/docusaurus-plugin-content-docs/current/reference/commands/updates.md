---
sidebar_position: 4
description: Tài liệu tham chiếu cho skillshare updates, lệnh bật hoặc tắt việc kiểm tra phiên bản tự động và thông báo cập nhật cho CLI, skill, dashboard và ứng dụng máy tính.
---

# updates

Kiểm soát việc kiểm tra phiên bản tự động và thông báo cập nhật cho CLI, skill tích hợp sẵn,
dashboard web và các bản phát hành ứng dụng máy tính tương thích. Đây là **tùy chọn toàn cục**, kể cả trong chế độ dự án.
Các điều khiển trên ứng dụng máy tính yêu cầu một bản phát hành ứng dụng có chứa [skillshare-app#126](https://github.com/runkids/skillshare-app/pull/126).
Chỉ nâng cấp CLI không tắt được việc kiểm tra tự động trong các bản dựng ứng dụng máy tính cũ hơn.

## Cách dùng {#usage}

```bash
skillshare updates             # Hiển thị tùy chọn đang có hiệu lực
skillshare updates off         # Tắt kiểm tra tự động và thông báo
skillshare updates on          # Restore kiểm tra tự động
skillshare updates check       # Kiểm tra phiên bản CLI ngay một cách tường minh
skillshare updates --json      # Đọc tùy chọn đã lưu và đang có hiệu lực
```

| Tùy chọn | Mô tả |
|--------|-------------|
| `on` / `off` | Lưu tùy chọn toàn cục |
| `check` | Kiểm tra phiên bản CLI ngay, bỏ qua tùy chọn và bộ nhớ đệm phiên bản, rồi lưu kết quả vào bộ nhớ đệm |
| `--json` | Xuất JSON |
| `--help`, `-h` | Hiển thị trợ giúp |

Tùy chọn JSON có các trường `enabled` (đang có hiệu lực), `configured` (đã lưu, hoặc mặc định),
và `envOverride`. Việc đặt một tùy chọn không thay đổi ghi đè từ môi trường.

## Cấu hình {#configuration}

Việc kiểm tra tự động được bật theo mặc định. Để chọn không tham gia, hãy đặt mục này trong `config.yaml` toàn cục:

```yaml
updates:
  auto_check: false
```

Hoặc ghi đè nó cho một tiến trình và các tiến trình con của nó:

```bash
SKILLSHARE_AUTO_UPDATE_CHECK=false skillshare status
```

Thứ tự ưu tiên: **biến môi trường > config.yaml > true**. Các giá trị được chấp nhận là
`true`/`false`, `1`/`0`, `t`/`f` và các biến thể chữ hoa/thường kiểu boolean của Go.
Các giá trị trống hoặc không hợp lệ bị bỏ qua. Ghi đè từ môi trường không bao giờ được ghi ngược lại.

Khi việc kiểm tra bị tắt, các lệnh thông thường và `doctor` không kiểm tra phiên bản phát hành
cũng không hiển thị thông báo cập nhật, kể cả khi một lần kiểm tra cũ hơn đã lưu vào bộ nhớ đệm một bản phát hành mới hơn.
Giao diện web không tự động hiển thị hộp thoại cập nhật hoặc huy hiệu trạng thái phiên bản.
Một dashboard đã mở sẽ làm mới tùy chọn cục bộ mỗi năm giây (mà không
kiểm tra các bản phát hành), vì vậy việc tắt kiểm tra từ CLI hoặc ứng dụng cũng ẩn các lời nhắc hiện có.

Trong **Cài đặt → Chung** của Web và **Cài đặt → Cập nhật** của ứng dụng máy tính tương thích, công tắc
kiểm tra tự động ghi cùng một tùy chọn toàn cục. Một ghi đè từ môi trường sẽ khóa công tắc.
Ứng dụng máy tính làm mới các thay đổi tùy chọn từ bên ngoài trong vòng một phút và ẩn
huy hiệu phiên bản cũng như thông báo phiên bản gốc của hệ điều hành. CLI của nó phải hỗ trợ
`updates` để đọc/ghi tùy chọn đã lưu; các CLI cũ hơn giữ mặc định hiện có
và yêu cầu nâng cấp CLI để bật công tắc. Việc chọn không tham gia qua môi trường vẫn hoạt động.

## Kiểm tra thủ công và nâng cấp {#manual-checks}

`skillshare updates check`, **Kiểm tra cập nhật** trong Cài đặt Web, **Kiểm tra** trên ứng dụng máy tính,
và [upgrade](/docs/reference/commands/upgrade) vẫn khả dụng.
Kết quả thủ công được hiển thị tại nơi yêu cầu, mà không bật lại thông báo tự động.
Cài đặt Web cung cấp **Cập nhật ngay** sau khi một lần kiểm tra tường minh tìm thấy bản cập nhật. Các thông báo cập nhật
của Doctor đã lưu trong bộ nhớ đệm cũng bị ẩn; các lần kiểm tra JSON đánh dấu chúng bằng `update_available: true`
để các cảnh báo chẩn đoán không liên quan vẫn hiển thị.
Việc kiểm tra source của skill, agent, plugin và repo trên ứng dụng máy tính không phải là kiểm tra phiên bản phát hành
và không thay đổi.

Xem [biến môi trường](/docs/reference/appendix/environment-variables).
