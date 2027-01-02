---
sidebar_position: 3
description: Tài liệu tham chiếu cho skillshare install, lệnh thêm skill từ repo GitHub, URL git hoặc đường dẫn cục bộ, bao gồm các định dạng source, chế độ khám phá, cài đặt chọn lọc, cài đặt từ cấu hình và phát hiện trùng lặp.
---

# install

Thêm skill từ repo GitHub, URL git hoặc đường dẫn cục bộ.

Các tracked repo báo `Found N skills, M variants` khi các bản sao riêng cho từng agent đại diện cho số skill logic ít hơn. Mọi biến thể vật lý vẫn được cài đặt trong source; sync merge và copy sẽ chọn hướng dẫn khớp với agent tương ứng.

## Tổng quan {#overview}

```mermaid
flowchart TD
    INSTALL["install"] --> SOURCE["source"]
    SOURCE --> SYNC1["sync"] --> TARGETS["targets"]
    SOURCE --> UPDATE["update"]
    SOURCE --> UNINSTALL["uninstall"] --> SYNC2["sync"] --> REMOVED["đã gỡ khỏi các target"]
```

## Khi nào nên dùng {#when-to-use}

- Thêm skill mới từ GitHub, GitLab, Bitbucket, Azure DevOps hoặc đường dẫn cục bộ
- Cài đặt repo skill dùng chung của một tổ chức (với `--track`)
- Cài đặt lại hoặc cập nhật skill hiện có (với `--update` hoặc `--force`)

---

## Ví dụ nhanh {#quick-examples}

```bash
# Từ GitHub (dạng viết tắt)
skillshare install anthropics/skills/skills/pdf

# Duyệt các skill có sẵn trong một repo
skillshare install anthropics/skills

# Từ đường dẫn cục bộ
skillshare install ~/Downloads/my-skill

# Dưới dạng tracked repo (để chia sẻ trong nhóm)
skillshare install github.com/team/skills --track

# Cài đặt vào thư mục con (sắp xếp theo danh mục)
skillshare install ~/my-skill --into frontend

# Cài đặt mọi skill từ cấu hình (không có đối số)
skillshare install
```

## Định dạng source {#source-formats}

### Lưu trữ HTTPS {#https-zip-archives}

```bash
skillshare install https://host/pack.zip -s brief --into legal
```

