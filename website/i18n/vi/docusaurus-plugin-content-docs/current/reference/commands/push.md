---
sidebar_position: 1
description: Tài liệu tham chiếu cho skillshare push, lệnh commit source skill và đẩy nó lên remote git, tùy chọn hợp nhất các thay đổi từ remote trước.
---

# push

Commit và đẩy source lên remote git.

Hãy dùng [`commit`](./commit.md) thay vào đó khi bạn chỉ muốn một điểm kiểm tra cục bộ mà không đẩy.

```bash
skillshare push                  # Thông điệp tự tạo
skillshare push -m "Add pdf"     # Thông điệp tùy chỉnh
skillshare push --pull           # Hợp nhất thay đổi từ remote, đẩy, rồi sync
skillshare push --dry-run        # Xem trước
```

## Khi nào nên dùng {#when-to-use}

- Chia sẻ thay đổi skill với các máy khác của bạn qua git
- Backup skill của bạn lên một repo remote
- Sau khi chỉnh sửa skill, commit và đẩy trong một lệnh

Nếu bạn muốn lưu một điểm kiểm tra cục bộ mà chưa chia sẻ, hãy dùng [`skillshare commit`](./commit.md).

## Điều gì xảy ra {#what-happens}

```mermaid
flowchart TD
    CMD["skillshare push"]
    CHECK["1. Kiểm tra trạng thái repo"]
    STAGE["2. Đưa các thay đổi đủ điều kiện vào staging"]
    COMMIT["3. Commit"]
    PUSH["4. Đẩy lên remote"]
    CMD --> CHECK --> STAGE --> COMMIT --> PUSH
```

`.skillignore.local` và `.agentignore.local` chưa theo dõi vẫn ở cục bộ. Git vẫn bao gồm thay đổi đối với các bản sao đã theo dõi. Hãy giải quyết xung đột hợp nhất trước, ngay cả với một lần chạy thử.

Skillshare bỏ qua bộ nhớ đệm Python (`__pycache__/` và `*.pyc`) mà không cảnh báo. Commit tiếp theo ngừng theo dõi các tệp thông thường khớp với các mẫu này và giữ bản sao cục bộ. Khi pull trên máy khác, các bản sao này có thể bị xóa.

