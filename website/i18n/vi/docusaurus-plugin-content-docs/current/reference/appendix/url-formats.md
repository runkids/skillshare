---
sidebar_position: 4
description: Các mẫu URL source mà skillshare install chấp nhận, gồm dạng viết tắt GitHub, HTTPS và SSH kèm thư mục con, GitHub Enterprise, Azure DevOps, GitLab, Gitea và đường dẫn cục bộ.
---

# Định dạng URL

Tất cả mẫu URL source mà `skillshare install` nhận diện được.

## Tham chiếu nhanh {#quick-reference}

| Định dạng | Ví dụ | Ghi chú |
|--------|---------|-------|
| Dạng viết tắt GitHub | `owner/repo` | Mở rộng thành `github.com/owner/repo` |
| GitHub kèm thư mục con | `owner/repo/path/to/skill` | Cài đặt skill cụ thể từ repo |
| HTTPS đầy đủ | `https://github.com/owner/repo` | Bất kỳ máy chủ Git nào |
| HTTPS đầy đủ kèm thư mục con | `https://github.com/owner/repo/path` | Thư mục con nằm sau host/owner/repo |
| SSH | `git@github.com:owner/repo.git` | Repo riêng tư qua khóa SSH |
| SSH kèm thư mục con | `git@github.com:owner/repo.git//path` | `//` ngăn cách repo với thư mục con |
| GHE Cloud | `mycompany.github.com/org/repo` | Tên miền phụ Enterprise Cloud |
| GHE Server | `github.mycompany.com/org/repo` | Enterprise Server |
| Dạng viết tắt Azure DevOps | `ado:org/project/repo` | Mở rộng thành URL `dev.azure.com` |
| Azure DevOps HTTPS | `https://dev.azure.com/org/proj/_git/repo` | Định dạng hiện đại |
| Azure DevOps SSH | `git@ssh.dev.azure.com:v3/org/proj/repo` | Định dạng SSH v3 |
| Azure DevOps Server | `https://custom-host/org/proj/_git/repo` | Cần cấu hình `azure_hosts` |
| Đường dẫn cục bộ | `~/my-skill`, `/abs/path`, hoặc `C:\path` | Sao chép thư mục vào source |
| URL file Git | `file:///path/to/repo` | Clone git cục bộ (để kiểm thử) |

## Dạng viết tắt GitHub {#github-shorthand}

Định dạng đơn giản nhất — chỉ cần `owner/repo`:

```bash
skillshare install anthropics/skills
skillshare install ComposioHQ/awesome-claude-skills
```

Dạng này được mở rộng thành `https://github.com/owner/repo` ở bên trong.

### Kèm thư mục con {#with-subdirectory}

Thêm một đường dẫn sau `owner/repo` để cài đặt một skill cụ thể:

```bash
skillshare install anthropics/skills/skills/pdf
skillshare install anthropics/skills/skills/commit
```

Khi thư mục con không khớp chính xác, skillshare quét repo để tìm skill có tên cơ sở (basename) đó:

```bash
# "pdf" không tồn tại ở thư mục gốc, nhưng tìm thấy tại skills/pdf/ — tự động phân giải
skillshare install anthropics/skills/pdf
```

## URL HTTPS đầy đủ {#full-https-urls}

Hoạt động với bất kỳ máy chủ Git nào:

```bash
# GitHub
skillshare install https://github.com/owner/repo

# GitLab
skillshare install https://gitlab.com/owner/repo

# Bitbucket
skillshare install https://bitbucket.org/owner/repo

# Gitea tự lưu trữ
skillshare install https://git.mycompany.com/team/skills

# AtomGit (Trung Quốc)
skillshare install https://atomgit.com/owner/repo

# Gitee (Trung Quốc)
skillshare install https://gitee.com/owner/repo
```

## URL SSH {#ssh-urls}

Dùng SSH cho các repo riêng tư:

