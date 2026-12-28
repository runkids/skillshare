---
sidebar_position: 1
description: Tổng quan các khái niệm cốt lõi của skillshare, gồm source và targets, các chế độ sync merge, copy và symlink, tracked repos, định dạng SKILL.md, và skill cấp dự án so với skill cấp tổ chức.
---

# Tìm hiểu

Hiểu các khái niệm này giúp bạn tận dụng skillshare tối đa.

## Bạn muốn tìm hiểu điều gì?

| Câu hỏi | Đọc |
|----------|------|
| skillshare di chuyển skill như thế nào? | [Source & Targets](./source-and-targets.md) |
| Merge và symlink khác nhau ra sao? | [Sync Modes](./sync-modes.md) |
| Làm sao chia sẻ skill cho toàn tổ chức? | [Tracked Repositories](./tracked-repositories.md) |
| Bên trong SKILL.md có gì? | [Định dạng skill](./skill-format.md) |
| Skill cấp dự án hoạt động thế nào? | [Skill cấp dự án](./project-skills.md) |

## Tổng quan

```mermaid
flowchart LR
    subgraph ORG["CẤP TỔ CHỨC"]
        ORG_SRC["~/.config/skillshare/skills/"]
        ORG_SRC -- sync --> ORG_T1["~/.claude/skills/"]
        ORG_SRC -- sync --> ORG_T2["~/.cursor/skills/"]
        ORG_SRC -- sync --> ORG_T3["~/.config/opencode/skills/"]
        ORG_T1 -. collect .-> ORG_SRC
    end

    subgraph PROJ["CẤP DỰ ÁN"]
        PROJ_SRC[".skillshare/skills/"]
        PROJ_SRC -- sync --> PROJ_T1[".claude/skills/"]
        PROJ_SRC -- sync --> PROJ_T2[".cursor/skills/"]
        PROJ_SRC -- sync --> PROJ_T3[".custom/skills/"]
    end
```

## Khái niệm chính

| Khái niệm | Là gì | Tìm hiểu thêm |
|---------|-----------|------------|
| **Source & Targets** | Một nguồn sự thật duy nhất, nhiều nơi đích | [→ Source & Targets](./source-and-targets.md) |
| **Sync Modes** | Merge, copy, symlink — cách các file được liên kết | [→ Sync Modes](./sync-modes.md) |
| **Tracked Repos** | Repo Git cài đặt bằng `--track` | [→ Tracked Repositories](./tracked-repositories.md) |
| **Định dạng skill** | Cấu trúc và metadata của SKILL.md | [→ Định dạng skill](./skill-format.md) |
| **Skill cấp dự án** | Skill cấp dự án, giới hạn trong một repo | [→ Skill cấp dự án](./project-skills.md) |
| **Skill cấp tổ chức** | Skill cho toàn tổ chức qua tracked repos | [→ Skill cho toàn tổ chức](/docs/how-to/sharing/organization-sharing) |

---

## Tóm tắt nhanh

### Source & Targets
- **Source**: `~/.config/skillshare/skills/` — nơi bạn chỉnh sửa skill
- **Targets**: thư mục skill của các AI CLI — nơi skill được triển khai qua symlink

### Sync Modes
- **Merge** (mặc định): Mỗi skill được tạo symlink riêng, skill cục bộ được giữ nguyên
- **Copy**: Mỗi skill được sao chép riêng, skill cục bộ được giữ nguyên
- **Symlink**: Toàn bộ thư mục là một symlink duy nhất

### Tracked Repos
- Repo Git cài đặt bằng `--track`
- Có tiền tố `_` (ví dụ: `_team-skills/`)
- Cập nhật bằng `skillshare update <name>`

### Định dạng skill
- `SKILL.md` với frontmatter YAML
- Bắt buộc: trường `name`
- Tùy chọn: `description`, metadata tùy chỉnh

### Skill cấp dự án
- Skill giới hạn trong một repo duy nhất (`.skillshare/skills/`)
- Chia sẻ với nhóm qua git — tự động phát hiện khi có `.skillshare/`
- Sync mode cấu hình được cho từng target (mặc định merge, có thể chọn symlink)

### Skill cấp tổ chức
- Chia sẻ cho mọi dự án qua tracked repos (`--track`)
- Cài một lần, cập nhật bằng `skillshare update --all`
- Bổ trợ cho skill cấp dự án — tổ chức cho tiêu chuẩn chung, dự án cho ngữ cảnh của repo

---

## Triết lý thiết kế

Giải thích sâu hơn về các quyết định thiết kế đằng sau skillshare.

| Chủ đề | Tóm tắt |
|-------|---------|
| [Vì sao ưu tiên cục bộ](./philosophy/why-local-first) | Một binary duy nhất, không phụ thuộc, ngoại tuyến theo mặc định |
| [Ưu tiên bảo mật](./philosophy/security-first) | Hơn 15 mẫu audit, mô hình mối đe dọa chuỗi cung ứng |
| [Sync Modes Deep Dive](./philosophy/sync-modes-explained) | Đánh đổi giữa merge và symlink, phân tích chi tiết |
| [So sánh](./philosophy/comparison) | skillshare so với các công cụ khác ra sao |
| [Thiết kế skill](./philosophy/skill-design) | Hướng dẫn viết skill hiệu quả |
