---
sidebar_position: 2
description: Tài liệu tham chiếu cho skillshare pull, lệnh kéo source skill từ remote git của nó rồi sync tới mọi target.
---

# pull

Kéo từ remote git và sync tới mọi target.

```bash
skillshare pull              # Kéo và sync
skillshare pull --dry-run    # Xem trước
skillshare pull --force      # Thay thế cục bộ bằng remote ở lần kéo đầu tiên
```

## Khi nào nên dùng {#when-to-use}

- Sync skill từ một máy khác đã đẩy thay đổi
- Lấy các skill mới nhất sau khi người khác đẩy cập nhật
- Bắt đầu làm việc trên một máy mới sau `init --remote`

## Điều gì xảy ra {#what-happens}

```mermaid
flowchart TD
    CMD["skillshare pull"]
    CHECK["1. Kiểm tra trạng thái repo"]
    PULL["2. Kéo từ remote"]
    SYNC["3. Sync tới mọi target"]
    CMD --> CHECK --> PULL --> SYNC
```

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--dry-run, -n` | Xem trước mà không thay đổi |
| `--force, -f` | Khi xung đột ở lần kéo đầu tiên, thay thế skill cục bộ bằng remote |

## Phạm vi gốc Git {#git-root-scope}

`pull` hoạt động trên thư mục được chọn bởi trường cấu hình `git_root` (mặc định: source `skills`). Xem [commit — Phạm vi gốc Git](./commit.md#git-root-scope) để biết bảng phạm vi. Nếu `git_root` đã thay đổi nhưng repo git vẫn nằm trong thư mục của một phạm vi khác, `pull` in một lỗi "Git root mismatch" cho biết cách sửa: đặt `git_root` trở lại phạm vi có repo hoặc, khi có thể, bắt đầu một repo mới tại phạm vi đã cấu hình. Xem [Thay đổi phạm vi sau init](/docs/reference/targets/configuration#git-root).

Sau khi kéo, `pull` sync những gì phạm vi chứa: `skills` chạy `sync`, `agents` chạy `sync agents`, `extras` chạy `sync extras`, và `root` chạy cả ba.

Plugin, MCP server và hook là cài đặt trong `config.yaml`, mà không phạm vi nào theo dõi, nên `pull` không mang chúng tới cũng không áp dụng chúng. Xem [Sync giữa các máy — Plugin, MCP và Hook](/docs/how-to/sharing/cross-machine-sync#plugins-mcp-hooks).

## Điều kiện tiên quyết {#prerequisites}

Thư mục source của bạn phải là một repo git có remote:

```bash
# Kiểm tra đã sẵn sàng chưa:
skillshare status
# Hiển thị: Git: initialized with remote
```

## Cảnh báo thay đổi cục bộ {#local-changes-warning}

Nếu bạn có thay đổi chưa commit, `pull` sẽ thất bại:

```bash
$ skillshare pull
✗ Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash -u
```

Giải pháp:
```bash
# Cách 1: Commit cục bộ trước, không đẩy
skillshare commit -m "Local changes"
skillshare pull

# Cách 2: Đẩy thay đổi của bạn trước
skillshare push
skillshare pull

# Cách 3: Cất (stash) thay đổi của bạn
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

## Khi cả hai máy đều đã commit {#when-both-machines-committed}

Nếu máy này có các commit mà remote thiếu và remote có các commit mà máy này thiếu, `pull` hợp nhất hai lịch sử thành một commit hợp nhất, rồi sync. Hãy đẩy sau đó để chia sẻ lần hợp nhất.

Cả hai máy đều viết lại `.metadata.json` mỗi khi chúng cài đặt hoặc cập nhật một skill, nên nó thường xung đột. `pull` tự giải quyết các xung đột đó: mục của mỗi skill được hợp nhất riêng, và khi cả hai máy thay đổi cùng một mục, mục có `installed_at` muộn hơn thắng. Các phát hiện audit bạn đã chấp nhận và lựa chọn target thực hiện trên máy nào cũng được giữ, và một chấp nhận bạn đã rút lại trên máy nào vẫn giữ nguyên đã rút lại, trừ khi máy kia đã di chuyển skill trong lúc đó; khi cả hai máy thay đổi targets của cùng một skill, lựa chọn của remote thắng.

