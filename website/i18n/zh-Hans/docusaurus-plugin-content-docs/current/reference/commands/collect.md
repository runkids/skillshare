---
sidebar_position: 1
---

# collect

将本地 skills 或 agents 从 targets 收集回 source。

```bash
skillshare collect claude           # 从指定 target 收集
skillshare collect --all            # 从所有 targets 收集
skillshare collect claude --dry-run # 预览
skillshare collect agents claude    # 收集 agents 而不是 skills
```

## 何时使用

当你直接在 target 目录中创建或编辑了资源，并希望将它们拉回 source of truth 时，使用 `collect`：

1. 将它们添加到你的 source 以便共享
2. 将它们同步到其他 AI CLI
3. 用 git 备份它们

示例：

- Skills：`~/.claude/skills/my-skill/`
- Agents：`~/.claude/agents/tutor.md`

技能文件夹必须包含 `SKILL.md`；目标中的其他文件夹（如临时目录）不会被 collect。指向 Source 之外、并非 skillshare 创建的技能的链接（例如其他工具安装的）会留给该工具，同样不会被 collect。`diff` 和仪表板会将其列为 **From another tool**。将目标从 copy 模式切换到 merge 模式后，即使尚未执行下一次 `sync`，或对应的技能已不在 Source 中，skillshare 创建的未编辑副本也不会被 collect。因 `target_naming: prefixed` 而被改写 `name:` 的副本视为已编辑：先运行 `sync` 会移除它及其修改，除非 Source 有同名技能或链接不可用。文件夹名称在 Source 根目录的 `.skillignore` 或 `.skillignore.local` 中[已禁用](/docs/reference/commands/enable)的技能不会被 collect，即使使用 `--force`。[Target 命名](/docs/understand/sync-modes#target-naming)为 `standard` 或 `prefixed` 时，无法从目标文件夹的名称识别出按路径禁用的嵌套技能（如 `frontend/foo`），因此本地的 `foo` 仍会作为单独的技能被 collect。在 agents source 的 `.agentignore` 或 `.agentignore.local` 中禁用的 agent 同样不会被 collect。

Collect 会逐层搜索子文件夹，找到技能后就不再深入。例如，`mlops/axolotl` 会以 `mlops__axolotl` 的名称复制到源目录。如果同一目标中的两个路径生成相同的名称，该目标的扫描会失败。请重命名其中一个文件夹后重试。

## 会发生什么

```mermaid
flowchart TD
    CMD["skillshare collect claude"]
    FIND["1. Find local items in target"]
    CONFIRM["2. Confirm collection"]
    COPY["3. Copy to source"]
    CMD --> FIND --> CONFIRM --> COPY
```

:::tip
在收集过程中会自动排除 `.git/` 目录。如果你直接把某个 skill 仓库 git clone 到了 target 目录中，只有 skill 内容会被复制——仓库元数据会被保留在原处。
:::

## 选项

| 标志 | 描述 |
|------|-------------|
| `--all, -a` | 从所有 targets 收集 |
| `--force, -f` | 覆盖 source 中已存在的项目并跳过确认 |
| `--dry-run, -n` | 预览而不做任何更改 |
| `--json` | 输出 JSON 并跳过确认；source 中已存在的项目仍需 `--force` 才能覆盖 |

## JSON 输出

```bash
skillshare collect claude --json
```

```json
{
  "pulled": ["new-skill", "another-skill"],
  "skipped": [],
  "failed": {},
  "dry_run": false,
  "duration": "0.123s"
}
```

无法读取的 target（例如 skill 文件夹的位置是一个文件）会按 target 名称列在 `scan_errors` 中；所有 target 都能读取时不会输出该字段。其他 target 仍会继续收集。

结合 `--dry-run` 预览而不做更改：

```bash
skillshare collect claude --json --dry-run
skillshare collect -p --json
skillshare collect -p agents --json
```

## 示例输出

```bash
$ skillshare collect claude
Local skills in targets
  another-skill  claude · ~/.claude/skills/another-skill
  new-skill      claude · ~/.claude/skills/new-skill
? Collect these skills to source? [y/N] y

✓ another-skill  copied to source
✓ new-skill      copied to source

✓ Collected 2 skills · 0.1s

Next
  skillshare sync    link them into every target
  skillshare commit  save them in git
```

## 失败时的行为

只要有 target 无法读取，或有项目复制失败，无论是否使用 `--json`，`collect` 都会以状态码 1 退出。被跳过的项目不算失败。

复制失败时，source 保持原样：新项目不会留下任何内容，使用 `--force` 时也会保留现有项目。解决问题后重新运行 `collect` 即可。

## 处理冲突 {#handling-conflicts}

如果某个项目已经存在于 source 中，默认情况下收集会跳过它：

```bash
$ skillshare collect claude
Local skills in targets
  my-skill  claude · ~/.claude/skills/my-skill
? Collect these skills to source? [y/N] y

! my-skill  already exists in source · use --force to overwrite

! Collected 0 skills, 1 skipped · 0.0s

# 要覆盖：
$ skillshare collect claude --force

$ skillshare collect agents claude
Local agents in targets
  tutor.md  claude · ~/.claude/agents/tutor.md
? Collect these agents to source? [y/N] y

! tutor.md  already exists in source · use --force to overwrite

! Collected 0 agents, 1 skipped · 0.0s
```

如果 source 中的文件夹是分组（自身没有 `SKILL.md`、用来存放 skills 的文件夹），或是内含 target 副本所没有的 skills 的 skill，替换该文件夹可能会删除其中的 skills，因此即使使用 `--force`，`collect` 也会跳过。如仍要收集，请在 target 中重命名该 skill 的文件夹，并把其 `SKILL.md` 中的 `name:` 改成相同的名称。

如果多个 targets 中有同名项目，`collect --all` 会收集按名称排序的第一个 target 中的版本，并跳过其余版本，无论是否使用 `--force`。

要使用其他 target 中的版本，请指定该 target 进行收集，例如 `skillshare collect cursor`（agents 使用 `skillshare collect agents cursor`）。如果 source 中已有同名项目，请加上 `--force`。

## 工作流

在 target 中创建 skill 后的典型工作流：

```bash
# 1. 在 Claude 中创建 skill
# （编辑 ~/.claude/skills/my-new-skill/SKILL.md）

# 2. 收集到 source
skillshare collect claude

# 3. 同步到所有其他 targets
skillshare sync

# 4. 提交到 git（可选）
skillshare push -m "Add my-new-skill"
```

对于 agents，使用专门的 collect/sync 组合：

```bash
skillshare collect agents claude
skillshare sync agents
```

## 另请参阅

- [sync](/docs/reference/commands/sync) — 从 source 同步到 targets
- [diff](/docs/reference/commands/diff) — 查看仅存在于本地的 skills
- [push](/docs/reference/commands/push) — 推送到 git remote