Nếu Git bỏ qua các tệp chưa được theo dõi trong thư mục kỹ năng, cảnh báo sẽ liệt kê tối đa 5 đường dẫn, kể cả khi chạy thử. Các tệp này chỉ có trên máy cục bộ. Nếu máy khác cần chúng, hãy kiểm tra `.gitignore` của kỹ năng và các quy tắc bỏ qua toàn cục của Git.

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `-m, --message <msg>` | Thông điệp commit (mặc định: "Update skills") |
| `--pull` | Hợp nhất thay đổi từ remote trước khi đẩy, rồi sync targets (xem [Đẩy và kéo cùng nhau](#push-and-pull-together)) |
| `--dry-run, -n` | Xem trước mà không thay đổi |

## Phạm vi gốc Git {#git-root-scope}

`push` hoạt động trên thư mục được chọn bởi trường cấu hình `git_root` (mặc định: source `skills`). Xem [commit — Phạm vi gốc Git](./commit.md#git-root-scope) để biết bảng phạm vi. Nếu `git_root` đã thay đổi nhưng repo git vẫn nằm trong thư mục của một phạm vi khác, `push` in một lỗi "Git root mismatch" cho biết cách sửa: đặt `git_root` trở lại phạm vi có repo hoặc, khi có thể, bắt đầu một repo mới tại phạm vi đã cấu hình. Xem [Thay đổi phạm vi sau init](/docs/reference/targets/configuration#git-root).

Nếu bạn đã di chuyển một source (skill, agent, extras, hoặc `mcp.yaml` mà `sources.mcp` nêu tên) ra khỏi repo Git này, `push` dừng trước khi đưa bất cứ thứ gì vào staging khi việc commit sẽ xóa các file của source khỏi repo. Điều này cũng áp dụng cho `--dry-run`. Khi không có gì để xóa, `push` tiếp tục và, ngoại trừ `mcp.yaml`, cảnh báo rằng nó không backup source đó. Xem [cách tiếp tục](/docs/troubleshooting/common-errors#source-moved-out-of-git).

Khi `git_root` là `extras` hoặc `root`, `push` cũng dừng lại, kể cả với `--dry-run`, nếu một ghi chú bộ nhớ hoặc file chỉ dẫn trông như chứa thông tin xác thực. Nó nêu tên file nhưng không hiện giá trị. Hãy bỏ giá trị đó và thu hồi nó. `push` cũng kiểm tra các commit chưa có trên remote, nên giá trị đã commit phải được bỏ khỏi cả những commit đó, chẳng hạn bằng `git rebase -i`. Chỉ xóa file trong một commit sau là không đủ. Các lệnh Git bạn tự chạy không được kiểm tra. Xem [Thông tin nhạy cảm](./extras.md#sensitive-information).

Tại `git_root: root`, `push` từ chối nếu bất kỳ commit chưa đẩy nào thêm hoặc sửa `config.yaml` hoặc một file dưới `config.yaml/`, ngay cả khi một commit sau xóa nó. Điều này cũng áp dụng cho `--pull` và `--dry-run`; kiểm tra chạy trước khi staging hoặc kéo, và chạy thử không thay đổi gì. Lỗi liệt kê các hash commit bị ảnh hưởng. Một commit được tính là chưa đẩy khi remote mà `push` nhắm tới (remote upstream, hoặc `origin` trước lần đẩy đầu tiên) không có ref nào chứa nó, nên lịch sử mà remote đó đã có không bao giờ bị từ chối. `push` luôn chỉ gửi nhánh hiện tại tới remote đó, bất kể `push.default` hay `remote.pushDefault`.

Hãy xóa file khỏi các commit đã liệt kê trước khi thử lại: chạy `git rebase -i <commit>` được hiển thị trong lỗi (nó bắt đầu ngay trước commit bị ảnh hưởng lâu nhất), đánh dấu các commit bị ảnh hưởng để chỉnh sửa, rồi chạy `git rm -r --cached -- config.yaml`, `git commit --amend`, và `git rebase --continue` tại mỗi lần chỉnh sửa. Skillshare không bao giờ tự viết lại lịch sử. Một commit chỉ ngừng theo dõi một `config.yaml` đã công bố trước đó vẫn có thể đẩy; thêm một commit xóa sau một lần thêm chưa đẩy không xóa nội dung trước đó khỏi lịch sử.

## Điều kiện tiên quyết {#prerequisites}

Thư mục source của bạn phải là một repo git có remote:

```bash
# Thiết lập trong lúc init (khuyến nghị):
skillshare init --remote git@github.com:you/my-skills.git

# Hoặc thêm remote vào thiết lập hiện có:
skillshare init --remote git@github.com:you/my-skills.git
```

Init tự động tạo commit ban đầu, nên `push` hoạt động ngay sau khi thiết lập.

## Ánh xạ upstream ở lần đẩy đầu tiên {#first-push-upstream-mapping}

Ở lần đẩy đầu tiên (chưa theo dõi upstream), `skillshare push` tự cấu hình upstream:

- Nếu remote đã có một nhánh mặc định (ví dụ `main` hoặc `trunk`), các thay đổi cục bộ được đẩy tới nhánh mặc định đó của remote.
- Nếu remote trống, nó đẩy tới nhánh cục bộ hiện tại của bạn.

Điều này tránh việc vô tình tạo sai nhánh remote (ví dụ cục bộ là `master` trong khi remote dùng `main`).

## Ví dụ {#examples}

```bash
# Đẩy nhanh với thông điệp tự động
skillshare push

# Thông điệp commit tùy chỉnh
skillshare push -m "Add commit-commands skill"

# Xem trước những gì sẽ được đẩy
skillshare push --dry-run
```

## Xử lý xung đột {#conflict-handling}

Khi Git báo `fetch first` hoặc `non-fast-forward`, hãy kéo các commit mới từ remote trước. Nếu thấy `[remote rejected]`, hãy xem lý do máy chủ đưa ra phía trên lỗi. Việc kéo không thể gỡ bỏ quy tắc bảo vệ nhánh hoặc giới hạn kích thước tệp.

Nếu remote có các commit mới hơn:

```bash
$ skillshare push
✗ Push failed
  Remote may have newer changes

Next
  skillshare pull  get them first
  skillshare push  then push again
```

Giải pháp:
```bash
skillshare pull    # Hợp nhất thay đổi từ remote với của bạn
skillshare push    # Đẩy thay đổi của bạn
```

`pull` hợp nhất các commit của remote với những commit bạn chưa đẩy, nên lần `push` thứ hai sẽ qua. Xem [Khi cả hai máy đều đã commit](/docs/reference/commands/pull#when-both-machines-committed) để biết điều gì xảy ra nếu cả hai phía thay đổi cùng một file.

## Đẩy và kéo cùng nhau {#push-and-pull-together}

`skillshare push --pull` thực hiện toàn bộ vòng đi-về trong một lệnh:

1. Commit các thay đổi cục bộ của bạn (nếu có)
2. Hợp nhất các commit mới của remote, cùng cách [`pull`](/docs/reference/commands/pull) làm
3. Đẩy kết quả
4. Sync targets cho những gì phạm vi gốc git chứa, giống `pull`

Nếu lần hợp nhất gặp xung đột, nó bị hoàn tác, không có gì được đẩy và targets không được sync. Thay đổi của bạn vẫn được commit cục bộ; hãy hợp nhất remote bằng tay như [`pull`](/docs/reference/commands/pull) mô tả, rồi chạy lại `skillshare push --pull`. Trong khi một lần hợp nhất bạn bắt đầu bằng tay vẫn còn xung đột chưa giải quyết, `push` và `commit` dừng lại và nêu tên các file, kể cả chạy thử. Nếu đẩy thành công nhưng sync targets thất bại, remote đã được cập nhật, nên hãy chạy lệnh `skillshare sync ... --global` mà nó in ra để thử lại (một lệnh cho mỗi tài nguyên đã sync, khớp với `git_root` của bạn).

Tại `git_root: root`, nếu lần hợp nhất mang vào một `config.yaml` mà remote theo dõi, `push --pull` giữ bản sao của máy này và xóa `config.yaml` khỏi remote trong cùng lần đẩy.

`--pull` không bao giờ rebase và không bao giờ force-push.

## Quy trình làm việc {#workflow}

Quy trình điển hình để chia sẻ skill:

```bash
# 1. Thay đổi skill
# 2. Đẩy lên remote
skillshare push -m "Update my-skill"

# Trên một máy khác:
skillshare pull    # Lấy thay đổi và sync
```

## Xem thêm {#see-also}

- [commit](/docs/reference/commands/commit) — Commit cục bộ mà không đẩy
- [pull](/docs/reference/commands/pull) — Kéo từ remote
- [sync](/docs/reference/commands/sync) — Sync tới các target cục bộ
- [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync) — Thiết lập đầy đủ
