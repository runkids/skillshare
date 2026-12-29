---
sidebar_position: 1
slug: /
description: Tổng quan về skillshare, công cụ quản lý skill, agent, rules, MCP connections và hook từ một source duy nhất trên các công cụ AI, máy tính và dự án, kèm hướng dẫn bắt đầu nhanh và nền tảng được hỗ trợ.
---

# Giới thiệu

**Thiết lập AI coding của bạn, ở mọi nơi.**

skillshare quản lý skill, agent, rules, MCP connections và hook tại một nơi. Dùng [ứng dụng desktop](/docs/getting-started/desktop-app) hoặc CLI để mang theo thiết lập của bạn khi chuyển đổi công cụ AI, máy tính hoặc dự án.

## Vì sao dùng skillshare?

- **Đổi công cụ, giữ nguyên thiết lập** — duy trì một source do bạn kiểm soát và chọn nội dung mỗi công cụ được hỗ trợ sẽ nhận.
- **Mang thiết lập theo bạn** — quản lý phiên bản source trong Git và đưa sang máy khác.
- **Chia sẻ ngữ cảnh dự án** — giữ skill và cấu hình của nhóm cạnh mã nguồn, với commit của skill từ xa được ghi trong lockfile.

Ví dụ, một thành viên dùng Claude Code và một người khác dùng Codex. Cả hai cần cùng một checklist review code cho một API cũ. Hãy giữ checklist đó trong `.skillshare/skills/` và commit cấu hình dự án. Thành viên mới cài các skill từ xa đã khai báo và sync tới các target đã cấu hình, thay vì phải tìm và sao chép hướng dẫn từ cuộc trò chuyện.

Theo [công thức onboarding cho nhóm](/docs/how-to/recipes/team-onboarding-recipe) để xem toàn bộ quy trình. Hướng dẫn dùng chung giúp giảm lệch cấu hình; mỗi công cụ AI vẫn có khả năng, quyền và hành vi riêng.

## Bắt đầu nhanh

```bash
# Cài đặt
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

Nếu trình cài đặt in hướng dẫn thiết lập PATH, hãy làm theo trước khi chạy các lệnh bên dưới. Nếu không có cảnh báo PATH nào, bạn không cần thiết lập thêm.

```bash

# Khởi tạo (tự phát hiện CLI, thiết lập git)
skillshare init

# Cài một skill
skillshare install anthropics/skills/skills/pdf

# Sync tới mọi target
skillshare sync
```

Skill của bạn giờ đã sẵn sàng cho các target đã cấu hình.

:::tip[Dùng thử mà không cần cài]
Muốn khám phá trước? Dùng [Docker Playground](/docs/how-to/advanced/docker-sandbox#playground) — một lệnh duy nhất, không cần cài cục bộ:

```bash
git clone https://github.com/runkids/skillshare.git && cd skillshare
make playground
```
:::

## Cách hoạt động

```mermaid
flowchart LR
    subgraph ORG["TOÀN CỤC"]
        ORG_SRC["~/.config/skillshare/skills/"] -- sync --> ORG_TGT["~/.claude/skills/ v.v."]
    end

    subgraph PROJ["DỰ ÁN"]
        PROJ_SRC[".skillshare/skills/"] -- sync --> PROJ_TGT[".claude/skills/ v.v."]
    end
```

Chỉnh sửa một skill có sẵn trong source và các target liên kết sẽ thấy thay đổi ngay. Ở copy mode, chạy `sync` để làm mới bản sao của chúng. Ở chế độ merge mặc định, thêm, xóa hoặc đổi tên skill cũng cần chạy `sync`.

Chế độ toàn cục chứa thiết lập cá nhân và các repo nhóm đã cài của bạn. Chế độ dự án chứa tài nguyên và cấu hình cho một codebase. Lệnh Git pull đưa file của dự án về; chạy `skillshare install -p` và `skillshare sync -p` để áp dụng các skill đã khai báo tại máy cục bộ.

## Tính năng chính

- **Tự động phát hiện** — `cd` vào một dự án có `.skillshare/` và skillshare tự chuyển sang chế độ dự án
- **Phạm vi toàn cục và dự án** — tài nguyên cá nhân và tổ chức dùng chung ở chế độ toàn cục; tài nguyên riêng cho codebase ở chế độ dự án
- **Cập nhật qua liên kết** — chỉnh sửa skill có sẵn phản ánh ngay ở các target dùng symlink
- **Sẵn sàng cho nhóm** — skill của tổ chức qua tracked repos, skill dự án qua commit git
- **Mọi Git host** — cài đặt, cập nhật và kiểm tra từ GitHub, GitLab, Bitbucket, Azure DevOps, AtomGit, Gitee hoặc bất kỳ Git tự host nào
- **Audit bảo mật** — quét skill để tìm các mẫu injection và exfiltration đã biết trước khi dùng. Audit là phân tích tĩnh; quyền thực thi vẫn thuộc về công cụ AI của bạn

## Nền tảng được hỗ trợ

| Nền tảng | Đường dẫn source | Loại liên kết |
|----------|-------------|-----------|
| macOS/Linux | `~/.config/skillshare/skills/` | Symlink |
| Windows | `%AppData%\skillshare\skills\` | NTFS Junction cho thư mục; symlink cho file đơn (Developer Mode, nếu không sẽ sao chép) |

## Bước tiếp theo

### Lập trình viên cá nhân

1. [Sync lần đầu](/docs/getting-started/first-sync) — sync xong trong 5 phút
2. [Tạo skill](/docs/how-to/daily-tasks/creating-skills) — viết skill đầu tiên của bạn
3. [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync) — giữ skill được sync giữa các máy

### Trưởng nhóm / Tổ chức

1. [Skill toàn tổ chức](/docs/how-to/sharing/organization-sharing) — chia sẻ tiêu chuẩn khắp nhóm
2. [Thiết lập dự án](/docs/how-to/sharing/project-setup) — thiết lập skill theo phạm vi dự án
3. [Audit bảo mật](/docs/reference/commands/audit) — quét skill của bên thứ ba trước khi triển khai

### Đã có skill sẵn?

- [Từ skill có sẵn](/docs/getting-started/from-existing-skills) — di chuyển và hợp nhất

### Khám phá thêm

- [Khái niệm cốt lõi](/docs/understand) — source, targets, sync modes
- [Tham chiếu lệnh](/docs/reference/commands) — mọi lệnh hiện có
- [Docker Sandbox](/docs/how-to/advanced/docker-sandbox) — dùng thử skillshare trong môi trường cô lập
- [FAQ](/docs/troubleshooting/faq) — câu hỏi thường gặp
