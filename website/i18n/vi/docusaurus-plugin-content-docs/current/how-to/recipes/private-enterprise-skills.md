---
sidebar_position: 3
description: Cài đặt và cập nhật skill từ các repository riêng GitHub, GitLab, Bitbucket, Azure DevOps hoặc Gitea bằng các biến môi trường token thay vì thông tin xác thực trong cấu hình.
---

# Công thức: Skill doanh nghiệp riêng

> Cài đặt skill từ các repository riêng bằng xác thực token.

## Tình huống

Tổ chức của bạn lưu trữ các skill nội bộ trong một repository riêng GitHub/GitLab. Bạn cần cài đặt và cập nhật các skill này mà không làm lộ thông tin xác thực trong các file cấu hình.

## Giải pháp

### Bước 1: Thiết lập xác thực

skillshare phát hiện token từ các biến môi trường, với các biến theo nền tảng cụ thể được ưu tiên hơn biến dự phòng chung:

| Nền tảng | Biến môi trường |
|----------|---------------------|
| `github.com` | `GITHUB_TOKEN` |
| `gitlab.com` | `GITLAB_TOKEN` |
| Bitbucket | `BITBUCKET_TOKEN` (+ `BITBUCKET_USERNAME` tùy chọn) |
| Azure DevOps | `AZURE_DEVOPS_TOKEN` |
| Gitea / Gitea tự lưu trữ | `GITEA_TOKEN` |
| CNB | `CNB_TOKEN` |
| Mọi nền tảng (dự phòng) | `SKILLSHARE_GIT_TOKEN` |

Token của nhà cung cấp chỉ được gửi qua HTTPS trên cổng mặc định (hoặc 443): `github.com`, `gitlab.com`, `bitbucket.org`, `dev.azure.com`, `*.visualstudio.com`, `gitea.com`, và `cnb.cool`. Gitea/CNB tự lưu trữ yêu cầu một tên máy chính xác trong `gitea_hosts`/`cnb_hosts`, ngay cả khi tên của nó chứa tên nhà cung cấp. Với GitHub/GitLab tự lưu trữ hoặc các máy khác, hãy dùng một trợ giúp thông tin xác thực Git theo phạm vi máy, hoặc chỉ đặt `SKILLSHARE_GIT_TOKEN` cho lần gọi dự định. Biến dự phòng chung đó có thể được gửi tới **bất kỳ source HTTPS nào**; các tên trông giống nhà cung cấp không cấp quyền cho token của nhà cung cấp.

```bash
# Lựa chọn A: Trợ giúp thông tin xác thực Git (khuyến nghị cho GitHub)
gh auth login   # thiết lập trợ giúp thông tin xác thực git cho HTTPS

# Lựa chọn B: Biến môi trường theo nền tảng cụ thể
export GITHUB_TOKEN=ghp_xxxxxxxxxxxxx      # GitHub
export GITLAB_TOKEN=glpat-xxxxxxxxxxxxx    # GitLab
export AZURE_DEVOPS_TOKEN=your-pat-here    # Azure DevOps

# Lựa chọn C: Dự phòng chung (hoạt động với mọi máy HTTPS)
export SKILLSHARE_GIT_TOKEN=your-token-here
```

### Bước 2: Cài đặt từ repo riêng

```bash
skillshare install your-org/internal-skills --track
```

skillshare tự động phát hiện token từ các biến môi trường được liệt kê ở trên.

### Bước 3: Xác minh việc theo dõi

```bash
skillshare list
```

Repo đã cài đặt xuất hiện với tiền tố `_` (tracked repo):

```
_your-org-internal-skills/
├── code-review/
├── testing-standards/
└── deployment-checklist/
```

### Bước 4: Chu kỳ cập nhật

```bash
skillshare check    # Phát hiện các thay đổi từ nguồn trên
skillshare update _your-org-internal-skills  # Pull bản mới nhất
skillshare sync     # Push tới các target
```

## Xác minh

- `skillshare list` hiển thị tracked repo
- `skillshare check` có thể tiếp cận remote và so sánh các bản băm
- `skillshare sync` tạo các symlink trong mọi target

## Biến thể

- **Cài đặt chọn lọc**: `skillshare install your-org/internal-skills --skill code-review` chỉ cài đặt một skill
- **Token CI/CD**: Trong các pipeline, đặt biến môi trường theo nền tảng cụ thể (ví dụ `GITHUB_TOKEN`) từ các bí mật CI
- **GitHub/GitLab tự lưu trữ**: Dùng một trợ giúp thông tin xác thực Git theo phạm vi máy, hoặc chỉ cung cấp token cho lần gọi này: `SKILLSHARE_GIT_TOKEN=your-token skillshare install https://gitlab.internal.com/team/skills.git --track`. `GITHUB_TOKEN`/`GITLAB_TOKEN` không được gửi tới các bản tự lưu trữ.
- **Gitea tự lưu trữ**: Đặt `GITEA_TOKEN` và luôn liệt kê tên máy chính xác trong [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts).
- **Gitee / AtomGit**: Được hỗ trợ qua các URL HTTPS với `SKILLSHARE_GIT_TOKEN`

## Liên quan

- [Tài liệu tham khảo lệnh `install`](/docs/reference/commands/install)
- [Tài liệu tham khảo lệnh `update`](/docs/reference/commands/update)
- [Hướng dẫn chia sẻ trong tổ chức](/docs/how-to/sharing/organization-sharing)
- [Tài liệu tham khảo định dạng URL](/docs/reference/appendix/url-formats)
