---
sidebar_position: 3
description: Cách các sync mode merge, copy và symlink liên kết source tới các target, kèm ma trận quyết định, cách thay đổi chế độ của một target, dọn dẹp mục mồ côi và các extras sync mode.
---

# Các sync mode

Cách skillshare liên kết source tới các target.

:::tip Khi nào điều này quan trọng?
Chọn merge mode (mặc định) khi bạn muốn symlink theo từng skill và giữ lại các skill cục bộ trong target. Chọn copy mode khi bạn cần file thật thay vì symlink (tính di động, CI, hoặc sở thích cá nhân). Chọn symlink mode khi bạn muốn toàn bộ thư mục được liên kết và không cần skill cục bộ ở target.
:::

## Tổng quan

| Chế độ | Hành vi | Trường hợp sử dụng |
|------|----------|----------|
| `merge` | Mỗi skill được tạo symlink riêng lẻ | **Mặc định.** Giữ lại các skill cục bộ. |
| `copy` | Mỗi skill được sao chép thành file thật | Tính di động, môi trường CI/bị giới hạn (sandboxed), hoặc khi bạn thích file thật hơn symlink. |
| `symlink` | Toàn bộ thư mục là một symlink | Bản sao chính xác ở mọi nơi. |

## Ma trận quyết định (Trung lập)

Dùng bảng này để chọn dựa trên các ràng buộc của bạn, không phải tên thương hiệu target:

| Trục quyết định | `merge` | `copy` | `symlink` |
|---|---|---|---|
| Tương thích giữa các AI CLI khác nhau | Trung bình | Cao | Thấp–Trung bình |
| Chỉnh sửa một lần phản ánh ngay lập tức | Cao | Thấp (yêu cầu `sync`) | Cao |
| Mức dùng đĩa | Thấp | Cao | Thấp |
| An toàn trước việc vô tình xóa từ target | Cao | Cao | Thấp |
| Đơn giản trong vận hành | Trung bình | Trung bình | Cao |
| Lọc theo từng target (`include`/`exclude`) | Có | Có | Không |

Nếu bạn chưa chắc chắn, hãy bắt đầu với `merge` và chuyển các target cụ thể sang `copy` khi cần.

---

## Merge Mode (Mặc định)

Mỗi skill được tạo symlink riêng lẻ. Các skill cục bộ trong target được giữ lại.

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/                         ~/.claude/skills/
├── my-skill/        ────────►  ├── my-skill/ → (symlink)
├── another/         ────────►  ├── another/  → (symlink)
└── ...                         ├── local-only/  (được giữ lại)
                                └── .skillshare-manifest.json
```

**Ưu điểm:**
- Giữ các skill riêng cho target (không được sync)
- Trộn lẫn skill đã cài đặt và skill cục bộ
- Kiểm soát chi tiết
- Lọc include/exclude theo từng target
- Dọn dẹp mục mồ côi dựa trên manifest (gỡ an toàn phần dư không phải symlink sau khi gỡ cài đặt)
- Các liên kết mà công cụ khác đặt trong target được để yên: một liên kết cùng tên trỏ ra ngoài source và không có trong manifest được giữ lại và báo cáo là cục bộ (`sync --force` thay thế nó). Copy mode cũng giữ một liên kết như vậy

:::info Symlink tương đối trong chế độ dự án
Trong chế độ dự án (`-p`), các symlink được tạo dưới dạng **đường dẫn tương đối** (ví dụ: `../../.skillshare/skills/my-skill`) thay vì đường dẫn tuyệt đối. Điều này làm cho dự án có tính di động — di chuyển hoặc đổi tên thư mục và các symlink vẫn tiếp tục hoạt động. Trong chế độ toàn cục, đường dẫn tuyệt đối được dùng vì source và các target ở các vị trí khác nhau.
:::

**Khi nào sử dụng:**
- Bạn muốn một số skill chỉ có trong các AI CLI cụ thể
- Bạn muốn thử các skill cục bộ trước khi sync
- Bạn muốn một source nhưng các tập con skill khác nhau theo từng target

### Chiến lược lọc trong merge mode

`include` và `exclude` được đánh giá theo từng target theo thứ tự này:
1. `include` giữ lại các tên khớp
2. `exclude` gỡ khỏi tập đã giữ đó

Lựa chọn nhanh:
- Dùng `include` khi target chỉ nên nhận một tập con nhỏ
- Dùng `exclude` khi target nên nhận gần như mọi thứ
- Dùng `include + exclude` khi bạn cần một tập con rộng kèm các loại trừ tường minh

Hành vi khi rules thay đổi:
- Các mục đã sync trước đó liên kết tới source mà trở nên bị lọc ra sẽ bị gỡ ở lần `sync` tiếp theo
- Các thư mục cục bộ hiện có không phải symlink trong target được giữ lại

Xem [Cấu hình target](/docs/reference/targets/configuration#include--exclude-target-filters) để biết ví dụ đầy đủ.

---

## Copy Mode

Mỗi skill được sao chép thành file thật tới thư mục target. Một file `.skillshare-manifest.json` theo dõi skill nào được quản lý và tổng kiểm tra (checksum) của chúng, nên các skill cục bộ được giữ lại.

```
Source                          Target (cursor)
─────────────────────────────────────────────────────────────
skills/                         ~/.cursor/skills/
├── my-skill/        ────copy►  ├── my-skill/    (file thật)
├── another/         ────copy►  ├── another/     (file thật)
└── ...                         ├── local-only/  (được giữ lại)
                                └── .skillshare-manifest.json
