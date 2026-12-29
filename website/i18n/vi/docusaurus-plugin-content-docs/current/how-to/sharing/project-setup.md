---
sidebar_position: 7
description: Thiết lập skill chế độ dự án trong phạm vi một repository và chia sẻ qua Git, gồm khi nào nên dùng, onboarding, đường dẫn target tùy chỉnh và cách cùng tồn tại với chế độ toàn cục.
---

# Thiết lập dự án

Thiết lập skill cấp dự án từ đầu — skill trong phạm vi một repository duy nhất, chia sẻ với nhóm của bạn qua git.

## Khi nào dùng chế độ dự án

| Kịch bản | Ví dụ | Dùng |
|----------|---------|-----|
| Onboarding monorepo | Nhân viên mới clone repo, nhận ngay toàn bộ ngữ cảnh dự án | **Chế độ dự án** |
| Quy ước API | "Mọi endpoint phải dùng camelCase và trả định dạng lỗi chuẩn" | **Chế độ dự án** |
| Ngữ cảnh theo lĩnh vực | Quy tắc pháp lý tài chính, hướng dẫn tuân thủ y tế | **Chế độ dự án** |
| Kiến thức triển khai | "Deploy lên staging qua `make deploy-staging`, cần VPN" | **Chế độ dự án** |
| Công cụ của dự án | Mẫu test tùy chỉnh, script di chuyển, cấu hình build | **Chế độ dự án** |
| Skill chia sẻ khắp mọi dự án | Tiêu chuẩn code toàn công ty, audit bảo mật | Chế độ tổ chức |
| Skill cá nhân trên nhiều máy | Sở thích định dạng cá nhân, lối tắt quy trình | Chế độ toàn cục |

---

## Thiết lập từng bước

### Bước 1: Khởi tạo

Chạy `skillshare init -p` ở thư mục gốc dự án:

```bash
cd my-project
skillshare init -p
```

```mermaid
flowchart TD
    TITLE["skillshare init -p"]
    S1["1. Tạo thư mục .skillshare/"]
    S2["2. Phát hiện thư mục AI CLI"]
    S3["3. Tạo thư mục skill target"]
    S4["4. Ghi config.yaml"]
    TITLE --> S1 --> S2 --> S3 --> S4
```

:::tip Tự động phát hiện
Sau khi khởi tạo, skillshare tự phát hiện chế độ dự án mỗi khi bạn `cd` vào thư mục này. Không cần flag `-p` cho các lệnh tiếp theo.
:::

Bạn cũng có thể chỉ định target trực tiếp:

```bash
skillshare init -p --targets claude,cursor
```

### Bước 2: Tạo skill cục bộ

Tạo skill thủ công hoặc bằng `skillshare new`:

```bash
# Dùng skillshare new
skillshare new my-skill -p

# Hoặc thủ công
mkdir -p .skillshare/skills/my-skill
cat > .skillshare/skills/my-skill/SKILL.md << 'EOF'
---
name: my-skill
description: Project-specific coding guidelines
---
# My Skill

Your skill content here...
EOF
```

### Bước 3: Cài skill từ xa

Cài skill từ GitHub vào dự án:

```bash
skillshare install anthropics/skills/skills/pdf -p
skillshare install github.com/team/shared-skills/review -p

# Tổ chức vào thư mục con bằng --into
skillshare install anthropics/skills -s pdf --into tools -p
# → .skillshare/skills/tools/pdf/
```

Skill từ xa được:
- Cài vào `.skillshare/skills/<name>/` (hoặc `.skillshare/skills/<into>/<name>/` với `--into`)
- Ghi trong `.skillshare/config.yaml` dưới `skills:`
- Thêm vào `.skillshare/.gitignore` (nội dung đã clone không được commit; `logs/`, `trash/`, `backups/` và các file `.metadata.json` được bỏ qua theo mặc định)

### Bước 4: Sync tới các target

```bash
skillshare sync
```

Tạo symlink từ `.skillshare/skills/` tới mỗi thư mục target. Tự phát hiện chế độ dự án.

### Bước 5: Commit vào quản lý phiên bản

```bash
git add .skillshare/
git commit -m "Add project-level skills"
```

**Nội dung được commit:**
- `.skillshare/config.yaml` — target và danh sách skill từ xa
- `.skillshare/skills.lock.json` — commit mỗi skill từ xa được ghim, để mọi người cài cùng một phiên bản
- `.skillshare/agents.lock.json` — tương tự cho các agent đã cài, khi dự án đã có agent
- `.skillshare/.gitignore` — mẫu bỏ qua cho log dự án, trash, backup, metadata cài đặt và skill đã clone
- `.skillshare/skills/<local-skills>/` — nội dung skill cục bộ

**Nội dung bị bỏ qua:**
- `.skillshare/logs/` (log thao tác và audit)
- `.skillshare/trash/` (skill xóa mềm, tự dọn sau 7 ngày)
- `.skillshare/backups/` (backup agent từ lệnh sync và backup)
- Thư mục skill từ xa (được cài lại từ cấu hình)

