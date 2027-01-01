---
sidebar_position: 4
---

# hooks

管理具名 hooks，将各 Agent 的原生定义同步到配置文件。Dashboard 的 **Hooks** 提供新增、编辑、导入、启用／停用、预览与同步。它会把找到的每个 hook（无论是否受管理）画成连线：从触发它的时间点出发，经过写入它的程序或 Skillshare 的 hook，接到运行它的 Agent：

- 实线表示现在就会运行，虚线表示要等同步，末端打叉的线表示它运行的脚本文件不在这台电脑上。
- 选择某个程序或 hook，可查看它在哪里运行、阅读它的命令和脚本，或编辑、移除它。选择某个时间点或 Agent，则只看它的 hook。
- **播放一段对话** 会逐一走过各个时间点，显示每个时间点运行哪些 hook。
- **谁在写入 hook** 列出会自行写入 hook 的程序，以及 Skillshare 首次发现各个 hook 的时间。在这里或在程序的面板中，可以把它从页面上隐藏，或[屏蔽它](#blocked)。

运行次数统计最近 7 天，数据来自 Claude 自己的会话记录（只有这些记录包含 hook 的运行情况），而且仅限部分时间点。窗口较窄时改为按时间点列出 hooks。Hooks 在“目标”、“项目”、“同步”及“设置 → 备份”也有对应入口。**Hooks** 页面只有在浏览器通过 `localhost`、IP 地址或 trusted origin 打开 dashboard 时才能工作，参见 [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy)。

**添加 hook** 从示例或空白表单开始，询问它何时运行、运行什么、在哪些 Agent 中运行，并预览对话过程和同步将写入的文本。**让 AI 帮你写** 会给你一段可粘贴到任意 AI 的提示词，再把它的回答读入表单；在你保存并同步之前，什么都不会运行。**粘贴现有设置** 用于读入从别处复制来的 hook，设置或代码都可以。

**完整编辑器** 包含所有字段。在右侧勾选目标，左侧就显示该目标要执行的内容；勾选多个目标时，每个目标各有一个分页。命令型目标还是空的、而另一个已勾选目标已有命令时，可以复制过来。如果 `matcher` 筛选条件无法沿用到接收目标，对话框会列出受影响的事件，并提供不带这些条件的复制选项。Claude Code 的 `Interrupt` 按中断来源（`user`、`session` 或 `system`）筛选，而不是按工具名称。Codex 的 `Interrupt` 不使用筛选条件。

从 hook 每行的菜单可查看各目标的原生配置或代码，包括脚本文件与目标路径。此只读预览仅显示该 hook 的内容，共享文件会保留其他配置。停用的 hook 仍可查看，但不会发布。

## 命令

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

没有子命令时列出 entries。`add`／`edit` 从 `--file` 读取 Entry JSON 或 YAML；导入不指定名称时列出候选项（每个 Agent event 或文件各一项），指定名称才保存。保存导入即原地接管读到的注册：下次同步直接 adopt，无需 `--replace`；未导入的 event 保持不受管理。直接从目标的原生目录导入（不带 `--file`）时，扁平代码文件（Pi、Oh My Pi、Amp、OpenCode）和 Copilot hook 文件会在同步时写入 `skillshare-NAME`，并在备份后移除导入的原始文件（同名的现有 `skillshare-NAME` 则原地接管，但输出为目录包的 OpenCode v2 除外）；可通过 `hooks restore` 恢复被移除的原始文件，`--file` 导入则只读取指定文件，不会移除。导入只读取配置或代码，不执行。`hooks list` 也会列出 Agent 会加载、但导入不会读取的来源：Codex `config.toml` 里的 inline `[hooks]`、OMP 的 `hooks/pre` 与 `hooks/post`、Droid 旧版的 `hooks/hooks.json`、项目里 Claude 的 `settings.local.json`、Muse 的 `managed_hooks_path` 指向的 managed 文件、`worker.ts` 或 `src/worker.ts`（`.tsx` 也算）中带 hook 的 Pi Roam 插件文件夹，以及 Git config 的 hook。这些来源显示为 `left as is` 而不是 `not managed`，在 `--json` 中带有 `"importable": false`，Dashboard 也只列出、不提供「查看」按钮。新增、编辑、导入、启用、停用与移除默认只保存来源，加上 `--sync` 才同步。同步与恢复会重新预览。Dashboard 中位于 **谁在写入 hook** 下的「目标里的 hook」对话框（有可列出的 hook 或忽略规则时才会出现）打开时不会预先勾选任何 hook，要导入的自己勾选；它也能直接修改或移除 Agent 配置文件里还没导入的 hook（hook 是配置的 Agent 都可以：存在同一个配置文件的 event（Claude、Codex、Gemini、Cursor、Qwen、Muse，以及 Droid 的 `hooks.json`）、Antigravity 的具名区块，或 Copilot 的 hook 文件，移除时会删除该文件；代码形式的 hook（Pi、Oh My Pi、Amp、OpenCode）要先导入；Pi Roam 插件文件夹只会显示）。写入前会显示文件差异并备份，该 hook 保持不受管理。

| Option | Meaning |
|---|---|
| `--file PATH` | Entry JSON/YAML；导入时为原生配置或代码。配合 `external` 或 `blocked`：hook 文件或文件夹的名称，而不是路径 |
| `--command PATTERN` | 配合 `external` 或 `blocked`：hook 的命令。参见[下文](#external) |
| `--from AGENT` | `codex-2` 等账号 target 也可使用。  原生 Agent 格式或要读取的 Agent |
| `--sync` | 保存并同步 |
| `--keep-files` | 配合 `remove` 使用：停止管理该 hook，并让它的原生条目保持原样。不能与 `--sync` 同时使用。参见[下文](#stop-managing-a-hook) |
| `--replace` | 明确替换已有来源 entry 或该 entry 冲突的原生输出。`hooks sync` 可同时指定多个名称一并接管 |
| `--trust` | 仅用于 `hooks sync`：同时为 Skillshare 管理的 hooks 记录 Codex 信任。见 [Codex 信任](#codex-trust) |
| `--yes`, `-y` | 与 `--trust` 一起使用：跳过询问并信任列出的 hooks。见 [Codex 信任](#codex-trust) |
| `--dry-run, -n` | 仅预览，不保存或写入 |
| `--json` | 结构化输出 |
| `--revision ID` | 要求匹配指定预览 revision |
| `--global, -g` | 使用 global 配置 |
| `--project, -p` | 使用 project 配置 |

`hooks list --json` 显示备份 ID 和完整目标路径。共享 settings／hooks 文件的每个 `plan.changes` 条目会在 `commands` 中按事件列出该变更写入的命令（若 entry 离开该文件，则是它移除的命令），因此在该文件中看到的命令可以追溯到所属 entry。配置变化后，旧预览失效；保存或同步前需要重新预览。无效的 entry 不会让列表失败：`source.problems` 会列出它和错误信息（Antigravity 的 hooks group 还会附上含改写后事件的 `fix`），在所有问题修正或移除之前不会提供 `plan`。

## 停止管理某个 hook {#stop-managing-a-hook}

```bash
skillshare hooks remove check --keep-files
```

这会从来源移除 `check`，并忘记 Skillshare 为它写入的原生注册和文件。Agent 文件不会变动。之后这些条目就归你所有：同步不会再移除或更新它们，`hooks import` 也会再次列出它们（Pi Roam 插件文件夹除外）。`--keep-files` 不能与 `--sync` 同时使用。Dashboard 的移除对话框在 Hooks 页面和项目的 **Hooks** 标签页都提供 **停止管理**。**仅从来源移除** 则不同：下次同步时，会从 Agent 文件删掉该 hook 的条目。

只会影响你移除它的那个范围。停止管理 global hook 时，项目中同名的 hook 仍受管理，反之亦然。若要重新管理这些条目，请导入它们。

## 其他工具安装的 hook {#external}

有些工具会把自己的 hook 写入 Agent 的文件，并在每次升级时重写。把它们列在 `hooks.external` 中，Skillshare 就不再提议管理它们：

```yaml
hooks:
  external:
    - command: '*/moshi-hook *'   # hooks in a settings file, matched by command
    - file: moshi-hooks*          # hook files or folders, matched by name
```

也可以在命令行添加和移除规则。请给模式加上引号，让 shell 原样传递 `*`：

```bash
skillshare hooks external add --command '*/moshi-hook *'   # 列出它会忽略的 hook，然后添加
skillshare hooks external                                  # 列出每条规则及其忽略的 hook
skillshare hooks external remove --command '*/moshi-hook *'
```

`add` 和 `remove` 支持用 `--dry-run` 预览，也支持 `--json`。即使规则在这台机器上没有匹配任何 hook，`add` 也会写入，因为该工具可能装在别处；列表中已有的规则不会重复添加。`remove` 会拒绝列表中不存在的规则。`-p` 写入 project 的配置。

`*` 匹配任意一段字符，包括 `/` 和空格。`command` 规则匹配设置文件里的 hook，条件是该 hook 的每个 handler 运行的命令都与规则匹配；同时带有 prompt 或 HTTP handler 的 hook 仍不受管理。对 Copilot，`bash` 和 `powershell` 必须都匹配；hook 文件是整份导入的，所以只有文件里每个 hook 都匹配时才算。`file` 规则匹配的是代码文件（Pi、Oh My Pi、Amp、OpenCode）、OpenCode v2 软件包文件夹、Pi Roam 插件文件夹或 Copilot hook 文件的名称，而不是路径。`moshi-hooks*.ts` 只匹配 `.ts` 文件；`moshi-hooks*` 还会匹配 `moshi-hooks-tui` 这样的文件夹。

匹配的 hook 在 `hooks list` 中显示为 `external`，不带 `!`。`--json` 把它们列在 `external` 而不是 `unmanaged` 下，设置文件的条目还会在 `commands` 中列出每个 event 里规则匹配到的命令。Dashboard 的 Hooks 页面不会画出它们。`hooks import` 不会提供它们。若仍要导入这样的文件，请指定名称：`hooks import moshi-hooks --from omp`。对于设置文件，请指定该 event 的候选项，例如 `claude-stop`。仅当该 event 中不受管理的 hook 全都符合规则时才有效；否则该名称指的是你自己的 hook 的候选项，不包含该工具的 hook。规则只分类 Skillshare 没有管理的 hook；已受管理的 hook 仍受管理。

该列表存放在配置中，因此对使用该配置的每台机器都生效。project 配置可以有自己的列表。global 列表也适用于 `hooks.projects` 的根目录。

在 Dashboard 的 **目标里的 hook** 对话框里，hook 上的 **忽略这个 hook**（隐藏图标按钮）会打开一个对话框，列出这个 hook 的 Agent、文件和命令，并建议一条规则：工具的文件名，或不限文件夹、不限参数的程序名。一个 event 有多条命令时，可以选择要忽略哪一条。添加前会列出规则会忽略的每个 hook，添加后立即保存到配置。在 Hooks 页面上，**在本页隐藏** 会为整个程序添加同一类规则。**忽略的 hook** 列出每条规则及其忽略的 hook；删除规则前会先确认。

## 屏蔽某个工具的 hook {#blocked}

有些工具每次启动或更新时都会把自己的 hook 加回来。`hooks.blocked` 中的规则会让每次同步再把它们移除：

```yaml
hooks:
  blocked:
    - command: '*/pane-status.sh *'   # hooks in a settings file, matched by command
    - file: pane-status*              # hook files or folders, matched by name
```

```bash
skillshare hooks blocked add --command '*/pane-status.sh *'   # 列出将被移除的内容，然后添加规则
skillshare hooks sync --dry-run                               # 完整预览
skillshare hooks sync                                         # 移除它们，并备份每个文件
skillshare hooks blocked                                      # 列出每条规则及其当前匹配的 hook
skillshare hooks blocked remove --command '*/pane-status.sh *'
```

规则的匹配方式与 [`hooks.external`](#external) 相同，`add` 和 `remove` 也支持同样的 `--dry-run`、`--json`、`-g` 和 `-p`。添加规则只修改配置；下一次同步才移除 hook。任何 Skillshare 配置管理的 hook 都不会被规则移除。同时匹配两个列表的 hook 会被移除。

在运行多个命令的组中，只有匹配的命令会被移除。同步不会通过链接写入、不会删除文件夹，也不会编辑它只读取的文件，例如写在 Codex 的 `config.toml` 中的 hook。位于这些位置的匹配 hook 会保留：`hooks blocked` 会列出它并说明原因，同步预览则将它显示为 `inactive`。

删除规则不会把 hook 带回来。请用 `hooks restore` 从备份恢复文件，或让该工具重新写入。

v0.38.10 及更早版本不认识 `hooks.blocked`。它们会报告 hooks 配置无效，因此添加规则前，请先在共用该配置的每台机器上更新 Skillshare。

在 Dashboard 中，程序面板里的 **屏蔽**，或 **谁在写入 hook** 下该程序旁的 **已屏蔽**，会先显示将变更的文件，然后保存规则并移除 hook。**取消屏蔽**，或该处的 **允许**，会删除该规则。如果只想移除 hook 而不添加规则，请使用 **移除**：它会备份每个文件，**撤销** 会打开该备份。

## 来源字段

声明放在当前 Skillshare 配置的 `hooks.entries`。名称标识一个 entry；`bindings` 指定接收 Agent 和原生定义。空 bindings 保留来源但不发布。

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

传给 `hooks add check --file check.yaml` 的文件只包含 Entry 的 `description`、`enabled`、`bindings`，不包含 `hooks.entries` 外层。

Skillshare 以缩进的 block 格式写入 `hooks` 区段；每次保存也会把之前被挤成一行的 entry 展开。Hooks 页的 **编辑 config.yaml** 按钮会打开“设置 → 文件”并定位到 `hooks:` 区段；点击 `hooks` 下的字段，右侧面板会显示说明。**美化** 会展开嵌套的单行区段，`targets: [claude, codex]` 这类短列表则保持一行。

| Option | Meaning |
|---|---|
| `description` | 可选描述 |
| `enabled` | 默认 true；false 保留来源，下次同步移除未被修改的自有输出 |
| `bindings` | Agent ID 到原生 binding 的映射 |
| `bindings.AGENT.events` | command／配置型 Agent 的原生 event map |
| `bindings.AGENT.code` | Pi、Pi Roam、OMP、Amp、OpenCode 的原生 extension/plugin 代码 |
| `bindings.AGENT.codeFile` | 代替 `code`：相对于 config 所在文件夹的路径，文件内容作为 `code` 使用，每次读取 config 时重新读取；路径必须位于该文件夹内 |
| `bindings.AGENT.files` | 可选 UTF-8 脚本文件，以相对文件名为 key；值为文件内容，或按 `codeFile` 相同规则读取的 `{from: path}` |

Agent ID 为 `claude`、`codex`、`gemini`、`copilot`、`cursor`、`droid`、`qwen`、`antigravity`、`muse`、`pi`、`pi-roam`、`omp`、`amp`、`opencode`、`git`；`factory` 是 `droid` 的别名，`antigravity-cli` 和 `agy` 是 `antigravity` 的别名。event、matcher、handler type、command、timeout 单位和 payload 均保留原生格式，不自动跨 Agent 转换。event 名称会对照各 command Agent 文档列出的事件检查：未知名称（例如拼错的 `Stopp`）在预览和 plan 的 `warnings` 中显示警告，但不阻止同步，因为 Agent 会陆续新增事件。Pi、Pi Roam、OMP、Amp、OpenCode 的代码不检查。Pi、Pi Roam、OMP、Amp、OpenCode 的代码及 imports 须匹配已安装版本，发布为独立的 `skillshare-NAME.ts` 文件（OpenCode v1）、OpenCode v2 目录包或 [Pi Roam 插件文件夹](#pi-roam)，不生成共享执行引擎。

较长的代码和脚本可以用 `codeFile` 或 `files` 的 `{from: path}` 从独立文件读取。路径以持有该 entry 的 config 所在文件夹为准（项目是 `.skillshare/`，global 的 `hooks.projects` 则是 global config 文件夹）；`hooks add|edit --file` 也以选定的 config 为准，而不是 entry 文件所在位置。路径必须位于该文件夹内，不能经过 symlink；文件缺失会使该 entry 无效：`hooks list` 和 dashboard 仍会列出它，但在修正或移除之前，hooks 写入和 `sync --all` 都会停止，与其他无效 entry 相同。每次读取 config 都会重新读取文件，预览后内容有变化就会拒绝应用。

保存 entry 会保留引用；在 dashboard 编辑代码或脚本则改为 inline 保存。JSON（`hooks list --json`、Web API）同时包含 `code`／`files` 的内容及 `codeFile`／`filesFrom` 引用；一起传回时，内容必须与文件当前内容一致。Entry JSON 的 `files` 值也接受 `{"from": path}`。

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

### 随 hook 保存的脚本 {#files}

命令型 Agent 的 `files` 会写入它的 `hooks/skillshare/<entry>/` 文件夹。在命令中需要填该文件夹的地方写 `{files}`，同步会为每个 Agent、每台机器填入实际值：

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

在项目中，这个路径绝不会写出你机器上的位置：它以 Agent 自己的项目变量（例如 `$CLAUDE_PROJECT_DIR`）开头，Codex 则从仓库根目录算起，其余从项目文件夹算起。你提交的文件在每台机器上都能用。只有带 `files` 的 binding 才会替换 `{files}`；直接写出该文件夹的命令照常可用。Git 请参见 [Git hooks](#git-hooks)。

v0.38.10 及更早版本只为 Git 替换 `{files}`。共用同一配置但运行不同版本的机器会轮流改写这样的命令，因此请先全部更新。

### Pi Roam code binding {#pi-roam}

Pi Roam（1.12 或更高版本）从插件运行 hook：插件是一个文件夹，包含 `plugin.json` 和添加 harness extension 的 `worker.ts`。将 `worker.ts` 作为 `bindings.pi-roam.code` 提供，Skillshare 就会写入整个文件夹 `~/.config/pi/plugins/skillshare-NAME/`（在 Linux 上若设置了 `$XDG_CONFIG_HOME`，则为 `$XDG_CONFIG_HOME/pi/plugins/`）：

| 文件 | 内容 |
|---|---|
| `worker.ts` | 你的代码，原样写入 |
| `plugin.json` | 插件的 name、title 和 description |
| `plugin.ts` | 导出 `hookPlugin`（插件自身的名称），供 `worker.ts` 导入 |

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

请像上例那样从 `hookPlugin` 取得 id：如果插件的 id 已被其他插件使用，Pi Roam 会跳过该插件。其他 hook 请参见它的 [harness 指南](https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md)。

运行中的 Pi Roam 会保留已加载的插件。同步后，请在 Pi Roam 中按 **Apply** 或运行 `pi-roam apply`；Skillshare 不会重启它，也不会检查代码能否编译。Pi Roam 为整台机器加载这些插件，没有按项目区分的插件，因此该 binding 在项目模式、`hooks.projects` 下和账号上会被拒绝。

共用此配置的每台机器都需要支持 `pi-roam` 的 Skillshare 版本：旧版本会报告不支持的 Agent，并且不同步任何 hook。要找回已移除的 hook，请重新添加；每份备份只还原该文件夹中的一个文件，而不是整个插件。

Skillshare 只写入 hook 的 `worker.ts`。还带有页面、存储数据或审批提示的插件是完整插件：请用 [`plugin add`](./plugin.md#pi-roam) 安装。你自己创建的插件文件夹，如果其 worker 文件添加了 hook，会出现在 `hooks list` 中，并且永远不会被导入或移除。

### Oh My Pi code binding {#omp}

请使用 `bindings.omp.code`，并配合你已安装 OMP 版本的 extension API。Skillshare 会原样复制源码；它不会转换 shell event，也不会执行该 extension 来验证它。OMP 没有项目信任提示，因此同步到项目中的 extension 可能会在下一次 OMP 启动时执行。

OMP 的 `hooks/pre` 和 `hooks/post` factory 仍是额外的、不受管理的来源。它们会被列出，但不会导入到 `extensions` 中，否则可能导致同一个 factory 被加载两次。直接从目标目录（不带 `--file`）导入现有的独立 extension 会接管该文件：下次同步写入 `skillshare-NAME.ts` 并在备份后删除原始文件（同名的 `skillshare-NAME.ts` 则原地接管），可通过 `hooks restore` 恢复原始文件；使用 `--file` 导入则不会删除原文件。

Pi 和 OMP 都遵循 `PI_CODING_AGENT_DIR`。如果 binding 解析到同一个输出文件，Skillshare 会在写入前阻止该 plan。同时管理两者时，请使用各自独立的显式账号目录。

command binding 的脚本位于 Agent 配置目录的 `hooks/skillshare/NAME/`；command 保留你提供的原生 macro 或明确路径。请在预览中确认完整路径。 global binding 也可以使用在 `targets` 下声明的账号 target 名称。

## 原生目标路径 {#native-destinations}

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
| [Antigravity](https://antigravity.google/docs/hooks) | `~/.gemini/config/hooks.json` | `.agents/hooks.json` | 具名 hook block，每个 hook 一个 |
| [Muse Code](https://meta-models.github.io/muse-code-sdk/1.4/guides/extend/hooks/) | `$XDG_CONFIG_HOME/muse/settings.json`（默认 `~/.config/muse/…`） | `.muse/hooks.json` | `hooks` event map，带 matcher group |
| [Pi](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/extensions.md) | `~/.pi/agent/extensions/skillshare-NAME.ts` | `.pi/extensions/skillshare-NAME.ts` | Native extension code |
| [Pi Roam](https://github.com/earendil-works/pi/blob/main/apps/roam/docs/harness.md) | `~/.config/pi/plugins/skillshare-NAME/`（Linux：设置了 `$XDG_CONFIG_HOME` 时为 `$XDG_CONFIG_HOME/pi/plugins/…`） | 无 | 带 `worker.ts` 的插件文件夹（见上文） |
| [Oh My Pi](https://github.com/can1357/oh-my-pi/blob/v18.6.1/docs/extensions.md) | `~/.omp/agent/extensions/skillshare-NAME.ts` | `.omp/extensions/skillshare-NAME.ts` | Native OMP extension code |
| [Amp](https://ampcode.com/docs/plugin-api) | `~/.config/amp/plugins/skillshare-NAME.ts` | `.amp/plugins/skillshare-NAME.ts` | Native plugin code |
| [OpenCode](https://opencode.ai/docs/plugins/) | `~/.config/opencode/plugins/skillshare-NAME[.ts]` | `.opencode/plugins/skillshare-NAME[.ts]` | v1 file; v2 directory package (see below) |

global scope 使用原生配置目录的环境变量 override，但指向账号 `config_dir` 时除外；项目同步将原生 hook 文件写入项目目录。确认 `--trust` 后，信任会另行写入各个已验证的 Codex 账号目录。Codex inline TOML 等其他来源仍独立存在。Antigravity 及其 CLI（`agy`）读取同一份 `hooks.json`；每个 hook 是一个以其名称命名的 block，导入时保留原名。只有 `PreToolUse` 和 `PostToolUse` 使用 matcher group（`matcher` 加上 `hooks` 列表），其他事件直接列出 handler。其他事件下若有 `hooks` group，Antigravity 会忽略整个文件，因此这样的 entry 会被视为错误。`hooks list` 和 dashboard 仍会列出它并标注需要修正，附上改为直接列出 handler 的写法；dashboard 会在你确认后应用这个修正。在修正或移除这个 entry 之前，所有 hooks 写入和 `sync --all` 都会停止，目标文件保持不变。CLI 的 `~/.gemini/antigravity-cli/settings.json` 中的 hooks 保持独立。Droid 发布独立 hooks 文件会影响原生加载来源，请先检查已有 inline hooks。Muse Code 把用户 hooks 放在 `settings.json` 中，与它的 MCP 服务器和自己的 `hooks.state` 同处一处，这两者保持不变。Muse 会拒绝没有 `schema_version` 的配置文件，因此同步会给缺少它的文件加上 `"schema_version": 1`。Muse 会跳过带有未列出字段的 handler，字段类型错误时则会忽略该文件中的所有 hook，因此这样的 binding 会报错：handler 可使用 `type: command`、`command` 或 `commandWindows`（也可写作 `command_windows`）、以秒为单位的整数 `timeout`、`statusMessage`、`async`、`onFailure`、`outputCapabilities`、`silent`，以及 `PreToolUse`、`PermissionRequest` 和 `PostToolUse` 上的 `if`。`UserPromptSubmit` 和 `Stop` 不接受 matcher。Muse 在会话开始时加载 hooks，项目 hooks 只在受信任的文件夹中加载。Copilot 只在受信任的文件夹中加载 `.github/hooks` 的项目 hooks。


Droid 存在有效 inline hooks 时，同步会拒绝创建独立文件。先导入并检查，移除原 inline hooks 后再同步。

## 某个 Agent 的另一个账号 {#accounts}

声明了 `agent` 和 `config_dir` 的 target 可以用自己的名称接收 hooks。Claude、Codex、Pi、OMP 和 Muse 账号使用其 Agent 的原生 binding 格式。`git` 这个 key 始终表示 Git config hooks，名为 `git` 的账号不会收到 hooks；只要有 entry 使用 `git` binding，计划就会显示警告；请改用其他名称。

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

| 账号的 Agent | 原生目的地 |
|---|---|
| `claude` | `<config_dir>/settings.json` |
| `codex` | `<config_dir>/hooks.json` |
| `pi` | `<config_dir>/extensions/skillshare-NAME.ts` |
| `omp` | `<config_dir>/extensions/skillshare-NAME.ts` |
| `muse` | `<config_dir>/settings.json` |

command 脚本写入 `<config_dir>/hooks/skillshare/NAME/`。账号仅用于 global 配置；project 配置与 `hooks.projects` 应绑定 Agent 本身，因为所有账号都会读取相同的项目文件。`config_dir` 不存在时会警告并跳过，不会创建账号目录。

当 `CODEX_HOME`、`CLAUDE_CONFIG_DIR` 或 `PI_CODING_AGENT_DIR` 指向已声明账号的目录时，普通 Agent binding 使用内置默认目录，plan 会显示警告。各账号仍使用自己的 `config_dir`，其他 override 保留现有行为。Muse 没有自己的变量：当 `XDG_CONFIG_HOME` 使 `$XDG_CONFIG_HOME/muse` 成为某个账号的 `config_dir` 时，普通的 `muse` binding 会写入该账号的 `settings.json`，因此请在不是这种情况的 shell 中运行 skillshare。包括 symlink 在内，解析为同一目录的两个 binding key 不能在一次同步中写入。

如果 target 已移除、目录移动或账号目录不存在，已管理的输出及其所有权记录会保留，并显示警告。恢复 target 或目录即可继续管理。要释放某个条目暂存的所有权而不修改文件，请先预览再执行 `skillshare hooks sync NAME --replace -g`。移除 target 时若 binding 仍使用该名称会显示警告；下次 hooks 同步前也要移除这些 binding。

用 `skillshare hooks import --from codex-2 -g --json` 从账号导入。控制台显示 **codex-2 (Codex)**，并使用 Codex 的事件与编辑器。每个 Codex 目录都需要在 `/hooks` 中单独审核和信任变更的 hooks；除非传入 `--trust`，同步不会修改信任或执行 hooks。

### Codex 信任 {#codex-trust}

Codex 只运行已信任的用户级 hook，并把信任记录在同一目录的 `config.toml` 中：`hooks.state."<hooks.json>:<event>:<group>:<handler>".trusted_hash`。键是 hook 的位置，因此 Skillshare 新增或移动的 hook 一开始都未被信任，`codex exec` 会跳过它。移除或重新排列 hook 等改动使其他 hook 的位置变化时，Skillshare 会提醒你需要重新信任。

```bash
skillshare hooks sync --trust -g
skillshare hooks sync --trust --yes -g
skillshare hooks sync --trust --yes --json -g
```

`--trust` 先像普通同步一样写入 hook 文件。然后它在 Skillshare 管理的每个 Codex 目录（包括账号目录）中，向 Codex 询问 Skillshare 拥有的 hooks 里哪些需要信任。它通过 `codex app-server` 获取每个 hook 的 hash，与 `/hooks` 审核使用相同的调用，因此 `codex` 必须在 `PATH` 上。Skillshare 自己不计算 hash。

已经信任的 hook 会报告为 `unchanged`，无需回答。如果 hook 是新的，或在信任之后 command 发生了变化，命令会列出这些 hooks 及其 command，并只询问一次。没有需要信任的 hook 时不会询问。

```
Codex trust
  stop  needs trust  codex  /home/me/.codex/hooks.json:stop:1:0
  /usr/local/bin/notify-done

? Trust 1 hook in Codex?  Yes  No
```

确认之后：

```
Codex trust
✓ stop  trusted  codex  /home/me/.codex/hooks.json:stop:1:0
```

`--yes`（`-y`）跳过询问。Codex 的审核存在的原因，是让人在 command 运行之前看到它。没有终端且没有 `--yes` 时，不会信任任何 hook：命令会列出这些 hooks，并以提到 `--yes` 的错误退出。`--json` 同样不会询问：没有 `--yes` 时，它把这些 hooks 输出为 `needed`，并以非零状态退出。项目 JSON 的 `codexTrustError` 会说明原因，每个 hook 的 `home` 是写入目录。`--yes` 只能与 `--trust` 一起使用。`--json` 输出包含 `codexTrust` 列表。每一项有 `target`、`entry`、`key`、`command`、`action`（`needed`、`trusted` 或 `unchanged`），为 true 时还有 `disabled`。

只写入 `trusted_hash`，而且只会新增。你在 Codex 中停用的 hook 保持停用并会被报告。`enabled`、`config.toml` 的其余部分以及不属于 Skillshare 的 hooks 都不会改动。hook 移动或删除后，旧条目仍留在 `config.toml` 中。它只匹配该位置上 event、matcher 和 handler 都相同的 hook，因此不会让另一个 hook 变成已信任。

`codex` 不在 `PATH` 上或 Codex 失败时，hook 文件仍会写入，命令以 "hook files were written, but Codex trust was not recorded" 失败。有多个 Codex home 时，Codex 无法列出或写入失败的 home 不会中止其他 home：错误会列出已记录和未记录的 home。不带 `--trust` 的 `hooks sync` 不会启动 Codex，也不会改变信任。`hooks sync -p --trust` 审核当前项目的命令，将信任写入各用户的 Codex home，不改变目录信任。无法验证的账号会跳过；若部分完成则以非零状态退出。`sync hooks` 和 `hooks list` 不支持 `--trust`。`hooks.projects` 写入项目的 hook 不在其列，请在 Codex 的 `/hooks` 中信任。Dashboard 的 Hooks 页面（全局及项目模式）有相同的操作：它列出需要信任的 hooks 及其 command，只有在你于对话框中确认后才记录信任。

## Git hooks {#git-hooks}

`bindings.git.commands` 声明 Git 2.54+ 的具名 config hook。每个名称包含
`events: [pre-commit]`、单行 `command` 和可选 `parallel`（Git 2.55+）。
名称不能是 Git event 名，以字母或数字开头，仅含字母、数字、`_`、`-`、`.`，
最多 128 字符，不含 `..`，也不能以 `.` 结尾。同一目标的已启用 entry 名称重复会冲突。
未知 event 只警告。Dashboard 使用 YAML 编辑整个 Git binding；顺序按 entry 名再按 hook 名排序。

Git 会把 event 参数追加到 command，并向每个 hook 提供完整 stdin。
复合 shell 逻辑放在 UTF-8 `files`，用 `command: "{files}/check.sh"` 引用。
`{files}` 展开为各机器上带引用的绝对 helper 路径；文件以 LF 和可执行权限生成。
以 `fi`、`done`、`esac`、`}`、`)` 结尾的 command 会被拒绝。

global 输出为 `$XDG_CONFIG_HOME/git/skillshare/hooks.gitconfig`（默认 `~/.config/git/…`）。
include 写入目标依次为绝对路径 `GIT_CONFIG_GLOBAL`、已有 `~/.gitconfig`、
已有 XDG `git/config`、新建 `~/.gitconfig`。project 输出为
`<git-common-dir>/skillshare/hooks.gitconfig`，由 common `config` 引入。
linked worktree 共享目标，每个 common directory 只声明一个非 bare 仓库顶层 root。

只通过原生 lock 修改可写的普通 config，不穿透 symlink 写入。缺少 include 时显示
**inactive** 和手动添加的准确行。旧 Git 同样 inactive，不生成 fallback dispatcher。
缺少 Git 或 root 时跳过输出并保留所有权记录。手动 include 和 includeIf 仍属用户所有，
不会扩大条件。conditional include 存在不代表已激活。用 `hooks list -g --json` 的
`git`／`projectGit` 查看能力、include 和 `core.hooksPath`。

生成文件由 Skillshare 整体拥有。`--replace` 备份后重新生成整个文件，覆盖外部编辑。
同名外部 hook 只能在可写普通目标 config 内替换；system／include 文件冲突和其他 config
的有效所有权不能替换。`enabled=false` 只警告。preview 和 section backup 不含无关私密配置。
删除或禁用后的同步移除拥有的输出和 include，保留手动 include 与无关设置。
restore 保留后来无关的编辑，不更改 source。Git binding 因共享文件而拒绝 `--keep-files`。

移除设置过 Git hook 的 linked worktree 后，这些 hook 仍可能在仓库的其他 checkout 中运行，因此在这些 checkout 中，`hooks list -p` 和 `hooks sync -p` 会发出警告，指出生成文件和已不存在的 config。请先检查该文件，然后删除它以停止这些 hook；如需保留，请在 entry 文件中声明所有要保留的 hook，再运行 `skillshare hooks add <name> -p --file <entry.yaml> --sync --replace`。如果 config 仍然存在，只是在当前环境看不到（例如没有挂载进容器的 worktree），也会出现同样的警告。这时请保留该文件：删除它会让所有 checkout 的 hook 都停止。如果是移动了 worktree 或仓库，请改在新位置运行 `skillshare hooks sync <name> -p --replace`。

config hook 与 hookdir script 可能都执行；迁移前手动检查重复。Git import、hookdir 识别、
script mode、结构化 editor 和 doctor 留待后续 phase。生成 Windows 格式路径，但 Windows 执行未验证。

全局与项目命令也应使用不同的名称，Git 会合并两个作用域。位于未激活父条件下的嵌套 include 同样保留条件。无法读取或嵌套过深的 include 声明会阻止同步。

plan 保留实际的 `add`、`update`、`remove` 或 `unchanged` 操作，并通过 `inactiveReason` 单独报告无法执行的原因。已同步的 inactive 输出不计为待写入的更改。

## 项目、冲突与恢复

如果 `hooks.projects` 列出的文件夹不存在，同步时会显示路径并跳过该文件夹，不会创建它。其他项目和全局条目仍会同步。文件夹回到原路径后，同步会恢复管理其中的条目。

global 配置的 `hooks.projects` 将绝对项目路径映射到相同 Entry 格式的 `entries`，可在“项目 → Hooks”管理；在那里按 **停止管理这里的 hook** 会把该路径从 `hooks.projects` 移除，下次同步时会删除 Skillshare 写在其下的 hook。已有 `.skillshare/config.yaml` 的项目须使用 project scope；单个项目同步只处理该项目。

同步保留无关配置和非 Skillshare 管理的 hooks。内容相同不代表所有权。自有输出若被外部修改，停用、移除及恢复也会报告冲突。若某个组还包含你添加的 command，即使使用 `--replace` 也仍是冲突，因为替换会删除该 command；请把它移到单独的组。`--replace` 通过 command 识别被修改的 hook，且其 matcher 相同或仍在原位置。若没有匹配的 command，则重新添加该 hook，并保留其他 hook，因为它们可能是你自己的；被编辑过的副本请自行移除。明确替换只作用于指定的 entry，只要还有其他 entry 冲突，同步就会被阻止。多个 hook 冲突时请一次列出全部名称：`skillshare hooks sync NAME1 NAME2 --replace`。在 dashboard 的同步预览中，冲突行的 **Take over native hooks** 会加入该 hook，**Take over the conflicting native hooks** 会加入所有可接管的冲突，一次同步就一并接管。预览列出完整动作和路径。共享文件的每一行 plan 会列出该 entry 新增（`+`）、更新（`~`）、移除（`−`）的 event，JSON plan 的 `events` 也包含相同信息。JSON plan 的 `commands` 列出每个 event 背后的 command：entry 写入的 command，若 entry 离开该文件，则是它移除的 command。`update` 表示该 entry 在文件中仍有注册，`remove` 表示完全离开该文件。编辑会保留文件原有格式（紧凑或缩进）；Skillshare 添加的 `hooks` key 在最后一个 hook 移除时一并移除。Skillshare 创建的文件若已没有其他内容就会删除，连同它创建且已清空的文件夹；预览会把这显示为删除文件。原本就存在的文件和文件夹，以及你添加的任何内容都会保留。

备份恢复原生输出并保留后续无关改动，不改写来源定义。使用“设置 → 备份 → Hooks”或 `hooks restore` 先预览再恢复。

**已同步**只表示 Skillshare 已写入配置。请按 Agent 原生流程重启／重新加载；信任、启用 hooks 和代码兼容性由 Agent 控制。管理操作不执行 hook command，也不自动改变原生信任；只有在你要求时，[`--trust`](#codex-trust) 才会记录 Codex 信任。


### OpenCode v2 目录包

Windows 上的 hook 版本探测会将 `opencode-ai`（较新 v1）和 `@opencode/cli`（v2）的标准 npm `.cmd` 启动器直接解析为已安装的 `bin/opencode.exe`，不使用 shell。不会推测或执行早期 v1 的 Node 启动器或自定义批处理包装器。此类安装请将 OpenCode 账户的 `cli` 设为已安装的原生 `opencode.exe` 的绝对路径（例如匹配的 `opencode-windows-x64-baseline` 包内的 `bin/opencode.exe`），或将其目录放在 `PATH` 最前面。Skillshare 不运行 postinstall 脚本，也不修复缺失的二进制文件。

Skillshare 只探测 `opencode --version`（或账户的 `cli`）。[`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli) 可以在这台机器上指定另一个 CLI；`opencode` 不在 `PATH` 上时，Skillshare 会向 OpenCode Desktop 内置的 CLI 查询版本。当无法检测到版本时（二进制文件缺失、执行失败，或报告的主版本不是 1 或 2），只会跳过 OpenCode 的 binding：预览会显示警告，现有的 OpenCode 输出保持不变，其他所有 Agent 照常同步。v1 保留扁平的 `.ts` 文件。v2 写入 `plugins/skillshare-NAME/index.ts` 和 `package.json`（声明 `@opencode/plugin: ^2.0.0`），并将该目录的 `file://` URL 添加到 `opencode.json(c)` 的 `plugins` 中。项目 hook 使用 `.opencode/opencode.json(c)`。注释和无关的注册保持不变。存在冲突的 JSON/JSONC 文件，或 `OPENCODE_CONFIG`/`OPENCODE_CONFIG_CONTENT` 覆盖，会被 hooks 拒绝。`code` binding 在两个版本上都按给定内容写入；Skillshare 不检查它是否符合 v1 或 v2 的插件 API。

完整的 v2 包请使用 `bindings.opencode.package` 代替 `code`/`codeFile`：这是一个从相对文件名到 UTF-8 内容的映射，其中包含 `package.json`。manifest 及其依赖要求会原样保留。允许嵌套文件；路径越界、符号链接、文件与目录冲突、`.git` 和 `node_modules` 都不属于包的内容。原生编辑器将此文件映射显示为 JSON。server 入口必须是带有包名的字符串形式根导出或 `./server` 导出，或是约定的根目录 `server`/`index` 文件（`.ts`、`.tsx`、`.js`）。条件式和回退式 server 导出会被拒绝，而不是猜测。`package` binding 需要 OpenCode v2；在 v1 上会被跳过并给出警告。

`hooks import --from opencode` 还会读取原生 `plugins` 文件夹下的直接子包目录。不同于从目标目录导入扁平代码（会在备份后自动移除原始文件），导入包目录会将其源码文件复制到 Skillshare 的命名输出，并警告你在同步后手动移除原始目录和注册，以避免重复加载。已安装的 `node_modules` 和 `.git` 不会导入。包含无法读取的文件（例如符号链接）的包会连同该问题一起列出；其他包和扁平文件仍可导入。在 OpenCode v1 上，`plugins` 下的目录不会作为 hook 列出。同步、编辑和移除使用与其他 hook 相同的所有权检查和备份；被外部编辑的包文件会产生冲突，而不是被覆盖。

请在加载前自行准备声明的依赖；只要预览会写入包文件，就会提示这一点。Skillshare 从不运行插件代码、安装依赖或将 v1 代码转换为 v2。注册并不能证明插件已加载。由于两种 API 不同，仪表板有意不提供 OpenCode 入门代码。
