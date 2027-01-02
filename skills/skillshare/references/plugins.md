# Plugins

Plugins are complete native packages, not standalone skills. Keep their components
together. Install targets: `claude`, `codex`, `cursor`, `antigravity` (`agy` alias),
`antigravity-cli`, `copilot`, `muse`, `pi`, `opencode`, `omp`, and `herdr-app`. Grok supports native import/removal,
with trust/install handled in Grok. Kimi, Hermes, and Devin are discovery-only.
Read `targetDefinitions` from JSON output instead of assuming every format supports
all operations. `targetInfo` reports per-target components, version, and problems.

## Pi Roam

Only the owner of a running local default instance of Pi Roam 1.12.x can manage sources. On macOS and Linux, review the staged plugins and warnings, then select the plugins to enable. Pi Roam installs the entire source. Plugins enabled by default may run before Skillshare switches off unselected plugins. The separate **Pi Roam** section lists installed sources. Choose **Install and manage** to save the verified settings locally. For sources installed outside the dashboard, expand the source in **Plugins → Pi Roam**, choose **Manage with Skillshare** and confirm. This records the current settings without reinstalling or changing any switches. The page checks remote sources alongside other plugins. Review the version or commit and all affected plugins before updating a source. On Windows use the CLI for installation. If an older Pi account is named `pi-roam`, rename that account and its references first.

```bash
skillshare plugin list --target pi-roam -g --json
skillshare plugin add /absolute/path/to/plugins --target pi-roam -g
skillshare plugin import dir:/absolute/path/to/plugins --target pi-roam -g
skillshare plugin disable demo.one --target pi-roam -g --dry-run
skillshare plugin remove dir:/absolute/path/to/plugins --target pi-roam -g --dry-run
```

Use `enable` or `disable` with a plugin name. Use `inspect`, `update`, `retry` (failed sources), `unimport` (forget the binding) or `remove` with a source key. Removal affects every plugin, including disabled ones. Review dependencies and locked switches in Roam. Only `check` queries upstream for updates.

## Track an upstream plugin

Use `plugin add` to keep the native plugin's components together. Unlike a
skill collection, it does not use `install --track`. Choose global (`-g`) or
project (`-p`) scope explicitly and check discovery's `targetDefinitions` for
supported operations and scopes before adding targets.

```bash
skillshare plugin discover https://github.com/owner/plugin.git -g --json
skillshare plugin add https://github.com/owner/plugin.git --name demo --target claude -g --dry-run --json
skillshare plugin add https://github.com/owner/plugin.git --name demo --target claude -g --no-tui
skillshare plugin inspect demo -g --json
skillshare plugin check demo -g --json
skillshare plugin update demo -g --dry-run --json
skillshare plugin update demo -g --no-tui
skillshare plugin update --all -g --no-tui
```

Before updating, tell the user what `addedComponents` in the `check` or `update --dry-run`
JSON lists: components the installed version did not have, such as hooks.

For a marketplace, pass the discovered candidate with `--plugin NAME` on both
preview and apply. Repeat `--target` to select several supported clients. Use
`--source-ref REF` on discover/add/update for a branch, tag or commit; it is
separate from `--revision`, the token that binds an apply to a reviewed preview.
`add` installs the selected targets immediately; `sync plugins` reconciles
managed target selection, while `plugin update` refreshes upstream content.
When adding a new package, omit `--source-ref` to follow the remote's default branch
or the ref named in a GitHub folder or Herdr mod link. Updates reuse the selected ref;
omitting the flag on update does not unpin an existing package.
Adding a plugin does not schedule automatic updates; run `check` and `update` later.
`sync --all` does not sync plugins unless `--plugins` is added (`sync --all --plugins` runs plugin sync last; it never updates); use `plugin update --all` (`-a`) to update all managed plugins.
To follow a branch again after a pin, run `plugin update NAME --source-ref BRANCH`: the stored
ref becomes that branch, and later updates fetch its latest commit. Pin a tag or commit only
when the user asks for that version.

When a plugin source is unavailable, `plugin check` and `plugin sync` without a package name report the failed plugin, continue with the others and exit nonzero. If the replacement source cannot be fetched, the previous installation stays in place.

