---
sidebar_position: 3
description: Chia sẻ repository skill của tổ chức bằng install --track và update, gồm làm phẳng skill lồng nhau, phát hiện xung đột tên, nhiều repo tổ chức và repository riêng.
---

# Skill toàn tổ chức

Chia sẻ skill khắp mọi dự án bằng tracked repositories.

## Tổng quan

```mermaid
flowchart TD
    REPO["GitHub: your-org/shared-skills"]
    REPO -- "install --track" --> MACHINES["Máy của các thành viên"]
    MACHINES -- "update" --> RESULT["Mọi người nhận cập nhật"]
```

---

## Kịch bản sử dụng

| Kịch bản | Ví dụ |
|----------|---------|
| **Tiêu chuẩn code của công ty** | Áp dụng nhất quán đặt tên, xử lý lỗi và kiến trúc khắp mọi repo |
| **Skill audit bảo mật** | Checklist review bảo mật toàn tổ chức áp dụng cho mọi dự án |
| **Kiến thức triển khai** | Mẫu CI/CD chuẩn, quy ước hạ tầng, quy trình phát hành |
| **Hướng dẫn review code** | Tiêu chí review nhất quán khắp mọi nhóm và dự án |
| **Mẫu dùng chung giữa các dự án** | Mẫu thiết kế API dùng chung, tiêu chuẩn logging, khung test |

---

## Vì sao chia sẻ theo tổ chức?

| Không có skill tổ chức | Có skill tổ chức |
|-----------------------------|--------------------------|
| "Này, lấy skill deploy mới nhất từ Slack đi" | `skillshare update --all` |
| Sao chép-dán skill giữa các máy | Một lệnh cài mọi thứ |
| "Bạn đang có phiên bản skill nào?" | Mọi người sync từ cùng một source |
| Skill rải rác khắp tài liệu/repo | Một repo được tuyển chọn cho tổ chức |

---

## Dành cho trưởng nhóm

### Bước 1: Tạo repo skill

Tạo một repository GitHub/GitLab/Bitbucket cho skill của tổ chức bạn.

```bash
mkdir org-skills && cd org-skills
git init

# Tạo cấu trúc skill
mkdir -p frontend/ui backend/api devops/deploy

# Thêm skill
echo "---
name: acme-ui
description: Frontend UI patterns
---
# UI Skill
..." > frontend/ui/SKILL.md

git add .
git commit -m "Initial skills"
git push -u origin main
```

### Bước 2: Thêm .skillignore (tùy chọn)

Nếu repo của bạn có công cụ nội bộ hoặc script CI không nên bị phát hiện là skill, hãy tạo `.skillignore` ở thư mục gốc repo:

```text title=".skillignore"
# Trợ giúp CI/CD — không phải skill cài được
ci-scripts
_internal-*
```

Thành viên cần một skill bị `.skillignore` chặn có thể tạo `.skillignore.local` trong cùng thư mục (không commit vào git) để ghi đè cục bộ:

```text title=".skillignore.local"
!_internal-my-tool
```

### Bước 3: Chia sẻ lệnh cài đặt

Gửi lệnh này cho nhóm của bạn:

```bash
skillshare install github.com/your-org/org-skills --track && skillshare sync
```

Thành viên chỉ cần một tập con có thể dùng `--exclude`:

```bash
skillshare install github.com/your-org/org-skills --all --exclude deploy
```

---

## Dành cho thành viên

### Thiết lập ban đầu

```bash
# Cài repo skill của tổ chức
skillshare install github.com/org/skills --track

# Sync tới các AI CLI của bạn
skillshare sync
```

### Sử dụng hằng ngày

```bash
# Kiểm tra cập nhật
skillshare update --all
skillshare sync
```

---

## Skill lồng nhau & tự động làm phẳng

Tổ chức skill trong thư mục — skillshare tự làm phẳng chúng để tương thích với AI CLI:

