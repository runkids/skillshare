---
sidebar_position: 9
description: So sánh tính năng giữa npx skills v1.10.0 của Vercel và skillshare, kèm hướng dẫn chọn công cụ và chuyển sang skillshare.
---

# So sánh các cách quản lý skill

Cả **`npx skills` của Vercel** và **Skillshare** đều quản lý skill trên nhiều công cụ AI. Khác biệt không nằm ở "một bên cài đặt, một bên sync". Hãy chọn theo thứ bạn cần quản lý: skill, hay một môi trường làm việc AI rộng hơn.

Bài so sánh này dùng **skills v1.10.0** đã phát hành, dựa trên [metadata của package](https://registry.npmjs.org/skills/1.10.0) và [tài liệu CLI chính thức](https://github.com/vercel-labs/skills/blob/45961128e9e3ef2e3e7d4214bef9d4a1a3949bd6/docs/commands.md). Đây là so sánh theo một phiên bản cụ thể, không phải nhận định về mọi trình cài đặt.

## Tổng quan kiến trúc

### npx skills: Khám phá và quản lý skill

[skills.sh](https://skills.sh) là điểm vào để khám phá skill. CLI hỗ trợ nhiều agent, cài đặt theo dự án và toàn cục, symlink tới một bản chuẩn hoặc các bản sao độc lập, kiểm tra cập nhật và cập nhật. Việc chọn agent và xác nhận có thể truyền qua flag; prompt tương tác không bắt buộc.

Nó cũng ghi lại các skill đã cài trong lock file. Lệnh `install` và `sync` của nó restore dự án từ lock và sync skill từ các dependency npm, nên mô tả nó là không trạng thái (stateless) hay chỉ biết cài đặt là không chính xác.

### Skillshare: Một môi trường được quản lý xuyên công cụ

Skillshare tách riêng tài nguyên source và cấu hình target, rồi sync chúng tới các công cụ của bạn. Ngoài skill, nó quản lý định nghĩa agent, rules và các extras khác, cài đặt MCP connection, và hook gốc (native hook) cho các client được hỗ trợ. Dashboard Web cục bộ cung cấp giao diện quản lý trực quan.

Điểm phân biệt hữu ích là quản lý các tài nguyên này cùng nhau xuyên công cụ, máy và quy trình làm việc nhóm — không phải quyền sở hữu độc quyền đối với symlink hay cài đặt đa agent. Định dạng tài nguyên và khả năng của từng client vẫn khác nhau; không phải tài nguyên nào cũng chạy được trong mọi công cụ.

## So sánh tính năng

| Khả năng | npx skills v1.10.0 | Skillshare |
|------------|-------------------|------------|
| **Khám phá** | skills.sh và `skills find` | Tìm kiếm bằng CLI và dashboard Web cục bộ |
| **Nhiều agent và phạm vi** | Nhiều agent; cài đặt theo dự án và toàn cục | Các target đã cấu hình; chế độ dự án và toàn cục |
| **File skill dùng chung** | Symlink tới một bản chuẩn; tùy chọn copy | Thư mục source với chế độ merge, copy hoặc symlink thư mục |
| **Cập nhật** | `skills check` (thoát với mã 1 khi có cập nhật hoặc thay đổi cục bộ) và `skills update`; `update --discover` cài skill mới từ tracked Git sources | `skillshare check` (thêm `--exit-code` để thoát với mã 1 khi có thứ chưa cập nhật; liệt kê skill mới thêm vào repo source) và `skillshare update`; `update --discover` cài các skill mới đó |
| **Audit bảo mật** | Audit bảo mật trên skills.sh cho skill từ repo GitHub công khai; `update` hỏi trong terminal và cài kèm cảnh báo khi có `-y` hoặc không có terminal; `--bypass-audit` bỏ qua kiểm tra | [Audit engine](/docs/understand/audit-engine) cục bộ quét file skill khi cài đặt và cập nhật, kể cả repo riêng; hỏi trong terminal (`install --track` thì chặn thay vì hỏi) và chặn khi không có terminal; `--skip-audit` bỏ qua |
| **Restore dự án** | `skills install` không kèm source sẽ restore các source được hỗ trợ từ `skills-lock.json` | Cấu hình skill khai báo và tài nguyên source (xem [manifest](/docs/understand/declarative-manifest)); `install -p` restore skill từ xa tại đúng commit trong `.skillshare/skills.lock.json` |
| **Kiểm tra lock trong CI** | `--frozen-lockfile` báo lỗi thay vì thay đổi `skills-lock.json`; là mặc định trong CI | `install -p --frozen` báo lỗi thay vì thay đổi lock; phải bật thủ công |
| **Sync dự án npm** | `skills sync` đọc các dependency đã cài và khai báo skill trong `package.json` | Sync từ source tới target; không phải cùng quy trình dependency npm |
| **Quy trình xuyên máy** | Restore lock của dự án và sync npm có thể giúp dựng lại skill của dự án | `push` / `pull` dựa trên Git, theo phạm vi `git_root` |
| **Ngoài skill** | Tài liệu CLI được trích dẫn tập trung vào skill | Định nghĩa agent, extras như rules, cài đặt MCP, và hook cho các client được hỗ trợ |
| **Quản lý và khôi phục cục bộ** | Tài liệu CLI được trích dẫn không ghi nhận dashboard cục bộ hay lệnh backup target | `skillshare ui`, backup và restore target, cùng khôi phục file được quản lý |
| **Runtime** | Node.js và npm/npx | Binary Go; cần Git cho các thao tác dựa trên Git |

### `install` và `sync` bao gồm những gì

- **`skills install`** không kèm source (`experimental_install` trước 1.9, vẫn là alias) restore các mục lock được hỗ trợ vào `.agents/skills/` và liên kết chúng vào thư mục agent (copy đối với skill ghi ở copy mode): các agent truyền bằng `--agent`, nếu không thì các agent chọn lần trước, nếu không nữa thì các agent nó phát hiện được. Nó không cài dependency npm. Skill đã cài mà file khớp hash nội dung trong lock sẽ không tải lại, chỉ bổ sung liên kết agent còn thiếu; skill có file khác biệt sẽ được restore từ source của chúng, và `--force` cài lại mọi skill. Chế độ frozen-lock kiểm tra hash nội dung và là mặc định trong CI.
- **`skills sync`** (`experimental_sync` trước 1.9, vẫn là alias) liên kết các skill đi kèm dependency npm đã cài và phân giải khai báo skill trong `package.json`. Nó theo dõi các skill này trong `skills-lock.json`, gỡ skill không còn được cung cấp, và giữ nguyên skill thêm riêng. Các bản copy cần sync lại sau khi dependency cập nhật.

Đây là những khả năng sync và restore thật sự, nhưng chúng không phải backup của toàn bộ cấu hình công cụ AI.

## Chọn công cụ phù hợp

**Ở lại với npx skills** nếu bạn chủ yếu muốn khám phá, cài đặt và cập nhật skill công khai hoặc riêng — kể cả trên nhiều agent. Nó cũng phù hợp khi bạn muốn skill đi theo dependency npm của dự án.

**Chọn Skillshare** khi vấn đề vượt ra ngoài việc cài skill: "Tôi dùng Claude Code và Codex, và tôi muốn mang các skill, rules, cài đặt MCP và hook được hỗ trợ của mình sang máy khác." Cấu hình source/target, quy trình Git, dashboard cục bộ và công cụ khôi phục của nó giải quyết công việc quản lý rộng hơn đó.

Tính di động vẫn cần thiết lập: chọn phạm vi Git, cấu hình các target ở máy đến, và cấp thông tin xác thực cùng dependency bên ngoài riêng. `push` mặc định đẩy source skill; nó không tự động xuất bản mọi cấu hình hay backup toàn bộ máy. Xem [phạm vi Git root](/docs/reference/commands/push#git-root-scope) và [sync](/docs/reference/commands/sync).

## Chuyển sang Skillshare

Bạn không cần thay thế ngay một trình cài đặt đang chạy tốt. Chỉ chuyển các tài nguyên bạn muốn Skillshare sở hữu, và tránh để cả hai công cụ cùng cập nhật hoặc gỡ cùng một skill được quản lý.

Việc chuyển đổi hiện không phải là nhập lock không mất mát: skill đã collect là bản sao cục bộ, không còn theo dõi repo gốc. Hãy cài lại từ source đã ghi nếu bạn cần Skillshare cập nhật về sau. Backup và xem trước trước khi bàn giao quyền sở hữu; làm theo [hướng dẫn chuyển đổi từ npx skills](/docs/how-to/advanced/migration#from-npx-skills) thay vì coi việc collect đơn thuần là một lần chuyển đổi hoàn chỉnh.

## Xem thêm

- [Chuyển đổi](/docs/how-to/advanced/migration)
- [Khái niệm cốt lõi](/docs/understand)
- [Backup](/docs/reference/commands/backup)
