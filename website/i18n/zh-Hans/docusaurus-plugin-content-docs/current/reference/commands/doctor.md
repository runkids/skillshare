---
sidebar_position: 1
---

# doctor

检查环境并诊断你的 skillshare 设置中的问题。

```bash
skillshare doctor
skillshare doctor -p        # Project mode (.skillshare/config.yaml)
skillshare doctor -g        # Force global mode
skillshare doctor --json    # Structured JSON output for CI
```

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 43 skills
✓ Agents       ~/.config/skillshare/agents · 2 agents
  Skillignore  not configured
✓ Links        supported
! Git          not initialized (recommended for backup)
✓ Integrity    27/27 skills verified

Targets
✓ claude    skills  merged · merge · 43 shared
✓           agents  synced · merge · 2/2 linked
✓ cursor    skills  merged · merge · 43 shared, 1 local
✓           agents  synced · merge · 2/2 linked
✓ gemini    skills  merged · merge · 43 shared
…
! gemini will see content from: universal
  ~/.agents/skills ← universal
  suggestion: …
…
✗ claude: 1 broken symlink: frontend__css-review
…

Extras
✓ rules     2 files · 2/2 targets OK
✓ commands  1 file · 1/1 targets OK
✓ team      1 file · 4/4 targets OK

Storage
  Backups      last 2026-09-28_12-41-50 · 10m ago
  Trash        1 item, 247 B · oldest under a day

✗ 6 errors, 4 warnings · 1.2s

Next
  skillshare sync  bring the targets up to date
```

对于包含代理变体的跟踪仓库，Source 行显示 `N skills, M variants`，分别表示逻辑技能数和物理副本数。`variant_routing` 检查会在 symlink 模式公开所有变体而不按代理选择时发出警告；选择性路由请使用 merge 或 copy 模式。

捆绑引用在两种模式下使用 audit 结构检查：缺失或未完成为警告，逃逸根目录为错误。沿用全局／项目 `audit-rules.yaml` 的禁用设置。JSON 的 `bundled_references` 包含规则 ID、源文件、行号与片段。参见[引用检查](../../understand/audit-engine.md)。

## 何时使用

- 某些功能无法工作，但你不知道原因
- 升级 skillshare 或操作系统之后
- 验证所有 targets、git 和 symlinks 是否健康
- 提交 bug report 之前的第一步诊断

## 检查内容

```text
skillshare doctor

Environment
✓ Config       ~/.config/skillshare/config.yaml
  Config dir   ~/.config/skillshare
  Data         ~/.local/share/skillshare
  State        ~/.local/state/skillshare
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Skillignore  2 patterns, 1 skill ignored
✓ Links        supported
✓ Git          initialized with remote
✓ Integrity    12/12 skills verified

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
✓ codex     skills  merged · merge · 8 shared
✓ cursor    skills  copied · copy · 8 managed
✓           agents  synced · merge · 8/8 linked

Extras
✓ commands  3 files · 1/1 targets OK
✓ rules     4 files · 1/1 targets OK

MCP, hooks and plugins
✓ MCP          all 2 servers OK
✓ Hooks        all 1 hook in sync
  Plugins      none configured

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        empty

Version
✓ CLI          0.23.5
✓ Skill        0.23.5

