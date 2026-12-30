<p align="center" style="margin-bottom: 0;">
  <img src=".github/assets/skillshare-logo-card.png" alt="skillshare" width="280">
</p>

<h1 align="center" style="margin-top: 0.5rem; margin-bottom: 0.5rem;">skillshare</h1>

<p align="center">
  <a href="README.md">English</a> · <a href="README-de.md">Deutsch</a> · <a href="README-es.md">Español</a> · <a href="README-fr.md">Français</a> · <a href="README-ja.md">日本語</a> · <a href="README-ko.md">한국어</a> · <a href="README-pt-BR.md">Português</a> · <a href="README-tr.md">Türkçe</a> · <a href="README-vi.md">Tiếng Việt</a> · <a href="README-zh-CN.md">简体中文</a> · <a href="README-zh-TW.md">繁體中文</a>
</p>

<p align="center">
  <a href="https://skillshare.runkids.cc"><img src="https://img.shields.io/badge/Website-skillshare.runkids.cc-blue?logo=docusaurus" alt="Trang web"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="Giấy phép: MIT"></a>
  <a href="https://github.com/runkids/skillshare/releases"><img src="https://img.shields.io/github/v/release/runkids/skillshare" alt="Bản phát hành"></a>
  <a href="https://github.com/runkids/skillshare/releases"><img src="https://img.shields.io/github/downloads/runkids/skillshare/total" alt="Lượt tải"></a>
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-blue" alt="Nền tảng">
  <a href="https://deepwiki.com/runkids/skillshare"><img src="https://img.shields.io/badge/Ask-DeepWiki-blue" alt="Ask DeepWiki"></a>
  <a href="https://ko-fi.com/williehung"><img src="https://img.shields.io/badge/Support-skillshare-FF5E5B?logo=kofi&logoColor=white" alt="Ủng hộ skillshare trên Ko-fi"></a>
</p>

<p align="center">
  <a href="https://github.com/runkids/skillshare/stargazers"><img src="https://img.shields.io/github/stars/runkids/skillshare?style=social" alt="Gắn sao trên GitHub"></a>
</p>

<p align="center">
  <a href="https://trendshift.io/repositories/21835" target="_blank"><img src="https://trendshift.io/api/badge/repositories/21835" alt="runkids%2Fskillshare | Trendshift" style="width: 250px; height: 55px;" width="250" height="55"/></a>
  <a href="https://trendshift.io/repositories/21835?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-21835" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/21835/daily?language=Go" alt="runkids%2Fskillshare | Trendshift" width="250" height="55"/></a>
</p>

<p align="center">
  <strong>Thiết lập AI coding của bạn, ở mọi nơi.</strong><br>
  Quản lý skills, agents, rules, MCP connections và hooks tại một nơi.<br>
  Cho Claude Code, Codex, Pi, OpenCode và nhiều công cụ khác.
</p>

<p align="center">
  <a href="https://skillshare.runkids.cc">Trang web</a> •
  <a href="#cài-đặt">Cài đặt</a> •
  <a href="#bắt-đầu-nhanh">Bắt đầu nhanh</a> •
  <a href="#điểm-nổi-bật">Điểm nổi bật</a> •
  <a href="#xem-trước-cli-và-ui">Ảnh chụp màn hình</a> •
  <a href="#desktop-app">Ứng dụng desktop</a> •
  <a href="https://skillshare.runkids.cc/docs">Tài liệu</a>
</p>

<p align="center">
  <img src=".github/assets/demo.gif" alt="Bản demo skillshare" width="960">
</p>

