---
sidebar_position: 1
description: Tài liệu tham khảo cho skillshare init, bước thiết lập lần đầu phát hiện các AI CLI đã cài đặt, nhập skill hiện có của chúng và sync chúng, với chế độ dự án, chế độ khám phá và tùy chọn thư mục con của source.
---

# init

Thiết lập lần đầu. Phát hiện các AI CLI đã cài đặt, đưa vào các skill chúng đã có, và sync chúng.

```bash
skillshare init              # Thiết lập tương tác
skillshare init --dry-run    # Xem trước mà không thay đổi
```

## Khi nào sử dụng

- Lần đầu thiết lập skillshare trên một máy
- Chuyển sang máy tính mới (với `--remote` để kết nối tới repo hiện có)
- Thêm skillshare vào một dự án (với `--project`)
- Khám phá các AI CLI mới cài đặt (với `--discover`)

## Điều gì xảy ra

`init` hỏi trước và ghi sau cùng. Không có gì được tạo cho tới khi bạn xác nhận bản tóm tắt, và nhấn <kbd>Esc</kbd> ở bất kỳ câu hỏi nào sẽ hủy mà không ghi gì cả.

```mermaid
flowchart TD
    TITLE["skillshare init"]
    START{"Bạn muốn bắt đầu như thế nào?"}
    NEW["Thiết lập mới: công cụ → nhập → git → remote (tùy chọn)"]
    CONNECT["Kết nối repo hiện có của tôi: URL → giữ skill cục bộ → công cụ"]
    SUMMARY["Tóm tắt: Có / Thay đổi cài đặt / Hủy"]
    APPLY["Ghi cấu hình, sao chép skill, cài đặt skill tích hợp sẵn, commit"]
    SYNC["Sync ngay?"]
    TITLE --> START
    START --> NEW --> SUMMARY
    START --> CONNECT --> SUMMARY
    SUMMARY --> APPLY --> SYNC
```

Mỗi câu trả lời đều có mặc định, nên nhấn <kbd>Enter</kbd> qua mọi câu hỏi sẽ cho một thiết lập hoạt động được:

| Câu hỏi | Mặc định |
|----------|---------|
| Targets | Mọi AI CLI được phát hiện |
| Nhập | Mọi skill các công cụ đó đã có |
| Git | Bật. Chỉ quản lý phiên bản các skill, hoặc skill, agent và extras khi có remote được liên kết. Plugin, máy chủ MCP và hook ở lại trong `config.yaml` của từng máy |
| Skill tích hợp sẵn | Được cài đặt |
| Sync | Có |

**Thay đổi cài đặt** trong bản tóm tắt chỉnh sửa đường dẫn source, chế độ sync, và những gì git quản lý phiên bản.

