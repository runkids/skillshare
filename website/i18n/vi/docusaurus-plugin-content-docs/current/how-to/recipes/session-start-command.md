---
sidebar_position: 9
description: Khai báo một Entry hooks.projects trong cấu hình toàn cục chạy một script dự án chỉ đọc khi một phiên Claude Code, Codex, Pi hoặc OpenCode bắt đầu và truyền đầu ra của nó cho mô hình.
---

# Công thức: Một lệnh dự án khi bắt đầu phiên

> Chạy một script dự án chỉ đọc khi một phiên Claude Code, Codex, Pi hoặc OpenCode bắt đầu, và đưa đầu ra của nó cho mô hình, từ một Entry trong cấu hình toàn cục.

## Tình huống

Một dự án có một script nhỏ in một trạng thái ngắn khi có điều gì đó cần xử lý, và không in gì trong trường hợp còn lại. Bạn muốn mỗi Agent bạn dùng trong dự án đó chạy nó khi một phiên bắt đầu và đặt đầu ra của nó vào ngữ cảnh của phiên.

Skillshare không dịch các sự kiện giữa các Agent. Mỗi Agent nhận liên kết gốc riêng của nó trong cùng một Entry: hook lệnh cho Claude Code và Codex, một extension cho Pi, và một plugin cho OpenCode.

## Giải pháp

Script trong ví dụ này là `scripts/status.mjs` trong dự án. Nó phải thoát với mã 0 và chỉ in ra stdout những gì mô hình nên đọc. Nó chạy với thư mục gốc dự án là thư mục làm việc của nó.

Khai báo Entry dưới `hooks.projects` trong cấu hình toàn cục. Khóa là thư mục gốc tuyệt đối của dự án, và nó phải là thư mục gốc repository Git: các liên kết Codex và OpenCode phân giải đường dẫn từ thư mục gốc repository, và với một khóa thư mục con như một gói monorepo, không liên kết nào thêm trạng thái trong một lần chạy kiểm tra. Script này thuộc về dự án chứ không thuộc về hook, nên `{files}` không trỏ tới nó, và mỗi lệnh tự chuyển tới thư mục gốc dự án:

```yaml
hooks:
  projects:
    /path/to/project:
      entries:
        session-status:
          description: Project status at session start
          bindings:
            claude:
              events:
                SessionStart:
                  - hooks:
                      - type: command
                        command: 'cd "$CLAUDE_PROJECT_DIR" && node scripts/status.mjs'
                        timeout: 30
            codex:
              events:
                SessionStart:
                  - hooks:
                      - type: command
                        command: 'cd "$(git rev-parse --show-toplevel)" && node scripts/status.mjs'
                        timeout: 30
            pi:
              code: |
                import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";

                export default function (pi: ExtensionAPI) {
                  pi.on("session_start", async (_event, ctx) => {
                    const result = await pi.exec("node", ["scripts/status.mjs"], { cwd: ctx.cwd, timeout: 30_000 });
                    const text = result.stdout.trim();
                    if (result.code === 0 && text) {
                      pi.sendMessage(
                        { customType: "session-status", content: text, display: true },
                        { deliverAs: "nextTurn" },
                      );
                    }
                  });
                }
            opencode:
              code: |
                import { execFile } from "node:child_process";
                import { promisify } from "node:util";
                import type { Plugin } from "@opencode-ai/plugin";

                const run = promisify(execFile);

                export const SessionStatus: Plugin = async ({ worktree }) => {
                  const status = new Map<string, Promise<string>>();
                  return {
                    "experimental.chat.system.transform": async ({ sessionID }, output) => {
                      const id = sessionID ?? "";
                      if (!status.has(id)) {
                        status.set(id, run("node", ["scripts/status.mjs"], { cwd: worktree, timeout: 30_000 }).then((r) => r.stdout.trim(), () => ""));
                      }
                      const text = await status.get(id);
                      if (text) output.system.push(text);
                    },
                  };
                };
```

