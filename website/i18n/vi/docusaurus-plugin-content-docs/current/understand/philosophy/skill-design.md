---
sidebar_position: 3
description: Nguyên tắc viết skill đáng tin cậy, từ việc đặt skill trên phổ thụ động-tới-sinh, tính xác định trước tiên, mẫu CLI wrapper, tiết lộ dần và khớp độ phức tạp với rủi ro.
---

# Thiết kế skill

Cách viết skill hoạt động đáng tin cậy — chọn đúng mức độ phức tạp, tối đa hóa tính xác định, và dùng tiết lộ dần (progressive disclosure).

:::tip Khi nào điều này quan trọng?
Nếu skill của bạn hoạt động không nhất quán, nếu mô hình rẻ thất bại với skill của bạn, hoặc nếu bạn đang xây skill cho một nhóm — hướng dẫn này giúp bạn viết skill **đáng tin cậy, an toàn và hiệu quả**.
:::

## Phổ skill

Không phải mọi skill đều như nhau. Hiểu skill của bạn nằm ở đâu trên phổ độ phức tạp giúp bạn đưa ra lựa chọn thiết kế đúng:

| Mức | Phong cách | Tính xác định | Chi phí mô hình | Tốt nhất cho |
|-------|-------|-------------|------------|----------|
| **Passive** | Chỉ ngữ cảnh | Không áp dụng | Thấp nhất | Kiến thức nền, tiêu chuẩn viết mã |
| **Instructional** | Quy tắc + hướng dẫn | Trung bình | Thấp | Review mã, hướng dẫn phong cách |
| **CLI Wrapper** | Gọi một binary đã biên dịch | **Cao** | **Thấp** | Tự động hóa, tích hợp, xử lý dữ liệu |
| **Workflow** | Nhiều bước với xác thực | Trung bình | Trung bình | Pipeline triển khai, migration |
| **Generative** | Yêu cầu agent viết mã | Thấp | Cao | Dựng khung, sinh mã |

**Nhận thức cốt lõi: hãy dịch sang trái trên phổ này bất cứ khi nào có thể.** Skill đơn giản hơn thì đáng tin cậy hơn, rẻ hơn khi thực thi, và hoạt động trên nhiều mô hình hơn.

---

## Nguyên tắc 1: Tính xác định trước tiên

Phẩm chất quan trọng nhất của một skill được thiết kế tốt là **tính xác định** — cùng đầu vào nên sinh cùng đầu ra mỗi lần.

### Vì sao tính xác định quan trọng

- **Mô hình rẻ chạy được skill xác định.** Một skill nói "chạy `eslint --fix`" hoạt động trên mọi mô hình. Một skill nói "phân tích mã và gợi ý cải thiện" đòi hỏi suy luận đắt đỏ.
- **Skill xác định không hỏng.** Lệnh CLI hoặc thành công hoặc thất bại với lỗi rõ ràng. Chỉ thị mơ hồ thất bại lặng lẽ hoặc sinh kết quả không nhất quán.
- **Nhóm cần tính dự đoán được.** Nếu một skill sinh kết quả khác nhau cho các thành viên khác nhau, nó tạo ra sự khó hiểu.

### Cách tăng tính xác định

**Ưu tiên lệnh hơn mô tả:**

```markdown
# ✅ Xác định — mọi mô hình đều chạy được
Chạy trình định dạng:
`prettier --write "src/**/*.{ts,tsx}"`

# ❌ Không xác định — mô hình phải suy luận về quy tắc định dạng
Định dạng mã theo quy ước phong cách của dự án.
Đảm bảo thụt lề nhất quán, dấu phẩy cuối, và thứ tự import.
```

**Ưu tiên script hơn chỉ thị:**

```markdown
# ✅ Xác định — thực thi một script
Chạy `./scripts/deploy.sh staging` để triển khai.

# ❌ Không xác định — mô hình phải dựng lại luồng triển khai
Triển khai lên staging:
1. Build dự án
2. Chạy kiểm thử
3. Push lên nhánh staging
4. Chờ CI
5. Xác thực bản triển khai
```

**Ưu tiên giá trị tường minh hơn phán đoán:**

```markdown
# ✅ Xác định
Chặn mọi file lớn hơn 100KB.

# ❌ Không xác định
Chặn các file quá lớn.
```

---

## Nguyên tắc 2: Mẫu CLI Wrapper

Kỹ thuật mạnh nhất cho skill đáng tin cậy: **bọc logic trong một binary CLI đã biên dịch, rồi để skill gọi nó.**

### Mẫu

```
my-tool/                  # Binary đã biên dịch (Go, Rust, Swift, Bun)
├── main.go
└── ...

my-skill/                 # Skill chỉ gọi binary
└── SKILL.md
```