```bash
# SSH tiêu chuẩn
skillshare install git@github.com:owner/repo.git

# Kèm thư mục con (lưu ý dấu phân cách //)
skillshare install git@github.com:owner/repo.git//path/to/skill

# GitLab SSH
skillshare install git@gitlab.com:owner/repo.git
```

:::info Dấu phân cách `//`
Với URL SSH, hãy dùng `//` để ngăn cách repo với đường dẫn thư mục con. Lý do là dấu `:` trong URL SSH đã đóng vai trò dấu phân cách, nên quy ước đường dẫn `/` thông thường sẽ gây mơ hồ.
:::

## GitHub Enterprise {#github-enterprise}

Tên máy chủ Enterprise được nhận diện tự động:

```bash
# Enterprise Cloud (mẫu tên miền phụ: *.github.com)
skillshare install mycompany.github.com/org/repo

# Enterprise Server (mẫu tên máy chủ: github.*.*)
skillshare install github.mycompany.com/org/repo
skillshare install github.internal.corp/team/skills
```

Cả hai mẫu đều hỗ trợ đường dẫn thư mục con:

```bash
skillshare install github.mycompany.com/org/repo/path/to/skill
```

## Azure DevOps {#azure-devops}

### Dạng viết tắt {#shorthand}

Tiền tố `ado:` mở rộng thành URL Azure DevOps:

```bash
skillshare install ado:myorg/myproject/myrepo
skillshare install ado:myorg/myproject/myrepo/skills/react
```

### URL đầy đủ {#full-urls}

```bash
# Định dạng hiện đại
skillshare install https://dev.azure.com/myorg/myproject/_git/myrepo

# Định dạng cũ (tự động chuẩn hóa thành dev.azure.com)
skillshare install https://myorg.visualstudio.com/myproject/_git/myrepo

# SSH
skillshare install git@ssh.dev.azure.com:v3/myorg/myproject/myrepo
```

## Đường dẫn cục bộ {#local-paths}

Cài đặt từ một thư mục trên hệ thống file của bạn:

```bash
# Đường dẫn tuyệt đối
skillshare install /home/user/my-skill

# Dạng viết tắt thư mục home
skillshare install ~/my-skill

# Đường dẫn tương đối
skillshare install ./local-skill

# Đường dẫn ổ đĩa Windows
skillshare install D:\skills\my-skill
```

Cài đặt cục bộ **sao chép** file. [`skillshare update`](../commands/update.md) có thể cập nhật bản sao từ đường dẫn ban đầu. Hãy lưu các chỉnh sửa của bản sao ở nơi khác trước khi cập nhật.

Một source bắt đầu bằng `-` hoặc chứa ký tự điều khiển sẽ bị từ chối, và URL `ssh://` mà user hoặc host bắt đầu bằng `-` cũng vậy, vì git sẽ đọc nó như một tùy chọn. Với thư mục cục bộ có tên bắt đầu bằng `-`, hãy thêm tiền tố `./`, ví dụ `skillshare install ./-my-skill`.

## Xác thực {#authentication}

### Khóa SSH (khuyến nghị cho repo riêng tư) {#ssh-keys-recommended-for-private-repos}

```bash
# Đảm bảo khóa SSH của bạn đã được nạp
ssh-add ~/.ssh/id_ed25519

# Cài đặt qua SSH
skillshare install git@github.com:company/private-skills.git
```

### HTTPS kèm token {#https-with-tokens}

Với URL HTTPS, git dùng trình trợ giúp thông tin xác thực (credential helper) bạn đã cấu hình:

```bash
# Cấu hình trình trợ giúp thông tin xác thực của git (một lần)
git config --global credential.helper store

# Hoặc dùng GH CLI cho GitHub
gh auth login

# Sau đó cài đặt như bình thường
skillshare install https://github.com/company/private-repo
```

### Azure DevOps kèm PAT {#azure-devops-with-pat}

Repo Azure DevOps dùng [Personal Access Token (PAT)](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops) để xác thực HTTPS:

```bash
export AZURE_DEVOPS_TOKEN=your_pat_here
skillshare install https://dev.azure.com/org/project/_git/repo
```

