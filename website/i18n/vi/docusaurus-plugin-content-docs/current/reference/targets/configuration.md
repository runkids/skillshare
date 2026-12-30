---
sidebar_position: 4
description: Tài liệu tham chiếu về file config.yaml của skillshare và các trường của nó, cấu hình dự án, hỗ trợ IDE bằng JSON Schema, audit rules tùy chỉnh, siêu dữ liệu skill và đường dẫn theo nền tảng.
---

# Cấu hình

Tài liệu tham chiếu file cấu hình của skillshare.

## Tổng quan

```text
~/.config/skillshare/
├── config.yaml          ← File cấu hình
├── skills/              ← Thư mục source (các skill của bạn)
│   ├── .metadata.json   ← Siêu dữ liệu skill (tự động quản lý)
│   ├── my-skill/
│   ├── another/
│   └── _team-repo/      ← Tracked repo
├── extras/              ← Thư mục gốc source extras
│   └── rules/           ← Tài nguyên extra (ví dụ: rules)

~/.local/share/skillshare/
└── backups/             ← Backup tự động
    └── 2026-01-20.../
```

---

## Hỗ trợ IDE (JSON Schema) {#ide-support}

Các file cấu hình có một chỉ thị YAML Language Server giúp bật **tự động hoàn thành**, **kiểm tra tính hợp lệ** và **tài liệu khi di chuột** trong các trình soạn thảo được hỗ trợ.

Các cấu hình mới do `skillshare init` tạo sẽ tự động có dòng này:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json
source: ~/.config/skillshare/skills
targets:
  claude:
    path: ~/.claude/skills
```

### Thêm vào cấu hình hiện có

Nếu cấu hình của bạn được tạo trước tính năng này, hãy thêm comment đó làm **dòng đầu tiên**:

**Cấu hình toàn cục** (`~/.config/skillshare/config.yaml`):
```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json
```

**Cấu hình dự án** (`.skillshare/config.yaml`):
```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/project-config.schema.json
```

Hoặc đơn giản là chạy lại `skillshare init --force` (toàn cục) hoặc `skillshare init -p --force` (dự án) để tạo lại cấu hình kèm comment schema.

### Trình soạn thảo được hỗ trợ

| Trình soạn thảo | Extension cần thiết |
|--------|-------------------|
| VS Code | [YAML](https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml) của Red Hat |
| JetBrains IDEs | Hỗ trợ YAML tích hợp sẵn |
| Neovim | [yaml-language-server](https://github.com/redhat-developer/yaml-language-server) qua LSP |

---

## File cấu hình

**Vị trí:** `~/.config/skillshare/config.yaml`

### Ví dụ đầy đủ

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/config.schema.json

# Đi theo các liên kết thư mục nằm ngay dưới source skills (phải bật thủ công)
# follow_source_links: true

# Chế độ sync mặc định cho các target mới
mode: merge

# Cách đặt tên target mặc định (flat, standard hoặc prefixed)
# target_naming: flat

# Các target (thư mục skill của AI CLI)
targets:
  claude:
    path: ~/.claude/skills
    # mode: merge (kế thừa từ mặc định)

  codex:
    path: ~/.codex/skills
    mode: symlink  # Ghi đè chế độ mặc định
    include: [codex-*] # chỉ chế độ merge/copy

  cursor:
    path: ~/.cursor/skills
    mode: copy  # file thật cho Cursor
    exclude: [experimental-*] # chỉ chế độ merge/copy

  # Target tùy chỉnh
  myapp:
    path: ~/apps/myapp/skills

# Skill từ xa — tự động quản lý bởi install/uninstall
skills:
  - name: pdf
    source: anthropics/skills/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true

# Gấp $HOME → ~ khi lưu (thân thiện với dotfiles)
# preserve_tilde_on_save: true

# Thư mục cho commit/push/pull (mặc định skills, agents, extras, root)
# git_root: skills

sources:
  skills: ~/.config/skillshare/skills
  agents: ~/my-agents
  extras: ~/my-extras

# Tài nguyên không phải skill cần sync
extras:
  - name: rules
    source: ~/company-shared/rules   # tùy chọn ghi đè riêng cho từng extra
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
        mode: copy

# File cần bỏ qua khi sync
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
  - "**/*.log"
```

---

## Các trường

### `source`

Đường dẫn tới thư mục skills của bạn (nguồn sự thật duy nhất).

```yaml
source: ~/.config/skillshare/skills
```

**Mặc định:** `~/.config/skillshare/skills`

### `follow_source_links` {#follow_source_links}

Bật để khám phá skill thông qua một symlink (trên Unix) hoặc junction (trên Windows) đặt ngay dưới source skills.

| Trường | Kiểu | Mặc định | Phạm vi |
|-------|------|---------|-------|
| `follow_source_links` | boolean | `false` | Cấu hình toàn cục và dự án |

```yaml title="~/.config/skillshare/config.yaml"
follow_source_links: true
```

Với giá trị mặc định `false`, quá trình khám phá bỏ qua các liên kết ở cấp đầu tiên và `skillshare doctor` báo chúng là chưa được đi theo. Với `true`, một liên kết cấp đầu tiên trỏ tới một thư mục được coi là chính thư mục đó dưới tên của liên kết. Các liên kết nằm sâu hơn trong cây không được đi theo khi khám phá. Cài đặt này tách biệt với việc liên kết chính thư mục gốc source, vốn đã được hỗ trợ mà không cần bật thủ công.

Ví dụ, liên kết một bản checkout hiện có vào source bằng [`skillshare link`](../commands/link.md):

```bash
skillshare link ~/code/dev-skills --enable
skillshare sync
```

Lệnh này tạo `~/.config/skillshare/skills/_dev-skills` và, với `--enable`, đặt `follow_source_links: true`. Lệnh từ chối một target mà các chốt an toàn bên dưới sẽ bỏ qua, và [`skillshare unlink _dev-skills`](../commands/unlink.md) sẽ gỡ liên kết đó.

:::note Liên kết thủ công
Một liên kết bạn tự tạo (`ln -s ~/code/dev-skills ~/.config/skillshare/skills/_dev-skills`) cũng được đi theo theo cùng cách; khi đó các chốt an toàn chỉ được `skillshare doctor` báo lại sau đó.
:::

Nếu `~/code/dev-skills` chứa một mục `.git`, `_dev-skills` trở thành một nhóm tracked repo và các mục con của nó được khám phá thành skill. Sync sẽ liên kết hoặc sao chép chúng như mọi skill khác. Ở chế độ symlink, việc chỉnh sửa file trong bản checkout thật sẽ thấy ngay ở các target; chế độ copy cần sync lại.

Git worktree và submodule có file `.git` cũng là các bản checkout: `update --all` bỏ qua chúng, và dashboard từ chối cập nhật chúng.

:::warning Cập nhật sẽ thay đổi bản checkout thật
`skillshare update _dev-skills` chuẩn bị và audit một bản ứng viên cô lập, rồi phát hành phiên bản đã được phê duyệt vào `~/code/dev-skills`. Nếu bị từ chối, bản checkout thật đó giữ nguyên không đổi. `skillshare update _dev-skills --force` chỉ loại bỏ các thay đổi chưa commit của nó khi phát hành bản ứng viên. `skillshare update --all` bỏ qua các liên kết được đi theo kèm cảnh báo, kể cả với `--force`; hãy cập nhật chúng theo tên. `skillshare install <url> --track --update` vẫn từ chối một bản checkout được đi theo mà có thay đổi chưa commit; hãy commit hoặc stash trước. Dashboard không bao giờ cập nhật các bản checkout Git được đi theo, kể cả khi thử lại với force; chúng do bạn tự quản lý.
:::

#### Các chốt an toàn

- Một liên kết trỏ tới thư mục gốc source hoặc một thư mục tổ tiên của nó sẽ bị bỏ qua.
- Một liên kết chồng lấp với một target sync sẽ bị bỏ qua. Điều này được quyết định từ văn bản của liên kết, nên cũng áp dụng khi thư mục target chưa tồn tại.
- Một liên kết mà target của nó bị thiếu hoặc không đọc được sẽ bị bỏ qua kèm cảnh báo. Lỗi đọc trong khi duyệt target hoặc bất kỳ thư mục con nào của nó cũng đánh dấu liên kết là không khả dụng, ngay cả khi quá trình khám phá đã trả về một số skill. Lượt chạy đó **không thực hiện việc cắt tỉa, xóa bản sao mồ côi hay xóa siêu dữ liệu**. Một skill trùng tên với một skill nằm sau liên kết sẽ trông như đứng một mình trong lượt chạy đó, nên nó lấy tên riêng của mình và quay lại tên đường dẫn đầy đủ khi liên kết trở lại; ở chế độ copy, nó được sao chép lại mỗi lần. Một ổ đĩa ngoài chưa được gắn là an toàn: gắn lại và chạy sync lần nữa. `skillshare doctor` liệt kê các liên kết target treo phía sau liên kết source đó là đang chờ nó, không phải liên kết hỏng cần cắt tỉa. Việc phân loại này dùng target đã lưu của liên kết, nên cũng hoạt động với `target_naming: standard`.
- Một liên kết tới một file (chẳng hạn một `.skillignore` dùng chung) không phải liên kết thư mục. Nó vẫn là một mục thông thường và không bao giờ ảnh hưởng tới việc cắt tỉa.

#### Cách khám phá quyết định

Mọi lệnh đọc source (`list`, `sync`, `update`, `status`, dashboard) đều duyệt source qua một bộ duyệt dùng chung. Với mỗi mục ở cấp đầu tiên, nó quyết định như sau:

```mermaid
flowchart TD
    A[Mục cấp đầu tiên dưới source skills] --> B{Symlink hoặc junction?}
    B -- không --> C[Thư mục hoặc file thông thường]
    B -- có --> D{follow_source_links đang bật?}
    D -- không --> E[Bị bỏ qua; doctor báo là chưa được đi theo]
    D -- có --> H{Liên kết trỏ tới thư mục gốc source hoặc thư mục cha của nó?}
    H -- có --> I[Bị bỏ qua kèm cảnh báo: vòng lặp]
    H -- không --> J{Liên kết trỏ vào trong hoặc quanh một target sync?}
    J -- có --> K[Bị bỏ qua kèm cảnh báo: chồng lấp target]
    J -- không --> F{Target có tồn tại?}
    F -- không --> G[Bị bỏ qua kèm cảnh báo; lượt chạy này không xóa gì]
    F -- có --> N{Target có phải thư mục?}
    N -- không --> O[Mục thông thường, chẳng hạn liên kết tới file dùng chung]
    N -- có --> R{Target có đọc được?}
    R -- không --> G
    R -- có --> L[Được coi là thư mục dưới tên liên kết, chỉ một cấp]
    L --> M[Skill giữ đường dẫn logic như source/_dev-skills/foo]
```

