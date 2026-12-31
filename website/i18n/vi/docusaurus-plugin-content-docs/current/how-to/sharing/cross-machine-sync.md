---
sidebar_position: 4
description: Sync skill, plugin, máy chủ MCP và hook giữa các máy tính qua một Git remote, gồm thiết lập máy đầu tiên và máy thứ hai, push và pull hằng ngày, và xử lý xung đột.
---

# Sync giữa các máy

Sync skill của bạn giữa nhiều máy tính bằng git.

## Tổng quan

```mermaid
flowchart LR
    subgraph A["Máy A (Công việc)"]
        A_TARGETS["`Claude
Cursor`"]
        A_SRC["Source (git)"]
        A_TARGETS --- A_SRC
    end

    REMOTE["GitHub Remote"]

    subgraph B["Máy B (Nhà)"]
        B_SRC["Source (git)"]
        B_TARGETS["`Claude
Codex`"]
        B_SRC --- B_TARGETS
    end

    A_SRC -->|push| REMOTE
    REMOTE -->|pull| B_SRC
```

---

## Những gì di chuyển giữa các máy {#what-moves}

`push` và `pull` quản lý phiên bản các file trong thư mục git root. `config.yaml` không bao giờ là một phần của repository đó: phạm vi `skills` mặc định giữ nó ngoài repo, và phạm vi `root` bỏ qua nó. Mỗi máy giữ `config.yaml` riêng, nên một máy mới bắt đầu với các công cụ mà `init` phát hiện trên đó, đường dẫn mặc định của chúng, và không có bộ lọc target nào.

| Tài nguyên | Lưu trong | Di chuyển theo `push` / `pull` |
|---|---|---|
| Skill | Source skill | Với `git_root: skills` (mặc định) hoặc `root` |
| Agent | Source agent | Với `git_root: agents` hoặc `root` |
| Extras | Source extras | Với `git_root: extras` hoặc `root` |
| `.skillignore` và trường `targets` của mỗi skill | Source skill | Đi cùng skill |
| Target, đường dẫn của chúng, chế độ sync, bộ lọc `include` / `exclude`, và các định nghĩa `extras:` | `config.yaml` | Không |
| Máy chủ MCP | `config.yaml`, hoặc file được `sources.mcp` đặt tên | Chỉ khi file đó nằm trong repository |
| Plugin | `plugins:` trong `config.yaml` | Không |
| Hook | `hooks:` trong `config.yaml` | Không |

### Bộ lọc {#filters}

Các quy tắc quyết định skill nào đến công cụ nào nằm ở hai nơi, và chỉ nơi đầu tiên được di chuyển:

