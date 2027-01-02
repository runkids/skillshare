---
sidebar_position: 2
description: Tài liệu tham chiếu cho skillshare sync, lệnh đẩy skill từ source tới mọi target.
---

# sync

Đẩy skill từ source tới mọi target.

Dùng `skillshare sync hooks` cho hook gốc (native) (xem [hooks](./hooks.md)).
Dùng `skillshare sync mcp` cho cài đặt MCP connection, hoặc `skillshare sync --all`
để bao gồm skill, agent, extras, MCP và hook. Việc sync MCP dùng quyền sở hữu mục (entry ownership) và kiểm tra xung đột thay vì symlink skill. Xem [mcp](/docs/reference/commands/mcp).

:::info Vì sao sync là một lệnh riêng?
Các thao tác như `install` và `uninstall` chỉ sửa source — sync truyền thay đổi tới các target. Nhờ vậy bạn có thể gom nhiều thay đổi, xem trước bằng `--dry-run`, và kiểm soát thời điểm các target được cập nhật. Xem [Vì sao Sync là một bước riêng](/docs/understand/source-and-targets#why-sync-is-a-separate-step).
:::

## Biến thể skill theo agent {#agent-specific-skill-variants}

Trong một tracked repo, `skills/<known-agent>/<skill-path>/SKILL.md` chỉ được nhận diện là biến thể dành riêng cho agent khi cùng một đường dẫn skill đầy đủ tồn tại dưới ít nhất hai agent chuẩn (canonical) khác nhau trong cùng thư mục cha `skills/`. Chỉ các alias của một agent thì không đủ điều kiện. Một category đơn lẻ như `skills/agents/planner` vẫn là một skill thông thường.

Ở chế độ `merge`/`copy`, các biến thể được định tuyến tới agent khớp, bao gồm alias và target tài khoản. Các target tương thích dùng chung một thư mục skill sẽ chọn hợp của các định danh agent của chúng: Codex và `universal` dùng chung `~/.agents/skills` sẽ giữ các biến thể của Codex. Mỗi bên đọc đều thấy hợp dùng chung đó; các cài đặt không tương thích vẫn tạo chẩn đoán chồng chéo/xung đột. Ghi đè target cục bộ tại source được chỉ định rõ và định tuyến theo frontmatter vẫn giữ ưu tiên, và các ignore cùng bộ lọc include/exclude vẫn được áp dụng.

Tóm tắt source và repo đếm skill logic một lần và hiển thị biến thể vật lý riêng, ví dụ `2 skills, 4 variants`. Các thao tác sync theo từng target vẫn là số đếm vật lý. Chế độ symlink toàn thư mục phơi bày mọi biến thể; `status` và `doctor` giải thích giới hạn này và khuyến nghị dùng `merge` hoặc `copy` để định tuyến tự động.

## Khi nào nên dùng {#when-to-use}

- Sau khi cài đặt, gỡ cài đặt hoặc sửa skill — truyền thay đổi tới mọi target
- Sau khi đổi chế độ sync của một target — áp dụng chế độ mới
- Định kỳ để bảo đảm mọi target đều đã sync

## Tổng quan lệnh {#command-overview}

| Loại | Lệnh | Hướng |
|------|---------|-----------|
| **Sync cục bộ** | `sync` / `collect` | Source ↔ Targets |
| **Sync từ xa** | `push` / `pull` | Source ↔ Git Remote |

- `sync` = Phân phối từ Source tới Targets
- `collect` = Collect từ Targets trở lại Source
- `push` = Đẩy lên git remote
- `pull` = Kéo từ git remote và sync

## Tổng quan {#overview}

```mermaid
flowchart TD
    REMOTE["`Remote
(git)`"]
    SOURCE["`SOURCE
~/.config/skillshare/skills/`"]
    CLAUDE["Claude"]
    CURSOR["Cursor"]
    CODEX["Codex"]

    SOURCE -- push --> REMOTE
    REMOTE -- pull --> SOURCE
    SOURCE -- sync --> CLAUDE
    SOURCE -- sync --> CURSOR
    SOURCE -- sync --> CODEX
    CLAUDE -- collect --> SOURCE
    CURSOR -- collect --> SOURCE
    CODEX -- collect --> SOURCE
```

| Lệnh | Hướng | Mô tả |
|---------|-----------|-------------|
| `sync` | Source → Targets | Đẩy skill tới mọi target |
| `collect <target>` | Target → Source | Collect skill từ target về source |
| `push` | Source → Remote | Commit và push lên git |
| `pull` | Remote → Source → Targets | Kéo từ git, rồi sync |

---

## Chế độ dự án {#project-mode}

Khi `.skillshare/config.yaml` tồn tại trong thư mục hiện tại, sync tự động phát hiện chế độ dự án:

```bash
cd my-project/
skillshare sync          # Tự động phát hiện chế độ dự án
skillshare sync -p       # Chế độ dự án tường minh
```

**Sync dự án** mặc định dùng chế độ `merge` (symlink theo từng skill), nhưng mỗi target có thể được đặt sang chế độ `copy` hoặc `symlink` qua `skillshare target <name> --mode copy -p`. Target skill của dự án không được backup, vì chúng tái tạo được từ source. Target agent thì có, trong `.skillshare/backups/`.

Khi sync tiếp nhận một skill đã khai báo được di chuyển thủ công, chỉ mục dự án, ignore rule và pin lock hiện có của riêng skill đó đi theo lần di chuyển. Một bản ghi cài đặt cũ (stale) đơn thuần không làm thay đổi `config.yaml`, `.gitignore` hay `skills.lock.json`, và các bản cài đặt từ xa khác trong source không được thêm vào danh sách `skills:` của dự án.

```
.skillshare/skills/                 .claude/skills/
├── my-skill/          ────────►    ├── my-skill/ → (symlink)
├── pdf/               ────────►    ├── pdf/      → (symlink)
└── ...                             └── local/    (preserved)
```

### Dọn dẹp sau khi đường dẫn mặc định di chuyển {#project-path-cleanup}

Cấu hình dự án lưu tên target, không lưu đường dẫn, nên một target đi theo mặc định tích hợp sẵn của nó. Khi một công cụ đổi mặc định đó — như goose và openhands đã làm khi chuyển sang `.agents/skills` — các skill skillshare đã ghi vào thư mục cũ vẫn còn lại, và công cụ đọc cả hai vị trí rồi liệt kê mỗi skill hai lần.

Sync dự án loại bỏ chúng. Với mỗi target không có `path:` tường minh, nó xem các thư mục mà runtime của target đó cũng quét, và trong bất kỳ thư mục nào không có target đã cấu hình nào ghi vào, nó loại bỏ các mục skillshare đã tạo. Thư mục bạn tự tạo và symlink trỏ ra ngoài dự án không bao giờ bị đụng tới.
Việc dọn dẹp tương tự chạy khi bạn xóa một target khỏi `.skillshare/config.yaml`
mà thư mục của nó được một target khác đọc: bỏ `claude` và giữ `goose`, lần sync của goose sẽ loại bỏ các liên kết skillshare để lại trong `.claude/skills`. `target remove`
chuyển các liên kết đó thành bản sao, mà việc dọn dẹp này để yên; nó
cảnh báo những target nào vẫn đọc chúng.

```
  Cleaned 1 leftover skill from .goose/skills: 'goose' also reads that folder; its skills are in .agents/skills
```

Đặt `path:` tường minh cho một target sẽ loại target đó khỏi việc dọn dẹp, và
`--dry-run` xem trước những gì sẽ bị loại bỏ mà không thay đổi gì.

---

## Sync

Đẩy skill từ source tới mọi target.

```bash
skillshare sync              # Sync skill tới mọi target
skillshare sync agents       # Chỉ sync agent
skillshare sync --all        # Sync skill + agent + extras + MCP + hook
skillshare sync --dry-run    # Xem trước thay đổi
skillshare sync -n           # Dạng ngắn
skillshare sync --force      # Ghi đè mọi skill được quản lý
skillshare sync -f           # Dạng ngắn
```

| Flag | Ngắn | Mô tả |
|------|-------|-------------|
| `--all` | | Sync thêm agent, extras, MCP và hook sau skill (plugin chỉ với `--plugins`) |
| `--plugins` | | Cùng với `--all`, sync thêm plugin ở bước cuối; là lỗi nếu không có `--all` |
| `--dry-run` | `-n` | Xem trước thay đổi mà không ghi |
| `--force` | `-f` | Ghi đè mọi mục được quản lý bất kể checksum (chế độ `copy`) hoặc thay thư mục hiện có bằng symlink (chế độ `merge`), và loại bỏ những gì một [thư mục source trống](../targets/configuration.md#empty-source-folders) để lại trong các target. Agent và extras cần `sync agents --force`, `sync extras --force` hoặc `--all` |
| `--json` | | Đầu ra dạng JSON |
| `--quiet` | `-q` | Ẩn tóm tắt token, cảnh báo ngân sách và gợi ý đồng bộ agent |

### Đầu ra JSON {#json-output}

Ở chế độ toàn cục, Skillshare cảnh báo về các khóa không nhận diện được trong `config.yaml`. Ví dụ, hãy sửa `targets.claude.skills.excludes` thành `targets.claude.skills.exclude`. Khóa viết sai bị bỏ qua nên quá trình đồng bộ vẫn có thể sao chép hoặc liên kết các skill bạn muốn loại trừ. Mảng `warnings` ở cấp cao nhất liệt kê các khóa này ngay cả khi dùng `--dry-run`.

Khi không tìm thấy thư mục của các dự án đã đăng ký, `sync` ở chế độ toàn cục và `sync --all` báo số dự án bị bỏ qua trong mảng `warnings` ở cấp cao nhất, kể cả khi dùng `--dry-run`.

```bash
skillshare sync --json
```

```json
{
  "targets": 3,
  "linked": 12,
  "local": 2,
  "updated": 0,
  "pruned": 1,
  "ignored_count": 2,
  "ignored_skills": ["_team/vendor/lib", "test-draft"],
  "dry_run": false,
  "duration": "0.234s",
  "warnings": ["source link _dev-skills not followed: target is missing; kept existing target entries, nothing pruned this run"],
  "details": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 8,
      "local": 2,
      "updated": 0,
      "pruned": 1
    },
    {
      "name": "cursor",
      "mode": "merge",
      "linked": 4,
      "local": 0,
      "updated": 0,
      "pruned": 0
    }
  ],
  "context_cost": {
    "groups": [
      {
        "targets": ["claude", "cursor"],
        "always_loaded_tokens": 12400,
        "on_demand_tokens": 58200
      }
    ]
  }
}
```

Các trường `ignored_count` và `ignored_skills` hiển thị skill bị loại trừ bởi `.skillignore` (và `.skillignore.local` nếu có). Chúng bị lọc lúc phát hiện và chỉ tới được các target ở chế độ `symlink`, nơi `context_cost` vẫn đếm chúng. Khi `.skillignore.local` đang hoạt động, đầu ra văn bản bao gồm một gợi ý source `.local`. Xem [.skillignore](/docs/reference/appendix/file-structure#skillignore-optional) để biết cú pháp pattern.

`warnings` xuất hiện khi một source link cấp một không được đi theo (xem [`follow_source_links`](../targets/configuration.md#follow_source_links)), hoặc khi hai skill mà một target `standard` hay `prefixed` sync trùng tên: chúng sync dưới tên đường dẫn đầy đủ của chúng, và cảnh báo nêu tên chúng. Một lần chạy giữ lại các mục target vì target của liên kết không khả dụng sẽ nói rõ điều đó ở đó; `pruned` là `0` trong trường hợp đó theo thiết kế. Nó cũng liệt kê mỗi target không backup được trước khi sync (`backup failed for <target>`), và một lần dọn dẹp backup cũ thất bại (`backup cleanup failed`). Một lần sync thường vẫn chạy; với `--force`, một target không backup được sẽ được giữ nguyên và báo là thất bại. `sync agents --json` cũng báo những điều đó trong `warnings` ở cấp cao nhất.

Khi một lần chạy dừng trước khi sync skill tới bất kỳ target nào, ví dụ vì thư mục source skill bị thiếu, `error` ở cấp cao nhất cho biết lý do. Trong một dự án, `sync --all --json` vẫn sync agent khi thư mục đó bị thiếu, và liệt kê chúng dưới `agents`.

Mỗi mục `details` có thể có `warnings` riêng: các dòng đầu ra văn bản in dưới target đó, chẳng hạn bộ lọc include không khớp skill nào, bộ lọc exclude loại bỏ mọi skill mà bộ lọc include chọn, một mục không cắt tỉa (prune) được, một skill bị copy mode bỏ lại vì không đi theo được một liên kết bên trong nó, các bản sao cũ được giữ lại vì một skill như vậy bị bỏ lại, hoặc skill được giữ lại vì [thư mục source của chúng trống hoặc không đọc được](../targets/configuration.md#empty-source-folders).

`sync agents --json` in một hàng cho mỗi target agent, cùng hình dạng như một mục `details`, với `error` được đặt khi target đó thất bại. Một lần chạy dừng trước khi sync bất kỳ target nào, ví dụ vì không đọc được source của agent, sẽ đặt `error` ở cấp cao nhất. `sync --all --json` thêm các hàng tương tự dưới dạng `agents`:

```json
{
  "agents": [
    {
      "name": "claude",
      "mode": "merge",
      "linked": 0,
      "local": 0,
      "updated": 0,
      "pruned": 0,
      "warnings": ["claude: agents include filter \"tutr\" matches no agent in the source, so it adds nothing to this target"]
    }
  ],
  "duration": "1ms"
}
```

### Điều gì xảy ra {#what-happens}

```mermaid
flowchart TD
    TITLE["skillshare sync"]
    S1["1. Backup các target (trong dự án, chỉ agent)"]
    S2["2. Với mỗi target"]
    MERGE["chế độ merge"]
    SYMLINK["chế độ symlink"]
    S3["3. Báo cáo kết quả"]
    TITLE --> S1 --> S2
    COPY["chế độ copy"]
    S2 --> MERGE --> S3
    S2 --> COPY --> S3
    S2 --> SYMLINK --> S3
```

Một [dự án](./project.md) bật [`git_exclude`](./project.md#git-exclude) cũng được liệt kê những gì sync đã đưa vào nó trong `.git/info/exclude` của checkout. Một lần chạy thử để yên file đó.

### Khi một target thất bại {#when-a-target-fails}

Sync chạy mọi target; một target thất bại không ngăn các target còn lại. Một target thất bại khi việc sync nó gặp lỗi, hoặc khi cài đặt riêng của nó trong cấu hình không hợp lệ, ví dụ đường dẫn skill của nó là một file thay vì thư mục hoặc `mode` của nó không xác định. Một target có cài đặt không hợp lệ bị bỏ qua đối với skill và agent trong lần chạy đó. Mỗi target thất bại được báo cáo (`✗ <target>  invalid config: …` trong đầu ra văn bản, `error` trong mục `details` của `--json`), và lệnh thoát với mã khác 0 sau khi các target còn lại đã sync.

Các vấn đề với cấu hình nói chung vẫn ngăn sync trước khi bất kỳ target nào chạy: thư mục source bị thiếu hoặc không hợp lệ, `mode` hoặc `target_naming` toàn cục không hợp lệ, `git_root` không hợp lệ, hoặc extras không hợp lệ.

### Đầu ra mẫu {#example-output}

```text
$ skillshare sync
✓ Backup       claude, claude-work, cursor, gemini, opencode, universal → ~/.local/share/skillshare/backups/2026-09-28_12-52-50
✓ claude       43 linked · 1 pruned
✓ claude-work  43 linked · 1 pruned
✓ cursor       43 linked · 1 local · 1 pruned
✓ gemini       43 linked · 1 pruned
✓ opencode     43 linked · 1 pruned
✓ universal    43 linked · 1 pruned

✓ Synced 43 skills to 6 targets · 0.0s
  Context  ~1.2K tokens always loaded · ~18.5K on demand
```

Khi một thư mục bạn tạo đã nằm trên tên mà một skill sync tới, sync giữ thư mục của bạn và không cài đặt skill. Điều tương tự áp dụng cho một liên kết công cụ khác đặt ở đó: liên kết trỏ ra ngoài source và manifest không ghi lại. Mỗi target có thư mục như vậy nhận một dòng nêu vài thư mục đầu tiên (`kept local: a, b (sync --force replaces them)`), và chúng được tính là `local` thay vì đã cập nhật (up to date). `skillshare diff` liệt kê chúng là `Local override`.

---

## Collect

Collect skill từ một target trở lại source.

```bash
skillshare collect claude           # Collect từ Claude
skillshare collect claude --dry-run # Xem trước
skillshare collect --all            # Collect từ mọi target
```

**Khi nào nên dùng**: Bạn đã tạo/sửa một skill trực tiếp trong một target (ví dụ `~/.claude/skills/`) và muốn đưa nó về source.

```mermaid
flowchart TD
    TITLE["skillshare collect claude"]
    S1["1. Tìm skill cục bộ trong target"]
    S2["2. Sao chép vào source"]
    S3["3. Thay bằng symlink"]
    TITLE --> S1 --> S2 --> S3
```

**Sau khi collect:**
```bash
skillshare collect claude
skillshare sync  # ← Phân phối tới các target khác
```

---

## Pull

Kéo từ git remote và sync tới mọi target.

```bash
skillshare pull              # Kéo từ git remote
skillshare pull --dry-run    # Xem trước
```

**Khi nào nên dùng**: Bạn đã push thay đổi từ một máy khác và muốn sync chúng về đây.

```mermaid
flowchart TD
    TITLE["skillshare pull"]
    S1["1. git pull"]
    S2["2. skillshare sync"]
    TITLE --> S1 --> S2
```

---

## Push

Commit và push source lên git remote.

```bash
skillshare push                  # Thông điệp tự động tạo
skillshare push -m "Add pdf"     # Thông điệp tùy chỉnh
```

```mermaid
flowchart TD
    TITLE["skillshare push -m 'Add pdf skill'"]
    S1["`cd source
git add → commit → push`"]
    TITLE --> S1
```

**Xử lý xung đột:**
- Nếu remote đi trước, `push` thất bại → chạy `pull` trước

---

## Tương thích với trình quản lý dotfiles {#dotfiles-manager-compatibility}

Nếu bạn dùng một trình quản lý dotfiles (GNU Stow, chezmoi, yadm, bare-git) tạo symlink cho thư mục source hoặc target của bạn, skillshare xử lý minh bạch:

```
# Trình quản lý dotfiles tạo:
~/.config/skillshare/skills/ → ~/dotfiles/ss-skills/     # source là symlink
~/.claude/skills/            → ~/dotfiles/claude-skills/  # target là symlink
```

- **Source là symlink** — mọi lệnh (`sync`, `update`, `uninstall`, `list`, `diff`, `install`) phân giải symlink trước khi duyệt, nên skill được phát hiện đúng. Symlink nối chuỗi (liên kết → liên kết → thư mục thật) cũng hoạt động.
- **Target là symlink** — `sync` phát hiện symlink target **không** do skillshare tạo và giữ nguyên nó. Skill được sync vào thư mục đã phân giải.
- **Status/diff/collect** — `status`, `diff`, và `collect` đi theo symlink target bên ngoài thay vì báo xung đột.
- **Backup/restore** — `backup` và `restore` dùng thư mục mà một symlink target bên ngoài dẫn tới và giữ liên kết. `target remove` giữ liên kết và dọn thư mục nó dẫn tới.

:::info Cách sync quyết định
Khi thư mục target là một symlink, sync kiểm tra xem nó có trỏ tới thư mục source skillshare không. Chỉ symlink do chế độ `symlink` của chính skillshare tạo mới bị loại bỏ trong quá trình chuyển đổi chế độ — symlink bên ngoài (từ trình quản lý dotfiles) luôn được giữ nguyên.
:::

---

## Các chế độ sync {#sync-modes}

| Chế độ | Hành vi | Trường hợp dùng |
|------|----------|----------|
| `merge` | Mỗi skill được tạo symlink riêng | **Mặc định.** Giữ nguyên skill cục bộ. |
| `copy` | Mỗi skill được sao chép thành file thật | Thiết lập ưu tiên tương thích, đưa skill vào repo dự án (vendoring), hoặc môi trường nơi hành vi symlink không đáng tin cậy. |
| `symlink` | Toàn bộ thư mục là một symlink | Bản sao chính xác ở mọi nơi. |

Ghi đè theo từng target vẫn là nút tinh chỉnh chính:

```bash
skillshare target <name> --mode copy
skillshare sync
```

Gợi ý tương thích được in bởi [`doctor`](./doctor.md), không phải bởi `sync`. Target ví dụ của nó được chọn theo ưu tiên này:
`cursor` → `antigravity` → `copilot` → `opencode`.
Nếu không target nào trong số này tồn tại (hoặc chúng đã chạy `copy`), không gợi ý tương thích nào được hiển thị.

Xem [Các chế độ sync](/docs/understand/sync-modes) để có ma trận quyết định trung lập.

### Bộ lọc include/exclude theo từng target {#per-target-includeexclude-filters}

Ở chế độ `merge` và `copy`, mỗi target có thể định nghĩa pattern `include` / `exclude` trong cấu hình:

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*]
  claude:
    path: ~/.claude/skills
    exclude: [codex-*]
```

- Việc khớp dựa trên tên target phẳng (ví dụ `team__frontend__ui`)
- Một pattern `include` không khớp skill nào được báo cáo, vì target như vậy không sync gì và loại bỏ những gì pattern trước đã liên kết. Bộ lọc vẫn dùng tên phẳng ngay cả khi `target_naming: standard` hoặc `prefixed` đặt tên mục target theo `SKILL.md`
- Một `exclude` loại bỏ mọi skill mà `include` chọn, chẳng hạn `include: [tdd]` với `exclude: ["t*"]`, cũng được báo cáo, vì target không nhận skill nào. Bộ lọc agent nhận cả hai cảnh báo
- Một danh sách `include` với pattern `exclude` chỉ gồm `*`, chẳng hạn `exclude: ["*"]`, là cấu hình không hợp lệ, vì không gì có thể sync được: `sync` bỏ qua target đó và báo lỗi, `status` và `doctor` hiển thị nó, và các lệnh `target` và `project`, TUI danh sách target và dashboard từ chối lưu nó. `exclude: ["*"]` không có `include` vẫn được phép
- `include` được áp dụng trước, rồi tới `exclude`
- `diff`, `status`, `doctor`, và độ lệch (drift) trên UI đều dùng tập kỳ vọng đã lọc
- Ở chế độ `symlink`, bộ lọc bị bỏ qua
- Ở chế độ `copy`, bộ lọc hoạt động giống chế độ `merge`
- `sync` loại bỏ các mục đã liên kết từ source hoặc được quản lý hiện có mà nay bị loại trừ
- Các target dùng chung một thư mục cần cùng bộ lọc, chế độ và cách đặt tên target (bộ lọc và cách đặt tên không quan trọng khi cả hai dùng chế độ `symlink`); nếu không mỗi lần sync sẽ hoàn tác lần kia và `sync` cảnh báo (xem [`sync` cứ hiển thị cùng các thay đổi](/docs/troubleshooting/common-errors#sync-keeps-showing-the-same-changes))

Xem [Cấu hình](/docs/reference/targets/configuration#include--exclude-target-filters) để biết chi tiết đầy đủ.

:::tip
Đây chỉ là một trong ba lớp lọc. Xem [Lọc skill](/docs/how-to/daily-tasks/filtering-skills) để có hướng dẫn đầy đủ bao quát `.skillignore`, `targets` trong SKILL.md, và bộ lọc target.
:::

### Ví dụ hành vi bộ lọc {#filter-behavior-examples}

Giả sử source chứa:
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`
- `team__frontend__ui`

#### Chỉ `include` {#include-only}

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*, core-*]
```

Sau `sync`, codex nhận:
- `core-auth`
- `core-docs`
- `codex-agent`
- `codex-experimental`

Dùng cách này khi một target chỉ nên nhận một tập con được chọn lọc.

#### Chỉ `exclude` {#exclude-only}

```yaml
targets:
  claude:
    path: ~/.claude/skills
    exclude: ["codex-*", "*-experimental"]
```

Sau `sync`, claude nhận:
- `core-auth`
- `core-docs`
- `team__frontend__ui`

Dùng cách này khi một target nên nhận "gần như mọi thứ" trừ các nhóm cụ thể.

#### `include` + `exclude`

```yaml
targets:
  cursor:
    path: ~/.cursor/skills
    include: [core-*, codex-*]
    exclude: ["*-experimental"]
```

Sau `sync`, cursor nhận:
- `core-auth`
- `core-docs`
- `codex-agent`

`codex-experimental` đầu tiên được bao gồm, rồi bị `exclude` loại bỏ.

#### Điều gì bị loại bỏ khi bộ lọc thay đổi {#what-gets-removed-when-filters-change}

Khi một bộ lọc được cập nhật và `sync` chạy:
- Liên kết skillshare đã tạo cho skill source nay bị lọc ra sẽ bị cắt tỉa (prune)
- Một symlink/junction còn sống trỏ vào source mà skillshare chưa từng theo dõi được giữ nguyên và tính là cục bộ
- Thư mục cục bộ không phải symlink đã có trong target được giữ nguyên

### Chế độ Merge (Mặc định) {#merge-mode-default}

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/                         ~/.claude/skills/
├── my-skill/        ────────►  ├── my-skill/ → (symlink)
├── another/         ────────►  ├── another/  → (symlink)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

### Chế độ Copy {#copy-mode}

```
Source                          Target (cursor)
─────────────────────────────────────────────────────────────
skills/                         ~/.cursor/skills/
├── my-skill/        ────copy►  ├── my-skill/    (real files)
├── another/         ────copy►  ├── another/     (real files)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

Cả chế độ `merge` và `copy` đều ghi `.skillshare-manifest.json` để theo dõi skill được quản lý. Ở chế độ `copy`, checksum cho phép sync tăng dần (skill không đổi bị bỏ qua); `--force` ghi đè tất cả.

Khi một skill biến mất khỏi source, chế độ `copy` và `merge` giữ bản sao ở target của nó nếu nó có sửa đổi cục bộ hoặc không kiểm chứng được. Dùng `--force` để loại bỏ nó.

### Chế độ Symlink {#symlink-mode}

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/              ────────►  ~/.claude/skills → (symlink to source)
├── my-skill/
├── another/
└── ...
```

### Đổi chế độ {#change-mode}

```bash
skillshare target claude --mode merge
skillshare target claude --mode copy
skillshare target claude --mode symlink
skillshare sync  # Áp dụng thay đổi
```

### Cảnh báo an toàn {#safety-warning}

> **Ở chế độ symlink, xóa qua target sẽ xóa source!**
> ```bash
> rm -rf ~/.claude/skills/my-skill  # ❌ Xóa khỏi SOURCE
> skillshare target remove claude   # ✅ Cách an toàn để hủy liên kết
> ```

---

## Backup {#backup}

Các backup được tạo **tự động** trước `sync` và `target remove`.

Vị trí: `~/.local/share/skillshare/backups/<timestamp>/`

Một ảnh chụp (snapshot) chỉ ghi lại nội dung target **cục bộ**. Symlink ở chế độ `merge` bị bỏ qua — chúng trỏ vào source của bạn và `sync` tái tạo chúng — nên ảnh chụp vẫn nhỏ dù skill của bạn lớn tới đâu. Chính sách lưu giữ được áp dụng tự động sau mỗi lần sync. Xem [Điều gì được backup](/docs/reference/commands/backup#what-gets-backed-up) và [Backup & Dung lượng đĩa](/docs/reference/commands/backup#backups--disk-space).

Nếu một backup thất bại, một lần `sync` thường cảnh báo và tiếp tục, vì nó giữ các file cục bộ. `sync --force` thay thế chúng, nên nó không thay đổi gì trong một target mà nó không backup được, báo target đó là thất bại, và sync các target còn lại.

### Backup thủ công {#manual-backup}

```bash
skillshare backup              # Backup mọi target
skillshare backup claude       # Backup một target cụ thể
skillshare backup --list       # Liệt kê mọi backup
skillshare backup --cleanup    # Loại bỏ ảnh chụp cũ và thư mục chưa hoàn tất bị bỏ rơi
skillshare backup --dry-run    # Xem trước
```

### Đầu ra mẫu {#example-output-1}

```
$ skillshare backup --list

Backups
─────────────────────────────────────────
  2026-01-20_15-30-00/
    claude/    5 skills, 2.1 MB
    cursor/    5 skills, 2.1 MB
  2026-01-19_10-00-00/
    claude/    4 skills, 1.8 MB
```

---

## Restore {#restore}

Restore target từ backup.

```bash
skillshare restore claude --force                             # Backup mới nhất
skillshare restore claude --from 2026-01-19_10-00-00 --force  # Backup cụ thể
skillshare restore claude --dry-run                           # Xem trước
```

`--force` thay thế toàn bộ thư mục, nên các tệp được thêm sau khi backup sẽ bị xóa. Hãy chạy lệnh với `--dry-run` trước để kiểm tra.

```mermaid
flowchart TD
    CMD["skillshare restore claude --force"]
    FIND["1. Tìm backup mới nhất"]
    STAGE["2. Chuẩn bị một bản sao bên cạnh target"]
    SWAP["3. Di chuyển target sang một bên và cài đặt bản sao"]
    CMD --> FIND --> STAGE --> SWAP
```

---

## Sync agent {#agent-sync}

Agent được sync riêng khỏi skill. Dùng `sync agents` để chỉ sync agent, hoặc `sync --all` để bao gồm skill, agent, extras, MCP, và hook:

```bash
skillshare sync              # Chỉ sync skill (mặc định)
skillshare sync agents       # Chỉ sync agent
skillshare sync --all        # Sync skill + agent + extras + MCP + hook
```

Sau khi `skillshare sync` thành công, nếu còn agent cần thêm hoặc cập nhật, CLI sẽ gợi ý chạy `skillshare sync agents`. Một agent bị thiếu ở nhiều đích chỉ được tính một lần. Gợi ý không xuất hiện khi dùng `--quiet`, `--json`, `--dry-run` hoặc chỉ định rõ `sync skills`.

Sync agent hỗ trợ cả ba chế độ (`merge`, `copy`, `symlink`), khớp với chế độ đã cấu hình của target. Trên Windows không có Developer Mode, chế độ `merge` sao chép file agent thay vì liên kết chúng và in `! <target>: agents file links need Windows Developer Mode; copying instead`; xem [xử lý sự cố Windows](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead). Chỉ các target có định nghĩa đường dẫn `agents` mới nhận sync agent. Xem [Agent — Target được hỗ trợ](/docs/understand/agents#supported-targets) để có danh sách đầy đủ.

Dọn dẹp mồ côi (orphan), lọc `.agentignore`, và bộ lọc include/exclude theo từng target đều hoạt động giống như với skill. Ở chế độ `merge`, dọn dẹp mồ côi chỉ loại bỏ liên kết hỏng và liên kết trỏ vào source của agent; liên kết còn sống tới file agent ở nơi khác và file cục bộ được giữ nguyên.

Khi file của riêng bạn, hoặc một liên kết còn sống tới một file ở nơi khác, đã mang tên của một agent, sync giữ nó ở chế độ `merge` và `copy` và in `! <target>: kept local agents: reviewer.md (sync agents --force replaces them)`. `diff agents` liệt kê nó là `Local override`. Một thư mục mang tên đó mà có nội dung vẫn được giữ lại kể cả khi dùng `--force`: hãy chuyển nó đi trước. Một target có [phần mở rộng](/docs/understand/agents#extensions) ghi đè bất cứ thứ gì mang tên đầu ra của nó.

---

## Sync plugin {#sync-plugins}

`sync plugins [name]` là alias của [`plugin sync`](./plugin.md). Plugin bị
**loại trừ khỏi `sync --all`** trừ khi bạn thêm `--plugins`, và dùng
thao tác cài đặt gốc thay vì các chế độ sync skill.

Plugin là opt-in vì sync plugin là một loại công việc khác. Skill, agent,
extras, MCP và hook chỉ ghi file; sync plugin chạy trình cài đặt gốc của mỗi Agent, có thể dùng mạng, chuẩn bị ảnh chụp source, mất nhiều thời gian hơn và thất bại
theo nhiều cách hơn. `skillshare sync --all --plugins` chạy sync plugin cuối cùng, sau mọi
loại khác, đúng như `sync plugins` không có `--target`, ở chế độ toàn cục hay dự án
và với `--dry-run` và `--json`. Nó không bao giờ mở TUI plugin. `--force` và
`--quiet` không áp dụng cho bước plugin. Một plugin thất bại khiến lệnh thoát với mã
khác 0, như một thất bại ở bất kỳ loại nào khác. Bước plugin không chạy khi bất kỳ
bước nào trước đó thất bại, kể cả extras. Với `--json`, kết quả được thêm dưới dạng
`plugins` (`plan`, cộng thêm `result` trừ khi `--dry-run`, và `error` khi thất bại). `--plugins`
không có `--all` là một lỗi; hãy dùng `skillshare sync plugins`.

```bash
skillshare sync plugins --dry-run --json
skillshare sync plugins demo --target claude --no-tui
```

`plugin enable` và `plugin disable` chỉ lưu lựa chọn target. Lần sync plugin
tiếp theo cài đặt các binding đã chọn và gỡ cài đặt những binding đã bỏ chọn trong khi giữ
định nghĩa của chúng. Plugin không được quản lý không bị ảnh hưởng. Sync plugin chấp nhận `--target`,
`--dry-run`, `--json`, `--no-tui`, `--revision`, và các flag chế độ; `--force` và `--quiet`
không áp dụng, và bản thân `sync plugins` không nhận `--all` (dùng `sync --all --plugins`). Xem [plugin](./plugin.md) để biết
yêu cầu client gốc, phạm vi dự án, và khôi phục khi thất bại một phần.

Một lần sync plugin bỏ qua một Agent mà CLI của nó chưa được cài đặt trên máy này, in
`skipped: <agent> (not installed here)` một lần cho mỗi Agent và liệt kê nó trong
`skippedTargets` với `--json`; nêu tên nó bằng `--target` vẫn thất bại. Một CLI đã
cài đặt nhưng thất bại vẫn chặn việc sync.

## Sync extras {#sync-extras}

Sync tài nguyên không phải skill (rules, lệnh, prompt, v.v.) tới các thư mục tùy ý. Extras được cấu hình riêng khỏi skill và có thư mục source riêng.

```bash
skillshare sync extras            # Sync mọi extras đã cấu hình
skillshare sync extras --dry-run  # Xem trước thay đổi
skillshare sync extras --force    # Ghi đè file xung đột
skillshare sync --all             # Sync skill + agent + extras + MCP + hook
```

| Flag | Ngắn | Mô tả |
|------|-------|-------------|
| `--dry-run` | `-n` | Xem trước thay đổi mà không ghi |
| `--force` | `-f` | Ghi đè file xung đột tại target. Một file bị thay thế được giữ trong [lịch sử file](/docs/reference/commands/backup#file-history) |

`--json` trả trạng thái thoát khác 0 khi sync extras có lỗi. `sync --all` cũng thoát
khác 0 khi một target extras thất bại, có hoặc không có `--json`. Một extra mà thư mục
source của nó không tồn tại bị bỏ qua kèm gợi ý, không được tạo. Đối với extras một file,
`--dry-run` cũng báo các sửa đổi sẽ được backup trước khi thay thế.

:::info Hỗ trợ cả hai chế độ
`sync extras` hoạt động ở cả chế độ toàn cục và dự án. Dùng `sync --all` để sync skill, agent, extras, MCP, và hook cùng nhau, hoặc `sync extras` để chỉ sync extras. Ở chế độ dự án, source của extras là `.skillshare/extras/<name>/`. Chế độ toàn cục cũng sync các extras khai báo bên trong các mục [`projects:`](/docs/reference/targets/configuration#projects), đặt tên `<project>@<extra>`.
:::

### Cấu hình {#configuration}

Thêm một mục `extras` vào cấu hình của bạn (`~/.config/skillshare/config.yaml` cho toàn cục, `.skillshare/config.yaml` cho dự án):

```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: commands
    targets:
      - path: ~/.claude/commands
```

Mỗi extra có:
- **`name`** — tên thư mục dưới `extras/` trong thư mục cấu hình của bạn
- **`targets`** — danh sách đường dẫn target với `mode` tùy chọn

File source nằm dưới thư mục con `extras/`:

```
~/.config/skillshare/
├── config.yaml
├── skills/              ← skill source
└── extras/              ← extras source root
    ├── rules/           ← extras: rules
    │   ├── coding.md
    │   └── testing.md
    └── commands/        ← extras: commands
        └── deploy.md
```

### Các chế độ sync {#sync-modes-1}

| Chế độ | Hành vi |
|------|----------|
| `merge` | Symlink theo từng file từ target tới source **(mặc định)** |
| `copy` | Sao chép theo từng file |
| `symlink` | Toàn bộ thư mục source được tạo symlink tới đường dẫn target |

Ở chế độ `merge`, chỉ symlink hỏng và symlink trỏ vào source của extra mới bị cắt tỉa — file cục bộ do người dùng tạo và liên kết còn sống tới vị trí khác được giữ nguyên. Trước khi sync xóa các liên kết đó, `--dry-run` cho biết số lượng, còn `skillshare diff` và trang Sync của dashboard liệt kê tên của chúng.

Đối với một extra là thư mục, ở chế độ `merge` và `copy`, một file của riêng bạn dưới một tên được sync, hoặc một liên kết ở đó dẫn tới nơi khác, cũng được giữ: sync tính nó là bị bỏ qua, và `--force` thay thế nó. Liên kết hỏng và liên kết trỏ vào source của extra bị thay thế mà không cần `--force`. Nếu chính file source là một liên kết và liên kết của bạn dẫn tới cùng file, chế độ `merge` để yên liên kết của bạn và chế độ `copy` thay nó bằng một bản sao. Khi hai extras trong một thư mục có file cùng tên, file đã ở đó ở lại và file kia bị bỏ qua; hãy cho một trong hai một thư mục khác để sync cả hai.

Trên Windows không có Developer Mode, chế độ `merge` (và một [extra một file](./extras.md#single-file-extras) ở chế độ `symlink`) sao chép file thay vào đó, báo target là `(copy)`, và in `file links need Windows Developer Mode; copying instead` bên dưới nó. Các bản sao này được cập nhật và cắt tỉa như liên kết, và được thay bằng liên kết một khi liên kết file hoạt động.

File cục bộ giống hệt được báo là `local preserved`; `sync extras` không gợi ý `--force` cho chúng. Chúng vẫn là file cục bộ, không phải liên kết được quản lý.

### Điều gì xảy ra {#what-happens-1}

```mermaid
flowchart TD
    CMD["skillshare sync extras"]
    WALK["1. Phát hiện file trong source"]
    EACH["2. Với mỗi target"]
    SYNC["Sync file (symlink/copy)"]
    PRUNE["3. Cắt tỉa mồ côi"]
    CMD --> WALK --> EACH --> SYNC --> PRUNE
```

1. Duyệt thư mục source (`~/.config/skillshare/extras/<name>/`)
2. Với mỗi target, tạo symlink hoặc bản sao theo chế độ đã cấu hình
3. Loại bỏ file mồ côi trong target không còn tồn tại trong source, trừ khi [thư mục source của chúng trống](../targets/configuration.md#empty-source-folders)

### Đầu ra mẫu {#example-output-2}

```
$ skillshare sync extras

Extras
✓ rules     ~/.claude/rules  2 files linked
✓ rules     ~/shared/rules  2 files copied
✓ commands  ~/.claude/commands  1 files linked

✓ Synced 2 extras to 3 folders · 0.0s
```

---

## Chi phí ngữ cảnh {#context-cost}

Sau khi sync, skillshare hiển thị tóm tắt chi phí token:

```
✓ Synced 47 skills to 4 targets · 0.3s
  Context  ~12.4K tokens always loaded · ~58.2K on demand
```

- **Luôn được tải (Always-loaded)**: tên + mô tả trong frontmatter (được tải mỗi yêu cầu)
- **Theo nhu cầu (On-demand)**: thân skill (được tải khi được kích hoạt)

Các target có số token giống hệt được nhóm trên một dòng.

### Cảnh báo ngân sách {#budget-warnings}

Cấu hình ngưỡng cảnh báo trong cấu hình của bạn:

```yaml
context_budget:
  warn_always_loaded_tokens: 10000   # mặc định; 0 = tắt
  warn_on_demand_tokens: 100000      # mặc định; 0 = tắt
  warn_mcp_tool_tokens: 30000        # mặc định; 0 = tắt
```

Khi một ngưỡng bị vượt, một cảnh báo cho mỗi ngân sách liệt kê các target vượt nó, với các target có cùng số đếm trên một dòng, và nêu ba skill lớn nhất trong số chúng:

```
! Always-loaded context is over budget (10,000 tokens) on 3 targets
   claude                              ~50,123 tokens
   cursor, windsurf                    ~12,400 tokens
   Largest: my-big-skill ~8,200, another-verbose-skill ~6,400, chatgpt-system-prompt ~5,100
   Not used in 30 days: 96 skills, ~6,104 tokens
   Run `skillshare analyze` for details.
```

Dòng `Not used in 30 days` xuất hiện cho các target Claude Code, Codex, Pi và OMP, và cho một target chúng đọc như `universal`, một khi [`skillshare analyze`](/docs/reference/commands/analyze#skill-usage) đã đếm mỗi skill được tải bao nhiêu lần. `sync` tái sử dụng số đếm đó và không tự đọc nhật ký phiên nào, nên dòng này mới tới mức lần chạy `analyze` hoặc lần vào trang Context gần nhất, và bị bỏ qua khi lần đó cách đây hơn 7 ngày.

### Giới hạn liệt kê skill {#skill-listing-limits}

Claude Code, Codex, Copilot, Qwen Code và Antigravity chỉ hiển thị cho mô hình tên và mô tả skill của chúng tới một giới hạn riêng, và ẩn phần còn lại mà không cho bạn biết. `sync` so sánh mỗi target đó với giới hạn Agent của nó áp dụng, theo đơn vị riêng của Agent: ký tự cho Claude Code, Copilot và Qwen Code, và token ước tính cho các Agent còn lại. Một giới hạn được cho dưới dạng tỷ lệ của cửa sổ ngữ cảnh được so sánh tại cửa sổ mà các mô hình hiện tại của Agent có. Với Claude Code đó là 1M, nơi 1% là 30.000 ký tự. Một phiên 200K (mô hình cũ hơn, hoặc `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`) chỉ nhận 6.000 ký tự, nên Claude Code có thể ẩn mô tả ở đó mà không có cảnh báo từ `sync`. Mức 2% của Codex được so sánh là 5.440 token, tỷ lệ của nó trong cửa sổ 272K, cửa sổ nhỏ nhất các mô hình hiện tại của nó có. Skill riêng của Claude Code chiếm khoảng 7.000 ký tự của nó, và skillshare chỉ đếm skill nó sync, nên Claude Code có thể đã rút ngắn mô tả phần nào dưới giới hạn. Giới hạn của target copilot là giới hạn VS Code áp dụng, vì VS Code đọc cùng thư mục; cảnh báo nói rõ điều đó, và rằng Copilot CLI không ghi nhận giới hạn nào. Target universal ghi `~/.agents/skills`, mà Codex đọc như thư mục riêng của nó, nên nó được so sánh với giới hạn của Codex, một lần khi target codex ghi cùng thư mục. Antigravity dùng chung giới hạn của nó với công cụ MCP, subagent và workflow, nên phép so sánh cộng các định nghĩa công cụ MCP mà lần [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens) gần nhất đã đếm cho target và nêu tên các server của nó chưa lần kiểm tra trực tiếp nào đếm. Subagent và workflow không được đếm. Claude Code và VS Code để một skill có `disable-model-invocation: true` ngoài danh sách của chúng, nên skill như vậy không tính cho target claude và copilot. Mức trần theo từng skill 1.536 ký tự của Claude Code bao quát `description` và `when_to_use` cùng nhau và có thể đổi bằng `skillListingMaxDescChars`; skillshare chỉ đếm `description`, tại mức trần mặc định. Một mô tả dài hơn mức trần theo từng skill của Agent chỉ tính tới mức trần:

```
! Skill listing is over the Agent's limit on 1 target
   claude       40,000 characters, limit 30,000 characters (1% of a 1M window)
                lists every skill by name, but shortens or drops descriptions to fit
   Skills from other sources, such as plugins, count toward the same limit.
   Raise it with skills.listing_budget on the global target claude; a global sync writes it to the Agent.
```

Cảnh báo này đến thêm vào `warn_always_loaded_tokens`, vốn giữ nguyên cho mọi Agent. Giới hạn là [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget) của target khi nó áp dụng, nếu không là giá trị đã có trong cài đặt riêng của Agent, nếu không là mặc định đã ghi nhận; cảnh báo nêu tên hai giá trị đầu. `listing_budget` của một target toàn cục áp dụng một khi `sync` có thể ghi nó: khi giá trị không hợp lệ, khi khóa chứa một giá trị đặt ngoài skillshare, hoặc khi hai target, chẳng hạn codex và universal, đặt giá trị khác nhau cho cùng khóa, Agent giữ giá trị riêng của nó và phép so sánh dùng giá trị đó. Khi giới hạn của một target toàn cục là giá trị đã có trong cài đặt của Agent, cảnh báo nói hãy nâng nó ở đó thay vì bằng `listing_budget`, vì `sync` để yên giá trị đó. Một lần `sync` toàn cục ghi `listing_budget` vào cài đặt riêng của Agent ở nơi có cài đặt đó:

```
✓ Set skillListingBudgetFraction in /home/me/.claude/settings.json = 0.02 (claude)
```

`sync` so sánh sau khi nó ghi, nên cảnh báo dùng giá trị Agent đọc từ đó trở đi. `--dry-run` in `Would set`, không ghi gì và so sánh với giá trị nó sẽ để lại. Một giá trị đặt hoặc đổi ngoài skillshare không bao giờ bị ghi đè: `sync` cảnh báo `Skill listing limit not written`, nói nơi cần đổi nó, và so sánh với giá trị đó, mà Agent vẫn tiếp tục áp dụng. Một khóa không đọc hoặc ghi được khiến lần chạy thất bại, và mỗi lần ghi được ghi nhật ký là `sync listing` trong nhật ký thao tác. Trước mỗi lần ghi, `sync` giữ giá trị nó thay thế trong `listing/backups/` dưới thư mục trạng thái, và một journal `listing/pending.json` cho tới khi lần ghi được ghi nhận, để lần `sync` tiếp theo hoàn tất một lần ghi bị gián đoạn. Một lần `sync` thứ hai bắt đầu trong khi một lần đang ghi các khóa này sẽ dừng với lỗi, và một khóa bị đổi trong khi `sync` chạy được để yên và khiến lần chạy thất bại, để `sync` có thể chạy lại. `--quiet` ẩn phép so sánh nhưng không ẩn các lần ghi hay cảnh báo của chúng. Một lần sync dự án chỉ so sánh. Nút Sync của dashboard ghi cùng các khóa và trả chúng dưới dạng `listing_settings`; khi một khóa thất bại, phản hồi 500 của nó vẫn mang theo những gì lần chạy đã sync, kèm `listing_error`.

### Định nghĩa công cụ MCP {#mcp-tool-definitions}

`skillshare sync mcp` và `skillshare sync --all` cũng in, sau bước MCP (ngay cả khi không file nào thay đổi), chi phí định nghĩa công cụ của mỗi target MCP, và cảnh báo khi một target (hoặc một gốc `mcp.projects`) vượt `warn_mcp_tool_tokens`. Số đếm đến từ [`mcp check --live`](/docs/reference/commands/mcp#count-tool-tokens), nên không gì được in cho tới khi một lần kiểm tra trực tiếp đã đếm một server; server chưa được đếm được nêu tên, không bao giờ tính là 0:

```
MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K
! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
   Largest: github ~3,276, playwright ~1,932, sentry ~1,092
```

### Chế độ yên lặng {#quiet-mode}

Dùng `--quiet` hoặc `-q` để ẩn tóm tắt token và cảnh báo ngân sách:

```bash
skillshare sync --quiet
```

Đầu ra JSON (`--json`) luôn bao gồm `context_cost` bất kể `--quiet`. Một cảnh báo luôn-được-tải ở đó cũng mang `unused` (`days`, `unused_skills`, `unused_tokens`) khi lần `analyze` gần nhất đã đếm mức dùng skill của target đó. `context_cost.skill_listing` liệt kê các target vượt giới hạn liệt kê của Agent của chúng (`target`, `agent`, `unit`, `listing`, `limit`, `limit_source` (`default`, `listing_budget` hoặc `agent setting`), `fraction` và `window` cho tỷ lệ của cửa sổ, `shared` với `pool_tokens` (các định nghĩa công cụ MCP mà `listing` bao gồm) và `pool_uncounted` (server MCP chưa được đếm), `reader` và `others` (chương trình mà giới hạn thuộc về, và cách các chương trình khác đọc thư mục liệt kê skill), `overflow`, `setting`, `group`, target đã phân tích, khi `target` là một trong vài Agent dùng chung thư mục của nó, `also`, các target khác ghi cùng thư mục cho cùng cài đặt Agent, mà một phép so sánh đại diện, và `budget_target`, target toàn cục mà `skills.listing_budget` của nó đặt giới hạn: chính target đó, chẳng hạn một target tài khoản có `config_dir` riêng, hoặc target toàn cục của Agent cho một target dự án, và không đặt khi Agent không có cài đặt nào skillshare ghi, khi `skills.listing_budget` riêng của một target dự án đặt giới hạn, vốn chỉ đổi phép so sánh, khi ngân sách của target không áp dụng vì `sync` từ chối hoặc không thể ghi nó, hoặc khi giới hạn của một target toàn cục là giá trị đã có trong cài đặt của Agent), `context_cost.listing_settings` những gì `sync` đã làm với các khóa gốc của Agent (`changes` với `targets`, `file`, `key`, `action` (`add`, `update`, `remove`, `unchanged` hoặc `conflict`), `value`, `current` và `message`), và `context_cost.listing_settings_error` lý do một khóa không đọc hoặc ghi được.

---

## Xem thêm {#see-also}

- [status](/docs/reference/commands/status) — Hiển thị trạng thái sync
- [diff](/docs/reference/commands/diff) — Hiển thị khác biệt
- [Targets](/docs/reference/targets) — Quản lý target
- [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync) — Sync giữa các máy tính
- [install](/docs/reference/commands/install) — Cài đặt skill
- [Cấu hình](/docs/reference/targets/configuration#extras) — Tham chiếu cấu hình extras
