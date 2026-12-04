---
sidebar_position: 1
type: Reference
title: Targets
description: Explains skillshare targets, the AI CLI skill directories it syncs to, with commands to list, inspect, add, remove, and change the sync mode of a target, and how init auto-detects them.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:48:24Z" }
---

# Targets

Targets are AI CLI skill directories that skillshare syncs to.

## Overview

```mermaid
flowchart LR
    SRC["Source"]
    TGT_CLAUDE["claude &nbsp; ~/.claude/skills"]
    TGT_CURSOR["cursor &nbsp; ~/.cursor/skills"]
    TGT_CODEX["codex &nbsp; ~/.agents/skills"]
    TGT_GEMINI["gemini &nbsp; ~/.gemini/skills"]
    TGT_MORE["... &nbsp; 80 supported"]

    SRC -->|sync| TGT_CLAUDE
    SRC -->|sync| TGT_CURSOR
    SRC -->|sync| TGT_CODEX
    SRC -->|sync| TGT_GEMINI
    SRC -->|sync| TGT_MORE
```

## What do you want to do?

| I want to... | Read |
|--------------|------|
| See which AI CLIs are supported | [Supported Targets](./supported-targets.md) |
| Add a target not in the built-in list | [Adding Custom Targets](./adding-custom-targets.md) |
| Configure sync mode, filters, or paths | [Configuration](./configuration.md) |

## Quick Links

| Topic | Description |
|-------|-------------|
| [Supported Targets](./supported-targets.md) | Complete list of 80 supported AI CLIs |
| [Adding Custom Targets](./adding-custom-targets.md) | Add any tool with a skills directory |
| [Configuration](./configuration.md) | Config file reference |

---

## Common Operations

### List targets

```bash
skillshare target list
```

The dashboard's **Targets** page shows the same list with each target's status:

![Targets page listing each Agent with status and MCP server count](/img/targets-list.png)

### Show target details

```bash
skillshare target claude
```

### Change sync mode

```bash
skillshare target claude --mode symlink
skillshare sync
```

### Add custom target

```bash
skillshare target add myapp ~/.myapp/skills
skillshare sync
```

### Remove target

```bash
skillshare target remove claude
```

---

## Auto-Detection

When running `skillshare init`, installed AI CLIs are automatically detected and added as targets.

Only paths that exist are added. See [Supported Targets](./supported-targets.md) for the full list of checked paths.

---

## Related

- [Source & Targets](/docs/understand/source-and-targets) — Core concepts
- [Sync Modes](/docs/understand/sync-modes) — Merge, copy, symlink
- [Commands: target](/docs/reference/commands/target) — Target command details
