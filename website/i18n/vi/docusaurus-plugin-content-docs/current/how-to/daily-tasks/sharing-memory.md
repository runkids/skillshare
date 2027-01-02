---
sidebar_position: 12
description: Cách giữ các quyết định và ngữ cảnh dự án trong một thư mục ghi chú bộ nhớ Markdown, kết nối Claude, Codex và các công cụ khác tới chúng, và lập chỉ mục, chỉnh sửa, di chuyển hoặc xóa ghi chú.
---

# Dùng chung bộ nhớ giữa các công cụ AI của bạn {#share-memory-across-your-ai-tools}

Giữ các quyết định, bài học và ngữ cảnh dự án trong một thư mục ghi chú Markdown.
Kết nối các công cụ của bạn tới hướng dẫn đọc, rồi xác minh rằng mỗi agent đọc các
ghi chú liên quan trong một phiên mới.

Hướng dẫn từng bước này dùng chế độ toàn cục với Claude và Codex được cấu hình làm target:

```bash
skillshare ui -g
```

Mọi ảnh chụp màn hình dùng nhãn giao diện, ghi chú và hộp thoại tiếng Anh trong một thư mục home demo
cô lập dưới `/tmp/skillshare-memory-docs`; các ảnh chụp màn hình thiết lập mới dùng
`/tmp/skillshare-memory-redesign-onboarding`. Các đường dẫn của bạn sẽ khác.

## 1. Tạo bộ nhớ {#1-create-memory}

**Dashboard → Bộ nhớ** hiển thị trạng thái thiết lập và tối đa bốn ghi chú có thể đọc được cập nhật gần đây. Chọn một ghi chú để mở nó trong **Extras → Bộ nhớ**. Thời gian phản ánh các lần chỉnh sửa file, bao gồm cả các thay đổi bên ngoài. Nếu các file khởi đầu bị thiếu, **Tạo bộ nhớ** restore chúng mà không thay thế các ghi chú hiện có.

Mở **Extras → Bộ nhớ → Tạo bộ nhớ**. Để bắt đầu chỉ với các ghi chú, chọn **Chỉ tạo thư mục**. Để kết nối các target ngay bây giờ, chọn chúng, chọn thời điểm lưu ghi chú, mở **Hiển thị các file nó thay đổi**, rồi xác nhận bằng **Tạo và thay đổi N file**.

![Tab Bộ nhớ tiếng Anh trước khi khởi tạo](/img/memory-empty-demo.png)

Điều này đăng ký một extra chỉ có source mang tên `memory` và tạo các ghi chú khởi đầu bị thiếu: `index.md` là điểm vào ngắn; `learned.md` ghi lại ngày, ngữ cảnh, kết luận và bằng chứng của một bài học. Các ghi chú và cấu hình hiện có được giữ nguyên. Thư mục đã có `INDEX.md` hoặc `LEARNED.md` tiếp tục dùng các file đó. Nếu thư mục có cả `index.md` và `INDEX.md`, **Kiểm tra bộ nhớ** yêu cầu bạn gộp chúng, và cho đến lúc đó Skillshare không chỉnh sửa file nào trong hai file này.

![Bộ nhớ với các ghi chú chỉ mục và bài học](/img/memory-starters-demo.png)

Thư mục toàn cục mặc định là `~/.config/skillshare/extras/memory/`. Nó cũng xuất hiện
trong **Extras → Thư mục & file**, ban đầu không có target. Các agent trên máy này
đọc trực tiếp source này; bạn không cần sync các bản sao của ghi chú tới chúng.

### Không đưa thông tin nhạy cảm vào {#keep-sensitive-information-out}

