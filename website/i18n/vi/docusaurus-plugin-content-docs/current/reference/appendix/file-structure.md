---
sidebar_position: 3
description: Bố cục thư mục và vị trí file mà skillshare sử dụng, gồm config.yaml, source skill, metadata, backup, trash, nhật ký, các target và đường dẫn theo từng nền tảng.
---

# Cấu trúc file

Bố cục thư mục và vị trí file của skillshare.

## Tổng quan {#overview}

```
~/.config/skillshare/        # XDG_CONFIG_HOME
├── config.yaml              # File cấu hình
├── audit-rules.yaml         # Audit rules tùy chỉnh (tùy chọn)
├── mcp.yaml                 # Máy chủ MCP, nếu sources.mcp trỏ tới đây (tùy chọn)
├── skills/                  # Source skill (skill + metadata)
│   ├── .metadata.json       # Metadata skill đã cài đặt (tự động quản lý)
│   ├── .skillignore         # Tùy chọn: loại trừ skill khỏi sync
│   ├── my-skill/            # Skill thông thường
│   │   ├── SKILL.md         # Định nghĩa skill (bắt buộc)
│   ├── code-review/         # Skill khác
│   │   └── SKILL.md
│   └── _team-skills/        # Tracked repo
│       ├── .git/            # Lịch sử Git được giữ nguyên
│       ├── frontend/
│       │   └── ui/
│       │       └── SKILL.md
│       └── backend/
│           └── api/
│               └── SKILL.md
├── agents/                  # Source agent (các file .md đơn lẻ)
│   ├── .agentignore         # Tùy chọn: loại trừ agent khỏi sync
│   ├── reviewer.md          # File agent
│   └── auditor.md           # Agent khác
├── rules/                   # Source extras (nếu đã cấu hình)
│   ├── coding.md
│   └── testing.md
└── commands/                # Source extras (nếu đã cấu hình)
    └── deploy.md

~/.local/share/skillshare/   # XDG_DATA_HOME
├── backups/                 # Thư mục backup
│   ├── 2026-01-20_15-30-00/
│   │   ├── claude/          # Backup skill cho claude
│   │   ├── claude-agents/   # Backup agent cho claude
│   │   ├── .claude.origin.json # claude/ được tạo từ đâu (mỗi backup một file)
│   │   └── cursor/
│   └── 2026-01-19_10-00-00/
│       └── claude/
└── trash/                   # Skill/agent đã gỡ cài đặt (giữ 7 ngày)
    ├── my-skill_2026-01-20_15-30-00/
    │   └── SKILL.md
    └── old-skill_2026-01-19_10-00-00/
        └── SKILL.md

~/.local/state/skillshare/   # XDG_STATE_HOME
├── approved-commands.json   # Các lệnh đã chấp thuận trên máy này
├── handoffs/                # Bàn giao cục bộ theo phạm vi
│   ├── global/<id>.md
│   └── <checkout-hash>/<id>.md
├── extras/backups/          # File gốc và điểm restore
├── hooks/                   # Trạng thái và khóa của hook
├── bundles/                 # Trạng thái bundle theo cấu hình
├── projects/                # Đăng ký dự án và khóa chỉ có trên máy này
│   ├── <config-identity>.yaml # Registry dự án cục bộ
│   └── <config-identity>.lock # Tuần tự hóa các thay đổi dự án
├── plugins/<config-path-hash>/
│   ├── skillshare-…/        # Bản sao của plugin đã cài đặt; `plugin prune` chuyển các bản không dùng vào trash
│   ├── pi-projects/         # Các dự án mà Skillshare đã thay đổi cài đặt Pi; `plugin prune` kiểm tra chúng
│   ├── state.json           # Biên nhận plugin, gợi ý di chuyển và lựa chọn chỉ có trên máy này
│   └── .operation.lock      # Tuần tự hóa các thay đổi plugin cho cấu hình này
├── logs/                    # Nhật ký thao tác (JSONL)
│   ├── operations.log       # install, sync, update, v.v.
│   └── audit.log            # Quét audit bảo mật
├── log-locks/               # Khóa dùng khi thay đổi nhật ký
├── listing/
│   ├── state.json           # Các khóa danh sách skill của agent mà sync đã ghi (skills.listing_budget)
│   ├── operation.lock       # Chỉ cho một lần sync ghi các khóa này tại một thời điểm
│   ├── pending.json         # Nhật ký của một lần ghi chưa được ghi nhận (lần sync tiếp theo hoàn tất)
│   └── backups/             # Giá trị mà mỗi lần ghi đã thay thế (20 bản mới nhất cho mỗi file)
├── mcp/                     # Trạng thái sync MCP (tự động quản lý)
│   ├── state.json           # Skillshare sở hữu những mục gốc nào
│   ├── tool-pins.json       # Mã băm định nghĩa công cụ do mcp check --live ghi lại
│   ├── tool-costs.json      # Số token của công cụ từ mcp check --live (bộ nhớ đệm)
│   └── backups/             # File của agent trước mỗi lần ghi (20 bản mới nhất cho mỗi file)
└── plugins/                 # Bản sao cục bộ đã rà soát của các source plugin

~/.cache/skillshare/         # XDG_CACHE_HOME      
├── version-check.json       # Bộ nhớ đệm kiểm tra phiên bản (TTL 24 giờ)
├── usage/                   # Số lần dùng skill từ analyze (bộ nhớ đệm)
└── ui/                      # Bộ nhớ đệm bản phân phối Web UI
    └── 0.13.0/              # Tài nguyên được lưu đệm theo phiên bản
        ├── index.html
        └── assets/
```