Liên kết `opencode` ở trên dành cho OpenCode v1. Hook `experimental.chat.system.transform` của nó là thử nghiệm, nên một bản phát hành OpenCode sau này có thể thay đổi nó. Khi OpenCode v2 được cài đặt, Skillshare vẫn chấp nhận `code` này và ghi nó vào một gói v2, nhưng mã nhắm tới API v1: hãy dùng liên kết v2 trong [Biến thể](#variations) thay vào đó.

Xem trước, rồi ghi các file:

```bash
skillshare hooks sync -g --dry-run
skillshare hooks sync -g
```

Với OpenCode v1, bản xem trước liệt kê một file cho mỗi Agent: `.claude/settings.json`, `.codex/hooks.json`, `.pi/extensions/skillshare-session-status.ts` và `.opencode/plugins/skillshare-session-status.ts`. Sau đó mỗi Agent cần bước tin cậy trong bảng bên dưới trước khi nó chạy hook.

## Mỗi Agent làm gì

Các kết quả này đến từ các lần chạy trên Linux với Claude Code 2.1.278, Codex 0.155.1, Pi 1.6.0 và OpenCode 1.19.6 và 2.4.1. Mỗi lần chạy bắt đầu một phiên từ thư mục gốc dự án và một lần nữa từ một thư mục con, rồi đọc yêu cầu Agent gửi cho mô hình. Việc giao diện của từng Agent có đồng thời hiển thị văn bản hay không không được kiểm tra. Các lần chạy dùng ghi đè tin cậy theo từng lần chạy của từng Agent, nên chúng không thực hiện các bước tin cậy; cột đó đến từ tài liệu extension của Pi, tài liệu tham khảo [tin cậy Codex](/docs/reference/commands/hooks#codex-trust) và các kiểm tra hook Agent thật của Skillshare.

| Agent | Bắt đầu phiên từ | Đầu ra nằm ở đâu trong yêu cầu gửi cho mô hình | Tin cậy trước khi nó chạy |
|---|---|---|---|
| Claude Code | Thư mục gốc dự án. Claude Code chỉ đọc `.claude/settings.json` từ thư mục nó bắt đầu. | Một thông điệp hệ thống bắt đầu bằng `SessionStart:startup hook success:` | Chấp nhận lời nhắc tin cậy workspace cho thư mục |
| Codex | Thư mục gốc dự án hoặc bất kỳ thư mục con nào. Codex đọc `.codex/hooks.json` từ thư mục gốc repository, nhưng chạy lệnh trong thư mục nó bắt đầu, nên lệnh chuyển tới thư mục gốc repository trước. | Một thông điệp developer | Tin cậy dự án trong Codex, rồi xem lại hook mới trong `/hooks` ([`--trust`](/docs/reference/commands/hooks#codex-trust) không bao phủ `hooks.projects`) |
| Pi | Thư mục gốc dự án. Pi chỉ đọc `.pi/extensions` từ thư mục nó bắt đầu. | Một thông điệp được gửi cùng prompt đầu tiên của bạn; `display: true` cũng hiển thị nó trong phiên | Tin cậy dự án khi Pi hỏi, hoặc truyền `--approve` cho một lần chạy |
| OpenCode | Thư mục gốc dự án hoặc bất kỳ thư mục con nào. `worktree` (v1) và `ctx.location.project.directory` (v2) đều là thư mục gốc repository trong cả hai trường hợp. | Prompt hệ thống | Không có yêu cầu nào trong `opencode run` |

Claude Code và Codex chạy `SessionStart` khi một phiên bắt đầu. Không có matcher, Claude Code cũng chạy nó khi tiếp tục, `/clear` và nén. Pi chạy `session_start` khi khởi động, tải lại, `/new`, tiếp tục và fork. Các plugin OpenCode chạy script trước yêu cầu mô hình đầu tiên của phiên và giữ kết quả cho phần còn lại của phiên đó.

## Những gì cần commit

Commit `scripts/status.mjs`. Nếu các đồng đội muốn cùng thiết lập, hãy chia sẻ Entry `session-status` làm ví dụ và để mỗi người thêm nó vào cấu hình toàn cục của họ dưới đường dẫn tuyệt đối của bản clone của họ. Chạy bản xem trước và sync trong từng bản clone thay vì commit extension, plugin hoặc đăng ký hook đã tạo. Nội dung khớp trong một bản clone mới không thiết lập quyền sở hữu của Skillshare.

Nếu bạn đã theo dõi `.claude/settings.json`, hãy tiếp tục theo dõi nó. Stage các cài đặt dùng chung của bạn, nhưng để hook `session-status` ngoài commit; các hook khác trong file đó có thể ở lại. Xem lại diff đã stage thay vì bỏ qua toàn bộ file. Áp dụng cùng rule cho một `.codex/hooks.json` hoặc `.opencode/opencode.json` đã theo dõi. Đặc biệt, đăng ký plugin OpenCode v2 chứa một URL `file://` tuyệt đối trỏ vào bản clone nơi sync đã chạy.

## Xác minh

```bash
skillshare hooks sync -g --dry-run
```

File của từng Agent hiển thị là `unchanged`. Sau đó bắt đầu một phiên từ thư mục gốc dự án và hỏi Agent trạng thái phiên đã nói gì. Khi script không in gì, không có thông điệp nào được thêm.

## Biến thể {#variations}

**OpenCode v2.** Skillshare kiểm tra `opencode --version` để chọn giữa v1 và v2. Plugin ở trên dùng API v1. Với v2, hãy viết một plugin dựa trên API v2; plugin này là một `package` hoàn chỉnh thay cho `code`. Thay liên kết `opencode` ở trên bằng:

```yaml
            opencode:
              package:
                package.json: |
                  {
                    "name": "session-status",
                    "version": "1.0.0",
                    "type": "module",
                    "private": true,
                    "exports": { "./server": "./index.ts" },
                    "dependencies": { "@opencode/plugin": "^2.0.0" }
                  }
                index.ts: |
                  import { execFile } from "node:child_process";
                  import { promisify } from "node:util";
                  import { Plugin } from "@opencode/plugin";

                  const run = promisify(execFile);
                  const status = new Map<string, Promise<string>>();

                  export default Plugin.define({
                    id: "session-status",
                    setup: async (ctx) => {
                      const root = ctx.location.project.directory;
                      await ctx.session.hook("context", async (event) => {
                        if (!status.has(event.sessionID)) {
                          status.set(event.sessionID, run("node", ["scripts/status.mjs"], { cwd: root, timeout: 30_000 }).then((r) => r.stdout.trim(), () => ""));
                        }
                        const text = await status.get(event.sessionID);
                        if (text) event.system.push({ type: "text", text });
                      });
                    },
                  });
```

Sync cảnh báo rằng bạn phải tự cung cấp các dependency đã khai báo. Trong lần chạy ở trên, OpenCode 2.4.1 tải gói mà không cần cài đặt riêng `@opencode/plugin`. Xem [tài liệu tham khảo hook](/docs/reference/commands/hooks) để biết các gói v2 được ghi và đăng ký ở đâu.

**Chế độ dự án.** Trong một dự án có `.skillshare/config.yaml` riêng, lưu phần dưới `session-status:` (`description` và `bindings`) thành `entry.yaml` và chạy `skillshare hooks add session-status --file entry.yaml --sync -p` trong dự án thay vào đó. `hooks.projects` không quản lý một dự án có cấu hình riêng.
