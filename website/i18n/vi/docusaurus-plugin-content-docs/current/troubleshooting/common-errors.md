---
sidebar_position: 2
description: Các thông báo lỗi của skillshare cùng nguyên nhân và cách khắc phục, nhóm theo lỗi cấu hình, target, sync, extras, Git, cài đặt, cập nhật, audit, nâng cấp, skill, agent và plugin.
---

# Các lỗi thường gặp

Thông báo lỗi và cách giải quyết chúng.

## Lỗi cấu hình

### `config not found: run 'skillshare init' first`

**Nguyên nhân:** Chưa có file cấu hình nào tồn tại.

**Giải pháp:**
```bash
skillshare init
```

Thêm `--source` nếu bạn muốn một đường dẫn tùy chỉnh:
```bash
skillshare init --source ~/my-skills
```

---

### `relative source folder in <config.yaml> (...)` {#relative-source-folder}

**Nguyên nhân:** Một thư mục source trong `config.yaml` toàn cục là đường dẫn tương đối, nên nó trỏ tới thư mục khác nhau tùy nơi bạn chạy `skillshare`, kể cả `skills/` của một repository khác. `init --source ./skills` đã lưu đường dẫn như vậy cho đến v0.38.9, cả với thư mục agents. Cho đến khi bạn sửa, các lệnh dùng thư mục source, như `sync` và `install`, sẽ dừng lại, và dashboard cũng không khởi động.

**Giải pháp:** Mở file được nêu trong thông báo và đổi từng đường dẫn được liệt kê thành đường dẫn tuyệt đối, hoặc đường dẫn bắt đầu bằng `~/`. Đường dẫn tương đối đã lưu tính từ thư mục nơi bạn đã chạy `init`. Sau đó chạy `skillshare sync`.

Ở chế độ `symlink`, `sync` có thể vẫn thất bại với `too many levels of symbolic links`. Hãy xóa liên kết được nêu trong thông báo, chẳng hạn `~/.claude/skills`, rồi đồng bộ lại.

```yaml
# SAI: phụ thuộc vào thư mục hiện tại
sources:
  skills: ./skills
  agents: agents

# ĐÚNG
sources:
  skills: ~/dotfiles/skills
  agents: ~/dotfiles/agents
```

---

### `failed to load project config: ...`

**Nguyên nhân:** `.skillshare/config.yaml` tồn tại nhưng không phân tích được (YAML sai định dạng, sai kiểu, v.v.). Các lệnh thay đổi dữ liệu (`uninstall`, `new`, `enable`/`disable`, `check`) từ chối tiếp tục trong trạng thái này để không vô tình chạm vào thư mục `.skillshare/skills/` mặc định khi bạn có cấu hình `sources` tùy chỉnh.

**Giải pháp:** Sửa YAML và chạy lại lệnh. Các vấn đề thường gặp:

```yaml
# SAI — targets phải là một danh sách
targets: {}

# ĐÚNG
targets: []
```

```yaml
# SAI — skills phải là một danh sách
skills: my-skill

# ĐÚNG
skills:
  - name: my-skill
    source: github.com/org/my-skill
```

Hãy kiểm tra file bằng bất kỳ trình kiểm tra YAML nào, hoặc tạm thời restore từ `.skillshare/backups/` nếu bạn có một bản.

---

### `target "<name>": skills target path X overlaps skills source Y`

**Nguyên nhân:** `sources.skills` của bạn phân giải tới cùng thư mục với đường dẫn skill của một target (hoặc thư mục này chứa thư mục kia). Ví dụ, cấu hình `sources.skills: .claude/skills` cùng với một target `claude` — cả hai đều trỏ tới `.claude/skills/`. Không có cơ chế bảo vệ này, `sync --force` sẽ coi source như một thư mục target và xóa nội dung của nó.

**Giải pháp:** Chọn một đường dẫn source không trùng với bất kỳ target nào. Các lựa chọn an toàn thường gặp:

```yaml
# Đặt cùng chỗ với tài liệu dự án
sources:
  skills: ./docs/skills

# Giữ dưới .skillshare/ (mặc định — xóa hẳn khóa sources)
```

Cùng kiểm tra này áp dụng cho `sources.agents` so với các đường dẫn target của agent.

---

### `target folder X is the same folder as the source Y`

**Nguyên nhân:** Thư mục target và source là cùng một thư mục trên đĩa, thường vì source là một symlink trỏ tới nó. `sync` dừng trước khi thay đổi target đó, kể cả với `--force` và `--dry-run`, vì việc thay thế một mục sẽ xóa bản sao duy nhất. Ở chế độ symlink, nó cũng dừng khi một thư mục nằm trong thư mục kia (`target folder X overlaps the source Y`). Kiểm tra này bao phủ skill, agent và extras, ở cả chế độ toàn cục và dự án.

**Giải pháp:** Cấp cho source thư mục riêng của nó: thay liên kết source bằng một thư mục thật và chuyển file vào đó. Nếu công cụ nên tiếp tục đọc thư mục của nó như hiện tại, hãy gỡ target thay vào đó bằng `skillshare target remove <name>`, hoặc `skillshare extras remove <name>` đối với một extra.

`target entry X holds the source of that skill` và `target file X is the same file as the source Y` báo cáo cùng vấn đề đối với một skill hoặc một file.

---

### `source entry X links into the target folder Y`

**Nguyên nhân:** Ở chế độ symlink, `sync` thay toàn bộ thư mục target bằng một liên kết tới source. Một mục trong source là liên kết tới thứ gì đó trong thư mục đó, nên file của nó sẽ bị xóa cùng với thư mục.

**Giải pháp:** Thay liên kết trong source bằng các file mà nó trỏ tới, hoặc dùng chế độ `merge` hay `copy` cho target.

Với một tiện ích mở rộng, `X is the source file itself, which the converted file would overwrite` có cùng cách khắc phục: thay liên kết bằng một file thật. Nếu chính thư mục target là liên kết, hãy xóa liên kết đó.

---

## Lỗi target

### `invalid path: path does not exist`

**Nguyên nhân:** Thư mục skill chưa tồn tại.

**Giải pháp:**
```bash
mkdir -p ~/.myapp/skills
skillshare target add myapp ~/.myapp/skills
```

### `path doesn't end with 'skills' or 'skill'`

**Nguyên nhân:** Cảnh báo rằng đường dẫn không tuân theo quy ước.