- **Trong repository:** `.skillignore`, và trường `targets` trong `SKILL.md` của một skill. Mọi máy pull repo đều tuân theo chúng.
- **Trên từng máy:** các mẫu `include` / `exclude` của mỗi target trong `config.yaml`, và `.skillignore.local`. Chúng chỉ áp dụng trên máy nơi bạn đặt, nên hãy đặt lại trên mỗi máy cần chúng. Xem [Target và bộ lọc trên máy mới](#second-machine-filters).

[Tài liệu tham chiếu về lọc](/docs/reference/filtering) có cú pháp và thứ tự áp dụng các quy tắc.

---

## Thiết lập máy đầu tiên

### Tương tác (hướng dẫn theo gợi ý)

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

### Không tương tác (không gợi ý)

```bash
# Remote đã có skill của bạn (hoặc bắt đầu source mới)
skillshare init --remote git@github.com:you/my-skills.git --no-copy --all-targets --no-skill

# Máy đầu tiên đã có skill Claude: nhập trong lúc init
skillshare init --remote git@github.com:you/my-skills.git --copy-from claude --all-targets --no-skill
```

Lệnh này:
1. Tạo thư mục source
2. Khởi tạo git với commit đầu tiên
3. Thêm remote
4. Tự phát hiện và cấu hình các target

Tùy chọn về sau (chỉ khi bạn cài thêm AI CLI sau khi thiết lập):

```bash
skillshare init --discover
```

Sau đó push skill của bạn:
```bash
skillshare push
```

:::tip Đã khởi tạo rồi?
Thêm remote vào một thiết lập có sẵn:
```bash
skillshare init --remote git@github.com:you/my-skills.git
```
Cách này dùng được ngay cả sau thiết lập ban đầu. Nó thêm remote, và pull skill của repo khi máy này chưa có skill nào.
:::

---

## Thiết lập máy thứ hai {#second-machine-setup}

Chạy `skillshare init`, chọn **Kết nối repo skillshare có sẵn của tôi**, và dán URL repo:

<p>
  <img src="/img/init-connect-demo.png" alt="skillshare init đang kết nối tới một repo có sẵn" width="720" />
</p>

Hoặc truyền URL trực tiếp:

```bash
skillshare init --remote git@github.com:you/my-skills.git
```

Init kiểm tra repo trước khi ghi bất cứ thứ gì, rồi pull nó xuống. Không cần `git clone` thủ công.

:::info Điều diễn ra phía sau
1. Clone repo vào một thư mục tạm để đếm skill của nó và phát hiện bố cục: một repo toàn thư mục được push bằng `--git-root root`, hoặc skill trong thư mục `skills/`
2. Skill trên máy này trùng tên với skill trong repo sẽ dùng phiên bản của repo; skill chỉ có trên máy này được giữ lại và thêm vào ở lần `skillshare push` tiếp theo
3. Sau khi bạn xác nhận: tạo source, khởi tạo git, thêm remote, reset về nhánh remote và thiết lập theo dõi
4. Cấu hình các công cụ phát hiện được trên máy này và đề nghị sync lần đầu. Khi không có terminal, nó chạy lần sync đó mà không hỏi
:::

Nếu bạn thích kiểm soát thủ công:

```bash
# Clone trực tiếp, rồi init với source có sẵn
git clone git@github.com:you/my-skills.git ~/.config/skillshare/skills
skillshare init --source ~/.config/skillshare/skills
skillshare sync
```

### Target và bộ lọc trên máy mới {#second-machine-filters}

Repo không bao gồm `config.yaml`, nên `init` thiết lập các công cụ nó phát hiện trên máy này mà không có bộ lọc `include` / `exclude` nào. Lần sync đầu tiên khi đó gửi mọi skill tới từng công cụ đó, trừ khi `.skillignore` hoặc trường `targets` của một skill quy định khác. Trên một máy chưa có cấu hình, `init --remote` cho biết điều này trước khi pull:

```text
Remote   git@github.com:you/my-skills.git (12 skills → this machine)
         config.yaml is not pulled: targets, paths, include/exclude filters
```

Cách `git clone` thủ công ở trên cũng bắt đầu như vậy, chỉ là không có dòng đó.

Nếu máy kia giới hạn những skill mà một công cụ nhận, hãy đặt cùng các bộ lọc ở đây. Cách đơn giản nhất là làm sau lần sync đầu tiên: thêm từng bộ lọc rồi chạy lại `skillshare sync`.

```bash
skillshare target claude --add-exclude "work-*"
skillshare sync
```

Ở chế độ merge và copy, `sync` sau đó gỡ những gì nó đã đặt vào công cụ đó cho các skill mà bộ lọc loại ra. Bản sao bạn đã chỉnh sửa bên trong công cụ được giữ lại và liệt kê. Chế độ symlink liên kết toàn bộ thư mục, nên bộ lọc target không có tác dụng ở đó.

Để giữ các skill đó ra khỏi công cụ ngay từ đầu, hãy đặt bộ lọc trước lần sync đầu tiên:

- **Có gợi ý:** trả lời **No** cho "Sync to N tools now?", thêm bộ lọc, rồi chạy `skillshare sync`.
- **Không có terminal:** không có gì hỏi trước lần sync đầu tiên. Hãy bắt đầu không có target, rồi tự thêm target và bộ lọc của chúng:

```bash
skillshare init --remote git@github.com:you/my-skills.git --no-targets
skillshare init --discover --select claude,cursor
skillshare target claude --add-exclude "work-*"
skillshare sync
skillshare sync agents   # khi repo có agent
```

Lần sync đầu tiên bạn tự chạy làm ít việc hơn lần mà `init` chạy. Nó để agent cho `skillshare sync agents`, và giữ lại thư mục skill mà công cụ đã có, kể cả khi giống hệt bản sao của repo. `sync` liệt kê các thư mục đó, và `skillshare sync --force` thay chúng bằng phiên bản của repo sau khi sao lưu thư mục của công cụ.

---

## Quy trình hằng ngày

### Máy A: Thay đổi và push

```bash
# Chỉnh sửa skill (thay đổi thấy ngay qua symlink)
$EDITOR ~/.config/skillshare/skills/my-skill/SKILL.md

# Tùy chọn: tạo checkpoint cục bộ mà không push
skillshare commit -m "Update my-skill"

# Push lên remote khi sẵn sàng chia sẻ
skillshare push -m "Update my-skill"
```

### Máy B: Pull và sync

```bash
skillshare pull
```

Vậy là xong. `pull` tự chạy `sync` sau khi pull. Nó sync nội dung [phạm vi git root](/docs/reference/targets/configuration#git-root) chứa: skill theo mặc định, agent hoặc extras với các phạm vi đó, và cả ba với `git_root: root`. Plugin, máy chủ MCP và hook cần các bước bổ sung bên dưới.

### Cả hai chiều trong một lệnh

Khi bạn chỉnh sửa skill trên nhiều máy, hãy chạy lệnh này thay cho `push` và `pull`:

```bash
skillshare push --pull -m "Update my-skill"
```

Nó commit thay đổi của bạn, merge nội dung các máy khác đã push, push, và sync các target. Một xung đột sẽ dừng nó trước khi bất cứ thứ gì được push. Xem [Push và Pull cùng nhau](/docs/reference/commands/push#push-and-pull-together).

---

## Plugin, MCP và hook {#plugins-mcp-hooks}

Plugin, hook và máy chủ MCP là cài đặt trong `config.yaml`, mà `push` và `pull` không bao giờ mang theo. Xem [Những gì di chuyển giữa các máy](#what-moves).

Sau khi pull trên máy khác, hãy tự áp dụng phần còn lại:

```bash
skillshare pull
skillshare sync --all              # thêm agent, extras, MCP và hook
skillshare sync plugins --no-tui   # plugin chỉ tham gia --all khi có --plugins
```

### Máy chủ MCP {#mcp-servers}

Giữ định nghĩa máy chủ trong một file riêng bên trong repository. Với `git_root: root`, repository là thư mục chứa `config.yaml` (`~/.config/skillshare`, hoặc `%AppData%\skillshare` trên Windows), nên đường dẫn tương đối `sources.mcp` được commit trong khi `config.yaml` vẫn ở cục bộ:

```yaml title="config.yaml (trên mỗi máy)"
sources:
  mcp: ./mcp.yaml

mcp:
  targets: [claude, codex]
```

`mcp.targets` vẫn nằm trong `config.yaml`, nên mỗi máy chọn client nhận riêng. Đặt `sources.mcp` trên mọi máy. Để chuyển máy chủ có sẵn ra khỏi `config.yaml`, xem [Tách MCP thành file riêng](/docs/how-to/daily-tasks/sharing-mcp#split-mcp-into-its-own-file). Để chuyển một thiết lập có sẵn sang phạm vi `root`, xem [`git_root`](/docs/reference/targets/configuration#git-root).

Skillshare lưu thông tin xác thực dưới dạng tham chiếu `fromEnv`, không bao giờ là giá trị. Đặt các biến môi trường đó trên mỗi máy nơi agent có thể đọc chúng.

### Plugin {#plugins}

Chia sẻ phần `plugins:` của cấu hình để chia sẻ khai báo phiên bản 2: source,
ref và target đã chọn. Giữ `StateDir` ở cục bộ trên mọi máy. Ngoài ra,
dùng **Plugins → Chia sẻ** để sao chép một lệnh add vào một cấu hình được quản lý riêng.
Để giữ một plugin khỏi một máy, hoặc chỉ cài nó trên một máy, hãy chọn target của nó trên
máy đó bằng [`--machine-local`](/docs/reference/commands/plugin#machine-local)
hoặc menu **Đặt chỉ cho máy này…** của plugin; lựa chọn dùng chung vẫn giữ nguyên.

Trên máy mới, chạy `skillshare plugin sync` để review và cài plugin được quản lý theo source
bằng đường dẫn snapshot cục bộ. Review và ghim commit là **theo từng máy**:
một ref nhánh dùng chung được phân giải khi máy đó cài hoặc cập nhật nó. Một lần
sync không tương tác có thể cài commit mới hơn commit máy khác đã review.
Dùng SHA commit làm `source_ref` khi mọi máy phải dùng cùng một revision.
Đường dẫn source cục bộ phải tồn tại trên mỗi máy.

Khai báo chỉ-native hiển thị **Cần nhập trên máy này** và sync bỏ qua
chúng. Cài trong client native, rồi chạy
`skillshare plugin import LOCAL-ID --from TARGET --name NAME` trên mỗi máy.
Nhập vào một khai báo source có sẵn chỉ ghi một biên nhận cục bộ;
các máy khác giữ công thức source và bản cài của chúng.

Một plugin Claude hoặc Codex từ marketplace của chính agent có thể được chia sẻ bằng
ID native của nó thay thế: nhập nó một lần với `--share`, và mọi máy khác sẽ cài
nó từ marketplace đó ở lần sync tiếp theo. Skillshare không review nội dung đó,
nên sync không có terminal sẽ chờ `skillshare plugin sync --accept-native`. Xem
[ID native chia sẻ giữa các máy](/docs/reference/commands/plugin#native-ids).

Trước lần chỉnh sửa v2 đầu tiên, hãy nâng cấp mọi trình ghi và chạy `skillshare plugin list`
trên **mỗi máy trong khi YAML dùng chung vẫn còn là legacy** để lưu gợi ý di chuyển cục bộ của nó. Xem [trạng thái và di chuyển plugin](/docs/reference/commands/plugin#host-state).

`sync` cài plugin còn thiếu, đối chiếu ref đã thay đổi và thử lại dọn dẹp cục bộ.
Dùng `skillshare plugin check` và `skillshare plugin update` cho bản phát hành mới trên
một ref không thay đổi.

### Hook {#hooks}

Hook không có file riêng. Sao chép phần `hooks:` của `config.yaml` sang máy kia, rồi chạy `skillshare sync hooks`.

### Nội dung ở lại trên mỗi máy {#per-machine}

- Target, đường dẫn của chúng, chế độ sync và bộ lọc `include` / `exclude`, tất cả đều trong `config.yaml`. Xem [Target và bộ lọc trên máy mới](#second-machine-filters).
- Các CLI native cài plugin (`claude`, `codex`, v.v.) phải được cài và nằm trên `PATH` nơi Skillshare chạy. Một tác vụ theo lịch thường có `PATH` ngắn hơn terminal của bạn. Codex cũng được tìm thấy bên trong ứng dụng desktop Codex và trong các thư mục của Homebrew; đặt [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli) trên máy nơi nó ở chỗ khác.
- Đăng nhập, token OAuth, gợi ý tin cậy native và trạng thái bật/tắt ở lại trong từng agent.
- Giá trị của biến môi trường mà máy chủ MCP tham chiếu.
- Skill `skillshare` tích hợp, nếu bạn đưa nó ra khỏi repository. Xem [Giữ nó cục bộ trên mỗi máy](/docs/reference/commands/upgrade#local-only).

---

## Lệnh

### Commit

Tạo checkpoint cục bộ mà không push:

```bash
skillshare commit                  # Thông điệp mặc định
skillshare commit -m "Add pdf"     # Thông điệp tùy chỉnh
skillshare commit --dry-run        # Xem trước
```

**Điều diễn ra:**
```
git add -A
git commit -m "Add pdf"
```

`commit` không yêu cầu remote và không bao giờ push.

### Push

Commit và push thay đổi cục bộ:

```bash
skillshare push                  # Thông điệp tự tạo
skillshare push -m "Add pdf"     # Thông điệp tùy chỉnh
```

**Điều diễn ra:**
```
git add -A
git commit -m "Add pdf"
git push          # tự đặt upstream ở lần push đầu tiên
```

### Pull

Pull thay đổi từ remote và sync:

```bash
skillshare pull
```

**Điều diễn ra:**
```
git pull           # merge khi cả hai máy đã commit; fetch + merge hoặc reset ở lần pull đầu tiên
skillshare sync
```

---

## Xử lý xung đột

### Pull thất bại (thay đổi cục bộ chưa commit)

Nếu bạn muốn giữ thay đổi cục bộ nhưng chưa sẵn sàng push chúng, hãy commit chúng cục bộ trước:

```bash
skillshare commit -m "Save local changes"
skillshare pull
```

### Push thất bại (remote đi trước)

Khi Git báo `fetch first` hoặc `non-fast-forward`, hãy kéo các commit mới từ remote trước. Nếu thấy `[remote rejected]`, hãy xem lý do máy chủ đưa ra phía trên lỗi. Việc kéo không thể gỡ bỏ quy tắc bảo vệ nhánh hoặc giới hạn kích thước tệp.

```
$ skillshare push
✗ Push failed
  Remote may have newer changes

Next
  skillshare pull  get them first
  skillshare push  then push again
```

**Giải pháp:**
```bash
skillshare pull
skillshare push
```

### Pull vẫn thất bại với thay đổi cục bộ chưa commit

```
$ skillshare pull
Local changes detected
  Run: skillshare push
  Or:  cd ~/.config/skillshare/skills && git stash
```

**Giải pháp:**
```bash
# Lựa chọn 1: Commit cục bộ trước
skillshare commit -m "Local changes"
skillshare pull

# Lựa chọn 2: Push thay đổi của bạn trước
skillshare push -m "Local changes"
skillshare pull

# Lựa chọn 3: Stash thay đổi tạm thời
cd ~/.config/skillshare/skills
git stash
skillshare pull
git stash pop
```

### Xung đột merge

Ngay lần kéo đầu tiên, skillshare hợp nhất `.metadata.json` theo từng mục và gộp các quy tắc mà hai máy thêm vào khối do skillshare quản lý trong `.gitignore`. Quy tắc đã xóa trên một trong hai máy sẽ không được khôi phục. Xung đột ngoài khối vẫn cần xử lý thủ công. Các xung đột khác sẽ dừng lần kéo, hoàn tác việc hợp nhất và liệt kê các tệp liên quan.

```
$ skillshare pull
pull stopped: this machine and the remote both changed my-skill/SKILL.md; the merge was undone, resolve it with git in ~/.config/skillshare/skills
```

**Giải pháp:**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # Làm lại merge và giữ xung đột
# Chỉnh sửa các file bị xung đột
git add .
git commit --no-edit
skillshare push
skillshare sync
```

---

## Kiểm tra trạng thái

```bash
skillshare status
```

Hiển thị:
- Trạng thái Git (sạch, đi trước, đi sau)
- Cấu hình remote
- Trạng thái sync

---

## Repository riêng

Dùng URL SSH cho repo riêng:

```bash
skillshare init --remote git@github.com:you/private-skills.git
```

Để bỏ qua Git được host hoàn toàn, hãy giữ repository trên một trong các máy của bạn và truy cập nó qua SSH. Xem [Máy trong mạng riêng](/docs/how-to/sharing/private-network).

---

## Mẹo

### Dùng khóa SSH

Thiết lập khóa SSH để tránh gợi ý mật khẩu:
```bash
ssh-keygen -t ed25519 -C "your@email.com"
# Thêm khóa công khai vào GitHub
```

### Đường dẫn di động cho dotfiles

Nếu bạn chia sẻ `config.yaml` qua dotfiles, hãy bật `preserve_tilde_on_save` để giữ đường dẫn dạng `~/...` thay vì `/home/alice/...`:

```yaml
preserve_tilde_on_save: true
```

Điều này ngăn diff ồn ào khi cùng một cấu hình được dùng giữa các máy có tên người dùng khác nhau hoặc tiền tố home riêng theo hệ điều hành. Xem [Cấu hình — preserve_tilde_on_save](/docs/reference/targets/configuration#preserve_tilde_on_save).

### Nhiều remote

Thêm remote backup:
```bash
cd ~/.config/skillshare/skills
git remote add backup git@gitlab.com:you/skills-backup.git
git push backup main
```

### Sync khi khởi động shell

Thêm vào `~/.bashrc` hoặc `~/.zshrc`:
```bash
# Sync skillshare khi mở terminal (nếu đã cấu hình remote)
skillshare pull 2>/dev/null
```

---

## Cài lại từ danh sách skill {#alternative-install-from-config}

Khi cài đặt toàn cục, Skillshare đọc `.metadata.json` trong thư mục nguồn skill, mặc định là `~/.config/skillshare/skills/.metadata.json`. Mỗi máy quản lý đích, đường dẫn và bộ lọc trong `config.yaml` riêng.

Bản ghi có thể chứa thông tin đăng nhập và lệnh. Đừng công khai hoặc ghi đè bản ghi hiện có. Chỉ có thể cài lại skill còn thiếu nếu truy cập được nguồn. Hãy sao lưu riêng các tệp và thay đổi cục bộ.

Trên máy mới, chạy `skillshare init` bên ngoài dự án. Chuyển bản ghi qua kênh bảo mật vào thư mục nguồn skill mới. Kiểm tra đích và bộ lọc trước khi đồng bộ.

```bash
skillshare install -g
skillshare sync -g --dry-run
skillshare sync -g
```

Trong dự án, `skillshare install -p` và `skillshare uninstall -p` quản lý danh sách `skills:` trong `.skillshare/config.yaml`. Commit tệp này rồi chạy `skillshare install -p && skillshare sync -p` trong bản sao mới.

### Khi nào dùng cách nào

| | `push` / `pull` | `install` (không tham số) |
|---|---|---|
| Nội dung được sync | File skill thực tế (toàn bộ nội dung) | Cài lại từ nguồn đã ghi |
| Skill cục bộ/viết tay | Bao gồm | Không bao gồm (không có URL source) |
| Thiết lập cần thiết | Git remote trên thư mục source | `skills/.metadata.json` (global) · `.skillshare/config.yaml` (-p) |
| Chế độ dự án | Chỉ toàn cục | Hoạt động với `-p` (`.skillshare/config.yaml`) |
| Bảo trì | `push` thủ công sau thay đổi | Tự đối chiếu khi cài/gỡ cài |

**Khuyến nghị**: Dùng `push`/`pull` cho sync cá nhân giữa các máy. Dùng `install` từ cấu hình cho onboarding nhóm và thiết lập dự án.

---

## Xem thêm

- [push](/docs/reference/commands/push) — push lên remote
- [pull](/docs/reference/commands/pull) — pull từ remote
- [install](/docs/reference/commands/install#install-from-config-no-arguments) — cài từ cấu hình
- [Skill toàn tổ chức](./organization-sharing.md) — chia sẻ cho nhóm
- [Máy trong mạng riêng](/docs/how-to/sharing/private-network) — không cần Git được host, dashboard từ xa, skill qua MCP
- [init](/docs/reference/commands/init) — khởi tạo với `--remote`
