---
sidebar_position: 2
description: Thiết lập skillshare lần đầu hoàn chỉnh, từ cài đặt CLI tới một sync hoạt động được trên các công cụ AI của bạn.
---

# Sync lần đầu

Thiết lập lần đầu hoàn chỉnh, theo thứ tự. Khoảng năm phút từ lúc cài đặt tới một sync hoạt động được. Hai biến thể — restore trên máy khác, và chạy không giám sát trên máy headless — được ghi ở cuối trang này.

## Điều kiện tiên quyết

- macOS, Linux hoặc Windows
- Đã cài đặt ít nhất một AI CLI (Claude Code, Pi, Codex, v.v.)

## 1. Cài đặt CLI

**Homebrew (macOS / Linux):**
```bash
brew install skillshare
```

:::note
Bản phát hành Homebrew có thể chậm hơn vài ngày. Để có bản mới nhất, hãy dùng script cài đặt.
:::

**Script cài đặt (macOS / Linux):**
```bash
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

Script cài đặt vào `~/.local/bin` theo mặc định, nên các lần cài đặt và cập nhật thông thường không cần `sudo`. Nếu trình cài đặt in hướng dẫn thiết lập PATH, hãy làm theo trước khi chạy `skillshare`. Thêm dòng được gợi ý vào cấu hình shell của bạn (như `~/.zshrc` hoặc `~/.bashrc`) cho các terminal sau này. Đặt `INSTALL_DIR` để dùng vị trí khác.

Các bản cài đặt hiện có không bị di chuyển hay gỡ bỏ. Nếu một binary cũ hơn được ưu tiên trong PATH, trình cài đặt sẽ báo vị trí của nó; hãy đặt bản cài đặt mới lên trước trong PATH để dùng nó. Một thư mục tùy chỉnh được bảo vệ vẫn có thể cần `sudo`.

Để cài đặt cho toàn hệ thống:

```bash
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | INSTALL_DIR=/usr/local/bin sh
```

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/runkids/skillshare/main/install.ps1 | iex
```

**Nix (Linux / macOS Apple Silicon):**
```bash
nix profile add github:runkids/skillshare
```

Cập nhật bằng `nix profile upgrade skillshare`. Yêu cầu Nix 2.30+ với flakes đã bật; trên Nix cũ hơn hoặc Lix, hãy dùng `nix profile install`. Với NixOS hoặc Home Manager, thêm flake làm input và dùng overlay của nó:

```nix
# flake.nix
inputs.skillshare.url = "github:runkids/skillshare";
# Module NixOS hoặc Home Manager
nixpkgs.overlays = [ inputs.skillshare.overlays.default ];
environment.systemPackages = [ pkgs.skillshare ]; # hoặc home.packages
```

**PyPI (uv, pipx hoặc pip):**
```bash
uv tool install skillshare-cli
```

Hoặc `pipx install skillshare-cli`. Để dùng thử skillshare mà không cài đặt, chạy `uvx --from skillshare-cli skillshare`.

:::tip Cập nhật sau này
`skillshare upgrade` phát hiện cách bạn đã cài đặt (Homebrew, script, thủ công) và cập nhật CLI tại chỗ. Với bản cài đặt Nix, nó để Nix lo CLI và cho biết cách cập nhật: `nix profile upgrade skillshare` cho bản cài đặt `nix profile`, hoặc rebuild cấu hình NixOS hay Home Manager của bạn. Với bản cài đặt uv, pipx hoặc pip, nó hiển thị lệnh của trình cài đặt của bạn, chẳng hạn `uv tool upgrade skillshare-cli`.
:::

## 2. Khởi tạo

```bash
skillshare init
```

<p>
  <img src="/img/init-demo.png" alt="skillshare init: các câu hỏi đã trả lời, bản tóm tắt, và lần sync đầu tiên" width="720" />
</p>

`init` hỏi vài câu ngắn, hiển thị bản tóm tắt, và không ghi gì cho đến khi bạn xác nhận:

