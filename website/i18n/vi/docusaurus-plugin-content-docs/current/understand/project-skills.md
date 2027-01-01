---
sidebar_position: 7
description: Cách chế độ dự án giới hạn skill trong một repo thông qua thư mục .skillshare/ được commit, gồm tự động phát hiện, định dạng cấu hình, thư mục source tùy chỉnh và khi nào chọn dự án thay vì toàn cục.
---

# Skill dự án

Chạy skillshare ở cấp dự án — skill giới hạn trong một repo duy nhất, chia sẻ qua git.

:::tip Khi nào điều này quan trọng?
Dùng skill dự án khi nhóm của bạn cần chỉ thị AI riêng cho repo (tiêu chuẩn viết mã, hướng dẫn triển khai, quy ước API) mà không nên nằm trong bộ sưu tập skill toàn cục cá nhân của bạn.
:::

## Kịch bản sử dụng

| Kịch bản | Ví dụ |
|----------|---------|
| **Onboarding monorepo** | Lập trình viên mới clone repo, chạy `skillshare install -p && skillshare sync` — có ngay ngữ cảnh dự án |
| **Quy ước API** | Nhúng hướng dẫn phong cách API dưới dạng skill để mọi trợ lý AI tuân theo quy ước của nhóm |
| **Ngữ cảnh riêng của lĩnh vực** | Ứng dụng tài chính với quy tắc pháp lý, ứng dụng y tế với hướng dẫn tuân thủ |
| **Công cụ dự án** | Kiến thức triển khai CI/CD, mẫu kiểm thử, script migration riêng cho repo này |
| **Tăng tốc onboarding** | "Auth ở đây hoạt động thế nào?" — AI đã biết, từ skill dự án đã commit |
| **Dự án mã nguồn mở** | Người bảo trì commit `.skillshare/` để người đóng góp nhận ngữ cảnh AI riêng của dự án khi clone |
| **Tuyển chọn skill cộng đồng** | Mục `skills:` trong `config.yaml` của một repo đóng vai trò danh sách skill được tuyển chọn — ai cũng `install -p` được để có cùng thiết lập |

---

## Tổng quan

```mermaid
flowchart TD
    SRC["`.skillshare/skills/
(source dự án — đã commit vào git)

my-skill/ &nbsp; remote-skill/`"]
    CLAUDE[".claude/skills"]
    CURSOR[".cursor/skills"]
    CUSTOM["custom/skills"]

    SRC -->|sync| CLAUDE
    SRC -->|sync| CURSOR
    SRC -->|sync| CUSTOM
```

---

## Tự động phát hiện

skillshare tự động vào chế độ dự án khi `.skillshare/config.yaml` tồn tại trong thư mục hiện tại:

```bash
cd my-project/           # Có .skillshare/config.yaml
skillshare sync          # → Chế độ dự án (tự động phát hiện)
skillshare status        # → Chế độ dự án (tự động phát hiện)
```

:::tip Không cần cấu hình
Chỉ cần `cd` vào bất kỳ dự án nào có `.skillshare/` — skillshare tự phát hiện. Không flag, không biến môi trường, không cần cấu hình.
:::

Để ép một chế độ cụ thể:

```bash
skillshare sync -p       # Ép chế độ dự án
skillshare sync -g       # Ép chế độ toàn cục
```

---

## Toàn cục so với dự án

| | Chế độ toàn cục | Chế độ dự án |
|---|---|---|
| **Source** | `~/.config/skillshare/skills/` | `.skillshare/skills/` (gốc dự án) |
| **Cấu hình** | `~/.config/skillshare/config.yaml` | `.skillshare/config.yaml` |
| **Targets** | Thư mục AI CLI toàn hệ thống | Thư mục theo từng dự án |
| **Chế độ sync** | Merge, copy hoặc symlink (theo từng target) | Merge, copy hoặc symlink (theo từng target, mặc định merge) |
| **Tracked repos** | Được hỗ trợ (`--track`) | Được hỗ trợ (`--track -p`) |
| **Tích hợp Git** | Tùy chọn (`push`/`pull`) | Skill commit trực tiếp vào repo dự án |
| **Phạm vi** | Mọi dự án trên máy | Một repo duy nhất |

