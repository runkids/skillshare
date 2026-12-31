---
sidebar_position: 4
description: Xây dựng và host một chỉ mục skillshare-hub.json làm danh mục skill của tổ chức để đồng đội tìm kiếm và cài từ đó mà không cần GitHub API hay token.
---

# Hướng dẫn Hub Index

Xây dựng danh mục skill tập trung cho tổ chức của bạn — không cần GitHub API hay token.

## Vì sao dùng Hub Index?

Hub index là một file JSON (`skillshare-hub.json`) liệt kê skill với tên, mô tả và source của chúng. Host nó nội bộ và mọi thành viên đều có thể tìm kiếm và cài skill từ đó.

| Trường hợp sử dụng | Tìm kiếm GitHub | Hub Index |
|----------|--------------|-----------|
| Danh mục skill toàn tổ chức | Không | **Có** |
| Skill riêng/nội bộ | Không | **Có** |
| Môi trường air-gapped / chỉ VPN | Không | **Có** |
| Tập skill được tuyển chọn, phê duyệt | Không | **Có** |
| Không cần token GitHub | Không | **Có** |

Để xem ví dụ thực tế, xem phần [Hub công khai](#public-hub).

## Bắt đầu nhanh

### 1. Xây dựng chỉ mục

```bash
# Từ skill toàn cục của bạn
skillshare hub index

# Từ một dự án
skillshare hub index -p

# Đầu ra: <source>/skillshare-hub.json
```

### 2. Tìm kiếm trong chỉ mục

```bash
# File cục bộ
skillshare search react --hub ./skillshare-hub.json

# URL từ xa
skillshare search react --hub https://internal.corp/skills/skillshare-hub.json

# Duyệt mọi skill (không truy vấn)
skillshare search --hub ./skillshare-hub.json --json
```

### 3. Cài từ kết quả

Luồng tìm kiếm tương tác hoạt động giống tìm kiếm GitHub — chọn một skill và nó sẽ được cài.

## Bổ sung thông tin audit

Thêm điểm rủi ro bảo mật vào chỉ mục để đồng đội thấy độ an toàn của skill trong nháy mắt:

```bash
# Xây dựng chỉ mục với điểm audit
skillshare hub index --audit

# Kết hợp với metadata đầy đủ
skillshare hub index --full --audit
```

Khi dùng `--audit`, mỗi skill được quét bằng rules của `skillshare audit` và chỉ mục bao gồm `riskScore` (0–100), `riskLabel` (clean/low/medium/high/critical) và dấu thời gian `auditedAt`. Skill quét thất bại được đưa vào mà không có trường rủi ro.

Kết quả tìm kiếm từ chỉ mục đã audit hiển thị huy hiệu rủi ro:

```
  1. safe-skill               owner/repo/safe-skill         [clean]
  2. risky-skill              owner/repo/risky-skill        [high]
```

## Chiến lược chia sẻ

### Chia sẻ file (đơn giản nhất)

Sao chép file chỉ mục tới một vị trí dùng chung:

```bash
skillshare hub index -o /shared/team/skillshare-hub.json
```

Đồng đội tìm kiếm bằng:
```bash
skillshare search --hub /shared/team/skillshare-hub.json
```

### Máy chủ HTTP

Tạo chỉ mục cục bộ, rồi tải nó lên nơi host của bạn:

```bash
# Bước 1: Tạo
skillshare hub index -o ./skillshare-hub.json

# Bước 2: Tải lên (dùng phương pháp bạn thích)
scp ./skillshare-hub.json server:/var/www/skills/
# hoặc: aws s3 cp ./skillshare-hub.json s3://my-bucket/
# hoặc: rsync, FTP, v.v.
```

Đồng đội tìm kiếm bằng:
```bash
skillshare search --hub https://skills.company.com/skillshare-hub.json
```

### Git Repository

Commit chỉ mục vào một repo dùng chung để đồng đội có thể pull nó:

```bash
skillshare hub index -o ./skillshare-hub.json
git add skillshare-hub.json && git commit -m "Update skill index"
git push
```

Đồng đội có thể tìm kiếm qua raw URL, qua SSH, hoặc bằng cách clone cục bộ:
```bash
# Qua raw URL
skillshare search --hub https://raw.githubusercontent.com/team/skills/main/skillshare-hub.json

# Qua SSH — clone repo và đọc chỉ mục (không cần clone thủ công)
skillshare search --hub git@github.com:team/skills.git
skillshare search --hub git@ghe.corp.com:team/skills.git//hubs/team.json

# Hoặc clone và tìm kiếm cục bộ
git pull
skillshare search --hub ./skillshare-hub.json
```

:::tip Repo riêng & GitHub Enterprise
Source hub SSH được clone bằng SSH agent/khóa của bạn, nên chúng hoạt động cho repo riêng và host GitHub Enterprise (GHE) nơi raw URL HTTPS chuyển hướng tới trang đăng nhập. Đường dẫn chỉ mục trong repo lấy từ hậu tố `//path` và mặc định là `skillshare-hub.json` ở thư mục gốc repo. Cả URL dạng scp (`git@host:org/repo.git`) và dạng scheme (`ssh://git@host/org/repo.git`) đều dùng được. Lưu nó một lần bằng [`hub add`](/docs/reference/commands/hub#hub-add) để tìm kiếm theo nhãn thay thế.

Khi một hub GitHub/GHE được tải qua SSH, source skill có tiền tố miền cùng host thừa hưởng danh tính SSH của hub. Ví dụ, URL hub `acme@acme.ghe.com:Org/skills.git//hubs/team.json` cho phép một source mục `acme.ghe.com/Org/skills/skills/reviewer` cài qua SSH. Nếu hub được tải qua HTTP, một file cục bộ, hoặc một host khác, source có tiền tố miền vẫn là source HTTPS. Mục `github.com` được ghim vào một nhánh, tag hoặc commit, như `github.com/Org/skills/tree/v1.2.0/skills/reviewer`, giữ nguyên URL HTTPS, vì URL SSH không thể chỉ định ref. Nếu bạn chỉ có quyền truy cập SSH, hãy cài bằng `--branch` thay thế: `skillshare install git@github.com:Org/skills.git//skills/reviewer --branch v1.2.0`.
:::

## Web dashboard

### Tạo Hub mà không viết JSON

Mở **Skills → Hubs** trong dashboard (`skillshare ui`), rồi chọn **Thêm hoặc tạo Hub → Tạo Hub mới**. Hub mới mở để chỉnh sửa.

1. Đặt **Tên** và **Mô tả** tùy chọn cho Hub. Tên trở thành `--label` của lệnh `skillshare hub add` bạn chia sẻ; cả hai đều không nằm trong chỉ mục đã xuất.
2. Chọn **Thêm skill**. Trên **Dán URL**, nhập **Git URL**, chọn **Tìm**, chọn một **Phiên bản**, và chọn các skill cần thêm. Trường **Git URL** cũng liệt kê các source git mà skill đã cài của bạn đến từ đó; chọn một source sẽ tìm skill của nó tại nhánh chúng được cài từ đó. Trên **Đã cài**, chọn skill đã cài trên máy này. Hoặc chọn **Không tìm thấy? Tự nhập source** để thêm một hàng trống.
3. Chỉnh sửa **Tên**, **Source** và **Phiên bản** của từng skill. Ví dụ, `runkids/demo-skills/skills/pdf` xác định một skill bên trong một repository từ xa. Mở rộng một hàng để xem **Mô tả skill**, **Thẻ (phân cách bằng dấu phẩy)** và **Bộ chọn skill (tùy chọn)**, bộ chọn này chọn một skill trong repository chứa nhiều skill.
4. Chọn **Lưu**. Trang kiểm tra mọi mục. Nếu một skill không thể được người khác cài, trình chỉnh sửa vẫn mở và đánh dấu hàng đó.
5. Chọn **Chia sẻ → Tải xuống skillshare-hub.json**. Việc tải xuống bị vô hiệu hóa cho tới khi các skill đã đánh dấu được sửa bằng **Chỉnh sửa**.
6. Commit file đã tải xuống vào Git repository của chính bạn hoặc tải nó lên một máy chủ HTTP. Dán URL đó vào hộp thoại **Chia sẻ** để sao chép một lệnh `skillshare hub add` cho người nhận. URL được lưu cùng Hub.

Tải xuống **không** xuất bản bất cứ thứ gì. Danh mục tham chiếu skill; nó không đóng gói file của chúng. Xác thực source kiểm tra cú pháp, không kiểm tra repository có tồn tại hay người nhận có quyền hay không. Repository riêng vẫn yêu cầu quyền truy cập.

:::tip Skill cục bộ có thể ở lại trong Hub của bạn
Một skill đã cài không có nguồn gốc từ xa đã biết sẽ giữ source cục bộ của nó. Bạn có thể lưu nó trong Hub. Việc tải xuống bị chặn cho tới khi bạn cung cấp source cài từ xa hoặc xóa mục đó; trình tạo không bao giờ âm thầm bỏ nó ra.
:::

### Tiếp tục hoặc nhập một danh mục

Hub của chính bạn được đánh dấu **Của tôi** trong danh sách Hub. Chúng được lưu trên máy chạy dashboard trong `hub-drafts/` cạnh file cấu hình đang hoạt động. Cấu hình toàn cục và dự án có Hub riêng. Chọn **Lưu** trước khi tải lại. Trong khi bạn chỉnh sửa, danh sách Hub bị khóa; rời đi với thay đổi chưa lưu sẽ gợi ý bạn hủy chúng. Lần lưu từ một cửa sổ lỗi thời bị từ chối để chúng không thể ghi đè một revision mới hơn. **Hủy** tải lại phiên bản đã lưu mới nhất.

Dùng **Thêm hoặc tạo Hub → Nhập skillshare-hub.json** cho một `skillshare-hub.json` v1 có sẵn (tối đa 4 MB). Phiên bản không được hỗ trợ và kiểu trường không hợp lệ tạo ra lỗi. Các mục có cùng tên hiển thị vẫn tách riêng. Trường JSON bổ sung và bộ chọn `skill` được giữ lại. Nếu một chỉ mục cũ bao gồm `sourcePath`, source tương đối được phân giải thành đường dẫn cục bộ, khớp với trình đọc chỉ mục hiện có; chúng phải được đổi thành source từ xa trước khi xuất.

Bản xuất di động loại bỏ `sourcePath` của tác giả và metadata cục bộ đã biết (`relPath`, `flatName`, `installedAt`, `isInRepo`). Nó chứa chỉ mục, không chứa tên, mô tả, ID, revision hay URL host của Hub. Thay đổi source hoặc bộ chọn skill của một mục sẽ xóa điểm audit, nhãn và dấu thời gian trước đó của nó. Thông tin xác thực URL, chuỗi truy vấn và fragment bị từ chối; hãy cấu hình xác thực repository riêng.

**Thêm hành động → Xóa Hub** yêu cầu xác nhận và chỉ xóa Hub đó. Nó không gỡ cài skill, xóa chỉ mục đã host, hay loại bỏ một Hub đã đăng ký.

### Tìm kiếm một Hub được chia sẻ

1. Mở **Skills → Cài đặt** và chọn **Tìm kiếm**.
2. Chọn một Hub trong bộ chọn **Trong**. Để thêm một URL, repository SSH hoặc đường dẫn chỉ mục cục bộ, chọn **Quản lý hub** cạnh bộ chọn, rồi **Thêm hoặc tạo Hub → Thêm Hub có sẵn** trên trang Hubs.
3. Tìm kiếm, xem trước và cài skill.

Bạn cũng có thể chọn một Hub trên trang Hubs để lọc skill của nó và cài chúng. Source Hub đã đăng ký được lưu trong cấu hình skillshare đang hoạt động và chia sẻ với CLI. Chúng tách biệt khỏi Hub của chính bạn.

Lệnh `skillshare hub index` hiện có và endpoint `/api/hub/index` tiếp tục tạo chỉ mục như trước, bao gồm hỗ trợ source cục bộ. Các rules xuất di động ở trên áp dụng cho trình tạo trên dashboard.

## Schema chỉ mục

Chỉ mục tuân theo Schema v1:

```json
{
  "schemaVersion": 1,
  "generatedAt": "2026-02-12T10:00:00Z",
  "sourcePath": "/home/user/.config/skillshare/skills",
  "skills": [
    {
      "name": "my-skill",
      "description": "Does something useful",
      "source": "owner/repo/.claude/skills/my-skill",
      "tags": ["workflow", "productivity"]
    }
  ]
}
```

### Trường thiết yếu (hợp đồng người dùng)

| Trường | Bắt buộc | Mô tả |
|-------|----------|-------------|
| `name` | Có | Tên hiển thị của skill |
| `source` | Có | Source cài đặt (dạng rút gọn GitHub, URL hoặc đường dẫn cục bộ) |
| `description` | Khuyến nghị | Mô tả ngắn để khớp tìm kiếm |
| `skill` | Không | Một skill trong repo nhiều skill, theo tên hoặc theo đường dẫn tương đối so với `source`, chẳng hạn `skills/pdf`. Chỉ skill đó được cài. Khi nhiều skill trùng tên, giá trị này chỉ skill nằm đúng tại đường dẫn đó; nếu không có, `search` dừng lại và liệt kê đường dẫn của chúng, còn dashboard sẽ yêu cầu bạn chọn. Khi không có `skill` và `source` là một repo hoặc tệp ZIP có nhiều skill, cả hai đều hỏi bạn muốn cài skill nào |
| `tags` | Không | Thẻ phân loại để lọc và nhóm |

### Trường cấp tài liệu

| Trường | Mô tả |
|-------|-------------|
| `schemaVersion` | Luôn là `1` |
| `generatedAt` | Dấu thời gian RFC 3339 |
| `sourcePath` | Đường dẫn cơ sở để phân giải source tương đối |

### Phân giải đường dẫn source

Khi `sourcePath` được đặt và `source` của một skill là đường dẫn tương đối, phía tìm kiếm nối chúng lại:

```
sourcePath: /home/user/.config/skillshare/skills
source:     _team/frontend-skill
→ resolved: /home/user/.config/skillshare/skills/_team/frontend-skill
```

Điều này ngăn đường dẫn tương đối bị hiểu nhầm thành dạng rút gọn GitHub (`owner/repo`).

Một skill trong thư mục có tên chứa dấu chấm được viết dạng `./team.one/skill`, vì `team.one/skill` sẽ được đọc như một host.

### Ghim source vào tag hoặc commit

Để ghim một mục vào một phiên bản cụ thể, hãy dùng web URL với ref trong đường dẫn. Nhánh, tag hoặc SHA commit sau `tree/` hoặc `blob/` (GitHub), `-/tree/` hoặc `-/blob/` (GitLab), hoặc `src/` (Bitbucket) được dùng làm ref cài đặt, giống như `install --branch`:

```json
{
  "name": "reviewer",
  "source": "github.com/owner/repo/tree/v1.2.0/skills/reviewer"
}
```

Mọi người cài từ hub đều nhận revision đó, và `skillshare update` giữ nguyên nó. Di chuyển ghim bằng cách chỉnh sửa ref trong chỉ mục. Một ref mà remote không có sẽ làm việc cài thất bại thay vì quay về nhánh mặc định.

Đường dẫn tuyệt đối, URL và đường dẫn có tiền tố miền không bao giờ được nối:

| Mẫu source | Được nối? |
|----------------|---------|
| `_team/my-skill` | Có |
| `subdir/skill` | Có |
| `/absolute/path` | Không |
| `github.com/owner/repo/skill` | Không |
| `https://...` | Không |

## Chỉ mục viết tay {#hand-written-indexes}

Bạn có thể tạo chỉ mục thủ công mà không dùng `hub index`. Điều này đặc biệt hữu ích cho skill nội bộ được host trên hạ tầng riêng — những source mà Tìm kiếm GitHub và công cụ công khai không bao giờ chạm tới được:

```json
{
  "schemaVersion": 1,
  "skills": [
    {
      "name": "company-style",
      "description": "Company coding standards and review checklist",
      "source": "ghe.internal.company.com/platform/ai-skills/company-style",
      "tags": ["quality", "workflow"]
    },
    {
      "name": "deploy-helper",
      "description": "Internal deployment automation",
      "source": "gitlab.internal.company.com/ops/skills/deploy-helper",
      "tags": ["devops"]
    },
    {
      "name": "onboarding",
      "description": "New hire onboarding skill for AI assistants",
      "source": "ghe.internal.company.com/hr/ai-skills/onboarding",
      "tags": ["workflow"]
    }
  ]
}
```

:::tip Vì sao không chỉ dùng Tìm kiếm GitHub?
`skillshare search` chỉ tìm repo công khai trên github.com. Một hub index có thể trỏ tới **bất kỳ** source nào — GitHub Enterprise, GitLab riêng, máy chủ nội bộ — những thứ chỉ nhân viên của bạn sau VPN mới truy cập được. Đây là điều biến hub thành giải pháp hàng đầu cho phân phối skill toàn tổ chức.
:::

Mẹo cho chỉ mục viết tay:
- `sourcePath` là tùy chọn — bỏ qua nếu mọi source đều tuyệt đối
- `tags` là tùy chọn — hữu ích để lọc trên website hoặc trong tìm kiếm
- Skill có `name` trống bị bỏ qua
- Kết quả được sắp xếp theo tên theo thứ tự bảng chữ cái
- Đối với bản cài GitHub Enterprise chỉ-SSH, ưu tiên source SSH tường minh (`user@host:owner/repo.git//path`) hoặc tải chính hub qua SSH để các mục có tiền tố miền GitHub/GHE cùng host thừa hưởng danh tính SSH đó

## Triển khai trong tổ chức

Một hub riêng cung cấp cho đồng đội danh mục skill đã review có thể tìm kiếm. Giữ danh mục và source skill trên hạ tầng tổ chức của bạn kiểm soát; Git host hoặc máy chủ HTTP cung cấp xác thực và kiểm soát truy cập.

### 1. Tuyển chọn skill và source của chúng

Giữ thay đổi skill và thay đổi danh mục trong các PR đã review. Đối với Git host chỉ-SSH, hãy dùng source SSH tường minh trong [các mục chỉ mục](#hand-written-indexes), ví dụ:

```json
{
  "schemaVersion": 1,
  "skills": [
    {
      "name": "code-review",
      "description": "Team code-review checklist",
      "source": "git@ghe.example.com:platform/ai-skills.git//skills/code-review"
    }
  ]
}
```

Bạn cũng có thể tạo danh mục từ skill từ xa đã cài bằng `skillshare hub index --audit`. Trước khi xuất bản, kiểm tra mỗi source đồng đội truy cập được. Một chỉ mục xây dựng từ file cục bộ có thể chứa đường dẫn cục bộ của máy; hãy thay chúng bằng source dùng chung. Huy hiệu audit mô tả một lần quét tại một thời điểm, không phải phê duyệt vĩnh viễn.

### 2. Audit thay đổi bằng phiên bản CLI đã review

Trong repository skill, hãy chặn PR bằng một phiên bản CLI đã ghim và một ngưỡng mức độ nghiêm trọng:

```yaml
name: Validate shared skills
on:
  pull_request:
    paths: ['skills/**', 'skillshare-hub.json']

jobs:
  audit:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      # Tag hiển thị để dễ đọc; ghim mỗi action vào một SHA commit đã review
      - uses: actions/checkout@v4
      - uses: runkids/setup-skillshare@v1
        with:
          version: '0.23.5' # Ví dụ: chọn một phiên bản CLI nhóm của bạn đã review
          source: ./skills
          audit: true
          audit-threshold: high
```

Ví dụ này giả định skill nằm dưới `skills/` trong repository đã checkout. Đối với máy chủ Git nội bộ, hãy dùng cấu hình checkout và truy cập của CI runner; các lệnh quét vẫn như vậy. Xem [Xác thực skill CI/CD](/docs/how-to/recipes/ci-cd-skill-validation) cho các hệ thống CI khác.

Đầu vào `version` của action cố định bản phát hành CLI, không cố định chính Action hay nội dung skill. Ví dụ dùng tag để dễ đọc; ghim mỗi action vào một SHA commit đầy đủ đã review theo chính sách tổ chức của bạn. Dùng [lockfile dự án](/docs/understand/project-skills#lockfile) để ghi commit của skill từ xa. Review từng loại cập nhật riêng. `hub index --audit` thêm kết quả quét vào một danh mục; dùng `skillshare audit --threshold high` hoặc cổng pipeline ở trên để từ chối phát hiện ở mức độ nghiêm trọng đó.

### 3. Xuất bản danh mục riêng tư

Commit `skillshare-hub.json` vào thư mục gốc của repository skill nội bộ sau khi review. Cấp cho đồng đội quyền đọc qua Git host. Host HTTP nội bộ là một lựa chọn khác nếu chỉ mục có thể được tải từ môi trường của nhóm bạn. Bạn không cần fork hub công khai hay phơi bày một raw URL công khai.

### 4. Đăng ký, tìm kiếm và sync

Sau khi [khởi tạo skillshare](/docs/getting-started/first-sync), đồng đội đăng ký danh mục riêng một lần:

```bash
skillshare hub add git@ghe.example.com:platform/ai-skills.git --label company -g
skillshare search code-review --hub company -g
# Chọn một skill để cài, rồi phân phối nó tới các target toàn cục
skillshare sync -g
```

Một URL hub SSH đọc `skillshare-hub.json` từ thư mục gốc repository. Nếu danh mục nằm ở nơi khác, hãy nối đường dẫn của nó, ví dụ `git@ghe.example.com:platform/ai-skills.git//catalog/skillshare-hub.json`. Truy cập SSH dùng thiết lập SSH hiện có của đồng đội. Git host phải cấp quyền truy cập cả danh mục và từng source skill. Hub là cơ chế khám phá; nó không ngăn cài đặt từ các source khác.

### 5. Ghi lại phụ thuộc dự án

Đối với skill một dự án yêu cầu, hãy cài chúng ở chế độ dự án và commit cấu hình cùng lockfile kết quả. Đồng đội sau đó chạy `skillshare install -p`, audit và sync sau khi clone hoặc pull cập nhật. Theo [Onboarding cho nhóm](/docs/how-to/recipes/team-onboarding-recipe) để biết trình tự. Giữ việc tuyển chọn danh mục, cập nhật skill và nâng cấp CLI thành các thay đổi tường minh đã review.

## Hub công khai {#public-hub}

[skillshare-hub](https://github.com/runkids/skillshare-hub) là danh mục skill chất lượng được tuyển chọn. Đó là **hub mặc định** — khi bạn chạy `search --hub` mà không chỉ định source, nó tìm kiếm ở đây:

```bash
skillshare search --hub              # Duyệt mọi skill trong hub công khai
skillshare search react --hub        # Tìm kiếm skill "react"
```

Nó cũng đóng vai trò tham chiếu để xây dựng hub của chính tổ chức bạn:

- **Cấu trúc chỉ mục** — cách tổ chức `skillshare-hub.json` với tên, mô tả, source và thẻ
- **Xác thực CI** — kiểm tra định dạng JSON tự động và quét bảo mật `skillshare audit` trên mỗi PR
- **Quy trình đóng góp** — Fork → thêm mục → PR, với cổng CI

Muốn xây dựng một hub nội bộ cho nhóm của bạn? Fork repo, thay skill bằng danh mục của tổ chức bạn, và tùy chỉnh pipeline CI cho khớp chính sách bảo mật của bạn.

## Mẹo

- **Tự động hóa tạo chỉ mục** — thêm `skillshare hub index` vào pipeline CI của bạn sau thay đổi skill
- **Dùng `--full` để audit** — chế độ đầy đủ bao gồm thông tin phiên bản, ngày cài và loại
- **Kết hợp với chế độ dự án** — `skillshare hub index -p` chỉ lập chỉ mục skill cấp dự án

---

## Xem thêm

- [search](/docs/reference/commands/search) — tìm kiếm skill từ hub
- [hub](/docs/reference/commands/hub) — quản lý source hub
- [install](/docs/reference/commands/install) — cài skill đã khám phá
