---
sidebar_position: 4
---

# Tracked Repositories

使用 `--track` 安装的 Git 仓库，便于团队共享和轻松更新。

:::tip 什么情况下需要关心这个？
Tracked repos 是组织分发共享 Skill 的方式。使用 `--track` 安装一次，之后只需一条命令即可更新。变更会从维护者的仓库流向每一位团队成员。
:::

## 概览

Tracked repositories 是被克隆到你的 Source 中、并保留其 `.git` 目录的 Git 仓库。这带来以下能力：

- **团队共享**：所有人安装同一个仓库
- **轻松更新**：`skillshare update <name>` 会执行 git pull
- **版本控制**：追踪你当前所在的 commit

```mermaid
flowchart TD
    GH["GitHub: team/shared-skills"]
    SRC["Source: _team-skills/"]
    GH -->|"install --track"| SRC
```

---

## 普通 Skill 与 Tracked Repo 的对比

| 方面 | 普通 Skill | Tracked Repo |
|--------|---------------|--------------|
| Source | 复制到 Source | 保留 `.git` 克隆 |
| 更新方式 | `install --update` | `update <name>`（git pull） |
| 前缀 | 无 | `_` 前缀 |
| 嵌套 Skill | 扁平化 | 使用 `__` 扁平化 |

---

## 安装 Tracked Repo {#installing-a-tracked-repo}

```bash
skillshare install github.com/team/shared-skills --track
skillshare sync
```

**发生了什么：**
1. 仓库被克隆到 `~/.config/skillshare/skills/_team-shared-skills/`
2. 保留 `.git` 目录
3. 克隆目录会被加入受管理的 `.gitignore` 区块，使其保持本机专属，不会作为嵌套 Git 仓库被提交
4. 使用当前 install 阈值（`--threshold`，未指定时取 `audit.block_threshold`，再未设置时取 `audit.profile` 的级别）对整个仓库进行安全审计
5. 嵌套 Skill 会为 AI CLI 扁平化处理

如果发现的问题达到阈值，安装会被阻止，除非使用 `--force`。扫描无法运行时同样会被阻止，即使使用了 `--force`。被阻止时，skillshare 会自动移除已克隆的仓库；若清理失败，命令会报告确切路径以便手动清理。

带子目录的来源（例如 `github.com/team/shared-skills/skills/pdf`）只会 clone 该子目录（sparse checkout），仍然放在 `_team-shared-skills` 中。一个仓库只有一个被跟踪的文件夹，因此再跟踪同一仓库的第二个子目录会被拒绝：错误信息会说明如何不使用 `--track` 安装该 skill。`--track --force` 会用新的子目录替换现有 checkout，并警告被丢弃的是哪个子目录。若要从同一仓库保留多个 skill，请不使用 `--track` 安装，例如 `skillshare install team/shared-skills --skill pdf,docx`。

---

## 下划线前缀

Tracked repos 会以 `_` 为前缀，以便与普通 Skill 区分：

```
~/.config/skillshare/skills/
├── my-skill/           # 普通 Skill（无前缀）
├── code-review/        # 普通 Skill
└── _team-skills/       # Tracked Repo（下划线前缀）
```

文件夹名称取自所有者和仓库（`_<owner>-<repo>`），因此 `alice/skills` 和 `bob/skills` 会分别安装为 `_alice-skills` 和 `_bob-skills`，不会互相冲突。要换名称可以用 `--name`。之前安装的 repo 保留原来的名称。

用 `--into` 安装的 tracked repo 会放在文件夹里，例如 `devops/_team-skills/`。它仍然被视为一个 repo：其中的 Skill 会归在它下面，`status` 会统计这些 Skill，更新或卸载时使用 `devops/_team-skills` 这个名称。`_` 文件夹只有在是 git clone 得到的，或者位于第一层、缺少 Git 数据但仍被记录为 tracked 时，才算 tracked repo，因此像 `_drafts/` 或 `devops/_drafts/` 这样的普通文件夹仍是普通文件夹。

---

## 嵌套 Skill 与自动扁平化 {#nested-skills--auto-flattening}

Skill 仓库通常会把 Skill 组织在文件夹中。skillshare 会自动为 AI CLI 将其扁平化：

