---
sidebar_position: 3
description: Tài liệu tham chiếu cho skillshare upgrade, lệnh nâng cấp binary CLI skillshare, skill skillshare tích hợp sẵn, hoặc cả hai.
---

# upgrade

Nâng cấp binary CLI skillshare và/hoặc skill skillshare tích hợp sẵn.

```bash
skillshare upgrade              # Nâng cấp cả CLI và skill
skillshare upgrade --cli        # Chỉ CLI
skillshare upgrade --skill      # Chỉ skill
```

## Khi nào nên dùng {#when-to-use}

- Có phiên bản mới của CLI skillshare
- Skill skillshare tích hợp sẵn cần cập nhật
- Sau khi `doctor` báo có bản cập nhật

```text
skillshare upgrade --skill --dry-run
  Skill     v0.21.12 → v0.21.13 · would download

Dry run — nothing was written
```

## Điều gì xảy ra {#what-happens}

```mermaid
flowchart TD
    TITLE["skillshare upgrade"]
    CLI["1. Nâng cấp binary CLI"]
    SKILL["2. Nâng cấp skill tích hợp sẵn"]
    TITLE --> CLI --> SKILL
```

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--cli` | Chỉ nâng cấp CLI |
| `--skill` | Chỉ nâng cấp skill (hỏi xác nhận nếu chưa cài đặt) |
| `--force, -f` | Bỏ qua các câu hỏi xác nhận |
| `--dry-run, -n` | Xem trước mà không thay đổi gì |
| `--help, -h` | Hiển thị trợ giúp |

## Người dùng Homebrew {#homebrew-users}

Nếu bạn cài đặt qua Homebrew, `skillshare upgrade` sẽ tự động chuyển việc này cho `brew upgrade`:

```bash
skillshare upgrade
# → brew update && brew upgrade skillshare
```

Bạn cũng có thể dùng Homebrew trực tiếp:

```bash
brew upgrade skillshare
```

## Người dùng Nix {#nix-users}

Nếu bạn cài đặt bằng Nix, `skillshare upgrade` sẽ không động đến CLI, vì việc thay thế một file trong Nix store sẽ làm hỏng store. Thay vào đó, khi có phiên bản mới hơn, lệnh sẽ cho bạn biết cách lấy phiên bản đó. Với `nix profile add`, đó là:

```bash
nix profile upgrade skillshare
```

Khi một cấu hình NixOS, Home Manager hoặc overlay cung cấp skillshare, hãy cập nhật skillshare trong cấu hình đó (với một flake input, dùng `nix flake update skillshare`) rồi rebuild. Nút nâng cấp trên dashboard cũng hiển thị lời khuyên tương tự.

`skillshare upgrade --skill` vẫn cập nhật skill tích hợp sẵn.

## Người dùng PyPI {#pypi-users}

Nếu bạn cài đặt gói `skillshare-cli` bằng uv, pipx, pip hoặc pixi, `skillshare upgrade` sẽ không động đến CLI, vì trình cài đặt lưu lại phiên bản đã cài và việc thay thế binary sẽ khiến bản ghi đó không còn đúng. Khi PyPI có phiên bản mới hơn, lệnh sẽ hiển thị lệnh dành cho trình cài đặt của bạn thay vào đó:

```bash
uv tool upgrade skillshare-cli                # uv tool install
pipx upgrade skillshare-cli                   # pipx
pip install --upgrade skillshare-cli          # pip
uv pip install --upgrade skillshare-cli       # uv pip, trong một uv venv không có pip
uvx --from skillshare-cli@latest skillshare   # uvx
pixi upgrade skillshare-cli                   # pixi add --pypi, trong một dự án pixi
```

Lệnh so sánh với PyPI thay vì GitHub, nên không bao giờ gợi ý một bản phát hành mà trình cài đặt của bạn chưa thể tải về.

Nút nâng cấp trên dashboard cũng hiển thị lời khuyên tương tự, và `skillshare upgrade --skill` vẫn cập nhật skill tích hợp sẵn.

Trên Windows, uv và pipx đặt một bản sao của `skillshare.exe` trên PATH của bạn, mà skillshare không thể phân biệt với bản cài đặt thủ công, nên `skillshare upgrade` sẽ cập nhật trực tiếp bản sao đó. Thay vào đó, hãy chạy lệnh nâng cấp của trình cài đặt để bản ghi của nó luôn cập nhật.

## Người dùng pixi {#pixi-users}

Gói conda `skillshare` đến từ kênh thử nghiệm [`github-releases`](https://prefix.dev/channels/github-releases/packages/skillshare) của prefix.dev, kênh này đóng gói lại các binary từ bản phát hành trên GitHub và có thể không có mọi bản phát hành. Nếu pixi đã cài đặt nó, `skillshare upgrade` sẽ không động đến CLI, vì pixi lưu lại phiên bản đã cài, và sẽ hiển thị lệnh của pixi thay vào đó:

```bash
pixi global update skillshare   # pixi global install; dùng tên môi trường của bạn nếu bạn đã chọn một tên
pixi upgrade skillshare         # pixi add, trong một dự án pixi
```

Lệnh so sánh với các bản phát hành trên GitHub, mà kênh này tiếp nhận một thời gian sau khi chúng được công bố, nên pixi có thể không thấy phiên bản mới nhất ngay lập tức. Nút nâng cấp trên dashboard cũng hiển thị lời khuyên tương tự, và `skillshare upgrade --skill` vẫn cập nhật skill tích hợp sẵn.

## Ví dụ {#examples}

```bash
# Nâng cấp tiêu chuẩn (cả CLI và skill)
skillshare upgrade

