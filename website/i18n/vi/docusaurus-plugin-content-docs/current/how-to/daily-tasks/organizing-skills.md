---
sidebar_position: 5.5
description: Cách nhóm skill vào thư mục lồng nhau trong source skillshare, cách tự động làm phẳng ánh xạ chúng tới targets, cài đặt vào thư mục, và di chuyển từ bố cục phẳng.
---

# Tổ chức skill bằng thư mục

Khi bộ sưu tập skill của bạn lớn lên, tổ chức chúng vào thư mục giúp mọi thứ dễ quản lý — và skillshare xử lý phần còn lại tự động.

## Vì sao tổ chức?

Một danh sách phẳng 20+ skill trở nên khó điều hướng:

```
~/.config/skillshare/skills/
├── accessibility/
├── ascii-box-check/
├── core-web-vitals/
├── frontend-design/
├── performance/
├── react-best-practices/
├── remotion/
├── seo/
├── skill-creator/
├── ui-skills/
├── vue-best-practices/
├── vue-debug-guides/
├── web-artifacts-builder/
└── ... 20+ more
```

Với thư mục, bạn có nhóm logic trong khi skillshare tự động làm phẳng cho AI CLI:

```
SOURCE (organized)                     TARGET (auto-flattened)
───────────────────────────────────    ──────────────────────────────────
~/.config/skillshare/skills/           ~/.claude/skills/
├── frontend/                          ├── frontend__frontend-design
│   ├── frontend-design/               ├── frontend__react__react-best-..
│   ├── react/                         ├── frontend__ui-skills
│   │   └── react-best-practices/      ├── frontend__vue__vue-best-prac..
│   ├── ui-skills/                     ├── frontend__vue__vue-debug-gui..
│   └── vue/                           ├── utils__ascii-box-check
│       ├── vue-best-practices/        ├── utils__remotion
│       ├── vue-debug-guides/          ├── utils__skill-creator
│       └── ...                        ├── web-dev__accessibility
├── utils/                             ├── web-dev__core-web-vitals
│   ├── ascii-box-check/               └── ...
│   ├── remotion/
│   └── skill-creator/
└── web-dev/
    ├── accessibility/
    ├── core-web-vitals/
    └── ...
```

![So sánh Source với Target](/img/organizing-skills-comparison.png)

