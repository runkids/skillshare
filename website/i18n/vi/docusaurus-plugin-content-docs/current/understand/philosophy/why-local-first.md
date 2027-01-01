---
sidebar_position: 1
description: Vì sao skillshare là một binary Go duy nhất không phụ thuộc runtime, gồm chuỗi phụ thuộc bằng không, hành vi giống nhau trên mọi nền tảng, ngoại tuyến theo mặc định và các đánh đổi của lựa chọn đó.
---

# Vì sao ưu tiên cục bộ (Local-First)

> skillshare là một binary duy nhất không phụ thuộc runtime. Đây là lý do.

## Quyết định

skillshare được phát hành dưới dạng một binary Go duy nhất. Không Node.js, không Python, không trình quản lý package, không daemon. Cài nó, chạy nó, xong.

Đây không phải con đường ít kháng cự nhất — đó là lựa chọn có chủ đích, xuất phát từ ba nguyên tắc.

## Nguyên tắc 1: Chuỗi phụ thuộc bằng không

Mỗi dependency là một bề mặt tấn công và một gánh nặng bảo trì.

Nếu skillshare yêu cầu Node.js, bạn sẽ phải quản lý phiên bản Node, xử lý `node_modules`, đối phó với native module theo từng nền tảng, và tin tưởng toàn bộ chuỗi cung ứng npm. Với một công cụ quản lý skill AI — vốn tự thân là nội dung không đáng tin cậy — việc thêm một chuỗi phụ thuộc không đáng tin cậy là không thể chấp nhận.

Go biên dịch thành binary tĩnh. Chuỗi phụ thuộc kết thúc ở thời điểm biên dịch. Thứ bạn tải xuống là thứ bạn chạy.

## Nguyên tắc 2: Hoạt động giống nhau ở mọi nơi

skillshare chạy trên:
- macOS (Intel và Apple Silicon)
- Linux (amd64 và arm64)
- Windows (amd64)
- Container Docker (không cần thiết lập đặc biệt)
- Pipeline CI/CD (không cần runtime ngôn ngữ)
- Dev container và Codespaces

Một binary duy nhất nghĩa là hành vi giống hệt nhau trên mọi nền tảng. Không còn gỡ lỗi kiểu "máy tôi chạy được". Không còn lệch môi trường CI.

## Nguyên tắc 3: Ngoại tuyến theo mặc định

Các thao tác cốt lõi của skillshare — `sync`, `list`, `status`, `backup`, `restore` — hoạt động không cần mạng. Chỉ những thao tác rõ ràng cần máy từ xa (`install`, `search`, `check`, `update`, `push`, `pull`) mới cần kết nối.

Điều này quan trọng đối với:
- **Môi trường cách ly mạng (air-gapped)**: Các tổ chức quốc phòng, y tế và tài chính thường hạn chế truy cập mạng
- **Kết nối không ổn định**: Tàu, máy bay, WiFi hội nghị
- **Tốc độ**: Thao tác cục bộ hoàn thành trong mili-giây, không phải vài giây

## Vì sao không làm plugin của trình quản lý package?

Chúng tôi đã cân nhắc phát hành dưới dạng package npm, formula Homebrew (nay chúng tôi hỗ trợ như một kênh bổ sung), hoặc package pip. Mỗi cách đều có cùng một vấn đề: chúng thêm một phụ thuộc runtime mà người dùng skillshare có thể không có hoặc không muốn.

Một lập trình viên dùng Cursor trên Windows không nên phải cài Homebrew. Một pipeline CI chạy Alpine Linux không nên cần Node.js. Công cụ nên thích ứng với môi trường của người dùng, không phải ngược lại.

## Đánh đổi

Cách tiếp cận binary duy nhất cũng có chi phí:

- **Độ phức tạp khi build**: Biên dịch chéo cho hơn 6 đích, tắt CGO
- **Cơ chế cập nhật**: Không có `npm update` — skillshare có lệnh `upgrade` riêng
- **Phân phối UI**: Dashboard web không thể đóng gói cùng binary (quá lớn), nên nó được tải lúc chạy và lưu cache

Chúng tôi chấp nhận những đánh đổi này vì chúng giữ trải nghiệm người dùng đơn giản: tải xuống, chạy, xong.

## Liên quan

- [Thiết kế ưu tiên bảo mật](/docs/understand/philosophy/security-first)
- [So sánh với các công cụ khác](/docs/understand/philosophy/comparison)
