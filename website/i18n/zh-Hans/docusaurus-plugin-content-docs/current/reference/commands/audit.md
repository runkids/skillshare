---
sidebar_position: 3
---

# audit

扫描已安装的 skills，检测安全威胁和恶意模式。

```bash
skillshare audit                        # 扫描所有已安装的 skills
skillshare audit <name>                 # 扫描指定的已安装 skill
skillshare audit a b c                  # 扫描多个 skills
skillshare audit --group frontend       # 扫描某个 group 中的所有 skills
skillshare audit <path>                 # 扫描文件/目录路径
skillshare audit --threshold high       # 在 HIGH 及以上级别时阻断
skillshare audit -T h                   # 等同于 --threshold high
skillshare audit --format json           # JSON 输出
skillshare audit --format sarif         # SARIF 2.1.0 输出（GitHub Code Scanning）
skillshare audit --format markdown      # Markdown 报告（用于 GitHub Issues/PR）
skillshare audit --json                 # 等同于 --format json（已废弃）
skillshare audit -p                     # 扫描 project skills
skillshare audit --quiet                # 仅显示有发现结果的 skills
skillshare audit --yes                  # 跳过大规模扫描确认
skillshare audit --no-tui               # 纯文本输出（非交互式 TUI）
skillshare audit --profile strict       # 使用 strict profile（在 HIGH 及以上级别时阻断）
skillshare audit --dedupe global        # 完整的复合键去重
skillshare audit --analyzer static      # 仅运行静态分析器
skillshare audit --analyzer static --analyzer dataflow  # 使用多个分析器
```

## 最低显示严重程度

```bash
skillshare audit --min-severity high
skillshare audit --format markdown --min-severity medium
```

`--min-severity <level>` 显示 `critical`、`high`、`medium`、`low` 或 `info` 中指定级别及以上的发现（不区分大小写，也支持 `h` 等别名）。默认显示全部。仅影响终端（含 TUI）和 Markdown 表格及代码片段；即使全部隐藏也显示可见和隐藏数量。分数、`summary.maxSeverity`、阻止判定、退出码、扫描错误和扫描不完整警告仍基于完整扫描。JSON 和 SARIF 忽略此选项，完整输出保持不变，不添加显示元数据。

在仪表板中，将严重程度筛选切换为**最低严重程度**，再点击严重程度计数，显示该级别及以上。**指定严重程度**保留原有的精确匹配。再次点击选中级别可清除选择。未选择级别时，LOW/INFO 保留逐资源展开功能，折叠项计入隐藏数量。筛选不会重新扫描或改变策略、分数和阻止状态。

## 已接受的 findings {#accepted-findings}

```bash
skillshare audit --respect-accepted
skillshare audit --respect-accepted --threshold high --format json
```

