---
sidebar_position: 21
---

# project

管理 global 配置会同步 skills、agents 与 extras 的项目文件夹，无需在每个文件夹创建 `.skillshare/`。除非选择只保存在本机，项目都保存在 `config.yaml` 中。

`project` 始终使用全局配置，即使在项目内部运行也是如此。这与 `-p` / `--project` 不同：后者选择仓库自己的配置，并且会被本命令拒绝。如果队友应当随仓库一起拿到这套设置，请使用 [project mode](/docs/understand/project-skills)。

## 用法 {#usage}

```bash
skillshare project                          # Same as project list
skillshare project list --json
skillshare project show <project> --json
skillshare project add <root> --target T [options]
skillshare project add <root> --scan DIR --target T [options]
skillshare project edit <project> [options]
skillshare project sync <project> [--dry-run] [--json]
skillshare project localize <project> [--dry-run] [--json]
skillshare project share <project> [--yes] [--dry-run] [--json]
skillshare project remove <project> [--shared] [--force] [--yes] [--dry-run] [--json]
```

`add` 需要一个已存在的文件夹和至少一个 Target。其他命令接受项目的有效名称（自定义名称或文件夹 basename）或其根路径。要明确选择根路径，请在相对路径前加上 `./` 或 `../`。如果一个不带前缀的参数同时匹配某个项目的名称和另一个项目的根路径，命令会报告这两个候选项，而不会替你选择其中一个。符号链接别名会保持为独立的注册项。

## 参数 {#flags}

