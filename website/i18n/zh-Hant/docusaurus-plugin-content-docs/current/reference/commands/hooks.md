---
sidebar_position: 4
---

# hooks

管理具名 hooks，將各 Agent 的原生定義同步至設定檔。Dashboard 的 **Hooks** 提供新增、編輯、匯入、啟用／停用、預覽與同步。它會把找到的每個 hook（不論是否受管理）畫成連線：從觸發它的時間點出發，經過寫入它的程式或 Skillshare 的 hook，接到執行它的 Agent：

- 實線代表現在就會執行，虛線代表要等同步，末端打叉的線代表它執行的腳本檔案不在這台電腦上。
- 選取某個程式或 hook，可查看它在哪裡執行、閱讀它的指令與腳本，或編輯、移除它。選取某個時間點或 Agent，則只看它的 hook。
- **播放一次對話** 會依序走過各個時間點，顯示每個時間點執行哪些 hook。
- **誰在寫 hook** 列出會自行寫入 hook 的程式，以及 Skillshare 第一次發現各個 hook 的時間。在這裡或在程式的面板中，可以把它從頁面上隱藏，或[封鎖它](#blocked)。

執行次數統計最近 7 天，資料來自 Claude 自己的工作階段紀錄（只有這些紀錄包含 hook 的執行情形），而且僅限部分時間點。視窗較窄時改為依時間點列出 hooks。Hooks 在「目標」、「專案」、「同步」及「設定 → 備份」也有對應入口。**Hooks** 頁面只有在瀏覽器以 `localhost`、IP 位址或 trusted origin 開啟 dashboard 時才能運作，參見 [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy)。

**新增 hook** 從範例或空白表單開始，詢問它何時執行、執行什麼、在哪些 Agent 中執行，並預覽對話過程以及同步將寫入的文字。**請 AI 幫你寫** 會給你一段可貼到任何 AI 的提示詞，再把它的回答讀入表單；在你儲存並同步之前，什麼都不會執行。**貼上現有設定** 用來讀入從別處複製來的 hook，設定或程式碼都可以。

**完整編輯器** 包含所有欄位。在右側勾選目標，左側就顯示該目標要執行的內容；勾選多個目標時，每個目標各有一個分頁。指令型目標還是空的、而另一個已勾選目標已有指令時，可以複製過來。如果 `matcher` 篩選條件無法沿用到接收目標，對話框會列出受影響的事件，並提供不帶這些條件的複製選項。Claude Code 的 `Interrupt` 會依中斷來源（`user`、`session` 或 `system`）篩選，而不是依工具名稱。Codex 的 `Interrupt` 不使用篩選條件。

從 hook 每列的選單可檢視各目標的原生設定或程式碼，包括腳本檔案與目的地路徑。這個唯讀預覽只顯示該 hook 的內容，共用檔案會保留其他設定。停用的 hook 仍可檢視，但不會發布。

## 指令

```bash
skillshare hooks
skillshare hooks list --json
skillshare hooks add check --file ./check.yaml
skillshare hooks edit check --file ./updated-check.yaml --sync
skillshare hooks import --from claude --json
skillshare hooks import imported --from claude --file ./settings.json --dry-run
skillshare hooks disable check --sync
skillshare hooks enable check --sync
skillshare hooks sync --dry-run --json
skillshare hooks sync
skillshare hooks sync check --replace --dry-run
skillshare hooks sync check lint --replace --dry-run
skillshare hooks sync --trust -g
skillshare hooks sync --trust --yes -g
skillshare hooks sync --trust --yes --json -g
skillshare sync hooks --dry-run --json
skillshare sync hooks
skillshare hooks remove check --sync
skillshare hooks remove check --keep-files
skillshare hooks restore BACKUP_ID --dry-run
skillshare hooks restore BACKUP_ID
skillshare hooks external
skillshare hooks external add --command '*/moshi-hook *' --dry-run
skillshare hooks external remove --file 'moshi-hooks*'
skillshare hooks blocked
skillshare hooks blocked add --command '*/pane-status.sh *' --dry-run
skillshare hooks blocked remove --command '*/pane-status.sh *'
```

沒有子指令時列出 entries。`add`／`edit` 從 `--file` 讀取 Entry JSON 或 YAML；匯入不指定名稱時列出候選項目（每個 Agent event 或檔案各一項），指定名稱才儲存。儲存匯入即原地接管讀到的註冊：下次同步直接 adopt，不需 `--replace`；沒匯入的 event 維持不受管理。直接從目標的原生目錄匯入（不帶 `--file`）時，單一檔案程式碼（Pi、Oh My Pi、Amp、OpenCode）和 Copilot hook 檔會在同步時寫入 `skillshare-NAME`，並在備份後移除匯入的原始檔案（同名的既有 `skillshare-NAME` 則原地接管，但輸出為目錄套件的 OpenCode v2 除外）；可透過 `hooks restore` 還原被移除的原始檔案，`--file` 匯入則只讀取指定檔案，不會移除。匯入只讀取設定或程式碼，不會執行。`hooks list` 也會列出 Agent 會載入、但匯入不會讀取的來源：Codex `config.toml` 裡的 inline `[hooks]`、OMP 的 `hooks/pre` 與 `hooks/post`、Droid 舊版的 `hooks/hooks.json`、project 裡 Claude 的 `settings.local.json`、Muse 的 `managed_hooks_path` 指向的 managed 檔案、`worker.ts` 或 `src/worker.ts`（`.tsx` 也算）中帶有 hook 的 Pi Roam 外掛資料夾，以及 Git config 的 hook。這些來源顯示為 `left as is` 而不是 `not managed`，在 `--json` 中帶有 `"importable": false`，Dashboard 也只列出、不提供「檢視」按鈕。新增、編輯、匯入、啟用、停用與移除預設只儲存來源，加入 `--sync` 才同步。同步與還原會重新預覽。Dashboard 中位於 **誰在寫 hook** 底下的「目標裡的 hook」對話框（有可列出的 hook 或忽略規則時才會出現）打開時不會預先勾選任何 hook，要匯入的自己勾選；它也能直接修改或移除 Agent 設定檔裡還沒匯入的 hook（hook 是設定的 Agent 都可以：存在同一個設定檔的 event（Claude、Codex、Gemini、Cursor、Qwen、Muse，以及 Droid 的 `hooks.json`）、Antigravity 的具名區塊，或 Copilot 的 hook 檔，移除時會刪掉那個檔案；程式碼形式的 hook（Pi、Oh My Pi、Amp、OpenCode）要先匯入；Pi Roam 外掛資料夾只會顯示）。寫入前會顯示檔案差異並備份，該 hook 維持不受管理。

| Option | Meaning |
|---|---|
| `--file PATH` | Entry JSON/YAML；匯入時為原生設定或程式碼。搭配 `external` 或 `blocked`：hook 檔案或資料夾的名稱，而不是路徑 |
| `--command PATTERN` | 搭配 `external` 或 `blocked`：hook 的指令。參見[下方說明](#external) |
| `--from AGENT` | `codex-2` 等帳號 target 也可使用。  原生 Agent 格式或要讀取的 Agent |
| `--sync` | 儲存並同步 |
| `--keep-files` | 搭配 `remove`：停止管理該 hook，並讓它的原生項目維持原樣。不可與 `--sync` 併用。參見[下方說明](#stop-managing-a-hook) |
| `--replace` | 明確取代既有來源 entry 或該 entry 衝突的原生輸出。`hooks sync` 可同時指定多個名稱一併接管 |
| `--trust` | 僅用於 `hooks sync`：同時為 Skillshare 管理的 hooks 記錄 Codex 信任。見 [Codex 信任](#codex-trust) |
| `--yes`, `-y` | 與 `--trust` 一起使用：略過詢問並信任列出的 hooks。見 [Codex 信任](#codex-trust) |
| `--dry-run, -n` | 只預覽，不儲存或寫入 |
| `--json` | 結構化輸出 |
| `--revision ID` | 要求符合指定預覽 revision |
| `--global, -g` | 使用 global 設定 |
| `--project, -p` | 使用 project 設定 |

`hooks list --json` 顯示備份 ID 與完整目的地路徑。共用 settings／hooks 檔案的每個 `plan.changes` 條目會在 `commands` 中依事件列出該變更寫入的命令（若 entry 離開該檔案，則是它移除的命令），因此在該檔案中看到的命令可以追溯到所屬 entry。設定變動後，舊預覽失效；儲存或同步前須重新預覽。無效的 entry 不會讓列表失敗：`source.problems` 會列出它與錯誤訊息（Antigravity 的 hooks group 還會附上含改寫後事件的 `fix`），在所有問題修正或移除之前不會提供 `plan`。

## 停止管理某個 hook {#stop-managing-a-hook}

```bash
skillshare hooks remove check --keep-files
```

這會從來源移除 `check`，並忘記 Skillshare 為它寫入的原生註冊與檔案。Agent 檔案不會變動。之後這些項目就屬於你：同步不會再移除或更新它們，`hooks import` 也會再次列出它們（Pi Roam 外掛資料夾除外）。`--keep-files` 不可與 `--sync` 併用。Dashboard 的移除對話框在 Hooks 頁面與專案的 **Hooks** 分頁都提供 **停止管理**。**只從來源移除** 則不同：下次同步時，會從 Agent 檔案刪掉該 hook 的項目。

只會影響你移除它的那個範圍。停止管理 global hook 時，專案中同名的 hook 仍受管理，反之亦然。若要重新管理這些項目，請匯入它們。

## 其他工具安裝的 hook {#external}

有些工具會把自己的 hook 寫入 Agent 的檔案，並在每次升級時重寫。把它們列在 `hooks.external` 中，Skillshare 就不再建議管理它們：

```yaml
hooks:
  external:
    - command: '*/moshi-hook *'   # hooks in a settings file, matched by command
    - file: moshi-hooks*          # hook files or folders, matched by name
```

也可以在命令列新增和移除規則。請為模式加上引號，讓 shell 原樣傳遞 `*`：

```bash
skillshare hooks external add --command '*/moshi-hook *'   # 列出它會忽略的 hook，然後加入
skillshare hooks external                                  # 列出每條規則及其忽略的 hook
skillshare hooks external remove --command '*/moshi-hook *'
```

`add` 和 `remove` 支援用 `--dry-run` 預覽，也支援 `--json`。即使規則在這台機器上沒有符合任何 hook，`add` 也會寫入，因為該工具可能裝在別處；清單中已有的規則不會重複加入。`remove` 會拒絕清單中不存在的規則。`-p` 寫入 project 的設定。

`*` 符合任意一段字元，包含 `/` 與空白。`command` 規則符合設定檔裡的 hook，條件是該 hook 的每個 handler 執行的指令都與規則相符；同時帶有 prompt 或 HTTP handler 的 hook 仍不受管理。對 Copilot，`bash` 與 `powershell` 必須都符合；hook 檔是整份匯入的，所以只有檔案裡每個 hook 都符合時才算。`file` 規則符合的是程式碼檔（Pi、Oh My Pi、Amp、OpenCode）、OpenCode v2 套件資料夾、Pi Roam 外掛資料夾或 Copilot hook 檔的名稱，而不是路徑。`moshi-hooks*.ts` 只符合 `.ts` 檔案；`moshi-hooks*` 還會符合 `moshi-hooks-tui` 這樣的資料夾。

符合的 hook 在 `hooks list` 中顯示為 `external`，不帶 `!`。`--json` 把它們列在 `external` 而不是 `unmanaged` 之下，設定檔的項目還會在 `commands` 中列出每個 event 裡規則符合的指令。Dashboard 的 Hooks 頁面不會畫出它們。`hooks import` 不會提供它們。若仍要匯入這樣的檔案，請指定名稱：`hooks import moshi-hooks --from omp`。對於設定檔，請指定該 event 的候選項目，例如 `claude-stop`。只有在該 event 中不受管理的 hook 全都符合規則時才有效；否則該名稱指的是你自己的 hook 的候選項目，不包含該工具的 hook。規則只分類 Skillshare 沒有管理的 hook；已受管理的 hook 仍受管理。

該清單存放在設定中，因此對使用該設定的每台機器都生效。project 設定可以有自己的清單。global 清單也適用於 `hooks.projects` 的根目錄。

在 Dashboard 的 **目標裡的 hook** 對話框中，hook 上的 **忽略這個 hook**（隱藏圖示按鈕）會開啟一個對話框，列出這個 hook 的 Agent、檔案和指令，並建議一條規則：工具的檔名，或不限資料夾、不限參數的程式名稱。一個 event 有多個指令時，可以選要忽略哪一個。加入前會列出規則會忽略的每個 hook，加入後立即存進設定。在 Hooks 頁面上，**隱藏** 會為整個程式加入同一類規則。**忽略的 hook** 列出每條規則和它忽略的 hook；刪除規則前會先確認。

## 封鎖某個工具的 hook {#blocked}

有些工具每次啟動或更新時都會把自己的 hook 加回來。`hooks.blocked` 中的規則會讓每次同步再把它們移除：

```yaml
hooks:
  blocked:
    - command: '*/pane-status.sh *'   # hooks in a settings file, matched by command
    - file: pane-status*              # hook files or folders, matched by name
```

```bash
skillshare hooks blocked add --command '*/pane-status.sh *'   # 列出將被移除的內容，然後加入規則
skillshare hooks sync --dry-run                               # 完整預覽
skillshare hooks sync                                         # 移除它們，並備份每個檔案
skillshare hooks blocked                                      # 列出每條規則及其目前符合的 hook
skillshare hooks blocked remove --command '*/pane-status.sh *'
```

規則的比對方式與 [`hooks.external`](#external) 相同，`add` 和 `remove` 也支援同樣的 `--dry-run`、`--json`、`-g` 與 `-p`。加入規則只會修改設定；下一次同步才移除 hook。任何 Skillshare 設定所管理的 hook 都不會被規則移除。同時符合兩份清單的 hook 會被移除。

在執行多個指令的群組中，只有符合的指令會被移除。同步不會透過連結寫入、不會刪除資料夾，也不會編輯它只讀取的檔案，例如寫在 Codex 的 `config.toml` 中的 hook。位於這些地方的符合 hook 會保留：`hooks blocked` 會列出它並說明原因，同步預覽則將它顯示為 `inactive`。

刪除規則不會把 hook 帶回來。請用 `hooks restore` 從備份還原檔案，或讓該工具重新寫入。

v0.38.10 及更早版本不認得 `hooks.blocked`。它們會回報 hooks 設定無效，因此加入規則前，請先在共用該設定的每台機器上更新 Skillshare。

在 Dashboard 中，程式面板裡的 **封鎖**，或 **誰在寫 hook** 底下該程式旁的 **封鎖**，會先顯示將變更的檔案，再儲存規則並移除 hook。**取消封鎖**，或該處的 **允許**，會刪除該規則。如果只想移除 hook 而不加規則，請使用 **移除**：它會備份每個檔案，**還原** 會開啟該備份。

## 來源欄位

宣告放在目前 Skillshare 設定的 `hooks.entries`。名稱識別一個 entry；`bindings` 指定接收的 Agent 及其原生定義。空的 bindings 保留來源，但不發布。

```yaml
hooks:
  entries:
    check:
      description: Run the project's check after Claude finishes
      enabled: true
      bindings:
        claude:
          events:
            Stop:
              - hooks:
                  - type: command
                    command: "make check"
                    timeout: 120
```

傳給 `hooks add check --file check.yaml` 的檔案只包含 Entry 的 `description`、`enabled`、`bindings`，不包含 `hooks.entries` 外層。

Skillshare 以縮排的 block 格式寫入 `hooks` 區段；每次儲存也會把先前被擠成一行的 entry 展開。Hooks 頁的 **編輯 config.yaml** 按鈕會開啟「設定 → 檔案」並定位到 `hooks:` 區段；點擊 `hooks` 底下的欄位，右側面板會顯示說明。**美化** 會展開巢狀的單行區段，`targets: [claude, codex]` 這類短清單則保持一行。

| Option | Meaning |
|---|---|
| `description` | 可選描述 |
| `enabled` | 預設 true；false 保留來源，下次同步移除未被修改的自有輸出 |
| `bindings` | Agent ID 到原生 binding 的對應 |
| `bindings.AGENT.events` | command／設定型 Agent 的原生 event map |
| `bindings.AGENT.code` | Pi、Pi Roam、OMP、Amp、OpenCode 的原生 extension/plugin 程式碼 |
| `bindings.AGENT.codeFile` | 取代 `code`：相對於 config 所在資料夾的路徑，檔案內容作為 `code` 使用，每次讀取 config 時重新讀取；路徑必須位於該資料夾內 |
| `bindings.AGENT.files` | 可選 UTF-8 腳本檔，以相對檔名為 key；值為檔案內容，或依 `codeFile` 相同規則讀取的 `{from: path}` |

Agent ID 為 `claude`、`codex`、`gemini`、`copilot`、`cursor`、`droid`、`qwen`、`antigravity`、`muse`、`pi`、`pi-roam`、`omp`、`amp`、`opencode`、`git`；`factory` 是 `droid` 的別名，`antigravity-cli` 與 `agy` 是 `antigravity` 的別名。event、matcher、handler type、command、timeout 單位與 payload 均保留原生格式，不自動跨 Agent 轉換。event 名稱會對照各 command Agent 文件列出的事件檢查：未知名稱（例如拼錯的 `Stopp`）在預覽與 plan 的 `warnings` 中顯示警告，但不阻擋同步，因為 Agent 會陸續新增事件。Pi、Pi Roam、OMP、Amp、OpenCode 的程式碼不檢查。Pi、Pi Roam、OMP、Amp、OpenCode 的程式碼與 imports 須符合已安裝版本；發布至獨立的 `skillshare-NAME.ts` 檔案（OpenCode v1）、OpenCode v2 目錄套件或 [Pi Roam 外掛資料夾](#pi-roam)，不產生共用執行引擎。

較長的程式碼與腳本可以用 `codeFile` 或 `files` 的 `{from: path}` 從獨立檔案讀取。路徑以持有該 entry 的 config 所在資料夾為準（專案是 `.skillshare/`，global 的 `hooks.projects` 則是 global config 資料夾）；`hooks add|edit --file` 也以選定的 config 為準，而非 entry 檔案所在位置。路徑必須位於該資料夾內，不能經過 symlink；檔案不存在會讓該 entry 無效：`hooks list` 與 dashboard 仍會列出它，但在修正或移除之前，hooks 寫入與 `sync --all` 都會停止，與其他無效 entry 相同。每次讀取 config 都會重新讀取檔案，預覽後內容有變更就會拒絕套用。

儲存 entry 會保留參照；在 dashboard 編輯程式碼或腳本則改為 inline 儲存。JSON（`hooks list --json`、Web API）同時包含 `code`／`files` 的內容及 `codeFile`／`filesFrom` 參照；一起傳回時，內容必須與檔案目前內容一致。Entry JSON 的 `files` 值也接受 `{"from": path}`。

```yaml
hooks:
  entries:
    lint:
      bindings:
        pi:
          codeFile: hooks/lint.pi.ts
        cursor:
          events:
            afterFileEdit:
              - command: .cursor/hooks/skillshare/lint/lint.sh
          files:
            lint.sh: { from: hooks/lint.sh }
```

### 與 hook 一起儲存的腳本 {#files}

指令型 Agent 的 `files` 會寫入它的 `hooks/skillshare/<entry>/` 資料夾。在指令中需要填該資料夾的位置寫 `{files}`，同步時會為每個 Agent、每台機器填入實際值：

```yaml
hooks:
  entries:
    lint:
      bindings:
        claude:
          events:
            PostToolUse:
              - matcher: Edit|Write
                hooks:
                  - type: command
                    command: sh {files}/lint.sh
          files:
            lint.sh: |
              #!/bin/sh
              npm run lint >&2 || exit 2
```

在專案中，這個路徑絕不會寫出你機器上的位置：它以 Agent 自己的專案變數（例如 `$CLAUDE_PROJECT_DIR`）開頭，Codex 則從儲存庫根目錄起算，其他從專案資料夾起算。你 commit 的檔案在每台機器上都能用。只有帶 `files` 的 binding 才會取代 `{files}`；直接寫出該資料夾的指令照常可用。Git 請參見 [Git hooks](#git-hooks)。

v0.38.10 及更早版本只為 Git 取代 `{files}`。共用同一份設定但執行不同版本的機器會輪流改寫這類指令，因此請先全部更新。

### Pi Roam code bindings {#pi-roam}

Pi Roam（1.12 或更新版本）從外掛執行 hook：外掛是一個資料夾，內含 `plugin.json` 和加入 harness extension 的 `worker.ts`。將 `worker.ts` 以 `bindings.pi-roam.code` 提供，Skillshare 就會寫入整個資料夾 `~/.config/pi/plugins/skillshare-NAME/`（在 Linux 上若有設定 `$XDG_CONFIG_HOME`，則為 `$XDG_CONFIG_HOME/pi/plugins/`）：

| 檔案 | 內容 |
|---|---|
| `worker.ts` | 你的程式碼，原樣寫入 |
| `plugin.json` | 外掛的 name、title 和 description |
| `plugin.ts` | 匯出 `hookPlugin`（外掛自己的名稱），供 `worker.ts` 匯入 |

```yaml
hooks:
  entries:
    no-rm-rf:
      bindings:
        pi-roam:
          code: |
            import { contribute, defineFacet } from "@earendil-works/pi-roam/v1";
            import { defineExtension, hook, ToolTask } from "@earendil-works/pi-roam/v1/worker";
            import { HarnessPlugins } from "@earendil-works/pi-roam/v1/worker/harness";
            import { hookPlugin } from "./plugin.ts";

            const id = hookPlugin.id("hooks");

            export default defineFacet((host) => {
              contribute(host, id, (self) => {
                self.contribute(HarnessPlugins, [
                  defineExtension({
                    name: id,
                    hooks: [
                      hook(ToolTask, {
                        beforeTool: (call) =>
                          call.name === "bash" && String(call.arguments.command).includes("rm -rf")
                            ? { block: "rm -rf is not allowed" }
                            : undefined,
                      }),
                    ],
                  }),
                ]);
              });
            });
```

請像上例一樣從 `hookPlugin` 取得 id：如果外掛的 id 已被其他外掛使用，Pi Roam 會略過該外掛。其他 hook 請參見它的 [harness 指南](https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md)。

執行中的 Pi Roam 會保留已載入的外掛。同步後，請在 Pi Roam 按 **Apply** 或執行 `pi-roam apply`；Skillshare 不會重新啟動它，也不會檢查程式碼能否編譯。Pi Roam 為整台機器載入這些外掛，沒有依專案區分的外掛，因此這個 binding 在專案模式、`hooks.projects` 底下和帳號上會被拒絕。

共用這份設定的每台機器都需要認得 `pi-roam` 的 Skillshare 版本：舊版會回報不支援的 Agent，且不會同步任何 hook。要找回已移除的 hook，請重新新增；每份備份只還原資料夾中的一個檔案，而不是整個外掛。

Skillshare 只寫入 hook 的 `worker.ts`。另外帶有頁面、儲存資料或核准提示的外掛是完整外掛：請用 [`plugin add`](./plugin.md#pi-roam) 安裝。你自己建立的外掛資料夾，如果其 worker 檔案加入了 hook，會出現在 `hooks list` 中，且永遠不會被匯入或移除。

### Oh My Pi code bindings {#omp}

`bindings.omp.code` 請使用已安裝 OMP 版本的 extension API。Skillshare 會原封不動複製原始碼；不會轉換 shell 事件，也不會執行 extension 來驗證。OMP 沒有 project 信任提示，因此同步後的 project extension 可能在下次 OMP 啟動時執行。

OMP 的 `hooks/pre` 與 `hooks/post` factory 仍是額外的未管理來源。它們會被列出，但不會匯入 `extensions`，以免同一個 factory 被載入兩次。直接從目標目錄（不帶 `--file`）匯入既有的獨立 extension 會接管該檔案：下次同步寫入 `skillshare-NAME.ts` 並在備份後刪除原始檔案（同名的 `skillshare-NAME.ts` 則原地接管），可透過 `hooks restore` 還原原始檔案；使用 `--file` 匯入則不會刪除原檔案。

Pi 與 OMP 都遵循 `PI_CODING_AGENT_DIR`。如果 binding 解析到同一個輸出檔案，Skillshare 會在寫入前擋下 plan。同時管理兩者時，請使用各自明確的帳號目錄。

command binding 的腳本位於 Agent 設定目錄的 `hooks/skillshare/NAME/`，command 保留你提供的原生 macro 或明確路徑。請在預覽確認完整路徑。 global binding 也可以使用在 `targets` 下宣告的帳號 target 名稱。

## 原生目的地 {#native-destinations}

| Agent | Global | Project | Format |
|---|---|---|---|
| Git | `$XDG_CONFIG_HOME/git/skillshare/hooks.gitconfig` | `<git-common-dir>/skillshare/hooks.gitconfig` | Git 2.54+ `hook.<name>` |
| [Claude Code](https://code.claude.com/docs/en/hooks) | `~/.claude/settings.json` | `.claude/settings.json` | `hooks` event map with matcher groups |
| [Codex](https://learn.chatgpt.com/docs/hooks) | `~/.codex/hooks.json` | `.codex/hooks.json` | Wrapped `hooks` event map |
| [Gemini CLI](https://geminicli.com/docs/hooks/reference/) | `~/.gemini/settings.json` | `.gemini/settings.json` | `hooks` event map |
| [Copilot CLI](https://docs.github.com/en/copilot/reference/hooks-reference) | `~/.copilot/hooks/skillshare-NAME.json` | `.github/hooks/skillshare-NAME.json` | Version 1, `hooks` event map |
| [Cursor](https://cursor.com/docs/hooks) | `~/.cursor/hooks.json` | `.cursor/hooks.json` | Version 1, native lowerCamelCase events |
| [Factory Droid](https://docs.factory.com/harness/hooks) | `~/.factory/hooks.json` | `.factory/hooks.json` | Unwrapped event map |
| [Qwen Code](https://qwenlm.github.io/qwen-code-docs/en/users/features/hooks/) | `~/.qwen/settings.json` | `.qwen/settings.json` | `hooks` event map |
| [Antigravity](https://antigravity.google/docs/hooks) | `~/.gemini/config/hooks.json` | `.agents/hooks.json` | 具名 hook block，每個 hook 一個 |
| [Muse Code](https://meta-models.github.io/muse-code-sdk/1.4/guides/extend/hooks/) | `$XDG_CONFIG_HOME/muse/settings.json`（預設 `~/.config/muse/…`） | `.muse/hooks.json` | `hooks` event map，附 matcher group |
| [Pi](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/extensions.md) | `~/.pi/agent/extensions/skillshare-NAME.ts` | `.pi/extensions/skillshare-NAME.ts` | Native extension code |
| [Pi Roam](https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md) | `~/.config/pi/plugins/skillshare-NAME/`（Linux：有設定 `$XDG_CONFIG_HOME` 時為 `$XDG_CONFIG_HOME/pi/plugins/…`） | 無 | 含 `worker.ts` 的外掛資料夾（見上文） |
| [Oh My Pi](https://github.com/can1357/oh-my-pi/blob/v18.6.1/docs/extensions.md) | `~/.omp/agent/extensions/skillshare-NAME.ts` | `.omp/extensions/skillshare-NAME.ts` | Native OMP extension code |
| [Amp](https://ampcode.com/docs/plugin-api) | `~/.config/amp/plugins/skillshare-NAME.ts` | `.amp/plugins/skillshare-NAME.ts` | Native plugin code |
| [OpenCode](https://opencode.ai/docs/plugins/) | `~/.config/opencode/plugins/skillshare-NAME[.ts]` | `.opencode/plugins/skillshare-NAME[.ts]` | v1 file; v2 directory package (see below) |

global scope 使用原生設定目錄的環境變數 override，但指向帳號 `config_dir` 時除外；專案同步會將原生 hook 檔案寫入專案目錄。確認 `--trust` 後，信任會另外寫入各個已驗證的 Codex 帳號目錄。Codex inline TOML 等其他來源仍獨立存在。Antigravity 與其 CLI（`agy`）讀取同一份 `hooks.json`；每個 hook 是一個以其名稱命名的 block，匯入時保留原名。只有 `PreToolUse` 與 `PostToolUse` 使用 matcher group（`matcher` 加上 `hooks` 清單），其他事件直接列出 handler。其他事件底下若有 `hooks` group，Antigravity 會忽略整份檔案，因此這樣的 entry 會被視為錯誤。`hooks list` 與 dashboard 仍會列出它並標示需要修正，附上改成直接列出 handler 的寫法；dashboard 會在你確認後套用這個修正。在修正或移除這個 entry 之前，所有 hooks 寫入與 `sync --all` 都會停止，目標檔維持不變。CLI 的 `~/.gemini/antigravity-cli/settings.json` 中的 hooks 保持獨立。Droid 發布獨立 hooks 檔會影響原生載入來源，請先檢查既有 inline hooks。Muse Code 把使用者 hooks 放在 `settings.json` 中，與它的 MCP 伺服器和自己的 `hooks.state` 同處一處，這兩者維持不變。Muse 會拒絕沒有 `schema_version` 的設定檔，因此同步會替缺少它的檔案加上 `"schema_version": 1`。Muse 會略過帶有未列出欄位的 handler，欄位型別錯誤時則會忽略該檔案中的所有 hook，因此這樣的 binding 會回報錯誤：handler 可使用 `type: command`、`command` 或 `commandWindows`（也可寫成 `command_windows`）、以秒為單位的整數 `timeout`、`statusMessage`、`async`、`onFailure`、`outputCapabilities`、`silent`，以及 `PreToolUse`、`PermissionRequest` 與 `PostToolUse` 上的 `if`。`UserPromptSubmit` 與 `Stop` 不接受 matcher。Muse 在工作階段開始時載入 hooks，專案 hooks 只在受信任的資料夾中載入。Copilot 只在受信任的資料夾中載入 `.github/hooks` 的專案 hooks。


Droid 有有效 inline hooks 時，同步會拒絕建立獨立檔案。先匯入並檢查，移除原 inline hooks 後再同步。

## 某個 Agent 的另一個帳號 {#accounts}

宣告了 `agent` 與 `config_dir` 的 target 可以用自己的名稱接收 hooks。Claude、Codex、Pi、OMP 與 Muse 帳號使用其 Agent 的原生 binding 格式。`git` 這個 key 永遠代表 Git config hooks，名為 `git` 的帳號不會收到 hooks；只要有 entry 使用 `git` binding，計畫就會顯示警告；請改用其他名稱。

```yaml
targets:
  codex-2:
    agent: codex
    config_dir: ~/.codex-2
    skills: {enabled: false}
hooks:
  entries:
    check:
      bindings:
        codex-2:
          events:
            Stop:
              - hooks:
                  - type: command
                    command: "echo checked"
```

| 帳號的 Agent | 原生目的地 |
|---|---|
| `claude` | `<config_dir>/settings.json` |
| `codex` | `<config_dir>/hooks.json` |
| `pi` | `<config_dir>/extensions/skillshare-NAME.ts` |
| `omp` | `<config_dir>/extensions/skillshare-NAME.ts` |
| `muse` | `<config_dir>/settings.json` |

command 腳本寫入 `<config_dir>/hooks/skillshare/NAME/`。帳號僅用於 global 設定；project 設定與 `hooks.projects` 應綁定 Agent 本身，因為所有帳號都會讀取相同的專案檔案。`config_dir` 不存在時會警告並跳過，不會建立帳號目錄。

當 `CODEX_HOME`、`CLAUDE_CONFIG_DIR` 或 `PI_CODING_AGENT_DIR` 指向已宣告帳號的目錄時，一般 Agent binding 使用內建預設目錄，plan 會顯示警告。各帳號仍使用自己的 `config_dir`，其他 override 保留現有行為。Muse 沒有自己的變數：當 `XDG_CONFIG_HOME` 使 `$XDG_CONFIG_HOME/muse` 成為某個帳號的 `config_dir` 時，一般的 `muse` binding 會寫入該帳號的 `settings.json`，因此請在不是這種情況的 shell 中執行 skillshare。包括 symlink 在內，解析為同一目錄的兩個 binding key 不能在一次同步中寫入。

如果 target 已移除、目錄移動或帳號目錄不存在，已管理的輸出及其所有權記錄會保留，並顯示警告。恢復 target 或目錄即可繼續管理。若要釋放某個項目暫存的所有權而不修改檔案，請先預覽再執行 `skillshare hooks sync NAME --replace -g`。移除 target 時若 binding 仍使用該名稱會顯示警告；下次 hooks 同步前也要移除這些 binding。

用 `skillshare hooks import --from codex-2 -g --json` 從帳號匯入。Dashboard 顯示 **codex-2 (Codex)**，並使用 Codex 的事件與編輯器。每個 Codex 目錄都需要在 `/hooks` 中個別審核並信任變更的 hooks；除非傳入 `--trust`，同步不會修改信任或執行 hooks。

### Codex 信任 {#codex-trust}

Codex 只執行已信任的使用者層級 hook，並把信任記錄在同一目錄的 `config.toml`：`hooks.state."<hooks.json>:<event>:<group>:<handler>".trusted_hash`。鍵是 hook 的位置，因此 Skillshare 新增或移動的 hook 一開始都未受信任，`codex exec` 會略過它。移除或重新排列 hook 等變更使其他 hook 的位置改變時，Skillshare 會提醒你需要重新信任。

```bash
skillshare hooks sync --trust -g
skillshare hooks sync --trust --yes -g
skillshare hooks sync --trust --yes --json -g
```

`--trust` 先像一般同步一樣寫入 hook 檔案。接著它在 Skillshare 管理的每個 Codex 目錄（包含帳號目錄）中，向 Codex 詢問 Skillshare 擁有的 hooks 裡有哪些需要信任。它透過 `codex app-server` 取得每個 hook 的 hash，與 `/hooks` 審核使用相同的呼叫，因此 `codex` 必須在 `PATH` 上。Skillshare 自己不計算 hash。

已經信任的 hook 會回報為 `unchanged`，不需回答。如果 hook 是新的，或在信任之後 command 有變動，指令會列出這些 hooks 及其 command，並只詢問一次。沒有需要信任的 hook 時不會詢問。

```
Codex trust
  stop  needs trust  codex  /home/me/.codex/hooks.json:stop:1:0
  /usr/local/bin/notify-done

? Trust 1 hook in Codex?  Yes  No
```

確認之後：

```
Codex trust
✓ stop  trusted  codex  /home/me/.codex/hooks.json:stop:1:0
```

`--yes`（`-y`）會略過詢問。Codex 的審核存在的原因，是讓人在 command 執行之前看到它。沒有終端機且沒有 `--yes` 時，不會信任任何 hook：指令會列出這些 hooks，並以提到 `--yes` 的錯誤結束。`--json` 同樣不會詢問：沒有 `--yes` 時，它把這些 hooks 輸出為 `needed`，並以非零狀態結束。專案 JSON 的 `codexTrustError` 會說明原因，每個 hook 的 `home` 是寫入目錄。`--yes` 只能與 `--trust` 一起使用。`--json` 輸出包含 `codexTrust` 清單。每一項有 `target`、`entry`、`key`、`command`、`action`（`needed`、`trusted` 或 `unchanged`），為 true 時還有 `disabled`。

只寫入 `trusted_hash`，而且只會新增。你在 Codex 中停用的 hook 維持停用並會被回報。`enabled`、`config.toml` 的其餘部分，以及不屬於 Skillshare 的 hooks 都不會更動。hook 移動或刪除後，舊項目仍留在 `config.toml` 中。它只會對應到該位置上 event、matcher 與 handler 都相同的 hook，因此不會讓另一個 hook 變成已信任。

`codex` 不在 `PATH` 上或 Codex 失敗時，hook 檔案仍會寫入，指令以 "hook files were written, but Codex trust was not recorded" 失敗。有多個 Codex home 時，Codex 無法列出或寫入失敗的 home 不會中止其他 home：錯誤會列出已記錄與未記錄的 home。不帶 `--trust` 的 `hooks sync` 不會啟動 Codex，也不會改變信任。`hooks sync -p --trust` 核對目前專案的命令，將信任寫入各使用者的 Codex home，不變更資料夾信任。無法驗證的帳號會跳過；若部分完成則以非零狀態結束。`sync hooks` 和 `hooks list` 不支援 `--trust`。`hooks.projects` 寫入專案的 hook 不在其列，請在 Codex 的 `/hooks` 中信任。Dashboard 的 Hooks 頁面（全域及專案模式）有相同的操作：它列出需要信任的 hooks 及其 command，只有在你於對話框中確認後才記錄信任。

## Git hooks {#git-hooks}

`bindings.git.commands` 宣告 Git 2.54+ 的具名 config hook。每個名稱包含
`events: [pre-commit]`、單行 `command` 與選用 `parallel`（Git 2.55+）。
名稱不能是 Git event 名，以字母或數字開頭，只含字母、數字、`_`、`-`、`.`，
最多 128 字元，不含 `..`，也不能以 `.` 結尾。同一目標的已啟用 entry 名稱重複會衝突。
未知 event 只警告。Dashboard 使用 YAML 編輯整個 Git binding；順序按 entry 名再按 hook 名排序。

Git 會把 event 參數附加到 command，並向每個 hook 提供完整 stdin。
複合 shell 邏輯放在 UTF-8 `files`，用 `command: "{files}/check.sh"` 引用。
`{files}` 展開為各機器上帶引號的絕對 helper 路徑；檔案以 LF 與可執行權限產生。
以 `fi`、`done`、`esac`、`}`、`)` 結尾的 command 會遭拒。

global 輸出為 `$XDG_CONFIG_HOME/git/skillshare/hooks.gitconfig`（預設 `~/.config/git/…`）。
include 寫入目標依序為絕對路徑 `GIT_CONFIG_GLOBAL`、既有 `~/.gitconfig`、
既有 XDG `git/config`、新建 `~/.gitconfig`。project 輸出為
`<git-common-dir>/skillshare/hooks.gitconfig`，由 common `config` 引入。
linked worktree 共用目標，每個 common directory 只宣告一個非 bare 儲存庫頂層 root。

只透過原生 lock 修改可寫的普通 config，不穿透 symlink 寫入。缺少 include 時顯示
**inactive** 與手動加入的確切行。舊 Git 同樣 inactive，不產生 fallback dispatcher。
缺少 Git 或 root 時略過輸出並保留所有權記錄。手動 include 與 includeIf 仍屬使用者所有，
不會擴大條件。conditional include 存在不代表已啟用。用 `hooks list -g --json` 的
`git`／`projectGit` 查看能力、include 與 `core.hooksPath`。

產生的檔案由 Skillshare 整體擁有。`--replace` 備份後重新產生整個檔案，覆蓋外部編輯。
同名外部 hook 只能在可寫普通目標 config 內取代；system／include 檔案衝突與其他 config
的有效所有權不能取代。`enabled=false` 只警告。preview 與 section backup 不含無關私密設定。
刪除或停用後的同步移除擁有的輸出與 include，保留手動 include 與無關設定。
restore 保留後來無關的編輯，不更改 source。Git binding 因共用檔案而拒絕 `--keep-files`。

移除設定過 Git hook 的 linked worktree 後，這些 hook 仍可能在儲存庫的其他 checkout 中執行，因此在這些 checkout 中，`hooks list -p` 與 `hooks sync -p` 會發出警告，指出產生的檔案與已不存在的 config。請先檢查該檔案，然後刪除它以停止這些 hook；如需保留，請在 entry 檔案中宣告所有要保留的 hook，再執行 `skillshare hooks add <name> -p --file <entry.yaml> --sync --replace`。如果 config 仍然存在，只是在目前環境看不到（例如沒有掛載進容器的 worktree），也會出現同樣的警告。這時請保留該檔案：刪除它會讓所有 checkout 的 hook 都停止。如果是移動了 worktree 或儲存庫，請改在新位置執行 `skillshare hooks sync <name> -p --replace`。

config hook 與 hookdir script 可能都執行；遷移前手動檢查重複。Git import、hookdir 辨識、
script mode、結構化 editor 與 doctor 留待後續 phase。產生 Windows 格式路徑，但 Windows 執行未驗證。

全域與專案命令也應使用不同的名稱，Git 會合併兩個作用域。位於未啟用父條件下的巢狀 include 同樣保留條件。無法讀取或巢狀過深的 include 宣告會阻止同步。

plan 保留實際的 `add`、`update`、`remove` 或 `unchanged` 動作，並透過 `inactiveReason` 另行回報無法執行的原因。已同步的 inactive 輸出不算待寫入的變更。

## 專案、衝突與復原

若 `hooks.projects` 列出的資料夾不存在，同步時會顯示路徑並略過該資料夾，不會建立它。其他專案和全域項目仍會同步。資料夾回到原路徑後，同步會恢復管理其中的項目。

global 設定的 `hooks.projects` 將絕對專案路徑對應到相同 Entry 格式的 `entries`，可在「專案 → Hooks」管理；在那裡按 **停止管理這裡的 hook** 會把該路徑從 `hooks.projects` 移除，下次同步時會刪掉 Skillshare 寫在其下的 hook。已有 `.skillshare/config.yaml` 的專案須使用 project scope；單一專案同步只處理該專案。

同步保留無關設定與非 Skillshare 管理的 hooks。內容相同不代表擁有權。自有輸出若被外部修改，停用、移除與還原也會回報衝突。若某個群組還包含你加入的 command，即使使用 `--replace` 仍是衝突，因為取代會刪除該 command；請把它移到獨立的群組。`--replace` 透過 command 辨識被修改的 hook，且其 matcher 相同或仍在原位置。若沒有相符的 command，則重新加入該 hook，並保留其他 hook，因為它們可能是你自己的；編輯過的副本請自行移除。明確取代僅作用於指定的 entry，只要還有其他 entry 衝突，同步就會被擋下。多個 hook 衝突時請一次列出全部名稱：`skillshare hooks sync NAME1 NAME2 --replace`。在 dashboard 的同步預覽中，衝突列的 **Take over native hooks** 會加入該 hook，**Take over the conflicting native hooks** 會加入所有可接管的衝突，一次同步就一併接管。預覽會列出完整動作與路徑。共用檔案的每一列 plan 會列出該 entry 新增（`+`）、更新（`~`）、移除（`−`）的 event，JSON plan 的 `events` 也有相同資訊。JSON plan 的 `commands` 列出每個 event 背後的 command：entry 寫入的 command，若 entry 離開該檔案，則是它移除的 command。`update` 表示該 entry 在檔案中仍有註冊，`remove` 表示完全離開該檔案。編輯會保留檔案原本的格式（精簡或縮排）；Skillshare 新增的 `hooks` key 在最後一個 hook 移除時一併移除。Skillshare 建立的檔案若已沒有其他內容就會刪除，連同它建立且已清空的資料夾；預覽會把這顯示為刪除檔案。原本就存在的檔案與資料夾，以及你加入的任何內容都會保留。

備份還原原生輸出並保留之後新增的無關內容，不改寫來源定義。使用「設定 → 備份 → Hooks」或 `hooks restore` 先預覽再還原。

**已同步**只表示 Skillshare 已寫入設定。請依 Agent 的原生流程重啟／重新載入；信任、啟用 hooks 及程式碼相容性由 Agent 控制。管理操作不執行 hook command，也不自動改變原生信任；只有在你要求時，[`--trust`](#codex-trust) 才會記錄 Codex 信任。


### OpenCode v2 目錄套件

Windows 上的 hook 版本探測會將 `opencode-ai`（較新 v1）和 `@opencode/cli`（v2）的標準 npm `.cmd` 啟動器直接解析為已安裝的 `bin/opencode.exe`，不使用 shell。不會推測或執行早期 v1 的 Node 啟動器或自訂批次包裝器。此類安裝請將 OpenCode 帳戶的 `cli` 設為已安裝的原生 `opencode.exe` 的絕對路徑（例如相符的 `opencode-windows-x64-baseline` 套件內的 `bin/opencode.exe`），或將其目錄放在 `PATH` 最前面。Skillshare 不執行 postinstall 腳本，也不修復缺少的二進位檔。

Skillshare 只探測 `opencode --version`（或帳戶的 `cli`）。[`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli) 可以在這台機器上指定另一個 CLI；`opencode` 不在 `PATH` 上時，Skillshare 會向 OpenCode Desktop 內附的 CLI 查詢版本。當無法偵測到版本時（二進位檔缺少、執行失敗，或回報的主要版本不是 1 或 2），只會略過 OpenCode 的 binding：預覽會顯示警告，現有的 OpenCode 輸出保持不變，其他所有 Agent 照常同步。v1 保留單一的 `.ts` 檔案。v2 寫入 `plugins/skillshare-NAME/index.ts` 和 `package.json`（宣告 `@opencode/plugin: ^2.0.0`），並將該目錄的 `file://` URL 加入 `opencode.json(c)` 的 `plugins` 中。專案 hook 使用 `.opencode/opencode.json(c)`。註解和無關的註冊保持不變。存在衝突的 JSON/JSONC 檔案，或 `OPENCODE_CONFIG`/`OPENCODE_CONFIG_CONTENT` 覆寫，會被 hooks 拒絕。`code` binding 在兩個版本上都依給定內容寫入；Skillshare 不檢查它是否符合 v1 或 v2 的外掛 API。

完整的 v2 套件請使用 `bindings.opencode.package` 取代 `code`/`codeFile`：這是一個從相對檔名到 UTF-8 內容的對應，其中包含 `package.json`。manifest 及其相依需求會原樣保留。允許巢狀檔案；路徑越界、符號連結、檔案與目錄衝突、`.git` 和 `node_modules` 都不屬於套件的內容。原生編輯器會將此檔案對應顯示為 JSON。server 進入點必須是帶有套件名稱的字串形式根匯出或 `./server` 匯出，或是慣例的根目錄 `server`/`index` 檔案（`.ts`、`.tsx`、`.js`）。條件式和後備式 server 匯出會被拒絕，而不是猜測。`package` binding 需要 OpenCode v2；在 v1 上會被略過並給出警告。

`hooks import --from opencode` 還會讀取原生 `plugins` 資料夾下的直接子套件目錄。不同於從目標目錄匯入單一檔案程式碼（會在備份後自動移除原始檔案），匯入套件目錄會將其原始碼檔案複製到 Skillshare 的命名輸出，並警告你在同步後手動移除原始目錄和註冊，以避免重複載入。已安裝的 `node_modules` 和 `.git` 不會匯入。包含無法讀取的檔案（例如符號連結）的套件會連同該問題一起列出；其他套件和單一檔案仍可匯入。在 OpenCode v1 上，`plugins` 下的目錄不會列為 hook。同步、編輯和移除使用與其他 hook 相同的擁有權檢查和備份；被外部編輯的套件檔案會產生衝突，而不是被覆蓋。

請在載入前自行準備宣告的相依套件；只要預覽會寫入套件檔案，就會提示這一點。Skillshare 從不執行外掛程式碼、安裝相依套件或將 v1 程式碼轉換為 v2。註冊並不能證明外掛已載入。由於兩種 API 不同，儀表板刻意不提供 OpenCode 入門程式碼。
