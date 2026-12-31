---
sidebar_position: 1
description: Tài liệu tham chiếu cho skillshare commit, lệnh tạo một git commit cục bộ cho source skill mà không đẩy, bao gồm tùy chọn thông điệp và chạy thử (dry-run) cùng phạm vi gốc git.
---

# commit

Tạo một git commit cục bộ cho source skill mà không đẩy (push).

```bash
skillshare commit                         # Commit với thông điệp mặc định
skillshare commit -m "Update skill"       # Thông điệp tùy chỉnh
skillshare commit --dry-run               # Xem trước
```

## Khi nào nên dùng {#when-to-use}

- Lưu một điểm kiểm tra cục bộ trước khi thử nghiệm sửa skill
- Commit thay đổi trên một máy hoặc source repo không có remote được cấu hình
- Giữ lịch sử cục bộ tách biệt khỏi việc chia sẻ thay đổi giữa các máy

Dùng [`push`](./push.md) khi bạn muốn commit **và** đẩy lên một remote git.

## Điều gì xảy ra {#what-happens}

```mermaid
flowchart TD
    CMD["skillshare commit"]
    CHECK["1. Kiểm tra trạng thái repo"]
    STAGE["2. Stage các thay đổi đủ điều kiện"]
    COMMIT["3. Commit"]
    CMD --> CHECK --> STAGE --> COMMIT
```

`.skillignore.local` và `.agentignore.local` chưa được theo dõi vẫn ở cục bộ. Git vẫn bao gồm thay đổi đối với các bản sao đã được theo dõi. Hãy giải quyết xung đột hợp nhất trước, ngay cả đối với chạy thử.

Skillshare bỏ qua bộ nhớ đệm Python (`__pycache__/` và `*.pyc`) mà không cảnh báo. Commit tiếp theo ngừng theo dõi các tệp thông thường khớp với các mẫu này và giữ bản sao cục bộ. Khi pull trên máy khác, các bản sao này có thể bị xóa.

Nếu Git bỏ qua các tệp chưa được theo dõi trong thư mục kỹ năng, cảnh báo sẽ liệt kê tối đa 5 đường dẫn, kể cả khi chạy thử. Các tệp này chỉ có trên máy cục bộ. Nếu máy khác cần chúng, hãy kiểm tra `.gitignore` của kỹ năng và các quy tắc bỏ qua toàn cục của Git.

`commit` stage các thay đổi đủ điều kiện trong repo Git đã cấu hình, ngoại trừ [thư mục còn sót lại](./doctor.md#environment) từ một lần ghi bị gián đoạn, và tạo một git commit. Nó không yêu cầu remote và không bao giờ chạy `git push`. Trong khi một lần hợp nhất có xung đột chưa giải quyết, `commit` dừng lại và nêu tên các file; hãy hoàn tất việc hợp nhất bằng `git add` và `git commit` trước.

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `-m, --message <msg>` | Thông điệp commit (mặc định: "Update skills") |
| `--dry-run, -n` | Xem trước mà không thực hiện thay đổi |

## Phạm vi gốc Git {#git-root-scope}

`commit` hoạt động trên thư mục được chọn bởi trường config `git_root` (mặc định: source `skills`). Dùng `skillshare init --git-root <scope>` để thay đổi thư mục nào được quản lý phiên bản. Các phạm vi hợp lệ:

| Phạm vi | Thư mục |
|-------|-----------|
| `skills` (mặc định) | Source skill (`~/.config/skillshare/skills/`) |
| `agents` | Source agent (`~/.config/skillshare/agents/`) |
| `extras` | Source extras (`~/.config/skillshare/extras/`) |
| `root` | Gốc config (`~/.config/skillshare/`) — quản lý phiên bản skill + agent + extras trong một repo |

Nếu `git_root` đã thay đổi nhưng repo git vẫn nằm trong thư mục của phạm vi khác, `commit` in lỗi "Git root mismatch" cho biết cách khắc phục: đặt `git_root` trở lại phạm vi có repo hoặc, khi có thể, bắt đầu một repo mới tại phạm vi đã cấu hình. Xem [Thay đổi phạm vi sau init](/docs/reference/targets/configuration#git-root).

Nếu bạn đã di chuyển một source (skill, agent, extras, hoặc `mcp.yaml` mà `sources.mcp` nêu tên) ra khỏi repo Git này, `commit` dừng lại trước khi stage bất cứ thứ gì khi việc commit sẽ xóa các file của source khỏi repo. Điều này cũng áp dụng cho `--dry-run`. Xem [cách tiếp tục](/docs/troubleshooting/common-errors#source-moved-out-of-git).

Khi `git_root` là `extras` hoặc `root`, `commit` cũng dừng lại, kể cả với `--dry-run`, nếu một ghi chú bộ nhớ hoặc file chỉ dẫn trông như chứa thông tin xác thực. Nó nêu tên file nhưng không hiện giá trị. Hãy bỏ giá trị đó và thu hồi nó. Các lệnh Git bạn tự chạy không được kiểm tra. Xem [Thông tin nhạy cảm](./extras.md#sensitive-information).

## Điều kiện tiên quyết {#prerequisites}

Thư mục source skill của bạn phải là một repo git:

```bash
skillshare init
```

Nếu source không phải repo git, `commit` in gợi ý thiết lập và thoát mà không thay đổi file.

## Ví dụ {#examples}

```bash
# Commit với thông điệp mặc định
skillshare commit

# Commit với thông điệp tùy chỉnh
skillshare commit -m "Update review skill"

# Xem trước các file đã stage và thông điệp mà không commit
skillshare commit --dry-run
```

## Xem thêm {#see-also}

- [push](./push.md) — Commit và đẩy lên một remote git
- [pull](./pull.md) — Kéo từ remote và sync tới các target
- [status](./status.md) — Kiểm tra trạng thái git và sync
