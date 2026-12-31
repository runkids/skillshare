---
sidebar_position: 8
description: Tài liệu tham khảo cho skillshare hub, lệnh thêm, liệt kê, gỡ bỏ và đặt mặc định các hub source đã lưu mà search truy vấn, đồng thời xây dựng một chỉ mục hub.
---

# hub

Quản lý hub skill — các hub source đã lưu phục vụ việc khám phá skill trong toàn tổ chức.

## Khi nào sử dụng

- Thiết lập danh mục skill của tổ chức để `search` truy vấn
- Chuyển đổi giữa nhiều hub (ví dụ: toàn công ty so với riêng nhóm)
- Liệt kê hoặc gỡ bỏ các hub source đã lưu

## hub add

Lưu một hub source vào cấu hình để tái sử dụng trong [`search --hub`](./search.md).

```bash
skillshare hub add <url> [options]
```

| Flag | Mô tả |
|------|-------------|
| `--label`, `-l` | Nhãn tùy chỉnh (mặc định: suy ra từ tên máy chủ của URL) |
| `--project`, `-p` | Lưu vào cấu hình dự án |
| `--global`, `-g` | Lưu vào cấu hình toàn cục |

Hub đầu tiên được thêm sẽ tự động được đặt làm mặc định. Nhãn không phân biệt chữ hoa/thường.

URL hub có thể là URL HTTP(S), đường dẫn file cục bộ, hoặc URL SSH — dạng scp (`git@host:org/repo.git`) hoặc dạng scheme (`ssh://git@host/org/repo.git`). Với source SSH, file chỉ mục được đọc từ repo qua hậu tố `//path`, mặc định là `skillshare-hub.json` ở thư mục gốc của repo. Source SSH được clone bằng SSH agent/key của bạn, hoạt động được với máy chủ riêng tư và GitHub Enterprise.

Khi một hub SSH chứa các mục có tiền tố tên miền GitHub hoặc GitHub Enterprise cùng máy chủ, Skillshare cài đặt chúng qua danh tính SSH của hub. Ví dụ, một hub được thêm dưới dạng `acme@acme.ghe.com:Org/skills.git//hubs/team.json` có thể chứa `acme.ghe.com/Org/skills/skills/reviewer`, và kết quả tìm kiếm sẽ cài đặt nó dưới dạng `acme@acme.ghe.com:Org/skills.git//skills/reviewer`. Ngoài hub SSH, mục có tiền tố tên miền vẫn có nghĩa là HTTPS. Mục `github.com` được ghim vào một nhánh, tag hoặc commit, như `github.com/Org/skills/tree/v1.2.0/skills/reviewer`, giữ nguyên URL HTTPS, vì URL SSH không thể chỉ định ref. Nếu bạn chỉ có quyền truy cập SSH, hãy cài bằng `--branch` thay thế: `skillshare install git@github.com:Org/skills.git//skills/reviewer --branch v1.2.0`.

`hub add` lưu đường dẫn tương đối thành đường dẫn tuyệt đối trong cấu hình toàn cục, để hub hoạt động từ mọi thư mục. Dashboard cũng làm vậy khi bạn thêm một hub, bắt đầu từ thư mục nơi máy chủ của nó được khởi chạy. Hub của dự án giữ nguyên đường dẫn như đã nhập.

```bash
skillshare hub add https://internal.corp/hub.json --label team
skillshare hub add ./local-hub.json                          # nhãn suy ra: "local-hub"
skillshare hub add git@ghe.corp.com:team/skills.git --label ghe
skillshare hub add git@ghe.corp.com:team/skills.git//hubs/team.json --label ghe-team
```

## hub list

Liệt kê các hub đã lưu. `*` đánh dấu hub mặc định.

```bash
skillshare hub list [options]
```

| Flag | Mô tả |
|------|-------------|
| `--project`, `-p` | Hiển thị hub của dự án |
| `--global`, `-g` | Hiển thị hub toàn cục |

```
$ skillshare hub list
  team      https://internal.corp/hub.json · default
  local     /home/user/local-hub.json

2 hubs
```

Bí danh: `hub ls`

## hub remove

Gỡ bỏ một hub đã lưu theo nhãn.

```bash
skillshare hub remove <label> [options]
```

| Flag | Mô tả |
|------|-------------|
| `--project`, `-p` | Gỡ khỏi cấu hình dự án |
| `--global`, `-g` | Gỡ khỏi cấu hình toàn cục |

Nếu hub bị gỡ là hub mặc định, mặc định sẽ bị xóa.

Bí danh: `hub rm`

## hub default

Hiển thị hoặc đặt hub mặc định được `search --hub` sử dụng (flag trơ).

```bash
skillshare hub default [label] [options]
```

| Flag | Mô tả |
|------|-------------|
| `--reset` | Xóa mặc định (trở về hub cộng đồng) |
| `--project`, `-p` | Dùng cấu hình dự án |
| `--global`, `-g` | Dùng cấu hình toàn cục |

```bash
skillshare hub default              # Hiển thị mặc định hiện tại
skillshare hub default team         # Đặt mặc định thành "team"
skillshare hub default --reset      # Xóa mặc định → hub cộng đồng
```

## hub index