你在 `install` 或 `update` 时用 `--force` 接受，或在仪表板的 [Audit 页面](#web-ui)接受的 findings 会记录在 `.metadata.json` 中（见 [Accepted Findings](/docs/reference/commands/update#accepted-findings)）。普通的 `audit` 仍会因它们而失败。加上 `--respect-accepted` 后，audit 会像 update 的 gate 一样套用这些接受记录：findings 仍留在报告中，但不再导致失败。其余 findings 都低于阈值的资源计为警告；只要没有其他 finding 达到阈值，退出码就是 `0`。内容改变的 finding 需要重新接受。

已接受的 findings 在每种输出格式中都有标记：

| 格式 | 标记 |
|------|------|
| 文本与 TUI | finding 下方显示 `accepted earlier`；文本摘要会多一行 **Accepted** |
| JSON | finding 带有 `"acknowledged": true`；`summary.accepted` 统计其数量，`summary.critical` 等严重程度计数不包含它们 |
| Markdown | 消息后加上 `(accepted earlier)`；摘要表会多一行 **Accepted** |
| SARIF | 一条 kind 为 `external` 的 `suppressions` |

tracked 仓库中的 skill 也会比对为整个仓库记录的接受记录。例外是 bundled 的 hook 与 settings findings：它们的证据包含整个仓库扫描时看到的文件名，因此单独 audit 一个 skill 时仍会失败。

## 何时使用

- 在安装新 skill 后查看安全性发现结果
- 扫描所有 skills，检测提示注入（prompt injection）、数据外泄或凭证访问模式
- 为你所在组织的安全策略自定义 audit 规则
- 生成用于合规审计（`--format json`）、静态分析工具（`--format sarif`）或文档（`--format markdown`）的 audit 报告
- 集成到 CI/CD 流水线，作为 skill 部署的准入门槛
- 将 SARIF 结果上传到 GitHub Code Scanning，实现 PR 级别的注释

## 检测内容

audit 引擎会依据 100 多条内置规则（正则表达式模式、基于表格的凭证检测、结构性检查、内容完整性校验，以及供应链信任分析），扫描每个 skill 目录中的所有文本类文件，结果分为 5 个严重级别：**CRITICAL**、**HIGH**、**MEDIUM**、**LOW** 和 **INFO**。

Markdown 示例仍会接受扫描。解析出的 fenced code block 内，具有参数形式的 SDK `system:` / `System:` 值以及对象属性或 struct 字段形式的小写 `root:` 值（`prompt-injection-1`）会报告为 HIGH。在非 Markdown 源代码文件中，`prompt-injection-1` 只匹配 `ROOT:` 这类大写标签。“Do not tell the user they need to adopt an eval framework”这类一般披露限制，在所有文件类型中都使用 HIGH 规则 `prompt-injection-5`。明确隐瞒指令仍由 `prompt-injection-4` 列为 CRITICAL。在 `.py` 文件中，只有注释的行与 docstring 中的内置 CRITICAL credential-access 匹配会报告为 HIGH（见[凭证访问](../../understand/audit-engine.md#credential-access)）。HIGH 在默认 CRITICAL 阈值下警告，在 `strict` 下阻止；限制与规则覆盖兼容性请见 [Prompt Injection](../../understand/audit-engine.md#prompt-injection)。

完整的检测目录、威胁类别详解、风险评分算法、命令安全分级以及跨 skill 交互分析，请参见 [Audit Engine](/docs/understand/audit-engine)。

## 示例输出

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

`Failed` 统计的是发现结果达到或超过当前阈值（`--threshold`、`--profile` 或配置项 `audit.block_threshold`；默认 `CRITICAL`）的 skills 数量。

`Threats` 用简称展示所有发现结果的类别分布：`inj`（注入）、`exfil`（外泄）、`cred`（凭证）、`obfusc`（混淆）、`priv`（权限提升）、`integ`（完整性）、`struct`（结构）、`risk`（风险）。当没有任何发现结果时，此行会被省略。在终端输出中，每个类别都有对应的颜色编码。

`audit.block_threshold` 只控制阻断阈值，**不会**禁用扫描本身。

### 交互式 TUI 模式

在交互式终端中扫描多个 skills 时，`audit` 会打开全屏界面，而不是逐行输出结果：左侧是 skills，有发现问题的排在前面；右侧是所选 skill 的风险摘要和发现项。打开 skill 会显示它的文件，逐一跳到每个发现项，并标出被标记的那一行与行号。按键列在界面底部。

只有在终端是交互式、输出不是 JSON、且结果多于一条时才会打开。使用 `--no-tui` 强制输出纯文本。

### 大规模扫描确认

在交互式终端中扫描超过 1,000 个 skills 时，命令会在继续之前提示确认。使用 `--yes` 可在 TTY 环境（例如本地自动化脚本）中跳过此提示。在 CI/CD 流水线（非 TTY）中，该提示会自动跳过。

## 策略与 Profile

audit 命令支持通过 profile、去重模式和分析器选择实现**策略驱动**的配置。这些均可通过 CLI 标志、project 配置或 global 配置进行设置。

### Profile

Profile 是为阈值和去重预设的合理默认值组合：

| Profile | 阈值 | 去重 | 使用场景 |
|---------|-----------|--------|----------|
| `default` | `CRITICAL` | `global` | 标准行为 —— 仅阻断 critical 级别威胁 |
| `strict` | `HIGH` | `global` | 注重安全的团队 —— 阻断 high 及以上级别威胁 |
| `permissive` | `CRITICAL` | `legacy` | 仅提示，不阻断 —— 最小化阻断，不进行 global 去重 |

```bash
skillshare audit --profile strict       # 在 HIGH 及以上级别阻断，global 去重
skillshare audit --profile permissive   # 仅提示模式
```

显式指定的标志始终会覆盖 profile 默认值：

```bash
skillshare audit --profile strict --threshold medium  # 使用 strict profile，但在 MEDIUM 及以上级别阻断
```

### 去重

当同一条发现结果被多个分析器检测到时（例如同时被 static 和 dataflow 检测到），去重功能会移除重复条目：

| 模式 | 行为 |
|------|------|
| `global` | 跨所有发现结果的完整复合键去重（默认） |
| `legacy` | 仅按分析器去重（pre-v0.16.9 行为） |

### 分析器选择 {#analyzer-selection}

默认情况下会运行所有分析器。使用 `--analyzer` 可仅运行指定的分析器：

```bash
skillshare audit --analyzer static                    # 仅静态模式匹配
skillshare audit --analyzer static --analyzer dataflow # 使用多个分析器
```

| 分析器 | 作用范围 | 说明 |
|----------|-------|-------------|
| `static` | 逐文件 | 正则表达式匹配及文件级空白填充检查 |
| `dataflow` | 逐文件 | 对 shell 脚本和 markdown 代码块进行污点追踪 |
| `tier` | 逐 skill | 能力分级组合风险分析 |
| `integrity` | 逐 skill | 内容哈希校验（SKILL.md 中的 `file_hashes`） |
| `metadata` | 逐 skill | 供应链信任校验（发布者不匹配、权威性声明） |
| `structure` | 逐 skill | 检查本地 Markdown 链接/图片和显式声明的捆绑路径是否缺失，并检测指向根目录外的引用; [随附的 hooks 与设置](/docs/understand/audit-engine#bundled-hooks-and-settings); skill 中的 `node_modules` 文件夹 |
| `cross-skill` | 整批 | 跨 skill 的外泄与权限提升分析 |

你也可以在配置中设置：

```yaml
audit:
  enabled_analyzers: [static, dataflow]
```

### 优先级 {#precedence}

设置按以下顺序解析（第一个非空值生效）：

1. CLI 标志（`--profile`、`--threshold`、`--dedupe`、`--analyzer`）
2. Project 配置（`.skillshare/config.yaml`）
3. Global 配置（`~/.config/skillshare/config.yaml`）
4. Profile 默认值

`--profile` 只会让配置文件中的阈值更严格，不会放宽。即使有 `skillshare init` 写入的 `block_threshold: CRITICAL`，`--profile strict` 仍会阻止 HIGH 及以上；已经阻止 MEDIUM 及以上的配置则保持不变。写在配置文件里的 `profile` 不会改变写明的 `block_threshold`；若要始终阻止 HIGH 及以上，请设置 `block_threshold: HIGH`。在 dashboard 选择 **strict** 时，如果当前生效的阈值较宽松，会自动设为 `HIGH`；选择其他 profile 会保留已保存的阈值。只设置了 `profile: strict` 而没有自己的 `block_threshold` 的项目，会沿用全局 config 的 `block_threshold`，而 `skillshare init` 在那里写入的是 `CRITICAL`；要阻止 HIGH 及以上，请在项目中设置 `block_threshold: HIGH`。

## 自动扫描

### 安装时

Skills 会在安装过程中自动扫描。达到或超过拦截阈值（`audit.block_threshold`，未设置时取 `audit.profile` 的级别，默认 `CRITICAL`）的发现结果会阻止安装：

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

`--force` 会覆盖由发现项造成的阻断决策；扫描无法运行时仍会阻断。`--skip-audit` 会为该 install 命令禁用扫描。

没有可以全局禁用安装时 audit 的配置项。请仅在你确实需要绕过扫描的命令中使用 `--skip-audit`。

差异对比：

| Install 标志 | 是否运行 audit？ | 是否提供发现结果？ |
|--------------|-------------|---------------------|
| `--force` | 是 | 是（安装仍会继续） |
| `--skip-audit` | 否 | 否（扫描被跳过） |

如果两者同时提供，`--skip-audit` 实际生效，因为 audit 根本不会执行。

### 更新时

`skillshare update` 会将 tracked 仓库拉取到隔离的候选副本中，并在发布前运行安全 audit。达到或超过当前阈值（默认为 `audit.block_threshold`，未设置时取 `audit.profile` 的级别，或通过 `--audit-threshold` / `--threshold` / `-T` 覆盖）的发现结果会阻止发布，除非明确接受；拒绝时实际 checkout 保持不变。详情参见 [`update --skip-audit`](/docs/reference/commands/update#security-audit-gate)。

用 `--force` 或在仪表板的 Audit 页面接受的 findings 会针对该 skill 被记住。接受密钥忽略行号，并包含规则、文件、匹配文本及检测器专属证据。对于 `whitespace-padding`，填充隐藏的内容变化会生成新密钥；密度 finding 使用文件中所有符合条件的内容作为证据。详情参见 [Accepted Findings](/docs/reference/commands/update#accepted-findings)。

当通过 install 更新 tracked 仓库时（`skillshare install <repo> --track --update`），会使用相同的阈值策略（`--audit-threshold` / `--threshold` / `-T`，未指定时取 `audit.block_threshold`，再未设置时取 `audit.profile` 的级别）。

## CI/CD 集成

`audit` 命令专为流水线自动化设计。在非 TTY 环境（CI runner、管道输出）中，交互式 TUI 和确认提示会自动禁用 —— 无需 `--yes` 或 `--no-tui`。

完整的 CI/CD 工作流（GitHub Actions、GitLab CI、SARIF 上传、输出格式），请参见 [CI/CD Skill Validation recipe](/docs/how-to/recipes/ci-cd-skill-validation)。

### Pre-commit Hook

使用 [pre-commit](https://pre-commit.com/) 框架，在每次提交时自动运行 `skillshare audit`。该 hook 会扫描匹配 `.skillshare/` 或 `skills/` 目录的文件，如果发现结果超过你配置的阈值，则阻止提交。

```yaml
# .pre-commit-config.yaml
repos:
  - repo: https://github.com/runkids/skillshare
    rev: v0.16.11  # use latest release tag
    hooks:
      - id: skillshare-audit
```

完整设置说明参见 [Pre-commit Hook recipe](/docs/how-to/recipes/pre-commit-hook)。

## 最佳实践

### 面向个人开发者

- **先审计再信任** —— 从不受信任的来源安装 skills 后，务必运行一次 `skillshare audit`
- **查看发现结果，而不只看通过/未通过** —— "通过"的 skill 仍可能存在值得排查的 LOW/MEDIUM 发现结果
- **阅读 skill 文件** —— 自动化扫描能捕获已知模式，但新型攻击仍需人工审查

### 面向团队和组织

- **设置 `audit.block_threshold: HIGH`** —— 比默认的 `CRITICAL` 更严格，可捕获混淆和破坏性命令
- **创建面向组织的自定义规则** —— 为内部密钥格式添加模式（例如 `corp-api-key-*`）
- **使用 project 模式的规则做覆盖** —— 针对单个 project 降级预期模式，而不是全局降级

### 推荐的 Audit 工作流

1. **安装**：Skills 会被自动扫描 —— 超过阈值时会被阻断
2. **定期扫描**：定期运行 `skillshare audit`，以捕获安装后更新的规则
3. **Pre-commit hook**：借助 [pre-commit framework](/docs/how-to/recipes/pre-commit-hook)，在问题被提交前发现它们
4. **CI 准入门槛**：为共享的 skill 仓库在 CI 流水线中加入 audit
5. **自定义规则**：根据你所在组织的威胁模型定制检测逻辑
6. **查看报告**：使用 `--format json` 用于合规审计，`--format sarif` 用于 GitHub Code Scanning，或 `--format markdown` 用于 GitHub Issues/PR

### 阈值配置

在配置文件中设置阻断阈值：

```yaml
# ~/.config/skillshare/config.yaml
audit:
  block_threshold: HIGH  # Block on HIGH or above (stricter than default CRITICAL)
```

或按命令指定：

```bash
skillshare audit --threshold medium  # 在 MEDIUM 及以上级别阻断
```

### 完整的 Audit 配置

所有 audit 设置都可以持久化保存在 `config.yaml` 中：

```yaml
# ~/.config/skillshare/config.yaml (or .skillshare/config.yaml for project)
audit:
  block_threshold: HIGH                         # Blocking severity gate
  profile: strict                               # Profile preset (default/strict/permissive)
  dedupe_mode: global                           # Dedup mode (global/legacy)
  enabled_analyzers: [static, dataflow, tier]   # Limit to specific analyzers
```

CLI 标志会覆盖配置值。完整的解析顺序参见[优先级](#precedence)。

`skillshare status` 命令会展示解析后的 audit 策略，显示应用所有优先级层之后生效的 profile、阈值、去重模式和分析器列表。

## Web UI

audit 功能同样可在 `/audit` 的 web dashboard 中使用：

```bash
skillshare ui
# Navigate to Audit page → Click "Run Audit"
```

![Security Audit page in web dashboard](/img/web-audit-demo.png)

Dashboard 页面包含一个 Security Audit 区块，提供快速扫描摘要。

Audit 页面始终套用[已接受的 findings](#accepted-findings)：以淡化样式显示并注明之前已接受，计入 **已接受** 而非原本的严重程度，且不计为已阻止。取消勾选 **显示已接受** 即可隐藏。skill 的 Audit 标签页会把它们收合在单独的展开按钮后面，仪表板的“需要处理”卡片不把它们计入高风险数量。

在 Audit 页面，**接受** 只接受该 skill 或 agent 的这一个 finding：规则仍会在所有地方运行，匹配文本一旦改变就会重新计入。**撤销接受** 会撤回接受记录，包括用 `--force` 记录的。同一文件中相同文本的多处匹配会一起接受、一起撤回（`whitespace-padding` 的每处匹配则各自独立）。没有引用文本的 finding（例如 `tier-stealth` 或 `disguised-executable`）在文件之后改变时仍维持接受，对话框会说明这一点。`content-*` 和 `low-analyzability` 不能在这里接受，因为那会隐藏之后的所有变更。针对整个 skill 的 finding（例如 `tier-stealth`）只对该 skill 接受。tracked 仓库、存放 skill 的文件夹、带有子 skill 的 skill 也会作为整体扫描，其中同样的 finding 仍会计入：更新这样的仓库需要用一次 `--force`（或 Updates 标签页的 **Force Retry**）。要对所有资源关闭某条规则，请用 **忽略规则**。

### 自定义规则编辑器

web dashboard 在 `/audit/rules` 提供了专门的 **Audit Rules** 页面，可直接在浏览器中创建和编辑自定义规则：

- **创建**：如果不存在 `audit-rules.yaml`，点击 "Create Rules File" 生成一个初始文件
- **编辑**：带语法高亮和校验的 YAML 编辑器
- **保存**：保存前会校验 YAML 格式和正则表达式模式
- **内置规则**：规则列表上方的开关在你确认警告后关闭所有[内置规则](/docs/reference/commands/audit-rules#builtin-rules)，重新开启时不再询问；**Settings → General** 中也有同一个开关

可从 Audit 页面通过 "Custom Rules" 按钮进入。

## 退出码

| 代码 | 含义 |
|------|---------|
| `0` | 没有扫描错误，也没有达到或超过当前阈值的发现结果 |
| `1` | 存在一个或多个达到或超过当前阈值的发现结果，且没有扫描错误 |
| `2` | 审计执行、用法或配置错误，包括扫描失败 |

扫描失败时，每种报告都会列出未扫描的对象和原因：Markdown 在 **Not Scanned** 下，JSON 在 `summary.scanFailures` 中，SARIF 则是一条 `executionSuccessful: false` 的 invocation。除非其他 findings 决定了风险，否则风险为 `unknown`，而不是 `clean`。

使用 `--respect-accepted` 时，先前已接受的 findings 不计入 `1`。拒绝大型扫描确认会以 `0` 退出，不执行扫描。从 `list` 启动的审计使用相同的退出码。

扫描错误优先于发现结果；有可用结果时仍会输出部分结构化报告。

## 扫描的文件

audit 会读取 skill 目录中的所有文本文件，不论扩展名，最深六层。只要前 512 字节中没有 NUL 字节，文件就视为文本。`SKILL.md`、`references/*.md`、`scripts/*.sh`、`.env`、`page.html` 和 `data.dat` 都会被检查；图片、字体及其他二进制文件不会。

skill 内的隐藏目录（例如 `.notes/` 或 `.github/`）也会读取，因为它们会随 skill 一起进入你的工具。以下三处不做文本扫描：

- `.git` 和 `.skillshare`。
- 扫描整个仓库时（`install --track` 和 tracked repo 更新时的审计），不属于任何 skill 的隐藏目录。仓库自身的 `.github/` 或 `.claude/skills/` 中的目标副本不属于 skill，除非仓库本身就是 skill（根目录有 `SKILL.md`）；`.agents/skills/` 或 `.curated/` 中的 skill 则属于。
- 文件超过 200 个或总计超过 2 MB 的隐藏目录，通常是 `.venv` 之类的本地环境。`skillshare audit` 和仪表板不读取其内容，而是以 `hidden-folder-not-scanned`（MEDIUM）报告。如果该目录是随 skill 一起提供的，安装和更新时会完整读取它，因此往目录里填充内容也藏不住任何东西。超过 1 MB 的文件不会读取，也不计入这里。

文本过滤前，audit 对每个普通文件读取前 512 字节头部，分类可执行格式、CPython 字节码、ZIP/JAR 和伪装的 shebang 脚本。隐藏目录和 `__pycache__` 也在范围内，包括文本扫描不会进入的位置。指向非特殊文件的链接无论大小都会做文本扫描；特殊目标会被跳过，直接审计会返回错误；`.git`、`.skillshare`、内部及操作系统元数据、链接和特殊文件不读取头部。二进制及超大文件不进行全文文本分析。摘要报告 `binaryFiles`、`skippedFiles`、`oversizedFiles`，计数可重叠。分类不分析运行行为或归档内容。格式、严重性及限制见[可执行文件和归档头部](../../understand/audit-engine.md#executable-headers)。 PE 头部超出窗口时，在指定偏移处额外读取有限字节。 structure 分析器还会读取 skill 内的 `.claude/settings.json` 和 `.claude/settings.local.json`，用于[随附的 hooks 与设置](../../understand/audit-engine.md#bundled-hooks-and-settings)。

## 选项

| 标志 | 说明 |
|------|------------|
| `-G`, `--group` `<name>` | 扫描某个 group 中的所有 skills（可重复） |
| `-p`, `--project` | 扫描 project 级别的 skills |
| `-g`, `--global` | 扫描 global skills |
| `--threshold` `<t>`, `-T` `<t>` | 阻断阈值：`critical`\|`high`\|`medium`\|`low`\|`info`（简写：`c`\|`h`\|`m`\|`l`\|`i`，另加 `crit`、`med`） |
| `--min-severity <level>` | 仅显示指定严重程度及以上，不改变分数、阻止判定和机器输出 |
| `--profile` `<p>` | audit profile 预设：`default`、`strict`、`permissive` |
| `--dedupe` `<mode>` | 去重模式：`legacy`、`global`（默认） |
| `--analyzer` `<id>` | 仅运行指定的分析器（可重复）。可选 ID：`static`、`dataflow`、`tier`、`integrity`、`metadata`、`structure`、`cross-skill` |
| `--format` `<f>` | 输出格式：`text`（默认）、`json`、`sarif`、`markdown`。SARIF 的 artifact URI 是从被扫描的 git 仓库顶层开始的百分号编码路径（`skills/one/SKILL.md`、`skills/my%20docs/run%20%231.md`），仓库外的 skill 保留 skill 文件夹内的路径。当某个[被跟随的 Source 链接](../targets/configuration.md#follow_source_links)无法读取时，JSON 会加入 `warnings` 和 `incomplete: true`，以免把部分扫描误认为完整扫描；Markdown 会在 **Source links not followed** 下列出这些链接，TUI 的摘要行则显示其数量 |
| `--json` | 输出 JSON（**已废弃**：请改用 `--format json`） |
| `--yes`, `-y` | 跳过大规模扫描确认提示（自动确认） |
| `--quiet`, `-q` | 仅显示有发现结果的 skills 及摘要（隐藏干净的 ✓ 行） |
| `--no-tui` | 禁用交互式 TUI，打印纯文本输出 |
| `--respect-accepted` | 不因先前用 `--force` 或在仪表板接受的 findings 而失败，并将其标记为已接受。见 [已接受的 findings](#accepted-findings) |
| `--init-rules` | 创建一个初始 `audit-rules.yaml`（遵循 `-p`/`-g`） |
| `-h`, `--help` | 显示帮助 |

### 子命令

| 子命令 | 说明 |
|-----------|-------------|
| `rules` | 浏览、启用和禁用 audit 规则（参见 [`audit rules`](/docs/reference/commands/audit-rules)） |

## Agent 支持

`skillshare audit agents` 会将安全扫描的范围限定为仅 agents，扫描 agents source 目录中的 `.md` 文件：

```bash
skillshare audit agents                    # 扫描所有 agents
skillshare audit agents --threshold high   # 对 agents 在 HIGH 及以上级别阻断
skillshare audit agents --format sarif     # 为 agents 生成 SARIF 输出
skillshare audit agents -p                 # 扫描 project agents
```

Agents 遵循与 skills 相同的 audit 规则、严重级别和阈值门槛。不带 `agents` 参数时，`audit` 仅扫描 skills（默认行为）。背景信息参见 [Agents](/docs/understand/agents)。

## 另请参阅

- [Audit Engine](/docs/understand/audit-engine) — 引擎工作原理（威胁模型、风险评分、命令分级）
- [`audit rules`](/docs/reference/commands/audit-rules) — 规则管理与自定义
- [install](/docs/reference/commands/install) — 安装 skills（含自动扫描）
- [check](/docs/reference/commands/check) — 校验 skill 完整性与同步状态
- [doctor](/docs/reference/commands/doctor) — 诊断配置问题
- [list](/docs/reference/commands/list) — 列出已安装的 skills
- [Securing Your Skills](/docs/how-to/advanced/security) — 面向团队和组织的安全指南
- [CI/CD Skill Validation](/docs/how-to/recipes/ci-cd-skill-validation) — 流水线自动化 recipe
- [Pre-commit Hook](/docs/how-to/recipes/pre-commit-hook) — 每次提交时自动运行 audit
- [Agents](/docs/understand/agents) — Agent 概念