:::tip Ví dụ thực tế
Xem [runkids/my-skills](https://github.com/runkids/my-skills) để có bộ sưu tập skill đã tổ chức hoàn chỉnh dùng mẫu này.
:::

---

## Cách tự động làm phẳng hoạt động

skillshare chuyển đường dẫn thư mục thành tên phẳng dùng `__` (gạch dưới kép) làm dấu phân cách:

| Đường dẫn source | Tên target đã sync |
|---|---|
| `frontend/react/react-best-practices/` | `frontend__react__react-best-practices` |
| `utils/remotion/` | `utils__remotion` |
| `web-dev/accessibility/` | `web-dev__accessibility` |

**Điểm chính:**
- Chỉ thư mục chứa `SKILL.md` mới được coi là skill
- Thư mục trung gian (như chính `frontend/`) chỉ để tổ chức — chúng không cần `SKILL.md`
- `list` và `sync` khám phá skill lồng nhau ở bất kỳ độ sâu nào
- `check` và `update` cũng hoạt động với skill lồng nhau

:::note Agent không lồng nhau
Trang này nói về tổ chức **skill**. Agent luôn là file `.md` đơn lẻ đặt trực tiếp dưới `~/.config/skillshare/agents/` (hoặc `.skillshare/agents/` ở chế độ dự án) — chúng không hỗ trợ lồng thư mục hay tự động làm phẳng. Để tổ chức agent, hãy dùng quy ước đặt tên (ví dụ `frontend-reviewer.md`, `backend-auditor.md`) và mẫu `.agentignore`.
:::

---

## Làm việc với skill lồng nhau

### list

Skill trong cùng thư mục được nhóm lại tự động:

```bash
$ skillshare list -g

  frontend/vue/
    → vue-best-practices     github.com/vuejs-ai/skills/...

  utils/
    → remotion               github.com/remotion-dev/skills/...

  web-dev/
    → accessibility          github.com/addyosmani/web-quality-...
```

Trong mỗi nhóm, skill hiển thị tên cơ sở của chúng (không phải tên phẳng đầy đủ). Skill cấp cao nhất xuất hiện không nhóm ở cuối. Nếu mọi skill đều ở cấp cao nhất, đầu ra là danh sách phẳng — giống hệt định dạng cũ.

### check

Phát hiện skill lồng nhau và hiển thị đường dẫn tương đối:

```bash
$ skillshare check -g
! utils/remotion  update available · github.com/remotion-dev/skills

! Updates available for 1 skill, 14 up to date · 2.1s

Next
  skillshare update --all  pull the updates
```

### update

Hỗ trợ cả **đường dẫn đầy đủ** và **tên ngắn**:

```bash
# Đường dẫn tương đối đầy đủ
skillshare update -g frontend/react/react-best-practices

# Tên ngắn (basename) — tự động phân giải
skillshare update -g react-best-practices

# Cập nhật mọi thứ
skillshare update -g --all
```

Khi một tên ngắn khớp nhiều skill, skillshare yêu cầu bạn cụ thể hơn:

```
'my-skill' matches multiple items:
  - frontend/my-skill
  - backend/my-skill
Please specify the full path
```

### enable / disable

Thư mục giúp bật hoặc tắt toàn bộ một danh mục cùng lúc dễ dàng. `disable`/`enable` chấp nhận mẫu glob, nên hãy trỏ một mẫu vào thư mục:

```bash
# Tắt mọi skill dưới frontend/ (bất kỳ độ sâu nào)
skillshare disable "frontend/**"

# Bật lại toàn bộ thư mục với cùng mẫu
skillshare enable "frontend/**"

# Áp dụng tới targets
skillshare sync
```

Việc này ghi một dòng `frontend/**` duy nhất vào `.skillignore` và tiếp tục bao phủ bất cứ thứ gì bạn thêm vào thư mục sau này. Để bật tắt từng skill thay vào đó, hãy truyền tên của chúng (`skillshare disable frontend/react/react-best-practices`).

:::tip Đặt mẫu trong dấu ngoặc kép
Bao mẫu thư mục trong dấu ngoặc kép (`"frontend/**"`) để shell của bạn không mở rộng `*` trước.
:::

Xem [enable / disable](/docs/reference/commands/enable) và [cú pháp .skillignore](/docs/reference/filtering#skillignore) để biết chi tiết.

---

## Cài đặt trực tiếp vào thư mục {#install-directly-into-folders}

Dùng `--into` để cài đặt một skill vào thư mục con trong một bước — không cần `mv` thủ công:

```bash
# Cài đặt vào thư mục danh mục
skillshare install anthropics/skills -s pdf --into frontend
# → ~/.config/skillshare/skills/frontend/pdf/

# Lồng nhiều cấp
skillshare install ~/my-skill --into frontend/react
# → ~/.config/skillshare/skills/frontend/react/my-skill/

# Hoạt động với --track nữa
skillshare install github.com/team/skills --track --into devops
# → ~/.config/skillshare/skills/devops/_team-skills/

# Hoạt động ở chế độ dự án
skillshare install anthropics/skills -s pdf --into tools -p
# → .skillshare/skills/tools/pdf/
```

Sau `skillshare sync`, targets hiển thị tên đã tự động làm phẳng:
- `frontend/pdf/` → `frontend__pdf`
- `frontend/react/my-skill/` → `frontend__react__my-skill`
- `devops/_team-skills/frontend/ui/` → `devops___team-skills__frontend__ui`

:::tip
`--into` tạo thư mục trung gian tự động. Không cần `mkdir` trước.
:::

---

## Cấu trúc thư mục gợi ý

### Theo miền

```
skills/
├── frontend/
│   ├── react/
│   ├── vue/
│   └── css/
├── backend/
│   ├── api-design/
│   └── database/
├── devops/
│   ├── docker/
│   └── ci-cd/
└── utils/
    ├── git-workflow/
    └── code-review/
```

### Theo hệ sinh thái công cụ

```
skills/
├── vue/
│   ├── vue-best-practices/
│   ├── vue-debug-guides/
│   ├── vue-pinia-best-practices/
│   └── vue-router-best-practices/
├── react/
│   └── react-best-practices/
└── web/
    ├── accessibility/
    ├── performance/
    └── seo/
```

### Hỗn hợp: cá nhân + tracked repos

```
skills/
├── frontend/              # Skill cá nhân đã tổ chức
│   └── vue/
├── utils/                 # Tiện ích cá nhân
│   └── ascii-box-check/
├── _team-skills/          # Tracked repo (tự cập nhật)
│   ├── code-review/
│   └── deploy/
└── _org-standards/        # Tracked repo khác
    └── security/
```

---

## Quản lý phiên bản skill của bạn

Tổ chức skill trong thư mục kết hợp tự nhiên với git:

```bash
skillshare init --remote git@github.com:yourname/my-skills.git
skillshare push -m "organize skills into categories"
```

Điều này cho bạn:
- **Lịch sử** thay đổi skill giữa các máy
- **Backup** qua GitHub/GitLab
- **Chia sẻ** — người khác có thể duyệt và fork bộ sưu tập của bạn
- **Sync giữa các máy** qua `skillshare pull` (xem [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync))

---

## Di chuyển từ phẳng sang thư mục {#migrating-from-flat-to-folders}

:::tip Cài đặt mới
Với skill mới, dùng `--into` để cài đặt trực tiếp vào đúng thư mục — xem [Cài đặt trực tiếp vào thư mục](#install-directly-into-folders) ở trên.
:::

Skill bạn tự tạo (bằng `skillshare new` hoặc thủ công) không có bản ghi cài đặt, nên bạn có thể di chuyển chúng bằng `mv`:

```bash
cd ~/.config/skillshare/skills
mkdir -p frontend/react
mv my-react-notes frontend/react/
skillshare sync
```

Sau `sync`, targets được cập nhật tự động — symlinks phẳng cũ được dọn và tên đã làm phẳng mới được tạo.

:::warning Skill đã cài đặt bằng `skillshare install`
Đừng di chuyển skill đã cài đặt bằng `mv`. Bản ghi cài đặt của nó trong `.metadata.json` được khóa theo đường dẫn, nên bản ghi ở lại đường dẫn cũ cho đến lần `sync`, `install` tiếp theo hoặc **Cài đặt cái còn thiếu** nhận ra bản sao đã di chuyển (cùng tên, file không đổi kể từ cài đặt, chỉ một bản sao như vậy) và di chuyển nó; cho đến lúc đó `update` và `uninstall` không thể tìm thấy skill, và các dòng `.skillignore` không bao giờ đi theo. Hãy dùng [`skillshare move`](/docs/reference/commands/move) thay vào đó. Nó di chuyển skill cùng bản ghi cài đặt của nó, nên không có gì bị tải lại:

```bash
skillshare move react-best-practices frontend/react
skillshare sync
```

`move` cũng nhận nhiều skill và toàn bộ thư mục (`skillshare move frontend archive`). Thêm `--dry-run` để xem trước. Như `mv`, nó không cập nhật targets của bạn cho đến khi bạn chạy `skillshare sync`.
:::

---

## Xem thêm

- [Source & Targets](/docs/understand/source-and-targets) — Cách làm phẳng hoạt động
- [Tracked Repositories](/docs/understand/tracked-repositories) — Skill lồng nhau trong repo
- [Thực hành tốt nhất](./best-practices.md) — Quy ước đặt tên
- [install](/docs/reference/commands/install) — Cài đặt với `--into` cho thư mục con
