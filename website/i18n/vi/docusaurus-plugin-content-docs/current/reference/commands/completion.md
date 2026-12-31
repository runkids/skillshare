---
sidebar_position: 5
description: Tài liệu tham chiếu cho skillshare completion, lệnh tạo và cài đặt script hoàn thành bằng phím Tab cho shell được hỗ trợ, bao gồm hỗ trợ alias và các bước sau cài đặt.
---

# completion

Tạo và cài đặt script hoàn thành cho shell để hoàn thành bằng phím Tab các lệnh, lệnh con và flag.

## Khi nào nên dùng {#when-to-use}

- Bạn muốn hoàn thành bằng phím Tab cho lệnh và flag của skillshare
- Bạn thiết lập một máy hoặc môi trường shell mới
- Bạn dùng một alias (ví dụ `ss`) và muốn tính năng hoàn thành hoạt động với nó

## Cú pháp {#synopsis}

```bash
# Tự động cài đặt (khuyến nghị)
skillshare completion bash --install
skillshare completion zsh --install
skillshare completion fish --install
skillshare completion powershell --install
skillshare completion nushell --install

# Xuất script ra stdout (nâng cao)
skillshare completion bash
skillshare completion zsh > ~/.zsh/completions/_skillshare
```

## Homebrew

Formula Homebrew cài đặt script hoàn thành cho Bash, Zsh và Fish, nên bạn có thể bỏ qua `--install` cho các shell đó. Nếu shell của bạn chưa tải tính năng hoàn thành của Homebrew, hãy làm theo hướng dẫn thiết lập trong [Homebrew Shell Completion](https://docs.brew.sh/Shell-Completion).

## Shell được hỗ trợ {#supported-shells}

| Shell | Đường dẫn cài đặt |
|-------|-------------|
| bash | `~/.local/share/bash-completion/completions/skillshare` |
| zsh | `~/.zsh/completions/_skillshare` |
| fish | `~/.config/fish/completions/skillshare.fish` |
| powershell | `~/.config/powershell/completions/skillshare.ps1` |
| nushell | `~/.config/nushell/completions/skillshare.nu` |

## Flag {#flags}

| Flag | Mô tả |
|------|-------------|
| `--install` | Ghi script hoàn thành vào đường dẫn cài đặt tiêu chuẩn |
| `--help`, `-h` | Hiển thị cách dùng |

## Phạm vi hoàn thành {#completion-scope}

Các script được tạo cung cấp tính năng hoàn thành bằng phím Tab cho:

- **Lệnh** — mọi lệnh cấp cao nhất (`sync`, `install`, `list`, v.v.)
- **Lệnh con** — `target add/remove/list`, `trash list/restore/delete/empty`, `hub add/list/remove/default/index`, `extras init/list/remove/collect/source`, `audit rules disable/enable/severity/reset/init/builtin`, `backup files list/show/restore`, `ui start/stop`, `hooks add/blocked/disable/edit/enable/external/import/list/remove/restore/sync`
- **Flag** — flag theo từng lệnh với dạng ngắn (`--dry-run`/`-n`, `--force`/`-f`, v.v.)
- **Flag toàn cục** — `--project`/`-p`, `--global`/`-g`

## Hỗ trợ alias {#alias-support}

Script bash, zsh và PowerShell tự động phát hiện alias trỏ tới `skillshare` và đăng ký tính năng hoàn thành cho chúng:

```bash
alias ss=skillshare
source <(skillshare completion bash)
ss sy<Tab>  # → ss sync
```

Alias fish (là các hàm bao bọc) kế thừa tính năng hoàn thành tự động.

Đối với Nushell, tính năng hoàn thành cho alias được kế thừa nguyên bản khi dùng `alias ss = skillshare` trong config của bạn.

## Các bước sau cài đặt {#post-install-steps}

Sau `--install`, bạn có thể cần kích hoạt tính năng hoàn thành:

### Bash

```bash
# Khởi động lại shell của bạn, hoặc:
source ~/.local/share/bash-completion/completions/skillshare
```

### Zsh

Thêm vào `.zshrc` của bạn (nếu chưa có):

```bash
fpath=(~/.zsh/completions $fpath)
autoload -Uz compinit && compinit
```

Sau đó khởi động lại shell của bạn hoặc chạy `exec zsh`.

### Fish

Tính năng hoàn thành khả dụng tự động trong các phiên fish mới.

### PowerShell

Thêm vào profile PowerShell của bạn (`echo $PROFILE`):

```powershell
. ~/.config/powershell/completions/skillshare.ps1
```

### Nushell

Thêm vào config Nushell của bạn (`$nu.config-path`):

```nu
source ~/.config/nushell/completions/skillshare.nu
```

## Ví dụ {#example}

```
$ skillshare completion bash --install
✓ Completion installed to ~/.local/share/bash-completion/completions/skillshare

Next
  source ~/.local/share/bash-completion/completions/skillshare  load it in this shell, or restart it
```

## Xem thêm {#see-also}

- [doctor](./doctor.md) — Chẩn đoán sự cố môi trường
- [version](./version.md) — Hiển thị phiên bản CLI
