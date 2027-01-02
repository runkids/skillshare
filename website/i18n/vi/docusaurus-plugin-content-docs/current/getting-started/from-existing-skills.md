---
sidebar_position: 3
description: Cách hợp nhất skill rải rác trong các thư mục Claude, Cursor và AI CLI khác vào một source skillshare, thay bản gốc bằng symlink, kiểm chứng và hoàn nguyên.
---

# Từ skill hiện có

Bạn đã có skill rải rác trong `~/.claude/skills/`, `~/.cursor/skills/` hoặc các thư mục AI CLI khác. Hướng dẫn này hợp nhất chúng vào một source duy nhất và thay bản gốc bằng symlink.

```text
TRƯỚC                                   SAU
─────────────────────────────────────────────────────────────────
~/.claude/skills/                       Source (một nguồn sự thật duy nhất)
  ├── skill-a/                          ~/.config/skillshare/skills/
  └── skill-b/                            ├── skill-a/
                                          ├── skill-b/
~/.cursor/skills/                         ├── skill-c/
  ├── skill-b/  (trùng lặp!)              └── skill-d/
  └── skill-c/
                                        Targets (symlink ngược lại)
~/.codex/skills/                        ~/.claude/skills/ → source
  └── skill-d/                          ~/.cursor/skills/ → source
                                        ~/.agents/skills/ → source
```

:::caution Backup trước
`collect` sửa đổi thư mục target — skill cục bộ sẽ bị thay bằng symlink. Luôn chạy `skillshare backup` trước khi collect để `skillshare restore <target>` có thể hoàn tác nếu có gì trông không ổn sau đó.
:::

## Đường nào áp dụng

| Tình huống của bạn | Đường đi |
|---|---|
| Skill chỉ nằm trong một CLI | [Chuyển đổi một CLI](#single-cli-migration) |
| Skill rải rác trên nhiều CLI | [Hợp nhất nhiều CLI](#multi-cli-consolidation) |
| Bạn đã có repo git skill ở nơi khác | [Kết nối repo hiện có](#connect-an-existing-repo) |

---

## Chuyển đổi một CLI {#single-cli-migration}

Nếu mọi skill nằm trong một target duy nhất (chẳng hạn Claude), `init --copy-from` xử lý trong một bước:

```bash
skillshare init --copy-from claude
skillshare sync
```

`--copy-from claude` sao chép mọi skill từ `~/.claude/skills/` vào source trong lúc init. Lệnh `sync` tiếp theo thay bản gốc bằng symlink trỏ ngược về source.

---

## Hợp nhất nhiều CLI {#multi-cli-consolidation}

Skill rải rác trên nhiều target. Khởi tạo trống, tạo ảnh chụp, rồi `collect` từ mỗi target.

```bash
# 1. Khởi tạo trống
skillshare init --no-copy

# 2. Tạo ảnh chụp mọi target trước khi sửa đổi chúng
skillshare backup

# 3. Collect — một lần cho tất cả, hoặc theo từng target
skillshare collect --all
#   hoặc:
#   skillshare collect claude
#   skillshare collect cursor

# 4. Sync — các target giờ symlink ngược về source
skillshare sync
```

`collect` làm gì với mỗi target:

1. Sao chép skill cục bộ không phải symlink vào source (bỏ qua mọi `.git/` bên trong một skill).
2. Thay bản gốc bằng symlink trỏ ngược về source.
3. Phát hiện trùng lặp (cùng tên skill xuất hiện ở nhiều target) và báo cáo mà không ghi đè.

Skill được sao chép vào source, và mỗi bản gốc trở thành liên kết ngược lại:

```mermaid
flowchart LR
    CL["~/.claude/skills"]
    CU["~/.cursor/skills"]
    SRC["source<br/>~/.config/skillshare/skills"]
    CL2["~/.claude/skills<br/>liên kết tới source"]
    CU2["~/.cursor/skills<br/>liên kết tới source"]
    CL -->|collect| SRC
    CU -->|collect| SRC
    SRC -.->|symlink| CL2
    SRC -.->|symlink| CU2
```

### Giải quyết trùng lặp

Khi một skill tồn tại ở source và ở target bạn đang collect từ đó, phiên bản ở target bị bỏ qua và được báo cáo:

```
Warning: skill-b exists in source
  Source:  ~/.config/skillshare/skills/skill-b/
  Skipped: ~/.cursor/skills/skill-b/
```

Giải quyết bằng tay: so sánh hai bản, giữ bản bạn muốn trong source, rồi hoặc để yên phiên bản ở target (nó sẽ bị thay bằng symlink ở lần `sync` tiếp theo) hoặc chạy lại `collect --force` nếu phiên bản ở target là bản bạn muốn giữ hơn. Thư mục source chứa các skill khác sẽ không bị thay thế ngay cả khi đó; xem [Xử lý xung đột](/docs/reference/commands/collect#handling-conflicts).

---

## Kết nối repo hiện có {#connect-an-existing-repo}

Nếu bạn đã có repo skill trên GitHub (có thể từ máy trước), đừng `collect` — chỉ cần clone nó:

```bash
skillshare init --remote git@github.com:you/skills.git --all-targets --no-skill
skillshare sync
```

Repo không bao gồm `config.yaml`, nên target, đường dẫn và bộ lọc `include` / `exclude` của máy trước không đi cùng nó. Xem [Target và bộ lọc trên máy mới](/docs/how-to/sharing/cross-machine-sync#second-machine-filters).

Phụ thuộc tracked đã gitignore và sẽ không đi xuống cùng bản clone. Cài đặt lại chúng sau init:

```bash
skillshare install https://github.com/your-company/skills --track --force
skillshare sync
```

---

## Push source đã chuyển đổi lên git

Sau khi chuyển đổi, đưa source vào kiểm soát phiên bản để các máy sau này có thể khôi phục theo cùng cách.

```bash
# Bỏ qua nếu bạn đã truyền --remote trong lúc init.
cd ~/.config/skillshare/skills
git remote add origin git@github.com:you/skills.git

skillshare push -m "Initial commit: migrated skills"
```

Từ đó trở đi, `skillshare push` và `skillshare pull` di chuyển skill giữa các máy.

---

## Kiểm chứng

```bash
skillshare status     # mọi target nên báo 'synced'
skillshare list       # mọi skill đã collect nên xuất hiện
skillshare doctor     # chẩn đoán — symlink hỏng, target bị thiếu, v.v.
```

## Hoàn nguyên

Vì bạn đã chạy `backup` trước, `collect` có thể đảo ngược:

```bash
skillshare restore claude --force
skillshare restore cursor --force
```

`--force` thay thế toàn bộ thư mục, nên các tệp được thêm sau khi backup sẽ bị xóa. Hãy chạy lệnh với `--dry-run` trước để kiểm tra.

Mỗi target trở về trạng thái trước collect — file thật, không symlink.

---

## Xem thêm

- [Quy trình hằng ngày](/docs/how-to/daily-tasks/daily-workflow) — hằng ngày sau chuyển đổi
- [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync) — sync qua git
- [Khái niệm cốt lõi](/docs/understand) — source và targets liên quan với nhau ra sao