Hoặc dùng SSH (không cần token):

```bash
skillshare install git@ssh.dev.azure.com:v3/org/project/repo
```

:::tip Repo riêng tư
Nếu bạn gặp lỗi xác thực với HTTPS, hãy chuyển sang URL SSH. skillshare đặt `GIT_TERMINAL_PROMPT=0` để ngăn các lời nhắc nhập thông tin xác thực bị treo, nên xác thực HTTPS tương tác sẽ không hoạt động.
:::

## Tên miền GitLab tùy chỉnh {#custom-gitlab-domains}

Các máy chủ chứa `gitlab` hoặc `jihulab` trong tên (ví dụ: `gitlab.com`, `jihulab.com`, `onprem.gitlab.internal`) được tự động phát hiện và phân tích với hỗ trợ nhóm con lồng nhau.

Với các bản GitLab tự quản lý trên tên miền tùy chỉnh (ví dụ: `git.company.com`), hãy thêm tên máy chủ vào [`gitlab_hosts`](../targets/configuration.md#gitlab_hosts) trong cấu hình của bạn:

```yaml
gitlab_hosts:
  - git.company.com
```

Điều này cho skillshare biết cần coi toàn bộ đường dẫn URL là repo, khớp với hành vi nhóm con lồng nhau của GitLab.

**Không có cấu hình**, bạn có thể dùng `.git` để đánh dấu điểm kết thúc của đường dẫn repo:

```bash
# Cài đặt từ git.company.com/team/frontend/ui (toàn bộ đường dẫn là repo)
skillshare install git.company.com/team/frontend/ui.git
```


## Gitea và CNB {#gitea-and-cnb}

`gitea.com`, bất kỳ máy chủ nào có `gitea` trong tên, và `cnb.cool` đều được nhận diện. Đường dẫn được đọc dưới dạng `owner/repo`, và mọi thứ phía sau là thư mục con:

```bash
skillshare install https://gitea.com/owner/repo/skills/review
skillshare install https://cnb.cool/org/repo/skills
```

Với bản tự lưu trữ trên tên miền khác, hãy liệt kê tên máy chủ trong [`gitea_hosts`](../targets/configuration.md#gitea_hosts) hoặc [`cnb_hosts`](../targets/configuration.md#cnb_hosts). Repo riêng tư dùng [`GITEA_TOKEN`](./environment-variables.md#gitea_token) và [`CNB_TOKEN`](./environment-variables.md#cnb_token).

## Tên miền Azure DevOps tùy chỉnh {#custom-azure-domains}

Các mẫu Azure DevOps tích hợp sẵn khớp tự động với `dev.azure.com` và `*.visualstudio.com`.

Với các bản Azure DevOps Server tự lưu trữ trên tên miền tùy chỉnh, hãy thêm tên máy chủ vào [`azure_hosts`](../targets/configuration.md#azure_hosts) trong cấu hình của bạn:

```yaml
azure_hosts:
  - azuredevops.mycompany.com
```

Điều này cho skillshare biết cần định tuyến các URL có `/_git/` trên máy chủ đó qua bộ phân tích Azure DevOps, bộ này xây dựng đúng URL clone mà không nối thêm `.git`.

## Hỗ trợ nền tảng {#platform-support}

| Tính năng | GitHub | GitLab | Bitbucket | Gitea | GHE | Azure DevOps | AtomGit/Gitee |
|---------|--------|--------|-----------|-------|-----|--------------|---------------|
| Dạng viết tắt (`owner/repo`) | Có | Không | Không | Không | Có | Tiền tố `ado:` | Không |
| URL HTTPS đầy đủ | Có | Có | Có | Có | Có | Có | Có |
| URL SSH | Có | Có | Có | Có | Có | Có | Có |
| Thư mục con | Có | Có | Có | Có | Có | Có | Có |
| `skillshare search` | Có | Không | Không | Không | Không | Không | Không |

## Liên quan {#related}

- [Lệnh install](/docs/reference/commands/install) — đầy đủ tùy chọn và ví dụ cài đặt
