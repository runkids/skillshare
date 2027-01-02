---
sidebar_position: 4
description: Reference for skillshare plugin and its subcommands, which add, import, enable, disable, update and remove native plugins across supported AI tools.
---

# plugin

Manage complete native plugins across supported tools. Capability checks distinguish
installation support from format discovery. Start with
[Manage plugins across tools](/docs/how-to/daily-tasks/sharing-plugins).

```bash
skillshare plugin                         # Interactive manager
skillshare plugin add                     # Source → plugin → targets → review
skillshare plugin discover ./my-plugin --json
skillshare plugin add ./my-plugin --target claude --target codex --no-tui
skillshare plugin add ./my-plugin --no-tui   # Keep it in Skillshare; choose targets later
skillshare plugin import review@team --from claude --no-tui
skillshare plugin list --json
skillshare plugin inspect review --json
skillshare plugin disable review --target codex --no-tui
skillshare sync plugins --dry-run --json
skillshare sync plugins --no-tui
skillshare plugin enable review --target codex --no-tui
skillshare plugin check review --json
skillshare plugin update review --target claude --no-tui
skillshare plugin update --all --no-tui
skillshare plugin remove review --no-tui
skillshare plugin prune --dry-run
skillshare plugin prune --target omp --dry-run
skillshare plugin unpack owner/repo --skills review,lint --mcp docs   # Only some skills and servers
```

`enable` and `disable` change **Skillshare's sync selection**, not the Agent's native
enabled state. Deselecting a target saves the choice. The next `sync plugins`
removes its managed installation while retaining the definition. Selecting it
again allows the next sync to reinstall it. Unmanaged plugins are unaffected.
`enable` and `disable` never add a target: one the package has no binding for
fails with the `plugin add` command that adds it.

`add` without `--target` (or with nothing selected in the interactive picker) keeps
the plugin in Skillshare without installing it anywhere. Add targets later with the
same source and `--name`, or from the plugin's row in the dashboard; that install
uses the source as it is then. Such a plugin stays managed when its last target is
removed. `remove NAME` without `--target` removes it from Skillshare.

### This machine only {#machine-local}

```bash
skillshare plugin disable review --target codex --machine-local --no-tui
```

`--machine-local` saves the selection in this machine's plugin state instead of
the shared config, so other machines keep the shared selection. Here, `sync plugins`,
`update --all` and `check` follow it, and `list` and `inspect` mark the target
`enabled on this machine only` or `disabled on this machine only`. Choosing what the
shared config already selects, such as `enable --machine-local` for a target it
enables, drops the override, and so does a plain `enable` or `disable`, which also
changes the shared config. Removing the target or package drops it too; when
another machine removes it from the shared config, this machine drops it on its
next sync or other change.

## Pi Roam {#pi-roam}

In global mode, paste a Git repository or local folder into **Plugins → Add plugin**. Skillshare recognizes the Pi Roam manifest schema or the `@earendil-works/pi-roam` peer dependency. For a Roam-only source it shows the native installation preview automatically. For `npm:` packages, choose Pi Roam in the target list or paste `pi-roam plugin install npm:@scope/package` directly.

Only the owner of a running local default instance of Pi Roam 1.12.x can manage sources. On macOS and Linux, review the staged plugins and warnings, then select the plugins to enable. Pi Roam installs the entire source. Plugins enabled by default may run before Skillshare switches off unselected plugins. The separate **Pi Roam** section lists installed sources. Choose **Install and manage** to save the verified settings locally. For sources installed outside the dashboard, expand the source in **Plugins → Pi Roam**, choose **Manage with Skillshare** and confirm. This records the current settings without reinstalling or changing any switches. The page checks remote sources alongside other plugins. Review the version or commit and all affected plugins before updating a source. On Windows use the CLI for installation. If an older Pi account is named `pi-roam`, rename that account and its references first.

```bash
skillshare plugin list --target pi-roam -g --json
skillshare plugin add /absolute/path/to/plugins --target pi-roam -g
skillshare plugin import dir:/absolute/path/to/plugins --target pi-roam -g
skillshare plugin disable demo.one --target pi-roam -g --dry-run
skillshare plugin remove dir:/absolute/path/to/plugins --target pi-roam -g --dry-run
```

Use `enable` or `disable` with a plugin name. Use `inspect`, `update`, `retry` (failed sources), `unimport` (forget the binding) or `remove` with a source key. Removal affects every plugin, including disabled ones. Review dependencies and locked switches in Roam. Only `check` queries upstream for updates.

## Commands

