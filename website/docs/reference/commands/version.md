---
sidebar_position: 6
description: Reference for skillshare version, which prints the installed version and explains how update notifications detect Homebrew, Nix and PyPI installs.
---

# version

Show the current skillshare version.

## When to Use

- Check which version you're running before reporting a bug
- Verify an upgrade was successful
- Compare your version against [the latest release](https://github.com/runkids/skillshare/releases)

## Synopsis

```bash
skillshare version
skillshare -v
skillshare --version
```

## Example Output

```
skillshare version 0.16.6
```

## Update Notifications

When a newer version is available, `skillshare` displays an update notification after commands that support it. The notification is **Homebrew-aware**: if skillshare was installed via Homebrew, it queries `brew info` for the latest formula version and suggests `brew upgrade skillshare`; otherwise it checks GitHub releases and suggests `skillshare upgrade`.

Detection is automatic — skillshare resolves its own executable path and checks whether it resides under a Homebrew Cellar prefix (e.g. `/opt/homebrew/Cellar/skillshare/`). A binary under `/nix/store/` checks GitHub releases. It suggests `nix profile upgrade skillshare` when the binary is in your `nix profile`, and otherwise tells you to update skillshare in your Nix configuration and rebuild. A binary installed from the `skillshare-cli` package by uv, pipx, pip or pixi checks PyPI, where its installer updates from, and suggests that installer's command, such as `uv tool upgrade skillshare-cli`. A binary in a pixi environment from the `skillshare` conda package checks GitHub releases and suggests `pixi global update skillshare` or, in a pixi project, `pixi upgrade skillshare`.

Version checks are cached for 24 hours at `~/.cache/skillshare/version-check.json`. Each automatic check waits at most one second for GitHub or PyPI. A failed check counts too, so skillshare asks again after 24 hours.

## See Also

- [upgrade](./upgrade.md) — Upgrade to latest version
- [doctor](./doctor.md) — Full environment diagnostics
- [status](./status.md) — Show sync state including version info