Trên Windows, đăng ký dự án và khóa của chúng mặc định nằm tại `%LOCALAPPDATA%\skillshare\state\projects\`. Nếu đặt rõ `XDG_STATE_HOME`, chúng sẽ nằm dưới `$XDG_STATE_HOME/skillshare/projects/` trên mọi nền tảng. Hãy giữ thư mục này cục bộ trên máy; xem [đăng ký dùng chung và cục bộ](../commands/project.md#local-registrations).

Trên Windows, bàn giao (handoff) mặc định nằm tại `%LOCALAPPDATA%\skillshare\state\handoffs\` trừ khi đã đặt `XDG_STATE_HOME`.

---

## File cấu hình {#configuration-file}

### Vị trí {#location}

```
~/.config/skillshare/config.yaml
```

**Ghi đè bằng XDG:**
```
XDG_CONFIG_HOME=/custom/path → /custom/path/skillshare/config.yaml
```

**Mặc định trên Windows:**
```
%AppData%\skillshare\config.yaml
```

### Nội dung {#contents}

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json
sources:
  skills: ~/.config/skillshare/skills
  agents: ~/.config/skillshare/agents
mode: merge
targets:
  claude:
    path: ~/.claude/skills
    agents:                                 # Tùy chọn; bật sync agent cho target này
      path: ~/.claude/agents
  cursor:
    path: ~/.cursor/skills
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
```

Xem [Cấu hình](/docs/reference/targets/configuration) để biết tham chiếu đầy đủ.

---

## File metadata {#metadata-file}

### Vị trí {#location-1}

```
~/.config/skillshare/skills/.metadata.json
```

Lưu metadata về các skill đã cài đặt và được theo dõi. Nó nằm trong thư mục source để có thể sync qua git cho thiết lập nhiều máy. Source agent giữ `.metadata.json` riêng với cùng định dạng. Ở chế độ dự án, `.skillshare/skills/.metadata.json` và `.skillshare/agents/.metadata.json` được thêm vào `.gitignore`: chúng mô tả các bản cài đặt trên máy này, còn đồng đội dùng chung `config.yaml`, `skills.lock.json` và `agents.lock.json` thay vào đó. **Được tự động quản lý** bởi `install`, `uninstall` và `update` — đừng chỉnh sửa thủ công.

