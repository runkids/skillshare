---
sidebar_position: 3
description: How the merge, copy and symlink sync modes link source to targets, with a decision matrix, how to change a target's mode, orphan cleanup and extras sync modes.
---

# Sync Modes

How skillshare links source to targets.

:::tip When does this matter?
Choose merge mode (default) when you want per-skill symlinks and to preserve local skills in targets. Choose copy mode when you need real files instead of symlinks (portability, CI, or personal preference). Choose symlink mode when you want the entire directory linked and don't need local target skills.
:::

## Overview

| Mode | Behavior | Use Case |
|------|----------|----------|
| `merge` | Each skill symlinked individually | **Default.** Preserves local skills. |
| `copy` | Each skill copied as real files | Portability, CI/sandboxed environments, or when you prefer real files over symlinks. |
| `symlink` | Entire directory is one symlink | Exact copies everywhere. |

## Decision Matrix (Neutral)

Use this table to pick based on your constraints, not target brand names:

| Decision axis | `merge` | `copy` | `symlink` |
|---|---|---|---|
| Compatibility across different AI CLIs | Medium | High | Low–Medium |
| Edit-once immediate reflection | High | Low (requires `sync`) | High |
| Disk usage | Low | High | Low |
| Safety against accidental delete-from-target | High | High | Low |
| Operational simplicity | Medium | Medium | High |
| Per-target filtering (`include`/`exclude`) | Yes | Yes | No |

If you are unsure, start with `merge` and switch specific targets to `copy` as needed.

---

## Merge Mode (Default)

Each skill is symlinked individually. Local skills in the target are preserved.

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/                         ~/.claude/skills/
├── my-skill/        ────────►  ├── my-skill/ → (symlink)
├── another/         ────────►  ├── another/  → (symlink)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

**Advantages:**
- Keep target-specific skills (not synced)
- Mix installed and local skills
- Granular control
- Per-target include/exclude filtering
- Manifest-based orphan cleanup (safely removes non-symlink residue after uninstall)
- Links that other tools put in the target are left alone: a same-name link that points outside the source and is not in the manifest is kept and reported as local (`sync --force` replaces it). Copy mode keeps such a link too

:::info Relative symlinks in project mode
In project mode (`-p`), symlinks are created as **relative paths** (e.g., `../../.skillshare/skills/my-skill`) instead of absolute paths. This makes the project portable — move or rename the directory and symlinks continue to work. In global mode, absolute paths are used since source and targets are in different locations.
:::

**When to use:**
- You want some skills only in specific AI CLIs
- You want to try local skills before syncing
- You want one source but different skill subsets per target

### Filter strategy in merge mode

`include` and `exclude` are evaluated per target in this order:
1. `include` keeps matching names
2. `exclude` removes from that kept set

Quick choices:
- Use `include` when the target should get only a small subset
- Use `exclude` when the target should get almost everything
- Use `include + exclude` when you need a broad subset with explicit carve-outs

Behavior when rules change:
- Previously synced source-linked entries that become filtered out are removed on next `sync`
- Existing local non-symlink folders in target are preserved

