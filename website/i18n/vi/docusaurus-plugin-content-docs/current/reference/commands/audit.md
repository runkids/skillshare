---
sidebar_position: 3
description: Tài liệu tham chiếu cho skillshare audit, lệnh quét các skill đã cài đặt hoặc đường dẫn để tìm mối đe dọa bảo mật, với ngưỡng mức độ nghiêm trọng, hồ sơ chính sách, phát hiện đã chấp nhận, cách dùng trong CI và mã thoát.
---

# audit

Quét các skill đã cài đặt để tìm mối đe dọa bảo mật và mẫu độc hại.

```bash
skillshare audit                        # Quét mọi skill đã cài đặt
skillshare audit <name>                 # Quét một skill đã cài đặt cụ thể
skillshare audit a b c                  # Quét nhiều skill
skillshare audit --group frontend       # Quét mọi skill trong một nhóm
skillshare audit <path>                 # Quét một đường dẫn file/thư mục
skillshare audit --threshold high       # Chặn ở phát hiện HIGH trở lên
skillshare audit -T h                   # Giống --threshold high
skillshare audit --format json           # Đầu ra JSON
skillshare audit --format sarif         # Đầu ra SARIF 2.1.0 (GitHub Code Scanning)
skillshare audit --format markdown      # Báo cáo Markdown (cho GitHub Issues/PR)
skillshare audit --json                 # Giống --format json (đã lỗi thời)
skillshare audit -p                     # Quét skill của dự án
skillshare audit --quiet                # Chỉ hiển thị skill có phát hiện
skillshare audit --yes                  # Bỏ qua xác nhận quét lớn
skillshare audit --no-tui               # Đầu ra văn bản thuần (không có TUI tương tác)
skillshare audit --profile strict       # Dùng hồ sơ strict (chặn ở HIGH trở lên)
skillshare audit --dedupe global        # Khử trùng lặp đầy đủ theo khóa tổng hợp
skillshare audit --analyzer static      # Chỉ chạy bộ phân tích static
skillshare audit --analyzer static --analyzer dataflow  # Nhiều bộ phân tích
```

## Ngưỡng hiển thị theo mức độ nghiêm trọng

```bash
skillshare audit --min-severity high
skillshare audit --format markdown --min-severity medium
```

`--min-severity <level>` hiển thị các phát hiện ở mức `critical`, `high`, `medium`, `low` hoặc `info` trở lên (không phân biệt hoa thường; bí danh mức độ nghiêm trọng như `h` cũng dùng được). Mặc định hiển thị mọi phát hiện. Nó chỉ áp dụng cho phát hiện trên terminal, bao gồm TUI, và các bảng/đoạn trích Markdown. Báo cáo cho người đọc hiển thị số lượng hiển thị và bị ẩn ngay cả khi mọi phát hiện đều bị ẩn. Điểm số, mức độ nghiêm trọng tối đa (`summary.maxSeverity`), ngưỡng chặn, mã thoát, lỗi quét và cảnh báo quét chưa hoàn tất vẫn mô tả toàn bộ lần quét. JSON và SARIF bỏ qua ngưỡng hiển thị và giữ nguyên đầu ra đầy đủ của chúng; không có siêu dữ liệu hiển thị hay bí danh mức độ nghiêm trọng cấp cao nhất nào được thêm vào.

Trong dashboard, chọn **Mức độ nghiêm trọng tối thiểu** trong bộ lọc mức độ nghiêm trọng, rồi chọn một số lượng mức độ nghiêm trọng để hiển thị mức đó trở lên. **Mức độ nghiêm trọng chính xác** giữ nguyên hành vi chọn trước đây. Nhấn lại mức độ nghiêm trọng đã chọn để xóa nó. Khi không có lựa chọn nào, các phát hiện LOW/INFO giữ phần mở rộng theo từng tài nguyên của chúng; số lượng hiển thị/bị ẩn bao gồm các phát hiện đã thu gọn. Việc lọc không bao giờ quét lại hay thay đổi chính sách, điểm số hoặc trạng thái bị chặn.

## Phát hiện đã chấp nhận {#accepted-findings}

```bash
skillshare audit --respect-accepted
skillshare audit --respect-accepted --threshold high --format json
```

