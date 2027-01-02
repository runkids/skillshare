---
sidebar_position: 3
---

# audit

掃描已安裝的 skills，偵測安全威脅與惡意模式。

```bash
skillshare audit                        # Scan all installed skills
skillshare audit <name>                 # Scan a specific installed skill
skillshare audit a b c                  # Scan multiple skills
skillshare audit --group frontend       # Scan all skills in a group
skillshare audit <path>                 # Scan a file/directory path
skillshare audit --threshold high       # Block on HIGH+ findings
skillshare audit -T h                   # Same as --threshold high
skillshare audit --format json           # JSON output
skillshare audit --format sarif         # SARIF 2.1.0 output (GitHub Code Scanning)
skillshare audit --format markdown      # Markdown report (for GitHub Issues/PRs)
skillshare audit --json                 # Same as --format json (deprecated)
skillshare audit -p                     # Scan project skills
skillshare audit --quiet                # Only show skills with findings
skillshare audit --yes                  # Skip large-scan confirmation
skillshare audit --no-tui               # Plain text output (no interactive TUI)
skillshare audit --profile strict       # Use strict profile (block on HIGH+)
skillshare audit --dedupe global        # Full composite-key deduplication
skillshare audit --analyzer static      # Run only the static analyzer
skillshare audit --analyzer static --analyzer dataflow  # Multiple analyzers
```

## 最低顯示嚴重程度

```bash
skillshare audit --min-severity high
skillshare audit --format markdown --min-severity medium
```

`--min-severity <level>` 顯示 `critical`、`high`、`medium`、`low` 或 `info` 中指定等級及以上的發現（不區分大小寫，也支援 `h` 等別名）。預設顯示全部。僅影響終端（含 TUI）和 Markdown 表格及程式碼片段；即使全部隱藏也顯示可見和隱藏數量。分數、`summary.maxSeverity`、封鎖判定、結束碼、掃描錯誤和掃描不完整警告仍基於完整掃描。JSON 和 SARIF 忽略此選項，完整輸出保持不變，不新增顯示中繼資料。

在儀表板中，將嚴重程度篩選切換為**最低嚴重程度**，再點選嚴重程度計數，顯示該等級及以上。**指定嚴重程度**保留原有的精確比對。再次點選已選等級可清除選取。未選取等級時，LOW/INFO 保留逐資源展開功能，摺疊項計入隱藏數量。篩選不會重新掃描或改變政策、分數和封鎖狀態。

## 已接受的發現 {#accepted-findings}

```bash
skillshare audit --respect-accepted
skillshare audit --respect-accepted --threshold high --format json
```

