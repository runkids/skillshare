---
sidebar_position: 2
---

# Common Errors

错误信息与对应的解决方式。

## Config Errors

### `config not found: run 'skillshare init' first`

**原因：** 不存在配置文件。

**解决方式：**
```bash
skillshare init
```

如果想使用自定义路径，加上 `--source`：
```bash
skillshare init --source ~/my-skills
```

---

### `relative source folder in <config.yaml> (...)` {#relative-source-folder}

**原因：** 全局 `config.yaml` 中有来源文件夹是相对路径。在不同文件夹运行 `skillshare` 时，它会指向不同的位置，甚至是另一个仓库的 `skills/`。v0.38.9 及更早版本的 `init --source ./skills` 会保存这种路径，agents 文件夹也是如此。在你改好之前，`sync`、`install` 等会用到来源文件夹的命令都会停止，dashboard 也无法启动。

**解决方式：** 打开消息中指出的文件，把列出的每个路径改为绝对路径，或以 `~/` 开头的路径。原来的相对路径，是从当初运行 `init` 的文件夹算起。修改后运行 `skillshare sync`。

使用 `symlink` 模式时，`sync` 可能仍会失败并显示 `too many levels of symbolic links`。请删除消息中指出的链接（例如 `~/.claude/skills`），再同步一次。

```yaml
# 错误：取决于当前所在的文件夹
sources:
  skills: ./skills
  agents: agents

# 正确
sources:
  skills: ~/dotfiles/skills
  agents: ~/dotfiles/agents
```

---

### `failed to load project config: ...`

**原因：** `.skillshare/config.yaml` 存在，但无法解析（YAML 格式错误、类型不对等）。变更类命令（`uninstall`、`new`、`enable`/`disable`、`check`）在这种状态下会拒绝执行，以避免在你使用自定义 `sources` 配置时不小心动到默认的 `.skillshare/skills/` 目录。

**解决方式：** 修正 YAML 后重新执行命令。常见问题：

```yaml
# 错误 — targets 必须是 list
targets: {}

# 正确
targets: []
```

```yaml
# 错误 — skills 必须是 list
skills: my-skill

# 正确
skills:
  - name: my-skill
    source: github.com/org/my-skill
```

用任何 YAML 检查工具验证该文件，或者如果有备份，可暂时从 `.skillshare/backups/` 还原。

---

### `target "<name>": skills target path X overlaps skills source Y`

**原因：** 你的 `sources.skills` 解析出来的目录与某个 Target 的 skills 路径相同（或两者互相包含）。例如同时设置 `sources.skills: .claude/skills` 和一个 `claude` Target——两者都指向 `.claude/skills/`。如果没有这项检查，`sync --force` 会把 Source 误认为 Target 目录并删除其内容。

**解决方式：** 选择一个不会与任何 Target 重叠的 Source 路径。常见的安全选择：

```yaml
# 与项目文件放在一起
sources:
  skills: ./docs/skills

# 保留在 .skillshare/ 下（默认值 — 直接移除 sources 键即可）
```

同样的检查也适用于 `sources.agents` 与 Agent Target 路径之间。

---

### `target folder X is the same folder as the source Y`

**原因：** Target 文件夹和 Source 在磁盘上是同一个文件夹，通常是因为 Source 是指向它的 symlink。替换其中的条目会删掉唯一的一份，所以 `sync` 会在改动该 Target 之前停下，加上 `--force` 或 `--dry-run` 也一样。在 symlink 模式下，其中一个文件夹位于另一个里面时也会停下（`target folder X overlaps the source Y`）。这项检查涵盖 Skill、Agent 和 Extras，全局与项目模式都适用。

**解决方式：** 让 Source 有自己的文件夹：把 Source 的链接换成真正的文件夹，再把文件移进去。如果想让工具照原样读取它的文件夹，请改用 `skillshare target remove <name>` 移除该 Target；Extras 则用 `skillshare extras remove <name>`。

`target entry X holds the source of that skill` 和 `target file X is the same file as the source Y` 是同一个问题，只是发生在单个 Skill 或单个文件。

---

### `source entry X links into the target folder Y`

**原因：** 在 symlink 模式下，`sync` 会把整个 Target 文件夹换成指向 Source 的链接。Source 里有个条目是链接，指向该文件夹里的内容，那些文件会跟着被删除。

**解决方式：** 把 Source 里的链接换成它指向的文件，或让该 Target 改用 `merge` 或 `copy` 模式。

使用 extension 时出现的 `X is the source file itself, which the converted file would overwrite` 解决方式相同：把链接换成真正的文件。如果 Target 文件夹本身就是链接，请删除那个链接。

---

## Target Errors

### `invalid path: path does not exist`

**原因：** skills 目录尚不存在。

**解决方式：**
```bash
mkdir -p ~/.myapp/skills
skillshare target add myapp ~/.myapp/skills
```

### `path doesn't end with 'skills' or 'skill'`

**原因：** 提示路径不符合惯例的警告。

**解决方式：** 这只是警告，不是错误。如果路径是刻意这样设置的，可以继续；或者修正它：
```bash
skillshare target add myapp ~/.myapp/skills  # 建议做法
```