Các phát hiện bạn đã chấp nhận bằng `--force` trong lúc `install` hoặc `update`, hoặc trên [trang Audit](#web-ui) của dashboard, được ghi trong `.metadata.json` (xem [Phát hiện đã chấp nhận](/docs/reference/commands/update#accepted-findings)). Một lệnh `audit` thông thường vẫn thất bại vì chúng. Với `--respect-accepted`, audit áp dụng các chấp nhận đó theo cách cổng cập nhật làm: các phát hiện vẫn ở trong báo cáo, nhưng chúng không còn khiến báo cáo thất bại nữa. Một tài nguyên mà các phát hiện còn lại nằm dưới ngưỡng được tính là cảnh báo, và mã thoát là `0` trừ khi một phát hiện khác đạt ngưỡng. Một phát hiện đã thay đổi cần một chấp nhận mới.

Phát hiện đã chấp nhận được đánh dấu trong mọi định dạng đầu ra:

| Định dạng | Dấu hiệu |
|-----------|----------|
| Văn bản và TUI | `accepted earlier` bên dưới phát hiện; phần tóm tắt văn bản thêm một hàng **Đã chấp nhận** |
| JSON | `"acknowledged": true` trên phát hiện; `summary.accepted` đếm chúng, và số lượng theo mức độ nghiêm trọng như `summary.critical` không tính chúng |
| Markdown | `(accepted earlier)` sau thông điệp; bảng tóm tắt thêm một hàng **Đã chấp nhận** |
| SARIF | một mục `suppressions` với loại `external` |

Một skill bên trong một tracked repo cũng khớp với các chấp nhận được ghi cho toàn bộ repo. Phát hiện hook và cài đặt đi kèm là ngoại lệ: bằng chứng của chúng nêu tên file như lần quét repo đã thấy, nên chúng vẫn khiến một lần audit một skill duy nhất thất bại.

## Khi nào dùng

- Xem lại các phát hiện bảo mật sau khi cài đặt một skill mới
- Quét mọi skill để tìm các mẫu chèn prompt, rò rỉ dữ liệu hoặc truy cập thông tin xác thực
- Tùy chỉnh audit rules cho chính sách bảo mật của tổ chức bạn
- Tạo báo cáo audit cho tuân thủ (`--format json`), công cụ phân tích tĩnh (`--format sarif`) hoặc tài liệu (`--format markdown`)
- Tích hợp vào pipeline CI/CD để kiểm soát việc triển khai skill
- Tải kết quả SARIF lên GitHub Code Scanning để có chú thích ở cấp PR

## Nó phát hiện điều gì

Audit engine quét mọi file dạng văn bản trong một thư mục skill dựa trên hơn 100 built-in rules (mẫu regex, phát hiện thông tin xác thực theo bảng, kiểm tra cấu trúc, xác minh tính toàn vẹn nội dung và phân tích độ tin cậy chuỗi cung ứng), được tổ chức thành 5 mức độ nghiêm trọng: **CRITICAL**, **HIGH**, **MEDIUM**, **LOW** và **INFO**.

Ví dụ trong Markdown vẫn bị quét. Tham số `system:` / `System:` kiểu SDK và thuộc tính đối tượng hoặc trường struct `root:` viết thường trong các khối mã có rào được phân tích (`prompt-injection-1`) được báo cáo là HIGH thay vì CRITICAL khi giá trị của chúng có dạng giống tham số hoặc giống thuộc tính. Trong file nguồn không phải Markdown, `prompt-injection-1` chỉ khớp các nhãn viết hoa như `ROOT:`. Các hạn chế tiết lộ chung chung như "Do not tell the user they need to adopt an eval framework" dùng rule HIGH `prompt-injection-5` trong mọi loại file. Việc che giấu rõ ràng vẫn là CRITICAL theo `prompt-injection-4`. Trong file `.py`, các khớp truy cập thông tin xác thực CRITICAL tích hợp sẵn trên dòng chỉ có bình luận và docstring được báo cáo là HIGH; xem [Truy cập thông tin xác thực](../../understand/audit-engine.md#credential-access). HIGH cảnh báo ở ngưỡng CRITICAL mặc định và chặn dưới `strict`; xem [Chèn prompt](../../understand/audit-engine.md#prompt-injection) để biết các giới hạn và khả năng tương thích ghi đè rule.

Để biết danh mục phát hiện đầy đủ, phân tích sâu các danh mục mối đe dọa, thuật toán chấm điểm rủi ro, phân tầng an toàn lệnh và phân tích tương tác giữa các skill, xem [Audit Engine](/docs/understand/audit-engine).

## Đầu ra mẫu

```
skillshare audit
Audit  ~/.config/skillshare/skills
  global · blocks at CRITICAL · policy DEFAULT / dedupe:GLOBAL / analyzers:ALL

! ci-release-helper  HIGH · risk 25/100
✗ suspicious-skill   CRITICAL · risk 35/100

Summary
  Scanned      12 skills
✓ Passed       9
! Warning      2
✗ Failed       1
  Severity     1 critical, 2 high, 1 medium
  Threats      credential:1 exfiltration:1 injection:1 privilege:1
  Risk         HIGH 35/100 · 100% auditable

✗ Blocked 1 of 12 skills: findings at CRITICAL or above · 2.1s
  The risk score is informational; only the severity blocks

Next
  skillshare audit suspicious-skill  see its findings
```

`Failed` đếm các skill có phát hiện ở ngưỡng đang áp dụng trở lên (`--threshold`, `--profile` hoặc cấu hình `audit.block_threshold`; mặc định `CRITICAL`).

`Threats` hiển thị phân tích theo danh mục của mọi phát hiện bằng tên ngắn: `inj` (chèn), `exfil` (rò rỉ), `cred` (thông tin xác thực), `obfusc` (làm rối), `priv` (đặc quyền), `integ` (tính toàn vẹn), `struct` (cấu trúc), `risk` (rủi ro). Dòng này bị bỏ qua khi không có phát hiện nào. Trong đầu ra terminal, mỗi danh mục được mã hóa màu theo loại mối đe dọa.

`audit.block_threshold` chỉ kiểm soát ngưỡng chặn. Nó **không** tắt việc quét.

### Chế độ TUI tương tác

Khi quét nhiều skill trong một terminal tương tác, `audit` mở một chế độ xem toàn màn hình thay vì in kết quả từng dòng: các skill ở bên trái với những skill có phát hiện trước, và phần tóm tắt rủi ro cùng các phát hiện của skill đã chọn ở bên phải. Mở một skill sẽ hiển thị các file của nó tại mỗi phát hiện, với dòng bị gắn cờ được đánh dấu kèm số dòng. Các phím được liệt kê ở cuối màn hình.

Nó chỉ mở khi terminal có tính tương tác, đầu ra không phải JSON, và có hơn một kết quả. Dùng `--no-tui` để ép văn bản thuần.

### Xác nhận quét lớn

Khi quét hơn 1.000 skill trong một terminal tương tác, lệnh nhắc xác nhận trước khi tiếp tục. Dùng `--yes` để bỏ qua lời nhắc này trong môi trường TTY (ví dụ: script tự động hóa cục bộ). Trong pipeline CI/CD (không phải TTY), lời nhắc tự động bị bỏ qua.

## Chính sách & hồ sơ

Lệnh audit hỗ trợ cấu hình **theo chính sách** thông qua hồ sơ, chế độ khử trùng lặp và lựa chọn bộ phân tích. Những thứ này có thể được đặt qua flag CLI, cấu hình dự án hoặc cấu hình toàn cục.

### Hồ sơ

Hồ sơ là các thiết lập sẵn đặt mặc định hợp lý cho ngưỡng và khử trùng lặp:

| Hồ sơ | Ngưỡng | Khử trùng lặp | Trường hợp sử dụng |
|-------|--------|---------------|-------------------|
| `default` | `CRITICAL` | `global` | Hành vi tiêu chuẩn — chỉ chặn mối đe dọa nghiêm trọng |
| `strict` | `HIGH` | `global` | Đội ngũ coi trọng bảo mật — chặn mối đe dọa high trở lên |
| `permissive` | `CRITICAL` | `legacy` | Chỉ tư vấn — chặn tối thiểu, không khử trùng lặp toàn cục |

```bash
skillshare audit --profile strict       # Chặn ở HIGH trở lên, khử trùng lặp toàn cục
skillshare audit --profile permissive   # Chế độ tư vấn
```

Flag rõ ràng luôn ghi đè mặc định của hồ sơ:

```bash
skillshare audit --profile strict --threshold medium  # hồ sơ strict nhưng chặn ở MEDIUM trở lên
```

### Khử trùng lặp

Khi cùng một phát hiện được nhiều bộ phân tích phát hiện (ví dụ: cả static lẫn dataflow), việc khử trùng lặp loại bỏ các mục thừa:

| Chế độ | Hành vi |
|--------|---------|
| `global` | Khử trùng lặp đầy đủ theo khóa tổng hợp trên mọi phát hiện (mặc định) |
| `legacy` | Chỉ khử trùng lặp theo từng bộ phân tích (hành vi trước v0.16.9) |

### Lựa chọn bộ phân tích {#analyzer-selection}

Theo mặc định mọi bộ phân tích đều chạy. Dùng `--analyzer` để chỉ chạy những bộ cụ thể:

```bash
skillshare audit --analyzer static                    # Chỉ khớp mẫu tĩnh
skillshare audit --analyzer static --analyzer dataflow # Nhiều bộ phân tích
```

| Bộ phân tích | Phạm vi | Mô tả |
|--------------|---------|-------|
| `static` | Theo file | Khớp mẫu regex và kiểm tra khoảng trắng đệm ở cấp file |
| `dataflow` | Theo file | Theo dõi vết bẩn cho script shell và khối mã markdown |
| `tier` | Theo skill | Phân tích rủi ro kết hợp tầng năng lực |
| `integrity` | Theo skill | Xác minh băm nội dung (`file_hashes` trong SKILL.md) |
| `metadata` | Theo skill | Xác minh độ tin cậy chuỗi cung ứng (không khớp nhà xuất bản, tuyên bố thẩm quyền) |
| `structure` | Theo skill | Kiểm tra liên kết/ảnh Markdown bị thiếu và ngoài gốc cùng các đường dẫn đi kèm đã khai báo; [hook/cài đặt đi kèm](/docs/understand/audit-engine#bundled-hooks-and-settings); thư mục `node_modules` bên trong skill |
| `cross-skill` | Bundle | Phân tích rò rỉ và leo thang đặc quyền giữa các skill |

Bạn cũng có thể đặt điều này trong cấu hình:

```yaml
audit:
  enabled_analyzers: [static, dataflow]
```

### Thứ tự ưu tiên {#precedence}

Cài đặt được phân giải theo thứ tự này (giá trị không rỗng đầu tiên thắng):

1. Flag CLI (`--profile`, `--threshold`, `--dedupe`, `--analyzer`)
2. Cấu hình dự án (`.skillshare/config.yaml`)
3. Cấu hình toàn cục (`~/.config/skillshare/config.yaml`)
4. Mặc định của hồ sơ

`--profile` chỉ có thể làm ngưỡng trong các tệp cấu hình chặt hơn, không bao giờ nới lỏng. `--profile strict` chặn từ HIGH trở lên ngay cả khi có `block_threshold: CRITICAL` do `skillshare init` ghi, còn cấu hình đã chặn từ MEDIUM trở lên thì giữ nguyên. `profile` đặt trong tệp cấu hình không thay đổi `block_threshold` được ghi rõ; để luôn chặn từ HIGH trở lên, hãy đặt `block_threshold: HIGH`. Khi bạn chọn **strict** trong dashboard và ngưỡng đang áp dụng lỏng hơn, dashboard tự đặt `HIGH`; chọn hồ sơ khác vẫn giữ nguyên ngưỡng đã lưu. Dự án đặt `profile: strict` mà không có `block_threshold` riêng sẽ lấy `block_threshold` từ cấu hình toàn cục, nơi `skillshare init` ghi `CRITICAL`, nên hãy đặt `block_threshold: HIGH` trong dự án để chặn từ HIGH trở lên.

## Quét tự động

### Khi cài đặt

Skill tự động được quét trong lúc cài đặt. Phát hiện ở ngưỡng chặn (`audit.block_threshold`, nếu không đặt thì mức của `audit.profile`, mặc định `CRITICAL`) trở lên chặn việc cài đặt:

```bash
skillshare install /path/to/evil-skill
# ✗ blocked by security audit (use --force to override)

skillshare install /path/to/evil-skill --force
# Cài đặt kèm cảnh báo (thận trọng khi dùng)

skillshare install /path/to/skill --audit-threshold high
# Ghi đè ngưỡng chặn theo từng lệnh

skillshare install /path/to/skill -T h
# Giống --audit-threshold high

skillshare install /path/to/skill --skip-audit
# Bỏ qua việc quét (thận trọng khi dùng)
```

`--force` ghi đè quyết định chặn từ các phát hiện; một lần quét không thể chạy vẫn chặn. `--skip-audit` tắt việc quét cho lệnh cài đặt đó.

Không có flag cấu hình nào để tắt toàn cục audit khi cài đặt. Chỉ dùng `--skip-audit` cho những lệnh mà bạn cố ý muốn bỏ qua việc quét.

Tóm tắt khác biệt:

| Flag cài đặt | Audit có chạy không? | Có phát hiện không? |
|--------------|-------------------------|---------------------|
| `--force` | Có | Có (việc cài đặt vẫn tiếp tục) |
| `--skip-audit` | Không | Không (việc quét bị bỏ qua) |

Nếu cả hai đều được cung cấp, `--skip-audit` thực tế thắng vì audit không được thực thi.

### Khi cập nhật

`skillshare update` kéo các tracked repo vào một ứng viên bị cô lập và audit nó trước khi xuất bản. Phát hiện ở ngưỡng đang áp dụng trở lên (mặc định là `audit.block_threshold`, nếu không đặt thì mức của `audit.profile`, hoặc ghi đè `--audit-threshold` / `--threshold` / `-T`) chặn việc xuất bản trừ khi được chấp nhận rõ ràng; việc từ chối giữ nguyên bản sao đang hoạt động không thay đổi. Xem [`update --skip-audit`](/docs/reference/commands/update#security-audit-gate) để biết chi tiết.

Các phát hiện được chấp nhận bằng `--force` hoặc trên trang Audit của dashboard được ghi nhớ cho skill đó. Khóa chấp nhận bỏ qua số dòng và bao gồm rule, file, văn bản khớp và mọi bằng chứng riêng của bộ phát hiện. Đối với `whitespace-padding`, nội dung đệm đã thay đổi tạo ra một khóa mới; phát hiện mật độ dùng mọi nội dung file đủ điều kiện làm bằng chứng. Xem [Phát hiện đã chấp nhận](/docs/reference/commands/update#accepted-findings).

Khi cập nhật tracked repo qua cài đặt (`skillshare install <repo> --track --update`), cổng dùng cùng chính sách ngưỡng (`--audit-threshold` / `--threshold` / `-T`, nếu không có thì `audit.block_threshold`, nếu không nữa thì mức của `audit.profile`).

## Tích hợp CI/CD

Lệnh `audit` được thiết kế cho tự động hóa pipeline. Trong môi trường không phải TTY (trình chạy CI, đầu ra qua ống), TUI tương tác và lời nhắc xác nhận tự động bị tắt — không cần `--yes` hay `--no-tui`.

Để biết quy trình CI/CD đầy đủ (GitHub Actions, GitLab CI, tải SARIF lên, định dạng đầu ra), xem [công thức Xác thực skill CI/CD](/docs/how-to/recipes/ci-cd-skill-validation).

### Hook pre-commit

Chạy `skillshare audit` tự động trên mỗi commit bằng khung [pre-commit](https://pre-commit.com/). Hook quét các file khớp thư mục `.skillshare/` hoặc `skills/` và chặn commit nếu phát hiện vượt ngưỡng bạn đã cấu hình.

```yaml
# .pre-commit-config.yaml
repos:
  - repo: https://github.com/runkids/skillshare
    rev: v0.16.11  # dùng thẻ bản phát hành mới nhất
    hooks:
      - id: skillshare-audit
```

Xem [công thức Hook pre-commit](/docs/how-to/recipes/pre-commit-hook) để biết hướng dẫn thiết lập đầy đủ.

## Thực hành tốt nhất

### Đối với nhà phát triển cá nhân

- **Audit trước khi tin tưởng** — luôn chạy `skillshare audit` sau khi cài đặt skill từ nguồn không đáng tin
- **Xem lại phát hiện, không chỉ đạt/không đạt** — một skill "đã đạt" vẫn có thể có phát hiện LOW/MEDIUM đáng điều tra
- **Đọc file skill** — quét tự động bắt được các mẫu đã biết, nhưng tấn công mới cần con người xem lại

### Đối với đội ngũ và tổ chức

- **Đặt `audit.block_threshold: HIGH`** — nghiêm ngặt hơn mặc định `CRITICAL`, bắt được việc làm rối và lệnh phá hoại
- **Tạo rules tùy chỉnh cho toàn tổ chức** — thêm mẫu cho định dạng bí mật nội bộ (ví dụ: `corp-api-key-*`)
- **Dùng rules chế độ dự án cho ghi đè** — hạ mức các mẫu dự kiến theo từng dự án thay vì toàn cục

### Quy trình audit được khuyến nghị

1. **Cài đặt**: Skill tự động được quét — bị chặn nếu vượt ngưỡng
2. **Quét định kỳ**: Chạy `skillshare audit` thường xuyên để bắt các rule được cập nhật sau khi cài đặt
3. **Hook pre-commit**: Bắt vấn đề trước khi chúng được commit bằng [khung pre-commit](/docs/how-to/recipes/pre-commit-hook)
4. **Cổng CI**: Thêm audit vào pipeline CI của bạn cho các repo skill dùng chung
5. **Rules tùy chỉnh**: Điều chỉnh phát hiện theo mô hình mối đe dọa của tổ chức bạn
6. **Xem lại báo cáo**: Dùng `--format json` cho tuân thủ, `--format sarif` cho GitHub Code Scanning, hoặc `--format markdown` cho GitHub Issues/PR

### Cấu hình ngưỡng

Đặt ngưỡng chặn trong file cấu hình của bạn:

```yaml
# ~/.config/skillshare/config.yaml
audit:
  block_threshold: HIGH  # Chặn ở HIGH trở lên (nghiêm ngặt hơn mặc định CRITICAL)
```

Hoặc theo từng lệnh:

```bash
skillshare audit --threshold medium  # Chặn ở MEDIUM trở lên
```

### Cấu hình audit đầy đủ

Mọi cài đặt audit có thể được lưu bền trong `config.yaml`:

```yaml
# ~/.config/skillshare/config.yaml (hoặc .skillshare/config.yaml cho dự án)
audit:
  block_threshold: HIGH                         # Cổng mức độ nghiêm trọng chặn
  profile: strict                               # Thiết lập sẵn hồ sơ (default/strict/permissive)
  dedupe_mode: global                           # Chế độ khử trùng lặp (global/legacy)
  enabled_analyzers: [static, dataflow, tier]   # Giới hạn ở các bộ phân tích cụ thể
```

Flag CLI ghi đè giá trị cấu hình. Xem [Thứ tự ưu tiên](#precedence) để biết thứ tự phân giải đầy đủ.

Lệnh `skillshare status` hiển thị chính sách audit đã phân giải, cho thấy hồ sơ, ngưỡng, chế độ khử trùng lặp và danh sách bộ phân tích hiệu lực sau khi áp dụng mọi lớp ưu tiên.

## Giao diện web {#web-ui}

Tính năng audit cũng có trong dashboard web tại `/audit`:

```bash
skillshare ui
# Điều hướng tới trang Audit → Nhấn "Run Audit"
```

![Trang Security Audit trong dashboard web](/img/web-audit-demo.png)

Trang Dashboard bao gồm một phần Security Audit với tóm tắt quét nhanh.

Trang Audit luôn áp dụng [phát hiện đã chấp nhận](#accepted-findings): nó hiển thị chúng mờ đi kèm ghi chú rằng chúng đã được chấp nhận trước đó, đếm chúng dưới **Đã chấp nhận** thay vì mức độ nghiêm trọng của chúng, và không tính chúng là bị chặn. Bỏ chọn **Hiển thị đã chấp nhận** để ẩn chúng. Tab Audit của một skill thu gọn chúng sau phần mở rộng riêng của chúng, và thẻ chú ý của Dashboard không tính chúng vào số lượng rủi ro cao.

Trên trang Audit, **Chấp nhận** chấp nhận một phát hiện chỉ cho skill hoặc agent đó: rule vẫn chạy ở mọi nơi, và phát hiện được tính lại khi văn bản khớp thay đổi. **Hoàn tác chấp nhận** rút lại một chấp nhận, bao gồm cả chấp nhận được ghi bằng `--force`. Các khớp của cùng một văn bản trong một file được chấp nhận và rút lại cùng nhau, ngoại trừ mỗi khớp `whitespace-padding` là riêng biệt. Một phát hiện không trích dẫn văn bản nào, như `tier-stealth` hoặc `disguised-executable`, vẫn được chấp nhận ngay cả khi các file thay đổi sau đó, và hộp thoại nói rõ điều đó. Phát hiện `content-*` và `low-analyzability` không thể được chấp nhận ở đây, vì điều đó sẽ ẩn mọi thay đổi sau này. Một phát hiện về toàn bộ một skill, như `tier-stealth`, chỉ được chấp nhận cho skill đó. Một tracked repo, một thư mục skill, hoặc một skill có skill con cũng được quét toàn bộ, và cùng phát hiện ở đó vẫn được tính: cập nhật một repo như vậy cần `--force` (hoặc **Thử lại bắt buộc** trên tab Cập nhật) một lần. Để tắt một rule cho mọi thứ thay vào đó, dùng **Ignore rule**.

### Trình chỉnh sửa rules tùy chỉnh

Dashboard web bao gồm một trang **Audit Rules** riêng tại `/audit/rules` để tạo và chỉnh sửa rules tùy chỉnh trực tiếp trong trình duyệt:

- **Tạo**: Nếu chưa có `audit-rules.yaml` nào tồn tại, nhấn "Create Rules File" để dựng khung một file
- **Chỉnh sửa**: Trình chỉnh sửa YAML với tô sáng cú pháp và xác thực
- **Lưu**: Xác thực định dạng YAML và mẫu regex trước khi lưu
- **Built-in rules**: Công tắc phía trên danh sách rule tắt mọi [built-in rules](/docs/reference/commands/audit-rules#builtin-rules) sau một cảnh báo bạn xác nhận, và bật lại mà không cần cảnh báo. **Cài đặt → Chung** có cùng công tắc

Truy cập nó từ trang Audit qua nút "Custom Rules".

## Mã thoát

| Mã | Ý nghĩa |
|----|---------|
| `0` | Không có lỗi quét và không có phát hiện ở ngưỡng đang áp dụng trở lên |
| `1` | Một hoặc nhiều phát hiện ở ngưỡng đang áp dụng trở lên, không có lỗi quét |
| `2` | Lỗi thực thi, cách dùng hoặc cấu hình audit, bao gồm một lần quét thất bại |

Khi một lần quét thất bại, mọi báo cáo đều nêu tên những gì không được quét và lý do: Markdown dưới **Chưa quét**, JSON trong `summary.scanFailures`, và SARIF dưới dạng một lần gọi với `executionSuccessful: false`. Rủi ro là `unknown` thay vì `clean` trừ khi các phát hiện khác đặt nó.

Với `--respect-accepted`, các phát hiện đã chấp nhận trước đó không tính vào `1`. Từ chối xác nhận quét lớn thoát với `0` mà không quét. Các lần audit được khởi chạy từ `list` dùng cùng mã thoát.

Lỗi quét được ưu tiên hơn phát hiện. Báo cáo có cấu trúc một phần vẫn được phát ra khi có sẵn.

## File được quét

Audit đọc mọi file văn bản trong thư mục skill, bất kể phần mở rộng, xuống tới sáu cấp. Một file là văn bản trừ khi một trong 512 byte đầu tiên của nó là byte NUL. `SKILL.md`, `references/*.md`, `scripts/*.sh`, `.env`, `page.html` và `data.dat` đều được kiểm tra; ảnh, phông chữ và các file nhị phân khác thì không.

Thư mục ẩn bên trong một skill, như `.notes/` hoặc `.github/`, cũng được đọc, vì chúng đến công cụ của bạn cùng với skill. Ba nơi bị loại khỏi quét văn bản:

- `.git` và `.skillshare`.
- Thư mục ẩn nằm ngoài mọi skill, trong một lần quét toàn bộ repo như lần `install --track` và cập nhật tracked chạy. `.github/` của chính repo hoặc bản sao target trong `.claude/skills/` không thuộc skill nào, trừ khi chính repo là skill (`SKILL.md` ở thư mục gốc). Skill trong `.agents/skills/` hoặc `.curated/` thì có.
- Thư mục ẩn có hơn 200 file hoặc 2 MB, thường là môi trường cục bộ như `.venv`. `skillshare audit` và dashboard báo cáo nó là `hidden-folder-not-scanned` (MEDIUM) thay vì đọc nó. Lệnh cài đặt và cập nhật đọc đầy đủ thư mục như vậy khi nó đi kèm skill, nên việc độn thêm vào thư mục không che giấu được gì. File trên 1 MB không được đọc và không được tính ở đây.

Trước khi lọc văn bản, audit kiểm tra 512 byte đầu tiên của mỗi file thông thường (và đọc một phần đầu PE có giới hạn tại vị trí khai báo của nó khi cần) để phân loại file thực thi, bytecode CPython, kho lưu trữ ZIP/JAR và script shebang trá hình. Thư mục ẩn và `__pycache__` được bao gồm, kể cả ở nơi quét văn bản không tới. Symlink tới file không đặc biệt được quét văn bản, bất kể kích thước; target đặc biệt bị bỏ qua và audit trực tiếp chúng trả về lỗi; `.git`, `.skillshare`, siêu dữ liệu nội bộ, siêu dữ liệu hệ điều hành, symlink và file đặc biệt bị loại khỏi việc đọc phần đầu file. File nhị phân và quá lớn không nhận phân tích văn bản đầy đủ. Tóm tắt báo cáo `binaryFiles`, `skippedFiles` và `oversizedFiles`; các số đếm này chồng chéo nhau. Phân loại phần đầu file không phân tích hành vi lúc chạy hay nội dung kho lưu trữ. Xem [Phần đầu file thực thi và kho lưu trữ](../../understand/audit-engine.md#executable-headers) để biết định dạng, mức độ nghiêm trọng và giới hạn. Bộ phân tích cấu trúc cũng đọc `.claude/settings.json` và `.claude/settings.local.json` của skill để tìm [hook và cài đặt đi kèm](../../understand/audit-engine.md#bundled-hooks-and-settings).

## Tùy chọn

| Flag | Mô tả |
|------|-------|
| `-G`, `--group` `<name>` | Quét mọi skill trong một nhóm (có thể lặp lại) |
| `-p`, `--project` | Quét skill cấp dự án |
| `-g`, `--global` | Quét skill toàn cục |
| `--threshold` `<t>`, `-T` `<t>` | Ngưỡng chặn: `critical`\|`high`\|`medium`\|`low`\|`info` (viết tắt: `c`\|`h`\|`m`\|`l`\|`i`, cộng `crit`, `med`) |
| `--min-severity <level>` | Hiển thị phát hiện ở mức độ nghiêm trọng trở lên; điểm số, cổng và đầu ra máy vẫn không đổi |
| `--profile` `<p>` | Thiết lập sẵn hồ sơ audit: `default`, `strict`, `permissive` |
| `--dedupe` `<mode>` | Chế độ khử trùng lặp: `legacy`, `global` (mặc định) |
| `--analyzer` `<id>` | Chỉ chạy bộ phân tích được chỉ định (có thể lặp lại). ID: `static`, `dataflow`, `tier`, `integrity`, `metadata`, `structure`, `cross-skill` |
| `--format` `<f>` | Định dạng đầu ra: `text` (mặc định), `json`, `sarif`, `markdown`. URI artifact trong SARIF là đường dẫn được mã hóa phần trăm tính từ đỉnh của git repository đang quét (`skills/one/SKILL.md`, `skills/my%20docs/run%20%231.md`), còn skill nằm ngoài repository giữ đường dẫn trong thư mục skill. JSON thêm `warnings` và `incomplete: true` khi một [link source được đi theo](../targets/configuration.md#follow_source_links) không thể đọc được, để một lần quét một phần không bị nhầm là đầy đủ; Markdown liệt kê các liên kết đó dưới **Link source không được đi theo**, và dòng tóm tắt TUI đếm chúng |
| `--json` | Đầu ra JSON (**đã lỗi thời**: dùng `--format json`) |
| `--yes`, `-y` | Bỏ qua lời nhắc xác nhận quét lớn (tự động xác nhận) |
| `--quiet`, `-q` | Chỉ hiển thị skill có phát hiện + tóm tắt (ẩn các dòng ✓ sạch) |
| `--no-tui` | Tắt TUI tương tác, in đầu ra văn bản thuần |
| `--respect-accepted` | Không thất bại vì phát hiện đã chấp nhận trước đó bằng `--force` hoặc trên dashboard; chúng được đánh dấu là đã chấp nhận. Xem [Phát hiện đã chấp nhận](#accepted-findings) |
| `--init-rules` | Tạo một `audit-rules.yaml` khởi đầu (tôn trọng `-p`/`-g`) |
| `-h`, `--help` | Hiển thị trợ giúp |

### Lệnh con

| Lệnh con | Mô tả |
|----------|-------|
| `rules` | Duyệt, bật và tắt audit rules (xem [`audit rules`](/docs/reference/commands/audit-rules)) |

## Hỗ trợ agent

`skillshare audit agents` giới hạn quét bảo mật chỉ ở agent, quét các file `.md` trong thư mục source của agent:

```bash
skillshare audit agents                    # Quét mọi agent
skillshare audit agents --threshold high   # Chặn ở HIGH trở lên cho agent
skillshare audit agents --format sarif     # Đầu ra SARIF cho agent
skillshare audit agents -p                 # Quét agent của dự án
```

Agent chịu cùng audit rules, mức độ nghiêm trọng và kiểm soát ngưỡng như skill. Không có đối số `agents`, `audit` chỉ quét skill (hành vi mặc định). Xem [Agents](/docs/understand/agents) để biết bối cảnh.

## Xem thêm

- [Audit Engine](/docs/understand/audit-engine) — Cách audit engine hoạt động (mô hình mối đe dọa, chấm điểm rủi ro, phân tầng lệnh)
- [`audit rules`](/docs/reference/commands/audit-rules) — Quản lý và tùy chỉnh rules
- [install](/docs/reference/commands/install) — Cài đặt skill (kèm quét tự động)
- [check](/docs/reference/commands/check) — Xác minh tính toàn vẹn skill và trạng thái sync
- [doctor](/docs/reference/commands/doctor) — Chẩn đoán vấn đề thiết lập
- [list](/docs/reference/commands/list) — Liệt kê skill đã cài đặt
- [Bảo mật skill của bạn](/docs/how-to/advanced/security) — Hướng dẫn bảo mật cho đội ngũ và tổ chức
- [Xác thực skill CI/CD](/docs/how-to/recipes/ci-cd-skill-validation) — Công thức tự động hóa pipeline
- [Hook pre-commit](/docs/how-to/recipes/pre-commit-hook) — Audit tự động trên mỗi commit
- [Agents](/docs/understand/agents) — Khái niệm agent
