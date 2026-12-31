---
name: skillshare
description: |
  Manage skills, agents, extras, hooks, plugins, and MCP connection settings with the Skillshare CLI.
  Use when the user asks to configure or run Skillshare, install or sync resources
  across AI tools, manage shared memory notes, hand off project work, review a
  session for lessons, tidy past notes, dream over saved memories, find decisions,
  recover deleted notes, handle /skillshare memory requests (整理記憶、做夢、回顧、交接),
  import MCP settings, manage targets and project folders, audit skills, recover backups,
  or troubleshoot Skillshare configuration and sync. Covers global and project modes,
  noninteractive automation, and guidance for the terminal UI.
argument-hint: "memory <request> | [command] [target] [--json] [--dry-run] [-p|-g]"
metadata:
  version: v0.38.10
---

# Skillshare CLI

Use Skillshare to maintain a source and distribute resources to configured targets.
Read only the reference relevant to the requested operation; the routing table is below.
Check `skillshare <command> --help` if the installed version differs from these examples.

## Memory requests

For `/skillshare memory 幫我整理過去記憶`, `/skillshare memory 幫我做夢`,
or any memory request in the user's language, **read [memory.md](references/memory.md)
first**. Interpret the request in the host agent. Use `skillshare extras memory`
for CLI operations. Tidy and Dream start with read-only evidence and end with
proposals for approval. Keep secrets and identifying details out of every output,
including notes, handoffs, `AGENTS.md` and other instruction files.

## Scope and resource selection

- Global config: `~/.config/skillshare/config.yaml`. Project config: `.skillshare/config.yaml`
  or `skillshare/config.yaml`; hidden wins when both exist. Use `-g` or `-p` explicitly
  when location matters instead of relying on auto-detection.
- Skills are directories containing `SKILL.md`; agents are single Markdown files.
  Source paths can be customized. Use the configured sources instead of assuming defaults.
- Tracked `skills/<known-agent>/<skill-path>/SKILL.md` copies form one logical skill
  per repository/prefix/suffix. Merge/copy select the exact agent variant (including
  aliases and account `agent:` identity). Recognition requires the same suffix under
  two distinct canonical agents. Compatible targets sharing a folder select the
  union of their agent identities; a universal-only target does not infer an agent.
  Status counts logical skills and physical variants; lists and sync operations retain
  physical names. Explicit targets/overrides and physical filters still apply.
  Whole-directory symlink mode exposes all variants. See [sync.md](references/sync.md).
- Use native agents targets for agents. Use extras for arbitrary file resources or when
  flattening/content transformation is required; `extension:` works only on extras targets.
- Shared memory notes live in the `memory` extra. Use `extras memory` to manage Markdown
  notes and reading guidance; nested paths such as `wiki/architecture.md` are supported.
  Use `recall` and `show --lines` for passages, `brief` for bounded context and
  `doctor --suggest` for review candidates. Preview writes with `write --preview`.
  Replace body lines with `--lines` and the last read `--version`. Ask before merging or archiving.
  For handoffs use `-p` in the project root or `-g` for work outside one project.
  For the latest, list `skillshare extras memory handoff -p --json` (or `-g` and
  exclude entries with `project`), compare `updated_at` and read `resume <id>`
  in the same scope. Explain the next step before acting.
  Preview deletion of completed handoffs with `--delete --version <hash>`. Apply only with approval.
  Read [extras.md](references/extras.md) for scope, version checks, and agent setup.
  For retrospectives, Dreaming or reviews with optional session evidence, read
  [memory-review.md](references/memory-review.md). The host agent performs the review;
  Skillshare never launches or schedules an agent.
- MCP uses its own receiving targets and source definitions. Read [mcp.md](references/mcp.md)
  before editing MCP settings or importing native configurations. Its Agent notes cover
  what is specific to Claude Code, Codex, OpenCode and Pi: scopes and files, names and
  credentials they refuse, Pi's built-in MCP and `piOptions`, OMP's native MCP and preserved enable/disable lists, the portable `tools` policy,
  upgrading Pi settings from 0.22, turning a global server off in one project, `mcp.projects` for many folders from
  one config (including `global: false` servers chosen per project with `use`), and `mcp serve` for Agents that cannot reach the synced skill folders.
- Plugins keep their native components together. Read [plugins.md](references/plugins.md)
  for installation, import, sync selection, updates, and native compatibility limits
  across Claude, Codex, Cursor, Antigravity, Pi, OMP, and OpenCode, including Pi packages from pi.dev
  and OMP marketplace plugins and standalone extension selection.
