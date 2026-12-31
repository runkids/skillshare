---
sidebar_position: 7
description: Tài liệu tham chiếu cho skillshare status, lệnh hiển thị source, các tracked repo, targets, chính sách audit và trạng thái phiên bản.
---

# status

Hiển thị trạng thái hiện tại của skillshare: source, các tracked repo, targets và phiên bản.

```bash
skillshare status
```

Với `follow_source_links: true`, các liên kết source cấp một không khả dụng tạo một cảnh báo nêu tên liên kết trong khi các skill khỏe mạnh vẫn được liệt kê. Với `--json`, các cảnh báo này đi tới stderr và stdout vẫn là JSON hợp lệ.

## Khi nào nên dùng {#when-to-use}

- Kiểm tra mọi target đã sync chưa sau khi thay đổi
- Xem target nào cần một lần chạy `sync`
- Xác minh các tracked repo đã cập nhật
- Xác minh chính sách audit đang hoạt động (hồ sơ, ngưỡng, chế độ khử trùng lặp)
- Kiểm tra cập nhật CLI hoặc skill

## Đầu ra ví dụ {#example-output}

```
Source
  skills    ~/.config/skillshare/skills  43 skills
  agents    ~/.config/skillshare/agents  2 agents

Tracked repositories
✓ _superpowers  15 skills

Targets                        skills                 agents
  claude     ~/.claude/skills  ✓ 43 linked            ✓ 2
  cursor     ~/.cursor/skills  ✓ 43 linked · 1 local  ✓ 2
  gemini     ~/.gemini/skills  ✓ 43 linked            —
  universal  ~/.agents/skills  ✓ 43 linked            —
  all use merge

Extras
  rules     ~/.claude/rules     2 files · merge
  rules     ~/shared/rules     2 files · merge
  commands  ~/.claude/commands  1 file · merge
  team      ~/.codex            1 file · symlink
  team      ~/.claude           1 file · import

Audit    default · blocks critical
Version  CLI 0.24.0 · skill 0.21.12
! Skill 0.21.13 is available — run skillshare upgrade --skill && skillshare sync
```

## Các mục {#sections}

### Source {#source}

Hiển thị thư mục skill và nó chứa bao nhiêu skill. Khi một thư mục agent tồn tại, nó được hiển thị trên dòng thứ hai kèm số lượng agent. Một `.skillignore` đang hoạt động thêm một dòng với số lượng mẫu và skill bị bỏ qua của nó.

Số lượng source và tracked repo là logic: các bản sao riêng cho agent khớp nhau được tính là một skill. Khi số lượng vật lý khác, đầu ra văn bản hiển thị cả hai, ví dụ `2 skills, 4 variants`. Số lượng đã liên kết/đã sao chép của target vẫn mô tả các mục vật lý được chọn cho target đó.

