---
sidebar_position: 2
---

# update

将一个或多个 skills 或 tracked repositories 更新到最新版本。

```bash
skillshare update my-skill           # Update single skill
skillshare update ./my-skill         # 仅更新 source 顶层的那个
skillshare update a b c              # Update multiple at once
skillshare update --group frontend   # Update all skills in a group
skillshare update team-skills        # Update tracked repo
skillshare update --all              # Update everything
skillshare update my-skill --merge   # Keep your edits and merge upstream changes into them
skillshare update agents --all       # Update all tracked/updatable agents
```

使用 `./name` 时，source 顶层的文件夹 `name` 优先于 tracked repo `_name`。

### HTTPS 归档更新

`update` 下载记录的 URL，仅当其文件与安装时的不同时才重新安装所选成员。下载、解压或审计失败时，已安装的内容保持不变。本地修改照常受保护；归档技能无法用 `--merge` 合并修改，`--force` 会恢复上游内容。从含查询参数的 URL 安装的技能没有记录的 URL，因此 `update` 会跳过它；请改用 `--force` 并带上相同的 `--name` 和 `--into` 重新安装该 URL。

## 何时使用

- 某个 tracked repository 有新的 commit（可通过 `check` 发现）
- 已安装的 skill 有新版本可用
- 你想从原始来源重新下载某个 skill

```text
$ skillshare update pdf
✓ Update    pdf · from github.com/anthropics/skills/skills/pdf · 1.9s
✓ Audit     no findings

Next
  skillshare sync  link the changes into your targets
```

## 会发生什么

### 对于 Tracked Repositories

```mermaid
flowchart TD
    TITLE["skillshare update _team-skills"]
    S1["1. Check the branch and uncommitted changes"]
    S2["2. Pull into isolated candidate"]
    S3["3. Security audit gate"]
    S4["4. Publish audited commit"]
    TITLE --> S1 -- "clean, or already upstream files" --> S2 --> S3
    S3 -- pass --> S4
    S3 -- "At/above threshold" --> RB["Reject; checkout unchanged"]

    style RB fill:#ef4444,color:#fff
```

如果只跟踪仓库中的部分文件夹，而上游把它们全部重命名或删除，那么无论是否使用 `--force`，更新都会被拒绝，并保留已安装的版本。如果文件夹已移动，请用 `skillshare install <repo>//<folder> --track --force` 把已安装的版本替换为新的文件夹。`update --all` 会列出这样的仓库，更新其余仓库，并以错误状态退出。

### 对于普通 Skills