✓ All checks passed · 0.4s
```

## 执行的检查

### Environment

| Check | What It Verifies |
|-------|-----------------|
| Config | 检查配置文件是否存在且有效。同步模式无效或缺少目标路径等阻止同步的配置问题会列在 JSON 的 `config_sync` 中。如果全局目标指向 skills 源目录本身，请查看 `targets`。 |
| Source | Source directory exists and is readable |
| Agents | Agents source directory exists (if configured) and is readable |
| Skillignore | `.skillignore` (and `.skillignore.local`) active patterns and ignored skill count |
| Source link | skills source 第一层的每个 symlink 或 Windows junction 各一行。[`follow_source_links`](../targets/configuration.md#follow_source_links) 关闭时（默认）：info，`not followed by discovery; its contents are invisible to skillshare. Set follow_source_links: true to follow it`。开启时：info `followed as a directory (follow_source_links)`，或警告 `not followed: <reason>`（目标缺失、指向 source 根目录或其上级目录、与 sync target 重叠） |
| Agents link | agents source 第一层中，指向文件夹或不存在位置的每个 symlink 或 Windows junction 各一行：info，`not followed by agent discovery; its contents are invisible to skillshare`。[`follow_source_links`](../targets/configuration.md#follow_source_links) 不适用于 agents。名称为 `*.md` 的链接会计为 agent，不会显示这一行。在 `--json` 中，检查名称为 `agents_source_links` |
| Leftovers | 只在有残留时显示：安装、更新或 `collect` 中断后，留在 skills source 的隐藏 `.skillshare-*` 文件夹。它们不会被列为 skill，`commit`、`push` 和 `pull` 也会略过。Doctor 不会删除它们，而是建议运行 `skillshare uninstall <folder>` 移到回收站；如果那是该 skill 仅存的一份，则建议把文件夹改回原名。在 `--json` 中，这项检查是 `leftover_folders` |
| Lockfile | 仅 project 模式：只在无法读取 `.skillshare/skills.lock.json` 时显示，例如合并冲突之后，并视为错误。在 `--json` 中，这项检查是 `lockfile` |
| Source logins | 仅 project 模式：只在 `config.yaml` 或 `.skillshare/skills.lock.json` 的来源 URL 含有登录信息时显示，v0.38.10 及更早的版本会这样写入。这是警告，会列出相关条目：请从各文件的 URL 中移除登录信息；如果密码或 token 已经提交，请一并吊销。在 `--json` 中，这项检查是 `source_logins` |
| Agents | 仅 project 模式，只在有问题时显示：无法读取 `.skillshare/agents.lock.json` 时为错误；`.skillshare/agents/.gitignore` 中列出但 `config.yaml` 中没有的 tracked agent repo，如果本机未安装则为警告。在 `--json` 中，这项检查是 `project_agents` |
| Hermes | 仅配置了位于 `.hermes/skills` 的 `hermes` target 的 project 模式，只在有问题时显示：项目文件夹不包含 `.git`、Hermes 关闭了 `skills.project_discovery`，或项目不在 Hermes 的 `skills.trusted_project_dirs` 中时为警告。在上述任一情况下，Hermes 都不会从该文件夹加载项目的 skills。在 `--json` 中，这项检查是 `hermes_project_skills` |
| Links | System can create symlinks |
| Git | [`git_root`](./commit.md#git-root-scope) 所选文件夹的仓库状态与 remote 配置。遇到 `commit` 和 `push` 会拒绝的情况时会警告：`git_root` 的值无效、仓库在其他文件夹，或有自己的 `.git` 的子文件夹既未被 ignore 也不是 submodule |

Source link 检查在 global 与 project mode 都会执行。source 根目录按 discovery 的方式解析，只检查第一层项目。没有这类链接时不会增加输出。每个链接在 `doctor --json` 中也会以 `undeclared_source_links` 检查出现，status 为 `info`；被策略跳过的链接则为 `warning`。

### Targets

每个 target 都会显示 **skills** 和 **agents** 的子项（当配置了 agents 时）：
- Skills：路径、同步模式、同步状态、共享/本地计数
  - “N skills not synced” 只统计 `sync` 会放置的 skill；`sync` 有意跳过的（`standard` 或 `prefixed` 命名下名称无效）不计入
- Agents：同步模式、已链接数量、drift 检测。在未开启 Developer Mode 的 Windows 上，`merge` 会显示为 `copy`；最新的受管理副本会计为 linked。skillshare 不拥有、但内容相同的本地文件会被保留。在 copy fallback 中，agent 计数会以 `local preserved` 单独显示，例如 `0/1 linked, 1 local preserved`。无法加载的 agent extension 是错误，因为该 target 的 `sync` 会失败。
- 没有损坏的 symlinks
- 损坏的 target 链接：skills、agents 或 extras 文件夹本身或其上层文件夹是指向不存在位置的链接时，`sync` 无法使用它，因此会报错，并列出该链接和位置。symlink 模式下只检查文件夹上层的链接
- 针对意外本地冲突的重复 skill 检查：
  - `merge` 模式：跳过（本地 skills 是预期存在的）
  - `copy` 模式：忽略由 manifest 管理的副本；只警告本地冲突的副本
- 重名 skill：在 `standard` 或 `prefixed` 命名下，target 同步的两个 skill 有相同的 `name:`。sync 会让它们改用完整路径名称，但按名称加载 skill 的工具可能只加载其中一个，所以 doctor 会警告并列出它们
- Skills 与 agents 的 include/exclude filters：无效的 glob 模式会报错。在 source 中匹配不到任何内容的 `include` 模式，以及把 `include` 选中的内容全部排除的 `exclude`（例如 `include: [tdd]` 搭配 `exclude: ["t*"]`）都会给出警告并标明 target，因为该 target 什么都得不到。`--json` 会把它们报告为 `skills_filter_<target>` 与 `agents_filter_<target>` 检查
- `include` 列表搭配只由 `*` 组成的 `exclude` 模式（例如 `exclude: ["*"]`）是错误，因为 sync 会拒绝该 target
- Naming 与 mode：在 copy 以外的模式下解析为 `prefixed` 的 target 会被标为错误，因为 sync 会跳过它
- 适用时给出的 info 级别的每个 target 兼容性提示（示例 target 优先级：`cursor` → `antigravity` → `copilot` → `opencode`；这些 targets 都不存在时不给提示）

### Path Overlap

Doctor 会在三类重复 skill 风险到达运行时选择器之前将其标记出来：

**`shared_target_paths`** —— 当两个或更多已启用的 targets 解析到同一个主路径时触发。常见原因：
同时启用了 `universal` 和写入 `~/.agents/skills` 的工具（如 `warp`、`witsy`）。

```text
! Shared path ~/.agents/skills ← universal, warp
```

解决方法：用 `skillshare target <name> --skills=false` 关闭其中一个重叠 target 的 skills，或在 `config.yaml` 的该 target 下设置 `skills.path`，让它使用自己的文件夹。

如果共用路径的 targets 的 `include` 或 `exclude` 筛选、`mode` 或 `target_naming` 不同（两个 target 都用 `symlink` 模式时，会直接链接整个文件夹，筛选与命名都不影响），每次同步都会按其中一个 target 的设置重写文件夹、抵消另一个 target 的结果，文件夹永远不会稳定，`sync` 也会一直显示同样的待同步变更。Doctor 会标出这种情况，并建议只保留一个 target（如果其中有 `universal` 就保留它）、其余的关闭 skills 同步，而不是移除 target：

```text
! Shared path ~/.agents/skills ← codex, universal (different settings, so they undo each other on every sync)
  suggestion: Keep universal syncing skills to ~/.agents/skills and stop the rest with `skillshare target codex --skills=false`.
