---
sidebar_position: 21
description: Reference for skillshare project, which registers project folders in the global config so skills, agents and extras sync into them without a per-repo .skillshare/ setup.
---

# project

Manage the project folders the global config syncs skills, agents and extras into, without creating a `.skillshare/` configuration in each folder. A project is saved in `config.yaml` unless you keep it on this machine only.

`project` always uses the global config, even when run inside a project. This differs from `-p` / `--project`, which selects a repo's own configuration and is rejected by this command. Use [project mode](/docs/understand/project-skills) when teammates should receive the setup with the repo.

## Usage {#usage}

```bash
skillshare project                          # Same as project list
skillshare project list --json
skillshare project show <project> --json
skillshare project add <root> --target T [options]
skillshare project add <root> --scan DIR --target T [options]
skillshare project edit <project> [options]
skillshare project sync <project> [--dry-run] [--json]
skillshare project localize <project> [--dry-run] [--json]
skillshare project share <project> [--yes] [--dry-run] [--json]
skillshare project remove <project> [--shared] [--force] [--yes] [--dry-run] [--json]
```

`add` requires an existing folder and at least one target. Other commands accept the effective project name (custom name or folder basename) or its root path. Prefix relative paths with `./` or `../` to select a root explicitly. If a bare token matches one project's name and another project's root, the command reports both candidates instead of choosing one. Symlink aliases stay separate registrations.

## Flags {#flags}

