<p align="center" style="margin-bottom: 0;">
  <img src=".github/assets/skillshare-logo-card.png" alt="skillshare" width="280">
</p>

<h1 align="center" style="margin-top: 0.5rem; margin-bottom: 0.5rem;">skillshare</h1>

<p align="center">
  <a href="README.md">English</a> · <a href="README-de.md">Deutsch</a> · <a href="README-es.md">Español</a> · <a href="README-fr.md">Français</a> · <a href="README-ja.md">日本語</a> · <a href="README-ko.md">한국어</a> · <a href="README-pt-BR.md">Português</a> · <a href="README-tr.md">Türkçe</a> · <a href="README-vi.md">Tiếng Việt</a> · <a href="README-zh-CN.md">简体中文</a> · <a href="README-zh-TW.md">繁體中文</a>
</p>

<p align="center">
  <a href="https://skillshare.runkids.cc"><img src="https://img.shields.io/badge/Website-skillshare.runkids.cc-blue?logo=docusaurus" alt="Website"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="License: MIT"></a>
  <a href="https://github.com/runkids/skillshare/releases"><img src="https://img.shields.io/github/v/release/runkids/skillshare" alt="Release"></a>
  <a href="https://github.com/runkids/skillshare/releases"><img src="https://img.shields.io/github/downloads/runkids/skillshare/total" alt="Downloads"></a>
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-blue" alt="Platform">
  <a href="https://deepwiki.com/runkids/skillshare"><img src="https://img.shields.io/badge/Ask-DeepWiki-blue" alt="Ask DeepWiki"></a>
  <a href="https://ko-fi.com/williehung"><img src="https://img.shields.io/badge/Support-skillshare-FF5E5B?logo=kofi&logoColor=white" alt="Support skillshare on Ko-fi"></a>
</p>

<p align="center">
  <a href="https://github.com/runkids/skillshare/stargazers"><img src="https://img.shields.io/github/stars/runkids/skillshare?style=social" alt="Star on GitHub"></a>
</p>

<p align="center">
  <a href="https://trendshift.io/repositories/21835" target="_blank"><img src="https://trendshift.io/api/badge/repositories/21835" alt="runkids%2Fskillshare | Trendshift" style="width: 250px; height: 55px;" width="250" height="55"/></a>
  <a href="https://trendshift.io/repositories/21835?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-21835" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/21835/daily?language=Go" alt="runkids%2Fskillshare | Trendshift" width="250" height="55"/></a>
</p>

<p align="center">
  <strong>Your AI coding setup, everywhere.</strong><br>
  Manage skills, agents, rules, MCP connections and hooks in one place.<br>
  For Claude Code, Codex, Pi, OpenCode and more.
</p>

<p align="center">
  <a href="https://skillshare.runkids.cc">Website</a> •
  <a href="#installation">Install</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#highlights">Highlights</a> •
  <a href="#cli-and-ui-preview">Screenshots</a> •
  <a href="#desktop-app">Desktop App</a> •
  <a href="https://skillshare.runkids.cc/docs">Docs</a>
</p>

<p align="center">
  <img src=".github/assets/demo.gif" alt="skillshare demo" width="960">
</p>

