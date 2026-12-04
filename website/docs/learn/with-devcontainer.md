---
sidebar_position: 5
type: Tutorial
title: Using skillshare in Dev Containers
description: How to install and sync skillshare from postCreateCommand in a VS Code devcontainer.json, add project skills, run it in GitHub Codespaces and test in isolation with ssenv.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:33:23Z" }
---

# Using skillshare in Dev Containers

> Open in VS Code, skills are ready — no local install needed.

## Prerequisites

- [VS Code](https://code.visualstudio.com/) with [Dev Containers extension](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)

## How It Works

VS Code Dev Containers let you develop inside a Docker container. You define the environment in `.devcontainer/`, and VS Code handles the rest — open the project, click "Reopen in Container", and everything is ready.

skillshare fits naturally into this workflow. Add it to `postCreateCommand` and skills are installed and synced when the container starts.

## Setup

Add two things to your `.devcontainer/devcontainer.json`:

```json
{
  "postCreateCommand": "curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh && export PATH=\"$HOME/.local/bin:$PATH\" && skillshare init --no-copy --all-targets --no-git --no-skill && skillshare sync"
}
```

The PATH export applies to this setup command. For later terminals, add `export PATH="$HOME/.local/bin:$PATH"` to your shell config inside the container (such as `~/.bashrc`).

That's it. When a team member opens the project in VS Code and clicks "Reopen in Container":

1. skillshare is installed automatically
2. `init` runs without prompts — adds all detected AI CLI targets and skips importing existing skills, git and the built-in skill
3. `sync` delivers skills to all targets

## Adding Project Skills

For team-shared skills, commit a `.skillshare/` config to the repo:

```bash
# Inside the container
skillshare init -p
skillshare install your-org/team-skills -p
```

Then commit and update `postCreateCommand` to also sync project skills:

```json
{
  "postCreateCommand": "curl -fsSL https://raw.githubusercontent.com/runkids/skillshare/main/install.sh | sh && export PATH=\"$HOME/.local/bin:$PATH\" && skillshare init --no-copy --all-targets --no-git --no-skill && skillshare sync && skillshare sync -p"
}
```

Now every team member gets the same skills when they open the container.

## GitHub Codespaces

The same `.devcontainer/` config works in Codespaces with no changes. Codespaces runs `postCreateCommand` the same way VS Code does.

## Isolated Testing with ssenv

Inside the devcontainer, `ssenv` lets you create isolated skillshare environments for parallel testing. Each environment gets its own `HOME` directory with separate config, skills, and targets.

| Command | What it does |
|---------|-------------|
| `ssnew <name>` | Create a new isolated environment |
| `ssuse <name>` | Switch to an environment |
| `ssback` | Return to the original environment |
| `ssls` | List all environments |
| `ssrm <name>` | Delete an environment |

```bash
ssnew demo && ssuse demo    # Create and switch
ss init && ss sync          # Commands run in isolation
ssback                      # Return to original
```

This is useful for testing config changes or skill installations without affecting your main setup.

## What's Next?

- [Project skill setup →](/docs/how-to/sharing/project-setup)
- [Team sharing →](/docs/how-to/sharing/organization-sharing)
- [Sync modes explained →](/docs/understand/philosophy/sync-modes-explained)