# Xem trước những gì sẽ được nâng cấp
skillshare upgrade --dry-run

# Ép nâng cấp mà không hỏi
skillshare upgrade --force

# Chỉ nâng cấp binary CLI
skillshare upgrade --cli

# Chỉ nâng cấp skill skillshare
skillshare upgrade --skill
```

## Sau khi nâng cấp {#after-upgrading}

Nếu bạn đã nâng cấp skill, hãy chạy `skillshare sync` để phân phối nó:

```bash
skillshare upgrade --skill
skillshare sync  # Phân phối tới mọi target
```

## Những gì được nâng cấp {#what-gets-upgraded}

### Binary CLI {#cli-binary}

Chính file thực thi `skillshare`. Được tải xuống từ các bản phát hành trên GitHub.

File lưu trữ được kiểm chứng với `checksums.txt` của bản phát hành trước khi binary đang chạy của bạn bị
thay thế, nên một bản tải xuống bị hỏng hoặc không khớp sẽ dừng việc nâng cấp thay vì tự cài đặt.
Binary hiện tại không bị động đến, và lỗi sẽ nêu rõ điểm không khớp.

Trong terminal, quá trình tải xuống hiển thị lượng dữ liệu đã nhận, nên một kết nối chậm sẽ không
trông như bị treo. Các asset Web UI bên dưới cũng hiển thị tương tự.

```
Downloading v0.21.4...  3.2 MB / 9.1 MB
```

Script cài đặt giờ mặc định dùng `~/.local/bin`, nơi các bản cập nhật thông thường không cần `sudo`. Các bản cài đặt hiện có giữ nguyên vị trí hiện tại của chúng.

Nếu binary nằm trong một thư mục được bảo vệ (ví dụ: `/usr/local/bin`), skillshare sẽ yêu cầu `sudo` chỉ để thay thế binary — không cần tiền tố thủ công. Skill tích hợp sẵn, asset UI và nhật ký vẫn được ghi dưới quyền của bạn, nên đừng chạy toàn bộ quá trình nâng cấp bằng `sudo`: việc đó để lại các file thuộc sở hữu của root trong source skill của bạn, và một lần `git pull` sau đó sẽ thất bại với `Permission denied`.

Nếu một lần nâng cấp trước đó đã để lại các file như vậy, việc cập nhật skill tích hợp sẵn sẽ thất bại với `permission denied`, và lỗi sẽ hiển thị lệnh trả lại source skill cho bạn, ví dụ:

```bash
sudo chown -R "$(id -un)" ~/.config/skillshare/skills
```

Khi không có terminal để hỏi mật khẩu (nút **Cập nhật ngay** trên dashboard, CI), quá trình nâng cấp sẽ dừng ngay và yêu cầu bạn chạy `skillshare upgrade` trong terminal thay vì chờ nhập liệu. Thông tin xác thực `sudo` đã lưu trong bộ nhớ đệm và các thiết lập `NOPASSWD` vẫn nâng cấp mà không cần hỏi.

### Asset Web UI {#web-ui-assets}

Sau khi nâng cấp, skillshare tải trước các asset frontend Web UI cho phiên bản mới. Chúng được lưu trong bộ nhớ đệm tại `~/.cache/skillshare/ui/<version>/` và được phục vụ khi bạn chạy `skillshare ui`.

Việc tải trước giữ cả asset của phiên bản mới và asset của phiên bản CLI trước khi nâng cấp, nên một máy chủ UI đang chạy vẫn có thể tải các file của nó. Các phiên bản đã lưu trong bộ nhớ đệm khác sẽ bị xóa. Hãy khởi động lại ứng dụng hoặc máy chủ UI giữa các lần nâng cấp: một lần nâng cấp thứ hai mà không khởi động lại có thể xóa asset của máy chủ cũ nhất.

Nếu việc tải trước thất bại (ví dụ: sự cố mạng), asset sẽ được tải xuống vào lần khởi chạy `skillshare ui` tiếp theo thay vào đó.

### Skill skillshare {#skillshare-skill}

Skill `skillshare` tích hợp sẵn, bổ sung lệnh `/skillshare` cho các CLI AI. Nằm tại:
```
~/.config/skillshare/skills/skillshare/SKILL.md
```

Nếu bạn di chuyển nó vào một thư mục, ví dụ từ dashboard, `upgrade --skill`, `status`, `doctor` và dashboard sẽ tìm thấy nó ở đó, và `upgrade --skill` sẽ cập nhật nó tại chỗ.

#### Giữ nó cục bộ trên từng máy {#local-only}

Khi nhiều máy chia sẻ source skill của bạn qua Git, việc cập nhật skill tích hợp sẵn sẽ thay đổi các file được theo dõi: thư mục skill và mục của nó trong `.metadata.json`. Một máy chỉ pull, hoặc một nhánh chỉ chấp nhận pull request, khi đó sẽ có các thay đổi cục bộ phải xử lý. Để thay vào đó cấp cho mỗi máy bản sao riêng, hãy đưa skill ra khỏi repo một lần, trên một máy:

1. Thêm thư mục skill vào `.gitignore`: `skills/skillshare/` khi repo là toàn bộ thư mục cấu hình (`git_root: root`), hoặc `skillshare/` khi đó là thư mục skills.
2. Ngừng theo dõi nó, ví dụ `git rm -r --cached skills/skillshare`. Các file vẫn còn trên đĩa.
3. Chạy `skillshare upgrade --skill --force`. Vì Git giờ bỏ qua skill, việc này sẽ xóa mục của nó khỏi `.metadata.json`.

Hãy commit các thay đổi này và đưa chúng lên nhánh dùng chung. Sau khi pull chúng, chạy `skillshare upgrade --skill` một lần trên mỗi máy còn lại và xác nhận việc cài đặt; một script cần `--force`, vì khi không có terminal, câu trả lời là không. Từ đó trở đi, `skillshare upgrade` và nút cập nhật trong dashboard hoặc ứng dụng sẽ cài đặt các phiên bản mới ở đó mà không động đến `.metadata.json`, nên bản checkout vẫn sạch, và kết quả cho biết `local to this machine`. `skillshare update` không cập nhật nó, và `skillshare init` cài đặt nó theo cùng cách trên một máy mới.

Trong khi Git vẫn theo dõi skill, các bản cập nhật sẽ ghi nó và mục của nó như trước.

## Xem thêm {#see-also}

- [update](/docs/reference/commands/update) — Cập nhật các skill và repo khác
- [status](/docs/reference/commands/status) — Kiểm tra các phiên bản hiện tại
- [doctor](/docs/reference/commands/doctor) — Chẩn đoán sự cố