**Giải pháp:** Đây là cảnh báo, không phải lỗi. Hãy tiếp tục nếu đường dẫn của bạn là có chủ ý, hoặc sửa nó:
```bash
skillshare target add myapp ~/.myapp/skills  # Ưu tiên
```

### Thư mục đích đã có file

**Nguyên nhân:** Target đã có file sẵn có thể bị ghi đè.

**Giải pháp:**
```bash
skillshare backup
skillshare sync
```

---

## Lỗi sync

### `deleting a symlinked target removed source files`

**Nguyên nhân:** Bạn đã chạy `rm -rf` trên một target ở chế độ symlink.

**Giải pháp:**
```bash
# Nếu git đã được khởi tạo
cd ~/.config/skillshare/skills
git checkout -- .
```

`skillshare restore` không khôi phục được các file này: lệnh này ghi vào thư mục target chứ không phải source, và target ở chế độ symlink chỉ là một liên kết, nên `backup` không lưu gì cho nó. Chỉ Git bảo vệ được source trong trường hợp này; trash giữ những gì chính skillshare gỡ đi (ví dụ `uninstall` hoặc `update --prune`), không giữ những gì bạn xóa bằng tay hoặc qua một liên kết.

**Phòng tránh:** Dùng `skillshare target remove` thay vì xóa thủ công.

### `sync` cứ hiển thị cùng các thay đổi {#sync-keeps-showing-the-same-changes}

**Nguyên nhân:** Hai target sync skill vào cùng một thư mục với các bộ lọc `include` hoặc `exclude`, `mode`, hoặc `target_naming` khác nhau (bộ lọc và cách đặt tên không quan trọng khi cả hai target đều dùng chế độ `symlink`, chế độ liên kết toàn bộ thư mục). Mỗi lần sync làm lại thư mục theo cách một target muốn và hoàn tác công việc của target kia (thêm hoặc gỡ skill đã lọc, đổi tên mục, hoặc chuyển đổi giữa liên kết và bản sao), nên thư mục không bao giờ ổn định. `sync` nêu tên chúng:

```
! codex and universal sync skills to ~/.agents/skills with different settings, so each sync undoes the other
  keep one: skillshare target codex --skills=false
```

**Giải pháp:** Để một target ghi thư mục và tắt skill cho target kia. Agent, máy chủ MCP và chỉ dẫn của nó vẫn được quản lý, và công cụ vẫn đọc skill trong thư mục dùng chung:

```bash
skillshare target codex --skills=false --dry-run
skillshare target codex --skills=false
```

Trong dashboard, trang **Sync** hiển thị cùng cảnh báo với một nút ngừng sync skill cho target đó. Cấp cho cả hai target cùng bộ lọc, chế độ và cách đặt tên target cũng hiệu quả.

Khi một trong hai thuộc về một dự án đã đăng ký không khai báo skill nào, nó không ghi gì nhưng vẫn dọn thư mục ở mỗi lần sync, nên `sync` nói như vậy thay vào đó và cách khắc phục là ngừng các target kia:

```
! app@claude syncs no skills to ~/work/app/.claude/skills, so each sync prunes what mine links there
  keep one: skillshare target mine --skills=false
```

Một target từ một dự án đã đăng ký (`<project>@<tool>`) không có công tắc skill riêng, vì cài đặt skill của dự án bao phủ mọi target của nó. Với một target như vậy, lệnh chỉ loại bỏ công cụ đó khỏi dự án, `skillshare project edit <root> --target <other tools>`, hoặc tắt skill bằng `skillshare project edit <root> --no-skills` khi đó là target duy nhất của dự án.

### `sync seems stuck or slow`

**Nguyên nhân:** File lớn trong thư mục skill.

**Giải pháp:** Thêm các mẫu bỏ qua:
```yaml
# ~/.config/skillshare/config.yaml
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
```

### `no space left on device` / `ENOSPC` khi sync

**Nguyên nhân:** Thứ gì đó đang lấp đầy ổ đĩa. Kiểm tra thư mục backup trước, rồi tới source của bạn.

**Giải pháp:**
```bash
df -h ~                                     # Xác nhận ổ đĩa đã đầy
du -sh ~/.local/share/skillshare/backups    # Dung lượng backup
du -sh ~/.config/skillshare/skills          # Dung lượng source
```

Nếu backups lớn, hãy dọn chúng — việc giữ lại chạy tự động sau mỗi lần `sync`, nhưng một thư mục đã phình to trước đó có thể được xóa theo yêu cầu:

```bash
skillshare backup --cleanup --dry-run   # Xem trước
skillshare backup --cleanup
```

Nếu một ổ đĩa bị ghim ở mức 100%, `rm` có thể thất bại với "Permission denied" cho tới khi một chút dung lượng được giải phóng. Giải phóng một file lớn trước, rồi dọn dẹp.

Nếu **source** lớn, các sản phẩm phụ nằm trong skill của bạn. Backups không sao chép chúng (skill symlink bị bỏ qua), nhưng mọi target ở copy mode thì có. Hãy chuyển bộ nhớ đệm lúc chạy, trọng số mô hình và hồ sơ trình duyệt ra ngoài cây skill, hoặc loại trừ chúng bằng `ignore:`.

