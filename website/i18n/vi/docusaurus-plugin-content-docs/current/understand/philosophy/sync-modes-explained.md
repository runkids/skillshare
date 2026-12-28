---
sidebar_position: 5
description: Đánh đổi giữa các chế độ sync merge, copy và symlink, khi nào dùng chế độ nào, và cách xử lý đường dẫn lồng nhau, dọn dẹp mục mồ côi và ghi đè chế độ theo từng target.
---

# Giải thích các chế độ sync

> Tìm hiểu sâu ba chế độ sync — merge, copy và symlink — khi nào dùng chế độ nào, và các đánh đổi.

## Ba chế độ

skillshare cung cấp ba chế độ sync kiểm soát cách skill được đưa từ thư mục source của bạn tới thư mục target của công cụ AI.

### Chế độ Merge (mặc định)

```
Source: ~/.config/skillshare/skills/
├── code-review/SKILL.md
├── testing/SKILL.md
└── debugging/SKILL.md

Target: ~/.claude/skills/
├── code-review → ~/.config/skillshare/skills/code-review  (symlink)
├── testing → ~/.config/skillshare/skills/testing           (symlink)
├── debugging → ~/.config/skillshare/skills/debugging       (symlink)
└── my-local-skill/SKILL.md                                 (không động tới)
```

**Cách hoạt động**: Tạo một symlink cho mỗi skill. Mỗi thư mục skill trong target trỏ ngược về source.

**Tính chất chính**: **Không phá hủy**. Skill cục bộ trong thư mục target (như `my-local-skill` ở trên) được giữ nguyên. skillshare chỉ quản lý các symlink do nó tạo.

### Chế độ Copy

```
Source: ~/.config/skillshare/skills/
├── code-review/SKILL.md
├── testing/SKILL.md
└── debugging/SKILL.md

Target: ~/.cursor/skills/
├── code-review/SKILL.md                (bản sao vật lý)
├── testing/SKILL.md                    (bản sao vật lý)
├── debugging/SKILL.md                  (bản sao vật lý)
├── .skillshare-manifest.json           (theo dõi file được quản lý)
└── my-local-skill/SKILL.md             (không động tới)
```

**Cách hoạt động**: Copy vật lý từng skill vào target. File `.skillshare-manifest.json` theo dõi skill nào được quản lý và checksum SHA-256 của chúng. Ở các lần sync sau, chỉ skill đã thay đổi mới được copy lại.

**Tính chất chính**: **Tương thích tối đa**. Hoạt động ở mọi nơi — không cần hỗ trợ symlink. Skill cục bộ được giữ nguyên giống chế độ merge.

### Chế độ Symlink

```
Source: ~/.config/skillshare/skills/
├── code-review/SKILL.md
├── testing/SKILL.md
└── debugging/SKILL.md

Target: ~/.claude/skills → ~/.config/skillshare/skills/  (một symlink duy nhất)
```

**Cách hoạt động**: Thay toàn bộ thư mục target bằng một symlink duy nhất trỏ tới source.

**Tính chất chính**: **Kiểm soát toàn bộ**. Target chính xác là source. Không skill cục bộ nào có thể tồn tại trong target.

## Khi nào dùng chế độ nào

| Yếu tố | Merge | Copy | Symlink |
|--------|-------|------|---------|
| Giữ skill cục bộ | Có | Có | Không |
| Hỗ trợ đa nền tảng | Có thể gặp vấn đề | Hoạt động mọi nơi | Có thể gặp vấn đề |
| Thay đổi ở source được phản ánh | Ngay lập tức | Sau `sync` | Ngay lập tức |
| Xử lý đường dẫn lồng nhau | Làm phẳng (`a/b/c` → `a__b__c`) | Làm phẳng | Cấu trúc gốc |
| Dọn dẹp mục mồ côi | Tự động | Tự động | Không cần |
| Dung lượng đĩa | Tối thiểu (symlink) | Bản sao đầy đủ | Tối thiểu (một symlink) |
| Khuyến nghị cho | Hầu hết người dùng | WSL, Docker, CI | Thiết lập single-source |

### Chọn Merge khi

- Bạn có skill cục bộ trong công cụ AI mà bạn không muốn skillshare quản lý
- Bạn dùng nhiều công cụ AI với các tùy chỉnh cục bộ khác nhau
- Bạn đang áp dụng skillshare từng bước (một số skill được quản lý, một số không)

### Chọn Copy khi

- Nền tảng của bạn hỗ trợ symlink không ổn định (WSL, một số thiết lập Docker)
- Công cụ AI không đi theo symlink đúng cách
- Bạn ở trong pipeline CI/CD hoặc môi trường container
- Bạn muốn target hoạt động độc lập với thư mục source

### Chọn Symlink khi

- skillshare là source skill duy nhất cho một target
- Bạn muốn không chút mơ hồ về thứ có trong target
- Bạn đang thiết lập một môi trường mới tinh

## Xử lý đường dẫn lồng nhau

Trong chế độ merge và copy, đường dẫn source lồng nhau được làm phẳng bằng dấu gạch dưới kép:

```
Source: skills/frontend/react-patterns/SKILL.md
Target: ~/.claude/skills/frontend__react-patterns → skills/frontend/react-patterns
```

Điều này tránh tạo thư mục trong các target kỳ vọng cấu trúc skill phẳng. Trong chế độ symlink, cấu trúc thư mục được giữ nguyên như cũ.

## Dọn dẹp mục mồ côi

Chế độ merge và copy tự động gỡ các mục mồ côi trong lúc `skillshare sync`. Nếu bạn gỡ cài đặt một skill khỏi source, symlink tương ứng (hoặc thư mục đã copy) trong target sẽ được dọn ở lần sync tiếp theo.

```bash
skillshare uninstall old-skill
skillshare sync
# → Pruned orphan: old-skill
```

## Ghi đè chế độ theo từng target

Bạn có thể đặt chế độ khác nhau cho từng target. Cấu hình toàn cục dùng định dạng map:

```yaml
targets:
  claude:
    path: ~/.claude/skills
    mode: merge
  cursor:
    path: ~/.cursor/skills
    mode: copy
```

Cấu hình dự án dùng định dạng danh sách:

```yaml
targets:
  - name: claude
    mode: merge
  - name: cursor
    mode: copy
```

Hoặc đổi chế độ qua CLI:

```bash
skillshare target claude --mode copy
```

## Liên quan

- [Trang khái niệm chế độ sync](/docs/understand/sync-modes)
- [Tham chiếu lệnh `sync`](/docs/reference/commands/sync)
- [Source và targets](/docs/understand/source-and-targets)