Ngay lần kéo đầu tiên, skillshare hợp nhất `.metadata.json` theo từng mục và gộp các quy tắc mà hai máy thêm vào khối do skillshare quản lý trong `.gitignore`. Quy tắc đã xóa trên một trong hai máy sẽ không được khôi phục. Xung đột ngoài khối vẫn cần xử lý thủ công.

Các xung đột khác sẽ dừng lần kéo, hoàn tác việc hợp nhất và liệt kê các tệp liên quan.

```bash
$ skillshare pull
✗ git pull failed
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

Repo được để nguyên như trước khi kéo. Để tự giải quyết xung đột:

```bash
cd ~/.config/skillshare/skills
git pull --no-rebase             # làm lại lần hợp nhất và giữ các xung đột
# chỉnh sửa các file xung đột, rồi
git add . && git commit --no-edit
skillshare push
skillshare sync
```

Một lần hợp nhất bạn làm bằng tay cũng phải giải quyết `.metadata.json`, nên nó được nêu tên khi xung đột. Trong khi nó không đọc được, ví dụ vì các dấu xung đột đã bị commit, `install`, `update`, `check` và `uninstall` dừng lại và nêu tên file thay vì thay thế các bản ghi của nó.

## Lần kéo đầu tiên khi đã có skill {#first-pull-with-existing-skills}

Ở lần kéo đầu tiên (chưa có upstream), nếu repo cục bộ đã chứa nội dung (bất kỳ thư mục nào, hoặc bất kỳ file đã theo dõi hay không bị bỏ qua nào ngoài `.gitignore`),
`pull` thử một lần **hợp nhất** để kết hợp cả hai phía. Nếu hợp nhất thành công, cả nội dung cục bộ và remote đều được giữ. Chỉ một repo không có gì khác mới bị đặt lại theo nhánh remote.

Tại `git_root: root`, `config.yaml` là riêng của từng máy. Nếu repo remote theo dõi `config.yaml`, một lần kéo đầu tiên từ chối kèm lỗi để cấu hình cục bộ không bao giờ bị ghi đè. Hãy ngừng theo dõi `config.yaml` trên remote trước (qua `skillshare push` trên máy theo dõi nó) trước khi kéo. Các lần kéo sau giữ `config.yaml` của máy này và cảnh báo thay vào đó; hãy chạy `skillshare push` để xóa nó khỏi remote.

Nếu có **xung đột hợp nhất**, `pull` thất bại với mã thoát khác 0:

```bash
$ skillshare pull
✗ Pull failed
  Resolve manually: cd ~/.config/skillshare/skills && git merge --allow-unrelated-histories <remote branch>
  Or force-pull: skillshare pull --force  (replaces local with remote)
```

Các cách giải quyết:

```bash
# Giải quyết xung đột bằng tay, rồi đẩy
cd ~/.config/skillshare/skills
git add . && git commit
skillshare push

# Hoặc loại bỏ cục bộ và lấy remote
skillshare pull --force
```

## Ví dụ {#examples}

```bash
# Kéo tiêu chuẩn (phổ biến nhất)
skillshare pull

# Xem trước điều sẽ xảy ra
skillshare pull --dry-run

# Thay thế cục bộ bằng remote khi xung đột lần kéo đầu tiên
skillshare pull --force
```

## Quy trình làm việc {#workflow}

Quy trình điển hình trên một máy phụ:

```bash
# Đầu ngày: lấy các skill mới nhất
skillshare pull

# ... làm việc với các công cụ AI ...

# Cuối ngày: chia sẻ mọi skill mới
skillshare collect claude    # Nếu bạn đã tạo skill mới
skillshare push -m "Add new skill"
```

## Xem thêm {#see-also}

- [commit](/docs/reference/commands/commit) — Commit cục bộ mà không đẩy
- [push](/docs/reference/commands/push) — Đẩy lên remote
- [sync](/docs/reference/commands/sync) — Sync thủ công mà không kéo
- [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync) — Thiết lập đầy đủ
