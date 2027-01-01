---
sidebar_position: 8
description: Cách manifest skill trong .skillshare/config.yaml hoặc .metadata.json toàn cục giúp skillshare install tái tạo một bộ sưu tập skill, cùng các trường của từng mục, trường hợp sử dụng và cấu hình extras.
---

# Manifest skill khai báo

Định nghĩa bộ sưu tập skill của bạn dưới dạng code — cài đặt, chia sẻ và tái tạo thiết lập từ một file manifest duy nhất.

:::tip Khi nào điều này quan trọng?
Dùng manifest khai báo khi bạn muốn thiết lập skill tái tạo được trên nhiều máy, đưa thành viên mới vào nhóm bằng một lệnh duy nhất, hoặc khởi tạo dự án mã nguồn mở.
:::

## Manifest skill là gì?

Manifest skill là một **khai báo mang theo được** về bộ sưu tập skill của bạn. Thay vì cài từng skill một cách thủ công, bạn liệt kê chúng trong một file manifest rồi chạy `skillshare install` để dựng mọi thứ lên.

Vị trí manifest tùy thuộc vào chế độ:

| Chế độ | Vị trí manifest | Commit được không? |
|------|------------------|-------------------|
| **Dự án** | `.skillshare/config.yaml` (mục `skills:`) | Có — commit để chia sẻ với nhóm |
| **Toàn cục** | `~/.config/skillshare/skills/.metadata.json` | Không — trạng thái máy cá nhân |

### Manifest ở chế độ dự án

Ở chế độ dự án, `skills:` nằm trong `config.yaml` cùng với `targets:`:

```yaml
# .skillshare/config.yaml
targets:
  - claude
  - cursor

skills:
  - name: react-best-practices
    source: anthropics/skills/skills/react-best-practices
    group: frontend
  - name: _team-skills
    source: my-org/shared-skills
    tracked: true
  - name: commit
    source: anthropics/skills/skills/commit
```

File này được commit vào git — đồng đội clone repo và chạy `skillshare install -p` để cài mọi skill đã liệt kê.

