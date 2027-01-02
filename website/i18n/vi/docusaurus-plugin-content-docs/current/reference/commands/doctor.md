---
sidebar_position: 1
description: Tài liệu tham chiếu cho skillshare doctor, lệnh kiểm tra môi trường và chẩn đoán sự cố thiết lập ở chế độ toàn cục hoặc dự án, liệt kê từng kiểm tra được thực hiện, các sự cố thường gặp và đầu ra JSON.
---

# doctor

Kiểm tra môi trường và chẩn đoán sự cố với thiết lập skillshare của bạn.

```bash
skillshare doctor
skillshare doctor -p        # Chế độ dự án (.skillshare/config.yaml)
skillshare doctor -g        # Buộc chế độ toàn cục
skillshare doctor --json    # Đầu ra JSON có cấu trúc cho CI
```

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 43 skills
✓ Agents       ~/.config/skillshare/agents · 2 agents
  Skillignore  not configured
✓ Links        supported
! Git          not initialized (recommended for backup)
✓ Integrity    27/27 skills verified

Targets
✓ claude    skills  merged · merge · 43 shared
✓           agents  synced · merge · 2/2 linked
✓ cursor    skills  merged · merge · 43 shared, 1 local
✓           agents  synced · merge · 2/2 linked
✓ gemini    skills  merged · merge · 43 shared
…
! gemini will see content from: universal
  ~/.agents/skills ← universal
  suggestion: …
…
✗ claude: 1 broken symlink: frontend__css-review
…

Extras
✓ rules     2 files · 2/2 targets OK
✓ commands  1 file · 1/1 targets OK
✓ team      1 file · 4/4 targets OK

Storage
  Backups      last 2026-09-28_12-41-50 · 10m ago
  Trash        1 item, 247 B · oldest under a day

✗ 6 errors, 4 warnings · 1.2s

Next
  skillshare sync  bring the targets up to date
```

Đối với tracked repos có biến thể agent, dòng Source hiển thị `N skills, M variants`: skill logic và bản sao vật lý. Kiểm tra `variant_routing` cảnh báo khi symlink mode phơi bày mọi biến thể thay vì chọn theo agent; hãy dùng merge mode hoặc sao chép để định tuyến có chọn lọc.

Tài liệu tham chiếu đi kèm (bundled references) dùng trình kiểm tra cấu trúc audit ở cả hai chế độ: kiểm tra bị thiếu hoặc không đầy đủ là cảnh báo, việc thoát khỏi gốc (root escapes) là lỗi. Các vô hiệu hóa trong `audit-rules.yaml` toàn cục/dự án được áp dụng. Mục JSON dùng `bundled_references` và bao gồm ID rule, file source, dòng và đoạn trích. Xem [kiểm tra tài liệu tham chiếu đi kèm](../../understand/audit-engine.md).

## Khi nào nên dùng {#when-to-use}

- Có thứ không hoạt động và bạn không biết tại sao
- Sau khi nâng cấp skillshare hoặc hệ điều hành của bạn
- Xác minh mọi target, git và symlink đều khỏe mạnh
- Bước chẩn đoán đầu tiên trước khi nộp báo cáo lỗi

## Lệnh kiểm tra gì {#what-it-checks}

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Skillignore  2 patterns, 1 skill ignored
✓ Links        supported
✓ Git          initialized with remote
✓ Integrity    12/12 skills verified

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
✓ codex     skills  merged · merge · 8 shared
✓ cursor    skills  copied · copy · 8 managed
✓           agents  synced · merge · 8/8 linked

Extras
✓ commands  3 files · 1/1 targets OK
✓ rules     4 files · 1/1 targets OK

MCP, hooks and plugins
✓ MCP          all 2 servers OK
✓ Hooks        all 1 hook in sync
  Plugins      none configured

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        empty

Version
✓ CLI          0.23.5
✓ Skill        0.23.5

✓ All checks passed · 0.4s
```

## Các kiểm tra được thực hiện {#checks-performed}

### Môi trường {#environment}