**Kết nối repo hiện có của tôi** dành cho máy thứ hai. Nó kiểm tra repo trước, mà không ghi gì cả, và xác định bố cục của repo: một repo được đẩy với `--git-root root` trở thành toàn bộ thư mục skillshare, và một repo có skill nằm trong thư mục `skills/` sẽ dùng thư mục đó làm source. Skill tồn tại cả trên máy này lẫn trong repo sẽ dùng phiên bản của repo; skill đã có trong thư mục source sẽ được sao chép vào [trash](./trash.md) trước. Skill chỉ có trên máy này sẽ được đề nghị giữ lại, và được thêm vào repo ở lần `skillshare push` tiếp theo của bạn. Repo không bao gồm `config.yaml`, nên bản tóm tắt lưu ý rằng target, đường dẫn và bộ lọc `include` / `exclude` của máy kia không được kéo về. Xem [Target và bộ lọc trên máy mới](/docs/how-to/sharing/cross-machine-sync#second-machine-filters).

Trong lần sync đầu tiên, thư mục skill của một công cụ được thay bằng một liên kết nếu công cụ đó nhận skill đó và thư mục giống hệt từng byte với bản sao ở source. Thư mục được chuyển vào trash trước, và `skillshare trash list` hiển thị nó dưới `replaced-by-init/<tool>/` cho tới khi việc dọn trash loại bỏ nó (7 ngày). Một skill được nhập từ thư mục con được liên kết dưới tên đã làm phẳng của nó, chẳng hạn `mlops__axolotl`. Bản gốc giống hệt còn lại ở `mlops/axolotl` cũng được chuyển vào trash theo cùng cách. `trash restore` từ chối các mục này, vì nó restore vào source, nơi đã chứa cùng skill đó; hãy sao chép thư mục trở lại từ trash bằng tay nếu bạn cần. Các thư mục khác biệt hoặc chứa `.git` ở bất kỳ độ sâu nào, và các liên kết mà công cụ khác đặt lên tên của một skill, được giữ lại và liệt kê; chạy `skillshare sync --force` để thay thế chúng. Một file agent mà công cụ đã có dưới tên của một agent cũng được giữ lại và liệt kê theo cùng cách; `skillshare sync agents --force` thay thế nó.

### Không có terminal

Khi stdin hoặc stdout không phải terminal (CI, script, một agent AI), `init` không hỏi gì và dùng các mặc định ở trên. Nó in một dòng cho mỗi quyết định kèm flag thay đổi quyết định đó:

```text
✓ Source   ~/.config/skillshare/skills (--source, --subdir)
✓ Targets  claude, cursor, universal (--targets, --no-targets)
✓ Import   all 2 (--copy-from, --no-copy)
✓ Git      skills only (--no-git, --git-root)
✓ Remote   none (--remote <url>)
✓ Skill    install skillshare (--skill, --no-skill)
✓ Sync     merge (--mode)
```

Với `--remote`, một repo đã có skill sẽ được kéo về, và skill trùng tên dùng phiên bản của repo; tên của chúng được liệt kê. Một skill đã có trong thư mục source được sao chép vào trash trước khi phiên bản của repo thay thế nó, và mọi file bị thay thế khác, chẳng hạn một agent, được lưu vào [lịch sử file](./backup.md#file-history). Kế hoạch cũng lưu ý rằng `config.yaml` không được kéo về. Ở đây không có gì hỏi trước lần sync đầu tiên, nên hãy truyền `--no-targets` để thiết lập target và bộ lọc của chúng trước. Đầu ra không có terminal không có màu hay mã thoát.

Khi thiết lập `root` lần đầu, lệnh vẫn kéo nhánh mặc định dù chỉ có agents, extras hoặc README. Quy tắc của cả hai tệp `.gitignore` được giữ lại, với quy tắc cục bộ ở cuối. `config.yaml` chỉ được lưu cục bộ. Nếu kho từ xa đang theo dõi tệp này, hãy ngừng theo dõi ở đó trước khi kéo. Kho root cục bộ hiện có giữ nguyên lịch sử. Chạy `skillshare pull` trước khi đẩy.

`init` chỉ tạo thư mục source của skills. Thư mục `agents/` bên cạnh nó được tạo bởi lệnh đầu tiên thêm một agent, chẳng hạn `skillshare install`; để tự viết một agent bằng tay, hãy tạo thư mục trước. Với `--git-root agents`, init tạo nó để git có thể quản lý phiên bản. Xem [Agents](/docs/understand/agents) để biết định dạng file agent.

:::info Target universal
Khi bất kỳ AI CLI nào được phát hiện, `init` tự động đề xuất target **universal** (`~/.agents/skills`). Đây là thư mục dùng chung được [vercel-labs/skills](https://github.com/vercel-labs/skills) (`npx skills list -g`) sử dụng để cung cấp skill cho mọi agent tương thích cùng lúc.
:::

:::tip Đường dẫn source của agents
Để đổi thư mục mặc định `~/.config/skillshare/agents/`, hãy sửa `sources.agents` trong `config.yaml` toàn cục. Giá trị này được ưu tiên hơn `agents_source`. Dự án mặc định dùng `.skillshare/agents/`. Bạn có thể đổi bằng `sources.agents` trong `.skillshare/config.yaml`. [Các target nhận agent](/docs/understand/agents#supported-targets) tự động lấy agent khi bạn chạy `skillshare sync agents` (hoặc `skillshare sync --all`).
:::

## Chế độ dự án

Khởi tạo skill cấp dự án với `-p`:

```bash
skillshare init -p                              # Tương tác (không có terminal: mọi công cụ được phát hiện)
skillshare init -p --targets claude,cursor  # Chọn các công cụ
skillshare init -p --visible                    # Dùng thư mục skillshare/ hiển thị được
```

Danh sách tương tác hiển thị mọi công cụ: các công cụ tìm thấy trong dự án, bắt đầu ở trạng thái đã chọn, rồi `universal` (`.agents/skills`, dùng chung bởi nhiều công cụ), rồi phần còn lại. Nhấn `/` để lọc.

Nếu dự án có `.codex/`, `init -p` chọn `universal` vì Codex đọc `.agents/skills/`. Bạn cần chọn thủ công các trợ lý Xcode ngay cả khi đã có `.codex/skills/` hoặc `.claude/skills/`.

Copilot được phát hiện khi có một trong các đường dẫn sau: `.github/skills/`, `.github/copilot-instructions.md`, `.github/instructions/`, `.github/agents/`, `.github/hooks/`, `.github/mcp.json`. Nếu chỉ có `.github/workflows/`, Copilot sẽ không được chọn.

### Điều gì xảy ra

```mermaid
flowchart TD
    TITLE["skillshare init -p"]
    S1["1. Tạo .skillshare/skills"]
    S2["2. Phát hiện các thư mục AI CLI"]
    S3["3. Tạo các thư mục skill của target"]
    S4["4. Ghi config.yaml"]
    TITLE --> S1 --> S2 --> S3 --> S4
```

Sau init, hãy commit thư mục dự án vào git (`skills/`, và `agents/` khi bạn thêm agent). Dùng `--visible` để tạo `skillshare/` thay vì `.skillshare/`. Xem [Thiết lập dự án](/docs/how-to/sharing/project-setup) để biết hướng dẫn đầy đủ.

## Chế độ khám phá

Chạy lại init trên một thiết lập hiện có để phát hiện và thêm các target AI CLI mới:

### Toàn cục

```bash
skillshare init --discover              # Chọn tương tác
skillshare init --discover --select cursor,opencode  # Không tương tác
```

Quét tìm các AI CLI mới cài đặt chưa có trong cấu hình của bạn và hỏi nên thêm những cái nào; tất cả bắt đầu ở trạng thái đã chọn. Không có terminal, mọi công cụ mới đều được thêm. Target `universal` (`~/.agents/skills`) tự động được đề xuất bất cứ khi nào bất kỳ CLI nào được phát hiện. Codex đọc thư mục đó, nên `--select codex` sẽ thêm `universal` khi tìm thấy Codex trên máy này.

### Dự án

```bash
skillshare init -p --discover           # Chọn tương tác
skillshare init -p --discover --select antigravity  # Không tương tác
```

Quét thư mục dự án tìm các thư mục AI CLI mới (ví dụ: `.agents/`) và thêm chúng làm target. Không có terminal, mọi công cụ mới tìm thấy đều được thêm.

### Hành vi Discover + Mode

Khi bạn kết hợp `--discover` với `--mode`, chế độ được áp dụng **chỉ** cho các target được thêm trong lần chạy khám phá này.
Các target hiện có trong cấu hình được giữ nguyên không đổi.

```bash
# Thêm cursor với mode=copy, không thay đổi các target hiện có
skillshare init --discover --select cursor --mode copy

# Biến thể chế độ dự án (cùng quy tắc)
skillshare init -p --discover --select cursor --mode copy
```

:::tip
Nếu bạn chạy `skillshare init` trên một thiết lập đã khởi tạo mà không có `--discover`, thông báo lỗi sẽ gợi ý bạn dùng nó.
:::

## Tùy chọn

| Flag | Mô tả |
|------|-------------|
| `--source, -s <path>` | Thư mục source tùy chỉnh (cũng có trong **Thay đổi cài đặt** ở bản tóm tắt) |
| `--remote <url>` | Đặt remote git (hàm ý `--git`). Một repo đã có skill sẽ được kéo về; skill trùng tên dùng phiên bản của repo. Khi thiết lập `root` lần đầu, lệnh vẫn kéo nhánh mặc định khi không có kỹ năng. |
| `--project, -p` | Khởi tạo skill cấp dự án trong thư mục hiện tại |
| `--copy-from, -c <name\|path>` | Sao chép skill từ một CLI hoặc đường dẫn cụ thể |
| `--no-copy` | Bỏ qua việc sao chép skill từ các công cụ. Các skill có sẵn trong nguồn vẫn được giữ lại. |
| `--targets, -t <list>` | Tên target phân tách bằng dấu phẩy |
| `--all-targets` | Thêm mọi target được phát hiện |
| `--no-targets` | Bỏ qua việc chọn target. Khi không có target nào, `init` không chạy lần sync đầu tiên |
| `--mode, -m <mode>` | Đặt chế độ mặc định cho các target mới cấu hình (`merge`, `copy`, `symlink`). Với `--discover`, chỉ ảnh hưởng các target mới thêm. |
| `--git` | Khởi tạo git mà không hỏi (mặc định) |
| `--no-git` | Bỏ qua khởi tạo git |
| `--skill` | Cài đặt skill skillshare tích hợp sẵn (mặc định; thêm `/skillshare` vào các AI CLI) |
| `--no-skill` | Bỏ qua cài đặt skill tích hợp sẵn |
| `--discover, -d` | Phát hiện và thêm các target AI CLI mới vào cấu hình hiện có |
| `--select <list>` | Các target phân tách bằng dấu phẩy cần thêm (yêu cầu `--discover`) |
| `--config local` | Gitignore `config.yaml` để mỗi nhà phát triển quản lý target riêng (chỉ chế độ dự án). Xem công thức [Repo skill tập trung](/docs/how-to/recipes/centralized-skills-repo). Hãy commit file của các skill bạn cài đặt. |
| `--visible` | Tạo thư mục dự án `skillshare/` hiển thị được thay vì `.skillshare/` (chỉ chế độ dự án). Xem [Skill dự án](/docs/understand/project-skills#visible-project-directory). |
| `--git-root <scope>` | Thư mục cho các thao tác `commit`/`push`/`pull` (`skills` mặc định, `agents`, `extras`, `root`). `root` quản lý phiên bản skill + agent + extras cùng nhau trong một repo với `config.yaml` tự động bị bỏ qua. Mặc định là `root` khi có remote được liên kết, ngược lại là `skills`; cũng có trong **Thay đổi cài đặt** ở bản tóm tắt. Chạy lại `skillshare init --git-root <scope>` sau này để chuyển phạm vi mà không cần giao diện — nó lưu cài đặt và tạo một repo ở phạm vi mới trừ khi thư mục đó đã nằm trong một repo, nhưng không di chuyển lịch sử hiện có. Xem [Thay đổi phạm vi sau init](/docs/reference/targets/configuration#changing-the-scope-after-init). |
| `--subdir <name>` | Dùng một thư mục con làm đường dẫn source (ví dụ: `skills`); được phát hiện tự động khi kết nối một repo |
| `--dry-run, -n` | Xem trước mà không thay đổi |

Các repo `skills` và `root` mới nhận `* -text` trong `.gitattributes` để Git bảo toàn byte của file qua các cài đặt `core.autocrlf` khác nhau. Điều này giữ cho hash cài đặt và audit vẫn hợp lệ. Repo hiện có, bản checkout remote và thuộc tính hiện có giữ quy tắc riêng của chúng. Với một repo cũ hơn, hãy rà soát các thay đổi cục bộ trên máy có file gốc, thêm quy tắc nếu tương thích, rồi commit và đẩy thuộc tính cùng file gốc với nhau. Chỉ riêng quy tắc không thể khôi phục byte mà Git đã chuyển đổi. Khi kết nối một remote, chỉ thiết lập mới đã xác nhận remote không có thuộc tính và không cần kéo lần đầu mới thêm mặc định này.

`init` đặt chính sách chế độ khởi đầu của bạn. Bạn luôn có thể tinh chỉnh theo từng target sau này:

```bash
skillshare target cursor --mode copy
skillshare sync
```

## Thư mục con của source

Mặc định, `init --remote` coi toàn bộ thư mục gốc của repo git là source của skills. Nếu repo của bạn còn chứa file không phải skill (README, cấu hình CI, dotfile, v.v.), bạn có thể lưu skill trong một thư mục con thay vào đó:

```
# Không có --subdir: thư mục gốc repo = source (mọi file đều là skill)
~/.config/skillshare/skills/          ← thư mục gốc repo git = source
  ├── my-skill/
  └── another-skill/

# Với --subdir skills: source trỏ tới một thư mục con
~/.config/skillshare/skills/          ← thư mục gốc repo git
  ├── README.md
  ├── .github/
  └── skills/                         ← source trỏ tới đây
      ├── my-skill/
      └── another-skill/
```

Trường hợp sử dụng điển hình: nhúng skill vào bên trong một dotfiles hoặc monorepo hiện có thay vì một repo riêng chỉ chứa skill.

Khi bạn kết nối một repo mà cấp trên cùng không có skill nhưng thư mục `skills/` thì có, `init` tự động dùng thư mục đó. Truyền `--subdir` để chọn một tên khác:

```bash
skillshare init --remote git@github.com:you/dotfiles.git --subdir skills
```

## Kịch bản thường gặp

### Thiết lập remote (chọn một)

Tương tác: chạy `skillshare init` và chọn **Kết nối repo skillshare hiện có của tôi**.

Không tương tác (không hỏi, tự động phát hiện các target đã cài đặt):

```bash
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill
```

Không tương tác (không hỏi, và nhập skill Claude hiện có ngay):

```bash
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

### Repo skill tập trung

```bash
# Người tạo: thiết lập repo dùng chung với cấu hình cục bộ
skillshare init -p --config local --targets claude

# Đồng đội: clone và tự động phát hiện repo dùng chung
git clone <repo> && cd <repo>
skillshare init -p
skillshare target add myproject ~/DEV/myproject/.claude/skills -p
```

### Các kịch bản khác

```bash
# Thiết lập tiêu chuẩn (tự động phát hiện mọi thứ)
skillshare init

# Dùng thư mục skill hiện có
skillshare init --source ~/.config/skillshare/skills

# Thiết lập cấp dự án
skillshare init -p
skillshare init -p --targets claude,cursor

# Mặc định không hỏi (cũng là những gì chạy khi không có terminal)
skillshare init --no-copy --all-targets --git --skill

# Bắt đầu với mặc định copy mode cho các target mới thêm
skillshare init --mode copy

# Thêm các CLI mới cài đặt vào cấu hình hiện có
skillshare init --discover
skillshare init -p --discover

# Thêm một target mới khám phá và ép copy mode chỉ cho target mới đó
skillshare init --discover --select cursor --mode copy
```
