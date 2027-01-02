---
sidebar_position: 3
description: Tài liệu tham chiếu cho skillshare run, lệnh khởi động Agent của một target trên tài khoản của target đó, chuyển nguyên các đối số của bạn, và liệt kê các target bạn có thể khởi động.
---

# run

Khởi động Agent của một target trong thư mục hiện tại, trên tài khoản của target đó.

```bash
skillshare run claude-work            # Claude Code trên tài khoản claude-work
skillshare run claude-work -p "hi"    # mọi thứ sau target được chuyển tới Claude Code
skillshare run codex                  # Codex trên thư mục mặc định của nó
skillshare run                        # liệt kê các target có thể khởi động ở đây
```

`run` dành cho người dùng nhiều hơn một tài khoản của một Agent. Lệnh đọc thư mục từ [target tài khoản](/docs/reference/targets/configuration#agent-config-dir) mà bạn đã sync tới, nên bạn không cần nhớ mỗi Agent cần biến nào hay viết một shell alias cho từng tài khoản. Agent thế chỗ tiến trình `skillshare`, nên terminal, Ctrl+C và mã thoát là của chính Agent.

:::note Windows
Trên Windows, skillshare vẫn chạy cho đến khi Agent kết thúc, rồi thoát với mã thoát của Agent. Agent được cài dưới dạng tệp batch bằng công cụ khác npm, chẳng hạn pnpm, nhận đối số qua `cmd.exe`. Khi `cmd.exe` sẽ làm thay đổi một đối số, ví dụ đối số có `%`, `run` dừng lại và cho biết lý do. Tài khoản OpenCode cần OpenCode do npm cài, hoặc đường dẫn tới `opencode.exe` trong `cli`.
:::

## Tùy chọn {#options}

Các tùy chọn của `run` đặt **trước** target. Mọi thứ sau target được chuyển tới Agent, kể cả `--dry-run`, `-p` hoặc `--`.

| Tùy chọn | Mô tả |
|--------|-------------|
| `--dry-run`, `-n` | Hiển thị chương trình, các đối số của nó, và tên các biến nó sẽ đặt hoặc gỡ. Giá trị không bao giờ được in ra |
| `--json` | Khi không có target: liệt kê các target có thể khởi động, dưới dạng JSON |
| `--help`, `-h` | Hiển thị trợ giúp |

`run` luôn dùng cấu hình toàn cục. Lệnh không thay đổi cấu hình và không ghi vào [nhật ký thao tác](/docs/reference/commands/log), vì đối số có thể chứa một prompt.

## Những gì có thể khởi động {#targets}

`skillshare run` liệt kê các target có Agent có lệnh terminal và đã được cài trên máy này. Với `--json`:

```json
{
  "targets": [
    { "name": "claude", "agent": "claude" },
    { "name": "claude-work", "agent": "claude" }
  ]
}
```

- Một tài khoản có [`cli`](/docs/reference/targets/configuration#agent-config-dir) khởi động chương trình đó thay vì chương trình của chính Agent.
- Một số công cụ cần một lệnh con để mở phiên làm việc. Skillshare thêm lệnh con đó trước các đối số của bạn: `skillshare run goose -r` chạy `goose session -r`.
- Công cụ mà Skillshare không biết lệnh terminal, chẳng hạn trình soạn thảo Windsurf, không thể khởi động. Các target của một [dự án được quản lý](/docs/reference/commands/project), chẳng hạn `app@claude`, cũng vậy; hãy vào thư mục dự án và dùng `skillshare run claude`.

## Cách chọn tài khoản {#accounts}

| Agent | Đặt cho một tài khoản | Gỡ bỏ |
|-------|--------------------|---------|
| Claude Code | `CLAUDE_CONFIG_DIR` | |
| Codex | `CODEX_HOME` | |
| OpenCode | `OPENCODE_CONFIG_DIR`, và `--standalone` với OpenCode 2 | |
| Pi | `PI_CODING_AGENT_DIR`, cùng `SENPI_CODING_AGENT_DIR` và `OMO_CODING_AGENT_DIR` cho các bản fork Pi là senpi và omo | |
| Oh My Pi, một hồ sơ có tên | `OMP_PROFILE` | `PI_CONFIG_DIR` |
| Oh My Pi, một thư mục khác | `PI_CODING_AGENT_DIR` | `OMP_PROFILE`, `PI_PROFILE` |
| Muse Code | `XDG_CONFIG_HOME`, và `XDG_DATA_HOME` khi có `data_dir` | `SKILLSHARE_CONFIG` |

Một target thông thường như `claude` không nhận biến nào trong số này. Với mọi target, `run` cũng gỡ biến vẫn đang trỏ tới một tài khoản khác của bạn, ví dụ khi bạn chạy nó bên trong một phiên của `claude-work`. Biến trỏ tới bất kỳ thư mục nào khác được giữ nguyên.

- Các tài khoản **OpenCode** có cài đặt riêng nhưng dùng chung một thông tin đăng nhập, do OpenCode lưu bên ngoài thư mục cấu hình. OpenCode 2 thường dùng chung một server nền giữa các terminal, và server đó giữ thư mục mà nó được khởi động cùng. `--standalone` cho tài khoản một server riêng. `run` không thêm tùy chọn này khi bạn truyền `--server`, và với các lệnh con không nhận nó, chẳng hạn `serve`, `mcp add` và `plugin add`. Tài khoản không thể chạy `service`, `pair`, `machine` hay `debug heap-dump`, vì chúng làm việc với server dùng chung; hãy dùng chính `opencode` cho các lệnh đó. `acp --login` cũng dùng server đó, nên hãy đăng nhập bằng `auth login`.
- **Muse Code** tìm thư mục của nó qua `XDG_CONFIG_HOME`, biến mà các công cụ khác do nó chạy, chẳng hạn `git`, `gh` và `skillshare`, cũng đọc. Vì vậy, trong phiên của một tài khoản Muse, `skillshare`, kể cả `skillshare run`, dừng lại với "config not found". Đừng chạy `skillshare init` ở đó; hãy dùng một terminal khác.

## API key và các thông tin đăng nhập khác {#unset-env}

Một key đã export có thể được ưu tiên hơn thông tin đăng nhập của chính tài khoản. Chẳng hạn, Claude Code có thể dùng `ANTHROPIC_API_KEY` thay vì thông tin đăng nhập trong thư mục của tài khoản. Skillshare để nguyên các biến như vậy, trừ khi bạn nêu tên chúng trong `unset_env`:

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
    unset_env: [ANTHROPIC_API_KEY]
```

`unset_env` chỉ chứa tên biến và cũng hoạt động trên target thông thường. Nó áp dụng cho `skillshare run`, không áp dụng cho Agent bạn tự khởi động. Kiểm tra kết quả bằng `--dry-run`:

```console
$ skillshare run --dry-run claude-work -p "hi there"
  Program    /usr/local/bin/claude
  Arguments  -p 'hi there'
  Sets       CLAUDE_CONFIG_DIR
  Removes    ANTHROPIC_API_KEY
```

## Xem thêm

- [Một tài khoản khác của một Agent](/docs/reference/targets/configuration#agent-config-dir)
- [target](/docs/reference/commands/target)