| Flag | Applies to | Description |
|------|------------|-------------|
| `--target T` | add, edit | Target tools; repeat or use a comma list. Required for add; replaces the entire list on edit |
| `--name N` | add, edit | Custom name; `--name=` restores the folder basename |
| `--skills`, `--no-skills` | add, edit | Enable or disable skills; enabled by default on add |
| `--agents`, `--no-agents` | add, edit | Enable or disable agents; disabled by default on add |
| `--skills-mode MODE`, `--agents-mode MODE` | add, edit | `merge`, `symlink`, or `copy`; empty value clears the override |
| `--skills-naming NAMING` | add, edit | `flat`, `standard`, or `prefixed`; empty value inherits |
| `--skills-include P`, `--skills-exclude P` | add, edit | Repeat for multiple glob patterns; replaces the corresponding list; empty value clears it |
| `--agents-include P`, `--agents-exclude P` | add, edit | Same replacement semantics for agents; filters require merge or copy mode |
| `--add-include P`, `--add-exclude P`, `--remove-include P`, `--remove-exclude P` | edit | Add or remove one skills pattern and keep the others; repeat for more. An added pattern that is already there changes nothing; removing one that is not there only warns. Once the last include pattern is gone, every skill syncs again. Skills must be on and in merge or copy mode |
| `--add-agent-include P`, `--add-agent-exclude P`, `--remove-agent-include P`, `--remove-agent-exclude P` | edit | The same for agents |
| `--git-exclude`, `--no-git-exclude` | add, edit | List what sync delivers into the folder in its Git `info/exclude`, or stop; without either, [`projects_git_exclude`](/docs/reference/targets/configuration#projects-git-exclude) decides. See [keep synced files out of git status](#git-exclude) |
| `--scan DIR` | add | Also add each Git checkout below this folder of the root, with the same settings; repeat for more folders. See [checkouts in a workspace](#scan) |
| `--machine-local` | add | Save on this machine only, not in `config.yaml` |
| `--shared` | add, remove | add: save in `config.yaml` even when [`projects_storage`](#local-registrations) is `machine-local`. remove: also remove `config.yaml`'s copy of a project this machine overrides |
| `--sync` | add, edit | Save, then sync this project's skills, agents and extras; force is off |
| `--dry-run`, `-n` | add, edit, sync, remove, localize, share | Preview without writing or prompting |
| `--force`, `-f` | edit, remove | Also remove merge-mode skill links when a source folder is not available or empty; its skills are not copied back |
| `--yes` | remove, share | Skip confirmation; required for removal with JSON unless previewing. share asks only when `config.yaml` has different settings for the project |
| `--json` | all | Structured output; check the process exit code as well |
| `--global`, `-g` | all | Explicit global scope (also the default for this command) |
| `--help`, `-h` | all | Show help |

If a rename would change which skills or agents reach the project, the CLI and API list the changes and stop before saving. To keep a skill limited to `app@claude` when renaming `app` to `shop`, add `shop@claude` to its `targets` first. Remove the old name after the rename.

Resource settings turn on that resource, including clearing an existing `enabled: false`. Omitted settings preserve its disabled state. Editing changes only supplied settings; enabling an existing resource keeps its settings. Opposing toggles and disable-plus-setting combinations such as `--no-skills --skills-mode copy` are rejected. There is no agents naming flag. `--skills-include`, `--skills-exclude` and their agents versions replace the whole list. To change single patterns, use the add and remove flags, named as in [`target`](/docs/reference/commands/target); both kinds cannot be combined for the same list. The add and remove flags never turn a resource on, so one command run over many projects does not start syncing where skills or agents are off.

## Examples {#examples}

### Register, preview, and sync {#register-and-sync}

```bash
skillshare project add ~/work/shop-web --target claude,codex \
  --skills-mode copy --skills-include 'frontend-*' --agents --dry-run
skillshare project add ~/work/shop-web --target claude,codex \
  --skills-mode copy --skills-include 'frontend-*' --agents --sync
skillshare project show shop-web --json
```

The project is saved under [`projects`](/docs/reference/targets/configuration#projects) in `config.yaml`, so every machine that uses that file gets it. Add `--machine-local` for a folder that exists on this machine only; see [where projects are saved](#local-registrations). Shared tool folders are grouped into one sync target. A normal `skillshare sync` also syncs every project.

Projects with skills disabled never run the skills pass, including in global symlink mode. An empty requested/enabled resource selection succeeds without discovery, backups or target writes.

### Register every checkout in a workspace {#scan}

Some tools, such as Codex, look for project skills only up to the Git root of the folder you open. When one workspace folder holds several checkouts, skills synced to the workspace are not seen inside them. `--scan` registers each checkout as its own project, with the same settings:

```bash
skillshare project add ~/work/suite --scan . --scan .worktrees \
  --target codex --skills-include 'team-*' --dry-run
skillshare project add ~/work/suite --scan . --scan .worktrees \
  --target codex --skills-include 'team-*' --sync
```

`--scan` takes a folder inside the root (`.` is the root itself) and searches it for checkouts: folders with a `.git` folder, or with the `.git` file of a linked worktree. A checkout is not searched further. Hidden folders below a scan folder, `node_modules`, submodules, and links are skipped, so name hidden folders such as `.worktrees` explicitly. A scan folder that does not exist yet, or a folder that cannot be read, is skipped with a warning.

Each checkout becomes an ordinary project entry. No scan setting is saved, and `project edit`, `project remove`, and `--machine-local` work as usual. The scan runs only when you run the command, so run it again after a new clone or worktree. It only adds projects:

- A folder already registered with the same settings is kept.
- A folder registered with different settings, the root included, is skipped and left as it is; change it with `project edit`.
- A checkout with its own `.skillshare/` project config is skipped. If it was already registered, it is skipped rather than kept but stays registered, and `skillshare sync` still writes to it.
- New checkouts are registered in the same run, in one write, so the command is safe to rerun from a script.

A checkout is named after its folder. When another project, or another checkout found in the same run, has that name, the checkout is named from its path under the root instead: `.worktrees/app-a` becomes `worktrees-app-a`, saved as `name` so later scans keep it. A scan saved in `config.yaml` also avoids the names used there by projects that this machine has renamed. A checkout directly under the root keeps its folder name. If the derived name is taken too, that checkout is skipped with the reason; add it on its own with `--name`. `--sync` syncs the root and every added or kept checkout.

### Replace filters or reset overrides {#edit-settings}

```bash
skillshare project edit shop-web --skills-include 'frontend-*' --skills-include 'core-*'
skillshare project edit shop-web --skills-exclude= --skills-mode= --name=
skillshare project sync shop-web --dry-run --json
skillshare project sync shop-web --json
```

Keep one skill out of several projects, without touching their other filters:

```bash
for project in shop-web shop-api; do
  skillshare project edit "$project" --add-exclude legacy-review
done
skillshare project edit shop-web --remove-exclude legacy-review
```

Add and edit validate the full effective configuration before writing. Any project change that writes `config.yaml` also checks that file without this machine's local projects, because other machines read it that way. When that check fails, nothing is saved. Change the project you are saving, or the other one in `config.yaml` itself: for a project saved on this machine, `project edit` changes only the local copy. An edit is saved where the project is: in `config.yaml`, or on this machine for a machine-local project. In `config.yaml`, editing a project declared through a YAML anchor also changes the aliases of that anchor. Mutation results list every affected root. A no-op add or edit returns `applied: false` and `unchanged: true`, and still honors `--sync`. Repeating add with different settings fails and points at `project edit`; with `--scan` that folder is skipped instead. Custom names must not look like roots (for example `~name`, `./name`, or `C:name`).

### Remove a project {#remove}

```bash
skillshare project remove shop-web --dry-run --json
skillshare project remove shop-web --yes --json
```

Removal deletes the project where it is saved. Removing a project from `config.yaml` removes it for every machine that uses that file, and the confirmation says so. When this machine overrides a `config.yaml` project, removal deletes only this machine's copy: the `config.yaml` version applies again and the JSON result reports it under `remaining`. Add `--shared` to remove both.

Removal detaches skills before removing the project. A whole-folder link is removed; merge-mode links become local copies while their source content exists; copy-mode files remain and their manifest is removed. A path still owned by a surviving enabled target is retained.

In merge mode, if the source folder, or a folder in it such as one you added with [`link`](/docs/reference/commands/link), is not available or is empty, for example because its drive is not connected, its skills cannot be copied back. The removal then changes nothing and exits with an error. Make the source available again, or add `--force` to remove the links and the project without copying those skills back.

Removal also takes the project's [extras](/docs/reference/targets/configuration#projects) out of the folder, as `extras <project>@<extra> --remove-target <path> --prune` does: a single-file extra's target goes back to how it was before Skillshare replaced it, and a directory extra loses the files sync placed. Extras that a remaining `config.yaml` declaration still has stay. A dry run lists them under `removed` and leaves them.

For extras, `removed` lists only the targets being detached. For example, if the shared configuration delivers `rules` to `.claude/rules` and a local override adds `.cursor/rules`, removing the override clears only `.cursor/rules`. The shared target stays and is omitted from `removed`. A dry run changes nothing and lists every existing target to be detached, even if Skillshare placed no files there.

Removal leaves the folder's entries under `mcp.projects` and `hooks.projects` in place and warns about each one. The dashboard's **Projects** page keeps listing the folder; remove it there again to delete those entries, or edit `config.yaml`.

CLI edits detach dropped skill paths by the same rules. While a project's skills remain off, any CLI edit, including a rename or an agents-only edit, also detaches its remaining skill paths, even if skills were turned off earlier in the dashboard. Copy-back and surviving enabled-target ownership rules still apply. Dashboard saves never detach skills. Agent files remain in place. The preview and result list removed, copied-back, and retained paths. When copies stay in a folder that a remaining target's tool also reads, such as `.claude/skills` after dropping `claude` while `goose` stays, the edit and its preview warn which targets read it: they keep loading those copies, which no longer follow your source.

## JSON and failures {#json-and-failures}

| Command | Main fields |
|---------|-------------|
| list | `projects` array (empty when none are registered) |
| show | `project` object |
| add, edit, remove, localize, share | `action`, `project`, `applied`, `affected`, `warnings`; optional `sync`, `detach`, or `remaining` (remove) |
| sync | `action`, `project`, `sync`; previews also have `applied: false` |

With `--scan`, `project` is the root and add also returns a `scan` array with one entry per folder: `root`, `path` (relative to the root; `.` for the root itself), `name`, `result` (`added`, `kept`, or `skipped`), and for a skipped folder `skip` (`different`, `storage`, `removed`, `own-config`, `still-registered`, `name-taken`, or `bad-name`) and `reason`. With `--sync`, each entry also has that project's `sync` and any `error`.

Project objects include `root` (stored spelling), `path` (expanded path), `name`, `targets`, `skills`, `agents`, `groups`, `missing`, and `hasOwnConfig`, `origin` (`shared` or `local`), `originPath` (the owning file), `sharedCopy` (a local project that `config.yaml` also declares), `gitExclude` (the project's own [`git_exclude`](#git-exclude), `null` when it follows `projects_git_exclude`), `gitExcludeOn` (the value in effect), and `extras` (the project's [extras](/docs/reference/targets/configuration#projects), each with `name`, `file`, `source` and `targets` as absolute paths). An omitted or disabled resource is `null`. Enabled resources expose their settings. Text `project list` and `project show` report the on/off state and origin, and `project show` reports the Git exclude setting, marked `(projects_git_exclude)` when the project follows the default, and one `Extra` row per project extra with where it writes. The sync result includes `results`, `failed`, `warnings`, `extras` (one entry per project extra, in the [`sync extras --json`](/docs/reference/commands/sync#sync-extras) shape), and discovery/filter diagnostics. A project extra whose source folder is missing adds a warning. When a project has agents on but none of its tools has a [project agents folder](/docs/understand/agents#supported-targets), `add`, `edit` and `sync` warn `No agents folder: <tools>`, since its agents go nowhere. When only some of its tools lack one, text sync output names them in a note instead.

A failed target makes sync exit 1 while reporting completed targets. Sync previews report conflicts in `failed` and exit 0; invalid input still fails. If add/edit saves successfully but its sync fails, the registration stays saved; fix the target and retry with `project sync`. A missing project folder can still be edited, but cannot be synced.

Edits and removals are not transactional: a later detach or save failure can leave earlier filesystem changes in place. The JSON result reports completed `detach`, `registration` (`kept`, `updated`, or `removed`), and `error`. A failed edit save has `applied: false` and describes the persisted project; a successful save followed by failed sync keeps `applied: true`; inspect those fields before retrying. Failures before any changes use an error payload. Every project command skips startup migrations, cleanup, and the version check, including text mutations.

This command manages a project's skills, agents and [extras](/docs/reference/targets/configuration#projects) as declarations; to edit one extra, use [`skillshare extras <project>@<extra>`](./extras.md#project-extras). MCP project settings and hooks use their own commands; it does not convert targets or edit a project's own config.

## Where projects are saved {#local-registrations}

A project is saved in one of two places:

- **`config.yaml`** (`origin: shared`, the default). Machines share the project only if they use the same configuration, for example through dotfiles. `skillshare push` excludes `config.yaml`.
- **This machine only** (`origin: local`). A registry outside the config directory, for a folder that exists on one machine.

`project add` uses `config.yaml` unless you pass `--machine-local`. To make machine-local the default, set [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage) in `config.yaml`; `--shared` then saves one project in `config.yaml`. The dashboard's **Add project** dialog offers the same choice and starts from this setting. Edits and removals stay in the place the project is saved.

Move a saved project between the two places:

```bash
skillshare project localize shop-web --dry-run --json   # keep a copy on this machine only
skillshare project share shop-web --dry-run --json      # move it into config.yaml
```

`localize` copies a `config.yaml` project to this machine without changing `config.yaml`, detaching files, or syncing. Other machines keep the `config.yaml` version; this machine uses its copy. `share` writes a machine-local project into `config.yaml` and deletes the local copy. When `config.yaml` already has the project with different settings, `share` asks before replacing them; `--yes` replaces them without asking. Both are no-ops when the project is already in that place, and neither syncs.

A local project replaces the whole `config.yaml` entry at the same normalized root (`~` expanded, path cleaned; project symlink roots stay separate). Removals saved by v0.29.0 hid a `config.yaml` project on that machine; they stay hidden until the project is added again. Duplicate names at different roots and duplicate normalized roots within one layer are rejected. A project's MCP servers and hooks are always under `mcp.projects` and `hooks.projects` in `config.yaml`, wherever the project itself is saved.

The versioned registry is `projects/<config-identity>.yaml` under `$XDG_STATE_HOME/skillshare` when set, otherwise `~/.local/state/skillshare` on macOS/Linux or `%LOCALAPPDATA%\skillshare\state` on Windows. Keep explicit state overrides local. The identity follows the resolved absolute config destination: config symlink aliases share state, different config files do not, and moving the destination starts a new registry. Reads create no state files. Malformed or unsupported registry versions fail closed.

The dashboard's **Convert** action replaces ordinary targets with a `config.yaml` `projects` declaration in one write. Roots already declared, locally overridden, or hidden on this machine cannot be converted. Neither can targets when the next sync would then change which skills or agents a folder gets, for example because of the new name, `<project>@<tool>`; the message names them. The raw config editor validates submitted YAML both with and without this machine's projects before writing it.

## Keep synced files out of git status {#git-exclude}

Skills, agents, and extras that sync writes into a project checkout show up in `git status` as new files. To hide them on your machine only, turn on `git_exclude` for the project, or [`projects_git_exclude`](/docs/reference/targets/configuration#projects-git-exclude) for every project:

```bash
skillshare project edit shop-web --git-exclude --sync
```

Each sync then lists the paths it delivered into the folder in the checkout's `.git/info/exclude`, a file Git reads like `.gitignore` but never commits. Nothing in the repository changes, so teammates are not affected.

- **Only what sync delivered.** The list holds the skill and agent entries sync placed in the project's tool folders, the copy manifest, and files that the project's own or top-level extras write inside the folder, including the files a transform extension generates (any file at a generated file's name counts, even one edited since). Each line is anchored to one path, so a skill you create in the same folder still shows in `git status`.
- **One block per project.** The lines sit between `# BEGIN SKILLSHARE PROJECT <folder>` and `# END SKILLSHARE PROJECT <folder>`. Each sync rewrites the block, so a dropped target or skill leaves no line behind. Lines outside the block are yours and stay as they are.
- **Changes apply on save.** `project add`, `project edit` and the dashboard's save rewrite the block at once, so turning the setting off removes it. So does a dashboard change that writes into the folder and saves the config, such as an instructions location added there. `project remove` deletes it.
- **Tracked files are left out.** A delivered path the repository already tracks is not listed, since `info/exclude` cannot hide it. `skillshare doctor` warns about each one, and about a project folder that is not inside a Git work tree.
- **Worktrees and subfolders.** A linked worktree shares the main checkout's `info/exclude`, and a project in a subfolder of a repository gets lines anchored from the repository's top.
- **Not touched:** files an extra edits in place (`import`, `prepend`, `append` modes), MCP and hook files written into the folder, extras delivered into a folder that is not a registered project, and anything on a dry run.

## Concurrent project writers {#concurrency}

CLI and dashboard project mutations share a `gofrs/flock` lock beside the local registry in its state directory, keyed by the resolved global config destination, wait up to 10 seconds, and reload after acquiring it. Config symlinks share the same lock. Reads and dry runs do not create or acquire it. Candidates reject local or shared snapshots changed since loading before detach or write. A change to both places, such as `share`, writes `config.yaml` first and the local registry second, so an interrupted write never loses the project. Other shared-config writers, including `target`, MCP, hooks, and ordinary `Config.Save()` callers, remain outside this protection; concurrent writes through those paths can still overwrite changes.

## Related {#related}

- [Many Projects, One Config](/docs/how-to/recipes/many-projects-one-config)
- [Project configuration fields](/docs/reference/targets/configuration#projects)
- [MCP project settings](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config)
