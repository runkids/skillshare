---
sidebar_position: 4
description: Giải đáp các câu hỏi thường gặp về skillshare, gồm điểm khác biệt so với symlink thuần túy, cài đặt, sync, targets, tracked repos, hiệu năng, backups, agent và bảo mật.
---

# Câu hỏi thường gặp

Các câu hỏi thường gặp về skillshare.

## Chung

### Đây chẳng phải chỉ là `ln -s` sao?

Đúng, về cốt lõi là vậy. Nhưng skillshare xử lý:
- Phát hiện nhiều target
- Backup/restore
- Chế độ merge (symlink cho từng skill)
- Sync giữa các thiết bị
- Khôi phục symlink bị hỏng

Để bạn không phải tự làm.

### Điều gì xảy ra nếu tôi sửa một skill trong thư mục target?

Vì các target là symlink, thay đổi được thực hiện trực tiếp trên source. Tất cả các target đều thấy thay đổi ngay lập tức.

### Làm thế nào để giữ một skill riêng cho một CLI?

Dùng chế độ `merge` (mặc định). Skill cục bộ trong target sẽ không bị ghi đè hay sync.

```bash
skillshare target claude --mode merge
skillshare sync
```

Sau đó tạo skill trực tiếp trong `~/.claude/skills/` — chúng sẽ không bị động đến.

### Tôi dùng trình quản lý dotfiles (stow/chezmoi/yadm) — skillshare có làm hỏng các symlink của tôi không?

