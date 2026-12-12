# Repository Architecture

Use when deciding which layer should own a change, tracing CLI or Web API data flow, or building an initial mental model of the codebase.

## Product Boundaries

skillshare's source of truth is either the global configuration directory (`~/.config/skillshare/` by default on macOS/Linux) or project-local `.skillshare/` state. The CLI transforms or synchronizes skills, agents, extras, MCP servers, hooks, and plugins into each AI tool's native locations. Never infer runtime behavior from README files or documentation alone; verify the current implementation and embedded configuration.

## HTTPS Archive Sources

`install/archive.go` downloads `.zip`, `.tar`, `.tar.gz` and `.tgz` URLs (`SourceTypeArchive`) and extracts them by their first bytes, not the extension, with one set of entry checks (`archiveExtractor.add`) into a temporary tree, then hands it to local discovery and the shared audited install. Metadata records the URL with a `#skill=` member selector and `content_hash`, except a URL with a query (`ArchiveURLRecordable`): its record is written without a source, which reconcile drops along with any declaration for that path, so the copy stays unmanaged and the dashboard refuses it as an edited source; `check.Plan` downloads each URL once. Install, check and update all compute `content_hash` with `memberContentHash`: the files a discovery scoped to the `#skill=` member copies through install's `copyDiscoveredSkill`, so a whole-archive install agrees with later checks, and the hash stays put when the dashboard rewrites SKILL.md and carries `FileHashes`. A repacked archive or another member's change is therefore not an update, and an update whose files match changes nothing. `MetadataEntry.IsArchive` recognizes these entries by type, and `SetSource` resets remote baselines when the dashboard edits a source.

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

`internal/memory` owns note discovery, bounded UTF-8 reads, content-version
writes/deletes/moves, backups, index inspection/link append, and scope/hash-marked
guidance. CLI `extras memory` and dashboard handlers share its store and existing
extra source resolution. Initialization preserves notes and creates missing
`INDEX.md`/`LEARNED.md`; the source-only extra requires no targets. Dashboard
initialization requires both readable starters and the configured extra; note
creation repairs missing starters before using the refreshed index. Unsupported
notes remain listed and do not block valid notes. Explicit dashboard index actions
append at EOF with version checks/backups; failed linking preserves a created
note. Broken links are reported without rewriting user-owned index sections.
Prepared writes and deletions recheck the version after backup immediately before
replacement/removal; new notes use exclusive creation to reject concurrent creates.

`Note` includes the file's UTC `modified_at` and a `starter` flag for content that
exactly matches an untouched built-in starter. The dashboard lists up to four
recently modified readable non-starter notes and links to the existing Memory
browser; its summary uses the unfiltered notes even while searching.
The dashboard uses `/api/extras/memory/recent`: it counts entries from metadata
and reads at most the two starters and four recent candidates. The full list and
content APIs remain available to the Memory browser. Preview expansion is a
browser preference shared across notes; collapsed previews allow 360 px.

`handler_memory_guidance.go` only resolves existing target read chains and
instruction assignments into `memory.GuidanceInput` (including which file
receives a new block) and converts results to JSON;
`internal/memory/guidance_plan.go` owns status, plan, and apply
(`GuidanceStatus`, `PlanGuidance`, `ApplyGuidance`), tested against a temp
directory. Plan returns per-file before/after content, skips, reader/size
warnings, and a token; apply recomputes it before backed-up writes, and a
callback lets the server sync shared copies after each written file. Each file
is checked against its reviewed content and existence before writing, including
after backup. A later conflict preserves that file and reports
`memory_guidance_stale` in the partial result alongside applied paths.
New guidance files use exclusive creation; a competing creator also produces
`memory_guidance_stale` without overwriting its file.
It preserves other content, assignments, and connection modes.
Each block records its update mode (`passive`, the default and unmarked, or
`active`) in its begin marker, and status is checked against that mode's text.
Plan and apply take a mode per target; a target left out keeps its block's mode.
Targets reading one file share its block, so different modes for one file are
rejected. A target whose live chain holds blocks of both modes is
broken/`mixed_modes`; switching a target that reads blocks in several files is
skipped as `multiple_blocks`, since rewriting one file would leave the others.
Intact outdated blocks can be updated after review; modified/malformed blocks
are protected. Non-UTF-8 instruction files are reported as broken/unsupported
and skipped without rewriting their bytes; instruction files have no size
cap, and known character limits are review warnings. Guidance paths inside a project are relative to the project root;
external sources remain absolute. GET reports file-based configuration state,
never agent reads. Fresh-session read events provide manual verification only.