Discovery reads the source root for plugin manifests and marketplaces. To use a package
inside a GitHub repository, pass the package folder's `https://github.com/OWNER/REPO/tree/REF/PATH`
link. For a Herdr mod, pass its package folder (containing `mods/`) or the GitHub link to its
`mods/<id>/main.js` file. For other hosts, clone the repository and use the local package folder.
A local source takes no `--source-ref`; run `git -C CLONE pull --ff-only` before checking for
updates. Do not check out a release tag unless the user asked for that version.

For a Claude marketplace `git-subdir` entry, verify the repository, folder and ref in discovery. Only the same GitHub repository is supported. Add from the marketplace; `check` and `update` follow the saved folder and ref. Stop if preview shows an ID change: Claude settings do not transfer automatically.

After installing or updating a Codex plugin that declares hooks, remind the user to review them in `/hooks`. Resume an open session if it still reports the old error.

## Inspect before changing

```bash
skillshare plugin list --json -g
skillshare plugin discover ./plugin-directory --json
skillshare plugin add ./plugin-directory --plugin demo --target claude --dry-run --json -g
skillshare plugin add npm:@scope/package --target pi --dry-run --json -g
```

`add` accepts a local folder, owner/repo, or HTTPS Git URL. For Pi and Oh My Pi it also
accepts `npm:<package>[@version]` (packages listed on pi.dev). Pi downloads it and runs its
install scripts, so nothing is reviewed first. For Oh My Pi, Skillshare downloads the tarball
from the public npm registry, verifies its sha512 integrity, previews that copy, and OMP
installs it like a marketplace plugin (then bun, without install scripts); OMP takes only a
bare name or an exact version, and `check`/`update` follow npm's latest. Given a pi.dev page (`https://pi.dev/packages/<package>`)
or a `pi install npm:<package>` command, pass `npm:<package>`; the CLI does not convert them.
It needs a Pi or `omp` `--target` (not a Pi account running
another executable), takes no `--source-ref` or `--entry` (nor `--plugin`, except to choose
among several plugins for OMP), and `discover` rejects
it. Pi keeps one entry per package name; another version replaces it and keeps its extension
filters, and `update` skips a package pinned to an exact version. `check` compares a
package added without a version with npm's latest; a range, tag or private registry is left
to Pi. A Pi package another
Skillshare package already manages is refused. In a project with a `.pi` folder, Pi changes
packages only after the user trusts the project in Pi. For a multi-plugin
marketplace, select a named candidate with `--plugin`. Use `--name` to bind
different native distributions under one logical package, never infer equivalence
from display names. External catalog sources are not auto-converted. Multiple local catalogs are merged.
Safe internal relative symlinks are preserved; escaping, absolute, broken, cyclic,
and `.git` links are rejected. A malformed manifest does not hide other formats.

`add` without `--target`, or an interactive picker confirmed with nothing selected,
keeps the plugin in Skillshare and installs it nowhere; `list` shows it as `no targets`.
Add targets later with the same source and `--name`, which installs the source as it is
then. Such a package stays managed when its last target is removed.

Use `--source-ref REF` with discover/add/update for a remote Git source.
Shared bindings retain `source_ref`; the reviewed `commit` stays in the local receipt; `--revision` is a separate
preview token. Use `--entry dist/plugin.js` with discover/add for an explicit
OpenCode entry. Never build or execute package code just to discover it.

## Apply and adopt

```bash
skillshare plugin add ./plugin-directory --plugin demo --target claude --no-tui -g
skillshare plugin import demo@team --from claude --no-tui -g
skillshare plugin inspect demo --json -g
```

Add installs; import records an existing native installation without reinstalling
or changing native enabled state. Pass `--revision ID` when applying a specific
preview. A stale preview is rejected. Review native trust/authentication problems
in the native client; never add native auto-accept flags to bypass them.

## Unpack into skills and MCP servers

`plugin unpack` is the exception to "keep components together": it takes the skills and
portable MCP servers out of an Agent Plugin (root `plugin.json`) as standalone resources
that ordinary `skillshare sync` delivers to every Agent. Hooks, commands, agents and
non-portable servers are skipped. Without a selection flag it only lists the plugin's
contents under `--dry-run`, and fails otherwise without a terminal.