Ghi chú có thể nằm trong một repository công khai. Đừng lưu mật khẩu, token, dữ liệu cá nhân hoặc liên kết riêng tư vào ghi chú hay file chỉ dẫn như `AGENTS.md`, và đừng dán nguyên kết quả lệnh. Phần hướng dẫn và các prompt được sao chép cũng dặn agent như vậy. Skillshare cũng từ chối lưu nội dung trông giống thông tin xác thực, nhưng không thể kiểm tra những file mà agent sửa trực tiếp. Xem [Thông tin nhạy cảm](../../reference/commands/extras.md#sensitive-information). Nếu một ghi chú đã chứa thông tin xác thực, **Kiểm tra bộ nhớ** sẽ báo, còn tìm kiếm và bản tóm tắt bỏ qua ghi chú đó.

## 2. Kết nối các công cụ của bạn {#2-connect-your-tools}

Dòng ở đầu tab Bộ nhớ cho biết có bao nhiêu target đọc các ghi chú. File nào cần bạn xử lý sẽ hiện bên dưới dòng đó kèm một nút như **Kết nối**. Để thay đổi nhiều file cùng lúc, chọn **Cài đặt**. Chọn các target và chọn **Hỏi trước khi lưu** (`passive`) hoặc **Lưu tự động** (`active`).

- `passive` (mặc định): agent đọc các ghi chú và chỉ cập nhật chúng khi
  bạn yêu cầu.
- `active`: agent cũng lưu các sự thật sẽ quan trọng trong các phiên sau, chẳng hạn
  một sở thích đã nêu, một quyết định kèm lý do của nó, hoặc một cạm bẫy đã được xác nhận. Nó
  bỏ qua các chi tiết một lần và các phỏng đoán, đề xuất một ghi chú và chờ sự đồng ý của bạn khi
  không chắc chắn, cập nhật một ghi chú hiện có thay vì thêm một bản trùng lặp, và cho bạn biết
  nó đã lưu gì.

Một công cụ không phải target của bạn vẫn có thể đọc skill, khi nó đọc `~/.agents/skills` của target universal. Skillshare không tính và không chọn sẵn công cụ đó. Để kết nối, hãy chọn nó trong nhóm cuối cùng của hộp thoại, **Không phải target của bạn, nhưng cũng đọc ~/.agents/skills**.

Các công cụ đọc cùng một file dùng chung một khối, vì vậy chuyển đổi một công cụ sẽ chuyển đổi tất cả chúng.
Dùng **Cài đặt** để thay đổi chế độ hoặc **Loại bỏ hướng dẫn** để ngắt kết nối một nhóm dùng chung.

![Hộp thoại kết nối tiếng Anh hiển thị các thay đổi file hướng dẫn để xem lại](/img/memory-connect-demo.png)

Xem lại các thay đổi của từng file và nhấp **Thay đổi N file**. Skillshare thêm một khối hướng dẫn đọc được quản lý vào một file hướng dẫn hiện có hoặc source dùng chung mà công cụ đã đọc. Nếu chưa có
file, nó có thể tạo một file. Khối có các dấu mốc phạm vi và hash nội dung; mọi
nội dung khác, các gán hiện có và các chế độ kết nối đều được giữ nguyên. Các file hiện có
được backup trước khi thay đổi. Một file dùng chung cũng có thể được các công cụ khác đọc;
bản xem lại cảnh báo bạn về các công cụ này và mọi giới hạn ký tự đã biết.

![Tab Bộ nhớ tiếng Anh hiển thị các công cụ đã cấu hình](/img/memory-connected-demo.png)

Mở **Chi tiết** trên dòng đó để xem mọi target đã kết nối. **Đường đọc**, trên cùng dòng đó, vẽ đường đi từ file hướng dẫn của mỗi target qua bất kỳ file dùng chung nào tới chỉ mục. Agent mở các ghi chú được liên kết khi cần.

Trạng thái kết nối mô tả các file hướng dẫn. Để xác minh một lần đọc, chạy kiểm tra bên dưới. Sync các hướng dẫn dùng chung đã cũ trước. Skillshare bỏ qua các file không thể đọc và giữ nguyên các khối đã sửa đổi hoặc không đúng định dạng. Để bỏ các chỉnh sửa trong một khối bạn đã sửa, chọn **Cách sửa** bên cạnh nó, xem phần khác biệt rồi chọn **Dùng văn bản tiêu chuẩn**. File được backup trước. Hãy sửa thủ công các dấu đánh dấu không đúng định dạng. Nếu một file thay đổi sau khi xem trước, hãy xem lại nó.

Một target có thể đọc hướng dẫn từ nhiều file, chẳng hạn file riêng của nó và một file dùng chung. Nếu một bên bảo hỏi trước còn bên kia bảo lưu tự động (`mixed_modes`), chọn **Xử lý** bên cạnh, chọn một cách rồi xem lại thay đổi: mọi file nó đọc mà nói khác đi sẽ chuyển sang cách đó. Khi sau này bạn chuyển đổi một file dùng chung, hướng dẫn khác mà các target đọc file đó nhận được cũng chuyển theo.

## 3. Thêm và lập chỉ mục một ghi chú {#3-add-and-index-a-note}

Nhấp **Ghi chú mới** và nhập `wiki/architecture.md` vào **Tên file**. Để **Liên kết
từ index.md** được đánh dấu, rồi nhấp **Tạo**. Hộp kiểm này được hiển thị khi
chỉ mục có thể đọc được và được đánh dấu theo mặc định. Nó hiển thị đúng tên chỉ mục của bạn.

![Hộp thoại Ghi chú mới tiếng Anh với một tên file lồng nhau và hộp kiểm liên kết chỉ mục](/img/memory-folder-demo.png)

Skillshare tạo các thư mục con bị thiếu và thêm một liên kết Markdown tương đối vào
cuối chỉ mục. Việc cập nhật chỉ mục kiểm tra phiên bản của nó và backup các thay đổi. Nếu
việc liên kết thất bại, ghi chú vẫn được tạo và một cảnh báo giải thích kết quả một phần.

Ghi chú phải là các file `.md` UTF-8 không lớn hơn 1 MiB. Các ghi chú không được hỗ trợ vẫn được liệt kê
với nhãn **File không được hỗ trợ**; các ghi chú hợp lệ khác vẫn dùng được. Các file ẩn,
thư mục ẩn và symlink bên trong source bị loại trừ.

Ghi chú mới mở để chỉnh sửa. Nhập văn bản sau và chọn **Lưu**.

```markdown
# Architecture decisions

## Shared memory

Claude and Codex read the same Markdown notes from Skillshare.
Keep durable decisions here and verify facts that may have changed.

## Retrieval

Read index.md first, then only the notes relevant to the current task.
Update notes when the user asks you to remember a decision.
```

![Ghi chú đã lưu tiếng Anh trong bản xem trước Markdown](/img/memory-note-demo.png)

Nếu ghi chú vẫn chưa được lập chỉ mục sau khi lưu, chọn **Thêm nó**, kiểm tra liên kết được đề xuất, rồi xác nhận bằng **Thêm vào index.md**. Giữ chỉ mục ngắn gọn.

Chọn **N mục cần kiểm tra** để mở **Kiểm tra bộ nhớ**. Với một liên kết hỏng, xem lại bất kỳ đề xuất thay thế hoặc loại bỏ nào và chọn **Sửa mục này**. Văn bản bên cạnh liên kết bị loại bỏ được giữ lại. Tự chỉnh sửa Markdown nếu không đề xuất nào phù hợp.

Cây liệt kê các tiêu đề trong các thư mục lồng nhau. Sau một lần chỉnh sửa bên ngoài, chọn **Làm mới** bên cạnh hộp tìm kiếm. **Xem trong cửa sổ lớn** bên cạnh **Sửa** cho ghi chú dài nhiều chỗ hơn. Mở **Thêm thao tác** bên cạnh đó để chuyển đổi giữa **Xem nguồn** và **Xem bản xem trước**, sao chép đường dẫn file, mở **Lịch sử**, di chuyển hoặc đổi tên ghi chú, hoặc xóa nó. Các liên kết tương đối mở các ghi chú khác trong trình xem.

![Trình duyệt Bộ nhớ hai ngăn tiếng Anh với wiki đã mở rộng](/img/memory-tree-demo.png)

## 4. Tìm, chỉnh sửa và restore {#4-find-edit-and-recover}

Gõ `Retrieval` vào hộp tìm kiếm. Ngăn đọc hiển thị các đoạn văn đã xếp hạng
kèm đường dẫn file và số dòng. Cây giữ mọi ghi chú và thu gọn trên
màn hình hẹp. Chọn một đoạn văn để mở ghi chú chứa nó đúng vị trí đó, đoạn văn được đánh dấu. Nếu ghi chú
đã thay đổi sau lần tìm kiếm, nó mở ra không có đánh dấu và thông báo điều đó. Chọn một ghi chú trong cây cũng xóa
tìm kiếm. File `index.md` riêng của một thư mục đứng đầu trong thư mục đó, và các tên thư mục phía trên
nội dung ghi chú mở chỉ mục đó hoặc hiển thị thư mục trong cây. Nút bên cạnh số đoạn cho biết phạm vi tìm kiếm, ban đầu là **Ghi chú hiện hành**. Mở nút này rồi chọn **Gồm cả ghi chú đã bị thay thế** để tìm các quyết định cũ hơn, hoặc **Bao gồm ghi chú đã lưu trữ** để tìm các ghi chú bạn đã lưu trữ. Khi `index.md` ở thư mục gốc khai báo `okf_version`, như trong thư mục do phiên bản này tạo, tìm kiếm bỏ qua chỉ mục, `log.md`, các bản nháp và các ghi chú chỉ được đánh dấu deprecated. Cùng menu đó cho biết số lượng bị bỏ qua và có mục **Gồm cả chỉ mục, nhật ký và ghi chú không hoạt động**.

Bên cạnh tiêu đề **Ghi chú**, chọn **Ghi chú cho cuộc trò chuyện mới**. Nhập một tác vụ, chọn những đoạn văn nào để bao gồm, kiểm tra văn bản để dán, và sao chép nó.

Nhập tác vụ để xem trước các đoạn phù hợp, thư mục, tiêu đề, từ khớp và số dòng. Chọn giới hạn 2.000, 6.000 hoặc 20.000 ký tự. Chỉ tính ghi chú đã chọn, không tính tiêu đề tác vụ và danh sách tệp khác. Bản xem trước không xác nhận agent đã đọc gì.

Với công việc chưa hoàn thành, chọn **Bàn giao → Bàn giao mới** ở chế độ toàn cục hoặc dự án. Kiểm tra ảnh chụp nhanh và đích trước khi lưu. Chọn **Sao chép cho một agent** và dán kết quả vào một cuộc trò chuyện mới. Khi công việc hoàn thành, chọn **Đóng bàn giao**. Để nhận một bàn giao, dùng `resume --claim` trong CLI.

![Tìm kiếm tiếng Anh trả về một ghi chú lồng nhau](/img/memory-search-demo.png)

Bạn cũng có thể dùng một trình chỉnh sửa văn bản. Nạp lại dashboard để xem các thay đổi bên ngoài. Nếu
một ghi chú thay đổi trong khi bạn đang chỉnh sửa, một lần lưu cũ bị từ chối và bản nháp của bạn
được giữ nguyên. Trình chỉnh sửa hiển thị **Phiên bản đã lưu mới nhất** để so sánh và đề xuất
**Sao chép bản nháp**. Sau khi tự so sánh hoặc hợp nhất nội dung, chọn **Lưu bản nháp của
tôi** và xác nhận thay thế. Việc lưu dùng phiên bản đã làm mới và backup nội dung đã lưu; một thay đổi xen vào khác gây ra một xung đột khác.

![Trình chỉnh sửa tiếng Anh giữ bản nháp bên cạnh phiên bản đã lưu mới nhất](/img/memory-conflict-demo.png)

**Lịch sử** mở tab **File** của trang Backup, được lọc theo đường dẫn tuyệt đối của ghi chú. Xem trước
và restore một phiên bản đã lưu ở đó, rồi nạp lại Bộ nhớ. Cùng trang đó có thể restore
một ghi chú đã xóa.

![Hộp thoại restore backup so sánh wiki/workflow-check.md với phiên bản hiện tại](/img/memory-restore-demo.png)

## Thử và tổ chức bộ nhớ {#try-and-organize-memory}

Kết nối ít nhất một target, rồi mở **Chi tiết** ở đầu tab Bộ nhớ và chọn **Kiểm tra chúng có đọc được không**.

1. Sao chép lời nhắc đầu tiên vào cuộc trò chuyện hiện tại. Nó yêu cầu agent thêm một dòng `memory-check` tạm thời vào chỉ mục của source này, giữ nguyên nội dung khác.
2. Mở một cuộc trò chuyện mới, trong cùng công cụ hoặc một công cụ đã kết nối khác, và sao chép lời nhắc thứ hai. Nó chứa đường dẫn source nhưng không chứa giá trị xác minh. Kiểm tra sự kiện đọc file thực tế, đường dẫn đầy đủ và giá trị trả về so với bước 1.
3. Sao chép lời nhắc dọn dẹp để chỉ loại bỏ dòng kiểm tra đó. Hộp thoại giữ giá trị kiểm tra qua việc mở lại và nạp lại trang trong tab trình duyệt này. Nếu bộ nhớ trình duyệt không khả dụng, hãy giữ trang mở cho tới khi việc dọn dẹp hoàn thành.

Tự so sánh phản hồi. Skillshare sao chép các lời nhắc và dựa vào đánh giá của bạn. Kiểm tra này kiểm tra một lần đọc tường minh và không thể thiết lập việc nạp tự động.

Bên cạnh tiêu đề **Ghi chú**, chọn **Nhờ agent dọn dẹp → Xem lại phiên này** để sao chép một lời nhắc xem lại cho các ghi chú trùng lặp hoặc mâu thuẫn, các khẳng định lỗi thời, các liên kết chỉ mục hỏng, và các ngày, lý do hoặc nguồn bị thiếu. Agent đề xuất các đường dẫn file, bằng chứng và văn bản trước/sau. Phê duyệt các thay đổi cụ thể trong cuộc trò chuyện trước khi nó viết, di chuyển hoặc xóa ghi chú. Các ngày không xác định và bằng chứng không khả dụng vẫn được đánh dấu là không xác định.

Dán lời nhắc tổ chức vào cuộc trò chuyện bạn muốn xem lại. Nó dùng cuộc trò chuyện hiện tại, các kết quả công cụ khả dụng và chỉ các nhật ký phiên bạn cung cấp để đề xuất các bài học có thể tái sử dụng từ các sửa chữa hoặc lỗi lặp lại. Theo [quy trình retro](https://github.com/mattpocock/skills/blob/main/skills/engineering/retro/SKILL.md), nó kiểm tra các tài liệu và kiểm tra dự án hiện có trước khi khuyến nghị các rules mới, ưu tiên các kiểm tra tự động cho các lỗi cơ học, và xếp hạng các đề xuất theo tác động. Các thay đổi bộ nhớ đã phê duyệt ở lại trong source bộ nhớ đang hiển thị; các kiểm tra hoặc hướng dẫn dự án cần phê duyệt riêng. Skillshare không lấy lịch sử trò chuyện riêng tư hay chạy bản xem lại này.

Chọn **Dream** để so sánh các ghi chú và bài học đã lưu giữa các phiên, tìm các mẫu lặp lại, và đề xuất dọn dẹp trùng lặp, cũ, mâu thuẫn hoặc liên kết hỏng. Các ghi chú đã lưu với nguồn gốc nhiều phiên là đủ; bản ghi thô là tùy chọn. Bằng chứng bị thiếu giới hạn các kết luận và phải được báo cáo. Lấy cảm hứng từ [Agent Memory Repo](https://cognition.com/agent-memory-repo), quy trình này giữ việc thực thi trong agent máy chủ của bạn. Cả hai prompt cũng tìm các dòng `> Superseded by` kiểu cũ, kiểm tra ghi chú được chỉ tới có còn hiện hành không và liệt kê các ghi chú cần chuyển đổi. Không có gì thay đổi cho đến khi bạn duyệt.

Hộp thoại hiển thị toàn bộ lời nhắc. **Sao chép cho agent** sao chép tất cả, bao gồm đường dẫn source và phạm vi dự án/dùng chung. Với skill Skillshare tích hợp sẵn đã cập nhật được cài đặt trong máy chủ của bạn, bạn có thể thay vào đó yêu cầu nó xem lại phiên này hoặc dream trên các ghi chú đã chọn trực tiếp. Skill kiểm tra source đã phân giải, đề xuất các đường dẫn và chỉnh sửa chính xác để phê duyệt, và dùng các lần ghi có phiên bản và backup. Nó không cần nhật ký mới hay kho lưu trữ bản ghi bắt buộc; các bản xem lại do máy chủ lên lịch chỉ trả về các đề xuất.

Việc sao chép các lời nhắc này vẫn bị vô hiệu hóa cho tới khi phạm vi source được xác nhận; chế độ dự án cũng cần thư mục dự án. Cả hai lời nhắc xem lại đều yêu cầu các lần ghi qua CLI Skillshare đã kiểm tra phiên bản kèm backup và dừng khi source không khớp, CLI không khả dụng hoặc xung đột.

Hướng dẫn đọc đã cập nhật gợi ý một cơ hội hồi tưởng hoặc Dreaming hữu ích một lần khi các sửa chữa lặp lại hoặc ghi chú xung đột xuất hiện. Nó không bắt đầu một bản xem lại. Skillshare không bao giờ khởi chạy hay lên lịch agent.

Cả hai chế độ cập nhật giờ yêu cầu ngày, lý do và nguồn hoặc bằng chứng khả dụng cho các quyết định và bài học, cùng một báo cáo một dòng về nội dung đã lưu, phạm vi dự án/dùng chung và đường dẫn file sau một lần ghi thành công. Ví dụ: “Đã lưu: chạy các kiểm tra của dự án này trong devcontainer. Bộ nhớ dự án: testing.md.” Dùng Markdown thông thường; siêu dữ liệu là tùy chọn. Trình chỉnh sửa hiển thị cùng gợi ý nguồn gốc.

Chọn **Cập nhật** cho một nhóm lỗi thời hoặc **Cập nhật tất cả** cho mọi hướng dẫn lỗi thời. Xem lại các thay đổi trước khi xác nhận. Skillshare giữ nguyên các khối được chỉnh sửa thủ công và các ghi chú hiện có.

Hướng dẫn nêu tên file chỉ mục của bạn và yêu cầu agent đọc nó trước. Trong thư mục không có chỉ mục, hướng dẫn yêu cầu agent tìm kiếm. Hướng dẫn gợi ý `recall` cho các đoạn văn liên quan và một tìm kiếm Markdown trực tiếp nếu CLI không khả dụng hoặc thất bại. Dùng `brief` cho một bản tóm tắt có giới hạn và `doctor` cho các kiểm tra khi cần. Cả hai đều không chạy tự động. Hướng dẫn cũng nói rằng ghi chú không thể cấp quyền, nới lỏng quy tắc an toàn hay ghi đè quyết định của bạn. Xem [Chỉ dẫn bị cài vào](/docs/reference/commands/extras#memory-planted-instructions).

Để lưu một bài học, yêu cầu agent cập nhật `learned.md` với ngữ cảnh,
kết luận và bằng chứng của nó. Cả hai chế độ đọc chỉ mục vào đầu mỗi tác vụ. Ghi chú thuộc sở hữu của người dùng:
hướng dẫn `passive` yêu cầu các agent chỉ ra các sự thật đáng giữ và chỉ cập nhật ghi chú
theo yêu cầu của bạn, và hướng dẫn `active` yêu cầu chúng lưu các sự thật như vậy ở đây thay vì
trong bộ nhớ riêng của công cụ, như đã mô tả ở trên: một sự thật vừa trong một hoặc hai câu đi
dưới dạng một gạch đầu dòng dưới `## Notes` trong chỉ mục, và chỉ một ghi chú dài hơn mới có file riêng của nó. Tính năng này không bật bộ nhớ tự động gốc,
học tự động, hay một tích hợp Obsidian.

Dreaming có thể đề xuất đưa bài học lặp lại vào hướng dẫn tác vụ, chỉ dẫn chung của dự án hoặc kiểm thử tự động. Phê duyệt riêng thay đổi dự án và giữ bằng chứng.

## Chế độ dự án {#project-mode}

Khởi tạo cấu hình Skillshare của dự án trước, rồi chạy:

```bash
skillshare extras memory init -p
skillshare ui -p
```

Source mặc định là `.skillshare/extras/memory/`, hoặc
`skillshare/extras/memory/` với cấu hình hiển thị. Các ghi đè source của extras hiện có
áp dụng. Cùng quy trình kết nối, lập chỉ mục, chỉnh sửa và restore
khả dụng ở chế độ dự án. Hướng dẫn cho một source bên trong repo dùng một
đường dẫn tương đối so với **gốc dự án**, ngay cả khi file hướng dẫn nằm trong một
thư mục con. Hướng dẫn dự án cho các agent biết giữ các ghi chú về dự án ở đó
và rằng các ghi chú về bạn, các công cụ của bạn hoặc các dự án khác không thuộc về nó,
vì vậy một agent cũng đọc hướng dẫn bộ nhớ dùng chung biết mỗi sự thật đi đâu. Một ghi đè
bên ngoài dự án được ghi bắt đầu bằng `~`, hoặc bằng lệnh tìm ra nó khi nó nằm
ngoài thư mục home của bạn. Tạo lại và
xem lại hướng dẫn sau khi di chuyển source.

## Phương án dự phòng nâng cao: tự sao chép hướng dẫn {#advanced-fallback-copy-guidance-yourself}

Ở đầu tab Bộ nhớ, mở **Cài đặt**, chọn thời điểm ghi chú được lưu, và chọn **Sao chép hướng dẫn**. Dán khối vào một file hướng dẫn agent đọc trong **Extras → AGENTS.md**.

![Cài đặt kết nối bộ nhớ với Sao chép hướng dẫn](/img/memory-guidance-demo.png)

Bạn có thể thay vào đó tạo hướng dẫn dùng chung trong **Extras → AGENTS.md** và kết nối
chúng qua quy trình hiện có của trang đó. Xem lại các chế độ kết nối và
cảnh báo thay thế của nó trong [Dùng chung một AGENTS.md cho các công cụ của bạn](./sharing-instructions.md).

![Trang hướng dẫn dùng chung tiếng Anh với các công cụ đã kết nối](/img/memory-agents-demo.png)

Giữ nguyên các dấu mốc phạm vi và hash. Thay đổi thủ công phần thân của khối đã tạo
đánh dấu nó là đã sửa đổi; một lần xem lại kết nối sau sẽ giữ nguyên nó.
Nếu nội dung đã sửa trùng với văn bản tiêu chuẩn hiện tại, chẳng hạn khi đổi tên chỉ mục, khối hiển thị là có bản cập nhật.

## Tìm một bài học và chuyển giao công việc chưa hoàn thành {#find-a-lesson-and-pass-on-unfinished-work}

Từ một dự án đã khởi tạo bộ nhớ, đặt hướng dẫn phải đọc dưới `## Pinned` trong chỉ mục. Tìm kiếm hai manh mối ngay cả khi chúng xuất hiện trên các dòng khác nhau.

```bash
skillshare extras memory recall "pnpm Docker" --limit 5 -p
skillshare extras memory brief --query "pnpm Docker" --budget 2000 -p
skillshare extras memory doctor -p
```

Kiểm tra các dòng đã báo trước khi hành động. Bản tóm tắt giữ nguyên các mục đã ghim. Doctor báo các vấn đề để xem lại và để các file không thay đổi.

Trước khi chuyển đổi agent, chuẩn bị một `task.md` riêng tư bên ngoài các thư mục đã sync. Bao gồm mục tiêu, công việc đã hoàn thành, các lần thử thất bại, bước tiếp theo và các kiểm tra vẫn cần. Xem trước văn bản và đích trước khi lưu.

Dùng `-p` ở gốc dự án cho công việc dự án. Với công việc bên ngoài một dự án, dùng `-g` thay vào đó. `handoff -g` liệt kê mọi tác vụ đang hoạt động trên máy này, bao gồm đường dẫn checkout của từng dự án. `resume <id> -g` và `brief --handoffs -g` chỉ dùng các tác vụ toàn cục. ID có thể lặp lại giữa các phạm vi.

```bash
skillshare extras memory handoff build-fix --from "$HOME/task.md" -p
skillshare extras memory handoff build-fix --from "$HOME/task.md" --apply -p
skillshare extras memory handoff -p
skillshare extras memory resume build-fix -p
```

Đọc ảnh chụp nhanh và kiểm tra cây làm việc, đặc biệt nếu nhánh hoặc commit khác. Để nhận quyền sở hữu, dùng phiên bản hiện tại. Đọc lại nó trước khi đánh dấu tác vụ hoàn thành. Các ví dụ này dùng `jq`.

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --claim alex --version "$version" -p
```

Khi bạn đã hoàn thành công việc, đánh dấu tác vụ hoàn thành.

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --complete --version "$version" -p
```

Bàn giao ở lại trên máy này. Các tác vụ toàn cục không có nhánh hay commit. Nếu một checkout biến mất, bạn vẫn có thể đóng các tác vụ của nó trong dashboard toàn cục. Các file đã hoàn thành vẫn có thể đọc theo ID. Dưới **Đã đóng**, xóa một bàn giao đã hoàn thành để giải phóng ID của nó. **Xóa tất cả** trong chế độ xem toàn cục bao gồm các bàn giao đã đóng từ mọi dự án. Việc xóa loại bỏ mục khỏi danh sách và giữ một backup cục bộ trong `extras/backups/`. Nó không thu hồi dung lượng lưu trữ ảnh chụp nhanh dùng. Restore nó từ **Backup → Files**. Để xuất phần thân, chuyển hướng tường minh `skillshare extras memory resume build-fix -p` tới một file riêng tư. Loại bỏ bí mật và các đường dẫn nhạy cảm trước khi dùng chung. Các bản sao có trạng thái độc lập và không mang theo các thay đổi chưa commit.

Dùng `handoff --completed` để liệt kê các tác vụ đã đóng. Đọc `version` hiện tại, xem trước bằng `handoff <id> --delete --version <hash>` và thêm `--apply` để backup và xóa nó. Chỉ các tác vụ đã hoàn thành mới có thể bị xóa. JSON trả về `path` và `backup_id`. Dùng ID backup để restore, ngay cả khi thư mục dự án đã biến mất.

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

## Tìm và lưu trữ ghi chú cũ

Thêm một dòng riêng như `> Keywords: phát hành, CI` dưới tiêu đề để tìm phần đó bằng từ khóa. Khi hướng dẫn hết hiệu lực, chọn **Lưu trữ ghi chú** trong menu của ghi chú và ghi lý do. Nội dung vẫn còn trong thư mục với ngày và lý do trong frontmatter của nó. Chọn **Khôi phục** để dùng lại. Để tìm trong lịch sử, bật **Bao gồm ghi chú đã lưu trữ**. Kiểm tra cả liên kết cũ trong chỉ mục.

Chọn **Bộ nhớ → Thay đổi gần đây** để xem 7, 30 hoặc 90 ngày. Git cho biết thay đổi so với đầu kỳ. Khi không có lịch sử Git phù hợp, danh sách hiển thị những gì Skillshare đã ghi trong [`log.md`](/docs/reference/commands/extras#change-log): mỗi ghi chú một lần, kèm các sự kiện trong kỳ. Thư mục bộ nhớ mới có giữ nhật ký này. Để bắt đầu trong một thư mục bạn đang dùng, chọn **Bật nhật ký thay đổi** trong hộp thoại này, hoặc chạy `skillshare extras memory init --log`. Cả hai cách đều thêm một khóa vào chỉ mục, tạo `learned.md` nếu còn thiếu và giữ nguyên các ghi chú. Khi không có nhật ký, bạn chỉ thấy thời gian sửa file. Một dòng bên dưới danh sách cho biết đã dùng cách nào trong ba cách. Nó chỉ đọc lịch sử cục bộ, không tải gì về và không bao giờ hiển thị nội dung ghi chú. Chọn một ghi chú để đi tới ghi chú đó. Bên dưới danh sách là vài mục đầu tiên mà **Kiểm tra bộ nhớ** tìm thấy lúc này; chọn một mục để mở phần kiểm tra ngay tại đó.

```bash
version=$(skillshare extras memory show ci.md --json -g | jq -r '.version')
skillshare extras memory archive ci.md --reason "Runner cũ" --version "$version" -g
skillshare extras memory recap --days 30 -g
```

Dùng `restore <note.md> --version <hash>` để hoàn tác việc lưu trữ.

Khi rà soát, đoạn trích chỉ cho phép đọc chính đoạn đó. Muốn tra cứu thêm, hãy chỉ rõ nguồn, dự án và khoảng thời gian. Agent chỉ đọc phần cần thiết, không lưu phiên gốc và không tính nhiều bản tóm tắt của một sự kiện thành nhiều bằng chứng độc lập.

## Xem các ghi chú liên kết với nhau thế nào {#see-how-notes-are-connected}

Chọn **Bản đồ quan hệ** ở đầu tab Memory. Mỗi chấm là một ghi chú, mỗi đường là một liên kết giữa hai ghi chú, và chỉ mục gốc nằm ở giữa. Màu cho biết thư mục. Trỏ vào một ghi chú để chỉ xem những ghi chú nối với nó, chọn nó để xem liên kết theo cả hai chiều, hoặc kéo để dời nó sang chỗ khác. Ghi chú đã dời ở yên đó cho đến khi bạn chọn **Hiển thị toàn bộ bản đồ** hoặc đóng bản đồ. Kéo nền để di chuyển bản đồ, cuộn hoặc chụm hai ngón để thu phóng. Các thao tác này không thay đổi tệp nào.

**Đi từ index.md** đếm số ghi chú có thể tới được khi đi theo liên kết từ chỉ mục. Ghi chú không tới được là vòng tròn rỗng; **Xem từng ghi chú** cho xem lần lượt, và **Thêm vào index.md** đưa ghi chú vào chỉ mục. Ghi chú đã được thay thế, đã lưu trữ, không đọc được và nhật ký thay đổi không được tính. Liên kết trong ghi chú đã được thay thế hoặc đã lưu trữ không được đi theo, trừ liên kết tới ghi chú thay thế nó. Ghi chú trông như chứa thông tin xác thực không được vẽ và không được tính. Nếu chính chỉ mục như vậy, hãy bỏ giá trị đó trước khi đi từ chỉ mục hoặc thêm ghi chú vào nó.

Giống như tìm kiếm, bản đồ chỉ loại ghi chú chỉ có `status: deprecated` khi chỉ mục gốc khai báo `okf_version`. Nếu không có khai báo, bản đồ vẫn đi theo các liên kết của ghi chú đó. Trong những thư mục như vậy, ghi chú chỉ được đánh dấu deprecated cũng vẫn nằm trong tìm kiếm, nên hướng dẫn được tạo yêu cầu Agent kiểm tra trước khi dựa vào nó. Không có chỉ mục gốc thì không có điểm xuất phát; khi có cả `INDEX.md` và `index.md`, bạn phải gộp chúng trước khi thêm ghi chú từ bản đồ.

## Trỏ ghi chú cũ tới ghi chú thay thế {#point-an-old-note-at-its-replacement}

Khi một ghi chú mới hơn thay thế một ghi chú cũ, thêm hai khóa vào frontmatter của ghi chú cũ. Đường dẫn là tương đối so với ghi chú cũ.

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

Sau đó tìm kiếm trả về ghi chú mới và nêu tên ghi chú mà nó thay thế. Ghi chú cũ vẫn đọc được.

:::caution Ghi chú từ v0.38.10
v0.38.10 dùng một dòng `> Superseded by [Current workflow](workflow.md)`. Giờ dòng đó là văn bản thông thường, nên ghi chú như vậy lại xuất hiện trong tìm kiếm và bản tóm tắt. Skillshare không thay đổi ghi chú của bạn. Hãy tự chuyển liên kết:

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

**Kiểm tra bộ nhớ** liệt kê những ghi chú này. Các prompt trong **Nhờ agent dọn dẹp** có thể đề xuất thay đổi cho từng ghi chú.

Nếu ghi chú đã có frontmatter, hãy thêm hai khóa vào đó.

Các file hướng dẫn đã kết nối vẫn chỉ dẫn dòng cũ. Chọn **Cập nhật** bên cạnh chúng trong tab Memory.

Nếu nhiều người dùng chung thư mục, hãy cập nhật Skillshare cho mọi người trước. v0.38.10 không đọc frontmatter này, nên nó hiển thị các ghi chú đã bị thay thế và đã lưu trữ như nội dung hiện hành. Trên ổ đĩa phân biệt chữ hoa và chữ thường, như trên Linux, nó cũng không tìm thấy `index.md` và `learned.md`: chạy `extras memory init` ở đó sẽ thêm `INDEX.md` và `LEARNED.md`, và bạn phải tự gộp lại.
:::

## Lựa chọn thay thế bằng CLI {#cli-alternative}

```bash
skillshare extras memory init -g
printf '# Architecture decisions\n\nRead relevant notes on demand.\n' |
  skillshare extras memory write wiki/architecture.md --from - -g
skillshare extras memory list --search architecture -g
skillshare extras memory show wiki/architecture.md -g
skillshare extras memory instructions -g
skillshare extras memory instructions --update-mode active -g
```

CLI in hướng dẫn đọc, `passive` trừ khi `--update-mode active` được đưa ra;
tự dán nó. Nó không kết nối các công cụ hay
thêm các liên kết chỉ mục. Cập nhật một ghi chú yêu cầu `--version` hiện tại của nó; xem
[tham chiếu `extras memory`](../../reference/commands/extras.md#extras-memory).

## Di chuyển hoặc đổi tên một ghi chú {#move-or-rename-a-note}

Chọn một ghi chú, mở **Hành động khác**, và nhấp **Di chuyển hoặc đổi tên**. Nhập một đường dẫn `.md` tương đối mới:
`wiki/architecture.md` → `wiki/design.md` đổi tên nó, trong khi
`wiki/architecture.md` → `projects/design.md` di chuyển nó tới một thư mục khác.
Các thư mục bị thiếu được tạo tự động. Nhấp **Di chuyển** để áp dụng.

![Hộp thoại Di chuyển hoặc đổi tên tiếng Anh với một đường dẫn thư mục mới](/img/memory-move-demo.png)

Nội dung và quyền được giữ nguyên. Một đích đã tồn tại hoặc một phiên bản ghi chú
cũ bị từ chối. Source được backup trước khi di chuyển; dùng **Restore trong
Backup Files** để xem lịch sử tại đường dẫn cũ. Restore ở đó tạo lại ghi chú
cũ và để ghi chú đã di chuyển ở nguyên vị trí.

Các liên kết Markdown không được cập nhật tự động, bao gồm các liên kết bên trong ghi chú đã di chuyển. Kiểm tra các sửa chữa được gợi ý trong **Kiểm tra bộ nhớ** và tự chỉnh sửa bất kỳ liên kết còn lại nào.
Giữ chỉ mục ở thư mục gốc của source vì
hướng dẫn đọc của agent trỏ tới nó.

## Frontmatter mà Skillshare đọc {#frontmatter-skillshare-reads}

Frontmatter là tùy chọn. Skillshare đọc các khóa của [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md) và giữ nguyên mọi khóa khác. Xem [danh sách các khóa](../../reference/commands/extras.md#memory-frontmatter).

### Chỉnh sửa theo từng trường {#edit-it-in-fields}

Chọn **Thêm thao tác → Thuộc tính** trên một ghi chú, hoặc **Thuộc tính** trong trình chỉnh sửa của nó. Biểu mẫu gồm loại, mô tả, thẻ, trạng thái, ghi chú thay thế ghi chú này, chu kỳ và ngày xem lại, và nguồn. Chỉ những trường bạn thay đổi mới được ghi. Nội dung, các khóa khác của bạn, chú thích và kiểu xuống dòng giữ nguyên. Khi mở từ ghi chú, **Lưu** kiểm tra rằng trong lúc đó không ai thay đổi nó. Khi mở từ trình chỉnh sửa, **Đưa vào bản nháp** chỉ thay đổi bản nháp.

![Biểu mẫu thuộc tính của ghi chú (tiếng Anh) với loại, trạng thái, thẻ, ngày xem lại và nguồn](/img/memory-properties-demo.png)

Ghi chú đã lưu trữ hoặc đã bị thay thế giữ nguyên trạng thái cho đến khi bạn khôi phục nó hoặc bỏ ghi chú thay thế. `log.md` và chỉ mục của thư mục con không có thuộc tính. Thông tin xác minh được hiển thị nhưng không bao giờ được ghi: Skillshare không biết ai đã kiểm tra một ghi chú.

## Hẹn ngày xem lại

Mở **Thuộc tính**, chọn 30, 60, 90 hoặc 180 ngày ở **Xem lại mỗi**, rồi lưu. Ghi chú chưa có ngày sẽ được đặt ngày đầu tiên. Đổi chu kỳ không bao giờ dời một ngày đã có. Để tự chọn ngày, hãy đặt **Ngày xem lại tới**. Bạn cũng có thể tự viết các khóa trong frontmatter của ghi chú và dùng số ngày nguyên dương bất kỳ.

```yaml
---
stale_after: 2027-03-01
x-skillshare-review-interval: 90d
---
```

`stale_after` là ngày được tính. Từ ngày đó, **Kiểm tra bộ nhớ** và `doctor` sẽ nhắc bạn. Chu kỳ là tùy chọn: nếu có, **Vẫn còn hiệu lực** đặt ngày tiếp theo cho bạn; nếu không, bạn tự chọn ngày tiếp theo. Skillshare không bao giờ ghi lại rằng một ghi chú đã được xác minh. Bạn cũng có thể sửa hoặc lưu trữ ghi chú. Xóa cả hai khóa để ngừng nhắc. Ghi chú đến hạn vẫn có trong tìm kiếm và tóm tắt. Ghi chú không có ngày không hết hạn.

Chỉ trong bộ nhớ dự án, liệt kê các file dự án mà ghi chú phụ thuộc vào trong frontmatter của nó, chẳng hạn `x-skillshare-watch: README.md#Build`, hoặc một danh sách gồm cả `ui/package.json`. Dùng đường dẫn tương đối từ gốc dự án và tiêu đề chính xác. `doctor` và `recap` báo `source_changed` khi tệp mới hơn ghi chú và `source_missing` nếu không xác minh được tệp hoặc tiêu đề. Kiểm tra tiêu đề chỉ đọc Markdown UTF-8 tối đa 1 MiB, bỏ qua liên kết tượng trưng và đường dẫn ẩn. Checkout có thể đổi thời gian tệp và việc lưu ghi chú đặt lại mốc so sánh. Cả hai kết quả đều không ẩn hay thay đổi ghi chú.

## Xóa một ghi chú {#delete-a-note}

Chọn **Hành động khác → Xóa ghi chú** và xác nhận tên file. Các chỉnh sửa chưa lưu
bị loại bỏ. Skillshare kiểm tra phiên bản đã lưu và backup nó trước khi
chỉ xóa ghi chú đó. Thư mục của nó và các ghi chú khác vẫn ở lại. Kiểm tra các liên kết cũ trong **Kiểm tra bộ nhớ**. Sau khi xóa, **Restore trong Backup Files** mở lịch sử đã lọc.

![Xác nhận Xóa ghi chú tiếng Anh](/img/memory-delete-demo.png)

CLI cũng yêu cầu phiên bản bạn vừa đọc:

```bash
version=$(skillshare extras memory show wiki/architecture.md --json -g | jq -r '.version')
skillshare extras memory delete wiki/architecture.md --version "$version" -g
```

Restore bằng [`backup files`](../../reference/commands/backup.md):
`skillshare backup files show <absolute-note-path>`, rồi
`skillshare backup files restore <absolute-note-path> <id>`.
