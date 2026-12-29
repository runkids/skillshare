---
sidebar_position: 7
description: Thiết lập một dự án làm repository skill dùng chung bằng skillshare init -p --config local, để mỗi nhà phát triển clone nó và trỏ các target vào dự án của riêng họ.
---

# Repo skill tập trung

> Dùng một dự án làm repository skill dùng chung; các dự án khác giữ sạch.

## Tình huống

Đội của bạn có nhiều dự án (B, C, D) nhưng muốn quản lý skill AI trong một repo chuyên dụng duy nhất (A). Mỗi nhà phát triển clone repo A và trỏ các target vào các dự án cục bộ của riêng họ.

## Giải pháp

### Người tạo: Thiết lập repo dùng chung

```bash
cd ~/DEV/skills-repo        # Dự án A
skillshare init -p --config local --targets claude
```

Thao tác này tạo `.skillshare/` với `config.yaml` bị gitignore, nên mỗi nhà phát triển quản lý các target của riêng họ một cách độc lập.

```bash
# Thêm các skill dùng chung
skillshare install <skill-repo> -p

# Commit (config.yaml bị loại trừ bởi .gitignore)
git add .skillshare/
git commit -m "add shared skills"
git push
```

### Đồng đội: Clone và cấu hình

```bash
git clone <A-repo> && cd skills-repo
skillshare init -p
```

Skillshare tự động phát hiện repo dùng chung (`.gitignore` chứa `config.yaml`) và tạo một cấu hình trống. Không cần flag `--config local`.

```bash
# Thêm các target trỏ vào các dự án cục bộ của bạn
skillshare target add project-b ~/DEV/project-b/.cursor/skills -p
skillshare target add project-c ~/DEV/project-c/.claude/skills -p

# Sync các skill dùng chung tới mọi target của bạn
skillshare sync -p
```

## Cách hoạt động

```mermaid
flowchart TD
    subgraph Người tạo
        A1["skillshare init -p --config local"]
        A2["install skills + git push"]
    end
    subgraph Đồng đội
        B1["git clone + skillshare init -p"]
        B2["target add + sync -p"]
    end
    A1 --> A2
    A2 -->|"push"| B1
    B1 --> B2
```

Flag `--config local` thêm `config.yaml` vào `.skillshare/.gitignore`. Điều này nghĩa là:

- **Skill** (`.skillshare/skills/`) được chia sẻ qua git
- **Cấu hình** (`.skillshare/config.yaml`) là cục bộ cho mỗi nhà phát triển
- Mỗi nhà phát triển chọn các target của riêng họ mà không ảnh hưởng người khác

## Xác minh

Sau khi người tạo chạy `init -p --config local`:

```bash
cat .skillshare/.gitignore
# Nên chứa: /config.yaml
```

Sau khi một đồng đội clone và chạy `init -p`:

```bash
skillshare list -p     # Hiển thị các skill dùng chung
skillshare status -p   # Hiển thị các target cá nhân của bạn
```

## Câu hỏi thường gặp

**H: Mỗi đồng đội có cần `--config local` không?**
Đ: Không. Chỉ người tạo dùng `--config local`. Các đồng đội chỉ chạy `skillshare init -p` và skillshare tự động phát hiện mẫu repo dùng chung.

**H: Các đồng đội có thể cài đặt thêm skill không?**
Đ: Có. `skillshare install <repo> -p` hoạt động bình thường. Skill đã cài đặt nằm trong `.skillshare/skills/` được git theo dõi, nên bạn có thể push nó để người khác dùng.

**H: Ai có thể cập nhật một skill đã cài đặt?**
Đ: Người đã cài đặt nó, vì bản ghi cài đặt chỉ nằm trên máy của họ. Các đồng đội nhận file mới bằng `git pull`. Hãy cài skill dùng chung mà không có `--track`: một tracked repo là một Git checkout riêng và không thể commit.

**H: Tôi đã thiết lập repo bằng một bản phát hành cũ và đồng đội thiếu các skill đã cài đặt. Phải làm gì?**
Đ: Xóa các dòng `skills/<name>/` khỏi `.skillshare/.gitignore`, rồi commit nó cùng các file của skill. Đồng đội nào đã cài và chỉnh sửa cùng skill đó nên lưu lại chỉnh sửa trước khi pull, vì `git pull` ghi đè lên các file bị ignore.

**H: Nếu một đồng đội muốn các skill khác thì sao?**
Đ: Các skill trong `.skillshare/skills/` được chia sẻ. Với skill thực sự cá nhân, hãy dùng [chế độ toàn cục](/docs/understand/project-skills) (`skillshare install <repo>` không có `-p`).
