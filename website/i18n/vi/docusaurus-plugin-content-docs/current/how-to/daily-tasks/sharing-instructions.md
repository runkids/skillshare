---
sidebar_position: 11
description: Cách dùng dashboard skillshare ui để xem và chỉnh sửa file hướng dẫn của từng công cụ, chuyển CLAUDE.md thành AGENTS.md và liên kết nhiều công cụ tới một AGENTS.md dùng chung.
---

# Dùng chung một AGENTS.md cho các công cụ của bạn {#share-one-agentsmd-across-your-tools}

Mỗi công cụ AI đọc hướng dẫn thường trực của nó từ file riêng. Claude Code đọc
`CLAUDE.md`, Gemini CLI đọc `GEMINI.md`, còn Codex và hầu hết các công cụ khác đọc
`AGENTS.md`, mỗi file nằm trong thư mục riêng của công cụ đó. Web dashboard (`skillshare ui`) hiển thị các
file này, cho phép bạn chỉnh sửa chúng và có thể cấp cho nhiều công cụ một `AGENTS.md` dùng chung.

Đây là tính năng của dashboard. Không có lệnh CLI riêng. Một `AGENTS.md` dùng chung
được lưu dưới dạng [extra](../../reference/commands/extras.md#single-file-extras), vì vậy
`skillshare sync extras` cũng giữ nó đúng vị trí.

Để dùng hướng dẫn dùng chung nhằm đọc một thư mục ghi chú bộ nhớ, hãy làm theo
[Hướng dẫn từng bước về Memory](./sharing-memory.md), kèm ảnh chụp màn hình từ lúc tạo cho tới
khi kết nối Claude và Codex.

## Xem một target đọc gì {#see-what-a-target-reads}

Mở một target từ **Targets**. Trang của target có một tab mang tên file mà target đó
đọc: **CLAUDE.md** cho claude, **GEMINI.md** cho gemini, **AGENTS.md** cho codex.
Tab hiển thị, từ trên xuống dưới:

- Đường dẫn và kích thước của file, kèm **Thay đổi vị trí** ([xem bên dưới](#change-which-file-a-target-reads)),
  **Chuyển đổi…** và **Lưu**.
- Một dòng ghi **Thứ tự đọc**: các file công cụ nạp, theo thứ tự nó nạp
  chúng, mỗi file được đánh dấu là đã nạp hay chưa (di chuột để xem `loaded`, `skipped` hoặc `missing`).
  Với claude, dòng này bao gồm các file Markdown trong `~/.claude/rules/` khi thư mục đó
  có file (thư mục rules trống không được liệt kê), cùng một ghi chú rằng
  claude không đọc `AGENTS.md` ở cấp người dùng. Ở chế độ toàn cục, cùng dòng đó kết thúc bằng
  **AGENTS.md dùng chung**: các file dùng chung mà target này sử dụng, và một liên kết để chọn chúng.
- Một trình chỉnh sửa cho file, với các tab **Chỉnh sửa** và **Xem trước**; **Xem trước** hiển thị
  Markdown, bao gồm cả các chỉnh sửa chưa lưu. Dòng dài sẽ tự xuống dòng. **Lưu** (hoặc ⌘S / Ctrl+S) backup
  file hiện tại trước, và tạo file nếu nó chưa tồn tại. Các dòng bắt đầu
  bằng `@` là import, và chỉ một số công cụ mở rộng chúng; các công cụ khác đọc chúng như
  văn bản thuần. Trình chỉnh sửa tô màu các dòng này và thêm một ghi chú ngắn cho biết công cụ nào
  mở rộng chúng.
- Cảnh báo. Windsurf chỉ đọc 6.000 ký tự đầu tiên của file rules toàn cục của nó.

![Tab CLAUDE.md của target claude: thứ tự đọc, trình chỉnh sửa và ghi chú import](/img/targets-instructions-tab.png)

Nếu file là một liên kết tới một `AGENTS.md` dùng chung, trình chỉnh sửa ở chế độ chỉ đọc. Chỉnh sửa nó
sẽ thay đổi mọi target dùng file dùng chung đó, vì vậy hãy chỉnh sửa file đó trên trang riêng của nó.
Một liên kết bạn tự tạo, chẳng hạn liên kết vào dotfiles của bạn, vẫn
chỉnh sửa được, và việc lưu sẽ ghi xuyên qua tới file mà nó trỏ tới.

skillshare biết các file hướng dẫn này:

| Target | File cấp người dùng | File dự án | Theo import `@` |
|--------|-----------------|--------------|---------------------|
| amp | `~/.config/amp/AGENTS.md` | `AGENTS.md` | Không |
| antigravity | `~/.gemini/GEMINI.md` (cùng file với gemini) | `AGENTS.md` | Không |
| antigravity-cli | `~/.gemini/GEMINI.md` (cùng file với gemini) | `AGENTS.md` | Không |
| claude | `~/.claude/CLAUDE.md`, cùng `~/.claude/rules/` | Nếu `CLAUDE.md`, `.claude/CLAUDE.md`, `CLAUDE.local.md` đều không tồn tại thì dùng `AGENTS.md` (luôn đọc `.claude/rules/`) | Có |
| cline | `~/.agents/AGENTS.md` (cùng file với universal), cùng `~/Documents/Cline/Rules/` | `AGENTS.md`, cùng `.clinerules/` | Không |
| codebuddy | `~/.codebuddy/CODEBUDDY.md`, cùng `~/.codebuddy/rules/` | `CODEBUDDY.md`, hoặc `AGENTS.md` khi không có `CODEBUDDY.md`, cùng `.codebuddy/rules/` | Có |
| codex | `~/.codex/AGENTS.md` | `AGENTS.override.md` được ưu tiên, nếu không có thì dùng `AGENTS.md` | Không |
| commandcode | `~/.commandcode/AGENTS.md` | `AGENTS.md` | Có |
| copilot | `~/.copilot/copilot-instructions.md` | `.github/copilot-instructions.md` và `AGENTS.md` | Không |
| crow | `~/.agents/AGENTS.md` (cùng file với universal) | `AGENTS.md` | Không |
| cursor | Không có: rules người dùng nằm trong cài đặt của Cursor | `AGENTS.md` | Không |
| deepagents | `~/.deepagents/agent/AGENTS.md` | `.deepagents/AGENTS.md` | Không |
| devin | `~/.config/devin/AGENTS.md` | `AGENTS.md` | Không |
| droid | `~/.factory/AGENTS.md` | `AGENTS.md` | Không |
| firebender | `~/.firebender/AGENTS.md` | `AGENTS.md` | Không |
| forgecode | `~/.forge/AGENTS.md` (`~/forge/AGENTS.md` nếu `~/forge` tồn tại) | `AGENTS.md` | Không |
| freebuff | `~/.AGENTS.md` (nếu không có thì đọc `~/.CLAUDE.md`) | `AGENTS.md` | Không |
| gemini | `~/.gemini/GEMINI.md` | `GEMINI.md` | Không |
| goose | `~/.config/goose/.goosehints` | `AGENTS.md` | Không |
| grok | `~/.grok/AGENTS.md`, cùng `~/.grok/rules/` | `AGENTS.md`, cùng `.grok/rules/` | Không |
| iflow | `~/.iflow/IFLOW.md` | `IFLOW.md` | Có |
| jazz | `~/.agents/AGENTS.md` (cùng file với universal) | `AGENTS.md` | Không |
| junie | `~/.junie/AGENTS.md` | `AGENTS.md` | Không |
| kiro | `~/.kiro/steering/AGENTS.md` | `AGENTS.md` | Không |
| omp | `~/.omp/agent/AGENTS.md` | `AGENTS.md` | Có |
| opencode | `~/.config/opencode/AGENTS.md` | `AGENTS.md` | Không |
| pi | `~/.pi/agent/AGENTS.md` | `AGENTS.md` | Không |
| pi-roam | `~/.config/pi/AGENTS.md` | `AGENTS.md` | Không |
| pochi | `~/.pochi/README.pochi.md` | `AGENTS.md` | Không |
| qoder | `~/.qoder/AGENTS.md`, cùng `~/.qoder/rules/` | `AGENTS.md`, cùng `.qoder/rules/` | Có |
| qwen | `~/.qwen/QWEN.md` | `QWEN.md` và `AGENTS.md` | Có |
| roo | `~/.roo/rules/AGENTS.md` | `AGENTS.md` | Không |
| rovodev | `~/.rovodev/AGENTS.md` | `AGENTS.md` | Không |
| universal | `~/.agents/AGENTS.md` | `AGENTS.md` | Không |
| verdent | `~/.verdent/VERDENT.md` | `AGENTS.md` | Không |
| vibe | `~/.vibe/AGENTS.md` | `AGENTS.md` | Không |
| warp | `~/.agents/AGENTS.md` (cùng file với universal) | `AGENTS.md` | Không |
| windsurf | `~/.codeium/windsurf/memories/global_rules.md` (6.000 ký tự đầu tiên) | `AGENTS.md` | Không |
| zed | `~/.config/zed/AGENTS.md` | `AGENTS.md` | Không |

Khi `XDG_CONFIG_HOME` hoặc biến thư mục riêng của một công cụ như `OPENCODE_CONFIG_DIR` được đặt, một số đường dẫn ở trên sẽ di chuyển, chẳng hạn `~/.config/opencode/AGENTS.md` của OpenCode và, với `CLAUDE_CONFIG_DIR`, `~/.claude/CLAUDE.md`; xem [Các target dưới `~/.config`](../../reference/targets/supported-targets.md#targets-under-config) và [Biến thư mục riêng của từng công cụ](../../reference/targets/supported-targets.md#tool-folder-variables).

Một [tài khoản thứ hai](../../reference/targets/configuration.md#agent-config-dir) của
Claude, Codex hoặc Pi đọc cùng file đó bên trong thư mục cấu hình riêng của nó, ví dụ
`~/.claude-work/CLAUDE.md`. Với mọi target khác, bạn
[cho skillshare biết nó đọc file nào](#tools-skillshare-doesnt-know).

## Các công cụ đọc skill qua universal {#tools-that-read-skills-through-universal}

Nhiều công cụ đọc skill từ `~/.agents/skills`, thư mục của target universal.
Codex và Goose dùng nó làm thư mục skill của chúng, và các công cụ như Gemini CLI, Pi và
OpenCode cũng đọc nó bên cạnh thư mục riêng của chúng. Nếu bạn sync skill tới chúng qua
universal và không thêm chúng làm target, chúng vẫn đọc file hướng dẫn riêng của chúng,
chứ không phải `~/.agents/AGENTS.md`: ví dụ, Codex đọc `~/.codex/AGENTS.md` và
Gemini CLI đọc `~/.gemini/GEMINI.md`.

Ở chế độ toàn cục, tab **AGENTS.md** của universal liệt kê các file nó quản lý ở
bên trái: file riêng của universal trước, rồi tới các công cụ này khi chúng đã được cài đặt, điều mà
skillshare nhận biết qua thư mục của chúng, chẳng hạn `~/.codex` hoặc `~/.gemini`. Mỗi hàng cho thấy
file đã tồn tại hay chưa. Chọn một hàng để xem và chỉnh sửa file riêng của nó; lựa chọn được
giữ trong URL dưới dạng `?tool=<name>`. Trong các hộp thoại
AGENTS.md dùng chung dưới **Extras**, chúng là một nhóm riêng sau các target của bạn và không được chọn sẵn; chọn một công cụ để kết nối file dùng chung tới nó. Vị trí file của chúng
không thể thay đổi, vì chúng không có mục target để lưu vị trí đó.
Một công cụ không được liệt kê có thể được thêm làm target riêng của nó.

Một số công cụ, chẳng hạn Cline và Warp Agent CLI, đọc chính `~/.agents/AGENTS.md`.
Codex, Gemini CLI và Pi đọc file riêng của chúng.

## Chuyển CLAUDE.md thành AGENTS.md {#convert-claudemd-to-agentsmd}

Nếu `~/.codex/AGENTS.md` trỏ đến `~/.claude/CLAUDE.md`, bảng điều khiển liệt kê Codex là công cụ đọc tệp này ngay cả khi bạn chưa cấu hình Codex. Vì Codex sẽ chỉ đọc được dòng nhập, bảng điều khiển vô hiệu hóa tùy chọn nhập cho tệp toàn cục này.

Nhấp **Chuyển đổi…** trên tab của target để nội dung của nó có thể được các công cụ khác đọc.
Nút xuất hiện khi file có nội dung để di chuyển và chưa phải là một
`AGENTS.md`. Hộp thoại xem trước mọi thay đổi trước khi bất cứ thứ gì được ghi, và mỗi
file nó thay đổi hoặc xóa đều được backup trước.

| Phương thức | Kết quả | Khả dụng |
|--------|--------|-----------|
| **Chuyển sang AGENTS.md, CLAUDE.md import nó** (khuyến nghị) | Nội dung chuyển sang `AGENTS.md`. `CLAUDE.md` chỉ giữ một dòng `@AGENTS.md` và các dòng chỉ claude hiểu | Các công cụ theo import `@` (claude) |
| **Đổi tên CLAUDE.md thành AGENTS.md** | `CLAUDE.md` bị xóa và claude đọc `AGENTS.md` thay vào đó | Chỉ trong dự án, cho một công cụ đọc `AGENTS.md` khi file riêng của nó bị thiếu. Bị từ chối khi `.claude/CLAUDE.md` hoặc `CLAUDE.local.md` tồn tại, hoặc khi `CLAUDE.md` dùng một `AGENTS.md` dùng chung (lần sync tiếp theo sẽ đưa `CLAUDE.md` trở lại) |
| **Sao chép sang AGENTS.md** | Cả hai file đều ở lại và được chỉnh sửa riêng, vì vậy chúng sẽ dần lệch nhau | Luôn luôn |

Tên file tuân theo target: với gemini, hộp thoại chỉ đề xuất **Sao chép sang
AGENTS.md**. Với phương thức đầu tiên, **Giữ các dòng @import trong CLAUDE.md**
được bật theo mặc định, vì các công cụ khác sẽ đọc các dòng đó như văn bản thuần.

Ở cấp người dùng, không công cụ nào khác đọc một `AGENTS.md` trong `~/.claude`. Vì vậy ở chế độ toàn cục,
phương thức đầu tiên cũng đề xuất **Biến nó thành một AGENTS.md dùng chung mà các target khác có thể dùng**,
vốn được bật theo mặc định:

- **Mới…**: đặt tên cho một `AGENTS.md` dùng chung mới; tên bắt đầu bằng tên của target,
  chẳng hạn `claude`. Nội dung chuyển vào đó và `CLAUDE.md` import nó.
- Một file dùng chung đã có: nội dung đi vào cuối file đó, và
  `CLAUDE.md` sau đó import nó.

Khi tắt tính năng dùng chung, nội dung đi tới `~/.claude/AGENTS.md` và `CLAUDE.md` nhận một
dòng `@AGENTS.md`.

Khi không có file dùng chung nào khác khả dụng, **Chuyển đổi…** chỉ hỏi tên mới; bộ chọn file dùng chung chỉ xuất hiện khi có một file khác để chọn.

## Dùng chung một AGENTS.md ở chế độ toàn cục {#share-one-agentsmd-in-global-mode}

Đi tới **Extras** và mở tab **AGENTS.md**. **AGENTS.md dùng chung mới** hỏi một
tên (chữ cái, chữ số, `-` và `_`) và nơi bắt đầu:

- **Trống** bắt đầu một file mới.
- **Dùng file hiện tại của claude** bắt đầu từ hướng dẫn riêng của một target đủ điều kiện. Skillshare backup bản gốc và kết nối target đó tới file dùng chung.

Mỗi file dùng chung được lưu tại `<extras source>/<name>/AGENTS.md`, mặc định là
`~/.config/skillshare/extras/<name>/AGENTS.md`.

Cách một target dùng một file dùng chung phụ thuộc vào việc nó có theo import `@` hay không:

- **Các target import** (claude, và các công cụ bạn đánh dấu là hỗ trợ `@import`) giữ
  nội dung riêng của chúng và có thể dùng nhiều file dùng chung cùng lúc. skillshare thêm một dòng cho mỗi
  file dùng chung bên trong một khối được quản lý ở đầu file và không bao giờ thay đổi
  bất cứ thứ gì ngoài khối. Claude không có `AGENTS.md` cấp người dùng, vì vậy khối này là
  cách nó đọc một file dùng chung:

  ```markdown title="~/.claude/CLAUDE.md"
  <!-- skillshare:instructions:begin -->
  @/Users/you/.config/skillshare/extras/personal/AGENTS.md
  <!-- skillshare:instructions:end -->

  Your own Claude-only instructions stay here.
  ```

- **Các target không hỗ trợ `@import`** đã có file riêng thì giữ lại file đó: văn bản dùng chung
  nằm trong một khối ở đầu file (`prepend`). Khi không có file, hoặc khi bạn chọn
  **Chỉ** file dùng chung, skillshare tạo một liên kết, hoặc một bản sao trên Windows không có Developer
  Mode và cho goose, vì goose bỏ qua liên kết tới một file nằm ngoài thư mục của nó.

Ở chế độ toàn cục, một file dùng chung tới mỗi target như sau:

```mermaid
flowchart LR
    S["AGENTS.md dùng chung"]
    C["claude<br/>CLAUDE.md"]
    X["codex<br/>AGENTS.md"]
    G["gemini<br/>GEMINI.md"]
    WIN["Windows target<br/>không có Developer Mode"]
    O["vị trí khác<br/>~/notes"]
    S -->|"dòng @import"| C
    S -->|symlink| X
    S -->|symlink| G
    S -->|copy| WIN
    S -->|"symlink / copy"| O
```

Tab liệt kê các file dùng chung ở bên trái, mỗi file kèm số target đọc nó.
Nhấp vào một file để hiển thị nó ở bên phải: đường dẫn của nó, một dòng cho biết ai đọc nó, và
nội dung của nó (một **Xem trước** đã hiển thị theo mặc định; chuyển sang
**Source** để xem văn bản thô).
Bên dưới dòng đó, file nào [cần bạn xử lý](#manage-one-shared-file) có thêm một dòng riêng kèm nút để sửa.
File đã chọn là một phần của URL
(`/extras?tab=instructions&file=<name>`), vì vậy một liên kết sẽ mở trực tiếp file đó.

**Chọn target** mở danh sách mọi target và thư mục:

![Ai đọc team?: danh sách có ô chọn cho mỗi target và một hình nhỏ cho biết file của nó sẽ chứa gì](/img/extras-agents-md-choose.png)

- Chọn một target để nó đọc file này, hoặc bỏ chọn để [restore](#restore-and-delete) nó.
  **Tất cả** chọn hoặc bỏ chọn mọi target và không động tới các thư mục. Khi bạn đang tìm kiếm, nó chỉ áp dụng cho các target đang hiển thị.
- Không có gì được ghi cho tới khi bạn chọn **Áp dụng**. Trước đó, hình nhỏ trong hàng cho biết file của
  target sẽ chứa gì: nội dung dùng chung, nội dung riêng của target, hoặc cả hai. Một ghi chú cho biết cái gì mất đi:
  **Xóa file**, hoặc **Không còn đọc** một file dùng chung khác.
- Target đã có file vẫn giữ nội dung của file đó. Để thay thế, nhấp vào hình và chọn **Chỉ** file dùng chung;
  file được backup trước.
- Nhấp vào hình, hoặc **⋯** trên một hàng bạn chưa thay đổi, để xem [target đọc
  những gì](#manage-one-shared-file) và đổi cách nó nhận file.
- Nếu một target thất bại, ví dụ vì file của nó không phải UTF-8, hàng của nó cho biết lý do và các target
  khác vẫn được ghi.

**Đường đọc**, bên cạnh **Chọn target**, vẽ cách các target đi tới file. Nhấp vào một ô để chỉ giữ lại đường đi của nó; với file dùng chung, **Mở** sẽ hiện ra để đi tới trang của file.

Một số target là trường hợp đặc biệt:

- antigravity đọc cùng `~/.gemini/GEMINI.md` như gemini. Khi cả hai đều là
  target, chúng dùng chung một hàng và thay đổi cùng nhau.
- cline, crow, jazz và warp đọc cùng `~/.agents/AGENTS.md` như universal. Khi universal
  cũng là một target, chúng dùng chung hàng của universal.
- cursor không được liệt kê: rules người dùng của nó nằm trong cài đặt của Cursor, không nằm trong một file.

Một file target ở chế độ liên kết hoặc `copy` chỉ có thể thuộc về một file dùng chung. Nó không thể đồng thời chứa
dòng import hoặc khối của một file dùng chung khác. Khi bạn chọn một target mà skillshare đã liên kết tới file dùng chung khác,
nó được chuyển sang file này, và hàng của nó cho biết nó không còn đọc file nào. Liên kết bạn tự tạo
cũng được thay thế sau khi backup.

## Quản lý một file dùng chung {#manage-one-shared-file}

Trong **Chọn target**, nhấp vào hình hoặc **⋯** của một hàng để mở xem target đó **đọc những gì**. Khi có vấn đề, phần trên cùng cho biết đó là gì.
Khi file còn chứa nội dung khác, ba hình cho biết nội dung dùng chung nằm ở đâu: **Ở trên cùng** nội dung riêng của target, **Ở cuối**, hoặc **Chỉ** file dùng chung.
Bên dưới là cách target nhận thay đổi **khi** file dùng chung **thay đổi**, kèm tên chế độ. Khi có hai chế độ
phù hợp, một chế độ được đánh dấu **Khuyến nghị**; hãy dùng chế độ đó nếu bạn không chắc. Phần cuối là chính file, đúng như target sẽ đọc, với
nội dung dùng chung được tô màu khi file còn chứa nội dung khác. **Áp dụng** ghi đúng những gì bạn thấy.

![claude đọc những gì: ba hình cho biết nội dung dùng chung nằm ở đâu, hai chế độ, và file](/img/extras-agents-md-reads.png)

| Chế độ | File target | Khả dụng |
|------|-------------|-----------|
| `import` | File riêng của bạn, với một dòng `@import` trong khối được quản lý. Các thay đổi đối với file dùng chung áp dụng ngay lập tức | Các target theo import `@` |
| `prepend` | File riêng của bạn, với nội dung của file dùng chung trong một khối được quản lý ở đầu file. Các thay đổi đối với file dùng chung được ghi ở lần sync tiếp theo; một khối được chỉnh sửa bằng tay hiển thị là `modified` cho tới khi bạn collect hoặc áp dụng lại nó | Luôn luôn |
| `append` | Cùng khối đó, ở cuối file của bạn | Luôn luôn |
| `symlink` | Một liên kết tới file dùng chung. Các thay đổi áp dụng ngay lập tức | Không có trên Windows không có Developer Mode |
| `copy` | Một bản sao của file dùng chung. Lưu file dùng chung trong dashboard sẽ cập nhật bản sao; sau khi chỉnh sửa file dùng chung ở nơi khác, hãy sync lại bằng **Sync** trên trang này | Luôn luôn |

![Extras › AGENTS.md: một file dùng chung, ai đọc nó, và nội dung của nó](/img/extras-agents-md-shared.png)

Khi liên kết file không khả dụng, dòng chữ bên cạnh `copy` giải thích Windows Developer Mode. Cảnh báo và lỗi hướng dẫn dùng ngôn ngữ của dashboard, với thông điệp tiếng Anh gốc làm phương án dự phòng cho các mã không xác định.

Một target mới được chọn dùng `import` nếu nó theo import `@`; nếu không thì dùng `prepend` khi file của nó đã có nội dung,
và `symlink` khi chưa có, hoặc `copy` cho goose và trên Windows không có Developer Mode. Một target dùng nhiều hơn
một file dùng chung chỉ có thể dùng `import`, `prepend` hoặc `append`; `import` chỉ được đưa ra cho
các target theo import `@`.

Khi bạn chuyển đổi giữa `import`, `prepend`, `append`, `symlink` và `copy` cho một target hoặc một vị trí khác, file trong hộp thoại cho thấy kết quả. Skillshare chỉ ghi sau khi bạn chọn **Áp dụng**. Trên trang target, **Thay đổi** giữ `prepend` hoặc `append` khi bạn chọn một file dùng chung khác.

Khi bạn chuyển sang một liên kết hoặc bản sao rồi quay lại `import`, `prepend` hoặc `append`, file giữ văn bản mới nhất của bạn bên ngoài khối được quản lý.
Việc thay đổi chế độ cũng loại bỏ những gì chế độ trước đã ghi: chuyển từ `import` sang
`prepend` bỏ dòng `@`, chuyển từ `prepend` hoặc `append` sang `import` bỏ
khối, và chuyển từ `copy` sang một chế độ khối sẽ dựng lại file riêng của bạn thay vì
giữ bản sao. File không bao giờ chứa cùng một file dùng chung hai lần. Chuyển đổi giữa
`prepend` và `append` di chuyển khối.

Goose bỏ qua liên kết tới một file nằm ngoài thư mục của nó, nên file goose ở chế độ `symlink`,
kể cả liên kết do phiên bản cũ tạo ra, sẽ hiển thị cảnh báo. Hãy chuyển nó sang `copy` trong
**Chọn target**.

Trên Windows, một target mà file của nó là một liên kết được tạo dưới dạng thư mục sẽ hiển thị một
cảnh báo: các công cụ không thể đọc nó. Chuyển nó sang `copy` (hoặc chạy
`skillshare sync extras`) sẽ sửa nó; xem
[Khắc phục sự cố Windows](../../troubleshooting/windows.md#agent-files-or-agentsmd-show-a-folder-icon-and-cant-be-read).

Nếu việc thay đổi chế độ thay thế một chỉnh sửa, dashboard báo backup. Chuyển lại sang `import` giữ nội dung riêng đã lưu gần nhất, bao gồm cả một file cố ý để trống.

| Trạng thái | Ý nghĩa |
|--------|---------|
| `synced` | Liên kết, bản sao, dòng import hoặc khối đã ở đúng vị trí |
| `modified` | Liên kết đã bị thay bằng một file thường khác, một bản sao được quản lý đã bị chỉnh sửa, hoặc một khối đã bị chỉnh sửa bằng tay ([xem bên dưới](#when-a-linked-file-is-edited)) |
| `drift` | File target tồn tại nhưng không liên kết tới file dùng chung, không còn dòng import, hoặc khối của nó bị thiếu hay cũ hơn file dùng chung |
| `not synced` | File target chưa tồn tại |
| `no source` | Chính file dùng chung bị thiếu |

Nếu một thư mục chiếm đường dẫn file target, hãy xóa hoặc đổi tên thư mục, rồi sync; việc sync không thay thế nó.

Khi một target đã kết nối ở trạng thái `drift` hoặc `not synced`, một dòng bên dưới **Chọn target** nêu tên nó
và có nút **Sync** restore các liên kết, bản sao, dòng import và khối của file này.

**Chỉnh sửa** mở file trong một trình chỉnh sửa lớn với các tab **Chỉnh sửa** và **Xem trước**. Bảng
bên cạnh liệt kê các target đọc file đã lưu ngay lập tức, và cảnh báo về các target
chỉ đọc một phần của một file dài. Nhấn ⌘S (Ctrl+S) để lưu. Phiên bản trước được
backup, và các target ở chế độ `copy` cũng nhận nội dung mới; thông điệp sau khi
lưu nêu tên chúng.

Menu **⋯** sao chép đường dẫn của file hoặc xóa file dùng chung.

### Restore và xóa {#restore-and-delete}

Restore một target đưa nó trở lại trạng thái trước khi file dùng chung được gắn vào. File hoặc symlink đã ở đó được đặt lại, hoặc file bị xóa nếu trước đó không có file nào.

Để restore một target, hãy bỏ chọn nó trong **Chọn target**. Hình của nó, và trang phía sau hình, cho thấy việc restore sẽ làm gì
trước khi bạn chọn **Áp dụng**:

- Theo mặc định, nội dung file sẽ có sau khi restore.
- Nếu trước đó không có file, **Xóa file**.
- Nếu trước đó file là một liên kết, liên kết mà nó đặt lại.
- Nếu bạn đã chỉnh sửa file sau khi gắn, một ghi chú rằng các chỉnh sửa đó không được restore;
  chúng được giữ dưới dạng một [backup drift](#backups).
Với một target import, chỉ dòng import của skillshare bị loại bỏ; một `CLAUDE.md` mà
skillshare tạo chỉ cho khối sẽ bị xóa khi nó trống. Chính file dùng chung
được giữ lại. Nếu target vẫn ở trạng thái `modified`, file đã chỉnh sửa trước tiên được giữ dưới dạng một
[backup drift](#backups).
Với một target `prepend` hoặc `append`, chỉ khối của file dùng chung này bị loại bỏ; các dòng riêng của bạn
và các khối của các file dùng chung khác vẫn ở lại. Một file skillshare tạo chỉ cho khối
sẽ bị xóa khi không còn gì khác trong đó. Một khối được chỉnh sửa bằng tay được giữ dưới dạng backup drift
trước. Nếu các dấu mốc của khối bị hỏng, ví dụ dấu mốc kết thúc đã bị xóa, việc
restore dừng lại và target vẫn kết nối cho tới khi bạn sửa các dấu mốc.

Xóa một file dùng chung loại bỏ nó khỏi cấu hình và restore mọi target đã dùng
nó. File vẫn ở trong thư mục extras.

Trên Windows, một junction gốc được tạo lại dưới dạng junction, mà không cần Developer Mode hay đặc quyền quản trị viên.

Khi một junction bạn tạo bị thay thế, cảnh báo hiển thị nơi nó từng trỏ tới.

## Các vị trí khác {#other-locations}

Một file dùng chung cũng có thể được ghi tới một nơi không phải là công cụ trong danh sách: một thư mục không phải target, chẳng hạn ghi chú hoặc một repo
dotfiles, hoặc một tên file khác, chẳng hạn `instructions.md`. Mỗi vị trí có một hàng riêng trong **Chọn target**. Thêm một vị trí làm cùng việc như
`skillshare extras <name> --add-target <dir> --as <file>`, và các vị trí được thêm bằng
lệnh đó cũng xuất hiện ở đây.

**Chọn target** → **Thư mục khác…** hỏi:

- **Thư mục**: một đường dẫn đầy đủ hoặc đường dẫn bắt đầu bằng `~`. Nó được tạo nếu bị thiếu.
- **Tên file**: để trống để dùng tên của file dùng chung, `AGENTS.md`.
- Nội dung dùng chung nằm ở đâu: **Ở trên cùng** nội dung của file, **Ở cuối**, hoặc **Chỉ** file dùng chung (mặc định).
- Cách file nhận thay đổi. Chế độ khuyến nghị được chọn sẵn: `symlink` cho toàn bộ file (`copy` cho `.goosehints`), và một khối
  (`prepend` hoặc `append`) khi đặt cạnh nội dung riêng của bạn. **Ở trên cùng** còn có `import`, chỉ hoạt động khi công cụ đọc file
  hỗ trợ `@import`; chế độ này được khuyến nghị cho `CLAUDE.md`. `symlink` không khả dụng trên Windows không có Developer Mode,
  nơi `copy` được dùng.

**Thêm và sync** ghi file ngay lập tức; không có gì được lưu nếu nó không thể được ghi.
skillshare từ chối một vị trí khi:

- Một thư mục chắn đường tại đường dẫn file đó. Hãy dùng tên file khác, hoặc di chuyển thư mục
  trước.
- File là file hướng dẫn riêng của một công cụ được liệt kê. Thay vào đó, hãy chọn công cụ đó trong
  **Chọn target**.
- File đã liên kết tới hoặc sao chép một file dùng chung khác. Hãy loại bỏ nó khỏi file dùng chung đó
  trước, hoặc dùng `import` trên cả hai.
- Thư mục đã là một vị trí của file dùng chung này. Hãy thay đổi chế độ của nó bằng **⋯** trên hàng của nó.

**⋯** trên hàng của nó hiển thị file, các chế độ và, khi có vấn đề, [vấn đề đó là gì](#manage-one-shared-file), giống như với target. Một vị trí ở trạng thái `drift` hoặc
`not synced` cũng được nêu tên trong dòng **Sync**. Bỏ chọn nó và chọn **Áp dụng** để đặt lại những gì file
chứa trước đó và đưa vị trí ra khỏi danh sách ([restore](#restore-and-delete)). Một vị trí `modified` có cùng
hai nút như một target, để collect chỉnh sửa hoặc ghi đè nó
([xem bên dưới](#when-a-linked-file-is-edited)).

Trong một dự án, mỗi vị trí có một thẻ riêng; xem
[File dùng chung trong một dự án](#shared-files-in-a-project).

## Khi một file đã liên kết bị chỉnh sửa {#when-a-linked-file-is-edited}

Nếu bạn hoặc một công cụ chỉnh sửa trực tiếp file của một target và liên kết bị thay bằng một file thường
với nội dung khác, trạng thái của nó trở thành `modified`. Một dòng bên dưới **Chọn target** nêu tên nó và
đưa ra hai lựa chọn. Mỗi lựa chọn hiển thị các dòng sẽ thay đổi trước khi ghi:

- **Giữ bản sửa**: chỉnh sửa đi vào file dùng chung, và mọi
  target dùng nó đều nhận thay đổi. File dùng chung hiện tại được backup trước.
- **Hoàn tác bản sửa**: file đã chỉnh sửa được giữ dưới dạng một
  [backup drift](#backups), và liên kết trở lại. Các target khác không bị ảnh hưởng.

Dù bằng cách nào, một lần restore sau đó vẫn đưa target trở lại trạng thái trước khi nó dùng
file dùng chung, chứ không phải phiên bản đã chỉnh sửa.

`skillshare sync extras` và **Sync** cũng áp dụng lại chế độ đã chọn cho một file `modified`
mà không hỏi. Chỉnh sửa được giữ dưới dạng backup drift trước, vì vậy hãy chọn **Giữ bản sửa**
trước khi sync nếu file dùng chung nên nhận nó.

Một `copy` được quản lý với nội dung đã chỉnh sửa cũng hiển thị `modified` và đề xuất cùng hai lựa chọn đó. **Hoàn tác bản sửa** hoặc **Sync** áp dụng lại chế độ đã chọn, vì vậy một target ở chế độ `copy` vẫn là một bản sao.

Một target `prepend` hoặc `append` ở trạng thái `modified` khi văn bản bên trong khối của nó không còn
khớp với những gì skillshare đã ghi. Ghi chú nêu tên khối, và các lựa chọn chỉ chạm tới
khối:

- **Giữ bản sửa**: văn bản của khối trở thành file dùng chung, và
  mọi target dùng nó đều nhận thay đổi. File dùng chung hiện tại được backup trước.
- **Hoàn tác bản sửa**: file đã chỉnh sửa được giữ dưới dạng một
  [backup drift](#backups), và khối được viết lại. Các dòng bên ngoài khối
  không bị thay đổi.

Không giống một liên kết hay một bản sao, một khối đã chỉnh sửa không bao giờ bị ghi đè bởi
`skillshare sync extras` hay **Sync**: việc sync dừng với một lỗi cho target đó cho tới khi bạn
chọn một trong hai.

## Thay đổi file mà một target đọc {#change-which-file-a-target-reads}

**Thay đổi vị trí** trên tab của một target mở một hộp thoại nơi bạn có thể thay đổi đường dẫn
và tên file target đọc, ví dụ `~/.claude/instructions.md` thay vì
`~/.claude/CLAUDE.md`. Đánh dấu **Công cụ này hỗ trợ @import** nếu công cụ theo các dòng
`@`. Cài đặt được lưu trên target dưới dạng
[`instructions`](../../reference/targets/configuration.md#target-instructions).
**Đặt lại về mặc định** quay lại file skillshare biết cho target đó.

skillshare từ chối thay đổi vị trí trong khi target dùng các file dùng chung; hãy chuyển
nó trở lại file riêng của nó trước. Các công cụ được liệt kê trên tab của universal không có
mục target, vì vậy vị trí của chúng không thể thay đổi.

Đường dẫn phải nêu tên một file; một thư mục đã tồn tại bị từ chối. **Thay đổi vị trí** bị vô hiệu hóa trong khi một file dùng chung đang được gắn.

## Các công cụ skillshare không biết {#tools-skillshare-doesnt-know}

Với một target không có file hướng dẫn đã biết, chẳng hạn một
[target tùy chỉnh](../../reference/targets/adding-custom-targets.md), tab hỏi
**Công cụ này đọc file hướng dẫn nào?**:

- Ở chế độ toàn cục, nhập một đường dẫn đầy đủ hoặc đường dẫn bắt đầu bằng `~/`.
- Trong một dự án, nhập một đường dẫn tương đối so với gốc dự án.

Đánh dấu **Công cụ này hỗ trợ @import** nếu công cụ theo các dòng `@`. Sau đó nó có thể dùng
nhiều file dùng chung cùng lúc, như claude. Cài đặt được lưu trên target dưới dạng
[`instructions`](../../reference/targets/configuration.md#target-instructions).
Bạn cũng có thể điền nó khi thêm công cụ bằng **Thêm target** → **Target tùy chỉnh**.

Dùng **Thay đổi vị trí** để cập nhật nó sau; hộp thoại cũng có **Loại bỏ cài đặt**.
Loại bỏ cài đặt không xóa file. skillshare từ chối thay đổi hoặc loại bỏ
vị trí trong khi target dùng các file dùng chung; hãy chuyển nó trở lại file riêng của nó
trước.

## Các file khác một công cụ đọc {#other-files-a-tool-reads}

Một số công cụ đọc nhiều hơn một file. Pi và oh-my-pi, ví dụ, thêm
`APPEND_SYSTEM.md` vào cuối prompt hệ thống mặc định của chúng, vì vậy các trang target của chúng
có một tab **APPEND_SYSTEM.md** bên cạnh tab file hướng dẫn. Nó chỉnh sửa file
theo cùng cách; việc lưu tạo nó nếu nó chưa tồn tại.

Để thêm một file khác, nhấp **+** ở cuối các tab và nhập tên của nó, chẳng hạn
`SYSTEM.md` hoặc `prompts/review.md`. Tên tương đối so với thư mục của công cụ, được hiển thị
ở phía trước ô nhập, và phải ở bên trong thư mục đó. Các file bạn đã thêm hiển thị **Do bạn thêm**
và một nút **Loại bỏ khỏi các tab**, nút này chỉ đưa tab đi; file vẫn ở lại và
công cụ vẫn đọc nó. Danh sách được lưu trên target dưới dạng
[`files`](../../reference/targets/configuration.md#target-files).

Một target hiển thị tối đa ba tab file, bao gồm cả file hướng dẫn. Phần còn lại đi
vào một menu **+N file nữa**; file bạn mở từ đó chiếm vị trí hiển thị cuối cùng.

**Dùng chung với Extras** mở **Extras** → **Thêm extra** đã điền sẵn cho file đó: một
extra một file với tên của file, nhắm tới thư mục của nó. Khi file đã được liên kết,
tab của nó hiển thị **Dùng chung · &lt;name&gt;** và **Xem trong Extras**, và việc lưu ghi
xuyên qua tới source dùng chung.

## Dự án {#projects}

Chạy `skillshare ui -p` trong dự án. Trong một dự án, mọi target đều đọc một
`./AGENTS.md` duy nhất được track cùng repo, vì vậy không có gì để dùng chung hay
sync. Tab **AGENTS.md** dưới **Extras** tạo hoặc chỉnh sửa file đó và hiển thị
liệu mỗi target có thể đọc nó hay không:

| Cách nó tới đó | Ý nghĩa |
|-------------------|---------|
| Đọc trực tiếp | File dự án của công cụ là `AGENTS.md`. copilot và qwen cũng đọc `AGENTS.md` cùng với file riêng |
| Đọc vì không có `CLAUDE.md` | claude dự phòng sang `AGENTS.md` |
| `CLAUDE.md` import nó | File riêng của công cụ có một dòng `@AGENTS.md` |
| `GEMINI.md` liên kết tới nó | File riêng của công cụ là một symlink tới `AGENTS.md` |
| `CLAUDE.md` tồn tại, vì vậy claude không đọc `AGENTS.md` | File riêng của công cụ che `AGENTS.md`. Với claude, `.claude/CLAUDE.md` và `CLAUDE.local.md` cũng che file này. Với codex, đó là `AGENTS.override.md` |
| Chỉ đọc `GEMINI.md` theo mặc định | Công cụ đọc file riêng của nó, file này không tồn tại |

Không có cách sửa tự động cho `AGENTS.override.md` của codex. **Thêm @AGENTS.md** thêm dòng
import vào đầu `CLAUDE.md` (sao lưu trước nếu đã có, tạo mới nếu chưa có), và **Thêm GEMINI.md**
tạo `GEMINI.md` dưới dạng một liên kết tới `AGENTS.md`.

Một dự án có một `AGENTS.md`, vì vậy nó không thể được chia thành các nhóm. Để giữ hướng dẫn cá nhân và
công việc tách biệt, hãy dùng các file dùng chung ở chế độ toàn cục.

Các tab target cũng hoạt động trong dự án. Ở đó thứ tự đọc hiển thị các file dự án,
và **Chuyển đổi…** cũng đề xuất **Đổi tên** cho claude.

Import ở chế độ dự án dùng các đường dẫn tương đối so với file target, vì vậy việc di chuyển repo giữ các import hoạt động.

### File dùng chung trong một dự án {#shared-files-in-a-project}

Để đặt cùng một file ở nhiều nơi trong repo, chẳng hạn `./.gemini/GEMINI.md`
và `./docs/ai/instructions.md`, hãy dùng **File dùng chung** ở cuối tab. Một
file dùng chung là một extra một file: bản sao duy nhất của nó nằm trong
`.skillshare/extras/<name>/` và được commit cùng dự án. **File dùng chung mới**
tạo nó, và mỗi thẻ liệt kê các vị trí của nó với **Thêm vị trí**, bộ chọn
chế độ, trạng thái và **Xóa**. Các chế độ hoạt động giống [Các vị trí khác](#other-locations), và các
nút cho file đã bị sửa là **Collect vào** và **Ghi đè bằng**. Khác biệt trong một
dự án:

- **Thư mục** tương đối so với gốc dự án; dùng `.` cho chính gốc. Một đường dẫn
  bên ngoài dự án, chẳng hạn `../notes` hoặc `~/notes`, bị từ chối.
- File riêng của một công cụ được phép, ví dụ `./CLAUDE.md` với `import`.
- Liên kết và import dùng các đường dẫn tương đối, vì vậy một bản clone của repo giữ chúng hoạt động.

File dùng chung chỉ xuất hiện ở đây, không xuất hiện trong tab **Thư mục & file**, tab này liệt kê các
extra một file khác. **Xóa** trong
menu của thẻ trước tiên restore mọi vị trí, rồi loại bỏ extra khỏi cấu hình;
file trong `.skillshare/extras/` được giữ lại.

## Backups {#backups}

skillshare backup một file trước khi nó thay thế, xóa, hoặc thay đổi nội dung
bạn đã viết. Thêm hoặc loại bỏ dòng import của chính nó không cần backup. Theo mặc định, 10
phiên bản gần nhất của mỗi file được giữ trong thư mục trạng thái của skillshare, dưới
`~/.local/state/skillshare/extras/backups/` trên macOS và Linux
(`$XDG_STATE_HOME/skillshare/extras/backups/` khi biến đó được đặt).

Restore dùng những gì đã ở đó khi file dùng chung được gắn, chứ không phải backup
mới nhất. Các chỉnh sửa mà Sync, Ghi đè hoặc Restore thay thế đi tới một thư mục `drift/`
riêng, `extras/backups/<id>/drift/`, trong đó `<id>` được suy ra từ đường dẫn của file
target. Restore không bao giờ đặt những thứ đó trở lại.

Để xem hoặc đặt lại bất kỳ phiên bản nào trong số này, mở **Cài đặt › Backup › Files** trong
dashboard, hoặc dùng [`skillshare backup files`](../../reference/commands/backup.md#file-history).
Mỗi phiên bản hiển thị lý do nó được lưu, chẳng hạn chuyển đổi thành `AGENTS.md` hoặc một
lần Ghi đè, và **Xem trước và restore** so sánh nó với file hiện tại trước.

Để biết cấu hình đằng sau các file dùng chung và các lệnh CLI cũng xử lý
chúng, xem [extra một file](../../reference/commands/extras.md#single-file-extras).
