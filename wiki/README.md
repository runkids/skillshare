# skillshare Wiki Router

The wiki stores development background, procedures, references, and history, but no task needs all of it at once. Rules that apply to every task live in the root `AGENTS.md`. `wiki/ai-context.json` is the only source of truth for topic-to-source mappings.

```sh
python3 scripts/ai-context.py list
python3 scripts/ai-context.py <topic>
```

## Task Routing

| Topic | Use when | Main sources |
|---|---|---|
| `architecture` | Tracing repository structure, data flow, or CLI/Web API boundaries | `architecture.md` |
| `install-sources` | Changing installs, checks or updates from HTTPS archives or a CLI's own install command, or how the dashboard lists a Git repository | `install-sources.md` |
| `cli-development` | Adding or changing Go CLI commands, flags, handlers, TUIs, or mutating behavior | `cli-development.md` |
| `testing` | Building, testing, reproducing bugs, or using the devcontainer/ssenv | `testing.md`, `CONTRIBUTING.md` |
| `e2e-runbooks` | Writing or running `ai_docs/tests` E2E runbooks, or verifying on a Windows guest | `e2e-runbooks.md` |
| `frontend` | Changing React, CSS, layout, or visual behavior in the dashboard or website | `frontend.md`, `website/AGENTS.md` |
| `motion` | Designing or building an animation that explains what a dashboard feature does | `motion.md` |
| `feature-guide` | Adding a user-facing feature, a new dashboard page or a more complex screen: it may need a film in the feature guide | `feature-guide.md` |
| `memory` | Changing shared memory notes, `extras memory`, reading guidance, or the dashboard Memory tab | `memory.md` |
| `herdr` | Changing the native Herdr panel, gallery packages, or layout integration | `herdr.md`, `herdr/AGENTS.md` |
| `documentation` | Updating README files, website docs, flags, translations, or the built-in skill | `documentation.md`, `CONTRIBUTING.md` |
| `release` | Writing changelogs or release notes, bumping versions, tagging, or releasing | `release.md` |
| `audit` | Running read-only consistency audits | `audit.md` |
| `pull-requests` | Opening a pull request or handling its review comments, including Codex review | `pull-requests.md` |
| `ai-context` | Maintaining router topics, budgets, and orphan checks | `ai-context.md` |

Run `make docs-check` after changing topics. See [router maintenance](ai-context.md) for search, packing and review commands. This table is the human entry point; the JSON configuration controls what the loader renders.

## History (Milestone Logs; Read on Demand)

Completed milestones are recorded here and read only when relevant.

| File | Contents |
|---|---|
| [OMP native support](history/omp-native-support.md) | Native MCP/Hooks, safe Extension selection, bounded Plugin support and shared-cache blocker |
| [Shared memory notes](history/extras-memory.md) | Shared Markdown source, CLI/API/dashboard, archive and restore, keyword hints, recap, review prompts, versioned edits and native memory boundaries |
| [Git hooks management](history/git-hooks-management.md) | Config-mode destinations, includes, ownership, native verification and execution limits |
| [Native hooks management](history/hooks-management.md) | Native formats, CLI/dashboard scope, ownership and verification evidence |
| [MCP: Pi built-in only and tool policy](history/mcp-pi-builtin-tool-policy.md) | 0.23.0 Pi migration, per-Agent tool policy translation, evidence and limits |
