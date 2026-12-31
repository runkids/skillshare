---
sidebar_position: 3
description: Tài liệu tham chiếu cho skillshare link, lệnh liên kết một thư mục bên ngoài như bản sao skill dưới source skill để follow_source_links có thể liệt kê và sync nó, bao gồm liên kết bị từ chối và liên kết thủ công.
---

# link

Liên kết một thư mục, chẳng hạn bản sao skill của riêng bạn, trực tiếp dưới source skill. Với [`follow_source_links`](../targets/configuration.md#follow_source_links) bật, skillshare liệt kê và sync các skill bên trong nó.

```bash
skillshare link ~/code/dev-skills                  # Liên kết dưới dạng _dev-skills
skillshare link ~/code/dev-skills --enable         # Liên kết và bật đi theo
skillshare link ~/code/dev-skills --name _mine     # Chọn tên liên kết
skillshare link ../team --name _team -p            # Liên kết vào source dự án
skillshare link -- -checkout                       # Liên kết đường dẫn bắt đầu bằng -
```

## Khi nào nên dùng {#when-to-use}

- Tiếp tục chỉnh sửa bản sao skill ở nơi nó đã tồn tại thay vì cài đặt một bản sao
- Dùng skill từ [ổ đĩa ngoài](../targets/configuration.md#skills-on-an-external-drive)
- Tạo liên kết trên Windows mà không cần tự chọn giữa junction và symlink

```text
$ skillshare link ~/code/dev-skills --enable
✓ Linked _dev-skills → ~/code/dev-skills · symlink
✓ Set follow_source_links: true ~/.config/skillshare/config.yaml

Next
  skillshare sync  link its skills into your targets
```

## Điều gì xảy ra {#what-happens}

1. Tên liên kết mặc định là `_` cộng tên thư mục (`_dev-skills`). Nó phải là một tên duy nhất trực tiếp dưới source.
2. Thư mục được kiểm tra theo cùng cách khám phá kiểm tra liên kết được đi theo. Liên kết bị từ chối khi tên đã tồn tại, hoặc khi thư mục là source hoặc thư mục cha của nó, nằm bên trong source, chồng lấn sync target, bị thiếu, không đọc được, hoặc không phải thư mục.
3. Liên kết được tạo: symlink tuyệt đối trên macOS và Linux. Trên Windows, junction được tạo, không cần Chế độ nhà phát triển hay quyền nâng cao; symlink thư mục chỉ được thử khi junction thất bại.
4. Khi thư mục không có mục `.git`, cảnh báo sẽ cho biết điều đó: liên kết vẫn hoạt động, nhưng `skillshare update` không thể pull nó.
5. Khi `follow_source_links` tắt, cấu hình không thay đổi trừ khi bạn truyền `--enable`. Không có nó, lệnh in cùng gợi ý như `skillshare doctor`. Nếu `--enable` không thể lưu cấu hình, liên kết mới sẽ bị gỡ lại và lệnh thất bại, để không còn liên kết không được đi theo nào bị bỏ lại. Hộp kiểm **Link folder** của dashboard hoạt động theo cùng cách.

Nếu thư mục nguồn nằm trong dự án, `link -p` thêm quy tắc như `/skills/_team` vào phần được quản lý của `.skillshare/.gitignore`. Nếu không ghi được, liên kết vẫn được giữ và bạn sẽ nhận được cảnh báo.

Git vẫn theo dõi các liên kết đã commit. Sau khi kiểm tra quy tắc, chạy `git rm --cached -- .skillshare/skills/_team` từ thư mục gốc của dự án để giữ liên kết ví dụ trên máy và đưa thao tác xóa khỏi Git vào vùng chờ commit.

Git không lưu thư mục trống. Nếu nguồn chỉ chứa liên kết cục bộ, sau khi clone mỗi thành viên cần chạy `skillshare link ../team --name _team -p` với đường dẫn riêng trước khi đồng bộ.

## Tùy chọn {#options}

| Cờ | Mô tả |
|------|-------------|
| `--name <name>` | Tên liên kết trong source (mặc định: `_<folder name>`) |
| `--enable` | Cũng đặt `follow_source_links: true` |
| `--project, -p` | Dùng cấu hình cấp dự án trong thư mục hiện tại |
| `--global, -g` | Dùng cấu hình toàn cục (`~/.config/skillshare`) |
| `--` | Kết thúc tùy chọn; cho phép đường dẫn bắt đầu bằng `-` |
| `--help, -h` | Hiển thị trợ giúp |

## Không có `--enable` {#without---enable}

```text
$ skillshare link ~/code/dev-skills
✓ Linked _dev-skills → ~/code/dev-skills · symlink
! target is not a git checkout; skillshare update cannot pull it
  _dev-skills: not followed by discovery; its contents are invisible to skillshare. Set follow_source_links: true to follow it
```

Liên kết tồn tại, nhưng khám phá bỏ qua nó cho đến khi `follow_source_links: true` được đặt trong cấu hình.

## Liên kết bị từ chối {#refused-links}

Lệnh thoát khác 0 và không tạo gì:

```text
$ skillshare link ~/.claude
✗ cannot link /home/me/.claude: target overlaps sync target /home/me/.claude/skills
```

| Lý do | Nguyên nhân |
|--------|-------|
| `target is the source or a parent of it` | Đi theo nó sẽ vòng lại vào source |
| `target is inside the source` | Skill của nó đã ở trong source |
| `target overlaps sync target <path>` | Thư mục là, chứa, hoặc nằm bên trong skills target đang hoạt động |
| `target is a link chain that could not be resolved` | Đường dẫn là liên kết mà target của nó không thể phân giải |
| `target is missing` / `target is not readable` / `target is unavailable: <error>` | Thư mục không tồn tại hoặc không thể đọc |
| `target is not a directory` | Đường dẫn là một file |
| `<name> already exists` | Thứ gì đó có tên đó đã ở trong source |
| `"<name>" is not a first-level name` | `--name` chứa dấu phân cách đường dẫn hoặc là `.` / `..` |

## Liên kết thủ công {#manual-links}

`skillshare link` tạo cùng mục như liên kết bạn tự tạo (`ln -s`, hoặc `mklink /J` trên Windows); khám phá đối xử cả hai như nhau. Lệnh thêm các kiểm tra trên trước khi bất cứ thứ gì được tạo.

## Liên quan {#related}

- [unlink](./unlink.md) — Gỡ liên kết
- [Cấu hình — `follow_source_links`](../targets/configuration.md#follow_source_links) — Hành vi khám phá, bộ bảo vệ an toàn và ghi qua liên kết
- [doctor](./doctor.md) — Báo cáo trạng thái của từng liên kết source