```
SOURCE                               TARGET
(tổ chức của bạn)                   (điều AI CLI thấy)
────────────────────────────────────────────────────────────
_org-skills/
├── frontend/
│   ├── react/          ───►   _org-skills__frontend__react/
│   └── vue/            ───►   _org-skills__frontend__vue/
├── backend/
│   └── api/            ───►   _org-skills__backend__api/
└── devops/
    └── deploy/         ───►   _org-skills__devops__deploy/

• Tiền tố _ = tracked repo
• __ (gạch dưới kép) = dấu phân cách đường dẫn
```

**Lợi ích:**
- Giữ tổ chức thư mục logic trong repo của bạn
- AI CLI thấy cấu trúc phẳng mà chúng mong đợi
- Tên đã làm phẳng giữ đường dẫn gốc để truy vết

Xem [Tracked Repositories](/docs/understand/tracked-repositories#nested-skills--auto-flattening) để biết chi tiết.

---

## Phát hiện xung đột tên

Khi nhiều skill có cùng trường `name`, sync kiểm tra xem chúng có thực sự tới cùng một target sau khi áp dụng bộ lọc `include`/`exclude` hay không.

**Bộ lọc cô lập xung đột** — không in gì cả; các skill không bao giờ tới cùng một target.

**Xung đột tới cùng một target** — cảnh báo có thể hành động:

```
! 1 duplicate skill names detected; those skills sync under their full path name
  ui                              _team-a/ vs _team-b/
  Rename one of them (its folder and the name in its SKILL.md) or adjust include/exclude filters
```

Cả hai skill vẫn tới target, dưới dạng `_team-a__ui` và `_team-b__ui`.

**Giải pháp:** Dùng tên có namespace hoặc định tuyến bằng bộ lọc:

```yaml
# Lựa chọn 1: Đổi tên thư mục và tên trong SKILL.md của nó
name: team-a-ui

# Lựa chọn 2: Định tuyến bằng bộ lọc (cấu hình toàn cục)
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]
```

```yaml
# Lựa chọn 2: Định tuyến bằng bộ lọc (cấu hình dự án)
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

Xem [Bộ lọc target](/docs/reference/targets/configuration#include--exclude-target-filters) để biết đầy đủ cú pháp và ví dụ.

---

## Nhiều repo tổ chức

Cài nhiều repo cho các nhóm hoặc mối quan tâm khác nhau:

```bash
# Nhóm frontend
skillshare install github.com/org/frontend-skills --track --name frontend

# Nhóm backend
skillshare install github.com/org/backend-skills --track --name backend

# Nhóm DevOps
skillshare install github.com/org/devops-skills --track --name devops

skillshare sync
```

Cập nhật tất cả:
```bash
skillshare update --all
skillshare sync
```

---

## Repository riêng

**SSH** (khuyến nghị cho máy của lập trình viên):

```bash
skillshare install git@github.com:org/private-skills.git --track
```

**HTTPS với token** (khuyến nghị cho CI/CD):

```bash
export GITHUB_TOKEN=ghp_your_token
skillshare install https://github.com/org/private-skills.git --track
```

Tài liệu token chính thức:
- GitHub: [Quản lý personal access token của bạn](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)
- GitLab: [Tổng quan token](https://docs.gitlab.com/security/tokens/)
- Bitbucket: [Access token](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)

### Thiết lập CI/CD

**GitHub Actions:**

```yaml
- name: Install org skills
  env:
    GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
  run: |
    skillshare install https://github.com/org/skills.git --track
    skillshare sync
```

**GitLab CI:**

```yaml
install-skills:
  script:
    - skillshare install https://gitlab.com/org/skills.git --track
    - skillshare sync
  variables:
    GITLAB_TOKEN: $CI_JOB_TOKEN
```

**Bitbucket Pipelines:**

```yaml
- step:
    name: Install org skills
    script:
      - skillshare install https://bitbucket.org/team/skills.git --track
      - skillshare sync
    env:
      BITBUCKET_USERNAME: $BITBUCKET_USERNAME   # cho app password
      BITBUCKET_TOKEN: $BITBUCKET_TOKEN
```

Xem [Biến môi trường](/docs/reference/appendix/environment-variables#git-authentication) để biết mọi token được hỗ trợ.

---

## Tham chiếu lệnh

| Lệnh | Mô tả |
|---------|-------------|
| `install <url> --track` | Clone repo làm tracked repo |
| `update <name>` | Git pull một tracked repo cụ thể |
| `update --all` | Cập nhật mọi tracked repo |
| `uninstall <name>...` | Xóa (các) tracked repo |
| `list` | Liệt kê mọi skill và tracked repo |
| `status` | Hiển thị trạng thái sync |

---

## Agent của tổ chức

Một tracked repo tổ chức có thể đi kèm **agent** bên cạnh skill. Đặt chúng trong thư mục `agents/` cấp cao nhất cạnh `skills/`:

```
your-org/org-shared/
├── skills/                  # Được phát hiện là skill
│   ├── api-design/
│   │   └── SKILL.md
│   └── security/
│       └── SKILL.md
└── agents/                  # Được phát hiện là agent
    ├── reviewer.md
    └── auditor.md
```

Khi đồng đội chạy `skillshare install github.com/your-org/org-shared --track`, cả hai thư mục đều tự được nhận. `skillshare update --all` cập nhật skill và `skillshare update agents --all` cập nhật agent, sau đó `skillshare sync agents` (hoặc `skillshare sync --all`) lan truyền agent tới [các target nhận agent](/docs/understand/agents#supported-targets).

File `.agentignore` trong repo tổ chức được tôn trọng trên đĩa nhưng nhìn chung nên nằm ở thư mục gốc source của người dùng (hoặc `.agentignore.local`) để từng máy có thể từ chối mà không sửa repo thượng nguồn. Xem [Agent](/docs/understand/agents) để biết đầy đủ quy tắc phát hiện.

---

## Skill tổ chức và skill dự án

| | Skill tổ chức | Skill dự án |
|---|---|---|
| **Phạm vi** | Mọi dự án trên máy | Một repository duy nhất |
| **Source** | `~/.config/skillshare/skills/_repo/` | `.skillshare/skills/` |
| **Cài đặt** | `skillshare install <url> --track` | `skillshare install <url> -p` |
| **Chia sẻ qua** | Mỗi thành viên cài tracked repo | Commit vào repo git của dự án |
| **Phù hợp nhất cho** | Tiêu chuẩn code, bảo mật, mẫu tổ chức | Quy ước API, ngữ cảnh lĩnh vực, công cụ dự án |
| **Cùng tồn tại** | Hoạt động cạnh skill dự án | Hoạt động cạnh skill tổ chức |

:::tip Dùng cả hai
Skill tổ chức cung cấp tiêu chuẩn toàn công ty. Skill dự án cung cấp ngữ cảnh riêng cho repo. Chúng bổ trợ lẫn nhau — hãy dùng cả hai để có trải nghiệm lập trình tốt nhất.
:::

---

## Thực hành tốt nhất

### Dành cho trưởng nhóm

1. **Dùng cấu trúc rõ ràng**: tổ chức theo chức năng (frontend, backend, devops)
2. **Đặt namespace cho skill**: `org-skill-name` để tránh xung đột
3. **Tài liệu hóa yêu cầu**: README với hướng dẫn thiết lập
4. **Quản lý phiên bản**: dùng tag cho bản phát hành ổn định

### Dành cho thành viên

1. **Cập nhật thường xuyên**: `skillshare update --all` hằng ngày
2. **Báo sự cố**: nếu một skill không hoạt động, hãy báo maintainer
3. **Đề xuất cải tiến**: mở PR tới repo skill

---

## Xem thêm

- [Tracked Repositories](/docs/understand/tracked-repositories) — chi tiết khái niệm
- [install](/docs/reference/commands/install) — cài với `--track`
- [update](/docs/reference/commands/update) — cập nhật tracked repo
- [Thiết lập dự án](./project-setup.md) — chia sẻ cấp dự án
- [Sync giữa các máy](./cross-machine-sync.md) — sync cá nhân