### 目标目录中已有文件

**原因：** Target 中已有文件，可能会被覆盖。

**解决方式：**
```bash
skillshare backup
skillshare sync
```

---

## Sync Errors

### `deleting a symlinked target removed source files`

**原因：** 你在 symlink 模式下对某个 Target 执行了 `rm -rf`。

**解决方式：**
```bash
# 如果已初始化 git
cd ~/.config/skillshare/skills
git checkout -- .
```

`skillshare restore` 无法找回这些文件：它写入的是 target 文件夹而不是 source，而 symlink 模式的 Target 只是一个链接，所以 `backup` 不会为它保存任何内容。只有 Git 能保护 source 免受这种删除；trash 保留的是 skillshare 自己移除的内容（例如 `uninstall` 或 `update --prune`），不包括手动或通过链接删除的内容。

**预防方式：** 用 `skillshare target remove` 取代手动删除。

### `sync` keeps showing the same changes {#sync-keeps-showing-the-same-changes}

**原因：** 两个 Target 以不同的 `include`/`exclude` 过滤器、`mode` 或 `target_naming` 设置（两个 target 都用 `symlink` 模式时，会直接链接整个文件夹，筛选与命名都不影响）把 skills 同步到同一个文件夹。每次 sync 都会按其中一个 Target 的设置重写文件夹，抵消另一个 Target 的结果（加入或移除被过滤的 skills、改名，或在链接与副本之间切换），所以这个文件夹永远无法稳定下来。`sync` 会指出是哪两个 Target：

```
! codex and universal sync skills to ~/.agents/skills with different settings, so each sync undoes the other
  keep one: skillshare target codex --skills=false
```

**解决方式：** 只让其中一个 Target 写入这个文件夹，并为另一个 Target 关闭 skills。它的 agents、MCP servers 和 instructions 仍然由 skillshare 管理，对应的工具也仍会读取共享文件夹里的 skills：

```bash
skillshare target codex --skills=false --dry-run
skillshare target codex --skills=false
```

在仪表板中，**Sync** 页面会显示同样的警告，并提供一个按钮，用来停止为该 Target 同步 skills。让两个 Target 使用相同的过滤器、mode 和 target naming 也同样可行。

如果其中一个是未声明 skills 的已注册项目的 target，它不写入任何内容，但每次 sync 仍会 prune 该文件夹，因此 `sync` 会改为说明这一点，解决方法是停止其他 target：

```
! app@claude syncs no skills to ~/work/app/.claude/skills, so each sync prunes what mine links there
  keep one: skillshare target mine --skills=false
```

已注册项目的 target（`<project>@<tool>`）没有单独的 skills 开关，因为项目的 skills 设置作用于它的所有 target。此时命令只会把该工具从项目中移除：`skillshare project edit <root> --target <其余工具>`；如果它是项目唯一的 target，则为 `skillshare project edit <root> --no-skills`。

### `sync seems stuck or slow`

**原因：** skills 目录中有大文件。

**解决方式：** 加上忽略规则：
```yaml
# ~/.config/skillshare/config.yaml
ignore:
  - "**/.DS_Store"
  - "**/.git/**"
  - "**/node_modules/**"
```

### `no space left on device` / `ENOSPC` during sync

**原因：** 有东西把卷占满了。先检查 backup 目录，再检查你的 Source。

**解决方式：**
```bash
df -h ~                                     # 确认卷已满
du -sh ~/.local/share/skillshare/backups    # backup 用量
du -sh ~/.config/skillshare/skills          # Source 用量
```

如果 backup 占用很大，就清理它——保留策略会在每次 `sync` 后自动运行，但如果目录在此之前就已经变大，也可以手动清理：

```bash
skillshare backup --cleanup --dry-run   # 预览
skillshare backup --cleanup
```

如果卷被钉在 100% 满，`rm` 可能会因为 "Permission denied" 而失败，直到腾出一点空间为止。先删掉一个大文件，再执行清理。

如果是 **Source** 太大，问题往往出在 skills 内部的产物文件。backup 不会复制这些内容（symlink 的 skills 会被跳过），但处于 copy 模式的每个 Target 都会复制。请把运行时缓存、模型权重、浏览器 profile 移到 skill 目录之外，或用 `ignore:` 排除它们。

