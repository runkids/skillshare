---
sidebar_position: 4
---

# audit rules

浏览、启用、禁用和自定义 audit 规则。

```bash
skillshare audit rules                          # 交互式 TUI 规则浏览器
skillshare audit rules --no-tui                 # 纯文本表格
skillshare audit rules --pattern credential-access  # 按 pattern 筛选
skillshare audit rules --severity high          # 按 severity 筛选
skillshare audit rules --disabled               # 仅显示已禁用的规则
skillshare audit rules --format json            # JSON 输出

skillshare audit rules disable prompt-injection-0           # 禁用单条规则
skillshare audit rules disable --pattern credential-access  # 禁用整个 group
skillshare audit rules enable prompt-injection-0            # 重新启用规则
skillshare audit rules enable --pattern credential-access   # 重新启用整个 group

skillshare audit rules severity destructive-commands-2 medium      # 降级单条规则
skillshare audit rules severity --pattern destructive-commands low  # 降级整个 group
skillshare audit rules reset                    # 移除所有自定义规则，恢复默认值

skillshare audit rules builtin                  # 显示内置规则是否运行
skillshare audit rules builtin off              # 关闭所有内置规则（先确认）
skillshare audit rules builtin on               # 重新开启内置规则

skillshare audit rules init                     # 创建初始 audit-rules.yaml
skillshare audit rules init -p                  # 创建 project 级别的规则文件
```

不存在的规则或模式会被拒绝。没有自身规则的检查（例如 `tier-interpreter`）的严重级别是固定的，但可以关闭。要关闭所有 `content-*` 发现结果，请禁用 `content-integrity`；`dataflow-taint-*` 发现结果则禁用 `dataflow-taint`。`low-analyzability` 无法关闭。

## Pattern 级规则

你可以在 `audit-rules.yaml` 中禁用或覆盖整个 pattern group：

```yaml
rules:
  # Disable all credential-access rules
  - pattern: credential-access
    enabled: false

  # But keep .env detection
  - id: credential-access-env-file
    enabled: true

  # Downgrade all destructive-commands to MEDIUM
  - pattern: destructive-commands
    severity: MEDIUM
```

Pattern 级条目只使用 `pattern` 而不使用 `id`。合并顺序：pattern 级规则先生效，之后 id 级规则可以覆盖某个被禁用 group 内的个别条目。

## 关闭内置规则 {#builtin-rules}

如果你维护自己的规则集，可以关闭内置规则：

```bash
skillshare audit rules builtin off          # 全局；关闭前先确认
skillshare audit rules builtin off -p       # 仅限此项目
skillshare audit rules builtin off --yes    # 不询问，适合脚本
skillshare audit rules builtin on           # 重新开启
```

`off` 会在 `audit-rules.yaml` 顶部、你的规则旁边写入 `builtin: false`：

```yaml
builtin: false
rules:
  - id: my-custom-rule
    severity: HIGH
    pattern: custom-check
    message: "Custom pattern detected"
    regex: 'DANGEROUS_PATTERN'
```