| 参数 | 适用于 | 说明 |
|------|------------|-------------|
| `--target T` | add, edit | Target 工具；可重复使用或使用逗号分隔列表。add 时必填；edit 时会替换整个列表 |
| `--name N` | add, edit | 自定义名称；`--name=` 恢复为文件夹 basename |
| `--skills`, `--no-skills` | add, edit | 启用或禁用 Skill；add 时默认启用 |
| `--agents`, `--no-agents` | add, edit | 启用或禁用 Agent；add 时默认禁用 |
| `--skills-mode MODE`, `--agents-mode MODE` | add, edit | `merge`、`symlink` 或 `copy`；空值会清除覆盖设置 |
| `--skills-naming NAMING` | add, edit | `flat`、`standard` 或 `prefixed`；空值表示继承 |
| `--skills-include P`, `--skills-exclude P` | add, edit | 重复使用以指定多个 glob 模式；替换对应的列表；空值会清空列表 |
| `--agents-include P`, `--agents-exclude P` | add, edit | Agent 使用相同的替换规则；过滤器需要 merge 或 copy 模式 |
| `--add-include P`, `--add-exclude P`, `--remove-include P`, `--remove-exclude P` | edit | 添加或移除一个技能模式，保留其余模式；可重复指定。添加已有的模式不会改变任何内容，移除不存在的模式只会警告。移除最后一个 include 模式后，会重新同步所有技能。技能必须已启用，并使用 merge 或 copy 模式 |
| `--add-agent-include P`, `--add-agent-exclude P`, `--remove-agent-include P`, `--remove-agent-exclude P` | edit | Agent 使用相同的规则 |
| `--git-exclude`, `--no-git-exclude` | add, edit | 把 sync 放进文件夹的内容列入 Git 的 `info/exclude`，或停止列入；两者都不指定时，由 [`projects_git_exclude`](/docs/reference/targets/configuration#projects-git-exclude) 决定。参见[让同步的文件不出现在 git status 中](#git-exclude) |
| `--scan DIR` | add | 同时添加根路径中此文件夹下的每个 Git checkout，设置相同；可重复指定多个文件夹。参见[工作区中的 checkout](#scan) |
| `--machine-local` | add | 只保存在本机，不写入 `config.yaml` |
| `--shared` | add, remove | add：即使 [`projects_storage`](#local-registrations) 为 `machine-local`，也保存到 `config.yaml`。remove：同时移除本机所覆盖项目在 `config.yaml` 中的副本 |
| `--sync` | add, edit | 保存后同步该项目的 Skill、Agent 和 extras；不启用 force |
| `--dry-run`, `-n` | add, edit, sync, remove, localize, share | 预览，不写入也不提示确认 |
| `--force`, `-f` | edit, remove | 即使 source 文件夹无法使用或是空的，也移除 merge 模式的 Skill 链接；不会复制回其中的 Skill |
| `--yes` | remove, share | 跳过确认；非预览状态下以 JSON 输出移除时必须提供。share 只在 `config.yaml` 中已有该项目的不同设置时才会询问 |
| `--json` | all | 结构化输出；同时也请检查进程退出码 |
| `--global`, `-g` | all | 显式指定全局范围（也是本命令的默认值） |
| `--help`, `-h` | all | 显示帮助 |

如果改名会改变项目收到的技能或代理，CLI 和 API 会列出差异并停止保存。例如，要把 `app` 改名为 `shop` 并保留仅提供给 `app@claude` 的技能，请先在该技能的 `targets` 中添加 `shop@claude`，改名后再移除旧名称。

指定资源设置会启用该资源，包括清除已有的 `enabled: false`。省略设置时会保留其禁用状态。edit 只修改你提供的设置；启用一个已有资源时会保留它的设置。相互冲突的开关，以及禁用与设置的组合（例如 `--no-skills --skills-mode copy`）都会被拒绝。没有 Agent 命名方式的参数。`--skills-include`、`--skills-exclude` 及对应的 Agent 参数会替换整个列表。要修改单个模式，请使用添加和移除参数，名称与 [`target`](/docs/reference/commands/target) 相同；同一个列表不能同时使用这两类参数。添加和移除参数不会启用资源，因此对许多项目执行同一条命令时，不会让技能或 Agent 已关闭的项目开始同步。

## 示例 {#examples}

### 注册、预览并同步 {#register-and-sync}

```bash
skillshare project add ~/work/shop-web --target claude,codex \
  --skills-mode copy --skills-include 'frontend-*' --agents --dry-run
skillshare project add ~/work/shop-web --target claude,codex \
  --skills-mode copy --skills-include 'frontend-*' --agents --sync
skillshare project show shop-web --json
```

项目保存在 `config.yaml` 的 [`projects`](/docs/reference/targets/configuration#projects) 下，因此使用该文件的每台机器都会获得它。对于只存在于本机的文件夹，请加上 `--machine-local`；参见[项目的保存位置](#local-registrations)。共享的工具文件夹会合并为一个 sync target。普通的 `skillshare sync` 也会同步所有项目。

禁用了 Skill 的项目永远不会执行 Skill 同步流程，全局 symlink 模式下也是如此。请求或启用的资源选择为空时，会直接成功，不进行发现、备份或 Target 写入。

### 注册工作区中的每个 checkout {#scan}

有些工具（例如 Codex）只会向上查找到所打开文件夹的 Git 根路径为止来寻找项目 skills。当一个工作区文件夹中有多个 checkout 时，同步到工作区的 skills 在这些 checkout 中看不到。`--scan` 会把每个 checkout 注册为各自的项目，设置相同：

```bash
skillshare project add ~/work/suite --scan . --scan .worktrees \
  --target codex --skills-include 'team-*' --dry-run
skillshare project add ~/work/suite --scan . --scan .worktrees \
  --target codex --skills-include 'team-*' --sync
```

`--scan` 接受根路径内的文件夹（`.` 表示根路径本身），并在其中查找 checkout：含有 `.git` 文件夹，或含有链接 worktree 的 `.git` 文件的文件夹。找到 checkout 后不再向下搜索。扫描文件夹下的隐藏文件夹、`node_modules`、submodule 和链接都会跳过，所以 `.worktrees` 这类隐藏文件夹需要明确指定。尚不存在的扫描文件夹，或无法读取的文件夹，会跳过并产生警告。

每个 checkout 都会成为普通的项目条目。不会保存任何扫描设置，`project edit`、`project remove` 和 `--machine-local` 照常工作。只有执行命令时才会扫描，所以新增 clone 或 worktree 后请再执行一次。它只会添加项目：

- 已用相同设置注册的文件夹会保留。
- 已用不同设置注册的文件夹（包括根路径）会跳过并保持原样；请用 `project edit` 修改。
- 有自己 `.skillshare/` 项目配置的 checkout 会跳过。如果它已经注册，也会跳过而不是按保留处理，但注册仍然存在，`skillshare sync` 仍会写入它。
- 新的 checkout 会在同一次执行中一次写入注册，因此可以放心从脚本重复执行。

checkout 以文件夹名称命名。如果其他项目或同一次找到的另一个 checkout 已使用该名称，就改用它在根路径下的路径命名：`.worktrees/app-a` 会变成 `worktrees-app-a`，并保存为 `name`，之后的扫描会沿用。保存到 `config.yaml` 的扫描，也会避开被本机改名的项目在该文件中使用的名称。直接位于根路径下的 checkout 保留文件夹名称。如果推导出的名称也已被使用，该 checkout 会跳过并说明原因；请用 `--name` 单独添加。`--sync` 会同步根路径以及每个添加或保留的 checkout。

### 替换过滤器或重置覆盖设置 {#edit-settings}

```bash
skillshare project edit shop-web --skills-include 'frontend-*' --skills-include 'core-*'
skillshare project edit shop-web --skills-exclude= --skills-mode= --name=
skillshare project sync shop-web --dry-run --json
skillshare project sync shop-web --json
```

让一个技能不进入多个项目，同时不改动它们的其他过滤器：

```bash
for project in shop-web shop-api; do
  skillshare project edit "$project" --add-exclude legacy-review
done
skillshare project edit shop-web --remove-exclude legacy-review
```

add 和 edit 会在写入前校验完整的有效配置。任何会写入 `config.yaml` 的项目变更，还会校验该文件不含仅本机项目时的内容，因为其他机器读到的就是这样。校验失败时不会保存任何内容。请修改正要保存的项目，或直接在 `config.yaml` 中修改另一个项目：对保存在本机的项目，`project edit` 只会改到本机副本。编辑会保存在项目所在的位置：`config.yaml`，或仅本机项目所在的本机。在 `config.yaml` 中，编辑通过 YAML 锚点声明的项目，也会改变该锚点的别名。变更结果会列出受影响的根路径。没有任何变化的 add 或 edit 会返回 `applied: false` 和 `unchanged: true`，但仍会执行 `--sync`。用不同的设置重复执行 add 会失败，并提示改用 `project edit`；加上 `--scan` 时则会跳过该文件夹。自定义名称不能看起来像根路径（例如 `~name`、`./name` 或 `C:name`）。

### 移除项目 {#remove}

```bash
skillshare project remove shop-web --dry-run --json
skillshare project remove shop-web --yes --json
```

移除会从项目所在的位置删除它。从 `config.yaml` 移除项目，会使所有使用该文件的机器都失去该项目，确认提示中也会说明这一点。如果本机覆盖了 `config.yaml` 中的项目，移除只会删除本机的副本：`config.yaml` 中的版本重新生效，JSON 结果会在 `remaining` 中报告。加上 `--shared` 则两者都移除。

移除时会先分离 Skill，再删除项目。整个文件夹的链接会被删除；merge 模式的链接在 Source 内容仍存在时会变成本地副本；copy 模式的文件会保留，只删除其 manifest。仍被某个存续且启用的 Target 拥有的路径会被保留。

在 merge 模式下，如果 source 文件夹或其中的某个文件夹（例如用 [`link`](/docs/reference/commands/link) 加入的文件夹）无法使用或是空的（例如所在的磁盘没有连接），就无法复制回其中的 Skill。此时移除不会做任何更改，并以错误退出。请让 source 恢复可用，或加上 `--force`，在不复制这些 Skill 的情况下移除链接和该项目。

移除时也会把该项目的 [extras](/docs/reference/targets/configuration#projects) 从文件夹中取走，效果与 `extras <project>@<extra> --remove-target <path> --prune` 相同：单文件 extra 的 target 会恢复到 Skillshare 替换之前的样子，目录 extra 会失去 sync 放入的文件。`config.yaml` 中仍有声明的 extras 会保留。dry run 会把它们列在 `removed` 中，但不会改动。

对于 extras，`removed` 只列出将被分离的 target。例如，共享配置将 `rules` 部署到 `.claude/rules`，本地覆盖配置又添加了 `.cursor/rules`。移除本地覆盖配置时只会清理 `.cursor/rules`。共享 target 会保留，不会列入 `removed`。试运行不会更改任何内容，会列出所有已存在且将被分离的 target，即使其中没有 Skillshare 放置的文件。

移除不会改动该文件夹在 `mcp.projects` 和 `hooks.projects` 下的设置，并会逐一给出警告。Dashboard 的 **Projects** 页会继续列出该文件夹；在那里再移除一次即可删除这些设置，或直接编辑 `config.yaml`。

CLI edit 会按相同规则分离被移出的 Skill 路径。只要项目的 Skill 仍处于禁用状态，任何 CLI 编辑（包括重命名或仅修改 Agent 设置）也会分离其残留的 Skill 路径，即使此前是在仪表盘中禁用的也一样。复制回本地以及保留存续且启用的 Target 所拥有路径的规则仍然适用。仪表盘保存不会分离 Skill。Agent 文件会原样保留。预览和结果会列出被删除、复制回来以及被保留的路径。如果副本留在另一个存续 target 的工具也会读取的文件夹里（例如保留 `goose`、移出 `claude` 后的 `.claude/skills`），编辑及其预览会警告哪些 target 读取它：这些工具会继续加载那些不再跟随你的 source 的副本。

## JSON 与失败处理 {#json-and-failures}

| 命令 | 主要字段 |
|---------|-------------|
| list | `projects` 数组（没有注册项时为空） |
| show | `project` 对象 |
| add, edit, remove, localize, share | `action`、`project`、`applied`、`affected`、`warnings`；可选的 `sync`、`detach` 或 `remaining`（remove） |
| sync | `action`、`project`、`sync`；预览还包含 `applied: false` |

使用 `--scan` 时，`project` 是根路径，add 还会返回 `scan` 数组，每个文件夹一项：`root`、`path`（相对于根路径；根路径本身为 `.`）、`name`、`result`（`added`、`kept` 或 `skipped`），跳过的文件夹另有 `skip`（`different`、`storage`、`removed`、`own-config`、`still-registered`、`name-taken` 或 `bad-name`）和 `reason`。加上 `--sync` 时，每项还包含该项目的 `sync` 和 `error`（如有）。

项目对象包含 `root`（保存时的写法）、`path`（展开后的路径）、`name`、`targets`、`skills`、`agents`、`groups`、`missing`、`hasOwnConfig`、`origin`（`shared` 或 `local`）、`originPath`（所属文件）、`sharedCopy`（`config.yaml` 中也声明了的本机项目）、`gitExclude`（项目自身的 [`git_exclude`](#git-exclude)，跟随 `projects_git_exclude` 时为 `null`）、`gitExcludeOn`（实际生效的值）和 `extras`（项目的 [extras](/docs/reference/targets/configuration#projects)，各含绝对路径形式的 `name`、`file`、`source` 和 `targets`）。省略或禁用的资源为 `null`。启用的资源会给出其设置。文本格式的 `project list` 和 `project show` 会报告开/关状态和 origin，`project show` 还会报告 Git exclude 设置，项目跟随默认值时标注为 `(projects_git_exclude)`，并为每个项目 extra 报告一行 `Extra`，说明它写入的位置。sync 结果包含 `results`、`failed`、`warnings`、`extras`（每个项目 extra 一项，格式与 [`sync extras --json`](/docs/reference/commands/sync#sync-extras) 相同），以及发现与过滤的诊断信息。source 文件夹缺失的项目 extra 会增加一条 warning。当项目启用了 agents，但其所有 tool 都没有[项目 agents 文件夹](/docs/understand/agents#supported-targets)时，由于它的 agents 无处可去，`add`、`edit` 和 `sync` 会给出 `No agents folder: <tools>` 警告。如果只有部分 tool 没有，文本格式的 sync 输出会改用一条 note 列出它们。

某个 Target 失败时，sync 会在报告已完成的 Target 的同时以退出码 1 结束。sync 预览会在 `failed` 中报告冲突并以退出码 0 结束；无效输入仍然会失败。如果 add/edit 保存成功但其 sync 失败，注册会保持已保存状态；修复 Target 后用 `project sync` 重试。缺失的项目文件夹仍然可以 edit，但无法 sync。

edit 和移除不是事务性的：之后的分离或保存失败可能会留下先前已完成的文件系统变更。JSON 结果会报告已完成的 `detach`、`registration`（`kept`、`updated` 或 `removed`）以及 `error`。edit 保存失败时为 `applied: false`，并描述已持久化的项目；保存成功但随后 sync 失败时仍为 `applied: true`。重试前请检查这些字段。在任何变更发生前的失败使用错误 payload。所有 project 命令都会跳过启动迁移、清理与版本检查。

本命令管理项目的 Skill、Agent 和 [extras](/docs/reference/targets/configuration#projects) 的声明；要编辑某个 extra，请使用 [`skillshare extras <project>@<extra>`](./extras.md#project-extras)。MCP 项目设置和 hooks 使用各自的命令；它不会转换 Target，也不会编辑项目自己的配置。

## 项目的保存位置 {#local-registrations}

项目保存在以下两处之一：

- **`config.yaml`**（`origin: shared`，默认）。通过 dotfiles 等方式共享此配置文件的机器都能读取该项目。`skillshare push` 不会推送 `config.yaml`。
- **仅本机**（`origin: local`）。位于配置目录之外的注册表，适用于只存在于一台机器上的文件夹。

`project add` 默认保存到 `config.yaml`，除非传入 `--machine-local`。若要将本机保存设为默认，请在 `config.yaml` 中设置 [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage)；此时 `--shared` 可把单个项目保存到 `config.yaml`。仪表板的 **添加项目** 对话框提供同样的选择，并以该设置作为初始值。编辑和移除都在项目所保存的位置进行。

在两处之间移动已保存的项目：

```bash
skillshare project localize shop-web --dry-run --json   # keep a copy on this machine only
skillshare project share shop-web --dry-run --json      # move it into config.yaml
```

`localize` 把 `config.yaml` 中的项目复制到本机，不会更改 `config.yaml`、解除链接或同步。其他机器仍使用 `config.yaml` 的版本；本机使用自己的副本。`share` 把仅本机的项目写入 `config.yaml`，并删除本机副本。当 `config.yaml` 中已有同名项目但设置不同时，`share` 会先询问再替换；`--yes` 则不询问直接替换。如果项目已经在目标位置，两者都不做任何事，也都不会同步。

本机项目会完整替换相同规范化根目录（展开 `~`、清理路径；项目符号链接根目录各自独立）的 `config.yaml` 条目。v0.29.0 保存的移除操作会在该机器上隐藏 `config.yaml` 中的项目，在重新添加该项目之前一直保持隐藏。不同根目录的名称必须唯一，同一层的重复规范化根目录会被拒绝。无论项目本身保存在哪里，项目的 MCP server 和 hooks 始终位于 `config.yaml` 的 `mcp.projects` 与 `hooks.projects` 下。

存储位置为 `$XDG_STATE_HOME/skillshare/projects/<identity>.yaml`；未指定时，Unix 使用 `~/.local/state/skillshare/projects`，Windows 使用 `%LOCALAPPDATA%\skillshare\state\projects`。请保持状态目录为本机位置。标识由解析后的配置文件目标决定；配置符号链接别名共享状态，移动目标会使用新注册。读取不创建文件，无效版本或内容会拒绝加载。

仪表板的 **Convert** 操作会在一次写入中，把普通 target 替换为 `config.yaml` 中的 `projects` 声明。已经声明、被本机覆盖或在本机被隐藏的根目录无法转换。如果转换后（例如因为新名称 `<project>@<tool>`）下次 sync 会改变某个文件夹收到的 skill 或 agent，也无法转换；提示信息会列出这些项目。原始配置编辑器会在写入前，分别验证提交的 YAML 与本机项目合并后的结果，以及不含本机项目时的内容。

## 让同步的文件不出现在 git status 中 {#git-exclude}

sync 写入项目 checkout 的 skills、agents 和 extras 会在 `git status` 中显示为新文件。若只想在本机隐藏它们，请为该项目开启 `git_exclude`；要对所有项目生效，则开启 [`projects_git_exclude`](/docs/reference/targets/configuration#projects-git-exclude)：

```bash
skillshare project edit shop-web --git-exclude --sync
```

之后每次 sync 都会把它放进该文件夹的路径列入 checkout 的 `.git/info/exclude`。Git 会像读取 `.gitignore` 一样读取这个文件，但它不会被提交。仓库中的内容不会改变，因此不影响团队成员。

- **只包含 sync 放入的内容。** 列表中有 sync 放在项目工具文件夹里的 skill 和 agent 条目、copy manifest，以及项目自身或顶层 extras 写在该文件夹内的文件，包括 transform extension 生成的文件（位于生成文件名称处的文件即计入，之后编辑过的也算）。每一行都固定指向一个路径，所以你在同一文件夹中自己创建的 skill 仍会显示在 `git status` 中。
- **每个项目一个块。** 这些行位于 `# BEGIN SKILLSHARE PROJECT <folder>` 和 `# END SKILLSHARE PROJECT <folder>` 之间。每次 sync 都会重写该块，所以移除的 target 或 skill 不会留下行。块之外的行属于你，保持不变。
- **更改在保存时生效。** `project add`、`project edit` 和仪表板的保存会立即重写该块，所以关闭该设置会移除它。向该文件夹写入并保存配置的仪表板更改也一样，例如在其中添加的 instructions location。`project remove` 会删除它。
- **已跟踪的文件不列入。** 仓库已经跟踪的放入路径不会列出，因为 `info/exclude` 无法隐藏它们。`skillshare doctor` 会对每一个这样的路径发出警告，也会对不在 Git 工作树内的项目文件夹发出警告。
- **worktree 与子文件夹。** 链接的 worktree 共用主 checkout 的 `info/exclude`；位于仓库子文件夹中的项目，其各行以仓库顶层为基准固定。
- **不会处理：** extra 就地编辑的文件（`import`、`prepend`、`append` 模式）、写入该文件夹的 MCP 和 hook 文件、放入非已注册项目文件夹的 extras，以及 dry run 期间的一切。

## 并发写入项目 {#concurrency}

CLI 与仪表板共享本机状态锁，最多等待 10 秒并在获取后重新加载。候选数据会在解除链接与写入前检查共享与本机快照；其他共享配置写入者不受此保护。仪表板 Convert 是明确的共享配置更改，会拒绝已声明、隐藏或本机覆盖的根目录。原始配置编辑器会先验证提交内容与本机项目的合并结果。 像 `share` 这样同时更改两处的操作会先写入 `config.yaml`，再写入本机注册表，因此写入被中断时也不会丢失项目。

## 相关 {#related}

- [Many Projects, One Config](/docs/how-to/recipes/many-projects-one-config)
- [项目配置字段](/docs/reference/targets/configuration#projects)
- [MCP 项目设置](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config)