关于 backup 范围与 `.gitignore`、`ignore:` 的差异，参见 [Backups & Disk Space](/docs/reference/commands/backup#backups--disk-space)。

---

### `the managed block of <source> in <target> was edited by hand`

先把需要保留的修改复制到源文件，再从目标文件移除整个区块（包括首尾标记），然后重新同步。

## Extras Errors {#extras-errors}

这些错误来自 `prepend` 或 `append` 模式的单文件 extra，这两种模式把 source 的内容放在 target 文件的受管区块中。参见[单文件 extra](/docs/reference/commands/extras#single-file-extras)。

### `the managed block of <source> in <target> was edited by hand`

**原因：** 区块标记之间的文字与 skillshare 写入的内容不再一致。在 `prepend` 和 `append` 模式下，sync 会停止，而不是覆盖你的修改。如果 target 是 symlink，切换到其他模式后 sync 也会停止，因为备份只能保存链接本身。

**解决方式：** 要保留修改，请把它复制到 source 文件。然后从 target 中删除整个区块（包括两个标记），再次 sync。这种做法在所有模式下都适用。

对于 target 处于 `prepend` 或 `append` 模式的共享 `AGENTS.md`，控制台的 **AGENTS.md** 标签页可以替你完成：**采用修改** 把修改写入共享文件，**撤销修改** 则丢弃它（在项目中为 **把区块收进 …** 和 **用 … 重写区块**）。如果你已经用 CLI 或在 config 中切换了模式，请先用同样的方式切换回来：

```bash
skillshare extras <name> --mode append --target <path>   # 或 prepend
```

### `<target> has a damaged managed block`

**原因：** 某个区块标记被手动删除或改动，例如结束标记 `<!-- /skillshare:extra -->` 被删掉了。skillshare 无法区分区块和你自己的内容，因此该 target 的 sync、模式切换和恢复都会停止。

**解决方式：** 把缺少的标记补回去，或删除整个区块（包括开始标记），然后再次 sync。

### `<target> ends inside an open code fence`

**原因：** target 文件结束于一个未闭合的 Markdown 代码块内（有一行 ```` ``` ```` 没有配对）。在其后追加的区块会被当作代码。

**解决方式：** 闭合 target 文件中的代码块，或对该 target 使用 `prepend`。

### `<source> has lines that read as skillshare block markers`

**原因：** source 文件中有一行看起来像区块标记，例如代码块之外的 `<!-- /skillshare:extra -->`。写入区块后，它会让区块提前结束。

**解决方式：** 把示例放进围栏代码块，或修改该行。

---

## Git Errors

### `Could not read from remote repository`

**原因：** SSH key 未设置，或远程仓库地址不正确。

**解决方式：**
```bash
# 检查 SSH 访问权限
ssh -T git@github.com

# 如果没有设置 SSH，改用 HTTPS
git -C ~/.config/skillshare/skills remote set-url origin https://github.com/you/my-skills.git

# 或设置 SSH key
ssh-keygen -t ed25519 -C "you@example.com"
# 然后前往 GitHub → Settings → SSH keys 添加该公钥
```

### `Remote may have newer changes`

**原因：** 远程仓库比本地领先。

**解决方式：**
```bash
skillshare pull   # 先取得远程变更
skillshare push   # 现在可以 push 了
```

### `local changes must be pushed or stashed before pulling`

源仓库有尚未提交的更改。检查后运行 `skillshare push`，再重试 `skillshare pull`。若只想保留在本机，请在 CLI 显示的仓库中运行 `git stash -u`，拉取后在同一仓库运行 `git stash pop`。

### `pull stopped: this machine and the remote both changed ...`

**原因：** 同一个文件在两台机器上都被编辑过。`pull` 已撤销合并，所以仓库没有变化。只有 `.metadata.json` 冲突时不会出现这个错误，它会被自动解决。

**解决方式：**
```bash
cd ~/.config/skillshare/skills
git pull --no-rebase          # 重新合并并保留冲突
# 编辑冲突文件
git add .
git commit --no-edit
skillshare push
skillshare sync
```

### `Git had no identity`

**原因：** `skillshare init` 创建 source repo 时，git 没有 `user.name` / `user.email`。skillshare 把兜底值（`skillshare@local`）写进该 repo 自己的配置，让 commit 能正常进行。repo 的配置优先于 `git config --global`，所以之后设置 global 身份并不会取代它。

你自己创建的 repo 不会被改动：skillshare 只在那一次初始 commit 使用兜底值。

**解决方式：** 在该 repo 设置你的身份（路径以消息打印的为准，以下是默认值）：
```bash
git -C ~/.config/skillshare/skills config user.name "Your Name"
git -C ~/.config/skillshare/skills config user.email "you@example.com"
```

或删除 repo 内的配置，改用 global 身份：`git -C ~/.config/skillshare/skills config --unset user.name`（`user.email` 同理）。

### `Git root mismatch`

**原因：** `config.yaml` 中的 `git_root` 指向一个没有 git 仓库的 scope 目录，而另一个 scope 目录却有。这会发生在你编辑 `config.yaml` 中的 `git_root` 时，或者你对一个已经位于另一个仓库之内的目录（例如现有仓库在 `root` 时的 `skills`）运行 `skillshare init --git-root <scope>` 时：该命令不会在其中创建新仓库。切换 scope 的意思是「开始为另一个目录建立版本控制」，而不是「搬移既有的历史记录」。参见 [`git_root`](/docs/reference/targets/configuration#git-root)。

**解决方式：** 把 `git_root` 改回去以保留历史，或建立全新仓库：
```bash
# 继续使用既有仓库，保留历史：把 config.yaml 的 git_root 改回去
#   git_root: <scope-that-has-the-repo>

# 或在配置的 scope 上建立全新仓库（不保留历史）
skillshare init --git-root <scope>
```

当该 scope 目录位于另一个仓库之内时，错误信息不会给出 `skillshare init` 选项。要在那里建立全新仓库，请在 init 命令之前先运行 `git init "<scope-dir>"`；参见 [init 之后更改 scope](/docs/reference/targets/configuration#git-root)，其中也说明了所需的 Git 身份。

### `tracked repository clone is missing`

**原因：** 某个 tracked repo 已记录在 `.metadata.json` 中，但对应的克隆目录（例如 `skills/_team-skills/`）在本地却不存在。这常发生在你把 skillshare 的 Source 仓库克隆到新机器之后，因为 tracked repo 的目录会被有意列入受管理的 `.gitignore` 区块中。

**解决方式：** 从 metadata 重新还原缺失的 tracked repo 克隆：
```bash
skillshare install
skillshare sync
```

在 Project mode 下：
```bash
skillshare install -p
skillshare sync -p
```

`status --json`、`check`、`update` 和 `doctor --json` 都会报告这种状态，并建议执行 `skillshare install`。

手动删除 global checkout 会保留声明和审计接受记录。只有需要恢复且源可访问，目标路径空闲或存有[缺少 `.git` 的仓库文件](#tracked-files-without-git)时才进行恢复。若要直接移除声明，即使源不可访问也可以运行：

```bash
skillshare uninstall _team-skills -g
```

当普通文件夹或非 checkout 链接占用路径时，请使用带 `_` 的完整规范记录名称（如 `devops/_team-skills`）。只要追踪声明仍然存在，就只移除元数据，占用路径的内容和 `.gitignore` 不变，也没有可恢复的回收站条目。`install` 或其他 reconcile 遍历该被跟随的非 checkout 链接后，它会成为普通记录，普通卸载会把占用路径的内容移到回收站。参见 [uninstall](../reference/commands/uninstall.md#tracked-repositories)。

### `files are here, Git data (.git) is missing` {#tracked-files-without-git}

**原因：** 某个 tracked repo 的文件在这台机器上，但没有 `.git`，通常是因为 Syncthing 之类的文件同步工具只复制了文件。

**解决方式：** 运行 `skillshare install -g`，在项目中运行 `skillshare install -p`。如果文件与 upstream 一致，就会添加 `.git`，不重写任何文件。

如果因 `files differ from upstream: ...` 而停止，则没有任何内容被更改。让列出的文件与 upstream 一致后再次运行。如果仓库是从子目录安装的，不要让其文件与整个仓库一致，而应使用 `skillshare install <url>//<subdir> --track --name <name> --force` 重新安装。参见[同步后缺少 `.git` 的文件](../understand/tracked-repositories.md#files-without-git)。

### `nested git repositories must be disabled first`

**原因：** 在 `git_root` 所选的文件夹中，某个未被 Git 忽略的子目录（例如手动 clone 的 skill）自带 `.git`。Git 会把它当成一个**空的 submodule** 上传，导致其中的文件被悄悄丢弃，因此在每个嵌套仓库被停用之前，`commit`/`push` 会中止。用 `--track` 安装的 track 仓库会列在受管理的 `.gitignore` 区块中，因此除非已经提交过，否则会被跳过。在 `.gitmodules` 中声明的 submodule 也会被跳过。

**解决方式：**
```bash
# 停用每个被报告的嵌套仓库（可逆——改回名字即可重新启用）
mv <git root>/<dir>/.git <git root>/<dir>/.git.disabled
```
也可以在 Web UI 的 Git Sync 页面上一键停用。skillshare 也会自动把 `config.yaml` 排除在 root-scope 仓库之外（因为它包含机器专属的路径）。

### `refusing to commit: this would delete N file(s)` {#source-moved-out-of-git}

**原因：** 你把某个 Source（skills、agents、extras，或 `sources.mcp` 指向的 `mcp.yaml`）移到了 Git 仓库之外。Git 会认为原来的文件已被删除，因此提交会把它们从仓库中移除，其他机器下次 `pull` 时也会失去这些文件。`commit` 和 `push` 会在暂存任何内容之前中止，在已有设置上运行的 `init --remote` 会跳过提交。

**解决方式：** 如果要继续在这里备份，请把它移回原处（如果原处留有链接，请替换它）；如果改过它在 `config.yaml` 中的路径，也请恢复。如果不再在这里备份，请运行错误消息最后显示的两条命令。如果原处留有链接，`push` 会上传它，因此请先把错误消息指出的路径加入 `.gitignore`（末尾不带斜杠），并运行其中显示的 `git rm -r --cached` 命令。`git commit -a` 还会提交已跟踪文件的所有其他未提交更改。移走的文件保持不变，但其他机器下次 `pull` 时会失去原来的文件。此后 `push` 会成功，并警告它不会备份该 Source（移走的 `mcp.yaml` 不会有此警告）。

### `Invalid git_root`

**原因：** `config.yaml` 中的 `git_root` 被设置成无法识别的值（例如拼写错误）。

**解决方式：** 使用 `skills`、`agents`、`extras`、`root` 之一——或留空（默认为 `skills`）。

---

## Install Errors

### `already exists. To overwrite, run the same install again with --force`

**原因：** 已经安装了同名的 Skill。

**解决方式：**
```bash
# 更新已安装的 Skill
skillshare install <source> --update

# 或强制覆盖
skillshare install <source> --force
```

只有当已安装的 Skill 来自同一个 source 时，`--update` 才有效。如果要保留自己编写的 Skill，请用 `--name` 以其他名称安装新的 Skill。

### `git failed (exit 128): repository not found or authentication required`

**原因：** 仓库地址不正确、仓库不存在，或缺少身份验证信息。

skillshare 现在会为常见的 git 失败提供可操作的错误信息，而不是只给出原始退出码。错误信息中会包含建议：

```
Error: git failed (exit 128): repository not found or authentication required
```

如果使用了 token 但被拒绝：

```
Error: git failed (exit 128): authentication token was rejected — check permissions and expiry
```

**解决方式：** 参见下方的身份验证选项。

### `Authentication failed` / `Access denied`

**原因：** HTTPS 凭证缺失、已过期，或 token 类型不对。

**解决方式 — 选项 1：设置 token 环境变量：**

```bash
# GitHub
export GITHUB_TOKEN=ghp_xxxx

# GitLab（必须是 Personal Access Token，前缀为 glpat-）
export GITLAB_TOKEN=glpat-xxxx

# Bitbucket
export BITBUCKET_TOKEN=your_app_password
```

**Windows（PowerShell）：**
```powershell
$env:GITLAB_TOKEN = "glpat-xxxx"

# 永久生效（重启后仍保留）
[Environment]::SetEnvironmentVariable("GITLAB_TOKEN", "glpat-xxxx", "User")
```

**解决方式 — 选项 2：使用 SSH 地址：**
```bash
skillshare install git@github.com:team/private-skills.git
skillshare install git@gitlab.com:team/skills.git
skillshare install git@bitbucket.org:team/skills.git
```

**解决方式 — 选项 3：Git 凭证助手：**
```bash
gh auth login          # GitHub CLI
git credential approve # 或平台专属的 credential manager
```

**所需的 token 权限：**

| 平台 | Token 类型 | 权限范围 |
|----------|-----------|---------------------|
| GitHub | Personal Access Token（`ghp_`） | `repo`（私有仓库），公开仓库无需权限 |
| GitLab | Personal Access Token（`glpat-`） | `read_repository` + `write_repository` |
| Bitbucket | Repository Access Token | 读 + 写 |
| Bitbucket | App Password + `BITBUCKET_USERNAME` | Repositories: 读 + 写 |

:::warning GitLab token types
只有 **Personal Access Token**（`glpat-`）可用于 git 操作。Feed Token（`glft-`）**没有** git 访问权限。
:::

参见 [Environment Variables](/docs/reference/appendix/environment-variables#git-authentication) 与 [Private Repositories](/docs/reference/commands/install#private-repositories)。

### `SSL certificate problem` / `certificate verification failed`

**原因：** Git 服务器使用自签名证书或你系统不信任的内部 CA。常见于自建的 GitLab、Gitea 或 Gogs 实例。

**解决方式 — 选项 1：自定义 CA bundle（推荐）：**
```bash
export GIT_SSL_CAINFO=/path/to/company-ca-bundle.crt
skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

**解决方式 — 选项 2：改用 SSH（完全避开 SSL）：**
```bash
skillshare install git@gitlab.internal.company.com:team/skills.git --track
```

**解决方式 — 选项 3：停用 SSL 验证（不推荐）：**
```bash
GIT_SSL_NO_VERIFY=true skillshare install https://gitlab.internal.company.com/team/skills.git --track
```

:::warning
停用 SSL 验证存在安全风险。请优先选择选项 1 或 2。
:::

参见 [Environment Variables — Git SSL / TLS](/docs/reference/appendix/environment-variables#git-ssl--tls)。

### `this repository keeps large files in Git LFS, which is not installed on this computer`

**原因：** 该 repository 用 [Git LFS](https://git-lfs.com) 存放视频等大文件。你的 Git 配置要求由 Git LFS 下载这些文件，但电脑上没有安装 `git-lfs`，所以下载中断。

**解决方式：** 安装 Git LFS 后再安装一次：

```bash
brew install git-lfs        # macOS
sudo apt install git-lfs    # Debian / Ubuntu
```

Git for Windows 已内置 Git LFS。

如果消息说的是文件 *could not be downloaded*，说明 Git LFS 已安装，但 repository 的存储拒绝了下载，例如所有者的 Git LFS 额度已用完。请稍后重试，或联系 repository 所有者。

### `no skill found in <path>, so nothing was installed`

**原因：** 该 Source 没有有效的 SKILL.md 文件。

**解决方式：** 确认 Source 路径正确，且指向一个 Skill 目录。

---

## Update Errors

### `your commits conflict with upstream in ...`（tracked 仓库）

**原因：** 你在 tracked 仓库里有自己的 commit，而 upstream 改了同样的行。`update` 不会改动任何内容，并以错误结束。`--force` 会保留你的 commit，所以也会停在同一个冲突。

**解决方式：** 到消息指出的文件夹用 git 合并：
```bash
cd ~/.config/skillshare/skills/_repo-name
git pull --no-rebase
# 编辑冲突文件，然后
git add . && git commit --no-edit
```

### `the installed commit is not on the upstream branch ...`（tracked 仓库）

**原因：** Upstream 重写了历史，或者 `skills.lock.json` 固定了其他分支的 commit，两个版本互相冲突，而你在这个仓库里没有自己的 commit。合并已撤销。

**解决方式：** 把仓库移到新的 upstream 版本。这也会丢弃其中未提交的更改，并且即使有审计发现也会安装：
```bash
skillshare update _repo-name --force
```

### `checked out <branch>, tracking <branch>`（tracked 仓库）

**原因：** tracked 仓库的检出处于所记录分支以外的其他分支，或处于 detached HEAD。pull 会把 upstream 合并进当前检出的分支，因此 `update` 会跳过该仓库并以错误退出，加上 `--force` 也一样。`check` 会报告同样的原因。

**解决方式：**
```bash
cd ~/.config/skillshare/skills/_repo-name
git switch main   # "tracking" 后面的分支
skillshare update _repo-name
```

:::tip
`skillshare update` 和 `skillshare install` 现在会针对 git 失败（身份验证、SSL、分支分歧）显示可操作的错误信息，而不是原始退出码。
:::

---

## Audit Errors

### `blocked by security audit (use --force to override)`

检测结果达到当前阻止阈值（默认为 `CRITICAL`）。重试前请检查源文件中标出的行。对于本地目录，可运行 `skillshare audit /path/to/skill`。

### `HIGH: Hidden zero-width Unicode characters detected`

**原因：** 该 Skill 中含有不可见的 Unicode 字符，可能是复制粘贴产生的残留，也可能是刻意混淆。两个表情符号之间的零宽连接符（用于组合家庭等表情符号）不会被报告（参见[Audit Engine](/docs/understand/audit-engine)）。

**解决方式：** 用能显示隐藏字符的编辑器打开文件并移除它们，或者如果信任该来源，可以强制安装。

### `audit scan failed`

**原因：** audit 无法执行，例如 `audit-rules.yaml` 无法解析，或其中某个模式无法编译。错误信息会指出是哪个文件。`install` 会拒绝安装该 skill、agent 或 tracked repository，并移除已安装的内容。`update` 和 `upgrade --skill` 会保留已安装的副本。`--force` 无法解决：它用来接受 findings，而没有执行的扫描没有可接受的 findings。

**解决方式：** 修正错误信息指出的文件（见 [audit rules](/docs/reference/commands/audit-rules)）。如果信任该来源，也可以跳过扫描安装：

```bash
skillshare install <source> --skip-audit
```

---

## Upgrade Errors

### `couldn't check for a newer version`

**原因：** skillshare 无法从 github.com 读取最新版本（从 PyPI 安装时则是 PyPI）。`CLI` 这一行显示此信息时，CLI 保持原版本，命令以失败结束。只有 `Skill` 这一行显示时，内置 skill 保持不变，命令仍然成功。

**解决方式：** 检查网络连接，然后重新运行 `skillshare upgrade`。

v0.39.0 及更早的版本会多显示 `(rate limited)`，并且不报错就结束。它们使用 GitHub 的 API，没有 token 时每个网络每小时只能查询 60 次。可以为这次升级提供 token，或重新运行没有此限制的安装脚本：

```bash
# 选项 1：使用 GitHub token（不需要任何 scope）
GITHUB_TOKEN=ghp_your_token_here skillshare upgrade

# 选项 2：运行安装脚本；默认安装到 ~/.local/bin，可用 INSTALL_DIR 指定其他文件夹
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

```powershell
# Windows 上的选项 2（PowerShell）
irm https://raw.githubusercontent.com/runkids/skillshare/main/install.ps1 | iex
```

---

## Skill Errors

### `skill not appearing in AI CLI`

**原因：**
1. Skill 未同步
2. SKILL.md 格式无效
3. AI CLI 有缓存

**解决方式：**
```bash
# 1. Sync
skillshare sync

# 2. 检查格式
skillshare doctor

# 3. 重新启动 AI CLI
```

### Antigravity does not load synced skills {#antigravity-does-not-load-synced-skills}

**原因：** Antigravity 应用的 Skill 扫描器只会发现**真实目录**——它会跳过 symlink。skillshare 默认的 `merge` 模式会为每个 Skill 创建一个 symlink（在 Windows 上是 NTFS junction），所以没有一个会被扫描到。在 Windows 上会表现为 `Incorrect function` 错误；在 macOS 与 Linux 上，Skill 则是悄悄地不出现。

这是 Antigravity 那一侧的限制，不是 skillshare 的 bug。它只影响 `antigravity` target（应用，`~/.gemini/config/skills`）；独立的 `agy` CLI 是另一个 `antigravity-cli` target，读取 `~/.gemini/antigravity-cli/skills`。有两种解决方式：

**选项 1 — 把该 Target 切换为 `copy` 模式**

```bash
skillshare target antigravity --mode copy
skillshare sync --force
```

这样会写入真实目录而不是 symlink。代价是：每次编辑完 Source 中的 Skill 后都需要重新执行 `skillshare sync`。

**选项 2 — 让 Antigravity 直接指向你的 Source 目录**

在 Antigravity 中：**Settings → Customizations → Skill Custom Paths → "+ Add"**，然后输入 skillshare Source 的**绝对路径**（例如 `/Users/you/.config/skillshare/skills`）。`~` 缩写不会被展开，所以必须填写完整路径。

无论用哪种方式，都要重启 Antigravity 以重新加载 Skill。

### 同步后 Forge 的设置、provider 和 Skill 不见了 {#forge-lost-settings}

**原因：** 较早版本的 skillshare 创建了 `~/forge`。只要这个文件夹存在，Forge 就会使用它，而不是 `~/.forge`。没有任何内容被删除，你的文件仍在 `~/.forge` 中。

这只适用于 `~/forge` 由 skillshare 创建的情况。如果你的 Forge 一直使用 `~/forge`，请保持原样。如果你之后用 `forge config migrate` 把它迁移到 `~/.forge`，请在下次同步前完成第 2 至 4 步，否则那次同步可能会再次创建 `~/forge`。

**解决方式：**

1. 重命名 `~/forge`。不要删除它：Forge 可能已在其中保存了较新的对话或登录信息。
2. 在 `~/.config/skillshare/config.yaml` 中，把 forgecode 的 skills 路径从 `~/forge/skills` 改为 `~/.forge/skills`。它可能写成包含主目录的完整路径。如果不改，下次同步会再次创建 `~/forge`。
3. 如果你与 Forge 共享 `AGENTS.md`，还要把 `extras` 下对应的 `path` 从 `~/forge` 改为 `~/.forge`。
4. 重新同步：

```bash
skillshare sync -g
```

如果改了 `extras` 下的路径，还要执行 `skillshare sync extras -g`。

### `duplicate skill names`

两个技能在同一目标上的名称冲突。使用 `prefixed` 时，即使原名不同，加上前缀后也可能重名。可以重命名本地技能，或使用 `include` 和 `exclude` 过滤。对于跟踪仓库中的技能，请使用过滤器。只有在 `prefixed` 模式下，才能用 `--name` 重新跟踪仓库以更改前缀。

```yaml
# 选项 1：文件夹和 SKILL.md 中的名称一起改
name: team-a-skill-name

# 选项 2：用过滤器分流（global 配置）
targets:
  codex:
    path: ~/.codex/skills
    include: [_team-a__*]
  claude:
    path: ~/.claude/skills
    include: [_team-b__*]

# 选项 2：用过滤器分流（project 配置）
targets:
  - name: claude
    exclude: [codex-*]
  - name: codex
    include: [codex-*]
```

:::tip
如果过滤器已经把重复项隔离开来，sync 不会输出任何相关内容——不需要额外处理。
完整语法参见 [Target Filters](/docs/reference/targets/configuration#include--exclude-target-filters)。
:::

---

## Agent Errors

### Warning: `No agents folder: <targets>`

**原因：** 你执行了 `skillshare sync --all`、`skillshare sync agents`，或 `skillshare project add`、`edit`、`sync`，而某些 Target 没有定义 agents 目录。只有 [Agents — Supported Targets](/docs/understand/agents#supported-targets) 中列出的 Target 内置了 agents 路径；其他 Target 会被跳过。

**解决方式：**

1. 如果这些 Target 不需要 agents，可以忽略这个警告。
2. 在 `config.yaml` 中为该 Target 加上 `agents:` 子键，为它启用 agent 同步：

```yaml
targets:
  myapp:
    path: ~/myapp/skills
    agents:
      path: ~/myapp/agents
```

然后重新执行 `skillshare sync agents`。

3. 对于用 [`skillshare project`](/docs/reference/commands/project) 注册的项目，警告表示它的所有工具都没有 project agents 文件夹，因此它的 agents 无处可去。这些工具的文件夹是内置的，因此 `config.yaml` 无法为它们添加：可以保留该警告，用 `skillshare project edit <name> --target ...` 移除这些工具，或用 `--no-agents` 关闭 agents。

### `backup is not supported in project mode (except for agents)`

**原因：** 你执行了 `skillshare backup -p`（或 `skillshare backup -p <target>`），却没有加上 `agents` 过滤条件。在 Project mode 下，只支持 agent 的 backup——Skill 的 backup 仅限 Global mode。

**解决方式：** 加上 `agents` 位置参数，或使用 `--all`：

```bash
skillshare backup -p agents          # Project mode 下的 agent Target
skillshare backup -p agents claude   # 指定某个 Target
skillshare backup -p --all           # 效果相同（在 Project mode 下会收窄为 agents）
```

`restore` 也适用同样的规则：`restore is not supported in project mode (except for agents)`。

### `invalid agent name`

检查项目 `config.yaml` 中的 agent 条目。单个 agent 的名称不能为空、以点开头或包含斜杠或反斜杠。请用 `group` 指定目录。

### `source was lost by an earlier update; reinstall this agent` {#agent-source-lost}

**原因：** 旧版本的 `update agents` 会把 agent 记录的 source 改写成 `/agents/<name>.md`，并丢失 repository URL（[#777](https://github.com/runkids/skillshare/issues/777)）。没有 repository，就无法检查或更新这个 agent。

**解决方法：** 从 repository 重新安装 agent，source 会被正确记录：

```bash
skillshare install <repo> --kind agent --all --force
```

### `.agentignore` patterns not taking effect

**原因：**

1. 文件放错了位置。它必须位于 agents source 的根目录：`~/.config/skillshare/agents/.agentignore`（Global mode）或 `.skillshare/agents/.agentignore`（Project mode）。
2. 你的匹配规则命中了非预期的路径片段——该文件使用 [gitignore 语法](https://git-scm.com/docs/gitignore)。

**解决方式：** 用 `skillshare doctor` 确认文件路径，并重新检查匹配规则。规则匹配的是 agent 的文件路径（包含 `.md`）：`draft-*` 会匹配 `draft-experiment.md`，但手写的 `draft-experiment` 这一行什么也匹配不到。可以用 `skillshare disable <agent> --kind agent` 让 CLI 帮你写入该条目，它会补上 `.md`。

---

## Plugin Errors {#plugin-errors}

### `<agent> CLI is not installed or not on PATH` {#plugin-cli-not-on-path}

**原因：** Plugin 命令会在运行 Skillshare 的机器上调用 Agent 的原生 CLI（`claude`、`codex` 等），但找不到该 CLI。计划任务或由服务启动的 dashboard，`PATH` 通常比你的终端短。

**解决方式：**

1. 在那台机器上安装 Agent 的 CLI。
2. 如果已经安装，把它所在的目录加入启动 Skillshare 的程序的 `PATH`，例如计划任务的环境变量。
3. 对于 [account target](/docs/reference/commands/plugin#accounts)，也可以把 `cli` 设为可执行文件的绝对路径。

### `Codex CLI not found on the machine running Skillshare` {#plugin-codex-not-found}

**原因：** Skillshare 在 `PATH`、Homebrew 的文件夹和 Codex 桌面 app 里找 Codex CLI，都没有找到。消息会列出找过的每个位置。

**解决方式：**

1. 在那台机器上安装 Codex app 或 Codex CLI。
2. 如果 Codex 装在其他地方，在启动 Skillshare 的环境（例如计划任务）把 [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli) 设为它的路径。这个设置只留在那台机器，不会影响与其他操作系统共用的 config。

### `<agent> timed out or was cancelled` {#plugin-agent-timeout}

**原因：** Agent CLI 的单次调用超过 3 分钟，Skillshare 就会停止它。如果是 Codex，可能是在下载 plugin 目录：缓存超过三小时后，`codex plugin list` 会重新下载整份目录，而中途停止的下载不会留下任何缓存。

添加、同步、检查、更新和移除 plugin 都不会读取这份目录，除非这次涉及的 plugin 来自 Codex 自己的 `openai-curated-remote` marketplace，或者 Codex 无法逐个列出 marketplace。`plugin list`、`plugin inspect`、plugin TUI 的列表和导入界面，以及 dashboard 的 Plugins 页面也会显示在 Skillshare 之外安装的 plugin，所以仍会读取。

**解决方式：**

1. 如果是 Codex，在终端运行 `codex plugin list --json` 并等它跑完，在那里没有时间限制。如果是 Codex 账号，请先把 `CODEX_HOME` 设为该账号的文件夹，因为每个账号各有一份目录缓存。然后在三小时内重试。如果终端里没有 `codex` 命令，请用完整路径运行 Codex 桌面应用自带的 CLI，位置见 [Skillshare 搜索的位置](/docs/reference/appendix/environment-variables#skillshare_codex_cli)。
2. 如果是其他 Agent，在终端运行它的 CLI，看它在等什么。

### `The native marketplace X is gone` {#plugin-marketplace-gone}

本机已有导入记录，但原生 marketplace 不再注册。Skillshare 会跳过操作；导入记录本身不是经过审查的重装来源。请在原生客户端中恢复 marketplace，并安装或更新插件。如果需要重新绑定，请使用声明的包名导入本地 ID。也可以删除该 Agent 的绑定，再从源码添加。另一台机器若没有本地记录，会显示需要导入，sync 会跳过；请先原生安装，再使用声明的包名导入本地 ID。对于 Claude 或 Codex plugin，也可以改为[共享其原生 ID](/docs/reference/commands/plugin#native-ids)，让 sync 在每台机器上安装。

---

## Command Errors

### `unknown option: ...` / `unexpected argument: ...` {#unknown-option}

**原因：** 命令没有这个选项或参数。0.38.9 之前，有些命令会忽略它并照常执行，所以原本能跑的脚本可能会停在这里。例如 `skillshare sync --dryrun` 会真的同步，`skillshare sync claude` 会同步所有 target。

**解决方式：** 移除或改正它。运行该命令并加上 `--help`，可查看支持的选项。

---

## Binary Errors

### `integration tests cannot find the binary`

**原因：** 二进制文件未构建，或路径不正确。

**解决方式：**
```bash
go build -o bin/skillshare ./cmd/skillshare
# 或设置
export SKILLSHARE_TEST_BINARY=/path/to/skillshare
```

---

## Still Having Issues?

参见 [Troubleshooting Workflow](./troubleshooting-workflow.md)，了解系统化的排查方式。