- Hooks preserve each Agent's native event map or extension/plugin code. Read
  [hooks.md](references/hooks.md) before import, synchronization or recovery.

## Execution rules

1. **Choose noninteractive inputs.** Supply names and selection flags supported by the
   specific command. Use `--no-tui` for plain output or `--json` where supported.
   Do not add `--force` simply to avoid a prompt: it can overwrite conflicts or override audits.
2. **Keep previews separate from writes.** Use `--dry-run` where supported. After changing
   skills or agents, sync the intended resource and scope. MCP and hooks mutations save source only
   unless `--sync` is supplied; `sync --all` also includes extras, MCP and hooks, but excludes plugins unless `--plugins` is added.
3. **Inspect audit blocks.** Review findings before choosing an override. `install --json`
   selects all when no skill/agent filter is given, preserves existing items unless
   `--force` is supplied, and retains
   the audit gate; it is not merely an output format. Read [install.md](references/install.md)
   and [audit.md](references/audit.md) before using it for automation.
4. **Use the matching recovery mechanism.** Uninstalled skills go to trash; native MCP
   entries use MCP backups. Do not substitute filesystem deletion for CLI uninstall.
5. **Keep credentials out of MCP definitions.** Use `{fromEnv: VARIABLE}` references.
   Managing settings does not require resolving secrets, copying OAuth credentials,
   starting servers, or probing their tools.
6. **Respect operation scope.** Local configuration work does not imply permission to
   commit, push, or publish. Run those commands when included in the user's request.

## Common workflows

### Inspect and diagnose

```bash
skillshare status --json
skillshare list --json
skillshare diff --json
skillshare doctor --json
skillshare mcp --json
```

`doctor` exits 1 when it finds errors. Audit uses `--format json`; JSON flags and
TUI availability vary by command. See the relevant reference rather than assuming parity.

