---
sidebar_position: 5
description: Cách chuyển sang skillshare từ sao chép thủ công, công cụ cài đặt khác, npx skills, Git submodule, skill dự án đã commit hoặc thiết lập nhóm, bao gồm giữ lịch sử và hoàn nguyên.
---

# Chuyển đổi

Chuyển đổi từ các cách tiếp cận quản lý skill khác sang skillshare.

## Từ quản lý thủ công

Nếu bạn đã sao chép skill thủ công giữa các AI CLI:

### Bước 1: Khởi tạo skillshare

Nếu đã khởi tạo, hãy chuyển sang bước 2. Với **thiết lập mới** có sẵn skill trong `~/.codex/skills`, hãy nhập từ đường dẫn thư mục thay vì tên target:

Nếu chỉ dùng Codex, giữ nguyên `--select codex`. Để thêm công cụ khác đã cài, hãy liệt kê trong cùng tùy chọn (ví dụ `--select codex,claude` nếu đã cài Claude).

```bash
skillshare init -g --no-targets --no-skill --copy-from "$HOME/.codex/skills"
skillshare init --discover --select codex -g
```

Lệnh đầu nhập các thư mục không ẩn ở đường dẫn đó mà không đồng bộ, và không cài skill của chính Skillshare. Lệnh thứ hai thêm `universal`, target cho thư mục dùng chung `~/.agents/skills` của Codex. Với các thiết lập mới khác, chạy:

```bash
skillshare init
```

### Bước 2: Collect skill hiện có

Xem trước các skill trong mọi target **đã cấu hình**, rồi chạy lệnh thu thập và xác nhận nếu danh sách đúng. Để chỉ thu thập từ thư mục dùng chung mặc định của Codex (`~/.agents/skills`), dùng `skillshare collect universal -g`. `--all` chỉ đọc thư mục cũ `~/.codex/skills` nếu có target đã cấu hình trỏ đến đó.

```bash
skillshare collect --all -g --dry-run
skillshare collect --all -g
```

Nếu vẫn cần nhập các thư mục skill thực từ `~/.codex/skills` vào thiết lập hiện có, hãy đăng ký tạm thư mục đó bằng tên target chưa dùng. Nếu đã có target trỏ tới đây, hãy thu thập theo tên đó và giữ nguyên target. Không đồng bộ khi target tạm còn tồn tại.

```bash
skillshare target add codex-legacy "$HOME/.codex/skills" -g &&
  skillshare collect codex-legacy -g --dry-run
```

Nếu không thêm được target tạm, hãy dừng lại; đừng gỡ target đã có. Nếu bản xem trước không đúng ý, chỉ gỡ target tạm trước khi đồng bộ. Nếu đúng, hãy thu thập mà không dùng `--force` (giữ lại skill cùng tên trong source), rồi gỡ target tạm:

```bash
skillshare collect codex-legacy -g --json &&
  skillshare target remove codex-legacy -g
```

### Bước 3: Xử lý trùng lặp

Nếu cùng một skill tồn tại ở nhiều nơi, `collect` sẽ cảnh báo bạn. Chọn bản cần giữ.

### Bước 4: Sync

```bash
skillshare sync
```

Giờ mọi target đều symlink tới source duy nhất của bạn.

---

## Từ công cụ cài đặt khác

Nếu bạn đã dùng `npx install-skill` hoặc tương tự:

### Bước 1: Khởi tạo skillshare

```bash
skillshare init
```

### Bước 2: Backup skill hiện có

```bash
skillshare backup
```

### Bước 3: Collect hoặc cài đặt lại

**Lựa chọn A: Collect hiện có** (giữ phiên bản hiện tại)
```bash
skillshare collect --all
```

**Lựa chọn B: Cài đặt lại từ source** (nhận phiên bản mới nhất)
```bash
# Kiểm tra siêu dữ liệu
cat ~/.config/skillshare/skills/.metadata.json

# Cài đặt lại
skillshare install anthropics/skills/skills/pdf
```

### Bước 4: Sync

```bash
skillshare sync
```

---

## Từ `npx skills` {#from-npx-skills}

Bạn có thể tiếp tục dùng `npx skills` cho các skill nó đã quản lý, hoặc bàn giao các skill đã chọn cho Skillshare. Cả hai công cụ đều hỗ trợ nhiều agent và cài đặt toàn cục/dự án; chuyển đổi hữu ích khi bạn muốn quản lý tài nguyên rộng hơn của Skillshare, không phải vì công cụ còn lại chỉ có thể cài đặt. Xem [so sánh](/docs/understand/philosophy/comparison).

