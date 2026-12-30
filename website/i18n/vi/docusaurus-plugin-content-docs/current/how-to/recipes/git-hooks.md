---
sidebar_position: 4
description: Khai báo các hook cấu hình Git trong một Entry skillshare với các helper phân giải file thực thi từ PATH, dùng hook rewrite và pre-push của Roborev làm ví dụ.
---

# Công thức: Hook Git với helper di động

Quản lý các hook cấu hình Git trên nhiều máy mà không nhúng đường dẫn cài đặt của một công cụ
vào mọi repository. Yêu cầu Git 2.54+; `parallel` cần 2.55+.

## Tình huống

Roborev ánh xạ lại các review sau một lần rewrite và xả các batch đang chờ trước một lần push.
Git nối thêm các đối số sự kiện, trong khi `post-commit` của Roborev không chấp nhận đối số vị trí
nào. Các helper giữ ranh giới đó rõ ràng và phân giải file thực thi từ
`PATH` sau các lần nâng cấp.

## Giải pháp

Lưu Entry này thành `roborev.yaml`:

```yaml
description: Remap reviews after rewrites and flush batches before push
bindings:
  git:
    commands:
      roborev.post-rewrite:
        events: [post-rewrite]
        command: "{files}/post-rewrite"
      roborev.pre-push:
        events: [pre-push]
        command: "{files}/pre-push"
    files:
      post-rewrite: |
        #!/bin/sh
        PATH="$PATH:/opt/homebrew/bin:/home/linuxbrew/.linuxbrew/bin:/usr/local/bin"
        command -v roborev >/dev/null 2>&1 || exit 0
        exec roborev remap --quiet 2>/dev/null
      pre-push: |
        #!/bin/sh
        PATH="$PATH:/opt/homebrew/bin:/home/linuxbrew/.linuxbrew/bin:/usr/local/bin"
        command -v roborev >/dev/null 2>&1 || exit 0
        roborev post-commit --flush-push 2>/dev/null || true
```

Các wrapper này khớp với hành vi hook của Roborev 0.69. Helper rewrite kế thừa
stdin của Git trực tiếp. Helper push cố ý không tiêu thụ đối số vị trí nào của Git
và không chặn một lần push nếu việc xả thất bại. Hãy xem lại các flag sau một
thay đổi mẫu hook của Roborev.

```bash
skillshare hooks add roborev --file roborev.yaml -g --dry-run
skillshare hooks add roborev --file roborev.yaml -g
skillshare hooks sync -g --dry-run
skillshare hooks sync -g
```

Bản xem trước hiển thị include đã tạo và các helper có thể thực thi. Skillshare thêm
một include thuộc sở hữu của nó vào một cấu hình toàn cục thông thường có thể ghi. Nếu cấu hình của bạn là một
symlink, hãy thêm các dòng include chính xác được đề xuất vào file bạn tự quản lý,
rồi sync lại. Các dòng thủ công đó vẫn thuộc sở hữu của người dùng. Một include có điều kiện giữ
các điều kiện của nó; Skillshare không bao giờ mở rộng nó.

Các hook cấu hình cùng tồn tại với các script thư mục hook hiện có. Hãy kiểm tra các
đăng ký đó và loại bỏ các bản sao Roborev trùng lặp riêng trước khi dựa vào
thiết lập này. Giai đoạn này không tự động quét hoặc nhận diện chúng. Chạy lại
`roborev init` có thể cài lại các bản sao thư mục hook; hãy kiểm tra lại sau đó.

## Xác minh

Bên trong một repository, kiểm tra đăng ký mà không thực thi hook:

```bash
skillshare hooks list -g --json | jq .git
git hook list --show-scope post-rewrite
git hook list --show-scope pre-push
skillshare hooks sync -g --dry-run
```

Mong đợi hỗ trợ hook cấu hình, một include hiện diện, cả hai tên thân thiện ở phạm vi toàn cục
và các đầu ra không đổi. Các include có điều kiện có thể chỉ kích hoạt trong các repository khớp;
sự hiện diện đơn thuần không phải bằng chứng. Git dưới 2.54 báo không hoạt động.
Bản thân sync không bao giờ thực thi hook. Các đường dẫn lệnh đã tạo tham chiếu tới thư mục helper riêng của từng
máy, và các helper phân giải Roborev khi chạy, nên một
thay đổi đường dẫn binary đơn thuần không yêu cầu tạo lại định nghĩa hook.

## Biến thể

Đặt một nhịp post-commit tùy chỉnh trong một entry riêng với một tên thân thiện như
`review.batch`, `events: [post-commit]`, và `command: "{files}/post-commit"`.
Giữ logic của nó trong helper nội tuyến; thứ tự là tên entry rồi tên thân thiện.

Dùng `-p` để phát hành các hook cấu hình cho một dự án, hoặc khai báo một thư mục gốc tuyệt đối trong
`hooks.projects` từ cấu hình toàn cục. Các worktree liên kết dùng chung cấu hình Git
chung, nên hãy khai báo một thư mục gốc cho mỗi thư mục chung. Không có script thư mục hook nào
được tạo. Dashboard chỉnh sửa liên kết Git dưới dạng YAML thô.

```bash
skillshare hooks disable roborev --sync -g
skillshare hooks enable roborev --sync -g
skillshare hooks remove roborev --sync -g
skillshare hooks restore BACKUP_ID --dry-run -g
```

Việc gỡ bỏ xóa các đầu ra và include thuộc sở hữu, giữ các include thủ công và
các cài đặt không liên quan. Restore ảnh hưởng các đầu ra gốc, không phải định nghĩa source.
Các entry Git không thể dùng `--keep-files`. Xem
[tài liệu tham khảo hook](../../reference/commands/hooks#git-hooks) về các rule va chạm và
thay thế. Nhập Git và các liên kết chế độ script bị hoãn; việc thực thi helper gốc trên
Windows chưa được xác minh.