| Kiểm tra | Nó xác minh điều gì |
|-------|-----------------|
| Config | Kiểm tra tệp cấu hình có tồn tại và hợp lệ hay không. Các lỗi cấu hình ngăn đồng bộ như chế độ không hợp lệ hoặc thiếu đường dẫn đích xuất hiện trong `config_sync` của JSON. Nếu đích toàn cục trỏ đến chính thư mục nguồn của skill, hãy xem `targets`. |
| Source | Thư mục source tồn tại và đọc được |
| Agents | Thư mục source agent tồn tại (nếu được cấu hình) và đọc được |
| Skillignore | Các mẫu đang hoạt động của `.skillignore` (và `.skillignore.local`) và số skill bị bỏ qua |
| Source link | Một dòng cho mỗi symlink cấp đầu tiên hoặc junction Windows trong source skill. Với [`follow_source_links`](../targets/configuration.md#follow_source_links) tắt (mặc định): thông tin, `not followed by discovery; its contents are invisible to skillshare. Set follow_source_links: true to follow it`. Với nó bật: thông tin `followed as a directory (follow_source_links)`, hoặc cảnh báo `not followed: <reason>` (target bị thiếu, gốc source hoặc một thư mục cha, hoặc chồng chéo target sync) |
| Agents link | Một dòng cho mỗi symlink cấp đầu tiên hoặc junction Windows trong source agent trỏ tới một thư mục hoặc một nơi không tồn tại: thông tin, `not followed by agent discovery; its contents are invisible to skillshare`. [`follow_source_links`](../targets/configuration.md#follow_source_links) không áp dụng cho agent. Liên kết có tên `*.md` được tính là một agent và không có dòng nào. Trong `--json`, kiểm tra là `agents_source_links` |
| Leftovers | Chỉ hiển thị khi có: các thư mục ẩn `.skillshare-*` mà một lần cài đặt, cập nhật hoặc `collect` bị gián đoạn để lại trong source skill. Chúng không được liệt kê là skill, và `commit`, `push` cùng `pull` bỏ qua chúng. Doctor không bao giờ xóa chúng. Nó gợi ý `skillshare uninstall <folder>`, lệnh di chuyển chúng vào trash, hoặc đổi tên thư mục trở lại khi đó là bản sao duy nhất của skill. Trong `--json`, kiểm tra là `leftover_folders` |
| Lockfile | Chế độ dự án, chỉ hiển thị khi không đọc được `.skillshare/skills.lock.json`, chẳng hạn sau một xung đột hợp nhất. Đây là lỗi. Trong `--json`, kiểm tra là `lockfile` |
| Source logins | Chế độ dự án, chỉ hiển thị khi URL nguồn trong `config.yaml` hoặc `.skillshare/skills.lock.json` chứa thông tin đăng nhập, như các bản phát hành đến v0.38.10 đã ghi. Đây là cảnh báo có nêu tên các mục: hãy xóa thông tin đăng nhập khỏi URL trong từng tệp, và thu hồi mật khẩu hoặc token đã được commit. Trong `--json`, kiểm tra là `source_logins` |
| Agents | Chế độ dự án, chỉ hiển thị khi có vấn đề: lỗi khi không đọc được `.skillshare/agents.lock.json`, và cảnh báo cho tracked agent repo được `.skillshare/agents/.gitignore` nêu tên nhưng `config.yaml` thì không, khi repo đó chưa được cài ở đây. Trong `--json`, kiểm tra là `project_agents` |
| Hermes | Chế độ dự án có target `hermes` tại `.hermes/skills`, chỉ hiển thị khi có vấn đề: cảnh báo khi thư mục dự án không chứa `.git`, khi Hermes tắt `skills.project_discovery`, hoặc khi dự án không nằm trong `skills.trusted_project_dirs` của Hermes. Trong mỗi trường hợp, Hermes không nạp skill của dự án từ thư mục đó. Trong `--json`, kiểm tra là `hermes_project_skills` |
| Links | Hệ thống có thể tạo symlink |
| Git | Trạng thái repo và cấu hình remote của thư mục mà [`git_root`](./commit.md#git-root-scope) chọn. Cảnh báo về những gì `commit` và `push` từ chối: một `git_root` không phải phạm vi hợp lệ, một repo trong thư mục khác, và một thư mục con có `.git` riêng mà không bị bỏ qua cũng không phải submodule |

Kiểm tra source link áp dụng ở cả chế độ toàn cục và dự án. Gốc source được phân giải như trong khám phá (discovery); chỉ các mục cấp đầu tiên của nó được kiểm tra. Không có đầu ra source link nào được thêm khi không có liên kết nào. Mỗi liên kết cũng xuất hiện dưới dạng kiểm tra `undeclared_source_links` trong `doctor --json`, với trạng thái `info`, hoặc `warning` đối với một liên kết mà chính sách đã bỏ qua.

### Targets {#targets}

Mỗi target hiển thị các mục con cho **skill** và **agent** (khi agent được cấu hình):
- Skill: đường dẫn, chế độ sync, trạng thái sync, số lượng dùng chung/cục bộ
  - "N skills not synced" chỉ tính các skill mà `sync` sẽ đặt; những skill nó bỏ qua có chủ đích (một tên không hợp lệ dưới đặt tên `standard` hoặc `prefixed`) bị loại trừ
- Agent: chế độ sync, số lượng đã liên kết, phát hiện độ lệch. Trên Windows không có Developer Mode, `merge` hiển thị là `copy`; các bản sao được quản lý đã cập nhật được tính là đã liên kết. Các file cục bộ giống hệt mà skillshare không sở hữu được giữ lại. Trong dự phòng sao chép, số lượng agent hiển thị chúng riêng dưới dạng `local preserved`, ví dụ `0/1 linked, 1 local preserved`. Extension cho agent không tải được là một lỗi, vì `sync` thất bại với target đó.
- Không có symlink bị hỏng
- Target link bị hỏng: một thư mục skill, agent hoặc extras là, hoặc nằm dưới, một liên kết tới một nơi không tồn tại là một lỗi nêu tên liên kết và nơi đó, vì `sync` không thể dùng nó. Ở symlink mode, chỉ một liên kết phía trên thư mục mới được tính
- Kiểm tra skill trùng lặp cho các xung đột cục bộ không chủ đích:
  - Chế độ `merge`: bỏ qua (skill cục bộ là điều mong đợi)
  - Chế độ `copy`: bản sao được quản lý bằng manifest bị bỏ qua; chỉ các bản sao cục bộ xung đột bị cảnh báo
- Tên skill dùng chung: dưới đặt tên `standard` hoặc `prefixed`, hai skill mà một target sync dùng chung một `name:`. Sync đặt cho chúng tên đường dẫn đầy đủ, nhưng một công cụ tải skill theo tên có thể chỉ tải một, nên doctor cảnh báo và liệt kê chúng
- Bộ lọc include/exclude cho skill và agent: một mẫu glob không hợp lệ là lỗi. Một mẫu `include` không khớp với gì trong source, và một `exclude` loại bỏ mọi thứ `include` chọn (chẳng hạn `include: [tdd]` với `exclude: ["t*"]`), là cảnh báo nêu tên target, vì nó không nhận được gì từ chúng. `--json` báo cáo chúng dưới dạng kiểm tra `skills_filter_<target>` và `agents_filter_<target>`
- Một danh sách `include` với mẫu `exclude` chỉ gồm `*`, chẳng hạn `exclude: ["*"]`, là lỗi, vì sync từ chối target đó
- Đặt tên và chế độ: một target phân giải thành `prefixed` ngoài copy mode là lỗi, vì sync sẽ bỏ qua nó
- Gợi ý tương thích theo từng target ở cấp thông tin khi áp dụng được (ví dụ độ ưu tiên target: `cursor` → `antigravity` → `copilot` → `opencode`; không có gợi ý khi các target này vắng mặt)

### Chồng chéo đường dẫn {#path-overlap}

Doctor gắn cờ ba loại rủi ro skill trùng lặp trước khi chúng tới bộ chọn lúc chạy (runtime picker):

**`shared_target_paths`** — kích hoạt khi hai hoặc nhiều target đã bật phân giải tới cùng đường dẫn chính. Nguyên nhân thường gặp: bật cả `universal` và một công cụ ghi vào `~/.agents/skills` (ví dụ `warp`, `witsy`).

```text
! Shared path ~/.agents/skills ← universal, warp
```

Cách giải quyết: tắt skill cho một trong các target chồng chéo bằng `skillshare target <name> --skills=false`, hoặc cấp cho nó một thư mục riêng bằng cách đặt `skills.path` dưới target đó trong `config.yaml`.

Khi các target dùng chung một đường dẫn có bộ lọc `include` hoặc `exclude`, `mode`, hoặc `target_naming` khác nhau (bộ lọc và đặt tên không quan trọng khi cả hai target dùng mode `symlink`, mode liên kết toàn bộ thư mục), mỗi lần sync làm lại thư mục theo cách một target muốn và hoàn tác công việc của target kia, nên thư mục không bao giờ ổn định và `sync` cứ hiển thị cùng các thay đổi đang chờ. Doctor đánh dấu các trường hợp này và gợi ý tắt skill cho mọi target trừ một (`universal` khi nó là một trong số đó) thay vì loại bỏ một target:

```text
! Shared path ~/.agents/skills ← codex, universal (different settings, so they undo each other on every sync)
  suggestion: Keep universal syncing skills to ~/.agents/skills and stop the rest with `skillshare target codex --skills=false`.
```

`sync` in cùng các target đó kèm lệnh cần chạy, và trang Sync của dashboard có một nút dừng sync skill cho target cần loại bỏ, hoặc, đối với một target dự án, một liên kết để sửa dự án của nó. Các target dùng chung một đường dẫn với cài đặt giống hệt nhau giữ cách giải quyết ở trên.

Một target từ một dự án đã đăng ký (`<project>@<tool>`) không có công tắc skill riêng, vì cài đặt skill của một dự án bao phủ mọi target của nó. Đối với một target như vậy, lệnh chỉ loại bỏ công cụ đó khỏi dự án, `skillshare project edit <root> --target <other tools>`, hoặc tắt skill bằng `skillshare project edit <root> --no-skills` khi đó là target duy nhất của dự án.

Một dự án không khai báo skill nào vẫn có một target cho mỗi công cụ của nó, và mỗi lần sync dọn dẹp các skill mà các target khác liên kết vào thư mục đó. Khi nó dùng chung một thư mục, doctor cho biết điều đó thay vì "different settings", giữ lại target của dự án, và gợi ý dừng các target còn lại; thông điệp không còn cảnh báo về skill trùng lặp khi đó là loại đường dẫn dùng chung duy nhất.

**`cross_target_discovery`** — kích hoạt khi runtime của một target đã bật được ghi nhận là cũng quét một thư mục mà một target đã bật khác ghi vào. Ví dụ, một config còn sót lại từ thiết lập cũ vẫn trỏ `codex` tới `~/.codex/skills` cũ, trong khi `universal` ghi vào `~/.agents/skills` — nơi Codex cũng đọc. Bật cả hai khiến Codex thấy nội dung của universal chồng lên nội dung của chính nó.

```text
! codex will see content from: universal
  ~/.agents/skills ← universal
```

Cách giải quyết: bắt đầu bằng cách loại bỏ target quét (`codex` ở trên). Runtime của nó đã đọc thư mục dùng chung, và không công cụ nào khác bị ảnh hưởng. Xem trước bằng `skillshare target remove codex --dry-run`. Thay vào đó, loại bỏ bên ghi (`universal`) cũng ẩn các skill đó khỏi mọi công cụ khác đọc `~/.agents/skills`. Chỉ giữ cả hai target nếu target quét mang các skill mà bên ghi lọc bỏ, và chấp nhận các liệt kê trùng lặp trong bộ chọn lúc chạy.

OpenCode giữ một skill cho mỗi tên trên `~/.claude/skills`, `~/.agents/skills`, và thư mục của chính nó, nên một skill sync từ source tới cả hai thư mục tải một lần. Đối với `opencode`, kiểm tra chỉ cảnh báo về các skill nó tải từ thư mục của một target khác mà thiếu trong thư mục của chính OpenCode, và nêu tên chúng. Một skill có thể bị thiếu vì sync bỏ qua nó (qua `targets:`, include/exclude, hoặc một lần bỏ qua `target_naming: standard`) hoặc vì bạn giữ nó thủ công trong thư mục kia:

```text
! opencode loads 1 skill missing from its own folder, from: claude
  ~/.claude/skills ← claude: claude-only
```

Khi một bên ghi như `claude` dùng symlink mode và `opencode` thì không, thư mục của nó là chính source, nên kiểm tra không thể cho biết OpenCode nhận skill nào ở đó và hiển thị cảnh báo chung.

Cách giải quyết: khi mọi skill `opencode` nhận cũng đi tới thư mục nó đọc, hãy tắt sync skill của nó (`skillshare target opencode --skills=false`, hoặc công tắc **Sync skills to opencode** trên trang target của nó trong dashboard) để nó dùng skill của thư mục đó; gợi ý cho biết điều đó. Nếu không, hãy sync các skill đó tới `opencode` nữa. Dù thế nào, bạn cũng có thể đặt `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS=1` (hoặc `OPENCODE_DISABLE_EXTERNAL_SKILLS=1`, biến này cũng bỏ qua `.agents/skills`) ở nơi OpenCode chạy. skillshare chỉ thấy môi trường của chính nó: khi biến cũng được đặt ở nơi bạn chạy skillshare, `doctor`, `sync`, và dashboard coi thư mục đó là đã bỏ qua, và `doctor` ghi chú điều đó:

```text
opencode skips ~/.claude/skills: OPENCODE_DISABLE_CLAUDE_CODE_SKILLS is set in this environment
```

Nếu OpenCode khởi động với một môi trường khác, ví dụ từ một trình khởi chạy trên máy tính để bàn, hãy đặt biến ở đó nữa.

OMP (`omp`) cũng giữ một skill cho mỗi tên, trên `~/.agents/skills`, `.claude/skills` của một dự án và thư mục của chính nó, nên cùng kiểm tra áp dụng cho nó: nó chỉ cảnh báo về các skill nó tải từ thư mục của `universal` hoặc, trong một dự án, của `claude` mà thiếu trong thư mục của chính nó. OMP chỉ đọc `~/.claude/skills` khi cài đặt `skills.enableClaudeUser` của nó bật, điều này không phải mặc định, nên skillshare không tính thư mục đó.

JCode (`jcode`) cũng giữ một skill cho mỗi tên, trên `~/.agents/skills`, `.agents/skills` và `.claude/skills` của một dự án, và thư mục của chính nó, nên cùng kiểm tra áp dụng: nó chỉ cảnh báo về các skill JCode tải từ thư mục của `universal` hoặc, trong một dự án, của `claude` mà thiếu trong thư mục của chính nó.

`shared_target_paths` so sánh các đường dẫn đã cấu hình. Nó cũng đi theo các liên kết, và báo cáo các target có cài đặt khác nhau gặp nhau trong một thư mục theo cách đó. `cross_target_discovery` cũng đọc bảng `also_scans` tích hợp sẵn, và đối với `opencode`, `omp`, `claw` và `jcode`, các skill mỗi target nhận.

Ở chế độ toàn cục, `cross_target_discovery` cũng kiểm tra các target của mỗi [dự án đã đăng ký](./project.md) so với các thư mục công cụ của chúng đọc trong dự án đó: `app@goose` đọc `.claude/skills` mà `app@claude` ghi. `sync` toàn cục và dashboard cũng tính các chồng chéo này. Các công cụ dùng chung một thư mục là một target; nó đọc những gì mỗi công cụ trong số đó đọc, và chỉ được tính là giữ một skill cho mỗi tên khi mọi công cụ đều vậy. Gợi ý của nó loại bỏ công cụ khỏi dự án, như mô tả ở trên, vì target của một dự án không thể bị loại bỏ riêng lẻ.

**`cross_scope_skill_names`** — kích hoạt khi một thư mục dự án cấp cho một công cụ một skill dưới cùng tên (thư mục của nó hoặc `name:` của nó) như một skill khác trong một thư mục toàn cục mà công cụ đó cũng đọc, chẳng hạn `~/.claude/skills` và `.claude/skills` của một dự án. skillshare ghi cả hai. Skill nào công cụ tải là quy tắc riêng của công cụ, nên một sửa đổi đối với một bản sao có thể không phải bản chạy. Ở chế độ toàn cục, kiểm tra so sánh [dự án đã đăng ký](./project.md) với các target toàn cục; `doctor -p` so sánh dự án với config toàn cục và bỏ qua kiểm tra khi không có config nào. Một skill sync tới cả hai phạm vi, hoặc một bản sao giống hệt, không bị báo cáo. Các target ở symlink mode bị bỏ qua. Một [target tài khoản](../targets/configuration.md#agent-config-dir) được kiểm tra dưới tên riêng của nó: nó đọc các thư mục của Agent của nó, với thư mục skill của thư mục config riêng của nó thay cho tài khoản mặc định, và cùng các thư mục dự án.

```text
! app@claude: project skill team/review and global skill review (claude) share the name review; claude reads both folders and may load only one of them
```

Cách giải quyết: đổi tên một trong mỗi cặp (thư mục của nó và `name:` trong SKILL.md của nó), hoặc giữ một trong số chúng ra khỏi thư mục đó bằng bộ lọc include/exclude.

**`project_git_exclude`** — chạy ở chế độ toàn cục khi một [dự án đã đăng ký](./project.md) bật [`git_exclude`](./project.md#git-exclude). Nó cảnh báo về một thư mục dự án không nằm trong một cây làm việc Git, và về một đường dẫn đã bàn giao mà repo đã theo dõi, điều mà `info/exclude` không thể ẩn. Không có dự án như vậy, kiểm tra không chạy.

```text
! Git exclude: ~/work/shop-web: the repository tracks AGENTS.md, so git status still shows changes to it
```

Cách giải quyết: dừng theo dõi file (`git rm --cached`) nếu nó không nên được commit, hoặc giữ nó và chấp nhận rằng thay đổi của nó hiển thị trong `git status`.

**`hermes_project_skills`** — chạy ở chế độ dự án khi dự án có target `hermes` đang bật skill. [Hermes](../targets/supported-targets.md#hermes) chỉ nạp skill của một dự án từ thư mục chứa `.git`, và chỉ sau khi thư mục đó được tin cậy, nên một lần sync báo `linked` vẫn có thể khiến Hermes không có gì. Kiểm tra này đọc `config.yaml` trong thư mục home của Hermes (`HERMES_HOME`, hoặc `~/.hermes`). Thư mục dự án không có `.git` luôn bị cảnh báo. Hai cảnh báo còn lại không báo gì ở những trường hợp skillshare không thể biết Hermes đọc gì: khi thư mục đó không tồn tại hoặc không đọc được tệp, khi một hồ sơ Hermes khác `default` đang hoạt động hoặc `HERMES_DATA_DIR_SUFFIX` được đặt, trên Windows không có `HERMES_HOME`, và khi danh sách tin cậy chứa đường dẫn tương đối. Toàn bộ kiểm tra được bỏ qua khi target có đường dẫn skill riêng và khi dự án chính là thư mục home của bạn.

```text
! hermes: this project is not in skills.trusted_project_dirs of ~/.hermes/config.yaml, so Hermes does not load its skills
  suggestion: Run `hermes skills trust` in this project (Hermes 0.20.3 or later; earlier releases read no project skills).
```

### Phiên bản {#version}

- Phiên bản CLI
- Phiên bản skill skillshare, kèm cảnh báo khi một skill mới hơn được xuất bản (`skillshare upgrade --skill`) hoặc khi `.skillignore` vô hiệu hóa nó (`skillshare enable skillshare`)
- Kiểm tra các bản cập nhật khả dụng

### Cài đặt trùng lặp {#duplicate-installs}

Cảnh báo khi một skill được cài đặt nhiều lần từ cùng repo và đường dẫn, từ bất kỳ nhánh nào, ví dụ một lần ở cấp cao nhất và một lần vào một thư mục nhóm. Mỗi bản sao có thư mục và tên riêng, nên mọi bản sao sync tới mọi target, và một exclude target viết cho tên của một bản sao sẽ bỏ sót các bản còn lại.

```text
! Duplicates   3 skills are installed twice from the same repo and path
               skills/grill-me     matt-pocock/grill-me, grill-me
               skills/tdd          matt-pocock/tdd, tdd
               skills/write-a-prd  matt-pocock/write-a-prd, write-a-prd
               from github.com/mattpocock/skills; every copy syncs to every target
```

`skillshare disable` được gợi ý giữ lại bản sao đầu tiên của mỗi skill, một bản bên trong một thư mục khi có. Các bản sao bị vô hiệu hóa, tracked repos và skill cục bộ không được tính, nên cảnh báo biến mất khi một bản sao của mỗi skill còn được bật. Trang Skills của dashboard đưa ra cùng lựa chọn cho mỗi skill và có thể so sánh file của các bản sao trước.

### Tính toàn vẹn của skill {#skill-integrity}

Đối với skill đã cài đặt có metadata hash file, doctor xác minh không file nào bị can thiệp kể từ khi cài đặt:

- So sánh hash SHA-256 hiện tại với hash đã lưu
- Báo cáo file đã sửa, bị thiếu và được thêm cho mỗi skill
- Skill cục bộ (không trong `.metadata.json`) bị bỏ qua âm thầm — điều này là mong đợi
- Skill đã cài đặt có metadata nhưng thiếu `file_hashes` bị gắn cờ kèm tên của chúng

```text
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified, 1 missing
!              1 skill missing file hashes: _old-repo__legacy-skill
```

### Extras {#extras}

Khi extras được cấu hình, xác minh:
- Cài đặt của mỗi extra hợp lệ (chế độ, `flatten`, `as`) và không có hai extra nào nhận cùng một file
- Thư mục source tồn tại cho mỗi extra
- Thư mục target truy cập được
- Symlink bị hỏng trong mỗi directory target (lỗi)
- File khác với source, như `skillshare diff` báo cáo chúng. Với target có `flatten` hoặc `extension`, doctor chỉ hiển thị trạng thái chung, giống như `skillshare extras list`.

```text
✗ rules     → ~/.claude/rules: broken symlink gone.md
!           → ~/.claude/rules: 1 file out of sync: a.md missing in target
```

### MCP

Chạy phần tĩnh của [`mcp check`](./mcp.md): các biến môi trường được tham chiếu đã được đặt, `command` phân giải trên `PATH`, một gói hoặc image được khởi chạy bởi `npx`, `uvx`, `pipx run`, `docker run` hoặc `podman run` có phiên bản được ghim, client rules chấp nhận máy chủ, và mọi mục đã được sync. Doctor không phân giải host hoặc khởi động máy chủ; hãy chạy `skillshare mcp check` hoặc `skillshare mcp check --live` cho việc đó. Một máy chủ bạn đã xóa nhưng vẫn còn trong tệp của Agent là cảnh báo cho đến khi `skillshare sync mcp` xóa nó, hoặc là lỗi khi mục đó đã bị sửa ở đó và sync từ chối xóa. Hiển thị `info` khi không có máy chủ nào được cấu hình và không còn máy chủ nào cần xóa.

```text
✗ MCP          docs: command no-such-mcp-binary was not found on PATH
!              docs → claude: not synced yet; run skillshare sync mcp
!              old → claude: not synced yet; the next sync removes it from this Agent
```

### Hook {#hooks}

Xem trước `skillshare sync hooks` mà không ghi. Một lần xem trước thất bại là lỗi. Các mục mà sync vẫn sẽ thêm, cập nhật hoặc loại bỏ, xung đột với hook gốc, và cảnh báo tư vấn (chẳng hạn một tên sự kiện mà Agent không ghi nhận) là cảnh báo. Hiển thị `info` khi không có hook nào được cấu hình.

```text
! Hooks        bash-log → claude: not synced (add)
```

### Plugin {#plugins}

Xem trước plugin sync. Một lần cài đặt source cục bộ bị thiếu hoặc một ref dùng chung đã thay đổi
có thể yêu cầu lấy source để dựng bản xem trước. Binding bị chặn,
binding bị bỏ qua (bao gồm **Import required on this machine**), và việc cài đặt hoặc dọn dẹp đang chờ
là cảnh báo. Việc đọc cũ lưu gợi ý di chuyển cục bộ
mà không thay đổi YAML dùng chung. Kiểm tra một source không thay đổi để tìm bản phát hành mới vẫn nằm
trong `skillshare plugin check`. Hiển thị `info` khi không có gói nào được cấu hình.

Nếu một source plugin không lấy được, doctor báo cáo lỗi cho plugin đó và vẫn liệt kê các kết quả còn lại.

### Khác {#other}

- Skill không có file `SKILL.md`
- Kiểm tra trường `targets:` ở cấp skill (cảnh báo về tên target không xác định)
- Dấu thời gian backup gần nhất (chế độ toàn cục)
- Trạng thái trash (số mục, tổng kích thước, tuổi mục cũ nhất)
- Giới hạn liệt kê skill (chế độ toàn cục): một lỗi khi nhật ký `listing/pending.json` hoặc bản ghi `listing/state.json` dưới thư mục trạng thái không đọc được, điều này ngăn mọi `sync` toàn cục ghi [khóa liệt kê](./sync.md#skill-listing-limits) của các Agent cho đến khi nó được sửa; nếu không, số khóa skillshare đã ghi, khi nó đã ghi bất kỳ khóa nào
- Symlink bị hỏng trong các target. Target link phía sau một source link mà target của nó không khả dụng (một ổ đĩa chưa gắn) được báo cáo riêng dưới dạng cảnh báo, `N links behind an unavailable source link, kept until it is back`, không có gợi ý dọn dẹp: `sync` giữ chúng có chủ đích, và kiểm tra `broken_symlinks` là `warning` thay vì `error` trong `doctor --json`. Liên kết vào một [thư mục source trống](../targets/configuration.md#empty-source-folders) cũng là cảnh báo, vì `sync` giữ chúng.

:::note Chế độ dự án
Khi một dự án có `.skillshare/config.yaml`, `skillshare doctor` tự động chạy ở chế độ dự án.

Trong chế độ dự án:
- Kiểm tra config/source dùng `.skillshare/config.yaml` và `.skillshare/skills`
- Trạng thái trash dùng `.skillshare/trash`
- Backup hiển thị `not used in project mode`
:::

## Sự cố thường gặp {#common-issues}

### "Needs sync"

Chế độ target đã thay đổi nhưng chưa được áp dụng:

```bash
skillshare sync
```

### "Not synced"

Một skill target phải có chưa ở đúng vị trí (ví dụ sau khi cài đặt skill mới):

```bash
skillshare sync
```

### "Has uncommitted changes"

Tracked repo có thay đổi cục bộ:

```bash
cd ~/.config/skillshare/skills/_team-repo
git status
# Commit hoặc loại bỏ thay đổi
```

### "Broken symlink"

Một skill đã bị loại bỏ khỏi source nhưng symlink vẫn còn:

```bash
skillshare sync  # Sẽ dọn dẹp các symlink mồ côi
```

Thay vào đó, nếu dòng ghi `behind an unavailable source link, kept until it is back`, skill nằm phía sau một [followed source link](../targets/configuration.md#follow_source_links) mà target của nó đang vắng mặt. Không có gì để dọn dẹp: hãy gắn ổ đĩa hoặc khôi phục checkout và chạy `skillshare sync`.

Trong khi một followed source link không khả dụng, `sync` không dọn dẹp gì, nên một liên kết bị hỏng mà nếu không nó sẽ dọn dẹp được báo cáo là `broken symlink kept while a source link is unavailable` kèm cảnh báo thay vì lỗi. `sync` loại bỏ nó khi liên kết trở lại.

Thay vào đó, nếu dòng ghi `kept N skills from <folder>, which is empty`, thư mục source của các skill không có gì trong đó. Hãy kết nối ổ đĩa của nó và chạy `skillshare sync`. Nếu bạn đã xóa các skill có chủ đích, hãy xóa cả thư mục trống, hoặc chạy `skillshare sync --force`. Đối với file agent hoặc extras, thay vào đó hãy chạy `skillshare sync agents --force` hoặc `skillshare sync extras --force`. Nếu dòng ghi `which cannot be read`, hãy kiểm tra quyền truy cập và ổ đĩa của thư mục, rồi chạy `skillshare sync`; `--force` cũng giữ lại các liên kết đó.

Thay vào đó, nếu dòng ghi `broken link skillshare did not create, kept`, liên kết trỏ ra ngoài source và manifest không ghi nhận nó, nên một công cụ khác hoặc bạn đã tạo nó. `sync` giữ nó, và kiểm tra `broken_symlinks` là `warning` thay vì `error` trong `doctor --json`. Hãy tự xóa liên kết nếu nó đã cũ. Một liên kết bị hỏng dưới một tên mà manifest có ghi nhận được báo cáo là symlink bị hỏng khi không skill nào trong source dùng tên đó, vì `sync` dọn dẹp nó.

### "Skills without SKILL.md"

Thư mục skill thiếu file bắt buộc:

```bash
# Thêm SKILL.md vào mỗi skill, hoặc loại bỏ thư mục
skillshare new my-skill  # Tạo cấu trúc đúng
```

### "Link not supported"

`doctor` liên kết một thư mục kiểm tra bên trong thư mục tạm của hệ thống (`%TEMP%` trên Windows, `$TMPDIR` hoặc `/tmp` ở nơi khác). Trên Windows, liên kết đó là một junction NTFS, không cần Administrator lẫn Developer Mode, nên bật Developer Mode không khắc phục lỗi này. Dòng `junction error:` trong thông điệp cho thấy tại sao Windows từ chối. Hãy kiểm tra thư mục tạm:

1. Nằm trên một ổ NTFS cục bộ, không phải FAT32, exFAT, hoặc một chia sẻ mạng (junction chỉ hoạt động trên NTFS)
2. Ghi được bởi tài khoản của bạn, và không bị phần mềm diệt virus hoặc bảo mật chặn

Kiểm tra này không kiểm tra liên kết file. Không có Developer Mode, agent và extras liên kết các file đơn lẻ sẽ được sao chép thay vào đó; xem [khắc phục sự cố Windows](../../troubleshooting/windows.md#file-links-need-windows-developer-mode-copying-instead).

## Đầu ra mẫu có sự cố {#example-output-with-issues}

```
Environment
✓ Config       ~/.config/skillshare/config.yaml
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Links        supported
! Git          3 uncommitted changes
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified
! Skills without SKILL.md: test-dir, temp

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
! codex     skills  linked · merge · needs sync
✓ cursor    skills  merged · merge · 6 shared
! claude    1 skill not synced · 2/3 linked
✗ cursor: 2 broken symlinks: old-skill, removed-skill

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        2 items, 45.2 KB · oldest 3 days

Version
✓ CLI          1.2.0
✓ Skill        0.16.0
  Update       v1.2.0 → v1.3.0 available

✗ 1 error, 5 warnings · 0.6s

Next
  skillshare sync          bring the targets up to date
  brew upgrade skillshare  update to v1.3.0
```

Một bản cài đặt `nix profile` nhận `nix profile upgrade skillshare` làm dòng Next của nó. Khi NixOS hoặc Home Manager cung cấp skillshare, hàng Update cho biết hãy cập nhật cấu hình Nix của bạn và dựng lại, và không có dòng Next cho nó.

Một bản cài đặt uv, pipx hoặc pip nhận lệnh của trình cài đặt của nó làm dòng Next, chẳng hạn `uv tool upgrade skillshare-cli`.

## Mã thoát {#exit-codes}

| Điều kiện | Mã thoát |
|-----------|-----------|
| Mọi kiểm tra đều đạt (hoặc chỉ có cảnh báo) | `0` |
| Bất kỳ kiểm tra nào có trạng thái `error` | `1` |

## Đầu ra JSON {#json-output}

Ở chế độ toàn cục, Skillshare cảnh báo về các khóa không nhận diện được trong `config.yaml`. Ví dụ, hãy sửa `targets.claude.skills.excludes` thành `targets.claude.skills.exclude`. Khóa viết sai bị bỏ qua nên quá trình đồng bộ vẫn có thể sao chép hoặc liên kết các skill bạn muốn loại trừ. Tên phép kiểm tra trong JSON là `config_unknown_keys`.

Ở chế độ toàn cục, `skillshare doctor` cảnh báo khi `sources` ghi đè khóa cũ. Hãy cập nhật giá trị trong `sources` rồi xóa khóa thừa. `sources.skills` → `source`, `sources.agents` → `agents_source`, `sources.extras` → `extras_source`. (`--json` → `shadowed_source_settings`)

Dùng `--json` cho đầu ra đọc được bằng máy trong pipeline CI và tự động hóa:

```bash
skillshare doctor --json
```

```json
{
  "checks": [
    { "name": "source", "status": "pass", "message": "Source: ~/.config/skillshare/skills (12 skills)" },
    { "name": "skillignore", "status": "pass", "message": ".skillignore: 3 patterns, 2 skills ignored", "details": ["test-*", "vendor/", "!important", "---", "test-draft", "vendor/lib"] },
    { "name": "sync_drift", "status": "warning", "message": "claude: 1 skill(s) not synced (7/8 linked)", "details": ["new-skill"] },
    { "name": "shared_target_paths", "status": "warning", "message": "1 shared target path(s) — enabled targets writing to the same directory may produce duplicate skills in runtime pickers", "details": ["~/.agents/skills ← universal, warp"], "suggestions": ["Choose one authoritative target for ~/.agents/skills; preview removing duplicate targets with `skillshare target remove <name> --global --dry-run` (currently: universal, warp)."] },
    { "name": "broken_symlinks", "status": "error", "message": "cursor: 1 broken symlink(s)", "details": ["old-skill"] }
  ],
  "summary": { "total": 14, "pass": 12, "warnings": 1, "errors": 1, "info": 0 },
  "version": { "current": "0.17.4", "latest": "0.18.0", "update_available": true }
}
```

Trạng thái kiểm tra: `pass`, `warning`, `error`, `info`. Trạng thái `info` được dùng cho các kiểm tra thông tin (ví dụ không tìm thấy `.skillignore`) mà không đạt cũng không thất bại. Kiểm tra thông tin tính vào `total` nhưng không vào `pass`, `warnings`, hoặc `errors`.

Một số kiểm tra cảnh báo (ví dụ `shared_target_paths`, `cross_target_discovery`) cũng bao gồm mảng `suggestions` tùy chọn với các bước khắc phục có thể hành động. Trường này bị bỏ qua khi không có gì để gợi ý.

`cross_target_discovery` cũng liệt kê các chồng chéo của nó trong mảng `overlaps` tùy chọn, một mục cho mỗi thư mục một target cũng đọc: `scanner`, các bên ghi trong `targets`, `path`, các `skills` nó tải từ đó, `unknown` khi không thể cho biết những điều đó, `turn_off_skills` khi tắt sync skill của bên quét không làm mất skill nào của nó, và `skip_var` khi một biến môi trường khiến công cụ của nó bỏ qua thư mục. Các dòng `details` cuối cùng của nó mô tả cùng các chồng chéo, mỗi dòng một chồng chéo.

### Ví dụ CI {#ci-example}

```bash
# Làm pipeline thất bại nếu doctor tìm thấy lỗi
skillshare doctor --json | jq -e '.summary.errors == 0'

# Trích xuất cảnh báo để thông báo
skillshare doctor --json | jq '[.checks[] | select(.status == "warning")]'
```

:::tip Web Dashboard
Tab **Health** dưới **Settings** trong web dashboard (`skillshare ui`) hiển thị cùng các kiểm tra như `doctor --json`, liệt kê theo khu vực với các công tắc lọc. Một kiểm tra được báo cáo nhiều lần, chẳng hạn một tài liệu tham chiếu đi kèm cho mỗi liên kết bị hỏng, hiển thị dưới dạng một mục; hãy chọn nó để xem mọi phát hiện, nhóm theo file. Trang tính số kiểm tra, không phải số phát hiện, nên tổng của nó có thể thấp hơn tóm tắt của `doctor`.
:::

## Xem thêm {#see-also}

- [status](/docs/reference/commands/status) — Kiểm tra trạng thái nhanh
- [sync](/docs/reference/commands/sync) — Khắc phục sự cố sync
- [upgrade](/docs/reference/commands/upgrade) — Cập nhật CLI và skill