从远程来源安装的 skill 会从该来源重新安装。从本地路径安装的 skill（`skillshare install /path/to/skill`）会从该路径重新复制，因此 `update` 会取得那里的变更；[`check`](./check.md#local-path-installs) 会在该路径有变更时提示。用 `-s` 或 `-a` 从本地文件夹中选取的 skill 或 agent 也一样。

```mermaid
flowchart TD
    TITLE["skillshare update my-skill"]
    S1["1. Read metadata"]
    S2["2. Re-install from source"]
    S3["3. Security audit gate"]
    TITLE --> S1 --> S2 --> S3
```

### CLI 附带的 skill {#cli-skills}

用 [`install --from-command`](./install.md#cli-skills) 安装的 skill，更新时会再次运行该命令。如果找不到 CLI、命令失败或结果被审计拦截，已安装的副本保持不变，并显示 CLI 自己的消息。这台电脑尚未同意的命令会先显示出来；没有终端或使用 `--json` 时会跳过该 skill。

有些 CLI 的 skill 你可能是手动复制，或用 [`collect`](./collect.md) 收进 source 的，Skillshare 认识这几个：

| CLI | 更新来源 |
|-----|----------|
| Orca | `github.com/stablyai/orca/skills` |
| Herdr | `github.com/herdrdev/herdr/skills` |
| Herdr Core (`hc`) | `github.com/herdrdev/herdr-core/skills` |
| Rex | `rex skill setup --agent claude --autostart=false` |
| Yaak | `yaak agent install` |
| msgvault | `msgvault skills install` |
| roborev | `roborev agent skills install` |

这类 skill 没有安装记录，并且这台电脑装有它的 CLI 时，`update <name>` 和 `update --all` 会显示更新来源并询问一次。同意后，你的副本会移到回收站，换成 CLI 的版本，之后就会一起更新。`--dry-run`、`--json` 和没有终端时只会列出 skill 名称。从 GitHub 获取的 skill 可能比你安装的 CLI 版本稍新。

## 选项

| Flag | Description |
|------|-------------|
| `--all, -a` | Update all tracked repos/skills, or all agents when used as `update agents --all`. A tracked repo behind a [followed source link](../targets/configuration.md#follow_source_links) is skipped with a warning, since it is your own checkout; update it by name |
| `--group, -G <name>` | Update all updatable skills in a group, or all agents in an agent subdirectory |
| `--force, -f` | Discard uncommitted changes and edits to skills or agents, proceed despite audit findings, and reinstall remote skills that are already at the upstream commit. It does not update a tracked repo checked out off its recorded branch; see [Handling Conflicts](#处理冲突) |
| `--merge` | Keep the local changes to a skill or agent installed from a repository and merge the upstream changes into them; see [Merging upstream changes](#merging-upstream-changes). Cannot be combined with `--force` |
| `--dry-run, -n` | 预览，不做任何更改，也不检查上游。本地来源不存在或已没有 skill 时，会报告错误并以非零状态码退出 |
| `--skip-audit` | Skip the security audit gate |
| `--audit-threshold <t>`, `--threshold <t>`, `-T <t>` | Override update audit block threshold (`critical|high|medium|low|info`; shorthand: `c|h|m|l|i`, plus `crit`, `med`) |
| `--diff` | Show file-level change summary after skill/repo update |
| `--audit-verbose` | Show detailed per-skill audit findings in batch mode |
| `--prune` | Remove stale skills (deleted upstream) instead of warning |
| `--discover` | 同时安装自你上次安装或更新后才加入来源仓库的 skills；参见[安装新增的 Skills](#discover)。不能与 `--dry-run` 同时使用 |
| `--project, -p` | Use project-level config in current directory |
| `--global, -g` | Use global config (`~/.config/skillshare`) |
| `--json` | Output as JSON |
| `--help, -h` | Show help |

`update agents` 支持：`--all`、`--group`、`--force`、`--merge`、`--dry-run`、`--skip-audit`、`--audit-threshold` / `--threshold` / `-T`、`--json`，以及 `--project` / `--global`。它**不**支持 `--diff`、`--audit-verbose` 、`--prune` 或 `--discover`。

## JSON 输出

```bash
skillshare update --all --json
```

```json
{
  "updated": 3,
  "skipped": 1,
  "security_failed": 0,
  "pruned": 0,
  "dry_run": false,
  "duration": "4.567s",
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "updated"},
    {"name": "my-skill", "type": "skill", "status": "updated"},
    {"name": "another-skill", "type": "skill", "status": "updated"},
    {"name": "local-only", "type": "skill", "status": "skipped"}
  ],
  "new_skills": [
    {"name": "pptx", "source": "https://github.com/anthropics/skills.git", "path": "skills/pptx"}
  ]
}
```

可能的 `status` 值：`updated`、`merged`、`conflict`、`skipped`、`failed`、`security_blocked`，以及由 `--discover` 安装的新 skill 会是 `installed`。当某项失败时，会包含 `error` 字段。因本地更改而被跳过的远程 skill，是一个带有 `"error": "local changes since install"` 的 `skipped` 项。使用 `--merge` 时，upstream 更改已合并进其编辑内容的 skill 是一个 `merged` 项，并计入已更新；无法合并的是一个 `conflict` 项，其 `error` 会列出冲突的文件，并计入已跳过。自己的 commit 与 upstream 冲突的 tracked 仓库也是一个 `conflict` 项，无论是否使用 `--force`。

批量更新时，如果远程 skill 或 tracked repo 已经处于 upstream commit，会保持不变并计入 `up_to_date` 字段。计数为 0 时省略该字段。

计入 `up_to_date` 或 `pruned` 的 skill 不会出现在 `items` 中。

可选的 `warnings` 数组列出选择技能时发现的问题，例如找不到指定的技能或来源链接失效。其中也会说明 `--all` 跳过已安装文件夹的原因；这类文件夹会计入 `skipped`，并有自己的条目。其他警告不会增加 `skipped` 计数，而且所有警告都不会让原本成功的更新失败。如果指定的名称或组全部被拒绝，则只输出 `error`，并附上原因。

`new_skills` 列出 update 已记为看过但没有安装的[上游新增 skills](/docs/reference/commands/check#new-skills-upstream)，格式与 `check --json` 相同：不加 `--discover` 时是找到的所有新 skill，加 `--discover` 时是被审计阻止、安装失败，或执行中断而没装到的那些。没有时以及 `--dry-run` 时为 `[]`。之后的 `update` 与 `check` 不会再报告它们，所以执行 `update --json` 的脚本应根据这个列表处理。

当元数据中声明了 tracked repos 但在磁盘上缺失时，每个都会被报告为 `skipped` 的 `repo` 项，并附带简短的 `error`（`clone directory absent` 或 `files are here, Git data (.git) is missing`），同时一个聚合的 `missing_tracked_repos` 摘要会列出名称和一次性的恢复提示：

```json
{
  "updated": 0,
  "skipped": 1,
  "items": [
    {"name": "_team-skills", "type": "repo", "status": "skipped", "error": "clone directory absent"}
  ],
  "missing_tracked_repos": {
    "names": ["_team-skills"],
    "hint": "Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration"
  }
}
```

当没有 tracked repos 缺失时，`missing_tracked_repos` 字段会被省略。

整个 update 失败时，会以非零状态退出，顶层的 `error` 字段包含错误信息。没能开始的 update（例如在没有项目的文件夹中运行 `update -p --dry-run`）只输出 `{"error": "..."}`。

### Agent JSON 输出

```bash
skillshare update agents --all --json
```

```json
{
  "agents": [
    {"name": "reviewer", "status": "updated", "source": "github.com/user/agents/reviewer.md"},
    {"name": "team/tutor", "status": "up_to_date", "source": "github.com/user/agents/team/tutor.md"}
  ],
  "dry_run": false,
  "duration": "1.234s"
}
```

可能的 agent `status` 值包括 `updated`、`merged`、`conflict`、`failed`、`skipped`、`up_to_date`、`update_available`、`dirty`、`drifted`、`local` 和 `error`。`error` 表示该 agent 无法检查，例如 remote 无法访问或 metadata 无法读取。此时命令不会把 agents 报告为最新，而是以非零退出码结束。与 skill 相同，失败的 agent update 会在顶层 `error` 字段中给出错误信息。

## 更新 Agents

当你只想更新独立的 `.md` agents 时，使用 `agents` kind selector：

```bash
skillshare update agents reviewer
skillshare update agents --group team
skillshare update agents reviewer -G team  # 更新一个 agent 以及 team/ 中的所有 agents
skillshare update agents --all -T high
skillshare update agents --all --json
```

名称和 group 可以同时使用：匹配任意一项的 agent 都会更新一次。只要有一个 agent 名称或 group 未匹配，整个命令就会失败；未匹配的 skill 名称在有其他匹配项时只会触发警告。

Agent 更新遵循与 skills 相同的 audit gate：

- tracked agent repos 会运行 `git pull`，然后对更新后的 repo 进行 audit
- 由 metadata 支持的单文件 agents 会从来源重新安装，对暂存的 `.md` 进行 audit，只有成功后才会替换本地文件

## 更新多个

一次性更新多个 skills：

```bash
skillshare update skill-a skill-b skill-c
```

只有可更新的 skills（tracked repos 或带 metadata 的 skills）会被处理。找不到的 skills 会被警告但不会导致失败。但是，如果任何 skill 被 **security audit gate 阻止**，批量命令会以非零代码退出。

如果某个 skill 或 tracked repo 更新失败，命令会报告原因，继续更新其余项，最后以退出码 1 结束。`--group` 和 `--all` 也是如此。

### Glob 模式

Skill 名称支持 glob 模式（`*`、`?`、`[...]`）用于批量操作：

```bash
skillshare update "core-*" -p           # 更新项目中匹配的 skill
skillshare update "core-*"              # Update all skills matching core-*
skillshare update "_team-?"             # Single-character wildcard
skillshare update "core-*" "util-*"     # Multiple patterns
```

Glob 模式匹配每个 skill 或 tracked repo 的**基础名称**（路径的最后一段）。例如，`"react-*"` 会匹配 `frontend/react-hooks`，因为其基础名称是 `react-hooks`。

Glob 匹配不区分大小写：`"Core-*"` 会匹配 `core-auth`、`CORE-DB` 等。

完全相同的名称优先于模式。如果有名为 `b[2]` 和 `b2` 的 skill，`update "b[2]"` 只会更新 `b[2]`。

:::tip Shell glob 保护
始终为 glob 模式加上引号（`"core-*"`），以防止你的 shell 将 `*` 展开为当前目录中的文件名。
:::

## 更新 Group

更新某个 group 目录内所有可更新的 skills：

```bash
skillshare update --group frontend        # Update all in frontend/
skillshare update -G frontend -G backend  # Multiple groups
skillshare update x -G backend            # Mix names and groups
```

group 内没有 metadata 或 `.git` 的本地 skills 会被静默跳过。

匹配某个 group 目录（而非 repo 或 skill）的位置参数会被自动展开：

```bash
skillshare update frontend   # Same as --group frontend
#   'frontend' is a group — expanding to 3 updatable skills
```

:::note
`--all` 不能与 skill 名称或 `--group` 组合使用。
:::

## 更新全部

一次性更新所有内容：

```bash
skillshare update --all
```

这会更新：
1. 所有 tracked repositories（git pull）
2. 所有带来源 metadata 的 skills（upstream 有变化时重新安装）。含有多个 skill 的文件夹，无论来自本地路径还是仓库，都作为一个项目更新。请参阅[`--all` 会跳过的文件夹](#folders-skipped-by---all)。

`update --all` 和 `update --group` 会按仓库对远程 skill 分组，每个仓库只获取一次，并且只下载需要重新安装的 skill 文件夹，因此大型仓库的更新时间只取决于这些 skill。只有在这样不够时才会 clone 整个仓库：skill 位于仓库根目录、skill 通过 link 安装或含有指向文件夹外文件的 link，或者 Git 版本或服务器不支持只下载单个文件夹。文件夹在 upstream 中没有变化的 skill 保持不变，并计为 up to date。文件夹中含有 symlink 的 skill 例外：文件夹不变时文件也可能变化，因此只要 upstream commit 有变动就会重新安装。通过指向文件夹的 link 安装的 skill（例如 `.agents/skills/<name>`）按 link 指向的文件夹比较。在同一个命令中按名称指定多个 skill 时也一样。使用 `--force` 可重新安装所有 skill。只更新一个 skill 时总是重新安装。从仓库子文件夹重新安装的文件没有变化时，`.metadata.json` 保持不变，因此用 Git 管理的 skills source 不会出现改动。安装后你修改过文件的 skill，在任何情况下都会被跳过，直到你加上 `--merge` 或 `--force`（参见[处理冲突](#处理冲突)）。无法获取某个仓库时，其 skill 计为 skipped，`update` 会显示一条警告，写明该仓库和错误，并移除 URL 中的凭据。

同一个 git checkout 一次只由一个 skillshare 进程更新。若另一个 `update` 或 dashboard 正在更新同一个 tracked repo 或通过 git 安装的 skill，本次更新会等它完成。等待一分钟后仍未完成，就以 `another skillshare process is still updating <path>` 放弃。

`pull`、`push --pull` 和 dashboard 的 pull 对 skills 仓库使用同一把锁，因此多个在启动时执行 pull 的终端会依次进行。

### 示例输出

```
$ skillshare update --all

✓ Audit     3 skills, no findings

✓ Updated 4, 12 up to date, 1 skipped · 6.2s

Next
  skillshare sync  link the changes into your targets
```

更新时若发现来源仓库有新增、但尚未安装的 skills，会在摘要上方告知，并且不去动它们。更新会把它们记为已看过，所以 `check` 和之后的 `update --discover` 不会再列出；Next 会给出安装它们的 `install` 命令：

```
  2 new skills upstream were not installed

✓ Updated 4, 12 up to date · 6.2s

Next
  skillshare sync                                          link the changes into your targets
  skillshare install github.com/acme/skills/skills/review  install review
  skillshare install github.com/acme/skills/skills/deploy  install deploy
```

### 缺失的 Tracked Repositories

如果 `.metadata.json` 声明了某个 tracked repo（`tracked: true`），但其克隆目录在磁盘上不存在——这在全新机器上很常见，因为克隆目录位于受管理的 `.gitignore` 区块内——`update --all` 不再对此静默跳过。它会报告每个缺失的 repo，并提示你恢复它：

```
! 1 tracked repo with Git data missing on disk
! _team-skills  clone directory absent
  Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration
```

这适用于全局模式和项目（`-p`）模式。要从 metadata 重新创建克隆，运行不带参数的 [install](/docs/reference/commands/install)（参见 [全新克隆后的恢复](/docs/understand/tracked-repositories#rehydrating-after-a-fresh-clone)）。

文件夹存在但没有 `.git` 的 repo 也会以同样方式报告，原因为 `files are here, Git data (.git) is missing`；不带参数的 `install` 会[补上 Git 数据](/docs/understand/tracked-repositories#files-without-git)。

在全局模式下，也可以运行 `skillshare uninstall <name> -g` 移除没有 checkout 的多余声明；不会移入 trash，因此无法通过 trash 撤销。在项目模式下，`skillshare uninstall <name> -p` 也会将它从共享的 `config.yaml` 移除。

### `--all` 会跳过的文件夹 {#folders-skipped-by---all}

更新含有多个 skill 的文件夹时，无论来自本地路径还是仓库，都会替换整个文件夹。因此在以下情况，`update --all` 会保持文件夹原样并说明原因，加上 `--force` 也一样：

- 文件夹中含有安装时没有的 skill、Git 仓库，或指向文件夹的链接
- 安装时就有的 skill 已被卸载、移走或删除，但来源仍有这个 skill
- 来源已经没有其中某个或全部 skill，例如磁盘没有挂载
- 安装记录没有列出文件，例如很早以前的安装
- 安装时就没有 skill（旧版本只会警告，仍会安装）；可以用 `skillshare uninstall <name>` 移除

如果 skill 文件夹中含有另一个单独安装的 skill，也会被跳过。请先把后来添加的内容移到别处；skill 可以用 `skillshare move` 移动。如果要让整个文件夹与来源一致，请指定名称：`skillshare update team/pack`。这会恢复你移除的 skill，并删除来源已经没有的 skill。来自仓库的文件夹如果被你改过，还需要加上 `--force`；取出其中的 skill 也算修改。如果文件夹中含有上面第一项所列的内容或单独安装的 skill，或来源完全没有 skill，则会拒绝更新，加上 `--force` 也一样；`--group` 也是如此。很旧的安装记录没有列出文件，因此来源已经没有的 skill 也会被视为后来添加的内容，同样请先移走。如果要连同手动添加的 skill 和 Git 仓库一起替换整个文件夹（添加的内容会被删除），请用相同的 `--into` 重新安装：`skillshare install <source> --force`。若本地集合的根目录没有 `SKILL.md`，更新整个集合仍会覆盖修改并删除新增的文件。

从本地路径单独安装的技能（含用 `-s` 选取的技能），若已安装副本与记录的文件哈希不同，`check` 会显示 **modified**。用 `check <name> --diff` 可列出变动的文件。由于没有记录来源的 commit，即使加上 `--merge` 也会跳过更新。请先另存修改，再用 `update <name> --force` 覆盖副本。

dashboard 的 **全部更新** 与 **更新所选** 遵循同样的规则。文件夹那一行菜单中的 **更新** 会替换整个文件夹，和指定名称一样。

`--dry-run` 不会下载任何内容。因此，即使仓库已经没有其中某个 skill、实际更新时会跳过该文件夹，预览仍会把它列为将会更新。

## 解包插件的 Skills

解包插件（列在 `bundles:` 下）加入的 Skill 随插件一起更新，使用 `skillshare plugin update <name>`。`skillshare update` 与 `skillshare check` 不会处理它：`--all` 与 `--group` 会跳过它，指定它或插件的名称会失败，并提示改用 `plugin update`（或 `plugin check`）命令。与插件同名的 Skill、分组或追踪仓库会优先解析。dashboard 也不能保存它的 SKILL.md：编辑过的 Skill 不再随插件更新。

## 安装新增的 Skills（`--discover`） {#discover}

`update` 只会更新你已有的 skills。加上 `--discover` 后，它也会安装自你上次安装或更新后才加入来源仓库的 skills：

```bash
skillshare check                      # See what is new upstream
skillshare update --all --discover    # Update everything and install the new skills
skillshare update my-skill --discover # Scan only the source of my-skill
```

```text
$ skillshare update --all --discover
...

New upstream
✓ pptx  anthropics/skills · skills/pptx
✓ xlsx  anthropics/skills · skills/xlsx
! docx  anthropics/skills · skills/docx · name already in use
```

- **哪些 skills。** 与 [`check`](/docs/reference/commands/check#new-skills-upstream) 列出的相同。使用 `--all` 或 `--group` 时，会扫描所有被更新 skills 的来源；指定名称时，只扫描这些 skills 的来源。
- **安装到哪里。** 每个 skill 会装在同一来源已有 skills 旁边：它们共用一个文件夹时就放在那里，否则放在 skills source 的最上层。
- **安全性。** 每个 skill 都走和 `skillshare install` 相同的安装与 audit。在终端中，达到或超过阈值的发现会询问是否仍要安装；没有终端或使用 `--json` 时则会拦下该 skill，列为 `✗` 并附上第一条发现（加上 `--audit-verbose` 则列出全部发现），并让命令以非零退出码结束。低于阈值的发现会以 skill 名称列在各行下方。`--skip-audit` 与 `-T` 的用法和更新相同。 `--force` 不会让这些 skills 跳过 audit；Next 会为每个被拦下的 skill 给出一条 `skillshare install`，它会显示发现，并在终端中再次询问，或在你读完发现后用 `--force` 安装。
- **名称已被占用。** 名称与你现有 skill 相同的 skill 会被跳过并列出，不会覆盖任何东西。
- **只提示一次。** 更新会移动仓库的记录，所以已安装、被跳过或被拦下的 skill，下次 `check` 或 `update --discover` 不会再提供。Next 会给出被拦下、安装失败或因执行中断而没装到的 skill 的安装命令；被跳过的可以用 `skillshare install` 手动安装。

`--discover` 不能与 `--dry-run` 同时使用。它只适用于 skills；agents 与 tracked 仓库不会被扫描。

## 陈旧 Skill 清理（`--prune`）

当上游 repository 重命名或删除某个 skill，或从其文件夹中删除 `SKILL.md`（例如拆分成更小的 skills）时，`update` 会将其检测为**陈旧（stale）**并向你发出警告：

```
Deleted upstream
! frontend/old-skill  stale — no longer in the upstream repository
  Run with --prune to remove them
```

加上 `--prune` 可自动移除陈旧的 skills（移动到 trash，而不是永久删除）：

```bash
skillshare update --all --prune
```

`check` 也会报告陈旧的 skills：

```bash
skillshare check --all
# ! old-skill  stale — no longer in the upstream repository
```

含有多个 skill 的文件夹，只有在整个文件夹从仓库消失时才算 stale。这时 `--prune` 会把整个文件夹移到回收站。被你改过的文件夹会保留，直到你加上 `--force`；里面有你添加的 skill、Git 仓库或指向文件夹的链接时，则一律保留。

:::note
Tracked repositories（`_repo`）不受 `--prune` 影响。当某个 tracked repo 在内部删除一个 skill 时，`sync` 会通过 `PruneOrphanLinks` 自动清理孤立的 symlinks。
:::

## Security Audit Gate {#security-audit-gate}

发布 tracked 更新前，`update` 会审计隔离的候选 checkout。通过审核前，正式 checkout 和已有 target 链接仍提供旧内容：

- **Tracked repos（`git pull`）**在私有 checkout 中拉取并按生效阈值（`audit.block_threshold`，未设置时取 `audit.profile` 的级别，默认 `CRITICAL`）扫描，再发布已审计的确切 commit，不再从上游拉取
- **普通 skills（重新安装路径）**使用相同的阈值策略
- 对于所有更新类型，都会显示风险标签/分数以供审阅参考

```
→ risk: LOW (12/100)
```

### 交互模式（TTY） {#interactive-mode}

当检测到达到或超过生效阈值的 findings 时，会提示你做出决定。这适用于 tracked repos、普通 skills 和 agents，包括 `update --all` 与 `update --group` 中的每个 skill：

```
! my-skill: 1 finding at HIGH or above
  [HIGH] Source repository link detected — may be used for supply-chain redirects (SKILL.md:5)
? Apply anyway?   Yes   No
```

- **Yes** — 接受更新，忽略 findings。这些 findings 会被记录为已接受（见 [Accepted Findings](#accepted-findings)），因此该 skill 的下次更新不会再就它们询问
- **No**（默认）— 丢弃候选并输出 `Cancelled. Nothing was applied.`。已安装的 skill 或 checkout 保持不变。命令仍以非零代码退出。`update --all` 和 `update --group` 的结尾摘要会将该 skill 计为 declined，不会再列入被阻断的 skill

`--force` 仍会不经询问直接覆盖，`--skip-audit` 仍会跳过扫描。

### 非交互模式（CI/CD）

没有终端时，以及使用 `--json` 时，不会询问任何内容：阻断级别的发现会拒绝候选，命令以非零代码退出。扫描错误也会保留正式 checkout 和 metadata，即使使用 `--force`。发布并非多文件原子切换。

```bash
# Bypass the audit gate when you trust the source
skillshare update --all --skip-audit
```

:::caution
`--skip-audit` 会完全禁用安全扫描。仅在你信任来源或已有外部审计流程时使用它。但它不会让 tracked repository 或整个仓库作为 skill 的安装，接收含有指向仓库之外或其 `.git` 文件夹的 symlink 的新 commit：这样的 update 会报错停止，`--force` 也无法覆盖。
:::

### Accepted Findings {#accepted-findings}

当你用 `--force`（或在提示时回答 `y`）覆盖 gate 时，你所接受的 findings 会被记录在 `.metadata.json` 的 `audit_accepted` 下。同一个 skill 之后的更新不会再因这些完全相同的 findings 而被阻止，因此你不必在每次 `update --all` 时都重复使用 `--force`。dashboard **Updates** 标签页的 Force Retry 也会以相同方式记录，两者都会沿用在任一处接受的 findings。`skillshare audit --respect-accepted` 和 dashboard 的 **Audit** 页面也会沿用它们，Audit 页面还可以单独接受一个 finding 或撤销接受；见 [audit — 已接受的 findings](/docs/reference/commands/audit#accepted-findings)。

```
  1 previously accepted finding skipped
```

接受密钥忽略行号，并包含规则、文件、匹配文本及检测器专属证据。对于 `whitespace-padding`，填充隐藏的内容发生变化会生成新密钥；密度 finding 使用文件中所有符合条件的内容作为证据。新的 finding 或证据变化会再次阻断。这样既适用于合理引用攻击字符串作为示例的 skills（安全扫描器、red-team 文档），也能继续捕获后续版本中的新 payload。

你可以通过 `--audit-threshold`、`--threshold` 或 `-T` 按命令覆盖阈值：

```bash
skillshare update _team-skills --threshold high
skillshare update --all -T h
```

## 文件变更摘要（`--diff`）

使用 `--diff` 可以在每次更新后查看文件级别的变更摘要：

```bash
skillshare update team-skills --diff
skillshare update --all --diff
```

对于 **tracked repositories**，diff 使用 `git diff` 并包含行级统计：

```
Files changed
  ~ SKILL.md (+12 -3)
  + scripts/deploy.sh (+45 -0)
  - old-helper.sh (+0 -22)
  ~ utils/format.md (+5 -2)
```

对于**普通 skills**（从远程来源安装），diff 会比较重新安装前后的文件哈希：

```
Files changed
  ~ SKILL.md
  + new-helper.sh
```

标记：`+` 新增，`-` 删除，`~` 修改。最多显示 20 个文件；其余文件会汇总为 "... and N more file(s)"。

## 处理冲突

如果某个 tracked repo 有未提交的变更：

```bash
# Option 1: Commit your changes first
cd ~/.config/skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update _team-skills

# Option 2: Discard and force update
skillshare update _team-skills --force
```

`--merge` 在这里不适用：有自己更改的仓库会保持原样，`update` 会说明原因，使用 `--all` 时也一样。`--force` 会丢弃该仓库所有未提交的更改，并且即使审计有发现也会继续更新。它会保留你在该仓库中创建且尚未推送的 commit，并像不加 `--force` 的 `update` 一样合并 upstream。如果双方修改了相同的行，`update` 不做任何更改，列出这些文件并以错误退出，使用 `--all` 时也一样；请在 checkout 中用 git 合并。如果没有这样的 commit，即使 upstream 改写了历史，`--force` 也会让仓库与 upstream 一致。

如果未提交的更改已经与 upstream 的文件相同，就不会阻止更新。当 Syncthing 之类的文件同步工具把仓库的文件带到另一台机器，却没有带上 `.git` 时，就会出现这种情况。`update` 会先 fetch，再将整个 checkout 与 upstream 比较。如果所有文件都一致、没有已暂存的更改，且 checkout 没有自己的 commit，就会审计新的 commit，在不写入任何文件的情况下将 branch 移到该 commit，并报告为已更新。否则会拒绝更新，先列出你自己的更改，其余的标记为 `(already matches upstream)`。`--dry-run` 不会 fetch，因此仍会报告这类仓库有未提交的更改。如果审计阻止了更新，文件仍会留在 checkout 中，因为它们是由其他工具放入的。

如果 skillshare 无法读取该仓库的 git status，该仓库的更新会以 `failed to check git status` 失败；`--force` 会跳过此检查。

tracked repo 会记录它克隆时所在的分支：用 `--branch` 指定的分支，未指定时则是远程的默认分支。当它的检出处于其他分支或 detached HEAD 时，`update` 不会 pull，因为 pull 会把 upstream 合并进你当前检出的分支。它会跳过该仓库并给出原因，例如 `checked out feature, tracking main`，然后以错误退出。使用 `--all` 或 `--force` 时同样如此，`--dry-run` 也会以同样方式报告该仓库。切换回原分支后再更新：

```bash
cd ~/.config/skillshare/skills/_team-skills
git switch main
skillshare update _team-skills
```

`install --track --update` 会以同样方式拒绝该仓库，dashboard 的 **Updates** 标签页会以相同原因跳过它，[`check`](./check.md) 则将其报告为错误。dashboard 的追踪仓库列表会显示每个 repo 记录的分支，并把这类 repo 标为 **在其他分支**。metadata 中没有记录分支的 repo 会继续跟随它当前检出的分支。

从仓库安装的 skill 同样受到保护。当它的文件与安装时记录的文件不再一致时，`update` 会跳过它并报告 `local changes since install`；`skillshare check` 会将其列为 modified，`skillshare check <name> --diff` 会显示你改了什么。如果想保留你的修改，请先复制到别处，然后再丢弃它们：

```bash
skillshare update my-skill --force
```

明确指定 `-g` 或 `-p` 时，`update` 和 `check` 建议的命令会保留该范围。在项目中若只想放弃全局修改，请使用 `skillshare update my-skill --force -g`。省略 `-g` 会改为放弃项目中的修改。

若想保留你的编辑并同时采用 upstream 的更改，请改用 `--merge`；见[合并 upstream 更改](#merging-upstream-changes)。

在 dashboard 的 **Updates** 标签页中，该 skill 显示为 **Modified locally**，并有 **View changes** 按钮，可查看这些更改，并可选择 **Merge** 或 **Force overwrite local edits**；也可在更新前勾选 **Force overwrite local edits**，或对被跳过的行使用 **Merge** 或 **Force Retry**。从该 skill 自己的页面更新时，会显示这些更改，并在丢弃选项旁提供 **Merge**。无论指定名称还是使用 `--all`，`update --dry-run` 都会将该 skill 报告为将被跳过。它不会检查 upstream，因此预览无法得知其他 skill 是否已在 upstream 更改或删除。若一个 modified 的 skill 同时已在 upstream 被删除，即使使用 `--prune`，在你加上 `--force` 之前也会保留它。

如果某个 skill 的文件夹内还有另一个单独安装的 skill，`update` 和 `install --force` 会拒绝替换它，因为替换文件夹会删除里面的 skill。若内层 skill 来自解包的插件，请用不同的 `--into` 重新解包该插件，再用 `skillshare move` 移走留下的已编辑副本。若内层文件夹是 tracked repo，请先 push 或复制其中的更改，将它卸载，再安装到该 skill 之外。其他情况直接用 `skillshare move` 将内层 skill 移出。

安装后编辑过的 agent 也受到同样的保护。当新版本会覆盖这些编辑时，更新会被跳过：`skillshare check agents` 会将该 agent 报告为 `update available upstream`，`update agents` 会将其列在 **Modified locally** 下。可用 `skillshare update agents <name> --merge` 合并；在 dashboard 上则对被跳过的行使用 **Merge** 或 **Force Retry**，或从该 agent 自己的页面更新。从本地文件夹安装的 agent 没有可供合并的版本记录：要替换你的编辑，请运行 `skillshare update agents <name> --force`，或在 dashboard 上使用 **Force Retry**。`update agents --force` 会恢复为 upstream 的版本，即使 upstream 没有变化。

使用 `skillshare update agents <name> --force --dry-run` 预览将丢弃哪些修改。Git 会重置整个跟踪的仓库，因此如果选择范围外的已跟踪文件有未提交的修改，命令就会停止。请先提交或储藏（stash）这些修改。如果更新会覆盖未跟踪的文件（包括 Git 忽略的文件），更新也会停止。

### 合并 upstream 更改 {#merging-upstream-changes}

`--merge` 会把你的编辑与 upstream 的更改合并，而不是二选一。它会获取该 skill 或 agent 安装时所在的 commit，将其作为 3-way merge 的 base，并像 `git merge` 一样逐个文件合并：

```text
$ skillshare update my-skill --merge
✓ Update    my-skill · merged local changes · from github.com/team/skills/my-skill
```

- 只有你修改过的文件保留你的版本，只有 upstream 修改过的文件采用 upstream 的版本，双方都修改过的文件则逐行合并。
- 当双方修改了相同的行、删除了对方修改过的文件，或修改了同一个二进制文件时，不会写入任何内容。skill 保持原样，`update` 会列出冲突的文件并以错误退出，你可以手动解决，或用 `--force` 丢弃你的编辑。
- 干净合并之后，该 skill 仍与 upstream 发布的内容不同，因此仍为 **modified**：普通的 `update` 会继续跳过它，下一次 `update --merge` 会基于新版本进行合并。
- 当 upstream 没有修改该 skill 的任何内容时，文件保持不变，该 skill 会被报告为已是最新。
- 只有文件会参与合并。你加入 skill 的目录 symlink 或空目录不会被保留，与普通更新相同。
- 没有本地更改的 skill 会正常更新。`--merge` 不适用于 tracked 仓库（`_repo`）：请在其中 commit 你的更改，让 `git pull` 去合并。

`update --all --merge` 和 `update --group <name> --merge` 会合并每个 modified 的 skill 并更新其余的；发生冲突的会列在 **Not merged** 下。`--merge` 需要安装时的 commit 来重建 base：记录的文件无法由它重现的 skill 会以 `cannot rebuild the installed version to merge against` 失败。位于[已跟随的 source 链接](../targets/configuration.md#follow_source_links)之后的 skill 是你自己的 checkout，请在那里用 git 合并。

## 更新之后

运行 `skillshare sync` 将变更分发到所有 targets：

```bash
skillshare update --all --diff   # Update with file-level change summary
skillshare sync
```

## Project Mode

在项目中更新 skills 和 tracked repos：

```bash
skillshare update pdf -p              # Update single skill (reinstall)
skillshare update a b c -p            # Update multiple skills
skillshare update --group frontend -p # Update all in a group
skillshare update team-skills -p      # Update tracked repo (git pull)
skillshare update --all -p            # Update everything
skillshare update --all -p --dry-run  # Preview
skillshare update --all -p --diff     # Update with file change summary
skillshare update --all -p --skip-audit  # Skip security audit gate
```

### 工作原理

| Type | Method | Detected by |
|------|--------|-------------|
| **Tracked repo** (`_repo`) | `git pull` | `_`-prefixed folder with a `.git/` directory |
| **Remote skill** (with metadata) | Reinstall from source when upstream changed | Listed in `.metadata.json` |
| **Local-path install** | Re-copy from the recorded path | Listed in `.metadata.json` with `type: local` |
| **Local skill** | Skipped | Not listed in `.metadata.json` |

`_` 前缀是可选的，路径的最后一段也一样——`skillshare update team-skills -p` 会自动检测为 `_team-skills`，`skillshare update devops/team-skills -p` 会找到以 `--into devops` 安装的 `devops/_team-skills`。

### 锁定文件

`update -p` 是让固定的 commit 向前推进的方式。每个移动到新 commit 的 skill 或 tracked repo，其在 `.skillshare/skills.lock.json` 中的条目都会被重写；没有变化的 skills 则保留原有的固定。请提交锁定文件，这样队友下次运行 `skillshare install -p` 时就会得到相同的 commit。参见[锁定文件](/docs/understand/project-skills#lockfile)。

`update agents --all -p` 对 `.skillshare/agents.lock.json` 中的 agents 做同样的事：参见[与团队共享 project agents](/docs/understand/agents#share-project-agents)。

### 处理冲突

有未提交变更的 tracked repos 默认会被阻止；但与全局模式一样，如果所有文件都已与 upstream 一致，就会更新：

```bash
# Option 1: Commit changes first
cd .skillshare/skills/_team-skills
git add . && git commit -m "My changes"
skillshare update team-skills -p

# Option 2: Discard and force update
skillshare update team-skills -p --force
```

如果 skillshare 无法读取该仓库的 git status，该仓库的更新会以 `failed to check git status` 失败；`--force` 会跳过此检查。

检出的分支与所记录分支不同的 tracked repo 会被跳过，与[全局模式](#处理冲突)相同。

### 典型工作流

```bash
skillshare update --all -p
skillshare sync
git add .skillshare/ && git commit -m "Update remote skills"
```

## 另请参阅

- [install](/docs/reference/commands/install) — 安装 skills
- [upgrade](/docs/reference/commands/upgrade) — 升级 CLI 和内置 skill
- [sync](/docs/reference/commands/sync) — 同步到 targets
- [Project Skills](/docs/understand/project-skills) — Project mode 概念