```
SOURCE                              TARGET
(your organization)                 (what AI CLI sees)
────────────────────────────────────────────────────────────
_team-skills/
├── frontend/
│   ├── react/          ───►   _team-skills__frontend__react/
│   └── vue/            ───►   _team-skills__frontend__vue/
├── backend/
│   └── api/            ───►   _team-skills__backend__api/
└── devops/
    └── deploy/         ───►   _team-skills__devops__deploy/

• Tracked repository names start with _ (local names can too)
• __ (double underscore) = path separator
```

### 为什么要自动扁平化？

| 优点 | 说明 |
|---------|-------------|
| **AI CLI 兼容性** | 大多数 AI CLI 期望 Skill 位于扁平目录中，而非嵌套文件夹 |
| **保留组织结构** | 在满足 CLI 要求的同时，在 Source 中保留逻辑上的文件夹结构 |
| **可追溯性** | 扁平化后的名称会显示来源路径（例如 `_team__frontend__react` → 来自 `_team/frontend/react/`） |
| **无需手动操作** | skillshare 在 Sync 过程中自动完成转换 |

**你负责组织，skillshare 负责适配。** 无论以何种文件夹结构编写 Skill，都能在任何地方正常工作。

:::tip
自动扁平化适用于**所有 Skill**，不仅限于 Tracked Repo。你也可以用文件夹组织自己的 Skill。参见 [Organize with Folders](/docs/understand/source-and-targets#organize-with-folders-auto-flattening)。
:::

Tracked Repo 中的 `.claude/skills/`、`.agents/skills/` 等目标目录通常存放 repo 中 Skill 的副本，因此 sync 会跳过它们。例外是 Skill 只位于根目录 `.agents/skills/` 的 repo：这些 Skill 会被发现，例如 `_psychopomp/.agents/skills/explainer-motion/` 会同步为 `_psychopomp__.agents__skills__explainer-motion`。

---

## 全新克隆后的重新水合（Rehydrating） {#rehydrating-after-a-fresh-clone}

Tracked repo 的克隆目录会被有意地被 Git 忽略，因为它们本身包含自己的 `.git` 目录。如果你在新机器上克隆或拉取 skillshare 的 Source 仓库，`.metadata.json` 可能已经声明了 Tracked Repo，而 `_team-skills/` 克隆目录仍然缺失。

运行不带参数的 install 即可根据元数据重新创建缺失的 Tracked Repo 克隆：

```bash
skillshare install
skillshare sync
```

在 Project mode 下，请运行：

```bash
skillshare install -p
skillshare sync -p
```

`status --json`、`check`、`update` 和 `doctor --json` 会报告缺少克隆或 `.git` 的 Tracked Repo，并建议运行 `skillshare install`，而不是默默忽略它们。

### 同步后缺少 `.git` 的文件 {#files-without-git}

Syncthing 之类的文件同步工具可能只把 Tracked Repo 的文件带到另一台机器，而没有带上 `.git`。此时同一条 `install` 命令会补上 Git 数据。它会将文件夹与 upstream（使用 `-p` 时为锁定文件中的 commit）比较并进行审计；除被忽略的文件、`.DS_Store` 等未跟踪的操作系统文件以及仓库根目录下未跟踪的 `.skillignore.local`（均原样保留）外，如果所有文件都一致，就会添加 `.git`，不重写仓库的任何文件。否则保持文件夹不变，并列出最多 20 个不一致的路径。`--force` 只能越过审计，不能越过这项比较。

如果文件不一致是因为它们同步自较旧的 commit，请在有 `.git` 的机器上运行 `skillshare update`，等同步完成后再次运行 `install`。如果仓库是从子目录安装的，不要让其文件与整个仓库一致，而应使用 `skillshare install <url>//<subdir> --track --name <name> --force` 重新安装。

---

## 更新 Tracked Repo

### 单个仓库

```bash
skillshare update _team-skills
skillshare sync
```

### 所有 Tracked Repo

```bash
skillshare update --all
skillshare sync
```

**发生了什么：**
```text
检查分支 → 隔离候选 → git pull → 审计 → 发布获批 commit
```

检出分支与所记录分支不同、或处于 detached HEAD 的仓库会被跳过：pull 会把 upstream 合并进该分支。参见 [update — 处理冲突](/docs/reference/commands/update#处理冲突)。

**更新过程中的安全行为：**
- 在隔离候选中拉取并审计；已有 target 链接继续读取正式 checkout。
- 保留 sparse-checkout 的选择范围和现有 integrity hashes。目标在候选内但不存在的 symlink 会被接受，例如根目录文件指向被 sparse checkout 排除的目录。指向候选之外，或因其他原因（例如循环）无法解析的 symlink 会作为扫描错误拒绝更新。指向候选之外或其 `.git` 文件夹的链接，即使指定 `--skip-audit` 也会拒绝更新，与首次安装相同。
- 阻止行为使用当前阈值（默认为 `audit.block_threshold`，未设置时取 `audit.profile` 的级别，或按命令覆盖的 `--threshold`/`-T`）。
- 在 TTY 模式下，`skillshare update` 会在发现达到阈值时提示确认；非 TTY 模式下默认拒绝候选。
- 拒绝候选或扫描出错时，正式 checkout 和 metadata 保持不变。`--force` 不能覆盖扫描错误；`--skip-audit` 禁用扫描。
- 审核通过后发布已审计的确切 commit，不再从上游拉取。发布并非多文件原子切换。

---

## 卸载

```bash
skillshare uninstall _team-skills
```

对于现有 checkout（包括指向 Git checkout 的链接）：

**发生了什么：**
1. 检查是否存在未提交的变更；若存在变更或无法读取 git status，则停止（可用 `--force` 覆盖）
2. 将目录移到回收站（保留 7 天）
3. 下一次 `sync` 会从 Target 中移除对应的符号链接

在 global mode 中，可以按名称明确移除没有 checkout 的追踪声明（路径不存在、普通文件夹或非 checkout 链接）。不会连接源，因此源不可访问时也适用。只移除记录及其审计接受记录，占用路径的内容和 `.gitignore` 不变，不检查 Git，也不移到回收站，无法通过 `trash restore` 撤销。请使用带 `_` 的规范名称或记录的完整路径，如 `skillshare uninstall devops/_team-skills -g`；简写可能选中现有 Skill 或文件夹。glob、`--all` 和 `--group` 不会选中没有 checkout 的声明。project mode 请参见[没有文件夹的 Skill](../reference/commands/uninstall.md#skills-without-a-folder)。

手动删除 checkout 会保留 global 声明。若想恢复而非移除声明，请在源可访问，且目标路径空闲或存有[缺少 `.git` 的仓库文件](/docs/understand/tracked-repositories#files-without-git)时运行 `skillshare install -g`。后续 `install` 或 reconcile 若遍历了声明路径上被跟随的非 checkout 链接，会将其规范化为普通记录（`Tracked=false`），此后普通卸载会把占用路径的内容移到回收站。普通文件夹、不存在的路径、未跟随或不可用的链接不会被这样规范化。

`unlink` 也会移除该链接名称及其下的安装记录、审计接受记录和 target 覆盖设置；链接目标不受影响。在 project mode 中，`config.yaml` 条目和 `skills.lock.json` 中的固定记录会保留，因此如果已声明 skill 的文件夹不存在，之后执行 `install -p` 可能会重新安装它，包括装进以同一名称链接的另一个文件夹。

---

## Project Mode

Tracked repo 在 Project mode 下同样可用。仓库会被克隆到 `.skillshare/skills/`，并加入 `.skillshare/.gitignore`（这样 Tracked Repo 自身的 Git 历史就不会与你项目的 Git 冲突）。项目日志（`.skillshare/logs/`）、回收站（`.skillshare/trash/`）、备份（`.skillshare/backups/`）和安装元数据（`.skillshare/skills/.metadata.json`）默认也会被忽略。

安装 Tracked Repo 会自动在 `.skillshare/config.yaml` 中记录 `tracked: true`，这样新加入的团队成员通过 `skillshare install -p` 就能得到正确的克隆行为：

```yaml
skills:
  - name: _team-shared-skills
    source: github.com/team/shared-skills
    tracked: true
```

```bash
# 将 Tracked Repo 安装到项目中
skillshare install github.com/team/shared-skills --track -p
skillshare sync

# 通过 git pull 更新
skillshare update team-skills -p
skillshare sync

# 强制更新（丢弃未提交的变更）
skillshare update team-skills -p --force

# 卸载
skillshare uninstall team-skills -p
```

**目录结构：**

```
<project-root>/
└── .skillshare/
    ├── .gitignore           # Contains: /logs/, /trash/, skills/.metadata.json, and skills/_team-skills
    └── skills/
        └── _team-skills/    # Tracked repo with .git/ preserved
            ├── .git/
            ├── frontend/ui/
            └── backend/api/
```

如果你有意要提交项目日志，可以在 `.skillshare/.gitignore` 中受管理区块之后追加 `!logs/` 和 `!logs/*.log`。

嵌套 Skill 的自动扁平化方式与 Global mode 相同 —— `_team-skills/frontend/ui` 在 Target 中会变成 `_team-skills__frontend__ui`。

---

## 自定义名称

```bash
skillshare install github.com/team/skills --track --name acme-skills
# Installed as: _acme-skills/
```

`--track --name` 的名称约束：
- 必须解析为以 `_` 开头的 Tracked Repo 目录名。
- 不能包含路径分隔符（`/`、`\`）或上级目录跳转（`..`）。
- 无效名称会在克隆前被拒绝。

---

## 分支追踪

你可以追踪仓库的特定分支：

```bash
skillshare install github.com/team/skills --track --branch frontend
```

Tracked Repo 会克隆并跟随指定的分支。通过 `skillshare update` 更新时，只要该分支处于检出状态，就会从该分支拉取；如果你把检出切换到其他分支，`update` 会跳过该仓库，直到你切换回来。不带 `--branch` 时，仓库会记录远程的默认分支。

如果要在多个分支上安装同一个仓库，请使用 `--name` 避免名称冲突：

```bash
skillshare install github.com/team/skills --track --branch frontend --name team-frontend
skillshare install github.com/team/skills --track --branch backend --name team-backend
```

分支参数在普通（非 Tracked）安装中同样可用：

```bash
skillshare install github.com/team/skills --branch develop --all
```

分支信息会被持久化到 Skill 元数据中，因此 `skillshare update` 和 `skillshare check` 会自动使用正确的分支。

如需可复现的安装，`--branch` 也接受 tag 或 commit SHA：

```bash
skillshare install github.com/team/skills --branch v1.2.0 --all
skillshare install github.com/team/skills --branch 8f14e45 --all
```

Tag 和 commit SHA 不能与 `--track` 组合使用：tracked 仓库从分支 pull，而 detached 的 checkout 没有可以 pull 的内容。请改用普通安装来固定 tag 或 SHA。

---

## 冲突检测

当多个 Skill 共享相同的 `name` 字段时，Sync 会检查在应用 `include`/`exclude` 过滤器后，它们是否会实际落到同一个 Target 上。

**过滤器隔离了冲突** —— 不会输出任何内容，这些 Skill 不会落到同一个 Target。

**冲突落到了同一个 Target** —— 需要处理的警告：

```
! 1 duplicate skill names detected; those skills sync under their full path name
  ui                              _team-a/ vs _team-b/
  Rename one of them (its folder and the name in its SKILL.md) or adjust include/exclude filters
```

两个 skill 仍会到达 target，分别是 `_team-a__ui` 和 `_team-b__ui`。

使用 `target_naming: prefixed` 时，tracked skill 也可能与已使用该前缀名称的 skill 冲突（`_alpha/prototype` 会变成 `alpha-prototype`）。tracked skill 不能在 `SKILL.md` 中改名，因此 Sync 会建议重命名另一个 skill，或用 `--name` 重新 track 该 repo。

**最佳实践** —— 为 Skill 命名空间化，或使用过滤器：

```yaml
# 选项 1：文件夹和 SKILL.md 中的名称一起改
name: team-a-ui

# Option 2: Route with filters (global config)
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]
```

```yaml
# Option 2: Route with filters (project config)
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

完整语法与示例参见 [Target Filters](/docs/reference/targets/configuration#include--exclude-target-filters)。

---

## 参见

- [install](/docs/reference/commands/install) — 使用 `--track` 安装
- [update](/docs/reference/commands/update) — 拉取最新变更
- [check](/docs/reference/commands/check) — 查看可用更新
- [Organization-Wide Skills](/docs/how-to/sharing/organization-sharing) — 团队共享指南