#### Skill trên ổ đĩa ngoài {#skills-on-an-external-drive}

Giữ một bản checkout trên ổ đĩa ngoài và liên kết nó vào source:

```bash
skillshare link /Volumes/Work/dev-skills --enable
skillshare sync
```

Khi ổ đĩa được gắn, `_dev-skills` hoạt động như mọi nhóm tracked repo khác. Khi nó không được gắn:

- `list`, `sync`, `status`, `update --all`, `audit` và dashboard bỏ qua liên kết và in một cảnh báo nêu tên nó. `sync --json` liệt kê nó dưới `warnings`; `audit --format json` liệt kê nó dưới `warnings` và đặt `incomplete: true`, để tự động hóa phân biệt được lượt chạy một phần với lượt chạy hoàn chỉnh.
- Lượt chạy đó **không xóa gì**: các liên kết và bản sao ở target đến từ ổ đĩa vẫn giữ nguyên, bản sao mồ côi không bị dọn, và siêu dữ liệu cài đặt của các skill của nó được giữ lại, vì một liên kết không khả dụng nghĩa là danh mục chưa đầy đủ, chứ không phải skill đã bị gỡ.
- Ở chế độ symlink, các liên kết ở target trỏ tới đường dẫn chưa gắn, nên các công cụ AI không đọc được những skill đó cho tới khi ổ đĩa trở lại. Ở chế độ copy, các bản sao vẫn hoạt động.
- `skillshare doctor` hiển thị những liên kết target đó là đang chờ liên kết source, dưới dạng cảnh báo, và không đề xuất cắt tỉa chúng.
- Không cần đăng ký lại gì: gắn ổ đĩa và chạy `skillshare sync` lần nữa.

Đường dẫn gắn phải giữ nguyên giữa các phiên. Trên macOS đó là `/Volumes/<name>`, nên hãy giữ tên volume cố định. Trên Windows, ký tự ổ đĩa thay đổi giữa các lần cắm sẽ khiến junction trỏ sai chỗ; hãy gán một ký tự cố định trong Disk Management hoặc dùng đường dẫn thư mục được gắn thay thế.

#### Thư mục source trống {#empty-source-folders}

Một ổ đĩa cũng có thể được gắn trên chính thư mục source hoặc trên một thư mục bên trong nó, chẳng hạn `skills/nas/`. Khi nó không được gắn, thư mục đó vẫn ở đó nhưng trống. `sync` không phân biệt được điều này với việc bạn tự tay xóa skill, agent hoặc file extras, nên nó giữ lại các liên kết và bản sao ở target dẫn vào một thư mục source trống và in cảnh báo kèm tên thư mục:

```text
! claude: kept 2 skills from /Users/me/skills/nas, which is empty: if its drive is not connected, connect it and sync again; if you deleted the skills on purpose, delete that folder too, or sync with --force
```

- Mọi thứ còn lại sync như thường, và các mục mồ côi khác vẫn bị cắt tỉa. Với skill và agent, `diff` và trang Sync của dashboard cũng nêu tên thư mục. `doctor` liệt kê những liên kết như vậy, nhưng không liệt kê bản sao, dưới dạng cảnh báo; với một extra, chỉ các liên kết nằm trực tiếp trong thư mục target của nó.
- Siêu dữ liệu cài đặt, và các mục `skills:` của một dự án, cũng được giữ lại cho các skill từng nằm trong một thư mục trống bên trong source.
- `skillshare uninstall`, `skillshare move` và `skillshare update --prune` gỡ các thư mục mà chúng làm trống, nên lần `sync` tiếp theo cắt tỉa như thường. Chúng không thể gỡ một thư mục liên kết hoặc một điểm gắn thật mà chúng để trống; sau đó hãy dùng `sync --force`, như đầu ra của `uninstall` đã nói. `skillshare uninstall agents`, và việc xóa hoặc di chuyển một ghi chú bộ nhớ, cũng gỡ các thư mục mà chúng làm trống. Sau khi xóa ghi chú bộ nhớ cuối cùng, hãy chạy `sync extras --force`. Sau khi tự tay xóa file cuối cùng của một thư mục, hãy xóa luôn thư mục đó.
- `sync --force` chỉ bao phủ skill. Dùng `sync agents --force` cho agent, `sync extras --force` cho extras, hoặc `sync --all --force` cho mọi thứ. Mỗi lệnh cũng thay thế các file ở target đã bị chỉnh sửa hoặc thêm vào ở đó dưới tên của một file trong source.
- Ở chế độ symlink, nơi toàn bộ thư mục source được liên kết, `target remove` từ chối khi bất kỳ thư mục nào nằm trực tiếp trong source đang trống. Hãy xóa thư mục bạn không còn dùng, hoặc thêm `--force`, lệnh này sẽ sao chép các skill còn lại trở lại.
- Một thư mục chứa bất kỳ file nào, kể cả file ẩn, thì không trống.
- Một thư mục không đọc được, chẳng hạn do quyền truy cập, cũng giữ lại các liên kết, bản sao ở target và siêu dữ liệu cài đặt của nó. Với skill và agent được sao chép, cảnh báo ghi `which cannot be read`. `--force` không gỡ chúng, vì không biết thư mục chứa gì. Hãy làm cho nó đọc được rồi sync lại, hoặc xóa nó nếu bạn không còn dùng.
- Một extra ở chế độ `copy` không bao giờ bị cắt tỉa, nên không có gì thay đổi với nó. Một extra đã làm phẳng được sao chép vì liên kết file không khả dụng chỉ giữ các file của nó khi toàn bộ thư mục source của nó trống.

#### Ghi qua liên kết

Việc ghi vào một skill nằm sau liên kết sẽ rơi vào bản checkout thật: chỉnh sửa nội dung trong dashboard, `skillshare install --into _dev-skills`, và thay thế một skill thông thường bên trong thư mục liên kết đều thay đổi `~/code/dev-skills`. `skillshare uninstall _dev-skills/<child>` di chuyển mục con đó từ bản checkout thật vào trash. `skillshare unlink _dev-skills` chỉ gỡ mục liên kết, không bao giờ gỡ bản checkout thật; trash liệt kê liên kết và `restore` tạo lại nó. `skillshare trash restore _dev-skills/<child>` đưa mục con trở lại bản checkout thật theo cùng chính sách, và một liên kết lồng nhau bên dưới bản checkout dẫn đi nơi khác khiến việc restore thất bại trong khi mục trong trash vẫn được giữ. Các đường dẫn sẽ thoát khỏi bản checkout (`..`, hoặc một liên kết lồng nhau dẫn ra ngoài) vẫn bị từ chối.

Điều này cũng áp dụng khi `SKILL.md` nằm ở thư mục gốc của thư mục liên kết, nơi `uninstall` bị từ chối. Dùng thao tác **Unlink** của dashboard hoặc `skillshare unlink _dev-skills` để gỡ liên kết mà không thay đổi target của nó.

Khi thao tác **Remove the targets limit** của dashboard ghi frontmatter, nó cũng dùng ranh giới này: một liên kết `SKILL.md` lồng nhau bị từ chối mà không thay đổi target của nó, và các skill còn lại vẫn được cập nhật.

Việc thay thế một skill nằm sau một liên kết được đi theo sẽ giữ skill cũ cho tới khi việc thay thế thành công; lỗi sao chép sẽ khôi phục nó. Các liên kết trong nội dung tạm nhập vào được sao chép thành file hoặc thư mục thật, và các liên kết treo bị bỏ qua.

Khi di chuyển một skill vào trash qua các hệ thống file khác nhau, các liên kết file và thư mục lồng nhau được giữ nguyên dạng liên kết với văn bản target gốc; target của chúng không bao giờ bị sao chép hay xóa. Trên Windows, một junction vẫn là junction, nên không cần Developer Mode.

`--group` chấp nhận tên liên kết cho `update` và `check` (`skillshare update --group _dev-skills`). Một nhóm lồng dưới liên kết, chẳng hạn `_dev-skills/sub`, không được `--group` chấp nhận; hãy nêu tên các skill của nó thay thế. `skillshare uninstall --group _dev-skills` bị từ chối vì nó sẽ làm trống bản checkout thật: dùng `skillshare unlink _dev-skills` cho liên kết, hoặc nêu tên các skill cần đưa vào trash.

Trên Unix, việc commit repo source sẽ stage chính mục liên kết, tức văn bản target của nó, thường là một đường dẫn tuyệt đối cục bộ trên máy, chứ không phải các file của bản checkout. Hãy thêm `/_dev-skills` vào `.gitignore` của thư mục skills. `skillshare commit`, `push` và `init` in cảnh báo khi một liên kết sẽ bị stage.

#### Windows

Junction thư mục là cơ chế được dự định. `skillshare link D:\code\dev-skills` tạo một junction, không cần Developer Mode hay quyền nâng cao, và chỉ quay về symlink thư mục khi không tạo được junction. Để tự tạo junction bằng tay thay thế:

```powershell
cmd /c mklink /J "%APPDATA%\skillshare\skills\_dev-skills" "D:\code\dev-skills"
```

Ký tự ổ đĩa phải ổn định. Đã kiểm chứng trên Windows 11 ARM64 với `ai_docs/tests/windows_follow_source_links_runbook.md`.

### `mode`

Chế độ sync mặc định cho mọi target.

```yaml
mode: merge
```

| Giá trị | Hành vi |
|-------|----------|
| `merge` | Mỗi skill được symlink riêng lẻ. Skill cục bộ được giữ lại. **(mặc định)** |
| `copy` | Mỗi skill được sao chép thành file thật. Dành cho AI CLI không đi theo được symlink. |
| `symlink` | Toàn bộ thư mục target là một symlink. |

### `target_naming`

Chiến lược đặt tên target mặc định cho sync merge/copy.

```yaml
target_naming: flat
```