```bash
skillshare plugin unpack owner/repo --dry-run --json -g
skillshare plugin unpack owner/repo --skills review,lint --mcp docs --target claude -g --no-tui
skillshare plugin unpack owner/repo --all-skills --no-mcp --into review-kit --name review-kit -g --no-tui
skillshare plugin check review-kit -g --json
skillshare plugin update review-kit --dry-run -g --json
skillshare plugin remove review-kit -g --no-tui
skillshare sync --all
```

Select each kind with one of `--skills`/`--mcp` (include list; new upstream items are not
added), `--exclude-skills`/`--exclude-mcp`, `--all-skills`/`--all-mcp` (later additions
arrive on update; a new server waits for `--yes`) or `--no-skills`/`--no-mcp`. `--target` limits where the servers go
(`none` for no Agent); `--into DIR` namespaces the skills (a `DIR` that is, or sits inside, a skill or a
tracked repo is refused, also with `--force` and `--dry-run`); `--name` and `--plugin` name
the record and pick one plugin from a multi-plugin source. The record lives under
`bundles:` in config.yaml; ownership is kept per skill and per server.

A same-named skill or server the plugin does not own stops `unpack` unless `--force`,
which trashes a replaced skill. `update` skips skills and servers edited since the plugin
wrote them (`--force` overwrites; the edited skill goes to the trash) and stops until
`--yes` when it adds a server or changes a server's command, args, URL, env, headers or token. A skill audit finding at or above
the threshold blocks the whole run: `--accept-audit` records it as accepted,
`--skip-audit` skips the scan, `--audit-threshold` sets the level. `plugin remove`
trashes the skills and removes the servers; edited ones are kept. If a native plugin shares
the name, `check`, `update` and `remove` with `--target` act on it instead. `plugin sync` does not
cover unpacked plugins, and `skillshare update`/`check` skip them.

For a skills source inside the project, Git ignores `.metadata.json` and unpacked skills.
Local plugin paths inside the project are saved relative to its root. With `--config local`
or a local plugin outside the project, the skills stay visible so you can commit them. Already committed skills stay visible too. After a fresh clone,
`skillshare plugin update --all -p` restores the skills while the plugin source is
reachable. An edited skill kept by `plugin remove` or a changed selection becomes a
local skill that Git sees.

## Sync selection

```bash
skillshare plugin disable demo --target codex --no-tui -g
skillshare sync plugins demo --dry-run --json -g
skillshare sync plugins demo --no-tui -g
skillshare plugin enable demo --target codex --no-tui -g
```

Enable/disable only select targets for synchronization. Deselecting a managed
binding removes its installation on the next sync, but keeps the definition.
A target the package has no binding for fails; add it with `plugin add SOURCE --name NAME --target TARGET`.
This is not native enable/disable. `sync --all` includes plugins only with `--plugins`.
`--machine-local` saves enable/disable for this machine only, in local state instead
of config.yaml; choosing the shared value, or a plain enable/disable, drops it.

## Update and remove

```bash
skillshare plugin check demo --json -g
skillshare plugin update demo --target claude --dry-run --json -g
skillshare plugin update demo --target claude --no-tui -g
skillshare plugin update --all --dry-run --json -g
skillshare plugin update --all --no-tui -g
skillshare plugin remove demo --dry-run --json -g
```

`update --all` (`-a`) updates all managed packages (optionally filtered by `--target`);
it cannot be combined with a package name or `--source-ref`. In `--all` mode, broken
sources or unavailable targets are isolated to the affected bindings so healthy packages
still update while any failure returns a nonzero exit code. `update NAME` for several
targets (no `--target`, or more than one) isolates them the same way; with nothing else to update, or one `--target`, it blocks.
`remove NAME --target` uninstalls that binding. `remove NAME` without `--target`, once
no Agent holds it, drops the package from Skillshare entirely.

