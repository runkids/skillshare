---
sidebar_position: 3
---

# unlink

移除由 [`skillshare link`](./link.md) 创建的链接，或 skills Source 中任何第一层的链接。只有链接本身会移到 trash；它指向的文件夹会保留。

```bash
skillshare unlink _dev-skills              # 移除链接
skillshare unlink dev-skills               # 同一个链接（前导 _ 可省略）
skillshare unlink _team -p                 # 移除项目 Source 中的链接
skillshare unlink -- -local                # 结束选项解析，允许名称以 - 开头
```

## 何时使用

- 不再使用某个已链接的 checkout，但不动其中的文件
- 先移除链接，再以另一个名称重新链接

```text
$ skillshare unlink _dev-skills
✓ Unlinked _dev-skills → trash, kept 7 days; its target is untouched

Next
  skillshare sync                                remove its skills from your targets
  skillshare trash restore _dev-skills --global  undo
```

## 会发生什么

`unlink` 只把链接条目移到 trash，链接文件夹本身包含 `SKILL.md` 时也适用。当 `<name>` 不以 `_` 开头且 Source 中不存在同名条目时，`unlink` 会改匹配名为 `_<name>` 的第一层链接（已存在的同名条目优先）。仅 CLI 接受简写。仪表板只移除选中的链接。恢复时使用存储的名称，例如 `skillshare trash restore _dev`。trash 会把它列为 `link → <target>`，`skillshare trash restore <name>` 会重新创建链接（或 junction），绝不会变成目标的副本。之后执行 `skillshare sync`，就会把它的 skills 从 targets 中移除。 `unlink` 也会移除该链接名称及其下的安装记录、审计接受记录和 target 覆盖设置；链接目标不受影响。在 project mode 中，`config.yaml` 条目和 `skills.lock.json` 中的固定记录会保留，因此如果已声明 skill 的文件夹不存在，之后执行 `install -p` 可能会重新安装它，包括装进以同一名称链接的另一个文件夹。如需移除这类条目及其固定记录，请在以该名称链接另一个文件夹之前执行 `skillshare uninstall <name>/<skill> -p` 并确认；在脚本中请加上 `--force`，否则不会移除。如需重新链接同一个文件夹并保留其记录，请使用 `skillshare trash restore <name>`，不要使用 `link`。

如果链接移至 trash 后元数据清理失败，CLI 和 dashboard 会警告记录可能仍然存在。链接移除已完成：请在重新安装前解决元数据错误，不要重试移除已不存在的链接。

不是第一层链接的名称会被拒绝，所以它绝不会移除普通的 skill 或文件夹：

```text
$ skillshare unlink my-skill
✗ cannot unlink my-skill: my-skill is not a link
```

| 原因 | 成因 |
|--------|-------|
| `<name> not found in source` | Source 下没有这个名称的条目 |
| `<name> is not a link` | 该条目是普通目录或文件；请改用 [`uninstall`](./uninstall.md) |
| `"<name>" is not a first-level name` | 名称含有路径分隔符，或是 `.` / `..` |

在项目模式下，除非配置仍声明同名技能或跟踪仓库，否则解除链接时会移除相应的 `.gitignore` 托管规则。恢复链接时会重新添加该规则。

## 选项

| Flag | Description |
|------|-------------|
| `--project, -p` | Use project-level config in current directory |
| `--global, -g` | Use global config (`~/.config/skillshare`) |
| `--` | End options; allow a name starting with `-` |
| `--help, -h` | Show help |

## 另请参阅

- [link](./link.md) — 创建链接
- [trash](./trash.md) — 还原已移除的链接
- [Configuration — `follow_source_links`](../targets/configuration.md#follow_source_links) — 发现行为与经由链接的写入