**Không có nhập khóa npx tự động hay chuyển giao quyền sở hữu.** Collect giữ nguyên file skill cục bộ, không giữ theo dõi upstream của chúng. Cài đặt lại từ một repo tạo theo dõi Skillshare, nhưng có thể lấy nội dung khác với bản cài đặt hiện có của bạn.

Các đường dẫn và trường khóa bên dưới đề cập tới **skills v1.10.0**: [mã nguồn khóa toàn cục](https://github.com/vercel-labs/skills/blob/45961128e9e3ef2e3e7d4214bef9d4a1a3949bd6/src/lock/global.ts), [mã nguồn khóa dự án](https://github.com/vercel-labs/skills/blob/45961128e9e3ef2e3e7d4214bef9d4a1a3949bd6/src/lock/local.ts), và [tài liệu tham khảo CLI](https://github.com/vercel-labs/skills/blob/45961128e9e3ef2e3e7d4214bef9d4a1a3949bd6/docs/commands.md).

| Mục | Toàn cục | Dự án |
|------|--------|---------|
| Vị trí skill dùng chung | `~/.agents/skills/<name>/` | `.agents/skills/<name>/` |
| Thư mục agent | Thường là liên kết tới skill dùng chung; `--copy` tạo bản sao độc lập | Giống vậy |
| Lockfile | `$XDG_STATE_HOME/skills/.skill-lock.json` khi được đặt; nếu không là `~/.agents/.skill-lock.json` | `skills-lock.json` |

Skill được liên kết bởi `skills sync` có thể trỏ vào phụ thuộc npm thay vì là thư mục thật. Kiểm tra đường dẫn thực tế trước khi collect.

### Bước 1: Quyết định phạm vi và giữ nguyên thiết lập gốc

Các lệnh trong Bước 2–5 dùng tường minh **chế độ toàn cục** (`-g`). Với cài đặt dự án, hãy dùng ghi chú dự án bên dưới thay thế.

Trước khi khởi tạo hoặc sync:

- Quyết định skill nào mỗi trình quản lý sẽ sở hữu. Tạm dừng cập nhật, gỡ bỏ và job sync tự động trong lúc chuyển đổi.
- Tạo ảnh chụp riêng của các thư mục skill gốc, nội dung thật của chúng, và bố cục symlink. Bao gồm mọi source Skillshare hiện có bạn có thể thay thế.
- Lưu lockfile npx áp dụng riêng. Với dự án npm, cũng giữ `package.json` và lockfile của trình quản lý gói. Chúng ghi lại source và phụ thuộc, không phải backup của chỉnh sửa cục bộ.

Giữ ảnh chụp này cho đến khi bạn đã kiểm chứng việc bàn giao. Đừng xóa khóa cũ hoặc chạy `npx skills remove` như lối tắt dọn dẹp.

### Bước 2: Khởi tạo không sao chép, rồi kiểm tra các backup

Nếu Skillshare chưa được khởi tạo, chạy lệnh sau trong **terminal tương tác với cả stdin và stdout được gắn**. Đừng pipe hay tự động hóa lệnh này: các flag này không tắt sync ban đầu, và khởi tạo không tương tác sẽ sync tự động khi các target được chọn.

```bash
skillshare init -g --no-copy --no-skill --no-git
```

Chọn các target bạn định quản lý, bao gồm `universal` cho `~/.agents/skills`, và dùng chế độ merge cho quy trình bên dưới. Từ chối sync ban đầu nếu được nhắc. Với cấu hình hiện có, kiểm tra source, [targets](/docs/reference/commands/target) và chế độ của nó thay vì đặt lại.

```bash
skillshare backup -g --dry-run
skillshare backup -g
skillshare backup -g --list
```

Kiểm tra đầu ra xem có lỗi không và xác nhận file skill thật được bao phủ. Backup của target chỉ lưu liên kết dẫn ra ngoài source Skillshare dưới dạng liên kết, **không phải file nó dẫn tới**. Target chỉ chứa liên kết sẽ không có backup nào, và khóa npx ngoài thư mục target không bao giờ được bao gồm. Chúng bổ sung, không thay thế, ảnh chụp từ Bước 1.

### Bước 3: Chọn bản sao cục bộ hoặc theo dõi upstream

**Giữ file hiện tại:** xem trước và collect từ target chứa thư mục thật:

```bash
skillshare collect universal -g --dry-run
skillshare collect universal -g
```

Lệnh này collect mọi skill đủ điều kiện trong target đó, không phải một skill đã chọn. Với bản sao trong thư mục agent riêng lẻ, thay bằng tên target đã cấu hình đó. Chỉ dùng `collect --all -g` nếu bạn định collect từ mọi target đã cấu hình. Với bàn giao một phần, chỉ sao chép các thư mục skill thật đã chọn vào source của Skillshare thay thế.

Collect bỏ qua symlink skill, bao gồm liên kết vào `node_modules`. Với những liên kết đó, giữ quản lý npm hoặc chủ động sao chép thư mục skill đã phân giải làm ảnh chụp cục bộ; bản sao đó sẽ không còn theo cập nhật gói nữa. Collect cũng bỏ qua tên đã có trong source trừ khi bị ép. Kiểm tra kết quả bị bỏ qua/thất bại và tự so sánh nội dung trùng lặp — bản xem trước không phải báo cáo xung đột nhận biết khóa. Đừng dùng `collect --force` để chọn người thắng một cách mù quáng.

Skill đã collect không có theo dõi repo đã nhập, nên `skillshare update` không thể cập nhật chúng từ nguồn gốc.

**Giữ cập nhật upstream:** kiểm tra mỗi mục khóa đã lưu trước khi cài đặt từ source của nó. `sourceType` phân biệt source Git, npm, cục bộ và khác; `sourceUrl`, `ref` và `skillPath` có thể cung cấp thêm thông tin. Không phải mục nào cũng có repo hoặc `skillPath`.

Ví dụ, một mục GitHub với `source: "anthropics/skills"` và `skillPath: "skills/pdf/SKILL.md"` ánh xạ tới thư mục skill chứa nó:

```bash
skillshare install anthropics/skills/skills/pdf -g --dry-run
skillshare install anthropics/skills/skills/pdf -g
```

Nếu khóa ghi một ref Git, thêm `--branch <recorded-ref>` vào cả hai lệnh trên (xem [install](/docs/reference/commands/install)). Không có nó, ví dụ dùng nhánh mặc định của remote. Đây là bản cài đặt mới, không phải phát lại hash nội dung npx. So sánh nó với file đã lưu của bạn và đối chiếu chỉnh sửa cục bộ. Nếu một skill đã collect đã chiếm đích đến, dừng và giải quyết trước; đừng ép cài đặt một cách mù quáng, điều có thể ghi đè chỉnh sửa và vượt qua chặn audit. Mục npm và cục bộ cần quyết định source riêng, không phải chuyển đổi `owner/repo`.

### Bước 4: Xem trước và bàn giao quyền sở hữu một cách tường minh

```bash
skillshare sync -g --dry-run
```

Xem xét **mọi target đã cấu hình**, không chỉ `universal`. Ở chế độ merge, thư mục cục bộ cùng tên được giữ nguyên, trong khi symlink agent cùng tên có thể được trỏ lại tới source của Skillshare ngay cả khi không ép. Xác nhận điều này chỉ ảnh hưởng skill bạn định bàn giao trước khi áp dụng:

```bash
skillshare sync -g
```

Nếu bạn cũng muốn thư mục thật được giữ nguyên bị thay bằng liên kết, trước tiên kiểm chứng source chứa phiên bản bạn muốn và ảnh chụp gốc đầy đủ:

```bash
skillshare sync -g --force --dry-run
# Chỉ áp dụng sau khi xem xét mọi thay thế:
skillshare sync -g --force
```

Ép áp dụng trên mọi target đã cấu hình; nó không phải công tắc chuyển đổi theo từng skill. Dừng nếu bản xem trước bao gồm tài nguyên vẫn do npx skills sở hữu. Giữ các bộ skill được quản lý của hai công cụ tách biệt; xem [cùng tồn tại](/docs/troubleshooting/faq#using-universal-alongside-npx-skills).

### Bước 5: Kiểm chứng và giữ một chủ sở hữu

Kiểm tra file/liên kết kết quả và xác nhận skill dự định tải được trong mỗi công cụ AI. Chạy `skillshare status -g` và xem xét skill cục bộ được giữ nguyên hoặc cảnh báo; sync thành công đơn thuần không chứng minh mọi skill gốc đã được chuyển.

Skillshare không gỡ các mục khóa npx cũ. Sau bàn giao, đừng dùng `npx skills update`, `remove`, `install` hoặc `sync` trên skill đã chuyển đổi. Với chuyển đổi một phần, tránh lệnh hàng loạt không định danh bao gồm chúng.

Để hoàn nguyên, tạm dừng cả hai trình quản lý và restore file gốc, bố cục liên kết và khóa đã lưu cùng nhau. Các backup target của Skillshare có thể giúp restore file cục bộ và một số liên kết, nhưng đừng dựa vào chúng cho bố cục liên kết npx gốc, và chúng không bao giờ bao gồm khóa.

### Cài đặt dự án và đồng bộ npm

Giữ file và khóa của dự án trước khi thay đổi, bao gồm chỉnh sửa cục bộ chưa commit hoặc bị ignore. Khởi tạo bằng `skillshare init -p`, cấu hình các target dự án, rồi dùng `collect`, `install` và `sync` với `-p` thay vì các lệnh toàn cục ở trên. Cùng giới hạn theo dõi source và symlink áp dụng. Skillshare không tạo backup cho target skill ở chế độ dự án; dùng ảnh chụp dự án đã kiểm chứng hoặc kiểm soát phiên bản thực sự bao gồm các file.

Nếu `skills sync` / `experimental_sync` được gọi từ script `package.json` hoặc CI, điều chỉnh các job và khai báo skill đó trước khi bàn giao skill chồng chéo. Nếu không, lần cài đặt phụ thuộc sau này có thể liên kết lại chúng. Giữ skill do npm quản lý với npx skills là hợp lệ; đừng sao chép liên kết vào `.skillshare/skills/` và giả định chúng đã trở thành được quản lý độc lập.

---

## Từ Git Submodule

Nếu bạn đã dùng git submodule:

### Bước 1: Xuất nội dung submodule

Xuất các tệp từ Git index của từng submodule đã khởi tạo. Đưa các thay đổi muốn giữ vào staging trước và dùng cùng phiên shell để nhập.

```bash
# Trong repo skill hiện có của bạn
export_dir=$(mktemp -d) && export export_dir &&
git submodule foreach 'git checkout-index --all --prefix="${export_dir:?}/$sm_path/"'
```

### Bước 2: Khởi tạo skillshare

```bash
skillshare init -g
```

### Bước 3: Nhập skill

```bash
# Sao chép vào source
source_dir="${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/skills"
cp -Rn "${export_dir:?}/." "$source_dir/"

# Hoặc cài đặt dưới dạng repo tracked
skillshare install github.com/org/skill-repo --track -g
```

### Bước 4: Sync

```bash
skillshare sync -g
```

---

## Từ skill dự án đã commit

Nếu repo của bạn đã có skill được commit trong `.claude/skills/`, `.cursor/skills/` hoặc thư mục tương tự:

### Bước 1: Khởi tạo chế độ dự án

```bash
cd my-project
skillshare init -p
```

### Bước 2: Di chuyển skill tới `.skillshare/skills/`

```bash
# Sao chép skill hiện có tới source skillshare
cp -r .claude/skills/my-skill .skillshare/skills/
cp -r .claude/skills/api-guide .skillshare/skills/

# Gỡ bản gốc (sync sẽ tạo lại dưới dạng symlink)
rm -rf .claude/skills/my-skill .claude/skills/api-guide
```

### Bước 3: Sync

```bash
skillshare sync
```

Giờ `.claude/skills/my-skill` là symlink tới `.skillshare/skills/my-skill` — và mọi target khác (Pi, Windsurf, v.v.) nhận cùng skill tự động.

### Bước 4: Commit chuyển đổi

```bash
git add .skillshare/ .claude/skills/ .cursor/skills/
git commit -m "Migrate project skills to skillshare"
```

:::tip Lợi ích đa công cụ
Trước: skill chỉ hoạt động trong một AI CLI. Sau: cùng skill tự động khả dụng trong mọi target đã cấu hình.
:::

---

## Từ giải pháp riêng của nhóm

Nếu nhóm của bạn có cách chia sẻ skill tùy chỉnh:

### Bước 1: Xác định cách tiếp cận hiện tại

- Skill được lưu ở đâu?
- Chúng được chia sẻ ra sao?
- Chúng được cập nhật ra sao?

### Bước 2: Chọn đường chuyển đổi của bạn

**Lựa chọn A: Chế độ toàn cục** — skill khả dụng trên mọi dự án trên mỗi máy.

```bash
# Tạo repo skill của nhóm
cp -r /current/team/skills ~/new-team-skills
cd ~/new-team-skills && git init && git add . && git commit -m "Migrate to skillshare"
git push origin main

# Thành viên nhóm cài đặt toàn cục
skillshare install github.com/org/team-skills --track && skillshare sync
```

**Lựa chọn B: Chế độ dự án** — skill giới hạn trong một repo cụ thể, chia sẻ qua git.

```bash
cd my-project
skillshare init -p

# Di chuyển skill của nhóm vào source dự án
cp -r /current/team/skills/* .skillshare/skills/

# Sync và commit
skillshare sync
git add .skillshare/
git commit -m "Add team skills via skillshare"
```

Thành viên nhóm mới nhận mọi thứ bằng:
```bash
git clone github.com/org/my-project
cd my-project
skillshare install -p && skillshare sync
```

**Lựa chọn C: Cả hai** — tiêu chuẩn toàn tổ chức ở toàn cục, skill riêng của dự án theo từng repo.

```bash
# Tiêu chuẩn tổ chức (toàn cục)
skillshare install github.com/org/standards --track && skillshare sync

# Skill riêng của dự án (chế độ dự án)
cd my-project
skillshare init -p
skillshare install github.com/org/project-skills -p && skillshare sync
```

:::tip Chọn cái nào?
- **Toàn cục**: tiêu chuẩn lập trình, audit bảo mật — những thứ mọi dự án cần
- **Dự án**: quy ước API, quy tắc miền, hướng dẫn triển khai — những thứ riêng cho một repo
- **Cả hai**: hầu hết các nhóm kết thúc ở đây khi họ lớn lên
:::

---

## Từ toàn cục sang dự án

Nếu bạn có skill ở chế độ toàn cục thuộc về một dự án cụ thể:

### Bước 1: Khởi tạo chế độ dự án

```bash
cd my-project
skillshare init -p
```

### Bước 2: Sao chép skill từ source toàn cục

```bash
# Sao chép skill cụ thể
cp -r ~/.config/skillshare/skills/api-guide .skillshare/skills/
cp -r ~/.config/skillshare/skills/deploy-rules .skillshare/skills/
```

### Bước 3: Gỡ khỏi toàn cục (tùy chọn)

```bash
skillshare uninstall api-guide -g
skillshare uninstall deploy-rules -g
skillshare sync -g   # Dọn dẹp symlink toàn cục
```

### Bước 4: Sync và commit

```bash
skillshare sync   # Tự động phát hiện chế độ dự án
git add .skillshare/
git commit -m "Move project-specific skills to project mode"
```

Sau việc này, skill được giới hạn trong repo này và chia sẻ với nhóm qua git — không còn làm rối thiết lập toàn cục của bạn nữa.

---

## Giữ lịch sử

Nếu bạn muốn giữ lịch sử git:

### Cho skill cá nhân

```bash
# Clone repo hiện có của bạn tới vị trí skillshare
git clone your-existing-repo ~/.config/skillshare/skills

# Khởi tạo skillshare với source hiện có
skillshare init --source ~/.config/skillshare/skills
```

### Cho repo nhóm

```bash
# Dùng --track để giữ .git
skillshare install github.com/team/skills --track
```

---

## Hoàn nguyên

Nếu chuyển đổi gặp trục trặc:

### Restore từ backup

```bash
skillshare restore claude
skillshare restore cursor
```

### Bắt đầu lại từ đầu

```bash
# Backup của target không bao gồm config.yaml. Giữ bản gốc và restore MCP, hook, extras và bộ lọc của bạn trước khi sync.
config_file="${SKILLSHARE_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml}"
[ -f "$config_file" ] &&
saved=$(mktemp -d "$HOME/.skillshare-recovery.XXXXXX") &&
  mv "$config_file" "$saved/config.yaml" &&
  printf '%s\n' "$saved/config.yaml" &&
  skillshare init -g
```

---

## Danh sách kiểm tra

Trước khi chuyển đổi:

- [ ] Liệt kê mọi vị trí skill hiện tại
- [ ] Xác định trùng lặp
- [ ] Ghi chú mọi cấu hình tùy chỉnh
- [ ] Tạo backups

Sau khi chuyển đổi:

- [ ] Kiểm chứng mọi skill xuất hiện trong `skillshare list`
- [ ] Kiểm thử skill trong mỗi AI CLI
- [ ] Thiết lập remote git (nếu muốn)
- [ ] Chia sẻ quy trình mới với nhóm

---

## Xem thêm

- [Từ skill hiện có](/docs/getting-started/from-existing-skills) — Đường chuyển đổi nhanh
- [collect](/docs/reference/commands/collect) — Collect từ targets
- [So sánh](/docs/understand/philosophy/comparison) — So sánh các cách tiếp cận