1. **Cách bắt đầu** — thiết lập mới trên máy này, hoặc [kết nối repo skillshare hiện có của bạn](/docs/how-to/sharing/cross-machine-sync#second-machine-setup).
2. **Targets** — mọi AI CLI được phát hiện đều được chọn. Nhấn Space để loại bỏ một target.
3. **Nhập** — skill đã có trong các công cụ đó được sao chép vào source.
4. **Git** — bật theo mặc định, để bạn có thể push skill lên repo sau này.
5. **Remote** — dán URL repo skill của bạn (ví dụ `git@github.com:you/skills.git`), hoặc nhấn Enter để bỏ qua và thêm sau.

Bản tóm tắt cũng hiển thị thư mục source (`~/.config/skillshare/skills/`), chế độ sync, và skill tích hợp sẵn, thứ thêm lệnh `/skillshare` vào các AI CLI của bạn. Chọn **Change settings** để sửa chúng, hoặc nhấn <kbd>Esc</kbd> để hủy. Sau khi bạn xác nhận, `init` đề nghị sync ngay.

### Chọn chế độ sync

`init` chấp nhận `--mode <merge|copy|symlink>` để đặt mặc định cho các target mới thêm:

- `merge` (mặc định) — symlink theo từng skill; skill cục bộ có sẵn ở target được giữ nguyên
- `symlink` — toàn bộ thư mục target trở thành một symlink (nhanh nhất, thay thế thư mục)
- `copy` — file thật; thay đổi áp dụng ở lần `sync` tiếp theo

Ghi đè theo từng target có sẵn sau này qua `skillshare target <name> --mode <mode>`.

## 3. Cài đặt một skill

```bash
skillshare install anthropics/skills/skills/pdf
```

Mỗi lần cài đặt đều chạy audit bảo mật. Phát hiện nghiêm trọng sẽ chặn cài đặt; chỉ truyền `--force` khi bạn đã xem xét và chấp nhận rủi ro.

## 4. Sync

```bash
skillshare sync
```

Mọi target đã cấu hình giờ đều trỏ tới source của bạn.

## 5. Kiểm chứng

```bash
skillshare status
```

```text
$ skillshare status

Source
  skills    ~/.config/skillshare/skills  43 skills
  agents    ~/.config/skillshare/agents  2 agents

Targets                     skills       agents
  claude  ~/.claude/skills  ✓ 43 linked  ✓ 2
  cursor  ~/.cursor/skills  ✓ 43 linked  ✓ 2
  gemini  ~/.gemini/skills  ✓ 43 linked  —
  all use merge
```

Đầu ra hiển thị đường dẫn source và mọi target. Một target đã sync hiển thị `✓` và số skill nó liên kết, bao gồm skill bạn vừa cài đặt.

Dashboard (`skillshare ui`) hiển thị cùng trạng thái trong nháy mắt:

![Dashboard sau lần sync đầu tiên, ở tab Bản đồ quan hệ: 7 trên 7 target đã sync, mọi thứ claude nhận từ source được làm sáng](/img/web-dashboard-demo.png)

---

## Chuyện gì vừa xảy ra

1. **`init`** đã tạo `~/.config/skillshare/config.yaml` và `~/.config/skillshare/skills/`, tự động phát hiện các AI CLI của bạn, và — nếu bạn cung cấp remote — clone mọi skill có sẵn từ đó.
2. **`install`** đã clone skill vào thư mục source và chạy audit bảo mật. `.metadata.json` ghi lại URL upstream và commit để `skillshare update` có thể kéo thay đổi trong tương lai.
3. **`sync`** đã áp dụng chế độ đã cấu hình của mỗi target. Ví dụ, ở chế độ `merge`:
   ```
   ~/.claude/skills/pdf → ~/.config/skillshare/skills/pdf  (symlink)
   ```

Ở chế độ `merge` và `symlink`, chỉnh sửa ở source xuất hiện ngay lập tức ở mọi target. Ở chế độ `copy`, chúng áp dụng ở lần `sync` tiếp theo. Skill cục bộ có sẵn ở target được giữ nguyên ở `merge` và `copy`; `skillshare backup` tạo ảnh chụp trước các thao tác phá hủy và `skillshare restore <target>` hoàn nguyên.

Cần chế độ khác chỉ cho một target? Ghi đè theo từng target:

```bash
skillshare target <name> --mode copy
skillshare sync
```

Xem [Chế độ sync](/docs/understand/sync-modes) để biết ma trận quyết định đầy đủ.

---

## Biến thể: restore trên máy khác

Bạn đã dùng skillshare ở nơi khác và có repo skill cá nhân trên GitHub. Trên laptop, devcontainer hoặc VM mới, bốn lệnh đưa skill của bạn trở lại — không lời nhắc, không lựa chọn, chạy lại vẫn an toàn (idempotent):

```bash
# 1. Cài đặt CLI (Homebrew hoặc curl|sh — giống Bước 1 ở trên)
brew install skillshare

# 2. Clone repo skill của bạn và thêm các target được phát hiện
skillshare init \
  --remote git@github.com:<you>/skills.git \
  --all-targets \
  --no-skill

# 3. Cài đặt lại các phụ thuộc tracked
#    (các thư mục tiền tố _ đã gitignore, nên không có trong repo đã clone)
skillshare install https://github.com/<your-company>/skills --track --force

# 4. Sync
skillshare sync
```

`--no-skill` bỏ qua skill tích hợp sẵn; thêm sau bằng `skillshare upgrade --skill` nếu bạn muốn có nó trên máy này.

`config.yaml` không nằm trong repo, nên máy này bắt đầu với các công cụ mà `init` phát hiện và không có bộ lọc `include` / `exclude` nào. Xem [Target và bộ lọc trên máy mới](/docs/how-to/sharing/cross-machine-sync#second-machine-filters).

---

## Biến thể: thiết lập headless (không TTY)

Đối với job CI, hook post-create của devcontainer, hoặc trình cấp phát VM đám mây, mọi lời nhắc đều có flag không tương tác:

```bash
skillshare init \
  --source ~/.config/skillshare/skills \
  --remote https://github.com/<you>/skills \
  --targets codex \
  --mode merge \
  --no-copy \
  --no-skill

skillshare install https://github.com/<your-company>/skills --track --force
skillshare sync
```

| Flag | Tác dụng |
|---|---|
| `--source <path>` | Bỏ qua lời nhắc đường dẫn source |
| `--remote <url>` | Bỏ qua lời nhắc remote; clone nếu remote có nội dung |
| `--targets <name>` | Chỉ thêm các target được liệt kê (dùng `--all-targets` để thêm mọi target được phát hiện) |
| `--mode merge` | Chế độ sync mặc định cho các target mới |
| `--no-copy` | Bỏ qua lời nhắc "copy existing target skills?"; bắt đầu trống |
| `--no-skill` | Bỏ qua lời nhắc skill tích hợp sẵn |

`--targets`, `--all-targets` và `--no-targets` loại trừ lẫn nhau — hãy chọn một.

---

## Tiếp theo là gì

- [Tạo skill của riêng bạn](/docs/how-to/daily-tasks/creating-skills)
- [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync)
- [Skill cho toàn tổ chức](/docs/how-to/sharing/organization-sharing)
- [Agent](/docs/understand/agents) — quản lý agent `.md` một file cùng với skill
- [Chế độ sync](/docs/understand/sync-modes) — ma trận quyết định và đánh đổi
