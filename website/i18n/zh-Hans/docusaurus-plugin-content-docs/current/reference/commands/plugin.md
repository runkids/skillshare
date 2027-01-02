---
sidebar_position: 4
---

# plugin

在受支持的工具间管理完整的原生 plugins。Capability 检查会区分安装支持与格式发现。可以从
[在多个工具间共享 plugins](/docs/how-to/daily-tasks/sharing-plugins) 开始。

```bash
skillshare plugin                         # Interactive manager
skillshare plugin add                     # Source → plugin → targets → review
skillshare plugin discover ./my-plugin --json
skillshare plugin add ./my-plugin --target claude --target codex --no-tui
skillshare plugin add ./my-plugin --no-tui   # 先交给 Skillshare 管理，之后再选 target
skillshare plugin import review@team --from claude --no-tui
skillshare plugin list --json
skillshare plugin inspect review --json
skillshare plugin disable review --target codex --no-tui
skillshare sync plugins --dry-run --json
skillshare sync plugins --no-tui
skillshare plugin enable review --target codex --no-tui
skillshare plugin check review --json
skillshare plugin update review --target claude --no-tui
skillshare plugin update --all --no-tui
skillshare plugin remove review --no-tui
skillshare plugin prune --dry-run
skillshare plugin prune --target omp --dry-run
skillshare plugin unpack owner/repo --skills review,lint --mcp docs   # 只取部分 skills 和服务器
```

`enable` 和 `disable` 改变的是 **Skillshare 的同步选择**，而不是 Agent 的原生启用状态。取消选择某个
target 会保存该选择。下一次 `sync plugins` 会移除其受管理的安装，但保留定义。再次选择它
则允许下一次 sync 重新安装。未受管理的 plugins 不受影响。`enable` 和 `disable` 不会新增
target：指定 package 没有绑定的 target 会失败，并给出新增它的 `plugin add` 命令。

`add` 不带 `--target`（或在交互选单中什么都不选）会把 plugin 交给 Skillshare 管理，但不安装到任何地方。之后可以用相同的 source 与 `--name` 加上 target，或在 dashboard 中从该 plugin 的行勾选；安装的是当时的 source 内容。这类 plugin 在最后一个 target 被移除后仍会保留。不带 `--target` 的 `remove NAME` 会把它从 Skillshare 移除。

### 仅限这台机器 {#machine-local}

```bash
skillshare plugin disable review --target codex --machine-local --no-tui
```

`--machine-local` 会把选择保存到这台机器的 plugin 状态，而不是共享配置，因此其他机器仍沿用共享配置的选择。在这台机器上，`sync plugins`、`update --all` 和 `check` 都会遵循它，`list` 与 `inspect` 会把该 target 标为 `enabled on this machine only` 或 `disabled on this machine only`。选择共享配置已经选定的状态（例如对已启用的 target 执行 `enable --machine-local`）会清除这项覆盖；不带该选项的 `enable` 或 `disable` 也会清除，同时还会更改共享配置。移除该 target 或 package 同样会清除它；其他机器从共享配置中移除时，这台机器会在下次 sync 或其他变更时清除。

## Pi Roam {#pi-roam}

在全局模式的 **Plugins → 添加 plugin** 中粘贴 Git 仓库或本地文件夹。Skillshare 会识别 Pi Roam 的 manifest schema 或 `@earendil-works/pi-roam` 对等依赖。如果来源仅支持 Pi Roam，会自动显示原生安装预览。使用 `npm:` 时，请从目标列表选择 Pi Roam，或直接粘贴 `pi-roam plugin install npm:@scope/package`。

仅限本机运行中的 Pi Roam 1.12.x 默认实例所有者管理来源。在 macOS 和 Linux 上，确认警告、勾选要启用的插件，再点击“安装并交由 Skillshare 管理”。Pi Roam 会安装整个来源，默认启用的插件可能在 Skillshare 关闭未勾选项之前运行。独立的 Pi Roam 区域会列出已安装的来源。通过网页成功安装后会自动纳管。其他来源可展开后选择“交由 Skillshare 管理”并确认。此操作仅在本机记录当前状态，不会重新安装或更改开关。页面会一并检查远程来源的更新。更新前请确认版本或 commit 和受影响的所有插件。Windows 请使用 CLI 安装。若旧 Pi 账号名为 `pi-roam`，请先重命名并更新引用。

```bash
skillshare plugin list --target pi-roam -g --json
skillshare plugin add /absolute/path/to/plugins --target pi-roam -g
skillshare plugin import dir:/absolute/path/to/plugins --target pi-roam -g
skillshare plugin disable demo.one --target pi-roam -g --dry-run
skillshare plugin remove dir:/absolute/path/to/plugins --target pi-roam -g --dry-run
```

`enable` 和 `disable` 使用插件名称。`inspect`、`update`、`retry`（失败后重试）、`unimport`（解除绑定）与 `remove` 使用来源键。移除会影响所有插件，包括已停用的项目。请在 Roam 确认依赖和锁定状态。`check` 会联网检查更新。

## 命令