```

### Tại sao dùng copy mode?

Ngay cả khi AI CLI của bạn xử lý symlink đúng cách, copy mode vẫn mang lại giá trị:

- **Thiết kế phòng thủ** — không phải AI CLI nào cũng đảm bảo hỗ trợ symlink, đặc biệt trên Windows nơi hành vi symlink thay đổi theo nền tảng và cấp quyền
- **Môi trường bị giới hạn (sandboxed)** — các pipeline CI nghiêm ngặt, container và thiết lập cách ly mạng (air-gapped) có thể không đi theo symlink qua các ranh giới hệ thống file
- **Sở thích của người dùng** — một số người dùng và đội nhóm đơn giản là thích file thật hơn symlink vì tính minh bạch và di động

**Ưu điểm:**
- Hoạt động ở mọi nơi — không yêu cầu AI CLI hay hệ điều hành hỗ trợ symlink
- Giữ lại các skill cục bộ (giống merge mode)
- Lọc include/exclude theo từng target
- Bỏ qua dựa trên tổng kiểm tra: các skill không thay đổi không bị sao chép lại

**Khi nào sử dụng:**
- AI CLI của bạn báo "skill not found" hoặc không thể đọc các skill đã symlink
- Bạn muốn đưa skill vào repo dự án (vendor) — copy mode trong chế độ dự án cho phép đội nhóm commit file skill thật vào git, nên đồng đội không cần cài đặt skillshare
- Bạn cần các thư mục skill tự chứa hoạt động mà không cần source trung tâm (thiết lập di động, pipeline CI, môi trường cách ly mạng)
- Bạn muốn cùng hành vi lọc như merge mode nhưng với file thật
- Các ứng viên đầu tiên phổ biến cho `copy`: `cursor`, `antigravity`, `copilot`, `opencode`

### Cách cập nhật hoạt động

Ở mỗi lần `skillshare sync`, tổng kiểm tra của mỗi skill trong source được so sánh với giá trị lưu trong manifest:

- **Cùng tổng kiểm tra** → skill bị bỏ qua (nhanh). Nếu một tệp trong đó được thêm hoặc bị bỏ quyền thực thi, sync sao chép lại skill, trừ khi skill có chứa symlink hoặc manifest của target được Git theo dõi. Hãy chạy `sync --force` cho các trường hợp đó
- **Tổng kiểm tra khác** → sync cập nhật một bản sao chưa chỉnh sửa. Nếu bản sao ở target đã bị chỉnh sửa hoặc không thể xác minh, sync giữ lại nó và nêu tên nó trong một cảnh báo. Dùng `skillshare diff` để kiểm tra các chỉnh sửa ngay cả khi source chưa thay đổi. Lưu mọi chỉnh sửa bạn cần trước khi dùng `--force`. Bản sao `prefixed` chưa chỉnh sửa từ v0.38.10 trở về trước cũng được cập nhật, trừ khi skill viết `name:` ở dạng mà sync không thể khôi phục, chẳng hạn kèm chú thích hoặc thẻ YAML. Hãy kiểm tra bản sao đó rồi chạy `sync --force` một lần.
- **`--force`** → tất cả các skill được quản lý bị ghi đè bất kể tổng kiểm tra
- **Liên kết hỏng trong một skill ở source** → sync bỏ qua skill đó kèm một cảnh báo nêu tên liên kết, giữ lại bản sao mà target đã có và sao chép các skill khác. Liên kết không thể đi theo vì lý do khác, chẳng hạn thiếu quyền, được xử lý tương tự. Trong khi có skill bị bỏ qua, sync cũng không dọn dẹp bản sao nào trong target đó và nêu tên những bản sao được giữ lại, vì một trong số đó có thể là bản sao cũ của skill bạn đã di chuyển. `--force` không thay đổi điều này; hãy sửa hoặc xóa liên kết.

### Vòng đời manifest

Cả merge mode và copy mode đều ghi `.skillshare-manifest.json` để theo dõi các skill được quản lý:

- **Merge mode**: ghi lại tên skill với giá trị `"symlink"` — dùng để cắt tỉa an toàn các thư mục thật mồ côi (ví dụ: phần dư của copy mode) sau khi gỡ cài đặt
- **Copy mode**: ghi lại tên skill kèm tổng kiểm tra SHA-256 — dùng cho sync tăng dần và phát hiện mục mồ côi
- Tự động bị gỡ khi chuyển sang symlink mode
- Nếu bị xóa thủ công, lần `sync` tiếp theo sẽ dựng lại nó

---

## Symlink Mode

Toàn bộ thư mục target là một symlink duy nhất tới source.

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/              ────────►  ~/.claude/skills → (symlink tới source)
├── my-skill/
├── another/
└── ...
```

