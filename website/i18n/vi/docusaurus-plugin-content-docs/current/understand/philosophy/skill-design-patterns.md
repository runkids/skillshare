---
sidebar_position: 4
description: Năm mẫu skill theo cấu trúc, gồm Tool Wrapper, Generator, Reviewer và Inversion, kèm khi nào dùng mẫu nào, cách sinh mẫu bằng skillshare new -P, và ví dụ minh họa.
---

# Các mẫu thiết kế skill

Năm mẫu theo cấu trúc để khởi đầu nhanh cho skill của bạn. Chọn một mẫu, sinh template bằng `skillshare new`, rồi tùy chỉnh từ đó.

:::tip Bắt đầu nhanh
Dùng `skillshare new my-skill -P <pattern>` để sinh template cho bất kỳ mẫu nào. Chạy `skillshare new my-skill` để mở bộ chọn tương tác.
:::

---

## Phần 1: Tham chiếu nhanh

### Tổng quan các mẫu

| Mẫu | Nó làm gì | Dùng khi |
|---------|-------------|----------|
| Tool Wrapper | Dạy agent cách dùng một thư viện/API | Agent cần quy ước riêng của lĩnh vực |
| Generator | Sinh đầu ra có cấu trúc từ một template | Bạn cần định dạng tài liệu/mã nhất quán |
| Reviewer | Chấm điểm/kiểm tra theo một checklist | Review mã, kiểm tra bảo mật, kiểm tra chất lượng |
| Inversion | Agent phỏng vấn người dùng trước khi hành động | Thu thập yêu cầu, lập kế hoạch dự án |
| Pipeline | Quy trình nhiều bước với các điểm kiểm tra | Tác vụ phức tạp cần cổng xác thực |

### Tôi nên dùng mẫu nào?

```mermaid
flowchart TD
    A[Skill của bạn<br/>cần làm gì?] --> B{Dạy cách<br/>dùng thứ gì đó?}
    B -->|Có| C[Tool Wrapper]
    B -->|Không| D{Sinh đầu ra<br/>có định dạng?}
    D -->|Có| E[Generator]
    D -->|Không| F{Kiểm tra chất lượng<br/>hoặc tuân thủ?}
    F -->|Có| G[Reviewer]
    F -->|Không| H{Cần thông tin<br/>từ người dùng trước?}
    H -->|Có| I[Inversion]
    H -->|Không| J[Pipeline]
```

### Danh mục trường hợp sử dụng

Khi tạo skill, bạn cũng có thể gắn thẻ **danh mục** (category) để báo hiệu lĩnh vực của nó:

| Danh mục | Mô tả | Ví dụ |
|----------|-------------|----------|
| `library` | Tham chiếu thư viện & API | `billing-lib`, `internal-platform-cli` |
| `verification` | Xác thực sản phẩm | `signup-flow-driver`, `checkout-verifier` |
| `data` | Lấy & phân tích dữ liệu | `funnel-query`, `grafana` |
| `automation` | Quy trình nghiệp vụ & tự động hóa nhóm | `standup-post`, `weekly-recap` |
| `scaffold` | Dựng khung mã & template | `new-migration`, `create-app` |
| `quality` | Chất lượng & review mã | `adversarial-review`, `testing-practices` |
| `cicd` | CI/CD & triển khai | `babysit-pr`, `deploy-service` |
| `runbook` | Runbook & ứng phó sự cố | `oncall-runner`, `log-correlator` |
| `infra` | Vận hành hạ tầng | `orphan-cleanup`, `cost-investigation` |

Danh mục được lưu trong frontmatter của SKILL.md và độc lập với mẫu — mọi mẫu đều kết hợp được với mọi danh mục.

---

## Phần 2: Ví dụ chi tiết

### Tool Wrapper

Dạy agent cách dùng một thư viện, framework hoặc API cụ thể bằng cách nhúng các quy ước và ví dụ sử dụng.

Agent nạp các quy ước một lần và áp dụng chúng mỗi khi viết hoặc review mã chạm tới thư viện đó. Điều này giữ kiến thức riêng của lĩnh vực khỏi đầu bạn và đưa vào một skill lặp lại được.

**SKILL.md ví dụ:**

```markdown
---
name: billing-lib
description: >-
  Quy ước cho SDK billing-lib. Dùng khi viết hoặc review
  mã import billing-lib hoặc xử lý luồng thanh toán.
pattern: tool-wrapper
category: library
---

# Billing Lib

## Quy ước cốt lõi

Nạp và tuân theo các quy tắc trong `references/conventions.md` trước khi viết bất kỳ mã nào.

## Khi review mã

- Kiểm tra mọi lời gọi API tuân theo quy ước
- Xác thực xử lý lỗi khớp với mẫu của thư viện
- Đảm bảo import và khởi tạo đúng

## Khi viết mã

- Tuân theo quy ước từ `references/conventions.md`
- Dùng mẫu đặc trưng (idiomatic) cho thư viện/API này
- Bao gồm xử lý lỗi cho các kiểu thất bại phổ biến
```

