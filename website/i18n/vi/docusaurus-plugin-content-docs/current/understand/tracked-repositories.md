---
sidebar_position: 4
description: Cách các repo git được cài đặt với --track giữ thư mục .git của chúng để chia sẻ trong đội nhóm, bao gồm tiền tố gạch dưới, làm phẳng skill lồng nhau, tái tạo lại, cập nhật, branch tracking và phát hiện xung đột.
---

# Các tracked repo

Các repo Git được cài đặt với `--track` để chia sẻ trong đội nhóm và cập nhật dễ dàng.

:::tip Khi nào điều này quan trọng?
Tracked repo là cách các tổ chức phân phối skill dùng chung. Cài đặt một lần với `--track`, rồi cập nhật bằng một lệnh duy nhất. Thay đổi chảy từ repo của người duy trì tới mọi thành viên đội nhóm.
:::

## Tổng quan

Tracked repo là các repo git được clone vào source của bạn với thư mục `.git` của chúng được giữ lại. Điều này cho phép:

- **Chia sẻ trong đội nhóm**: Mọi người cài đặt cùng một repo
- **Cập nhật dễ dàng**: `skillshare update <name>` chạy git pull
- **Kiểm soát phiên bản**: Theo dõi bạn đang ở commit nào

```mermaid
flowchart TD
    GH["GitHub: team/shared-skills"]
    SRC["Source: _team-skills/"]
    GH -->|"install --track"| SRC
```

---

## Skill thông thường so với tracked repo

| Khía cạnh | Skill thông thường | Tracked Repo |
|--------|---------------|--------------|
| Source | Được sao chép tới source | Được clone kèm `.git` |
| Cập nhật | `install --update` | `update <name>` (git pull) |
| Tiền tố | Không có | Tiền tố `_` |
| Skill lồng nhau | Được làm phẳng | Được làm phẳng với `__` |

---

## Cài đặt một tracked repo {#installing-a-tracked-repo}

```bash
skillshare install github.com/team/shared-skills --track
skillshare sync
```

**Điều gì xảy ra:**
1. Repo được clone tới `~/.config/skillshare/skills/_team-shared-skills/`
2. Thư mục `.git` được giữ lại
3. Thư mục clone được thêm vào khối `.gitignore` được quản lý để nó ở lại cục bộ trên máy và không bị commit như một repo git lồng nhau
4. Toàn bộ repo được audit bảo mật bằng ngưỡng cài đặt đang hoạt động (`--threshold`, nếu không có thì `audit.block_threshold`, nếu không nữa thì mức của `audit.profile`)
5. Các skill lồng nhau được làm phẳng cho AI CLI

Nếu các phát hiện chạm ngưỡng, cài đặt bị chặn trừ khi `--force` được dùng. Một lượt quét không thể chạy cũng chặn nó, ngay cả với `--force`. Khi bị chặn, skillshare tự động gỡ repo đã clone; nếu dọn dẹp thất bại, lệnh báo cáo đường dẫn chính xác để dọn dẹp thủ công.

Một source có thư mục con, chẳng hạn `github.com/team/shared-skills/skills/pdf`, chỉ clone thư mục con đó (một sparse checkout), vẫn vào `_team-shared-skills`. Một repo có một tracked folder, nên track một thư mục con thứ hai của nó bị từ chối: lỗi hiển thị cách cài đặt skill đó mà không có `--track`. `--track --force` thay thế checkout bằng thư mục con mới và cảnh báo thư mục con nào nó loại bỏ. Để giữ nhiều skill từ một repo, hãy cài đặt chúng mà không có `--track`, ví dụ `skillshare install team/shared-skills --skill pdf,docx`.

---

## Tiền tố gạch dưới

Các tracked repo được thêm tiền tố `_` để phân biệt chúng với skill thông thường:

```
~/.config/skillshare/skills/
├── my-skill/           # Skill thông thường (không tiền tố)
├── code-review/        # Skill thông thường
└── _team-skills/       # Tracked repo (tiền tố gạch dưới)
```