Thêm thư mục dự án cá nhân bằng [`skillshare project add`](/docs/reference/commands/project) hoặc trang **Projects** của dashboard. Chúng được lưu dưới [`projects`](/docs/reference/targets/configuration#projects) trong cấu hình toàn cục, hoặc chỉ trên máy này khi bạn chọn như vậy. Mỗi thư mục có skill và agent riêng với một lần sync, không cần cấu hình repo. MCP và hook giữ khai báo riêng trong cấu hình toàn cục. Xem [nơi dự án được lưu](/docs/reference/commands/project#local-registrations) và [Nhiều dự án, một cấu hình](/docs/how-to/recipes/many-projects-one-config#scenario).

---

## Cấu trúc thư mục `.skillshare/`

```
<project-root>/
├── .skillshare/
│   ├── config.yaml              # Targets + cài đặt (gồm extras)
│   ├── skills.lock.json         # Commit mỗi skill từ xa được ghim (tự quản lý, hãy commit nó)
│   ├── skills/.metadata.json    # Metadata lúc chạy (hash, dấu thời gian — tự quản lý, đã gitignore)
│   ├── .gitignore               # Bỏ qua logs/, trash/, backups/, .metadata.json, và các skill mà install -p lấy về
│   ├── extras/                  # Thư mục source extras
│   │   └── rules/               # ví dụ extras init rules --target .claude/rules -p
│   │       └── coding.md
│   └── skills/
│       ├── my-local-skill/      # Tạo thủ công hoặc qua `skillshare new`
│       │   └── SKILL.md
│       ├── remote-skill/        # Cài qua `skillshare install -p`
│       │   └── SKILL.md
│       ├── tools/               # Thư mục danh mục (qua --into tools)
│       │   └── pdf/             # Cài qua `skillshare install ... --into tools -p`
│       │       └── SKILL.md
│       └── _team-skills/        # Cài qua `skillshare install --track -p`
│           ├── .git/            # Lịch sử Git được giữ nguyên
│           ├── frontend/ui/
│           └── backend/api/
├── .claude/
│   └── skills/
│       ├── my-local-skill → ../../.skillshare/skills/my-local-skill
│       ├── remote-skill → ../../.skillshare/skills/remote-skill
│       ├── tools__pdf → ../../.skillshare/skills/tools/pdf
│       ├── _team-skills__frontend__ui → ../../.skillshare/skills/_team-skills/frontend/ui
│       └── _team-skills__backend__api → ../../.skillshare/skills/_team-skills/backend/api
└── .cursor/
    └── skills/
        └── (cùng cấu trúc symlink như .claude/skills/)
```

Symlink trong chế độ dự án dùng **đường dẫn tương đối** (ví dụ `../../.skillshare/skills/...`). Điều này làm thư mục dự án di động được — đổi tên, di chuyển, hoặc clone trên máy khác và mọi symlink vẫn hoạt động. Chế độ toàn cục dùng đường dẫn tuyệt đối vì source và các target nằm ở các vị trí hệ thống file riêng biệt.

---

## Thư mục dự án hiển thị {#visible-project-directory}

Các repo coi skill là nội dung review được thay vì trạng thái công cụ có thể dùng thư mục `skillshare/` hiển thị thay vì `.skillshare/` ẩn:

```bash
skillshare init -p --visible
```

```
<project-root>/
├── skillshare/
│   ├── config.yaml
│   └── skills/
└── src/
```

Mọi thứ còn lại đều giống hệt — `config.yaml`, `skills/`, `agents/`, `extras/`, và các thư mục vận hành `trash/`, `backups/` và `logs/` đều nằm trong thư mục dự án đang dùng, bất kể là thư mục nào.

Việc phát hiện kiểm tra `.skillshare/config.yaml` trước và `skillshare/config.yaml` sau, nên:

- Dự án hiện hữu không bị ảnh hưởng.
- Nếu cả hai thư mục đều tồn tại, `.skillshare/` thắng.
- Để di chuyển một dự án hiện hữu, chạy `mv .skillshare skillshare`, rồi `skillshare sync -p --all` để sửa các target vẫn trỏ tới thư mục cũ. Nếu cài đặt `sources` của bạn tham chiếu tường minh tới `.skillshare/`, hãy cập nhật các đường dẫn đó trong `config.yaml` trước khi sync.

`init -p` không kèm `--visible` vẫn tiếp tục tạo `.skillshare/`.

:::note
Thư mục cấu hình toàn cục cũng tên là `skillshare` (`~/.config/skillshare/`). Chỉ thư mục `skillshare/` bên trong gốc dự án mới được coi là dự án.
:::

### Thiếu cấu hình

Khi một thư mục không có dự án skillshare, `status`, `list`, `diff`, `diff agents`, `target list`, `target <name>` (xem chi tiết target), và `sync --dry-run` (kể cả cho một loại, như `sync mcp --dry-run` hoặc `hooks sync --dry-run`) trong chế độ dự án sẽ yêu cầu bạn chạy `skillshare init -p` và để nguyên thư mục không động tới. Với `--json`, chúng trả về một đối tượng JSON có trường `error`. Điều tương tự áp dụng cho thư mục dự án không có `config.yaml` và không có skill hay agent, như thư mục chỉ còn log hoặc thư mục rỗng.

Lệnh ghi như `install`, `sync`, `update`, `uninstall`, và `target add` hoặc `target remove` vẫn tự động khởi tạo dự án. `--dry-run` của chúng là xem trước, nên nó yêu cầu bạn chạy `skillshare init -p` thay vào đó. Một [repo skill dùng chung](/docs/how-to/recipes/centralized-skills-repo) tạo bằng `--config local` sẽ sinh lại `config.yaml` của nó ở mọi lệnh, kể cả lệnh chỉ đọc, vì `.skillshare/.gitignore` của nó liệt kê `config.yaml`.

Nếu thư mục dự án chứa skill hoặc agent và `config.yaml` còn thiếu của nó không bị gitignore, hãy khôi phục file từ kiểm soát phiên bản hoặc chạy `skillshare init -p` một cách chủ đích để tạo cấu hình mới.

---

## Định dạng cấu hình

`.skillshare/config.yaml`:

```yaml
targets:
  - claude                    # Target đã biết (dùng đường dẫn mặc định)
  - cursor                         # Target đã biết
  - name: custom-ide               # Target tùy chỉnh với đường dẫn tường minh
    path: ./tools/ide/skills
    mode: symlink                  # Tùy chọn: "merge" (mặc định), "copy", hoặc "symlink"
  - name: codex                    # Bộ lọc tùy chọn (chế độ merge)
    include: [codex-*]
    exclude: [codex-experimental-*]
```

**Targets** hỗ trợ hai định dạng:
- **Ngắn**: Chỉ tên target (ví dụ `claude`). Dùng đường dẫn mặc định đã biết, chế độ merge.
- **Dài**: Đối tượng với `name`, `path` tùy chọn, `mode` tùy chọn (`merge`, `copy`, hoặc `symlink`), và bộ lọc `include`/`exclude` tùy chọn. Hỗ trợ đường dẫn tương đối (phân giải từ gốc dự án) và mở rộng `~`.

Dependency skill từ xa được khai báo trong `config.yaml` dưới `skills:`:

```yaml
targets:
  - claude
  - cursor

skills:
  - name: pdf
    source: anthropic/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true
  - name: review
    source: github.com/team/skills/code-review
    group: frontend
```

Danh sách **Skills** khai báo những gì `install -p` có thể lấy về: skill từ một repo, và thư mục cục bộ bạn chỉ định bằng đường dẫn tương đối như `./vendor/review`. Các skill khác không cần mục ở đây vì đồng đội nhận file của chúng từ Git: skill bạn tự viết trong `.skillshare/skills/`, và skill cài từ đường dẫn tuyệt đối (shell cũng đổi `~/Downloads/review` thành đường dẫn tuyệt đối). Đường dẫn được giữ nguyên là `~/review`, như trong dashboard, sẽ được khai báo đúng như vậy và chỉ dùng được với đồng đội có cùng thư mục đó. Sau khi cài đặt, skillshare cho biết cần commit những thư mục nào.

Mục đã ghi sẵn một đường dẫn trên máy của bạn sẽ được giữ nguyên. Để chia sẻ skill đó, hãy gỡ nó, cài lại rồi commit các file của nó.

- `tracked: true`: Cài bằng `--track` (repo git với `.git/` được giữ nguyên). Khi ai đó chạy `skillshare install -p`, tracked skills được clone với lịch sử git đầy đủ để `skillshare update` hoạt động đúng.
- `group`: Đường dẫn thư mục con (tương ứng với `--into` lúc cài đặt).

Metadata lúc chạy (dấu thời gian cài đặt, hash file, SHA commit) được lưu riêng trong `.skillshare/skills/.metadata.json` — file này tự quản lý và đã gitignore. Một dự án đã commit nó trước khi quy tắc này tồn tại nên chạy `git rm --cached .skillshare/skills/.metadata.json` một lần để ngừng theo dõi nó. Đồng đội pull thay đổi đó sẽ mất bản sao file của họ, nên họ xóa thư mục của các skill đã cài và chạy `skillshare install -p` để cài và ghi lại chúng.

:::tip Manifest skill di động
`config.yaml` là manifest skill khai báo. Trong một dự án, commit nó vào git và ai cũng chạy được `skillshare install -p && skillshare sync`. Với chế độ toàn cục, `.metadata.json` đóng vai trò manifest vì cấu hình toàn cục không cần chia sẻ qua git.
:::

### Lockfile {#lockfile}

`config.yaml` nói skill đi theo thứ gì, như nhánh mặc định của một repo. `.skillshare/skills.lock.json` ghi lại đó là commit nào khi ai đó cài hoặc cập nhật nó lần cuối. Commit cả hai, và mọi người chạy `skillshare install -p` đều nhận cùng nội dung, kể cả sau khi repo upstream đã đi tiếp.

```json
{
  "version": 1,
  "skills": {
    "pdf": {
      "source": "github.com/anthropics/skills/skills/pdf",
      "commit": "8f14e45fceea167a5a36dedd4bea2543ce848564",
      "tree_hash": "f88c87101780018cfabdd229d5d92abedd6f640e"
    }
  }
}
```

Skillshare không ghi thông tin đăng nhập của URL nguồn vào cả hai tệp, nên đồng đội cần có [quyền truy cập riêng](/docs/reference/commands/install#private-repositories) vào repo riêng tư.

File được viết hộ bạn. Bạn không bao giờ sửa nó:

| Lệnh | Ảnh hưởng tới lockfile |
|---------|------------------------|
| `skillshare install <source> -p` | Ghim skill mới vào commit nó được cài từ |
| `skillshare install -p` | Cài mọi skill tại commit đã ghim. Skill đã cài ở commit khác sẽ được chuyển tới commit đã ghim |
| `skillshare install -p --json` | Với `--json`, bản sao hiện hữu bị bỏ qua kể cả khi lock dự án trỏ tới commit khác; thêm `--force` để đi theo ghim đó. |
| `skillshare install -p --frozen` | Xác thực mọi skill khớp lockfile và không bao giờ ghi nó. Xem [Cài đặt frozen cho CI](/docs/reference/commands/install#frozen-install) |
| `skillshare update <name> -p` | Chuyển skill tới commit mới nhất và viết lại ghim của nó, để thay đổi hiện trong review mã |
| `skillshare uninstall <name> -p` | Gỡ ghim |

Tracked repos cũng được ghim. Chúng được đặt lại về commit đã ghim nhưng vẫn ở trên nhánh của chúng, để `skillshare update` vẫn pull được. Một ghim bị bỏ qua một khi `source` của skill trong `config.yaml` không còn khớp với nó. Các source đường dẫn cục bộ không có commit và không được ghim.

Ghim chỉ di chuyển khi bạn di chuyển skill, bằng `update` hoặc cài lại ép buộc. Nếu ghim của đồng đội mới hơn bản sao của bạn, các lệnh khác để nguyên ghim cho tới khi `skillshare install -p` đưa bản sao của bạn lên theo nó. `install -p` không di chuyển skill bạn đã sửa hoặc tracked repo có commit riêng của bạn; nó nói rõ điều đó và để nguyên bản sao. `install -p --dry-run` không tải về, nên với repo có commit riêng của bạn nó chỉ cảnh báo việc di chuyển có thể bị từ chối. `skillshare install -p --force` thay thay đổi của bạn bằng commit đã ghim. Một bản checkout Git, tức tracked repo hoặc thư mục skill có `.git` riêng, không bị di chuyển kể cả khi đó nếu nó có thay đổi chưa commit; hãy commit hoặc loại bỏ chúng trước. Thư mục cùng tên nhưng không có bản ghi cài đặt, như skill bạn tự viết, cũng được để nguyên và báo cáo là thất bại. Nếu các file của nó đã được commit vào dự án, nó được bỏ qua mà không báo lỗi, trừ khi dùng `--frozen`; bản sao đã commit do bạn hoặc một lần pull thay đổi cũng vậy. Đổi tên nó để giữ cả hai, hoặc chạy `skillshare install -p --force` để thay thế nó. `--force` cũng cài skill mà audit sẽ chặn; xóa thư mục và chạy `skillshare install -p` thì không.

Khi tracked repo thiếu `.git`, `install -p` so sánh các tệp với commit đã ghim ngay cả khi thiếu `.metadata.json`. Nếu khớp, lệnh chỉ khôi phục `.git`. Nếu khác, lệnh giữ nguyên thư mục kể cả khi có `--force`.

Skill cài bằng phiên bản skillshare cũ hơn không có commit đã ghi. Chúng được ghim vào lần cập nhật hoặc cài lại tiếp theo.

Agent có lockfile riêng, `.skillshare/agents.lock.json`: xem [Chia sẻ agent của dự án với đội nhóm](./agents.md#share-project-agents).

Lockfile khác với `--branch <sha>`: flag đó ghim skill vĩnh viễn, và `update` cài lại cùng bản sửa đổi. Với lockfile, skill vẫn tiếp tục đi theo nhánh của nó, và chỉ `update` tường minh mới di chuyển nó.

### Khi đồng đội di chuyển một skill {#teammate-moves}

Khi đồng đội di chuyển một skill sang thư mục khác, `skillshare install -p` cũng di chuyển bản sao đã cài của bạn tới đó, kèm các sửa đổi và phát hiện audit đã chấp nhận của bạn, và không tải gì trừ khi ghim mới hơn. Nó tìm một bản sao đã cài từ cùng source mà `config.yaml` không còn liệt kê tại đường dẫn của nó; khi nhiều bản sao phù hợp, bản có cùng tên thư mục sẽ di chuyển. Một bản sao ở nguyên tại chỗ, và skill được cài tại đường dẫn mới của nó, khi tên không quyết định được bản nào đã di chuyển, khi nó là tracked repo, một liên kết hoặc một phần của plugin đã giải nén, hoặc khi thư mục của nó chứa file nhóm bạn đã commit hoặc một skill vẫn khai báo ở đó. `--frozen` không bao giờ di chuyển bản sao. `install -p` liệt kê các skill đã cài mà `config.yaml` không còn có, kèm lệnh gỡ chúng, và không thêm chúng trở lại.

---

## Thư mục source tùy chỉnh {#custom-source-directories}

Theo mặc định, chế độ dự án đọc skill, agent và extras từ `.skillshare/skills/`, `.skillshare/agents/`, và `.skillshare/extras/`. Ghi đè các đường dẫn này bằng map `sources` tùy chọn khi bạn muốn giữ nội dung skill cạnh tài liệu dự án khác:

```yaml
sources:
  skills: ./docs/skills
  agents: ./docs/agents
  extras: ./docs/extras
targets:
  - claude
```

Mỗi khóa là tùy chọn — bỏ qua một khóa sẽ dự phòng về đường dẫn `.skillshare/<type>/` mặc định. Đường dẫn được phân giải tương đối với gốc dự án, và đường dẫn tuyệt đối (kể cả `~`) cũng hoạt động.

**Bố cục phổ biến:**

```yaml
# Đặt nội dung skill cùng chỗ với tài liệu dự án hiện hữu
sources:
  skills: ./docs/skills

# Giữ agent trong thư mục con tập trung vào AI
sources:
  agents: ./ai/agents
```

**Ràng buộc:**

- **Không trùng với đường dẫn target.** `skillshare sync -p` từ chối cấu hình mà một source phân giải thành cùng thư mục với một target (hoặc cái này chứa cái kia). Điều này ngăn `sync --force` quét sạch source đã cấu hình. Ví dụ, `sources.skills: .claude/skills` kết hợp với target `claude` bị từ chối với lỗi `overlaps`.
- **Đường dẫn bên ngoài bỏ qua quản lý gitignore.** Khi một source phân giải ra ngoài gốc dự án (đường dẫn tuyệt đối ở nơi khác trên đĩa), skillshare không thêm mục vào `.gitignore` của dự án. Hãy tự quản lý quy tắc bỏ qua trong thư mục source nếu cần.
- **Thư mục vận hành ở lại trong thư mục dự án.** Trash, backups và nhật ký thao tác luôn nằm dưới thư mục dự án đang hoạt động (`.skillshare/`, hoặc `skillshare/` — xem bên dưới) bất kể cài đặt `sources`.
- **`init -p` luôn tạo sẵn `{skills,agents}/` trong thư mục dự án.** Các source tùy chỉnh chỉ có hiệu lực sau khi bạn sửa `config.yaml`.

---

## Hạn chế của chế độ

Chế độ dự án có một số giới hạn có chủ đích:

| Tính năng | Được hỗ trợ? | Ghi chú |
|---------|-----------|-------|
| Chế độ sync merge | ✓ | Mặc định, symlink theo từng skill |
| Chế độ sync copy | ✓ | Theo từng target qua `skillshare target <name> --mode copy -p` |
| Chế độ sync symlink | ✓ | Theo từng target qua `skillshare target <name> --mode symlink -p` |
| Repo `--track` | ✓ | Clone vào `.skillshare/skills/_repo/`, thêm vào `.gitignore` (`logs/`, `trash/`, `backups/`, và các file `.metadata.json` cũng bị bỏ qua theo mặc định) |
| `--discover` | ✓ | Phát hiện và thêm các target mới vào cấu hình dự án hiện hữu |
| `push` / `pull` | ✗ | Dùng git trực tiếp trên repo dự án |
| `collect` | ✓ | Collect skill cục bộ từ các target dự án về `.skillshare/skills/` |
| `extras` | ✓ | Extras sync, init, list, remove, collect — đều hỗ trợ `-p` |
| `backup` / `restore` | ✗ | Không cần (các target dự án tái tạo được) |

---

## Khi nào dùng: Dự án so với tổ chức

| Nhu cầu | Dùng |
|------|-----|
| Skill riêng cho **một repo** (phong cách API, triển khai, quy tắc lĩnh vực) | **Skill dự án** — commit vào repo |
| Skill chia sẻ trên **mọi dự án** (tiêu chuẩn viết mã, kiểm tra bảo mật) | **Skill tổ chức** — tracked repos qua `--track` |
| **Onboarding** thành viên mới vào một dự án cụ thể | **Skill dự án** — clone + install + sync |
| **Onboarding** thành viên mới vào tổ chức | **Skill tổ chức** — một lệnh cài đặt |
| Cả ngữ cảnh repo **và** tiêu chuẩn tổ chức | **Dùng cả hai** — chúng cùng tồn tại độc lập |

---

## Xem thêm

- [Thiết lập dự án](/docs/how-to/sharing/project-setup) — Hướng dẫn thiết lập từng bước
- [Quy trình dự án](/docs/how-to/daily-tasks/project-workflow) — Sử dụng chế độ dự án hằng ngày
- [Skill toàn tổ chức](/docs/how-to/sharing/organization-sharing) — Chia sẻ toàn nhóm
