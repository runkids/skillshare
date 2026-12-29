---
sidebar_position: 3
description: Đặc tả của .skillignore, các trường targets trong SKILL.md và agent, cùng các bộ lọc include/exclude theo từng target quyết định skill nào đến target nào, kèm thứ tự đánh giá của chúng.
---

# Tài liệu tham chiếu về lọc {#filtering-reference}

Đặc tả đầy đủ của ba lớp lọc kiểm soát skill nào đến target nào.

:::tip Đang tìm hướng dẫn nhanh?
Xem [Lọc skill](/docs/how-to/daily-tasks/filtering-skills) để có hướng dẫn theo tình huống.
:::

## Tổng quan {#overview}

| Lớp | Phạm vi | Nơi thiết lập | Cú pháp | Được đánh giá tại |
|-------|-------|-------------|--------|-------------|
| `.skillignore` | Ẩn khỏi mọi target | Thư mục source hoặc thư mục gốc của tracked repo | [gitignore](https://git-scm.com/docs/gitignore) | Khám phá |
| `metadata.targets` của SKILL.md | Giới hạn skill ở các target được liệt kê | Frontmatter của từng skill | Tên hoặc danh sách YAML | Sync (được phân tích khi khám phá) |
| `targets` của agent | Giới hạn một agent ở các target được liệt kê | Frontmatter của từng agent | Tên hoặc danh sách YAML | Sync (được phân tích khi khám phá) |
| Include/exclude của target | Theo từng target, từng tài nguyên | `config.yaml` hoặc các flag CLI | Glob [`filepath.Match`](https://pkg.go.dev/path/filepath#Match) của Go | Sync |

:::note Lưu ý về chế độ sync
Cả ba lớp chỉ áp dụng cho các chế độ sync **merge** và **copy**.
Trong chế độ **symlink**, toàn bộ thư mục source được liên kết như một đơn vị duy nhất — việc lọc theo từng skill không có tác dụng.
:::

## Thứ tự đánh giá và mức ưu tiên {#evaluation-order-and-precedence}

Một skill phải vượt qua **mọi** lớp để đến được một target:

1. **`.skillignore`** — được đánh giá khi khám phá. Các skill khớp không bao giờ đi vào pipeline sync.
2. **Include/exclude của target** — được đánh giá khi sync (`FilterSkills`). Skill được khám phá nhưng bị bỏ qua đối với các target không khớp.
3. **`metadata.targets` của SKILL.md** — được đánh giá khi sync (`FilterSkillsByTarget`). Skill bị giới hạn ở các target đã khai báo của chúng.

## .skillignore

**Vị trí:**
- Thư mục gốc của source: `~/.config/skillshare/skills/.skillignore` — áp dụng cho mọi skill
- Thư mục gốc của tracked repo: `_team-repo/.skillignore` — chỉ áp dụng trong repo đó

**Cú pháp:** [gitignore](https://git-scm.com/docs/gitignore) đầy đủ — `*` (một đoạn), `**` (mọi độ sâu), `?`, `[abc]`, `!pattern` (phủ định), `/pattern` (neo), `pattern/` (chỉ thư mục).

**`.skillignore.local`:** Đặt cạnh `.skillignore`. Các mẫu được nối thêm sau file cơ sở — rule khớp cuối cùng thắng. Dùng `!pattern` để hủy bỏ qua. Đừng commit file này. Một mẫu không có `/` khớp tên đó ở mọi độ sâu, nên `!feature-radar` cũng kích hoạt lại `feature-radar/feature-radar`; viết `!/feature-radar` để chỉ khớp thư mục cấp cao nhất. Dashboard hiển thị các rules của file này trong **Cài đặt → File** và báo một nút bật/tắt mà nó ghi đè là thất bại.

**Khả năng hiển thị trên CLI:**

| Lệnh | Đầu ra |
|---------|--------|
| `skillshare sync` | Số lượng + tên skill |
| `skillshare status --json` | Đối tượng `source.skillignore` với các mẫu và danh sách bị bỏ qua |
| `skillshare doctor` | Số lượng mẫu và số lượng bị bỏ qua |

📖 [Tài liệu tham chiếu cấu trúc file](/docs/reference/appendix/file-structure#skillignore-optional)

## Trường targets của SKILL.md {#skillmd-targets-field}

Một tên duy nhất như `targets: cursor` có nghĩa giống như `targets: [cursor]`. Trong các chế độ merge và copy, nếu quá trình sync phát hiện một trường `targets` không đọc được hoặc `targets: ["*"]` trên một skill hoặc agent, nó sẽ cảnh báo và giữ nguyên các mục hiện có mà không thêm mục mới. Chế độ symlink liên kết toàn bộ thư mục.

**Định dạng:** Ở cấp cao nhất hoặc lồng dưới `metadata`:

```yaml
# Ưu tiên
metadata:
  targets: [claude, cursor]

# Dự phòng kiểu cũ
targets: [claude, cursor]
```

**Hành vi:** Danh sách cho phép — skill chỉ sync tới các target được liệt kê. Bỏ qua trường này có nghĩa là sync tới mọi target. Nếu cả `metadata.targets` và `targets` ở cấp cao nhất đều hiện diện, `metadata.targets` thắng.

**Skill đã cài đặt và tracked repos**  Các lựa chọn trên dashboard được ưu tiên hơn `metadata.targets` và tồn tại qua các bản cập nhật mà không thay đổi `SKILL.md`. File `.metadata.json` của source lưu các skill đã cài đặt dưới `installed_targets` và các thành viên của tracked repo dưới `target_overrides`. Một danh sách rỗng cho phép mọi target.

**Chỉnh sửa trên dashboard:** **Gỡ giới hạn targets**, trong [các công tắc target](/docs/reference/commands/ui) của trang Skills, chỉ xóa các dòng `targets` của frontmatter trong file (đối với một skill đã cài đặt hoặc một thành viên của tracked repo, thay vào đó nó đặt phần ghi đè thành một danh sách rỗng); các trường còn lại, ký tự kết thúc dòng và phần thân vẫn giữ nguyên như đã viết. Một file mà frontmatter của nó không thể chỉnh sửa theo cách đó sẽ bị từ chối và giữ nguyên không đổi, ví dụ khi có văn bản khác đứng trước frontmatter, khi một trong các dòng `---` của nó bị thụt lề hoặc dòng đóng bị thiếu, khi `metadata` là một bí danh YAML hoặc có các khóa không phải chuỗi, khi toàn bộ ánh xạ cấp cao nhất bị thụt lề, hoặc khi một `metadata: {...}` dạng flow viết danh sách target của nó ở một dạng khác `[a, b]`. Trong trường hợp đó, hãy chỉnh sửa `targets` trực tiếp trong file.

### Các biến thể dành riêng cho agent trong các tracked repo {#agent-specific-variants-in-tracked-repositories}

Một tracked repo có thể cung cấp các chỉ dẫn riêng cho từng agent:

```text
_team/internal/skills/claude/review/SKILL.md
_team/internal/skills/codex/review/SKILL.md
```

Skillshare tự động nhận diện các bố cục `skills/<known-agent>/<skill-path>`
tương đối so với repo, bao gồm các bí danh chính tắc như `claude-code` và
các repo được cài đặt dưới `--into`. Quá trình sync merge và copy chọn file của
agent khớp. Một target có `agent: codex`, chẳng hạn tài khoản Codex thứ hai, sẽ nhận
biến thể Codex. Một thư mục skills dùng chung không thiết lập danh tính agent:
`universal` không tự động nhận biến thể Codex.

Repo, đường dẫn đầy đủ trước thành phần agent và đường dẫn đầy đủ sau
nó xác định một skill logic. Các repo, tiền tố hoặc hậu tố khác nhau
vẫn tách biệt. Một biến thể được nhận diện duy nhất vẫn dùng định tuyến theo agent. Các thư mục
agent không xác định và các bố cục ngoài các tracked repo giữ hành vi thông thường;
`shared` và `default` không có ý nghĩa dự phòng suy luận nào.

Các ghi đè target cục bộ trong source được ưu tiên hơn các targets frontmatter không rỗng,
rồi đến suy luận biến thể được nhận diện, rồi đến suy luận đường dẫn kiểu máy chủ hiện có.
Một ghi đè cục bộ trong source rỗng có nghĩa là mọi target. Các khai báo target tường minh
giữ nguyên hành vi khớp hiện có của chúng. Các mục bỏ qua và bộ lọc include/exclude áp dụng
cho các đường dẫn vật lý như trước. Không có kết quả khớp thì không chọn gì cả; các bí danh chính tắc trùng lặp
trong một nhóm bị bỏ qua kèm cảnh báo sync cho đến khi các bộ lọc hoặc ghi đè
chọn một.

`status` và tổng số source/repo trên dashboard đếm các skill logic. Bốn file
cho hai skill xuất hiện dưới dạng `2 skills, 4 variants` trong trạng thái dạng văn bản. JSON trạng thái thêm
`variant_count` bên cạnh `skill_count` logic; JSON tổng quan dùng `variantCount`,
và API targets hiển thị `sourceVariantCount`. Số lượng biến thể là tổng số file vật lý
đang bật, bao gồm cả các skill thông thường. Danh sách tài nguyên, ID thao tác,
tổng số sync và báo cáo chi phí ngữ cảnh giữ các mục vật lý. Các file source
không thay đổi; cách đặt tên bản sao có tiền tố hiện có vẫn có thể viết lại `name:` của bản sao.

Chế độ symlink toàn thư mục hiển thị mọi biến thể source và không thể thực thi
việc định tuyến này. Hãy dùng merge hoặc copy để chọn agent. Các target dùng chung một thư mục
đích đến cũng không thể giữ các lựa chọn khác nhau tách biệt; các chẩn đoán chồng chéo
hiện có được áp dụng. Sparse checkout không được hỗ trợ bởi việc nhận diện này.

Sau khi nâng cấp, quá trình sync merge/copy xóa các biến thể được quản lý trước đây mà agent của chúng
không khớp với target. CLI và máy chủ cảnh báo khi việc định tuyến agent tự động
xóa các mục đó, kể cả trong quá trình chạy thử (dry-run). Hãy đặt một ghi đè target cục bộ trong source
cho biến thể mong muốn để restore nó; một ghi đè rỗng restore định tuyến tới mọi target.
Các file source vẫn nguyên vẹn. Cột targets hiển thị định tuyến hiệu quả, bao gồm
suy luận; nó không hàm ý rằng nhà sản xuất đã khai báo trường đó.

**Bí danh:** Tên target hỗ trợ bí danh. `claude` khớp với một target được cấu hình là `claude-code`. Xem [Các target được hỗ trợ](/docs/reference/targets/supported-targets).

📖 [Định dạng skill — trường targets](/docs/understand/skill-format#targets)

**Agent** hỗ trợ cùng danh sách cho phép qua một trường `targets` ở cấp cao nhất trong frontmatter của agent. Các agent không có trường này sync tới mọi target có khả năng chứa agent. Xem [Agent — Định dạng file agent](/docs/understand/agents#agent-file-format).

## Bộ lọc include/exclude của target {#target-includeexclude-filters}

**Thiết lập qua CLI:**

```bash
# Skill
skillshare target claude --add-include "team-*"
skillshare target cursor --add-exclude "legacy-*"
skillshare target claude --remove-include "team-*"

# Agent
skillshare target claude --add-agent-include "team-*"
skillshare target claude --add-agent-exclude "draft-*"
skillshare target claude --remove-agent-include "team-*"
```

**Được lưu trong:** `config.yaml` dưới `targets.<name>.include` / `targets.<name>.exclude` cho skill, và `targets.<name>.agents.include` / `targets.<name>.agents.exclude` cho agent.

**Cú pháp:** Các mẫu glob [`filepath.Match`](https://pkg.go.dev/path/filepath#Match) của Go được khớp với tên tài nguyên phẳng. Skill dùng tên skill phẳng (ví dụ: `_team__frontend__ui`); agent dùng tên file phẳng không có `.md` (ví dụ: `team__beta` cho `team/beta.md`).

| Được hỗ trợ | Không được hỗ trợ |
|-----------|--------------|
| `*` (mọi ký tự) | `**` (đệ quy) |
| `?` (một ký tự) | `{a,b}` (mở rộng dấu ngoặc) |
| `[abc]` (lớp ký tự) | |

**Mức ưu tiên:** Khi cả `include` và `exclude` đều được thiết lập, `include` được áp dụng trước, rồi đến `exclude`. Một tài nguyên khớp chạm cả hai sẽ bị loại trừ.

**Trình chỉnh sửa trực quan:** `skillshare ui` → trang của một target → **Sửa bộ lọc** (**Đặt bộ lọc** khi nó chưa có bộ lọc nào).

📖 [Lệnh target](/docs/reference/commands/target#target-filters-includeexclude) · [Ví dụ hành vi lọc](/docs/reference/commands/sync#filter-behavior-examples) · [Cấu hình](/docs/reference/targets/configuration#include--exclude-target-filters)

## Xem thêm {#see-also}

- [Lọc skill](/docs/how-to/daily-tasks/filtering-skills) — hướng dẫn cách làm theo tình huống