Claude supports native updates. For managed plugins with changed content and an unchanged or empty version, reinstall with `--keep-data`. Skip disabled plugins and block if the CLI lacks that flag.
Codex re-adds the reviewed snapshot unless the plugin is disabled in Codex. Cursor/Antigravity replace managed
local copies; Pi/OpenCode refresh reviewed source snapshots; OMP removes its scoped registration and reinstalls the reviewed commit. Imported Codex plugins update by upgrading their marketplace; imported Pi packages through `pi update`, global only. Imported OpenCode v1 packages must be updated natively. OpenCode v2 global
package imports may use native update, retried while OpenCode is still loading its plugins (it then reports `Plugin is not configured`; packages its settings no longer list are skipped); imported local directories and project imports may not. Copilot and Antigravity CLI source updates
require known native enabled state; Muse reinstalls the reviewed snapshot and keeps a plugin disabled in Muse disabled; Grok updates natively. Project mode supports Claude, Antigravity, Pi,
OMP and OpenCode, never falling back to global scope. An update reports failed targets and continues healthy targets; intentional skips remain pending. Dry runs print the complete plan and exit nonzero on failure; isolated failures include `failed: true` in JSON.

Updates and removals can leave old plugin copies in Skillshare's state folder.
`skillshare plugin prune [--dry-run] [--json]` without a target moves this config's copies that
nothing uses to the trash: not named by its plugin state or a tool's own settings, not listed as
installed, and unchanged. The rest stay with a `reason`. Preview with `--dry-run` and show the
user the list first: without a terminal, prune does not ask. Copies OMP still lists are left to
`plugin prune --target omp`, or `--target <account>` for the store of an OMP account. `skillshare trash restore plugin-copies/<hash>/<copy>`, the name
`trash list` shows, puts a copy back; do not delete these folders by hand.

## Additional formats and scopes

- Cursor: `.cursor-plugin/plugin.json` or Agent Plugins root manifest; copy to
  `~/.cursor/plugins/local/`. Local imports must be allowed; marketplace copies can
  take precedence. No CLI required. Reload and verify in Cursor.
- Antigravity: `.antigravity-plugin/plugin.json`, `.gemini-plugin/plugin.json`, or root
  `plugin.json` with explicit `name` (in that precedence order); native
  `.antigravity-plugin/marketplace.json` catalogs take precedence over
  `.claude-plugin/marketplace.json` (which is a fallback for `antigravity-cli` only when no
  Antigravity catalog exists); copy to `~/.gemini/config/plugins/`, or project
  `.agents/plugins/` (existing `_agents/plugins/` is supported). This targets desktop/workspace
  discovery, not the separate standalone agy CLI plugin store. Use `antigravity-cli` for that
  store; `agy` remains the desktop alias. No Gemini CLI adapter is provided.
- Herdr app (`herdr-app`, global only): a source with no plugin manifest and root
  `mods/<id>/main.js`, copied to `<home>/mods/<id>` (home `$HERDR_APP_HOME`, default `~/.config/herdr-app`);
  `--entry bin/<command>` installs a launcher and prints its stable managed entry path (macOS and Linux).
  The whole folder is managed; local edits block replacement and removal. Foreign mods or launchers are refused; move them aside. Skipped
  by sync/check/update where the Herdr home is absent. `add` of one mod with Herdr open on this computer also adds
  the mod's panel (its `mod.json` dock, or the Skillshare panel's button and panel) to the layout in use and keeps the
  window there; a Herdr-shipped layout (`main`, `terminals`, `win98`) is cloned once as `<name>-skillshare` first.
  Disable+sync and remove take out only that mod's nodes; remove deletes the clone once it is unchanged and empty.
  With Herdr closed, the Dashboard and CLI install the files only (`herdrNote` says why; run `add` again later, or use the Dashboard menu's **Show panel in Herdr**, offered while the inventory's `herdrPanelMissing` is set). `--place` makes placing
  required, `--no-place` skips it. The Layout package `herdr/skillshare` installs the same panel as `herdr/skillshare-mod`.