```markdown title="SKILL.md"
---
name: my-tool
description: Xử lý file dữ liệu bằng CLI my-tool
---

# My Tool

Dùng CLI `my-tool` cho các tác vụ xử lý dữ liệu.

## Lệnh

- `my-tool convert <input> <output>` — Chuyển đổi giữa các định dạng
- `my-tool validate <file>` — Kiểm tra tính toàn vẹn của file
- `my-tool analyze <file> --json` — Xuất phân tích dưới dạng JSON
```

### Vì sao cách này hiệu quả

1. **Không phụ thuộc runtime.** Binary Go hoặc Rust không có `node_modules`, không `pip install`, không xung đột phiên bản.
2. **Hành vi của binary cố định.** Cùng phiên bản binary sinh cùng kết quả trên mọi máy.
3. **Bảo mật.** Không rủi ro chuỗi cung ứng từ dependency bắc cầu. Binary tự chứa.
4. **Hoạt động với mô hình rẻ.** Ngay cả mô hình nhỏ nhất cũng thực thi được `my-tool convert a.csv b.json`.

### Ví dụ thực tế

[Peter Steinberger](https://github.com/steipete) (người sáng lập PSPDFKit) xây CLI đã biên dịch cho mọi thứ agent AI của ông cần:

| CLI | Ngôn ngữ | Mục đích |
|-----|----------|---------|
| `gogcli` | Go | Google Suite (Gmail, Calendar, Drive) |
| `peekaboo` | Swift | Ảnh chụp màn hình macOS cho thị giác AI |
| `imsg` | Swift | Gửi/nhận iMessage |
| `mcporter` | Bun | Chuyển máy chủ MCP thành binary CLI |

Cách tiếp cận của ông: **SKILL.md là chỉ thị một dòng, binary làm mọi việc.**

> "Agent thực sự, thực sự giỏi gọi CLI — thực ra giỏi hơn nhiều so với gọi MCP. Bạn không phải làm rối ngữ cảnh của mình và bạn có thể dùng mọi tính năng theo nhu cầu."
> — [Peekaboo 2.0](https://steipete.me/posts/2025/peekaboo-2-freeing-the-cli-from-its-mcp-shackles)

### Khi nào dùng mẫu này

- Bạn có logic phức tạp không nên nằm trong prompt
- Bạn cần hành vi tái lập được giữa các thành viên nhóm
- Bạn đang tích hợp với dịch vụ bên ngoài (API, cơ sở dữ liệu, đám mây)
- Bảo mật quan trọng (không có chuỗi cung ứng dependency)

### Khi nào KHÔNG dùng mẫu này

- Kiến thức hoặc quy ước đơn giản (thay vào đó dùng skill instructional)
- Logic thực sự khác nhau mỗi lần (dùng skill generative)
- Bạn không có thời gian xây CLI (bắt đầu bằng chỉ thị, tái cấu trúc sau)

---

## Nguyên tắc 3: Tiết lộ dần

Đừng đổ mọi thứ vào SKILL.md. Xếp lớp nội dung để AI chỉ nạp thứ nó cần.

### Ba lớp

```
my-skill/
├── SKILL.md           # Lớp 1: Luôn được nạp (~100 token trong description)
├── references/        # Lớp 2: Nạp theo nhu cầu
│   ├── api-guide.md
│   └── patterns.md
├── scripts/           # Lớp 3: Được thực thi, không nạp vào ngữ cảnh
│   └── validate.sh
└── examples/          # Lớp 3: Tham chiếu theo đường dẫn
    └── sample.json
```

**Lớp 1 — Metadata** (luôn trong ngữ cảnh):
`name` + `description` trong frontmatter của bạn. Giữ dưới 200 ký tự. Đây là thứ AI dùng để quyết định có kích hoạt skill hay không.

**Lớp 2 — Nội dung + Tài liệu tham chiếu** (nạp khi skill kích hoạt):
Nội dung SKILL.md và mọi file được tham chiếu. Giữ SKILL.md dưới 500 dòng. Đặt tài liệu chi tiết trong `references/`.

**Lớp 3 — Script + Tài nguyên** (được thực thi hoặc tham chiếu theo đường dẫn, không bao giờ nạp):
Script chạy qua Bash, template sao chép ra đầu ra. Những thứ này không tiêu tốn token ngữ cảnh.

### Cửa sổ ngữ cảnh là tài nguyên dùng chung

Mỗi token trong skill của bạn cạnh tranh với mã của người dùng, lịch sử hội thoại, và các skill khác. Hãy tự hỏi:

> "Dòng này có đáng số token ngữ cảnh nó tốn không?"

**Trước:**
```markdown
## Bối cảnh

PDF (Portable Document Format) được Adobe phát triển năm 1993. Nó được dùng rộng rãi
để trao đổi tài liệu vì giữ nguyên định dạng trên mọi nền tảng. PDF có thể
chứa văn bản, hình ảnh, biểu mẫu và đa phương tiện. Đặc tả PDF được duy trì
bởi ISO dưới tên ISO 32000...

## Chỉ thị

Dùng pdfplumber để trích xuất văn bản từ file PDF.
```

**Sau:**
```markdown
Dùng `pdfplumber` để trích xuất văn bản:

    import pdfplumber
    with pdfplumber.open("file.pdf") as pdf:
        text = pdf.pages[0].extract_text()
```

AI đã biết PDF là gì. Chỉ thêm thứ nó không biết.

---

## Nguyên tắc 4: Khớp độ phức tạp với rủi ro

Dùng heuristic "cầu hẹp so với cánh đồng mở":

| Kịch bản | Rủi ro | Tự do | Cách tiếp cận |
|----------|------|---------|----------|
| Migration cơ sở dữ liệu | Cao | Thấp | Lệnh chính xác, bước xác thực, kế hoạch khôi phục |
| Review mã | Thấp | Cao | Hướng dẫn chung, để AI dùng phán đoán |
| Triển khai lên production | Cao | Thấp | Script với bước và kiểm tra tường minh |
| Viết tài liệu | Thấp | Cao | Hướng dẫn phong cách + ví dụ |

**Thao tác rủi ro cao cần skill tự do thấp:**

```markdown
## Migration cơ sở dữ liệu

⚠️ Làm theo các bước này CHÍNH XÁC theo thứ tự:

1. Tạo bản sao lưu: `pg_dump -Fc mydb > backup_$(date +%Y%m%d).dump`
2. Chạy migration: `psql mydb < migrations/0042_add_index.sql`
3. Xác thực: `psql mydb -c "SELECT count(*) FROM pg_indexes WHERE indexname = 'idx_users_email'"`
4. Nếu xác thực thất bại, khôi phục: `pg_restore -d mydb backup_*.dump`
```

**Thao tác rủi ro thấp có thể tự do cao:**

```markdown
## Hướng dẫn review mã

Khi review mã, hãy cân nhắc:
- Có lỗi rõ ràng hoặc trường hợp biên nào không?
- Mã có dễ đọc và cấu trúc tốt không?
- Có lo ngại về hiệu năng không?

Điều chỉnh độ sâu review theo kích thước thay đổi.
```

---

## Nguyên tắc 5: Thiết kế giao diện trước

Trước khi viết skill, định nghĩa hợp đồng của nó — thứ gì kích hoạt nó, nó làm gì, và nó sinh ra gì.

### Năm câu hỏi cần trả lời

1. **Khi nào skill này nên kích hoạt?** Viết trường `description` như thể dạy một thành viên nhóm mới khi nào dùng công cụ này.
2. **Nó cần đầu vào gì?** Đối số, file, trạng thái môi trường?
3. **Thành công trông như thế nào?** Định dạng đầu ra cụ thể, file được tạo, lệnh được chạy?
4. **Nó KHÔNG nên làm gì?** Loại trừ tường minh ngăn phình phạm vi.
5. **Bạn xác thực nó đã hoạt động thế nào?** Bao gồm một bước xác thực.

### Template

```markdown
---
name: {name}
description: {what it does}. Use when {trigger condition}.
---

# {Name}

{Một câu: thứ này làm gì.}

## Khi nào dùng

{Điều kiện kích hoạt cụ thể — hãy chính xác}

## Chỉ thị

{Các bước — có thứ tự, cụ thể, xác thực được}

## Xác thực

{Cách xác nhận nó đã hoạt động}

## Khi nào KHÔNG dùng

{Loại trừ tường minh}
```

---

## Mẫu phản thiết kế (Anti-Patterns)

Những lỗi phổ biến khiến skill không đáng tin cậy:

### 1. Bồn rửa nhà bếp

```markdown
# ❌ Quá nhiều trách nhiệm
Skill này xử lý review mã, kiểm thử, triển khai,
cập nhật tài liệu, và sinh changelog.
```

**Cách sửa:** Một skill = một mục đích. Tách thành các skill riêng.

### 2. Chỉ thị mơ hồ

```markdown
# ❌ Agent phải đoán "đúng cách" nghĩa là gì
Đảm bảo mã được định dạng đúng cách và tuân theo thực hành tốt nhất.
```

**Cách sửa:** Nêu tên công cụ và quy tắc cụ thể.

```markdown
# ✅ Cụ thể và hành động được
Chạy `prettier --write .` để định dạng. Chạy `eslint --fix .` để lint.
```

### 3. Giải thích thứ AI đã biết

```markdown
# ❌ Lãng phí token ngữ cảnh
React là một thư viện JavaScript để xây giao diện người dùng.
Component là mảnh UI tái sử dụng được. Props được truyền từ
component cha xuống component con...
```

**Cách sửa:** Chỉ thêm thứ AI không biết — quy ước cụ thể của dự án bạn, API nội bộ, quy tắc lĩnh vực.

### 4. Quá nhiều lựa chọn

```markdown
# ❌ Tê liệt vì lựa chọn
Bạn có thể dùng pdfplumber, PyMuPDF, pdfminer, tabula-py, hoặc camelot
tùy trường hợp sử dụng...
```

**Cách sửa:** Đưa một mặc định, chỉ nhắc lựa chọn thay thế khi cần.

```markdown
# ✅ Mặc định rõ ràng
Dùng `pdfplumber` để trích xuất văn bản. Với PDF đã quét, dự phòng bằng `pytesseract`.
```

### 5. Không có bước xác thực

```markdown
# ❌ Không có cách xác nhận thành công
Triển khai ứng dụng lên staging.
```

**Cách sửa:** Luôn bao gồm cách xác thực.

```markdown
# ✅ Xác thực được
Triển khai lên staging:
1. Chạy `make deploy-staging`
2. Xác thực: `curl -s https://staging.example.com/health | jq .status`
   Kỳ vọng: `"ok"`
```

### 6. Đường dẫn viết cứng

```markdown
# ❌ Hỏng trên máy khác
Sửa file tại /Users/john/projects/my-app/src/config.ts
```

**Cách sửa:** Dùng đường dẫn tương đối hoặc biến môi trường.

---

## Kiểm thử skill của bạn

### Kiểm thử xuyên mô hình

Kiểm thử trên nhiều tầng mô hình:
- **Mô hình rẻ** (ví dụ Haiku): Nó có tuân theo chỉ thị được không? Nếu không, hãy đơn giản hóa.
- **Mô hình tầm trung** (ví dụ Sonnet): Nó có sinh kết quả nhất quán không?
- **Mô hình hàng đầu** (ví dụ Opus): Nó có tôn trọng ranh giới không, hay nó "cải thiện" vượt phạm vi?

### Bài kiểm tra đơn giản

> Nếu một mô hình rẻ không thực thi skill của bạn một cách đáng tin cậy, skill đó quá phức tạp.

Đây là tín hiệu mạnh nhất cho thấy bạn cần:
- Trích xuất logic vào script hoặc binary CLI
- Giảm mơ hồ trong chỉ thị
- Thêm lệnh tường minh thay vì mô tả

### Vòng lặp cải tiến

```
Viết skill → Sync → Kiểm thử trong AI CLI → Quan sát hành vi → Sửa → Lặp lại
```

Dùng `skillshare sync` để triển khai thay đổi, rồi kiểm thử trong AI CLI của bạn. Hãy để ý:
- AI có kích hoạt skill đúng lúc không?
- Nó có làm theo các bước theo thứ tự không?
- Nó có bỏ qua hoặc ứng biến các bước không?
- Bước xác thực có bắt được thất bại không?

---

## Tóm tắt

| Nguyên tắc | Một dòng |
|-----------|-----------|
| **Tính xác định trước tiên** | Lệnh hơn mô tả, script hơn chỉ thị |
| **Mẫu CLI Wrapper** | Logic phức tạp → binary đã biên dịch, skill → lớp bọc mỏng |
| **Tiết lộ dần** | Xếp lớp nội dung: metadata → nội dung → tài liệu tham chiếu → script |
| **Khớp độ phức tạp với rủi ro** | Rủi ro cao = bước chính xác; rủi ro thấp = hướng dẫn |
| **Thiết kế giao diện trước** | Định nghĩa kích hoạt, đầu vào, đầu ra, loại trừ trước khi viết |

---

## Tiếp theo: Các mẫu thiết kế

Khi đã hiểu các nguyên tắc trên, xem [Các mẫu thiết kế skill](./skill-design-patterns.md) để biết năm mẫu theo cấu trúc (Tool Wrapper, Generator, Reviewer, Inversion, Pipeline) bạn có thể dùng làm điểm khởi đầu cho skill của mình.

---

## Xem thêm

- [Tạo skill](/docs/how-to/daily-tasks/creating-skills) — Hướng dẫn tạo từng bước
- [Thực hành tốt nhất](/docs/how-to/daily-tasks/best-practices) — Đặt tên, tổ chức, kiểm soát phiên bản
- [Định dạng skill](/docs/understand/skill-format) — Cấu trúc và metadata của SKILL.md
- [Bảo mật skill của bạn](/docs/how-to/advanced/security) — Quét bảo mật và audit