**Ưu điểm:**
- Tất cả các target giống hệt nhau
- Đơn giản hơn để quản lý
- Không có symlink mồ côi

**Khi nào sử dụng:**
- Bạn muốn tất cả AI CLI có chính xác cùng các skill
- Bạn không cần skill riêng cho từng target

**Cảnh báo:** Trong symlink mode, xóa qua target là xóa source!
```bash
rm -rf ~/.claude/skills/my-skill  # ❌ Xóa khỏi SOURCE
skillshare target remove claude   # ✅ Cách an toàn để hủy liên kết
```

Source và target phải là các thư mục riêng biệt. `sync` từ chối một target là chính thư mục source trong mọi chế độ, và trong symlink mode cũng từ chối target chứa source, nằm bên trong source, hoặc chứa các file mà source liên kết tới. Xem [Lỗi thường gặp](../troubleshooting/common-errors.md).

---

## Thay đổi chế độ

### Theo từng target

```bash
# Chuyển sang copy mode (cho các AI CLI không đọc được symlink)
skillshare target cursor --mode copy
skillshare sync

# Chuyển sang symlink mode
skillshare target claude --mode symlink
skillshare sync

# Chuyển trở lại merge mode
skillshare target claude --mode merge
skillshare sync
```

Các bản sao chưa chỉnh sửa mà copy mode đã tạo được thay thế bằng liên kết trong lần sync đó, không cần `--force`. Mọi thứ khác được giữ lại cho tới khi bạn chạy `sync --force`: một thư mục bạn tự tạo (manifest không ghi lại nó) và một bản sao bạn đã chỉnh sửa, hoặc đã đặt một thư mục `.git` vào, sau khi copy mode tạo ra nó. Nếu cùng lần sync đó cũng thay đổi `target_naming`, tên mục sẽ đổi: bản sao chưa chỉnh sửa mang tên cũ bị gỡ như mục mồ côi, còn bản sao đã chỉnh sửa hoặc không thể xác minh được giữ lại.

Chuyển sang symlink mode thay thế toàn bộ thư mục target bằng một liên kết. Các liên kết và bản sao chưa chỉnh sửa mà skillshare đã tạo bị loại bỏ, và các file của riêng bạn di chuyển vào source. Nếu một file trong target khác với phiên bản của source, thuộc về một bản sao đã chỉnh sửa của một skill bạn đã di chuyển hoặc gỡ cài đặt kể từ đó, hoặc là một liên kết tới một thư mục bên ngoài source, sync dừng lại trước khi thay đổi bất cứ điều gì và nêu tên nó. Sao chép các chỉnh sửa của bạn vào source và sync lại, hoặc chạy `sync --force` để giữ phiên bản của source. Một liên kết mà source không có gì tương ứng phải bị gỡ thủ công. Một `name:` mà copy mode đã viết lại cho cách đặt tên `prefixed` không phải là một chỉnh sửa, trừ khi skill trong source đã thay đổi kể từ khi bản sao đó được tạo. Một thư mục `.git` trong một bản sao là file của riêng bạn: nó di chuyển vào source, và sync dừng lại nếu source có một thư mục như vậy tại vị trí đó.