**Cấu trúc thư mục:**

```
billing-lib/
├── SKILL.md
└── references/
    └── conventions.md      # Mẫu API, mã lỗi, khởi tạo
```

**Biến thể:** Một số skill tool-wrapper bao gồm `references/examples.md` với đoạn mã sao chép-dán, hoặc `references/migration.md` cho nâng cấp phiên bản.

---

### Generator

Sinh đầu ra có cấu trúc (tài liệu, file cấu hình, mã) bằng cách điền một template theo hướng dẫn phong cách. Agent thu thập biến từ người dùng, rồi sinh đầu ra nhất quán mỗi lần.

**SKILL.md ví dụ:**

```markdown
---
name: rfc-writer
description: >-
  Sinh tài liệu RFC theo template của nhóm. Dùng khi người dùng
  nói "write an RFC", "new proposal", hoặc "design doc".
pattern: generator
category: scaffold
---

# RFC Writer

## Các bước

### Bước 1: Nạp hướng dẫn phong cách

Đọc `references/style-guide.md` để biết quy tắc định dạng và đặt tên.

### Bước 2: Nạp template

Đọc `assets/template.md` làm cấu trúc nền.

### Bước 3: Thu thập đầu vào

Hỏi người dùng họ cần sinh gì. Thu thập mọi biến bắt buộc.

### Bước 4: Sinh

Điền template theo hướng dẫn phong cách. Đảm bảo mọi placeholder đều được thay thế.

### Bước 5: Bàn giao

Trình bày đầu ra đã sinh. Hỏi xem có cần điều chỉnh không.
```

**Cấu trúc thư mục:**

```
rfc-writer/
├── SKILL.md
├── assets/
│   └── template.md         # Khung RFC với các placeholder
└── references/
    └── style-guide.md      # Định dạng, thứ tự mục, đặt tên
```

**Biến thể:** Một số generator bỏ qua hướng dẫn phong cách và đặt mọi quy tắc trực tiếp trong template. Số khác bao gồm nhiều template trong `assets/` cho các loại tài liệu khác nhau.

---

### Reviewer

Chấm điểm hoặc kiểm tra công việc theo một checklist đã định nghĩa. Agent đọc đích, áp dụng từng tiêu chí, và sinh một báo cáo có cấu trúc với mức độ nghiêm trọng và điểm đạt/không đạt.

**SKILL.md ví dụ:**

```markdown
---
name: pr-review
description: >-
  Review pull request theo checklist chất lượng của nhóm. Dùng khi
  người dùng nói "review this PR", "check this code", hoặc "audit quality".
pattern: reviewer
category: quality
---

# PR Review

## Các bước

### Bước 1: Nạp checklist

Đọc `references/review-checklist.md` để có danh sách đầy đủ các tiêu chí review.

### Bước 2: Hiểu

Đọc mã/tài liệu đang review. Xác định mục đích và phạm vi của nó.

### Bước 3: Áp dụng quy tắc

Đánh giá từng mục checklist. Phân loại phát hiện theo mức độ nghiêm trọng:
- **Critical**: Phải sửa trước khi tiếp tục
- **Warning**: Nên sửa, có thể gây vấn đề về sau
- **Info**: Gợi ý cải thiện

### Bước 4: Báo cáo

Sinh báo cáo review với:
1. Tóm tắt (đạt/không đạt + kết luận một dòng)
2. Phát hiện (mức độ nghiêm trọng, vị trí, mô tả)
3. Điểm (phần trăm mục checklist đạt)
4. 3 sửa chữa khuyến nghị hàng đầu
```

**Cấu trúc thư mục:**

```
pr-review/
├── SKILL.md
└── references/
    └── review-checklist.md  # Tiêu chí kèm trọng số mức độ nghiêm trọng
```

**Biến thể:** Một số skill reviewer bao gồm `references/examples.md` cho thấy mã tốt so với mã xấu cho từng quy tắc. Số khác thêm `references/scoring-rubric.md` cho chấm điểm có trọng số.

---

### Inversion

Đảo ngược tương tác thông thường: thay vì người dùng bảo agent làm gì, agent phỏng vấn người dùng để thu thập yêu cầu trước khi hành động. Điều này ngăn vấn đề "làm trước, hỏi sau".

**SKILL.md ví dụ:**