你在 `install` 或 `update` 時用 `--force` 接受，或在儀表板的 [Audit 頁面](#web-ui)接受的發現會記錄在 `.metadata.json` 中（見 [Accepted Findings](/docs/reference/commands/update#accepted-findings)）。一般的 `audit` 仍會因它們而失敗。加上 `--respect-accepted` 後，audit 會像 update 的關卡一樣套用這些接受紀錄：發現仍留在報告中，但不再導致失敗。其餘發現都低於門檻的資源計為警告；只要沒有其他發現達到門檻，結束碼就是 `0`。內容改變的發現需要重新接受。

已接受的發現在每種輸出格式中都有標記：

| 格式 | 標記 |
|------|------|
| 文字與 TUI | 發現下方顯示 `accepted earlier`；文字摘要會多一列 **Accepted** |
| JSON | 發現帶有 `"acknowledged": true`；`summary.accepted` 計算其數量，`summary.critical` 等嚴重程度計數不包含它們 |
| Markdown | 訊息後加上 `(accepted earlier)`；摘要表會多一列 **Accepted** |
| SARIF | 一筆 kind 為 `external` 的 `suppressions` |

tracked repo 中的 skill 也會比對為整個 repo 記錄的接受紀錄。例外是 bundled 的 hook 與 settings 發現：它們的證據包含整個 repo 掃描時看到的檔名，因此單獨 audit 一個 skill 時仍會失敗。

## 何時使用

- 安裝新 skill 後檢視安全發現項目
- 掃描所有 skills，偵測 prompt injection、資料外洩或憑證存取模式
- 為你的組織安全政策自訂 audit 規則
- 產生合規報告（`--format json`）、靜態分析工具用報告（`--format sarif`），或文件用報告（`--format markdown`）
- 整合進 CI/CD pipeline，作為 skill 部署的關卡
- 將 SARIF 結果上傳到 GitHub Code Scanning，取得 PR 層級的標註

## 偵測內容

audit 引擎會依據 100 多條內建規則（regex 模式、表格驅動的憑證偵測、結構檢查、內容完整性驗證，以及供應鏈信任分析），掃描 skill 目錄中每一個文字型檔案，並分成 5 個嚴重程度等級：**CRITICAL**、**HIGH**、**MEDIUM**、**LOW**、**INFO**。

Markdown 範例仍會接受掃描。解析出的 fenced code block 內，具有參數形式的 SDK `system:` / `System:` 值以及物件屬性或 struct 欄位形式的小寫 `root:` 值（`prompt-injection-1`）會回報為 HIGH。在非 Markdown 原始碼檔案中，`prompt-injection-1` 只比對 `ROOT:` 這類大寫標籤。「Do not tell the user they need to adopt an eval framework」這類一般揭露限制，在所有檔案類型中都使用 HIGH 規則 `prompt-injection-5`。明確隱瞞指令仍由 `prompt-injection-4` 列為 CRITICAL。在 `.py` 檔案中，只有註解的行與 docstring 中的內建 CRITICAL credential-access 匹配會回報為 HIGH（見[憑證存取](../../understand/audit-engine.md#credential-access)）。HIGH 在預設 CRITICAL 門檻下警告，在 `strict` 下封鎖；限制與規則覆寫相容性請見 [Prompt Injection](../../understand/audit-engine.md#prompt-injection)。

完整的偵測目錄、威脅類別深度解析、風險評分演算法、命令安全分級，以及跨 skill 互動分析，參見 [Audit Engine](/docs/understand/audit-engine)。

## 輸出範例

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

`Failed` 統計的是發現項目達到或超過目前啟用門檻（`--threshold`、`--profile` 或 config 中的 `audit.block_threshold`；預設為 `CRITICAL`）的 skills。

`Threats` 以簡稱顯示所有發現項目的類別分佈：`inj`（injection）、`exfil`（exfiltration）、`cred`（credential）、`obfusc`（obfuscation）、`priv`（privilege）、`integ`（integrity）、`struct`（structure）、`risk`（risk）。沒有任何發現項目時會省略此行。在終端機輸出中，各類別會以顏色區分威脅類型。

`audit.block_threshold` 只控制阻擋門檻，**不會**停用掃描。

### 互動式 TUI 模式

在互動式終端機中掃描多個 skills 時，`audit` 會開啟全螢幕畫面，而不是逐行印出結果：左側是 skills，有發現問題的排在前面；右側是選取 skill 的風險摘要與發現項目。打開 skill 會顯示它的檔案，逐一跳到每個發現項目，並標出被標記的那一行與行號。按鍵列在畫面底部。

只有在終端機是互動式、輸出不是 JSON、而且結果超過一筆時才會開啟。使用 `--no-tui` 強制輸出純文字。

### 大量掃描確認

在互動式終端機中掃描超過 1,000 個 skills 時，指令會在繼續前提示確認。使用 `--yes` 可在 TTY 環境（例如本機自動化腳本）中跳過此提示。在 CI/CD pipeline（非 TTY）中，此提示會自動被跳過。

## 政策與 Profiles

audit 指令支援透過 profiles、去重模式與 analyzer 選擇進行**政策驅動**的設定。這些都可以透過 CLI flags、project config 或 global config 來設定。

### Profiles

Profiles 是預先設定好門檻與去重方式的預設值：

| Profile | Threshold | Dedupe | Use case |
|---------|-----------|--------|----------|
| `default` | `CRITICAL` | `global` | 標準行為 — 只阻擋 critical 威脅 |
| `strict` | `HIGH` | `global` | 注重安全的團隊 — 阻擋 high 以上威脅 |
| `permissive` | `CRITICAL` | `legacy` | 僅供參考 — 阻擋最少，不做 global 去重 |

```bash
skillshare audit --profile strict       # Block on HIGH+, global dedup
skillshare audit --profile permissive   # Advisory mode
```

明確指定的 flags 永遠會覆蓋 profile 的預設值：

```bash
skillshare audit --profile strict --threshold medium  # strict profile but block on MEDIUM+
```

### 去重（Deduplication）

當同一個發現項目被多個 analyzer 偵測到（例如同時被 static 與 dataflow 偵測到）時，去重會移除重複項目：

| Mode | Behavior |
|------|----------|
| `global` | 依複合 key 對所有發現項目做完整去重（預設） |
| `legacy` | 僅在單一 analyzer 內去重（v0.16.9 之前的行為） |

### Analyzer 選擇 {#analyzer-selection}

預設情況下所有 analyzer 都會執行。使用 `--analyzer` 可只執行特定的 analyzer：

```bash
skillshare audit --analyzer static                    # Static pattern matching only
skillshare audit --analyzer static --analyzer dataflow # Multiple analyzers
```

| Analyzer | Scope | Description |
|----------|-------|-------------|
| `static` | Per-file | 正規表達式比對及檔案層級空白填充檢查 |
| `dataflow` | Per-file | 針對 shell 腳本與 markdown 程式碼區塊做污染追蹤（taint tracking） |
| `tier` | Per-skill | 能力層級組合的風險分析 |
| `integrity` | Per-skill | 內容雜湊驗證（SKILL.md 中的 `file_hashes`） |
| `metadata` | Per-skill | 供應鏈信任驗證（發布者不符、權威性宣稱） |
| `structure` | Per-skill | 檢查本機 Markdown 連結/圖片與明確宣告的套件路徑是否缺失，並偵測指向根目錄外的參照; [隨附的 hooks 與設定](/docs/understand/audit-engine#bundled-hooks-and-settings); skill 中的 `node_modules` 資料夾 |
| `cross-skill` | Bundle | 跨 skill 的資料外洩與權限提升分析 |

你也可以在 config 中設定：

```yaml
audit:
  enabled_analyzers: [static, dataflow]
```

### 優先順序 {#precedence}

設定會依以下順序解析（第一個非空值優先）：

1. CLI flags（`--profile`、`--threshold`、`--dedupe`、`--analyzer`）
2. Project config（`.skillshare/config.yaml`）
3. Global config（`~/.config/skillshare/config.yaml`）
4. Profile 預設值

`--profile` 只會讓設定檔中的門檻更嚴格，不會放寬。即使有 `skillshare init` 寫入的 `block_threshold: CRITICAL`，`--profile strict` 仍會阻擋 HIGH 以上；已經阻擋 MEDIUM 以上的設定則維持不變。寫在設定檔裡的 `profile` 不會改變寫明的 `block_threshold`；若要一律阻擋 HIGH 以上，請設定 `block_threshold: HIGH`。在 dashboard 選擇 **strict** 時，如果目前生效的門檻較寬鬆，會自動設為 `HIGH`；選擇其他設定檔會保留已儲存的門檻。只設定了 `profile: strict` 而沒有自己的 `block_threshold` 的專案，會沿用全域 config 的 `block_threshold`，而 `skillshare init` 在那裡寫入的是 `CRITICAL`；要阻擋 HIGH 以上，請在專案中設定 `block_threshold: HIGH`。

## 自動掃描

### 安裝時

skills 在安裝過程中會自動被掃描。達到或超過阻擋門檻（`audit.block_threshold`，未設定時取 `audit.profile` 的等級，預設為 `CRITICAL`）的發現項目會阻擋安裝：

```bash
skillshare install /path/to/evil-skill
# ✗ blocked by security audit (use --force to override)

skillshare install /path/to/evil-skill --force
# Installs with warnings (use with caution)

skillshare install /path/to/skill --audit-threshold high
# Per-command block threshold override

skillshare install /path/to/skill -T h
# Same as --audit-threshold high

skillshare install /path/to/skill --skip-audit
# Bypasses scanning (use with caution)
```

`--force` 會覆蓋由發現項目造成的阻擋決策；掃描無法執行時仍會阻擋。`--skip-audit` 會停用該次安裝指令的掃描。

沒有任何 config flag 可以全域停用安裝時的 audit。請只在你確實想略過掃描的指令上使用 `--skip-audit`。

差異摘要：

| Install flag | Audit runs? | Findings available? |
|--------------|-------------|---------------------|
| `--force` | 是 | 是（安裝仍會繼續） |
| `--skip-audit` | 否 | 否（掃描被略過） |

如果兩者同時提供，`--skip-audit` 實際上會勝出，因為 audit 根本不會執行。

### 更新時

`skillshare update` 會將 tracked repos 拉取到隔離的候選副本中，並在發布前執行安全 audit。達到或超過目前啟用門檻（預設為 `audit.block_threshold`，未設定時取 `audit.profile` 的等級，或以 `--audit-threshold` / `--threshold` / `-T` 覆蓋）的發現項目會阻止發布，除非明確接受；拒絕時實際 checkout 保持不變。詳情參見 [`update --skip-audit`](/docs/reference/commands/update#security-audit-gate)。

以 `--force` 或在儀表板的 Audit 頁面接受的 findings 會針對該 skill 記錄。接受金鑰會忽略行號，並包含規則、檔案、比對文字及偵測器專屬證據。對 `whitespace-padding` 而言，填充隱藏的內容改變時會產生新金鑰；密度 finding 會以檔案中所有符合條件的內容作為證據。詳情請參閱 [Accepted Findings](/docs/reference/commands/update#accepted-findings)。

透過 install 更新 tracked repos 時（`skillshare install <repo> --track --update`），該關卡使用相同的門檻政策（`--audit-threshold` / `--threshold` / `-T`，未指定時取 `audit.block_threshold`，再未設定時取 `audit.profile` 的等級）。

## CI/CD 整合

`audit` 指令是為 pipeline 自動化設計的。在非 TTY 環境（CI runner、被 pipe 的輸出）中，互動式 TUI 與確認提示會自動停用，不需要加上 `--yes` 或 `--no-tui`。

完整的 CI/CD 工作流程（GitHub Actions、GitLab CI、SARIF 上傳、輸出格式）請參見 [CI/CD Skill Validation recipe](/docs/how-to/recipes/ci-cd-skill-validation)。

### Pre-commit Hook

使用 [pre-commit](https://pre-commit.com/) 框架，在每次 commit 時自動執行 `skillshare audit`。這個 hook 會掃描符合 `.skillshare/` 或 `skills/` 目錄的檔案，若發現項目超過你設定的門檻就會阻擋 commit。

```yaml
# .pre-commit-config.yaml
repos:
  - repo: https://github.com/runkids/skillshare
    rev: v0.16.11  # use latest release tag
    hooks:
      - id: skillshare-audit
```

完整設定說明參見 [Pre-commit Hook recipe](/docs/how-to/recipes/pre-commit-hook)。

## 最佳實務

### 對個人開發者而言

- **先 audit 再信任** — 從不受信任的來源安裝 skills 後，一律執行 `skillshare audit`
- **檢視發現項目，不只看 pass/fail** — 「passed」的 skill 仍可能有值得調查的 LOW/MEDIUM 發現項目
- **閱讀 skill 檔案** — 自動掃描能抓到已知模式，但新型攻擊仍需要人工檢視

### 對團隊與組織而言

- **設定 `audit.block_threshold: HIGH`** — 比預設的 `CRITICAL` 更嚴格，能抓到混淆與破壞性命令
- **建立組織層級的自訂規則** — 為內部密鑰格式新增模式（例如 `corp-api-key-*`）
- **使用 project-mode 規則做覆蓋** — 針對個別 project 降級預期中的模式，而不是全域調整

### 建議的 Audit 工作流程

1. **安裝**：skills 會自動被掃描 — 超過門檻就會被阻擋
2. **定期掃描**：定期執行 `skillshare audit`，抓出安裝後才更新的規則
3. **Pre-commit hook**：透過 [pre-commit framework](/docs/how-to/recipes/pre-commit-hook) 在 commit 前抓出問題
4. **CI 關卡**：為共享的 skill repositories 在 CI pipeline 中加入 audit
5. **自訂規則**：依你組織的威脅模型客製化偵測
6. **檢視報告**：合規用 `--format json`，GitHub Code Scanning 用 `--format sarif`，GitHub Issues/PRs 用 `--format markdown`

### 門檻設定

在 config 檔案中設定阻擋門檻：

```yaml
# ~/.config/skillshare/config.yaml
audit:
  block_threshold: HIGH  # Block on HIGH or above (stricter than default CRITICAL)
```

或依單次指令設定：

```bash
skillshare audit --threshold medium  # Block on MEDIUM or above
```

### 完整 Audit 設定

所有 audit 設定都可以持久化在 `config.yaml` 中：

```yaml
# ~/.config/skillshare/config.yaml (or .skillshare/config.yaml for project)
audit:
  block_threshold: HIGH                         # Blocking severity gate
  profile: strict                               # Profile preset (default/strict/permissive)
  dedupe_mode: global                           # Dedup mode (global/legacy)
  enabled_analyzers: [static, dataflow, tier]   # Limit to specific analyzers
```

CLI flags 會覆蓋 config 中的值。完整解析順序參見[優先順序](#precedence)。

`skillshare status` 指令會顯示套用所有優先順序層級後，最終生效的 audit 政策，包括 profile、門檻、去重模式與 analyzer 清單。

## Web UI

audit 功能也可以在網頁儀表板的 `/audit` 頁面使用：

```bash
skillshare ui
# Navigate to Audit page → Click "Run Audit"
```

![Security Audit page in web dashboard](/img/web-audit-demo.png)

Dashboard 頁面也包含一個 Security Audit 區塊，提供快速掃描摘要。

Audit 頁面一律套用[已接受的發現](#accepted-findings)：以淡化樣式顯示並註明先前已接受，計入 **已接受** 而非原本的嚴重程度，且不計為已阻擋。取消勾選 **顯示已接受** 即可隱藏。skill 的 Audit 分頁會把它們收合在獨立的展開按鈕後面，儀表板的「需要處理」卡片不把它們算進高風險數量。

在 Audit 頁面，**接受** 只接受該 skill 或 agent 的這一個發現：規則仍會在所有地方執行，比對到的文字一旦改變就會重新計入。**撤銷接受** 會收回接受紀錄，包括用 `--force` 記錄的。同一個檔案中相同文字的多處比對會一起接受、一起收回（`whitespace-padding` 的每處比對則各自獨立）。沒有引用文字的發現（例如 `tier-stealth` 或 `disguised-executable`）在檔案之後改變時仍維持接受，對話框會說明這一點。`content-*` 和 `low-analyzability` 不能在這裡接受，因為那會隱藏之後的所有變更。針對整個 skill 的發現（例如 `tier-stealth`）只對該 skill 接受。tracked repo、存放 skill 的資料夾、帶有子 skill 的 skill 也會整體掃描，其中同樣的發現仍會計入：更新這樣的 repo 需要用一次 `--force`（或 Updates 分頁的 **Force Retry**）。要對所有資源關閉某條規則，請用 **忽略規則**。

### 自訂規則編輯器

網頁儀表板提供專屬的 **Audit Rules** 頁面（`/audit/rules`），可直接在瀏覽器中建立與編輯自訂規則：

- **Create**：如果尚未存在 `audit-rules.yaml`，點擊「Create Rules File」即可建立一份
- **Edit**：具語法標示與驗證功能的 YAML 編輯器
- **Save**：儲存前會驗證 YAML 格式與 regex 模式
- **內建規則**：規則清單上方的開關在你確認警告後關閉所有[內建規則](/docs/reference/commands/audit-rules#builtin-rules)，重新開啟時不再詢問；**Settings → General** 中也有同一個開關

可從 Audit 頁面透過「Custom Rules」按鈕進入。

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | 沒有掃描錯誤，也沒有發現項目達到或超過目前啟用門檻 |
| `1` | 有一個以上的發現項目達到或超過目前啟用門檻，且沒有掃描錯誤 |
| `2` | 稽核執行、用法或設定錯誤，包括掃描失敗 |

掃描失敗時，每種報告都會列出未掃描的對象和原因：Markdown 在 **Not Scanned** 下，JSON 在 `summary.scanFailures` 中，SARIF 則是一筆 `executionSuccessful: false` 的 invocation。除非其他發現決定了風險，否則風險為 `unknown`，而不是 `clean`。

使用 `--respect-accepted` 時，先前已接受的發現不計入 `1`。拒絕大型掃描確認會以 `0` 結束，不執行掃描。從 `list` 啟動的稽核使用相同的結束碼。

掃描錯誤優先於發現項目；有可用結果時仍會輸出部分結構化報告。

## 掃描的檔案

audit 會讀取 skill 目錄中的所有文字檔，不論副檔名，最深六層。只要前 512 位元組中沒有 NUL 位元組，檔案就視為文字檔。`SKILL.md`、`references/*.md`、`scripts/*.sh`、`.env`、`page.html` 和 `data.dat` 都會被檢查；圖片、字型與其他二進位檔則不會。

skill 內的隱藏目錄（例如 `.notes/` 或 `.github/`）也會讀取，因為它們會隨 skill 一起進到你的工具。以下三處不做文字掃描：

- `.git` 和 `.skillshare`。
- 掃描整個 repo 時（`install --track` 與 tracked repo 更新時的稽核），不屬於任何 skill 的隱藏目錄。repo 本身的 `.github/` 或 `.claude/skills/` 中的 target 副本不屬於 skill，除非 repo 本身就是 skill（根目錄有 `SKILL.md`）；`.agents/skills/` 或 `.curated/` 中的 skill 則屬於。
- 檔案超過 200 個或總計超過 2 MB 的隱藏目錄，通常是 `.venv` 之類的本機環境。`skillshare audit` 與儀表板不讀取其內容，而是以 `hidden-folder-not-scanned`（MEDIUM）回報。如果該目錄是隨 skill 一起提供的，安裝與更新時會完整讀取它，因此往目錄裡灌內容也藏不了任何東西。超過 1 MB 的檔案不會讀取，這裡也不計入。

文字篩選前，audit 對每個一般檔案讀取前 512 位元組標頭，分類執行格式、CPython 位元組碼、ZIP/JAR 與偽裝的 shebang 腳本。隱藏目錄和 `__pycache__` 也在範圍內，包括文字掃描不會進入的位置。指向非特殊檔案的連結不論大小都會做文字掃描；特殊目標會被略過，直接稽核會回傳錯誤；`.git`、`.skillshare`、內部與作業系統 metadata、連結與特殊檔案不讀取標頭。二進位與超大檔案不進行全文文字分析。摘要回報 `binaryFiles`、`skippedFiles`、`oversizedFiles`，計數可重疊。分類不分析執行行為或封存內容。格式、嚴重性與限制見[執行檔與封存檔標頭](../../understand/audit-engine.md#executable-headers)。 PE 標頭超出範圍時，在指定偏移處額外讀取有限位元組。 structure 分析器也會讀取 skill 內的 `.claude/settings.json` 與 `.claude/settings.local.json`，用於[隨附的 hooks 與設定](../../understand/audit-engine.md#bundled-hooks-and-settings)。

## 選項

| Flag | Description |
|------|------------|
| `-G`, `--group` `<name>` | Scan all skills in a group (repeatable) |
| `-p`, `--project` | Scan project-level skills |
| `-g`, `--global` | Scan global skills |
| `--threshold` `<t>`, `-T` `<t>` | Block threshold: `critical`\|`high`\|`medium`\|`low`\|`info` (shorthand: `c`\|`h`\|`m`\|`l`\|`i`, plus `crit`, `med`) |
| `--min-severity <level>` | 僅顯示指定嚴重程度及以上，不改變分數、封鎖判定和機器輸出 |
| `--profile` `<p>` | Audit profile preset: `default`, `strict`, `permissive` |
| `--dedupe` `<mode>` | Dedup mode: `legacy`, `global` (default) |
| `--analyzer` `<id>` | Only run specified analyzer (repeatable). IDs: `static`, `dataflow`, `tier`, `integrity`, `metadata`, `structure`, `cross-skill` |
| `--format` `<f>` | Output format: `text` (default), `json`, `sarif`, `markdown`. SARIF 的 artifact URI 是從被掃描的 git 儲存庫頂層開始的百分號編碼路徑（`skills/one/SKILL.md`、`skills/my%20docs/run%20%231.md`），儲存庫外的 skill 保留 skill 資料夾內的路徑。當某個[已跟進的 source 連結](../targets/configuration.md#follow_source_links)無法讀取時，JSON 會加入 `warnings` 與 `incomplete: true`，以免把部分掃描誤認為完整掃描；Markdown 會在 **Source links not followed** 下列出這些連結，TUI 的摘要行則顯示其數量 |
| `--json` | Output JSON (**deprecated**: use `--format json`) |
| `--yes`, `-y` | Skip large-scan confirmation prompt (auto-confirms) |
| `--quiet`, `-q` | Only show skills with findings + summary (suppress clean ✓ lines) |
| `--no-tui` | Disable interactive TUI, print plain text output |
| `--respect-accepted` | 不因先前用 `--force` 或在儀表板接受的發現而失敗，並將其標示為已接受。見 [已接受的發現](#accepted-findings) |
| `--init-rules` | Create a starter `audit-rules.yaml` (respects `-p`/`-g`) |
| `-h`, `--help` | Show help |

### 子指令

| Subcommand | Description |
|-----------|-------------|
| `rules` | 瀏覽、啟用與停用 audit 規則（參見 [`audit rules`](/docs/reference/commands/audit-rules)） |

## Agent 支援

`skillshare audit agents` 會把安全掃描的範圍限定在 agents，掃描 agents source 目錄中的 `.md` 檔案：

```bash
skillshare audit agents                    # Scan all agents
skillshare audit agents --threshold high   # Block on HIGH+ for agents
skillshare audit agents --format sarif     # SARIF output for agents
skillshare audit agents -p                 # Scan project agents
```

Agents 適用與 skills 相同的 audit 規則、嚴重程度等級與門檻阻擋機制。不加上 `agents` 參數時，`audit` 只會掃描 skills（預設行為）。背景說明參見 [Agents](/docs/understand/agents)。

## 另請參閱

- [Audit Engine](/docs/understand/audit-engine) — 引擎運作方式（威脅模型、風險評分、命令分級）
- [`audit rules`](/docs/reference/commands/audit-rules) — 規則管理與客製化
- [install](/docs/reference/commands/install) — 安裝 skills（含自動掃描）
- [check](/docs/reference/commands/check) — 驗證 skill 完整性與同步狀態
- [doctor](/docs/reference/commands/doctor) — 診斷設定問題
- [list](/docs/reference/commands/list) — 列出已安裝的 skills
- [Securing Your Skills](/docs/how-to/advanced/security) — 團隊與組織的安全指南
- [CI/CD Skill Validation](/docs/how-to/recipes/ci-cd-skill-validation) — Pipeline 自動化 recipe
- [Pre-commit Hook](/docs/how-to/recipes/pre-commit-hook) — 每次 commit 自動 audit
- [Agents](/docs/understand/agents) — Agent 概念