> [!NOTE]
> **Latest**: v0.39.1 — `skillshare sync` now says when agents are still waiting, and the relation map lists the skills that not every target has. Opening several terminals at once no longer damages copied skills. [All releases →](https://github.com/runkids/skillshare/releases)

## Why skillshare

Switching AI tools should not mean rebuilding your setup.
skillshare gives your skills and other AI resources a home you control.

- **Switch tools, keep your skills** — edit once, then sync to Claude Code, Codex, Pi and the other tools you use.
- **Take your setup with you** — version your source in Git and pull it onto another machine.
- **Share with your team** — keep project resources with your code and distribute shared skills through tracked repositories.

One teammate uses Claude Code, another uses Codex. Keep their shared code-review checklist in `.skillshare/` alongside the project. New teammates install the declared skills and sync to the configured tools instead of copying instructions from chat. [Team onboarding →](https://skillshare.runkids.cc/docs/how-to/recipes/team-onboarding-recipe)

Use the desktop app or CLI to manage everything locally, [audit skills before use](https://skillshare.runkids.cc/docs/reference/commands/audit), and [choose what each tool receives](https://skillshare.runkids.cc/docs/how-to/daily-tasks/filtering-skills).

> Coming from another tool? [Migration Guide](https://skillshare.runkids.cc/docs/how-to/advanced/migration) · [Comparison](https://skillshare.runkids.cc/docs/understand/philosophy/comparison)

## CLI and UI Preview

| Skill Detail | Security Audit |
|---|---|
| <img src=".github/assets/skill-detail-tui.png" alt="CLI sync output" width="480" height="300"> | <img src=".github/assets/audit-tui.png" alt="CLI install with security audit" width="480" height="300"> |

| UI Dashboard | UI Skills |
|---|---|
| <img src=".github/assets/ui/web-dashboard-demo.png" alt="Web dashboard relation map" width="480"> | <img src=".github/assets/ui/web-skills-demo.png" alt="Web UI skills page" width="480"> |

## Installation

> [!TIP]
> **Use skillshare from your desktop.** [Get Skillshare App](https://github.com/runkids/skillshare-app/releases/latest) for macOS (Apple Silicon), Windows and Linux. First launch helps you install or locate the CLI, choose your AI tools and run your first sync. [Installation guide](https://skillshare.runkids.cc/docs/getting-started/desktop-app).

<a id="desktop-app"></a>

### Desktop App — visual setup and daily management

[Skillshare App](https://github.com/runkids/skillshare-app) puts skills, agents, MCP and hooks in a desktop window. Install the app, open it, and follow first-launch setup.

macOS (Apple Silicon), with Homebrew:

```bash
brew tap runkids/tap
brew install --cask skillshare-app
```

**Windows / Linux, or a manual macOS install:** [Download the latest app installers](https://github.com/runkids/skillshare-app/releases/latest). See the [Desktop App guide](https://skillshare.runkids.cc/docs/getting-started/desktop-app) for platform details.

### CLI: macOS / Linux

```bash
curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh
```

The script installs to `~/.local/bin` by default, so normal installs and updates do not need `sudo`. If the installer prints PATH setup instructions, follow them before running `skillshare`. Add the suggested line to your shell config (such as `~/.zshrc` or `~/.bashrc`) for future terminals. Set `INSTALL_DIR` to use another location.

### Windows PowerShell

```powershell
irm https://raw.githubusercontent.com/runkids/skillshare/main/install.ps1 | iex
```

### CLI: Homebrew

```bash
brew install skillshare
```

> **Tip:** Run `skillshare upgrade` to update to the latest version. It auto-detects your install method and handles the rest.

### CLI: Nix

```bash
nix profile add github:runkids/skillshare
```

Update with `nix profile upgrade skillshare`. Requires Nix 2.30+ with flakes enabled; on older Nix or Lix, use `nix profile install`. NixOS and Home Manager configurations can use the flake's `overlays.default`.

### CLI: PyPI

```bash
uv tool install skillshare-cli
```

Or `pipx install skillshare-cli`, or `pip install skillshare-cli`. To try skillshare without installing it, run `uvx --from skillshare-cli skillshare`. Update with your installer, such as `uv tool upgrade skillshare-cli` or `pipx upgrade skillshare-cli`.

### GitHub Actions

```yaml
- uses: runkids/setup-skillshare@v1
  with:
    source: ./skills
- run: skillshare sync
```

See [`setup-skillshare`](https://github.com/marketplace/actions/setup-skillshare) for all options (audit, project mode, version pinning).

### Shorthand (Optional)

Add an alias to your shell config (`~/.zshrc` or `~/.bashrc`):

```bash
alias ss='skillshare'
```

## Quick Start

```bash
skillshare init            # Create config, source, and detected targets
skillshare sync            # Sync skills to all targets
```

## How It Works

- macOS / Linux: `~/.config/skillshare/`
- Windows: `%AppData%\skillshare\`

```
┌─────────────────────────────────────────────────────────────┐
│                    Source Directory                         │
│   ~/.config/skillshare/skills/    ← skills (SKILL.md)       │
│   ~/.config/skillshare/agents/    ← agents                  │
│   ~/.config/skillshare/extras/    ← rules, commands, etc.   │
└─────────────────────────────────────────────────────────────┘
                              │ sync
              ┌───────────────┼───────────────┐
              ▼               ▼               ▼
       ┌───────────┐   ┌───────────┐   ┌───────────┐
       │  Claude   │   │  OpenCode │   │ OpenClaw  │   ...
       └───────────┘   └───────────┘   └───────────┘
```

| Platform | Skills Source | Agents Source | Extras Source | Link Type |
|----------|---------------|---------------|---------------|-----------|
| macOS/Linux | `~/.config/skillshare/skills/` | `~/.config/skillshare/agents/` | `~/.config/skillshare/extras/` | Symlinks |
| Windows | `%AppData%\skillshare\skills\` | `%AppData%\skillshare\agents\` | `%AppData%\skillshare\extras\` | NTFS Junctions for folders (no admin required); file symlinks need Developer Mode, otherwise copied |

| | Imperative (install-per-command) | Declarative (skillshare) |
|---|---|---|
| **Source of truth** | Skills copied independently | Single source → symlinks (or copies) |
| **New machine setup** | Re-run every install manually | `git clone` config + `sync` |
| **Security audit** | None | Built-in `audit` + auto-scan on install/update |
| **Web dashboard** | None | `skillshare ui` |
| **Runtime dependency** | Node.js + npm | None (single Go binary) |

> [Full comparison →](https://skillshare.runkids.cc/docs/understand/philosophy/comparison)

## Highlights

**Install & update skills** —from GitHub, GitLab, or any Git host

```bash
skillshare install github.com/reponame/skills
skillshare update --all
skillshare target claude --mode copy  # if symlinks don't work
```

**Symlink issues?** — switch to copy mode per target

```bash
skillshare target <name> --mode copy
skillshare sync
```

**Security audit** —scan before skills reach your agent

```bash
skillshare audit
```

**Project skills** —per-repo, committed with your code

```bash
skillshare init -p && skillshare sync
```

**Agents** —sync custom agents to agent-capable targets

```bash
skillshare sync agents            # sync agents only
skillshare sync --all             # sync skills + agents + extras + MCP + hooks together
```

**Extras** —manage rules, commands, prompts & more

```bash
skillshare extras init rules          # create a "rules" extra
skillshare sync --all                 # sync skills + agents + extras + MCP + hooks together
skillshare extras collect rules       # collect local files back to source
```

**MCP connections** —configure once for Claude Code, Codex, Pi, VS Code, OpenCode and more

```bash
skillshare mcp add                    # guided URL or JSON setup
skillshare sync mcp --dry-run         # preview native configuration changes
skillshare sync mcp                   # apply connection settings
```

Keep definitions in `config.yaml` or reference a separate `mcp.yaml`.
See [MCP setup](https://skillshare.runkids.cc/docs/how-to/daily-tasks/sharing-mcp)
for examples, environment references and importing existing connections.

Manage native hooks without executing them:

```bash
skillshare hooks add check --file ./check.yaml
skillshare hooks sync --dry-run
skillshare hooks sync
```

**Plugins** —install a complete plugin and pick which tools receive it

```bash
skillshare plugin add                 # guided: source, plugin, targets, review
skillshare plugin add owner/repo --target claude --target codex --no-tui
skillshare sync plugins --dry-run     # sync --all includes plugins only with --plugins
```

Existing native installations can be adopted with `plugin import`.
See [Manage plugins across tools](https://skillshare.runkids.cc/docs/how-to/daily-tasks/sharing-plugins).

**Shell completion** —tab-complete commands, flags, and subcommands

```bash
skillshare completion bash --install   # also: zsh, fish, powershell, nushell
```

**Local checkpoints** — commit source changes without pushing

```bash
skillshare commit -m "Update review skill"
skillshare commit --dry-run
```

**Web dashboard** — visual control panel

```bash
skillshare ui
```

**Herdr panel** — skillshare beside your agents in [Herdr](https://herdr.dev): updates, sync, audited installs and the source repo in one panel

[Set up the Herdr panel →](https://skillshare.runkids.cc/docs/learn/with-herdr)

[All commands & guides →](https://skillshare.runkids.cc/docs/reference/commands)

## Contributing

Contributions welcome! Open an issue first, then submit a draft PR with tests.
See [CONTRIBUTING.md](CONTRIBUTING.md) for setup details.

```bash
git clone https://github.com/runkids/skillshare.git && cd skillshare
make check  # format + lint + test
```

> [!TIP]
> Not sure where to start? Browse [open issues](https://github.com/runkids/skillshare/issues) or try the [Playground](https://skillshare.runkids.cc/docs/learn/with-playground) for a zero-setup dev environment.

## Contributors

[View contributors on GitHub](https://github.com/runkids/skillshare/graphs/contributors)

### Community thanks

Thank you to everyone who has reported a bug, suggested an improvement, or helped test a fix.

<a href="https://github.com/leeeezx"><img src="https://github.com/leeeezx.png" width="50" style="border-radius:50%" alt="leeeezx"></a>
<a href="https://github.com/Vergil333"><img src="https://github.com/Vergil333.png" width="50" style="border-radius:50%" alt="Vergil333"></a>
<a href="https://github.com/romanr"><img src="https://github.com/romanr.png" width="50" style="border-radius:50%" alt="romanr"></a>
<a href="https://github.com/xocasdashdash"><img src="https://github.com/xocasdashdash.png" width="50" style="border-radius:50%" alt="xocasdashdash"></a>
<a href="https://github.com/philippe-granet"><img src="https://github.com/philippe-granet.png" width="50" style="border-radius:50%" alt="philippe-granet"></a>
<a href="https://github.com/terranc"><img src="https://github.com/terranc.png" width="50" style="border-radius:50%" alt="terranc"></a>
<a href="https://github.com/benrfairless"><img src="https://github.com/benrfairless.png" width="50" style="border-radius:50%" alt="benrfairless"></a>
<a href="https://github.com/nerveband"><img src="https://github.com/nerveband.png" width="50" style="border-radius:50%" alt="nerveband"></a>
<a href="https://github.com/EarthChen"><img src="https://github.com/EarthChen.png" width="50" style="border-radius:50%" alt="EarthChen"></a>
<a href="https://github.com/gdm257"><img src="https://github.com/gdm257.png" width="50" style="border-radius:50%" alt="gdm257"></a>
<a href="https://github.com/skovtunenko"><img src="https://github.com/skovtunenko.png" width="50" style="border-radius:50%" alt="skovtunenko"></a>
<a href="https://github.com/TyceHerrman"><img src="https://github.com/TyceHerrman.png" width="50" style="border-radius:50%" alt="TyceHerrman"></a>
<a href="https://github.com/1am2syman"><img src="https://github.com/1am2syman.png" width="50" style="border-radius:50%" alt="1am2syman"></a>
<a href="https://github.com/thealokkr"><img src="https://github.com/thealokkr.png" width="50" style="border-radius:50%" alt="thealokkr"></a>
<a href="https://github.com/JasonLandbridge"><img src="https://github.com/JasonLandbridge.png" width="50" style="border-radius:50%" alt="JasonLandbridge"></a>
<a href="https://github.com/masonc15"><img src="https://github.com/masonc15.png" width="50" style="border-radius:50%" alt="masonc15"></a>
<a href="https://github.com/richardwhatever"><img src="https://github.com/richardwhatever.png" width="50" style="border-radius:50%" alt="richardwhatever"></a>
<a href="https://github.com/reneleonhardt"><img src="https://github.com/reneleonhardt.png" width="50" style="border-radius:50%" alt="reneleonhardt"></a>
<a href="https://github.com/ndeybach"><img src="https://github.com/ndeybach.png" width="50" style="border-radius:50%" alt="ndeybach"></a>
<a href="https://github.com/hhh2210"><img src="https://github.com/hhh2210.png" width="50" style="border-radius:50%" alt="hhh2210"></a>
<a href="https://github.com/leoarry"><img src="https://github.com/leoarry.png" width="50" style="border-radius:50%" alt="leoarry"></a>
<a href="https://github.com/salmonumbrella"><img src="https://github.com/salmonumbrella.png" width="50" style="border-radius:50%" alt="salmonumbrella"></a>
<a href="https://github.com/daylamtayari"><img src="https://github.com/daylamtayari.png" width="50" style="border-radius:50%" alt="daylamtayari"></a>
<a href="https://github.com/jeanmonet"><img src="https://github.com/jeanmonet.png" width="50" style="border-radius:50%" alt="jeanmonet"></a>
<a href="https://github.com/bowd"><img src="https://github.com/bowd.png" width="50" style="border-radius:50%" alt="bowd"></a>
<a href="https://github.com/Burakceliks"><img src="https://github.com/Burakceliks.png" width="50" style="border-radius:50%" alt="Burakceliks"></a>
<a href="https://github.com/dstotijn"><img src="https://github.com/dstotijn.png" width="50" style="border-radius:50%" alt="dstotijn"></a>
<a href="https://github.com/ipruning"><img src="https://github.com/ipruning.png" width="50" style="border-radius:50%" alt="ipruning"></a>
<a href="https://github.com/massukio"><img src="https://github.com/massukio.png" width="50" style="border-radius:50%" alt="massukio"></a>
<a href="https://github.com/nathanvale"><img src="https://github.com/nathanvale.png" width="50" style="border-radius:50%" alt="nathanvale"></a>
<a href="https://github.com/LloydPowell771"><img src="https://github.com/LloydPowell771.png" width="50" style="border-radius:50%" alt="LloydPowell771"></a>
<a href="https://github.com/kevincobain2000"><img src="https://github.com/kevincobain2000.png" width="50" style="border-radius:50%" alt="kevincobain2000"></a>
<a href="https://github.com/StephenPAdams"><img src="https://github.com/StephenPAdams.png" width="50" style="border-radius:50%" alt="StephenPAdams"></a>
<a href="https://github.com/mk-imagine"><img src="https://github.com/mk-imagine.png" width="50" style="border-radius:50%" alt="mk-imagine"></a>
<a href="https://github.com/Curtion"><img src="https://github.com/Curtion.png" width="50" style="border-radius:50%" alt="Curtion"></a>
<a href="https://github.com/amdoi7"><img src="https://github.com/amdoi7.png" width="50" style="border-radius:50%" alt="amdoi7"></a>
<a href="https://github.com/jessica-engel"><img src="https://github.com/jessica-engel.png" width="50" style="border-radius:50%" alt="jessica-engel"></a>
<a href="https://github.com/AlimuratYusup"><img src="https://github.com/AlimuratYusup.png" width="50" style="border-radius:50%" alt="AlimuratYusup"></a>
<a href="https://github.com/thor-shuang"><img src="https://github.com/thor-shuang.png" width="50" style="border-radius:50%" alt="thor-shuang"></a>
<a href="https://github.com/bishopmatthew"><img src="https://github.com/bishopmatthew.png" width="50" style="border-radius:50%" alt="bishopmatthew"></a>
<a href="https://github.com/chaosky"><img src="https://github.com/chaosky.png" width="50" style="border-radius:50%" alt="chaosky"></a>
<a href="https://github.com/iFwu"><img src="https://github.com/iFwu.png" width="50" style="border-radius:50%" alt="iFwu"></a>
<a href="https://github.com/ildunari"><img src="https://github.com/ildunari.png" width="50" style="border-radius:50%" alt="ildunari"></a>
<a href="https://github.com/vieGPT"><img src="https://github.com/vieGPT.png" width="50" style="border-radius:50%" alt="vieGPT"></a>
<a href="https://github.com/aestilog"><img src="https://github.com/aestilog.png" width="50" style="border-radius:50%" alt="aestilog"></a>
<a href="https://github.com/xarthurx"><img src="https://github.com/xarthurx.png" width="50" style="border-radius:50%" alt="xarthurx"></a>
<a href="https://github.com/m0cun"><img src="https://github.com/m0cun.png" width="50" style="border-radius:50%" alt="m0cun"></a>
<a href="https://github.com/bit3125"><img src="https://github.com/bit3125.png" width="50" style="border-radius:50%" alt="bit3125"></a>
<a href="https://github.com/eekryuos"><img src="https://github.com/eekryuos.png" width="50" style="border-radius:50%" alt="eekryuos"></a>
<a href="https://github.com/Bongseop-Kim"><img src="https://github.com/Bongseop-Kim.png" width="50" style="border-radius:50%" alt="Bongseop-Kim"></a>
<a href="https://github.com/sophodex"><img src="https://github.com/sophodex.png" width="50" style="border-radius:50%" alt="sophodex"></a>
<a href="https://github.com/PeterTianbuhan"><img src="https://github.com/PeterTianbuhan.png" width="50" style="border-radius:50%" alt="PeterTianbuhan"></a>
<a href="https://github.com/dotned"><img src="https://github.com/dotned.png" width="50" style="border-radius:50%" alt="dotned"></a>
<a href="https://github.com/ismferd"><img src="https://github.com/ismferd.png" width="50" style="border-radius:50%" alt="ismferd"></a>
<a href="https://github.com/jblackburn21"><img src="https://github.com/jblackburn21.png" width="50" style="border-radius:50%" alt="jblackburn21"></a>
<a href="https://github.com/jnhu76"><img src="https://github.com/jnhu76.png" width="50" style="border-radius:50%" alt="jnhu76"></a>
<a href="https://github.com/jacobleft"><img src="https://github.com/jacobleft.png" width="50" style="border-radius:50%" alt="jacobleft"></a>
<a href="https://github.com/rhysmcneill"><img src="https://github.com/rhysmcneill.png" width="50" style="border-radius:50%" alt="rhysmcneill"></a>
<a href="https://github.com/druellan"><img src="https://github.com/druellan.png" width="50" style="border-radius:50%" alt="druellan"></a>
<a href="https://github.com/12britz"><img src="https://github.com/12britz.png" width="50" style="border-radius:50%" alt="12britz"></a>
<a href="https://github.com/askpatrickw"><img src="https://github.com/askpatrickw.png" width="50" style="border-radius:50%" alt="askpatrickw"></a>
<a href="https://github.com/Almost42"><img src="https://github.com/Almost42.png" width="50" style="border-radius:50%" alt="Almost42"></a>
<a href="https://github.com/Brett-Best"><img src="https://github.com/Brett-Best.png" width="50" style="border-radius:50%" alt="Brett-Best"></a>
<a href="https://github.com/isCopyman"><img src="https://github.com/isCopyman.png" width="50" style="border-radius:50%" alt="isCopyman"></a>
<a href="https://github.com/svob"><img src="https://github.com/svob.png" width="50" style="border-radius:50%" alt="svob"></a>
<a href="https://github.com/michal-grzelak"><img src="https://github.com/michal-grzelak.png" width="50" style="border-radius:50%" alt="michal-grzelak"></a>
<a href="https://github.com/shikbupt"><img src="https://github.com/shikbupt.png" width="50" style="border-radius:50%" alt="shikbupt"></a>
<a href="https://github.com/LeoYeAI"><img src="https://github.com/LeoYeAI.png" width="50" style="border-radius:50%" alt="LeoYeAI"></a>
<a href="https://github.com/TIR44"><img src="https://github.com/TIR44.png" width="50" style="border-radius:50%" alt="TIR44"></a>
<a href="https://github.com/Ajaymamtora"><img src="https://github.com/Ajaymamtora.png" width="50" style="border-radius:50%" alt="Ajaymamtora"></a>
<a href="https://github.com/vishaldialpad"><img src="https://github.com/vishaldialpad.png" width="50" style="border-radius:50%" alt="vishaldialpad"></a>
<a href="https://github.com/kankan0829"><img src="https://github.com/kankan0829.png" width="50" style="border-radius:50%" alt="kankan0829"></a>
<a href="https://github.com/dnabb"><img src="https://github.com/dnabb.png" width="50" style="border-radius:50%" alt="dnabb"></a>
<a href="https://github.com/thinhngotony"><img src="https://github.com/thinhngotony.png" width="50" style="border-radius:50%" alt="thinhngotony"></a>
<a href="https://github.com/skaurus"><img src="https://github.com/skaurus.png" width="50" style="border-radius:50%" alt="skaurus"></a>
<a href="https://github.com/jamesbraza"><img src="https://github.com/jamesbraza.png" width="50" style="border-radius:50%" alt="jamesbraza"></a>
<a href="https://github.com/2BAB"><img src="https://github.com/2BAB.png" width="50" style="border-radius:50%" alt="2BAB"></a>
<a href="https://github.com/zdlldz"><img src="https://github.com/zdlldz.png" width="50" style="border-radius:50%" alt="zdlldz"></a>
<a href="https://github.com/elstiaan"><img src="https://github.com/elstiaan.png" width="50" style="border-radius:50%" alt="elstiaan"></a>
<a href="https://github.com/FaintFlower"><img src="https://github.com/FaintFlower.png" width="50" style="border-radius:50%" alt="FaintFlower"></a>
<a href="https://github.com/yantinglin21"><img src="https://github.com/yantinglin21.png" width="50" style="border-radius:50%" alt="yantinglin21"></a>
<a href="https://github.com/chung1912"><img src="https://github.com/chung1912.png" width="50" style="border-radius:50%" alt="chung1912"></a>
<a href="https://github.com/r-fynn"><img src="https://github.com/r-fynn.png" width="50" style="border-radius:50%" alt="r-fynn"></a>
<a href="https://github.com/cescox"><img src="https://github.com/cescox.png" width="50" style="border-radius:50%" alt="cescox"></a>
<a href="https://github.com/hhdebb"><img src="https://github.com/hhdebb.png" width="50" style="border-radius:50%" alt="hhdebb"></a>
<a href="https://github.com/Snurppa"><img src="https://github.com/Snurppa.png" width="50" style="border-radius:50%" alt="Snurppa"></a>
<a href="https://github.com/s0undt3ch"><img src="https://github.com/s0undt3ch.png" width="50" style="border-radius:50%" alt="s0undt3ch"></a>
<a href="https://github.com/danscheer"><img src="https://github.com/danscheer.png" width="50" style="border-radius:50%" alt="danscheer"></a>
<a href="https://github.com/7zq12lvm-b"><img src="https://github.com/7zq12lvm-b.png" width="50" style="border-radius:50%" alt="7zq12lvm-b"></a>
<a href="https://github.com/DarkiT"><img src="https://github.com/DarkiT.png" width="50" style="border-radius:50%" alt="DarkiT"></a>
<a href="https://github.com/harisonw"><img src="https://github.com/harisonw.png" width="50" style="border-radius:50%" alt="harisonw"></a>
<a href="https://github.com/wuhaoyujerry"><img src="https://github.com/wuhaoyujerry.png" width="50" style="border-radius:50%" alt="wuhaoyujerry"></a>
<a href="https://github.com/star-nebula"><img src="https://github.com/star-nebula.png" width="50" style="border-radius:50%" alt="star-nebula"></a>
<a href="https://github.com/AdamMagued"><img src="https://github.com/AdamMagued.png" width="50" style="border-radius:50%" alt="AdamMagued"></a>
<a href="https://github.com/mbury"><img src="https://github.com/mbury.png" width="50" style="border-radius:50%" alt="mbury"></a>
<a href="https://github.com/483218131"><img src="https://github.com/483218131.png" width="50" style="border-radius:50%" alt="483218131"></a>
<a href="https://github.com/neilforest7"><img src="https://github.com/neilforest7.png" width="50" style="border-radius:50%" alt="neilforest7"></a>
<a href="https://github.com/johnkattenhorn"><img src="https://github.com/johnkattenhorn.png" width="50" style="border-radius:50%" alt="johnkattenhorn"></a>
<a href="https://github.com/aleps001"><img src="https://github.com/aleps001.png" width="50" style="border-radius:50%" alt="aleps001"></a>
<a href="https://github.com/jskswamy"><img src="https://github.com/jskswamy.png" width="50" style="border-radius:50%" alt="jskswamy"></a>
<a href="https://github.com/heyAidy"><img src="https://github.com/heyAidy.png" width="50" style="border-radius:50%" alt="heyAidy"></a>
<a href="https://github.com/trojanwk"><img src="https://github.com/trojanwk.png" width="50" style="border-radius:50%" alt="trojanwk"></a>
<a href="https://github.com/charitarthchugh"><img src="https://github.com/charitarthchugh.png" width="50" style="border-radius:50%" alt="charitarthchugh"></a>
<a href="https://github.com/servaasvdc"><img src="https://github.com/servaasvdc.png" width="50" style="border-radius:50%" alt="servaasvdc"></a>
<a href="https://github.com/tomerzcod7"><img src="https://github.com/tomerzcod7.png" width="50" style="border-radius:50%" alt="tomerzcod7"></a>
<a href="https://github.com/ErykJakubik"><img src="https://github.com/ErykJakubik.png" width="50" style="border-radius:50%" alt="ErykJakubik"></a>
<a href="https://github.com/maciejniec"><img src="https://github.com/maciejniec.png" width="50" style="border-radius:50%" alt="maciejniec"></a>
<a href="https://github.com/jani-nieminen-framehaus"><img src="https://github.com/jani-nieminen-framehaus.png" width="50" style="border-radius:50%" alt="jani-nieminen-framehaus"></a>
<a href="https://github.com/endgame302"><img src="https://github.com/endgame302.png" width="50" style="border-radius:50%" alt="endgame302"></a>
<a href="https://github.com/eirikc"><img src="https://github.com/eirikc.png" width="50" style="border-radius:50%" alt="eirikc"></a>
<a href="https://github.com/AlexisSerneels"><img src="https://github.com/AlexisSerneels.png" width="50" style="border-radius:50%" alt="AlexisSerneels"></a>
<a href="https://github.com/digitalflex-io"><img src="https://github.com/digitalflex-io.png" width="50" style="border-radius:50%" alt="digitalflex-io"></a>
<a href="https://github.com/WslzGmzs"><img src="https://github.com/WslzGmzs.png" width="50" style="border-radius:50%" alt="WslzGmzs"></a>
<a href="https://github.com/NieZhuZhu"><img src="https://github.com/NieZhuZhu.png" width="50" style="border-radius:50%" alt="NieZhuZhu"></a>
<a href="https://github.com/vivekkushalch"><img src="https://github.com/vivekkushalch.png" width="50" style="border-radius:50%" alt="vivekkushalch"></a>
<a href="https://github.com/raphaelbahat"><img src="https://github.com/raphaelbahat.png" width="50" style="border-radius:50%" alt="raphaelbahat"></a>
<a href="https://github.com/dev-seahouse"><img src="https://github.com/dev-seahouse.png" width="50" style="border-radius:50%" alt="dev-seahouse"></a>
<a href="https://github.com/cazador481"><img src="https://github.com/cazador481.png" width="50" style="border-radius:50%" alt="cazador481"></a>
<a href="https://github.com/SaladDay"><img src="https://github.com/SaladDay.png" width="50" style="border-radius:50%" alt="SaladDay"></a>
<a href="https://github.com/cratexnet"><img src="https://github.com/cratexnet.png" width="50" style="border-radius:50%" alt="cratexnet"></a>
<a href="https://github.com/GratefulDave"><img src="https://github.com/GratefulDave.png" width="50" style="border-radius:50%" alt="GratefulDave"></a>
<a href="https://github.com/robinmanuelthiel"><img src="https://github.com/robinmanuelthiel.png" width="50" style="border-radius:50%" alt="robinmanuelthiel"></a>
<a href="https://github.com/evgeniyprosvirynGit"><img src="https://github.com/evgeniyprosvirynGit.png" width="50" style="border-radius:50%" alt="evgeniyprosvirynGit"></a>
<a href="https://github.com/php-prosvirin-dev"><img src="https://github.com/php-prosvirin-dev.png" width="50" style="border-radius:50%" alt="php-prosvirin-dev"></a>
<a href="https://github.com/lscborges1"><img src="https://github.com/lscborges1.png" width="50" style="border-radius:50%" alt="lscborges1"></a>
<a href="https://github.com/Lilykos"><img src="https://github.com/Lilykos.png" width="50" style="border-radius:50%" alt="Lilykos"></a>
<a href="https://github.com/rafi"><img src="https://github.com/rafi.png" width="50" style="border-radius:50%" alt="rafi"></a>
<a href="https://github.com/HopefulDavid"><img src="https://github.com/HopefulDavid.png" width="50" style="border-radius:50%" alt="HopefulDavid"></a>
<a href="https://github.com/flight505"><img src="https://github.com/flight505.png" width="50" style="border-radius:50%" alt="flight505"></a>
<a href="https://github.com/garysassano"><img src="https://github.com/garysassano.png" width="50" style="border-radius:50%" alt="garysassano"></a>
<a href="https://github.com/ajanderson1"><img src="https://github.com/ajanderson1.png" width="50" style="border-radius:50%" alt="ajanderson1"></a>
<a href="https://github.com/horobryh22"><img src="https://github.com/horobryh22.png" width="50" style="border-radius:50%" alt="horobryh22"></a>
<a href="https://github.com/sebb3"><img src="https://github.com/sebb3.png" width="50" style="border-radius:50%" alt="sebb3"></a>
<a href="https://github.com/gaodes"><img src="https://github.com/gaodes.png" width="50" style="border-radius:50%" alt="gaodes"></a>
<a href="https://github.com/franzarmas"><img src="https://github.com/franzarmas.png" width="50" style="border-radius:50%" alt="franzarmas"></a>
<a href="https://github.com/flowersauce"><img src="https://github.com/flowersauce.png" width="50" style="border-radius:50%" alt="flowersauce"></a>
<a href="https://github.com/arbourd"><img src="https://github.com/arbourd.png" width="50" style="border-radius:50%" alt="arbourd"></a>
<a href="https://github.com/751836594"><img src="https://github.com/751836594.png" width="50" style="border-radius:50%" alt="751836594"></a>
<a href="https://github.com/webdevsamran"><img src="https://github.com/webdevsamran.png" width="50" style="border-radius:50%" alt="webdevsamran"></a>
<a href="https://github.com/zhaozhan110527-commits"><img src="https://github.com/zhaozhan110527-commits.png" width="50" style="border-radius:50%" alt="zhaozhan110527-commits"></a>
<a href="https://github.com/studysnack"><img src="https://github.com/studysnack.png" width="50" style="border-radius:50%" alt="studysnack"></a>
<a href="https://github.com/MFTTT11"><img src="https://github.com/MFTTT11.png" width="50" style="border-radius:50%" alt="MFTTT11"></a>
<a href="https://github.com/bellini666"><img src="https://github.com/bellini666.png" width="50" style="border-radius:50%" alt="bellini666"></a>
<a href="https://github.com/sangcodex"><img src="https://github.com/sangcodex.png" width="50" style="border-radius:50%" alt="sangcodex"></a>
<a href="https://github.com/tuandinh0801"><img src="https://github.com/tuandinh0801.png" width="50" style="border-radius:50%" alt="tuandinh0801"></a>
<a href="https://github.com/TheNetherWatcher"><img src="https://github.com/TheNetherWatcher.png" width="50" style="border-radius:50%" alt="TheNetherWatcher"></a>
<a href="https://github.com/iamtmac"><img src="https://github.com/iamtmac.png" width="50" style="border-radius:50%" alt="iamtmac"></a>
<a href="https://github.com/jhonnycry"><img src="https://github.com/jhonnycry.png" width="50" style="border-radius:50%" alt="jhonnycry"></a>
<a href="https://github.com/enriqueleon80"><img src="https://github.com/enriqueleon80.png" width="50" style="border-radius:50%" alt="enriqueleon80"></a>
<a href="https://github.com/dzhenetl"><img src="https://github.com/dzhenetl.png" width="50" style="border-radius:50%" alt="dzhenetl"></a>
<a href="https://github.com/iceyy-y"><img src="https://github.com/iceyy-y.png" width="50" style="border-radius:50%" alt="iceyy-y"></a>
<a href="https://github.com/arminazimi"><img src="https://github.com/arminazimi.png" width="50" style="border-radius:50%" alt="arminazimi"></a>
<a href="https://github.com/bdprk"><img src="https://github.com/bdprk.png" width="50" style="border-radius:50%" alt="bdprk"></a>
<a href="https://github.com/AbhijitK20"><img src="https://github.com/AbhijitK20.png" width="50" style="border-radius:50%" alt="AbhijitK20"></a>
<a href="https://github.com/offvine"><img src="https://github.com/offvine.png" width="50" style="border-radius:50%" alt="offvine"></a>
<a href="https://github.com/qwist1233-cpu"><img src="https://github.com/qwist1233-cpu.png" width="50" style="border-radius:50%" alt="qwist1233-cpu"></a>
<a href="https://github.com/fasyaziyan"><img src="https://github.com/fasyaziyan.png" width="50" style="border-radius:50%" alt="fasyaziyan"></a>
<a href="https://github.com/aplatogg"><img src="https://github.com/aplatogg.png" width="50" style="border-radius:50%" alt="aplatogg"></a>
<a href="https://github.com/hmphu"><img src="https://github.com/hmphu.png" width="50" style="border-radius:50%" alt="hmphu"></a>
<a href="https://github.com/Jairuss14"><img src="https://github.com/Jairuss14.png" width="50" style="border-radius:50%" alt="Jairuss14"></a>
<a href="https://github.com/sarthakshetty94"><img src="https://github.com/sarthakshetty94.png" width="50" style="border-radius:50%" alt="sarthakshetty94"></a>
<a href="https://github.com/CyberJoy1995"><img src="https://github.com/CyberJoy1995.png" width="50" style="border-radius:50%" alt="CyberJoy1995"></a>
<a href="https://github.com/wtfmangs"><img src="https://github.com/wtfmangs.png" width="50" style="border-radius:50%" alt="wtfmangs"></a>
<a href="https://github.com/flaviomartil"><img src="https://github.com/flaviomartil.png" width="50" style="border-radius:50%" alt="flaviomartil"></a>
<a href="https://github.com/isMeeet"><img src="https://github.com/isMeeet.png" width="50" style="border-radius:50%" alt="isMeeet"></a>
<a href="https://github.com/Fourfire-lee"><img src="https://github.com/Fourfire-lee.png" width="50" style="border-radius:50%" alt="Fourfire-lee"></a>
<a href="https://github.com/firefly293"><img src="https://github.com/firefly293.png" width="50" style="border-radius:50%" alt="firefly293"></a>
<a href="https://github.com/AdrianZhaoDev"><img src="https://github.com/AdrianZhaoDev.png" width="50" style="border-radius:50%" alt="AdrianZhaoDev"></a>
<a href="https://github.com/j-w-i"><img src="https://github.com/j-w-i.png" width="50" style="border-radius:50%" alt="j-w-i"></a>
<a href="https://github.com/sakshamzip2-sys"><img src="https://github.com/sakshamzip2-sys.png" width="50" style="border-radius:50%" alt="sakshamzip2-sys"></a>
<a href="https://github.com/tuandtb0801"><img src="https://github.com/tuandtb0801.png" width="50" style="border-radius:50%" alt="tuandtb0801"></a>
<a href="https://github.com/Amerss"><img src="https://github.com/Amerss.png" width="50" style="border-radius:50%" alt="Amerss"></a>
<a href="https://github.com/Juste012"><img src="https://github.com/Juste012.png" width="50" style="border-radius:50%" alt="Juste012"></a>
<a href="https://github.com/VABorgia"><img src="https://github.com/VABorgia.png" width="50" style="border-radius:50%" alt="VABorgia"></a>
<a href="https://github.com/DerekGang"><img src="https://github.com/DerekGang.png" width="50" style="border-radius:50%" alt="DerekGang"></a>
<a href="https://github.com/battlecodex"><img src="https://github.com/battlecodex.png" width="50" style="border-radius:50%" alt="battlecodex"></a>
<a href="https://github.com/Wirowo"><img src="https://github.com/Wirowo.png" width="50" style="border-radius:50%" alt="Wirowo"></a>
<a href="https://github.com/Adihtya"><img src="https://github.com/Adihtya.png" width="50" style="border-radius:50%" alt="Adihtya"></a>

---

## Support skillshare ❤️

skillshare is free and open source.

If skillshare saves you time, consider buying me a coffee.
Every contribution helps with ongoing development, cross-platform testing,
documentation, and maintenance.

[☕ Buy me a coffee](https://ko-fi.com/williehung)

You can also help by giving skillshare a ⭐ on GitHub!

## Star History

<a href="https://star-history.dera.page/runkids/skillshare">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://star-history.dera.page/svg?repos=runkids/skillshare&theme=dark" />
   <source media="(prefers-color-scheme: light)" srcset="https://star-history.dera.page/svg?repos=runkids/skillshare" />
   <img alt="Star History Chart" src="https://star-history.dera.page/svg?repos=runkids/skillshare" />
 </picture>
</a>

---

## License

MIT