Đường dẫn của URL phải kết thúc bằng `.zip`, `.tar`, `.tar.gz` hoặc `.tgz`; các byte đã tải về quyết định định dạng, vì vậy một URL có thể dùng bất kỳ phần mở rộng nào cho bất kỳ định dạng nào. Lưu trữ đi qua quá trình khám phá skill, chọn lọc (`-s`, `--name`, `--into`) và audit bảo mật như thông thường. Dung lượng tải về giới hạn ở 10 MiB, giải nén giới hạn ở 25 MiB và 1.000 mục; [biến môi trường](../appendix/environment-variables.md#archive-limits) nâng các giới hạn này. Lưu trữ có đường dẫn không an toàn, liên kết hoặc mục `.git` sẽ bị từ chối. Tên mặc định lấy từ URL hoặc một thành viên trong lưu trữ sẽ trở thành tên skill hợp lệ (`brief-1.0.0` trở thành `brief-1-0-0`).

Siêu dữ liệu lưu URL, thành viên đã chọn dưới dạng `#skill=<path>` và hàm băm của các file đã cài đặt. [`check`](./check.md) và [`update`](./update.md) so sánh nó với cùng hàm băm của các file thuộc thành viên đó trong một lần tải mới, vì vậy lưu trữ được đóng gói lại hoặc thay đổi ở một thành viên khác không phải là bản cập nhật. Source lưu trữ chỉ cài đặt skill, không có Git tracking hay ref; một phiên bản phát hành dưới tên file mới sẽ được cài đặt từ URL mới của nó.

URL có truy vấn (`?…`), chẳng hạn liên kết tải xuống đã ký, có thể chứa token, vì vậy nó không bao giờ được ghi vào siêu dữ liệu hoặc cấu hình dự án. Skill vẫn được cài đặt, kèm cảnh báo, dưới dạng bản sao không được quản lý: mọi bản ghi trước đó hoặc mục cấu hình dự án cho đường dẫn đó đều bị gỡ, `check` và `update` bỏ qua nó, và dashboard sẽ không lưu URL như vậy làm source của skill. Để cập nhật, hãy cài đặt lại URL với `--force` và cùng `--name` và `--into`.

### Skill đi kèm một CLI {#cli-skills}

Một số CLI và ứng dụng có sẵn skill riêng cùng lệnh để cài đặt chúng. Hãy đưa lệnh đó cho Skillshare:

```bash
skillshare install --from-command "yaak agent install"
```

Skillshare chạy lệnh với một thư mục home tạm thời, sau đó audit các skill được ghi ra và sao chép chúng vào source của bạn. [`update`](./update.md#cli-skills) chạy lại đúng lệnh này, nên bạn không cần nhớ nó. `-s`, `--name` và `--into` hoạt động như với các source khác; `--track`, `--branch` và agent thì không được hỗ trợ.

- **Sự chấp thuận chỉ có hiệu lực trên máy này.** Gõ lệnh nghĩa là bạn chấp thuận nó tại đây. Trên máy khác, Skillshare hiển thị lệnh và hỏi trước khi chạy; khi không có terminal hoặc dùng `--json`, nó từ chối. Lệnh đã thay đổi phải được chấp thuận lại. Danh sách lệnh đã chấp thuận nằm trong `~/.local/state/skillshare/approved-commands.json` và bị xóa khi không còn skill nào dùng lệnh đó, chẳng hạn sau khi bạn gỡ skill cuối cùng hoặc chuyển sang lệnh mới. Để hủy sớm hơn, hãy xóa mục tương ứng khỏi danh sách; xóa cả tệp để hủy tất cả.
- **Một lệnh duy nhất, không qua shell.** Pipe, biến và chuyển hướng bị từ chối, và lệnh có tối đa hai phút. Lệnh nhận được `PATH` và cài đặt ngôn ngữ, nhưng không nhận các biến môi trường khác của bạn.
- **Chỉ dùng với chương trình bạn tin tưởng.** Thư mục home tạm thời không phải là sandbox: chương trình bỏ qua `HOME` vẫn có thể ghi vào file của bạn.
- **Không đặt mật khẩu hay token trong lệnh.** Lệnh được lưu dạng văn bản thuần trong `.metadata.json` và, với dự án, trong `.skillshare/config.yaml`.

Khi CLI đổi lệnh cài đặt, hãy chạy `skillshare install --from-command "<lệnh mới>"`. Lệnh này thay thế skill do lệnh cũ cài đặt mà không cần `--force`, và bản sao trước đó được chuyển vào [thùng rác](./trash.md). Với skill nằm trong thư mục hoặc mang tên khác, hãy thêm cả `--into`, `-s` và `--name` tương ứng; khi `update` thất bại, nó in ra toàn bộ lệnh.

`install -p --frozen` không thể cài đặt những skill này, vì một lệnh không có commit để ghim.

### Dạng viết tắt GitHub {#github-shorthand}

Dùng định dạng `owner/repo` — tự động mở rộng thành `github.com/owner/repo`:

```bash
skillshare install anthropics/skills                    # Chế độ duyệt
skillshare install anthropics/skills/skills/pdf         # Cài đặt trực tiếp
skillshare install ComposioHQ/awesome-claude-skills     # Một repo khác
```

### GitLab / Bitbucket / Máy chủ khác {#gitlab--bitbucket--other-hosts}

Dùng định dạng `domain/owner/repo` cho các máy chủ không phải GitHub:

```bash
skillshare install gitlab.com/user/repo                 # GitLab
skillshare install bitbucket.org/team/skills            # Bitbucket
skillshare install git.company.com/team/skills          # Tự lưu trữ
```

URL đầy đủ và SSH cũng hoạt động:

```bash
skillshare install https://gitlab.com/user/repo.git
skillshare install git@gitlab.com:user/repo.git
```

:::tip GitLab tự quản lý trên tên miền tùy chỉnh
Các máy chủ chứa `gitlab` hoặc `jihulab` trong tên sẽ tự động được phát hiện với hỗ trợ nhóm con lồng nhau. Đối với các phiên bản GitLab tự quản lý khác trên tên miền tùy chỉnh (ví dụ `git.company.com`), hãy thêm tên máy chủ vào [`gitlab_hosts`](/docs/reference/targets/configuration#gitlab_hosts) trong cấu hình của bạn để skillshare coi toàn bộ đường dẫn URL là repo. Nếu không có cấu hình, bạn có thể thêm `.git` như một cách khắc phục: `git.company.com/team/frontend/ui.git`.
:::

### Azure DevOps {#azure-devops}

Dùng dạng viết tắt `ado:` hoặc URL Azure DevOps đầy đủ:

```bash
# Dạng viết tắt (ado:org/project/repo)
skillshare install ado:myorg/myproject/myrepo
skillshare install ado:myorg/myproject/myrepo/skills/react    # Có thư mục con

# URL HTTPS đầy đủ
skillshare install https://dev.azure.com/myorg/myproject/_git/myrepo

# Định dạng cũ (tự động chuẩn hóa)
skillshare install https://myorg.visualstudio.com/myproject/_git/myrepo

# SSH
skillshare install git@ssh.dev.azure.com:v3/myorg/myproject/myrepo
```

## Chế độ khám phá (Duyệt skill) {#discovery-mode-browse-skills}

Khi bạn không chỉ định đường dẫn, skillshare sao chép repo, quét tìm skill và hiển thị trình chọn tương tác:

```bash
skillshare install anthropics/skills
```

```text
$ skillshare install anthropics/skills
✓ Source    github.com/anthropics/skills
  Found     20 skills

? Install which skills?
› ○ academy-guide        Complete terms in LICENSE.txt
  ○ algorithmic-art      Complete terms in LICENSE.txt
  ○ brand-guidelines     Complete terms in LICENSE.txt
  ○ canvas-design        Complete terms in LICENSE.txt
  ○ claude-api           Complete terms in LICENSE.txt
  ○ discernment-nudge
  ○ doc-coauthoring
  ○ docx                 Proprietary. LICENSE.txt has complete terms
  …

  ↑↓ move · space toggle · ctrl+a all · enter confirm · / filter · esc cancel
```

Khám phá quét mọi thư mục để tìm file `SKILL.md`, ngoại trừ `.git` và các thư mục target như `.claude/` và `.agents/`, nơi thường chứa các bản sao skill của repo. Các thư mục ẩn khác như `.curated/` hoặc `.system/` vẫn được quét, vì vậy skill của chúng được khám phá tự động. Một repo không có skill nào khác sẽ thay vào đó được quét thư mục `.agents/skills/` ở gốc. Khám phá cũng đi theo các liên kết tới thư mục bên trong repo, ngoại trừ vào `.git` hoặc từ bên trong thư mục skill, nơi liên kết là một phần của skill đó. Skill có thể tới được cả trực tiếp lẫn qua liên kết sẽ được liệt kê một lần, theo đường dẫn trực tiếp của nó. Cài đặt `--track` không đi theo các liên kết này, khớp với những gì `sync` thấy. Khi tìm thấy nhiều skill, lời nhắc liệt kê các skill cùng thư mục cạnh nhau và hiển thị mô tả cùng thư mục của từng skill; nhấn `/` để thu hẹp danh sách dài.

Phương án dự phòng `.agents/skills/` yêu cầu cả `.agents` và `skills` đều là thư mục thật, không phải symlink hay junction, ngay cả với `follow_source_links: true`. Gốc repo được đi theo một cách có chủ ý vẫn được hỗ trợ. Việc cài đặt và cập nhật agent được khám phá sẽ từ chối các liên kết đích trung gian hoặc cuối cùng; audit chạy trước khi công bố, và audit bị chặn sẽ giữ nguyên nội dung agent hiện có. Khi một symlink trong skill, agent hoặc tracked repo từ source Git dẫn ra ngoài repo hoặc vào thư mục `.git` của nó, cài đặt và cập nhật sẽ dừng với lỗi và không để lại bất cứ thứ gì từ repo hoặc commit đó được cài đặt, để một repo không thể sao chép file từ nơi khác trên máy của bạn vào một skill hoặc target ở copy mode. Liên kết tới một file hoặc thư mục khác trong cùng repo sẽ được sao chép thành file hoặc thư mục đó, kể cả khi bạn cài đặt một thư mục duy nhất của repo. Thư mục tới được qua liên kết thứ hai, hoặc liên kết quay lại thư mục đang được sao chép, sẽ dừng cài đặt với lỗi.

Nếu repo chứa file `.skillignore` ở gốc, các skill khớp sẽ tự động bị loại khỏi khám phá. Xem [.skillignore](#skillignore) bên dưới.

Nếu `SKILL.md` của skill bao gồm trường frontmatter `license:`, giấy phép sẽ được hiển thị trong lời nhắc chọn (ví dụ `my-skill (MIT)`) và trong màn hình xác nhận đối với cài đặt một skill.

**Mẹo**: Dùng `--dry-run` để xem trước mà không cài đặt:
```bash
skillshare install anthropics/skills --dry-run
```

## Cài đặt chọn lọc (Không tương tác) {#selective-install-non-interactive}

Chọn các skill cụ thể từ repo nhiều skill mà không cần lời nhắc. Cờ `--skill` hỗ trợ **khớp mờ** và **mẫu glob** — nếu không tìm thấy tên chính xác, nó thử khớp glob (`*`, `?`, `[...]`), rồi quay về khớp chuỗi con gần nhất, và cuối cùng là đường dẫn của skill tương đối so với nguồn:

```bash
# Cài đặt các skill cụ thể theo tên (chính xác hoặc mờ)
skillshare install anthropics/skills -s pdf,commit

# Cài đặt skill khớp mẫu glob
skillshare install anthropics/skills -s "core-*"

# Cài skill theo đường dẫn tương đối so với nguồn, ví dụ khi có hai skill trùng tên
skillshare install anthropics/skills -s skills/pdf

# Cài đặt mọi skill đã khám phá
skillshare install anthropics/skills --all

# Tự động chấp nhận (giống --all đối với repo nhiều skill)
skillshare install anthropics/skills -y

# Kết hợp với các cờ khác
skillshare install anthropics/skills -s pdf --dry-run
skillshare install anthropics/skills --all -p
```

Khớp glob không phân biệt chữ hoa/thường: `"Core-*"` khớp `core-auth`, `CORE-DB`, v.v.

Khi nhiều skill trong nguồn trùng tên, `-s` liệt kê đường dẫn của chúng và không cài skill nào; hãy truyền đường dẫn của skill bạn muốn, hoặc `.` cho skill ở gốc của nguồn. Nếu tên đó cũng chính là một trong các đường dẫn, chẳng hạn `pdf` cho thư mục `pdf/` ở cấp cao nhất, skill đó sẽ được cài. Với nguồn Git, `--all` và mẫu glob cài một trong số đó và in ra lệnh để thêm skill khác; khi dùng `--update` hoặc cài từ ZIP, chúng dừng lại.

:::tip Bảo vệ glob của shell
Luôn đặt mẫu glob trong dấu ngoặc kép (`"core-*"`) để ngăn shell mở rộng `*` thành tên file trong thư mục hiện tại.
:::

Hữu ích cho pipeline CI/CD và quy trình viết script.

## Cài đặt trực tiếp (Đường dẫn cụ thể) {#direct-install-specific-path}

Cung cấp đường dẫn đầy đủ để cài đặt ngay:

```bash
# GitHub với thư mục con
skillshare install anthropics/skills/skills/pdf
skillshare install google-gemini/gemini-cli/packages/core/src/skills/builtin/skill-creator

# Thư mục con mờ — nếu đường dẫn chính xác không tồn tại, khớp theo tên skill
skillshare install runkids/my-skills/vue-best-practices

# URL đầy đủ
skillshare install github.com/user/repo/path/to/skill

# URL SSH
skillshare install git@github.com:user/repo.git

# URL SSH với thư mục con (dùng dấu phân cách //)
skillshare install git@github.com:user/repo.git//path/to/skill

# Đường dẫn cục bộ
skillshare install ~/Downloads/my-skill
skillshare install /absolute/path/to/skill
```

Đường dẫn cục bộ được sao chép vào thư mục source. Ở chế độ toàn cục, đường dẫn tương đối như `./my-skill` được ghi lại dưới dạng đường dẫn tuyệt đối, để `update` và [`check`](./check.md#local-path-installs) tìm thấy nó từ bất kỳ thư mục nào. Ở chế độ dự án, nó được ghi lại đúng như đã viết, vì `.skillshare/config.yaml` được chia sẻ giữa các máy. Thư mục không có skill, ví dụ đường dẫn gõ sai, sẽ bị từ chối và không có gì được sao chép. Skill bên trong các thư mục công cụ như `.claude` không được tính. Skill được sao chép vào dự án từ đường dẫn tuyệt đối không được ghi vào `config.yaml`, vì đồng đội không có thư mục đó: hãy commit các file của skill. Với `--track`, hoặc khi thư mục skills nằm ngoài dự án, skill vẫn được ghi lại và lệnh cài đặt cảnh báo rằng đồng đội không thể nhận được.

:::tip Phân giải thư mục con mờ
Khi chỉ định đường dẫn thư mục con như `owner/repo/skill-name`, nếu đường dẫn chính xác không tồn tại trong repo, skillshare quét mọi file `SKILL.md` và khớp theo tên cơ sở của thư mục. Nếu nhiều skill cùng tên, lỗi mơ hồ sẽ được hiển thị kèm đường dẫn đầy đủ để bạn có thể chỉ định đường dẫn chính xác.
:::

:::note Không lấy submodule git
skillshare không lấy submodule git. Cài đặt đường dẫn là một submodule, hoặc nằm bên trong một submodule, sẽ thất bại với lỗi nêu tên submodule, commit đã ghim của nó và URL upstream; thay vào đó hãy cài đặt từ repo upstream đó, hoặc sao chép các file vào hub. Khi bạn duyệt toàn bộ repo, `install`, `--track` và `update` cảnh báo về từng submodule mà chúng bỏ qua.
:::

## Cài đặt từ cấu hình (Không có đối số) {#install-from-config-no-arguments}

Khi chạy mà không có đối số source, `skillshare install` đọc siêu dữ liệu skill từ xa đã ghi (chế độ toàn cục) hoặc bản kê khai `skills:` của dự án (chế độ dự án) và cài đặt mọi skill từ xa chưa tồn tại cục bộ. Lệnh cũng cài các agent còn thiếu: [agent đã ghi](#recorded-agents) ở chế độ toàn cục, và [danh sách `agents:`](/docs/understand/agents#share-project-agents) trong dự án:

```bash
# Toàn cục — đọc ~/.config/skillshare/skills/.metadata.json, ~/.config/skillshare/agents/.metadata.json
skillshare install

# Dự án — đọc .skillshare/config.yaml
skillshare install -p
```

Điều này biến siêu dữ liệu/bản kê khai đã ghi thành **thiết lập skill di động** — chia sẻ nó để tái tạo cùng các skill trên bất kỳ máy nào:

```bash
# Thiết lập máy mới
skillshare install       # Khôi phục skill từ xa và tracked repo từ siêu dữ liệu
skillshare sync          # Sync tới các target

# Thành viên mới gia nhập nhóm
git clone github.com/team/project && cd project
skillshare install -p    # Cài đặt skill từ xa và agent trong cấu hình dự án
skillshare sync
```

Skill có `tracked: true` được sao chép với đầy đủ lịch sử git (giống `--track`), để `skillshare update` hoạt động đúng. Skill đã có trên đĩa sẽ bị bỏ qua trừ khi phiên bản ghim của dự án đã thay đổi hoặc thư mục tracked repo [thiếu `.git`](/docs/understand/tracked-repositories#files-without-git). Ngay cả khi đó, skill bạn đã chỉnh sửa, repo có commit của riêng bạn, và thư mục không có bản ghi cài đặt, chẳng hạn skill bạn tự viết, chỉ bị thay thế bằng `--force`; xem [Lockfile](/docs/understand/project-skills#lockfile). Trong một dự án, skill mà đồng đội đã di chuyển trong cấu hình [cũng di chuyển trên máy của bạn](/docs/understand/project-skills#teammate-moves) thay vì được cài đặt lại. Đây là lệnh khôi phục cần chạy sau lần sao chép mới khi các thư mục tracked repo đã bị gitignore và thiếu cục bộ. Với `--json`, các bản sao hiện có bị bỏ qua ngay cả khi lock dự án trỏ tới commit khác; thêm `--force` để đi theo ghim đó. Skill đã di chuyển được liệt kê trong `moved`, và mỗi skill cũng nằm trong `skills`, `skipped` hoặc `failed`; `warnings` cho biết khi việc di chuyển thay đổi việc skill có được bật hay không.

### Agent đã ghi {#recorded-agents}

Ở chế độ toàn cục, các agent và tracked agent repo bạn đã cài được ghi trong `.metadata.json` của nguồn agents (mặc định là `~/.config/skillshare/agents/`), và `skillshare install -g` cài những mục còn thiếu từ nguồn và nhánh đã ghi. Lệnh không bao giờ thay thế file hay thư mục đang có. Agent bạn xóa bằng tay sẽ quay lại; để gỡ hẳn, chạy `skillshare uninstall agents <name> -g`, lệnh này vẫn dùng được khi các file đã mất.

Tracked agent repo được cài bằng phiên bản cũ chưa có bản ghi. Lần chạy `skillshare update agents --all -g` hoặc `skillshare install -g` tiếp theo sẽ thêm bản ghi, trừ repo được cài từ một thư mục con: hãy cài lại repo đó để ghi.

Agent không cài được sẽ được liệt kê, và nằm trong `failed` khi dùng `--json`. Lệnh kết thúc với mã khác 0 khi không có skill nào được ghi và không agent đã ghi nào có mặt, hoặc khi mọi skill đều thất bại.

Bản ghi chỉ đến được máy khác khi file này đến đó. `skillshare push` và `pull` mặc định chỉ mang nguồn skills, nên hãy đặt [`git_root`](/docs/reference/targets/configuration#git-root) là `agents` hoặc `root` để mang cả file này. Dự án thì liệt kê agent trong `config.yaml`: xem [Chia sẻ agent của dự án với đội nhóm](/docs/understand/agents#share-project-agents). Nguồn của một agent đơn lẻ được ghi đúng như bạn đã nhập, giống như skill, vì việc cập nhật dùng đến nó: với repository riêng tư, hãy dùng SSH hoặc [biến môi trường](#private-repositories) thay vì đặt token trong URL.

Skill không thể cài đặt, ví dụ vì source của nó không tới được, vẫn ở trong cấu hình dự án hoặc bản ghi toàn cục, vì vậy chạy lại `skillshare install` sẽ thử lại. Cài đặt hoặc di chuyển skill khác không gỡ nó khỏi danh sách đó. Ở chế độ toàn cục, skill bạn từ chối tại lời nhắc audit sẽ mất bản ghi của nó; rời lời nhắc bằng Esc hoặc Ctrl-C giữ lại bản ghi. Để ngừng cài đặt skill mà source đã mất, hãy chạy [`skillshare uninstall <name>`](./uninstall.md#skills-without-a-folder).

:::tip push/pull so với cài đặt từ cấu hình
`push`/`pull` sync các **file** skill thực tế qua git. `install` từ cấu hình tải lại từ **URL source**. Chúng bổ trợ cho nhau — xem [Sync giữa các máy](/docs/how-to/sharing/cross-machine-sync#alternative-install-from-config) để biết khi nào dùng cách nào.
:::

Khi dùng cài đặt không đối số, `--name`, `--into`, `--track`, `--skill`, `--exclude`, `--all`, `--yes` và `--update` không được hỗ trợ (chúng yêu cầu đối số source). `--dry-run`, `--force`, `--skip-audit` và ghi đè ngưỡng (`--audit-threshold` / `--threshold` / `-T`) hoạt động như mong đợi. Trong một dự án, `--dry-run` không lấy dữ liệu: khi tracked repo, hoặc skill có `.git` riêng, có commit cục bộ, nó chỉ cảnh báo rằng việc di chuyển tới commit đã khóa có thể bị từ chối.

### Cài đặt đóng băng cho CI {#frozen-install}

Với `-p`, `--frozen` biến cài đặt không đối số thành kiểm tra đối chiếu với `.skillshare/skills.lock.json`. Nó không bao giờ ghi lockfile hoặc `config.yaml`. Cài đặt thất bại với mã thoát 1 khi một skill từ xa trong `config.yaml`:

- không có mục lock, hoặc mục của nó được tạo cho source khác;
- có mục không có SHA commit đầy đủ, vì vậy không thể xác minh;
- được cài đặt ở commit khác. `--frozen` không bao giờ di chuyển bản sao đã cài đặt, vì vậy hãy chạy `skillshare install -p` để đưa nó tới commit đã khóa;
- có tên của thư mục không có bản ghi cài đặt, chẳng hạn skill bạn tự viết. Đổi tên thư mục, hoặc thay thế nó bằng `skillshare install -p --force`. Khi tracked repo thiếu `.git`, `install -p` so sánh các tệp với commit đã ghim ngay cả khi thiếu `.metadata.json`. Nếu khớp, lệnh chỉ khôi phục `.git`. Nếu khác, lệnh giữ nguyên thư mục kể cả khi có `--force`.
- có thay đổi cục bộ: file khác với `tree_hash` đã khóa hoặc với những gì đã cài đặt, hoặc thay đổi chưa commit trong bản sao tracked repo.

Lock không đáng tin cậy sẽ thất bại trước khi bất cứ thứ gì được cài đặt. Chỉ các skill còn thiếu mới được cài đặt tại commit đã khóa của chúng, với audit như thường lệ, vì vậy bản sao CI mới sẽ đạt. Skill có source đường dẫn cục bộ không bị khóa và được hiển thị như vậy. Nếu một skill không thể cài đặt, lệnh cũng thoát 1 và báo cáo nó riêng khỏi các không khớp lock.

Nếu `config.yaml` không có danh sách `skills:` nhưng bản ghi cài đặt cục bộ nêu các skill từ xa chưa được cài, `install -p` ghi lại danh sách đó (hãy commit), còn `--frozen` thất bại.

Tracked agent repo được kiểm tra theo cách tương tự với `.skillshare/agents.lock.json`: mỗi repo phải ở đúng commit đã khóa và không có thay đổi chưa commit. File agent đã có mặt thì không được kiểm tra, vì commit của chính dự án đã cho biết đó là phiên bản nào. Agent còn thiếu được cài tại commit đã khóa.

```bash
skillshare install -p --frozen
skillshare check -p --exit-code
```

Lệnh đầu tiên làm job thất bại khi lock và cấu hình không đồng ý. Lệnh thứ hai làm job thất bại khi upstream có commit mà lock chưa có. `--frozen` không thể kết hợp với đối số source, `--dry-run` hoặc `--force`, và nó thất bại thay vì tạo `.skillshare/config.yaml` khi dự án không có file này. Nó chỉ hoạt động ở chế độ dự án (`-p`, hoặc chạy bên trong dự án, vì chế độ toàn cục không có lockfile). Nó không bao giờ tự động bật.

Với `--json`, `failed` cũng liệt kê skill không khớp hoặc cài đặt thất bại, và mảng `frozen` liệt kê `{name, status, commit}` cho từng skill, và cho từng agent kèm `"kind": "agent"`. `status` là `match`, `local`, `not_locked`, `source_differs`, `no_commit`, `commit_differs`, `tree_differs` hoặc `install_failed`.

## Chế độ dự án {#project-mode}

Cài đặt skill vào thư mục `.skillshare/skills/` của dự án:

```bash
# Cài đặt skill vào dự án
skillshare install anthropics/skills/skills/pdf -p

# Cài đặt vào thư mục con trong dự án
skillshare install anthropics/skills -s pdf --into tools -p
# → .skillshare/skills/tools/pdf/

# Cài đặt mọi skill từ xa từ cấu hình (cho thành viên mới)
skillshare install -p
```

:::caution Đừng cài đặt gốc dự án vào chính nó
Ở chế độ dự án, cài đặt đường dẫn cục bộ phân giải thành gốc dự án (ví dụ `skillshare install ./ -p`) sẽ bị từ chối — sao chép gốc vào cây con `.skillshare/skills/` của chính nó sẽ đệ quy vào đích. Thay vào đó hãy trỏ tới thư mục con skill cụ thể:

```bash
skillshare install ./my-skill -p
```

Bộ bảo vệ này áp dụng cho cả CLI và Web UI ([`skillshare ui`](./ui.md)).
:::

### Khác biệt như thế nào {#how-it-differs}

| | Toàn cục | Dự án (`-p`) |
|---|---|---|
| Đích | `~/.config/skillshare/skills/` | `.skillshare/skills/` |
| `--track` | Được hỗ trợ | Được hỗ trợ |
| Cập nhật cấu hình | Tự động đối chiếu `skills:` trong `config.yaml` | Tự động đối chiếu `skills:` trong `.skillshare/config.yaml` |
| Cài đặt không đối số | Cài đặt mọi skill liệt kê trong cấu hình | Cài đặt mọi skill liệt kê trong cấu hình |

Cài đặt lại skill từ source hoặc nhánh khác (sau khi gỡ cài đặt, hoặc đè lên bản sao hiện có bằng `--force`) thay thế mục của nó trong `.skillshare/config.yaml` và ghim của nó trong `skills.lock.json`, để đồng đội cài đặt từ source mới. Các mục khác không bao giờ bị viết lại từ bản ghi cài đặt của máy này.

Các lệnh thay đổi skill hoặc agent đã cài đặt của dự án sẽ lần lượt thực hiện: `install -p`, `update`, `uninstall`, `move`, `link`, `unlink`, `trash restore`, cài đặt từ `search`, bundle plugin và cùng các hành động trong dashboard. Điều này hoạt động miễn là mọi lần chạy dùng cùng thư mục trạng thái (`XDG_STATE_HOME`) và, trên macOS, viết đường dẫn dự án với cùng chữ hoa/chữ thường. Trong khi một lệnh đang chạy, lệnh khác chờ tối đa một phút (10 giây trong dashboard) để nó kết thúc, rồi dừng mà không thay đổi gì, với thông báo `another skillshare process is still changing this project; retry when it finishes`. (`plugin update --all` cập nhật plugin gốc trước và chỉ chờ các bundle của nó.) Lệnh đang chờ tại lời nhắc cũng giữ dự án, vì vậy hãy trả lời hoặc hủy lời nhắc để lệnh kia tiếp tục. `--dry-run` chỉ chờ khi `.skillshare/config.yaml` thiếu và bị Git bỏ qua (`init -p --config local`), vì khi đó nó ghi file mới. Khi thư mục trạng thái không thể dùng (không ghi được, như với người dùng CI không có thư mục nhà, hoặc không phải đường dẫn tuyệt đối), lệnh tiếp tục mà không chờ và in cảnh báo (với `--json`, `install` đưa nó vào `warnings` và các lệnh khác in ra stderr; dashboard ghi vào nhật ký của nó, và màn hình Trash không hiển thị): hãy chạy từng lệnh một ở đó.

**Tracked repo ở chế độ dự án** hoạt động giống toàn cục — repo được sao chép với `.git` được giữ nguyên và thêm vào `.skillshare/.gitignore` (file này cũng bỏ qua `.skillshare/logs/`, `.skillshare/trash/`, `.skillshare/backups/` và các file `.metadata.json` theo mặc định). Cờ `tracked: true` tự động được ghi vào `.skillshare/config.yaml`:

```bash
skillshare install github.com/team/skills --track -p
skillshare sync
```

Xem [Thiết lập dự án](/docs/how-to/sharing/project-setup) để biết hướng dẫn đầy đủ.

## Tùy chọn {#options}

| Cờ | Dạng ngắn | Mô tả |
|------|-------|-------------|
| `--name <name>` | | Ghi đè tên đã cài đặt khi đúng một skill được cài đặt |
| `--into <dir>` | | Cài đặt vào thư mục con (ví dụ `--into frontend` hoặc `--into frontend/react`) |
| `--force` | `-f` | Ghi đè skill hiện có; ghi đè việc chặn audit từ các phát hiện (không phải quét thất bại) và kiểm tra trùng lặp chéo đường dẫn. Nếu phiên bản mới cài đặt thất bại hoặc bị chặn, skill đã cài đặt được giữ lại. Skill mà thư mục của nó chứa skill khác được cài đặt riêng sẽ bị từ chối |
| `--update` | `-u` | Cập nhật nếu tồn tại (git pull hoặc cài đặt lại) |
| `--branch <ref>` | `-b` | Nhánh Git, thẻ hoặc SHA commit để cài đặt từ đó (mặc định: nhánh mặc định của remote) |
| `--track` | `-t` | Giữ `.git` cho tracked repos. Không thể kết hợp với `--all`, `--yes`, `--skill` hoặc `--agent`. |
| `--kind <skill\|agent>` | | Giới hạn cài đặt ở một loại tài nguyên |
| `--agent <names>` | `-a` | Chọn agent cụ thể từ repo hoặc thư mục cục bộ (phân tách bằng dấu phẩy) |
| `--skill` | `-s` | Chọn skill cụ thể từ repo nhiều skill hoặc thư mục cục bộ (phân tách bằng dấu phẩy; hỗ trợ mẫu glob như `core-*` và đường dẫn tương đối so với nguồn như `skills/pdf`). Từ chối `--all` và `--yes`. |
| `--exclude` | | Bỏ qua skill cụ thể trong khi cài đặt (phân tách bằng dấu phẩy; hỗ trợ mẫu glob như `test-*`) |
| `--all` | | Cài đặt mọi skill đã khám phá mà không có lời nhắc chọn |
| `--yes` | `-y` | Tự động chấp nhận mọi lời nhắc (thân thiện với CI/CD). Phát hiện audit vẫn được hỏi trên terminal |
| `--skip-audit` | | Bỏ qua audit bảo mật cho lần cài đặt này |
| `--audit-threshold <t>`, `--threshold <t>` | `-T` | Ghi đè ngưỡng chặn audit cho lệnh này (`critical\|high\|medium\|low\|info`; dạng ngắn: `c\|h\|m\|l\|i`, cộng thêm `crit`, `med`) |
| `--audit-verbose` | | Hiển thị đầy đủ phát hiện audit cho từng skill (mặc định: tóm tắt gọn) |
| `--project` | `-p` | Cài đặt vào `.skillshare/skills/` của dự án |
| `--global` | `-g` | Cài đặt vào `~/.config/skillshare/skills/` toàn cục |
| `--dry-run` | `-n` | Chỉ xem trước |
| `--frozen` | | Với `-p` và không có đối số source: thất bại trừ khi mọi skill từ xa khớp `.skillshare/skills.lock.json` và mọi tracked agent repo khớp `.skillshare/agents.lock.json`, và không bao giờ ghi hai file đó ([Cài đặt đóng băng cho CI](#frozen-install)) |
| `--from-command <command>` | | Cài đặt các skill đi kèm một CLI bằng cách chạy lệnh cài đặt của nó, và chạy lại khi cập nhật ([Skill đi kèm một CLI](#cli-skills)). Dùng thay cho đối số source |
| `--json` | | Xuất dưới dạng JSON không tương tác; chọn tất cả khi không có bộ lọc `--skill`/`--agent`. Skill và agent hiện có yêu cầu `--force` để ghi đè; chặn audit vẫn áp dụng |

## Đầu ra JSON {#json-output}

```bash
skillshare install anthropics/skills --json
```

Chỉ đầu ra JSON sẽ giữ nguyên skill và agent hiện có. Truyền `--force` rõ ràng để ghi đè chúng. Mảng `skipped` báo cáo tên bị bỏ qua bởi kiểm tra trùng lặp; xung đột khác trả về `error` hoặc xuất hiện trong `failed`. Mảng `skills` chỉ chứa tên đã cài đặt. Khi không thể tìm thấy hoặc tạo dự án, chẳng hạn `install -p --dry-run` trong thư mục không có dự án, đầu ra chỉ là `{"error": "..."}`.

Đối với source skill rõ ràng, untracked, thêm `--dry-run --json` để đọc mảng `planned` gồm các đối tượng `{name, path}` mà không cài đặt. Với source Git, đầu ra dry-run cũng bao gồm `clone_url` (URL clone Git đã phân giải) và `branch` khi phân giải được nhánh hoặc ref. Tên là tên cài đặt của CLI; đường dẫn Git tương đối với gốc repo (bao gồm bất kỳ thư mục con đã chọn nào), và skill cục bộ dùng `.`, hoặc đường dẫn của nó trong thư mục khi được chọn bằng `--skill`. Agent mà cài đặt sẽ thêm cũng được liệt kê, với `"kind": "agent"`. Kế hoạch tuân theo rules khám phá, `.skillignore` và chọn lọc. Không có bộ lọc chọn, chế độ JSON chọn mọi skill. `skills` vẫn chỉ báo cáo tên đã cài đặt và trống trong lần chạy thử. Source đã khám phá không có skill nào được chọn trả về `planned: []`; cài đặt tracked và dựa trên cấu hình không cung cấp trường này. Đích hiện có và trùng lặp chéo đường dẫn không chặn bản xem trước chỉ đọc này.

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "skills": ["pdf", "commit", "review"],
  "skipped": [],
  "failed": [],
  "duration": "2.345s"
}
```

Khi dùng `--into`, trường `into` được bao gồm:

```bash
skillshare install anthropics/skills --json --into frontend
```

```json
{
  "source": "anthropics/skills",
  "tracked": false,
  "dry_run": false,
  "into": "frontend",
  "skills": ["pdf", "commit"],
  "skipped": [],
  "failed": [],
  "duration": "1.890s"
}
```

Đối với cài đặt chỉ agent, đầu ra JSON vẫn dùng mảng `skills` để báo cáo tên đã cài đặt:

```bash
skillshare install github.com/user/agents --kind agent --json
```

```json
{
  "source": "github.com/user/agents",
  "tracked": false,
  "dry_run": false,
  "skills": ["reviewer", "tutor"],
  "skipped": [],
  "failed": [],
  "duration": "1.234s"
}
```

Khi cài đặt thất bại toàn bộ, ví dụ khi audit bảo mật chặn tracked repo, một skill duy nhất, hoặc mọi skill từ một source hoặc từ cấu hình, lệnh thoát khác 0 và trường `error` cho biết lý do, nêu tên từng skill thất bại. Khi chỉ một số skill thất bại, chúng được liệt kê trong `failed` và lệnh thoát 0. Riêng cài đặt từ cấu hình sẽ thoát khác 0 khi `group` của một skill không thể chứa nó (group là một skill, nằm trong một skill, là một file hoặc nằm trong một tracked repo), kể cả với `--dry-run` và khi các skill khác đã được cài đặt. Khi một lần cài đặt từ source bị gián đoạn hoặc không lưu được bản ghi, `failed` cũng liệt kê các skill chưa được xử lý, và lệnh thoát khác 0. Nếu bất kỳ agent đã chọn nào thất bại, lệnh thoát khác 0 và `error` nêu tên từng agent thất bại, ngay cả khi skill đã cài đặt. Thêm `--force` để cài đặt bất chấp phát hiện audit. Với `--frozen`, bất kỳ không khớp hoặc cài đặt thất bại nào cũng thoát 1 và skill của nó được liệt kê trong `failed`, ngay cả khi các skill khác khớp.

```json
{
  "source": "github.com/user/evil-skills",
  "tracked": true,
  "dry_run": false,
  "skills": [],
  "skipped": [],
  "failed": [],
  "duration": "0.412s",
  "error": "blocked by security audit (use --force to override)"
}
```

## Phát hiện trùng lặp {#duplicate-detection}

skillshare tự động phát hiện khi bạn sắp cài đặt thứ đã tồn tại:

### Cài đặt lại cùng repo {#same-repo-reinstall}

Nếu skill đã tồn tại và được cài đặt từ **cùng repo**, skillshare bỏ qua nó kèm cảnh báo thay vì thất bại:

```bash
skillshare install anthropics/skills/skills/pdf
# ✓ Installed pdf

skillshare install anthropics/skills/skills/pdf
# ⊘ pdf — already installed from same repo
```

Dùng `--update` để làm mới, hoặc `--force` để ghi đè.

Đối với từng skill cài từ Git hoặc đường dẫn cục bộ có hash file đã ghi, `install --update` kiểm tra các sửa đổi, bổ sung và xóa cục bộ, kể cả trong `--dry-run`. Hãy lưu các thay đổi đó ở nơi khác trước khi dùng `--force` để loại bỏ chúng.

Đối với một skill, `--update` chỉ làm mới những gì đã cài đặt từ source đó. Nếu thư mục nó sẽ ghi vào, ví dụ qua `--name`, chứa skill bạn tự viết hoặc skill từ nơi khác, cài đặt sẽ thất bại; thêm `--force` để ghi đè. Thư mục gồm nhiều skill mà có thứ gì đó đã được thêm vào chỉ bị thay thế bởi `--force` không có `--update`.

Chỉ skill giống hệt của repo đó mới bị bỏ qua. Nếu skill khác của cùng repo sẽ chiếm thư mục, ví dụ qua `--name`, cài đặt sẽ thất bại dưới dạng xung đột, như mô tả [bên dưới](#conflict-with-different-repo).

`--update` trên tracked repo đã checkout ra khỏi nhánh đã ghi của nó sẽ từ chối pull, như [`update`](./update.md#handling-conflicts).

`--update` trên tracked repo phía sau [liên kết source được đi theo](../targets/configuration.md#follow_source_links) sẽ từ chối pull trong khi bản sao đó có thay đổi chưa commit. Hãy commit hoặc stash trước.

### Trùng lặp chéo đường dẫn {#cross-path-duplicate}

Nếu repo đã được cài đặt ở một vị trí và bạn cố cài đặt nó ở vị trí **khác**, skillshare chặn thao tác:

```bash
# Cài đặt đầu tiên (vào thư mục con)
skillshare install runkids/feature-radar --into feature-radar

# Sau đó, quên mất lần cài đặt đầu tiên
skillshare install runkids/feature-radar
# ✗ this repo is already installed at skills/feature-radar/scan (and 2 more)
#   Use 'skillshare update' to refresh, or reinstall with --force to allow duplicates
```

Điều này ngăn trùng lặp vô ý giữa các đường dẫn khác nhau. Dùng `--force` để cho phép một cách có chủ ý.

### Xung đột với repo khác {#conflict-with-different-repo}

Nếu thư mục đích tồn tại nhưng được cài đặt từ repo **khác**, thông báo lỗi bao gồm source gốc:

```bash
skillshare install owner/repo-b --name my-skill
# ✗ my-skill already exists (installed from https://github.com/owner/repo-a.git). To overwrite, run the same install again with --force ("Force overwrite" in the dashboard). --force replaces everything the install selects and accepts its audit findings; to replace only one, select it with -s <name> instead of --all or --yes.
```

Chạy lại lệnh của chính bạn với `--force` được thêm vào, và giữ các tùy chọn khác của nó, chẳng hạn `--name` và `--into`. `--force` áp dụng cho mọi thứ lệnh chọn, và chấp nhận phát hiện audit của chúng, vì vậy để chỉ thay thế một số skill, hãy dùng `--skill` thay cho `--all` hoặc `--yes`. `--json` cũng chọn mọi thứ trừ khi bạn nêu tên chúng. Với `--track`, nó luôn thay thế toàn bộ repo.

Nếu tên thuộc về thư mục nhóm các skill khác, `--force` xóa thư mục đó cùng mọi skill trong đó, vì vậy thay vào đó hãy cài đặt dưới tên khác (`--name`) hoặc vào thư mục khác (`--into`).

### Thư mục không có bản ghi cài đặt {#folder-without-an-install-record}

Một thư mục có thể thiếu bản ghi cài đặt, ví dụ khi ổ đĩa đầy trong lúc lưu bản ghi. Hãy chạy lại đúng lệnh cài đặt đó: nếu thư mục chứa chính xác skill bạn đang cài, chỉ bản ghi được thêm vào và thư mục giữ nguyên. Nếu có bất kỳ khác biệt nào, trừ các tệp do hệ thống thêm vào như `.DS_Store`, thư mục được giữ lại và lệnh cài đặt báo rằng nó đã tồn tại.

## Tình huống phổ biến {#common-scenarios}

**Tên cài đặt mặc định:** Skill giữ tên thư mục của chúng. Nếu tên đó là tên chung `skill` hoặc `skills`, thay vào đó `name` frontmatter hợp lệ trong `SKILL.md` sẽ được dùng, viết thường với khoảng trắng chuẩn hóa thành dấu gạch nối (ví dụ `MinerU Document Extractor` → `mineru-document-extractor`). Tên frontmatter thiếu, không hợp lệ hoặc xung đột quay về tên thư mục. `--name` ghi đè mặc định này. Cập nhật giữ nguyên tên cài đặt hiện có, và `--track` giữ cách đặt tên repo hiện có của nó.

**Cài đặt với tên tùy chỉnh:**
```bash
skillshare install google-gemini/gemini-cli/.../skill-creator --name my-creator
# Installed as: ~/.config/skillshare/skills/my-creator/
```

`--name` chỉ hoạt động khi cài đặt phân giải thành một skill duy nhất.
Ở chế độ `--track`, tên tùy chỉnh được lưu dưới dạng thư mục tracked repo (tự động thêm tiền tố `_`) và không được chứa dấu phân cách đường dẫn hoặc `..`.
`--track` chấp nhận đường dẫn cục bộ khi đường dẫn đó là gốc của repo git (nó được sao chép như `file:///path`); đối với bất kỳ thư mục cục bộ nào khác, hãy cài đặt mà không có `--track`. Với `--track --force`, tracked repo hiện có chỉ bị thay thế sau khi lần sao chép mới thành công, vì vậy cài đặt lại thất bại giữ lại repo cũ; source cục bộ (đường dẫn hoặc URL `file://`) là, hoặc nằm bên trong, tracked repo đó sẽ bị từ chối. Tracked repo cài đặt từ thư mục con chỉ chứa thư mục con đó; track thư mục con khác của cùng repo sẽ bị từ chối thay vì bị bỏ qua như đã cài đặt (xem [Tracked repo](../../understand/tracked-repositories.md#installing-a-tracked-repo)).

```bash
# ✅ Một skill duy nhất (hoạt động)
skillshare install comeonzhj/Auto-Redbook-Skills --name haha

# ❌ Nhiều skill đã khám phá (lỗi)
skillshare install anthropics/skills --name my-skill
```

**Buộc ghi đè hiện có:**
```bash
skillshare install ~/my-skill --force
```

**Cập nhật skill hiện có:**
```bash
# Theo tên skill (dùng source đã lưu)
skillshare install pdf --update

# Theo đường dẫn của nó, khi nó nằm trong thư mục
skillshare install tools/docx --update

# Theo URL source
skillshare install anthropics/skills/skills/pdf --update
```

Ở chế độ dự án, `--update` giữ bí danh đã cài đặt khi đường dẫn tương đối và tuyệt đối tham chiếu cùng source cục bộ. Giữ cùng thư mục `--into`.

Với `--update`, đường dẫn của skill đã cài đặt thắng dạng viết tắt GitHub `owner/repo` trông giống hệt. Để cài đặt từ repo đó, hãy dùng URL đầy đủ của nó, hoặc nêu tên những gì bạn muốn bằng `--skill` hoặc `--track`.

**Cài đặt vào thư mục con:**
```bash
# Sắp xếp theo danh mục
skillshare install ~/my-skill --into frontend
# → ~/.config/skillshare/skills/frontend/my-skill/

# Lồng nhau nhiều cấp
skillshare install anthropics/skills -s pdf --into frontend/react
# → ~/.config/skillshare/skills/frontend/react/pdf/

# Sau khi sync, target hiển thị tên phẳng: frontend__my-skill, frontend__react__pdf
```

Xem [Sắp xếp skill](/docs/how-to/daily-tasks/organizing-skills) để biết chiến lược thư mục.

**Cài đặt từ nhánh cụ thể:**
```bash
# Cài đặt thông thường từ một nhánh
skillshare install github.com/team/skills --branch develop --all

# Track nhánh cụ thể
skillshare install github.com/team/skills --track --branch frontend

# Cùng repo, nhánh khác nhau (dùng --name để tránh va chạm)
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

**Ghim vào thẻ hoặc SHA commit (cài đặt có thể tái tạo):**
```bash
# Ghim vào thẻ phát hành
skillshare install github.com/team/skills --branch v1.2.0 --all

# Ghim vào commit chính xác (SHA đầy đủ hoặc rút gọn)
skillshare install github.com/team/skills --branch 8f14e45fceea167a5a36dedd4bea2543ce848564 --all
```

URL web ghim theo cùng cách: `skillshare install github.com/team/skills/tree/v1.2.0/skills/foo` cài đặt từ thẻ `v1.2.0`. URL GitLab (`-/tree/<ref>/`) và Bitbucket (`src/<ref>/`) cũng hoạt động. Tên nhánh chứa `/`, chẳng hạn `tree/feature/x/skills/foo`, được khớp với các nhánh và thẻ của remote. Ref mà remote không còn có, chẳng hạn `tree/master/` sau khi đổi tên thành `main`, làm cài đặt thất bại thay vì quay về nhánh mặc định. Liên kết `tree/HEAD/`, mà GitHub dùng cho nhánh mặc định, cài đặt từ nhánh mặc định của remote. `--branch` rõ ràng ghi đè ref trong URL.

Trong dự án, bạn thường không cần điều này: `.skillshare/skills.lock.json` đã ghim mọi skill từ xa vào commit nó được cài đặt từ đó, và `skillshare update` di chuyển ghim. Xem [Lockfile](/docs/understand/project-skills#lockfile).

Ref đã ghim được lưu trong siêu dữ liệu skill, vì vậy `skillshare update` cài đặt lại cùng bản sửa đổi và `skillshare check` báo cáo ghim SHA là đã cập nhật mà không liên hệ remote. `--track` yêu cầu một nhánh: thẻ hoặc SHA commit để lại bản sao ở trạng thái tách rời mà không có gì cho `skillshare update` pull, vì vậy cài đặt bị từ chối.

**Cài đặt repo nhóm (tracked):**
```bash
skillshare install addyosmani/web-quality-skills --track --name team-skills
```

```text
$ skillshare install addyosmani/web-quality-skills --track --name team-skills
✓ Source    github.com/addyosmani/web-quality-skills
  Found     6 skills
  Skills    accessibility, best-practices, core-web-vitals, performance, seo, web-quality-audit
! Audit     63 findings: HIGH=1, MEDIUM=1, LOW=60, INFO=1 — findings detected, but none at/above block threshold (CRITICAL) · risk CRITICAL (100/100)
✓ Install   _team-skills → ~/.config/skillshare/skills/_team-skills · 1.9s

Next
  skillshare sync                 link them into your targets
  skillshare update _team-skills  update this repo later
```

## Repo riêng tư {#private-repositories}

### SSH (khuyến nghị) {#ssh-recommended}

SSH là phương pháp đơn giản nhất — nếu khóa SSH của bạn đã được cấu hình, nó hoạt động ngay:

```bash
skillshare install git@github.com:org/private-skills.git --track
skillshare install git@gitlab.com:org/skills.git --track
skillshare install git@bitbucket.org:team/skills.git --track
skillshare install git@ssh.dev.azure.com:v3/org/project/skills --track

# Có thư mục con
skillshare install git@github.com:org/skills.git//frontend-react
```

### HTTPS với Token {#https-with-token}

Đặt biến môi trường thích hợp và dùng URL HTTPS thông thường. skillshare tự động phát hiện token và chèn nó trong quá trình sao chép:

```bash
export GITHUB_TOKEN=ghp_your_token
skillshare install https://github.com/org/private-skills.git --track
```

| Nền tảng | Biến môi trường | Loại token |
|----------|---------|------------|
| `github.com` | `GITHUB_TOKEN` | Token truy cập cá nhân (phạm vi `repo`) |
| `gitlab.com` | `GITLAB_TOKEN` | Token truy cập cá nhân hoặc token job CI |
| Bitbucket | `BITBUCKET_TOKEN` | Token repo, hoặc mật khẩu ứng dụng (với `BITBUCKET_USERNAME`) |
| Azure DevOps | `AZURE_DEVOPS_TOKEN` | Token truy cập cá nhân (phạm vi Code: Read) |
| Gitea | `GITEA_TOKEN` | Token truy cập (repo: Read) |
| CNB | `CNB_TOKEN` | Token truy cập có quyền đọc repo |
| Bất kỳ máy chủ nào | `SKILLSHARE_GIT_TOKEN` | Phương án dự phòng chung |

Token của nhà cung cấp chỉ được gửi qua HTTPS trên cổng mặc định (hoặc 443): `github.com`, `gitlab.com`, `bitbucket.org`, `dev.azure.com`, `*.visualstudio.com`, `gitea.com` và `cnb.cool`. Gitea/CNB tự lưu trữ yêu cầu tên máy chủ chính xác trong `gitea_hosts`/`cnb_hosts`, ngay cả khi tên của nó chứa tên nhà cung cấp. Đối với GitHub/GitLab tự lưu trữ hoặc máy chủ khác, hãy dùng trình trợ giúp thông tin xác thực Git theo phạm vi máy chủ, hoặc chỉ đặt `SKILLSHARE_GIT_TOKEN` cho lần gọi dự định. Phương án dự phòng chung đó có thể được gửi tới **bất kỳ source HTTPS nào**; tên trông giống nhà cung cấp không ủy quyền token của nhà cung cấp.

Biến riêng theo nền tảng được ưu tiên hơn `SKILLSHARE_GIT_TOKEN`.

Token tới git qua trình trợ giúp thông tin xác thực theo phạm vi máy chủ và cổng của URL, vì vậy nó không bao giờ xuất hiện trong đối số tiến trình như đầu ra `ps`. Trong khi token áp dụng cho một máy chủ và cổng, git không hỏi trình trợ giúp thông tin xác thực hoặc keychain của riêng bạn cho địa chỉ đó và không lưu gì ở đó.

Đừng đặt token ngay trong URL. `config.yaml` và `skills.lock.json` của dự án, cũng như chỉ mục mà [`hub index`](./hub.md) ghi ra, không chứa thông tin đăng nhập của URL nguồn, nên đồng đội cần có quyền truy cập riêng vào repo. Máy đã cài bằng thông tin đăng nhập giữ lại nó để cập nhật, trong bản ghi cài đặt (`.metadata.json`) và trong bản clone của tracked repo; `skillshare push` mang theo bản ghi global. Đến v0.38.10, các tệp dự án và chỉ mục cũng chứa thông tin đăng nhập. Chạy lại `hub index` để có chỉ mục sạch. Việc cập nhật và `install -p` không thay đổi các mục dự án đã chứa thông tin đăng nhập, vì đồng đội có thể đang cài bằng nó: [`skillshare doctor -p`](./doctor.md) liệt kê các mục đó. Hãy xóa nó khỏi URL trong cả hai tệp và thu hồi token đã được commit. Máy đã cài bằng token đó vẫn tiếp tục dùng nó cho đến khi bạn cài lại một lần bằng URL không có thông tin đăng nhập, kèm các tùy chọn như lần đầu, chẳng hạn `--track` hoặc `--into`, và `--force`, tùy chọn này bỏ các thay đổi cục bộ.

Tài liệu token chính thức:
- GitHub: [Quản lý token truy cập cá nhân của bạn](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)
- GitLab: [Tổng quan token](https://docs.gitlab.com/security/tokens/)
- Bitbucket: [Token truy cập](https://support.atlassian.com/bitbucket-cloud/docs/access-tokens/)
- Azure DevOps: [Dùng token truy cập cá nhân](https://learn.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate?view=azure-devops)

Đối với mật khẩu ứng dụng Bitbucket, cũng đặt tên người dùng của bạn:

```bash
export BITBUCKET_USERNAME=your_bitbucket_username
export BITBUCKET_TOKEN=your_app_password
skillshare install https://bitbucket.org/team/skills.git --track
```

### Ví dụ CI/CD {#cicd-examples}

**GitHub Actions:**

```yaml
- name: Install shared skills
  env:
    GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
  run: skillshare install https://github.com/org/skills.git --track
```

**GitLab CI:**

```yaml
install-skills:
  script:
    - skillshare install https://gitlab.com/org/skills.git --track
  variables:
    GITLAB_TOKEN: $CI_JOB_TOKEN
```

**Bitbucket Pipelines:**

```yaml
- step:
    name: Install shared skills
    script:
      - skillshare install https://bitbucket.org/team/skills.git --track
    env:
      BITBUCKET_USERNAME: $BITBUCKET_USERNAME   # cho mật khẩu ứng dụng
      BITBUCKET_TOKEN: $BITBUCKET_TOKEN
```

**Azure Pipelines:**

```yaml
- script: skillshare install https://dev.azure.com/org/project/_git/skills --track
  env:
    AZURE_DEVOPS_TOKEN: $(System.AccessToken)
```

## Quét bảo mật {#security-scanning}

Mọi skill đều tự động được quét tìm mối đe dọa bảo mật trong quá trình cài đặt:

- Phát hiện ở ngưỡng chặn trở lên **chặn cài đặt**. Ngưỡng là `audit.block_threshold`, nếu không đặt thì là mức của `audit.profile`, nếu không nữa thì là `CRITICAL`; dự án lấy từ cấu hình toàn cục những gì nó không đặt. Trên terminal, bạn được hỏi trước: xem [Xác nhận tương tác](#interactive-confirmation)
- Nếu quét không thể chạy (ví dụ `audit-rules.yaml` có regex không hợp lệ), cài đặt bị chặn và bị gỡ. `--force` không ghi đè điều này; hãy sửa nguyên nhân hoặc dùng `--skip-audit`
- Phát hiện thấp hơn được hiển thị dưới dạng cảnh báo và bao gồm ngữ cảnh điểm rủi ro
- `audit.block_threshold` chỉ kiểm soát mức chặn; nó **không** tắt quét
- Không có công tắc cấu hình để luôn bỏ qua audit; dùng `--skip-audit` cho từng lệnh khi cần
- Bạn có thể ghi đè ngưỡng cho từng lệnh bằng `--audit-threshold`, `--threshold` hoặc `-T`

Ví dụ cấu hình ngưỡng:

```yaml
audit:
  block_threshold: HIGH
```

```bash
# Bị chặn — phát hiện mối đe dọa nghiêm trọng
skillshare install evil-skill
# → Installation blocked at active threshold. Use --force to override.

# Buộc cài đặt bất chấp cảnh báo
skillshare install suspicious-skill --force

# Bỏ qua quét hoàn toàn (dùng thận trọng)
skillshare install suspicious-skill --skip-audit

# Ghi đè ngưỡng cho từng lệnh (cùng ý nghĩa)
skillshare install suspicious-skill --audit-threshold high
skillshare install suspicious-skill --threshold high
skillshare install suspicious-skill -T h
```

Dùng `--force` để ghi đè quyết định chặn từ phát hiện, hoặc `--skip-audit` để bỏ qua quét hoàn toàn. Xem [audit](/docs/reference/commands/audit) để biết chi tiết quét.

### Xác nhận tương tác {#interactive-confirmation}

Trên terminal, skill hoặc agent mà phát hiện của nó đạt ngưỡng sẽ không bị chặn ngay. `install` liệt kê các phát hiện và hỏi, với **No** là mặc định. Điều này bao gồm mọi skill của cài đặt `--all` hoặc nhiều skill và cài đặt từ cấu hình:

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Destructive command in a shell snippet (SKILL.md:12)
? Install anyway?   Yes   No
```

- **Yes** cài đặt skill và ghi lại các phát hiện đã chấp nhận trong `.metadata.json`, như `--force`, để `skillshare update` sau này không chặn lại vì những phát hiện đó
- **No** in `Cancelled. Nothing was installed.` và không ghi gì. Skill đã cài đặt vẫn giữ nguyên. Lệnh báo cáo nó bị chặn bởi audit bảo mật và thoát với mã khác 0

Không có terminal, và với `--json`, không có gì được hỏi: cài đặt bị chặn và lệnh thoát với mã khác 0, như trước. `--force` và `--skip-audit` giữ nguyên ý nghĩa của chúng. Quét không thể chạy không bao giờ được đề nghị xác nhận. `--yes` chỉ chọn mọi skill; nó không trả lời câu hỏi này. Tracked repos cài đặt bằng `--track` không được hỏi; chúng vẫn bị chặn trừ khi bạn dùng `--force`. Bản sao di chuyển tới commit đã ghim trong lockfile được hỏi theo cùng cách, ngoại trừ với `--frozen`, lệnh không bao giờ hỏi.

Quyết định cài đặt dùng **mức độ nghiêm trọng của phát hiện so với ngưỡng**. Điểm/nhãn rủi ro được báo cáo để có ngữ cảnh và tự nó không chặn cài đặt. Theo mặc định, phát hiện audit được hiển thị dưới dạng tóm tắt gọn (nhóm theo mức độ nghiêm trọng và thông báo). Dùng `--audit-verbose` để xem danh sách đầy đủ.

### Audit gate của tracked repo (`--track`) {#tracked-repo-audit-gate---track}

Tracked repos dùng cùng mô hình ngưỡng, nhưng phạm vi quét và xử lý thất bại nghiêm ngặt hơn:

- Cài đặt `--track` mới quét **toàn bộ repo đã sao chép** (không chỉ một thư mục skill)
- Phát hiện ở mức/trên ngưỡng chặn cài đặt trừ khi dùng `--force`
- Quét không thể chạy cũng chặn cài đặt, ngay cả với `--force`
- Khi cài đặt mới bị chặn, skillshare tự động gỡ repo đã sao chép khỏi source
- Nếu dọn dẹp tự động thất bại, cài đặt trả về lỗi rõ ràng và bảo bạn tự gỡ đường dẫn thủ công

Cập nhật tracked repo qua cài đặt (`skillshare install <repo> --track --update`) dùng cùng audit gate ứng viên cách ly:

- Pull và audit diễn ra trong bản sao tạm thời, không phải thư mục source đang hoạt động
- Từ chối hoặc lỗi quét giữ nguyên bản sao đang hoạt động và siêu dữ liệu
- Phê duyệt công bố đúng commit đã audit mà không pull upstream lần nữa
- `--force` có thể ghi đè phát hiện, nhưng không thể ghi đè lỗi quét

### `--force` so với `--skip-audit` {#--force-vs---skip-audit}

Cả hai đều có thể mở chặn cài đặt, nhưng chúng làm những việc khác nhau:

| Cờ | Thực thi audit | Điều gì xảy ra |
|------|------------------|--------------|
| `--force` | Audit vẫn chạy | Phát hiện vẫn được tạo/ghi nhật ký; cài đặt tiếp tục ngay cả khi đạt ngưỡng |
| `--skip-audit` | Audit bị bỏ qua | Không thực hiện quét cho lần cài đặt này |

Cách dùng khuyến nghị:

- Ưu tiên `--force` khi bạn vẫn muốn thấy phát hiện.
- Chỉ dùng `--skip-audit` khi bạn cố ý cần bỏ qua quét.
- Nếu cả hai đều được đặt, `--skip-audit` được ưu tiên trong thực tế (quét bị bỏ qua).

## Loại trừ skill {#excluding-skills}

### Cờ `--exclude` {#--exclude-flag}

Bỏ qua skill cụ thể khi cài đặt từ repo nhiều skill. Hỗ trợ cả tên chính xác và **mẫu glob**:

```bash
# Cài đặt tất cả ngoại trừ skill cụ thể
skillshare install anthropics/skills --all --exclude cli-sentry,delayed-command

# Loại trừ theo mẫu glob
skillshare install anthropics/skills --all --exclude "test-*"

# Cũng hoạt động với -y
skillshare install org/skills -y --exclude internal-tool

# Kết hợp với --skill để kiểm soát chi tiết
skillshare install org/skills -s pdf,commit,docs --exclude docs
```

Khi skill bị loại trừ, thông báo hiển thị những gì đã bị bỏ qua: `Excluded 2 skills: cli-sentry, delayed-command`.

`--exclude` nhận tên, không nhận đường dẫn. Khi có hai skill tên `b[2]` và `b2`, `--exclude "b[2]"` chỉ bỏ qua `b[2]`: tên khớp chính xác được ưu tiên hơn mẫu.

:::note Yêu cầu khám phá nhiều skill
`--exclude` chỉ hoạt động khi cài đặt từ **repo git**, hoặc thư mục cục bộ với `--skill`, chứa nhiều skill. Nó hoạt động với chế độ `--all`, `--yes`, `--skill` và chọn tương tác. Đối với cài đặt trực tiếp (thư mục cục bộ cài đặt toàn bộ, hoặc URL git một skill), `--exclude` không áp dụng — cảnh báo sẽ được hiển thị nếu được chỉ định.
:::

### .skillignore {#skillignore}

Người bảo trì repo có thể tạo file `.skillignore` ở gốc repo để ẩn skill khỏi khám phá. Người dùng cài đặt từ repo sẽ không bao giờ thấy các skill này trong lời nhắc chọn.

```text title=".skillignore"
# Công cụ nội bộ — không dùng công khai
validation-scripts
scaffold-template

# Loại trừ mọi skill test/eval
prompt-eval-*

# Loại trừ toàn bộ thư mục nhóm
internal-tools
```

**Ví dụ thực tế** — [`runkids/my-skills`](https://github.com/runkids/my-skills) dùng `.skillignore` để loại trừ thư mục không phải skill và công cụ nội bộ:

```text title=".skillignore"
skillshare
feature-radar
```

Kết hợp với `--exclude`, người dùng có thể thu hẹp lựa chọn thêm:

```bash
skillshare install runkids/my-skills --exclude seo
```

**Định dạng** — dùng [cú pháp gitignore](https://git-scm.com/docs/gitignore):

| Mẫu | Ví dụ | Hành vi |
|---------|---------|----------|
| Tên chính xác | `validation-scripts` | Khớp skill tại đường dẫn đó |
| Khớp nhóm | `feature-radar` | Khớp **mọi** skill dưới `feature-radar/` |
| Đường dẫn chính xác | `feature-radar/feature-radar` | Chỉ skill cụ thể đó |
| Ký tự đại diện `*` | `prompt-eval-*` | Khớp một đoạn (không vượt qua `/`) |
| `**` | `**/temp` | Khớp ở bất kỳ độ sâu thư mục nào |
| `?` | `?.md` | Khớp một ký tự |
| `[abc]` | `[Tt]est` | Lớp ký tự |
| `!pattern` | `!important` | Phủ định — bỏ qua việc bỏ qua skill đã khớp trước đó |
| `/pattern` | `/root-only` | Neo vào vị trí `.skillignore` |
| `pattern/` | `build/` | Chỉ khớp thư mục |
| `\#`, `\!` | `\#file` | Ký tự nguyên văn đã thoát |

Dòng bắt đầu bằng `#` là bình luận. Dòng trống bị bỏ qua.

**Tình huống khuyến nghị:**
- Phát hành repo nhiều skill trong khi ẩn công cụ nội bộ hoặc skill đang làm dở
- Dùng monorepo với thư mục skill theo nhóm và loại trừ toàn bộ nhóm (ví dụ `internal-tools`)
- Thực thi rules hiển thị ở cấp người bảo trì để mọi người cài đặt không bao giờ khám phá một số skill nhất định

**Không phù hợp:**
- Cài đặt trực tiếp từ đường dẫn cục bộ (chúng bỏ qua khám phá)
- Cài đặt trực tiếp một skill (tương tự `--exclude`, bị bỏ qua đối với đường dẫn cài đặt trực tiếp)

`.skillignore` được áp dụng trong quá trình khám phá repo git, vì vậy nó ảnh hưởng mọi đường cài đặt dựa trên khám phá: `--all`, `--skill`, `--yes` và chọn tương tác. Nó **không** áp dụng cho cài đặt trực tiếp từ đường dẫn cục bộ (chúng bỏ qua khám phá hoàn toàn).

:::tip Phạm vi .skillignore
`.skillignore` **cấp repo** (trong gốc repo) kiểm soát skill nào có thể khám phá khi người dùng cài đặt từ repo của bạn. Sau khi cài đặt, tracked repos giữ lại `.skillignore` của chúng — nó cũng được tôn trọng bởi `doctor`, `status`, `list`, `sync`, `audit`, `diff` và `check`.

`.skillignore` **gốc source** (`~/.config/skillshare/skills/.skillignore`) áp dụng toàn cục cho mọi skill — tracked và không tracked. Dùng nó để tạm thời tắt tiếng skill hoặc loại trừ mẫu (ví dụ `draft-*`) mà không gỡ cài đặt.
:::

### `.skillignore` so với `--exclude` {#skillignore-vs---exclude}

| | `.skillignore` | `--exclude` |
|---|---|---|
| **Ai kiểm soát** | Người bảo trì repo | Người dùng cài đặt |
| **Nó nằm ở đâu** | `.skillignore` trong gốc repo | Cờ CLI |
| **Khi nào áp dụng** | Trong quá trình khám phá (trước khi chọn) | Sau khám phá (trước lời nhắc) |
| **Phạm vi** | Mọi người dùng cài đặt từ repo này | Chỉ lần cài đặt này |
| **Yêu cầu** | Repo Git có nhiều skill, hoặc thư mục cục bộ với `-s` | Repo Git có nhiều skill, hoặc thư mục cục bộ với `-s` |

## Hỗ trợ agent {#agent-support}

Khi cài đặt repo, skillshare tự động phát hiện agent (file `.md` độc lập) bên cạnh skill:

- Nếu repo chứa thư mục `agents/`, các file `.md` bên trong được khám phá dưới dạng ứng viên agent
- Nếu repo có cả `skills/` và `agents/`, cả hai đều được cài đặt
- Nếu repo chỉ có file `.md` rời ở gốc (không có `SKILL.md`), chúng được coi là agent

### Cờ agent rõ ràng {#explicit-agent-flags}

```bash
# Chỉ cài đặt agent từ repo
skillshare install github.com/user/repo --kind agent

# Cài đặt agent cụ thể theo tên (dạng ngắn -a)
skillshare install github.com/user/repo -a tutor,reviewer

# Cài đặt một agent theo đường dẫn file của nó
skillshare install github.com/user/repo/agents/tutor.md

# Kết hợp với chế độ dự án
skillshare install github.com/user/repo --kind agent -p
```

Cờ `-a <name>` là tương đương agent của `-s <name>` cho skill. Agent được cài đặt vào `~/.config/skillshare/agents/` (toàn cục) hoặc `.skillshare/agents/` (dự án). Xem [Agent](/docs/understand/agents) để biết khái niệm đầy đủ.

Đường dẫn tới một file agent chỉ cài đặt agent đó và ghi lại cùng source như `-a`, vì vậy các cập nhật sau này đọc thư mục của file. Nó không thể kết hợp với `--track`.

Thư mục cục bộ được tìm kiếm theo cùng cách khi bạn nói những gì cần lấy từ nó: `-s <names>`, `-a <names>` hoặc `--kind agent` chỉ cài đặt những thứ đó. Không có một trong số đó, toàn bộ thư mục được cài đặt dưới dạng một skill, kể cả với `--all`. Để thay vào đó track agent của repo git cục bộ, hãy commit chúng và cung cấp thư mục gốc của nó với `--track --kind agent`. Repo không có agent sẽ bị từ chối ở đó.

### Phạm vi skill so với agent trong repo hỗn hợp {#scoping-skills-vs-agents-in-a-mixed-repo}

Khi repo chứa cả skill và agent, các bộ lọc kiểm soát chính xác những gì được cài đặt:

| Cờ | Những gì được cài đặt |
|-------|---------------------|
| _(không có)_ | Mọi skill và mọi agent |
| `--all` / `--yes` | Mọi skill và mọi agent |
| `-s <names>` | Chỉ skill đã nêu tên — **không có agent** |
| `-s <names> -a <names>` | Skill đã nêu tên và agent đã nêu tên |
| `-a <names>` | Chỉ agent đã nêu tên |
| `--kind agent` | Chỉ agent — **không có skill** |

```bash
# Chỉ cài đặt một skill từ repo hỗn hợp — agent KHÔNG được kéo vào
skillshare install github.com/user/repo -s pdf

# Cài đặt một skill và một agent cùng nhau
skillshare install github.com/user/repo -s pdf -a tutor
```

Tên `-a` không xác định làm toàn bộ lệnh thất bại ngay từ đầu — trước khi bất kỳ skill nào được cài đặt — để tự động hóa không bao giờ thấy cài đặt hoàn thành một nửa.

## Sau khi cài đặt {#after-installing}

Luôn sync để phân phối tới các target:

```bash
skillshare install anthropics/skills/skills/pdf
skillshare sync  # ← Đừng quên!
```

## Xem thêm {#see-also}

- [list](/docs/reference/commands/list) — Xem skill đã cài đặt
- [update](/docs/reference/commands/update) — Cập nhật skill hoặc tracked repos
- [upgrade](/docs/reference/commands/upgrade) — Nâng cấp CLI và skill tích hợp
- [uninstall](/docs/reference/commands/uninstall) — Gỡ skill
- [sync](/docs/reference/commands/sync) — Sync skill tới các target
- [Skill toàn tổ chức](/docs/how-to/sharing/organization-sharing) — Chia sẻ trong tổ chức với tracked repos
