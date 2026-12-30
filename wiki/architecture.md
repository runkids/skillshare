# Repository Architecture

Use when deciding which layer should own a change, tracing CLI or Web API data flow, or building an initial mental model of the codebase.

## Product Boundaries

skillshare's source of truth is either the global configuration directory (`~/.config/skillshare/` by default on macOS/Linux) or project-local `.skillshare/` state. The CLI transforms or synchronizes skills, agents, extras, MCP servers, hooks, and plugins into each AI tool's native locations. Never infer runtime behavior from README files or documentation alone; verify the current implementation and embedded configuration.

Archive and command install sources have [their own topic](install-sources.md).

## Repository Map

| Path | Responsibility |
|---|---|
| `cmd/skillshare/` | CLI entry point, flag parsing, mode routing, TUIs, and command orchestration |
| `internal/config/` | Global/project configuration, registry, migrations, and target resolution; `targets.yaml` defines built-in targets |
| `internal/<domain>/` | Domain logic such as install, sync, audit, MCP, hooks, plugins, and backup |
| `internal/server/` | Dashboard HTTP API; routes are registered in `server.go` and handlers live in `handler_*.go` |
| `internal/testutil/` | Shared isolated `Sandbox` and CLI runner for integration tests |
| `tests/integration/` | CLI integration tests |
| `ui/` | React 19 and Vite dashboard; its API client corresponds to `internal/server/` |
| `website/` | Docusaurus public documentation and marketing pages |
| `ai_docs/tests/` | Reproducible CLI E2E runbooks |
| `herdr/` | Herdr panel mod; it parses the CLI's `--json` output (`list`, `diff`, `check`, `status`, `mcp list`, `plugin list`, `hooks list`, `extras list`, `extras memory list`, `audit`), so changing those shapes means updating `herdr/skillshare/mods/skillshare/model.js` and `loader.js`; hook entries count separately from filtered diagnostic notices, and unnamed native changes retain pending Sync scope |
| `skills/skillshare/` | Built-in skill for skillshare users, not internal development instructions |
| `schemas/` | Public YAML/JSON schemas; inspect these when configuration shapes change |
| `scripts/`, `Makefile`, `mise.toml` | Build, test, devcontainer, and verification entry points |

## Request Flow

A typical CLI request follows this path:

1. The `commands` map in `cmd/skillshare/main.go` dispatches the command.
2. `cmd/skillshare/<command>.go` parses flags and selects global or project mode.
3. `cmd/skillshare/<command>_*.go` composes domain operations, prompts, and output.
4. `internal/<domain>/` performs filesystem, Git, configuration, or audit logic.
5. Mutating operations write to `operations.log` through `internal/oplog`; security scans use the audit log.

A typical dashboard request follows this path:

1. `ui/src/api/client.ts` sends the request.
2. A route registered in `internal/server/server.go` enters `handler_<domain>.go`.
3. The handler uses the same `internal/` domain package as the CLI. Do not duplicate core behavior in the frontend or handler.
4. Project/global differences use the server mode and existing helpers rather than a separate data model.

## Shared Memory Notes

`internal/memory` owns the notes of the `memory` extra: store, recall, brief,
doctor, archive, recap, handoffs and reading guidance. CLI `extras memory` and
the dashboard handlers share it. Load the `memory` topic for its rules.

## Sources of Truth

- Command flags and behavior: `cmd/skillshare/*.go`.
- Target names, aliases, and default paths: `internal/config/targets.yaml`.
- Built-in audit rules: `internal/audit/rules.yaml` and related table-driven analyzers.
- Public configuration contracts: `schemas/*.json` and configuration parsing/validation code.
- Dashboard design values: `ui/src/styles/*.css` and `ui/src/index.css`.
- Website design values: `website/src/css/custom.css` and page CSS modules.
- Build and test commands: `Makefile`, `mise.toml`, and CI workflows.

## Trace Checklist

Before changing code:

1. Search for the existing symbol, flag, or route and find its definition, callers, and tests.
2. Determine whether both global and project mode are affected.
3. If the CLI and Web API expose the same behavior, verify that they share domain logic.
4. For state changes, inspect backup, rollback, oplog, dry-run, and audit implications.
5. Load `documentation` for public contract changes, `cli-development` for implementation, and `testing` before execution.

## Project registration overlay

`Config` loads shared `projects` then a versioned machine-local overlay. Local entries replace whole normalized roots; exclusions hide shared entries only here. Effective `Projects` expands into targets for sync consumers; a project's `extras` resolve (source under `extras/projects/<name>`, targets against the folder) into `Config.EffectiveExtras()` as `<name>@<extra>`, which sync (including `project sync`), status, diff, doctor, git exclude and the dashboard's extras list, diff and sync read. Editing a project extra goes through `projects.Service.EditExtras` (CLI `extras <project>@<extra>`, the dashboard's name-keyed `/api/extras` routes and the list TUI), which edits the raw `ManagedProject.Extras`, validates the candidate, prunes what stops being delivered when asked, and saves in the layer that declares the project; the commands that edit top-level extras keep using `Config.Extras`, so Save never writes the project ones back; `ValidateExtras` also refuses a top-level directory extra whose source holds a declared project extra's source. General Save/PrepareSave projects back to shared declarations; local registrations never leak into shared config. `internal/projects.Service` edits both layers through `config.PrepareProjectLayers`: a new project goes to the layer `projects_storage` or the caller picks (shared by default), and edits and removals stay in the owning layer. A change to both layers (`share`, removal of an override with `Shared`) writes `config.yaml` before the local registry, so an interrupted write keeps the project. Dashboard target conversion remains a shared single-file write and refuses hidden roots. Raw editor decoding validates the submitted shared document plus overlay. With `git_exclude` (default `projects_git_exclude`), `internal/gitexclude.Reconcile` runs after every non-dry sync path (CLI `sync`, extras sync, `project sync`, dashboard sync), after `projects.Service.Put`, and in the server after `saveAndReloadConfig` and an added instructions location (projects with it on) and after a raw config edit (every project) and rewrites one `# BEGIN/END SKILLSHARE PROJECT <root>` block per project in the checkout's `git rev-parse --git-path info/exclude`; `sync.ProjectDeliveries` derives the paths from config plus disk, so a partial sync still lists everything delivered. Tracked paths are left out (doctor `project_git_exclude` warns); `project remove` clears the block.

`ProjectStateDir` isolates Windows registrations from the default config Git root using LocalAppData. Registry and locks share `ProjectConfigIdentity`, keyed by the resolved config destination, including the legacy Windows migration alias. Prepared local writes check shared/local bytes and config-link destination before detach and rename. Shared-writer concurrency outside this service remains separate.