Khi một skill được cài đặt nhiều hơn một lần từ cùng một repo và đường dẫn, dòng source thêm số lượng, ví dụ `9 skills · 3 installed twice`, và `duplicate_count` trong đầu ra JSON cho biết điều đó. Chạy [`doctor`](./doctor.md#duplicate-installs) để xem các bản sao.

### Tracked Repositories {#tracked-repositories}

Liệt kê các repo git đã cài đặt bằng `--track`, mỗi repo kèm số lượng skill của nó. `✓` nghĩa là repo sạch; `!` thêm `uncommitted changes`, hoặc lỗi git khi trạng thái của nó không đọc được.

### Targets {#targets}

Mỗi target là một hàng: tên của nó, thư mục skill của nó, và tình trạng skill và agent của nó. Một dòng dưới bảng nêu tên các chế độ sync đang dùng.

```
Targets                     skills                agents
  claude  ~/.claude/skills  ✓ 8 linked · 2 local  ✓ 8
  cursor  ~/.cursor/skills  ! 6/8 copied          ! 7/8
  copy: cursor · merge: claude
! 2 skills not synced — run skillshare sync
```

**cột skill:**

| Hiển thị | Ý nghĩa |
|-------|---------|
| `✓ 8 linked` / `✓ 8 copied` | Mọi skill kỳ vọng đều ở đúng chỗ. Các target merge và copy đếm các skill còn lại sau `include`/`exclude` |
| `· 2 local` | Skill riêng của bạn trong thư mục đó, mà sync để yên |
| `! 6/8 linked` | Một số skill chưa được sync; status kết thúc với số lượng và lệnh `sync`. Các skill mà `sync` cố ý bỏ qua (một tên không hợp lệ dưới cách đặt tên `standard` hoặc `prefixed`) không được đếm, vì chạy lại `sync` không thể thêm chúng; `sync` nêu tên chúng |
| `✓ symlinked` | Chế độ symlink: toàn bộ thư mục liên kết tới source |
| `! needs sync` | Chế độ đã thay đổi; chạy `sync` để áp dụng |
| `! has files` / `! not synced yet` | Target chưa từng được sync |
| `✗ links to …` / `✗ broken link` | Thư mục là một liên kết tới nơi khác, hoặc tới hư không |
| `skills off` | Skill bị tắt cho target này |

**cột agent:** `✓ 8` là số agent đã liên kết (các bản sao cập nhật được tính là đã liên kết). `! 7/8` nghĩa là một số bị thiếu; chạy `skillshare sync agents`. Chỉ các agent target này sync mới được đếm: những agent còn lại sau `.agentignore`, include/exclude agent của target và frontmatter `targets` của mỗi agent. Trong dự phòng sao chép, các file cục bộ giống hệt mà skillshare không sở hữu được giữ và đếm là `· 1 local`. `—` nghĩa là target không có thư mục agent. Cột bị bỏ qua khi không có source agent.

Ở cả chế độ toàn cục và dự án, `status` và `doctor` cảnh báo khi các biến thể agent hiện diện và một target skill dùng chế độ symlink: liên kết toàn thư mục phơi bày mọi biến thể. Hãy dùng merge mode hoặc copy mode để định tuyến agent tự động.

### Extras {#extras}

Khi extras được cấu hình, mỗi target extra nhận một hàng:

```
Extras
  rules     .cursor/rules     4 files · merge
  commands  .claude/commands  3 files · merge
```

Mỗi hàng hiển thị extra, thư mục target của nó, số lượng file, và chế độ file được sync: trên Windows không có Developer Mode, một target liên kết file hiển thị `copy`.

### Audit {#audit}

Một dòng với chính sách audit đang hoạt động (từ flag CLI, cấu hình dự án, hoặc cấu hình toàn cục): hồ sơ (`default`, `strict` hoặc `permissive`) và mức độ nghiêm trọng thấp nhất chặn một lần cài đặt (`critical` theo mặc định). Chế độ khử trùng lặp và các bộ phân tích chỉ được nêu tên khi chúng khác mặc định (`global` và mọi bộ phân tích).

### Phiên bản {#version}

Hiển thị phiên bản CLI và skill. Khi một skill mới hơn được phát hành, một dòng cho biết cách cập nhật nó. Khi `.skillignore` vô hiệu hóa skill, nên sync bỏ nó khỏi mọi target không ở chế độ symlink, một dòng cho biết cách bật nó. (Chỉ chế độ toàn cục.)

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--json` | Đầu ra dạng JSON (để viết script/CI) |
| `--project, -p` | Dùng chế độ dự án |
| `--global, -g` | Dùng chế độ toàn cục |
| `--help, -h` | Hiển thị trợ giúp |

## Đầu ra JSON {#json-output}

```bash
skillshare status --json
```

```json
{
  "source": {
    "path": "~/.config/skillshare/skills",
    "exists": true,
    "skillignore": {
      "active": true,
      "files": [".skillignore", "_team-skills/.skillignore"],
      "patterns": ["test-*", "vendor/"],
      "ignored_count": 2,
      "ignored_skills": ["test-draft", "vendor/lib"]
    }
  },
  "skill_count": 12,
  "variant_count": 17,
  "duplicate_count": 0,
  "tracked_repos": [
    {"name": "_team-skills", "skill_count": 5, "variant_count": 10, "dirty": false},
    {"name": "_personal-repo", "skill_count": 3, "variant_count": 3, "dirty": true}
  ],
  "targets": [
    {
      "name": "claude",
      "path": "~/.claude/skills",
      "mode": "merge",
      "status": "merged",
      "synced_count": 8,
      "include": [],
      "exclude": []
    }
  ],
  "agents": {
    "source": "~/.config/skillshare/agents",
    "exists": true,
    "count": 8,
    "targets": [
      {"name": "claude", "path": "~/.claude/agents", "expected": 8, "linked": 8, "drift": false}
    ]
  },
  "audit": {
    "profile": "DEFAULT",
    "threshold": "CRITICAL",
    "dedupe": "GLOBAL",
    "analyzers": []
  },
  "version": "0.17.0"
}
```

`skill_count` đếm các skill logic; `variant_count` đếm các mục source vật lý. Cả hai trường xuất hiện ở cấp cao nhất và trong mỗi tracked repo. `synced_count` của target vẫn là một số đếm vật lý.

Một target có thể có một chuỗi `warning` cho một lỗi cấu hình, chẳng hạn cách đặt tên `prefixed` ngoài copy mode, hoặc cho giới hạn định tuyến agent ở chế độ symlink. Văn bản giải thích cách xử lý nó.

Một target trong `targets` hoặc `agents.targets` có thể có `filter_warnings`, các vấn đề include/exclude mà `sync` báo cho nó: một bộ lọc include không khớp gì trong source, hoặc một bộ lọc exclude loại bỏ mọi thứ bộ lọc include chọn. Đầu ra văn bản in chúng dưới bảng target. Chúng bị bỏ qua ở chế độ symlink, vốn bỏ qua bộ lọc, và khi source không đọc được đầy đủ. Một danh sách `include` với một `exclude` chỉ gồm `*` là cấu hình không hợp lệ mà sync bỏ qua; nó được báo ở đây trong mọi chế độ, dưới dạng `invalid config, sync skips this target: ...`.

Một target trong `agents.targets` có thể có `extension_error`, lý do không tải được extension cho agent của nó. `sync` thất bại với các agent đó cho đến khi tải được. Đầu ra văn bản in lý do này dưới bảng target.

Một tracked repo mà trạng thái git không đọc được có `"status": "unknown"` và `message` chứa lỗi; `dirty` khi đó là false và không có ý nghĩa.

Trường `source.skillignore` chỉ hiện diện khi ít nhất một file `.skillignore` hoặc `.skillignore.local` tồn tại. Khi vắng mặt: `"skillignore": { "active": false }`. Mảng `files` bao gồm các đường dẫn `.skillignore.local` khi hiện diện. Ở chế độ văn bản, dòng `.skillignore` hiển thị `(.local active)` khi bất kỳ `.skillignore.local` nào đang hiệu lực.

Đầu ra JSON được hỗ trợ ở cả chế độ toàn cục và dự án.

## Chế độ dự án {#project-mode}

Trong một thư mục dự án, status hiển thị source, targets và extras của dự án, với đường dẫn tương đối so với gốc dự án:

```bash
skillshare status        # Tự động phát hiện nếu .skillshare/ tồn tại
skillshare status -p     # Chế độ dự án rõ ràng
```

### Đầu ra ví dụ {#example-output-1}

```
Source
  skills    .skillshare/skills  3 skills
  agents    .skillshare/agents  4 agents
  .skillignore: 3 patterns, 0 skills ignored

Targets                   skills      agents
  claude  .claude/skills  ✓ 3 linked  ✓ 4
  cursor  .cursor/skills  ✓ 3 linked  ✓ 4
  all use merge

Extras
  rules     .cursor/rules     4 files · merge
  commands  .claude/commands  3 files · merge

Audit    default · blocks critical
```

Status dự án không hiển thị các mục Tracked Repositories hay Phiên bản (đây là các tính năng chỉ toàn cục).

## Xem thêm {#see-also}

- [sync](/docs/reference/commands/sync) — Sync skill tới các target
- [diff](/docs/reference/commands/diff) — Hiển thị khác biệt chi tiết
- [doctor](/docs/reference/commands/doctor) — Chẩn đoán vấn đề
- [Skill của dự án](/docs/understand/project-skills) — Khái niệm chế độ dự án
