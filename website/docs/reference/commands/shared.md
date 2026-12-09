---
sidebar_position: 3
description: Reference for skillshare shared, which creates or adopts the shared settings file, moves extras between it and config.yaml, skips shared extras on one machine, and shows where each extra comes from.
---

# shared {#shared}

Manage the [shared settings file](/docs/how-to/sharing/cross-machine-sync#shared-extras): the file in your Git repository that declares extras once for every machine. `shared` creates the file or adopts one that `pull` brought, publishes an extra into it, takes one back into `config.yaml`, skips a shared extra on this machine, and shows where each extra comes from. You no longer edit the YAML by hand.

`shared` works on the global config only. This version handles `extras`; the kinds `hooks`, `mcp` and `plugins` are refused with `kind "hooks" is added by a later version`.

## Usage {#usage}

```bash
skillshare shared init [--path P] [--move extras | --all] [--dry-run]
skillshare shared status [--json]
skillshare shared add extras <name> [--dry-run]
skillshare shared localize extras <name> [--dry-run]
skillshare shared skip extras <name-or-pattern> [--dry-run]
skillshare shared unskip extras <name-or-pattern> [--dry-run]
```

`skillshare shared` with no action, `shared help` and `shared --help` print the usage.

## Flags {#flags}

| Flag | Used by | Description |
|------|---------|-------------|
| `--path <file>` | `init` | Where the shared file is, or goes. A relative path starts from the current folder. Default: `config.shared.yaml` in the folder `git_root` names. |
| `--move extras` | `init` | Publish every extra in `config.yaml` into the file. Also takes a comma-separated list; every kind in it must be `extras`. |
| `--all` | `init` | Publish every kind this version supports. Today that is `extras`, so it equals `--move extras`. Cannot be combined with `--move`. |
| `--dry-run`, `-n` | `init`, `add`, `localize`, `skip`, `unskip` | Print what would change and write nothing. |
| `--json` | `status` | Print JSON. |
| `--global`, `-g` | all | Accepted; `shared` is always global. |
| `--help`, `-h` | all | Show usage. |

`-p` stops with `shared is global mode only`.

## What a change prints {#output}

Every action that changes something prints the same lines:

```text
Copy: /home/me/work/rules/style.md -> /home/me/dotfiles/rules/style.md
Shared file: /home/me/dotfiles/config.shared.yaml
Config: /home/me/.config/skillshare/config.yaml

Next
  skillshare sync extras  Sync extras
```

- One `Copy:` line per file that will be copied; see [Paths and copies](#paths-and-copies).
- Warnings print above them: `files do not travel: <path>` (see [init](#init)) and `not portable: <path>` for each absolute path outside your home folder in the resulting shared file.
- With `--dry-run`, `Dry run — nothing was written` follows the `Config:` line, and no sync is suggested.

`add` and `init --move` sync every published extra with normal shared placement tracking. Run `skillshare sync extras` to sync other changes, and `skillshare push` to publish the shared file.

## init {#init}

Point `config.yaml` at a shared file, creating it when there is none.

```bash
skillshare shared init                          # create or adopt the file; extras stay in config.yaml
skillshare shared init --move extras --dry-run  # preview publishing every extra
skillshare shared init --move extras            # publish every extra
skillshare shared init --path ~/dotfiles/config.shared.yaml
```

- With no file at the path, `init` creates one holding `version: 1`, plus the published extras with `--move extras` or `--all`.
- A file already at the path, such as the one `pull` brought to a second machine, must be a valid shared file. `init` adopts it as it is and only writes `shared.path`; with `--move` it adds this machine's extras to it and keeps its comments.
- `shared.path` is written as `./config.shared.yaml` when the file sits beside `config.yaml`, as `~/...` when it is under your home folder, and as an absolute path otherwise.
- With `--move`, every extra leaves `config.yaml` in the same save that adds `shared.path`. An extra the file already declares identically is accepted.
- If `--path` places the shared file outside the Git root, it warns `files do not travel: <path>`: the shared file and files copied beside it will not travel with that repository.
- With `--move`, it warns `files do not travel: <path>` for each published extra whose files are not copied and resolve outside the Git root: an extra without `source` in the default layout, where the extras folder is not under the skills folder, or with an `extras_source` elsewhere; or a `source` such as `~/dotfiles/rules` or `../rules`. The declaration travels; its files do not. An extra whose relative `source` is copied beside the shared file raises no warning, and with `git_root: extras`, neither does an extra without its own `source`; see [`git_root`](/docs/reference/targets/configuration#git-root).

`init` refuses, and writes nothing, when:

- `config.yaml` already has `shared.path`: `shared.path is already set`.
- The file at the path cannot be read or is not a valid shared file: the read error, or the same cause `status` shows.
- With `--move`, the file already declares one of the extras differently: `shared extra "<name>" already exists; remove the local override or skip the shared extra`.
- A copy cannot be made, or an entry looks like a secret; see [add](#add).

## status {#status}

List every extra with its origin, then any warnings.

```bash
skillshare shared status
```

```text
✓ Shared settings  /home/me/dotfiles/config.shared.yaml: 1 applied, 1 skipped, 1 overridden
! not portable: /opt/rules
  docs      skipped
  notes     overrides-shared
  rules     shared
  scratch   local
! extension "md-lint" not found for extra rules
```

| Origin | Meaning |
|--------|---------|
| `shared` | From the shared file and applied here. |
| `local` | Only in `config.yaml`. |
| `overrides-shared` | In both files; the `config.yaml` entry applies here, also when `shared.skip.extras` matches the name. |
| `skipped` | Only in the shared file, and matched by `shared.skip.extras`. |

Each name gets one row, sorted without regard to case.

Warnings:

- `not portable: <path>`: an absolute path outside the home folder in a shared extra applied here. It still applies.
- `extension "<name>" not found for extra <extra>`: an `extension` given by name that is missing from this machine's `extensions` folder. Each extra is checked once; when both files declare it, the `config.yaml` entry is checked.

Without `shared.path`, `status` lists the extras in `config.yaml` as `local`. When the shared file [cannot be used](/docs/how-to/sharing/cross-machine-sync#shared-file-unusable), the first row gives the cause, every extra in `config.yaml` is listed as `local`, and `status` still exits 0.

### JSON {#status-json}

```bash
skillshare shared status --json
```

```json
{
  "path": "/home/me/dotfiles/config.shared.yaml",
  "entries": [
    {
      "name": "notes",
      "origin": "overrides-shared"
    },
    {
      "name": "rules",
      "origin": "shared"
    }
  ],
  "skip": [],
  "warnings": []
}
```

| Field | Description |
|-------|-------------|
| `path` | The resolved shared file path; empty without `shared.path`. |
| `unavailable` | Present only when the file cannot be used: `path`, `reason` (`missing`, `unreadable`, `parse`, `version`, `newer-section`, `machine-key`, `unknown-key`, `privacy`, `entry`) and `findings` (`line`, `column`, `entry`, `key`, `rule`, each when known). |
| `entries` | Every extra as `name` and `origin`, in the order of the text output. |
| `skip` | The patterns in `shared.skip.extras`. |
| `warnings` | The warnings listed above. |

The output is the same on every run while the files stay the same.

## add {#add}

Move one extra from `config.yaml` into the shared file.

```bash
skillshare shared add extras rules --dry-run
skillshare shared add extras rules
```

The entry leaves `config.yaml` and joins the shared file, with its paths rewritten for the shared file's folder. Comments in the shared file are kept. Names match without regard to case.

`add` refuses, and writes nothing, when:

- `shared.path` is not set: `shared.path is not set`.
- The shared file is missing (`shared file not found: <path>`) or cannot be used: the read error, or the same cause `status` shows.
- The name matches a pattern in `shared.skip.extras`: `shared extra "rules" is skipped; unskip it first`. Publishing it would take it out of `config.yaml` while this machine skips the shared entry, so it would stop syncing here.
- The shared file already declares the name with a different entry: `shared extra "rules" already exists; remove the local override or skip the shared extra`. When the entry there is the one `add` would write, as after an `add` that stopped before writing `config.yaml`, `add` accepts it and removes the extra from `config.yaml`.
- `config.yaml` has no such extra: `local extra "rules" not found`.
- A copy cannot be made; see [Paths and copies](#paths-and-copies).
- A `source`, target `path` or `extension` holds a URL with a user name and password; the privacy refusal does not print the value.
- The resulting shared file fails the [secret check](/docs/how-to/sharing/cross-machine-sync#shared-file-unusable): `cannot publish extras from <config>: privacy (extra rules) ...; repair the entry in config.yaml`. The message names the extra, key and rule, never the value; fix the entry in `config.yaml`.

Like `init --move`, `add` warns `files do not travel: <path>` when the extra's files are not copied and resolve outside the Git root.

When `add` or `init --move` copies a single-file extra (`file:`), the file's path changes, so the command takes back what the old entry placed (links, copies, import lines, prepended or appended blocks) before it writes `config.yaml`. Before returning successfully, the command places the file from its new path.

## Paths and copies {#paths-and-copies}

`add` and `init --move` rewrite `source`, every `targets[].path`, and each `extension` that is a path (contains `/` or starts with `.`). An `extension` given by name, and an omitted `source`, stay as they are. A relative path in `config.yaml` is read from the current folder, as `sync` reads it, so run `add` or `init --move` from the folder you run `sync` in.

| In `config.yaml` | Written to the shared file |
|------|---------|
| `source` relative and inside the current folder, such as `./rules` | The same relative path (`rules`). Its files are copied to that path beside the shared file, unless they are already there. |
| `source` starting with `../`, `~/` or `/` | Relative to the shared file’s folder when inside it; otherwise `~/...` under your home folder or absolute elsewhere. Nothing is copied. |
| Path-valued `extension` relative and inside the current folder | The same relative path, with a leading `./` when needed. Its files are copied beside the shared file. |
| `targets[].path` or another path-valued `extension` | Relative to the shared file's folder when it resolves inside it (an `extension` keeps a leading `./` when it needs one), `~/...` under your home folder, absolute elsewhere. Nothing is copied. |

An absolute path outside your home folder is written as it is and warns `not portable: <path>`.

Copies are exactly the files `sync extras` reads from the source:

- Links are followed: a linked file is copied as a regular file with the target's contents. A link to a folder, or another special file, stops the command with `cannot copy non-file <from> to <to>`.
- `.git` folders, `.metadata.json` files and temporary names consisting of `.skillshare-copy-` followed by 26 uppercase base32 characters (`A–Z`, `2–7`) are not copied.
- For a single-file extra (`file:`), only that file is copied.
- A source folder with no files is created empty at the destination.
- A file or file link the destination already holds with the same contents and execute permission is reused and gets no `Copy:` line. For a directory extra, a file only in the destination also stops the command before any write.
- A different file or linked file there, or a folder where a file goes, stops the whole command before anything is written: `destination collision: <from> and <to> differ`. So do two extras that would copy different files to the same place.
- A link among the destination's parent folders stops the command with `cannot copy <from> to <to>: ...`. Copies are never written through a link.
- A copied source folder that does not exist stops the command: `extras source directory does not exist: <path>`.
- Each copy gets the source file's permission bits. It is written to a temporary file in the destination folder and then put in place only if nothing exists at that name yet, so a file that appears there after the check is kept and the command stops.
- The original files stay where they are; `shared` never deletes them.

## localize {#localize}

Copy a shared extra into `config.yaml`, so you can change it on this machine only.

```bash
skillshare shared localize extras rules
```

- A relative `source`, and a relative path-valued `extension` such as `./lint`, are read from the shared file's folder. Their files are copied to the same relative path beside `config.yaml`, under the same [copy rules](#paths-and-copies), and the entry in `config.yaml` names the copy as `~/...` under your home folder or by its absolute path. Nothing is copied when the two files share a folder. The override owns its files: later edits to the shared extra, or its removal, do not reach them.
- Every other `source`, `targets[].path` and path-valued `extension`, `~/...` ones included, is written as `~/...` under your home folder or as the absolute path it resolves to on this machine.
- For a single-file extra whose file is copied, `localize` takes back what the shared entry placed before it writes `config.yaml`, then places it from the local source, as [add](#add) does.
- The shared file does not change.

`status` then lists the extra as `overrides-shared`, and edits such as `extras rules --mode copy` work on it. To use the shared entry again, delete the copy from the `extras` list in `config.yaml`.

`localize` refuses when `shared.path` is not set, when the shared file is missing or cannot be used, when `config.yaml` already has the name (`local extra "rules" already exists`), when the shared file lacks it (`shared extra "rules" not found`), or when a copy cannot be made.

## skip and unskip {#skip}

Decline a shared extra on this machine, or take it back.

```bash
skillshare shared skip extras rules
skillshare shared skip extras 'draft-*'
skillshare shared unskip extras rules
```

`skip` adds the name or pattern to `shared.skip.extras` in `config.yaml`; `unskip` removes it. The shared file does not change. The next `sync extras` detaches what a skipped extra placed; see [Detach](/docs/how-to/sharing/cross-machine-sync#shared-extras).

- Names match without regard to case. Patterns use `*`, `?` and `[...]`.
- Both work while the shared file cannot be used.
- A pattern matching no current local or shared extra is accepted with the warning `skip pattern "<pattern>" matches no extras`, so you can skip an extra before it arrives. If the shared file is unusable, only local entries can be checked.
- `unskip` removes the listed text, compared without regard to case, not every pattern that matches. `unskip extras rules` leaves `r*` in place.
- Detach removes only what a shared extra placed. `add` and `init --move` run the normal shared placement step before they succeed.

Errors: `shared.path is not set`, `invalid skip pattern "<p>": ...`, `skip pattern "<p>" is already listed`, and `skip pattern "<p>" is not listed`.

## Safety {#safety}

- **Checked before writing.** The new shared file gets the same checks as when it is read, the secret check included. If it fails, nothing is written. A shared file whose content would not change is not rewritten.
- **Changed underneath.** If `config.yaml` or the shared file changes, appears or disappears after the action reads it, for example by a `pull` in another terminal, the action stops with `file changed since it was read: <path>`. The check runs before the first copy and again before each of the two files is written. Run the action again.
- **Order.** Files are copied first, then the shared file is written, then a moved single-file extra's old placement is taken back, then `config.yaml` is written, then published extras are placed from their shared sources (or a copied single-file extra is placed from its local source for `localize`).
- **Interrupted.** A stop at any point leaves every extra in effect once: `config.yaml` still holds it, and a same-named local extra wins over the shared one. If a single-file extra's old placement was already taken back, run `skillshare sync extras` to place it again; a reported failure after restoration includes this instruction. Run the same `init --move`, `add` or `localize` again: it reuses the identical copies, accepts the identical declaration, and finishes. If the process is killed while copying a file, a `.skillshare-copy-` temporary file followed by 26 uppercase base32 characters can remain in the destination folder; file discovery and retries ignore it.
- **Dry run.** `--dry-run` and `status` write nothing: not the files, not the operation log, and no startup upkeep.

## Operation log {#oplog}

Each `init`, `add`, `localize`, `skip` and `unskip` that runs without `--dry-run` writes one entry, also when it fails. [`skillshare log`](/docs/reference/commands/log) shows them; `skillshare log --cmd shared-add` shows one kind.

| Field | Value |
|-------|-------|
| `cmd` | `shared-init`, `shared-add`, `shared-localize`, `shared-skip` or `shared-unskip` |
| `args.kind` | `extras` |
| `args.name` | The name or pattern; empty for `init` |
| `args.copies` | The files copied, as `from` and `to`; reused files are not listed |
| `args.path` | `init` only: the shared file path |
| `args.move` | `init` only: `true` with `--move extras` or `--all` |
| `status` | `ok` or `error` |
| `msg` | The error, when it failed |

## Related {#related}

- [Share extras definitions](/docs/how-to/sharing/cross-machine-sync#shared-extras): the shared file, path rules, detach and secret checks.
- [`extras`](/docs/reference/commands/extras): create and change extras.
- [`sync extras`](/docs/reference/commands/sync#sync-extras): place extras after a change.
- [`push`](/docs/reference/commands/push): publish the shared file.