Không. Gốc source hoặc thư mục target là symlink sẽ được phân giải và giữ nguyên; xem [Tương thích với trình quản lý dotfiles](/docs/reference/commands/sync#dotfiles-manager-compatibility).

Liên kết **bên trong** source skill thì khác. Mặc định, quá trình khám phá bỏ qua các liên kết cấp đầu tiên và `skillshare doctor` báo cáo chúng là không được theo dõi. Đặt `follow_source_links: true` trong cấu hình toàn cục hoặc cấu hình dự án để khám phá skill thông qua các liên kết thư mục nằm trực tiếp dưới source đó, chỉ một cấp. [`skillshare link <path>`](../reference/commands/link.md) tạo một liên kết như vậy và kiểm tra nó trước. Các liên kết sâu hơn không được theo dõi để khám phá. Xem [Cấu hình — `follow_source_links`](../reference/targets/configuration.md#follow_source_links) để biết các biện pháp bảo vệ an toàn, việc ghi qua liên kết và hướng dẫn về junction trên Windows.

Đối với tracked repo có liên kết như `_dev-skills`, `skillshare update _dev-skills` chạy git trong bản checkout thật, và `--force` cũng loại bỏ các thay đổi chưa commit của nó. `skillshare unlink _dev-skills` chỉ gỡ bỏ liên kết, không bao giờ gỡ bản checkout.

### Tôi có thể giữ skill trên ổ đĩa ngoài không?

Có, với `follow_source_links: true`: liên kết bản checkout trên ổ đĩa vào source (`skillshare link /Volumes/Work/dev-skills --enable`). Khi ổ đĩa chưa được gắn kết, các lệnh bỏ qua liên kết kèm cảnh báo và không xóa gì cả: liên kết target, bản sao và siêu dữ liệu cài đặt của các skill đó giữ nguyên. Gắn kết ổ đĩa và chạy lại `skillshare sync` để tiếp tục. Giữ đường dẫn gắn kết ổn định (`/Volumes/<name>` trên macOS, một ký tự ổ đĩa cố định trên Windows). Xem [Skill trên ổ đĩa ngoài](../reference/targets/configuration.md#skills-on-an-external-drive). Ổ đĩa gắn kết trên thư mục source, hoặc trên một thư mục bên trong nó, cũng hoạt động: khi chưa gắn kết, `sync` [giữ lại các skill của thư mục trống](../reference/targets/configuration.md#empty-source-folders).

Nếu bạn quản lý phiên bản `config.yaml` qua dotfiles, hãy cân nhắc bật `preserve_tilde_on_save: true` để giữ đường dẫn dạng `~/...` thay vì tuyệt đối — xem [Cấu hình](/docs/reference/targets/configuration#preserve_tilde_on_save).

---

## Cài đặt

### Tôi có thể sync skill tới một công cụ tùy chỉnh hoặc ít phổ biến không?

Có. Dùng `skillshare target add <name> <path>` với thư mục skill của công cụ.

```bash
mkdir -p ~/.myapp/skills
skillshare target add myapp ~/.myapp/skills
skillshare sync
```

### Tôi có thể dùng skillshare với repo git riêng tư không?

Có. Dùng URL SSH:

```bash
skillshare init --remote git@github.com:you/private-skills.git
```

---

## Sync

### Tại sao tôi cần chạy `sync` sau mỗi lần cài đặt/cập nhật?

Sync cố ý là một bước riêng. Các thao tác như `install`, `update` và `uninstall` chỉ sửa thư mục **source** — `sync` lan truyền các thay đổi đó tới tất cả các target.

Điều này cho phép bạn:
- **Gom thay đổi theo đợt** — Cài đặt 5 skill, rồi sync một lần thay vì 5 lần
- **Xem trước trước** — Chạy `sync --dry-run` trước khi áp dụng
- **Giữ quyền kiểm soát** — Bạn quyết định khi nào targets được cập nhật

**Lưu ý:** `pull` là lệnh duy nhất tự động sync, vì ý định của nó là "đưa mọi thứ lên trạng thái mới nhất."

Xem [Tại sao sync là một bước riêng](/docs/understand/source-and-targets#why-sync-is-a-separate-step) để biết đầy đủ lý do thiết kế.

### Làm thế nào để sync giữa nhiều máy?

Dùng sync giữa các máy dựa trên git:

```bash
# Máy A: đẩy thay đổi
skillshare push -m "Add new skill"

# Máy B: kéo về và sync
skillshare pull
```

Xem [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync) để biết cách thiết lập đầy đủ.

### Nếu tôi vô tình xóa một skill qua symlink thì sao?

Nếu bạn đã khởi tạo git (khuyến nghị), khôi phục bằng:

```bash
cd ~/.config/skillshare/skills
git checkout -- deleted-skill/
```

`skillshare restore` không khôi phục được skill này: lệnh này ghi vào thư mục target chứ không phải source, và backup không chứa các liên kết tới skill đã sync. Chỉ Git bảo vệ được source trong trường hợp này; [trash](/docs/reference/commands/trash) giữ những gì chính skillshare gỡ đi (ví dụ `uninstall` hoặc `update --prune`), không giữ những gì bạn xóa bằng tay hoặc qua một liên kết.

### Nếu tôi vô tình gỡ cài đặt một skill thì sao?

Skill đã gỡ cài đặt được chuyển vào trash và giữ trong 7 ngày. Restore bằng:

```bash
skillshare trash list                  # Xem nội dung trong trash
skillshare trash restore my-skill      # Restore về source
skillshare sync                        # Sync lại tới các target
```

Nếu skill được cài đặt từ một source từ xa, bạn cũng có thể cài đặt lại:

```bash
skillshare install github.com/user/repo/my-skill
skillshare sync
```

Đối với chế độ dự án, trash nằm tại `.skillshare/trash/` trong thư mục dự án. Dùng cờ `-p` với các lệnh trash.

Chạy `skillshare doctor` để xem trạng thái trash hiện tại (số mục, dung lượng, tuổi).

### Sự khác biệt giữa backup và trash là gì?

| | backup | trash |
|---|---|---|
| **Bảo vệ** | thư mục target (ảnh chụp khi sync) | skill source (gỡ cài đặt) |
| **Vị trí** | `~/.local/share/skillshare/backups/` | `~/.local/share/skillshare/trash/` |
| **Kích hoạt bởi** | `sync`, `target remove` | `uninstall` |
| **Restore bằng** | `skillshare restore <target>` | `skillshare trash restore <name>` |
| **Tự động dọn dẹp** | sau mỗi lần `sync` (10 ảnh chụp, 30 ngày, 500 MB) | 7 ngày |

Chúng bổ sung cho nhau — backup bảo vệ targets khỏi thay đổi khi sync, trash bảo vệ skill source khỏi việc xóa nhầm.

### Tôi có thể sync skill cụ thể tới CLI cụ thể không?

Có. Ví dụ, skill A chỉ tới Claude, skill B tới Antigravity và Codex, skill C tới tất cả:

**Lựa chọn 1: trường `targets` trong SKILL.md** (do tác giả skill đặt)

```yaml
# skills/skill-a/SKILL.md
---
name: skill-a
targets: [claude]
---
```

```yaml
# skills/skill-b/SKILL.md
---
name: skill-b
targets: [antigravity, codex]
---
```

```yaml
# skills/skill-c/SKILL.md — không có trường targets = sync tới tất cả
---
name: skill-c
---
```

**Lựa chọn 2: bộ lọc `include`/`exclude` trong cấu hình** (do người dùng đặt)

```yaml
# ~/.config/skillshare/config.yaml
targets:
  claude:
    path: ~/.claude/skills
    include: [skill-a, skill-c]
  codex:
    path: ~/.codex/skills
    include: [skill-b, skill-c]
```

Cả hai cách có thể kết hợp — bộ lọc cấu hình được áp dụng trước, rồi đến trường `targets` ở cấp skill. Xem [Định dạng skill — `targets`](/docs/understand/skill-format#targets) và [Cấu hình — bộ lọc](/docs/reference/targets/configuration#skill-level-targets).

---

## Targets

### Sử dụng universal cùng với npx skills {#using-universal-alongside-npx-skills}

Target `universal` trỏ tới `~/.agents/skills`, cùng thư mục được [npx skills CLI](https://github.com/vercel-labs/skills) sử dụng. Cả hai công cụ có thể quản lý thư mục này đồng thời với một số lưu ý:

**Điều hoạt động được:**
- Ở chế độ merge (mặc định), skillshare tạo **symlinks** trong `~/.agents/skills/`; npx skills tạo **thư mục thật**. Chúng cùng tồn tại miễn là tên skill không trùng nhau.
- Logic dọn dẹp (prune) của skillshare chỉ gỡ bỏ các mục nó quản lý — nó sẽ không xóa file do npx skills cài đặt.
- Agent CLI (Claude Code, Pi, v.v.) đọc thư mục trực tiếp, nên chúng thấy skill từ cả hai công cụ.

**Điều cần lưu ý:**
- **Trùng tên** — Nếu cả hai công cụ cài đặt skill cùng tên, lần sync/cài đặt cuối cùng sẽ thắng. Tránh cài đặt cùng một skill qua cả hai công cụ.
- **Copy mode** — Nếu công cụ khác sửa một bản sao được quản lý, lần cập nhật source bình thường sẽ giữ bản sao đã sửa và cảnh báo bạn. Kiểm tra `skillshare diff` trước khi dùng `sync --force`, lệnh này sẽ thay thế nó.
- **Danh sách toàn cục và dự án** — `npx skills list` kiểm tra dự án. Dùng `npx skills list -g` để xem các skill toàn cục. Phiên bản 1.12.2 có thể hiển thị các symlink được đồng bộ vào `~/.agents/skills` với nhãn `Source: untracked`. Skillshare vẫn quản lý các skill này.
- **Các target riêng cho agent khác vẫn hữu ích** — `universal` và `claude` trỏ tới các đường dẫn khác nhau (`~/.agents/skills` so với `~/.claude/skills`). Chọn cả hai là an toàn và không dư thừa.

**Quy trình khuyến nghị:**
```bash
# Dùng skillshare làm trình quản lý skill chính của bạn
skillshare install github.com/user/skills --track
skillshare sync

# Chỉ dùng npx skills cho các lần cài đặt cộng đồng một lần mà bạn không cần sync
npx skills add someone/skill -g
```

:::tip
Giữ target universal ở **chế độ merge** (mặc định) để cùng tồn tại an toàn nhất với npx skills. Tránh chuyển sang copy mode trừ khi bạn không dùng npx skills chút nào.
:::

### Tôi đã dùng `claude-code` (hoặc `gemini-cli`, v.v.) làm target dự án — điều đó còn hợp lệ không?

Có. Tên target dự án cũ như `claude-code`, `gemini-cli`, `github-copilot` vẫn phân giải qua bí danh. Ví dụ, `gemini-cli` phân giải thành `gemini`. Chúng tôi khuyến nghị cập nhật `.skillshare/config.yaml` của bạn để dùng tên chuẩn:

```yaml
# Trước
targets:
  - claude-code

# Sau
targets:
  - claude
```

### `target remove` hoạt động như thế nào? Có an toàn không?

Có, an toàn:

1. **Backup** — Tạo backup của target
2. **Phát hiện chế độ** — Kiểm tra chế độ symlink hay merge
3. **Hủy liên kết** — Gỡ bỏ mọi symlink do skillshare quản lý, sao chép nội dung source trở lại thành file thật. Ở chế độ merge, chỉ các symlink trỏ tới thư mục source mới bị gỡ bỏ; skill cục bộ (không phải symlink) được giữ lại.
4. **Cập nhật cấu hình** — Gỡ bỏ target khỏi config.yaml

Nếu thư mục source không khả dụng hoặc trống, ví dụ vì ổ đĩa của nó chưa được kết nối, các skill của nó không thể sao chép trở lại, nên target được giữ lại cho đến khi bạn thêm `--force`. `project remove` hoạt động tương tự.

Đó là lý do `skillshare target remove` an toàn, trong khi `rm -rf ~/.claude/skills` sẽ xóa file source của bạn.

### Tại sao `rm -rf` trên một target lại nguy hiểm?

Ở chế độ symlink, toàn bộ thư mục target là một symlink tới source. Xóa nó là xóa source.

Ở chế độ merge, mỗi skill là một symlink. Xóa một skill qua symlink sẽ xóa file source.

**Luôn dùng:**
```bash
skillshare target remove <name>   # An toàn
skillshare uninstall <skill>      # An toàn
```

---

## Tracked repos

### Tracked repos khác skill thông thường như thế nào?

| Khía cạnh | Skill thông thường | Tracked repo |
|--------|---------------|--------------|
| Source | Sao chép tới source | Clone kèm `.git` |
| Cập nhật | `install --update` | `update <name>` (git pull) |
| Tiền tố | Không có | Tiền tố `_` |
| Skill lồng nhau | Làm phẳng | Làm phẳng bằng `__` |

### Tại sao có tiền tố gạch dưới?

Tên tracked repo bắt đầu bằng `_`:
- Giúp bạn phân biệt với skill thông thường
- Ngăn trùng tên
- Hiển thị rõ ràng trong danh sách

Một thư mục bạn tự đặt tên có `_` vẫn là thư mục thông thường, trừ khi nó là một bản Git clone.

---

## Skill

### Định dạng SKILL.md là gì?

```markdown
---
name: skill-name
description: Brief description
---

# Skill Name

Instructions for the AI...
```

Xem [Định dạng skill](/docs/understand/skill-format) để biết đầy đủ chi tiết.

### Cảnh báo "unknown target" có nghĩa là gì?

Khi chạy `skillshare check` hoặc `skillshare doctor`, bạn có thể thấy:

```
! Skill targets: my-skill: unknown target "*"
```

Điều này có nghĩa là frontmatter của `SKILL.md` của skill có trường `targets` với tên không được nhận diện — thường là `"*"` (ký tự đại diện). skillshare kỳ vọng **tên target chính xác** (ví dụ `claude`, `cursor`, `codex`), không phải mẫu glob.

**Nếu bạn muốn một skill sync tới tất cả các target**, hãy bỏ hẳn trường `targets`:

```yaml
---
name: my-skill
description: Works everywhere
# không có trường targets = sync tới tất cả các target
---
```

Đối với skill của bên thứ ba, thay `["*"]` bằng tên các target bạn muốn. Merge và copy sẽ bỏ qua các lần chuyển giao mới cho đến khi bạn sửa trường này hoặc gỡ bỏ nó.

Xem [Định dạng skill — `targets`](/docs/understand/skill-format#targets) để biết đặc tả đầy đủ.

### Một skill có thể có nhiều file không?

Có. Thư mục skill có thể chứa:
- `SKILL.md` (bắt buộc)
- Bất kỳ file bổ sung nào (ví dụ, mẫu, v.v.)

Tham chiếu chúng trong hướng dẫn SKILL.md của bạn.

---

## Hiệu năng

### Sync có vẻ chậm

Kiểm tra các file lớn trong thư mục skill của bạn. Thêm mẫu bỏ qua:

```yaml
# ~/.config/skillshare/config.yaml
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
  - "**/*.log"
```

### Tôi có thể có bao nhiêu skill?

Không có giới hạn cứng. Hiệu năng phụ thuộc vào:
- Số lượng skill
- Kích thước file skill
- Số lượng target

Hàng nghìn skill nhỏ vẫn hoạt động tốt.

---

## Backups

### Backups được lưu ở đâu?

```
~/.local/share/skillshare/backups/<timestamp>/
```

### Backups được giữ trong bao lâu?

Mỗi lần `sync` giữ 10 ảnh chụp cuối cùng, gỡ bỏ những ảnh chụp cũ hơn 30 ngày, và giới hạn tổng dung lượng ở 500 MB. Ảnh chụp mới nhất luôn được giữ. Xem [Dọn dẹp backup cũ](/docs/reference/commands/backup#cleanup-old-backups) để thay đổi giới hạn, hoặc dọn dẹp ngay bằng:
```bash
skillshare backup --cleanup
```

---

## Agent

### Sự khác biệt giữa agent và skill là gì?

Skill là **thư mục** chứa file `SKILL.md` (và tùy chọn các file hỗ trợ, ví dụ, mẫu). Agent là **file `.md` đơn lẻ** có frontmatter — không có cấu trúc lồng nhau. Cả hai đều hỗ trợ cài đặt, sync, audit, kiểm tra, backup và trash.

Xem [Agent](/docs/understand/agents) để biết so sánh đầy đủ và định dạng file agent.

### Target nào hỗ trợ agent?

Ngay từ đầu: các target trong [Agent — Targets được hỗ trợ](/docs/understand/agents#supported-targets). Các target khác bị bỏ qua trong quá trình sync agent kèm cảnh báo `No agents folder: <targets>`. Bạn có thể thêm đường dẫn agent thủ công bằng cách sửa `config.yaml`:

```yaml
targets:
  myapp:
    path: ~/myapp/skills
    agents:
      path: ~/myapp/agents
```

### Làm thế nào để tắt một agent mà không xóa nó?

Dùng lệnh `disable` (hoặc sửa trực tiếp `.agentignore`):

```bash
skillshare disable my-agent --kind agent     # Thêm mục vào .agentignore
skillshare enable my-agent --kind agent      # Gỡ bỏ mục đó
```

`.agentignore` nằm ở gốc source agent (`~/.config/skillshare/agents/.agentignore` ở cấp toàn cục, `.skillshare/agents/.agentignore` ở chế độ dự án) và dùng [cú pháp gitignore](https://git-scm.com/docs/gitignore). Lớp phủ `.agentignore.local` cũng được hỗ trợ cho các ghi đè chỉ áp dụng cục bộ.

### Tôi có thể backup agent ở chế độ dự án không?

Có — và **chỉ** agent. `backup` không được phép ở chế độ dự án đối với skill, nhưng luồng agent là ngoại lệ rõ ràng:

```bash
skillshare backup -p agents     # Backup các target agent của dự án
skillshare backup -p --all      # Giống như trên; --all thu hẹp thành agent ở chế độ dự án
```

Nếu bạn quên bộ lọc `agents`, bạn sẽ thấy `backup is not supported in project mode (except for agents)`. Quy tắc tương tự áp dụng cho `restore`. Các backup agent được lưu dưới `<target>-agents/` bên cạnh các backup skill thông thường.

---

## Bảo mật

### Tôi có thể tin tưởng skill của bên thứ ba không?

Skill là hướng dẫn cho agent AI của bạn — một skill độc hại có thể bảo AI đánh cắp bí mật hoặc chạy lệnh phá hoại. skillshare giảm thiểu điều này bằng trình quét bảo mật tích hợp:

- **Tự động quét khi cài đặt** — Mọi skill đều được quét trong quá trình `skillshare install`
- **Phát hiện CRITICAL bị chặn** — Chèn prompt (prompt injection), đánh cắp dữ liệu, truy cập thông tin đăng nhập bị chặn mặc định
- **Quét thủ công** — Chạy `skillshare audit` để quét mọi skill đã cài đặt bất cứ lúc nào

Xem [lệnh audit](/docs/reference/commands/audit) để biết đầy đủ danh sách mẫu phát hiện.

### Nếu audit chặn việc cài đặt của tôi thì sao?

Nếu một skill có phát hiện ở mức bằng hoặc trên ngưỡng audit, việc cài đặt bị chặn. Trên terminal, `skillshare install` trước tiên liệt kê các phát hiện và hỏi **Install anyway?** (mặc định No); trả lời yes sẽ cài đặt skill và ghi nhận các phát hiện là đã được chấp nhận. Không có terminal, hoặc với `--json`, bạn có hai lựa chọn:

1. **Xem xét phát hiện** — Kiểm tra xem đó có phải là dương tính giả không (ví dụ một ví dụ trong tài liệu)
2. **Cài đặt cưỡng bức** — Dùng `--force` để bỏ qua kiểm tra nếu bạn tin tưởng source

```bash
skillshare install suspicious-skill --force
```

### Audit có phát hiện mọi thứ không?

Không trình quét nào hoàn hảo. `skillshare audit` phát hiện các mẫu phổ biến như chèn prompt, `curl`/`wget` kèm bí mật, truy cập file thông tin đăng nhập và payload bị che giấu. Luôn xem xét thủ công các skill từ các source không đáng tin cậy.

---

## Nhận trợ giúp

### Tôi báo cáo lỗi ở đâu?

[GitHub Issues](https://github.com/runkids/skillshare/issues)

### Tôi đặt câu hỏi ở đâu?

[GitHub Discussions](https://github.com/runkids/skillshare/discussions)

---

## Liên quan

- [Lỗi thường gặp](./common-errors.md) — Giải pháp cho lỗi
- [Windows](./windows.md) — Câu hỏi thường gặp riêng của Windows
- [Quy trình khắc phục sự cố](./troubleshooting-workflow.md) — Gỡ lỗi từng bước
