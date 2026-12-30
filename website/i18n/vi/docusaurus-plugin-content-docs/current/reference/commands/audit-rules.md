---
sidebar_position: 4
description: Tài liệu tham chiếu cho skillshare audit rules, lệnh duyệt, bật, tắt và tùy chỉnh audit rules, bao gồm rules tùy chỉnh, ID built-in rule và sửa một dương tính giả.
---

# audit rules

Duyệt, bật, tắt và tùy chỉnh audit rules.

```bash
skillshare audit rules                          # Trình duyệt rule TUI tương tác
skillshare audit rules --no-tui                 # Bảng văn bản thuần
skillshare audit rules --pattern credential-access  # Lọc theo mẫu
skillshare audit rules --severity high          # Lọc theo mức độ nghiêm trọng
skillshare audit rules --disabled               # Chỉ hiển thị rules đã tắt
skillshare audit rules --format json            # Đầu ra JSON

skillshare audit rules disable prompt-injection-0           # Tắt một rule
skillshare audit rules disable --pattern credential-access  # Tắt toàn bộ nhóm
skillshare audit rules enable prompt-injection-0            # Bật lại rule
skillshare audit rules enable --pattern credential-access   # Bật lại nhóm

skillshare audit rules severity destructive-commands-2 medium      # Hạ mức một rule
skillshare audit rules severity --pattern destructive-commands low  # Hạ mức toàn bộ nhóm
skillshare audit rules reset                    # Xóa mọi rule tùy chỉnh, restore mặc định

skillshare audit rules builtin                  # Hiển thị built-in rules có chạy hay không
skillshare audit rules builtin off              # Tắt mọi built-in rule (hỏi trước)
skillshare audit rules builtin on               # Bật lại built-in rules

skillshare audit rules init                     # Tạo audit-rules.yaml khởi đầu
skillshare audit rules init -p                  # Tạo file rules cấp dự án
```

Một rule hoặc mẫu không tồn tại sẽ bị từ chối. Các kiểm tra không có rule riêng, như `tier-interpreter`, có mức độ nghiêm trọng cố định, nhưng bạn có thể tắt chúng. Để tắt mọi phát hiện `content-*`, hãy tắt `content-integrity`; đối với phát hiện `dataflow-taint-*`, hãy tắt `dataflow-taint`. `low-analyzability` không thể tắt.

## Rules cấp mẫu

Bạn có thể tắt hoặc ghi đè toàn bộ nhóm mẫu trong `audit-rules.yaml`:

```yaml
rules:
  # Tắt mọi rule credential-access
  - pattern: credential-access
    enabled: false

  # Nhưng giữ phát hiện .env
  - id: credential-access-env-file
    enabled: true

  # Hạ mọi destructive-commands xuống MEDIUM
  - pattern: destructive-commands
    severity: MEDIUM
```

Mục cấp mẫu dùng `pattern` mà không có `id`. Thứ tự hợp nhất: rules cấp mẫu áp dụng trước, rồi rules cấp id có thể ghi đè từng mục riêng lẻ trong một nhóm đã tắt.

## Tắt built-in rules {#builtin-rules}

Nếu bạn duy trì bộ rule riêng, hãy tắt các built-in rule:

```bash
skillshare audit rules builtin off          # Toàn cục; hỏi trước khi tắt chúng
skillshare audit rules builtin off -p       # Chỉ dự án này
skillshare audit rules builtin off --yes    # Không hỏi, dành cho script
skillshare audit rules builtin on           # Bật lại chúng
```

`off` ghi `builtin: false` ở đầu `audit-rules.yaml`, bên cạnh các rule của bạn:

```yaml
builtin: false
rules:
  - id: my-custom-rule
    severity: HIGH
    pattern: custom-check
    message: "Custom pattern detected"
    regex: 'DANGEROUS_PATTERN'
```

