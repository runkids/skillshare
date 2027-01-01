---
sidebar_position: 3
---

# uninstall

从 source 目录中移除一个或多个 skills 或 tracked repositories。Skills 会被移动到 trash，保留 7 天后自动清理。

在这台机器上没有文件夹的 Skill 或 tracked repo 只会移除元数据；参见[没有文件夹的 Skill](#skills-without-a-folder)和[追踪仓库](#tracked-repositories)。

```bash
skillshare uninstall my-skill              # Remove a single skill
skillshare uninstall ./my-skill            # 仅移除 source 顶层的那个
skillshare uninstall a b c --force         # Remove multiple skills at once
skillshare uninstall --all                 # Remove all enabled skills
skillshare uninstall --group frontend      # Remove all skills in a group
skillshare uninstall team-repo             # Remove tracked repository (_ prefix optional)
```

使用 `./name` 时，source 顶层的文件夹 `name` 优先于 tracked repo `_name`。

## 何时使用

- 移除不再需要的 skills（它们会移动到 trash，保留 7 天）
- 清理不再使用的 tracked repository
- 一次性批量移除整个 group 的 skills
- 使用 `--all` 一次性移除**所有**已启用的 skills

```text
$ skillshare uninstall css-review
  frontend/css-review  ~/.config/skillshare/skills/frontend/css-review · 1 file
✓ Uninstall frontend/css-review → trash, kept 7 days

Next
  skillshare sync --global                      remove it from claude, cursor
  skillshare trash restore frontend/css-review  undo
```

## 会发生什么

```mermaid
flowchart TD
    TITLE["skillshare uninstall"]
    S1["1. Resolve targets"]
    S2["2. Pre-flight checks"]
    S3["3. Confirm and move to trash"]
    TITLE --> S1 --> S2 --> S3
```

source 中因此变空的文件夹也会一并移除，但 source 文件夹本身保留。

移除最后一个使用某个 [CLI 安装命令](./install.md#cli-skills)的 skill 时，这台电脑对该命令的同意也会一起撤回。恢复该 skill 后，`update` 会先询问，再运行命令。

## 选项

| Flag | Description |
|------|-------------|
| `--all` | Remove **all** enabled skills from source (requires confirmation) |
| `--group, -G <name>` | Remove all skills in a group (prefix match, repeatable) |
| `--force, -f` | Skip confirmation and ignore uncommitted changes |
| `--dry-run, -n` | Preview without making changes |
| `--project, -p` | Use project-level config in current directory |
| `--global, -g` | Use global config (`~/.config/skillshare`) |
| `--json` | 以 JSON 输出并跳过确认；有未提交变更的 tracked repositories 仍需要 `--force` |
| `--help, -h` | Show help |

## JSON 输出

```bash
skillshare uninstall my-skill another-skill --json
```

```json
{
  "removed": ["my-skill", "another-skill"],
  "failed": [],
  "skipped": 0,
  "dry_run": false,
  "duration": "0.089s"
}
```

可选的 `record_only` 数组是 `removed` 中没有 checkout、Skill 文件夹或 agent 文件、仅移除记录的名称子集。这些名称没有 trash 条目，无法通过 trash 撤销；其他成功移除的项目会移入 trash。`dry_run: true` 时，两个数组都表示计划操作，尚未移除任何内容。子集为空时会省略 `record_only`。 CLI uninstall 日志也使用可选的 `record_only` 子集；JSON 预览会在日志中加入 `dry_run: true`。

结合 `--dry-run` 进行预览：

```bash
skillshare uninstall --all --json --dry-run
```

无法解析的输入及其原因也会列入 `failed`，包括 dry-run 和没有任何输入可解析的请求。

所有 skill 都卸载失败时，命令以非零状态退出，`error` 字段列出每个 skill 及其原因；只有部分失败时，它们会连同原因列在 `failed` 中，命令以 0 退出。`uninstall agents --json` 只要有 agent 失败就以非零状态退出，把失败的名称列在 `failed`，并在 `error` 中给出每个的原因。JSON 输出在 project mode（`-p`）中同样可用。

## 移除多个

一条命令移除多个 skills：

```bash
skillshare uninstall alpha beta gamma --force
```

当某些 skills 找不到时，该命令会**跳过它们并给出警告**，然后继续移除其余的。只有当**所有**
指定的 skills 都无效时才会失败。

### Glob 模式

Skill 名称支持 glob 模式（`*`、`?`、`[...]`）用于批量移除：

```bash
skillshare uninstall "core-*"              # Remove all skills matching core-*
skillshare uninstall "test-?" --force      # Single-character wildcard
skillshare uninstall "core-*" "util-*"     # Multiple patterns
```

Glob 匹配不区分大小写：`"Core-*"` 会匹配 `core-auth`、`CORE-DB` 等。

完全相同的名称优先于模式。如果有名为 `b[2]` 和 `b2` 的 skill，`uninstall "b[2]"` 只会移除 `b[2]`。

:::note Top-level matching only
Glob 模式只匹配 source 文件夹中的**顶层目录名**。嵌套的 skills（例如 `frontend/react-hooks`）
不会被 `"react-*"` 匹配到——请使用 `--group frontend` 来定位某个子目录中的 skills。
:::

`--group` 会拒绝像 `_dev-skills` 这样[被跟随的 source link](../targets/configuration.md#follow_source_links)，因为它会把真实 checkout 中的所有 skills 都移走。移除链接条目请用 `skillshare unlink _dev-skills`，或按名称指定 skills（`skillshare uninstall _dev-skills/foo`）把它们从 checkout 移到 trash。

如果链接文件夹的根目录包含 `SKILL.md`，uninstall 会拒绝移除该根级 skill，因为移动它会移除链接，让所有嵌套 skills 也从列表中消失。请用 [`unlink`](./unlink.md) 只移除链接，checkout 保持不变。用多个名称、glob、`--group` 或 `--all` 同时选中其他 skill 时，这个根级 skill 会带警告被跳过（使用 `--json` 时列入 `failed`），其余照常 uninstall。

## 移除全部

使用 `--all` 一次性从 source 目录中移除所有已启用的 skills：

```bash
skillshare uninstall --all                 # Interactive confirmation
skillshare uninstall --all --force         # Skip confirmation
skillshare uninstall --all -n              # Preview what would be removed
```

`--all` 会保留在 source 自己的 `.skillignore` 或 `.skillignore.local` 中禁用的 skills，以及内部嵌套了这类 skill 的 skill；包含这类 skill 的 tracked repository 或被跟随的 source link 则会整个保留。仅被 tracked repository 自己的 `.skillignore` 隐藏的 skill，在该 repository 中还有其他已启用的 skill 时，会随 repository 一起移除。要移除保留下来的 tracked repository，请指定该 repository 的名称，而不是其中 skill 的名称。

`--all` 不能与 skill 名称或 `--group` 组合使用。

:::tip Shell glob 保护
不带引号运行 `skillshare uninstall *` 会导致你的 shell 将 `*` 展开为当前目录中的文件名。
skillshare 会检测到这一点，并建议改用 `--all`。请始终为通配符加上引号（`"*"`）或使用 `--all`。
:::

## Group 移除

当你 uninstall 一个包含子 skills 的目录时，skillshare 会自动将其检测为一个 **group**，
并在请求确认之前显示其路径和包含的 skill 数量：

```
  feature-radar  ~/.config/skillshare/skills/feature-radar · group, 5 skills
? Uninstall group feature-radar? moved to trash for 7 days   Yes   No
```

`--group` flag 使用**前缀匹配**移除某个目录下的所有 skills：

```bash
# Remove all skills under frontend/
skillshare uninstall --group frontend

# Also removes nested skills: frontend/react/hooks, frontend/vue/composables
skillshare uninstall --group frontend --force

# Preview what would be removed
skillshare uninstall --group frontend --dry-run
```

作为一个整体安装的文件夹，例如包含多个 skills 的本地文件夹（`skillshare install ./pack --into team`），除非其中包含 tracked repo，否则会算作一个项目。
`--group team` 会将 `team/pack` 列为一项，并连同其中所有内容一起移除；`skillshare trash restore team/pack` 可将其全部恢复。

当执行 group 移除（包括自动检测到的目录 group）时，每个被移除的成员在 `.metadata.json` 中的安装记录也会被移除；
在 project mode 下，还会从 `.skillshare/config.yaml` 的 `skills:` 列表中移除。

你可以将位置参数名称与 `--group` 组合使用，甚至可以多次使用 `-G`：

```bash
# Mix names and groups
skillshare uninstall standalone-skill -G frontend -G backend --force

# Duplicates are automatically deduplicated
skillshare uninstall frontend/hooks -G frontend --force  # hooks removed once
skillshare uninstall frontend frontend/hooks --force  # 只移除一次 frontend，包含其中的 hooks
```

## 插件 bundle 的 Skill

由已 unpack 的插件 bundle 拥有的 Skill，在该 bundle 仍列于 `bundles:` 时不能 uninstall，否则下一次 `skillshare plugin update` 会再次安装它。`--force` 无法绕过。命令会这样失败：

```text
skill "alpha" comes from unpacked plugin bundle "own-probe" and cannot be uninstalled; deselect it from the bundle with: skillshare plugin unpack <source> --name own-probe --skills <the skills to keep>
```

在 dashboard 中，这些 Skill 不显示 Uninstall；请改用 Plugins 页面上插件菜单里的 "Choose skills and MCP servers…"。API 以 `bundle_skill` 代码拒绝。

给出多个名称、glob、`--group` 或 `--all` 时，bundle 的 Skill 会带警告被跳过（使用 `--json` 时列入 `failed`），其余照常 uninstall。已用 `plugin remove` 移除 bundle 的 Skill 是普通 Skill，可以 uninstall。

## 没有文件夹的 Skill {#skills-without-a-folder}

Skill 可能有记录却没有文件夹，例如 `skillshare install` 无法连接其来源时。使用完整的记录路径（例如 `frontend/hooks`）运行 `skillshare uninstall <name>`，只会移除记录及其审计接受项。Skill 文件不会被删除，也不会移入 trash，因此无法用 `trash restore` 撤销。该路径下另有记录的 Skill（例如 `frontend/hooks/extra`）会保留。Glob、`--all` 和 `--group` 不会选中这些记录。

在 project mode 下，同一命令会移除 `.skillshare/config.yaml` 中的条目，以及 `.skillshare/skills.lock.json` 中的固定；即使该 Skill 或 tracked repo 从未在这台机器上安装过也一样。这两个文件是共享的，因此队友之后也不会再安装它。

如果你手动把 Skill 移到其他文件夹且没有改过内容，`uninstall` 可以用旧名称找到移动后的文件夹，并连同记录一起移入 trash。如果改过内容，则只移除记录，文件夹会保留。

## Tracked Repositories

对于现有 checkout（包括指向 Git checkout 的链接）：

- 检查是否有未提交的更改（使用 `--force` 覆盖）；选择仓库所在的文件夹或使用 `--all` 时也会检查，有更改时整个文件夹都会保留
- 当 skillshare 无法读取该仓库的 git status 时，以 `failed to check git status` 失败；批次中的其他项目仍会被移除，`--force` 会跳过此检查
- 自动从 `.gitignore` 中移除该条目
- Uninstall 时 `_` 前缀是可选的
- 用 `--into` 安装的 repo 以路径命名，例如 `devops/_team-skills`
- `--into` repo 最后一段的 `_` 也可以省略：`devops/team-skills` 会解析为 `devops/_team-skills`。输入路径上已有的 Skill 或文件夹优先；要移除 repo，请使用含 `_` 的完整路径。短名称匹配多个项目时会失败，必须指定完整路径。
- tracked repo 中的 Skill 或文件夹不能单独移除，加上 `--force` 也一样；命令会以 `inside a tracked repo; uninstall the repo instead` 失败。位于 followed source link 下的 Skill 仍可逐个移除

```bash
skillshare uninstall _team-skills        # With prefix
skillshare uninstall team-skills         # Without prefix (auto-detected)
skillshare uninstall _team-skills --force # Force remove with uncommitted changes
skillshare uninstall devops/_team-skills # 用 --into devops 安装的 repo
skillshare uninstall devops/team-skills  # 同一个 repo（除非此路径已存在）
```

- 在 global mode 中，可以按名称明确移除没有 checkout 的追踪声明（路径不存在、普通文件夹或非 checkout 链接）。不会连接源，因此源不可访问时也适用。只移除记录及其审计接受记录，占用路径的内容和 `.gitignore` 不变，不检查 Git，也不移到回收站，无法通过 `trash restore` 撤销。请使用带 `_` 的规范名称或记录的完整路径，如 `skillshare uninstall devops/_team-skills -g`；简写可能选中现有 Skill 或文件夹。glob、`--all` 和 `--group` 不会选中没有 checkout 的声明。project mode 请参见[没有文件夹的 Skill](#skills-without-a-folder)。

手动删除 checkout 会保留 global 声明。若想恢复而非移除声明，请在源可访问，且目标路径空闲或存有[缺少 `.git` 的仓库文件](/docs/understand/tracked-repositories#files-without-git)时运行 `skillshare install -g`。后续 `install` 或 reconcile 若遍历了声明路径上被跟随的非 checkout 链接，会将其规范化为普通记录（`Tracked=false`），此后普通卸载会把占用路径的内容移到回收站。普通文件夹、不存在的路径、未跟随或不可用的链接不会被这样规范化。

手动删除文件的 agent 或 tracked agent repo 也会保留记录，`install -g` 会把它装回来。`skillshare uninstall agents <name>`、`--group` 和 `--all` 也会移除这种记录，不会有任何内容移到 trash。只是同名的其他 agent 会保留。`--all` 会保留被 `.agentignore` 禁用的 agents 的记录。

## 示例

```bash
# Remove a single skill
skillshare uninstall my-skill

# Remove multiple skills
skillshare uninstall skill-a skill-b skill-c --force

# Remove all enabled skills
skillshare uninstall --all
skillshare uninstall --all --force
skillshare uninstall --all -n              # Preview

# Remove by group
skillshare uninstall --group frontend --force

# Preview removal
skillshare uninstall my-skill --dry-run
skillshare uninstall --group frontend -n

# Remove tracked repository
skillshare uninstall team-repo

# Mix names and groups
skillshare uninstall my-skill -G frontend --force
```

## 安全性

被 uninstall 的 skills 会被**移动到 trash**，而不是永久删除：

- **位置：**`~/.local/share/skillshare/trash/`（global）或 `.skillshare/trash/`（project）
- **保留期：**7 天，之后自动清理
- **重新安装提示：**如果该 skill 是从远程来源安装的，会显示重新安装命令
- **恢复：**使用 `skillshare trash restore <name>` 从 trash 恢复

单个 skill（详细模式）：

```
  my-skill  ~/.config/skillshare/skills/my-skill · 2 files
✓ Uninstall my-skill → trash, kept 7 days

Next
  skillshare sync --global                          remove it from claude, cursor
  skillshare trash restore my-skill                 undo
  skillshare install github.com/user/repo/my-skill  reinstall it later
```

多个 skills（批量）：

```
Failed
✗ bad-skill  failed to move to trash: ...

Removed
✓ pdf       skill
✓ tdd       skill
✓ security  group, 2 skills

! Uninstalled 3, 1 failed · 0.1s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

大批量操作会使用精简格式：

```
Failed
✗ bad-a     failed to move to trash: permission denied
✗ bad-b     failed to move to trash: permission denied

Removed
✓ 920 uninstalled

! Uninstalled 920, 2 failed · 1.2s

Next
  skillshare sync --global  remove them from claude, cursor
  skillshare trash list     restore any of them within 7 days
```

要恢复一个不小心 uninstall 的 skill：

```bash
skillshare trash list                  # See what's in trash
skillshare trash restore my-skill      # Restore to source
skillshare sync                        # Sync back to targets
```

## Uninstall 之后

运行 `skillshare sync` 从所有 targets 中移除该 skill：

```bash
skillshare uninstall old-skill
skillshare sync  # Remove from Claude, Pi, etc.
```

## Project Mode

从项目的 `.skillshare/skills/` 中 uninstall skills 或 tracked repos：

```bash
skillshare uninstall my-skill -p                  # Remove a skill
skillshare uninstall a b c -p -f                  # Remove multiple skills
skillshare uninstall --all -p -f                   # Remove all enabled project skills
skillshare uninstall --group frontend -p -f        # Remove a group
skillshare uninstall team-skills -p                # Tracked repo (_ prefix optional)
```

在 project mode 下，uninstall 会：
- 将 skill 目录移动到 `.skillshare/trash/`（保留 7 天）
- 从 `.skillshare/config.yaml` 的 `skills:` 列表中移除该 skill 的条目（对于远程 skills）
- 从 `.skillshare/.gitignore` 中移除该条目（对于远程/tracked skills）
- 从 `.skillshare/skills.lock.json` 中移除该 skill 的固定（对于 group，则移除其下的所有固定）
- 对于 tracked repos：检查是否有未提交的更改，并在无法读取 git status 时失败（使用 `--force` 可同时覆盖两者）
- `_` 前缀是可选的——会自动检测
- 用 `--into` 安装的 repo 与 global mode 相同：`devops/team-skills -p` 会解析为 `devops/_team-skills`，tracked repo 中的 Skill 或文件夹不能单独移除

```bash
skillshare uninstall pdf -p
skillshare sync
git add .skillshare/ && git commit -m "Remove pdf skill"
```

## Agent 支持

使用 `uninstall agents` 来 uninstall agents 而非 skills：

```bash
skillshare uninstall agents tutor              # Remove an agent
skillshare uninstall agents tutor reviewer -f  # Remove multiple agents
skillshare uninstall agents _team-agents       # Remove a tracked agent repo
skillshare uninstall agents --all              # Remove all agents
```

Agent uninstall 遵循与 skills 相同的移入 trash 并保留的行为（移动到 trash，保留 7 天）。`--all` 会保留被 `.agentignore` 禁用的 agents；要删除它们，请指定名称或使用 `--group`。指定 agent 的路径（`archive/reviewer`）或 flat name 时，会选中该 agent，即使它已被禁用；两者都匹配时，路径优先；多个 agents 共用同一个 agent 名称时，只写名称会优先选中已启用的那个。

在 project 中，这也会把该 agent 从 `config.yaml` 的 `agents:` 和 `agents.lock.json` 中移除，即使它的文件不在你的机器上。提交这两个文件，队友就不会再得到它。

tracked agent repo 会整个删除，因此请指定 repo 名称（`_team-agents`，`_` 可省略）。不能单独删除 repo 中的某个 agent，也不能用 `--group` 指定 repo 内的子文件夹。与 skills 相同，有未提交更改的 repo 需要 `--force`；只用 `--json` 不会跳过这项检查。只要 tracked repo 中有一个已启用的 agent，`--all` 就会删除整个 repo，包括其中被禁用的 agents；没有已启用 agent 的 repo 会保留。
背景信息参见 [Agents](/docs/understand/agents)。

## 另请参阅

- [install](/docs/reference/commands/install) — 安装 skills
- [list](/docs/reference/commands/list) — 列出已安装的 skills
- [trash](/docs/reference/commands/trash) — 管理已删除到 trash 的 skills
- [Project Skills](/docs/understand/project-skills) — Project mode 概念
- [Agents](/docs/understand/agents) — Agent 概念
