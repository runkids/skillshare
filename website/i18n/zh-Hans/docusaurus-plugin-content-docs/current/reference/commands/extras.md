---
sidebar_position: 2
---

# extras

管理与 Skill 一起同步的非 Skill 资源（rules、commands、prompts 等）。

## 概述

Extras 是 skillshare 管理的额外资源类型 —— 可以把它们理解为"给非 Skill 内容用的 Skill"。常见用例包括在各工具间同步 AI rules、编辑器 commands 或 prompt 模板。

每个 extra 都有：
- 一个**名称**（例如 `rules`、`prompts`、`commands`）
- 一个**source 目录** —— 可通过 `extras_source` 或每个 extra 各自的 `source` 配置，默认为 `~/.config/skillshare/extras/<name>/`（global）或 `.skillshare/extras/<name>/`（project）
- 一个或多个用于同步文件的 **target**

在仪表板中，**Extras → Folders & files** 会列出每个 extra 及其 targets 和模式：

![Extras › Folders & files：rules 和 commands 同步到各自的 targets](/img/extras-folders.png)

## 命令

### `extras memory` {#extras-memory}

在支持斜杠命令的工具中，试试 `/skillshare memory 帮我整理过去的记忆` 或 `/skillshare memory 帮我做梦`。前者查找重复笔记和失效链接，后者比较不同事件中的经验。Agent 会先提出建议，等你同意才修改。

管理 `memory` extra 中的共享 Markdown 笔记，可用任意文本编辑器编辑。
[记忆共享教程（英文截图）](../../how-to/daily-tasks/sharing-memory)演示创建、目录浏览与跨 Agent 使用。