- Pi: `package.json` with a `pi` resource manifest or `pi-package` conventions. Native install/remove; read-only
  settings inventory honors `PI_CODING_AGENT_DIR`. Project trust must be completed
  in Pi; do not bypass it with automatic approval flags.
  Managed plugin cards use the same package icon and `Plugins · <name>` heading
  as OMP, without repeating the plugin origin in tags. Version, scope and native
  project override labels remain; the navigation icon opens Plugins. Unmanaged
  Pi packages retain their native identity and Pi icon.
  Which of a package's extensions load is chosen per Pi target in the dashboard's
  Extensions tab (exact `+`/`-` rules, previewed, refused if the file changed or Pi's lock
  is held or lost; a switch removes the file's own rule instead when that alone gives the
  requested state; "Remove rule", shown otherwise, leaves the file to the remaining rules; a single-file source,
  and a string entry of a package with convention skills/prompts/themes folders its manifest leaves
  out (conversion to an object can't be shown to keep them unchanged), are read-only; so is an entry
  with an empty source or an unpaired UTF-16 surrogate escape / invalid UTF-8 in its source or rules); there is no CLI
  command for it. It is editable only on Pi 0.99.2 or later (a fork account
  is read-only and never run). On a project page it saves only `.pi/settings.json`, as
  `pi config` does: a global package gets a project entry `{source, autoload: false,
  extensions}` (local source relative to `.pi`). With its last rule removed, the entry
  is retained if deletion could expose earlier filters. Only explicit JSON `false`
  is a delta, not `null`; the global
  settings and `trust.json` are never written and Skillshare never trusts the project. A
  global source with credentials or a query, or a project/global entry it can't read
  exactly, keeps the affected packages read-only.
- OMP (`omp`): marketplace-backed local/Git plugins and `npm:` packages use reviewed snapshots and native
  fresh-cache installation with post-operation inventory verification. The reviewed
  runtime destination must also be absent; existing directories and links are never
  replaced. Preview binds that path and install rechecks it. Native 18.6.1+
  uninstall/upgrade can delete shared cache still used by an invisible project.
  Remove and deselection-plus-sync use a scoped adapter: registration, runtime
  selection and verified links are removed, not disabled; cache, marketplace
  registrations and plugin settings remain. Reinstall chooses a fresh cache
  identity when retained cache exists; an already registered owned marketplace has its catalog refreshed before install. Removal validates the scoped native version and cache path even when the binding version differs. A missing cache manifest requires a unique runtime-lock key and link
  to the exact retained cache, never a guessed marketplace name. Unverifiable active
  ownership or metadata blocks removal, Windows requires private
  native ACLs, and interrupted removal can be retried. Do not run native plugin
  mutations concurrently; their writer does not share the adapter lock.
  Updates never run OMP's native upgrade: they remove the scope's registration with the
  same adapter and install the reviewed commit under a fresh cache identity. The commit is
  downloaded and checked before the removal, so an unreadable source leaves the old install
  and fails the update; an install that fails after the removal stays `pending: install` until
  the next `update` finishes it. Old identities pile up until `skillshare plugin prune
  --target omp [--dry-run] [--json]` removes the marketplaces, cache folders and snapshots
  this config created that nothing uses: not named by its plugin state, not installed, and
  not registered or linked by the user registry, OMP's `project_registries.json` index or a
  project any Skillshare config installed into. An unreadable registry removes nothing. An update whose
  removal cannot be verified is blocked (`update --all` reports a failed outcome and continues other targets); imported code is not
  upgraded without a reviewed source. Native `.omp-plugin/marketplace.json` catalogs take precedence; Claude catalogs
  are a fallback only when no OMP catalog exists, not when an entry is missing or invalid.
  Catalog entries can point to `package.json` with `omp.extensions` or `pi.extensions`, using the catalog
  plugin name even if the npm name differs or is absent. Each target keeps its own
  package path, version and components. Text discovery separates different build paths;
  JSON keeps one logical candidate with per-target metadata in `targetInfo`;
  its shared version is empty when target versions differ or one is unknown.
  User/project scopes require the matching native root. Import `name@marketplace`,
  not bare npm/Git/link packages; manage those in OMP. Named profiles selected by
  `OMP_PROFILE` or `PI_PROFILE` (`OMP_PROFILE` wins when defined) use their own plugin
  store, marketplace registry and cache under `~/.omp/profiles/<name>/` (or the XDG
  profile data root when it exists), and Skillshare touches only the selected profile.
  An OMP account whose `config_dir` is `~/.omp/profiles/<name>/agent` is a plugin
  target pinned to that profile through `OMP_PROFILE`; another `config_dir` does not
  redirect OMP's plugin store. When `OMP_PROFILE`/`PI_PROFILE` selects a profile an
  OMP account already owns, the plain `omp` target is blocked for that profile so both
  never manage the same store. Plugins the plain target installed there before the account
  was declared stay its own: with that profile selected, remove them with `--target omp`, then
  add them to the account. Project mode has no accounts and follows the selected profile. The plain `omp` target keeps one local receipt per
  plugin, so switching profiles blocks that plugin's sync, import and remove as
  `Native account or scope changed`; use one OMP account target per profile to manage
  the same plugin in several profiles. Plugin management follows the selected profile,
  while skills and MCP for plain `omp` still use the default `~/.omp/agent` unless
  `PI_CODING_AGENT_DIR` is set. `PI_CONFIG_DIR`, and `PI_CODING_AGENT_DIR` in the
  default profile, block plugin management. Preview never calls native
  `--dry-run`. OMP has no project trust prompt; plugin extensions/tools may execute
  in-process on its next startup. Keep every plugin's resources together.
  When the plugin's `package.json` lists `dependencies` or `optionalDependencies`,
  Skillshare runs `bun install --production --omit=peer --ignore-scripts` in OMP's cache
  folder after installing; no install script runs. bun must be on `PATH`, or the install
  is blocked. If bun fails, the plugin is removed from that scope again (cache kept); an
  update has already removed the previous version, so sync again after fixing the cause.
  `sync`/`update` install missing dependencies in place for a plugin whose cache lacks one
  its `package.json` lists (earlier installs, interrupted bun runs); a failure leaves the plugin as it was, and a
  missing bun only adds a note without blocking the sync.
  The target's Extensions tab groups plugins by inspected package root and other
  files by source/scope/directory. Plugin headers use the native package name and
  known manifest version; shared folders are plugin-relative, with full paths in
  tooltips. Details uses Pi's labeled two-column layout for source, native name,
  selection identifiers and notes. File lists remain visible without collapse controls.
  It can preview/apply `disabledExtensions`
  changes for verified standalone modules, using native locks and stale-revision protection.
  It requires a statically identifiable OMP 18.6.1+ package; unknown versions/wrappers,
  ambiguous same-name groups, explicit-file bypasses, ambient hooks, linked paths,
  uncertain selection and resources owned by Hooks/Plugins remain read-only.
  Selection-only backup records live under `StateDir/omp-extensions/backups`; they
  do not copy unrelated native settings or credentials. No extension code is executed
  during selection management, and selected never means loaded or running.
- OpenCode: SDK dependency, `.opencode/plugins/` convention, or explicit `--entry`,
  with an existing JS/TS entry.
  Preserve the whole tree and manifest: v1 registers the entry file URL, v2 the directory URL in native JSON/JSONC. v2 requires name plus a string root/server export or a conventional root server/index file; --entry cannot override it. Conditional/fallback server exports fail closed. Hook packages registered as `plugins/skillshare-NAME` belong to hooks and are not listed.
  Version 1 uses `plugin`, version 2 uses `plugins`. Runtime dependencies must already
  be available. The CLI version selects the schema; do not guess from docs alone.
- Another account of an Agent (a target with `agent:` and `config_dir:` in the global
  config) is a plugin target under its own name: `--target claude-work`, `--from
  claude-work`. Supported for `claude`, `codex`, `opencode` and `pi`, for `muse` with `data_dir`, and for an OMP account at `~/.omp/profiles/<name>/agent`. Skillshare runs that Agent's CLI
  against the account's config directory, through `CLAUDE_CONFIG_DIR`, `CODEX_HOME`,
  `OPENCODE_CONFIG_DIR` or `PI_CODING_AGENT_DIR` (or `OMP_PROFILE=<name>` for an OMP profile account), and the account keeps its own bindings. Global scope only. With
  `cli:` it runs that compatible CLI instead (such as `omo` for Pi); a Pi account also sets
  `SENPI_CODING_AGENT_DIR` and `OMO_CODING_AGENT_DIR`. A missing CLI never falls back to the default one; `plugin sync` skips that account like any Agent whose CLI is missing here.
- `plugin sync` skips an Agent whose CLI is not installed on this machine (one `skipped: omp (not installed here)`
  line per Agent, exit 0, `skippedTargets` in `--json`) and applies the rest; the skipped binding keeps its receipt and
  pending removal for a later sync, and its source is not fetched. Naming that Agent with `--target`, a failing CLI, and other actions still block.
- Codex without `cli:`: `codex` on PATH, then Homebrew (`/opt/homebrew/bin`, `/usr/local/bin`) or the
  Windows installer (`%LOCALAPPDATA%\Programs\OpenAI\Codex\bin`)
  and the CLI shipped in the Codex desktop app (macOS `ChatGPT.app`, or `Codex.app` from an older install, Windows
  `%LOCALAPPDATA%\OpenAI\Codex\bin\<version>`). The machine-local env var
  `SKILLSHARE_CODEX_CLI` overrides the search, also for `skillshare run`; prefer it over a path in a shared config.
  The missing-CLI error lists every place searched.
- `codex timed out or was cancelled`: `codex plugin list` downloads Codex's whole catalog when its cache is over three
  hours old. `plugin list`, `plugin inspect`, the dashboard's Plugins page, and any operation on a plugin from
  `openai-curated-remote` need it; other operations do not. Run `codex plugin list --json` once until it finishes
  (with `CODEX_HOME` set to the folder of a Codex account), then retry.
- OpenCode without `cli:`: `opencode` on PATH, then the `opencode-cli` that OpenCode Desktop
  bundles (stable, then Beta and Dev; macOS app `Contents/Resources`, Windows
  `%LOCALAPPDATA%\Programs\ai.opencode.desktop*\resources`, Linux `/opt/OpenCode*/resources`, plus
  earlier Electron/Tauri folders). `SKILLSHARE_OPENCODE_CLI` overrides the search; hooks and `skillshare run` use the same one.
- Local directory plugins cannot import unowned folders or marketplace installs.
  Pi 0.99.2 or later can import supported filtered entries without changing
  native settings. Preview shows retained keys; raw entries stay in private state
  and its machine-local receipt stores a digest. Uninstall captures current options; reinstall
  restores the object before native install. Missing/changed/cross-target records,
  uncertain sources or precedence, and non-normalized local references are refused.
  Windows registrations use private ACLs, not POSIX mode bits. Unsafe existing
  directory/file ACLs block import/restoration without changing those ACLs; preserve
  the records and have their owner repair access protection before retrying.
  Filtered OpenCode imports remain blocked.
  Supply `--name` when a native package source is not a valid logical name.

```bash
skillshare plugin add ./agy-plugin --target agy --dry-run --json -p
skillshare plugin add ./pi-package --target pi --no-tui -g
skillshare plugin add ./opencode-package --target opencode --no-tui -g
```

On a partial failure, inspect each target outcome and retry with `sync plugins`.
Do not delete native caches or rewrite native installed-plugin registries. Removal
also removes the per-plugin marketplace Skillshare registered for Claude/Codex
(`skillshare-<plugin>-<hash>`, or `skillshare-<hash>` for older installs), retrying on the
next sync if cleanup fails, and retains imported plugins' marketplaces and all snapshots. An
imported plugin whose native marketplace is gone is skipped: restore it natively or re-add
from source. A Claude plugin named like a skill folder that has a plugin manifest
(`<name>@skills-dir`) wins, and Claude skips that folder; the add preview says so. Installed does not mean loaded, logged
in, or hook-trusted. Interactive humans can use the bare `skillshare plugin` manager;
automation must provide explicit arguments and use `--json` or `--no-tui`.

## Native capability boundaries

- Copilot installs a reviewed snapshot. An imported binding without a source cannot
  be reinstalled automatically after removal; install natively, then sync again.
- Antigravity CLI accepts native and Claude manifests using its own CLI. Source
  updates require known native enabled state (`agy plugin list --json`); disabled or
  imported installations must be updated in agy.
- Grok install/update requires native trust; never add `--trust` automatically.
- Muse (global only) reads an Agent Plugins root manifest, `.muse-plugin`, `.claude-plugin`
  or `.codex-plugin`, in that order. Hooks, MCP servers and agent definitions wait for
  `muse plugins approve`; never run it for the user. A Muse account is a plugin target only
  with `data_dir`; Skillshare then sets `XDG_CONFIG_HOME` and `XDG_DATA_HOME` to the folders
  above `config_dir` and `data_dir`. If `XDG_DATA_HOME` points at an account's store, the
  `muse` target is blocked; run from a shell without it.
  A Muse plugin of the same name installed from the user's own folder blocks install and
  update; import it, or remove it in Muse first. Skillshare never removes it.
- A Claude Code mod (`hooks/hooks.json` with `modules` and no hook events) runs only in
  Claude Code; other Agents that read Claude manifests are not offered its hooks.
- Kimi, Hermes, and Devin discovery does not authorize native installation,
  capability consent, or cloud changes. Explain the adapter limitation.
- Registration is not proof of resource loading. Verify inside the target Agent.
- Failed snapshot updates restore the previous managed snapshot; this is not a
  claim that every native cache side effect can be rolled back.


## Shared plugin intent and local state

Shared `plugins.version: 2` declares package source/ref/plugin/entry, effective
per-target sources and selection, or `imported: true`. Native IDs, reviewed
commit/digest/version, Pi registration references and pending actions stay in
`<StateDir>/plugins/<config-path-hash>/state.json` (version 1). Keep StateDir local.
Sync, normal update and retry never rewrite shared YAML; `update --source-ref`
changes intent only when the ref differs. Reads persist local legacy hints without changing shared YAML.

Each host reviews source installs independently and generates local native IDs.
Branch refs resolve on that host at install/update time, including non-interactive
sync; use a commit SHA in source_ref for the same revision on every host.
State is keyed by the absolute config path: moving a config/project starts a new
namespace and does not track or clean up the previous installations.
A local source path must exist on every host. Native-only targets on another host
require native installation and `plugin import LOCAL-ID --from TARGET --name NAME`;
identical repeated import intent does not rewrite YAML.
A Claude or Codex binding can instead declare `native: NAME@MARKETPLACE` with an
optional `marketplace:` (GitHub `owner/repo` or Git URL to add it from). Sync then
installs that ID from the Agent's own marketplace, which Skillshare does not review:
the terminal wizard and dashboard approve it with the plan they show; without them,
sync skips it until `plugin sync --accept-native`. Ask the user before adding
`--accept-native`. `plugin import ID --from claude --name NAME --share` writes that
declaration from an installed plugin, replacing the binding's source; a marketplace
added from a local folder or pinned ref is refused. Machines that installed from the
old source, or imported another ID under that package name, switch to the native ID
on their next approved sync, which removes the old install first. Importing into an existing
source declaration preserves its recipe and other machines' installations.
A local import remains installed when the shared recipe changes. To use that recipe
on this machine, run `plugin unimport NAME --target TARGET --no-tui`, then
`plugin sync NAME --no-tui`. `unimport` requires explicit targets with an existing
local import receipt and a shared source recipe. It uninstalls the imported binding
on this machine through the target's removal adapter, then drops its local receipt.
Uninstalling also removes native-client configuration or login associated with that installation.
Shared intent and other machines are unchanged; the next sync installs the shared recipe.
Explicit Pi npm add shares
a recipe that runs Pi's install scripts; npm import remains native-only. Ambiguous
legacy npm entries remain native-only until explicitly added again.

Legacy read/sync does not rewrite YAML; actual declaration edits write version 2.
Unresolved legacy bindings survive declaration edits as passive private hints;
only original-context inventory/ownership proof can turn them into cleanup receipts.
Upgrade all shared-config writers first, then run `skillshare plugin list` on each
machine while YAML is still legacy, before the first v2 edit anywhere. Local adoption needs inventory and owned
snapshot proof. Removed or changed targets retain local cleanup evidence until
success; account changes require resolving the old native context. Failures and
retries stay local. Changed-byte checks do not merge simultaneous Syncthing intent
edits. Native settings, authentication and trust remain private to each host.

When a shared source-managed target changes source, `plugin sync NAME` (or
`plugin update NAME`) reviews cleanup and replacement together. For OMP, a runtime
link is treated as about to be freed only when the same plan verifies its old
installation owns that exact link. Cleanup runs before the replacement installs;
for OMP, the new source is downloaded and checked first, so when it can't be read
the old installation stays as it was. Shared cache and plugin settings are retained. Foreign links, real directories,
and competing owners still block replacement. If cleanup or installation fails,
run sync again to retry the remaining local work.