> [!NOTE]
> **Mới nhất**: v0.38.10 — Sync giữ nguyên các file hiện có khi thư mục source trống. Dùng `skillshare plugin prune --dry-run` để xem trước các bản sao plugin không còn dùng, hoặc `skillshare extras memory recall "build"` để tìm một đoạn trong ghi chú dùng chung. [Tất cả các bản phát hành →](https://github.com/runkids/skillshare/releases)

## Vì sao dùng skillshare

Đổi công cụ AI không nên đồng nghĩa với việc dựng lại toàn bộ thiết lập của bạn.
skillshare cho skill và các tài nguyên AI khác của bạn một nơi lưu trữ do chính bạn kiểm soát.

- **Đổi công cụ, giữ nguyên skills** — sửa một lần, rồi sync tới Claude Code, Codex, Pi và các công cụ khác bạn đang dùng.
- **Mang thiết lập theo bạn** — quản lý phiên bản source bằng Git và kéo về một máy khác.
- **Chia sẻ với đội của bạn** — giữ tài nguyên của dự án cùng mã nguồn và phân phối skills dùng chung qua các tracked repo.

Một thành viên trong đội dùng Claude Code, người khác dùng Codex. Giữ checklist code review dùng chung của họ trong `.skillshare/` ngay cạnh dự án. Thành viên mới cài các skill đã khai báo và sync tới các công cụ đã cấu hình, thay vì sao chép hướng dẫn từ đoạn chat. [Hướng dẫn thành viên mới →](https://skillshare.runkids.cc/docs/how-to/recipes/team-onboarding-recipe)

Dùng ứng dụng desktop hoặc CLI để quản lý mọi thứ ngay trên máy, [audit skills trước khi dùng](https://skillshare.runkids.cc/docs/reference/commands/audit), và [chọn nội dung mỗi công cụ nhận được](https://skillshare.runkids.cc/docs/how-to/daily-tasks/filtering-skills).

> Đang chuyển từ công cụ khác? [Hướng dẫn chuyển đổi](https://skillshare.runkids.cc/docs/how-to/advanced/migration) · [So sánh](https://skillshare.runkids.cc/docs/understand/philosophy/comparison)

## Xem trước CLI và UI

| Chi tiết skill | Audit bảo mật |
|---|---|
| <img src=".github/assets/skill-detail-tui.png" alt="Kết quả sync trên CLI" width="480" height="300"> | <img src=".github/assets/audit-tui.png" alt="Cài đặt bằng CLI kèm audit bảo mật" width="480" height="300"> |

| UI Dashboard | UI Skills |
|---|---|
| <img src=".github/assets/ui/web-dashboard-demo.png" alt="Tổng quan web dashboard" width="480"> | <img src=".github/assets/ui/web-skills-demo.png" alt="Trang skills của giao diện web" width="480"> |

## Cài đặt

> [!TIP]
> **Dùng skillshare từ desktop.** [Tải Skillshare App](https://github.com/runkids/skillshare-app/releases/latest) cho macOS (Apple Silicon), Windows và Linux. Lần mở đầu tiên sẽ giúp bạn cài đặt hoặc tìm CLI, chọn các công cụ AI và chạy lần sync đầu tiên. [Hướng dẫn cài đặt](https://skillshare.runkids.cc/docs/getting-started/desktop-app).

<a id="desktop-app"></a>

### Ứng dụng desktop — thiết lập trực quan và quản lý hằng ngày

[Skillshare App](https://github.com/runkids/skillshare-app) đưa skill, agent, MCP và hook vào một cửa sổ desktop. Cài ứng dụng, mở lên và làm theo phần thiết lập ở lần chạy đầu tiên.

macOS (Apple Silicon), với Homebrew:

```bash
brew tap runkids/tap
brew install --cask skillshare-app
```

**Windows / Linux, hoặc cài thủ công trên macOS:** [Tải bộ cài ứng dụng mới nhất](https://github.com/runkids/skillshare-app/releases/latest). Xem [hướng dẫn Ứng dụng desktop](https://skillshare.runkids.cc/docs/getting-started/desktop-app) để biết chi tiết theo nền tảng.

### CLI: macOS / Linux

```bash
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

Script cài vào `~/.local/bin` theo mặc định, nên các lần cài và cập nhật thông thường không cần `sudo`. Nếu trình cài đặt in hướng dẫn thiết lập PATH, hãy làm theo trước khi chạy `skillshare`. Thêm dòng được gợi ý vào file cấu hình shell (như `~/.zshrc` hoặc `~/.bashrc`) cho các terminal sau này. Đặt `INSTALL_DIR` để dùng vị trí khác.

### Windows PowerShell

```powershell
irm https://raw.githubusercontent.com/runkids/skillshare/main/install.ps1 | iex
```

### CLI: Homebrew

```bash
brew install skillshare
```

> **Mẹo:** Chạy `skillshare upgrade` để cập nhật lên phiên bản mới nhất. Lệnh tự nhận diện cách cài đặt của bạn và xử lý phần còn lại.

### CLI: Nix

```bash
nix profile add github:runkids/skillshare
```

Cập nhật bằng `nix profile upgrade skillshare`. Yêu cầu Nix 2.30+ đã bật flakes; với Nix cũ hơn hoặc Lix, dùng `nix profile install`. Cấu hình NixOS và Home Manager có thể dùng `overlays.default` của flake.

### CLI: PyPI

```bash
uv tool install skillshare-cli
```

Hoặc `pipx install skillshare-cli`, hoặc `pip install skillshare-cli`. Để dùng thử skillshare mà không cài đặt, chạy `uvx --from skillshare-cli skillshare`. Cập nhật bằng trình cài đặt của bạn, như `uv tool upgrade skillshare-cli` hoặc `pipx upgrade skillshare-cli`.

### GitHub Actions

```yaml
- uses: runkids/setup-skillshare@v1
  with:
    source: ./skills
- run: skillshare sync
```

Xem [`setup-skillshare`](https://github.com/marketplace/actions/setup-skillshare) để biết mọi tùy chọn (audit, chế độ dự án, ghim phiên bản).

### Lệnh viết tắt (tùy chọn)

Thêm alias vào file cấu hình shell (`~/.zshrc` hoặc `~/.bashrc`):

```bash
alias ss='skillshare'
```

## Bắt đầu nhanh

```bash
skillshare init            # Tạo cấu hình, source và các target đã phát hiện
skillshare sync            # Sync skills tới mọi target
```

## Cách hoạt động

- macOS / Linux: `~/.config/skillshare/`
- Windows: `%AppData%\skillshare\`

```
┌─────────────────────────────────────────────────────────────┐
│                    Source Directory                         │
│   ~/.config/skillshare/skills/    ← skills (SKILL.md)       │
│   ~/.config/skillshare/agents/    ← agents                  │
│   ~/.config/skillshare/extras/    ← rules, commands, etc.   │
└─────────────────────────────────────────────────────────────┘
                              │ sync
              ┌───────────────┼───────────────┐
              ▼               ▼               ▼
       ┌───────────┐   ┌───────────┐   ┌───────────┐
       │  Claude   │   │  OpenCode │   │ OpenClaw  │   ...
       └───────────┘   └───────────┘   └───────────┘
```

| Nền tảng | Skills Source | Agents Source | Extras Source | Loại liên kết |
|----------|---------------|---------------|---------------|-----------|
| macOS/Linux | `~/.config/skillshare/skills/` | `~/.config/skillshare/agents/` | `~/.config/skillshare/extras/` | Symlinks |
| Windows | `%AppData%\skillshare\skills\` | `%AppData%\skillshare\agents\` | `%AppData%\skillshare\extras\` | NTFS Junction cho thư mục (không cần quyền admin); symlinks cho file cần Developer Mode, nếu không sẽ sao chép |

| | Mệnh lệnh (cài theo từng lệnh) | Khai báo (skillshare) |
|---|---|---|
| **Source of truth** | Skills được sao chép độc lập | Một source duy nhất → symlinks (hoặc bản sao) |
| **Thiết lập máy mới** | Chạy lại từng lần cài đặt bằng tay | `git clone` cấu hình + `sync` |
| **Audit bảo mật** | Không có | `audit` tích hợp sẵn + tự quét khi cài đặt/cập nhật |
| **Web dashboard** | Không có | `skillshare ui` |
| **Phụ thuộc khi chạy** | Node.js + npm | Không (một file binary Go duy nhất) |

> [So sánh đầy đủ →](https://skillshare.runkids.cc/docs/understand/philosophy/comparison)

## Điểm nổi bật

**Cài đặt & cập nhật skill** — từ GitHub, GitLab hoặc bất kỳ máy chủ Git nào

```bash
skillshare install github.com/reponame/skills
skillshare update --all
skillshare target claude --mode copy  # nếu symlink không hoạt động
```

**Symlink gặp sự cố?** — chuyển sang copy mode theo từng target

```bash
skillshare target <name> --mode copy
skillshare sync
```

**Audit bảo mật** — quét trước khi skills đến agent của bạn

```bash
skillshare audit
```

**Skill theo dự án** — theo từng repo, commit cùng mã nguồn của bạn

```bash
skillshare init -p && skillshare sync
```

**Agents** — sync agents tùy chỉnh tới các target hỗ trợ agent

```bash
skillshare sync agents            # chỉ sync agents
skillshare sync --all             # sync skills + agents + extras + MCP + hooks cùng lúc
```

**Extras** — quản lý rules, lệnh, prompt & nhiều thứ khác

```bash
skillshare extras init rules          # tạo một extra "rules"
skillshare sync --all                 # sync skills + agents + extras + MCP + hooks cùng lúc
skillshare extras collect rules       # collect file trên máy về lại source
```

**MCP connections** — cấu hình một lần cho Claude Code, Codex, Pi, VS Code, OpenCode và nhiều công cụ khác

```bash
skillshare mcp add                    # thiết lập có hướng dẫn bằng URL hoặc JSON
skillshare sync mcp --dry-run         # xem trước thay đổi cấu hình gốc
skillshare sync mcp                   # áp dụng cài đặt MCP connection
```

Giữ các định nghĩa trong `config.yaml` hoặc tham chiếu tới một file `mcp.yaml` riêng.
Xem [thiết lập MCP](https://skillshare.runkids.cc/docs/how-to/daily-tasks/sharing-mcp)
để biết ví dụ, cách tham chiếu biến môi trường và nhập các MCP connection hiện có.

Quản lý hook gốc mà không thực thi chúng:

```bash
skillshare hooks add check --file ./check.yaml
skillshare hooks sync --dry-run
skillshare hooks sync
```

**Plugin** — cài một plugin hoàn chỉnh và chọn công cụ nào nhận plugin đó

```bash
skillshare plugin add                 # có hướng dẫn: source, plugin, targets, review
skillshare plugin add owner/repo --target claude --target codex --no-tui
skillshare sync plugins --dry-run     # sync --all chỉ gồm plugin khi có --plugins
```

Các bản cài đặt gốc hiện có có thể được tiếp nhận bằng `plugin import`.
Xem [Quản lý plugin trên nhiều công cụ](https://skillshare.runkids.cc/docs/how-to/daily-tasks/sharing-plugins).

**Hoàn thành lệnh trong shell** — tự hoàn thành lệnh, flag và lệnh con bằng phím Tab

```bash
skillshare completion bash --install   # ngoài ra: zsh, fish, powershell, nushell
```

**Checkpoint trên máy** — commit thay đổi ở source mà không push

```bash
skillshare commit -m "Update review skill"
skillshare commit --dry-run
```

**Web dashboard** — bảng điều khiển trực quan

```bash
skillshare ui
```

**Panel Herdr** — skillshare ngay cạnh các agent của bạn trong [Herdr](https://herdr.dev): cập nhật, sync, cài đặt đã audit và source repo trong một panel

[Thiết lập panel Herdr →](https://skillshare.runkids.cc/docs/learn/with-herdr)

[Tất cả lệnh & hướng dẫn →](https://skillshare.runkids.cc/docs/reference/commands)

## Đóng góp

Mọi đóng góp đều được chào đón! Hãy mở issue trước, rồi gửi draft PR kèm test.
Xem [CONTRIBUTING.md](CONTRIBUTING.md) để biết chi tiết thiết lập.

```bash
git clone https://github.com/runkids/skillshare.git && cd skillshare
make check  # định dạng + lint + test
```

> [!TIP]
> Chưa biết bắt đầu từ đâu? Xem [các issue đang mở](https://github.com/runkids/skillshare/issues) hoặc thử [Playground](https://skillshare.runkids.cc/docs/learn/with-playground) để có môi trường phát triển không cần thiết lập.

## Những người đóng góp

[Xem những người đóng góp trên GitHub](https://github.com/runkids/skillshare/graphs/contributors)

### Lời cảm ơn cộng đồng

Cảm ơn tất cả mọi người đã báo lỗi, đề xuất cải tiến hoặc giúp kiểm thử bản sửa.

<a href="https://github.com/leeeezx"><img src="https://github.com/leeeezx.png" width="50" style="border-radius:50%" alt="leeeezx"></a>
<a href="https://github.com/Vergil333"><img src="https://github.com/Vergil333.png" width="50" style="border-radius:50%" alt="Vergil333"></a>
<a href="https://github.com/romanr"><img src="https://github.com/romanr.png" width="50" style="border-radius:50%" alt="romanr"></a>
<a href="https://github.com/xocasdashdash"><img src="https://github.com/xocasdashdash.png" width="50" style="border-radius:50%" alt="xocasdashdash"></a>
<a href="https://github.com/philippe-granet"><img src="https://github.com/philippe-granet.png" width="50" style="border-radius:50%" alt="philippe-granet"></a>
<a href="https://github.com/terranc"><img src="https://github.com/terranc.png" width="50" style="border-radius:50%" alt="terranc"></a>
<a href="https://github.com/benrfairless"><img src="https://github.com/benrfairless.png" width="50" style="border-radius:50%" alt="benrfairless"></a>
<a href="https://github.com/nerveband"><img src="https://github.com/nerveband.png" width="50" style="border-radius:50%" alt="nerveband"></a>
<a href="https://github.com/EarthChen"><img src="https://github.com/EarthChen.png" width="50" style="border-radius:50%" alt="EarthChen"></a>
<a href="https://github.com/gdm257"><img src="https://github.com/gdm257.png" width="50" style="border-radius:50%" alt="gdm257"></a>
<a href="https://github.com/skovtunenko"><img src="https://github.com/skovtunenko.png" width="50" style="border-radius:50%" alt="skovtunenko"></a>
<a href="https://github.com/TyceHerrman"><img src="https://github.com/TyceHerrman.png" width="50" style="border-radius:50%" alt="TyceHerrman"></a>
<a href="https://github.com/1am2syman"><img src="https://github.com/1am2syman.png" width="50" style="border-radius:50%" alt="1am2syman"></a>
<a href="https://github.com/thealokkr"><img src="https://github.com/thealokkr.png" width="50" style="border-radius:50%" alt="thealokkr"></a>
<a href="https://github.com/JasonLandbridge"><img src="https://github.com/JasonLandbridge.png" width="50" style="border-radius:50%" alt="JasonLandbridge"></a>
<a href="https://github.com/masonc15"><img src="https://github.com/masonc15.png" width="50" style="border-radius:50%" alt="masonc15"></a>
<a href="https://github.com/richardwhatever"><img src="https://github.com/richardwhatever.png" width="50" style="border-radius:50%" alt="richardwhatever"></a>
<a href="https://github.com/reneleonhardt"><img src="https://github.com/reneleonhardt.png" width="50" style="border-radius:50%" alt="reneleonhardt"></a>
<a href="https://github.com/ndeybach"><img src="https://github.com/ndeybach.png" width="50" style="border-radius:50%" alt="ndeybach"></a>
<a href="https://github.com/hhh2210"><img src="https://github.com/hhh2210.png" width="50" style="border-radius:50%" alt="hhh2210"></a>
<a href="https://github.com/leoarry"><img src="https://github.com/leoarry.png" width="50" style="border-radius:50%" alt="leoarry"></a>
<a href="https://github.com/salmonumbrella"><img src="https://github.com/salmonumbrella.png" width="50" style="border-radius:50%" alt="salmonumbrella"></a>
<a href="https://github.com/daylamtayari"><img src="https://github.com/daylamtayari.png" width="50" style="border-radius:50%" alt="daylamtayari"></a>
<a href="https://github.com/jeanmonet"><img src="https://github.com/jeanmonet.png" width="50" style="border-radius:50%" alt="jeanmonet"></a>
<a href="https://github.com/bowd"><img src="https://github.com/bowd.png" width="50" style="border-radius:50%" alt="bowd"></a>
<a href="https://github.com/Burakceliks"><img src="https://github.com/Burakceliks.png" width="50" style="border-radius:50%" alt="Burakceliks"></a>
<a href="https://github.com/dstotijn"><img src="https://github.com/dstotijn.png" width="50" style="border-radius:50%" alt="dstotijn"></a>
<a href="https://github.com/ipruning"><img src="https://github.com/ipruning.png" width="50" style="border-radius:50%" alt="ipruning"></a>
<a href="https://github.com/massukio"><img src="https://github.com/massukio.png" width="50" style="border-radius:50%" alt="massukio"></a>
<a href="https://github.com/nathanvale"><img src="https://github.com/nathanvale.png" width="50" style="border-radius:50%" alt="nathanvale"></a>
<a href="https://github.com/LloydPowell771"><img src="https://github.com/LloydPowell771.png" width="50" style="border-radius:50%" alt="LloydPowell771"></a>
<a href="https://github.com/kevincobain2000"><img src="https://github.com/kevincobain2000.png" width="50" style="border-radius:50%" alt="kevincobain2000"></a>
<a href="https://github.com/StephenPAdams"><img src="https://github.com/StephenPAdams.png" width="50" style="border-radius:50%" alt="StephenPAdams"></a>
<a href="https://github.com/mk-imagine"><img src="https://github.com/mk-imagine.png" width="50" style="border-radius:50%" alt="mk-imagine"></a>
<a href="https://github.com/Curtion"><img src="https://github.com/Curtion.png" width="50" style="border-radius:50%" alt="Curtion"></a>
<a href="https://github.com/amdoi7"><img src="https://github.com/amdoi7.png" width="50" style="border-radius:50%" alt="amdoi7"></a>
<a href="https://github.com/jessica-engel"><img src="https://github.com/jessica-engel.png" width="50" style="border-radius:50%" alt="jessica-engel"></a>
<a href="https://github.com/AlimuratYusup"><img src="https://github.com/AlimuratYusup.png" width="50" style="border-radius:50%" alt="AlimuratYusup"></a>
<a href="https://github.com/thor-shuang"><img src="https://github.com/thor-shuang.png" width="50" style="border-radius:50%" alt="thor-shuang"></a>
<a href="https://github.com/bishopmatthew"><img src="https://github.com/bishopmatthew.png" width="50" style="border-radius:50%" alt="bishopmatthew"></a>
<a href="https://github.com/chaosky"><img src="https://github.com/chaosky.png" width="50" style="border-radius:50%" alt="chaosky"></a>
<a href="https://github.com/iFwu"><img src="https://github.com/iFwu.png" width="50" style="border-radius:50%" alt="iFwu"></a>
<a href="https://github.com/ildunari"><img src="https://github.com/ildunari.png" width="50" style="border-radius:50%" alt="ildunari"></a>
<a href="https://github.com/vieGPT"><img src="https://github.com/vieGPT.png" width="50" style="border-radius:50%" alt="vieGPT"></a>
<a href="https://github.com/aestilog"><img src="https://github.com/aestilog.png" width="50" style="border-radius:50%" alt="aestilog"></a>
<a href="https://github.com/xarthurx"><img src="https://github.com/xarthurx.png" width="50" style="border-radius:50%" alt="xarthurx"></a>
<a href="https://github.com/m0cun"><img src="https://github.com/m0cun.png" width="50" style="border-radius:50%" alt="m0cun"></a>
<a href="https://github.com/bit3125"><img src="https://github.com/bit3125.png" width="50" style="border-radius:50%" alt="bit3125"></a>
<a href="https://github.com/eekryuos"><img src="https://github.com/eekryuos.png" width="50" style="border-radius:50%" alt="eekryuos"></a>
<a href="https://github.com/Bongseop-Kim"><img src="https://github.com/Bongseop-Kim.png" width="50" style="border-radius:50%" alt="Bongseop-Kim"></a>
<a href="https://github.com/sophodex"><img src="https://github.com/sophodex.png" width="50" style="border-radius:50%" alt="sophodex"></a>
<a href="https://github.com/PeterTianbuhan"><img src="https://github.com/PeterTianbuhan.png" width="50" style="border-radius:50%" alt="PeterTianbuhan"></a>
<a href="https://github.com/dotned"><img src="https://github.com/dotned.png" width="50" style="border-radius:50%" alt="dotned"></a>
<a href="https://github.com/ismferd"><img src="https://github.com/ismferd.png" width="50" style="border-radius:50%" alt="ismferd"></a>
<a href="https://github.com/jblackburn21"><img src="https://github.com/jblackburn21.png" width="50" style="border-radius:50%" alt="jblackburn21"></a>
<a href="https://github.com/jnhu76"><img src="https://github.com/jnhu76.png" width="50" style="border-radius:50%" alt="jnhu76"></a>
<a href="https://github.com/jacobleft"><img src="https://github.com/jacobleft.png" width="50" style="border-radius:50%" alt="jacobleft"></a>
<a href="https://github.com/rhysmcneill"><img src="https://github.com/rhysmcneill.png" width="50" style="border-radius:50%" alt="rhysmcneill"></a>
<a href="https://github.com/druellan"><img src="https://github.com/druellan.png" width="50" style="border-radius:50%" alt="druellan"></a>
<a href="https://github.com/12britz"><img src="https://github.com/12britz.png" width="50" style="border-radius:50%" alt="12britz"></a>
<a href="https://github.com/askpatrickw"><img src="https://github.com/askpatrickw.png" width="50" style="border-radius:50%" alt="askpatrickw"></a>
<a href="https://github.com/Almost42"><img src="https://github.com/Almost42.png" width="50" style="border-radius:50%" alt="Almost42"></a>
<a href="https://github.com/Brett-Best"><img src="https://github.com/Brett-Best.png" width="50" style="border-radius:50%" alt="Brett-Best"></a>
<a href="https://github.com/isCopyman"><img src="https://github.com/isCopyman.png" width="50" style="border-radius:50%" alt="isCopyman"></a>
<a href="https://github.com/svob"><img src="https://github.com/svob.png" width="50" style="border-radius:50%" alt="svob"></a>
<a href="https://github.com/michal-grzelak"><img src="https://github.com/michal-grzelak.png" width="50" style="border-radius:50%" alt="michal-grzelak"></a>
<a href="https://github.com/shikbupt"><img src="https://github.com/shikbupt.png" width="50" style="border-radius:50%" alt="shikbupt"></a>
<a href="https://github.com/LeoYeAI"><img src="https://github.com/LeoYeAI.png" width="50" style="border-radius:50%" alt="LeoYeAI"></a>
<a href="https://github.com/TIR44"><img src="https://github.com/TIR44.png" width="50" style="border-radius:50%" alt="TIR44"></a>
<a href="https://github.com/Ajaymamtora"><img src="https://github.com/Ajaymamtora.png" width="50" style="border-radius:50%" alt="Ajaymamtora"></a>
<a href="https://github.com/vishaldialpad"><img src="https://github.com/vishaldialpad.png" width="50" style="border-radius:50%" alt="vishaldialpad"></a>
<a href="https://github.com/kankan0829"><img src="https://github.com/kankan0829.png" width="50" style="border-radius:50%" alt="kankan0829"></a>
<a href="https://github.com/dnabb"><img src="https://github.com/dnabb.png" width="50" style="border-radius:50%" alt="dnabb"></a>
<a href="https://github.com/thinhngotony"><img src="https://github.com/thinhngotony.png" width="50" style="border-radius:50%" alt="thinhngotony"></a>
<a href="https://github.com/skaurus"><img src="https://github.com/skaurus.png" width="50" style="border-radius:50%" alt="skaurus"></a>
<a href="https://github.com/jamesbraza"><img src="https://github.com/jamesbraza.png" width="50" style="border-radius:50%" alt="jamesbraza"></a>
<a href="https://github.com/2BAB"><img src="https://github.com/2BAB.png" width="50" style="border-radius:50%" alt="2BAB"></a>
<a href="https://github.com/zdlldz"><img src="https://github.com/zdlldz.png" width="50" style="border-radius:50%" alt="zdlldz"></a>
<a href="https://github.com/elstiaan"><img src="https://github.com/elstiaan.png" width="50" style="border-radius:50%" alt="elstiaan"></a>
<a href="https://github.com/FaintFlower"><img src="https://github.com/FaintFlower.png" width="50" style="border-radius:50%" alt="FaintFlower"></a>
<a href="https://github.com/yantinglin21"><img src="https://github.com/yantinglin21.png" width="50" style="border-radius:50%" alt="yantinglin21"></a>
<a href="https://github.com/chung1912"><img src="https://github.com/chung1912.png" width="50" style="border-radius:50%" alt="chung1912"></a>
<a href="https://github.com/r-fynn"><img src="https://github.com/r-fynn.png" width="50" style="border-radius:50%" alt="r-fynn"></a>
<a href="https://github.com/cescox"><img src="https://github.com/cescox.png" width="50" style="border-radius:50%" alt="cescox"></a>
<a href="https://github.com/hhdebb"><img src="https://github.com/hhdebb.png" width="50" style="border-radius:50%" alt="hhdebb"></a>
<a href="https://github.com/Snurppa"><img src="https://github.com/Snurppa.png" width="50" style="border-radius:50%" alt="Snurppa"></a>
<a href="https://github.com/s0undt3ch"><img src="https://github.com/s0undt3ch.png" width="50" style="border-radius:50%" alt="s0undt3ch"></a>
<a href="https://github.com/danscheer"><img src="https://github.com/danscheer.png" width="50" style="border-radius:50%" alt="danscheer"></a>
<a href="https://github.com/7zq12lvm-b"><img src="https://github.com/7zq12lvm-b.png" width="50" style="border-radius:50%" alt="7zq12lvm-b"></a>
<a href="https://github.com/DarkiT"><img src="https://github.com/DarkiT.png" width="50" style="border-radius:50%" alt="DarkiT"></a>
<a href="https://github.com/harisonw"><img src="https://github.com/harisonw.png" width="50" style="border-radius:50%" alt="harisonw"></a>
<a href="https://github.com/wuhaoyujerry"><img src="https://github.com/wuhaoyujerry.png" width="50" style="border-radius:50%" alt="wuhaoyujerry"></a>
<a href="https://github.com/star-nebula"><img src="https://github.com/star-nebula.png" width="50" style="border-radius:50%" alt="star-nebula"></a>
<a href="https://github.com/AdamMagued"><img src="https://github.com/AdamMagued.png" width="50" style="border-radius:50%" alt="AdamMagued"></a>
<a href="https://github.com/mbury"><img src="https://github.com/mbury.png" width="50" style="border-radius:50%" alt="mbury"></a>
<a href="https://github.com/483218131"><img src="https://github.com/483218131.png" width="50" style="border-radius:50%" alt="483218131"></a>
<a href="https://github.com/neilforest7"><img src="https://github.com/neilforest7.png" width="50" style="border-radius:50%" alt="neilforest7"></a>
<a href="https://github.com/johnkattenhorn"><img src="https://github.com/johnkattenhorn.png" width="50" style="border-radius:50%" alt="johnkattenhorn"></a>
<a href="https://github.com/aleps001"><img src="https://github.com/aleps001.png" width="50" style="border-radius:50%" alt="aleps001"></a>
<a href="https://github.com/jskswamy"><img src="https://github.com/jskswamy.png" width="50" style="border-radius:50%" alt="jskswamy"></a>
<a href="https://github.com/heyAidy"><img src="https://github.com/heyAidy.png" width="50" style="border-radius:50%" alt="heyAidy"></a>
<a href="https://github.com/trojanwk"><img src="https://github.com/trojanwk.png" width="50" style="border-radius:50%" alt="trojanwk"></a>
<a href="https://github.com/charitarthchugh"><img src="https://github.com/charitarthchugh.png" width="50" style="border-radius:50%" alt="charitarthchugh"></a>
<a href="https://github.com/servaasvdc"><img src="https://github.com/servaasvdc.png" width="50" style="border-radius:50%" alt="servaasvdc"></a>
<a href="https://github.com/tomerzcod7"><img src="https://github.com/tomerzcod7.png" width="50" style="border-radius:50%" alt="tomerzcod7"></a>
<a href="https://github.com/ErykJakubik"><img src="https://github.com/ErykJakubik.png" width="50" style="border-radius:50%" alt="ErykJakubik"></a>
<a href="https://github.com/maciejniec"><img src="https://github.com/maciejniec.png" width="50" style="border-radius:50%" alt="maciejniec"></a>
<a href="https://github.com/jani-nieminen-framehaus"><img src="https://github.com/jani-nieminen-framehaus.png" width="50" style="border-radius:50%" alt="jani-nieminen-framehaus"></a>
<a href="https://github.com/endgame302"><img src="https://github.com/endgame302.png" width="50" style="border-radius:50%" alt="endgame302"></a>
<a href="https://github.com/eirikc"><img src="https://github.com/eirikc.png" width="50" style="border-radius:50%" alt="eirikc"></a>
<a href="https://github.com/AlexisSerneels"><img src="https://github.com/AlexisSerneels.png" width="50" style="border-radius:50%" alt="AlexisSerneels"></a>
<a href="https://github.com/digitalflex-io"><img src="https://github.com/digitalflex-io.png" width="50" style="border-radius:50%" alt="digitalflex-io"></a>
<a href="https://github.com/WslzGmzs"><img src="https://github.com/WslzGmzs.png" width="50" style="border-radius:50%" alt="WslzGmzs"></a>
<a href="https://github.com/NieZhuZhu"><img src="https://github.com/NieZhuZhu.png" width="50" style="border-radius:50%" alt="NieZhuZhu"></a>
<a href="https://github.com/vivekkushalch"><img src="https://github.com/vivekkushalch.png" width="50" style="border-radius:50%" alt="vivekkushalch"></a>
<a href="https://github.com/raphaelbahat"><img src="https://github.com/raphaelbahat.png" width="50" style="border-radius:50%" alt="raphaelbahat"></a>
<a href="https://github.com/dev-seahouse"><img src="https://github.com/dev-seahouse.png" width="50" style="border-radius:50%" alt="dev-seahouse"></a>
<a href="https://github.com/cazador481"><img src="https://github.com/cazador481.png" width="50" style="border-radius:50%" alt="cazador481"></a>
<a href="https://github.com/SaladDay"><img src="https://github.com/SaladDay.png" width="50" style="border-radius:50%" alt="SaladDay"></a>
<a href="https://github.com/cratexnet"><img src="https://github.com/cratexnet.png" width="50" style="border-radius:50%" alt="cratexnet"></a>
<a href="https://github.com/GratefulDave"><img src="https://github.com/GratefulDave.png" width="50" style="border-radius:50%" alt="GratefulDave"></a>
<a href="https://github.com/robinmanuelthiel"><img src="https://github.com/robinmanuelthiel.png" width="50" style="border-radius:50%" alt="robinmanuelthiel"></a>
<a href="https://github.com/evgeniyprosvirynGit"><img src="https://github.com/evgeniyprosvirynGit.png" width="50" style="border-radius:50%" alt="evgeniyprosvirynGit"></a>
<a href="https://github.com/php-prosvirin-dev"><img src="https://github.com/php-prosvirin-dev.png" width="50" style="border-radius:50%" alt="php-prosvirin-dev"></a>
<a href="https://github.com/lscborges1"><img src="https://github.com/lscborges1.png" width="50" style="border-radius:50%" alt="lscborges1"></a>
<a href="https://github.com/Lilykos"><img src="https://github.com/Lilykos.png" width="50" style="border-radius:50%" alt="Lilykos"></a>
<a href="https://github.com/rafi"><img src="https://github.com/rafi.png" width="50" style="border-radius:50%" alt="rafi"></a>
<a href="https://github.com/HopefulDavid"><img src="https://github.com/HopefulDavid.png" width="50" style="border-radius:50%" alt="HopefulDavid"></a>
<a href="https://github.com/flight505"><img src="https://github.com/flight505.png" width="50" style="border-radius:50%" alt="flight505"></a>
<a href="https://github.com/garysassano"><img src="https://github.com/garysassano.png" width="50" style="border-radius:50%" alt="garysassano"></a>
<a href="https://github.com/ajanderson1"><img src="https://github.com/ajanderson1.png" width="50" style="border-radius:50%" alt="ajanderson1"></a>
<a href="https://github.com/horobryh22"><img src="https://github.com/horobryh22.png" width="50" style="border-radius:50%" alt="horobryh22"></a>
<a href="https://github.com/sebb3"><img src="https://github.com/sebb3.png" width="50" style="border-radius:50%" alt="sebb3"></a>
<a href="https://github.com/gaodes"><img src="https://github.com/gaodes.png" width="50" style="border-radius:50%" alt="gaodes"></a>
<a href="https://github.com/franzarmas"><img src="https://github.com/franzarmas.png" width="50" style="border-radius:50%" alt="franzarmas"></a>
<a href="https://github.com/flowersauce"><img src="https://github.com/flowersauce.png" width="50" style="border-radius:50%" alt="flowersauce"></a>
<a href="https://github.com/arbourd"><img src="https://github.com/arbourd.png" width="50" style="border-radius:50%" alt="arbourd"></a>
<a href="https://github.com/751836594"><img src="https://github.com/751836594.png" width="50" style="border-radius:50%" alt="751836594"></a>
<a href="https://github.com/webdevsamran"><img src="https://github.com/webdevsamran.png" width="50" style="border-radius:50%" alt="webdevsamran"></a>
<a href="https://github.com/zhaozhan110527-commits"><img src="https://github.com/zhaozhan110527-commits.png" width="50" style="border-radius:50%" alt="zhaozhan110527-commits"></a>
<a href="https://github.com/studysnack"><img src="https://github.com/studysnack.png" width="50" style="border-radius:50%" alt="studysnack"></a>
<a href="https://github.com/MFTTT11"><img src="https://github.com/MFTTT11.png" width="50" style="border-radius:50%" alt="MFTTT11"></a>
<a href="https://github.com/bellini666"><img src="https://github.com/bellini666.png" width="50" style="border-radius:50%" alt="bellini666"></a>
<a href="https://github.com/sangcodex"><img src="https://github.com/sangcodex.png" width="50" style="border-radius:50%" alt="sangcodex"></a>
<a href="https://github.com/tuandinh0801"><img src="https://github.com/tuandinh0801.png" width="50" style="border-radius:50%" alt="tuandinh0801"></a>
<a href="https://github.com/TheNetherWatcher"><img src="https://github.com/TheNetherWatcher.png" width="50" style="border-radius:50%" alt="TheNetherWatcher"></a>
<a href="https://github.com/iamtmac"><img src="https://github.com/iamtmac.png" width="50" style="border-radius:50%" alt="iamtmac"></a>
<a href="https://github.com/jhonnycry"><img src="https://github.com/jhonnycry.png" width="50" style="border-radius:50%" alt="jhonnycry"></a>
<a href="https://github.com/enriqueleon80"><img src="https://github.com/enriqueleon80.png" width="50" style="border-radius:50%" alt="enriqueleon80"></a>

---

## Ủng hộ skillshare ❤️

skillshare miễn phí và mã nguồn mở.

Nếu skillshare giúp bạn tiết kiệm thời gian, hãy cân nhắc mời tôi một ly cà phê.
Mọi đóng góp đều giúp ích cho việc phát triển liên tục, kiểm thử đa nền tảng,
tài liệu và bảo trì.

[☕ Mời tôi một ly cà phê](https://ko-fi.com/williehung)

Bạn cũng có thể giúp bằng cách gắn ⭐ cho skillshare trên GitHub!

## Star History

<a href="https://star-history.dera.page/runkids/skillshare">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://star-history.dera.page/svg?repos=runkids/skillshare&theme=dark" />
   <source media="(prefers-color-scheme: light)" srcset="https://star-history.dera.page/svg?repos=runkids/skillshare" />
   <img alt="Biểu đồ lịch sử star" src="https://star-history.dera.page/svg?repos=runkids/skillshare" />
 </picture>
</a>

---

## Giấy phép

MIT
