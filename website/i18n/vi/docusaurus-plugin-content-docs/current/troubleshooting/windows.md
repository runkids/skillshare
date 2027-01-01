---
sidebar_position: 3
description: Các sự cố skillshare riêng của Windows và cách khắc phục, gồm cài đặt bằng PowerShell, NTFS junction, Developer Mode cho các symlink của file, vị trí file, biến môi trường và WSL.
---

# Windows

Các sự cố và giải pháp riêng của Windows.

## Cài đặt

### Làm thế nào để cài đặt trên Windows?

**PowerShell:**
```powershell
irm https://raw.githubusercontent.com/runkids/skillshare/main/install.ps1 | iex
```

**Hoặc tải xuống thủ công:**
1. Vào [releases](https://github.com/runkids/skillshare/releases)
2. Tải file `.zip` cho Windows
3. Giải nén và thêm vào PATH

---

## Quyền

### skillshare có cần quyền quản trị (admin) không?

**Không.** Các thư mục (skill, và agent hoặc extras ở chế độ `symlink`) được liên kết bằng NTFS junction, hoạt động giống các symlink cho thư mục và không cần quyền quản trị.

File đơn lẻ không thể liên kết bằng junction. Các chế độ liên kết file — agent ở chế độ `merge`, các file của một extra dạng thư mục ở chế độ `merge`, và extras dạng một file như `AGENTS.md` dùng chung — sử dụng các symlink thật, cần [Developer Mode](#file-links-need-windows-developer-mode-copying-instead) (hoặc shell Administrator). Không có Developer Mode, skillshare sẽ sao chép các file đó thay vì liên kết.

---

## Vị trí file

### File cấu hình trên Windows nằm ở đâu?

```
%AppData%\skillshare\config.yaml
%AppData%\skillshare\skills\
%AppData%\skillshare\backups\
```

Thông thường:
```
C:\Users\YourName\AppData\Roaming\skillshare\
```

Cấu hình dùng chung với macOS hoặc Linux cần dùng `/` trong các đường dẫn. Khi skillshare lưu cấu hình trên Windows, nó ghi các thư mục dự án `~` dưới `projects:` và `mcp.projects` cùng các đường dẫn tương đối của cấu hình dự án bằng `/`, và sửa những đường dẫn có `\`. Đường dẫn tuyệt đối như `C:\work` được giữ nguyên như bạn đã nhập. Trình soạn thảo YAML thô của dashboard lưu đúng những gì bạn nhập.

### Thư mục target nằm ở đâu?

```
%USERPROFILE%\.claude\skills\
%USERPROFILE%\.cursor\skills\
%USERPROFILE%\.codex\skills\
```

---

## Biến môi trường

### Làm thế nào để đặt GITHUB_TOKEN trên Windows?

**Chỉ cho phiên hiện tại:**
```powershell
$env:GITHUB_TOKEN = "ghp_your_token"
```

**Vĩnh viễn (cấp người dùng):**
```powershell
[Environment]::SetEnvironmentVariable("GITHUB_TOKEN", "ghp_your_token", "User")
```

**Sau đó khởi động lại PowerShell.**

### Làm thế nào để đặt SKILLSHARE_CONFIG?

```powershell
$env:SKILLSHARE_CONFIG = "C:\path\to\custom\config.yaml"
skillshare status
```

---

## Sự cố thường gặp

### `junction creation failed`

**Nguyên nhân:** Đường dẫn target đã tồn tại dưới dạng file hoặc loại không tương thích.

**Giải pháp:**
```powershell
# Backup và gỡ bỏ mục hiện có
skillshare backup
Remove-Item -Path "$env:USERPROFILE\.claude\skills" -Recurse -Force
skillshare sync
```

### `path too long`

**Nguyên nhân:** Windows mặc định giới hạn đường dẫn ở 260 ký tự.

**Giải pháp:** Bật đường dẫn dài:
```powershell
# Chạy với quyền Administrator
Set-ItemProperty -Path "HKLM:\SYSTEM\CurrentControlSet\Control\FileSystem" -Name "LongPathsEnabled" -Value 1
```

Sau đó khởi động lại.

### `access denied`

**Nguyên nhân:** File hoặc thư mục đang được sử dụng hoặc được bảo vệ.

**Giải pháp:**
1. Đóng mọi chương trình đang sử dụng các file
2. Kiểm tra phần mềm diệt virus không chặn
3. Chạy PowerShell với quyền Administrator (hiếm khi cần)

### `file links need Windows Developer Mode; copying instead` {#file-links-need-windows-developer-mode-copying-instead}

**Nguyên nhân:** Windows chỉ cho phép bạn tạo symlink cho file khi bật Developer Mode (hoặc từ shell Administrator). Agent ở chế độ `merge`, extras dạng thư mục ở chế độ `merge`, và extras dạng một file (như `AGENTS.md` dùng chung) liên kết từng file đơn lẻ, nên khi không có Developer Mode, `sync` sẽ sao chép chúng thay vì liên kết và hiển thị dòng này. `status`, `doctor` và `extras list` hiển thị các target này là `copy`.

Các bản sao được theo dõi, nên về mặt sync chúng vẫn hoạt động như liên kết:

- Chúng được cập nhật khi source thay đổi, và bị gỡ bỏ khi source bị gỡ bỏ. Nếu bạn đã di chuyển project trong lúc đó, extras giữ bản sao kèm cảnh báo cho đến khi bạn chạy `sync extras --force`.
- File bạn tự tạo trong target được giữ nguyên, như ở chế độ `merge`.
- Khi liên kết file hoạt động được, lần sync tiếp theo sẽ thay các bản sao bằng liên kết.

**Giải pháp:** Không bắt buộc làm gì; các bản sao vẫn hoạt động. Để có liên kết thay vì bản sao, hãy bật Developer Mode (Windows 11: **Settings → System → For developers → Developer Mode**; Windows 10: **Settings → Update & Security → For developers**), rồi chạy lại `skillshare sync --all`. Khởi động lại `skillshare ui` nếu nó đang chạy.

File cục bộ giống hệt được báo cáo là `local preserved`; `sync extras` không đề xuất `--force` cho chúng. Chúng vẫn là file cục bộ, không phải liên kết được quản lý.

### File agent hoặc AGENTS.md hiển thị biểu tượng thư mục và không đọc được {#agent-files-or-agentsmd-show-a-folder-icon-and-cant-be-read}

**Nguyên nhân:** Các phiên bản cũ liên kết file đơn lẻ bằng junction thư mục. Explorer hiển thị file như một thư mục, và các công cụ không đọc được.

**Giải pháp:** Chạy `skillshare sync --all` (hoặc `skillshare sync agents` / `skillshare sync extras`). Sync sẽ thay các liên kết hỏng này bằng symlink cho file, hoặc bằng bản sao khi Developer Mode tắt. Trên tab **AGENTS.md** của dashboard, target bị ảnh hưởng sẽ hiển thị cảnh báo; chuyển nó sang `copy` cũng khắc phục được.

### `symlinks not working`

**Lưu ý:** Trên Windows, skillshare liên kết thư mục bằng NTFS junction và file đơn lẻ bằng các symlink. Nếu bạn thấy lỗi symlink, hãy đảm bảo bạn đang dùng phiên bản skillshare cho Windows.

### `Incorrect function` trong Antigravity

Antigravity không thể duyệt qua junction. Xem [Antigravity không tải các skill đã sync](./common-errors.md#antigravity-does-not-load-synced-skills).

---

## Mẹo PowerShell

### Bí danh (alias)

Thêm vào hồ sơ PowerShell của bạn (`$PROFILE`):
```powershell
Set-Alias -Name ss -Value skillshare
function sss { skillshare sync }
function ssp { param($m = "Update skills") skillshare push -m $m }
function ssl { skillshare pull }
```

### Kiểm tra phiên bản PowerShell

skillshare hoạt động với PowerShell 5.1+ và PowerShell Core 7+:
```powershell
$PSVersionTable.PSVersion
```

---

## Tương thích WSL

Nếu bạn dùng Windows Subsystem for Linux:

### Cài đặt riêng biệt

Giữ các bản cài đặt skillshare riêng cho Windows và WSL:
- Windows: `%AppData%\skillshare\`
- WSL: `~/.config/skillshare/`

### Chia sẻ qua git

Dùng cùng một remote git để sync giữa chúng:
```bash
# Windows
skillshare push -m "From Windows"

# WSL
skillshare pull
```

---

## Nhận trợ giúp

Đính kèm trong báo cáo lỗi:
- Phiên bản Windows: `winver`
- Phiên bản PowerShell: `$PSVersionTable.PSVersion`
- Phiên bản skillshare: `skillshare --version`
- Toàn bộ thông báo lỗi

---

## Liên quan

- [Lỗi thường gặp](./common-errors.md) — Giải pháp cho các lỗi chung
- [Cấu hình](/docs/reference/targets/configuration) — Tham chiếu file cấu hình