Một thư mục agent đơn giản hơn: không gì trong đó di chuyển vào source. Lần sync tiếp theo thay thế nó bằng liên kết khi nó trống hoặc chỉ chứa các liên kết vào source và các bản sao chưa chỉnh sửa của các agent vẫn còn trong source. Một thư mục chứa bất cứ thứ gì khác vẫn giữ nguyên cho tới khi bạn chạy `sync agents --force`, lệnh này gỡ những gì trong đó. Một liên kết tới một thư mục khác cũng vẫn giữ nguyên cho tới lúc đó; `--force` chỉ thay thế liên kết.

Chuyển khỏi symlink mode thay thế liên kết tới toàn bộ thư mục source bằng một thư mục thật ở lần sync tiếp theo, đối với skill, agent và extras, không cần `--force`. Thư mục khi đó chỉ chứa các mục mà bộ lọc của bạn bao gồm, và source giữ nguyên như cũ. Một liên kết dẫn tới nơi khác ngoài source được giữ lại.

### Ghi đè theo từng target (khuyến nghị)

Bạn không cần một chế độ toàn cục cho mọi target. Một mẫu phổ biến là:

```yaml
mode: merge
targets:
  claude:
    path: ~/.claude/skills
    # kế thừa merge
  cursor:
    path: ~/.cursor/skills
    mode: copy
  codex:
    path: ~/.codex/skills
    mode: symlink
```

Dùng ghi đè theo từng target khi một target cần hành vi ưu tiên tương thích (`copy`) trong khi các target khác giữ phản ánh tức thì (`merge`/`symlink`).

### Chế độ mặc định

Đặt trong cấu hình cho các target mới:

```yaml
# ~/.config/skillshare/config.yaml
mode: merge  # hoặc symlink hoặc copy

targets:
  claude:
    path: ~/.claude/skills
    # kế thừa chế độ mặc định

  cursor:
    path: ~/.cursor/skills
    mode: copy  # file thật cho Cursor

  codex:
    path: ~/.codex/skills
    mode: symlink  # ghi đè mặc định
```

---

## Đặt tên target {#target-naming}

Kiểm soát cách các thư mục skill được đặt tên trong target khi dùng merge mode hoặc copy mode.

| Cách đặt tên | Hành vi |
|--------|----------|
| `flat` (mặc định) | Các skill lồng nhau được làm phẳng với dấu phân cách `__`: `frontend/dev` → `frontend__dev` |
| `standard` | Dùng trường `name` của SKILL.md: `frontend/dev` → `dev` |
| `prefixed` | Chỉ copy mode. Rules `standard`, ngoại trừ `name:` không cần khớp với thư mục, cộng thêm tên tracked repo ở phía trước: `_mattpocock-skills/skills/prototype` → `mattpocock-skills-prototype` |

Đặt toàn cục hoặc theo từng target:

```yaml
target_naming: standard    # mặc định toàn cục
targets:
  claude:
    skills:
      target_naming: flat  # ghi đè theo từng target
```

Hoặc qua CLI:

```bash
skillshare target claude --target-naming standard
skillshare sync
```

