---
sidebar_position: 8
description: Đăng ký nhiều thư mục dự án dưới projects trong cấu hình toàn cục để một lần sync gửi cho từng dự án bộ skill và máy chủ MCP riêng của nó.
---

# Công thức: Nhiều dự án, một cấu hình

> Gửi skill và máy chủ MCP vào nhiều thư mục dự án từ cấu hình toàn cục, với một lần sync.

## Tình huống {#scenario}

Các target toàn cục như `~/.claude/skills` được đọc trong mọi dự án, nên mọi dự án thấy cùng các skill. Nếu đó là điều bạn muốn, bạn không cần công thức này.

Công thức này dành cho khi các dự án nên nhận những thứ **khác nhau**:

- Bạn có nhiều skill đã cài đặt, và một dự án frontend chỉ cần `frontend-*`. Ít skill hơn trong một phiên nghĩa là ít ngữ cảnh tiêu tốn cho mô tả hơn và ít lựa chọn sai hơn.
- Một dự án không được tải một máy chủ MCP vốn ổn ở mọi nơi khác, chẳng hạn repository của một khách hàng.
- Một dự án nên giữ các bản sao thật của các skill của nó để chúng có thể được commit, mà không commit bất kỳ cấu hình Skillshare nào.
- Một công cụ bạn dùng chỉ đọc một thư mục bên trong dự án.

[Chế độ dự án](/docs/how-to/recipes/skill-per-project-workflow) cũng cho từng dự án bộ riêng của nó. Nó giữ một `.skillshare/config.yaml` trong mọi dự án, và bạn sync từ bên trong từng thư mục. `projects` trong cấu hình toàn cục cho cùng kết quả với một lần sync:

| | Targets toàn cục | Dự án đã đăng ký | Chế độ dự án |
|---|---|---|---|
| **Ai nhận skill** | Mọi dự án, cùng một bộ | Các thư mục bạn liệt kê, mỗi thư mục một bộ | Dự án duy nhất đó |
| **Thiết lập nằm ở đâu** | Cấu hình toàn cục | Cấu hình toàn cục, hoặc chỉ máy này | Repo của dự án |
| **Đồng đội nhận được** | Không | Không | Có, bằng cách clone |
| **File được thêm vào dự án** | Không có | Chỉ các skill và agent đã sync | `.skillshare/` cộng các file đã sync |
| **Sync** | Một `sync` từ bất cứ đâu | Một `sync` từ bất cứ đâu | `sync` bên trong từng dự án |

Chọn chế độ dự án khi thiết lập nên đi cùng repo. Chọn `projects` cho các dự án của riêng bạn, cho các repo khách hàng hoặc mã nguồn mở nơi bạn không thể thêm `.skillshare/`, và khi bạn muốn một `sync` cập nhật tất cả chúng.

## Giải pháp

### Skill và agent: `projects`