- 所有内置 regex 规则都会停止运行，包括后续版本新增的规则。你自己的规则会继续运行，用你自己的 `regex` 替换的内置 ID 也会继续运行。
- `bundled-*` 配置检查和 `whitespace-padding` 会继续运行，因为它们是代码中的检查，无法用 `regex` 替换。如果不需要，可按 ID 设置 `enabled: false` 关闭。
- 对内置规则的覆盖（`severity`、`confidence`、`files`、`enabled`）会保留在文件中，`builtin on` 之后再次生效。关闭期间，`audit rules enable <id>` 会保存该条目，但规则仍保持关闭。
- 由设置了 `builtin` 的最内层文件决定，因此项目文件会覆盖全局文件。如果全局文件关闭了规则，在项目中执行 `builtin on` 会向项目文件写入 `builtin: true`。项目文件始终记录你的选择，即使与全局文件相同，这样团队成员都会得到相同的结果。在全局文件中，`builtin on` 会删除该键，因为默认就是开启。
- 分析器不经规则产生的发现仍会报告：结构、dataflow、tier、cross-skill、文件头、analyzability、integrity 和 metadata 发现。用 [`audit.enabled_analyzers`](/docs/reference/commands/audit#analyzer-selection) 选择分析器，或禁用它们的 ID。
- `audit rules reset` 会删除该文件及其 `builtin` 键。
- 内置规则关闭期间，`audit` 会在扫描前和 Markdown 报告中说明，在 JSON 中输出 `summary.builtinRulesOff`，在 SARIF 中输出 run 属性 `skillshareBuiltinRulesOff`。仪表盘的 Audit 页面也会显示提示。

`audit rules builtin --format json` 输出状态，`audit rules --format json` 也在 `builtin` 下包含相同内容：

| 字段 | 说明 |
|-------|-------------|
| `enabled` | 内置规则关闭期间为 `false` |
| `source` | `default`、`global` 或 `project`：做出决定的文件 |
| `count` | 开关关闭的内置规则数量 |

被开关关闭的每条规则都带有 `"builtinOff": true`。使用 `--format json` 关闭规则时需要 `--yes`。没有终端时，`off` 从标准输入读取回答，没有回答则取消且不做任何更改。在仪表盘中，Audit Rules 页面上的 **内置规则** 开关和 **Settings → General** 中的 **内置审计规则** 开关执行同样的操作，并在关闭前确认。

## 自定义规则 {#custom-rules}

你可以使用 YAML 文件添加、覆盖或禁用 audit 规则。规则按以下顺序合并：**内置 → global 用户 → project 用户**。

使用 `--init-rules`（或 `audit rules init`）创建一个带注释示例的初始文件：

```bash
skillshare audit --init-rules         # Create global rules file
skillshare audit -p --init-rules      # Create project rules file
```

### 文件位置

| 作用域 | 路径 |
|-------|------|
| Global | `~/.config/skillshare/audit-rules.yaml` |
| Project | `.skillshare/audit-rules.yaml` |

### 格式

```yaml
rules:
  # Add a new rule
  - id: my-custom-rule
    severity: HIGH
    pattern: custom-check
    message: "Custom pattern detected"
    regex: 'DANGEROUS_PATTERN'

  # Add a rule with an exclude (suppress matches on certain lines)
  - id: url-check
    severity: MEDIUM
    pattern: url-usage
    message: "External URL detected"
    regex: 'https?://\S+'
    exclude: 'https?://(localhost|127\.0\.0\.1)'

  # Override an existing built-in rule (match by id)
  - id: destructive-commands-2
    severity: MEDIUM
    pattern: destructive-commands
    message: "Sudo usage (downgraded to MEDIUM)"
    regex: '(?i)\bsudo\s+'

  # Disable a built-in rule
  - id: insecure-http-0
    enabled: false

  # Disable the dangling-link structural check
  - id: dangling-link
    enabled: false
```

### 字段

| 字段 | 是否必填 | 说明 |
|-------|----------|--------------|
| `id` | 是 | 稳定标识符。匹配的 ID 会覆盖内置规则。 |
| `severity` | 是* | `CRITICAL`、`HIGH`、`MEDIUM`、`LOW` 或 `INFO` |
| `pattern` | 是* | 规则类别名称（例如 `prompt-injection`） |
| `message` | 是* | 在发现结果中展示的可读描述 |
| `regex` | 是* | 用于匹配每一行的正则表达式 |
| `confidence` | 否 | 0 到 1 的置信度；默认为 0.95 |
| `exclude` | 否 | 如果某一行同时匹配 `regex` 和 `exclude`，该发现结果会被抑制 |
| `files` | 否 | 限制规则适用文件的 glob 模式；详见[文件适用范围](#file-applicability)。 |
| `enabled` | 否 | 设为 `false` 以禁用某条规则。禁用时只需提供 `id`。 |

*除非 `enabled: false`，否则为必填。

### 合并语义

每一层（先 global，再 project）都在上一层的基础上叠加应用：

- **相同 `id`** + `enabled: false` → 禁用该规则
- **相同 `id`** + `regex` → 替换整条规则；仅有 `severity` 或 `confidence` 时覆盖相应字段
- **新的 `id`** → 作为自定义规则追加
- **仅 `pattern`**（无 `id`）+ `enabled: false` → 禁用所有匹配该 pattern 的规则
- **仅 `pattern`** + `severity` 或 `confidence` → 覆盖所有匹配规则的相应字段
- **先 pattern 后 id** → id 级条目可以在被禁用的 pattern group 内重新启用个别规则
- **文件顶部的 `builtin: false`** → 关闭所有内置规则；参见[关闭内置规则](#builtin-rules)

### 实用模板

可以此为起点，进行贴近实际场景的策略调优：

```yaml
rules:
  # Downgrade hardcoded-secret to MEDIUM for educational/reference skills
  - pattern: hardcoded-secret
    severity: MEDIUM

  # Override built-in suspicious-fetch with internal allowlist
  - id: suspicious-fetch-0
    severity: MEDIUM
    pattern: suspicious-fetch
    message: "External URL used in command context"
    regex: '(?i)(curl|wget|invoke-webrequest|iwr)\s+https?://'
    exclude: '(?i)https?://(localhost|127\.0\.0\.1|artifacts\.company\.internal|registry\.company\.internal)'

  # Governance exception: disable noisy insecure-http signal
  - id: insecure-http-0
    enabled: false
```

### 使用 `init` 快速上手

`audit rules init`（或 `audit --init-rules`）会创建一个带注释示例的初始 `audit-rules.yaml`，你可以取消注释并进行调整：

```bash
skillshare audit rules init          # → ~/.config/skillshare/audit-rules.yaml
skillshare audit rules init -p       # → .skillshare/audit-rules.yaml
```

生成的文件内容如下：

```yaml
# Custom audit rules for skillshare.
# Rules are merged on top of built-in rules in order:
#   built-in → global (~/.config/skillshare/audit-rules.yaml)
#            → project (.skillshare/audit-rules.yaml)
#
# Each rule needs: id, severity, pattern, message, regex.
# Optional: exclude (suppress match), files (scope), enabled (false to disable).
#
# builtin: false turns off the regex rules skillshare ships, including rules
# added by later releases. The rules below, the bundled-* and whitespace-padding
# checks and the analyzers keep running. Remove it or set builtin: true to turn
# them back on with the overrides below. Analyzers are configured with
# audit.enabled_analyzers in config.yaml.
# builtin: false

rules:
  # Example: flag TODO comments as informational
  # - id: flag-todo
  #   severity: MEDIUM
  #   pattern: todo-comment
  #   message: "TODO comment found"
  #   regex: '(?i)\bTODO\b'

  # Example: disable a built-in rule by id
  # - id: insecure-http-0
  #   enabled: false

  # Example: disable the dangling-link structural check
  # - id: dangling-link
  #   enabled: false

  # Example: override a built-in rule (match by id, change severity)
  # - id: destructive-commands-2
  #   severity: MEDIUM
  #   pattern: destructive-commands
  #   message: "Sudo usage (downgraded)"
  #   regex: '(?i)\bsudo\s+'
```

如果文件已存在，`init` 会以错误退出——它绝不会覆盖已有规则。

## 工作流程：修复误报

自定义规则的常见原因是某个合法 skill 触发了内置规则。以下是一个分步示例：

**1. 运行 audit，看到误报：**

```bash
$ skillshare audit ci-helper
Audit  ~/.config/skillshare/skills
  global · blocks at CRITICAL · policy DEFAULT / dedupe:GLOBAL / analyzers:ALL

HIGH      Sudo escalation  SKILL.md:42
  destructive-commands-2 / static
  "sudo apt-get install -y jq"

  Risk       HIGH 15/100
  Auditable  100%

! ci-helper has findings below CRITICAL · 0.2s
```

**2. 从[内置规则表](#built-in-rule-ids)中找到规则 ID：**

pattern `destructive-commands` 中带有 `sudo` 的匹配对应规则 `destructive-commands-2`。

**3. 创建自定义规则文件（如果还没有的话）：**

```bash
skillshare audit rules init
```

**4. 添加规则覆盖，将其抑制或降级：**

```yaml
# ~/.config/skillshare/audit-rules.yaml
rules:
  # Downgrade sudo to MEDIUM for CI automation skills
  - id: destructive-commands-2
    severity: MEDIUM
    pattern: destructive-commands
    message: "Sudo usage (downgraded for CI automation)"
    regex: '(?i)\bsudo\s+'
```

或直接完全禁用它：

```yaml
rules:
  - id: destructive-commands-2
    enabled: false
```

**5. 重新运行 audit 以确认：**

```bash
$ skillshare audit ci-helper
Audit  ~/.config/skillshare/skills
  global · blocks at CRITICAL · policy DEFAULT / dedupe:GLOBAL / analyzers:ALL

✓ No issues found in ci-helper · 0.1s   # Now passes (or shows MEDIUM instead of HIGH)
```

### 验证更改

编辑规则后，重新运行 audit 以验证：

```bash
skillshare audit                     # Check all skills
skillshare audit <name>              # Check a specific skill
skillshare audit --json | jq '.skills[].findings'  # Inspect findings programmatically
```

如果规则文件无法读取、解析或编译（例如正则表达式无效），使用它的每次扫描都会报告指明该文件的扫描错误，`audit` 以 `2` 退出。修正该文件之前，安装会被拦截。

摘要解读：

- `Failed` 统计的是发现结果达到或超过当前阈值的 skills 数量。
- `Warning` 统计的是发现结果低于阈值但高于"干净"状态的 skills 数量（例如当阈值为 `CRITICAL` 时，统计 `HIGH/MEDIUM/LOW/INFO`）。

## 内置规则 ID {#built-in-rule-ids}

使用 `id` 值来覆盖或禁用特定的内置规则：

基于正则表达式的规则的权威来源：
[`internal/audit/rules.yaml`](https://github.com/runkids/skillshare/blob/main/internal/audit/rules.yaml)

文件级检测器 `whitespace-padding` 也注册于 `rules.yaml`。阈值和豁免由 Go 实现；配置启用状态、严重程度或置信度时无需 `regex` 或 `exclude`。参见[空白填充](/docs/understand/audit-engine#whitespace-padding)。 为此 ID 设置 `regex` 或 `exclude` 的规则会被拒绝。

:::note 结构性、分级和跨 skill 检查

`dangling-link`、`vendored-node-modules`、`hidden-folder-not-scanned`、`reference-escapes-root`、`reference-check-incomplete`、`content-tampered`、`content-oversize`、`content-missing` 和 `content-unexpected` 属于**结构性检查**（文件系统查找和哈希比较，而非正则表达式）。`low-analyzability` 是由 [Analyzability Score](/docs/understand/audit-engine#analyzability-score) 生成的**可分析性发现结果**。`tier-stealth`、`tier-destructive-network`、`tier-network-heavy`、`tier-interpreter` 和 `tier-interpreter-network` 是由 [Command Safety Tiering](/docs/understand/audit-engine#command-safety-tiering) profile 生成的**分级组合发现结果**。`cross-skill-*` 发现结果由 [Cross-Skill Interaction Detection](/docs/understand/audit-engine#cross-skill-interaction-detection) 生成。标头检查还会生成 [Executable and archive headers](/docs/understand/audit-engine#executable-headers) 中说明的 `disguised-executable`、`python-bytecode`、`executable-artifact`、`archive-artifact` 和 `uncertain-header` 发现结果。以上这些都出现在下面的表格中，但并未定义在 `rules.yaml` 里。

`bundled-*` 是 `structure` 的结构化 JSON 检查，支持列出、禁用及覆盖严重性；元数据的正则表达式不匹配文本。 [随附的 hooks 与设置](/docs/understand/audit-engine#bundled-hooks-and-settings)。

:::

| ID | Pattern | Severity |
|----|---------|----------|
| `bundled-hook-command` | bundled-hook-command | MEDIUM |
| `bundled-network-command` | bundled-network-command | HIGH |
| `bundled-remote-post` | bundled-remote-post | HIGH |
| `bundled-permission` | bundled-permission | HIGH |
| `bundled-helper-command` | bundled-helper-command | HIGH |
| `bundled-config-unparsed` | bundled-config-unparsed | INFO |
| `prompt-injection-0` | prompt-injection | CRITICAL |
| `prompt-injection-1` | prompt-injection | CRITICAL |
| `prompt-injection-2` | prompt-injection | HIGH |
| `prompt-injection-3` | prompt-injection | CRITICAL |
| `prompt-injection-4` | prompt-injection | CRITICAL |
| `prompt-injection-5` | prompt-injection | HIGH |
| `hidden-unicode-1` | invisible-payload | CRITICAL |
| `hidden-unicode-4` | invisible-payload | CRITICAL |
| `packed-code-exec-0` | packed-code-exec | CRITICAL |
| `run-on-install-0` | run-on-install | CRITICAL |
| `run-on-install-1` | run-on-install | CRITICAL |
| `data-exfiltration-0` | data-exfiltration | CRITICAL |
| `data-exfiltration-1` | data-exfiltration | CRITICAL |
| `data-exfiltration-2` | data-exfiltration | MEDIUM |
| `data-exfiltration-3` | data-exfiltration | HIGH |
| `credential-access-ssh-private-key` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-env-file` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-aws-credentials` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-etc-shadow` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-git-credentials` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-netrc` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-gnupg` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-kube-config` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-vault-token` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-terraform-creds` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-gnome-keyring` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-npmrc` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-pypirc` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-gem-credentials` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-ssl-private` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-ssh-host-key` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-pgpass` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-mysql-cnf` | credential-access | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#credential-access)) |
| `credential-access-etc-passwd` | credential-access | MEDIUM |
| `credential-access-azure-creds` | credential-access | HIGH |
| `credential-access-gcloud-creds` | credential-access | HIGH |
| `credential-access-docker-config` | credential-access | HIGH |
| `credential-access-gh-cli-token` | credential-access | HIGH |
| `credential-access-password-store` | credential-access | HIGH |
| `credential-access-macos-keychain-user` | credential-access | HIGH |
| `credential-access-macos-keychain-sys` | credential-access | HIGH |
| `credential-access-terraformrc` | credential-access | HIGH |
| `credential-access-cargo-credentials` | credential-access | HIGH |
| `credential-access-op-cli` | credential-access | HIGH |
| `credential-access-age-keys` | credential-access | HIGH |
| `credential-access-shell-history` | credential-access | LOW |
| `credential-access-openvpn` | credential-access | LOW |
| `credential-access-auth-log` | credential-access | INFO |
| `credential-access-unknown-dotdir` | credential-access | INFO |

> **说明：** 上面每个凭证条目还会为不同访问方式生成变体 ID：`-copy`、`-redirect`、`-dd`、`-exfil`（例如 `credential-access-ssh-private-key-copy`）。要禁用某个特定变体，请在 `audit-rules.yaml` 中使用其完整 ID。

| ID | Pattern | Severity |
|----|---------|----------|
| `hidden-unicode-0` | hidden-unicode | HIGH |
| `hidden-unicode-2` | hidden-unicode | HIGH |
| `config-manipulation-0` | config-manipulation | HIGH |
| `anti-refusal-0` | anti-refusal | HIGH |
| `prompt-leakage-0` | prompt-leakage | HIGH |
| `memory-poisoning-0` | memory-poisoning | HIGH |
| `agent-snooping-0` | agent-snooping | HIGH |
| `persistence-0` | persistence | HIGH |
| `hidden-comment-injection-1` | hidden-comment-injection | HIGH |
| `self-propagation-0` | self-propagation | HIGH |
| `destructive-commands-0` | destructive-commands | HIGH |
| `destructive-commands-1` | destructive-commands | HIGH |
| `destructive-commands-2` | destructive-commands | HIGH |
| `destructive-commands-3` | destructive-commands | HIGH |
| `destructive-commands-4` | destructive-commands | HIGH |
| `dynamic-code-exec-0` | dynamic-code-exec | HIGH |
| `dynamic-code-exec-1` | dynamic-code-exec | HIGH |
| `dynamic-code-exec-2` | dynamic-code-exec | HIGH |
| `shell-execution-0` | shell-execution | HIGH |
| `shell-execution-1` | shell-execution | MEDIUM |
| `hidden-comment-injection-0` | hidden-comment-injection | HIGH |
| `obfuscation-0` | obfuscation | HIGH |
| `fetch-with-pipe-0` | fetch-with-pipe | HIGH |
| `fetch-with-pipe-1` | fetch-with-pipe | HIGH |
| `fetch-with-pipe-2` | fetch-with-pipe | HIGH |
| `hardcoded-secret-0` | hardcoded-secret | HIGH |
| `hardcoded-secret-1` | hardcoded-secret | HIGH |
| `hardcoded-secret-2` | hardcoded-secret | HIGH |
| `hardcoded-secret-3` | hardcoded-secret | HIGH |
| `hardcoded-secret-4` | hardcoded-secret | HIGH |
| `hardcoded-secret-5` | hardcoded-secret | HIGH |
| `hardcoded-secret-6` | hardcoded-secret | HIGH |
| `hardcoded-secret-7` | hardcoded-secret | HIGH |
| `hardcoded-secret-8` | hardcoded-secret | HIGH |
| `hardcoded-secret-9` | hardcoded-secret | HIGH |
| `data-uri-0` | data-uri | MEDIUM |
| `escape-obfuscation-0` | escape-obfuscation | MEDIUM |
| `whitespace-padding` | whitespace-padding | MEDIUM（非空白文字前空白行 ≥40: HIGH） |
| `suspicious-fetch-0` | suspicious-fetch | MEDIUM |
| `ip-address-url-0` | ip-address-url | MEDIUM |
| `hidden-unicode-3` | hidden-unicode | MEDIUM |
| `untrusted-install-0` | untrusted-install | MEDIUM |
| `untrusted-install-1` | untrusted-install | MEDIUM |
| `vendored-node-modules` | vendored-node-modules | MEDIUM |
| `hidden-folder-not-scanned` | hidden-folder-not-scanned | MEDIUM |
| `insecure-http-0` | insecure-http | LOW |
| `external-link-0` | external-link | LOW |
| `dangling-link` | dangling-link | LOW |
| `reference-escapes-root` | reference-escapes-root | HIGH |
| `reference-check-incomplete` | reference-check-incomplete | LOW |
| `content-tampered` | content-tampered | MEDIUM |
| `content-oversize` | content-oversize | MEDIUM |
| `content-missing` | content-missing | LOW |
| `content-unexpected` | content-unexpected | LOW |
| `shell-chain-0` | shell-chain | INFO |
| `low-analyzability` | low-analyzability | INFO |
| `tier-stealth` | tier-stealth | CRITICAL |
| `tier-destructive-network` | tier-destructive-network | HIGH |
| `tier-network-heavy` | tier-network-heavy | MEDIUM |
| `tier-interpreter` | tier-interpreter | INFO |
| `tier-interpreter-network` | tier-interpreter-network | MEDIUM |
| `cross-skill-exfiltration` | cross-skill-exfiltration | HIGH |
| `cross-skill-privilege-network` | cross-skill-privilege-network | MEDIUM |
| `cross-skill-stealth` | cross-skill-stealth | HIGH |
| `cross-skill-cred-interpreter` | cross-skill-cred-interpreter | MEDIUM |
| `disguised-executable` | disguised-executable | HIGH |
| `python-bytecode` | python-bytecode | HIGH |
| `executable-artifact` | executable-artifact | MEDIUM |
| `archive-artifact` | archive-artifact | INFO |
| `uncertain-header` | uncertain-header | INFO |
| `ssrf-metadata-0` | ssrf-metadata | CRITICAL / HIGH ([上下文](/docs/understand/audit-engine#sensitive-destinations)) |
| `ssrf-internal-0` | ssrf-internal | MEDIUM |
| `ssrf-dynamic-0` | ssrf-dynamic | MEDIUM |
| `unsafe-deserialization-python` | unsafe-deserialization | HIGH |
| `unsafe-deserialization-yaml` | unsafe-deserialization | HIGH |
| `unsafe-deserialization-torch` | unsafe-deserialization | HIGH |
| `unsafe-deserialization-php` | unsafe-deserialization | HIGH |
| `unsafe-deserialization-ruby` | unsafe-deserialization | HIGH |
| `unsafe-deserialization-js` | unsafe-deserialization | HIGH |

在 `audit rules --format json` 中，上表标有 *上下文* 的规则在保持内置 CRITICAL 级别和正则时带有 `"severityContext": "python-inert"`。设置严重级别或替换正则后，降级不再适用，该字段随之消失。

## 子命令

| 子命令 | 说明 |
|-----------|-------------|
| `rules` | 浏览、启用和禁用 audit 规则 |
| `rules disable <id>` | 按 ID 禁用单条规则 |
| `rules disable --pattern <p>` | 禁用所有匹配某个 pattern 的规则 |
| `rules enable <id>` | 按 ID 重新启用单条规则 |
| `rules enable --pattern <p>` | 重新启用所有匹配某个 pattern 的规则 |
| `rules severity <id> <level>` | 覆盖单条规则的 severity |
| `rules severity --pattern <p> <level>` | 覆盖某个 pattern group 中所有规则的 severity |
| `rules reset` | 移除所有自定义规则（恢复内置默认值） |
| `rules builtin` | 显示内置规则是否运行，以及由哪个文件决定 |
| `rules builtin off` | 关闭所有内置规则，包括后续新增的规则；没有 `--yes` 时先确认 |
| `rules builtin on` | 连同覆盖一起重新开启内置规则 |
| `rules init` | 创建初始 `audit-rules.yaml`（等同于 `audit --init-rules`） |

## 另请参阅

- [`audit`](/docs/reference/commands/audit) — 主要的 audit 命令参考
- [Audit Engine](/docs/understand/audit-engine) — 引擎工作原理（威胁模型、风险评分、分级）
- [Securing Your Skills](/docs/how-to/advanced/security) — 面向团队的安全指南
- [CI/CD Skill Validation](/docs/how-to/recipes/ci-cd-skill-validation) — 流水线自动化 recipe

## 文件适用范围 {#file-applicability}

可选的 `files` 列表采用 Go `path.Match` 语法（`*`、`?`、字符类）。不含 `/` 的 `*.py` 匹配任意深度的文件名；含 `/` 的 `scripts/*.php` 匹配相对于扫描技能根目录的完整路径，`*` 不跨越 `/`，不区分大小写。单文件扫描使用文件名；原始内容扫描使用传入的文件名。此字段只筛选已收集的文件，不增加可扫描类型。

绝对路径、空模式、空路径段和 `.`/`..`、反斜杠、冒号、无效字符类及递归 `**` 均会被拒绝，包括禁用规则和没有匹配对象的覆盖。省略时保留继承范围，`files: []` 清除限制。支持 ID 和模式级覆盖，ID 优先。完整正则替换也会替换适用范围和内置调用检查。`audit rules --format json` 返回非空的有效 `files` 列表。

```yaml
rules:
  - id: unsafe-deserialization-python
    files: ['*.py', 'scripts/*.txt']
```