```

`sync` 也会列出相同的 targets 和要执行的命令，dashboard 的同步页面则提供按钮，可直接停止同步该 target 的 skills；project target 则改为链接到所属 project 的编辑页面。设置完全相同的共用路径 targets 仍适用上面的解决方法。

已注册项目的 target（`<project>@<tool>`）没有单独的 skills 开关，因为项目的 skills 设置作用于它的所有 target。此时命令只会把该工具从项目中移除：`skillshare project edit <root> --target <其余工具>`；如果它是项目唯一的 target，则为 `skillshare project edit <root> --no-skills`。

未声明 skills 的项目仍为每个工具保留一个 target，每次 sync 都会 prune 其他 target 链接到该文件夹的 skills。这类 target 共享文件夹时，doctor 会改为说明这一点（而不是“different settings”），保留项目的 target，并建议停止其他 target；若共享路径只有这一类，消息不再警告重复 skills。

**`cross_target_discovery`** —— 当某个已启用 target 的运行时文档说明它也会扫描
另一个已启用 target 写入的目录时触发。例如，沿用旧设置的配置仍让 `codex` 指向旧版的
`~/.codex/skills`，而 `universal` 写入 `~/.agents/skills` —— Codex 同样会读取这个目录。
两者都启用时，Codex 除了自己的内容之外还会看到 universal 的内容。

```text
! codex will see content from: universal
  ~/.agents/skills ← universal
