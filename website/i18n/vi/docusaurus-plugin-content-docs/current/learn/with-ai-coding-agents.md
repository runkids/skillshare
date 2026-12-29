---
sidebar_position: 7
description: Cách sync các skill dự án của chính repo skillshare bằng skillshare sync -p để một AI coding agent như Claude Code hoặc Codex có thể đóng góp vào codebase.
---

# Phát triển với hỗ trợ của AI

> Dùng AI coding agent để đóng góp cho skillshare với các skill dự án có sẵn.

## Điều kiện tiên quyết

- Một AI coding agent (Claude Code, Codex, v.v.)
- Repo skillshare đã clone về máy cục bộ

## Thiết lập

Repo đi kèm các skill chế độ dự án trong `.skillshare/skills/`. Sync chúng tới agent của bạn:

```bash
skillshare sync -p
```

AI agent của bạn giờ có quyền truy cập các skill chuyên biệt để làm việc trên codebase này.

## Skill hiện có

| Skill | Chức năng |
|-------|-------------|
| `skillshare-implement-feature` | Triển khai một tính năng từ file spec hoặc mô tả bằng quy trình TDD |
| `skillshare-update-docs` | Cập nhật tài liệu website cho khớp các thay đổi mã gần đây, đối chiếu mọi flag với mã nguồn |
| `skillshare-code-review` | Review một thay đổi theo các lượt song song (tính đúng đắn, quy tắc repo, spec, nơi sử dụng, dọn dẹp) và xác minh từng phát hiện |
| `skillshare-contribution-check` | Kiểm tra một thay đổi theo CONTRIBUTING.md trước khi mở PR: loại thay đổi, issue liên kết và nhãn `approved`, phạm vi, test và mô tả PR. Với maintainer, skill này review issue và PR của người đóng góp và soạn nháp trả lời |
| `skillshare-cli-e2e-test` | Chạy test E2E cô lập trong devcontainer từ runbook |
| `skillshare-changelog` | Tạo mục CHANGELOG.md từ các commit gần đây theo định dạng conventional |

## Quy trình thường gặp

1. **Bắt đầu một tính năng** — yêu cầu agent dùng `skillshare-implement-feature` với một spec
2. **Cập nhật tài liệu** — sau khi thay đổi mã, gọi `skillshare-update-docs` để sync tài liệu website
3. **Review thay đổi** — chạy `skillshare-code-review` trước khi commit hoặc mở PR
4. **Kiểm tra trước khi mở PR** — chạy `skillshare-contribution-check` để đối chiếu thay đổi với CONTRIBUTING.md
5. **Chạy test E2E** — dùng `skillshare-cli-e2e-test` để xác minh trong sandbox
6. **Viết changelog** — gọi `skillshare-changelog` trước khi phát hành

## Tiếp theo là gì?

- [Thiết lập Dev Container →](/docs/learn/with-devcontainer)
- [Playground tương tác →](/docs/learn/with-playground)
- [Hướng dẫn đóng góp →](https://github.com/runkids/skillshare/blob/main/CONTRIBUTING.md)