Memory tools copy a three-step cross-session trial (save, read, cleanup), a
session retrospective, and a Dreaming prompt for the current source. Dashboard and Memory
share the same dialog; the recent endpoint includes the resolved source root
without extra note reads. Retrospectives review available session evidence
for durable lessons and separate memory proposals from project-check advice.
Dreaming can synthesize saved lessons with multi-session provenance; no private
history scan or transcript archive is required. Three inline modes show concise
steps with full scoped prompts collapsed by default. Tools stay disabled until
the overview confirms global/project scope and, for projects, the project root.
Both review prompts require versioned CLI writes and stop on a source mismatch,
unavailable CLI, or conflict. The built-in skill routes
to `references/memory-review.md` for host-owned review and approved versioned
writes. Reading guidance suggests review opportunities once, without starting
one. The read prompt omits the test value. Both guidance modes request
decision/lesson provenance and
successful-write reports naming the content, scope and file path. Existing
blocks update only through the reviewed guidance flow. Prompts do not execute
agents or provide read telemetry.

The Memory tab uses the shared tree/Markdown editor. Conflicts retain drafts,
display latest saved content, and require confirmation before a version-checked,
backed-up replacement. History/restore links filter Backup Files by absolute
note path, and a requested path without backups shows an empty state.
Windows history links compare normalized separators while backup API calls retain
the native path; POSIX names retain literal backslashes. Project
backup scope includes its configured memory source even outside the repository;
without a configured memory extra, external backup access remains denied.
Backup handlers hold the configuration lock from scope validation through reads
or restore writes, so removing a memory extra cannot invalidate an active check.
Initialization failures, including partial file creation, are logged.
Dashboard move/rename preserves note content and permissions, creates
missing parent folders, rejects stale versions and existing destinations, and
backs up the source path. Links and path-keyed history remain at their original
paths; index inspection reports broken links after a move. Native automatic
memory, telemetry, and Obsidian integration are outside this boundary.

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

`shared.path` in `config.yaml` names a shared settings file (`version: 1`, `extras` only). `decodeConfig` ends with `loadSharedFile` (`internal/config/shared_file.go`): it runs `CheckSharedFile` on the exact bytes (built-in `hardcoded-secret` rules through `audit.SecretMatches`, URL credentials, parse position only, version, key allowlist), resolves relative paths against the file's folder, drops names `shared.skip.extras` matches and names `config.yaml` declares, and keeps the rest in the unexported `sharedFileExtras`. `TopLevelExtras()` (`Extras` plus those) feeds `EffectiveExtras()` and `ValidateExtras`; `Save` never sees them. An unusable file sets `SharedFileErr()` (a `SharedFileUnavailable` with reason and locations, never values) and merges nothing; load still succeeds. `RefuseSharedOwned` guards the extras commands, the list TUI and the extras and shared-instructions routes (`shared_owned`, 409); global `sync extras`, `sync --all` and the dashboard extras sync and pull refuse while the file is unusable (`shared_unavailable`). `SharedFileStatus()` reaches `status`, `doctor` (`shared_settings`) and `sharedFile` on `GET /api/git/status` and `GET /api/config`, which the Git Sync and Config pages show as a warning. Publication (`shared_file_publish.go`): CLI and dashboard `commit`/`push` refuse through `CheckSharedWorktree` when `SharedFileErr()` names a file inside the Git root (409 `shared_unavailable`), and `push` runs `CheckSharedOutgoing` before staging and again right before upload (after any `--pull`, on the reloaded config): `CheckSharedWorktree` again, then `CheckSharedFile` on outgoing non-symlink blobs of `config.shared.yaml` and the pointer's `sharedNames` (as tracked and resolved) and `CheckSharedFilePrivacy` on the rest, under every in-root absolute name a persisting `loadConfig` recorded through `rememberSharedNames` in `ProjectStateDir()/shared/<ProjectConfigIdentity>.yaml` (409 `unpushed_shared_history`; state or Git failures 500). `runExtraTarget` records each delivery of a shared extra (`ExtraRunOptions.Placements`; the extra with its one target, the mode sync used, and `placed`: each `ExtraResult.Placed` name, a link made or kept (empty) or a written copy (sha256); a copy already identical is not recorded; a failed save fails the target and `rollbackPlaced` undoes only what the run changed; unreadable state refuses the extras sync) as `extras` in the machine-local shared state (`ProjectStateDir()/shared/<id>.yaml`); `sync.DetachSharedExtras` clears recorded deliveries that `departing` finds no effective extra delivers, before every unscoped global extras sync (CLI `sync extras`, `sync --all`, `pull`; dashboard unscoped `/api/extras/sync`, pull); a named `/api/extras/sync` (no `project`) or `extras list` TUI sync passes the name so only that extra's records detach. For merge and copy folders `detachPlaced` checks only recorded names, never walking the folder or reading the source: a `PrunableLink` link or hash-matching copy is removed, anything else goes to `Retained`; single files and `symlink` mode use `clearExtraDelivery`. Instruction-file handlers call `SyncExtraTarget`/`SyncExtraFile` directly and record nothing.

`ProjectStateDir` isolates Windows registrations from the default config Git root using LocalAppData. Registry and locks share `ProjectConfigIdentity`, keyed by the resolved config destination, including the legacy Windows migration alias. Prepared local writes check shared/local bytes and config-link destination before detach and rename. Shared-writer concurrency outside this service remains separate.