```

解决方法：先移除负责扫描的 target（上例中的 `codex`）。它的运行时本来就会读取共享目录，而且不会影响其他工具。可用 `skillshare target remove codex --dry-run` 预览。如果改为移除写入方（`universal`），其他读取 `~/.agents/skills` 的工具也会看不到这些 skill。只有当扫描端 target 带有被写入方过滤掉的 skill 时才同时保留两者，并接受运行时选择器中出现重复列表。

OpenCode 在 `~/.claude/skills`、`~/.agents/skills` 和自己的文件夹之间，同名的 skill 只保留一个，所以从 source 同步到两边的 skill 只会加载一次。对 `opencode`，这项检查只在它从其他 target 的文件夹加载了 OpenCode 自己文件夹没有的 skill 时才警告，并列出这些 skill。skill 不在 OpenCode 文件夹里，可能是 sync 没放进去（`targets:`、include/exclude，或 `target_naming: standard` 跳过了它），也可能是你自己放在另一个文件夹里的：

```text
! opencode loads 1 skill missing from its own folder, from: claude
  ~/.claude/skills ← claude: claude-only
```

如果写入方（例如 `claude`）使用 symlink mode 而 `opencode` 没有，那个文件夹就是 source 本身，检查无法判断 OpenCode 会从中加载哪些 skill，因此显示一般的警告。

解决方法：如果 `opencode` 收到的 skill 都也会同步到它会读的文件夹，就关闭它的 Skills 同步（`skillshare target opencode --skills=false`，或仪表板目标页的 **同步 Skills 到 opencode** 开关），让它改用那个文件夹的 skill；suggestion 也会这样提示。否则把这些 skill 也同步给 `opencode`。两种情况都可以改为在运行 OpenCode 的环境设置 `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS=1`（或 `OPENCODE_DISABLE_EXTERNAL_SKILLS=1`，连 `.agents/skills` 也跳过）。skillshare 只看得到自己的环境：运行 skillshare 的环境也设置了这个变量时，`doctor`、`sync` 和 dashboard 会把该文件夹当成已跳过，`doctor` 也会注明：

```text
opencode skips ~/.claude/skills: OPENCODE_DISABLE_CLAUDE_CODE_SKILLS is set in this environment
```

如果 OpenCode 是从其他环境启动（例如桌面快捷方式），那边也要设置这个变量。

OMP（`omp`）在 `~/.agents/skills`、project 的 `.claude/skills` 和自己的文件夹之间同样只保留一个同名 skill，所以这项检查也适用于它：只在它从 `universal` 的文件夹（在 project 中还有 `claude` 的文件夹）加载了自己文件夹没有的 skill 时才警告。OMP 只在 `skills.enableClaudeUser` 设置开启时才读 `~/.claude/skills`，默认是关闭的，所以 skillshare 不计入这个文件夹。

JCode（`jcode`）在 `~/.agents/skills`、project 的 `.agents/skills` 与 `.claude/skills` 和自己的文件夹之间同样只保留一个同名 skill，所以这项检查也适用于它：只在它从 `universal` 的文件夹（在 project 中还有 `claude` 的文件夹）加载了自己文件夹没有的 skill 时才警告。

`shared_target_paths` 比较已配置的路径。它也会跟随链接，设置不同的 target 通过链接使用同一个文件夹时同样会报告。`cross_target_discovery` 也会读内置的 `also_scans` 表，对 `opencode`、`omp`、`claw` 和 `jcode` 还会看每个 target 拿到哪些 skill。

在全局模式下，`cross_target_discovery` 也会拿[已注册项目](./project.md)的每个 target，对照其工具在该项目里读取的文件夹来检查：`app@goose` 会读取 `app@claude` 写入的 `.claude/skills`。全局 `sync` 和 dashboard 也会计入这些重叠。共用同一文件夹的工具合为一个 target，它会读取每个工具读取的内容；只有所有工具都按名称只保留一个 skill 时，才视为如此。项目的 target 不能单独移除，所以建议会如上所述，把该工具从项目中移除。

**`cross_scope_skill_names`** —— 当某个项目文件夹为某个工具提供的 skill，与该工具同样会读取的全局文件夹中另一个 skill 同名（文件夹名或 `name:`）时触发，例如 `~/.claude/skills` 与项目的 `.claude/skills`。skillshare 会同时写入两者。工具加载哪一个由工具自己的规则决定，所以编辑其中一份，实际运行的未必是它。在全局模式下，该检查会将[已注册的项目](./project.md)与全局 targets 比较；`doctor -p` 则将项目与全局配置比较，没有全局配置时跳过此检查。同步到两个范围的同一 skill、或内容相同的副本不会被报告。symlink 模式的 targets 会被跳过。[其他账号的 target](../targets/configuration.md#agent-config-dir) 以自己的名称检查：它读取 Agent 读取的文件夹，但用自己 config 目录下的 skills 文件夹取代默认账号的，项目文件夹则与 Agent 相同。

```text
! app@claude: project skill team/review and global skill review (claude) share the name review; claude reads both folders and may load only one of them
```

解决方法：为每一对中的一个重命名（其文件夹名以及 SKILL.md 中的 `name:`），或用 include/exclude 过滤器让其中一个不进入该文件夹。

**`project_git_exclude`** —— 在全局模式下，当某个[已注册的项目](./project.md)开启了 [`git_exclude`](./project.md#git-exclude) 时运行。它会对不在 Git 工作树内的项目文件夹发出警告，也会对仓库已经跟踪、`info/exclude` 无法隐藏的放入路径发出警告。没有这样的项目时，该检查不会运行。

```text
! Git exclude: ~/work/shop-web: the repository tracks AGENTS.md, so git status still shows changes to it
```

解决方法：如果该文件不应提交，就停止跟踪它（`git rm --cached`）；如果要保留，就接受它的更改会显示在 `git status` 中。

**`hermes_project_skills`** —— 当项目有开启了 skills 的 `hermes` target 时，在项目模式下运行。[Hermes](../targets/supported-targets.md#hermes) 只从包含 `.git` 的文件夹加载项目的 skills，而且要在该文件夹受信任之后，因此即使同步报告 `linked`，Hermes 也可能什么都拿不到。该检查读取 Hermes 主目录（`HERMES_HOME` 或 `~/.hermes`）中的 `config.yaml`。不含 `.git` 的项目文件夹一律会发出警告。另外两种警告在 skillshare 无法判断 Hermes 读取什么的情况下不输出任何内容：该文件夹不存在或文件无法读取时、当前启用的 Hermes profile 不是 `default` 或设置了 `HERMES_DATA_DIR_SUFFIX` 时、在未设置 `HERMES_HOME` 的 Windows 上，以及信任列表中包含相对路径时。当 target 设置了自己的 skills 路径，或项目就是你的主目录时，会跳过整项检查。

```text
! hermes: this project is not in skills.trusted_project_dirs of ~/.hermes/config.yaml, so Hermes does not load its skills
  suggestion: Run `hermes skills trust` in this project (Hermes 0.20.3 or later; earlier releases read no project skills).