```markdown
---
name: project-planner
description: >-
  Lập kế hoạch dự án mới bằng cách phỏng vấn người dùng về mục tiêu, ràng buộc,
  và tiêu chí thành công. Dùng khi người dùng nói "plan a project", "new feature
  spec", hoặc "help me think through this".
pattern: inversion
category: automation
---

# Project Planner

**KHÔNG bắt đầu xây dựng cho tới khi mọi giai đoạn hoàn tất.**

## Giai đoạn 1: Khám phá

Hỏi người dùng các câu hỏi này trước khi tiếp tục:
- Mục tiêu là gì?
- Đối tượng là ai?
- Thành công trông như thế nào?

## Giai đoạn 2: Ràng buộc

Hỏi người dùng về các ràng buộc:
- Giới hạn kỹ thuật là gì?
- Tiến độ thế nào?
- Có mẫu nào hiện hữu cần tuân theo không?

## Giai đoạn 3: Tổng hợp

Dựa trên câu trả lời, nạp `assets/template.md` và sinh một kế hoạch.
Trình bày kế hoạch để phê duyệt trước khi thực thi.
```

**Cấu trúc thư mục:**

```
project-planner/
├── SKILL.md
└── assets/
    └── template.md          # Khung tài liệu kế hoạch
```

**Biến thể:** Một số skill inversion có danh sách câu hỏi cố định trong `references/interview-questions.md` thay vì viết trực tiếp. Số khác thêm Giai đoạn 0 đọc ngữ cảnh dự án hiện hữu trước khi hỏi.

---

### Pipeline

Điều phối một quy trình nhiều bước mà mỗi giai đoạn có một cổng xác thực. Agent phải qua từng điểm kiểm tra trước khi tiếp tục, điều này ngăn thất bại dây chuyền trong các thao tác phức tạp.

**SKILL.md ví dụ:**

```markdown
---
name: deploy-staging
description: >-
  Triển khai lên staging với kiểm tra trước khi chạy và kế hoạch khôi phục. Dùng khi
  người dùng nói "deploy to staging", "push to staging", hoặc "staging release".
pattern: pipeline
category: cicd
---

# Deploy Staging

## Các bước

### Bước 1: Chuẩn bị

Thu thập đầu vào và xác thực điều kiện tiên quyết:
- Xác nhận nhánh sạch (`git status`)
- Chạy kiểm thử (`make test`)
- Kiểm tra trạng thái CI

### Bước 2: Kiểm tra cổng

Trình bày kế hoạch cho người dùng.

**KHÔNG tiếp tục cho tới khi người dùng xác nhận.**

### Bước 3: Thực thi

Chạy pipeline triển khai. Sau mỗi giai đoạn, xác thực đầu ra trước khi tiếp tục:
1. Build: `make build`
2. Push: `make push-staging`
3. Kiểm tra sức khỏe: `curl -sf https://staging.example.com/health`

### Bước 4: Kiểm tra chất lượng

Review kết quả theo `references/quality-checklist.md`.
Báo cáo trạng thái đạt/không đạt cho từng tiêu chí.
```

**Cấu trúc thư mục:**

```
deploy-staging/
├── SKILL.md
├── references/
│   └── quality-checklist.md  # Tiêu chí xác thực sau triển khai
├── assets/
│   └── rollback-plan.md      # Các bước hoàn tác nếu có gì thất bại
└── scripts/
    └── healthcheck.sh        # Xác thực sức khỏe tự động
```

**Biến thể:** Một số pipeline bao gồm thư mục `scripts/` với tự động hóa mà agent thực thi. Số khác nhúng chỉ thị khôi phục trực tiếp vào nội dung SKILL.md.

---

## Các mẫu kết hợp được

Những mẫu này là khối xây dựng, không phải khuôn cứng. Kết hợp chúng cho khớp nhu cầu thực tế của bạn:

- **Pipeline + Reviewer:** Một pipeline triển khai kết thúc bằng bước review chất lượng, chấm điểm bản triển khai theo checklist trước khi đánh dấu hoàn tất.
- **Inversion + Generator:** Một skill RFC đầu tiên phỏng vấn người dùng về mục tiêu và ràng buộc (Inversion), rồi điền template bằng thông tin đã thu thập (Generator).
- **Tool Wrapper + Reviewer:** Một skill thư viện vừa dạy quy ước (Tool Wrapper) vừa có thể kiểm tra mã hiện hữu về tuân thủ (Reviewer).

Bắt đầu với một mẫu duy nhất, rồi xếp chồng thêm mẫu khi phạm vi skill của bạn lớn lên.

---

## Xem thêm

- [Thiết kế skill](./skill-design.md) — Nguyên tắc thiết kế (tính xác định, tiết lộ dần, khớp độ phức tạp)
- [Tạo skill](/docs/how-to/daily-tasks/creating-skills) — Hướng dẫn tạo từng bước
- [Định dạng skill](/docs/understand/skill-format) — Cấu trúc và metadata của SKILL.md