For automatic release checks and notices, use `skillshare updates off` / `on`.
`skillshare updates check` explicitly checks the CLI version even when automatic
checks are off; see [status.md](references/status.md#updates) for the shared preference
and environment override. Installed resource-source checks are separate.

### Track an upstream repository or install selected skills

Choose the resource and scope before installing. Use `-g` for user-wide resources
or `-p` for this project; keep that scope on preview, apply, update, and sync.

| Intent | Command |
|--------|---------|
| Keep an upstream skill collection as one Git checkout | `skillshare install owner/repo --track --name team -g` |
| Install only named skills with their source metadata | `skillshare install owner/repo -s pdf,commit -g` |
| Install all discovered skills individually | `skillshare install owner/repo --all -g` |
| Manage a complete native plugin, including hooks/MCP | Use `plugin discover` and `plugin add`; see below |

For the scoped preview → apply → update → sync workflow, read
[install.md](references/install.md#track-a-collection-without-a-picker). It covers
following the latest upstream branch, rejected flag combinations, and target filters.

For project setup, use `init -p`, then `install -p` and `sync -p`. Rehydrate configured
remote dependencies with `install` without a source. For full flag details and agents,
read [install.md](references/install.md) and [sync.md](references/sync.md).

To use a local skills checkout in place, run `skillshare link <path> --enable`, then
`sync`; `skillshare unlink <name>` moves only the link to trash and
forgets the install records, audit acceptances and target overrides at or below that name.
In project mode, `config.yaml` entries and `skills.lock.json` pins stay, so a later
`install -p` can install a declared skill again if its folder is missing, including into another folder linked
under the same name. A metadata warning means the link
is gone but its record may remain; resolve the metadata error before installing again. Its target stays untouched. Read
[TROUBLESHOOTING.md](references/TROUBLESHOOTING.md) for how such links are followed.

### Disable or remove

```bash
skillshare disable 'draft-*' --dry-run
skillshare disable 'draft-*'
skillshare enable 'draft-*'
skillshare uninstall my-skill
skillshare sync
skillshare trash restore my-skill
skillshare sync
```

Run the requested operation, not this entire example sequence. Quote glob patterns so
Skillshare receives them unchanged. Disabling uses ignore rules; when a `✗` line says "still enabled" or
"still disabled", another rule decides that state, so edit the file it names.
Add `--json` to `disable` or `enable` for one JSON document with each argument's result.
Uninstall of installed
content uses trash. A skill or tracked repo with no folder here is removed as
metadata only (in project mode also from `config.yaml`), with no trash undo; see [install.md](references/install.md#uninstall)
for canonical names, occupied paths, and the limit after reconcile.

### Move skills into folders

```bash
skillshare move my-skill frontend --dry-run
skillshare move my-skill other-skill frontend
skillshare sync
```

Use `move` instead of `mv` for installed skills: it keeps their install records, so
nothing is downloaded again. It does not sync; run `sync` afterwards. Read
[install.md](references/install.md) for refusals and project mode.

### Project folders from the global config

```bash
skillshare project list --json
skillshare project localize ~/work/existing --dry-run
skillshare project add ~/work/app --target claude,codex --skills-mode copy --dry-run
skillshare project add ~/work/app --target claude,codex --skills-mode copy --sync
skillshare project add ~/work/suite --scan . --scan .worktrees --target codex --dry-run
skillshare project edit app --skills-include 'frontend-*'
skillshare project edit app --add-exclude legacy-review   # one pattern; keeps the others
skillshare project sync app --json
skillshare project remove app --dry-run --json
```

`project` always uses the global config, including inside a repo; it does not accept
`-p`. New projects are saved in `config.yaml`, or on this machine only with
`--machine-local` or `projects_storage: machine-local` (`--shared` overrides the setting);
`localize` and `share` move one between the two. `--git-exclude` lists what sync
delivers into the checkout's `.git/info/exclude` (default: `projects_git_exclude`). A project
entry's `extras` list syncs extras into that folder (edit with `extras <project>@<extra> -g`; see references/extras.md). Removing a local copy of a `config.yaml`
project keeps `config.yaml`'s version unless `--shared` is given. Edit filters replace lists. Removal detaches skills and keeps agent files;
JSON removal requires `--yes` unless previewing. `--scan DIR` also adds each Git checkout
below DIR with the same settings and only adds; rerun it after a new clone or worktree.
Read [targets.md](references/targets.md)
for saved-then-sync failures, retries, and partial removal results.

### MCP settings

```bash
skillshare mcp import --from claude --json
skillshare mcp add docs --url https://example.com/mcp --target claude --no-tui
skillshare sync mcp --dry-run --json
skillshare sync mcp
```

`--target` is singular and repeatable. A preview does not apply changes. For revisions,
editing, import conflicts, credentials, backups, and human-operated TUI commands, read
[mcp.md](references/mcp.md).

### Complete plugins

Use `plugin discover` and `plugin add` for a complete native package; `plugin import`
adopts an existing native installation. Run only the requested operation. Read
[plugins.md](references/plugins.md) before applying changes; it covers the scoped
upstream workflow, supported targets, and source-ref rules.
`plugin check/update` handles upstream changes; `sync plugins` reconciles target
selection. Plugins are excluded from `sync --all` unless `--plugins` is added.

### Skill hubs

```bash
skillshare hub add https://example.com/hub.json          # Save a hub source
skillshare hub add https://example.com/hub.json --label my-hub  # With custom label
skillshare hub add git@ghe.corp.com:team/skills.git --label ghe  # SSH/private/GHE hub source
skillshare hub list                                      # List saved hubs
skillshare hub default my-hub                            # Set default hub
skillshare hub remove my-hub                             # Remove a hub
skillshare hub index --source ~/.config/skillshare/skills/ --full --audit  # Build hub index
```
The active `follow_source_links` setting also applies to `hub index` (including
`--source`), built-in dashboard search, and Hub draft candidates.

## References

Read the matching file for command flags, examples, and limitations. Avoid loading all
references for a single task.

| Topic | File |
|-------|------|
| Native agents, selection, ignore rules, and recovery | [native-agents.md](references/native-agents.md) |
| MCP configuration, imports, TUI, and recovery | [mcp.md](references/mcp.md) |
| Native hooks, code bindings, scopes and recovery | [hooks.md](references/hooks.md) |
| Complete plugins, native lifecycle, and sync selection | [plugins.md](references/plugins.md) |
| Init flags | [init.md](references/init.md) |
| Sync/collect/commit/push/pull | [sync.md](references/sync.md) |
| Install/update/uninstall/move/new | [install.md](references/install.md) |
| Status/diff/list/search/check/updates | [status.md](references/status.md) |
| Security audit | [audit.md](references/audit.md) |
| Reviewing an untrusted skill before install | [audit-review.md](references/audit-review.md) |
| Trash | [trash.md](references/trash.md) |
| Operation log | [log.md](references/log.md) |
| Targets | [targets.md](references/targets.md) |
| Extras (rules/commands/prompts) | [extras.md](references/extras.md) |
| Natural-language memory requests, recall, cleanup and recovery | [memory.md](references/memory.md) |
| Session retrospectives and Dreaming over saved notes | [memory-review.md](references/memory-review.md) |
| Backup/restore | [backup.md](references/backup.md) |
| Troubleshooting | [TROUBLESHOOTING.md](references/TROUBLESHOOTING.md) |