Tên thư mục đến từ chủ sở hữu và repo (`_<owner>-<repo>`), nên `alice/skills` và `bob/skills` cài đặt thành `_alice-skills` và `_bob-skills` thay vì xung đột. Dùng `--name` để chọn một tên khác. Các repo bạn đã cài đặt trước đó giữ nguyên tên hiện tại của chúng.

Một tracked repo được cài đặt với `--into` nằm bên trong một thư mục, chẳng hạn `devops/_team-skills/`. Nó vẫn được coi là một repo: các skill của nó được nhóm dưới nó, `status` đếm chúng, và bạn cập nhật hoặc gỡ cài đặt nó dưới dạng `devops/_team-skills`. Thư mục có tên bắt đầu bằng `_` chỉ được coi là tracked repo nếu đó là bản sao Git hoặc nếu thư mục ở cấp cao nhất vẫn được ghi nhận là tracked repo nhưng đã mất dữ liệu Git. Các thư mục thông thường như `_drafts/` và `devops/_drafts/` vẫn là thư mục cục bộ.

---

## Skill lồng nhau & Tự động làm phẳng {#nested-skills--auto-flattening}

Các repo skill thường tổ chức skill trong thư mục. skillshare tự động làm phẳng chúng cho AI CLI:

```
SOURCE                              TARGET
(tổ chức của bạn)               (thứ AI CLI thấy)
────────────────────────────────────────────────────────────
_team-skills/
├── frontend/
│   ├── react/          ───►   _team-skills__frontend__react/
│   └── vue/            ───►   _team-skills__frontend__vue/
├── backend/
│   └── api/            ───►   _team-skills__backend__api/
└── devops/
    └── deploy/         ───►   _team-skills__devops__deploy/

• Tên tracked repo bắt đầu bằng _ (tên cục bộ cũng có thể như vậy)
• __ (gạch dưới kép) = dấu phân cách đường dẫn
```

### Tại sao tự động làm phẳng?

| Lợi ích | Mô tả |
|---------|-------------|
| **Tương thích AI CLI** | Hầu hết AI CLI mong đợi skill trong một thư mục phẳng, không phải thư mục lồng nhau |
| **Giữ lại tổ chức** | Giữ cấu trúc thư mục logic trong source trong khi đáp ứng yêu cầu của CLI |
| **Truy vết** | Tên đã làm phẳng hiển thị đường dẫn gốc (ví dụ: `_team__frontend__react` → đến từ `_team/frontend/react/`) |
| **Không cần công việc thủ công** | skillshare xử lý việc biến đổi tự động trong lúc sync |

**Bạn tổ chức, skillshare thích ứng.** Viết skill trong bất kỳ cấu trúc thư mục nào; chúng sẽ hoạt động ở mọi nơi.