Xem [Backups & Dung lượng đĩa](/docs/reference/commands/backup#backups--disk-space) để biết phạm vi backup khác `.gitignore` và `ignore:` như thế nào.

---

## Lỗi extras {#extras-errors}

Các lỗi này đến từ extras một file ở chế độ `prepend` hoặc `append`, vốn giữ nội dung của source trong một khối được quản lý của file target. Xem [extras một file](/docs/reference/commands/extras#single-file-extras).

### `the managed block of <source> in <target> was edited by hand`

**Nguyên nhân:** Văn bản giữa các dấu mốc của khối không còn khớp với những gì skillshare đã ghi. Ở chế độ `prepend` và `append`, sync dừng thay vì ghi đè chỉnh sửa. Nếu target là một symlink, sync cũng dừng sau khi chuyển sang chế độ khác, vì một backup sẽ chỉ lưu liên kết.

**Giải pháp:** Sao chép chỉnh sửa vào file source để giữ lại. Rồi gỡ khối, bao gồm cả hai dấu mốc, khỏi target và sync lại. Cách này hiệu quả ở mọi chế độ.

Với một `AGENTS.md` dùng chung mà target của nó ở chế độ `prepend` hoặc `append`, tab **AGENTS.md** của dashboard có thể làm việc này cho bạn: **Giữ bản sửa** đưa chỉnh sửa vào file dùng chung, và **Hoàn tác bản sửa** bỏ nó (trong một dự án là **Collect khối vào** và **Viết lại khối từ**). Nếu bạn đã chuyển chế độ bằng CLI hoặc trong cấu hình, hãy chuyển lại cùng cách trước:

```bash
skillshare extras <name> --mode append --target <path>   # hoặc prepend
```

### `<target> has a damaged managed block`

**Nguyên nhân:** Một dấu mốc khối đã bị gỡ hoặc thay đổi thủ công, ví dụ dấu mốc kết thúc `<!-- /skillshare:extra -->` đã bị xóa. skillshare không thể phân biệt khối với các dòng của riêng bạn, nên sync, thay đổi chế độ và restore đều dừng đối với target đó.

**Giải pháp:** Đặt dấu mốc còn thiếu trở lại, hoặc xóa toàn bộ khối bao gồm dấu mốc bắt đầu của nó, rồi sync lại.

### `<target> ends inside an open code fence`

**Nguyên nhân:** File target kết thúc bên trong một khối mã Markdown chưa bao giờ được đóng (một dòng ```` ``` ```` không có cặp đóng của nó). Một khối được nối thêm sau đó sẽ đọc như mã.

**Giải pháp:** Đóng khối mã trong file target, hoặc dùng `prepend` cho target đó.

### `<source> has lines that read as skillshare block markers`

**Nguyên nhân:** File source có một dòng trông giống dấu mốc khối, chẳng hạn `<!-- /skillshare:extra -->` nằm ngoài một khối mã. Khi ghi vào một khối, nó sẽ kết thúc khối sớm.

**Giải pháp:** Đặt ví dụ bên trong một khối mã có hàng rào, hoặc thay đổi dòng đó.

---

## Lỗi Git

### `Could not read from remote repository`

**Nguyên nhân:** Khóa SSH chưa được thiết lập, hoặc URL remote sai.

**Giải pháp:**
```bash
# Kiểm tra quyền truy cập SSH
ssh -T git@github.com

# Nếu SSH chưa được thiết lập, dùng HTTPS thay vào đó
git -C ~/.config/skillshare/skills remote set-url origin https://github.com/you/my-skills.git

# Hoặc thiết lập khóa SSH
ssh-keygen -t ed25519 -C "you@example.com"
# Rồi thêm khóa công khai vào GitHub → Settings → SSH keys
```

### `Remote may have newer changes`

**Nguyên nhân:** Repo remote đi trước local.

**Giải pháp:**
```bash
skillshare pull   # Lấy thay đổi remote trước
skillshare push   # Giờ push hoạt động
```

### `local changes must be pushed or stashed before pulling`

Kho nguồn có thay đổi chưa commit. Kiểm tra trước khi chạy `skillshare push`, rồi thử lại `skillshare pull`. Để giữ thay đổi ở máy này, chạy `git stash -u` trong kho mà CLI hiển thị, sau đó pull và chạy `git stash pop` trong cùng kho.

### `pull stopped: this machine and the remote both changed ...`

**Nguyên nhân:** Cùng một file đã được chỉnh sửa trên hai máy. `pull` đã hoàn tác việc hợp nhất, nên repo không thay đổi. Xung đột chỉ trong `.metadata.json` không bao giờ gây ra điều này; chúng được giải quyết tự động.

**Giải pháp:**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # Làm lại việc hợp nhất và giữ các xung đột
# Chỉnh sửa các file xung đột
git add .
git commit --no-edit
skillshare push
skillshare sync
```

### `Git had no identity`

**Nguyên nhân:** Git không có `user.name` / `user.email` khi `skillshare init` tạo source repo. skillshare đã ghi một giá trị dự phòng (`skillshare@local`) vào cấu hình riêng của repo đó để các commit của nó hoạt động. Cài đặt của repo xếp trên `git config --global`, nên việc đặt danh tính toàn cục sau đó không thay thế nó.

Một repo bạn tự tạo được để yên: skillshare chỉ dùng giá trị dự phòng cho commit ban đầu duy nhất của nó.

**Giải pháp:** đặt danh tính của bạn trong repo (đường dẫn mà thông báo in ra; đây là mặc định):
```bash
git -C ~/.config/skillshare/skills config user.name "Your Name"
git -C ~/.config/skillshare/skills config user.email "you@example.com"
```

Hoặc gỡ cài đặt của repo để danh tính toàn cục của bạn áp dụng: `git -C ~/.config/skillshare/skills config --unset user.name` (và `user.email`).

### `Git root mismatch`

**Nguyên nhân:** `git_root` trong `config.yaml` trỏ tới một thư mục phạm vi không có repo git, nhưng một thư mục phạm vi khác thì có. Điều này xảy ra khi bạn chỉnh sửa `git_root` trong `config.yaml`, hoặc khi bạn chạy `skillshare init --git-root <scope>` cho một thư mục đã nằm trong một repo khác, chẳng hạn `skills` khi repo hiện có ở `root`: lệnh không tạo repo mới ở đó. Chuyển phạm vi có nghĩa là "bắt đầu quản lý phiên bản một thư mục khác", không phải "chuyển lịch sử hiện có". Xem [`git_root`](/docs/reference/targets/configuration#git-root).

**Giải pháp:** Đặt `git_root` trở lại để giữ lịch sử của bạn, hoặc bắt đầu một repo mới:
```bash
# Tiếp tục dùng repo hiện có, với lịch sử của nó: đặt git_root trở lại trong config.yaml
#   git_root: <scope-that-has-the-repo>

# Hoặc bắt đầu một repo mới tại phạm vi đã cấu hình (không có lịch sử)
skillshare init --git-root <scope>
```

Lỗi bỏ qua lựa chọn `skillshare init` khi thư mục phạm vi nằm trong một repo khác. Để bắt đầu mới ở đó, hãy chạy `git init "<scope-dir>"` trước lệnh init; xem [Thay đổi phạm vi sau init](/docs/reference/targets/configuration#changing-the-scope-after-init), mục này cũng bao phủ danh tính Git mà nó cần.

### `tracked repository clone is missing`

**Nguyên nhân:** Một tracked repo được khai báo trong `.metadata.json`, nhưng thư mục clone (ví dụ `skills/_team-skills/`) bị thiếu ở local. Điều này thường xảy ra sau khi clone source repo skillshare của bạn trên một máy mới vì các thư mục tracked repo cố ý được liệt kê trong khối `.gitignore` được quản lý.

**Giải pháp:** Khôi phục các bản clone tracked repo còn thiếu từ siêu dữ liệu:
```bash
skillshare install
skillshare sync
```

Đối với chế độ dự án:
```bash
skillshare install -p
skillshare sync -p
```

`status`, `check`, `update --all` và `doctor` báo cáo trạng thái này và gợi ý `skillshare install`.

Xóa thủ công một bản checkout toàn cục để lại khai báo và các chấp thuận audit của nó. Chỉ restore nó nếu bạn muốn nó trở lại và source của nó có thể truy cập được và đích trống hoặc chứa [các file của repo mà không có `.git`](#tracked-files-without-git). Để bỏ khai báo thay vào đó, ngay cả khi source không thể truy cập:

```bash
skillshare uninstall _team-skills -g
```

Dùng tên chuẩn đầy đủ đã ghi với `_` (ví dụ `devops/_team-skills`) khi một thư mục thông thường hoặc liên kết tới một thứ không phải bản checkout chiếm đường dẫn. Trong khi khai báo tracked còn tồn tại, việc này chỉ gỡ siêu dữ liệu; thứ đang chiếm chỗ và `.gitignore` giữ nguyên không bị chạm, và không có mục trash nào để restore. Sau khi `install` hoặc một lần đối chiếu khác duyệt qua liên kết được đi theo tới nơi không phải bản checkout đó, nó trở thành một bản ghi thông thường và việc gỡ cài đặt thông thường chuyển thứ đang chiếm chỗ vào trash. Xem [uninstall](../reference/commands/uninstall.md#tracked-repositories).

### `files are here, Git data (.git) is missing` {#tracked-files-without-git}

**Nguyên nhân:** File của một tracked repo có trên máy này nhưng `.git` của nó thì không, thường là vì một công cụ đồng bộ file như Syncthing đã sao chép cái này mà không sao chép cái kia.

**Giải pháp:** Chạy `skillshare install -g`, hoặc `skillshare install -p` trong một dự án. Nếu các file khớp với upstream, lệnh thêm `.git` và không ghi lại file nào.

Nếu lệnh dừng với `files differ from upstream: ...`, không có gì bị thay đổi. Hãy làm cho các file được liệt kê khớp với upstream rồi chạy lại. Nếu repo được cài đặt từ một thư mục con, đừng làm cho file của nó khớp với toàn bộ repo; hãy cài đặt lại bằng `skillshare install <url>//<subdir> --track --name <name> --force`. Xem [File được đồng bộ mà không có `.git`](../understand/tracked-repositories.md#files-without-git).

### `nested git repositories must be disabled first`

**Nguyên nhân:** Trong thư mục mà [`git_root`](../reference/targets/configuration.md#git-root) chọn, một thư mục con mà Git không bỏ qua (ví dụ một skill bạn clone thủ công) có `.git` riêng. Git sẽ tải nó lên như một **submodule trống**, âm thầm bỏ file của nó, nên `commit`/`push` hủy bỏ cho tới khi mỗi repo lồng nhau bị vô hiệu hóa. Các tracked repo cài đặt bằng `--track` được liệt kê trong khối `.gitignore` được quản lý, nên chúng bị bỏ qua trừ khi chúng đã được commit. Các submodule khai báo trong `.gitmodules` cũng bị bỏ qua.

**Giải pháp:**
```bash
# Vô hiệu hóa mỗi repo lồng nhau được báo cáo (có thể đảo ngược — chỉ cần đổi tên lại để bật lại)
mv <git root>/<dir>/.git <git root>/<dir>/.git.disabled
```
Hoặc dùng tính năng vô hiệu hóa một cú nhấp trên trang Git Sync của giao diện web. skillshare cũng tự động giữ `config.yaml` ngoài một repo phạm vi root (nó chứa các đường dẫn riêng của từng máy).

### `refusing to commit: this would delete N file(s)` {#source-moved-out-of-git}

**Nguyên nhân:** Bạn đã chuyển một source (skill, agent, extras, hoặc `mcp.yaml` mà `sources.mcp` nêu tên) từ vị trí của nó trong repo Git tới một thư mục bên ngoài repo. Git thấy các file cũ là đã xóa, nên commit sẽ gỡ chúng khỏi repo, và các máy khác của bạn sẽ mất chúng ở lần `pull` tiếp theo. `commit` và `push` dừng trước khi đưa bất cứ thứ gì vào staging, và `init --remote` trên một thiết lập hiện có bỏ qua commit của nó.

**Giải pháp:** Để tiếp tục backup nó ở đây, hãy chuyển nó trở lại, thay thế bất kỳ liên kết nào ở vị trí cũ của nó, và khôi phục đường dẫn của nó trong `config.yaml` nếu bạn đã thay đổi nó. Để ngừng backup nó ở đây, hãy chạy hai lệnh cuối hiển thị trong lỗi. Nếu một liên kết còn ở vị trí cũ, `push` sẽ tải nó lên, nên trước tiên hãy thêm đường dẫn mà lỗi nêu tên vào `.gitignore`, không có dấu gạch chéo cuối, và chạy lệnh `git rm -r --cached` mà nó hiển thị. Lệnh `git commit -a` cũng commit mọi thay đổi đang chờ khác đối với các file được theo dõi. Thứ bạn đã chuyển giữ nguyên như cũ, nhưng các máy khác mất các file cũ ở lần `pull` tiếp theo. Từ đó trở đi, `push` thành công và cảnh báo rằng nó không backup source đó; một `mcp.yaml` đã chuyển không nhận cảnh báo như vậy.

### `Invalid git_root`

**Nguyên nhân:** `git_root` trong `config.yaml` được đặt thành một giá trị không được nhận diện (ví dụ một lỗi gõ).

**Giải pháp:** Dùng một trong `skills`, `agents`, `extras`, hoặc `root` — hoặc để trống (mặc định là `skills`).

---

## Lỗi cài đặt

### `already exists. To overwrite, run the same install again with --force`

**Nguyên nhân:** Một skill cùng tên đã được cài đặt.

**Giải pháp:**
```bash
# Cập nhật skill hiện có
skillshare install <source> --update

# Hoặc ghi đè bắt buộc
skillshare install <source> --force
```

`--update` chỉ hoạt động khi skill đã cài đặt đến từ cùng một source. Để giữ một skill bạn tự viết, hãy cài skill mới dưới một tên khác bằng `--name`.

### `git failed (exit 128): repository not found or authentication required`

**Nguyên nhân:** URL repo sai, repo không tồn tại, hoặc thiếu xác thực.

skillshare giờ cung cấp các thông báo lỗi có thể hành động cho các lỗi git thường gặp thay vì mã thoát thô. Thông báo lỗi bao gồm các gợi ý:

```
Error: git failed (exit 128): repository not found or authentication required
```

Nếu một token đã được dùng nhưng bị từ chối:

```
Error: git failed (exit 128): authentication token was rejected — check permissions and expiry
```

**Giải pháp:** Xem các lựa chọn xác thực bên dưới.

### `Authentication failed` / `Access denied`

**Nguyên nhân:** Thông tin đăng nhập HTTPS bị thiếu, hết hạn, hoặc sai loại token.

**Giải pháp — Lựa chọn 1: Đặt một biến môi trường token:**

```bash
# GitHub
export GITHUB_TOKEN=ghp_xxxx

# GitLab (phải là Personal Access Token, tiền tố glpat-)
export GITLAB_TOKEN=glpat-xxxx

# Bitbucket
export BITBUCKET_TOKEN=your_app_password
```

**Windows (PowerShell):**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxx"

# Vĩnh viễn (tồn tại qua các lần khởi động lại)
[Environment]::SetEnvironmentVariable("GITLAB_TOKEN", "glpat-xxxx", "User")
```

**Giải pháp — Lựa chọn 2: Dùng URL SSH:**
```bash
skillshare install git@github.com:team/private-skills.git
skillshare install git@gitlab.com:team/skills.git
skillshare install git@bitbucket.org:team/skills.git
```

**Giải pháp — Lựa chọn 3: Trình trợ giúp thông tin đăng nhập Git:**
```bash
gh auth login          # GitHub CLI
git credential approve # hoặc trình quản lý thông tin đăng nhập riêng của nền tảng
```

**Quyền token yêu cầu:**

| Nền tảng | Loại token | Phạm vi / Quyền |
|----------|-----------|---------------------|
| GitHub | Personal Access Token (`ghp_`) | `repo` (repo riêng tư), không có (công khai) |
| GitLab | Personal Access Token (`glpat-`) | `read_repository` + `write_repository` |
| Bitbucket | Repository Access Token | Đọc + Ghi |
| Bitbucket | App Password + `BITBUCKET_USERNAME` | Repo: Đọc + Ghi |

:::warning Các loại token GitLab
Chỉ **Personal Access Token** (`glpat-`) mới hoạt động cho các thao tác git. Feed Token (`glft-`) **không** có quyền truy cập git.
:::

Xem [Biến môi trường](/docs/reference/appendix/environment-variables#git-authentication) và [Repo riêng tư](/docs/reference/commands/install#private-repositories).

### `SSL certificate problem` / `certificate verification failed`

**Nguyên nhân:** Máy chủ Git dùng chứng chỉ tự ký hoặc một CA nội bộ mà hệ thống của bạn không tin cậy. Thường gặp với các phiên bản GitLab, Gitea, hoặc Gogs tự lưu trữ.

**Giải pháp — Lựa chọn 1: Gói CA tùy chỉnh (khuyến nghị):**
```bash
export GIT_SSL_CAINFO=/path/to/company-ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**Giải pháp — Lựa chọn 2: Dùng SSH thay vào đó (tránh SSL hoàn toàn):**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

**Giải pháp — Lựa chọn 3: Tắt xác minh SSL (không khuyến nghị):**
```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

:::warning
Tắt xác minh SSL là một rủi ro bảo mật. Ưu tiên Lựa chọn 1 hoặc 2.
:::

Xem [Biến môi trường — Git SSL / TLS](/docs/reference/appendix/environment-variables#git-ssl--tls).

### `this repository keeps large files in Git LFS, which is not installed on this computer`

**Nguyên nhân:** Repo lưu các file lớn, chẳng hạn video, bằng [Git LFS](https://git-lfs.com). Thiết lập Git của bạn yêu cầu Git LFS tải chúng xuống, nhưng chương trình `git-lfs` chưa được cài đặt, nên việc tải xuống dừng lại.

**Giải pháp:** Cài đặt Git LFS, rồi cài đặt lại:

```bash
brew install git-lfs        # macOS
sudo apt install git-lfs    # Debian / Ubuntu
```

Git for Windows bao gồm Git LFS.

Nếu thông báo nói các file *không thể tải xuống* thay vào đó, Git LFS đã được cài đặt nhưng kho lưu trữ của repo từ chối việc tải xuống, ví dụ vì hạn mức Git LFS của chủ sở hữu đã dùng hết. Hãy thử lại sau, hoặc hỏi chủ sở hữu repo.

### `no skill found in <path>, so nothing was installed`

**Nguyên nhân:** Source không có file SKILL.md hợp lệ.

**Giải pháp:** Kiểm tra đường dẫn source đúng và trỏ tới một thư mục skill.

### `"<path>" is in git submodule "<submodule>" ..., and skillshare does not fetch submodules`

**Nguyên nhân:** Đường dẫn bạn yêu cầu là một git submodule trong repo, hoặc nằm trong một submodule. skillshare không lấy submodule, nên thư mục sẽ trống.

**Giải pháp:** Cài đặt từ repo thượng nguồn được nêu tên trong lỗi. Nếu bạn duy trì hub, hãy sao chép các file skill vào đó thay vì gắn chúng như một submodule.

---

## Lỗi cập nhật

### `your commits conflict with upstream in ...` (tracked repo)

**Nguyên nhân:** Bạn đã commit các thay đổi trong một tracked repo, và thượng nguồn thay đổi cùng các dòng. `update` không thay đổi gì và thoát với một lỗi. `--force` giữ các commit của bạn, nên nó dừng ở cùng xung đột.

**Giải pháp:** Hợp nhất bằng git trong thư mục mà thông báo nêu tên:
```bash
cd ~/.config/skillshare/skills/_repo-name
git pull --no-rebase
# Chỉnh sửa các file xung đột, rồi
git add . && git commit --no-edit
```

### `the installed commit is not on the upstream branch ...` (tracked repo)

**Nguyên nhân:** Thượng nguồn viết lại lịch sử của nó, hoặc `skills.lock.json` ghim một commit của nhánh khác, và hai phiên bản xung đột. Bạn không có commit riêng nào trong repo. Việc hợp nhất đã bị hoàn tác.

**Giải pháp:** Chuyển repo tới phiên bản thượng nguồn mới. Việc này cũng bỏ các thay đổi chưa commit trong đó và cài đặt nó bất chấp các phát hiện audit:
```bash
skillshare update _repo-name --force
```

### `checked out <branch>, tracking <branch>` (tracked repo)

**Nguyên nhân:** Bản checkout của tracked repo đang ở một nhánh khác, hoặc ở một HEAD tách rời, so với nhánh mà nó ghi lại. Việc pull sẽ hợp nhất thượng nguồn vào nhánh đã checkout, nên `update` bỏ qua repo và thoát với một lỗi, kể cả với `--force`. `check` báo cáo cùng lý do.

**Giải pháp:**
```bash
cd ~/.config/skillshare/skills/_repo-name
git switch main   # nhánh sau "tracking"
skillshare update _repo-name
```

:::tip
`skillshare update` và `skillshare install` giờ hiển thị các thông báo lỗi có thể hành động cho các lỗi git (xác thực, SSL, nhánh phân kỳ) thay vì mã thoát thô.
:::

---

## Lỗi audit

### `blocked by security audit (use --force to override)`

Một phát hiện đã đạt ngưỡng chặn hiện tại (mặc định là `CRITICAL`). Kiểm tra file và dòng được báo trong nguồn trước khi thử lại. Với thư mục cục bộ, chạy `skillshare audit /path/to/skill`.

### `HIGH: Hidden zero-width Unicode characters detected`

**Nguyên nhân:** Skill chứa các ký tự Unicode vô hình, có thể là sản phẩm phụ của sao chép-dán hoặc cố ý che giấu. Một ký tự nối có độ rộng bằng không giữa hai emoji, vốn tạo thành emoji chẳng hạn một gia đình, không bị báo cáo (xem [công cụ audit](/docs/understand/audit-engine)).

**Giải pháp:** Mở file trong một trình chỉnh sửa hiển thị ký tự ẩn và gỡ chúng, hoặc cài đặt bắt buộc nếu bạn tin cậy source.

### `audit scan failed`

**Nguyên nhân:** Audit không thể chạy, ví dụ vì `audit-rules.yaml` không phân tích được hoặc một trong các mẫu của nó không biên dịch được. Lỗi nêu tên file. `install` từ chối skill, agent hoặc tracked repo và gỡ những gì nó đã cài đặt. `update` và `upgrade --skill` giữ bản đã cài đặt. `--force` không giúp ích: nó chấp nhận các phát hiện, và một lần quét không chạy thì không có phát hiện nào.

**Giải pháp:** Sửa file mà lỗi nêu tên (xem [audit rules](/docs/reference/commands/audit-rules)). Nếu bạn tin cậy source, bạn có thể cài đặt mà không quét:

```bash
skillshare install <source> --skip-audit
```

---

## Lỗi nâng cấp

### `couldn't check for a newer version`

**Nguyên nhân:** skillshare không đọc được phiên bản mới nhất từ github.com, hoặc từ PyPI nếu cài từ PyPI. Khi dòng `CLI` hiển thị thông báo này, CLI giữ nguyên phiên bản và lệnh kết thúc với lỗi. Khi chỉ dòng `Skill` hiển thị, skill tích hợp giữ nguyên và lệnh vẫn thành công.

**Giải pháp:** Kiểm tra kết nối mạng rồi chạy lại `skillshare upgrade`.

Các phiên bản đến v0.39.0 hiển thị thêm `(rate limited)` và kết thúc mà không báo lỗi. Chúng dùng API của GitHub, vốn chỉ trả lời mỗi mạng 60 lần một giờ khi không có token. Hãy dùng token cho lần nâng cấp này, hoặc chạy lại script cài đặt, vốn không có giới hạn đó:

```bash
# Lựa chọn 1: dùng token GitHub (không cần scope nào)
GITHUB_TOKEN=ghp_your_token_here skillshare upgrade

# Lựa chọn 2: chạy script cài đặt; mặc định cài vào ~/.local/bin, trừ khi INSTALL_DIR chỉ định thư mục khác
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

```powershell
# Lựa chọn 2 trên Windows (PowerShell)
irm https://raw.githubusercontent.com/runkids/skillshare/main/install.ps1 | iex
```

---

## Lỗi skill

### `skill not appearing in AI CLI`

**Nguyên nhân:**
1. Skill chưa được sync
2. Định dạng SKILL.md không hợp lệ
3. AI CLI lưu bộ nhớ đệm

**Giải pháp:**
```bash
# 1. Sync
skillshare sync

# 2. Kiểm tra định dạng
skillshare doctor

# 3. Khởi động lại AI CLI
```

### Antigravity không nạp các skill đã sync {#antigravity-does-not-load-synced-skills}

**Nguyên nhân:** Trình quét skill của ứng dụng Antigravity chỉ khám phá **thư mục thật** — nó bỏ qua symlinks. Chế độ `merge` mặc định của skillshare tạo một symlink cho mỗi skill (một junction NTFS trên Windows), nên không skill nào được nhận. Trên Windows điều này hiện ra như một lỗi `Incorrect function`; trên macOS và Linux các skill âm thầm vắng mặt.

Đây là một giới hạn phía Antigravity, không phải lỗi của skillshare. Nó áp dụng cho target `antigravity` (ứng dụng, `~/.gemini/config/skills`); CLI `agy` độc lập là một target `antigravity-cli` riêng đọc `~/.gemini/antigravity-cli/skills`. Hai cách giải quyết:

**Lựa chọn 1 — chuyển target sang chế độ `copy`**

```bash
skillshare target antigravity --mode copy
skillshare sync --force
```

Thư mục thật được ghi thay vì symlinks. Đánh đổi: chạy lại `skillshare sync` sau khi chỉnh sửa một source skill.

**Lựa chọn 2 — trỏ Antigravity tới thư mục source của bạn**

Trong Antigravity: **Settings → Customizations → Skill Custom Paths → "+ Add"**, rồi nhập đường dẫn **tuyệt đối** tới source skillshare của bạn (ví dụ `/Users/you/.config/skillshare/skills`). Cách viết tắt `~` không được mở rộng, nên một đường dẫn đầy đủ là bắt buộc.

Dù cách nào, hãy khởi động lại Antigravity để nạp lại skill.

### Forge mất cài đặt, nhà cung cấp và skill sau một lần sync {#forge-lost-settings}

**Nguyên nhân:** Một phiên bản skillshare trước đó đã tạo `~/forge`. Forge dùng thư mục đó thay vì `~/.forge` bất cứ khi nào nó tồn tại. Không có gì bị xóa: file của bạn vẫn ở `~/.forge`.

Điều này chỉ áp dụng nếu skillshare đã tạo `~/forge`. Nếu Forge luôn dùng `~/forge`, hãy để nguyên như cũ. Nếu sau này bạn chuyển nó tới `~/.forge` bằng `forge config migrate`, hãy làm các bước 2–4 trước lần sync tiếp theo của bạn, nếu không lần sync đó có thể tạo `~/forge` lại.

**Giải pháp:**

1. Đổi tên `~/forge`. Đừng xóa nó: Forge có thể đã lưu các cuộc trò chuyện hoặc đăng nhập mới hơn ở đó.
2. Trong `~/.config/skillshare/config.yaml`, thay đổi đường dẫn skill forgecode từ `~/forge/skills` thành `~/.forge/skills`. Nó có thể được viết bằng đường dẫn home đầy đủ của bạn. Nếu bạn bỏ qua việc này, lần sync tiếp theo sẽ tạo `~/forge` lại.
3. Nếu bạn dùng chung một `AGENTS.md` với Forge, cũng thay đổi `path` của nó dưới `extras` từ `~/forge` thành `~/.forge`.
4. Sync lại:

```bash
skillshare sync -g
```

Nếu bạn đã thay đổi một đường dẫn dưới `extras`, cũng chạy `skillshare sync extras -g`.

### `duplicate skill names`

Hai skill có cùng tên trên một target. Với `prefixed`, tên gốc khác nhau vẫn có thể trùng nhau sau khi thêm tiền tố. Đổi tên skill cục bộ hoặc dùng bộ lọc `include` và `exclude`. Với skill được theo dõi, hãy dùng bộ lọc. Chỉ trong chế độ `prefixed`, bạn mới có thể theo dõi lại kho với `--name` để đổi tiền tố.

```yaml
# Lựa chọn 1: Đổi tên thư mục và tên trong SKILL.md của nó
name: team-a-skill-name

# Lựa chọn 2: Định tuyến bằng bộ lọc (cấu hình toàn cục)
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]

# Lựa chọn 2: Định tuyến bằng bộ lọc (cấu hình dự án)
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

:::tip
Nếu bộ lọc đã cô lập các bản trùng lặp, sync không in gì về chúng — không cần hành động.
Xem [Bộ lọc target](/docs/reference/targets/configuration#include--exclude-target-filters) để biết cú pháp đầy đủ.
:::

---

## Lỗi agent

### Cảnh báo: `No agents folder: <targets>`

**Nguyên nhân:** Bạn đã chạy `skillshare sync --all`, `skillshare sync agents`, hoặc `skillshare project add`, `edit` hay `sync`, và một hoặc nhiều target không định nghĩa thư mục agent. Chỉ các target trong [Agent — Các target được hỗ trợ](/docs/understand/agents#supported-targets) mới có đường dẫn agent tích hợp sẵn; các target khác bị bỏ qua.

**Giải pháp:**

1. Bỏ qua cảnh báo nếu các target đó không cần agent.
2. Thêm một khóa con `agents:` vào target trong `config.yaml` để bật sync agent cho nó:

```yaml
targets:
  myapp:
    path: ~/myapp/skills
    agents:
      path: ~/myapp/agents
```

Rồi chạy lại `skillshare sync agents`.

3. Với một dự án đã đăng ký bằng [`skillshare project`](/docs/reference/commands/project), cảnh báo có nghĩa là không công cụ nào của nó có thư mục agent dự án, nên agent của chúng không đi đâu cả. Thư mục của chúng là tích hợp sẵn, nên `config.yaml` không thể thêm một thư mục: hãy để cảnh báo, loại bỏ các công cụ bằng `skillshare project edit <name> --target ...`, hoặc tắt agent bằng `--no-agents`.

### `backup is not supported in project mode (except for agents)`

**Nguyên nhân:** Bạn đã chạy `skillshare backup -p` (hoặc `skillshare backup -p <target>`) mà không có bộ lọc `agents`. Ở chế độ dự án, chỉ backup agent được hỗ trợ — backup skill chỉ ở phạm vi toàn cục.

**Giải pháp:** Thêm đối số vị trí `agents` hoặc dùng `--all`:

```bash
skillshare backup -p agents          # Các target agent dự án
skillshare backup -p agents claude   # Target cụ thể
skillshare backup -p --all           # Giống như trên (thu hẹp tới agent)
```

Cùng rule áp dụng cho `restore`: `restore is not supported in project mode (except for agents)`.

### `invalid agent name`

Kiểm tra mục agent trong `config.yaml` của dự án. Tên của từng agent không được để trống, bắt đầu bằng dấu chấm hoặc chứa dấu gạch chéo hay gạch chéo ngược. Đặt thư mục trong `group`.

### `source was lost by an earlier update; reinstall this agent` {#agent-source-lost}

**Nguyên nhân:** Các phiên bản cũ của `update agents` đã viết lại source đã ghi của một agent thành `/agents/<name>.md` và bỏ URL repo của nó ([#777](https://github.com/runkids/skillshare/issues/777)). Không có repo, agent không thể được kiểm tra hoặc cập nhật.

**Giải pháp:** Cài đặt agent lại từ repo của nó, việc này ghi source đúng cách:

```bash
skillshare install <repo> --kind agent --all --force
```

### Các mẫu `.agentignore` không có hiệu lực

**Nguyên nhân:**

1. File ở sai vị trí. Nó phải nằm ở thư mục gốc của source agent: `~/.config/skillshare/agents/.agentignore` (toàn cục) hoặc `.skillshare/agents/.agentignore` (dự án).
2. Mẫu của bạn khớp với một đoạn khác với bạn kỳ vọng — file dùng [cú pháp gitignore](https://git-scm.com/docs/gitignore).

**Giải pháp:** Xác nhận đường dẫn file bằng `skillshare doctor` và kiểm tra lại mẫu. Các mẫu khớp với đường dẫn file của agent, bao gồm cả `.md`: `draft-*` khớp với `draft-experiment.md`, nhưng một dòng `draft-experiment` viết tay không khớp với gì cả. Dùng `skillshare disable <agent> --kind agent` để CLI ghi mục cho bạn; nó thêm `.md`.

---

## Lỗi plugin {#plugin-errors}

### `<agent> CLI is not installed or not on PATH` {#plugin-cli-not-on-path}

**Nguyên nhân:** Các lệnh plugin chạy CLI gốc của Agent (`claude`, `codex`, v.v.) trên máy đang chạy Skillshare, và CLI đó không được tìm thấy. Một tác vụ đã lên lịch hoặc một dashboard khởi động từ một dịch vụ thường có `PATH` ngắn hơn terminal của bạn.

**Giải pháp:**

1. Cài đặt CLI của Agent trên máy đó.
2. Nếu nó đã được cài đặt, thêm thư mục của nó vào `PATH` của bất cứ thứ gì khởi động Skillshare, chẳng hạn môi trường của tác vụ đã lên lịch.
3. Với một [target tài khoản](/docs/reference/commands/plugin#accounts), bạn có thể đặt `cli` thành đường dẫn tuyệt đối của file thực thi thay vào đó.

### `Codex CLI not found on the machine running Skillshare` {#plugin-codex-not-found}

**Nguyên nhân:** Skillshare đã tìm Codex CLI trên `PATH`, trong các thư mục Homebrew, và bên trong ứng dụng máy tính để bàn Codex, và không tìm thấy. Thông báo liệt kê mọi nơi nó đã tìm.

**Giải pháp:**

1. Cài đặt ứng dụng Codex hoặc Codex CLI trên máy đó.
2. Nếu Codex ở nơi khác, đặt [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli) thành đường dẫn của nó trong môi trường khởi động Skillshare, chẳng hạn tác vụ đã lên lịch. Nó ở lại trên máy đó, nên một cấu hình dùng chung với một hệ điều hành khác không bị ảnh hưởng.

### `<agent> timed out or was cancelled` {#plugin-agent-timeout}

**Nguyên nhân:** Skillshare dừng một lần gọi CLI của Agent sau 3 phút. Với Codex, lý do có thể là danh mục plugin của nó: `codex plugin list` tải xuống toàn bộ lại khi bản sao đã lưu đệm cũ hơn ba giờ, và một lần tải xuống bị dừng không lưu gì cả.

Thêm, sync, kiểm tra, cập nhật và gỡ plugin không đọc danh mục đó, trừ khi một trong các plugin liên quan đến từ marketplace `openai-curated-remote` riêng của Codex hoặc Codex không thể liệt kê các marketplace của nó từng cái một. `plugin list`, `plugin inspect`, các màn hình danh sách và nhập của TUI plugin, và trang Plugins của dashboard vẫn đọc nó, vì chúng hiển thị những gì đã được cài đặt bên ngoài Skillshare nữa.

**Giải pháp:**

1. Với Codex, chạy `codex plugin list --json` trong một terminal và để nó hoàn thành; ở đó nó không có giới hạn thời gian. Với một tài khoản Codex, đặt `CODEX_HOME` thành thư mục của nó trước, vì mỗi tài khoản giữ bản sao danh mục riêng. Rồi thử lại trong vòng ba giờ. Nếu terminal không có lệnh `codex`, dùng đường dẫn đầy đủ của CLI trong ứng dụng máy tính để bàn Codex; [các nơi Skillshare tìm kiếm](/docs/reference/appendix/environment-variables#skillshare_codex_cli) liệt kê nó.
2. Với một Agent khác, chạy CLI của nó trong một terminal để xem nó đang chờ gì.

### `The native marketplace X is gone` {#plugin-marketplace-gone}

**Nguyên nhân:** Máy này có một biên nhận nhập cục bộ, nhưng marketplace gốc của nó không còn được đăng ký. Skillshare bỏ qua thao tác; một biên nhận không phải là một source cài đặt lại đã được xem xét.

**Giải pháp:**

1. Khôi phục marketplace và cài đặt hoặc cập nhật plugin trong máy khách gốc. Nhập ID cục bộ của nó vào gói đã khai báo nếu nó cần liên kết lại.
2. Hoặc gỡ Agent đó khỏi plugin và thêm plugin lại từ source của nó. Xem [Sync giữa các máy — Plugin](/docs/how-to/sharing/cross-machine-sync#plugins).

Một máy thứ hai không có biên nhận thay vào đó hiển thị **Import required on this machine** và bỏ qua target đó. Cài đặt gốc ở đó, rồi nhập ID cục bộ của nó với tên gói đã khai báo. Với một plugin Claude hoặc Codex, bạn có thể thay vào đó [dùng chung ID gốc của nó](/docs/reference/commands/plugin#native-ids) để sync cài đặt nó trên mỗi máy.

---

## Lỗi lệnh

### `unknown option: ...` / `unexpected argument: ...` {#unknown-option}

**Nguyên nhân:** Lệnh không nhận lựa chọn hoặc đối số đó. Trước 0.38.9, một số lệnh bỏ qua nó và vẫn chạy, nên một script từng hoạt động trước đây có thể dừng ở đây. Ví dụ, `skillshare sync --dryrun` đã sync thật, và `skillshare sync claude` đã sync mọi target.

**Giải pháp:** Gỡ hoặc sửa nó. Chạy lệnh với `--help` để xem các lựa chọn nó nhận.

---

## Lỗi binary

### `integration tests cannot find the binary`

**Nguyên nhân:** Binary chưa được dựng hoặc sai đường dẫn.

**Giải pháp:**
```bash
go build -o bin/skillshare ./cmd/skillshare
# Hoặc đặt
export SKILLSHARE_TEST_BINARY=/path/to/skillshare
```

---

## Vẫn gặp vấn đề?

Xem [Quy trình khắc phục sự cố](./troubleshooting-workflow.md) để có cách tiếp cận gỡ lỗi có hệ thống.
