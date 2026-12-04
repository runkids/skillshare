---
sidebar_position: 9
type: Explanation
title: Comparing Skill Management Approaches
description: A feature comparison of Vercel's npx skills v1.10.0 and skillshare, with guidance on choosing between them and migrating to skillshare.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:33:23Z" }
---

# Comparing Skill Management Approaches

Both **Vercel's `npx skills`** and **Skillshare** manage skills across multiple AI tools. The difference is not “one installs, the other syncs.” Choose by what you need to manage: skills, or a broader AI working environment.

This comparison uses the published **skills v1.10.0** [package metadata](https://registry.npmjs.org/skills/1.10.0) and its [official CLI reference](https://github.com/vercel-labs/skills/blob/45961128e9e3ef2e3e7d4214bef9d4a1a3949bd6/docs/commands.md). It is a versioned comparison, not a claim about every installer.

## Architecture at a Glance

### npx skills: Skill discovery and management

[skills.sh](https://skills.sh) provides a discovery entry point. The CLI supports multiple agents, project and global installation, symlinks to a canonical copy or independent copies, update checks, and updates. Agent selection and confirmation can be supplied through flags; interactive prompts are not mandatory.

It also records installed skills in lock files. Its `install` and `sync` commands restore projects from the lock and synchronize skills from npm dependencies, so it is not accurate to describe it as stateless or install-only.

### Skillshare: A managed environment across tools

Skillshare keeps source resources and target configuration separate, then synchronizes them to your tools. Beyond skills, it manages agent definitions, rules and other extras, MCP connection settings, and native hooks for supported clients. A local Web dashboard provides a visual management interface.

The useful distinction is managing these resources together across tools, machines, and team workflows—not exclusive ownership of symlinks or multi-agent installation. Resource formats and client capabilities still differ; not every resource works in every tool.

## Feature Comparison

| Capability | npx skills v1.10.0 | Skillshare |
|------------|-------------------|------------|
| **Discovery** | skills.sh and `skills find` | CLI search and local Web dashboard |
| **Multiple agents and scopes** | Multiple agents; project and global installs | Configured targets; project and global modes |
| **Shared skill files** | Symlinks to a canonical copy; copy option | Source directory with merge, copy, or directory-symlink modes |
| **Updates** | `skills check` (exits 1 on updates or local changes) and `skills update`; `update --discover` installs new skills from tracked Git sources | `skillshare check` (add `--exit-code` to exit 1 when anything is not up to date; lists skills added to a source repository) and `skillshare update`; `update --discover` installs those new skills |
| **Security audit** | Security audits on skills.sh for skills from public GitHub repositories; `update` asks in a terminal and installs with a warning under `-y` or without one; `--bypass-audit` skips the checks | Local [audit engine](/docs/understand/audit-engine) scans skill files on install and update, private repositories included; asks in a terminal (`install --track` blocks instead) and blocks without one; `--skip-audit` skips it |
| **Project restoration** | `skills install` with no source restores supported sources from `skills-lock.json` | Declarative skill configuration and source resources (see [manifest](/docs/understand/declarative-manifest)); `install -p` restores remote skills at the commits in `.skillshare/skills.lock.json` |
| **CI lock check** | `--frozen-lockfile` fails instead of changing `skills-lock.json`; the default in CI | `install -p --frozen` fails instead of changing the lock; opt-in |
| **npm project sync** | `skills sync` reads installed dependencies and `package.json` skill declarations | Source-to-target synchronization; not the same npm dependency workflow |
| **Cross-machine workflow** | Project lock restoration and npm sync can help rebuild project skills | Git-backed `push` / `pull`, scoped by `git_root` |
| **Beyond skills** | The cited CLI reference focuses on skills | Agent definitions, extras such as rules, MCP settings, and hooks for supported clients |
| **Local management and recovery** | The cited CLI reference does not document a local dashboard or target-backup commands | `skillshare ui`, target backups and restore, plus managed-file recovery |
| **Runtime** | Node.js and npm/npx | Go binary; Git required for Git-backed operations |

### What `install` and `sync` cover

- **`skills install`** with no source (`experimental_install` before 1.9, still an alias) restores supported lock entries into `.agents/skills/` and links them into agent directories (copies for skills recorded in copy mode): those given with `--agent`, otherwise the agents last selected, otherwise the agents it detects. It does not install npm dependencies. Installed skills whose files match the lock's content hash are not fetched again and only get the agent links they are missing; skills whose files differ are restored from their source, and `--force` reinstalls every skill. Frozen-lock mode checks content hashes and is the default in CI.
- **`skills sync`** (`experimental_sync` before 1.9, still an alias) links skills shipped by installed npm dependencies and resolves skill declarations in `package.json`. It tracks these in `skills-lock.json`, removes skills no longer provided, and preserves separately added skills. Copies require another sync after dependency updates.

These are real synchronization and restoration capabilities, but they are not a backup of an entire AI tool configuration.

## Choosing the Right Tool

**Stay with npx skills** if you mainly want to discover, install, and update public or private skills—even across several agents. It is also a reasonable fit when you want skills to follow npm project dependencies.

**Choose Skillshare** when the problem extends beyond installing skills: “I use Claude Code and Codex, and I want to carry my managed skills, rules, MCP settings, and supported hooks to another machine.” Its source/target configuration, Git workflows, local dashboard, and recovery tools address that broader management job.

Portability still needs setup: choose the Git scope, configure targets on the destination, and provision credentials and external dependencies separately. `push` defaults to the skills source; it does not automatically publish all configuration or back up the whole machine. See [Git root scope](/docs/reference/commands/push#git-root-scope) and [sync](/docs/reference/commands/sync).

## Migrating to Skillshare

You do not need to replace a working installer immediately. Move only the resources you want Skillshare to own, and avoid having both tools update or remove the same managed skill.

Migration is not currently a lossless lock import: collected skills are local copies without the original repository tracking. Reinstall from the recorded source if you need subsequent Skillshare updates. Back up and preview before handing over ownership; follow the [npx skills migration guide](/docs/how-to/advanced/migration#from-npx-skills) rather than treating collection alone as a complete migration.

## See Also

- [Migration](/docs/how-to/advanced/migration)
- [Core Concepts](/docs/understand)
- [Backup](/docs/reference/commands/backup)