:::tip
Tự động làm phẳng hoạt động cho **tất cả các skill**, không chỉ tracked repo. Bạn cũng có thể tổ chức skill cá nhân của mình trong thư mục. Xem [Tổ chức bằng thư mục](/docs/understand/source-and-targets#organize-with-folders-auto-flattening).
:::

Các thư mục target bên trong một tracked repo, chẳng hạn `.claude/skills/` hoặc `.agents/skills/`, thường chứa bản sao của các skill của repo, nên sync bỏ qua chúng. Ngoại lệ là một repo mà các skill duy nhất của nó nằm trong `.agents/skills/` ở gốc của nó: các skill đó được khám phá, nên `_psychopomp/.agents/skills/explainer-motion/` sync thành `_psychopomp__.agents__skills__explainer-motion`.

---

## Tái tạo lại sau một lần clone mới {#rehydrating-after-a-fresh-clone}

Các thư mục clone của tracked repo cố ý bị git bỏ qua vì chúng chứa thư mục `.git` riêng của chúng. Nếu bạn clone hoặc pull repo source skillshare của mình trên một máy mới, `.metadata.json` có thể đã khai báo các tracked repo trong khi thư mục clone `_team-skills/` vẫn còn thiếu.

Chạy install không đối số để tạo lại các bản clone tracked repo còn thiếu từ metadata:

```bash
skillshare install
skillshare sync
```

Đối với chế độ dự án, chạy:

```bash
skillshare install -p
skillshare sync -p
```

`status`, `check`, `update --all` và `doctor` báo cáo các bản clone tracked repo còn thiếu và gợi ý `skillshare install` thay vì âm thầm bỏ qua chúng.

### Tệp được đồng bộ mà không có `.git` {#files-without-git}

Nếu công cụ đồng bộ chỉ sao chép các tệp của tracked repo, hãy chạy lại `skillshare install -g` hoặc `skillshare install -p` cho dự án. Lệnh này kiểm tra bảo mật và so sánh các tệp với upstream hoặc commit trong lockfile của dự án. Nếu khớp, lệnh chỉ thêm `.git` và giữ nguyên các tệp. Các tệp bị Git bỏ qua, tệp hệ thống chưa được theo dõi như `.DS_Store` và `.skillignore.local` chưa được theo dõi ở thư mục gốc không ảnh hưởng đến phép so sánh.

Nếu có khác biệt, lệnh giữ nguyên thư mục và liệt kê tối đa 20 đường dẫn khác nhau, kể cả khi dùng `--force`. Hãy cập nhật repo trên máy có `.git` rồi đồng bộ lại trước khi thử lại.

---

## Cập nhật tracked repo

### Một repo

```bash
skillshare update _team-skills
skillshare sync
```

### Tất cả các tracked repo

```bash
skillshare update --all
skillshare sync
```

**Điều gì xảy ra:**
```text
Branch check → isolated candidate → git pull → audit → publish approved commit
```

Một repo được checkout trên một nhánh khác với nhánh nó ghi lại, hoặc trên một HEAD tách rời (detached), bị bỏ qua: pull sẽ hợp nhất upstream vào nhánh đó. Xem [update — Xử lý xung đột](/docs/reference/commands/update#handling-conflicts).

**Hành vi bảo mật trong lúc cập nhật:**
- Pull và audit chạy trong một ứng viên cô lập; các liên kết target hiện có tiếp tục đọc checkout đang hoạt động.
- Lựa chọn sparse-checkout và các mã băm toàn vẹn hiện có được giữ lại. Một symlink mà target của nó bị thiếu bên trong ứng viên, chẳng hạn một file gốc trỏ vào một thư mục mà sparse checkout loại trừ, được chấp nhận. Các liên kết thoát khỏi ứng viên, hoặc không thể phân giải vì một lý do khác chẳng hạn một vòng lặp, từ chối cập nhật dưới dạng lỗi quét. Một liên kết rời khỏi ứng viên hoặc đi vào thư mục `.git` của nó từ chối cập nhật ngay cả với `--skip-audit`, như nó từ chối một lần cài đặt đầu tiên.
- Việc chặn dùng ngưỡng đang hoạt động (mặc định là `audit.block_threshold`, nếu không đặt thì mức của `audit.profile`, hoặc ghi đè `--threshold`/`-T` theo từng lệnh).
- Trong chế độ TTY, `skillshare update` hỏi khi các phát hiện chạm ngưỡng; trong chế độ không phải TTY nó từ chối ứng viên trừ khi bị ghi đè.
- Từ chối hoặc lỗi quét để checkout đang hoạt động và metadata không thay đổi. `--force` không thể ghi đè lỗi quét; `--skip-audit` vô hiệu hóa việc quét.
- Phê duyệt xuất bản chính xác commit đã audit mà không có một lần pull upstream khác. Xuất bản không phải là một chuyển đổi nhiều file nguyên tử.

---

## Gỡ cài đặt

```bash
skillshare uninstall _team-skills
```

Đối với các checkout hiện có (bao gồm liên kết tới các checkout Git):

**Điều gì xảy ra:**
1. Kiểm tra các thay đổi chưa commit và dừng lại nếu tìm thấy bất kỳ thay đổi nào, hoặc nếu không thể đọc trạng thái git (`--force` ghi đè)
2. Chuyển thư mục vào trash (giữ 7 ngày)
3. Lần `sync` tiếp theo gỡ các symlink khỏi các target

Trong chế độ toàn cục, một tracked declaration được nêu tên tường minh mà không có checkout ở đây (vắng mặt, một thư mục thường, hoặc một liên kết tới một nơi không phải checkout) có thể bị gỡ mà không liên hệ source của nó, ngay cả khi source không thể truy cập. Chỉ bản ghi của nó và các chấp nhận audit bị gỡ: vật chiếm chỗ và `.gitignore` giữ nguyên không bị chạm tới, không kiểm tra Git nào chạy, và không gì đi vào trash. `trash restore` không thể hoàn tác việc gỡ này. Dùng tên `_` chuẩn hoặc đường dẫn đầy đủ đã ghi, chẳng hạn `skillshare uninstall devops/_team-skills -g`; dạng viết tắt có thể chọn một skill hoặc thư mục hiện có. Glob, `--all` và `--group` không chọn các khai báo không có checkout. Đối với chế độ dự án, xem [Skill không có thư mục](../reference/commands/uninstall.md#skills-without-a-folder).

Xóa một checkout bằng tay để lại khai báo toàn cục của nó. Để restore các checkout còn thiếu thay vì loại bỏ khai báo của chúng, hãy chạy `skillshare install -g` với các source có thể truy cập và các target trống. Nếu một lần `install` hoặc đối chiếu sau đó đi qua một thư mục thường hoặc liên kết được đi theo tới một nơi không phải checkout tại một đường dẫn đã khai báo, nó chuẩn hóa mục đó thành một bản ghi thông thường (`Tracked=false`); gỡ cài đặt thông thường khi đó chuyển vật chiếm chỗ vào trash. Các đường dẫn vắng mặt và các liên kết không được đi theo hoặc không khả dụng không được chuẩn hóa theo cách này.

`unlink` cũng quên các bản ghi cài đặt, chấp nhận audit và ghi đè target được giữ tại hoặc dưới tên liên kết đó; target của nó giữ nguyên không bị chạm tới. Trong chế độ dự án, các mục `config.yaml` và các ghim `skills.lock.json` ở lại, nên một lần `install -p` sau đó có thể cài đặt lại một skill đã khai báo nếu thư mục của nó bị thiếu, bao gồm vào một thư mục khác được liên kết dưới cùng tên.

---

## Chế độ dự án

Tracked repo cũng hoạt động trong chế độ dự án. Repo được clone vào `.skillshare/skills/` và thêm vào `.skillshare/.gitignore` (để lịch sử git của tracked repo không xung đột với git của dự án của bạn). Nhật ký dự án (`.skillshare/logs/`), trash (`.skillshare/trash/`), backup (`.skillshare/backups/`) và metadata cài đặt (`.skillshare/skills/.metadata.json`) cũng bị bỏ qua theo mặc định.

Cài đặt một tracked repo tự động ghi lại `tracked: true` trong `.skillshare/config.yaml`, nên các thành viên đội nhóm mới nhận được hành vi clone đúng qua `skillshare install -p`:

```yaml
skills:
  - name: _team-shared-skills
    source: github.com/team/shared-skills
    tracked: true
```

```bash
# Cài đặt tracked repo vào dự án
skillshare install github.com/team/shared-skills --track -p
skillshare sync

# Cập nhật qua git pull
skillshare update team-skills -p
skillshare sync

# Cập nhật cưỡng bức (loại bỏ các thay đổi chưa commit)
skillshare update team-skills -p --force

# Gỡ cài đặt
skillshare uninstall team-skills -p
```

**Cấu trúc thư mục:**

```
<project-root>/
└── .skillshare/
    ├── .gitignore           # Chứa: /logs/, /trash/, skills/.metadata.json, và skills/_team-skills
    └── skills/
        └── _team-skills/    # Tracked repo với .git/ được giữ lại
            ├── .git/
            ├── frontend/ui/
            └── backend/api/
```

Nếu bạn cố ý muốn commit nhật ký dự án, hãy thêm `!logs/` và `!logs/*.log` sau khối được quản lý trong `.skillshare/.gitignore`.

Các skill lồng nhau được tự động làm phẳng giống như chế độ toàn cục — `_team-skills/frontend/ui` trở thành `_team-skills__frontend__ui` trong các target.

---

## Tên tùy chỉnh

```bash
skillshare install github.com/team/skills --track --name acme-skills
# Được cài đặt thành: _acme-skills/
```

Các ràng buộc tên cho `--track --name`:
- Phải phân giải thành một tên thư mục tracked repo bắt đầu bằng `_`.
- Không được chứa dấu phân cách đường dẫn (`/`, `\`) hoặc duyệt lên thư mục cha (`..`).
- Tên không hợp lệ bị từ chối trước khi clone.

---

## Branch Tracking

Bạn có thể track một nhánh cụ thể của một repo:

```bash
skillshare install github.com/team/skills --track --branch frontend
```

Tracked repo clone và đi theo nhánh đã chỉ định. Các cập nhật qua `skillshare update` pull từ nhánh đó trong khi nó được checkout; nếu bạn chuyển checkout sang một nhánh khác, `update` bỏ qua repo cho tới khi bạn chuyển trở lại. Không có `--branch`, repo ghi lại nhánh mặc định của remote.

Để cài đặt cùng một repo trên nhiều nhánh, dùng `--name` để tránh xung đột tên:

```bash
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

Nhánh cũng hoạt động với các lần cài đặt thông thường (non-tracked):

```bash
skillshare install github.com/team/skills --branch develop --all
```

Nhánh được lưu bền vững trong metadata skill, nên `skillshare update` và `skillshare check` tự động dùng nhánh đúng.

Đối với các lần cài đặt có thể tái tạo, `--branch` cũng chấp nhận một thẻ (tag) hoặc một SHA commit:

```bash
skillshare install github.com/team/skills --branch v1.2.0 --all
skillshare install github.com/team/skills --branch 8f14e45 --all
```

Thẻ và SHA commit không thể kết hợp với `--track`: một tracked repo pull từ một nhánh, và một checkout tách rời không có gì để pull. Hãy ghim thẻ hoặc SHA bằng các lần cài đặt thông thường thay thế.

---

## Phát hiện xung đột

Khi nhiều skill dùng chung cùng trường `name`, sync kiểm tra xem chúng có thực sự nằm trên cùng một target sau khi các bộ lọc `include`/`exclude` được áp dụng hay không.

**Bộ lọc cô lập xung đột** — không gì được in ra; các skill không bao giờ tới cùng một target.

**Xung đột tới cùng một target** — cảnh báo có thể hành động:

```
! 1 duplicate skill names detected; those skills sync under their full path name
  ui                              _team-a/ vs _team-b/
  Rename one of them (its folder and the name in its SKILL.md) or adjust include/exclude filters
```

Cả hai skill vẫn tới target, dưới dạng `_team-a__ui` và `_team-b__ui`.

Với `target_naming: prefixed`, một tracked skill cũng có thể xung đột với một skill đã có tên có tiền tố của nó (`_alpha/prototype` trở thành `alpha-prototype`). Một tracked skill không thể đổi tên trong `SKILL.md`, nên sync gợi ý đổi tên skill còn lại hoặc track lại repo với `--name`.

**Thực hành tốt nhất** — đặt namespace cho skill của bạn hoặc dùng bộ lọc:

```yaml
# Lựa chọn 1: Đổi tên thư mục và tên trong SKILL.md của nó
name: team-a-ui

# Lựa chọn 2: Định tuyến bằng bộ lọc (cấu hình toàn cục)
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]
```

```yaml
# Lựa chọn 2: Định tuyến bằng bộ lọc (cấu hình dự án)
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

Xem [Bộ lọc target](/docs/reference/targets/configuration#include--exclude-target-filters) để biết cú pháp và ví dụ đầy đủ.

---

## Xem thêm

- [install](/docs/reference/commands/install) — Cài đặt với `--track`
- [update](/docs/reference/commands/update) — Pull các thay đổi mới nhất
- [check](/docs/reference/commands/check) — Xem các cập nhật khả dụng
- [Skill toàn tổ chức](/docs/how-to/sharing/organization-sharing) — Hướng dẫn chia sẻ trong đội nhóm