```

### Version

- CLI 版本
- skillshare skill 版本；有较新的 skill 发布时会给出警告（`skillshare upgrade --skill`），被 `.skillignore` 禁用时也会给出警告（`skillshare enable skillshare`）
- 检查是否有可用更新

### 重复安装 {#duplicate-installs}

当同一个 skill 从相同的仓库和路径被安装多次（不论分支）时给出警告，例如一次安装在顶层，一次安装到分组文件夹中。每个副本都有自己的文件夹和名称，因此所有副本都会同步到每个 target，而针对某个副本名称写下的 target exclude 对其他副本不生效。

```text
! Duplicates   3 skills are installed twice from the same repo and path
               skills/grill-me     matt-pocock/grill-me, grill-me
               skills/tdd          matt-pocock/tdd, tdd
               skills/write-a-prd  matt-pocock/write-a-prd, write-a-prd
               from github.com/mattpocock/skills; every copy syncs to every target
```

建议执行的 `skillshare disable` 会保留每个 skill 的第一个副本；若有位于文件夹内的副本，则保留该副本。已禁用的副本、tracked 仓库和本地 skill 不计入，因此每个 skill 只剩一个已启用的副本后警告就会消失。dashboard 的 Skills 页面也能按 skill 做同样的选择，并可先比较各副本的文件。

### Skill Integrity

对于带有文件哈希 metadata 的已安装 skills，doctor 会验证自安装以来是否有文件被篡改：

- 将当前的 SHA-256 哈希与存储的哈希进行比较
- 报告每个 skill 中被修改、缺失和新增的文件
- 本地 skills（不在 `.metadata.json` 中）会被静默跳过——这是预期行为
- 有 metadata 但缺少 `file_hashes` 的已安装 skills 会被标记出名称

```text
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified, 1 missing
!              1 skill missing file hashes: _old-repo__legacy-skill
```

### Extras

当配置了 extras 时，会验证：
- 每个 extra 的配置有效（mode、`flatten`、`as`），且没有两个 extras 争用同一个文件
- 每个 extra 的 source 目录是否存在
- Target 目录是否可达
- 目录型 target 中的失效符号链接（error）
- 与 source 不一致的文件，判断方式同 `skillshare diff`。设置了 `flatten` 或 `extension` 的 target 只显示整体状态，与 `skillshare extras list` 相同。

```text
✗ rules     → ~/.claude/rules: broken symlink gone.md
!           → ~/.claude/rules: 1 file out of sync: a.md missing in target
```

### MCP

执行 [`mcp check`](./mcp.md) 的静态检查：引用的环境变量已设置、`command` 能在 `PATH` 中找到、`npx`、`uvx`、`pipx run`、`docker run`、`podman run` 启动的包或镜像已锁定版本、client 规则接受该 server，以及每个条目都已同步。Doctor 不解析 host，也不启动 server；需要时请运行 `skillshare mcp check` 或 `skillshare mcp check --live`。已移除的 server 如果还留在 Agent 的文件中，会显示为警告，直到 `skillshare sync mcp` 将其移除；如果该条目在 Agent 中被改过，sync 拒绝移除，则显示为错误。未配置任何 server 且没有待移除的 server 时显示 `info`。

```text
✗ MCP          docs: command no-such-mcp-binary was not found on PATH
!              docs → claude: not synced yet; run skillshare sync mcp
!              old → claude: not synced yet; the next sync removes it from this Agent
```

### Hooks

预览 `skillshare sync hooks`，不写入任何文件。预览失败是 error。Sync 仍会新增、更新或删除的条目、与原生 hooks 的冲突，以及提示性警告（例如 Agent 未记载的事件名称）是 warning。未配置 hook 时显示 `info`。

```text
! Hooks        bash-log → claude: not synced (add)
```

### Plugins

预览 plugin sync。缺少本机安装或共享 ref 改变时，可能需要获取来源。受阻、跳过（包括需要本机导入）、未完成安装与清理都会显示警告。旧格式读取会保存本机迁移证据，但不修改共享 YAML。新版本检查请使用 `skillshare plugin check`。没有软件包时显示 `info`。

如果无法获取某个 plugin 的来源，doctor 会报告该 plugin 的错误，并列出其他检查结果。

### 其他

- 没有 `SKILL.md` 文件的 skills
- Skill 级别的 `targets:` 字段验证（对未知 target 名称发出警告）
- 最近一次备份的时间戳（global mode）
- Trash 状态（条目数量、总大小、最旧条目的存续时间）
- Skill 列表上限（global mode）：state 目录下的 `listing/pending.json` 日志或 `listing/state.json` 记录无法读取时报错，在修复之前，每次 global `sync` 都无法写入 Agent 的[列表键](./sync.md#skill-listing-limits)；否则在 skillshare 写入过键时，显示写入了多少个键
- targets 中损坏的 symlinks。位于目标不可用（例如未挂载的硬盘）的 source link 背后的 target 链接会单独以警告形式报告，`N links behind an unavailable source link, kept until it is back`，且不会建议清理：`sync` 是有意保留它们的，并且在 `doctor --json` 中 `broken_symlinks` 检查为 `warning` 而不是 `error`。指向[空的 Source 文件夹](../targets/configuration.md#empty-source-folders)的链接也是警告，因为 `sync` 会保留它们。

:::note Project Mode
当某个项目存在 `.skillshare/config.yaml` 时，`skillshare doctor` 会自动以 project mode 运行。

在 project mode 下：
- Config/source 检查使用 `.skillshare/config.yaml` 和 `.skillshare/skills`
- Trash 状态使用 `.skillshare/trash`
- Backups 显示 `not used in project mode`
:::

## 常见问题

### "Needs sync"

Target 模式已更改但尚未生效：

```bash
skillshare sync
```

### "Not synced"

Target 应有的 skill 尚未就位（例如在安装新 skills 之后）：

```bash
skillshare sync
```

### "Has uncommitted changes"

Tracked repo 有本地更改：

```bash
cd ~/.config/skillshare/skills/_team-repo
git status
# Commit or discard changes
```

### "Broken symlink"

某个 skill 已从 source 移除，但 symlink 仍然存在：

```bash
skillshare sync  # Will prune orphaned symlinks
```

如果该行显示的是 `behind an unavailable source link, kept until it is back`，说明这个 skill 位于某个[被跟随的 source link](../targets/configuration.md#follow_source_links) 背后，而该链接的目标暂时不可用。无需清理：挂载硬盘或恢复 checkout 后运行 `skillshare sync` 即可。

被跟随的 source link 不可用时，`sync` 不会清理任何内容，所以原本会被清理的损坏链接会显示为 `broken symlink kept while a source link is unavailable`，报告为警告而不是错误。链接恢复后，`sync` 就会移除它。

如果该行显示的是 `kept N skills from <folder>, which is empty`，说明这些 skill 的 source 文件夹里什么都没有。请连接它所在的硬盘并运行 `skillshare sync`。如果你是有意删除这些 skill 的，请把空文件夹也删除，或运行 `skillshare sync --force`。如果是 Agent 或 extras 文件，则改为运行 `skillshare sync agents --force` 或 `skillshare sync extras --force`。如果显示的是 `which cannot be read`，请检查该文件夹的权限和所在硬盘，然后运行 `skillshare sync`；加上 `--force` 也会保留这些链接。

如果该行显示的是 `broken link skillshare did not create, kept`，说明这个链接指向 source 之外，且 manifest 没有记录，是其他工具或你自己建立的。`sync` 会保留它，`doctor --json` 中的 `broken_symlinks` 检查为 `warning` 而不是 `error`。如果这个链接已经没用，请自行删除。如果损坏的链接所用的名称在 manifest 中有记录，而 source 中已没有 skill 使用这个名称，`sync` 会清理它，所以会报告为 broken symlink。

### "Skills without SKILL.md"

Skill 文件夹缺少必需的文件：

```bash
# Add SKILL.md to each skill, or remove the folder
skillshare new my-skill  # Creates proper structure
```

### "Link not supported"

`doctor` 会在系统临时目录（Windows 上是 `%TEMP%`，其他系统是 `$TMPDIR` 或 `/tmp`）中链接一个测试文件夹。在 Windows 上这个链接是 NTFS junction，既不需要管理员权限，也不需要 Developer Mode，所以开启 Developer Mode 无法解决这个错误。消息中的 `junction error:` 一行会显示 Windows 拒绝的原因。请确认临时目录：

1. 位于本地 NTFS 磁盘，而不是 FAT32、exFAT 或网络共享（junction 只能在 NTFS 上使用）
2. 当前账户有写入权限，且没有被杀毒或安全软件拦截

这项检查不会测试文件链接。没有 Developer Mode 时，会链接单个文件的 agents 和 extras 会改为复制；请参阅 [Windows 故障排除](../../troubleshooting/windows.md#file-links-need-windows-developer-mode-copying-instead)。

## 带有问题的示例输出

```
Environment
✓ Config       ~/.config/skillshare/config.yaml
✓ Source       ~/.config/skillshare/skills · 12 skills
✓ Agents       ~/.config/skillshare/agents · 8 agents
✓ Links        supported
! Git          3 uncommitted changes
! Integrity    5/6 skills verified
!              _team-repo__api-helper: 1 modified
! Skills without SKILL.md: test-dir, temp

