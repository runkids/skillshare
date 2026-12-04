---
sidebar_position: 3
type: Reference
title: upgrade
description: skillshare upgrade 的参考文档，该命令升级 skillshare CLI 二进制文件、内置的 skillshare skill，或两者同时升级。
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:48:53Z" }
---

# upgrade

升级 skillshare CLI 二进制文件和/或内置的 skillshare skill。

```bash
skillshare upgrade              # 同时升级 CLI 和 skill
skillshare upgrade --cli        # 仅升级 CLI
skillshare upgrade --skill      # 仅升级 skill
```

## 何时使用

- skillshare CLI 有新版本可用
- 内置的 skillshare skill 需要更新
- `doctor` 报告有可用更新时

```text
skillshare upgrade --skill --dry-run
  Skill     v0.21.12 → v0.21.13 · would download

Dry run — nothing was written
```

## 会发生什么

```mermaid
flowchart TD
    TITLE["skillshare upgrade"]
    CLI["1. Upgrade CLI binary"]
    SKILL["2. Upgrade built-in skill"]
    TITLE --> CLI --> SKILL
```

## 选项

| 标志 | 描述 |
|------|-------------|
| `--cli` | 仅升级 CLI |
| `--skill` | 仅升级 skill（如果尚未安装则会提示） |
| `--force, -f` | 跳过确认提示 |
| `--dry-run, -n` | 预览而不做任何更改 |
| `--help, -h` | 显示帮助 |

## Homebrew 用户

如果你是通过 Homebrew 安装的，`skillshare upgrade` 会自动委托给 `brew upgrade`：

```bash
skillshare upgrade
# → brew update && brew upgrade skillshare
```

你也可以直接使用 Homebrew：

```bash
brew upgrade skillshare
```

## Nix 用户 {#nix-users}

如果通过 Nix 安装，`skillshare upgrade` 不会改动 CLI，因为替换 Nix store 中的文件会损坏 store。有新版本时，它会改为提示更新方法。通过 `nix profile add` 安装时为：

```bash
nix profile upgrade skillshare
```

如果 skillshare 由 NixOS、Home Manager 或 overlay 配置提供，请在该配置中更新 skillshare（flake input 可用 `nix flake update skillshare`）并重新构建。仪表板的更新按钮也会显示同样的提示。

内置 skill 仍可通过 `skillshare upgrade --skill` 更新。

## PyPI 用户 {#pypi-users}

如果通过 uv、pipx、pip 或 pixi 安装 `skillshare-cli` 包，`skillshare upgrade` 不会改动 CLI，因为安装工具记录了已安装的版本，替换二进制文件会让该记录失真。PyPI 上有新版本时，它会改为提示对应安装工具的更新命令：

```bash
uv tool upgrade skillshare-cli                # uv tool install
pipx upgrade skillshare-cli                   # pipx
pip install --upgrade skillshare-cli          # pip
uv pip install --upgrade skillshare-cli       # uv pip, in a uv venv without pip
uvx --from skillshare-cli@latest skillshare   # uvx
pixi upgrade skillshare-cli                   # pixi add --pypi, in a pixi project
```

它与 PyPI 而非 GitHub 比较，因此不会提示安装工具尚无法获取的版本。

仪表板的更新按钮也会显示同样的提示，`skillshare upgrade --skill` 仍会更新内置 skill。

在 Windows 上，uv 和 pipx 会把 `skillshare.exe` 的副本放到 PATH 中，skillshare 无法将其与手动安装区分，因此 `skillshare upgrade` 会直接更新该副本。请改为运行安装工具的更新命令，以保持其记录准确。

## pixi 用户 {#pixi-users}