Xây dựng file chỉ mục `skillshare-hub.json` từ các skill đã cài đặt. Chỉ mục được sinh ra có thể được [`search --hub`](./search.md#private-index-search) sử dụng để khám phá skill riêng tư, ngoại tuyến.

Với [`follow_source_links: true`](../targets/configuration.md#follow_source_links) trong cấu hình đang hoạt động, chỉ mục bao gồm cả các skill nằm sau liên kết source cấp một, kể cả khi dùng `--source`. Tính năng tìm kiếm tích hợp sẵn của dashboard và các ứng viên bản nháp Hub cũng dùng cùng chính sách khám phá.

### Cách dùng

```bash
skillshare hub index [options]
```

### Tùy chọn

| Flag | Mô tả |
|------|-------------|
| `--source`, `-s` | Thư mục source cần quét (mặc định: tự động phát hiện) |
| `--output`, `-o` | Đường dẫn file đầu ra (mặc định: `<source>/skillshare-hub.json`) |
| `--full` | Bao gồm siêu dữ liệu đầy đủ (flatName, type, version, v.v.) |
| `--audit` | Chạy audit bảo mật trên từng skill và bao gồm điểm rủi ro |
| `--project`, `-p` | Dùng chế độ dự án (`.skillshare/`) |
| `--global`, `-g` | Dùng chế độ toàn cục (`~/.config/skillshare`) |
| `--help`, `-h` | Hiển thị trợ giúp |

### Chế độ đầu ra

**Tối thiểu (mặc định)** — Chỉ các trường thiết yếu cho tìm kiếm và cài đặt:

```json
{
  "schemaVersion": 1,
  "generatedAt": "2026-02-12T10:00:00Z",
  "sourcePath": "/home/user/.config/skillshare/skills",
  "skills": [
    {
      "name": "my-skill",
      "description": "A useful skill",
      "source": "owner/repo/.claude/skills/my-skill",
      "tags": ["workflow"]
    }
  ]
}
```

**Đầy đủ (`--full`)** — Bao gồm siêu dữ liệu phục vụ audit và quản lý:

```json
{
  "name": "my-skill",
  "description": "A useful skill",
  "source": "github.com/owner/repo/.claude/skills/my-skill",
  "tags": ["workflow"],
  "flatName": "my-skill",
  "type": "github-subdir",
  "repoUrl": "https://github.com/owner/repo.git",
  "version": "abc1234",
  "installedAt": "2026-02-10T03:49:06Z",
  "isInRepo": false
}
```

**Audit (`--audit`)** — Thêm điểm rủi ro bảo mật từ `skillshare audit`:

```json
{
  "name": "my-skill",
  "description": "A useful skill",
  "source": "owner/repo/.claude/skills/my-skill",
  "riskScore": 0,
  "riskLabel": "clean",
  "auditedAt": "2026-02-22T10:00:00Z"
}
```

`--audit` có thể kết hợp với `--full` để bao gồm cả siêu dữ liệu và điểm rủi ro. Nhãn rủi ro: `clean` (0), `low` (1–25), `medium` (26–50), `high` (51–75), `critical` (76–100).

Các trường siêu dữ liệu dùng `omitempty` — giá trị dư thừa bị lược bỏ:
- `flatName` bị bỏ qua khi bằng `name`
- `relPath` bị bỏ qua khi bằng `source`
- `isInRepo` bị bỏ qua khi là `false`

### Ví dụ

```bash
# Xây dựng chỉ mục tối thiểu (mặc định)
skillshare hub index

# Xây dựng với siêu dữ liệu đầy đủ
skillshare hub index --full

# Xây dựng với điểm rủi ro bảo mật
skillshare hub index --audit

# Siêu dữ liệu đầy đủ + điểm rủi ro
skillshare hub index --full --audit

# Đường dẫn đầu ra tùy chỉnh
skillshare hub index -o /shared/team/skillshare-hub.json

# Thư mục source tùy chỉnh
skillshare hub index -s ~/my-skills

# Chế độ dự án
skillshare hub index -p
```

### Quy trình làm việc

Một quy trình hub riêng tư điển hình:

```
1. Cài đặt skill            → skillshare install ...
2. Xây dựng chỉ mục         → skillshare hub index
3. Chia sẻ file chỉ mục     → Commit/lưu trữ skillshare-hub.json (HTTP, file, hoặc repo Git)
4. Đồng đội tìm kiếm        → skillshare search --hub [path-url-or-ssh]
```

Khi chỉ mục nằm trong một repo riêng tư hoặc GitHub Enterprise, đồng đội có thể trỏ `--hub` trực tiếp tới nó qua SSH (`git@host:org/repo.git`) mà không cần mỗi người clone về máy trước.

Để biết thêm chi tiết, xem [Hướng dẫn chỉ mục Hub](/docs/how-to/sharing/hub-index).

## Định dạng cấu hình

Các hub đã lưu được lưu dưới khóa `hub:` trong `config.yaml`:

```yaml
hub:
  default: team
  hubs:
    - label: team
      url: https://internal.corp/hub.json
    - label: local
      url: /home/user/local-hub.json
    - label: ghe
      url: git@ghe.corp.com:team/skills.git//hubs/team.json
```

[Hub công khai](https://github.com/runkids/skillshare-hub) là mặc định tích hợp sẵn và không cần lưu. Khi không có mặc định tùy chỉnh nào được đặt, `search --hub` sẽ tự động quay về hub này. Hãy fork repo này để khởi tạo hub của tổ chức bạn.