Targets
✓ claude    skills  merged · merge · 8 shared, 2 local
✓           agents  synced · merge · 8/8 linked
! codex     skills  linked · merge · needs sync
✓ cursor    skills  merged · merge · 6 shared
! claude    1 skill not synced · 2/3 linked
✗ cursor: 2 broken symlinks: old-skill, removed-skill

Storage
  Backups      last 2026-01-18_09-00-00 · 3d ago
  Trash        2 items, 45.2 KB · oldest 3 days

Version
✓ CLI          1.2.0
✓ Skill        0.16.0
  Update       v1.2.0 → v1.3.0 available

✗ 1 error, 5 warnings · 0.6s

Next
  skillshare sync          bring the targets up to date
  brew upgrade skillshare  update to v1.3.0
```

通过 `nix profile` 安装时，Next 行显示 `nix profile upgrade skillshare`。由 NixOS 或 Home Manager 提供 skillshare 时，Update 行会提示更新 Nix 配置并重新构建，不显示对应的 Next 行。

通过 uv、pipx 或 pip 安装时，Next 行显示对应安装工具的命令，例如 `uv tool upgrade skillshare-cli`。

## 退出代码

| Condition | Exit Code |
|-----------|-----------|
| All checks pass (or warnings only) | `0` |
| Any check has `error` status | `1` |

## JSON 输出

全局模式会警告 `config.yaml` 中无法识别的键。例如，请将 `targets.claude.skills.excludes` 改为 `targets.claude.skills.exclude`。拼错的键不会生效，同步时仍可能复制或链接原本要排除的技能。JSON 检查项为 `config_unknown_keys`。

在全局模式下，如果 `sources` 覆盖了旧字段，`skillshare doctor` 会发出警告。请更新嵌套值并删除多余的旧字段。 `sources.skills` → `source`, `sources.agents` → `agents_source`, `sources.extras` → `extras_source`. (`--json` → `shadowed_source_settings`)

在 CI 流水线和自动化中使用 `--json` 获取机器可读的输出：

```bash
skillshare doctor --json
```

```json
{
  "checks": [
    { "name": "source", "status": "pass", "message": "Source: ~/.config/skillshare/skills (12 skills)" },
    { "name": "skillignore", "status": "pass", "message": ".skillignore: 3 patterns, 2 skills ignored", "details": ["test-*", "vendor/", "!important", "---", "test-draft", "vendor/lib"] },
    { "name": "sync_drift", "status": "warning", "message": "claude: 1 skill(s) not synced (7/8 linked)", "details": ["new-skill"] },
    { "name": "shared_target_paths", "status": "warning", "message": "1 shared target path(s) — enabled targets writing to the same directory may produce duplicate skills in runtime pickers", "details": ["~/.agents/skills ← universal, warp"], "suggestions": ["Choose one authoritative target for ~/.agents/skills; preview removing duplicate targets with `skillshare target remove <name> --global --dry-run` (currently: universal, warp)."] },
    { "name": "broken_symlinks", "status": "error", "message": "cursor: 1 broken symlink(s)", "details": ["old-skill"] }
  ],
  "summary": { "total": 14, "pass": 12, "warnings": 1, "errors": 1, "info": 0 },
  "version": { "current": "0.17.4", "latest": "0.18.0", "update_available": true }
}
```

检查状态：`pass`、`warning`、`error`、`info`。`info` 状态用于既非通过也非失败的信息性检查
（例如未找到 `.skillignore`）。Info 检查计入 `total`，但不计入 `pass`、`warnings` 或 `errors`。

某些警告级别的检查（如 `shared_target_paths`、`cross_target_discovery`）还会包含一个可选的
`suggestions` 数组，给出可执行的修复步骤。当没有可建议的内容时，该字段会被省略。

`cross_target_discovery` 还会在可选的 `overlaps` 数组中列出重叠，每个目标额外读取的文件夹一项：`scanner`、写入方 `targets`、`path`、从那里加载的 `skills`、无法判断时的 `unknown`、关闭 scanner 的 Skills 同步也不会少 skill 时的 `turn_off_skills`，以及能用环境变量让工具跳过该文件夹时的 `skip_var`。`details` 的最后几行逐项描述同样的重叠。

### CI 示例

```bash
# Fail pipeline if doctor finds errors
skillshare doctor --json | jq -e '.summary.errors == 0'

# Extract warnings for notification
skillshare doctor --json | jq '[.checks[] | select(.status == "warning")]'
```

:::tip Web Dashboard
Web dashboard（`skillshare ui`）中 **Settings** 下的 **Health** 标签页显示与 `doctor --json` 相同的检查，按类别列出并带有过滤开关。被报告多次的检查（例如每个断开的链接各报告一次 bundled reference）只显示为一项；选中后可查看按文件分组的所有结果。该页面按检查而非结果计数，因此合计可能少于 `doctor` 的摘要。
:::

## 另请参阅

- [status](/docs/reference/commands/status) — 快速状态检查
- [sync](/docs/reference/commands/sync) — 修复同步问题
- [upgrade](/docs/reference/commands/upgrade) — 更新 CLI 和 skill