Manifest ghi lại *cài gì*. Commit chính xác mà mỗi skill phân giải tới được ghi ngay cạnh đó trong `.skillshare/skills.lock.json`, file này được ghi tự động và cũng nên được commit. Với cả hai file, `skillshare install -p` cho mọi đồng đội cùng một commit ngay cả sau khi upstream đã đi tiếp. Xem [Lockfile](./project-skills.md#lockfile).

### Manifest ở chế độ toàn cục

Ở chế độ toàn cục, bản ghi skill được lưu trong `.metadata.json` (kho metadata tập trung). File này còn chứa dữ liệu theo dõi lúc chạy (hash, dấu thời gian) và được quản lý tự động. Agent có `.metadata.json` riêng trong source agent, và `skillshare install` đọc cả hai.

## Cách hoạt động

### Cài đặt từ manifest

Chạy `skillshare install` **không kèm đối số** sẽ đọc manifest và cài mọi skill đã liệt kê:

```bash
# Chế độ toàn cục — cài mọi skill từ ~/.config/skillshare/skills/.metadata.json
skillshare install

# Chế độ dự án — cài mọi skill từ mục skills: trong .skillshare/config.yaml
skillshare install -p

# Xem trước mà không cài đặt
skillshare install --dry-run
```

Skill đã tồn tại sẽ tự động được bỏ qua. Ở chế độ dự án, skill có commit đã cài khác với lockfile sẽ được đưa về commit đã khóa thay vào đó. Skill bạn đã thay đổi và thư mục không có bản ghi cài đặt, chẳng hạn skill bạn tự viết, sẽ được để yên: xem [Lockfile](./project-skills.md#lockfile).

### Đối soát tự động

Manifest luôn sync với bộ sưu tập skill thực tế của bạn:

- **`skillshare install <source>`** — tự động thêm skill đã cài vào manifest
- **`skillshare uninstall <name>...`** — tự động gỡ mục khỏi manifest
- **`skillshare move <name>... <folder>`** — cập nhật `group` của mục (chế độ dự án) hoặc di chuyển bản ghi `.metadata.json` của nó (chế độ toàn cục)

Ở chế độ dự án, `config.yaml` và `skills.lock.json` được cập nhật. Ở chế độ toàn cục, `.metadata.json` được cập nhật. Bạn không bao giờ cần sửa manifest thủ công (dù bạn có thể).

Khai báo được theo dõi ở chế độ toàn cục và các chấp nhận audit của chúng vẫn còn khi checkout bị thiếu, kể cả sau khi bạn tự tay xóa một checkout. Để restore các checkout bị thiếu, hãy chạy `skillshare install` khi source của chúng truy cập được và đích của chúng còn trống; hãy di chuyển thư mục đang chiếm chỗ trước, trừ khi nó chứa [các file của repo mà không có `.git`](/docs/understand/tracked-repositories#files-without-git). Nếu bạn dùng `unlink` để giải phóng một đích, nó cũng quên bản ghi được theo dõi toàn cục tương ứng.

Để bỏ một khai báo toàn cục thay vào đó, hãy chạy `skillshare uninstall _team-skills -g` (hoặc đường dẫn đầy đủ đã ghi của nó, chẳng hạn `devops/_team-skills`). Không cần checkout hay source truy cập được. Khi nó vẫn là khai báo được theo dõi mà không có checkout, việc gỡ bỏ chỉ sửa bản ghi và các chấp nhận audit của nó: thư mục thường hoặc liên kết tới nơi không phải checkout tại đường dẫn đó vẫn nguyên vẹn, `.gitignore` không đổi, và không có gì vào trash, nên `trash restore` không thể hoàn tác. Hãy dùng tên chuẩn có `_` cho đường dẫn đang bị chiếm; dạng rút gọn có thể chọn một skill hoặc thư mục hiện có.

Một lần `install` hoặc đối soát sau đó đi qua một liên kết được đi theo tới nơi không phải checkout tại đường dẫn đó sẽ chuẩn hóa mục thành bản ghi thông thường (`Tracked=false`). Khi đó gỡ cài đặt thông thường được áp dụng và di chuyển vật đang chiếm chỗ vào trash. Thư mục thường, đường dẫn vắng mặt hoặc liên kết không được đi theo hay không khả dụng không được chuẩn hóa theo cách này.

Ở chế độ dự án, một khai báo trong cấu hình không có bản ghi cài đặt cục bộ vẫn còn đó cho `skillshare install -p` trên bản clone mới. `skillshare uninstall <name> -p` [gỡ bỏ nó](../reference/commands/uninstall.md#skills-without-a-folder).

## Các trường của mục skill

Mỗi mục trong danh sách `skills:` có các trường sau:

| Trường | Bắt buộc | Mô tả |
|-------|----------|-------------|
| `name` | Có | Tên skill (tên thư mục trong source) |
| `source` | Có | Source cài đặt (dạng rút gọn GitHub, URL HTTPS, URL SSH) |
| `tracked` | Không | `true` cho tracked repo (giữ nguyên `.git`) |
| `group` | Không | Đường dẫn thư mục con (ví dụ: `frontend` hoặc `frontend/vue`). Tương ứng với `--into` khi cài đặt. |

## Trường hợp sử dụng

### Thiết lập cá nhân

Duy trì bộ sưu tập skill cá nhân của bạn trên nhiều máy:

```bash
# Trên máy A — skill đã được cài và theo dõi trong registry
skillshare push   # backup cấu hình + registry lên git

# Trên máy B — máy mới
skillshare pull   # restore cấu hình + registry từ git
skillshare install  # cài mọi skill từ manifest
skillshare sync   # phân phối tới mọi target
```

### Đưa thành viên mới vào nhóm

Thành viên mới có cùng ngữ cảnh AI chỉ bằng một lệnh:

```bash
# Mục skills: trong .skillshare/config.yaml đã được commit vào repo
git clone <project-repo>
cd <project-repo>
skillshare install -p   # cài mọi skill đã khai báo
skillshare sync -p      # liên kết tới các target của dự án
```

### Khởi tạo mã nguồn mở

Người duy trì dự án khai báo các skill khuyến nghị trong `config.yaml`:

```yaml
# .skillshare/config.yaml
targets:
  - claude
  - cursor

skills:
  - name: react-best-practices
    source: anthropics/skills/skills/react-best-practices
    group: frontend
  - name: commit
    source: anthropics/skills/skills/commit
```

:::info Trường group và `--into`
Khi bạn cài bằng `--into`, group được ghi lại tự động:

```bash
skillshare install anthropics/skills/skills/pdf --into frontend -p
# config.yaml sẽ chứa: name: pdf, group: frontend
```

Chạy `skillshare install -p` (không đối số) sẽ tái tạo cùng cấu trúc thư mục từ manifest.
:::

Người đóng góp clone và chạy `skillshare install -p` để có ngay ngữ cảnh AI riêng cho dự án.

## Tóm tắt quy trình

```
Chế độ dự án:
1. Cài skill như bình thường      →  mục skills: trong config.yaml tự cập nhật
2. Commit config.yaml và skills.lock.json qua git  →  cùng skill, cùng commit cho cả nhóm
3. Chạy `skillshare install -p`  →  tái tạo trên bản clone
4. Chạy `skillshare sync`        →  phân phối tới mọi target

Chế độ toàn cục:
1. Cài skill như bình thường      →  .metadata.json tự cập nhật
2. Push/pull cấu hình qua git     →  mang theo được giữa các máy
3. Chạy `skillshare install`     →  tái tạo trên máy mới
4. Chạy `skillshare sync`        →  phân phối tới mọi target
```

## Cấu hình extras

Ngoài skill, `config.yaml` có thể khai báo **extras** — tài nguyên không phải skill (rules, lệnh, prompt) được sync tới các thư mục riêng. Extras được cấu hình trong mục `extras:` của `config.yaml` (cả toàn cục lẫn dự án):

```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
```

Xem [sync extras](/docs/reference/commands/sync#sync-extras) để biết chi tiết.

## Liên quan

- [Lệnh install](/docs/reference/commands/install) — `skillshare install` có và không có đối số
- [Push/Pull](/docs/reference/commands/push) — backup và restore cấu hình qua git
- [Skill cấp dự án](./project-skills.md) — manifest cấp dự án