See [Target Configuration](/docs/reference/targets/configuration#include--exclude-target-filters) for full examples.

---

## Copy Mode

Each skill is copied as real files to the target directory. A `.skillshare-manifest.json` file tracks which skills are managed and their checksums, so local skills are preserved.

```
Source                          Target (cursor)
─────────────────────────────────────────────────────────────
skills/                         ~/.cursor/skills/
├── my-skill/        ────copy►  ├── my-skill/    (real files)
├── another/         ────copy►  ├── another/     (real files)
└── ...                         ├── local-only/  (preserved)
                                └── .skillshare-manifest.json
```

### Why copy mode?

Even when your AI CLI handles symlinks correctly, copy mode provides value:

- **Defensive design** — not every AI CLI guarantees symlink support, especially on Windows where symlink behavior varies by platform and permission level
- **Sandboxed environments** — strict CI pipelines, containers, and air-gapped setups may not follow symlinks across filesystem boundaries
- **User preference** — some users and teams simply prefer real files over symlinks for transparency and portability

**Advantages:**
- Works everywhere — no symlink support required from the AI CLI or OS
- Preserves local skills (same as merge mode)
- Per-target include/exclude filtering
- Checksum-based skip: unchanged skills are not re-copied

**When to use:**
- Your AI CLI reports "skill not found" or cannot read symlinked skills
- You want to vendor skills into a project repo — copy mode in project mode lets the team commit real skill files to git, so teammates don't need skillshare installed
- You need self-contained skill directories that work without a central source (portable setups, CI pipelines, air-gapped environments)
- You want the same filtering behavior as merge mode but with real files
- Common first candidates for `copy`: `cursor`, `antigravity`, `copilot`, `opencode`

### How updates work

On each `skillshare sync`, the checksum of each source skill is compared to the value stored in the manifest:

- **Same checksum** → skill is skipped (fast). If a file in it became executable or stopped being so, sync copies the skill again, unless the skill holds symlinks or the target's manifest is tracked in Git. Run `sync --force` for those
- **Different checksum** → sync updates an unchanged copy. If the target copy was edited or cannot be verified, sync keeps it and names it in a warning. Use `skillshare diff` to check for edits even when the source has not changed. Save any edits you need before using `--force`. An unedited `prefixed` copy from v0.38.10 or older also updates, unless the skill writes `name:` in a form sync cannot restore, such as with a comment or a YAML tag. Check that copy, then run `sync --force` once.
- **`--force`** → all managed skills are overwritten regardless of checksum
- **Broken link in a source skill** → sync leaves that skill out with a warning that names the link, keeps any copy the target already has, and copies the other skills. A link that cannot be followed for another reason, such as missing permission, is handled the same way. While a skill is left out, sync also prunes no copies in that target and names the ones it kept, because one of them may be the old copy of a skill you moved. `--force` does not change this; fix or remove the link.

### Manifest lifecycle

Both merge and copy modes write `.skillshare-manifest.json` to track managed skills:

- **Merge mode**: records skill names with value `"symlink"` — used to safely prune orphan real directories (e.g., copy-mode residue) after uninstall
- **Copy mode**: records skill names with SHA-256 checksums — used for incremental sync and orphan detection
- Removed automatically when switching to symlink mode
- If manually deleted, the next `sync` rebuilds it

---

## Symlink Mode

The entire target directory is a single symlink to source.

```
Source                          Target (claude)
─────────────────────────────────────────────────────────────
skills/              ────────►  ~/.claude/skills → (symlink to source)
├── my-skill/
├── another/
└── ...
```

**Advantages:**
- All targets are identical
- Simpler to manage
- No orphaned symlinks

**When to use:**
- You want all AI CLIs to have exactly the same skills
- You don't need target-specific skills

**Warning:** In symlink mode, deleting through target deletes source!
```bash
rm -rf ~/.claude/skills/my-skill  # ❌ Deletes from SOURCE
skillshare target remove claude   # ✅ Safe way to unlink
```

The source and the target must be separate folders. `sync` refuses a target that is the source folder itself in every mode, and in symlink mode also one that contains the source, lies inside it, or holds files the source links to. See [Common Errors](../troubleshooting/common-errors.md).

---

## Changing Mode

### Per-target

```bash
# Switch to copy mode (for AI CLIs that can't read symlinks)
skillshare target cursor --mode copy
skillshare sync

# Switch to symlink mode
skillshare target claude --mode symlink
skillshare sync

# Switch back to merge mode
skillshare target claude --mode merge
skillshare sync
```

Unedited copies that copy mode made are replaced with links on that sync, without `--force`. Everything else is kept until you run `sync --force`: a folder you made yourself (the manifest does not record it) and a copy you edited, or put a `.git` folder in, after copy mode made it. If the same sync also changes `target_naming`, the entry names change: an unedited copy under its old name is removed as an orphan, and one that was edited or cannot be verified is kept.

Switching to symlink mode replaces the whole target folder with a link. Links and unedited copies that skillshare made are dropped, and your own files move into the source. If a file in the target differs from the source's version, belongs to an edited copy of a skill you have since moved or uninstalled, or is a link to a folder outside the source, the sync stops before changing anything and names it. Copy your edits into the source and sync again, or run `sync --force` to keep the source's version. A link the source has nothing for must be removed by hand. A `name:` that copy mode rewrote for `prefixed` naming is not an edit, unless the source skill has changed since that copy was made. A `.git` folder in a copy is your own file: it moves into the source, and the sync stops if the source has one at that place.

An agents folder is simpler: nothing in it moves into the source. The next sync replaces it with the link when it is empty or holds only links into the source and unedited copies of agents that are still in it. A folder with anything else in it stays as it is until you run `sync agents --force`, which removes what is in it. A link to another folder also stays until then; `--force` replaces only the link.

Switching away from symlink mode replaces the link to the whole source folder with a real folder on the next sync, for skills, agents and extras, without `--force`. The folder then holds only the entries your filters include, and the source stays as it is. A link that leads somewhere other than the source is kept.

### By-target overrides (recommended)

You do not need one global mode for every target. A common pattern is:

```yaml
mode: merge
targets:
  claude:
    path: ~/.claude/skills
    # inherits merge
  cursor:
    path: ~/.cursor/skills
    mode: copy
  codex:
    path: ~/.codex/skills
    mode: symlink
```

Use per-target overrides when one target needs compatibility-first behavior (`copy`) while others keep instant reflection (`merge`/`symlink`).

### Default mode

Set in config for new targets:

```yaml
# ~/.config/skillshare/config.yaml
mode: merge  # or symlink or copy

targets:
  claude:
    path: ~/.claude/skills
    # inherits default mode

  cursor:
    path: ~/.cursor/skills
    mode: copy  # real files for Cursor

  codex:
    path: ~/.codex/skills
    mode: symlink  # override default
```

---

## Target Naming

Controls how skill directories are named in targets when using merge or copy mode.

| Naming | Behavior |
|--------|----------|
| `flat` (default) | Nested skills flattened with `__` separators: `frontend/dev` → `frontend__dev` |
| `standard` | Uses the SKILL.md `name` field: `frontend/dev` → `dev` |
| `prefixed` | Copy mode only. `standard` rules, except that `name:` need not match the folder, plus the tracked repo name in front: `_mattpocock-skills/skills/prototype` → `mattpocock-skills-prototype` |

Set globally or per-target:

```yaml
target_naming: standard    # global default
targets:
  claude:
    skills:
      target_naming: flat  # per-target override
```

Or via CLI:

```bash
skillshare target claude --target-naming standard
skillshare sync
```

**Standard mode** follows the [Agent Skills specification](https://agentskills.io/specification), which requires the SKILL.md `name` field to match the parent directory name. At a tracked repo root, sync uses the skill name for the target folder even when the checkout has a different name. For example, `_tools/SKILL.md` with `name: review` links as `review`. A valid name has at most 64 lowercase letters (in any script), digits and single hyphens, and does not start or end with `-`; underscores are not allowed. Skills with invalid names are warned and skipped. Skills that share a name sync under their full path name, as under `flat` (`_team-a__ui`, `_team-b__ui`), so none of them is dropped. In the rare case that a full path name is itself another skill's name, sync warns and skips that skill. A tool that loads skills by their `name:` still sees two `ui` skills, so rename one (its folder and the name in its `SKILL.md`) or adjust filters to give each its own name.

**Prefixed mode** is for tracked repos that ship skills with the same name. Under `standard` two `prototype` skills from different repos share a name, so both keep their full path name; under `prefixed` each skill inside a tracked repo becomes `<repo>-<name>`, so both reach the tool. `<repo>` is the tracked repo folder without its leading `_`, lowercased, with every character other than a letter or digit (in any script) turned into `-`. The prefixed name is used for the folder and written to `name:` in the copied `SKILL.md`; the source is never changed.

- A name that already starts with the repo name is not prefixed again: `_bmad/skills/bmad-ux` stays `bmad-ux`.
- Skills outside tracked repos keep their name.
- The source skill's `name:` must follow the `standard` naming rules, but it does not have to match its folder, since the copy's `name:` is rewritten: a tracked repo that is itself a skill (`_ooux` with `name: ooux`) syncs as `ooux`. Sync lists the skills named this way. A prefixed name longer than 64 characters is skipped with a warning, and names that still collide keep their full path name as in `standard`. A tracked skill cannot be renamed in `SKILL.md`, so sync then suggests renaming the other skill or re-tracking the repo with `--name`.
- For a shorter prefix, track the repo under a short name: `skillshare install <repo> --track --name mp` gives `mp-prototype`.
- Relative links to sibling skills (`../other-skill/`) are not rewritten, the same as `flat` in copy mode.
- The name becomes what the tool shows; in Claude Code it is the slash command, e.g. `/mattpocock-skills-prototype`.

`prefixed` needs copy mode because merge links point at the source, where `name:` cannot change. A target that resolves to `prefixed` in merge or symlink mode fails validation and is skipped by sync. When a new target would inherit `prefixed` in a mode other than copy (a project target defaults to merge), `target add` gives it copy mode. `target add` says so when it does, and `status` and `doctor` flag a target that resolves to `prefixed` without copy mode before you sync, and so does `target list` for the targets in `targets:`; the fix is `mode: copy` on the target, or `projects.<root>.skills.mode: copy` for a target a `projects:` entry expands into.

```yaml
targets:
  universal:
    skills:
      mode: copy
      target_naming: prefixed
```

**Migration**: Switching between `flat`, `standard` and `prefixed` renames existing managed entries in place. In copy mode the manifest records which naming made each copy, so a renamed copy is copied again and its `name:` matches the new naming, even when the source did not change. If a local skill already occupies the new name, the old managed entry is preserved. Switching from `prefixed` to `flat` also renames a skill whose `name:` differs from its folder; `standard` skips that skill and removes its copy unless it is a tracked repo root.

**Symlink mode**: `flat` and `standard` are ignored — the entire directory is linked as-is. `prefixed` fails validation, as above.

---

## Mode Comparison

| Aspect | Merge | Copy | Symlink |
|--------|-------|------|---------|
| Local skills preserved | ✅ Yes | ✅ Yes | ❌ No |
| Symlink-compatible | ✅ Yes | ❌ Real files | ✅ Yes |
| All targets identical | ❌ Can differ | ❌ Can differ | ✅ Yes |
| Per-target include/exclude | ✅ Yes | ✅ Yes | ❌ Ignored |
| Orphan cleanup needed | ✅ Yes | ✅ Yes | ❌ No |
| Delete safety | ✅ Safe | ✅ Safe | ⚠️ Caution |
| Disk usage | Low (symlinks) | Higher (copies) | Low (symlinks) |

---

## Orphan Cleanup

In both merge and copy modes, `sync` automatically prunes orphans:

- **Symlinks** pointing to deleted source skills are removed, unless their [source folder is empty](/docs/reference/targets/configuration#empty-source-folders)
- **Real directories** are removed if they appear in `.skillshare-manifest.json` (previously managed by skillshare), unless copy mode left a skill out because of [a link that cannot be followed](#how-updates-work)
- **Unknown directories** not in the manifest are preserved with a warning (assumed to be user-created). This includes folders whose names only look like skillshare's (`_repo`, `group__skill`); `sync --force` removes those
- **Working links pointing outside the source** are kept, also when you replaced a skillshare entry with one. In merge and copy modes, `sync --force` only replaces a working external link when a selected skill needs that name.
- **Broken links pointing outside the source** are removed if recorded in the manifest. For unrecorded broken links, merge mode warns and keeps them unless you use `--force`. Copy mode leaves them alone.

This means that after `uninstall` + `sync`, even non-symlink residue (e.g., directories left from a previous `copy` mode) is safely cleaned up.

```
$ skillshare sync
✓ claude    5 linked · 2 local · 1 pruned
✓ cursor    3 copied · 2 up to date · 1 pruned
```

:::info Agents follow the same modes
All three modes (merge, copy, symlink) apply to agent sync as well. Agent orphan cleanup, per-target include/exclude filtering, and mode conversion behave identically to skills — the only difference is that agents are single `.md` files instead of directories. The [targets that take agents](/docs/understand/agents#supported-targets) honor the same `mode` setting on their `agents:` sub-key. See [Agents](./agents.md) for details.
:::

---

## Extras Sync Modes

Extras (non-skill resources like rules, commands, prompts) also use merge and copy modes. Each extras target can specify its own mode:

```yaml
extras:
  - name: rules
    targets:
      - path: ~/.claude/rules          # merge (default): per-file symlinks
      - path: ~/.cursor/rules
        mode: copy                     # copy: real file copies
```

The behavior is the same as skill sync modes — merge creates per-file symlinks, copy creates real file copies.

:::note Windows without Developer Mode
Merge mode links single files, which Windows allows only with Developer Mode. Without it, agents and extras in merge mode are copied instead, and those copies are updated and pruned like links. Skills are folders, so they are linked (with junctions) either way. See [Windows troubleshooting](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead).

Identical local files that skillshare does not own are preserved. In copy fallback, agent counts show them separately as `local preserved`, for example `0/1 linked, 1 local preserved`.
:::

---

## See Also

- [sync](/docs/reference/commands/sync) — Run sync to apply mode changes
- [target](/docs/reference/commands/target) — Change a target's sync mode
- [Source & Targets](./source-and-targets.md) — The core architecture
- [Configuration](/docs/reference/targets/configuration) — Per-target settings