### Nội dung {#contents-1}

```json
{
  "version": 1,
  "entries": {
    "pdf": {
      "source": "anthropics/skills/skills/pdf",
      "type": "github-subdir",
      "installed_at": "2026-11-01T10:00:00Z",
      "repo_url": "https://github.com/anthropics/skills.git",
      "subdir": "skills/pdf",
      "version": "a1b2c3d",
      "commit": "a1b2c3d4e5f60718293a4b5c6d7e8f9012345678",
      "file_hashes": { "SKILL.md": "sha256:…" }
    },
    "_team-skills": {
      "source": "github.com/team/skills",
      "tracked": true
    }
  },
  "audit_accepted": { "pdf": ["…"] },
  "target_overrides": { "_team-skills/frontend/ui": ["claude"] },
  "source_baselines": [
    { "repo_url": "https://github.com/team/skills.git", "skills": ["skills/pdf", "skills/pptx"] }
  ]
}
```

Mỗi khóa dưới `entries` là đường dẫn của skill tương đối với thư mục source.

| Trường | Mục đích |
|---|---|
| `source`, `type`, `repo_url`, `subdir`, `branch` | Skill đến từ đâu, để `update` và `check` biết cần tải gì |
| `kind`, `tracked`, `group` | `kind` là `agent` cho các mục agent và được bỏ qua với skill; `tracked` đánh dấu tracked repo (có tiền tố `_`); `group` là thư mục mà một mục được cài đặt vào |
| `version`, `commit`, `tree_hash` | Bản sửa đổi đã cài đặt; `commit` là SHA đầy đủ, thứ mà chế độ dự án ghim trong `skills.lock.json` |
| `file_hashes` | Mã băm theo từng file mà `audit` dùng để phát hiện file đã thay đổi |
| `content_hash` | Skill từ kho lưu trữ HTTPS và skill do [lệnh của một CLI](/docs/reference/commands/install#cli-skills) ghi ra: mã băm của các file đã cài đặt, mà `update` (và `check`, với kho lưu trữ) so sánh với các file hiện tại |
| `not_installed` | Được đặt khi `skillshare install` không thể cài đặt skill, để mục của nó vẫn còn mà không có thư mục cho tới khi một lần cài đặt thành công hoặc bạn gỡ cài đặt hay từ chối nó |
| `installed_at`, `layout` | Thời điểm cài đặt và nội dung đã sao chép khi cài từ máy cục bộ hoặc Git (chỉ `SKILL.md`, toàn bộ thư mục hoặc thư mục không gồm các kỹ năng lồng nhau) |
| `audit_accepted` | Các phát hiện audit mà bạn đã chấp nhận bằng `--force` hoặc trên trang Audit của dashboard, được giữ lại khi một mục được ghi lại |
| `installed_targets` | Lựa chọn target trên dashboard cho các skill đã cài đặt, gồm cả thành viên thư mục. Danh sách trống cho phép mọi target. |
| `target_overrides` | Các target cho skill bên trong tracked repo, được giữ ở đây để `SKILL.md` của repo không bị chạm vào; danh sách trống nghĩa là mọi target. Các dashboard trước đây đã đặt chúng, và nút **Remove the targets limit** trên trang Skills đặt một mục thành danh sách trống |
| `source_baselines` | Các skill mà mỗi repo source có tại lần cài đặt hoặc cập nhật gần nhất của bạn từ nó, để `check` biết những skill nào đã được thêm kể từ đó ([Skill mới ở thượng nguồn](/docs/reference/commands/check#new-skills-upstream)) |

---

## Thư mục source {#source-directory}

### Vị trí {#location-2}

```
~/.config/skillshare/skills/
```

**Windows:**
```
%AppData%\skillshare\skills\
```

### Cấu trúc {#structure}

```
skills/
├── .metadata.json                # Metadata skill tập trung (tự động quản lý)
├── skill-name/                   # Thư mục skill
│   ├── SKILL.md                  # Bắt buộc: định nghĩa skill
│   ├── examples/                 # Tùy chọn: file ví dụ
│   └── templates/                # Tùy chọn: mẫu mã
├── frontend/                     # Thư mục danh mục (qua --into hoặc thủ công)
│   └── react-skill/              # Skill trong thư mục con
│       └── SKILL.md              # Được sync dưới dạng frontend__react-skill
└── _tracked-repo/                # Tracked repo
    ├── .git/                     # Lịch sử Git
    └── ...                       # Các thư mục con của skill
```

---

## File skill {#skill-files}

### SKILL.md (bắt buộc) {#skillmd-required}

File định nghĩa skill:

```markdown
---
name: skill-name
description: Brief description
---

# Skill Name

Instructions for the AI...
```

Xem [Định dạng skill](/docs/understand/skill-format) để biết chi tiết.

### .skillignore (tùy chọn) {#skillignore-optional}

Loại trừ skill khỏi quá trình khám phá. Hỗ trợ hai vị trí:

**Cấp repo** — tại thư mục gốc của một tracked skill repo. Ảnh hưởng tới quá trình khám phá khi cài đặt và mọi lệnh sau cài đặt (`doctor`, `status`, `list`, `sync`, v.v.):

```text title="_team-skills/.skillignore"
# Ẩn các gói vendored khỏi quá trình khám phá
.venv
node_modules

# Loại trừ công cụ nội bộ
validation-scripts
prompt-eval-*
```

**Source-root** — tại gốc thư mục source của bạn (`~/.config/skillshare/skills/.skillignore`). Áp dụng toàn cục cho mọi skill (tracked và non-tracked):

```text title="~/.config/skillshare/skills/.skillignore"
# Tạm thời tắt tiếng một skill
my-experimental-skill

# Loại trừ mọi bản nháp
draft-*
```

Dùng [cú pháp gitignore](https://git-scm.com/docs/gitignore) — một mẫu trên mỗi dòng. Hỗ trợ `*` (một đoạn), `**` (mọi độ sâu), `?`, `[abc]` (lớp ký tự), `!pattern` (phủ định), `/pattern` (neo), `pattern/` (chỉ thư mục), và `\#`/`\!` (ký tự nguyên văn đã thoát). Các dòng bắt đầu bằng `#` là chú thích. Một tên nhóm như `internal-tools` loại trừ mọi skill dưới thư mục đó; `internal-tools/helper` chỉ loại trừ một skill cụ thể. Cả hai lớp đều áp dụng — nếu một trong hai khớp, skill sẽ bị loại trừ.

:::tip
`.skillignore` là một trong ba lớp lọc. Xem [Lọc skill](/docs/how-to/daily-tasks/filtering-skills) để biết mọi tình huống, gồm bộ lọc theo từng target và `targets` trong SKILL.md.
:::

### .skillignore.local (tùy chọn) {#skillignorelocal-optional}

Một file ghi đè chỉ dùng cục bộ, hoạt động cùng `.skillignore`. Đặt nó trong cùng thư mục với một `.skillignore` (source root hoặc gốc tracked repo). Các mẫu từ `.skillignore.local` được nối thêm sau `.skillignore`, nên các mẫu phủ định (`!pattern`) có thể ghi đè file cơ sở:

```text title="_team-skills/.skillignore.local"
# .skillignore của repo chặn private-*, nhưng tôi cần skill của riêng mình
!private-mine
```

File này **không** nên được commit vào hệ thống quản lý phiên bản — hãy thêm nó vào `.gitignore`. Nó tồn tại để người dùng repo có thể ghi đè cục bộ `.skillignore` của người bảo trì repo mà không sửa đổi nó.

Khi đang hoạt động, `sync -v`, `status` và `doctor` hiển thị chỉ báo `.local active`.


---

## File agent {#agent-files}

Agent là một loại tài nguyên riêng, khác với skill. Chúng nằm trong thư mục source anh em và được sync tới [các target nhận agent](/docs/understand/agents#supported-targets).

### Thư mục source agent {#agent-source-directory}

```
~/.config/skillshare/agents/      # Chế độ toàn cục
.skillshare/agents/               # Chế độ dự án
```

Thư mục được tạo khi bạn thêm agent đầu tiên. Để đổi thư mục mặc định `~/.config/skillshare/agents/`, hãy sửa `sources.agents` trong `config.yaml` toàn cục. Giá trị này được ưu tiên hơn `agents_source`. Dự án mặc định dùng `.skillshare/agents/`. Bạn có thể đổi bằng `sources.agents` trong `.skillshare/config.yaml`.

### Định dạng file agent {#agent-file-format}

Mỗi agent là một file Markdown đơn lẻ kèm frontmatter:

```markdown title="~/.config/skillshare/agents/reviewer.md"
---
name: reviewer
description: Reviews pull requests for security and style issues.
---

# Reviewer

Instructions for the AI agent...
```

Tên file agent chỉ được dùng `a-z`, `0-9`, `_`, `-`, `.`. Không giống skill, agent là **file đơn lẻ** — chúng không chứa thư mục con.

Xem [Agent](/docs/understand/agents) để biết đầy đủ định dạng file và rules khám phá.

### .agentignore (tùy chọn) {#agentignore-optional}

Loại trừ agent khỏi sync. Nằm tại source root agent:

```text title="~/.config/skillshare/agents/.agentignore"
# Ẩn bản nháp
draft-*

# Vô hiệu hóa một agent cụ thể
experimental-reviewer.md
```

Dùng [cú pháp gitignore](https://git-scm.com/docs/gitignore). Các pattern rules giống `.skillignore` được áp dụng (`*`, `**`, `!negation`, chú thích `#`, v.v.). Agent đã vô hiệu hóa vẫn ở trong thư mục source nhưng bị loại trừ khỏi sync.

`skillshare disable <agent>` và `skillshare enable <agent>` tự động thêm/xóa các mục.

### .agentignore.local (tùy chọn) {#agentignorelocal-optional}

Một file ghi đè chỉ dùng cục bộ (cùng mẫu với `.skillignore.local`). Đặt nó cạnh `.agentignore`. Các mẫu được nối thêm sau `.agentignore`, nên các mẫu `!negation` có thể bật lại agent mà file cơ sở vô hiệu hóa. Không nên commit vào hệ thống quản lý phiên bản.

---

## Thư mục backup {#backup-directory}

### Vị trí {#location-3}

```
~/.local/share/skillshare/backups/
```

### Cấu trúc {#structure-1}

```
backups/
└── <timestamp>/             # YYYY-MM-DD_HH-MM-SS
    ├── claude/              # Backup của target
    │   ├── skill-a/
    │   └── skill-b/
    └── cursor/
        └── ...
```

Backups được tạo:
- Tự động trước `sync` và `target remove`
- Thủ công qua `skillshare backup`

---

## Thư mục trash {#trash-directory}

### Vị trí {#location-4}

```
~/.local/share/skillshare/trash/
```

**Chế độ dự án:**
```
<project>/.skillshare/trash/
```

### Cấu trúc {#structure-2}

```
trash/
└── <skill-name>_<timestamp>/    # skill-name_YYYY-MM-DD_HH-MM-SS
    ├── SKILL.md
    └── ...                      # Mọi file gốc được giữ nguyên
```

Skill trong trash:
- Được tạo bởi `skillshare uninstall`
- Được giữ 7 ngày, sau đó tự động dọn dẹp
- Được đặt tên theo tên skill gốc và dấu thời gian
- Được giữ trong thư mục đặt theo tên nhóm của chúng, nếu chúng có nhóm. Một tên nhóm tự nó kết thúc bằng dấu thời gian như vậy sẽ có hậu tố `.skillshare-group` ở đó

---

## Thư mục nhật ký {#log-directory}

### Vị trí {#location-5}

```
~/.local/state/skillshare/logs/
```

**Chế độ dự án:**
```
<project>/.skillshare/logs/
```

---

## Thư mục target {#target-directories}

Targets là các thư mục skill của CLI AI. Sau khi sync, chúng chứa symlink (hoặc bản sao) trỏ tới source.

### Chế độ merge {#merge-mode}

Mỗi skill được symlink riêng lẻ. Một manifest theo dõi các skill được quản lý để dọn dẹp mục mồ côi:
```
~/.claude/skills/
├── my-skill -> ~/.config/skillshare/skills/my-skill
├── code-review -> ~/.config/skillshare/skills/code-review
├── local-only/              # Không phải symlink (người dùng tạo, được giữ nguyên)
└── .skillshare-manifest.json  # Theo dõi các skill được quản lý
```

### Copy mode {#copy-mode}

Mỗi skill được sao chép thành file thật. Manifest theo dõi checksum để sync tăng dần:
```
~/.cursor/skills/
├── my-skill/                  # File thật (sao chép từ source)
├── code-review/               # File thật
├── local-only/                # Người dùng tạo, được giữ nguyên
└── .skillshare-manifest.json  # Theo dõi skill được quản lý + checksum
```

### Symlink mode {#symlink-mode}

Toàn bộ thư mục được symlink:
```
~/.claude/skills -> ~/.config/skillshare/skills/
```

### Bản sao thay cho liên kết file (Windows) {#copies-in-place-of-file-links-windows}

Trên Windows không có Developer Mode, các target agent và extras dạng thư mục ở chế độ `merge` nhận bản sao thay vì liên kết file. Thư mục target khi đó có `.skillshare-manifest.json` ghi lại checksum cho mỗi bản sao, để các lần sync sau có thể cập nhật hoặc cắt bỏ chúng và để yên file của riêng bạn:
```
~/.claude/agents/
├── reviewer.md                # Bản sao của agent source
├── local-agent.md             # Người dùng tạo, được giữ nguyên
└── .skillshare-manifest.json  # Theo dõi agent đã sao chép + checksum
```

Một extra dạng file đơn lẻ (như `AGENTS.md` dùng chung) ghi lại bản sao của nó trong [thư mục backup extras](../commands/extras.md#single-file-extras) của skillshare thay vì thư mục target.

---

## Tracked repos {#tracked-repositories}

Tracked repos (cài đặt bằng `--track`) giữ nguyên lịch sử git:

```
_team-skills/
├── .git/                    # Git được giữ nguyên
├── frontend/
│   └── ui/
│       └── SKILL.md
└── backend/
    └── api/
        └── SKILL.md
```

### Quy ước đặt tên {#naming-conventions}

- Tiền tố `_`: được tracked repo dùng (chỉ riêng tiền tố không biến một thư mục thành tracked repo)
- `__` trong tên đã làm phẳng: dấu phân cách đường dẫn

**Trong source:**
```
_team-skills/frontend/ui/SKILL.md
```

**Trong target (đã làm phẳng):**
```
_team-skills__frontend__ui/SKILL.md
```

---

## Khác biệt giữa các nền tảng {#platform-differences}

:::tip Thư mục cơ sở XDG
skillshare tuân theo Đặc tả thư mục cơ sở XDG (XDG Base Directory Specification). Ghi đè các thư mục cơ sở bằng `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME` và `XDG_CACHE_HOME`.

Xem [Biến môi trường](./environment-variables.md#xdg_config_home) để biết chi tiết.
:::

### macOS / Linux {#macos--linux}

| Mục | Đường dẫn |
|------|------|
| Cấu hình | `~/.config/skillshare/config.yaml` |
| Metadata | `~/.config/skillshare/skills/.metadata.json` |
| Source skill | `~/.config/skillshare/skills/` |
| Source agent | `~/.config/skillshare/agents/` |
| Backup | `~/.local/share/skillshare/backups/` |
| Trash | `~/.local/share/skillshare/trash/` |
| Nhật ký | `~/.local/state/skillshare/logs/` |
| Đăng ký dự án và khóa | `~/.local/state/skillshare/projects/` |
| Bộ nhớ đệm phiên bản | `~/.cache/skillshare/version-check.json` |
| Bộ nhớ đệm UI | `~/.cache/skillshare/ui/{version}/` |
| Loại liên kết | Symlinks |

### Windows {#windows}

| Mục | Đường dẫn |
|------|------|
| Cấu hình | `%AppData%\skillshare\config.yaml` |
| Metadata | `%AppData%\skillshare\skills\.metadata.json` |
| Source skill | `%AppData%\skillshare\skills\` |
| Source agent | `%AppData%\skillshare\agents\` |
| Backup | `%AppData%\skillshare\backups\` |
| Trash | `%AppData%\skillshare\trash\` |
| Nhật ký | `%AppData%\skillshare\logs\` |
| Đăng ký dự án và khóa | `%LOCALAPPDATA%\skillshare\state\projects\` |
| Bộ nhớ đệm phiên bản | `%AppData%\skillshare\version-check.json` |
| Bộ nhớ đệm UI | `%AppData%\skillshare\ui\{version}\` |
| Loại liên kết | NTFS Junction cho thư mục; symlink cho file đơn lẻ (cần Developer Mode, nếu không sẽ sao chép) |

## Bố cục thư mục cơ sở XDG {#xdg-base-directory-layout}

skillshare tuân theo [Đặc tả thư mục cơ sở XDG](https://specifications.freedesktop.org/basedir/latest/) trên các hệ thống Unix:

| Biến XDG | Đường dẫn mặc định | skillshare dùng cho |
|-------------|-------------|---------------------|
| `XDG_CONFIG_HOME` | `~/.config` | `skillshare/config.yaml`, `skillshare/skills/` (gồm `.metadata.json`), `skillshare/agents/` |
| `XDG_DATA_HOME` | `~/.local/share` | `skillshare/backups/`, `skillshare/trash/` |
| `XDG_STATE_HOME` | `~/.local/state` | `skillshare/logs/`, `skillshare/projects/` |
| `XDG_CACHE_HOME` | `~/.cache` | `skillshare/ui/` (dashboard web đã tải xuống) |

### Đường dẫn Windows {#windows-paths}

| Mục đích | Đường dẫn |
|---------|------|
| Cấu hình + Skill | `%AppData%\skillshare\` |
| Dữ liệu (backup, trash) | `%AppData%\skillshare\` |
| Trạng thái (nhật ký) | `%AppData%\skillshare\` |
| Đăng ký dự án và khóa | `%LOCALAPPDATA%\skillshare\state\projects\` |
| Bộ nhớ đệm (UI) | `%AppData%\skillshare\` |

### Ghi chú di chuyển {#migration-note}

Nếu nâng cấp từ phiên bản trước khi tách XDG, skillshare tự động di chuyển dữ liệu từ vị trí cũ (`~/.config/skillshare/`) sang đúng các thư mục XDG ở lần chạy đầu tiên.

---

## Liên quan {#related}

- [Cấu hình](/docs/reference/targets/configuration) — Chi tiết file cấu hình
- [Định dạng skill](/docs/understand/skill-format) — Định dạng SKILL.md
- [Agent](/docs/understand/agents) — Định dạng file agent và quá trình khám phá
- [Tracked repos](/docs/understand/tracked-repositories) — Tracked repos
