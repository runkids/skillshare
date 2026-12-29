---
sidebar_position: 10
description: Các đánh đổi về kiến trúc giữa nền tảng skill tập trung và công cụ local-first như skillshare, bao gồm dữ liệu nằm ở đâu, khám phá, và cách chọn một cách tiếp cận.
---

# Tập trung vs Local-First

Các công cụ quản lý skill thường đi theo một trong hai cách tiếp cận kiến trúc: **nền tảng tập trung** hoặc **local-first**. Không cách nào tốt hơn tuyệt đối — mỗi cách đều có những đánh đổi. Trang này trình bày cả hai để bạn quyết định cách nào phù hợp với quy trình làm việc của mình.

:::tip Đây không phải so sánh tính năng
Để xem khác biệt ở cấp tính năng (quy trình cài đặt, định dạng cấu hình, v.v.), hãy xem [So sánh các cách tiếp cận quản lý skill](/docs/understand/philosophy/comparison). Trang này tập trung vào **đánh đổi về kiến trúc** — dữ liệu của bạn nằm ở đâu, việc khám phá hoạt động ra sao, và bạn kiểm soát những gì.
:::

## Hai cách tiếp cận

### Nền tảng tập trung

Một nền tảng tập trung lưu trữ một registry thống nhất, nơi skill được xuất bản, tìm kiếm và xếp hạng. Hoạt động cài đặt được tổng hợp thành các chỉ số cộng đồng như số lượt tải và bảng xếp hạng xu hướng.

**Điểm mạnh**:
- Khám phá tích hợp sẵn — duyệt, tìm kiếm và so sánh skill tại một nơi
- Tín hiệu cộng đồng — số lượt tải và xu hướng giúp làm nổi bật skill phổ biến
- Ít ma sát — không cần thiết lập để khám phá; chỉ cần tìm kiếm và cài đặt

**Cân nhắc**:
- Hoạt động cài đặt bị nền tảng theo dõi
- Quy tắc xếp hạng và đếm lượt do đơn vị vận hành nền tảng quản lý

### Local-First (skillshare)

skillshare giữ mọi trạng thái trên máy của bạn. Skill được cài đặt qua `git clone` và quản lý thông qua file cấu hình cục bộ. Không có gì được gửi tới máy chủ từ xa.

**Điểm mạnh**:
- Không telemetry — không theo dõi cài đặt, không dữ liệu nào được gửi đi đâu
- Sở hữu hoàn toàn — skill của bạn nằm trong hệ thống file của chính bạn
- Hoạt động ngoại tuyến sau lần cài đặt đầu tiên
- Một binary duy nhất, không phụ thuộc runtime

**Cân nhắc**:
- Không có chỉ số cộng đồng tích hợp sẵn (số lượt tải, xu hướng)
- Việc khám phá đòi hỏi thiết lập hoặc kết nối tới một hub

## Khám phá

Local-first không có nghĩa là không khám phá được. skillshare cung cấp ba kênh khám phá:

| Kênh | Cách hoạt động |
|---------|-------------|
| **Tìm kiếm GitHub** | `skillshare search <query>` — tìm kiếm trực tiếp các repo GitHub công khai |
| **Hub công khai** | `skillshare search --hub` — truy vấn [hub cộng đồng](https://github.com/runkids/skillshare-hub) tích hợp sẵn |
| **Hub tùy chỉnh** | `skillshare search --hub <url>` — truy vấn bất kỳ hub nào do bạn hoặc tổ chức của bạn duy trì |

### Hub là gì?

Hub là một file JSON tĩnh (`skillshare-hub.json`) liệt kê các skill cùng tên, mô tả, source và thẻ của chúng. Nó có thể nằm ở bất cứ đâu — một repo Git, máy chủ HTTP, hoặc hệ thống file cục bộ:

```bash
# Xây dựng chỉ mục từ các skill đã cài đặt của bạn
skillshare hub index

# Tìm kiếm hub nội bộ của một tổ chức
skillshare search --hub https://internal.corp/skills/hub.json

# Tìm kiếm một file chỉ mục cục bộ
skillshare search --hub ./skillshare-hub.json
```

Các hub độc lập với nhau — bất kỳ ai cũng có thể tạo một hub, và người dùng có thể kết nối tới nhiều hub cùng lúc. Điều này khiến chúng rất phù hợp với các tổ chức cần duy trì danh mục skill riêng bên cạnh danh mục công khai.

Xem [Hướng dẫn chỉ mục Hub](/docs/how-to/sharing/hub-index) để biết hướng dẫn chi tiết.

### Chỉ số tự lưu trữ

Bản thân skillshare không theo dõi lượt cài đặt, nhưng nếu bạn lưu trữ một hub trên máy chủ của riêng mình, bạn có thể thêm bất kỳ lớp phân tích nào phù hợp với mình:

1. Lưu trữ `skillshare-hub.json` trên máy chủ của bạn
2. Thêm ghi nhật ký yêu cầu hoặc một endpoint phân tích nhẹ
3. Theo dõi lượt tìm kiếm, lượt giới thiệu cài đặt, hoặc bất kỳ chỉ số nào bạn quan tâm

Điều này cho phép tác giả skill hoặc tổ chức đo lường mức độ áp dụng theo điều khoản của riêng họ.

## Chọn cách tiếp cận phù hợp

**Nền tảng tập trung có thể phù hợp hơn nếu:**
- Bạn muốn chỉ số cộng đồng và xu hướng tích hợp sẵn ngay từ đầu
- Bạn thích một điểm đến duyệt duy nhất để khám phá skill
- Bạn chỉ dùng một AI CLI và không cần sync giữa các công cụ

**Local-first có thể phù hợp hơn nếu:**
- Bạn dùng nhiều AI CLI và muốn quản lý thống nhất
- Bạn muốn hoạt động cài đặt ở lại trên máy của mình
- Bạn cần vận hành ngoại tuyến hoặc làm việc trong môi trường mạng hạn chế
- Bạn là tổ chức cần kiểm soát skill nào khả dụng và có thể khám phá được

---

## Xem thêm

- [So sánh các cách tiếp cận quản lý skill](/docs/understand/philosophy/comparison) — So sánh ở cấp tính năng
- [Hướng dẫn chỉ mục Hub](/docs/how-to/sharing/hub-index) — Xây dựng và sử dụng hub skill
- [lệnh hub](/docs/reference/commands/hub) — Tài liệu tham khảo lệnh hub
- [Hướng dẫn bảo mật](./security.md) — Quét bảo mật skill