### Tùy chọn: Commit file log

Nếu bạn muốn log dự án nằm trong quản lý phiên bản, hãy thêm quy tắc ghi đè trong `.skillshare/.gitignore`:

```gitignore
# Ghi đè của người dùng: theo dõi log
!logs/
!logs/*.log
```

Nếu `.gitignore` ở thư mục gốc bỏ qua `.skillshare/`, hãy thêm quy tắc bỏ-bỏ-qua tương ứng ở đó nữa.

---

## Onboarding thành viên mới

### Không có skillshare

1. Clone repo
2. Đọc README để biết cần cài skill nào
3. Sao chép hoặc cài thủ công từng skill
4. Cấu hình riêng từng công cụ AI CLI
5. Hy vọng bạn không bỏ sót gì

### Với skillshare

```bash
git clone github.com/team/my-project
cd my-project
skillshare install -p && skillshare sync
```

Xong. Mọi skill dự án đã được cài và sync. `skillshare install -p` (không có URL) đọc `.skillshare/config.yaml` và tự cài mọi skill từ xa được liệt kê. Cùng mẫu này hoạt động ở chế độ toàn cục — `skillshare install` (không tham số) đọc `~/.config/skillshare/config.yaml`.

---

## Đường dẫn target tùy chỉnh

Target hỗ trợ cả tên đã biết và đường dẫn tùy chỉnh:

```yaml
# .skillshare/config.yaml
targets:
  - claude                    # Tên đã biết → .claude/skills/
  - cursor                         # Tên đã biết → .cursor/skills/
  - name: custom-tool              # Đường dẫn tùy chỉnh
    path: ./tools/ai/skills        # Tương đối so với thư mục gốc dự án
  - name: another-tool
    path: ~/global/path/skills     # Đường dẫn tuyệt đối với mở rộng ~
```

---

## Ví dụ cấu hình đầy đủ

```yaml
targets:
  - claude
  - cursor
  - name: windsurf
    path: .windsurf/skills

skills:
  - name: pdf
    source: anthropic/skills/pdf
  - name: code-review
    source: github.com/team/skills/code-review
```

---

## Web dashboard

Web dashboard hỗ trợ chế độ dự án — quản lý skill, target, sync và cấu hình trực quan:

```bash
cd my-project
skillshare ui -p
```

Hoặc đơn giản `skillshare ui` nếu `.skillshare/config.yaml` tồn tại (tự phát hiện).

Ở chế độ dự án, dashboard:
- Hiển thị `Project · <project path>` dưới tên trong thanh bên
- Ẩn **Git Sync** (dùng git riêng của dự án)
- Chỉnh sửa **`.skillshare/config.yaml`** dưới **Settings → Files**
- Tự động **đối chiếu** các mục `skills:` sau khi cài skill từ xa

![Dashboard ở chế độ dự án: thanh bên hiển thị đường dẫn dự án và ẩn Git Sync](/img/project-mode-dashboard.png)

---

## Cùng tồn tại với chế độ toàn cục

Skill dự án và skill toàn cục (tổ chức) hoạt động độc lập:

```
Cấp tổ chức                         Cấp dự án
~/.config/skillshare/skills/        .skillshare/skills/
├── personal-skill/                 ├── project-skill/
└── _company-std/                   └── remote-skill/
         │                                   │
         ▼                                   ▼
   ~/.claude/skills/                .claude/skills/
   (target toàn hệ thống)             (target cục bộ dự án)
```

- Target dự án là **cục bộ trong dự án** (ví dụ `.claude/skills/` bên trong dự án)
- Target tổ chức là **toàn hệ thống** (ví dụ `~/.claude/skills/`)
- Chúng không xung đột — thư mục khác nhau, phạm vi khác nhau

### Ví dụ thực tế: Hai dự án của Alice

Alice làm việc trên một ứng dụng tài chính và một dashboard marketing. Cô có:

- **Skill tổ chức**: tiêu chuẩn code của công ty, audit bảo mật (dùng được ở mọi nơi)
- **Skill dự án tài chính**: tuân thủ pháp lý, quy ước API tài chính
- **Skill dự án marketing**: mẫu phân tích, hướng dẫn thử nghiệm A/B

```bash
cd ~/finance-app
skillshare status     # Hiển thị skill dự án tài chính + skill tổ chức ở target toàn hệ thống

cd ~/marketing-dash
skillshare status     # Hiển thị skill dự án marketing + cùng skill tổ chức
```

Mỗi dự án có ngữ cảnh riêng, trong khi tiêu chuẩn tổ chức áp dụng toàn cục.

---

## Xem thêm

- [Skill dự án](/docs/understand/project-skills) — giải thích khái niệm
- [Quy trình dự án](/docs/how-to/daily-tasks/project-workflow) — sử dụng hằng ngày
- [Skill toàn tổ chức](./organization-sharing.md) — chia sẻ cho nhóm
- [init](/docs/reference/commands/init) — khởi tạo với `--project`
