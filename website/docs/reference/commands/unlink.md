---
sidebar_position: 3
description: Reference for skillshare unlink, which moves a first-level source link to the trash while leaving the folder it points at untouched.
---

# unlink

Remove a link created by [`skillshare link`](./link.md), or any first-level link in the skills source. Only the link moves to trash; the folder it points at is kept.

```bash
skillshare unlink _dev-skills              # Remove the link
skillshare unlink dev-skills               # Same link (leading _ is optional)
skillshare unlink _team -p                 # Remove a project source link
skillshare unlink -- -local                # End options for a name starting with -
```

## When to Use

- Stop using a linked checkout without touching its files
- Remove a link before relinking it under another name

```text
$ skillshare unlink _dev-skills
✓ Unlinked _dev-skills → trash, kept 7 days; its target is untouched

Next
  skillshare sync                                remove its skills from your targets
  skillshare trash restore _dev-skills --global  undo
```

## What Happens

`unlink` moves only the link entry to trash, including when the linked folder itself contains `SKILL.md`. When `<name>` has no leading `_` and does not exist in the source, `unlink` matches a first-level link named `_<name>` instead (an existing entry at the typed name takes precedence). Only the CLI accepts this shorthand. The dashboard removes only the selected link. Restore it by its stored name, e.g. `skillshare trash restore _dev`. The trash lists it as `link → <target>`, and `skillshare trash restore <name>` recreates the link (or junction), never a copy of its target (and re-adds its managed `.gitignore` entry in project mode). Run `skillshare sync` afterwards to remove its skills from your targets. `unlink` also forgets the install records, audit acceptances and target overrides kept at or below that link name; its target remains untouched. In project mode, `unlink` removes the link's managed `.gitignore` entry unless `config.yaml` still declares a skill or tracked repository at that exact name, while `config.yaml` entries and `skills.lock.json` pins stay, so a later `install -p` can install a declared skill again if its folder is missing, including into another folder linked under the same name. To drop such an entry and its pin, run `skillshare uninstall <name>/<skill> -p` and confirm, or add `--force` in a script, before you link another folder under that name. To link the same folder again with its records, use `skillshare trash restore <name>` instead of `link`.

If metadata or `.gitignore` cleanup fails after the link moves to trash, the CLI and dashboard warn that the cleanup did not finish. The unlink is already complete: resolve the error before installing again instead of retrying the absent link.

It refuses a name that is not a first-level link, so it never removes a regular skill or folder:

```text
$ skillshare unlink my-skill
✗ cannot unlink my-skill: my-skill is not a link
```

| Reason | Cause |
|--------|-------|
| `<name> not found in source` | Nothing with that name is directly under the source |
| `<name> is not a link` | The entry is a regular directory or file; use [`uninstall`](./uninstall.md) |
| `"<name>" is not a first-level name` | The name contains a path separator or is `.` / `..` |

## Options

| Flag | Description |
|------|-------------|
| `--project, -p` | Use project-level config in current directory |
| `--global, -g` | Use global config (`~/.config/skillshare`) |
| `--` | End options; allow a name starting with `-` |
| `--help, -h` | Show help |

## Related

- [link](./link.md) — Create a link
- [trash](./trash.md) — Restore a removed link
- [Configuration — `follow_source_links`](../targets/configuration.md#follow_source_links) — Discovery behavior and writes through the link