| Command | Behavior |
|---|---|
| `list` | Configured bindings and native installation state; interactive manager in a terminal |
| `discover SOURCE` | Inspect a local directory, `owner/repo`, an HTTPS Git repository, or a GitHub package folder or Herdr mod link |
| `add [SOURCE]` | Choose and install a whole plugin with its target adapter, or an `npm:` package through Pi or Oh My Pi |
| `import [NATIVE-ID]` | Adopt an existing installation without reinstalling or enabling it |
| `unimport NAME` | Uninstall this machine’s imported bindings for explicit targets; keep shared source declarations |
| `inspect NAME` | Inspect one managed package |
| `sync [NAME]` | Reconcile selected targets and retry incomplete native operations |
| `check [NAME]` | Compare source content with the recorded digest, or an npm package's version with npm's latest; never update |
| `update [NAME \| --all]` | Review source changes and use a supported native update operation |
| `enable / disable [NAME]` | Include/exclude a target in the next sync |
| `remove [NAME]` | Uninstall managed bindings and remove their definitions |
| `unpack SOURCE` | [Unpack an Agent Plugin](#unpack) into standalone skills and MCP servers you choose, instead of installing it as a plugin |
| `prune` | Move [plugin copies that updates and removals left behind](#prune-copies) and nothing uses to the trash |
| `prune --target omp` | Remove [OMP marketplaces and cache that earlier updates left behind](#omp-prune) and nothing uses; name an OMP account for its store |

Bare commands prompt for missing inputs in a terminal. Noninteractive mutation
commands require explicit inputs. `sync` and `check` may operate on all packages;
`update` updates all managed packages when passed `--all` (`-a`).
Updating one package for several Agents (no `--target`, or more than one) works the
same way per Agent: a failed Agent is reported with its reason,
the others still update, and the command exits non-zero. When no other Agent has
anything to update, or the update names a single `--target`, it is blocked instead.
`sync` skips an Agent whose CLI is not installed on this machine, so a shared
config can bind packages to Agents that only some machines have. It prints one
line per skipped Agent, such as `skipped: omp (not installed here)`, applies the
rest, and still exits 0; `--json` lists them in `skippedTargets`. A skipped
binding keeps its declaration, receipt and any pending removal, so the next sync
with the CLI installed finishes them. Its source is not fetched, so it need not
exist on this machine. `sync --target omp` on such a machine, a
CLI that is installed but failing, and every other action still block.
`sync --all` does **not** include plugins; use `sync plugins` explicitly, or add
`--plugins` (`sync --all --plugins`) to run plugin sync as its last step.

When a plugin source is unavailable, `plugin check` and `plugin sync` without a package name report the failed plugin, continue with the others and exit nonzero. If the replacement source cannot be fetched, the previous installation stays in place.

`check` and the update preview list what each plugin includes. When a version brings
something the installed one did not have, such as hooks, they and the finished update
name it after `new since the installed version` (`addedComponents` in the `--json` of
`check` and `update --dry-run`).

Claude marketplace `git-subdir` entries can point to a folder in the same GitHub repository. `discover` shows the repository, folder and ref. `add` reads the manifest there and saves that folder and ref for `check` and `update`. If the branch disappears, the installed copy stays in place. If the Claude ID would change, preview shows both IDs and blocks a second install. Settings do not transfer automatically.

After a successful install or update of a Codex plugin that declares hooks, Skillshare reminds you to review them in `/hooks`. If an open session still reports the old error, resume it.

## Options

| Option | Meaning |
|---|---|
| `--target TARGET` | Repeatable selection: `claude`, `codex`, `cursor`, `antigravity` (`agy` alias), `antigravity-cli`, `copilot`, `grok`, `muse`, `pi`, `omp`, `opencode`, `herdr-app`, or the name of [another account of an Agent](#accounts); see the capability table below |
| `--plugin NAME` | Select one plugin from a source marketplace |
| `--name NAME` | Logical package name when adding or importing |
| `--from TARGET` | Import from Claude, Codex, Antigravity CLI, Copilot, Grok, Muse, Pi, OMP marketplaces, OpenCode, or [another account of an Agent](#accounts) |
| `--share` | Record the imported plugin's [native ID and marketplace](#native-ids) in shared config, so other machines install it from the Agent's marketplace (`import` from Claude or Codex) |
| `--accept-native` | Let `sync` or `update` install the [native IDs](#native-ids) shared config declares, from the Agent's own marketplace; needed when no terminal or dashboard review approves them |
| `--machine-local` | Save `enable` or `disable` for [this machine only](#machine-local), in its plugin state instead of the shared config |
| `--all`, `-a` | Update all managed plugins (`update` only; cannot be combined with a package name or `--source-ref`) |
| `--dry-run`, `-n` | Preview without changing Skillshare or Agent configuration |
| `--source-ref REF` | Git branch, tag, or commit for `discover`, `add`, and `update`; remote sources only |
| `--entry PATH` | Explicit built OpenCode JS/TS entry, or a [Herdr launcher](#herdr-app) executable, relative to the package root (`discover` and `add`) |
| `--place` | Require adding the mod's panel to the Herdr layout in use, failing if it can't (`add` of one mod with `--target herdr-app`; see [Herdr app](#herdr-app)) |
| `--no-place` | Add a Herdr mod's files without adding its panel to the layout (`add` only) |
| `--revision ID` | Refuse application if source, configuration, or native inventory changed since preview |
| `--skills`, `--exclude-skills`, `--all-skills`, `--no-skills` | Choose which skills `unpack` keeps (`--include-skills` is an alias of `--skills`); see [choosing what to unpack](#unpack-selection) |
| `--mcp`, `--exclude-mcp`, `--all-mcp`, `--no-mcp` | The same for MCP servers (`--include-mcp` is an alias of `--mcp`) |
| `--into DIR` | Subdirectory of the skills source that receives the unpacked skills (`unpack`) |
| `--force`, `-f` | `unpack`: replace skills and servers the plugin does not own, and overwrite local edits. `update` and `remove` of an unpacked plugin: also overwrite or remove local edits. A replaced or removed skill goes to the trash. See [ownership](#unpack-ownership) |
| `--accept-audit`, `--skip-audit`, `--audit-threshold LEVEL` (`--threshold`, `-T`) | Audit options for unpacked skills (`unpack`; `update` of an unpacked plugin). See [audit](#unpack-audit) |
| `--yes`, `-y` | Add or change MCP servers without asking (`unpack`; `update` of an unpacked plugin) |
| `--json` | Machine-readable output; disables TUI. A failure exits nonzero: a printed plan or result reports it, and any other failure, such as an invalid configuration, prints `{"error": "..."}` |
| `--no-tui` | Disable interactive menus; also respects `tui: false` |
| `--global`, `-g` | Global Skillshare config and native user scope |
| `--project`, `-p` | Project config; Claude, Antigravity, Pi, OMP, or OpenCode (never global fallback) |

JSON output includes source paths and native identifiers. Do not put credentials
in source URLs. A failed mutation can still return successful per-target outcomes;
the CLI exits nonzero when any target fails. Inspect the result before retrying.

## Unpack an Agent Plugin {#unpack}

`unpack` takes the skills and portable MCP servers out of an [Agent Plugin](https://agent-plugins.org/specification) (a source with a root `plugin.json`) and keeps them as standalone resources. Skills land in your skills source and MCP servers in `mcp.servers`, so ordinary `skillshare sync` writes them to every configured Agent. Nothing is installed as a native plugin, and hooks, commands, agents and non-portable servers are not unpacked; the result lists them as skipped.

```bash
skillshare plugin unpack owner/repo --dry-run --json              # List what the plugin contains
skillshare plugin unpack owner/repo --skills review,lint --mcp docs
skillshare plugin unpack owner/repo --exclude-skills draft --all-mcp --target claude --target cursor
skillshare plugin unpack ./my-plugin --no-mcp --into my-plugin --name my-plugin -p
skillshare sync --all                                            # Deliver them to the Agents
```

`SOURCE` is an existing directory, `owner/repo`, an HTTPS Git URL, or a GitHub `tree` link; `--source-ref REF` pins a branch, tag or commit. When the source holds several plugins, pick one with `--plugin NAME`. `--name NAME` sets the name Skillshare records (default: the plugin's name); unpacking the same plugin again under the same name changes its selection, but another plugin under that name is refused.

Without a selection flag, `unpack` asks in a terminal. With `--no-tui`, `--json` or no terminal it fails and prints the plugin's skills and servers; with `--dry-run` it prints that discovery and exits. `--dry-run` with a selection previews the items without writing config, skills or servers. `--json` prints the result (`bundle`, `items`, `skipped`, `warnings`).

### Choosing what to unpack {#unpack-selection}

Skills and MCP servers are chosen separately. For each, give at most one of:

| Flag | Meaning | Items the plugin adds later |
|---|---|---|
| `--skills a,b` / `--mcp a,b` | Only the named items (include list) | Reported as `new upstream ... (not selected)`; not added |
| `--exclude-skills a,b` / `--exclude-mcp a,b` | Everything except the named items | Added by the next `update`; a server waits for [confirmation](#unpack-ownership) |
| `--all-skills` / `--all-mcp` | Everything (an exclude list that is empty) | Added by the next `update`; a server waits for [confirmation](#unpack-ownership) |
| `--no-skills` / `--no-mcp` | None of this kind | Not added |

At least one of the two kinds must be selected, and an included name that the plugin does not have is an error. Running `unpack` again with a different selection adds the new items and removes the ones no longer selected.

`--target AGENT` (repeatable or comma-separated) sets which Agents the unpacked MCP servers are written to; `--target none` writes them to none. Without it the servers follow the MCP defaults. Skills always go to every target, like any skill in your source. `--into DIR` puts the skills in `DIR/<skill>` under the skills source, so they cannot clash with skills you already have. A `DIR` that is, or sits inside, a skill or a tracked repo is refused, also with `--force` and `--dry-run`.

### Ownership and local edits {#unpack-ownership}

An unpacked plugin owns the skills and servers it wrote. Skills are marked in the skill metadata, servers in this machine's plugin state (a project server identical to the plugin's is recognized as owned on a fresh clone).

- A skill or server with the same name that the plugin does not own stops `unpack`. `--force` replaces it; a replaced skill goes to the trash first, so it can be restored.
- A skill or server edited since the plugin wrote it is skipped by `update` and reported as `modified`. `update --force` overwrites it; an edited skill goes to the trash first.
- An update that adds a server, or changes what one runs or receives (its command, args, URL, `env`, headers or bearer token), stops until you confirm it. `unpack` adds the servers you select without asking, except one the plugin added since you last unpacked it, unless you name it with `--mcp`. In a terminal Skillshare asks; otherwise rerun with `--yes`. The confirmation applies to the commit shown, so a source that moved is refused.
- Without a terminal, as in CI or a scheduled script, or with `--json`, Skillshare cannot ask. An `update` or `unpack` that needs the confirmation then exits non-zero and writes nothing for that plugin; `update --all` still updates the others. `skillshare plugin update --all --yes` accepts the changes without anyone seeing them, so list them first with `skillshare plugin update --all --dry-run`.
- `skillshare uninstall`, `move`, per-skill `update` and the dashboard's SKILL.md editor refuse an unpacked skill and point back here. To drop one, change the selection with `unpack`.
- `skillshare mcp remove` and the dashboard's MCP remove dialog refuse a server the bundle owns and point back here. To drop one, change the selection with `unpack`; `plugin remove` drops the bundle's skills and servers together.

### Audit {#unpack-audit}

Every skill is audited before it is written. A finding at or above the block threshold stops the whole unpack (or update) before anything is written. The threshold is `--audit-threshold` (`critical`, `high`, `medium`, `low`, `info`, or `c|h|m|l|i`), else the one `install` uses: `audit.block_threshold`, else the level of `audit.profile`, else the default. A project takes what it does not set from the global config. `--accept-audit` proceeds and records the findings as accepted for the commit reviewed, so later updates do not stop on them again. `--skip-audit` skips the scan. They are separate flags: accepting keeps a record, skipping does not.

### Scope and the `bundles` record {#unpack-bundles}

`unpack` follows `-g` and `-p`; without either it uses project mode when the current directory has a project config, otherwise global. Each unpacked plugin is recorded under `bundles:` in that scope's `config.yaml` (see [`bundles`](../targets/configuration.md#bundles)), and what it wrote is tracked in this machine's state directory.

When the skills source is inside the project, `.gitignore` covers the unpacked skills and `.metadata.json`, so Git sees neither. Skillshare records local plugin sources inside the project relative to its root. With `--config local` or a local plugin source outside the project, only the metadata is ignored so you can commit the skills. An unpacked skill that is already committed stays visible too. After a fresh clone, run `skillshare plugin update --all -p` to restore the skills; the plugin's source must be reachable. An edited skill that `plugin remove` or a changed selection keeps becomes a local skill, and Git sees it.

### Day-to-day commands {#unpack-commands}

| Command | On an unpacked plugin |
|---|---|
| `plugin list`, `plugin inspect NAME` | Listed under **Unpacked plugins (bundles)** with the skills and servers it added; `--json` has a `bundles` key. A plugin also installed natively under `plugins:` is flagged, since Agents may load duplicates |
| `plugin check [NAME]` | Reports `up_to_date`, `update_available`, `conflict` or `modified`, plus new upstream items; changes nothing. `NAME --target` checks the native plugin if one shares the name |
| `plugin update NAME` or `--all` | Re-reads the source, audits, and writes changes; takes `--dry-run`, `--source-ref`, `--force`, `--accept-audit`, `--skip-audit`, `--yes`, `--audit-threshold`. `--all` updates unpacked plugins with the native ones; `NAME --target` updates the native plugin if one shares the name |
| `plugin remove NAME` | Moves the plugin's skills to the trash, removes its servers and its `bundles:` entry. A skill or server you edited is kept (it becomes yours. In global mode, a skill from a git or archive source can still be updated from there); `--force` removes it too. `--dry-run` previews. With `--target`, removal applies only to a native plugin binding, even if an unpacked plugin shares the name. |
| `sync`, `sync plugins` | `sync plugins` handles native plugins only. Run `skillshare sync` (or `sync --all`) to deliver unpacked skills and servers |

`skillshare update` and `skillshare check` leave unpacked skills alone; naming the plugin there fails with a hint to use `plugin update` or `plugin check`. The dashboard manages them on the [Plugins page](./ui.md).

## Target support

| Target | Format | Global | Project | Update |
|---|---|:---:|:---:|---|
| Claude Code | `.claude-plugin/plugin.json` | Yes | Yes | Native update. For managed plugins with changed content and an unchanged or empty version, reinstall with `--keep-data`. Skip disabled plugins and block if the CLI lacks that flag. |
| Codex | `.codex-plugin/plugin.json`, Agent Plugins root manifest, or Claude manifest | Yes | No | Refresh reviewed source and add it again, only if enabled in Codex |
| Cursor | `.cursor-plugin/plugin.json` or Agent Plugins root manifest | Yes | No | Replace reviewed local copy |
| Antigravity Desktop | `.antigravity-plugin/plugin.json`, `.gemini-plugin/plugin.json`, or root `plugin.json` with an explicit name | Yes | Yes | Replace reviewed local copy |
| Pi | `package.json` with `pi` resources, or `pi-package` keyword and conventional resource folders | Yes | Yes, with native project trust | Refresh managed source snapshot |
| Oh My Pi | Marketplace-backed local/Git plugins with native-compatible metadata, and `npm:` packages | Fresh-cache install/reinstall, import and scoped removal | At OMP's project anchor | Updates reinstall into fresh cache; removal retains shared cache; [`prune`](#omp-prune) removes what nothing uses |
| OpenCode | `package.json` with an SDK dependency, `.opencode/plugins/` entry, or explicit `--entry` | Yes | Yes | Refresh managed source snapshot |
| Herdr app | Root `mods/<id>/main.js` in a source with no plugin manifest, or a launcher named by `--entry` | Yes | No | Replace the files Skillshare installed |

| Antigravity CLI | `.antigravity-plugin/plugin.json`, `.gemini-plugin/plugin.json`, root `plugin.json`, or Claude manifest accepted by `agy` | Yes | No | Refresh reviewed source, only if native enabled state is known and enabled |
| GitHub Copilot CLI | `.plugin/plugin.json`, `.github/plugin/plugin.json`, Claude manifest, or Agent Plugins root manifest | Yes | No | Refresh reviewed source, only if native enabled state is known and enabled |
| Grok Build | `.grok-plugin/plugin.json` or Claude manifest | Import/remove only; native trust required for install | No | Update natively |
| Muse Code | `.muse-plugin/plugin.json`, Claude or Codex manifest, or Agent Plugins root manifest | Yes | No | Install the refreshed snapshot again; a plugin disabled in Muse stays disabled |
| Kimi Code | `kimi.plugin.json` or `.kimi-plugin/plugin.json` | Discovery only | No | Not automated |
| Hermes | `.hermes-plugin/plugin.yaml` | Discovery only | No | Not automated |
| Devin | `.devin-plugin/plugin.json` | Discovery only | No | Not automated |

Kimi's noninteractive lifecycle, Hermes's profile inventory/consent, and Devin's
local inventory/trust/cloud distinction are not yet verified by these adapters.
Their formats are shown during discovery, but installation is disabled with a
reason. A source declaring a target does not imply that Skillshare can manage it.
`list --json` and `discover --json` include `targetDefinitions` with allowed
operations; discovery also exposes `targetInfo` for each format's version,
components, entry, and validation problem. A broken manifest is isolated to its
target; a malformed catalog is reported as a warning without hiding valid formats.

A Claude Code [mod](https://code.claude.com/docs/en/plugins/mods/overview) runs only inside Claude Code. When a Claude package's `hooks/hooks.json` lists `modules` and no hook events, the other Agents that read Claude manifests are offered the rest of the package without its hooks, and are not offered a package that is only the mod.

### Another account of an Agent {#accounts}

A target declared as [another account of an Agent](/docs/reference/targets/configuration#agent-config-dir) is a plugin target too, for `claude`, `codex`, `opencode` and `pi`, for `muse` with `data_dir` (see below), and for an OMP account at a named profile's agent directory (see below). Skillshare runs that Agent's own CLI against the account's config directory, through `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `OPENCODE_CONFIG_DIR` or `PI_CODING_AGENT_DIR` (`OMP_PROFILE` for an OMP account):

```yaml
targets:
  claude-work:
    agent: claude
    config_dir: ~/.claude-work
```

```bash
skillshare plugin add owner/repo --target claude-work
skillshare plugin import demo@market --from claude-work
```

An account with [`cli`](/docs/reference/targets/configuration#agent-config-dir) runs that compatible CLI instead, such as `omo` for a Pi account, against the same config directory. A Pi account also sets `SENPI_CODING_AGENT_DIR` and `OMO_CODING_AGENT_DIR`, which Pi forks read before `PI_CODING_AGENT_DIR`. If the CLI cannot be found, the operation fails; Skillshare does not fall back to the Agent's own.

A Muse account is a plugin target when it has [`data_dir`](/docs/reference/targets/configuration#agent-config-dir). Muse keeps installed plugins under `$XDG_DATA_HOME/muse`, which `config_dir` does not cover, so Skillshare runs `muse` with `XDG_CONFIG_HOME` and `XDG_DATA_HOME` set to the folders above `config_dir` and `data_dir`. A Muse account without `data_dir` gets no plugins, because its Muse would share your own plugin store.

```yaml
targets:
  muse-work:
    agent: muse
    config_dir: ~/.muse-work/muse
    data_dir: ~/.local/share/muse-work/muse
```

If you start that Muse with `XDG_CONFIG_HOME=~/muse-config` and `XDG_DATA_HOME=~/muse-data`, set `config_dir: ~/muse-config/muse` and `data_dir: ~/muse-data/muse`.

When `XDG_DATA_HOME` in the shell running Skillshare points at an account's store, the `muse` target is blocked, since it would manage the account's plugins as yours. Run Skillshare from a shell without it to manage your own Muse plugins.

An OMP account is a plugin target when its `config_dir` is a named profile's agent directory, `~/.omp/profiles/<name>/agent`. Skillshare runs `omp` with `OMP_PROFILE=<name>` (or the account's `cli`) and manages only that profile's plugin store, marketplace registry and cache. Another OMP `config_dir` does not redirect OMP's plugin store and is not a plugin target. When `OMP_PROFILE` or `PI_PROFILE` in the shell selects the same profile, the plain `omp` target is blocked for it.

The account takes the operations of the Agent it belongs to and keeps its own bindings under its own name, so a plugin can be installed in one account and not in the other. Accounts exist in global scope only: a project's plugins belong to the project, not to one account. `--target` and `--from` accept the account name, and the terminal picker and the dashboard's Plugins page list it next to the Agents.

### Cursor and Antigravity

These adapters copy the whole plugin into documented local discovery directories.
They do not require a CLI executable or modify marketplace registries:

- Cursor: `~/.cursor/plugins/local/<name>`; local imports must be allowed. Reload
  Cursor and check Customize. An installed marketplace plugin with the same name
  takes precedence over a local copy.
- Antigravity desktop: `~/.gemini/config/plugins/<name>` globally; `.agents/plugins/<name>`
  in a workspace (or an existing `_agents/plugins/` directory). If both workspace
  directories exist, consolidate them first. Native manifests are discovered in
  precedence order `.antigravity-plugin/plugin.json`, `.gemini-plugin/plugin.json`,
  then root `plugin.json`. Multi-plugin repositories can ship
  `.antigravity-plugin/marketplace.json`; when present, `antigravity` and
  `antigravity-cli` resolve exclusively from it and never fall back to
  `.claude-plugin/marketplace.json`.
- The standalone **agy CLI** has a separate plugin store. The `antigravity` target
  manages the desktop/workspace discovery paths, not that CLI store. `agy` is only
  a Skillshare target alias. Use `--target antigravity-cli` for the standalone CLI;
  `--target agy` retains its existing desktop meaning.

Use `plugin add` for these local packages. Importing pre-existing local folders or
marketplace installs is not supported. Skillshare refuses to overwrite unowned
folders, symlinks, or locally edited managed content. Python `__pycache__`
folders that a plugin's hooks leave behind when they run are not counted as edits.
An explicit Antigravity
manifest name keeps the identity stable across Git checkouts and snapshots.

### Herdr app {#herdr-app}

The `herdr-app` target installs Herdr mods and launcher apps by copying files. It
is global only. Installing does not run package code. Herdr's home is
`$HERDR_APP_HOME`, or `~/.config/herdr-app` when that is not set.

For a repository or local folder without a plugin manifest or marketplace catalog,
Skillshare looks for `mods/<id>/main.js` at the source root. For a package inside a
larger repository, paste its GitHub folder link (the folder containing `mods/`),
or paste a mod's `mods/<id>/main.js` link to select just that mod. Skillshare follows
that link's ref on update unless you choose another with `--source-ref`.
Mods are installed to `<herdr home>/mods/<id>`.

In the Dashboard, paste the link into **Repository or folder** and choose **Find
plugins**. For a launcher, also enter its path in **Herdr launcher executable**;
leave it empty for mods. A launcher can also use a plain `package.json`.
When the source lists several Herdr mods, select any combination or use **Select all**,
then review them together before applying. Skillshare tracks each mod separately;
it does not import layout or theme files.

When adding one mod with an explicit `left`, `right`, `top`, or `bottom` dock in
`mod.json`, **Show the mod panel in Herdr** is checked by default, and the CLI places it
without a flag. With the window open on the same computer, the preview includes installing
the files and adding its panel to the layout in use, including on reinstall. The window
stays on that layout. The first-party Skillshare mod adds its button and panel in the
same way, from either its Mod or its Layout package. Existing placements are not
duplicated. With Herdr closed, the Dashboard and the CLI install the files only and say
to add the mod again once Herdr is open; `--place` makes that an error instead. In the
Dashboard, such a mod's menu then offers **Show panel in Herdr**, which adds only the panel
and keeps the installed files. To only install files,
uncheck the option (on the CLI, pass `--no-place`) before previewing.

Herdr replaces its own layouts (`main`, `terminals`, `win98`) on every start, so on one
of them Skillshare first copies it once as `<name>-skillshare` and switches to the copy.
The next mod placed goes into that copy, switching to it again if the window went back
to the original. Each mod's nodes have IDs of their own
(`skillshare-dock-<mod>`, or `skillshare-toggle` and `skillshare-panel` for the
Skillshare mod), so several mods share one layout without replacing each other.

Deselecting Herdr and syncing uninstalls the mod and takes its nodes out of the layout,
keeping the declaration; the window does not move. Selecting Herdr and syncing
reinstalls the mod and puts its nodes back. If the layout has changed so that they no
longer fit, the mod is installed and the result says so. **Remove** takes out only the
mod's own nodes, leaving your edits and other mods. A copy Skillshare made of a Herdr
layout is deleted, after switching the window back to the original, once no other mod
is placed in it and neither the layout nor its sizes and theme were changed; otherwise
it is kept. Layout copies recorded by earlier versions are still switched off and
deleted when unchanged; an edited one is kept without the removed mod's nodes. Open
Herdr for any required layout switch.

Links that leave the mod's folder are not copied.

```bash
skillshare plugin add owner/herdr-mods --plugin my-mod --target herdr-app --no-tui -g
skillshare plugin add owner/lantern --entry bin/lantern-app --target herdr-app --no-tui -g
```

A launcher app such as Lantern needs `--entry`, the path to its executable inside
the source. The command takes the entry file's name: `bin/lantern-app` becomes
`lantern-app`. Skillshare copies the source into its state directory and prints the managed entry
path. Point your command at that path; it stays the same across updates. Launchers work on macOS and Linux only.

Skillshare owns the whole installed folder and replaces it on update. A local edit
blocks update and remove until you preserve it. Hidden files, `node_modules` and `__pycache__` in an installed folder are ignored when checking for edits, as are root `jsconfig.json` and root `.d.ts` files in a mod; an
update does not keep them. Source files with those names are still copied.
Removal deletes the whole folder,
including generated files. If a replacement was interrupted, inspect the backup
path reported by Skillshare before retrying.

Skillshare does not adopt a mod or launcher it did not install, and `import` is not
offered. If a mod or launcher with the same identity already exists, `add` refuses. Move it aside first, then add again:

```bash
mv ~/.config/herdr-app/mods/my-mod ~/my-mod.bak
```

`update` reports the installed path, without claiming the mod is running. Herdr reloads a mod
when its files change; check it with `herdr-app status`. A mod with `place: none`
is not placed for you; add it to a layout by hand. Herdr can place other mods in
the layout on first discovery based on their `place` setting. Uninstalling does not delete
layout entries written by Herdr outside of a Skillshare-managed copy. Before a launcher update, close the app's chat
and readouts, then reopen it after the update.

On a machine without the Herdr app (its home is absent), `sync`, `check` and
`update` skip `herdr-app` bindings, launchers included, without fetching anything,
and the plugin's other targets still run. The binding stays declared. `add` to
`herdr-app` on such a machine is refused. `remove` still removes the binding without creating the home. Other actions skip the binding. A home that exists but is not a folder blocks the target.

### Oh My Pi (OMP) {#omp}

OMP uses its own marketplace lifecycle, not Pi's package commands. Skillshare
manages reviewed local/Git plugin sources and imports native marketplace entries
identified as `name@marketplace`:

```bash
skillshare plugin add ./my-omp-plugin --target omp --dry-run --json -g
skillshare plugin add ./my-omp-plugin --target omp --no-tui -g
skillshare plugin import demo@my-market --from omp --dry-run --json -g
```

Installation requires OMP **18.6.1+**, a reviewed local/Git source and a verified,
previously unused cache destination and an absent scope-local runtime destination.
The runtime package name comes from the reviewed source, not just the marketplace
name. Existing module directories or links block installation rather than being
replaced; the destination is bound to the preview and checked again before install.
The adapter keeps the plugin tree together,
uses native marketplace installation, and verifies the resulting registration. Catalogs can use
`.omp-plugin/marketplace.json`, with `.claude-plugin/marketplace.json` as a fallback
only when no OMP catalog exists. An OMP catalog entry can point to a package with
`omp.extensions` or `pi.extensions` in `package.json`; its marketplace name identifies the plugin even
when the npm name differs or is absent. If two catalogs place the same plugin in
different folders, OMP keeps its own path, version and components. Text discovery
shows these builds on separate rows; JSON keeps one logical candidate with
per-target paths and metadata in `targetInfo`. The shared `version` is empty when
target versions differ or one is unknown; adding without an Agent does not record
an arbitrary build version. A missing or invalid OMP entry never
falls back to the Claude build while an OMP catalog exists.
Preview does not invoke OMP's native `--dry-run`, which can write files. Review
the source before applying: OMP can execute plugin
extensions and tools in-process at the next startup, without a project trust
prompt. Installation is not proof that those resources loaded successfully.

**npm dependencies:** `omp plugin install` copies a plugin without installing the
packages it imports. When the plugin's `package.json` lists `dependencies` or
`optionalDependencies`, Skillshare then runs
`bun install --production --omit=peer --ignore-scripts` in the cache folder OMP
installed it to, so a source does not need to ship `node_modules`. bun uses a
lockfile in the plugin's own folder; one at the root of a larger repository is
not copied. No install script runs, including the plugin's own `postinstall`, so a
dependency with native code must ship a prebuild. Peer dependencies are skipped
because OMP supplies the Pi runtime itself. The dependencies are not part of the
reviewed snapshot. bun must be on `PATH` on the machine running Skillshare;
without it the install is blocked. If bun fails, Skillshare removes the plugin
from that scope again with the scoped adapter described below and keeps the
cache: run the `bun install` command shown in the message in that folder to see
why, then sync again. An update removes the previous version before installing
the new one, so a failed update leaves neither in that scope until that sync.
Updates reinstall into a fresh cache, so they install the dependencies again.
When `sync` or `update` finds a plugin whose cache folder lacks dependencies its
`package.json` lists, as an install by an earlier Skillshare version or an
interrupted bun install left it, the plan says so and applying it runs the same
`bun install` there. If that fails, the plugin stays installed as it was; without
bun, the plan only says what is missing and the rest of the sync goes ahead.
`doctor` reports such a plugin too.

**Shared-cache limitation in OMP 18.6.1+:** its native uninstall and upgrade can
delete or replace plugin cache files still referenced by a different project.
Before 18.13.0 they check only the user registry and the current project's
registry. From 18.13.0 they also check the projects in OMP's
`project_registries.json` index, which lists only projects installed into since
that release. Neither establishes the safety of those operations across every project.
Skillshare does not invoke those destructive commands. **Remove** and
disable-plus-sync instead use a scoped adapter that deletes the installation's
registry entry, runtime selection and verified `node_modules` link. The plugin
is uninstalled from that scope, not merely disabled. Shared cache, marketplaces
and plugin settings are retained; [`plugin prune`](#omp-prune) removes the ones nothing uses.
Reinstall automatically chooses a fresh marketplace/cache identity when the old
cache still exists, without replacing files another project may use. Unreadable,
linked or non-directory cache destinations remain blocked. When an owned marketplace
is already registered, its catalog is refreshed before installation.

Removal requires the verified 18.6.1+ metadata contract, unambiguous JSON and
proven runtime-link ownership. A present native registry entry must match the
scope and have a verified version and cache path, even if the binding version
differs. A real module folder,
foreign link, npm dependency collision or ambiguous runtime owner is refused.
If the cache manifest is missing, the adapter requires a unique runtime-lock key
whose scope-local link points to that installation's cache; it never guesses the
marketplace name and reports success with the actual runtime link still installed.
Unverifiable active installations remain blocked. If native uninstall already
removed the cache, registration and runtime link/selection, Forget drops only the
stale Skillshare binding; another plugin's `node_modules` directory does not block it.
Native file changes invalidate the preview. Partially completed removal can be
retried from the retained cache and binding identity without saving full native
settings backups. Windows writes additionally require verifiable private ACLs;
Skillshare does not change permissions to make them pass. No extension code runs.

The adapter serializes Skillshare removals and checks native file revisions, but
OMP's plugin commands do not participate in its lock; do not run native plugin
mutations concurrently. This is not an atomic multi-file native transaction.
An update never runs OMP's native upgrade. It removes this scope's registration with
the same adapter, then installs the reviewed commit under a fresh cache identity, so
the retained cache stays for other projects. It downloads and checks that commit
before the removal: when the source can't be read, the old install stays as it was
and the update is reported as failed. If the install fails after the removal, the
binding is left `pending: install` and the next `update` finishes it. When the removal cannot be verified,
the update is blocked; `update --all` reports it as failed with the reason and
continues other targets. Imported code is
never upgraded without a reviewed source.

Project operations require the selected root to match OMP's native project
anchor; they never silently install globally or in an ancestor project. Named
profiles are selected with `OMP_PROFILE` or `PI_PROFILE` (`OMP_PROFILE` wins whenever it is
defined; `default` or empty selects the default profile). Each named profile has its own
plugin store, marketplace registry and cache under `~/.omp/profiles/<name>/`, or its
XDG data root when that profile directory exists there, and Skillshare touches only the
selected profile. An OMP account declared with `agent: omp` and
`config_dir: ~/.omp/profiles/<name>/agent` is offered as a plugin target pinned to that
profile; another config directory does not redirect OMP's plugin store and is not a plugin
target. When the selected profile is already managed by an OMP account target, the plain
`omp` target is blocked for that profile so the two never manage the same store; use the
account target or select another profile. Plugins the plain target installed there before you
declared the account stay its own: with that profile selected, remove them with `--target omp`,
then add them to the account. Accounts are global, so project mode always follows the selected
profile. Because the plain `omp` target keeps one local
receipt per plugin, switching `OMP_PROFILE`/`PI_PROFILE` to another profile blocks that
plugin's sync, import and remove with `Native account or scope changed`; to manage the same
plugin in several profiles, declare one OMP account target per profile. Plugin management
follows the selected profile, while skills and MCP for the plain `omp` target still use the
default `~/.omp/agent` unless `PI_CODING_AGENT_DIR` is set. `PI_CONFIG_DIR`, and
`PI_CODING_AGENT_DIR` in the default profile, still block plugin management. A relocated
native cache invalidates an existing preview.

Native npm/Git/link packages are visible in inventory but are not imported as
marketplace plugins. Manage those packages in OMP, or add the npm package with
Skillshare as described below. Do not separately copy a plugin's extensions, hooks,
skills or MCP entries into Skillshare's other resources.

#### Cleaning up old OMP marketplaces {#omp-prune}

Each OMP update installs into a fresh marketplace and cache identity and keeps the
old one, because another project may still use it. `plugin prune` removes the ones
nothing uses:

```bash
skillshare plugin prune --target omp --dry-run -g   # List what would be removed
skillshare plugin prune --target omp -g             # Remove it
```

Each run covers one plugin store. For an [OMP account](#accounts), pass its name, such as
`--target omp-work`.

Only marketplaces this configuration created are candidates: a `skillshare-*`
marketplace registered from this configuration's snapshot folder, or a cache folder
whose snapshot is still there. One stays when this configuration's plugin state
still names it, OMP lists it as installed, or one of these refers to its cache by a
registry entry or a `node_modules` link:

- the user plugin registry;
- the current project's registry, in project mode;
- each project in OMP's `project_registries.json` index;
- each project any Skillshare configuration on this machine installed OMP plugins into.

For each one it removes, Skillshare runs `omp plugin marketplace remove`, which drops
only the registration and OMP's catalog copy, then deletes its plugin cache folders
and its snapshot. If one of those registries, the index or a plugin state can't be
read, nothing is removed. A project neither source knows of is not checked: one where
you installed a Skillshare marketplace's plugin with `omp plugin install` yourself,
using an OMP release before 18.13.0. Marketplaces another configuration created, such
as a project's own, are left to that configuration's `prune`.

In a terminal, prune lists what it would remove and asks first; with `--no-tui` or
`--json` it removes without asking. `--json` reports `removed` and `kept` entries
with their cache folders, snapshot and size. `update` never prunes.

#### npm packages for Oh My Pi

`plugin add npm:<package>` also installs a package published to npm into OMP, at user
or project scope:

```bash
skillshare plugin add npm:@scope/package --target omp --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target omp --no-tui -p
```

OMP's own `omp plugin install --scope project` does not accept npm sources, and
Skillshare does not run it with one. Instead Skillshare asks the public npm registry
(`registry.npmjs.org`) for the package, downloads its tarball, checks it against the
sha512 integrity the registry publishes, and unpacks it. The preview lists that copy,
and OMP installs it through the marketplace path above, followed by the bun step for
its npm dependencies. No install script runs. The package's `package.json` must declare
`omp.extensions` or `pi.extensions`; otherwise the OMP row is blocked and a Pi target in the
same add is still installed. When the package holds several plugins, choose one with
`--plugin`. Links and other special entries in the tarball are skipped, and an entry whose
path leaves the package refuses the whole package.

OMP takes the package name alone, for npm's latest version, or an exact version such as
`npm:<package>@1.2.0`. A range or tag is refused, because it can change after the review.
If npm publishes a new version between the preview and the apply, the apply asks you to
preview again. `check` compares the recorded version with npm's latest without downloading
the package, and `update` installs the new version through the same refresh as any OMP
source; a package added with an exact version stays on it. Skillshare always asks the
public registry, even when an `.npmrc` names another registry for the package, so a
package published only to a private registry cannot be added to OMP.

Adding with both Pi and OMP targets records one package. Pi downloads its own copy and
runs its install scripts, as described under npm packages from pi.dev; OMP installs the
copy Skillshare downloaded. `import --from omp` still does not import an npm package OMP
installed with bun.

#### Choosing standalone OMP extensions

Open an OMP target's **Extensions** tab to review file-based selection. Cards group
files by source and scope, with plugins grouped by their inspected package root
and other files by directory. File lists remain visible. Plugin cards use a package
icon and `Plugins · <name>` heading from the native package identity, not the
extension folder name. Known manifest versions and scope stay visible, with an
**Open Plugins** navigation icon rather than repeated origin tags. Shared folders
are plugin-relative, and full file paths remain in tooltips. **Details** uses the
same labeled two-column layout as Pi for the full source, native name, selection
identifiers and notes. Missing identity metadata falls back to the inspected
folder; no package identity or version is guessed. Read-only
reasons and links to Hooks or Plugins remain visible with their entries.
Supported standalone modules have switches; **Preview** shows the change and **Apply**
writes only `disabledExtensions` in the selected native YAML settings file.
Global, project and explicitly configured account directories remain separate.
The editor preserves unrelated YAML and comments, checks the reviewed revision
again under OMP's native lock, and refuses stale or busy writes.

Selection editing requires a verifiable OMP **18.6.1+** package behind the selected
launcher. Unidentified versions, standalone binaries and wrapper launchers stay
read-only. This check reads package metadata without running OMP. Same-name
module groups, explicit files that bypass the disabled-name filter, ambient
`hooks/pre|post` factories, uncertain selection and linked paths are read-only.
Hooks-owned and plugin-owned entries stay with their respective managers.

The backup records the before/after selection and settings hashes under
`omp-extensions/backups` in Skillshare's state directory, not unrelated YAML
values or credentials. It is a selection recovery record, not a whole-settings
restore. A successful apply describes configuration on disk, not a running
extension; restart/reload remains an OMP action.

### Pi and OpenCode

Pi keeps the first global registration and the last project registration of a
package. If an earlier global or later project source has an unresolved identity,
Skillshare cannot prove which entry owns a package and keeps potentially shadowed
entries Unknown/read-only, including inherited project deltas. It does not guess
identity by stripping URL queries. Proven entries outside that ambiguity remain editable.

Pi uses `pi install` / `pi remove`; inventory reads documented package settings
without loading extension code. `PI_CODING_AGENT_DIR` is respected. Pi project
trust must be established in Pi; Skillshare does not pass `--approve` for you.

#### npm packages from pi.dev

`plugin add npm:<package>` installs a package published to npm, such as one listed on
[pi.dev](https://pi.dev/packages), through Pi itself:

```bash
skillshare plugin add npm:@scope/package --target pi --dry-run --json -g
skillshare plugin add npm:@scope/package@1.2.0 --target pi --no-tui -g
```

Pi downloads the package and runs its install scripts, so Skillshare can't review its
content first; check the package on pi.dev or npm before adding it. `discover` does not
accept npm sources, and an npm source takes no `--source-ref` or `--entry`, nor `--plugin`
unless an OMP target is chosen.
Only Pi targets, including a Pi account that runs `pi`, and Oh My Pi take npm sources;
Oh My Pi installs them differently, as described under npm packages for Oh My Pi. For a Pi
account that runs another executable, install the package with that executable, then import it.
With `--project`, Pi installs the package into the project's settings; once the project
has a `.pi` folder, Pi changes its packages only after you trust the project in Pi.

Pi keeps one entry per package name. If Pi already has the same source, `add` imports
it; another version of the package is installed, and Pi replaces that entry's source.
`update` runs `pi update`, except for a package pinned to an exact version, which Pi
keeps: add the package again with the new version instead. For a package added without a
version, `check` compares the version in the installed package's `package.json` with the
version npm's `latest` tag names on the public registry, and `update` leaves a package that is
already at that version alone. A package added with a version range or tag, one that the
environment or an `.npmrc` sends to another registry, or one whose version is not a plain
`X.Y.Z`, is reported as something to check in Pi. The dashboard shows the installed version of every Pi package, on
the Plugins page and in a Pi target's Extensions tab. When you turned off some of the
package's extensions, Pi keeps those rules on the new version, and Skillshare records them
again so a later reinstall restores them. A Pi package that another Skillshare package
already manages is refused; update or remove that one instead.

In the dashboard's add dialog, you can paste the `pi install npm:<package>` command or the
package's pi.dev address; either becomes its `npm:` source.

#### Choosing a package's extensions

In the dashboard, the target page of `pi` and of a Pi account has an **Extensions**
tab. It lists each package entry of that target's `settings.json` with the
extensions its filters select. Packages managed by Skillshare use a package icon
and `Plugins · <name>` heading, matching OMP plugin cards. They retain the installed
version, scope and relevant project override shape; the navigation icon opens
Plugins. Unmanaged Pi packages keep their native identity and Pi icon. This
presentation does not change ownership or extension-selection rules. Extension
rows remain visible; **Details** independently shows the source and filter rules.
A switch writes one exact `+path` or `-path` rule
into that entry's `extensions` list. When removing the file's own exact rule already
gives the state the switch asks for, the switch removes that rule instead, so turning
a file back to what the remaining rules select leaves no rule behind. **Remove rule**,
shown when the switch would not remove the rule itself, deletes the exact rule for that
file, written as a relative or an absolute path, and the file then follows the
remaining rules; the preview shows the result. Apply shows a preview first and
edits only those lists: the entry's other keys, its `skills`, `prompts` and
`themes` filters, glob and `!` rules, and the rest of the file stay exactly as
written. A string entry becomes `{"source": ...}` so it can hold a rule. For a
string entry, Pi takes a package's skills, prompts and themes only from its `pi`
manifest, while an object entry also loads them from the package's `skills`,
`prompts` and `themes` folders when the manifest leaves them out. A string entry
of a package with such a folder is read-only, because Skillshare can't show that
converting it leaves those resources as they are. A source that is one file is
read-only too, because Pi loads it as it is and ignores filters. A user-scoped npm registration without a managed cache is Unknown/read-only, not
necessarily uninstalled: Pi may use a legacy global npm/pnpm root that Skillshare
does not probe. If the file changed after the preview, or Pi holds its settings lock, nothing is written.
An empty lock directory older than Pi's 10-second stale threshold can be reclaimed
only if its inode and mtime are unchanged. Fresh, renewed, replaced, nonempty,
file, and symlink locks are refused. Reclamation follows Pi's stale-lock protocol;
age does not prove an owner has died, and the final check/removal is not an atomic CAS.
While writing, Skillshare holds that lock the way Pi does and writes nothing if it
loses it. Before each apply, Skillshare saves a persistent record of the changed
extension lists and the before/after file hashes. Successful records are kept
without automatic pruning; if Apply fails, only the new record for that attempt
is removed. This is not a copy of `settings.json` and cannot restore the whole file. The tab lists every package in the settings, including ones installed with Pi itself, such as `npm:` packages from [pi.dev](https://pi.dev/packages). Skillshare installs and removes packages only through `plugin`: `plugin add` takes a local directory, a Git source or an [npm package](#npm-packages-from-pidev), and `plugin import --from pi` adopts a package installed with Pi.

Skillshare reads packages without running them, so the tab shows what the
settings select (switches and selection notes), not whether Pi loaded them; reload Pi
after applying. A file the settings name but the package lacks is marked as
missing. A choice Skillshare can't work out shows **Can't tell** with the reason
and where to change it, never a guessed on or off. Editing needs the target's own
Pi to be 0.99.2 or later (the oldest version checked against Pi itself) and
strict JSON settings; an older version is read-only and the tab says which version it found. A Pi account that runs a
different executable is read-only, and Skillshare does not run it. An entry whose
list is `[]` (nothing loads) is read-only, as is any extension decided by a
pattern Skillshare cannot evaluate, such as `?` against an emoji. An entry with an
empty source, or whose source or rules contain an unpaired UTF-16 surrogate escape
or invalid UTF-8, is left as written and read-only, since Skillshare can't read it
exactly as Pi does. Pi uses only the first global entry of a package, so when
Skillshare can't read that entry, the package's later entries are read-only too.

A project that syncs to Pi has the same tab on its project page. It shows each
package as the project's settings select it on top of the global ones, marked as
inherited from `pi (global)` or as a project override. A switch saves a rule to
the project's `.pi/settings.json` only, the way `pi config` does: a global package
gets a project entry `{"source": ..., "autoload": false, "extensions": [...]}`
that changes only the files it names and leaves the global entry as it is. A local
source is written relative to `.pi`, an npm or git source as the global settings
have it. When the last project rule of such an entry is removed, the entry is
removed only if that cannot reveal an earlier registration's filters; otherwise
the empty winning override is kept. Only explicit JSON `false` means a delta;
`autoload: null` is not `false`. A project entry with `autoload: false` and no global entry loads only the
files it names with `+`. The file, and its `.pi` folder, are created only when you
apply. The global settings and Pi's `trust.json` are never written, and
Skillshare never trusts a project for you: Pi uses the project's settings only if
it trusts the project. A global source that carries credentials or a query is
never copied into a project, so that package is read-only there, and so is every
package when the project's settings have an entry Skillshare can't read. Apply
holds Pi's lock on the project file and checks both settings files and the
package again right before it writes. Extensions in Pi's own `extensions`
folders, including files linked there by [extras](./extras.md), are listed
read-only with where to change them; a project lists its own folder, which Pi
reads only if it trusts the project, and the global one.

OpenCode v1 registers the managed entry file; v2 registers the package directory as a file URL in `opencode.json` or the
existing `opencode.jsonc`, preserving comments and unrelated entries. Version 1
uses `plugin`; version 2 uses `plugins`. `XDG_CONFIG_HOME` and an absolute global
`OPENCODE_CONFIG` are respected; ambiguous or unsupported overrides are rejected.
Skillshare asks the OpenCode CLI for its version to choose the schema: the one
[`SKILLSHARE_OPENCODE_CLI`](/docs/reference/appendix/environment-variables#skillshare_opencode_cli)
names, otherwise `opencode` on PATH, otherwise the CLI that OpenCode Desktop bundles.
A v2 directory package that [`hooks`](./hooks.md) registers in the same `plugins`
array (`plugins/skillshare-NAME`) belongs to hooks; `plugin list` and
`plugin import` do not show it.

A local OpenCode v1 source needs its built entry (`main`, a string root export, or `index.js`). v2 uses the directory loader: `name` plus a string root or `./server` export, or a root `server`/`index` file (`.ts`, `.tsx`, `.js`). `--entry` does not override v2 directory loading; conditional and fallback server exports are refused. Both `@opencode-ai/plugin` and `@opencode/plugin` identify OpenCode packages. Manifests and dependency requirements remain unchanged. Skillshare does not
run build scripts or install dependencies into the source. Registration is not
proof the module loaded successfully; check OpenCode after reload.

Import accepts plain Pi package sources and, on Pi 0.99.2 or later,
filtered object entries with supported sources and option shapes. Preview lists
retained field names, never opaque values. Import changes neither native settings
nor installed files. The original entry is kept in private Skillshare state;
the local receipt stores only its digest. Sync/update retain the live entry. When
uninstalling, Skillshare captures its latest rules and options; reinstall restores
that object before native installation, avoiding a default-enabled window.
Multiple restores in one Apply recognize only that Apply's own exact writes;
unrelated settings changes still stop later restores.
Keep private state with these bindings: a missing, modified, or cross-target record
blocks restoration. On Windows, new registration directories use protected owner/SYSTEM
ACLs. Existing directories and records must grant access only to the current user and
privileged SYSTEM/Administrators principals; unsafe or unverifiable ACLs refuse import
or restoration. Skillshare does not rewrite existing ACLs: retain the records and repair
their access protection as the owner before retrying. Unresolved sources, ambiguous precedence, unsupported encoding,
and local references Pi would normalize remain read-only. Plain OpenCode entries
can be imported; filtered OpenCode entries are still rejected.
Imported Pi packages are updated with `pi update SOURCE` in global mode, which
keeps their settings entry; a project's are updated in Pi, because `pi update`
also reaches global packages. Imported OpenCode v1 packages are updated in their
native tool. OpenCode v2 global package imports can use its native update command; imported local directories are left for you to update without running dependency installers; project imports must be
updated natively because the v2 update command is global.
OpenCode answers an update in a folder whose plugins it has not loaded yet with
`Plugin is not configured` ([anomalyco/opencode#54654](https://github.com/anomalyco/opencode/issues/54654)),
so Skillshare runs the update again up to three times, three seconds apart, before
it reports that error. A package that OpenCode's settings no longer list is skipped.

```bash
skillshare plugin add ./cursor-plugin --target cursor --no-tui
skillshare plugin add ./agy-plugin --target agy --no-tui -p
skillshare plugin add ./pi-package --target pi --no-tui
skillshare plugin add ./opencode-package --target opencode --no-tui
skillshare plugin import npm:my-pi-package --from pi --name my-package --no-tui
```

## Refs and explicit entries

**Add plugin** accepts an optional Git ref beside the source, and an OpenCode entry on
the OpenCode row when it cannot detect one. Leave them empty for the normal guided flow. The terminal wizard accepts the same
flags; automation can use:

```bash
skillshare plugin discover obra/superpowers --source-ref v6.3.0 --json
skillshare plugin add owner/repo --source-ref v1.0.0 --target copilot --no-tui
skillshare plugin add ./package --entry dist/plugin.js --target opencode --no-tui
skillshare plugin add ./lantern --entry bin/lantern-app --target herdr-app --no-tui -g
skillshare plugin update review --source-ref v1.1.0 --target claude --dry-run --json
```

Shared bindings record `source_ref`; the resolved `commit` stays in the local receipt. Installation uses the
locally reviewed commit; `check` and `update` resolve the configured ref again, so a branch
can advance while a commit remains pinned. Without a configured ref, `check` first asks the
remote which commit its default branch points at, and downloads the source only when that
commit differs from the installed one. `--revision` is a preview token, not
a Git ref. `--entry` is relative to each candidate's package root and must already
exist; it does not trigger a build or package-manager install.

Copilot and Antigravity CLI installs use reviewed local snapshots. Imports have
no reviewed source for reinstall: after removal, install in the native client and
sync again. Grok also requires native trust before install/reinstall. Skillshare
never supplies native trust approval flags.

Muse Code installs the reviewed snapshot with `muse plugins install` and removes it
with `muse plugins remove`, which keeps the plugin's data folder. Muse reads one
manifest, in this order: an Agent Plugins root `plugin.json`, `.muse-plugin/plugin.json`,
`.claude-plugin/plugin.json`, then `.codex-plugin/plugin.json`. Of a Claude or Codex
package it runs skills, commands, hooks and MCP servers, so a package with none of
them is not offered to Muse. Skills and commands work once the plugin is installed.
Hooks, MCP servers and agent definitions stay off until you run
`muse plugins approve`, which Skillshare never runs, and any change to the package
sends approved ones back to review. Muse refuses a plugin whose MCP server is not
stdio or sets `env`; the error names the `muse plugins validate` command that shows
why. Muse plugin names are lowercase, so a package named otherwise is blocked. When
Muse already has a plugin of that name installed from a folder of your own, Skillshare
leaves it alone: it neither installs over it nor removes it. A plugin you disabled in Muse stays disabled after an update,
or after `manage` or a source change replaces it. Muse plugins are global only, because Muse's project scope still installs into
your own plugin store.

## Compatibility and boundaries

- Claude requires its native `.claude-plugin/plugin.json` package.
- Codex accepts `.codex-plugin/plugin.json` and recognized portable root
  `plugin.json` packages. When a package has both, Codex installs from the portable
  root `plugin.json`, so Skillshare expects that manifest's version, or `1.0.0`
  when it has none.
  A package with neither is offered to Codex when it has `.claude-plugin/plugin.json`:
  Codex reads that manifest itself and uses only the parts it supports, such as
  skills and MCP servers, so Claude agents are not offered to Codex. A package
  with none of those parts, such as one with only agents, is not offered to Codex.
  Skillshare does not convert or rewrite the package. A malformed or unrelated root
  `plugin.json` is ignored, as in Codex. An explicit `.codex-plugin/plugin.json` or
  recognized Agent Plugins root manifest is never replaced by the Claude manifest,
  even when invalid, unsupported, or linked.
- Sources may contain a marketplace with local plugin entries. Native
  catalogs are merged by plugin name, retaining each target's package path; external
  entries are reported with instructions to add their repository directly or
  install natively and import. Command-based sources are not auto-approved.
- Complete source snapshots retain plugin scripts, assets, and safe relative
  symlinks (including `AGENTS.md → CLAUDE.md`). Absolute, escaping, dangling,
  cyclic, and `.git`-referencing links and special files are rejected; sources are limited to 20,000 files and 100 MiB. For larger marketplaces, only the catalogs, selected plugin folders and files needed by their links are copied. The limits apply both per package and to the combined selection.
- Native installation is not proof of runtime activation. Restart/reload the
  Agent and complete authentication or hook trust in that Agent.
- Codex runs `codex` from `PATH`. When it is not there, Skillshare tries Homebrew's
  `/opt/homebrew/bin` and `/usr/local/bin`, then the CLI inside the Codex desktop app
  (`ChatGPT.app` or `Codex.app` on macOS, `%LOCALAPPDATA%\OpenAI\Codex\bin` on Windows). Set
  [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli)
  on a machine where Codex is elsewhere. An account with its own `cli` is not searched.
- Codex native project installation is not provided by this adapter. Sync
  selection still works for global Codex installations.
- Codex has no update command, so an update adds the plugin again from the
  refreshed snapshot. Adding always enables it, so a plugin disabled in Codex is
  skipped. An imported Codex plugin is updated with
  `codex plugin marketplace upgrade NAME`, which reinstalls every plugin Codex
  installed from that marketplace, as Codex also does when it starts.
- An update reports a failed target and its reason while continuing healthy targets;
  intentional skips remain pending for a later sync. A dry run prints the complete
  plan and exits nonzero on failure; isolated failures include `failed: true` in JSON.
- When updating an imported Claude plugin, Skillshare refreshes its marketplace first. If the installed version stays the same, the result is `unchanged`.
- Imported plugins retain their original marketplace identity. `check` cannot
  infer release availability for an imported plugin without a source, except an npm
  package in Pi, which it checks against npm. If an
  imported Claude or Codex plugin's native marketplace is gone, sync and update
  skip that target and say so. A new machine requires an explicit local import,
  even if a marketplace with the same name exists, unless the binding declares a
  [native ID](#native-ids). Restore the marketplace in the Agent, or remove
  the target and add the plugin again from its source; Skillshare never moves an
  imported plugin to another source on its own.
- Skillshare registers one marketplace per managed Claude/Codex plugin, named
  `skillshare-<plugin>-<hash>` (older installs keep `skillshare-<hash>`).
  Removing or excluding the plugin also removes that marketplace, even when the
  plugin is already gone; a failed cleanup is retried on the next sync. An update
  registers it again if it went missing. Same-name registrations at another path
  and imported plugins' marketplaces are left alone; snapshots and native caches
  are retained.
- These registrations point at this machine's Skillshare state directory, in
  user and project settings alike. Sharing Agent settings through Git or a
  dotfile manager carries paths that do not exist elsewhere; add the plugin from
  its source on each machine instead.
- Claude also reads a skill folder in its skills directory that has a plugin
  manifest as a plugin named `<name>@skills-dir`, and loads only one plugin per
  name. Adding a Claude plugin with the same name says so in the preview: Claude
  loads the plugin and skips the skill folder until one of them is renamed or
  removed.

The native lifecycle is exercised with Claude Code `2.1.276`, Codex CLI
`0.154.0`, Pi `0.85.1`, and Copilot CLI `1.0.86`. Antigravity CLI
`1.2.6` was checked with isolated native install/list/remove operations. OpenCode `1.18.31` is used to verify version-aware
registration; the v2 schema is covered by fixture tests. Cursor, Antigravity and
Herdr app filesystem lifecycles are tested in isolated directories, without claiming GUI
runtime activation. Installed command capabilities and inventory schemas are checked at
runtime; unsupported operations are blocked with an explanation.

## Official format references

- [Cursor local plugins](https://prod.cursor.com/docs/plugins)
- [Antigravity desktop plugins](https://www.antigravity.google/docs/plugins)
- [Antigravity standalone CLI plugins](https://www.antigravity.google/docs/cli/plugins)
- [Pi packages](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/packages.md)
- [OpenCode v1 plugins](https://opencode.ai/docs/plugins/)
- [OpenCode v2 plugins](https://opencode.ai/v2/docs/plugins)

## Cleaning up old plugin copies {#prune-copies}

Skillshare keeps a copy of each plugin it installs in `<StateDir>/plugins/<config-path-hash>/`,
and the Agent loads the plugin from there. Updating or removing a plugin can leave the old copy
behind. `plugin prune` without a target moves the copies nothing uses to the [trash](./trash.md):

```bash
skillshare plugin prune --dry-run -g   # List what would be moved
skillshare plugin prune -g             # Move it to the trash
```

In the dashboard, open **Settings → Storage** and select **Check**.

A copy stays, with the reason shown, when:

- this configuration's plugin state names it;
- the settings of Claude Code, Codex, Pi, OpenCode or OMP name it, in any of their config folders in your home folder, in a configured [account](#accounts), or in a project. Project mode looks at this project; global mode at the ones under [`projects`](../targets/configuration.md#projects), the ones listed in Pi's `trust.json`, and the ones whose Pi extensions you changed in the dashboard;
- Copilot, Grok, Muse or the Antigravity CLI lists the plugin as installed;
- one of those files or tools can't be read or doesn't answer;
- an update of it did not finish, or its files were changed.

OMP keeps its own record of old copies. [`plugin prune --target omp`](#omp-prune) removes the ones
no longer used there, copy included; it needs the `omp` CLI.

Only this configuration's copies are checked. In global mode, any other
project, or one whose folder is away, is not looked at; restore the copy if that project needs it.

In a terminal, prune lists the copies and asks first; with `--no-tui` or `--json` it moves them
without asking. They stay in the trash for at least 7 days; the next `sync`
in a terminal after that deletes them and frees the space. A sync from the dashboard or with `--json` does not;
[`trash empty`](./trash.md) frees the space at once.
[`trash restore`](./trash.md#restore) puts a copy back where it was. Nothing prunes on its own.

## Shared declarations and local installations {#host-state}

`plugins.version: 2` stores intent in global or project configuration: package
source/ref/plugin/entry, target-specific source overrides, `sync` selection, or
`imported: true` for native-only targets. A target's effective source is recorded
explicitly so changing package defaults cannot change another target's distribution.

```yaml
plugins:
  version: 2
  packages:
    router:
      source: https://github.com/acme/router.git
      plugin: router
      bindings:
        pi: {source: https://github.com/acme/router.git, plugin: router}
        omp: {imported: true}
```

Each machine keeps native IDs, reviewed commits/digests/versions, private Pi
registration references, pending operations and its
[own selections](#machine-local) under
`<StateDir>/plugins/<config-path-hash>/state.json` (local format version 1).
State is keyed by the config's **absolute path**. Moving or renaming a project
folder or config starts a new state namespace. Previous installs are not
implicitly tracked or cleaned up; remove them through the old config location
before moving, or manage/import them explicitly at the new location.
Keep StateDir machine-local. Sync, update, verification, failure and retry never
write shared declarations; `update --source-ref` writes only a changed desired ref.
Reads capture legacy evidence under the local operation lock without changing shared YAML. If another operation holds the lock, the read leaves persistence to that operation or the next unlocked read. Explicit add, import, selection
and removal edit declarations with changed-byte checks. This does not merge simultaneous
Syncthing intent edits: concurrent declaration edits can still conflict.

On a new machine, sync reviews source content and derives that machine's native
snapshot paths. Review and commit pinning are per machine: a branch ref resolves
when that machine installs or updates it, so non-interactive sync on another
machine can install a newer commit. A ref change also resolves locally. Set
`source_ref` to a commit SHA to pin all machines to the same revision.
Local source paths remain user input and must exist on each machine.
Native-only targets show **Import required on this machine**: install natively,
then run `plugin import LOCAL-ID --from TARGET --name NAME` on that machine, or
declare a [native ID](#native-ids) so sync installs it.
Repeating that import records the local ID without rewriting identical intent.
Importing into an existing source-managed target records only a local receipt;
other machines keep their source recipe and working installation. Reimporting
the same native ID with an existing verified source binding preserves its source
recipe.
An explicit Pi `add npm:PACKAGE` shares an npm install recipe and Pi runs its
install scripts; an npm import shares only native-only intent.

Import never fetches a remote source. For a manually written remote recipe without
`plugin:`, set `plugin:` to the native package name before importing so Skillshare
can verify its identity offline. Recipes created with `plugin add` already record
this identity. Local directory recipes can be discovered locally.

Old configurations remain readable. Native IDs are adopted only with local
inventory and, for source installs, owned snapshot evidence. Foreign pending
operations are ignored. Reads and sync leave old YAML unchanged; the next actual
declaration edit writes version 2. Unresolved legacy bindings remain private,
passive hints across that edit. They are retried in their original native context
and become receipts only after ownership checks, retaining the old intent for
cleanup even if its shared target was removed. Legacy npm entries cannot prove whether they
came from add or import, so they remain native-only; explicitly add the npm spec
again to establish a shared recipe. Upgrade **every writer** of a shared config
before editing version 2; older binaries cannot safely write this format. On **each
machine**, run `skillshare plugin list` against the shared config while it is still
legacy YAML, before any machine makes the first v2 declaration edit. This captures
that machine's legacy hints locally, even if its native client is temporarily unavailable.

A machine returning after a target or source changed retains its previous local
receipt until cleanup succeeds. Failed cleanup or replacement remains local and
retryable. Repointing/removing an account preserves its old receipt and requires
resolving the previous native context before cleanup. Authentication, native
settings and trust remain in each tool; do not copy them as plugin state.

When a shared source-managed target changes source, `plugin sync NAME` (or
`plugin update NAME`) reviews cleanup and replacement together. For OMP, a runtime
link is treated as about to be freed only when the same plan verifies its old
installation owns that exact link. Cleanup runs before the replacement installs;
for OMP, the new source is downloaded and checked first, so when it can't be read
the old installation stays as it was. Shared cache and plugin settings are retained. Foreign links, real directories,
and competing owners still block replacement. If cleanup or installation fails,
run sync again to retry the remaining local work.

### Native IDs shared across machines {#native-ids}

A Claude or Codex plugin installed from the Agent's own marketplace has the same
ID on every machine, such as `name@claude-plugins-official`. A binding can declare
that ID instead of a source, so a new machine installs it natively:

```yaml
plugins:
  version: 2
  packages:
    review:
      bindings:
        claude:
          native: review@claude-plugins-official
          marketplace: anthropics/claude-plugins-official
```

`native` is the Agent's plugin ID, `NAME@MARKETPLACE`. `marketplace` is optional:
a GitHub `owner/repo` or a Git URL that sync adds the marketplace from when this
machine does not have it yet. Without it, a machine missing the marketplace
blocks with a message naming it. A `native` binding has no source fields. A
Claude binding works in global and project config; a Codex binding is global
only, since Codex has no project installation.

Skillshare does not review a plugin installed from the Agent's marketplace. Sync
therefore installs a declared native ID only when it is approved: the terminal
wizard and the dashboard's Plugins page approve it when you apply the plan they
showed, and `--no-tui`, `--json` and `sync --all --plugins` skip it with a note
until you run `skillshare plugin sync --accept-native`. A machine where the
plugin is already installed records it without running anything.

To write this declaration, install the plugin in the Agent and import it with
`--share`:

```bash
skillshare plugin import review@claude-plugins-official --from claude --name review --share --no-tui
```

The import reads where the marketplace was added from in the Agent's own list and
replaces the binding's source with `native` and `marketplace`. A marketplace
added from a local folder or pinned to a ref is refused, because other machines
cannot add it the same way. A machine that installed the plugin from the old
source switches to the native install on its next approved sync: the source
install is removed, then the native ID is installed. Until then it keeps the
source install. A machine that imported a different ID under the same package
name switches the same way, and the review lists the removal of that local
install before the native install. When the marketplace has to be added first,
the review names the source it is added from. The dashboard's import dialog has
the same choice as a checkbox.

A local import remains installed when its shared source recipe changes. To switch
to the shared source recipe on this machine, run:

```bash
skillshare plugin unimport NAME --target TARGET --no-tui
skillshare plugin sync NAME --no-tui
```

`unimport` requires one or more explicit `--target` flags, an existing local import
receipt, and a shared source recipe for each selected target. It uninstalls the
imported binding on this machine using the target's removal adapter, then drops
its local receipt. Shared declarations and other machines' installations stay
unchanged. The next sync installs the shared source recipe.

Uninstalling also removes native-client configuration or login associated with that installation.

A flat-file registration left by an older Skillshare OpenCode v2 adapter is rejected for add/import/sync/update. Remove the old managed binding and add its directory package again. Removal remains available and leaves unrelated native registrations untouched. A runtime version change after preview requires a fresh preview.