Các lệnh bên dưới lưu dự án dưới `projects` trong `config.yaml` toàn cục, nên mọi máy dùng file đó đều nhận được nó. Với một thư mục chỉ tồn tại trên máy này, thêm `--machine-local`; để biến đó thành mặc định, đặt [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage). Di chuyển một dự án đã lưu bằng `skillshare project localize` hoặc `skillshare project share`. Kiểm tra `origin` và `originPath` bằng `project list --json`. Xem [nơi các dự án được lưu](/docs/reference/commands/project#local-registrations).

```bash
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents --dry-run
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents
```

```bash
skillshare sync --dry-run   # xem trước
skillshare sync
```

- `targets` nêu tên các công cụ bạn dùng trong dự án đó. Skillshare ghi vào đường dẫn dự án của từng công cụ, ở đây `.claude/skills` và `.agents/skills`, nên không có đường dẫn nào phải gõ.
- `skills` và `agents` bật phần đó. Để trống, chúng sync mọi thứ; `include` và `exclude` thu hẹp lại. Xem [Lọc skill](/docs/how-to/daily-tasks/filtering-skills).
- `copy` ghi các file thật, nên dự án có thể commit chúng. Để mặc định `merge` nếu symlink là ổn.

```bash
skillshare project list --json
skillshare project edit project01 --skills-include= --skills-include 'core-*'
skillshare project sync project01 --dry-run --json
skillshare project sync project01
```

Dùng [`skillshare project`](/docs/reference/commands/project) để thêm, chỉnh sửa, sync hoặc gỡ các dự án, hoặc dùng trang **Projects** của dashboard. Xem [`projects`](/docs/reference/targets/configuration#projects) cho mọi trường.

### Máy chủ MCP: `mcp.projects`

Các máy chủ MCP được ghi vào file cấu hình riêng của từng Agent, nên chúng được liệt kê theo thư mục dự án thay vì theo đường dẫn:

```yaml
# ~/.config/skillshare/config.yaml
mcp:
  servers:
    context7:
      command: npx
      args: ["-y", "@upstash/context7-mcp@4.4.1"]
      targets: [opencode]
  projects:
    ~/work/project01:
      servers:
        context7:            # được tải ở mọi nơi khác, tắt ở đây
          disabled: true
          targets: [opencode]
```

```bash
skillshare sync mcp --dry-run   # xem trước mọi file
skillshare sync mcp
```

Để định nghĩa một máy chủ một lần và chỉ tải nó trong các dự án đã chọn, đánh dấu nó `global: false` và liệt kê nó dưới `use`:

```yaml
mcp:
  targets: [claude]
  servers:
    internal-docs:
      global: false          # không tải trong dự án nào trừ khi một thư mục gốc dùng nó
      url: https://docs.example.com/mcp
  projects:
    ~/work/project01:
      use: [internal-docs]
    ~/work/project02:
      use: [internal-docs]
```

Chỉnh sửa `internal-docs` một lần cập nhật cả hai dự án trong lần `skillshare sync mcp` tiếp theo. Trong dashboard, bật nó từ tab **MCP** của một dự án, dưới **Opt-in MCPs**.

Xem [`mcp`: quản lý nhiều dự án](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config) cho các trường và giới hạn.

## Xác minh

- `skillshare sync` báo cáo các target của dự án, ví dụ `project01@claude  1 copied`
- `~/work/project01/.claude/skills/` chỉ chứa các skill khớp với `include`
- `skillshare sync mcp --dry-run` liệt kê một dòng cho mỗi file dự án
- Một lần `skillshare sync mcp` thứ hai báo cáo mọi mục là `unchanged`

## Biến thể

- **Một thư mục ngoài các đường dẫn công cụ**: một target chỉ là một tên và một đường dẫn, nên `skillshare target add project01 ~/work/project01/some/folder` vẫn hoạt động cho một thư mục mà không đường dẫn dự án của công cụ nào bao phủ. Khi một target như vậy trỏ vào đường dẫn dự án của một công cụ, trang **Projects** của dashboard đề nghị chuyển đổi nó.
- **Commit các bản sao cùng tệp manifest**: ở chế độ `copy`, hãy commit `.skillshare-manifest.json` của từng đích cùng các bản sao để có thể cập nhật và dọn các bản sao được quản lý ngay trong repo mới clone. Chênh lệch thời gian checkout không làm thay đổi manifest mà Git theo dõi. Khi thiếu manifest, sync coi các thư mục có sẵn là thư mục cục bộ. Chỉ bỏ qua manifest nếu các bản sao cũng chỉ dùng cục bộ. Để giữ mọi thứ sync chuyển tới ngoài `git status` chỉ trên máy của bạn, bật [`git_exclude`](/docs/reference/commands/project#git-exclude).
- **Cảnh báo chồng chéo đường dẫn**: nếu một thư mục dự án là thư mục một target khác đã dùng, `sync` in một cảnh báo chồng chéo đường dẫn. Chạy `skillshare doctor` để xem target nào dùng chung nó.
- **Cùng một máy chủ trong nhiều dự án**: dùng `global: false` và `use`, như trên, thay vì một bản sao cho mỗi dự án. Xem [Chia sẻ một máy chủ với các dự án đã chọn](/docs/reference/commands/mcp#share-a-server-with-chosen-projects). Các bản sao hiện có không được chuyển đổi; hãy di chuyển một bản bằng tay.
- **Một dự án cần một cài đặt khác**: liệt kê máy chủ dùng chung dưới `overrides` của thư mục gốc đó, chẳng hạn `exposure: direct` của Pi, thay vì một bản sao. Kết nối vẫn dùng chung. Xem [Thay đổi một máy chủ dùng chung trong một dự án](/docs/reference/commands/mcp#override-a-shared-server). Một máy chủ tải trong mọi dự án chỉ có thể nhận một ghi đè về mức phơi bày của Pi; xem [Thay đổi mức phơi bày Pi của một máy chủ toàn cục trong một dự án](/docs/reference/commands/mcp#override-a-global-server).
- **Dự án dùng chung**: các đồng đội clone dự án không nhận cấu hình toàn cục của bạn. Khi thiết lập phải đi cùng repo, hãy dùng [chế độ dự án](/docs/how-to/recipes/skill-per-project-workflow).

## Liên quan

- [Tài liệu tham khảo lệnh `target`](/docs/reference/commands/target)
- [Tài liệu tham khảo lệnh `mcp`](/docs/reference/commands/mcp)
- [Chia sẻ máy chủ MCP](/docs/how-to/daily-tasks/sharing-mcp)
