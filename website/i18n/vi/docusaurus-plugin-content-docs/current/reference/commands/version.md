---
sidebar_position: 6
description: Tài liệu tham chiếu cho skillshare version, lệnh in phiên bản đã cài đặt và giải thích cách thông báo cập nhật phát hiện các bản cài đặt qua Homebrew, Nix và PyPI.
---

# version

Hiển thị phiên bản skillshare hiện tại.

## Khi nào nên dùng {#when-to-use}

- Kiểm tra bạn đang chạy phiên bản nào trước khi báo lỗi
- Xác minh một lần nâng cấp đã thành công
- So sánh phiên bản của bạn với [bản phát hành mới nhất](https://github.com/runkids/skillshare/releases)

## Cú pháp {#synopsis}

```bash
skillshare version
skillshare -v
skillshare --version
```

## Đầu ra mẫu {#example-output}

```
skillshare version 0.16.6
```

## Thông báo cập nhật {#update-notifications}

Khi có phiên bản mới hơn, `skillshare` hiển thị một thông báo cập nhật sau các lệnh hỗ trợ nó. Thông báo này **nhận biết Homebrew**: nếu skillshare được cài đặt qua Homebrew, nó truy vấn `brew info` để lấy phiên bản formula mới nhất và gợi ý `brew upgrade skillshare`; nếu không, nó kiểm tra các bản phát hành trên GitHub và gợi ý `skillshare upgrade`.

Việc phát hiện diễn ra tự động — skillshare phân giải đường dẫn file thực thi của chính nó và kiểm tra xem nó có nằm dưới một tiền tố Cellar của Homebrew hay không (ví dụ: `/opt/homebrew/Cellar/skillshare/`). Một binary nằm dưới `/nix/store/` sẽ kiểm tra các bản phát hành trên GitHub. Nó gợi ý `nix profile upgrade skillshare` khi binary nằm trong `nix profile` của bạn, và trong trường hợp còn lại sẽ yêu cầu bạn cập nhật skillshare trong cấu hình Nix của mình rồi rebuild. Một binary được cài đặt từ gói `skillshare-cli` bởi uv, pipx, pip hoặc pixi sẽ kiểm tra PyPI, nơi trình cài đặt của nó cập nhật từ đó, và gợi ý lệnh của trình cài đặt đó, chẳng hạn `uv tool upgrade skillshare-cli`. Một binary trong một môi trường pixi từ gói conda `skillshare` sẽ kiểm tra các bản phát hành trên GitHub và gợi ý `pixi global update skillshare` hoặc, trong một dự án pixi, `pixi upgrade skillshare`.

Kết quả kiểm tra phiên bản được lưu trong bộ nhớ đệm 24 giờ tại `~/.cache/skillshare/version-check.json`. Mỗi lần kiểm tra tự động chờ GitHub hoặc PyPI tối đa một giây. Lần kiểm tra thất bại cũng được tính, nên skillshare hỏi lại sau 24 giờ.

## Xem thêm {#see-also}

- [upgrade](./upgrade.md) — Nâng cấp lên phiên bản mới nhất
- [doctor](./doctor.md) — Chẩn đoán toàn diện môi trường
- [status](./status.md) — Hiển thị trạng thái sync, bao gồm thông tin phiên bản
