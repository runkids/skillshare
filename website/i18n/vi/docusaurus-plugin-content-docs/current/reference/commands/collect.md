---
sidebar_position: 1
description: Tài liệu tham chiếu cho skillshare collect, lệnh sao chép skill hoặc agent cục bộ từ một hoặc mọi target trở lại source, kèm chạy thử (dry-run), đầu ra JSON và xử lý xung đột.
---

# collect

Collect skill hoặc agent cục bộ từ các target trở lại source.

```bash
skillshare collect claude           # Từ một target cụ thể
skillshare collect --all            # Từ mọi target
skillshare collect claude --dry-run # Xem trước
skillshare collect agents claude    # Collect agent thay vì skill
```

## Khi nào nên dùng {#when-to-use}

Dùng `collect` khi bạn đã tạo hoặc sửa tài nguyên trực tiếp trong thư mục target và muốn kéo chúng trở lại source of truth:

1. Thêm chúng vào source của bạn để chia sẻ
2. Sync chúng tới các AI CLI khác
3. Sao lưu chúng bằng git

Ví dụ:

- Skill: `~/.claude/skills/my-skill/`
- Agent: `~/.claude/agents/tutor.md`

Một thư mục skill phải chứa `SKILL.md`; các thư mục khác trong một target (chẳng hạn thư mục tạm) không được collect. Một liên kết tới một skill bên ngoài source mà skillshare không tạo, chẳng hạn liên kết do một công cụ khác cài đặt, vẫn thuộc về công cụ đó và cũng không được collect. `diff` và dashboard liệt kê nó là **From another tool**. Sau khi bạn chuyển một target từ copy mode sang merge mode, một bản sao chưa sửa mà skillshare đã tạo sẽ không được collect, ngay cả trước lần `sync` tiếp theo hoặc khi skill của nó không còn trong source. Một bản sao mà `name:` của nó đã được viết lại cho `target_naming: prefixed` được tính là đã sửa: sync trước sẽ loại bỏ nó và mọi sửa đổi, trừ khi một source skill sync dưới tên của nó hoặc một source link không khả dụng. Một thư mục skill mà tên của nó bị [vô hiệu hóa](/docs/reference/commands/enable) trong `.skillignore` hoặc `.skillignore.local` ở gốc source sẽ không được collect, ngay cả với `--force`. Với [đặt tên target](/docs/understand/sync-modes#target-naming) `standard` hoặc `prefixed`, một skill lồng nhau bị vô hiệu hóa theo đường dẫn của nó, chẳng hạn `frontend/foo`, không được nhận diện từ tên thư mục target, nên một `foo` cục bộ vẫn được collect, như một skill riêng. Một agent bị vô hiệu hóa trong `.agentignore` hoặc `.agentignore.local` của source agent cũng không được collect.

Collect tìm trong các thư mục con và dừng khi gặp một skill. Ví dụ, `mlops/axolotl` được sao chép vào nguồn với tên `mlops__axolotl`. Nếu hai đường dẫn trong cùng một đích tạo ra cùng một tên, quá trình quét đích đó sẽ thất bại. Hãy đổi tên một trong hai thư mục rồi thử lại.

## Điều gì xảy ra {#what-happens}

```mermaid
flowchart TD
    CMD["skillshare collect claude"]
    FIND["1. Tìm các mục cục bộ trong target"]
    CONFIRM["2. Xác nhận collect"]
    COPY["3. Sao chép vào source"]
    CMD --> FIND --> CONFIRM --> COPY
```

:::tip
Thư mục `.git/` tự động bị loại trừ trong quá trình collect. Nếu bạn đã git-clone một repo skill trực tiếp vào thư mục target, chỉ nội dung skill được sao chép — metadata của repo ở lại phía sau.
:::

## Tùy chọn {#options}

| Flag | Mô tả |
|------|-------------|
| `--all, -a` | Collect từ mọi target |
| `--force, -f` | Ghi đè các mục hiện có trong source và bỏ qua xác nhận |
| `--dry-run, -n` | Xem trước mà không thực hiện thay đổi |
| `--json` | Đầu ra JSON và bỏ qua xác nhận; các mục hiện có trong source vẫn cần `--force` để ghi đè |

## Đầu ra JSON {#json-output}

```bash
skillshare collect claude --json
```

```json
{
  "pulled": ["new-skill", "another-skill"],
  "skipped": [],
  "failed": {},
  "dry_run": false,
  "duration": "0.123s"
}
```

Một target không đọc được, chẳng hạn một file ở nơi thư mục skill của nó phải nằm, được liệt kê theo tên trong `scan_errors`; trường này bị bỏ qua khi mọi target đều đọc được. Các target còn lại vẫn được collect.

Kết hợp với `--dry-run` để xem trước mà không thay đổi:

```bash
skillshare collect claude --json --dry-run
skillshare collect -p --json
skillshare collect -p agents --json
```

## Đầu ra mẫu {#example-output}

```bash
$ skillshare collect claude
Local skills in targets
  another-skill  claude · ~/.claude/skills/another-skill
  new-skill      claude · ~/.claude/skills/new-skill
? Collect these skills to source? [y/N] y

✓ another-skill  copied to source
✓ new-skill      copied to source

✓ Collected 2 skills · 0.1s

Next
  skillshare sync    link them into every target
  skillshare commit  save them in git
```

## Khi có thứ thất bại {#when-something-fails}

`collect` thoát với trạng thái 1 khi một target không đọc được hoặc một mục sao chép thất bại, có hoặc không có `--json`. Các mục bị bỏ qua không tính là thất bại.

Một lần sao chép thất bại giữ nguyên source như trước: không có gì được thêm cho một mục mới, và `--force` giữ lại mục hiện có. Hãy khắc phục nguyên nhân và chạy `collect` lại.

## Xử lý xung đột {#handling-conflicts}

Nếu một mục đã tồn tại trong source, việc collect sẽ bỏ qua nó theo mặc định:

```bash
$ skillshare collect claude
Local skills in targets
  my-skill  claude · ~/.claude/skills/my-skill
? Collect these skills to source? [y/N] y

! my-skill  already exists in source · use --force to overwrite

! Collected 0 skills, 1 skipped · 0.0s

# Để ghi đè:
$ skillshare collect claude --force

$ skillshare collect agents claude
Local agents in targets
  tutor.md  claude · ~/.claude/agents/tutor.md
? Collect these agents to source? [y/N] y

! tutor.md  already exists in source · use --force to overwrite

! Collected 0 agents, 1 skipped · 0.0s
```

Ngay cả với `--force`, `collect` bỏ qua một skill nếu thư mục source của nó là một nhóm (skill trong một thư mục không có `SKILL.md` riêng), hoặc một skill có skill lồng nhau mà bản sao ở target không có, vì thay thế thư mục có thể xóa chúng. Để collect nó bất chấp, hãy đổi tên thư mục của nó trong target, và `name:` trong `SKILL.md` của nó cho khớp.

Khi nhiều target có mục trùng tên, `collect --all` lấy mục từ target đầu tiên theo thứ tự tên và bỏ qua các mục còn lại, kể cả khi dùng `--force`.

Để chọn phiên bản khác, hãy chỉ định target, ví dụ `skillshare collect cursor` hoặc `skillshare collect agents cursor` cho agent. Thêm `--force` nếu tên đó đã có trong nguồn.

## Quy trình {#workflow}

Quy trình điển hình sau khi tạo một skill trong một target:

```bash
# 1. Tạo skill trong Claude
# (sửa ~/.claude/skills/my-new-skill/SKILL.md)

# 2. Collect vào source
skillshare collect claude

# 3. Sync tới mọi target khác
skillshare sync

# 4. Commit vào git (tùy chọn)
skillshare push -m "Add my-new-skill"
```

Đối với agent, dùng cặp collect/sync dành riêng cho agent:

```bash
skillshare collect agents claude
skillshare sync agents
```

## Xem thêm {#see-also}

- [sync](/docs/reference/commands/sync) — Sync từ source tới các target
- [diff](/docs/reference/commands/diff) — Xem skill chỉ có ở cục bộ
- [push](/docs/reference/commands/push) — Đẩy lên remote git