| Command | Behavior |
|---|---|
| `list` | Configured bindings and native installation state; interactive manager in a terminal |
| `discover SOURCE` | 检查本地文件夹、`owner/repo`、HTTPS Git 仓库、GitHub 软件包文件夹或 Herdr mod 链接 |
| `add [SOURCE]` | Choose and install a whole plugin with its target adapter, or an `npm:` package through Pi or Oh My Pi |
| `import [NATIVE-ID]` | Adopt an existing installation without reinstalling or enabling it |
| `unimport NAME` | 卸载明确指定目标的本机导入安装，保留共享来源声明 |
| `inspect NAME` | Inspect one managed package |
| `sync [NAME]` | Reconcile selected targets and retry incomplete native operations |
| `check [NAME]` | 比对 source 内容与记录的 digest，或 npm 包版本与 npm 最新版；绝不更新 |
| `update [NAME \| --all]` | Review source changes and use a supported native update operation |
| `enable / disable [NAME]` | Include/exclude a target in the next sync |
| `remove [NAME]` | Uninstall managed bindings and remove their definitions |
| `unpack SOURCE` | [解包 Agent Plugin](#unpack)，把你选的 skills 和 MCP 服务器作为独立资源取出，而不是把它安装为 plugin |
| `prune` | 把更新与移除后留下、已没有任何地方使用的 [plugin 旧副本](#prune-copies)移到回收站 |
| `prune --target omp` | Remove [OMP marketplaces and cache that earlier updates left behind](#omp-prune) and nothing uses（OMP 账号的 store 请改用账号名称） |

裸命令会在终端中提示缺失的输入。非交互式的变更命令需要显式输入。
`sync` 和 `check` 可以对所有 packages 进行操作；`update` 传入 `--all`（`-a`）时会更新所有受管理的 packages。为多个 Agent 更新单个 package 时（不带 `--target`，或指定多个），各个 Agent 也按同样的方式处理：失败的 Agent 会连同原因报告，其他 Agent 照常更新，命令以非零状态退出。没有其他 Agent 需要更新，或只指定一个 `--target` 时，更新会被阻止。`sync --all` **不**包含 plugins；请显式使用
`sync plugins`，或加上 `--plugins`（`sync --all --plugins`），让 plugin sync 作为最后一步运行。

如果某个插件来源无法访问，未指定包名的 `plugin check` 和 `plugin sync` 会列出失败的插件，继续处理其他插件，最后返回非零退出码。无法获取替换来源时，原来安装的版本会保留。

`check` 和更新预览会列出每个 plugin 包含的内容。新版本如果带来已安装版本没有的内容（例如 hooks），它们和完成后的更新结果都会列在 `new since the installed version` 之后（在 `check` 和 `update --dry-run` 的 `--json` 中为 `addedComponents`）。

`sync` 会跳过 CLI 未安装在本机的 Agent，因此共享配置可以把 package 绑定到只有部分机器才有的 Agent。每个被跳过的 Agent 输出一行，例如 `skipped: omp (not installed here)`，其余照常应用，退出码仍为 0；`--json` 会把它们列在 `skippedTargets` 中。被跳过的绑定保留其声明、回执和待处理的移除，安装 CLI 后下一次 sync 会完成它们。它的 source 不会被获取，所以本机上不需要有。在这样的机器上用 `sync --target omp` 指定它、CLI 已安装但运行失败，以及其他所有操作，仍会被阻止。

Claude marketplace 的 `git-subdir` 可指向同一 GitHub 仓库内的目录。`discover` 显示仓库、目录和 ref。`add` 从该位置读取清单，保存目录和 ref 供 `check` 和 `update` 使用。分支消失时，已安装的副本保持不变。如果 Claude ID 会改变，预览会显示新旧 ID 并阻止重复安装。设置不会自动转移。

成功安装或更新声明了 hooks 的 Codex 插件后，Skillshare 会提醒你在 `/hooks` 中检查。如果已打开的会话仍显示旧错误，请恢复该会话。

## 选项

| Option | Meaning |
|---|---|
| `--target TARGET` | Repeatable selection: `claude`, `codex`, `cursor`, `antigravity` (`agy` alias), `antigravity-cli`, `copilot`, `grok`, `muse`, `pi`, `omp`, `opencode`, `herdr-app`, or the name of [another account of an Agent](#accounts); see the capability table below |
| `--plugin NAME` | Select one plugin from a source marketplace |
| `--name NAME` | Logical package name when adding or importing |
| `--from TARGET` | Import from Claude, Codex, Antigravity CLI, Copilot, Grok, Muse, Pi, OMP marketplaces, OpenCode, or [another account of an Agent](#accounts) |
| `--share` | 把导入 plugin 的[原生 ID 与 marketplace](#native-ids) 记录到共享配置，让其他机器从 Agent 的 marketplace 安装（从 Claude 或 Codex `import`） |
| `--accept-native` | 允许 `sync` 或 `update` 从 Agent 自己的 marketplace 安装共享配置声明的[原生 ID](#native-ids)；当没有终端或 dashboard 审核批准时需要 |
| `--machine-local` | 把 `enable` 或 `disable` 保存到[仅限这台机器](#machine-local)的 plugin 状态，而不是共享配置 |
| `--all`, `-a` | Update all managed plugins (`update` only; cannot be combined with a package name or `--source-ref`) |
| `--dry-run`, `-n` | Preview without changing Skillshare or Agent configuration |
| `--source-ref REF` | Git branch, tag, or commit for `discover`, `add`, and `update`; remote sources only |
| `--entry PATH` | Explicit built OpenCode JS/TS entry, or a [Herdr launcher](#herdr-app) executable, relative to the package root (`discover` and `add`) |
| `--place` | Require adding the mod's panel to the Herdr layout in use, failing if it can't (`add` of one mod with `--target herdr-app`; see [Herdr app](#herdr-app)) |
| `--no-place` | Add a Herdr mod's files without adding its panel to the layout (`add` only) |
| `--revision ID` | Refuse application if source, configuration, or native inventory changed since preview |
| `--skills`, `--exclude-skills`, `--all-skills`, `--no-skills` | 选择 `unpack` 保留哪些 skills（`--include-skills` 是 `--skills` 的别名）；参见[选择要解包的内容](#unpack-selection) |
| `--mcp`, `--exclude-mcp`, `--all-mcp`, `--no-mcp` | 对 MCP 服务器作同样的选择（`--include-mcp` 是 `--mcp` 的别名） |
| `--into DIR` | skills source 中接收解包后 skills 的子目录（`unpack`） |
| `--force`, `-f` | `unpack`：替换该 plugin 并不拥有的 skills 和服务器，并覆盖本地编辑。对已解包 plugin 的 `update` 与 `remove`：同样覆盖或移除本地编辑。被替换或移除的 skill 会进入 trash。参见[所有权](#unpack-ownership) |
| `--accept-audit`, `--skip-audit`, `--audit-threshold LEVEL`（`--threshold`, `-T`） | 解包后 skills 的 audit 选项（`unpack`；对已解包 plugin 的 `update`）。参见 [audit](#unpack-audit) |
| `--yes`, `-y` | 不再询问，直接新增或更改 MCP 服务器（`unpack`；对已解包 plugin 的 `update`） |
| `--json` | 机器可读输出；停用 TUI。失败时以非零状态退出：已输出的计划或结果会说明失败，其他失败（例如无效配置）输出 `{"error": "..."}` |
| `--no-tui` | Disable interactive menus; also respects `tui: false` |
| `--global`, `-g` | Global Skillshare config and native user scope |
| `--project`, `-p` | Project config; Claude, Antigravity, Pi, OMP, or OpenCode (never global fallback) |

JSON 输出包含来源路径和原生标识符。不要在来源 URL 中放置凭据。一次失败的变更操作仍可能
对部分 targets 返回成功结果；当任何 target 失败时，CLI 会以非零代码退出。重试之前请先
检查结果。

## 解包 Agent Plugin {#unpack}

`unpack` 会从 [Agent Plugin](https://agent-plugins.org/specification)（根目录有 `plugin.json` 的 source）中取出 skills 和可移植的 MCP 服务器，把它们作为独立资源保留。Skills 放进你的 skills source，MCP 服务器放进 `mcp.servers`，因此普通的 `skillshare sync` 会把它们写入每个已配置的 Agent。它不会作为原生 plugin 安装；hooks、commands、agents 和不可移植的服务器不会被解包，结果会把它们列为已跳过。

```bash
skillshare plugin unpack owner/repo --dry-run --json              # 列出 plugin 包含的内容
skillshare plugin unpack owner/repo --skills review,lint --mcp docs
skillshare plugin unpack owner/repo --exclude-skills draft --all-mcp --target claude --target cursor
skillshare plugin unpack ./my-plugin --no-mcp --into my-plugin --name my-plugin -p
skillshare sync --all                                            # 交付给各个 Agent
```

`SOURCE` 可以是已有目录、`owner/repo`、HTTPS Git URL 或 GitHub `tree` 链接；`--source-ref REF` 可固定分支、标签或 commit。当 source 含有多个 plugin 时，用 `--plugin NAME` 选择其中一个。`--name NAME` 设置 Skillshare 记录的名称（默认：plugin 的名称）；用同一名称再次解包同一个 plugin 会改变它的选择，但用该名称解包另一个 plugin 会被拒绝。

没有选择类标志时，`unpack` 在终端中会询问。使用 `--no-tui`、`--json` 或没有终端时，它会失败并输出该 plugin 的 skills 和服务器；加上 `--dry-run` 则输出这份发现结果并退出。`--dry-run` 搭配选择时，会预览这些项目，而不写入 config、skills 或服务器。`--json` 输出结果（`bundle`、`items`、`skipped`、`warnings`）。

### 选择要解包的内容 {#unpack-selection}

Skills 和 MCP 服务器分别选择。每一类最多指定下列之一：

| 标志 | 含义 | plugin 之后新增的项目 |
|---|---|---|
| `--skills a,b` / `--mcp a,b` | 只取指定的项目（include 列表） | 报告为 `new upstream ... (not selected)`；不会添加 |
| `--exclude-skills a,b` / `--exclude-mcp a,b` | 除指定项目之外的全部 | 下一次 `update` 时添加；服务器需要先[确认](#unpack-ownership) |
| `--all-skills` / `--all-mcp` | 全部（空的 exclude 列表） | 下一次 `update` 时添加；服务器需要先[确认](#unpack-ownership) |
| `--no-skills` / `--no-mcp` | 这一类一个都不要 | 不会添加 |

两类中至少要选择一类，且 include 中的名称若不在 plugin 里会报错。用不同的选择再次运行 `unpack`，会添加新项目，并移除不再选中的项目。

`--target AGENT`（可重复或以逗号分隔）设置解包后的 MCP 服务器写入哪些 Agent；`--target none` 表示不写入任何 Agent。不指定时，服务器遵循 MCP 默认值。Skills 与 source 中的其他 skill 一样，总是交付给所有 target。`--into DIR` 会把 skills 放在 skills source 的 `DIR/<skill>` 下，因此不会与你已有的 skills 冲突。如果 `DIR` 本身就是 skill 或 tracked repo，或位于其中，则会被拒绝，使用 `--force` 或 `--dry-run` 时也一样。

### 所有权与本地编辑 {#unpack-ownership}

解包后的 plugin 拥有它所写入的 skills 和服务器。Skills 标记在 skill 元数据中，服务器标记在本机的 plugin 状态中（与 plugin 内容相同的 project 服务器，在全新 clone 中也会被识别为已拥有）。

- 与 plugin 并不拥有的 skill 或服务器同名时，`unpack` 会停止。`--force` 会替换它；被替换的 skill 会先进入 trash，因此可以恢复。
- 自 plugin 写入后被编辑过的 skill 或服务器，会被 `update` 跳过并报告为 `modified`。`update --force` 会覆盖它；被编辑过的 skill 会先进入 trash。
- 新增服务器，或改变服务器运行或接收的内容（command、args、URL、`env`、headers 或 bearer token）的更新会停下来，直到你确认。`unpack` 会直接加入你选择的服务器，不会询问；但上次解包之后 plugin 才新增的服务器除外，除非你用 `--mcp` 指名。在终端中 Skillshare 会询问；否则请加上 `--yes` 重新运行。确认只对所显示的 commit 有效，因此 source 若已前进，会被拒绝。
- 没有终端时（例如 CI 或定时脚本），或使用 `--json` 时，Skillshare 无法询问。此时需要确认的 `update` 或 `unpack` 会以非零状态退出，且不会为该 plugin 写入任何内容；`update --all` 仍会更新其他 plugin。`skillshare plugin update --all --yes` 会在没有人看过的情况下接受更改，因此请先用 `skillshare plugin update --all --dry-run` 列出它们。
- `skillshare uninstall`、`move`、单个 skill 的 `update` 和 dashboard 的 SKILL.md 编辑器会拒绝处理已解包的 skill，并指回这里。要移除其中之一，请用 `unpack` 更改选择。
- `skillshare mcp remove` 和仪表盘的 MCP 移除对话框会拒绝处理 bundle 拥有的 server，并指回这里。要移除其中之一，请用 `unpack` 更改选择；`plugin remove` 会一并移除 bundle 的 skill 和 server。

### Audit {#unpack-audit}

每个 skill 在写入前都会经过 audit。只要有 finding 达到或超过阻止阈值，整个 unpack（或 update）会在写入任何内容之前停止。阈值取自 `--audit-threshold`（`critical`、`high`、`medium`、`low`、`info`，或 `c|h|m|l|i`），否则与 `install` 相同：先取 `audit.block_threshold`，再取 `audit.profile` 对应的级别，最后取默认值。项目中未设置的项取自全局 config。`--accept-audit` 会继续执行，并把这些 finding 记录为对所审阅的 commit 已接受，之后的 update 不会再因它们停下。`--skip-audit` 会跳过扫描。两者是不同的标志：接受会留下记录，跳过不会。

### 范围与 `bundles` 记录 {#unpack-bundles}

`unpack` 遵循 `-g` 和 `-p`；两者都不给时，若当前目录有 project config 就用 project 模式，否则用 global。每个解包后的 plugin 记录在该范围 `config.yaml` 的 `bundles:` 下（参见 [`bundles`](../targets/configuration.md#bundles)），它写入的内容则记录在本机的 state 目录中。

当 skill 存放在项目内时，解包后的 skills 和 `.metadata.json` 会加入 `.gitignore`，因此 Git 看不到它们。项目内的本地 plugin 来源会以项目相对路径记录。使用 `--config local` 或本地 plugin 来源位于项目外时，只忽略元数据，可以提交 skill 文件。已经提交过的解包 skill 也会继续让 Git 看到。全新 clone 之后，运行 `skillshare plugin update --all -p` 即可恢复这些 skills，前提是能访问 plugin 的 source。`plugin remove` 或更改选择时保留下来的已编辑 skill 会变成本地 skill，Git 可以看到它。

### 日常命令 {#unpack-commands}

| 命令 | 对已解包 plugin 的作用 |
|---|---|
| `plugin list`、`plugin inspect NAME` | 列在 **Unpacked plugins (bundles)** 下，并附上它添加的 skills 和服务器；`--json` 有 `bundles` 键。若 plugin 同时以原生方式安装在 `plugins:` 下，会加上标记，因为 Agent 可能加载重复内容 |
| `plugin check [NAME]` | 报告 `up_to_date`、`update_available`、`conflict` 或 `modified`，以及 upstream 的新增项目；不做任何更改。如有同名的原生 plugin，`NAME --target` 会检查原生 plugin |
| `plugin update NAME` 或 `--all` | 重新读取 source、audit 并写入变更；接受 `--dry-run`、`--source-ref`、`--force`、`--accept-audit`、`--skip-audit`、`--yes`、`--audit-threshold`。`--all` 会连同原生 plugin 一起更新已解包的 plugin。如有同名的原生 plugin，`NAME --target` 会更新原生 plugin |
| `plugin remove NAME` | 把 plugin 的 skills 移入 trash，移除它的服务器和 `bundles:` 条目。你编辑过的 skill 或服务器会保留（变成你的。在全局模式下，来自 git 或归档 source 的 skill 仍可从那里更新）；`--force` 会连它们一起移除。`--dry-run` 可预览。加上 `--target` 时只会移除原生 plugin 的绑定，保留同名的解包 plugin。 |
| `sync`、`sync plugins` | `sync plugins` 只处理原生 plugin。要交付已解包的 skills 和服务器，请运行 `skillshare sync`（或 `sync --all`） |

`skillshare update` 和 `skillshare check` 不会动已解包的 skills；在其中指定该 plugin 的名称会失败，并提示改用 `plugin update` 或 `plugin check`。dashboard 在 [Plugins 页面](./ui.md)管理它们。

## Target 支持

| Target | Format | Global | Project | Update |
|---|---|:---:|:---:|---|
| Claude Code | `.claude-plugin/plugin.json` | Yes | Yes | Native update。受管理的插件内容有变、版本相同或留空时，使用 `--keep-data` 重新安装。跳过已停用的插件，CLI 不支持此选项时阻止重装。 |
| Codex | `.codex-plugin/plugin.json`, Agent Plugins root manifest, or Claude manifest | Yes | No | 刷新经审核的来源后再次 add，仅限在 Codex 中为启用状态 |
| Cursor | `.cursor-plugin/plugin.json` or Agent Plugins root manifest | Yes | No | Replace reviewed local copy |
| Antigravity Desktop | `.antigravity-plugin/plugin.json`、`.gemini-plugin/plugin.json` 或根目录下的 `plugin.json`（须明确指定名称） | Yes | Yes | Replace reviewed local copy |
| Pi | `package.json` with `pi` resources, or `pi-package` keyword and conventional resource folders | Yes | Yes, with native project trust | Refresh managed source snapshot |
| Oh My Pi | Marketplace-backed local/Git plugins with native-compatible metadata, and `npm:` packages | Fresh-cache install/reinstall, import and scoped removal | At OMP's project anchor | Updates reinstall into fresh cache; removal retains shared cache; [`prune`](#omp-prune) removes what nothing uses |
| OpenCode | `package.json` with an SDK dependency, `.opencode/plugins/` entry, or explicit `--entry` | Yes | Yes | Refresh managed source snapshot |
| Herdr app | 无 plugin manifest 的 source 根目录下的 `mods/<id>/main.js`，或用 `--entry` 指定的启动器 | Yes | No | 替换 Skillshare 安装的文件 |

| Antigravity CLI | `.antigravity-plugin/plugin.json`、`.gemini-plugin/plugin.json`、根目录下的 `plugin.json`，或 `agy` 接受的 Claude manifest | Yes | No | Refresh reviewed source, only if native enabled state is known and enabled |
| GitHub Copilot CLI | `.plugin/plugin.json`, `.github/plugin/plugin.json`, Claude manifest, or Agent Plugins root manifest | Yes | No | Refresh reviewed source, only if native enabled state is known and enabled |
| Grok Build | `.grok-plugin/plugin.json` or Claude manifest | Import/remove only; native trust required for install | No | Update natively |
| Muse Code | `.muse-plugin/plugin.json`, Claude or Codex manifest, or Agent Plugins root manifest | Yes | No | Install the refreshed snapshot again; a plugin disabled in Muse stays disabled |
| Kimi Code | `kimi.plugin.json` or `.kimi-plugin/plugin.json` | Discovery only | No | Not automated |
| Hermes | `.hermes-plugin/plugin.yaml` | Discovery only | No | Not automated |
| Devin | `.devin-plugin/plugin.json` | Discovery only | No | Not automated |

Kimi 的非交互式生命周期、Hermes 的 profile 清单/同意流程，以及 Devin 的本地清单/信任/云端区分，
这些适配器尚未验证。它们的格式会在 discovery 阶段展示，但安装会被禁用并给出原因。来源声明
支持某个 target 并不意味着 Skillshare 就能管理它。`list --json` 和 `discover --json` 包含
`targetDefinitions`，列出允许的操作；discovery 还会为每种格式暴露 `targetInfo`，包含版本、
组件、entry 和验证问题。损坏的 manifest 只会隔离到其对应的 target；格式错误的 catalog
会以警告形式报告，而不会隐藏有效的格式。

Claude Code 的 [mod](https://code.claude.com/docs/en/plugins/mods/overview) 只在 Claude Code 中运行。Claude package 的 `hooks/hooks.json` 只列出 `modules`、没有 hook 事件时，其他读取 Claude manifest 的 Agent 只会看到 package 中 hooks 以外的部分；整个 package 只有 mod 时，就不会列给它们。

### 某个 Agent 的另一个账号 {#accounts}

声明为[某个 Agent 的另一个账号](/docs/reference/targets/configuration#agent-config-dir)的 target 同样是一个 plugin target，适用于 `claude`、`codex`、`opencode` 和 `pi`、设置了 `data_dir` 的 `muse`（见下文），以及 `config_dir` 为命名 profile 的 agent 目录 `~/.omp/profiles/<name>/agent` 的 OMP 账号（见下文）。Skillshare 会通过 `CLAUDE_CONFIG_DIR`、`CODEX_HOME`、`OPENCODE_CONFIG_DIR` 或 `PI_CODING_AGENT_DIR`（OMP profile 账号使用 `OMP_PROFILE=<name>`），针对该账号的配置目录运行该 Agent 自己的 CLI：

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
```

```bash
skillshare plugin add owner/repo --target claude-work
skillshare plugin import demo@market --from claude-work
```

设置了 [`cli`](/docs/reference/targets/configuration#agent-config-dir) 的账号会改用那个兼容的 CLI，例如 Pi 账号用 `omo`，并针对同一个配置目录运行。Pi 账号还会设置 `SENPI_CODING_AGENT_DIR` 和 `OMO_CODING_AGENT_DIR`，因为 Pi 的 fork 会先读这两个变量，再读 `PI_CODING_AGENT_DIR`。找不到 CLI 时操作会失败；Skillshare 不会改用 Agent 本身的 CLI。

Muse 账号在设置了 [`data_dir`](/docs/reference/targets/configuration#agent-config-dir) 时是 plugin target。Muse 把已安装的 plugin 保存在 `$XDG_DATA_HOME/muse` 下，而 `config_dir` 并不覆盖这个位置，因此 Skillshare 运行 `muse` 时，会把 `XDG_CONFIG_HOME` 和 `XDG_DATA_HOME` 设为 `config_dir` 与 `data_dir` 上一级的文件夹。没有 `data_dir` 的 Muse 账号没有 plugin，因为它的 Muse 会共用你自己的 plugin store。

```yaml
targets:
  muse-work:
    agent: muse
    config_dir: ~/.muse-work/muse
    data_dir: ~/.local/share/muse-work/muse
```

如果你用 `XDG_CONFIG_HOME=~/muse-config` 和 `XDG_DATA_HOME=~/muse-data` 启动那个 Muse，就设置 `config_dir: ~/muse-config/muse` 和 `data_dir: ~/muse-data/muse`。

当运行 Skillshare 的 shell 中的 `XDG_DATA_HOME` 指向某个账号的 store 时，`muse` target 会被阻止，因为它会把该账号的 plugin 当作你自己的来管理。要管理你自己的 Muse plugin，请在没有该变量的 shell 中运行 Skillshare。

当 OMP 账号的 `config_dir` 是命名 profile 的 agent 目录 `~/.omp/profiles/<name>/agent` 时，它也是 plugin target。Skillshare 会以 `OMP_PROFILE=<name>`（或账号的 `cli`）运行 `omp`，并且只管理该 profile 的 plugin store、marketplace 注册表和 cache。其他 OMP `config_dir` 不会重定向 OMP 的 plugin store，也不会成为 plugin target。如果 shell 中的 `OMP_PROFILE` 或 `PI_PROFILE` 选中了同一 profile，普通 `omp` target 会在该 profile 上被阻止。

这个账号会沿用它所属 Agent 的各项操作，并以自己的名称保存自己的绑定，因此一个 plugin 可以只安装在其中一个账号而不装在另一个账号。账号只存在于 global 作用域：项目的 plugins 属于该项目，而不属于某一个账号。`--target` 和 `--from` 都接受账号名称，终端选择器和仪表盘的 Plugins 页面也会把它列在各个 Agent 旁边。

### Cursor 与 Antigravity

这些适配器会将整个 plugin 复制到有文档记录的本地发现目录中。它们不需要 CLI 可执行文件，
也不会修改 marketplace 注册表：

- Cursor：`~/.cursor/plugins/local/<name>`；必须允许本地导入。重新加载
  Cursor 并检查 Customize。已安装的同名 marketplace plugin 优先于本地副本。
- Antigravity desktop：全局为 `~/.gemini/config/plugins/<name>`；在工作区中为 `.agents/plugins/<name>`
  （或已存在的 `_agents/plugins/` 目录）。如果两个工作区目录都存在，请先合并它们。
  原生 manifest 的查找顺序为 `.antigravity-plugin/plugin.json`、`.gemini-plugin/plugin.json`、根目录下的 `plugin.json`。如果包含多个插件的仓库中存在 `.antigravity-plugin/marketplace.json`，`antigravity` 和 `antigravity-cli` 就只使用这份 catalog，不会回退到 `.claude-plugin/marketplace.json`。
- 独立的 **agy CLI** 有单独的 plugin store。`antigravity` target 管理的是
  desktop/workspace 的发现路径，而不是该 CLI store。`agy` 只是 Skillshare target 的一个别名；
  使用 `--target antigravity-cli` 表示独立 CLI，`--target agy` 保留其原有的 desktop 含义。

对这些本地 packages 使用 `plugin add`。不支持导入预先存在的本地文件夹或
marketplace 安装。Skillshare 拒绝覆盖非自身拥有的文件夹、symlinks 或本地已编辑的受管理内容。plugin 的 hook 运行时留下的 Python `__pycache__` 文件夹不算编辑。
显式的 Antigravity manifest 名称可以在 Git 检出和快照之间保持身份稳定。

### Herdr app {#herdr-app}

`herdr-app` target 通过复制文件来安装 Herdr mod 和启动器应用。它只支持 global，Skillshare 不会直接运行包里的代码。Herdr 的主目录是 `$HERDR_APP_HOME`，未设置时为 `~/.config/herdr-app`。

在没有插件清单或 marketplace 目录的来源中，Skillshare 会查找根目录下的 `mods/<id>/main.js`，并将 mod 安装到 `<herdr home>/mods/<id>`。如果软件包在大型仓库的子目录中，请粘贴包含 `mods/` 的 GitHub 文件夹链接；如果只想选一个 mod，请粘贴它的 `mods/<id>/main.js` 链接。更新会沿用链接中的 ref，也可以用 `--source-ref` 指定其他 ref。

在 Dashboard 的**仓库或文件夹**中粘贴链接并搜索。安装启动器时，另外在 **Herdr 启动器可执行文件**填写路径；安装 mod 时留空。启动器也可使用普通的 `package.json`。

发现多个 Herdr mod 时，可以多选或全选后一起预览。每个 mod 独立管理，不会导入布局或主题。Herdr 根据 `place` 自动写入的布局项目不会随 mod 一起删除。

单独添加一个在 `mod.json` 中声明 `left`、`right`、`top` 或 `bottom` 的 mod 时，默认勾选**在 Herdr 中显示 mod 面板**，CLI 无需标志即会放置。让 Herdr 保持打开，预览会包含安装文件，以及把面板添加到正在使用的布局，重装时也一样。窗口会停留在该布局上。官方 Skillshare mod 无论来自 Mod 包还是 Layout 包，都以同样方式添加按钮和面板。已有的位置不会重复添加。Herdr 关闭时，Dashboard 和 CLI 只安装文件，并提示在 Herdr 打开后再添加一次该 mod；传入 `--place` 则会把这种情况视为错误。在 Dashboard 中，该 mod 的菜单随后会提供**在 Herdr 中显示面板**，只添加面板，并保留已安装的文件。若只想安装文件，请在预览前取消勾选该选项（在 CLI 中传入 `--no-place`）。

Herdr 每次启动都会替换自带的布局（`main`、`terminals`、`win98`），所以正在使用其中之一时，Skillshare 会先把它复制一次，命名为 `<name>-skillshare`，并切换到该副本。之后放置的 mod 都会加到这个副本里；如果窗口已回到原布局，会再次切换到该副本。每个 mod 的节点都有自己的 ID（`skillshare-dock-<mod>`；官方 Skillshare mod 则是 `skillshare-toggle` 和 `skillshare-panel`），因此多个 mod 可以共用同一个布局而不会互相覆盖。

取消选择 Herdr 后同步会卸载 mod，并从布局中取出它的节点，但保留软件包记录；窗口不会移动。重新勾选并同步会重新安装 mod 并把节点放回去。如果布局已变化、节点不再适用，mod 仍会安装，结果中会说明这一点。**移除**只取出该 mod 自己的节点，保留你的修改和其他 mod。Skillshare 由 Herdr 自带布局复制出的副本，在没有其他 mod 放在其中、且布局及其尺寸和主题都未被修改时，会先把窗口切回原布局再删除；否则会保留。旧版本记录的布局副本，若未修改，仍会照旧切换回去并删除；已修改的会保留，只是去掉被移除 mod 的节点。需要切换布局时请保持 Herdr 打开。

指向 mod 文件夹外部的链接不会被复制。

```bash
skillshare plugin add owner/herdr-mods --plugin my-mod --target herdr-app --no-tui -g
skillshare plugin add owner/lantern --entry bin/lantern-app --target herdr-app --no-tui -g
```

Lantern 这类启动器应用需要 `--entry`，即 source 中可执行文件的路径。命令名取自 entry 文件名：`bin/lantern-app` 对应 `lantern-app`。Skillshare 把 source 复制到自己的 state 目录并显示受管理的入口路径。将命令指向该路径；更新后路径保持不变。启动器只支持 macOS 和 Linux。

Skillshare 管理整个安装文件夹，并在更新时替换它。本地修改会阻止更新和删除，直到你保存这些修改。安装文件夹中的隐藏文件、`node_modules`、`__pycache__`不计入修改检查；mod 根目录的 `jsconfig.json` 和 `.d.ts` 文件也不计入；更新不会保留它们。source 包含这些文件时仍会复制。删除会移除整个文件夹，包括生成的文件。替换中断时，请在重试前检查提示的备份。

Skillshare 不会接管不是它安装的 mod 或启动器，也不提供 `import`。如果同名 mod 或启动器已存在，`add` 会拒绝。先把它移开，再重新 add：

```bash
mv ~/.config/herdr-app/mods/my-mod ~/my-mod.bak
```

`update` 显示安装路径，不代表 mod 已在运行。Herdr 在文件变化时会重新加载 mod；用 `herdr-app status` 确认。`place: none` 的 mod 不会被自动放置，需要手动加到 layout 中。更新启动器前，先关闭该应用的聊天和 readout，更新后再重新打开。

在没有 Herdr app 的机器上（主目录不存在），`sync`、`check` 和 `update` 会跳过 `herdr-app` 绑定（包括启动器），不获取任何内容，plugin 的其他 target 照常运行。绑定声明会保留。在这样的机器上 `add` 到 `herdr-app` 会被拒绝。`remove` 会删除绑定而不创建主目录，其他操作会跳过该绑定。主目录存在但不是文件夹时，这个 target 会被阻止。

### Oh My Pi (OMP) {#omp}

OMP 使用自己的 marketplace 生命周期，而不是 Pi 的 package 命令。Skillshare 管理经审核的本地/Git
plugin 来源，并导入以 `name@marketplace` 标识的原生 marketplace 条目：

```bash
skillshare plugin add ./my-omp-plugin --target omp --dry-run --json -g
skillshare plugin add ./my-omp-plugin --target omp --no-tui -g
skillshare plugin import demo@my-market --from omp --dry-run --json -g
```

安装需要 OMP **18.6.1+**、经审核的本地/Git 来源、一个经过验证且从未使用过的 cache 目标位置，
以及一个尚不存在的作用域本地运行时目标位置。运行时 package 名称来自经审核的来源，而不仅仅是
marketplace 名称。已存在的模块目录或链接会阻止安装，而不会被替换；目标位置会绑定到预览，并在
安装前再次检查。适配器会让 plugin 树保持完整，使用原生 marketplace 安装，并验证产生的注册。
Catalog 优先使用 `.omp-plugin/marketplace.json`，仅在 OMP catalog 不存在时回退到
`.claude-plugin/marketplace.json`。OMP entry 可以指向在 `package.json` 中声明 `omp.extensions` 或 `pi.extensions`
的包；即使 npm 名称不同或缺失，也会使用 marketplace 的 plugin 名称。
不同 catalog 将同名 plugin 放在不同目录时，OMP 会保留自己的路径、版本和 components。
文本 discovery 会分行显示不同 build；JSON 保留一个逻辑 candidate，通过 `targetInfo` 提供各 target
的路径和 metadata。target 版本不同或其中一个未知时，共享 `version` 为空；
不选 Agent 加入管理时不会记录任意一个 build 的版本。只要 OMP catalog 存在，缺失或无效的 OMP entry 都不会回退到 Claude build。
预览不会调用 OMP 原生的 `--dry-run`，因为它可能会写入文件。应用前请先审查来源：OMP 可能会在下次
启动时于进程内执行 plugin 的 extension 和工具，而且没有项目信任提示。安装成功并不能证明这些资源
已成功加载。

**npm 依赖：** `omp plugin install` 只复制插件，不会安装插件 import 的包。
当插件的 `package.json` 列有 `dependencies` 或 `optionalDependencies` 时，Skillshare 接着会在 OMP 安装它的 cache 文件夹中运行
`bun install --production --omit=peer --ignore-scripts`，因此来源不需要附带 `node_modules`。bun 使用插件自己文件夹中的 lockfile；更大仓库根目录的 lockfile 不会被复制。
不运行任何安装脚本，包括插件自己的 `postinstall`，因此含原生代码的依赖必须附带 prebuild。
由于 OMP 自己提供 Pi 运行时，peer 依赖会被跳过。这些依赖不属于经审核的快照。
运行 Skillshare 的机器的 `PATH` 上必须有 bun，否则安装会被阻止。
bun 失败时，Skillshare 会用下文所述的 scope 级 adapter 把插件从该 scope 再次移除，并保留 cache：
在该文件夹运行消息中显示的 `bun install` 命令查看原因，然后再次同步。
更新会先移除旧版本再安装新版本，所以更新失败后，在那次同步之前该 scope 中两个版本都没有。
更新会重新安装到新的 cache，因此依赖也会重新安装。
cache 文件夹缺少 `package.json` 所列依赖的插件（例如由较早版本的 Skillshare 安装的，或 bun 安装中断的），`sync` 或 `update` 发现时会在计划中说明，应用后在那里运行同样的 `bun install`。失败时插件保持原样；没有 bun 时，计划只说明缺少什么，其余同步照常进行。`doctor` 也会报告这类插件。

**OMP 18.6.1+ 的共享 cache 限制：** 它原生的 uninstall 和 upgrade 可能会删除或替换仍被另一个项目
引用的 plugin cache 文件。在 18.13.0 之前，它们只检查用户注册表和当前项目的注册表。从 18.13.0 起，它们还会检查 OMP 的
`project_registries.json` 索引中的项目，该索引只列出自该版本起安装过的项目。两者都无法确认这些操作
对所有项目是否安全。Skillshare 不会调用这些破坏性命令。**Remove** 以及停用后同步会改用一个限定作用域的
适配器，删除该安装的注册表条目、运行时选择和经过验证的 `node_modules` 链接。plugin 会从该作用域
卸载，而不只是停用。共享 cache、marketplace 和 plugin 设置会保留；没有任何地方使用的部分由 [`plugin prune`](#omp-prune) 移除。
当旧 cache 仍存在时，重新安装会自动选择新的 marketplace/cache 身份，不会替换其他项目可能使用的
文件。无法读取、是链接或不是目录的 cache 目标位置仍会被阻止。安装到已注册且归属已验证的 marketplace 前会刷新目录。

移除需要经过验证的 18.6.1+ 元数据契约、无歧义的 JSON，以及已证实的运行时链接所有权。
若存在原生注册，即使绑定版本不同，它也必须作用域相符，且版本和 cache 路径经过验证。真实的模块文件夹、外部链接、npm 依赖冲突或无法确定的运行时拥有者都会被拒绝。如果 cache
manifest 缺失，适配器会要求一个唯一的 runtime-lock key，且其作用域本地链接指向该安装的 cache；
它绝不会猜测 marketplace 名称，也不会在实际运行时链接仍然安装的情况下报告成功。无法验证的有效
安装仍会被阻止。如果原生 uninstall 已经移除了 cache、注册和运行时链接/选择，Forget 只会丢弃过时的
Skillshare 绑定；另一个 plugin 的 `node_modules` 目录不会阻止它。原生文件的变更会使预览失效。
部分完成的移除可以根据保留的 cache 和绑定身份重试，无需保存完整的原生设置备份。在 Windows 上
写入还需要可验证的私有 ACL；Skillshare 不会为了通过检查而更改权限。不会运行任何 extension 代码。

适配器会将 Skillshare 的移除操作串行化，并检查原生文件的 revision，但 OMP 的 plugin 命令不参与
它的锁；请不要同时运行原生 plugin 变更操作。这不是一个原子的多文件原生事务。
更新从不运行 OMP 原生的 upgrade：它用同一个适配器移除这个 scope 的注册，再把经审核的 commit
安装到新的 cache identity，因此保留的 cache 会继续留给其他项目。移除前会先下载并检查该 commit：
无法读取来源时，旧的安装保持原样，更新报告为失败。移除后安装失败时，绑定会停在 `pending: install`，
下一次 `update` 会完成它。无法验证移除时，更新会被阻止；
`update --all` 会报告失败及原因，并继续处理其他目标。没有经审核的来源，导入的代码永远不会被升级。

项目操作要求所选的根目录与 OMP 原生的项目锚点相符；它们绝不会悄悄地安装到 global 或某个上层项目中。
命名 profile 通过 `OMP_PROFILE` 或 `PI_PROFILE` 选择（只要定义了 `OMP_PROFILE` 就以它为准；
`default` 或空值选择默认 profile）。每个命名 profile 都有自己独立的 plugin store、marketplace
注册表和 cache，位于 `~/.omp/profiles/<name>/`（若该 profile 目录存在于 XDG 数据根目录下，则位于
该处），Skillshare 只操作选中的 profile。使用 `agent: omp` 和
`config_dir: ~/.omp/profiles/<name>/agent` 声明的 OMP 账号会作为固定到该 profile 的 plugin target
提供；其他 config 目录不会重定向 OMP 的 plugin store，也不会成为 plugin target。当选中的 profile
已由某个 OMP 账号 target 管理时，普通 `omp` target 在该 profile 上会被阻止，避免两者管理同一个
store；请改用该账号 target 或选择其他 profile。声明账号之前由普通 target 安装在那里的
plugin 仍归普通 target 管理：请在选中该 profile 时用 `--target omp` 移除，再添加到账号。账号只存在于
global，因此 project 模式始终跟随选中的 profile。由于普通 `omp` target 每个 plugin 只保留一份本地
receipt，把 `OMP_PROFILE`/`PI_PROFILE` 切换到另一个 profile 后，该 plugin 的 sync、import 和 remove
会被阻止并提示 `Native account or scope changed`；如果要在多个 profile 中管理同一个 plugin，请为每个
profile 声明一个 OMP 账号 target。plugin 管理跟随选中的 profile，而普通 `omp` target 的 skills 和 MCP
仍使用默认的 `~/.omp/agent`（除非设置了 `PI_CODING_AGENT_DIR`）。`PI_CONFIG_DIR`，
以及默认 profile 中的 `PI_CODING_AGENT_DIR`，仍会阻止 plugin 管理。迁移过的原生 cache 会使现有预览失效。

原生的 npm/Git/link package 会出现在清单中，但不会作为 marketplace plugin 导入。请在 OMP 中管理
这些 package，或按下文所述用 Skillshare 添加 npm 包。不要另外把 plugin 的 extension、hook、
skill 或 MCP 条目复制到 Skillshare 的其他资源中。

#### 清理旧的 OMP marketplace {#omp-prune}

OMP 每次更新都会安装到新的 marketplace 和 cache 身份，并保留旧的，因为其他项目可能仍在使用它。`plugin prune` 会移除没有任何地方使用的那些：

```bash
skillshare plugin prune --target omp --dry-run -g   # 列出将被移除的内容
skillshare plugin prune --target omp -g             # 移除
```

每次运行只处理一个 plugin store。对于 [OMP 账号](#accounts)，请传入它的名称，例如 `--target omp-work`。

只有此配置创建的 marketplace 才是候选：从此配置的快照文件夹注册的 `skillshare-*` marketplace，或其快照仍然存在的 cache 文件夹。若此配置的 plugin 状态仍指向它、OMP 将它列为已安装，或下列任一来源通过注册表条目或 `node_modules` 链接引用其 cache，则会保留：

- 用户 plugin 注册表；
- project 模式下当前项目的注册表；
- OMP 的 `project_registries.json` 索引中的每个项目；
- 此机器上任何 Skillshare 配置安装过 OMP plugin 的每个项目。

对每个要移除的项，Skillshare 会运行 `omp plugin marketplace remove`，它只删除注册和 OMP 的目录副本，然后删除其 plugin cache 文件夹和快照。若其中任一注册表、索引或 plugin 状态无法读取，则不会移除任何内容。两个来源都不知道的项目不会被检查：例如在 18.13.0 之前的 OMP 版本中，你自己用 `omp plugin install` 安装了 Skillshare marketplace 的 plugin 的项目。其他配置创建的 marketplace（例如某个项目自己的）留给该配置的 `prune` 处理。

在终端中，prune 会列出将移除的内容并先询问；使用 `--no-tui` 或 `--json` 时不询问直接移除。`--json` 会报告 `removed` 和 `kept` 条目，包含其 cache 文件夹、快照和大小。`update` 从不执行 prune。

#### Oh My Pi 的 npm 包

`plugin add npm:<package>` 也能把发布在 npm 上的包安装到 OMP，作用范围可以是用户或项目：

```bash
skillshare plugin add npm:@scope/package --target omp --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target omp --no-tui -p
```

OMP 自己的 `omp plugin install --scope project` 不接受 npm 来源，Skillshare 也不会拿 npm 来源去运行它。
Skillshare 改为向公开的 npm registry（`registry.npmjs.org`）查询该包，下载它的 tarball，用 registry 公布的
sha512 integrity 校验，然后解包。预览会列出这份副本，OMP 再通过上面的 marketplace 路径安装它，
接着用 bun 安装它的 npm 依赖。不会运行任何 install script。包的 `package.json` 必须声明
`omp.extensions` 或 `pi.extensions`；否则 OMP 那一行会被阻止，同一次 add 中的 Pi target 仍会安装。包中有多个 plugin 时，
用 `--plugin` 选择其中一个。tarball 中的链接和其他特殊条目会被跳过，路径跳出包范围的条目会让整个包被拒绝。

OMP 只接受单独的包名（取 npm 的最新版本），或精确版本，例如 `npm:<package>@1.2.0`。版本范围或标签会被拒绝，
因为它们在你查看之后可能改变。如果 npm 在预览与应用之间发布了新版本，应用时会要求你重新预览。
`check` 会拿记录的版本与 npm 的最新版本比较，不会下载包；`update` 通过与其他 OMP 来源相同的刷新流程安装新版本；
用精确版本添加的包会停留在该版本。即使 `.npmrc` 为该包指定了其他 registry，Skillshare 也总是查询公开 registry，
因此只发布在私有 registry 的包无法添加到 OMP。

同时以 Pi 和 OMP 为 target 添加时，只会记录一个包。Pi 会下载自己的副本并运行它的 install script，
详见「pi.dev 的 npm 包」一节；OMP 安装的则是 Skillshare 下载的那份副本。`import --from omp` 仍然不会导入 OMP 用 bun 安装的 npm 包。

#### 选择独立的 OMP extension

打开 OMP target 的 **Extensions** 标签页，即可查看基于文件的选择。卡片按来源和作用范围分组文件：
plugin 按其检查到的 package 根目录分组，其他文件按目录分组。文件列表始终可见。plugin 卡片使用
package 图标，以及来自原生 package 身份（而不是 extension 文件夹名称）的 `Plugins · <name>`
标题。已知的 manifest 版本和作用范围会保持显示，并以 **Open Plugins** 导航图标代替重复的来源标签。
共享文件夹以相对于 plugin 的路径显示，完整文件路径保留在提示中。**Details** 使用与 Pi 相同的带
标签双栏布局，显示完整来源、原生名称、选择标识符和备注。缺少身份元数据时会退回到检查到的文件夹；
不会猜测 package 身份或版本。只读原因以及指向 Hooks 或 Plugins 的链接会和对应条目一起显示。
受支持的独立模块带有开关；**Preview** 会显示变更，**Apply** 只会写入所选原生 YAML 设置文件中的
`disabledExtensions`。Global、project 和显式配置的账号目录彼此独立。编辑器会保留不相关的 YAML
和注释，在 OMP 原生锁下再次检查已审核的 revision，并拒绝过时或忙碌时的写入。

选择编辑要求所选启动器背后是一个可验证的 OMP **18.6.1+** package。无法识别的版本、独立二进制文件
和包装启动器保持只读。这项检查只读取 package 元数据，不会运行 OMP。同名的模块分组、绕过
disabled-name 过滤器的显式文件、环境中的 `hooks/pre|post` factory、不确定的选择以及链接路径都是
只读的。由 Hooks 拥有和由 plugin 拥有的条目仍由各自的管理器负责。

备份会在 Skillshare state 目录下的 `omp-extensions/backups` 中记录变更前后的选择以及设置的哈希，
而不记录不相关的 YAML 值或凭据。它是一份选择恢复记录，不能用来恢复整份设置。应用成功描述的是
磁盘上的配置，而不是正在运行的 extension；重启/重新加载仍需在 OMP 中进行。

### Pi 与 OpenCode

Pi 保留同一包的第一条全局注册与最后一条 project 注册。如果更早的全局来源或更晚的 project 来源无法确认 identity，Skillshare 无法证明哪条注册具有优先权，因此可能被覆盖的条目（包括继承的 project delta）会保持 Unknown／只读，不会通过删除 URL query 来猜测 identity。不受这项不确定性影响、已确认的条目仍可编辑。

Pi 使用 `pi install` / `pi remove`；清单读取有文档记录的 package 设置，
而不加载 extension 代码。`PI_CODING_AGENT_DIR` 会被遵循。Pi 的 project trust 必须在 Pi 中建立；
Skillshare 不会替你传递 `--approve`。

#### pi.dev 的 npm 包

`plugin add npm:<包>` 会通过 Pi 本身安装发布在 npm 上的包，例如 [pi.dev](https://pi.dev/packages) 列出的包：

```bash
skillshare plugin add npm:@scope/package --target pi --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target pi --no-tui -g
```

Pi 会下载包并运行它的 install script，Skillshare 无法事先检查内容；添加前请先在 pi.dev 或 npm 确认包。`discover` 不接受 npm 来源，npm 来源也不接受 `--source-ref` 或 `--entry`，除非选择了 OMP target，否则也不接受 `--plugin`。只有 Pi target（包括运行 `pi` 的 Pi 账号）和 Oh My Pi 能接受 npm 来源；Oh My Pi 的安装方式不同，详见「Oh My Pi 的 npm 包」一节。运行其他可执行文件的 Pi 账号，请用那个可执行文件安装后再导入。搭配 `--project` 时，Pi 会把包装进项目的设置；项目一旦有 `.pi` 文件夹，要先在 Pi 信任这个项目，Pi 才会修改它的包。

Pi 每个包名只保留一条。Pi 已经有相同来源时，`add` 会导入它；同一包的其他版本则会安装，由 Pi 替换那一条的来源。`update` 会运行 `pi update`，但固定在精确版本的包 Pi 会保持原版本，请改用新版本重新添加。对于没有指定版本就添加的包，`check` 会拿已安装包 `package.json` 里的版本，和公开 registry 上 npm `latest` 标签指向的版本比较；`update` 遇到已经是该版本的包时不做任何事。带版本范围或标签添加的包、被环境变量或 `.npmrc` 指向其他 registry 的包，或版本不是单纯 `X.Y.Z` 的包，会显示为需要在 Pi 里检查。dashboard 会在 Plugins 页面和 Pi target 的 Extensions 分页显示每个 Pi 包的已安装版本。如果你关闭了包里的某些 extension，Pi 会把这些规则保留到新版本，Skillshare 也会重新记录，之后重装时会还原。已经由另一个 Skillshare 包管理的 Pi 包会被拒绝，请改为更新或移除那一个。

在 dashboard 的添加对话框，可以直接粘贴 `pi install npm:<包>` 命令或包的 pi.dev 网址，两者都会转成对应的 `npm:` 来源。

#### 选择 package 的 extension

在 dashboard 中，`pi` 和 Pi 账号的 target 页面有一个 **Extensions** 标签页。它列出该 target 的 `settings.json` 中每个包条目，以及其过滤规则选中的 extension。由 Skillshare 管理的包使用 package 图标和 `Plugins · <name>` 标题，与 OMP 的 plugin 卡片一致。它们会保留已安装版本、作用范围和相关的项目覆盖形式；导航图标会打开 Plugins。不受管理的 Pi 包保留其原生身份和 Pi 图标。这种呈现方式不会改变所有权或 extension 选择规则。extension 行保持可见；**Details** 会单独显示来源和过滤规则。开关会在该条目的 `extensions` 列表中写入一条精确的 `+path` 或 `-path` 规则；但如果删除该文件自身的精确规则就能得到开关要的状态，开关会改为删除那条规则，所以把文件切回其余规则选中的状态时不会留下规则。**Remove rule** 只在开关不会删除规则时显示，它会删除该文件的精确规则（无论写成相对路径还是绝对路径），之后该文件由其余规则决定；结果会显示在预览中。应用前一定会先显示预览，并且只修改这些列表：条目的其他键、`skills`、`prompts` 和 `themes` 过滤规则、glob 和 `!` 规则，以及文件的其余部分都保持原样。字符串条目会变成 `{"source": ...}`，以便放入规则。对于字符串条目，Pi 只从包的 `pi` manifest 读取 skills、prompts 和 themes；对象条目则会在 manifest 没有列出时，从包的 `skills`、`prompts`、`themes` 文件夹加载它们。有这类文件夹的包，其字符串条目是只读的，因为 Skillshare 无法确认转换后这些资源保持原样。指向单个文件的来源也是只读的，因为 Pi 会直接加载它并忽略过滤规则。如果预览后文件已被修改，或 Pi 正持有设置锁，就不会写入任何内容。写入期间 Skillshare 会以与 Pi 相同的方式持有这个锁，一旦失去就不写入。每次应用前都会保存一份变更的 extension 列表及文件变更前后哈希的记录。成功应用的记录会保留，不会自动清理；应用失败时只移除该次新建的记录。这不是 `settings.json` 的副本，无法用来恢复整份设置文件。这个标签页会列出设置中的所有包，包括直接用 Pi 安装的，例如 [pi.dev](https://pi.dev/packages) 上的 `npm:` 包。Skillshare 只通过 `plugin` 安装和移除包：`plugin add` 接受本地目录、Git 来源或 [npm 包](#pidev-的-npm-包)，`plugin import --from pi` 则可接管用 Pi 安装的包。

Skillshare 读取包时不会运行它们，因此这个标签页显示的是设置选中了哪些文件（开关和选择说明），而不是 Pi 是否已加载它们；应用后请重新加载 Pi。设置指明但包中不存在的文件会标记为不存在。Skillshare 无法判断的选择会显示**无法判断**，并附上原因与修改方式，绝不猜测开或关。编辑需要该 target 自己的 Pi 是 0.99.2 及以上（用 Pi 本身验证过的最旧版本），且设置是严格的 JSON；更旧的版本为只读，标签页会显示检测到的版本。运行其他程序的 Pi 账号为只读，Skillshare 也不会运行它。列表为 `[]`（不加载任何文件）的条目是只读的，由 Skillshare 无法评估的模式（例如 `?` 对上 emoji）决定的 extension 也是只读的。来源为空的条目，或来源、规则中含有未配对的 UTF-16 代理项转义或无效 UTF-8 的条目，因为 Skillshare 无法像 Pi 一样准确读取，会保持原样并设为只读。Pi 只采用包的第一个全局条目，所以当 Skillshare 无法读取那个条目时，同一个包后面的条目也是只读的。

同步到 Pi 的项目在项目页面上也有这个标签页。它显示项目设置叠加在全局设置之上后，每个包选中的内容，并标明是继承自 `pi (global)` 还是项目覆盖。开关只会把规则保存到项目的 `.pi/settings.json`，做法与 `pi config` 相同：全局包会得到一个项目条目 `{"source": ..., "autoload": false, "extensions": [...]}`，只改变它指明的文件，全局条目保持不变。本地来源会写成相对于 `.pi` 的路径，npm 或 git 来源则按全局设置的写法。移除这类条目的最后一条项目规则时，只有不会让更早注册的 filters 生效才移除该条目；否则保留空的 winning override。只有明确的 JSON `false` 才表示 delta，`autoload: null` 不是 `false`。没有对应全局条目、且 `autoload: false` 的项目条目只会加载它用 `+` 指明的文件。文件及其 `.pi` 文件夹只会在应用时创建。全局设置和 Pi 的 `trust.json` 永远不会被写入，Skillshare 也不会替你信任项目：Pi 只有在信任项目时才会使用项目设置。含有凭据或查询字符串的全局来源不会被复制到项目中，所以该包在项目中是只读的；项目设置中有 Skillshare 无法读取的条目时，所有包都是只读的。应用时会持有 Pi 对项目文件的锁，并在写入前再次检查两个设置文件和包。Pi 自己的 `extensions` 文件夹中的 extension（包括 [extras](./extras.md) 链接到那里的文件）以只读方式列出，并说明在哪里修改；项目会列出自己的文件夹（Pi 只有在信任项目时才会读取）和全局文件夹。

OpenCode v1 将受管理的 entry 文件、v2 将 package 目录作为文件 URL 注册到 `opencode.json` 或已存在的 `opencode.jsonc` 中，
并保留注释和无关的条目。Version 1 使用 `plugin`；version 2 使用 `plugins`。`XDG_CONFIG_HOME`
和绝对路径的全局 `OPENCODE_CONFIG` 会被遵循；含糊或不受支持的覆盖会被拒绝。
Skillshare 向 OpenCode CLI 查询版本来选择 schema：优先用 [`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli) 指定的 CLI，否则用 PATH 上的 `opencode`，再否则用 OpenCode Desktop 内置的 CLI。
[`hooks`](./hooks.md) 在同一 `plugins` 数组中注册的 v2 目录包（`plugins/skillshare-NAME`）归 hooks 所有；`plugin list` 和 `plugin import` 不会显示它。

本地 OpenCode v1 source 需要构建好的 entry（`main`、字符串形式的 root export，或 `index.js`）。v2 使用目录加载器：需要 `name` 加字符串形式的 root 或 `./server` export，或根目录的 `server`/`index` 文件（`.ts`、`.tsx`、`.js`）。`--entry` 不会覆盖 v2 的目录加载；条件或回退形式的 server export 会被拒绝。`@opencode-ai/plugin` 和 `@opencode/plugin` 都能标识 OpenCode package。manifest 与依赖要求保持不变。Skillshare 不会运行构建脚本，也不会将依赖安装到 source 中。
注册成功并不代表模块已成功加载；请在重新加载后检查 OpenCode。

全局 npm 注册没有 managed cache 时显示 Unknown／只读，不代表尚未安装；Pi 可能使用 Skillshare 不探查的 legacy global npm/pnpm 路径。

Import 接受普通 Pi source，以及Pi 0.99.2 及以上来源与选项格式受支持的 filtered object。预览只显示保留的字段名称，不显示 opaque 值。导入不修改原生设置或已安装文件；原始条目保存在 Skillshare 私有状态，本机安装记录仅存 digest。sync/update 保留当前条目；卸载前保存最新选项，重新安装时先恢复 object，避免暂时按默认规则启用其他资源。同一次 Apply 批量恢复时，只接受此次操作自己写出的精确内容；其他设置变动仍会阻止后续恢复。这些 bindings 必须保留私有状态：记录丢失、被修改或属于其他 target 时拒绝恢复。Windows 的新注册目录以受保护的 owner/SYSTEM ACL 创建。现有目录与记录若允许当前用户及特权 SYSTEM/Administrators 之外的主体访问，或无法验证 ACL，便拒绝导入或恢复。不会修改现有 ACL；请保留记录，由所有者修复访问保护后再重试。不确定的来源或优先级、不支持的编码，以及 Pi 会规范化的本地引用仍为只读。普通 OpenCode 条目可导入，filtered OpenCode 条目仍拒绝。超过 Pi 10 秒过期阈值的空锁目录，只有 inode 与 mtime 未变动时才能回收；新锁、更新或被替换的锁、非空目录、文件与 symlink 一律保留。过期不代表持有者已终止，最后检查与移除不是原子 CAS。已导入的 Pi package 在全局模式下用 `pi update SOURCE` 更新，并保留其设置条目；project 中的则要在 Pi 里更新，因为 `pi update` 也会影响全局 package。已导入的 OpenCode v1 packages 会在其原生工具中更新。
OpenCode v2 的全局 package 导入可以使用其原生的更新命令；导入的本地目录由你在源位置更新，不运行依赖安装器；project 导入则必须原生更新，
因为 v2 的更新命令是全局的。
OpenCode 在还没加载 plugin 的文件夹中执行更新时，会回复 `Plugin is not configured`（[anomalyco/opencode#54654](https://github.com/anomalyco/opencode/issues/54654)），
因此 Skillshare 会每隔三秒重新执行更新，最多三次，之后才报告这个错误。OpenCode 配置里已经没有的 package 会被跳过。

```bash
skillshare plugin add ./cursor-plugin --target cursor --no-tui
skillshare plugin add ./agy-plugin --target agy --no-tui -p
skillshare plugin add ./pi-package --target pi --no-tui
skillshare plugin add ./opencode-package --target opencode --no-tui
skillshare plugin import npm:my-pi-package --from pi --name my-package --no-tui
```

## Refs 与显式 entries

**Add plugin** 在来源旁接受可选的 Git ref；检测不到 OpenCode entry 时，可在 OpenCode 那一行填写。留空即可使用正常的引导流程。
终端向导接受相同的 flags；自动化场景可以使用：

```bash
skillshare plugin discover obra/superpowers --source-ref v6.3.0 --json
skillshare plugin add owner/repo --source-ref v1.0.0 --target copilot --no-tui
skillshare plugin add ./package --entry dist/plugin.js --target opencode --no-tui
skillshare plugin add ./lantern --entry bin/lantern-app --target herdr-app --no-tui -g
skillshare plugin update review --source-ref v1.1.0 --target claude --dry-run --json
```

共享绑定记录 `source_ref`；解析出的 `commit` 保存在本机记录。安装使用的是已审阅的 commit；`check` 和 `update`
会重新解析配置的 ref，因此分支可以继续推进，而 commit 则保持锁定。没有配置 ref 时，`check` 会先询问远端默认分支指向哪个 commit，只有与已安装的 commit 不同时才下载来源。`--revision` 是一个预览
token，而不是 Git ref。`--entry` 是相对于每个候选 package root 的路径，且必须已存在；
它不会触发构建或 package manager 安装。

Copilot 和 Antigravity CLI 的安装使用已审阅的本地快照。Imports 没有可供重新安装的已审阅来源：
移除后，需要在原生客户端中安装，然后再次 sync。Grok 也需要在安装/重新安装前建立原生信任。
Skillshare 从不提供原生信任的批准 flags。

Muse Code 用 `muse plugins install` 安装经审核的快照，用 `muse plugins remove` 移除，移除时会保留 plugin 的数据文件夹。Muse 只读取一个 manifest，顺序为：Agent Plugins 根目录的 `plugin.json`、`.muse-plugin/plugin.json`、`.claude-plugin/plugin.json`，然后是 `.codex-plugin/plugin.json`。对于 Claude 或 Codex 套件，它会运行 skills、commands、hooks 和 MCP server，因此一个都没有的套件不会提供给 Muse。skills 和 commands 在 plugin 安装后即可使用。hooks、MCP server 和 agent 定义在你运行 `muse plugins approve` 之前保持关闭，Skillshare 从不运行该命令；套件的任何变更都会让已批准的项目回到待审核状态。Muse 会拒绝 MCP server 不是 stdio 或设置了 `env` 的 plugin；错误信息会指出可查看原因的 `muse plugins validate` 命令。Muse 的 plugin 名称为小写，因此名称不符的套件会被阻止。当 Muse 中已有同名、且从你自己的文件夹安装的 plugin 时，Skillshare 不会覆盖安装或移除它，会保持其不动。你在 Muse 中停用的 plugin，在更新后，或在 `manage` 或来源变更替换它之后，仍保持停用。Muse 的 plugins 仅限 global，因为 Muse 的 project 作用域仍会安装到你自己的 plugin store 中。

## 兼容性与边界

- Claude 需要其原生的 `.claude-plugin/plugin.json` package。
- Codex 接受 `.codex-plugin/plugin.json` 以及可识别的、便携的 root
  `plugin.json` packages。两者都有的 package，Codex 会从便携的 root `plugin.json` 安装，所以
  Skillshare 预期该 manifest 的版本，没有版本时预期 `1.0.0`。两者都没有、但有
  `.claude-plugin/plugin.json` 的 package 也会提供给 Codex：Codex 会自行读取该 manifest，
  只使用它支持的部分，例如 skills 和 MCP 服务器，所以 Claude 的 agent 不会提供给 Codex。
  没有这些部分的 package（例如只有 agent）不会提供给 Codex。
  Skillshare 不会转换或改写 package。和 Codex 一样，格式错误或无关的根目录 `plugin.json` 会被忽略。
  明确的 `.codex-plugin/plugin.json` 或可识别的 Agent Plugins 根目录 manifest，即使无效、
  不支持或是链接，也不会被 Claude manifest 取代。
- Sources 可能包含带有本地 plugin 条目的 marketplace。原生
  catalogs 会按 plugin 名称合并，并保留各 target 的包路径；外部
  条目会连同说明一起报告，提示直接添加其 repository 或原生安装后再导入。基于命令的 sources
  不会被自动批准。
- 完整的 source 快照会保留 plugin 脚本、资源和安全的相对
  symlinks（包括 `AGENTS.md → CLAUDE.md`）。绝对路径、逃逸路径、悬挂、
  循环以及引用 `.git` 的链接和特殊文件会被拒绝；sources 限制为 20,000 个文件和 100 MiB。 若市场超过上限，仅复制目录清单、选中的插件文件夹和链接所需的文件。单个包和所有选中项的总和都必须符合上限。
- 原生安装并不能证明运行时已激活。请重启/重新加载
  该 Agent，并在该 Agent 中完成认证或 hook trust。
- Codex 会从 `PATH` 运行 `codex`。不在 `PATH` 上时，Skillshare 会依次尝试 Homebrew 的
  `/opt/homebrew/bin` 和 `/usr/local/bin`，再尝试 Codex 桌面 app 内置的 CLI
  （macOS 的 `ChatGPT.app` 或 `Codex.app`、Windows 的 `%LOCALAPPDATA%\OpenAI\Codex\bin`）。Codex 装在其他位置的机器，
  请设置 [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)。自己设置了 `cli` 的账号不会进行搜索。
- Codex 原生 project 安装不由此适配器提供。同步选择
  对全局 Codex 安装仍然有效。
- Codex 没有 update 命令，因此更新会用刷新后的快照再次 add 该 plugin。
  add 总会启用它，所以在 Codex 中被停用的 plugin 会被跳过。导入的 Codex
  plugin 会用 `codex plugin marketplace upgrade NAME` 更新，这会重新安装 Codex
  从该 marketplace 安装的所有 plugin，Codex 启动时也会这样做。
- 更新会报告失败的 target 及其原因，同时继续处理正常的 target；有意跳过的目标仍待后续 sync 处理。预演会输出完整计划，失败时以非零状态退出；隔离的失败在 JSON 中包含 `failed: true`。
- 更新已导入的 Claude plugin 时，Skillshare 会先刷新 marketplace。如果已安装的版本没有变化，结果为 `unchanged`。
- 已导入的 plugins 保留其原始的 marketplace 身份。`check` 无法为没有 source 的
  已导入 plugin 推断发布可用性，但 Pi 的 npm 包会向 npm 检查。若已导入的 Claude 或 Codex plugin 的原生
  marketplace 已经不在，sync 和 update 会跳过该 target 并说明原因。新机器即使有同名 marketplace，仍需要明确在本机导入，除非 binding 声明了 [native ID](#native-ids)。请在 Agent
  中恢复该 marketplace，或移除该 target 后从 source 重新添加 plugin；Skillshare
  不会自行把已导入的 plugin 改到其他 source。
- Skillshare 为每个受管理的 Claude/Codex plugin 注册一个 marketplace，命名为
  `skillshare-<plugin>-<hash>`（较早的安装保留 `skillshare-<hash>`）。移除或排除该
  plugin 时，即使 plugin 已经不在，也会一并移除这个 marketplace；清理失败会在下次
  sync 重试。若 marketplace 不见了，update 会重新注册。位于其他路径的同名注册与已导入
  plugin 的 marketplace 不会被动到；快照与原生缓存会保留。
- 这些注册指向本机的 Skillshare 状态目录，user 与 project 设置都一样。通过 Git 或
  dotfile 管理工具共享 Agent 设置，会把其他机器上不存在的路径带过去；请在每台机器上
  从 source 添加 plugin。
- Claude 也会把 skills 目录里带有 plugin manifest 的 skill 文件夹读成名为
  `<name>@skills-dir` 的 plugin，而且同名的 plugin 只加载一个。添加同名的 Claude plugin
  时，预览会说明这一点：Claude 会加载该 plugin 并跳过那个 skill 文件夹，直到其中一个改名或移除。

原生生命周期已在 Claude Code `2.1.276`、Codex CLI
`0.154.0`、Pi `0.85.1` 和 Copilot CLI `1.0.86` 上验证。Antigravity CLI
`1.2.6` 通过隔离的原生 install/list/remove 操作进行了检查。OpenCode `1.18.31` 用于验证
版本感知的注册；v2 schema 由 fixture 测试覆盖。Cursor、Antigravity 和 Herdr app 的
文件系统生命周期在隔离目录中进行了测试，但不代表已验证 GUI 运行时激活。已安装的命令
capabilities 和清单 schemas 会在运行时检查；不受支持的操作会被阻止并给出说明。

## 官方格式参考

- [Cursor local plugins](https://prod.cursor.com/docs/plugins)
- [Antigravity desktop plugins](https://www.antigravity.google/docs/plugins)
- [Antigravity standalone CLI plugins](https://www.antigravity.google/docs/cli/plugins)
- [Pi packages](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/packages.md)
- [OpenCode v1 plugins](https://opencode.ai/docs/plugins/)
- [OpenCode v2 plugins](https://opencode.ai/v2/docs/plugins)

## 清理 plugin 旧副本 {#prune-copies}

Skillshare 会为它安装的每个 plugin 在 `<StateDir>/plugins/<config-path-hash>/` 保存一份副本，Agent 就从那里加载 plugin。更新或移除 plugin 后，旧副本可能会留下来。不指定 target 的 `plugin prune` 会把没有任何地方使用的副本移到[回收站](./trash.md)：

```bash
skillshare plugin prune --dry-run -g   # 列出将被移走的副本
skillshare plugin prune -g             # 移到回收站
```

在仪表板中，打开**设置 → 存储空间**，点击**检查**。

以下情况的副本会保留，并显示原因：

- 此配置的 plugin 状态仍指向它；
- Claude Code、Codex、Pi、OpenCode 或 OMP 的设置提到它，包括主目录中它们的任何配置文件夹、已配置的[账号](#accounts)，以及项目：project 模式是当前项目，global 模式是 [`projects`](../targets/configuration.md#projects) 列出的项目、Pi 的 `trust.json` 列出的项目，以及你在 dashboard 改过 Pi 扩展的项目；
- Copilot、Grok、Muse 或 Antigravity CLI 将该 plugin 列为已安装；
- 上述任一文件无法读取，或任一工具没有响应；
- 它的更新没有完成，或文件被改过。

OMP 自己也会记录旧副本。[`plugin prune --target omp`](#omp-prune) 会移除在那里已没人使用的记录，连同副本一起移除；它需要 `omp` CLI。

只会检查此配置自己的副本。在 global 模式下，其他项目，或文件夹当前不在的项目不会被检查；该项目需要时恢复副本即可。

在终端中，prune 会列出副本并先询问；使用 `--no-tui` 或 `--json` 时不询问直接移动。副本会在回收站至少保留 7 天，之后下一次在终端运行的 `sync` 会删除它们并释放空间；从 dashboard 或用 `--json` 同步则不会。要立即释放空间，运行 [`trash empty`](./trash.md)。[`trash restore`](./trash.md#restore) 会把副本放回原位。Skillshare 不会自动运行 prune。

## 共享声明与本机安装 {#host-state}

`plugins.version: 2` 在全局／项目配置中保存 source、ref、plugin、entry、各目标的来源与 `sync` 选择，或 `imported: true`。目标来源会明确记录，因此修改软件包默认值不会切换其他目标的发行内容。

```yaml
plugins:
  version: 2
  packages:
    router:
      source: https://github.com/acme/router.git
      plugin: router
      bindings:
        pi: {source: https://github.com/acme/router.git, plugin: router}
        omp: {imported: true}
```

原生 ID、已检查的 commit/digest/version、Pi 注册引用、待处理操作与[自己的选择](#machine-local)保存在 `<StateDir>/plugins/<config-path-hash>/state.json`（本机格式 version 1）。StateDir 必须保留在各机器本地。状态以配置文件的**绝对路径**区分：移动或重命名项目／配置文件会建立新的状态空间，不会自动跟踪或清理原有安装。请先通过原配置位置移除安装，或在新位置明确管理／导入。

sync、普通 update、验证、失败与重试不会改写共享声明。`update --source-ref` 仅在 ref 改变时更新声明。读取会在本地操作锁下保存旧格式证据，不修改共享 YAML。锁被其他操作持有时，会将保存延后至该操作或下次读取。add、import、选择与 remove 会保存必要的声明变更并检查外部修改；这不会合并同时发生的 Syncthing 编辑。

来源检查与 commit 固定是**各机器独立**的。分支 ref 在该机器安装或更新时解析，因此非交互 sync 可能安装比另一台机器检查时更新的 commit。ref 变更也会在本地解析。若所有机器必须使用相同版本，请将 `source_ref` 设为 commit SHA。本地来源路径也必须在各机器存在。

native-only 目标显示“此机器需要导入”，sync 会跳过。请先在原生客户端安装，再执行 `plugin import LOCAL-ID --from TARGET --name NAME`，或声明 [native ID](#native-ids) 让 sync 安装。导入已有来源声明只记录本机安装，不改变其他机器的来源或安装。重新导入已验证来源的同一 ID 也会保留来源。明确的 Pi `add npm:PACKAGE` 会共享安装方式，并由 Pi 执行安装脚本；npm import 则建立 native-only 声明。

导入不会获取远程来源。手动编写的远程来源配置若缺少 `plugin:`，请在导入前将 `plugin:` 设为原生软件包名称，以便离线验证其身份。`plugin add` 创建的配置已经记录该名称。本地目录来源可以在本机发现。

旧格式读取与 sync 不改写 YAML，下次声明编辑才写入 version 2。**首次 v2 编辑前，请升级所有写入端，并在共享 YAML 仍为旧格式时，于每台机器执行 `skillshare plugin list`。** 即使原生客户端暂时不可用，也能保存迁移线索。采用旧 ID 需要原生环境清单；来源安装还需本机拥有的 snapshot 证据。不会执行其他主机的待处理操作。未验证线索与移除证据会保留到所有权确认及清理完成。旧 npm 无法区分 add/import，若需要共享安装方式，请明确重新 add。

账户变更时，请先处理原本的原生环境，再进行清理。认证、原生配置与信任仍留在各工具中。

重复导入不会改写共享意图。清理失败会保留可重试的本机记录，供下次 sync 使用。旧版可执行文件无法写入 v2，因为它们不认识版本化的声明字段。

共享的来源管理目标更换来源后，`plugin sync NAME`（或 `plugin update NAME`）会一起检查旧安装清理和替换。对于 OMP，只有同一计划验证旧安装拥有该确切运行时链接后，才会将链接视为即将释放。先完成清理再安装替换版本；对于 OMP，会先下载并检查新来源，无法读取时旧安装保持原样。保留共享缓存和插件设置。其他安装的链接、真实目录和所有权冲突仍会阻止替换。清理或安装失败时，请重新运行 sync，重试剩余的本机操作。

### 跨机器共享的 native ID {#native-ids}

从 Agent 自己的 marketplace 安装的 Claude 或 Codex plugin，在每台机器上都有相同的
ID，例如 `name@claude-plugins-official`。binding 可以声明这个 ID 来代替来源，
这样新机器就会以原生方式安装：

```yaml
plugins:
  version: 2
  packages:
    review:
      bindings:
        claude:
          native: review@claude-plugins-official
          marketplace: anthropics/claude-plugins-official
```

`native` 是 Agent 的 plugin ID，格式为 `NAME@MARKETPLACE`。`marketplace` 可省略：
可以是 GitHub `owner/repo` 或 Git URL，当本机还没有该 marketplace 时，sync 会从这里添加。
省略时，缺少该 marketplace 的机器会被阻止，并显示点名该 marketplace 的消息。`native` binding
没有来源字段。Claude binding 同时适用于 global 与 project 配置；Codex 没有项目级安装，
所以 Codex binding 仅限 global。

Skillshare 不会审核从 Agent 的 marketplace 安装的 plugin。因此 sync 只会在获得批准时才安装
声明的 native ID：终端向导与 dashboard 的 Plugins 页面会在你应用它们展示的计划时视为批准；
`--no-tui`、`--json` 与 `sync --all --plugins` 会跳过并附上说明，直到你运行
`skillshare plugin sync --accept-native`。已经安装了该 plugin 的机器只会记录，不会执行任何操作。

要写入这项声明，请先在 Agent 中安装 plugin，再用 `--share` 导入：

```bash
skillshare plugin import review@claude-plugins-official --from claude --name review --share --no-tui
```

导入会从 Agent 自己的列表读取 marketplace 的添加来源，并把 binding 的来源
替换为 `native` 与 `marketplace`。从本地文件夹添加或固定到某个 ref 的 marketplace 会被拒绝，
因为其他机器无法用同样的方式添加。从旧来源安装了该 plugin 的机器，会在下一次获得批准的 sync
切换为原生安装：先移除来源安装，再安装 native ID。在此之前仍保留来源安装。以同一 package 名称导入了不同 ID 的机器也会以同样方式切换，计划会在安装 native ID 之前列出移除该本机安装的步骤。需要先添加 marketplace 时，计划会写明添加所用的来源。
dashboard 的导入对话框以复选框提供同样的选择。

共享来源配置更改时，本机导入仍会保留。若要在本机切换到共享来源安装，请运行：

```bash
skillshare plugin unimport NAME --target TARGET --no-tui
skillshare plugin sync NAME --no-tui
```

`unimport` 要求明确指定一个或多个 `--target`，且各目标必须已有本机导入记录和共享来源配置。它通过目标的卸载适配器移除本机导入的安装，然后清除本机记录。共享声明和其他机器的安装保持不变。下一次 sync 会从共享来源安装。

卸载也会移除原生客户端中与该安装相关的配置或登录信息。

旧版 Skillshare OpenCode v2 适配器留下的扁平文件注册，在 add/import/sync/update 时会被拒绝。请移除旧的受管理 binding，再重新添加其目录包。移除操作仍然可用，且不会改动无关的原生注册。预览之后运行时版本发生变化，需要重新预览。