| Giá trị | Hành vi |
|-------|----------|
| `flat` | Skill lồng nhau được làm phẳng bằng dấu phân cách `__` (ví dụ `frontend__dev`). **(mặc định)** |
| `standard` | Dùng trực tiếp trường `name` của SKILL.md (ví dụ `dev`). Tuân theo [đặc tả Agent Skills](https://agentskills.io/specification). |
| `prefixed` | Chỉ chế độ copy. Giống `standard`, nhưng `name:` không cần khớp thư mục, và một skill bên trong tracked repo được đặt tên `<repo>-<name>`, cả thư mục của nó lẫn `name:` trong bản sao (ví dụ `prototype` từ `_mattpocock-skills` → `mattpocock-skills-prototype`). Các skill khác giữ nguyên tên. Xem [Đặt tên target](/docs/understand/sync-modes#target-naming). |

Một target phân giải thành `prefixed` ở chế độ merge hoặc symlink sẽ không qua được kiểm tra hợp lệ và sync sẽ bỏ qua nó, vì một liên kết trỏ tới source, nơi `name:` không được thay đổi.

`include` / `exclude` vẫn khớp tên phẳng (`frontend__dev`) trong mọi cách đặt tên, nên dưới `standard` bộ lọc khác với thư mục mà `sync` tạo ra — xem [include / exclude](#include--exclude-target-filters).

### `targets`

Các thư mục skill của AI CLI cần sync tới.

```yaml
targets:
  <name>:
    path: <path>
    mode: <mode>  # tùy chọn, ghi đè mặc định
    include: [<glob>, ...]  # tùy chọn, chỉ chế độ merge/copy
    exclude: [<glob>, ...]  # tùy chọn, chỉ chế độ merge/copy
```

**Ví dụ:**
```yaml
targets:
  claude:
    path: ~/.claude/skills

  codex:
    path: ~/.codex/skills
    mode: symlink

  custom:
    path: ~/my-app/skills
```

#### Một tài khoản khác của một Agent {#agent-config-dir}

Một target có thể là thư mục cấu hình thứ hai của một Agent tích hợp sẵn: Claude Code khởi động với `CLAUDE_CONFIG_DIR`, Codex với `CODEX_HOME`, OpenCode với `OPENCODE_CONFIG_DIR`, hoặc Pi với `PI_CODING_AGENT_DIR`. Hãy nêu tên Agent và thư mục; các đường dẫn skills và agents đi theo nó.

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work   # skills đi tới ~/.claude-work/skills, agents tới ~/.claude-work/agents
  codex-work:
    agent: codex
    config_dir: ~/.codex-work    # skills đi tới ~/.codex-work/skills
```

Codex cũng đọc `~/.agents/skills` dùng chung, nhưng một tài khoản chỉ sở hữu thư mục của riêng nó, nên các skill của nó đi tới `<config_dir>/skills`. Pi và OMP hoạt động tương tự. Claude, OpenCode và Muse cũng có thư mục agents.

| Trường | Mô tả |
|-------|-------------|
| `agent` | Agent tích hợp sẵn: `claude` (`CLAUDE_CONFIG_DIR`), `codex` (`CODEX_HOME`), `opencode` (`OPENCODE_CONFIG_DIR`), `pi` hoặc `omp` (cả hai dùng `PI_CODING_AGENT_DIR`), `muse` (thư mục Muse đọc dưới dạng `$XDG_CONFIG_HOME/muse`, tức một thư mục tên `muse`, chẳng hạn `~/.muse-work/muse`) |
| `config_dir` | Thư mục cấu hình của tài khoản đó. Đường dẫn tuyệt đối hoặc bắt đầu bằng `~`, không phải thư mục mặc định của Agent, và chỉ được một target sử dụng |
| `cli` | Tùy chọn. Chạy [lệnh plugin](/docs/reference/commands/plugin#accounts) của tài khoản bằng một CLI tương thích thay vì CLI của chính Agent, chẳng hạn `omo` cho Pi. Một tên tìm thấy trên `PATH`, hoặc một đường dẫn tuyệt đối có thể bắt đầu bằng `~`. Một file thực thi duy nhất không kèm đối số; alias shell không được nhìn thấy |
| `data_dir` | Chỉ tài khoản Muse, tùy chọn. Thư mục mà Muse của tài khoản đó đọc dưới dạng `$XDG_DATA_HOME/muse`, nơi nó cài [plugin](/docs/reference/commands/plugin#accounts): một thư mục tên `muse`, chẳng hạn `~/.local/share/muse-work/muse`, không phải `~/.local/share/muse`, và chỉ được một target sử dụng. Không có nó, tài khoản không nhận plugin |

Một CLI tương thích giữ nguyên các lệnh của Agent có thể chạy plugin của tài khoản. Ví dụ, omo được xây trên Pi:

```yaml
targets:
  omo:
    agent: pi
    config_dir: ~/.omo/agent
    cli: omo
```

`cli` chỉ thay đổi chương trình nào cài và gỡ plugin. Skill, agent và máy chủ MCP vẫn được ghi vào `config_dir` như trước.

`mode`, `include`, `exclude` và các cài đặt target khác hoạt động như trên mọi target. Một `skills.path` hoặc `agents.path` bạn tự viết sẽ thắng đường dẫn suy ra. Tên target cũng có thể được dùng làm [MCP target](/docs/reference/commands/mcp#accounts). Với các Agent được những tài nguyên đó hỗ trợ, nó cũng có thể là [plugin target](/docs/reference/commands/plugin#accounts) hoặc [hooks target](/docs/reference/commands/hooks#accounts). Tài khoản OMP hỗ trợ skill, chỉ dẫn, file, MCP và hook mã gốc, và là target plugin khi `config_dir` là thư mục agent của một hồ sơ có tên, `~/.omp/profiles/<name>/agent`. Tab Extensions của chúng kiểm kê các module gốc và chỉ cung cấp [chỉnh sửa lựa chọn](/docs/reference/commands/plugin#omp) khi phiên bản gốc, danh tính file và phạm vi cài đặt được kiểm chứng; đó không phải bộ giám sát trạng thái lúc chạy.

#### File chỉ dẫn {#target-instructions}

skillshare biết file chỉ dẫn (`CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, ...) của
nhiều target tích hợp sẵn. Với bất kỳ công cụ nào khác, `instructions` cho nó biết công cụ
đọc file nào, để dashboard có thể hiển thị và chỉnh sửa file đó và đính kèm
[các file AGENTS.md dùng chung](../../how-to/daily-tasks/sharing-instructions.md). Một giá trị
đặt ở đây thay thế file tích hợp sẵn.

```yaml
targets:
  myagent:
    path: ~/.myagent/skills
    instructions:
      path: ~/.myagent/AGENTS.md
      import: true        # công cụ đi theo các dòng @path
```

| Trường | Mô tả |
|-------|-------------|
| `instructions.path` | File công cụ đọc. Trong cấu hình toàn cục, một đường dẫn tuyệt đối hoặc bắt đầu bằng `~/`. Trong cấu hình dự án, một đường dẫn tương đối so với thư mục gốc dự án, chẳng hạn `.myagent/AGENTS.md`. Nó phải nêu tên một file, không phải thư mục |
| `instructions.import` | `true` khi công cụ đi theo các dòng `@path`. Khi đó nó có thể dùng nhiều file dùng chung cùng lúc, mỗi file được thêm dưới dạng một dòng import. Mặc định `false`: công cụ dùng một file dùng chung, được liên kết thay chỗ file của chính nó |

Dashboard ghi trường này từ hộp thoại **Custom target** khi bạn thêm
target, hoặc sau đó từ tab chỉ dẫn của target. Nó từ chối thay đổi hoặc gỡ
trường này trong khi target đang dùng file dùng chung. Việc gỡ nó không xóa
file.

#### Các file khác {#target-files}

Bên cạnh file chỉ dẫn, một công cụ có thể đọc các file thuần khác, chẳng hạn `APPEND_SYSTEM.md` của Pi. Dashboard hiển thị mỗi file dưới dạng một tab trên trang của target.
skillshare thêm `APPEND_SYSTEM.md` cho `pi` và `omp`; `files` liệt kê những file bạn thêm.

```yaml
targets:
  pi:
    files:
      - SYSTEM.md
      - prompts/review.md
```

Mỗi mục tương đối so với thư mục của công cụ: `~/.pi/agent` (hoặc thư mục mà `PI_CODING_AGENT_DIR` chỉ định) cho pi trong cấu hình
toàn cục, `.pi` trong một dự án. Các mục có thể nêu tên một thư mục con, nhưng không thể rời khỏi thư mục đó:
đường dẫn tuyệt đối, `..`, và các thư mục liên kết ra ngoài đều bị từ chối. Thư mục đó là
thư mục cấu hình của chính công cụ, chẳng hạn `~/.codex` cho codex hoặc
[`config_dir`](#agent-config-dir) của một tài khoản; khi skillshare không biết thư mục nào, đó là thư mục nằm trên
thư mục skills. Một target mà thư mục của nó sẽ là thư mục home của bạn hoặc thư mục gốc
dự án thì không có nút **+**.

Dashboard ghi trường này khi bạn thêm hoặc gỡ một tab. Việc gỡ một tab không xóa
file.

#### Tắt skill {#skills-enabled}

`skills.enabled: false` ngừng sync skill tới một target trong khi skillshare vẫn tiếp tục quản lý agent, máy chủ MCP và chỉ dẫn của nó. Dùng nó cho một công cụ đã đọc thư mục skills của một target khác, để nó không tìm thấy mỗi skill hai lần.

```yaml
targets:
  pi:
    skills:
      path: ~/.pi/agent/skills
      enabled: false
```

Đường dẫn, chế độ và bộ lọc vẫn ở trong cấu hình cho khi bạn bật lại skill. Đặt nó bằng `skillshare target <name> --skills=false`, lệnh này cũng gỡ các liên kết của thư mục vào source, hoặc thêm target với `--no-skills`. Xem [Bật hoặc tắt skill](/docs/reference/commands/target#skills-off).

#### Giới hạn liệt kê skill {#skills-listing-budget}

Một số Agent chỉ hiển thị cho mô hình tên và mô tả các skill của chúng tới một giới hạn riêng, và ẩn phần còn lại mà không cho bạn biết. `sync` và `analyze` so sánh danh sách của từng target với giới hạn đó (xem [sync — Giới hạn liệt kê skill](/docs/reference/commands/sync#skill-listing-limits)). `skills.listing_budget` nâng giới hạn ở nơi Agent có cài đặt cho nó, và `sync` ghi giá trị vào cấu hình của chính Agent:

```yaml
targets:
  claude:
    skills:
      listing_budget: 0.02   # 2% cửa sổ ngữ cảnh
  codex:
    skills:
      listing_budget: 8000   # token
```

| Agent | Giới hạn mặc định | Đơn vị của `listing_budget` | Ghi vào |
|-------|---------------|--------------------------|------------|
| `claude` | 1% cửa sổ ngữ cảnh (30.000 ký tự ở 1M, 6.000 ở 200K), `description` và `when_to_use` của mỗi skill bị cắt ở tổng 1.536 ký tự (`skillListingMaxDescChars`); skill có `disable-model-invocation: true` không được liệt kê | Tỉ lệ của cửa sổ, tối đa `1` | `skillListingBudgetFraction` trong `settings.json` |
| `codex` | 2% cửa sổ ngữ cảnh (5.440 token ở 272K, 10.000 ở 500K) | Token, số nguyên tối đa `10000` | `skills.max_context_tokens` trong `config.toml` |
| `universal` | Của Codex, vì Codex đọc `~/.agents/skills` như thư mục của chính nó | Token, như cho `codex` | `skills.max_context_tokens` của Codex |
| `copilot` | 15.000 ký tự trong VS Code, vốn đọc cùng thư mục (Copilot CLI không ghi tài liệu về giới hạn nào); skill có `disable-model-invocation: true` không được liệt kê | Ký tự, chỉ để so sánh | Không ghi gì |
| `qwen` | 8.000 ký tự | Ký tự, chỉ để so sánh | Không ghi gì |
| `antigravity` | 20.000 token, dùng chung với công cụ MCP, subagent và workflow (công cụ MCP đã đếm được cộng vào) | Token, chỉ để so sánh | Không ghi gì |

- File nằm trong thư mục cấu hình của Agent: `~/.claude` và `~/.codex`, hoặc thư mục mà `CLAUDE_CONFIG_DIR` hay `CODEX_HOME` trỏ tới. Một target của [một tài khoản khác](#agent-config-dir) ghi vào `config_dir` của chính nó, và khi biến trỏ tới thư mục của một tài khoản, target thông thường giữ thư mục mặc định. Khi `sync` chạy cả có và không có biến, như từ một shell đặt biến đó và từ dashboard, khóa được ghi vào từng thư mục, và cả hai đi theo `listing_budget` cho tới khi nó bị gỡ; một thư mục mà khóa của nó đã bị xóa sẽ được để yên.
- Việc so sánh dùng giá trị Agent áp dụng: `listing_budget` khi nó được đặt, nếu không thì giá trị đã có trong file của Agent, nếu không nữa thì mặc định. `listing_budget` của một target toàn cục nhường cho một giá trị đặt ngoài skillshare, giá trị mà `sync` để nguyên tại chỗ, và Agent cũng giữ giá trị của chính nó khi `listing_budget` không hợp lệ hoặc hai target, chẳng hạn codex và universal, đặt các giá trị khác nhau cho cùng một khóa. Một `sync` toàn cục so sánh sau khi nó ghi khóa, và `--dry-run` so sánh với giá trị nó sẽ ghi. Các file cài đặt bên trong một dự án, chẳng hạn `.claude/settings.json`, không được đọc. Tỉ lệ của cửa sổ được so sánh ở 1M cho Claude Code và 272K cho Codex. Với Claude Code, skillshare chỉ đếm `description`, ở mức trần mặc định.
- Một `sync` toàn cục, từ CLI hoặc dashboard, ghi khóa. Một target dự án chỉ so sánh và không bao giờ thay đổi cấu hình toàn người dùng của Agent.
- `sync` chỉ ghi một khóa do chính nó đặt. Nó giữ phần còn lại của file, kể cả comment, và ghi lại những gì nó đã ghi trong `listing/state.json` dưới thư mục trạng thái. Một giá trị người khác đặt hoặc thay đổi sẽ được báo và để nguyên tại chỗ.
- Trước mỗi lần ghi, `sync` giữ giá trị nó thay thế trong `listing/backups/` (20 bản mới nhất cho mỗi file) và một nhật ký `listing/pending.json` cho tới khi lần ghi được ghi lại, để lần `sync` tiếp theo hoàn tất một lần ghi bị gián đoạn. Một `sync` thứ hai bắt đầu trong khi một `sync` đang ghi các khóa này sẽ dừng với lỗi, và một khóa bị thay đổi trong khi `sync` chạy sẽ được để nguyên tại chỗ và làm lượt chạy thất bại, để có thể chạy `sync` lại.
- Khi bạn gỡ `listing_budget`, lần `sync` tiếp theo gỡ khóa khỏi mọi thư mục nó đã được ghi vào, trừ khi nó đã bị thay đổi kể từ đó. Một bảng `[skills]` mà `sync` đã thêm vào `config.toml` sẽ đi cùng nó khi bảng trống.
- `sync --dry-run` hiển thị thay đổi mà không ghi nó. Một khóa không đọc hoặc ghi được sẽ làm sync thất bại.
- Trên một target mà Agent của nó không có giới hạn đã biết, `listing_budget` bị bỏ qua kèm cảnh báo, và target sync như thường.

### `include` / `exclude` (bộ lọc target) {#include--exclude-target-filters}

Dùng bộ lọc riêng cho từng target để kiểm soát skill nào được sync trong **chế độ merge và copy**.

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*]
  claude:
    path: ~/.claude/skills
    exclude: [codex-*]
```

Rules:
- Việc khớp được thực hiện với tên phẳng của target (ví dụ `team__frontend__ui`)
- Một mẫu `include` không khớp skill nào sẽ được báo, vì một target như vậy không sync gì và loại bỏ những gì một mẫu trước đó đã liên kết. Bộ lọc vẫn dùng tên phẳng ngay cả khi `target_naming: standard` hiển thị tên `SKILL.md` trần trong target
- Một `exclude` gỡ mọi skill mà `include` chọn, chẳng hạn `include: [tdd]` với `exclude: ["t*"]`, cũng được báo, vì target không nhận skill nào. Bộ lọc agent nhận cả hai cảnh báo, và `doctor` báo tất cả chúng
- Một danh sách `include` kèm mẫu `exclude` chỉ gồm `*`, chẳng hạn `exclude: ["*"]`, là cấu hình không hợp lệ, vì không gì có thể sync được: `sync` bỏ qua target đó và báo lỗi, `status` và `doctor` hiển thị nó, và các lệnh `target` và `project`, TUI danh sách target và dashboard từ chối lưu nó. `exclude: ["*"]` không kèm `include` vẫn được phép
- `include` được áp dụng trước
- `exclude` được áp dụng sau include
- Cú pháp mẫu dùng Go `filepath.Match` (`*`, `?`, `[...]`)
- Ở chế độ `symlink`, include/exclude bị bỏ qua
- Nếu một liên kết source đã được sync trước đó trở nên bị loại trừ, `sync` gỡ mục target đó
- Các thư mục cục bộ không phải symlink đã tồn tại sẵn trong target được giữ lại

#### Bảng tra cứu nhanh mẫu

| Mẫu | Khớp | Cách dùng điển hình |
|---------|---------|-------------|
| `codex-*` | `codex-agent`, `codex-rag` | Nhóm theo tiền tố |
| `team__*` | `team__frontend__ui` | Không gian tên repo/nhóm |
| `*-experimental` | `rag-experimental` | Dọn dẹp theo hậu tố |
| `core-?` | `core-a`, `core-1` | Biến thể một ký tự |
| `[ab]-tool` | `a-tool`, `b-tool` | Tập hợp rõ ràng nhỏ |

#### Kịch bản A: chỉ include

Dùng `include` khi một target chỉ nên nhận một tập con tập trung.

```yaml
targets:
  codex:
    path: ~/.codex/skills
    include: [codex-*, shared-*]
```

Trường hợp sử dụng:
- Giữ Codex chỉ tập trung vào quy trình lập trình
- Tránh gửi skill chỉ dành cho viết lách/nghiên cứu tới target này

#### Kịch bản B: chỉ exclude

Dùng `exclude` khi một target nên nhận gần như mọi thứ trừ một tập con đã biết.

```yaml
targets:
  claude:
    path: ~/.claude/skills
    exclude: [*-experimental, codex-*]
```

Trường hợp sử dụng:
- Giữ một target chính rộng rãi
- Ẩn skill không ổn định hoặc dành riêng cho target

#### Kịch bản C: include + exclude

Dùng cả hai khi bạn muốn một include rộng, rồi khoét ra các ngoại lệ.

```yaml
targets:
  cursor:
    path: ~/.cursor/skills
    include: [core-*, team__*]
    exclude: [*-deprecated, team__legacy__*]
```

Thứ tự đánh giá:
1. Chỉ giữ các tên khớp `include`
2. Gỡ các tên khớp `exclude`

Với các skill trong source:
- `core-auth`
- `core-deprecated`
- `team__frontend__ui`
- `team__legacy__docs`
- `misc-tool`

Kết quả cho `cursor`:
- Được sync: `core-auth`, `team__frontend__ui`
- Không được sync: `core-deprecated`, `team__legacy__docs`, `misc-tool`

#### Quản lý bộ lọc qua CLI

Thay vì chỉnh sửa YAML thủ công, hãy dùng lệnh `target`:

```bash
# Skill
skillshare target claude --add-include "team-*"
skillshare target claude --add-exclude "_legacy*"
skillshare target claude --remove-include "team-*"

# Agent (chỉ cho target có đường dẫn agents)
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare target claude --remove-agent-include "team-*"

skillshare sync  # Áp dụng thay đổi
```

Các mẫu trùng lặp bị bỏ qua lặng lẽ. Mẫu glob không hợp lệ trả về lỗi. Bộ lọc agent dùng cùng cú pháp glob như bộ lọc skill, nhưng chỉ hoạt động ở chế độ `merge` và `copy`. Ở chế độ `symlink`, bộ lọc agent bị bỏ qua vì toàn bộ thư mục agents được liên kết thành một đơn vị.

Xem [lệnh target](/docs/reference/commands/target#target-filters-includeexclude) để biết tài liệu tham chiếu đầy đủ.

#### Target ở cấp skill {#skill-level-targets}

Skill có thể khai báo target nào chúng tương thích bằng `metadata.targets` trong SKILL.md. Một trường `targets` ở cấp cao nhất vẫn được hỗ trợ làm phương án dự phòng cho skill cũ hơn, nhưng `metadata.targets` được ưu tiên khi cả hai cùng có mặt:

```yaml
---
name: claude-prompts
metadata:
  targets: [claude]
---
```

Đây là **lớp thứ hai** của việc lọc, hoạt động song song với include/exclude ở cấp cấu hình:

```
Skills trong source
  │
  ├─ Include/exclude trong cấu hình    ← theo từng target, do người dùng đặt
  │
  └─ Trường targets của skill       ← theo từng skill, do tác giả đặt
      │
      ▼
  Skill được sync tới target
```

**Thứ tự đánh giá:**
1. `include` — chỉ giữ các tên khớp
2. `exclude` — gỡ các tên khớp
3. Trường `targets` — gỡ các skill mà danh sách targets của chúng không bao gồm target này

Cả hai lớp phải đạt (quan hệ AND). Bộ lọc cấu hình luôn được ưu tiên — ngay cả khi một skill khai báo `targets: [claude]`, một `exclude: [claude-*]` trong cấu hình vẫn sẽ loại trừ nó.

**Khớp xuyên chế độ:** `targets: [claude]` khớp cả target toàn cục `claude` lẫn target dự án `claude`, vì chúng cùng chỉ một AI CLI. Một công cụ khác chỉ khớp khi cả hai có cùng thư mục skills mặc định trong chế độ đang sync: `targets: [cursor]` cũng khớp `codex` trong một dự án, nơi cả hai dùng `.agents/skills`, nhưng không khớp ở phạm vi toàn cục. Xem [các target được hỗ trợ](/docs/reference/targets/supported-targets).

:::tip Mẹo
Dùng bộ lọc cấu hình (`include`/`exclude`) khi **người dùng** muốn kiểm soát cái gì đi đâu. Dùng `targets` ở cấp skill khi **tác giả** biết skill chỉ hoạt động với các AI CLI cụ thể.
:::

#### Các mục target hiện có khi bộ lọc thay đổi

Khi bạn thêm hoặc thay đổi bộ lọc, rồi chạy `skillshare sync`:

| Mục hiện có trong target | Điều gì xảy ra |
|-------------------------|--------------|
| Liên kết skillshare đã tạo cho một skill trong source nay bị lọc ra | Bị gỡ (hủy liên kết) |
| Bản sao được quản lý (chế độ copy) nay bị lọc ra | Bị gỡ |
| Symlink/junction trực tiếp vào source mà skillshare chưa từng theo dõi | Được giữ lại (tính là cục bộ) |
| Thư mục cục bộ không phải symlink được tạo trong target | Được giữ lại |
| Nội dung cục bộ không liên quan | Được giữ lại |

### `skills` {#skills}

Theo dõi các skill đã cài từ xa. Được tự động quản lý bởi `skillshare install` và `skillshare uninstall`.

```yaml
skills:
  - name: pdf
    source: anthropics/skills/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true
```

| Trường | Bắt buộc | Mô tả |
|-------|----------|-------------|
| `name` | Có | Tên thư mục skill |
| `source` | Có | URL GitHub hoặc đường dẫn cục bộ |
| `tracked` | Không | `true` nếu cài bằng `--track` (mặc định: `false`) |

Khi bạn chạy `skillshare install` không kèm đối số, mọi skill đã liệt kê chưa có mặt sẽ được cài. Điều này biến `config.yaml` thành một bản kê khai skill di động — sao chép nó sang máy khác và chạy `skillshare install && skillshare sync`.

Danh sách `skills:` được tự động cập nhật sau mỗi thao tác `install` và `uninstall`. Bạn không cần chỉnh sửa nó thủ công.

:::note Đã chuyển sang .metadata.json
Kể từ v0.16.2, các mục skill đã cài chuyển từ `config.yaml` sang một file riêng. Trong phiên bản hiện tại, mọi siêu dữ liệu cài đặt được lưu trong một `.metadata.json` tập trung bên trong thư mục `skills/`. Việc chuyển đổi từ các định dạng cũ hơn (`registry.yaml`, `.skillshare-meta.json` theo từng skill) diễn ra tự động ở lần chạy đầu tiên.
:::

### `sources.agents` {#agents-source}

Để đổi thư mục mặc định `~/.config/skillshare/agents/`, hãy sửa `sources.agents` trong `config.yaml` toàn cục. Giá trị này được ưu tiên hơn `agents_source`. Dự án mặc định dùng `.skillshare/agents/`. Bạn có thể đổi bằng `sources.agents` trong `.skillshare/config.yaml`.

Từ v0.19.16, mỗi nguồn được xét riêng trong cấu hình toàn cục. Giá trị khác rỗng bên trái được ưu tiên. Nếu thiếu hoặc để trống, khóa cũ bên phải vẫn có hiệu lực. Bạn không cần chuyển đổi cấu hình hiện có.

| Ưu tiên | Khóa cũ |
|---|---|
| `sources.skills` | `source` |
| `sources.agents` | `agents_source` |
| `sources.extras` | `extras_source` |

Ví dụ, để chuyển `agents_source: ~/my-agents`, hãy giữ các mục khác trong khối `sources` do `skillshare init` tạo, sửa `agents` như bên dưới và xóa `agents_source` ở cấp cao nhất. Khi cả hai có giá trị, `skillshare doctor` cảnh báo rằng khóa cũ bị bỏ qua.

```yaml
sources:
  skills: ~/.config/skillshare/skills
  agents: ~/my-agents
```

Xem [Agent](/docs/understand/agents) để biết chi tiết về định dạng file agent, hành vi sync và các target được hỗ trợ.

### `projects` {#projects}

Các thư mục dự án nhận skill và agent từ cấu hình toàn cục này. Các thư mục không cần `.skillshare/` của riêng chúng, và một lần `skillshare sync` từ bất cứ đâu sẽ ghi tất cả chúng.

`skillshare project add` và **Thêm dự án** của dashboard lưu các dự án mới ở đây, nên mọi máy dùng cấu hình này đều nhận được chúng. Thay vào đó, một dự án có thể được giữ chỉ trên máy này, ngoài file này: truyền `project add --machine-local`, chọn **Chỉ máy này** dưới **Lưu vào** trong hộp thoại **Thêm dự án** của dashboard, hoặc đặt [`projects_storage`](#projects-storage). Việc chỉnh sửa và gỡ bỏ ở lại nơi dự án được lưu. Một dự án chỉ trên máy thay thế toàn bộ mục ở đây tại cùng thư mục gốc đã chuẩn hóa, và các tên tại các thư mục gốc khác nhau phải duy nhất. `project list/show` bao gồm `origin` và `originPath`. Xem [nơi dự án được lưu](/docs/reference/commands/project#local-registrations).

Dùng nó khi các dự án nên nhận các skill khác nhau. Các target toàn cục đã tới mọi dự án với cùng một tập hợp, và [chế độ dự án](/docs/understand/project-skills) giữ thiết lập trong repo của dự án cho đồng đội. [Nhiều dự án, một cấu hình](/docs/how-to/recipes/many-projects-one-config#scenario) so sánh cả ba cách.

```yaml
projects:
  <folder>:                  # tuyệt đối, hoặc bắt đầu bằng ~
    name: <name>             # tùy chọn, mặc định là tên thư mục
    targets: [<target>, ...] # các công cụ dùng trong dự án này
    skills:                  # có mặt = sync skill; trống = tất cả
      mode: <mode>
      target_naming: <flat|standard|prefixed>
      include: [<glob>, ...]
      exclude: [<glob>, ...]
    agents:                  # có mặt = sync agent; trống = tất cả
      mode: <mode>
      include: [<glob>, ...]
      exclude: [<glob>, ...]
    git_exclude: <bool>      # tùy chọn, mặc định theo projects_git_exclude
    extras:                  # tùy chọn, extras thuộc về dự án này
      - name: <name>
        file: <file>         # tùy chọn, như ở extra cấp cao nhất
        source: <dir>        # tùy chọn, mặc định projects/<name> dưới source extras
        targets:             # tùy chọn, mặc định là thư mục
          - path: <dir>      # tương đối so với thư mục, hoặc tuyệt đối
```

**Ví dụ:**
```yaml
projects:
  ~/work/shop-web:
    targets: [claude, cursor, codex]
    skills:
      mode: copy
      include: ["frontend-*"]
    agents: {}
  ~/work/api-server:
    targets: [claude]
    skills: {}
    extras:
      - name: instructions
        file: AGENTS.md      # từ extras/projects/api-server/AGENTS.md
```

Mỗi mục trong `targets` là tên một [target được hỗ trợ](./supported-targets.md). Skillshare ghi vào các đường dẫn dự án của công cụ đó bên trong thư mục, ví dụ `.claude/skills` và `.claude/agents` cho `claude`. Không có `path` nào cần đặt.

- **Thư mục dùng chung được ghi một lần.** Nhiều công cụ đọc cùng một thư mục dự án (`cursor` và `codex` đều đọc `.agents/skills`). Chúng trở thành một target sync.
- **Tên trong đầu ra.** `sync`, `status`, `diff`, `doctor` và `backup` hiển thị các target của một dự án dưới dạng `<name>@<target>`, ví dụ `shop-web@claude`. `name` không thể chứa `@`, `/` hoặc `\`, và hai dự án không thể dùng chung một tên.
- **Agent** chỉ được ghi cho các công cụ có thư mục agents của dự án. Nếu cả `cursor` và `muse` đều được liệt kê, chỉ thư mục agents của công cụ đầu tiên được ghi. Một dự án có `agents` mà không có `skills` chỉ sync agent.
- **Một thư mục bị thiếu sẽ bị bỏ qua.** Sync skill toàn cục báo một cảnh báo kèm số lượng thư mục dự án bị thiếu và không bao giờ tạo lại một dự án bạn đã di chuyển hoặc xóa. Chạy `skillshare project list` để xem danh sách đầy đủ, hoặc `skillshare project list --json` để đọc trường `missing` của từng mục.
- **`target` và `collect` để yên các dự án.** `skillshare target` chỉ liệt kê và chỉnh sửa phần `targets`, và `collect` không kéo các skill riêng của một dự án vào source. Dùng [`skillshare project`](/docs/reference/commands/project) để thêm, chỉnh sửa, sync hoặc gỡ dự án, hoặc dùng trang **Dự án** của dashboard.
- Các skill có trường frontmatter `targets` được khớp với công cụ, nên `targets: [claude]` tới được `shop-web@claude`.
- **`git_exclude: true`** liệt kê những gì sync đưa vào thư mục trong `.git/info/exclude` của bản checkout, để nó nằm ngoài `git status` trên máy này. `false` tắt nó cho một dự án khi [`projects_git_exclude`](#projects-git-exclude) đang bật. Xem [giữ các file đã sync ngoài git status](/docs/reference/commands/project#git-exclude).
- **`extras`** là [extras](#extras) thuộc về dự án, với cùng các trường như một extra cấp cao nhất. `source` mặc định là `projects/<name>` dưới source extras, và một `source` tương đối phân giải theo source extras. `targets` mặc định là thư mục, và một `path` tương đối phân giải theo nó và không thể rời khỏi nó. Một extra thư mục không thể dùng chế độ `symlink` trên chính thư mục, vì điều đó sẽ thay thế thư mục bằng một liên kết. Chúng sync cùng các extras khác (`sync --all`, `sync extras`) và cùng dự án (`project sync`, `--sync`) dưới dạng `<name>@<extra>`, ví dụ `api-server@instructions`, và một dự án chỉ khai báo extras cũng nhận được chúng. Một thư mục bị thiếu không nhận gì. Việc đổi tên dự án ghi `source: projects/<old name>` lên mỗi extra không có `source`, để nó giữ thư mục của mình. Một dự án sau đó được đặt tên cũ sẽ mặc định tới cùng thư mục, nên hãy đặt `source` trên một trong hai để giữ chúng tách biệt. Chúng di chuyển cùng dự án tới registry của máy này và quay lại (`project localize`, `project share`), `project show` liệt kê chúng, và `project remove` đưa chúng ra khỏi thư mục. Một extra thư mục cấp cao nhất mà thư mục source của nó chứa source của một extra dự án sẽ sync cả các file của dự án đó, nên sync từ chối nó; một extra cấp cao nhất tên `projects` làm điều này trừ khi một trong hai đặt `source`. `skillshare extras` chỉnh sửa chúng theo tên `<project>@<extra>`, và dashboard trong tab **Extras** của dự án, với các đường dẫn target tương đối so với thư mục dự án; xem [Extras của một dự án](/docs/reference/commands/extras#project-extras).

Các máy chủ MCP cho cùng các thư mục được liệt kê dưới [`mcp.projects`](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config), khóa theo cùng thư mục. Một máy chủ đặt `global: false` chỉ tải trong các thư mục liệt kê nó dưới `use`; xem [Chia sẻ một máy chủ với các dự án đã chọn](/docs/reference/commands/mcp#share-a-server-with-chosen-projects). Để thiết lập từng bước, xem [Nhiều dự án, một cấu hình](/docs/how-to/recipes/many-projects-one-config).

### `projects_storage` {#projects-storage}

Nơi một dự án mới được lưu.

| Giá trị | Hiệu quả |
|-------|--------|
| `shared` (mặc định) | Dưới `projects` trong file này. Mọi máy dùng cấu hình này đều nhận dự án. |
| `machine-local` | Trong registry dự án của máy này, ngoài thư mục cấu hình. Các máy khác không thấy nó. |

```yaml
projects_storage: machine-local
```

Dùng `machine-local` khi các thư mục bạn thêm hiếm khi tồn tại trên các máy khác của bạn. `skillshare project add --shared` hoặc `--machine-local` ghi đè cài đặt cho một dự án, và hộp thoại **Thêm dự án** của dashboard bắt đầu từ nó. Các dự án hiện có ở nguyên nơi chúng đang ở; di chuyển một dự án bằng `skillshare project share` hoặc `skillshare project localize`. Xem [nơi dự án được lưu](/docs/reference/commands/project#local-registrations).

### `projects_git_exclude` {#projects-git-exclude}

Mặc định cho `git_exclude` của từng dự án. Khi `true`, sync liệt kê những gì nó đưa vào mỗi bản checkout dự án trong `.git/info/exclude` của bản checkout đó. Mặc định `false`.

```yaml
projects_git_exclude: true
```

`git_exclude` riêng của một dự án, hoặc `skillshare project edit --git-exclude` / `--no-git-exclude`, ghi đè nó. Xem [giữ các file đã sync ngoài git status](/docs/reference/commands/project#git-exclude).

### `extras` {#extras}

Các tài nguyên không phải skill (rules, lệnh, prompt, v.v.) cần sync tới các thư mục tùy ý.

```yaml
extras_source: ~/my-extras            # tùy chọn source mặc định toàn cục
extras:
  - name: rules
    source: ~/company-shared/rules    # tùy chọn ghi đè riêng cho từng extra
    targets:
      - path: ~/.claude/rules
      - path: ~/.cursor/rules
        mode: copy
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true                 # sync file thư mục con dạng phẳng
  - name: commands
    targets:
      - path: ~/.claude/commands
```

| Trường | Bắt buộc | Mô tả |
|-------|----------|-------------|
| `name` | Có | Định danh extra |
| `source` | Không | Thư mục source tùy chỉnh cho extra này (ghi đè `extras_source` và mặc định) |
| `file` | Không | Chỉ sync file này từ thư mục source: một tên file đơn giản như `system.md` hoặc `AGENTS.md`. Xem [extras một file](../commands/extras.md#single-file-extras) |
| `targets` | Có | Danh sách đường dẫn target |
| `targets[].path` | Có | Thư mục đích đến |
| `targets[].mode` | Không | `merge` (mặc định), `copy`, hoặc `symlink`; `import`, `prepend` và `append` chỉ cho extras một file |
| `targets[].as` | Không | Tên file trong target cho một extra một file (mặc định: tên `file`) |
| `targets[].flatten` | Không | Khi `true`, sync các file thư mục con trực tiếp vào thư mục gốc target (không thể dùng với `symlink` hoặc `file`) |
| `targets[].include` | Không | Chỉ sync các file trong source khớp các mẫu kiểu `.gitignore` này (không thể dùng với `symlink` hoặc `file`). Xem [chọn file](../commands/extras.md#choosing-files) |
| `targets[].exclude` | Không | Bỏ qua các file trong source khớp các mẫu này; áp dụng sau `include` (không thể dùng với `symlink` hoặc `file`) |

`extras_source` được tự động điền đường dẫn mặc định (`~/.config/skillshare/extras/`) khi `skillshare init` hoặc lần `extras init` đầu tiên. Ghi đè nó để dùng một vị trí tùy chỉnh cho mọi extras.

**Phân giải source** (ưu tiên ba cấp):
1. `source` riêng cho từng extra → đường dẫn chính xác (ví dụ `~/company-shared/rules`)
2. `extras_source` → `<extras_source>/<name>/` (ví dụ `~/my-extras/rules/`)
3. Mặc định → `~/.config/skillshare/extras/<name>/`

**Chế độ sync:**
- `merge` (mặc định) — symlink theo từng file
- `copy` — copy theo từng file
- `symlink` — symlink toàn bộ thư mục

Chạy `skillshare sync extras` để sync, hoặc `skillshare sync --all` để sync skill + extras cùng nhau.

:::info Cả hai chế độ đều được hỗ trợ
Extras hoạt động ở cả chế độ toàn cục và dự án. Ở chế độ dự án, source là `.skillshare/extras/<name>/`.
:::

Xem [sync extras](/docs/reference/commands/sync#sync-extras) để biết chi tiết cách dùng.

### `bundles` {#bundles}

Các Agent Plugin được giải nén thành skill và máy chủ MCP độc lập. Được ghi bởi [`plugin unpack`](../commands/plugin.md#unpack) và trang Plugins của dashboard; `plugin update` và `plugin check` đọc nó. Cấu hình dự án có cùng khóa, với các skill đi tới source skills của dự án.

```yaml
bundles:
  - name: review-kit
    source: https://github.com/owner/review-kit.git
    source_ref: v2
    plugin: review-kit
    into: review-kit
    skills:
      include: [review, lint]
    mcp:
      exclude: []
      targets: [claude, cursor]
```

| Trường | Bắt buộc | Mô tả |
|-------|----------|-------------|
| `source` | Có | Thư mục, `owner/repo` hoặc URL Git HTTPS mà plugin được đọc từ đó |
| `name` | Không | Tên của plugin đã giải nén (mặc định: `plugin`); bắt đầu bằng chữ cái hoặc chữ số, sau đó là chữ cái, chữ số, `.`, `_` hoặc `-`; duy nhất trong file |
| `source_ref` | Không | Nhánh, thẻ hoặc commit Git cần theo dõi |
| `plugin` | Không | Plugin nào cần giải nén khi source chứa nhiều plugin |
| `into` | Không | Thư mục con tương đối của source skills nhận các skill |
| `skills` | Không | Danh sách `include` hoặc `exclude` các tên skill (không cả hai). `exclude: []` chọn mọi skill, kể cả những skill được thêm sau. Bỏ qua `skills` để không giải nén skill nào |
| `mcp` | Không | Danh sách `include` hoặc `exclude` các tên máy chủ (không cả hai), cộng `targets`, các Agent mà máy chủ được ghi tới. Không có `targets`, các máy chủ đi theo mặc định MCP; `targets: []` ghi chúng tới không Agent nào. Bỏ qua `mcp` để không giải nén máy chủ nào |

Những gì mỗi bundle đã ghi (quyền sở hữu, commit, hash) được giữ trong trạng thái cục bộ trên máy, không phải trong file này. Hãy chỉnh sửa file bằng `plugin unpack` thay vì bằng tay; một mục không hợp lệ khiến `plugin check` và `plugin update` thất bại, và `plugin list` cảnh báo, nêu tên nó.

### `ignore`

Khi tìm kỹ năng, Skillshare bỏ qua `node_modules` bên trong mỗi kỹ năng ngay cả khi bạn chưa đặt `ignore`. Tệp `SKILL.md` của gói phụ thuộc sẽ không trở thành một kỹ năng riêng. Giữ `**/node_modules/**` trong `ignore` để loại các tệp phụ thuộc khỏi bản sao. Liên kết vẫn cho phép đọc tệp gốc nên `audit` vẫn kiểm tra các tệp này. Khi đích symlink liên kết toàn bộ thư mục nguồn, `analyze` và bản tóm tắt sync tính cả các kỹ năng lồng nhau này nhưng không cài riêng chúng.

Các mẫu glob cho file cần bỏ qua khi sync. `diff` cũng bỏ các file tương tự ra khi so sánh một target ở chế độ copy.

```yaml
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
```

**Mẫu mặc định:**
- `.DS_Store`
- `.git/`
- `__pycache__/`

Một mẫu `!` phía sau đưa một đường dẫn trở lại, ngay cả một file bên trong một thư mục bị bỏ qua: với `docs/` và `!docs/keep.md`, chỉ `docs/keep.md` được sao chép từ `docs/`. Một phủ định không được neo, chẳng hạn `!*.md`, đưa các file khớp bên trong mọi thư mục bị bỏ qua trở lại, nên sync cũng duyệt những thư mục đó.

### `gitlab_hosts`

Tên máy chủ của các phiên bản GitLab tự quản lý dùng nhóm con lồng nhau. Các máy chủ chứa `gitlab` hoặc `jihulab` trong tên được tự động phát hiện — trường này chỉ cần cho các tên miền tùy chỉnh khác.

```yaml
gitlab_hosts:
  - git.company.com
  - code.internal.io
```

Khi một tên máy chủ được liệt kê ở đây, `skillshare install` coi toàn bộ đường dẫn URL là repo (hỗ trợ nhóm con lồng nhau tối đa 20 cấp), thay vì giả định cách chia hai đoạn `owner/repo` tiêu chuẩn.

**Không có `gitlab_hosts`:**
```bash
# git.company.com/team/frontend/ui → clone "team/frontend", thư mục con "ui"
skillshare install git.company.com/team/frontend/ui
```

**Với `gitlab_hosts: [git.company.com]`:**
```bash
# git.company.com/team/frontend/ui → clone "team/frontend/ui" (toàn bộ đường dẫn)
skillshare install git.company.com/team/frontend/ui
```

**Cách xử lý thay thế không cần cấu hình:** thêm `.git` để đánh dấu cuối đường dẫn repo:
```bash
skillshare install git.company.com/team/frontend/ui.git
```

Các mục phải là tên máy chủ trần (không scheme, đường dẫn hay cổng). Chúng được chuẩn hóa thành chữ thường.

#### Biến môi trường

Cho các pipeline CI/CD không có file cấu hình, dùng `SKILLSHARE_GITLAB_HOSTS` (phân tách bằng dấu phẩy):

```bash
SKILLSHARE_GITLAB_HOSTS=git.company.com,code.internal.io skillshare install git.company.com/team/frontend/ui
```

Khi cả file cấu hình và biến môi trường đều được đặt, các giá trị của chúng được **hợp nhất** (loại bỏ trùng lặp). Các mục không hợp lệ trong biến môi trường bị bỏ qua lặng lẽ.

### `azure_hosts`

Tên máy chủ của các phiên bản Azure DevOps Server tự lưu trữ. Các mẫu tích hợp sẵn cho `dev.azure.com` và `*.visualstudio.com` luôn hoạt động — trường này chỉ cần cho Azure DevOps Server tại chỗ với tên miền tùy chỉnh.

```yaml
azure_hosts:
  - azuredevops.mycompany.com
```

Khi một tên máy chủ được liệt kê ở đây, các URL chứa `/_git/` được định tuyến qua logic phân tích Azure DevOps, logic này trích xuất đúng tổ chức, dự án và repo mà không thêm `.git` vào URL clone.

**Không có `azure_hosts`:**

```bash
# Rơi xuống phân tích HTTPS chung — URL clone trở thành
# https://azuredevops.mycompany.com/Org/Project.git (SAI)
skillshare install https://azuredevops.mycompany.com/Org/Project/_git/Repo
```

**Với `azure_hosts: [azuredevops.mycompany.com]`:**

```bash
# Được phân tích đúng — URL clone là
# https://azuredevops.mycompany.com/Org/Project/_git/Repo
skillshare install https://azuredevops.mycompany.com/Org/Project/_git/Repo
```

Các mục phải là tên máy chủ trần (không scheme, đường dẫn hay cổng). Chúng được chuẩn hóa thành chữ thường.

#### Biến môi trường

Cho các pipeline CI/CD, dùng `SKILLSHARE_AZURE_HOSTS` (phân tách bằng dấu phẩy):

```bash
SKILLSHARE_AZURE_HOSTS=azuredevops.mycompany.com skillshare install \
  https://azuredevops.mycompany.com/Org/Project/_git/Repo
```

### `gitea_hosts`

Gitea tự lưu trữ yêu cầu một tên máy chủ chính xác trong [`gitea_hosts`](/docs/reference/targets/configuration#gitea_hosts) để cấp quyền cho `GITEA_TOKEN`, ngay cả khi tên chứa `gitea`. Xác thực nhà cung cấp yêu cầu HTTPS trên cổng mặc định hoặc 443.

```yaml
gitea_hosts:
  - git.company.com
```

Khi một tên máy chủ được liệt kê ở đây:

- `install` và `update` dùng [`GITEA_TOKEN`](/docs/reference/appendix/environment-variables#gitea_token) cho xác thực HTTPS trên máy chủ đó
- `install` tải một thư mục con qua Gitea Contents API khi sparse checkout không khả dụng hoặc thất bại, thay vì clone toàn bộ repo. Nếu lời gọi API cũng thất bại, nó quay về clone đầy đủ.

Các mục phải là tên máy chủ trần (không scheme, đường dẫn hay cổng). Chúng được chuẩn hóa thành chữ thường.

#### Biến môi trường

Cho các pipeline CI/CD, dùng `SKILLSHARE_GITEA_HOSTS` (phân tách bằng dấu phẩy):

```bash
SKILLSHARE_GITEA_HOSTS=git.company.com skillshare install https://git.company.com/team/skills/review
```

Khi cả file cấu hình và biến môi trường đều được đặt, các giá trị của chúng được **hợp nhất** (loại bỏ trùng lặp).

### `cnb_hosts`

Tên máy chủ của các phiên bản [CNB](https://cnb.cool) tự lưu trữ. `cnb.cool` được tự động phát hiện. Trường này chỉ cần cho một triển khai riêng tư trên tên miền khác.

```yaml
cnb_hosts:
  - cnb.company.com
```

Một máy chủ đã liệt kê dùng [`CNB_TOKEN`](/docs/reference/appendix/environment-variables#cnb_token) cho xác thực HTTPS, và các lần cài thư mục con có thể đi qua CNB contents API với cùng phương án dự phòng clone đầy đủ.

Các mục phải là tên máy chủ trần (không scheme, đường dẫn hay cổng). Chúng được chuẩn hóa thành chữ thường.

#### Biến môi trường

```bash
SKILLSHARE_CNB_HOSTS=cnb.company.com skillshare install https://cnb.company.com/team/skills/review
```

### `audit`

Cấu hình audit bảo mật.

```yaml
audit:
  block_threshold: CRITICAL
  profile: default
  dedupe_mode: global
  enabled_analyzers: [static, dataflow, tier, integrity]
```

| Trường | Giá trị | Mặc định | Mô tả |
|-------|--------|---------|-------------|
| `block_threshold` | `CRITICAL`, `HIGH`, `MEDIUM`, `LOW`, `INFO` | `CRITICAL` | Mức độ nghiêm trọng tối thiểu để chặn `skillshare install` |
| `profile` | `default`, `strict`, `permissive` | `default` | Audit profile đặt sẵn (đặt mặc định cho ngưỡng và loại bỏ trùng lặp) |
| `dedupe_mode` | `legacy`, `global` | `global` | Chế độ loại bỏ trùng lặp phát hiện |
| `enabled_analyzers` | Mảng các ID bộ phân tích | *(tất cả)* | Danh sách cho phép các bộ phân tích chạy (bỏ qua để chạy tất cả) |

**Các cấu hình đặt sẵn** đặt các mặc định hợp lý có thể bị ghi đè bởi các giá trị trường rõ ràng:

| Cấu hình đặt sẵn | Ngưỡng | Loại bỏ trùng lặp | Mô tả |
|---------|-----------|--------|-------------|
| `default` | `CRITICAL` | `global` | Giống hành vi hiện tại |
| `strict` | `HIGH` | `global` | Chặn chặt chẽ hơn cho các nhóm coi trọng bảo mật |
| `permissive` | `CRITICAL` | `legacy` | Chỉ tư vấn, chặn tối thiểu |

**ID bộ phân tích:** `static`, `dataflow`, `tier`, `integrity`, `metadata`, `structure`, `cross-skill`

**Thứ tự ưu tiên:** cờ CLI → cấu hình dự án → cấu hình toàn cục → mặc định của cấu hình đặt sẵn.

- `block_threshold` chỉ kiểm soát khi nào cài đặt bị **chặn** — việc quét luôn chạy
- Dùng `--skip-audit` để bỏ qua việc quét cho một lần cài
- Dùng `--force` để ghi đè một lần chặn (các phát hiện vẫn được hiển thị)

### `context_budget`

Ngưỡng cảnh báo ngân sách token. Cảnh báo xuất hiện sau `sync` và `analyze` khi số token vượt ngân sách.

```yaml
context_budget:
  warn_always_loaded_tokens: 10000
  warn_on_demand_tokens: 100000
  warn_mcp_tool_tokens: 30000
```

| Trường | Kiểu | Mặc định | Mô tả |
|-------|------|---------|-------------|
| `warn_always_loaded_tokens` | integer | `10000` | Cảnh báo khi token luôn tải vượt giá trị này. `0` tắt |
| `warn_on_demand_tokens` | integer | `100000` | Cảnh báo khi token theo nhu cầu vượt giá trị này. `0` tắt |
| `warn_mcp_tool_tokens` | integer | `30000` | Cảnh báo khi định nghĩa công cụ MCP của một MCP target (một Agent `mcp.targets` như `claude`, không phải skill target) vượt giá trị này tại một nơi: danh sách toàn cục, hoặc từng thư mục gốc `mcp.projects`. Số đếm đến từ `mcp check --live`; các máy chủ chưa được đếm bị bỏ ra. `0` tắt |

Khi bị bỏ qua, mặc định áp dụng (10K / 100K / 30K). Dùng `skillshare sync --quiet` để tắt cảnh báo. Xem [sync — Chi phí ngữ cảnh](/docs/reference/commands/sync#context-cost) để biết định dạng đầu ra.

### `preserve_tilde_on_save`

Khi `true`, gấp các tiền tố `$HOME` trở lại thành `~` trước khi ghi `config.yaml`. Giữ cấu hình trên đĩa di động giữa các máy — hữu ích khi cấu hình được chia sẻ qua dotfiles (stow, chezmoi, yadm, bare git repo).

```yaml
preserve_tilde_on_save: true
```

**Mặc định:** `false` (hành vi hiện có không đổi — đường dẫn được lưu dạng tuyệt đối).

Không có cờ này, mỗi lần lưu viết lại các đường dẫn `~/...` thành `/home/alice/...` (dạng đã mở rộng). Khi cấu hình được quản lý phiên bản và chia sẻ giữa các máy, điều này tạo ra các diff ồn và phá vỡ tính di động.

Khi cờ được bật, YAML đã tuần tự hóa dùng `~` cho bất kỳ đường dẫn nào dưới `$HOME`:

```yaml
# Trước (mặc định): tuyệt đối, riêng cho từng máy
source: /home/alice/.config/skillshare/skills
targets:
  claude:
    skills:
      path: /home/alice/.claude/skills

# Sau (preserve_tilde_on_save: true): di động
source: ~/.config/skillshare/skills
targets:
  claude:
    skills:
      path: ~/.claude/skills
```

Cấu hình trong bộ nhớ không bị ảnh hưởng — `Load()` vẫn mở rộng `~` như thường. Các đường dẫn tuyệt đối không thuộc home (ví dụ `/opt/shared/skills`) được truyền qua không đổi.

:::note Chỉ chế độ toàn cục
Tùy chọn này chỉ áp dụng cho `config.yaml` toàn cục. Cấu hình dự án (`.skillshare/config.yaml`) thường dùng đường dẫn tương đối và không cần gấp dấu ngã.
:::

### `git_root` {#git-root}

Chọn thư mục nào `skillshare commit`, `push` và `pull` thao tác trên.

```yaml
git_root: skills
```

| Giá trị | Thư mục được quản lý phiên bản |
|-------|---------------------|
| `skills` (mặc định) | Source skills (`~/.config/skillshare/skills/`) |
| `agents` | Source agents (`~/.config/skillshare/agents/`) |
| `extras` | Source extras (`~/.config/skillshare/extras/`) |
| `root` | Thư mục gốc cấu hình (`~/.config/skillshare/`) — skills + agents + extras trong một repo; `config.yaml` tự động bị bỏ qua |

**Mặc định:** `skills`

Đặt trong lúc init bằng `skillshare init --git-root <scope>`, hoặc bằng **Thay đổi cài đặt** trong bản tóm tắt init.

#### Thay đổi phạm vi sau init {#changing-the-scope-after-init}

Chuyển phạm vi không cần giao diện trên một thiết lập đã khởi tạo:

```bash
skillshare init --git-root <scope>   # chế độ toàn cục; thêm -g nếu cwd của bạn là một dự án
```

Lệnh này tạo một repo git tại thư mục phạm vi mới (tái sử dụng repo đã có ở đó), lưu `git_root` vào cấu hình, và không hỏi hay yêu cầu `--remote`. Nó không di chuyển một repo hiện có — chuyển phạm vi nghĩa là "bắt đầu quản lý phiên bản một thư mục khác", không phải "di dời lịch sử":

- **Lịch sử mới** — chạy lệnh ở trên. Nếu thư mục phạm vi đã nằm trong một repo khác, như `skills` khi repo hiện có nằm ở `root`, lệnh không tạo repo ở đó. Hãy chạy `git init` trước:

  ```bash
  git init "<scope-dir>"
  # Chỉ khi Git không có user.name và user.email; không có chúng, commit sẽ thất bại
  git -C "<scope-dir>" config user.name "Your Name"
  git -C "<scope-dir>" config user.email "you@example.com"
  skillshare init --git-root <scope>
  ```

- **Giữ lịch sử** — để `git_root` ở, hoặc đặt nó trở lại, phạm vi có repo. Đừng di chuyển `.git` sang thư mục của một phạm vi khác: các đường dẫn file trong repo tương đối so với thư mục của phạm vi, nên lần `push` tiếp theo sẽ xóa hoặc di chuyển các file trên remote.

Bạn cũng có thể chỉnh sửa `git_root` trong `config.yaml` trực tiếp. Dù nó được thay đổi thế nào, nếu `git_root` trỏ tới một thư mục không có repo trong khi một thư mục phạm vi khác có repo, `commit`/`push`/`pull` in lỗi "Git root mismatch". Nó luôn đề xuất giá trị `git_root` giữ việc dùng repo hiện có, và đề xuất `skillshare init --git-root <scope>` ở nơi lệnh đó có thể tạo một repo mới.

:::note Chỉ chế độ toàn cục
`git_root` chỉ áp dụng cho chế độ toàn cục. Chế độ dự án dùng thư mục `.skillshare/` và không hỗ trợ trường này.
:::

---

## Cấu hình dự án

**Vị trí:** `.skillshare/config.yaml` (trong thư mục gốc dự án)

Cấu hình dự án dùng định dạng khác với cấu hình toàn cục.

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/runkids/skillshare/main/schemas/project-config.schema.json
# Đi theo các liên kết thư mục nằm ngay dưới source skills của dự án (phải bật thủ công)
# follow_source_links: true

# Các target — dạng chuỗi hoặc đối tượng
targets:
  - claude                    # Chuỗi: target đã biết với mặc định
  - cursor
  - name: custom-ide               # Đối tượng: đường dẫn và chế độ tùy chỉnh
    path: ./tools/ide/skills
    mode: symlink
  - name: codex                    # Đối tượng với bộ lọc
    include: [codex-*]
    exclude: [codex-experimental-*]

# Skill từ xa — tự động quản lý bởi install/uninstall
skills:
  - name: pdf
    source: anthropic/skills/pdf
  - name: _team-skills
    source: github.com/team/skills
    tracked: true                  # Được clone kèm lịch sử git

# Agent đã cài — tự động quản lý bởi install/uninstall
agents:
  - name: reviewer
    source: github.com/user/repo/agents/reviewer.md
  - name: _team-agents
    source: github.com/team/agents
    tracked: true

# Audit — cùng các trường như toàn cục
audit:
  block_threshold: HIGH
  profile: strict
```

### `follow_source_links` (dự án)

| Trường | Kiểu | Mặc định | Phạm vi |
|-------|------|---------|-------|
| `follow_source_links` | boolean | `false` | Cấu hình dự án (`.skillshare/config.yaml`) |

```yaml title=".skillshare/config.yaml"
follow_source_links: true
```

Đi theo các liên kết thư mục nằm ngay dưới source skills của dự án (thường là `.skillshare/skills/`), chỉ một cấp. Cùng [hành vi khám phá, chốt an toàn và giới hạn hiện tại](#follow_source_links) áp dụng như ở chế độ toàn cục.

### `targets` (dự án)

Hỗ trợ hai dạng YAML:

| Dạng | Ví dụ | Khi nào dùng |
|------|---------|-------------|
| **Chuỗi** | `- claude` | Target đã biết, đường dẫn mặc định và chế độ merge |
| **Đối tượng** | `- name: x, path: ..., mode: ..., include: [...], exclude: [...]` | Đường dẫn tùy chỉnh, ghi đè chế độ, hoặc bộ lọc riêng cho từng target |

Một mục đối tượng cũng có thể đặt [`instructions`](#target-instructions), với một đường dẫn
tương đối so với thư mục gốc dự án.

### `skills` (dự án)

Cùng schema như [trường `skills` toàn cục](#skills). Được tự động quản lý bởi `skillshare install -p` và `skillshare uninstall -p`.

:::tip Bản kê khai di động
`config.yaml` là một bản kê khai skill di động — ở cả chế độ toàn cục và dự án. Chạy `skillshare install && skillshare sync` trên một máy mới (hoặc `skillshare install -p` trong một dự án) để tái tạo cùng thiết lập.
:::

---

## Quản lý cấu hình

### Xem cấu hình hiện tại

```bash
skillshare status
# Hiển thị source, các target, các chế độ
```

### Chỉnh sửa cấu hình trực tiếp

```bash
# Mở trong trình soạn thảo
$EDITOR ~/.config/skillshare/config.yaml

# Rồi sync để áp dụng thay đổi
skillshare sync
```

### Đặt lại cấu hình

```bash
# Backup của các target không bao gồm config.yaml. Giữ bản gốc và restore MCP, hooks, extras và bộ lọc của bạn trước khi sync.
config_file="${SKILLSHARE_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml}"
[ -f "$config_file" ] &&
saved=$(mktemp -d "$HOME/.skillshare-recovery.XXXXXX") &&
  mv "$config_file" "$saved/config.yaml" &&
  printf '%s\n' "$saved/config.yaml" &&
  skillshare init -g
```

---

## Audit rules tùy chỉnh

**Vị trí:**

| Chế độ | Đường dẫn |
|------|------|
| Toàn cục | `~/.config/skillshare/audit-rules.yaml` |
| Dự án | `.skillshare/audit-rules.yaml` |

Các rules được hợp nhất theo thứ tự: **tích hợp sẵn → toàn cục → dự án**. Bạn có thể thêm rules mới, tắt rules tích hợp sẵn, hoặc ghi đè mức độ nghiêm trọng.

```yaml
rules:
  # Thêm một rule tùy chỉnh
  - id: flag-todo
    severity: MEDIUM
    pattern: todo-comment
    message: "TODO comment found"
    regex: '(?i)\bTODO\b'

  # Tắt một rule tích hợp sẵn
  - id: insecure-http-0
    enabled: false
```

| Trường | Bắt buộc | Mô tả |
|-------|----------|-------------|
| `id` | Có | Định danh rule duy nhất |
| `severity` | Có | `CRITICAL`, `HIGH`, `MEDIUM`, `LOW`, `INFO` |
| `pattern` | Có | Tên danh mục mẫu |
| `message` | Có | Mô tả phát hiện dễ đọc cho người |
| `regex` | Có | Biểu thức chính quy để khớp |
| `exclude` | Không | Ngăn khớp khi dòng cũng khớp regex này |
| `enabled` | Không | Đặt `false` để tắt một rule tích hợp sẵn |

Để tạo khung một file khởi đầu:

```bash
skillshare audit --init-rules       # Toàn cục
skillshare audit --init-rules -p    # Dự án
```

Xem [lệnh audit](/docs/reference/commands/audit) để biết đầy đủ chi tiết.

---

## Biến môi trường

| Biến | Mô tả |
|----------|-------------|
| `SKILLSHARE_CONFIG` | Ghi đè đường dẫn file cấu hình |
| `GITHUB_TOKEN` | Cho các vấn đề giới hạn tần suất API |

**Ví dụ:**
```bash
SKILLSHARE_CONFIG=~/custom-config.yaml skillshare status
```

---

## Siêu dữ liệu skill

Khi bạn cài một skill, skillshare ghi siêu dữ liệu của nó trong file `.metadata.json` tập trung:

```json
{
  "version": 1,
  "entries": {
    "pdf": {
      "source": "anthropics/skills/skills/pdf",
      "type": "github-subdir",
      "installed_at": "2026-01-20T15:30:00Z",
      "repo_url": "https://github.com/anthropics/skills.git",
      "subdir": "skills/pdf",
      "version": "abc1234"
    }
  }
}
```

Mỗi mục skill bao gồm:

| Trường | Mô tả |
|-------|-------------|
| Khóa mục | Đường dẫn skill tương đối so với thư mục source (ví dụ `pdf` hoặc `frontend/react-skill`) |
| `source` | Đầu vào source cài đặt gốc |
| `type` | Kiểu source (`github`, `local`, v.v.) |
| `installed_at` | Dấu thời gian cài đặt |
| `repo_url` | URL clone Git (chỉ source git) |
| `subdir` | Đường dẫn thư mục con (chỉ source monorepo) |
| `version` | Hash commit Git tại thời điểm cài đặt |

Thông tin này được `skillshare update` và `skillshare check` dùng để biết lấy bản cập nhật từ đâu.

**Đừng chỉnh sửa file này thủ công.**

---

## Khác biệt theo nền tảng

### macOS / Linux

```yaml
source: ~/.config/skillshare/skills
targets:
  claude:
    path: ~/.claude/skills
```

Dùng symlink.

### Windows

```yaml
source: %AppData%\skillshare\skills
targets:
  claude:
    path: %USERPROFILE%\.claude\skills
```

Các thư mục được liên kết bằng NTFS junction (không cần quyền admin). Các file đơn lẻ — agent và extras thư mục ở chế độ `merge`, và extras một file — cần symlink file, vốn yêu cầu Developer Mode; không có nó, chúng được sao chép thay thế. Xem [khắc phục sự cố Windows](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead).

---

## Liên quan

- [Source & Targets](/docs/understand/source-and-targets) — Các khái niệm cốt lõi
- [Chế độ sync](/docs/understand/sync-modes) — Merge so với copy so với symlink
- [Biến môi trường](/docs/reference/appendix/environment-variables) — Mọi biến