| 子命令 | 行为 |
|---|---|
| `init` | 创建没有 targets 的 memory extra，补上缺少的 `index.md`、`learned.md`，保留现有文件和设置。`INDEX.md` 和 `LEARNED.md` 视为已存在。`--log` 会在已在使用的文件夹中开启[变更日志](#change-log) |
| `list` | 列出笔记；`--search <text>` 忽略大小写搜索路径和内容，包含子目录 |
| `recall <query>` | 按相关性列出段落、路径、行号范围和摘要。`--limit <n>` 可设为 1–50（默认 5）。加上 `--include-superseded` 可直接搜索旧版内容，加上 `--include-archived` 可搜索已归档的笔记。`--include-skipped` 会加入[已声明文件夹](#memory-frontmatter)跳过的笔记。 |
| `doctor` | 只读检查无法读取的笔记、失效的索引链接、未列入索引的笔记、无效的替代关系及无法使用的 frontmatter。任何一层文件夹有 `index.md` 与 `INDEX.md` 并存时，报告为 `index_conflict`；合并之前不会对这两份提出其他修复。另标出超过 4,000 个 Unicode 码点的索引，以及统一空白后达到 80 个码点的重复段落正文。 |
| `recap` | 汇总最近 `--days <n>` 天（1–365，默认 7）哪些笔记有变动，并列出当前 `doctor` 的检查结果。只读；不会输出笔记内容，也不会 fetch。 |
| `brief` | 依次放入索引的 `## Pinned`、可选的进行中任务 ID 与状态（`--handoffs`）、`--query <text>` 的匹配段落和其余链接路径。`--budget <n>` 按 Unicode 码点计算（1–20,000，默认 2,000）。置顶内容超限时报错。JSON 包含 `omitted` 和 `truncated`。 |
| `handoff` | 列出进行中的任务。加上 `<id> --from <file>` 或 `<id> --from -` 预览新的本地交接记录，再加 `--apply` 保存。 |
| `resume <id>` | 单纯读取不会接手。用 `--claim <owner>` 接手待处理任务，或用 `--complete` 完成任何进行中的任务。两者都要使用最近一次 `resume <id> --json` 获取的 `--version <hash>`。 |
| `show <note.md>` | 读取笔记；`--json` 包含 `version` hash |
| `write <note.md> --from <file\|->` | 从文件或 stdin 读取内容；创建时不指定 `--version`，更新须使用最近读取的 version |
| `archive <note.md> --reason <text> --version <hash>` | 把笔记标为不再适用。原因只能一行。文件留在原位 |
| `restore <note.md> --version <hash>` | 只移除归档用的键，其他不变 |
| `delete <note.md> --version <hash>` | 备份后删除指定版本，拒绝过期或缺少的 version |
| `instructions` | 输出指向实际 source 目录的读取指引；块会写明磁盘上实际的索引文件名；没有索引时让 Agent 改用搜索；`--update-mode passive`（默认）让 Agent 提出值得记的事实、只在用户要求时更新笔记，`--update-mode active` 让 Agent 把这类事实保存在这里而不是工具自己的记忆、拿不准时先提议 |

各子命令支持 `--json` 和 `--help` / `-h`。可用 `--global` / `-g` 或 `--project` / `-p` 选择范围。

项目工作请在项目根目录使用 `-p`。不属于单个项目的工作用 `-g`。`handoff -g` 列出本机所有未完成的交接，并标明各项目的工作目录。`resume <id> -g` 和 `brief --handoffs -g` 仅读取全局交接。不同范围可使用相同 ID。
未指定时自动判断 scope。默认 global 路径为 `~/.config/skillshare/extras/memory/`，
project 为 `.skillshare/extras/memory/`；沿用现有 extras source 覆盖设置。

Recall 直接搜索本地 Markdown，无需数据库。查询不区分大小写，按空白和常见标点分词。子章节可通过上级标题补足关键词。完整词优先于相邻汉字的部分匹配。同分时按标题、关键词提示、路径和行号排序。开发测试用模拟笔记评估检索质量。

摘要 JSON 的 `budget` 和 `used` 分别为上限与返回文本的 Unicode 字符数。`archived` 和 `superseded` 统计当前文件夹内已归档和已被替代的笔记，`skipped` 按原因统计其他略过的笔记。匹配段落包含主题 `topic` 和匹配词 `matched`。

仅限项目记忆。在 `x-skillshare-watch` 中列出项目文件，例如 `README.md#Build` 或 `ui/package.json`。使用相对于项目根目录的路径和完整标题。若文件比笔记新，`doctor` 和 `recap` 会显示 `source_changed`。无法确认文件或章节时显示 `source_missing`。章节检查仅读取 1 MiB 以内的 UTF-8 Markdown，跳过符号链接和隐藏路径。切换版本可能改变时间戳，保存笔记会重置比较基准。这两种结果都不会隐藏或更改笔记。

#### 读取与修改段落 {#memory-passages}

请始终使用同一范围（项目用 `-p`，全局用 `-g`）。将 `recall` 的行号传给 `show --lines A:B --json`，即可获取原文和整个文件的 `version`。行号从 1 开始，包含首尾两行。使用 `write --lines` 时带上版本，只提供要替换进去的非空正文。修改 frontmatter 请编辑整个文件。

```bash
part=$(skillshare extras memory show ci.md --lines 5:7 --json -p)
printf '%s\n' "$part" | jq -r .content
version=$(printf '%s\n' "$part" | jq -er .version)
skillshare extras memory write ci.md --lines 5:7 --version "$version" --from ./replacement.txt --preview --json -p
skillshare extras memory doctor --suggest --json -p
```

`write --preview` 会检查草稿，不会保存。对比原文件的 `location` 和草稿的 `peer`。新建文件时省略 `--version` 和 `--lines`。核对内容并获得同意后，使用相同输入去掉 `--preview` 再执行。若版本有变，请重新读取。

`doctor --suggest` 改为列出待核对的笔记。两种检查最多列出 20 条建议，附路径和行号。如有省略或无法读取的项目，会显示 `omitted` 和 `unreadable` 数量。相似文字和潜在冲突仅供参考，请核对来源、复查日期和替代关系，再决定是否合并或归档。两种检查均不会修改笔记。

#### 敏感信息 {#sensitive-information}

请把记忆文件夹当成公开的：它可能被同步、分享，或推送到公开的仓库。密码、token、密钥、个人或客户数据、私有链接、主机和路径，都不要写进笔记、文件名、标题、索引、日志、来源、交接和 commit，也不要写进 `AGENTS.md` 等指令文件。无论笔记是按要求保存还是自动保存，指引区块和仪表板复制的每段 prompt 开头都是这条规则。

第二道检查：如果变更加入了看起来像 token、私钥、`password: <值>`、`Authorization: Bearer <值>` 或带有登录信息的网址，CLI 和仪表板会拒绝保存这份笔记、文件名、归档原因或交接。当变更加入此类值时，仪表板也会拒绝保存 `AGENTS.md` 等指令文件。错误信息、`log.md` 和操作日志都不会重复那个值。`$TOKEN`、`${VAR}` 这类引用，以及 `your_password_goes_here` 这类明确的占位文字可以通过。交接会记录项目的路径，因此路径看起来像凭据时也会拒绝保存。已经含有敏感值的笔记仍然可以编辑，你也可以把值去掉。如果恢复备份会把那个值带回笔记，恢复会被拒绝，备份则保留。

已经看起来含有凭据的笔记，`recall` 和 `brief` 会整篇略过，包括 `## Pinned` 里的条目，没有标志可以加回来。`skipped.sensitive` 是这类笔记的数量。搜索词或任务本身含有凭据时会被拒绝。`doctor` 以 `sensitive_note` 报告，只列出路径；问题出在文件名时则显示 `[hidden]`。`git_root` 设为 `extras` 或 `root` 时，只要要分享的记忆笔记或指令文件看起来含有凭据，`commit` 和 `push` 就会停止，加上 `--dry-run` 也一样。

这道检查有限制：

- Agent 或编辑器直接修改文件时，不会经过这道检查。
- 你自己运行的 Git 命令不会经过这道检查。
- 它无法认出所有秘密，也不会检查个人数据。
- 已经去掉的值仍然在本机备份和 Git 历史里。请撤销或更换它。

#### 被植入的指令 {#memory-planted-instructions}

每个已连接的 Agent 都读同一份笔记，所以只要一行被植入的指令，就可能影响全部。指引会写明：笔记可以记录偏好，但不能授权操作、放宽安全规则或推翻用户的决定。

`doctor` 也会用 `suspicious_note` 报告可疑的行：要 Agent 忽略先前的指令、对用户隐瞒动作，或永久记住安全检查已停用；另外也包括以 `SYSTEM:` 这类标签开头的隐藏注释，以及某些看不见的字符。它只列出路径、行号和类型，不会列出内容。这项警告不会修改笔记，也不会让它从 `recall` 和 `brief` 消失。已归档的笔记不检查；含有凭据的笔记要先去掉那个值，才会检查。

它只认得少数常见的英文写法，而且要写在同一行，也不检查某些语言需要的字符（例如零宽连字），没被报告不代表安全。为了说明攻击手法而引用这类文字的笔记也会被报告。请先确认那一行从哪里来，再删除或改写。要拦下动作本身，请用 Agent 的权限设置或 [hook](/docs/reference/commands/hooks)。

#### 记忆笔记的 Frontmatter {#memory-frontmatter}

Frontmatter 是可选的。Skillshare 读取 [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md) 的这些键，以及自己的 `x-skillshare-*` 键。编辑时只改动相关的键。其他键、注释和换行符保持原样。

| 键 | 作用 |
|---|---|
| `status` | `draft`、`stable` 或 `deprecated` |
| `superseded_by` | 配合 `status: deprecated`，指向替代这篇的笔记 |
| `stale_after` | 从这个日期起 `doctor` 报告 `review_due` |
| `verified`、`generated`、`sources` | 保留给读者。Skillshare 从不写入，也从不打开任何来源 |
| `x-skillshare-review-interval` | 例如 `90d`。确认复核时据此给出下一个 `stale_after` |
| `x-skillshare-watch` | 一个项目文件或列表，例如 `README.md#Build` |
| `x-skillshare-log` | 在根索引中：`true` 会把变更记录到 `log.md` |
| `x-skillshare-archived-at`、`x-skillshare-archive-reason` | 由 `archive` 写入，由 `restore` 移除 |

在空文件夹中执行 `init` 会在新的 `index.md` 写入 `okf_version: "0.3"` 和 `x-skillshare-log: true`。根目录带有这个键的文件夹，`recall` 和 `brief` 会跳过所有 `index.md` 和 `log.md`、草稿、未知状态，以及 `deprecated` 但没有替代笔记也没有归档日期的笔记。跳过的数量在 `skipped` 中报告；`recall --include-skipped` 会搜索它们。没有这个键的文件夹仍会搜索以上全部内容。`init` 从不在已有笔记的文件夹中添加 `okf_version`。

`doctor` 将无法使用的 frontmatter 报告为 `metadata`，并附带 `reason`。Frontmatter 不是有效 YAML 的笔记仍可被搜索到。

要标记整篇笔记已被替代，请写明替代它的笔记。

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

路径相对于旧笔记；以 `/` 开头时则相对于记忆文件夹。Recall 和 brief 的索引链接会沿有效的替代关系找到最新笔记。目标缺失、出现循环，或替代它的笔记是草稿等不会进入搜索的笔记时，会保留旧笔记并警告。在声明此格式的文件夹里，替代关系也可能停在一篇只有 `deprecated` 的笔记。这时整串都没有当前版本，搜索会跳过它们，`doctor` 会报告 `replacement_deprecated`：请把最后那篇的 `superseded_by` 指向更新的笔记，或将它归档。`show` 始终读取指定文件。

:::caution 从 v0.38.10 升级
v0.38.10 会读取 `> Superseded by [Current workflow](workflow.md)` 这一行。现在它只是普通文字，所以使用它的笔记会重新出现在 `recall` 和 `brief` 中。Skillshare 不会转换，请自行修改这类笔记：

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

`doctor` 会把这类笔记报告为 `legacy_replacement`，并附上行号。它不会改动笔记：请先确认指向的笔记仍是现行内容。你也可以执行 `skillshare extras memory list --search "> Superseded by"`。

多人共用文件夹时，请先让所有人更新：v0.38.10 会把已被取代和已归档的笔记当成现行内容，在那里运行 `init` 还会多出第二份索引 `INDEX.md`。
:::

笔记不再适用、也没有新笔记替代时，用刚读到的 version 归档它。

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

归档会在笔记的 frontmatter 中添加这些键。正文逐字节不变，旧版本和其他写入一样会先备份。

```yaml
status: deprecated
x-skillshare-archived-at: "2026-12-31"
x-skillshare-archive-reason: "Runner retired"
```

`recall` 和 `brief` 会跳过已归档的笔记，`list` 会标出归档日期和原因。`show` 仍会输出文件。`restore` 会移除这些键并放回之前的 `status`，所以笔记会和归档前完全相同。仅为 `deprecated` 的笔记并未归档，因此 `restore` 会拒绝处理。索引和经验文件不能归档；在声明此格式的文件夹里，其他 `index.md` 和 `log.md` 也不能。指向已归档笔记的链接不会自动移除：`doctor` 会以 `archived_link` 列出，并指明链接写在哪一份索引。只有声明此格式的文件夹才会检查子文件夹的索引。JSON 会在笔记上加 `archived`（日期）和 `archive_reason`，在 recall 结果上加 `archived`。

`doctor` 根据 `stale_after` 中的日期报告 `review_due`。提醒本身不会隐藏或更改笔记。没有日期的笔记不会过期。在声明此格式的文件夹里，只有 `deprecated` 的笔记不会有 `stale_after` 或 `x-skillshare-watch` 的提醒。

想让段落能用它没写到的词找到，请在该段落里加一行提示。

```md
## Release checklist

> Keywords: publishing, ship, 發版
```

查询词只匹配提示时仍会找到该段落，JSON 结果会把它列在 `keywords`。匹配的词数和标题匹配数相同时，由提示找到的段落排在由正文找到的段落前面。同样的文字放在代码块里只算普通内容。

记忆文件夹已 commit 到 Git 时，`recap` 会拿笔记和时间段开始前最后一个本地 commit 比较。每份笔记只算一次：新增、编辑、被替代、归档、恢复或移除；从未 commit 的笔记列为未 commit。没有可用的历史时，列出[变更日志](#change-log)记录的内容：每份笔记只列一次，附上最后的状态和所有记录到的事件。这是做过的操作，而不是两个时间点的比较。日志中没有提到的笔记会列为已修改，并附上文件时间。没有日志时只列出文件修改时间，而 checkout、复制或同步都可能改变这些时间。JSON 会返回 `mode`（`git`、`log` 或 `file_times`）、`days`、`since`、`baseline`、`baseline_date`、`counts`、`changes`、`limitations` 和 `suggestions`。在 `log` 模式下，变更也可能是 `moved`，并带有 `from` 和 `events`。记录为已删除、但文件又出现的笔记会算作已修改。另一篇笔记用了已删除笔记的路径时，同一路径可能出现两次。每项限制都有 `code`：`log`、`log_starts_in_period`、`log_empty`、`log_unreadable`、`file_times`、`no_git`、`untracked_root`、`shallow_history`、`partial_clone`、`baseline_too_large`、`git_failed`、`history_starts_in_period`、`uncommitted` 或 `unreadable`。shallow 或 partial clone 不会被加深或下载。

#### 搜索结果 {#search-results}

在 `recall` 或 `brief --query` 中添加 `--related` 即可沿同一笔记库内的 Markdown 链接和反向链接多找一层。直接匹配的段落优先，`recall` 只补到 `--limit`，摘要则在字数限制内最多多加五篇。`related_to` 指出应用替代关系后的来源笔记，`relation` 标记 `link`（出链）或 `backlink`（入链）。

给 Agent 准备上下文可用 `brief --query release --related --compact --json`。`--compact` 只列出入选的段落，有查询时也省略索引路径列表。置顶规则仍优先，字数上限只计算正文，JSON 字段另计。

`recall` 和 `brief` 每次都会检查本地 Markdown 文件，并可复用内存中未变更的段落。笔记较多时，本地缓存也会保留可重建的搜索过滤数据，仅含内容哈希和位集合。匹配较多关键词的段落排在前面，其次是以完整单词匹配、出现在标题、属于关键词或出现在路径中的段落。匹配程度相同时，每篇笔记先各列一段，才会列出同一篇的第二段。组合式与分解式的重音字母视为相同。找不到完整的词时，中文、日文片假名、韩文、泰文、老挝文、高棉文和缅甸文会改找词的一部分，这类结果标为 `partial`。

| JSON | 含义 |
|---|---|
| `version` | 文件版本，`write` 和 `archive` 需要它 |
| `matched`, `missing`, `partial` | 找到的内容，以及完全没找到的词 |
| `where` | `heading`、`path`、`keywords`（也包含标签、标题与描述）、`frontmatter`、`text`，或代表上层标题的 `context` |
| `replaces`, `via` | 这篇笔记取代的旧笔记。只有旧笔记匹配时才有 `via`，此时 `matched` 和 `where` 描述的是旧笔记 |
| `state` | 没有结果时：`missing`（没有文件夹）、`empty`（还没有笔记）或 `no_match` |
| `skipped`, `left_out` | 按原因列出所有跳过的笔记，以及其中匹配所有关键词的笔记：`archived`、`superseded`、`index`、`log`、`draft`、`deprecated`、`status` 或 `sensitive`。`skipped` 不计入已归档或已取代的笔记，`left_out` 不计入 `sensitive` 笔记 |
| `unreadable` | 无法读取的文件，文件夹以 `/` 结尾。其余内容仍会搜索 |

文本输出会用文字说明相同的信息。`brief` 把这些提示写到标准错误，因此输出可以直接粘贴。

#### 变更日志 {#change-log}

`init` 创建的文件夹带有 `log.md`，因此没有 Git 也有历史记录。CLI 或仪表板更改笔记时，Skillshare 会添加一行，最新的日期排在最前：

```markdown
# Memory Update Log

## 2026-12-31

- **Creation**: [deployment.md](deployment.md)
- **Archive**: [deployment.md](deployment.md)
- **Move**: [old.md](old.md) → [new.md](new.md)
```

事件包括 Creation、Update、Deprecation（指定了替代笔记）、Archive、Restore、Deletion 和 Move。每个条目记录日期、事件和路径，从不记录标题、内容或归档原因。同一天内同一份笔记的多次 Update 合并为一个条目，中间改过其他笔记也一样。其他事件都会保留，在这些事件之后的更新会再记录一次。第一个事件会创建这个文件。从 **Settings → Backup → Files** 恢复笔记会记为 Restore。索引或日志本身的变更不会记录，`extras collect`、Git pull 和在其他工具中做的编辑也不会。

已在使用的文件夹，要你主动开启才会有日志：

```bash
skillshare extras memory init --log -g
```

这个命令会在根索引中添加 `x-skillshare-log: true`，不会改动你的笔记。和不带选项的 `init` 一样，缺少索引或经验文件时会创建。如果索引或日志以两种拼写同时存在、索引的 frontmatter 无效、日志是链接，或文件夹中已有 `log.md`，但索引没有用这个键或 `okf_version` 表明它是日志，命令会在更改任何内容之前停止。遇到最后一种情况，请先重命名该笔记。要停止记录，把这个键设为 `false`；`init --log` 会重新开启。

日志开启期间，根目录的新笔记不能命名为 `log.md`。搜索、`list --search`、Brief、索引建议和 recap 计数都不包含根目录的 `log.md`。在没有声明此格式的文件夹中，其他 `log.md` 仍是普通笔记。

`log.md` 即将超过 1 MiB 时，Skillshare 会先在本机的 [`backup files`](./backup.md#file-history) 备份并验证完整日志，再移除较早的自动记录。含手写文字的段落会保留。“近期更改”仅读取当前日志。

即使无法更新日志，笔记仍会保存。这时 CLI 和仪表板会说明，JSON 中会有 `log_error` 说明原因；原因已知时还有 `log_code`：`format`、`full`、`conflict`、`kind`、`index`、`busy` 或 `secret`（笔记的文件名看起来像凭据）。如果两台电脑在同一天添加条目，Git 可能报告 `log.md` 冲突；像处理其他笔记一样解决即可。

在仪表板中，请用 **更多操作 → 归档笔记** 和 **恢复**、搜索的 **包含已归档的笔记** 开关，以及 **Memory → 近期更改**。

任务 ID 以 ASCII 英文字母或数字开头，仅可使用英文字母、数字、`_` 和 `-`，最长 64 个字符。交接仅保存在本机。全局交接不记录分支或 commit。项目文件夹消失后，仍可在全局仪表板标记完成。完成后文件保留，仍可按 ID 读取。删除已完成的交接后即可重用 ID。全局页面的“全部删除”包含所有项目中已完成的交接。删除会移除列表项，备份仍保存在本机的 `extras/backups/`，不会释放交接内容所占的磁盘空间。可以从“备份 → 文件”恢复。导出前请检查敏感内容。

用 `handoff --completed` 列出已完成的交接。读取最新的 `version`，用 `handoff <id> --delete --version <hash>` 预览，加上 `--apply` 才会先备份再删除。只能删除已完成的交接。JSON 返回 `path` 和 `backup_id`。恢复时请用备份 ID，即使项目文件夹已不存在也能恢复。

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

笔记须为相对 `.md` 路径、UTF-8，最多 1 MiB；排除隐藏文件、隐藏目录和内部符号链接。过大或非 UTF-8 文件仍列出并标为不支持，其他正常笔记仍可使用。`wiki/architecture.md` 会自动创建目录。Dashboard 提供目录树、**更多操作 → 查看源代码** / **查看预览**、**复制文件路径**、**Edit**、**Delete note** 和 **History**。**Move or rename** 可输入新的相对 `.md` 路径，创建缺少的文件夹，保留内容和权限，并拒绝同名目标或过期版本。移动前会在旧路径备份；Markdown 链接需自行修复。请将供 agent 指引读取的入口（索引）保留在来源根目录。

保存检查最近读取的 version。冲突会保留草稿，显示最新保存内容供比较。**Save my draft** 须确认，使用更新后的 version，备份已保存内容后再替换。删除也须确认、检查版本并备份。**History** 和删除后的恢复链接会打开 Backup 页面的 **文件** 标签页，以笔记的绝对路径筛选。CLI 可用 `backup files show <absolute-path>` 和 `backup files restore <absolute-path> <id>`。

**New note** 的 **Link from index.md**（或你的索引实际使用的名称）在索引可读取时显示并默认勾选，于文件末尾附加链接，检查 version 并备份。失败仍保留新笔记。在未索引的笔记上选择 **添加 → 添加到 index.md**，确认前先核对链接。失效链接可用 **记忆检查 → 修复此项** 应用建议的替换或移除操作，没有合适建议时请手动编辑。 CLI 写入不会新增索引链接。

在 Memory 标签页最上方，对尚未连接的文件选择 **连接**，或选择 **设置** 一次更改多个。选择目标和保存方式。 **保存前询问** (`passive`) / **自动保存** (`active`). 检查预览后点击 **修改 N 个文件**。 共用同一文件的目标会一起更改。可在 **设置** 切换模式或选择 **移除指引**。 设置状态只反映文件内容。共享文件未同步时请先同步。无法读取的文件会跳过，手动修改或格式错误的块会保留。要舍弃自己在块里做的修改，点击旁边的 **如何修复**，检查差异后选择 **换回标准文字**。文件会先备份。预览后若文件变动，需重新确认。 目标可能从多个文件读到指引，例如自己的文件和共享文件。如果一段要先问、一段自动保存（`mixed_modes`），点击旁边的 **处理**，选一种做法并检查更改：它读到的文件中，做法不同的都会改成你选的那种。之后切换共享文件时，读它的目标所读到的其他指引也会一起切换。 保留其他内容与指派，修改前会备份。

先连接至少一个目标，再打开 Memory 标签页最上方的 **详情**，选择 **检查能否读取**。 读取提示不含临时验证值。请手动检查实际读取事件、完整路径与返回值；没有保证可用的读取 telemetry。

在 Memory 标签页最上方打开 **设置**，选好什么时候保存笔记，点击 **复制指引**，再粘贴到 **Extras → AGENTS.md** 中 Agent 会读取的文件。 Project 内的来源路径相对于 **project root**，不依 instructions 文件位置；外部或 global 来源以 `~` 开头表示，在主文件夹之外时改写成找出它的命令，移动后须重新生成。CLI `instructions` 也输出相同的 scope/hash 块。不启用 native automatic memory、自动学习或 Obsidian 集成。

### `extras init`

全局模式下，CLI 会将目标相对路径转换为基于当前目录的绝对路径保存。在仪表板或配置文件中，请使用绝对路径或以 `~/` 开头的路径。

创建一个新的 extra 资源类型。

```bash
# 交互式向导
skillshare extras init

# CLI flags
skillshare extras init <name> --target <path> [--target <path2>] [--mode <mode>]

# 单文件 extra
skillshare extras init <name> --file <filename> [--as <filename>] --target <path> [--source <dir>] [--mode <mode>]
```

向导会在输入名称后询问 **What do you want to sync?**：**Folder** 或 **Single file**。

**Options:**

| Flag | Description |
|------|-------------|
| `--target <path>` | Target 目录路径（可重复） |
| `--file <filename>` | 只同步 source 目录中的这个文件，创建一个[单文件 extra](#single-file-extras)。必须是单纯的文件名，不能包含 `/` 或 `\` |
| `--as <filename>` | 写入每个 target 的文件名（默认为 `--file` 的名称）。需要搭配 `--file` |
| `--mode <mode>` | Sync mode：`merge`（默认；target 文件名为 `.goosehints` 时为 `copy`）、`copy` 或 `symlink`；`import` 仅可搭配 `--file` |
| `--flatten` | 将子目录中的文件直接同步到 target 根目录（不能与 `symlink` mode 或 `--file` 一起使用） |
| `--include <pattern>` | 只同步匹配的文件（[文件筛选](#choosing-files)），可重复。不能与 `symlink` mode 或 `--file` 一起使用 |
| `--exclude <pattern>` | 跳过匹配的文件（[文件筛选](#choosing-files)），可重复。不能与 `symlink` mode 或 `--file` 一起使用 |
| `--source <path>` | 该 extra 的自定义 source 目录（覆盖 `extras_source` 和默认值；project mode 下为相对于项目根目录的路径） |
| `--force` | 如果 extra 已存在则覆盖 |
| `--no-tui` | 跳过交互式向导，仅使用 CLI flags |
| `--project, -p` | 在 project 配置（`.skillshare/`）中创建 |
| `--global, -g` | 在 global 配置中创建 |

:::note
全局模式下，`extras init` 会以运行时的目录解析相对的 `--source` 路径。如果旧版全局 extra 在 `config.yaml` 中的 `source` 仍是相对路径，请先改为绝对路径或以 `~/` 开头的路径，再执行同步。项目模式请使用项目根目录内的相对路径。
:::

**Examples:**

```bash
# 将规则同步到 Claude Code 和另一个文件夹
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# 使用自定义 source 目录
skillshare extras init rules --target ~/.claude/rules --source ~/company-shared/rules

# 用新的 targets 覆盖一个已存在的 extra
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# project 范围的 extra，使用 copy mode
skillshare extras init prompts --target .claude/prompts --mode copy -p

# 以扁平方式同步 agents（像 Claude Code 这样的工具只能发现扁平文件）
skillshare extras init agents --target ~/.claude/agents --flatten

# 同步一个文件，并在 target 中重命名
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
```

`~/shared/rules` 是普通文件夹。请在 Cursor 设置中管理用户规则。要同步项目规则，请在项目根目录运行以下命令，并在同步前将 `.mdc` 文件放入 `.skillshare/extras/cursor-rules/`。

```bash
skillshare extras init cursor-rules --target .cursor/rules -p
# .skillshare/extras/cursor-rules/*.mdc
skillshare sync extras -p
```

`extras init` 保存配置，并在需要时创建源目录。它不会创建源文件，也不会执行同步。对于文件夹，它会显示解析后的源目录。对于单个文件，它会显示源文件和目标文件的完整路径：

```
  Source    ~/dotfiles/prompts/system.md
  Target    ~/.pi/agent/APPEND_SYSTEM.md · merge

✓ Created extra pi-prompt (single file)

Next
  skillshare sync extras  sync it
```

如果 source 文件尚不存在，source 行末尾会显示 `(not found)`，最后一行则为 `Create the source file, then run 'skillshare sync extras'.`

### `extras list`

列出所有已配置的 extras 及其同步状态。默认启动交互式 TUI。在 global 模式下，列表还会包含项目在 [`projects`](/docs/reference/targets/configuration#projects) 中声明的 extras，名称为 `<project>@<extra>`；TUI 可以像编辑其他 extra 一样编辑它们：`e` 更改某个 target 的模式或 flatten 设置，`d` 移除该 extra，并把它投放的文件从项目文件夹中取走。参见[项目的 extras](#project-extras)。

```bash
skillshare extras list [--json] [--no-tui] [-p|-g]
```

**Options:**

| Flag | Description |
|------|-------------|
| `--json` | JSON 输出（包含 `source_type`：`per-extra` / `extras_source` / `default`，设置时的每个 target 的 `extension` 字段，以及项目所声明 extra 的 `project`） |
| `--no-tui` | 禁用交互式 TUI，使用纯文本输出 |
| `--project, -p` | 使用 project-mode extras（`.skillshare/`） |
| `--global, -g` | 使用 global extras（`~/.config/skillshare/`） |

#### 交互式 TUI

在 TTY 上，`extras list` 会打开交互式界面：左侧是 extras，右侧是所选 extra 的 targets 和文件。在这里可以新建、移除、同步和收回（collect）extras，也可以更改某个 target 的模式或 flatten 设置。按键列在界面底部。

可以用 `skillshare tui off` 永久关闭 TUI。

#### 纯文本输出

当 TUI 被禁用时（通过 `--no-tui`、`skillshare tui off`，或输出被管道传递）：

```
$ skillshare extras list --no-tui
rules  ~/.config/skillshare/extras/rules · 2 files
✓ ~/.claude/rules  merge
✓ ~/shared/rules  copy

codex-agents  ~/.config/skillshare/agents · 3 files
✓ ~/.codex/agents  extension: codex-agents

2 extras
```

对于[单文件 extra](#single-file-extras)，source 和每个 target 显示的是完整文件路径，而不是目录。

已同步的行只显示图标、路径和 mode；未同步的行会附加一个状态词（`drift`、`modified`、`not synced`、`no source`，或对于 `--force` 也不会替换的 `symlink` target 文件夹显示 `holds files skillshare did not place`；此时列表会提示把这些文件移走）。带有 transform extension 的 target 会显示为 `extension: <name>`，取代 sync mode 的位置（其底层 mode 始终是 `copy`）。

### `extras source`

显示或设置全局 `extras_source` 目录。这是存放 extras source 文件的默认父目录。

```bash
skillshare extras source            # 显示当前值
skillshare extras source <path>     # 设置新值
```

不带参数时，显示当前的 `extras_source` 路径（若为自动检测则显示 `(default)`）。指定路径时，如果已设置 `sources.extras`，则更新该字段，否则更新 `extras_source`。执行 `skillshare extras source '~/shared'` 时，skillshare 会将 `~` 展开为用户主目录。

文件不会被移动，请自行移动。如果之后旧文件夹仍然存在，请运行 `skillshare sync extras --force`：普通的 sync 会保留指向旧文件夹的链接，就像保留任何指向 source 之外的链接一样。

:::note
此命令仅限 global 使用。Project mode 始终使用 `.skillshare/extras/`，不支持 `extras_source`。
:::

**Examples:**

```bash
# 显示当前的 extras_source
skillshare extras source

# 设置为共享目录
skillshare extras source ~/company-shared/extras
```

### 操作一个已存在的 extra

通过 `extras <name>` 更改 target 的 sync mode、flatten 设置或[文件筛选](#choosing-files)，或添加／移除 target。更改 mode、flatten、筛选或添加 target 后，请运行 `skillshare sync extras` 应用。`--remove-target --prune` 也会立即还原或移除受管理的文件。

```bash
skillshare extras <name> --mode <mode> [--target <path>] [-p|-g]
skillshare extras <name> --flatten | --no-flatten [--target <path>]
skillshare extras <name> --add-include <pattern> | --add-exclude <pattern> [--target <path>]
skillshare extras <name> --remove-include <pattern> | --remove-exclude <pattern> [--target <path>]
skillshare extras <name> --add-target <path> [--as <filename>] [--mode <mode>] [--flatten] [-p|-g]
skillshare extras <name> --remove-target <path> [--prune] [-p|-g]
skillshare extras <name> --help
```

**Options:**

| Flag | Description |
|------|-------------|
| `--mode <mode>` | 新的 sync mode：`merge`、`copy` 或 `symlink`；`import` 仅用于[单文件 extras](#single-file-extras) |
| `--flatten` | 启用 flatten（将子目录文件同步到 target 根目录） |
| `--no-flatten` | 禁用 flatten |
| `--add-include <pattern>` | 为 target 添加 include pattern（可重复） |
| `--add-exclude <pattern>` | 为 target 添加 exclude pattern（可重复） |
| `--remove-include <pattern>` | 移除一个 include pattern |
| `--remove-exclude <pattern>` | 移除一个 exclude pattern |
| `--add-target <path>` | 为该 extra 添加一个新 target |
| `--as <filename>` | `--add-target` 的 target 文件名（仅限单文件 extra；默认为 `file`） |
| `--remove-target <path>` | 从该 extra 中移除一个 target（默认仅修改配置） |
| `--prune` | 与 `--remove-target` 一起使用：同时删除该 target 下由 skillshare 管理的文件。对单文件 extra 则改为还原 target 文件。`symlink` target 仅在仍链接到该 extra 的来源时才会删除 |
| `--target <path>` | Target 目录路径（对多 target 的 extra 使用 `--mode` 或筛选标志时必填；省略时 `--flatten`/`--no-flatten` 会应用于所有 target） |
| `--project, -p` | 使用 project-mode extras（`.skillshare/`） |
| `--global, -g` | 使用 global extras（`~/.config/skillshare/`） |

这里的每个命令也都接受 `<project>@<extra>`，用于[项目的 extra](#project-extras)，其 target 路径相对于项目文件夹。

**Examples:**

```bash
# 更改 rules 的 mode（单个 target — 自动解析）
skillshare extras rules --mode copy

# 明确指定 target（多 target 的 extra 必填）
skillshare extras rules --mode copy --target ~/.claude/rules

# 一次性对所有 target 启用 / 禁用 flatten
skillshare extras agents --flatten
skillshare extras agents --no-flatten

# 只同步两个文件到 Claude，其他地方跳过草稿
skillshare extras docs --target ~/.claude/docs --add-include index.md --add-include learning.md
skillshare extras docs --target ~/.cursor/docs --add-exclude "draft*"

# 为已存在的 extra 添加一个新 target（然后 sync）
skillshare extras rules --add-target ~/shared/rules
skillshare extras commands --add-target ~/.config/opencode/commands --mode copy
skillshare extras personal --add-target ~/.claude --as CLAUDE.md --mode import

# 移除一个 target（保留已同步的文件）
skillshare extras rules --remove-target ~/shared/rules

# 移除一个 target 并删除其已同步的文件
skillshare extras rules --remove-target ~/shared/rules --prune
```

也可以通过 TUI（`e` 键）和 Web UI 的 target 菜单进行操作。在 Web UI 中，**Edit target…** 还能修改 target 的文件夹、文件名和文件筛选，**Edit extra…** 可以重命名 extra 或改用另一个 source 文件夹。修改 target 文件夹或 source 文件夹会立即生效：skillshare 会移除它在旧位置创建的链接，以及无法使用文件链接时改为创建的副本，然后同步。`copy` 模式的副本会保留。重命名不会移动 source 文件夹，而是把它记为该 extra 的 `source`。名为 `agents` 和 `memory` 的 extra 不能重命名。

### `extras remove`

从配置中移除一个 extra。

```bash
skillshare extras remove <name> [--prune] [--force] [-p|-g]
skillshare extras remove <project>@<extra> [--prune] [--force]
```

Source 文件会保留。目录 extra 会把已同步的文件留在 target 中；`sync` 只处理配置中的 extra，之后也不会删除它们。加上 `--prune` 可随 extra 一起删除：指向 source 的链接、sync 创建的副本，或仍指向 source 的 `symlink` target。这些文件夹中你自己的文件会保留；与已同步文件同名、但被 sync 跳过或被你修改过的文件也会保留；对于 `copy` target，命令会列出它们。如果某个 target 无法清理，则保留配置条目。[单文件 extra](#single-file-extras) 会先还原 target，再移除配置条目；还原失败时会保留配置，便于重试。

对于[项目的 extra](#project-extras)，`--prune` 作用于项目文件夹：在删除声明之前，先把该 extra 投放到项目文件夹中的内容取走。不加时只删除声明，已投放的文件会保留。

### `extras collect`

将 target 上的本地文件收集回 extras source 目录。文件会被复制到 source，并替换为 symlink。copy mode 的 target 则会保留普通副本形式的文件。[单文件 extras](#single-file-extras) 不支持 collect。

source 中已存在的文件会被跳过。使用 `--force` 可用 target 版本覆盖它们——例如把直接在 copy mode target 中做的修改拉回来。内容已与 source 一致的文件仍会被跳过。

如果有文件收集失败，`collect` 会保留已成功收集的文件，并返回退出码 1。使用 `flatten` 时若发生文件名冲突，即使指定了 `--force --dry-run`，也会返回 1。预览不会向 source 写入文件。

```bash
skillshare extras collect <name> [--from <path>] [--force] [--dry-run] [-p|-g]
```

**Options:**

| Flag | Description |
|------|-------------|
| `--from <path>` | 要从中收集的 target 目录（有多个 target 时必填） |
| `--force`, `-f` | 覆盖 source 中已存在的文件 |
| `--dry-run` | 显示将会收集的内容而不做任何更改 |

**Example:**

```bash
# 从 Claude 收集 rules 回 source
skillshare extras collect rules --from ~/.claude/rules

# 预览将会收集的内容
skillshare extras collect rules --from ~/.claude/rules --dry-run

# 把 target 的修改拉回来，覆盖已有的 source 文件
skillshare extras collect rules --force
```

---

## 项目的 extras {#project-extras}

在 [`projects`](/docs/reference/targets/configuration#projects) 条目中声明的 extra，在上述所有命令和 dashboard 中都以 `<project>@<extra>` 指定，其中 `<project>` 是项目的名称。它们通过 global 配置管理：使用 `-p`，或在带有 `.skillshare/` 的文件夹内，`<project>@<extra>` 这样的名称会失败，并提示改用 `-g`。未知的项目会以 `project not found` 失败。

```bash
# 目录 extra：它的 target 相对于项目文件夹
skillshare extras init app@rules --target .claude/rules

# 没有 --target 的单文件 extra 会投放到项目文件夹
skillshare extras init app@instructions --file AGENTS.md

skillshare extras app@rules --add-target docs/rules
skillshare extras app@rules --mode copy --target .claude/rules
skillshare extras app@rules --remove-target docs/rules --prune
skillshare extras collect app@rules
skillshare extras remove app@rules --prune
```

- **保存位置。** 修改会保存到声明该项目的地方：`config.yaml`，或者对仅保存在本机的项目，保存到本机的注册表。结果会像任何项目修改一样接受检查，另外还有其他 extras 同样要过的文件归属检查。
- **Target 路径** 相对于项目文件夹，`.` 表示文件夹本身。文件夹内的绝对路径会以相对路径存储。离开文件夹的路径（如 `../x`）会被拒绝，并指出该文件夹。已有的 target 用两种写法都可以指定。
- **Source。** 未指定 `--source` 创建的目录 extra 会得到 extras source 下的 `source: projects/<project>/<extra>`，因此两个目录 extra 不会共用项目的整个文件夹。单文件 extra 沿用项目的默认文件夹 `projects/<project>`。相对的 `--source` 以 extras source 为基准解析。
- **最后一个 target 会保留。** 没有 `targets` 的 extra 会投放到项目文件夹，所以 `--remove-target` 会拒绝移除最后一个；请改为移除该 extra。目录 extra 不能对文件夹本身使用 `symlink` 模式。
- `remove` 和 `--remove-target` 上的 **`--prune`** 会清除不再投放的内容：单个文件恢复原状，目录 extra 会失去 sync 放入的文件，extension target 会清除其生成的文件。不加时文件会保留。文件夹缺失的项目也可以编辑。
- 在 dashboard 中，项目的 extras 在其页面的 **Extras** 标签页编辑：**Add extra**、**Edit target**、**Edit extra**（仅重命名；磁盘上不会移动任何东西）和 **Remove**（会询问是否把已投放的文件从项目文件夹中取走）。**Extras** 页面会列出它们，并链接到该标签页。

## Sync Mode

| Mode | Behavior |
|------|----------|
| `merge`（默认） | 从 target 到 source 的按文件 symlink |
| `copy` | 按文件复制；source 中指向文件夹的链接会被跳过并给出警告 |
| `symlink` | 整个目录的 symlink |
| `import` | 仅限[单文件 extras](#single-file-extras)：在 target 文件中加入一行 `@<source file>` |
| `prepend` / `append` | 仅限[单文件 extras](#single-file-extras)：在 target 文件顶部或末尾的受管区块中放入 source 的内容 |

在 `merge` 和 `copy` mode 下，target 文件夹不能位于该 extra 的 source 文件夹内，也不能包含它；`sync extras` 和 `extras collect` 会拒绝。

extra 不能将另一个目录型 extra 的源文件夹、`symlink` 目标或两者下的子文件夹设为目标。即使链接尚未创建或使用 `--force`，此限制仍然适用。请选择其他目标，避免私人文件被同步到另一个 extra 的目的地。

在未开启 Developer Mode 的 Windows 上，`merge` 会复制每个文件而不是链接它，`sync` 会打印 `file links need Windows Developer Mode; copying instead`。之后 `extras list` 和 `status` 会把该 target 显示为 `copy`。这些副本会被追踪，因此之后的 sync 会更新和清理它们、保留你自己的文件，并在文件链接可用后把它们替换为链接。如果你移动了项目，并在下一次 sync 之前删除了来源文件，它的副本会保留并显示警告，因为那可能是唯一的一份；运行 `sync extras --force` 才会移除。参见 [Windows 疑难解答](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead)。

内容相同的本地文件会显示为 `local preserved`；`sync extras` 不会为它们建议使用 `--force`。它们仍是本地文件，不是受管理的链接。

切换 mode 时（例如从 `merge` 切换到 `copy`），下一次 `sync` 会自动将已有的 symlink 替换为新 mode 的格式。指向 source 的链接和失效的链接无需 `--force`。对于文件夹形式的 extra，指向其他位置的链接会像你自己的文件一样保留，直到你使用 `--force`。例外是 target 文件夹本身或其上层文件夹是指向不存在位置的链接：`sync` 会保留该链接并报错，请删除链接，或恢复它指向的文件夹。本地创建的普通文件需要 `--force` 才能被覆盖。切换到 `symlink` 会把整个 target 文件夹替换成一个链接，因此已存在的文件夹（包括存放 `merge` 链接的文件夹）也需要 `--force`；dashboard 的 Sync 页面会把它显示为一项，在使用 **Force** 前保持不变。`--force` 只会替换仅包含 sync 所放置内容的文件夹：指向 source 的链接、仍与某个 source 文件一致的副本（包括 `flatten` 改名后的），以及 sync 记录在该文件夹的 `.skillshare-manifest.json` 中且你未编辑过的 extension 输出和 Windows 副本。extension 输出会在 sync 写入或发现其已是最新时被记录，因此旧版 Skillshare 生成的输出，只要在仍设置该 extension 的情况下运行过一次 sync，就会被计入。如果文件夹中还有你自己的文件，则会保留，sync 会报告其中前几个；请先把它们移走，再重新 sync。`skillshare diff` 和 dashboard 会把这样的文件夹显示为 `holds files skillshare did not place`。

---

## Flatten

某些 AI 工具（例如 Claude Code 的 `/agents`）只在其配置目录的**顶层**发现文件 —— 它们不会递归进入子目录。如果你的 extras source 使用子目录来组织内容，同步后的文件对该工具而言将不可见。

`flatten` 选项通过将所有文件直接同步到 target 根目录来解决这个问题，无论它们在 source 中位于哪一层子目录：

```yaml
extras:
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true
```

**Behavior:**
- `flatten: true`：`source/curriculum/tactician.md` → `target/tactician.md`
- `flatten: false`（默认）：`source/curriculum/tactician.md` → `target/curriculum/tactician.md`

**文件名冲突：** 当两个位于不同子目录的文件同名时（例如 `team-a/agent.md` 和 `team-b/agent.md`），第一个文件生效（按路径字母顺序排序）。后续的冲突会被跳过并给出警告。

**Constraints:**
- 仅适用于 `merge` 和 `copy` mode —— 不能与 `symlink` mode 一起使用
- 使用 `collect` 时，target 顶层的文件会回到它所来自的 source 文件，使用新名称的文件会放在 source 根目录。如果有多个同名的 source 文件，且 `sync` 使用的是子目录中的那个，则编辑过的副本会被跳过并给出警告，使用 `--force` 也一样。target 子目录中的文件，如果 source 中已有同名文件，也是如此
- 如果无法完整扫描 source，`collect` 会停止。即使使用 `--force`，也会跳过 source 中的符号链接。

---

## 选择文件 {#choosing-files}

文件夹 extra 的每个 target 都可以用 `include` 和 `exclude` 只同步部分 source 文件：

```yaml
extras:
  - name: docs
    targets:
      - path: ~/.claude/docs
        include: [index.md, learning.md]
      - path: ~/.cursor/docs
        mode: copy
        exclude: ["draft*", images/]
```

Pattern 使用 `.gitignore` 语法，匹配的是文件在 source 中的路径，在 `flatten` 或 extension 改名之前：

- 不含 `/` 的 pattern 会匹配任意层级：`draft*` 也会跳过 `notes/draft.md`。
- 以 `/` 结尾的 pattern 覆盖整个文件夹，例如 `images/`。`**` 可匹配任意层文件夹。
- 有 `include` 时只同步匹配的文件。`exclude` 在其之后应用。

某个 `include` pattern 没有匹配到任何文件时，`sync` 会发出警告，通常意味着拼写错误。

筛选不再匹配某个文件时，下次 sync 会在 `merge` mode 下移除它的链接，`diff` 会把它列为 `still in source, but no longer goes here`。`copy` mode 不会删除之前复制过去的文件，需要自行删除。筛选不能与链接整个文件夹的 `symlink` mode 一起使用，也不能用于[单文件 extra](#single-file-extras)。`extras collect` 会跳过被 target 筛选排除的文件。

---

## Extension 转换 {#extension-transforms}

有些工具不读取 markdown。Gemini CLI 需要 TOML commands；Codex CLI 需要 TOML agents。target 上的 `extension` 字段会在 sync 期间运行一个外部脚本，将每个 source 文件转换为该 target 的原生格式。

```yaml
extras:
  - name: commands
    targets:
      - path: .claude/commands        # no extension — synced as-is
      - path: .gemini/commands
        extension: gemini-commands           # transform during sync
```

**Resolution** —— 裸名称会解析到 extensions 目录下（global 为 `~/.config/skillshare/extensions/<name>`，project 为 `.skillshare/extensions/<name>`）；路径（`./x.sh`、`/abs/x`）会被直接使用。

**Copy semantics** —— `extension` 隐含 `copy` mode。在带有 `extension` 的 target 上设置 `mode: merge` 或 `mode: symlink` 会报错。

**One-way** —— transform 只从 source 运行到 target。`extras collect` 会跳过带 extension 的 target。

**Overwrite safety** —— 生成的输出遵循与 `copy` mode 相同的冲突规则。输出路径上遗留的指向 source 的 symlink 或失效的 symlink 会被自动替换；你在本地创建的现有普通文件或目录，以及指向其他位置的链接，会被保留并跳过，除非传入 `--force`（使用 `--force` 时，冲突的目录会被生成的文件整体替换）。

### Extension 目录结构

单个可执行文件，或带 manifest 的目录：

```
.skillshare/extensions/gemini-commands/
├── extension.yaml
├── convert.js        # mapping rules you edit
└── md-toml.js        # helper for markdown/frontmatter/TOML
```

`extension.yaml`：

```yaml
run: ["node", "convert.js"]      # explicit command (argv), execed directly
output_ext: toml                  # .md → .toml; omit to keep the source extension
description: "Markdown command → Gemini CLI TOML"
```

没有 manifest 的裸单文件可执行程序会被直接执行（在 Unix 上依赖 shebang），并保留 source 的扩展名。需要改变扩展名的 transform 必须使用目录形式。如果 `output_ext` 使两个 source 文件得到相同的输出路径（例如 `intro.md` 和 `intro.rst` 都变成 `intro.txt`），按路径排序的第一个文件生效，其余的会被跳过并给出警告。

### 执行约定

- Source 文件内容通过 **stdin** 传入，脚本将转换后的内容写到 **stdout**。
- 环境变量：`SS_SRC_PATH`、`SS_REL_PATH`（相对于 source 根目录的路径 —— 对 Gemini 的 `/namespace:command` 命名很有用）、`SS_TARGET_DIR`、`SS_MODE`。
- 非零退出码会将该文件标记为失败；其他文件继续处理。

### 跨平台

该机制本身是跨平台的；某个 extension 能否运行取决于它的解释器。由于 `run` 是一个显式命令，用 `node` 或 `python3` 编写的 extension 可以在 Windows、macOS 和 Linux 上运行。纯 `bash` 脚本只能在有 shell 的环境中运行（Unix，或带 Git Bash 的 Windows）。Node 是参考 extensions 首选的解释器，因为它在各平台上都能统一提供。

### 参考 Extension

skillshare 仓库在 `extensions/` 下提供了示例 extensions（`gemini-commands`、`codex-agents`、`opencode-agents`）。将其中一个复制到你的 extensions 目录并按需调整 —— 它们是参考实现，不会自动安装。每个参考 extension 都让 `convert.js` 保持简短，你只需编辑字段映射；`md-toml.js` 负责读取 markdown、解析简单的 frontmatter 并写出 TOML。

### Recipe: Codex agents

Codex CLI 需要 TOML agents 而非 markdown。由于 `source` 可以指向任意目录，你可以把你的 agents source 复用为 extras source，并用 `codex-agents` 进行转换：

```yaml
extras:
  - name: codex-agents
    source: ~/.config/skillshare/agents   # reuse the agents source
    targets:
      - path: ~/.codex/agents
        extension: codex-agents
```

`skillshare sync extras` 会将每个 `<agent>.md` 转换为 `~/.codex/agents/<agent>.toml`，映射 frontmatter 中的 `name`、`description` 和 `model`，并将 markdown 正文折叠进 `developer_instructions`（其他 frontmatter 字段会被丢弃）。Claude 的模型名称（`inherit`、`opus`、`sonnet`、`haiku`、`fable` 和 `claude-*`）不会写入，Codex 会改用会话的模型。[Codex custom agent schema](https://developers.openai.com/codex/subagents#custom-agent-file-schema) 要求 `name`、`description` 和 `developer_instructions`，因此当解析出的 name、description 或 Markdown 正文为空时，参考 transform 会报出明确的错误。不需要单独再复制一份 agents。

agent target 也可以直接设置 `extension`，不需要 extra。参见[使用 extension 转换 agent](/docs/understand/agents#extensions)。

---

## Recipe：在多个 Agent 之间共享指令

:::tip Dashboard
网页控制台可以帮你完成这些设置，并提供预览、备份和还原按钮：
参见[让多个工具共用一份 AGENTS.md](../../how-to/daily-tasks/sharing-instructions.md)。
它使用的是[单文件 extras](#single-file-extras)，而不是目录。
:::

现在大多数 coding agent 都会读取一个用于常驻指令的 `AGENTS.md`，但每个 agent 都把自己的用户级副本保存在不同的目录中。一个带有多个 target 的 extra，就能把同一个 source 文件分发到所有这些目录：

```bash
skillshare extras init instructions \
  --target ~/.codex \
  --target ~/.config/opencode \
  --target ~/.claude \
  --target ~/.gemini \
  --no-tui
```

把你的 `AGENTS.md` 放到解析出的 source 目录中
（默认是 `~/.config/skillshare/extras/instructions/`），然后运行
`skillshare sync extras`。

| Agent | Global path | Reads `AGENTS.md` |
|-------|-------------|-------------------|
| Codex CLI | `~/.codex/AGENTS.md` | 直接读取 |
| opencode | `~/.config/opencode/AGENTS.md` | 直接读取 |
| Claude Code | `~/.claude/AGENTS.md` | 通过 `CLAUDE.md` import |
| Antigravity | `~/.gemini/AGENTS.md` | 通过 `GEMINI.md` import |

有两个 agent 在用户级别读取各自固定的文件名，因此每个都需要在被同步的文件旁边放一个一行文件。这些文件只需写一次；skillshare 之后不会再碰它们：

```markdown title="~/.claude/CLAUDE.md"
@AGENTS.md
```

```markdown title="~/.gemini/GEMINI.md"
@AGENTS.md
```

Claude Code 读取的是 `CLAUDE.md` 而不是 `AGENTS.md`，而 import 正是它的[记忆文档](https://code.claude.com/docs/en/memory)推荐的与其他 agent 共享同一个文件的方式。Antigravity 将其全局 rules 保存在
`~/.gemini/GEMINI.md` 中，并相对于该 rules 文件自身所在目录解析相对的 `@filename`，因此同样的一行代码就能读取到同步过来的 `AGENTS.md`。`~/.gemini` 这个 target 同时也覆盖了同样读取该全局文件的 Antigravity CLI。

请将 source 文件保持命名为 `AGENTS.md`。一个中立的名字如 `memory.md` 同样可以正常同步，但会不再被读取：Codex 是按文件名拼接 `AGENTS.md` 文件的，且没有 import 语法，因此只有这个文件名才能被它识别。

由于 target 都是目录，每个 target 都会以 source 中的原始文件名接收每个文件。请让 source 目录只保留你想在所有地方都出现的文件 —— 多余的文件会同时出现在全部四个 target 中。

:::note
此 recipe 分享的是你自己写的指令，而不是 agent 自身写入的记忆。各 agent 会以私有格式存储自己的学习内容 —— Claude Code 是一个 Markdown 目录，Codex 是一个数据库，Cursor 是非文件存储 —— 这些内容无法通过在 target 之间复制文件来迁移。
:::

---

## 单文件 extras {#single-file-extras}

设置了 `file` 的 extra 只同步其 source 目录中的一个文件，而不是整个目录。每个
target 会得到 `<path>/<as>`，其中 `as` 默认为 `file` 的名称。任何从固定路径读取单个文件的工具都可以使用它。例如，Pi
会把 `~/.pi/agent/APPEND_SYSTEM.md`（或 `PI_CODING_AGENT_DIR` 所指文件夹中的同名文件）附加到它的 system prompt；你可以把这段文字以
`system.md` 保存在 dotfiles 中，再链接过去：

```yaml
extras:
  - name: pi-prompt
    source: ~/dotfiles/prompts     # project mode：相对于项目根目录
    file: system.md                # ~/dotfiles/prompts/system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md       # ~/.pi/agent/APPEND_SYSTEM.md 变成链接
```

用 CLI 创建同一个 extra：

```bash
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
skillshare sync extras
```

`extras init` 的 `--as` 会作用于每个 target。要在某一个 target 使用不同的文件名，
请单独添加该 target：

```bash
skillshare extras pi-prompt --add-target ~/Documents/prompts --as pi-system.md
```

控制台中的[共享 AGENTS.md](../../how-to/daily-tasks/sharing-instructions.md)
也是单文件 extras，并且可以混用普通链接、重命名和 import：

```yaml
extras:
  - name: personal
    file: AGENTS.md                # ~/.config/skillshare/extras/personal/AGENTS.md
    targets:
      - path: ~/.codex             # ~/.codex/AGENTS.md 变成链接
      - path: ~/.gemini
        as: GEMINI.md              # ~/.gemini/GEMINI.md 变成链接
      - path: ~/.claude
        as: CLAUDE.md
        mode: import               # ~/.claude/CLAUDE.md 保留原内容并导入该文件
```

| Mode | Target 文件 |
|------|-------------|
| `merge`（默认）或 `symlink` | 指向 source 文件的 symlink（在未开启 Developer Mode 的 Windows 上为副本）。Goose 会忽略指向自身文件夹之外的链接，所以 `.goosehints` 是链接时 sync 会显示警告，留在项目内的链接除外 |
| `copy` | source 文件的副本。省略 `--mode` 时，`extras init` 和 `--add-target` 会为 `.goosehints` 保存此 mode |
| `import` | 你自己的文件，顶部的受管区块中有一行 `@<source file>` |
| `prepend` / `append` | 你自己的文件，顶部或末尾的受管区块中有 source 的内容 |

`import` 把 `@` 行放在 `<!-- skillshare:instructions:begin -->` 与
`<!-- skillshare:instructions:end -->` 之间，从不改动文件的其余部分。只对会展开
`@` import 的工具使用它，例如 Claude Code。路径中的空格会写成 `\ `，因为 Claude Code 遇到普通空格
就会结束 import；旧版本写入的不带反斜杠的行，会在下次 sync 时改写。

规则：

- 使用链接或 `copy` 的 target 文件只能属于一份共享文件，不能同时 import 另一份。
- `file` 和 `as` 必须是单纯的文件名，不能包含 `/` 或 `\`。
- `as` 和 `import` 需要搭配 `file`。单文件 extra 不能使用 `flatten` 和 `extension`。
- 当 target 已经有一个不同的普通文件或 symlink 时，sync 会先保存它再替换，无需
  `--force`。挡在路径上的目录会被跳过。
- 链接后又变成 `modified` 的 target 也会被替换；编辑过的文件会作为 drift 备份保留，
  而不是作为还原点。
- 当链接被替换为内容不同的普通文件，或受管理的副本被修改时，`extras list` 会显示 `modified`。
- 把 target 从 `merge`、`symlink` 或 `copy` 切换为 `import` 时，会放回上次在 `import` mode
  的自有内容（包括空内容）；若未用过则使用连接前的内容，再加上 import 区块。编辑过的副本会先作为 drift 备份保留。
- 还原记录使用绝对路径。重命名项目文件夹前，请先移除会替换文件的单文件 extra。若已在同一父目录中改名，且未修改的副本或受管理的链接匹配可能的旧还原记录，同步和移除都会停止。请检查列出的备份。确认旧路径正确且未被占用后，将文件夹改回原名，再重新执行移除。Skillshare 不会自动还原其他路径的备份。
- `extras remove` 和 `--remove-target --prune` 会还原每个 target 文件：移除链接、副本或
  import 行，并放回第一次 sync 之前的文件或 symlink（原本没有文件则不留文件）。
  `modified` 的 target 会先作为 drift 备份保留。不带 `--prune` 的 `--remove-target` 会保留单文件 target，停止管理并忘记还原点。之后的 sync 不会清理它；重新连接才会记录新的还原点。
- 不支持 `extras collect`。要保留在 target 中做的修改，请把它复制回 source 文件。
  对于共享的 `AGENTS.md`，控制台 **AGENTS.md** 标签页中的 **采用修改** 会替你完成这一步
  （在项目中是 **收进**）。

在控制台中，`file` 为 `AGENTS.md` 的单文件 extras 会显示在 **AGENTS.md** 标签页；其他单文件
extras 则显示在 **Folders & files**。在那里，**添加 Extra** 提供 **Folder** 或 **Single file** 两种选择，
每个 target 都有 **文件名**，单个文件可以使用 `merge`、`copy` 或 `import`。单个文件的 **名称** 会跟随
文件名去掉扩展名自动填入（`APPEND_SYSTEM.md` 会填成 `APPEND_SYSTEM`），直到你自己输入名称为止。控制台不会编辑
文件内容；请直接编辑 source 文件。

### `prepend` / `append`

在 `prepend` 或 `append` 模式下，手动编辑的区块会标为 `modified`，同步和两种模式间的切换都会停止。对于手动编辑过的区块，改用 `import` 时预览和同步也会停止。请先将修改保存到来源，再移除区块。切换到 `copy`、`merge` 或 `symlink` 如果会移除手动编辑的区块，普通文件会先收到警告并备份，预览只会警告。如果是符号链接，预览、同步和还原都会停止，以保留链接指向的文件内容。

先把需要保留的修改复制到源文件，再从目标文件移除整个区块（包括首尾标记），然后重新同步。

### 一个文件夹，多个文件

多个单文件 extras 可以共用同一个 `source` 目录。每个文件创建
一个 extra；文件夹中没有被任何 extra 指定的文件不会被同步：

```yaml
extras:
  - name: pi-system
    source: ~/dotfiles/pi
    file: system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md
  - name: pi-agents
    source: ~/dotfiles/pi
    file: agents.md
    targets:
      - path: ~/.pi/agent
        as: AGENTS.md
```

```bash
skillshare extras init pi-system --source ~/dotfiles/pi --file system.md \
  --as APPEND_SYSTEM.md --target ~/.pi/agent
skillshare extras init pi-agents --source ~/dotfiles/pi --file agents.md \
  --as AGENTS.md --target ~/.pi/agent
```

在 project mode 中，`source` 是相对于项目根目录的路径，且必须位于项目内；绝对路径会被拒绝：

```bash
skillshare extras init review -p --source .skillshare/extras/prompts \
  --file review.md --target .claude/commands
skillshare extras init plan -p --source .skillshare/extras/prompts \
  --file plan.md --target .claude/commands
```

在 Dashboard 中，共享 extras 文件夹里的单文件有一个 **Source folder** 字段。默认是 extra 的名称；
填入另一个 extra 的文件夹，即可把两个文件放在同一个文件夹中。

备份保存在 skillshare 的 state 目录中（macOS 和 Linux 上为
`~/.local/state/skillshare/extras/backups/`），默认每个文件保留最近 10 份。drift 备份位于该处的
`extras/backups/<id>/drift/`，其中 `<id>` 由 target 文件的路径推导而来；还原时从不使用它们。要列出或还原任何已保存的
版本，请使用 [`backup files`](./backup.md#file-history)。

---

## 目录结构

```
~/.config/skillshare/
├── config.yaml          # extras config lives here
├── skills/              # skill source
└── extras/              # extras source root
    ├── rules/           # extras/rules/ source files
    │   ├── coding.md
    │   └── testing.md
    └── prompts/
        └── review.md
```

---

## 配置

在 `config.yaml` 中：

```yaml
# Optional: set a global default extras source directory
extras_source: ~/my-extras

extras:
  - name: rules
    source: ~/company-shared/rules    # optional per-extra override
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true                  # sync subdirectory files flat
  - name: prompts
    targets:
      - path: ~/.claude/prompts
```

### Source 解析优先级

每个 extra 的 source 目录按三级优先顺序解析：

1. **每个 extra 各自的 `source`**（最高优先级）—— 精确路径，按原样使用
2. **`extras_source`** —— `<extras_source>/<name>/`
3. **默认值** —— `~/.config/skillshare/extras/<name>/`（global）或 `.skillshare/extras/<name>/`（project）

`extras list --json` 的输出包含一个 `source_type` 字段（`per-extra`、`extras_source` 或 `default`），指明路径是由哪一级解析出来的。

:::tip Auto-populated
当你运行 `skillshare init` 或用 `extras init` 创建你的第一个 extra 时，`extras_source` 会自动设置为默认路径（`~/.config/skillshare/extras/`）。之后如需更改，使用 `skillshare extras source <path>`。
:::

---

## 同步

Extras 通过以下方式同步：

```bash
skillshare sync extras        # sync extras only
skillshare sync --all         # sync skills + extras together
```

完整的同步文档（包括 `--json`、`--dry-run` 和 `--force` 选项）参见 [sync extras](/docs/reference/commands/sync#sync-extras)。

---

## 工作流程

```bash
# 1. 创建一个新的 extra
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# 1b. 或者使用自定义 source 目录
skillshare extras init rules --target ~/.claude/rules --source ~/my-rules

# 1c. 重新配置一个已存在的 extra（覆盖）
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# 2. 向 source 目录添加文件
# (编辑解析出的 source 目录 — 可通过以下命令查看: skillshare extras list --json)

# 3. 同步到 target
skillshare sync extras

# 4. 列出状态（source_type 显示每个 extra 的 source 是从哪一级解析出来的）
skillshare extras list

# 5. 将在 target 中编辑过的文件收集回 source
skillshare extras collect rules --from ~/.claude/rules

# 6. 更改全局 extras source 目录
skillshare extras source ~/company-shared/extras
```

---

## 另请参阅

- [sync](/docs/reference/commands/sync#sync-extras) — 将 extras 同步到 target
- [status](/docs/reference/commands/status) — 显示 extras 的文件和 target 数量
- [Configuration](/docs/reference/targets/configuration#extras) — Extras 配置参考