- Mọi built-in rule regex ngừng chạy, bao gồm các rule mà bản phát hành sau này thêm vào. Rules của riêng bạn vẫn chạy, và cả một ID tích hợp sẵn mà bạn thay thế bằng `regex` của riêng mình.
- Các kiểm tra cấu hình `bundled-*` và `whitespace-padding` vẫn chạy, vì chúng là kiểm tra trong mã mà không `regex` nào có thể thay thế. Tắt chúng theo ID bằng `enabled: false` nếu bạn không muốn chúng.
- Các ghi đè của built-in rules (`severity`, `confidence`, `files`, `enabled`) vẫn ở trong file và áp dụng lại sau `builtin on`. Trong khi các rule đang tắt, `audit rules enable <id>` lưu mục đó, nhưng rule vẫn tắt.
- File trong cùng nhất đặt `builtin` sẽ quyết định, nên một file dự án ghi đè file toàn cục. `builtin on` trong một dự án mà file toàn cục của nó tắt các rule sẽ ghi `builtin: true` vào file dự án. Một file dự án luôn ghi lại lựa chọn, kể cả khi file toàn cục nói cùng điều đó, để mọi đồng đội nhận được cùng kết quả. Trong file toàn cục, `builtin on` xóa khóa, vì bật là mặc định.
- Các phát hiện mà bộ phân tích tạo ra mà không cần rule vẫn tiếp tục xuất hiện: phát hiện cấu trúc, luồng dữ liệu, tầng, giữa các skill, phần đầu file, khả năng phân tích, tính toàn vẹn và siêu dữ liệu. Chọn bộ phân tích bằng [`audit.enabled_analyzers`](/docs/reference/commands/audit#analyzer-selection) hoặc tắt ID của chúng.
- `audit rules reset` xóa file và khóa `builtin` của nó.
- Trong khi các built-in rule đang tắt, `audit` nói rõ điều đó trước lần quét, trong báo cáo Markdown của nó, dưới dạng `summary.builtinRulesOff` trong JSON và dưới dạng thuộc tính lần chạy `skillshareBuiltinRulesOff` trong SARIF. Trang Audit của dashboard hiển thị một ghi chú.

`audit rules builtin --format json` in trạng thái, và `audit rules --format json` bao gồm nó dưới `builtin`:

| Trường | Mô tả |
|--------|-------|
| `enabled` | `false` trong khi built-in rules đang tắt |
| `source` | `default`, `global` hoặc `project`: file đã quyết định |
| `count` | Số built-in rules mà công tắc tắt |

Mỗi rule mà công tắc tắt mang `"builtinOff": true`. Tắt các rule bằng `--format json` yêu cầu `--yes`. Khi không có terminal, `off` đọc câu trả lời từ đầu vào tiêu chuẩn, và không có câu trả lời sẽ hủy nó mà không thay đổi gì. Trong dashboard, công tắc **Built-in rules** trên trang Audit Rules và công tắc **Built-in audit rules** trong **Cài đặt → Chung** làm điều tương tự và hỏi trước khi tắt chúng.

## Rules tùy chỉnh {#custom-rules}

Bạn có thể thêm, ghi đè hoặc tắt audit rules bằng file YAML. Rules được hợp nhất theo thứ tự: **tích hợp sẵn → người dùng toàn cục → người dùng dự án**.

Dùng `--init-rules` (hoặc `audit rules init`) để tạo một file khởi đầu với các ví dụ được chú thích:

```bash
skillshare audit --init-rules         # Tạo file rules toàn cục
skillshare audit -p --init-rules      # Tạo file rules dự án
```

### Vị trí file

| Phạm vi | Đường dẫn |
|---------|-----------|
| Toàn cục | `~/.config/skillshare/audit-rules.yaml` |
| Dự án | `.skillshare/audit-rules.yaml` |

### Định dạng

```yaml
rules:
  # Thêm một rule mới
  - id: my-custom-rule
    severity: HIGH
    pattern: custom-check
    message: "Custom pattern detected"
    regex: 'DANGEROUS_PATTERN'

  # Thêm một rule có loại trừ (ẩn khớp trên một số dòng nhất định)
  - id: url-check
    severity: MEDIUM
    pattern: url-usage
    message: "External URL detected"
    regex: 'https?://\S+'
    exclude: 'https?://(localhost|127\.0\.0\.1)'

  # Ghi đè một built-in rule hiện có (khớp theo id)
  - id: destructive-commands-2
    severity: MEDIUM
    pattern: destructive-commands
    message: "Sudo usage (downgraded to MEDIUM)"
    regex: '(?i)\bsudo\s+'

  # Tắt một built-in rule
  - id: insecure-http-0
    enabled: false

  # Tắt kiểm tra cấu trúc dangling-link
  - id: dangling-link
    enabled: false
```

### Các trường

| Trường | Bắt buộc | Mô tả |
|--------|----------|-------|
| `id` | Có | Định danh ổn định. ID khớp sẽ ghi đè built-in rules. |
| `severity` | Có* | `CRITICAL`, `HIGH`, `MEDIUM`, `LOW` hoặc `INFO` |
| `pattern` | Có* | Tên danh mục rule (ví dụ: `prompt-injection`) |
| `message` | Có* | Mô tả dễ đọc hiển thị trong phát hiện |
| `regex` | Có* | Biểu thức chính quy để khớp với mỗi dòng |
| `confidence` | Không | Độ tin cậy từ 0 đến 1; mặc định 0.95 |
| `exclude` | Không | Nếu một dòng khớp cả `regex` lẫn `exclude`, phát hiện bị ẩn |
| `files` | Không | Mẫu glob file giới hạn nơi rule áp dụng; xem [Khả năng áp dụng theo file](#file-applicability). |
| `enabled` | Không | Đặt thành `false` để tắt một rule. Chỉ `id` là bắt buộc khi tắt. |

*Bắt buộc trừ khi `enabled: false`.

### Ngữ nghĩa hợp nhất

Mỗi lớp (toàn cục, rồi dự án) được áp dụng lên lớp trước:

- **Cùng `id`** + `enabled: false` → tắt rule
- **Cùng `id`** + `regex` → thay thế toàn bộ rule; chỉ `severity` hoặc `confidence` ghi đè trường đó
- **`id` mới** → nối thêm dưới dạng rule tùy chỉnh
- **Chỉ `pattern`** (không có `id`) + `enabled: false` → tắt mọi rule khớp mẫu đó
- **Chỉ `pattern`** + `severity` hoặc `confidence` → ghi đè trường đó cho mọi rule khớp
- **Mẫu rồi id** → mục cấp id có thể bật lại từng rule riêng lẻ trong một nhóm mẫu đã tắt
- **`builtin: false`** ở đầu file → tắt mọi built-in rule; xem [Tắt built-in rules](#builtin-rules)

### Mẫu thực tế

Dùng điều này làm điểm khởi đầu cho việc điều chỉnh chính sách trong thực tế:

```yaml
rules:
  # Hạ hardcoded-secret xuống MEDIUM cho skill giáo dục/tham khảo
  - pattern: hardcoded-secret
    severity: MEDIUM

  # Ghi đè suspicious-fetch tích hợp sẵn với danh sách cho phép nội bộ
  - id: suspicious-fetch-0
    severity: MEDIUM
    pattern: suspicious-fetch
    message: "External URL used in command context"
    regex: '(?i)(curl|wget|invoke-webrequest|iwr)\s+https?://'
    exclude: '(?i)https?://(localhost|127\.0\.0\.1|artifacts\.company\.internal|registry\.company\.internal)'

  # Ngoại lệ quản trị: tắt tín hiệu insecure-http gây nhiễu
  - id: insecure-http-0
    enabled: false
```

### Bắt đầu với `init`

`audit rules init` (hoặc `audit --init-rules`) tạo một `audit-rules.yaml` khởi đầu với các ví dụ được chú thích mà bạn có thể bỏ chú thích và điều chỉnh:

```bash
skillshare audit rules init          # → ~/.config/skillshare/audit-rules.yaml
skillshare audit rules init -p       # → .skillshare/audit-rules.yaml
```

File được tạo trông như sau:

```yaml
# Audit rules tùy chỉnh cho skillshare.
# Rules được hợp nhất lên trên built-in rules theo thứ tự:
#   tích hợp sẵn → toàn cục (~/.config/skillshare/audit-rules.yaml)
#            → dự án (.skillshare/audit-rules.yaml)
#
# Mỗi rule cần: id, severity, pattern, message, regex.
# Tùy chọn: exclude (ẩn khớp), files (phạm vi), enabled (false để tắt).
#
# builtin: false tắt các rule regex mà skillshare đi kèm, bao gồm rules
# được thêm bởi các bản phát hành sau này. Các rule bên dưới, kiểm tra
# bundled-* và whitespace-padding cùng các bộ phân tích vẫn chạy. Xóa nó hoặc
# đặt builtin: true để bật lại chúng với các ghi đè bên dưới. Bộ phân tích
# được cấu hình bằng audit.enabled_analyzers trong config.yaml.
# builtin: false

rules:
  # Ví dụ: gắn cờ bình luận TODO dưới dạng thông tin
  # - id: flag-todo
  #   severity: MEDIUM
  #   pattern: todo-comment
  #   message: "TODO comment found"
  #   regex: '(?i)\bTODO\b'

  # Ví dụ: tắt một built-in rule theo id
  # - id: insecure-http-0
  #   enabled: false

  # Ví dụ: tắt kiểm tra cấu trúc dangling-link
  # - id: dangling-link
  #   enabled: false

  # Ví dụ: ghi đè một built-in rule (khớp theo id, thay đổi mức độ nghiêm trọng)
  # - id: destructive-commands-2
  #   severity: MEDIUM
  #   pattern: destructive-commands
  #   message: "Sudo usage (downgraded)"
  #   regex: '(?i)\bsudo\s+'
```

Nếu file đã tồn tại, `init` thoát với một lỗi — nó không bao giờ ghi đè rules hiện có.

## Quy trình: Sửa một dương tính giả

Một lý do phổ biến để tùy chỉnh rules là khi một skill hợp lệ kích hoạt một built-in rule. Đây là một ví dụ từng bước:

**1. Chạy audit và xem dương tính giả:**

```bash
$ skillshare audit ci-helper
Audit  ~/.config/skillshare/skills
  global · blocks at CRITICAL · policy DEFAULT / dedupe:GLOBAL / analyzers:ALL

HIGH      Sudo escalation  SKILL.md:42
  destructive-commands-2 / static
  "sudo apt-get install -y jq"

  Risk       HIGH 15/100
  Auditable  100%

! ci-helper has findings below CRITICAL · 0.2s
```

**2. Xác định ID rule từ [bảng built-in rules](#built-in-rule-ids):**

Mẫu `destructive-commands` với `sudo` khớp rule `destructive-commands-2`.

**3. Tạo một file rules tùy chỉnh (nếu bạn chưa có):**

```bash
skillshare audit rules init
```

**4. Thêm một ghi đè rule để ẩn hoặc hạ mức:**

```yaml
# ~/.config/skillshare/audit-rules.yaml
rules:
  # Hạ sudo xuống MEDIUM cho skill tự động hóa CI
  - id: destructive-commands-2
    severity: MEDIUM
    pattern: destructive-commands
    message: "Sudo usage (downgraded for CI automation)"
    regex: '(?i)\bsudo\s+'
```

Hoặc tắt hẳn nó:

```yaml
rules:
  - id: destructive-commands-2
    enabled: false
```

**5. Chạy lại audit để xác nhận:**

```bash
$ skillshare audit ci-helper
Audit  ~/.config/skillshare/skills
  global · blocks at CRITICAL · policy DEFAULT / dedupe:GLOBAL / analyzers:ALL

✓ No issues found in ci-helper · 0.1s   # Giờ đã đạt (hoặc hiển thị MEDIUM thay vì HIGH)
```

### Xác thực thay đổi

Sau khi chỉnh sửa rules, chạy lại audit để xác minh:

```bash
skillshare audit                     # Kiểm tra mọi skill
skillshare audit <name>              # Kiểm tra một skill cụ thể
skillshare audit --json | jq '.skills[].findings'  # Kiểm tra phát hiện theo chương trình
```

Nếu một file rules không thể đọc, phân tích hoặc biên dịch (ví dụ: một regex không hợp lệ), mọi lần quét dùng nó đều báo một lỗi quét nêu tên file, và `audit` thoát với `2`. Việc cài đặt bị chặn cho đến khi bạn sửa file.

Cách hiểu tóm tắt:

- `Failed` đếm các skill có phát hiện ở ngưỡng đang áp dụng trở lên.
- `Warning` đếm các skill có phát hiện dưới ngưỡng nhưng trên mức sạch (ví dụ `HIGH/MEDIUM/LOW/INFO` khi ngưỡng là `CRITICAL`).

## ID built-in rule {#built-in-rule-ids}

Dùng giá trị `id` để ghi đè hoặc tắt các built-in rule cụ thể:

Nguồn sự thật cho các rule dựa trên regex:
[`internal/audit/rules.yaml`](https://github.com/runkids/skillshare/blob/main/internal/audit/rules.yaml)

Bộ phát hiện `whitespace-padding` cấp file cũng được đăng ký trong `rules.yaml`. Ngưỡng và ngoại lệ của nó được triển khai bằng Go; hãy cấu hình trạng thái bật, mức độ nghiêm trọng hoặc độ tin cậy của nó mà không cần `regex` hay `exclude`. Xem [Đệm khoảng trắng](/docs/understand/audit-engine#whitespace-padding). Các rule cho ID này đặt `regex` hoặc `exclude` sẽ bị từ chối.

:::note Kiểm tra cấu trúc, tầng và giữa các skill

`dangling-link`, `vendored-node-modules`, `hidden-folder-not-scanned`, `reference-escapes-root`, `reference-check-incomplete`, `content-tampered`, `content-oversize`, `content-missing` và `content-unexpected` là **kiểm tra cấu trúc** (tra cứu hệ thống file và so sánh băm, không phải regex). `low-analyzability` là một **phát hiện khả năng phân tích** được tạo từ [Điểm khả năng phân tích](/docs/understand/audit-engine#analyzability-score). `tier-stealth`, `tier-destructive-network`, `tier-network-heavy`, `tier-interpreter` và `tier-interpreter-network` là **phát hiện kết hợp tầng** được tạo từ hồ sơ [Phân tầng an toàn lệnh](/docs/understand/audit-engine#command-safety-tiering). Phát hiện `cross-skill-*` được tạo từ [Phát hiện tương tác giữa các skill](/docs/understand/audit-engine#cross-skill-interaction-detection). Kiểm tra phần đầu file cũng tạo các phát hiện `disguised-executable`, `python-bytecode`, `executable-artifact`, `archive-artifact` và `uncertain-header` được mô tả trong [Phần đầu file thực thi và kho lưu trữ](/docs/understand/audit-engine#executable-headers). Tất cả những thứ này xuất hiện trong bảng bên dưới nhưng không được định nghĩa trong `rules.yaml`.

Rules `bundled-*` là kiểm tra JSON có cấu trúc dưới `structure`, được đăng ký để liệt kê, tắt và ghi đè mức độ nghiêm trọng. Regex siêu dữ liệu của chúng không bao giờ khớp văn bản; xem [hook và cài đặt đi kèm](/docs/understand/audit-engine#bundled-hooks-and-settings).

:::

| ID | Mẫu | Mức độ nghiêm trọng |
|----|---------|----------|
| `bundled-hook-command` | bundled-hook-command | MEDIUM |
| `bundled-network-command` | bundled-network-command | HIGH |
| `bundled-remote-post` | bundled-remote-post | HIGH |
| `bundled-permission` | bundled-permission | HIGH |
| `bundled-helper-command` | bundled-helper-command | HIGH |
| `bundled-config-unparsed` | bundled-config-unparsed | INFO |
| `prompt-injection-0` | prompt-injection | CRITICAL |
| `prompt-injection-1` | prompt-injection | CRITICAL |
| `prompt-injection-2` | prompt-injection | HIGH |
| `prompt-injection-3` | prompt-injection | CRITICAL |
| `prompt-injection-4` | prompt-injection | CRITICAL |
| `prompt-injection-5` | prompt-injection | HIGH |
| `hidden-unicode-1` | invisible-payload | CRITICAL |
| `hidden-unicode-4` | invisible-payload | CRITICAL |
| `packed-code-exec-0` | packed-code-exec | CRITICAL |
| `run-on-install-0` | run-on-install | CRITICAL |
| `run-on-install-1` | run-on-install | CRITICAL |
| `data-exfiltration-0` | data-exfiltration | CRITICAL |
| `data-exfiltration-1` | data-exfiltration | CRITICAL |
| `data-exfiltration-2` | data-exfiltration | MEDIUM |
| `data-exfiltration-3` | data-exfiltration | HIGH |
| `credential-access-ssh-private-key` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-env-file` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-aws-credentials` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-etc-shadow` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-git-credentials` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-netrc` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-gnupg` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-kube-config` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-vault-token` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-terraform-creds` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-gnome-keyring` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-npmrc` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-pypirc` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-gem-credentials` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-ssl-private` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-ssh-host-key` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-pgpass` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-mysql-cnf` | credential-access | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#credential-access)) |
| `credential-access-etc-passwd` | credential-access | MEDIUM |
| `credential-access-azure-creds` | credential-access | HIGH |
| `credential-access-gcloud-creds` | credential-access | HIGH |
| `credential-access-docker-config` | credential-access | HIGH |
| `credential-access-gh-cli-token` | credential-access | HIGH |
| `credential-access-password-store` | credential-access | HIGH |
| `credential-access-macos-keychain-user` | credential-access | HIGH |
| `credential-access-macos-keychain-sys` | credential-access | HIGH |
| `credential-access-terraformrc` | credential-access | HIGH |
| `credential-access-cargo-credentials` | credential-access | HIGH |
| `credential-access-op-cli` | credential-access | HIGH |
| `credential-access-age-keys` | credential-access | HIGH |
| `credential-access-shell-history` | credential-access | LOW |
| `credential-access-openvpn` | credential-access | LOW |
| `credential-access-auth-log` | credential-access | INFO |
| `credential-access-unknown-dotdir` | credential-access | INFO |

> **Lưu ý:** Mỗi mục thông tin xác thực ở trên cũng tạo các ID biến thể theo phương thức truy cập: `-copy`, `-redirect`, `-dd`, `-exfil` (ví dụ: `credential-access-ssh-private-key-copy`). Để tắt một biến thể cụ thể, dùng ID đầy đủ của nó trong `audit-rules.yaml` của bạn.

| ID | Mẫu | Mức độ nghiêm trọng |
|----|---------|----------|
| `hidden-unicode-0` | hidden-unicode | HIGH |
| `hidden-unicode-2` | hidden-unicode | HIGH |
| `config-manipulation-0` | config-manipulation | HIGH |
| `anti-refusal-0` | anti-refusal | HIGH |
| `prompt-leakage-0` | prompt-leakage | HIGH |
| `memory-poisoning-0` | memory-poisoning | HIGH |
| `agent-snooping-0` | agent-snooping | HIGH |
| `persistence-0` | persistence | HIGH |
| `hidden-comment-injection-1` | hidden-comment-injection | HIGH |
| `self-propagation-0` | self-propagation | HIGH |
| `destructive-commands-0` | destructive-commands | HIGH |
| `destructive-commands-1` | destructive-commands | HIGH |
| `destructive-commands-2` | destructive-commands | HIGH |
| `destructive-commands-3` | destructive-commands | HIGH |
| `destructive-commands-4` | destructive-commands | HIGH |
| `dynamic-code-exec-0` | dynamic-code-exec | HIGH |
| `dynamic-code-exec-1` | dynamic-code-exec | HIGH |
| `dynamic-code-exec-2` | dynamic-code-exec | HIGH |
| `shell-execution-0` | shell-execution | HIGH |
| `shell-execution-1` | shell-execution | MEDIUM |
| `hidden-comment-injection-0` | hidden-comment-injection | HIGH |
| `obfuscation-0` | obfuscation | HIGH |
| `fetch-with-pipe-0` | fetch-with-pipe | HIGH |
| `fetch-with-pipe-1` | fetch-with-pipe | HIGH |
| `fetch-with-pipe-2` | fetch-with-pipe | HIGH |
| `hardcoded-secret-0` | hardcoded-secret | HIGH |
| `hardcoded-secret-1` | hardcoded-secret | HIGH |
| `hardcoded-secret-2` | hardcoded-secret | HIGH |
| `hardcoded-secret-3` | hardcoded-secret | HIGH |
| `hardcoded-secret-4` | hardcoded-secret | HIGH |
| `hardcoded-secret-5` | hardcoded-secret | HIGH |
| `hardcoded-secret-6` | hardcoded-secret | HIGH |
| `hardcoded-secret-7` | hardcoded-secret | HIGH |
| `hardcoded-secret-8` | hardcoded-secret | HIGH |
| `hardcoded-secret-9` | hardcoded-secret | HIGH |
| `data-uri-0` | data-uri | MEDIUM |
| `escape-obfuscation-0` | escape-obfuscation | MEDIUM |
| `whitespace-padding` | whitespace-padding | MEDIUM (HIGH: ≥40 dòng trống trước văn bản không trống) |
| `suspicious-fetch-0` | suspicious-fetch | MEDIUM |
| `ip-address-url-0` | ip-address-url | MEDIUM |
| `hidden-unicode-3` | hidden-unicode | MEDIUM |
| `untrusted-install-0` | untrusted-install | MEDIUM |
| `untrusted-install-1` | untrusted-install | MEDIUM |
| `vendored-node-modules` | vendored-node-modules | MEDIUM |
| `hidden-folder-not-scanned` | hidden-folder-not-scanned | MEDIUM |
| `insecure-http-0` | insecure-http | LOW |
| `external-link-0` | external-link | LOW |
| `dangling-link` | dangling-link | LOW |
| `reference-escapes-root` | reference-escapes-root | HIGH |
| `reference-check-incomplete` | reference-check-incomplete | LOW |
| `content-tampered` | content-tampered | MEDIUM |
| `content-oversize` | content-oversize | MEDIUM |
| `content-missing` | content-missing | LOW |
| `content-unexpected` | content-unexpected | LOW |
| `shell-chain-0` | shell-chain | INFO |
| `low-analyzability` | low-analyzability | INFO |
| `tier-stealth` | tier-stealth | CRITICAL |
| `tier-destructive-network` | tier-destructive-network | HIGH |
| `tier-network-heavy` | tier-network-heavy | MEDIUM |
| `tier-interpreter` | tier-interpreter | INFO |
| `tier-interpreter-network` | tier-interpreter-network | MEDIUM |
| `cross-skill-exfiltration` | cross-skill-exfiltration | HIGH |
| `cross-skill-privilege-network` | cross-skill-privilege-network | MEDIUM |
| `cross-skill-stealth` | cross-skill-stealth | HIGH |
| `cross-skill-cred-interpreter` | cross-skill-cred-interpreter | MEDIUM |
| `disguised-executable` | disguised-executable | HIGH |
| `python-bytecode` | python-bytecode | HIGH |
| `executable-artifact` | executable-artifact | MEDIUM |
| `archive-artifact` | archive-artifact | INFO |
| `uncertain-header` | uncertain-header | INFO |
| `ssrf-metadata-0` | ssrf-metadata | CRITICAL / HIGH ([ngữ cảnh](/docs/understand/audit-engine#sensitive-destinations)) |
| `ssrf-internal-0` | ssrf-internal | MEDIUM |
| `ssrf-dynamic-0` | ssrf-dynamic | MEDIUM |
| `unsafe-deserialization-python` | unsafe-deserialization | HIGH |
| `unsafe-deserialization-yaml` | unsafe-deserialization | HIGH |
| `unsafe-deserialization-torch` | unsafe-deserialization | HIGH |
| `unsafe-deserialization-php` | unsafe-deserialization | HIGH |
| `unsafe-deserialization-ruby` | unsafe-deserialization | HIGH |
| `unsafe-deserialization-js` | unsafe-deserialization | HIGH |

Trong `audit rules --format json`, các rule được đánh dấu *ngữ cảnh* ở trên mang `"severityContext": "python-inert"` trong khi chúng giữ mức độ nghiêm trọng CRITICAL tích hợp sẵn và regex của chúng. Đặt một mức độ nghiêm trọng hoặc thay thế regex sẽ xóa nó, vì việc hạ mức không còn áp dụng nữa.

## Lệnh con

| Lệnh con | Mô tả |
|----------|-------|
| `rules` | Duyệt, bật và tắt audit rules |
| `rules disable <id>` | Tắt một rule theo ID |
| `rules disable --pattern <p>` | Tắt mọi rule khớp một mẫu |
| `rules enable <id>` | Bật lại một rule theo ID |
| `rules enable --pattern <p>` | Bật lại mọi rule khớp một mẫu |
| `rules severity <id> <level>` | Ghi đè mức độ nghiêm trọng cho một rule |
| `rules severity --pattern <p> <level>` | Ghi đè mức độ nghiêm trọng cho mọi rule trong một nhóm mẫu |
| `rules reset` | Xóa mọi rule tùy chỉnh (restore mặc định tích hợp sẵn) |
| `rules builtin` | Hiển thị built-in rules có chạy hay không, và file nào đã quyết định |
| `rules builtin off` | Tắt mọi built-in rule, bao gồm những rule được thêm sau này; hỏi trước trừ khi có `--yes` |
| `rules builtin on` | Bật lại built-in rules, với các ghi đè của chúng |
| `rules init` | Tạo một `audit-rules.yaml` khởi đầu (giống `audit --init-rules`) |

## Xem thêm

- [`audit`](/docs/reference/commands/audit) — Tài liệu tham chiếu lệnh audit chính
- [Audit Engine](/docs/understand/audit-engine) — Cách audit engine hoạt động (mô hình mối đe dọa, chấm điểm rủi ro, phân tầng)
- [Bảo mật skill của bạn](/docs/how-to/advanced/security) — Hướng dẫn bảo mật cho đội ngũ
- [Xác thực skill CI/CD](/docs/how-to/recipes/ci-cd-skill-validation) — Công thức tự động hóa pipeline

## Khả năng áp dụng theo file {#file-applicability}

Danh sách `files` tùy chọn giới hạn một rule ở các đường dẫn khớp. Nó dùng cú pháp `path.Match` của Go (`*`, `?`, lớp ký tự). Một glob không có `/`, như `*.py`, khớp một tên cơ sở ở bất kỳ độ sâu nào. Một glob có `/`, như `scripts/*.php`, khớp toàn bộ đường dẫn tương đối so với gốc skill được quét; `*` không vượt qua `/`. Quét một file duy nhất dùng tên cơ sở; quét nội dung thô dùng tên file được cung cấp. Việc khớp không phân biệt hoa thường. Trường này lọc các file đã được trình quét chấp nhận; nó không thu thập thêm loại file nào.

Đường dẫn tuyệt đối, glob rỗng, đoạn đường dẫn rỗng/dấu chấm/thư mục cha, dấu gạch chéo ngược, dấu hai chấm, lớp ký tự không đúng định dạng và `**` đệ quy bị từ chối, bao gồm trong rules đã tắt và ghi đè không khớp. Bỏ qua `files` giữ nguyên khả năng áp dụng được kế thừa; một `files: []` rõ ràng xóa nó. Ghi đè ID và mẫu hỗ trợ trường này; ghi đè ID được ưu tiên. Một thay thế regex đầy đủ thay thế toàn bộ rule, bao gồm khả năng áp dụng và kiểm tra lời gọi tích hợp sẵn. `audit rules --format json` bao gồm danh sách `files` hiệu lực khi không rỗng.

```yaml
rules:
  - id: unsafe-deserialization-python
    files: ['*.py', 'scripts/*.txt']
```