`skillshare` conda 包来自 prefix.dev 实验性的 [`github-releases`](https://prefix.dev/channels/github-releases/packages/skillshare) 渠道，该渠道会重新打包 GitHub release 的可执行文件，但不一定收录每个版本。如果由 pixi 安装，`skillshare upgrade` 不会改动 CLI，因为 pixi 记录了已安装的版本，它会改为提示 pixi 的命令：

```bash
pixi global update skillshare   # pixi global install; use your environment's name if you chose one
pixi upgrade skillshare         # pixi add, in a pixi project
```

它与 GitHub releases 比较，而渠道会在发布一段时间后才收录，因此 pixi 可能不会立刻看到最新版本。仪表板的更新按钮也会显示同样的提示，`skillshare upgrade --skill` 仍会更新内置 skill。

## 示例

```bash
# 标准升级（CLI 和 skill 都升级）
skillshare upgrade

# 预览将要升级的内容
skillshare upgrade --dry-run

# 强制升级，不显示提示
skillshare upgrade --force

# 仅升级 CLI 二进制文件
skillshare upgrade --cli

# 仅升级 skillshare skill
skillshare upgrade --skill
```

## 升级之后

如果你升级了 skill，运行 `skillshare sync` 来分发它：

```bash
skillshare upgrade --skill
skillshare sync  # 分发到所有 targets
```

## 会升级什么

### CLI 二进制文件

`skillshare` 可执行文件本身。从 GitHub releases 下载。

在替换你正在运行的可执行文件之前，会先按 release 的 `checksums.txt` 校验下载的压缩包，
所以损坏或不匹配的下载只会中止升级，而不是把自己装上。当前的可执行文件保持原样，
错误信息会指明不匹配之处。

在终端中，下载时会显示已经下载了多少，这样网络较慢时就不会看起来像是卡住了。
下面的 Web UI 资源也会以同样的方式显示。

```
Downloading v0.21.4...  3.2 MB / 9.1 MB
```

安装脚本现在默认使用 `~/.local/bin`，正常更新不需要 `sudo`。现有安装仍保留原来的位置。

如果该二进制文件位于受保护的目录中（例如 `/usr/local/bin`），skillshare 只会使用 `sudo` 替换二进制文件——无需手动加前缀。内置 skill、UI 资源和日志仍以你的身份写入，所以不要用 `sudo` 运行整个升级：这会在 skill 源目录留下 root 拥有的文件，之后 `git pull` 会出现 `Permission denied`。

如果之前的升级已经留下这类文件，更新内置 skill 会以 `permission denied` 失败，错误信息会附上把 skill 源目录还给你的命令，例如：

```bash
sudo chown -R "$(id -un)" ~/.config/skillshare/skills
```

没有终端可以输入密码时（Dashboard 的 **立即更新** 按钮、CI），升级会立即停止，并提示你改在终端中运行 `skillshare upgrade`，而不是一直等待输入。已缓存的 `sudo` 凭据和 `NOPASSWD` 配置仍会直接升级，不会出现提示。

### Web UI 资源

升级之后，skillshare 会预先下载新版本的 Web UI 前端资源。这些资源会缓存在 `~/.cache/skillshare/ui/<version>/`，并在你运行 `skillshare ui` 时提供。

预下载会保留新版本和升级前 CLI 版本的资源，让已运行的 UI server 仍能加载文件。其他缓存版本会被删除。请在两次升级之间重启 app 或 UI server：连续升级两次而不重启，仍可能删除最旧 server 使用的资源。

如果预下载失败（例如网络问题），这些资源会在下一次 `skillshare ui` 启动时再下载。

### skillshare Skill

内置的 `skillshare` skill，为 AI CLI 添加 `/skillshare` 命令。位于：
```
~/.config/skillshare/skills/skillshare/SKILL.md
```

如果把它移到文件夹中（例如在 dashboard 中移动），`upgrade --skill`、`status`、`doctor` 和 dashboard 仍会在那里找到它，`upgrade --skill` 也会就地更新。

#### 只保留在每台机器本地 {#local-only}

多台机器通过 Git 共享 skills 源时，更新内置 skill 会改动已被跟踪的文件：skill 文件夹，以及 `.metadata.json` 中它的条目。这样一来，只执行 pull 的机器，或只接受 pull request 的分支，就会多出本地改动。如果想让每台机器各用自己的副本，只需在其中一台机器上把这个 skill 从仓库中移出一次：

1. 把 skill 文件夹加入 `.gitignore`：仓库是整个配置文件夹时（`git_root: root`）写 `skills/skillshare/`，仓库是 skills 文件夹时写 `skillshare/`。
2. 停止跟踪它，例如 `git rm -r --cached skills/skillshare`。文件会保留在磁盘上。
3. 运行 `skillshare upgrade --skill --force`。由于 Git 现在会忽略这个 skill，此命令会从 `.metadata.json` 中删除它的条目。

提交这些改动，并合入共享分支。拉取这些改动后，在其他每台机器上运行一次 `skillshare upgrade --skill` 并确认安装；没有终端时默认回答为否，所以脚本中需要加上 `--force`。此后，`skillshare upgrade` 以及 dashboard 或 app 里的更新按钮，会把新版本安装在本机，并且不会改动 `.metadata.json`，所以检出的目录保持干净，结果中会显示 `local to this machine`。`skillshare update` 不会更新这个 skill，`skillshare init` 在新机器上也以同样方式安装它。

只要 Git 仍在跟踪这个 skill，更新时就会像以前一样写入它及其条目。

## 另请参阅

- [update](/docs/reference/commands/update) — 更新其他 skills 和仓库
- [status](/docs/reference/commands/status) — 检查当前版本
- [doctor](/docs/reference/commands/doctor) — 诊断问题