**Chế độ standard** tuân theo [đặc tả Agent Skills](https://agentskills.io/specification), đặc tả này yêu cầu trường `name` của SKILL.md khớp với tên thư mục cha. Tại gốc của một tracked repo, sync dùng tên skill cho thư mục target ngay cả khi bản checkout có tên khác. Ví dụ, `_tools/SKILL.md` với `name: review` được liên kết thành `review`. Một tên hợp lệ có tối đa 64 chữ cái thường (trong bất kỳ hệ chữ nào), chữ số và dấu gạch ngang đơn, và không bắt đầu hoặc kết thúc bằng `-`; dấu gạch dưới không được phép. Các skill có tên không hợp lệ bị cảnh báo và bỏ qua. Các skill dùng chung một tên sync dưới tên đường dẫn đầy đủ của chúng, như dưới `flat` (`_team-a__ui`, `_team-b__ui`), nên không skill nào bị loại bỏ. Trong trường hợp hiếm hoi khi một tên đường dẫn đầy đủ tự nó là tên của một skill khác, sync cảnh báo và bỏ qua skill đó. Một công cụ tải skill theo `name:` của chúng vẫn thấy hai skill `ui`, nên hãy đổi tên một skill (thư mục của nó và tên trong `SKILL.md` của nó) hoặc điều chỉnh bộ lọc để mỗi skill có tên riêng.

**Chế độ prefixed** dành cho các tracked repo phát hành các skill cùng tên. Dưới `standard` hai skill `prototype` từ các repo khác nhau dùng chung một tên, nên cả hai giữ tên đường dẫn đầy đủ của chúng; dưới `prefixed` mỗi skill bên trong một tracked repo trở thành `<repo>-<name>`, nên cả hai đều tới được công cụ. `<repo>` là thư mục tracked repo không có `_` ở đầu, viết thường, với mọi ký tự ngoài chữ cái hoặc chữ số (trong bất kỳ hệ chữ nào) được biến thành `-`. Tên có tiền tố được dùng cho thư mục và ghi vào `name:` trong `SKILL.md` đã sao chép; source không bao giờ bị thay đổi.

- Một tên đã bắt đầu bằng tên repo không bị thêm tiền tố lại: `_bmad/skills/bmad-ux` vẫn là `bmad-ux`.
- Các skill ngoài tracked repo giữ nguyên tên của chúng.
- `name:` của skill trong source phải tuân theo các rules đặt tên `standard`, nhưng không phải khớp với thư mục của nó, vì `name:` của bản sao được viết lại: một tracked repo tự nó là một skill (`_ooux` với `name: ooux`) sync thành `ooux`. Sync liệt kê các skill được đặt tên theo cách này. Một tên có tiền tố dài hơn 64 ký tự bị bỏ qua kèm cảnh báo, và các tên vẫn xung đột giữ tên đường dẫn đầy đủ của chúng như trong `standard`. Một tracked skill không thể đổi tên trong `SKILL.md`, nên sync khi đó gợi ý đổi tên skill còn lại hoặc track lại repo với `--name`.
- Để có tiền tố ngắn hơn, hãy track repo dưới một tên ngắn: `skillshare install <repo> --track --name mp` cho ra `mp-prototype`.
- Các liên kết tương đối tới các skill anh em (`../other-skill/`) không được viết lại, giống như `flat` trong copy mode.
- Tên trở thành thứ công cụ hiển thị; trong Claude Code đó là lệnh gạch chéo, ví dụ `/mattpocock-skills-prototype`.

`prefixed` cần copy mode vì các liên kết merge trỏ tới source, nơi `name:` không thể thay đổi. Một target phân giải thành `prefixed` trong merge mode hoặc symlink mode không đạt kiểm tra hợp lệ và bị sync bỏ qua. Khi một target mới sẽ kế thừa `prefixed` trong một mode không phải copy (một target dự án mặc định là merge), `target add` cấp cho nó copy mode. `target add` nói rõ khi nó làm vậy, và `status` cùng `doctor` gắn cờ một target phân giải thành `prefixed` mà không có copy mode trước khi bạn sync, và `target list` cũng vậy đối với các target trong `targets:`; cách sửa là `mode: copy` trên target, hoặc `projects.<root>.skills.mode: copy` cho một target mà một mục `projects:` mở rộng thành.

```yaml
targets:
  universal:
    skills:
      mode: copy
      target_naming: prefixed
```

**Chuyển đổi**: Chuyển đổi giữa `flat`, `standard` và `prefixed` đổi tên các mục được quản lý hiện có tại chỗ. Trong copy mode manifest ghi lại cách đặt tên nào đã tạo mỗi bản sao, nên một bản sao đã đổi tên được sao chép lại và `name:` của nó khớp với cách đặt tên mới, ngay cả khi source không thay đổi. Nếu một skill cục bộ đã chiếm tên mới, mục được quản lý cũ được giữ lại. Chuyển từ `prefixed` sang `flat` cũng đổi tên một skill mà `name:` của nó khác với thư mục của nó; `standard` bỏ qua skill đó và gỡ bản sao của nó, trừ khi đó là gốc của một tracked repo.

**Symlink mode**: `flat` và `standard` bị bỏ qua — toàn bộ thư mục được liên kết nguyên trạng. `prefixed` không đạt kiểm tra hợp lệ, như trên.

---

## So sánh các chế độ

| Khía cạnh | Merge | Copy | Symlink |
|--------|-------|------|---------|
| Skill cục bộ được giữ lại | ✅ Có | ✅ Có | ❌ Không |
| Tương thích symlink | ✅ Có | ❌ File thật | ✅ Có |
| Tất cả các target giống hệt nhau | ❌ Có thể khác | ❌ Có thể khác | ✅ Có |
| include/exclude theo từng target | ✅ Có | ✅ Có | ❌ Bị bỏ qua |
| Cần dọn dẹp mục mồ côi | ✅ Có | ✅ Có | ❌ Không |
| An toàn khi xóa | ✅ An toàn | ✅ An toàn | ⚠️ Thận trọng |
| Mức dùng đĩa | Thấp (symlink) | Cao hơn (bản sao) | Thấp (symlink) |

---

## Dọn dẹp mục mồ côi

Trong cả merge mode và copy mode, `sync` tự động cắt tỉa các mục mồ côi:

- **Symlink** trỏ tới các skill trong source đã xóa bị gỡ, trừ khi [thư mục source của chúng trống](/docs/reference/targets/configuration#empty-source-folders)
- **Thư mục thật** bị gỡ nếu chúng xuất hiện trong `.skillshare-manifest.json` (trước đây được skillshare quản lý), trừ khi copy mode đang bỏ qua một skill vì một liên kết không thể đi theo
- **Thư mục không xác định** không có trong manifest được giữ lại kèm cảnh báo (giả định do người dùng tạo). Điều này bao gồm các thư mục mà tên của chúng chỉ trông giống của skillshare (`_repo`, `group__skill`); `sync --force` gỡ những thư mục đó
- **Liên kết hoạt động trỏ ra ngoài source** được giữ lại, kể cả khi bạn đã thay thế một mục của skillshare bằng một liên kết như vậy. Trong merge mode và copy mode, `sync --force` chỉ thay thế một liên kết ngoài đang hoạt động khi một skill được chọn cần tên đó.
- **Liên kết hỏng trỏ ra ngoài source** bị gỡ nếu được ghi trong manifest. Đối với các liên kết hỏng không được ghi, merge mode cảnh báo và giữ chúng trừ khi bạn dùng `--force`. Copy mode để yên chúng.

Điều này có nghĩa là sau `uninstall` + `sync`, ngay cả phần dư không phải symlink (ví dụ: các thư mục còn lại từ một `copy` mode trước đó) cũng được dọn dẹp an toàn.

```
$ skillshare sync
✓ claude    5 linked · 2 local · 1 pruned
✓ cursor    3 copied · 2 up to date · 1 pruned
```

:::info Agent tuân theo cùng các chế độ
Cả ba chế độ (merge, copy, symlink) cũng áp dụng cho sync agent. Dọn dẹp mục mồ côi của agent, lọc include/exclude theo từng target, và chuyển đổi chế độ hoạt động giống hệt skill — khác biệt duy nhất là agent là các file `.md` đơn lẻ thay vì thư mục. [Các target nhận agent](/docs/understand/agents#supported-targets) tôn trọng cùng cài đặt `mode` trên khóa con `agents:` của chúng. Xem [Agent](./agents.md) để biết chi tiết.
:::

---

## Các sync mode của extras

Extras (các tài nguyên không phải skill như rules, lệnh, prompt) cũng dùng merge mode và copy mode. Mỗi extras target có thể chỉ định chế độ riêng:

```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules          # merge (mặc định): symlink theo từng file
      - path: ~/shared/rules
        mode: copy                     # copy: bản sao file thật
```

Hành vi giống các skill sync mode — merge tạo symlink theo từng file, copy tạo bản sao file thật.

:::note Windows không có Developer Mode
Merge mode liên kết các file đơn lẻ, điều mà Windows chỉ cho phép với Developer Mode. Không có nó, agent và extras trong merge mode được sao chép thay thế, và các bản sao đó được cập nhật và cắt tỉa như liên kết. Skill là thư mục, nên chúng được liên kết (bằng junction) trong cả hai trường hợp. Xem [Khắc phục sự cố Windows](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead).

Các file cục bộ giống hệt mà skillshare không sở hữu được giữ lại. Trong copy fallback, số đếm agent hiển thị chúng riêng dưới dạng `local preserved`, ví dụ `0/1 linked, 1 local preserved`.
:::

---

## Xem thêm

- [sync](/docs/reference/commands/sync) — Chạy sync để áp dụng thay đổi chế độ
- [target](/docs/reference/commands/target) — Thay đổi sync mode của một target
- [Source & Targets](./source-and-targets.md) — Kiến trúc cốt lõi
- [Cấu hình](/docs/reference/targets/configuration) — Cài đặt theo từng target
