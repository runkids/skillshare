---
sidebar_position: 2
description: Các biến môi trường skillshare đọc cho cấu hình, giao diện web, máy chủ MCP, màu terminal, token Git, plugin, Git SSL/TLS, kiểm thử và thư mục home của các công cụ khác.
---

# Biến môi trường

Các biến môi trường làm thay đổi cách skillshare hoạt động. Các biến thuộc về công cụ khác, mà skillshare theo dõi để tìm file của chúng, được liệt kê tại [Biến của công cụ khác](#other-tools).

## Cấu hình

### SKILLSHARE_AUTO_UPDATE_CHECK {#skillshare_auto_update_check}

Ghi đè `updates.auto_check` toàn cục cho việc kiểm tra phiên bản phát hành tự động và thông báo.

```bash
SKILLSHARE_AUTO_UPDATE_CHECK=false skillshare status
```

**Mặc định:** `updates.auto_check` trong config.yaml, hoặc `true` khi chưa đặt.
Chấp nhận `true`/`false`, `1`/`0`, `t`/`f` và các biến thể chữ hoa/thường của boolean trong Go; giá trị rỗng hoặc không hợp lệ bị bỏ qua. Môi trường được ưu tiên mà không ghi lại cấu hình.
Thông báo phiên bản của CLI, giao diện web và ứng dụng desktop tương thích bị tắt khi giá trị là false;
việc kiểm tra và nâng cấp tường minh vẫn khả dụng. Ứng dụng GUI phải kế thừa biến này
khi được khởi chạy. Hỗ trợ trên desktop yêu cầu một bản phát hành ứng dụng bao gồm
[skillshare-app#126](https://github.com/runkids/skillshare-app/pull/126); chỉ nâng cấp
CLI không tắt kiểm tra trong các bản desktop cũ hơn. Xem [cập nhật](/docs/reference/commands/updates).

### SKILLSHARE_CONFIG

Ghi đè đường dẫn file cấu hình.

```bash
SKILLSHARE_CONFIG=~/custom-config.yaml skillshare status
```

**Mặc định:** `~/.config/skillshare/config.yaml`

---

### XDG_CONFIG_HOME

Ghi đè thư mục cấu hình cơ sở theo [Đặc tả thư mục cơ sở XDG](https://specifications.freedesktop.org/basedir/latest/).

```bash
export XDG_CONFIG_HOME=~/my-config
# skillshare sẽ dùng ~/my-config/skillshare/
```

**Hành vi mặc định:**

| Nền tảng | Mặc định |
|----------|---------|
| Linux | `~/.config/skillshare/` |
| macOS | `~/.config/skillshare/` |
| Windows | `%AppData%\skillshare\` |

**Ưu tiên:** `SKILLSHARE_CONFIG` > `XDG_CONFIG_HOME` > mặc định của nền tảng.

Một số target, chẳng hạn OpenCode và Crush, cũng giữ skill của chúng bên dưới thư mục này; xem [Các target dưới `~/.config`](../targets/supported-targets.md#targets-under-config).

:::note
Nếu bạn đặt `XDG_CONFIG_HOME` sau khi thiết lập ban đầu, hãy tự di chuyển thư mục `~/.config/skillshare/` hiện có tới vị trí mới.
Trong `sources:` của `config.yaml`, chỉ sửa những đường dẫn trỏ vào thư mục cũ. Chạy `skillshare sync -g` để cập nhật các liên kết toàn cục.
:::

---

### XDG_DATA_HOME

Ghi đè thư mục dữ liệu (backups, trash).

```bash
export XDG_DATA_HOME=~/my-data
# skillshare sẽ dùng ~/my-data/skillshare/backups/ và ~/my-data/skillshare/trash/
```

**Mặc định:** `~/.local/share/skillshare/`

---

### XDG_STATE_HOME

Ghi đè thư mục trạng thái (nhật ký thao tác, đăng ký dự án cục bộ trên máy và khóa thay đổi của chúng).

```bash
export XDG_STATE_HOME=~/my-state
# skillshare sẽ dùng ~/my-state/skillshare/logs/, ~/my-state/skillshare/projects/
```

**Mặc định:** `~/.local/state/skillshare/`

Khi chưa đặt, đăng ký dự án và khóa của chúng mặc định nằm tại `%LOCALAPPDATA%\skillshare\state` trên Windows. Hãy giữ ghi đè này cục bộ trên máy. Xem [đăng ký dùng chung và cục bộ](../commands/project.md#local-registrations).

---

### XDG_CACHE_HOME

Ghi đè thư mục bộ nhớ đệm (bộ nhớ đệm kiểm tra phiên bản, bộ nhớ đệm dist của giao diện).

```bash
export XDG_CACHE_HOME=~/my-cache
# skillshare sẽ dùng ~/my-cache/skillshare/
```

**Mặc định:** `~/.cache/skillshare/`

:::tip Tự động di chuyển
Từ v0.13.0, skillshare tuân theo Đặc tả thư mục cơ sở XDG cho backups, trash và nhật ký. Nếu bạn nâng cấp từ phiên bản cũ hơn, các thư mục này được tự động di chuyển từ `~/.config/skillshare/` tới vị trí XDG đúng của chúng trong lần chạy đầu tiên.
:::

---

### SKILLSHARE_GITLAB_HOSTS

Danh sách các hostname GitLab tự quản lý, phân tách bằng dấu phẩy, cần xử lý với hỗ trợ subgroup lồng nhau. Hữu ích trong CI/CD nơi bạn có thể không có file cấu hình.

```bash
SKILLSHARE_GITLAB_HOSTS=git.company.com,code.internal.io skillshare install git.company.com/team/frontend/ui
```

Khi cả biến môi trường và file cấu hình [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts) đều được đặt, giá trị của chúng được **hợp nhất** (loại bỏ trùng lặp). Các mục không hợp lệ (chứa scheme, đường dẫn, cổng, hoặc rỗng) bị bỏ qua lặng lẽ.

**Mặc định:** Không có (chỉ dùng giá trị trong file cấu hình)

---

### SKILLSHARE_AZURE_HOSTS

Danh sách các hostname Azure DevOps Server tự lưu trữ, phân tách bằng dấu phẩy.

```bash
SKILLSHARE_AZURE_HOSTS=azuredevops.mycompany.com,tfs.internal.io
```

Khi cả biến môi trường và file cấu hình [`azure_hosts`](/docs/reference/targets/configuration#azure_hosts) đều được đặt, giá trị của chúng được **hợp nhất** (loại bỏ trùng lặp). Các mục không hợp lệ trong biến môi trường bị bỏ qua lặng lẽ.

**Mặc định:** _(không có)_

### SKILLSHARE_GITEA_HOSTS

Danh sách các hostname Gitea tự lưu trữ, phân tách bằng dấu phẩy. Các host chứa `gitea` trong tên được nhận diện mà không cần biến này.

```bash
SKILLSHARE_GITEA_HOSTS=git.company.com,code.internal.io
```

Được hợp nhất với [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) của file cấu hình.

**Mặc định:** _(không có)_

### SKILLSHARE_CNB_HOSTS

Danh sách các hostname CNB tự lưu trữ, phân tách bằng dấu phẩy. `cnb.cool` được nhận diện mà không cần biến này.

```bash
SKILLSHARE_CNB_HOSTS=cnb.company.com
```

Được hợp nhất với [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts) của file cấu hình.

**Mặc định:** _(không có)_

---

## Giao diện web

### SKILLSHARE_UI_BASE_PATH

Đặt đường dẫn con URL để phục vụ dashboard web phía sau một reverse proxy.

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare skillshare ui --host 0.0.0.0 --no-open
```

Tương đương `--base-path /skillshare`. Flag được ưu tiên nếu cả hai đều được đặt.

**Mặc định:** Không có (dashboard được phục vụ tại gốc `/`)

Xem [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy) để biết ví dụ Nginx và Caddy.

### SKILLSHARE_UI_TRUSTED_ORIGINS

Các địa chỉ phân tách bằng dấu phẩy mà dashboard web trả lời, ngoài `localhost` và địa chỉ IP, chẳng hạn tên miền của một reverse proxy.

```bash
SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

Tương đương `--trusted-origin https://tools.example.com`. Khi flag được cung cấp, biến bị bỏ qua.

**Mặc định:** Không có

Xem [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy).

### SKILLSHARE_UI_HOST

Địa chỉ mà `skillshare ui start` gắn kết, và địa chỉ mà `skillshare ui stop` dừng.

```bash
SKILLSHARE_UI_HOST=0.0.0.0 skillshare ui start --no-open
```

`--host` được ưu tiên. `skillshare ui` thông thường không đọc biến này; hãy truyền `--host` ở đó. Khi biến này, `SKILLSHARE_UI_PORT` hoặc `SKILLSHARE_UI_BASE_PATH` được đặt, `start` và `stop` dùng các biến thay vì địa chỉ mà máy chủ nền gần nhất đã ghi lại.

**Mặc định:** `127.0.0.1`

### SKILLSHARE_UI_PORT

Cổng mà `skillshare ui start` lắng nghe, và cổng mà `skillshare ui stop` dừng.

```bash
SKILLSHARE_UI_PORT=8080 skillshare ui start
```

`--port` được ưu tiên. `skillshare ui` thông thường không đọc biến này; hãy truyền `--port` ở đó.

**Mặc định:** `19420`

### SKILLSHARE_HEADLESS

Đặt thành `1` ở nơi không có ai ngồi trước màn hình của máy chủ, chẳng hạn một host từ xa hoặc một container. Khi đó dashboard trả lời các nút mở trình quản lý file hoặc trình soạn thảo trên máy của máy chủ bằng một lỗi, thay vì mở một cửa sổ ở đó. Mọi giá trị khác không có tác dụng.

```bash
SKILLSHARE_HEADLESS=1 skillshare ui --host 0.0.0.0 --no-open
```

**Mặc định:** Không có

### VISUAL / EDITOR

Khi dashboard mở một file trong trình soạn thảo và chưa có trình soạn thảo nào được chọn, nó thử `$VISUAL`, rồi `$EDITOR`. Một giá trị có thể bao gồm đối số, chẳng hạn `code --wait`. Các trình soạn thảo terminal (`vi`, `vim`, `nvim`, `nano`, `pico`, `micro`, `hx`, `helix`) bị bỏ qua, vì dashboard không có terminal để chạy chúng.

```bash
export VISUAL="code --wait"
```

**Mặc định:** Khi không có giá trị dùng được, ứng dụng đầu tiên trong `code`, `cursor`, `zed`, `subl`, `windsurf` và `idea` tìm thấy trên `PATH`, rồi đến ứng dụng mặc định của hệ điều hành cho file.

---

## Máy chủ MCP {#mcp-server}

### SKILLSHARE_MCP_TOKEN

Token bearer mà các client HTTP phải gửi tới [`skillshare mcp serve --http`](/docs/reference/commands/mcp#serve-skills-over-mcp). Nó bắt buộc khi địa chỉ không phải địa chỉ loopback. Khi được đặt, mọi yêu cầu đều phải mang theo nó.

```bash
SKILLSHARE_MCP_TOKEN=change-me skillshare mcp serve --http 0.0.0.0:8765 \
  --tls-cert cert.pem --tls-key key.pem
```

**Mặc định:** Không có

---

## Màu terminal {#terminal-colors}

### SKILLSHARE_THEME

Bảng màu của đầu ra CLI và TUI: `light`, `dark` hoặc `auto`. Với `auto`, một giá trị không xác định, hoặc không đặt gì, skillshare hỏi terminal về màu nền của nó và chờ tối đa 300 mili giây để nhận câu trả lời. Khi không có câu trả lời, nó đọc màu nền từ `COLORFGBG` nếu biến đó được đặt, nếu không sẽ dùng `dark`. Khi đặt `light` hoặc `dark`, nó không hỏi. [`doctor`](/docs/reference/commands/doctor) báo cáo giao diện đang dùng.

```bash
export SKILLSHARE_THEME=light
```

**Mặc định:** `auto`

### NO_COLOR

Mọi giá trị không rỗng đều tắt màu, như [no-color.org](https://no-color.org/) định nghĩa. Nó được ưu tiên hơn `SKILLSHARE_THEME`.

```bash
NO_COLOR=1 skillshare status
```

### CI / TERM

Ngoài Windows, skillshare chỉ hỏi terminal về màu nền của nó khi stdin và stdout là terminal, `CI` không được đặt, và `TERM` không rỗng cũng không phải `dumb`. Nếu không, khi không có `SKILLSHARE_THEME`, nó dùng bảng màu `dark`. Dưới screen hoặc tmux (`TERM` bắt đầu bằng `screen` hoặc `tmux`) nó không hỏi, và chỉ đọc `COLORFGBG`.

---

## GitHub API

### GITHUB_TOKEN

Token truy cập cá nhân của GitHub.

Token của nhà cung cấp chỉ được gửi qua HTTPS trên cổng mặc định (hoặc 443): `github.com`, `gitlab.com`, `bitbucket.org`, `dev.azure.com`, `*.visualstudio.com`, `gitea.com`, và `cnb.cool`. Gitea/CNB tự lưu trữ yêu cầu hostname chính xác trong `gitea_hosts`/`cnb_hosts`, ngay cả khi tên của nó chứa tên nhà cung cấp. Đối với GitHub/GitLab tự lưu trữ hoặc các host khác, hãy dùng trình trợ giúp thông tin xác thực Git theo phạm vi host, hoặc chỉ đặt `SKILLSHARE_GIT_TOKEN` cho lần gọi dự định. Phương án dự phòng chung đó có thể được gửi tới **bất kỳ nguồn HTTPS nào**; tên trông giống nhà cung cấp không cấp quyền cho token của nhà cung cấp.

**Dùng cho:**
- Yêu cầu GitHub API (`skillshare search`, `skillshare install`)
- **Xác thực clone Git** — tự động chèn khi cài đặt repo riêng tư qua HTTPS

**Tạo token:**
1. Truy cập https://github.com/settings/tokens
2. Tạo token mới (classic)
3. Phạm vi: `repo` cho repo riêng tư, không cần cho repo công khai
4. Sao chép token

Tài liệu chính thức: [Quản lý token truy cập cá nhân của bạn](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)

**Cách dùng:**
```bash
export GITHUB_TOKEN=ghp_your_token_here
skillshare install https://github.com/org/private-skills.git --track
```

**Windows:**
```powershell
# Phiên hiện tại
$env:GITHUB_TOKEN = "ghp_your_token"

# Lâu dài
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

### GH_TOKEN

Biến token GitHub thay thế. Được [GitHub CLI (`gh`)](https://cli.github.com/) sử dụng và được skillshare nhận diện làm phương án dự phòng.

**Thứ tự phân giải token:** `GITHUB_TOKEN` → `GH_TOKEN` → `gh auth token`

Nếu bạn đã dùng `gh` và đã xác thực qua `gh auth login`, skillshare tự động lấy token — không cần biến môi trường bổ sung.

```bash
export GH_TOKEN=ghp_your_token_here
skillshare search "react patterns"
```

---

## Xác thực Git {#git-authentication}

Các biến này bật xác thực HTTPS cho repo riêng tư. Khi được đặt, skillshare tự động chèn token trong lúc `install` và `update` — không cần sửa URL.

Xem [Repo riêng tư](/docs/reference/commands/install#private-repositories) để biết chi tiết và ví dụ CI/CD.


### GITLAB_TOKEN

Token truy cập cá nhân GitLab hoặc token job CI. Dùng cho việc clone HTTPS các repo riêng tư lưu trữ trên GitLab.

**Tạo token:**
1. Truy cập https://gitlab.com/-/user_settings/personal_access_tokens
2. Thêm token mới
3. Phạm vi: `read_repository` (chỉ pull) hoặc `read_repository` + `write_repository` (push & pull)
4. Sao chép token (tiền tố `glpat-`)

Tài liệu chính thức: [Tổng quan về token](https://docs.gitlab.com/security/tokens/)

:::warning Các loại token
Chỉ **Personal Access Token** (`glpat-`) và **Project/Group Access Token** mới hoạt động cho thao tác git. Feed Token (`glft-`) **không** có quyền truy cập git.
:::

```bash
export GITLAB_TOKEN=glpat-xxxxxxxxxxxxxxxxxxxx
skillshare install https://gitlab.com/org/skills.git --track
```

**Windows:**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxxxxxxxxxxxxxxxxxx"
```

### BITBUCKET_TOKEN

Token truy cập repo Bitbucket, hoặc mật khẩu ứng dụng. Dùng cho việc clone HTTPS các repo riêng tư lưu trữ trên Bitbucket.

**Tạo token (token truy cập repo):**
1. Truy cập Repository → Settings → Access tokens
2. Tạo token với quyền **Read** (chỉ pull) hoặc **Read + Write** (push & pull)
3. Sao chép token — tự động dùng `x-token-auth` (không cần tên người dùng)

**Tạo token (mật khẩu ứng dụng):**
1. Truy cập https://bitbucket.org/account/settings/app-passwords/
2. Tạo mật khẩu ứng dụng với **Repositories: Read** (chỉ pull) hoặc **Repositories: Read + Write** (push & pull)
3. Cũng đặt `BITBUCKET_USERNAME` (hoặc đưa nó vào URL dưới dạng `https://<username>@bitbucket.org/...`)

Tài liệu chính thức: [Token truy cập](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

**Windows:**
```powershell
$env:BITBUCKET_USERNAME = "your_bitbucket_username"
$env:BITBUCKET_TOKEN = "your_app_password"
```

### BITBUCKET_USERNAME

Tên người dùng Bitbucket dùng cùng `BITBUCKET_TOKEN` khi token đó là mật khẩu ứng dụng.

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### AZURE_DEVOPS_TOKEN

Token truy cập cá nhân Azure DevOps (PAT). Dùng cho việc clone HTTPS các repo riêng tư lưu trữ trên Azure DevOps.

**Tạo token:**
1. Truy cập `https://dev.azure.com/{org}/_usersSettings/tokens`
2. Chọn **+ New Token**
3. Phạm vi: **Code → Read** (chỉ pull) hoặc **Code → Read & Write** (push & pull)
4. Sao chép token (chuỗi 84 ký tự với chữ ký `AZDO`)

Tài liệu chính thức: [Sử dụng token truy cập cá nhân](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

```bash
export AZURE_DEVOPS_TOKEN=your_pat_here
skillshare install https://dev.azure.com/org/project/_git/repo --track
```

**Windows:**
```powershell
$env:AZURE_DEVOPS_TOKEN = "your_pat_here"
```

### GITEA_TOKEN

Token truy cập Gitea. Dùng cho việc clone HTTPS các repo riêng tư trên `gitea.com` và Gitea tự lưu trữ, và cho Gitea Contents API khi một thư mục con được cài đặt mà không clone đầy đủ.

**Tạo token:**
1. Trong Gitea, truy cập **Settings → Applications**
2. Tạo token mới
3. Quyền: `repository: Read` (chỉ pull) hoặc `repository: Read and Write` (push & pull)

```bash
export GITEA_TOKEN=your_token
skillshare install https://gitea.com/org/skills.git --track
```

**Windows:**
```powershell
$env:GITEA_TOKEN = "your_token"
```

Gitea tự lưu trữ yêu cầu hostname chính xác trong [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) để cấp quyền cho `GITEA_TOKEN`, ngay cả khi tên chứa `gitea`. Xác thực nhà cung cấp yêu cầu HTTPS trên cổng mặc định hoặc 443.

### CNB_TOKEN

Token truy cập [CNB](https://cnb.cool) với quyền đọc trên repo. Dùng cho việc clone HTTPS các repo riêng tư trên `cnb.cool` và CNB tự lưu trữ.

```bash
export CNB_TOKEN=your_token
skillshare install https://cnb.cool/org/skills --track
```

**Windows:**
```powershell
$env:CNB_TOKEN = "your_token"
```

Một bản triển khai riêng tư trên tên miền khác cần [`cnb_hosts`](/docs/reference/targets/configuration#cnb_hosts).

### SKILLSHARE_GIT_TOKEN

Token dự phòng chung cho mọi host git HTTPS. Dùng khi không có token riêng cho nền tảng nào được đặt.

```bash
export SKILLSHARE_GIT_TOKEN=your_token
skillshare install https://git.example.com/org/skills.git --track
```

**Windows:**
```powershell
$env:SKILLSHARE_GIT_TOKEN = "your_token"
```

**Ưu tiên token:** Riêng cho nền tảng (`GITHUB_TOKEN`, `GITLAB_TOKEN`, `BITBUCKET_TOKEN`, `AZURE_DEVOPS_TOKEN`, `GITEA_TOKEN`, `CNB_TOKEN`) > `SKILLSHARE_GIT_TOKEN`.

---

## Plugin và hook {#plugins}

### SKILLSHARE_CODEX_CLI

Codex CLI mà [các lệnh plugin](/docs/reference/commands/plugin) và [`skillshare run`](/docs/reference/commands/run) dùng, chỉ trên máy này. Hãy đặt khi Skillshare không tự tìm thấy Codex. Nó được đọc từ môi trường, vì vậy một `config.yaml` dùng chung giữa macOS và Windows không cần một đường dẫn sai trên hệ còn lại.

Khi không có biến này, Skillshare chạy `codex` từ `PATH`, rồi thử các vị trí sau:

| Hệ điều hành | Vị trí |
|---|---|
| macOS | `/opt/homebrew/bin/codex`, `/usr/local/bin/codex`, và CLI bên trong ứng dụng Codex (`ChatGPT.app` hoặc `Codex.app` trong `/Applications` hoặc `~/Applications`) |
| Windows | `%LOCALAPPDATA%\Programs\OpenAI\Codex\bin\codex.exe` từ trình cài đặt PowerShell chính thức, rồi CLI mà ứng dụng Codex cài đặt, `%LOCALAPPDATA%\OpenAI\Codex\bin\<version>\codex.exe` (bản mới nhất) |

```bash
export SKILLSHARE_CODEX_CLI=/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin/codex
```

**Windows:**
```powershell
$env:SKILLSHARE_CODEX_CLI = "C:\Tools\codex.exe"
```

Một [target tài khoản](/docs/reference/commands/plugin#accounts) có `cli` riêng sẽ giữ `cli` đó.

### SKILLSHARE_OPENCODE_CLI

OpenCode CLI mà [các lệnh plugin](/docs/reference/commands/plugin), [hook](/docs/reference/commands/hooks) và [`skillshare run`](/docs/reference/commands/run) dùng, chỉ trên máy này. Tất cả đều hỏi phiên bản của nó để chọn giữa OpenCode v1 và v2. Hãy đặt khi Skillshare không tự tìm thấy OpenCode, chẳng hạn đối với một AppImage. Nó được đọc từ môi trường, vì vậy một `config.yaml` dùng chung giữa các máy không cần đường dẫn riêng cho từng máy.

Khi không có biến này, Skillshare chạy `opencode` từ `PATH`, rồi thử CLI mà OpenCode Desktop đóng kèm, theo thứ tự này: ứng dụng ổn định trước, rồi Beta và Dev, rồi các thư mục mà các bản phát hành trước đã cài đặt vào:

| Hệ điều hành | Vị trí |
|---|---|
| macOS | `OpenCode.app`, `OpenCode Beta.app` hoặc `OpenCode Dev.app` trong `/Applications` hoặc `~/Applications`, tại `Contents/Resources/opencode-cli` (các bản phát hành trước: `Contents/MacOS/opencode-cli`) |
| Windows | `%LOCALAPPDATA%\Programs\ai.opencode.desktop\resources\opencode-cli.exe`, với `.beta` hoặc `.dev` sau ID ứng dụng cho các kênh còn lại (các bản phát hành trước: `%LOCALAPPDATA%\Programs\@opencodedesktop\resources\opencode-cli.exe`, hoặc `opencode-cli.exe` trong `%LOCALAPPDATA%\OpenCode`, `OpenCode Beta` hoặc `OpenCode Dev`) |
| Linux | `/opt/OpenCode/resources/opencode-cli` từ gói deb hoặc rpm, `/opt/OpenCode Beta/…` hoặc `/opt/OpenCode Dev/…` cho các kênh còn lại (các bản phát hành trước: `/usr/bin/opencode-cli`) |

```bash
export SKILLSHARE_OPENCODE_CLI=/path/to/opencode-cli
```

**Windows:**
```powershell
$env:SKILLSHARE_OPENCODE_CLI = "C:\Tools\opencode.exe"
```

Một target tài khoản có `cli` riêng, cho [plugin](/docs/reference/commands/plugin#accounts) hoặc [hook](/docs/reference/commands/hooks#accounts), sẽ giữ `cli` đó.

---

## Lưu trữ HTTPS {#archive-limits}

Giới hạn cho [skill được cài đặt từ URL lưu trữ HTTPS](/docs/reference/commands/install#https-zip-archives). Mỗi biến nhận một số nguyên dương; mọi giá trị khác giữ nguyên mặc định, và giá trị trên `1099511627776` (1 TiB) được tính là giá trị đó. Các giá trị mặc định khớp với CLI `skills` của Vercel.

### SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES

Kích thước tải xuống lưu trữ lớn nhất, tính bằng byte. Mặc định `10485760` (10 MiB).

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES

Tổng kích thước lớn nhất của các file đã giải nén, tính bằng byte. Mặc định `26214400` (25 MiB).

### SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES

Số mục tối đa một kho lưu trữ có thể chứa. Mặc định `1000`.

```bash
SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES=52428800 skillshare install https://host/large-pack.zip
```

---

## Git SSL / TLS {#git-ssl--tls}

Các biến môi trường Git tiêu chuẩn này được truyền qua mọi thao tác git. Chúng hữu ích cho các máy chủ Git tự lưu trữ (GitLab, Gitea, v.v.) có chứng chỉ tự ký hoặc CA nội bộ.

### GIT_SSL_CAINFO

Đường dẫn tới một gói chứng chỉ CA tùy chỉnh. Dùng khi máy chủ Git tự lưu trữ của bạn dùng chứng chỉ được ký bởi một CA nội bộ.

```bash
export GIT_SSL_CAINFO=/path/to/ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

### GIT_SSL_NO_VERIFY

Tắt hoàn toàn việc kiểm chứng chứng chỉ SSL. Dùng như biện pháp cuối cùng khi việc thiết lập chứng chỉ CA không khả thi.

:::warning Rủi ro bảo mật
Tắt kiểm chứng SSL khiến kết nối dễ bị tấn công man-in-the-middle. Hãy ưu tiên `GIT_SSL_CAINFO` với một gói CA đúng chuẩn, hoặc dùng SSH thay vào đó.
:::

```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**Thay thế: dùng SSH để tránh SSL hoàn toàn:**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

### GIT_SSH_COMMAND

Lệnh SSH của Git, được truyền qua git như các biến ở trên, cho một khóa hoặc proxy tùy chỉnh.

```bash
GIT_SSH_COMMAND="ssh -i ~/.ssh/skills_key" skillshare install git@github.com:org/skills.git --track
```

Khi không được đặt, việc kiểm tra remote của [`init --remote`](/docs/reference/commands/init) chạy `ssh -o BatchMode=yes -o ConnectTimeout=8`, vì vậy khóa bị thiếu sẽ thất bại trong vài giây thay vì chờ mật khẩu khóa.

---

## Kiểm thử

### SKILLSHARE_TEST_BINARY

Ghi đè đường dẫn binary CLI cho kiểm thử tích hợp.

```bash
SKILLSHARE_TEST_BINARY=/path/to/skillshare go test ./tests/integration
```

**Mặc định:** `bin/skillshare` trong thư mục gốc dự án

---

## Biến của công cụ khác {#other-tools}

Các biến này thuộc về các công cụ mà skillshare sync tới. Hãy đặt chúng như mỗi công cụ hướng dẫn; skillshare đọc chúng để tìm các file mà công cụ đó dùng.

| Biến | Công cụ | skillshare làm gì |
|----------|------|----------------------|
| `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `OPENCODE_CONFIG_DIR`, `PI_CODING_AGENT_DIR`, `GROK_HOME`, `COPILOT_HOME` và các home Agent khác | Claude Code, Codex, OpenCode, Pi, Oh My Pi, Grok, Copilot và các công cụ khác | Ghi các file MCP và hook toàn cục của Agent đó vào home mà biến nêu tên; [đích gốc](/docs/reference/commands/mcp#native-destinations) liệt kê chúng. Đối với Claude Code, Codex, OpenCode, Pi và Oh My Pi, một giá trị khớp với [`config_dir` của một tài khoản đã khai báo](/docs/reference/targets/configuration#agent-config-dir) sẽ để target thông thường ở home mặc định của nó. Với các công cụ trong [bảng này](/docs/reference/targets/supported-targets#tool-folder-variables), skill, agent và file hướng dẫn cũng đi theo biến |
| `OPENCODE_CONFIG`, `OPENCODE_CONFIG_CONTENT` | OpenCode | Sync [plugin](/docs/reference/commands/plugin) toàn cục theo một `OPENCODE_CONFIG` tuyệt đối. Sync plugin dự án từ chối khi `OPENCODE_CONFIG` hoặc `OPENCODE_CONFIG_DIR` được đặt, và sync plugin từ chối khi `OPENCODE_CONFIG_CONTENT` được đặt. [Hook](/docs/reference/commands/hooks) từ chối quản lý đăng ký OpenCode khi `OPENCODE_CONFIG` hoặc `OPENCODE_CONFIG_CONTENT` được đặt |
| `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS`, `OPENCODE_DISABLE_CLAUDE_CODE`, `OPENCODE_DISABLE_EXTERNAL_SKILLS` | OpenCode | Ngừng tính các thư mục mà OpenCode khi đó bỏ qua, chẳng hạn `~/.claude/skills` và `.claude/skills`, là thư mục OpenCode đọc; [`doctor`](/docs/reference/commands/doctor) báo cáo chúng |
| `PI_CODING_AGENT_SESSION_DIR` | Pi | [`analyze`](/docs/reference/commands/analyze#skill-usage) cũng tính các lần tải skill trong nhật ký phiên Pi mà thư mục tuyệt đối này chứa |
| `PI_CONFIG_DIR`, `PI_CODING_AGENT_DIR` | Oh My Pi | Chặn [quản lý plugin](/docs/reference/commands/plugin) OMP; một hồ sơ có tên bỏ qua `PI_CODING_AGENT_DIR` |
| `OMP_PROFILE`, `PI_PROFILE` | Oh My Pi | Chọn hồ sơ có tên mà [quản lý plugin](/docs/reference/commands/plugin) OMP dùng kho plugin của nó (`OMP_PROFILE` thắng khi được định nghĩa) |
| `PI_CONFIG_FILES` | Oh My Pi | Báo cáo những tiện ích mở rộng OMP nào được bật là không xác định, vì các lớp phủ cấu hình có thể thay đổi điều đó |
| `XDG_DATA_HOME` | Muse Code | Muse giữ plugin đã cài đặt dưới `$XDG_DATA_HOME/muse`. Skillshare gắn các [plugin](/docs/reference/commands/plugin) nó đã cài đặt ở đó với thư mục đó, vì vậy sau khi biến thay đổi, nó chặn chúng cho tới khi bạn đặt lại. [`data_dir`](/docs/reference/targets/configuration#agent-config-dir) của một tài khoản Muse được đặt thành `XDG_DATA_HOME` chỉ cho tài khoản đó; trong khi biến trỏ tới kho của một tài khoản, target `muse` thông thường bị chặn |
| Biến chọn tài khoản | Claude Code, Codex, OpenCode, Pi, Oh My Pi, Muse Code | [`skillshare run`](/docs/reference/commands/run#accounts) đặt biến này cho Agent mà nó khởi động |
| `HERDR_APP_HOME` | Herdr | Home của target [`herdr-app`](/docs/reference/commands/plugin), thay vì `~/.config/herdr-app` |
| `OPENCODE_CONFIG_DIR`, `KILO_CONFIG_DIR`, `GOOSE_PATH_ROOT`, `CRUSH_SKILLS_DIR` | OpenCode, Kilo Code, Goose, Crush | Skill, agent và file chỉ dẫn toàn cục, cùng `config.yaml` MCP của Goose, đi tới nơi công cụ đọc chúng; xem [biến thư mục riêng của mỗi công cụ](/docs/reference/targets/supported-targets#tool-folder-variables) |
| `CLAW_CONFIG_HOME` | Claw Code | Skill toàn cục đi tới `<CLAW_CONFIG_HOME>/skills`; xem [các target được hỗ trợ](/docs/reference/targets/supported-targets) |
| `DSH_HOME` | DeepSeek Harness | Skill toàn cục đi tới `<DSH_HOME>/skills`, và dashboard đọc [các máy chủ MCP của nó](/docs/reference/commands/mcp#deepseek-harness) ở đó; xem [các target được hỗ trợ](/docs/reference/targets/supported-targets) |
| `GLAB_CONFIG_DIR` | GitLab Duo | Skill toàn cục đi tới `<GLAB_CONFIG_DIR>/skills`; xem [các target được hỗ trợ](/docs/reference/targets/supported-targets) |
| `GIT_CONFIG_GLOBAL` | Git | [Hook Git](/docs/reference/commands/hooks#git-hooks) thêm include của chúng vào file này thay vì cấu hình Git toàn cục thông thường |

---

## Ví dụ sử dụng

### Ghi đè tạm thời

```bash
# Một lệnh duy nhất
SKILLSHARE_CONFIG=/tmp/test-config.yaml skillshare status

# Nhiều lệnh
export SKILLSHARE_CONFIG=/tmp/test-config.yaml
skillshare status
skillshare list
unset SKILLSHARE_CONFIG
```

### Thiết lập lâu dài (macOS/Linux)

Thêm vào `~/.bashrc` hoặc `~/.zshrc`:
```bash
export GITHUB_TOKEN="ghp_your_token_here"
```

### Thiết lập lâu dài (Windows)

```powershell
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

---

## Tóm tắt

| Biến | Mục đích | Mặc định |
|----------|---------|---------|
| `SKILLSHARE_AUTO_UPDATE_CHECK` | Kiểm tra phiên bản phát hành tự động | `updates.auto_check`, hoặc `true` |
| `SKILLSHARE_CONFIG` | Đường dẫn file cấu hình | `~/.config/skillshare/config.yaml` |
| `SKILLSHARE_UI_BASE_PATH` | Đường dẫn con giao diện web cho reverse proxy | Không có |
| `SKILLSHARE_UI_TRUSTED_ORIGINS` | Địa chỉ giao diện web ngoài localhost và IP (phân tách bằng dấu phẩy) | Không có |
| `SKILLSHARE_UI_HOST` | Địa chỉ cho `ui start` và `ui stop` | `127.0.0.1` |
| `SKILLSHARE_UI_PORT` | Cổng cho `ui start` và `ui stop` | `19420` |
| `SKILLSHARE_HEADLESS` | `1` ngăn dashboard mở trình quản lý file hoặc trình soạn thảo | Không có |
| `VISUAL`, `EDITOR` | Trình soạn thảo mà dashboard mở file trong đó | Các trình soạn thảo đã biết trên `PATH`, rồi mặc định của hệ thống |
| `SKILLSHARE_MCP_TOKEN` | Token bearer cho `mcp serve --http` | Không có |
| `SKILLSHARE_THEME` | Bảng màu CLI và TUI (`light`, `dark`, `auto`) | `auto` |
| `NO_COLOR` | Tắt màu | Không có |
| `SKILLSHARE_GITLAB_HOSTS` | Hostname GitLab tùy chỉnh (phân tách bằng dấu phẩy) | Không có |
| `SKILLSHARE_AZURE_HOSTS` | Hostname Azure DevOps Server tùy chỉnh (phân tách bằng dấu phẩy) | Không có |
| `SKILLSHARE_GITEA_HOSTS` | Hostname Gitea tùy chỉnh (phân tách bằng dấu phẩy) | Không có |
| `SKILLSHARE_CNB_HOSTS` | Hostname CNB tùy chỉnh (phân tách bằng dấu phẩy) | Không có |
| `XDG_CONFIG_HOME` | Thư mục cấu hình cơ sở | `~/.config` (Linux/macOS), `%AppData%` (Windows) |
| `XDG_DATA_HOME` | Thư mục dữ liệu (backups, trash) | `~/.local/share` |
| `XDG_STATE_HOME` | Thư mục trạng thái (nhật ký, đăng ký dự án cục bộ và khóa) | `~/.local/state` |
| `XDG_CACHE_HOME` | Thư mục bộ nhớ đệm (kiểm tra phiên bản, giao diện) | `~/.cache` |
| `GITHUB_TOKEN` | GitHub API + xác thực clone git | Không có |
| `GH_TOKEN` | GitHub API (dự phòng cho `GITHUB_TOKEN`) | Không có |
| `GITLAB_TOKEN` | Xác thực clone git GitLab | Không có |
| `BITBUCKET_TOKEN` | Xác thực clone git Bitbucket | Không có |
| `BITBUCKET_USERNAME` | Tên người dùng Bitbucket cho xác thực mật khẩu ứng dụng | Không có |
| `AZURE_DEVOPS_TOKEN` | Xác thực clone git Azure DevOps | Không có |
| `GITEA_TOKEN` | Xác thực clone git Gitea + Contents API | Không có |
| `CNB_TOKEN` | Xác thực clone git CNB + contents API | Không có |
| `SKILLSHARE_GIT_TOKEN` | Xác thực clone git chung (dự phòng) | Không có |
| `SKILLSHARE_CODEX_CLI` | Codex CLI cho các lệnh plugin và `skillshare run` trên máy này | `codex` trên `PATH`, rồi các vị trí cài đặt đã biết |
| `SKILLSHARE_OPENCODE_CLI` | OpenCode CLI cho các lệnh plugin, hook và `skillshare run` trên máy này | `opencode` trên `PATH`, rồi OpenCode Desktop |
| `SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES` | Kích thước tải xuống lưu trữ HTTPS lớn nhất, tính bằng byte | `10485760` (10 MiB) |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES` | Kích thước đã giải nén lớn nhất của một kho lưu trữ HTTPS, tính bằng byte | `26214400` (25 MiB) |
| `SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES` | Số mục tối đa trong một kho lưu trữ HTTPS | `1000` |
| `GIT_SSL_CAINFO` | Đường dẫn gói chứng chỉ CA tùy chỉnh | Mặc định của hệ thống |
| `GIT_SSL_NO_VERIFY` | Tắt kiểm chứng chứng chỉ SSL | `false` |
| `GIT_SSH_COMMAND` | Lệnh SSH cho git | Mặc định của Git; chế độ batch cho kiểm tra `init --remote` |
| `SKILLSHARE_TEST_BINARY` | Đường dẫn binary kiểm thử | `bin/skillshare` |

---

## Liên quan

- [Cấu hình](/docs/reference/targets/configuration) — Tham chiếu file cấu hình
- [Sự cố Windows](/docs/troubleshooting/windows) — Thiết lập môi trường Windows
