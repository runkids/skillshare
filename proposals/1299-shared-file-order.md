# Feature Proposal: Order shared instruction files within a target

Tracking issue: [#1299](https://github.com/runkids/skillshare/issues/1299).

## Problem

A target's instruction file can hold several shared `AGENTS.md` files, each as an `import` line or a `prepend` or `append` block. This lets a user split always-loaded instructions by topic and give each tool only the ones it needs. There is no way to choose which file the tool reads first. Moving one above another means detaching and attaching it again, or reordering the lines or whole blocks by hand, which sync normally keeps but the config does not record.

Today the order depends on how the files got there. Attach A, then B: import lines and `append` blocks read A, B, while `prepend` blocks read B, A, because each new block goes on top. Later syncs normally keep that order, but can reorder `prepend` blocks that sit below import lines, and the config does not record it. A machine that syncs the same config for the first time follows the `extras:` list instead (reversed for `prepend`), so two machines can end up with different orders.

A target's page in the dashboard lists the files in config order, which can differ from the order in the file.

## Proposed Solution

**Config.** Add an optional `order` number to a shared file's target entry, beside `mode` and `as`. The lowest number comes first:

```yaml
extras:
  - name: personal
    file: AGENTS.md
    targets:
      - path: ~/.claude
        as: CLAUDE.md
        mode: import
        order: 2
  - name: work
    file: AGENTS.md
    targets:
      - path: ~/.claude
        as: CLAUDE.md
        mode: import
        order: 1
```

`~/.claude/CLAUDE.md` then imports `work` before `personal`. Another target can use the opposite order.

**Sync.** Every extras sync (`sync extras`, `sync --all`, or an extras sync from the TUI or dashboard) puts a target file's import lines, `prepend` blocks and `append` blocks in order, each group on its own. So does every dashboard action that writes shared files into a target: attaching, converting, changing the mode, adding a location or resolving a hand edit.

- Files with equal numbers follow the order of the `extras:` list.
- Files without a number follow the numbered ones and keep their current order among themselves. When no file has a number, ordering moves nothing.
- Lines and blocks only trade the places shared files already hold. Text outside them is untouched, and blocks move whole, so a hand edit inside one survives.
- A dry run writes nothing. Until a sync applies a saved order, status, diff and dry run report the target as out of sync.
- `order` ranks files within one mode only. It cannot place an `import` file above a `prepend` file. `prepend` blocks sit above the import lines; after a first sync this can take one more sync.

**Dashboard.** When a target has at least two shared files in the same mode, the card at the top of its Instructions tab gets a small **Reorder** button beside **Change**. It opens a dialog with one row per file: its position, its name, and move-up and move-down buttons that work from the keyboard. Files in different modes sit under their mode's heading and move only within it. **Save** stores the order in config, and a message says the next `skillshare sync extras` or `sync --all` writes it. If saving fails, the dialog stays open and shows the error. The card lists the files in the order they appear in the file.

The button does not appear for linked files, in project mode, or for another tool's file shown on a target's page (such as Codex under `universal`).

**Existing setups.** No migration and no new dependency. An older skillshare ignores `order` in `config.yaml` and drops it when it saves the config. But v0.29.0 and later without this feature cannot load a config whose machine-local project registry holds `order` (for example after `skillshare project localize`), so remove it there before downgrading. Link and `copy` targets hold only one shared file, so `order` has no effect there. Detaching a file removes its number with its entry. Editing a target, including its location, file name or mode, keeps its number. The file sizes also requested in #1299 are separate from this proposal.

## Alternatives Considered

- **A list of names per target under `targets:`**: shows the whole order in one place, but locations outside the known tools have no entry there, and the list must be kept in step with every attach and detach.
- **The order of `extras:`, or one global rank** as [livery](https://github.com/bowd/livery) uses: simpler, but gives every tool the same order.
- **Detach and attach again, or reorder by hand**: today's workarounds. The result is not stored in config, so another machine does not get it.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines): config and both config schemas, sync, API, dashboard, translations, documentation and tests; an estimated 500 to 700 lines.

This PR adds only the proposal.

## Open Questions

1. Should the order be a number on each target entry, as proposed, or one list per target?
2. Once an order is set, should a newly attached file go last, even in `prepend` mode, where it goes on top today?
3. Is setting `order` in config enough for project mode and for other locations, where the **Reorder** button would not appear?
